package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateAnalysisSummaryTable())
}

type AnalysisSummaryTable struct{}

func CreateAnalysisSummaryTable() interfaces.Migration {
	return &AnalysisSummaryTable{}
}

func (t *AnalysisSummaryTable) Up() error {
	return mysql.Schema.Create("AnalysisSummary", analysisSummaryTableBlueprint)
}

func (t *AnalysisSummaryTable) Down() error {
	return mysql.Schema.DropIfExists("AnalysisSummary")
}

func analysisSummaryTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("answer_id", 20).Unique()
	table.String("level", 20)
	table.Text("summary")
	table.Text("evidence").Nullable()
	table.String("source", 20)
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("answer_id").Reference("id").On("Answer").OnDelete("CASCADE").OnUpdate("RESTRICT")
}
