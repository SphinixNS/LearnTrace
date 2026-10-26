package repository

import (
	"backend/internal/model"

	"gorm.io/gorm"
)

// AdminRepository mendefinisikan kontrak operasi database untuk kebutuhan admin.
type AdminRepository interface {
	CountStudents() (int64, error)
	CountTeachers() (int64, error)
	CountClasses() (int64, error)
	CountSubjects() (int64, error)
	CountActiveAssignments() (int64, error)
	GetLatestAuditLogs(limit int) ([]model.AuditLog, error)
	GetStudentsWithoutClassCount() (int64, error)
	GetClassesWithoutSubjects() ([]model.Class, error)
	GetInactiveTeachersWithClasses() ([]model.Teacher, error)
}

type gormAdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &gormAdminRepository{db: db}
}

func (r *gormAdminRepository) CountStudents() (int64, error) {
	var count int64
	err := r.db.Model(&model.Student{}).Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) CountTeachers() (int64, error) {
	var count int64
	err := r.db.Model(&model.Teacher{}).Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) CountClasses() (int64, error) {
	var count int64
	err := r.db.Model(&model.Class{}).Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) CountSubjects() (int64, error) {
	var count int64
	err := r.db.Model(&model.Subject{}).Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) CountActiveAssignments() (int64, error) {
	var count int64
	err := r.db.Model(&model.Assignment{}).Where("status = ?", "published").Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) GetLatestAuditLogs(limit int) ([]model.AuditLog, error) {
	var logs []model.AuditLog
	err := r.db.Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

func (r *gormAdminRepository) GetStudentsWithoutClassCount() (int64, error) {
	var count int64
	err := r.db.Model(&model.Student{}).
		Where("id NOT IN (?)", r.db.Model(&model.ClassStudent{}).Select("student_id")).
		Count(&count).Error
	return count, err
}

func (r *gormAdminRepository) GetClassesWithoutSubjects() ([]model.Class, error) {
	var classes []model.Class
	err := r.db.
		Where("id NOT IN (?)", r.db.Model(&model.ClassSubject{}).Select("class_id")).
		Find(&classes).Error
	return classes, err
}

func (r *gormAdminRepository) GetInactiveTeachersWithClasses() ([]model.Teacher, error) {
	var teachers []model.Teacher
	err := r.db.
		Joins("JOIN User ON User.id = Teacher.user_id").
		Where("User.is_active = ?", false).
		Where("Teacher.id IN (?)", r.db.Model(&model.ClassSubject{}).Select("teacher_id")).
		Find(&teachers).Error
	return teachers, err
}
