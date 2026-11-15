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

// fakeMisconceptionRepository menyediakan data BE-27 untuk test.
type fakeMisconceptionRepository struct {
	question    *repository.MisconceptionQuestionContext
	questionErr error

	answers    []repository.MisconceptionAnswerRow
	answersErr error

	events    []model.ActivityEvent
	eventsErr error

	similarities    []model.SimilarityResult
	similaritiesErr error
}

func (f *fakeMisconceptionRepository) FindMisconceptionQuestionContext(assignmentID, questionID int64) (*repository.MisconceptionQuestionContext, error) {
	if f.questionErr != nil {
		return nil, f.questionErr
	}
	return f.question, nil
}

func (f *fakeMisconceptionRepository) ListMisconceptionAnswers(assignmentID, questionID int64) ([]repository.MisconceptionAnswerRow, error) {
	if f.answersErr != nil {
		return nil, f.answersErr
	}
	return f.answers, nil
}

func (f *fakeMisconceptionRepository) ListMisconceptionAnswerEvents(answerIDs []int64) ([]model.ActivityEvent, error) {
	if f.eventsErr != nil {
		return nil, f.eventsErr
	}
	return f.events, nil
}

func (f *fakeMisconceptionRepository) ListMisconceptionSimilarities(answerIDs []int64) ([]model.SimilarityResult, error) {
	if f.similaritiesErr != nil {
		return nil, f.similaritiesErr
	}
	return f.similarities, nil
}

func misconceptionQuestion() *repository.MisconceptionQuestionContext {
	language := "python"
	return &repository.MisconceptionQuestionContext{
		QuestionID:   104,
		AssignmentID: 21,
		QuestionType: "essay",
		Prompt:       "Jelaskan perbedaan array dan linked list.",
		Language:     &language,
	}
}

func misconceptionAnswers(count int) []repository.MisconceptionAnswerRow {
	rows := make([]repository.MisconceptionAnswerRow, 0, count)
	for i := 0; i < count; i++ {
		rows = append(rows, repository.MisconceptionAnswerRow{
			AnswerID:     int64(501 + i),
			SubmissionID: int64(100 + i),
			Content:      "Array menyimpan elemen berurutan dan linked list memakai pointer.",
		})
	}
	return rows
}

func misconceptionSettings() *fakeSettingsForSummary {
	return &fakeSettingsForSummary{cfg: aigateway.Config{
		BaseURL: "https://openrouter.ai/api/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b"},
	}}
}

func misconceptionTeacherRepo(owner bool) *mockTeacherRepository {
	return &mockTeacherRepository{
		ownerResult: owner,
		assignmentDetail: &repository.AssignmentDetail{
			Assignment: model.Assignment{ID: 21, PasteHigh: 70, PasteMedium: 30},
		},
	}
}

func newMisconceptionService(
	repo repository.MisconceptionRepository,
	settings SystemSettingServiceAlias,
	chat service.ChatFunc,
) service.TeacherMisconceptionService {
	return service.NewTeacherMisconceptionService(misconceptionTeacherRepo(true), repo, settings, chat)
}

const misconceptionAIJSON = `{"summary": "Sebagian besar jawaban mencampurkan sifat array dan linked list.", "patterns": [{"pattern": "Menganggap array dan linked list saling menggantikan.", "rough_share": 60}, {"pattern": "Tidak menyebut biaya akses acak.", "rough_share": 0.4}, {"pattern": "   "}, {"pattern": "Pola tidak jelas.", "rough_share": 150}], "suggestion": "Bahas kembali akses acak dan penyisipan."}`

// TestSummarizeMisconceptionsSuccess memastikan ringkasan, pola, metrik, dan
// sinyal kemiripan terbentuk tanpa identitas siswa di payload.
func TestSummarizeMisconceptionsSuccess(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	repo := &fakeMisconceptionRepository{
		question: misconceptionQuestion(),
		answers:  misconceptionAnswers(6),
		events: []model.ActivityEvent{
			{AnswerID: int64Ptr(501), Seq: 1, Type: "paste", ClientOffsetMs: 1000, Payload: []byte(`{"length":10}`)},
			{AnswerID: int64Ptr(502), Seq: 1, Type: "type", ClientOffsetMs: 1000, Payload: []byte(`{"length":5}`)},
		},
		similarities: []model.SimilarityResult{
			{AnswerIDA: 501, AnswerIDB: 502, Score: 0.95, Level: "tinggi"},
			{AnswerIDA: 503, AnswerIDB: 504, Score: 0.82, Level: "sedang"},
		},
	}
	svc := newMisconceptionService(repo, misconceptionSettings(), chat.chat)

	result, err := svc.SummarizeMisconceptions(2, 21, 104)
	if err != nil {
		t.Fatalf("SummarizeMisconceptions gagal: %v", err)
	}

	if chat.calls != 1 {
		t.Fatalf("panggilan AI = %d, ingin 1", chat.calls)
	}
	if result.ModelUsed != "model-a" {
		t.Fatalf("model_used = %q, ingin \"model-a\"", result.ModelUsed)
	}
	if result.QuestionID != 104 || result.AnswersCount != 6 {
		t.Fatalf("identitas/jumlah jawaban salah: %+v", result)
	}
	if !result.Anonymized {
		t.Fatal("anonymized harus true")
	}
	if result.Summary == "" || result.Suggestion == "" {
		t.Fatalf("summary/suggestion kosong: %+v", result)
	}
	if len(result.Patterns) != 3 {
		t.Fatalf("jumlah pola = %d, ingin 3 (butir kosong dibuang)", len(result.Patterns))
	}
	if result.Patterns[0].RoughShare == nil || *result.Patterns[0].RoughShare != 0.6 {
		t.Fatalf("rough_share 60 = %v, ingin 0.6", result.Patterns[0].RoughShare)
	}
	if result.Patterns[2].RoughShare != nil {
		t.Fatalf("rough_share 150 = %v, ingin dibuang", *result.Patterns[2].RoughShare)
	}

	// Payload anonim: label Jawaban 1..N, metrik ringkas, sinyal kemiripan.
	if !strings.Contains(chat.user, `"label":"Jawaban 1"`) {
		t.Error("payload tidak memuat label anonim")
	}
	if !strings.Contains(chat.user, `"rasio_tempel"`) || !strings.Contains(chat.user, `"cpm"`) {
		t.Error("payload tidak memuat metrik ringkas")
	}
	if !strings.Contains(chat.user, `"kemiripan_antar_jawaban"`) {
		t.Error("payload tidak memuat sinyal kemiripan")
	}
	if !strings.Contains(chat.user, "perbedaan array dan linked list") {
		t.Error("payload tidak memuat prompt soal")
	}
	if strings.Contains(chat.user, "@") || strings.Contains(strings.ToLower(chat.user), "nama") {
		t.Error("payload memuat identitas siswa")
	}
	if !strings.Contains(chat.system, "tidak menuduh") || !strings.Contains(chat.system, "JSON") {
		t.Error("system prompt tidak memuat aturan wajib")
	}
}

// TestSummarizeMisconceptionsTooFewAnswers memastikan kurang dari 5 jawaban
// ditolak sebelum AI dipanggil.
func TestSummarizeMisconceptionsTooFewAnswers(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(4)},
		misconceptionSettings(),
		chat.chat,
	)
	if _, err := svc.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrMisconceptionTooFewAnswers) {
		t.Fatalf("err = %v, ingin ErrMisconceptionTooFewAnswers", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}
}

// TestSummarizeMisconceptionsGuards memastikan tipe, soal, tugas, dan
// kepemilikan divalidasi sebelum AI dipanggil.
func TestSummarizeMisconceptionsGuards(t *testing.T) {
	short := misconceptionQuestion()
	short.QuestionType = "short"
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: short, answers: misconceptionAnswers(6)},
		misconceptionSettings(),
		chat.chat,
	)
	if _, err := svc.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrMisconceptionTypeNotSupported) {
		t.Fatalf("err = %v, ingin ErrMisconceptionTypeNotSupported", err)
	}

	notFound := newMisconceptionService(
		&fakeMisconceptionRepository{questionErr: gorm.ErrRecordNotFound},
		misconceptionSettings(),
		nil,
	)
	if _, err := notFound.SummarizeMisconceptions(2, 21, 999); !errors.Is(err, service.ErrMisconceptionQuestionNotFound) {
		t.Fatalf("err = %v, ingin ErrMisconceptionQuestionNotFound", err)
	}

	noAssignment := service.NewTeacherMisconceptionService(
		&mockTeacherRepository{assignmentErr: repository.ErrAssignmentNotFound},
		&fakeMisconceptionRepository{question: misconceptionQuestion()},
		misconceptionSettings(),
		nil,
	)
	if _, err := noAssignment.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrAssignmentNotFound) {
		t.Fatalf("err = %v, ingin ErrAssignmentNotFound", err)
	}

	forbidden := service.NewTeacherMisconceptionService(
		misconceptionTeacherRepo(false),
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(6)},
		misconceptionSettings(),
		nil,
	)
	if _, err := forbidden.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrAssignmentForbidden) {
		t.Fatalf("err = %v, ingin ErrAssignmentForbidden", err)
	}

	noProfile := service.NewTeacherMisconceptionService(
		&mockTeacherRepository{teacherErr: repository.ErrTeacherProfileNotFound},
		&fakeMisconceptionRepository{question: misconceptionQuestion()},
		misconceptionSettings(),
		nil,
	)
	if _, err := noProfile.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("err = %v, ingin ErrTeacherProfileNotFound", err)
	}
}

// TestSummarizeMisconceptionsNotConfigured memastikan AI yang belum lengkap
// diatur ditolak sebelum satu pun panggilan keluar.
func TestSummarizeMisconceptionsNotConfigured(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(6)},
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}},
		chat.chat,
	)
	if _, err := svc.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrAINotConfigured) {
		t.Fatalf("err = %v, ingin ErrAINotConfigured", err)
	}
	if chat.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", chat.calls)
	}
}

// TestSummarizeMisconceptionsAIFailures memastikan tiap kegagalan gateway
// menjadi error BE-25/BE-27 yang tepat.
func TestSummarizeMisconceptionsAIFailures(t *testing.T) {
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
			svc := newMisconceptionService(
				&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(6)},
				misconceptionSettings(),
				chat.chat,
			)
			if _, err := svc.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, ingin %v", err, tc.wantErr)
			}
		})
	}
}

// TestSummarizeMisconceptionsInvalidJSONRetry memastikan keluaran tidak bisa
// dibaca diulang sekali; tetap gagal → AI_RESPONSE_INVALID.
func TestSummarizeMisconceptionsInvalidJSONRetry(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{
		{text: "bukan json"},
		{text: `{"summary": "", "suggestion": "saran"}`},
	}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(6)},
		misconceptionSettings(),
		chat.chat,
	)
	if _, err := svc.SummarizeMisconceptions(2, 21, 104); !errors.Is(err, service.ErrAIResponseInvalid) {
		t.Fatalf("err = %v, ingin ErrAIResponseInvalid", err)
	}
	if chat.calls != 2 {
		t.Fatalf("panggilan AI = %d, ingin 2 (diulang sekali)", chat.calls)
	}
}

// TestSummarizeMisconceptionsTruncatesLongAnswers memastikan jawaban yang
// melebihi batas dipotong dan ditandai.
func TestSummarizeMisconceptionsTruncatesLongAnswers(t *testing.T) {
	long := strings.Repeat("a", 5000) + "TAIL"
	answers := misconceptionAnswers(5)
	answers[0].Content = long
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: answers},
		misconceptionSettings(),
		chat.chat,
	)

	if _, err := svc.SummarizeMisconceptions(2, 21, 104); err != nil {
		t.Fatalf("SummarizeMisconceptions gagal: %v", err)
	}
	if !strings.Contains(chat.user, `"dipotong":true`) {
		t.Error("payload tidak menandai jawaban yang dipotong")
	}
	if strings.Contains(chat.user, "TAIL") {
		t.Error("payload masih memuat bagian jawaban yang seharusnya dipotong")
	}
}

// TestSummarizeMisconceptionsCapsAnswers memastikan jumlah jawaban yang dibaca
// dibatasi agar prompt tetap wajar.
func TestSummarizeMisconceptionsCapsAnswers(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(60)},
		misconceptionSettings(),
		chat.chat,
	)

	result, err := svc.SummarizeMisconceptions(2, 21, 104)
	if err != nil {
		t.Fatalf("SummarizeMisconceptions gagal: %v", err)
	}
	if result.AnswersCount != 40 {
		t.Fatalf("answers_count = %d, ingin 40", result.AnswersCount)
	}
	if got := strings.Count(chat.user, `"label":"Jawaban `); got != 40 {
		t.Fatalf("jumlah jawaban di payload = %d, ingin 40", got)
	}
}

// TestSummarizeMisconceptionsSimilarityFailureIgnored memastikan cache
// kemiripan opsional yang gagal dibaca tidak menggagalkan ringkasan.
func TestSummarizeMisconceptionsSimilarityFailureIgnored(t *testing.T) {
	chat := &chatSequence{responses: []chatResponse{{text: misconceptionAIJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{
			question:        misconceptionQuestion(),
			answers:         misconceptionAnswers(6),
			similaritiesErr: errors.New("db rusak"),
		},
		misconceptionSettings(),
		chat.chat,
	)

	result, err := svc.SummarizeMisconceptions(2, 21, 104)
	if err != nil {
		t.Fatalf("SummarizeMisconceptions gagal: %v", err)
	}
	if result == nil || result.Summary == "" {
		t.Fatal("hasil ringkasan kosong")
	}
	if strings.Contains(chat.user, `"kemiripan_antar_jawaban"`) {
		t.Error("sinyal kemiripan gagal dibaca seharusnya tidak masuk payload")
	}
}

// TestSummarizeMisconceptionsEmptyPatterns memastikan pola kosong tetap
// dikirim sebagai array, bukan null.
func TestSummarizeMisconceptionsEmptyPatterns(t *testing.T) {
	noPatternJSON := "{\"summary\": \"Tidak ada pola berulang.\", \"patterns\": [], \"suggestion\": \"Bahas ulang materi.\"}"
	chat := &chatSequence{responses: []chatResponse{{text: noPatternJSON}}}
	svc := newMisconceptionService(
		&fakeMisconceptionRepository{question: misconceptionQuestion(), answers: misconceptionAnswers(5)},
		misconceptionSettings(),
		chat.chat,
	)

	result, err := svc.SummarizeMisconceptions(2, 21, 104)
	if err != nil {
		t.Fatalf("SummarizeMisconceptions gagal: %v", err)
	}
	if result.Patterns == nil {
		t.Fatal("patterns = nil, ingin array kosong")
	}
	if len(result.Patterns) != 0 {
		t.Fatalf("jumlah pola = %d, ingin 0", len(result.Patterns))
	}
}

// Pastikan tipe palsu memenuhi antarmuka yang dipakai service.
var _ repository.MisconceptionRepository = (*fakeMisconceptionRepository)(nil)
