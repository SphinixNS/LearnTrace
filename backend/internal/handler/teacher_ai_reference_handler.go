package handler

import (
	"net/http"
	"strconv"

	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherAIReferenceHandler menangani BE-24: referensi jawaban AI per soal.
type TeacherAIReferenceHandler struct {
	service service.TeacherAIReferenceService
}

func NewTeacherAIReferenceHandler(referenceService service.TeacherAIReferenceService) *TeacherAIReferenceHandler {
	return &TeacherAIReferenceHandler{service: referenceService}
}

// ListReferences menangani GET /api/v1/teacher/assignments/:id/ai-references.
// Parameter query question_id opsional menyaring satu soal. Saat referensi AI
// tidak diaktifkan, respons tetap sukses dengan daftar kosong dan info.
func (h *TeacherAIReferenceHandler) ListReferences(c *gin.Context) {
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
	if raw := c.Query("question_id"); raw != "" {
		parsed, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || parsed < 1 {
			response.Error(c, http.StatusBadRequest, "ID soal tidak valid", "VALIDATION_ERROR")
			return
		}
		questionID = &parsed
	}

	result, err := h.service.ListAssignmentReferences(userID, assignmentID, questionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Daftar referensi AI berhasil diambil", result)
}

// RegenerateQuestion menangani POST /api/v1/teacher/questions/:questionId/ai-references
// (opsional BE-24 no. 8): menimpa referensi satu soal.
func (h *TeacherAIReferenceHandler) RegenerateQuestion(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	questionID, err := strconv.ParseInt(c.Param("questionId"), 10, 64)
	if err != nil || questionID < 1 {
		response.Error(c, http.StatusBadRequest, "ID soal tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.service.RegenerateQuestionReferences(userID, questionID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Referensi AI berhasil dibuat ulang", result)
}
