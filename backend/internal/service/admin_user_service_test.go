package service_test

import (
	"errors"
	"testing"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

// mockAdminUserRepository adalah repository palsu untuk menguji aturan bisnis
// service tanpa database nyata.
type mockAdminUserRepository struct {
	classes    []model.Class
	subjects   []model.Subject
	users      []model.User
	total      int64
	err        error
	lastFilter repository.AdminUserFilter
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
	if repo.lastFilter.Offset != 0 || repo.lastFilter.Limit != 10 {
		t.Errorf("Ekspektasi offset=0 limit=10, didapat offset=%d limit=%d", repo.lastFilter.Offset, repo.lastFilter.Limit)
	}
	if result.Page != 1 || result.Limit != 10 {
		t.Errorf("Ekspektasi respons page=1 limit=10, didapat page=%d limit=%d", result.Page, result.Limit)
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
