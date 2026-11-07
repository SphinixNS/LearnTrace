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

func TestAppendActivityEvents_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedActivityEventFixture(t, db)
	repo := repository.NewStudentRepository(db)

	batch := []model.ActivityEvent{
		{Seq: 1, Type: "session_start", Payload: json.RawMessage(`{}`)},
		{Seq: 2, Type: "type", AnswerID: &fixture.answer.ID, ClientOffsetMs: 100, Payload: json.RawMessage(`{"position":0,"text":"x","length":1}`)},
		{Seq: 3, Type: "blur", Payload: json.RawMessage(`{}`)},
	}
	result, err := repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, batch)
	if err != nil {
		t.Fatalf("AppendActivityEvents gagal: %v", err)
	}
	if result.Accepted != 3 || result.Skipped != 0 || result.LastSeq != 3 {
		t.Fatalf("hasil batch tidak sesuai: %+v", result)
	}

	replay, err := repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, batch[:2])
	if err != nil {
		t.Fatalf("retry batch gagal: %v", err)
	}
	if replay.Accepted != 0 || replay.Skipped != 2 || replay.LastSeq != 3 {
		t.Fatalf("retry harus melewati dua event yang sudah tersimpan: %+v", replay)
	}

	_, err = repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, []model.ActivityEvent{
		{Seq: 5, Type: "focus", Payload: json.RawMessage(`{}`)},
		{Seq: 4, Type: "blur", Payload: json.RawMessage(`{}`)},
	})
	if !errors.Is(err, repository.ErrActivitySequenceInvalid) {
		t.Fatalf("seq lama yang belum pernah ada harus ditolak, didapat %v", err)
	}
	var eventCount int64
	if err := db.Model(&model.ActivityEvent{}).Where("submission_id = ?", fixture.submission.ID).Count(&eventCount).Error; err != nil {
		t.Fatalf("gagal menghitung event: %v", err)
	}
	if eventCount != 3 {
		t.Fatalf("batch tidak valid harus rollback seluruh event, jumlah tersimpan %d", eventCount)
	}

	_, err = repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, []model.ActivityEvent{
		{Seq: 4, Type: "type", AnswerID: &fixture.otherAnswer.ID, Payload: json.RawMessage(`{}`)},
	})
	if !errors.Is(err, repository.ErrActivityAnswerInvalid) {
		t.Fatalf("answer dari submission lain harus ditolak, didapat %v", err)
	}

	_, err = repo.AppendActivityEvents(fixture.otherStudent.ID, fixture.submission.ID, []model.ActivityEvent{
		{Seq: 4, Type: "focus", Payload: json.RawMessage(`{}`)},
	})
	if !errors.Is(err, repository.ErrActivitySubmissionForbidden) {
		t.Fatalf("siswa lain harus ditolak, didapat %v", err)
	}

	if err := db.Model(&fixture.submission).Update("status", "submitted").Error; err != nil {
		t.Fatalf("gagal mengubah status submission: %v", err)
	}
	submittedResult, err := repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, []model.ActivityEvent{
		{Seq: 4, Type: "submit", Payload: json.RawMessage(`{}`)},
	})
	if err != nil {
		t.Fatalf("event pada submission submitted harus diterima: %v", err)
	}
	if submittedResult.Accepted != 1 || submittedResult.LastSeq != 4 {
		t.Fatalf("hasil event submitted tidak sesuai: %+v", submittedResult)
	}

	if err := db.Model(&fixture.submission).Update("status", "graded").Error; err != nil {
		t.Fatalf("gagal mengubah status submission ke graded: %v", err)
	}
	_, err = repo.AppendActivityEvents(fixture.student.ID, fixture.submission.ID, []model.ActivityEvent{
		{Seq: 5, Type: "focus", Payload: json.RawMessage(`{}`)},
	})
	if !errors.Is(err, repository.ErrActivitySubmissionLocked) {
		t.Fatalf("event setelah dinilai harus ditolak, didapat %v", err)
	}
}

type activityEventFixture struct {
	student, otherStudent model.Student
	submission            model.Submission
	answer, otherAnswer   model.Answer
}

func seedActivityEventFixture(t *testing.T, db *gorm.DB) activityEventFixture {
	t.Helper()

	student := createActivityStudent(t, db, "siswa-event@repo.test", "Siswa Event")
	otherStudent := createActivityStudent(t, db, "siswa-lain-event@repo.test", "Siswa Lain")
	teacher := createTeacher(t, db, "guru-event@repo.test", "Guru Event")

	subject := model.Subject{Name: "Mapel Event"}
	mustCreate(t, db, &subject)
	mustCreate(t, db, &model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID})
	class := model.Class{Name: "Kelas Event"}
	mustCreate(t, db, &class)
	classSubject := model.ClassSubject{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID}
	mustCreate(t, db, &classSubject)

	assignment := model.Assignment{
		ClassSubjectID: classSubject.ID,
		CreatedBy:      teacher.ID,
		Title:          "Tugas Event",
		DueAt:          time.Now().Add(time.Hour),
		Status:         "published",
	}
	mustCreate(t, db, &assignment)

	submission := model.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: "in_progress"}
	otherSubmission := model.Submission{AssignmentID: assignment.ID, StudentID: otherStudent.ID, Status: "in_progress"}
	mustCreate(t, db, &submission)
	mustCreate(t, db, &otherSubmission)

	question := model.Question{AssignmentID: assignment.ID, OrderNo: 1, Type: "essay", Prompt: "Soal", Weight: 100}
	mustCreate(t, db, &question)
	answer := model.Answer{SubmissionID: submission.ID, QuestionID: question.ID}
	otherAnswer := model.Answer{SubmissionID: otherSubmission.ID, QuestionID: question.ID}
	mustCreate(t, db, &answer)
	mustCreate(t, db, &otherAnswer)

	return activityEventFixture{
		student: student, otherStudent: otherStudent, submission: submission,
		answer: answer, otherAnswer: otherAnswer,
	}
}

func createActivityStudent(t *testing.T, db *gorm.DB, email, name string) model.Student {
	t.Helper()
	user := model.User{Email: email, PasswordHash: "hash", Role: "student", IsActive: true}
	mustCreate(t, db, &user)
	student := model.Student{UserID: user.ID, Name: name}
	mustCreate(t, db, &student)
	return student
}
