// Package similarity menghitung kemiripan antar jawaban siswa memakai shingle
// n-gram dan Jaccard. Semua perhitungan dilakukan server supaya frontend hanya
// menggambar angka yang sudah dihitung backend.
//
// Keterbatasan yang disadari: mengganti nama variabel, memparafrase, atau
// menerjemahkan kalimat tidak tertangkap. Skor tinggi bukan bukti pelanggaran.
package similarity

import (
	"encoding/json"
	"math"
	"strings"
	"unicode"
)

const (
	// ShingleSize adalah jumlah kata per potongan. Jawaban dengan kata lebih
	// sedikit dari ini memakai potongan satu kata.
	ShingleSize = 3

	// MinMatchedWords adalah panjang minimum frasa berurutan yang sama agar
	// boleh ditampilkan sebagai bagian yang mirip.
	MinMatchedWords = 6

	// MinPasteChars adalah panjang minimum teks tempelan (setelah normalisasi)
	// agar dua tempelan dianggap identik.
	MinPasteChars = 30

	// MinAnswerChars adalah panjang minimum isi jawaban yang ikut dibandingkan.
	MinAnswerChars = 10
)

// Normalize menyeragamkan teks: huruf kecil, tanda baca dibuang, spasi ganda
// dirapikan menjadi satu spasi.
func Normalize(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))

	previousSpace := true
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			previousSpace = false
			continue
		}
		if !previousSpace {
			builder.WriteByte(' ')
			previousSpace = true
		}
	}

	return strings.TrimSpace(builder.String())
}

// Shingles memotong teks yang sudah dinormalisasi menjadi potongan tiga kata.
// Jawaban dengan kurang dari tiga kata memakai potongan satu kata.
func Shingles(normalized string) map[string]struct{} {
	words := strings.Fields(normalized)
	if len(words) == 0 {
		return map[string]struct{}{}
	}

	size := ShingleSize
	if len(words) < size {
		size = 1
	}

	shingles := make(map[string]struct{}, len(words)-size+1)
	for i := 0; i+size <= len(words); i++ {
		shingles[strings.Join(words[i:i+size], " ")] = struct{}{}
	}
	return shingles
}

// Score menghitung Jaccard antara dua teks: potongan yang sama dibagi seluruh
// potongan gabungan. Hasil 0..1, 1 berarti sama persis. Dibulatkan ke empat
// desimal agar cocok dengan kolom decimal(5,4).
func Score(textA, textB string) float64 {
	shinglesA := Shingles(Normalize(textA))
	shinglesB := Shingles(Normalize(textB))
	if len(shinglesA) == 0 || len(shinglesB) == 0 {
		return 0
	}

	intersection := 0
	for shingle := range shinglesA {
		if _, ok := shinglesB[shingle]; ok {
			intersection++
		}
	}
	if intersection == 0 {
		return 0
	}

	union := len(shinglesA) + len(shinglesB) - intersection
	return round(float64(intersection)/float64(union), 4)
}

// MatchedParts mengembalikan frasa berurutan yang sama di kedua jawaban dengan
// panjang minimal MinMatchedWords kata. Teks yang dikembalikan diambil dari
// jawaban pertama supaya huruf dan tanda baca aslinya tetap bisa disorot
// frontend. Frasa yang tumpang tindih tidak dikembalikan dua kali.
func MatchedParts(textA, textB string) []string {
	tokensA := tokenize(textA)
	tokensB := tokenize(textB)
	if len(tokensA) < MinMatchedWords || len(tokensB) < MinMatchedWords {
		return nil
	}

	// Posisi setiap frasa MinMatchedWords kata pada jawaban kedua.
	index := make(map[string][]int, len(tokensB)-MinMatchedWords+1)
	for i := 0; i+MinMatchedWords <= len(tokensB); i++ {
		key := joinTokens(tokensB, i, MinMatchedWords)
		index[key] = append(index[key], i)
	}

	parts := make([]string, 0)
	seen := make(map[string]struct{})

	for i := 0; i+MinMatchedWords <= len(tokensA); {
		positions, ok := index[joinTokens(tokensA, i, MinMatchedWords)]
		if !ok {
			i++
			continue
		}

		bestLength := 0
		for _, startB := range positions {
			length := 0
			for i+length < len(tokensA) && startB+length < len(tokensB) &&
				tokensA[i+length].normalized == tokensB[startB+length].normalized {
				length++
			}
			if length > bestLength {
				bestLength = length
			}
		}
		if bestLength < MinMatchedWords {
			i++
			continue
		}

		phrase := textA[tokensA[i].start:tokensA[i+bestLength-1].end]
		if _, exists := seen[phrase]; !exists {
			seen[phrase] = struct{}{}
			parts = append(parts, phrase)
		}
		i += bestLength
	}

	return parts
}

// PayloadText mengambil teks dari payload event paste/drop. Teks kosong berarti
// event hanya membawa jumlah karakter, sehingga tidak bisa dipakai mencocokkan
// tempelan.
func PayloadText(payload []byte) string {
	type eventPayload struct {
		Text *string `json:"text"`
	}
	if len(payload) == 0 {
		return ""
	}

	var parsed eventPayload
	if err := json.Unmarshal(payload, &parsed); err != nil || parsed.Text == nil {
		return ""
	}
	return *parsed.Text
}

// IsIdenticalPasteText memeriksa apakah teks tempelan sudah cukup panjang
// untuk dianggap sebagai tempelan identik setelah normalisasi.
func IsIdenticalPasteText(normalized string) bool {
	return len([]rune(normalized)) >= MinPasteChars
}

// IsComparableAnswer memeriksa apakah isi jawaban layak dibandingkan: tidak
// kosong dan minimal MinAnswerChars karakter setelah spasi pinggir dibuang.
func IsComparableAnswer(content string) bool {
	return len([]rune(strings.TrimSpace(content))) >= MinAnswerChars
}

type token struct {
	normalized string
	start      int
	end        int
}

// tokenize memecah teks menjadi kata sambil menyimpan posisi byte aslinya.
func tokenize(text string) []token {
	tokens := make([]token, 0, len(text)/4)
	start := -1

	for index, r := range text {
		isWord := unicode.IsLetter(r) || unicode.IsDigit(r)
		if isWord {
			if start < 0 {
				start = index
			}
			continue
		}
		if start >= 0 {
			tokens = append(tokens, token{
				normalized: strings.ToLower(text[start:index]),
				start:      start,
				end:        index,
			})
			start = -1
		}
	}
	if start >= 0 {
		tokens = append(tokens, token{
			normalized: strings.ToLower(text[start:]),
			start:      start,
			end:        len(text),
		})
	}

	return tokens
}

func joinTokens(tokens []token, start, count int) string {
	var builder strings.Builder
	for i := start; i < start+count; i++ {
		if i > start {
			builder.WriteByte(' ')
		}
		builder.WriteString(tokens[i].normalized)
	}
	return builder.String()
}

func round(value float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Round(value*factor) / factor
}
