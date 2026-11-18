package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateQuestionTable())
}

type QuestionTable struct{}

func CreateQuestionTable() interfaces.Migration {
	return &QuestionTable{}
}

func (t *QuestionTable) Up() error {
	return mysql.Schema.Create("question", questionTableBlueprint)
}

func (t *QuestionTable) Down() error {
	return mysql.Schema.DropIfExists("question")
}

// Note: unique composite (assignment_id, order_no) belum bisa dibuat lewat DSL.
func questionTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("assignment_id", 20)
	table.Integer("order_no", 11)
	table.String("type", 20)
	table.Text("prompt")
	table.String("language", 30).Nullable()
	table.Decimal("weight", 5, 2)
	table.Text("answer_key").Nullable()
	table.Text("alt_keywords").Nullable()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.DateTime("deleted_at").Nullable().Index()
	table.Foreign("assignment_id").Reference("id").On("assignment").OnDelete("CASCADE").OnUpdate("RESTRICT")
}
