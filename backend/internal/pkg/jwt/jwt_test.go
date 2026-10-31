package jwt_test

import (
	"testing"
	"time"

	"backend/internal/pkg/jwt"
)

func TestGenerateAndValidateToken(t *testing.T) {
	secretKey := "test-secret-key-12345"
	userID := int64(10)
	email := "guru@learntrace.test"
	role := "teacher"
	sessionKey := jwt.PasswordFingerprint("hash-password")

	tokenStr, err := jwt.GenerateToken(userID, email, role, sessionKey, secretKey, 1*time.Hour)
	if err != nil {
		t.Fatalf("Gagal generate token: %v", err)
	}
	if tokenStr == "" {
		t.Fatal("Token string tidak boleh kosong")
	}

	claims, err := jwt.ValidateToken(tokenStr, secretKey)
	if err != nil {
		t.Fatalf("Gagal validasi token yang sah: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Ekspektasi UserID %d, didapat %d", userID, claims.UserID)
	}
	if claims.Email != email {
		t.Errorf("Ekspektasi Email %s, didapat %s", email, claims.Email)
	}
	if claims.Role != role {
		t.Errorf("Ekspektasi Role %s, didapat %s", role, claims.Role)
	}
	if claims.SessionKey != sessionKey {
		t.Errorf("Ekspektasi SessionKey %s, didapat %s", sessionKey, claims.SessionKey)
	}
}

func TestValidateToken_WrongSecret(t *testing.T) {
	tokenStr, err := jwt.GenerateToken(1, "test@test.com", "admin", "session", "secret-a", 1*time.Hour)
	if err != nil {
		t.Fatalf("Gagal generate token: %v", err)
	}

	_, err = jwt.ValidateToken(tokenStr, "secret-b")
	if err == nil {
		t.Fatal("Seharusnya validasi gagal jika secret key berbeda")
	}
}

func TestValidateToken_Expired(t *testing.T) {
	secretKey := "test-secret-key"
	// Generate token dengan durasi negatif agar langsung expired
	tokenStr, err := jwt.GenerateToken(1, "test@test.com", "student", "session", secretKey, -1*time.Hour)
	if err != nil {
		t.Fatalf("Gagal generate token expired: %v", err)
	}

	_, err = jwt.ValidateToken(tokenStr, secretKey)
	if err == nil {
		t.Fatal("Seharusnya validasi gagal untuk token yang sudah expired")
	}
	if err != jwt.ErrExpiredToken {
		t.Errorf("Ekspektasi ErrExpiredToken, didapat %v", err)
	}
}
