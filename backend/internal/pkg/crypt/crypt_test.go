package crypt

import (
	"strings"
	"testing"
)

func TestEncryptDecryptRoundtrip(t *testing.T) {
	plain := "sk-or-v1-abcdef1234567890"
	passphrase := "kunci-demo-yang-panjang"

	stored, err := Encrypt(plain, passphrase)
	if err != nil {
		t.Fatalf("Encrypt gagal: %v", err)
	}
	if !IsEncrypted(stored) {
		t.Fatalf("nilai terenkripsi harus berawalan %s: %q", encryptedPrefix, stored)
	}
	if strings.Contains(stored, plain) {
		t.Fatalf("plaintext tidak boleh muncul di nilai tersimpan: %q", stored)
	}

	got, err := Decrypt(stored, passphrase)
	if err != nil {
		t.Fatalf("Decrypt gagal: %v", err)
	}
	if got != plain {
		t.Fatalf("hasil dekripsi tidak sama: %q", got)
	}
}

func TestDecryptPlaintextPassthrough(t *testing.T) {
	// Nilai tanpa awalan enc:v1: dikembalikan apa adanya (kondisi lama
	// sebelum kunci enkripsi diisi).
	got, err := Decrypt("sk-or-v1-plaintext", "kunci")
	if err != nil {
		t.Fatalf("Decrypt plaintext gagal: %v", err)
	}
	if got != "sk-or-v1-plaintext" {
		t.Fatalf("hasil tidak sesuai: %q", got)
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	stored, err := Encrypt("rahasia", "kunci-benar")
	if err != nil {
		t.Fatalf("Encrypt gagal: %v", err)
	}

	if _, err := Decrypt(stored, "kunci-salah"); err == nil {
		t.Fatalf("Decrypt dengan kunci salah harusnya gagal")
	}
	if _, err := Decrypt(stored, ""); err == nil {
		t.Fatalf("Decrypt dengan kunci kosong harusnya gagal")
	}
}

func TestEncryptEmptyPassphraseFails(t *testing.T) {
	if _, err := Encrypt("rahasia", ""); err == nil {
		t.Fatalf("Encrypt tanpa kunci harusnya gagal")
	}
}

func TestDecryptInvalidCipherFails(t *testing.T) {
	if _, err := Decrypt(encryptedPrefix+"bukan-base64-!!", "kunci"); err == nil {
		t.Fatalf("Decrypt nilai rusak harusnya gagal")
	}
	if _, err := Decrypt(encryptedPrefix, "kunci"); err == nil {
		t.Fatalf("Decrypt nilai kosong harusnya gagal")
	}
}

func TestEncryptProducesDifferentCiphertexts(t *testing.T) {
	// Nonce acak membuat dua enkripsi nilai yang sama menghasilkan cipher
	// berbeda.
	first, _ := Encrypt("sama", "kunci")
	second, _ := Encrypt("sama", "kunci")
	if first == second {
		t.Fatalf("dua hasil enkripsi tidak seharusnya identik: %q", first)
	}
}
