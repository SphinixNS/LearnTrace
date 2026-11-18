package router_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/pkg/aigateway"
	"backend/internal/pkg/jwt"
	"backend/internal/router"
	"github.com/gin-gonic/gin"
)

// settingsServiceStub adalah stub service.SystemSettingService untuk test
// route Pengaturan Sistem (BE-19).
type settingsServiceStub struct {
	called bool
}

func (s *settingsServiceStub) Get() (*dto.SystemSettingResponse, error) {
	s.called = true
	return &dto.SystemSettingResponse{
		AIModels:        []string{},
		SimilarityHigh:  90, SimilarityMedium: 80,
		PasteHigh: 70, PasteMedium: 30,
	}, nil
}

func (s *settingsServiceStub) Update(adminUserID int64, req *dto.UpdateSystemSettingRequest) (*dto.SystemSettingResponse, error) {
	s.called = true
	updatedAt := time.Now()
	return &dto.SystemSettingResponse{
		AIBaseURL: req.AIBaseURL, AIModels: req.AIModels,
		SimilarityHigh: req.SimilarityHigh, SimilarityMedium: req.SimilarityMedium,
		PasteHigh: req.PasteHigh, PasteMedium: req.PasteMedium,
		UpdatedAt: &updatedAt,
	}, nil
}

func (s *settingsServiceStub) TestConnection(override ...*dto.TestConnectionRequest) (*dto.SystemSettingTestResponse, string, error) {
	s.called = true
	return &dto.SystemSettingTestResponse{OK: true, LatencyMS: 100, Message: "Koneksi berhasil."}, "", nil
}

func (s *settingsServiceStub) AIConfig() (aigateway.Config, error) {
	return aigateway.Config{}, nil
}

func (s *settingsServiceStub) PasteDefaults() (high, medium int, err error) {
	return 70, 30, nil
}

func TestAdminSettingsRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const secret = "settings-test-secret"
	cfg := &config.Config{JWTSecret: secret, AllowedOrigins: "http://localhost:5173"}

	adminToken, err := jwt.GenerateToken(1, "admin@learntrace.test", "admin", "k-admin", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token admin: %v", err)
	}
	teacherToken, err := jwt.GenerateToken(2, "guru@learntrace.test", "teacher", "k-guru", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token guru: %v", err)
	}
	studentToken, err := jwt.GenerateToken(3, "siswa@learntrace.test", "student", "k-siswa", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token siswa: %v", err)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		body       string
		wantStatus int
		wantCalled bool
	}{
		{name: "get tanpa token", method: http.MethodGet, path: "/api/v1/admin/settings", wantStatus: http.StatusUnauthorized},
		{name: "put tanpa token", method: http.MethodPut, path: "/api/v1/admin/settings", wantStatus: http.StatusUnauthorized},
		{name: "uji koneksi tanpa token", method: http.MethodPost, path: "/api/v1/admin/settings/test-connection", wantStatus: http.StatusUnauthorized},
		{name: "get oleh guru ditolak", method: http.MethodGet, path: "/api/v1/admin/settings", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "put oleh guru ditolak", method: http.MethodPut, path: "/api/v1/admin/settings", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "uji koneksi oleh siswa ditolak", method: http.MethodPost, path: "/api/v1/admin/settings/test-connection", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "get oleh admin", method: http.MethodGet, path: "/api/v1/admin/settings", token: adminToken, wantStatus: http.StatusOK, wantCalled: true},
		{name: "put oleh admin", method: http.MethodPut, path: "/api/v1/admin/settings", token: adminToken,
			body: `{"ai_base_url":"https://ai.test/v1","ai_models":["m1","m2","m3","m4","m5"],"similarity_high":90,"similarity_medium":80,"paste_high":70,"paste_medium":30}`,
			wantStatus: http.StatusOK, wantCalled: true},
		{name: "uji koneksi oleh admin", method: http.MethodPost, path: "/api/v1/admin/settings/test-connection", token: adminToken, wantStatus: http.StatusOK, wantCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &settingsServiceStub{}
			settingsHandler := handler.NewAdminSettingsHandler(stub)
			r := router.NewWithAdminSettings(cfg, settingsHandler)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("HTTP %d, ingin %d: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if stub.called != tt.wantCalled {
				t.Fatalf("service dipanggil = %v, ingin %v", stub.called, tt.wantCalled)
			}
		})
	}
}
