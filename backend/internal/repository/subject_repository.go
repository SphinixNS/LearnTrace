package repository

import (
	"backend/internal/model"
	"errors"

	"gorm.io/gorm"
)

type SubjectRepository interface {
	FindAll() ([]SubjectWithStats, error)
	FindByID(id int64) (*model.Subject, error)
	Create(subject *model.Subject) error
	Update(subject *model.Subject) error
	Delete(id int64) error
	IsUsedByClass(id int64) (bool, error)
}

type SubjectWithStats struct {
	model.Subject
	TeacherCount int64  `gorm:"column:teacher_count"`
	ClassCount   int64  `gorm:"column:class_count"`
	MainTeacher  string `gorm:"column:main_teacher"`
}

type gormSubjectRepository struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) SubjectRepository {
	return &gormSubjectRepository{db: db}
}

func (r *gormSubjectRepository) FindAll() ([]SubjectWithStats, error) {
	var results []SubjectWithStats
	
	// Query to get subjects with teacher count, class count, and one teacher name for display
	err := r.db.Model(&model.Subject{}).
		Select("Subject.*, " +
			"(SELECT COUNT(DISTINCT teacher_id) FROM TeacherSubject WHERE subject_id = Subject.id) as teacher_count, " +
			"(SELECT COUNT(DISTINCT class_id) FROM ClassSubject WHERE subject_id = Subject.id) as class_count, " +
			"(SELECT Teacher.name FROM Teacher JOIN TeacherSubject ON Teacher.id = TeacherSubject.teacher_id WHERE TeacherSubject.subject_id = Subject.id LIMIT 1) as main_teacher").
		Find(&results).Error
		
	return results, err
}

func (r *gormSubjectRepository) FindByID(id int64) (*model.Subject, error) {
	var subject model.Subject
	err := r.db.First(&subject, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("mapel tidak ditemukan")
		}
		return nil, err
	}
	return &subject, nil
}

func (r *gormSubjectRepository) Create(subject *model.Subject) error {
	return r.db.Create(subject).Error
}

func (r *gormSubjectRepository) Update(subject *model.Subject) error {
	return r.db.Save(subject).Error
}

func (r *gormSubjectRepository) Delete(id int64) error {
	return r.db.Delete(&model.Subject{}, id).Error
}

func (r *gormSubjectRepository) IsUsedByClass(id int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.ClassSubject{}).Where("subject_id = ?", id).Count(&count).Error
	return count > 0, err
}
