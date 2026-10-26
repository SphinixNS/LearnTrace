package handler

import (
	"backend/internal/response"
	"backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SubjectHandler struct {
	subjectService service.SubjectService
}

func NewSubjectHandler(subjectService service.SubjectService) *SubjectHandler {
	return &SubjectHandler{subjectService: subjectService}
}

func (h *SubjectHandler) GetAll(c *gin.Context) {
	subjects, err := h.subjectService.GetAllSubjects()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil daftar mapel", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Daftar mapel berhasil diambil", subjects)
}

func (h *SubjectHandler) Create(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}

	subject, err := h.subjectService.CreateSubject(req.Name)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat mapel", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Mapel berhasil dibuat", subject)
}

func (h *SubjectHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}

	subject, err := h.subjectService.UpdateSubject(id, req.Name)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal memperbarui mapel", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mapel berhasil diperbarui", subject)
}

func (h *SubjectHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	if err := h.subjectService.DeleteSubject(id); err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal menghapus mapel", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Mapel berhasil dihapus", nil)
}
