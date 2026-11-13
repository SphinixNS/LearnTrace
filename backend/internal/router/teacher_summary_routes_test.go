package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/pkg/jwt"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type summaryServiceStub struct{}

func (summaryServiceStub) GenerateAnswerSummary(_ int64, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	return &dto.TeacherAnswerSummaryResponse{
		AnswerID: answerID,
		Level:    "rendah",
		Summary:  "Ringkasan templat.",
		Evidence: []dto.TeacherSummaryEvidence{},
		Source:   "template",
	}, nil
}

func (summaryServiceStub) GetAnswerSummary(int64, int64) (*dto.TeacherAnswerSummaryResponse, error) {
	return nil, nil
}

func TestTeacherSummaryRoutesRoleGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"

	summaryHandler := handler.NewTeacherSummaryHandler(summaryServiceStub{})
	r := NewWithTeacherSummary(&config.Config{JWTSecret: secret}, summaryHandler)

	studentToken, err := jwt.GenerateToken(3, "student@example.test", "student", "session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token siswa: %v", err)
	}
	adminToken, err := jwt.GenerateToken(1, "admin@example.test", "admin", "session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token admin: %v", err)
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
		{name: "POST tanpa token", method: http.MethodPost, path: "/api/v1/teacher/answers/501/summary", wantStatus: http.StatusUnauthorized},
		{name: "POST token siswa", method: http.MethodPost, path: "/api/v1/teacher/answers/501/summary", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "POST token admin", method: http.MethodPost, path: "/api/v1/teacher/answers/501/summary", token: adminToken, wantStatus: http.StatusForbidden},
		{name: "POST token guru", method: http.MethodPost, path: "/api/v1/teacher/answers/501/summary", token: teacherToken, wantStatus: http.StatusOK},
		{name: "GET tanpa token", method: http.MethodGet, path: "/api/v1/teacher/answers/501/summary", wantStatus: http.StatusUnauthorized},
		{name: "GET token siswa", method: http.MethodGet, path: "/api/v1/teacher/answers/501/summary", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "GET token admin", method: http.MethodGet, path: "/api/v1/teacher/answers/501/summary", token: adminToken, wantStatus: http.StatusForbidden},
		{name: "GET token guru", method: http.MethodGet, path: "/api/v1/teacher/answers/501/summary", token: teacherToken, wantStatus: http.StatusOK},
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

// Pastikan stub memenuhi antarmuka service yang dipakai handler.
var _ service.TeacherSummaryService = summaryServiceStub{}
