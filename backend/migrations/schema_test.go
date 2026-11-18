package migrations

import (
	"strings"
	"testing"

	migrateinterfaces "github.com/laijunbin/go-migrate/pkg/interfaces"
	"github.com/laijunbin/go-migrate/pkg/lib/mysql"
)

func TestTableBlueprints(t *testing.T) {
	tables := []struct {
		name      string
		blueprint func(migrateinterfaces.Blueprint)
	}{
		{"user", userTableBlueprint},
		{"admin", adminTableBlueprint},
		{"teacher", teacherTableBlueprint},
		{"student", studentTableBlueprint},
		{"class", classTableBlueprint},
		{"subject", subjectTableBlueprint},
		{"classstudent", classStudentTableBlueprint},
		{"teachersubject", teacherSubjectTableBlueprint},
		{"classsubject", classSubjectTableBlueprint},
		{"assignment", assignmentTableBlueprint},
		{"question", questionTableBlueprint},
		{"submission", submissionTableBlueprint},
		{"answer", answerTableBlueprint},
		{"activityevent", activityEventTableBlueprint},
		{"analysissummary", analysisSummaryTableBlueprint},
		{"similarityresult", similarityResultTableBlueprint},
		{"aireferenceanswer", aiReferenceAnswerTableBlueprint},
		{"systemsetting", systemSettingTableBlueprint},
		{"auditlog", auditLogTableBlueprint},
	}

	for _, tt := range tables {
		t.Run(tt.name, func(t *testing.T) {
			driver, err := mysql.NewMockDriver()
			if err != nil {
				t.Fatal(err)
			}

			schema := &mysql.Schema_test{}
			if errMsg := schema.Create(driver, tt.name, tt.blueprint).Error(); errMsg != "" {
				t.Fatal(errMsg)
			}

			sqls := driver.GetSqls()
			if len(sqls) != 1 {
				t.Fatalf("expected 1 statement, got %d", len(sqls))
			}
			if !strings.HasPrefix(sqls[0], "CREATE TABLE `"+tt.name+"`") {
				t.Fatalf("unexpected SQL: %s", sqls[0])
			}
			if strings.Contains(sqls[0], "``") {
				t.Fatalf("empty identifier in SQL: %s", sqls[0])
			}
		})
	}
}
