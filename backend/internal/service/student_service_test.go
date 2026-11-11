package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"backend/internal/dto"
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
	listStudentSubjectOptionsFunc      func(studentID int64) ([]repository.StudentSubjectOption, error)
	findAssignmentDetailForStudentFunc func(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error)
	getAssignmentAccessFunc            func(assignmentID int64) (*repository.AssignmentAccess, error)
	findSubmissionFunc                 func(assignmentID, studentID int64) (*model.Submission, error)
	startSubmissionFunc                func(assignmentID, studentID int64, now time.Time) (*repository.StartedSubmission, error)
	findStudentByUserIDOnlyFunc        func(userID int64) (*model.Student, error)
	findSubmissionByIDFunc             func(submissionID int64) (*model.Submission, error)
	submitSubmissionFunc               func(submissionID int64, now time.Time) (*repository.SubmittedSubmission, error)
	listSubmissionAnswersFunc          func(submissionID int64) ([]repository.SubmissionAnswerResult, error)
	appendActivityEventsFunc           func(studentID, submissionID int64, events []model.ActivityEvent) (*repository.ActivityEventBatchResult, error)
	findStudentSubmissionDetailFunc    func(submissionID int64) (*repository.StudentSubmissionContext, error)
	findAnswerContextFunc              func(answerID int64) (*repository.AnswerContext, error)
	updateAnswerContentFunc            func(studentID, answerID int64, content string, now time.Time) (bool, error)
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

func (m *mockStudentRepository) ListStudentSubjectOptions(studentID int64) ([]repository.StudentSubjectOption, error) {
	if m.listStudentSubjectOptionsFunc != nil {
		return m.listStudentSubjectOptionsFunc(studentID)
	}
	return []repository.StudentSubjectOption{}, nil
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

func (m *mockStudentRepository) FindStudentByUserIDOnly(userID int64) (*model.Student, error) {
	if m.findStudentByUserIDOnlyFunc != nil {
		return m.findStudentByUserIDOnlyFunc(userID)
	}
	return &model.Student{ID: 1}, nil
}

func (m *mockStudentRepository) FindSubmissionByID(submissionID int64) (*model.Submission, error) {
	if m.findSubmissionByIDFunc != nil {
		return m.findSubmissionByIDFunc(submissionID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockStudentRepository) SubmitSubmission(submissionID int64, now time.Time) (*repository.SubmittedSubmission, error) {
	if m.submitSubmissionFunc != nil {
		return m.submitSubmissionFunc(submissionID, now)
	}
	totalScore := 0.0
	return &repository.SubmittedSubmission{
		Submission: model.Submission{
			ID:          submissionID,
			Status:      "submitted",
			SubmittedAt: &now,
			TotalScore:  &totalScore,
		},
	}, nil
}

func (m *mockStudentRepository) ListSubmissionAnswers(submissionID int64) ([]repository.SubmissionAnswerResult, error) {
	if m.listSubmissionAnswersFunc != nil {
		return m.listSubmissionAnswersFunc(submissionID)
	}
	return []repository.SubmissionAnswerResult{}, nil
}

func (m *mockStudentRepository) AppendActivityEvents(studentID, submissionID int64, events []model.ActivityEvent) (*repository.ActivityEventBatchResult, error) {
	if m.appendActivityEventsFunc != nil {
		return m.appendActivityEventsFunc(studentID, submissionID, events)
	}
	return &repository.ActivityEventBatchResult{}, nil
}

func (m *mockStudentRepository) FindStudentSubmissionDetail(submissionID int64) (*repository.StudentSubmissionContext, error) {
	if m.findStudentSubmissionDetailFunc != nil {
		return m.findStudentSubmissionDetailFunc(submissionID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockStudentRepository) FindAnswerContext(answerID int64) (*repository.AnswerContext, error) {
	if m.findAnswerContextFunc != nil {
		return m.findAnswerContextFunc(answerID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockStudentRepository) UpdateAnswerContent(studentID, answerID int64, content string, now time.Time) (bool, error) {
	if m.updateAnswerContentFunc != nil {
		return m.updateAnswerContentFunc(studentID, answerID, content, now)
	}
	return true, nil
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
				{ID: 1, Title: "Tugas 1", SubjectID: 7, AssignmentStatus: "closed", Status: "not_started", QuestionCount: 5},
				{ID: 2, Title: "Tugas 2", SubjectID: 8, AssignmentStatus: "published", Status: "in_progress", QuestionCount: 3},
			}, 2, nil
		},
		listStudentSubjectOptionsFunc: func(studentID int64) ([]repository.StudentSubjectOption, error) {
			return []repository.StudentSubjectOption{{ID: 7, Name: "Pemrograman Dasar"}}, nil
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
	if result.Items[0].SubjectID != 7 || result.Items[0].AssignmentStatus != "closed" {
		t.Errorf("Subject/assignment status must be present in list item: %+v", result.Items[0])
	}
	if len(result.SubjectOptions) != 1 || result.SubjectOptions[0].ID != 7 {
		t.Errorf("Subject options must be present in list response: %+v", result.SubjectOptions)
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

func TestGetAssignmentDetail_ClosedCanBeViewed(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDFunc: func(userID int64) (*model.Student, int64, error) {
			return &model.Student{ID: 1}, 1, nil
		},
		getAssignmentAccessFunc: func(assignmentID int64) (*repository.AssignmentAccess, error) {
			return &repository.AssignmentAccess{Status: "closed", ClassID: 1}, nil
		},
		findAssignmentDetailForStudentFunc: func(assignmentID, studentID int64) (*repository.StudentAssignmentDetail, error) {
			return &repository.StudentAssignmentDetail{ID: assignmentID, Status: "closed", Questions: []model.Question{}}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.GetAssignmentDetail(1, 1)

	if err != nil {
		t.Fatalf("Closed assignment should be viewable to a student in the assigned class, got %v", err)
	}
	if result.Status != "closed" {
		t.Errorf("Expected closed status, got %q", result.Status)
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

func float64Ptr(value float64) *float64 { return &value }

func TestSubmitSubmission_Success(t *testing.T) {
	submittedAt := time.Now()
	score := 40.0
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "in_progress"}, nil
		},
		submitSubmissionFunc: func(submissionID int64, now time.Time) (*repository.SubmittedSubmission, error) {
			return &repository.SubmittedSubmission{
				Submission: model.Submission{
					ID:          12,
					StudentID:   3,
					Status:      "submitted",
					SubmittedAt: &submittedAt,
					TotalScore:  &score,
				},
				AutoGradedCount: 2,
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.SubmitSubmission(1, 12)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.SubmissionID != 12 {
		t.Errorf("Expected SubmissionID 12, got %d", result.SubmissionID)
	}
	if result.Status != "submitted" {
		t.Errorf("Expected status submitted, got %s", result.Status)
	}
	if result.TotalScore != 40 {
		t.Errorf("Expected TotalScore 40, got %v", result.TotalScore)
	}
	if result.AutoGradedCount != 2 {
		t.Errorf("Expected AutoGradedCount 2, got %d", result.AutoGradedCount)
	}
	if !result.SubmittedAt.Equal(submittedAt) {
		t.Errorf("Expected SubmittedAt %v, got %v", submittedAt, result.SubmittedAt)
	}
}

func TestSubmitSubmission_StudentNotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrStudentProfileNotFound) {
		t.Errorf("Expected ErrStudentProfileNotFound, got %v", err)
	}
}

func TestSubmitSubmission_NotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrSubmissionNotFound) {
		t.Errorf("Expected ErrSubmissionNotFound, got %v", err)
	}
}

func TestSubmitSubmission_Forbidden(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 4, Status: "in_progress"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrSubmissionForbidden) {
		t.Errorf("Expected ErrSubmissionForbidden, got %v", err)
	}
}

func TestSubmitSubmission_AlreadySubmitted(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "submitted"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrAlreadySubmitted) {
		t.Errorf("Expected ErrAlreadySubmitted, got %v", err)
	}
}

func TestSubmitSubmission_Locked(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "graded"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrSubmissionLocked) {
		t.Errorf("Expected ErrSubmissionLocked, got %v", err)
	}
}

func TestSubmitSubmission_RepositoryAlreadySubmitted(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "in_progress"}, nil
		},
		submitSubmissionFunc: func(submissionID int64, now time.Time) (*repository.SubmittedSubmission, error) {
			return nil, repository.ErrSubmissionAlreadySubmitted
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrAlreadySubmitted) {
		t.Errorf("Expected ErrAlreadySubmitted, got %v", err)
	}
}

func TestSubmitSubmission_RepositoryLocked(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "in_progress"}, nil
		},
		submitSubmissionFunc: func(submissionID int64, now time.Time) (*repository.SubmittedSubmission, error) {
			return nil, repository.ErrSubmissionLocked
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.SubmitSubmission(1, 12)

	if !errors.Is(err, ErrSubmissionLocked) {
		t.Errorf("Expected ErrSubmissionLocked, got %v", err)
	}
}

func TestGetSubmissionResult_Success(t *testing.T) {
	gradedAt := time.Now()
	generalFeedback := "Kerja bagus"
	answerFeedback := "Tepat"
	content := "O(log n)"
	totalScore := 40.0
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{
				ID:              12,
				StudentID:       3,
				Status:          "graded",
				TotalScore:      &totalScore,
				GeneralFeedback: &generalFeedback,
				GradedAt:        &gradedAt,
			}, nil
		},
		listSubmissionAnswersFunc: func(submissionID int64) ([]repository.SubmissionAnswerResult, error) {
			return []repository.SubmissionAnswerResult{
				{
					QuestionID: 1,
					Prompt:     "Kompleksitas?",
					Type:       "short",
					Weight:     40,
					Content:    &content,
					Score:      float64Ptr(40),
					Feedback:   &answerFeedback,
					AutoGraded: true,
				},
			}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	result, err := svc.GetSubmissionResult(1, 12)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.SubmissionID != 12 {
		t.Errorf("Expected SubmissionID 12, got %d", result.SubmissionID)
	}
	if result.Status != "graded" {
		t.Errorf("Expected status graded, got %s", result.Status)
	}
	if result.TotalScore != 40 {
		t.Errorf("Expected TotalScore 40, got %v", result.TotalScore)
	}
	if result.GeneralFeedback == nil || *result.GeneralFeedback != generalFeedback {
		t.Errorf("Expected general feedback %q, got %v", generalFeedback, result.GeneralFeedback)
	}
	if result.GradedAt == nil || !result.GradedAt.Equal(gradedAt) {
		t.Errorf("Expected graded_at %v, got %v", gradedAt, result.GradedAt)
	}
	if len(result.Answers) != 1 {
		t.Fatalf("Expected 1 answer, got %d", len(result.Answers))
	}
	answer := result.Answers[0]
	if answer.QuestionID != 1 || answer.Score == nil || *answer.Score != 40 {
		t.Errorf("Unexpected answer: %+v", answer)
	}
	if !answer.AutoGraded {
		t.Error("Expected auto_graded true")
	}
}

func TestGetSubmissionResult_NotSubmitted(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 3, Status: "in_progress"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetSubmissionResult(1, 12)

	if !errors.Is(err, ErrNotSubmitted) {
		t.Errorf("Expected ErrNotSubmitted, got %v", err)
	}
}

func TestGetSubmissionResult_Forbidden(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return &model.Submission{ID: 12, StudentID: 4, Status: "submitted"}, nil
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetSubmissionResult(1, 12)

	if !errors.Is(err, ErrSubmissionForbidden) {
		t.Errorf("Expected ErrSubmissionForbidden, got %v", err)
	}
}

func TestGetSubmissionResult_NotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 3}, nil
		},
		findSubmissionByIDFunc: func(submissionID int64) (*model.Submission, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	svc := NewStudentService(mockRepo)
	_, err := svc.GetSubmissionResult(1, 12)

	if !errors.Is(err, ErrSubmissionNotFound) {
		t.Errorf("Expected ErrSubmissionNotFound, got %v", err)
	}
}

func TestAppendActivityEvents_Success(t *testing.T) {
	var gotStudentID, gotSubmissionID int64
	var gotEvents []model.ActivityEvent
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 7}, nil
		},
		appendActivityEventsFunc: func(studentID, submissionID int64, events []model.ActivityEvent) (*repository.ActivityEventBatchResult, error) {
			gotStudentID, gotSubmissionID = studentID, submissionID
			gotEvents = events
			return &repository.ActivityEventBatchResult{Accepted: 2, Skipped: 1, LastSeq: 3}, nil
		},
	}

	result, err := NewStudentService(mockRepo).AppendActivityEvents(21, 42, dto.ActivityEventBatchRequest{
		Events: []dto.ActivityEventInput{
			{Seq: 2, Type: "type", ClientOffsetMs: 100, Payload: json.RawMessage(`{"text":"a"}`)},
			{Seq: 3, Type: "focus", ClientOffsetMs: 200, Payload: json.RawMessage(`{}`)},
		},
	})
	if err != nil {
		t.Fatalf("AppendActivityEvents returned error: %v", err)
	}
	if gotStudentID != 7 || gotSubmissionID != 42 || len(gotEvents) != 2 {
		t.Fatalf("unexpected repository call: student=%d submission=%d events=%d", gotStudentID, gotSubmissionID, len(gotEvents))
	}
	if result.Accepted != 2 || result.Skipped != 1 || result.LastSeq != 3 {
		t.Errorf("unexpected response: %+v", result)
	}
}

func TestAppendActivityEvents_RejectsInvalidBatchesBeforeRepository(t *testing.T) {
	tooLargePayload := `{"text":"` + strings.Repeat("x", maxActivityPayloadSize) + `"}`
	tooManyEvents := make([]dto.ActivityEventInput, maxActivityBatchSize+1)
	for i := range tooManyEvents {
		tooManyEvents[i] = dto.ActivityEventInput{Seq: i + 1, Type: "focus", Payload: json.RawMessage(`{}`)}
	}

	tests := []struct {
		name   string
		events []dto.ActivityEventInput
		want   error
	}{
		{"empty", nil, ErrActivityBatchEmpty},
		{"batch too large", tooManyEvents, ErrActivityBatchTooLarge},
		{"zero sequence", []dto.ActivityEventInput{{Seq: 0, Type: "focus", Payload: json.RawMessage(`{}`)}}, ErrInvalidActivitySequence},
		{"non-increasing sequence", []dto.ActivityEventInput{
			{Seq: 2, Type: "focus", Payload: json.RawMessage(`{}`)},
			{Seq: 2, Type: "blur", Payload: json.RawMessage(`{}`)},
		}, ErrInvalidActivitySequence},
		{"unknown type", []dto.ActivityEventInput{{Seq: 1, Type: "made_up", Payload: json.RawMessage(`{}`)}}, ErrInvalidActivityType},
		{"negative offset", []dto.ActivityEventInput{{Seq: 1, Type: "focus", ClientOffsetMs: -1, Payload: json.RawMessage(`{}`)}}, ErrInvalidActivityOffset},
		{"invalid payload", []dto.ActivityEventInput{{Seq: 1, Type: "focus", Payload: json.RawMessage(`[]`)}}, ErrInvalidActivityPayload},
		{"payload too large", []dto.ActivityEventInput{{Seq: 1, Type: "type", Payload: json.RawMessage(tooLargePayload)}}, ErrActivityPayloadTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repositoryCalled := false
			mockRepo := &mockStudentRepository{
				appendActivityEventsFunc: func(int64, int64, []model.ActivityEvent) (*repository.ActivityEventBatchResult, error) {
					repositoryCalled = true
					return &repository.ActivityEventBatchResult{}, nil
				},
			}
			_, err := NewStudentService(mockRepo).AppendActivityEvents(1, 2, dto.ActivityEventBatchRequest{Events: tt.events})
			if !errors.Is(err, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, err)
			}
			if repositoryCalled {
				t.Error("repository must not be called for invalid batch")
			}
		})
	}
}

func TestAppendActivityEvents_MapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		repositoryErr error
		serviceErr    error
	}{
		{repository.ErrActivitySubmissionNotFound, ErrSubmissionNotFound},
		{repository.ErrActivitySubmissionForbidden, ErrSubmissionForbidden},
		{repository.ErrActivitySubmissionLocked, ErrSubmissionLocked},
		{repository.ErrActivitySubmissionNotStarted, ErrSubmissionNotStarted},
		{repository.ErrActivitySequenceInvalid, ErrInvalidActivitySequence},
		{repository.ErrActivityAnswerInvalid, ErrInvalidActivityAnswer},
	}
	for _, tt := range tests {
		mockRepo := &mockStudentRepository{
			appendActivityEventsFunc: func(int64, int64, []model.ActivityEvent) (*repository.ActivityEventBatchResult, error) {
				return nil, tt.repositoryErr
			},
		}
		_, err := NewStudentService(mockRepo).AppendActivityEvents(1, 2, dto.ActivityEventBatchRequest{
			Events: []dto.ActivityEventInput{{Seq: 1, Type: "focus", Payload: json.RawMessage(`{}`)}},
		})
		if !errors.Is(err, tt.serviceErr) {
			t.Errorf("repository error %v: expected %v, got %v", tt.repositoryErr, tt.serviceErr, err)
		}
	}
}

func TestGetWorkspace_Success(t *testing.T) {
	startedAt := time.Now().Add(-10 * time.Minute)
	timeLimit := 60
	content := "jawaban tersimpan"
	language := "sql"

	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 1}, nil
		},
		findStudentSubmissionDetailFunc: func(submissionID int64) (*repository.StudentSubmissionContext, error) {
			return &repository.StudentSubmissionContext{
				Submission: model.Submission{
					ID:           55,
					AssignmentID: 3,
					StudentID:    1,
					Status:       "in_progress",
					StartedAt:    &startedAt,
				},
				Title:            "Tugas 1",
				DueAt:            startedAt.Add(48 * time.Hour),
				TimeLimitMinutes: &timeLimit,
				Questions: []repository.StudentSubmissionQuestion{
					{QuestionID: 7, AnswerID: 70, Type: "essay", Prompt: "Soal 1", Weight: 40, Content: &content},
					{QuestionID: 8, AnswerID: 71, Type: "code", Prompt: "Soal 2", Language: &language, Weight: 60},
				},
			}, nil
		},
	}

	result, err := NewStudentService(mockRepo).GetWorkspace(9, 55)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result.SubmissionID != 55 || result.AssignmentID != 3 || result.Title != "Tugas 1" {
		t.Errorf("Data workspace tidak sesuai: %+v", result)
	}
	if len(result.Questions) != 2 {
		t.Fatalf("Expected 2 questions, got %d", len(result.Questions))
	}
	if result.Questions[0].AnswerID != 70 || result.Questions[0].Content == nil || *result.Questions[0].Content != content {
		t.Errorf("Jawaban tersimpan tidak ikut dimuat: %+v", result.Questions[0])
	}
	// Sisa waktu dihitung server: 60 menit dikurangi 10 menit berjalan.
	if result.RemainingSeconds < 2900 || result.RemainingSeconds > 3000 {
		t.Errorf("Expected remaining_seconds around 3000, got %d", result.RemainingSeconds)
	}
}

func TestGetWorkspace_ForbiddenForOtherStudent(t *testing.T) {
	startedAt := time.Now()
	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 2}, nil
		},
		findStudentSubmissionDetailFunc: func(submissionID int64) (*repository.StudentSubmissionContext, error) {
			return &repository.StudentSubmissionContext{
				Submission: model.Submission{ID: 55, StudentID: 1, Status: "in_progress", StartedAt: &startedAt},
				DueAt:      startedAt.Add(time.Hour),
			}, nil
		},
	}

	_, err := NewStudentService(mockRepo).GetWorkspace(9, 55)
	if !errors.Is(err, ErrSubmissionForbidden) {
		t.Errorf("Expected ErrSubmissionForbidden, got %v", err)
	}
}

func TestGetWorkspace_NotFound(t *testing.T) {
	mockRepo := &mockStudentRepository{
		findStudentSubmissionDetailFunc: func(submissionID int64) (*repository.StudentSubmissionContext, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}

	_, err := NewStudentService(mockRepo).GetWorkspace(9, 404)
	if !errors.Is(err, ErrSubmissionNotFound) {
		t.Errorf("Expected ErrSubmissionNotFound, got %v", err)
	}
}

func TestSaveAnswer_Success(t *testing.T) {
	startedAt := time.Now().Add(-5 * time.Minute)
	content := "jawaban 😀"
	var savedStudentID, savedAnswerID int64
	var saved string
	var savedNow time.Time

	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 1}, nil
		},
		findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
			return &repository.AnswerContext{
				AnswerID:     answerID,
				SubmissionID: 55,
				StudentID:    1,
				Status:       "in_progress",
				StartedAt:    &startedAt,
				SubmissionAt: startedAt,
				DueAt:        startedAt.Add(24 * time.Hour),
			}, nil
		},
		updateAnswerContentFunc: func(studentID, answerID int64, value string, now time.Time) (bool, error) {
			savedStudentID, savedAnswerID, saved, savedNow = studentID, answerID, value, now
			return true, nil
		},
	}

	result, err := NewStudentService(mockRepo).SaveAnswer(9, 70, &content)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if savedStudentID != 1 || savedAnswerID != 70 {
		t.Errorf("Atomic update harus memakai pemilik dan jawaban yang benar, got studentID=%d answerID=%d", savedStudentID, savedAnswerID)
	}
	if savedNow.IsZero() {
		t.Errorf("Atomic update harus menerima waktu server")
	}
	if saved != content {
		t.Errorf("Content must be saved as-is, got %q", saved)
	}
	// "jawaban 😀" = 9 karakter (emoji dihitung satu).
	if result.AnswerID != 70 || result.Length != 9 {
		t.Errorf("Expected answer_id 70 dan length 9 karakter, got %+v", result)
	}
}

// TestSaveAnswer_RaceAfterPrecheck memastikan jalur ketika pemeriksaan awal
// lolos tetapi UPDATE atomik tidak mengubah baris apa pun (kondisi berubah di
// sela-cela). Pesan err harus dipetakan dari konteks terkini, bukan gagal senyap.
func TestSaveAnswer_RaceAfterPrecheck(t *testing.T) {
	startedAt := time.Now().Add(-5 * time.Minute)
	baseContext := &repository.AnswerContext{
		AnswerID:     70,
		SubmissionID: 55,
		StudentID:    1,
		Status:       "in_progress",
		StartedAt:    &startedAt,
		SubmissionAt: startedAt,
		DueAt:        startedAt.Add(24 * time.Hour),
	}

	tests := []struct {
		name      string
		latestCtx *repository.AnswerContext
		latestErr error
		want      error
	}{
		{
			name: "submit melaju di sela → terkunci",
			latestCtx: &repository.AnswerContext{
				AnswerID: 70, SubmissionID: 55, StudentID: 1, Status: "submitted",
				StartedAt: &startedAt, SubmissionAt: startedAt, DueAt: startedAt.Add(24 * time.Hour),
			},
			want: ErrSubmissionLocked,
		},
		{
			name: "submisi dihapus di sela → jawaban tidak ada",
			latestCtx: &repository.AnswerContext{
				AnswerID: 70, SubmissionID: 55, StudentID: 1, Status: "in_progress",
				StartedAt: &startedAt, SubmissionAt: startedAt, DueAt: startedAt.Add(24 * time.Hour),
			},
			latestErr: gorm.ErrRecordNotFound,
			want:      ErrAnswerNotFound,
		},
		{
			name: "waktu habis di sela → waktu habis",
			latestCtx: func() *repository.AnswerContext {
				oldStart := time.Now().Add(-2 * time.Hour)
				timeLimit := 30
				return &repository.AnswerContext{
					AnswerID: 70, SubmissionID: 55, StudentID: 1, Status: "in_progress",
					StartedAt: &oldStart, SubmissionAt: oldStart,
					TimeLimitMinutes: &timeLimit, DueAt: time.Now().Add(24 * time.Hour),
				}
			}(),
			want: ErrTimeExpired,
		},
		{
			name: "pemilik berubah di sela → dilarang",
			latestCtx: &repository.AnswerContext{
				AnswerID: 70, SubmissionID: 55, StudentID: 2, Status: "in_progress",
				StartedAt: &startedAt, SubmissionAt: startedAt, DueAt: startedAt.Add(24 * time.Hour),
			},
			want: ErrSubmissionForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// findAnswerContext dengan ID jawaban yang sama menunjukkan status
			// awal (dipakai cek awal), lalu panggilan ulang menunjukkan konteks
			// terkini (dicari ketika UPDATE tidak mengubah apa pun).
			calls := 0
			mockRepo := &mockStudentRepository{
				findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
					return &model.Student{ID: 1}, nil
				},
				findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
					calls++
					if calls == 1 {
						return baseContext, nil
					}
					if tt.latestErr != nil {
						return nil, tt.latestErr
					}
					return tt.latestCtx, nil
				},
				updateAnswerContentFunc: func(studentID, answerID int64, value string, now time.Time) (bool, error) {
					return false, nil
				},
			}

			_, err := NewStudentService(mockRepo).SaveAnswer(9, 70, strPtr("x"))
			if !errors.Is(err, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, err)
			}
			if calls < 2 {
				t.Errorf("konteks harus dibaca ulang setelah UPDATE tidak berubah, total panggilan: %d", calls)
			}
		})
	}
}

func TestSaveAnswer_ValidationErrors(t *testing.T) {
	startedAt := time.Now().Add(-5 * time.Minute)
	validContext := &repository.AnswerContext{
		AnswerID:     70,
		SubmissionID: 55,
		StudentID:    1,
		Status:       "in_progress",
		StartedAt:    &startedAt,
		SubmissionAt: startedAt,
		DueAt:        startedAt.Add(24 * time.Hour),
	}

	tests := []struct {
		name    string
		content *string
		ctx     *repository.AnswerContext
		ctxErr  error
		want    error
	}{
		{
			name:    "content tidak dikirim",
			content: nil,
			want:    ErrAnswerContentAbsent,
		},
		{
			name:    "jawaban tidak ditemukan",
			content: strPtr("x"),
			ctxErr:  gorm.ErrRecordNotFound,
			want:    ErrAnswerNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mockStudentRepository{
				findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
					return &model.Student{ID: 1}, nil
				},
				findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
					if tt.ctxErr != nil {
						return nil, tt.ctxErr
					}
					return tt.ctx, nil
				},
			}
			_, err := NewStudentService(mockRepo).SaveAnswer(9, 70, tt.content)
			if !errors.Is(err, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, err)
			}
		})
	}

	t.Run("konten melebihi 100.000 karakter", func(t *testing.T) {
		tooLarge := strings.Repeat("a", 100001)
		_, err := NewStudentService(&mockStudentRepository{}).SaveAnswer(9, 70, &tooLarge)
		if !errors.Is(err, ErrContentTooLarge) {
			t.Errorf("expected ErrContentTooLarge, got %v", err)
		}
	})

	t.Run("jawaban milik siswa lain", func(t *testing.T) {
		ctx := *validContext
		ctx.StudentID = 2
		mockRepo := &mockStudentRepository{
			findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
				return &model.Student{ID: 1}, nil
			},
			findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
				return &ctx, nil
			},
		}
		_, err := NewStudentService(mockRepo).SaveAnswer(9, 70, strPtr("x"))
		if !errors.Is(err, ErrSubmissionForbidden) {
			t.Errorf("expected ErrSubmissionForbidden, got %v", err)
		}
	})

	t.Run("pengerjaan sudah dikumpulkan", func(t *testing.T) {
		ctx := *validContext
		ctx.Status = "submitted"
		mockRepo := &mockStudentRepository{
			findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
				return &model.Student{ID: 1}, nil
			},
			findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
				return &ctx, nil
			},
		}
		_, err := NewStudentService(mockRepo).SaveAnswer(9, 70, strPtr("x"))
		if !errors.Is(err, ErrSubmissionLocked) {
			t.Errorf("expected ErrSubmissionLocked, got %v", err)
		}
	})

	t.Run("waktu pengerjaan sudah habis", func(t *testing.T) {
		oldStart := time.Now().Add(-2 * time.Hour)
		timeLimit := 30
		ctx := *validContext
		ctx.StartedAt = &oldStart
		ctx.TimeLimitMinutes = &timeLimit
		ctx.DueAt = time.Now().Add(24 * time.Hour)
		mockRepo := &mockStudentRepository{
			findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
				return &model.Student{ID: 1}, nil
			},
			findAnswerContextFunc: func(answerID int64) (*repository.AnswerContext, error) {
				return &ctx, nil
			},
		}
		_, err := NewStudentService(mockRepo).SaveAnswer(9, 70, strPtr("x"))
		if !errors.Is(err, ErrTimeExpired) {
			t.Errorf("expected ErrTimeExpired, got %v", err)
		}
	})
}

func TestGetSubmissionDetail_NoAnswerKeyLeak(t *testing.T) {
	startedAt := time.Now().Add(-time.Hour)
	submittedAt := time.Now()
	score := 80.0
	content := "jawaban siswa"
	feedback := "bagus"

	mockRepo := &mockStudentRepository{
		findStudentByUserIDOnlyFunc: func(userID int64) (*model.Student, error) {
			return &model.Student{ID: 1}, nil
		},
		findStudentSubmissionDetailFunc: func(submissionID int64) (*repository.StudentSubmissionContext, error) {
			return &repository.StudentSubmissionContext{
				Submission: model.Submission{
					ID:           55,
					AssignmentID: 3,
					StudentID:    1,
					Status:       "submitted",
					StartedAt:    &startedAt,
					SubmittedAt:  &submittedAt,
					TotalScore:   &score,
				},
				Title: "Tugas 1",
				DueAt: startedAt.Add(24 * time.Hour),
				Questions: []repository.StudentSubmissionQuestion{
					{QuestionID: 7, AnswerID: 70, OrderNo: 1, Type: "short", Prompt: "Soal", Weight: 100, Content: &content, Score: &score, Feedback: &feedback, AutoGraded: true},
				},
			}, nil
		},
	}

	result, err := NewStudentService(mockRepo).GetSubmissionDetail(9, 55)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(result.Answers) != 1 || result.Answers[0].Score == nil || *result.Answers[0].Score != 80 {
		t.Errorf("Data jawaban tidak sesuai: %+v", result.Answers)
	}

	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("Gagal marshal respons: %v", err)
	}
	if strings.Contains(string(raw), "answer_key") || strings.Contains(string(raw), "alt_keywords") {
		t.Errorf("Respons tidak boleh memuat kunci jawaban: %s", raw)
	}
}

func strPtr(value string) *string {
	return &value
}
