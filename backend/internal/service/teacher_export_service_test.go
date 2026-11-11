package service

import (
	"strings"
	"testing"
	"time"
)

// TestCSVCell_FormulaInjection memastikan sel yang berbahaya bagi Excel diberi
// awalan tanda kutip satu, dan sel biasa tidak diubah.
func TestCSVCell_FormulaInjection(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "=SUM(A1)", want: "'=SUM(A1)"},
		{input: "+62", want: "'+62"},
		{input: "-1", want: "'-1"},
		{input: "@ringkasan", want: "'@ringkasan"},
		{input: "\t=x", want: "'\t=x"},
		{input: "\r=x", want: "'\r=x"},
		{input: "\n=x", want: "'\n=x"},
		{input: "Andi Pratama", want: "Andi Pratama"},
		{input: "andi@learntrace.test", want: "andi@learntrace.test"},
		{input: "", want: ""},
		{input: "O(log n)", want: "O(log n)"},
	}
	for _, tt := range tests {
		if got := csvCell(tt.input); got != tt.want {
			t.Errorf("csvCell(%q) = %q, ingin %q", tt.input, got, tt.want)
		}
	}
}

// TestBuildGradesCSV memastikan berkas CSV memuat BOM UTF-8, header yang
// ditentukan task, nilai kosong sebagai string kosong, dan teks berisi koma
// atau tanda kutip dibungkus dengan benar.
func TestBuildGradesCSV(t *testing.T) {
	submittedAt := time.Date(2026, 11, 10, 8, 30, 0, 0, time.UTC)
	score := 89.5
	feedbackWithComma := `Jawaban lengkap, jangan lupa " dokumentasi".`
	rows := []GradeCSVRow{
		{
			StudentName:     "Andi Pratama",
			StudentEmail:    "andi@learntrace.test",
			Status:          "graded",
			TotalScore:      &score,
			GeneralFeedback: &feedbackWithComma,
			SubmittedAt:     &submittedAt,
			Level:           "sedang",
		},
		{
			StudentName:  "Rina Marlina",
			StudentEmail: "rina@learntrace.test",
			Status:       "submitted",
			Level:        "tinggi",
		},
	}

	data := buildGradesCSV(rows)
	content := string(data)

	if !strings.HasPrefix(content, utf8BOM) {
		t.Fatalf("berkas harus diawali UTF-8 BOM")
	}

	header := "No,Nama Siswa,Email,Status,Nilai,Feedback Umum,Waktu Submit,Indikator"
	if !strings.Contains(content, header+"\r\n") {
		t.Fatalf("header CSV tidak sesuai: %q", content)
	}

	// Baris pertama: nilai ada, feedback berisi koma dan kutip dibungkus csv.
	wantFirst := "1,Andi Pratama,andi@learntrace.test,Sudah Dinilai,89.5,\"Jawaban lengkap, jangan lupa \"\" dokumentasi\"\".\",2026-11-10 08:30:00,sedang"
	if !strings.Contains(content, wantFirst+"\r\n") {
		t.Fatalf("baris siswa dinilai tidak sesuai.\nIngin: %s\nDapat: %s", wantFirst, content)
	}

	// Baris kedua: belum dinilai, jadi Nilai dan feedback kosong, bukan 0.
	wantSecond := "2,Rina Marlina,rina@learntrace.test,Sudah Submit,,,,tinggi"
	if !strings.Contains(content, wantSecond+"\r\n") {
		t.Fatalf("baris siswa belum dinilai tidak sesuai.\nIngin: %s\nDapat: %s", wantSecond, content)
	}
}

// TestBuildGradesCSV_NilaiKosongDanNol memastikan dua sisi aturan nilai kosong:
// pengerjaan yang belum dinilai tetap kosong walau database mengisi
// total_score dengan 0, sedangkan nilai nol yang sungguh-sungguh dari
// pengerjaan yang sudah dinilai tetap tertulis "0", bukan kosong.
func TestBuildGradesCSV_NilaiKosongDanNol(t *testing.T) {
	zero := 0.0
	rows := []GradeCSVRow{
		{
			StudentName:  "Citra Dewi",
			StudentEmail: "citra@learntrace.test",
			Status:       "submitted",
			TotalScore:   &zero,
			Level:        "sedang",
		},
		{
			StudentName:  "Bima Adji",
			StudentEmail: "bima@learntrace.test",
			Status:       "graded",
			TotalScore:   &zero,
			Level:        "rendah",
		},
		{
			StudentName:  "Dara Lestari",
			StudentEmail: "dara@learntrace.test",
			Status:       "graded",
			Level:        "sedang",
		},
	}

	content := string(buildGradesCSV(rows))

	// Belum dinilai: nilai kosong walau database mengisi total_score dengan 0.
	if !strings.Contains(content, "1,Citra Dewi,citra@learntrace.test,Sudah Submit,,,,sedang\r\n") {
		t.Fatalf("nilai pengerjaan belum dinilai harus kosong, bukan 0: %q", content)
	}
	// Sudah dinilai dengan nilai 0: harus tertulis 0, bukan kosong.
	if !strings.Contains(content, "2,Bima Adji,bima@learntrace.test,Sudah Dinilai,0,,,rendah\r\n") {
		t.Fatalf("nilai nol pengerjaan yang sudah dinilai harus tertulis 0, bukan kosong: %q", content)
	}
	// Sudah dinilai tetapi total_score nil: nilai kosong.
	if !strings.Contains(content, "3,Dara Lestari,dara@learntrace.test,Sudah Dinilai,,,,sedang\r\n") {
		t.Fatalf("nilai kosong pengerjaan yang sudah dinilai harus tetap kosong: %q", content)
	}
}

// TestBuildGradesCSV_FormulaPrefix memastikan teks yang dimulai dengan karakter
// berbahaya mendapat awalan tanda kutip satu di dalam berkas.
func TestBuildGradesCSV_FormulaPrefix(t *testing.T) {
	feedback := "=rumus berbahaya"
	rows := []GradeCSVRow{{
		StudentName:     "Siswa minus",
		StudentEmail:    "minus@learntrace.test",
		Status:          "graded",
		GeneralFeedback: &feedback,
		Level:           "rendah",
	}}

	content := string(buildGradesCSV(rows))
	if !strings.Contains(content, "'=rumus berbahaya") {
		t.Fatalf("feedback berbahaya harus diberi awalan tanda kutip satu: %q", content)
	}
}
