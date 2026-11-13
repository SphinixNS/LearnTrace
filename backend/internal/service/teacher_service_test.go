package service_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"

	"gorm.io/gorm"
)

type mockTeacherRepository struct {
	teacher       *model.Teacher
	teacherErr    error
	teacherUserID int64

	// Ambang default dari Pengaturan Sistem (BE-19) untuk test fallback.
	defaultPasteHigh   float64
	defaultPasteMedium float64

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

	// BE-15
	submissionRows        []repository.AssignmentSubmissionRow
	submissionTotal       int64
	submissionListErr     error
	submissionListClassID int64
	metricEvents          map[int64][]model.ActivityEvent
	metricEventsErr       error
	answerChars           map[int64]int
	teacherSubmission     *repository.TeacherSubmissionRow
	teacherSubmissionErr  error

	gradeSubmissionResult *repository.GradeSubmissionResult
	gradeSubmissionErr    error
	gradeTeacherID        int64
	gradeSubmissionID     int64
	gradeInputs           []repository.GradeAnswerInput
	gradeGeneralFeedback  *string
	autoGradeResult       *repository.AutoGradeSubmissionResult
	autoGradeErr          error

	// BE-25: kunci jawaban soal short yang bisa disiapkan test.
	shortAnswerKeys map[int64]string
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

func (m *mockTeacherRepository) FindAssignmentPasteThresholds(assignmentID int64) (float64, float64, error) {
	// Mock ekspor memakai ambang dari detail yang disiapkan test; tugas
	// tidak ada mengikuti perilaku FindAssignmentByID.
	if m.assignmentErr != nil {
		return 0, 0, m.assignmentErr
	}
	if m.assignmentDetail != nil {
		return m.assignmentDetail.Assignment.PasteHigh, m.assignmentDetail.Assignment.PasteMedium, nil
	}
	return 0, 0, repository.ErrAssignmentNotFound
}

func (m *mockTeacherRepository) CheckAssignmentOwnership(assignmentID, teacherID int64) (bool, error) {
	return m.ownerResult, m.ownerErr
}

// ListShortAnswerKeys mengembalikan kunci jawaban soal short untuk BE-25;
// mock default tidak punya kunci.
func (m *mockTeacherRepository) ListShortAnswerKeys(submissionID int64) (map[int64]string, error) {
	if m.shortAnswerKeys == nil {
		return map[int64]string{}, nil
	}
	return m.shortAnswerKeys, nil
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
	// Nilai default dari Pengaturan Sistem (BE-19); test bisa menimpanya.
	if m.defaultPasteHigh > 0 || m.defaultPasteMedium > 0 {
		return m.defaultPasteHigh, m.defaultPasteMedium, nil
	}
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

func (m *mockTeacherRepository) ListAssignmentSubmissions(assignmentID, classID int64, statusFilter *string, search string, page, limit int) ([]repository.AssignmentSubmissionRow, int64, error) {
	m.submissionListClassID = classID
	if m.submissionListErr != nil {
		return nil, 0, m.submissionListErr
	}
	if m.submissionRows == nil {
		return []repository.AssignmentSubmissionRow{}, m.submissionTotal, nil
	}
	return m.submissionRows, m.submissionTotal, nil
}

func (m *mockTeacherRepository) FindTeacherSubmission(submissionID int64) (*repository.TeacherSubmissionRow, error) {
	if m.teacherSubmissionErr != nil {
		return nil, m.teacherSubmissionErr
	}
	if m.teacherSubmission != nil {
		return m.teacherSubmission, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockTeacherRepository) ListSubmissionMetricEvents(submissionIDs []int64) (map[int64][]model.ActivityEvent, error) {
	if m.metricEventsErr != nil {
		return nil, m.metricEventsErr
	}
	if m.metricEvents == nil {
		return map[int64][]model.ActivityEvent{}, nil
	}
	return m.metricEvents, nil
}

func (m *mockTeacherRepository) FindTeacherSubmissionForReplay(teacherID, submissionID int64) (*repository.TeacherSubmissionReplayRow, error) {
	if m.teacherSubmissionErr != nil {
		return nil, m.teacherSubmissionErr
	}
	if m.teacherSubmission == nil {
		return nil, gorm.ErrRecordNotFound
	}
	if !m.ownerResult {
		return nil, repository.ErrTeacherSubmissionForbidden
	}
	row := &repository.TeacherSubmissionReplayRow{
		SubmissionID: m.teacherSubmission.SubmissionID,
		Status:       m.teacherSubmission.Status,
		StartedAt:    m.teacherSubmission.StartedAt,
		SubmittedAt:  m.teacherSubmission.SubmittedAt,
	}
	for _, answer := range m.teacherSubmission.Answers {
		row.Answers = append(row.Answers, repository.TeacherSubmissionReplayAnswerRow{
			AnswerID:   answer.AnswerID,
			QuestionID: answer.QuestionID,
			Type:       answer.Type,
		})
	}
	return row, nil
}

// timelineEventTypes mencerminkan filter ListTimelineEvents pada repository.
var timelineEventTypes = map[string]struct{}{
	"session_start": {}, "question_switch": {}, "tab_hidden": {},
	"tab_visible": {}, "blur": {}, "focus": {}, "submit": {},
}

func (m *mockTeacherRepository) ListTimelineEvents(submissionID int64) ([]model.ActivityEvent, error) {
	if m.metricEventsErr != nil {
		return nil, m.metricEventsErr
	}
	var events []model.ActivityEvent
	for _, event := range m.metricEvents[submissionID] {
		if _, ok := timelineEventTypes[event.Type]; ok {
			events = append(events, event)
		}
	}
	return events, nil
}

func (m *mockTeacherRepository) ListSubmissionReplayEvents(submissionID int64, answerIDFilter []int64, includeSessionEvents bool, afterSeq, limit int) ([]model.ActivityEvent, bool, error) {
	if m.metricEventsErr != nil {
		return nil, false, m.metricEventsErr
	}
	allowed := make(map[int64]struct{}, len(answerIDFilter))
	for _, id := range answerIDFilter {
		allowed[id] = struct{}{}
	}
	var events []model.ActivityEvent
	for _, event := range m.metricEvents[submissionID] {
		if event.Seq <= afterSeq {
			continue
		}
		if event.AnswerID == nil {
			if !includeSessionEvents {
				continue
			}
		} else if _, ok := allowed[*event.AnswerID]; !ok {
			continue
		}
		events = append(events, event)
	}
	hasMore := len(events) > limit
	if hasMore {
		events = events[:limit]
	}
	return events, hasMore, nil
}

func (m *mockTeacherRepository) SumAnswerContentLengths(submissionIDs []int64) (map[int64]int, error) {
	if m.answerChars == nil {
		return map[int64]int{}, nil
	}
	return m.answerChars, nil
}

func (m *mockTeacherRepository) GradeSubmission(teacherID, submissionID int64, answers []repository.GradeAnswerInput, generalFeedback *string, now time.Time) (*repository.GradeSubmissionResult, error) {
	m.gradeTeacherID = teacherID
	m.gradeSubmissionID = submissionID
	m.gradeInputs = answers
	m.gradeGeneralFeedback = generalFeedback
	if m.gradeSubmissionErr != nil {
		return nil, m.gradeSubmissionErr
	}
	if m.gradeSubmissionResult != nil {
		return m.gradeSubmissionResult, nil
	}
	return &repository.GradeSubmissionResult{SubmissionID: submissionID, GradedAt: now}, nil
}

func (m *mockTeacherRepository) AutoGradeSubmission(teacherID, submissionID int64, now time.Time) (*repository.AutoGradeSubmissionResult, error) {
	m.gradeTeacherID = teacherID
	m.gradeSubmissionID = submissionID
	if m.autoGradeErr != nil {
		return nil, m.autoGradeErr
	}
	if m.autoGradeResult != nil {
		return m.autoGradeResult, nil
	}
	return &repository.AutoGradeSubmissionResult{Answers: []repository.GradedAnswer{}}, nil
}

func (m *mockTeacherRepository) ListAssignmentExportRows(assignmentID int64) ([]repository.ExportSubmissionRow, error) {
	return []repository.ExportSubmissionRow{}, nil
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

func TestTeacherService_ListAssignmentSubmissions_ComputesMetrics(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult: true,
		assignmentDetail: &repository.AssignmentDetail{
			Assignment: model.Assignment{ID: 1, PasteHigh: 70, PasteMedium: 30},
			ClassID:    1,
		},
		submissionRows: []repository.AssignmentSubmissionRow{{
			SubmissionID: int64Ptr(100),
			StudentID:    5,
			StudentName:  "Andi",
			Status:       "submitted",
		}},
		submissionTotal: 1,
		metricEvents: map[int64][]model.ActivityEvent{
			100: {{
				Seq:            1,
				Type:           "paste",
				ClientOffsetMs: 0,
				Payload:        json.RawMessage(`{"length":50}`),
			}},
		},
		answerChars: map[int64]int{100: 60},
	}

	result, err := service.NewTeacherService(repo).ListAssignmentSubmissions(11, 1, nil, "  andi  ", 1, 20)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("Jumlah baris tidak sesuai: %+v", result)
	}
	item := result.Items[0]
	if item.PasteCount != 1 || item.PasteRatio < 0.83 || item.PasteRatio > 0.84 {
		t.Errorf("Metrik tempel tidak sesuai: %+v", item)
	}
	if item.Level != "tinggi" {
		t.Errorf("Ekspektasi level tinggi, didapat %s", item.Level)
	}
}

func TestTeacherService_ListAssignmentSubmissions_IncludesNotStartedStudents(t *testing.T) {
	repo := &mockTeacherRepository{
		ownerResult: true,
		assignmentDetail: &repository.AssignmentDetail{
			Assignment: model.Assignment{ID: 1, PasteHigh: 70, PasteMedium: 30},
			ClassID:    9,
		},
		submissionRows: []repository.AssignmentSubmissionRow{{
			SubmissionID: nil,
			StudentID:    8,
			StudentName:  "Citra",
			Status:       "not_started",
		}},
		submissionTotal: 1,
	}

	result, err := service.NewTeacherService(repo).ListAssignmentSubmissions(11, 1, nil, "", 1, 20)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	// class_id tugas harus dipakai supaya seluruh siswa kelas ikut terdaftar.
	if repo.submissionListClassID != 9 {
		t.Errorf("class_id tugas harus diteruskan ke repository, didapat %d", repo.submissionListClassID)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected 1 baris, got %d", len(result.Items))
	}
	item := result.Items[0]
	if item.SubmissionID != nil {
		t.Errorf("submission_id siswa belum mulai harus null, didapat %v", *item.SubmissionID)
	}
	if item.StudentID != 8 || item.StudentName != "Citra" || item.Status != "not_started" {
		t.Errorf("identitas siswa belum mulai tidak sesuai: %+v", item)
	}
	if item.PasteCount != 0 || item.TabLeaves != 0 || item.TypingCPM != 0 || item.Level != "rendah" {
		t.Errorf("indikator siswa belum mulai harus nol: %+v", item)
	}
}

func TestTeacherService_ListAssignmentSubmissions_Errors(t *testing.T) {
	tests := []struct {
		name string
		repo *mockTeacherRepository
		want error
	}{
		{
			name: "tugas bukan milik guru",
			repo: &mockTeacherRepository{
				ownerResult:      false,
				assignmentDetail: assignmentDetailWith("published"),
			},
			want: service.ErrAssignmentForbidden,
		},
		{
			name: "tugas tidak ditemukan",
			repo: &mockTeacherRepository{
				assignmentErr: repository.ErrAssignmentNotFound,
			},
			want: service.ErrAssignmentNotFound,
		},
		{
			name: "filter status tidak valid",
			repo: &mockTeacherRepository{
				ownerResult:      true,
				assignmentDetail: assignmentDetailWith("published"),
			},
			want: service.ErrInvalidSubmissionStatusFilter,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := "weird"
			var statusFilter *string
			if tt.name == "filter status tidak valid" {
				statusFilter = &status
			}
			_, err := service.NewTeacherService(tt.repo).ListAssignmentSubmissions(11, 1, statusFilter, "", 1, 20)
			if !errors.Is(err, tt.want) {
				t.Errorf("Ekspektasi %v, didapat %v", tt.want, err)
			}
		})
	}
}

func TestTeacherService_GetSubmissionDetail_WithMetrics(t *testing.T) {
	content := "jawaban"
	score := 40.0
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID:    100,
			AssignmentID:    1,
			AssignmentTitle: "Tugas 1",
			ClassName:       "XI RPL 1",
			SubjectName:     "Pemrograman Dasar",
			PasteHigh:       70,
			PasteMedium:     30,
			StudentID:       5,
			StudentName:     "Andi",
			StudentEmail:    "andi@example.test",
			Status:          "graded",
			Answers: []repository.TeacherSubmissionAnswerRow{{
				AnswerID:   70,
				QuestionID: 7,
				Prompt:     "Soal 1",
				Type:       "essay",
				Weight:     100,
				Content:    &content,
				Score:      &score,
			}},
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {{
				Seq:            1,
				Type:           "type",
				ClientOffsetMs: 0,
				Payload:        json.RawMessage(`{"length":40}`),
			}},
		},
		answerChars: map[int64]int{100: 40},
	}

	result, err := service.NewTeacherService(repo).GetSubmissionDetail(11, 100)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if result.Student.Name != "Andi" || result.Assignment.Title != "Tugas 1" {
		t.Errorf("Identitas pengerjaan tidak sesuai: %+v", result)
	}
	if len(result.Answers) != 1 || result.Answers[0].Content == nil || *result.Answers[0].Content != content {
		t.Errorf("Jawaban tidak sesuai: %+v", result.Answers)
	}
	if result.Level != "rendah" || result.LevelReason == "" {
		t.Errorf("Level dan alasan harus terisi netral: %q / %q", result.Level, result.LevelReason)
	}
}

func TestTeacherService_GetSubmissionDetail_Errors(t *testing.T) {
	tests := []struct {
		name string
		repo *mockTeacherRepository
		want error
	}{
		{
			name: "pengerjaan tidak ditemukan",
			repo: &mockTeacherRepository{teacherSubmissionErr: gorm.ErrRecordNotFound},
			want: service.ErrSubmissionNotFound,
		},
		{
			name: "pengerjaan bukan milik guru",
			repo: &mockTeacherRepository{
				ownerResult:       false,
				teacherSubmission: &repository.TeacherSubmissionRow{SubmissionID: 100, AssignmentID: 1},
			},
			want: service.ErrTeacherSubmissionForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.NewTeacherService(tt.repo).GetSubmissionDetail(11, 100)
			if !errors.Is(err, tt.want) {
				t.Errorf("Ekspektasi %v, didapat %v", tt.want, err)
			}
		})
	}
}

func TestTeacherService_GetSubmissionReplay_FiltersShortAndOrdersEvents(t *testing.T) {
	startedAt := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	essayAnswerID := int64(10)
	shortAnswerID := int64(11)
	queryAnswerID := int64(12)
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID: 100,
			AssignmentID: 1,
			Answers: []repository.TeacherSubmissionAnswerRow{
				{AnswerID: essayAnswerID, QuestionID: 1, Type: "essay"},
				{AnswerID: shortAnswerID, QuestionID: 2, Type: "short"},
				{AnswerID: queryAnswerID, QuestionID: 3, Type: "query"},
			},
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {
				{Seq: 1, Type: "session_start", CreatedAt: startedAt},
				{Seq: 2, Type: "type", AnswerID: &essayAnswerID, Payload: json.RawMessage(`{"text":"a"}`)},
				{Seq: 3, Type: "type", AnswerID: &shortAnswerID, Payload: json.RawMessage(`{"text":"secret"}`)},
				{Seq: 4, Type: "question_switch", AnswerID: &queryAnswerID},
			},
		},
	}

	result, err := service.NewTeacherService(repo).GetSubmissionReplay(11, 100, nil, 0, 0)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if result.SubmissionID != 100 || len(result.Answers) != 2 {
		t.Fatalf("jawaban replay tidak sesuai: %+v", result.Answers)
	}
	if result.Answers[0].AnswerID != essayAnswerID || result.Answers[1].AnswerID != queryAnswerID {
		t.Errorf("soal short harus dikecualikan: %+v", result.Answers)
	}
	if len(result.Events) != 3 || result.Events[0].Seq != 1 || result.Events[1].Seq != 2 || result.Events[2].Seq != 4 {
		t.Fatalf("event harus berurutan dan event soal short disaring: %+v", result.Events)
	}
	if string(result.Events[1].Payload) != `{"text":"a"}` {
		t.Errorf("payload replay tidak dipertahankan: %s", result.Events[1].Payload)
	}
}

func TestTeacherService_GetSubmissionReplay_FiltersByAnswer(t *testing.T) {
	essayAnswerID := int64(10)
	queryAnswerID := int64(12)
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID: 100,
			AssignmentID: 1,
			Answers: []repository.TeacherSubmissionAnswerRow{
				{AnswerID: essayAnswerID, QuestionID: 1, Type: "essay"},
				{AnswerID: queryAnswerID, QuestionID: 3, Type: "query"},
			},
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {
				{Seq: 1, Type: "type", AnswerID: &essayAnswerID},
				{Seq: 2, Type: "type", AnswerID: &queryAnswerID},
			},
		},
	}

	result, err := service.NewTeacherService(repo).GetSubmissionReplay(11, 100, &queryAnswerID, 0, 0)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if len(result.Answers) != 1 || result.Answers[0].AnswerID != queryAnswerID {
		t.Fatalf("hanya jawaban yang diminta yang boleh dikembalikan: %+v", result.Answers)
	}
	if len(result.Events) != 1 || result.Events[0].AnswerID == nil || *result.Events[0].AnswerID != queryAnswerID {
		t.Fatalf("hanya event jawaban yang diminta yang boleh dikembalikan: %+v", result.Events)
	}
}

func TestTeacherService_GetSubmissionReplay_PaginatesEvents(t *testing.T) {
	essayAnswerID := int64(10)
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID: 100,
			AssignmentID: 1,
			Answers: []repository.TeacherSubmissionAnswerRow{
				{AnswerID: essayAnswerID, QuestionID: 1, Type: "essay"},
			},
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {
				{Seq: 1, Type: "session_start"},
				{Seq: 2, Type: "type", AnswerID: &essayAnswerID},
				{Seq: 3, Type: "type", AnswerID: &essayAnswerID},
			},
		},
	}

	first, err := service.NewTeacherService(repo).GetSubmissionReplay(11, 100, nil, 0, 2)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if len(first.Events) != 2 || !first.HasMore || first.Events[1].Seq != 2 {
		t.Fatalf("halaman pertama tidak sesuai: %+v", first.Events)
	}

	second, err := service.NewTeacherService(repo).GetSubmissionReplay(11, 100, nil, 2, 2)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if len(second.Events) != 1 || second.HasMore || second.Events[0].Seq != 3 {
		t.Fatalf("halaman kedua tidak sesuai: %+v", second.Events)
	}

	if _, err := service.NewTeacherService(repo).GetSubmissionReplay(11, 100, nil, -1, 2); !errors.Is(err, service.ErrInvalidReplayCursor) {
		t.Fatalf("after_seq negatif harus ditolak, didapat: %v", err)
	}
}

func TestTeacherService_GetSubmissionReplay_Errors(t *testing.T) {
	shortAnswerID := int64(11)
	missingAnswerID := int64(99)
	tests := []struct {
		name string
		repo *mockTeacherRepository
		id   int64
		want error
	}{
		{
			name: "pengerjaan tidak ditemukan",
			repo: &mockTeacherRepository{teacherSubmissionErr: gorm.ErrRecordNotFound},
			id:   100,
			want: service.ErrSubmissionNotFound,
		},
		{
			name: "pengerjaan bukan milik guru",
			repo: &mockTeacherRepository{
				teacherSubmission: &repository.TeacherSubmissionRow{SubmissionID: 100, AssignmentID: 1},
			},
			id:   100,
			want: service.ErrTeacherSubmissionForbidden,
		},
		{
			name: "jawaban tidak ditemukan",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					Answers: []repository.TeacherSubmissionAnswerRow{{AnswerID: 10, Type: "essay"}},
				},
			},
			id:   missingAnswerID,
			want: service.ErrTeacherAnswerNotFound,
		},
		{
			name: "jawaban short tidak mendukung replay",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					Answers: []repository.TeacherSubmissionAnswerRow{{AnswerID: shortAnswerID, Type: "short"}},
				},
			},
			id:   shortAnswerID,
			want: service.ErrReplayQuestionNotSupported,
		},
		{
			name: "gagal membaca event",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					Answers: []repository.TeacherSubmissionAnswerRow{{AnswerID: 10, Type: "essay"}},
				},
				metricEventsErr: errors.New("database unavailable"),
			},
			id:   10,
			want: errors.New("database unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.NewTeacherService(tt.repo).GetSubmissionReplay(11, 100, &tt.id, 0, 0)
			if err == nil || err.Error() != tt.want.Error() {
				t.Fatalf("Ekspektasi error %v, didapat %v", tt.want, err)
			}
		})
	}
}

func TestTeacherService_GetSubmissionTimeline_SummarizesEvents(t *testing.T) {
	startedAt := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	answerID := int64(10)
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID: 100,
			AssignmentID: 1,
			StartedAt:    &startedAt,
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {
				{Seq: 1, Type: "type", ClientOffsetMs: 100},
				{Seq: 2, Type: "question_switch", AnswerID: &answerID, ClientOffsetMs: 200, CreatedAt: startedAt.Add(time.Second)},
				{Seq: 3, Type: "tab_hidden", ClientOffsetMs: 5000, CreatedAt: startedAt.Add(2 * time.Second)},
				{Seq: 4, Type: "tab_visible", ClientOffsetMs: 45000, CreatedAt: startedAt.Add(42 * time.Second)},
				{Seq: 5, Type: "paste", ClientOffsetMs: 50000},
				{Seq: 6, Type: "submit", ClientOffsetMs: 60000, CreatedAt: startedAt.Add(time.Minute)},
			},
		},
	}

	result, err := service.NewTeacherService(repo).GetSubmissionTimeline(11, 100)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if len(result.Items) != 5 {
		t.Fatalf("hanya mulai, pindah soal, keluar/kembali tab, dan kumpulkan yang dirangkum: %+v", result.Items)
	}
	if result.Items[0].Type != "session_start" || !result.Items[0].At.Equal(startedAt) {
		t.Errorf("waktu mulai seharusnya memakai started_at saat event start tidak ada: %+v", result.Items[0])
	}
	if result.Items[1].Type != "question_switch" || result.Items[1].AnswerID == nil || *result.Items[1].AnswerID != answerID {
		t.Errorf("event pindah soal tidak sesuai: %+v", result.Items[1])
	}
	if result.Items[2].Type != "tab_hidden" || result.Items[2].DurationMs != 40000 {
		t.Errorf("durasi keluar tab tidak sesuai: %+v", result.Items[2])
	}
	if !result.Items[2].At.Equal(startedAt.Add(5 * time.Second)) {
		t.Errorf("waktu kejadian harus dihitung dari started_at + client_offset_ms: %+v", result.Items[2])
	}
	if result.Items[3].Type != "tab_visible" || result.Items[3].Label != "Kembali ke tab" {
		t.Errorf("event kembali ke tab tidak sesuai: %+v", result.Items[3])
	}
	if result.Items[len(result.Items)-1].Type != "submit" {
		t.Errorf("event pengumpulan harus menjadi kejadian terakhir: %+v", result.Items)
	}
}

func TestTeacherService_GetSubmissionTimeline_UsesSessionStartEvent(t *testing.T) {
	startedAt := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	eventAt := startedAt.Add(time.Second)
	repo := &mockTeacherRepository{
		ownerResult: true,
		teacherSubmission: &repository.TeacherSubmissionRow{
			SubmissionID: 100,
			AssignmentID: 1,
			StartedAt:    &startedAt,
		},
		metricEvents: map[int64][]model.ActivityEvent{
			100: {{Seq: 1, Type: "session_start", CreatedAt: eventAt}},
		},
	}

	result, err := service.NewTeacherService(repo).GetSubmissionTimeline(11, 100)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].Type != "session_start" {
		t.Fatalf("event session_start tidak boleh diduplikasi: %+v", result.Items)
	}
	// session_start punya offset 0, jadi waktunya sama dengan started_at.
	if !result.Items[0].At.Equal(startedAt) || result.Items[0].At.Equal(eventAt) {
		t.Fatalf("waktu session_start harus diturunkan dari started_at: %+v", result.Items[0])
	}
}

func TestTeacherService_GetSubmissionReplay_ReplayUnavailable(t *testing.T) {
	shortAnswerID := int64(11)
	essayAnswerID := int64(10)
	tests := []struct {
		name string
		repo *mockTeacherRepository
		want bool
	}{
		{
			// Seluruh soal short: tidak ada jawaban yang bisa diputar ulang,
			// respons harus memberi tanda replay_unavailable.
			name: "semua soal short",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					Answers: []repository.TeacherSubmissionAnswerRow{{AnswerID: shortAnswerID, QuestionID: 2, Type: "short"}},
				},
				metricEvents: map[int64][]model.ActivityEvent{
					100: {{Seq: 1, Type: "session_start"}},
				},
			},
			want: true,
		},
		{
			name: "ada soal essay",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					Answers: []repository.TeacherSubmissionAnswerRow{
						{AnswerID: essayAnswerID, QuestionID: 1, Type: "essay"},
						{AnswerID: shortAnswerID, QuestionID: 2, Type: "short"},
					},
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.NewTeacherService(tt.repo).GetSubmissionReplay(11, 100, nil, 0, 0)
			if err != nil {
				t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
			}
			if result.ReplayUnavailable != tt.want {
				t.Fatalf("replay_unavailable ekspektasi %v, didapat %v", tt.want, result.ReplayUnavailable)
			}
		})
	}
}

func TestTeacherService_GetSubmissionTimeline_PairingAndEmptyEdges(t *testing.T) {
	startedAt := time.Date(2026, 11, 10, 10, 0, 0, 0, time.UTC)
	submittedAt := startedAt.Add(30 * time.Minute)
	answerID := int64(10)
	blurAnswerID := int64(11)
	tests := []struct {
		name      string
		repo      *mockTeacherRepository
		wantTypes []string
		wantCheck func(t *testing.T, items []dto.TeacherSubmissionTimelineItem)
	}{
		{
			// blur/focus di antara tab_hidden dan tab_visible tidak boleh
			// memutus pasangan; durasi tetap dihitung sampai tab_visible.
			name: "blur dan focus di tengah pasangan tab",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1, StartedAt: &startedAt,
				},
				metricEvents: map[int64][]model.ActivityEvent{
					100: {
						{Seq: 1, Type: "tab_hidden", AnswerID: &answerID, ClientOffsetMs: 5000},
						{Seq: 2, Type: "blur", AnswerID: &blurAnswerID, ClientOffsetMs: 10000},
						{Seq: 3, Type: "focus", AnswerID: &blurAnswerID, ClientOffsetMs: 12000},
						{Seq: 4, Type: "tab_visible", AnswerID: &answerID, ClientOffsetMs: 45000},
					},
				},
			},
			wantTypes: []string{"session_start", "tab_hidden", "blur", "focus", "tab_visible"},
			wantCheck: func(t *testing.T, items []dto.TeacherSubmissionTimelineItem) {
				t.Helper()
				// session_start disintesis karena tidak ada event session_start.
				if items[0].Type != "session_start" || !items[0].At.Equal(startedAt) {
					t.Fatalf("session_start harus disintesis dari started_at: %+v", items[0])
				}
				if items[1].Type != "tab_hidden" || items[1].DurationMs != 40000 {
					t.Fatalf("durasi tab_hidden harus 40000 (45000-5000): %+v", items[1])
				}
			},
		},
		{
			// Tanpa event sama sekali, linimasa tetap punya mulai dan kumpul.
			name: "tanpa event",
			repo: &mockTeacherRepository{
				ownerResult: true,
				teacherSubmission: &repository.TeacherSubmissionRow{
					SubmissionID: 100, AssignmentID: 1,
					StartedAt:   &startedAt,
					SubmittedAt: &submittedAt,
				},
				metricEvents: map[int64][]model.ActivityEvent{100: nil},
			},
			wantTypes: []string{"session_start", "submit"},
			wantCheck: func(t *testing.T, items []dto.TeacherSubmissionTimelineItem) {
				t.Helper()
				if !items[0].At.Equal(startedAt) {
					t.Fatalf("session_start harus memakai started_at: %+v", items[0])
				}
				if !items[1].At.Equal(submittedAt) {
					t.Fatalf("submit harus memakai submitted_at: %+v", items[1])
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.NewTeacherService(tt.repo).GetSubmissionTimeline(11, 100)
			if err != nil {
				t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
			}
			if len(result.Items) != len(tt.wantTypes) {
				t.Fatalf("jumlah item ekspektasi %d, didapat %d: %+v", len(tt.wantTypes), len(result.Items), result.Items)
			}
			for i, want := range tt.wantTypes {
				if result.Items[i].Type != want {
					t.Fatalf("item %d ekspektasi %s, didapat %s", i, want, result.Items[i].Type)
				}
			}
			tt.wantCheck(t, result.Items)
		})
	}
}

func TestTeacherService_GradeSubmission_Success(t *testing.T) {
	feedback := "Langkahnya benar."
	generalFeedback := "Teruskan."
	gradedAt := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	repo := &mockTeacherRepository{
		gradeSubmissionResult: &repository.GradeSubmissionResult{
			SubmissionID: 100,
			TotalScore:   18,
			GradedAt:     gradedAt,
			Answers: []repository.GradedAnswer{
				{AnswerID: 20, Score: 8, Feedback: &feedback},
				{AnswerID: 21, Score: 10},
			},
		},
	}
	svc := service.NewTeacherService(repo)
	result, err := svc.GradeSubmission(11, 100, dto.GradeSubmissionRequest{
		Answers: []dto.GradeSubmissionAnswerRequest{
			{AnswerID: 20, Score: teacherFloat64Ptr(8), Feedback: &feedback},
			{AnswerID: 21, Score: teacherFloat64Ptr(10)},
		},
		GeneralFeedback: &generalFeedback,
	})
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if repo.gradeTeacherID != 7 || repo.gradeSubmissionID != 100 || len(repo.gradeInputs) != 2 {
		t.Fatalf("argumen repo tidak sesuai: teacher=%d submission=%d answers=%+v", repo.gradeTeacherID, repo.gradeSubmissionID, repo.gradeInputs)
	}
	if result.TotalScore != 18 || !result.GradedAt.Equal(gradedAt) || len(result.Answers) != 2 {
		t.Fatalf("respons penilaian tidak sesuai: %+v", result)
	}
	if repo.gradeGeneralFeedback == nil || *repo.gradeGeneralFeedback != generalFeedback {
		t.Errorf("general feedback tidak diteruskan")
	}
}

func TestTeacherService_GradeSubmission_ValidatesRequest(t *testing.T) {
	tests := []struct {
		name    string
		request dto.GradeSubmissionRequest
		want    error
	}{
		{name: "jawaban kosong", request: dto.GradeSubmissionRequest{}, want: service.ErrGradeAnswersRequired},
		{name: "answer id tidak valid", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 0, Score: teacherFloat64Ptr(1)}}}, want: service.ErrAnswerNotInSubmission},
		{name: "score wajib ada", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1}}}, want: service.ErrInvalidScore},
		{name: "score negatif", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1, Score: teacherFloat64Ptr(-1)}}}, want: service.ErrInvalidScore},
		{name: "score NaN", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1, Score: teacherFloat64Ptr(math.NaN())}}}, want: service.ErrInvalidScore},
		{name: "score +Inf", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1, Score: teacherFloat64Ptr(math.Inf(1))}}}, want: service.ErrInvalidScore},
		{name: "answer id duplikat", request: dto.GradeSubmissionRequest{Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1, Score: teacherFloat64Ptr(1)}, {AnswerID: 1, Score: teacherFloat64Ptr(1)}}}, want: service.ErrDuplicateAnswer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.NewTeacherService(&mockTeacherRepository{}).GradeSubmission(11, 100, tt.request)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Ekspektasi %v, didapat %v", tt.want, err)
			}
		})
	}
}

func TestTeacherService_GradeSubmission_MapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		repositoryErr error
		serviceErr    error
	}{
		{repository.ErrTeacherSubmissionNotFound, service.ErrSubmissionNotFound},
		{repository.ErrTeacherSubmissionForbidden, service.ErrTeacherSubmissionForbidden},
		{repository.ErrTeacherSubmissionNotSubmitted, service.ErrSubmissionNotSubmitted},
		{repository.ErrTeacherSubmissionAlreadyGraded, service.ErrSubmissionAlreadyGraded},
		{repository.ErrTeacherAnswerNotInSubmission, service.ErrAnswerNotInSubmission},
		{repository.ErrTeacherInvalidScore, service.ErrInvalidScore},
		{repository.ErrTeacherScoreExceedsWeight, service.ErrScoreExceedsWeight},
	}
	for _, tt := range tests {
		repo := &mockTeacherRepository{gradeSubmissionErr: tt.repositoryErr}
		_, err := service.NewTeacherService(repo).GradeSubmission(11, 100, dto.GradeSubmissionRequest{
			Answers: []dto.GradeSubmissionAnswerRequest{{AnswerID: 1, Score: teacherFloat64Ptr(1)}},
		})
		if !errors.Is(err, tt.serviceErr) {
			t.Errorf("repo error %v: ekspektasi %v, didapat %v", tt.repositoryErr, tt.serviceErr, err)
		}
	}
}

func TestTeacherService_AutoGradeSubmission_Success(t *testing.T) {
	repo := &mockTeacherRepository{
		autoGradeResult: &repository.AutoGradeSubmissionResult{
			UpdatedCount: 1,
			Answers:      []repository.GradedAnswer{{AnswerID: 22, Score: 40, AutoGraded: true}},
		},
	}
	result, err := service.NewTeacherService(repo).AutoGradeSubmission(11, 100)
	if err != nil {
		t.Fatalf("Ekspektasi tanpa error, didapat: %v", err)
	}
	if repo.gradeTeacherID != 7 || repo.gradeSubmissionID != 100 {
		t.Errorf("ID guru/pengerjaan tidak sesuai: %d / %d", repo.gradeTeacherID, repo.gradeSubmissionID)
	}
	if result.UpdatedCount != 1 || len(result.Answers) != 1 || !result.Answers[0].AutoGraded {
		t.Fatalf("respons auto-grade tidak sesuai: %+v", result)
	}
}

func TestTeacherService_AutoGradeSubmission_MapsRepositoryErrors(t *testing.T) {
	repo := &mockTeacherRepository{autoGradeErr: repository.ErrTeacherSubmissionNotSubmitted}
	_, err := service.NewTeacherService(repo).AutoGradeSubmission(11, 100)
	if !errors.Is(err, service.ErrSubmissionNotSubmitted) {
		t.Fatalf("Ekspektasi ErrSubmissionNotSubmitted, didapat %v", err)
	}
}

func teacherFloat64Ptr(value float64) *float64 { return &value }
