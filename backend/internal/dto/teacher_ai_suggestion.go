package dto

import "time"

// AISuggestionAnswer adalah satu saran nilai dan feedback untuk satu jawaban.
// Ini usulan saja — guru menyimpan keputusan lewat form penilaian BE-17.
type AISuggestionAnswer struct {
	AnswerID          int64   `json:"answer_id"`
	QuestionID        int64   `json:"question_id"`
	QuestionPrompt    string  `json:"question_prompt"`
	Type              string  `json:"type"`
	Weight            float64 `json:"weight"`
	SuggestedScore    float64 `json:"suggested_score"` // selalu 0..weight
	SuggestedFeedback *string `json:"suggested_feedback"`
}

// AISuggestionResponse adalah respons POST
// /api/v1/teacher/submissions/:id/ai-suggestion. Hasil tidak pernah disimpan
// ke database; menekan tombol lagi memanggil AI lagi.
type AISuggestionResponse struct {
	Suggestions               []AISuggestionAnswer `json:"suggestions"`
	GeneralFeedbackSuggestion *string              `json:"general_feedback_suggestion"`
	ModelUsed                 string               `json:"model_used"`
	CreatedAt                 time.Time            `json:"created_at"`
}
