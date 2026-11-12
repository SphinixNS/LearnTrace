package service_test

import (
	"errors"
	"strings"
	"testing"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

// importUserRepo hanya mengimplementasikan method yang dipakai impor. Method
// lain diambil dari interface yang ditanam (akan panic kalau dipanggil).
type importUserRepo struct {
	repository.AdminUserRepository
	classes  []model.Class
	subjects []model.Subject
	existing map[string]bool
	created  []repository.NewUserData
	nextID   int64
}

func (m *importUserRepo) ListClasses() ([]model.Class, error) {
	return m.classes, nil
}

func (m *importUserRepo) ListSubjects() ([]model.Subject, error) {
	return m.subjects, nil
}

func (m *importUserRepo) EmailExists(email string) (bool, error) {
	return m.existing[email], nil
}

func (m *importUserRepo) CreateUser(data repository.NewUserData) (*model.User, error) {
	if m.existing[data.Email] {
		return nil, repository.ErrDuplicateEmail
	}
	m.nextID++
	m.existing[data.Email] = true
	m.created = append(m.created, data)
	return &model.User{ID: m.nextID, Email: data.Email, Role: data.Role, IsActive: data.IsActive}, nil
}

type importClassRepo struct {
	repository.AdminClassRepository
	class   *model.Class
	members map[int64]int64
	added   []int64
}

func (m *importClassRepo) FindClassByID(id int64) (*model.Class, error) {
	if m.class == nil || m.class.ID != id {
		return nil, repository.ErrClassNotFound
	}
	return m.class, nil
}

func (m *importClassRepo) AddStudentToClass(classID, studentID int64, move bool) error {
	if m.members == nil {
		m.members = make(map[int64]int64)
	}
	if existing, found := m.members[studentID]; found {
		if existing == classID {
			return repository.ErrStudentAlreadyInClass
		}
		return repository.ErrStudentHasClass
	}
	m.members[studentID] = classID
	m.added = append(m.added, studentID)
	return nil
}

type importLookupRepo struct {
	repository.AdminImportRepository
	students map[string]*model.Student
}

func (m *importLookupRepo) FindStudentByEmail(email string) (*model.Student, error) {
	if student, found := m.students[email]; found {
		return student, nil
	}
	return nil, repository.ErrStudentNotFound
}

func TestImportUsers_CreatesValidRowsAndReportsFailures(t *testing.T) {
	users := &importUserRepo{
		classes:  []model.Class{{ID: 1, Name: "Kelas 7A"}},
		subjects: []model.Subject{{ID: 5, Name: "Matematika"}},
		existing: map[string]bool{"lama@example.com": true},
	}
	svc := service.NewAdminImportService(users, &importClassRepo{}, &importLookupRepo{})

	csvData := "name,email,role,class,subject\n" +
		"Ani,ani@example.com,student,Kelas 7A,\n" +
		"Budi,budi@example.com,student,kelas 7a,\n" +
		"Ani Duplikat,ani@example.com,student,Kelas 7A,\n" +
		"Salah,salah,student,Kelas 7A,\n" +
		"Peran,peran@example.com,admin,,\n" +
		"Tanpa Kelas,tanpa@example.com,student,Kelas 9Z,\n" +
		"Guru,guru@example.com,teacher,,Matematika\n" +
		"Guru Salah,gurusalah@example.com,teacher,,Fisika\n"

	result, err := svc.ImportUsers(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ImportUsers gagal: %v", err)
	}

	if result.CreatedCount != 3 {
		t.Errorf("created_count = %d, ingin 3", result.CreatedCount)
	}
	if len(result.TemporaryPasswords) != 3 {
		t.Fatalf("jumlah password sementara = %d, ingin 3", len(result.TemporaryPasswords))
	}
	for _, temporary := range result.TemporaryPasswords {
		if len(temporary.TemporaryPassword) != 12 {
			t.Errorf("panjang password sementara = %d, ingin 12", len(temporary.TemporaryPassword))
		}
	}

	wantReasons := []struct {
		row    int
		email  string
		reason string
	}{
		{row: 4, email: "ani@example.com", reason: service.ReasonEmailAlreadyUsed},
		{row: 5, email: "salah", reason: service.ReasonEmailInvalid},
		{row: 6, email: "peran@example.com", reason: service.ReasonRoleInvalid},
		{row: 7, email: "tanpa@example.com", reason: service.ReasonClassNotFound},
		{row: 9, email: "gurusalah@example.com", reason: service.ReasonSubjectNotFound},
	}
	if len(result.FailedRows) != len(wantReasons) {
		t.Fatalf("jumlah baris gagal = %d, ingin %d: %+v", len(result.FailedRows), len(wantReasons), result.FailedRows)
	}
	for i, want := range wantReasons {
		got := result.FailedRows[i]
		if got.Row != want.row || got.Email != want.email || got.Reason != want.reason {
			t.Errorf("baris gagal %d = %+v, ingin %+v", i, got, want)
		}
	}

	if len(users.created) != 3 {
		t.Fatalf("jumlah akun dibuat = %d, ingin 3", len(users.created))
	}
	for _, created := range users.created {
		if !created.IsActive || !created.MustChangePassword {
			t.Errorf("akun %s tidak memakai is_active/must_change_password yang benar", created.Email)
		}
		if created.PasswordHash == "" {
			t.Errorf("akun %s tidak memiliki hash password", created.Email)
		}
	}
	if users.created[0].ClassID != 1 {
		t.Errorf("class_id siswa = %d, ingin 1", users.created[0].ClassID)
	}
	if users.created[2].SubjectID != 5 {
		t.Errorf("subject_id guru = %d, ingin 5", users.created[2].SubjectID)
	}
}

func TestImportUsers_RejectsEmailAlreadyInDatabase(t *testing.T) {
	users := &importUserRepo{
		classes:  []model.Class{{ID: 1, Name: "Kelas 7A"}},
		existing: map[string]bool{"lama@example.com": true},
	}
	svc := service.NewAdminImportService(users, &importClassRepo{}, &importLookupRepo{})

	result, err := svc.ImportUsers(strings.NewReader("name,email,role,class,subject\nLama,lama@example.com,student,Kelas 7A,\n"))
	if err != nil {
		t.Fatalf("ImportUsers gagal: %v", err)
	}
	if result.CreatedCount != 0 {
		t.Errorf("created_count = %d, ingin 0", result.CreatedCount)
	}
	if len(result.FailedRows) != 1 || result.FailedRows[0].Reason != service.ReasonEmailAlreadyUsed {
		t.Fatalf("baris gagal tidak sesuai: %+v", result.FailedRows)
	}
}

func TestImportClassStudents_AddsAndReportsFailures(t *testing.T) {
	classes := &importClassRepo{
		class:   &model.Class{ID: 1, Name: "Kelas 7A"},
		members: map[int64]int64{13: 1},
	}
	lookups := &importLookupRepo{students: map[string]*model.Student{
		"ani@example.com":   {ID: 11},
		"budi@example.com":  {ID: 12},
		"citra@example.com": {ID: 13},
	}}
	svc := service.NewAdminImportService(&importUserRepo{}, classes, lookups)

	csvData := "email\n" +
		"ani@example.com\n" +
		"budi@example.com\n" +
		"budi@example.com\n" +
		"tidak@example.com\n" +
		"salah\n" +
		"citra@example.com\n"

	result, err := svc.ImportClassStudents(1, strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ImportClassStudents gagal: %v", err)
	}

	if result.AddedCount != 2 {
		t.Errorf("added_count = %d, ingin 2", result.AddedCount)
	}
	if len(classes.added) != 2 || classes.added[0] != 11 || classes.added[1] != 12 {
		t.Errorf("siswa yang ditambahkan = %v, ingin [11 12]", classes.added)
	}

	wantReasons := []struct {
		row    int
		reason string
	}{
		{row: 4, reason: service.ReasonStudentAlreadyHasClass},
		{row: 5, reason: service.ReasonStudentNotFound},
		{row: 6, reason: service.ReasonEmailInvalid},
		{row: 7, reason: service.ReasonStudentAlreadyHasClass},
	}
	if len(result.FailedRows) != len(wantReasons) {
		t.Fatalf("jumlah baris gagal = %d, ingin %d: %+v", len(result.FailedRows), len(wantReasons), result.FailedRows)
	}
	for i, want := range wantReasons {
		if result.FailedRows[i].Row != want.row || result.FailedRows[i].Reason != want.reason {
			t.Errorf("baris gagal %d = %+v, ingin %+v", i, result.FailedRows[i], want)
		}
	}
}

func TestImportClassStudents_ClassNotFound(t *testing.T) {
	svc := service.NewAdminImportService(&importUserRepo{}, &importClassRepo{}, &importLookupRepo{})

	_, err := svc.ImportClassStudents(99, strings.NewReader("email\nani@example.com\n"))
	if !errors.Is(err, service.ErrClassNotFound) {
		t.Fatalf("error = %v, ingin %v", err, service.ErrClassNotFound)
	}
}
