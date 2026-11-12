package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherSimilarityHandler menangani BE-22.
type TeacherSimilarityHandler struct {
	service service.TeacherSimilarityService
}

func NewTeacherSimilarityHandler(similarityService service.TeacherSimilarityService) *TeacherSimilarityHandler {
	return &TeacherSimilarityHandler{service: similarityService}
}

// ListSimilarities menangani GET /api/v1/teacher/assignments/:id/similarities.
func (h *TeacherSimilarityHandler) ListSimilarities(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	var questionID *int64
	if rawQuestionID, exists := c.GetQuery("question_id"); exists {
		parsed, err := strconv.ParseInt(rawQuestionID, 10, 64)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "question_id tidak valid", "VALIDATION_ERROR")
			return
		}
		questionID = &parsed
	}

	page := 0
	if rawPage, exists := c.GetQuery("page"); exists {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "page tidak valid", "VALIDATION_ERROR")
			return
		}
		page = parsed
	}

	limit := 0
	if rawLimit, exists := c.GetQuery("limit"); exists {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Error(c, http.StatusBadRequest, "limit harus antara 1 dan 100", "VALIDATION_ERROR")
			return
		}
		limit = parsed
	}

	result, err := h.service.ListAssignmentSimilarities(userID, assignmentID, questionID, page, limit)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Daftar kemiripan jawaban berhasil diambil", result)
}
