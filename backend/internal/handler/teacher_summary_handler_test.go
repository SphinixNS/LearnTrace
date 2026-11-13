package handler_test

import (
	"encoding/json"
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

type mockSummaryServiceForHandler struct {
	result   *dto.TeacherAnswerSummaryResponse
	err      error
	nilData  bool // kembalikan (nil, nil): ringkasan belum pernah dibuat
	called   bool
	userID   int64
	answerID int64
}

func (m *mockSummaryServiceForHandler) GenerateAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	return m.record(userID, answerID)
}

func (m *mockSummaryServiceForHandler) GetAnswerSummary(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	return m.record(userID, answerID)
}

func (m *mockSummaryServiceForHandler) record(userID, answerID int64) (*dto.TeacherAnswerSummaryResponse, error) {
	m.called = true
	m.userID = userID
	m.answerID = answerID
	if m.err != nil {
		return nil, m.err
	}
	if m.nilData {
		return nil, nil
	}
	if m.result != nil {
		return m.result, nil
	}
	return &dto.TeacherAnswerSummaryResponse{
		AnswerID:  answerID,
		Level:     "rendah",
		Summary:   "Ringkasan.",
		Evidence:  []dto.TeacherSummaryEvidence{},
		Source:    "template",
		CreatedAt: time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC),
	}, nil
}

func setupSummaryHandlerTest(mock *mockSummaryServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherSummaryHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.POST("/api/v1/teacher/answers/:answerId/summary", h.CreateSummary)
	r.GET("/api/v1/teacher/answers/:answerId/summary", h.GetSummary)
	return r
}

func TestTeacherSummaryHandler_CreateSuccess(t *testing.T) {
	mock := &mockSummaryServiceForHandler{}
	r := setupSummaryHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/501/summary", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.answerID != 501 || mock.userID != 11 {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}

	var body struct {
		Success bool `json:"success"`
		Data    *dto.TeacherAnswerSummaryResponse
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("respons tidak bisa dibaca: %v", err)
	}
	if !body.Success || body.Data == nil || body.Data.Source != "template" {
		t.Errorf("isi respons tidak sesuai: %s", recorder.Body.String())
	}
}

func TestTeacherSummaryHandler_InvalidAnswerID(t *testing.T) {
	mock := &mockSummaryServiceForHandler{}
	r := setupSummaryHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/nol/summary", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "VALIDATION_ERROR") {
		t.Errorf("kode VALIDATION_ERROR tidak ada: %s", recorder.Body.String())
	}
}

func TestTeacherSummaryHandler_GetNotFoundReturnsNullData(t *testing.T) {
	mock := &mockSummaryServiceForHandler{nilData: true} // ringkasan belum pernah dibuat
	r := setupSummaryHandlerTest(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/answers/501/summary", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var body struct {
		Success bool `json:"success"`
		Data    *dto.TeacherAnswerSummaryResponse
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("respons tidak bisa dibaca: %v", err)
	}
	if !body.Success {
		t.Errorf("respons harus sukses: %s", recorder.Body.String())
	}
	if body.Data != nil {
		t.Errorf("data harus null saat belum dibuat: %s", recorder.Body.String())
	}
}

func TestTeacherSummaryHandler_ErrorMapping(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantCode     int
		wantCodeText string
	}{
		{name: "jawaban tidak ada", err: service.ErrSummaryAnswerNotFound, wantCode: http.StatusNotFound, wantCodeText: "ANSWER_NOT_FOUND"},
		{name: "bukan pemilik", err: service.ErrSummaryForbidden, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
		{name: "soal short", err: service.ErrSummaryQuestionNotSupported, wantCode: http.StatusBadRequest, wantCodeText: "VALIDATION_ERROR"},
		{name: "belum dikumpulkan", err: service.ErrSubmissionNotSubmitted, wantCode: http.StatusConflict, wantCodeText: "SUBMISSION_NOT_SUBMITTED"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSummaryServiceForHandler{err: tc.err}
			r := setupSummaryHandlerTest(mock)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/answers/501/summary", nil)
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
