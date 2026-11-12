package service

import (
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"backend/internal/importer"
	"backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// Alasan kegagalan per baris impor CSV (BE-21).
const (
	ReasonNameEmpty              = "ROW_NAME_EMPTY"
	ReasonNameTooLong            = "ROW_NAME_TOO_LONG"
	ReasonEmailInvalid           = "ROW_EMAIL_INVALID"
	ReasonEmailAlreadyUsed       = "ROW_EMAIL_ALREADY_USED"
	ReasonRoleInvalid            = "ROW_ROLE_INVALID"
	ReasonClassNotFound          = "ROW_CLASS_NOT_FOUND"
	ReasonSubjectNotFound        = "ROW_SUBJECT_NOT_FOUND"
	ReasonStudentAlreadyHasClass = "ROW_STUDENT_ALREADY_HAS_CLASS"
	ReasonStudentNotFound        = "ROW_STUDENT_NOT_FOUND"
)

// ImportFailedRow adalah satu baris yang gagal diproses.
type ImportFailedRow struct {
	Row    int    `json:"row"`
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

// ImportTemporaryPassword adalah password sementara akun hasil impor. Nilai
// ini hanya dikirim sekali lewat JSON; di database hanya tersimpan hash-nya.
type ImportTemporaryPassword struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	TemporaryPassword string `json:"temporary_password"`
}

// ImportUsersResult adalah isi data POST /api/v1/admin/users/import.
type ImportUsersResult struct {
	CreatedCount       int                       `json:"created_count"`
	FailedRows         []ImportFailedRow         `json:"failed_rows"`
	TemporaryPasswords []ImportTemporaryPassword `json:"temporary_passwords"`
}

// ImportClassStudentsResult adalah isi data
// POST /api/v1/admin/classes/:id/students/import.
type ImportClassStudentsResult struct {
	AddedCount int               `json:"added_count"`
	FailedRows []ImportFailedRow `json:"failed_rows"`
}

// AdminImportService mendefinisikan logika bisnis impor CSV.
type AdminImportService interface {
	ImportUsers(reader io.Reader) (*ImportUsersResult, error)
	ImportClassStudents(classID int64, reader io.Reader) (*ImportClassStudentsResult, error)
}

type adminImportService struct {
	users   repository.AdminUserRepository
	classes repository.AdminClassRepository
	lookups repository.AdminImportRepository
}

// NewAdminImportService membuat instance baru AdminImportService.
func NewAdminImportService(
	users repository.AdminUserRepository,
	classes repository.AdminClassRepository,
	lookups repository.AdminImportRepository,
) AdminImportService {
	return &adminImportService{users: users, classes: classes, lookups: lookups}
}

func (s *adminImportService) ImportUsers(reader io.Reader) (*ImportUsersResult, error) {
	rows, err := importer.ParseUserCSV(reader)
	if err != nil {
		return nil, err
	}

	classes, err := s.users.ListClasses()
	if err != nil {
		return nil, err
	}
	classIDs := make(map[string]int64, len(classes))
	for _, class := range classes {
		classIDs[normalizeImportKey(class.Name)] = class.ID
	}

	subjects, err := s.users.ListSubjects()
	if err != nil {
		return nil, err
	}
	subjectIDs := make(map[string]int64, len(subjects))
	for _, subject := range subjects {
		subjectIDs[normalizeImportKey(subject.Name)] = subject.ID
	}

	result := &ImportUsersResult{
		FailedRows:         make([]ImportFailedRow, 0),
		TemporaryPasswords: make([]ImportTemporaryPassword, 0),
	}

	for _, row := range rows {
		created, reason, err := s.importUserRow(row, classIDs, subjectIDs)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			result.FailedRows = append(result.FailedRows, ImportFailedRow{
				Row:    row.Row,
				Email:  strings.ToLower(strings.TrimSpace(row.Email)),
				Reason: reason,
			})
			continue
		}

		result.CreatedCount++
		result.TemporaryPasswords = append(result.TemporaryPasswords, *created)
	}

	return result, nil
}

// importUserRow memvalidasi dan membuat satu akun. Nilai reason kosong berarti
// baris berhasil; error non-nil berarti kegagalan infrastruktur yang
// menggagalkan seluruh permintaan.
func (s *adminImportService) importUserRow(
	row importer.UserRow,
	classIDs map[string]int64,
	subjectIDs map[string]int64,
) (*ImportTemporaryPassword, string, error) {
	name := strings.TrimSpace(row.Name)
	if name == "" {
		return nil, ReasonNameEmpty, nil
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return nil, ReasonNameTooLong, nil
	}

	email := strings.ToLower(strings.TrimSpace(row.Email))
	if email == "" || utf8.RuneCountInString(email) > maxEmailLength || !isValidEmail(email) {
		return nil, ReasonEmailInvalid, nil
	}

	role := strings.ToLower(strings.TrimSpace(row.Role))
	if role != "teacher" && role != "student" {
		return nil, ReasonRoleInvalid, nil
	}

	exists, err := s.users.EmailExists(email)
	if err != nil {
		return nil, "", err
	}
	if exists {
		return nil, ReasonEmailAlreadyUsed, nil
	}

	data := repository.NewUserData{
		Name:               name,
		Email:              email,
		Role:               role,
		IsActive:           true,
		MustChangePassword: true,
	}

	switch role {
	case "student":
		classID, found := classIDs[normalizeImportKey(row.Class)]
		if !found {
			return nil, ReasonClassNotFound, nil
		}
		data.ClassID = classID

	case "teacher":
		subjectID, found := subjectIDs[normalizeImportKey(row.Subject)]
		if !found {
			return nil, ReasonSubjectNotFound, nil
		}
		data.SubjectID = subjectID
	}

	temporaryPassword, err := generateTemporaryPassword()
	if err != nil {
		return nil, "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(temporaryPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	data.PasswordHash = string(hash)

	user, err := s.users.CreateUser(data)
	if err != nil {
		// Bisa terjadi kalau ada request lain memakai email yang sama tepat
		// setelah pemeriksaan di atas (race condition).
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ReasonEmailAlreadyUsed, nil
		}
		return nil, "", err
	}

	return &ImportTemporaryPassword{
		Name:              name,
		Email:             user.Email,
		TemporaryPassword: temporaryPassword,
	}, "", nil
}

func (s *adminImportService) ImportClassStudents(classID int64, reader io.Reader) (*ImportClassStudentsResult, error) {
	rows, err := importer.ParseMembershipCSV(reader)
	if err != nil {
		return nil, err
	}

	if _, err := s.classes.FindClassByID(classID); err != nil {
		if errors.Is(err, repository.ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	result := &ImportClassStudentsResult{FailedRows: make([]ImportFailedRow, 0)}

	for _, row := range rows {
		email := strings.ToLower(strings.TrimSpace(row.Email))
		if email == "" || utf8.RuneCountInString(email) > maxEmailLength || !isValidEmail(email) {
			result.FailedRows = append(result.FailedRows, ImportFailedRow{
				Row:    row.Row,
				Email:  email,
				Reason: ReasonEmailInvalid,
			})
			continue
		}

		student, err := s.lookups.FindStudentByEmail(email)
		if err != nil {
			if errors.Is(err, repository.ErrStudentNotFound) {
				result.FailedRows = append(result.FailedRows, ImportFailedRow{
					Row:    row.Row,
					Email:  email,
					Reason: ReasonStudentNotFound,
				})
				continue
			}
			return nil, err
		}

		err = s.classes.AddStudentToClass(classID, student.ID, false)
		switch {
		case err == nil:
			result.AddedCount++
		case errors.Is(err, repository.ErrStudentAlreadyInClass), errors.Is(err, repository.ErrStudentHasClass):
			result.FailedRows = append(result.FailedRows, ImportFailedRow{
				Row:    row.Row,
				Email:  email,
				Reason: ReasonStudentAlreadyHasClass,
			})
		case errors.Is(err, repository.ErrStudentNotFound):
			result.FailedRows = append(result.FailedRows, ImportFailedRow{
				Row:    row.Row,
				Email:  email,
				Reason: ReasonStudentNotFound,
			})
		case errors.Is(err, repository.ErrClassNotFound):
			return nil, ErrClassNotFound
		default:
			return nil, err
		}
	}

	return result, nil
}

func normalizeImportKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
