package repository_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// misconceptionFixture menyiapkan satu tugas dengan jawaban terkumpul, satu
// pengerjaan yang masih berjalan, satu jawaban kosong, dan cache kemiripan.
type misconceptionFixture struct {
	assignment  model.Assignment
	essay       model.Question
	code        model.Question
	submitted   model.Submission
	graded      model.Submission
	inProgress  model.Submission
	essayAnswer model.Answer
	codeAnswer  model.Answer
	gradedEssay model.Answer
	emptyEssay  model.Answer
	inProgEssay model.Answer
}

func seedMisconceptionFixture(t *testing.T, db *gorm.DB) misconceptionFixture {
	t.Helper()

	teacher := createTeacher(t, db, "guru-miskonsepsi@repo.test", "Bu Sari")

	subject := model.Subject{Name: "Algoritma"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})

	class := model.Class{Name: "Kelas Miskonsepsi"}
	mustCreate(t, db, &class)
	classSubject := model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID}
	mustCreate(t, db, &classSubject)

	assignment := model.Assignment{
		ClassSubjectID: classSubject.ID,
		CreatedBy:      teacher.ID,
		Title:          "Tugas Miskonsepsi",
		DueAt:          time.Now().Add(24 * time.Hour),
		Status:         "published",
	}
	mustCreate(t, db, &assignment)

	essay := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Jelaskan array.", Weight: 60}
	language := "python"
	code := model.Question{AssignmentID: assignment.ID, OrderNo: 2, Type: "code", Prompt: "Buat fungsi tambah.", Language: &language, Weight: 40}
	mustCreate(t, db, &essay)
	mustCreate(t, db, &code)

	andi := createActivityStudent(t, db, "andi@miskonsepsi.test", "Andi Pratama")
	budi := createActivityStudent(t, db, "budi@miskonsepsi.test", "Budi Hartono")
	citra := createActivityStudent(t, db, "citra@miskonsepsi.test", "Citra Lestari")
	dodi := createActivityStudent(t, db, "dodi@miskonsepsi.test", "Dodi Saputra")
	for _, student := range []model.Student{andi, budi, citra, dodi} {
		mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: student.ID})
	}

	submitted := model.Submission{AssignmentID: assignment.ID, StudentID: andi.ID, Status: "submitted"}
	graded := model.Submission{AssignmentID: assignment.ID, StudentID: budi.ID, Status: "graded"}
	inProgress := model.Submission{AssignmentID: assignment.ID, StudentID: citra.ID, Status: "in_progress"}
	emptySubmission := model.Submission{AssignmentID: assignment.ID, StudentID: dodi.ID, Status: "submitted"}
	mustCreate(t, db, &submitted)
	mustCreate(t, db, &graded)
	mustCreate(t, db, &inProgress)
	mustCreate(t, db, &emptySubmission)

	andiEssay := "Array menyimpan elemen berurutan di memori."
	budiEssay := "Array punya indeks dan akses acak."
	citraEssay := "Jawaban yang masih dikerjakan tidak ikut diringkas."
	emptyEssay := "   "
	andiCode := "def tambah(a, b):\n    return a + b"

	essayAnswer := model.Answer{SubmissionID: submitted.ID, QuestionID: essay.ID, Content: &andiEssay}
	gradedEssay := model.Answer{SubmissionID: graded.ID, QuestionID: essay.ID, Content: &budiEssay}
	inProgEssay := model.Answer{SubmissionID: inProgress.ID, QuestionID: essay.ID, Content: &citraEssay}
	emptyEssayAnswer := model.Answer{SubmissionID: emptySubmission.ID, QuestionID: essay.ID, Content: &emptyEssay}
	codeAnswer := model.Answer{SubmissionID: submitted.ID, QuestionID: code.ID, Content: &andiCode}
	mustCreate(t, db, &essayAnswer)
	mustCreate(t, db, &gradedEssay)
	mustCreate(t, db, &inProgEssay)
	mustCreate(t, db, &emptyEssayAnswer)
	mustCreate(t, db, &codeAnswer)

	// Event milik dua jawaban terpilih dan satu event tingkat sesi.
	essayAnswerID, gradedEssayID := essayAnswer.ID, gradedEssay.ID
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: submitted.ID, AnswerID: &essayAnswerID, Seq: 1, Type: "paste",
		ClientOffsetMs: 1000, Payload: json.RawMessage(`{"length":20}`),
	})
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: graded.ID, AnswerID: &gradedEssayID, Seq: 1, Type: "type",
		ClientOffsetMs: 2000, Payload: json.RawMessage(`{"length":8}`),
	})
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: submitted.ID, Seq: 2, Type: "session_start",
		ClientOffsetMs: 0, Payload: json.RawMessage(`{}`),
	})

	// Cache kemiripan BE-22: satu pasangan di antara jawaban terpilih, satu
	// pasangan dengan jawaban yang tidak ikut diringkas.
	answerA, answerB := essayAnswer.ID, gradedEssay.ID
	if answerA > answerB {
		answerA, answerB = answerB, answerA
	}
	mustCreate(t, db, &model.SimilarityResult{
		AnswerIDA: answerA, AnswerIDB: answerB, QuestionID: essay.ID,
		Score: 0.93, Level: "tinggi", PasteIdentical: false,
		MatchedParts: json.RawMessage(`[{"text":"array"}]`),
		UpdatedAt:    time.Now(),
	})
	mustCreate(t, db, &model.SimilarityResult{
		AnswerIDA: gradedEssay.ID, AnswerIDB: inProgEssay.ID, QuestionID: essay.ID,
		Score: 0.7, Level: "sedang", PasteIdentical: false,
		MatchedParts: json.RawMessage(`[]`),
		UpdatedAt:    time.Now(),
	})

	return misconceptionFixture{
		assignment:  assignment,
		essay:       essay,
		code:        code,
		submitted:   submitted,
		graded:      graded,
		inProgress:  inProgress,
		essayAnswer: essayAnswer,
		codeAnswer:  codeAnswer,
		gradedEssay: gradedEssay,
		emptyEssay:  emptyEssayAnswer,
		inProgEssay: inProgEssay,
	}
}

// TestMisconceptionQuestionContext_Integration memastikan soal hanya ditemukan
// bila benar-benar milik tugas yang diminta.
func TestMisconceptionQuestionContext_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMisconceptionFixture(t, db)
	repo := repository.NewMisconceptionRepository(db)

	ctx, err := repo.FindMisconceptionQuestionContext(fixture.assignment.ID, fixture.code.ID)
	if err != nil {
		t.Fatalf("FindMisconceptionQuestionContext gagal: %v", err)
	}
	if ctx.QuestionID != fixture.code.ID || ctx.AssignmentID != fixture.assignment.ID {
		t.Fatalf("identitas soal/tugas salah: %+v", ctx)
	}
	if ctx.QuestionType != "code" || ctx.Prompt != "Buat fungsi tambah." {
		t.Fatalf("tipe/prompt salah: %+v", ctx)
	}
	if ctx.Language == nil || *ctx.Language != "python" {
		t.Fatalf("language = %v, ingin python", ctx.Language)
	}

	if _, err := repo.FindMisconceptionQuestionContext(fixture.assignment.ID+999, fixture.code.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("err = %v, ingin gorm.ErrRecordNotFound", err)
	}
}

// TestMisconceptionAnswers_Integration memastikan hanya jawaban terkumpul yang
// tidak kosong yang dibaca, tanpa identitas siswa.
func TestMisconceptionAnswers_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMisconceptionFixture(t, db)
	repo := repository.NewMisconceptionRepository(db)

	rows, err := repo.ListMisconceptionAnswers(fixture.assignment.ID, fixture.essay.ID)
	if err != nil {
		t.Fatalf("ListMisconceptionAnswers gagal: %v", err)
	}
	// Jawaban Andi (submitted) dan Budi (graded); Citra in_progress dan jawaban
	// kosong Dodi tidak ikut.
	if len(rows) != 2 {
		t.Fatalf("expected 2 jawaban, didapat %d: %+v", len(rows), rows)
	}
	if rows[0].AnswerID != fixture.essayAnswer.ID || rows[1].AnswerID != fixture.gradedEssay.ID {
		t.Fatalf("urutan/identitas jawaban salah: %+v", rows)
	}
	if rows[0].SubmissionID != fixture.submitted.ID || rows[0].Content != "Array menyimpan elemen berurutan di memori." {
		t.Errorf("isi jawaban tidak sesuai: %+v", rows[0])
	}

	events, err := repo.ListMisconceptionAnswerEvents([]int64{fixture.essayAnswer.ID, fixture.gradedEssay.ID})
	if err != nil {
		t.Fatalf("ListMisconceptionAnswerEvents gagal: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 event jawaban, didapat %d: %+v", len(events), events)
	}
	if events[0].AnswerID == nil || *events[0].AnswerID != fixture.essayAnswer.ID {
		t.Errorf("event pertama harus milik jawaban Andi: %+v", events[0])
	}

	// Tanpa ID jawaban tidak ada query yang perlu dijalankan.
	empty, err := repo.ListMisconceptionAnswerEvents(nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("event tanpa answerIDs harus kosong: %+v %v", empty, err)
	}
}

// TestMisconceptionSimilarities_Integration memastikan sinyal kemiripan hanya
// membaca cache untuk pasangan di antara jawaban yang diringkas.
func TestMisconceptionSimilarities_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMisconceptionFixture(t, db)
	repo := repository.NewMisconceptionRepository(db)

	rows, err := repo.ListMisconceptionSimilarities([]int64{fixture.essayAnswer.ID, fixture.gradedEssay.ID})
	if err != nil {
		t.Fatalf("ListMisconceptionSimilarities gagal: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 pasangan cache, didapat %d: %+v", len(rows), rows)
	}
	if rows[0].Score != 0.93 || rows[0].Level != "tinggi" {
		t.Fatalf("isi cache tidak sesuai: %+v", rows[0])
	}

	// Jawaban in_progress tidak ikut diringkas, jadi pasangannya tidak dibaca.
	rows, err = repo.ListMisconceptionSimilarities([]int64{fixture.essayAnswer.ID})
	if err != nil || len(rows) != 0 {
		t.Fatalf("pasangan dengan jawaban di luar daftar tidak boleh kembali: %+v %v", rows, err)
	}
}
