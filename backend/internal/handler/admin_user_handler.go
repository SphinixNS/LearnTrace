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

// Create menangani POST /api/v1/admin/users.
//
// Body dibaca sebagai JSON. Isian yang kosong/salah format dijawab 400,
// email ganda 409, dan role selain guru/siswa dijawab ROLE_NOT_ALLOWED.
func (h *AdminUserHandler) Create(c *gin.Context) {
	var req service.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: periksa nama, email, password, role, dan pilihan kelas/mapel", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.CreateUser(req)
	if err != nil {
		handleCreateUserError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Pengguna berhasil dibuat", result)
}

// handleCreateUserError menerjemahkan error service menjadi respons HTTP.
// Dipisah dari Create supaya method utamanya tetap pendek dan mudah dibaca.
func handleCreateUserError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEmailAlreadyUsed):
		response.Error(c, http.StatusConflict, err.Error(), "EMAIL_ALREADY_USED")

	case errors.Is(err, service.ErrRoleNotAllowed):
		response.Error(c, http.StatusBadRequest, err.Error(), "ROLE_NOT_ALLOWED")

	case errors.Is(err, service.ErrClassRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "CLASS_REQUIRED")

	case errors.Is(err, service.ErrSubjectRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "SUBJECT_REQUIRED")

	case isUserValidationError(err):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}

// Update menangani PUT /api/v1/admin/users/:id.
//
// Body: name, email, class_id (siswa), subject_id (guru). Peran tidak bisa
// diubah; field role di body diabaikan sepenuhnya.
func (h *AdminUserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: periksa nama, email, dan pilihan kelas/mapel", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.UpdateUser(id, req)
	if err != nil {
		handleUpdateUserError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Data pengguna berhasil diperbarui", result)
}

// handleUpdateUserError menerjemahkan error service menjadi respons HTTP.
func handleUpdateUserError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "USER_NOT_FOUND")

	case errors.Is(err, service.ErrEmailAlreadyUsed):
		response.Error(c, http.StatusConflict, err.Error(), "EMAIL_ALREADY_USED")

	case errors.Is(err, service.ErrClassRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "CLASS_REQUIRED")

	case errors.Is(err, service.ErrSubjectRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "SUBJECT_REQUIRED")

	case isUserValidationError(err):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}

// UpdateStatus menangani PATCH /api/v1/admin/users/:id/status.
//
// Body: {"is_active": true|false}. Akun tidak dihapus, hanya dinonaktifkan.
func (h *AdminUserHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: isi is_active dengan true atau false", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.UpdateUserStatus(id, req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Error(c, http.StatusNotFound, err.Error(), "USER_NOT_FOUND")
			return
		}
		if isUserValidationError(err) {
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Status pengguna berhasil diperbarui", result)
}

// ResetPassword menangani POST /api/v1/admin/users/:id/reset-password.
//
// Tanpa body. Jawaban berisi password sementara yang hanya tampil sekali.
func (h *AdminUserHandler) ResetPassword(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.ResetPassword(id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.Error(c, http.StatusNotFound, err.Error(), "USER_NOT_FOUND")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Password berhasil direset", result)
}

// isUserValidationError mengumpulkan semua error isian yang jawabannya
// VALIDATION_ERROR, supaya daftarnya tidak ditulis berulang di tiap handler.
func isUserValidationError(err error) bool {
	return errors.Is(err, service.ErrNameRequired) ||
		errors.Is(err, service.ErrEmailRequired) ||
		errors.Is(err, service.ErrEmailInvalid) ||
		errors.Is(err, service.ErrPasswordRequired) ||
		errors.Is(err, service.ErrPasswordTooShort) ||
		errors.Is(err, service.ErrRoleRequired) ||
		errors.Is(err, service.ErrClassNotFound) ||
		errors.Is(err, service.ErrSubjectNotFound) ||
		errors.Is(err, service.ErrTeacherSubjectInUse) ||
		errors.Is(err, service.ErrStatusRequired)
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
