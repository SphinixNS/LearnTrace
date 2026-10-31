package handler

import (
	"net/http"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminUserHandler menangani request HTTP untuk kelola akun pengguna oleh admin (BE-02).
type AdminUserHandler struct {
	adminUserService service.AdminUserService
}

// NewAdminUserHandler membuat instance baru AdminUserHandler.
func NewAdminUserHandler(adminUserService service.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{adminUserService: adminUserService}
}

// UserOptions menangani GET /api/v1/admin/user-options.
// Mengembalikan daftar kelas dan mapel untuk pilihan form tambah/ubah pengguna.
func (h *AdminUserHandler) UserOptions(c *gin.Context) {
	result, err := h.adminUserService.GetUserOptions()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Pilihan form pengguna berhasil diambil", result)
}
