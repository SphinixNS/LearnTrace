package repository_test

import (
	"errors"
	"testing"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// TestAIExplanationRepository_Integration memastikan query penjelas kode
// (BE-26) mengambil tipe soal, bahasa, dan teks jawaban yang benar.
func TestAIExplanationRepository_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)

	language := "python"
	code := model.Question{
		AssignmentID: fixture.assignment.ID,
		OrderNo:      3,
		Type:         "code",
		Prompt:       "Buat fungsi tambah(a, b).",
		Language:     &language,
		Weight:       10,
	}
	mustCreate(t, db, &code)

	content := "def tambah(a, b):\n    return a + b"
	answer := model.Answer{SubmissionID: fixture.submitted.ID, QuestionID: code.ID, Content: &content}
	mustCreate(t, db, &answer)

	repo := repository.NewAIExplanationRepository(db)

	ctx, err := repo.FindAnswerExplanationContext(answer.ID)
	if err != nil {
		t.Fatalf("FindAnswerExplanationContext gagal: %v", err)
	}
	if ctx.AnswerID != answer.ID || ctx.SubmissionID != fixture.submitted.ID {
		t.Fatalf("identitas jawaban salah: %+v", ctx)
	}
	if ctx.AssignmentID != fixture.assignment.ID || ctx.QuestionID != code.ID {
		t.Fatalf("identitas soal/tugas salah: %+v", ctx)
	}
	if ctx.QuestionType != "code" {
		t.Fatalf("question_type = %q, ingin code", ctx.QuestionType)
	}
	if ctx.Prompt != "Buat fungsi tambah(a, b)." {
		t.Fatalf("prompt = %q", ctx.Prompt)
	}
	if ctx.Language == nil || *ctx.Language != "python" {
		t.Fatalf("language = %v, ingin python", ctx.Language)
	}
	if ctx.Content == nil || *ctx.Content != content {
		t.Fatalf("content = %v, ingin teks kode", ctx.Content)
	}

	if _, err := repo.FindAnswerExplanationContext(0); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("err = %v, ingin gorm.ErrRecordNotFound", err)
	}
}
