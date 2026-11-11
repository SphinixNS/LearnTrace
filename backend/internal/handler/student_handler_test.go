package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// Mock StudentService untuk testing handler
type mockStudentService struct {
	getDashboardFunc         func(userID int64) (*dto.StudentDashboardResponse, error)
	listAssignmentsFunc      func(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error)
	getAssignmentDetailFunc  func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error)
	startAssignmentFunc      func(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error)
	submitSubmissionFunc     func(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error)
	getSubmissionResultFunc  func(userID, submissionID int64) (*dto.SubmissionResultResponse, error)
	appendActivityEventsFunc func(userID, submissionID int64, request dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error)
	getWorkspaceFunc         func(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error)
	saveAnswerFunc           func(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error)
	getSubmissionDetailFunc  func(userID, submissionID int64) (*dto.StudentSubmissionDetailResponse, error)
}

func (m *mockStudentService) GetDashboard(userID int64) (*dto.StudentDashboardResponse, error) {
	if m.getDashboardFunc != nil {
		return m.getDashboardFunc(userID)
	}
	return &dto.StudentDashboardResponse{}, nil
}

func (m *mockStudentService) ListAssignments(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error) {
	if m.listAssignmentsFunc != nil {
		return m.listAssignmentsFunc(userID, statusFilter, subjectIDFilter, page, limit)
	}
	return &dto.StudentAssignmentListResponse{}, nil
}

func (m *mockStudentService) GetAssignmentDetail(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
	if m.getAssignmentDetailFunc != nil {
		return m.getAssignmentDetailFunc(userID, assignmentID)
	}
	return &dto.StudentAssignmentDetailResponse{}, nil
}

func (m *mockStudentService) StartAssignment(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error) {
	if m.startAssignmentFunc != nil {
		return m.startAssignmentFunc(userID, assignmentID, consent)
	}
	return &dto.StartAssignmentResponse{}, nil
}

func (m *mockStudentService) SubmitSubmission(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error) {
	if m.submitSubmissionFunc != nil {
		return m.submitSubmissionFunc(userID, submissionID)
	}
	return &dto.SubmitSubmissionResponse{}, nil
}

func (m *mockStudentService) GetSubmissionResult(userID, submissionID int64) (*dto.SubmissionResultResponse, error) {
	if m.getSubmissionResultFunc != nil {
		return m.getSubmissionResultFunc(userID, submissionID)
	}
	return &dto.SubmissionResultResponse{}, nil
}

func (m *mockStudentService) AppendActivityEvents(userID, submissionID int64, request dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error) {
	if m.appendActivityEventsFunc != nil {
		return m.appendActivityEventsFunc(userID, submissionID, request)
	}
	return &dto.ActivityEventBatchResponse{}, nil
}

func (m *mockStudentService) GetWorkspace(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error) {
	if m.getWorkspaceFunc != nil {
		return m.getWorkspaceFunc(userID, submissionID)
	}
	return &dto.StudentWorkspaceResponse{}, nil
}

func (m *mockStudentService) SaveAnswer(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error) {
	if m.saveAnswerFunc != nil {
		return m.saveAnswerFunc(userID, answerID, content)
	}
	return &dto.SaveAnswerResponse{}, nil
}

func (m *mockStudentService) GetSubmissionDetail(userID, submissionID int64) (*dto.StudentSubmissionDetailResponse, error) {
	if m.getSubmissionDetailFunc != nil {
		return m.getSubmissionDetailFunc(userID, submissionID)
	}
	return &dto.StudentSubmissionDetailResponse{}, nil
}

func setupStudentTestRouter(handler *StudentHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Mock middleware untuk set user_id
	r.Use(func(c *gin.Context) {
		c.Set("user_id", int64(1))
		c.Next()
	})

	r.GET("/dashboard", handler.GetDashboard)
	r.GET("/assignments", handler.ListAssignments)
	r.GET("/assignments/:id", handler.GetAssignmentDetail)
	r.POST("/assignments/:id/start", handler.StartAssignment)
	r.POST("/submissions/:id/submit", handler.SubmitSubmission)
	r.GET("/submissions/:id/result", handler.GetSubmissionResult)
	r.POST("/submissions/:id/events", handler.AppendActivityEvents)
	r.GET("/submissions/:id/workspace", handler.GetWorkspace)
	r.GET("/submissions/:id", handler.GetSubmissionDetail)
	r.PUT("/answers/:answerId", handler.SaveAnswer)

	return r
}

func TestStudentHandler_GetDashboard_Success(t *testing.T) {
	mockSvc := &mockStudentService{
		getDashboardFunc: func(userID int64) (*dto.StudentDashboardResponse, error) {
			return &dto.StudentDashboardResponse{
				NotStartedCount: 5,
				InProgressCount: 2,
				SubmittedCount:  3,
				GradedCount:     1,
				NearestDeadlines: []dto.NearestDeadline{
					{AssignmentID: 1, Title: "Tugas 1", SubjectName: "Matematika", DueAt: time.Now()},
				},
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	data := response["data"].(map[string]interface{})
	if data["not_started_count"].(float64) != 5 {
		t.Errorf("Expected not_started_count 5, got %v", data["not_started_count"])
	}
}

func TestStudentHandler_GetDashboard_StudentNotFound(t *testing.T) {
	mockSvc := &mockStudentService{
		getDashboardFunc: func(userID int64) (*dto.StudentDashboardResponse, error) {
			return nil, service.ErrStudentProfileNotFound
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
		t.Logf("Body: %s", w.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
	}

	if response["error"] != "STUDENT_NOT_FOUND" {
		t.Errorf("Expected error STUDENT_NOT_FOUND, got %v", response["error"])
	}
}

func TestStudentHandler_ListAssignments_Success(t *testing.T) {
	mockSvc := &mockStudentService{
		listAssignmentsFunc: func(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error) {
			score := 85.5
			return &dto.StudentAssignmentListResponse{
				Items: []dto.StudentAssignmentListItem{
					{
						ID:            1,
						Title:         "Tugas 1",
						SubjectName:   "Matematika",
						ClassName:     "XII RPL 1",
						Status:        "graded",
						QuestionCount: 5,
						Score:         &score,
					},
				},
				Total: 1,
				Page:  1,
				Limit: 20,
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments?status=graded&page=1&limit=20", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data := response["data"].(map[string]interface{})
	items := data["items"].([]interface{})

	if len(items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(items))
	}
}

func TestStudentHandler_ListAssignments_InvalidStatusFilter(t *testing.T) {
	mockSvc := &mockStudentService{
		listAssignmentsFunc: func(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error) {
			return nil, service.ErrInvalidStudentStatusFilter
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments?status=invalid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestStudentHandler_GetAssignmentDetail_Success(t *testing.T) {
	mockSvc := &mockStudentService{
		getAssignmentDetailFunc: func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
			timeLimit := 120
			return &dto.StudentAssignmentDetailResponse{
				ID:               1,
				Title:            "Tugas Test",
				TimeLimitMinutes: &timeLimit,
				Status:           "published",
				SubmissionStatus: "not_started",
				RecordingNotice:  "Aktivitas dicatat",
				Questions: []dto.StudentQuestionResponse{
					{ID: 1, OrderNo: 1, Type: "essay", Prompt: "Soal 1", Weight: 10.0},
				},
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data := response["data"].(map[string]interface{})
	if data["title"] != "Tugas Test" {
		t.Errorf("Expected title 'Tugas Test', got %v", data["title"])
	}

	questions := data["questions"].([]interface{})
	if len(questions) != 1 {
		t.Errorf("Expected 1 question, got %d", len(questions))
	}
}

func TestStudentHandler_GetAssignmentDetail_NotFound(t *testing.T) {
	mockSvc := &mockStudentService{
		getAssignmentDetailFunc: func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
			return nil, service.ErrAssignmentNotFound
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/999", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestStudentHandler_GetAssignmentDetail_NotAccessible(t *testing.T) {
	mockSvc := &mockStudentService{
		getAssignmentDetailFunc: func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
			return nil, service.ErrAssignmentNotAccessible
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status 403, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] != "FORBIDDEN" {
		t.Errorf("Expected error FORBIDDEN, got %v", response["error"])
	}
}

func TestStudentHandler_GetAssignmentDetail_NotAvailable(t *testing.T) {
	mockSvc := &mockStudentService{
		getAssignmentDetailFunc: func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
			return nil, service.ErrAssignmentNotAvailable
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status 403, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["error"] != "ASSIGNMENT_NOT_AVAILABLE" {
		t.Errorf("Expected error ASSIGNMENT_NOT_AVAILABLE, got %v", response["error"])
	}
}

func TestStudentHandler_GetAssignmentDetail_InvalidID(t *testing.T) {
	mockSvc := &mockStudentService{}
	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/invalid", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestStudentHandler_GetAssignmentDetail_InternalError(t *testing.T) {
	mockSvc := &mockStudentService{
		getAssignmentDetailFunc: func(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/assignments/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", w.Code)
	}
}
func TestStudentHandler_StartAssignment_Success(t *testing.T) {
	startedAt := time.Now()
	expiresAt := startedAt.Add(2 * time.Hour)
	gotConsent := false

	mockSvc := &mockStudentService{
		startAssignmentFunc: func(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error) {
			gotConsent = consent
			return &dto.StartAssignmentResponse{
				SubmissionID:     12,
				Status:           "in_progress",
				StartedAt:        startedAt,
				ExpiresAt:        expiresAt,
				RemainingSeconds: 7200,
				Questions: []dto.StudentStartedQuestion{
					{QuestionID: 1, AnswerID: 2, Type: "essay", Prompt: "Soal 1", Weight: 100},
				},
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/assignments/3/start", strings.NewReader(`{"consent":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}
	if !gotConsent {
		t.Error("Expected consent true to be passed to the service")
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
	}

	data := response["data"].(map[string]interface{})
	if data["submission_id"].(float64) != 12 {
		t.Errorf("Expected submission_id 12, got %v", data["submission_id"])
	}
	if data["status"] != "in_progress" {
		t.Errorf("Expected status in_progress, got %v", data["status"])
	}
	questions := data["questions"].([]interface{})
	if len(questions) != 1 {
		t.Fatalf("Expected 1 question, got %d", len(questions))
	}
	question := questions[0].(map[string]interface{})
	if question["answer_id"].(float64) != 2 {
		t.Errorf("Expected answer_id 2, got %v", question["answer_id"])
	}
}

func TestStudentHandler_StartAssignment_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"consent required", service.ErrConsentRequired, http.StatusBadRequest, "CONSENT_REQUIRED"},
		{"deadline passed", service.ErrDeadlinePassed, http.StatusBadRequest, "DEADLINE_PASSED"},
		{"already submitted", service.ErrAlreadySubmitted, http.StatusConflict, "ALREADY_SUBMITTED"},
		{"submission not found", service.ErrSubmissionNotFound, http.StatusNotFound, "SUBMISSION_NOT_FOUND"},
		{"assignment not available", service.ErrAssignmentNotAvailable, http.StatusForbidden, "ASSIGNMENT_NOT_AVAILABLE"},
		{"not accessible", service.ErrAssignmentNotAccessible, http.StatusForbidden, "FORBIDDEN"},
		{"assignment not found", service.ErrAssignmentNotFound, http.StatusNotFound, "ASSIGNMENT_NOT_FOUND"},
		{"student not found", service.ErrStudentProfileNotFound, http.StatusNotFound, "STUDENT_NOT_FOUND"},
		{"internal error", errors.New("database error"), http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := &mockStudentService{
				startAssignmentFunc: func(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error) {
					return nil, tc.err
				},
			}

			handler := NewStudentHandler(mockSvc)
			router := setupStudentTestRouter(handler)

			req := httptest.NewRequest(http.MethodPost, "/assignments/1/start", strings.NewReader(`{"consent":true}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("Expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}

			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
			}
			if response["error"] != tc.wantCode {
				t.Errorf("Expected error %s, got %v", tc.wantCode, response["error"])
			}
		})
	}
}

func TestStudentHandler_StartAssignment_InvalidID(t *testing.T) {
	handler := NewStudentHandler(&mockStudentService{})
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/assignments/invalid/start", strings.NewReader(`{"consent":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestStudentHandler_StartAssignment_InvalidBody(t *testing.T) {
	handler := NewStudentHandler(&mockStudentService{})
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/assignments/1/start", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	if response["error"] != "VALIDATION_ERROR" {
		t.Errorf("Expected error VALIDATION_ERROR, got %v", response["error"])
	}
}

func TestStudentHandler_SubmitSubmission_Success(t *testing.T) {
	submittedAt := time.Now()
	mockSvc := &mockStudentService{
		submitSubmissionFunc: func(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error) {
			if userID != 1 || submissionID != 12 {
				t.Errorf("Unexpected args: userID=%d submissionID=%d", userID, submissionID)
			}
			return &dto.SubmitSubmissionResponse{
				SubmissionID:    12,
				Status:          "submitted",
				SubmittedAt:     submittedAt,
				TotalScore:      40,
				AutoGradedCount: 2,
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/submissions/12/submit", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
	}

	data := response["data"].(map[string]interface{})
	if data["submission_id"].(float64) != 12 {
		t.Errorf("Expected submission_id 12, got %v", data["submission_id"])
	}
	if data["status"] != "submitted" {
		t.Errorf("Expected status submitted, got %v", data["status"])
	}
	if data["total_score"].(float64) != 40 {
		t.Errorf("Expected total_score 40, got %v", data["total_score"])
	}
	if data["auto_graded_count"].(float64) != 2 {
		t.Errorf("Expected auto_graded_count 2, got %v", data["auto_graded_count"])
	}
}

func TestStudentHandler_SubmitSubmission_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not found", service.ErrSubmissionNotFound, http.StatusNotFound, "SUBMISSION_NOT_FOUND"},
		{"forbidden", service.ErrSubmissionForbidden, http.StatusForbidden, "FORBIDDEN"},
		{"already submitted", service.ErrAlreadySubmitted, http.StatusConflict, "ALREADY_SUBMITTED"},
		{"locked", service.ErrSubmissionLocked, http.StatusConflict, "SUBMISSION_LOCKED"},
		{"internal", errors.New("database error"), http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := &mockStudentService{
				submitSubmissionFunc: func(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error) {
					return nil, tc.err
				},
			}

			handler := NewStudentHandler(mockSvc)
			router := setupStudentTestRouter(handler)

			req := httptest.NewRequest(http.MethodPost, "/submissions/12/submit", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("Expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}

			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
			}
			if response["error"] != tc.wantCode {
				t.Errorf("Expected error %s, got %v", tc.wantCode, response["error"])
			}
		})
	}
}

func TestStudentHandler_SubmitSubmission_InvalidID(t *testing.T) {
	handler := NewStudentHandler(&mockStudentService{})
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/submissions/abc/submit", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	if response["error"] != "VALIDATION_ERROR" {
		t.Errorf("Expected error VALIDATION_ERROR, got %v", response["error"])
	}
}

func TestStudentHandler_GetSubmissionResult_Success(t *testing.T) {
	gradedAt := time.Now()
	content := "O(log n)"
	feedback := "Tepat"
	mockSvc := &mockStudentService{
		getSubmissionResultFunc: func(userID, submissionID int64) (*dto.SubmissionResultResponse, error) {
			if userID != 1 || submissionID != 12 {
				t.Errorf("Unexpected args: userID=%d submissionID=%d", userID, submissionID)
			}
			return &dto.SubmissionResultResponse{
				SubmissionID:    12,
				Status:          "graded",
				TotalScore:      40,
				GeneralFeedback: strPtrHandler("Kerja bagus"),
				GradedAt:        &gradedAt,
				Answers: []dto.SubmissionResultAnswer{
					{
						QuestionID: 1,
						Prompt:     "Kompleksitas?",
						Type:       "short",
						Weight:     40,
						Content:    &content,
						Score:      float64PtrHandler(40),
						Feedback:   &feedback,
						AutoGraded: true,
					},
				},
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/submissions/12/result", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
	}

	data := response["data"].(map[string]interface{})
	if data["submission_id"].(float64) != 12 {
		t.Errorf("Expected submission_id 12, got %v", data["submission_id"])
	}
	if data["status"] != "graded" {
		t.Errorf("Expected status graded, got %v", data["status"])
	}
	answers := data["answers"].([]interface{})
	if len(answers) != 1 {
		t.Fatalf("Expected 1 answer, got %d", len(answers))
	}
	answer := answers[0].(map[string]interface{})
	if answer["question_id"].(float64) != 1 {
		t.Errorf("Expected question_id 1, got %v", answer["question_id"])
	}
	if answer["auto_graded"] != true {
		t.Errorf("Expected auto_graded true, got %v", answer["auto_graded"])
	}
	if _, exists := answer["answer_key"]; exists {
		t.Error("answer_key must not be exposed")
	}
}

func TestStudentHandler_GetSubmissionResult_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not found", service.ErrSubmissionNotFound, http.StatusNotFound, "SUBMISSION_NOT_FOUND"},
		{"forbidden", service.ErrSubmissionForbidden, http.StatusForbidden, "FORBIDDEN"},
		{"not submitted", service.ErrNotSubmitted, http.StatusBadRequest, "NOT_SUBMITTED"},
		{"internal", errors.New("database error"), http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := &mockStudentService{
				getSubmissionResultFunc: func(userID, submissionID int64) (*dto.SubmissionResultResponse, error) {
					return nil, tc.err
				},
			}

			handler := NewStudentHandler(mockSvc)
			router := setupStudentTestRouter(handler)

			req := httptest.NewRequest(http.MethodGet, "/submissions/12/result", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("Expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}

			var response map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to unmarshal: %v, body: %s", err, w.Body.String())
			}
			if response["error"] != tc.wantCode {
				t.Errorf("Expected error %s, got %v", tc.wantCode, response["error"])
			}
		})
	}
}

func TestStudentHandler_GetSubmissionResult_InvalidID(t *testing.T) {
	handler := NewStudentHandler(&mockStudentService{})
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/submissions/abc/result", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	if response["error"] != "VALIDATION_ERROR" {
		t.Errorf("Expected error VALIDATION_ERROR, got %v", response["error"])
	}
}

func strPtrHandler(value string) *string { return &value }

func float64PtrHandler(value float64) *float64 { return &value }

func TestStudentHandler_AppendActivityEvents_Success(t *testing.T) {
	mockSvc := &mockStudentService{
		appendActivityEventsFunc: func(userID, submissionID int64, request dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error) {
			if userID != 1 || submissionID != 12 {
				t.Fatalf("unexpected user/submission IDs: %d/%d", userID, submissionID)
			}
			if len(request.Events) != 1 || request.Events[0].Seq != 1 {
				t.Fatalf("unexpected event request: %+v", request)
			}
			return &dto.ActivityEventBatchResponse{Accepted: 1, LastSeq: 1}, nil
		},
	}
	router := setupStudentTestRouter(NewStudentHandler(mockSvc))
	req := httptest.NewRequest(http.MethodPost, "/submissions/12/events", strings.NewReader(
		`{"events":[{"seq":1,"type":"type","answer_id":null,"client_offset_ms":10,"payload":{"position":0,"text":"x","length":1}}]}`,
	))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var responseBody map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &responseBody); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data := responseBody["data"].(map[string]any)
	if data["accepted"].(float64) != 1 || data["last_seq"].(float64) != 1 {
		t.Errorf("unexpected response data: %+v", data)
	}
}

func TestStudentHandler_AppendActivityEvents_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"invalid sequence", service.ErrInvalidActivitySequence, http.StatusBadRequest, "INVALID_SEQ"},
		{"invalid type", service.ErrInvalidActivityType, http.StatusBadRequest, "INVALID_EVENT_TYPE"},
		{"large payload", service.ErrActivityPayloadTooLarge, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE"},
		{"large batch", service.ErrActivityBatchTooLarge, http.StatusRequestEntityTooLarge, "BATCH_TOO_LARGE"},
		{"submission not found", service.ErrSubmissionNotFound, http.StatusNotFound, "SUBMISSION_NOT_FOUND"},
		{"forbidden", service.ErrSubmissionForbidden, http.StatusForbidden, "FORBIDDEN"},
		{"locked", service.ErrSubmissionLocked, http.StatusConflict, "SUBMISSION_LOCKED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := &mockStudentService{
				appendActivityEventsFunc: func(int64, int64, dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error) {
					return nil, tc.err
				},
			}
			router := setupStudentTestRouter(NewStudentHandler(mockSvc))
			req := httptest.NewRequest(http.MethodPost, "/submissions/12/events", strings.NewReader(`{"events":[]}`))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tc.wantStatus, recorder.Code, recorder.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body["error"] != tc.wantCode {
				t.Errorf("expected error %q, got %v", tc.wantCode, body["error"])
			}
		})
	}
}

func TestStudentHandler_AppendActivityEvents_InvalidRequest(t *testing.T) {
	handler := NewStudentHandler(&mockStudentService{})
	router := setupStudentTestRouter(handler)
	for _, target := range []string{"/submissions/not-a-number/events", "/submissions/0/events"} {
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(`{"events":[]}`))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", target, recorder.Code)
		}
	}
}

func TestStudentHandler_GetWorkspace_Success(t *testing.T) {
	content := "jawaban"
	mockSvc := &mockStudentService{
		getWorkspaceFunc: func(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error) {
			return &dto.StudentWorkspaceResponse{
				SubmissionID:     submissionID,
				AssignmentID:     3,
				Title:            "Tugas 1",
				Status:           "in_progress",
				RemainingSeconds: 1800,
				Questions: []dto.WorkspaceQuestion{
					{QuestionID: 7, AnswerID: 70, Type: "essay", Prompt: "Soal 1", Weight: 100, Content: &content},
				},
			}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/submissions/55/workspace", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var response struct {
		Data dto.StudentWorkspaceResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if response.Data.SubmissionID != 55 || len(response.Data.Questions) != 1 {
		t.Errorf("data workspace tidak sesuai: %+v", response.Data)
	}
	if response.Data.Questions[0].AnswerID != 70 || response.Data.Questions[0].Content == nil {
		t.Errorf("jawaban tersimpan tidak ikut dikirim: %+v", response.Data.Questions[0])
	}
}

func TestStudentHandler_GetWorkspace_Forbidden(t *testing.T) {
	mockSvc := &mockStudentService{
		getWorkspaceFunc: func(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error) {
			return nil, service.ErrSubmissionForbidden
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/submissions/55/workspace", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
	if !containsStudentErrorCode(w.Body.String(), "FORBIDDEN") {
		t.Errorf("kode FORBIDDEN tidak ditemukan: %s", w.Body.String())
	}
}

func TestStudentHandler_SaveAnswer_Success(t *testing.T) {
	mockSvc := &mockStudentService{
		saveAnswerFunc: func(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error) {
			if content == nil {
				t.Fatal("content harus diteruskan ke service")
			}
			return &dto.SaveAnswerResponse{AnswerID: answerID, Length: len(*content), SavedAt: time.Now()}, nil
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPut, "/answers/70", strings.NewReader(`{"content":"jawaban"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var response struct {
		Data dto.SaveAnswerResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if response.Data.AnswerID != 70 || response.Data.Length != 7 {
		t.Errorf("data simpan jawaban tidak sesuai: %+v", response.Data)
	}
}

func TestStudentHandler_SaveAnswer_ErrorMapping(t *testing.T) {
	tests := []struct {
		name     string
		svcErr   error
		wantHTTP int
		wantCode string
	}{
		{"jawaban tidak ditemukan", service.ErrAnswerNotFound, http.StatusNotFound, "ANSWER_NOT_FOUND"},
		{"pengerjaan terkunci", service.ErrSubmissionLocked, http.StatusConflict, "SUBMISSION_LOCKED"},
		{"waktu habis", service.ErrTimeExpired, http.StatusBadRequest, "TIME_EXPIRED"},
		{"konten terlalu besar", service.ErrContentTooLarge, http.StatusRequestEntityTooLarge, "CONTENT_TOO_LARGE"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := &mockStudentService{
				saveAnswerFunc: func(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error) {
					return nil, tc.svcErr
				},
			}
			handler := NewStudentHandler(mockSvc)
			router := setupStudentTestRouter(handler)

			req := httptest.NewRequest(http.MethodPut, "/answers/70", strings.NewReader(`{"content":"x"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.wantHTTP {
				t.Errorf("expected %d, got %d", tc.wantHTTP, w.Code)
			}
			if !containsStudentErrorCode(w.Body.String(), tc.wantCode) {
				t.Errorf("kode %s tidak ditemukan: %s", tc.wantCode, w.Body.String())
			}
		})
	}
}

func TestStudentHandler_SaveAnswer_MissingContent(t *testing.T) {
	mockSvc := &mockStudentService{
		saveAnswerFunc: func(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error) {
			return nil, service.ErrAnswerContentAbsent
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodPut, "/answers/70", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// containsStudentErrorCode memeriksa nilai field "error" pada respons standar.
func containsStudentErrorCode(body, code string) bool {
	return strings.Contains(body, `"`+code+`"`)
}

func TestStudentHandler_GetSubmissionDetail_NotFound(t *testing.T) {
	mockSvc := &mockStudentService{
		getSubmissionDetailFunc: func(userID, submissionID int64) (*dto.StudentSubmissionDetailResponse, error) {
			return nil, service.ErrSubmissionNotFound
		},
	}

	handler := NewStudentHandler(mockSvc)
	router := setupStudentTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/submissions/404", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
	if !containsStudentErrorCode(w.Body.String(), "SUBMISSION_NOT_FOUND") {
		t.Errorf("kode SUBMISSION_NOT_FOUND tidak ditemukan: %s", w.Body.String())
	}
}
