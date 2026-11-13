package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockSuggestionServiceForHandler struct {
	result *dto.AISuggestionResponse
	err    error
	called bool
	userID int64
	id     int64
}

func (m *mockSuggestionServiceForHandler) SuggestGrades(userID, submissionID int64) (*dto.AISuggestionResponse, error) {
	m.called = true
	m.userID = userID
	m.id = submissionID
	return m.result, m.err
}

func setupSuggestionHandlerTest(mock *mockSuggestionServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherAISuggestionHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.POST("/api/v1/teacher/submissions/:id/ai-suggestion", h.SuggestGrades)
	return r
}

func TestTeacherSuggestionHandler_Success(t *testing.T) {
	mock := &mockSuggestionServiceForHandler{result: &dto.AISuggestionResponse{
		Suggestions: []dto.AISuggestionAnswer{{
			AnswerID:       501,
			QuestionID:     101,
			QuestionPrompt: "Jelaskan fotosintesis.",
			Type:           "essay",
			Weight:         10,
			SuggestedScore: 8,
		}},
		ModelUsed: "model-a",
		CreatedAt: time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC),
	}}
	r := setupSuggestionHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/submissions/100/ai-suggestion", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.id != 100 || mock.userID != 11 {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}
	if !strings.Contains(recorder.Body.String(), `"model_used":"model-a"`) ||
		!strings.Contains(recorder.Body.String(), "Jelaskan fotosintesis.") {
		t.Errorf("isi respons tidak sesuai: %s", recorder.Body.String())
	}
}

func TestTeacherSuggestionHandler_InvalidSubmissionID(t *testing.T) {
	mock := &mockSuggestionServiceForHandler{}
	r := setupSuggestionHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/submissions/nol/ai-suggestion", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
	if mock.called {
		t.Error("service tidak boleh dipanggil")
	}
}

func TestTeacherSuggestionHandler_ErrorMapping(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantCode     int
		wantCodeText string
	}{
		{name: "belum dikumpulkan", err: service.ErrSubmissionNotSubmitted, wantCode: http.StatusConflict, wantCodeText: "SUBMISSION_NOT_SUBMITTED"},
		{name: "bukan milik guru", err: service.ErrTeacherSubmissionForbidden, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
		{name: "pengerjaan tidak ada", err: service.ErrSubmissionNotFound, wantCode: http.StatusNotFound, wantCodeText: "SUBMISSION_NOT_FOUND"},
		{name: "AI belum dikonfigurasi", err: service.ErrAINotConfigured, wantCode: http.StatusBadRequest, wantCodeText: "AI_NOT_CONFIGURED"},
		{name: "key ditolak", err: service.ErrAIAuthFailed, wantCode: http.StatusBadGateway, wantCodeText: "AI_AUTH_FAILED"},
		{name: "timeout", err: service.ErrAITimeout, wantCode: http.StatusBadGateway, wantCodeText: "AI_TIMEOUT"},
		{name: "keluaran tidak sah", err: service.ErrAIResponseInvalid, wantCode: http.StatusBadGateway, wantCodeText: "AI_RESPONSE_INVALID"},
		{name: "server AI mati", err: service.ErrAIUnavailable, wantCode: http.StatusBadGateway, wantCodeText: "AI_UNAVAILABLE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSuggestionServiceForHandler{err: tc.err}
			r := setupSuggestionHandlerTest(mock)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/submissions/100/ai-suggestion", nil)
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, req)

			if recorder.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d: %s", tc.wantCode, recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), tc.wantCodeText) {
				t.Errorf("kode %s tidak ada: %s", tc.wantCodeText, recorder.Body.String())
			}
		})
	}
}
