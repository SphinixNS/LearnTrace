package handler

import (
	"errors"
	"net/http"
	"strconv"

	"backend/internal/audit"
	"backend/internal/importer"
	"backend/internal/response"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminImportHandler menangani impor CSV akun dan keanggotaan kelas (BE-21).
type AdminImportHandler struct {
	importService service.AdminImportService
	auditWriter   audit.Writer
}

// NewAdminImportHandler membuat instance baru AdminImportHandler.
func NewAdminImportHandler(importService service.AdminImportService, auditWriters ...audit.Writer) *AdminImportHandler {
	handler := &AdminImportHandler{importService: importService}
	if len(auditWriters) > 0 {
		handler.auditWriter = auditWriters[0]
	}
	return handler
}

// ImportUsers menangani POST /api/v1/admin/users/import.
func (h *AdminImportHandler) ImportUsers(c *gin.Context) {
	file, ok := openImportFile(c)
	if !ok {
		return
	}
	defer file.Close()

	result, err := h.importService.ImportUsers(file)
	if err != nil {
		writeImportError(c, err)
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionUsersImported, audit.TargetUser, nil, map[string]any{
		"created": result.CreatedCount,
		"failed":  len(result.FailedRows),
	})
	response.Success(c, http.StatusOK, "Impor akun selesai", result)
}

// ImportStudents menangani POST /api/v1/admin/classes/:id/students/import.
func (h *AdminImportHandler) ImportStudents(c *gin.Context) {
	classID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || classID < 1 {
		response.Error(c, http.StatusBadRequest, "ID kelas tidak valid", "VALIDATION_ERROR")
		return
	}

	file, ok := openImportFile(c)
	if !ok {
		return
	}
	defer file.Close()

	result, err := h.importService.ImportClassStudents(classID, file)
	if err != nil {
		writeImportError(c, err)
		return
	}

	recordAudit(c, h.auditWriter, audit.ActionMembershipImported, audit.TargetClass, &classID, map[string]any{
		"created": result.AddedCount,
		"failed":  len(result.FailedRows),
	})
	response.Success(c, http.StatusOK, "Impor keanggotaan kelas selesai", result)
}

// openImportFile mengambil berkas dari field "file" dan memastikan ukurannya
// tidak melebihi batas. Kesalahan sudah ditulis ke respons.
func openImportFile(c *gin.Context) (multipartFile, bool) {
	header, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Berkas CSV wajib diunggah pada field file", "FILE_MISSING")
		return nil, false
	}
	if header.Size > importer.MaxFileSize {
		response.Error(c, http.StatusBadRequest, "Ukuran berkas maksimal 2 MB", "FILE_TOO_LARGE")
		return nil, false
	}

	file, err := header.Open()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Berkas CSV tidak dapat dibaca", "INTERNAL_SERVER_ERROR")
		return nil, false
	}
	return file, true
}

// multipartFile adalah bagian kecil dari multipart.File yang dipakai di sini.
// Interface lokal membuat helper mudah diuji dan tidak bergantung pada tipe
// konkret multipart.FileHeader.
type multipartFile interface {
	Read([]byte) (int, error)
	Close() error
}

func writeImportError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, importer.ErrFileEmpty):
		response.Error(c, http.StatusBadRequest, "Berkas kosong atau hanya berisi header", "EMPTY_FILE")
	case errors.Is(err, importer.ErrHeaderInvalid):
		response.Error(c, http.StatusBadRequest, "Header kolom CSV tidak cocok", "HEADER_INVALID")
	case errors.Is(err, importer.ErrFileInvalid):
		response.Error(c, http.StatusBadRequest, "Berkas CSV tidak dapat dibaca; periksa header, tanda kutip, dan pemisah koma", "HEADER_INVALID")
	case errors.Is(err, importer.ErrTooManyRows):
		response.Error(c, http.StatusBadRequest, "Jumlah baris data maksimal 500", "ROWS_TOO_MANY")
	case errors.Is(err, importer.ErrFileTooLarge):
		response.Error(c, http.StatusBadRequest, "Ukuran berkas maksimal 2 MB", "FILE_TOO_LARGE")
	case errors.Is(err, service.ErrClassNotFound):
		response.Error(c, http.StatusNotFound, "Kelas tidak ditemukan", "CLASS_NOT_FOUND")
	default:
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", "INTERNAL_SERVER_ERROR")
	}
}
