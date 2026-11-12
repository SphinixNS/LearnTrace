package migrations

import (
	"reflect"
	"strings"
	"testing"

	"github.com/laijunbin/go-migrate/config"
)

// TestHardenDatabaseConstraintsRegistered memastikan migrasi BE-01 terdaftar
// dan tidak lagi paling akhir begitu ada migrasi berikutnya yang mengubah
// tabel hasilnya (schema_test tetap memvalidasi skema final).
func TestHardenDatabaseConstraintsRegistered(t *testing.T) {
	if len(config.Migrations) == 0 {
		t.Fatal("tidak ada migrasi yang terdaftar")
	}

	found := false
	for _, migration := range config.Migrations {
		if strings.Contains(reflect.TypeOf(migration).String(), "HardenDatabaseConstraints") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("migrasi BE-01 (hardening) tidak terdaftar")
	}
}

// TestEnlargeAnswerContentRegistered memastikan migrasi BE-12 (perbesaran
// kolom content jawaban) tetap terdaftar setelah migrasi berikutnya ditambah.
func TestEnlargeAnswerContentRegistered(t *testing.T) {
	if len(config.Migrations) == 0 {
		t.Fatal("tidak ada migrasi yang terdaftar")
	}

	found := false
	for _, migration := range config.Migrations {
		if strings.Contains(reflect.TypeOf(migration).String(), "EnlargeAnswerContent") {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("migrasi perbesaran kolom answer (BE-12) tidak terdaftar")
	}
}

// TestHardenDatabaseConstraintsStatements memeriksa bahwa setiap aturan BE-01
// benar-benar ada di daftar SQL yang dijalankan.
func TestHardenDatabaseConstraintsStatements(t *testing.T) {
	required := []struct {
		name     string
		fragment string
	}{
		// 1. Soft delete dihapus.
		{"hapus deleted_at Class", "ALTER TABLE `Class` DROP COLUMN `deleted_at`"},
		{"hapus deleted_at Subject", "ALTER TABLE `Subject` DROP COLUMN `deleted_at`"},
		{"hapus deleted_at Assignment", "ALTER TABLE `Assignment` DROP COLUMN `deleted_at`"},
		{"hapus deleted_at Question", "ALTER TABLE `Question` DROP COLUMN `deleted_at`"},

		// 2. Aturan tidak boleh dobel.
		{"unique Submission", "ALTER TABLE `Submission` ADD UNIQUE KEY `uq_submission_assignment_student` (`assignment_id`, `student_id`)"},
		{"unique Answer", "ALTER TABLE `Answer` ADD UNIQUE KEY `uq_answer_submission_question` (`submission_id`, `question_id`)"},
		{"unique ActivityEvent", "ALTER TABLE `ActivityEvent` ADD UNIQUE KEY `uq_activityevent_submission_seq` (`submission_id`, `seq`)"},
		{"unique Question", "ALTER TABLE `Question` ADD UNIQUE KEY `uq_question_assignment_order` (`assignment_id`, `order_no`)"},
		{"unique ClassSubject", "ALTER TABLE `ClassSubject` ADD UNIQUE KEY `uq_classsubject_class_subject` (`class_id`, `subject_id`)"},
		{"unique TeacherSubject", "ALTER TABLE `TeacherSubject` ADD UNIQUE KEY `uq_teachersubject_teacher_subject` (`teacher_id`, `subject_id`)"},
		{"unique AIReferenceAnswer", "ALTER TABLE `AIReferenceAnswer` ADD UNIQUE KEY `uq_aireference_question_model` (`question_id`, `model`)"},
		{"unique SimilarityResult", "ALTER TABLE `SimilarityResult` ADD UNIQUE KEY `uq_similarityresult_answer_pair` (`answer_id_a`, `answer_id_b`)"},
		{"urutan pasangan SimilarityResult", "CHECK (`answer_id_a` < `answer_id_b`)"},

		// 3. FK komposit guru-mapel.
		{"fk komposit ClassSubject", "FOREIGN KEY (`teacher_id`, `subject_id`) REFERENCES `TeacherSubject` (`teacher_id`, `subject_id`)"},

		// 4. Tipe JSON.
		{"payload JSON", "ALTER TABLE `ActivityEvent` MODIFY `payload` JSON NULL"},
		{"alt_keywords JSON", "ALTER TABLE `Question` MODIFY `alt_keywords` JSON NULL"},

		// 5. Presisi milidetik.
		{"created_at DATETIME(3)", "ALTER TABLE `ActivityEvent` MODIFY `created_at` DATETIME(3) NOT NULL"},

		// 6. Pemeriksaan nilai.
		{"check role", "`chk_user_role` CHECK (`role` IN ('admin', 'teacher', 'student'))"},
		{"check status tugas", "`chk_assignment_status` CHECK (`status` IN ('draft', 'published', 'closed'))"},
		{"check status pengerjaan", "`chk_submission_status` CHECK (`status` IN ('not_started', 'in_progress', 'submitted', 'graded'))"},
		{"check tipe soal", "`chk_question_type` CHECK (`type` IN ('essay', 'code', 'query', 'short'))"},

		// 7. Index pencarian.
		{"index Submission", "ALTER TABLE `Submission` ADD INDEX `idx_submission_assignment_status` (`assignment_id`, `status`)"},
		{"index ActivityEvent", "ALTER TABLE `ActivityEvent` ADD INDEX `idx_activityevent_submission_type` (`submission_id`, `type`)"},
		{"index Answer", "ALTER TABLE `Answer` ADD INDEX `idx_answer_submission_id` (`submission_id`)"},
	}

	all := strings.Join(hardenUpStatements, "\n")
	for _, req := range required {
		if !strings.Contains(all, req.fragment) {
			t.Errorf("aturan %q tidak ada di migrasi: %s", req.name, req.fragment)
		}
	}
}

// TestHardenDatabaseConstraintsStatementsValid memastikan setiap pernyataan
// berupa satu ALTER TABLE utuh dan tidak ada duplikat.
func TestHardenDatabaseConstraintsStatementsValid(t *testing.T) {
	seen := make(map[string]bool, len(hardenUpStatements))

	for _, statement := range hardenUpStatements {
		if !strings.HasPrefix(statement, "ALTER TABLE ") {
			t.Errorf("pernyataan harus berupa ALTER TABLE: %s", statement)
		}
		if strings.Count(statement, ";") != 0 {
			t.Errorf("satu pernyataan tidak boleh berisi beberapa query: %s", statement)
		}
		if seen[statement] {
			t.Errorf("pernyataan dobel: %s", statement)
		}
		seen[statement] = true
	}

	if len(hardenDownStatements) == 0 {
		t.Fatal("Down() harus mengembalikan perubahan")
	}
}
