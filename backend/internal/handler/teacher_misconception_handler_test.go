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

type mockMisconceptionServiceForHandler struct {
	result       *dto.MisconceptionSummaryResponse
	err          error
	called       bool
	userID       int64
	assignmentID int64
	questionID   int64
}

func (m *mockMisconceptionServiceForHandler) SummarizeMisconceptions(userID, assignmentID, questionID int64) (*dto.MisconceptionSummaryResponse, error) {
	m.called = true
	m.userID = userID
	m.assignmentID = assignmentID
	m.questionID = questionID
	return m.result, m.err
}

func setupMisconceptionHandlerTest(mock *mockMisconceptionServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherMisconceptionHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.POST("/api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary", h.SummarizeMisconceptions)
	return r
}

func TestTeacherMisconceptionHandler_Success(t *testing.T) {
	share := 0.6
	mock := &mockMisconceptionServiceForHandler{result: &dto.MisconceptionSummaryResponse{
		QuestionID:   104,
		AnswersCount: 12,
		Summary:      "Sebagian besar jawaban mencampurkan array dan linked list.",
		Patterns: []dto.MisconceptionPattern{
			{Pattern: "Menganggap array dan linked list saling menggantikan.", RoughShare: &share},
			{Pattern: "Tidak menyebut biaya akses acak."},
		},
		Suggestion: "Bahas kembali akses acak dan penyisipan.",
		Anonymized: true,
		ModelUsed:  "model-a",
		CreatedAt:  time.Date(2026, 11, 15, 9, 0, 0, 0, time.UTC),
	}}
	r := setupMisconceptionHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/assignments/21/questions/104/misconception-summary", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.userID != 11 || mock.assignmentID != 21 || mock.questionID != 104 {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"question_id":104`) ||
		!strings.Contains(body, `"answers_count":12`) ||
		!strings.Contains(body, `"anonymized":true`) ||
		!strings.Contains(body, `"rough_share":0.6`) ||
		!strings.Contains(body, `"model_used":"model-a"`) ||
		!strings.Contains(body, "Bahas kembali akses acak") {
		t.Errorf("isi respons tidak sesuai: %s", body)
	}
}

func TestTeacherMisconceptionHandler_InvalidIDs(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{name: "ID tugas bukan angka", path: "/api/v1/teacher/assignments/nol/questions/104/misconception-summary"},
		{name: "ID tugas nol", path: "/api/v1/teacher/assignments/0/questions/104/misconception-summary"},
		{name: "ID soal bukan angka", path: "/api/v1/teacher/assignments/21/questions/nol/misconception-summary"},
		{name: "ID soal nol", path: "/api/v1/teacher/assignments/21/questions/0/misconception-summary"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockMisconceptionServiceForHandler{}
			r := setupMisconceptionHandlerTest(mock)

			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if mock.called {
				t.Error("service tidak boleh dipanggil saat ID tidak valid")
			}
		})
	}
}

func TestTeacherMisconceptionHandler_MissingSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mock := &mockMisconceptionServiceForHandler{}
	h := handler.NewTeacherMisconceptionHandler(mock)

	r := gin.New()
	r.POST("/api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary", h.SummarizeMisconceptions)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/assignments/21/questions/104/misconception-summary", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if mock.called {
		t.Error("service tidak boleh dipanggil tanpa sesi")
	}
}

func TestTeacherMisconceptionHandler_ErrorMapping(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantCode     int
		wantCodeText string
	}{
		{name: "soal tidak ada", err: service.ErrMisconceptionQuestionNotFound, wantCode: http.StatusNotFound, wantCodeText: "QUESTION_NOT_FOUND"},
		{name: "tugas tidak ada", err: service.ErrAssignmentNotFound, wantCode: http.StatusNotFound, wantCodeText: "ASSIGNMENT_NOT_FOUND"},
		{name: "bukan milik guru", err: service.ErrAssignmentForbidden, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
		{name: "profil guru tidak ada", err: service.ErrTeacherProfileNotFound, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
		{name: "tipe tidak didukung", err: service.ErrMisconceptionTypeNotSupported, wantCode: http.StatusBadRequest, wantCodeText: "TYPE_NOT_SUPPORTED"},
		{name: "jawaban kurang", err: service.ErrMisconceptionTooFewAnswers, wantCode: http.StatusConflict, wantCodeText: "TOO_FEW_ANSWERS"},
		{name: "AI belum dikonfigurasi", err: service.ErrAINotConfigured, wantCode: http.StatusBadRequest, wantCodeText: "AI_NOT_CONFIGURED"},
		{name: "key ditolak", err: service.ErrAIAuthFailed, wantCode: http.StatusBadGateway, wantCodeText: "AI_AUTH_FAILED"},
		{name: "timeout", err: service.ErrAITimeout, wantCode: http.StatusBadGateway, wantCodeText: "AI_TIMEOUT"},
		{name: "keluaran tidak sah", err: service.ErrAIResponseInvalid, wantCode: http.StatusBadGateway, wantCodeText: "AI_RESPONSE_INVALID"},
		{name: "server AI mati", err: service.ErrAIUnavailable, wantCode: http.StatusBadGateway, wantCodeText: "AI_UNAVAILABLE"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockMisconceptionServiceForHandler{err: tc.err}
			r := setupMisconceptionHandlerTest(mock)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/assignments/21/questions/104/misconception-summary", nil)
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

// Pastikan mock memenuhi antarmuka service yang dipakai handler.
var _ service.TeacherMisconceptionService = (*mockMisconceptionServiceForHandler)(nil)
