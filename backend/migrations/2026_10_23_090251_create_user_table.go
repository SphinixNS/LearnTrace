package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateUserTable())
}

type UserTable struct{}

func CreateUserTable() interfaces.Migration {
	return &UserTable{}
}

func (t *UserTable) Up() error {
	return mysql.Schema.Create("user", userTableBlueprint)
}

func (t *UserTable) Down() error {
	return mysql.Schema.DropIfExists("user")
}

func userTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.String("email", 180).Unique()
	table.String("password_hash", 255)
	table.String("role", 20).Index()
	table.Boolean("is_active").Default(1)
	table.Boolean("must_change_password").Default(1)
	table.DateTime("created_at")
	table.DateTime("updated_at")
}
