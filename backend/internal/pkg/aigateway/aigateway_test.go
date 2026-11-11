package aigateway

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// completeConfig mengembalikan koneksi lengkap mengarah ke server uji.
func completeConfig(t *testing.T, handler http.Handler) Config {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return Config{
		BaseURL: server.URL,
		APIKey:  "sk-uji-123456",
		Models:  []string{"model-a", "model-b"},
	}
}

func TestConfigIsComplete(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want bool
	}{
		{"lengkap", Config{BaseURL: "https://ai.test/v1", APIKey: "sk-1", Models: []string{"m"}}, true},
		{"tanpa base url", Config{APIKey: "sk-1", Models: []string{"m"}}, false},
		{"tanpa key", Config{BaseURL: "https://ai.test/v1", Models: []string{"m"}}, false},
		{"tanpa model", Config{BaseURL: "https://ai.test/v1", APIKey: "sk-1"}, false},
	}
	for _, tc := range cases {
		if got := tc.cfg.IsComplete(); got != tc.want {
			t.Fatalf("%s: IsComplete = %v, ingin %v", tc.name, got, tc.want)
		}
	}
}

func TestChatSuccess(t *testing.T) {
	var gotPath, gotAuth string
	var gotPayload map[string]any
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&gotPayload)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"siap"}}]}`))
	}))

	text, err := Chat(cfg, "model-a", "Anda asisten.", "Balas satu kata: siap", 5*time.Second)
	if err != nil {
		t.Fatalf("Chat gagal: %v", err)
	}
	if text != "siap" {
		t.Fatalf("jawaban tidak sesuai: %q", text)
	}
	if gotPath != "/chat/completions" {
		t.Fatalf("path tidak sesuai: %q", gotPath)
	}
	if gotAuth != "Bearer sk-uji-123456" {
		t.Fatalf("header Authorization tidak sesuai: %q", gotAuth)
	}
	messages := gotPayload["messages"].([]any)
	if len(messages) != 2 {
		t.Fatalf("pesan harus system + user: %v", messages)
	}
	if gotPayload["model"] != "model-a" {
		t.Fatalf("model tidak dikirim dengan benar: %v", gotPayload["model"])
	}
}

func TestChatNotConfigured(t *testing.T) {
	_, err := Chat(Config{}, "model", "s", "u", time.Second)
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("harusnya ErrNotConfigured, dapat %v", err)
	}
	cfg := Config{BaseURL: "https://ai.test", APIKey: "sk", Models: []string{"m"}}
	if _, err := Chat(cfg, "  ", "s", "u", time.Second); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("model kosong harusnya ErrNotConfigured, dapat %v", err)
	}
}

func TestChatAuthFailed(t *testing.T) {
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid key"}`))
	}))

	_, err := Chat(cfg, "model-a", "s", "u", 5*time.Second)
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("harusnya ErrAuthFailed, dapat %v", err)
	}
}

func TestChatConnectFailed(t *testing.T) {
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"boom"}`))
	}))

	_, err := Chat(cfg, "model-a", "s", "u", 5*time.Second)
	if !errors.Is(err, ErrConnectFailed) {
		t.Fatalf("harusnya ErrConnectFailed, dapat %v", err)
	}

	// Server mati (port tertutup) juga termasuk gagal terhubung.
	cfgDown := Config{BaseURL: "http://127.0.0.1:1/v1", APIKey: "sk", Models: []string{"m"}}
	_, err = Chat(cfgDown, "model-a", "s", "u", 2*time.Second)
	if !errors.Is(err, ErrConnectFailed) {
		t.Fatalf("server mati harusnya ErrConnectFailed, dapat %v", err)
	}
}

func TestChatTimeout(t *testing.T) {
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.Write([]byte(`{"choices":[{"message":{"content":"terlambat"}}]}`))
	}))

	_, err := Chat(cfg, "model-a", "s", "u", 50*time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("harusnya ErrTimeout, dapat %v", err)
	}
}

func TestChatErrorNeverContainsAPIKey(t *testing.T) {
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	_, err := Chat(cfg, "model-a", "s", "u", 5*time.Second)
	if err != nil && strings.Contains(err.Error(), "sk-uji-123456") {
		t.Fatalf("pesan error tidak boleh memuat API key: %v", err)
	}
}

func TestChatWithFallback(t *testing.T) {
	// Model pertama gagal 500, model kedua berhasil.
	calls := 0
	cfg := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var payload struct {
			Model string `json:"model"`
		}
		json.NewDecoder(r.Body).Decode(&payload)
		if payload.Model == "model-a" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"jawaban b"}}]}`))
	}))

	text, model, err := ChatWithFallback(cfg, "s", "u", 5*time.Second)
	if err != nil {
		t.Fatalf("ChatWithFallback gagal: %v", err)
	}
	if text != "jawaban b" || model != "model-b" {
		t.Fatalf("hasil tidak sesuai: %q dari %q", text, model)
	}

	// Kegagalan autentikasi tidak perlu dicoba ke model berikutnya.
	calls = 0
	cfgAuth := completeConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	_, _, err = ChatWithFallback(cfgAuth, "s", "u", 5*time.Second)
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("harusnya ErrAuthFailed, dapat %v", err)
	}
	if calls != 1 {
		t.Fatalf("kegagalan auth harusnya berhenti di model pertama, panggilan: %d", calls)
	}
}
