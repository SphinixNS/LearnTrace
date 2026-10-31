package middleware_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/middleware"
	"backend/internal/pkg/jwt"
	"backend/internal/response"
	"backend/internal/router"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupTestRouter() (*gin.Engine, *config.Config) {
	cfg := &config.Config{
		JWTSecret:      "test-jwt-secret-xyz",
		AllowedOrigins: "http://localhost:5173,http://localhost:3000",
	}
	return router.New(cfg, nil), cfg
}

func TestCORS_PreflightOptions(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodOptions, "/api/v1/ping", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Ekspektasi status 204 No Content untuk OPTIONS preflight, didapat %d", w.Code)
	}
	if origin := w.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:5173" {
		t.Errorf("Ekspektasi Access-Control-Allow-Origin 'http://localhost:5173', didapat '%s'", origin)
	}
	if methods := w.Header().Get("Access-Control-Allow-Methods"); methods == "" {
		t.Error("Header Access-Control-Allow-Methods harus ada")
	}
}

func TestCORS_AllowedOrigin(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi status 200, didapat %d", w.Code)
	}
	if origin := w.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:5173" {
		t.Errorf("Ekspektasi Access-Control-Allow-Origin 'http://localhost:5173', didapat '%s'", origin)
	}
}

func TestAuth_MissingToken(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/profile", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi status 401 Unauthorized, didapat %d", w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response JSON: %v", err)
	}

	if resp.Success != false {
		t.Errorf("Ekspektasi success false, didapat %v", resp.Success)
	}
	if resp.Message == "" {
		t.Error("Ekspektasi message tidak kosong")
	}
	if resp.Error == nil {
		t.Error("Ekspektasi error field tidak nil")
	}
}

func TestAuth_InvalidToken(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/profile", nil)
	req.Header.Set("Authorization", "Bearer token-palsu-sembarangan")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi status 401 Unauthorized, didapat %d", w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response JSON: %v", err)
	}
	if resp.Success != false || resp.Error == nil {
		t.Errorf("Format error tidak sesuai standar: %+v", resp)
	}
}

func TestAuth_ExpiredToken(t *testing.T) {
	r, cfg := setupTestRouter()

	// Token kedaluwarsa
	expiredToken, _ := jwt.GenerateToken(1, "siswa@test.com", "student", "session", cfg.JWTSecret, -1*time.Hour)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/protected/profile", nil)
	req.Header.Set("Authorization", "Bearer "+expiredToken)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi status 401 Unauthorized, didapat %d", w.Code)
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "TOKEN_EXPIRED" {
		t.Errorf("Ekspektasi error code TOKEN_EXPIRED, didapat %v", resp.Error)
	}
}

func TestRole_Authorization(t *testing.T) {
	r, cfg := setupTestRouter()

	adminToken, _ := jwt.GenerateToken(1, "admin@test.com", "admin", "session", cfg.JWTSecret, 1*time.Hour)
	teacherToken, _ := jwt.GenerateToken(2, "guru@test.com", "teacher", "session", cfg.JWTSecret, 1*time.Hour)
	studentToken, _ := jwt.GenerateToken(3, "siswa@test.com", "student", "session", cfg.JWTSecret, 1*time.Hour)

	tests := []struct {
		name         string
		url          string
		token        string
		expectedCode int
	}{
		// Admin
		{"Admin akses Admin Dashboard", "/api/v1/protected/admin/dashboard", adminToken, http.StatusOK},
		{"Admin akses Teacher Dashboard (ditolak)", "/api/v1/protected/teacher/dashboard", adminToken, http.StatusForbidden},
		{"Admin akses Student Dashboard (khusus siswa)", "/api/v1/protected/student/dashboard", adminToken, http.StatusForbidden},

		// Teacher
		{"Teacher akses Teacher Dashboard", "/api/v1/protected/teacher/dashboard", teacherToken, http.StatusOK},
		{"Teacher akses Admin Dashboard", "/api/v1/protected/admin/dashboard", teacherToken, http.StatusForbidden},
		{"Teacher akses Student Dashboard", "/api/v1/protected/student/dashboard", teacherToken, http.StatusForbidden},

		// Student
		{"Student akses Student Dashboard", "/api/v1/protected/student/dashboard", studentToken, http.StatusOK},
		{"Student akses Teacher Dashboard", "/api/v1/protected/teacher/dashboard", studentToken, http.StatusForbidden},
		{"Student akses Admin Dashboard", "/api/v1/protected/admin/dashboard", studentToken, http.StatusForbidden},

		// Akses umum
		{"Student akses Profile", "/api/v1/protected/profile", studentToken, http.StatusOK},
		{"Teacher akses Profile", "/api/v1/protected/profile", teacherToken, http.StatusOK},
		{"Admin akses Profile", "/api/v1/protected/profile", adminToken, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, tt.url, nil)
			req.Header.Set("Authorization", "Bearer "+tt.token)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			if w.Code != tt.expectedCode {
				t.Errorf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.expectedCode, w.Code, w.Body.String())
			}

			// Validasi keseragaman struktur JSON
			var resp response.Response
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("Gagal unmarshal response JSON: %v", err)
			}

			if tt.expectedCode == http.StatusOK {
				if !resp.Success {
					t.Errorf("Respons sukses harus memiliki success=true")
				}
			} else {
				if resp.Success {
					t.Errorf("Respons gagal harus memiliki success=false")
				}
				if resp.Message == "" {
					t.Errorf("Respons gagal harus menyertakan message")
				}
			}
		})
	}
}

func TestAuth_ActiveAccountCheck(t *testing.T) {
	const secret = "test-jwt-secret-xyz"
	const passwordHash = "bcrypt-hash-aktif"

	app := gin.New()
	app.Use(middleware.Authenticate(secret, func(userID int64) (bool, string, error) {
		switch userID {
		case 2:
			return false, passwordHash, nil
		case 3:
			return false, "", errors.New("koneksi database putus")
		default:
			return true, passwordHash, nil
		}
	}))
	app.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	tests := []struct {
		name       string
		userID     int64
		wantStatus int
		wantError  string
	}{
		{"akun aktif", 1, http.StatusOK, ""},
		{"akun nonaktif", 2, http.StatusForbidden, "ACCOUNT_INACTIVE"},
		{"gagal cek database", 3, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, _ := jwt.GenerateToken(tt.userID, "user@test.com", "student", jwt.PasswordFingerprint(passwordHash), secret, time.Hour)
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			app.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			if tt.wantError != "" {
				var resp response.Response
				_ = json.Unmarshal(w.Body.Bytes(), &resp)
				if resp.Error != tt.wantError {
					t.Errorf("Ekspektasi error %s, didapat %v", tt.wantError, resp.Error)
				}
			}
		})
	}
}

func TestAuth_SessionRevokedAfterPasswordChange(t *testing.T) {
	const secret = "test-jwt-secret-revoke"
	const currentHash = "bcrypt-hash-baru"

	app := gin.New()
	app.Use(middleware.Authenticate(secret, func(userID int64) (bool, string, error) {
		return true, currentHash, nil
	}))
	app.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	tests := []struct {
		name       string
		sessionKey string
		wantStatus int
		wantError  string
	}{
		{"token dengan password lama", jwt.PasswordFingerprint("bcrypt-hash-lama"), http.StatusUnauthorized, "SESSION_REVOKED"},
		{"token lama tanpa session_key", "", http.StatusUnauthorized, "SESSION_REVOKED"},
		{"token dengan password terbaru", jwt.PasswordFingerprint(currentHash), http.StatusOK, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, _ := jwt.GenerateToken(1, "user@test.com", "student", tt.sessionKey, secret, time.Hour)
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			app.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}
			if tt.wantError != "" {
				var resp response.Response
				_ = json.Unmarshal(w.Body.Bytes(), &resp)
				if resp.Error != tt.wantError {
					t.Errorf("Ekspektasi error %s, didapat %v", tt.wantError, resp.Error)
				}
			}
		})
	}
}

func TestRole_MissingRoleContext(t *testing.T) {
	app := gin.New()
	app.GET("/test-role", middleware.RequireRoles("admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req, _ := http.NewRequest(http.MethodGet, "/test-role", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Ekspektasi HTTP 401 jika context role tidak ada, didapat %d", w.Code)
	}
}

func TestUniformError_NotFound(t *testing.T) {
	r, _ := setupTestRouter()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/rute-yang-tidak-ada", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Ekspektasi status 404, didapat %d", w.Code)
	}

	var resp response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal JSON 404: %v", err)
	}

	if resp.Success != false || resp.Message == "" {
		t.Errorf("Format 404 tidak sesuai keseragaman standar error: %+v", resp)
	}
}
