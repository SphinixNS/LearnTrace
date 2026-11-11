package service

import (
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"backend/internal/dto"
	"backend/internal/model"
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

	// BE-13 errors
	ErrSubmissionForbidden = errors.New("pengerjaan milik siswa lain")
	ErrNotSubmitted        = errors.New("tugas belum dikumpulkan")
	ErrSubmissionLocked    = errors.New("pengerjaan sudah dinilai")

	// BE-14 errors
	ErrActivityBatchEmpty      = errors.New("events wajib berisi minimal satu aktivitas")
	ErrActivityBatchTooLarge   = errors.New("satu kiriman maksimal 200 aktivitas")
	ErrActivityPayloadTooLarge = errors.New("payload aktivitas maksimal 64 KB")
	ErrInvalidActivitySequence = errors.New("seq harus berupa angka positif dan naik")
	ErrInvalidActivityType     = errors.New("jenis aktivitas tidak dikenal")
	ErrInvalidActivityPayload  = errors.New("payload aktivitas harus berupa objek JSON valid")
	ErrInvalidActivityOffset   = errors.New("client_offset_ms tidak boleh negatif")
	ErrInvalidActivityAnswer   = errors.New("answer_id bukan milik pengerjaan")
	ErrSubmissionNotStarted    = errors.New("pengerjaan belum dimulai")

	// BE-12 errors
	ErrAnswerNotFound      = errors.New("jawaban tidak ditemukan")
	ErrTimeExpired         = errors.New("waktu pengerjaan sudah habis")
	ErrContentTooLarge     = errors.New("jawaban melebihi 100.000 karakter")
	ErrAnswerContentAbsent = errors.New("content wajib dikirim")
)

const (
	maxActivityBatchSize   = 200
	maxActivityPayloadSize = 64 * 1024
	maxAnswerContentLength = 100000
)

var validActivityTypes = map[string]struct{}{
	"type": {}, "delete": {}, "paste": {}, "drop": {},
	"blur": {}, "focus": {}, "tab_hidden": {}, "tab_visible": {},
	"session_start": {}, "submit": {}, "question_switch": {},
}

// StudentService melayani kebutuhan BE-10, BE-11, BE-13, dan BE-14 untuk siswa.
type StudentService interface {
	GetDashboard(userID int64) (*dto.StudentDashboardResponse, error)
	ListAssignments(userID int64, statusFilter *string, subjectIDFilter *int64, page, limit int) (*dto.StudentAssignmentListResponse, error)
	GetAssignmentDetail(userID, assignmentID int64) (*dto.StudentAssignmentDetailResponse, error)
	StartAssignment(userID, assignmentID int64, consent bool) (*dto.StartAssignmentResponse, error)
	SubmitSubmission(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error)
	GetSubmissionResult(userID, submissionID int64) (*dto.SubmissionResultResponse, error)
	AppendActivityEvents(userID, submissionID int64, request dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error)

	// BE-12: workspace, autosave jawaban, dan halaman baca-saja.
	GetWorkspace(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error)
	SaveAnswer(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error)
	GetSubmissionDetail(userID, submissionID int64) (*dto.StudentSubmissionDetailResponse, error)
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
	subjectOptions, err := s.repo.ListStudentSubjectOptions(student.ID)
	if err != nil {
		return nil, err
	}

	// Map ke DTO
	dtoItems := make([]dto.StudentAssignmentListItem, len(items))
	for i, item := range items {
		dtoItems[i] = dto.StudentAssignmentListItem{
			ID:               item.ID,
			Title:            item.Title,
			SubjectID:        item.SubjectID,
			SubjectName:      item.SubjectName,
			ClassName:        item.ClassName,
			DueAt:            item.DueAt,
			Status:           item.Status,
			AssignmentStatus: item.AssignmentStatus,
			QuestionCount:    item.QuestionCount,
			Score:            item.Score,
		}
	}

	dtoSubjects := make([]dto.StudentSubjectOption, len(subjectOptions))
	for i, subject := range subjectOptions {
		dtoSubjects[i] = dto.StudentSubjectOption{ID: subject.ID, Name: subject.Name}
	}

	return &dto.StudentAssignmentListResponse{
		Items:          dtoItems,
		SubjectOptions: dtoSubjects,
		Total:          total,
		Page:           page,
		Limit:          limit,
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

	// Draf tidak boleh dibuka siswa. Tugas tertutup tetap bisa dilihat agar
	// siswa memahami statusnya dan dapat membaca pengerjaan yang sudah ada.
	if access.Status != "published" && access.Status != "closed" {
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

func (s *studentService) SubmitSubmission(userID, submissionID int64) (*dto.SubmitSubmissionResponse, error) {
	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	submission, err := s.repo.FindSubmissionByID(submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	if submission.StudentID != student.ID {
		return nil, ErrSubmissionForbidden
	}

	switch submission.Status {
	case "submitted":
		return nil, ErrAlreadySubmitted
	case "graded":
		return nil, ErrSubmissionLocked
	}

	now := time.Now()
	submitted, err := s.repo.SubmitSubmission(submissionID, now)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrSubmissionAlreadySubmitted):
			return nil, ErrAlreadySubmitted
		case errors.Is(err, repository.ErrSubmissionLocked):
			return nil, ErrSubmissionLocked
		case errors.Is(err, gorm.ErrRecordNotFound):
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	submittedAt := now
	if submitted.Submission.SubmittedAt != nil {
		submittedAt = *submitted.Submission.SubmittedAt
	}
	totalScore := 0.0
	if submitted.Submission.TotalScore != nil {
		totalScore = *submitted.Submission.TotalScore
	}

	return &dto.SubmitSubmissionResponse{
		SubmissionID:    submitted.Submission.ID,
		Status:          submitted.Submission.Status,
		SubmittedAt:     submittedAt,
		TotalScore:      totalScore,
		AutoGradedCount: submitted.AutoGradedCount,
	}, nil
}

func (s *studentService) GetSubmissionResult(userID, submissionID int64) (*dto.SubmissionResultResponse, error) {
	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	submission, err := s.repo.FindSubmissionByID(submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	if submission.StudentID != student.ID {
		return nil, ErrSubmissionForbidden
	}

	if submission.Status != "submitted" && submission.Status != "graded" {
		return nil, ErrNotSubmitted
	}

	rows, err := s.repo.ListSubmissionAnswers(submissionID)
	if err != nil {
		return nil, err
	}

	answers := make([]dto.SubmissionResultAnswer, len(rows))
	for i, row := range rows {
		answers[i] = dto.SubmissionResultAnswer{
			QuestionID: row.QuestionID,
			Prompt:     row.Prompt,
			Type:       row.Type,
			Weight:     row.Weight,
			Content:    row.Content,
			Score:      row.Score,
			Feedback:   row.Feedback,
			AutoGraded: row.AutoGraded,
		}
	}

	totalScore := 0.0
	if submission.TotalScore != nil {
		totalScore = *submission.TotalScore
	}

	return &dto.SubmissionResultResponse{
		SubmissionID:    submission.ID,
		Status:          submission.Status,
		TotalScore:      totalScore,
		GeneralFeedback: submission.GeneralFeedback,
		GradedAt:        submission.GradedAt,
		Answers:         answers,
	}, nil
}

func (s *studentService) AppendActivityEvents(userID, submissionID int64, request dto.ActivityEventBatchRequest) (*dto.ActivityEventBatchResponse, error) {
	if len(request.Events) == 0 {
		return nil, ErrActivityBatchEmpty
	}
	if len(request.Events) > maxActivityBatchSize {
		return nil, ErrActivityBatchTooLarge
	}

	events := make([]model.ActivityEvent, len(request.Events))
	lastRequestSeq := 0
	for i, event := range request.Events {
		if event.Seq < 1 || event.Seq <= lastRequestSeq {
			return nil, ErrInvalidActivitySequence
		}
		lastRequestSeq = event.Seq
		if _, ok := validActivityTypes[event.Type]; !ok {
			return nil, ErrInvalidActivityType
		}
		if event.ClientOffsetMs < 0 {
			return nil, ErrInvalidActivityOffset
		}
		if event.AnswerID != nil && *event.AnswerID < 1 {
			return nil, ErrInvalidActivityAnswer
		}
		if len(event.Payload) > maxActivityPayloadSize {
			return nil, ErrActivityPayloadTooLarge
		}
		var payload map[string]json.RawMessage
		if !json.Valid(event.Payload) || json.Unmarshal(event.Payload, &payload) != nil || payload == nil {
			return nil, ErrInvalidActivityPayload
		}

		events[i] = model.ActivityEvent{
			Seq:            event.Seq,
			Type:           event.Type,
			AnswerID:       event.AnswerID,
			ClientOffsetMs: event.ClientOffsetMs,
			Payload:        event.Payload,
		}
	}

	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	result, err := s.repo.AppendActivityEvents(student.ID, submissionID, events)
	switch {
	case errors.Is(err, repository.ErrActivitySubmissionNotFound):
		return nil, ErrSubmissionNotFound
	case errors.Is(err, repository.ErrActivitySubmissionForbidden):
		return nil, ErrSubmissionForbidden
	case errors.Is(err, repository.ErrActivitySubmissionLocked):
		return nil, ErrSubmissionLocked
	case errors.Is(err, repository.ErrActivitySubmissionNotStarted):
		return nil, ErrSubmissionNotStarted
	case errors.Is(err, repository.ErrActivitySequenceInvalid):
		return nil, ErrInvalidActivitySequence
	case errors.Is(err, repository.ErrActivityAnswerInvalid):
		return nil, ErrInvalidActivityAnswer
	case err != nil:
		return nil, err
	}

	return &dto.ActivityEventBatchResponse{
		Accepted: result.Accepted,
		Skipped:  result.Skipped,
		LastSeq:  result.LastSeq,
	}, nil
}

// GetWorkspace mengembalikan soal dan jawaban tersimpan milik siswa supaya
// workspace bisa dimuat ulang setelah refresh atau berpindah perangkat.
func (s *studentService) GetWorkspace(userID, submissionID int64) (*dto.StudentWorkspaceResponse, error) {
	if submissionID < 1 {
		return nil, ErrSubmissionNotFound
	}

	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	ctx, err := s.repo.FindStudentSubmissionDetail(submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	// Siswa hanya boleh membuka pengerjaannya sendiri.
	if ctx.Submission.StudentID != student.ID {
		return nil, ErrSubmissionForbidden
	}

	now := time.Now()
	expiresAt := submissionExpiry(ctx.Submission.StartedAt, ctx.Submission.CreatedAt, ctx.TimeLimitMinutes, ctx.DueAt)

	questions := make([]dto.WorkspaceQuestion, len(ctx.Questions))
	for i, question := range ctx.Questions {
		questions[i] = dto.WorkspaceQuestion{
			QuestionID: question.QuestionID,
			AnswerID:   question.AnswerID,
			Type:       question.Type,
			Prompt:     question.Prompt,
			Language:   question.Language,
			Weight:     question.Weight,
			Content:    question.Content,
		}
	}

	return &dto.StudentWorkspaceResponse{
		SubmissionID:     ctx.Submission.ID,
		AssignmentID:     ctx.Submission.AssignmentID,
		Title:            ctx.Title,
		Status:           ctx.Submission.Status,
		StartedAt:        ctx.Submission.StartedAt,
		ExpiresAt:        expiresAt,
		RemainingSeconds: remainingSeconds(now, expiresAt),
		Questions:        questions,
	}, nil
}

// SaveAnswer menyimpan isi satu jawaban apa adanya. Penyimpanan hanya boleh
// saat pengerjaan in_progress dan waktu pengerjaan belum habis.
func (s *studentService) SaveAnswer(userID, answerID int64, content *string) (*dto.SaveAnswerResponse, error) {
	if content == nil {
		return nil, ErrAnswerContentAbsent
	}
	length := utf8.RuneCountInString(*content)
	if length > maxAnswerContentLength {
		return nil, ErrContentTooLarge
	}

	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	ctx, err := s.repo.FindAnswerContext(answerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAnswerNotFound
		}
		return nil, err
	}

	// Jawaban milik siswa lain ditolak lebih dulu, sebelum status pengerjaan.
	if ctx.StudentID != student.ID {
		return nil, ErrSubmissionForbidden
	}
	if ctx.Status != "in_progress" {
		return nil, ErrSubmissionLocked
	}

	now := time.Now()
	expiresAt := submissionExpiry(ctx.StartedAt, ctx.SubmissionAt, ctx.TimeLimitMinutes, ctx.DueAt)
	if !now.Before(expiresAt) {
		return nil, ErrTimeExpired
	}

	// Simpan dalam satu statement atomik: cek pemilik, status, dan sisa waktu
	// ikut berada di WHERE, sehingga submit yang bersamaan tidak bisa menjalankan
	// balik pemeriksaan di atas (TOCTOU).
	saved, err := s.repo.UpdateAnswerContent(student.ID, answerID, *content, now)
	if err != nil {
		return nil, err
	}
	if !saved {
		// Cek awal lolos tetapi UPDATE tidak mengubah satu baris pun: ada kondisi
		// yang berubah di sela. Baca ulang konteks (tanpa menulis) untuk memberi
		// pesan yang paling sesuai.
		latest, err := s.repo.FindAnswerContext(answerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrAnswerNotFound
			}
			return nil, err
		}
		if latest.StudentID != student.ID {
			return nil, ErrSubmissionForbidden
		}
		if latest.Status != "in_progress" {
			return nil, ErrSubmissionLocked
		}
		if !now.Before(submissionExpiry(latest.StartedAt, latest.SubmissionAt, latest.TimeLimitMinutes, latest.DueAt)) {
			return nil, ErrTimeExpired
		}
		return nil, ErrSubmissionLocked
	}

	return &dto.SaveAnswerResponse{
		AnswerID: answerID,
		SavedAt:  now,
		Length:   length,
	}, nil
}

// GetSubmissionDetail mengembalikan pengerjaan dan seluruh jawabannya untuk
// halaman baca-saja. Nilai dan feedback ikut dikirim, tetapi answer_key dan
// alt_keywords tidak pernah diambil dari database.
func (s *studentService) GetSubmissionDetail(userID, submissionID int64) (*dto.StudentSubmissionDetailResponse, error) {
	if submissionID < 1 {
		return nil, ErrSubmissionNotFound
	}

	student, err := s.repo.FindStudentByUserIDOnly(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentProfileNotFound
		}
		return nil, err
	}

	ctx, err := s.repo.FindStudentSubmissionDetail(submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	if ctx.Submission.StudentID != student.ID {
		return nil, ErrSubmissionForbidden
	}

	now := time.Now()
	expiresAt := submissionExpiry(ctx.Submission.StartedAt, ctx.Submission.CreatedAt, ctx.TimeLimitMinutes, ctx.DueAt)

	answers := make([]dto.StudentSubmissionAnswer, len(ctx.Questions))
	for i, question := range ctx.Questions {
		answers[i] = dto.StudentSubmissionAnswer{
			AnswerID:   question.AnswerID,
			QuestionID: question.QuestionID,
			OrderNo:    question.OrderNo,
			Type:       question.Type,
			Prompt:     question.Prompt,
			Language:   question.Language,
			Weight:     question.Weight,
			Content:    question.Content,
			Score:      question.Score,
			Feedback:   question.Feedback,
			AutoGraded: question.AutoGraded,
		}
	}

	return &dto.StudentSubmissionDetailResponse{
		SubmissionID:     ctx.Submission.ID,
		AssignmentID:     ctx.Submission.AssignmentID,
		Title:            ctx.Title,
		Status:           ctx.Submission.Status,
		StartedAt:        ctx.Submission.StartedAt,
		SubmittedAt:      ctx.Submission.SubmittedAt,
		ExpiresAt:        expiresAt,
		RemainingSeconds: remainingSeconds(now, expiresAt),
		TotalScore:       ctx.Submission.TotalScore,
		GeneralFeedback:  ctx.Submission.GeneralFeedback,
		GradedAt:         ctx.Submission.GradedAt,
		Answers:          answers,
	}, nil
}

// submissionExpiry menghitung batas akhir pengerjaan. Kalau started_at belum
// terisi, waktu pembuatan submission dipakai supaya hasilnya tetap masuk akal.
func submissionExpiry(startedAt *time.Time, fallback time.Time, timeLimitMinutes *int, dueAt time.Time) time.Time {
	start := fallback
	if startedAt != nil {
		start = *startedAt
	}
	return calculateExpiry(start, timeLimitMinutes, dueAt)
}

// remainingSeconds menghitung sisa waktu dari jam server, tidak pernah negatif.
func remainingSeconds(now, expiresAt time.Time) int64 {
	remaining := int64(expiresAt.Sub(now).Seconds())
	if remaining < 0 {
		return 0
	}
	return remaining
}
