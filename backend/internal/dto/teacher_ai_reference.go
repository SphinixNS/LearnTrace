package dto

import "time"

// AIReferenceItem adalah satu baris referensi dari satu model AI. status
// berisi "success" atau "failed"; content hanya terisi saat success.
type AIReferenceItem struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	Status       string  `json:"status"` // success | failed
	ErrorMessage *string `json:"error_message"`
	Content      *string `json:"content"`
}

// AIReferenceQuestionItem adalah satu soal beserta referensi kelima modelnya.
// generated_at adalah waktu referensi terakhir dibuat untuk soal itu.
type AIReferenceQuestionItem struct {
	QuestionID  int64             `json:"question_id"`
	Prompt      string            `json:"prompt"`
	Type        string            `json:"type"`
	References  []AIReferenceItem `json:"references"`
	GeneratedAt *time.Time        `json:"generated_at"`
}

// AIReferenceListResponse adalah respons GET
// /api/v1/teacher/assignments/:id/ai-references. info diisi saat referensi AI
// tidak diaktifkan untuk tugas ini atau AI belum dikonfigurasi.
type AIReferenceListResponse struct {
	Items []AIReferenceQuestionItem `json:"items"`
	Info  *string                   `json:"info,omitempty"`
}
