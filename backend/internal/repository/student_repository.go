package repository

import (
	"errors"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

// ErrStudentHasNoClass dikembalikan saat profil siswa ada tetapi belum
// terdaftar di kelas mana pun.
var ErrStudentHasNoClass = errors.New("siswa belum terdaftar di kelas")

// DashboardCounts menyimpan jumlah tugas siswa per status.
type DashboardCounts struct {
	NotStarted int
	InProgress int
	Submitted  int
	Graded     int
}

// NearestDeadlineItem adalah satu tugas dengan deadline terdekat.
type NearestDeadlineItem struct {
	AssignmentID int64
	Title        string
	SubjectName  string
	DueAt        time.Time
}

// StudentAssignmentItem adalah satu baris daftar tugas siswa.
type StudentAssignmentItem struct {
	ID            int64
	Title         string
	SubjectName   string
	ClassName     string
	DueAt         time.Time
	Status        string
	QuestionCount int
	Score         *float64
}

// AssignmentAccess adalah status tugas dan kelas pemiliknya, dipakai untuk
// membedakan tugas tidak ada, bukan untuk kelas siswa, dan belum tersedia.
type AssignmentAccess struct {
	Status  string
	ClassID int64
}

// StudentAssignmentDetail adalah detail tugas untuk siswa.
type StudentAssignmentDetail struct {
	ID               int64
	Title            string
	Instructions     *string
	DueAt            time.Time
	TimeLimitMinutes *int
	Status           string
	SubmissionStatus string
	SubmissionID     *int64
	ConsentAt        *time.Time
	Questions        []model.Question
}

// StudentRepository menyediakan data BE-10: dashboard dan tugas siswa.
type StudentRepository interface {
	// FindStudentByUserID memetakan user_id ke student_id dan class_id.
	FindStudentByUserID(userID int64) (*model.Student, int64, error)

	// GetDashboardCounts menghitung jumlah tugas siswa berdasarkan status submission.
	GetDashboardCounts(studentID int64) (*DashboardCounts, error)

	// GetNearestDeadlines mengambil maksimal 5 tugas terdekat yang belum selesai.
	GetNearestDeadlines(studentID int64, limit int) ([]NearestDeadlineItem, error)

	// ListAssignments mengambil daftar tugas siswa dengan filter dan paginasi.
	ListAssignments(studentID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) ([]StudentAssignmentItem, int64, error)

	// FindAssignmentDetailForStudent mengambil detail tugas untuk siswa.
	FindAssignmentDetailForStudent(assignmentID, studentID int64) (*StudentAssignmentDetail, error)

	// GetAssignmentAccess mengambil status dan kelas tugas tanpa filter status,
	// agar service bisa membedakan not-found, forbidden, dan not-available.
	GetAssignmentAccess(assignmentID int64) (*AssignmentAccess, error)
}

type studentRepository struct {
	db *gorm.DB
}

// NewStudentRepository membuat instance StudentRepository.
func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &studentRepository{db: db}
}

func (r *studentRepository) FindStudentByUserID(userID int64) (*model.Student, int64, error) {
	var student model.Student
	err := r.db.Where("user_id = ?", userID).First(&student).Error
	if err != nil {
		return nil, 0, err
	}

	// Ambil class_id siswa dari ClassStudent
	var classStudent model.ClassStudent
	err = r.db.Where("student_id = ?", student.ID).First(&classStudent).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &student, 0, ErrStudentHasNoClass
		}
		return &student, 0, err
	}

	return &student, classStudent.ClassID, nil
}

func (r *studentRepository) GetDashboardCounts(studentID int64) (*DashboardCounts, error) {
	var counts DashboardCounts

	// Ambil class_id siswa
	var classStudent model.ClassStudent
	if err := r.db.Where("student_id = ?", studentID).First(&classStudent).Error; err != nil {
		return nil, err
	}

	// Subquery untuk assignment_ids dari kelas siswa yang berstatus published/closed.
	assignmentIDs := r.db.Table("Assignment").
		Select("id").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status IN ?", []string{"published", "closed"})

	// Tugas yang masih bisa dimulai hanya yang berstatus published.
	publishedAssignmentIDs := r.db.Table("Assignment").
		Select("id").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status = ?", "published")

	// Hitung per status submission
	type statusCount struct {
		Status string
		Count  int
	}
	var results []statusCount

	err := r.db.Table("Submission").
		Select("status, COUNT(*) as count").
		Where("student_id = ?", studentID).
		Where("assignment_id IN (?)", assignmentIDs).
		Group("status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	// Mapping hasil ke struct
	for _, sc := range results {
		switch sc.Status {
		case "not_started":
			counts.NotStarted = sc.Count
		case "in_progress":
			counts.InProgress = sc.Count
		case "submitted":
			counts.Submitted = sc.Count
		case "graded":
			counts.Graded = sc.Count
		}
	}

	// Hitung tugas yang belum ada submission-nya (otomatis not_started)
	var totalAssignments int64
	if err := r.db.Table("Assignment").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status = ?", "published").
		Count(&totalAssignments).Error; err != nil {
		return nil, err
	}

	var existingSubmissions int64
	if err := r.db.Table("Submission").
		Where("student_id = ?", studentID).
		Where("assignment_id IN (?)", publishedAssignmentIDs).
		Count(&existingSubmissions).Error; err != nil {
		return nil, err
	}

	// Tugas tanpa submission = not_started
	counts.NotStarted += int(totalAssignments - existingSubmissions)

	return &counts, nil
}

func (r *studentRepository) GetNearestDeadlines(studentID int64, limit int) ([]NearestDeadlineItem, error) {
	var classStudent model.ClassStudent
	if err := r.db.Where("student_id = ?", studentID).First(&classStudent).Error; err != nil {
		return nil, err
	}

	var items []NearestDeadlineItem
	err := r.db.Table("Assignment").
		Select("Assignment.id as assignment_id, Assignment.title, Subject.name as subject_name, Assignment.due_at").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Joins("JOIN Subject ON ClassSubject.subject_id = Subject.id").
		Joins("LEFT JOIN Submission ON Submission.assignment_id = Assignment.id AND Submission.student_id = ?", studentID).
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status = ?", "published").
		Where("Assignment.due_at > ?", time.Now()).
		Where("(Submission.id IS NULL OR Submission.status = ?)", "in_progress").
		Order("Assignment.due_at ASC").
		Limit(limit).
		Find(&items).Error

	return items, err
}

func (r *studentRepository) ListAssignments(studentID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) ([]StudentAssignmentItem, int64, error) {
	var classStudent model.ClassStudent
	if err := r.db.Where("student_id = ?", studentID).First(&classStudent).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	query := r.db.Table("Assignment").
		Select(`
			Assignment.id,
			Assignment.title,
			Subject.name as subject_name,
			Class.name as class_name,
			Assignment.due_at,
			COALESCE(Submission.status, 'not_started') as status,
			(SELECT COUNT(*) FROM Question WHERE Question.assignment_id = Assignment.id) as question_count,
			CASE WHEN Submission.status = 'graded' THEN Submission.total_score ELSE NULL END as score
		`).
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Joins("JOIN Subject ON ClassSubject.subject_id = Subject.id").
		Joins("JOIN Class ON ClassSubject.class_id = Class.id").
		Joins("LEFT JOIN Submission ON Assignment.id = Submission.assignment_id AND Submission.student_id = ?", studentID).
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status IN ?", []string{"published", "closed"})

	// Filter status
	if statusFilter != nil && *statusFilter != "" {
		if *statusFilter == "closed" {
			query = query.Where("Assignment.status = ?", "closed")
		} else if *statusFilter == "not_started" {
			query = query.Where("Submission.id IS NULL OR Submission.status = ?", "not_started")
		} else {
			query = query.Where("Submission.status = ?", *statusFilter)
		}
	}

	// Filter subject
	if subjectIDFilter != nil {
		query = query.Where("ClassSubject.subject_id = ?", *subjectIDFilter)
	}

	// Count total
	var total int64
	countQuery := query
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch items
	var items []StudentAssignmentItem
	err := query.Order("Assignment.due_at DESC").Limit(limit).Offset(offset).Find(&items).Error

	return items, total, err
}

func (r *studentRepository) FindAssignmentDetailForStudent(assignmentID, studentID int64) (*StudentAssignmentDetail, error) {
	var assignment model.Assignment
	err := r.db.Preload("Questions", func(db *gorm.DB) *gorm.DB {
		return db.Order("order_no ASC")
	}).Where("id = ?", assignmentID).First(&assignment).Error
	if err != nil {
		return nil, err
	}

	// Cari submission siswa
	var submission model.Submission
	submissionErr := r.db.Where("assignment_id = ? AND student_id = ?", assignmentID, studentID).First(&submission).Error

	var submissionStatus string
	var submissionID *int64
	var consentAt *time.Time

	if errors.Is(submissionErr, gorm.ErrRecordNotFound) {
		submissionStatus = "not_started"
	} else if submissionErr != nil {
		return nil, submissionErr
	} else {
		submissionStatus = submission.Status
		submissionID = &submission.ID
		consentAt = submission.ConsentAt
	}

	return &StudentAssignmentDetail{
		ID:               assignment.ID,
		Title:            assignment.Title,
		Instructions:     assignment.Instructions,
		DueAt:            assignment.DueAt,
		TimeLimitMinutes: assignment.TimeLimitMinutes,
		Status:           assignment.Status,
		SubmissionStatus: submissionStatus,
		SubmissionID:     submissionID,
		ConsentAt:        consentAt,
		Questions:        assignment.Questions,
	}, nil
}

func (r *studentRepository) GetAssignmentAccess(assignmentID int64) (*AssignmentAccess, error) {
	var access AssignmentAccess
	err := r.db.Table("Assignment").
		Select("Assignment.status, ClassSubject.class_id").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Where("Assignment.id = ?", assignmentID).
		Scan(&access).Error
	if err != nil {
		return nil, err
	}
	if access.Status == "" {
		return nil, gorm.ErrRecordNotFound
	}
	return &access, nil
}
