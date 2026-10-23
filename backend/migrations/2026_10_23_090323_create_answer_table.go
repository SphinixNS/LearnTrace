package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAnswerTable())
}

type AnswerTable struct{}

func CreateAnswerTable() interfaces.Migration {
	return &AnswerTable{}
}

func (t *AnswerTable) Up() error {
	return mysql.Schema.Create("Answer", answerTableBlueprint)
}

func (t *AnswerTable) Down() error {
	return mysql.Schema.DropIfExists("Answer")
}

// Note: unique composite (submission_id, question_id) belum bisa dibuat lewat DSL.
func answerTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("submission_id", 20)
	table.Integer("question_id", 20).Index()
	table.Text("content").Nullable()
	table.Decimal("score", 5, 2).Nullable()
	table.Text("feedback").Nullable()
	table.Boolean("auto_graded").Default(0)
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("submission_id").Reference("id").On("Submission").OnDelete("CASCADE").OnUpdate("RESTRICT")
	table.Foreign("question_id").Reference("id").On("Question").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
