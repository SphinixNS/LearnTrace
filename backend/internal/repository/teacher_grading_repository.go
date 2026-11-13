package repository

import (
	"errors"
	"math"
	"time"

	"backend/internal/grading"
	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GradeAnswerInput adalah nilai dan feedback yang diberikan guru untuk satu jawaban.
type GradeAnswerInput struct {
	AnswerID int64
	Score    float64
	Feedback *string
}

// GradedAnswer adalah nilai jawaban yang disimpan.
type GradedAnswer struct {
	AnswerID   int64
	Score      float64
	Feedback   *string
	AutoGraded bool
}

// GradeSubmissionResult adalah hasil penyimpanan penilaian guru.
type GradeSubmissionResult struct {
	SubmissionID int64
	TotalScore   float64
	GradedAt     time.Time
	Answers      []GradedAnswer
}

// AutoGradeSubmissionResult adalah hasil penilaian otomatis jawaban singkat.
type AutoGradeSubmissionResult struct {
	UpdatedCount int
	Answers      []GradedAnswer
}

// GradeSubmission menyimpan nilai manual guru untuk jawaban yang dikirim.
// Penilaian parsial pun langsung menandai status `graded`, sehingga POST
// auto-grade setelahnya akan ditolak 409 SUBMISSION_ALREADY_GRADED —
// jalankan auto-grade dulu sebelum menyimpan nilai manual.
func (r *gormTeacherRepository) GradeSubmission(teacherID, submissionID int64, inputs []GradeAnswerInput, generalFeedback *string, now time.Time) (*GradeSubmissionResult, error) {
	result := &GradeSubmissionResult{SubmissionID: submissionID, GradedAt: now, Answers: make([]GradedAnswer, 0, len(inputs))}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		submission, answers, err := lockSubmissionForTeacher(tx, teacherID, submissionID)
		if err != nil {
			return err
		}
		if submission.Status != "submitted" && submission.Status != "graded" {
			return ErrTeacherSubmissionNotSubmitted
		}

		answersByID := make(map[int64]int, len(answers))
		for i := range answers {
			answersByID[answers[i].ID] = i
		}
		for _, input := range inputs {
			answerIndex, exists := answersByID[input.AnswerID]
			if !exists {
				return ErrTeacherAnswerNotInSubmission
			}
			question := answers[answerIndex].Question
			score := input.Score
			score = math.Round(score*100) / 100
			if score > question.Weight {
				return ErrTeacherScoreExceedsWeight
			}

			answer := &answers[answerIndex]
			answer.Score = &score
			answer.AutoGraded = false
			answer.UpdatedAt = now
			// Feedback yang tidak dikirim tidak menghapus feedback lama;
			// mengirim string kosong tetap bisa menghapusnya.
			updates := map[string]interface{}{
				"score":       score,
				"auto_graded": false,
				"updated_at":  now,
			}
			if input.Feedback != nil {
				answer.Feedback = input.Feedback
				updates["feedback"] = input.Feedback
			}
			if err := tx.Model(answer).Updates(updates).Error; err != nil {
				return err
			}
			result.Answers = append(result.Answers, GradedAnswer{
				AnswerID: input.AnswerID,
				Score:    score,
				Feedback: input.Feedback,
			})
		}

		totalScore := 0.0
		for _, answer := range answers {
			if answer.Score != nil {
				totalScore += *answer.Score
			}
		}
		// Pembulatan dua desimal supaya respons API sama dengan nilai yang
		// tersimpan di kolom DECIMAL, bukan 12.899999999999999 akibat float.
		totalScore = math.Round(totalScore*100) / 100
		updates := map[string]interface{}{
			"status":      "graded",
			"total_score": totalScore,
			"graded_at":   now,
			"graded_by":   teacherID,
			"updated_at":  now,
		}
		// general_feedback yang tidak dikirim tidak menghapus feedback lama.
		if generalFeedback != nil {
			updates["general_feedback"] = generalFeedback
		}
		if err := tx.Model(&submission).Updates(updates).Error; err != nil {
			return err
		}

		result.TotalScore = totalScore
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *gormTeacherRepository) AutoGradeSubmission(teacherID, submissionID int64, now time.Time) (*AutoGradeSubmissionResult, error) {
	result := &AutoGradeSubmissionResult{Answers: make([]GradedAnswer, 0)}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		submission, answers, err := lockSubmissionForTeacher(tx, teacherID, submissionID)
		if err != nil {
			return err
		}
		// Auto-grade hanya untuk pengerjaan yang belum dinilai. Setelah guru
		// menyimpan nilai, total_score resmi tidak boleh berubah tanpa aksi guru.
		if submission.Status == "graded" {
			return ErrTeacherSubmissionAlreadyGraded
		}
		if submission.Status != "submitted" {
			return ErrTeacherSubmissionNotSubmitted
		}

		for i := range answers {
			answer := &answers[i]
			if answer.Question.Type != "short" {
				continue
			}
			if answer.Score != nil && !answer.AutoGraded {
				continue
			}

			score, graded := grading.ShortAnswerScore(
				answer.Question.Weight,
				answer.Question.AnswerKey,
				answer.Question.AltKeywords,
				answer.Content,
			)
			if !graded {
				continue
			}

			answer.Score = &score
			answer.AutoGraded = true
			answer.UpdatedAt = now
			if err := tx.Model(answer).Updates(map[string]interface{}{
				"score":       score,
				"auto_graded": true,
				"updated_at":  now,
			}).Error; err != nil {
				return err
			}
			result.Answers = append(result.Answers, GradedAnswer{
				AnswerID:   answer.ID,
				Score:      score,
				AutoGraded: true,
			})
		}

		totalScore := 0.0
		for _, answer := range answers {
			if answer.Score != nil {
				totalScore += *answer.Score
			}
		}
		// Pembulatan dua desimal supaya total resmi sama dengan nilai yang
		// tersimpan di kolom DECIMAL.
		totalScore = math.Round(totalScore*100) / 100
		if err := tx.Model(&submission).Updates(map[string]interface{}{
			"total_score": totalScore,
			"updated_at":  now,
		}).Error; err != nil {
			return err
		}
		result.UpdatedCount = len(result.Answers)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func lockSubmissionForTeacher(tx *gorm.DB, teacherID, submissionID int64) (*model.Submission, []model.Answer, error) {
	var submission model.Submission
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&submission, submissionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrTeacherSubmissionNotFound
		}
		return nil, nil, err
	}

	var ownershipCount int64
	if err := tx.Table("`Assignment` AS a").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Where("a.id = ? AND cs.teacher_id = ?", submission.AssignmentID, teacherID).
		Count(&ownershipCount).Error; err != nil {
		return nil, nil, err
	}
	if ownershipCount == 0 {
		return nil, nil, ErrTeacherSubmissionForbidden
	}

	var answers []model.Answer
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("Question").
		Where("submission_id = ?", submissionID).
		Order("id ASC").
		Find(&answers).Error; err != nil {
		return nil, nil, err
	}
	return &submission, answers, nil
}

// ListShortAnswerKeys mengembalikan kunci jawaban soal short satu pengerjaan
// (BE-25): question_id -> answer_key. Dipakai payload saran nilai AI supaya AI
// tahu jawaban benar untuk soal short yang belum dinilai otomatis. Map kosong
// berarti pengerjaan tidak punya soal short berkunci jawaban.
func (r *gormTeacherRepository) ListShortAnswerKeys(submissionID int64) (map[int64]string, error) {
	var rows []struct {
		QuestionID int64
		AnswerKey  *string
	}
	err := r.db.Table("`Answer` AS an").
		Select("an.question_id, q.answer_key").
		Joins("JOIN `Question` AS q ON q.id = an.question_id").
		Where("an.submission_id = ? AND q.type = 'short' AND q.answer_key IS NOT NULL", submissionID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	keys := make(map[int64]string, len(rows))
	for _, row := range rows {
		if row.AnswerKey != nil {
			keys[row.QuestionID] = *row.AnswerKey
		}
	}
	return keys, nil
}
