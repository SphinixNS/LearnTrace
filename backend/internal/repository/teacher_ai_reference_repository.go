package repository

import (
	"backend/internal/model"

	"gorm.io/gorm"
)

// ReferenceQuestionRow adalah satu soal yang boleh dibuatkan referensi AI:
// essay, code, dan query. Soal short tidak pernah masuk daftar ini.
type ReferenceQuestionRow struct {
	ID       int64
	Prompt   string
	Type     string
	Language *string
}

// AssignmentReferenceContext adalah status pembuatan referensi satu tugas.
type AssignmentReferenceContext struct {
	AssignmentID       int64
	AIReferenceEnabled bool
}

// QuestionReferenceContext adalah satu soal beserta tugasnya, untuk
// regenerasi referensi satu soal (BE-24).
type QuestionReferenceContext struct {
	QuestionID         int64
	AssignmentID       int64
	QuestionType       string
	Prompt             string
	Language           *string
	AIReferenceEnabled bool
}

// AIReferenceRepository menyediakan data referensi jawaban AI (BE-24).
type AIReferenceRepository interface {
	// FindAssignmentReferenceContext membaca tanda ai_reference_enabled satu
	// tugas. gorm.ErrRecordNotFound berarti tugas tidak ada.
	FindAssignmentReferenceContext(assignmentID int64) (*AssignmentReferenceContext, error)
	// ListReferenceQuestions mengembalikan soal essay/code/query satu tugas
	// berurutan per order_no. Soal short tidak pernah ikut.
	ListReferenceQuestions(assignmentID int64) ([]ReferenceQuestionRow, error)
	// ListReferencesByQuestions mengembalikan seluruh baris referensi untuk
	// daftar soal yang diberikan.
	ListReferencesByQuestions(questionIDs []int64) ([]model.AIReferenceAnswer, error)
	// FindQuestionReferenceContext membaca satu soal beserta tugasnya untuk
	// regenerasi. gorm.ErrRecordNotFound berarti soal tidak ada.
	FindQuestionReferenceContext(questionID int64) (*QuestionReferenceContext, error)
	// ReplaceQuestionReferences menghapus referensi lama satu soal lalu
	// menyimpan baris baru dalam satu transaksi, sehingga UNIQUE(question_id,
	// model) selalu terjaga dan tidak ada campuran hasil lama-baru.
	ReplaceQuestionReferences(questionID int64, rows []model.AIReferenceAnswer) error
}

type gormAIReferenceRepository struct {
	db *gorm.DB
}

func NewAIReferenceRepository(db *gorm.DB) AIReferenceRepository {
	return &gormAIReferenceRepository{db: db}
}

func (r *gormAIReferenceRepository) FindAssignmentReferenceContext(assignmentID int64) (*AssignmentReferenceContext, error) {
	var row AssignmentReferenceContext
	err := r.db.Table("`Assignment`").
		Select("id AS assignment_id, ai_reference_enabled").
		Where("id = ?", assignmentID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.AssignmentID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *gormAIReferenceRepository) ListReferenceQuestions(assignmentID int64) ([]ReferenceQuestionRow, error) {
	var rows []ReferenceQuestionRow
	err := r.db.Table("`Question`").
		Select("id, prompt, type, language").
		Where("assignment_id = ? AND type IN ('essay', 'code', 'query')", assignmentID).
		Order("order_no ASC, id ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *gormAIReferenceRepository) ListReferencesByQuestions(questionIDs []int64) ([]model.AIReferenceAnswer, error) {
	if len(questionIDs) == 0 {
		return []model.AIReferenceAnswer{}, nil
	}
	var rows []model.AIReferenceAnswer
	err := r.db.
		Where("question_id IN ?", questionIDs).
		Order("question_id ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *gormAIReferenceRepository) FindQuestionReferenceContext(questionID int64) (*QuestionReferenceContext, error) {
	var row QuestionReferenceContext
	err := r.db.Table("`Question` AS q").
		Select(
			"q.id AS question_id, q.assignment_id, q.type AS question_type, q.prompt, q.language, "+
				"a.ai_reference_enabled",
		).
		Joins("JOIN `Assignment` AS a ON a.id = q.assignment_id").
		Where("q.id = ?", questionID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.QuestionID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

// ReplaceQuestionReferences menimpa seluruh referensi satu soal dalam satu
// transaksi. Hapus-dulu-lalu-simpan menjamin tidak ada campuran baris lama
// dan baru saat pembuatan ulang.
func (r *gormAIReferenceRepository) ReplaceQuestionReferences(questionID int64, rows []model.AIReferenceAnswer) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("question_id = ?", questionID).Delete(&model.AIReferenceAnswer{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
}

// compile-time guard: pastikan tipe memenuhi antarmuka.
var _ AIReferenceRepository = (*gormAIReferenceRepository)(nil)
