package router

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/model"
	"backend/internal/seeder"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	migrateconfig "github.com/laijunbin/go-migrate/config"
	migrateinterfaces "github.com/laijunbin/go-migrate/pkg/interfaces"
	"gorm.io/gorm"
)

// Test alur inti (BE-18) memastikan seluruh alur utama tidak rusak:
// 1. Admin membuat kelas, mapel, guru, dan siswa.
// 2. Guru membuat tugas 4 soal dan menerbitkannya.
// 3. Siswa mulai dengan persetujuan, menyimpan jawaban, mengirim aktivitas,
//    lalu mengumpulkan.
// 4. Guru membuka monitoring, melihat metrik, menilai, dan mengekspor CSV.
// 5. Siswa melihat nilai dan feedback.
//
// Test memakai database uji terpisah yang dibuat khusus untuk test ini, bukan
// database demo. Jalankan dengan:
//
//	TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./internal/router
//
// Tanpa TEST_MYSQL_DSN test dilewati supaya `go test ./...` tetap jalan.
func TestCoreFlow_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newCoreFlowDB(t)

	// Database uji terpisah tetap butuh akun admin sebagai pintu masuk, jadi
	// seeder demo dijalankan di sini. Dijalankan dua kali sekaligus untuk
	// memastikan seeder aman diulang tanpa membuat data dobel.
	if err := seeder.Run(db); err != nil {
		t.Fatalf("seed pertama gagal: %v", err)
	}
	if err := seeder.Run(db); err != nil {
		t.Fatalf("seed kedua gagal: %v", err)
	}
	var classCount, questionCount, submissionCount int64
	db.Model(&model.Class{}).Count(&classCount)
	db.Model(&model.Question{}).Count(&questionCount)
	db.Model(&model.Submission{}).Count(&submissionCount)
	if classCount != 2 || questionCount != 4 || submissionCount != 2 {
		t.Fatalf("seeder tidak idempotent: kelas=%d soal=%d pengerjaan=%d", classCount, questionCount, submissionCount)
	}

	cfg := &config.Config{JWTSecret: "core-flow-secret", AllowedOrigins: "http://localhost:5173"}
	r := New(cfg, db)

	type apiResponse struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
		Error   json.RawMessage `json:"error"`
	}

	call := func(desc, method, path, token string, body any, wantStatus int) apiResponse {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("%s: gagal membuat body: %v", desc, err)
			}
			reader = bytes.NewReader(raw)
		}
		req := httptest.NewRequest(method, path, reader)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("%s: HTTP %d (ingin %d): %s", desc, rec.Code, wantStatus, rec.Body.String())
		}
		var res apiResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("%s: respons bukan JSON: %v", desc, err)
		}
		if !res.Success {
			t.Fatalf("%s: respons tidak sukses: %s", desc, rec.Body.String())
		}
		return res
	}

	callFail := func(desc, method, path, token string, body any, wantStatus int, wantCode string) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("%s: gagal membuat body: %v", desc, err)
			}
			reader = bytes.NewReader(raw)
		}
		req := httptest.NewRequest(method, path, reader)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("%s: HTTP %d (ingin %d): %s", desc, rec.Code, wantStatus, rec.Body.String())
		}
		var res apiResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("%s: respons bukan JSON: %v", desc, err)
		}
		if res.Success {
			t.Fatalf("%s: respons harusnya gagal: %s", desc, rec.Body.String())
		}
		if wantCode != "" && !strings.Contains(string(res.Error), wantCode) {
			t.Fatalf("%s: kode error tidak sesuai, ingin %s: %s", desc, wantCode, res.Error)
		}
	}

	obj := func(desc string, raw json.RawMessage) map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: data bukan objek: %v", desc, err)
		}
		return m
	}

	idOf := func(desc string, m map[string]any, key string) int64 {
		t.Helper()
		value, ok := m[key].(float64)
		if !ok || value < 1 {
			t.Fatalf("%s: field %s tidak ada atau tidak valid: %v", desc, key, m[key])
		}
		return int64(value)
	}

	login := func(desc, email, password string) string {
		t.Helper()
		res := call(desc, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"email":    email,
			"password": password,
		}, http.StatusOK)
		data := obj(desc, res.Data)
		token, ok := data["token"].(string)
		if !ok || token == "" {
			t.Fatalf("%s: token tidak ada di respons login", desc)
		}
		return token
	}

	// --- 1. Admin membuat mapel, kelas, guru, dan siswa -----------------------
	adminToken := login("login admin", "admin@learntrace.test", "Admin123!")

	subject := obj("buat mapel", call("buat mapel", http.MethodPost, "/api/v1/admin/subjects", adminToken,
		map[string]string{"name": "Pemrograman Dasar Uji"}, http.StatusCreated).Data)
	subjectID := idOf("buat mapel", subject, "id")

	class := obj("buat kelas", call("buat kelas", http.MethodPost, "/api/v1/admin/classes", adminToken,
		map[string]string{"name": "Kelas Uji A"}, http.StatusCreated).Data)
	classID := idOf("buat kelas", class, "id")

	teacherUser := obj("buat guru", call("buat guru", http.MethodPost, "/api/v1/admin/users", adminToken, map[string]any{
		"name":       "Guru Uji",
		"email":      "guru-uji@flow.test",
		"password":   "Guru123!",
		"role":       "teacher",
		"subject_id": subjectID,
	}, http.StatusCreated).Data)
	teacherUserID := idOf("buat guru", teacherUser, "id")

	studentOne := obj("buat siswa 1", call("buat siswa 1", http.MethodPost, "/api/v1/admin/users", adminToken, map[string]any{
		"name":     "Andi Uji",
		"email":    "siswa-uji@flow.test",
		"password": "Siswa123!",
		"role":     "student",
		"class_id": classID,
	}, http.StatusCreated).Data)
	idOf("buat siswa 1", studentOne, "id")

	studentTwo := obj("buat siswa 2", call("buat siswa 2", http.MethodPost, "/api/v1/admin/users", adminToken, map[string]any{
		"name":     "Budi Uji",
		"email":    "siswa2-uji@flow.test",
		"password": "Siswa123!",
		"role":     "student",
		"class_id": classID,
	}, http.StatusCreated).Data)
	idOf("buat siswa 2", studentTwo, "id")

	// Endpoint penautan memakai ID profil Teacher, bukan ID akun User.
	var teacherProfile model.Teacher
	if err := db.Where("user_id = ?", teacherUserID).First(&teacherProfile).Error; err != nil {
		t.Fatalf("profil guru tidak ditemukan: %v", err)
	}
	call("tautkan mapel ke kelas", http.MethodPost, "/api/v1/admin/class-subjects", adminToken, map[string]any{
		"class_id":   classID,
		"subject_id": subjectID,
		"teacher_id": teacherProfile.ID,
	}, http.StatusCreated)

	// --- 2. Guru membuat tugas 4 soal dan menerbitkannya ---------------------
	guruToken := login("login guru", "guru-uji@flow.test", "Guru123!")

	dueAt := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	assignment := obj("buat tugas", call("buat tugas", http.MethodPost, "/api/v1/teacher/assignments", guruToken, map[string]any{
		"class_id":     classID,
		"title":        "Uji Alur Inti",
		"due_at":       dueAt,
		"paste_high":   70,
		"paste_medium": 30,
		"questions": []map[string]any{
			{"order_no": 1, "type": "essay", "prompt": "Jelaskan array dan linked list.", "weight": 30},
			{"order_no": 2, "type": "code", "prompt": "Buat fungsi jumlah genap.", "language": "python", "weight": 30},
			{"order_no": 3, "type": "query", "prompt": "Tulis query rata-rata nilai.", "language": "sql", "weight": 20},
			{"order_no": 4, "type": "short", "prompt": "Kompleksitas pencarian biner?", "weight": 20, "answer_key": "O(log n)"},
		},
	}, http.StatusCreated).Data)
	assignmentID := idOf("buat tugas", assignment, "id")

	assignmentQuestions, ok := assignment["questions"].([]any)
	if !ok || len(assignmentQuestions) != 4 {
		t.Fatalf("tugas harus punya 4 soal: %v", assignment["questions"])
	}
	questionIDs := make(map[float64]int64, 4)
	for _, raw := range assignmentQuestions {
		item := raw.(map[string]any)
		orderNo := item["order_no"].(float64)
		questionIDs[orderNo] = int64(item["id"].(float64))
	}

	published := obj("terbitkan tugas", call("terbitkan tugas", http.MethodPost,
		fmt.Sprintf("/api/v1/teacher/assignments/%d/publish", assignmentID), guruToken, nil, http.StatusOK).Data)
	if published["status"] != "published" {
		t.Fatalf("tugas tidak berstatus published: %v", published["status"])
	}

	// --- 3. Siswa mulai dengan persetujuan, simpan jawaban, kirim aktivitas,
	//        lalu mengumpulkan ------------------------------------------------
	siswaToken := login("login siswa 1", "siswa-uji@flow.test", "Siswa123!")

	started := obj("mulai tugas", call("mulai tugas", http.MethodPost,
		fmt.Sprintf("/api/v1/student/assignments/%d/start", assignmentID), siswaToken,
		map[string]bool{"consent": true}, http.StatusOK).Data)
	submissionOne := idOf("mulai tugas", started, "submission_id")

	startedQuestions, ok := started["questions"].([]any)
	if !ok || len(startedQuestions) != 4 {
		t.Fatalf("workspace harus berisi 4 soal: %v", started["questions"])
	}
	answerIDs := make(map[string]int64, 4)
	for _, raw := range startedQuestions {
		item := raw.(map[string]any)
		answerIDs[item["type"].(string)] = int64(item["answer_id"].(float64))
	}
	essayAnswer := answerIDs["essay"]
	shortAnswer := answerIDs["short"]

	call("simpan jawaban essay", http.MethodPut,
		fmt.Sprintf("/api/v1/student/answers/%d", essayAnswer), siswaToken,
		map[string]string{"content": "Array menyimpan elemen berurutan, linked list menyimpan node yang terhubung pointer."}, http.StatusOK)
	call("simpan jawaban short", http.MethodPut,
		fmt.Sprintf("/api/v1/student/answers/%d", shortAnswer), siswaToken,
		map[string]string{"content": "O(log n)"}, http.StatusOK)

	events := []map[string]any{
		{"seq": 1, "type": "session_start", "client_offset_ms": 0, "payload": map[string]any{}},
		{"seq": 2, "type": "type", "answer_id": essayAnswer, "client_offset_ms": 5000, "payload": map[string]any{"length": 30}},
		{"seq": 3, "type": "submit", "client_offset_ms": 60000, "payload": map[string]any{}},
	}
	batch := obj("kirim aktivitas", call("kirim aktivitas", http.MethodPost,
		fmt.Sprintf("/api/v1/student/submissions/%d/events", submissionOne), siswaToken,
		map[string]any{"events": events}, http.StatusOK).Data)
	if batch["accepted"] != float64(len(events)) {
		t.Fatalf("aktivitas tidak diterima semua: %v", batch["accepted"])
	}

	call("kumpulkan tugas siswa 1", http.MethodPost,
		fmt.Sprintf("/api/v1/student/submissions/%d/submit", submissionOne), siswaToken, nil, http.StatusOK)

	// Siswa kedua menempel jawabannya lalu mengumpulkan tanpa dinilai.
	siswaTwoToken := login("login siswa 2", "siswa2-uji@flow.test", "Siswa123!")
	startedTwo := obj("mulai tugas siswa 2", call("mulai tugas siswa 2", http.MethodPost,
		fmt.Sprintf("/api/v1/student/assignments/%d/start", assignmentID), siswaTwoToken,
		map[string]bool{"consent": true}, http.StatusOK).Data)
	submissionTwo := idOf("mulai tugas siswa 2", startedTwo, "submission_id")

	startedTwoQuestions := startedTwo["questions"].([]any)
	essayAnswerTwo := int64(startedTwoQuestions[0].(map[string]any)["answer_id"].(float64))
	pastedContent := "Teks tempel, berisi koma dan \" kutip."
	call("simpan jawaban tempel siswa 2", http.MethodPut,
		fmt.Sprintf("/api/v1/student/answers/%d", essayAnswerTwo), siswaTwoToken,
		map[string]string{"content": pastedContent}, http.StatusOK)
	eventsTwo := []map[string]any{
		{"seq": 1, "type": "session_start", "client_offset_ms": 0, "payload": map[string]any{}},
		{"seq": 2, "type": "paste", "answer_id": essayAnswerTwo, "client_offset_ms": 10000,
			"payload": map[string]any{"length": len([]rune(pastedContent))}},
		{"seq": 3, "type": "submit", "client_offset_ms": 20000, "payload": map[string]any{}},
	}
	call("kirim aktivitas siswa 2", http.MethodPost,
		fmt.Sprintf("/api/v1/student/submissions/%d/events", submissionTwo), siswaTwoToken,
		map[string]any{"events": eventsTwo}, http.StatusOK)
	call("kumpulkan tugas siswa 2", http.MethodPost,
		fmt.Sprintf("/api/v1/student/submissions/%d/submit", submissionTwo), siswaTwoToken, nil, http.StatusOK)

	// --- 4. Guru membuka monitoring, melihat metrik, menilai, mengekspor CSV --
	monitoring := obj("monitoring", call("monitoring", http.MethodGet,
		fmt.Sprintf("/api/v1/teacher/assignments/%d/submissions", assignmentID), guruToken, nil, http.StatusOK).Data)
	monitoringItems, ok := monitoring["items"].([]any)
	if !ok || len(monitoringItems) != 2 {
		t.Fatalf("monitoring harus menampilkan 2 siswa: %v", monitoring["items"])
	}
	// Urutan nama: Andi Uji (sudah submit) sebelum Budi Uji (sudah submit).
	first := monitoringItems[0].(map[string]any)
	if first["status"] != "submitted" {
		t.Fatalf("status baris pertama monitoring tidak sesuai: %v", first["status"])
	}
	metrics := first["level"]
	if metrics == nil || first["typing_cpm"] == nil || first["paste_ratio"] == nil {
		t.Fatalf("monitoring harus menyertakan metrik: %v", first)
	}

	detail := obj("detail pengerjaan", call("detail pengerjaan", http.MethodGet,
		fmt.Sprintf("/api/v1/teacher/submissions/%d", submissionOne), guruToken, nil, http.StatusOK).Data)
	if detail["level"] != "rendah" {
		t.Fatalf("pengerjaan yang diketik harus level rendah: %v", detail["level"])
	}

	graded := obj("simpan penilaian", call("simpan penilaian", http.MethodPut,
		fmt.Sprintf("/api/v1/teacher/submissions/%d/grade", submissionOne), guruToken, map[string]any{
			"answers": []map[string]any{
				{"answer_id": essayAnswer, "score": 25, "feedback": "Bagus."},
			},
			"general_feedback": "=rumus uji, perhatikan koma",
		}, http.StatusOK).Data)
	// Nilai total = nilai manual 25 + nilai otomatis jawaban short 20.
	if graded["total_score"] != float64(45) {
		t.Fatalf("total nilai tidak sesuai: %v", graded["total_score"])
	}

	// Admin tidak boleh mengekspor nilai siswa lewat API.
	callFail("ekspor oleh admin ditolak", http.MethodGet,
		fmt.Sprintf("/api/v1/teacher/assignments/%d/export.csv", assignmentID), adminToken, nil, http.StatusForbidden, "FORBIDDEN")
	callFail("ekspor oleh siswa ditolak", http.MethodGet,
		fmt.Sprintf("/api/v1/teacher/assignments/%d/export.csv", assignmentID), siswaToken, nil, http.StatusForbidden, "FORBIDDEN")
	callFail("ekspor tanpa token ditolak", http.MethodGet,
		fmt.Sprintf("/api/v1/teacher/assignments/%d/export.csv", assignmentID), "", nil, http.StatusUnauthorized, "MISSING_TOKEN")

	csvBody := getRaw(t, r, fmt.Sprintf("/api/v1/teacher/assignments/%d/export.csv", assignmentID), guruToken)
	if !strings.HasPrefix(csvBody, "\uFEFF") {
		t.Fatalf("berkas CSV harus diawali UTF-8 BOM")
	}
	lines := strings.Split(strings.TrimPrefix(csvBody, "\uFEFF"), "\r\n")
	if len(lines) != 4 || lines[3] != "" {
		t.Fatalf("CSV harus berisi header + 2 baris siswa (hanya yang mengumpulkan/dinilai): %q", lines)
	}
	wantHeader := "No,Nama Siswa,Email,Status,Nilai,Feedback Umum,Waktu Submit,Indikator"
	if lines[0] != wantHeader {
		t.Fatalf("header CSV tidak sesuai: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "1,Andi Uji,siswa-uji@flow.test,Sudah Dinilai,45,") {
		t.Fatalf("baris siswa dinilai tidak sesuai: %q", lines[1])
	}
	// Feedback diawali '=' sehingga mendapat awalan kutip satu, lalu dibungkus
	// csv karena berisi koma.
	if !strings.Contains(lines[1], `"'=rumus uji, perhatikan koma"`) {
		t.Fatalf("feedback formula tidak terlindungi: %q", lines[1])
	}
	if !strings.HasSuffix(lines[1], ",rendah") {
		t.Fatalf("indikator baris siswa dinilai tidak sesuai: %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "2,Budi Uji,siswa2-uji@flow.test,Sudah Submit,,,") {
		t.Fatalf("baris siswa belum dinilai tidak sesuai (nilai harus kosong, bukan 0): %q", lines[2])
	}
	if !strings.HasSuffix(lines[2], ",tinggi") {
		t.Fatalf("indikator baris siswa menempel tidak sesuai: %q", lines[2])
	}

	// --- 5. Siswa melihat nilai dan feedback ---------------------------------
	result := obj("lihat hasil", call("lihat hasil", http.MethodGet,
		fmt.Sprintf("/api/v1/student/submissions/%d/result", submissionOne), siswaToken, nil, http.StatusOK).Data)
	if result["total_score"] != float64(45) {
		t.Fatalf("nilai yang dilihat siswa tidak sesuai: %v", result["total_score"])
	}
	if result["general_feedback"] != "=rumus uji, perhatikan koma" {
		t.Fatalf("feedback umum tidak sesuai: %v", result["general_feedback"])
	}
	if result["status"] != "graded" {
		t.Fatalf("status hasil tidak sesuai: %v", result["status"])
	}
}

// getRaw memanggil endpoint yang balasannya bukan JSON dan mengembalikan isi
// respons mentahnya.
func getRaw(t *testing.T, r *gin.Engine, path, token string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: HTTP %d: %s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

// newCoreFlowDB menyiapkan database uji terpisah dengan skema lengkap. Polanya
// sama dengan newIntegrationDB pada package repository_test; disalin di sini
// karena helper privat tidak bisa dipanggil lintas package.
func newCoreFlowDB(t *testing.T) *gorm.DB {
	t.Helper()

	serverDSN := os.Getenv("TEST_MYSQL_DSN")
	if serverDSN == "" {
		t.Skip("TEST_MYSQL_DSN tidak diisi; test alur inti dilewati")
	}

	dsnConfig, err := driver.ParseDSN(serverDSN)
	if err != nil {
		t.Fatalf("TEST_MYSQL_DSN tidak valid: %v", err)
	}
	dsnConfig.DBName = ""

	admin, err := sqlOpenAdmin(dsnConfig)
	if err != nil {
		t.Fatalf("gagal membuka koneksi MySQL: %v", err)
	}
	if err := admin.Ping(); err != nil {
		admin.Close()
		t.Fatalf("MySQL tidak bisa dihubungi: %v", err)
	}

	dbName := fmt.Sprintf("learntrace_repo_test_%d", time.Now().UnixNano())

	// Cleanup didaftarkan segera setelah nama database disiapkan, sebelum
	// migrasi, dengan flag dbCreated: kegagalan sebelum CREATE DATABASE tidak
	// mencoba menghapus apa pun, sedangkan kegagalan setelahnya (migrasi,
	// konfigurasi) tetap menghapus database uji yang sudah terlanjur dibuat.
	dbCreated := false
	var db *gorm.DB
	t.Cleanup(func() {
		if !dbCreated {
			return
		}
		if db != nil {
			if sqlDB, err := db.DB(); err == nil {
				sqlDB.Close()
			}
		}
		if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + dbName + "`"); err != nil {
			t.Logf("gagal menghapus database uji %s: %v", dbName, err)
		}
		admin.Close()
	})

	if _, err := admin.Exec("CREATE DATABASE `" + dbName + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		t.Fatalf("gagal membuat database uji: %v", err)
	}
	dbCreated = true

	host, port, err := net.SplitHostPort(dsnConfig.Addr)
	if err != nil {
		t.Fatalf("alamat MySQL pada TEST_MYSQL_DSN tidak valid: %v", err)
	}

	cfg := &config.Config{
		AppEnv:     "development",
		DBHost:     host,
		DBPort:     port,
		DBUser:     dsnConfig.User,
		DBPassword: dsnConfig.Passwd,
		DBName:     dbName,
	}
	if err := database.Configure(cfg); err != nil {
		t.Fatalf("gagal menyiapkan migrasi: %v", err)
	}

	db = database.Connect(cfg)
	if err := migrateconfig.Migrator.CreateTable(); err != nil {
		t.Fatalf("gagal membuat tabel migrasi: %v", err)
	}
	for _, migration := range migrateconfig.Migrations {
		if err := migration.Up(); err != nil {
			if seederErr, ok := err.(migrateinterfaces.Seeder); ok && seederErr.Error() == "" {
				continue
			}
			t.Fatalf("migrasi %T gagal: %v", migration, err)
		}
	}

	return db
}

// sqlOpenAdmin membuka koneksi admin (tanpa nama database) untuk membuat dan
// menghapus database uji.
func sqlOpenAdmin(dsnConfig *driver.Config) (*sql.DB, error) {
	admin, err := sql.Open("mysql", dsnConfig.FormatDSN())
	if err != nil {
		return nil, err
	}
	return admin, nil
}
