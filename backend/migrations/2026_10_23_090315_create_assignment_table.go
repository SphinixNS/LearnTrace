package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAssignmentTable())
}

type AssignmentTable struct{}

func CreateAssignmentTable() interfaces.Migration {
	return &AssignmentTable{}
}

func (t *AssignmentTable) Up() error {
	return mysql.Schema.Create("assignment", assignmentTableBlueprint)
}

func (t *AssignmentTable) Down() error {
	return mysql.Schema.DropIfExists("assignment")
}

// Note: index composite (status, due_at) belum bisa dibuat lewat DSL.
func assignmentTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("class_subject_id", 20).Index()
	table.Integer("created_by", 20).Index()
	table.String("title", 200)
	table.Text("instructions").Nullable()
	table.DateTime("due_at")
	table.Integer("time_limit_minutes", 11).Nullable()
	table.String("status", 20).Default("draft")
	table.Decimal("similarity_high", 5, 2).Default(90.00)
	table.Decimal("similarity_medium", 5, 2).Default(80.00)
	table.Decimal("paste_high", 5, 2).Default(70.00)
	table.Decimal("paste_medium", 5, 2).Default(30.00)
	table.Boolean("ai_reference_enabled").Default(1)
	table.DateTime("published_at").Nullable()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.DateTime("deleted_at").Nullable().Index()
	table.Foreign("class_subject_id").Reference("id").On("classsubject").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("created_by").Reference("id").On("teacher").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
