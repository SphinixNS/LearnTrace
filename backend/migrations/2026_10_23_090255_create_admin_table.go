package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAdminTable())
}

type AdminTable struct{}

func CreateAdminTable() interfaces.Migration {
	return &AdminTable{}
}

func (t *AdminTable) Up() error {
	return mysql.Schema.Create("Admin", adminTableBlueprint)
}

func (t *AdminTable) Down() error {
	return mysql.Schema.DropIfExists("Admin")
}

func adminTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("user_id", 20).Unique()
	table.String("name", 120)
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("user_id").Reference("id").On("User").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
