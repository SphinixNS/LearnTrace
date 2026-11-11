package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"backend/internal/dto"
	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// GradeSubmission menangani PUT /api/v1/teacher/submissions/:id/grade.
func (h *TeacherHandler) GradeSubmission(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	var request dto.GradeSubmissionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		// Nilai yang bukan angka tetap dilaporkan sebagai INVALID_SCORE agar
		// frontend bisa menandai field nilai, bukan sebagai body rusak.
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && strings.Contains(typeErr.Field, "score") {
			response.Error(c, http.StatusBadRequest, "Nilai harus berupa angka", "INVALID_SCORE")
			return
		}
		response.Error(c, http.StatusBadRequest, "Body penilaian tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.GradeSubmission(userID, submissionID, request)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Penilaian berhasil disimpan", result)
}

// AutoGradeSubmission menangani POST /api/v1/teacher/submissions/:id/auto-grade.
func (h *TeacherHandler) AutoGradeSubmission(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.AutoGradeSubmission(userID, submissionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Penilaian otomatis berhasil dijalankan", result)
}
