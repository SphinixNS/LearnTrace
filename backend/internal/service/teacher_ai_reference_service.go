package service

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// BE-24 errors.
var (
	// ErrReferenceQuestionNotFound dikembalikan saat soal yang diminta tidak
	// ada di tugas tersebut.
	ErrReferenceQuestionNotFound = errors.New("soal tidak ditemukan dalam tugas ini")

	// ErrReferenceQuestionNotSupported dikembalikan untuk soal short, yang
	// tidak pernah dibuatkan referensi.
	ErrReferenceQuestionNotSupported = errors.New("referensi AI hanya tersedia untuk soal essay, code, dan query")

	// ErrAIReferenceNotConfigured dikembalikan saat regenerasi diminta padahal
	// referensi tidak diaktifkan atau AI belum lengkap diatur.
	ErrAIReferenceNotConfigured = errors.New("referensi AI tidak diaktifkan untuk tugas ini")
)

const (
	// referenceModelTimeout adalah batas waktu satu panggilan model (task
	// BE-24: per model 45 detik).
	referenceModelTimeout = 45 * time.Second

	// referenceTotalBudget adalah batas total seluruh pembuatan referensi
	// satu terbit (task BE-24: ± 120 detik).
	referenceTotalBudget = 120 * time.Second

	// referenceTimedOutText adalah error_message untuk model yang lewat batas.
	referenceTimedOutText = "waktu habis"

	// referenceDisabledInfo adalah pesan info pada GET saat referensi tidak
	// diaktifkan atau AI belum dikonfigurasi.
	referenceDisabledInfo = "Referensi AI tidak diaktifkan untuk tugas ini."
)

// TeacherAIReferenceService melayani BE-24: referensi jawaban AI yang dibuat
// saat tugas terbit dan dibaca guru sebagai pembanding. Siswa tidak pernah
// melihat referensi ini.
type TeacherAIReferenceService interface {
	// ListAssignmentReferences mengembalikan daftar referensi per soal.
	ListAssignmentReferences(userID, assignmentID int64, questionID *int64) (*dto.AIReferenceListResponse, error)
	// GenerateForAssignment membuat referensi seluruh soal satu tugas. Karena
	// dipanggil dari alur terbit BE-09, kegagalan AI tidak pernah menggagalkan
	// terbit — fungsi ini hanya gagal untuk kesalahan database internal.
	GenerateForAssignment(assignmentID int64) error
	// RegenerateQuestionReferences menimpa referensi satu soal (opsional BE-24
	// no. 8) dan mengembalikan isi barunya.
	RegenerateQuestionReferences(userID, questionID int64) (*dto.AIReferenceQuestionItem, error)
}

type teacherAIReferenceService struct {
	teacherRepo repository.TeacherRepository
	repo        repository.AIReferenceRepository
	settings    SystemSettingService

	// chat dipakai untuk pemanggilan AI; bisa diganti saat test.
	chat ChatFunc

	now func() time.Time
}

// NewTeacherAIReferenceService membuat service referensi AI. chat boleh nil
// (memakai aigateway.Chat).
func NewTeacherAIReferenceService(
	teacherRepo repository.TeacherRepository,
	repo repository.AIReferenceRepository,
	settings SystemSettingService,
	chat ChatFunc,
) TeacherAIReferenceService {
	if chat == nil {
		chat = aigateway.Chat
	}
	return &teacherAIReferenceService{
		teacherRepo: teacherRepo,
		repo:        repo,
		settings:    settings,
		chat:        chat,
		now:         time.Now,
	}
}

// ListAssignmentReferences mengembalikan referensi per soal. Saat referensi
// tidak diaktifkan atau AI belum dikonfigurasi, daftar tetap terisi per soal
// dengan references kosong dan pesan info — bukan error.
func (s *teacherAIReferenceService) ListAssignmentReferences(userID, assignmentID int64, questionID *int64) (*dto.AIReferenceListResponse, error) {
	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if assignmentID < 1 {
		return nil, ErrAssignmentNotFound
	}

	detail, err := s.teacherRepo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	if questionID != nil && *questionID < 1 {
		return nil, ErrReferenceQuestionNotFound
	}

	questions, err := s.repo.ListReferenceQuestions(assignmentID)
	if err != nil {
		return nil, err
	}

	// Filter satu soal: soal yang diminta harus termasuk soal tugas ini
	// (soal short otomatis ditolak karena tidak masuk daftar referensi).
	if questionID != nil {
		found := false
		filtered := make([]repository.ReferenceQuestionRow, 0, len(questions))
		for _, question := range questions {
			if question.ID == *questionID {
				found = true
				filtered = append(filtered, question)
			}
		}
		if !found {
			return nil, ErrReferenceQuestionNotFound
		}
		questions = filtered
	}

	questionIDs := make([]int64, 0, len(questions))
	for _, question := range questions {
		questionIDs = append(questionIDs, question.ID)
	}
	rows, err := s.repo.ListReferencesByQuestions(questionIDs)
	if err != nil {
		return nil, err
	}

	byQuestion := make(map[int64][]model.AIReferenceAnswer, len(questions))
	for _, row := range rows {
		byQuestion[row.QuestionID] = append(byQuestion[row.QuestionID], row)
	}

	enabled := detail.Assignment.AIReferenceEnabled && s.aiConfigured()
	// Info mengikuti enabled: keadaan "flag mati" dan "flag aktif tapi AI
	// belum dikonfigurasi" sama-sama membalas info (task BE-24 no. 6).
	info := infoMessage(enabled)

	items := make([]dto.AIReferenceQuestionItem, 0, len(questions))
	for _, question := range questions {
		items = append(items, buildQuestionItem(question, byQuestion[question.ID], enabled))
	}

	return &dto.AIReferenceListResponse{Items: items, Info: info}, nil
}

// GenerateForAssignment membuat referensi untuk seluruh soal essay/code/query
// satu tugas. Dipanggil dari PublishAssignment (BE-09) setelah terbit sukses;
// AI yang mati atau belum dikonfigurasi tidak pernah menggagalkan terbit.
func (s *teacherAIReferenceService) GenerateForAssignment(assignmentID int64) error {
	ctx, err := s.repo.FindAssignmentReferenceContext(assignmentID)
	if err != nil {
		return err
	}
	if !ctx.AIReferenceEnabled {
		return nil
	}

	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		// AI belum dikonfigurasi: tidak ada panggilan sama sekali; terbit
		// tetap sukses dan guru melihat referensi kosong lewat GET.
		return nil
	}

	questions, err := s.repo.ListReferenceQuestions(assignmentID)
	if err != nil {
		return err
	}
	if len(questions) == 0 {
		return nil
	}

	deadline := s.now().Add(referenceTotalBudget)
	for _, question := range questions {
		rows := callReferenceModels(cfg, question, deadline, s.chat, s.now)
		if err := s.repo.ReplaceQuestionReferences(question.ID, rows); err != nil {
			return err
		}
	}
	return nil
}

// RegenerateQuestionReferences menimpa referensi satu soal. Berbeda dari
// jalur terbit, regenerasi yang diminta tanpa konfigurasi AI memang error
// (AI_NOT_CONFIGURED) sesuai daftar gagal BE-24.
func (s *teacherAIReferenceService) RegenerateQuestionReferences(userID, questionID int64) (*dto.AIReferenceQuestionItem, error) {
	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if questionID < 1 {
		return nil, ErrReferenceQuestionNotFound
	}

	ctx, err := s.repo.FindQuestionReferenceContext(questionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReferenceQuestionNotFound
		}
		return nil, err
	}

	// Regenerasi hanya boleh oleh pemegang tugas.
	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(ctx.AssignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	if ctx.QuestionType == "short" {
		return nil, ErrReferenceQuestionNotSupported
	}

	if !ctx.AIReferenceEnabled {
		return nil, ErrAIReferenceNotConfigured
	}

	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		return nil, ErrAIReferenceNotConfigured
	}

	question := repository.ReferenceQuestionRow{
		ID:       ctx.QuestionID,
		Prompt:   ctx.Prompt,
		Type:     ctx.QuestionType,
		Language: ctx.Language,
	}
	rows := callReferenceModels(cfg, question, s.now().Add(referenceTotalBudget), s.chat, s.now)
	if err := s.repo.ReplaceQuestionReferences(question.ID, rows); err != nil {
		return nil, err
	}

	item := buildQuestionItem(question, rows, true)
	return &item, nil
}

// aiConfigured melaporkan apakah koneksi AI sudah lengkap.
func (s *teacherAIReferenceService) aiConfigured() bool {
	cfg, err := s.settings.AIConfig()
	return err == nil && cfg.IsComplete()
}

// infoMessage menyusun pesan info GET. Sesuai task BE-24 no. 6, keadaan
// "tidak diaktifkan" dan "AI belum dikonfigurasi" memakai pesan yang sama.
func infoMessage(enabled bool) *string {
	if enabled {
		return nil
	}
	message := referenceDisabledInfo
	return &message
}

// buildQuestionItem menyusun satu item soal dari baris referensinya.
func buildQuestionItem(question repository.ReferenceQuestionRow, rows []model.AIReferenceAnswer, include bool) dto.AIReferenceQuestionItem {
	references := make([]dto.AIReferenceItem, 0, len(rows))
	var generatedAt *time.Time
	for _, row := range rows {
		if include {
			references = append(references, dto.AIReferenceItem{
				Provider:     row.Provider,
				Model:        row.Model,
				Status:       row.Status,
				ErrorMessage: row.ErrorMessage,
				Content:      row.Content,
			})
		}
		if generatedAt == nil || row.CreatedAt.After(*generatedAt) {
			at := row.CreatedAt
			generatedAt = &at
		}
	}
	return dto.AIReferenceQuestionItem{
		QuestionID:  question.ID,
		Prompt:      question.Prompt,
		Type:        question.Type,
		References:  references,
		GeneratedAt: generatedAt,
	}
}

// callReferenceModels memanggil kelima model secara paralel untuk satu soal.
// Setiap model diberi batas 45 detik, dibatasi sisa anggaran total 120 detik;
// model yang lewat batas mendapat baris failed "waktu habis". Satu model
// gagal tidak memengaruhi model lain.
func callReferenceModels(
	cfg aigateway.Config,
	question repository.ReferenceQuestionRow,
	deadline time.Time,
	chat ChatFunc,
	now func() time.Time,
) []model.AIReferenceAnswer {
	provider := providerFromBaseURL(cfg.BaseURL)
	system, user := referencePrompt(question)

	// Setiap model selalu punya satu baris hasil, mulai dari "waktu habis".
	results := make([]model.AIReferenceAnswer, len(cfg.Models))
	for i, modelName := range cfg.Models {
		results[i] = model.AIReferenceAnswer{
			QuestionID:   question.ID,
			Provider:     provider,
			Model:        modelName,
			Status:       "failed",
			ErrorMessage: stringPtr(referenceTimedOutText),
			CreatedAt:    now(),
		}
	}

	var wg sync.WaitGroup
	for i := range cfg.Models {
		modelName := cfg.Models[i]
		wg.Add(1)
		go func(index int, name string) {
			defer wg.Done()

			// Batas per model dibatasi sisa anggaran total pembuatan.
			timeout := referenceModelTimeout
			if remaining := time.Until(deadline); remaining < timeout {
				timeout = remaining
			}
			if timeout <= 0 {
				return // baris tetap "waktu habis"
			}

			text, err := chat(cfg, name, system, user, timeout)
			if err != nil {
				results[index].ErrorMessage = stringPtr(referenceErrorText(err))
				return
			}
			content := strings.TrimSpace(text)
			if content == "" {
				results[index].ErrorMessage = stringPtr("jawaban kosong dari model")
				return
			}
			results[index].Status = "success"
			results[index].Content = &content
			results[index].ErrorMessage = nil
		}(i, modelName)
	}
	wg.Wait()
	return results
}

// providerFromBaseURL menurunkan nama penyedia dari host base URL Pengaturan
// Sistem: https://openrouter.ai/api/v1 → "openrouter", api.openai.com →
// "openai". Tidak ada penyedia yang dihardcode — mengganti penyedia berarti
// mengubah base URL di Pengaturan Sistem.
func providerFromBaseURL(baseURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Host == "" {
		return "tidak diketahui"
	}
	host := strings.ToLower(parsed.Host)
	host = strings.TrimPrefix(host, "api.")
	host = strings.TrimPrefix(host, "www.")
	if label := host; strings.Index(label, ".") > 0 {
		host = label[:strings.Index(label, ".")]
	}
	if host == "" {
		return "tidak diketahui"
	}
	return host
}

// referencePrompt menyusun prompt referensi. Yang dikirim hanya teks soal
// (+ bahasa untuk code/query) — bukan teks jawaban siswa.
func referencePrompt(question repository.ReferenceQuestionRow) (system, user string) {
	system = "Anda menyusun jawaban referensi untuk guru di aplikasi LearnTrace. " +
		"Jawaban referensi adalah contoh jawaban yang baik — bukan jawaban siswa — " +
		"yang dipakai guru sebagai pembanding saat menilai. " +
		"Jawaban harus berisi, wajar, dan ringkas, ditulis dalam bahasa Indonesia " +
		"(penamaan kode dan kueri boleh memakai bahasa Inggris). " +
		"Balas hanya isi jawabannya, tanpa pengantar dan tanpa penutup."

	switch question.Type {
	case "code":
		language := referenceLanguage(question.Language)
		user = fmt.Sprintf("Soal (kode, bahasa %s):\n%s\n\nTulis jawaban referensi berupa kode %s yang lengkap dan bisa dijalankan, dengan penjelasan singkat bila perlu.", language, question.Prompt, language)
	case "query":
		language := referenceLanguage(question.Language)
		user = fmt.Sprintf("Soal (kueri basis data, bahasa %s):\n%s\n\nTulis jawaban referensi berupa kueri yang benar dan efisien.", language, question.Prompt)
	default:
		user = fmt.Sprintf("Soal (esai):\n%s\n\nTulis jawaban referensinya.", question.Prompt)
	}
	return system, user
}

// referenceLanguage membaca bahasa soal; kosong memakai sebutan umum.
func referenceLanguage(language *string) string {
	if language == nil || strings.TrimSpace(*language) == "" {
		return "umum"
	}
	return strings.TrimSpace(*language)
}

// referenceErrorText menerjemahkan kesalahan gateway menjadi pesan yang jelas
// untuk guru tanpa membocorkan detail teknis.
func referenceErrorText(err error) string {
	switch {
	case errors.Is(err, aigateway.ErrNotConfigured):
		return "koneksi AI belum lengkap"
	case errors.Is(err, aigateway.ErrAuthFailed):
		return "API key ditolak penyedia"
	case errors.Is(err, aigateway.ErrTimeout):
		return referenceTimedOutText
	default:
		return "server AI tidak bisa dihubungi"
	}
}

// stringPtr membantu membuat pointer string untuk kolom nullable.
func stringPtr(value string) *string {
	return &value
}
