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

// SubmitSubmission menangani POST /api/v1/student/submissions/:id/submit.
func (h *StudentHandler) SubmitSubmission(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.SubmitSubmission(userID, submissionID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Tugas berhasil dikumpulkan", result)
}

// GetSubmissionResult menangani GET /api/v1/student/submissions/:id/result.
func (h *StudentHandler) GetSubmissionResult(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.GetSubmissionResult(userID, submissionID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Hasil pengerjaan berhasil diambil", result)
}

// AppendActivityEvents menangani POST /api/v1/student/submissions/:id/events.
func (h *StudentHandler) AppendActivityEvents(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	var request dto.ActivityEventBatchRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Body permintaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.AppendActivityEvents(userID, submissionID, request)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Catatan aktivitas berhasil diterima", result)
}

// GetWorkspace menangani GET /api/v1/student/submissions/:id/workspace.
func (h *StudentHandler) GetWorkspace(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.GetWorkspace(userID, submissionID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Workspace pengerjaan berhasil diambil", result)
}

// SaveAnswer menangani PUT /api/v1/student/answers/:answerId.
func (h *StudentHandler) SaveAnswer(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	answerID, err := strconv.ParseInt(c.Param("answerId"), 10, 64)
	if err != nil || answerID < 1 {
		response.Error(c, http.StatusBadRequest, "ID jawaban tidak valid", "VALIDATION_ERROR")
		return
	}

	var request dto.SaveAnswerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Body permintaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.SaveAnswer(userID, answerID, request.Content)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Jawaban berhasil disimpan", result)
}

// GetSubmissionDetail menangani GET /api/v1/student/submissions/:id.
func (h *StudentHandler) GetSubmissionDetail(c *gin.Context) {
	userID, ok := currentStudentUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.GetSubmissionDetail(userID, submissionID)
	if err != nil {
		writeStudentError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Detail pengerjaan berhasil diambil", result)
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
	case errors.Is(err, service.ErrSubmissionForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrNotSubmitted):
		response.Error(c, http.StatusBadRequest, err.Error(), "NOT_SUBMITTED")
	case errors.Is(err, service.ErrSubmissionLocked):
		response.Error(c, http.StatusConflict, err.Error(), "SUBMISSION_LOCKED")
	case errors.Is(err, service.ErrSubmissionNotStarted):
		response.Error(c, http.StatusConflict, err.Error(), "SUBMISSION_NOT_STARTED")
	case errors.Is(err, service.ErrAnswerContentAbsent):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrAnswerNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "ANSWER_NOT_FOUND")
	case errors.Is(err, service.ErrTimeExpired):
		response.Error(c, http.StatusBadRequest, err.Error(), "TIME_EXPIRED")
	case errors.Is(err, service.ErrContentTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, err.Error(), "CONTENT_TOO_LARGE")
	case errors.Is(err, service.ErrActivityBatchTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, err.Error(), "BATCH_TOO_LARGE")
	case errors.Is(err, service.ErrActivityPayloadTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, err.Error(), "PAYLOAD_TOO_LARGE")
	case errors.Is(err, service.ErrActivityBatchEmpty),
		errors.Is(err, service.ErrInvalidActivitySequence),
		errors.Is(err, service.ErrInvalidActivityType),
		errors.Is(err, service.ErrInvalidActivityPayload),
		errors.Is(err, service.ErrInvalidActivityOffset),
		errors.Is(err, service.ErrInvalidActivityAnswer):
		code := "VALIDATION_ERROR"
		switch {
		case errors.Is(err, service.ErrInvalidActivitySequence):
			code = "INVALID_SEQ"
		case errors.Is(err, service.ErrInvalidActivityType):
			code = "INVALID_EVENT_TYPE"
		case errors.Is(err, service.ErrInvalidActivityAnswer):
			code = "INVALID_ANSWER_ID"
		}
		response.Error(c, http.StatusBadRequest, err.Error(), code)
	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal", "INTERNAL_SERVER_ERROR")
	}
}
