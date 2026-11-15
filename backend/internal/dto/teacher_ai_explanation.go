package dto

import "time"

// AIExplanationIssue adalah satu bagian kode yang berpotensi bermasalah.
// Line hanya diisi bila AI yakin nomor barisnya; selain itu null.
type AIExplanationIssue struct {
	Description string `json:"description"`
	Line        *int   `json:"line,omitempty"`
}

// AIExplanationResponse adalah respons POST
// /api/v1/teacher/answers/:answerId/ai-explanation. Penjelasan hanya dibaca
// guru; hasil tidak pernah disimpan ke database dan kode tidak dijalankan.
type AIExplanationResponse struct {
	AnswerID    int64                `json:"answer_id"`
	QuestionID  int64                `json:"question_id"`
	Explanation string               `json:"explanation"`
	Issues      []AIExplanationIssue `json:"issues"`
	Summary     string               `json:"summary"`
	ModelUsed   string               `json:"model_used"`
	CreatedAt   time.Time            `json:"created_at"`
}
