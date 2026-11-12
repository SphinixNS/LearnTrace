package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/dto"
	"backend/internal/handler"
	"backend/internal/middleware"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockSimilarityServiceForHandler struct {
	result   *dto.TeacherSimilarityListResponse
	err      error
	called   bool
	userID   int64
	assignID int64
	question *int64
	page     int
	limit    int
}

func (m *mockSimilarityServiceForHandler) ListAssignmentSimilarities(userID, assignmentID int64, questionID *int64, page, limit int) (*dto.TeacherSimilarityListResponse, error) {
	m.called = true
	m.userID = userID
	m.assignID = assignmentID
	m.question = questionID
	m.page = page
	m.limit = limit
	if m.err != nil {
		return nil, m.err
	}
	if m.result != nil {
		return m.result, nil
	}
	return &dto.TeacherSimilarityListResponse{Items: []dto.TeacherSimilarityItem{}}, nil
}

func setupSimilarityHandlerTest(mock *mockSimilarityServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherSimilarityHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.GET("/api/v1/teacher/assignments/:id/similarities", h.ListSimilarities)
	return r
}

func TestTeacherSimilarityHandler_Success(t *testing.T) {
	mock := &mockSimilarityServiceForHandler{
		result: &dto.TeacherSimilarityListResponse{
			Items: []dto.TeacherSimilarityItem{{
				ResultID:       1,
				QuestionID:     2,
				QuestionPrompt: "Jelaskan linked list.",
				StudentA:       dto.TeacherSimilarityStudent{ID: 3, Name: "Andi"},
				StudentB:       dto.TeacherSimilarityStudent{ID: 4, Name: "Budi"},
				AnswerIDA:      5,
				AnswerIDB:      6,
				Score:          0.91,
				Level:          "tinggi",
				PasteIdentical: true,
				MatchedParts:   []dto.TeacherSimilarityMatchedPart{{Text: "menghapus node dari linked list"}},
			}},
			Total: 1,
			Page:  1,
			Limit: 20,
		},
	}
	r := setupSimilarityHandlerTest(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/7/similarities?question_id=2&page=1&limit=20", nil)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !mock.called || mock.userID != 11 || mock.assignID != 7 {
		t.Fatalf("parameter service tidak sesuai: %+v", mock)
	}
	if mock.question == nil || *mock.question != 2 {
		t.Errorf("question_id tidak diteruskan: %+v", mock.question)
	}
	if mock.page != 1 || mock.limit != 20 {
		t.Errorf("page/limit tidak diteruskan: page=%d limit=%d", mock.page, mock.limit)
	}

	var body struct {
		Success bool                              `json:"success"`
		Data    dto.TeacherSimilarityListResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("respons bukan JSON: %v", err)
	}
	if !body.Success || len(body.Data.Items) != 1 || !body.Data.Items[0].PasteIdentical {
		t.Fatalf("bentuk respons tidak sesuai: %s", recorder.Body.String())
	}
}

func TestTeacherSimilarityHandler_InvalidQuery(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "question_id bukan angka", path: "/api/v1/teacher/assignments/7/similarities?question_id=abc"},
		{name: "question_id nol", path: "/api/v1/teacher/assignments/7/similarities?question_id=0"},
		{name: "page nol", path: "/api/v1/teacher/assignments/7/similarities?page=0"},
		{name: "limit nol", path: "/api/v1/teacher/assignments/7/similarities?limit=0"},
		{name: "limit terlalu besar", path: "/api/v1/teacher/assignments/7/similarities?limit=101"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockSimilarityServiceForHandler{}
			r := setupSimilarityHandlerTest(mock)
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if mock.called {
				t.Fatal("parameter tidak sah tidak boleh memanggil service")
			}
		})
	}
}

func TestTeacherSimilarityHandler_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "tugas tidak ada", err: service.ErrAssignmentNotFound, wantStatus: http.StatusNotFound, wantCode: "ASSIGNMENT_NOT_FOUND"},
		{name: "bukan milik guru", err: service.ErrAssignmentForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "question_id tidak sah", err: service.ErrSimilarityQuestionInvalid, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockSimilarityServiceForHandler{err: tt.err}
			r := setupSimilarityHandlerTest(mock)
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/7/similarities", nil))

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tt.wantStatus, recorder.Code, recorder.Body.String())
			}
			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("respons bukan JSON: %v", err)
			}
			if body.Error != tt.wantCode {
				t.Fatalf("kode error = %q, want %q", body.Error, tt.wantCode)
			}
		})
	}
}

func TestTeacherSimilarityHandler_InternalError(t *testing.T) {
	mock := &mockSimilarityServiceForHandler{err: errors.New("db down")}
	r := setupSimilarityHandlerTest(mock)
	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/7/similarities", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if mock.question != nil || mock.page != 0 || mock.limit != 0 {
		t.Errorf("query kosong harus diteruskan sebagai nilai default: %+v", mock)
	}
}
