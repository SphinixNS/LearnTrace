package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
)

// BE-12 — Kolom Answer.content diperbesar agar jawaban sepanjang batas API
// (100.000 karakter) tidak terpotong senyap oleh kolom TEXT (65.535 byte),
// khususnya pada server MySQL yang berjalan tanpa STRICT_TRANS_TABLES.
//
// Migrasi lama sengaja tidak diubah karena sudah dijalankan di database
// anggota tim lain.
func init() {
	config.Migrations = append(config.Migrations, EnlargeAnswerContent())
}

type EnlargeAnswerContentTable struct{}

func EnlargeAnswerContent() interfaces.Migration {
	return &EnlargeAnswerContentTable{}
}

func (t *EnlargeAnswerContentTable) Up() error {
	return execStatements(enlargeAnswerContentUpStatements)
}

func (t *EnlargeAnswerContentTable) Down() error {
	return execStatements(enlargeAnswerContentDownStatements)
}

var enlargeAnswerContentUpStatements = []string{
	"ALTER TABLE `answer` MODIFY `content` MEDIUMTEXT NULL",
}

var enlargeAnswerContentDownStatements = []string{
	// Down bersifat merusak: MEDIUMTEXT dipangkas kembali ke TEXT.
	"ALTER TABLE `answer` MODIFY `content` TEXT NULL",
}
