package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAIReferenceAnswerTable())
}

type AIReferenceAnswerTable struct{}

func CreateAIReferenceAnswerTable() interfaces.Migration {
	return &AIReferenceAnswerTable{}
}

func (t *AIReferenceAnswerTable) Up() error {
	return mysql.Schema.Create("aireferenceanswer", aiReferenceAnswerTableBlueprint)
}

func (t *AIReferenceAnswerTable) Down() error {
	return mysql.Schema.DropIfExists("aireferenceanswer")
}

// Note: unique composite (question_id, model) belum bisa dibuat lewat DSL.
func aiReferenceAnswerTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("question_id", 20)
	table.String("provider", 80)
	table.String("model", 120)
	table.String("status", 20).Default("success")
	table.Text("content").Nullable()
	table.String("error_message", 255).Nullable()
	table.DateTime("created_at")
	table.Foreign("question_id").Reference("id").On("question").OnDelete("CASCADE").OnUpdate("RESTRICT")
}
