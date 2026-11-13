package handler_test

import (
	"encoding/json"
	"errors"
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

type mockTeacherServiceForHandler struct {
	dashboard       *service.TeacherDashboardResponse
	dashboardErr    error
	dashboardUserID int64

	classes       *service.TeacherClassListResponse
	classesErr    error
	classesUserID int64

	detail       *service.TeacherClassDetailResponse
	detailErr    error
	detailUserID int64
	detailClass  int64

	assignmentDetailErr error
	createdRequest      *dto.CreateAssignmentRequest

	submissionList      *dto.TeacherSubmissionListResponse
	submissionListErr   error
	submissionDetail    *dto.TeacherSubmissionDetailResponse
	submissionDetailErr error
	submissionReplay    *dto.TeacherSubmissionReplayResponse
	submissionReplayErr error
	replayAnswerID      *int64
	replayAfterSeq      int
	replayLimit         int
	submissionTimeline  *dto.TeacherSubmissionTimelineResponse
	submissionTimeErr   error
	gradeResult         *dto.GradeSubmissionResponse
	gradeErr            error
	gradeRequest        dto.GradeSubmissionRequest
	autoGradeResult     *dto.AutoGradeSubmissionResponse
	autoGradeErr        error
	exportErr           error
	exportAssignmentID  int64
}

func (m *mockTeacherServiceForHandler) GetDashboard(userID int64) (*service.TeacherDashboardResponse, error) {
	m.dashboardUserID = userID
	if m.dashboardErr != nil {
		return nil, m.dashboardErr
	}
	if m.dashboard != nil {
		return m.dashboard, nil
	}
	return &service.TeacherDashboardResponse{NearestDeadlines: []service.TeacherDeadlineItem{}}, nil
}

func (m *mockTeacherServiceForHandler) ListClasses(userID int64) (*service.TeacherClassListResponse, error) {
	m.classesUserID = userID
	if m.classesErr != nil {
		return nil, m.classesErr
	}
	if m.classes != nil {
		return m.classes, nil
	}
	return &service.TeacherClassListResponse{Items: []service.TeacherClassListItem{}}, nil
}

// BE-08 stubs - just return nil/empty to satisfy interface
func (m *mockTeacherServiceForHandler) ListAssignments(userID int64, statusFilter *string, classIDFilter *int64, page, limit int) (*service.AssignmentListResponse, error) {
	return &service.AssignmentListResponse{Items: []dto.AssignmentListItem{}}, nil
}

func (m *mockTeacherServiceForHandler) GetAssignmentDetail(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	return nil, m.assignmentDetailErr
}

func (m *mockTeacherServiceForHandler) GetAssignmentDefaults() *dto.AssignmentDefaultsResponse {
	return &dto.AssignmentDefaultsResponse{}
}

func (m *mockTeacherServiceForHandler) CreateAssignment(userID int64, req *dto.CreateAssignmentRequest) (*dto.AssignmentDetailResponse, error) {
	m.createdRequest = req
	return &dto.AssignmentDetailResponse{ID: 1}, nil
}

func (m *mockTeacherServiceForHandler) UpdateAssignment(userID, assignmentID int64, req *dto.UpdateAssignmentRequest) (*dto.AssignmentDetailResponse, error) {
	return nil, nil
}

func (m *mockTeacherServiceForHandler) DeleteAssignment(userID, assignmentID int64) error {
	return nil
}

func (m *mockTeacherServiceForHandler) PublishAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	return nil, nil
}

func (m *mockTeacherServiceForHandler) CloseAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	return nil, nil
}

func (m *mockTeacherServiceForHandler) ListAssignmentSubmissions(userID, assignmentID int64, statusFilter *string, search string, page, limit int) (*dto.TeacherSubmissionListResponse, error) {
	if m.submissionListErr != nil {
		return nil, m.submissionListErr
	}
	if m.submissionList != nil {
		return m.submissionList, nil
	}
	return &dto.TeacherSubmissionListResponse{Items: []dto.TeacherSubmissionListItem{}}, nil
}

func (m *mockTeacherServiceForHandler) GetSubmissionDetail(userID, submissionID int64) (*dto.TeacherSubmissionDetailResponse, error) {
	if m.submissionDetailErr != nil {
		return nil, m.submissionDetailErr
	}
	if m.submissionDetail != nil {
		return m.submissionDetail, nil
	}
	return &dto.TeacherSubmissionDetailResponse{}, nil
}

func (m *mockTeacherServiceForHandler) GetSubmissionReplay(userID, submissionID int64, answerID *int64, afterSeq, limit int) (*dto.TeacherSubmissionReplayResponse, error) {
	m.replayAnswerID = answerID
	m.replayAfterSeq = afterSeq
	m.replayLimit = limit
	if m.submissionReplayErr != nil {
		return nil, m.submissionReplayErr
	}
	if m.submissionReplay != nil {
		return m.submissionReplay, nil
	}
	return &dto.TeacherSubmissionReplayResponse{SubmissionID: submissionID}, nil
}

func (m *mockTeacherServiceForHandler) GetSubmissionTimeline(userID, submissionID int64) (*dto.TeacherSubmissionTimelineResponse, error) {
	if m.submissionTimeErr != nil {
		return nil, m.submissionTimeErr
	}
	if m.submissionTimeline != nil {
		return m.submissionTimeline, nil
	}
	return &dto.TeacherSubmissionTimelineResponse{Items: []dto.TeacherSubmissionTimelineItem{}}, nil
}

func (m *mockTeacherServiceForHandler) GradeSubmission(userID, submissionID int64, request dto.GradeSubmissionRequest) (*dto.GradeSubmissionResponse, error) {
	m.gradeRequest = request
	if m.gradeErr != nil {
		return nil, m.gradeErr
	}
	if m.gradeResult != nil {
		return m.gradeResult, nil
	}
	return &dto.GradeSubmissionResponse{SubmissionID: submissionID}, nil
}

func (m *mockTeacherServiceForHandler) AutoGradeSubmission(userID, submissionID int64) (*dto.AutoGradeSubmissionResponse, error) {
	if m.autoGradeErr != nil {
		return nil, m.autoGradeErr
	}
	if m.autoGradeResult != nil {
		return m.autoGradeResult, nil
	}
	return &dto.AutoGradeSubmissionResponse{Answers: []dto.GradedSubmissionAnswer{}}, nil
}

func (m *mockTeacherServiceForHandler) ExportAssignmentGrades(userID, assignmentID int64) ([]byte, error) {
	m.exportAssignmentID = assignmentID
	if m.exportErr != nil {
		return nil, m.exportErr
	}
	return []byte("csv"), nil
}

func (m *mockTeacherServiceForHandler) GetClassDetail(userID, classID int64) (*service.TeacherClassDetailResponse, error) {
	m.detailUserID = userID
	m.detailClass = classID
	if m.detailErr != nil {
		return nil, m.detailErr
	}
	if m.detail != nil {
		return m.detail, nil
	}
	return &service.TeacherClassDetailResponse{
		Subjects:    []service.TeacherClassSubjectItem{},
		Students:    []service.TeacherClassStudentItem{},
		Assignments: []service.TeacherClassAssignmentItem{},
	}, nil
}

// SetAIReferenceGenerator mengisi hook BE-24; mock tidak memakainya.
func (m *mockTeacherServiceForHandler) SetAIReferenceGenerator(generator service.AIReferenceGenerator) {
}

// setupTeacherHandlerTest memasang handler dengan ID akun guru 11 di context.
// Middleware auth/role tidak ikut dipasang; pengecekannya dites lewat Bruno.
func setupTeacherHandlerTest(mock *mockTeacherServiceForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	h := handler.NewTeacherHandler(mock)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserID, int64(11))
		c.Next()
	})
	r.GET("/api/v1/teacher/dashboard", h.Dashboard)
	r.GET("/api/v1/teacher/classes", h.ListClasses)
	r.GET("/api/v1/teacher/classes/:id", h.GetClassByID)
	r.GET("/api/v1/teacher/assignments", h.ListAssignments)
	r.POST("/api/v1/teacher/assignments", h.CreateAssignment)
	r.GET("/api/v1/teacher/assignments/:id", h.GetAssignmentByID)
	r.GET("/api/v1/teacher/assignments/:id/submissions", h.ListAssignmentSubmissions)
	r.GET("/api/v1/teacher/submissions/:id", h.GetSubmissionDetail)
	r.GET("/api/v1/teacher/submissions/:id/replay", h.GetSubmissionReplay)
	r.GET("/api/v1/teacher/submissions/:id/timeline", h.GetSubmissionTimeline)
	r.PUT("/api/v1/teacher/submissions/:id/grade", h.GradeSubmission)
	r.POST("/api/v1/teacher/submissions/:id/auto-grade", h.AutoGradeSubmission)
	r.GET("/api/v1/teacher/assignments/:id/export.csv", h.ExportAssignmentGrades)
	return r
}

func TestTeacherHandler_DashboardSuccess(t *testing.T) {
	dueAt := time.Date(2026, 11, 5, 23, 59, 0, 0, time.UTC)
	mock := &mockTeacherServiceForHandler{
		dashboard: &service.TeacherDashboardResponse{
			ClassCount:         2,
			AssignmentCount:    5,
			SubmittedCount:     12,
			GradedCount:        9,
			PendingReviewCount: 3,
			NearestDeadlines: []service.TeacherDeadlineItem{{
				AssignmentID: 21,
				Title:        "Kuis Aljabar",
				ClassName:    "XI RPL 1",
				DueAt:        dueAt,
			}},
		},
	}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/dashboard", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if mock.dashboardUserID != 11 {
		t.Errorf("Ekspektasi userID 11, didapat %d", mock.dashboardUserID)
	}

	var response struct {
		Success bool                             `json:"success"`
		Data    service.TeacherDashboardResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if !response.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if response.Data.ClassCount != 2 || response.Data.PendingReviewCount != 3 {
		t.Errorf("Angka ringkasan tidak sesuai: %+v", response.Data)
	}
	if len(response.Data.NearestDeadlines) != 1 || response.Data.NearestDeadlines[0].AssignmentID != 21 {
		t.Errorf("Data tenggat tidak sesuai: %+v", response.Data.NearestDeadlines)
	}
}

func TestTeacherHandler_ListClassesSuccess(t *testing.T) {
	mock := &mockTeacherServiceForHandler{
		classes: &service.TeacherClassListResponse{
			Items: []service.TeacherClassListItem{{
				ID:              3,
				Name:            "XI RPL 1",
				SubjectID:       4,
				SubjectName:     "Matematika",
				StudentCount:    28,
				AssignmentCount: 6,
			}},
		},
	}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/classes", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if mock.classesUserID != 11 {
		t.Errorf("Ekspektasi userID 11, didapat %d", mock.classesUserID)
	}

	var response struct {
		Success bool                             `json:"success"`
		Data    service.TeacherClassListResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if !response.Success || len(response.Data.Items) != 1 {
		t.Fatalf("Respons daftar kelas tidak sesuai: %+v", response)
	}
	if response.Data.Items[0].Name != "XI RPL 1" || response.Data.Items[0].StudentCount != 28 {
		t.Errorf("Data kelas tidak sesuai: %+v", response.Data.Items[0])
	}
}

func TestTeacherHandler_GetClassByIDSuccess(t *testing.T) {
	dueAt := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	mock := &mockTeacherServiceForHandler{
		detail: &service.TeacherClassDetailResponse{
			ID:   3,
			Name: "XI RPL 1",
			Subjects: []service.TeacherClassSubjectItem{{
				ClassSubjectID: 9,
				SubjectID:      4,
				SubjectName:    "Matematika",
			}},
			Students: []service.TeacherClassStudentItem{{
				ID: 15, Name: "Dina", Email: "dina@example.test", IsActive: false,
			}},
			Assignments: []service.TeacherClassAssignmentItem{{
				ID: 21, Title: "Kuis Aljabar", Status: "published", DueAt: dueAt,
			}},
		},
	}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/classes/3", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if mock.detailUserID != 11 || mock.detailClass != 3 {
		t.Errorf("ID yang diteruskan tidak sesuai: user=%d class=%d", mock.detailUserID, mock.detailClass)
	}

	var response struct {
		Success bool                               `json:"success"`
		Data    service.TeacherClassDetailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ID != 3 || response.Data.Name != "XI RPL 1" {
		t.Fatalf("Data kelas tidak sesuai: %+v", response.Data)
	}
	if len(response.Data.Students) != 1 || response.Data.Students[0].Email != "dina@example.test" {
		t.Errorf("Data siswa tidak sesuai: %+v", response.Data.Students)
	}
	if len(response.Data.Assignments) != 1 || response.Data.Assignments[0].Title != "Kuis Aljabar" {
		t.Errorf("Data tugas tidak sesuai: %+v", response.Data.Assignments)
	}
}

func TestTeacherHandler_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		mock       *mockTeacherServiceForHandler
		wantStatus int
		wantCode   string
	}{
		{
			name:       "profil guru tidak ada",
			path:       "/api/v1/teacher/dashboard",
			mock:       &mockTeacherServiceForHandler{dashboardErr: service.ErrTeacherProfileNotFound},
			wantStatus: http.StatusForbidden,
			wantCode:   "FORBIDDEN",
		},
		{
			name:       "kelas tidak ada",
			path:       "/api/v1/teacher/classes/99",
			mock:       &mockTeacherServiceForHandler{detailErr: service.ErrClassNotFound},
			wantStatus: http.StatusNotFound,
			wantCode:   "CLASS_NOT_FOUND",
		},
		{
			name:       "bukan kelas guru",
			path:       "/api/v1/teacher/classes/3",
			mock:       &mockTeacherServiceForHandler{detailErr: service.ErrTeacherNotInClass},
			wantStatus: http.StatusForbidden,
			wantCode:   "FORBIDDEN",
		},
		{
			name:       "ID kelas bukan angka",
			path:       "/api/v1/teacher/classes/abc",
			mock:       &mockTeacherServiceForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "database error",
			path:       "/api/v1/teacher/classes",
			mock:       &mockTeacherServiceForHandler{classesErr: errors.New("koneksi database putus")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTeacherHandlerTest(tt.mock)

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !containsCode(rec.Body.String(), tt.wantCode) {
				t.Errorf("Kode error %q tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestTeacherHandler_AssignmentErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "tugas tidak ada", err: service.ErrAssignmentNotFound, wantStatus: http.StatusNotFound, wantCode: "ASSIGNMENT_NOT_FOUND"},
		{name: "tugas bukan milik guru", err: service.ErrAssignmentForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{assignmentDetailErr: tt.err})

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/99", nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !containsCode(rec.Body.String(), tt.wantCode) {
				t.Errorf("Kode error %q tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestTeacherHandler_CreateAssignment_AllowsZeroPasteMedium(t *testing.T) {
	mock := &mockTeacherServiceForHandler{}
	r := setupTeacherHandlerTest(mock)

	body := `{
		"class_id": 3,
		"title": "Kuis",
		"due_at": "` + time.Now().Add(24*time.Hour).Format(time.RFC3339) + `",
		"paste_high": 70,
		"paste_medium": 0,
		"questions": [{"order_no": 1, "type": "essay", "prompt": "Soal", "weight": 100}]
	}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/teacher/assignments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Ekspektasi HTTP 201, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if mock.createdRequest == nil || mock.createdRequest.PasteMedium != 0 {
		t.Fatalf("Ekspektasi paste_medium 0 diterima, didapat: %+v", mock.createdRequest)
	}
}

func TestTeacherHandler_ListAssignmentsInvalidClassID(t *testing.T) {
	r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments?class_id=abc", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Ekspektasi HTTP 400, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if !containsCode(rec.Body.String(), "VALIDATION_ERROR") {
		t.Errorf("Kode VALIDATION_ERROR tidak ditemukan: %s", rec.Body.String())
	}
}

func TestTeacherHandler_MissingSessionIsUnauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewTeacherHandler(&mockTeacherServiceForHandler{})

	r := gin.New()
	r.GET("/api/v1/teacher/dashboard", h.Dashboard)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/dashboard", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("Ekspektasi HTTP 401, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if !containsCode(rec.Body.String(), "UNAUTHENTICATED") {
		t.Errorf("Kode UNAUTHENTICATED tidak ditemukan: %s", rec.Body.String())
	}
}

// containsCode memeriksa nilai field "error" pada respons standar.
func containsCode(body, code string) bool {
	return strings.Contains(body, `"`+code+`"`)
}

func TestTeacherHandler_ListAssignmentSubmissionsSuccess(t *testing.T) {
	score := 72.5
	submissionID := int64(100)
	mock := &mockTeacherServiceForHandler{
		submissionList: &dto.TeacherSubmissionListResponse{
			Items: []dto.TeacherSubmissionListItem{{
				SubmissionID: &submissionID,
				StudentID:    5,
				StudentName:  "Andi",
				Status:       "submitted",
				TotalScore:   &score,
				PasteRatio:   0.85,
				PasteCount:   2,
				TypingCPM:    120,
				TabLeaves:    1,
				Level:        "tinggi",
			}},
			Total: 1,
			Page:  1,
			Limit: 20,
		},
	}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/3/submissions?status=submitted", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Data dto.TeacherSubmissionListResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if response.Data.Total != 1 || len(response.Data.Items) != 1 {
		t.Fatalf("Jumlah baris tidak sesuai: %+v", response.Data)
	}
	if response.Data.Items[0].Level != "tinggi" || response.Data.Items[0].PasteRatio != 0.85 {
		t.Errorf("Metrik tidak sesuai: %+v", response.Data.Items[0])
	}
}

func TestTeacherHandler_ListAssignmentSubmissionsForbidden(t *testing.T) {
	mock := &mockTeacherServiceForHandler{submissionListErr: service.ErrAssignmentForbidden}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/3/submissions", nil))

	if rec.Code != http.StatusForbidden {
		t.Errorf("Ekspektasi HTTP 403, didapat %d", rec.Code)
	}
	if !containsCode(rec.Body.String(), "FORBIDDEN") {
		t.Errorf("Kode FORBIDDEN tidak ditemukan: %s", rec.Body.String())
	}
}

func TestTeacherHandler_GetSubmissionDetailSuccess(t *testing.T) {
	mock := &mockTeacherServiceForHandler{
		submissionDetail: &dto.TeacherSubmissionDetailResponse{
			SubmissionID: 100,
			Student:      dto.TeacherSubmissionStudent{ID: 5, Name: "Andi", Email: "andi@example.test"},
			Assignment:   dto.TeacherSubmissionAssignment{ID: 3, Title: "Tugas 1"},
			Status:       "submitted",
			Metrics:      dto.TeacherSubmissionMetrics{PasteRatio: 0.2, PasteCount: 1, TabLeaves: 2},
			Level:        "rendah",
			LevelReason:  "Sebagian besar teks jawaban diketik sendiri.",
		},
	}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/submissions/100", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}

	var response struct {
		Data dto.TeacherSubmissionDetailResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if response.Data.Student.Name != "Andi" || response.Data.Level != "rendah" {
		t.Errorf("Detail pengerjaan tidak sesuai: %+v", response.Data)
	}
}

func TestTeacherHandler_GetSubmissionDetailNotFound(t *testing.T) {
	mock := &mockTeacherServiceForHandler{submissionDetailErr: service.ErrSubmissionNotFound}
	r := setupTeacherHandlerTest(mock)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/submissions/404", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("Ekspektasi HTTP 404, didapat %d", rec.Code)
	}
	if !containsCode(rec.Body.String(), "SUBMISSION_NOT_FOUND") {
		t.Errorf("Kode SUBMISSION_NOT_FOUND tidak ditemukan: %s", rec.Body.String())
	}
}

func TestTeacherHandler_GetSubmissionReplaySuccess(t *testing.T) {
	answerID := int64(22)
	mock := &mockTeacherServiceForHandler{
		submissionReplay: &dto.TeacherSubmissionReplayResponse{
			SubmissionID: 100,
			Answers:      []dto.TeacherSubmissionReplayAnswer{{AnswerID: answerID, QuestionID: 3, Type: "essay"}},
			Events:       []dto.TeacherSubmissionReplayEvent{{Seq: 2, Type: "paste", AnswerID: &answerID}},
		},
	}
	r := setupTeacherHandlerTest(mock)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/submissions/100/replay?answer_id=22&after_seq=3&limit=10", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if mock.replayAnswerID == nil || *mock.replayAnswerID != answerID {
		t.Fatalf("answer_id harus diteruskan ke service, didapat %v", mock.replayAnswerID)
	}
	if mock.replayAfterSeq != 3 || mock.replayLimit != 10 {
		t.Fatalf("after_seq/limit harus diteruskan ke service, didapat %d/%d", mock.replayAfterSeq, mock.replayLimit)
	}
	var response struct {
		Data dto.TeacherSubmissionReplayResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if response.Data.SubmissionID != 100 || len(response.Data.Answers) != 1 || len(response.Data.Events) != 1 {
		t.Fatalf("respons replay tidak sesuai: %+v", response.Data)
	}
}

func TestTeacherHandler_GetSubmissionReplayValidatesQueryAndMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		serviceErr error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid answer id", path: "/api/v1/teacher/submissions/100/replay?answer_id=abc", wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "invalid after seq", path: "/api/v1/teacher/submissions/100/replay?after_seq=-1", wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "invalid limit", path: "/api/v1/teacher/submissions/100/replay?limit=0", wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "missing answer", path: "/api/v1/teacher/submissions/100/replay?answer_id=22", serviceErr: service.ErrTeacherAnswerNotFound, wantStatus: http.StatusNotFound, wantCode: "ANSWER_NOT_FOUND"},
		{name: "short question", path: "/api/v1/teacher/submissions/100/replay?answer_id=22", serviceErr: service.ErrReplayQuestionNotSupported, wantStatus: http.StatusBadRequest, wantCode: "REPLAY_UNAVAILABLE"},
		{name: "other teacher submission", path: "/api/v1/teacher/submissions/100/replay", serviceErr: service.ErrTeacherSubmissionForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{submissionReplayErr: tt.serviceErr})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !containsCode(rec.Body.String(), tt.wantCode) {
				t.Errorf("Kode %s tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestTeacherHandler_GetSubmissionTimelineSuccess(t *testing.T) {
	mock := &mockTeacherServiceForHandler{
		submissionTimeline: &dto.TeacherSubmissionTimelineResponse{
			Items: []dto.TeacherSubmissionTimelineItem{{Type: "tab_hidden", Label: "Meninggalkan tab", DurationMs: 40000}},
		},
	}
	r := setupTeacherHandlerTest(mock)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/submissions/100/timeline", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Data dto.TeacherSubmissionTimelineResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if len(response.Data.Items) != 1 || response.Data.Items[0].DurationMs != 40000 {
		t.Fatalf("respons linimasa tidak sesuai: %+v", response.Data)
	}
}

func TestTeacherHandler_GradeSubmissionSuccess(t *testing.T) {
	score := 8.0
	feedback := "Langkahnya sudah benar."
	generalFeedback := "Bagus."
	mock := &mockTeacherServiceForHandler{
		gradeResult: &dto.GradeSubmissionResponse{
			SubmissionID: 100,
			TotalScore:   18,
			GradedAt:     time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC),
			Answers:      []dto.GradedSubmissionAnswer{{AnswerID: 22, Score: score, Feedback: &feedback}},
		},
	}
	r := setupTeacherHandlerTest(mock)
	body := `{"answers":[{"answer_id":22,"score":8,"feedback":"Langkahnya sudah benar."}],"general_feedback":"Bagus."}`
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/teacher/submissions/100/grade", strings.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if len(mock.gradeRequest.Answers) != 1 || mock.gradeRequest.Answers[0].Score == nil || *mock.gradeRequest.Answers[0].Score != score {
		t.Fatalf("body penilaian tidak diteruskan: %+v", mock.gradeRequest)
	}
	if mock.gradeRequest.GeneralFeedback == nil || *mock.gradeRequest.GeneralFeedback != generalFeedback {
		t.Errorf("general_feedback tidak diteruskan: %+v", mock.gradeRequest.GeneralFeedback)
	}
	var response struct {
		Data dto.GradeSubmissionResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if response.Data.SubmissionID != 100 || response.Data.TotalScore != 18 || len(response.Data.Answers) != 1 {
		t.Fatalf("respons penilaian tidak sesuai: %+v", response.Data)
	}
}

func TestTeacherHandler_GradeSubmissionErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid json", body: `{`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "score bukan angka", body: `{"answers":[{"answer_id":22,"score":"abc"}]}`, wantStatus: http.StatusBadRequest, wantCode: "INVALID_SCORE"},
		{name: "invalid score", body: `{"answers":[{"answer_id":22,"score":-1}]}`, serviceErr: service.ErrInvalidScore, wantStatus: http.StatusBadRequest, wantCode: "INVALID_SCORE"},
		{name: "score exceeds weight", body: `{"answers":[{"answer_id":22,"score":20}]}`, serviceErr: service.ErrScoreExceedsWeight, wantStatus: http.StatusBadRequest, wantCode: "SCORE_EXCEEDS_WEIGHT"},
		{name: "answer not in submission", body: `{"answers":[{"answer_id":99,"score":1}]}`, serviceErr: service.ErrAnswerNotInSubmission, wantStatus: http.StatusBadRequest, wantCode: "ANSWER_NOT_IN_SUBMISSION"},
		{name: "submission not submitted", body: `{"answers":[{"answer_id":22,"score":1}]}`, serviceErr: service.ErrSubmissionNotSubmitted, wantStatus: http.StatusConflict, wantCode: "SUBMISSION_NOT_SUBMITTED"},
		{name: "teacher forbidden", body: `{"answers":[{"answer_id":22,"score":1}]}`, serviceErr: service.ErrTeacherSubmissionForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{gradeErr: tt.serviceErr})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/teacher/submissions/100/grade", strings.NewReader(tt.body)))
			if rec.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !containsCode(rec.Body.String(), tt.wantCode) {
				t.Errorf("Kode %s tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestTeacherHandler_AutoGradeSubmissionRejectsGradedSubmission(t *testing.T) {
	r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{autoGradeErr: service.ErrSubmissionAlreadyGraded})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/teacher/submissions/100/auto-grade", nil))

	if rec.Code != http.StatusConflict {
		t.Fatalf("Ekspektasi HTTP 409, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if !containsCode(rec.Body.String(), "SUBMISSION_ALREADY_GRADED") {
		t.Errorf("Kode SUBMISSION_ALREADY_GRADED tidak ditemukan: %s", rec.Body.String())
	}
}

func TestTeacherHandler_AutoGradeSubmissionSuccess(t *testing.T) {
	mock := &mockTeacherServiceForHandler{
		autoGradeResult: &dto.AutoGradeSubmissionResponse{
			UpdatedCount: 1,
			Answers:      []dto.GradedSubmissionAnswer{{AnswerID: 22, Score: 10, AutoGraded: true}},
		},
	}
	r := setupTeacherHandlerTest(mock)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/teacher/submissions/100/auto-grade", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Data dto.AutoGradeSubmissionResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Gagal membaca respons JSON: %v", err)
	}
	if response.Data.UpdatedCount != 1 || len(response.Data.Answers) != 1 || !response.Data.Answers[0].AutoGraded {
		t.Fatalf("respons auto-grade tidak sesuai: %+v", response.Data)
	}
}

func TestTeacherHandler_ExportAssignmentGradesSuccess(t *testing.T) {
	r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/7/export.csv", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type tidak sesuai: %q", contentType)
	}
	if disposition := rec.Header().Get("Content-Disposition"); disposition != `attachment; filename="nilai-tugas-7.csv"` {
		t.Errorf("Content-Disposition tidak sesuai: %q", disposition)
	}
	if rec.Body.String() != "csv" {
		t.Errorf("isi berkas tidak sesuai: %q", rec.Body.String())
	}
}

func TestTeacherHandler_ExportAssignmentGradesErrors(t *testing.T) {
	tests := []struct {
		name       string
		serviceErr error
		wantStatus int
		wantCode   string
	}{
		{name: "tugas tidak ada", serviceErr: service.ErrAssignmentNotFound, wantStatus: http.StatusNotFound, wantCode: "ASSIGNMENT_NOT_FOUND"},
		{name: "tugas bukan milik guru", serviceErr: service.ErrAssignmentForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTeacherHandlerTest(&mockTeacherServiceForHandler{exportErr: tt.serviceErr})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/teacher/assignments/7/export.csv", nil))
			if rec.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !containsCode(rec.Body.String(), tt.wantCode) {
				t.Errorf("Kode %s tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}
