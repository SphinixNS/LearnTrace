package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
)

// BE-22 — Kolom cache hasil kemiripan antar siswa.
//
// Tabel SimilarityResult sudah ada sejak M0 tetapi hanya menyimpan pasangan
// jawaban dan skor. Halaman kemiripan guru juga butuh soal, level, tanda tempel
// identik, frasa yang sama, dan waktu cache dibuat untuk invalidasi. DSL
// go-migrate tidak bisa menambah kolom JSON dengan aman, jadi migrasi ini
// memakai SQL mentah seperti migrasi hardening BE-01.
func init() {
	config.Migrations = append(config.Migrations, AddSimilarityCacheColumns())
}

type AddSimilarityCacheColumnsTable struct{}

func AddSimilarityCacheColumns() interfaces.Migration {
	return &AddSimilarityCacheColumnsTable{}
}

func (t *AddSimilarityCacheColumnsTable) Up() error {
	return execStatements(similarityCacheUpStatements)
}

func (t *AddSimilarityCacheColumnsTable) Down() error {
	return execStatements(similarityCacheDownStatements)
}

var similarityCacheUpStatements = []string{
	"ALTER TABLE `SimilarityResult` " +
		"ADD COLUMN `question_id` INT(20) NOT NULL DEFAULT 0, " +
		"ADD COLUMN `level` VARCHAR(10) NOT NULL DEFAULT 'sedang', " +
		"ADD COLUMN `paste_identical` TINYINT NOT NULL DEFAULT 0, " +
		"ADD COLUMN `matched_parts` JSON NULL, " +
		"ADD COLUMN `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)",
	"ALTER TABLE `SimilarityResult` ADD INDEX `idx_similarityresult_question_id` (`question_id`)",
}

var similarityCacheDownStatements = []string{
	"ALTER TABLE `SimilarityResult` DROP INDEX `idx_similarityresult_question_id`",
	"ALTER TABLE `SimilarityResult` " +
		"DROP COLUMN `updated_at`, " +
		"DROP COLUMN `matched_parts`, " +
		"DROP COLUMN `paste_identical`, " +
		"DROP COLUMN `level`, " +
		"DROP COLUMN `question_id`",
}
