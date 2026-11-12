package service_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/service"
)

// mockSimilarityRepository meniru tabel cache: upsert memberi ID baru pada
// pasangan yang belum ada dan mempertahankan ID saat memperbarui.
type mockSimilarityRepository struct {
	answers     []repository.SimilarityAnswerRow
	answersErr  error
	pasteEvents []repository.SimilarityPasteEvent
	questionOK  bool
	questionErr error

	cached     map[[2]int64]model.SimilarityResult
	cachedErr  error
	upsertErr  error
	upsertCall int
	nextID     int64
}

func newMockSimilarityRepository() *mockSimilarityRepository {
	return &mockSimilarityRepository{
		questionOK: true,
		cached:     make(map[[2]int64]model.SimilarityResult),
		nextID:     1,
	}
}

func (m *mockSimilarityRepository) ListSimilarityAnswers(int64, *int64) ([]repository.SimilarityAnswerRow, error) {
	return m.answers, m.answersErr
}

func (m *mockSimilarityRepository) ListSimilarityPasteEvents(int64) ([]repository.SimilarityPasteEvent, error) {
	return m.pasteEvents, nil
}

func (m *mockSimilarityRepository) ListCachedSimilarities(answerIDs []int64) ([]model.SimilarityResult, error) {
	if m.cachedErr != nil {
		return nil, m.cachedErr
	}
	allowed := make(map[int64]bool, len(answerIDs))
	for _, id := range answerIDs {
		allowed[id] = true
	}

	rows := make([]model.SimilarityResult, 0, len(m.cached))
	for key, row := range m.cached {
		if allowed[key[0]] && allowed[key[1]] {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (m *mockSimilarityRepository) UpsertSimilarities(rows []model.SimilarityResult) error {
	if m.upsertErr != nil {
		return m.upsertErr
	}
	m.upsertCall++
	for _, row := range rows {
		key := [2]int64{row.AnswerIDA, row.AnswerIDB}
		if existing, ok := m.cached[key]; ok {
			row.ID = existing.ID
		} else {
			row.ID = m.nextID
			m.nextID++
		}
		row.CreatedAt = time.Now()
		m.cached[key] = row
	}
	return nil
}

func (m *mockSimilarityRepository) QuestionBelongsToAssignment(int64, int64) (bool, error) {
	return m.questionOK, m.questionErr
}

func similarityAnswer(answerID, questionID, submissionID, studentID int64, name, questionType, content string, updatedAt time.Time) repository.SimilarityAnswerRow {
	return repository.SimilarityAnswerRow{
		AnswerID:        answerID,
		QuestionID:      questionID,
		QuestionPrompt:  "Jelaskan cara menghapus node.",
		QuestionType:    questionType,
		Content:         content,
		AnswerUpdatedAt: updatedAt,
		SubmissionID:    submissionID,
		StudentID:       studentID,
		StudentName:     name,
	}
}

func similarityAssignmentDetail(high, medium float64) *repository.AssignmentDetail {
	return &repository.AssignmentDetail{
		Assignment: model.Assignment{
			ID:               1,
			Title:            "Tugas Struktur Data",
			SimilarityHigh:   high,
			SimilarityMedium: medium,
		},
	}
}

func TestListAssignmentSimilarities_IdenticalAnswersAndCache(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	teacherRepo := &mockTeacherRepository{
		assignmentDetail: similarityAssignmentDetail(90, 80),
		ownerResult:      true,
	}
	similarityRepo := newMockSimilarityRepository()
	similarityRepo.answers = []repository.SimilarityAnswerRow{
		similarityAnswer(101, 11, 201, 1, "Andi", "essay", "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya.", old),
		similarityAnswer(102, 11, 202, 2, "Budi", "essay", "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya.", old),
		similarityAnswer(103, 11, 203, 3, "Citra", "essay", "Basis data relasional menyimpan data pada tabel dengan kunci asing.", old),
	}
	svc := service.NewTeacherSimilarityService(teacherRepo, similarityRepo)

	result, err := svc.ListAssignmentSimilarities(9, 1, nil, 0, 0)
	if err != nil {
		t.Fatalf("ListAssignmentSimilarities gagal: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("expected 1 pasangan, didapat total=%d items=%+v", result.Total, result.Items)
	}

	item := result.Items[0]
	if item.Score != 1 || item.Level != "tinggi" {
		t.Errorf("skor/level tidak sesuai: %+v", item)
	}
	if item.PasteIdentical {
		t.Errorf("tanpa event paste, paste_identical harus false: %+v", item)
	}
	if item.StudentA.Name != "Andi" || item.StudentB.Name != "Budi" {
		t.Errorf("identitas pasangan tidak sesuai: %+v", item)
	}
	if len(item.MatchedParts) == 0 || item.MatchedParts[0].Text == "" {
		t.Errorf("frasa sama harus dikembalikan: %+v", item.MatchedParts)
	}
	// Seluruh pasangan disimpan ke cache, termasuk yang di bawah ambang, agar
	// pembukaan berikutnya tidak perlu menghitung ulang.
	if len(similarityRepo.cached) != 3 {
		t.Fatalf("hasil hitung harus disimpan ke cache, baris cache=%d", len(similarityRepo.cached))
	}

	// Pembukaan kedua memakai cache: tidak ada hitung dan tulis ulang.
	second, err := svc.ListAssignmentSimilarities(9, 1, nil, 1, 20)
	if err != nil {
		t.Fatalf("pembukaan kedua gagal: %v", err)
	}
	if similarityRepo.upsertCall != 1 {
		t.Errorf("pembukaan kedua tidak boleh menulis ulang cache, upsert dipanggil %d kali", similarityRepo.upsertCall)
	}
	if second.Total != 1 || second.Items[0].ResultID == 0 {
		t.Errorf("cache harus mengembalikan result_id: %+v", second)
	}
}

func TestListAssignmentSimilarities_RefreshesStaleCache(t *testing.T) {
	teacherRepo := &mockTeacherRepository{
		assignmentDetail: similarityAssignmentDetail(90, 80),
		ownerResult:      true,
	}
	similarityRepo := newMockSimilarityRepository()
	staleAt := time.Now().Add(-2 * time.Hour)
	similarityRepo.answers = []repository.SimilarityAnswerRow{
		similarityAnswer(101, 11, 201, 1, "Andi", "essay", "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya.", time.Now().Add(-time.Minute)),
		similarityAnswer(102, 11, 202, 2, "Budi", "essay", "Menghapus node dari linked list dilakukan dengan mengubah pointer sebelumnya.", time.Now().Add(-time.Minute)),
	}
	similarityRepo.cached[[2]int64{101, 102}] = model.SimilarityResult{
		ID:           5,
		AnswerIDA:    101,
		AnswerIDB:    102,
		QuestionID:   11,
		Score:        0.2,
		Level:        "rendah",
		MatchedParts: json.RawMessage(`[]`),
		UpdatedAt:    staleAt,
	}

	svc := service.NewTeacherSimilarityService(teacherRepo, similarityRepo)
	result, err := svc.ListAssignmentSimilarities(9, 1, nil, 1, 20)
	if err != nil {
		t.Fatalf("ListAssignmentSimilarities gagal: %v", err)
	}
	if similarityRepo.upsertCall != 1 {
		t.Fatalf("jawaban berubah harus memicu hitung ulang, upsert=%d", similarityRepo.upsertCall)
	}
	if result.Total != 1 || result.Items[0].Score != 1 || result.Items[0].ResultID != 5 {
		t.Fatalf("cache basi harus diperbarui tanpa mengubah result_id: %+v", result.Items)
	}
}

func TestListAssignmentSimilarities_PasteIdenticalBelowThreshold(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	teacherRepo := &mockTeacherRepository{
		assignmentDetail: similarityAssignmentDetail(90, 80),
		ownerResult:      true,
	}
	similarityRepo := newMockSimilarityRepository()
	similarityRepo.answers = []repository.SimilarityAnswerRow{
		similarityAnswer(101, 11, 201, 1, "Andi", "essay", "Lingkaran terhubung memakai pointer antar simpul dan traversal berulang.", old),
		similarityAnswer(102, 11, 202, 2, "Budi", "essay", "Basis data relasional memakai tabel, kunci asing, dan normalisasi data.", old),
	}
	paste := "potongan teks yang ditempel sama persis oleh dua siswa"
	payload, _ := json.Marshal(map[string]any{"text": paste, "length": len(paste)})
	andiAnswer, budiAnswer := int64(101), int64(102)
	similarityRepo.pasteEvents = []repository.SimilarityPasteEvent{
		{SubmissionID: 201, AnswerID: &andiAnswer, Payload: payload},
		{SubmissionID: 202, AnswerID: &budiAnswer, Payload: payload},
	}

	svc := service.NewTeacherSimilarityService(teacherRepo, similarityRepo)
	result, err := svc.ListAssignmentSimilarities(9, 1, nil, 1, 20)
	if err != nil {
		t.Fatalf("ListAssignmentSimilarities gagal: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("tempelan identik harus muncul walau skor rendah: %+v", result)
	}
	item := result.Items[0]
	if !item.PasteIdentical {
		t.Errorf("paste_identical harus true: %+v", item)
	}
	if item.Level != "rendah" {
		t.Errorf("level mengikuti skor apa adanya, didapat %q", item.Level)
	}
	if item.Score >= 0.8 {
		t.Errorf("skor Jaccard jawaban berbeda harus di bawah ambang, didapat %v", item.Score)
	}
}

func TestListAssignmentSimilarities_ShortAndLowPairsExcluded(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	teacherRepo := &mockTeacherRepository{
		assignmentDetail: similarityAssignmentDetail(90, 80),
		ownerResult:      true,
	}

	t.Run("soal short tidak pernah menerima pasangan", func(t *testing.T) {
		similarityRepo := newMockSimilarityRepository()
		similarityRepo.answers = []repository.SimilarityAnswerRow{
			similarityAnswer(101, 11, 201, 1, "Andi", "short", "jawaban singkat yang sama", old),
			similarityAnswer(102, 11, 202, 2, "Budi", "short", "jawaban singkat yang sama", old),
		}
		result, err := service.NewTeacherSimilarityService(teacherRepo, similarityRepo).ListAssignmentSimilarities(9, 1, nil, 1, 20)
		if err != nil {
			t.Fatalf("gagal: %v", err)
		}
		if result.Total != 0 || len(result.Items) != 0 {
			t.Fatalf("soal short tidak boleh dipasangkan: %+v", result)
		}
	})

	t.Run("skor di bawah ambang tanpa tempelan tidak tampil", func(t *testing.T) {
		similarityRepo := newMockSimilarityRepository()
		similarityRepo.answers = []repository.SimilarityAnswerRow{
			similarityAnswer(101, 11, 201, 1, "Andi", "essay", "Lingkaran terhubung memakai pointer antar simpul dan traversal berulang.", old),
			similarityAnswer(102, 11, 202, 2, "Budi", "essay", "Basis data relasional memakai tabel, kunci asing, dan normalisasi data.", old),
		}
		result, err := service.NewTeacherSimilarityService(teacherRepo, similarityRepo).ListAssignmentSimilarities(9, 1, nil, 1, 20)
		if err != nil {
			t.Fatalf("gagal: %v", err)
		}
		if result.Total != 0 || len(result.Items) != 0 {
			t.Fatalf("pasangan di bawah ambang harus kosong: %+v", result)
		}
	})
}

func TestListAssignmentSimilarities_Errors(t *testing.T) {
	t.Run("tugas tidak ada", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{assignmentErr: repository.ErrAssignmentNotFound}
		svc := service.NewTeacherSimilarityService(teacherRepo, newMockSimilarityRepository())
		_, err := svc.ListAssignmentSimilarities(9, 1, nil, 1, 20)
		if !errors.Is(err, service.ErrAssignmentNotFound) {
			t.Fatalf("expected ErrAssignmentNotFound, didapat %v", err)
		}
	})

	t.Run("tugas guru lain", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{
			assignmentDetail: similarityAssignmentDetail(90, 80),
			ownerResult:      false,
		}
		svc := service.NewTeacherSimilarityService(teacherRepo, newMockSimilarityRepository())
		_, err := svc.ListAssignmentSimilarities(9, 1, nil, 1, 20)
		if !errors.Is(err, service.ErrAssignmentForbidden) {
			t.Fatalf("expected ErrAssignmentForbidden, didapat %v", err)
		}
	})

	t.Run("question_id bukan milik tugas", func(t *testing.T) {
		teacherRepo := &mockTeacherRepository{
			assignmentDetail: similarityAssignmentDetail(90, 80),
			ownerResult:      true,
		}
		similarityRepo := newMockSimilarityRepository()
		similarityRepo.questionOK = false
		questionID := int64(99)
		svc := service.NewTeacherSimilarityService(teacherRepo, similarityRepo)
		_, err := svc.ListAssignmentSimilarities(9, 1, &questionID, 1, 20)
		if !errors.Is(err, service.ErrSimilarityQuestionInvalid) {
			t.Fatalf("expected ErrSimilarityQuestionInvalid, didapat %v", err)
		}
	})
}
