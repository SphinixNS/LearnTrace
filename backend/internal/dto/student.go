package dto

import (
	"encoding/json"
	"time"
)

// StudentDashboardResponse adalah respons GET /api/v1/student/dashboard.
type StudentDashboardResponse struct {
	NotStartedCount  int               `json:"not_started_count"`
	InProgressCount  int               `json:"in_progress_count"`
	SubmittedCount   int               `json:"submitted_count"`
	GradedCount      int               `json:"graded_count"`
	NearestDeadlines []NearestDeadline `json:"nearest_deadlines"`
}

// NearestDeadline adalah satu item deadline terdekat di dashboard siswa.
type NearestDeadline struct {
	AssignmentID int64     `json:"assignment_id"`
	Title        string    `json:"title"`
	SubjectName  string    `json:"subject_name"`
	DueAt        time.Time `json:"due_at"`
}

// StudentAssignmentListItem adalah satu baris daftar tugas siswa.
type StudentAssignmentListItem struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	SubjectID        int64     `json:"subject_id"`
	SubjectName      string    `json:"subject_name"`
	ClassName        string    `json:"class_name"`
	DueAt            time.Time `json:"due_at"`
	Status           string    `json:"status"`            // not_started | in_progress | submitted | graded
	AssignmentStatus string    `json:"assignment_status"` // published | closed
	QuestionCount    int       `json:"question_count"`
	Score            *float64  `json:"score,omitempty"` // hanya jika sudah dinilai
}

// StudentQuestionResponse adalah soal yang ditampilkan ke siswa (TANPA answer_key/alt_keywords).
type StudentQuestionResponse struct {
	ID       int64   `json:"id"`
	OrderNo  int     `json:"order_no"`
	Type     string  `json:"type"`
	Prompt   string  `json:"prompt"`
	Language *string `json:"language,omitempty"`
	Weight   float64 `json:"weight"`
}

// StudentAssignmentDetailResponse adalah detail tugas untuk siswa.
type StudentAssignmentDetailResponse struct {
	ID               int64                     `json:"id"`
	Title            string                    `json:"title"`
	Instructions     *string                   `json:"instructions,omitempty"`
	DueAt            time.Time                 `json:"due_at"`
	TimeLimitMinutes *int                      `json:"time_limit_minutes,omitempty"`
	Status           string                    `json:"status"`            // published | closed
	SubmissionStatus string                    `json:"submission_status"` // not_started | in_progress | submitted | graded
	SubmissionID     *int64                    `json:"submission_id,omitempty"`
	ConsentAt        *time.Time                `json:"consent_at,omitempty"`
	RecordingNotice  string                    `json:"recording_notice"`
	Questions        []StudentQuestionResponse `json:"questions"`
}

// StudentAssignmentListResponse adalah wrapper untuk daftar tugas siswa dengan paginasi.
type StudentAssignmentListResponse struct {
	Items          []StudentAssignmentListItem `json:"items"`
	SubjectOptions []StudentSubjectOption      `json:"subject_options"`
	Total          int64                       `json:"total"`
	Page           int                         `json:"page"`
	Limit          int                         `json:"limit"`
}

type StudentSubjectOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// StartAssignmentRequest adalah body POST /api/v1/student/assignments/:id/start.
// consent wajib bernilai true agar pencatatan aktivitas disetujui siswa.
type StartAssignmentRequest struct {
	Consent bool `json:"consent"`
}

// StudentStartedQuestion adalah satu soal beserta answer_id milik siswa.
// question_id dipakai (bukan id) sesuai kontrak BE-11.
type StudentStartedQuestion struct {
	QuestionID int64   `json:"question_id"`
	AnswerID   int64   `json:"answer_id"`
	Type       string  `json:"type"`
	Prompt     string  `json:"prompt"`
	Language   *string `json:"language"`
	Weight     float64 `json:"weight"`
	Content    *string `json:"content"`
}

// StartAssignmentResponse adalah respons POST /api/v1/student/assignments/:id/start.
type StartAssignmentResponse struct {
	SubmissionID     int64                    `json:"submission_id"`
	Status           string                   `json:"status"`
	StartedAt        time.Time                `json:"started_at"`
	ExpiresAt        time.Time                `json:"expires_at"`
	RemainingSeconds int64                    `json:"remaining_seconds"`
	Questions        []StudentStartedQuestion `json:"questions"`
}

// SubmitSubmissionResponse adalah respons POST /api/v1/student/submissions/:id/submit.
type SubmitSubmissionResponse struct {
	SubmissionID    int64     `json:"submission_id"`
	Status          string    `json:"status"`
	SubmittedAt     time.Time `json:"submitted_at"`
	TotalScore      float64   `json:"total_score"`
	AutoGradedCount int       `json:"auto_graded_count"`
}

// SubmissionResultAnswer adalah satu jawaban pada hasil pengerjaan siswa.
type SubmissionResultAnswer struct {
	QuestionID int64    `json:"question_id"`
	Prompt     string   `json:"prompt"`
	Type       string   `json:"type"`
	Weight     float64  `json:"weight"`
	Content    *string  `json:"content"`
	Score      *float64 `json:"score"`
	Feedback   *string  `json:"feedback"`
	AutoGraded bool     `json:"auto_graded"`
}

// SubmissionResultResponse adalah respons GET /api/v1/student/submissions/:id/result.
type SubmissionResultResponse struct {
	SubmissionID    int64                    `json:"submission_id"`
	Status          string                   `json:"status"`
	TotalScore      float64                  `json:"total_score"`
	GeneralFeedback *string                  `json:"general_feedback"`
	GradedAt        *time.Time               `json:"graded_at"`
	Answers         []SubmissionResultAnswer `json:"answers"`
}

// ActivityEventBatchRequest adalah body POST /api/v1/student/submissions/:id/events.
type ActivityEventBatchRequest struct {
	Events []ActivityEventInput `json:"events"`
}

// ActivityEventInput adalah satu catatan aktivitas dari browser.
type ActivityEventInput struct {
	Seq            int             `json:"seq"`
	Type           string          `json:"type"`
	AnswerID       *int64          `json:"answer_id"`
	ClientOffsetMs int             `json:"client_offset_ms"`
	Payload        json.RawMessage `json:"payload"`
}

// ActivityEventBatchResponse merangkum hasil penerimaan satu batch aktivitas.
type ActivityEventBatchResponse struct {
	Accepted int `json:"accepted"`
	Skipped  int `json:"skipped"`
	LastSeq  int `json:"last_seq"`
}
