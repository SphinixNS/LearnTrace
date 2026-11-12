package repository_test

import (
	"encoding/json"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

type similarityFixture struct {
	teacher    model.Teacher
	assignment model.Assignment
	questions  []model.Question
	essay      model.Question
	short      model.Question
	andiAnswer model.Answer
	budiAnswer model.Answer
}

func seedSimilarityFixture(t *testing.T, db *gorm.DB) similarityFixture {
	t.Helper()

	teacher := createTeacher(t, db, "guru-similarity@repo.test", "Bu Sari")

	subject := model.Subject{Name: "Struktur Data"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})

	class := model.Class{Name: "Kelas Kemiripan"}
	mustCreate(t, db, &class)
	classSubject := model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID}
	mustCreate(t, db, &classSubject)

	assignment := model.Assignment{
		ClassSubjectID:   classSubject.ID,
		CreatedBy:        teacher.ID,
		Title:            "Tugas Kemiripan",
		DueAt:            time.Now().Add(24 * time.Hour),
		Status:           "published",
		SimilarityHigh:   90,
		SimilarityMedium: 80,
	}
	mustCreate(t, db, &assignment)

	essay := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Jelaskan linked list.", Weight: 60}
	answerKey := "O(1)"
	short := model.Question{AssignmentID: assignment.ID, OrderNo: 2, Type: "short", Prompt: "Kompleksitas sisip depan?", Weight: 40, AnswerKey: &answerKey}
	mustCreate(t, db, &essay)
	mustCreate(t, db, &short)

	andi := createActivityStudent(t, db, "andi@similarity.test", "Andi Pratama")
	budi := createActivityStudent(t, db, "budi@similarity.test", "Budi Hartono")
	citra := createActivityStudent(t, db, "citra@similarity.test", "Citra Lestari")
	for _, student := range []model.Student{andi, budi, citra} {
		mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: student.ID})
	}

	andiSubmission := model.Submission{AssignmentID: assignment.ID, StudentID: andi.ID, Status: "submitted"}
	budiSubmission := model.Submission{AssignmentID: assignment.ID, StudentID: budi.ID, Status: "graded"}
	citraSubmission := model.Submission{AssignmentID: assignment.ID, StudentID: citra.ID, Status: "in_progress"}
	mustCreate(t, db, &andiSubmission)
	mustCreate(t, db, &budiSubmission)
	mustCreate(t, db, &citraSubmission)

	andiEssay := "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya."
	budiEssay := "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya."
	citraEssay := "Jawaban yang masih dikerjakan tidak ikut dibandingkan."
	andiShort := "O(1)"
	budiShort := "O(1)"

	andiAnswer := model.Answer{SubmissionID: andiSubmission.ID, QuestionID: essay.ID, Content: &andiEssay}
	budiAnswer := model.Answer{SubmissionID: budiSubmission.ID, QuestionID: essay.ID, Content: &budiEssay}
	mustCreate(t, db, &andiAnswer)
	mustCreate(t, db, &budiAnswer)
	mustCreate(t, db, &model.Answer{SubmissionID: citraSubmission.ID, QuestionID: essay.ID, Content: &citraEssay})
	mustCreate(t, db, &model.Answer{SubmissionID: andiSubmission.ID, QuestionID: short.ID, Content: &andiShort})
	mustCreate(t, db, &model.Answer{SubmissionID: budiSubmission.ID, QuestionID: short.ID, Content: &budiShort})

	andiAnswerID, budiAnswerID := andiAnswer.ID, budiAnswer.ID
	pasteText := "potongan teks yang ditempel sama persis oleh dua siswa"
	pastePayload, _ := json.Marshal(map[string]any{"text": pasteText, "length": len(pasteText)})
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: andiSubmission.ID, AnswerID: &andiAnswerID, Seq: 1, Type: "paste",
		ClientOffsetMs: 1000, Payload: pastePayload,
	})
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: budiSubmission.ID, AnswerID: &budiAnswerID, Seq: 1, Type: "drop",
		ClientOffsetMs: 2000, Payload: pastePayload,
	})
	mustCreate(t, db, &model.ActivityEvent{
		SubmissionID: andiSubmission.ID, Seq: 2, Type: "type",
		ClientOffsetMs: 3000, Payload: json.RawMessage(`{"length":5}`),
	})

	return similarityFixture{
		teacher:    teacher,
		assignment: assignment,
		questions:  []model.Question{essay, short},
		essay:      essay,
		short:      short,
		andiAnswer: andiAnswer,
		budiAnswer: budiAnswer,
	}
}

func TestListSimilarityAnswers_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedSimilarityFixture(t, db)
	repo := repository.NewSimilarityRepository(db)

	rows, err := repo.ListSimilarityAnswers(fixture.assignment.ID, nil)
	if err != nil {
		t.Fatalf("ListSimilarityAnswers gagal: %v", err)
	}
	// Hanya dua jawaban essay dari pengerjaan submitted/graded. Jawaban short
	// dan pengerjaan in_progress tidak ikut.
	if len(rows) != 2 {
		t.Fatalf("expected 2 jawaban dibandingkan, didapat %d: %+v", len(rows), rows)
	}
	if rows[0].AnswerID != fixture.andiAnswer.ID || rows[1].AnswerID != fixture.budiAnswer.ID {
		t.Errorf("urutan jawaban tidak sesuai: %+v", rows)
	}
	if rows[0].QuestionType != "essay" || rows[0].QuestionPrompt != "Jelaskan linked list." {
		t.Errorf("identitas soal tidak sesuai: %+v", rows[0])
	}
	if rows[0].StudentName != "Andi Pratama" || rows[0].StudentID == 0 {
		t.Errorf("identitas siswa tidak sesuai: %+v", rows[0])
	}

	questionID := fixture.essay.ID
	filtered, err := repo.ListSimilarityAnswers(fixture.assignment.ID, &questionID)
	if err != nil || len(filtered) != 2 {
		t.Fatalf("filter soal essay gagal: %+v %v", filtered, err)
	}
	shortID := fixture.short.ID
	shortRows, err := repo.ListSimilarityAnswers(fixture.assignment.ID, &shortID)
	if err != nil || len(shortRows) != 0 {
		t.Fatalf("soal short tidak boleh punya baris pembanding: %+v %v", shortRows, err)
	}

	belongs, err := repo.QuestionBelongsToAssignment(fixture.assignment.ID, fixture.essay.ID)
	if err != nil || !belongs {
		t.Fatalf("question_id tugas ini harus dianggap milik tugas: %v %v", belongs, err)
	}
	belongs, err = repo.QuestionBelongsToAssignment(fixture.assignment.ID+999, fixture.essay.ID)
	if err != nil || belongs {
		t.Fatalf("question_id tugas lain harus ditolak: %v %v", belongs, err)
	}
}

func TestSimilarityPasteEvents_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedSimilarityFixture(t, db)
	repo := repository.NewSimilarityRepository(db)

	events, err := repo.ListSimilarityPasteEvents(fixture.assignment.ID)
	if err != nil {
		t.Fatalf("ListSimilarityPasteEvents gagal: %v", err)
	}
	// Event paste dan drop ikut; event type tidak.
	if len(events) != 2 {
		t.Fatalf("expected 2 event paste/drop, didapat %d", len(events))
	}
	if events[0].AnswerID == nil || *events[0].AnswerID != fixture.andiAnswer.ID {
		t.Errorf("event pertama harus milik jawaban Andi: %+v", events[0])
	}
	if text := string(events[0].Payload); text == "" {
		t.Error("payload event harus ikut dimuat")
	}
}

func TestUpsertAndListCachedSimilarities_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedSimilarityFixture(t, db)
	repo := repository.NewSimilarityRepository(db)

	now := time.Now().Truncate(time.Millisecond)
	answerA, answerB := fixture.andiAnswer.ID, fixture.budiAnswer.ID
	if answerA > answerB {
		answerA, answerB = answerB, answerA
	}
	matchedParts, _ := json.Marshal([]map[string]string{{"text": "menghapus node dari linked list"}})

	rows := []model.SimilarityResult{{
		AnswerIDA:      answerA,
		AnswerIDB:      answerB,
		QuestionID:     fixture.essay.ID,
		Score:          0.75,
		Level:          "sedang",
		PasteIdentical: true,
		MatchedParts:   matchedParts,
		UpdatedAt:      now,
	}}
	if err := repo.UpsertSimilarities(rows); err != nil {
		t.Fatalf("UpsertSimilarities gagal: %v", err)
	}

	cached, err := repo.ListCachedSimilarities([]int64{answerA, answerB})
	if err != nil {
		t.Fatalf("ListCachedSimilarities gagal: %v", err)
	}
	if len(cached) != 1 {
		t.Fatalf("expected 1 baris cache, didapat %d", len(cached))
	}
	first := cached[0]
	if first.ID == 0 || first.Score != 0.75 || first.Level != "sedang" || !first.PasteIdentical {
		t.Fatalf("isi cache tidak sesuai: %+v", first)
	}
	if first.QuestionID != fixture.essay.ID || string(first.MatchedParts) != string(matchedParts) {
		t.Errorf("question_id/matched_parts tidak tersimpan: %+v", first)
	}

	// Upsert kedua memperbarui baris yang sama, bukan menambah pasangan baru.
	rows[0].Score = 0.91
	rows[0].Level = "tinggi"
	rows[0].PasteIdentical = false
	rows[0].UpdatedAt = now.Add(time.Second)
	if err := repo.UpsertSimilarities(rows); err != nil {
		t.Fatalf("UpsertSimilarities kedua gagal: %v", err)
	}

	cached, err = repo.ListCachedSimilarities([]int64{answerA, answerB})
	if err != nil || len(cached) != 1 {
		t.Fatalf("upsert harus memperbarui baris yang sama: %d %v", len(cached), err)
	}
	if cached[0].ID != first.ID || cached[0].Score != 0.91 || cached[0].Level != "tinggi" || cached[0].PasteIdentical {
		t.Fatalf("baris cache tidak diperbarui: %+v", cached[0])
	}

	// Pasangan di luar answerIDs tidak dikembalikan.
	empty, err := repo.ListCachedSimilarities([]int64{fixture.andiAnswer.ID})
	if err != nil || len(empty) != 0 {
		t.Fatalf("pasangan dengan jawaban di luar daftar tidak boleh kembali: %+v %v", empty, err)
	}
}
