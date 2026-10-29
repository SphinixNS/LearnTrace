package database

import (
	"errors"
	"testing"
)

func TestGuardFresh(t *testing.T) {
	tests := []struct {
		name    string
		appEnv  string
		force   bool
		wantErr bool
	}{
		{name: "development tanpa force", appEnv: "development", force: false},
		{name: "production dengan force", appEnv: "production", force: true},
		{name: "production tanpa force ditolak", appEnv: "production", force: false, wantErr: true},
		{name: "staging tanpa force ditolak", appEnv: "staging", force: false, wantErr: true},
		{name: "env kosong tanpa force ditolak", appEnv: "", force: false, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := GuardFresh(tt.appEnv, tt.force)
			if tt.wantErr {
				if !errors.Is(err, ErrFreshNotAllowed) {
					t.Fatalf("expected ErrFreshNotAllowed, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}
