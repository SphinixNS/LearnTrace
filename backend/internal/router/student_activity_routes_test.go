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

func TestStudentActivityEventsRouteRequiresStudent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"
	studentHandler := handler.NewStudentHandler(service.NewStudentService(nil))
	r := newWithHandlersAndClass(
		&config.Config{JWTSecret: secret},
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, studentHandler,
	)

	teacherToken, err := jwt.GenerateToken(2, "teacher@example.test", "teacher", "session", secret, time.Hour)
	if err != nil {
		t.Fatalf("gagal membuat token guru: %v", err)
	}

	tests := []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
		{name: "teacher role", token: teacherToken, wantStatus: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/student/submissions/1/events", nil)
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
