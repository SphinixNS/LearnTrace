package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// BE-26 errors. Kegagalan AI memakai kode BE-25 yang sama (ErrAI*), karena
// guru melihat pesan yang seragam di halaman Tinjau.
var (
	// ErrExplanationAnswerNotFound dikembalikan saat jawaban tidak ada.
	ErrExplanationAnswerNotFound = errors.New("jawaban tidak ditemukan")

	// ErrExplanationForbidden dikembalikan saat jawaban bukan milik tugas guru
	// yang sedang login.
	ErrExplanationForbidden = errors.New("jawaban bukan bagian dari tugas anda")

	// ErrExplanationTypeNotSupported dikembalikan untuk jawaban selain code
	// dan query.
	ErrExplanationTypeNotSupported = errors.New("penjelasan kode hanya tersedia untuk jawaban tipe code dan query")

	// ErrExplanationContentEmpty dikembalikan saat teks jawaban kosong atau
	// terlalu pendek untuk dijelaskan.
	ErrExplanationContentEmpty = errors.New("jawaban kosong atau terlalu pendek untuk dijelaskan")
)

// explanationMinContentChars adalah panjang minimum teks jawaban (dalam
// karakter) yang masih berguna untuk dijelaskan. Jawaban lebih pendek dari
// ini dianggap kosong agar AI tidak mereka-reka isi kode.
const explanationMinContentChars = 5

// explanationSystemPrompt adalah prompt konstanta penjelas kode (BE-26).
// Isinya disimpan di kode — bukan di database — supaya bisa ditinjau saat
// review PR. Aturan wajib dari task: bahasa Indonesia lugas, tidak menuduh,
// daftar masalah dengan nomor baris hanya bila yakin, keluarkan JSON, dan
// kode tidak pernah dijalankan.
const explanationSystemPrompt = `Anda membantu guru memahami jawaban kode atau kueri siswa di aplikasi LearnTrace. Anda hanya membaca kode; kode tidak pernah dijalankan.

Aturan wajib:
1. Tulis dalam bahasa Indonesia yang lugas dan netral. Tidak menuduh siswa.
2. Jelaskan bertingkat: (a) apa yang dilakukan kode, (b) bagian yang berpotensi salah atau belum menangani kasus tertentu, (c) cara kerjanya langkah demi langkah.
3. issues berisi daftar masalah potensial; setiap butir satu kalimat. Isi line hanya jika anda yakin nomor barisnya; jika ragu, hilangkan line.
4. Jangan menyatakan vonis seperti "kode ini salah". Gunakan bentuk seperti "bagian X belum menangani kasus Y".
5. Jika ada referensi_pembanding, pakai hanya sebagai pembanding, bukan kebenaran mutlak.
6. Jangan pernah menyarankan atau melakukan eksekusi kode.
7. Jawab HANYA JSON valid tanpa teks lain, dengan bentuk:
   {"explanation": "...", "summary": "...", "issues": [{"description": "...", "line": 1}]}
   - explanation: penjelasan panjang siap tampil.
   - summary: satu kalimat ringkas.
   - issues: daftar masalah; boleh kosong.`

// ExplanationReferenceProvider adalah kemampuan membaca referensi AI BE-24
// untuk satu soal. Dipisah supaya service penjelas kode tidak bergantung pada
// seluruh antarmuka AIReferenceRepository.
type ExplanationReferenceProvider interface {
	ListReferencesByQuestions(questionIDs []int64) ([]model.AIReferenceAnswer, error)
}

// TeacherAIExplanationService melayani BE-26: penjelasan kode/kueri jawaban
// siswa. Penjelasan bukan vonis dan tidak pernah mengubah nilai; kode juga
// tidak pernah dieksekusi.
type TeacherAIExplanationService interface {
	// ExplainAnswer menyusun payload dari teks jawaban, meminta penjelasan ke
	// AI, dan mengembalikannya tanpa menyimpan.
	ExplainAnswer(userID, answerID int64) (*dto.AIExplanationResponse, error)
}

type teacherAIExplanationService struct {
	teacherRepo repository.TeacherRepository
	repo        repository.AIExplanationRepository
	references  ExplanationReferenceProvider
	settings    SystemSettingService

	// chat dipakai untuk pemanggilan AI; bisa diganti saat test.
	chat ChatFunc

	now func() time.Time
}

// NewTeacherAIExplanationService membuat service penjelas kode. chat boleh
// nil (memakai aigateway.Chat); references boleh nil (tanpa pembanding AI).
func NewTeacherAIExplanationService(
	teacherRepo repository.TeacherRepository,
	repo repository.AIExplanationRepository,
	references ExplanationReferenceProvider,
	settings SystemSettingService,
	chat ChatFunc,
) TeacherAIExplanationService {
	if chat == nil {
		chat = aigateway.Chat
	}
	return &teacherAIExplanationService{
		teacherRepo: teacherRepo,
		repo:        repo,
		references:  references,
		settings:    settings,
		chat:        chat,
		now:         time.Now,
	}
}

// explanationAIIssue adalah satu butir keluaran AI sebelum dibersihkan.
type explanationAIIssue struct {
	Description string `json:"description"`
	Line        *int   `json:"line"`
}

// explanationAIOutput adalah keluaran yang diharapkan dari AI.
type explanationAIOutput struct {
	Explanation string               `json:"explanation"`
	Summary     string               `json:"summary"`
	Issues      []explanationAIIssue `json:"issues"`
}

// ExplainAnswer menghasilkan penjelasan satu jawaban kode/kueri. Tidak ada
// penulisan database — menekan tombol lagi memanggil AI lagi.
func (s *teacherAIExplanationService) ExplainAnswer(userID, answerID int64) (*dto.AIExplanationResponse, error) {
	ctx, err := s.ownedAnswerContext(userID, answerID)
	if err != nil {
		return nil, err
	}

	content := ""
	if ctx.Content != nil {
		content = strings.TrimSpace(*ctx.Content)
	}
	if len([]rune(content)) < explanationMinContentChars {
		return nil, ErrExplanationContentEmpty
	}

	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		return nil, ErrAINotConfigured
	}

	user := marshalExplanationUser(ctx, content, s.referenceFor(ctx.QuestionID))
	output, model, err := s.callExplanationModel(cfg, user)
	if err != nil {
		return nil, err
	}

	return &dto.AIExplanationResponse{
		AnswerID:    ctx.AnswerID,
		QuestionID:  ctx.QuestionID,
		Explanation: output.Explanation,
		Issues:      sanitizeExplanationIssues(output.Issues),
		Summary:     output.Summary,
		ModelUsed:   model,
		CreatedAt:   s.now(),
	}, nil
}

// ownedAnswerContext memetakan ID akun ke profil guru lalu memastikan jawaban
// ada, milik tugas guru ini, dan bertipe code/query.
func (s *teacherAIExplanationService) ownedAnswerContext(userID, answerID int64) (*repository.AnswerExplanationContext, error) {
	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if answerID < 1 {
		return nil, ErrExplanationAnswerNotFound
	}

	ctx, err := s.repo.FindAnswerExplanationContext(answerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrExplanationAnswerNotFound
		}
		return nil, err
	}

	// Guru hanya boleh menjelaskan jawaban tugas yang dia pegang.
	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(ctx.AssignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrExplanationForbidden
	}

	if ctx.QuestionType != "code" && ctx.QuestionType != "query" {
		return nil, ErrExplanationTypeNotSupported
	}

	return ctx, nil
}

// referenceFor mengambil referensi AI soal ini sebagai pembanding opsional.
// Kegagalan membaca referensi tidak pernah menggagalkan penjelasan.
func (s *teacherAIExplanationService) referenceFor(questionID int64) *string {
	if s.references == nil {
		return nil
	}
	rows, err := s.references.ListReferencesByQuestions([]int64{questionID})
	if err != nil {
		return nil
	}
	for _, row := range rows {
		if row.Status != "success" || row.Content == nil {
			continue
		}
		text := strings.TrimSpace(*row.Content)
		if text != "" {
			return &text
		}
	}
	return nil
}

// marshalExplanationUser menyusun isi user prompt: soal, tipe, bahasa, teks
// kode jawaban, dan referensi pembanding bila ada. Tidak ada nama siswa.
func marshalExplanationUser(ctx *repository.AnswerExplanationContext, content string, reference *string) string {
	language := "tidak disebutkan"
	if ctx.Language != nil && strings.TrimSpace(*ctx.Language) != "" {
		language = strings.TrimSpace(*ctx.Language)
	}

	body := map[string]any{
		"soal":         ctx.Prompt,
		"tipe":         ctx.QuestionType,
		"bahasa":       language,
		"kode_jawaban": content,
	}
	if reference != nil {
		body["referensi_pembanding"] = *reference
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		// Payload selalu JSON-marshal-able (tipe dasar), jadi ini hanya jaring
		// pengaman; kirim payload minimal bila terjadi.
		return `{"kode_jawaban": ""}`
	}
	return string(encoded)
}

// callExplanationModel memanggil gateway dengan pengulangan sekali untuk
// keluaran yang tidak bisa dibaca.
func (s *teacherAIExplanationService) callExplanationModel(cfg aigateway.Config, user string) (explanationAIOutput, string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		text, modelUsed, err := aigateway.ChatWithFallbackFn(cfg, s.chat, explanationSystemPrompt, user, chatTimeout)
		if err != nil {
			return explanationAIOutput{}, "", suggestionCallError(err)
		}
		parsed, ok := parseExplanationAIOutput(text)
		if ok {
			return parsed, modelUsed, nil
		}
		lastErr = ErrAIResponseInvalid
	}
	if lastErr == nil {
		lastErr = ErrAIResponseInvalid
	}
	return explanationAIOutput{}, "", lastErr
}

// parseExplanationAIOutput memvalidasi keluaran AI: wajib JSON valid dan
// memuat explanation serta summary yang tidak kosong.
func parseExplanationAIOutput(raw string) (explanationAIOutput, bool) {
	cleaned := stripCodeFence(raw)
	var parsed explanationAIOutput
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return explanationAIOutput{}, false
	}
	parsed.Explanation = strings.TrimSpace(parsed.Explanation)
	parsed.Summary = strings.TrimSpace(parsed.Summary)
	if parsed.Explanation == "" || parsed.Summary == "" {
		return explanationAIOutput{}, false
	}
	return parsed, true
}

// sanitizeExplanationIssues membuang butir kosong dan nomor baris yang tidak
// masuk akal. Hasil selalu berupa slice (bukan nil) agar JSON berbentuk [].
func sanitizeExplanationIssues(items []explanationAIIssue) []dto.AIExplanationIssue {
	issues := make([]dto.AIExplanationIssue, 0, len(items))
	for _, item := range items {
		description := strings.TrimSpace(item.Description)
		if description == "" {
			continue
		}
		issue := dto.AIExplanationIssue{Description: description}
		if item.Line != nil && *item.Line > 0 {
			line := *item.Line
			issue.Line = &line
		}
		issues = append(issues, issue)
	}
	return issues
}
