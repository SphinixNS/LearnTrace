package audit_test

import (
	"errors"
	"testing"

	"backend/internal/audit"
	"backend/internal/model"
)

type recordingRepository struct {
	entries []*model.AuditLog
	err     error
}

func (r *recordingRepository) Create(entry *model.AuditLog) error {
	if r.err != nil {
		return r.err
	}
	r.entries = append(r.entries, entry)
	return nil
}

func TestWriter_WriteStoresFieldsAndDetail(t *testing.T) {
	repo := &recordingRepository{}
	writer := audit.NewWriter(repo)

	actorID := int64(7)
	targetID := int64(42)
	err := writer.Write(audit.Entry{
		ActorUserID: &actorID,
		ActorRole:   "admin",
		Action:      audit.ActionUserCreated,
		TargetType:  audit.TargetUser,
		TargetID:    &targetID,
		Detail:      map[string]any{"name": "Ani", "email": "ani@example.com"},
	})
	if err != nil {
		t.Fatalf("Write gagal: %v", err)
	}
	if len(repo.entries) != 1 {
		t.Fatalf("jumlah entri = %d, ingin 1", len(repo.entries))
	}

	entry := repo.entries[0]
	if entry.Action != audit.ActionUserCreated {
		t.Errorf("action = %q", entry.Action)
	}
	if entry.ActorUserID == nil || *entry.ActorUserID != actorID {
		t.Errorf("actor_user_id tidak sesuai: %v", entry.ActorUserID)
	}
	if entry.ActorRole == nil || *entry.ActorRole != "admin" {
		t.Errorf("actor_role tidak sesuai: %v", entry.ActorRole)
	}
	if entry.TargetType == nil || *entry.TargetType != audit.TargetUser {
		t.Errorf("target_type tidak sesuai: %v", entry.TargetType)
	}
	if entry.TargetID == nil || *entry.TargetID != targetID {
		t.Errorf("target_id tidak sesuai: %v", entry.TargetID)
	}
	if string(entry.Detail) != `{"email":"ani@example.com","name":"Ani"}` {
		t.Errorf("detail = %s", entry.Detail)
	}
	if entry.CreatedAt.IsZero() {
		t.Error("created_at tidak diisi")
	}
}

func TestRecord_SwallowsRepositoryError(t *testing.T) {
	writer := audit.NewWriter(&recordingRepository{err: errors.New("database down")})

	// Record tidak mengembalikan error; aksi utama harus tetap dianggap sukses.
	audit.Record(writer, audit.Entry{Action: audit.ActionLoginFailed})
}

func TestRecord_NilWriterIsSafe(t *testing.T) {
	audit.Record(nil, audit.Entry{Action: audit.ActionLoginSuccess})
}
