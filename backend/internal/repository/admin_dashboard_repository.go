package repository

import (
	"time"

	"backend/internal/model"
	"gorm.io/gorm"
)

type AdminDashboardCounts struct {
	TotalUsers    int64 `json:"total_users"`
	TotalTeachers int64 `json:"total_teachers"`
	TotalStudents int64 `json:"total_students"`
	TotalClasses  int64 `json:"total_classes"`
	TotalSubjects int64 `json:"total_subjects"`
	ActiveUsers   int64 `json:"active_users"`
	InactiveUsers int64 `json:"inactive_users"`
}

type AdminDashboardWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type AdminRecentUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminDashboardSnapshot struct {
	AdminDashboardCounts
	Warnings    []AdminDashboardWarning `json:"warnings"`
	RecentUsers []AdminRecentUser       `json:"recent_users"`
}

type AdminDashboardRepository interface {
	GetAdminDashboard() (*AdminDashboardSnapshot, error)
}

type gormAdminDashboardRepository struct{ db *gorm.DB }

func NewAdminDashboardRepository(db *gorm.DB) AdminDashboardRepository {
	return &gormAdminDashboardRepository{db: db}
}

func (r *gormAdminDashboardRepository) GetAdminDashboard() (*AdminDashboardSnapshot, error) {
	snapshot := &AdminDashboardSnapshot{
		Warnings:    []AdminDashboardWarning{},
		RecentUsers: []AdminRecentUser{},
	}
	if err := r.db.Model(&model.User{}).Count(&snapshot.TotalUsers).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.User{}).Where("role = ?", "teacher").Count(&snapshot.TotalTeachers).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.User{}).Where("role = ?", "student").Count(&snapshot.TotalStudents).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.Class{}).Count(&snapshot.TotalClasses).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.Subject{}).Count(&snapshot.TotalSubjects).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.User{}).Where("is_active = ?", true).Count(&snapshot.ActiveUsers).Error; err != nil {
		return nil, err
	}
	if err := r.db.Model(&model.User{}).Where("is_active = ?", false).Count(&snapshot.InactiveUsers).Error; err != nil {
		return nil, err
	}

	var studentsWithoutClass int64
	if err := r.db.Table("`User` u").Joins("JOIN Student s ON s.user_id = u.id").Joins("LEFT JOIN ClassStudent cs ON cs.student_id = s.id").Where("u.role = ? AND cs.id IS NULL", "student").Count(&studentsWithoutClass).Error; err != nil {
		return nil, err
	}
	if studentsWithoutClass > 0 {
		snapshot.Warnings = append(snapshot.Warnings, AdminDashboardWarning{Code: "STUDENTS_WITHOUT_CLASS", Message: "Ada siswa yang belum ditempatkan di kelas."})
	}

	var teachersWithoutSubject int64
	if err := r.db.Table("`User` u").Joins("JOIN Teacher t ON t.user_id = u.id").Joins("LEFT JOIN TeacherSubject ts ON ts.teacher_id = t.id").Where("u.role = ? AND ts.id IS NULL", "teacher").Count(&teachersWithoutSubject).Error; err != nil {
		return nil, err
	}
	if teachersWithoutSubject > 0 {
		snapshot.Warnings = append(snapshot.Warnings, AdminDashboardWarning{Code: "TEACHERS_WITHOUT_SUBJECT", Message: "Ada guru yang belum memiliki mapel."})
	}

	var classesWithoutSubject int64
	if err := r.db.Table("`Class` c").Joins("LEFT JOIN ClassSubject cs ON cs.class_id = c.id").Where("cs.id IS NULL").Count(&classesWithoutSubject).Error; err != nil {
		return nil, err
	}
	if classesWithoutSubject > 0 {
		snapshot.Warnings = append(snapshot.Warnings, AdminDashboardWarning{Code: "CLASSES_WITHOUT_SUBJECT", Message: "Ada kelas yang belum memiliki mapel."})
	}

	var users []model.User
	if err := r.db.Preload("Teacher").Preload("Student").Preload("Admin").Order("created_at DESC, id DESC").Limit(5).Find(&users).Error; err != nil {
		return nil, err
	}
	for _, user := range users {
		name := ""
		if user.Student != nil {
			name = user.Student.Name
		} else if user.Teacher != nil {
			name = user.Teacher.Name
		} else if user.Admin != nil {
			name = user.Admin.Name
		}
		snapshot.RecentUsers = append(snapshot.RecentUsers, AdminRecentUser{ID: user.ID, Name: name, Role: user.Role, CreatedAt: user.CreatedAt})
	}
	return snapshot, nil
}
