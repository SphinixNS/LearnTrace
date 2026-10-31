package router_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/pkg/jwt"
	"backend/internal/router"
	"backend/internal/service"
)

type adminClassServiceStub struct {
	called bool
}

func (s *adminClassServiceStub) ListClasses(service.ListClassesQuery) (*service.AdminClassListResponse, error) {
	s.called = true
	return &service.AdminClassListResponse{Items: []service.AdminClassListItem{}}, nil
}

func (s *adminClassServiceStub) CreateClass(service.CreateClassRequest) (*service.AdminClassCreated, error) {
	s.called = true
	return &service.AdminClassCreated{ID: 1, Name: "XI RPL 1"}, nil
}

func (s *adminClassServiceStub) GetClassByID(int64) (*service.AdminClassDetail, error) {
	s.called = true
	return &service.AdminClassDetail{ID: 1, Name: "XI RPL 1"}, nil
}

func (s *adminClassServiceStub) UpdateClass(int64, service.UpdateClassRequest) (*service.AdminClassCreated, error) {
	s.called = true
	return &service.AdminClassCreated{ID: 1, Name: "XI RPL 1"}, nil
}

func (s *adminClassServiceStub) DeleteClass(int64) error {
	s.called = true
	return nil
}

func (s *adminClassServiceStub) AddStudentToClass(int64, service.AddClassStudentRequest) error {
	s.called = true
	return nil
}

func (s *adminClassServiceStub) RemoveStudentFromClass(int64, int64) error {
	s.called = true
	return nil
}

func TestAdminClassListRouteRequiresAdminRole(t *testing.T) {
	const secret = "test-secret"
	serviceStub := &adminClassServiceStub{}
	classHandler := handler.NewAdminClassHandler(serviceStub)
	cfg := &config.Config{JWTSecret: secret}
	r := router.NewWithHandlersAndClass(cfg, nil, nil, nil, classHandler)

	teacherToken, err := jwt.GenerateToken(2, "teacher@example.test", "teacher", "test-session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token tes: %v", err)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		wantStatus int
		wantCalled bool
	}{
		{name: "list unauthenticated", method: http.MethodGet, path: "/api/v1/admin/classes", wantStatus: http.StatusUnauthorized},
		{name: "create unauthenticated", method: http.MethodPost, path: "/api/v1/admin/classes", wantStatus: http.StatusUnauthorized},
		{name: "detail unauthenticated", method: http.MethodGet, path: "/api/v1/admin/classes/1", wantStatus: http.StatusUnauthorized},
		{name: "update unauthenticated", method: http.MethodPut, path: "/api/v1/admin/classes/1", wantStatus: http.StatusUnauthorized},
		{name: "delete unauthenticated", method: http.MethodDelete, path: "/api/v1/admin/classes/1", wantStatus: http.StatusUnauthorized},
		{name: "add student unauthenticated", method: http.MethodPost, path: "/api/v1/admin/classes/1/students", wantStatus: http.StatusUnauthorized},
		{name: "remove student unauthenticated", method: http.MethodDelete, path: "/api/v1/admin/classes/1/students/2", wantStatus: http.StatusUnauthorized},
		{name: "create non-admin", method: http.MethodPost, path: "/api/v1/admin/classes", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "detail non-admin", method: http.MethodGet, path: "/api/v1/admin/classes/1", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "update non-admin", method: http.MethodPut, path: "/api/v1/admin/classes/1", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "delete non-admin", method: http.MethodDelete, path: "/api/v1/admin/classes/1", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "add student non-admin", method: http.MethodPost, path: "/api/v1/admin/classes/1/students", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "remove student non-admin", method: http.MethodDelete, path: "/api/v1/admin/classes/1/students/2", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "list admin", method: http.MethodGet, path: "/api/v1/admin/classes", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
		{name: "create admin", method: http.MethodPost, path: "/api/v1/admin/classes", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusCreated, wantCalled: true},
		{name: "detail admin", method: http.MethodGet, path: "/api/v1/admin/classes/1", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
		{name: "update admin", method: http.MethodPut, path: "/api/v1/admin/classes/1", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
		{name: "delete admin", method: http.MethodDelete, path: "/api/v1/admin/classes/1", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
		{name: "add student admin", method: http.MethodPost, path: "/api/v1/admin/classes/1/students", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
		{name: "remove student admin", method: http.MethodDelete, path: "/api/v1/admin/classes/1/students/2", token: mustClassTestToken(t, secret, "admin"), wantStatus: http.StatusOK, wantCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serviceStub.called = false
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.method == http.MethodPost && strings.Contains(tt.path, "/students") {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"student_id":1,"move":true}`))
				req.Header.Set("Content-Type", "application/json")
			} else if tt.method == http.MethodPost || tt.method == http.MethodPut {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"name":"XI RPL 1"}`))
				req.Header.Set("Content-Type", "application/json")
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if serviceStub.called != tt.wantCalled {
				t.Errorf("service dipanggil=%v, ekspektasi %v", serviceStub.called, tt.wantCalled)
			}
		})
	}
}

func mustClassTestToken(t *testing.T, secret, role string) string {
	t.Helper()
	token, err := jwt.GenerateToken(1, "admin@example.test", role, "test-session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token tes: %v", err)
	}
	return token
}
