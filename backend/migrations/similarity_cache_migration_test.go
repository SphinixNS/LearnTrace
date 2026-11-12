package migrations

import (
	"reflect"
	"strings"
	"testing"

	"github.com/laijunbin/go-migrate/config"
)

// TestAddSimilarityCacheColumnsRegistered memastikan migrasi BE-22 terdaftar
// paling akhir supaya kolom cache tersedia setelah seluruh migrasi lain.
func TestAddSimilarityCacheColumnsRegistered(t *testing.T) {
	if len(config.Migrations) == 0 {
		t.Fatal("tidak ada migrasi yang terdaftar")
	}

	last := reflect.TypeOf(config.Migrations[len(config.Migrations)-1]).String()
	if !strings.Contains(last, "AddSimilarityCacheColumns") {
		t.Fatalf("migrasi kolom cache kemiripan harus paling akhir, migrasi terakhir: %s", last)
	}
}

// TestAddSimilarityCacheColumnsStatements memeriksa kolom yang dibutuhkan
// respons BE-22 benar-benar ditambahkan.
func TestAddSimilarityCacheColumnsStatements(t *testing.T) {
	required := []struct {
		name     string
		fragment string
	}{
		{"question_id", "`question_id` INT(20) NOT NULL"},
		{"level", "`level` VARCHAR(10) NOT NULL"},
		{"paste_identical", "`paste_identical` TINYINT NOT NULL"},
		{"matched_parts", "`matched_parts` JSON NULL"},
		{"updated_at", "`updated_at` DATETIME(3) NOT NULL"},
		{"index question_id", "ADD INDEX `idx_similarityresult_question_id` (`question_id`)"},
	}

	all := strings.Join(similarityCacheUpStatements, "\n")
	for _, req := range required {
		if !strings.Contains(all, req.fragment) {
			t.Errorf("kolom %q tidak ada di migrasi: %s", req.name, req.fragment)
		}
	}

	if len(similarityCacheDownStatements) == 0 {
		t.Fatal("Down() harus mengembalikan perubahan")
	}
}
