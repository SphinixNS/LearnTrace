package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// ListAssignmentSubmissions menangani GET /api/v1/teacher/assignments/:id/submissions.
func (h *TeacherHandler) ListAssignmentSubmissions(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	var statusFilter *string
	if status := c.Query("status"); status != "" {
		statusFilter = &status
	}
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	result, err := h.teacherService.ListAssignmentSubmissions(userID, assignmentID, statusFilter, search, page, limit)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Daftar pengerjaan berhasil diambil", result)
}

// GetSubmissionDetail menangani GET /api/v1/teacher/submissions/:id.
func (h *TeacherHandler) GetSubmissionDetail(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.GetSubmissionDetail(userID, submissionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Detail pengerjaan berhasil diambil", result)
}
