// Package aigateway adalah satu-satunya pintu backend LearnTrace untuk
// memanggil penyedia AI (BE-19). Seluruh fitur AI berikutnya (BE-23, BE-24,
// dan P2) wajib lewat sini, jadi fungsinya sederhana: masuk prompt, keluar
// teks.
//
// Klien memakai gaya OpenAI-compatible: POST {base_url}/chat/completions.
// Penyedia tidak di-hardcode — mengganti penyedia berarti mengganti base URL,
// API key, dan daftar model di Pengaturan Sistem.
package aigateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	// ErrNotConfigured dikembalikan saat base URL, API key, atau daftar model
	// belum lengkap — bukan panic, pemanggil cukup membalas AI_NOT_CONFIGURED.
	ErrNotConfigured = errors.New("koneksi AI belum lengkap")

	// ErrConnectFailed dikembalikan saat server AI tidak bisa dihubungi.
	ErrConnectFailed = errors.New("server AI tidak bisa dihubungi")

	// ErrAuthFailed dikembalikan saat API key ditolak penyedia.
	ErrAuthFailed = errors.New("API key ditolak penyedia")

	// ErrTimeout dikembalikan saat penyedia tidak menjawab dalam batas waktu.
	ErrTimeout = errors.New("penyedia tidak menjawab dalam batas waktu")
)

// Config adalah koneksi AI yang dibaca dari SystemSetting.
type Config struct {
	BaseURL string
	APIKey  string
	Models  []string
}

// IsComplete melaporkan apakah koneksi sudah cukup untuk dipanggil.
func (c Config) IsComplete() bool {
	return strings.TrimSpace(c.BaseURL) != "" &&
		strings.TrimSpace(c.APIKey) != "" &&
		len(c.Models) > 0
}

// chatCompletionRequest adalah payload POST /chat/completions.
type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatCompletionResponse adalah potongan jawaban yang dibutuhkan saja.
type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Chat mengirim satu percakapan ke penyedia AI dan mengembalikan teks
// jawabannya. Timeout per panggilan diatur pemanggil: 60 detik untuk fitur
// biasa, lebih pendek untuk uji koneksi.
//
// Kesalahan selalu salah satu dari ErrNotConfigured, ErrConnectFailed,
// ErrAuthFailed, atau ErrTimeout. Pesan error tidak pernah memuat API key.
func Chat(cfg Config, model, system, user string, timeout time.Duration) (string, error) {
	if !cfg.IsComplete() {
		return "", ErrNotConfigured
	}
	if strings.TrimSpace(model) == "" {
		return "", ErrNotConfigured
	}

	payload := chatCompletionRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("gagal menyiapkan permintaan: %w", err)
	}

	cleanBase := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cleanBase = strings.TrimSuffix(cleanBase, "/chat/completions")
	url := cleanBase + "/chat/completions"
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("%w: alamat base URL tidak sah", ErrConnectFailed)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", classifyTransportError(err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("%w: jawaban tidak bisa dibaca", ErrConnectFailed)
	}

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return "", ErrAuthFailed
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		// lanjut ke parsing di bawah
	default:
		errMsg := extractErrorMessage(respBody)
		if errMsg != "" {
			return "", fmt.Errorf("%w: server menjawab HTTP %d: %s", ErrConnectFailed, resp.StatusCode, sanitize(errMsg))
		}
		return "", fmt.Errorf("%w: server menjawab HTTP %d", ErrConnectFailed, resp.StatusCode)
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("%w: jawaban bukan format yang diharapkan", ErrConnectFailed)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("%w: jawaban kosong", ErrConnectFailed)
	}

	return parsed.Choices[0].Message.Content, nil
}

// extractErrorMessage mencoba mengambil pesan kesalahan dari response body.
func extractErrorMessage(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var errObj struct {
		Error   any    `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &errObj); err == nil {
		if str, ok := errObj.Error.(string); ok && str != "" {
			return str
		}
		if errMap, ok := errObj.Error.(map[string]any); ok {
			if msg, ok := errMap["message"].(string); ok && msg != "" {
				return msg
			}
		}
		if errObj.Message != "" {
			return errObj.Message
		}
	}
	trimmed := strings.TrimSpace(string(body))
	if len(trimmed) > 0 && len(trimmed) <= 200 && !strings.HasPrefix(trimmed, "<") {
		return trimmed
	}
	return ""
}

// ChatWithFallback mencoba daftar model berurutan dan mengembalikan jawaban
// dari model pertama yang berhasil, plus nama modelnya. Berguna saat satu
// model sedang tidak tersedia di penyedia.
func ChatWithFallback(cfg Config, system, user string, timeout time.Duration) (string, string, error) {
	return ChatWithFallbackFn(cfg, Chat, system, user, timeout)
}

// ChatFunc adalah tanda tangan pemanggil AI. Dipisah supaya pemilik daftar
// model (mis. SystemSettingService yang menyimpan nilainya di database) bisa
// mengganti pemanggilnya saat uji tanpa server sungguhan.
type ChatFunc func(cfg Config, model, system, user string, timeout time.Duration) (string, error)

// ChatWithFallbackFn sama seperti ChatWithFallback, tetapi fungsi pemanggilnya
// diberikan pemanggil. Kegagalan auth/timeout/konfigurasi berhenti seketika;
// kegagalan model tunggal (mis. server 500) mencoba model berikutnya.
func ChatWithFallbackFn(cfg Config, chat ChatFunc, system, user string, timeout time.Duration) (string, string, error) {
	if !cfg.IsComplete() {
		return "", "", ErrNotConfigured
	}

	var lastErr error
	for _, model := range cfg.Models {
		text, err := chat(cfg, model, system, user, timeout)
		if err == nil {
			return text, model, nil
		}
		if errors.Is(err, ErrNotConfigured) || errors.Is(err, ErrAuthFailed) || errors.Is(err, ErrTimeout) {
			return "", "", err
		}
		lastErr = err
	}
	return "", "", lastErr
}

// classifyTransportError memetakan kesalahan jaringan ke kode domain.
func classifyTransportError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, http.ErrHandlerTimeout) {
		return ErrTimeout
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrTimeout
	}
	return fmt.Errorf("%w: %s", ErrConnectFailed, sanitize(err.Error()))
}

// sanitize memastikan pesan error tidak membawa API key kalau-kalau key ikut
// terselip di kesalahan jaringan.
func sanitize(message string) string {
	if strings.Contains(message, "Bearer") || strings.Contains(message, "Authorization") {
		return "pesan kesalahan jaringan disembunyikan demi keamanan"
	}
	return message
}
