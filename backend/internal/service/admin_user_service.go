package service

import (
	"errors"
	"strings"

	"backend/internal/model"
	"backend/internal/repository"
)

// Batas paginasi daftar pengguna. Nilai limit di atas batas dipotong supaya
// satu permintaan tidak menarik seluruh tabel.
const (
	defaultUserPageLimit = 10
	maxUserPageLimit     = 100
)

// Kesalahan filter yang tidak sah. Handler mengubahnya menjadi HTTP 400
// dengan kode VALIDATION_ERROR.
var (
	ErrInvalidRoleFilter   = errors.New("filter role hanya boleh teacher atau student")
	ErrInvalidStatusFilter = errors.New("filter status hanya boleh active atau inactive")
	ErrUserNotFound        = errors.New("pengguna tidak ditemukan")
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
