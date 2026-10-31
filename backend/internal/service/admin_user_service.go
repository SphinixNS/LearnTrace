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
	defaultUserPageLimit = 10
	maxUserPageLimit     = 100
	minPasswordLength    = 8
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
	ErrEmailRequired    = errors.New("email wajib diisi")
	ErrEmailInvalid     = errors.New("format email tidak valid")
	ErrPasswordRequired = errors.New("password wajib diisi")
	ErrPasswordTooShort = errors.New("password minimal 8 karakter")
	ErrRoleRequired     = errors.New("role wajib diisi")
	ErrRoleNotAllowed   = errors.New("role hanya boleh teacher atau student")
	ErrClassRequired    = errors.New("siswa wajib memiliki kelas")
	ErrSubjectRequired  = errors.New("guru wajib memiliki mapel")
	ErrClassNotFound    = errors.New("kelas tidak ditemukan")
	ErrSubjectNotFound  = errors.New("mata pelajaran tidak ditemukan")
	ErrEmailAlreadyUsed = errors.New("email sudah dipakai akun lain")

	ErrTeacherSubjectInUse = errors.New("guru sudah terhubung ke kelas lewat mapel lama, lepaskan dulu dari kelas tersebut")

	ErrStatusRequired = errors.New("status is_active wajib diisi")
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

// AdminUserService mendefinisikan aturan bisnis kelola akun pengguna oleh admin (BE-02).
type AdminUserService interface {
	GetUserOptions() (*UserOptionsResponse, error)
	ListUsers(query ListUsersQuery) (*UserListResponse, error)
	GetUserByID(id int64) (*UserListItem, error)
	CreateUser(req CreateUserRequest) (*UserListItem, error)
	UpdateUser(id int64, req UpdateUserRequest) (*UserListItem, error)
	UpdateUserStatus(id int64, req UpdateUserStatusRequest) (*UserListItem, error)
	ResetPassword(id int64) (*ResetPasswordResponse, error)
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
	if req.Email == "" {
		return nil, ErrEmailRequired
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
	if req.Email == "" {
		return nil, ErrEmailRequired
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
