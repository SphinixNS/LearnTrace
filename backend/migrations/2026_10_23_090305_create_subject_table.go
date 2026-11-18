package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateSubjectTable())
}

type SubjectTable struct{}

func CreateSubjectTable() interfaces.Migration {
	return &SubjectTable{}
}

func (t *SubjectTable) Up() error {
	return mysql.Schema.Create("subject", subjectTableBlueprint)
}

func (t *SubjectTable) Down() error {
	return mysql.Schema.DropIfExists("subject")
}

func subjectTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.String("name", 120).Unique()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.DateTime("deleted_at").Nullable().Index()
}
