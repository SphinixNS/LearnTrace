package repository

import (
	"errors"
	"time"

	"backend/internal/model"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrDuplicateClassName    = errors.New("nama kelas sudah dipakai")
	ErrClassNotEmpty         = errors.New("kelas masih berisi siswa atau sudah memiliki tugas")
	ErrStudentNotFound       = errors.New("siswa tidak ditemukan")
	ErrStudentAlreadyInClass = errors.New("siswa sudah terdaftar di kelas ini")
	ErrStudentHasClass       = errors.New("siswa sudah memiliki kelas lain")
	ErrStudentNotInClass     = errors.New("siswa tidak terdaftar di kelas ini")
)

type AdminClassFilter struct {
	Search string
	Offset int
	Limit  int
}

type AdminClassSummary struct {
	ID           int64
	Name         string
	StudentCount int64
	SubjectCount int64
	CreatedAt    time.Time
}

type AdminClassRepository interface {
	ListClassSummaries(filter AdminClassFilter) ([]AdminClassSummary, error)
	CountClasses(search string) (int64, error)
	CreateClass(name string) (*model.Class, error)
	UpdateClass(id int64, name string) (*model.Class, error)
	FindClassByID(id int64) (*model.Class, error)
	DeleteClass(id int64) error
	AddStudentToClass(classID, studentID int64, move bool) error
	RemoveStudentFromClass(classID, studentID int64) error
}

type gormAdminClassRepository struct {
	db *gorm.DB
}

func NewAdminClassRepository(db *gorm.DB) AdminClassRepository {
	return &gormAdminClassRepository{db: db}
}

func (r *gormAdminClassRepository) ListClassSummaries(filter AdminClassFilter) ([]AdminClassSummary, error) {
	var classes []AdminClassSummary
	query := r.classQuery(filter.Search).
		Select(
			"`class`.id, `class`.name, `class`.created_at, " +
				"COUNT(DISTINCT `classstudent`.student_id) AS student_count, " +
				"COUNT(DISTINCT `classsubject`.subject_id) AS subject_count",
		).
		Joins("LEFT JOIN `classstudent` ON `classstudent`.class_id = `class`.id").
		Joins("LEFT JOIN `classsubject` ON `classsubject`.class_id = `class`.id").
		Group("`class`.id, `class`.name, `class`.created_at").
		Order("`class`.name ASC, `class`.id ASC").
		Offset(filter.Offset).
		Limit(filter.Limit)

	if err := query.Scan(&classes).Error; err != nil {
		return nil, err
	}
	return classes, nil
}

func (r *gormAdminClassRepository) CountClasses(search string) (int64, error) {
	var total int64
	err := r.classQuery(search).Count(&total).Error
	return total, err
}

func (r *gormAdminClassRepository) CreateClass(name string) (*model.Class, error) {
	class := model.Class{Name: name}
	if err := r.db.Create(&class).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
			return nil, ErrDuplicateClassName
		}
		return nil, err
	}
	return &class, nil
}

func (r *gormAdminClassRepository) UpdateClass(id int64, name string) (*model.Class, error) {
	var class model.Class
	if err := r.db.First(&class, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	class.Name = name
	if err := r.db.Save(&class).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
			return nil, ErrDuplicateClassName
		}
		return nil, err
	}
	return &class, nil
}

func (r *gormAdminClassRepository) FindClassByID(id int64) (*model.Class, error) {
	var class model.Class
	err := r.db.
		Preload("ClassStudents.Student", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "user_id", "name")
		}).
		Preload("ClassStudents.Student.User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "email", "is_active")
		}).
		Preload("ClassSubjects.Subject", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		Preload("ClassSubjects.Teacher", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name")
		}).
		First(&class, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}
	return &class, nil
}

func (r *gormAdminClassRepository) DeleteClass(id int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var class model.Class
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&class, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrClassNotFound
			}
			return err
		}

		var classSubjects []model.ClassSubject
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("class_id = ?", id).
			Find(&classSubjects).Error; err != nil {
			return err
		}

		var studentCount int64
		if err := tx.Model(&model.ClassStudent{}).Where("class_id = ?", id).Count(&studentCount).Error; err != nil {
			return err
		}
		var assignmentCount int64
		if err := tx.Model(&model.Assignment{}).
			Joins("JOIN `classsubject` ON `classsubject`.id = `assignment`.class_subject_id").
			Where("`classsubject`.class_id = ?", id).
			Count(&assignmentCount).Error; err != nil {
			return err
		}
		if studentCount > 0 || assignmentCount > 0 {
			return ErrClassNotEmpty
		}

		if err := tx.Where("class_id = ?", id).Delete(&model.ClassSubject{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&class).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *gormAdminClassRepository) AddStudentToClass(classID, studentID int64, move bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var class model.Class
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&class, classID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrClassNotFound
			}
			return err
		}

		var student model.Student
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Joins("JOIN `user` ON `user`.id = `student`.user_id").
			Where("`student`.id = ? AND `user`.role = ?", studentID, "student").
			First(&student).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrStudentNotFound
			}
			return err
		}

		var membership model.ClassStudent
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("student_id = ?", studentID).
			First(&membership).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&model.ClassStudent{ClassID: classID, StudentID: studentID}).Error
		}
		if err != nil {
			return err
		}
		if membership.ClassID == classID {
			return ErrStudentAlreadyInClass
		}
		if !move {
			return ErrStudentHasClass
		}
		return tx.Model(&membership).Update("class_id", classID).Error
	})
}

func (r *gormAdminClassRepository) RemoveStudentFromClass(classID, studentID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var class model.Class
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&class, classID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrClassNotFound
			}
			return err
		}

		var student model.Student
		err := tx.Joins("JOIN `user` ON `user`.id = `student`.user_id").
			Where("`student`.id = ? AND `user`.role = ?", studentID, "student").
			First(&student).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrStudentNotFound
			}
			return err
		}

		result := tx.Where("class_id = ? AND student_id = ?", classID, studentID).
			Delete(&model.ClassStudent{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrStudentNotInClass
		}
		return nil
	})
}

func (r *gormAdminClassRepository) classQuery(search string) *gorm.DB {
	query := r.db.Model(&model.Class{})
	if search != "" {
		query = query.Where("`class`.name LIKE ?", "%"+search+"%")
	}
	return query
}
