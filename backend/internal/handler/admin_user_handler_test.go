package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
	classes           []model.Class
	subjects          []model.Subject
	users             []model.User
	userByID          *model.User
	total             int64
	err               error
	lastFilter        repository.AdminUserFilter
	lastID            int64
	lastEmail         string
	emailExists       bool
	emailExistsExcept bool
	classExists       bool
	subjectExists     bool
	createdUser       *model.User
	createErr         error
	lastNewUser       repository.NewUserData
	updatedUser       *model.User
	updateErr         error
	lastUpdateID      int64
	lastUpdateData    repository.UpdateUserData
	statusUpdatedUser *model.User
	statusErr         error
	lastStatusID      int64
	lastStatusValue   bool
	resetErr          error
	lastResetID       int64
	lastResetHash     string
	impact            *repository.TeacherSubjectChangeImpact
	impactErr         error
	replacements      []model.Teacher
	replacementsErr   error
	changeErr         error
	changeCalled      bool
	lastChangeTeacher int64
	lastChangeSubject int64
	lastHandovers     []repository.SubjectHandover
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

func (m *mockAdminUserRepoForHandler) FindUserByID(id int64) (*model.User, error) {
	m.lastID = id
	if m.err != nil {
		return nil, m.err
	}
	if m.userByID == nil {
		return nil, repository.ErrUserNotFound
	}
	return m.userByID, nil
}

func (m *mockAdminUserRepoForHandler) EmailExists(email string) (bool, error) {
	m.lastEmail = email
	if m.err != nil {
		return false, m.err
	}
	return m.emailExists, nil
}

func (m *mockAdminUserRepoForHandler) ClassExists(id int64) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.classExists, nil
}

func (m *mockAdminUserRepoForHandler) SubjectExists(id int64) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.subjectExists, nil
}

func (m *mockAdminUserRepoForHandler) CreateUser(data repository.NewUserData) (*model.User, error) {
	m.lastNewUser = data
	if m.createErr != nil {
		return nil, m.createErr
	}
	if m.createdUser != nil {
		return m.createdUser, nil
	}
	return &model.User{ID: 10, Email: data.Email, Role: data.Role, IsActive: data.IsActive}, nil
}

func (m *mockAdminUserRepoForHandler) EmailExistsExcept(email string, excludeUserID int64) (bool, error) {
	m.lastEmail = email
	m.lastID = excludeUserID
	if m.err != nil {
		return false, m.err
	}
	return m.emailExistsExcept, nil
}

func (m *mockAdminUserRepoForHandler) UpdateUser(id int64, data repository.UpdateUserData) (*model.User, error) {
	m.lastUpdateID = id
	m.lastUpdateData = data
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	if m.updatedUser != nil {
		return m.updatedUser, nil
	}
	return &model.User{ID: id, Email: data.Email, Role: data.Role, IsActive: true}, nil
}

func (m *mockAdminUserRepoForHandler) UpdateUserStatus(id int64, isActive bool) (*model.User, error) {
	m.lastStatusID = id
	m.lastStatusValue = isActive
	if m.statusErr != nil {
		return nil, m.statusErr
	}
	if m.statusUpdatedUser != nil {
		return m.statusUpdatedUser, nil
	}
	return &model.User{ID: id, IsActive: isActive}, nil
}

func (m *mockAdminUserRepoForHandler) ResetUserPassword(id int64, passwordHash string) error {
	m.lastResetID = id
	m.lastResetHash = passwordHash
	return m.resetErr
}

func (m *mockAdminUserRepoForHandler) GetTeacherSubjectChangeImpact(teacherID int64) (*repository.TeacherSubjectChangeImpact, error) {
	if m.impactErr != nil {
		return nil, m.impactErr
	}
	if m.impact == nil {
		return nil, repository.ErrTeacherSubjectNotFound
	}
	return m.impact, nil
}

func (m *mockAdminUserRepoForHandler) ListReplacementTeachers(subjectID, excludeTeacherID int64) ([]model.Teacher, error) {
	if m.replacementsErr != nil {
		return nil, m.replacementsErr
	}
	return m.replacements, nil
}

func (m *mockAdminUserRepoForHandler) ChangeTeacherSubject(teacherID, subjectID int64, handovers []repository.SubjectHandover) error {
	m.changeCalled = true
	m.lastChangeTeacher = teacherID
	m.lastChangeSubject = subjectID
	m.lastHandovers = handovers
	return m.changeErr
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
	r.GET("/api/v1/admin/users/:id", adminUserHandler.GetByID)
	r.POST("/api/v1/admin/users", adminUserHandler.Create)
	r.PUT("/api/v1/admin/users/:id", adminUserHandler.Update)
	r.PATCH("/api/v1/admin/users/:id/status", adminUserHandler.UpdateStatus)
	r.POST("/api/v1/admin/users/:id/reset-password", adminUserHandler.ResetPassword)
	r.GET("/api/v1/admin/users/:id/subject-change", adminUserHandler.SubjectChangePreview)
	r.POST("/api/v1/admin/users/:id/subject-change", adminUserHandler.ChangeSubject)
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
	if resp.Data.Page != 1 || resp.Data.Limit != 20 {
		t.Errorf("Ekspektasi page=1 limit=20, didapat page=%d limit=%d", resp.Data.Page, resp.Data.Limit)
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

func TestAdminUserHandler_GetByID_Success(t *testing.T) {
	siswa := newSampleUsers()[1] // role student, punya kelas
	repo := &mockAdminUserRepoForHandler{userByID: &siswa}
	r := setupAdminUserHandlerTest(repo)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/3", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                 `json:"success"`
		Data    service.UserListItem `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if repo.lastID != 3 {
		t.Errorf("Ekspektasi ID yang diminta 3, didapat %d", repo.lastID)
	}
	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.ID != 3 || resp.Data.Name != "Siswa Contoh" || resp.Data.Role != "student" {
		t.Errorf("Data pengguna tidak sesuai: %+v", resp.Data)
	}
	if resp.Data.ClassID == nil || *resp.Data.ClassID != 7 {
		t.Errorf("Ekspektasi class_id=7, didapat %+v", resp.Data.ClassID)
	}
	if resp.Data.ClassName == nil || *resp.Data.ClassName != "XII RPL 1" {
		t.Errorf("Ekspektasi class_name=XII RPL 1, didapat %+v", resp.Data.ClassName)
	}
}

func TestAdminUserHandler_GetByID_NotFound(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/99", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Ekspektasi HTTP 404, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "USER_NOT_FOUND" {
		t.Errorf("Ekspektasi error code USER_NOT_FOUND, didapat %v", resp.Error)
	}
}

func TestAdminUserHandler_GetByID_AdminIsHidden(t *testing.T) {
	admin := model.User{
		ID:    1,
		Email: "admin@learntrace.test",
		Role:  "admin",
		Admin: &model.Admin{ID: 1, UserID: 1, Name: "Administrator"},
	}
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{userByID: &admin})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Akun admin tidak dikelola lewat halaman ini, jadi dianggap tidak ada.
	if w.Code != http.StatusNotFound {
		t.Fatalf("Ekspektasi HTTP 404, didapat %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestAdminUserHandler_GetByID_InvalidID(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/abc", nil)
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

func TestAdminUserHandler_GetByID_DatabaseError(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{
		err: errors.New("koneksi database putus"),
	})

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/3", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Ekspektasi HTTP 500, didapat %d. Body: %s", w.Code, w.Body.String())
	}
}

// postCreateUser mengirim body JSON ke POST /api/v1/admin/users.
func postCreateUser(r *gin.Engine, body string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminUserHandler_Create_StudentSuccess(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{
		classExists: true,
		createdUser: &model.User{
			ID:                 10,
			Email:              "siswa.baru@learntrace.test",
			Role:               "student",
			IsActive:           true,
			MustChangePassword: true,
			Student: &model.Student{
				ID:     5,
				UserID: 10,
				Name:   "Siswa Baru",
				ClassStudents: []model.ClassStudent{
					{ID: 1, ClassID: 7, StudentID: 5, Class: model.Class{ID: 7, Name: "XII RPL 1"}},
				},
			},
		},
	}
	r := setupAdminUserHandlerTest(repo)

	w := postCreateUser(r, `{"name":"Siswa Baru","email":"siswa.baru@learntrace.test","password":"Rahasia123","role":"student","class_id":7}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("Ekspektasi HTTP 201, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                 `json:"success"`
		Data    service.UserListItem `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.ID != 10 || resp.Data.Name != "Siswa Baru" || resp.Data.Role != "student" {
		t.Errorf("Data pengguna tidak sesuai: %+v", resp.Data)
	}
	if resp.Data.ClassID == nil || *resp.Data.ClassID != 7 {
		t.Errorf("Ekspektasi class_id=7, didapat %+v", resp.Data.ClassID)
	}
	if repo.lastNewUser.ClassID != 7 || repo.lastNewUser.Role != "student" {
		t.Errorf("Data yang dikirim ke repository tidak sesuai: %+v", repo.lastNewUser)
	}
}

func TestAdminUserHandler_Create_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repo       *mockAdminUserRepoForHandler
		wantStatus int
		wantCode   string
	}{
		{
			name:       "json rusak",
			body:       `{"name":`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "password terlalu pendek",
			body:       `{"name":"A","email":"a@b.test","password":"pendek","role":"student","class_id":7}`,
			repo:       &mockAdminUserRepoForHandler{classExists: true},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "email salah format",
			body:       `{"name":"A","email":"bukan-email","password":"Rahasia123","role":"student","class_id":7}`,
			repo:       &mockAdminUserRepoForHandler{classExists: true},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "role admin ditolak",
			body:       `{"name":"A","email":"a@b.test","password":"Rahasia123","role":"admin"}`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "ROLE_NOT_ALLOWED",
		},
		{
			name:       "siswa tanpa kelas",
			body:       `{"name":"A","email":"a@b.test","password":"Rahasia123","role":"student"}`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "CLASS_REQUIRED",
		},
		{
			name:       "guru tanpa mapel",
			body:       `{"name":"A","email":"a@b.test","password":"Rahasia123","role":"teacher"}`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "SUBJECT_REQUIRED",
		},
		{
			name:       "email sudah dipakai",
			body:       `{"name":"A","email":"a@b.test","password":"Rahasia123","role":"student","class_id":7}`,
			repo:       &mockAdminUserRepoForHandler{classExists: true, emailExists: true},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_ALREADY_USED",
		},
		{
			name:       "database error",
			body:       `{"name":"A","email":"a@b.test","password":"Rahasia123","role":"student","class_id":7}`,
			repo:       &mockAdminUserRepoForHandler{classExists: true, err: errors.New("koneksi database putus")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)

			w := postCreateUser(r, tt.body)
			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}

// putUser mengirim body JSON ke PUT /api/v1/admin/users/:id.
func putUser(r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodPut, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// sampleStudentUser adalah user siswa lengkap dengan kelasnya, dipakai tes ubah.
func sampleStudentUser() model.User {
	return model.User{
		ID:       3,
		Email:    "siswa@learntrace.test",
		Role:     "student",
		IsActive: true,
		Student: &model.Student{
			ID:     1,
			UserID: 3,
			Name:   "Siswa Contoh",
			ClassStudents: []model.ClassStudent{
				{ID: 1, ClassID: 1, StudentID: 1, Class: model.Class{ID: 1, Name: "X RPL 1"}},
			},
		},
	}
}

func TestAdminUserHandler_Update_Success(t *testing.T) {
	existing := sampleStudentUser()
	repo := &mockAdminUserRepoForHandler{
		userByID:    &existing,
		classExists: true,
		updatedUser: &model.User{
			ID:       3,
			Email:    "siswa.baru@learntrace.test",
			Role:     "student",
			IsActive: true,
			Student: &model.Student{
				ID:     1,
				UserID: 3,
				Name:   "Siswa Baru",
				ClassStudents: []model.ClassStudent{
					{ID: 1, ClassID: 2, StudentID: 1, Class: model.Class{ID: 2, Name: "XI RPL 2"}},
				},
			},
		},
	}
	r := setupAdminUserHandlerTest(repo)

	w := putUser(r, "/api/v1/admin/users/3", `{"name":"Siswa Baru","email":"siswa.baru@learntrace.test","class_id":2}`)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                 `json:"success"`
		Data    service.UserListItem `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.Name != "Siswa Baru" || resp.Data.Email != "siswa.baru@learntrace.test" {
		t.Errorf("Data pengguna tidak sesuai: %+v", resp.Data)
	}
	if resp.Data.ClassID == nil || *resp.Data.ClassID != 2 {
		t.Errorf("Ekspektasi class_id=2, didapat %+v", resp.Data.ClassID)
	}
	if repo.lastUpdateID != 3 || repo.lastUpdateData.ClassID != 2 {
		t.Errorf("Data yang dikirim ke repository tidak sesuai: id=%d data=%+v", repo.lastUpdateID, repo.lastUpdateData)
	}
}

func TestAdminUserHandler_Update_NotFound(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	w := putUser(r, "/api/v1/admin/users/99", `{"name":"Siapa Saja","email":"siapa@learntrace.test","class_id":1}`)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Ekspektasi HTTP 404, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp response.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "USER_NOT_FOUND" {
		t.Errorf("Ekspektasi error code USER_NOT_FOUND, didapat %v", resp.Error)
	}
}

func TestAdminUserHandler_Update_InvalidID(t *testing.T) {
	r := setupAdminUserHandlerTest(&mockAdminUserRepoForHandler{})

	w := putUser(r, "/api/v1/admin/users/abc", `{"name":"A","email":"a@b.test","class_id":1}`)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Ekspektasi HTTP 400, didapat %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestAdminUserHandler_Update_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repo       *mockAdminUserRepoForHandler
		wantStatus int
		wantCode   string
	}{
		{
			name:       "json rusak",
			body:       `{"name":`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "email salah format",
			body:       `{"name":"A","email":"bukan-email","class_id":1}`,
			repo:       &mockAdminUserRepoForHandler{userByID: ptrUserHandler(sampleStudentUser()), classExists: true},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "siswa tanpa kelas",
			body:       `{"name":"A","email":"a@b.test"}`,
			repo:       &mockAdminUserRepoForHandler{userByID: ptrUserHandler(sampleStudentUser())},
			wantStatus: http.StatusBadRequest,
			wantCode:   "CLASS_REQUIRED",
		},
		{
			name: "guru tanpa mapel",
			body: `{"name":"A","email":"a@b.test"}`,
			repo: &mockAdminUserRepoForHandler{userByID: ptrUserHandler(model.User{
				ID: 2, Email: "guru@learntrace.test", Role: "teacher", IsActive: true,
				Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru Contoh"},
			})},
			wantStatus: http.StatusBadRequest,
			wantCode:   "SUBJECT_REQUIRED",
		},
		{
			name:       "email sudah dipakai",
			body:       `{"name":"A","email":"dipakai@learntrace.test","class_id":1}`,
			repo:       &mockAdminUserRepoForHandler{userByID: ptrUserHandler(sampleStudentUser()), classExists: true, emailExistsExcept: true},
			wantStatus: http.StatusConflict,
			wantCode:   "EMAIL_ALREADY_USED",
		},
		{
			name: "mapel guru masih dipakai kelas",
			body: `{"name":"Guru Uji","email":"guru@learntrace.test","subject_id":2}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: ptrUserHandler(model.User{
					ID: 2, Email: "guru@learntrace.test", Role: "teacher", IsActive: true,
					Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru Contoh"},
				}),
				subjectExists: true,
				updateErr:     repository.ErrTeacherSubjectInUse,
			},
			wantStatus: http.StatusConflict,
			wantCode:   "TEACHER_SUBJECT_IN_USE",
		},
		{
			name:       "database error",
			body:       `{"name":"A","email":"a@b.test","class_id":1}`,
			repo:       &mockAdminUserRepoForHandler{err: errors.New("koneksi database putus")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)

			w := putUser(r, "/api/v1/admin/users/3", tt.body)
			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}

// ptrUserHandler mengembalikan pointer ke salinan user untuk tes handler.
func ptrUserHandler(u model.User) *model.User {
	return &u
}

// patchStatus mengirim body JSON ke PATCH /api/v1/admin/users/:id/status.
func patchStatus(r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodPatch, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminUserHandler_UpdateStatus_Success(t *testing.T) {
	existing := sampleStudentUser()
	repo := &mockAdminUserRepoForHandler{
		userByID: &existing,
		statusUpdatedUser: &model.User{
			ID:       3,
			Email:    "siswa@learntrace.test",
			Role:     "student",
			IsActive: false,
			Student:  existing.Student,
		},
	}
	r := setupAdminUserHandlerTest(repo)

	w := patchStatus(r, "/api/v1/admin/users/3/status", `{"is_active":false}`)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                 `json:"success"`
		Data    service.UserListItem `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	if !resp.Success {
		t.Errorf("Ekspektasi success=true")
	}
	if resp.Data.IsActive {
		t.Errorf("Ekspektasi is_active=false, didapat true")
	}
	if repo.lastStatusID != 3 || repo.lastStatusValue != false {
		t.Errorf("Data yang dikirim ke repository tidak sesuai: id=%d value=%v", repo.lastStatusID, repo.lastStatusValue)
	}
}

func TestAdminUserHandler_UpdateStatus_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		repo       *mockAdminUserRepoForHandler
		wantStatus int
		wantCode   string
	}{
		{
			name:       "is_active tidak dikirim",
			path:       "/api/v1/admin/users/3/status",
			body:       `{}`,
			repo:       &mockAdminUserRepoForHandler{userByID: ptrUserHandler(sampleStudentUser())},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "json rusak",
			path:       "/api/v1/admin/users/3/status",
			body:       `{"is_active":`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "ID bukan angka",
			path:       "/api/v1/admin/users/abc/status",
			body:       `{"is_active":false}`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "pengguna tidak ada",
			path:       "/api/v1/admin/users/99/status",
			body:       `{"is_active":false}`,
			repo:       &mockAdminUserRepoForHandler{},
			wantStatus: http.StatusNotFound,
			wantCode:   "USER_NOT_FOUND",
		},
		{
			name: "akun admin disembunyikan",
			path: "/api/v1/admin/users/1/status",
			body: `{"is_active":false}`,
			repo: &mockAdminUserRepoForHandler{userByID: ptrUserHandler(model.User{
				ID: 1, Email: "admin@learntrace.test", Role: "admin", IsActive: true,
				Admin: &model.Admin{ID: 1, UserID: 1, Name: "Administrator"},
			})},
			wantStatus: http.StatusNotFound,
			wantCode:   "USER_NOT_FOUND",
		},
		{
			name:       "database error",
			path:       "/api/v1/admin/users/3/status",
			body:       `{"is_active":false}`,
			repo:       &mockAdminUserRepoForHandler{err: errors.New("koneksi database putus")},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_SERVER_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)

			w := patchStatus(r, tt.path, tt.body)
			if w.Code != tt.wantStatus {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}

func TestAdminUserHandler_ResetPassword_Success(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{
		userByID: ptrUserHandler(model.User{ID: 3, Email: "siswa@learntrace.test", Role: "student", IsActive: true}),
	}
	r := setupAdminUserHandlerTest(repo)

	req, _ := http.NewRequest(http.MethodPost, "/api/v1/admin/users/3/reset-password", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi status 200, didapat %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                          `json:"success"`
		Data    service.ResetPasswordResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}
	if !resp.Success || resp.Data.TemporaryPassword == "" || !resp.Data.MustChangePassword {
		t.Errorf("Respons tidak sesuai: %+v", resp)
	}
	if repo.lastResetID != 3 || repo.lastResetHash == "" {
		t.Errorf("Repository tidak dipanggil dengan benar: id=%d", repo.lastResetID)
	}
}

// postChangeSubject mengirim body JSON ke POST /admin/users/:id/subject-change.
func postChangeSubject(r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminUserHandler_SubjectChangePreview_Success(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{
		userByID: ptrUserHandler(model.User{
			ID: 2, Email: "guru@learntrace.test", Role: "teacher", IsActive: true,
			Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru Contoh"},
		}),
		impact: &repository.TeacherSubjectChangeImpact{
			TeacherID: 1, TeacherName: "Guru Contoh",
			SubjectID: 1, SubjectName: "Pemrograman Web",
			Classes: []repository.ClassSubjectImpact{
				{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
				{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 2},
			},
		},
		replacements: []model.Teacher{{ID: 5, Name: "Guru Pengganti"}},
	}
	r := setupAdminUserHandlerTest(repo)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/admin/users/2/subject-change", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Success bool                                 `json:"success"`
		Data    service.SubjectChangePreviewResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}
	if !resp.Success || !resp.Data.CanChange {
		t.Errorf("Respons pratinjau tidak sesuai: %+v", resp)
	}
	if len(resp.Data.AffectedClasses) != 2 || resp.Data.AffectedClasses[1].Action != "handover" {
		t.Errorf("Data kelas tidak sesuai: %+v", resp.Data.AffectedClasses)
	}
	if len(resp.Data.AffectedClasses[1].ReplacementTeachers) != 1 || resp.Data.AffectedClasses[1].ReplacementTeachers[0].ID != 5 {
		t.Errorf("Guru pengganti tidak sesuai: %+v", resp.Data.AffectedClasses[1].ReplacementTeachers)
	}
}

func TestAdminUserHandler_SubjectChangePreview_NotFound(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		repo     *mockAdminUserRepoForHandler
		wantHTTP int
		wantCode string
	}{
		{"ID bukan angka", "/api/v1/admin/users/abc/subject-change", &mockAdminUserRepoForHandler{}, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"pengguna tidak ada", "/api/v1/admin/users/99/subject-change", &mockAdminUserRepoForHandler{}, http.StatusNotFound, "USER_NOT_FOUND"},
		{"bukan guru", "/api/v1/admin/users/3/subject-change", &mockAdminUserRepoForHandler{userByID: ptrUserHandler(sampleStudentUser())}, http.StatusNotFound, "TEACHER_NOT_FOUND"},
		{"guru belum punya mapel", "/api/v1/admin/users/2/subject-change", &mockAdminUserRepoForHandler{
			userByID: ptrUserHandler(model.User{ID: 2, Role: "teacher", Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru"}}),
		}, http.StatusNotFound, "TEACHER_SUBJECT_NOT_FOUND"},
		{"database error", "/api/v1/admin/users/2/subject-change", &mockAdminUserRepoForHandler{
			userByID:  ptrUserHandler(model.User{ID: 2, Role: "teacher", Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru"}}),
			impactErr: errors.New("db putus"),
		}, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)
			req, _ := http.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantHTTP {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantHTTP, w.Code, w.Body.String())
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}

func TestAdminUserHandler_ChangeSubject_Success(t *testing.T) {
	repo := &mockAdminUserRepoForHandler{
		userByID: ptrUserHandler(model.User{
			ID: 2, Email: "guru@learntrace.test", Role: "teacher", IsActive: true,
			Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru Contoh"},
		}),
		subjectExists: true,
		impact: &repository.TeacherSubjectChangeImpact{
			TeacherID: 1, TeacherName: "Guru Contoh",
			SubjectID: 1, SubjectName: "Pemrograman Web",
			Classes: []repository.ClassSubjectImpact{
				{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
				{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 2},
			},
		},
		replacements: []model.Teacher{{ID: 5, Name: "Guru Pengganti"}},
	}
	r := setupAdminUserHandlerTest(repo)

	w := postChangeSubject(r, "/api/v1/admin/users/2/subject-change", `{
		"subject_id": 2,
		"confirm_detach": true,
		"handovers": [{"class_subject_id": 11, "replacement_teacher_id": 5}]
	}`)

	if w.Code != http.StatusOK {
		t.Fatalf("Ekspektasi HTTP 200, didapat %d. Body: %s", w.Code, w.Body.String())
	}
	if !repo.changeCalled || repo.lastChangeTeacher != 1 || repo.lastChangeSubject != 2 {
		t.Errorf("Repository tidak dipanggil dengan benar: %+v", repo)
	}
	if len(repo.lastHandovers) != 1 || repo.lastHandovers[0].ClassSubjectID != 11 {
		t.Errorf("Handover tidak diteruskan: %+v", repo.lastHandovers)
	}
}

func TestAdminUserHandler_ChangeSubject_ErrorMapping(t *testing.T) {
	teacher := func() *model.User {
		return ptrUserHandler(model.User{
			ID: 2, Email: "guru@learntrace.test", Role: "teacher", IsActive: true,
			Teacher: &model.Teacher{ID: 1, UserID: 2, Name: "Guru Contoh"},
		})
	}
	impact := func(classes ...repository.ClassSubjectImpact) *repository.TeacherSubjectChangeImpact {
		return &repository.TeacherSubjectChangeImpact{
			TeacherID: 1, TeacherName: "Guru Contoh",
			SubjectID: 1, SubjectName: "Pemrograman Web",
			Classes: classes,
		}
	}
	withReplacement := []model.Teacher{{ID: 5, Name: "Guru Pengganti"}}

	tests := []struct {
		name     string
		path     string
		body     string
		repo     *mockAdminUserRepoForHandler
		wantHTTP int
		wantCode string
	}{
		{
			name: "JSON rusak", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":`,
			repo: &mockAdminUserRepoForHandler{}, wantHTTP: http.StatusBadRequest, wantCode: "VALIDATION_ERROR",
		},
		{
			name: "subject_id tidak dikirim", path: "/api/v1/admin/users/2/subject-change", body: `{"confirm_detach":true}`,
			repo:     &mockAdminUserRepoForHandler{userByID: teacher(), impact: impact()},
			wantHTTP: http.StatusBadRequest, wantCode: "SUBJECT_REQUIRED",
		},
		{
			name: "mapel sama", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":1}`,
			repo:     &mockAdminUserRepoForHandler{userByID: teacher(), impact: impact()},
			wantHTTP: http.StatusBadRequest, wantCode: "SUBJECT_UNCHANGED",
		},
		{
			name: "mapel tidak ada", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":99}`,
			repo:     &mockAdminUserRepoForHandler{userByID: teacher(), impact: impact(), subjectExists: false},
			wantHTTP: http.StatusNotFound, wantCode: "SUBJECT_NOT_FOUND",
		},
		{
			name: "kelas bertugas tanpa handover", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":2,"confirm_detach":true}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: teacher(), subjectExists: true,
				impact:       impact(repository.ClassSubjectImpact{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 1}),
				replacements: withReplacement,
			},
			wantHTTP: http.StatusConflict, wantCode: "SUBJECT_CHANGE_HANDOVER_REQUIRED",
		},
		{
			name: "kelas kosong tanpa konfirmasi", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":2}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: teacher(), subjectExists: true,
				impact: impact(repository.ClassSubjectImpact{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0}),
			},
			wantHTTP: http.StatusConflict, wantCode: "SUBJECT_CHANGE_CONFIRMATION_REQUIRED",
		},
		{
			name: "guru pengganti tidak valid", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":2,"confirm_detach":true,"handovers":[{"class_subject_id":10,"replacement_teacher_id":99}]}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: teacher(), subjectExists: true,
				impact:       impact(repository.ClassSubjectImpact{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 1}),
				replacements: withReplacement,
			},
			wantHTTP: http.StatusBadRequest, wantCode: "REPLACEMENT_TEACHER_INVALID",
		},
		{
			name: "penautan kelas tidak ada", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":2,"confirm_detach":true,"handovers":[{"class_subject_id":99,"replacement_teacher_id":5}]}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: teacher(), subjectExists: true,
				impact:       impact(repository.ClassSubjectImpact{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 1}),
				replacements: withReplacement,
			},
			wantHTTP: http.StatusNotFound, wantCode: "CLASS_SUBJECT_NOT_FOUND",
		},
		{
			name: "konflik dari repository", path: "/api/v1/admin/users/2/subject-change", body: `{"subject_id":2,"confirm_detach":true}`,
			repo: &mockAdminUserRepoForHandler{
				userByID: teacher(), subjectExists: true, impact: impact(),
				changeErr: repository.ErrClassSubjectInUse,
			},
			wantHTTP: http.StatusConflict, wantCode: "CLASS_SUBJECT_IN_USE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)
			w := postChangeSubject(r, tt.path, tt.body)

			if w.Code != tt.wantHTTP {
				t.Fatalf("Ekspektasi HTTP %d, didapat %d. Body: %s", tt.wantHTTP, w.Code, w.Body.String())
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}

func TestAdminUserHandler_ResetPassword_Errors(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		repo     *mockAdminUserRepoForHandler
		wantCode string
		wantHTTP int
	}{
		{"ID bukan angka", "/api/v1/admin/users/abc/reset-password", &mockAdminUserRepoForHandler{}, "VALIDATION_ERROR", http.StatusBadRequest},
		{"pengguna tidak ada", "/api/v1/admin/users/99/reset-password", &mockAdminUserRepoForHandler{}, "USER_NOT_FOUND", http.StatusNotFound},
		{"akun admin disembunyikan", "/api/v1/admin/users/1/reset-password", &mockAdminUserRepoForHandler{userByID: ptrUserHandler(model.User{ID: 1, Role: "admin"})}, "USER_NOT_FOUND", http.StatusNotFound},
		{"database error", "/api/v1/admin/users/3/reset-password", &mockAdminUserRepoForHandler{err: errors.New("db putus")}, "INTERNAL_SERVER_ERROR", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupAdminUserHandlerTest(tt.repo)
			req, _ := http.NewRequest(http.MethodPost, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantHTTP {
				t.Fatalf("Ekspektasi status %d, didapat %d", tt.wantHTTP, w.Code)
			}
			var resp response.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			if resp.Error != tt.wantCode {
				t.Errorf("Ekspektasi error code %s, didapat %v", tt.wantCode, resp.Error)
			}
		})
	}
}
