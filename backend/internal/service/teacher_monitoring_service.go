package service

import (
	"errors"
	"strings"
	"time"

	"backend/internal/analytics"
	"backend/internal/dto"
	"backend/internal/repository"

	"gorm.io/gorm"
)

const (
	// defaultReplayEventLimit membatasi satu halaman replay supaya payload
	// tidak membengkak pada sesi panjang. Sisa event diambil lewat after_seq.
	defaultReplayEventLimit = 5000
	maxReplayEventLimit     = 10000
)

var replayableQuestionTypes = map[string]struct{}{
	"essay": {},
	"code":  {},
	"query": {},
}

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
	row, err := s.findOwnedSubmission(userID, submissionID)
	if err != nil {
		return nil, err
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

func (s *teacherService) GetSubmissionReplay(userID, submissionID int64, answerID *int64, afterSeq, limit int) (*dto.TeacherSubmissionReplayResponse, error) {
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

	// Replay tidak butuh isi jawaban, jadi pakai metode ringkas yang tidak
	// memuat kolom content.
	row, err := s.repo.FindTeacherSubmissionForReplay(teacher.ID, submissionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSubmissionNotFound
		}
		if errors.Is(err, repository.ErrTeacherSubmissionForbidden) {
			return nil, ErrTeacherSubmissionForbidden
		}
		return nil, err
	}

	if afterSeq < 0 {
		return nil, ErrInvalidReplayCursor
	}
	if limit < 1 {
		limit = defaultReplayEventLimit
	}
	if limit > maxReplayEventLimit {
		limit = maxReplayEventLimit
	}

	answers := make([]dto.TeacherSubmissionReplayAnswer, 0, len(row.Answers))
	replayableAnswerIDs := make([]int64, 0, len(row.Answers))
	for _, answer := range row.Answers {
		if answerID != nil && answer.AnswerID != *answerID {
			continue
		}
		if _, ok := replayableQuestionTypes[answer.Type]; !ok {
			if answerID != nil {
				return nil, ErrReplayQuestionNotSupported
			}
			continue
		}

		answers = append(answers, dto.TeacherSubmissionReplayAnswer{
			AnswerID:   answer.AnswerID,
			QuestionID: answer.QuestionID,
			Type:       answer.Type,
		})
		replayableAnswerIDs = append(replayableAnswerIDs, answer.AnswerID)
	}
	if answerID != nil && len(answers) == 0 {
		return nil, ErrTeacherAnswerNotFound
	}

	// Event sesi (answer_id NULL) hanya ikut saat replay seluruh pengerjaan.
	eventRows, hasMore, err := s.repo.ListSubmissionReplayEvents(submissionID, replayableAnswerIDs, answerID == nil, afterSeq, limit)
	if err != nil {
		return nil, err
	}

	events := make([]dto.TeacherSubmissionReplayEvent, 0, len(eventRows))
	for _, event := range eventRows {
		events = append(events, dto.TeacherSubmissionReplayEvent{
			Seq:            event.Seq,
			Type:           event.Type,
			AnswerID:       event.AnswerID,
			ClientOffsetMs: event.ClientOffsetMs,
			Payload:        event.Payload,
			CreatedAt:      event.CreatedAt,
		})
	}

	return &dto.TeacherSubmissionReplayResponse{
		SubmissionID: row.SubmissionID,
		Answers:      answers,
		Events:       events,
		HasMore:      hasMore,
		// Seluruh soal tidak bisa diputar ulang (misal semuanya short);
		// frontend memakai tanda ini untuk menyembunyikan pemutar.
		ReplayUnavailable: answerID == nil && len(replayableAnswerIDs) == 0,
	}, nil
}

func (s *teacherService) GetSubmissionTimeline(userID, submissionID int64) (*dto.TeacherSubmissionTimelineResponse, error) {
	row, err := s.findOwnedSubmission(userID, submissionID)
	if err != nil {
		return nil, err
	}

	// Linimasa hanya butuh jenis event dan waktunya, bukan payload.
	events, err := s.repo.ListTimelineEvents(submissionID)
	if err != nil {
		return nil, err
	}
	items := make([]dto.TeacherSubmissionTimelineItem, 0, len(events)+1)
	hasSessionStart := false
	hasSubmit := false
	hiddenItemIndex := -1
	hiddenOffset := 0

	for _, event := range events {
		// created_at adalah waktu event diterima server, bukan waktu kejadian.
		// Waktu sebenarnya dihitung dari awal pengerjaan + offset klien supaya
		// event yang dikirim dalam satu batch tidak berdesakan.
		at := event.CreatedAt
		if row.StartedAt != nil {
			at = row.StartedAt.Add(time.Duration(event.ClientOffsetMs) * time.Millisecond)
		}
		item := dto.TeacherSubmissionTimelineItem{
			At:       at,
			Type:     event.Type,
			AnswerID: event.AnswerID,
		}
		switch event.Type {
		case "session_start":
			item.Label = "Pengerjaan dimulai"
			hasSessionStart = true
		case "question_switch":
			item.Label = "Berpindah soal"
		case "tab_hidden":
			item.Label = "Meninggalkan tab"
			if hiddenItemIndex == -1 {
				hiddenItemIndex = len(items)
				hiddenOffset = event.ClientOffsetMs
			}
		case "tab_visible":
			item.Label = "Kembali ke tab"
			if hiddenItemIndex >= 0 && event.ClientOffsetMs > hiddenOffset {
				items[hiddenItemIndex].DurationMs = event.ClientOffsetMs - hiddenOffset
			}
			hiddenItemIndex = -1
		case "blur":
			item.Label = "Jendela tidak fokus"
		case "focus":
			item.Label = "Fokus kembali"
		case "submit":
			item.Label = "Pengerjaan dikumpulkan"
			hasSubmit = true
		default:
			continue
		}
		items = append(items, item)
	}

	if !hasSessionStart && row.StartedAt != nil {
		items = append([]dto.TeacherSubmissionTimelineItem{{
			At:    *row.StartedAt,
			Type:  "session_start",
			Label: "Pengerjaan dimulai",
		}}, items...)
	}
	if !hasSubmit && row.SubmittedAt != nil {
		items = append(items, dto.TeacherSubmissionTimelineItem{
			At:    *row.SubmittedAt,
			Type:  "submit",
			Label: "Pengerjaan dikumpulkan",
		})
	}

	return &dto.TeacherSubmissionTimelineResponse{Items: items}, nil
}

func (s *teacherService) findOwnedSubmission(userID, submissionID int64) (*repository.TeacherSubmissionRow, error) {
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

	return row, nil
}
