package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/pkg/crypt"
	"backend/internal/repository"
)

// Kunci baris SystemSetting yang dipakai BE-19.
const (
	settingKeyBaseURL      = "ai_base_url"
	settingKeyAPIKey       = "ai_api_key"
	settingKeyModels       = "ai_models"
	settingKeySimilarityHi = "similarity_high"
	settingKeySimilarityMe = "similarity_medium"
	settingKeyPasteHigh    = "paste_high"
	settingKeyPasteMedium  = "paste_medium"
)

// Nilai default ambang (brief §8.4) bila belum pernah diatur admin.
const (
	defaultSimilarityHigh   = 90
	defaultSimilarityMedium = 80
	defaultPasteHigh        = 70
	defaultPasteMedium      = 30
)

const (
	// settingsCacheTTL adalah lama isi settings ditahan di memori supaya
	// pemanggilan AI berikutnya tidak membaca tabel setiap kali.
	settingsCacheTTL = 60 * time.Second

	// testConnectionTimeout lebih pendek dari timeout panggilan biasa karena
	// uji koneksi hanya mengirim pesan kecil.
	testConnectionTimeout = 15 * time.Second

	// chatTimeout adalah batas waktu panggilan AI untuk fitur biasa (BE-23/24).
	chatTimeout = 60 * time.Second

	// jumlah model yang wajib diatur admin.
	requiredModelCount = 5
)

// Kesalahan domain Pengaturan Sistem (BE-19).
var (
	ErrSettingsURLInvalid          = errors.New("base URL harus alamat http/https yang sah")
	ErrSettingsModelListInvalid    = errors.New("daftar model harus tepat 5, tidak kosong, dan tidak ada yang dobel")
	ErrSettingsSimilarityInvalid   = errors.New("ambang kemiripan harus di antara 0 dan 100 dengan similarity_high lebih besar dari similarity_medium")
	ErrSettingsPasteInvalid        = errors.New("ambang tempel harus di antara 0 dan 100 dengan paste_high lebih besar dari paste_medium")
	ErrSettingsNotFound            = errors.New("pengaturan tidak ditemukan")
	ErrAISettingsNotConfigured     = errors.New("koneksi AI belum lengkap")
	ErrSettingsEncryptionFailed    = errors.New("gagal mengenkripsi API key")
)

// ChatFunc adalah tanda tangan pemanggilan AI (alias tipe di aigateway).
// Dipisah supaya service bisa diuji tanpa server sungguhan.
type ChatFunc = aigateway.ChatFunc

// SystemSettingService mengelola koneksi AI dan ambang default (BE-19).
type SystemSettingService interface {
	Get() (*dto.SystemSettingResponse, error)
	Update(adminUserID int64, req *dto.UpdateSystemSettingRequest) (*dto.SystemSettingResponse, error)
	TestConnection(override ...*dto.TestConnectionRequest) (*dto.SystemSettingTestResponse, string, error)
	// AIConfig mengembalikan koneksi AI terkini untuk gateway pemanggil AI.
	AIConfig() (aigateway.Config, error)
	// PasteDefaults mengembalikan ambang tempel default untuk tugas baru.
	PasteDefaults() (high, medium int, err error)
}

type systemSettingService struct {
	repo          repository.SystemSettingRepository
	encryptionKey string

	// chat dipakai untuk uji koneksi; bisa diganti saat test.
	chat ChatFunc

	mu          sync.Mutex
	cached      map[string]model.SystemSetting
	cachedUntil time.Time
}

// NewSystemSettingService membuat service pengaturan sistem.
func NewSystemSettingService(repo repository.SystemSettingRepository, encryptionKey string) SystemSettingService {
	return &systemSettingService{
		repo:          repo,
		encryptionKey: encryptionKey,
		chat:          aigateway.Chat,
	}
}

// Get membaca seluruh pengaturan dan menyusun respons tersamar. Bila belum
// pernah diatur, ambang dikembalikan dengan nilai default (90/80/70/30).
func (s *systemSettingService) Get() (*dto.SystemSettingResponse, error) {
	rows, err := s.load()
	if err != nil {
		return nil, err
	}
	return s.buildResponse(rows), nil
}

// Update menyimpan pengaturan baru. AiAPIKey kosong berarti kunci lama tidak
// diubah. Setelah tersimpan, cache isi settings dibuang agar gateway langsung
// memakai nilai terbaru.
func (s *systemSettingService) Update(adminUserID int64, req *dto.UpdateSystemSettingRequest) (*dto.SystemSettingResponse, error) {
	if err := validateSettings(req); err != nil {
		return nil, err
	}

	// updated_by memakai ID profil Admin, bukan ID akun User.
	var adminID *int64
	admin, err := s.repo.GetAdminByUserID(adminUserID)
	if err == nil && admin != nil {
		id := admin.ID
		adminID = &id
	}

	now := time.Now()
	rows, err := s.load()
	if err != nil {
		return nil, err
	}

	// API key baru disimpan terenkripsi; kalau kunci enkripsi kosong, nilai
	// disimpan apa adanya dan tetap tidak pernah dikembalikan utuh oleh API.
	if apiKey := strings.TrimSpace(req.AIAPIKey); apiKey != "" {
		stored := apiKey
		if s.encryptionKey != "" {
			encrypted, err := crypt.Encrypt(apiKey, s.encryptionKey)
			if err != nil {
				return nil, ErrSettingsEncryptionFailed
			}
			stored = encrypted
		}
		rows[settingKeyAPIKey] = model.SystemSetting{
			Key:       settingKeyAPIKey,
			Value:     stored,
			IsSecret:  true,
			UpdatedBy: adminID,
			UpdatedAt: now,
		}
	}

	rows[settingKeyBaseURL] = model.SystemSetting{
		Key: settingKeyBaseURL, Value: strings.TrimSpace(req.AIBaseURL),
		UpdatedBy: adminID, UpdatedAt: now,
	}
	rows[settingKeyModels] = model.SystemSetting{
		Key: settingKeyModels, Value: marshalModels(req.AIModels),
		UpdatedBy: adminID, UpdatedAt: now,
	}
	rows[settingKeySimilarityHi] = model.SystemSetting{
		Key: settingKeySimilarityHi, Value: strconv.Itoa(req.SimilarityHigh),
		UpdatedBy: adminID, UpdatedAt: now,
	}
	rows[settingKeySimilarityMe] = model.SystemSetting{
		Key: settingKeySimilarityMe, Value: strconv.Itoa(req.SimilarityMedium),
		UpdatedBy: adminID, UpdatedAt: now,
	}
	rows[settingKeyPasteHigh] = model.SystemSetting{
		Key: settingKeyPasteHigh, Value: strconv.Itoa(req.PasteHigh),
		UpdatedBy: adminID, UpdatedAt: now,
	}
	rows[settingKeyPasteMedium] = model.SystemSetting{
		Key: settingKeyPasteMedium, Value: strconv.Itoa(req.PasteMedium),
		UpdatedBy: adminID, UpdatedAt: now,
	}

	toSave := make([]model.SystemSetting, 0, len(rows))
	for _, row := range rows {
		toSave = append(toSave, row)
	}
	if err := s.repo.Save(toSave); err != nil {
		return nil, err
	}

	// Cache dibuang: pengaturan baru harus langsung terpakai.
	s.mu.Lock()
	s.cached = nil
	s.cachedUntil = time.Time{}
	s.mu.Unlock()

	// Respons disusun dari baris yang baru saja disimpan — tidak perlu
	// membaca tabel lagi dan cache tetap kosong untuk pembacaan berikutnya.
	return s.buildResponse(rows), nil
}

// TestConnection mengirim pesan kecil ke model pertama dan mengukur waktunya.
// Return kedua adalah kode error (AI_CONNECT_FAILED, AI_AUTH_FAILED,
// AI_TIMEOUT) untuk ditampilkan handler; string kosong berarti sukses. Saat
// gagal, respons tetap berisi ok=false dan latency_ms yang terukur.
// Parameter override opsional memungkinkan pengujian nilai dari form sebelum disimpan.
func (s *systemSettingService) TestConnection(override ...*dto.TestConnectionRequest) (*dto.SystemSettingTestResponse, string, error) {
	cfg, err := s.AIConfig()
	if err != nil && (len(override) == 0 || override[0] == nil) {
		return nil, "AI_NOT_CONFIGURED", ErrAISettingsNotConfigured
	}

	if len(override) > 0 && override[0] != nil {
		req := override[0]
		if strings.TrimSpace(req.AIBaseURL) != "" {
			if !isValidBaseURL(strings.TrimSpace(req.AIBaseURL)) {
				return nil, "URL_INVALID", ErrSettingsURLInvalid
			}
			cfg.BaseURL = strings.TrimSpace(req.AIBaseURL)
		}
		if strings.TrimSpace(req.AIAPIKey) != "" {
			cfg.APIKey = strings.TrimSpace(req.AIAPIKey)
		}
		if len(req.AIModels) > 0 {
			if err := validateModels(req.AIModels); err != nil {
				return nil, "MODEL_LIST_INVALID", err
			}
			cfg.Models = req.AIModels
		}
	}

	if !cfg.IsComplete() {
		return nil, "AI_NOT_CONFIGURED", ErrAISettingsNotConfigured
	}

	start := time.Now()
	modelUsed, _, chatErr := aigateway.ChatWithFallbackFn(cfg, s.chat, "Anda adalah pemeriksa koneksi.",
		"Balas satu kata: siap", testConnectionTimeout)
	latency := time.Since(start).Milliseconds()
	if chatErr != nil {
		code := codeForChatError(chatErr)
		return &dto.SystemSettingTestResponse{
			OK:        false,
			LatencyMS: latency,
			Message:   connectionFailureText(code, chatErr),
		}, code, chatErr
	}

	return &dto.SystemSettingTestResponse{
		OK:        true,
		LatencyMS: latency,
		Message:   fmt.Sprintf("Koneksi berhasil. Model %s menjawab dalam %d ms.", modelUsed, latency),
	}, "", nil
}

// AIConfig menyusun koneksi AI dari pengaturan tersimpan. API key yang
// tersimpan terenkripsi dibaca kembali di sini, tidak pernah keluar dari
// service kecuali ke gateway.
func (s *systemSettingService) AIConfig() (aigateway.Config, error) {
	rows, err := s.load()
	if err != nil {
		return aigateway.Config{}, err
	}

	cfg := aigateway.Config{
		BaseURL: rows[settingKeyBaseURL].Value,
		Models:  unmarshalModels(rows[settingKeyModels].Value),
	}

	apiKeyStored := rows[settingKeyAPIKey].Value
	if apiKeyStored != "" {
		plain, err := crypt.Decrypt(apiKeyStored, s.encryptionKey)
		if err != nil {
			return aigateway.Config{}, err
		}
		cfg.APIKey = plain
	}

	return cfg, nil
}

// PasteDefaults mengembalikan ambang tempel default untuk tugas baru.
func (s *systemSettingService) PasteDefaults() (high, medium int, err error) {
	rows, err := s.load()
	if err != nil {
		return defaultPasteHigh, defaultPasteMedium, err
	}
	return settingInt(rows, settingKeyPasteHigh, defaultPasteHigh),
		settingInt(rows, settingKeyPasteMedium, defaultPasteMedium), nil
}

// load membaca seluruh baris pengaturan dari database, memakai cache ± 60
// detik supaya tabel tidak dibaca setiap kali AI dipanggil. Map yang
// dikembalikan selalu salinan, bukan objek cache itu sendiri — pemanggil
// (mis. Update) boleh memutasinya tanpa mengubah cache dan tanpa balapan
// dengan pembaca lain.
func (s *systemSettingService) load() (map[string]model.SystemSetting, error) {
	s.mu.Lock()
	if s.cached != nil && time.Now().Before(s.cachedUntil) {
		rows := make(map[string]model.SystemSetting, len(s.cached))
		for key, row := range s.cached {
			rows[key] = row
		}
		s.mu.Unlock()
		return rows, nil
	}
	s.mu.Unlock()

	fetched, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	rows := make(map[string]model.SystemSetting, len(fetched))
	for _, row := range fetched {
		rows[row.Key] = row
	}

	s.mu.Lock()
	s.cached = rows
	s.cachedUntil = time.Now().Add(settingsCacheTTL)
	s.mu.Unlock()

	return rows, nil
}

// buildResponse menyusun respons GET/PUT. API key hanya berupa status dan
// bentuk tersamar; nilai aslinya tidak pernah ikut keluar.
func (s *systemSettingService) buildResponse(rows map[string]model.SystemSetting) *dto.SystemSettingResponse {
	resp := &dto.SystemSettingResponse{
		AIBaseURL:        rows[settingKeyBaseURL].Value,
		AIModels:         unmarshalModels(rows[settingKeyModels].Value),
		SimilarityHigh:   settingInt(rows, settingKeySimilarityHi, defaultSimilarityHigh),
		SimilarityMedium: settingInt(rows, settingKeySimilarityMe, defaultSimilarityMedium),
		PasteHigh:        settingInt(rows, settingKeyPasteHigh, defaultPasteHigh),
		PasteMedium:      settingInt(rows, settingKeyPasteMedium, defaultPasteMedium),
	}

	apiKeyStored := rows[settingKeyAPIKey].Value
	if apiKeyStored != "" {
		// Kunci hanya dilaporkan "ada" kalau masih bisa dibaca; kalau kunci
		// enkripsi berubah dan dekripsi gagal, kuncinya dianggap tidak
		// terpasang dan admin perlu memasang ulang.
		if plain, err := crypt.Decrypt(apiKeyStored, s.encryptionKey); err == nil {
			resp.AIAPIKeySet = true
			resp.AIAPIKeyMasked = maskAPIKey(plain)
		}
	}

	// updated_at dan updated_by_name diambil dari baris yang terakhir diubah.
	var latest model.SystemSetting
	for _, row := range rows {
		if latest.Key == "" || row.UpdatedAt.After(latest.UpdatedAt) {
			latest = row
		}
	}
	if latest.Key != "" {
		at := latest.UpdatedAt
		resp.UpdatedAt = &at
		if latest.UpdatedBy != nil {
			if admin, err := s.repo.GetAdminByID(*latest.UpdatedBy); err == nil {
				resp.UpdatedByName = admin.Name
			}
		}
	}

	return resp
}

// validateSettings memeriksa isi form Pengaturan Sistem sesuai daftar gagal.
func validateSettings(req *dto.UpdateSystemSettingRequest) error {
	baseURL := strings.TrimSpace(req.AIBaseURL)
	if baseURL == "" {
		return ErrSettingsURLInvalid
	}
	if !isValidBaseURL(baseURL) {
		return ErrSettingsURLInvalid
	}

	if err := validateModels(req.AIModels); err != nil {
		return err
	}

	if req.SimilarityHigh < 0 || req.SimilarityHigh > 100 ||
		req.SimilarityMedium < 0 || req.SimilarityMedium > 100 ||
		req.SimilarityHigh <= req.SimilarityMedium {
		return ErrSettingsSimilarityInvalid
	}

	if req.PasteHigh < 0 || req.PasteHigh > 100 ||
		req.PasteMedium < 0 || req.PasteMedium > 100 ||
		req.PasteHigh <= req.PasteMedium {
		return ErrSettingsPasteInvalid
	}

	return nil
}

// isValidBaseURL memastikan alamat punya scheme http/https dan host.
// Prefix saja tidak cukup: "http://" tanpa host lolos cek prefix tetapi
// selalu gagal saat dipakai memanggil penyedia.
func isValidBaseURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

// validateModels memastikan daftar model tepat 5 dan tidak ada yang dobel.
func validateModels(models []string) error {
	if len(models) != requiredModelCount {
		return ErrSettingsModelListInvalid
	}
	seen := make(map[string]struct{}, len(models))
	for _, model := range models {
		trimmed := strings.TrimSpace(model)
		if trimmed == "" {
			return ErrSettingsModelListInvalid
		}
		if _, duplicate := seen[trimmed]; duplicate {
			return ErrSettingsModelListInvalid
		}
		seen[trimmed] = struct{}{}
	}
	return nil
}

// marshalModels menyimpan daftar model sebagai JSON array dalam satu baris.
func marshalModels(models []string) string {
	trimmed := make([]string, 0, len(models))
	for _, model := range models {
		trimmed = append(trimmed, strings.TrimSpace(model))
	}
	data, err := json.Marshal(trimmed)
	if err != nil {
		return "[]"
	}
	return string(data)
}

// unmarshalModels membaca daftar model dari JSON array tersimpan.
func unmarshalModels(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var models []string
	if err := json.Unmarshal([]byte(raw), &models); err != nil {
		return []string{}
	}
	return models
}

// settingInt membaca kunci numerik; nilai tidak sah memakai default.
func settingInt(rows map[string]model.SystemSetting, key string, fallback int) int {
	value := strings.TrimSpace(rows[key].Value)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}

// maskAPIKey menyamarkan API key menjadi mis. sk-…f4c2. Kunci pendek cukup
// ditampilkan sebagai titik-titik agar bentuk aslinya tidak terbaca.
func maskAPIKey(apiKey string) string {
	trimmed := strings.TrimSpace(apiKey)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) < 8 {
		return strings.Repeat("•", len(runes))
	}
	return string(runes[:3]) + "…" + string(runes[len(runes)-4:])
}

// codeForChatError memetakan kesalahan gateway ke kode error API.
func codeForChatError(err error) string {
	switch {
	case errors.Is(err, aigateway.ErrAuthFailed):
		return "AI_AUTH_FAILED"
	case errors.Is(err, aigateway.ErrTimeout):
		return "AI_TIMEOUT"
	default:
		return "AI_CONNECT_FAILED"
	}
}

// connectionFailureText menerjemahkan kode ke pesan yang jelas tanpa
// membocorkan detail teknis (termasuk API key).
func connectionFailureText(code string, err error) string {
	switch code {
	case "AI_AUTH_FAILED":
		return "API key ditolak penyedia. Periksa kembali API key."
	case "AI_TIMEOUT":
		return "Penyedia tidak menjawab dalam batas waktu. Coba lagi nanti."
	default:
		if err != nil {
			errStr := err.Error()
			switch {
			case strings.Contains(errStr, "HTTP 404"):
				return "Server AI menjawab HTTP 404 (Not Found). Periksa kembali Base URL (pastikan menyertakan /v1 jika menggunakan 9Router)."
			case strings.Contains(errStr, "HTTP 400"):
				return fmt.Sprintf("Server AI menolak permintaan (HTTP 400): %s", extractDetail(errStr, "Periksa apakah nama model sesuai dengan yang didukung penyedia."))
			case strings.Contains(errStr, "HTTP 429"):
				return "Batas kuota/rate limit penyedia terlampaui (HTTP 429). Coba beberapa saat lagi atau periksa kuota penyedia."
			case strings.Contains(errStr, "HTTP 500") || strings.Contains(errStr, "HTTP 502") || strings.Contains(errStr, "HTTP 503"):
				return fmt.Sprintf("Server AI mengalami kendala internal: %s", extractDetail(errStr, "Periksa status server atau provider di penyedia AI."))
			case strings.Contains(errStr, "jawaban kosong") || strings.Contains(errStr, "format yang diharapkan"):
				return "Server AI menjawab tetapi format jawaban tidak sesuai standar OpenAI."
			}
		}
		return "Server AI tidak bisa dihubungi. Periksa base URL dan pastikan server AI aktif."
	}
}

func extractDetail(errStr, fallback string) string {
	idx := strings.Index(errStr, ": ")
	if idx != -1 && idx+2 < len(errStr) {
		detail := errStr[idx+2:]
		if nextIdx := strings.Index(detail, ": "); nextIdx != -1 && nextIdx+2 < len(detail) {
			detail = detail[nextIdx+2:]
		}
		trimmed := strings.TrimSpace(detail)
		if len(trimmed) > 0 && len(trimmed) <= 150 {
			return trimmed
		}
	}
	return fallback
}
