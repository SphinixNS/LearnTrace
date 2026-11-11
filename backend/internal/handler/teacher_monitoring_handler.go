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

// GetSubmissionReplay menangani GET /api/v1/teacher/submissions/:id/replay.
func (h *TeacherHandler) GetSubmissionReplay(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	var answerID *int64
	if rawAnswerID, exists := c.GetQuery("answer_id"); exists {
		parsedAnswerID, err := strconv.ParseInt(rawAnswerID, 10, 64)
		if err != nil || parsedAnswerID < 1 {
			response.Error(c, http.StatusBadRequest, "ID jawaban tidak valid", "VALIDATION_ERROR")
			return
		}
		answerID = &parsedAnswerID
	}

	afterSeq := 0
	if rawAfterSeq, exists := c.GetQuery("after_seq"); exists {
		parsedAfterSeq, err := strconv.Atoi(rawAfterSeq)
		if err != nil || parsedAfterSeq < 0 {
			response.Error(c, http.StatusBadRequest, "after_seq tidak valid", "VALIDATION_ERROR")
			return
		}
		afterSeq = parsedAfterSeq
	}

	limit := 0
	if rawLimit, exists := c.GetQuery("limit"); exists {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 1 {
			response.Error(c, http.StatusBadRequest, "limit tidak valid", "VALIDATION_ERROR")
			return
		}
		limit = parsedLimit
	}

	result, err := h.teacherService.GetSubmissionReplay(userID, submissionID, answerID, afterSeq, limit)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Data replay pengerjaan berhasil diambil", result)
}

// GetSubmissionTimeline menangani GET /api/v1/teacher/submissions/:id/timeline.
func (h *TeacherHandler) GetSubmissionTimeline(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	submissionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || submissionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID pengerjaan tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.teacherService.GetSubmissionTimeline(userID, submissionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Linimasa pengerjaan berhasil diambil", result)
}
