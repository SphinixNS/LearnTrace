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

type misconceptionServiceStub struct{}

func (misconceptionServiceStub) SummarizeMisconceptions(int64, int64, int64) (*dto.MisconceptionSummaryResponse, error) {
	return &dto.MisconceptionSummaryResponse{
		QuestionID:   104,
		AnswersCount: 6,
		Summary:      "Pola berulang.",
		Patterns:     []dto.MisconceptionPattern{},
		Suggestion:   "Bahas ulang.",
		Anonymized:   true,
		ModelUsed:    "model-a",
		CreatedAt:    time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC),
	}, nil
}

func TestTeacherMisconceptionRoutesRoleGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"

	misconceptionHandler := handler.NewTeacherMisconceptionHandler(misconceptionServiceStub{})
	r := NewWithTeacherMisconception(&config.Config{JWTSecret: secret}, misconceptionHandler)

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
		token      string
		wantStatus int
	}{
		{name: "tanpa token", wantStatus: http.StatusUnauthorized},
		{name: "token siswa", token: studentToken, wantStatus: http.StatusForbidden},
		{name: "token admin", token: adminToken, wantStatus: http.StatusForbidden},
		{name: "token guru", token: teacherToken, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/assignments/21/questions/104/misconception-summary", nil)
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
var _ service.TeacherMisconceptionService = misconceptionServiceStub{}
