package service

import (
	"bytes"
	"encoding/csv"
	"errors"
	"strconv"
	"time"

	"backend/internal/analytics"
	"backend/internal/repository"
)

// utf8BOM ditempel di awal berkas CSV supaya Excel mengenalinya sebagai UTF-8.
const utf8BOM = "\uFEFF"

// csvHeader adalah baris pertama berkas ekspor nilai.
var csvHeader = []string{"No", "Nama Siswa", "Email", "Status", "Nilai", "Feedback Umum", "Waktu Submit", "Indikator"}

// GradeCSVRow adalah satu baris CSV ekspor nilai, sudah berisi level indikator.
type GradeCSVRow struct {
	StudentName     string
	StudentEmail    string
	Status          string
	TotalScore      *float64
	GeneralFeedback *string
	SubmittedAt     *time.Time
	Level           string
}

// ExportAssignmentGrades menyiapkan isi berkas CSV nilai satu tugas (BE-18).
// Hanya siswa yang sudah mengumpulkan atau dinilai yang ikut, dan setiap baris
// diberi level indikator yang dihitung server dari ActivityEvent.
func (s *teacherService) ExportAssignmentGrades(userID, assignmentID int64) ([]byte, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if assignmentID < 1 {
		return nil, ErrAssignmentNotFound
	}

	pasteHigh, pasteMedium, err := s.repo.FindAssignmentPasteThresholds(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	rows, err := s.repo.ListAssignmentExportRows(assignmentID)
	if err != nil {
		return nil, err
	}

	// Level indikator per pengerjaan dihitung dari event yang sama dengan
	// halaman monitoring, memakai ambang paste milik tugas ini.
	submissionIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		submissionIDs = append(submissionIDs, row.SubmissionID)
	}
	events, err := s.repo.ListSubmissionMetricEvents(submissionIDs)
	if err != nil {
		return nil, err
	}
	answerChars, err := s.repo.SumAnswerContentLengths(submissionIDs)
	if err != nil {
		return nil, err
	}

	csvRows := make([]GradeCSVRow, len(rows))
	for i, row := range rows {
		metric := analytics.Compute(analytics.Input{
			Events:      events[row.SubmissionID],
			AnswerChars: answerChars[row.SubmissionID],
			PasteHigh:   pasteHigh,
			PasteMedium: pasteMedium,
		})
		csvRows[i] = GradeCSVRow{
			StudentName:     row.StudentName,
			StudentEmail:    row.StudentEmail,
			Status:          row.Status,
			TotalScore:      row.TotalScore,
			GeneralFeedback: row.GeneralFeedback,
			SubmittedAt:     row.SubmittedAt,
			Level:           metric.Level,
		}
	}

	return buildGradesCSV(csvRows), nil
}

// buildGradesCSV menyusun berkas CSV dari baris-baris nilai. Berkas diawali
// UTF-8 BOM agar hasil unduhan langsung terbaca benar di Excel.
func buildGradesCSV(rows []GradeCSVRow) []byte {
	buf := &bytes.Buffer{}
	buf.WriteString(utf8BOM)

	writer := csv.NewWriter(buf)
	writer.UseCRLF = true
	_ = writer.Write(csvHeader)

	for i, row := range rows {
		_ = writer.Write([]string{
			strconv.Itoa(i + 1),
			csvCell(row.StudentName),
			csvCell(row.StudentEmail),
			csvCell(csvStatusLabel(row.Status)),
			csvCell(formatCSVScore(row.Status, row.TotalScore)),
			csvCell(csvText(row.GeneralFeedback)),
			csvCell(formatCSVTime(row.SubmittedAt)),
			csvCell(row.Level),
		})
	}
	writer.Flush()

	return buf.Bytes()
}

// csvCell melindungi sel teks dari serangan formula. Sel yang dimulai dengan
// =, +, -, @, tab, CR, atau LF diberi awalan tanda kutip satu agar Excel
// menjalankannya sebagai teks, bukan rumus.
func csvCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n':
		return "'" + value
	default:
		return value
	}
}

// csvStatusLabel menerjemahkan status internal ke bahasa produk yang netral.
func csvStatusLabel(status string) string {
	switch status {
	case "submitted":
		return "Sudah Submit"
	case "graded":
		return "Sudah Dinilai"
	default:
		return status
	}
}

// csvText mengubah pointer string menjadi teks; nil menjadi string kosong.
func csvText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// formatCSVScore menulis nilai sebagai string kosong saat belum dinilai,
// bukan sebagai 0, supaya guru tidak salah baca. Kolom nilai hanya bermakna
// ketika status sudah "graded"; database mengisi 0 untuk pengerjaan yang
// belum dinilai, jadi angka itu tetap dikosongkan.
func formatCSVScore(status string, score *float64) string {
	if status != "graded" || score == nil {
		return ""
	}
	return strconv.FormatFloat(*score, 'f', -1, 64)
}

// formatCSVTime menulis waktu dalam format yang mudah dibaca di Excel.
func formatCSVTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
