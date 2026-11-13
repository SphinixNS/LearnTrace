package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"backend/internal/dto"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
)

// BE-25 errors. Berbeda dari BE-23 (yang selalu punya fallback templat), saran
// nilai memang harus gagal dengan kode yang jelas saat AI tidak bisa
// dihubungi — guru melihat pesan dan bisa mencoba lagi.
var (
	// ErrAINotConfigured: base URL / API key / daftar model belum lengkap.
	ErrAINotConfigured = errors.New("koneksi AI belum lengkap")

	// ErrAIUnavailable: penyedia tidak bisa dihubungi.
	ErrAIUnavailable = errors.New("server AI tidak bisa dihubungi")

	// ErrAIAuthFailed: API key ditolak penyedia.
	ErrAIAuthFailed = errors.New("API key ditolak penyedia")

	// ErrAITimeout: penyedia terlalu lambat.
	ErrAITimeout = errors.New("penyedia AI tidak menjawab dalam batas waktu")

	// ErrAIResponseInvalid: keluaran tidak bisa dibaca, sudah diulang sekali.
	ErrAIResponseInvalid = errors.New("keluaran AI tidak bisa dibaca")
)

// suggestionSystemPrompt adalah prompt konstanta saran nilai (BE-25). Isinya
// disimpan di kode — bukan di database — supaya bisa ditinjau saat review PR.
// Aturan wajib dari task: bahasa Indonesia netral, tidak menuduh,
// suggested_score 0..bobot, feedback boleh kosong, satu soal satu saran,
// keluarkan JSON.
const suggestionSystemPrompt = `Anda membantu guru menilai satu pengerjaan siswa di aplikasi LearnTrace. Guru akan memeriksa dan menetapkan nilai sendiri; saran anda hanya acuan.

Aturan wajib:
1. Tulis dalam bahasa Indonesia yang santun dan netral. Tidak menuduh. Jangan pernah memakai kata "curang", "plagiat", atau "menipu"; gunakan bentuk seperti "pola ini konsisten dengan …".
2. suggested_score harus angka antara 0 dan bobot soal (tidak boleh melebihi bobot).
3. suggested_feedback boleh kosong ("") bila tidak ada yang penting. Satu soal satu saran.
4. Untuk soal short yang dikirim, nilai memakai kunci jawaban yang diberikan.
5. Perhatikan juga indikator proses (tempel, kecepatan, keluar tab) sebagai konteks, bukan bukti pelanggaran; jangan menurunkan nilai hanya karena indikator menonjol.
6. Jawab HANYA JSON valid tanpa teks lain, dengan bentuk:
   {"suggestions": [{"question_id": 0, "suggested_score": 0, "suggested_feedback": ""}], "general_feedback": ""}
   - suggestions: TEPAT satu entri untuk SETIAP soal yang diberikan, dengan question_id persis seperti yang diberikan.
   - general_feedback: satu paragraf feedback umum untuk seluruh pengerjaan; boleh kosong.`

// SuggestionDetailProvider adalah kemampuan membaca data Tinjau satu
// pengerjaan (BE-15). teacherService mengimplementasikannya; dipisah supaya
// service saran AI tidak memperbesar antarmuka TeacherService.
type SuggestionDetailProvider interface {
	GetSubmissionDetail(userID, submissionID int64) (*dto.TeacherSubmissionDetailResponse, error)
}

// TeacherAISuggestionService melayani BE-25: saran nilai dan feedback AI.
// Keluaran AI tidak pernah langsung mengubah Answer.score/total_score/status;
// yang berhak menulis itu BE-17 dari form guru.
type TeacherAISuggestionService interface {
	// SuggestGrades menyusun payload dari data Tinjau, meminta saran ke AI,
	// menjangkarkan skor ke bobot, dan mengembalikannya tanpa menyimpan.
	SuggestGrades(userID, submissionID int64) (*dto.AISuggestionResponse, error)
}

type teacherAISuggestionService struct {
	detail   SuggestionDetailProvider
	repo     repository.TeacherRepository
	settings SystemSettingService

	// chat dipakai untuk pemanggilan AI; bisa diganti saat test.
	chat ChatFunc

	now func() time.Time
}

// NewTeacherAISuggestionService membuat service saran nilai. chat boleh nil
// (memakai aigateway.Chat); settings wajib karena koneksi AI dibaca dari
// Pengaturan Sistem.
func NewTeacherAISuggestionService(
	detail SuggestionDetailProvider,
	repo repository.TeacherRepository,
	settings SystemSettingService,
	chat ChatFunc,
) TeacherAISuggestionService {
	if chat == nil {
		chat = aigateway.Chat
	}
	return &teacherAISuggestionService{
		detail:   detail,
		repo:     repo,
		settings: settings,
		chat:     chat,
		now:      time.Now,
	}
}

// suggestionAIOutput adalah keluaran yang diharapkan dari AI.
type suggestionAIOutput struct {
	Suggestions []struct {
		QuestionID        int64    `json:"question_id"`
		SuggestedScore    *float64 `json:"suggested_score"`
		SuggestedFeedback *string  `json:"suggested_feedback"`
	} `json:"suggestions"`
	GeneralFeedback string `json:"general_feedback"`
}

// SuggestGrades menghasilkan saran nilai dan feedback untuk satu pengerjaan.
// Tidak ada penulisan database — menekan tombol lagi memanggil AI lagi.
func (s *teacherAISuggestionService) SuggestGrades(userID, submissionID int64) (*dto.AISuggestionResponse, error) {
	detail, err := s.detail.GetSubmissionDetail(userID, submissionID)
	if err != nil {
		return nil, err
	}

	// Metrik lengkap hanya pada pengerjaan yang sudah dikumpulkan; selain itu
	// ditolak (in_progress/not_started → 409 SUBMISSION_NOT_SUBMITTED).
	if detail.Status != "submitted" && detail.Status != "graded" {
		return nil, ErrSubmissionNotSubmitted
	}

	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		return nil, ErrAINotConfigured
	}

	// Kunci jawaban soal short supaya AI tahu jawaban benar (BE-25 butir 2).
	keys, err := s.repo.ListShortAnswerKeys(submissionID)
	if err != nil {
		return nil, err
	}

	payload := buildSuggestionPayload(detail, keys)
	user := marshalSuggestionUser(detail, payload)

	// Soal short yang sudah dinilai otomatis tidak dikirim ke AI: sarannya
	// langsung menyalin hasil auto-grade ("saran hanya mengutip").
	suggestions := make([]dto.AISuggestionAnswer, 0, len(detail.Answers))
	hasAIPayload := false
	for _, answer := range detail.Answers {
		if answer.Type == "short" && answer.Score != nil {
			feedback := autoGradeQuotedFeedback(answer)
			suggestions = append(suggestions, dto.AISuggestionAnswer{
				AnswerID:          answer.AnswerID,
				QuestionID:        answer.QuestionID,
				QuestionPrompt:    answer.Prompt,
				Type:              answer.Type,
				Weight:            answer.Weight,
				SuggestedScore:    clampSuggestedScore(*answer.Score, answer.Weight),
				SuggestedFeedback: &feedback,
			})
			continue
		}
		hasAIPayload = true
	}

	var modelUsed string
	var generalFeedback *string
	if hasAIPayload {
		output, model, callErr := s.callSuggestionModel(cfg, user)
		if callErr != nil {
			return nil, callErr
		}
		modelUsed = model

		// Petakan saran AI per soal; soal yang tidak punya saran sah tidak
		// dikirim ("hanya saran soal yang valid yang dikirim").
		byQuestion := make(map[int64]struct {
			score    float64
			feedback *string
			found    bool
		}, len(output.Suggestions))
		for _, item := range output.Suggestions {
			if item.SuggestedScore == nil || math.IsNaN(*item.SuggestedScore) || math.IsInf(*item.SuggestedScore, 0) {
				continue
			}
			byQuestion[item.QuestionID] = struct {
				score    float64
				feedback *string
				found    bool
			}{score: *item.SuggestedScore, feedback: item.SuggestedFeedback, found: true}
		}

		for _, answer := range detail.Answers {
			if answer.Type == "short" && answer.Score != nil {
				continue // sudah disalin lokal di atas
			}
			raw, ok := byQuestion[answer.QuestionID]
			if !ok {
				continue
			}
			feedback := strings.TrimSpace(derefString(raw.feedback))
			var feedbackPtr *string
			if feedback != "" {
				feedbackPtr = &feedback
			}
			suggestions = append(suggestions, dto.AISuggestionAnswer{
				AnswerID:          answer.AnswerID,
				QuestionID:        answer.QuestionID,
				QuestionPrompt:    answer.Prompt,
				Type:              answer.Type,
				Weight:            answer.Weight,
				SuggestedScore:    clampSuggestedScore(raw.score, answer.Weight),
				SuggestedFeedback: feedbackPtr,
			})
		}

		if text := strings.TrimSpace(output.GeneralFeedback); text != "" {
			generalFeedback = &text
		}
	}

	if len(suggestions) == 0 {
		// Tidak ada satu pun saran sah — keluaran AI dianggap tidak bisa
		// dibaca agar guru mendapat kode gagal yang jelas, bukan daftar kosong.
		return nil, ErrAIResponseInvalid
	}

	return &dto.AISuggestionResponse{
		Suggestions:               suggestions,
		GeneralFeedbackSuggestion: generalFeedback,
		ModelUsed:                 modelUsed,
		CreatedAt:                 s.now(),
	}, nil
}

// callSuggestionModel memanggil gateway dengan pengulangan sekali untuk
// keluaran yang tidak bisa dibaca (BE-25 butir 4: "potong atau ulang sekali").
func (s *teacherAISuggestionService) callSuggestionModel(cfg aigateway.Config, user string) (suggestionAIOutput, string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		text, modelUsed, err := aigateway.ChatWithFallbackFn(cfg, s.chat, suggestionSystemPrompt, user, chatTimeout)
		if err != nil {
			return suggestionAIOutput{}, "", suggestionCallError(err)
		}
		parsed, ok := parseSuggestionAIOutput(text)
		if ok {
			return parsed, modelUsed, nil
		}
		lastErr = ErrAIResponseInvalid
	}
	if lastErr == nil {
		lastErr = ErrAIResponseInvalid
	}
	return suggestionAIOutput{}, "", lastErr
}

// suggestionCallError menerjemahkan kesalahan gateway menjadi error BE-25
// yang nantinya dipetakan handler ke kode AI_*.
func suggestionCallError(err error) error {
	switch {
	case errors.Is(err, aigateway.ErrNotConfigured):
		return ErrAINotConfigured
	case errors.Is(err, aigateway.ErrAuthFailed):
		return ErrAIAuthFailed
	case errors.Is(err, aigateway.ErrTimeout):
		return ErrAITimeout
	default:
		return ErrAIUnavailable
	}
}

// parseSuggestionAIOutput memvalidasi keluaran AI: wajib bisa di-parse JSON
// dan memuat minimal satu saran dengan skor.
func parseSuggestionAIOutput(raw string) (suggestionAIOutput, bool) {
	cleaned := stripCodeFence(raw)
	var parsed suggestionAIOutput
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return suggestionAIOutput{}, false
	}
	if len(parsed.Suggestions) == 0 {
		return suggestionAIOutput{}, false
	}
	return parsed, true
}

// suggestionPayloadAnswer adalah satu soal pada payload untuk AI.
type suggestionPayloadAnswer struct {
	QuestionID      int64    `json:"question_id"`
	Prompt          string   `json:"prompt"`
	Type            string   `json:"tipe"`
	Weight          float64  `json:"bobot"`
	AnswerKey       *string  `json:"kunci_jawaban,omitempty"`
	StudentAnswer   string   `json:"jawaban_siswa"`
	CurrentScore    *float64 `json:"nilai_sekarang,omitempty"`
	CurrentFeedback *string  `json:"feedback_sekarang,omitempty"`
}

// buildSuggestionPayload menyaring jawaban yang dikirim ke AI: soal short yang
// sudah dinilai otomatis tidak ikut (sarannya salinan hasil auto-grade).
func buildSuggestionPayload(detail *dto.TeacherSubmissionDetailResponse, keys map[int64]string) []suggestionPayloadAnswer {
	payload := make([]suggestionPayloadAnswer, 0, len(detail.Answers))
	for _, answer := range detail.Answers {
		if answer.Type == "short" && answer.Score != nil {
			continue
		}
		content := "(tidak ada jawaban)"
		if answer.Content != nil && strings.TrimSpace(*answer.Content) != "" {
			content = *answer.Content
		}
		item := suggestionPayloadAnswer{
			QuestionID:      answer.QuestionID,
			Prompt:          answer.Prompt,
			Type:            answer.Type,
			Weight:          answer.Weight,
			StudentAnswer:   content,
			CurrentScore:    answer.Score,
			CurrentFeedback: answer.Feedback,
		}
		if answer.Type == "short" {
			if key := keys[answer.QuestionID]; key != "" {
				k := key
				item.AnswerKey = &k
			}
		}
		payload = append(payload, item)
	}
	return payload
}

// marshalSuggestionUser menyusun isi user prompt: data soal dan jawaban,
// nilai yang sudah ada, serta indikator proses ringkas — tanpa nama siswa dan
// tanpa isi log mentah. Kunci jawaban sudah tertanam di butir payload.
func marshalSuggestionUser(detail *dto.TeacherSubmissionDetailResponse, payload []suggestionPayloadAnswer) string {
	body := map[string]interface{}{
		"tugas": map[string]string{
			"judul": detail.Assignment.Title,
			"kelas": detail.Assignment.ClassName,
			"mapel": detail.Assignment.SubjectName,
		},
		"soal_dan_jawaban": payload,
		"indikator_proses": map[string]interface{}{
			"paste_ratio":            detail.Metrics.PasteRatio,
			"paste_count":            detail.Metrics.PasteCount,
			"typing_cpm":             detail.Metrics.TypingCPM,
			"delete_ratio":           detail.Metrics.DeleteRatio,
			"long_pauses":            detail.Metrics.LongPauses,
			"tab_leaves":             detail.Metrics.TabLeaves,
			"tab_hidden_seconds":     detail.Metrics.TabHiddenSeconds,
			"tab_leave_before_paste": detail.Metrics.TabLeaveBeforePaste,
			"level":                  detail.Level,
			"level_reason":           detail.LevelReason,
		},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		// Payload selalu JSON-marshal-able (tipe dasar), jadi ini hanya jaring
		// pengaman; kirim payload minimal bila terjadi.
		return fmt.Sprintf(`{"soal_dan_jawaban": []}`)
	}
	return string(encoded)
}

// clampSuggestedScore menjangkarkan skor ke rentang 0..bobot (BE-25 butir 4:
// "skor tidak boleh melebihi bobot; di luar → potong").
func clampSuggestedScore(score, weight float64) float64 {
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return 0
	}
	if score < 0 {
		return 0
	}
	if score > weight {
		return weight
	}
	return math.Round(score*100) / 100
}

// autoGradeQuotedFeedback menyusun teks saran untuk soal short yang sudah
// dinilai otomatis: mengutip hasil penilaian otomatis, bukan klaim AI.
func autoGradeQuotedFeedback(answer dto.TeacherSubmissionAnswer) string {
	if answer.Feedback != nil && strings.TrimSpace(*answer.Feedback) != "" {
		return "Mengikuti penilaian otomatis: " + strings.TrimSpace(*answer.Feedback)
	}
	if answer.AutoGraded {
		return "Mengikuti hasil penilaian otomatis."
	}
	return "Mengikuti nilai yang sudah ada."
}

// derefString aman membaca pointer string nil.
func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
