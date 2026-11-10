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

// AssignmentSubmissionRow adalah satu baris tabel monitoring satu tugas.
// Metrik tidak diambil dari sini karena dihitung dari ActivityEvent.
// SubmissionID bernilai nil untuk siswa kelas yang belum mulai mengerjakan,
// sehingga statusnya `not_started` dan belum punya baris Submission.
type AssignmentSubmissionRow struct {
	SubmissionID *int64
	StudentID    int64
	StudentName  string
	Status       string
	StartedAt    *time.Time
	SubmittedAt  *time.Time
	TotalScore   *float64
	GradedAt     *time.Time
}

// TeacherSubmissionAnswerRow adalah satu jawaban pada detail pengerjaan guru.
type TeacherSubmissionAnswerRow struct {
	AnswerID   int64
	QuestionID int64
	OrderNo    int
	Prompt     string
	Type       string
	Weight     float64
	Content    *string
	Score      *float64
	Feedback   *string
	AutoGraded bool
}

// TeacherSubmissionRow adalah pengerjaan beserta siswa, tugas, dan jawabannya.
// Ambang paste ikut diambil supaya level bisa dihitung dari aturan tugas.
type TeacherSubmissionRow struct {
	SubmissionID    int64
	AssignmentID    int64
	AssignmentTitle string
	ClassName       string
	SubjectName     string
	PasteHigh       float64
	PasteMedium     float64
	StudentID       int64
	StudentName     string
	StudentEmail    string
	Status          string
	StartedAt       *time.Time
	SubmittedAt     *time.Time
	GradedAt        *time.Time
	TotalScore      *float64
	GeneralFeedback *string
	// Answers diisi manual lewat query terpisah, bukan relasi GORM.
	Answers []TeacherSubmissionAnswerRow `gorm:"-"`
}

// ListAssignmentSubmissions mengambil tabel monitoring satu tugas untuk semua
// siswa di kelas tugas tersebut. Siswa yang belum mulai tetap muncul dengan
// status `not_started` dan SubmissionID nil, supaya guru melihat seluruh kelas
// dan hitungan "belum mulai" benar. Pemilik tugas diperiksa service sebelum
// metode ini dipanggil.
func (r *gormTeacherRepository) ListAssignmentSubmissions(assignmentID, classID int64, statusFilter *string, search string, page, limit int) ([]AssignmentSubmissionRow, int64, error) {
	base := func() *gorm.DB {
		return r.db.Table("`ClassStudent` AS cs").
			Joins("JOIN `Student` AS st ON st.id = cs.student_id").
			Joins("JOIN `User` AS u ON u.id = st.user_id").
			Joins("LEFT JOIN `Submission` AS s ON s.student_id = cs.student_id AND s.assignment_id = ?", assignmentID).
			Where("cs.class_id = ?", classID)
	}

	applyFilters := func(query *gorm.DB) *gorm.DB {
		// Status siswa yang belum mulai tidak punya baris Submission.
		if statusFilter != nil && *statusFilter != "" {
			query = query.Where("COALESCE(s.status, 'not_started') = ?", *statusFilter)
		}
		if search != "" {
			like := "%" + search + "%"
			query = query.Where("(st.name LIKE ? OR u.email LIKE ?)", like, like)
		}
		return query
	}

	var total int64
	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []AssignmentSubmissionRow
	err := applyFilters(base()).
		Select(
			"s.id AS submission_id, st.id AS student_id, st.name AS student_name, " +
				"COALESCE(s.status, 'not_started') AS status, " +
				"s.started_at, s.submitted_at, s.total_score, s.graded_at",
		).
		Order("st.name ASC, st.id ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// FindTeacherSubmission mengambil satu pengerjaan beserta siswa, tugas, dan
// seluruh jawabannya. Pemeriksaan pemilik tugas dilakukan service.
func (r *gormTeacherRepository) FindTeacherSubmission(submissionID int64) (*TeacherSubmissionRow, error) {
	var row TeacherSubmissionRow
	err := r.db.Table("`Submission` AS s").
		Select(
			"s.id AS submission_id, s.assignment_id, a.title AS assignment_title, "+
				"c.name AS class_name, subj.name AS subject_name, "+
				"a.paste_high, a.paste_medium, "+
				"s.student_id, st.name AS student_name, u.email AS student_email, "+
				"s.status, s.started_at, s.submitted_at, s.graded_at, s.total_score, s.general_feedback",
		).
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `Class` AS c ON c.id = cs.class_id").
		Joins("JOIN `Subject` AS subj ON subj.id = cs.subject_id").
		Joins("JOIN `Student` AS st ON st.id = s.student_id").
		Joins("JOIN `User` AS u ON u.id = st.user_id").
		Where("s.id = ?", submissionID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.SubmissionID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var answers []TeacherSubmissionAnswerRow
	err = r.db.Table("`Answer` AS ans").
		Select(
			"ans.id AS answer_id, ans.question_id, q.order_no, q.prompt, q.type, "+
				"q.weight, ans.content, ans.score, ans.feedback, ans.auto_graded",
		).
		Joins("JOIN `Question` AS q ON q.id = ans.question_id").
		Where("ans.submission_id = ?", submissionID).
		Order("q.order_no ASC").
		Scan(&answers).Error
	if err != nil {
		return nil, err
	}
	row.Answers = answers

	return &row, nil
}

// ListSubmissionMetricEvents mengambil seluruh ActivityEvent milik beberapa
// pengerjaan sekaligus, dikelompokkan per submission dan diurutkan per seq.
func (r *gormTeacherRepository) ListSubmissionMetricEvents(submissionIDs []int64) (map[int64][]model.ActivityEvent, error) {
	result := make(map[int64][]model.ActivityEvent, len(submissionIDs))
	if len(submissionIDs) == 0 {
		return result, nil
	}

	var events []model.ActivityEvent
	err := r.db.
		Where("submission_id IN ?", submissionIDs).
		Order("submission_id ASC, seq ASC").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		result[event.SubmissionID] = append(result[event.SubmissionID], event)
	}
	return result, nil
}

// SumAnswerContentLengths menjumlahkan karakter isi jawaban per pengerjaan.
// CHAR_LENGTH dipakai agar teks multibyte dihitung sebagai karakter.
func (r *gormTeacherRepository) SumAnswerContentLengths(submissionIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(submissionIDs))
	if len(submissionIDs) == 0 {
		return result, nil
	}

	var rows []struct {
		SubmissionID int64
		Chars        int
	}
	err := r.db.Table("`Answer`").
		Select("submission_id, COALESCE(SUM(CHAR_LENGTH(COALESCE(content, ''))), 0) AS chars").
		Where("submission_id IN ?", submissionIDs).
		Group("submission_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.SubmissionID] = row.Chars
	}
	return result, nil
}

func (r *gormTeacherRepository) GradeSubmission(teacherID, submissionID int64, inputs []GradeAnswerInput, generalFeedback *string, now time.Time) (*GradeSubmissionResult, error) {
	result := &GradeSubmissionResult{SubmissionID: submissionID, GradedAt: now, Answers: make([]GradedAnswer, 0, len(inputs))}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		submission, answers, err := lockSubmissionForTeacher(tx, teacherID, submissionID)
		if err != nil {
			return err
		}
		if submission.Status != "submitted" && submission.Status != "graded" {
			return ErrTeacherSubmissionNotSubmitted
		}

		answersByID := make(map[int64]int, len(answers))
		for i := range answers {
			answersByID[answers[i].ID] = i
		}
		seen := make(map[int64]struct{}, len(inputs))
		for _, input := range inputs {
			if input.AnswerID < 1 {
				return ErrTeacherAnswerNotInSubmission
			}
			if _, duplicate := seen[input.AnswerID]; duplicate {
				return ErrTeacherAnswerNotInSubmission
			}
			seen[input.AnswerID] = struct{}{}

			answerIndex, exists := answersByID[input.AnswerID]
			if !exists {
				return ErrTeacherAnswerNotInSubmission
			}
			question := answers[answerIndex].Question
			score := input.Score
			if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
				return ErrTeacherInvalidScore
			}
			score = math.Round(score*100) / 100
			if score > question.Weight {
				return ErrTeacherScoreExceedsWeight
			}

			answer := &answers[answerIndex]
			answer.Score = &score
			answer.Feedback = input.Feedback
			answer.AutoGraded = false
			answer.UpdatedAt = now
			if err := tx.Model(answer).Updates(map[string]interface{}{
				"score":       score,
				"feedback":    input.Feedback,
				"auto_graded": false,
				"updated_at":  now,
			}).Error; err != nil {
				return err
			}
			result.Answers = append(result.Answers, GradedAnswer{
				AnswerID: input.AnswerID,
				Score:    score,
				Feedback: input.Feedback,
			})
		}

		totalScore := 0.0
		for _, answer := range answers {
			if answer.Score != nil {
				totalScore += *answer.Score
			}
		}
		if err := tx.Model(&submission).Updates(map[string]interface{}{
			"status":           "graded",
			"total_score":      totalScore,
			"general_feedback": generalFeedback,
			"graded_at":        now,
			"graded_by":        teacherID,
			"updated_at":       now,
		}).Error; err != nil {
			return err
		}

		result.TotalScore = totalScore
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *gormTeacherRepository) AutoGradeSubmission(teacherID, submissionID int64, now time.Time) (*AutoGradeSubmissionResult, error) {
	result := &AutoGradeSubmissionResult{Answers: make([]GradedAnswer, 0)}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		submission, answers, err := lockSubmissionForTeacher(tx, teacherID, submissionID)
		if err != nil {
			return err
		}
		if submission.Status != "submitted" && submission.Status != "graded" {
			return ErrTeacherSubmissionNotSubmitted
		}

		for i := range answers {
			answer := &answers[i]
			if answer.Question.Type != "short" {
				continue
			}
			if answer.Score != nil && !answer.AutoGraded {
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
			result.Answers = append(result.Answers, GradedAnswer{
				AnswerID:   answer.ID,
				Score:      score,
				AutoGraded: true,
			})
		}

		totalScore := 0.0
		for _, answer := range answers {
			if answer.Score != nil {
				totalScore += *answer.Score
			}
		}
		if err := tx.Model(&submission).Updates(map[string]interface{}{
			"total_score": totalScore,
			"updated_at":  now,
		}).Error; err != nil {
			return err
		}
		result.UpdatedCount = len(result.Answers)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func lockSubmissionForTeacher(tx *gorm.DB, teacherID, submissionID int64) (*model.Submission, []model.Answer, error) {
	var submission model.Submission
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&submission, submissionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrTeacherSubmissionNotFound
		}
		return nil, nil, err
	}

	var ownershipCount int64
	if err := tx.Table("`Assignment` AS a").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Where("a.id = ? AND cs.teacher_id = ?", submission.AssignmentID, teacherID).
		Count(&ownershipCount).Error; err != nil {
		return nil, nil, err
	}
	if ownershipCount == 0 {
		return nil, nil, ErrTeacherSubmissionForbidden
	}

	var answers []model.Answer
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("Question").
		Where("submission_id = ?", submissionID).
		Order("id ASC").
		Find(&answers).Error; err != nil {
		return nil, nil, err
	}
	return &submission, answers, nil
}
