package handler

import (
	"errors"
	"net/http"
	"strconv"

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

// List menangani GET /api/v1/admin/users.
//
// Parameter opsional: role, search, status, page, limit.
// Nilai yang salah format ditolak sebagai VALIDATION_ERROR; filter yang tidak
// dikenal (misalnya role=admin) juga ditolak oleh service.
func (h *AdminUserHandler) List(c *gin.Context) {
	query, err := parseListUsersQuery(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.ListUsers(query)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRoleFilter) || errors.Is(err, service.ErrInvalidStatusFilter) {
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Daftar pengguna berhasil diambil", result)
}

// GetByID menangani GET /api/v1/admin/users/:id.
//
// ID diambil dari path, lalu diubah ke angka. ID bukan angka ditolak sebagai
// VALIDATION_ERROR; ID yang tidak ada / akun admin dijawab USER_NOT_FOUND.
func (h *AdminUserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.GetUserByID(id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Error(c, http.StatusNotFound, "Pengguna tidak ditemukan", "USER_NOT_FOUND")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Data pengguna berhasil diambil", result)
}

// parseListUsersQuery membaca query string menjadi ListUsersQuery.
// Nilai default dipasang di sini (page=1, limit=10) agar service menerima
// angka yang selalu masuk akal.
func parseListUsersQuery(c *gin.Context) (service.ListUsersQuery, error) {
	query := service.ListUsersQuery{
		Role:   c.Query("role"),
		Search: c.Query("search"),
		Status: c.Query("status"),
		Page:   1,
		Limit:  10,
	}

	if raw := c.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("parameter page harus berupa angka")
		}
		query.Page = page
	}

	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("parameter limit harus berupa angka")
		}
		query.Limit = limit
	}

	return query, nil
}
