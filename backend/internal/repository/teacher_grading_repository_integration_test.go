package repository_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

func TestGradeSubmission_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)

	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]
	shortAnswer := answers[fixture.questions[1].ID]
	essayScore := 55.0
	shortScore := 32.0
	essayFeedback := "Penjelasan cukup lengkap."
	generalFeedback := "Lanjutkan."
	gradedAt := time.Now().UTC().Truncate(time.Millisecond)

	result, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: essayScore, Feedback: &essayFeedback},
		{AnswerID: shortAnswer.ID, Score: shortScore},
	}, &generalFeedback, gradedAt)
	if err != nil {
		t.Fatalf("GradeSubmission gagal: %v", err)
	}
	if result.TotalScore != 87 || len(result.Answers) != 2 || !result.GradedAt.Equal(gradedAt) {
		t.Fatalf("hasil nilai tidak sesuai: %+v", result)
	}

	var submission model.Submission
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.Status != "graded" || submission.GradedBy == nil || *submission.GradedBy != fixture.teacher.ID ||
		submission.GradedAt == nil || !submission.GradedAt.Equal(gradedAt) ||
		submission.TotalScore == nil || *submission.TotalScore != 87 ||
		submission.GeneralFeedback == nil || *submission.GeneralFeedback != generalFeedback {
		t.Fatalf("submission belum tersimpan sesuai penilaian: %+v", submission)
	}

	var savedEssay model.Answer
	if err := db.First(&savedEssay, essayAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban: %v", err)
	}
	if savedEssay.Score == nil || *savedEssay.Score != essayScore || savedEssay.AutoGraded ||
		savedEssay.Feedback == nil || *savedEssay.Feedback != essayFeedback {
		t.Fatalf("nilai manual jawaban tidak sesuai: %+v", savedEssay)
	}

	_, err = repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 61},
	}, nil, gradedAt.Add(time.Minute))
	if !errors.Is(err, repository.ErrTeacherScoreExceedsWeight) {
		t.Fatalf("nilai melebihi bobot harus ditolak, didapat: %v", err)
	}
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission setelah rollback: %v", err)
	}
	if submission.TotalScore == nil || *submission.TotalScore != 87 || submission.Status != "graded" {
		t.Fatalf("penilaian invalid tidak boleh mengubah data: %+v", submission)
	}
}

func TestGradeSubmission_RejectsUnownedAndUnsubmittedSubmissions(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)
	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]

	otherTeacher := createTeacher(t, db, "guru-grading-other@repo.test", "Guru Lain")
	_, err := repo.GradeSubmission(otherTeacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 10},
	}, nil, time.Now())
	if !errors.Is(err, repository.ErrTeacherSubmissionForbidden) {
		t.Fatalf("guru lain harus ditolak, didapat: %v", err)
	}

	_, err = repo.GradeSubmission(fixture.teacher.ID, fixture.inProgress.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 10},
	}, nil, time.Now())
	if !errors.Is(err, repository.ErrTeacherSubmissionNotSubmitted) {
		t.Fatalf("submission in_progress harus ditolak, didapat: %v", err)
	}
}

func TestAutoGradeSubmission_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)
	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	shortAnswer := answers[fixture.questions[1].ID]

	result, err := repo.AutoGradeSubmission(fixture.teacher.ID, fixture.submitted.ID, time.Now().UTC())
	if err != nil {
		t.Fatalf("AutoGradeSubmission gagal: %v", err)
	}
	if result.UpdatedCount != 1 || len(result.Answers) != 1 ||
		result.Answers[0].AnswerID != shortAnswer.ID || result.Answers[0].Score != 40 || !result.Answers[0].AutoGraded {
		t.Fatalf("jawaban short tidak dinilai sesuai answer_key: %+v", result)
	}

	var submission model.Submission
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.Status != "submitted" || submission.TotalScore == nil || *submission.TotalScore != 40 {
		t.Fatalf("auto-grade tidak boleh menandai seluruh submission sebagai graded: %+v", submission)
	}

	manualScore := 12.0
	if _, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: shortAnswer.ID, Score: manualScore},
	}, nil, time.Now().UTC()); err != nil {
		t.Fatalf("guru harus bisa menimpa nilai otomatis: %v", err)
	}
	result, err = repo.AutoGradeSubmission(fixture.teacher.ID, fixture.submitted.ID, time.Now().UTC())
	if err != nil {
		t.Fatalf("AutoGradeSubmission ulang gagal: %v", err)
	}
	if result.UpdatedCount != 0 {
		t.Errorf("auto-grade tidak boleh menimpa nilai manual, updated_count=%d", result.UpdatedCount)
	}
	var savedShort model.Answer
	if err := db.First(&savedShort, shortAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban short: %v", err)
	}
	if savedShort.Score == nil || *savedShort.Score != manualScore || savedShort.AutoGraded {
		t.Errorf("nilai manual harus tetap tersimpan: %+v", savedShort)
	}
}

func loadSubmissionAnswers(t *testing.T, db *gorm.DB, submissionID int64) map[int64]model.Answer {
	t.Helper()
	var answers []model.Answer
	if err := db.Where("submission_id = ?", submissionID).Find(&answers).Error; err != nil {
		t.Fatalf("gagal membaca jawaban submission: %v", err)
	}
	result := make(map[int64]model.Answer, len(answers))
	for _, answer := range answers {
		result[answer.QuestionID] = answer
	}
	return result
}
