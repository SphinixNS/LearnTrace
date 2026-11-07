package service_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

type mockTeacherRepository struct {
	teacher       *model.Teacher
	teacherErr    error
	teacherUserID int64

	snapshot           *repository.TeacherDashboardSnapshot
	dashboardErr       error
	dashboardTeacherID int64
	dashboardNow       time.Time

	classes          []repository.TeacherClassSummary
	classesErr       error
	classesTeacherID int64

	detail          *repository.TeacherClassDetail
	detailErr       error
	detailTeacherID int64
	detailClassID   int64

	assignmentDetail    *repository.AssignmentDetail
	assignmentErr       error
	ownerResult         bool
	ownerErr            error
	classSubjectID      int64
	classSubjectErr     error
	hasSubmissions      bool
	hasSubmissionsErr   error
	createdAssignment   *model.Assignment
	createdQuestions    []model.Question
	updatedAssignment   *model.Assignment
	deletedAssignment   int64
	publishedAssignment int64
	closedAssignment    int64
	questionCount       int
}

func (m *mockTeacherRepository) FindTeacherByUserID(userID int64) (*model.Teacher, error) {
	m.teacherUserID = userID
	if m.teacherErr != nil {
		return nil, m.teacherErr
	}
	if m.teacher != nil {
		return m.teacher, nil
	}
	return &model.Teacher{ID: 7, UserID: userID, Name: "Bu Sari"}, nil
}

func (m *mockTeacherRepository) GetDashboard(teacherID int64, now time.Time) (*repository.TeacherDashboardSnapshot, error) {
	m.dashboardTeacherID = teacherID
	m.dashboardNow = now
	if m.dashboardErr != nil {
		return nil, m.dashboardErr
	}
	if m.snapshot != nil {
		return m.snapshot, nil
	}
	return &repository.TeacherDashboardSnapshot{}, nil
}

// BE-08/09 behaviors are configurable through the fields above.
func (m *mockTeacherRepository) ListAssignments(teacherID int64, statusFilter *string, classIDFilter *int64, page, limit int) ([]repository.AssignmentListItem, int64, error) {
	return []repository.AssignmentListItem{}, 0, nil
}

func (m *mockTeacherRepository) FindAssignmentByID(assignmentID int64) (*repository.AssignmentDetail, error) {
	if m.assignmentErr != nil {
		return nil, m.assignmentErr
	}
	if m.assignmentDetail != nil {
		return m.assignmentDetail, nil
	}
	return nil, repository.ErrAssignmentNotFound
}

func (m *mockTeacherRepository) CheckAssignmentOwnership(assignmentID, teacherID int64) (bool, error) {
	return m.ownerResult, m.ownerErr
}

func (m *mockTeacherRepository) FindClassSubjectIDForTeacher(classID, teacherID int64) (int64, error) {
	if m.classSubjectErr != nil {
		return 0, m.classSubjectErr
	}
	if m.classSubjectID != 0 {
		return m.classSubjectID, nil
	}
	return 99, nil
}

func (m *mockTeacherRepository) CreateAssignment(assignment *model.Assignment, questions []model.Question) error {
	if assignment.ID == 0 {
		assignment.ID = 1
	}
	m.createdAssignment = assignment
	m.createdQuestions = questions
	return nil
}

func (m *mockTeacherRepository) UpdateAssignment(assignment *model.Assignment, questions []model.Question) error {
	m.updatedAssignment = assignment
	m.createdQuestions = questions
	return nil
}

func (m *mockTeacherRepository) DeleteAssignment(assignmentID int64) error {
	m.deletedAssignment = assignmentID
	return nil
}

func (m *mockTeacherRepository) HasSubmissions(assignmentID int64) (bool, error) {
	return m.hasSubmissions, m.hasSubmissionsErr
}

func (m *mockTeacherRepository) GetAssignmentDefaults() (pasteHigh, pasteMedium float64, timeLimitMinutes *int) {
	return 70.0, 30.0, nil
}

func (m *mockTeacherRepository) PublishAssignment(assignmentID int64, publishedAt time.Time) error {
	m.publishedAssignment = assignmentID
	return nil
}

func (m *mockTeacherRepository) CloseAssignment(assignmentID int64) error {
	m.closedAssignment = assignmentID
	return nil
}

func (m *mockTeacherRepository) CountQuestions(assignmentID int64) (int, error) {
	if m.questionCount != 0 {
		return m.questionCount, nil
	}
	return 1, nil
}

func (m *mockTeacherRepository) ListClasses(teacherID int64) ([]repository.TeacherClassSummary, error) {
	m.classesTeacherID = teacherID
	if m.classesErr != nil {
		return nil, m.classesErr
	}
	return m.classes, nil
}

func (m *mockTeacherRepository) FindClassDetail(teacherID, classID int64) (*repository.TeacherClassDetail, error) {
	m.detailTeacherID = teacherID
	m.detailClassID = classID
	if m.detailErr != nil {
		return nil, m.detailErr
	}
	if m.detail != nil {
		return m.detail, nil
	}
	return &repository.TeacherClassDetail{}, nil
}

func TestTeacherService_GetDashboard_MapsCountsAndDeadlines(t *testing.T) {
	dueAt := time.Date(2026, 11, 5, 23, 59, 0, 0, time.UTC)
	startedAt := time.Now()
	repo := &mockTeacherRepository{
		teacher: &model.Teacher{ID: 7, UserID: 11, Name: "Bu Sari"},
		snapshot: &repository.TeacherDashboardSnapshot{
			TeacherDashboardCounts: repository.TeacherDashboardCounts{
				ClassCount:         2,
				AssignmentCount:    5,
				SubmittedCount:     12,
				GradedCount:        9,
				PendingReviewCount: 3,
			},
			NearestDeadlines: []repository.TeacherDeadline{{
				AssignmentID: 21,
				Title:        "Kuis Aljabar",
				ClassName:    "XI RPL 1",
				DueAt:        dueAt,
			}},
		},
	}
	svc := service.NewTeacherService(repo)

	result, err := svc.GetDashboard(11)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}

	if repo.teacherUserID != 11 {
		t.Errorf("Ekspektasi userID 11, didapat %d", repo.teacherUserID)
	}
	if repo.dashboardTeacherID != 7 {
		t.Errorf("Ekspektasi ID profil guru 7, didapat %d", repo.dashboardTeacherID)
	}
	if repo.dashboardNow.Before(startedAt) {
		t.Errorf("Ekspektasi waktu sekarang diteruskan ke repository")
	}
	if result.ClassCount != 2 || result.AssignmentCount != 5 || result.SubmittedCount != 12 ||
		result.GradedCount != 9 || result.PendingReviewCount != 3 {
		t.Errorf("Angka ringkasan tidak sesuai: %+v", result)
	}
	if len(result.NearestDeadlines) != 1 {
		t.Fatalf("Ekspektasi 1 tenggat, didapat %d", len(result.NearestDeadlines))
	}
	deadline := result.NearestDeadlines[0]
	if deadline.AssignmentID != 21 || deadline.Title != "Kuis Aljabar" ||
		deadline.ClassName != "XI RPL 1" || !deadline.DueAt.Equal(dueAt) {
		t.Errorf("Data tenggat tidak sesuai: %+v", deadline)
	}
}

func TestTeacherService_GetDashboard_EmptyDeadlinesIsEmptyArray(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{
		snapshot: &repository.TeacherDashboardSnapshot{},
	})

	result, err := svc.GetDashboard(11)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if result.NearestDeadlines == nil {
		t.Fatalf("Ekspektasi slice kosong, bukan nil")
	}
	if len(result.NearestDeadlines) != 0 {
		t.Errorf("Ekspektasi 0 tenggat, didapat %d", len(result.NearestDeadlines))
	}
}

func TestTeacherService_GetDashboard_ProfileNotFound(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{
		teacherErr: repository.ErrTeacherProfileNotFound,
	})

	_, err := svc.GetDashboard(11)
	if !errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("Ekspektasi ErrTeacherProfileNotFound, didapat: %v", err)
	}
}

func TestTeacherService_GetDashboard_DatabaseErrorIsPassedThrough(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{
		snapshot:     &repository.TeacherDashboardSnapshot{},
		dashboardErr: errors.New("koneksi database putus"),
	})

	_, err := svc.GetDashboard(11)
	if err == nil || errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("Ekspektasi error database diteruskan apa adanya, didapat: %v", err)
	}
}

func TestTeacherService_ListClasses_MapsItems(t *testing.T) {
	repo := &mockTeacherRepository{
		teacher: &model.Teacher{ID: 7, UserID: 11},
		classes: []repository.TeacherClassSummary{{
			ClassID:         3,
			ClassName:       "XI RPL 1",
			SubjectID:       4,
			SubjectName:     "Matematika",
			StudentCount:    28,
			AssignmentCount: 6,
		}},
	}
	svc := service.NewTeacherService(repo)

	result, err := svc.ListClasses(11)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if repo.classesTeacherID != 7 {
		t.Errorf("Ekspektasi ID profil guru 7, didapat %d", repo.classesTeacherID)
	}
	if len(result.Items) != 1 {
		t.Fatalf("Ekspektasi 1 kelas, didapat %d", len(result.Items))
	}
	item := result.Items[0]
	if item.ID != 3 || item.Name != "XI RPL 1" || item.SubjectID != 4 ||
		item.SubjectName != "Matematika" || item.StudentCount != 28 || item.AssignmentCount != 6 {
		t.Errorf("Data kelas tidak sesuai: %+v", item)
	}
}

func TestTeacherService_ListClasses_EmptyIsEmptyArray(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{classes: nil})

	result, err := svc.ListClasses(11)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if result.Items == nil {
		t.Fatalf("Ekspektasi slice kosong, bukan nil")
	}
	if len(result.Items) != 0 {
		t.Errorf("Ekspektasi 0 kelas, didapat %d", len(result.Items))
	}
}

func TestTeacherService_GetClassDetail_MapsDetail(t *testing.T) {
	dueAt := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	repo := &mockTeacherRepository{
		teacher: &model.Teacher{ID: 7, UserID: 11},
		detail: &repository.TeacherClassDetail{
			ID:   3,
			Name: "XI RPL 1",
			Subjects: []repository.TeacherClassSubject{{
				ClassSubjectID: 9,
				SubjectID:      4,
				SubjectName:    "Matematika",
			}},
			Students: []repository.TeacherClassStudent{{
				ID:       15,
				Name:     "Dina",
				Email:    "dina@example.test",
				IsActive: true,
			}},
			Assignments: []repository.TeacherClassAssignment{{
				ID:     21,
				Title:  "Kuis Aljabar",
				Status: "published",
				DueAt:  dueAt,
			}},
		},
	}
	svc := service.NewTeacherService(repo)

	result, err := svc.GetClassDetail(11, 3)
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if repo.detailTeacherID != 7 || repo.detailClassID != 3 {
		t.Errorf("ID yang diteruskan tidak sesuai: teacher=%d class=%d", repo.detailTeacherID, repo.detailClassID)
	}
	if result.ID != 3 || result.Name != "XI RPL 1" {
		t.Fatalf("Data kelas tidak sesuai: %+v", result)
	}
	if len(result.Subjects) != 1 || result.Subjects[0].ClassSubjectID != 9 || result.Subjects[0].SubjectName != "Matematika" {
		t.Errorf("Data mapel tidak sesuai: %+v", result.Subjects)
	}
	if len(result.Students) != 1 || result.Students[0].Name != "Dina" || !result.Students[0].IsActive {
		t.Errorf("Data siswa tidak sesuai: %+v", result.Students)
	}
	if len(result.Assignments) != 1 || result.Assignments[0].ID != 21 || result.Assignments[0].Status != "published" {
		t.Errorf("Data tugas tidak sesuai: %+v", result.Assignments)
	}
}

func TestTeacherService_GetClassDetail_MapsErrors(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "kelas tidak ada", repoErr: repository.ErrClassNotFound, wantErr: service.ErrClassNotFound},
		{name: "bukan kelas guru", repoErr: repository.ErrTeacherNotInClass, wantErr: service.ErrTeacherNotInClass},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewTeacherService(&mockTeacherRepository{detailErr: tt.repoErr})

			_, err := svc.GetClassDetail(11, 3)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Ekspektasi %v, didapat: %v", tt.wantErr, err)
			}
		})
	}
}

func TestTeacherService_GetClassDetail_InvalidIDSkipsRepository(t *testing.T) {
	repo := &mockTeacherRepository{}
	svc := service.NewTeacherService(repo)

	_, err := svc.GetClassDetail(11, 0)
	if !errors.Is(err, service.ErrClassNotFound) {
		t.Fatalf("Ekspektasi ErrClassNotFound, didapat: %v", err)
	}
	if repo.detailClassID != 0 {
		t.Errorf("Ekspektasi repository tidak dipanggil, didapat classID %d", repo.detailClassID)
	}
}

func TestTeacherService_GetClassDetail_ProfileNotFound(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{
		teacherErr: repository.ErrTeacherProfileNotFound,
	})

	_, err := svc.GetClassDetail(11, 3)
	if !errors.Is(err, service.ErrTeacherProfileNotFound) {
		t.Fatalf("Ekspektasi ErrTeacherProfileNotFound, didapat: %v", err)
	}
}

func validCreateRequest() *dto.CreateAssignmentRequest {
	return &dto.CreateAssignmentRequest{
		ClassID:     3,
		Title:       "Kuis Aljabar",
		DueAt:       time.Now().Add(24 * time.Hour),
		PasteHigh:   70,
		PasteMedium: 30,
		Questions: []dto.QuestionRequest{
			{OrderNo: 1, Type: "essay", Prompt: "Jelaskan array.", Weight: 50},
			{OrderNo: 2, Type: "short", Prompt: "Kompleksitas binary search?", Weight: 50, AnswerKey: strPtr("O(log n)")},
		},
	}
}

func strPtr(value string) *string { return &value }

func assignmentDetailWith(status string, questions ...model.Question) *repository.AssignmentDetail {
	return &repository.AssignmentDetail{
		Assignment: model.Assignment{
			ID:     1,
			Status: status,
			DueAt:  time.Now().Add(24 * time.Hour),
		},
		ClassID:   3,
		ClassName: "XI RPL 1",
		Questions: questions,
	}
}

func TestTeacherService_CreateAssignment_MapsClassIDToClassSubjectID(t *testing.T) {
	repo := &mockTeacherRepository{
		classSubjectID:   55,
		ownerResult:      true,
		assignmentDetail: assignmentDetailWith("draft", model.Question{ID: 1, OrderNo: 1, Type: "essay", Weight: 100}),
	}
	svc := service.NewTeacherService(repo)

	result, err := svc.CreateAssignment(11, validCreateRequest())
	if err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if repo.createdAssignment == nil {
		t.Fatal("Tugas tidak dikirim ke repository")
	}
	if repo.createdAssignment.ClassSubjectID != 55 {
		t.Errorf("Ekspektasi ClassSubjectID 55, didapat %d", repo.createdAssignment.ClassSubjectID)
	}
	if repo.createdAssignment.Status != "draft" {
		t.Errorf("Ekspektasi status draft, didapat %q", repo.createdAssignment.Status)
	}
	if result.ClassID != 3 {
		t.Errorf("Ekspektasi response class_id 3, didapat %d", result.ClassID)
	}
}

func TestTeacherService_CreateAssignment_ClassNotTaught(t *testing.T) {
	repo := &mockTeacherRepository{classSubjectErr: repository.ErrTeacherNotInClass}
	svc := service.NewTeacherService(repo)

	_, err := svc.CreateAssignment(11, validCreateRequest())
	if !errors.Is(err, service.ErrClassNotTaughtByYou) {
		t.Fatalf("Ekspektasi ErrClassNotTaughtByYou, didapat: %v", err)
	}
}

func TestTeacherService_CreateAssignment_RejectsOutOfOrderQuestions(t *testing.T) {
	repo := &mockTeacherRepository{classSubjectID: 55}
	svc := service.NewTeacherService(repo)

	req := validCreateRequest()
	req.Questions = []dto.QuestionRequest{
		{OrderNo: 2, Type: "essay", Prompt: "Kedua", Weight: 50},
		{OrderNo: 1, Type: "essay", Prompt: "Pertama", Weight: 50},
	}

	_, err := svc.CreateAssignment(11, req)
	if !errors.Is(err, service.ErrOrderNoNotSequential) {
		t.Fatalf("Ekspektasi ErrOrderNoNotSequential, didapat: %v", err)
	}
}

func TestTeacherService_UpdateAssignment_RejectsPublished(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult:      true,
		assignmentDetail: assignmentDetailWith("published"),
	}
	svc := service.NewTeacherService(repo)

	req := &dto.UpdateAssignmentRequest{
		ClassID:     3,
		Title:       "Diubah",
		DueAt:       time.Now().Add(24 * time.Hour),
		PasteHigh:   70,
		PasteMedium: 30,
		Questions:   []dto.QuestionRequest{{OrderNo: 1, Type: "essay", Prompt: "Soal", Weight: 100}},
	}

	_, err := svc.UpdateAssignment(11, 1, req)
	if !errors.Is(err, service.ErrAssignmentNotEditable) {
		t.Fatalf("Ekspektasi ErrAssignmentNotEditable, didapat: %v", err)
	}
	if repo.updatedAssignment != nil {
		t.Error("Tugas terbit tidak boleh dikirim ke repository untuk diubah")
	}
}

func TestTeacherService_DeleteAssignment_RejectsPublished(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult:      true,
		assignmentDetail: assignmentDetailWith("published"),
	}
	svc := service.NewTeacherService(repo)

	if err := svc.DeleteAssignment(11, 1); !errors.Is(err, service.ErrAssignmentNotEditable) {
		t.Fatalf("Ekspektasi ErrAssignmentNotEditable, didapat: %v", err)
	}
	if repo.deletedAssignment != 0 {
		t.Error("Tugas terbit tidak boleh dihapus")
	}
}

func TestTeacherService_DeleteAssignment_DraftIsDeleted(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult:      true,
		assignmentDetail: assignmentDetailWith("draft"),
	}
	svc := service.NewTeacherService(repo)

	if err := svc.DeleteAssignment(11, 1); err != nil {
		t.Fatalf("Tidak mengharapkan error, didapat: %v", err)
	}
	if repo.deletedAssignment != 1 {
		t.Errorf("Ekspektasi tugas 1 dihapus, didapat %d", repo.deletedAssignment)
	}
}

func TestTeacherService_GetAssignmentDetail_NotFound(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{assignmentErr: repository.ErrAssignmentNotFound})

	_, err := svc.GetAssignmentDetail(11, 1)
	if !errors.Is(err, service.ErrAssignmentNotFound) {
		t.Fatalf("Ekspektasi ErrAssignmentNotFound, didapat: %v", err)
	}
}

func TestTeacherService_GetAssignmentDetail_NotOwner(t *testing.T) {
	svc := service.NewTeacherService(&mockTeacherRepository{
		assignmentDetail: assignmentDetailWith("draft"),
		ownerResult:      false,
	})

	_, err := svc.GetAssignmentDetail(11, 1)
	if !errors.Is(err, service.ErrAssignmentForbidden) {
		t.Fatalf("Ekspektasi ErrAssignmentForbidden, didapat: %v", err)
	}
}

func TestTeacherService_PublishAssignment_RevalidatesQuestions(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult:      true,
		questionCount:    1,
		assignmentDetail: assignmentDetailWith("draft", model.Question{ID: 1, OrderNo: 1, Type: "code", Prompt: "Tulis kode", Weight: 100}),
	}
	svc := service.NewTeacherService(repo)

	_, err := svc.PublishAssignment(11, 1)
	if !errors.Is(err, service.ErrAssignmentNotPublishable) {
		t.Fatalf("Ekspektasi ErrAssignmentNotPublishable, didapat: %v", err)
	}
	if repo.publishedAssignment != 0 {
		t.Error("Tugas tidak valid tidak boleh diterbitkan")
	}
}

func TestTeacherService_PublishAssignment_AlreadyPublished(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult:      true,
		assignmentDetail: assignmentDetailWith("published"),
	}
	svc := service.NewTeacherService(repo)

	_, err := svc.PublishAssignment(11, 1)
	if !errors.Is(err, service.ErrAssignmentAlreadyPublished) {
		t.Fatalf("Ekspektasi ErrAssignmentAlreadyPublished, didapat: %v", err)
	}
}
