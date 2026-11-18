package repository

import (
	"encoding/json"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SimilarityAnswerRow adalah satu jawaban yang ikut perbandingan pada satu
// tugas. Hanya pengerjaan berstatus submitted/graded, soal bukan short, dan
// jawaban minimal 10 karakter yang diambil.
type SimilarityAnswerRow struct {
	AnswerID        int64
	QuestionID      int64
	QuestionPrompt  string
	QuestionType    string
	QuestionOrderNo int
	Content         string
	AnswerUpdatedAt time.Time
	SubmissionID    int64
	StudentID       int64
	StudentName     string
}

// SimilarityPasteEvent adalah event paste/drop yang dipakai mencocokkan
// tempelan identik. AnswerID null berarti event milik sesi, bukan satu jawaban.
type SimilarityPasteEvent struct {
	SubmissionID int64
	AnswerID     *int64
	Payload      json.RawMessage
}

// SimilarityRepository menyediakan data BE-22. Semua metode menerima ID tugas
// atau ID jawaban; pemilik tugas diperiksa di service lewat TeacherRepository.
type SimilarityRepository interface {
	// ListSimilarityAnswers mengambil jawaban yang layak dibandingkan.
	// questionID nil berarti seluruh soal tugas.
	ListSimilarityAnswers(assignmentID int64, questionID *int64) ([]SimilarityAnswerRow, error)
	// ListSimilarityPasteEvents mengambil seluruh event paste/drop pada tugas.
	ListSimilarityPasteEvents(assignmentID int64) ([]SimilarityPasteEvent, error)
	// ListCachedSimilarities mengambil cache hasil untuk pasangan di antara
	// answerIDs. Pasangan di luar daftar itu tidak dikembalikan.
	ListCachedSimilarities(answerIDs []int64) ([]model.SimilarityResult, error)
	// UpsertSimilarities menyimpan hasil hitung baru. Pasangan yang sudah ada
	// diperbarui (answer_id_a < answer_id_b unik).
	UpsertSimilarities(rows []model.SimilarityResult) error
	// QuestionBelongsToAssignment memastikan question_id yang difilter memang
	// soal tugas tersebut, bukan tugas lain.
	QuestionBelongsToAssignment(assignmentID, questionID int64) (bool, error)
}

type gormSimilarityRepository struct {
	db *gorm.DB
}

func NewSimilarityRepository(db *gorm.DB) SimilarityRepository {
	return &gormSimilarityRepository{db: db}
}

func (r *gormSimilarityRepository) ListSimilarityAnswers(assignmentID int64, questionID *int64) ([]SimilarityAnswerRow, error) {
	query := r.db.Table("`answer` AS ans").
		Select(
			"ans.id AS answer_id, ans.question_id, ans.content, ans.updated_at, "+
				"q.prompt AS question_prompt, q.type AS question_type, q.order_no AS question_order_no, "+
				"s.id AS submission_id, st.id AS student_id, st.name AS student_name",
		).
		Joins("JOIN `submission` AS s ON s.id = ans.submission_id").
		Joins("JOIN `question` AS q ON q.id = ans.question_id").
		Joins("JOIN `student` AS st ON st.id = s.student_id").
		Where("s.assignment_id = ?", assignmentID).
		Where("s.status IN ?", []string{"submitted", "graded"}).
		Where("q.type <> ?", "short").
		Where("ans.content IS NOT NULL AND CHAR_LENGTH(TRIM(ans.content)) >= ?", 10)

	if questionID != nil {
		query = query.Where("ans.question_id = ?", *questionID)
	}

	var rows []SimilarityAnswerRow
	err := query.Order("q.order_no ASC, ans.question_id ASC, ans.id ASC").Scan(&rows).Error
	return rows, err
}

func (r *gormSimilarityRepository) ListSimilarityPasteEvents(assignmentID int64) ([]SimilarityPasteEvent, error) {
	var rows []SimilarityPasteEvent
	err := r.db.Table("`activityevent` AS e").
		Select("e.submission_id, e.answer_id, e.payload").
		Joins("JOIN `submission` AS s ON s.id = e.submission_id").
		Where("s.assignment_id = ? AND e.type IN ?", assignmentID, []string{"paste", "drop"}).
		Scan(&rows).Error
	return rows, err
}

func (r *gormSimilarityRepository) ListCachedSimilarities(answerIDs []int64) ([]model.SimilarityResult, error) {
	if len(answerIDs) == 0 {
		return []model.SimilarityResult{}, nil
	}

	var rows []model.SimilarityResult
	err := r.db.
		Where("answer_id_a IN ? AND answer_id_b IN ?", answerIDs, answerIDs).
		Find(&rows).Error
	return rows, err
}

func (r *gormSimilarityRepository) UpsertSimilarities(rows []model.SimilarityResult) error {
	if len(rows) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "answer_id_a"}, {Name: "answer_id_b"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"question_id", "score", "level", "paste_identical", "matched_parts", "updated_at",
		}),
	}).Omit(clause.Associations).CreateInBatches(&rows, 200).Error
}

func (r *gormSimilarityRepository) QuestionBelongsToAssignment(assignmentID, questionID int64) (bool, error) {
	var count int64
	err := r.db.Table("`question`").
		Where("id = ? AND assignment_id = ?", questionID, assignmentID).
		Count(&count).Error
	return count > 0, err
}
