package service_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

type mockAdminSubjectRepository struct {
	listSubjectsItems []repository.SubjectItem
	listSubjectsTotal int64
	listSubjectsErr   error
	lastSubjectFilter repository.SubjectFilter

	subjectDetail    *repository.SubjectDetail
	subjectDetailErr error
	lastGetID        int64

	createdSubject    *repository.SubjectItem
	createSubjectErr  error
	lastCreatedName   string

	updatedSubject   *repository.SubjectItem
	updateSubjectErr error
	lastUpdatedID    int64
	lastUpdatedName  string

	deleteSubjectErr error
	lastDeleteID     int64

	teacherOptions    []repository.TeacherOptionItem
	teacherOptionsErr error

	listClassSubjectsItems []repository.ClassSubjectItem
	listClassSubjectsTotal int64
	listClassSubjectsErr   error
	lastClassSubjectFilter repository.ClassSubjectFilter

	createdClassSubject    *repository.ClassSubjectItem
	createClassSubjectErr  error
	lastClassID            int64
	lastSubjectID          int64
	lastTeacherID          int64

	deleteClassSubjectErr error
	lastDeleteCSID        int64
}

func (m *mockAdminSubjectRepository) ListSubjects(filter repository.SubjectFilter) ([]repository.SubjectItem, int64, error) {
	m.lastSubjectFilter = filter
	if m.listSubjectsErr != nil {
		return nil, 0, m.listSubjectsErr
	}
	return m.listSubjectsItems, m.listSubjectsTotal, nil
}

func (m *mockAdminSubjectRepository) GetSubjectByID(id int64) (*repository.SubjectDetail, error) {
	m.lastGetID = id
	if m.subjectDetailErr != nil {
		return nil, m.subjectDetailErr
	}
	return m.subjectDetail, nil
}

func (m *mockAdminSubjectRepository) FindSubjectByName(name string) (*model.Subject, error) {
	return nil, nil
}

func (m *mockAdminSubjectRepository) CreateSubject(name string) (*repository.SubjectItem, error) {
	m.lastCreatedName = name
	if m.createSubjectErr != nil {
		return nil, m.createSubjectErr
	}
	return m.createdSubject, nil
}

func (m *mockAdminSubjectRepository) UpdateSubject(id int64, name string) (*repository.SubjectItem, error) {
	m.lastUpdatedID = id
	m.lastUpdatedName = name
	if m.updateSubjectErr != nil {
		return nil, m.updateSubjectErr
	}
	return m.updatedSubject, nil
}

func (m *mockAdminSubjectRepository) DeleteSubject(id int64) error {
	m.lastDeleteID = id
	return m.deleteSubjectErr
}

func (m *mockAdminSubjectRepository) ListTeacherOptions() ([]repository.TeacherOptionItem, error) {
	if m.teacherOptionsErr != nil {
		return nil, m.teacherOptionsErr
	}
	return m.teacherOptions, nil
}

func (m *mockAdminSubjectRepository) ListClassSubjects(filter repository.ClassSubjectFilter) ([]repository.ClassSubjectItem, int64, error) {
	m.lastClassSubjectFilter = filter
	if m.listClassSubjectsErr != nil {
		return nil, 0, m.listClassSubjectsErr
	}
	return m.listClassSubjectsItems, m.listClassSubjectsTotal, nil
}

func (m *mockAdminSubjectRepository) CreateClassSubject(classID, subjectID, teacherID int64) (*repository.ClassSubjectItem, error) {
	m.lastClassID = classID
	m.lastSubjectID = subjectID
	m.lastTeacherID = teacherID
	if m.createClassSubjectErr != nil {
		return nil, m.createClassSubjectErr
	}
	return m.createdClassSubject, nil
}

func (m *mockAdminSubjectRepository) DeleteClassSubject(id int64) error {
	m.lastDeleteCSID = id
	return m.deleteClassSubjectErr
}

func TestAdminSubjectService_ListSubjects(t *testing.T) {
	now := time.Now()
	repo := &mockAdminSubjectRepository{
		listSubjectsItems: []repository.SubjectItem{
			{ID: 1, Name: "Pemrograman Web", TeacherCount: 2, ClassCount: 3, CreatedAt: now, UpdatedAt: now},
		},
		listSubjectsTotal: 1,
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses dengan paginasi default", func(t *testing.T) {
		res, err := svc.ListSubjects(service.ListSubjectsQuery{Search: "Web", Page: 0, Limit: 0})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.Page != 1 || res.Limit != 20 || res.Total != 1 {
			t.Errorf("respons tidak sesuai: %+v", res)
		}
		if repo.lastSubjectFilter.Offset != 0 || repo.lastSubjectFilter.Limit != 20 {
			t.Errorf("filter repo tidak sesuai: %+v", repo.lastSubjectFilter)
		}
	})

	t.Run("paginasi batas maksimal limit 100", func(t *testing.T) {
		_, err := svc.ListSubjects(service.ListSubjectsQuery{Page: 2, Limit: 200})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if repo.lastSubjectFilter.Limit != 100 || repo.lastSubjectFilter.Offset != 100 {
			t.Errorf("limit harus dipotong ke 100, didapat limit=%d offset=%d", repo.lastSubjectFilter.Limit, repo.lastSubjectFilter.Offset)
		}
	})

	t.Run("error dari database", func(t *testing.T) {
		dbErr := errors.New("db error")
		failRepo := &mockAdminSubjectRepository{listSubjectsErr: dbErr}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.ListSubjects(service.ListSubjectsQuery{Page: 1, Limit: 10})
		if !errors.Is(err, dbErr) {
			t.Errorf("ekspektasi error %v, didapat %v", dbErr, err)
		}
	})
}

func TestAdminSubjectService_GetSubjectByID(t *testing.T) {
	repo := &mockAdminSubjectRepository{
		subjectDetail: &repository.SubjectDetail{
			ID:           1,
			Name:         "Pemrograman Web",
			TeacherCount: 1,
			ClassCount:   1,
			Teachers: []repository.SubjectTeacherItem{
				{ID: 1, Name: "Guru Contoh", ClassCount: 1},
			},
		},
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses mengambil detail mapel", func(t *testing.T) {
		res, err := svc.GetSubjectByID(1)
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.ID != 1 || res.Name != "Pemrograman Web" || len(res.Teachers) != 1 {
			t.Errorf("detail tidak sesuai: %+v", res)
		}
		if repo.lastGetID != 1 {
			t.Errorf("ID yang diteruskan salah: %d", repo.lastGetID)
		}
	})

	t.Run("ID tidak valid", func(t *testing.T) {
		_, err := svc.GetSubjectByID(0)
		if !errors.Is(err, service.ErrInvalidID) {
			t.Errorf("ekspektasi ErrInvalidID, didapat %v", err)
		}
	})

	t.Run("mapel tidak ditemukan", func(t *testing.T) {
		notfoundRepo := &mockAdminSubjectRepository{subjectDetailErr: repository.ErrSubjectNotFound}
		notfoundSvc := service.NewAdminSubjectService(notfoundRepo)

		_, err := notfoundSvc.GetSubjectByID(99)
		if !errors.Is(err, service.ErrSubjectNotFound) {
			t.Errorf("ekspektasi ErrSubjectNotFound, didapat %v", err)
		}
	})
}

func TestAdminSubjectService_CreateSubject(t *testing.T) {
	repo := &mockAdminSubjectRepository{
		createdSubject: &repository.SubjectItem{ID: 2, Name: "Basis Data"},
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses membuat mapel baru", func(t *testing.T) {
		res, err := svc.CreateSubject(service.CreateSubjectRequest{Name: "  Basis Data  "})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.ID != 2 || res.Name != "Basis Data" {
			t.Errorf("respons tidak sesuai: %+v", res)
		}
		if repo.lastCreatedName != "Basis Data" {
			t.Errorf("nama harus di-trim: %q", repo.lastCreatedName)
		}
	})

	t.Run("nama kosong", func(t *testing.T) {
		_, err := svc.CreateSubject(service.CreateSubjectRequest{Name: "   "})
		if !errors.Is(err, service.ErrSubjectNameRequired) {
			t.Errorf("ekspektasi ErrSubjectNameRequired, didapat %v", err)
		}
	})

	t.Run("nama terlalu panjang", func(t *testing.T) {
		_, err := svc.CreateSubject(service.CreateSubjectRequest{Name: strings.Repeat("A", 121)})
		if !errors.Is(err, service.ErrSubjectNameTooLong) {
			t.Errorf("ekspektasi ErrSubjectNameTooLong, didapat %v", err)
		}
	})

	t.Run("nama sudah digunakan", func(t *testing.T) {
		dupRepo := &mockAdminSubjectRepository{createSubjectErr: repository.ErrDuplicateSubjectName}
		dupSvc := service.NewAdminSubjectService(dupRepo)

		_, err := dupSvc.CreateSubject(service.CreateSubjectRequest{Name: "Pemrograman Web"})
		if !errors.Is(err, service.ErrSubjectNameAlreadyUsed) {
			t.Errorf("ekspektasi ErrSubjectNameAlreadyUsed, didapat %v", err)
		}
	})
}

func TestAdminSubjectService_UpdateSubject(t *testing.T) {
	repo := &mockAdminSubjectRepository{
		updatedSubject: &repository.SubjectItem{ID: 1, Name: "Pemrograman Web Lanjut"},
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses mengubah mapel", func(t *testing.T) {
		res, err := svc.UpdateSubject(1, service.UpdateSubjectRequest{Name: "  Pemrograman Web Lanjut  "})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.Name != "Pemrograman Web Lanjut" {
			t.Errorf("respons tidak sesuai: %+v", res)
		}
		if repo.lastUpdatedName != "Pemrograman Web Lanjut" {
			t.Errorf("nama harus di-trim: %q", repo.lastUpdatedName)
		}
	})

	t.Run("ID tidak valid", func(t *testing.T) {
		_, err := svc.UpdateSubject(0, service.UpdateSubjectRequest{Name: "Mapel"})
		if !errors.Is(err, service.ErrInvalidID) {
			t.Errorf("ekspektasi ErrInvalidID, didapat %v", err)
		}
	})

	t.Run("nama kosong", func(t *testing.T) {
		_, err := svc.UpdateSubject(1, service.UpdateSubjectRequest{Name: "   "})
		if !errors.Is(err, service.ErrSubjectNameRequired) {
			t.Errorf("ekspektasi ErrSubjectNameRequired, didapat %v", err)
		}
	})

	t.Run("nama terlalu panjang", func(t *testing.T) {
		_, err := svc.UpdateSubject(1, service.UpdateSubjectRequest{Name: strings.Repeat("B", 121)})
		if !errors.Is(err, service.ErrSubjectNameTooLong) {
			t.Errorf("ekspektasi ErrSubjectNameTooLong, didapat %v", err)
		}
	})

	t.Run("mapel tidak ditemukan", func(t *testing.T) {
		notfoundRepo := &mockAdminSubjectRepository{updateSubjectErr: repository.ErrSubjectNotFound}
		notfoundSvc := service.NewAdminSubjectService(notfoundRepo)

		_, err := notfoundSvc.UpdateSubject(99, service.UpdateSubjectRequest{Name: "Mapel Baru"})
		if !errors.Is(err, service.ErrSubjectNotFound) {
			t.Errorf("ekspektasi ErrSubjectNotFound, didapat %v", err)
		}
	})

	t.Run("nama baru sudah digunakan", func(t *testing.T) {
		dupRepo := &mockAdminSubjectRepository{updateSubjectErr: repository.ErrDuplicateSubjectName}
		dupSvc := service.NewAdminSubjectService(dupRepo)

		_, err := dupSvc.UpdateSubject(1, service.UpdateSubjectRequest{Name: "Basis Data"})
		if !errors.Is(err, service.ErrSubjectNameAlreadyUsed) {
			t.Errorf("ekspektasi ErrSubjectNameAlreadyUsed, didapat %v", err)
		}
	})
}

func TestAdminSubjectService_DeleteSubject(t *testing.T) {
	repo := &mockAdminSubjectRepository{}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses menghapus mapel", func(t *testing.T) {
		err := svc.DeleteSubject(2)
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if repo.lastDeleteID != 2 {
			t.Errorf("ID yang diteruskan salah: %d", repo.lastDeleteID)
		}
	})

	t.Run("ID tidak valid", func(t *testing.T) {
		err := svc.DeleteSubject(-1)
		if !errors.Is(err, service.ErrInvalidID) {
			t.Errorf("ekspektasi ErrInvalidID, didapat %v", err)
		}
	})

	t.Run("mapel tidak ditemukan", func(t *testing.T) {
		notfoundRepo := &mockAdminSubjectRepository{deleteSubjectErr: repository.ErrSubjectNotFound}
		notfoundSvc := service.NewAdminSubjectService(notfoundRepo)

		err := notfoundSvc.DeleteSubject(99)
		if !errors.Is(err, service.ErrSubjectNotFound) {
			t.Errorf("ekspektasi ErrSubjectNotFound, didapat %v", err)
		}
	})

	t.Run("mapel masih dipakai", func(t *testing.T) {
		inUseRepo := &mockAdminSubjectRepository{deleteSubjectErr: repository.ErrSubjectInUse}
		inUseSvc := service.NewAdminSubjectService(inUseRepo)

		err := inUseSvc.DeleteSubject(1)
		if !errors.Is(err, service.ErrSubjectInUse) {
			t.Errorf("ekspektasi ErrSubjectInUse, didapat %v", err)
		}
	})
}

func TestAdminSubjectService_GetTeacherOptions(t *testing.T) {
	subID := int64(1)
	subName := "Pemrograman Web"
	repo := &mockAdminSubjectRepository{
		teacherOptions: []repository.TeacherOptionItem{
			{ID: 1, Name: "Guru Contoh", SubjectID: &subID, SubjectName: &subName, ClassCount: 1},
		},
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses mengambil pilihan guru", func(t *testing.T) {
		res, err := svc.GetTeacherOptions()
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if len(res.Teachers) != 1 || res.Teachers[0].Name != "Guru Contoh" {
			t.Errorf("hasil tidak sesuai: %+v", res)
		}
	})

	t.Run("pilihan guru kosong mengembalikan slice kosong bukan nil", func(t *testing.T) {
		emptyRepo := &mockAdminSubjectRepository{teacherOptions: nil}
		emptySvc := service.NewAdminSubjectService(emptyRepo)

		res, err := emptySvc.GetTeacherOptions()
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.Teachers == nil || len(res.Teachers) != 0 {
			t.Errorf("harus slice kosong: %+v", res.Teachers)
		}
	})
}

func TestAdminSubjectService_ClassSubjects(t *testing.T) {
	repo := &mockAdminSubjectRepository{
		listClassSubjectsItems: []repository.ClassSubjectItem{
			{ID: 1, ClassID: 1, ClassName: "XII RPL 1", SubjectID: 1, SubjectName: "Pemrograman Web", TeacherID: 1, TeacherName: "Guru Contoh"},
		},
		listClassSubjectsTotal: 1,
		createdClassSubject: &repository.ClassSubjectItem{
			ID: 2, ClassID: 1, ClassName: "XII RPL 1", SubjectID: 2, SubjectName: "Basis Data", TeacherID: 2, TeacherName: "Guru Dua",
		},
	}
	svc := service.NewAdminSubjectService(repo)

	t.Run("sukses list class-subjects", func(t *testing.T) {
		res, err := svc.ListClassSubjects(service.ListClassSubjectsQuery{ClassID: 1, Page: 1, Limit: 20})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.Total != 1 || len(res.Items) != 1 {
			t.Errorf("respons tidak sesuai: %+v", res)
		}
		if repo.lastClassSubjectFilter.ClassID != 1 {
			t.Errorf("filter class_id tidak sesuai: %d", repo.lastClassSubjectFilter.ClassID)
		}
	})

	t.Run("sukses create class-subject", func(t *testing.T) {
		res, err := svc.CreateClassSubject(service.CreateClassSubjectRequest{
			ClassID:   1,
			SubjectID: 2,
			TeacherID: 2,
		})
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if res.ID != 2 || res.ClassName != "XII RPL 1" {
			t.Errorf("respons tidak sesuai: %+v", res)
		}
	})

	t.Run("validasi parameter create class-subject", func(t *testing.T) {
		_, err := svc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 0, SubjectID: 1, TeacherID: 1})
		if !errors.Is(err, service.ErrClassIDRequired) {
			t.Errorf("ekspektasi ErrClassIDRequired, didapat %v", err)
		}

		_, err = svc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 0, TeacherID: 1})
		if !errors.Is(err, service.ErrSubjectIDRequired) {
			t.Errorf("ekspektasi ErrSubjectIDRequired, didapat %v", err)
		}

		_, err = svc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 1, TeacherID: 0})
		if !errors.Is(err, service.ErrTeacherIDRequired) {
			t.Errorf("ekspektasi ErrTeacherIDRequired, didapat %v", err)
		}
	})

	t.Run("kelas tidak ditemukan", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{createClassSubjectErr: repository.ErrClassNotFound}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 99, SubjectID: 1, TeacherID: 1})
		if !errors.Is(err, service.ErrClassNotFound) {
			t.Errorf("ekspektasi ErrClassNotFound, didapat %v", err)
		}
	})

	t.Run("mapel tidak ditemukan", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{createClassSubjectErr: repository.ErrSubjectNotFound}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 99, TeacherID: 1})
		if !errors.Is(err, service.ErrSubjectNotFound) {
			t.Errorf("ekspektasi ErrSubjectNotFound, didapat %v", err)
		}
	})

	t.Run("guru tidak ditemukan", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{createClassSubjectErr: repository.ErrTeacherNotFound}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 1, TeacherID: 99})
		if !errors.Is(err, service.ErrTeacherNotFound) {
			t.Errorf("ekspektasi ErrTeacherNotFound, didapat %v", err)
		}
	})

	t.Run("guru bukan pemegang mapel", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{createClassSubjectErr: repository.ErrTeacherSubjectMismatch}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 1, TeacherID: 2})
		if !errors.Is(err, service.ErrTeacherSubjectMismatch) {
			t.Errorf("ekspektasi ErrTeacherSubjectMismatch, didapat %v", err)
		}
	})

	t.Run("mapel sudah ditautkan ke kelas", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{createClassSubjectErr: repository.ErrClassSubjectAlreadyExists}
		failSvc := service.NewAdminSubjectService(failRepo)

		_, err := failSvc.CreateClassSubject(service.CreateClassSubjectRequest{ClassID: 1, SubjectID: 1, TeacherID: 1})
		if !errors.Is(err, service.ErrClassSubjectAlreadyExists) {
			t.Errorf("ekspektasi ErrClassSubjectAlreadyExists, didapat %v", err)
		}
	})

	t.Run("sukses delete class-subject", func(t *testing.T) {
		err := svc.DeleteClassSubject(1)
		if err != nil {
			t.Fatalf("tidak diharapkan error: %v", err)
		}
		if repo.lastDeleteCSID != 1 {
			t.Errorf("ID yang diteruskan salah: %d", repo.lastDeleteCSID)
		}
	})

	t.Run("delete class-subject ID tidak valid", func(t *testing.T) {
		err := svc.DeleteClassSubject(0)
		if !errors.Is(err, service.ErrInvalidID) {
			t.Errorf("ekspektasi ErrInvalidID, didapat %v", err)
		}
	})

	t.Run("delete class-subject tidak ditemukan", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{deleteClassSubjectErr: repository.ErrClassSubjectNotFound}
		failSvc := service.NewAdminSubjectService(failRepo)

		err := failSvc.DeleteClassSubject(99)
		if !errors.Is(err, service.ErrClassSubjectNotFound) {
			t.Errorf("ekspektasi ErrClassSubjectNotFound, didapat %v", err)
		}
	})

	t.Run("delete class-subject masih punya tugas", func(t *testing.T) {
		failRepo := &mockAdminSubjectRepository{deleteClassSubjectErr: repository.ErrClassSubjectInUse}
		failSvc := service.NewAdminSubjectService(failRepo)

		err := failSvc.DeleteClassSubject(1)
		if !errors.Is(err, service.ErrClassSubjectInUse) {
			t.Errorf("ekspektasi ErrClassSubjectInUse, didapat %v", err)
		}
	})
}
