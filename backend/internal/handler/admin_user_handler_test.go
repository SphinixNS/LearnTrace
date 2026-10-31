package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// mockAdminUserRepoForHandler adalah repository palsu (tanpa database asli).
// Setiap kali method baru ditambahkan ke AdminUserRepository, tambahkan juga di sini.
type mockAdminUserRepoForHandler struct {
	classes  []model.Class
	subjects []model.Subject
	err      error
}

func (m *mockAdminUserRepoForHandler) ListClasses() ([]model.Class, error) {
	return m.classes, m.err
}

func (m *mockAdminUserRepoForHandler) ListSubjects() ([]model.Subject, error) {
	return m.subjects, m.err
}

// setupAdminUserHandlerTest memasang handler pada router kosong.
// Middleware auth/role tidak ikut dipasang; pengecekannya dites lewat Bruno.
func setupAdminUserHandlerTest(repo *mockAdminUserRepoForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	adminUserService := service.NewAdminUserService(repo)
	adminUserHandler := handler.NewAdminUserHandler(adminUserService)

	r := gin.New()
	r.GET("/api/v1/admin/user-options", adminUserHandler.UserOptions)
	return r
}

func TestAdminUserHandler_UserOptions_Success(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		classes: []model.Class{
			{ID: 1, Name: "XI RPL 1"},
			{ID: 2, Name: "XI RPL 2"},
		},
		subjects: []model.Subject{
			{ID: 1, Name: "Basis Data"},
		},
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                        `json:"success"`
		Data    service.UserOptionsResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if len(resp.Data.Classes) != 2 {
		t.Fatalf("Ekspektasi 2 kelas, didapat %d", len(resp.Data.Classes))
	}
	if resp.Data.Classes[0].ID != 1 || resp.Data.Classes[0].Name != "XI RPL 1" {
		t.Errorf("Data kelas pertama tidak sesuai: %+v", resp.Data.Classes[0])
	}
	if len(resp.Data.Subjects) != 1 || resp.Data.Subjects[0].Name != "Basis Data" {
		t.Errorf("Data mapel tidak sesuai: %+v", resp.Data.Subjects)
	}
}

func TestAdminUserHandler_UserOptions_EmptyReturnsEmptyArrays(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d", w.Code)
	}

	var resp struct {
		Data service.UserOptionsResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	// Harus [] (array kosong), bukan null, supaya frontend tidak error saat .map()
	if resp.Data.Classes == nil || resp.Data.Subjects == nil {
		t.Errorf("Ekspektasi array kosong, bukan null. Body: %s", w.Body.String())
	}
}

func TestAdminUserHandler_UserOptions_DatabaseError(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		err: errors.New("koneksi database putus"),
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Ekspektasi HTTP 500, didapat %d", w.Code)
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Success {
		t.Errorf("Ekspektasi success=false")
	}
	if resp.Error != "INTERNAL_SERVER_ERROR" {
		t.Errorf("Ekspektasi error code INTERNAL_SERVER_ERROR, didapat %v", resp.Error)
	}
}
