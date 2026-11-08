package repository

import (
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

// StudentSubmissionQuestion adalah satu soal beserta jawaban tersimpan pada
// pengerjaan siswa. AnswerID bernilai 0 kalau baris Answer belum ada.
type StudentSubmissionQuestion struct {
	QuestionID int64
	AnswerID   int64
	OrderNo    int
	Type       string
	Prompt     string
	Language   *string
	Weight     float64
	Content    *string
	Score      *float64
	Feedback   *string
	AutoGraded bool
}

// StudentSubmissionContext adalah pengerjaan beserta info tugas dan seluruh
// jawabannya. Dipakai GET workspace dan GET detail pengerjaan (BE-12).
type StudentSubmissionContext struct {
	Submission       model.Submission
	Title            string
	DueAt            time.Time
	TimeLimitMinutes *int
	Questions        []StudentSubmissionQuestion
}

// AnswerContext adalah jawaban beserta pengerjaan dan tugas induknya. Dipakai
// untuk memeriksa pemilik, status, dan batas waktu sebelum menyimpan jawaban.
type AnswerContext struct {
	AnswerID         int64
	SubmissionID     int64
	StudentID        int64
	Status           string
	StartedAt        *time.Time
	SubmissionAt     time.Time
	DueAt            time.Time
	TimeLimitMinutes *int
}

func (r *studentRepository) FindStudentSubmissionDetail(submissionID int64) (*StudentSubmissionContext, error) {
	var row struct {
		model.Submission
		Title            string
		DueAt            time.Time
		TimeLimitMinutes *int
	}
	err := r.db.Table("`Submission` AS s").
		Select(
			"s.id, s.assignment_id, s.student_id, s.status, s.consent_at, s.started_at, " +
				"s.submitted_at, s.total_score, s.general_feedback, s.graded_at, s.graded_by, " +
				"s.created_at, s.updated_at, a.title, a.due_at, a.time_limit_minutes",
		).
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Where("s.id = ?", submissionID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var questions []StudentSubmissionQuestion
	err = r.db.Table("`Question` AS q").
		Select(
			"q.id AS question_id, COALESCE(ans.id, 0) AS answer_id, q.order_no, q.type, " +
				"q.prompt, q.language, q.weight, ans.content, ans.score, ans.feedback, " +
				"COALESCE(ans.auto_graded, 0) AS auto_graded",
		).
		Joins("LEFT JOIN `Answer` AS ans ON ans.question_id = q.id AND ans.submission_id = ?", submissionID).
		Where("q.assignment_id = ?", row.AssignmentID).
		Order("q.order_no ASC").
		Scan(&questions).Error
	if err != nil {
		return nil, err
	}

	return &StudentSubmissionContext{
		Submission:       row.Submission,
		Title:            row.Title,
		DueAt:            row.DueAt,
		TimeLimitMinutes: row.TimeLimitMinutes,
		Questions:        questions,
	}, nil
}

func (r *studentRepository) FindAnswerContext(answerID int64) (*AnswerContext, error) {
	var row struct {
		AnswerID         int64
		SubmissionID     int64
		StudentID        int64
		Status           string
		StartedAt        *time.Time
		SubmissionAt     time.Time
		DueAt            time.Time
		TimeLimitMinutes *int
	}
	err := r.db.Table("`Answer` AS ans").
		Select(
			"ans.id AS answer_id, s.id AS submission_id, s.student_id, s.status, " +
				"s.started_at, s.created_at AS submission_at, a.due_at, a.time_limit_minutes",
		).
		Joins("JOIN `Submission` AS s ON s.id = ans.submission_id").
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Where("ans.id = ?", answerID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.AnswerID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	return &AnswerContext{
		AnswerID:         row.AnswerID,
		SubmissionID:     row.SubmissionID,
		StudentID:        row.StudentID,
		Status:           row.Status,
		StartedAt:        row.StartedAt,
		SubmissionAt:     row.SubmissionAt,
		DueAt:            row.DueAt,
		TimeLimitMinutes: row.TimeLimitMinutes,
	}, nil
}

func (r *studentRepository) UpdateAnswerContent(answerID int64, content string, now time.Time) error {
	return r.db.Model(&model.Answer{}).
		Where("id = ?", answerID).
		Updates(map[string]interface{}{
			"content":    content,
			"updated_at": now,
		}).Error
}
