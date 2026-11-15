package repository

import (
	"backend/internal/model"

	"gorm.io/gorm"
)

// MisconceptionQuestionContext adalah data minimal satu soal yang dibutuhkan
// ringkasan miskonsepsi (BE-27): tugas pemilik, tipe, prompt, dan bahasa.
type MisconceptionQuestionContext struct {
	QuestionID   int64
	AssignmentID int64
	QuestionType string
	Prompt       string
	Language     *string
}

// MisconceptionAnswerRow adalah satu jawaban terkumpul untuk soal yang
// diringkas. Nama, email, dan kelas siswa sengaja tidak diambil supaya tidak
// mungkin ikut ke prompt AI.
type MisconceptionAnswerRow struct {
	AnswerID     int64
	SubmissionID int64
	Content      string
}

// MisconceptionRepository menyediakan data BE-27. Pemilik tugas diperiksa di
// service lewat TeacherRepository, sama seperti alur BE-22/BE-23.
type MisconceptionRepository interface {
	// FindMisconceptionQuestionContext memastikan soal memang milik tugas.
	// gorm.ErrRecordNotFound berarti soal tidak ada di tugas tersebut.
	FindMisconceptionQuestionContext(assignmentID, questionID int64) (*MisconceptionQuestionContext, error)
	// ListMisconceptionAnswers mengambil jawaban berstatus submitted/graded
	// dengan isi tidak kosong, tanpa identitas siswa.
	ListMisconceptionAnswers(assignmentID, questionID int64) ([]MisconceptionAnswerRow, error)
	// ListMisconceptionAnswerEvents mengambil event aktivitas seluruh jawaban
	// terpilih dalam satu query untuk menghitung metrik ringkas per jawaban.
	ListMisconceptionAnswerEvents(answerIDs []int64) ([]model.ActivityEvent, error)
	// ListMisconceptionSimilarities membaca cache kemiripan BE-22 untuk
	// pasangan di antara answerIDs. Tidak menghitung ulang pasangan.
	ListMisconceptionSimilarities(answerIDs []int64) ([]model.SimilarityResult, error)
}

type gormMisconceptionRepository struct {
	db *gorm.DB
}

func NewMisconceptionRepository(db *gorm.DB) MisconceptionRepository {
	return &gormMisconceptionRepository{db: db}
}

func (r *gormMisconceptionRepository) FindMisconceptionQuestionContext(assignmentID, questionID int64) (*MisconceptionQuestionContext, error) {
	var row MisconceptionQuestionContext
	err := r.db.Table("`Question` AS q").
		Select("q.id AS question_id, q.assignment_id, q.type AS question_type, q.prompt, q.language").
		Where("q.id = ? AND q.assignment_id = ?", questionID, assignmentID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.QuestionID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *gormMisconceptionRepository) ListMisconceptionAnswers(assignmentID, questionID int64) ([]MisconceptionAnswerRow, error) {
	var rows []MisconceptionAnswerRow
	err := r.db.Table("`Answer` AS ans").
		Select("ans.id AS answer_id, ans.submission_id, ans.content").
		Joins("JOIN `Submission` AS s ON s.id = ans.submission_id").
		Where("s.assignment_id = ? AND ans.question_id = ?", assignmentID, questionID).
		Where("s.status IN ?", []string{"submitted", "graded"}).
		Where("ans.content IS NOT NULL AND CHAR_LENGTH(TRIM(ans.content)) > 0").
		Order("ans.id ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *gormMisconceptionRepository) ListMisconceptionAnswerEvents(answerIDs []int64) ([]model.ActivityEvent, error) {
	if len(answerIDs) == 0 {
		return []model.ActivityEvent{}, nil
	}
	var events []model.ActivityEvent
	err := r.db.
		Where("answer_id IN ?", answerIDs).
		Order("answer_id ASC, seq ASC").
		Find(&events).Error
	return events, err
}

func (r *gormMisconceptionRepository) ListMisconceptionSimilarities(answerIDs []int64) ([]model.SimilarityResult, error) {
	if len(answerIDs) < 2 {
		return []model.SimilarityResult{}, nil
	}
	var rows []model.SimilarityResult
	err := r.db.
		Where("answer_id_a IN ? AND answer_id_b IN ?", answerIDs, answerIDs).
		Find(&rows).Error
	return rows, err
}

// compile-time guard: pastikan tipe memenuhi antarmuka.
var _ MisconceptionRepository = (*gormMisconceptionRepository)(nil)
