package handler

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/audit"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminUserHandler menangani request HTTP untuk kelola akun pengguna oleh admin (BE-02).
type AdminUserHandler struct {
	adminUserService service.AdminUserService
	auditWriter      audit.Writer
}

// NewAdminUserHandler membuat instance baru AdminUserHandler. Penulis audit
// bersifat opsional supaya pemanggil lama tetap kompatibel.
func NewAdminUserHandler(adminUserService service.AdminUserService, auditWriters ...audit.Writer) *AdminUserHandler {
	handler := &AdminUserHandler{adminUserService: adminUserService}
	if len(auditWriters) > 0 {
		handler.auditWriter = auditWriters[0]
	}
	return handler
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

	recordAudit(c, h.auditWriter, audit.ActionUserCreated, audit.TargetUser, &result.ID, map[string]any{
		"name":  result.Name,
		"email": result.Email,
		"role":  result.Role,
	})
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

	recordAudit(c, h.auditWriter, audit.ActionUserUpdated, audit.TargetUser, &result.ID, map[string]any{
		"name":  result.Name,
		"email": result.Email,
		"role":  result.Role,
	})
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

	case errors.Is(err, service.ErrTeacherSubjectInUse):
		response.Error(c, http.StatusConflict, err.Error(), "TEACHER_SUBJECT_IN_USE")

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
	recordAudit(c, h.auditWriter, audit.ActionUserStatusChanged, audit.TargetUser, &result.ID, map[string]any{
		"name":      result.Name,
		"email":     result.Email,
		"is_active": result.IsActive,
	})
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
	recordAudit(c, h.auditWriter, audit.ActionUserPasswordReset, audit.TargetUser, &id, map[string]any{
		"must_change_password": result.MustChangePassword,
	})
}

// SubjectChangePreview menangani GET /api/v1/admin/users/:id/subject-change.
// Hasilnya menunjukkan kelas mana yang boleh dilepas dan mana yang wajib
// diserahterimakan sebelum mapel guru diubah.
func (h *AdminUserHandler) SubjectChangePreview(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.GetSubjectChangePreview(id)
	if err != nil {
		handleSubjectChangeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Pratinjau ganti mapel berhasil diambil", result)
}

// ChangeSubject menangani POST /api/v1/admin/users/:id/subject-change.
// Body: subject_id, confirm_detach, dan handovers. Semua kelas lama harus
// diamankan dulu; kalau satu saja gagal, seluruh perubahan dibatalkan.
func (h *AdminUserHandler) ChangeSubject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengguna tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.ChangeSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: periksa subject_id, confirm_detach, dan handovers", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminUserService.ChangeSubject(id, req)
	if err != nil {
		handleSubjectChangeError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Mapel guru berhasil diganti", result)
	recordAudit(c, h.auditWriter, audit.ActionUserSubjectChanged, audit.TargetUser, &result.ID, map[string]any{
		"name":  result.Name,
		"email": result.Email,
	})
}

// handleSubjectChangeError menerjemahkan error alur ganti mapel menjadi
// respons HTTP. 409 dipakai untuk konflik data yang masih bisa diselesaikan
// dengan mengirim pratinjau/konfirmasi yang benar.
func handleSubjectChangeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "USER_NOT_FOUND")

	case errors.Is(err, service.ErrTeacherNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "TEACHER_NOT_FOUND")

	case errors.Is(err, service.ErrTeacherSubjectNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "TEACHER_SUBJECT_NOT_FOUND")

	case errors.Is(err, service.ErrSubjectNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "SUBJECT_NOT_FOUND")

	case errors.Is(err, service.ErrClassSubjectNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "CLASS_SUBJECT_NOT_FOUND")

	case errors.Is(err, service.ErrSubjectRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "SUBJECT_REQUIRED")

	case errors.Is(err, service.ErrSubjectUnchanged):
		response.Error(c, http.StatusBadRequest, err.Error(), "SUBJECT_UNCHANGED")

	case errors.Is(err, service.ErrReplacementTeacherInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "REPLACEMENT_TEACHER_INVALID")

	case errors.Is(err, service.ErrHandoverDuplicate):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	case errors.Is(err, service.ErrTeacherSubjectChangeRequired):
		response.Error(c, http.StatusConflict, err.Error(), "SUBJECT_CHANGE_HANDOVER_REQUIRED")

	case errors.Is(err, service.ErrSubjectChangeConfirmRequired):
		response.Error(c, http.StatusConflict, err.Error(), "SUBJECT_CHANGE_CONFIRMATION_REQUIRED")

	case errors.Is(err, service.ErrClassSubjectInUse):
		response.Error(c, http.StatusConflict, err.Error(), "CLASS_SUBJECT_IN_USE")

	case errors.Is(err, service.ErrTeacherSubjectInUse):
		response.Error(c, http.StatusConflict, err.Error(), "TEACHER_SUBJECT_IN_USE")

	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}

// isUserValidationError mengumpulkan semua error isian yang jawabannya
// VALIDATION_ERROR, supaya daftarnya tidak ditulis berulang di tiap handler.
func isUserValidationError(err error) bool {
	return errors.Is(err, service.ErrNameRequired) ||
		errors.Is(err, service.ErrNameTooLong) ||
		errors.Is(err, service.ErrEmailRequired) ||
		errors.Is(err, service.ErrEmailInvalid) ||
		errors.Is(err, service.ErrEmailTooLong) ||
		errors.Is(err, service.ErrPasswordRequired) ||
		errors.Is(err, service.ErrPasswordTooShort) ||
		errors.Is(err, service.ErrPasswordTooLong) ||
		errors.Is(err, service.ErrRoleRequired) ||
		errors.Is(err, service.ErrClassNotFound) ||
		errors.Is(err, service.ErrSubjectNotFound) ||
		errors.Is(err, service.ErrStatusRequired)
}

// parseListUsersQuery membaca query string menjadi ListUsersQuery.
// Nilai default dipasang di sini (page=1, limit=20) agar service menerima
// angka yang selalu masuk akal.
func parseListUsersQuery(c *gin.Context) (service.ListUsersQuery, error) {
	query := service.ListUsersQuery{
		Role:   c.Query("role"),
		Search: c.Query("search"),
		Status: c.Query("status"),
		Page:   1,
		Limit:  20,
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
