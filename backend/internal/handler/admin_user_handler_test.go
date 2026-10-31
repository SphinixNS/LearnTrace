package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/handler"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// mockAdminUserRepoForHandler adalah repository palsu (tanpa database asli).
// Setiap kali method baru ditambahkan ke AdminUserRepository, tambahkan juga di sini.
type mockAdminUserRepoForHandler struct {
	classes    []model.Class
	subjects   []model.Subject
	users      []model.User
	total      int64
	err        error
	lastFilter repository.AdminUserFilter
}

func (m *mockAdminUserRepoForHandler) ListClasses() ([]model.Class, error) {
	return m.classes, m.err
}

func (m *mockAdminUserRepoForHandler) ListSubjects() ([]model.Subject, error) {
	return m.subjects, m.err
}

func (m *mockAdminUserRepoForHandler) ListUsers(filter repository.AdminUserFilter) ([]model.User, error) {
	m.lastFilter = filter
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func (m *mockAdminUserRepoForHandler) CountUsers(filter repository.AdminUserFilter) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.total, nil
}

// setupAdminUserHandlerTest memasang handler pada router kosong.
// Middleware auth/role tidak ikut dipasang; pengecekannya dites lewat Bruno.
func setupAdminUserHandlerTest(repo *mockAdminUserRepoForHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	adminUserService := service.NewAdminUserService(repo)
	adminUserHandler := handler.NewAdminUserHandler(adminUserService)

	r := gin.New()
	r.GET("/api/v1/admin/user-options", adminUserHandler.UserOptions)
	r.GET("/api/v1/admin/users", adminUserHandler.List)
	return r
}

func TestAdminUserHandler_UserOptions_Success(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		classes: []model.Class{
			{ID: 1, Name: "XI RPL 1"},
			{ID: 2, Name: "XI RPL 2"},
		},
		subjects: []model.Subject{
			{ID: 1, Name: "Basis Data"},
		},
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                        `json:"success"`
		Data    service.UserOptionsResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if len(resp.Data.Classes) != 2 {
		t.Fatalf("Ekspektasi 2 kelas, didapat %d", len(resp.Data.Classes))
	}
	if resp.Data.Classes[0].ID != 1 || resp.Data.Classes[0].Name != "XI RPL 1" {
		t.Errorf("Data kelas pertama tidak sesuai: %+v", resp.Data.Classes[0])
	}
	if len(resp.Data.Subjects) != 1 || resp.Data.Subjects[0].Name != "Basis Data" {
		t.Errorf("Data mapel tidak sesuai: %+v", resp.Data.Subjects)
	}
}

func TestAdminUserHandler_UserOptions_EmptyReturnsEmptyArrays(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d", w.Code)
	}

	var resp struct {
		Data service.UserOptionsResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	// Harus [] (array kosong), bukan null, supaya frontend tidak error saat .map()
	if resp.Data.Classes == nil || resp.Data.Subjects == nil {
		t.Errorf("Ekspektasi array kosong, bukan null. Body: %s", w.Body.String())
	}
}

func TestAdminUserHandler_UserOptions_DatabaseError(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		err: errors.New("koneksi database putus"),
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/user-options", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Ekspektasi HTTP 500, didapat %d", w.Code)
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Success {
		t.Errorf("Ekspektasi success=false")
	}
	if resp.Error != "INTERNAL_SERVER_ERROR" {
		t.Errorf("Ekspektasi error code INTERNAL_SERVER_ERROR, didapat %v", resp.Error)
	}
}

// newSampleUsers membuat satu siswa (punya kelas) dan satu guru (punya mapel)
// untuk menguji penggabungan data profil ke dalam daftar pengguna.
func newSampleUsers() []model.User {
	return []model.User{
		{
			ID:                 2,
			Email:              "guru@learntrace.test",
			Role:               "teacher",
			IsActive:           true,
			MustChangePassword: true,
			Teacher: &model.Teacher{
				ID:     2,
				UserID: 2,
				Name:   "Guru Contoh",
				TeacherSubjects: []model.TeacherSubject{
					{
						ID:        1,
						TeacherID: 2,
						SubjectID: 5,
						Subject:   model.Subject{ID: 5, Name: "Pemrograman Web"},
					},
				},
			},
		},
		{
			ID:                 3,
			Email:              "siswa@learntrace.test",
			Role:               "student",
			IsActive:           true,
			MustChangePassword: false,
			Student: &model.Student{
				ID:     1,
				UserID: 3,
				Name:   "Siswa Contoh",
				ClassStudents: []model.ClassStudent{
					{
						ID:        1,
						ClassID:   7,
						StudentID: 1,
						Class:     model.Class{ID: 7, Name: "XII RPL 1"},
					},
				},
			},
		},
	}
}

func TestAdminUserHandler_List_Success(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{
		users: newSampleUsers(),
		total: 2,
	}
	r := setupAdminUserHandlerTest(repo)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                     `json:"success"`
		Data    service.UserListResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.Total != 2 {
		t.Errorf("Ekspektasi total=2, didapat %d", resp.Data.Total)
	}
	if resp.Data.Page != 1 || resp.Data.Limit != 10 {
		t.Errorf("Ekspektasi page=1 limit=10, didapat page=%d limit=%d", resp.Data.Page, resp.Data.Limit)
	}
	if len(resp.Data.Items) != 2 {
		t.Fatalf("Ekspektasi 2 item, didapat %d", len(resp.Data.Items))
	}

	guru := resp.Data.Items[0]
	if guru.Name != "Guru Contoh" || guru.Email != "guru@learntrace.test" || guru.Role != "teacher" {
		t.Errorf("Data guru tidak sesuai: %+v", guru)
	}
	if guru.SubjectID == nil || *guru.SubjectID != 5 || guru.SubjectName == nil || *guru.SubjectName != "Pemrograman Web" {
		t.Errorf("Mapel guru tidak sesuai: %+v", guru)
	}
	// Guru tidak punya kelas, jadi harus null (bukan 0).
	if guru.ClassID != nil || guru.ClassName != nil {
		t.Errorf("Ekspektasi class_id/class_name null untuk guru, didapat: %+v", guru)
	}

	siswa := resp.Data.Items[1]
	if siswa.Name != "Siswa Contoh" || siswa.Role != "student" {
		t.Errorf("Data siswa tidak sesuai: %+v", siswa)
	}
	if siswa.ClassID == nil || *siswa.ClassID != 7 || siswa.ClassName == nil || *siswa.ClassName != "XII RPL 1" {
		t.Errorf("Kelas siswa tidak sesuai: %+v", siswa)
	}
	if siswa.MustChangePassword {
		t.Errorf("Ekspektasi must_change_password=false untuk siswa")
	}
}

func TestAdminUserHandler_List_PassesFiltersAndPagination(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{total: 0}
	r := setupAdminUserHandlerTest(repo)

	req, _ := http.NewRequest(
		http.MethodGet,
		"/api/v1/admin/users?role=student&search=andi&status=active&page=2&limit=5",
		nil,
	)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	if repo.lastFilter.Role != "student" {
		t.Errorf("Ekspektasi role=student, didapat %q", repo.lastFilter.Role)
	}
	if repo.lastFilter.Search != "andi" {
		t.Errorf("Ekspektasi search=andi, didapat %q", repo.lastFilter.Search)
	}
	if repo.lastFilter.Status != "active" {
		t.Errorf("Ekspektasi status=active, didapat %q", repo.lastFilter.Status)
	}
	if repo.lastFilter.Offset != 5 || repo.lastFilter.Limit != 5 {
		t.Errorf("Ekspektasi offset=5 limit=5, didapat offset=%d limit=%d", repo.lastFilter.Offset, repo.lastFilter.Limit)
	}
}

func TestAdminUserHandler_List_InvalidRoleFilter(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users?role=admin", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Ekspektasi HTTP 400, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "VALIDATION_ERROR" {
		t.Errorf("Ekspektasi error code VALIDATION_ERROR, didapat %v", resp.Error)
	}
}

func TestAdminUserHandler_List_InvalidPageFormat(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users?page=dua", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Ekspektasi HTTP 400, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "VALIDATION_ERROR" {
		t.Errorf("Ekspektasi error code VALIDATION_ERROR, didapat %v", resp.Error)
	}
}

func TestAdminUserHandler_List_DatabaseError(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		err: errors.New("koneksi database putus"),
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Ekspektasi HTTP 500, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "INTERNAL_SERVER_ERROR" {
		t.Errorf("Ekspektasi error code INTERNAL_SERVER_ERROR, didapat %v", resp.Error)
	}
}
