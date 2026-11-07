package service

import (
	"errors"
	"time"

	"backend/internal/dto"
	"backend/internal/repository"

	"gorm.io/gorm"
)

var (
	// BE-10 errors
	ErrStudentProfileNotFound     = errors.New("profil siswa tidak ditemukan")
	ErrStudentHasNoClass          = errors.New("siswa belum terdaftar di kelas")
	ErrAssignmentNotFound         = errors.New("tugas tidak ditemukan")
	ErrAssignmentNotAccessible    = errors.New("tugas bukan untuk kelas anda")
	ErrAssignmentNotAvailable     = errors.New("tugas belum tersedia atau sudah ditutup")
	ErrInvalidStudentStatusFilter = errors.New("status filter tidak valid")

	// BE-11 errors
	ErrConsentRequired    = errors.New("persetujuan pencatatan wajib dicentang")
	ErrDeadlinePassed     = errors.New("tenggat tugas sudah lewat")
	ErrAlreadySubmitted   = errors.New("tugas sudah dikumpulkan")
	ErrSubmissionNotFound = errors.New("data pengerjaan tidak ditemukan")
)

// StudentService melayani kebutuhan BE-10 dan BE-11: dashboard, daftar tugas,
// detail tugas, dan memulai pengerjaan.
type StudentService interface {
	GetDashboard(userID int64) (*dto.StudentDashboardResponse, error)
	ListAssignments(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error)
	GetAssignmentDetail(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error)
	StartAssignment(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error)
}

type studentService struct {
	repo repository.StudentRepository
}

// NewStudentService membuat instance StudentService.
func NewStudentService(repo repository.StudentRepository) StudentService {
	return &studentService{repo: repo}
}

func (s *studentService) GetDashboard(userID int64) (*dto.StudentDashboardResponse, error) {
	// Ambil student dari user_id
	student, _, err := s.repo.FindStudentByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		if errors.Is(err, repository.ErrStudentHasNoClass) {
			return nil, ErrStudentHasNoClass
		}
		return nil, err
	}

	// Hitung jumlah tugas per status
	counts, err := s.repo.GetDashboardCounts(student.ID)
	if err != nil {
		return nil, err
	}

	// Ambil 5 deadline terdekat
	deadlines, err := s.repo.GetNearestDeadlines(student.ID, 5)
	if err != nil {
		return nil, err
	}

	// Map ke DTO
	nearestDeadlines := make([]dto.NearestDeadline, len(deadlines))
	for i, d := range deadlines {
		nearestDeadlines[i] = dto.NearestDeadline{
			AssignmentID: d.AssignmentID,
			Title:        d.Title,
			SubjectName:  d.SubjectName,
			DueAt:        d.DueAt,
		}
	}

	return &dto.StudentDashboardResponse{
		NotStartedCount:  counts.NotStarted,
		InProgressCount:  counts.InProgress,
		SubmittedCount:   counts.Submitted,
		GradedCount:      counts.Graded,
		NearestDeadlines: nearestDeadlines,
	}, nil
}

func (s *studentService) ListAssignments(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error) {
	// Validasi status filter
	if statusFilter != nil && *statusFilter != "" {
		validStatuses := map[string]bool{
			"not_started": true,
			"in_progress": true,
			"submitted":   true,
			"graded":      true,
			"closed":      true,
		}
		if !validStatuses[*statusFilter] {
			return nil, ErrInvalidStudentStatusFilter
		}
	}

	// Default pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Ambil student dari user_id
	student, _, err := s.repo.FindStudentByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		if errors.Is(err, repository.ErrStudentHasNoClass) {
			return nil, ErrStudentHasNoClass
		}
		return nil, err
	}

	// Ambil daftar tugas
	items, total, err := s.repo.ListAssignments(student.ID, statusFilter, subjectIDFilter, page, limit)
	if err != nil {
		return nil, err
	}

	// Map ke DTO
	dtoItems := make([]dto.StudentAssignmentListItem, len(items))
	for i, item := range items {
		dtoItems[i] = dto.StudentAssignmentListItem{
			ID:            item.ID,
			Title:         item.Title,
			SubjectName:   item.SubjectName,
			ClassName:     item.ClassName,
			DueAt:         item.DueAt,
			Status:        item.Status,
			QuestionCount: item.QuestionCount,
			Score:         item.Score,
		}
	}

	return &dto.StudentAssignmentListResponse{
		Items: dtoItems,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *studentService) GetAssignmentDetail(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error) {
	// Ambil student dari user_id beserta kelasnya.
	student, classID, err := s.repo.FindStudentByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		if errors.Is(err, repository.ErrStudentHasNoClass) {
			return nil, ErrStudentHasNoClass
		}
		return nil, err
	}

	access, err := s.repo.GetAssignmentAccess(assignmentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	if classID < 1 || access.ClassID != classID {
		return nil, ErrAssignmentNotAccessible
	}

	// Tugas draf dan yang sudah ditutup tidak bisa dibuka siswa.
	if access.Status != "published" {
		return nil, ErrAssignmentNotAvailable
	}

	// Ambil detail tugas
	detail, err := s.repo.FindAssignmentDetailForStudent(assignmentID, student.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	// Map questions ke DTO (TANPA answer_key dan alt_keywords)
	questions := make([]dto.StudentQuestionResponse, len(detail.Questions))
	for i, q := range detail.Questions {
		questions[i] = dto.StudentQuestionResponse{
			ID:       q.ID,
			OrderNo:  q.OrderNo,
			Type:     q.Type,
			Prompt:   q.Prompt,
			Language: q.Language,
			Weight:   q.Weight,
		}
	}

	// Recording notice sesuai requirement BE-10
	recordingNotice := "Semua aktivitas mengetik, menempel teks, dan berpindah tab akan dicatat untuk keperluan penilaian integritas akademik."

	return &dto.StudentAssignmentDetailResponse{
		ID:               detail.ID,
		Title:            detail.Title,
		Instructions:     detail.Instructions,
		DueAt:            detail.DueAt,
		TimeLimitMinutes: detail.TimeLimitMinutes,
		Status:           detail.Status,
		SubmissionStatus: detail.SubmissionStatus,
		SubmissionID:     detail.SubmissionID,
		ConsentAt:        detail.ConsentAt,
		RecordingNotice:  recordingNotice,
		Questions:        questions,
	}, nil
}

func (s *studentService) StartAssignment(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error) {
	if !consent {
		return nil, ErrConsentRequired
	}

	student, classID, err := s.repo.FindStudentByUserID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		if errors.Is(err, repository.ErrStudentHasNoClass) {
			return nil, ErrStudentHasNoClass
		}
		return nil, err
	}

	access, err := s.repo.GetAssignmentAccess(assignmentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	if classID < 1 || access.ClassID != classID {
		return nil, ErrAssignmentNotAccessible
	}

	// Submission yang sudah dikumpulkan tidak boleh dimulai ulang. Submission
	// in_progress dipakai ulang tanpa memeriksa status tugas atau tenggat lagi,
	// supaya siswa tetap bisa membuka pekerjaannya setelah waktu habis.
	reuse := false
	existing, err := s.repo.FindSubmissionByAssignmentStudent(assignmentID, student.ID)
	switch {
	case err == nil:
		switch existing.Status {
		case "submitted", "graded":
			return nil, ErrAlreadySubmitted
		case "in_progress":
			reuse = true
		}
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	}

	now := time.Now()

	if !reuse {
		if access.Status != "published" {
			return nil, ErrAssignmentNotAvailable
		}
		if !now.Before(access.DueAt) {
			return nil, ErrDeadlinePassed
		}
	}

	started, err := s.repo.StartSubmission(assignmentID, student.ID, now)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrSubmissionAlreadySubmitted):
			return nil, ErrAlreadySubmitted
		case errors.Is(err, gorm.ErrRecordNotFound):
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	startedAt := now
	if started.Submission.StartedAt != nil {
		startedAt = *started.Submission.StartedAt
	}
	expiresAt := calculateExpiry(startedAt, access.TimeLimitMinutes, access.DueAt)
	remainingSeconds := int64(expiresAt.Sub(now).Seconds())
	if remainingSeconds < 0 {
		remainingSeconds = 0
	}

	questions := make([]dto.StudentStartedQuestion, len(started.Questions))
	for i, question := range started.Questions {
		questions[i] = dto.StudentStartedQuestion{
			QuestionID: question.QuestionID,
			AnswerID:   question.AnswerID,
			Type:       question.Type,
			Prompt:     question.Prompt,
			Language:   question.Language,
			Weight:     question.Weight,
			Content:    question.Content,
		}
	}

	return &dto.StartAssignmentResponse{
		SubmissionID:     started.Submission.ID,
		Status:           started.Submission.Status,
		StartedAt:        startedAt,
		ExpiresAt:        expiresAt,
		RemainingSeconds: remainingSeconds,
		Questions:        questions,
	}, nil
}

// calculateExpiry menghitung batas akhir pengerjaan. Kalau tugas punya batas
// waktu, dipakai started_at + time_limit_minutes tetapi tidak boleh melewati
// due_at. Tanpa batas waktu, due_at yang dipakai.
func calculateExpiry(startedAt time.Time, timeLimitMinutes *int, dueAt time.Time) time.Time {
	expiresAt := dueAt
	if timeLimitMinutes != nil && *timeLimitMinutes > 0 {
		limitExpiry := startedAt.Add(time.Duration(*timeLimitMinutes) * time.Minute)
		if limitExpiry.Before(dueAt) {
			expiresAt = limitExpiry
		}
	}
	return expiresAt
}
