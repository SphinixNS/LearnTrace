package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateClassTable())
}

type ClassTable struct{}

func CreateClassTable() interfaces.Migration {
	return &ClassTable{}
}

func (t *ClassTable) Up() error {
	return mysql.Schema.Create("Class", classTableBlueprint)
}

func (t *ClassTable) Down() error {
	return mysql.Schema.DropIfExists("Class")
}

func classTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.String("name", 120).Unique()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.DateTime("deleted_at").Nullable().Index()
}
