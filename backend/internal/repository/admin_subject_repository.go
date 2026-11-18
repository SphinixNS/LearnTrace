package repository

import (
	"errors"
	"strings"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

// Sentinel errors untuk operasi repository mapel dan penautan guru (BE-04).
var (
	ErrDuplicateSubjectName      = errors.New("nama mata pelajaran sudah digunakan")
	ErrSubjectNotFound           = errors.New("mata pelajaran tidak ditemukan")
	ErrSubjectInUse              = errors.New("mata pelajaran masih digunakan oleh guru atau kelas")
	ErrClassNotFound             = errors.New("kelas tidak ditemukan")
	ErrTeacherNotFound           = errors.New("guru tidak ditemukan")
	ErrTeacherSubjectMismatch    = errors.New("guru yang dipilih bukan pemegang mata pelajaran tersebut")
	ErrClassSubjectAlreadyExists = errors.New("mata pelajaran sudah ditautkan ke kelas ini")
)

// SubjectFilter menentukan parameter pencarian dan paginasi daftar mata pelajaran.
type SubjectFilter struct {
	Search string
	Limit  int
	Offset int
}

// SubjectItem adalah ringkasan data mata pelajaran untuk daftar.
type SubjectItem struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	TeacherCount int64     `json:"teacher_count"`
	ClassCount   int64     `json:"class_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SubjectTeacherItem adalah guru yang memegang mapel tertentu beserta jumlah kelas yang diajar.
type SubjectTeacherItem struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ClassCount int64  `json:"class_count"`
}

// SubjectDetail adalah detail mata pelajaran lengkap dengan daftar guru pemegang mapel.
type SubjectDetail struct {
	ID           int64                `json:"id"`
	Name         string               `json:"name"`
	TeacherCount int64                `json:"teacher_count"`
	ClassCount   int64                `json:"class_count"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Teachers     []SubjectTeacherItem `json:"teachers"`
}

// TeacherOptionItem adalah pilihan guru untuk penautan kelas-mapel.
type TeacherOptionItem struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	SubjectID   *int64  `json:"subject_id"`
	SubjectName *string `json:"subject_name"`
	ClassCount  int64   `json:"class_count"`
}

// ClassSubjectFilter menentukan filter daftar penautan kelas-mapel.
type ClassSubjectFilter struct {
	ClassID int64
	Limit   int
	Offset  int
}

// ClassSubjectItem adalah representasi baris ClassSubject untuk respons API.
type ClassSubjectItem struct {
	ID          int64     `json:"id"`
	ClassID     int64     `json:"class_id"`
	ClassName   string    `json:"class_name"`
	SubjectID   int64     `json:"subject_id"`
	SubjectName string    `json:"subject_name"`
	TeacherID   int64     `json:"teacher_id"`
	TeacherName string    `json:"teacher_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AdminSubjectRepository mendefinisikan kontrak akses database untuk BE-04.
type AdminSubjectRepository interface {
	// Mapel (Subject)
	ListSubjects(filter SubjectFilter) ([]SubjectItem, int64, error)
	GetSubjectByID(id int64) (*SubjectDetail, error)
	FindSubjectByName(name string) (*model.Subject, error)
	CreateSubject(name string) (*SubjectItem, error)
	UpdateSubject(id int64, name string) (*SubjectItem, error)
	DeleteSubject(id int64) error

	// Pilihan Guru
	ListTeacherOptions() ([]TeacherOptionItem, error)

	// Penautan Kelas - Mapel (ClassSubject)
	ListClassSubjects(filter ClassSubjectFilter) ([]ClassSubjectItem, int64, error)
	CreateClassSubject(classID, subjectID, teacherID int64) (*ClassSubjectItem, error)
	DeleteClassSubject(id int64) error
}

type gormAdminSubjectRepository struct {
	db *gorm.DB
}

// NewAdminSubjectRepository membuat implementasi AdminSubjectRepository berbasis GORM.
func NewAdminSubjectRepository(db *gorm.DB) AdminSubjectRepository {
	return &gormAdminSubjectRepository{db: db}
}

func (r *gormAdminSubjectRepository) ListSubjects(filter SubjectFilter) ([]SubjectItem, int64, error) {
	query := r.db.Model(&model.Subject{})
	if filter.Search != "" {
		escaped := escapeLike(filter.Search)
		query = query.Where("`subject`.name LIKE ?", "%"+escaped+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []SubjectItem{}, 0, nil
	}

	var items []SubjectItem
	err := query.Select(
		"`subject`.id",
		"`subject`.name",
		"`subject`.created_at",
		"`subject`.updated_at",
		"(SELECT COUNT(DISTINCT ts.teacher_id) FROM teachersubject ts WHERE ts.subject_id = `subject`.id) AS teacher_count",
		"(SELECT COUNT(DISTINCT cs.class_id) FROM classsubject cs WHERE cs.subject_id = `subject`.id) AS class_count",
	).Order("`subject`.id ASC").Offset(filter.Offset).Limit(filter.Limit).Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}

	if items == nil {
		items = []SubjectItem{}
	}
	return items, total, nil
}

func (r *gormAdminSubjectRepository) GetSubjectByID(id int64) (*SubjectDetail, error) {
	var item SubjectItem
	err := r.db.Model(&model.Subject{}).
		Select(
			"`subject`.id",
			"`subject`.name",
			"`subject`.created_at",
			"`subject`.updated_at",
			"(SELECT COUNT(DISTINCT ts.teacher_id) FROM teachersubject ts WHERE ts.subject_id = `subject`.id) AS teacher_count",
			"(SELECT COUNT(DISTINCT cs.class_id) FROM classsubject cs WHERE cs.subject_id = `subject`.id) AS class_count",
		).
		Where("`subject`.id = ?", id).
		Scan(&item).Error
	if err != nil {
		return nil, err
	}
	if item.ID == 0 {
		return nil, ErrSubjectNotFound
	}

	var teachers []SubjectTeacherItem
	err = r.db.Table("teachersubject ts").
		Select(
			"t.id",
			"t.name",
			"(SELECT COUNT(cs.id) FROM classsubject cs WHERE cs.teacher_id = t.id AND cs.subject_id = ts.subject_id) AS class_count",
		).
		Joins("JOIN teacher t ON t.id = ts.teacher_id").
		Where("ts.subject_id = ?", id).
		Order("t.name ASC").
		Scan(&teachers).Error
	if err != nil {
		return nil, err
	}
	if teachers == nil {
		teachers = []SubjectTeacherItem{}
	}

	return &SubjectDetail{
		ID:           item.ID,
		Name:         item.Name,
		TeacherCount: item.TeacherCount,
		ClassCount:   item.ClassCount,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
		Teachers:     teachers,
	}, nil
}

func (r *gormAdminSubjectRepository) FindSubjectByName(name string) (*model.Subject, error) {
	var sub model.Subject
	if err := r.db.Where("LOWER(name) = ?", strings.ToLower(name)).First(&sub).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}
	return &sub, nil
}

func (r *gormAdminSubjectRepository) CreateSubject(name string) (*SubjectItem, error) {
	sub := model.Subject{
		Name: name,
	}
	if err := r.db.Create(&sub).Error; err != nil {
		if mysqlErrorNumber(err) == mysqlDuplicateEntry {
			return nil, ErrDuplicateSubjectName
		}
		return nil, err
	}
	return &SubjectItem{
		ID:           sub.ID,
		Name:         sub.Name,
		TeacherCount: 0,
		ClassCount:   0,
		CreatedAt:    sub.CreatedAt,
		UpdatedAt:    sub.UpdatedAt,
	}, nil
}

func (r *gormAdminSubjectRepository) UpdateSubject(id int64, name string) (*SubjectItem, error) {
	var current model.Subject
	if err := r.db.First(&current, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}

	if current.Name == name {
		detail, err := r.GetSubjectByID(id)
		if err != nil {
			return nil, err
		}
		return &SubjectItem{
			ID:           detail.ID,
			Name:         detail.Name,
			TeacherCount: detail.TeacherCount,
			ClassCount:   detail.ClassCount,
			CreatedAt:    detail.CreatedAt,
			UpdatedAt:    detail.UpdatedAt,
		}, nil
	}

	current.Name = name
	if err := r.db.Save(&current).Error; err != nil {
		if mysqlErrorNumber(err) == mysqlDuplicateEntry {
			return nil, ErrDuplicateSubjectName
		}
		return nil, err
	}

	detail, err := r.GetSubjectByID(id)
	if err != nil {
		return nil, err
	}
	return &SubjectItem{
		ID:           detail.ID,
		Name:         detail.Name,
		TeacherCount: detail.TeacherCount,
		ClassCount:   detail.ClassCount,
		CreatedAt:    detail.CreatedAt,
		UpdatedAt:    detail.UpdatedAt,
	}, nil
}

func (r *gormAdminSubjectRepository) DeleteSubject(id int64) error {
	var sub model.Subject
	if err := r.db.First(&sub, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSubjectNotFound
		}
		return err
	}

	var teacherCount, classCount int64
	if err := r.db.Model(&model.TeacherSubject{}).Where("subject_id = ?", id).Count(&teacherCount).Error; err != nil {
		return err
	}
	if err := r.db.Model(&model.ClassSubject{}).Where("subject_id = ?", id).Count(&classCount).Error; err != nil {
		return err
	}
	if teacherCount > 0 || classCount > 0 {
		return ErrSubjectInUse
	}

	result := r.db.Delete(&model.Subject{}, id)
	if result.Error != nil {
		if mysqlErrorNumber(result.Error) == mysqlRowIsReferenced {
			return ErrSubjectInUse
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrSubjectNotFound
	}
	return nil
}

func (r *gormAdminSubjectRepository) ListTeacherOptions() ([]TeacherOptionItem, error) {
	type row struct {
		ID          int64   `gorm:"column:id"`
		Name        string  `gorm:"column:name"`
		SubjectID   *int64  `gorm:"column:subject_id"`
		SubjectName *string `gorm:"column:subject_name"`
		ClassCount  int64   `gorm:"column:class_count"`
	}

	var rows []row
	err := r.db.Table("teacher t").
		Select(
			"t.id",
			"t.name",
			"s.id AS subject_id",
			"s.name AS subject_name",
			"(SELECT COUNT(cs.id) FROM classsubject cs WHERE cs.teacher_id = t.id) AS class_count",
		).
		Joins("JOIN `user` u ON u.id = t.user_id").
		Joins("LEFT JOIN teachersubject ts ON ts.teacher_id = t.id").
		Joins("LEFT JOIN `subject` s ON s.id = ts.subject_id").
		Where("u.is_active = ?", true).
		Order("t.name ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	items := make([]TeacherOptionItem, 0, len(rows))
	for _, rw := range rows {
		items = append(items, TeacherOptionItem{
			ID:          rw.ID,
			Name:        rw.Name,
			SubjectID:   rw.SubjectID,
			SubjectName: rw.SubjectName,
			ClassCount:  rw.ClassCount,
		})
	}
	return items, nil
}

func (r *gormAdminSubjectRepository) ListClassSubjects(filter ClassSubjectFilter) ([]ClassSubjectItem, int64, error) {
	query := r.db.Table("classsubject cs").
		Joins("JOIN class c ON c.id = cs.class_id").
		Joins("JOIN `subject` s ON s.id = cs.subject_id").
		Joins("JOIN teacher t ON t.id = cs.teacher_id")

	if filter.ClassID > 0 {
		query = query.Where("cs.class_id = ?", filter.ClassID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []ClassSubjectItem{}, 0, nil
	}

	var items []ClassSubjectItem
	err := query.Select(
		"cs.id",
		"cs.class_id",
		"c.name AS class_name",
		"cs.subject_id",
		"s.name AS subject_name",
		"cs.teacher_id",
		"t.name AS teacher_name",
		"cs.created_at",
		"cs.updated_at",
	).Order("cs.id ASC").Offset(filter.Offset).Limit(filter.Limit).Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}

	if items == nil {
		items = []ClassSubjectItem{}
	}
	return items, total, nil
}

func (r *gormAdminSubjectRepository) CreateClassSubject(classID, subjectID, teacherID int64) (*ClassSubjectItem, error) {
	// 1. Periksa keberadaan kelas
	var class model.Class
	if err := r.db.First(&class, classID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	// 2. Periksa keberadaan mapel
	var subject model.Subject
	if err := r.db.First(&subject, subjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}

	// 3. Periksa keberadaan guru
	var teacher model.Teacher
	if err := r.db.First(&teacher, teacherID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeacherNotFound
		}
		return nil, err
	}

	// 4. Periksa apakah guru tersebut memegang mapel ini
	var ts model.TeacherSubject
	if err := r.db.Where("teacher_id = ? AND subject_id = ?", teacherID, subjectID).First(&ts).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeacherSubjectMismatch
		}
		return nil, err
	}

	// 5. Periksa apakah mapel sudah ditautkan ke kelas ini
	var existing model.ClassSubject
	err := r.db.Where("class_id = ? AND subject_id = ?", classID, subjectID).First(&existing).Error
	if err == nil {
		return nil, ErrClassSubjectAlreadyExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 6. Buat baris ClassSubject
	cs := model.ClassSubject{
		ClassID:   classID,
		SubjectID: subjectID,
		TeacherID: teacherID,
	}
	if err := r.db.Create(&cs).Error; err != nil {
		if mysqlErrorNumber(err) == mysqlDuplicateEntry {
			return nil, ErrClassSubjectAlreadyExists
		}
		if mysqlErrorNumber(err) == mysqlNoReferencedRow {
			return nil, ErrTeacherSubjectMismatch
		}
		return nil, err
	}

	return &ClassSubjectItem{
		ID:          cs.ID,
		ClassID:     class.ID,
		ClassName:   class.Name,
		SubjectID:   subject.ID,
		SubjectName: subject.Name,
		TeacherID:   teacher.ID,
		TeacherName: teacher.Name,
		CreatedAt:   cs.CreatedAt,
		UpdatedAt:   cs.UpdatedAt,
	}, nil
}

func (r *gormAdminSubjectRepository) DeleteClassSubject(id int64) error {
	var cs model.ClassSubject
	if err := r.db.First(&cs, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrClassSubjectNotFound
		}
		return err
	}

	// Periksa apakah penautan masih memiliki tugas
	var assignmentCount int64
	if err := r.db.Model(&model.Assignment{}).Where("class_subject_id = ?", id).Count(&assignmentCount).Error; err != nil {
		return err
	}
	if assignmentCount > 0 {
		return ErrClassSubjectInUse
	}

	result := r.db.Delete(&model.ClassSubject{}, id)
	if result.Error != nil {
		if mysqlErrorNumber(result.Error) == mysqlRowIsReferenced {
			return ErrClassSubjectInUse
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrClassSubjectNotFound
	}
	return nil
}
