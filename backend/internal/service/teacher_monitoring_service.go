package service

import (
	"errors"
	"strings"

	"backend/internal/analytics"
	"backend/internal/dto"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// validSubmissionStatuses adalah nilai yang boleh dipakai filter monitoring.
var validSubmissionStatuses = map[string]struct{}{
	"not_started": {},
	"in_progress": {},
	"submitted":   {},
	"graded":      {},
}

// ListAssignmentSubmissions mengembalikan tabel pengerjaan satu tugas beserta
// metrik indikator yang dihitung server dari ActivityEvent.
func (s *teacherService) ListAssignmentSubmissions(userID, assignmentID int64, statusFilter *string, search string, page, limit int) (*dto.TeacherSubmissionListResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if assignmentID < 1 {
		return nil, ErrAssignmentNotFound
	}

	// Tugas tidak ada dan tugas milik guru lain dibedakan agar pesan jelas.
	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	if statusFilter != nil && *statusFilter != "" {
		if _, ok := validSubmissionStatuses[*statusFilter]; !ok {
			return nil, ErrInvalidSubmissionStatusFilter
		}
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	rows, total, err := s.repo.ListAssignmentSubmissions(
		assignmentID,
		detail.ClassID,
		statusFilter,
		strings.TrimSpace(search),
		page,
		limit,
	)
	if err != nil {
		return nil, err
	}

	// Siswa yang belum mulai tidak punya SubmissionID, jadi tidak ikut
	// diminta metrik dan tetap tampil dengan nilai indikator nol.
	submissionIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.SubmissionID != nil {
			submissionIDs = append(submissionIDs, *row.SubmissionID)
		}
	}

	events, err := s.repo.ListSubmissionMetricEvents(submissionIDs)
	if err != nil {
		return nil, err
	}
	answerChars, err := s.repo.SumAnswerContentLengths(submissionIDs)
	if err != nil {
		return nil, err
	}

	pasteHigh := detail.Assignment.PasteHigh
	pasteMedium := detail.Assignment.PasteMedium

	items := make([]dto.TeacherSubmissionListItem, len(rows))
	for i, row := range rows {
		input := analytics.Input{PasteHigh: pasteHigh, PasteMedium: pasteMedium}
		if row.SubmissionID != nil {
			input.Events = events[*row.SubmissionID]
			input.AnswerChars = answerChars[*row.SubmissionID]
		}
		metric := analytics.Compute(input)

		items[i] = dto.TeacherSubmissionListItem{
			SubmissionID: row.SubmissionID,
			StudentID:    row.StudentID,
			StudentName:  row.StudentName,
			Status:       row.Status,
			StartedAt:    row.StartedAt,
			SubmittedAt:  row.SubmittedAt,
			TotalScore:   row.TotalScore,
			PasteRatio:   metric.PasteRatio,
			PasteCount:   metric.PasteCount,
			TypingCPM:    metric.TypingCPM,
			TabLeaves:    metric.TabLeaves,
			Level:        metric.Level,
			GradedAt:     row.GradedAt,
		}
	}

	return &dto.TeacherSubmissionListResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// GetSubmissionDetail mengembalikan satu pengerjaan lengkap dengan jawaban,
// metrik indikator, level, dan alasan level yang netral.
func (s *teacherService) GetSubmissionDetail(userID, submissionID int64) (*dto.TeacherSubmissionDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if submissionID < 1 {
		return nil, ErrSubmissionNotFound
	}

	row, err := s.repo.FindTeacherSubmission(submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		return nil, err
	}

	// Guru hanya boleh membuka pengerjaan pada tugas yang dia pegang.
	isOwner, err := s.repo.CheckAssignmentOwnership(row.AssignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrTeacherSubmissionForbidden
	}

	events, err := s.repo.ListSubmissionMetricEvents([]int64{submissionID})
	if err != nil {
		return nil, err
	}
	answerChars, err := s.repo.SumAnswerContentLengths([]int64{submissionID})
	if err != nil {
		return nil, err
	}

	result := analytics.Compute(analytics.Input{
		Events:      events[submissionID],
		AnswerChars: answerChars[submissionID],
		PasteHigh:   row.PasteHigh,
		PasteMedium: row.PasteMedium,
	})

	answers := make([]dto.TeacherSubmissionAnswer, len(row.Answers))
	for i, answer := range row.Answers {
		answers[i] = dto.TeacherSubmissionAnswer{
			AnswerID:   answer.AnswerID,
			QuestionID: answer.QuestionID,
			Prompt:     answer.Prompt,
			Type:       answer.Type,
			Weight:     answer.Weight,
			Content:    answer.Content,
			Score:      answer.Score,
			Feedback:   answer.Feedback,
			AutoGraded: answer.AutoGraded,
		}
	}

	return &dto.TeacherSubmissionDetailResponse{
		SubmissionID: row.SubmissionID,
		Student: dto.TeacherSubmissionStudent{
			ID:    row.StudentID,
			Name:  row.StudentName,
			Email: row.StudentEmail,
		},
		Assignment: dto.TeacherSubmissionAssignment{
			ID:          row.AssignmentID,
			Title:       row.AssignmentTitle,
			ClassName:   row.ClassName,
			SubjectName: row.SubjectName,
		},
		Status:          row.Status,
		StartedAt:       row.StartedAt,
		SubmittedAt:     row.SubmittedAt,
		TotalScore:      row.TotalScore,
		GeneralFeedback: row.GeneralFeedback,
		GradedAt:        row.GradedAt,
		Answers:         answers,
		Metrics: dto.TeacherSubmissionMetrics{
			PasteRatio:          result.PasteRatio,
			PasteCount:          result.PasteCount,
			PasteChars:          result.PasteChars,
			TypingCPM:           result.TypingCPM,
			DeleteRatio:         result.DeleteRatio,
			LongPauses:          result.LongPauses,
			TabLeaves:           result.TabLeaves,
			TabHiddenSeconds:    result.TabHiddenSeconds,
			TabLeaveBeforePaste: result.TabLeaveBeforePaste,
		},
		Level:       result.Level,
		LevelReason: result.LevelReason,
	}, nil
}
