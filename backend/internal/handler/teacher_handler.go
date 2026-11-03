package handler

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/middleware"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherHandler struct {
	teacherService service.TeacherService
}

func NewTeacherHandler(teacherService service.TeacherService) *TeacherHandler {
	return &TeacherHandler{teacherService: teacherService}
}

// Dashboard menangani GET /api/v1/teacher/dashboard.
func (h *TeacherHandler) Dashboard(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	result, err := h.teacherService.GetDashboard(userID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Ringkasan dashboard guru berhasil diambil", result)
}

// ListClasses menangani GET /api/v1/teacher/classes.
func (h *TeacherHandler) ListClasses(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	result, err := h.teacherService.ListClasses(userID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Daftar kelas guru berhasil diambil", result)
}

// GetClassByID menangani GET /api/v1/teacher/classes/:id.
func (h *TeacherHandler) GetClassByID(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	classID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || classID < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.GetClassDetail(userID, classID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Detail kelas berhasil diambil", result)
}

// currentTeacherUserID mengambil ID akun dari token. Middleware sudah memastikan
// peran guru, jadi kegagalan di sini berarti sesi tidak valid.
func currentTeacherUserID(c *gin.Context) (int64, bool) {
	rawUserID, exists := c.Get(middleware.ContextUserID)
	id, ok := rawUserID.(int64)
	if !exists || !ok || id < 1 {
		response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		return 0, false
	}
	return id, true
}

// writeTeacherError memetakan error BE-07 ke respons HTTP.
func writeTeacherError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTeacherProfileNotFound):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrClassNotFound):
		response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
	case errors.Is(err, service.ErrTeacherNotInClass):
		response.Error(c, http.StatusForbidden, "Anda tidak mengajar kelas ini", "FORBIDDEN")
	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}
