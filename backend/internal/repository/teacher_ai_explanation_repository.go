package repository

import "gorm.io/gorm"

// AnswerExplanationContext adalah data minimal satu jawaban yang dibutuhkan
// penjelas kode (BE-26): pemilik tugas, tipe soal, bahasa, dan teks kode.
// Nama siswa sengaja tidak diambil karena tidak pernah dikirim ke AI.
type AnswerExplanationContext struct {
	AnswerID     int64
	SubmissionID int64
	AssignmentID int64
	QuestionID   int64
	QuestionType string
	Prompt       string
	Language     *string
	Content      *string
}

// AIExplanationRepository menyediakan data BE-26. Pemilik tugas diperiksa di
// service lewat TeacherRepository, sama seperti alur BE-23 dan BE-24.
type AIExplanationRepository interface {
	// FindAnswerExplanationContext mengambil satu jawaban beserta soal dan
	// tugasnya. gorm.ErrRecordNotFound berarti jawaban tidak ada.
	FindAnswerExplanationContext(answerID int64) (*AnswerExplanationContext, error)
}

type gormAIExplanationRepository struct {
	db *gorm.DB
}

func NewAIExplanationRepository(db *gorm.DB) AIExplanationRepository {
	return &gormAIExplanationRepository{db: db}
}

func (r *gormAIExplanationRepository) FindAnswerExplanationContext(answerID int64) (*AnswerExplanationContext, error) {
	var row AnswerExplanationContext
	err := r.db.Table("`answer` AS ans").
		Select(
			"ans.id AS answer_id, ans.submission_id, s.assignment_id, ans.question_id, "+
				"q.type AS question_type, q.prompt, q.language, ans.content",
		).
		Joins("JOIN `submission` AS s ON s.id = ans.submission_id").
		Joins("JOIN `question` AS q ON q.id = ans.question_id").
		Where("ans.id = ?", answerID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.AnswerID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

// compile-time guard: pastikan tipe memenuhi antarmuka.
var _ AIExplanationRepository = (*gormAIExplanationRepository)(nil)
