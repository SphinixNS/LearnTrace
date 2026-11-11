package dto

import "time"

// QuestionRequest adalah bentuk soal yang dikirim saat membuat/mengubah tugas.
type QuestionRequest struct {
	OrderNo     int      `json:"order_no" binding:"required,min=1"`
	Type        string   `json:"type" binding:"required,oneof=essay code query short"`
	Prompt      string   `json:"prompt" binding:"required"`
	Language    *string  `json:"language"`
	Weight      float64  `json:"weight" binding:"required,gt=0"`
	AnswerKey   *string  `json:"answer_key"`
	AltKeywords []string `json:"alt_keywords"`
}

// CreateAssignmentRequest adalah body POST /api/v1/teacher/assignments.
// ClassID adalah ID kelas (Class.id), bukan ID ClassSubject.
type CreateAssignmentRequest struct {
	ClassID          int64             `json:"class_id" binding:"required,min=1"`
	Title            string            `json:"title" binding:"required,max=200"`
	Instructions     *string           `json:"instructions"`
	DueAt            time.Time         `json:"due_at" binding:"required"`
	TimeLimitMinutes *int              `json:"time_limit_minutes" binding:"omitempty,min=1"`
	PasteHigh        float64           `json:"paste_high" binding:"min=0,max=100"`
	PasteMedium      float64           `json:"paste_medium" binding:"min=0,max=100"`
	Questions        []QuestionRequest `json:"questions" binding:"required,min=1,dive"`
}

// UpdateAssignmentRequest adalah body PUT /api/v1/teacher/assignments/:id.
// ClassID adalah ID kelas (Class.id), bukan ID ClassSubject.
type UpdateAssignmentRequest struct {
	ClassID          int64             `json:"class_id" binding:"required,min=1"`
	Title            string            `json:"title" binding:"required,max=200"`
	Instructions     *string           `json:"instructions"`
	DueAt            time.Time         `json:"due_at" binding:"required"`
	TimeLimitMinutes *int              `json:"time_limit_minutes" binding:"omitempty,min=1"`
	PasteHigh        float64           `json:"paste_high" binding:"min=0,max=100"`
	PasteMedium      float64           `json:"paste_medium" binding:"min=0,max=100"`
	Questions        []QuestionRequest `json:"questions" binding:"required,min=1,dive"`
}

// AssignmentListItem adalah satu baris daftar tugas guru.
type AssignmentListItem struct {
	ID              int64     `json:"id"`
	Title           string    `json:"title"`
	ClassID         int64     `json:"class_id"`
	ClassName       string    `json:"class_name"`
	SubjectName     string    `json:"subject_name"`
	Status          string    `json:"status"`
	DueAt           time.Time `json:"due_at"`
	QuestionCount   int       `json:"question_count"`
	SubmissionCount int       `json:"submission_count"`
	GradedCount     int       `json:"graded_count"`
}

// QuestionResponse adalah soal yang ditampilkan ke guru.
type QuestionResponse struct {
	ID          int64    `json:"id"`
	OrderNo     int      `json:"order_no"`
	Type        string   `json:"type"`
	Prompt      string   `json:"prompt"`
	Language    *string  `json:"language"`
	Weight      float64  `json:"weight"`
	AnswerKey   *string  `json:"answer_key"`
	AltKeywords []string `json:"alt_keywords"`
}

// SubmissionSummary adalah ringkasan pengerjaan untuk halaman detail tugas.
type SubmissionSummary struct {
	StudentID   int64      `json:"student_id"`
	StudentName string     `json:"student_name"`
	Status      string     `json:"status"`
	SubmittedAt *time.Time `json:"submitted_at"`
	TotalScore  *float64   `json:"total_score"`
}

// AssignmentDetailResponse adalah detail tugas lengkap dengan soal dan submissions.
type AssignmentDetailResponse struct {
	ID                 int64               `json:"id"`
	ClassID            int64               `json:"class_id"`
	ClassName          string              `json:"class_name"`
	SubjectName        string              `json:"subject_name"`
	Title              string              `json:"title"`
	Instructions       *string             `json:"instructions"`
	DueAt              time.Time           `json:"due_at"`
	TimeLimitMinutes   *int                `json:"time_limit_minutes"`
	Status             string              `json:"status"`
	PasteHigh          float64             `json:"paste_high"`
	PasteMedium        float64             `json:"paste_medium"`
	Questions          []QuestionResponse  `json:"questions"`
	Submissions        []SubmissionSummary `json:"submissions"`
	AIReferenceEnabled bool                `json:"ai_reference_enabled"`
	PublishedAt        *time.Time          `json:"published_at"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

// AssignmentDefaultsResponse adalah nilai default untuk field tugas.
type AssignmentDefaultsResponse struct {
	PasteHigh        float64 `json:"paste_high"`
	PasteMedium      float64 `json:"paste_medium"`
	TimeLimitMinutes *int    `json:"time_limit_minutes"`
}
