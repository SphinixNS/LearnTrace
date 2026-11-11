package dto

import (
	"encoding/json"
	"time"
)

// TeacherSubmissionListItem adalah satu baris tabel monitoring satu tugas.
// paste_ratio, typing_cpm, tab_leaves, dan level dihitung server dari
// ActivityEvent, bukan dari angka yang dikirim frontend. SubmissionID null
// berarti siswa kelas tersebut belum mulai mengerjakan (status not_started).
type TeacherSubmissionListItem struct {
	SubmissionID *int64     `json:"submission_id"`
	StudentID    int64      `json:"student_id"`
	StudentName  string     `json:"student_name"`
	Status       string     `json:"status"`
	StartedAt    *time.Time `json:"started_at"`
	SubmittedAt  *time.Time `json:"submitted_at"`
	TotalScore   *float64   `json:"total_score"`
	PasteRatio   float64    `json:"paste_ratio"`
	PasteCount   int        `json:"paste_count"`
	TypingCPM    float64    `json:"typing_cpm"`
	TabLeaves    int        `json:"tab_leaves"`
	Level        string     `json:"level"`
	GradedAt     *time.Time `json:"graded_at"`
}

// TeacherSubmissionListResponse adalah respons
// GET /api/v1/teacher/assignments/:id/submissions.
type TeacherSubmissionListResponse struct {
	Items []TeacherSubmissionListItem `json:"items"`
	Total int64                       `json:"total"`
	Page  int                         `json:"page"`
	Limit int                         `json:"limit"`
}

// TeacherSubmissionAnswer adalah satu jawaban pada halaman tinjau guru.
// answer_key tidak pernah dikirim karena guru sudah memilikinya lewat detail tugas.
type TeacherSubmissionAnswer struct {
	AnswerID   int64    `json:"answer_id"`
	QuestionID int64    `json:"question_id"`
	Prompt     string   `json:"prompt"`
	Type       string   `json:"type"`
	Weight     float64  `json:"weight"`
	Content    *string  `json:"content"`
	Score      *float64 `json:"score"`
	Feedback   *string  `json:"feedback"`
	AutoGraded bool     `json:"auto_graded"`
}

// TeacherSubmissionStudent adalah identitas siswa pada detail pengerjaan.
type TeacherSubmissionStudent struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// TeacherSubmissionAssignment adalah identitas tugas pada detail pengerjaan.
type TeacherSubmissionAssignment struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	ClassName   string `json:"class_name"`
	SubjectName string `json:"subject_name"`
}

// TeacherSubmissionMetrics adalah seluruh metrik indikator satu pengerjaan.
type TeacherSubmissionMetrics struct {
	PasteRatio          float64 `json:"paste_ratio"`
	PasteCount          int     `json:"paste_count"`
	PasteChars          int     `json:"paste_chars"`
	TypingCPM           float64 `json:"typing_cpm"`
	DeleteRatio         float64 `json:"delete_ratio"`
	LongPauses          int     `json:"long_pauses"`
	TabLeaves           int     `json:"tab_leaves"`
	TabHiddenSeconds    float64 `json:"tab_hidden_seconds"`
	TabLeaveBeforePaste bool    `json:"tab_leave_before_paste"`
}

// TeacherSubmissionDetailResponse adalah respons
// GET /api/v1/teacher/submissions/:id.
type TeacherSubmissionDetailResponse struct {
	SubmissionID    int64                       `json:"submission_id"`
	Student         TeacherSubmissionStudent    `json:"student"`
	Assignment      TeacherSubmissionAssignment `json:"assignment"`
	Status          string                      `json:"status"`
	StartedAt       *time.Time                  `json:"started_at"`
	SubmittedAt     *time.Time                  `json:"submitted_at"`
	TotalScore      *float64                    `json:"total_score"`
	GeneralFeedback *string                     `json:"general_feedback"`
	GradedAt        *time.Time                  `json:"graded_at"`
	Answers         []TeacherSubmissionAnswer   `json:"answers"`
	Metrics         TeacherSubmissionMetrics    `json:"metrics"`
	Level           string                      `json:"level"`
	LevelReason     string                      `json:"level_reason"`
}

// TeacherSubmissionReplayAnswer adalah jawaban yang dapat diputar ulang.
// Soal short sengaja tidak disertakan.
type TeacherSubmissionReplayAnswer struct {
	AnswerID   int64  `json:"answer_id"`
	QuestionID int64  `json:"question_id"`
	Type       string `json:"type"`
}

// TeacherSubmissionReplayEvent adalah satu event pengerjaan untuk replay.
type TeacherSubmissionReplayEvent struct {
	Seq            int             `json:"seq"`
	Type           string          `json:"type"`
	AnswerID       *int64          `json:"answer_id"`
	ClientOffsetMs int             `json:"client_offset_ms"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      time.Time       `json:"created_at"`
}

// TeacherSubmissionReplayResponse adalah respons GET
// /api/v1/teacher/submissions/:id/replay. HasMore true berarti masih ada event
// berikutnya yang bisa diambil dengan after_seq = seq event terakhir.
// ReplayUnavailable true berarti seluruh soal pengerjaan ini tidak bisa
// diputar ulang (semuanya short), sehingga answers kosong memang wajar.
type TeacherSubmissionReplayResponse struct {
	SubmissionID      int64                           `json:"submission_id"`
	Answers           []TeacherSubmissionReplayAnswer `json:"answers"`
	Events            []TeacherSubmissionReplayEvent  `json:"events"`
	HasMore           bool                            `json:"has_more"`
	ReplayUnavailable bool                            `json:"replay_unavailable"`
}

// TeacherSubmissionTimelineItem adalah satu kejadian penting pada linimasa.
type TeacherSubmissionTimelineItem struct {
	At         time.Time `json:"at"`
	Type       string    `json:"type"`
	Label      string    `json:"label"`
	DurationMs int       `json:"duration_ms"`
	AnswerID   *int64    `json:"answer_id"`
}

// TeacherSubmissionTimelineResponse adalah respons GET
// /api/v1/teacher/submissions/:id/timeline.
type TeacherSubmissionTimelineResponse struct {
	Items []TeacherSubmissionTimelineItem `json:"items"`
}

// GradeSubmissionAnswerRequest adalah satu nilai dan feedback dari guru.
type GradeSubmissionAnswerRequest struct {
	AnswerID int64    `json:"answer_id"`
	Score    *float64 `json:"score"`
	Feedback *string  `json:"feedback"`
}

// GradeSubmissionRequest adalah body PUT
// /api/v1/teacher/submissions/:id/grade.
type GradeSubmissionRequest struct {
	Answers         []GradeSubmissionAnswerRequest `json:"answers"`
	GeneralFeedback *string                        `json:"general_feedback"`
}

// GradedSubmissionAnswer adalah nilai jawaban yang tersimpan.
type GradedSubmissionAnswer struct {
	AnswerID   int64   `json:"answer_id"`
	Score      float64 `json:"score"`
	Feedback   *string `json:"feedback"`
	AutoGraded bool    `json:"auto_graded"`
}

// GradeSubmissionResponse adalah hasil PUT
// /api/v1/teacher/submissions/:id/grade.
type GradeSubmissionResponse struct {
	SubmissionID int64                    `json:"submission_id"`
	TotalScore   float64                  `json:"total_score"`
	GradedAt     time.Time                `json:"graded_at"`
	Answers      []GradedSubmissionAnswer `json:"answers"`
}

// AutoGradeSubmissionResponse adalah hasil POST
// /api/v1/teacher/submissions/:id/auto-grade.
type AutoGradeSubmissionResponse struct {
	UpdatedCount int                      `json:"updated_count"`
	Answers      []GradedSubmissionAnswer `json:"answers"`
}
