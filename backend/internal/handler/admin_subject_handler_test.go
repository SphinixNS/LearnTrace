package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/handler"
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockAdminSubjectServiceForHandler struct {
	listSubjectsRes *service.ListSubjectsResponse
	listSubjectsErr error

	getSubjectRes *repository.SubjectDetail
	getSubjectErr error

	createSubjectRes *repository.SubjectItem
	createSubjectErr error

	updateSubjectRes *repository.SubjectItem
	updateSubjectErr error

	deleteSubjectErr error

	teacherOptionsRes *service.TeacherOptionsResponse
	teacherOptionsErr error

	listClassSubjectsRes *service.ListClassSubjectsResponse
	listClassSubjectsErr error

	createClassSubjectRes *repository.ClassSubjectItem
	createClassSubjectErr error

	deleteClassSubjectErr error
}

func (m *mockAdminSubjectServiceForHandler) ListSubjects(query service.ListSubjectsQuery) (*service.ListSubjectsResponse, error) {
	if m.listSubjectsErr != nil {
		return nil, m.listSubjectsErr
	}
	return m.listSubjectsRes, nil
}

func (m *mockAdminSubjectServiceForHandler) GetSubjectByID(id int64) (*repository.SubjectDetail, error) {
	if m.getSubjectErr != nil {
		return nil, m.getSubjectErr
	}
	return m.getSubjectRes, nil
}

func (m *mockAdminSubjectServiceForHandler) CreateSubject(req service.CreateSubjectRequest) (*repository.SubjectItem, error) {
	if m.createSubjectErr != nil {
		return nil, m.createSubjectErr
	}
	return m.createSubjectRes, nil
}

func (m *mockAdminSubjectServiceForHandler) UpdateSubject(id int64, req service.UpdateSubjectRequest) (*repository.SubjectItem, error) {
	if m.updateSubjectErr != nil {
		return nil, m.updateSubjectErr
	}
	return m.updateSubjectRes, nil
}

func (m *mockAdminSubjectServiceForHandler) DeleteSubject(id int64) error {
	return m.deleteSubjectErr
}

func (m *mockAdminSubjectServiceForHandler) GetTeacherOptions() (*service.TeacherOptionsResponse, error) {
	if m.teacherOptionsErr != nil {
		return nil, m.teacherOptionsErr
	}
	return m.teacherOptionsRes, nil
}

func (m *mockAdminSubjectServiceForHandler) ListClassSubjects(query service.ListClassSubjectsQuery) (*service.ListClassSubjectsResponse, error) {
	if m.listClassSubjectsErr != nil {
		return nil, m.listClassSubjectsErr
	}
	return m.listClassSubjectsRes, nil
}

func (m *mockAdminSubjectServiceForHandler) CreateClassSubject(req service.CreateClassSubjectRequest) (*repository.ClassSubjectItem, error) {
	if m.createClassSubjectErr != nil {
		return nil, m.createClassSubjectErr
	}
	return m.createClassSubjectRes, nil
}

func (m *mockAdminSubjectServiceForHandler) DeleteClassSubject(id int64) error {
	return m.deleteClassSubjectErr
}

func setupAdminSubjectRouter(svc service.AdminSubjectService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewAdminSubjectHandler(svc)

	api := r.Group("/api/v1/admin")
	{
		api.GET("/subjects", h.ListSubjects)
		api.POST("/subjects", h.CreateSubject)
		api.GET("/subjects/:id", h.GetSubjectByID)
		api.PUT("/subjects/:id", h.UpdateSubject)
		api.DELETE("/subjects/:id", h.DeleteSubject)

		api.GET("/teachers/options", h.TeacherOptions)

		api.GET("/class-subjects", h.ListClassSubjects)
		api.POST("/class-subjects", h.CreateClassSubject)
		api.DELETE("/class-subjects/:id", h.DeleteClassSubject)
	}

	return r
}

func parseTestResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var res response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("gagal unmarshal respons: %v, raw: %s", err, rec.Body.String())
	}
	return res
}

func TestAdminSubjectHandler_ListSubjects(t *testing.T) {
	now := time.Now()
	mockSvc := &mockAdminSubjectServiceForHandler{
		listSubjectsRes: &service.ListSubjectsResponse{
			Items: []repository.SubjectItem{
				{ID: 1, Name: "Pemrograman Web", TeacherCount: 1, ClassCount: 1, CreatedAt: now, UpdatedAt: now},
			},
			Total: 1,
			Page:  1,
			Limit: 20,
		},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK dengan query valid", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects?search=Web&page=1&limit=10", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR parameter page salah", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects?page=abc", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "VALIDATION_ERROR" {
			t.Errorf("ekspektasi kode VALIDATION_ERROR, didapat %v", res.Error)
		}
	})

	t.Run("400 VALIDATION_ERROR parameter limit salah", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects?limit=-5", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "VALIDATION_ERROR" {
			t.Errorf("ekspektasi kode VALIDATION_ERROR, didapat %v", res.Error)
		}
	})

	t.Run("500 INTERNAL_SERVER_ERROR pada error service", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{listSubjectsErr: errors.New("internal fail")}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status code salah: want 500 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "INTERNAL_SERVER_ERROR" {
			t.Errorf("ekspektasi INTERNAL_SERVER_ERROR, didapat %v", res.Error)
		}
	})
}

func TestAdminSubjectHandler_CreateSubject(t *testing.T) {
	mockSvc := &mockAdminSubjectServiceForHandler{
		createSubjectRes: &repository.SubjectItem{ID: 2, Name: "Basis Data"},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("201 Created sukses", func(t *testing.T) {
		body := bytes.NewBufferString(`{"name":"Basis Data"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status code salah: want 201 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR format JSON rusak", func(t *testing.T) {
		body := bytes.NewBufferString(`{"name":}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "VALIDATION_ERROR" {
			t.Errorf("ekspektasi VALIDATION_ERROR, didapat %v", res.Error)
		}
	})

	t.Run("400 VALIDATION_ERROR nama kosong", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createSubjectErr: service.ErrSubjectNameRequired}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"name":""}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "VALIDATION_ERROR" {
			t.Errorf("ekspektasi VALIDATION_ERROR, didapat %v", res.Error)
		}
	})

	t.Run("409 SUBJECT_NAME_ALREADY_USED nama dobel", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createSubjectErr: service.ErrSubjectNameAlreadyUsed}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"name":"Pemrograman Web"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status code salah: want 409 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NAME_ALREADY_USED" {
			t.Errorf("ekspektasi SUBJECT_NAME_ALREADY_USED, didapat %v", res.Error)
		}
	})
}

func TestAdminSubjectHandler_GetSubjectByID(t *testing.T) {
	mockSvc := &mockAdminSubjectServiceForHandler{
		getSubjectRes: &repository.SubjectDetail{ID: 1, Name: "Pemrograman Web", Teachers: []repository.SubjectTeacherItem{}},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK sukses", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR ID bukan angka", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects/abc", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "VALIDATION_ERROR" {
			t.Errorf("ekspektasi VALIDATION_ERROR, didapat %v", res.Error)
		}
	})

	t.Run("404 SUBJECT_NOT_FOUND mapel tidak ada", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{getSubjectErr: service.ErrSubjectNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/subjects/99", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NOT_FOUND" {
			t.Errorf("ekspektasi SUBJECT_NOT_FOUND, didapat %v", res.Error)
		}
	})
}

func TestAdminSubjectHandler_UpdateSubject(t *testing.T) {
	mockSvc := &mockAdminSubjectServiceForHandler{
		updateSubjectRes: &repository.SubjectItem{ID: 1, Name: "Pemrograman Web Lanjut"},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK sukses", func(t *testing.T) {
		body := bytes.NewBufferString(`{"name":"Pemrograman Web Lanjut"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/subjects/1", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR ID salah", func(t *testing.T) {
		body := bytes.NewBufferString(`{"name":"Pemrograman Web Lanjut"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/subjects/0", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
	})

	t.Run("404 SUBJECT_NOT_FOUND", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{updateSubjectErr: service.ErrSubjectNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"name":"Pemrograman Web Lanjut"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/subjects/99", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NOT_FOUND" {
			t.Errorf("ekspektasi SUBJECT_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("409 SUBJECT_NAME_ALREADY_USED", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{updateSubjectErr: service.ErrSubjectNameAlreadyUsed}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"name":"Basis Data"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/subjects/1", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status code salah: want 409 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NAME_ALREADY_USED" {
			t.Errorf("ekspektasi SUBJECT_NAME_ALREADY_USED, didapat %v", res.Error)
		}
	})
}

func TestAdminSubjectHandler_DeleteSubject(t *testing.T) {
	mockSvc := &mockAdminSubjectServiceForHandler{}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK sukses", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/subjects/2", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("404 SUBJECT_NOT_FOUND", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{deleteSubjectErr: service.ErrSubjectNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/subjects/99", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NOT_FOUND" {
			t.Errorf("ekspektasi SUBJECT_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("409 SUBJECT_IN_USE", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{deleteSubjectErr: service.ErrSubjectInUse}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/subjects/1", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status code salah: want 409 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_IN_USE" {
			t.Errorf("ekspektasi SUBJECT_IN_USE, didapat %v", res.Error)
		}
	})
}

func TestAdminSubjectHandler_TeacherOptions(t *testing.T) {
	subID := int64(1)
	subName := "Pemrograman Web"
	mockSvc := &mockAdminSubjectServiceForHandler{
		teacherOptionsRes: &service.TeacherOptionsResponse{
			Teachers: []repository.TeacherOptionItem{
				{ID: 1, Name: "Guru Contoh", SubjectID: &subID, SubjectName: &subName, ClassCount: 1},
			},
		},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK sukses", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/teachers/options", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})
}

func TestAdminSubjectHandler_ClassSubjects(t *testing.T) {
	mockSvc := &mockAdminSubjectServiceForHandler{
		listClassSubjectsRes: &service.ListClassSubjectsResponse{
			Items: []repository.ClassSubjectItem{
				{ID: 1, ClassID: 1, ClassName: "XII RPL 1", SubjectID: 1, SubjectName: "Pemrograman Web", TeacherID: 1, TeacherName: "Guru Contoh"},
			},
			Total: 1,
			Page:  1,
			Limit: 20,
		},
		createClassSubjectRes: &repository.ClassSubjectItem{
			ID: 2, ClassID: 1, ClassName: "XII RPL 1", SubjectID: 2, SubjectName: "Basis Data", TeacherID: 2, TeacherName: "Guru Dua",
		},
	}
	r := setupAdminSubjectRouter(mockSvc)

	t.Run("200 OK ListClassSubjects", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/class-subjects?class_id=1&page=1&limit=20", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR ListClassSubjects class_id salah", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/class-subjects?class_id=invalid", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
	})

	t.Run("201 Created CreateClassSubject sukses", func(t *testing.T) {
		body := bytes.NewBufferString(`{"class_id":1,"subject_id":2,"teacher_id":2}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status code salah: want 201 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("400 VALIDATION_ERROR CreateClassSubject JSON rusak", func(t *testing.T) {
		body := bytes.NewBufferString(`{"class_id":}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
	})

	t.Run("400 TEACHER_SUBJECT_MISMATCH guru bukan pemegang mapel", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createClassSubjectErr: service.ErrTeacherSubjectMismatch}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"class_id":1,"subject_id":1,"teacher_id":2}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status code salah: want 400 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "TEACHER_SUBJECT_MISMATCH" {
			t.Errorf("ekspektasi TEACHER_SUBJECT_MISMATCH, didapat %v", res.Error)
		}
	})

	t.Run("404 CLASS_NOT_FOUND", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createClassSubjectErr: service.ErrClassNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"class_id":99,"subject_id":1,"teacher_id":1}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "CLASS_NOT_FOUND" {
			t.Errorf("ekspektasi CLASS_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("404 SUBJECT_NOT_FOUND", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createClassSubjectErr: service.ErrSubjectNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"class_id":1,"subject_id":99,"teacher_id":1}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "SUBJECT_NOT_FOUND" {
			t.Errorf("ekspektasi SUBJECT_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("404 TEACHER_NOT_FOUND", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createClassSubjectErr: service.ErrTeacherNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"class_id":1,"subject_id":1,"teacher_id":99}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "TEACHER_NOT_FOUND" {
			t.Errorf("ekspektasi TEACHER_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("409 CLASS_SUBJECT_ALREADY_EXISTS", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{createClassSubjectErr: service.ErrClassSubjectAlreadyExists}
		failRouter := setupAdminSubjectRouter(failSvc)

		body := bytes.NewBufferString(`{"class_id":1,"subject_id":1,"teacher_id":1}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/class-subjects", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status code salah: want 409 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "CLASS_SUBJECT_ALREADY_EXISTS" {
			t.Errorf("ekspektasi CLASS_SUBJECT_ALREADY_EXISTS, didapat %v", res.Error)
		}
	})

	t.Run("200 OK DeleteClassSubject", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/class-subjects/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status code salah: want 200 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if !res.Success {
			t.Errorf("respons success harus true")
		}
	})

	t.Run("404 CLASS_SUBJECT_NOT_FOUND DeleteClassSubject", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{deleteClassSubjectErr: service.ErrClassSubjectNotFound}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/class-subjects/99", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status code salah: want 404 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "CLASS_SUBJECT_NOT_FOUND" {
			t.Errorf("ekspektasi CLASS_SUBJECT_NOT_FOUND, didapat %v", res.Error)
		}
	})

	t.Run("409 CLASS_SUBJECT_IN_USE DeleteClassSubject", func(t *testing.T) {
		failSvc := &mockAdminSubjectServiceForHandler{deleteClassSubjectErr: service.ErrClassSubjectInUse}
		failRouter := setupAdminSubjectRouter(failSvc)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/class-subjects/1", nil)
		rec := httptest.NewRecorder()
		failRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status code salah: want 409 got %d", rec.Code)
		}
		res := parseTestResponse(t, rec)
		if res.Error != "CLASS_SUBJECT_IN_USE" {
			t.Errorf("ekspektasi CLASS_SUBJECT_IN_USE, didapat %v", res.Error)
		}
	})
}
