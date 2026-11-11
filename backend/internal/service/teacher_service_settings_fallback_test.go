package service_test

import (
	"testing"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/service"
)

// validFallbackRequest mengembalikan request tanpa ambang tempel (keduanya 0)
// untuk menguji fallback ke Pengaturan Sistem.
func validFallbackRequest() *dto.CreateAssignmentRequest {
	return &dto.CreateAssignmentRequest{
		ClassID: 3,
		Title:   "Kuis Fallback",
		DueAt:   time.Now().Add(24 * time.Hour),
		Questions: []dto.QuestionRequest{
			{OrderNo: 1, Type: "essay", Prompt: "Jelaskan array.", Weight: 100},
		},
	}
}

// fallbackRepo menyiapkan mock guru dengan ambang default dari Pengaturan
// Sistem dan jalur pembuatan tugas yang sukses.
func fallbackRepo(defaultHigh, defaultMedium float64) *mockTeacherRepository {
	return &mockTeacherRepository{
		classSubjectID:     55,
		ownerResult:        true,
		defaultPasteHigh:   defaultHigh,
		defaultPasteMedium: defaultMedium,
		assignmentDetail: assignmentDetailWith("draft", model.Question{
			ID: 1, OrderNo: 1, Type: "essay", Weight: 100,
		}),
	}
}

// TestTeacherService_CreateAssignment_FallbackAmbangSistem memastikan tugas
// baru yang tidak mengisi ambang tempel memakai nilai Pengaturan Sistem.
func TestTeacherService_CreateAssignment_FallbackAmbangSistem(t *testing.T) {
	repo := fallbackRepo(60, 25)
	svc := service.NewTeacherService(repo)

	if _, err := svc.CreateAssignment(11, validFallbackRequest()); err != nil {
		t.Fatalf("CreateAssignment gagal: %v", err)
	}
	if repo.createdAssignment == nil {
		t.Fatal("Tugas tidak dikirim ke repository")
	}
	if repo.createdAssignment.PasteHigh != 60 || repo.createdAssignment.PasteMedium != 25 {
		t.Fatalf("ambang harus mengikuti Pengaturan Sistem 60/25, dapat %v/%v",
			repo.createdAssignment.PasteHigh, repo.createdAssignment.PasteMedium)
	}
}

// TestTeacherService_CreateAssignment_AmbangDiisiTetapDipakai memastikan
// pengisian eksplisit oleh guru menimpa default Pengaturan Sistem.
func TestTeacherService_CreateAssignment_AmbangDiisiTetapDipakai(t *testing.T) {
	repo := fallbackRepo(60, 25)
	svc := service.NewTeacherService(repo)

	req := validFallbackRequest()
	req.PasteHigh = 85
	req.PasteMedium = 40

	if _, err := svc.CreateAssignment(11, req); err != nil {
		t.Fatalf("CreateAssignment gagal: %v", err)
	}
	if repo.createdAssignment.PasteHigh != 85 || repo.createdAssignment.PasteMedium != 40 {
		t.Fatalf("ambang eksplisit tidak dipakai: %v/%v",
			repo.createdAssignment.PasteHigh, repo.createdAssignment.PasteMedium)
	}
}

// TestTeacherService_CreateAssignment_FallbackTetapValidasi memastikan
// validasi high > medium tetap berjalan pada nilai hasil fallback.
func TestTeacherService_CreateAssignment_FallbackTetapValidasi(t *testing.T) {
	svc := service.NewTeacherService(fallbackRepo(20, 30)) // data tidak sah di pengaturan

	_, err := svc.CreateAssignment(11, validFallbackRequest())
	if err != service.ErrPasteThresholdInvalid {
		t.Fatalf("Ekspektasi ErrPasteThresholdInvalid, didapat: %v", err)
	}
}
