package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateSystemSettingTable())
}

type SystemSettingTable struct{}

func CreateSystemSettingTable() interfaces.Migration {
	return &SystemSettingTable{}
}

func (t *SystemSettingTable) Up() error {
	return mysql.Schema.Create("SystemSetting", systemSettingTableBlueprint)
}

func (t *SystemSettingTable) Down() error {
	return mysql.Schema.DropIfExists("SystemSetting")
}

func systemSettingTableBlueprint(table interfaces.Blueprint) {
	table.String("key", 120)
	table.Primary("key")
	table.Text("value")
	table.Boolean("is_secret").Default(0)
	table.Integer("updated_by", 20).Nullable().Index()
	table.DateTime("updated_at")
	table.Foreign("updated_by").Reference("id").On("Admin").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
