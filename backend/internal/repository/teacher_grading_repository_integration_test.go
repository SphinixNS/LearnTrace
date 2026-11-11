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
	// Kolom graded_at bertipe DATETIME (tanpa pecahan detik), jadi waktu
	// harus dipotong sampai detik agar perbandingan setelah baca ulang cocok.
	gradedAt := time.Now().UTC().Truncate(time.Second)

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

func TestGradeSubmission_PartialKeepsUngradedAnswersAndFeedback(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)
	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]
	shortAnswer := answers[fixture.questions[1].ID]

	generalFeedback := "Fokus ke konsep dasar."
	gradedAt := time.Now().UTC().Truncate(time.Millisecond)
	result, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 50},
	}, &generalFeedback, gradedAt)
	if err != nil {
		t.Fatalf("GradeSubmission parsial gagal: %v", err)
	}
	// Jawaban short tidak dikirim, jadi tidak punya nilai dan dihitung 0.
	if result.TotalScore != 50 {
		t.Fatalf("total nilai parsial harus 50, didapat %v", result.TotalScore)
	}

	var savedShort model.Answer
	if err := db.First(&savedShort, shortAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban short: %v", err)
	}
	if savedShort.Score != nil {
		t.Fatalf("jawaban yang tidak dikirim tidak boleh berubah: %+v", savedShort)
	}

	var submission model.Submission
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.Status != "graded" || submission.TotalScore == nil || *submission.TotalScore != 50 ||
		submission.GeneralFeedback == nil || *submission.GeneralFeedback != generalFeedback {
		t.Fatalf("penilaian parsial tidak tersimpan sesuai: %+v", submission)
	}

	// Penilaian ulang tanpa general_feedback tidak boleh menghapus feedback lama.
	if _, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 45},
	}, nil, gradedAt.Add(time.Minute)); err != nil {
		t.Fatalf("penilaian ulang gagal: %v", err)
	}
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.GeneralFeedback == nil || *submission.GeneralFeedback != generalFeedback {
		t.Fatalf("general feedback lama harus dipertahankan: %+v", submission.GeneralFeedback)
	}
	if submission.TotalScore == nil || *submission.TotalScore != 45 {
		t.Fatalf("total nilai harus diperbarui: %+v", submission.TotalScore)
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
	// Setelah guru menyimpan penilaian, status menjadi graded dan auto-grade
	// tidak boleh lagi mengubah nilai resmi.
	_, err = repo.AutoGradeSubmission(fixture.teacher.ID, fixture.submitted.ID, time.Now().UTC())
	if !errors.Is(err, repository.ErrTeacherSubmissionAlreadyGraded) {
		t.Fatalf("auto-grade pada submission graded harus ditolak, didapat: %v", err)
	}
	var savedShort model.Answer
	if err := db.First(&savedShort, shortAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban short: %v", err)
	}
	if savedShort.Score == nil || *savedShort.Score != manualScore || savedShort.AutoGraded {
		t.Errorf("nilai manual harus tetap tersimpan: %+v", savedShort)
	}
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.Status != "graded" || submission.TotalScore == nil || *submission.TotalScore != manualScore {
		t.Fatalf("nilai resmi tidak boleh berubah setelah penilaian manual: %+v", submission)
	}
}

func TestGradeSubmission_RoundsTotalScore_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)
	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]
	shortAnswer := answers[fixture.questions[1].ID]
	gradedAt := time.Now().UTC().Truncate(time.Second)

	// 0.1 + 0.2 pada float menghasilkan 0.30000000000000004; total yang
	// dikembalikan API harus sudah dibulatkan ke 0.3 seperti kolom DECIMAL.
	result, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 0.1},
		{AnswerID: shortAnswer.ID, Score: 0.2},
	}, nil, gradedAt)
	if err != nil {
		t.Fatalf("GradeSubmission gagal: %v", err)
	}
	if result.TotalScore != 0.3 {
		t.Fatalf("total nilai harus dibulatkan ke 0.3, didapat %v", result.TotalScore)
	}

	var submission model.Submission
	if err := db.First(&submission, fixture.submitted.ID).Error; err != nil {
		t.Fatalf("gagal membaca submission: %v", err)
	}
	if submission.TotalScore == nil || *submission.TotalScore != 0.3 {
		t.Fatalf("total tersimpan harus 0.3: %+v", submission.TotalScore)
	}
}

func TestGradeSubmission_OmittedFeedbackKeepsExistingFeedback_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)
	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]
	essayFeedback := "Penjelasan cukup lengkap."
	gradedAt := time.Now().UTC().Truncate(time.Second)

	if _, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 50, Feedback: &essayFeedback},
	}, nil, gradedAt); err != nil {
		t.Fatalf("GradeSubmission gagal: %v", err)
	}

	// Penilaian ulang tanpa feedback tidak boleh menghapus feedback lama;
	// menghapusnya dilakukan dengan mengirim string kosong.
	if _, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 55},
	}, nil, gradedAt.Add(time.Minute)); err != nil {
		t.Fatalf("penilaian ulang gagal: %v", err)
	}

	var savedEssay model.Answer
	if err := db.First(&savedEssay, essayAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban: %v", err)
	}
	if savedEssay.Feedback == nil || *savedEssay.Feedback != essayFeedback {
		t.Fatalf("feedback lama harus dipertahankan saat feedback tidak dikirim: %+v", savedEssay.Feedback)
	}

	emptyFeedback := ""
	if _, err := repo.GradeSubmission(fixture.teacher.ID, fixture.submitted.ID, []repository.GradeAnswerInput{
		{AnswerID: essayAnswer.ID, Score: 55, Feedback: &emptyFeedback},
	}, nil, gradedAt.Add(2*time.Minute)); err != nil {
		t.Fatalf("penilaian ulang dengan feedback kosong gagal: %v", err)
	}
	if err := db.First(&savedEssay, essayAnswer.ID).Error; err != nil {
		t.Fatalf("gagal membaca jawaban: %v", err)
	}
	if savedEssay.Feedback == nil || *savedEssay.Feedback != "" {
		t.Fatalf("mengirim string kosong harus menghapus feedback: %+v", savedEssay.Feedback)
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
