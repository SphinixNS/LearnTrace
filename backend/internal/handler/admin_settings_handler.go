package handler

import (
	"errors"
	"net/http"
	"strings"

	"backend/internal/audit"
	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminSettingsHandler menangani HTTP untuk Pengaturan Sistem (BE-19):
// membaca, menyimpan, dan menguji koneksi AI.
type AdminSettingsHandler struct {
	settingsService service.SystemSettingService
	auditWriter     audit.Writer
}

// NewAdminSettingsHandler membuat instance baru AdminSettingsHandler. Penulis
// audit bersifat opsional supaya pemanggil lama tetap kompatibel.
func NewAdminSettingsHandler(settingsService service.SystemSettingService, auditWriters ...audit.Writer) *AdminSettingsHandler {
	handler := &AdminSettingsHandler{settingsService: settingsService}
	if len(auditWriters) > 0 {
		handler.auditWriter = auditWriters[0]
	}
	return handler
}

// GetSettings menangani GET /api/v1/admin/settings.
func (h *AdminSettingsHandler) GetSettings(c *gin.Context) {
	result, err := h.settingsService.Get()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membaca pengaturan sistem", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Pengaturan sistem berhasil diambil", result)
}

// UpdateSettings menangani PUT /api/v1/admin/settings.
func (h *AdminSettingsHandler) UpdateSettings(c *gin.Context) {
	userID, ok := c.Get(middleware.ContextUserID)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Sesi tidak valid", "MISSING_TOKEN")
		return
	}
	adminUserID, _ := userID.(int64)

	var req dto.UpdateSystemSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format JSON tidak valid atau isian belum lengkap", "VALIDATION_ERROR")
		return
	}

	result, err := h.settingsService.Update(adminUserID, &req)
	if err != nil {
		writeSettingsError(c, err)
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionSettingsUpdated, audit.TargetSettings, nil, map[string]any{})
	response.Success(c, http.StatusOK, "Pengaturan sistem berhasil disimpan", result)
}

// TestConnection menangani POST /api/v1/admin/settings/test-connection.
//
// Kegagalan koneksi dijawab HTTP 200 dengan success=false, ok=false, dan
// pesan lengkap (latency_ms tetap diukur) supaya halaman admin bisa
// menampilkannya langsung; kode penyebabnya ikut di field error
// (AI_CONNECT_FAILED, AI_AUTH_FAILED, AI_TIMEOUT). Koneksi yang belum
// lengkap sama sekali tetap ditolak 400 AI_NOT_CONFIGURED.
func (h *AdminSettingsHandler) TestConnection(c *gin.Context) {
	var override *dto.TestConnectionRequest
	if c.Request.Body != nil {
		var req dto.TestConnectionRequest
		if err := c.ShouldBindJSON(&req); err == nil {
			if strings.TrimSpace(req.AIBaseURL) != "" || strings.TrimSpace(req.AIAPIKey) != "" || len(req.AIModels) > 0 {
				override = &req
			}
		}
	}

	result, errorCode, err := h.settingsService.TestConnection(override)
	if err != nil {
		detail := map[string]any{"ok": false, "reason": errorCode}
		if errors.Is(err, service.ErrAISettingsNotConfigured) {
			recordAudit(c, h.auditWriter, audit.ActionConnectionTested, audit.TargetSettings, nil, detail)
			response.Error(c, http.StatusBadRequest, "Koneksi AI belum lengkap: isi base URL, API key, dan 5 model terlebih dahulu", "AI_NOT_CONFIGURED")
			return
		}
		if errors.Is(err, service.ErrSettingsURLInvalid) {
			recordAudit(c, h.auditWriter, audit.ActionConnectionTested, audit.TargetSettings, nil, detail)
			response.Error(c, http.StatusBadRequest, err.Error(), "URL_INVALID")
			return
		}
		if errors.Is(err, service.ErrSettingsModelListInvalid) {
			recordAudit(c, h.auditWriter, audit.ActionConnectionTested, audit.TargetSettings, nil, detail)
			response.Error(c, http.StatusBadRequest, err.Error(), "MODEL_LIST_INVALID")
			return
		}
		// Kegagalan saat mencoba: tetap laporkan hasil pengukuran. Pesan
		// lengkap sudah disusun service (result.Message) — dipakai langsung
		// agar tidak ada dua mapping kode→pesan yang harus berubah bersama.
		recordAudit(c, h.auditWriter, audit.ActionConnectionTested, audit.TargetSettings, nil, detail)
		c.JSON(http.StatusOK, response.Response{
			Success: false,
			Message: result.Message,
			Data:    result,
			Error:   errorCode,
		})
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionConnectionTested, audit.TargetSettings, nil, map[string]any{
		"ok":         result.OK,
		"latency_ms": result.LatencyMS,
	})
	response.Success(c, http.StatusOK, "Uji koneksi berhasil", result)
}

// writeSettingsError memetakan kesalahan validasi ke kode di spesifikasi.
func writeSettingsError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrSettingsURLInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "URL_INVALID")
	case errors.Is(err, service.ErrSettingsModelListInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "MODEL_LIST_INVALID")
	case errors.Is(err, service.ErrSettingsSimilarityInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "SIMILARITY_RANGE_INVALID")
	case errors.Is(err, service.ErrSettingsPasteInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "PASTE_RANGE_INVALID")
	default:
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan pengaturan sistem", "INTERNAL_SERVER_ERROR")
	}
}
