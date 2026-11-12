package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/audit"
	"backend/internal/handler"
	"backend/internal/importer"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type mockAdminImportService struct {
	usersResult  *service.ImportUsersResult
	usersErr     error
	classResult  *service.ImportClassStudentsResult
	classErr     error
	lastClassID  int64
	lastUsersCSV string
	lastClassCSV string
}

func (m *mockAdminImportService) ImportUsers(reader io.Reader) (*service.ImportUsersResult, error) {
	data, _ := io.ReadAll(reader)
	m.lastUsersCSV = string(data)
	if m.usersErr != nil {
		return nil, m.usersErr
	}
	return m.usersResult, nil
}

func (m *mockAdminImportService) ImportClassStudents(classID int64, reader io.Reader) (*service.ImportClassStudentsResult, error) {
	data, _ := io.ReadAll(reader)
	m.lastClassID = classID
	m.lastClassCSV = string(data)
	if m.classErr != nil {
		return nil, m.classErr
	}
	return m.classResult, nil
}

type failingAuditWriter struct {
	calls int
}

func (w *failingAuditWriter) Write(audit.Entry) error {
	w.calls++
	return errors.New("audit database down")
}

func setupImportHandlerTest(svc service.AdminImportService, writer audit.Writer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewAdminImportHandler(svc, writer)
	r := gin.New()
	r.POST("/api/v1/admin/users/import", h.ImportUsers)
	r.POST("/api/v1/admin/classes/:id/students/import", h.ImportStudents)
	return r
}

func importRequest(t *testing.T, url, content string, withFile bool) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if withFile {
		part, err := form.CreateFormFile("file", "import.csv")
		if err != nil {
			t.Fatalf("gagal membuat form file: %v", err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatalf("gagal menulis isi file: %v", err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatalf("gagal menutup form: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func TestAdminImportHandler_UsersImportSucceedsWhenAuditFails(t *testing.T) {
	svc := &mockAdminImportService{usersResult: &service.ImportUsersResult{
		CreatedCount:       2,
		FailedRows:         []service.ImportFailedRow{{Row: 3, Email: "x", Reason: service.ReasonEmailInvalid}},
		TemporaryPasswords: []service.ImportTemporaryPassword{},
	}}
	writer := &failingAuditWriter{}
	r := setupImportHandlerTest(svc, writer)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, importRequest(t, "/api/v1/admin/users/import", "name,email,role,class,subject\n", true))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin 200. Body: %s", w.Code, w.Body.String())
	}
	if writer.calls != 1 {
		t.Errorf("penulis audit dipanggil %d kali, ingin 1", writer.calls)
	}

	var resp struct {
		Success bool                      `json:"success"`
		Data    service.ImportUsersResult `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("gagal unmarshal respons: %v", err)
	}
	if !resp.Success || resp.Data.CreatedCount != 2 {
		t.Errorf("respons tidak sesuai: %+v", resp)
	}
}

func TestAdminImportHandler_UsersImportMissingFile(t *testing.T) {
	r := setupImportHandlerTest(&mockAdminImportService{}, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, importRequest(t, "/api/v1/admin/users/import", "", false))

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "FILE_MISSING")
}

func TestAdminImportHandler_UsersImportHeaderInvalid(t *testing.T) {
	svc := &mockAdminImportService{usersErr: importer.ErrHeaderInvalid}
	r := setupImportHandlerTest(svc, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, importRequest(t, "/api/v1/admin/users/import", "nama\nAni\n", true))

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "HEADER_INVALID")
}

func TestAdminImportHandler_ClassStudentsImportSuccess(t *testing.T) {
	svc := &mockAdminImportService{classResult: &service.ImportClassStudentsResult{
		AddedCount: 1,
		FailedRows: []service.ImportFailedRow{},
	}}
	r := setupImportHandlerTest(svc, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, importRequest(t, "/api/v1/admin/classes/7/students/import", "email\nani@example.com\n", true))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin 200. Body: %s", w.Code, w.Body.String())
	}
	if svc.lastClassID != 7 {
		t.Errorf("class_id = %d, ingin 7", svc.lastClassID)
	}
	if svc.lastClassCSV != "email\nani@example.com\n" {
		t.Errorf("isi CSV tidak diteruskan dengan benar: %q", svc.lastClassCSV)
	}
}

func TestAdminImportHandler_ClassStudentsClassNotFound(t *testing.T) {
	svc := &mockAdminImportService{classErr: service.ErrClassNotFound}
	r := setupImportHandlerTest(svc, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, importRequest(t, "/api/v1/admin/classes/99/students/import", "email\nani@example.com\n", true))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, ingin 404", w.Code)
	}
	assertErrorCode(t, w.Body.Bytes(), "CLASS_NOT_FOUND")
}

func assertErrorCode(t *testing.T, body []byte, want string) {
	t.Helper()
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("gagal unmarshal respons error: %v", err)
	}
	if resp.Error != want {
		t.Errorf("kode error = %q, ingin %q. Body: %s", resp.Error, want, body)
	}
}
