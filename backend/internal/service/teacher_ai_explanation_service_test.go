package service_test

import (
	"errors"
	"strings"
	"testing"

	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
	"backend/internal/service"

	"gorm.io/gorm"
)

// fakeExplanationRepository menyediakan konteks jawaban untuk test BE-26.
type fakeExplanationRepository struct {
	ctx *repository.AnswerExplanationContext
	err error
}

func (f *fakeExplanationRepository) FindAnswerExplanationContext(answerID int64) (*repository.AnswerExplanationContext, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.ctx, nil
}

// fakeExplanationReferences menyediakan referensi AI BE-24 untuk test.
type fakeExplanationReferences struct {
	rows []model.AIReferenceAnswer
	err  error
}

func (f *fakeExplanationReferences) ListReferencesByQuestions(questionIDs []int64) ([]model.AIReferenceAnswer, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

func explanationContext(content string) *repository.AnswerExplanationContext {
	language := "python"
	return &repository.AnswerExplanationContext{
		AnswerID:     501,
		SubmissionID: 100,
		AssignmentID: 21,
		QuestionID:   104,
		QuestionType: "code",
		Prompt:       "Buat fungsi tambah(a, b).",
		Language:     &language,
		Content:      &content,
	}
}

func explanationSettings() *fakeSettingsForSummary {
	return &fakeSettingsForSummary{cfg: aigateway.Config{
		BaseURL: "https://openrouter.ai/api/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b"},
	}}
}

func newExplanationService(
	repo repository.AIExplanationRepository,
	references service.ExplanationReferenceProvider,
	settings SystemSettingServiceAlias,
	chat service.ChatFunc,
) service.TeacherAIExplanationService {
	return service.NewTeacherAIExplanationService(&mockTeacherRepository{ownerResult: true}, repo, references, settings, chat)
}

const explanationAIJSON = `{"explanation": "Fungsi ini menjumlahkan dua angka lalu mengembalikan hasilnya.", "summary": "Fungsi penjumlahan sederhana.", "issues": [{"description": "Tipe parameter belum diperiksa.", "line": 1}, {"description": "   "}, {"description": "Pembagian nol tidak relevan di sini.", "line": 0}]}`

// TestExplainAnswerSuccess memastikan penjelasan lengkap: issues dibersihkan,
// nomor baris tidak sah dibuang, dan payload memuat soal, bahasa, kode, serta
// referensi pembanding.
func TestExplainAnswerSuccess(t *testing.T) {
	content := "def tambah(a, b):\n    return a + b"
	reference := "def tambah(a, b):\n    return a + b"
	chat := &chatSequence{responses: []chatResponse{{text: explanationAIJSON}}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext(content)},
		&fakeExplanationReferences{rows: []model.AIReferenceAnswer{{Status: "success", Content: &reference}}},
		explanationSettings(),
		chat.chat,
	)

	result, err := svc.ExplainAnswer(2, 501)
	if err != nil {
		t.Fatalf("ExplainAnswer gagal: %v", err)
	}

	if chat.calls != 1 {
		t.Fatalf("panggilan AI = %d, ingin 1", chat.calls)
	}
	if result.ModelUsed != "model-a" {
		t.Fatalf("model_used = %q, ingin \"model-a\"", result.ModelUsed)
	}
	if result.AnswerID != 501 || result.QuestionID != 104 {
		t.Fatalf("identitas jawaban salah: %+v", result)
	}
	if !strings.Contains(result.Explanation, "menjumlahkan") {
		t.Fatalf("explanation tidak sesuai: %q", result.Explanation)
	}
	if result.Summary != "Fungsi penjumlahan sederhana." {
		t.Fatalf("summary = %q", result.Summary)
	}
	if len(result.Issues) != 2 {
		t.Fatalf("jumlah issues = %d, ingin 2 (butir kosong dibuang)", len(result.Issues))
	}
	if result.Issues[0].Line == nil || *result.Issues[0].Line != 1 {
		t.Fatalf("line issue = %v, ingin 1", result.Issues[0].Line)
	}
	// Nomor baris 0 tidak masuk akal: butir tetap ada tanpa line.
	if result.Issues[1].Line != nil {
		t.Fatalf("line issue kedua = %v, ingin nil", *result.Issues[1].Line)
	}

	// Payload: soal, bahasa, kode, dan referensi ada.
	if !strings.Contains(chat.user, "Buat fungsi tambah") {
		t.Error("payload tidak memuat prompt soal")
	}
	if !strings.Contains(chat.user, `"python"`) {
		t.Error("payload tidak memuat bahasa")
	}
	if !strings.Contains(chat.user, "def tambah") {
		t.Error("payload tidak memuat kode jawaban")
	}
	if !strings.Contains(chat.user, "referensi_pembanding") {
		t.Error("payload tidak memuat referensi pembanding")
	}
	if !strings.Contains(chat.system, "tidak pernah dijalankan") || !strings.Contains(chat.system, "JSON") {
		t.Error("system prompt tidak memuat aturan wajib")
	}
}

// TestExplainAnswerGuards memastikan tipe, isi kosong, kepemilikan, dan data
// yang tidak ada ditolak sebelum AI dipanggil.
func TestExplainAnswerGuards(t *testing.T) {
	essay := explanationContext("Jawaban esai yang cukup panjang.")
	essay.QuestionType = "essay"
	chat := &chatSequence{responses: []chatResponse{{text: explanationAIJSON}}}
	svc := newExplanationService(&fakeExplanationRepository{ctx: essay}, nil, explanationSettings(), chat.chat)
	if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, service.ErrExplanationTypeNotSupported) {
		t.Fatalf("err = %v, ingin ErrExplanationTypeNotSupported", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}

	empty := explanationContext("   \n  ")
	svc = newExplanationService(&fakeExplanationRepository{ctx: empty}, nil, explanationSettings(), chat.chat)
	if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, service.ErrExplanationContentEmpty) {
		t.Fatalf("err = %v, ingin ErrExplanationContentEmpty", err)
	}

	tooShort := explanationContext("x=1")
	svc = newExplanationService(&fakeExplanationRepository{ctx: tooShort}, nil, explanationSettings(), chat.chat)
	if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, service.ErrExplanationContentEmpty) {
		t.Fatalf("err = %v, ingin ErrExplanationContentEmpty", err)
	}

	notFound := newExplanationService(&fakeExplanationRepository{err: gorm.ErrRecordNotFound}, nil, explanationSettings(), nil)
	if _, err := notFound.ExplainAnswer(2, 501); !errors.Is(err, service.ErrExplanationAnswerNotFound) {
		t.Fatalf("err = %v, ingin ErrExplanationAnswerNotFound", err)
	}

	forbidden := service.NewTeacherAIExplanationService(
		&mockTeacherRepository{ownerResult: false},
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		nil,
		explanationSettings(),
		nil,
	)
	if _, err := forbidden.ExplainAnswer(2, 501); !errors.Is(err, service.ErrExplanationForbidden) {
		t.Fatalf("err = %v, ingin ErrExplanationForbidden", err)
	}

	noProfile := service.NewTeacherAIExplanationService(
		&mockTeacherRepository{teacherErr: repository.ErrTeacherProfileNotFound},
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		nil,
		explanationSettings(),
		nil,
	)
	if _, err := noProfile.ExplainAnswer(2, 501); !errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("err = %v, ingin ErrTeacherProfileNotFound", err)
	}
}

// TestExplainAnswerNotConfigured memastikan AI yang belum lengkap diatur
// ditolak sebelum satu pun panggilan keluar.
func TestExplainAnswerNotConfigured(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: explanationAIJSON}}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		nil,
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}},
		chat.chat,
	)
	if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, service.ErrAINotConfigured) {
		t.Fatalf("err = %v, ingin ErrAINotConfigured", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}
}

// TestExplainAnswerAIFailures memastikan tiap kegagalan gateway menjadi error
// BE-25/BE-26 yang tepat.
func TestExplainAnswerAIFailures(t *testing.T) {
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
			svc := newExplanationService(
				&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
				nil,
				explanationSettings(),
				chat.chat,
			)
			if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, ingin %v", err, tc.wantErr)
			}
		})
	}
}

// TestExplainAnswerInvalidJSONRetry memastikan keluaran tidak bisa dibaca
// diulang sekali; tetap gagal → AI_RESPONSE_INVALID.
func TestExplainAnswerInvalidJSONRetry(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{
		{text: "bukan json"},
		{text: `{"explanation": "", "summary": "ringkas"}`},
	}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		nil,
		explanationSettings(),
		chat.chat,
	)
	if _, err := svc.ExplainAnswer(2, 501); !errors.Is(err, service.ErrAIResponseInvalid) {
		t.Fatalf("err = %v, ingin ErrAIResponseInvalid", err)
	}
	if chat.calls != 2 {
		t.Fatalf("panggilan AI = %d, ingin 2 (diulang sekali)", chat.calls)
	}
}

// TestExplainAnswerRetryThenSuccess memastikan percobaan kedua yang sah tetap
// diterima, termasuk keluaran yang dibungkus code fence.
func TestExplainAnswerRetryThenSuccess(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{
		{text: "```json{\"explanation\": \"\"}```"},
		{text: "```json" + explanationAIJSON + "```"},
	}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		nil,
		explanationSettings(),
		chat.chat,
	)
	result, err := svc.ExplainAnswer(2, 501)
	if err != nil {
		t.Fatalf("ExplainAnswer gagal: %v", err)
	}
	if chat.calls != 2 {
		t.Fatalf("panggilan AI = %d, ingin 2", chat.calls)
	}
	if result.Explanation == "" || result.Summary == "" {
		t.Fatalf("hasil percobaan kedua tidak dipakai: %+v", result)
	}
}

// TestExplainAnswerReferenceFailureIgnored memastikan pembanding opsional yang
// gagal dibaca tidak menggagalkan penjelasan.
func TestExplainAnswerReferenceFailureIgnored(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: explanationAIJSON}}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext("def f(): pass")},
		&fakeExplanationReferences{err: errors.New("db rusak")},
		explanationSettings(),
		chat.chat,
	)
	result, err := svc.ExplainAnswer(2, 501)
	if err != nil {
		t.Fatalf("ExplainAnswer gagal: %v", err)
	}
	if result == nil || result.Explanation == "" {
		t.Fatal("hasil penjelasan kosong")
	}
	if strings.Contains(chat.user, "referensi_pembanding") {
		t.Error("referensi gagal dibaca seharusnya tidak masuk payload")
	}
}

// TestExplainAnswerEmptyIssuesArray memastikan issues kosong tetap dikirim
// sebagai array, bukan null.
func TestExplainAnswerEmptyIssuesArray(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: `{"explanation": "Kode membaca data.", "summary": "Pembacaan data.", "issues": []}`}}}
	svc := newExplanationService(
		&fakeExplanationRepository{ctx: explanationContext("SELECT * FROM users")},
		nil,
		explanationSettings(),
		chat.chat,
	)
	result, err := svc.ExplainAnswer(2, 501)
	if err != nil {
		t.Fatalf("ExplainAnswer gagal: %v", err)
	}
	if result.Issues == nil {
		t.Fatal("issues = nil, ingin array kosong")
	}
	if len(result.Issues) != 0 {
		t.Fatalf("jumlah issues = %d, ingin 0", len(result.Issues))
	}
}

// Pastikan tipe palsu memenuhi antarmuka yang dipakai service.
var _ repository.AIExplanationRepository = (*fakeExplanationRepository)(nil)
var _ service.ExplanationReferenceProvider = (*fakeExplanationReferences)(nil)
