package migrations

import (
	"fmt"

	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

// BE-01 — Aturan database yang mencegah data dobel.
//
// DSL go-migrate tidak bisa membuat unique composite, CHECK constraint, atau
// mengubah tipe kolom, jadi migrasi ini menjalankan SQL mentah. Migrasi lama
// sengaja tidak diubah karena sudah dijalankan di database anggota tim lain.
func init() {
	config.Migrations = append(config.Migrations, HardenDatabaseConstraints())
}

type HardenDatabaseConstraintsTable struct{}

func HardenDatabaseConstraints() interfaces.Migration {
	return &HardenDatabaseConstraintsTable{}
}

func (t *HardenDatabaseConstraintsTable) Up() error {
	return execStatements(hardenUpStatements)
}

func (t *HardenDatabaseConstraintsTable) Down() error {
	return execStatements(hardenDownStatements)
}

// execStatements menjalankan semua pernyataan pada satu koneksi.
func execStatements(statements []string) error {
	driver, err := mysql.NewDriver()
	if err != nil {
		return fmt.Errorf("gagal membuka koneksi database: %w", err)
	}
	defer driver.Close()

	for _, statement := range statements {
		if _, err := driver.Execute(statement); err != nil {
			return fmt.Errorf("gagal menjalankan %q: %w", statement, err)
		}
	}

	return nil
}

// hardenUpStatements dipakai juga oleh test untuk memastikan setiap aturan
// BE-01 benar-benar ada di migrasi.
var hardenUpStatements = []string{
	// 1. Hapus cara lama menyembunyikan data terhapus (soft delete).
	"ALTER TABLE `Class` DROP COLUMN `deleted_at`",
	"ALTER TABLE `Subject` DROP COLUMN `deleted_at`",
	"ALTER TABLE `Assignment` DROP COLUMN `deleted_at`",
	"ALTER TABLE `Question` DROP COLUMN `deleted_at`",

	// 2. Aturan tidak boleh dobel.
	"ALTER TABLE `Submission` ADD UNIQUE KEY `uq_submission_assignment_student` (`assignment_id`, `student_id`)",
	"ALTER TABLE `Answer` ADD UNIQUE KEY `uq_answer_submission_question` (`submission_id`, `question_id`)",
	"ALTER TABLE `ActivityEvent` ADD UNIQUE KEY `uq_activityevent_submission_seq` (`submission_id`, `seq`)",
	"ALTER TABLE `Question` ADD UNIQUE KEY `uq_question_assignment_order` (`assignment_id`, `order_no`)",
	"ALTER TABLE `ClassSubject` ADD UNIQUE KEY `uq_classsubject_class_subject` (`class_id`, `subject_id`)",
	"ALTER TABLE `TeacherSubject` ADD UNIQUE KEY `uq_teachersubject_teacher_subject` (`teacher_id`, `subject_id`)",
	"ALTER TABLE `AIReferenceAnswer` ADD UNIQUE KEY `uq_aireference_question_model` (`question_id`, `model`)",
	"ALTER TABLE `SimilarityResult` ADD UNIQUE KEY `uq_similarityresult_answer_pair` (`answer_id_a`, `answer_id_b`)",
	// Pasangan (A,B) dan (B,A) adalah pasangan yang sama, jadi urutannya dipaksa.
	"ALTER TABLE `SimilarityResult` ADD CONSTRAINT `chk_similarityresult_answer_order` CHECK (`answer_id_a` < `answer_id_b`)",

	// 3. Guru hanya boleh ditautkan ke mapel yang memang dipegangnya.
	"ALTER TABLE `ClassSubject` ADD CONSTRAINT `fk_classsubject_teacher_subject` FOREIGN KEY (`teacher_id`, `subject_id`) REFERENCES `TeacherSubject` (`teacher_id`, `subject_id`) ON DELETE RESTRICT ON UPDATE RESTRICT",

	// 4. payload dan alt_keywords memakai tipe JSON yang benar.
	"ALTER TABLE `ActivityEvent` MODIFY `payload` JSON NULL",
	"ALTER TABLE `Question` MODIFY `alt_keywords` JSON NULL",

	// 5. Presisi milidetik agar urutan dalam detik yang sama tetap bisa dibedakan.
	"ALTER TABLE `ActivityEvent` MODIFY `created_at` DATETIME(3) NOT NULL",

	// 6. Pemeriksaan nilai yang sah.
	"ALTER TABLE `User` ADD CONSTRAINT `chk_user_role` CHECK (`role` IN ('admin', 'teacher', 'student'))",
	"ALTER TABLE `Assignment` ADD CONSTRAINT `chk_assignment_status` CHECK (`status` IN ('draft', 'published', 'closed'))",
	"ALTER TABLE `Submission` ADD CONSTRAINT `chk_submission_status` CHECK (`status` IN ('not_started', 'in_progress', 'submitted', 'graded'))",
	"ALTER TABLE `Question` ADD CONSTRAINT `chk_question_type` CHECK (`type` IN ('essay', 'code', 'query', 'short'))",

	// 7. Index untuk pencarian yang sering dipakai.
	"ALTER TABLE `Submission` ADD INDEX `idx_submission_assignment_status` (`assignment_id`, `status`)",
	"ALTER TABLE `ActivityEvent` ADD INDEX `idx_activityevent_submission_type` (`submission_id`, `type`)",
	"ALTER TABLE `Answer` ADD INDEX `idx_answer_submission_id` (`submission_id`)",
}

var hardenDownStatements = []string{
	// Kebalikan dari urutan Up.
	"ALTER TABLE `Answer` DROP INDEX `idx_answer_submission_id`",
	"ALTER TABLE `ActivityEvent` DROP INDEX `idx_activityevent_submission_type`",
	"ALTER TABLE `Submission` DROP INDEX `idx_submission_assignment_status`",

	// MariaDB dan MySQL 8.0.19+ memakai DROP CONSTRAINT untuk CHECK constraint.
	"ALTER TABLE `Question` DROP CONSTRAINT `chk_question_type`",
	"ALTER TABLE `Submission` DROP CONSTRAINT `chk_submission_status`",
	"ALTER TABLE `Assignment` DROP CONSTRAINT `chk_assignment_status`",
	"ALTER TABLE `User` DROP CONSTRAINT `chk_user_role`",
	"ALTER TABLE `SimilarityResult` DROP CONSTRAINT `chk_similarityresult_answer_order`",

	// Kembalikan tipe kolom.
	"ALTER TABLE `ActivityEvent` MODIFY `created_at` DATETIME NOT NULL",
	"ALTER TABLE `Question` MODIFY `alt_keywords` TEXT NULL",
	"ALTER TABLE `ActivityEvent` MODIFY `payload` TEXT NULL",

	// Lepas FK komposit guru-mapel.
	"ALTER TABLE `ClassSubject` DROP FOREIGN KEY `fk_classsubject_teacher_subject`",
	"ALTER TABLE `ClassSubject` DROP INDEX `fk_classsubject_teacher_subject`",

	// Beberapa unique composite dipakai foreign key sebagai index-nya, sehingga
	// FK harus dilepas dulu, lalu dipasang kembali setelah index dihapus.
	"ALTER TABLE `Answer` DROP FOREIGN KEY `fk_Answer_submission_id`",
	"ALTER TABLE `Answer` DROP INDEX `uq_answer_submission_question`",
	"ALTER TABLE `Answer` ADD CONSTRAINT `fk_Answer_submission_id` FOREIGN KEY (`submission_id`) REFERENCES `Submission` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",

	"ALTER TABLE `ActivityEvent` DROP FOREIGN KEY `fk_ActivityEvent_submission_id`",
	"ALTER TABLE `ActivityEvent` DROP INDEX `uq_activityevent_submission_seq`",
	"ALTER TABLE `ActivityEvent` ADD CONSTRAINT `fk_ActivityEvent_submission_id` FOREIGN KEY (`submission_id`) REFERENCES `Submission` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",

	"ALTER TABLE `Question` DROP FOREIGN KEY `fk_Question_assignment_id`",
	"ALTER TABLE `Question` DROP INDEX `uq_question_assignment_order`",
	"ALTER TABLE `Question` ADD CONSTRAINT `fk_Question_assignment_id` FOREIGN KEY (`assignment_id`) REFERENCES `Assignment` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",

	"ALTER TABLE `AIReferenceAnswer` DROP FOREIGN KEY `fk_AIReferenceAnswer_question_id`",
	"ALTER TABLE `AIReferenceAnswer` DROP INDEX `uq_aireference_question_model`",
	"ALTER TABLE `AIReferenceAnswer` ADD CONSTRAINT `fk_AIReferenceAnswer_question_id` FOREIGN KEY (`question_id`) REFERENCES `Question` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",

	"ALTER TABLE `SimilarityResult` DROP FOREIGN KEY `fk_SimilarityResult_answer_id_a`",
	"ALTER TABLE `SimilarityResult` DROP FOREIGN KEY `fk_SimilarityResult_answer_id_b`",
	"ALTER TABLE `SimilarityResult` DROP INDEX `uq_similarityresult_answer_pair`",
	"ALTER TABLE `SimilarityResult` ADD CONSTRAINT `fk_SimilarityResult_answer_id_a` FOREIGN KEY (`answer_id_a`) REFERENCES `Answer` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",
	"ALTER TABLE `SimilarityResult` ADD CONSTRAINT `fk_SimilarityResult_answer_id_b` FOREIGN KEY (`answer_id_b`) REFERENCES `Answer` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT",

	"ALTER TABLE `ClassSubject` DROP FOREIGN KEY `fk_ClassSubject_class_id`",
	"ALTER TABLE `ClassSubject` DROP INDEX `uq_classsubject_class_subject`",
	"ALTER TABLE `ClassSubject` ADD CONSTRAINT `fk_ClassSubject_class_id` FOREIGN KEY (`class_id`) REFERENCES `Class` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT",

	// Unique composite yang lain tidak dipakai FK.
	"ALTER TABLE `TeacherSubject` DROP INDEX `uq_teachersubject_teacher_subject`",
	"ALTER TABLE `Submission` DROP INDEX `uq_submission_assignment_student`",

	// Kembalikan kolom soft delete.
	"ALTER TABLE `Question` ADD COLUMN `deleted_at` DATETIME NULL, ADD INDEX `idx_question_deleted_at` (`deleted_at`)",
	"ALTER TABLE `Assignment` ADD COLUMN `deleted_at` DATETIME NULL, ADD INDEX `idx_assignment_deleted_at` (`deleted_at`)",
	"ALTER TABLE `Subject` ADD COLUMN `deleted_at` DATETIME NULL, ADD INDEX `idx_subject_deleted_at` (`deleted_at`)",
	"ALTER TABLE `Class` ADD COLUMN `deleted_at` DATETIME NULL, ADD INDEX `idx_class_deleted_at` (`deleted_at`)",
}
