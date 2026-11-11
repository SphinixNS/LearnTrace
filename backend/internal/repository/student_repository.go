package repository

import (
	"errors"
	"math"
	"time"

	"backend/internal/grading"
	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrStudentHasNoClass dikembalikan saat profil siswa ada tetapi belum
// terdaftar di kelas mana pun.
var ErrStudentHasNoClass = errors.New("siswa belum terdaftar di kelas")

// ErrSubmissionAlreadySubmitted dikembalikan saat pengerjaan yang sudah
// dikumpulkan atau dinilai tidak boleh dimulai ulang.
var ErrSubmissionAlreadySubmitted = errors.New("tugas sudah dikumpulkan")

// ErrSubmissionLocked dikembalikan saat pengerjaan sudah dinilai sehingga
// tidak boleh dikumpulkan ulang.
var ErrSubmissionLocked = errors.New("pengerjaan sudah dinilai")

var (
	ErrActivitySubmissionNotFound   = errors.New("pengerjaan tidak ditemukan")
	ErrActivitySubmissionForbidden  = errors.New("pengerjaan milik siswa lain")
	ErrActivitySubmissionLocked     = errors.New("pengerjaan sudah dinilai")
	ErrActivitySubmissionNotStarted = errors.New("pengerjaan belum dimulai")
	ErrActivitySequenceInvalid      = errors.New("nomor urut aktivitas tidak valid")
	ErrActivityAnswerInvalid        = errors.New("answer_id bukan milik pengerjaan")
)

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
	ID               int64
	Title            string
	SubjectID        int64
	SubjectName      string
	ClassName        string
	DueAt            time.Time
	Status           string
	AssignmentStatus string
	QuestionCount    int
	Score            *float64
}

// StudentSubjectOption adalah mapel yang tersedia bagi siswa di kelasnya.
type StudentSubjectOption struct {
	ID   int64
	Name string
}

// AssignmentAccess adalah status tugas, kelas pemiliknya, dan aturan waktunya.
// Dipakai untuk membedakan tugas tidak ada, bukan untuk kelas siswa, dan belum
// tersedia, sekaligus menghitung expires_at saat pengerjaan dimulai.
type AssignmentAccess struct {
	Status           string
	ClassID          int64
	DueAt            time.Time
	TimeLimitMinutes *int
}

// StartedQuestion adalah satu soal beserta answer_id yang dipakai BE-11.
type StartedQuestion struct {
	QuestionID int64
	AnswerID   int64
	Type       string
	Prompt     string
	Language   *string
	Weight     float64
	Content    *string
}

// StartedSubmission adalah hasil memulai pengerjaan: submission beserta seluruh
// soal dan answer yang dibuat untuknya.
type StartedSubmission struct {
	Submission model.Submission
	Questions  []StartedQuestion
}

// SubmittedSubmission adalah hasil mengumpulkan tugas beserta jumlah jawaban
// yang dinilai otomatis.
type SubmittedSubmission struct {
	Submission      model.Submission
	AutoGradedCount int
}

// SubmissionAnswerResult adalah satu jawaban pada hasil pengerjaan siswa.
type SubmissionAnswerResult struct {
	QuestionID int64
	Prompt     string
	Type       string
	Weight     float64
	Content    *string
	Score      *float64
	Feedback   *string
	AutoGraded bool
}

// ActivityEventBatchResult menyatakan jumlah aktivitas yang diterima/dilewati.
type ActivityEventBatchResult struct {
	Accepted int
	Skipped  int
	LastSeq  int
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
	ListStudentSubjectOptions(studentID int64) ([]StudentSubjectOption, error)

	// FindAssignmentDetailForStudent mengambil detail tugas untuk siswa.
	FindAssignmentDetailForStudent(assignmentID, studentID int64) (*StudentAssignmentDetail, error)

	// GetAssignmentAccess mengambil status dan kelas tugas tanpa filter status,
	// agar service bisa membedakan not-found, forbidden, dan not-available.
	GetAssignmentAccess(assignmentID int64) (*AssignmentAccess, error)

	// FindSubmissionByAssignmentStudent mengambil submission siswa untuk satu tugas.
	FindSubmissionByAssignmentStudent(assignmentID, studentID int64) (*model.Submission, error)

	// StartSubmission membuat submission in_progress beserta satu Answer untuk
	// setiap soal. Kalau submission in_progress sudah ada, submission itu dipakai
	// ulang dan Answer yang belum ada dilengkapi. Idempoten.
	StartSubmission(assignmentID, studentID int64, now time.Time) (*StartedSubmission, error)

	// FindStudentByUserIDOnly memetakan user_id ke student tanpa mensyaratkan
	// siswa sudah terdaftar di kelas. Dipakai endpoint pengerjaan BE-13.
	FindStudentByUserIDOnly(userID int64) (*model.Student, error)

	// FindSubmissionByID mengambil submission berdasarkan ID tanpa filter pemilik.
	FindSubmissionByID(submissionID int64) (*model.Submission, error)

	// SubmitSubmission mengunci submission, menilai otomatis soal short yang
	// punya answer_key, lalu mengubah status menjadi submitted.
	SubmitSubmission(submissionID int64, now time.Time) (*SubmittedSubmission, error)

	// ListSubmissionAnswers mengambil jawaban satu submission berurutan sesuai
	// Question.order_no.
	ListSubmissionAnswers(submissionID int64) ([]SubmissionAnswerResult, error)

	// AppendActivityEvents menyimpan batch aktivitas secara atomik dan idempoten.
	AppendActivityEvents(studentID, submissionID int64, events []model.ActivityEvent) (*ActivityEventBatchResult, error)

	// BE-12: workspace dan autosave jawaban.

	// FindStudentSubmissionDetail mengambil pengerjaan beserta tugas dan seluruh
	// jawabannya, dipakai workspace dan halaman baca-saja.
	FindStudentSubmissionDetail(submissionID int64) (*StudentSubmissionContext, error)

	// FindAnswerContext mengambil jawaban beserta pemilik, status, dan batas
	// waktu pengerjaannya.
	FindAnswerContext(answerID int64) (*AnswerContext, error)

	// UpdateAnswerContent menyimpan isi jawaban apa adanya dalam satu statement
	// UPDATE atomik: pemilik, status pengerjaan, dan sisa waktu diperiksa di
	// WHERE, sehingga submit yang bersamaan tidak bisa menjalankan balik cek di
	// service. Mengembalikan false kalau tidak ada baris yang berubah.
	UpdateAnswerContent(studentID, answerID int64, content string, now time.Time) (bool, error)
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
		Select("Assignment.id").
		Joins("JOIN ClassSubject ON Assignment.class_subject_id = ClassSubject.id").
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Where("Assignment.status IN ?", []string{"published", "closed"})

	// Tugas yang masih bisa dimulai hanya yang berstatus published.
	publishedAssignmentIDs := r.db.Table("Assignment").
		Select("Assignment.id").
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
			ClassSubject.subject_id as subject_id,
			Assignment.status as assignment_status,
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

func (r *studentRepository) ListStudentSubjectOptions(studentID int64) ([]StudentSubjectOption, error) {
	var classStudent model.ClassStudent
	if err := r.db.Where("student_id = ?", studentID).First(&classStudent).Error; err != nil {
		return nil, err
	}

	var subjects []StudentSubjectOption
	err := r.db.Table("ClassSubject").
		Select("DISTINCT Subject.id as id, Subject.name as name").
		Joins("JOIN Subject ON ClassSubject.subject_id = Subject.id").
		Where("ClassSubject.class_id = ?", classStudent.ClassID).
		Order("Subject.name ASC").
		Find(&subjects).Error
	return subjects, err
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
		Select("Assignment.status, ClassSubject.class_id, Assignment.due_at, Assignment.time_limit_minutes").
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
func (r *studentRepository) FindSubmissionByAssignmentStudent(assignmentID, studentID int64) (*model.Submission, error) {
	var submission model.Submission
	err := r.db.Where("assignment_id = ? AND student_id = ?", assignmentID, studentID).First(&submission).Error
	if err != nil {
		return nil, err
	}
	return &submission, nil
}

func (r *studentRepository) StartSubmission(assignmentID, studentID int64, now time.Time) (*StartedSubmission, error) {
	var result StartedSubmission

	err := r.db.Transaction(func(tx *gorm.DB) error {
		submission, err := findOrCreateSubmission(tx, assignmentID, studentID, now)
		if err != nil {
			return err
		}

		var questions []model.Question
		if err := tx.Where("assignment_id = ?", assignmentID).
			Order("order_no ASC").
			Find(&questions).Error; err != nil {
			return err
		}

		var answers []model.Answer
		if err := tx.Where("submission_id = ?", submission.ID).Find(&answers).Error; err != nil {
			return err
		}
		answerByQuestion := make(map[int64]model.Answer, len(answers))
		for _, answer := range answers {
			answerByQuestion[answer.QuestionID] = answer
		}

		result.Questions = make([]StartedQuestion, 0, len(questions))
		for _, question := range questions {
			answer, exists := answerByQuestion[question.ID]
			if !exists {
				answer = model.Answer{
					SubmissionID: submission.ID,
					QuestionID:   question.ID,
					CreatedAt:    now,
					UpdatedAt:    now,
				}
				// Abaikan bentrok kalau request lain lebih dulu membuat Answer
				// yang sama, lalu ambil baris yang sudah ada.
				res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&answer)
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected == 0 {
					// Locking read agar baris yang baru dibuat transaksi lain
					// tetap terlihat meski snapshot REPEATABLE READ sudah lama.
					if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
						Where("submission_id = ? AND question_id = ?", submission.ID, question.ID).
						First(&answer).Error; err != nil {
						return err
					}
				}
			}

			result.Questions = append(result.Questions, StartedQuestion{
				QuestionID: question.ID,
				AnswerID:   answer.ID,
				Type:       question.Type,
				Prompt:     question.Prompt,
				Language:   question.Language,
				Weight:     question.Weight,
				Content:    answer.Content,
			})
		}

		result.Submission = *submission
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// findOrCreateSubmission mengambil submission siswa untuk satu tugas atau
// membuatnya. Submission in_progress dipakai ulang; submission not_started
// diubah menjadi in_progress. Submission yang sudah dikumpulkan ditolak.
func findOrCreateSubmission(tx *gorm.DB, assignmentID, studentID int64, now time.Time) (*model.Submission, error) {
	var submission model.Submission
	err := tx.Where("assignment_id = ? AND student_id = ?", assignmentID, studentID).First(&submission).Error

	if err == nil {
		switch submission.Status {
		case "in_progress":
			// Lengkapi timestamp lama yang belum terisi tanpa menggeser waktu mulai.
			updates := map[string]interface{}{}
			if submission.StartedAt == nil {
				updates["started_at"] = now
				submission.StartedAt = &now
			}
			if submission.ConsentAt == nil {
				updates["consent_at"] = now
				submission.ConsentAt = &now
			}
			if len(updates) > 0 {
				updates["updated_at"] = now
				if err := tx.Model(&submission).Updates(updates).Error; err != nil {
					return nil, err
				}
			}
			return &submission, nil
		case "not_started":
			submission.Status = "in_progress"
			submission.ConsentAt = &now
			submission.StartedAt = &now
			submission.UpdatedAt = now
			if err := tx.Model(&submission).Updates(map[string]interface{}{
				"status":     "in_progress",
				"consent_at": now,
				"started_at": now,
				"updated_at": now,
			}).Error; err != nil {
				return nil, err
			}
			return &submission, nil
		default:
			return nil, ErrSubmissionAlreadySubmitted
		}
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	submission = model.Submission{
		AssignmentID: assignmentID,
		StudentID:    studentID,
		Status:       "in_progress",
		ConsentAt:    &now,
		StartedAt:    &now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&submission)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		// Request lain membuat submission yang sama lebih dulu. Locking read
		// dipakai agar baris itu terlihat meski snapshot transaksi sudah lama.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("assignment_id = ? AND student_id = ?", assignmentID, studentID).
			First(&submission).Error; err != nil {
			return nil, err
		}
		if submission.Status != "in_progress" {
			return nil, ErrSubmissionAlreadySubmitted
		}
	}
	return &submission, nil
}

func (r *studentRepository) FindStudentByUserIDOnly(userID int64) (*model.Student, error) {
	var student model.Student
	if err := r.db.Where("user_id = ?", userID).First(&student).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

func (r *studentRepository) FindSubmissionByID(submissionID int64) (*model.Submission, error) {
	var submission model.Submission
	if err := r.db.Where("id = ?", submissionID).First(&submission).Error; err != nil {
		return nil, err
	}
	return &submission, nil
}

func (r *studentRepository) SubmitSubmission(submissionID int64, now time.Time) (*SubmittedSubmission, error) {
	var result SubmittedSubmission

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Kunci baris submission supaya dua request submit bersamaan tidak
		// sama-sama lolos dan menilai ganda.
		var submission model.Submission
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", submissionID).
			First(&submission).Error; err != nil {
			return err
		}

		switch submission.Status {
		case "submitted":
			return ErrSubmissionAlreadySubmitted
		case "graded":
			return ErrSubmissionLocked
		}

		var answers []model.Answer
		if err := tx.Preload("Question").
			Where("submission_id = ?", submissionID).
			Order("id ASC").
			Find(&answers).Error; err != nil {
			return err
		}

		autoGradedCount := 0
		for i := range answers {
			answer := &answers[i]
			if answer.Question.Type != "short" {
				continue
			}
			score, graded := grading.ShortAnswerScore(
				answer.Question.Weight,
				answer.Question.AnswerKey,
				answer.Question.AltKeywords,
				answer.Content,
			)
			if !graded {
				continue
			}

			answer.Score = &score
			answer.AutoGraded = true
			answer.UpdatedAt = now
			if err := tx.Model(answer).Updates(map[string]interface{}{
				"score":       score,
				"auto_graded": true,
				"updated_at":  now,
			}).Error; err != nil {
				return err
			}
			autoGradedCount++
		}

		// total_score dijumlahkan dari semua jawaban yang sudah punya nilai.
		var totalScore float64
		for _, answer := range answers {
			if answer.Score != nil {
				totalScore += *answer.Score
			}
		}
		// Pembulatan dua desimal supaya total resmi sama dengan nilai yang
		// tersimpan di kolom DECIMAL, bukan hasil float seperti 0.30000000000000004.
		totalScore = math.Round(totalScore*100) / 100

		submission.Status = "submitted"
		submission.SubmittedAt = &now
		submission.TotalScore = &totalScore
		submission.UpdatedAt = now
		if err := tx.Model(&submission).Updates(map[string]interface{}{
			"status":       "submitted",
			"submitted_at": now,
			"total_score":  totalScore,
			"updated_at":   now,
		}).Error; err != nil {
			return err
		}

		result.Submission = submission
		result.AutoGradedCount = autoGradedCount
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *studentRepository) ListSubmissionAnswers(submissionID int64) ([]SubmissionAnswerResult, error) {
	var results []SubmissionAnswerResult
	err := r.db.Table("Answer").
		Select("Answer.question_id, Question.prompt, Question.type, Question.weight, Answer.content, Answer.score, Answer.feedback, Answer.auto_graded").
		Joins("JOIN Question ON Answer.question_id = Question.id").
		Where("Answer.submission_id = ?", submissionID).
		Order("Question.order_no ASC").
		Scan(&results).Error
	return results, err
}

func (r *studentRepository) AppendActivityEvents(studentID, submissionID int64, events []model.ActivityEvent) (*ActivityEventBatchResult, error) {
	result := &ActivityEventBatchResult{}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var submission model.Submission
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&submission, submissionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrActivitySubmissionNotFound
			}
			return err
		}
		if submission.StudentID != studentID {
			return ErrActivitySubmissionForbidden
		}
		switch submission.Status {
		case "in_progress", "submitted":
		case "graded":
			return ErrActivitySubmissionLocked
		default:
			return ErrActivitySubmissionNotStarted
		}

		answerIDSet := make(map[int64]struct{})
		for _, event := range events {
			if event.AnswerID != nil {
				answerIDSet[*event.AnswerID] = struct{}{}
			}
		}
		answerIDs := make([]int64, 0, len(answerIDSet))
		for answerID := range answerIDSet {
			answerIDs = append(answerIDs, answerID)
		}
		if len(answerIDs) > 0 {
			var ownedAnswerIDs []int64
			if err := tx.Model(&model.Answer{}).
				Where("submission_id = ? AND id IN ?", submissionID, answerIDs).
				Pluck("id", &ownedAnswerIDs).Error; err != nil {
				return err
			}
			if len(ownedAnswerIDs) != len(answerIDs) {
				return ErrActivityAnswerInvalid
			}
		}

		var lastSeq int
		if err := tx.Model(&model.ActivityEvent{}).
			Where("submission_id = ?", submissionID).
			Select("COALESCE(MAX(seq), 0)").
			Scan(&lastSeq).Error; err != nil {
			return err
		}

		seqs := make([]int, len(events))
		for i, event := range events {
			seqs[i] = event.Seq
		}
		var existingSeqs []int
		if len(seqs) > 0 {
			if err := tx.Model(&model.ActivityEvent{}).
				Where("submission_id = ? AND seq IN ?", submissionID, seqs).
				Pluck("seq", &existingSeqs).Error; err != nil {
				return err
			}
		}
		existing := make(map[int]struct{}, len(existingSeqs))
		for _, seq := range existingSeqs {
			existing[seq] = struct{}{}
		}

		for _, event := range events {
			if _, ok := existing[event.Seq]; ok {
				result.Skipped++
				continue
			}
			if event.Seq <= lastSeq {
				return ErrActivitySequenceInvalid
			}

			event.ID = 0
			event.SubmissionID = submissionID
			event.CreatedAt = time.Now()
			if err := tx.Create(&event).Error; err != nil {
				if isDuplicateEntry(err) {
					result.Skipped++
					existing[event.Seq] = struct{}{}
					continue
				}
				return err
			}
			result.Accepted++
			lastSeq = event.Seq
		}

		if err := tx.Model(&model.ActivityEvent{}).
			Where("submission_id = ?", submissionID).
			Select("COALESCE(MAX(seq), 0)").
			Scan(&result.LastSeq).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
