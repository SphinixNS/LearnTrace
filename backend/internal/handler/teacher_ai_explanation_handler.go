package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherAIExplanationHandler menangani BE-26: penjelas kode jawaban siswa.
type TeacherAIExplanationHandler struct {
	service service.TeacherAIExplanationService
}

func NewTeacherAIExplanationHandler(explanationService service.TeacherAIExplanationService) *TeacherAIExplanationHandler {
	return &TeacherAIExplanationHandler{service: explanationService}
}

// ExplainAnswer menangani POST /api/v1/teacher/answers/:answerId/ai-explanation.
// Isi permintaan kosong. Kode hanya dibaca, tidak pernah dijalankan; hasil
// tidak disimpan.
func (h *TeacherAIExplanationHandler) ExplainAnswer(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	answerID, err := strconv.ParseInt(c.Param("answerId"), 10, 64)
	if err != nil || answerID < 1 {
		response.Error(c, http.StatusBadRequest, "ID jawaban tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.ExplainAnswer(userID, answerID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Penjelasan kode AI berhasil dibuat", result)
}
