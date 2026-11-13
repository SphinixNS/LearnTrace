package service_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
	"backend/internal/service"
)

// fakeDetailProvider menyediakan data Tinjau (BE-15) untuk test saran AI.
type fakeDetailProvider struct {
	detail *dto.TeacherSubmissionDetailResponse
	err    error
}

func (f *fakeDetailProvider) GetSubmissionDetail(userID, submissionID int64) (*dto.TeacherSubmissionDetailResponse, error) {
	return f.detail, f.err
}

// chatSequence memutar jawaban AI per panggilan; habis memakai yang terakhir.
type chatSequence struct {
	responses []chatResponse
	err       error
	calls     int
	system    string
	user      string
}

type chatResponse struct {
	text  string
	valid bool
}

func (c *chatSequence) chat(cfg aigateway.Config, modelName, system, user string, timeout time.Duration) (string, error) {
	c.calls++
	c.system = system
	c.user = user
	if c.err != nil {
		return "", c.err
	}
	if len(c.responses) == 0 {
		return "", nil
	}
	i := c.calls - 1
	if i >= len(c.responses) {
		i = len(c.responses) - 1
	}
	return c.responses[i].text, nil
}

func strPtrSuggestion(value string) *string { return &value }
func floatPtrSuggestion(v float64) *float64 { return &v }

func suggestionDetail() *dto.TeacherSubmissionDetailResponse {
	content := "Fotosintesis adalah proses tumbuhan membuat makanan."
	score := 5.0
	feedback := "Jawaban benar."
	return &dto.TeacherSubmissionDetailResponse{
		SubmissionID: 100,
		Status:       "submitted",
		Assignment: dto.TeacherSubmissionAssignment{
			ID: 21, Title: "Ujian Biologi", ClassName: "VII-A", SubjectName: "Biologi",
		},
		Student: dto.TeacherSubmissionStudent{ID: 3, Name: "Rina", Email: "rina@example.test"},
		Answers: []dto.TeacherSubmissionAnswer{
			{AnswerID: 501, QuestionID: 101, Prompt: "Jelaskan fotosintesis.", Type: "essay", Weight: 10, Content: &content},
			{AnswerID: 502, QuestionID: 102, Prompt: "Ibukota Indonesia?", Type: "short", Weight: 5, Content: strPtrSuggestion("Jakarta"), Score: &score, Feedback: &feedback, AutoGraded: true},
			{AnswerID: 503, QuestionID: 103, Prompt: "Ibukota Jawa Barat?", Type: "short", Weight: 5, Content: strPtrSuggestion("Bandung")},
			{AnswerID: 504, QuestionID: 104, Prompt: "Buat fungsi tambah.", Type: "code", Weight: 15, Content: strPtrSuggestion("def tambah(a,b): return a+b")},
		},
		Metrics: dto.TeacherSubmissionMetrics{PasteRatio: 0.1, TypingCPM: 120, TabLeaves: 1},
		Level:   "sedang",
	}
}

func suggestionSettings() *fakeSettingsForSummary {
	return &fakeSettingsForSummary{cfg: aigateway.Config{
		BaseURL: "https://openrouter.ai/api/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b"},
	}}
}

func newSuggestionService(provider service.SuggestionDetailProvider, repo repository.TeacherRepository, settings SystemSettingServiceAlias, chat service.ChatFunc) service.TeacherAISuggestionService {
	return service.NewTeacherAISuggestionService(provider, repo, settings, chat)
}

const suggestionAIJSON = `{"suggestions": [
	{"question_id": 101, "suggested_score": 8, "suggested_feedback": "Penjelasan sudah tepat."},
	{"question_id": 103, "suggested_score": 5, "suggested_feedback": ""},
	{"question_id": 104, "suggested_score": 20, "suggested_feedback": "Kode berjalan."}
], "general_feedback": "Pengerjaan baik secara keseluruhan."}`

// TestSuggestGradesSuccess memastikan saran lengkap: skor dijangkar ke bobot,
// soal short yang sudah dinilai menyalin hasil auto-grade, dan nama siswa
// tidak pernah masuk prompt.
func TestSuggestGradesSuccess(t *testing.T) {
	repo := &mockTeacherRepository{shortAnswerKeys: map[int64]string{103: "Bandung"}}
	chat := &chatSequence{responses: []chatResponse{{text: suggestionAIJSON}}}
	svc := newSuggestionService(&fakeDetailProvider{detail: suggestionDetail()}, repo, suggestionSettings(), chat.chat)

	result, err := svc.SuggestGrades(2, 100)
	if err != nil {
		t.Fatalf("SuggestGrades gagal: %v", err)
	}

	if chat.calls != 1 {
		t.Fatalf("panggilan AI = %d, ingin 1", chat.calls)
	}
	if result.ModelUsed != "model-a" {
		t.Fatalf("model_used = %q, ingin \"model-a\"", result.ModelUsed)
	}
	if len(result.Suggestions) != 4 {
		t.Fatalf("jumlah saran = %d, ingin 4", len(result.Suggestions))
	}

	byAnswer := make(map[int64]dto.AISuggestionAnswer, len(result.Suggestions))
	for _, item := range result.Suggestions {
		byAnswer[item.AnswerID] = item
	}

	// Skor AI 20 untuk bobot 15 → dijangkar ke 15.
	if got := byAnswer[504].SuggestedScore; got != 15 {
		t.Fatalf("suggested_score soal 504 = %v, ingin 15 (dijangkar)", got)
	}
	// Soal short yang sudah dinilai menyalin skor auto-grade.
	if got := byAnswer[502].SuggestedScore; got != 5 {
		t.Fatalf("suggested_score soal 502 = %v, ingin 5 (salinan auto-grade)", got)
	}
	if byAnswer[502].SuggestedFeedback == nil ||
		!strings.Contains(*byAnswer[502].SuggestedFeedback, "Mengikuti") {
		t.Fatalf("feedback soal 502 = %v, ingin kutipan penilaian otomatis", byAnswer[502].SuggestedFeedback)
	}
	// Feedback kosong dari AI → null.
	if byAnswer[503].SuggestedFeedback != nil {
		t.Fatalf("feedback soal 503 = %v, ingin null", *byAnswer[503].SuggestedFeedback)
	}
	if result.GeneralFeedbackSuggestion == nil ||
		*result.GeneralFeedbackSuggestion != "Pengerjaan baik secara keseluruhan." {
		t.Fatalf("general_feedback = %v, salah", result.GeneralFeedbackSuggestion)
	}
	for _, item := range result.Suggestions {
		if item.SuggestedScore < 0 || item.SuggestedScore > item.Weight {
			t.Fatalf("suggested_score %v di luar 0..%v", item.SuggestedScore, item.Weight)
		}
	}

	// Payload: teks jawaban dan kunci jawaban ada; nama siswa tidak pernah ada.
	if !strings.Contains(chat.user, "Fotosintesis adalah proses") {
		t.Error("payload tidak memuat teks jawaban siswa")
	}
	if !strings.Contains(chat.user, "Bandung") {
		t.Error("payload tidak memuat kunci jawaban soal short")
	}
	if strings.Contains(chat.user, "Rina") || strings.Contains(chat.user, "rina@example.test") {
		t.Error("payload memuat nama/email siswa — harus tidak ada")
	}
	if !strings.Contains(chat.system, "Tidak menuduh") || !strings.Contains(chat.system, "suggested_score") {
		t.Error("system prompt tidak memuat aturan wajib")
	}
}

// TestSuggestGradesGuards memastikan guard status dan penurunan error dari
// penyedia data Tinjau.
func TestSuggestGradesGuards(t *testing.T) {
	inProgress := suggestionDetail()
	inProgress.Status = "in_progress"
	chat := &chatSequence{responses: []chatResponse{{text: suggestionAIJSON}}}
	svc := newSuggestionService(&fakeDetailProvider{detail: inProgress}, &mockTeacherRepository{}, suggestionSettings(), chat.chat)
	if _, err := svc.SuggestGrades(2, 100); !errors.Is(err, service.ErrSubmissionNotSubmitted) {
		t.Fatalf("err = %v, ingin ErrSubmissionNotSubmitted", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}

	notFound := newSuggestionService(&fakeDetailProvider{err: service.ErrSubmissionNotFound}, &mockTeacherRepository{}, suggestionSettings(), nil)
	if _, err := notFound.SuggestGrades(2, 100); !errors.Is(err, service.ErrSubmissionNotFound) {
		t.Fatalf("err = %v, ingin ErrSubmissionNotFound", err)
	}

	forbidden := newSuggestionService(&fakeDetailProvider{err: service.ErrTeacherSubmissionForbidden}, &mockTeacherRepository{}, suggestionSettings(), nil)
	if _, err := forbidden.SuggestGrades(2, 100); !errors.Is(err, service.ErrTeacherSubmissionForbidden) {
		t.Fatalf("err = %v, ingin ErrTeacherSubmissionForbidden", err)
	}
}

// TestSuggestGradesNotConfigured memastikan AI yang belum lengkap diatur
// ditolak sebelum satu pun panggilan keluar.
func TestSuggestGradesNotConfigured(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: suggestionAIJSON}}}
	svc := newSuggestionService(
		&fakeDetailProvider{detail: suggestionDetail()},
		&mockTeacherRepository{},
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}},
		chat.chat,
	)
	if _, err := svc.SuggestGrades(2, 100); !errors.Is(err, service.ErrAINotConfigured) {
		t.Fatalf("err = %v, ingin ErrAINotConfigured", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}
}

// TestSuggestGradesAIFailures memastikan tiap kegagalan gateway menjadi error
// BE-25 yang tepat.
func TestSuggestGradesAIFailures(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{name: "auth ditolak", err: aigateway.ErrAuthFailed, wantErr: service.ErrAIAuthFailed},
		{name: "timeout", err: aigateway.ErrTimeout, wantErr: service.ErrAITimeout},
		{name: "server mati", err: aigateway.ErrConnectFailed, wantErr: service.ErrAIUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chat := &chatSequence{err: tc.err}
			svc := newSuggestionService(
				&fakeDetailProvider{detail: suggestionDetail()},
				&mockTeacherRepository{},
				suggestionSettings(),
				chat.chat,
			)
			if _, err := svc.SuggestGrades(2, 100); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, ingin %v", err, tc.wantErr)
			}
		})
	}
}

// TestSuggestGradesInvalidJSONRetry memastikan keluaran tidak bisa dibaca
// diulang sekali; tetap gagal → AI_RESPONSE_INVALID.
func TestSuggestGradesInvalidJSONRetry(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{
		{text: "bukan json"},
		{text: "juga bukan json"},
	}}
	svc := newSuggestionService(
		&fakeDetailProvider{detail: suggestionDetail()},
		&mockTeacherRepository{},
		suggestionSettings(),
		chat.chat,
	)
	if _, err := svc.SuggestGrades(2, 100); !errors.Is(err, service.ErrAIResponseInvalid) {
		t.Fatalf("err = %v, ingin ErrAIResponseInvalid", err)
	}
	if chat.calls != 2 {
		t.Fatalf("panggilan AI = %d, ingin 2 (diulang sekali)", chat.calls)
	}
}

// TestSuggestGradesRetryThenSuccess memastikan percobaan kedua yang sah tetap
// diterima.
func TestSuggestGradesRetryThenSuccess(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{
		{text: "```json{\"suggestions\": []}```"},
		{text: suggestionAIJSON},
	}}
	svc := newSuggestionService(
		&fakeDetailProvider{detail: suggestionDetail()},
		&mockTeacherRepository{},
		suggestionSettings(),
		chat.chat,
	)
	result, err := svc.SuggestGrades(2, 100)
	if err != nil {
		t.Fatalf("SuggestGrades gagal: %v", err)
	}
	if chat.calls != 2 {
		t.Fatalf("panggilan AI = %d, ingin 2", chat.calls)
	}
	if len(result.Suggestions) != 4 {
		t.Fatalf("jumlah saran = %d, ingin 4", len(result.Suggestions))
	}
}

// TestSuggestGradesAllSuggestionsInvalid memastikan saran AI tanpa satu pun
// skor sah menghasilkan AI_RESPONSE_INVALID, bukan daftar kosong.
func TestSuggestGradesAllSuggestionsInvalid(t *testing.T) {
	badJSON := `{"suggestions": [
		{"question_id": 101, "suggested_score": "delapan"},
		{"question_id": 104}
	], "general_feedback": "teks"}`
	chat := &chatSequence{responses: []chatResponse{{text: badJSON}, {text: badJSON}}}
	svc := newSuggestionService(
		&fakeDetailProvider{detail: suggestionDetail()},
		&mockTeacherRepository{},
		suggestionSettings(),
		chat.chat,
	)
	if _, err := svc.SuggestGrades(2, 100); !errors.Is(err, service.ErrAIResponseInvalid) {
		t.Fatalf("err = %v, ingin ErrAIResponseInvalid", err)
	}
}

// TestSuggestGradesNegativeScoreClamped memastikan skor negatif dijangkar ke 0.
func TestSuggestGradesNegativeScoreClamped(t *testing.T) {
	negJSON := `{"suggestions": [
		{"question_id": 101, "suggested_score": -3, "suggested_feedback": "kurang"},
		{"question_id": 103, "suggested_score": 2},
		{"question_id": 104, "suggested_score": 10}
	], "general_feedback": ""}`
	chat := &chatSequence{responses: []chatResponse{{text: negJSON}}}
	svc := newSuggestionService(
		&fakeDetailProvider{detail: suggestionDetail()},
		&mockTeacherRepository{},
		suggestionSettings(),
		chat.chat,
	)
	result, err := svc.SuggestGrades(2, 100)
	if err != nil {
		t.Fatalf("SuggestGrades gagal: %v", err)
	}
	byAnswer := make(map[int64]dto.AISuggestionAnswer)
	for _, item := range result.Suggestions {
		byAnswer[item.AnswerID] = item
	}
	if got := byAnswer[501].SuggestedScore; got != 0 {
		t.Fatalf("suggested_score soal 501 = %v, ingin 0", got)
	}
	if result.GeneralFeedbackSuggestion != nil {
		t.Fatalf("general_feedback = %v, ingin null saat kosong", *result.GeneralFeedbackSuggestion)
	}
}
