package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAuditLogTable())
}

type AuditLogTable struct{}

func CreateAuditLogTable() interfaces.Migration {
	return &AuditLogTable{}
}

func (t *AuditLogTable) Up() error {
	return mysql.Schema.Create("auditlog", auditLogTableBlueprint)
}

func (t *AuditLogTable) Down() error {
	return mysql.Schema.DropIfExists("auditlog")
}

func auditLogTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("actor_user_id", 20).Nullable().Index()
	table.String("actor_role", 20).Nullable()
	table.String("action", 120).Index()
	table.String("target_type", 80).Nullable()
	table.Integer("target_id", 20).Nullable()
	table.Text("detail").Nullable()
	table.DateTime("created_at").Index()
	table.Foreign("actor_user_id").Reference("id").On("user").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
