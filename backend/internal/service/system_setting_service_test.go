package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/pkg/aigateway"
	"backend/internal/pkg/crypt"
	"backend/internal/repository"
)

// mockSystemSettingRepo menyimpan baris pengaturan di memori untuk test.
type mockSystemSettingRepo struct {
	rows     map[string]model.SystemSetting
	saved    []model.SystemSetting
	admin    *model.Admin
	adminErr error
	saveErr  error
}

func newMockSystemSettingRepo() *mockSystemSettingRepo {
	return &mockSystemSettingRepo{rows: map[string]model.SystemSetting{}}
}

func (m *mockSystemSettingRepo) GetAll() ([]model.SystemSetting, error) {
	out := make([]model.SystemSetting, 0, len(m.rows))
	for _, row := range m.rows {
		out = append(out, row)
	}
	return out, nil
}

func (m *mockSystemSettingRepo) Save(settings []model.SystemSetting) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.saved = append(m.saved, settings...)
	for _, row := range settings {
		m.rows[row.Key] = row
	}
	return nil
}

func (m *mockSystemSettingRepo) GetAdminByUserID(int64) (*model.Admin, error) {
	if m.adminErr != nil {
		return nil, m.adminErr
	}
	if m.admin == nil {
		return nil, repository.ErrAdminProfileNotFound
	}
	return m.admin, nil
}

func (m *mockSystemSettingRepo) GetAdminByID(int64) (*model.Admin, error) {
	return m.admin, nil
}

// newSettingsService membuat service + repo uji. encryptionKey kosong berarti
// API key disimpan apa adanya.
func newSettingsService(t *testing.T, repo repository.SystemSettingRepository, encryptionKey string, chat ChatFunc) *systemSettingService {
	t.Helper()
	service := NewSystemSettingService(repo, encryptionKey).(*systemSettingService)
	if chat != nil {
		service.chat = chat
	}
	return service
}

// defaultUpdateReq mengembalikan isi form Pengaturan Sistem yang sah.
func defaultUpdateReq() *dto.UpdateSystemSettingRequest {
	return &dto.UpdateSystemSettingRequest{
		AIBaseURL:        "https://openrouter.test/api/v1",
		AIModels:         []string{"m1", "m2", "m3", "m4", "m5"},
		SimilarityHigh:   90,
		SimilarityMedium: 80,
		PasteHigh:        70,
		PasteMedium:      30,
	}
}

func TestSystemSetting_GetDefaultsSaatBelumDiatur(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "kunci", nil)

	result, err := svc.Get()
	if err != nil {
		t.Fatalf("Get gagal: %v", err)
	}
	if result.AIBaseURL != "" || result.AIAPIKeySet || result.AIAPIKeyMasked != "" {
		t.Fatalf("koneksi AI harusnya kosong: %+v", result)
	}
	if len(result.AIModels) != 0 {
		t.Fatalf("daftar model harusnya kosong: %v", result.AIModels)
	}
	if result.SimilarityHigh != 90 || result.SimilarityMedium != 80 ||
		result.PasteHigh != 70 || result.PasteMedium != 30 {
		t.Fatalf("ambang default 90/80/70/30 tidak sesuai: %+v", result)
	}
	if result.UpdatedAt != nil {
		t.Fatalf("updated_at harusnya null saat belum pernah diatur")
	}
}

func TestSystemSetting_UpdateBerhasilDanMasked(t *testing.T) {
	repo := newMockSystemSettingRepo()
	repo.admin = &model.Admin{ID: 7, UserID: 3, Name: "Administrator"}
	svc := newSettingsService(t, repo, "", nil)

	req := defaultUpdateReq()
	req.AIAPIKey = "sk-abcdef1234567890"

	result, err := svc.Update(3, req)
	if err != nil {
		t.Fatalf("Update gagal: %v", err)
	}
	if result.AIBaseURL != req.AIBaseURL {
		t.Fatalf("base URL tidak tersimpan: %q", result.AIBaseURL)
	}
	if !result.AIAPIKeySet {
		t.Fatalf("ai_api_key_set harusnya true")
	}
	if result.AIAPIKeyMasked != "sk-…7890" {
		t.Fatalf("bentuk tersamar tidak sesuai: %q", result.AIAPIKeyMasked)
	}
	if strings.Contains(result.AIAPIKeyMasked, "abcdef1234567890") {
		t.Fatalf("kunci asli tidak boleh muncul: %q", result.AIAPIKeyMasked)
	}
	if result.UpdatedByName != "Administrator" {
		t.Fatalf("updated_by_name tidak sesuai: %q", result.UpdatedByName)
	}
	if result.UpdatedAt == nil {
		t.Fatalf("updated_at harusnya terisi")
	}
	stored := repo.rows[settingKeyAPIKey].Value
	if crypt.IsEncrypted(stored) {
		t.Fatalf("tanpa APP_ENCRYPTION_KEY, API key disimpan plaintext (tanpa awalan enc:v1:)")
	}
	if repo.rows[settingKeyAPIKey].IsSecret == false {
		t.Fatalf("baris ai_api_key harus is_secret")
	}
}

func TestSystemSetting_UpdateTanpaKeyTidakMengubahKey(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "kunci", nil)

	req := defaultUpdateReq()
	req.AIAPIKey = "sk-kunci-lama"
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update pertama gagal: %v", err)
	}
	storedAfterFirst := repo.rows[settingKeyAPIKey].Value

	req.AIAPIKey = "" // kosong = tidak diubah
	req.AIBaseURL = "https://lain.test/api/v1"
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update kedua gagal: %v", err)
	}

	if repo.rows[settingKeyAPIKey].Value != storedAfterFirst {
		t.Fatalf("API key tidak seharusnya berubah saat request kosong")
	}
	result, _ := svc.Get()
	if result.AIBaseURL != "https://lain.test/api/v1" {
		t.Fatalf("base URL baru tidak tersimpan: %q", result.AIBaseURL)
	}
}

func TestSystemSetting_APIKeyTerenkripsi(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "APP_ENCRYPTION_KEY-demo", nil)

	req := defaultUpdateReq()
	req.AIAPIKey = "sk-rahasia-benar"
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update gagal: %v", err)
	}

	stored := repo.rows[settingKeyAPIKey].Value
	if strings.Contains(stored, "sk-rahasia-benar") {
		t.Fatalf("API key harus tersimpan terenkripsi, bukan plaintext")
	}

	// Nilai tersimpan bisa dibaca kembali oleh service (untuk gateway).
	cfg, err := svc.AIConfig()
	if err != nil {
		t.Fatalf("AIConfig gagal: %v", err)
	}
	if cfg.APIKey != "sk-rahasia-benar" {
		t.Fatalf("API key tidak bisa dibaca kembali: %q", cfg.APIKey)
	}
	if cfg.BaseURL != req.AIBaseURL || len(cfg.Models) != 5 {
		t.Fatalf("konfigurasi AI tidak lengkap: %+v", cfg)
	}
}

func TestSystemSetting_ValidasiGagal(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "", nil)

	cases := []struct {
		name    string
		mutate  func(r *dto.UpdateSystemSettingRequest)
		wantErr error
		wantCode string
	}{
		{"base url kosong", func(r *dto.UpdateSystemSettingRequest) { r.AIBaseURL = "" }, ErrSettingsURLInvalid, "URL_INVALID"},
		{"base url bukan http", func(r *dto.UpdateSystemSettingRequest) { r.AIBaseURL = "ftp://x.test" }, ErrSettingsURLInvalid, "URL_INVALID"},
		{"base url tanpa host", func(r *dto.UpdateSystemSettingRequest) { r.AIBaseURL = "http://" }, ErrSettingsURLInvalid, "URL_INVALID"},
		{"base url scheme saja dengan path", func(r *dto.UpdateSystemSettingRequest) { r.AIBaseURL = "https:///api/v1" }, ErrSettingsURLInvalid, "URL_INVALID"},
		{"model bukan 5", func(r *dto.UpdateSystemSettingRequest) { r.AIModels = []string{"a", "b"} }, ErrSettingsModelListInvalid, "MODEL_LIST_INVALID"},
		{"model ada kosong", func(r *dto.UpdateSystemSettingRequest) {
			r.AIModels = []string{"a", "b", "c", "d", ""}
		}, ErrSettingsModelListInvalid, "MODEL_LIST_INVALID"},
		{"model dobel", func(r *dto.UpdateSystemSettingRequest) {
			r.AIModels = []string{"a", "b", "c", "d", "d"}
		}, ErrSettingsModelListInvalid, "MODEL_LIST_INVALID"},
		{"similarity terbalik", func(r *dto.UpdateSystemSettingRequest) { r.SimilarityHigh, r.SimilarityMedium = 70, 80 }, ErrSettingsSimilarityInvalid, "SIMILARITY_RANGE_INVALID"},
		{"similarity lebih dari 100", func(r *dto.UpdateSystemSettingRequest) { r.SimilarityHigh = 120 }, ErrSettingsSimilarityInvalid, "SIMILARITY_RANGE_INVALID"},
		{"paste terbalik", func(r *dto.UpdateSystemSettingRequest) { r.PasteHigh, r.PasteMedium = 20, 30 }, ErrSettingsPasteInvalid, "PASTE_RANGE_INVALID"},
	}
	for _, tc := range cases {
		req := defaultUpdateReq()
		tc.mutate(req)
		_, err := svc.Update(1, req)
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: harusnya %v, dapat %v", tc.name, tc.wantErr, err)
		}
	}
}

func TestSystemSetting_TestConnection(t *testing.T) {
	repo := newMockSystemSettingRepo()

	// Belum lengkap → AI_NOT_CONFIGURED.
	svcNotConfigured := newSettingsService(t, repo, "", nil)
	_, code, err := svcNotConfigured.TestConnection()
	if !errors.Is(err, ErrAISettingsNotConfigured) || code != "AI_NOT_CONFIGURED" {
		t.Fatalf("belum lengkap harusnya AI_NOT_CONFIGURED, dapat %v (%s)", err, code)
	}

	// Lengkap + chat sukses.
	svcOK := newSettingsService(t, repo, "", func(cfg aigateway.Config, model, system, user string, timeout time.Duration) (string, error) {
		if model != "m1" {
			t.Fatalf("uji koneksi harus memakai model pertama, dapat %q", model)
		}
		if timeout > 20*time.Second {
			t.Fatalf("uji koneksi harus memakai timeout pendek, dapat %v", timeout)
		}
		return "siap", nil
	})
	req := defaultUpdateReq()
	req.AIAPIKey = "sk-uji"
	if _, err := svcOK.Update(1, req); err != nil {
		t.Fatalf("Update gagal: %v", err)
	}
	result, code, err := svcOK.TestConnection()
	if err != nil || code != "" {
		t.Fatalf("uji koneksi harusnya sukses: %v (%s)", err, code)
	}
	if !result.OK || result.LatencyMS < 0 || result.Message == "" {
		t.Fatalf("hasil uji tidak sesuai: %+v", result)
	}

	// Key ditolak → AI_AUTH_FAILED, ok=false.
	svcAuth := newSettingsService(t, repo, "", func(cfg aigateway.Config, model, system, user string, timeout time.Duration) (string, error) {
		return "", aigateway.ErrAuthFailed
	})
	result, code, err = svcAuth.TestConnection()
	if err == nil || code != "AI_AUTH_FAILED" {
		t.Fatalf("harusnya AI_AUTH_FAILED, dapat %v (%s)", err, code)
	}
	if result.OK {
		t.Fatalf("ok harusnya false saat gagal")
	}
	if strings.Contains(result.Message, "sk-") {
		t.Fatalf("pesan gagal tidak boleh memuat API key")
	}

	// Timeout → AI_TIMEOUT.
	svcTimeout := newSettingsService(t, repo, "", func(cfg aigateway.Config, model, system, user string, timeout time.Duration) (string, error) {
		return "", aigateway.ErrTimeout
	})
	_, code, _ = svcTimeout.TestConnection()
	if code != "AI_TIMEOUT" {
		t.Fatalf("harusnya AI_TIMEOUT, dapat %s", code)
	}

	// Gagal terhubung → AI_CONNECT_FAILED.
	svcConnect := newSettingsService(t, repo, "", func(cfg aigateway.Config, model, system, user string, timeout time.Duration) (string, error) {
		return "", aigateway.ErrConnectFailed
	})
	_, code, _ = svcConnect.TestConnection()
	if code != "AI_CONNECT_FAILED" {
		t.Fatalf("harusnya AI_CONNECT_FAILED, dapat %s", code)
	}
}


func TestSystemSetting_TestConnectionWithOverride(t *testing.T) {
	repo := newMockSystemSettingRepo()
	var usedURL, usedKey, usedModel string
	svc := newSettingsService(t, repo, "", func(cfg aigateway.Config, model, system, user string, timeout time.Duration) (string, error) {
		usedURL = cfg.BaseURL
		usedKey = cfg.APIKey
		usedModel = model
		return "siap", nil
	})

	override := &dto.TestConnectionRequest{
		AIBaseURL: "https://router.local/v1",
		AIAPIKey:  "sk-override-123",
		AIModels:  []string{"mod1", "mod2", "mod3", "mod4", "mod5"},
	}
	res, code, err := svc.TestConnection(override)
	if err != nil || code != "" || !res.OK {
		t.Fatalf("test connection dengan override gagal: %v (%s)", err, code)
	}
	if usedURL != "https://router.local/v1" || usedKey != "sk-override-123" || usedModel != "mod1" {
		t.Fatalf("nilai override tidak dipakai dengan benar: url=%s key=%s model=%s", usedURL, usedKey, usedModel)
	}

	badURL := &dto.TestConnectionRequest{
		AIBaseURL: "invalid-url",
		AIAPIKey:  "sk-123",
		AIModels:  []string{"m1", "m2", "m3", "m4", "m5"},
	}
	_, code, err = svc.TestConnection(badURL)
	if !errors.Is(err, ErrSettingsURLInvalid) || code != "URL_INVALID" {
		t.Fatalf("URL tidak valid harusnya URL_INVALID, dapat %v (%s)", err, code)
	}

	badModels := &dto.TestConnectionRequest{
		AIBaseURL: "https://router.local/v1",
		AIAPIKey:  "sk-123",
		AIModels:  []string{"m1", "m2"},
	}
	_, code, err = svc.TestConnection(badModels)
	if !errors.Is(err, ErrSettingsModelListInvalid) || code != "MODEL_LIST_INVALID" {
		t.Fatalf("model < 5 harusnya MODEL_LIST_INVALID, dapat %v (%s)", err, code)
	}
}

// TestSystemSetting_UpdateGagalTidakMengubahCache membuktikan mutasi rows
// di Update tidak menyentuh isi cache: kalau Save gagal, pembacaan berikut
// masih menampilkan nilai lama (dan tidak ada balapan baca-tulis map).
func TestSystemSetting_UpdateGagalTidakMengubahCache(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "", nil)

	first := defaultUpdateReq()
	first.AIBaseURL = "https://lama.test/api/v1"
	if _, err := svc.Update(1, first); err != nil {
		t.Fatalf("Update pertama gagal: %v", err)
	}

	// Isi ulang cache lewat Get, lalu coba simpan yang gagal di repository.
	if _, err := svc.Get(); err != nil {
		t.Fatalf("Get gagal: %v", err)
	}
	repo.saveErr = errors.New("database sesaat mati")
	second := defaultUpdateReq()
	second.AIBaseURL = "https://baru.test/api/v1"
	if _, err := svc.Update(1, second); err == nil {
		t.Fatalf("Update kedua harusnya gagal karena Save error")
	}
	repo.saveErr = nil

	result, err := svc.Get()
	if err != nil {
		t.Fatalf("Get setelah gagal simpan: %v", err)
	}
	if result.AIBaseURL != "https://lama.test/api/v1" {
		t.Fatalf("cache menyimpan nilai yang tidak pernah tersimpan: %q", result.AIBaseURL)
	}
}

func TestSystemSetting_CacheDibuangSaatUpdate(t *testing.T) {
	repo := newMockSystemSettingRepo()
	readCount := 0
	wrapped := &countingRepo{inner: repo, onGetAll: func() { readCount++ }}
	svc := newSettingsService(t, wrapped, "", nil)

	// Pembacaan pertama mengisi cache.
	if _, err := svc.Get(); err != nil {
		t.Fatalf("Get gagal: %v", err)
	}
	first := readCount

	// Pembacaan kedua dalam jangka cache tidak membaca tabel lagi.
	if _, err := svc.Get(); err != nil {
		t.Fatalf("Get kedua gagal: %v", err)
	}
	if readCount != first {
		t.Fatalf("cache harus dipakai: readCount naik dari %d ke %d", first, readCount)
	}

	// Update membuang cache: pembacaan berikutnya membaca tabel lagi.
	req := defaultUpdateReq()
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update gagal: %v", err)
	}
	afterUpdate := readCount
	if _, err := svc.Get(); err != nil {
		t.Fatalf("Get setelah update gagal: %v", err)
	}
	if readCount == afterUpdate {
		t.Fatalf("cache harus dibuang setelah update")
	}
}

func TestSystemSetting_PasteDefaults(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "", nil)

	// Belum diatur → default.
	high, medium, err := svc.PasteDefaults()
	if err != nil {
		t.Fatalf("PasteDefaults gagal: %v", err)
	}
	if high != 70 || medium != 30 {
		t.Fatalf("default 70/30 tidak sesuai: %v/%v", high, medium)
	}

	// Setelah admin mengatur, nilainya dipakai.
	req := defaultUpdateReq()
	req.PasteHigh, req.PasteMedium = 60, 25
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update gagal: %v", err)
	}
	high, medium, _ = svc.PasteDefaults()
	if high != 60 || medium != 25 {
		t.Fatalf("ambang tersimpan tidak terbaca: %v/%v", high, medium)
	}
}

func TestSystemSetting_DecryptGagalSaatKunciBerubah(t *testing.T) {
	repo := newMockSystemSettingRepo()
	svc := newSettingsService(t, repo, "kunci-lama", nil)

	req := defaultUpdateReq()
	req.AIAPIKey = "sk-rahasia"
	if _, err := svc.Update(1, req); err != nil {
		t.Fatalf("Update gagal: %v", err)
	}

	// Kunci enkripsi berubah → pembacaan gagal, bukan membocorkan nilai.
	svcNew := newSettingsService(t, repo, "kunci-baru", nil)
	_, err := svcNew.AIConfig()
	if err == nil {
		t.Fatalf("AIConfig dengan kunci berbeda harusnya gagal")
	}
	if strings.Contains(err.Error(), "sk-rahasia") {
		t.Fatalf("pesan error tidak boleh memuat API key: %v", err)
	}

	result, _ := svcNew.Get()
	if result.AIAPIKeySet {
		t.Fatalf("kunci yang tidak bisa dibaca harusnya tidak dilaporkan ada")
	}
}

// countingRepo menghitung pemanggilan GetAll untuk test cache.
type countingRepo struct {
	inner   repository.SystemSettingRepository
	onGetAll func()
}

func (c *countingRepo) GetAll() ([]model.SystemSetting, error) {
	c.onGetAll()
	return c.inner.GetAll()
}

func (c *countingRepo) Save(settings []model.SystemSetting) error {
	return c.inner.Save(settings)
}

func (c *countingRepo) GetAdminByUserID(userID int64) (*model.Admin, error) {
	return c.inner.GetAdminByUserID(userID)
}

func (c *countingRepo) GetAdminByID(id int64) (*model.Admin, error) {
	return c.inner.GetAdminByID(id)
}
