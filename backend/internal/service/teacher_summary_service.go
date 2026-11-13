package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"backend/internal/analytics"
	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// BE-23 errors. AI_TIMEOUT dan kegagalan AI lain tidak pernah menjadi kegagalan
// API: pemanggilan yang gagal otomatis jatuh ke ringkasan templat.
var (
	// ErrSummaryAnswerNotFound dikembalikan saat jawaban tidak ada.
	ErrSummaryAnswerNotFound = errors.New("jawaban tidak ditemukan")

	// ErrSummaryForbidden dikembalikan saat jawaban bukan milik tugas guru ini.
	ErrSummaryForbidden = errors.New("jawaban bukan bagian dari tugas anda")

	// ErrSummaryQuestionNotSupported dikembalikan untuk soal short; replay
	// BE-16 tidak mendukung soal short sehingga evidence tidak akan pernah
	// bisa melompat ke titik waktunya.
	ErrSummaryQuestionNotSupported = errors.New("ringkasan proses hanya tersedia untuk soal essay, code, dan query")
)

// summarySubmissionStatuses adalah status pengerjaan yang boleh dibuatkan
// ringkasan: metriknya sudah lengkap dan terkunci.
var summarySubmissionStatuses = map[string]struct{}{
	"submitted": {},
	"graded":    {},
}

// summaryPasteTypes adalah jenis event yang dihitung sebagai menempel.
var summaryPasteTypes = map[string]struct{}{
	"paste": {},
	"drop":  {},
}

// summaryLeaveTypes adalah jenis event yang dihitung sebagai keluar tab.
var summaryLeaveTypes = map[string]struct{}{
	"tab_hidden": {},
	"blur":       {},
}

// Batas pemilih evidence; nilainya selaras dengan konstanta mesin BE-15 agar
// penanda "keluar tab sebelum menempel" dan "jeda panjang" sama persis dengan
// metrik yang tampil di halaman Tinjau.
const (
	summaryMaxPasteEvidence   = 3   // tiga tempelan terbesar
	summarySpeedSpikeFactor   = 1.5 // ambang lonjakan kecepatan relatif
	summaryTypingActiveGapMs  = 5000
	summaryLongPauseMs        = 60000
	summaryLeaveBeforePasteMs = 30000
)

// summarySystemPrompt adalah prompt konstanta ringkasan proses (BE-23). Isinya
// disimpan di kode — bukan di database — supaya bisa ditinjau saat review PR.
// Aturan wajib dari task: bahasa Indonesia, tidak menuduh, tanpa kata
// "curang/plagiat/menipu", gunakan "pola ini konsisten dengan…", keluarkan JSON.
const summarySystemPrompt = `Anda menulis ringkasan proses pengerjaan satu soal untuk dibaca guru di aplikasi LearnTrace.

Aturan wajib:
1. Tulis dalam bahasa Indonesia yang santun dan mudah dibaca.
2. Tidak menuduh. Jangan pernah memakai kata "curang", "plagiat", atau "menipu". Gunakan bentuk netral seperti "pola ini konsisten dengan …".
3. Ringkasan hanya boleh berdasarkan angka metrik yang diberikan. Jangan menambah dugaan di luar data. Teks jawaban siswa tidak diberikan dan tidak boleh direka.
4. Jawab HANYA JSON valid tanpa teks lain, dengan bentuk:
   {"summary": "...", "evidence": [{"label": "...", "type": "...", "seq": 0, "offset_ms": 0}], "suggestion": "..."}
   - summary: 2-4 kalimat narasi proses pengerjaan.
   - evidence: butir peristiwa penting yang menonjol dari metrik (jumlah tempel besar, lonjakan kecepatan, keluar tab sebelum tempel, jeda panjang). Isi seq dan offset_ms dengan 0 karena penunjuk waktunya disiapkan oleh backend dari data event yang sebenarnya.
   - suggestion: satu saran tindak lanjut netral untuk guru.`

// TeacherSummaryService melayani BE-23: ringkasan proses pengerjaan satu
// jawaban, narasi AI dengan fallback templat.
type TeacherSummaryService interface {
	// GenerateAnswerSummary menghitung ulang metrik dari ActivityEvent lalu
	// membuat (atau menimpa) ringkasan jawaban.
	GenerateAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error)
	// GetAnswerSummary mengambil ringkasan tersimpan. Keduanya nil berarti
	// ringkasan belum pernah dibuat — bukan error.
	GetAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error)
}

type teacherSummaryService struct {
	teacherRepo repository.TeacherRepository
	repo        repository.AnalysisSummaryRepository
	settings    SystemSettingService

	// chat dipakai untuk pemanggilan AI; bisa diganti saat test.
	chat ChatFunc

	now func() time.Time
}

// NewTeacherSummaryService membuat service ringkasan proses. chat boleh nil
// (memakai aigateway.Chat); settings wajib karena koneksi AI dibaca dari
// Pengaturan Sistem.
func NewTeacherSummaryService(
	teacherRepo repository.TeacherRepository,
	repo repository.AnalysisSummaryRepository,
	settings SystemSettingService,
	chat ChatFunc,
) TeacherSummaryService {
	if chat == nil {
		chat = aigateway.Chat
	}
	return &teacherSummaryService{
		teacherRepo: teacherRepo,
		repo:        repo,
		settings:    settings,
		chat:        chat,
		now:         time.Now,
	}
}

// GenerateAnswerSummary membuat ulang ringkasan satu jawaban. Level selalu
// hasil perhitungan backend; AI tidak pernah mengubah indikator.
func (s *teacherSummaryService) GenerateAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	ctx, err := s.ownedAnswerContext(userID, answerID)
	if err != nil {
		return nil, err
	}

	events, err := s.repo.ListAnswerEvents(answerID)
	if err != nil {
		return nil, err
	}
	answerChars, err := s.repo.FindAnswerContentLength(answerID)
	if err != nil {
		return nil, err
	}

	// Mesin hitung BE-15 dipakai ulang; tidak ada mesin hitung kedua.
	result := analytics.Compute(analytics.Input{
		Events:      events,
		AnswerChars: answerChars,
		PasteHigh:   ctx.PasteHigh,
		PasteMedium: ctx.PasteMedium,
	})

	evidence, pasteSizes := selectSummaryEvidence(events, result.Metrics)

	summaryText, source := s.composeSummary(result, pasteSizes)
	if strings.TrimSpace(summaryText) == "" {
		// Pengaman: templat selalu menghasilkan teks; bila kosong karena
		// keanehan data, jangan simpan ringkasan kosong.
		return nil, errors.New("ringkasan proses tidak dapat disusun")
	}

	evidenceJSON, err := json.Marshal(evidence)
	if err != nil {
		return nil, err
	}

	now := s.now()
	row := &model.AnalysisSummary{
		AnswerID:  answerID,
		Level:     result.Level,
		Summary:   summaryText,
		Evidence:  evidenceJSON,
		Source:    source,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.UpsertAnalysisSummary(row); err != nil {
		return nil, err
	}

	return summaryResponse(row, evidence), nil
}

// GetAnswerSummary mengembalikan ringkasan tersimpan, atau (nil, nil) bila
// belum pernah dibuat.
func (s *teacherSummaryService) GetAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	if _, err := s.ownedAnswerContext(userID, answerID); err != nil {
		return nil, err
	}

	row, err := s.repo.FindAnalysisSummary(answerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return summaryResponse(row, decodeSummaryEvidence(row.Evidence)), nil
}

// ownedAnswerContext memetakan ID akun ke profil guru lalu memastikan jawaban
// ada, milik tugas guru ini, soalnya didukung, dan pengerjaannya sudah
// dikumpulkan.
func (s *teacherSummaryService) ownedAnswerContext(userID, answerID int64) (*repository.AnswerSummaryContext, error) {
	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if answerID < 1 {
		return nil, ErrSummaryAnswerNotFound
	}

	ctx, err := s.repo.FindAnswerSummaryContext(answerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSummaryAnswerNotFound
		}
		return nil, err
	}

	// Guru hanya boleh membuat ringkasan jawaban tugas yang dia pegang.
	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(ctx.AssignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrSummaryForbidden
	}

	// Soal short tidak diberi ringkasan: replay BE-16 tidak mendukungnya
	// sehingga evidence tidak akan pernah bisa melompat ke titik waktunya.
	if ctx.QuestionType == "short" {
		return nil, ErrSummaryQuestionNotSupported
	}

	// Metrik pengerjaan yang belum dikumpulkan masih berubah, jadi ringkasan
	// hanya dibuat untuk submitted atau graded.
	if _, ok := summarySubmissionStatuses[ctx.SubmissionStatus]; !ok {
		return nil, ErrSubmissionNotSubmitted
	}

	return ctx, nil
}

// composeSummary menyusun teks ringkasan: mencoba AI lebih dulu, dan bila AI
// belum dikonfigurasi, gagal, atau keluarannya tidak bisa dibaca, jatuh ke
// templat. Keduanya tidak pernah menjadi error API.
func (s *teacherSummaryService) composeSummary(result analytics.Result, pasteSizes []int) (text, source string) {
	if text, ok := s.aiSummary(result); ok {
		return text, "ai"
	}
	return templateSummaryText(result.Metrics, pasteSizes), "template"
}

// aiSummary memanggil AI lewat gateway (pintu tunggal BE-19) dengan daftar
// model fallback dari Pengaturan Sistem. false berarti pakai templat.
func (s *teacherSummaryService) aiSummary(result analytics.Result) (string, bool) {
	cfg, err := s.settings.AIConfig()
	if err != nil || !cfg.IsComplete() {
		return "", false
	}

	text, _, err := aigateway.ChatWithFallbackFn(cfg, s.chat, summarySystemPrompt, summaryUserPrompt(result), chatTimeout)
	if err != nil {
		return "", false
	}
	return parseSummaryAIOutput(text)
}

// summaryUserPrompt menyusun isi permintaan AI. Hanya metrik yang dikirim;
// teks jawaban siswa tidak pernah ikut.
func summaryUserPrompt(result analytics.Result) string {
	payload := map[string]any{
		"paste_ratio":            result.PasteRatio,
		"paste_count":            result.PasteCount,
		"paste_chars":            result.PasteChars,
		"typing_cpm":             result.TypingCPM,
		"delete_ratio":           result.DeleteRatio,
		"long_pauses":            result.LongPauses,
		"tab_leaves":             result.TabLeaves,
		"tab_hidden_seconds":     result.TabHiddenSeconds,
		"tab_leave_before_paste": result.TabLeaveBeforePaste,
		"level":                  result.Level,
		"level_reason":           result.LevelReason,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// summaryAIOutput adalah keluaran yang diharapkan dari AI. Kolom level
// sengaja tidak dibaca: level selalu hasil hitung kode, bukan klaim AI.
// suggestion dibaca agar JSON dianggap sah tetapi tidak disimpan karena tidak
// ada di kontrak respons API.
type summaryAIOutput struct {
	Summary    string          `json:"summary"`
	Evidence   json.RawMessage `json:"evidence"`
	Suggestion string          `json:"suggestion"`
}

// parseSummaryAIOutput memvalidasi keluaran AI: wajib bisa di-parse JSON dan
// memuat summary tidak kosong. Hasil yang tidak bisa dibaca jatuh ke templat.
func parseSummaryAIOutput(raw string) (string, bool) {
	cleaned := stripCodeFence(raw)
	var parsed summaryAIOutput
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return "", false
	}
	if strings.TrimSpace(parsed.Summary) == "" {
		return "", false
	}
	return strings.TrimSpace(parsed.Summary), true
}

// stripCodeFence membuang pembungkus ```json yang sering ditambahkan model.
func stripCodeFence(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

// templateSummaryText menyusun kalimat baku dari metrik dan butir evidence,
// dengan bahasa netral yang sama seperti alasan level BE-15. AI yang mati
// tidak boleh membuat guru kehilangan ringkasan.
func templateSummaryText(metrics analytics.Metrics, pasteSizes []int) string {
	sentences := make([]string, 0, 6)

	percent := int(math.Round(metrics.PasteRatio * 100))
	switch {
	case percent >= 70:
		sentences = append(sentences, fmt.Sprintf("Sebagian besar teks masuk lewat tempel (%d%%).", percent))
	case percent >= 30:
		sentences = append(sentences, fmt.Sprintf("Sebagian teks masuk lewat tempel (%d%%).", percent))
	default:
		sentences = append(sentences, fmt.Sprintf("Hampir seluruh teks diketik sendiri (tempel %d%%).", percent))
	}

	if len(pasteSizes) > 0 {
		parts := make([]string, len(pasteSizes))
		for i, size := range pasteSizes {
			parts[i] = strconv.Itoa(size)
		}
		if len(pasteSizes) == 1 {
			sentences = append(sentences, fmt.Sprintf("Tempelan terbesar %s karakter.", parts[0]))
		} else {
			sentences = append(sentences, fmt.Sprintf("Tercatat %d tempelan terbesar masing-masing %s karakter.", len(pasteSizes), strings.Join(parts, ", ")))
		}
	}

	if metrics.TypingCPM > 0 {
		sentences = append(sentences, fmt.Sprintf("Kecepatan mengetik rata-rata sekitar %d CPM.", int(math.Round(metrics.TypingCPM))))
	}
	if metrics.DeleteRatio > 0 {
		sentences = append(sentences, fmt.Sprintf("Sekitar %d%% teks yang diketik kemudian dihapus.", int(math.Round(metrics.DeleteRatio*100))))
	}

	if metrics.TabLeaves > 0 {
		tab := fmt.Sprintf("Tab pengerjaan ditinggalkan %d kali", metrics.TabLeaves)
		if metrics.TabHiddenSeconds > 0 {
			tab += fmt.Sprintf(" (total sekitar %d detik di luar tab)", int(math.Round(metrics.TabHiddenSeconds)))
		}
		sentences = append(sentences, tab+".")
	}
	if metrics.TabLeaveBeforePaste {
		sentences = append(sentences, "Tercatat keluar tab tepat sebelum menempel.")
	}
	if metrics.LongPauses > 0 {
		sentences = append(sentences, fmt.Sprintf("Tercatat %d jeda lebih dari satu menit.", metrics.LongPauses))
	}

	return strings.Join(sentences, " ")
}

// selectSummaryEvidence memilih butir evidence dari peristiwa penting pada
// event jawaban: tempel besar, lonjakan kecepatan, keluar tab sebelum tempel,
// dan jeda panjang. Butirnya dibangun dari data event yang sebenarnya supaya
// seq dan offset_ms selalu cocok dengan replay — bukan tebakan AI, karena AI
// hanya menerima metrik agregat tanpa daftar event.
func selectSummaryEvidence(events []model.ActivityEvent, metrics analytics.Metrics) ([]dto.TeacherSummaryEvidence, []int) {
	sorted := make([]model.ActivityEvent, len(events))
	copy(sorted, events)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Seq < sorted[j].Seq })

	items := make([]dto.TeacherSummaryEvidence, 0, 4)
	addItem := func(event model.ActivityEvent, label string) {
		items = append(items, dto.TeacherSummaryEvidence{
			Label:    label,
			Type:     event.Type,
			Seq:      event.Seq,
			OffsetMs: event.ClientOffsetMs,
		})
	}

	// Tempel besar: tiga tempelan dengan jumlah karakter paling besar.
	type pasteCandidate struct {
		event model.ActivityEvent
		chars int
	}
	pastes := make([]pasteCandidate, 0, 4)
	for _, event := range sorted {
		if _, ok := summaryPasteTypes[event.Type]; !ok {
			continue
		}
		if chars := analytics.PayloadChars(event); chars > 0 {
			pastes = append(pastes, pasteCandidate{event: event, chars: chars})
		}
	}
	sort.SliceStable(pastes, func(i, j int) bool { return pastes[i].chars > pastes[j].chars })
	pasteSizes := make([]int, 0, summaryMaxPasteEvidence)
	for i, candidate := range pastes {
		if i >= summaryMaxPasteEvidence {
			break
		}
		pasteSizes = append(pasteSizes, candidate.chars)
		addItem(candidate.event, fmt.Sprintf("Tempel besar (%d karakter)", candidate.chars))
	}

	// Keluar tab sebelum menempel: menunjuk event keluar tab yang mendahului
	// tempel dalam jendela waktu yang sama dengan metrik BE-15.
	for _, paste := range pastes {
		var leave *model.ActivityEvent
		for i := range sorted {
			event := &sorted[i]
			if _, ok := summaryLeaveTypes[event.Type]; !ok {
				continue
			}
			gap := paste.event.ClientOffsetMs - event.ClientOffsetMs
			if gap >= 0 && gap <= summaryLeaveBeforePasteMs {
				leave = event
				break
			}
		}
		if leave != nil {
			addItem(*leave, "Keluar tab sebelum menempel")
			break
		}
	}

	// Lonjakan kecepatan: segmen mengetik tercepat dibanding CPM keseluruhan.
	fastestOffset, fastestCPM := -1, 0.0
	var fastestEvent model.ActivityEvent
	previousOffset, hasPreviousType := 0, false
	for _, event := range sorted {
		if event.Type != "type" {
			continue
		}
		chars := analytics.PayloadChars(event)
		if hasPreviousType && chars > 0 {
			gap := event.ClientOffsetMs - previousOffset
			if gap > summaryTypingActiveGapMs {
				gap = summaryTypingActiveGapMs
			}
			if gap > 0 {
				localCPM := float64(chars) / (float64(gap) / 60000)
				if localCPM > fastestCPM {
					fastestCPM = localCPM
					fastestEvent = event
					fastestOffset = previousOffset
				}
			}
		}
		previousOffset = event.ClientOffsetMs
		hasPreviousType = true
	}
	if fastestOffset >= 0 && metrics.TypingCPM > 0 && fastestCPM >= metrics.TypingCPM*summarySpeedSpikeFactor {
		addItem(fastestEvent, fmt.Sprintf("Lonjakan kecepatan mengetik (sekitar %d CPM)", int(math.Round(fastestCPM))))
	}

	// Jeda panjang: menunjuk event sebelum jeda, yaitu titik terakhir aktif
	// sebelum diam lebih dari satu menit.
	for i := 1; i < len(sorted); i++ {
		if gap := sorted[i].ClientOffsetMs - sorted[i-1].ClientOffsetMs; gap > summaryLongPauseMs {
			addItem(sorted[i-1], fmt.Sprintf("Jeda panjang sekitar %s", humanizePause(gap)))
			break
		}
	}

	// Butir diurutkan kronologis supaya guru menelusuri kejadian dari awal.
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Seq != items[j].Seq {
			return items[i].Seq < items[j].Seq
		}
		return items[i].OffsetMs < items[j].OffsetMs
	})
	return items, pasteSizes
}

// humanizePause menuliskan lama jeda dalam menit yang wajar.
func humanizePause(gapMs int) string {
	minutes := int(math.Round(float64(gapMs) / 60000))
	if minutes < 1 {
		minutes = 1
	}
	return strconv.Itoa(minutes) + " menit"
}

// summaryResponse menyusun respons dari baris tersimpan.
func summaryResponse(row *model.AnalysisSummary, evidence []dto.TeacherSummaryEvidence) *dto.TeacherAnswerSummaryResponse {
	if evidence == nil {
		evidence = []dto.TeacherSummaryEvidence{}
	}
	return &dto.TeacherAnswerSummaryResponse{
		AnswerID:  row.AnswerID,
		Level:     row.Level,
		Summary:   row.Summary,
		Evidence:  evidence,
		Source:    row.Source,
		CreatedAt: row.CreatedAt,
	}
}

// decodeSummaryEvidence membaca JSON evidence tersimpan; JSON rusak dikembalikan
// sebagai daftar kosong, bukan 500.
func decodeSummaryEvidence(raw json.RawMessage) []dto.TeacherSummaryEvidence {
	items := make([]dto.TeacherSummaryEvidence, 0)
	if len(raw) == 0 {
		return items
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return []dto.TeacherSummaryEvidence{}
	}
	return items
}
