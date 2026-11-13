package repository

import (
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AnswerSummaryContext adalah data minimal satu jawaban yang dibutuhkan
// ringkasan proses (BE-23): pemilik tugas, status pengerjaan, dan ambang tempel
// tugas. Isi jawaban tidak diambil karena ringkasan hanya memakai metrik.
type AnswerSummaryContext struct {
	AnswerID         int64
	SubmissionID     int64
	AssignmentID     int64
	QuestionID       int64
	QuestionType     string
	SubmissionStatus string
	StartedAt        *time.Time
	PasteHigh        float64
	PasteMedium      float64
}

// AnalysisSummaryRepository menyediakan data BE-23. Pemilik tugas diperiksa di
// service lewat TeacherRepository, sama seperti alur monitoring BE-15.
type AnalysisSummaryRepository interface {
	// FindAnswerSummaryContext mengambil satu jawaban beserta submission dan
	// tugasnya. gorm.ErrRecordNotFound berarti jawaban tidak ada.
	FindAnswerSummaryContext(answerID int64) (*AnswerSummaryContext, error)
	// ListAnswerEvents mengambil seluruh ActivityEvent milik satu jawaban,
	// diurutkan per seq. Ringkasan proses hanya memakai event jawaban itu
	// (bukan event sesi tanpa answer_id) supaya metrik dan evidence mencerminkan
	// soal yang diringkas.
	ListAnswerEvents(answerID int64) ([]model.ActivityEvent, error)
	// FindAnswerContentLength mengembalikan jumlah karakter (bukan byte) isi
	// satu jawaban untuk pembilang paste_ratio mesin metrik BE-15.
	FindAnswerContentLength(answerID int64) (int, error)
	// FindAnalysisSummary mengambil ringkasan tersimpan satu jawaban.
	// gorm.ErrRecordNotFound berarti ringkasan belum pernah dibuat.
	FindAnalysisSummary(answerID int64) (*model.AnalysisSummary, error)
	// UpsertAnalysisSummary menyimpan ringkasan; satu jawaban hanya punya satu
	// ringkasan sehingga pembuatan ulang menimpa baris lama.
	UpsertAnalysisSummary(row *model.AnalysisSummary) error
}

type gormAnalysisSummaryRepository struct {
	db *gorm.DB
}

func NewAnalysisSummaryRepository(db *gorm.DB) AnalysisSummaryRepository {
	return &gormAnalysisSummaryRepository{db: db}
}

func (r *gormAnalysisSummaryRepository) FindAnswerSummaryContext(answerID int64) (*AnswerSummaryContext, error) {
	var row AnswerSummaryContext
	err := r.db.Table("`Answer` AS ans").
		Select(
			"ans.id AS answer_id, ans.submission_id, s.assignment_id, ans.question_id, "+
				"q.type AS question_type, s.status AS submission_status, s.started_at, "+
				"a.paste_high, a.paste_medium",
		).
		Joins("JOIN `Submission` AS s ON s.id = ans.submission_id").
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Joins("JOIN `Question` AS q ON q.id = ans.question_id").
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

// ListAnswerEvents mengambil seluruh ActivityEvent satu jawaban, diurutkan
// per seq. Event sesi (answer_id NULL) tidak diambil karena bukan bagian
// pengerjaan soal yang diringkas.
func (r *gormAnalysisSummaryRepository) ListAnswerEvents(answerID int64) ([]model.ActivityEvent, error) {
	var events []model.ActivityEvent
	err := r.db.
		Where("answer_id = ?", answerID).
		Order("seq ASC").
		Find(&events).Error
	return events, err
}

// FindAnswerContentLength menghitung panjang isi jawaban dalam karakter.
// CHAR_LENGTH dipakai agar teks multibyte dihitung sebagai karakter, selaras
// dengan SumAnswerContentLengths pada metrik BE-15.
func (r *gormAnalysisSummaryRepository) FindAnswerContentLength(answerID int64) (int, error) {
	var row struct {
		Chars int
	}
	err := r.db.Table("`Answer`").
		Select("COALESCE(CHAR_LENGTH(COALESCE(content, '')), 0) AS chars").
		Where("id = ?", answerID).
		Scan(&row).Error
	if err != nil {
		return 0, err
	}
	return row.Chars, nil
}

func (r *gormAnalysisSummaryRepository) FindAnalysisSummary(answerID int64) (*model.AnalysisSummary, error) {
	var row model.AnalysisSummary
	if err := r.db.Where("answer_id = ?", answerID).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormAnalysisSummaryRepository) UpsertAnalysisSummary(row *model.AnalysisSummary) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "answer_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"level", "summary", "evidence", "source", "created_at", "updated_at",
		}),
	}).Omit(clause.Associations).Create(row).Error
}
