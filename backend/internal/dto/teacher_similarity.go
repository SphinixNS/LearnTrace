package dto

// TeacherSimilarityStudent adalah identitas siswa pada satu pasangan jawaban.
// ID yang dikirim adalah ID profil Student, sama seperti tabel monitoring.
type TeacherSimilarityStudent struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// TeacherSimilarityMatchedPart adalah frasa yang sama di kedua jawaban.
type TeacherSimilarityMatchedPart struct {
	Text string `json:"text"`
}

// TeacherSimilarityItem adalah satu pasangan jawaban mirip pada satu soal.
// score adalah Jaccard 0–1 dan paste_identical indikator terpisah; keduanya
// tidak digabung menjadi satu angka.
type TeacherSimilarityItem struct {
	ResultID       int64                          `json:"result_id"`
	QuestionID     int64                          `json:"question_id"`
	QuestionPrompt string                         `json:"question_prompt"`
	StudentA       TeacherSimilarityStudent       `json:"student_a"`
	StudentB       TeacherSimilarityStudent       `json:"student_b"`
	AnswerIDA      int64                          `json:"answer_id_a"`
	AnswerIDB      int64                          `json:"answer_id_b"`
	Score          float64                        `json:"score"`
	Level          string                         `json:"level"`
	PasteIdentical bool                           `json:"paste_identical"`
	MatchedParts   []TeacherSimilarityMatchedPart `json:"matched_parts"`
}

// TeacherSimilarityListResponse adalah respons
// GET /api/v1/teacher/assignments/:id/similarities.
type TeacherSimilarityListResponse struct {
	Items []TeacherSimilarityItem `json:"items"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
}
