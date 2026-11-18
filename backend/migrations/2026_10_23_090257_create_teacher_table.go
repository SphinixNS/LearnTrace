package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateTeacherTable())
}

type TeacherTable struct{}

func CreateTeacherTable() interfaces.Migration {
	return &TeacherTable{}
}

func (t *TeacherTable) Up() error {
	return mysql.Schema.Create("teacher", teacherTableBlueprint)
}

func (t *TeacherTable) Down() error {
	return mysql.Schema.DropIfExists("teacher")
}

func teacherTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("user_id", 20).Unique()
	table.String("name", 120)
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("user_id").Reference("id").On("user").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
