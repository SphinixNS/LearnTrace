package service

import "backend/internal/repository"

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

// AdminUserService mendefinisikan aturan bisnis kelola akun pengguna oleh admin (BE-02).
type AdminUserService interface {
	GetUserOptions() (*UserOptionsResponse, error)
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
