// Package grading berisi aturan penilaian otomatis yang dipakai bersama oleh
// endpoint siswa (BE-13) dan endpoint guru (BE-17).
package grading

import (
	"encoding/json"
	"strings"
)

// NormalizeShortAnswer menyeragamkan jawaban singkat: huruf kecil, spasi di
// awal/akhir dibuang, dan spasi ganda dirapikan menjadi satu.
func NormalizeShortAnswer(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

// ShortAnswerScore menilai satu jawaban singkat terhadap answer_key dan
// alt_keywords. Nilai kedua bernilai false kalau soal tidak punya answer_key
// sehingga tidak bisa dinilai otomatis.
func ShortAnswerScore(weight float64, answerKey *string, altKeywords json.RawMessage, content *string) (float64, bool) {
	if answerKey == nil || NormalizeShortAnswer(*answerKey) == "" {
		return 0, false
	}

	normalized := NormalizeShortAnswer(deref(content))
	if normalized == NormalizeShortAnswer(*answerKey) {
		return weight, true
	}

	var keywords []string
	if len(altKeywords) > 0 {
		// alt_keywords yang bentuknya tidak valid diabaikan; answer_key tetap dipakai.
		_ = json.Unmarshal(altKeywords, &keywords)
	}
	for _, keyword := range keywords {
		if normalized == NormalizeShortAnswer(keyword) {
			return weight, true
		}
	}

	return 0, true
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
