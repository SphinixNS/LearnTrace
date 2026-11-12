package similarity

import (
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Halo,   Dunia!", "halo dunia"},
		{"  Array\tmenyimpan\n elemen. ", "array menyimpan elemen"},
		{"", ""},
		{"...", ""},
	}
	for _, tt := range tests {
		if got := Normalize(tt.input); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestScore_Identical(t *testing.T) {
	text := "Array menyimpan elemen berurutan di memori dan diakses lewat indeks."
	if got := Score(text, text); got != 1 {
		t.Fatalf("jawaban identik harus 1, didapat %v", got)
	}

	// Beda huruf besar/kecil dan tanda baca tidak mengubah skor.
	if got := Score(text, "ARRAY menyimpan elemen, berurutan di memori dan diakses lewat indeks!"); got != 1 {
		t.Fatalf("normalisasi harus menyamakan teks, didapat %v", got)
	}
}

func TestScore_Unrelated(t *testing.T) {
	score := Score(
		"Array menyimpan elemen berurutan di memori dan diakses lewat indeks.",
		"Basis data relasional menyimpan tabel dengan kunci asing dan normalisasi.",
	)
	if score != 0 {
		t.Fatalf("jawaban tak bertalian harus 0, didapat %v", score)
	}
}

func TestScore_PartialAndInsertionLowersScore(t *testing.T) {
	base := "Lingkaran terhubung terdiri dari simpul yang saling menunjuk lewat pointer."
	partial := base + " Setiap simpul menyimpan data dan alamat simpul berikutnya."
	if score := Score(base, partial); score <= 0 || score >= 1 {
		t.Fatalf("jawaban mirip sebagian harus 0 < skor < 1, didapat %v", score)
	}

	inserted := "Lingkaran terhubung terdiri dari simpul yang saling menunjuk lewat satu pointer."
	if withInsertion := Score(base, inserted); withInsertion >= 1 {
		t.Fatalf("menyisipkan kata harus menurunkan skor, didapat %v", withInsertion)
	}
}

func TestScore_ShortAnswersUseWordShingles(t *testing.T) {
	if got := Score("stack", "stack"); got != 1 {
		t.Fatalf("satu kata sama harus 1, didapat %v", got)
	}
	if got := Score("stack", "queue"); got != 0 {
		t.Fatalf("satu kata berbeda harus 0, didapat %v", got)
	}
	if got := Score("", "stack"); got != 0 {
		t.Fatalf("jawaban kosong harus 0, didapat %v", got)
	}
}

func TestMatchedParts(t *testing.T) {
	textA := "Langkah menghapus node dari linked list adalah mencari node lalu mengubah pointer sebelumnya."
	textB := "Untuk menghapus node dari linked list adalah dengan mencari node tersebut, lalu ubah pointer sebelumnya."

	parts := MatchedParts(textA, textB)
	want := []string{"menghapus node dari linked list adalah"}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("matched parts = %#v, want %#v", parts, want)
	}
}

func TestMatchedParts_RequiresSixWords(t *testing.T) {
	textA := "Array menyimpan elemen secara berurutan."
	textB := "Array menyimpan elemen secara berurutan."
	if parts := MatchedParts(textA, textB); len(parts) != 0 {
		t.Fatalf("frasa di bawah 6 kata tidak boleh tampil, didapat %#v", parts)
	}
}

func TestMatchedParts_PreservesOriginalSpelling(t *testing.T) {
	textA := "Cara Menghapus Node dari Linked List: cari node, ubah pointer sebelumnya."
	textB := "cara menghapus node dari linked list dengan mencari node dan mengubah pointer sebelumnya."
	parts := MatchedParts(textA, textB)
	if len(parts) != 1 {
		t.Fatalf("expected 1 frasa, didapat %#v", parts)
	}
	if parts[0] != "Cara Menghapus Node dari Linked List" {
		t.Fatalf("frasa harus memakai ejaan jawaban pertama, didapat %q", parts[0])
	}
}

func TestPayloadText(t *testing.T) {
	if got := PayloadText([]byte(`{"position":3,"text":"tempelan","length":8}`)); got != "tempelan" {
		t.Fatalf("PayloadText = %q, want tempelan", got)
	}
	if got := PayloadText([]byte(`{"length":8}`)); got != "" {
		t.Fatalf("payload tanpa text harus kosong, didapat %q", got)
	}
	if got := PayloadText([]byte(`bukan json`)); got != "" {
		t.Fatalf("payload rusak harus kosong, didapat %q", got)
	}
}

func TestIsIdenticalPasteText(t *testing.T) {
	if IsIdenticalPasteText(Normalize("teks pendek")) {
		t.Fatal("teks di bawah 30 karakter tidak boleh dianggap tempelan identik")
	}
	if !IsIdenticalPasteText(Normalize("teks tempelan yang panjangnya lebih dari tiga puluh karakter")) {
		t.Fatal("teks 30 karakter atau lebih harus dianggap tempelan identik")
	}
}

func TestIsComparableAnswer(t *testing.T) {
	if IsComparableAnswer("   pendek   ") {
		t.Fatal("jawaban di bawah 10 karakter harus dikecualikan")
	}
	if !IsComparableAnswer("   jawaban cukup panjang   ") {
		t.Fatal("jawaban 10 karakter atau lebih harus dibandingkan")
	}
}
