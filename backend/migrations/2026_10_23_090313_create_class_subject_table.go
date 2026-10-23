package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateClassSubjectTable())
}

type ClassSubjectTable struct{}

func CreateClassSubjectTable() interfaces.Migration {
	return &ClassSubjectTable{}
}

func (t *ClassSubjectTable) Up() error {
	return mysql.Schema.Create("ClassSubject", classSubjectTableBlueprint)
}

func (t *ClassSubjectTable) Down() error {
	return mysql.Schema.DropIfExists("ClassSubject")
}

// Note: unique composite (class_id, subject_id), index composite
// (teacher_id, subject_id), dan FK composite ke TeacherSubject belum bisa
// dibuat lewat DSL.
func classSubjectTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("class_id", 20)
	table.Integer("subject_id", 20)
	table.Integer("teacher_id", 20).Index()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("class_id").Reference("id").On("Class").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("subject_id").Reference("id").On("Subject").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("teacher_id").Reference("id").On("Teacher").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
