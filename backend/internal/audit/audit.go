// Package audit menyediakan penulis log audit (BE-20).
//
// Semua aksi Admin dan percobaan login dicatat lewat Writer. Penulisan audit
// sengaja dibuat "best effort": kegagalan menyimpan log tidak boleh
// menggagalkan aksi utama yang sedang dijalankan pengguna.
package audit

import (
	"encoding/json"
	"log"
	"time"

	"backend/internal/model"
)

// Daftar nilai action yang wajib terekam menurut TASKS_P1.md BE-20.
const (
	ActionLoginSuccess       = "LOGIN_SUCCESS"
	ActionLoginFailed        = "LOGIN_FAILED"
	ActionPasswordChanged    = "PASSWORD_CHANGED"
	ActionUserCreated        = "USER_CREATED"
	ActionUserUpdated        = "USER_UPDATED"
	ActionUserStatusChanged  = "USER_STATUS_CHANGED"
	ActionUserPasswordReset  = "USER_PASSWORD_RESET"
	ActionUserSubjectChanged = "USER_SUBJECT_CHANGED"
	ActionClassCreated       = "CLASS_CREATED"
	ActionClassUpdated       = "CLASS_UPDATED"
	ActionClassDeleted       = "CLASS_DELETED"
	ActionStudentAdded       = "STUDENT_ADDED"
	ActionStudentRemoved     = "STUDENT_REMOVED"
	ActionSubjectCreated     = "SUBJECT_CREATED"
	ActionSubjectUpdated     = "SUBJECT_UPDATED"
	ActionSubjectDeleted     = "SUBJECT_DELETED"
	ActionLinkCreated        = "LINK_CREATED"
	ActionLinkRemoved        = "LINK_REMOVED"
	ActionUsersImported      = "USERS_IMPORTED"
	ActionMembershipImported = "MEMBERSHIP_IMPORTED"
	ActionSettingsUpdated    = "SETTINGS_UPDATED"
	ActionConnectionTested   = "CONNECTION_TESTED"
)

// Nilai target_type yang dipakai pada baris audit.
const (
	TargetUser         = "user"
	TargetClass        = "class"
	TargetSubject      = "subject"
	TargetClassSubject = "class_subject"
	TargetSettings     = "settings"
)

// Entry adalah satu baris audit yang akan disimpan.
//
// Detail hanya boleh berisi keterangan proses yang aman dibaca admin. Jangan
// pernah memasukkan password, hash password, isi jawaban siswa, atau log
// aktivitas ke dalamnya.
type Entry struct {
	ActorUserID *int64
	ActorRole   string
	Action      string
	TargetType  string
	TargetID    *int64
	Detail      map[string]any
}

// Repository adalah bagian kecil dari repository audit yang dibutuhkan
// penulis. Dipisah supaya penulis mudah diuji dengan mock.
type Repository interface {
	Create(entry *model.AuditLog) error
}

// Writer menulis satu baris audit.
type Writer interface {
	Write(Entry) error
}

type writer struct {
	repo Repository
}

// NewWriter membuat Writer yang menyimpan baris audit ke database.
func NewWriter(repo Repository) Writer {
	return &writer{repo: repo}
}

// Write mengubah Entry menjadi model AuditLog lalu menyimpannya.
func (w *writer) Write(entry Entry) error {
	detail := []byte("{}")
	if entry.Detail != nil {
		encoded, err := json.Marshal(entry.Detail)
		if err != nil {
			return err
		}
		detail = encoded
	}

	row := &model.AuditLog{
		ActorUserID: entry.ActorUserID,
		Action:      entry.Action,
		TargetID:    entry.TargetID,
		Detail:      detail,
		CreatedAt:   time.Now(),
	}
	if entry.ActorRole != "" {
		role := entry.ActorRole
		row.ActorRole = &role
	}
	if entry.TargetType != "" {
		targetType := entry.TargetType
		row.TargetType = &targetType
	}

	return w.repo.Create(row)
}

// Record menulis audit tanpa pernah mengembalikan error ke pemanggil.
//
// Kegagalan penulisan hanya dicatat di log server supaya aksi utama tetap
// berhasil. Writer nil (misalnya pada unit test lama) dilewati diam-diam.
func Record(w Writer, entry Entry) {
	if w == nil {
		return
	}
	if err := w.Write(entry); err != nil {
		log.Printf("audit: gagal mencatat aksi %s: %v", entry.Action, err)
	}
}
