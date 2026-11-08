# Laporan Implementasi BE-12 dan BE-15

**Tanggal:** 9 November 2026
**Task:** BE-12 — Menyimpan jawaban otomatis dan memuat ulang workspace
**Task:** BE-15 — Menghitung metrik dan menampilkan monitoring
**Status:** ✅ Selesai

---

## 1. Ringkasan

Pekerjaan BE-12 dan BE-15 di working tree sudah sebagian besar terisi (DTO, repository,
service, handler, route, Bruno, dan unit test). Saya mengaudit setiap butir
"Yang harus diperhatikan" dan "Cara memastikan selesai" di
`TASKS_P0_BACKEND.md`, lalu melengkapi bagian yang masih bolong:

| No | Temuan | Tindakan |
|---|---|---|
| 1 | Tabel monitoring hanya membaca baris `Submission`, sehingga siswa kelas yang **belum mulai** tidak pernah muncul. Akibatnya filter `not_started` selalu kosong, `total` bukan "total siswa", dan hitungan "Belum mulai" di frontend selalu 0. | Ditambah: daftar kini berangkat dari `ClassStudent` + `LEFT JOIN Submission`, status `not_started` dan `submission_id: null` untuk siswa yang belum mulai. |
| 2 | **Bug runtime:** `GET /api/v1/teacher/submissions/:id` selalu gagal 500. GORM menganggap field `TeacherSubmissionRow.Answers` sebagai relasi dan melempar `invalid field found for struct ... define a valid foreign key for relations`. Unit test tidak menangkapnya karena repository selalu di-mock. | Field diberi tag `gorm:"-"` (diisi manual lewat query kedua). |
| 3 | Query SQL mentah BE-12 dan BE-15 belum pernah dijalankan ke database sungguhan (tidak ada integration test). | Ditambah 2 file integration test (5 test) yang dijalankan ke MariaDB/MySQL nyata. |
| 4 | Perilaku siswa `not_started` belum punya unit test di service. | Ditambah 1 unit test service. |
| 5 | Dokumentasi Bruno belum lengkap: `4. Siswa/folder.yml` masih menulis BE-12 "belum tersedia", `3. Guru/folder.yml` dan `opencollection.yml` masih menulis monitoring belum dibuat, dan request baru memakai variabel environment yang tidak ada (`{{base_url}}`, `{{teacher_token}}`, `{{baseUrl}}`). | Seluruh dokumentasi Bruno untuk BE-12/BE-15 dilengkapi dan variabel diseragamkan dengan environment `Local` (lihat §6). |

---

## 2. BE-12 — Autosave jawaban dan memuat ulang workspace

### Endpoint

| No | Jenis | Alamat | Akses |
|---|---|---|---|
| 1 | GET | `/api/v1/student/submissions/:id/workspace` | Siswa |
| 2 | PUT | `/api/v1/student/answers/:answerId` | Siswa |
| 3 | GET | `/api/v1/student/submissions/:id` | Siswa |

### Perilaku yang diverifikasi

- Workspace mengembalikan `submission_id`, `assignment_id`, `title`, `status`,
  `started_at`, `expires_at`, `remaining_seconds`, dan `questions[]`
  (`question_id`, `answer_id`, `type`, `prompt`, `language`, `weight`, `content`).
- `remaining_seconds` dihitung dari jam server (`started_at` + `time_limit_minutes`,
  dibatasi `due_at`), tidak pernah negatif.
- Simpan jawaban hanya diterima saat status `in_progress` dan waktu belum habis:
  - `submitted`/`graded` → `409 SUBMISSION_LOCKED`
  - waktu habis → `400 TIME_EXPIRED`
  - bukan pemilik → `403 FORBIDDEN`
  - isi > 100.000 karakter (dihitung per karakter Unicode) → `413 CONTENT_TOO_LARGE`
  - body tanpa `content` → `400 VALIDATION_ERROR`
- `content` disimpan apa adanya (tidak dipotong); `length` dihitung dari rune.
- Halaman baca-saja tidak pernah memilih `answer_key`/`alt_keywords` dari database,
  sehingga kunci jawaban tidak mungkin bocor.

### Bukti pengujian

- **Integration test baru** `TestFindStudentSubmissionDetail_Integration`:
  soal terurut `order_no`, jawaban tersimpan ikut termuat, soal tanpa baris
  `Answer` tetap muncul dengan `answer_id` 0 dan `content` null, ID tidak ada →
  `gorm.ErrRecordNotFound`.
- **Integration test baru** `TestFindAnswerContext_AndUpdateContent_Integration`:
  pemilik/status/waktu jawaban benar, `UpdateAnswerContent` menyimpan teks
  multibyte tanpa memotong, lalu workspace memuat ulang nilai barunya.
- Unit test service/handler yang sudah ada tetap lulus (validasi, error mapping,
  `no answer_key leak`).

---

## 3. BE-15 — Metrik dan monitoring

### Endpoint

| No | Jenis | Alamat | Akses |
|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/submissions` | Guru |
| 2 | GET | `/api/v1/teacher/submissions/:id` | Guru |

### Perubahan yang saya buat

**a. Tabel monitoring memuat seluruh siswa kelas**

`ListAssignmentSubmissions` sekarang berangkat dari `ClassStudent` milik kelas
tugas, lalu `LEFT JOIN Submission` pada `assignment_id` + `student_id`:

- siswa yang belum mulai → `status: "not_started"`, `submission_id: null`,
  seluruh indikator 0 dan `level: "rendah"`;
- filter `status`, pencarian nama/email, paginasi, dan `total` dihitung dari
  himpunan siswa tersebut (bukan hanya yang sudah mengerjakan);
- `class_id` diteruskan dari service (`AssignmentDetail.ClassID`) ke repository,
  sehingga guru tetap hanya melihat kelas milik tugasnya.

**b. Perbaikan bug relasi GORM**

`TeacherSubmissionRow.Answers` diberi tag `gorm:"-"`. Sebelumnya endpoint detail
pengerjaan guru gagal 500 setiap kali dipanggil.

### Metrik (dihitung server dari `ActivityEvent`)

| Metrik | Cara hitung |
|---|---|
| `paste_ratio` | karakter `paste` + `drop` ÷ karakter seluruh jawaban (0–1, maksimal 1) |
| `paste_count` / `paste_chars` | jumlah aktivitas tempel / total karakternya |
| `typing_cpm` | karakter `type` ÷ menit aktif mengetik (jeda antar `type` dibatasi 5 detik) |
| `delete_ratio` | karakter `delete` ÷ karakter `type` |
| `long_pauses` | jeda antar aktivitas > 60 detik |
| `tab_leaves` | `tab_hidden` + `blur` |
| `tab_hidden_seconds` | durasi `tab_hidden` → `tab_visible` |
| `tab_leave_before_paste` | ada `tab_hidden`/`blur` ≤ 30 detik sebelum `paste` |
| `level` | `paste_ratio×100` > `paste_high` → `tinggi`; > `paste_medium` → `sedang`; selain itu `rendah` |
| `level_reason` | kalimat netral ("Sebagian besar teks jawaban ditempel.", dst.) |

Event selalu diurutkan berdasarkan `seq` (bukan waktu browser), dan pengambilan
metrik dilakukan sekaligus untuk satu halaman (`IN`), bukan per baris.

### Otorisasi

- Endpoint daftar memeriksa `CheckAssignmentOwnership` sebelum query apa pun.
- Endpoint detail memeriksa pemilik tugas dari `AssignmentID` pengerjaan.
- Bukan pemilik → `403 FORBIDDEN`; tugas/pengerjaan tidak ada → `404` dengan kode
  `ASSIGNMENT_NOT_FOUND` / `SUBMISSION_NOT_FOUND`; filter status tidak dikenal →
  `400 VALIDATION_ERROR`.
- `answer_key` tidak ikut dikirim pada detail pengerjaan guru.

### Bukti pengujian

- **Integration test baru** `TestListAssignmentSubmissions_Integration`:
  3 siswa (sudah mengumpulkan, sedang mengerjakan, belum mulai), urutan nama,
  `submission_id` null untuk yang belum mulai, filter `not_started`/`submitted`,
  pencarian email, paginasi, dan kelas lain kosong.
- **Integration test baru** `TestFindTeacherSubmission_Integration`:
  identitas siswa/tugas/kelas/mapel, ambang `paste_high`/`paste_medium`, dua
  jawaban terurut, dan `gorm.ErrRecordNotFound` untuk ID palsu. **Test inilah
  yang menemukan bug GORM di atas.**
- **Integration test baru** `TestSubmissionMetricAggregates_Integration`:
  event terkelompok dan terurut `seq`, jumlah karakter jawaban per pengerjaan,
  serta pemanggilan dengan daftar kosong tetap aman.
- **Unit test baru** `TestTeacherService_ListAssignmentSubmissions_IncludesNotStartedStudents`:
  `class_id` diteruskan ke repository, baris `not_started` punya
  `submission_id` null dan indikator nol.
- Unit test lama `TestCompute_*` (8 test) memastikan level `tinggi`/`sedang`/
  `rendah`, `tab_leaves`, `tab_hidden_seconds`, `delete_ratio`, `long_pauses`,
  urutan `seq`, dan fallback `payload.text`.

---

## 4. Berkas yang Disentuh

### Baru (pekerjaan BE-12/BE-15 yang sudah ada di working tree)

| Berkas | Isi |
|---|---|
| `backend/internal/analytics/metrics.go` | perhitungan metrik + level |
| `backend/internal/analytics/metrics_test.go` | 8 unit test metrik |
| `backend/internal/dto/student_workspace.go` | DTO workspace, simpan jawaban, detail pengerjaan siswa |
| `backend/internal/dto/teacher_monitoring.go` | DTO daftar & detail monitoring guru |
| `backend/internal/handler/teacher_monitoring_handler.go` | 2 handler monitoring |
| `backend/internal/repository/student_workspace_repository.go` | query workspace & simpan jawaban |
| `backend/internal/repository/teacher_monitoring_repository.go` | query monitoring + agregasi metrik |
| `backend/internal/service/teacher_monitoring_service.go` | orkestrasi monitoring |
| `backend/internal/router/workspace_monitoring_routes_test.go` | uji penjaga peran route |
| `bruno/.../3.4 Monitoring/*`, `bruno/.../4. Siswa/8-10.*` | koleksi manual |

### Baru (ditambahkan pada sesi ini)

| Berkas | Isi |
|---|---|
| `backend/internal/repository/teacher_monitoring_repository_integration_test.go` | 3 integration test + fixture kelas 3 siswa |
| `backend/internal/repository/student_workspace_repository_integration_test.go` | 2 integration test workspace |
| `LAPORAN_BE12_BE15.md` | laporan ini |

### Diubah pada sesi ini

| Berkas | Perubahan |
|---|---|
| `backend/internal/repository/teacher_monitoring_repository.go` | daftar dari `ClassStudent` + `LEFT JOIN Submission`, `SubmissionID *int64`, tag `gorm:"-"` pada `Answers` |
| `backend/internal/repository/teacher_repository.go` | signature `ListAssignmentSubmissions` menerima `classID` |
| `backend/internal/dto/teacher_monitoring.go` | `SubmissionID *int64` (null untuk `not_started`) |
| `backend/internal/service/teacher_monitoring_service.go` | kirim `detail.ClassID`, lewati metrik untuk baris tanpa submission |
| `backend/internal/service/teacher_service_test.go` | mock signature + unit test `not_started` |
| `backend/internal/handler/teacher_handler_test.go` | DTO `submission_id` menjadi pointer |
| `bruno/LearnTrace API/3. Guru/3.4 Monitoring/{1,2}. *.bru` | dokumentasi baris `not_started` + variabel environment diperbaiki |
| `bruno/LearnTrace API/3. Guru/3.4 Monitoring/folder.yml` | ditulis ulang: metadata `info`/`seq`, isi tabel, rumus metrik, aturan level |
| `bruno/LearnTrace API/4. Siswa/{8,9,10}. *.bru` | variabel environment diperbaiki |
| `bruno/LearnTrace API/4. Siswa/folder.yml` | status BE-12 → selesai, daftar request 8–10, alur pengerjaan |
| `bruno/LearnTrace API/3. Guru/folder.yml` | daftar endpoint & status monitoring diperbarui |
| `bruno/LearnTrace API/opencollection.yml` | ringkasan koleksi diperbarui |
| `bruno/LearnTrace API/3. Guru/3.3 Tugas/*`, `4. Siswa/1..7` | nama variabel diseragamkan (`BaseUrl`, `guruToken`) |

---

## 5. Hasil Verifikasi

```bash
cd backend
go build ./...     # OK
go vet ./...       # OK
go test ./...      # OK (integration test di-skip tanpa TEST_MYSQL_DSN)

TEST_MYSQL_DSN="root@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True" \
  go test ./...    # OK, seluruh integration test berjalan ke MariaDB nyata
```

Status per paket: `analytics`, `handler`, `middleware`, `repository`, `router`,
`service`, `migrations`, `pkg/jwt`, `database` semuanya `ok`. Integration test
membuat database uji terpisah per test dan menghapusnya setelah selesai.

---

## 6. Dokumentasi Bruno

Seluruh endpoint BE-12 dan BE-15 punya request Bruno yang bisa langsung
dijalankan dengan environment **Local**.

| Berkas | Isi dokumentasi |
|---|---|
| `4. Siswa/8. Workspace Pengerjaan.bru` | cara memuat ulang workspace, arti `remaining_seconds`, contoh respons, dan kondisi gagal |
| `4. Siswa/9. Simpan Jawaban.bru` | aturan autosave, batas 100.000 karakter, `SUBMISSION_LOCKED` / `TIME_EXPIRED` / `CONTENT_TOO_LARGE` |
| `4. Siswa/10. Detail Pengerjaan.bru` | halaman baca-saja setelah dikumpulkan, jaminan `answer_key` tidak dikirim |
| `3. Guru/3.4 Monitoring/1. Daftar Pengerjaan Tugas.bru` | query filter/pencarian/paginasi, **baris `not_started` dengan `submission_id` null**, contoh respons |
| `3. Guru/3.4 Monitoring/2. Detail Pengerjaan.bru` | isi metrik, sumber data `ActivityEvent`, otorisasi guru |
| `3. Guru/3.4 Monitoring/folder.yml` | ringkasan BE-15: isi tabel, rumus 9 metrik, aturan level, catatan netral |
| `4. Siswa/folder.yml` | status BE-10..BE-14 (BE-12 kini "selesai"), daftar request 1–10, alur pengerjaan end-to-end |
| `3. Guru/folder.yml` | daftar endpoint guru yang benar-benar ada (termasuk 3.4 Monitoring); sisa yang belum hanya BE-16..BE-18 |
| `opencollection.yml` | ringkasan koleksi tidak lagi menyebut monitoring/pengerjaan "belum dibuat" |

### Perbaikan variabel environment

Environment `Local` hanya mendefinisikan `BaseUrl`, `adminToken`, `guruToken`,
`siswaToken`. Request baru sebelumnya memakai nama lain, sehingga URL/token tidak
terisi dan request gagal `401 INVALID_TOKEN_FORMAT`. Semua sudah diseragamkan:

- `{{base_url}}` → `{{BaseUrl}}`
- `{{teacher_token}}` → `{{guruToken}}`
- `{{baseUrl}}` → `{{BaseUrl}}`

Penyesuaian ini juga diterapkan pada request lain yang memakai nama lama
(`3.3 Tugas/*` dan `4. Siswa/1..7`) supaya satu koleksi konsisten dapat
dijalankan. Tidak ada lagi variabel yang tidak terdefinisi di koleksi
`LearnTrace API`.

## 7. Cara Mencoba Manual (Bruno)

Prasyarat: `go run ./cmd/migrate fresh`, `go run ./cmd/migrate seed`,
`go run ./cmd/server`, lalu login untuk mengambil `teacher_token` dan `siswa_token`.

1. Siswa: `4. Siswa/8. Workspace Pengerjaan` → catat `answer_id`.
2. Siswa: `4. Siswa/9. Simpan Jawaban` → ubah `content`, kirim, ulangi request
   (autosave aman).
3. Siswa: `4. Siswa/10. Detail Pengerjaan` → pastikan jawaban tersimpan dan tidak
   ada `answer_key`.
4. Guru: `3. Guru/3.4 Monitoring/1. Daftar Pengerjaan Tugas` → coba filter
   `status=not_started`, `status=submitted`, `search=<nama/email>`.
5. Guru: `3. Guru/3.4 Monitoring/2. Detail Pengerjaan` → periksa `metrics`,
   `level`, dan `level_reason`.

---

## 8. Catatan dan Tindak Lanjut

1. **Kontrak `submission_id` berubah menjadi nullable.** `GET
   /teacher/assignments/:id/submissions` kini mengirim `"submission_id": null`
   untuk siswa yang belum mulai. Tipe `TeacherSubmissionRow` di
   `frontend/src/lib/types.ts` masih `submission_id: number`, dan
   `MonitoringPage.tsx` memakai `key={submission.submission_id}` — perlu
   disesuaikan pada task FE-15 agar tidak muncul peringatan *duplicate key*.
2. **Skala `paste_ratio`.** Nilai dikirim sebagai pecahan 0–1 (mis. `0.85`),
   sementara `paste_high`/`paste_medium` tersimpan dalam persen 0–100. Frontend
   sudah mengalikannya 100, jadi tampilan persen benar; jangan mengubah salah
   satu sisi tanpa mengubah yang lain.
3. **Kemiripan antar siswa tidak dihitung** (memang di luar P0).
4. **Integration test butuh `TEST_MYSQL_DSN`.** Tanpa variabel itu test di-skip,
   jadi jalur SQL baru tidak ikut terverifikasi di CI kecuali variabel disetel.
5. Pekerjaan ini tidak menyentuh BE-13/BE-16: penilaian, replay, dan linimasa
   tetap menjadi task terpisah.
