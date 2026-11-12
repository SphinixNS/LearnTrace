package handler

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/audit"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminSubjectHandler menangani request HTTP untuk kelola mapel dan penautan guru oleh admin (BE-04).
type AdminSubjectHandler struct {
	adminSubjectService service.AdminSubjectService
	auditWriter         audit.Writer
}

// NewAdminSubjectHandler membuat instance baru AdminSubjectHandler. Penulis
// audit bersifat opsional supaya pemanggil lama tetap kompatibel.
func NewAdminSubjectHandler(adminSubjectService service.AdminSubjectService, auditWriters ...audit.Writer) *AdminSubjectHandler {
	handler := &AdminSubjectHandler{adminSubjectService: adminSubjectService}
	if len(auditWriters) > 0 {
		handler.auditWriter = auditWriters[0]
	}
	return handler
}

// ListSubjects menangani GET /api/v1/admin/subjects.
// Parameter opsional: search, page, limit.
func (h *AdminSubjectHandler) ListSubjects(c *gin.Context) {
	var page, limit int
	if pageStr := c.Query("page"); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			response.Error(c, http.StatusBadRequest, "Parameter page harus berupa angka positif", "VALIDATION_ERROR")
			return
		}
		page = p
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l < 1 {
			response.Error(c, http.StatusBadRequest, "Parameter limit harus berupa angka positif", "VALIDATION_ERROR")
			return
		}
		limit = l
	}

	query := service.ListSubjectsQuery{
		Search: c.Query("search"),
		Page:   page,
		Limit:  limit,
	}

	result, err := h.adminSubjectService.ListSubjects(query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Daftar mata pelajaran berhasil diambil", result)
}

// CreateSubject menangani POST /api/v1/admin/subjects.
func (h *AdminSubjectHandler) CreateSubject(c *gin.Context) {
	var req service.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format JSON tidak valid atau nama mata pelajaran kosong", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminSubjectService.CreateSubject(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSubjectNameRequired), errors.Is(err, service.ErrSubjectNameTooLong):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		case errors.Is(err, service.ErrSubjectNameAlreadyUsed):
			response.Error(c, http.StatusConflict, err.Error(), "SUBJECT_NAME_ALREADY_USED")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionSubjectCreated, audit.TargetSubject, &result.ID, map[string]any{
		"name": result.Name,
	})
	response.Success(c, http.StatusCreated, "Mata pelajaran berhasil dibuat", result)
}

// GetSubjectByID menangani GET /api/v1/admin/subjects/:id.
func (h *AdminSubjectHandler) GetSubjectByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "ID mata pelajaran tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminSubjectService.GetSubjectByID(id)
	if err != nil {
		if errors.Is(err, service.ErrSubjectNotFound) {
			response.Error(c, http.StatusNotFound, err.Error(), "SUBJECT_NOT_FOUND")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Detail mata pelajaran berhasil diambil", result)
}

// UpdateSubject menangani PUT /api/v1/admin/subjects/:id.
func (h *AdminSubjectHandler) UpdateSubject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "ID mata pelajaran tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.UpdateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminSubjectService.UpdateSubject(id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSubjectNameRequired), errors.Is(err, service.ErrSubjectNameTooLong):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		case errors.Is(err, service.ErrSubjectNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "SUBJECT_NOT_FOUND")
		case errors.Is(err, service.ErrSubjectNameAlreadyUsed):
			response.Error(c, http.StatusConflict, err.Error(), "SUBJECT_NAME_ALREADY_USED")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionSubjectUpdated, audit.TargetSubject, &result.ID, map[string]any{
		"name": result.Name,
	})
	response.Success(c, http.StatusOK, "Mata pelajaran berhasil diubah", result)
}

// DeleteSubject menangani DELETE /api/v1/admin/subjects/:id.
func (h *AdminSubjectHandler) DeleteSubject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "ID mata pelajaran tidak valid", "VALIDATION_ERROR")
		return
	}

	err = h.adminSubjectService.DeleteSubject(id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrSubjectNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "SUBJECT_NOT_FOUND")
		case errors.Is(err, service.ErrSubjectInUse):
			response.Error(c, http.StatusConflict, err.Error(), "SUBJECT_IN_USE")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionSubjectDeleted, audit.TargetSubject, &id, nil)
	response.Success(c, http.StatusOK, "Mata pelajaran berhasil dihapus", nil)
}

// TeacherOptions menangani GET /api/v1/admin/teachers/options.
func (h *AdminSubjectHandler) TeacherOptions(c *gin.Context) {
	result, err := h.adminSubjectService.GetTeacherOptions()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Pilihan guru berhasil diambil", result)
}

// ListClassSubjects menangani GET /api/v1/admin/class-subjects.
// Parameter opsional: class_id, page, limit.
func (h *AdminSubjectHandler) ListClassSubjects(c *gin.Context) {
	var classID int64
	if classIDStr := c.Query("class_id"); classIDStr != "" {
		cid, err := strconv.ParseInt(classIDStr, 10, 64)
		if err != nil || cid < 1 {
			response.Error(c, http.StatusBadRequest, "Parameter class_id harus berupa angka positif", "VALIDATION_ERROR")
			return
		}
		classID = cid
	}

	var page, limit int
	if pageStr := c.Query("page"); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			response.Error(c, http.StatusBadRequest, "Parameter page harus berupa angka positif", "VALIDATION_ERROR")
			return
		}
		page = p
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l < 1 {
			response.Error(c, http.StatusBadRequest, "Parameter limit harus berupa angka positif", "VALIDATION_ERROR")
			return
		}
		limit = l
	}

	query := service.ListClassSubjectsQuery{
		ClassID: classID,
		Page:    page,
		Limit:   limit,
	}

	result, err := h.adminSubjectService.ListClassSubjects(query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}

	response.Success(c, http.StatusOK, "Daftar penautan mata pelajaran ke kelas berhasil diambil", result)
}

// CreateClassSubject menangani POST /api/v1/admin/class-subjects.
func (h *AdminSubjectHandler) CreateClassSubject(c *gin.Context) {
	var req service.CreateClassSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminSubjectService.CreateClassSubject(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrClassIDRequired), errors.Is(err, service.ErrSubjectIDRequired), errors.Is(err, service.ErrTeacherIDRequired):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		case errors.Is(err, service.ErrTeacherSubjectMismatch):
			response.Error(c, http.StatusBadRequest, err.Error(), "TEACHER_SUBJECT_MISMATCH")
		case errors.Is(err, service.ErrClassNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "CLASS_NOT_FOUND")
		case errors.Is(err, service.ErrSubjectNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "SUBJECT_NOT_FOUND")
		case errors.Is(err, service.ErrTeacherNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "TEACHER_NOT_FOUND")
		case errors.Is(err, service.ErrClassSubjectAlreadyExists):
			response.Error(c, http.StatusConflict, err.Error(), "CLASS_SUBJECT_ALREADY_EXISTS")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionLinkCreated, audit.TargetClassSubject, &result.ID, map[string]any{
		"class_id":   result.ClassID,
		"subject_id": result.SubjectID,
		"teacher_id": result.TeacherID,
	})
	response.Success(c, http.StatusCreated, "Penautan mata pelajaran ke kelas berhasil dibuat", result)
}

// DeleteClassSubject menangani DELETE /api/v1/admin/class-subjects/:id.
func (h *AdminSubjectHandler) DeleteClassSubject(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "ID penautan tidak valid", "VALIDATION_ERROR")
		return
	}

	err = h.adminSubjectService.DeleteClassSubject(id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrClassSubjectNotFound):
			response.Error(c, http.StatusNotFound, err.Error(), "CLASS_SUBJECT_NOT_FOUND")
		case errors.Is(err, service.ErrClassSubjectInUse):
			response.Error(c, http.StatusConflict, err.Error(), "CLASS_SUBJECT_IN_USE")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionLinkRemoved, audit.TargetClassSubject, &id, nil)
	response.Success(c, http.StatusOK, "Penautan mata pelajaran ke kelas berhasil dihapus", nil)
}
