package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherSummaryHandler menangani BE-23: ringkasan proses per jawaban.
type TeacherSummaryHandler struct {
	service service.TeacherSummaryService
}

func NewTeacherSummaryHandler(summaryService service.TeacherSummaryService) *TeacherSummaryHandler {
	return &TeacherSummaryHandler{service: summaryService}
}

// CreateSummary menangani POST /api/v1/teacher/answers/:answerId/summary.
// AI_TIMEOUT dan kegagalan AI lain otomatis jatuh ke ringkasan templat, jadi
// tidak ada kode kegagalan AI di respons.
func (h *TeacherSummaryHandler) CreateSummary(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	answerID, err := strconv.ParseInt(c.Param("answerId"), 10, 64)
	if err != nil || answerID < 1 {
		response.Error(c, http.StatusBadRequest, "ID jawaban tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.GenerateAnswerSummary(userID, answerID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Ringkasan proses berhasil dibuat", result)
}

// GetSummary menangani GET /api/v1/teacher/answers/:answerId/summary.
// Bila belum pernah dibuat, respons tetap sukses dengan data null.
func (h *TeacherSummaryHandler) GetSummary(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	answerID, err := strconv.ParseInt(c.Param("answerId"), 10, 64)
	if err != nil || answerID < 1 {
		response.Error(c, http.StatusBadRequest, "ID jawaban tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.GetAnswerSummary(userID, answerID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	if result == nil {
		response.Success(c, http.StatusOK, "Ringkasan proses belum dibuat", nil)
		return
	}

	response.Success(c, http.StatusOK, "Ringkasan proses berhasil diambil", result)
}
