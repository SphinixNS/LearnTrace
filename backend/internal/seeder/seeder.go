package seeder

import (
	"fmt"

	"backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	adminEmail    = "admin@learntrace.test"
	adminPassword = "Admin123!"

	// Password seragam untuk seluruh guru dan siswa dummy.
	teacherPass = "Guru123!"
	studentPass = "Siswa123!"
)

// teacherSeed adalah data awal guru. Guru pertama memakai email demo lama
// (guru@learntrace.test) agar alur QC yang sudah berjalan tidak berubah.
// 4 guru pertama mengampu mapel IT, 4 berikutnya mapel Bisnis Manajemen.
type teacherSeed struct {
	Email   string
	Name    string
	Subject string
}

var teacherSeeds = []teacherSeed{
	{Email: "guru@learntrace.test", Name: "Budi Santoso", Subject: "Pemrograman Web"},
	{Email: "guru2@learntrace.test", Name: "Siti Rahmawati", Subject: "Basis Data"},
	{Email: "guru3@learntrace.test", Name: "Ahmad Fauzi", Subject: "Pemrograman Dasar"},
	{Email: "guru4@learntrace.test", Name: "Dewi Lestari", Subject: "Jaringan Komputer Dasar"},
	{Email: "guru5@learntrace.test", Name: "Sri Wahyuni", Subject: "Dasar-Dasar Akuntansi"},
	{Email: "guru6@learntrace.test", Name: "Agus Prasetyo", Subject: "Pemasaran"},
	{Email: "guru7@learntrace.test", Name: "Ratna Sari", Subject: "Kewirausahaan"},
	{Email: "guru8@learntrace.test", Name: "Rudi Hartono", Subject: "Komunikasi Bisnis"},
}

// classSeed adalah kelas beserta 5 siswanya. Siswa pertama di kelas terakhir
// memakai email demo lama (siswa@learntrace.test) agar alur QC tetap berjalan.
type studentSeed struct {
	Email string
	Name  string
}

type classSeed struct {
	ClassName string
	Students  []studentSeed
}

var classSeeds = []classSeed{
	// Jurusan IT (RPL & TKJ).
	{
		ClassName: "X RPL 1",
		Students: []studentSeed{
			{Email: "siswa1@learntrace.test", Name: "Andi Pratama"},
			{Email: "siswa2@learntrace.test", Name: "Rina Marlina"},
			{Email: "siswa3@learntrace.test", Name: "Fajar Nugroho"},
			{Email: "siswa4@learntrace.test", Name: "Putri Ayu Wulandari"},
			{Email: "siswa5@learntrace.test", Name: "Dimas Saputra"},
		},
	},
	{
		ClassName: "XII RPL 1",
		Students: []studentSeed{
			{Email: "siswa@learntrace.test", Name: "Aisyah Nur Fadillah"},
			{Email: "siswa6@learntrace.test", Name: "Bagas Aditya"},
			{Email: "siswa7@learntrace.test", Name: "Citra Maharani"},
			{Email: "siswa8@learntrace.test", Name: "Ilham Maulana"},
			{Email: "siswa9@learntrace.test", Name: "Zahra Amelia"},
		},
	},
	// Jurusan Bisnis Manajemen (AKL & MPLB).
	{
		ClassName: "X AKL 1",
		Students: []studentSeed{
			{Email: "siswa10@learntrace.test", Name: "Dinda Permatasari"},
			{Email: "siswa11@learntrace.test", Name: "Yoga Pratama"},
			{Email: "siswa12@learntrace.test", Name: "Salsabila Rahma"},
			{Email: "siswa13@learntrace.test", Name: "Hendra Gunawan"},
			{Email: "siswa14@learntrace.test", Name: "Maya Anggraini"},
		},
	},
	{
		ClassName: "XI MPLB 1",
		Students: []studentSeed{
			{Email: "siswa15@learntrace.test", Name: "Tegar Nugraha"},
			{Email: "siswa16@learntrace.test", Name: "Fitri Handayani"},
			{Email: "siswa17@learntrace.test", Name: "Aldi Firmansyah"},
			{Email: "siswa18@learntrace.test", Name: "Rani Kusuma"},
			{Email: "siswa19@learntrace.test", Name: "Galih Saputro"},
		},
	},
}

// Run mengisi data awal (data mentah). Aman dipanggil berulang karena setiap
// baris dicari dulu sebelum dibuat (sejak BE-01 tabel memakai hard delete,
// bukan soft delete).
//
// Data awal yang dihasilkan: 1 admin, 8 guru (4 IT + 4 Bisnis Manajemen,
// masing-masing ampu 1 mapel), 4 kelas (2 IT + 2 Bisnis Manajemen) dengan
// masing-masing 5 siswa. Relasi pengampu kelas (ClassSubject) sengaja TIDAK
// diisi agar bisa diinput manual lewat menu admin. Tugas, submission, dan
// data fitur lain juga tidak dibuat agar QC fitur dilakukan dari kondisi bersih.
func Run(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		adminUser, err := ensureUser(tx, adminEmail, adminPassword, "admin")
		if err != nil {
			return err
		}
		if _, err := ensureAdmin(tx, adminUser); err != nil {
			return err
		}

		// Guru + mapel yang diampu (TeacherSubject).
		for _, seed := range teacherSeeds {
			user, err := ensureUser(tx, seed.Email, teacherPass, "teacher")
			if err != nil {
				return err
			}
			teacher, err := ensureTeacher(tx, user, seed.Name)
			if err != nil {
				return err
			}
			subject, err := ensureSubject(tx, seed.Subject)
			if err != nil {
				return err
			}
			if err := ensureTeacherSubject(tx, teacher, subject); err != nil {
				return err
			}
		}

		// Kelas + siswa (ClassStudent). ClassSubject tidak diisi di sini,
		// dibiarkan kosong untuk diinput manual lewat menu admin.
		for _, classSeed := range classSeeds {
			class, err := ensureClass(tx, classSeed.ClassName)
			if err != nil {
				return err
			}
			for _, studentSeed := range classSeed.Students {
				user, err := ensureUser(tx, studentSeed.Email, studentPass, "student")
				if err != nil {
					return err
				}
				student, err := ensureStudent(tx, user, studentSeed.Name)
				if err != nil {
					return err
				}
				if err := ensureClassStudent(tx, class, student); err != nil {
					return err
				}
			}
		}

		fmt.Printf("Seed selesai: 1 admin, %d guru, %d kelas, %d siswa, %d mapel (ClassSubject dikosongkan).\n",
			len(teacherSeeds), len(classSeeds), totalStudents(), len(teacherSeeds))
		fmt.Printf("  admin : %s / %s\n", adminEmail, adminPassword)
		fmt.Printf("  guru  : %s / %s (guru lain: guru2..guru8@learntrace.test / %s)\n",
			teacherSeeds[0].Email, teacherPass, teacherPass)
		fmt.Printf("  siswa : %s / %s (siswa lain: siswa1..siswa14@learntrace.test / %s)\n",
			classSeeds[2].Students[0].Email, studentPass, studentPass)
		return nil
	})
}

func totalStudents() int {
	total := 0
	for _, classSeed := range classSeeds {
		total += len(classSeed.Students)
	}
	return total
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

func ensureTeacher(tx *gorm.DB, user model.User, name string) (model.Teacher, error) {
	var teacher model.Teacher
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&teacher, model.Teacher{UserID: user.ID, Name: name}).Error
	return teacher, err
}

func ensureStudent(tx *gorm.DB, user model.User, name string) (model.Student, error) {
	var student model.Student
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&student, model.Student{UserID: user.ID, Name: name}).Error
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

func ensureTeacherSubject(tx *gorm.DB, teacher model.Teacher, subject model.Subject) error {
	var teacherSubject model.TeacherSubject
	return tx.Where("teacher_id = ? AND subject_id = ?", teacher.ID, subject.ID).
		FirstOrCreate(&teacherSubject, model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID}).Error
}

func ensureClassStudent(tx *gorm.DB, class model.Class, student model.Student) error {
	var classStudent model.ClassStudent
	return tx.Where("student_id = ?", student.ID).
		FirstOrCreate(&classStudent, model.ClassStudent{ClassID: class.ID, StudentID: student.ID}).Error
}
