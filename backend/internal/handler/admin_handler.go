package handler

import (
	"backend/internal/response"
	"backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService service.AdminService
}

func NewAdminHandler(adminService service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) GetDashboard(c *gin.Context) {
	data, err := h.adminService.GetDashboardData()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data dashboard", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Data dashboard admin berhasil diambil", data)
}
