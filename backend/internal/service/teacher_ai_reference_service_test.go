package service_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
	"backend/internal/service"

	"gorm.io/gorm"
)

// mockReferenceRepository adalah mock repository.AIReferenceRepository untuk
// test referensi AI (BE-24).
type mockReferenceRepository struct {
	assignmentCtx    *repository.AssignmentReferenceContext
	assignmentCtxErr error

	questions    []repository.ReferenceQuestionRow
	questionsErr error

	referenceRows []model.AIReferenceAnswer
	referenceErr  error

	questionCtx    *repository.QuestionReferenceContext
	questionCtxErr error

	replacedQuestionIDs []int64
	replacedRows        []model.AIReferenceAnswer
	replaceErr          error
}

func (m *mockReferenceRepository) FindAssignmentReferenceContext(assignmentID int64) (*repository.AssignmentReferenceContext, error) {
	if m.assignmentCtxErr != nil {
		return nil, m.assignmentCtxErr
	}
	return m.assignmentCtx, nil
}

func (m *mockReferenceRepository) ListReferenceQuestions(assignmentID int64) ([]repository.ReferenceQuestionRow, error) {
	if m.questionsErr != nil {
		return nil, m.questionsErr
	}
	return m.questions, nil
}

func (m *mockReferenceRepository) ListReferencesByQuestions(questionIDs []int64) ([]model.AIReferenceAnswer, error) {
	if m.referenceErr != nil {
		return nil, m.referenceErr
	}
	return m.referenceRows, nil
}

func (m *mockReferenceRepository) FindQuestionReferenceContext(questionID int64) (*repository.QuestionReferenceContext, error) {
	if m.questionCtxErr != nil {
		return nil, m.questionCtxErr
	}
	return m.questionCtx, nil
}

func (m *mockReferenceRepository) ReplaceQuestionReferences(questionID int64, rows []model.AIReferenceAnswer) error {
	if m.replaceErr != nil {
		return m.replaceErr
	}
	m.replacedQuestionIDs = append(m.replacedQuestionIDs, questionID)
	m.replacedRows = append(m.replacedRows, rows...)
	return nil
}

// referenceTeacherRepo menyusun mockTeacherRepository untuk referensi AI.
func referenceTeacherRepo(owner bool, assignmentID int64, enabled bool) *mockTeacherRepository {
	return &mockTeacherRepository{
		teacher:     &model.Teacher{ID: 7, UserID: 2, Name: "Bu Sari"},
		ownerResult: owner,
		assignmentDetail: &repository.AssignmentDetail{
			Assignment: model.Assignment{ID: assignmentID, Title: "Tugas Uji", AIReferenceEnabled: enabled},
		},
	}
}

// referenceQuestions menyusun daftar soal essay/code/query satu tugas.
func referenceQuestions() []repository.ReferenceQuestionRow {
	return []repository.ReferenceQuestionRow{
		{ID: 101, Prompt: "Jelaskan proses fotosintesis.", Type: "essay"},
		{ID: 102, Prompt: "Buat fungsi penjumlahan.", Type: "code", Language: strRef("python")},
		{ID: 103, Prompt: "Tulis kueri daftar siswa.", Type: "query", Language: strRef("sql")},
	}
}

func strRef(value string) *string { return &value }

func referenceSettings() *fakeSettingsForSummary {
	return &fakeSettingsForSummary{cfg: aigateway.Config{
		BaseURL: "https://openrouter.ai/api/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b", "model-c", "model-d", "model-e"},
	}}
}

func newReferenceService(teacherRepo repository.TeacherRepository, repo repository.AIReferenceRepository, settings SystemSettingServiceAlias, chat service.ChatFunc) service.TeacherAIReferenceService {
	return service.NewTeacherAIReferenceService(teacherRepo, repo, settings, chat)
}

// TestGenerateForAssignmentSuccess memastikan lima model dipanggil per soal,
// provider diturunkan dari base URL, dan hasil disimpan per soal.
func TestGenerateForAssignmentSuccess(t *testing.T) {
	referenceRepo := &mockReferenceRepository{
		assignmentCtx: &repository.AssignmentReferenceContext{AssignmentID: 21, AIReferenceEnabled: true},
		questions:     referenceQuestions(),
	}
	recorder := &chatRecorder{response: "Jawaban referensi."}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		referenceSettings(),
		recorder.chat,
	)

	err := svc.GenerateForAssignment(21)
	if err != nil {
		t.Fatalf("GenerateForAssignment gagal: %v", err)
	}

	if recorder.calls != 15 { // 3 soal x 5 model
		t.Fatalf("panggilan AI = %d, ingin 15", recorder.calls)
	}
	if len(referenceRepo.replacedQuestionIDs) != 3 {
		t.Fatalf("soal yang disimpan = %d, ingin 3", len(referenceRepo.replacedQuestionIDs))
	}
	if len(referenceRepo.replacedRows) != 15 {
		t.Fatalf("baris tersimpan = %d, ingin 15", len(referenceRepo.replacedRows))
	}

	for _, row := range referenceRepo.replacedRows {
		if row.Provider != "openrouter" {
			t.Fatalf("provider = %q, ingin \"openrouter\"", row.Provider)
		}
		if row.Status != "success" {
			t.Fatalf("status = %q, ingin \"success\"", row.Status)
		}
		if row.Content == nil || *row.Content != "Jawaban referensi." {
			t.Fatalf("content = %v, ingin jawaban recorder", row.Content)
		}
		if row.ErrorMessage != nil {
			t.Fatalf("error_message = %v, ingin nil", row.ErrorMessage)
		}
	}
}

// TestGenerateForAssignmentDisabled memastikan tidak ada panggilan AI dan tidak
// ada baris disimpan saat referensi tidak diaktifkan.
func TestGenerateForAssignmentDisabled(t *testing.T) {
	referenceRepo := &mockReferenceRepository{
		assignmentCtx: &repository.AssignmentReferenceContext{AssignmentID: 21, AIReferenceEnabled: false},
	}
	recorder := &chatRecorder{response: "Jawaban referensi."}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, false),
		referenceRepo,
		referenceSettings(),
		recorder.chat,
	)

	if err := svc.GenerateForAssignment(21); err != nil {
		t.Fatalf("GenerateForAssignment harus tetap sukses: %v", err)
	}
	if recorder.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", recorder.calls)
	}
	if len(referenceRepo.replacedQuestionIDs) != 0 {
		t.Fatalf("soal disimpan = %d, ingin 0", len(referenceRepo.replacedQuestionIDs))
	}
}

// TestGenerateForAssignmentNotConfigured memastikan AI yang belum lengkap
// diatur menghasilkan nol panggilan; terbit tetap sukses.
func TestGenerateForAssignmentNotConfigured(t *testing.T) {
	referenceRepo := &mockReferenceRepository{
		assignmentCtx: &repository.AssignmentReferenceContext{AssignmentID: 21, AIReferenceEnabled: true},
		questions:     referenceQuestions(),
	}
	recorder := &chatRecorder{response: "Jawaban referensi."}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}}, // tanpa key dan model
		recorder.chat,
	)

	if err := svc.GenerateForAssignment(21); err != nil {
		t.Fatalf("GenerateForAssignment harus tetap sukses: %v", err)
	}
	if recorder.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", recorder.calls)
	}
}

// TestGenerateForAssignmentChatFailure memastikan model yang gagal menjadi
// baris failed dengan pesan yang jelas, sementara fungsi tetap tidak error.
func TestGenerateForAssignmentChatFailure(t *testing.T) {
	referenceRepo := &mockReferenceRepository{
		assignmentCtx: &repository.AssignmentReferenceContext{AssignmentID: 21, AIReferenceEnabled: true},
		questions:     referenceQuestions()[:1], // satu soal saja
	}
	recorder := &chatRecorder{err: aigateway.ErrAuthFailed}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		referenceSettings(),
		recorder.chat,
	)

	if err := svc.GenerateForAssignment(21); err != nil {
		t.Fatalf("GenerateForAssignment harus tetap sukses: %v", err)
	}
	if len(referenceRepo.replacedRows) != 5 {
		t.Fatalf("baris tersimpan = %d, ingin 5", len(referenceRepo.replacedRows))
	}
	for _, row := range referenceRepo.replacedRows {
		if row.Status != "failed" {
			t.Fatalf("status = %q, ingin \"failed\"", row.Status)
		}
		if row.ErrorMessage == nil || *row.ErrorMessage != "API key ditolak penyedia" {
			t.Fatalf("error_message = %v, ingin \"API key ditolak penyedia\"", row.ErrorMessage)
		}
	}
}

// TestListAssignmentReferencesGrouping memastikan baris dikelompokkan per soal
// dan generated_at memakai created_at terbaru.
func TestListAssignmentReferencesGrouping(t *testing.T) {
	older := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)
	referenceRepo := &mockReferenceRepository{
		questions: referenceQuestions()[:1],
		referenceRows: []model.AIReferenceAnswer{
			{QuestionID: 101, Provider: "openrouter", Model: "model-a", Status: "success", CreatedAt: newer},
			{QuestionID: 101, Provider: "openrouter", Model: "model-b", Status: "failed", ErrorMessage: strRef("waktu habis"), CreatedAt: older},
		},
	}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		referenceSettings(),
		(&chatRecorder{response: "isi"}).chat,
	)

	result, err := svc.ListAssignmentReferences(2, 21, nil)
	if err != nil {
		t.Fatalf("ListAssignmentReferences gagal: %v", err)
	}
	if result.Info != nil {
		t.Fatalf("info = %v, ingin nil saat aktif", *result.Info)
	}
	if len(result.Items) != 1 {
		t.Fatalf("jumlah item = %d, ingin 1", len(result.Items))
	}
	item := result.Items[0]
	if item.QuestionID != 101 || item.Prompt != "Jelaskan proses fotosintesis." || item.Type != "essay" {
		t.Fatalf("item soal salah: %+v", item)
	}
	if len(item.References) != 2 {
		t.Fatalf("jumlah referensi = %d, ingin 2", len(item.References))
	}
	if item.GeneratedAt == nil || !item.GeneratedAt.Equal(newer) {
		t.Fatalf("generated_at = %v, ingin %v", item.GeneratedAt, newer)
	}
	if item.References[1].ErrorMessage == nil || *item.References[1].ErrorMessage != "waktu habis" {
		t.Fatalf("error_message = %v, ingin \"waktu habis\"", item.References[1].ErrorMessage)
	}
}

// TestListAssignmentReferencesDisabledInfo memastikan referensi kosong plus
// info saat referensi tidak diaktifkan (task BE-24 no. 6).
func TestListAssignmentReferencesDisabledInfo(t *testing.T) {
	referenceRepo := &mockReferenceRepository{questions: referenceQuestions()}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, false),
		referenceRepo,
		referenceSettings(),
		(&chatRecorder{response: "isi"}).chat,
	)

	result, err := svc.ListAssignmentReferences(2, 21, nil)
	if err != nil {
		t.Fatalf("ListAssignmentReferences gagal: %v", err)
	}
	if result.Info == nil || *result.Info != "Referensi AI tidak diaktifkan untuk tugas ini." {
		t.Fatalf("info = %v, ingin pesan tidak diaktifkan", result.Info)
	}
	for _, item := range result.Items {
		if len(item.References) != 0 {
			t.Fatalf("referensi soal %d = %d, ingin 0", item.QuestionID, len(item.References))
		}
	}
}

// TestListAssignmentReferencesEnabledButUnconfigured memastikan flag aktif
// tetapi AI belum dikonfigurasi juga membalas referensi kosong + info
// (task BE-24 no. 6: "false atau AI belum dikonfigurasi").
func TestListAssignmentReferencesEnabledButUnconfigured(t *testing.T) {
	referenceRepo := &mockReferenceRepository{questions: referenceQuestions()}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}}, // tanpa key dan model
		(&chatRecorder{response: "isi"}).chat,
	)

	result, err := svc.ListAssignmentReferences(2, 21, nil)
	if err != nil {
		t.Fatalf("ListAssignmentReferences gagal: %v", err)
	}
	if result.Info == nil || *result.Info != "Referensi AI tidak diaktifkan untuk tugas ini." {
		t.Fatalf("info = %v, ingin pesan AI belum siap (task no. 6)", result.Info)
	}
	for _, item := range result.Items {
		if len(item.References) != 0 {
			t.Fatalf("referensi soal %d = %d, ingin 0", item.QuestionID, len(item.References))
		}
	}
}

// TestListAssignmentReferencesQuestionFilter memastikan filter question_id
// bekerja dan soal asing ditolak.
func TestListAssignmentReferencesQuestionFilter(t *testing.T) {
	referenceRepo := &mockReferenceRepository{questions: referenceQuestions()}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		referenceSettings(),
		(&chatRecorder{response: "isi"}).chat,
	)

	filtered := int64(102)
	result, err := svc.ListAssignmentReferences(2, 21, &filtered)
	if err != nil {
		t.Fatalf("ListAssignmentReferences gagal: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].QuestionID != 102 {
		t.Fatalf("item = %+v, ingin hanya soal 102", result.Items)
	}

	foreign := int64(999)
	if _, err := svc.ListAssignmentReferences(2, 21, &foreign); !errors.Is(err, service.ErrReferenceQuestionNotFound) {
		t.Fatalf("err = %v, ingin ErrReferenceQuestionNotFound", err)
	}
}

// TestListAssignmentReferencesAccess memastikan tugas tidak ada, bukan milik
// pemanggil, dan profil guru tidak ada terpetakan ke error yang benar.
func TestListAssignmentReferencesAccess(t *testing.T) {
	notFound := newReferenceService(
		&mockTeacherRepository{assignmentErr: repository.ErrAssignmentNotFound},
		&mockReferenceRepository{},
		referenceSettings(),
		nil,
	)
	if _, err := notFound.ListAssignmentReferences(2, 21, nil); !errors.Is(err, service.ErrAssignmentNotFound) {
		t.Fatalf("err = %v, ingin ErrAssignmentNotFound", err)
	}

	forbidden := newReferenceService(
		referenceTeacherRepo(false, 21, true),
		&mockReferenceRepository{},
		referenceSettings(),
		nil,
	)
	if _, err := forbidden.ListAssignmentReferences(2, 21, nil); !errors.Is(err, service.ErrAssignmentForbidden) {
		t.Fatalf("err = %v, ingin ErrAssignmentForbidden", err)
	}

	noProfile := newReferenceService(
		&mockTeacherRepository{teacherErr: repository.ErrTeacherProfileNotFound},
		&mockReferenceRepository{},
		referenceSettings(),
		nil,
	)
	if _, err := noProfile.ListAssignmentReferences(2, 21, nil); !errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("err = %v, ingin ErrTeacherProfileNotFound", err)
	}
}

// TestRegenerateQuestionReferencesSuccess memastikan regenerasi menimpa
// referensi satu soal dan mengembalikan isi barunya.
func TestRegenerateQuestionReferencesSuccess(t *testing.T) {
	referenceRepo := &mockReferenceRepository{
		questionCtx: &repository.QuestionReferenceContext{
			QuestionID: 102, AssignmentID: 21, QuestionType: "code",
			Prompt: "Buat fungsi penjumlahan.", Language: strRef("python"), AIReferenceEnabled: true,
		},
	}
	recorder := &chatRecorder{response: "def add(a, b): return a + b"}
	svc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		referenceRepo,
		referenceSettings(),
		recorder.chat,
	)

	result, err := svc.RegenerateQuestionReferences(2, 102)
	if err != nil {
		t.Fatalf("RegenerateQuestionReferences gagal: %v", err)
	}
	if recorder.calls != 5 {
		t.Fatalf("panggilan AI = %d, ingin 5", recorder.calls)
	}
	if len(referenceRepo.replacedQuestionIDs) != 1 || referenceRepo.replacedQuestionIDs[0] != 102 {
		t.Fatalf("soal disimpan = %v, ingin [102]", referenceRepo.replacedQuestionIDs)
	}
	if result.QuestionID != 102 || len(result.References) != 5 {
		t.Fatalf("hasil = %+v, ingin 5 referensi soal 102", result)
	}
	for _, row := range referenceRepo.replacedRows {
		if row.Status != "success" {
			t.Fatalf("status = %q, ingin \"success\"", row.Status)
		}
	}
}

// TestRegenerateQuestionReferencesErrors memastikan penolakan regenerasi:
// soal short, referensi tidak diaktifkan, AI belum dikonfigurasi, soal tidak
// ada, dan tugas bukan milik pemanggil.
func TestRegenerateQuestionReferencesErrors(t *testing.T) {
	shortCtx := &repository.QuestionReferenceContext{
		QuestionID: 104, AssignmentID: 21, QuestionType: "short", Prompt: "Ibukota Indonesia?", AIReferenceEnabled: true,
	}
	recorder := &chatRecorder{response: "isi"}

	shortRepo := &mockReferenceRepository{questionCtx: shortCtx}
	shortSvc := newReferenceService(referenceTeacherRepo(true, 21, true), shortRepo, referenceSettings(), recorder.chat)
	if _, err := shortSvc.RegenerateQuestionReferences(2, 104); !errors.Is(err, service.ErrReferenceQuestionNotSupported) {
		t.Fatalf("err = %v, ingin ErrReferenceQuestionNotSupported", err)
	}

	disabledRepo := &mockReferenceRepository{questionCtx: &repository.QuestionReferenceContext{
		QuestionID: 102, AssignmentID: 21, QuestionType: "code", AIReferenceEnabled: false,
	}}
	disabledSvc := newReferenceService(referenceTeacherRepo(true, 21, false), disabledRepo, referenceSettings(), recorder.chat)
	if _, err := disabledSvc.RegenerateQuestionReferences(2, 102); !errors.Is(err, service.ErrAIReferenceNotConfigured) {
		t.Fatalf("err = %v, ingin ErrAIReferenceNotConfigured", err)
	}

	unconfiguredSvc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		&mockReferenceRepository{questionCtx: &repository.QuestionReferenceContext{
			QuestionID: 102, AssignmentID: 21, QuestionType: "code", AIReferenceEnabled: true,
		}},
		&fakeSettingsForSummary{cfg: aigateway.Config{BaseURL: "https://openrouter.ai/api/v1"}},
		recorder.chat,
	)
	if _, err := unconfiguredSvc.RegenerateQuestionReferences(2, 102); !errors.Is(err, service.ErrAIReferenceNotConfigured) {
		t.Fatalf("err = %v, ingin ErrAIReferenceNotConfigured", err)
	}

	missingSvc := newReferenceService(
		referenceTeacherRepo(true, 21, true),
		&mockReferenceRepository{questionCtxErr: gorm.ErrRecordNotFound},
		referenceSettings(),
		recorder.chat,
	)
	if _, err := missingSvc.RegenerateQuestionReferences(2, 999); !errors.Is(err, service.ErrReferenceQuestionNotFound) {
		t.Fatalf("err = %v, ingin ErrReferenceQuestionNotFound", err)
	}

	forbiddenSvc := newReferenceService(
		referenceTeacherRepo(false, 21, true),
		&mockReferenceRepository{questionCtx: &repository.QuestionReferenceContext{
			QuestionID: 102, AssignmentID: 21, QuestionType: "code", AIReferenceEnabled: true,
		}},
		referenceSettings(),
		recorder.chat,
	)
	if _, err := forbiddenSvc.RegenerateQuestionReferences(2, 102); !errors.Is(err, service.ErrAssignmentForbidden) {
		t.Fatalf("err = %v, ingin ErrAssignmentForbidden", err)
	}

	if recorder.calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0 pada semua jalur penolakan", recorder.calls)
	}
}

// TestPublishCallsReferenceGenerator memastikan terbit yang sukses memanggil
// generator referensi, dan kegagalan generator tidak menggagalkan terbit.
func TestPublishCallsReferenceGenerator(t *testing.T) {
	publishable := func(assignmentID int64, status string) *mockTeacherRepository {
		return &mockTeacherRepository{
			teacher:       &model.Teacher{ID: 7, UserID: 2, Name: "Bu Sari"},
			ownerResult:   true,
			questionCount: 1,
			assignmentDetail: &repository.AssignmentDetail{
				Assignment: model.Assignment{ID: assignmentID, Title: "Tugas", Status: status, DueAt: time.Now().Add(24 * time.Hour)},
				Questions:  []model.Question{{ID: 101, AssignmentID: assignmentID, Prompt: "Soal", Type: "essay", Weight: 10, OrderNo: 1}},
			},
		}
	}

	t.Run("terbit memanggil generator", func(t *testing.T) {
		repo := publishable(21, "draft")
		svc := service.NewTeacherService(repo)
		hook := &stubReferenceGenerator{err: errors.New("AI mati")}
		svc.SetAIReferenceGenerator(hook)

		if _, err := svc.PublishAssignment(2, 21); err != nil {
			t.Fatalf("PublishAssignment gagal: %v", err)
		}
		if hook.calledWith != 21 {
			t.Fatalf("generator dipanggil dengan %d, ingin 21", hook.calledWith)
		}
	})

	t.Run("kegagalan generator tidak menggagalkan terbit", func(t *testing.T) {
		repo := publishable(21, "draft")
		svc := service.NewTeacherService(repo)
		svc.SetAIReferenceGenerator(&stubReferenceGenerator{err: errors.New("AI mati")})

		result, err := svc.PublishAssignment(2, 21)
		if err != nil {
			t.Fatalf("PublishAssignment harus sukses: %v", err)
		}
		if result == nil {
			t.Fatal("detail hasil tidak boleh nil")
		}
	})
}

// stubReferenceGenerator merekam pemanggilan hook referensi AI.
type stubReferenceGenerator struct {
	err        error
	calledWith int64
}

func (s *stubReferenceGenerator) GenerateForAssignment(assignmentID int64) error {
	s.calledWith = assignmentID
	return s.err
}
