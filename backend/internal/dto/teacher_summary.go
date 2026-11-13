package dto

import "time"

// TeacherSummaryEvidence adalah satu butir penunjuk waktu pada ringkasan proses
// (BE-23). seq dan offset_ms dipakai frontend untuk melompat ke titik itu di
// tab Replay.
type TeacherSummaryEvidence struct {
	Label    string `json:"label"`
	Type     string `json:"type"`
	Seq      int    `json:"seq"`
	OffsetMs int    `json:"offset_ms"`
}

// TeacherAnswerSummaryResponse adalah respons POST dan GET
// /api/v1/teacher/answers/:answerId/summary. level selalu hasil hitung backend
// (bukan klaim AI), dan source berisi "ai" atau "template".
type TeacherAnswerSummaryResponse struct {
	AnswerID  int64                     `json:"answer_id"`
	Level     string                    `json:"level"`
	Summary   string                    `json:"summary"`
	Evidence  []TeacherSummaryEvidence  `json:"evidence"`
	Source    string                    `json:"source"`
	CreatedAt time.Time                 `json:"created_at"`
}
