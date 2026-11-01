package handler

import (
	"net/http"

	"backend/internal/response"
	"backend/internal/service"
	"github.com/gin-gonic/gin"
)

type AdminDashboardHandler struct{ service service.AdminDashboardService }

func NewAdminDashboardHandler(s service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{service: s}
}

func (h *AdminDashboardHandler) Get(c *gin.Context) {
	data, err := h.service.GetDashboard()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}
	response.Success(c, http.StatusOK, "Ringkasan dashboard berhasil diambil", data)
}
