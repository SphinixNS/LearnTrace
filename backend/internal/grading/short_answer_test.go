package grading

import (
	"encoding/json"
	"testing"
)

func strPtr(value string) *string { return &value }

func TestNormalizeShortAnswer(t *testing.T) {
	cases := map[string]string{
		"  O(LOG   N) ":      "o(log n)",
		"linear\tsearch":     "linear search",
		"\n dua  baris \r\n": "dua baris",
		"":                   "",
	}

	for input, want := range cases {
		if got := NormalizeShortAnswer(input); got != want {
			t.Errorf("NormalizeShortAnswer(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestShortAnswerScore_ExactMatch(t *testing.T) {
	score, graded := ShortAnswerScore(25, strPtr("O(log n)"), nil, strPtr("  O(LOG   N) "))

	if !graded {
		t.Fatal("Expected answer to be graded")
	}
	if score != 25 {
		t.Errorf("Expected score 25, got %v", score)
	}
}

func TestShortAnswerScore_AltKeywordMatch(t *testing.T) {
	keywords := json.RawMessage(`["o(log n)","logaritmik"]`)

	score, graded := ShortAnswerScore(10, strPtr("binary search"), keywords, strPtr("Logaritmik"))

	if !graded {
		t.Fatal("Expected answer to be graded")
	}
	if score != 10 {
		t.Errorf("Expected score 10, got %v", score)
	}
}

func TestShortAnswerScore_WrongAnswer(t *testing.T) {
	score, graded := ShortAnswerScore(25, strPtr("O(log n)"), json.RawMessage(`["logaritmik"]`), strPtr("O(n)"))

	if !graded {
		t.Fatal("Expected answer to be graded")
	}
	if score != 0 {
		t.Errorf("Expected score 0, got %v", score)
	}
}

func TestShortAnswerScore_EmptyContent(t *testing.T) {
	score, graded := ShortAnswerScore(25, strPtr("O(log n)"), nil, nil)

	if !graded {
		t.Fatal("Expected answer to be graded")
	}
	if score != 0 {
		t.Errorf("Expected score 0, got %v", score)
	}
}

func TestShortAnswerScore_NoAnswerKey(t *testing.T) {
	for _, key := range []*string{nil, strPtr("   ")} {
		score, graded := ShortAnswerScore(25, key, nil, strPtr("apa saja"))
		if graded {
			t.Errorf("Expected answer with key %v to be skipped", key)
		}
		if score != 0 {
			t.Errorf("Expected score 0 for skipped answer, got %v", score)
		}
	}
}

func TestShortAnswerScore_InvalidAltKeywords(t *testing.T) {
	score, graded := ShortAnswerScore(15, strPtr("jawaban"), json.RawMessage(`{"bukan":"array"}`), strPtr("jawaban"))

	if !graded {
		t.Fatal("Expected answer to be graded")
	}
	if score != 15 {
		t.Errorf("Expected score 15, got %v", score)
	}
}
