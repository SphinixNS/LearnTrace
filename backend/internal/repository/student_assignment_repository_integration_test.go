package repository_test

import (
	"testing"

	"backend/internal/model"
	"backend/internal/repository"
)

func TestStudentAssignmentList_IncludesSubjectAndAssignmentStatuses(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	var classSubject model.ClassSubject
	if err := db.First(&classSubject, fixture.assignment.ClassSubjectID).Error; err != nil {
		t.Fatalf("gagal mengambil relasi kelas-mapel: %v", err)
	}

	items, _, err := repo.ListAssignments(fixture.notStarted.ID, nil, nil, 1, 20)
	if err != nil {
		t.Fatalf("gagal mengambil daftar tugas siswa: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("mengharapkan satu tugas, mendapat %d", len(items))
	}
	if items[0].SubjectID != classSubject.SubjectID || items[0].AssignmentStatus != "published" {
		t.Fatalf("ID mapel/status assignment tidak sesuai: %+v", items[0])
	}
	subjects, err := repo.ListStudentSubjectOptions(fixture.notStarted.ID)
	if err != nil {
		t.Fatalf("gagal mengambil opsi mapel siswa: %v", err)
	}
	if len(subjects) != 1 || subjects[0].ID != classSubject.SubjectID {
		t.Fatalf("opsi mapel siswa tidak sesuai: %+v", subjects)
	}

	if err := db.Model(&fixture.assignment).Update("status", "closed").Error; err != nil {
		t.Fatalf("gagal menutup tugas fixture: %v", err)
	}
	closed := "closed"
	items, _, err = repo.ListAssignments(fixture.notStarted.ID, &closed, nil, 1, 20)
	if err != nil {
		t.Fatalf("gagal mengambil daftar tugas tertutup: %v", err)
	}
	if len(items) != 1 || items[0].AssignmentStatus != "closed" {
		t.Fatalf("status assignment tertutup harus dibedakan dari status pengerjaan: %+v", items)
	}
}

func TestStudentDashboardCounts_AssignmentIDSubqueriesAreQualified(t *testing.T) {
	db := newIntegrationDB(t)
	fixture := seedMonitoringFixture(t, db)
	repo := repository.NewStudentRepository(db)

	counts, err := repo.GetDashboardCounts(fixture.submitted.StudentID)
	if err != nil {
		t.Fatalf("GetDashboardCounts gagal: %v", err)
	}
	if counts.NotStarted != 0 || counts.Submitted != 1 || counts.InProgress != 0 {
		t.Fatalf("jumlah status tugas tidak sesuai: %+v", counts)
	}
}
