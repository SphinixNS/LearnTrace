package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/pkg/aigateway"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockAdminSettingsService struct {
	getRes    *dto.SystemSettingResponse
	getErr    error
	updateRes *dto.SystemSettingResponse
	updateErr error
	testRes   *dto.SystemSettingTestResponse
	testCode  string
	testErr   error

	updateUserID   int64
	updateCalled   bool
	testCalled     bool
}

func (m *mockAdminSettingsService) Get() (*dto.SystemSettingResponse, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.getRes, nil
}

func (m *mockAdminSettingsService) Update(adminUserID int64, req *dto.UpdateSystemSettingRequest) (*dto.SystemSettingResponse, error) {
	m.updateCalled = true
	m.updateUserID = adminUserID
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	return m.updateRes, nil
}

func (m *mockAdminSettingsService) TestConnection(override ...*dto.TestConnectionRequest) (*dto.SystemSettingTestResponse, string, error) {
	m.testCalled = true
	return m.testRes, m.testCode, m.testErr
}

func (m *mockAdminSettingsService) AIConfig() (aigateway.Config, error) {
	return aigateway.Config{}, nil
}
func (m *mockAdminSettingsService) PasteDefaults() (high, medium int, err error) {
	return 70, 30, nil
}

func newSettingsRouter(svc service.SystemSettingService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		// Simulasi middleware Authenticate yang sudah mengisi identitas admin.
		c.Set(middleware.ContextUserID, int64(7))
		c.Next()
	})
	h := handler.NewAdminSettingsHandler(svc)
	r.GET("/api/v1/admin/settings", h.GetSettings)
	r.PUT("/api/v1/admin/settings", h.UpdateSettings)
	r.POST("/api/v1/admin/settings/test-connection", h.TestConnection)
	return r
}

func doSettingsRequest(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAdminSettingsHandler_GetSuccess(t *testing.T) {
	svc := &mockAdminSettingsService{
		getRes: &dto.SystemSettingResponse{
			AIBaseURL:      "https://ai.test/v1",
			AIAPIKeySet:    true,
			AIAPIKeyMasked: "sk-…f4c2",
			AIModels:       []string{"m1", "m2", "m3", "m4", "m5"},
			SimilarityHigh: 90, SimilarityMedium: 80, PasteHigh: 70, PasteMedium: 30,
		},
	}
	r := newSettingsRouter(svc)

	rec := doSettingsRequest(r, http.MethodGet, "/api/v1/admin/settings", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}

	var res response.Response
	json.Unmarshal(rec.Body.Bytes(), &res)
	if !res.Success {
		t.Fatalf("respons harus sukses: %s", rec.Body.String())
	}

	data := res.Data.(map[string]any)
	if data["ai_api_key_masked"] != "sk-…f4c2" {
		t.Fatalf("masked key tidak sesuai: %v", data["ai_api_key_masked"])
	}
	if _, hasRaw := data["ai_api_key"]; hasRaw {
		t.Fatalf("API key asli tidak boleh ada di respons")
	}
}

func TestAdminSettingsHandler_UpdateSuccess(t *testing.T) {
	updatedAt := time.Date(2026, 11, 11, 8, 0, 0, 0, time.UTC)
	svc := &mockAdminSettingsService{
		updateRes: &dto.SystemSettingResponse{
			AIBaseURL:      "https://ai.test/v1",
			AIAPIKeySet:    true,
			AIAPIKeyMasked: "sk-…f4c2",
			AIModels:       []string{"m1", "m2", "m3", "m4", "m5"},
			UpdatedAt:      &updatedAt,
		},
	}
	r := newSettingsRouter(svc)

	body := map[string]any{
		"ai_base_url":       "https://ai.test/v1",
		"ai_api_key":        "sk-baru",
		"ai_models":         []string{"m1", "m2", "m3", "m4", "m5"},
		"similarity_high":   90,
		"similarity_medium": 80,
		"paste_high":        70,
		"paste_medium":      30,
	}
	rec := doSettingsRequest(r, http.MethodPut, "/api/v1/admin/settings", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if !svc.updateCalled {
		t.Fatalf("service Update harus dipanggil")
	}
	if svc.updateUserID != 7 {
		t.Fatalf("userID admin tidak diteruskan: %d", svc.updateUserID)
	}
}

func TestAdminSettingsHandler_UpdateValidationErrors(t *testing.T) {
	cases := []struct {
		name      string
		updateErr error
		wantCode  string
		wantHTTP  int
	}{
		{"URL_INVALID", service.ErrSettingsURLInvalid, "URL_INVALID", http.StatusBadRequest},
		{"MODEL_LIST_INVALID", service.ErrSettingsModelListInvalid, "MODEL_LIST_INVALID", http.StatusBadRequest},
		{"SIMILARITY_RANGE_INVALID", service.ErrSettingsSimilarityInvalid, "SIMILARITY_RANGE_INVALID", http.StatusBadRequest},
		{"PASTE_RANGE_INVALID", service.ErrSettingsPasteInvalid, "PASTE_RANGE_INVALID", http.StatusBadRequest},
	}
	for _, tc := range cases {
		r := newSettingsRouter(&mockAdminSettingsService{updateErr: tc.updateErr})
		rec := doSettingsRequest(r, http.MethodPut, "/api/v1/admin/settings", map[string]any{})
		if rec.Code != tc.wantHTTP {
			t.Fatalf("%s: HTTP %d, ingin %d", tc.name, rec.Code, tc.wantHTTP)
		}
		if !containsCode(rec.Body.String(), tc.wantCode) {
			t.Fatalf("%s: kode %s tidak ada di respons: %s", tc.name, tc.wantCode, rec.Body.String())
		}
	}
}

func TestAdminSettingsHandler_TestConnectionNotConfigured(t *testing.T) {
	r := newSettingsRouter(&mockAdminSettingsService{testErr: service.ErrAISettingsNotConfigured, testCode: "AI_NOT_CONFIGURED"})
	rec := doSettingsRequest(r, http.MethodPost, "/api/v1/admin/settings/test-connection", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if !containsCode(rec.Body.String(), "AI_NOT_CONFIGURED") {
		t.Fatalf("kode AI_NOT_CONFIGURED tidak ada: %s", rec.Body.String())
	}
}

func TestAdminSettingsHandler_TestConnectionFailureKeepsLatency(t *testing.T) {
	svc := &mockAdminSettingsService{
		testErr:  errors.New("gagal"),
		testCode: "AI_AUTH_FAILED",
		testRes: &dto.SystemSettingTestResponse{
			OK:        false,
			LatencyMS: 42,
			Message:   "API key ditolak penyedia. Periksa kembali API key.",
		},
	}
	r := newSettingsRouter(svc)

	rec := doSettingsRequest(r, http.MethodPost, "/api/v1/admin/settings/test-connection", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("kegagalan koneksi tetap HTTP 200 agar ok/latency/message lengkap, dapat %d", rec.Code)
	}

	var res response.Response
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Success {
		t.Fatalf("kegagalan harusnya success=false")
	}
	if res.Error != "AI_AUTH_FAILED" {
		t.Fatalf("kode error tidak sesuai: %v", res.Error)
	}
	data := res.Data.(map[string]any)
	if data["ok"] != false || data["latency_ms"] != float64(42) {
		t.Fatalf("hasil uji tidak sesuai: %v", data)
	}
}

func TestAdminSettingsHandler_TestConnectionSuccess(t *testing.T) {
	svc := &mockAdminSettingsService{
		testRes: &dto.SystemSettingTestResponse{
			OK:        true,
			LatencyMS: 120,
			Message:   "Koneksi berhasil. Model m1 menjawab dalam 120 ms.",
		},
	}
	r := newSettingsRouter(svc)

	rec := doSettingsRequest(r, http.MethodPost, "/api/v1/admin/settings/test-connection", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}

	var res response.Response
	json.Unmarshal(rec.Body.Bytes(), &res)
	if !res.Success {
		t.Fatalf("respons harus sukses: %s", rec.Body.String())
	}
	data := res.Data.(map[string]any)
	if data["ok"] != true {
		t.Fatalf("ok harusnya true: %v", data)
	}
}

func TestAdminSettingsHandler_TestConnectionWithOverride(t *testing.T) {
	svc := &mockAdminSettingsService{
		testRes: &dto.SystemSettingTestResponse{
			OK:        true,
			LatencyMS: 85,
			Message:   "Koneksi berhasil. Model m1 menjawab dalam 85 ms.",
		},
	}
	r := newSettingsRouter(svc)

	body := dto.TestConnectionRequest{
		AIBaseURL: "https://router.local/v1",
		AIAPIKey:  "sk-test",
		AIModels:  []string{"m1", "m2", "m3", "m4", "m5"},
	}
	rec := doSettingsRequest(r, http.MethodPost, "/api/v1/admin/settings/test-connection", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if !svc.testCalled {
		t.Fatalf("test connection service harus dipanggil")
	}
}