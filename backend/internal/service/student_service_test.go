package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// Mock StudentRepository untuk testing
type mockStudentRepository struct {
	findStudentByUserIDFunc            func(userID int64) (*model.Student, int64, error)
	getDashboardCountsFunc             func(studentID int64) (*repository.DashboardCounts, error)
	getNearestDeadlinesFunc            func(studentID int64, limit int) ([]repository.NearestDeadlineItem, error)
	listAssignmentsFunc                func(studentID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) ([]repository.StudentAssignmentItem, int64, error)
	findAssignmentDetailForStudentFunc func(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error)
	getAssignmentAccessFunc            func(assignmentID int64) (*repository.AssignmentAccess, error)
	findSubmissionFunc                 func(assignmentID, studentID int64) (*model.Submission, error)
	startSubmissionFunc                func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error)
}

func (m *mockStudentRepository) FindStudentByUserID(userID int64) (*model.Student, int64, error) {
	if m.findStudentByUserIDFunc != nil {
		return m.findStudentByUserIDFunc(userID)
	}
	return &model.Student{ID: 1}, 1, nil
}

func (m *mockStudentRepository) GetDashboardCounts(studentID int64) (*repository.DashboardCounts, error) {
	if m.getDashboardCountsFunc != nil {
		return m.getDashboardCountsFunc(studentID)
	}
	return &repository.DashboardCounts{}, nil
}

func (m *mockStudentRepository) GetNearestDeadlines(studentID int64, limit int) ([]repository.NearestDeadlineItem, error) {
	if m.getNearestDeadlinesFunc != nil {
		return m.getNearestDeadlinesFunc(studentID, limit)
	}
	return []repository.NearestDeadlineItem{}, nil
}

func (m *mockStudentRepository) ListAssignments(studentID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) ([]repository.StudentAssignmentItem, int64, error) {
	if m.listAssignmentsFunc != nil {
		return m.listAssignmentsFunc(studentID, statusFilter, subjectIDFilter, page, limit)
	}
	return []repository.StudentAssignmentItem{}, 0, nil
}

func (m *mockStudentRepository) FindAssignmentDetailForStudent(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error) {
	if m.findAssignmentDetailForStudentFunc != nil {
		return m.findAssignmentDetailForStudentFunc(assignmentID, studentID)
	}
	return &repository.StudentAssignmentDetail{}, nil
}

func (m *mockStudentRepository) GetAssignmentAccess(assignmentID int64) (*repository.AssignmentAccess, error) {
	if m.getAssignmentAccessFunc != nil {
		return m.getAssignmentAccessFunc(assignmentID)
	}
	return &repository.AssignmentAccess{Status: "published", ClassID: 1}, nil
}

func (m *mockStudentRepository) FindSubmissionByAssignmentStudent(assignmentID, studentID int64) (*model.Submission, error) {
	if m.findSubmissionFunc != nil {
		return m.findSubmissionFunc(assignmentID, studentID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockStudentRepository) StartSubmission(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
	if m.startSubmissionFunc != nil {
		return m.startSubmissionFunc(assignmentID, studentID, now)
	}
	return &repository.StartedSubmission{
		Submission: model.Submission{ID: 1, Status: "in_progress", StartedAt: &now, ConsentAt: &now},
	}, nil
}

func TestGetDashboard_Success(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1, Name: "Siswa Test"}, 1, nil
		},
		getDashboardCountsFunc: func(studentID int64) (*repository.DashboardCounts, error) {
			return &repository.DashboardCounts{
				NotStarted: 3,
				InProgress: 2,
				Submitted:  1,
				Graded:     4,
			}, nil
		},
		getNearestDeadlinesFunc: func(studentID int64, limit int) ([]repository.NearestDeadlineItem, error) {
			return []repository.NearestDeadlineItem{
				{AssignmentID: 1, Title: "Tugas 1", SubjectName: "Matematika", DueAt: time.Now().Add(24 * time.Hour)},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.GetDashboard(1)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.NotStartedCount != 3 {
		t.Errorf("Expected NotStartedCount 3, got %d", result.NotStartedCount)
	}
	if result.InProgressCount != 2 {
		t.Errorf("Expected InProgressCount 2, got %d", result.InProgressCount)
	}
	if len(result.NearestDeadlines) != 1 {
		t.Errorf("Expected 1 nearest deadline, got %d", len(result.NearestDeadlines))
	}
}

func TestGetDashboard_StudentNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return nil, 0, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetDashboard(999)

	if !errors.Is(err, ErrStudentProfileNotFound) {
		t.Errorf("Expected ErrStudentProfileNotFound, got %v", err)
	}
}

func TestListAssignments_Success(t *testing.T) {
	status := "in_progress"
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		listAssignmentsFunc: func(studentID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) ([]repository.StudentAssignmentItem, int64, error) {
			return []repository.StudentAssignmentItem{
				{ID: 1, Title: "Tugas 1", Status: "not_started", QuestionCount: 5},
				{ID: 2, Title: "Tugas 2", Status: "in_progress", QuestionCount: 3},
			}, 2, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.ListAssignments(1, &status, nil, 1, 20)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(result.Items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(result.Items))
	}
	if result.Total != 2 {
		t.Errorf("Expected total 2, got %d", result.Total)
	}
}

func TestListAssignments_InvalidStatusFilter(t *testing.T) {
	status := "invalid_status"
	mockRepo := &mockStudentRepository{}

	svc := NewStudentService(mockRepo)
	_, err := svc.ListAssignments(1, &status, nil, 1, 20)

	if !errors.Is(err, ErrInvalidStudentStatusFilter) {
		t.Errorf("Expected ErrInvalidStatusFilter, got %v", err)
	}
}

func TestGetAssignmentDetail_Success(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		findAssignmentDetailForStudentFunc: func(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error) {
			return &repository.StudentAssignmentDetail{
				ID:               1,
				Title:            "Tugas Test",
				Status:           "published",
				SubmissionStatus: "not_started",
				Questions: []model.Question{
					{ID: 1, OrderNo: 1, Type: "essay", Prompt: "Soal 1", Weight: 10.0},
				},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.GetAssignmentDetail(1, 1)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.ID != 1 {
		t.Errorf("Expected ID 1, got %d", result.ID)
	}
	if len(result.Questions) != 1 {
		t.Errorf("Expected 1 question, got %d", len(result.Questions))
	}
	if result.RecordingNotice == "" {
		t.Error("Expected recording notice to be set")
	}
}

func TestGetAssignmentDetail_NotAccessible(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 2}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetAssignmentDetail(1, 99)

	if !errors.Is(err, ErrAssignmentNotAccessible) {
		t.Errorf("Expected ErrAssignmentNotAccessible, got %v", err)
	}
}

func TestGetAssignmentDetail_DraftNotAvailable(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "draft", ClassID: 1}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetAssignmentDetail(1, 1)

	if !errors.Is(err, ErrAssignmentNotAvailable) {
		t.Errorf("Expected ErrAssignmentNotAvailable, got %v", err)
	}
}

func TestGetAssignmentDetail_ClosedNotAvailable(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "closed", ClassID: 1}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetAssignmentDetail(1, 1)

	if !errors.Is(err, ErrAssignmentNotAvailable) {
		t.Errorf("Expected ErrAssignmentNotAvailable, got %v", err)
	}
}

func TestGetAssignmentDetail_QuestionsDoNotContainAnswerKey(t *testing.T) {
	answerKey := "jawaban rahasia"
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		findAssignmentDetailForStudentFunc: func(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error) {
			return &repository.StudentAssignmentDetail{
				ID:               1,
				Status:           "published",
				SubmissionStatus: "not_started",
				Questions: []model.Question{
					{ID: 1, OrderNo: 1, Type: "short", Prompt: "Soal 1", Weight: 10.0, AnswerKey: &answerKey},
				},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.GetAssignmentDetail(1, 1)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}
	if strings.Contains(string(payload), "jawaban rahasia") || strings.Contains(string(payload), "answer_key") {
		t.Fatalf("Answer key leaked in response: %s", payload)
	}
}

func TestGetAssignmentDetail_AssignmentNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetAssignmentDetail(1, 99)

	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Errorf("Expected ErrAssignmentNotFound, got %v", err)
	}
}

func TestGetDashboard_StudentHasNoClass(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 0, repository.ErrStudentHasNoClass
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetDashboard(1)

	if !errors.Is(err, ErrStudentHasNoClass) {
		t.Errorf("Expected ErrStudentHasNoClass, got %v", err)
	}
}

func TestStartAssignment_Success(t *testing.T) {
	startedAt := time.Now()
	timeLimit := 120
	content := "jawaban tersimpan"
	language := "sql"
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 10, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{
				Status:           "published",
				ClassID:          10,
				DueAt:            startedAt.Add(48 * time.Hour),
				TimeLimitMinutes: &timeLimit,
			}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			return &repository.StartedSubmission{
				Submission: model.Submission{
					ID:        55,
					Status:    "in_progress",
					StartedAt: &startedAt,
					ConsentAt: &startedAt,
				},
				Questions: []repository.StartedQuestion{
					{QuestionID: 7, AnswerID: 70, Type: "essay", Prompt: "Soal 1", Weight: 50},
					{QuestionID: 8, AnswerID: 71, Type: "code", Prompt: "Soal 2", Language: &language, Weight: 50, Content: &content},
				},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.StartAssignment(1, 3, true)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.SubmissionID != 55 {
		t.Errorf("Expected SubmissionID 55, got %d", result.SubmissionID)
	}
	if result.Status != "in_progress" {
		t.Errorf("Expected status in_progress, got %s", result.Status)
	}
	if len(result.Questions) != 2 {
		t.Fatalf("Expected 2 questions, got %d", len(result.Questions))
	}
	if result.Questions[0].AnswerID != 70 || result.Questions[1].AnswerID != 71 {
		t.Errorf("Expected distinct answer ids 70 and 71, got %d and %d", result.Questions[0].AnswerID, result.Questions[1].AnswerID)
	}
	if result.Questions[1].Content == nil || *result.Questions[1].Content != content {
		t.Errorf("Expected content %q, got %v", content, result.Questions[1].Content)
	}

	wantExpiry := startedAt.Add(120 * time.Minute)
	if !result.ExpiresAt.Equal(wantExpiry) {
		t.Errorf("Expected expires_at %v, got %v", wantExpiry, result.ExpiresAt)
	}
	if result.RemainingSeconds < 7000 || result.RemainingSeconds > 7200 {
		t.Errorf("Expected remaining_seconds around 7200, got %d", result.RemainingSeconds)
	}
}

func TestStartAssignment_ConsentRequired(t *testing.T) {
	startCalled := false
	mockRepo := &mockStudentRepository{
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			startCalled = true
			return nil, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, false)

	if !errors.Is(err, ErrConsentRequired) {
		t.Errorf("Expected ErrConsentRequired, got %v", err)
	}
	if startCalled {
		t.Error("StartSubmission should not be called without consent")
	}
}

func TestStartAssignment_StudentNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return nil, 0, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrStudentProfileNotFound) {
		t.Errorf("Expected ErrStudentProfileNotFound, got %v", err)
	}
}

func TestStartAssignment_StudentHasNoClass(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 0, repository.ErrStudentHasNoClass
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrStudentHasNoClass) {
		t.Errorf("Expected ErrStudentHasNoClass, got %v", err)
	}
}

func TestStartAssignment_AssignmentNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 99, true)

	if !errors.Is(err, ErrAssignmentNotFound) {
		t.Errorf("Expected ErrAssignmentNotFound, got %v", err)
	}
}

func TestStartAssignment_NotAccessible(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 2, DueAt: time.Now().Add(time.Hour)}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrAssignmentNotAccessible) {
		t.Errorf("Expected ErrAssignmentNotAccessible, got %v", err)
	}
}

func TestStartAssignment_DraftNotAvailable(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "draft", ClassID: 1, DueAt: time.Now().Add(time.Hour)}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrAssignmentNotAvailable) {
		t.Errorf("Expected ErrAssignmentNotAvailable, got %v", err)
	}
}

func TestStartAssignment_DeadlinePassed(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: time.Now().Add(-time.Hour)}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrDeadlinePassed) {
		t.Errorf("Expected ErrDeadlinePassed, got %v", err)
	}
}

func TestStartAssignment_AlreadySubmitted(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: time.Now().Add(time.Hour)}, nil
		},
		findSubmissionFunc: func(assignmentID, studentID int64) (*model.Submission, error) {
			return &model.Submission{ID: 9, Status: "submitted"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrAlreadySubmitted) {
		t.Errorf("Expected ErrAlreadySubmitted, got %v", err)
	}
}

func TestStartAssignment_ReusesInProgressSubmission(t *testing.T) {
	startedAt := time.Now().Add(-2 * time.Hour)
	startCalled := false
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			// Tugas sudah ditutup dan tenggat lewat, tetapi pengerjaan yang masih
			// berjalan tetap boleh dibuka kembali.
			return &repository.AssignmentAccess{Status: "closed", ClassID: 1, DueAt: time.Now().Add(-time.Hour)}, nil
		},
		findSubmissionFunc: func(assignmentID, studentID int64) (*model.Submission, error) {
			return &model.Submission{ID: 9, Status: "in_progress", StartedAt: &startedAt}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			startCalled = true
			return &repository.StartedSubmission{
				Submission: model.Submission{ID: 9, Status: "in_progress", StartedAt: &startedAt},
				Questions:  []repository.StartedQuestion{{QuestionID: 1, AnswerID: 2, Type: "essay", Prompt: "Soal"}},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.StartAssignment(1, 1, true)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !startCalled {
		t.Error("Expected StartSubmission to be called to reuse the in-progress submission")
	}
	if result.SubmissionID != 9 {
		t.Errorf("Expected SubmissionID 9, got %d", result.SubmissionID)
	}
	if result.RemainingSeconds != 0 {
		t.Errorf("Expected remaining_seconds 0, got %d", result.RemainingSeconds)
	}
}

func TestStartAssignment_ExpiryCappedByDueAt(t *testing.T) {
	startedAt := time.Now()
	dueAt := startedAt.Add(30 * time.Minute)
	timeLimit := 120
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: dueAt, TimeLimitMinutes: &timeLimit}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			return &repository.StartedSubmission{
				Submission: model.Submission{ID: 1, Status: "in_progress", StartedAt: &startedAt},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.StartAssignment(1, 1, true)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !result.ExpiresAt.Equal(dueAt) {
		t.Errorf("Expected expires_at capped at due_at %v, got %v", dueAt, result.ExpiresAt)
	}
}

func TestStartAssignment_NoTimeLimitUsesDueAt(t *testing.T) {
	startedAt := time.Now()
	dueAt := startedAt.Add(24 * time.Hour)
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: dueAt}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			return &repository.StartedSubmission{
				Submission: model.Submission{ID: 1, Status: "in_progress", StartedAt: &startedAt},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.StartAssignment(1, 1, true)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !result.ExpiresAt.Equal(dueAt) {
		t.Errorf("Expected expires_at %v, got %v", dueAt, result.ExpiresAt)
	}
}

func TestStartAssignment_RepositoryAlreadySubmitted(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: time.Now().Add(time.Hour)}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			return nil, repository.ErrSubmissionAlreadySubmitted
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrAlreadySubmitted) {
		t.Errorf("Expected ErrAlreadySubmitted, got %v", err)
	}
}

func TestStartAssignment_SubmissionNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "published", ClassID: 1, DueAt: time.Now().Add(time.Hour)}, nil
		},
		startSubmissionFunc: func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.StartAssignment(1, 1, true)

	if !errors.Is(err, ErrSubmissionNotFound) {
		t.Errorf("Expected ErrSubmissionNotFound, got %v", err)
	}
}
