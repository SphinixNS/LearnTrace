package repository_test

import (
	"encoding/json"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// monitoringFixture menyiapkan satu kelas berisi tiga siswa: satu sudah
// mengumpulkan (banyak menempel), satu masih mengerjakan, dan satu belum mulai
// sama sekali sehingga tidak punya baris Submission.
type monitoringFixture struct {
	teacher    model.Teacher
	class      model.Class
	assignment model.Assignment
	questions  []model.Question
	submitted  model.Submission
	inProgress model.Submission
	notStarted model.Student
}

func seedMonitoringFixture(t *testing.T, db *gorm.DB) monitoringFixture {
	t.Helper()

	teacher := createTeacher(t, db, "guru-monitoring@repo.test", "Budi Santoso")

	subject := model.Subject{Name: "Pemrograman Dasar"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})

	class := model.Class{Name: "Kelas A"}
	mustCreate(t, db, &class)
	classSubject := model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID}
	mustCreate(t, db, &classSubject)

	start := time.Now().Add(-30 * time.Minute)
	assignment := model.Assignment{
		ClassSubjectID: classSubject.ID,
		CreatedBy:      teacher.ID,
		Title:          "Tugas Monitoring",
		DueAt:          time.Now().Add(24 * time.Hour),
		Status:         "published",
		PasteHigh:      70,
		PasteMedium:    30,
		PublishedAt:    &start,
	}
	mustCreate(t, db, &assignment)

	essay := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Jelaskan array.", Weight: 60}
	shortAnswerKey := "O(log n)"
	short := model.Question{
		AssignmentID: assignment.ID,
		OrderNo:      2,
		Type:         "short",
		Prompt:       "Kompleksitas pencarian biner?",
		Weight:       40,
		AnswerKey:    &shortAnswerKey,
		AltKeywords:  json.RawMessage(`["logaritmik"]`),
	}
	mustCreate(t, db, &essay)
	mustCreate(t, db, &short)

	andi := createActivityStudent(t, db, "andi@monitoring.test", "Andi Pratama")
	budi := createActivityStudent(t, db, "budi@monitoring.test", "Budi Hartono")
	citra := createActivityStudent(t, db, "citra@monitoring.test", "Citra Lestari")
	for _, student := range []model.Student{andi, budi, citra} {
		mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: student.ID})
	}

	submittedAt := start.Add(20 * time.Minute)
	score := 40.0
	submitted := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    andi.ID,
		Status:       "submitted",
		StartedAt:    &start,
		SubmittedAt:  &submittedAt,
		TotalScore:   &score,
	}
	mustCreate(t, db, &submitted)

	inProgress := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    budi.ID,
		Status:       "in_progress",
		StartedAt:    &start,
	}
	mustCreate(t, db, &inProgress)

	andiEssay := "Array menyimpan elemen berurutan di memori."
	andiShort := "O(log n)"
	andiAnswerEssay := model.Answer{SubmissionID: submitted.ID, QuestionID: essay.ID, Content: &andiEssay}
	andiAnswerShort := model.Answer{SubmissionID: submitted.ID, QuestionID: short.ID, Content: &andiShort}
	mustCreate(t, db, &andiAnswerEssay)
	mustCreate(t, db, &andiAnswerShort)

	budiEssay := "Saya masih mengetik jawaban ini."
	mustCreate(t, db, &model.Answer{SubmissionID: inProgress.ID, QuestionID: essay.ID, Content: &budiEssay})

	// Aktivitas Andi: 9 karakter diketik lalu 36 karakter ditempel, ditambah
	// keluar tab 40 detik yang selesai 10 detik sebelum penempelan.
	events := []model.ActivityEvent{
		{SubmissionID: submitted.ID, Seq: 1, Type: "session_start", Payload: json.RawMessage(`{}`)},
		{SubmissionID: submitted.ID, Seq: 2, Type: "type", ClientOffsetMs: 1000, Payload: json.RawMessage(`{"length":9}`)},
		{SubmissionID: submitted.ID, Seq: 3, Type: "tab_hidden", ClientOffsetMs: 5000, Payload: json.RawMessage(`{}`)},
		{SubmissionID: submitted.ID, Seq: 4, Type: "tab_visible", ClientOffsetMs: 45000, Payload: json.RawMessage(`{}`)},
		{SubmissionID: submitted.ID, Seq: 5, Type: "paste", ClientOffsetMs: 55000, Payload: json.RawMessage(`{"length":36}`)},
		{SubmissionID: inProgress.ID, Seq: 1, Type: "type", ClientOffsetMs: 2000, Payload: json.RawMessage(`{"length":29}`)},
	}
	for i := range events {
		mustCreate(t, db, &events[i])
	}

	return monitoringFixture{
		teacher:    teacher,
		class:      class,
		assignment: assignment,
		questions:  []model.Question{essay, short},
		submitted:  submitted,
		inProgress: inProgress,
		notStarted: citra,
	}
}

func TestListAssignmentSubmissions_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)

	rows, total, err := repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID, nil, "", 1, 20)
	if err != nil {
		t.Fatalf("ListAssignmentSubmissions gagal: %v", err)
	}
	// Total menghitung seluruh siswa kelas, termasuk yang belum mulai.
	if total != 3 || len(rows) != 3 {
		t.Fatalf("expected 3 siswa (total=%d, rows=%d)", total, len(rows))
	}
	if rows[0].StudentName != "Andi Pratama" || rows[1].StudentName != "Budi Hartono" || rows[2].StudentName != "Citra Lestari" {
		t.Fatalf("urutan nama tidak sesuai: %+v", rows)
	}
	if rows[0].SubmissionID == nil || *rows[0].SubmissionID != fixture.submitted.ID || rows[0].Status != "submitted" {
		t.Errorf("baris siswa yang sudah mengumpulkan tidak sesuai: %+v", rows[0])
	}
	if rows[1].SubmissionID == nil || *rows[1].SubmissionID != fixture.inProgress.ID || rows[1].Status != "in_progress" {
		t.Errorf("baris siswa in_progress tidak sesuai: %+v", rows[1])
	}
	if rows[2].SubmissionID != nil || rows[2].Status != "not_started" || rows[2].StudentID != fixture.notStarted.ID {
		t.Errorf("siswa tanpa submission harus not_started dengan submission_id null: %+v", rows[2])
	}

	notStarted := "not_started"
	rows, total, err = repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID, &notStarted, "", 1, 20)
	if err != nil {
		t.Fatalf("filter not_started gagal: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].StudentName != "Citra Lestari" {
		t.Fatalf("filter not_started tidak sesuai: total=%d rows=%+v", total, rows)
	}

	submittedFilter := "submitted"
	rows, total, err = repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID, &submittedFilter, "", 1, 20)
	if err != nil {
		t.Fatalf("filter submitted gagal: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].StudentName != "Andi Pratama" {
		t.Fatalf("filter submitted tidak sesuai: total=%d rows=%+v", total, rows)
	}

	rows, total, err = repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID, nil, "budi@monitoring", 1, 20)
	if err != nil {
		t.Fatalf("pencarian email gagal: %v", err)
	}
	if total != 1 || len(rows) != 1 || rows[0].StudentName != "Budi Hartono" {
		t.Fatalf("pencarian email tidak sesuai: total=%d rows=%+v", total, rows)
	}

	rows, total, err = repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID, nil, "", 2, 2)
	if err != nil {
		t.Fatalf("paginasi gagal: %v", err)
	}
	if total != 3 || len(rows) != 1 || rows[0].StudentName != "Citra Lestari" {
		t.Fatalf("paginasi tidak sesuai: total=%d rows=%+v", total, rows)
	}

	// Kelas lain tidak boleh menampilkan siswa kelas ini.
	rows, total, err = repo.ListAssignmentSubmissions(fixture.assignment.ID, fixture.class.ID+999, nil, "", 1, 20)
	if err != nil {
		t.Fatalf("kelas lain gagal: %v", err)
	}
	if total != 0 || len(rows) != 0 {
		t.Fatalf("kelas lain harus kosong: total=%d rows=%+v", total, rows)
	}
}

func TestFindTeacherSubmission_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)

	row, err := repo.FindTeacherSubmission(fixture.submitted.ID)
	if err != nil {
		t.Fatalf("FindTeacherSubmission gagal: %v", err)
	}
	if row.AssignmentTitle != "Tugas Monitoring" || row.ClassName != "Kelas A" || row.SubjectName != "Pemrograman Dasar" {
		t.Errorf("identitas tugas tidak sesuai: %+v", row)
	}
	if row.PasteHigh != 70 || row.PasteMedium != 30 {
		t.Errorf("ambang paste tidak sesuai: high=%v medium=%v", row.PasteHigh, row.PasteMedium)
	}
	if row.StudentName != "Andi Pratama" || row.StudentEmail != "andi@monitoring.test" {
		t.Errorf("identitas siswa tidak sesuai: %+v", row)
	}
	if row.Status != "submitted" || row.TotalScore == nil || *row.TotalScore != 40 {
		t.Errorf("status/nilai tidak sesuai: %+v", row)
	}
	if len(row.Answers) != 2 {
		t.Fatalf("expected 2 jawaban, got %d", len(row.Answers))
	}
	if row.Answers[0].QuestionID != fixture.questions[0].ID || row.Answers[0].Prompt != "Jelaskan array." {
		t.Errorf("jawaban pertama tidak sesuai urutan soal: %+v", row.Answers[0])
	}
	if row.Answers[0].Content == nil || *row.Answers[0].Content != "Array menyimpan elemen berurutan di memori." {
		t.Errorf("isi jawaban pertama tidak sesuai: %+v", row.Answers[0])
	}
	if row.Answers[1].Type != "short" || row.Answers[1].Weight != 40 {
		t.Errorf("jawaban kedua tidak sesuai: %+v", row.Answers[1])
	}

	if _, err := repo.FindTeacherSubmission(999999); err != gorm.ErrRecordNotFound {
		t.Fatalf("pengerjaan tidak ada harus gorm.ErrRecordNotFound, didapat %v", err)
	}
}

func TestSubmissionMetricAggregates_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewTeacherRepository(db)

	events, err := repo.ListSubmissionMetricEvents([]int64{fixture.submitted.ID, fixture.inProgress.ID})
	if err != nil {
		t.Fatalf("ListSubmissionMetricEvents gagal: %v", err)
	}
	if len(events[fixture.submitted.ID]) != 5 {
		t.Fatalf("expected 5 event untuk Andi, got %d", len(events[fixture.submitted.ID]))
	}
	for i, event := range events[fixture.submitted.ID] {
		if event.Seq != i+1 {
			t.Fatalf("event harus urut seq, posisi %d berisi seq %d", i, event.Seq)
		}
	}
	if len(events[fixture.inProgress.ID]) != 1 {
		t.Fatalf("expected 1 event untuk Budi, got %d", len(events[fixture.inProgress.ID]))
	}

	chars, err := repo.SumAnswerContentLengths([]int64{fixture.submitted.ID, fixture.inProgress.ID})
	if err != nil {
		t.Fatalf("SumAnswerContentLengths gagal: %v", err)
	}
	andiChars := len("Array menyimpan elemen berurutan di memori.") + len("O(log n)")
	if chars[fixture.submitted.ID] != andiChars {
		t.Errorf("jumlah karakter Andi: expected %d, got %d", andiChars, chars[fixture.submitted.ID])
	}
	if chars[fixture.inProgress.ID] != len("Saya masih mengetik jawaban ini.") {
		t.Errorf("jumlah karakter Budi tidak sesuai: %d", chars[fixture.inProgress.ID])
	}

	// Tanpa ID, pemanggilan harus aman dan tidak menyentuh database.
	empty, err := repo.SumAnswerContentLengths(nil)
	if err != nil || len(empty) != 0 {
		t.Errorf("SumAnswerContentLengths(nil) harus kosong tanpa error: %v %v", empty, err)
	}
	emptyEvents, err := repo.ListSubmissionMetricEvents(nil)
	if err != nil || len(emptyEvents) != 0 {
		t.Errorf("ListSubmissionMetricEvents(nil) harus kosong tanpa error: %v %v", emptyEvents, err)
	}
}
