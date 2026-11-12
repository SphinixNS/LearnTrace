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

type AdminClassHandler struct {
	adminClassService service.AdminClassService
	auditWriter       audit.Writer
}

func NewAdminClassHandler(adminClassService service.AdminClassService, auditWriters ...audit.Writer) *AdminClassHandler {
	handler := &AdminClassHandler{adminClassService: adminClassService}
	if len(auditWriters) > 0 {
		handler.auditWriter = auditWriters[0]
	}
	return handler
}

func (h *AdminClassHandler) List(c *gin.Context) {
	query, err := parseListClassesQuery(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	result, err := h.adminClassService.ListClasses(query)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}
	response.Success(c, http.StatusOK, "Daftar kelas berhasil diambil", result)
}

func (h *AdminClassHandler) Create(c *gin.Context) {
	var req service.CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: isi name dengan nama kelas", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminClassService.CreateClass(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrClassNameAlreadyUsed):
			response.Error(c, http.StatusConflict, err.Error(), "CLASS_NAME_ALREADY_USED")
		case errors.Is(err, service.ErrClassNameRequired), errors.Is(err, service.ErrClassNameTooLong):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}
	recordAudit(c, h.auditWriter, audit.ActionClassCreated, audit.TargetClass, &result.ID, map[string]any{
		"name": result.Name,
	})
	response.Success(c, http.StatusCreated, "Kelas berhasil dibuat", result)
}

func (h *AdminClassHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminClassService.GetClassByID(id)
	if err != nil {
		if errors.Is(err, service.ErrClassNotFound) {
			response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		return
	}
	response.Success(c, http.StatusOK, "Detail kelas berhasil diambil", result)
}

func (h *AdminClassHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.UpdateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: isi name dengan nama kelas", "VALIDATION_ERROR")
		return
	}

	result, err := h.adminClassService.UpdateClass(id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrClassNotFound):
			response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
		case errors.Is(err, service.ErrClassNameAlreadyUsed):
			response.Error(c, http.StatusConflict, err.Error(), "CLASS_NAME_ALREADY_USED")
		case errors.Is(err, service.ErrClassNameRequired), errors.Is(err, service.ErrClassNameTooLong):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}
	recordAudit(c, h.auditWriter, audit.ActionClassUpdated, audit.TargetClass, &result.ID, map[string]any{
		"name": result.Name,
	})
	response.Success(c, http.StatusOK, "Kelas berhasil diperbarui", result)
}

func (h *AdminClassHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	if err := h.adminClassService.DeleteClass(id); err != nil {
		switch {
		case errors.Is(err, service.ErrClassNotFound):
			response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
		case errors.Is(err, service.ErrClassNotEmpty):
			response.Error(c, http.StatusConflict, "Kelas tidak dapat dihapus karena masih memiliki siswa atau tugas", "CLASS_NOT_EMPTY")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}
	recordAudit(c, h.auditWriter, audit.ActionClassDeleted, audit.TargetClass, &id, nil)
	response.Success(c, http.StatusOK, "Kelas berhasil dihapus", nil)
}

func (h *AdminClassHandler) AddStudent(c *gin.Context) {
	classID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || classID < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	var req service.AddClassStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format permintaan tidak valid: isi student_id dan move dengan benar", "VALIDATION_ERROR")
		return
	}

	if err := h.adminClassService.AddStudentToClass(classID, req); err != nil {
		switch {
		case errors.Is(err, service.ErrClassNotFound):
			response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
		case errors.Is(err, service.ErrStudentNotFound):
			response.Error(c, http.StatusNotFound, "Siswa tidak ditemukan", "STUDENT_NOT_FOUND")
		case errors.Is(err, service.ErrStudentAlreadyInClass):
			response.Error(c, http.StatusConflict, "Siswa sudah terdaftar di kelas ini", "STUDENT_ALREADY_IN_THIS_CLASS")
		case errors.Is(err, service.ErrStudentHasClass):
			response.Error(c, http.StatusConflict, err.Error(), "STUDENT_ALREADY_HAS_CLASS")
		case errors.Is(err, service.ErrStudentIDRequired):
			response.Error(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionStudentAdded, audit.TargetClass, &classID, map[string]any{
		"student_id": req.StudentID,
	})
	response.Success(c, http.StatusOK, "Siswa berhasil dimasukkan ke kelas", gin.H{
		"class_id":   classID,
		"student_id": req.StudentID,
	})
}

func (h *AdminClassHandler) RemoveStudent(c *gin.Context) {
	classID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || classID < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}
	studentID, err := strconv.ParseInt(c.Param("studentId"), 10, 64)
	if err != nil || studentID < 1 {
		response.Error(c, http.StatusBadRequest, "ID siswa tidak valid", "VALIDATION_ERROR")
		return
	}

	if err := h.adminClassService.RemoveStudentFromClass(classID, studentID); err != nil {
		switch {
		case errors.Is(err, service.ErrClassNotFound):
			response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
		case errors.Is(err, service.ErrStudentNotFound):
			response.Error(c, http.StatusNotFound, "Siswa tidak ditemukan", "STUDENT_NOT_FOUND")
		case errors.Is(err, service.ErrStudentNotInClass):
			response.Error(c, http.StatusNotFound, "Siswa tidak terdaftar di kelas ini", "STUDENT_NOT_IN_THIS_CLASS")
		default:
			response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
		}
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionStudentRemoved, audit.TargetClass, &classID, map[string]any{
		"student_id": studentID,
	})
	response.Success(c, http.StatusOK, "Siswa berhasil dikeluarkan dari kelas", gin.H{
		"class_id":   classID,
		"student_id": studentID,
	})
}

func parseListClassesQuery(c *gin.Context) (service.ListClassesQuery, error) {
	query := service.ListClassesQuery{
		Search: c.Query("search"),
		Page:   1,
		Limit:  10,
	}
	if raw := c.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("parameter page harus berupa angka")
		}
		query.Page = page
	}
	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return query, errors.New("parameter limit harus berupa angka")
		}
		query.Limit = limit
	}
	return query, nil
}
