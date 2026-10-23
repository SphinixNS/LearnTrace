package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateSimilarityResultTable())
}

type SimilarityResultTable struct{}

func CreateSimilarityResultTable() interfaces.Migration {
	return &SimilarityResultTable{}
}

func (t *SimilarityResultTable) Up() error {
	return mysql.Schema.Create("SimilarityResult", similarityResultTableBlueprint)
}

func (t *SimilarityResultTable) Down() error {
	return mysql.Schema.DropIfExists("SimilarityResult")
}

// Note: unique composite (answer_id_a, answer_id_b) belum bisa dibuat lewat DSL.
func similarityResultTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("answer_id_a", 20)
	table.Integer("answer_id_b", 20).Index()
	table.Decimal("score", 5, 4)
	table.DateTime("created_at")
	table.Foreign("answer_id_a").Reference("id").On("Answer").OnDelete("CASCADE").OnUpdate("RESTRICT")
	table.Foreign("answer_id_b").Reference("id").On("Answer").OnDelete("CASCADE").OnUpdate("RESTRICT")
}
