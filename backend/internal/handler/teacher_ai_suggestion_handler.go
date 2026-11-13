package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherAISuggestionHandler menangani BE-25: saran nilai dan feedback AI.
type TeacherAISuggestionHandler struct {
	service service.TeacherAISuggestionService
}

func NewTeacherAISuggestionHandler(suggestionService service.TeacherAISuggestionService) *TeacherAISuggestionHandler {
	return &TeacherAISuggestionHandler{service: suggestionService}
}

// SuggestGrades menangani POST /api/v1/teacher/submissions/:id/ai-suggestion.
// Isi permintaan kosong. Hasil tidak pernah disimpan — menyimpan nilai tetap
// lewat form penilaian BE-17.
func (h *TeacherAISuggestionHandler) SuggestGrades(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.SuggestGrades(userID, submissionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Saran nilai AI berhasil dibuat", result)
}
