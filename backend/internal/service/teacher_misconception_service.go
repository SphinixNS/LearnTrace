package service

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/analytics"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// BE-27 errors. Kegagalan AI memakai kode BE-25 yang sama supaya pesan di
// halaman Detail Tugas seragam dengan fitur AI lain.
var (
	// ErrMisconceptionQuestionNotFound dikembalikan saat soal tidak ada di
	// tugas yang diminta.
	ErrMisconceptionQuestionNotFound = errors.New("soal tidak ditemukan dalam tugas ini")

	// ErrMisconceptionTypeNotSupported dikembalikan untuk soal short, yang
	// dinilai benar/salah baku sehingga tidak bermakna untuk pola miskonsepsi.
	ErrMisconceptionTypeNotSupported = errors.New("ringkasan miskonsepsi hanya tersedia untuk soal essay, code, dan query")

	// ErrMisconceptionTooFewAnswers dikembalikan saat jawaban terkumpul belum
	// cukup untuk menyimpulkan pola yang berulang.
	ErrMisconceptionTooFewAnswers = errors.New("jawaban terkumpul masih kurang dari 5")
)

const (
	// misconceptionMinAnswers adalah jumlah minimum jawaban terkumpul supaya
	// AI tidak membuat kesan pola dari satu atau dua jawaban.
	misconceptionMinAnswers = 5

	// misconceptionMaxAnswers membatasi jumlah jawaban yang dikirim supaya
	// prompt tetap wajar pada tugas dengan banyak siswa.
	misconceptionMaxAnswers = 40

	// misconceptionMaxAnswerChars membatasi panjang tiap jawaban (dalam
	// karakter) supaya prompt tidak meledak.
	misconceptionMaxAnswerChars = 4000
)

// misconceptionSystemPrompt adalah prompt konstanta ringkasan miskonsepsi
// (BE-27). Isinya disimpan di kode — bukan di database — supaya bisa ditinjau
// saat review PR. Aturan wajib dari task: bahasa Indonesia netral, pola yang
// berulang, tanpa menyebut kelompok siswa, keluarkan JSON.
const misconceptionSystemPrompt = `Anda membantu guru merangkum pola miskonsepsi yang berulang pada jawaban siswa untuk satu soal di aplikasi LearnTrace. Semua jawaban yang anda terima sudah anonim.

Aturan wajib:
1. Tulis dalam bahasa Indonesia yang netral dan tidak menuduh. Jangan menyebut nama siswa atau kelompok siswa.
2. Ringkas pola yang muncul berulang, bukan kesalahan satu orang. Jika tidak ada pola yang benar-benar berulang, katakan demikian dengan jujur.
3. patterns berisi daftar pola; setiap butir {"pattern": "...", "rough_share": 0.6}. rough_share adalah perkiraan porsi jawaban yang menunjukkan pola itu, angka 0 sampai 1; hilangkan bila tidak yakin.
4. Jangan memakai kata "curang", "plagiat", atau "menipu". Kemiripan antar jawaban hanya sinyal, bukan bukti pelanggaran.
5. suggestion berisi saran pembahasan pembelajaran untuk guru, bukan label atau vonis untuk soal.
6. Jangan memaksa taksonomi pola. Untuk kode/kueri, kelompokkan sendiri pola yang terlihat (mis. kasus kosong belum ditangani).
7. Jawab HANYA JSON valid tanpa teks lain, dengan bentuk:
   {"summary": "...", "patterns": [{"pattern": "...", "rough_share": 0.6}], "suggestion": "..."}
   - summary: 2-4 kalimat tentang pola yang berulang.
   - patterns: boleh kosong bila tidak ada pola berulang.
   - suggestion: satu paragraf saran pembahasan.`

// TeacherMisconceptionService melayani BE-27: ringkasan miskonsepsi per soal.
// Jawaban dikirim tanpa identitas siswa; hasil tidak pernah disimpan.
type TeacherMisconceptionService interface {
	// SummarizeMisconceptions membaca jawaban terkumpul satu soal, meminta
	// ringkasan pola ke AI, dan mengembalikannya tanpa menyimpan.
	SummarizeMisconceptions(userID, assignmentID, questionID int64) (*dto.MisconceptionSummaryResponse, error)
}

type teacherMisconceptionService struct {
	teacherRepo repository.TeacherRepository
	repo        repository.MisconceptionRepository
	settings    SystemSettingService

	// chat dipakai untuk pemanggilan AI; bisa diganti saat test.
	chat ChatFunc

	now func() time.Time
}

// NewTeacherMisconceptionService membuat service ringkasan miskonsepsi. chat
// boleh nil (memakai aigateway.Chat); settings wajib karena koneksi AI dibaca
// dari Pengaturan Sistem.
func NewTeacherMisconceptionService(
	teacherRepo repository.TeacherRepository,
	repo repository.MisconceptionRepository,
	settings SystemSettingService,
	chat ChatFunc,
) TeacherMisconceptionService {
	if chat == nil {
		chat = aigateway.Chat
	}
	return &teacherMisconceptionService{
		teacherRepo: teacherRepo,
		repo:        repo,
		settings:    settings,
		chat:        chat,
		now:         time.Now,
	}
}

// misconceptionPayloadAnswer adalah satu jawaban anonim pada payload AI.
type misconceptionPayloadAnswer struct {
	Label      string  `json:"label"`
	Text       string  `json:"teks"`
	Truncated  bool    `json:"dipotong,omitempty"`
	PasteRatio float64 `json:"rasio_tempel"`
	TypingCPM  float64 `json:"cpm"`
}

// misconceptionPayload adalah isi user prompt. Tidak ada ID jawaban, nama,
// email, atau kelas di dalamnya.
type misconceptionPayload struct {
	Soal       string                       `json:"soal"`
	Tipe       string                       `json:"tipe"`
	Bahasa     string                       `json:"bahasa,omitempty"`
	Answers    []misconceptionPayloadAnswer `json:"jawaban"`
	Similarity map[string]any               `json:"kemiripan_antar_jawaban,omitempty"`
}

// misconceptionAIPattern adalah satu pola keluaran AI sebelum dibersihkan.
type misconceptionAIPattern struct {
	Pattern    string   `json:"pattern"`
	RoughShare *float64 `json:"rough_share"`
}

// misconceptionAIOutput adalah keluaran yang diharapkan dari AI.
type misconceptionAIOutput struct {
	Summary    string                   `json:"summary"`
	Patterns   []misconceptionAIPattern `json:"patterns"`
	Suggestion string                   `json:"suggestion"`
}

// SummarizeMisconceptions menghasilkan ringkasan pola miskonsepsi satu soal.
// Tidak ada penulisan database — menekan tombol lagi memanggil AI lagi.
func (s *teacherMisconceptionService) SummarizeMisconceptions(userID, assignmentID, questionID int64) (*dto.MisconceptionSummaryResponse, error) {
	if assignmentID < 1 {
		return nil, ErrAssignmentNotFound
	}
	if questionID < 1 {
		return nil, ErrMisconceptionQuestionNotFound
	}

	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.teacherRepo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	// Guru hanya boleh merangkum tugas yang dia pegang.
	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	ctx, err := s.repo.FindMisconceptionQuestionContext(assignmentID, questionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMisconceptionQuestionNotFound
		}
		return nil, err
	}

	// Soal short dinilai benar/salah baku sehingga tidak bermakna untuk pola.
	if !misconceptionTypeSupported(ctx.QuestionType) {
		return nil, ErrMisconceptionTypeNotSupported
	}

	answers, err := s.repo.ListMisconceptionAnswers(assignmentID, questionID)
	if err != nil {
		return nil, err
	}
	if len(answers) < misconceptionMinAnswers {
		return nil, ErrMisconceptionTooFewAnswers
	}

	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		return nil, ErrAINotConfigured
	}

	selected := selectMisconceptionAnswers(answers)
	selectedIDs := misconceptionAnswerIDs(selected)
	events, err := s.repo.ListMisconceptionAnswerEvents(selectedIDs)
	if err != nil {
		return nil, err
	}

	// Cache kemiripan BE-22 bersifat opsional; kegagalan membacanya tidak
	// boleh menggagalkan ringkasan.
	similarities, _ := s.repo.ListMisconceptionSimilarities(misconceptionAnswerIDs(answers))

	high, medium := similarityThresholds(detail.Assignment)
	payload := buildMisconceptionPayload(ctx, selected, groupMisconceptionEvents(events), high, medium, similaritySignal(similarities))
	user := marshalMisconceptionUser(payload)

	output, model, err := s.callMisconceptionModel(cfg, user)
	if err != nil {
		return nil, err
	}

	return &dto.MisconceptionSummaryResponse{
		QuestionID:   ctx.QuestionID,
		AnswersCount: len(selected),
		Summary:      output.Summary,
		Patterns:     sanitizeMisconceptionPatterns(output.Patterns),
		Suggestion:   output.Suggestion,
		Anonymized:   true,
		ModelUsed:    model,
		CreatedAt:    s.now(),
	}, nil
}

// misconceptionTypeSupported melaporkan tipe soal yang boleh diringkas.
func misconceptionTypeSupported(questionType string) bool {
	switch questionType {
	case "essay", "code", "query":
		return true
	default:
		return false
	}
}

// selectMisconceptionAnswers mengacak urutan jawaban supaya pemiliknya tidak
// bisa ditebak dari posisi, lalu membatasi jumlahnya.
func selectMisconceptionAnswers(answers []repository.MisconceptionAnswerRow) []repository.MisconceptionAnswerRow {
	shuffled := make([]repository.MisconceptionAnswerRow, len(answers))
	copy(shuffled, answers)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	if len(shuffled) > misconceptionMaxAnswers {
		shuffled = shuffled[:misconceptionMaxAnswers]
	}
	return shuffled
}

// misconceptionAnswerIDs mengambil ID jawaban dari baris repository.
func misconceptionAnswerIDs(answers []repository.MisconceptionAnswerRow) []int64 {
	ids := make([]int64, 0, len(answers))
	for _, answer := range answers {
		ids = append(ids, answer.AnswerID)
	}
	return ids
}

// groupMisconceptionEvents mengelompokkan event per jawaban.
func groupMisconceptionEvents(events []model.ActivityEvent) map[int64][]model.ActivityEvent {
	grouped := make(map[int64][]model.ActivityEvent)
	for _, event := range events {
		if event.AnswerID == nil {
			continue
		}
		grouped[*event.AnswerID] = append(grouped[*event.AnswerID], event)
	}
	return grouped
}

// buildMisconceptionPayload menyusun daftar jawaban anonim beserta metrik
// ringkas. Teks yang terlalu panjang dipotong dan ditandai.
func buildMisconceptionPayload(
	ctx *repository.MisconceptionQuestionContext,
	answers []repository.MisconceptionAnswerRow,
	eventsByAnswer map[int64][]model.ActivityEvent,
	pasteHigh, pasteMedium float64,
	similarity map[string]any,
) misconceptionPayload {
	language := ""
	if ctx.Language != nil {
		language = strings.TrimSpace(*ctx.Language)
	}

	payload := misconceptionPayload{
		Soal:       ctx.Prompt,
		Tipe:       ctx.QuestionType,
		Bahasa:     language,
		Answers:    make([]misconceptionPayloadAnswer, 0, len(answers)),
		Similarity: similarity,
	}

	for i, answer := range answers {
		text, truncated := truncateMisconceptionText(answer.Content)
		metrics := analytics.Compute(analytics.Input{
			Events:      eventsByAnswer[answer.AnswerID],
			AnswerChars: utf8.RuneCountInString(answer.Content),
			PasteHigh:   pasteHigh,
			PasteMedium: pasteMedium,
		}).Metrics

		payload.Answers = append(payload.Answers, misconceptionPayloadAnswer{
			Label:      "Jawaban " + strconv.Itoa(i+1),
			Text:       text,
			Truncated:  truncated,
			PasteRatio: roundMisconceptionMetric(metrics.PasteRatio),
			TypingCPM:  roundMisconceptionMetric(metrics.TypingCPM),
		})
	}

	return payload
}

// truncateMisconceptionText memotong teks per karakter (bukan byte) dan
// memberi tanda bahwa isinya dipotong.
func truncateMisconceptionText(content string) (string, bool) {
	runes := []rune(content)
	if len(runes) <= misconceptionMaxAnswerChars {
		return content, false
	}
	return string(runes[:misconceptionMaxAnswerChars]), true
}

// roundMisconceptionMetric membulatkan metrik agar payload ringkas.
func roundMisconceptionMetric(value float64) float64 {
	return math.Round(value*1000) / 1000
}

// similaritySignal meringkas cache kemiripan BE-22 menjadi sinyal agregat.
// Tidak ada nama siswa yang ikut karena hanya angka yang diambil.
func similaritySignal(rows []model.SimilarityResult) map[string]any {
	if len(rows) == 0 {
		return nil
	}
	high := 0
	highest := 0.0
	for _, row := range rows {
		if row.Level == "tinggi" {
			high++
		}
		if row.Score > highest {
			highest = row.Score
		}
	}
	return map[string]any{
		"pasangan_tercatat":     len(rows),
		"pasangan_level_tinggi": high,
		"skor_tertinggi_persen": math.Round(highest*1000) / 10,
	}
}

// marshalMisconceptionUser menyusun isi user prompt dari payload anonim.
func marshalMisconceptionUser(payload misconceptionPayload) string {
	encoded, err := json.Marshal(payload)
	if err != nil {
		// Payload selalu JSON-marshal-able (tipe dasar), jadi ini hanya jaring
		// pengaman; kirim payload minimal bila terjadi.
		return `{"jawaban": []}`
	}
	return string(encoded)
}

// callMisconceptionModel memanggil gateway dengan pengulangan sekali untuk
// keluaran yang tidak bisa dibaca.
func (s *teacherMisconceptionService) callMisconceptionModel(cfg aigateway.Config, user string) (misconceptionAIOutput, string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		text, modelUsed, err := aigateway.ChatWithFallbackFn(cfg, s.chat, misconceptionSystemPrompt, user, chatTimeout)
		if err != nil {
			return misconceptionAIOutput{}, "", suggestionCallError(err)
		}
		parsed, ok := parseMisconceptionAIOutput(text)
		if ok {
			return parsed, modelUsed, nil
		}
		lastErr = ErrAIResponseInvalid
	}
	if lastErr == nil {
		lastErr = ErrAIResponseInvalid
	}
	return misconceptionAIOutput{}, "", lastErr
}

// parseMisconceptionAIOutput memvalidasi keluaran AI: wajib JSON valid dan
// memuat summary serta suggestion yang tidak kosong.
func parseMisconceptionAIOutput(raw string) (misconceptionAIOutput, bool) {
	cleaned := stripCodeFence(raw)
	var parsed misconceptionAIOutput
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return misconceptionAIOutput{}, false
	}
	parsed.Summary = strings.TrimSpace(parsed.Summary)
	parsed.Suggestion = strings.TrimSpace(parsed.Suggestion)
	if parsed.Summary == "" || parsed.Suggestion == "" {
		return misconceptionAIOutput{}, false
	}
	return parsed, true
}

// sanitizeMisconceptionPatterns membuang pola kosong dan menormalkan
// rough_share. Hasil selalu berupa slice (bukan nil) agar JSON berbentuk [].
func sanitizeMisconceptionPatterns(items []misconceptionAIPattern) []dto.MisconceptionPattern {
	patterns := make([]dto.MisconceptionPattern, 0, len(items))
	for _, item := range items {
		pattern := strings.TrimSpace(item.Pattern)
		if pattern == "" {
			continue
		}
		patterns = append(patterns, dto.MisconceptionPattern{
			Pattern:    pattern,
			RoughShare: normalizeRoughShare(item.RoughShare),
		})
	}
	return patterns
}

// normalizeRoughShare menerima 0..1 atau 0..100 (model kadang memakai persen)
// lalu mengembalikan 0..1. Nilai yang tidak masuk akal dibuang.
func normalizeRoughShare(value *float64) *float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 {
		return nil
	}
	share := *value
	if share > 1 && share <= 100 {
		share /= 100
	}
	if share > 1 {
		return nil
	}
	share = math.Round(share*100) / 100
	return &share
}
