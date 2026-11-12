package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/audit"
	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type recordingAuditWriter struct {
	entries []audit.Entry
}

func (w *recordingAuditWriter) Write(entry audit.Entry) error {
	w.entries = append(w.entries, entry)
	return nil
}

func TestAuthHandler_LoginFailedWritesAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockUserRepoForHandler{users: make(map[string]*model.User)}
	authService := service.NewAuthService(repo, "test-secret", time.Hour)
	writer := &recordingAuditWriter{}
	authHandler := handler.NewAuthHandler(authService, writer)

	r := gin.New()
	r.POST("/api/v1/auth/login", authHandler.Login)

	body, _ := json.Marshal(service.LoginRequest{Email: "Tidak@Example.com", Password: "salah"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, ingin 401. Body: %s", w.Code, w.Body.String())
	}
	if len(writer.entries) != 1 {
		t.Fatalf("jumlah entri audit = %d, ingin 1", len(writer.entries))
	}
	entry := writer.entries[0]
	if entry.Action != audit.ActionLoginFailed {
		t.Errorf("action = %q", entry.Action)
	}
	if entry.ActorUserID != nil {
		t.Errorf("actor_user_id = %v, ingin null", entry.ActorUserID)
	}
	if entry.Detail["email"] != "tidak@example.com" {
		t.Errorf("detail email = %v", entry.Detail["email"])
	}
	if entry.Detail["password"] != nil {
		t.Error("detail tidak boleh berisi password")
	}
}

func TestAuthHandler_LoginSuccessWritesAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockUserRepoForHandler{users: make(map[string]*model.User)}
	pass := "Guru123!"
	repo.users["guru@learntrace.test"] = &model.User{
		ID:           2,
		Email:        "guru@learntrace.test",
		PasswordHash: hashPassword(t, pass),
		Role:         "teacher",
		IsActive:     true,
		Teacher:      &model.Teacher{Name: "Budi Santoso"},
	}
	authService := service.NewAuthService(repo, "test-secret", time.Hour)
	writer := &recordingAuditWriter{}
	authHandler := handler.NewAuthHandler(authService, writer)

	r := gin.New()
	r.POST("/api/v1/auth/login", authHandler.Login)

	body, _ := json.Marshal(service.LoginRequest{Email: "guru@learntrace.test", Password: pass})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin 200. Body: %s", w.Code, w.Body.String())
	}
	if len(writer.entries) != 1 {
		t.Fatalf("jumlah entri audit = %d, ingin 1", len(writer.entries))
	}
	entry := writer.entries[0]
	if entry.Action != audit.ActionLoginSuccess {
		t.Errorf("action = %q", entry.Action)
	}
	if entry.ActorUserID == nil || *entry.ActorUserID != 2 {
		t.Errorf("actor_user_id = %v, ingin 2", entry.ActorUserID)
	}
	if entry.ActorRole != "teacher" {
		t.Errorf("actor_role = %q, ingin teacher", entry.ActorRole)
	}
}

func TestAdminUserHandler_CreateWritesAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockAdminUserRepoForHandler{
		classExists: true,
		createdUser: &model.User{
			ID:       55,
			Email:    "ani@example.com",
			Role:     "student",
			IsActive: true,
			Student:  &model.Student{ID: 9, Name: "Ani"},
		},
	}
	writer := &recordingAuditWriter{}
	adminUserHandler := handler.NewAdminUserHandler(service.NewAdminUserService(repo), writer)

	r := gin.New()
	r.POST("/api/v1/admin/users", adminUserHandler.Create)

	body, _ := json.Marshal(service.CreateUserRequest{
		Name:     "Ani",
		Email:    "ani@example.com",
		Password: "Rahasia123",
		Role:     "student",
		ClassID:  int64Pointer(1),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, ingin 201. Body: %s", w.Code, w.Body.String())
	}
	if len(writer.entries) != 1 {
		t.Fatalf("jumlah entri audit = %d, ingin 1", len(writer.entries))
	}
	entry := writer.entries[0]
	if entry.Action != audit.ActionUserCreated {
		t.Errorf("action = %q", entry.Action)
	}
	if entry.TargetID == nil || *entry.TargetID != 55 {
		t.Errorf("target_id = %v, ingin 55", entry.TargetID)
	}
	if entry.Detail["name"] != "Ani" {
		t.Errorf("detail name = %v", entry.Detail["name"])
	}
}

func TestAdminUserHandler_CreateSucceedsWhenAuditFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockAdminUserRepoForHandler{
		classExists: true,
		createdUser: &model.User{ID: 55, Email: "ani@example.com", Role: "student", IsActive: true},
	}
	adminUserHandler := handler.NewAdminUserHandler(service.NewAdminUserService(repo), &failingAuditWriter{})

	r := gin.New()
	r.POST("/api/v1/admin/users", adminUserHandler.Create)

	body, _ := json.Marshal(service.CreateUserRequest{
		Name:     "Ani",
		Email:    "ani@example.com",
		Password: "Rahasia123",
		Role:     "student",
		ClassID:  int64Pointer(1),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, ingin 201. Body: %s", w.Code, w.Body.String())
	}
}

func int64Pointer(value int64) *int64 {
	return &value
}
