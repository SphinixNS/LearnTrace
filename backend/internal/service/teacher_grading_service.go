package service

import (
	"errors"
	"math"

	"backend/internal/dto"
	"backend/internal/repository"
)

func (s *teacherService) GradeSubmission(userID, submissionID int64, request dto.GradeSubmissionRequest) (*dto.GradeSubmissionResponse, error) {
	if submissionID < 1 {
		return nil, ErrSubmissionNotFound
	}
	if len(request.Answers) == 0 {
		return nil, ErrGradeAnswersRequired
	}

	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	inputs := make([]repository.GradeAnswerInput, len(request.Answers))
	seen := make(map[int64]struct{}, len(request.Answers))
	for i, answer := range request.Answers {
		if answer.AnswerID < 1 {
			return nil, ErrAnswerNotInSubmission
		}
		if _, exists := seen[answer.AnswerID]; exists {
			return nil, ErrDuplicateAnswer
		}
		seen[answer.AnswerID] = struct{}{}
		if answer.Score == nil || math.IsNaN(*answer.Score) || math.IsInf(*answer.Score, 0) || *answer.Score < 0 {
			return nil, ErrInvalidScore
		}
		inputs[i] = repository.GradeAnswerInput{
			AnswerID: answer.AnswerID,
			Score:    *answer.Score,
			Feedback: answer.Feedback,
		}
	}

	result, err := s.repo.GradeSubmission(teacher.ID, submissionID, inputs, request.GeneralFeedback, s.now())
	if err != nil {
		return nil, mapTeacherGradingError(err)
	}

	answers := make([]dto.GradedSubmissionAnswer, len(result.Answers))
	for i, answer := range result.Answers {
		answers[i] = dto.GradedSubmissionAnswer{
			AnswerID:   answer.AnswerID,
			Score:      answer.Score,
			Feedback:   answer.Feedback,
			AutoGraded: answer.AutoGraded,
		}
	}
	return &dto.GradeSubmissionResponse{
		SubmissionID: result.SubmissionID,
		TotalScore:   result.TotalScore,
		GradedAt:     result.GradedAt,
		Answers:      answers,
	}, nil
}

func (s *teacherService) AutoGradeSubmission(userID, submissionID int64) (*dto.AutoGradeSubmissionResponse, error) {
	if submissionID < 1 {
		return nil, ErrSubmissionNotFound
	}

	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	result, err := s.repo.AutoGradeSubmission(teacher.ID, submissionID, s.now())
	if err != nil {
		return nil, mapTeacherGradingError(err)
	}
	answers := make([]dto.GradedSubmissionAnswer, len(result.Answers))
	for i, answer := range result.Answers {
		answers[i] = dto.GradedSubmissionAnswer{
			AnswerID:   answer.AnswerID,
			Score:      answer.Score,
			Feedback:   answer.Feedback,
			AutoGraded: answer.AutoGraded,
		}
	}
	return &dto.AutoGradeSubmissionResponse{
		UpdatedCount: result.UpdatedCount,
		Answers:      answers,
	}, nil
}

func mapTeacherGradingError(err error) error {
	switch {
	case errors.Is(err, repository.ErrTeacherSubmissionNotFound):
		return ErrSubmissionNotFound
	case errors.Is(err, repository.ErrTeacherSubmissionForbidden):
		return ErrTeacherSubmissionForbidden
	case errors.Is(err, repository.ErrTeacherSubmissionNotSubmitted):
		return ErrSubmissionNotSubmitted
	case errors.Is(err, repository.ErrTeacherSubmissionAlreadyGraded):
		return ErrSubmissionAlreadyGraded
	case errors.Is(err, repository.ErrTeacherAnswerNotInSubmission):
		return ErrAnswerNotInSubmission
	case errors.Is(err, repository.ErrTeacherInvalidScore):
		return ErrInvalidScore
	case errors.Is(err, repository.ErrTeacherScoreExceedsWeight):
		return ErrScoreExceedsWeight
	default:
		return err
	}
}
