package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"backend/internal/response"

	"github.com/gin-gonic/gin"
)

// ExportAssignmentGrades menangani GET /api/v1/teacher/assignments/:id/export.csv.
// Respons berupa berkas CSV (bukan JSON) dengan UTF-8 BOM agar terbaca di Excel.
func (h *TeacherHandler) ExportAssignmentGrades(c *gin.Context) {
	userID, ok := currentTeacherUserID(c)
	if !ok {
		return
	}

	assignmentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || assignmentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID tugas tidak valid", "VALIDATION_ERROR")
		return
	}

	data, err := h.teacherService.ExportAssignmentGrades(userID, assignmentID)
	if err != nil {
		writeTeacherError(c, err)
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="nilai-tugas-%d.csv"`, assignmentID))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}
