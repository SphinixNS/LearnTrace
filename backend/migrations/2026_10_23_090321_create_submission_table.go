package migrations

import (
	"github.com/laijunbin/go-migrate/config"
	"github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func init() {
	config.Migrations = append(config.Migrations, CreateSubmissionTable())
}

type SubmissionTable struct{}

func CreateSubmissionTable() interfaces.Migration {
	return &SubmissionTable{}
}

func (t *SubmissionTable) Up() error {
	return mysql.Schema.Create("Submission", submissionTableBlueprint)
}

func (t *SubmissionTable) Down() error {
	return mysql.Schema.DropIfExists("Submission")
}

// Note: unique composite (assignment_id, student_id) belum bisa dibuat lewat DSL.
func submissionTableBlueprint(table interfaces.Blueprint) {
	table.Id("id", 20)
	table.Integer("assignment_id", 20).Index()
	table.Integer("student_id", 20).Index()
	table.String("status", 20).Default("not_started")
	table.DateTime("consent_at").Nullable()
	table.DateTime("started_at").Nullable()
	table.DateTime("submitted_at").Nullable()
	table.Decimal("total_score", 6, 2).Nullable()
	table.Text("general_feedback").Nullable()
	table.DateTime("graded_at").Nullable()
	table.Integer("graded_by", 20).Nullable().Index()
	table.DateTime("created_at")
	table.DateTime("updated_at")
	table.Foreign("assignment_id").Reference("id").On("Assignment").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("student_id").Reference("id").On("Student").OnDelete("RESTRICT").OnUpdate("RESTRICT")
	table.Foreign("graded_by").Reference("id").On("Teacher").OnDelete("RESTRICT").OnUpdate("RESTRICT")
}
