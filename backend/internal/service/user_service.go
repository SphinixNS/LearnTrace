package service

import (
	"backend/internal/repository"
)

type UserListItem struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"` // Aktif | Nonaktif
	Context   string    `json:"context"` // Nama Kelas (untuk Siswa) atau Mapel (untuk Guru)
	IsActive  bool      `json:"is_active"`
	CreatedAt string    `json:"created_at"`
}

type UserListResponse struct {
	Users []UserListItem `json:"users"`
	Total int64          `json:"total"`
}

type UserService interface {
	GetUsers(filters repository.UserFilters) (*UserListResponse, error)
	ToggleUserStatus(id int64) error
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetUsers(filters repository.UserFilters) (*UserListResponse, error) {
	users, total, err := s.userRepo.FindAll(filters)
	if err != nil {
		return nil, err
	}

	items := make([]UserListItem, len(users))
	for i, u := range users {
		name := u.Email
		context := "-"

		if u.Role == "admin" && u.Admin != nil {
			name = u.Admin.Name
		} else if u.Role == "teacher" && u.Teacher != nil {
			name = u.Teacher.Name
			if len(u.Teacher.TeacherSubjects) > 0 {
				context = u.Teacher.TeacherSubjects[0].Subject.Name
			}
		} else if u.Role == "student" && u.Student != nil {
			name = u.Student.Name
			if len(u.Student.ClassStudents) > 0 {
				context = u.Student.ClassStudents[0].Class.Name
			} else {
				context = "Belum ada kelas"
			}
		}

		status := "Aktif"
		if !u.IsActive {
			status = "Nonaktif"
		}

		items[i] = UserListItem{
			ID:        u.ID,
			Name:      name,
			Email:     u.Email,
			Role:      u.Role,
			Status:    status,
			Context:   context,
			IsActive:  u.IsActive,
			CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return &UserListResponse{
		Users: items,
		Total: total,
	}, nil
}

func (s *userService) ToggleUserStatus(id int64) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	user.IsActive = !user.IsActive
	return s.userRepo.Update(user)
}
