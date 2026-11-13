package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockReferenceServiceForHandler struct {
	result     *dto.AIReferenceListResponse
	regenerate *dto.AIReferenceQuestionItem
	err        error
	called     bool
	userID     int64
	id         int64
	questionID *int64
}

func (m *mockReferenceServiceForHandler) ListAssignmentReferences(userID, assignmentID int64, questionID *int64) (*dto.AIReferenceListResponse, error) {
	m.called = true
	m.userID = userID
	m.id = assignmentID
	m.questionID = questionID
	return m.result, m.err
}

func (m *mockReferenceServiceForHandler) GenerateForAssignment(int64) error { return nil }

func (m *mockReferenceServiceForHandler) RegenerateQuestionReferences(userID, questionID int64) (*dto.AIReferenceQuestionItem, error) {
	m.called = true
	m.userID = userID
	m.id = questionID
	return m.regenerate, m.err
}

func setupReferenceHandlerTest(mock *mockReferenceServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherAIReferenceHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.GET("/api/v1/teacher/assignments/:id/ai-references", h.ListReferences)
	r.POST("/api/v1/teacher/questions/:questionId/ai-references", h.RegenerateQuestion)
	return r
}

func TestTeacherReferenceHandler_ListSuccess(t *testing.T) {
	info := "Referensi AI tidak diaktifkan untuk tugas ini."
	mock := &mockReferenceServiceForHandler{result: &dto.AIReferenceListResponse{
		Items: []dto.AIReferenceQuestionItem{},
		Info:  &info,
	}}
	r := setupReferenceHandlerTest(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/21/ai-references", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.id != 21 || mock.userID != 11 || mock.questionID != nil {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}
	if !strings.Contains(recorder.Body.String(), info) {
		t.Errorf("pesan info tidak ada: %s", recorder.Body.String())
	}
}

// TestTeacherReferenceHandler_ListWithQuestionFilter memastikan parameter
// question_id diteruskan ke service.
func TestTeacherReferenceHandler_ListWithQuestionFilter(t *testing.T) {
	mock := &mockReferenceServiceForHandler{result: &dto.AIReferenceListResponse{
		Items: []dto.AIReferenceQuestionItem{},
	}}
	r := setupReferenceHandlerTest(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/21/ai-references?question_id=102", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if mock.questionID == nil || *mock.questionID != 102 {
		t.Errorf("filter question_id tidak diteruskan: %+v", mock)
	}
}

func TestTeacherReferenceHandler_InvalidParams(t *testing.T) {
	mock := &mockReferenceServiceForHandler{}
	r := setupReferenceHandlerTest(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/nol/ai-references", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/21/ai-references?question_id=nol", nil)
	recorder = httptest.NewRecorder()
	r.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 untuk question_id tidak valid, got %d", recorder.Code)
	}
	if mock.called {
		t.Error("service tidak boleh dipanggil untuk parameter tidak valid")
	}
}

func TestTeacherReferenceHandler_RegenerateSuccess(t *testing.T) {
	mock := &mockReferenceServiceForHandler{regenerate: &dto.AIReferenceQuestionItem{
		QuestionID: 102,
		Prompt:     "Buat fungsi penjumlahan.",
		Type:       "code",
		References: []dto.AIReferenceItem{},
	}}
	r := setupReferenceHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/questions/102/ai-references", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.id != 102 || mock.userID != 11 {
		t.Errorf("service tidak dipanggil dengan benar: %+v", mock)
	}
	if !strings.Contains(recorder.Body.String(), "Buat fungsi penjumlahan.") {
		t.Errorf("isi referensi tidak ada: %s", recorder.Body.String())
	}
}

func TestTeacherReferenceHandler_RegenerateInvalidQuestionID(t *testing.T) {
	mock := &mockReferenceServiceForHandler{}
	r := setupReferenceHandlerTest(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/questions/nol/ai-references", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
	if mock.called {
		t.Error("service tidak boleh dipanggil")
	}
}

func TestTeacherReferenceHandler_ErrorMapping(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantCode     int
		wantCodeText string
	}{
		{name: "soal tidak ada", err: service.ErrReferenceQuestionNotFound, wantCode: http.StatusNotFound, wantCodeText: "QUESTION_NOT_FOUND"},
		{name: "soal short", err: service.ErrReferenceQuestionNotSupported, wantCode: http.StatusBadRequest, wantCodeText: "VALIDATION_ERROR"},
		{name: "AI tidak dikonfigurasi", err: service.ErrAIReferenceNotConfigured, wantCode: http.StatusBadRequest, wantCodeText: "AI_NOT_CONFIGURED"},
		{name: "tugas tidak ada", err: service.ErrAssignmentNotFound, wantCode: http.StatusNotFound, wantCodeText: "ASSIGNMENT_NOT_FOUND"},
		{name: "bukan pemilik", err: service.ErrAssignmentForbidden, wantCode: http.StatusForbidden, wantCodeText: "FORBIDDEN"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockReferenceServiceForHandler{err: tc.err}
			r := setupReferenceHandlerTest(mock)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/21/ai-references", nil)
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
