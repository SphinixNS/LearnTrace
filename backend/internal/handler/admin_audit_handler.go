package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminAuditHandler menangani pembacaan log audit (BE-20).
type AdminAuditHandler struct {
	auditLogService service.AuditLogService
}

// NewAdminAuditHandler membuat instance baru AdminAuditHandler.
func NewAdminAuditHandler(auditLogService service.AuditLogService) *AdminAuditHandler {
	return &AdminAuditHandler{auditLogService: auditLogService}
}

// List menangani GET /api/v1/admin/audit-logs.
//
// Parameter opsional: action, actor_role, actor_email, target_type, date_from,
// date_to, search, page, limit.
func (h *AdminAuditHandler) List(c *gin.Context) {
	query, err := parseAuditLogQuery(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	result, err := h.auditLogService.List(query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Daftar log audit berhasil diambil", result)
}

func parseAuditLogQuery(c *gin.Context) (service.AuditLogQuery, error) {
	query := service.AuditLogQuery{
		Action:     c.Query("action"),
		ActorRole:  c.Query("actor_role"),
		ActorEmail: c.Query("actor_email"),
		TargetType: c.Query("target_type"),
		Search:     c.Query("search"),
		Page:       1,
		Limit:      20,
	}

	if raw := c.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil || page < 1 {
			return query, errors.New("parameter page harus berupa angka positif")
		}
		query.Page = page
	}
	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return query, errors.New("parameter limit harus berupa angka positif")
		}
		query.Limit = limit
	}

	if raw := c.Query("date_from"); raw != "" {
		from, err := parseAuditDate(raw, false)
		if err != nil {
			return query, errors.New("parameter date_from harus berformat YYYY-MM-DD atau RFC3339")
		}
		query.DateFrom = &from
	}
	if raw := c.Query("date_to"); raw != "" {
		to, err := parseAuditDate(raw, true)
		if err != nil {
			return query, errors.New("parameter date_to harus berformat YYYY-MM-DD atau RFC3339")
		}
		query.DateTo = &to
	}

	return query, nil
}

// parseAuditDate menerima tanggal saja (YYYY-MM-DD) atau RFC3339. Untuk
// tanggal saja, date_from menjadi awal hari dan date_to menjadi awal hari
// berikutnya supaya seluruh hari tersebut ikut terambil.
func parseAuditDate(raw string, endOfDay bool) (time.Time, error) {
	if parsed, err := time.ParseInLocation("2006-01-02", raw, time.Local); err == nil {
		if endOfDay {
			return parsed.Add(24 * time.Hour), nil
		}
		return parsed, nil
	}
	return time.Parse(time.RFC3339, raw)
}
