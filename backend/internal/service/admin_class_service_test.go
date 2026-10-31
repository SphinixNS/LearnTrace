package service_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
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
	updateID          int64
	updateName        string
	deleteErr         error
	deleteID          int64
	addStudentErr     error
	addStudentClassID int64
	addStudentID      int64
	addStudentMove    bool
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
	m.updateID = id
	m.updateName = name
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	if m.updated != nil {
		return m.updated, nil
	}
	return &model.Class{ID: id, Name: name}, nil
}

func (m *mockAdminClassRepository) DeleteClass(id int64) error {
	m.deleteID = id
	return m.deleteErr
}

func (m *mockAdminClassRepository) AddStudentToClass(classID, studentID int64, move bool) error {
	m.addStudentClassID = classID
	m.addStudentID = studentID
	m.addStudentMove = move
	return m.addStudentErr
}

func (m *mockAdminClassRepository) RemoveStudentFromClass(classID, studentID int64) error {
	m.removeClassID = classID
	m.removeStudentID = studentID
	return m.removeStudentErr
}

func TestAdminClassService_ListClasses_NormalizesPaginationAndMapsItems(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	repo := &mockAdminClassRepository{
		classes: []repository.AdminClassSummary{{
			ID:           4,
			Name:         "XI RPL 1",
			StudentCount: 28,
			SubjectCount: 5,
			CreatedAt:    createdAt,
		}},
		total: 12,
	}
	svc := service.NewAdminClassService(repo)

	result, err := svc.ListClasses(service.ListClassesQuery{
		Search: "  RPL ",
		Page:   0,
		Limit:  500,
	})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if repo.search != "RPL" || repo.filter.Search != "RPL" {
		t.Errorf("search seharusnya di-trim, didapat count=%q list=%q", repo.search, repo.filter.Search)
	}
	if repo.filter.Offset != 0 || repo.filter.Limit != 100 {
		t.Errorf("pagination repo tidak sesuai: %+v", repo.filter)
	}
	if result.Total != 12 || result.Page != 1 || result.Limit != 100 {
		t.Errorf("metadata pagination tidak sesuai: %+v", result)
	}
	if len(result.Items) != 1 {
		t.Fatalf("ekspektasi 1 kelas, didapat %d", len(result.Items))
	}
	item := result.Items[0]
	if item.ID != 4 || item.Name != "XI RPL 1" || item.StudentCount != 28 || item.SubjectCount != 5 || !item.CreatedAt.Equal(createdAt) {
		t.Errorf("item kelas tidak terpetakan dengan benar: %+v", item)
	}
}

func TestAdminClassService_ListClasses_ReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	svc := service.NewAdminClassService(&mockAdminClassRepository{err: wantErr})

	if _, err := svc.ListClasses(service.ListClassesQuery{}); !errors.Is(err, wantErr) {
		t.Fatalf("ekspektasi error repository %v, didapat %v", wantErr, err)
	}
}

func TestAdminClassService_CreateClassTrimsAndReturnsClass(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	repo := &mockAdminClassRepository{created: &model.Class{ID: 9, Name: "XI RPL 2", CreatedAt: createdAt}}
	svc := service.NewAdminClassService(repo)

	result, err := svc.CreateClass(service.CreateClassRequest{Name: "  XI RPL 2  "})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if result.ID != 9 || result.Name != "XI RPL 2" || !result.CreatedAt.Equal(createdAt) {
		t.Errorf("respons kelas tidak sesuai: %+v", result)
	}
}

func TestAdminClassService_CreateClassValidatesName(t *testing.T) {
	svc := service.NewAdminClassService(&mockAdminClassRepository{})

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "empty", input: "  ", wantErr: service.ErrClassNameRequired},
		{name: "too long", input: string(make([]byte, 121)), wantErr: service.ErrClassNameTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CreateClass(service.CreateClassRequest{Name: tt.input})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestAdminClassService_CreateClassMapsDuplicateName(t *testing.T) {
	repo := &mockAdminClassRepository{createErr: repository.ErrDuplicateClassName}
	svc := service.NewAdminClassService(repo)

	if _, err := svc.CreateClass(service.CreateClassRequest{Name: "XI RPL 1"}); !errors.Is(err, service.ErrClassNameAlreadyUsed) {
		t.Fatalf("ekspektasi ErrClassNameAlreadyUsed, didapat %v", err)
	}
}

func TestAdminClassService_GetClassByIDMapsStudentsAndSubjects(t *testing.T) {
	class := &model.Class{
		ID:   3,
		Name: "XI RPL 1",
		ClassStudents: []model.ClassStudent{{
			StudentID: 20,
			Student: model.Student{
				ID:   20,
				Name: "Ayu",
				User: model.User{Email: "ayu@example.test", IsActive: true},
			},
		}},
		ClassSubjects: []model.ClassSubject{{
			ID:        9,
			SubjectID: 4,
			TeacherID: 7,
			Subject:   model.Subject{Name: "Basis Data"},
			Teacher:   model.Teacher{Name: "Budi"},
		}},
	}
	svc := service.NewAdminClassService(&mockAdminClassRepository{class: class})

	result, err := svc.GetClassByID(3)
	if err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if result.ID != 3 || result.Name != "XI RPL 1" || len(result.Students) != 1 || len(result.Subjects) != 1 {
		t.Fatalf("detail kelas tidak sesuai: %+v", result)
	}
	student := result.Students[0]
	if student.ID != 20 || student.Name != "Ayu" || student.Email != "ayu@example.test" || !student.IsActive {
		t.Errorf("detail siswa tidak sesuai: %+v", student)
	}
	subject := result.Subjects[0]
	if subject.ClassSubjectID != 9 || subject.SubjectID != 4 || subject.SubjectName != "Basis Data" || subject.TeacherID != 7 || subject.TeacherName != "Budi" {
		t.Errorf("detail mapel tidak sesuai: %+v", subject)
	}
}

func TestAdminClassService_GetClassByIDMapsNotFound(t *testing.T) {
	svc := service.NewAdminClassService(&mockAdminClassRepository{classErr: repository.ErrClassNotFound})

	if _, err := svc.GetClassByID(99); !errors.Is(err, service.ErrClassNotFound) {
		t.Fatalf("ekspektasi ErrClassNotFound, didapat %v", err)
	}
}

func TestAdminClassService_UpdateClassTrimsAndReturnsUpdatedClass(t *testing.T) {
	createdAt := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	repo := &mockAdminClassRepository{updated: &model.Class{ID: 8, Name: "XI RPL 4", CreatedAt: createdAt}}
	svc := service.NewAdminClassService(repo)

	result, err := svc.UpdateClass(8, service.UpdateClassRequest{Name: " XI RPL 4 "})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if repo.updateID != 8 || repo.updateName != "XI RPL 4" {
		t.Errorf("data update tidak sesuai: id=%d name=%q", repo.updateID, repo.updateName)
	}
	if result.ID != 8 || result.Name != "XI RPL 4" || !result.CreatedAt.Equal(createdAt) {
		t.Errorf("respons update kelas tidak sesuai: %+v", result)
	}
}

func TestAdminClassService_UpdateClassValidatesName(t *testing.T) {
	svc := service.NewAdminClassService(&mockAdminClassRepository{})

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "empty", input: " ", wantErr: service.ErrClassNameRequired},
		{name: "too long", input: string(make([]byte, 121)), wantErr: service.ErrClassNameTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.UpdateClass(1, service.UpdateClassRequest{Name: tt.input})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestAdminClassService_UpdateClassMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "duplicate", repoErr: repository.ErrDuplicateClassName, wantErr: service.ErrClassNameAlreadyUsed},
		{name: "not found", repoErr: repository.ErrClassNotFound, wantErr: service.ErrClassNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminClassService(&mockAdminClassRepository{updateErr: tt.repoErr})
			if _, err := svc.UpdateClass(1, service.UpdateClassRequest{Name: "XI RPL 1"}); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestAdminClassService_DeleteClassSuccess(t *testing.T) {
	repo := &mockAdminClassRepository{}
	svc := service.NewAdminClassService(repo)

	if err := svc.DeleteClass(17); err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if repo.deleteID != 17 {
		t.Errorf("ID yang dihapus=%d, ekspektasi 17", repo.deleteID)
	}
}

func TestAdminClassService_DeleteClassMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "not found", repoErr: repository.ErrClassNotFound, wantErr: service.ErrClassNotFound},
		{name: "not empty", repoErr: repository.ErrClassNotEmpty, wantErr: service.ErrClassNotEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminClassService(&mockAdminClassRepository{deleteErr: tt.repoErr})
			if err := svc.DeleteClass(7); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestAdminClassService_AddStudentToClassPassesRequest(t *testing.T) {
	repo := &mockAdminClassRepository{}
	svc := service.NewAdminClassService(repo)

	err := svc.AddStudentToClass(12, service.AddClassStudentRequest{StudentID: 45, Move: true})
	if err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if repo.addStudentClassID != 12 || repo.addStudentID != 45 || !repo.addStudentMove {
		t.Errorf("data keanggotaan tidak diteruskan dengan benar: %+v", repo)
	}
}

func TestAdminClassService_AddStudentToClassValidatesStudentID(t *testing.T) {
	svc := service.NewAdminClassService(&mockAdminClassRepository{})

	if err := svc.AddStudentToClass(12, service.AddClassStudentRequest{}); !errors.Is(err, service.ErrStudentIDRequired) {
		t.Fatalf("ekspektasi ErrStudentIDRequired, didapat %v", err)
	}
}

func TestAdminClassService_AddStudentToClassMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "class not found", repoErr: repository.ErrClassNotFound, wantErr: service.ErrClassNotFound},
		{name: "student not found", repoErr: repository.ErrStudentNotFound, wantErr: service.ErrStudentNotFound},
		{name: "already in target class", repoErr: repository.ErrStudentAlreadyInClass, wantErr: service.ErrStudentAlreadyInClass},
		{name: "requires move confirmation", repoErr: repository.ErrStudentHasClass, wantErr: service.ErrStudentHasClass},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminClassService(&mockAdminClassRepository{addStudentErr: tt.repoErr})
			if err := svc.AddStudentToClass(12, service.AddClassStudentRequest{StudentID: 45}); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestAdminClassService_RemoveStudentFromClassPassesIDs(t *testing.T) {
	repo := &mockAdminClassRepository{}
	svc := service.NewAdminClassService(repo)

	if err := svc.RemoveStudentFromClass(12, 45); err != nil {
		t.Fatalf("tidak mengharapkan error, didapat: %v", err)
	}
	if repo.removeClassID != 12 || repo.removeStudentID != 45 {
		t.Errorf("ID penghapusan tidak diteruskan dengan benar: class=%d student=%d", repo.removeClassID, repo.removeStudentID)
	}
}

func TestAdminClassService_RemoveStudentFromClassValidatesStudentID(t *testing.T) {
	svc := service.NewAdminClassService(&mockAdminClassRepository{})

	if err := svc.RemoveStudentFromClass(12, 0); !errors.Is(err, service.ErrStudentIDRequired) {
		t.Fatalf("ekspektasi ErrStudentIDRequired, didapat %v", err)
	}
}

func TestAdminClassService_RemoveStudentFromClassMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "class not found", repoErr: repository.ErrClassNotFound, wantErr: service.ErrClassNotFound},
		{name: "student not found", repoErr: repository.ErrStudentNotFound, wantErr: service.ErrStudentNotFound},
		{name: "not enrolled in class", repoErr: repository.ErrStudentNotInClass, wantErr: service.ErrStudentNotInClass},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewAdminClassService(&mockAdminClassRepository{removeStudentErr: tt.repoErr})
			if err := svc.RemoveStudentFromClass(12, 45); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ekspektasi %v, didapat %v", tt.wantErr, err)
			}
		})
	}
}
