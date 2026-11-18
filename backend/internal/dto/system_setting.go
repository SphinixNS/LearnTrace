package dto

import "time"

// SystemSettingResponse adalah data respons GET/PUT /api/v1/admin/settings.
// API key tidak pernah dikembalikan utuh: hanya status ada atau tidaknya
// (ai_api_key_set) dan bentuk tersamar (ai_api_key_masked).
type SystemSettingResponse struct {
	AIBaseURL        string     `json:"ai_base_url"`
	AIAPIKeySet      bool       `json:"ai_api_key_set"`
	AIAPIKeyMasked   string     `json:"ai_api_key_masked"`
	AIModels         []string   `json:"ai_models"`
	SimilarityHigh   int        `json:"similarity_high"`
	SimilarityMedium int        `json:"similarity_medium"`
	PasteHigh        int        `json:"paste_high"`
	PasteMedium      int        `json:"paste_medium"`
	UpdatedAt        *time.Time `json:"updated_at"`
	UpdatedByName    string     `json:"updated_by_name"`
}

// UpdateSystemSettingRequest adalah body PUT /api/v1/admin/settings.
// AiAPIKey bersifat opsional: kosong berarti kunci lama tetap dipakai.
type UpdateSystemSettingRequest struct {
	AIBaseURL        string   `json:"ai_base_url"`
	AIAPIKey         string   `json:"ai_api_key"`
	AIModels         []string `json:"ai_models"`
	SimilarityHigh   int      `json:"similarity_high"`
	SimilarityMedium int      `json:"similarity_medium"`
	PasteHigh        int      `json:"paste_high"`
	PasteMedium      int      `json:"paste_medium"`
}

// SystemSettingTestResponse adalah data respons POST
// /api/v1/admin/settings/test-connection.
type SystemSettingTestResponse struct {
	OK        bool   `json:"ok"`
	LatencyMS int64  `json:"latency_ms"`
	Message   string `json:"message"`
}

// TestConnectionRequest adalah body opsional untuk POST /api/v1/admin/settings/test-connection.
// Bila dikirim, server akan menguji parameter yang dikirim (misal yang sedang diketik di form).
// Bila kosong atau tidak dikirim, server menguji pengaturan yang sudah tersimpan di database.
type TestConnectionRequest struct {
	AIBaseURL string   `json:"ai_base_url"`
	AIAPIKey  string   `json:"ai_api_key"`
	AIModels  []string `json:"ai_models"`
}
