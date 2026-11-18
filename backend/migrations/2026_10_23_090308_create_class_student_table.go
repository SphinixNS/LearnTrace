package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateClassStudentTable())
}

type ClassStudentTable struct{}

func CreateClassStudentTable() interfaces.Migration {
	return &ClassStudentTable{}
}

func (t *ClassStudentTable) Up() error {
	return mysql.Schema.Create("classstudent", classStudentTableBlueprint)
}

func (t *ClassStudentTable) Down() error {
	return mysql.Schema.DropIfExists("classstudent")
}

func classStudentTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("class_id", 20).Index()
	table.Integer("student_id", 20).Unique()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("class_id").Reference("id").On("class").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("student_id").Reference("id").On("student").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
