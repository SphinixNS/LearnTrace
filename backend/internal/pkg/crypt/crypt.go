// Package crypt menyediakan enkripsi simetris sederhana untuk data rahasia
// yang disimpan di database, seperti API key penyedia AI (BE-19).
//
// Nilai terenkripsi ditandai dengan awalan enc:v1: sehingga nilai lama yang
// masih plaintext (misalnya disimpan saat APP_ENCRYPTION_KEY belum diisi)
// tetap bisa dibaca: Decrypt mengembalikannya apa adanya. Sebaliknya, nilai
// asli tidak pernah dikirim keluar oleh API — package ini hanya dipakai
// internal untuk menyiapkan kunci saat memanggil penyedia AI.
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// encryptedPrefix menandai bahwa sebuah nilai tersimpan terenkripsi.
const encryptedPrefix = "enc:v1:"

var (
	// ErrInvalidCipher dikembalikan saat nilai terenkripsi tidak bisa dibaca,
	// misalnya format tidak sesuai atau base64-nya rusak.
	ErrInvalidCipher = errors.New("nilai terenkripsi tidak valid")

	// ErrDecryptFailed dikembalikan saat dekripsi gagal, biasanya karena
	// APP_ENCRYPTION_KEY berubah sejak nilai disimpan.
	ErrDecryptFailed = errors.New("dekripsi gagal, kunci enkripsi berbeda")
)

// Encrypt mengenkripsi plaintext dengan AES-256-GCM. Kunci 32 byte diturunkan
// dari passphrase env APP_ENCRYPTION_KEY lewat SHA-256, sehingga passphrase
// boleh dengan panjang berapa saja. Hasilnya "enc:v1:<base64>" berisi nonce
// dan ciphertext sekaligus.
func Encrypt(plain, passphrase string) (string, error) {
	if passphrase == "" {
		return "", errors.New("kunci enkripsi kosong")
	}

	gcm, err := gcmFromPassphrase(passphrase)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("gagal membuat nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return encryptedPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt mengembalikan nilai asli dari nilai tersimpan. Nilai tanpa awalan
// enc:v1: dianggap plaintext dan dikembalikan apa adanya, sehingga data yang
// disimpan sebelum kunci enkripsi diisi tetap terbaca.
func Decrypt(stored, passphrase string) (string, error) {
	if !strings.HasPrefix(stored, encryptedPrefix) {
		return stored, nil
	}

	if passphrase == "" {
		return "", ErrDecryptFailed
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, encryptedPrefix))
	if err != nil {
		return "", ErrInvalidCipher
	}

	gcm, err := gcmFromPassphrase(passphrase)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", ErrInvalidCipher
	}

	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", ErrDecryptFailed
	}
	return string(plain), nil
}

// IsEncrypted melaporkan apakah sebuah nilai tersimpan terenkripsi.
func IsEncrypted(stored string) bool {
	return strings.HasPrefix(stored, encryptedPrefix)
}

// gcmFromPassphrase menyiapkan AES-256-GCM dari passphrase.
func gcmFromPassphrase(passphrase string) (cipher.AEAD, error) {
	key := sha256.Sum256([]byte(passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("gagal menyiapkan cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gagal menyiapkan GCM: %w", err)
	}
	return gcm, nil
}
