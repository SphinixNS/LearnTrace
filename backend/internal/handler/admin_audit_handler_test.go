package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/handler"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockAuditLogService struct {
	query  service.AuditLogQuery
	result *service.AuditLogListResponse
	err    error
}

func (m *mockAuditLogService) List(query service.AuditLogQuery) (*service.AuditLogListResponse, error) {
	m.query = query
	if m.err != nil {
		return nil, m.err
	}
	return m.result, nil
}

func setupAuditHandlerTest(svc service.AuditLogService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewAdminAuditHandler(svc)
	r := gin.New()
	r.GET("/api/v1/admin/audit-logs", h.List)
	return r
}

func TestAdminAuditHandler_ListParsesFilters(t *testing.T) {
	at := time.Date(2026, 11, 12, 10, 0, 0, 0, time.Local)
	svc := &mockAuditLogService{result: &service.AuditLogListResponse{
		Items: []service.AuditLogItem{{
			ID:         1,
			At:         at,
			ActorEmail: "admin@example.com",
			Action:     "USER_CREATED",
		}},
		Total: 1,
		Page:  2,
		Limit: 5,
	}}
	r := setupAuditHandlerTest(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs?action=USER_CREATED&actor_role=admin&actor_email=admin%40example.com&target_type=user&search=admin&date_from=2026-11-01&date_to=2026-11-12&page=2&limit=5", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin 200. Body: %s", w.Code, w.Body.String())
	}
	if svc.query.Action != "USER_CREATED" || svc.query.ActorRole != "admin" {
		t.Errorf("filter action/role tidak sesuai: %+v", svc.query)
	}
	if svc.query.Page != 2 || svc.query.Limit != 5 {
		t.Errorf("paginasi tidak sesuai: %+v", svc.query)
	}
	if svc.query.DateFrom == nil || svc.query.DateTo == nil {
		t.Fatalf("rentang tanggal tidak terisi: %+v", svc.query)
	}
	if svc.query.DateFrom.Day() != 1 || svc.query.DateTo.Day() != 13 {
		t.Errorf("rentang tanggal tidak sesuai: from=%v to=%v", svc.query.DateFrom, svc.query.DateTo)
	}

	var resp struct {
		Success bool                         `json:"success"`
		Data    service.AuditLogListResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("gagal unmarshal respons: %v", err)
	}
	if !resp.Success || resp.Data.Total != 1 || len(resp.Data.Items) != 1 {
		t.Errorf("respons tidak sesuai: %+v", resp)
	}
}

func TestAdminAuditHandler_ListRejectsInvalidDate(t *testing.T) {
	r := setupAuditHandlerTest(&mockAuditLogService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs?date_from=12-11-2026", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "VALIDATION_ERROR")
}

func TestAdminAuditHandler_ListRejectsInvalidPage(t *testing.T) {
	r := setupAuditHandlerTest(&mockAuditLogService{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs?page=0", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "VALIDATION_ERROR")
}

func TestAdminAuditHandler_ListServiceError(t *testing.T) {
	r := setupAuditHandlerTest(&mockAuditLogService{err: errors.New("db down")})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit-logs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, ingin 500", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "INTERNAL_SERVER_ERROR")
}
