package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherMisconceptionHandler menangani BE-27: ringkasan miskonsepsi per soal.
type TeacherMisconceptionHandler struct {
	service service.TeacherMisconceptionService
}

func NewTeacherMisconceptionHandler(misconceptionService service.TeacherMisconceptionService) *TeacherMisconceptionHandler {
	return &TeacherMisconceptionHandler{service: misconceptionService}
}

// SummarizeMisconceptions menangani POST
// /api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary.
// Isi permintaan kosong; jawaban siswa dikirim anonim dan hasil tidak disimpan.
func (h *TeacherMisconceptionHandler) SummarizeMisconceptions(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	questionID, err := strconv.ParseInt(c.Param("questionId"), 10, 64)
	if err != nil || questionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID soal tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.SummarizeMisconceptions(userID, assignmentID, questionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Ringkasan miskonsepsi berhasil dibuat", result)
}
