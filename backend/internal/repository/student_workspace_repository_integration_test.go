package repository_test

import (
	"testing"
	"time"

	"backend/internal/repository"

	"gorm.io/gorm"
)

func TestFindStudentSubmissionDetail_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	ctx, err := repo.FindStudentSubmissionDetail(fixture.submitted.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	if ctx.Title != "Tugas Monitoring" || ctx.Submission.AssignmentID != fixture.assignment.ID {
		t.Errorf("identitas tugas tidak sesuai: %+v", ctx)
	}
	if ctx.Submission.StudentID != fixture.submitted.StudentID || ctx.Submission.Status != "submitted" {
		t.Errorf("identitas pengerjaan tidak sesuai: %+v", ctx.Submission)
	}
	if ctx.Submission.StartedAt == nil || ctx.Submission.SubmittedAt == nil {
		t.Errorf("waktu pengerjaan harus terisi: %+v", ctx.Submission)
	}
	if len(ctx.Questions) != 2 {
		t.Fatalf("expected 2 soal, got %d", len(ctx.Questions))
	}
	essay := ctx.Questions[0]
	if essay.OrderNo != 1 || essay.Type != "essay" || essay.Prompt != "Jelaskan array." || essay.Weight != 60 {
		t.Errorf("soal pertama tidak sesuai: %+v", essay)
	}
	if essay.AnswerID == 0 || essay.Content == nil || *essay.Content != "Array menyimpan elemen berurutan di memori." {
		t.Errorf("jawaban soal pertama tidak ikut termuat: %+v", essay)
	}
	short := ctx.Questions[1]
	if short.OrderNo != 2 || short.Type != "short" || short.Content == nil || *short.Content != "O(log n)" {
		t.Errorf("soal kedua tidak sesuai: %+v", short)
	}

	// Pengerjaan yang masih berjalan: soal tanpa baris Answer tetap muncul
	// dengan answer_id 0 dan content kosong.
	inProgress, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail in_progress gagal: %v", err)
	}
	if len(inProgress.Questions) != 2 {
		t.Fatalf("expected 2 soal, got %d", len(inProgress.Questions))
	}
	if inProgress.Questions[0].AnswerID == 0 || inProgress.Questions[0].Content == nil {
		t.Errorf("jawaban yang sudah tersimpan harus termuat: %+v", inProgress.Questions[0])
	}
	if inProgress.Questions[1].AnswerID != 0 || inProgress.Questions[1].Content != nil {
		t.Errorf("soal tanpa jawaban harus answer_id 0 dan content null: %+v", inProgress.Questions[1])
	}

	if _, err := repo.FindStudentSubmissionDetail(999999); err != gorm.ErrRecordNotFound {
		t.Fatalf("pengerjaan tidak ada harus gorm.ErrRecordNotFound, didapat %v", err)
	}
}

func TestFindAnswerContext_AndUpdateContent_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	ctx, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	answerID := ctx.Questions[0].AnswerID
	if answerID == 0 {
		t.Fatal("jawaban soal pertama harus ada")
	}

	answerCtx, err := repo.FindAnswerContext(answerID)
	if err != nil {
		t.Fatalf("FindAnswerContext gagal: %v", err)
	}
	if answerCtx.SubmissionID != fixture.inProgress.ID || answerCtx.StudentID != fixture.inProgress.StudentID {
		t.Errorf("pemilik jawaban tidak sesuai: %+v", answerCtx)
	}
	if answerCtx.Status != "in_progress" || answerCtx.StartedAt == nil {
		t.Errorf("status/waktu pengerjaan tidak sesuai: %+v", answerCtx)
	}
	if answerCtx.DueAt.IsZero() || answerCtx.SubmissionAt.IsZero() {
		t.Errorf("due_at dan waktu dibuat harus terisi: %+v", answerCtx)
	}

	newContent := "Jawaban yang sudah diperbarui tanpa dipotong. 😀"
	now := time.Now().Truncate(time.Millisecond)
	if err := repo.UpdateAnswerContent(answerID, newContent, now); err != nil {
		t.Fatalf("UpdateAnswerContent gagal: %v", err)
	}

	updated, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("memuat ulang workspace gagal: %v", err)
	}
	if updated.Questions[0].Content == nil || *updated.Questions[0].Content != newContent {
		t.Errorf("isi jawaban tidak tersimpan apa adanya: %+v", updated.Questions[0].Content)
	}

	if _, err := repo.FindAnswerContext(999999); err != gorm.ErrRecordNotFound {
		t.Fatalf("jawaban tidak ada harus gorm.ErrRecordNotFound, didapat %v", err)
	}
}
