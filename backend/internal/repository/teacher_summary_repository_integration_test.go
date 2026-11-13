package repository_test

import (
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// TestAnalysisSummaryRepository_Integration memastikan query pendukung
// ringkasan proses (BE-23): context jawaban, event per jawaban, panjang isi
// jawaban, dan upsert satu ringkasan per jawaban.
func TestAnalysisSummaryRepository_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewAnalysisSummaryRepository(db)

	answers := loadSubmissionAnswers(t, db, fixture.submitted.ID)
	essayAnswer := answers[fixture.questions[0].ID]

	// Event khusus jawaban essay; event fixture lain tanpa answer_id dan
	// tidak boleh ikut.
	essayID := essayAnswer.ID
	events := []model.ActivityEvent{
		{SubmissionID: fixture.submitted.ID, AnswerID: &essayID, Seq: 10, Type: "paste", ClientOffsetMs: 1000, Payload: []byte(`{"length":36}`)},
		{SubmissionID: fixture.submitted.ID, AnswerID: &essayID, Seq: 11, Type: "type", ClientOffsetMs: 2000, Payload: []byte(`{"length":5}`)},
	}
	for i := range events {
		mustCreate(t, db, &events[i])
	}

	t.Run("context jawaban", func(t *testing.T) {
		ctx, err := repo.FindAnswerSummaryContext(essayAnswer.ID)
		if err != nil {
			t.Fatalf("FindAnswerSummaryContext gagal: %v", err)
		}
		if ctx.AnswerID != essayAnswer.ID || ctx.SubmissionID != fixture.submitted.ID ||
			ctx.AssignmentID != fixture.assignment.ID || ctx.QuestionID != fixture.questions[0].ID ||
			ctx.QuestionType != "essay" || ctx.SubmissionStatus != "submitted" ||
			ctx.PasteHigh != 70 || ctx.PasteMedium != 30 {
			t.Fatalf("context tidak sesuai: %+v", ctx)
		}
	})

	t.Run("jawaban tidak ada", func(t *testing.T) {
		if _, err := repo.FindAnswerSummaryContext(0); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("harus ErrRecordNotFound, didapat %v", err)
		}
	})

	t.Run("event hanya milik jawaban itu", func(t *testing.T) {
		rows, err := repo.ListAnswerEvents(essayAnswer.ID)
		if err != nil {
			t.Fatalf("ListAnswerEvents gagal: %v", err)
		}
		if len(rows) != 2 {
			t.Fatalf("expected 2 event jawaban, didapat %d", len(rows))
		}
		for i, row := range rows {
			if row.AnswerID == nil || *row.AnswerID != essayAnswer.ID {
				t.Fatalf("event ke-%d harus milik jawaban essay: %+v", i, row)
			}
		}
		if rows[0].Seq > rows[1].Seq {
			t.Errorf("event harus terurut seq naik: %+v", rows)
		}
	})

	t.Run("panjang isi jawaban", func(t *testing.T) {
		want := len([]rune(*essayAnswer.Content))
		got, err := repo.FindAnswerContentLength(essayAnswer.ID)
		if err != nil {
			t.Fatalf("FindAnswerContentLength gagal: %v", err)
		}
		if got != want {
			t.Errorf("panjang isi jawaban harus %d, didapat %d", want, got)
		}
	})

	t.Run("upsert menimpa ringkasan lama", func(t *testing.T) {
		if _, err := repo.FindAnalysisSummary(essayAnswer.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("ringkasan awal harus tidak ada, didapat %v", err)
		}

		// Truncate(time.Second): kolom created_at bertipe DATETIME yang hanya
		// menyimpan presisi detik; pembanding harus ikut presisi penyimpanan.
		now := time.Now().UTC().Truncate(time.Second)
		first := &model.AnalysisSummary{
			AnswerID:  essayAnswer.ID,
			Level:     "tinggi",
			Summary:   "Sebagian besar teks masuk lewat tempel (82%).",
			Evidence:  []byte(`[{"label":"Tempel besar (36 karakter)","type":"paste","seq":10,"offset_ms":1000}]`),
			Source:    "template",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := repo.UpsertAnalysisSummary(first); err != nil {
			t.Fatalf("upsert pertama gagal: %v", err)
		}

		later := now.Add(time.Minute)
		second := &model.AnalysisSummary{
			AnswerID:  essayAnswer.ID,
			Level:     "sedang",
			Summary:   "Narasi AI.",
			Evidence:  []byte(`[]`),
			Source:    "ai",
			CreatedAt: later,
			UpdatedAt: later,
		}
		if err := repo.UpsertAnalysisSummary(second); err != nil {
			t.Fatalf("upsert kedua gagal: %v", err)
		}

		var count int64
		if err := db.Model(&model.AnalysisSummary{}).Where("answer_id = ?", essayAnswer.ID).Count(&count).Error; err != nil {
			t.Fatalf("gagal menghitung ringkasan: %v", err)
		}
		if count != 1 {
			t.Fatalf("satu jawaban hanya boleh satu ringkasan, didapat %d", count)
		}

		stored, err := repo.FindAnalysisSummary(essayAnswer.ID)
		if err != nil {
			t.Fatalf("gagal membaca ringkasan: %v", err)
		}
		if stored.Level != "sedang" || stored.Summary != "Narasi AI." || stored.Source != "ai" {
			t.Fatalf("ringkasan lama tidak tertimpa: %+v", stored)
		}
		if string(stored.Evidence) != `[]` {
			t.Errorf("evidence lama tidak tertimpa: %s", string(stored.Evidence))
		}
		if !stored.CreatedAt.Equal(later) {
			t.Errorf("created_at harus ikut diperbarui saat menimpa: %v", stored.CreatedAt)
		}
	})
}
