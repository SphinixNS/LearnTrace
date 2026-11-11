# Laporan Implementasi BE-18

**Tanggal:** 11 November 2026  
**Task:** BE-18 — Ekspor CSV, data demo, dan test alur inti  
**Status:** ✅ Selesai

---

## Ringkasan

Implementasi BE-18 telah diselesaikan sesuai spesifikasi di `TASKS_P0_BACKEND.md`. Tiga hasil kerja:

1. Endpoint ekspor CSV nilai guru: `GET /api/v1/teacher/assignments/:id/export.csv`.
2. Seeder ditulis ulang total dengan data demo minimal (2 guru, 2 kelas, 2 mapel, 5 siswa, 1 tugas demo, 2 pengerjaan).
3. Test alur inti end-to-end (`TestCoreFlow_Integration`) yang menjalankan seluruh alur aplikasi lewat HTTP dengan database uji MySQL terpisah.

`go test ./...` lulus seluruhnya, baik dengan maupun tanpa `TEST_MYSQL_DSN`.

---

## 1. Endpoint Ekspor CSV

### GET `/api/v1/teacher/assignments/:id/export.csv`

**Akses:** Role `teacher` (JWT). Hanya pemilik tugas.

**Response:** Berkas CSV (bukan JSON), `Content-Type: text/csv`, `Content-Disposition: attachment; filename="nilai-tugas-<id>.csv"`.

**Aturan CSV sesuai spesifikasi:**

| Aturan | Implementasi |
|---|---|
| Header persis | `No,Nama Siswa,Email,Status,Nilai,Feedback Umum,Waktu Submit,Indikator` |
| Hanya submitted/graded | Query SQL memfilter `status IN ('submitted','graded')` |
| Nilai kosong = string kosong | Kolom `Nilai` hanya diisi saat status `graded` (database mengisi `total_score = 0` untuk yang belum dinilai, tetap dikosongkan) |
| Escaping benar | Memakai `encoding/csv` (koma/kutip otomatis dibungkus), `UseCRLF = true` |
| Formula injection | Sel diawali `=`, `+`, `-`, `@` diberi awalan `'` |
| UTF-8 BOM | `\uFEFF` ditulis sebelum baris pertama |
| Kolom Indikator | Level proses `rendah`/`sedang`/`tinggi` dari `analytics.Compute` (paste ratio vs ambang tugas) |
| Status bahasa produk | `submitted` → `Sudah Submit`, `graded` → `Sudah Dinilai` |
| Waktu Submit | Format `YYYY-MM-DD HH:mm:ss` (waktu lokal) |
| Urutan baris | Nama siswa A-Z |

**Error Responses:**

- `404 ASSIGNMENT_NOT_FOUND`: tugas tidak ada
- `403 FORBIDDEN`: tugas bukan milik guru ini (termasuk percobaan admin/siswa)

---

## 2. Seeder Baru (Rewrite Total)

File `backend/internal/seeder/seeder.go` ditulis ulang menggantikan seeder lama (8 guru / 4 kelas / 14 siswa). Data yang dihasilkan:

### Akun

| Peran | Email | Password | Nama |
|---|---|---|---|
| Admin | `admin@learntrace.test` | `Admin123!` | Administrator |
| Guru | `guru@learntrace.test` | `Guru123!` | Budi Santoso — Pemrograman Dasar |
| Guru | `guru2@learntrace.test` | `Guru123!` | Siti Rahmawati — Basis Data |
| Siswa | `siswa@learntrace.test` | `Siswa123!` | Andi Pratama — Kelas A |
| Siswa | `siswa2@learntrace.test` | `Siswa123!` | Rina Marlina — Kelas A |
| Siswa | `siswa3@learntrace.test` | `Siswa123!` | Fajar Nugroho — Kelas A |
| Siswa | `siswa4@learntrace.test` | `Siswa123!` | Putri Ayu Wulandari — Kelas B |
| Siswa | `siswa5@learntrace.test` | `Siswa123!` | Dimas Saputra — Kelas B |

Email guru/siswa pertama sengaja tetap memakai email demo lama (`guru@`, `siswa@`) supaya akun yang sudah tertulis di `PANDUAN_RUN_PROJECT.md` dan koleksi Bruno tetap berlaku.

### Data demo

- 2 kelas: **Kelas A**, **Kelas B** — 2 mapel: **Pemrograman Dasar**, **Basis Data**.
- Penautan `ClassSubject`: Kelas A ↔ Pemrograman Dasar (Budi), Kelas B ↔ Basis Data (Siti).
- 1 tugas terbit di Kelas A: **"Kuis Tertulis 1: Algoritma dan Basis Data"**, tenggat 7 hari, 4 soal dengan bobot 30/30/20/20:
  1. Essay — array vs linked list
  2. Code (Python) — fungsi jumlah bilangan genap
  3. Query (SQL) — rata-rata nilai
  4. Short — kompleksitas pencarian biner (`answer_key: O(log n)`, dinilai otomatis)
- 2 pengerjaan:
  - **Andi Pratama**: seluruh jawaban diketik (event `type` beruntun), status `graded`, total nilai 89 (27+25+17 manual + 20 otomatis), indikator **rendah**.
  - **Rina Marlina**: keluar tab 45 detik lalu menempel 3 jawaban, status `submitted` (menunggu penilaian), indikator **tinggi**.
- Event aktivitas lengkap (`session_start`, `type`, `paste`, `tab_hidden`, `submit`) sehingga halaman monitoring, replay, dan linimasa bisa langsung dicoba tanpa mengisi data manual.

### Idempotensi

Setiap baris dicari dulu (`Where ... FirstOrCreate` atau cek-count) sebelum dibuat:

- Akun/kelas/mapel/penautan: dicari berdasarkan kunci unik, dibuat hanya jika belum ada.
- Tugas demo: dicari berdasarkan pasangan `(class_subject_id, title)`; jika sudah ada, seluruh blok soal+pengerjaan dilewati.

Aman dijalankan berulang tanpa data dobel — diverifikasi di test alur inti (seed dijalankan 2x, jumlah baris tetap).

### Keamanan

Tidak ada password asli; semua password hanya contoh (`Admin123!`, `Guru123!`, `Siswa123!`) untuk akun `@learntrace.test`. Akun tetap `must_change_password = true`.

---

## 3. Test Alur Inti

File: `backend/internal/router/core_flow_routes_test.go` — `TestCoreFlow_Integration`.

**Cara kerja:**

- Memakai database uji MySQL terpisah yang dibuat otomatis (nama dihasilkan dari `TEST_MYSQL_DSN`, database `learntrace_repo_test_<timestamp>`), **bukan** database demo. Tanpa `TEST_MYSQL_DSN` test dilewati otomatis (pola sama dengan test integrasi repository lain).
- Seeder dijalankan 2x untuk membuktikan idempotensi.
- Seluruh alur dipanggil lewat HTTP ke router asli (bukan memanggil service langsung), jadi middleware role, error mapping, dan format respons ikut teruji.

**Langkah yang diuji:**

1. **Admin setup** — buat mapel, kelas, 2 guru, 2 siswa, penautan kelas-mapel-guru (endpoint admin, respons 201).
2. **Guru buat tugas** — 4 soal, terbitkan (respons 201 untuk create, 200 untuk publish).
3. **Siswa mengerjakan** — mulai dengan consent, simpan jawaban, kirim event aktivitas (batch `accepted` lengkap), kumpulkan; siswa kedua menempel lalu kumpulkan tanpa dinilai.
4. **Guru monitoring + nilai + ekspor** — tabel monitoring memuat 2 baris dengan metrik; detail pengerjaan level `rendah`; simpan penilaian (total 45 = 25 manual + 20 otomatis); admin/siswa ditolak ekspor (403 `FORBIDDEN`); unduh CSV dan verifikasi BOM, header, 2 baris isi, nilai kosong untuk yang belum dinilai, dan prefix `'` pada feedback `=rumus...`.
5. **Siswa lihat nilai** — siswa membuka hasil pengerjaan dan melihat total nilai + feedback.

---

## Struktur Kode

### 1. Repository (`backend/internal/repository/teacher_monitoring_repository.go`)
- `ExportSubmissionRow`: struct baris ekspor.
- `ListAssignmentExportRows(assignmentID)`: query join `Submission` + `Student` + `User`, filter status, urut nama.
- Interface `TeacherRepository` ditambah method di `teacher_repository.go`.

### 2. Service (`backend/internal/service/teacher_export_service.go`)
- `ExportAssignmentGrades(userID, assignmentID)`: validasi profil guru → tugas ada → pemilik → ambil baris → hitung level per pengerjaan dari `ActivityEvent` (`ListSubmissionMetricEvents` + `SumAnswerContentLengths` + `analytics.Compute`).
- `buildGradesCSV(rows)`: BOM + `csv.Writer` CRLF + seluruh aturan sel.
- Helper: `csvCell` (formula prefix), `csvStatusLabel`, `formatCSVScore`, `formatCSVTime`, `csvText`.

### 3. Handler (`backend/internal/handler/teacher_export_handler.go`)
- Set `Content-Type: text/csv; charset=utf-8`, `Content-Disposition`, tulis bytes.
- Error mapping lewat `writeTeacherError` yang sudah ada: `ErrAssignmentNotFound` → 404, `ErrAssignmentForbidden` → 403.

### 4. Router (`backend/internal/router/router.go`)
- `teacher.GET("/assignments/:id/export.csv", ...)`, dalam grup role `teacher` yang sudah ada.

---

## Keamanan

✅ **Otorisasi ganda** — middleware `RequireRoles("teacher")` menolak admin/siswa di layer router; `CheckAssignmentOwnership` menolak guru yang bukan pemilik tugas di layer service.

✅ **Formula injection dicegah** — sel berawalan `=`, `+`, `-`, `@` mendapat awalan `'`.

✅ **Kunci jawaban tidak bocor** — CSV tidak memuat `answer_key`/`alt_keywords`, hanya kolom yang ditentukan task.

---

## Testing

### Unit Tests
- `backend/internal/service/teacher_export_service_test.go`: BOM, header, escaping koma/kutip, prefix formula, nilai kosong untuk pengerjaan yang belum dinilai walau `total_score = 0` di database.
- `backend/internal/handler/teacher_handler_test.go`: mock `ExportAssignmentGrades`, sukses (header + content-type + filename) dan error 404/403.

### Integrasi
- `backend/internal/router/core_flow_routes_test.go`: alur penuh (lihat di atas) + seed idempotent.
- `backend/internal/repository/teacher_grading_repository_integration_test.go`: perbaikan kecil — `graded_at` bertipe DATETIME (tanpa milidetik) sehingga waktu uji dipotong sampai detik.

### Hasil

```
go test ./...   (dengan TEST_MYSQL_DSN, MySQL lokal)
ok  backend/internal/analytics
ok  backend/internal/database
ok  backend/internal/grading
ok  backend/internal/handler
ok  backend/internal/middleware
ok  backend/internal/pkg/jwt
ok  backend/internal/repository
ok  backend/internal/router
ok  backend/internal/service
ok  backend/migrations
```

Semua test **LULUS** ✅ (tanpa `TEST_MYSQL_DSN`, test MySQL otomatis dilewati).

---

## Dokumen & Alat yang Diperbarui

- `PANDUAN_RUN_PROJECT.md`: tabel akun seed (A.5) dan tabel akun frontend (A.7) diperbarui, plus deskripsi data demo (kelas, mapel, tugas, pengerjaan) dan catatan idempotensi.
- `bruno/LearnTrace API/3. Guru/3.4 Monitoring/7. Ekspor Nilai CSV.bru`: request baru + dokumentasi aturan CSV.
- `folder.yml` folder 3.4: daftar endpoint ditambah nomor 7, ditambah bagian "Ekspor nilai CSV (BE-18)".

---

## Dependensi dengan Task Lain

### Prerequisite (sudah selesai):
- ✅ BE-14: pencatatan `ActivityEvent` (sumber metrik indikator)
- ✅ BE-15/BE-16/BE-17: monitoring, replay, penilaian

### Penggunaan:
- Frontend halaman monitoring guru menambahkan tombol **Unduh CSV** yang memanggil endpoint ini (window.open / fetch + blob).
- Data demo dipakai untuk presentasi/demo tanpa perlu mengisi data manual.

---

## Checklist Completion

✅ CSV terunduh dengan header, BOM, escaping, dan formula-prefix sesuai spesifikasi  
✅ Nilai kosong ditulis string kosong, bukan 0  
✅ Hanya siswa `submitted`/`graded` yang ikut  
✅ `ASSIGNMENT_NOT_FOUND` / `FORBIDDEN` benar  
✅ Seeder: 2 guru, 2 kelas, 2 mapel, 5 siswa, 1 tugas 4 soal, 2 pengerjaan (1 dinilai), idempotent  
✅ Password akun demo konsisten dengan `PANDUAN_RUN_PROJECT.md`  
✅ Test alur inti memakai database uji terpisah, bukan database demo  
✅ `go test ./...` lulus seluruhnya  

---

## Files Changed

### New Files:
1. `backend/internal/service/teacher_export_service.go`
2. `backend/internal/service/teacher_export_service_test.go`
3. `backend/internal/handler/teacher_export_handler.go`
4. `backend/internal/router/core_flow_routes_test.go`
5. `bruno/LearnTrace API/3. Guru/3.4 Monitoring/7. Ekspor Nilai CSV.bru`
6. `LAPORAN_BE18.md`

### Modified Files:
1. `backend/internal/repository/teacher_monitoring_repository.go` (`ListAssignmentExportRows`, `ExportSubmissionRow`)
2. `backend/internal/repository/teacher_repository.go` (interface)
3. `backend/internal/service/teacher_service.go` (interface + error)
4. `backend/internal/handler/teacher_handler_test.go` (mock + test export)
5. `backend/internal/router/router.go` (route export.csv)
6. `backend/internal/seeder/seeder.go` (rewrite total)
7. `backend/internal/repository/teacher_grading_repository_integration_test.go` (truncate detik)
8. `PANDUAN_RUN_PROJECT.md`
9. `bruno/LearnTrace API/3. Guru/3.4 Monitoring/folder.yml`

---

## Kesimpulan

BE-18 selesai sesuai requirement di `TASKS_P0_BACKEND.md`. Guru bisa mengunduh nilai CSV yang langsung terbaca di Excel, aplikasi punya data demo lengkap siap presentasi, dan satu test integrasi menjaga alur utama tetap jalan. Tidak ada blocker yang tersisa.
