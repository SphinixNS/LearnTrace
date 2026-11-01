package service

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/mail"
	"strings"
	"unicode/utf8"

	"backend/internal/model"
	"backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// Batas paginasi daftar pengguna. Nilai limit di atas batas dipotong supaya
// satu permintaan tidak menarik seluruh tabel.
const (
	defaultUserPageLimit = 20
	maxUserPageLimit     = 100
	minPasswordLength    = 8
	maxNameLength        = 120 // sama dengan ukuran kolom nama di tabel profil
	maxEmailLength       = 180 // sama dengan ukuran kolom email di tabel User
	maxPasswordBytes     = 72  // batas bcrypt; lebih dari ini GenerateFromPassword gagal
)

// Kesalahan filter yang tidak sah. Handler mengubahnya menjadi HTTP 400
// dengan kode VALIDATION_ERROR.
var (
	ErrInvalidRoleFilter   = errors.New("filter role hanya boleh teacher atau student")
	ErrInvalidStatusFilter = errors.New("filter status hanya boleh active atau inactive")
	ErrUserNotFound        = errors.New("pengguna tidak ditemukan")

	// Kesalahan pembuatan akun. Pesannya dipakai langsung sebagai message
	// respons agar admin tahu isian mana yang salah.
	ErrNameRequired     = errors.New("nama wajib diisi")
	ErrNameTooLong      = errors.New("nama maksimal 120 karakter")
	ErrEmailRequired    = errors.New("email wajib diisi")
	ErrEmailInvalid     = errors.New("format email tidak valid")
	ErrEmailTooLong     = errors.New("email maksimal 180 karakter")
	ErrPasswordRequired = errors.New("password wajib diisi")
	ErrPasswordTooShort = errors.New("password minimal 8 karakter")
	ErrPasswordTooLong  = errors.New("password terlalu panjang (maksimal 72 byte)")
	ErrRoleRequired     = errors.New("role wajib diisi")
	ErrRoleNotAllowed   = errors.New("role hanya boleh teacher atau student")
	ErrClassRequired    = errors.New("siswa wajib memiliki kelas")
	ErrSubjectRequired  = errors.New("guru wajib memiliki mapel")
	ErrClassNotFound    = errors.New("kelas tidak ditemukan")
	ErrSubjectNotFound  = errors.New("mata pelajaran tidak ditemukan")
	ErrEmailAlreadyUsed = errors.New("email sudah dipakai akun lain")

	ErrTeacherSubjectInUse = errors.New("guru masih mengajar kelas dengan mapel lama; gunakan alur ganti mapel (GET/POST /api/v1/admin/users/:id/subject-change)")

	ErrStatusRequired = errors.New("status is_active wajib diisi")

	// Kesalahan alur ganti mapel guru.
	ErrTeacherNotFound              = errors.New("guru tidak ditemukan")
	ErrTeacherSubjectNotFound       = errors.New("guru belum memiliki mapel")
	ErrSubjectUnchanged             = errors.New("mapel baru sama dengan mapel guru saat ini")
	ErrTeacherSubjectChangeRequired = errors.New("kelas yang sudah punya tugas harus diserahterimakan ke guru pengganti")
	ErrSubjectChangeConfirmRequired = errors.New("kelas tanpa tugas akan dilepas; kirim confirm_detach=true untuk melanjutkan")
	ErrReplacementTeacherInvalid    = errors.New("guru pengganti harus aktif, bukan guru saat ini, dan memegang mapel lama")
	ErrClassSubjectNotFound         = errors.New("penautan kelas tidak ditemukan atau bukan milik guru ini")
	ErrClassSubjectInUse            = errors.New("penautan kelas masih punya tugas")
	ErrHandoverDuplicate            = errors.New("satu kelas hanya boleh muncul sekali di handovers")
)

// UserOption adalah satu pilihan (kelas atau mapel) untuk dropdown form.
type UserOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// UserOptionsResponse adalah isi data untuk GET /api/v1/admin/user-options.
type UserOptionsResponse struct {
	Classes  []UserOption `json:"classes"`
	Subjects []UserOption `json:"subjects"`
}

// ListUsersQuery adalah parameter daftar pengguna yang sudah diurai handler.
// Nilai kosong berarti filter tersebut tidak dipakai.
type ListUsersQuery struct {
	Role   string
	Search string
	Status string
	Page   int
	Limit  int
}

// UserListItem adalah satu baris daftar pengguna.
//
// ClassID/ClassName hanya terisi untuk siswa, SubjectID/SubjectName hanya
// terisi untuk guru. Tipe pointer dipakai supaya JSON-nya menjadi null (bukan
// 0 atau "") saat data tidak relevan.
type UserListItem struct {
	ID                 int64   `json:"id"`
	StudentID          *int64  `json:"student_id"`
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	Role               string  `json:"role"`
	IsActive           bool    `json:"is_active"`
	MustChangePassword bool    `json:"must_change_password"`
	ClassID            *int64  `json:"class_id"`
	ClassName          *string `json:"class_name"`
	SubjectID          *int64  `json:"subject_id"`
	SubjectName        *string `json:"subject_name"`
}

// CreateUserRequest adalah data form tambah pengguna.
//
// ClassID/SubjectID memakai pointer supaya bisa membedakan "tidak dikirim"
// (nil) dari angka 0. Service yang memutuskan mana yang wajib berdasarkan role.
type CreateUserRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Role      string `json:"role"`
	ClassID   *int64 `json:"class_id"`
	SubjectID *int64 `json:"subject_id"`
}

// UpdateUserRequest adalah data form ubah pengguna. Role tidak ada di sini
// karena peran tidak boleh diubah lewat endpoint ini.
type UpdateUserRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	ClassID   *int64 `json:"class_id"`
	SubjectID *int64 `json:"subject_id"`
}

// UpdateUserStatusRequest adalah body PATCH /admin/users/:id/status.
//
// IsActive memakai pointer supaya nilai false tetap bisa dibedakan dari field
// yang tidak dikirim sama sekali (nil).
type UpdateUserStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

// UserListResponse adalah isi data untuk GET /api/v1/admin/users.
type UserListResponse struct {
	Items []UserListItem `json:"items"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// SubjectBrief adalah mapel ringkas untuk respons pratinjau.
type SubjectBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// ReplacementTeacherOption adalah guru yang boleh menerima serah terima.
type ReplacementTeacherOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// AffectedClass adalah satu kelas yang memakai mapel lama guru.
// Action bernilai "detach" kalau belum ada tugas (kelas boleh dilepas), atau
// "handover" kalau sudah ada tugas (wajib diberi guru pengganti).
type AffectedClass struct {
	ClassSubjectID      int64                      `json:"class_subject_id"`
	ClassID             int64                      `json:"class_id"`
	ClassName           string                     `json:"class_name"`
	AssignmentCount     int64                      `json:"assignment_count"`
	Action              string                     `json:"action"`
	ReplacementTeachers []ReplacementTeacherOption `json:"replacement_teachers"`
}

// SubjectChangePreviewResponse adalah isi data GET /admin/users/:id/subject-change.
type SubjectChangePreviewResponse struct {
	TeacherID       int64           `json:"teacher_id"`
	TeacherName     string          `json:"teacher_name"`
	CurrentSubject  SubjectBrief    `json:"current_subject"`
	AffectedClasses []AffectedClass `json:"affected_classes"`
	CanChange       bool            `json:"can_change"`
}

// SubjectHandoverRequest memindahkan satu kelas ke guru pengganti.
type SubjectHandoverRequest struct {
	ClassSubjectID       int64 `json:"class_subject_id"`
	ReplacementTeacherID int64 `json:"replacement_teacher_id"`
}

// ChangeSubjectRequest adalah body POST /admin/users/:id/subject-change.
// ConfirmDetach wajib true kalau ada kelas tanpa tugas yang akan dilepas.
type ChangeSubjectRequest struct {
	SubjectID     *int64                   `json:"subject_id"`
	ConfirmDetach bool                     `json:"confirm_detach"`
	Handovers     []SubjectHandoverRequest `json:"handovers"`
}

// AdminUserService mendefinisikan aturan bisnis kelola akun pengguna oleh admin (BE-02).
type AdminUserService interface {
	GetUserOptions() (*UserOptionsResponse, error)
	ListUsers(query ListUsersQuery) (*UserListResponse, error)
	GetUserByID(id int64) (*UserListItem, error)
	CreateUser(req CreateUserRequest) (*UserListItem, error)
	UpdateUser(id int64, req UpdateUserRequest) (*UserListItem, error)
	UpdateUserStatus(id int64, req UpdateUserStatusRequest) (*UserListItem, error)
	ResetPassword(id int64) (*ResetPasswordResponse, error)
	GetSubjectChangePreview(id int64) (*SubjectChangePreviewResponse, error)
	ChangeSubject(id int64, req ChangeSubjectRequest) (*UserListItem, error)
}

// ResetPasswordResponse adalah isi data untuk POST /admin/users/:id/reset-password.
// Password sementara hanya ditampilkan sekali ini; di database hanya tersimpan hash-nya.
type ResetPasswordResponse struct {
	TemporaryPassword  string `json:"temporary_password"`
	MustChangePassword bool   `json:"must_change_password"`
}

// temporaryPasswordLength adalah panjang password sementara hasil reset.
const temporaryPasswordLength = 12

// temporaryPasswordAlphabet sengaja membuang karakter mirip (0/O, 1/l/I)
// supaya mudah dibacakan admin ke pengguna.
const temporaryPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"

// generateTemporaryPassword membuat password acak aman (crypto/rand).
func generateTemporaryPassword() (string, error) {
	buf := make([]byte, temporaryPasswordLength)
	max := big.NewInt(int64(len(temporaryPasswordAlphabet)))
	for i := range buf {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		buf[i] = temporaryPasswordAlphabet[n.Int64()]
	}
	return string(buf), nil
}

// ResetPassword membuat password sementara acak untuk akun guru/siswa dan
// mewajibkan pengguna menggantinya saat login. Akun admin dijawab
// USER_NOT_FOUND, sama seperti endpoint admin lainnya.
func (s *adminUserService) ResetPassword(id int64) (*ResetPasswordResponse, error) {
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if user.Role == "admin" {
		return nil, ErrUserNotFound
	}

	tempPassword, err := generateTemporaryPassword()
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	if err := s.repo.ResetUserPassword(id, string(hash)); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &ResetPasswordResponse{TemporaryPassword: tempPassword, MustChangePassword: true}, nil
}

// findTeacherByUserID mengambil akun guru dari ID User. Akun non-guru
// dianggap tidak ditemukan karena endpoint ganti mapel hanya untuk guru.
func (s *adminUserService) findTeacherByUserID(id int64) (*model.User, error) {
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if user.Role != "teacher" || user.Teacher == nil {
		return nil, ErrTeacherNotFound
	}
	return user, nil
}

// GetSubjectChangePreview memperlihatkan kelas yang memakai mapel lama guru.
// Kelas tanpa tugas boleh dilepas; kelas yang sudah punya tugas wajib
// diserahterimakan ke guru aktif lain yang memegang mapel lama.
func (s *adminUserService) GetSubjectChangePreview(id int64) (*SubjectChangePreviewResponse, error) {
	user, err := s.findTeacherByUserID(id)
	if err != nil {
		return nil, err
	}

	impact, err := s.repo.GetTeacherSubjectChangeImpact(user.Teacher.ID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherSubjectNotFound) {
			return nil, ErrTeacherSubjectNotFound
		}
		return nil, err
	}

	replacements, err := s.repo.ListReplacementTeachers(impact.SubjectID, user.Teacher.ID)
	if err != nil {
		return nil, err
	}
	options := make([]ReplacementTeacherOption, 0, len(replacements))
	for _, teacher := range replacements {
		options = append(options, ReplacementTeacherOption{ID: teacher.ID, Name: teacher.Name})
	}

	result := &SubjectChangePreviewResponse{
		TeacherID:       user.Teacher.ID,
		TeacherName:     user.Teacher.Name,
		CurrentSubject:  SubjectBrief{ID: impact.SubjectID, Name: impact.SubjectName},
		AffectedClasses: make([]AffectedClass, 0, len(impact.Classes)),
		CanChange:       true,
	}
	for _, class := range impact.Classes {
		action := "detach"
		if class.AssignmentCount > 0 {
			action = "handover"
			if len(options) == 0 {
				result.CanChange = false
			}
		}

		result.AffectedClasses = append(result.AffectedClasses, AffectedClass{
			ClassSubjectID:      class.ClassSubjectID,
			ClassID:             class.ClassID,
			ClassName:           class.ClassName,
			AssignmentCount:     class.AssignmentCount,
			Action:              action,
			ReplacementTeachers: options,
		})
	}

	return result, nil
}

// ChangeSubject mengganti mapel guru setelah semua kelas lama diamankan:
// kelas bertugas diserahterimakan, kelas kosong dilepas dengan konfirmasi.
// Seluruh pemeriksaan dilakukan sebelum repository menulis, jadi satu isian
// yang salah membuat tidak ada data yang berubah.
func (s *adminUserService) ChangeSubject(id int64, req ChangeSubjectRequest) (*UserListItem, error) {
	if req.SubjectID == nil || *req.SubjectID < 1 {
		return nil, ErrSubjectRequired
	}
	newSubjectID := *req.SubjectID

	user, err := s.findTeacherByUserID(id)
	if err != nil {
		return nil, err
	}

	impact, err := s.repo.GetTeacherSubjectChangeImpact(user.Teacher.ID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherSubjectNotFound) {
			return nil, ErrTeacherSubjectNotFound
		}
		return nil, err
	}
	if impact.SubjectID == newSubjectID {
		return nil, ErrSubjectUnchanged
	}

	exists, err := s.repo.SubjectExists(newSubjectID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrSubjectNotFound
	}

	replacements, err := s.repo.ListReplacementTeachers(impact.SubjectID, user.Teacher.ID)
	if err != nil {
		return nil, err
	}
	validReplacement := make(map[int64]bool, len(replacements))
	for _, teacher := range replacements {
		validReplacement[teacher.ID] = true
	}

	affected := make(map[int64]repository.ClassSubjectImpact, len(impact.Classes))
	for _, class := range impact.Classes {
		affected[class.ClassSubjectID] = class
	}

	handovers := make([]repository.SubjectHandover, 0, len(req.Handovers))
	handled := make(map[int64]bool, len(req.Handovers))
	for _, handover := range req.Handovers {
		if _, ok := affected[handover.ClassSubjectID]; !ok {
			return nil, ErrClassSubjectNotFound
		}
		if handled[handover.ClassSubjectID] {
			return nil, ErrHandoverDuplicate
		}
		if !validReplacement[handover.ReplacementTeacherID] {
			return nil, ErrReplacementTeacherInvalid
		}

		handled[handover.ClassSubjectID] = true
		handovers = append(handovers, repository.SubjectHandover{
			ClassSubjectID:       handover.ClassSubjectID,
			ReplacementTeacherID: handover.ReplacementTeacherID,
		})
	}

	for _, class := range impact.Classes {
		if handled[class.ClassSubjectID] {
			continue
		}
		if class.AssignmentCount > 0 {
			return nil, ErrTeacherSubjectChangeRequired
		}
		if !req.ConfirmDetach {
			return nil, ErrSubjectChangeConfirmRequired
		}
	}

	if err := s.repo.ChangeTeacherSubject(user.Teacher.ID, newSubjectID, handovers); err != nil {
		switch {
		case errors.Is(err, repository.ErrTeacherSubjectNotFound):
			return nil, ErrTeacherSubjectNotFound
		case errors.Is(err, repository.ErrSubjectChangeHandoverRequired):
			return nil, ErrTeacherSubjectChangeRequired
		case errors.Is(err, repository.ErrClassSubjectNotFound):
			return nil, ErrClassSubjectNotFound
		case errors.Is(err, repository.ErrClassSubjectInUse):
			return nil, ErrClassSubjectInUse
		case errors.Is(err, repository.ErrReplacementTeacherInvalid):
			return nil, ErrReplacementTeacherInvalid
		}
		return nil, err
	}

	updated, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	item := toUserListItem(updated)
	return &item, nil
}

type adminUserService struct {
	repo repository.AdminUserRepository
}

// NewAdminUserService membuat instance baru AdminUserService.
func NewAdminUserService(repo repository.AdminUserRepository) AdminUserService {
	return &adminUserService{repo: repo}
}

// GetUserOptions mengambil daftar kelas dan mapel untuk pilihan form.
// Hasil kosong dikembalikan sebagai array kosong ([]), bukan null.
func (s *adminUserService) GetUserOptions() (*UserOptionsResponse, error) {
	classes, err := s.repo.ListClasses()
	if err != nil {
		return nil, err
	}

	subjects, err := s.repo.ListSubjects()
	if err != nil {
		return nil, err
	}

	result := &UserOptionsResponse{
		Classes:  make([]UserOption, 0, len(classes)),
		Subjects: make([]UserOption, 0, len(subjects)),
	}
	for _, c := range classes {
		result.Classes = append(result.Classes, UserOption{ID: c.ID, Name: c.Name})
	}
	for _, sub := range subjects {
		result.Subjects = append(result.Subjects, UserOption{ID: sub.ID, Name: sub.Name})
	}

	return result, nil
}

// ListUsers mengambil satu halaman daftar pengguna sesuai filter.
//
// Peran dan status divalidasi (nilai asing ditolak), sedangkan paginasi
// dinormalisasi (nilai aneh dikoreksi) supaya parameter kosong dari frontend
// tidak membuat halaman error.
func (s *adminUserService) ListUsers(query ListUsersQuery) (*UserListResponse, error) {
	query.Role = strings.ToLower(strings.TrimSpace(query.Role))
	query.Status = strings.ToLower(strings.TrimSpace(query.Status))
	query.Search = strings.TrimSpace(query.Search)

	if query.Role != "" && query.Role != "teacher" && query.Role != "student" {
		return nil, ErrInvalidRoleFilter
	}
	if query.Status != "" && query.Status != "active" && query.Status != "inactive" {
		return nil, ErrInvalidStatusFilter
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = defaultUserPageLimit
	}
	if query.Limit > maxUserPageLimit {
		query.Limit = maxUserPageLimit
	}

	filter := repository.AdminUserFilter{
		Role:   query.Role,
		Search: query.Search,
		Status: query.Status,
		Offset: (query.Page - 1) * query.Limit,
		Limit:  query.Limit,
	}

	total, err := s.repo.CountUsers(filter)
	if err != nil {
		return nil, err
	}

	users, err := s.repo.ListUsers(filter)
	if err != nil {
		return nil, err
	}

	result := &UserListResponse{
		Items: make([]UserListItem, 0, len(users)),
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}
	for i := range users {
		result.Items = append(result.Items, toUserListItem(&users[i]))
	}

	return result, nil
}

// GetUserByID mengambil satu pengguna berdasarkan ID.
//
// Akun admin sengaja dianggap "tidak ditemukan" karena halaman ini hanya
// mengelola guru dan siswa; detail admin tidak boleh dibuka lewat endpoint ini.
func (s *adminUserService) GetUserByID(id int64) (*UserListItem, error) {
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if user.Role == "admin" {
		return nil, ErrUserNotFound
	}

	item := toUserListItem(user)
	return &item, nil
}

// CreateUser membuat akun guru atau siswa baru.
//
// Aturan penting:
//   - role admin ditolak (ROLE_NOT_ALLOWED) karena admin tidak dibuat di sini;
//   - siswa wajib punya class_id, guru wajib punya subject_id;
//   - email disimpan huruf kecil supaya "Budi@..." dan "budi@..." dianggap sama;
//   - password di-hash bcrypt, tidak pernah disimpan sebagai teks asli.
func (s *adminUserService) CreateUser(req CreateUserRequest) (*UserListItem, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.ToLower(strings.TrimSpace(req.Role))

	if req.Name == "" {
		return nil, ErrNameRequired
	}
	if utf8.RuneCountInString(req.Name) > maxNameLength {
		return nil, ErrNameTooLong
	}
	if req.Email == "" {
		return nil, ErrEmailRequired
	}
	if utf8.RuneCountInString(req.Email) > maxEmailLength {
		return nil, ErrEmailTooLong
	}
	if !isValidEmail(req.Email) {
		return nil, ErrEmailInvalid
	}
	// Password sengaja tidak di-trim: spasi di awal/akhir adalah bagian dari
	// password yang dipilih admin.
	if req.Password == "" {
		return nil, ErrPasswordRequired
	}
	if utf8.RuneCountInString(req.Password) < minPasswordLength {
		return nil, ErrPasswordTooShort
	}
	if len(req.Password) > maxPasswordBytes {
		return nil, ErrPasswordTooLong
	}
	if req.Role == "" {
		return nil, ErrRoleRequired
	}
	if req.Role != "teacher" && req.Role != "student" {
		return nil, ErrRoleNotAllowed
	}

	data := repository.NewUserData{
		Name:               req.Name,
		Email:              req.Email,
		Role:               req.Role,
		IsActive:           true,
		MustChangePassword: true,
	}

	switch req.Role {
	case "student":
		if req.ClassID == nil || *req.ClassID < 1 {
			return nil, ErrClassRequired
		}
		exists, err := s.repo.ClassExists(*req.ClassID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrClassNotFound
		}
		data.ClassID = *req.ClassID

	case "teacher":
		if req.SubjectID == nil || *req.SubjectID < 1 {
			return nil, ErrSubjectRequired
		}
		exists, err := s.repo.SubjectExists(*req.SubjectID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrSubjectNotFound
		}
		data.SubjectID = *req.SubjectID
	}

	exists, err := s.repo.EmailExists(data.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailAlreadyUsed
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	data.PasswordHash = string(hash)

	user, err := s.repo.CreateUser(data)
	if err != nil {
		// Bisa terjadi kalau ada request lain memakai email yang sama tepat
		// setelah pemeriksaan di atas (race condition).
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ErrEmailAlreadyUsed
		}
		return nil, err
	}

	item := toUserListItem(user)
	return &item, nil
}

// UpdateUser mengubah nama, email, dan kelas/mapel pengguna.
//
// Peran diambil dari data lama dan tidak pernah dari request, jadi akun guru
// tidak bisa berubah menjadi siswa (atau sebaliknya) lewat endpoint ini.
// Kelas/mapel diperlakukan sebagai "pindah": data keanggotaan lama diperbarui.
func (s *adminUserService) UpdateUser(id int64, req UpdateUserRequest) (*UserListItem, error) {
	user, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// Akun admin tidak dikelola di halaman ini, jadi dianggap tidak ada.
	if user.Role == "admin" {
		return nil, ErrUserNotFound
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Name == "" {
		return nil, ErrNameRequired
	}
	if utf8.RuneCountInString(req.Name) > maxNameLength {
		return nil, ErrNameTooLong
	}
	if req.Email == "" {
		return nil, ErrEmailRequired
	}
	if utf8.RuneCountInString(req.Email) > maxEmailLength {
		return nil, ErrEmailTooLong
	}
	if !isValidEmail(req.Email) {
		return nil, ErrEmailInvalid
	}

	data := repository.UpdateUserData{
		Name:  req.Name,
		Email: req.Email,
		Role:  user.Role,
	}

	switch user.Role {
	case "student":
		if req.ClassID == nil || *req.ClassID < 1 {
			return nil, ErrClassRequired
		}
		exists, err := s.repo.ClassExists(*req.ClassID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrClassNotFound
		}
		data.ClassID = *req.ClassID

	case "teacher":
		if req.SubjectID == nil || *req.SubjectID < 1 {
			return nil, ErrSubjectRequired
		}
		exists, err := s.repo.SubjectExists(*req.SubjectID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrSubjectNotFound
		}
		data.SubjectID = *req.SubjectID
	}

	// Kecualikan ID sendiri: menyimpan ulang email yang sama bukan bentrok.
	exists, err := s.repo.EmailExistsExcept(req.Email, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailAlreadyUsed
	}

	updated, err := s.repo.UpdateUser(id, data)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ErrEmailAlreadyUsed
		}
		if errors.Is(err, repository.ErrTeacherSubjectInUse) {
			return nil, ErrTeacherSubjectInUse
		}
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	item := toUserListItem(updated)
	return &item, nil
}

// UpdateUserStatus mengaktifkan atau menonaktifkan akun guru/siswa.
//
// Akun tidak dihapus supaya nilai dan riwayat tugas tetap tersimpan. Akun
// admin tetap tersembunyi dari endpoint ini dan dijawab USER_NOT_FOUND.
func (s *adminUserService) UpdateUserStatus(id int64, req UpdateUserStatusRequest) (*UserListItem, error) {
	if req.IsActive == nil {
		return nil, ErrStatusRequired
	}

	user, err := s.repo.FindUserByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if user.Role == "admin" {
		return nil, ErrUserNotFound
	}

	updated, err := s.repo.UpdateUserStatus(id, *req.IsActive)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	item := toUserListItem(updated)
	return &item, nil
}

// isValidEmail memastikan email berbentuk satu alamat saja (bukan
// "Nama <email>") dan tidak mengandung spasi.
func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email && !strings.ContainsAny(email, " \t\r\n")
}

// toUserListItem mengubah model User (beserta profil yang sudah di-preload)
// menjadi bentuk yang aman dikirim ke frontend. Password tidak pernah ikut.
func toUserListItem(user *model.User) UserListItem {
	item := UserListItem{
		ID:                 user.ID,
		Name:               resolveUserName(user),
		Email:              user.Email,
		Role:               user.Role,
		IsActive:           user.IsActive,
		MustChangePassword: user.MustChangePassword,
	}

	// ID profil Student berbeda dari ID akun User. Endpoint keanggotaan kelas
	// memakai ID profil, jadi ID itu ikut dikirim agar frontend tidak salah
	// mengirim ID akun.
	if user.Student != nil {
		studentID := user.Student.ID
		item.StudentID = &studentID
	}

	if user.Student != nil && len(user.Student.ClassStudents) > 0 {
		classStudent := user.Student.ClassStudents[0]
		classID := classStudent.ClassID
		className := classStudent.Class.Name
		item.ClassID = &classID
		item.ClassName = &className
	}

	if user.Teacher != nil && len(user.Teacher.TeacherSubjects) > 0 {
		teacherSubject := user.Teacher.TeacherSubjects[0]
		subjectID := teacherSubject.SubjectID
		subjectName := teacherSubject.Subject.Name
		item.SubjectID = &subjectID
		item.SubjectName = &subjectName
	}

	return item
}
