package analytics

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"backend/internal/model"
)

// event membuat satu ActivityEvent untuk pengujian. payload isi `length` saja
// karena itu yang dipakai perhitungan metrik.
func event(seq int, eventType string, offsetMs, length int) model.ActivityEvent {
	var payload json.RawMessage
	if length >= 0 {
		payload = json.RawMessage(fmt.Sprintf(`{"length":%d}`, length))
	}
	return model.ActivityEvent{
		Seq:            seq,
		Type:           eventType,
		ClientOffsetMs: offsetMs,
		Payload:        payload,
	}
}

func assertClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.01 {
		t.Errorf("%s: expected %.4f, got %.4f", name, want, got)
	}
}

func TestCompute_PasteHeavyGetsHighLevel(t *testing.T) {
	result := Compute(Input{
		Events: []model.ActivityEvent{
			event(1, "type", 0, 100),
			event(2, "paste", 10000, 500),
		},
		AnswerChars: 600,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	assertClose(t, "paste_ratio", result.PasteRatio, 0.8333)
	if result.PasteCount != 1 {
		t.Errorf("paste_count: expected 1, got %d", result.PasteCount)
	}
	if result.PasteChars != 500 {
		t.Errorf("paste_chars: expected 500, got %d", result.PasteChars)
	}
	if result.Level != "tinggi" {
		t.Errorf("level: expected tinggi, got %s", result.Level)
	}
	if result.LevelReason == "" {
		t.Error("level_reason tidak boleh kosong")
	}
}

func TestCompute_TypingOnlyGetsLowLevel(t *testing.T) {
	result := Compute(Input{
		Events: []model.ActivityEvent{
			event(1, "type", 0, 10),
			event(2, "type", 1000, 10),
			event(3, "type", 2000, 10),
		},
		AnswerChars: 30,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	if result.PasteRatio != 0 {
		t.Errorf("paste_ratio: expected 0, got %f", result.PasteRatio)
	}
	if result.Level != "rendah" {
		t.Errorf("level: expected rendah, got %s", result.Level)
	}
	// 30 karakter dalam 2000 ms waktu mengetik aktif.
	assertClose(t, "typing_cpm", result.TypingCPM, 900)
}

func TestCompute_MediumPasteRatio(t *testing.T) {
	result := Compute(Input{
		Events: []model.ActivityEvent{
			event(1, "paste", 0, 40),
		},
		AnswerChars: 100,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	assertClose(t, "paste_ratio", result.PasteRatio, 0.4)
	if result.Level != "sedang" {
		t.Errorf("level: expected sedang, got %s", result.Level)
	}
}

func TestCompute_TabMetricsAndDeleteRatio(t *testing.T) {
	result := Compute(Input{
		Events: []model.ActivityEvent{
			event(1, "type", 0, 100),
			event(2, "delete", 1000, 20),
			event(3, "tab_hidden", 2000, -1),
			event(4, "tab_visible", 62000, -1),
			event(5, "blur", 63000, -1),
			event(6, "paste", 80000, 10),
		},
		AnswerChars: 200,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	if result.TabLeaves != 2 {
		t.Errorf("tab_leaves: expected 2 (tab_hidden + blur), got %d", result.TabLeaves)
	}
	assertClose(t, "tab_hidden_seconds", result.TabHiddenSeconds, 60)
	if !result.TabLeaveBeforePaste {
		t.Error("tab_leave_before_paste: expected true (blur 17 detik sebelum paste)")
	}
	assertClose(t, "delete_ratio", result.DeleteRatio, 0.2)
	if result.LongPauses != 0 {
		t.Errorf("long_pauses: expected 0, got %d", result.LongPauses)
	}
}

func TestCompute_LongPauseAndSeqOrdering(t *testing.T) {
	// Event sengaja tidak berurutan seq; urutan seq yang dipakai, bukan offset.
	result := Compute(Input{
		Events: []model.ActivityEvent{
			event(2, "paste", 100, 10),
			event(1, "type", 0, 10),
			event(3, "type", 130000, 10),
		},
		AnswerChars: 20,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	if result.LongPauses != 1 {
		t.Errorf("long_pauses: expected 1, got %d", result.LongPauses)
	}
	assertClose(t, "paste_ratio", result.PasteRatio, 0.5)
}

func TestCompute_PayloadTextFallback(t *testing.T) {
	events := []model.ActivityEvent{{
		Seq:            1,
		Type:           "paste",
		ClientOffsetMs: 0,
		Payload:        json.RawMessage(`{"text":"Linked list"}`),
	}}

	result := Compute(Input{Events: events, AnswerChars: 22, PasteHigh: 70, PasteMedium: 30})

	if result.PasteChars != len("Linked list") {
		t.Errorf("paste_chars: expected %d dari text, got %d", len("Linked list"), result.PasteChars)
	}
}

func TestCompute_NoAnswerCharsKeepsSafeValues(t *testing.T) {
	result := Compute(Input{
		Events:      []model.ActivityEvent{event(1, "paste", 0, 10)},
		AnswerChars: 0,
		PasteHigh:   70,
		PasteMedium: 30,
	})

	if result.PasteRatio != 0 {
		t.Errorf("paste_ratio: expected 0 tanpa jawaban, got %f", result.PasteRatio)
	}
	if result.Level != "rendah" {
		t.Errorf("level: expected rendah, got %s", result.Level)
	}
}

func TestLevelFor_Thresholds(t *testing.T) {
	cases := []struct {
		name       string
		pasteRatio float64
		wantLevel  string
	}{
		{"di atas paste_high", 71, "tinggi"},
		{"tepat paste_high", 70, "sedang"},
		{"di antara ambang", 50, "sedang"},
		{"tepat paste_medium", 30, "rendah"},
		{"di bawah paste_medium", 10, "rendah"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			level, reason := LevelFor(tc.pasteRatio, 70, 30)
			if level != tc.wantLevel {
				t.Errorf("expected level %s, got %s", tc.wantLevel, level)
			}
			if reason == "" {
				t.Error("reason tidak boleh kosong")
			}
		})
	}
}
