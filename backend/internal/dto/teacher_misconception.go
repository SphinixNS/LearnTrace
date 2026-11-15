package dto

import "time"

// MisconceptionPattern adalah satu pola salah yang berulang pada jawaban satu
// soal. RoughShare adalah perkiraan porsi jawaban yang menunjukkan pola itu
// (0..1) dan boleh kosong bila AI tidak yakin.
type MisconceptionPattern struct {
	Pattern    string   `json:"pattern"`
	RoughShare *float64 `json:"rough_share,omitempty"`
}

// MisconceptionSummaryResponse adalah respons POST
// /api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary.
// Anonymized selalu true karena nama/email/kelas siswa tidak pernah dikirim
// ke AI. Hasil tidak disimpan ke database.
type MisconceptionSummaryResponse struct {
	QuestionID   int64                  `json:"question_id"`
	AnswersCount int                    `json:"answers_count"`
	Summary      string                 `json:"summary"`
	Patterns     []MisconceptionPattern `json:"patterns"`
	Suggestion   string                 `json:"suggestion"`
	Anonymized   bool                   `json:"anonymized"`
	ModelUsed    string                 `json:"model_used"`
	CreatedAt    time.Time              `json:"created_at"`
}
