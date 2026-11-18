package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateActivityEventTable())
}

type ActivityEventTable struct{}

func CreateActivityEventTable() interfaces.Migration {
	return &ActivityEventTable{}
}

func (t *ActivityEventTable) Up() error {
	return mysql.Schema.Create("activityevent", activityEventTableBlueprint)
}

func (t *ActivityEventTable) Down() error {
	return mysql.Schema.DropIfExists("activityevent")
}

// Note: unique composite (submission_id, seq) dan index composite belum bisa
// dibuat lewat DSL. DATETIME(3) juga turun jadi DATETIME.
func activityEventTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("submission_id", 20)
	table.Integer("answer_id", 20).Nullable().Index()
	table.Integer("seq", 11)
	table.String("type", 40)
	table.Integer("client_offset_ms", 11)
	table.Text("payload").Nullable()
	table.DateTime("created_at")
	table.Foreign("submission_id").Reference("id").On("submission").OnDelete("CASCADE").OnUpdate("RESTRICT")
	table.Foreign("answer_id").Reference("id").On("answer").OnDelete("CASCADE").OnUpdate("RESTRICT")
}
