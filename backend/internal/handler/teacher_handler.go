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

// ListAssignments menangani GET /api/v1/teacher/assignments.
func (h *TeacherHandler) ListAssignments(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	// Parse query params
	var statusFilter, classIDFilter *string
	if status := c.Query("status"); status != "" {
		statusFilter = &status
	}
	if classIDStr := c.Query("class_id"); classIDStr != "" {
		classIDFilter = &classIDStr
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	var classID *int64
	if classIDFilter != nil {
		id, err := strconv.ParseInt(*classIDFilter, 10, 64)
		if err != nil || id < 1 {
			response.Error(c, http.StatusBadRequest, "class_id tidak valid", "VALIDATION_ERROR")
			return
		}
		classID = &id
	}

	result, err := h.teacherService.ListAssignments(userID, statusFilter, classID, page, limit)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Daftar tugas berhasil diambil", result)
}

// GetAssignmentDefaults menangani GET /api/v1/teacher/assignments/defaults.
func (h *TeacherHandler) GetAssignmentDefaults(c *gin.Context) {
	result := h.teacherService.GetAssignmentDefaults()
	response.Success(c, http.StatusOK, "Default tugas berhasil diambil", result)
}

// GetAssignmentByID menangani GET /api/v1/teacher/assignments/:id.
func (h *TeacherHandler) GetAssignmentByID(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.GetAssignmentDetail(userID, assignmentID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Detail tugas berhasil diambil", result)
}

// CreateAssignment menangani POST /api/v1/teacher/assignments.
func (h *TeacherHandler) CreateAssignment(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	var req dto.CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.CreateAssignment(userID, &req)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "Tugas berhasil dibuat", result)
}

// UpdateAssignment menangani PUT /api/v1/teacher/assignments/:id.
func (h *TeacherHandler) UpdateAssignment(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	var req dto.UpdateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.UpdateAssignment(userID, assignmentID, &req)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Tugas berhasil diubah", result)
}

// DeleteAssignment menangani DELETE /api/v1/teacher/assignments/:id.
func (h *TeacherHandler) DeleteAssignment(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	if err := h.teacherService.DeleteAssignment(userID, assignmentID); err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Tugas berhasil dihapus", nil)
}

// PublishAssignment menangani POST /api/v1/teacher/assignments/:id/publish.
func (h *TeacherHandler) PublishAssignment(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.PublishAssignment(userID, assignmentID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Tugas berhasil diterbitkan", result)
}

// CloseAssignment menangani POST /api/v1/teacher/assignments/:id/close.
func (h *TeacherHandler) CloseAssignment(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.CloseAssignment(userID, assignmentID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Tugas berhasil ditutup", result)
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

// writeTeacherError memetakan error BE-07 dan BE-08 ke respons HTTP.
func writeTeacherError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTeacherProfileNotFound):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrClassNotFound):
		response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
	case errors.Is(err, service.ErrTeacherNotInClass):
		response.Error(c, http.StatusForbidden, "Anda tidak mengajar kelas ini", "FORBIDDEN")

	// BE-08 errors
	case errors.Is(err, service.ErrAssignmentNotFound):
		response.Error(c, http.StatusNotFound, "Tugas tidak ditemukan", "ASSIGNMENT_NOT_FOUND")
	case errors.Is(err, service.ErrAssignmentForbidden):
		response.Error(c, http.StatusForbidden, "Tugas bukan milik anda", "FORBIDDEN")
	case errors.Is(err, service.ErrClassNotTaughtByYou):
		response.Error(c, http.StatusForbidden, err.Error(), "CLASS_NOT_TAUGHT_BY_YOU")
	case errors.Is(err, service.ErrAssignmentNotEditable):
		response.Error(c, http.StatusForbidden, err.Error(), "ASSIGNMENT_NOT_EDITABLE")
	case errors.Is(err, service.ErrInvalidQuestionType):
		response.Error(c, http.StatusBadRequest, err.Error(), "INVALID_QUESTION_TYPE")
	case errors.Is(err, service.ErrLanguageRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "LANGUAGE_REQUIRED")
	case errors.Is(err, service.ErrAnswerKeyRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "ANSWER_KEY_REQUIRED")
	case errors.Is(err, service.ErrInvalidWeight):
		response.Error(c, http.StatusBadRequest, err.Error(), "INVALID_WEIGHT")
	case errors.Is(err, service.ErrDuplicateOrderNo):
		response.Error(c, http.StatusBadRequest, err.Error(), "DUPLICATE_ORDER_NO")
	case errors.Is(err, service.ErrOrderNoNotSequential):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrPasteThresholdInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	// BE-09 errors
	case errors.Is(err, service.ErrAssignmentNotPublishable):
		response.Error(c, http.StatusBadRequest, err.Error(), "ASSIGNMENT_NOT_PUBLISHABLE")
	case errors.Is(err, service.ErrNoQuestions):
		response.Error(c, http.StatusBadRequest, err.Error(), "NO_QUESTIONS")
	case errors.Is(err, service.ErrDeadlineInPast):
		response.Error(c, http.StatusBadRequest, err.Error(), "DEADLINE_IN_PAST")
	case errors.Is(err, service.ErrAssignmentAlreadyPublished):
		response.Error(c, http.StatusBadRequest, err.Error(), "ASSIGNMENT_ALREADY_PUBLISHED")
	case errors.Is(err, service.ErrAssignmentAlreadyClosed):
		response.Error(c, http.StatusBadRequest, err.Error(), "ASSIGNMENT_ALREADY_CLOSED")

	// BE-15 errors
	case errors.Is(err, service.ErrSubmissionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "SUBMISSION_NOT_FOUND")
	case errors.Is(err, service.ErrTeacherSubmissionForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrInvalidSubmissionStatusFilter):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	// BE-16 errors
	case errors.Is(err, service.ErrTeacherAnswerNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "ANSWER_NOT_FOUND")
	case errors.Is(err, service.ErrReplayQuestionNotSupported):
		response.Error(c, http.StatusBadRequest, err.Error(), "REPLAY_UNAVAILABLE")

	// BE-22 error
	case errors.Is(err, service.ErrSimilarityQuestionInvalid):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	// BE-23 errors
	case errors.Is(err, service.ErrSummaryAnswerNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "ANSWER_NOT_FOUND")
	case errors.Is(err, service.ErrSummaryForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrSummaryQuestionNotSupported):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	// BE-24 errors
	case errors.Is(err, service.ErrReferenceQuestionNotFound):
		response.Error(c, http.StatusNotFound, "Soal tidak ditemukan", "QUESTION_NOT_FOUND")
	case errors.Is(err, service.ErrReferenceQuestionNotSupported):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrAIReferenceNotConfigured):
		response.Error(c, http.StatusBadRequest, err.Error(), "AI_NOT_CONFIGURED")

	// BE-26 errors
	case errors.Is(err, service.ErrExplanationAnswerNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "ANSWER_NOT_FOUND")
	case errors.Is(err, service.ErrExplanationForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), "FORBIDDEN")
	case errors.Is(err, service.ErrExplanationTypeNotSupported):
		response.Error(c, http.StatusBadRequest, err.Error(), "TYPE_NOT_SUPPORTED")
	case errors.Is(err, service.ErrExplanationContentEmpty):
		response.Error(c, http.StatusBadRequest, err.Error(), "CONTENT_EMPTY")

	// BE-27 errors
	case errors.Is(err, service.ErrMisconceptionQuestionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), "QUESTION_NOT_FOUND")
	case errors.Is(err, service.ErrMisconceptionTypeNotSupported):
		response.Error(c, http.StatusBadRequest, err.Error(), "TYPE_NOT_SUPPORTED")
	case errors.Is(err, service.ErrMisconceptionTooFewAnswers):
		response.Error(c, http.StatusConflict, err.Error(), "TOO_FEW_ANSWERS")

	// BE-25 errors: AI_NOT_CONFIGURED 400 (pengaturan belum lengkap),
	// sisanya kegagalan upstream AI → 502 Bad Gateway.
	case errors.Is(err, service.ErrAINotConfigured):
		response.Error(c, http.StatusBadRequest, "Koneksi AI belum lengkap: isi base URL, API key, dan 5 model di Pengaturan Sistem", "AI_NOT_CONFIGURED")
	case errors.Is(err, service.ErrAIAuthFailed):
		response.Error(c, http.StatusBadGateway, "API key ditolak penyedia AI", "AI_AUTH_FAILED")
	case errors.Is(err, service.ErrAITimeout):
		response.Error(c, http.StatusBadGateway, "Penyedia AI tidak menjawab dalam batas waktu. Coba lagi.", "AI_TIMEOUT")
	case errors.Is(err, service.ErrAIResponseInvalid):
		response.Error(c, http.StatusBadGateway, "Keluaran AI tidak bisa dibaca. Coba lagi.", "AI_RESPONSE_INVALID")
	case errors.Is(err, service.ErrAIUnavailable):
		response.Error(c, http.StatusBadGateway, "Server AI tidak bisa dihubungi", "AI_UNAVAILABLE")

	// BE-17 errors
	case errors.Is(err, service.ErrInvalidScore):
		response.Error(c, http.StatusBadRequest, err.Error(), "INVALID_SCORE")
	case errors.Is(err, service.ErrScoreExceedsWeight):
		response.Error(c, http.StatusBadRequest, err.Error(), "SCORE_EXCEEDS_WEIGHT")
	case errors.Is(err, service.ErrAnswerNotInSubmission):
		response.Error(c, http.StatusBadRequest, err.Error(), "ANSWER_NOT_IN_SUBMISSION")
	case errors.Is(err, service.ErrSubmissionNotSubmitted):
		response.Error(c, http.StatusConflict, err.Error(), "SUBMISSION_NOT_SUBMITTED")
	case errors.Is(err, service.ErrSubmissionAlreadyGraded):
		response.Error(c, http.StatusConflict, err.Error(), "SUBMISSION_ALREADY_GRADED")
	case errors.Is(err, service.ErrDuplicateAnswer):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrInvalidReplayCursor):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
	case errors.Is(err, service.ErrGradeAnswersRequired):
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")

	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}
