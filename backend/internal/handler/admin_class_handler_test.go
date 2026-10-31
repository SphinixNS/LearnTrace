package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockAdminClassRepository struct {
	classes           []repository.AdminClassSummary
	total             int64
	err               error
	filter            repository.AdminClassFilter
	search            string
	created           *model.Class
	createErr         error
	class             *model.Class
	classErr          error
	updated           *model.Class
	updateErr         error
	deleteErr         error
	addStudentErr     error
	addStudentClassID int64
	addStudentRequest service.AddClassStudentRequest
	removeStudentErr  error
	removeClassID     int64
	removeStudentID   int64
}

func (m *mockAdminClassRepository) ListClassSummaries(filter repository.AdminClassFilter) ([]repository.AdminClassSummary, error) {
	m.filter = filter
	if m.err != nil {
		return nil, m.err
	}
	return m.classes, nil
}

func (m *mockAdminClassRepository) CountClasses(search string) (int64, error) {
	m.search = search
	if m.err != nil {
		return 0, m.err
	}
	return m.total, nil
}

func (m *mockAdminClassRepository) CreateClass(name string) (*model.Class, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	if m.created != nil {
		return m.created, nil
	}
	return &model.Class{ID: 1, Name: name}, nil
}

func (m *mockAdminClassRepository) FindClassByID(int64) (*model.Class, error) {
	if m.classErr != nil {
		return nil, m.classErr
	}
	if m.class == nil {
		return nil, repository.ErrClassNotFound
	}
	return m.class, nil
}

func (m *mockAdminClassRepository) UpdateClass(id int64, name string) (*model.Class, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	if m.updated != nil {
		return m.updated, nil
	}
	return &model.Class{ID: id, Name: name}, nil
}

func (m *mockAdminClassRepository) DeleteClass(int64) error {
	return m.deleteErr
}

func (m *mockAdminClassRepository) AddStudentToClass(classID, studentID int64, move bool) error {
	m.addStudentClassID = classID
	m.addStudentRequest = service.AddClassStudentRequest{StudentID: studentID, Move: move}
	return m.addStudentErr
}

func (m *mockAdminClassRepository) RemoveStudentFromClass(classID, studentID int64) error {
	m.removeClassID = classID
	m.removeStudentID = studentID
	return m.removeStudentErr
}

func setupAdminClassHandlerTest(repo *mockAdminClassRepository) (*gin.Engine, *mockAdminClassRepository) {
	gin.SetMode(gin.TestMode)
	svc := service.NewAdminClassService(repo)
	h := handler.NewAdminClassHandler(svc)
	r := gin.New()
	r.GET("/api/v1/admin/classes", h.List)
	r.POST("/api/v1/admin/classes", h.Create)
	r.GET("/api/v1/admin/classes/:id", h.GetByID)
	r.PUT("/api/v1/admin/classes/:id", h.Update)
	r.DELETE("/api/v1/admin/classes/:id", h.Delete)
	r.POST("/api/v1/admin/classes/:id/students", h.AddStudent)
	r.DELETE("/api/v1/admin/classes/:id/students/:studentId", h.RemoveStudent)
	return r, repo
}

func TestAdminClassHandler_ListSuccess(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	r, repo := setupAdminClassHandlerTest(&mockAdminClassRepository{
		classes: []repository.AdminClassSummary{{
			ID:           1,
			Name:         "XI RPL 1",
			StudentCount: 25,
			SubjectCount: 4,
			CreatedAt:    createdAt,
		}},
		total: 1,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes?search=RPL&page=1&limit=5", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Items []service.AdminClassListItem `json:"items"`
			Total int64                        `json:"total"`
			Page  int                          `json:"page"`
			Limit int                          `json:"limit"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.Total != 1 || response.Data.Page != 1 || response.Data.Limit != 5 {
		t.Fatalf("respons atau metadata tidak sesuai: %+v", response)
	}
	if len(response.Data.Items) != 1 {
		t.Fatalf("ekspektasi satu item kelas, didapat %d", len(response.Data.Items))
	}
	item := response.Data.Items[0]
	if item.ID != 1 || item.Name != "XI RPL 1" || item.StudentCount != 25 || item.SubjectCount != 4 || !item.CreatedAt.Equal(createdAt) {
		t.Errorf("data kelas tidak sesuai: %+v", item)
	}
	if repo.filter.Search != "RPL" || repo.filter.Offset != 0 || repo.filter.Limit != 5 {
		t.Errorf("query filter tidak diteruskan dengan benar: %+v", repo.filter)
	}
}

func TestAdminClassHandler_ListRejectsNonNumericPage(t *testing.T) {
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes?page=abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ekspektasi HTTP 400, didapat %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminClassHandler_ListReturnsInternalError(t *testing.T) {
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{err: errors.New("database unavailable")})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("ekspektasi HTTP 500, didapat %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminClassHandler_CreateSuccess(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{
		created: &model.Class{ID: 8, Name: "XI RPL 3", CreatedAt: createdAt},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/classes", strings.NewReader(`{"name":"  XI RPL 3 "}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ekspektasi HTTP 201, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Success bool                      `json:"success"`
		Data    service.AdminClassCreated `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ID != 8 || response.Data.Name != "XI RPL 3" || !response.Data.CreatedAt.Equal(createdAt) {
		t.Errorf("respons pembuatan kelas tidak sesuai: %+v", response)
	}
}

func TestAdminClassHandler_CreateMapsValidationAndDuplicateErrors(t *testing.T) {
	tests := []struct {
		name       string
		repoError  error
		body       string
		wantStatus int
	}{
		{name: "missing name", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "duplicate name", body: `{"name":"XI RPL 1"}`, repoError: repository.ErrDuplicateClassName, wantStatus: http.StatusConflict},
		{name: "internal error", body: `{"name":"XI RPL 1"}`, repoError: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{createErr: tt.repoError})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/classes", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminClassHandler_GetByIDSuccess(t *testing.T) {
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{
		class: &model.Class{
			ID:   2,
			Name: "XI RPL 2",
			ClassStudents: []model.ClassStudent{{
				Student: model.Student{
					ID:   12,
					Name: "Dina",
					User: model.User{Email: "dina@example.test", IsActive: false},
				},
			}},
			ClassSubjects: []model.ClassSubject{{
				ID:        6,
				SubjectID: 3,
				TeacherID: 8,
				Subject:   model.Subject{Name: "Matematika"},
				Teacher:   model.Teacher{Name: "Sari"},
			}},
		},
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/2", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Success bool                     `json:"success"`
		Data    service.AdminClassDetail `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ID != 2 || response.Data.Name != "XI RPL 2" {
		t.Fatalf("data kelas tidak sesuai: %+v", response.Data)
	}
	if len(response.Data.Students) != 1 || response.Data.Students[0].ID != 12 || response.Data.Students[0].IsActive {
		t.Errorf("data siswa tidak sesuai: %+v", response.Data.Students)
	}
	if len(response.Data.Subjects) != 1 || response.Data.Subjects[0].ClassSubjectID != 6 || response.Data.Subjects[0].TeacherName != "Sari" {
		t.Errorf("data mapel tidak sesuai: %+v", response.Data.Subjects)
	}
}

func TestAdminClassHandler_GetByIDRejectsInvalidIDAndMapsNotFound(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		classErr   error
		wantStatus int
	}{
		{name: "invalid id", path: "/api/v1/admin/classes/not-a-number", wantStatus: http.StatusBadRequest},
		{name: "not found", path: "/api/v1/admin/classes/99", classErr: repository.ErrClassNotFound, wantStatus: http.StatusNotFound},
		{name: "internal error", path: "/api/v1/admin/classes/9", classErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{classErr: tt.classErr})
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminClassHandler_UpdateSuccess(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{
		updated: &model.Class{ID: 5, Name: "XI RPL Baru", CreatedAt: createdAt},
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/classes/5", strings.NewReader(`{"name":" XI RPL Baru "}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Success bool                      `json:"success"`
		Data    service.AdminClassCreated `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ID != 5 || response.Data.Name != "XI RPL Baru" {
		t.Errorf("respons update kelas tidak sesuai: %+v", response)
	}
}

func TestAdminClassHandler_UpdateMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		repoErr    error
		wantStatus int
	}{
		{name: "invalid id", path: "/api/v1/admin/classes/nope", body: `{"name":"XI RPL"}`, wantStatus: http.StatusBadRequest},
		{name: "empty name", path: "/api/v1/admin/classes/1", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "not found", path: "/api/v1/admin/classes/99", body: `{"name":"XI RPL"}`, repoErr: repository.ErrClassNotFound, wantStatus: http.StatusNotFound},
		{name: "duplicate name", path: "/api/v1/admin/classes/1", body: `{"name":"XI RPL"}`, repoErr: repository.ErrDuplicateClassName, wantStatus: http.StatusConflict},
		{name: "internal error", path: "/api/v1/admin/classes/1", body: `{"name":"XI RPL"}`, repoErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{updateErr: tt.repoErr})
			req := httptest.NewRequest(http.MethodPut, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminClassHandler_DeleteSuccess(t *testing.T) {
	r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{})
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/classes/4", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Message == "" {
		t.Errorf("respons sukses tidak sesuai: %+v", response)
	}
}

func TestAdminClassHandler_DeleteMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
	}{
		{name: "invalid id", path: "/api/v1/admin/classes/nope", wantStatus: http.StatusBadRequest},
		{name: "not found", path: "/api/v1/admin/classes/99", repoErr: repository.ErrClassNotFound, wantStatus: http.StatusNotFound},
		{name: "not empty", path: "/api/v1/admin/classes/5", repoErr: repository.ErrClassNotEmpty, wantStatus: http.StatusConflict},
		{name: "internal error", path: "/api/v1/admin/classes/5", repoErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{deleteErr: tt.repoErr})
			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.repoErr == repository.ErrClassNotEmpty && !strings.Contains(rec.Body.String(), "CLASS_NOT_EMPTY") {
				t.Errorf("kode CLASS_NOT_EMPTY tidak ditemukan: %s", rec.Body.String())
			}
		})
	}
}

func TestAdminClassHandler_AddStudentSuccess(t *testing.T) {
	r, repo := setupAdminClassHandlerTest(&mockAdminClassRepository{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/classes/6/students", strings.NewReader(`{"student_id":17,"move":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if repo.addStudentClassID != 6 || repo.addStudentRequest.StudentID != 17 || !repo.addStudentRequest.Move {
		t.Errorf("data siswa tidak diteruskan dengan benar: %+v", repo)
	}
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			ClassID   int64 `json:"class_id"`
			StudentID int64 `json:"student_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ClassID != 6 || response.Data.StudentID != 17 {
		t.Errorf("respons keanggotaan tidak sesuai: %+v", response)
	}
}

func TestAdminClassHandler_AddStudentMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		repoErr    error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid class id", path: "/api/v1/admin/classes/nope/students", body: `{"student_id":3}`, wantStatus: http.StatusBadRequest},
		{name: "missing student id", path: "/api/v1/admin/classes/4/students", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "class not found", path: "/api/v1/admin/classes/4/students", body: `{"student_id":3}`, repoErr: repository.ErrClassNotFound, wantStatus: http.StatusNotFound, wantCode: "CLASS_NOT_FOUND"},
		{name: "student not found", path: "/api/v1/admin/classes/4/students", body: `{"student_id":3}`, repoErr: repository.ErrStudentNotFound, wantStatus: http.StatusNotFound, wantCode: "STUDENT_NOT_FOUND"},
		{name: "already in class", path: "/api/v1/admin/classes/4/students", body: `{"student_id":3}`, repoErr: repository.ErrStudentAlreadyInClass, wantStatus: http.StatusConflict, wantCode: "STUDENT_ALREADY_IN_THIS_CLASS"},
		{name: "must confirm move", path: "/api/v1/admin/classes/4/students", body: `{"student_id":3}`, repoErr: repository.ErrStudentHasClass, wantStatus: http.StatusConflict, wantCode: "STUDENT_ALREADY_HAS_CLASS"},
		{name: "internal error", path: "/api/v1/admin/classes/4/students", body: `{"student_id":3}`, repoErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{addStudentErr: tt.repoErr})
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantCode != "" && !strings.Contains(rec.Body.String(), tt.wantCode) {
				t.Errorf("kode error %q tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestAdminClassHandler_RemoveStudentSuccess(t *testing.T) {
	r, repo := setupAdminClassHandlerTest(&mockAdminClassRepository{})
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/classes/6/students/17", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ekspektasi HTTP 200, didapat %d: %s", rec.Code, rec.Body.String())
	}
	if repo.removeClassID != 6 || repo.removeStudentID != 17 {
		t.Errorf("ID yang dilepas tidak sesuai: class=%d student=%d", repo.removeClassID, repo.removeStudentID)
	}
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			ClassID   int64 `json:"class_id"`
			StudentID int64 `json:"student_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("gagal membaca respons JSON: %v", err)
	}
	if !response.Success || response.Data.ClassID != 6 || response.Data.StudentID != 17 {
		t.Errorf("respons pelepasan siswa tidak sesuai: %+v", response)
	}
}

func TestAdminClassHandler_RemoveStudentMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		repoErr    error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid class id", path: "/api/v1/admin/classes/nope/students/2", wantStatus: http.StatusBadRequest},
		{name: "invalid student id", path: "/api/v1/admin/classes/2/students/nope", wantStatus: http.StatusBadRequest},
		{name: "class not found", path: "/api/v1/admin/classes/2/students/3", repoErr: repository.ErrClassNotFound, wantStatus: http.StatusNotFound, wantCode: "CLASS_NOT_FOUND"},
		{name: "student not found", path: "/api/v1/admin/classes/2/students/3", repoErr: repository.ErrStudentNotFound, wantStatus: http.StatusNotFound, wantCode: "STUDENT_NOT_FOUND"},
		{name: "not enrolled", path: "/api/v1/admin/classes/2/students/3", repoErr: repository.ErrStudentNotInClass, wantStatus: http.StatusNotFound, wantCode: "STUDENT_NOT_IN_THIS_CLASS"},
		{name: "internal error", path: "/api/v1/admin/classes/2/students/3", repoErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, _ := setupAdminClassHandlerTest(&mockAdminClassRepository{removeStudentErr: tt.repoErr})
			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("ekspektasi HTTP %d, didapat %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantCode != "" && !strings.Contains(rec.Body.String(), tt.wantCode) {
				t.Errorf("kode error %q tidak ditemukan: %s", tt.wantCode, rec.Body.String())
			}
		})
	}
}
