package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateStudentTable())
}

type StudentTable struct{}

func CreateStudentTable() interfaces.Migration {
	return &StudentTable{}
}

func (t *StudentTable) Up() error {
	return mysql.Schema.Create("Student", studentTableBlueprint)
}

func (t *StudentTable) Down() error {
	return mysql.Schema.DropIfExists("Student")
}

func studentTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("user_id", 20).Unique()
	table.String("name", 120)
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("user_id").Reference("id").On("User").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
