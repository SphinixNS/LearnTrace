package handler

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// StudentHandler menangani endpoint BE-10 untuk siswa.
type StudentHandler struct {
	service service.StudentService
}

// NewStudentHandler membuat instance StudentHandler.
func NewStudentHandler(service service.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

// GetDashboard menangani GET /api/v1/student/dashboard.
func (h *StudentHandler) GetDashboard(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	dashboard, err := h.service.GetDashboard(userID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Dashboard siswa berhasil diambil", dashboard)
}

// ListAssignments menangani GET /api/v1/student/assignments.
func (h *StudentHandler) ListAssignments(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	// Parse query parameters
	statusFilter := c.Query("status")
	var statusPtr *string
	if statusFilter != "" {
		statusPtr = &statusFilter
	}

	subjectIDStr := c.Query("subject_id")
	var subjectIDPtr *int64
	if subjectIDStr != "" {
		subjectID, err := strconv.ParseInt(subjectIDStr, 10, 64)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "subject_id tidak valid", "VALIDATION_ERROR")
			return
		}
		subjectIDPtr = &subjectID
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	result, err := h.service.ListAssignments(userID, statusPtr, subjectIDPtr, page, limit)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Daftar tugas berhasil diambil", result)
}

// GetAssignmentDetail menangani GET /api/v1/student/assignments/:id.
func (h *StudentHandler) GetAssignmentDetail(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	detail, err := h.service.GetAssignmentDetail(userID, assignmentID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Detail tugas berhasil diambil", detail)
}

// StartAssignment menangani POST /api/v1/student/assignments/:id/start.
func (h *StudentHandler) StartAssignment(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	var request dto.StartAssignmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Body permintaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.StartAssignment(userID, assignmentID, request.Consent)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Pengerjaan tugas berhasil dimulai", result)
}

// currentStudentUserID mengambil ID akun dari token. Middleware sudah memastikan
// peran siswa, jadi kegagalan di sini berarti sesi tidak valid.
func currentStudentUserID(c *gin.Context) (int64, bool) {
	rawUserID, exists := c.Get(middleware.ContextUserID)
	id, ok := rawUserID.(int64)
	if !exists || !ok || id < 1 {
		response.Error(c, http.StatusUnauthorized, "Sesi tidak valid, silakan login lagi", "UNAUTHENTICATED")
		return 0, false
	}
	return id, true
}

// writeStudentError memetakan error BE-10 ke respons HTTP.
func writeStudentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrStudentProfileNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "STUDENT_NOT_FOUND")
	case errors.Is(err, service.ErrStudentHasNoClass):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrAssignmentNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "ASSIGNMENT_NOT_FOUND")
	case errors.Is(err, service.ErrAssignmentNotAccessible):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrInvalidStudentStatusFilter):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrAssignmentNotAvailable):
		response.Error(c, http.StatusForbidden, err.Error(), "ASSIGNMENT_NOT_AVAILABLE")
	case errors.Is(err, service.ErrConsentRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "CONSENT_REQUIRED")
	case errors.Is(err, service.ErrDeadlinePassed):
		response.Error(c, http.StatusBadRequest, err.Error(), "DEADLINE_PASSED")
	case errors.Is(err, service.ErrAlreadySubmitted):
		response.Error(c, http.StatusConflict, err.Error(), "ALREADY_SUBMITTED")
	case errors.Is(err, service.ErrSubmissionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "SUBMISSION_NOT_FOUND")
	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal", "INTERNAL_SERVER_ERROR")
	}
}
