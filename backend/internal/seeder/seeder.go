package seeder

import (
	"fmt"

	"backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	adminEmail    = "admin@learntrace.test"
	teacherEmail  = "guru@learntrace.test"
	studentEmail  = "siswa@learntrace.test"
	adminPassword = "Admin123!"
	teacherPass   = "Guru123!"
	studentPass   = "Siswa123!"
)

// Run mengisi data awal. Aman dipanggil berulang karena setiap baris dicari
// dulu sebelum dibuat (sejak BE-01 tabel memakai hard delete, bukan soft delete).
func Run(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		adminUser, err := ensureUser(tx, adminEmail, adminPassword, "admin")
		if err != nil {
			return err
		}
		teacherUser, err := ensureUser(tx, teacherEmail, teacherPass, "teacher")
		if err != nil {
			return err
		}
		studentUser, err := ensureUser(tx, studentEmail, studentPass, "student")
		if err != nil {
			return err
		}

		if _, err := ensureAdmin(tx, adminUser); err != nil {
			return err
		}
		teacher, err := ensureTeacher(tx, teacherUser)
		if err != nil {
			return err
		}
		student, err := ensureStudent(tx, studentUser)
		if err != nil {
			return err
		}

		class, err := ensureClass(tx, "XII RPL 1")
		if err != nil {
			return err
		}
		subject, err := ensureSubject(tx, "Pemrograman Web")
		if err != nil {
			return err
		}

		var teacherSubject model.TeacherSubject
		if err := tx.Where("teacher_id = ?", teacher.ID).
			FirstOrCreate(&teacherSubject, model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID}).Error; err != nil {
			return err
		}

		var classSubject model.ClassSubject
		if err := tx.Where("class_id = ? AND subject_id = ?", class.ID, subject.ID).
			FirstOrCreate(&classSubject, model.ClassSubject{
				ClassID:   class.ID,
				SubjectID: subject.ID,
				TeacherID: teacher.ID,
			}).Error; err != nil {
			return err
		}

		var classStudent model.ClassStudent
		if err := tx.Where("student_id = ?", student.ID).
			FirstOrCreate(&classStudent, model.ClassStudent{ClassID: class.ID, StudentID: student.ID}).Error; err != nil {
			return err
		}

		fmt.Printf("Seed selesai:\n  admin   : %s / %s\n  guru    : %s / %s\n  siswa   : %s / %s\n",
			adminEmail, adminPassword, teacherEmail, teacherPass, studentEmail, studentPass)
		return nil
	})
}

func ensureUser(tx *gorm.DB, email, password, role string) (model.User, error) {
	var user model.User
	result := tx.Where("email = ?", email).Limit(1).Find(&user)
	if result.Error != nil {
		return user, result.Error
	}
	if result.RowsAffected > 0 {
		return user, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return user, err
	}

	user = model.User{
		Email:              email,
		PasswordHash:       string(hash),
		Role:               role,
		IsActive:           true,
		MustChangePassword: true,
	}
	return user, tx.Create(&user).Error
}

func ensureAdmin(tx *gorm.DB, user model.User) (model.Admin, error) {
	var admin model.Admin
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&admin, model.Admin{UserID: user.ID, Name: "Administrator"}).Error
	return admin, err
}

func ensureTeacher(tx *gorm.DB, user model.User) (model.Teacher, error) {
	var teacher model.Teacher
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&teacher, model.Teacher{UserID: user.ID, Name: "Guru Contoh"}).Error
	return teacher, err
}

func ensureStudent(tx *gorm.DB, user model.User) (model.Student, error) {
	var student model.Student
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&student, model.Student{UserID: user.ID, Name: "Siswa Contoh"}).Error
	return student, err
}

func ensureClass(tx *gorm.DB, name string) (model.Class, error) {
	var class model.Class
	err := tx.Where("name = ?", name).FirstOrCreate(&class, model.Class{Name: name}).Error
	return class, err
}

func ensureSubject(tx *gorm.DB, name string) (model.Subject, error) {
	var subject model.Subject
	err := tx.Where("name = ?", name).FirstOrCreate(&subject, model.Subject{Name: name}).Error
	return subject, err
}
