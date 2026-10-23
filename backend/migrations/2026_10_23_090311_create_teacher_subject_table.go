package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateTeacherSubjectTable())
}

type TeacherSubjectTable struct{}

func CreateTeacherSubjectTable() interfaces.Migration {
	return &TeacherSubjectTable{}
}

func (t *TeacherSubjectTable) Up() error {
	return mysql.Schema.Create("TeacherSubject", teacherSubjectTableBlueprint)
}

func (t *TeacherSubjectTable) Down() error {
	return mysql.Schema.DropIfExists("TeacherSubject")
}

// Note: unique composite (teacher_id, subject_id) belum bisa dibuat lewat DSL.
func teacherSubjectTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("teacher_id", 20).Unique()
	table.Integer("subject_id", 20).Index()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("teacher_id").Reference("id").On("Teacher").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("subject_id").Reference("id").On("Subject").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
