package service

import (
	"strings"
	"testing"
	"time"

	"backend/internal/pkg/aigateway"
	"backend/internal/repository"
)

// TestCallReferenceModelsPastDeadline memastikan anggaran total yang sudah
// lewat tidak memanggil AI sama sekali dan semua baris berstatus failed
// "waktu habis".
func TestCallReferenceModelsPastDeadline(t *testing.T) {
	calls := 0
	chat := func(cfg aigateway.Config, modelName, system, user string, timeout time.Duration) (string, error) {
		calls++
		return "seharusnya tidak dipanggil", nil
	}

	question := repository.ReferenceQuestionRow{ID: 101, Prompt: "Soal uji", Type: "essay"}
	cfg := aigateway.Config{
		BaseURL: "https://openrouter.ai/api/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b"},
	}

	// Deadline di masa lampau: seluruh anggaran sudah habis.
	rows := callReferenceModels(cfg, question, time.Now().Add(-time.Second), chat, time.Now)
	if calls != 0 {
		t.Fatalf("panggilan AI = %d, ingin 0", calls)
	}
	if len(rows) != 2 {
		t.Fatalf("baris = %d, ingin 2", len(rows))
	}
	for _, row := range rows {
		if row.Status != "failed" {
			t.Fatalf("status = %q, ingin \"failed\"", row.Status)
		}
		if row.ErrorMessage == nil || *row.ErrorMessage != referenceTimedOutText {
			t.Fatalf("error_message = %v, ingin %q", row.ErrorMessage, referenceTimedOutText)
		}
		if row.Provider != "openrouter" {
			t.Fatalf("provider = %q, ingin \"openrouter\"", row.Provider)
		}
	}
}

// TestCallReferenceModelsMixedResults memastikan tiap model berdiri sendiri:
// yang berhasil terisi, yang gagal hanya barisnya yang failed.
func TestCallReferenceModelsMixedResults(t *testing.T) {
	chat := func(cfg aigateway.Config, modelName, system, user string, timeout time.Duration) (string, error) {
		if modelName == "model-b" {
			return "", aigateway.ErrTimeout
		}
		return "  Jawaban " + modelName + "  ", nil
	}

	question := repository.ReferenceQuestionRow{ID: 101, Prompt: "Soal uji", Type: "essay"}
	cfg := aigateway.Config{
		BaseURL: "https://api.openai.com/v1",
		APIKey:  "sk-test",
		Models:  []string{"model-a", "model-b"},
	}

	rows := callReferenceModels(cfg, question, time.Now().Add(referenceTotalBudget), chat, time.Now)
	if len(rows) != 2 {
		t.Fatalf("baris = %d, ingin 2", len(rows))
	}
	if rows[0].Status != "success" || rows[0].Content == nil || *rows[0].Content != "Jawaban model-a" {
		t.Fatalf("baris pertama salah: %+v", rows[0])
	}
	if strings.TrimSpace(*rows[0].Content) != *rows[0].Content {
		t.Fatal("konten harus sudah dipangkas spasi")
	}
	if rows[0].Provider != "openai" {
		t.Fatalf("provider = %q, ingin \"openai\" (dari api.openai.com)", rows[0].Provider)
	}
	if rows[1].Status != "failed" || rows[1].ErrorMessage == nil || *rows[1].ErrorMessage != referenceTimedOutText {
		t.Fatalf("baris kedua salah: %+v", rows[1])
	}
}
