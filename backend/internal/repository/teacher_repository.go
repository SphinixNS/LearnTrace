package repository

import (
	"errors"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

var (
	// ErrTeacherProfileNotFound dikembalikan saat akun berperan guru belum
	// punya baris profil Teacher.
	ErrTeacherProfileNotFound = errors.New("profil guru tidak ditemukan")

	// ErrTeacherNotInClass dikembalikan saat guru membuka kelas yang tidak
	// terhubung ke dirinya lewat ClassSubject.
	ErrTeacherNotInClass = errors.New("guru tidak mengajar kelas ini")
)

// TeacherClassSummary adalah satu baris daftar kelas milik guru. Saat ini satu
// guru hanya memegang satu mapel (unique index pada TeacherSubject.teacher_id),
// jadi satu kelas muncul sekali. Bentuk ini tetap mendukung beberapa baris per
// kelas kalau aturan tersebut dilonggarkan nanti.
type TeacherClassSummary struct {
	ClassID         int64
	ClassName       string
	SubjectID       int64
	SubjectName     string
	StudentCount    int64
	AssignmentCount int64
}

// TeacherDeadline adalah satu tugas pada nearest_deadlines dashboard guru.
type TeacherDeadline struct {
	AssignmentID int64
	Title        string
	ClassName    string
	DueAt        time.Time
}

// TeacherDashboardCounts menampung angka ringkasan dashboard guru.
type TeacherDashboardCounts struct {
	ClassCount         int64
	AssignmentCount    int64
	SubmittedCount     int64
	GradedCount        int64
	PendingReviewCount int64
}

// TeacherDashboardSnapshot adalah hasil lengkap dashboard guru.
type TeacherDashboardSnapshot struct {
	TeacherDashboardCounts
	NearestDeadlines []TeacherDeadline
}

// TeacherClassStudent adalah data siswa yang boleh tampil di halaman kelas guru.
// Nilai dan aktivitas siswa sengaja tidak diambil.
type TeacherClassStudent struct {
	ID       int64
	Name     string
	Email    string
	IsActive bool
}

// TeacherClassAssignment adalah tugas milik guru pada satu kelas.
type TeacherClassAssignment struct {
	ID     int64
	Title  string
	Status string
	DueAt  time.Time
}

// TeacherClassSubject adalah mapel yang diajar guru di satu kelas.
type TeacherClassSubject struct {
	ClassSubjectID int64
	SubjectID      int64
	SubjectName    string
}

// TeacherClassDetail adalah isi halaman detail kelas guru.
type TeacherClassDetail struct {
	ID          int64
	Name        string
	Subjects    []TeacherClassSubject
	Students    []TeacherClassStudent
	Assignments []TeacherClassAssignment
}

// TeacherRepository menyediakan data BE-07: dashboard dan kelas milik guru.
//
// Semua metode menerima ID profil Teacher (bukan ID akun User), kecuali
// FindTeacherByUserID yang dipakai untuk memetakan ID akun ke ID profil.
type TeacherRepository interface {
	FindTeacherByUserID(userID int64) (*model.Teacher, error)
	GetDashboard(teacherID int64, now time.Time) (*TeacherDashboardSnapshot, error)
	ListClasses(teacherID int64) ([]TeacherClassSummary, error)
	FindClassDetail(teacherID, classID int64) (*TeacherClassDetail, error)
}

type gormTeacherRepository struct {
	db *gorm.DB
}

func NewTeacherRepository(db *gorm.DB) TeacherRepository {
	return &gormTeacherRepository{db: db}
}

func (r *gormTeacherRepository) FindTeacherByUserID(userID int64) (*model.Teacher, error) {
	var teacher model.Teacher
	err := r.db.Select("id", "user_id", "name").Where("user_id = ?", userID).First(&teacher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}
	return &teacher, nil
}

func (r *gormTeacherRepository) GetDashboard(teacherID int64, now time.Time) (*TeacherDashboardSnapshot, error) {
	snapshot := &TeacherDashboardSnapshot{
		NearestDeadlines: make([]TeacherDeadline, 0, 5),
	}

	// Jumlah kelas unik dan seluruh tugas pada mapel yang diajar guru ini.
	var counts TeacherDashboardCounts
	err := r.db.
		Table("`ClassSubject` AS cs").
		Select(
			"COUNT(DISTINCT cs.class_id) AS class_count, "+
				"COUNT(a.id) AS assignment_count",
		).
		Joins("LEFT JOIN `Assignment` AS a ON a.class_subject_id = cs.id").
		Where("cs.teacher_id = ?", teacherID).
		Scan(&counts).Error
	if err != nil {
		return nil, err
	}

	// Statistik pengumpulan. submitted_count menghitung semua tugas yang sudah
	// dikumpulkan (termasuk yang sudah dinilai), sedangkan pending_review_count
	// hanya yang menunggu penilaian.
	var submissionCounts TeacherDashboardCounts
	err = r.db.
		Table("`Submission` AS s").
		Select(
			"COALESCE(SUM(CASE WHEN s.submitted_at IS NOT NULL THEN 1 ELSE 0 END), 0) AS submitted_count, "+
				"COALESCE(SUM(CASE WHEN s.status = 'graded' THEN 1 ELSE 0 END), 0) AS graded_count, "+
				"COALESCE(SUM(CASE WHEN s.status = 'submitted' THEN 1 ELSE 0 END), 0) AS pending_review_count",
		).
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Where("cs.teacher_id = ?", teacherID).
		Scan(&submissionCounts).Error
	if err != nil {
		return nil, err
	}

	snapshot.ClassCount = counts.ClassCount
	snapshot.AssignmentCount = counts.AssignmentCount
	snapshot.SubmittedCount = submissionCounts.SubmittedCount
	snapshot.GradedCount = submissionCounts.GradedCount
	snapshot.PendingReviewCount = submissionCounts.PendingReviewCount

	// Tenggat terdekat hanya dari tugas yang sudah terbit, karena draf belum
	// punya tenggat yang berlaku bagi siswa.
	var deadlines []TeacherDeadline
	err = r.db.
		Table("`Assignment` AS a").
		Select("a.id AS assignment_id, a.title, c.name AS class_name, a.due_at").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `Class` AS c ON c.id = cs.class_id").
		Where("cs.teacher_id = ? AND a.status = ? AND a.due_at >= ?", teacherID, "published", now).
		Order("a.due_at ASC, a.id ASC").
		Limit(5).
		Scan(&deadlines).Error
	if err != nil {
		return nil, err
	}
	if deadlines != nil {
		snapshot.NearestDeadlines = deadlines
	}

	return snapshot, nil
}

func (r *gormTeacherRepository) ListClasses(teacherID int64) ([]TeacherClassSummary, error) {
	var classes []TeacherClassSummary
	err := r.db.
		Table("`ClassSubject` AS cs").
		Select(
			"c.id AS class_id, c.name AS class_name, "+
				"cs.subject_id, s.name AS subject_name, "+
				"COUNT(DISTINCT cst.student_id) AS student_count, "+
				"COUNT(DISTINCT a.id) AS assignment_count",
		).
		Joins("JOIN `Class` AS c ON c.id = cs.class_id").
		Joins("JOIN `Subject` AS s ON s.id = cs.subject_id").
		Joins("LEFT JOIN `ClassStudent` AS cst ON cst.class_id = c.id").
		Joins("LEFT JOIN `Assignment` AS a ON a.class_subject_id = cs.id").
		Where("cs.teacher_id = ?", teacherID).
		Group("c.id, c.name, cs.subject_id, s.name").
		Order("c.name ASC, s.name ASC").
		Scan(&classes).Error
	if err != nil {
		return nil, err
	}
	return classes, nil
}

func (r *gormTeacherRepository) FindClassDetail(teacherID, classID int64) (*TeacherClassDetail, error) {
	var class model.Class
	err := r.db.Select("id", "name").First(&class, classID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	// Kelas hanya boleh dibuka kalau guru terhubung lewat ClassSubject.
	var subjects []TeacherClassSubject
	err = r.db.
		Table("`ClassSubject` AS cs").
		Select("cs.id AS class_subject_id, cs.subject_id, s.name AS subject_name").
		Joins("JOIN `Subject` AS s ON s.id = cs.subject_id").
		Where("cs.class_id = ? AND cs.teacher_id = ?", classID, teacherID).
		Order("s.name ASC, cs.id ASC").
		Scan(&subjects).Error
	if err != nil {
		return nil, err
	}
	if len(subjects) == 0 {
		return nil, ErrTeacherNotInClass
	}

	// Siswa hanya nama, email, dan status aktif. Nilai tidak diambil.
	var students []TeacherClassStudent
	err = r.db.
		Table("`ClassStudent` AS cst").
		Select("st.id AS id, st.name AS name, u.email AS email, u.is_active AS is_active").
		Joins("JOIN `Student` AS st ON st.id = cst.student_id").
		Joins("JOIN `User` AS u ON u.id = st.user_id").
		Where("cst.class_id = ?", classID).
		Order("st.name ASC, st.id ASC").
		Scan(&students).Error
	if err != nil {
		return nil, err
	}

	// Tugas dibatasi pada mapel yang diajar guru ini di kelas tersebut.
	var assignments []TeacherClassAssignment
	err = r.db.
		Table("`Assignment` AS a").
		Select("a.id, a.title, a.status, a.due_at").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Where("cs.class_id = ? AND cs.teacher_id = ?", classID, teacherID).
		Order("a.due_at ASC, a.id ASC").
		Scan(&assignments).Error
	if err != nil {
		return nil, err
	}

	return &TeacherClassDetail{
		ID:          class.ID,
		Name:        class.Name,
		Subjects:    subjects,
		Students:    students,
		Assignments: assignments,
	}, nil
}
