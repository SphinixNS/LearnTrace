package service_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
	"backend/internal/service"

	"gorm.io/gorm"
)

// mockSummaryRepository meniru tabel AnalysisSummary dan data pendukung
// ringkasan proses (BE-23).
type mockSummaryRepository struct {
	ctx        *repository.AnswerSummaryContext
	ctxErr     error
	events     []model.ActivityEvent
	eventsErr  error
	contentLen int
	contentErr error

	summary    *model.AnalysisSummary
	summaryErr error
	upsertErr  error
	upsertRows []*model.AnalysisSummary
}

func (m *mockSummaryRepository) FindAnswerSummaryContext(int64) (*repository.AnswerSummaryContext, error) {
	if m.ctxErr != nil {
		return nil, m.ctxErr
	}
	if m.ctx == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return m.ctx, nil
}

func (m *mockSummaryRepository) ListAnswerEvents(int64) ([]model.ActivityEvent, error) {
	return m.events, m.eventsErr
}

func (m *mockSummaryRepository) FindAnswerContentLength(int64) (int, error) {
	return m.contentLen, m.contentErr
}

func (m *mockSummaryRepository) FindAnalysisSummary(int64) (*model.AnalysisSummary, error) {
	if m.summaryErr != nil {
		return nil, m.summaryErr
	}
	if m.summary == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return m.summary, nil
}

func (m *mockSummaryRepository) UpsertAnalysisSummary(row *model.AnalysisSummary) error {
	if m.upsertErr != nil {
		return m.upsertErr
	}
	m.upsertRows = append(m.upsertRows, row)
	m.summary = row
	return nil
}

// fakeSettingsForSummary menyediakan koneksi AI yang bisa diatur per test.
type fakeSettingsForSummary struct {
	cfg    aigateway.Config
	cfgErr error
}

func (f *fakeSettingsForSummary) Get() (*dto.SystemSettingResponse, error) {
	return &dto.SystemSettingResponse{}, nil
}

func (f *fakeSettingsForSummary) Update(int64, *dto.UpdateSystemSettingRequest) (*dto.SystemSettingResponse, error) {
	return &dto.SystemSettingResponse{}, nil
}

func (f *fakeSettingsForSummary) TestConnection(override ...*dto.TestConnectionRequest) (*dto.SystemSettingTestResponse, string, error) {
	return nil, "", nil
}

func (f *fakeSettingsForSummary) AIConfig() (aigateway.Config, error) {
	return f.cfg, f.cfgErr
}

func (f *fakeSettingsForSummary) PasteDefaults() (int, int, error) {
	return 70, 30, nil
}

// chatRecorder mencatat pemanggilan AI supaya test bisa memastikan AI dipanggil
// atau tidak.
type chatRecorder struct {
	response string
	err      error
	calls    int
	system   string
	user     string
}

func (c *chatRecorder) chat(cfg aigateway.Config, modelName string, system, user string, timeout time.Duration) (string, error) {
	c.calls++
	c.system = system
	c.user = user
	if c.err != nil {
		return "", c.err
	}
	return c.response, nil
}

func summaryContext(status, questionType string) *repository.AnswerSummaryContext {
	return &repository.AnswerSummaryContext{
		AnswerID:         501,
		SubmissionID:     301,
		AssignmentID:     21,
		QuestionID:       11,
		QuestionType:     questionType,
		SubmissionStatus: status,
		PasteHigh:        70,
		PasteMedium:      30,
	}
}

func summaryAnswerID() int64 { return 501 }

func summaryEvent(seq int, eventType string, offsetMs int, length int) model.ActivityEvent {
	var payload []byte
	if length > 0 {
		payload, _ = json.Marshal(map[string]int{"length": length})
	}
	answerID := summaryAnswerID()
	return model.ActivityEvent{
		SubmissionID:   301,
		AnswerID:       &answerID,
		Seq:            seq,
		Type:           eventType,
		ClientOffsetMs: offsetMs,
		Payload:        payload,
	}
}

func newSummaryService(teacherRepo *mockTeacherRepository, repo *mockSummaryRepository, settings SystemSettingServiceAlias, chat service.ChatFunc) service.TeacherSummaryService {
	return service.NewTeacherSummaryService(teacherRepo, repo, settings, chat)
}

// SystemSettingServiceAlias memudahkan penulisan tanda tangan helper test.
type SystemSettingServiceAlias = service.SystemSettingService

func TestGenerateAnswerSummary_AIPathUsesCodeLevelAndRealEvidence(t *testing.T) {
	teacherRepo := &mockTeacherRepository{ownerResult: true}
	repo := &mockSummaryRepository{
		ctx:        summaryContext("submitted", "essay"),
		contentLen: 1000,
		events: []model.ActivityEvent{
			summaryEvent(1, "type", 0, 10),
			summaryEvent(2, "paste", 5000, 300),
		},
	}
	chat := &chatRecorder{response: `{"summary":"Narasi dari AI.","evidence":[{"label":"tempel","type":"paste","seq":999,"offset_ms":9}],"suggestion":"Saran.","level":"tinggi"}`}
	settings := &fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://ai.test", APIKey: "key", Models: []string{"m1"}}}
	svc := newSummaryService(teacherRepo, repo, settings, chat.chat)

	result, err := svc.GenerateAnswerSummary(9, 501)
	if err != nil {
		t.Fatalf("GenerateAnswerSummary gagal: %v", err)
	}

	if result.Source != "ai" {
		t.Errorf("source harus ai, didapat %s", result.Source)
	}
	if result.Summary != "Narasi dari AI." {
		t.Errorf("narasi AI tidak dipakai: %q", result.Summary)
	}
	// paste_ratio = 300/1000 = 0.3 → 30% tidak melewati ambang medium 30 → rendah.
	// AI menyebut "tinggi", tetapi level harus tetap hasil hitung kode.
	if result.Level != "rendah" {
		t.Errorf("level harus dari kode (rendah), didapat %s", result.Level)
	}
	// Evidence dari AI (seq 999) tidak dipakai; yang dipakai evidence dari
	// event sebenarnya.
	if len(result.Evidence) != 1 || result.Evidence[0].Seq != 2 || result.Evidence[0].OffsetMs != 5000 {
		t.Fatalf("evidence harus menunjuk event asli, didapat %+v", result.Evidence)
	}
	if result.Evidence[0].Label != "Tempel besar (300 karakter)" {
		t.Errorf("label evidence tidak sesuai: %q", result.Evidence[0].Label)
	}
	// Prompt hanya berisi metrik; teks jawaban siswa tidak dikirim.
	if !strings.Contains(chat.user, "paste_ratio") {
		t.Errorf("prompt harus berisi metrik: %q", chat.user)
	}
	// Prompt wajib berisi larangan kata tuduhan dan bentuk netral.
	for _, want := range []string{"bahasa Indonesia", "Tidak menuduh", "Jangan pernah memakai kata", "pola ini konsisten dengan"} {
		if !strings.Contains(chat.system, want) {
			t.Errorf("prompt wajib memuat %q: %q", want, chat.system)
		}
	}
	// Teks jawaban siswa tidak dikirim ke AI (prompt hanya metrik).
	if strings.Contains(chat.user, "content") || strings.Contains(chat.user, "jawaban siswa") {
		t.Errorf("prompt tidak boleh memuat isi jawaban: %q", chat.user)
	}
}

func TestGenerateAnswerSummary_EvidenceFromImportantEvents(t *testing.T) {
	teacherRepo := &mockTeacherRepository{ownerResult: true}
	repo := &mockSummaryRepository{
		ctx:        summaryContext("graded", "code"),
		contentLen: 500,
		events: []model.ActivityEvent{
			summaryEvent(1, "type", 0, 10),
			summaryEvent(2, "type", 1000, 50),
			summaryEvent(3, "tab_hidden", 20000, 0),
			summaryEvent(4, "paste", 30000, 400),
			summaryEvent(5, "type", 200000, 5),
		},
	}
	// AI tidak dikonfigurasi → langsung templat.
	settings := &fakeSettingsForSummary{}
	chat := &chatRecorder{}
	svc := newSummaryService(teacherRepo, repo, settings, chat.chat)

	result, err := svc.GenerateAnswerSummary(9, 501)
	if err != nil {
		t.Fatalf("GenerateAnswerSummary gagal: %v", err)
	}

	if chat.calls != 0 {
		t.Errorf("AI tidak dikonfigurasi, panggilan AI harus 0, didapat %d", chat.calls)
	}
	if result.Source != "template" {
		t.Errorf("source harus template, didapat %s", result.Source)
	}
	if result.Level != "tinggi" {
		t.Errorf("paste_ratio 0.8 dengan ambang 70 harus tinggi, didapat %s", result.Level)
	}
	if !strings.Contains(result.Summary, "tempel (80%)") {
		t.Errorf("templat harus menyebut persentase tempel: %q", result.Summary)
	}

	labels := make([]string, 0, len(result.Evidence))
	for _, item := range result.Evidence {
		labels = append(labels, item.Label)
	}
	joined := strings.Join(labels, " | ")

	for _, want := range []string{
		"Lonjakan kecepatan mengetik",  // seq 2, offset 1000
		"Keluar tab sebelum menempel",  // seq 3, offset 20000
		"Tempel besar (400 karakter)",  // seq 4, offset 30000
		"Jeda panjang sekitar 3 menit", // seq 4, offset 30000 (event sebelum jeda)
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("evidence harus memuat %q; didapat %+v", want, result.Evidence)
		}
	}

	// Setiap butir menunjuk event yang benar.
	for _, item := range result.Evidence {
		switch item.Label {
		case "Lonjakan kecepatan mengetik (sekitar 3000 CPM)":
			if item.Seq != 2 || item.OffsetMs != 1000 {
				t.Errorf("lonjakan harus menunjuk seq 2/offset 1000, didapat %+v", item)
			}
		case "Keluar tab sebelum menempel":
			if item.Seq != 3 || item.OffsetMs != 20000 {
				t.Errorf("keluar tab harus menunjuk seq 3/offset 20000, didapat %+v", item)
			}
		case "Tempel besar (400 karakter)", "Jeda panjang sekitar 3 menit":
			if item.Seq != 4 || item.OffsetMs != 30000 {
				t.Errorf("butir %q harus menunjuk seq 4/offset 30000, didapat %+v", item.Label, item)
			}
		}
	}
	// Jeda panjang menunjuk event sebelum jeda (seq 4), gap 170000 ms → 3 menit.
	found := false
	for _, item := range result.Evidence {
		if strings.Contains(item.Label, "Jeda panjang") && item.Seq == 4 && item.OffsetMs == 30000 && strings.Contains(item.Label, "3 menit") {
			found = true
		}
	}
	if !found {
		t.Errorf("evidence jeda panjang tidak sesuai: %+v", result.Evidence)
	}
}

func TestGenerateAnswerSummary_AIFallbacks(t *testing.T) {
	cases := []struct {
		name     string
		chat     *chatRecorder
		settings *fakeSettingsForSummary
	}{
		{name: "keluaran AI bukan JSON", chat: &chatRecorder{response: "maaf, ini narasi biasa"}, settings: &fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://ai.test", APIKey: "k", Models: []string{"m"}}}},
		{name: "summary kosong", chat: &chatRecorder{response: `{"summary":"   ","evidence":[]}`}, settings: &fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://ai.test", APIKey: "k", Models: []string{"m"}}}},
		{name: "AI timeout", chat: &chatRecorder{err: aigateway.ErrTimeout}, settings: &fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://ai.test", APIKey: "k", Models: []string{"m"}}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			teacherRepo := &mockTeacherRepository{ownerResult: true}
			repo := &mockSummaryRepository{
				ctx:        summaryContext("submitted", "essay"),
				contentLen: 1000,
				events:     []model.ActivityEvent{summaryEvent(1, "paste", 1000, 800)},
			}
			svc := newSummaryService(teacherRepo, repo, tc.settings, tc.chat.chat)

			result, err := svc.GenerateAnswerSummary(9, 501)
			if err != nil {
				t.Fatalf("fallback tidak boleh error: %v", err)
			}
			if result.Source != "template" {
				t.Errorf("source harus template, didapat %s", result.Source)
			}
			if strings.TrimSpace(result.Summary) == "" {
				t.Errorf("ringkasan templat tidak boleh kosong")
			}
			if result.Level != "tinggi" {
				t.Errorf("level harus dari kode, didapat %s", result.Level)
			}
			// Ringkasan dibuat dan tersimpan meski AI gagal.
			if len(repo.upsertRows) != 1 {
				t.Errorf("ringkasan harus tersimpan, upsert=%d", len(repo.upsertRows))
			}
		})
	}
}

func TestGenerateAnswerSummary_Guards(t *testing.T) {
	baseRepo := func() *mockSummaryRepository {
		return &mockSummaryRepository{
			ctx:        summaryContext("submitted", "essay"),
			contentLen: 100,
			events:     []model.ActivityEvent{summaryEvent(1, "type", 0, 10)},
		}
	}

	t.Run("jawaban tidak ada", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{ownerResult: true}
		repo := &mockSummaryRepository{} // ctx nil → ErrRecordNotFound
		svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{}, nil)
		if _, err := svc.GenerateAnswerSummary(9, 501); err != service.ErrSummaryAnswerNotFound {
			t.Errorf("harus ErrSummaryAnswerNotFound, didapat %v", err)
		}
	})

	t.Run("bukan pemilik tugas", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{ownerResult: false}
		svc := newSummaryService(teacherRepo, baseRepo(), &fakeSettingsForSummary{}, nil)
		if _, err := svc.GenerateAnswerSummary(9, 501); err != service.ErrSummaryForbidden {
			t.Errorf("harus ErrSummaryForbidden, didapat %v", err)
		}
	})

	t.Run("soal short", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{ownerResult: true}
		repo := baseRepo()
		repo.ctx = summaryContext("submitted", "short")
		svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{}, nil)
		if _, err := svc.GenerateAnswerSummary(9, 501); err != service.ErrSummaryQuestionNotSupported {
			t.Errorf("harus ErrSummaryQuestionNotSupported, didapat %v", err)
		}
	})

	t.Run("belum dikumpulkan", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{ownerResult: true}
		repo := baseRepo()
		repo.ctx = summaryContext("in_progress", "essay")
		svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{}, nil)
		if _, err := svc.GenerateAnswerSummary(9, 501); err != service.ErrSubmissionNotSubmitted {
			t.Errorf("harus ErrSubmissionNotSubmitted, didapat %v", err)
		}
	})
}

func TestGenerateAnswerSummary_RegenerateOverwrites(t *testing.T) {
	teacherRepo := &mockTeacherRepository{ownerResult: true}
	repo := &mockSummaryRepository{
		ctx:        summaryContext("submitted", "essay"),
		contentLen: 1000,
		events:     []model.ActivityEvent{summaryEvent(1, "paste", 1000, 500)},
	}
	chat := &chatRecorder{response: `{"summary":"Narasi pertama.","evidence":[]}`}
	svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://ai.test", APIKey: "k", Models: []string{"m"}}}, chat.chat)

	first, err := svc.GenerateAnswerSummary(9, 501)
	if err != nil {
		t.Fatalf("pembuatan pertama gagal: %v", err)
	}

	chat.response = `{"summary":"Narasi kedua.","evidence":[]}`
	second, err := svc.GenerateAnswerSummary(9, 501)
	if err != nil {
		t.Fatalf("pembuatan kedua gagal: %v", err)
	}

	if len(repo.upsertRows) != 2 {
		t.Fatalf("harus ada dua upsert, didapat %d", len(repo.upsertRows))
	}
	if repo.upsertRows[0].AnswerID != repo.upsertRows[1].AnswerID {
		t.Errorf("dua pembuatan harus menimpa jawaban yang sama")
	}
	if second.Summary != "Narasi kedua." || second.Summary == first.Summary {
		t.Errorf("ringkasan kedua harus menimpa yang pertama: %q lalu %q", first.Summary, second.Summary)
	}
}

func TestGetAnswerSummary_NotCreatedAndStored(t *testing.T) {
	teacherRepo := &mockTeacherRepository{ownerResult: true}

	t.Run("belum pernah dibuat", func(t *testing.T) {
		repo := &mockSummaryRepository{ctx: summaryContext("submitted", "essay")}
		svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{}, nil)
		result, err := svc.GetAnswerSummary(9, 501)
		if err != nil {
			t.Fatalf("belum dibuat bukan error: %v", err)
		}
		if result != nil {
			t.Errorf("hasil harus nil, didapat %+v", result)
		}
	})

	t.Run("sudah tersimpan", func(t *testing.T) {
		evidence, _ := json.Marshal([]dto.TeacherSummaryEvidence{{Label: "Tempel besar (400 karakter)", Type: "paste", Seq: 4, OffsetMs: 30000}})
		repo := &mockSummaryRepository{
			ctx: summaryContext("submitted", "essay"),
			summary: &model.AnalysisSummary{
				AnswerID:  501,
				Level:     "tinggi",
				Summary:   "Ringkasan tersimpan.",
				Evidence:  evidence,
				Source:    "ai",
				CreatedAt: time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC),
			},
		}
		svc := newSummaryService(teacherRepo, repo, &fakeSettingsForSummary{}, nil)
		result, err := svc.GetAnswerSummary(9, 501)
		if err != nil {
			t.Fatalf("GetAnswerSummary gagal: %v", err)
		}
		if result == nil {
			t.Fatal("hasil tidak boleh nil")
		}
		if result.Source != "ai" || result.Level != "tinggi" || result.Summary != "Ringkasan tersimpan." {
			t.Errorf("isi ringkasan tidak sesuai: %+v", result)
		}
		if len(result.Evidence) != 1 || result.Evidence[0].Seq != 4 || result.Evidence[0].OffsetMs != 30000 {
			t.Errorf("evidence tersimpan tidak terbaca: %+v", result.Evidence)
		}
	})
}
