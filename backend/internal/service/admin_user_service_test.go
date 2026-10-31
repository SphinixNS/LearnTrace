package service_test

import (
	"errors"
	"strings"
	"testing"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"

	"golang.org/x/crypto/bcrypt"
)

// mockAdminUserRepository adalah repository palsu untuk menguji aturan bisnis
// service tanpa database nyata.
type mockAdminUserRepository struct {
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

func (m *mockAdminUserRepository) ListClasses() ([]model.Class, error) {
	return m.classes, m.err
}

func (m *mockAdminUserRepository) ListSubjects() ([]model.Subject, error) {
	return m.subjects, m.err
}

func (m *mockAdminUserRepository) ListUsers(filter repository.AdminUserFilter) ([]model.User, error) {
	m.lastFilter = filter
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func (m *mockAdminUserRepository) CountUsers(filter repository.AdminUserFilter) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.total, nil
}

func (m *mockAdminUserRepository) FindUserByID(id int64) (*model.User, error) {
	m.lastID = id
	if m.err != nil {
		return nil, m.err
	}
	if m.userByID == nil {
		return nil, repository.ErrUserNotFound
	}
	return m.userByID, nil
}

func (m *mockAdminUserRepository) EmailExists(email string) (bool, error) {
	m.lastEmail = email
	if m.err != nil {
		return false, m.err
	}
	return m.emailExists, nil
}

func (m *mockAdminUserRepository) ClassExists(id int64) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.classExists, nil
}

func (m *mockAdminUserRepository) SubjectExists(id int64) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return m.subjectExists, nil
}

func (m *mockAdminUserRepository) CreateUser(data repository.NewUserData) (*model.User, error) {
	m.lastNewUser = data
	if m.createErr != nil {
		return nil, m.createErr
	}
	if m.createdUser != nil {
		return m.createdUser, nil
	}
	return &model.User{ID: 10, Email: data.Email, Role: data.Role, IsActive: data.IsActive}, nil
}

func (m *mockAdminUserRepository) EmailExistsExcept(email string, excludeUserID int64) (bool, error) {
	m.lastEmail = email
	m.lastID = excludeUserID
	if m.err != nil {
		return false, m.err
	}
	return m.emailExistsExcept, nil
}

func (m *mockAdminUserRepository) UpdateUser(id int64, data repository.UpdateUserData) (*model.User, error) {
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

func (m *mockAdminUserRepository) ResetUserPassword(id int64, passwordHash string) error {
	m.lastResetID = id
	m.lastResetHash = passwordHash
	return m.resetErr
}

func (m *mockAdminUserRepository) UpdateUserStatus(id int64, isActive bool) (*model.User, error) {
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

func (m *mockAdminUserRepository) GetTeacherSubjectChangeImpact(teacherID int64) (*repository.TeacherSubjectChangeImpact, error) {
	if m.impactErr != nil {
		return nil, m.impactErr
	}
	if m.impact == nil {
		return nil, repository.ErrTeacherSubjectNotFound
	}
	return m.impact, nil
}

func (m *mockAdminUserRepository) ListReplacementTeachers(subjectID, excludeTeacherID int64) ([]model.Teacher, error) {
	if m.replacementsErr != nil {
		return nil, m.replacementsErr
	}
	return m.replacements, nil
}

func (m *mockAdminUserRepository) ChangeTeacherSubject(teacherID, subjectID int64, handovers []repository.SubjectHandover) error {
	m.changeCalled = true
	m.lastChangeTeacher = teacherID
	m.lastChangeSubject = subjectID
	m.lastHandovers = handovers
	return m.changeErr
}

func TestAdminUserService_ListUsers_NormalizesInput(t *testing.T) {
	repo := &mockAdminUserRepository{}
	svc := service.NewAdminUserService(repo)

	result, err := svc.ListUsers(service.ListUsersQuery{
		Role:   "  TEACHER ",
		Status: " ACTIVE ",
		Search: "  budi  ",
		Page:   0,
		Limit:  0,
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastFilter.Role != "teacher" {
		t.Errorf("Ekspektasi role dinormalisasi menjadi teacher, didapat %q", repo.lastFilter.Role)
	}
	if repo.lastFilter.Status != "active" {
		t.Errorf("Ekspektasi status dinormalisasi menjadi active, didapat %q", repo.lastFilter.Status)
	}
	if repo.lastFilter.Search != "budi" {
		t.Errorf("Ekspektasi search di-trim menjadi budi, didapat %q", repo.lastFilter.Search)
	}
	if repo.lastFilter.Offset != 0 || repo.lastFilter.Limit != 20 {
		t.Errorf("Ekspektasi offset=0 limit=20, didapat offset=%d limit=%d", repo.lastFilter.Offset, repo.lastFilter.Limit)
	}
	if result.Page != 1 || result.Limit != 20 {
		t.Errorf("Ekspektasi respons page=1 limit=20, didapat page=%d limit=%d", result.Page, result.Limit)
	}
}

func TestAdminUserService_ListUsers_ClampsLimitAndComputesOffset(t *testing.T) {
	repo := &mockAdminUserRepository{}
	svc := service.NewAdminUserService(repo)

	result, err := svc.ListUsers(service.ListUsersQuery{Page: 3, Limit: 500})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastFilter.Limit != 100 {
		t.Errorf("Ekspektasi limit dipotong menjadi 100, didapat %d", repo.lastFilter.Limit)
	}
	if repo.lastFilter.Offset != 200 {
		t.Errorf("Ekspektasi offset=(3-1)*100=200, didapat %d", repo.lastFilter.Offset)
	}
	if result.Limit != 100 {
		t.Errorf("Ekspektasi respons limit=100, didapat %d", result.Limit)
	}
}

func TestAdminUserService_ListUsers_RejectsUnknownRole(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.ListUsers(service.ListUsersQuery{Role: "admin"})
	if !errors.Is(err, service.ErrInvalidRoleFilter) {
		t.Fatalf("Ekspektasi ErrInvalidRoleFilter, didapat: %v", err)
	}
}

func TestAdminUserService_ListUsers_RejectsUnknownStatus(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.ListUsers(service.ListUsersQuery{Status: "deleted"})
	if !errors.Is(err, service.ErrInvalidStatusFilter) {
		t.Fatalf("Ekspektasi ErrInvalidStatusFilter, didapat: %v", err)
	}
}

func TestAdminUserService_ListUsers_MapsMissingRelationsToNull(t *testing.T) {
	repo := &mockAdminUserRepository{
		total: 2,
		users: []model.User{
			{
				ID:       2,
				Email:    "guru@learntrace.test",
				Role:     "teacher",
				IsActive: true,
				Teacher: &model.Teacher{
					ID:     2,
					UserID: 2,
					Name:   "Guru Tanpa Mapel",
					// TeacherSubjects sengaja kosong: guru belum punya mapel.
				},
			},
			{
				ID:       3,
				Email:    "siswa@learntrace.test",
				Role:     "student",
				IsActive: true,
				Student: &model.Student{
					ID:     1,
					UserID: 3,
					Name:   "Siswa Tanpa Kelas",
					// ClassStudents sengaja kosong: siswa belum masuk kelas.
				},
			},
		},
	}
	svc := service.NewAdminUserService(repo)

	result, err := svc.ListUsers(service.ListUsersQuery{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 2 {
		t.Fatalf("Ekspektasi total=2 dengan 2 item, didapat total=%d item=%d", result.Total, len(result.Items))
	}

	guru := result.Items[0]
	if guru.Name != "Guru Tanpa Mapel" {
		t.Errorf("Ekspektasi nama dari profil Teacher, didapat %q", guru.Name)
	}
	if guru.ClassID != nil || guru.ClassName != nil || guru.SubjectID != nil || guru.SubjectName != nil {
		t.Errorf("Ekspektasi kelas/mapel null untuk guru tanpa mapel, didapat: %+v", guru)
	}

	siswa := result.Items[1]
	if siswa.Name != "Siswa Tanpa Kelas" {
		t.Errorf("Ekspektasi nama dari profil Student, didapat %q", siswa.Name)
	}
	if siswa.ClassID != nil || siswa.ClassName != nil || siswa.SubjectID != nil || siswa.SubjectName != nil {
		t.Errorf("Ekspektasi kelas/mapel null untuk siswa tanpa kelas, didapat: %+v", siswa)
	}
}

func TestAdminUserService_ListUsers_ReturnsEmptySliceNotNil(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	result, err := svc.ListUsers(service.ListUsersQuery{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	// Frontend memanggil data.items.map(); null akan membuat halaman error.
	if result.Items == nil {
		t.Errorf("Ekspektasi items berupa array kosong, bukan null")
	}
}

func TestAdminUserService_GetUserByID_MapsProfile(t *testing.T) {
	siswa := model.User{
		ID:       3,
		Email:    "siswa@learntrace.test",
		Role:     "student",
		IsActive: true,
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
	}
	repo := &mockAdminUserRepository{userByID: &siswa}
	svc := service.NewAdminUserService(repo)

	result, err := svc.GetUserByID(3)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if repo.lastID != 3 {
		t.Errorf("Ekspektasi ID yang diminta 3, didapat %d", repo.lastID)
	}
	if result.ID != 3 || result.Name != "Siswa Contoh" || result.Role != "student" {
		t.Errorf("Data pengguna tidak sesuai: %+v", result)
	}
	if result.ClassID == nil || *result.ClassID != 7 || result.ClassName == nil || *result.ClassName != "XII RPL 1" {
		t.Errorf("Kelas siswa tidak sesuai: %+v", result)
	}
}

func TestAdminUserService_GetUserByID_NotFound(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.GetUserByID(99)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi ErrUserNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_GetUserByID_AdminIsHidden(t *testing.T) {
	admin := model.User{
		ID:    1,
		Email: "admin@learntrace.test",
		Role:  "admin",
		Admin: &model.Admin{ID: 1, UserID: 1, Name: "Administrator"},
	}
	svc := service.NewAdminUserService(&mockAdminUserRepository{userByID: &admin})

	_, err := svc.GetUserByID(1)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi akun admin dianggap tidak ditemukan, didapat: %v", err)
	}
}

func TestAdminUserService_GetUserByID_DatabaseError(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{
		err: errors.New("koneksi database putus"),
	})

	_, err := svc.GetUserByID(3)
	if err == nil || errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi error database diteruskan apa adanya, didapat: %v", err)
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

func TestAdminUserService_CreateUser_StudentSuccess(t *testing.T) {
	repo := &mockAdminUserRepository{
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
	svc := service.NewAdminUserService(repo)

	result, err := svc.CreateUser(service.CreateUserRequest{
		Name:     "  Siswa Baru ",
		Email:    "  SISWA.BARU@LearnTrace.Test ",
		Password: "Rahasia123",
		Role:     " Student ",
		ClassID:  int64Ptr(7),
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastNewUser.Role != "student" || repo.lastNewUser.ClassID != 7 {
		t.Errorf("Data siswa yang disimpan tidak sesuai: %+v", repo.lastNewUser)
	}
	if repo.lastNewUser.Name != "Siswa Baru" {
		t.Errorf("Ekspektasi nama di-trim, didapat %q", repo.lastNewUser.Name)
	}
	if repo.lastNewUser.Email != "siswa.baru@learntrace.test" {
		t.Errorf("Ekspektasi email di-trim dan huruf kecil, didapat %q", repo.lastNewUser.Email)
	}
	if !repo.lastNewUser.IsActive || !repo.lastNewUser.MustChangePassword {
		t.Errorf("Ekspektasi akun baru aktif dan wajib ganti password: %+v", repo.lastNewUser)
	}
	if repo.lastNewUser.PasswordHash == "" || repo.lastNewUser.PasswordHash == "Rahasia123" {
		t.Errorf("Ekspektasi password di-hash, didapat %q", repo.lastNewUser.PasswordHash)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.lastNewUser.PasswordHash), []byte("Rahasia123")); err != nil {
		t.Errorf("Hash password tidak cocok dengan password asli: %v", err)
	}

	if result.ID != 10 || result.Name != "Siswa Baru" || result.Role != "student" {
		t.Errorf("Data hasil tidak sesuai: %+v", result)
	}
	if result.ClassID == nil || *result.ClassID != 7 || result.ClassName == nil || *result.ClassName != "XII RPL 1" {
		t.Errorf("Kelas hasil tidak sesuai: %+v", result)
	}
}

func TestAdminUserService_CreateUser_TeacherSuccess(t *testing.T) {
	repo := &mockAdminUserRepository{
		subjectExists: true,
		createdUser: &model.User{
			ID:       11,
			Email:    "guru.baru@learntrace.test",
			Role:     "teacher",
			IsActive: true,
			Teacher: &model.Teacher{
				ID:     6,
				UserID: 11,
				Name:   "Guru Baru",
				TeacherSubjects: []model.TeacherSubject{
					{ID: 1, TeacherID: 6, SubjectID: 3, Subject: model.Subject{ID: 3, Name: "Basis Data"}},
				},
			},
		},
	}
	svc := service.NewAdminUserService(repo)

	result, err := svc.CreateUser(service.CreateUserRequest{
		Name:      "Guru Baru",
		Email:     "guru.baru@learntrace.test",
		Password:  "Rahasia123",
		Role:      "teacher",
		SubjectID: int64Ptr(3),
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastNewUser.Role != "teacher" || repo.lastNewUser.SubjectID != 3 || repo.lastNewUser.ClassID != 0 {
		t.Errorf("Data guru yang disimpan tidak sesuai: %+v", repo.lastNewUser)
	}
	if result.SubjectID == nil || *result.SubjectID != 3 || result.SubjectName == nil || *result.SubjectName != "Basis Data" {
		t.Errorf("Mapel hasil tidak sesuai: %+v", result)
	}
}

func TestAdminUserService_CreateUser_ValidationErrors(t *testing.T) {
	validStudent := func() service.CreateUserRequest {
		return service.CreateUserRequest{
			Name:     "Siswa Baru",
			Email:    "siswa.baru@learntrace.test",
			Password: "Rahasia123",
			Role:     "student",
			ClassID:  int64Ptr(7),
		}
	}

	tests := []struct {
		name      string
		repo      *mockAdminUserRepository
		req       service.CreateUserRequest
		wantError error
	}{
		{
			name:      "nama kosong",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "  ", Email: "a@b.test", Password: "Rahasia123", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrNameRequired,
		},
		{
			name:      "nama terlalu panjang",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: strings.Repeat("A", 121), Email: "a@b.test", Password: "Rahasia123", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrNameTooLong,
		},
		{
			name:      "email kosong",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: "", Password: "Rahasia123", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrEmailRequired,
		},
		{
			name:      "email terlalu panjang",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: strings.Repeat("a", 174) + "@b.test", Password: "Rahasia123", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrEmailTooLong,
		},
		{
			name:      "email salah format",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: "bukan-email", Password: "Rahasia123", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrEmailInvalid,
		},
		{
			name:      "password kosong",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrPasswordRequired,
		},
		{
			name:      "password kurang dari 8 karakter",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "pendek", Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrPasswordTooShort,
		},
		{
			name:      "password lebih dari 72 byte",
			repo:      &mockAdminUserRepository{classExists: true},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: strings.Repeat("a", 73), Role: "student", ClassID: int64Ptr(7)},
			wantError: service.ErrPasswordTooLong,
		},
		{
			name:      "role kosong",
			repo:      &mockAdminUserRepository{},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: ""},
			wantError: service.ErrRoleRequired,
		},
		{
			name:      "role admin ditolak",
			repo:      &mockAdminUserRepository{},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: "admin"},
			wantError: service.ErrRoleNotAllowed,
		},
		{
			name:      "role asing ditolak",
			repo:      &mockAdminUserRepository{},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: "guru"},
			wantError: service.ErrRoleNotAllowed,
		},
		{
			name:      "siswa tanpa kelas",
			repo:      &mockAdminUserRepository{},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: "student"},
			wantError: service.ErrClassRequired,
		},
		{
			name:      "kelas tidak ada",
			repo:      &mockAdminUserRepository{classExists: false},
			req:       validStudent(),
			wantError: service.ErrClassNotFound,
		},
		{
			name:      "guru tanpa mapel",
			repo:      &mockAdminUserRepository{},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: "teacher"},
			wantError: service.ErrSubjectRequired,
		},
		{
			name:      "mapel tidak ada",
			repo:      &mockAdminUserRepository{subjectExists: false},
			req:       service.CreateUserRequest{Name: "A", Email: "a@b.test", Password: "Rahasia123", Role: "teacher", SubjectID: int64Ptr(99)},
			wantError: service.ErrSubjectNotFound,
		},
		{
			name:      "email sudah dipakai",
			repo:      &mockAdminUserRepository{classExists: true, emailExists: true},
			req:       validStudent(),
			wantError: service.ErrEmailAlreadyUsed,
		},
		{
			name:      "email bentrok saat disimpan",
			repo:      &mockAdminUserRepository{classExists: true, createErr: repository.ErrDuplicateEmail},
			req:       validStudent(),
			wantError: service.ErrEmailAlreadyUsed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminUserService(tt.repo)

			_, err := svc.CreateUser(tt.req)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Ekspektasi %v, didapat: %v", tt.wantError, err)
			}
		})
	}
}

func TestAdminUserService_CreateUser_DatabaseError(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{
		classExists: true,
		err:         errors.New("koneksi database putus"),
	})

	_, err := svc.CreateUser(service.CreateUserRequest{
		Name:     "Siswa Baru",
		Email:    "siswa.baru@learntrace.test",
		Password: "Rahasia123",
		Role:     "student",
		ClassID:  int64Ptr(7),
	})
	if err == nil {
		t.Fatal("Ekspektasi error database diteruskan, didapat nil")
	}
	if errors.Is(err, service.ErrClassNotFound) || errors.Is(err, service.ErrEmailAlreadyUsed) {
		t.Fatalf("Error database tidak boleh disamakan dengan error validasi, didapat: %v", err)
	}
}

// existingStudent mengembalikan model user siswa yang sudah punya kelas.
func existingStudent() model.User {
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

// existingTeacher mengembalikan model user guru yang sudah punya mapel.
func existingTeacher() model.User {
	return model.User{
		ID:       2,
		Email:    "guru@learntrace.test",
		Role:     "teacher",
		IsActive: true,
		Teacher: &model.Teacher{
			ID:     1,
			UserID: 2,
			Name:   "Guru Contoh",
			TeacherSubjects: []model.TeacherSubject{
				{ID: 1, TeacherID: 1, SubjectID: 1, Subject: model.Subject{ID: 1, Name: "Pemrograman Web"}},
			},
		},
	}
}

func TestAdminUserService_UpdateUser_StudentMovesClass(t *testing.T) {
	existing := existingStudent()
	repo := &mockAdminUserRepository{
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
	svc := service.NewAdminUserService(repo)

	result, err := svc.UpdateUser(3, service.UpdateUserRequest{
		Name:    "  Siswa Baru ",
		Email:   "  SISWA.BARU@LearnTrace.Test ",
		ClassID: int64Ptr(2),
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastUpdateID != 3 {
		t.Errorf("Ekspektasi ID yang diubah 3, didapat %d", repo.lastUpdateID)
	}
	if repo.lastUpdateData.Role != "student" {
		t.Errorf("Ekspektasi role tetap student, didapat %q", repo.lastUpdateData.Role)
	}
	if repo.lastUpdateData.ClassID != 2 {
		t.Errorf("Ekspektasi class_id 2, didapat %d", repo.lastUpdateData.ClassID)
	}
	if repo.lastUpdateData.Name != "Siswa Baru" {
		t.Errorf("Ekspektasi nama di-trim, didapat %q", repo.lastUpdateData.Name)
	}
	if repo.lastUpdateData.Email != "siswa.baru@learntrace.test" {
		t.Errorf("Ekspektasi email huruf kecil, didapat %q", repo.lastUpdateData.Email)
	}
	if repo.lastID != 3 {
		t.Errorf("Ekspektasi pengecekan email mengecualikan ID 3, didapat %d", repo.lastID)
	}
	if result.ClassID == nil || *result.ClassID != 2 || result.ClassName == nil || *result.ClassName != "XI RPL 2" {
		t.Errorf("Kelas hasil tidak sesuai: %+v", result)
	}
}

func TestAdminUserService_UpdateUser_TeacherChangesSubject(t *testing.T) {
	existing := existingTeacher()
	repo := &mockAdminUserRepository{
		userByID:      &existing,
		subjectExists: true,
		updatedUser: &model.User{
			ID:       2,
			Email:    "guru@learntrace.test",
			Role:     "teacher",
			IsActive: true,
			Teacher: &model.Teacher{
				ID:     1,
				UserID: 2,
				Name:   "Guru Baru",
				TeacherSubjects: []model.TeacherSubject{
					{ID: 1, TeacherID: 1, SubjectID: 2, Subject: model.Subject{ID: 2, Name: "Basis Data"}},
				},
			},
		},
	}
	svc := service.NewAdminUserService(repo)

	result, err := svc.UpdateUser(2, service.UpdateUserRequest{
		Name:      "Guru Baru",
		Email:     "guru@learntrace.test",
		SubjectID: int64Ptr(2),
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.lastUpdateData.Role != "teacher" || repo.lastUpdateData.SubjectID != 2 {
		t.Errorf("Data guru yang diubah tidak sesuai: %+v", repo.lastUpdateData)
	}
	if result.SubjectID == nil || *result.SubjectID != 2 || result.SubjectName == nil || *result.SubjectName != "Basis Data" {
		t.Errorf("Mapel hasil tidak sesuai: %+v", result)
	}
}

func TestAdminUserService_UpdateUser_NotFound(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.UpdateUser(99, service.UpdateUserRequest{
		Name:    "Siapa Saja",
		Email:   "siapa@learntrace.test",
		ClassID: int64Ptr(1),
	})
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi ErrUserNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_UpdateUser_AdminIsHidden(t *testing.T) {
	admin := model.User{
		ID:    1,
		Email: "admin@learntrace.test",
		Role:  "admin",
		Admin: &model.Admin{ID: 1, UserID: 1, Name: "Administrator"},
	}
	svc := service.NewAdminUserService(&mockAdminUserRepository{userByID: &admin})

	_, err := svc.UpdateUser(1, service.UpdateUserRequest{
		Name:  "Administrator",
		Email: "admin@learntrace.test",
	})
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi akun admin dianggap tidak ditemukan, didapat: %v", err)
	}
}

func TestAdminUserService_UpdateUser_ValidationErrors(t *testing.T) {
	tests := []struct {
		name      string
		repo      *mockAdminUserRepository
		id        int64
		req       service.UpdateUserRequest
		wantError error
	}{
		{
			name:      "nama kosong",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: "  ", Email: "a@b.test", ClassID: int64Ptr(1)},
			wantError: service.ErrNameRequired,
		},
		{
			name:      "nama terlalu panjang",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: strings.Repeat("A", 121), Email: "a@b.test", ClassID: int64Ptr(1)},
			wantError: service.ErrNameTooLong,
		},
		{
			name:      "email kosong",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "", ClassID: int64Ptr(1)},
			wantError: service.ErrEmailRequired,
		},
		{
			name:      "email terlalu panjang",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: strings.Repeat("a", 174) + "@b.test", ClassID: int64Ptr(1)},
			wantError: service.ErrEmailTooLong,
		},
		{
			name:      "email salah format",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "bukan-email", ClassID: int64Ptr(1)},
			wantError: service.ErrEmailInvalid,
		},
		{
			name:      "siswa tanpa kelas",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent())},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test"},
			wantError: service.ErrClassRequired,
		},
		{
			name:      "kelas tidak ada",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: false},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test", ClassID: int64Ptr(99)},
			wantError: service.ErrClassNotFound,
		},
		{
			name:      "guru tanpa mapel",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingTeacher())},
			id:        2,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test"},
			wantError: service.ErrSubjectRequired,
		},
		{
			name:      "mapel tidak ada",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingTeacher()), subjectExists: false},
			id:        2,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test", SubjectID: int64Ptr(99)},
			wantError: service.ErrSubjectNotFound,
		},
		{
			name:      "email dipakai akun lain",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true, emailExistsExcept: true},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "dipakai@learntrace.test", ClassID: int64Ptr(1)},
			wantError: service.ErrEmailAlreadyUsed,
		},
		{
			name:      "email bentrok saat disimpan",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent()), classExists: true, updateErr: repository.ErrDuplicateEmail},
			id:        3,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test", ClassID: int64Ptr(1)},
			wantError: service.ErrEmailAlreadyUsed,
		},
		{
			name:      "mapel guru masih dipakai kelas",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingTeacher()), subjectExists: true, updateErr: repository.ErrTeacherSubjectInUse},
			id:        2,
			req:       service.UpdateUserRequest{Name: "A", Email: "a@b.test", SubjectID: int64Ptr(2)},
			wantError: service.ErrTeacherSubjectInUse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminUserService(tt.repo)

			_, err := svc.UpdateUser(tt.id, tt.req)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Ekspektasi %v, didapat: %v", tt.wantError, err)
			}
		})
	}
}

func TestAdminUserService_UpdateUser_DatabaseError(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{
		err: errors.New("koneksi database putus"),
	})

	_, err := svc.UpdateUser(3, service.UpdateUserRequest{
		Name:    "Siswa Baru",
		Email:   "siswa@learntrace.test",
		ClassID: int64Ptr(1),
	})
	if err == nil || errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi error database diteruskan apa adanya, didapat: %v", err)
	}
}

// ptrUser mengembalikan pointer ke salinan user, supaya setiap kasus tes punya
// objek sendiri dan tidak saling memengaruhi.
func ptrUser(u model.User) *model.User {
	return &u
}

// boolPtr mengembalikan pointer ke nilai bool.
func boolPtr(v bool) *bool {
	return &v
}

func TestAdminUserService_UpdateUserStatus_TogglesValue(t *testing.T) {
	tests := []struct {
		name     string
		isActive bool
	}{
		{name: "nonaktifkan", isActive: false},
		{name: "aktifkan", isActive: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			existing := existingStudent()
			existing.IsActive = !tt.isActive

			repo := &mockAdminUserRepository{
				userByID: ptrUser(existing),
				statusUpdatedUser: &model.User{
					ID:       3,
					Email:    "siswa@learntrace.test",
					Role:     "student",
					IsActive: tt.isActive,
					Student:  existing.Student,
				},
			}
			svc := service.NewAdminUserService(repo)

			result, err := svc.UpdateUserStatus(3, service.UpdateUserStatusRequest{IsActive: boolPtr(tt.isActive)})
			if err != nil {
				t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
			}

			if repo.lastStatusID != 3 {
				t.Errorf("Ekspektasi ID 3, didapat %d", repo.lastStatusID)
			}
			if repo.lastStatusValue != tt.isActive {
				t.Errorf("Ekspektasi is_active=%v, didapat %v", tt.isActive, repo.lastStatusValue)
			}
			if result.IsActive != tt.isActive {
				t.Errorf("Ekspektasi hasil is_active=%v, didapat %v", tt.isActive, result.IsActive)
			}
			if result.Name != "Siswa Contoh" || result.Role != "student" {
				t.Errorf("Data hasil tidak sesuai: %+v", result)
			}
		})
	}
}

func TestAdminUserService_UpdateUserStatus_MissingField(t *testing.T) {
	repo := &mockAdminUserRepository{userByID: ptrUser(existingStudent())}
	svc := service.NewAdminUserService(repo)

	_, err := svc.UpdateUserStatus(3, service.UpdateUserStatusRequest{})
	if !errors.Is(err, service.ErrStatusRequired) {
		t.Fatalf("Ekspektasi ErrStatusRequired, didapat: %v", err)
	}
	if repo.lastStatusID != 0 {
		t.Errorf("Ekspektasi repository tidak dipanggil, didapat ID %d", repo.lastStatusID)
	}
}

func TestAdminUserService_UpdateUserStatus_NotFound(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.UpdateUserStatus(99, service.UpdateUserStatusRequest{IsActive: boolPtr(false)})
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi ErrUserNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_UpdateUserStatus_AdminIsHidden(t *testing.T) {
	admin := model.User{
		ID:    1,
		Email: "admin@learntrace.test",
		Role:  "admin",
		Admin: &model.Admin{ID: 1, UserID: 1, Name: "Administrator"},
	}
	svc := service.NewAdminUserService(&mockAdminUserRepository{userByID: &admin})

	_, err := svc.UpdateUserStatus(1, service.UpdateUserStatusRequest{IsActive: boolPtr(false)})
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi akun admin dianggap tidak ditemukan, didapat: %v", err)
	}
}

func TestAdminUserService_UpdateUserStatus_DatabaseError(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{
		err: errors.New("koneksi database putus"),
	})

	_, err := svc.UpdateUserStatus(3, service.UpdateUserStatusRequest{IsActive: boolPtr(false)})
	if err == nil || errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi error database diteruskan apa adanya, didapat: %v", err)
	}
}

func TestAdminUserService_ResetPassword_Success(t *testing.T) {
	repo := &mockAdminUserRepository{userByID: ptrUser(existingStudent())}
	svc := service.NewAdminUserService(repo)

	result, err := svc.ResetPassword(3)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if len(result.TemporaryPassword) < 8 {
		t.Errorf("Password sementara terlalu pendek: %q", result.TemporaryPassword)
	}
	if !result.MustChangePassword {
		t.Errorf("Ekspektasi must_change_password=true")
	}
	if repo.lastResetID != 3 {
		t.Errorf("Ekspektasi reset untuk ID 3, didapat %d", repo.lastResetID)
	}
	if repo.lastResetHash == result.TemporaryPassword {
		t.Errorf("Password tidak boleh disimpan polos")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.lastResetHash), []byte(result.TemporaryPassword)); err != nil {
		t.Errorf("Hash tidak cocok dengan password sementara: %v", err)
	}
}

func TestAdminUserService_ResetPassword_NotFound(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{})

	_, err := svc.ResetPassword(99)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi ErrUserNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_ResetPassword_AdminIsHidden(t *testing.T) {
	admin := model.User{ID: 1, Email: "admin@learntrace.test", Role: "admin", IsActive: true}
	repo := &mockAdminUserRepository{userByID: &admin}
	svc := service.NewAdminUserService(repo)

	_, err := svc.ResetPassword(1)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi akun admin dianggap tidak ditemukan, didapat: %v", err)
	}
	if repo.lastResetID != 0 {
		t.Errorf("Password admin tidak boleh direset")
	}
}

func TestAdminUserService_ResetPassword_DatabaseError(t *testing.T) {
	repo := &mockAdminUserRepository{userByID: ptrUser(existingStudent()), resetErr: errors.New("koneksi database putus")}
	svc := service.NewAdminUserService(repo)

	_, err := svc.ResetPassword(3)
	if err == nil || errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("Ekspektasi error database diteruskan apa adanya, didapat: %v", err)
	}
}

// teacherSubjectChangeRepo membuat repository palsu untuk guru ID 1 yang
// memegang mapel ID 1 dan punya kelas sesuai daftar classes.
func teacherSubjectChangeRepo(classes []repository.ClassSubjectImpact, replacements []model.Teacher) *mockAdminUserRepository {
	return &mockAdminUserRepository{
		userByID:      ptrUser(existingTeacher()),
		subjectExists: true,
		impact: &repository.TeacherSubjectChangeImpact{
			TeacherID:   1,
			TeacherName: "Guru Contoh",
			SubjectID:   1,
			SubjectName: "Pemrograman Web",
			Classes:     classes,
		},
		replacements: replacements,
	}
}

func TestAdminUserService_GetSubjectChangePreview_NoClasses(t *testing.T) {
	repo := teacherSubjectChangeRepo(nil, nil)
	svc := service.NewAdminUserService(repo)

	result, err := svc.GetSubjectChangePreview(2)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if result.TeacherID != 1 || result.CurrentSubject.ID != 1 || result.CurrentSubject.Name != "Pemrograman Web" {
		t.Errorf("Data pratinjau tidak sesuai: %+v", result)
	}
	if result.AffectedClasses == nil {
		t.Errorf("Ekspektasi affected_classes berupa array kosong, bukan null")
	}
	if !result.CanChange {
		t.Errorf("Ekspektasi can_change=true saat tidak ada kelas")
	}
}

func TestAdminUserService_GetSubjectChangePreview_MarksHandoverAndBlocked(t *testing.T) {
	repo := teacherSubjectChangeRepo([]repository.ClassSubjectImpact{
		{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
		{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 3},
	}, nil)
	svc := service.NewAdminUserService(repo)

	result, err := svc.GetSubjectChangePreview(2)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if len(result.AffectedClasses) != 2 {
		t.Fatalf("Ekspektasi 2 kelas, didapat %d", len(result.AffectedClasses))
	}
	if result.AffectedClasses[0].Action != "detach" {
		t.Errorf("Kelas tanpa tugas harus beraksi detach, didapat %q", result.AffectedClasses[0].Action)
	}
	if result.AffectedClasses[1].Action != "handover" || result.AffectedClasses[1].AssignmentCount != 3 {
		t.Errorf("Kelas bertugas harus beraksi handover, didapat %+v", result.AffectedClasses[1])
	}
	if result.CanChange {
		t.Errorf("Ekspektasi can_change=false karena tidak ada guru pengganti")
	}
}

func TestAdminUserService_GetSubjectChangePreview_NonTeacher(t *testing.T) {
	svc := service.NewAdminUserService(&mockAdminUserRepository{userByID: ptrUser(existingStudent())})

	_, err := svc.GetSubjectChangePreview(3)
	if !errors.Is(err, service.ErrTeacherNotFound) {
		t.Fatalf("Ekspektasi ErrTeacherNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_GetSubjectChangePreview_NoTeacherSubject(t *testing.T) {
	repo := teacherSubjectChangeRepo(nil, nil)
	repo.impactErr = repository.ErrTeacherSubjectNotFound
	svc := service.NewAdminUserService(repo)

	_, err := svc.GetSubjectChangePreview(2)
	if !errors.Is(err, service.ErrTeacherSubjectNotFound) {
		t.Fatalf("Ekspektasi ErrTeacherSubjectNotFound, didapat: %v", err)
	}
}

func TestAdminUserService_ChangeSubject_NoClasses(t *testing.T) {
	repo := teacherSubjectChangeRepo(nil, nil)
	updated := existingTeacher()
	updated.Teacher.TeacherSubjects[0].SubjectID = 2
	updated.Teacher.TeacherSubjects[0].Subject = model.Subject{ID: 2, Name: "Basis Data"}
	repo.userByID = ptrUser(updated)
	svc := service.NewAdminUserService(repo)

	result, err := svc.ChangeSubject(2, service.ChangeSubjectRequest{SubjectID: int64Ptr(2)})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if !repo.changeCalled || repo.lastChangeTeacher != 1 || repo.lastChangeSubject != 2 {
		t.Errorf("Repository tidak dipanggil dengan benar: called=%v teacher=%d subject=%d", repo.changeCalled, repo.lastChangeTeacher, repo.lastChangeSubject)
	}
	if len(repo.lastHandovers) != 0 {
		t.Errorf("Ekspektasi tanpa handover, didapat: %+v", repo.lastHandovers)
	}
	if result.SubjectID == nil || *result.SubjectID != 2 {
		t.Errorf("Ekspektasi hasil memakai mapel baru, didapat: %+v", result)
	}
}

func TestAdminUserService_ChangeSubject_DetachesEmptyClass(t *testing.T) {
	repo := teacherSubjectChangeRepo([]repository.ClassSubjectImpact{
		{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
	}, nil)
	svc := service.NewAdminUserService(repo)

	_, err := svc.ChangeSubject(2, service.ChangeSubjectRequest{
		SubjectID:     int64Ptr(2),
		ConfirmDetach: true,
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if !repo.changeCalled || len(repo.lastHandovers) != 0 {
		t.Errorf("Ekspektasi kelas kosong dilepas tanpa handover, didapat: %+v", repo.lastHandovers)
	}
}

func TestAdminUserService_ChangeSubject_HandoversClassWithAssignments(t *testing.T) {
	repo := teacherSubjectChangeRepo([]repository.ClassSubjectImpact{
		{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 3},
	}, []model.Teacher{{ID: 5, Name: "Guru Pengganti"}})
	svc := service.NewAdminUserService(repo)

	_, err := svc.ChangeSubject(2, service.ChangeSubjectRequest{
		SubjectID: int64Ptr(2),
		Handovers: []service.SubjectHandoverRequest{
			{ClassSubjectID: 11, ReplacementTeacherID: 5},
		},
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if len(repo.lastHandovers) != 1 ||
		repo.lastHandovers[0].ClassSubjectID != 11 ||
		repo.lastHandovers[0].ReplacementTeacherID != 5 {
		t.Errorf("Handover tidak diteruskan dengan benar: %+v", repo.lastHandovers)
	}
}

func TestAdminUserService_ChangeSubject_MixedDetachAndHandover(t *testing.T) {
	repo := teacherSubjectChangeRepo([]repository.ClassSubjectImpact{
		{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
		{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 2},
	}, []model.Teacher{{ID: 5, Name: "Guru Pengganti"}})
	svc := service.NewAdminUserService(repo)

	_, err := svc.ChangeSubject(2, service.ChangeSubjectRequest{
		SubjectID:     int64Ptr(2),
		ConfirmDetach: true,
		Handovers: []service.SubjectHandoverRequest{
			{ClassSubjectID: 11, ReplacementTeacherID: 5},
		},
	})
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if len(repo.lastHandovers) != 1 || repo.lastHandovers[0].ClassSubjectID != 11 {
		t.Errorf("Ekspektasi hanya kelas 11 yang diserahterimakan: %+v", repo.lastHandovers)
	}
}

func TestAdminUserService_ChangeSubject_RejectsBeforeWriting(t *testing.T) {
	twoClasses := []repository.ClassSubjectImpact{
		{ClassSubjectID: 10, ClassID: 1, ClassName: "X RPL 1", AssignmentCount: 0},
		{ClassSubjectID: 11, ClassID: 2, ClassName: "X RPL 2", AssignmentCount: 2},
	}
	withReplacement := []model.Teacher{{ID: 5, Name: "Guru Pengganti"}}

	tests := []struct {
		name      string
		repo      *mockAdminUserRepository
		req       service.ChangeSubjectRequest
		wantError error
	}{
		{
			name:      "subject_id tidak dikirim",
			repo:      teacherSubjectChangeRepo(nil, nil),
			req:       service.ChangeSubjectRequest{ConfirmDetach: true},
			wantError: service.ErrSubjectRequired,
		},
		{
			name:      "mapel sama",
			repo:      teacherSubjectChangeRepo(nil, nil),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(1)},
			wantError: service.ErrSubjectUnchanged,
		},
		{
			name: "mapel baru tidak ada",
			repo: func() *mockAdminUserRepository {
				return &mockAdminUserRepository{userByID: ptrUser(existingTeacher()), subjectExists: false, impact: &repository.TeacherSubjectChangeImpact{SubjectID: 1}}
			}(),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(99)},
			wantError: service.ErrSubjectNotFound,
		},
		{
			name:      "bukan guru",
			repo:      &mockAdminUserRepository{userByID: ptrUser(existingStudent())},
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2)},
			wantError: service.ErrTeacherNotFound,
		},
		{
			name:      "kelas bertugas tanpa handover",
			repo:      teacherSubjectChangeRepo(twoClasses, withReplacement),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2), ConfirmDetach: true},
			wantError: service.ErrTeacherSubjectChangeRequired,
		},
		{
			name:      "kelas kosong tanpa konfirmasi",
			repo:      teacherSubjectChangeRepo(twoClasses[:1], nil),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2)},
			wantError: service.ErrSubjectChangeConfirmRequired,
		},
		{
			name:      "guru pengganti tidak memegang mapel lama",
			repo:      teacherSubjectChangeRepo(twoClasses, withReplacement),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2), Handovers: []service.SubjectHandoverRequest{{ClassSubjectID: 11, ReplacementTeacherID: 99}}},
			wantError: service.ErrReplacementTeacherInvalid,
		},
		{
			name:      "handover dobel",
			repo:      teacherSubjectChangeRepo(twoClasses, withReplacement),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2), Handovers: []service.SubjectHandoverRequest{{ClassSubjectID: 11, ReplacementTeacherID: 5}, {ClassSubjectID: 11, ReplacementTeacherID: 5}}},
			wantError: service.ErrHandoverDuplicate,
		},
		{
			name:      "penautan kelas bukan milik guru",
			repo:      teacherSubjectChangeRepo(twoClasses, withReplacement),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2), Handovers: []service.SubjectHandoverRequest{{ClassSubjectID: 99, ReplacementTeacherID: 5}}},
			wantError: service.ErrClassSubjectNotFound,
		},
		{
			name: "konflik terdeteksi repository",
			repo: func() *mockAdminUserRepository {
				repo := teacherSubjectChangeRepo(nil, nil)
				repo.changeErr = repository.ErrClassSubjectInUse
				return repo
			}(),
			req:       service.ChangeSubjectRequest{SubjectID: int64Ptr(2)},
			wantError: service.ErrClassSubjectInUse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminUserService(tt.repo)

			_, err := svc.ChangeSubject(2, tt.req)
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Ekspektasi %v, didapat: %v", tt.wantError, err)
			}
			if tt.wantError != service.ErrClassSubjectInUse && tt.repo.changeCalled {
				t.Errorf("Repository tidak boleh menulis saat validasi gagal")
			}
		})
	}
}
