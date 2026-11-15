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

type mockExplanationServiceForHandler struct {
	result   *dto.AIExplanationResponse
	err      error
	called   bool
	userID   int64
	answerID int64
}

func (m *mockExplanationServiceForHandler) ExplainAnswer(userID, answerID int64) (*dto.AIExplanationResponse, error) {
	m.called = true
	m.userID = userID
	m.answerID = answerID
	return m.result, m.err
}

func setupExplanationHandlerTest(mock *mockExplanationServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherAIExplanationHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.POST("/api/v1/teacher/answers/:answerId/ai-explanation", h.ExplainAnswer)
	return r
}

func TestTeacherExplanationHandler_Success(t *testing.T) {
	line := 2
	mock := &mockExplanationServiceForHandler{result: &dto.AIExplanationResponse{
		AnswerID:    501,
		QuestionID:  104,
		Explanation: "Fungsi ini menjumlahkan dua angka.",
		Issues:      []dto.AIExplanationIssue{{Description: "Tipe parameter belum diperiksa.", Line: &line}},
		Summary:     "Fungsi penjumlahan sederhana.",
		ModelUsed:   "model-a",
		CreatedAt:   time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC),
	}}
	r := setupExplanationHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/501/ai-explanation", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.answerID != 501 || mock.userID != 11 {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"model_used":"model-a"`) ||
		!strings.Contains(body, "Fungsi penjumlahan sederhana.") ||
		!strings.Contains(body, `"issues":[`) {
		t.Errorf("isi respons tidak sesuai: %s", body)
	}
}

func TestTeacherExplanationHandler_InvalidAnswerID(t *testing.T) {
	mock := &mockExplanationServiceForHandler{}
	r := setupExplanationHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/nol/ai-explanation", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
	if mock.called {
		t.Error("service tidak boleh dipanggil")
	}
}

func TestTeacherExplanationHandler_ErrorMapping(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantCode     int
		wantCodeText string
	}{
		{name: "jawaban tidak ada", err: service.ErrExplanationAnswerNotFound, wantCode: http.StatusNotFound, wantCodeText: "ANSWER_NOT_FOUND"},
		{name: "bukan milik guru", err: service.ErrExplanationForbidden, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
		{name: "tipe tidak didukung", err: service.ErrExplanationTypeNotSupported, wantCode: http.StatusBadRequest, wantCodeText: "TYPE_NOT_SUPPORTED"},
		{name: "isi kosong", err: service.ErrExplanationContentEmpty, wantCode: http.StatusBadRequest, wantCodeText: "CONTENT_EMPTY"},
		{name: "AI belum dikonfigurasi", err: service.ErrAINotConfigured, wantCode: http.StatusBadRequest, wantCodeText: "AI_NOT_CONFIGURED"},
		{name: "key ditolak", err: service.ErrAIAuthFailed, wantCode: http.StatusBadGateway, wantCodeText: "AI_AUTH_FAILED"},
		{name: "timeout", err: service.ErrAITimeout, wantCode: http.StatusBadGateway, wantCodeText: "AI_TIMEOUT"},
		{name: "keluaran tidak sah", err: service.ErrAIResponseInvalid, wantCode: http.StatusBadGateway, wantCodeText: "AI_RESPONSE_INVALID"},
		{name: "server AI mati", err: service.ErrAIUnavailable, wantCode: http.StatusBadGateway, wantCodeText: "AI_UNAVAILABLE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockExplanationServiceForHandler{err: tc.err}
			r := setupExplanationHandlerTest(mock)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/501/ai-explanation", nil)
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
