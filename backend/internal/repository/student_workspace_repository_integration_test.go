package repository_test

import (
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

func TestFindStudentSubmissionDetail_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	ctx, err := repo.FindStudentSubmissionDetail(fixture.submitted.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	if ctx.Title != "Tugas Monitoring" || ctx.Submission.AssignmentID != fixture.assignment.ID {
		t.Errorf("identitas tugas tidak sesuai: %+v", ctx)
	}
	if ctx.Submission.StudentID != fixture.submitted.StudentID || ctx.Submission.Status != "submitted" {
		t.Errorf("identitas pengerjaan tidak sesuai: %+v", ctx.Submission)
	}
	if ctx.Submission.StartedAt == nil || ctx.Submission.SubmittedAt == nil {
		t.Errorf("waktu pengerjaan harus terisi: %+v", ctx.Submission)
	}
	if len(ctx.Questions) != 2 {
		t.Fatalf("expected 2 soal, got %d", len(ctx.Questions))
	}
	essay := ctx.Questions[0]
	if essay.OrderNo != 1 || essay.Type != "essay" || essay.Prompt != "Jelaskan array." || essay.Weight != 60 {
		t.Errorf("soal pertama tidak sesuai: %+v", essay)
	}
	if essay.AnswerID == 0 || essay.Content == nil || *essay.Content != "Array menyimpan elemen berurutan di memori." {
		t.Errorf("jawaban soal pertama tidak ikut termuat: %+v", essay)
	}
	short := ctx.Questions[1]
	if short.OrderNo != 2 || short.Type != "short" || short.Content == nil || *short.Content != "O(log n)" {
		t.Errorf("soal kedua tidak sesuai: %+v", short)
	}

	// Pengerjaan yang masih berjalan: soal tanpa baris Answer tetap muncul
	// dengan answer_id 0 dan content kosong.
	inProgress, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail in_progress gagal: %v", err)
	}
	if len(inProgress.Questions) != 2 {
		t.Fatalf("expected 2 soal, got %d", len(inProgress.Questions))
	}
	if inProgress.Questions[0].AnswerID == 0 || inProgress.Questions[0].Content == nil {
		t.Errorf("jawaban yang sudah tersimpan harus termuat: %+v", inProgress.Questions[0])
	}
	if inProgress.Questions[1].AnswerID != 0 || inProgress.Questions[1].Content != nil {
		t.Errorf("soal tanpa jawaban harus answer_id 0 dan content null: %+v", inProgress.Questions[1])
	}

	if _, err := repo.FindStudentSubmissionDetail(999999); err != gorm.ErrRecordNotFound {
		t.Fatalf("pengerjaan tidak ada harus gorm.ErrRecordNotFound, didapat %v", err)
	}
}

func TestFindAnswerContext_AndUpdateContent_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	ctx, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	answerID := ctx.Questions[0].AnswerID
	if answerID == 0 {
		t.Fatal("jawaban soal pertama harus ada")
	}

	answerCtx, err := repo.FindAnswerContext(answerID)
	if err != nil {
		t.Fatalf("FindAnswerContext gagal: %v", err)
	}
	if answerCtx.SubmissionID != fixture.inProgress.ID || answerCtx.StudentID != fixture.inProgress.StudentID {
		t.Errorf("pemilik jawaban tidak sesuai: %+v", answerCtx)
	}
	if answerCtx.Status != "in_progress" || answerCtx.StartedAt == nil {
		t.Errorf("status/waktu pengerjaan tidak sesuai: %+v", answerCtx)
	}
	if answerCtx.DueAt.IsZero() || answerCtx.SubmissionAt.IsZero() {
		t.Errorf("due_at dan waktu dibuat harus terisi: %+v", answerCtx)
	}

	newContent := "Jawaban yang sudah diperbarui tanpa dipotong. 😀"
	now := time.Now().Truncate(time.Millisecond)
	saved, err := repo.UpdateAnswerContent(answerCtx.StudentID, answerID, newContent, now)
	if err != nil {
		t.Fatalf("UpdateAnswerContent gagal: %v", err)
	}
	if !saved {
		t.Fatalf("jawaban milik sendiri yang sedang berjalan harus bisa disimpan")
	}

	updated, err := repo.FindStudentSubmissionDetail(fixture.inProgress.ID)
	if err != nil {
		t.Fatalf("memuat ulang workspace gagal: %v", err)
	}
	if updated.Questions[0].Content == nil || *updated.Questions[0].Content != newContent {
		t.Errorf("isi jawaban tidak tersimpan apa adanya: %+v", updated.Questions[0].Content)
	}

	if _, err := repo.FindAnswerContext(999999); err != gorm.ErrRecordNotFound {
		t.Fatalf("jawaban tidak ada harus gorm.ErrRecordNotFound, didapat %v", err)
	}
}


// TestUpdateAnswerContent_AtomicRules_Integration memastikan UPDATE atomik
// menolak pemilik lain, jawaban yang tidak ada, dan waktu yang sudah habis.
func TestUpdateAnswerContent_AtomicRules_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	teacher := createTeacher(t, db, "guru-atomik@repo.test", "Guru Atomik")

	subject := model.Subject{Name: "Mapel Atomik"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})
	class := model.Class{Name: "Kelas Atomik"}
	mustCreate(t, db, &class)
	mustCreate(t, db, &model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID})

	timeLimit := 30
	assignment := model.Assignment{
		ClassSubjectID:   class.ID,
		CreatedBy:        teacher.ID,
		Title:            "Tugas Atomik",
		DueAt:            time.Now().Add(24 * time.Hour),
		Status:           "published",
		TimeLimitMinutes: &timeLimit,
	}
	mustCreate(t, db, &assignment)
	question := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Soal 1", Weight: 100}
	mustCreate(t, db, &question)

	owner := createActivityStudent(t, db, "pemilik@atomik.test", "Pemilik Jawaban")
	other := createActivityStudent(t, db, "lain@atomik.test", "Siswa Lain")
	mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: owner.ID})
	mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: other.ID})

	inProgress := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    owner.ID,
		Status:       "in_progress",
		StartedAt:    startedAtPtr(time.Now().Add(-5 * time.Minute)),
	}
	mustCreate(t, db, &inProgress)
	mustCreate(t, db, &model.Answer{SubmissionID: inProgress.ID, QuestionID: question.ID})

	repo := repository.NewStudentRepository(db)
	ctx, err := repo.FindStudentSubmissionDetail(inProgress.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	answerID := ctx.Questions[0].AnswerID
	if answerID == 0 {
		t.Fatal("jawaban harus sudah dibuat")
	}

	now := time.Now()
	if saved, err := repo.UpdateAnswerContent(other.ID, answerID, "bukan milikku", now); err != nil || saved {
		t.Fatalf("jawaban milik siswa lain harus ditolak: saved=%v err=%v", saved, err)
	}
	if saved, err := repo.UpdateAnswerContent(owner.ID, 999999, "jawaban hantu", now); err != nil || saved {
		t.Fatalf("jawaban yang tidak ada harus ditolak: saved=%v err=%v", saved, err)
	}
	if saved, err := repo.UpdateAnswerContent(owner.ID, answerID, "waktu masih berjalan", now); err != nil || !saved {
		t.Fatalf("jawaban pengerjaan berjalan harus diterima: saved=%v err=%v", saved, err)
	}

	// Waktu pengerjaan habis: tugas kedua (satu siswa satu submission per
	// tugas), mulai 2 jam lalu, batas 30 menit, dan due_at jauh.
	expiredAssignment := model.Assignment{
		ClassSubjectID:   class.ID,
		CreatedBy:        teacher.ID,
		Title:            "Tugas Atomik Kedaluwarsa",
		DueAt:            time.Now().Add(24 * time.Hour),
		Status:           "published",
		TimeLimitMinutes: &timeLimit,
	}
	mustCreate(t, db, &expiredAssignment)
	mustCreate(t, db, &model.Question{AssignmentID: expiredAssignment.ID, OrderNo: 1, Type: "essay", Prompt: "Soal 1", Weight: 100})

	expired := model.Submission{
		AssignmentID: expiredAssignment.ID,
		StudentID:    owner.ID,
		Status:       "in_progress",
		StartedAt:    startedAtPtr(time.Now().Add(-2 * time.Hour)),
	}
	mustCreate(t, db, &expired)
	mustCreate(t, db, &model.Answer{SubmissionID: expired.ID, QuestionID: expiredAssignment.ID})

	expiredCtx, err := repo.FindStudentSubmissionDetail(expired.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail expired gagal: %v", err)
	}
	if saved, err := repo.UpdateAnswerContent(owner.ID, expiredCtx.Questions[0].AnswerID, "terlambat", now); err != nil || saved {
		t.Fatalf("simpan setelah waktu habis harus ditolak: saved=%v err=%v", saved, err)
	}
}

// startedAtPtr adalah helper kecil untuk *time.Time pada seed.
func startedAtPtr(t time.Time) *time.Time { return &t }

// TestSubmitSubmission_RoundsTotalScore_Integration memastikan total_score
// hasil auto-grade dibulatkan ke dua desimal, bukan 0.30000000000000004.
func TestSubmitSubmission_RoundsTotalScore_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	teacher := createTeacher(t, db, "guru-bulat@repo.test", "Guru Bulat")

	subject := model.Subject{Name: "Mapel Bulat"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})
	class := model.Class{Name: "Kelas Bulat"}
	mustCreate(t, db, &class)
	mustCreate(t, db, &model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID})

	assignment := model.Assignment{
		ClassSubjectID: class.ID,
		CreatedBy:      teacher.ID,
		Title:          "Tugas Bulat",
		DueAt:          time.Now().Add(24 * time.Hour),
		Status:         "published",
	}
	mustCreate(t, db, &assignment)
	keySatu := "satu"
	keyDua := "dua"
	mustCreate(t, db, &model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "short", Prompt: "Soal 1", Weight: 0.1, AnswerKey: &keySatu})
	mustCreate(t, db, &model.Question{AssignmentID: assignment.ID, OrderNo: 2, Type: "short", Prompt: "Soal 2", Weight: 0.2, AnswerKey: &keyDua})

	student := createActivityStudent(t, db, "bulat@repo.test", "Siswa Bulat")
	mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: student.ID})

	submission := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    student.ID,
		Status:       "in_progress",
		StartedAt:    startedAtPtr(time.Now().Add(-5 * time.Minute)),
	}
	mustCreate(t, db, &submission)

	questions := []model.Question{}
	if err := db.Where("assignment_id = ?", assignment.ID).Order("order_no ASC").Find(&questions).Error; err != nil {
		t.Fatalf("gagal membaca soal: %v", err)
	}
	contentSatu := "satu"
	contentDua := "dua"
	mustCreate(t, db, &model.Answer{SubmissionID: submission.ID, QuestionID: questions[0].ID, Content: &contentSatu})
	mustCreate(t, db, &model.Answer{SubmissionID: submission.ID, QuestionID: questions[1].ID, Content: &contentDua})

	repo := repository.NewStudentRepository(db)
	result, err := repo.SubmitSubmission(submission.ID, time.Now().UTC())
	if err != nil {
		t.Fatalf("SubmitSubmission gagal: %v", err)
	}
	if result.AutoGradedCount != 2 {
		t.Fatalf("kedua jawaban short harus dinilai otomatis: %+v", result)
	}
	// 0.1 + 0.2 pada float menghasilkan 0.30000000000000004; total yang
	// dikembalikan API harus sudah dibulatkan ke 0.3.
	if result.Submission.TotalScore == nil || *result.Submission.TotalScore != 0.3 {
		t.Fatalf("total nilai harus dibulatkan ke 0.3, didapat %+v", result.Submission.TotalScore)
	}
}

// TestUpdateAnswerContent_LongContentNoTruncation_Integration memastikan
// jawaban sepanjang batas API 100.000 karakter tersimpan penuh, bukan terpotong
// senyap ke 65.535 byte oleh kolom lama.
func TestUpdateAnswerContent_LongContentNoTruncation_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	teacher := createTeacher(t, db, "guru-panjang@repo.test", "Guru Panjang")

	subject := model.Subject{Name: "Mapel Panjang"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})
	class := model.Class{Name: "Kelas Panjang"}
	mustCreate(t, db, &class)
	cs := model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID}
	mustCreate(t, db, &cs)

	assignment := model.Assignment{ClassSubjectID: cs.ID, CreatedBy: teacher.ID, Title: "Tugas Panjang", DueAt: time.Now().Add(24 * time.Hour), Status: "published"}
	mustCreate(t, db, &assignment)
	question := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Soal 1", Weight: 100}
	mustCreate(t, db, &question)

	student := createActivityStudent(t, db, "panjang@repo.test", "Siswa Panjang")
	mustCreate(t, db, &model.ClassStudent{ClassID: class.ID, StudentID: student.ID})

	submission := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    student.ID,
		Status:       "in_progress",
		StartedAt:    startedAtPtr(time.Now().Add(-5 * time.Minute)),
	}
	mustCreate(t, db, &submission)
	mustCreate(t, db, &model.Answer{SubmissionID: submission.ID, QuestionID: question.ID})

	repo := repository.NewStudentRepository(db)
	ctx, err := repo.FindStudentSubmissionDetail(submission.ID)
	if err != nil {
		t.Fatalf("FindStudentSubmissionDetail gagal: %v", err)
	}
	answerID := ctx.Questions[0].AnswerID

	big := make([]byte, 100000)
	for i := range big {
		big[i] = byte('a' + i%26)
	}
	saved, err := repo.UpdateAnswerContent(student.ID, answerID, string(big), time.Now())
	if err != nil {
		t.Fatalf("UpdateAnswerContent 100.000 karakter gagal: %v", err)
	}
	if !saved {
		t.Fatalf("jawaban sepanjang batas API harus disimpan")
	}

	var stored string
	if err := db.Raw("SELECT content FROM `answer` WHERE id = ?", answerID).Scan(&stored).Error; err != nil {
		t.Fatalf("membaca ulang jawaban gagal: %v", err)
	}
	if len(stored) != 100000 {
		t.Fatalf("TERPOTONG SENYAP: tersimpan %d dari 100.000 karakter", len(stored))
	}

	var colType string
	if err := db.Raw("SELECT DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_NAME = 'answer' AND COLUMN_NAME = 'content' AND TABLE_SCHEMA = DATABASE()").Scan(&colType).Error; err != nil {
		t.Fatalf("cek tipe kolom gagal: %v", err)
	}
	if colType != "mediumtext" {
		t.Fatalf("answer.content harus mediumtext, didapat %s", colType)
	}
}