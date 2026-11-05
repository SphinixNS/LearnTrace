# Laporan Implementasi BE-10

**Tanggal:** 5 November 2026  
**Task:** BE-10 — Siswa melihat daftar dan detail tugas  
**Status:** ✅ Selesai

---

## Ringkasan

Implementasi BE-10 telah diselesaikan sesuai spesifikasi di `TASKS_P0_BACKEND.md`. Tiga endpoint baru untuk siswa telah dibuat dan seluruh unit tests lulus.

---

## Endpoint yang Dibuat

### 1. GET `/api/v1/student/dashboard`
**Fungsi:** Melihat ringkasan tugas siswa

**Response:**
- `not_started_count`: jumlah tugas belum dimulai
- `in_progress_count`: jumlah tugas sedang dikerjakan
- `submitted_count`: jumlah tugas sudah dikumpulkan
- `graded_count`: jumlah tugas sudah dinilai
- `nearest_deadlines[]`: maksimal 5 tugas terdekat

**Akses:** Role `student` dengan JWT token

---

### 2. GET `/api/v1/student/assignments`
**Fungsi:** Melihat daftar tugas kelas siswa

**Query Parameters:**
- `status` (opsional): `not_started` | `in_progress` | `submitted` | `graded` | `closed`
- `subject_id` (opsional): filter berdasarkan mapel
- `page` (default: 1)
- `limit` (default: 20, max: 100)

**Response:**
- Array `items[]` berisi tugas dengan field: `id`, `title`, `subject_name`, `class_name`, `due_at`, `status`, `question_count`, `score`
- `total`, `page`, `limit` untuk paginasi

**Akses:** Role `student` dengan JWT token

---

### 3. GET `/api/v1/student/assignments/:id`
**Fungsi:** Melihat detail tugas beserta soal-soal

**Response:**
- Informasi tugas: `id`, `title`, `instructions`, `due_at`, `time_limit_minutes`, `status`
- Status pengerjaan: `submission_status`, `submission_id`, `consent_at`
- `recording_notice`: pemberitahuan pencatatan aktivitas
- Array `questions[]` berisi soal **TANPA** `answer_key` dan `alt_keywords`

**Error Responses:**
- `404 ASSIGNMENT_NOT_FOUND`: tugas tidak ditemukan
- `403 FORBIDDEN`: tugas bukan untuk kelas siswa
- `403 ASSIGNMENT_NOT_AVAILABLE`: tugas masih draft atau sudah ditutup

**Akses:** Role `student` dengan JWT token

---

## Struktur Kode

### 1. DTO Layer (`backend/internal/dto/student.go`)
Dibuat 4 struct baru:
- `StudentDashboardResponse`
- `NearestDeadline`
- `StudentAssignmentListItem`
- `StudentAssignmentListResponse`
- `StudentQuestionResponse` (tanpa answer_key)
- `StudentAssignmentDetailResponse`

### 2. Repository Layer (`backend/internal/repository/student_repository.go`)
Interface `StudentRepository` dengan 6 method:
- `FindStudentByUserID`: mapping user_id → student_id + class_id
- `GetDashboardCounts`: hitung jumlah tugas per status
- `GetNearestDeadlines`: ambil 5 deadline terdekat
- `ListAssignments`: daftar tugas dengan filter dan paginasi
- `FindAssignmentDetailForStudent`: detail tugas + submission status
- `CheckAssignmentAccessibility`: validasi akses siswa ke tugas

### 3. Service Layer (`backend/internal/service/student_service.go`)
Interface `StudentService` dengan 3 method:
- `GetDashboard`
- `ListAssignments`
- `GetAssignmentDetail`

Error handling:
- `ErrStudentProfileNotFound`
- `ErrAssignmentNotFound`
- `ErrAssignmentNotAccessible`
- `ErrAssignmentNotAvailable`
- `ErrInvalidStudentStatusFilter`

### 4. Handler Layer (`backend/internal/handler/student_handler.go`)
Struct `StudentHandler` dengan 3 method handler:
- `GetDashboard`
- `ListAssignments`
- `GetAssignmentDetail`

Error mapping ke HTTP status:
- 404: student/assignment not found
- 403: not accessible, not available
- 400: invalid filter
- 500: internal error

### 5. Router (`backend/internal/router/router.go`)
Routes terdaftar di `/api/v1/student` dengan middleware:
- `Authenticate`: validasi JWT token
- `RequireRoles("student")`: hanya role siswa

---

## Keamanan

✅ **Kunci jawaban tidak bocor**  
Field `answer_key` dan `alt_keywords` dari `Question` tidak pernah dimapping ke `StudentQuestionResponse`.

✅ **Isolasi data per kelas**  
Setiap query repository memfilter berdasarkan `class_id` siswa dari tabel `ClassStudent`.

✅ **Validasi aksesibilitas**  
Method `CheckAssignmentAccessibility` memastikan tugas:
- Berstatus `published` atau `closed` (bukan `draft`)
- Milik kelas siswa

✅ **Otorisasi role**  
Middleware `RequireRoles("student")` mencegah guru/admin mengakses endpoint siswa.

---

## Testing

### Unit Tests
**Lokasi:**
- `backend/internal/service/student_service_test.go` (8 test)
- `backend/internal/handler/student_handler_test.go` (9 test)

**Coverage:**
- ✅ Dashboard sukses dan student not found
- ✅ List assignments dengan filter valid/invalid
- ✅ Detail tugas sukses, not found, not accessible, draft not available
- ✅ Validasi kunci jawaban tidak bocor
- ✅ Error handling dan HTTP status codes

**Hasil:**
```
go test ./...
ok      backend/internal/service    3.081s
ok      backend/internal/handler    1.167s
```

Semua test **LULUS** ✅

---

## Cara Testing Manual

### Prasyarat
1. Database MySQL running
2. Migrasi sudah dijalankan: `go run cmd/migrate/main.go up`
3. Seeder sudah dijalankan: `go run cmd/migrate/main.go seed`
4. Server running: `go run cmd/server/main.go`

### Login sebagai Siswa
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@learntrace.test",
    "password": "Student123!"
  }'
```

Simpan token dari response.

### Test Dashboard
```bash
curl -X GET http://localhost:8080/api/v1/student/dashboard \
  -H "Authorization: Bearer <token>"
```

### Test Daftar Tugas
```bash
# Semua tugas
curl -X GET "http://localhost:8080/api/v1/student/assignments?page=1&limit=20" \
  -H "Authorization: Bearer <token>"

# Filter by status
curl -X GET "http://localhost:8080/api/v1/student/assignments?status=not_started" \
  -H "Authorization: Bearer <token>"
```

### Test Detail Tugas
```bash
curl -X GET http://localhost:8080/api/v1/student/assignments/1 \
  -H "Authorization: Bearer <token>"
```

**Verifikasi:**
- Response tidak memuat field `answer_key` atau `alt_keywords`
- Status 403 jika akses tugas kelas lain
- Status 403 jika tugas masih draft

---

## Integrasi dengan Frontend

Bruno API collection sudah dibuat di:
- `bruno/LearnTrace API/4. Siswa/1. Dashboard Siswa.bru`
- `bruno/LearnTrace API/4. Siswa/2. Daftar Tugas Siswa.bru`
- `bruno/LearnTrace API/4. Siswa/3. Detail Tugas.bru`

Frontend dapat menggunakan endpoint ini untuk:
1. Halaman dashboard siswa → `GET /student/dashboard`
2. Halaman "Tugas Saya" → `GET /student/assignments`
3. Halaman detail tugas sebelum mulai → `GET /student/assignments/:id`

---

## Dependensi dengan Task Lain

### Prerequisite (sudah selesai):
- ✅ BE-08: CRUD tugas oleh guru
- ✅ BE-09: Terbitkan dan tutup tugas

### Next task (blocked by BE-10):
- BE-11: Siswa mulai mengerjakan dan consent
  - Akan menggunakan data dari `GET /student/assignments/:id`
  - Perlu submission_id untuk mulai pengerjaan

---

## Checklist Completion

✅ Siswa melihat hanya tugas kelasnya sendiri  
✅ Tugas `draft` tidak muncul  
✅ Kunci jawaban tidak pernah terkirim  
✅ `recording_notice` berisi teks pemberitahuan  
✅ `nearest_deadlines` maksimal 5 tugas terdekat  
✅ Filter status valid: `not_started`, `in_progress`, `submitted`, `graded`, `closed`  
✅ Error handling lengkap dengan kode yang sesuai  
✅ `go test ./...` lulus semua  

---

## Files Changed

### New Files:
1. `backend/internal/dto/student.go` (65 lines)
2. `backend/internal/repository/student_repository.go` (310 lines)
3. `backend/internal/service/student_service.go` (214 lines)
4. `backend/internal/handler/student_handler.go` (116 lines)
5. `backend/internal/service/student_service_test.go` (273 lines)
6. `backend/internal/handler/student_handler_test.go` (311 lines)
7. `bruno/LearnTrace API/4. Siswa/1. Dashboard Siswa.bru`
8. `bruno/LearnTrace API/4. Siswa/2. Daftar Tugas Siswa.bru`
9. `bruno/LearnTrace API/4. Siswa/3. Detail Tugas.bru`

### Modified Files:
1. `backend/internal/router/router.go` (tambah student routes)

**Total:** 9 files baru, 1 file dimodifikasi

---

## Kesimpulan

BE-10 selesai sesuai requirement di `TASKS_P0_BACKEND.md`. Backend siap untuk:
- Frontend mengintegrasikan halaman siswa
- BE-11 (siswa mulai mengerjakan) dimulai

Tidak ada blocker atau technical debt yang tersisa.
