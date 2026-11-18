package repository

import (
	"errors"
	"strconv"
	"strings"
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

	// ErrAssignmentNotFound dikembalikan saat tugas tidak ditemukan.
	ErrAssignmentNotFound = errors.New("assignment not found")

	ErrTeacherSubmissionNotFound      = errors.New("submission not found")
	ErrTeacherSubmissionNotSubmitted  = errors.New("submission has not been submitted")
	ErrTeacherSubmissionAlreadyGraded = errors.New("submission has already been graded")
	ErrTeacherSubmissionForbidden     = errors.New("submission is not owned by teacher")
	ErrTeacherAnswerNotInSubmission   = errors.New("answer is not in submission")
	ErrTeacherInvalidScore            = errors.New("score must be a non-negative number")
	ErrTeacherScoreExceedsWeight      = errors.New("score exceeds question weight")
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

// AssignmentListItem adalah satu baris daftar tugas guru.
type AssignmentListItem struct {
	ID              int64
	Title           string
	ClassID         int64
	ClassName       string
	SubjectName     string
	Status          string
	DueAt           time.Time
	QuestionCount   int
	SubmissionCount int
	GradedCount     int
}

// AssignmentDetail adalah detail tugas lengkap dengan soal dan submissions.
type AssignmentDetail struct {
	Assignment  model.Assignment
	ClassID     int64
	ClassName   string
	SubjectName string
	Questions   []model.Question
	Submissions []SubmissionBrief
}

// SubmissionBrief adalah ringkasan pengerjaan.
type SubmissionBrief struct {
	StudentID   int64
	StudentName string
	Status      string
	SubmittedAt *time.Time
	TotalScore  *float64
}

// TeacherRepository menyediakan data BE-07 dan BE-08: dashboard, kelas, dan tugas guru.
//
// Semua metode menerima ID profil Teacher (bukan ID akun User), kecuali
// FindTeacherByUserID yang dipakai untuk memetakan ID akun ke ID profil.
type TeacherRepository interface {
	FindTeacherByUserID(userID int64) (*model.Teacher, error)
	GetDashboard(teacherID int64, now time.Time) (*TeacherDashboardSnapshot, error)
	ListClasses(teacherID int64) ([]TeacherClassSummary, error)
	FindClassDetail(teacherID, classID int64) (*TeacherClassDetail, error)
	// BE-08: Assignments CRUD
	ListAssignments(teacherID int64, statusFilter *string, classIDFilter *int64, page, limit int) ([]AssignmentListItem, int64, error)
	FindAssignmentByID(assignmentID int64) (*AssignmentDetail, error)
	CheckAssignmentOwnership(assignmentID, teacherID int64) (bool, error)
	// FindClassSubjectIDForTeacher memetakan Class.id ke ClassSubject.id yang
	// diajar guru. ErrTeacherNotInClass dikembalikan jika tidak ada pasangan.
	FindClassSubjectIDForTeacher(classID, teacherID int64) (int64, error)
	CreateAssignment(assignment *model.Assignment, questions []model.Question) error
	UpdateAssignment(assignment *model.Assignment, questions []model.Question) error
	DeleteAssignment(assignmentID int64) error
	HasSubmissions(assignmentID int64) (bool, error)
	GetAssignmentDefaults() (pasteHigh, pasteMedium float64, timeLimitMinutes *int)

	// FindAssignmentPasteThresholds membaca ambang paste milik satu tugas
	// tanpa memuat soal dan daftar pengerjaannya (dipakai ekspor BE-18).
	FindAssignmentPasteThresholds(assignmentID int64) (pasteHigh, pasteMedium float64, err error)

	// BE-09: Publish and Close
	PublishAssignment(assignmentID int64, publishedAt time.Time) error
	CloseAssignment(assignmentID int64) error
	CountQuestions(assignmentID int64) (int, error)

	// BE-15: monitoring pengerjaan dan metrik indikator.
	ListAssignmentSubmissions(assignmentID, classID int64, statusFilter *string, search string, page, limit int) ([]AssignmentSubmissionRow, int64, error)
	FindTeacherSubmission(submissionID int64) (*TeacherSubmissionRow, error)
	ListSubmissionMetricEvents(submissionIDs []int64) (map[int64][]model.ActivityEvent, error)
	// BE-16: replay pengerjaan dan linimasa aktivitas. Replay dibatasi per
	// jawaban yang bisa diputar ulang, tanpa memuat isi jawaban.
	FindTeacherSubmissionForReplay(teacherID, submissionID int64) (*TeacherSubmissionReplayRow, error)
	// ListSubmissionReplayEvents mengambil satu halaman event replay setelah
	// seq tertentu. answerIDFilter membatasi ke jawaban yang boleh diputar
	// ulang; includeSessionEvents menyertakan event sesi dengan answer_id
	// NULL. Nilai kedua true berarti masih ada event berikutnya.
	ListSubmissionReplayEvents(submissionID int64, answerIDFilter []int64, includeSessionEvents bool, afterSeq, limit int) ([]model.ActivityEvent, bool, error)
	// ListTimelineEvents mengambil event linimasa satu pengerjaan tanpa
	// payload ActivityEvent, khusus jenis event yang tampil di linimasa.
	ListTimelineEvents(submissionID int64) ([]model.ActivityEvent, error)
	SumAnswerContentLengths(submissionIDs []int64) (map[int64]int, error)

	// BE-17: penilaian manual dan otomatis.
	GradeSubmission(teacherID, submissionID int64, answers []GradeAnswerInput, generalFeedback *string, now time.Time) (*GradeSubmissionResult, error)
	AutoGradeSubmission(teacherID, submissionID int64, now time.Time) (*AutoGradeSubmissionResult, error)

	// BE-25: kunci jawaban soal short satu pengerjaan, untuk payload saran AI.
	// Map hasil bisa kosong — berarti pengerjaan tidak punya soal short.
	ListShortAnswerKeys(submissionID int64) (map[int64]string, error)

	// BE-18: ekspor nilai CSV.
	ListAssignmentExportRows(assignmentID int64) ([]ExportSubmissionRow, error)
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
		Table("`classsubject` AS cs").
		Select(
			"COUNT(DISTINCT cs.class_id) AS class_count, "+
				"COUNT(a.id) AS assignment_count",
		).
		Joins("LEFT JOIN `assignment` AS a ON a.class_subject_id = cs.id").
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
		Table("`submission` AS s").
		Select(
			"COALESCE(SUM(CASE WHEN s.submitted_at IS NOT NULL THEN 1 ELSE 0 END), 0) AS submitted_count, "+
				"COALESCE(SUM(CASE WHEN s.status = 'graded' THEN 1 ELSE 0 END), 0) AS graded_count, "+
				"COALESCE(SUM(CASE WHEN s.status = 'submitted' THEN 1 ELSE 0 END), 0) AS pending_review_count",
		).
		Joins("JOIN `assignment` AS a ON a.id = s.assignment_id").
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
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
		Table("`assignment` AS a").
		Select("a.id AS assignment_id, a.title, c.name AS class_name, a.due_at").
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `class` AS c ON c.id = cs.class_id").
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
		Table("`classsubject` AS cs").
		Select(
			"c.id AS class_id, c.name AS class_name, "+
				"cs.subject_id, s.name AS subject_name, "+
				"COUNT(DISTINCT cst.student_id) AS student_count, "+
				"COUNT(DISTINCT a.id) AS assignment_count",
		).
		Joins("JOIN `class` AS c ON c.id = cs.class_id").
		Joins("JOIN `subject` AS s ON s.id = cs.subject_id").
		Joins("LEFT JOIN `classstudent` AS cst ON cst.class_id = c.id").
		Joins("LEFT JOIN `assignment` AS a ON a.class_subject_id = cs.id").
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
		Table("`classsubject` AS cs").
		Select("cs.id AS class_subject_id, cs.subject_id, s.name AS subject_name").
		Joins("JOIN `subject` AS s ON s.id = cs.subject_id").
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
		Table("`classstudent` AS cst").
		Select("st.id AS id, st.name AS name, u.email AS email, u.is_active AS is_active").
		Joins("JOIN `student` AS st ON st.id = cst.student_id").
		Joins("JOIN `user` AS u ON u.id = st.user_id").
		Where("cst.class_id = ?", classID).
		Order("st.name ASC, st.id ASC").
		Scan(&students).Error
	if err != nil {
		return nil, err
	}

	// Tugas dibatasi pada mapel yang diajar guru ini di kelas tersebut.
	var assignments []TeacherClassAssignment
	err = r.db.
		Table("`assignment` AS a").
		Select("a.id, a.title, a.status, a.due_at").
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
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

// ListAssignments mengembalikan daftar tugas guru dengan filter opsional dan pagination.
func (r *gormTeacherRepository) ListAssignments(teacherID int64, statusFilter *string, classIDFilter *int64, page, limit int) ([]AssignmentListItem, int64, error) {
	offset := (page - 1) * limit

	query := r.db.
		Table("`assignment` AS a").
		Select(`a.id, a.title, c.id AS class_id, c.name AS class_name, s.name AS subject_name,
			a.status, a.due_at,
			COUNT(DISTINCT q.id) AS question_count,
			COUNT(DISTINCT sub.id) AS submission_count,
			COUNT(DISTINCT CASE WHEN sub.status = 'graded' THEN sub.id END) AS graded_count`).
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `class` AS c ON c.id = cs.class_id").
		Joins("JOIN `subject` AS s ON s.id = cs.subject_id").
		Joins("LEFT JOIN `question` AS q ON q.assignment_id = a.id").
		Joins("LEFT JOIN `submission` AS sub ON sub.assignment_id = a.id").
		Where("cs.teacher_id = ?", teacherID).
		Group("a.id, a.title, c.id, c.name, s.name, a.status, a.due_at")

	if statusFilter != nil {
		query = query.Where("a.status = ?", *statusFilter)
	}
	if classIDFilter != nil {
		query = query.Where("c.id = ?", *classIDFilter)
	}

	// Hitung total
	var total int64
	countQuery := r.db.
		Table("`assignment` AS a").
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `class` AS c ON c.id = cs.class_id").
		Where("cs.teacher_id = ?", teacherID)
	if statusFilter != nil {
		countQuery = countQuery.Where("a.status = ?", *statusFilter)
	}
	if classIDFilter != nil {
		countQuery = countQuery.Where("c.id = ?", *classIDFilter)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []AssignmentListItem
	err := query.
		Order("a.due_at DESC, a.id DESC").
		Offset(offset).
		Limit(limit).
		Scan(&items).Error

	return items, total, err
}

// FindAssignmentByID mengembalikan detail tugas lengkap dengan soal dan ringkasan submissions.
func (r *gormTeacherRepository) FindAssignmentByID(assignmentID int64) (*AssignmentDetail, error) {
	var assignment model.Assignment
	err := r.db.
		Preload("Questions", func(db *gorm.DB) *gorm.DB {
			return db.Order("`question`.order_no ASC")
		}).
		First(&assignment, assignmentID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	// Ambil nama kelas dan mapel
	var classSubject struct {
		ClassID     int64
		ClassName   string
		SubjectName string
	}
	err = r.db.
		Table("`classsubject` AS cs").
		Select("cs.class_id, c.name AS class_name, s.name AS subject_name").
		Joins("JOIN `class` AS c ON c.id = cs.class_id").
		Joins("JOIN `subject` AS s ON s.id = cs.subject_id").
		Where("cs.id = ?", assignment.ClassSubjectID).
		Scan(&classSubject).Error
	if err != nil {
		return nil, err
	}

	// Ambil ringkasan submissions
	var submissions []SubmissionBrief
	err = r.db.
		Table("`submission` AS sub").
		Select("sub.student_id, st.name AS student_name, sub.status, sub.submitted_at, sub.total_score").
		Joins("JOIN `student` AS st ON st.id = sub.student_id").
		Where("sub.assignment_id = ?", assignmentID).
		Order("st.name ASC").
		Scan(&submissions).Error
	if err != nil {
		return nil, err
	}

	return &AssignmentDetail{
		Assignment:  assignment,
		ClassID:     classSubject.ClassID,
		ClassName:   classSubject.ClassName,
		SubjectName: classSubject.SubjectName,
		Questions:   assignment.Questions,
		Submissions: submissions,
	}, nil
}

// CheckAssignmentOwnership memeriksa apakah tugas milik guru tersebut.
func (r *gormTeacherRepository) CheckAssignmentOwnership(assignmentID, teacherID int64) (bool, error) {
	var count int64
	err := r.db.
		Table("`assignment` AS a").
		Joins("JOIN `classsubject` AS cs ON cs.id = a.class_subject_id").
		Where("a.id = ? AND cs.teacher_id = ?", assignmentID, teacherID).
		Count(&count).Error
	return count > 0, err
}

// FindClassSubjectIDForTeacher memetakan ID kelas ke ID ClassSubject yang diajar
// guru. Satu guru hanya memegang satu mapel, sehingga hasilnya tunggal.
func (r *gormTeacherRepository) FindClassSubjectIDForTeacher(classID, teacherID int64) (int64, error) {
	var classSubject model.ClassSubject
	err := r.db.
		Select("id").
		Where("class_id = ? AND teacher_id = ?", classID, teacherID).
		First(&classSubject).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrTeacherNotInClass
		}
		return 0, err
	}
	return classSubject.ID, nil
}

// CreateAssignment membuat tugas baru beserta soal-soalnya dalam satu transaksi.
func (r *gormTeacherRepository) CreateAssignment(assignment *model.Assignment, questions []model.Question) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(assignment).Error; err != nil {
			return err
		}

		// Set assignment_id untuk semua soal
		for i := range questions {
			questions[i].AssignmentID = assignment.ID
		}

		if err := tx.Create(&questions).Error; err != nil {
			return err
		}

		return nil
	})
}

// UpdateAssignment mengupdate tugas dan mengganti semua soalnya dalam satu transaksi.
func (r *gormTeacherRepository) UpdateAssignment(assignment *model.Assignment, questions []model.Question) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Update assignment tanpa menyentuh asosiasi (Questions/Submissions).
		if err := tx.Model(assignment).
			Select("class_subject_id", "title", "instructions", "due_at", "time_limit_minutes", "paste_high", "paste_medium").
			Updates(assignment).Error; err != nil {
			return err
		}

		// Hapus semua soal lama
		if err := tx.Where("assignment_id = ?", assignment.ID).Delete(&model.Question{}).Error; err != nil {
			return err
		}

		// Buat soal baru
		for i := range questions {
			questions[i].AssignmentID = assignment.ID
		}

		if err := tx.Create(&questions).Error; err != nil {
			return err
		}

		return nil
	})
}

// DeleteAssignment menghapus tugas dan soal-soalnya.
func (r *gormTeacherRepository) DeleteAssignment(assignmentID int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Hapus soal dulu
		if err := tx.Where("assignment_id = ?", assignmentID).Delete(&model.Question{}).Error; err != nil {
			return err
		}

		// Hapus tugas
		if err := tx.Delete(&model.Assignment{}, assignmentID).Error; err != nil {
			return err
		}

		return nil
	})
}

// HasSubmissions memeriksa apakah tugas sudah memiliki pengerjaan.
func (r *gormTeacherRepository) HasSubmissions(assignmentID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.Submission{}).Where("assignment_id = ?", assignmentID).Count(&count).Error
	return count > 0, err
}

// GetAssignmentDefaults mengembalikan nilai default untuk pembuatan tugas.
// Ambang tempel diambil dari Pengaturan Sistem (BE-19); kalau belum pernah
// diatur atau nilainya tidak sah, memakai default brief §8.4 (70/30).
func (r *gormTeacherRepository) GetAssignmentDefaults() (pasteHigh, pasteMedium float64, timeLimitMinutes *int) {
	pasteHigh = 70.0
	pasteMedium = 30.0

	if value, _, _, found, err := GetSettingAsString(r.db, "paste_high"); err == nil && found {
		if parsed, parseErr := strconv.ParseFloat(strings.TrimSpace(value), 64); parseErr == nil && parsed > 0 && parsed <= 100 {
			pasteHigh = parsed
		}
	}
	if value, _, _, found, err := GetSettingAsString(r.db, "paste_medium"); err == nil && found {
		if parsed, parseErr := strconv.ParseFloat(strings.TrimSpace(value), 64); parseErr == nil && parsed >= 0 && parsed < pasteHigh {
			pasteMedium = parsed
		}
	}

	return pasteHigh, pasteMedium, nil
}

// FindAssignmentPasteThresholds membaca ambang paste milik satu tugas.
// ErrAssignmentNotFound dikembalikan bila tugas tidak ada.
func (r *gormTeacherRepository) FindAssignmentPasteThresholds(assignmentID int64) (float64, float64, error) {
	var assignment model.Assignment
	err := r.db.Select("id", "paste_high", "paste_medium").First(&assignment, assignmentID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, 0, ErrAssignmentNotFound
	}
	if err != nil {
		return 0, 0, err
	}
	return assignment.PasteHigh, assignment.PasteMedium, nil
}

// PublishAssignment mengubah status tugas menjadi published dan set published_at.
func (r *gormTeacherRepository) PublishAssignment(assignmentID int64, publishedAt time.Time) error {
	return r.db.Model(&model.Assignment{}).
		Where("id = ?", assignmentID).
		Updates(map[string]interface{}{
			"status":       "published",
			"published_at": publishedAt,
		}).Error
}

// CloseAssignment mengubah status tugas menjadi closed.
func (r *gormTeacherRepository) CloseAssignment(assignmentID int64) error {
	return r.db.Model(&model.Assignment{}).
		Where("id = ?", assignmentID).
		Update("status", "closed").Error
}

// CountQuestions menghitung jumlah soal dalam tugas.
func (r *gormTeacherRepository) CountQuestions(assignmentID int64) (int, error) {
	var count int64
	err := r.db.Model(&model.Question{}).
		Where("assignment_id = ?", assignmentID).
		Count(&count).Error
	return int(count), err
}
