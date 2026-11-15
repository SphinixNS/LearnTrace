package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/handler"
	"backend/internal/pkg/jwt"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TestWorkspaceAndMonitoringRoutesRoleGuards memastikan endpoint BE-12 hanya
// untuk siswa dan endpoint BE-15 hanya untuk guru.
func TestWorkspaceAndMonitoringRoutesRoleGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"

	studentHandler := handler.NewStudentHandler(service.NewStudentService(nil))
	teacherHandler := handler.NewTeacherHandler(service.NewTeacherService(nil))
	r := newWithHandlersAndClass(
		&config.Config{JWTSecret: secret},
		nil, nil, nil, nil, nil, nil, nil, nil, teacherHandler, nil, nil, nil, nil, nil, nil, studentHandler,
	)

	studentToken, err := jwt.GenerateToken(3, "student@example.test", "student", "session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token siswa: %v", err)
	}
	teacherToken, err := jwt.GenerateToken(2, "teacher@example.test", "teacher", "session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token guru: %v", err)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		wantStatus int
	}{
		{name: "workspace tanpa token", method: http.MethodGet, path: "/api/v1/student/submissions/1/workspace", wantStatus: http.StatusUnauthorized},
		{name: "workspace token guru", method: http.MethodGet, path: "/api/v1/student/submissions/1/workspace", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "simpan jawaban tanpa token", method: http.MethodPut, path: "/api/v1/student/answers/1", wantStatus: http.StatusUnauthorized},
		{name: "simpan jawaban token guru", method: http.MethodPut, path: "/api/v1/student/answers/1", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "detail pengerjaan token guru", method: http.MethodGet, path: "/api/v1/student/submissions/1", token: teacherToken, wantStatus: http.StatusForbidden},
		{name: "daftar monitoring tanpa token", method: http.MethodGet, path: "/api/v1/teacher/assignments/1/submissions", wantStatus: http.StatusUnauthorized},
		{name: "daftar monitoring token siswa", method: http.MethodGet, path: "/api/v1/teacher/assignments/1/submissions", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "detail monitoring token siswa", method: http.MethodGet, path: "/api/v1/teacher/submissions/1", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "replay tanpa token", method: http.MethodGet, path: "/api/v1/teacher/submissions/1/replay", wantStatus: http.StatusUnauthorized},
		{name: "replay token siswa", method: http.MethodGet, path: "/api/v1/teacher/submissions/1/replay", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "timeline tanpa token", method: http.MethodGet, path: "/api/v1/teacher/submissions/1/timeline", wantStatus: http.StatusUnauthorized},
		{name: "timeline token siswa", method: http.MethodGet, path: "/api/v1/teacher/submissions/1/timeline", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "grade tanpa token", method: http.MethodPut, path: "/api/v1/teacher/submissions/1/grade", wantStatus: http.StatusUnauthorized},
		{name: "grade token siswa", method: http.MethodPut, path: "/api/v1/teacher/submissions/1/grade", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "auto-grade tanpa token", method: http.MethodPost, path: "/api/v1/teacher/submissions/1/auto-grade", wantStatus: http.StatusUnauthorized},
		{name: "auto-grade token siswa", method: http.MethodPost, path: "/api/v1/teacher/submissions/1/auto-grade", token: studentToken, wantStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, req)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tt.wantStatus, recorder.Code, recorder.Body.String())
			}
		})
	}
}
