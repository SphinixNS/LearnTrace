package dto

import "time"

// WorkspaceQuestion adalah satu soal beserta jawaban tersimpan di workspace siswa.
type WorkspaceQuestion struct {
	QuestionID int64   `json:"question_id"`
	AnswerID   int64   `json:"answer_id"`
	Type       string  `json:"type"`
	Prompt     string  `json:"prompt"`
	Language   *string `json:"language"`
	Weight     float64 `json:"weight"`
	Content    *string `json:"content"`
}

// StudentWorkspaceResponse adalah respons GET /api/v1/student/submissions/:id/workspace.
// Dipakai untuk memuat ulang workspace setelah refresh atau berpindah perangkat.
type StudentWorkspaceResponse struct {
	SubmissionID     int64               `json:"submission_id"`
	AssignmentID     int64               `json:"assignment_id"`
	Title            string              `json:"title"`
	Status           string              `json:"status"`
	StartedAt        *time.Time          `json:"started_at"`
	ExpiresAt        time.Time           `json:"expires_at"`
	RemainingSeconds int64               `json:"remaining_seconds"`
	Questions        []WorkspaceQuestion `json:"questions"`
}

// SaveAnswerRequest adalah body PUT /api/v1/student/answers/:answerId.
// Content berbentuk pointer agar body tanpa field content bisa ditolak sebagai
// VALIDATION_ERROR, sementara string kosong tetap sah (siswa menghapus jawaban).
type SaveAnswerRequest struct {
	Content *string `json:"content"`
}

// SaveAnswerResponse adalah respons PUT /api/v1/student/answers/:answerId.
type SaveAnswerResponse struct {
	AnswerID int64     `json:"answer_id"`
	SavedAt  time.Time `json:"saved_at"`
	Length   int       `json:"length"`
}

// StudentSubmissionAnswer adalah satu jawaban pada halaman baca-saja pengerjaan.
type StudentSubmissionAnswer struct {
	AnswerID   int64    `json:"answer_id"`
	QuestionID int64    `json:"question_id"`
	OrderNo    int      `json:"order_no"`
	Type       string   `json:"type"`
	Prompt     string   `json:"prompt"`
	Language   *string  `json:"language"`
	Weight     float64  `json:"weight"`
	Content    *string  `json:"content"`
	Score      *float64 `json:"score"`
	Feedback   *string  `json:"feedback"`
	AutoGraded bool     `json:"auto_graded"`
}

// StudentSubmissionDetailResponse adalah respons GET /api/v1/student/submissions/:id.
// Dipakai untuk halaman baca-saja setelah dikumpulkan dan tidak pernah memuat
// answer_key atau alt_keywords.
type StudentSubmissionDetailResponse struct {
	SubmissionID     int64                       `json:"submission_id"`
	AssignmentID     int64                       `json:"assignment_id"`
	Title            string                      `json:"title"`
	Status           string                      `json:"status"`
	StartedAt        *time.Time                  `json:"started_at"`
	SubmittedAt      *time.Time                  `json:"submitted_at"`
	ExpiresAt        time.Time                   `json:"expires_at"`
	RemainingSeconds int64                       `json:"remaining_seconds"`
	TotalScore       *float64                    `json:"total_score"`
	GeneralFeedback  *string                     `json:"general_feedback"`
	GradedAt         *time.Time                  `json:"graded_at"`
	Answers          []StudentSubmissionAnswer   `json:"answers"`
}
