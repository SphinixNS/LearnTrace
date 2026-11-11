# Rencana Tugas P0 — LearnTrace

> **Target:** demo inti, yaitu alur **Admin menyiapkan data → Guru membuat tugas → Siswa mengerjakan → aktivitas tercatat → Guru meninjau dan menilai**.
> **Tim:** 5 orang — 2 backend, 3 frontend.
> **Cara kerja:** backend dan frontend berjalan paralel sejak awal. Bentuk API disepakati lebih dulu, frontend boleh memakai data contoh sementara yang bentuknya sama dengan API.
> **Acuan:** `project_brief.md` (v4) dan `LAPORAN_STATUS_PROJECT.md`.
> **Catatan:** dokumen ini menggantikan daftar tugas lama untuk pelaksanaan P0. `TASKS_BACKEND.md` dan `TASKS_FRONTEND.md` lama disimpan sebagai arsip, bukan acuan kerja.

---

## 0. Cara memakai daftar ini

- Satu task = satu hasil yang bisa dilihat atau dicoba. Bukan satu baris pekerjaan kecil.
- ID task: `BE-01` sampai `BE-18` untuk backend, `FE-01` sampai `FE-16` untuk frontend.
- Setiap task berisi:
  1. **Tujuan sederhana** — untuk apa task ini dibuat.
  2. **Alamat API yang dibuat** (backend) atau **alamat API yang dipakai** (frontend).
  3. **Hal yang harus diperhatikan** — aturan dan kesalahan yang harus ditangani.
  4. **Cara memastikan selesai** — bukti bahwa task benar-benar selesai.
- Kolom **Dikerjakan oleh** adalah slot. Ganti `Backend 1`, `Backend 2`, `Frontend 1`, `Frontend 2`, `Frontend 3` dengan nama asli sebelum dibagikan.
- **Bisa dimulai setelah** menunjukkan task yang harus selesai lebih dulu. Task lain boleh dikerjakan paralel.
- Istilah asing dijelaskan saat pertama muncul:
  - **API / alamat API** = jalur penghubung antara tampilan dan database.
  - **Isi permintaan** = data yang dikirim aplikasi ke server.
  - **Isi jawaban** = data yang dikirim server kembali ke aplikasi.
  - **Tanda login (token)** = tanda pengenal yang dikirim setiap kali meminta data setelah login.
  - **Middleware / penjaga akses** = pemeriksa sebelum permintaan diproses.

**Kamus kecil:**
- **JSON** — bentuk data terstruktur, contoh `{ "nama": "Andi" }`.
- **Payload / isi data** — bagian data yang menjelaskan satu aktivitas, misalnya teks yang ditempel.
- **Migrasi** — file yang membuat atau mengubah tabel database.
- **Seeder** — pengisi data contoh.
- **Hook** — fungsi bantu di React untuk memakai state atau efek.
- **localStorage / sessionStorage** — penyimpanan kecil di browser. `localStorage` tetap ada setelah tab ditutup; `sessionStorage` hilang saat tab ditutup.
- **PR (pull request)** — permintaan menggabungkan kode ke cabang utama.
- **CORS** — aturan izin agar halaman frontend boleh memanggil backend.
- **Hash / bcrypt** — cara menyimpan password dalam bentuk acak, bukan teks asli.
- **Index** — penanda di database agar pencarian data lebih cepat.
- **ISO 8601** — format tanggal standar, contoh `2026-11-10T23:59:00+07:00`.
- **Commit** — menyimpan perubahan ke Git.

### Aturan "selesai" untuk semua task

**Backend:**
- Alamat API bisa dicoba lewat Bruno atau Postman.
- Test inti lulus: `go test ./...`.
- Tidak ada data rahasia (password asli, kunci API) yang ikut dikembalikan.
- Kesalahan diuji, bukan hanya jalur sukses.

**Frontend:**
- Halaman memakai data dari API, bukan dari `frontend/src/app/data.ts`.
- Ada keadaan **sedang memuat**, **tidak ada data**, dan **gagal memuat, coba lagi**.
- `npm run build` dan `npm run lint` lulus.
- Refresh halaman tidak menghilangkan sesi login.

**Bersama:**
- Tidak ada konten jawaban siswa yang masuk ke log server atau dikirim ke layanan AI.
- Perubahan bentuk API harus langsung dicatat di dokumen ini agar tidak ada yang tertinggal.

---

## 1. Kondisi awal — jangan dikerjakan ulang

| Bagian | Kondisi sekarang |
|---|---|
| Login backend | **Sudah ada** `POST /api/v1/auth/login`: cek password acak (bcrypt), tolak akun nonaktif, keluarkan tanda login (JWT) 24 jam, kembalikan `must_change_password` |
| Fondasi backend | Sudah ada: pengaturan `.env`, koneksi MySQL/GORM, pembuat tabel (migrasi), pengisi data contoh (seeder), penjaga akses, CORS, format jawaban seragam |
| Tabel database | 19 tabel dan model sudah dibuat: `User`, `Admin`, `Teacher`, `Student`, `Class`, `Subject`, `ClassStudent`, `TeacherSubject`, `ClassSubject`, `Assignment`, `Question`, `Submission`, `Answer`, `ActivityEvent`, `AnalysisSummary`, `SimilarityResult`, `AIReferenceAnswer`, `SystemSetting`, `AuditLog` |
| Halaman frontend | Semua layar 3 peran sudah ada: login, ganti password, 9 halaman siswa, 11 halaman guru, 8 halaman admin, 403/404/sesi berakhir |
| Komponen tampilan | Sudah ada: tombol, kartu, tabel, modal, toast, badge, keadaan memuat/kosong/gagal |
| Test backend | `go test ./...` lulus untuk handler, middleware, JWT, service, dan migrasi |

**Yang belum ada dan menjadi isi dokumen ini:**
- Sambungan frontend ke backend (belum ada satu pun permintaan HTTP).
- Penyimpanan tanda login dan pemulihan sesi.
- Hampir semua alamat API bisnis: admin, guru, siswa, aktivitas, penilaian, ekspor.
- Pencatatan aktivitas mengetik, menempel, dan berpindah tab.
- Aturan database yang mencegah data dobel.
- Replay dan linimasa dari data sungguhan.
- CodeMirror untuk soal Kode dan Query.
- Penilaian otomatis jawaban singkat.

---

## 2. Batas scope

### 2.1 Masuk P0

- Login, ganti password, sesi, dan penjagaan halaman per peran.
- Admin: akun pengguna, kelas dan anggotanya, mapel, penautan mapel-guru ke kelas, dashboard ringkas.
- Guru: kelas hanya-baca, membuat/mengubah draf tugas, soal 4 jenis, menerbitkan, menutup, memantau status.
- Siswa: daftar tugas, persetujuan pencatatan, mengerjakan, simpan otomatis, kumpulkan, melihat hasil.
- Pencatatan aktivitas: mengetik, menghapus, menempel, menjatuhkan teks, keluar/masuk tab, pindah soal, mulai, kumpulkan.
- Metrik dan level indikator di backend.
- Replay pengetikan dan linimasa sesi.
- Penilaian manual, feedback, penilaian otomatis jawaban singkat.
- Ekspor nilai CSV.
- CodeMirror 6 untuk soal Kode dan Query.
- Data contoh yang cukup untuk demo.

### 2.2 Di luar P0

- Kemiripan antar siswa (n-gram/Jaccard).
- Referensi jawaban AI dan ringkasan proses AI.
- Log Audit dan Pengaturan Sistem.
- Impor CSV akun dan keanggotaan.
- CI, Docker, dan deployment.
- Test otomatis end-to-end di browser.

### 2.3 Keputusan yang sudah disepakati

| Hal | Keputusan |
|---|---|
| Durasi | 2 minggu (10 hari kerja) |
| Tim | 5 orang: 2 backend, 3 frontend |
| Cara kerja | Kontrak API dulu, frontend paralel memakai data contoh berbentuk sama |
| Pengujian | Test inti: login, izin per peran, urutan aktivitas, penilaian otomatis, ekspor CSV, build dan lint frontend |
| Pengaman | Checkpoint hari ke-6. Kalau meleset, daftar potong di §4.3 berlaku |

---

## 3. Aturan umum API

### 3.1 Alamat dasar

- Saat pengembangan: `http://localhost:8080/api/v1`
- Frontend memanggil lewat perantara Vite (`/api`) agar tidak terkena masalah CORS.

### 3.2 Bentuk jawaban seragam

Semua jawaban memakai bentuk berikut:

```json
{
  "success": true,
  "message": "Data berhasil diambil",
  "data": {}
}
```

Kalau gagal:

```json
{
  "success": false,
  "message": "Email sudah dipakai akun lain",
  "error": "EMAIL_ALREADY_USED"
}
```

- `message` ditulis dalam bahasa Indonesia dan boleh langsung ditampilkan ke pengguna.
- `error` adalah kode singkat untuk diprogram di frontend.
- `data` boleh kosong untuk aksi yang tidak mengembalikan data.

### 3.3 Tanda login

- Setelah login, frontend menyimpan `data.token`.
- Setiap permintaan ke alamat yang butuh login mengirim header:

```
Authorization: Bearer <token>
```

- Kalau tanda login tidak ada, salah, atau kedaluwarsa, server membalas `401`.
- Tidak ada alamat logout di server. Logout cukup menghapus tanda login di browser.

### 3.4 Peran

| Peran di API | Sebutan di layar |
|---|---|
| `admin` | Admin |
| `teacher` | Guru |
| `student` | Siswa |

### 3.5 Status yang dipakai

| Data | Nilai | Arti |
|---|---|---|
| Tugas | `draft` | Masih disusun, belum terlihat siswa |
| Tugas | `published` | Sudah terbit, siswa bisa mengerjakan |
| Tugas | `closed` | Ditutup, siswa tidak bisa mulai lagi |
| Pengerjaan | `not_started` | Belum mulai (biasanya belum ada baris pengerjaan) |
| Pengerjaan | `in_progress` | Sedang dikerjakan |
| Pengerjaan | `submitted` | Sudah dikumpulkan, menunggu nilai |
| Pengerjaan | `graded` | Sudah dinilai |
| Tampilan tugas siswa | `not_started` | Belum mulai |
| Tampilan tugas siswa | `in_progress` | Sedang dikerjakan |
| Tampilan tugas siswa | `submitted` | Sudah dikumpulkan |
| Tampilan tugas siswa | `graded` | Sudah dinilai |
| Tampilan tugas siswa | `closed` | Ditutup sebelum dikerjakan |
| Indikator | `rendah`, `sedang`, `tinggi` | Tingkat indikator tempelan |

### 3.6 Jenis soal

| Nilai di API | Sebutan di layar | Editor |
|---|---|---|
| `essay` | Essay | Kotak teks biasa |
| `code` | Kode | CodeMirror |
| `query` | Query | CodeMirror mode SQL |
| `short` | Jawaban Singkat | Satu baris |

### 3.7 Jenis aktivitas yang dicatat

`type`, `delete`, `paste`, `drop`, `blur`, `focus`, `tab_hidden`, `tab_visible`, `session_start`, `question_switch`, `submit`.

### 3.8 Daftar halaman

- `page` dimulai dari 1.
- `limit` bawaan 20, paling banyak 100.
- Jawaban daftar memakai bentuk:

```json
{
  "items": [],
  "page": 1,
  "limit": 20,
  "total": 0
}
```

### 3.9 Waktu

- Semua waktu dikirim dalam bentuk ISO 8601 dengan zona waktu, contoh `2026-11-10T23:59:00+07:00`.
- Waktu aktivitas ditentukan server, bukan jam browser.

### 3.10 Kode kesalahan umum

| Kode | Arti |
|---|---|
| `VALIDATION_ERROR` | Ada isian yang kosong atau formatnya salah |
| `MISSING_TOKEN` | Permintaan tidak membawa tanda login |
| `INVALID_TOKEN` | Tanda login tidak sah |
| `TOKEN_EXPIRED` | Tanda login sudah kedaluwarsa |
| `SESSION_REVOKED` | Tanda login lama tidak berlaku setelah password direset/diubah |
| `UNAUTHENTICATED` | Pengguna belum dikenali |
| `FORBIDDEN` | Pengguna tidak punya hak untuk data ini |
| `NOT_FOUND` | Data yang diminta tidak ada |
| `CONFLICT` | Data bertentangan dengan aturan |
| `INTERNAL_SERVER_ERROR` | Kesalahan tak terduga di server |

Kode khusus di setiap task berlaku di samping kode umum ini.

---

## 4. Urutan, pembagian, dan pengaman

### 4.1 Slot penanggung jawab

| Slot | Fokus utama |
|---|---|
| Backend 1 | Aturan database, login, aktivitas, metrik, replay, penilaian |
| Backend 2 | Admin, kelas, mapel, tugas guru, alur siswa, ekspor, data contoh |
| Frontend 1 | Fondasi API, sesi, login, halaman admin pengguna dan mapel |
| Frontend 2 | Halaman admin kelas, guru, monitoring, halaman Tinjau |
| Frontend 3 | Halaman siswa, workspace, pencatat aktivitas, CodeMirror |

### 4.2 Peta 10 hari

| Hari | Backend 1 | Backend 2 | Frontend 1 | Frontend 2 | Frontend 3 |
|---|---|---|---|---|---|
| 1 | BE-01 | BE-01 (bareng) | FE-01 | FE-04 | FE-04 |
| 2 | BE-02 | BE-03 | FE-02 | FE-06 | FE-13 |
| 3 | BE-05 | BE-04 | FE-02 lanjut | FE-07 | FE-13 lanjut |
| 4 | BE-06 | BE-08 | FE-03 | FE-07 lanjut | FE-14 |
| 5 | BE-14 (data uji) | BE-09 | FE-05 | FE-07 selesai | FE-14 lanjut |
| 6 | **Checkpoint** BE-15 | BE-07, BE-10 | FE-08 | FE-09 | FE-15 |
| 7 | BE-16 | BE-11, BE-12 | FE-08 lanjut | FE-10 | FE-15 lanjut |
| 8 | BE-17 | BE-13, BE-18 | Bantu integrasi | FE-11, FE-12 | FE-16 |
| 9 | BE-17 lanjut | Perbaikan | Bantu integrasi | FE-16 | FE-16 lanjut |
| 10 | Perbaikan | Perbaikan | Perbaikan | Perbaikan | Demo end-to-end |

Catatan:
- Hari 1–2, Backend 1 dan Backend 2 mengerjakan BE-01 bersama karena semua task backend bergantung pada aturan database.
- Beberapa task backend boleh dimulai memakai data uji sebelum task prasyaratnya selesai. Contoh: BE-14 dikerjakan dengan pengerjaan contoh, lalu diintegrasikan setelah BE-11 selesai. Tulis di PR kalau memakai cara ini.
- Frontend boleh memakai data contoh sementara, asalkan bentuk datanya sama dengan kontrak API. Data contoh itu wajib dibuang saat task terkait selesai.
- Halaman yang belum punya API tidak perlu ditunggu; kerjakan bagian tampilan dan pemuatan datanya lebih dulu.

### 4.3 Checkpoint hari ke-6 dan daftar potong

**Yang harus sudah jalan pada akhir hari ke-6:**
- BE-01, BE-02, BE-03, BE-04, BE-05 selesai.
- Login dari frontend memakai API sungguhan.
- Admin bisa membuat kelas, mapel, guru, dan siswa.
- Guru bisa menyimpan tugas sebagai draf.
- Frontend 1 dan 2 sudah bisa menampilkan data admin dari API.

**Kalau checkpoint tidak tercapai, potong dengan urutan ini:**
1. CodeMirror → kembali ke kotak teks biasa.
2. Penilaian otomatis jawaban singkat → guru menilai manual.
3. Ekspor CSV → nilai ditampilkan di layar.
4. Linimasa sesi → replay saja.
5. Dashboard ringkas → daftar sederhana.
6. Ubah tugas setelah terbit → kunci total setelah terbit.

Keputusan potong diambil oleh Backend 1 dan Frontend 1 di akhir hari ke-6, lalu dicatat di dokumen ini.

---

## 5. Task backend

### BE-01 — Aturan database yang mencegah data dobel

**Dikerjakan oleh:** Backend 1 dan Backend 2 (bareng)
**Bisa dimulai setelah:** tidak ada

**Tujuan sederhana:** Database diberi aturan agar data penting tidak bisa dobel atau rusak. Tanpa ini, satu siswa bisa masuk dua kelas, satu jawaban bisa punya dua baris, dan urutan aktivitas bisa kacau.

**Alamat API yang dibuat:** tidak ada. Task ini hanya mengubah tabel dan aturan database.

**Yang dikerjakan:**

1. Hapus cara lama yang menyembunyikan data terhapus (`deleted_at` dan `gorm.DeletedAt`) dari `Assignment`, `Class`, `Subject`, dan `Question`.
2. Tambahkan aturan **tidak boleh dobel** pada:
   - `Submission(assignment_id, student_id)` — satu siswa satu pengerjaan per tugas.
   - `Answer(submission_id, question_id)` — satu jawaban per soal per pengerjaan.
   - `ActivityEvent(submission_id, seq)` — nomor urut aktivitas tidak boleh sama.
   - `Question(assignment_id, order_no)` — nomor soal tidak boleh sama dalam satu tugas.
   - `ClassSubject(class_id, subject_id)` — satu mapel satu guru per kelas.
   - `TeacherSubject(teacher_id, subject_id)` — satu guru satu mapel.
   - `AIReferenceAnswer(question_id, model)` — satu referensi per model per soal.
   - `SimilarityResult(answer_id_a, answer_id_b)` — satu pasangan tidak dihitung dua kali.
3. Tambahkan hubungan gabungan `ClassSubject(teacher_id, subject_id)` ke `TeacherSubject(teacher_id, subject_id)`, supaya guru tidak bisa ditautkan ke mapel yang bukan mapelnya.
4. Ubah kolom `ActivityEvent.payload` dan `Question.alt_keywords` menjadi tipe JSON yang benar, bukan teks biasa.
5. Ubah `ActivityEvent.created_at` menjadi `DATETIME(3)` agar urutan dalam detik yang sama tetap bisa dibedakan.
6. Tambahkan pemeriksaan nilai yang sah:
   - `User.role` hanya `admin`, `teacher`, `student`.
   - `Assignment.status` hanya `draft`, `published`, `closed`.
   - `Submission.status` hanya `not_started`, `in_progress`, `submitted`, `graded`.
   - `Question.type` hanya `essay`, `code`, `query`, `short`.
7. Tambahkan index untuk pencarian yang sering dipakai:
   - `Submission(assignment_id, status)`
   - `ActivityEvent(submission_id, type)`
   - `Answer(submission_id)`
8. Amankan perintah `migrate fresh`: hanya boleh jalan kalau `APP_ENV=development`, atau kalau sengaja memakai penanda `--force`.

**Hal yang harus diperhatikan:**
- Perubahan ini memakai migrasi baru; jangan mengubah file migrasi lama yang sudah dijalankan orang lain.
- Setelah task ini selesai, semua anggota tim menjalankan `go run ./cmd/migrate fresh` **satu kali** agar aturan baru terpasang. Data lokal akan kembali ke data contoh.
- Jangan menjalankan `fresh` di database yang datanya masih dibutuhkan.

**Cara memastikan selesai:**
- Mencoba memasukkan siswa yang sama ke dua kelas ditolak database.
- Mencoba memasukkan dua jawaban untuk soal yang sama dalam satu pengerjaan ditolak.
- Mencoba memasukkan dua aktivitas dengan `seq` yang sama ditolak.
- Mencoba menautkan guru ke mapel yang bukan mapelnya ditolak.
- `go run ./cmd/migrate fresh` selesai tanpa error.
- `go test ./...` lulus.

---

### BE-02 — Mengelola akun pengguna (guru & siswa)

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-01 dan login selesai

**Tujuan sederhana:** Admin bisa melihat daftar akun, menambah guru/siswa, mengubah datanya, menonaktifkan akun, dan membuat password baru. Ini fondasi supaya guru dan siswa punya akun untuk masuk.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/users` | Admin | Parameter opsional: `role` (`teacher`/`student`), `search` (nama/email), `status` (`active`/`inactive`), `page`, `limit` | `data.items[]` berisi `id`, `name`, `email`, `role`, `is_active`, `must_change_password`, `class_id`, `class_name`, `subject_id`, `subject_name`; ditambah `data.total`, `data.page`, `data.limit` |
| 2 | GET | `/api/v1/admin/users/:id` | Admin | Tidak ada | Satu data pengguna dengan field yang sama seperti daftar |
| 3 | GET | `/api/v1/admin/user-options` | Admin | Tidak ada | `data.classes[]` (`id`, `name`) dan `data.subjects[]` (`id`, `name`) untuk mengisi pilihan di form |
| 4 | POST | `/api/v1/admin/users` | Admin | `name`, `email`, `password`, `role`; tambah `class_id` jika siswa, atau `subject_id` jika guru | Data pengguna yang baru dibuat |
| 5 | PUT | `/api/v1/admin/users/:id` | Admin | `name`, `email`, `class_id`, `subject_id`; peran tidak boleh diubah | Data pengguna setelah diubah |
| 6 | PATCH | `/api/v1/admin/users/:id/status` | Admin | `is_active` (`true` atau `false`) | Status terbaru pengguna |
| 7 | POST | `/api/v1/admin/users/:id/reset-password` | Admin | Tidak ada | `data.temporary_password` dan penanda bahwa pengguna wajib mengganti password saat login |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `VALIDATION_ERROR` | Ada isian yang kosong atau formatnya salah |
| `FORBIDDEN` | Yang membuka bukan admin |
| `USER_NOT_FOUND` | Nomor pengguna tidak ada |
| `EMAIL_ALREADY_USED` | Email sudah dipakai akun lain |
| `CLASS_REQUIRED` | Akun siswa dibuat tanpa memilih kelas |
| `SUBJECT_REQUIRED` | Akun guru dibuat tanpa memilih mapel |
| `STUDENT_ALREADY_HAS_CLASS` | Siswa yang dibuat sudah punya kelas; arahkan admin memakai fitur "pindahkan" |
| `ROLE_NOT_ALLOWED` | Mencoba membuat akun admin baru |

**Yang harus diperhatikan:**
- Akun tidak dihapus, hanya dinonaktifkan agar nilai dan riwayatnya tetap ada.
- Password disimpan dalam bentuk acak, bukan teks asli.
- Akun admin tidak dibuat lewat halaman ini; admin sudah disiapkan lewat data contoh.
- Mengubah kelas/mapel lewat alamat nomor 5 harus mengikuti aturan yang sama seperti saat membuat akun.
- Semua alamat hanya boleh dibuka admin.

**Cara memastikan selesai:**
- Admin bisa menambah guru dan siswa, lalu akun itu bisa login.
- Siswa yang sudah punya kelas ditolak saat dibuat ulang, dengan pesan yang mengarahkan ke fitur pindahkan.
- Akun yang dinonaktifkan tidak bisa login.
- Daftar pengguna bisa dicari dan disaring.
- `go test ./...` lulus.

---

### BE-03 — Mengelola kelas dan anggotanya

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-02

**Tujuan sederhana:** Admin bisa membuat kelas, melihat isi kelas, memasukkan siswa, memindahkan siswa, mengeluarkan siswa, dan menghapus kelas yang masih kosong.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/classes` | Admin | Parameter opsional: `search`, `page`, `limit` | `data.items[]` berisi `id`, `name`, `student_count`, `subject_count`, `created_at`; ditambah `data.total`, `data.page`, `data.limit` |
| 2 | POST | `/api/v1/admin/classes` | Admin | `name` | Data kelas yang baru dibuat |
| 3 | GET | `/api/v1/admin/classes/:id` | Admin | Tidak ada | Data kelas, `students[]` (`id`, `name`, `email`, `is_active`), dan `subjects[]` (`class_subject_id`, `subject_id`, `subject_name`, `teacher_id`, `teacher_name`) |
| 4 | PUT | `/api/v1/admin/classes/:id` | Admin | `name` | Data kelas setelah diubah |
| 5 | DELETE | `/api/v1/admin/classes/:id` | Admin | Tidak ada | Pesan berhasil |
| 6 | POST | `/api/v1/admin/classes/:id/students` | Admin | `student_id`, `move` (`true`/`false`) | Data keanggotaan yang baru |
| 7 | DELETE | `/api/v1/admin/classes/:id/students/:studentId` | Admin | Tidak ada | Pesan berhasil |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `CLASS_NOT_FOUND` | Kelas tidak ada |
| `CLASS_NAME_ALREADY_USED` | Nama kelas sudah dipakai |
| `CLASS_NOT_EMPTY` | Kelas masih berisi siswa atau sudah punya tugas |
| `STUDENT_NOT_FOUND` | Siswa tidak ada |
| `STUDENT_ALREADY_IN_THIS_CLASS` | Siswa sudah berada di kelas ini |
| `STUDENT_ALREADY_HAS_CLASS` | Siswa sudah punya kelas lain dan `move` bernilai `false` |
| `VALIDATION_ERROR` | Nama kelas kosong atau isian lain tidak sah |

**Yang harus diperhatikan:**
- Satu siswa hanya boleh berada di satu kelas.
- Kalau siswa sudah punya kelas lain dan `move` bernilai `true`, pindahkan siswa. Kalau `false`, tolak dan minta konfirmasi.
- Kelas yang masih berisi siswa atau sudah punya tugas tidak boleh dihapus; beri pesan yang jelas.
- Nama kelas tidak boleh sama.
- Hanya admin yang boleh mengakses.

**Cara memastikan selesai:**
- Kelas baru muncul di daftar.
- Siswa bisa dipindahkan dari Kelas A ke Kelas B dan hanya muncul di satu kelas.
- Menghapus kelas yang masih berisi siswa ditolak dengan pesan yang mudah dimengerti.
- `go test ./...` lulus.

---

### BE-04 — Mengelola mapel dan penautan guru

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-02

**Tujuan sederhana:** Admin bisa membuat mapel, menghubungkan mapel dengan guru, lalu menautkan mapel dan guru tersebut ke sebuah kelas.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/subjects` | Admin | Parameter opsional: `search`, `page`, `limit` | `data.items[]` berisi `id`, `name`, `teacher_count`, `class_count`; ditambah `data.total`, `data.page`, `data.limit` |
| 2 | POST | `/api/v1/admin/subjects` | Admin | `name` | Data mapel yang baru dibuat |
| 3 | GET | `/api/v1/admin/subjects/:id` | Admin | Tidak ada | Data mapel dan `teachers[]` (`id`, `name`, `class_count`) |
| 4 | PUT | `/api/v1/admin/subjects/:id` | Admin | `name` | Data mapel setelah diubah |
| 5 | DELETE | `/api/v1/admin/subjects/:id` | Admin | Tidak ada | Pesan berhasil |
| 6 | GET | `/api/v1/admin/teachers/options` | Admin | Tidak ada | `data.teachers[]` (`id`, `name`, `subject_id`, `subject_name`, `class_count`) |
| 7 | GET | `/api/v1/admin/class-subjects` | Admin | Parameter opsional: `class_id`, `page`, `limit` | `data.items[]` (`id`, `class_id`, `class_name`, `subject_id`, `subject_name`, `teacher_id`, `teacher_name`) |
| 8 | POST | `/api/v1/admin/class-subjects` | Admin | `class_id`, `subject_id`, `teacher_id` | Data penautan yang baru |
| 9 | DELETE | `/api/v1/admin/class-subjects/:id` | Admin | Tidak ada | Pesan berhasil |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `SUBJECT_NOT_FOUND` | Mapel tidak ada |
| `SUBJECT_NAME_ALREADY_USED` | Nama mapel sudah dipakai |
| `SUBJECT_IN_USE` | Mapel masih dipakai di kelas atau oleh guru |
| `TEACHER_NOT_FOUND` | Guru tidak ada |
| `TEACHER_SUBJECT_MISMATCH` | Guru yang dipilih bukan pemegang mapel tersebut |
| `CLASS_SUBJECT_ALREADY_EXISTS` | Mapel sudah ditautkan ke kelas itu |
| `CLASS_SUBJECT_IN_USE` | Penautan masih punya tugas |
| `CLASS_NOT_FOUND` | Kelas tidak ada |

**Yang harus diperhatikan:**
- Satu guru hanya boleh memegang satu mapel.
- Dalam satu kelas, satu mapel hanya boleh dipegang satu guru.
- Guru yang ditautkan harus guru yang memang memegang mapel tersebut.
- Mapel yang masih dipakai tidak boleh dihapus.
- Melepas penautan yang sudah punya tugas ditolak; gunakan penutupan tugas atau biarkan penautan tetap ada.

**Cara memastikan selesai:**
- Admin bisa menautkan "Pemrograman Dasar — Budi" ke Kelas A.
- Menautkan guru lain ke mapel yang sama di kelas yang sama ditolak.
- Menautkan guru yang bukan pemegang mapel ditolak.
- Menghapus mapel yang masih dipakai ditolak dengan pesan yang jelas.
- `go test ./...` lulus.

---

### BE-05 — Melengkapi login dan keamanan sesi

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-01

**Tujuan sederhana:** Setelah login, aplikasi bisa mengambil data diri pengguna, mengganti password, dan menolak akun yang sudah dinonaktifkan. Admin juga tidak boleh lagi masuk ke halaman khusus guru.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/auth/me` | Semua yang login | Tidak ada | `id`, `name`, `email`, `role`, `is_active`, `must_change_password`; untuk siswa: `class_id`, `class_name`; untuk guru: `subject_id`, `subject_name`, `classes[]` (`id`, `name`) |
| 2 | POST | `/api/v1/auth/change-password` | Semua yang login | `old_password`, `new_password`, `new_password_confirmation` | Pesan berhasil; `must_change_password` berubah menjadi `false` |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `INVALID_OLD_PASSWORD` | Password lama salah |
| `PASSWORD_TOO_SHORT` | Password baru kurang dari 8 karakter |
| `PASSWORD_TOO_LONG` | Password baru lebih dari 72 byte |
| `PASSWORD_MISMATCH` | Konfirmasi password tidak sama |
| `ACCOUNT_INACTIVE` | Akun sudah dinonaktifkan |
| `UNAUTHENTICATED` | Tanda login tidak sah |
| `SESSION_REVOKED` | Tanda login lama tidak berlaku setelah password direset/diubah |

**Yang dikerjakan di luar alamat API:**
- Penjaga akses memeriksa `is_active` setiap permintaan, bukan hanya saat login.
- Rute guru hanya boleh dibuka `teacher`; `admin` dihapus dari daftar peran yang diizinkan.
- `must_change_password` disetel `true` saat akun dibuat dan saat password direset admin.
- Password baru disimpan dalam bentuk acak.
- Tanda login menyimpan sidik jari password. Saat password direset atau diubah, semua tanda login lama langsung ditolak (`SESSION_REVOKED`).

**Yang harus diperhatikan:**
- Tidak ada alamat logout di server. Logout cukup menghapus tanda login di browser.
- Setelah mengganti password, pengguna harus login ulang karena tanda login lama langsung tidak berlaku.
- Jangan pernah mengembalikan `password_hash` ke aplikasi.

**Cara memastikan selesai:**
- Login, lalu `GET /auth/me` mengembalikan data diri yang benar.
- Ganti password berhasil, lalu login dengan password baru berhasil dan password lama gagal.
- Akun yang dinonaktifkan ditolak walau masih memegang tanda login lama.
- Akun admin membuka alamat guru mendapat `403`.
- `go test ./...` lulus.

---

### BE-06 — Dashboard admin

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-02, BE-03, BE-04

**Tujuan sederhana:** Admin punya satu alamat untuk mengambil angka ringkas: jumlah pengguna, kelas, mapel, dan peringatan data yang belum lengkap.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/dashboard` | Admin | Tidak ada | `total_users`, `total_teachers`, `total_students`, `total_classes`, `total_subjects`, `active_users`, `inactive_users`, `warnings[]`, `recent_users[]` |

**Keterangan isi jawaban:**
- `warnings[]` berisi `code` dan `message`, contoh:
  - `STUDENTS_WITHOUT_CLASS` — ada siswa yang belum masuk kelas.
  - `TEACHERS_WITHOUT_SUBJECT` — ada guru yang belum punya mapel.
  - `CLASSES_WITHOUT_SUBJECT` — ada kelas yang belum punya mapel.
- `recent_users[]` berisi 5 akun terbaru: `id`, `name`, `role`, `created_at`.

**Yang harus diperhatikan:**
- Hanya admin.
- Angka dihitung dari database, bukan dikirim dari frontend.
- Jangan menampilkan data pengerjaan siswa di dashboard admin.

**Cara memastikan selesai:**
- Angka bertambah setelah admin menambah pengguna/kelas/mapel.
- Peringatan muncul saat ada siswa tanpa kelas.
- `go test ./...` lulus.

---

### BE-07 — Kelas dan dashboard guru

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-03, BE-04, BE-09

**Tujuan sederhana:** Guru bisa melihat ringkasan tugasnya dan daftar kelas yang dia ajar. Kelas hanya bisa dilihat, tidak bisa diubah guru.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/dashboard` | Guru | Tidak ada | `class_count`, `assignment_count`, `submitted_count`, `graded_count`, `pending_review_count`, `nearest_deadlines[]` |
| 2 | GET | `/api/v1/teacher/classes` | Guru | Tidak ada | `data.items[]` berisi `id`, `name`, `subject_id`, `subject_name`, `student_count`, `assignment_count` |
| 3 | GET | `/api/v1/teacher/classes/:id` | Guru | Tidak ada | Data kelas, `students[]` (`id`, `name`, `email`, `is_active`), dan `assignments[]` (`id`, `title`, `status`, `due_at`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `CLASS_NOT_FOUND` | Kelas tidak ada |
| `FORBIDDEN` | Guru tidak mengajar kelas itu |

**Yang harus diperhatikan:**
- Guru hanya melihat kelas yang terhubung lewat `ClassSubject` miliknya.
- Data siswa yang ditampilkan hanya nama, email, dan status aktif. Jangan tampilkan nilai atau aktivitas di halaman kelas.
- `nearest_deadlines[]` berisi maksimal 5 tugas terdekat: `assignment_id`, `title`, `class_name`, `due_at`.

**Cara memastikan selesai:**
- Guru melihat kelas yang dia ajar saja.
- Guru lain tidak bisa membuka detail kelas yang bukan miliknya.
- `go test ./...` lulus.

---

### BE-08 — Membuat dan mengubah draf tugas

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-04, BE-07

**Tujuan sederhana:** Guru bisa membuat tugas berisi beberapa soal, menyimpannya sebagai draf, mengubahnya, dan menghapus draf yang belum dipakai.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments` | Guru | Parameter opsional: `status` (`draft`/`published`/`closed`), `class_id`, `page`, `limit` | `data.items[]` berisi `id`, `title`, `class_id`, `class_name`, `subject_name`, `status`, `due_at`, `question_count`, `submission_count`, `graded_count` |
| 2 | POST | `/api/v1/teacher/assignments` | Guru | `class_id`, `title`, `instructions`, `due_at`, `time_limit_minutes`, `paste_high`, `paste_medium`, `questions[]` | Data tugas draf yang baru dibuat, termasuk `id` dan `questions[]` |
| 3 | GET | `/api/v1/teacher/assignments/defaults` | Guru | Tidak ada | `paste_high`, `paste_medium`, `time_limit_minutes` |
| 4 | GET | `/api/v1/teacher/assignments/:id` | Guru | Tidak ada | Detail tugas, `questions[]`, dan ringkasan `submissions[]` |
| 5 | PUT | `/api/v1/teacher/assignments/:id` | Guru | Sama seperti POST | Data tugas setelah diubah |
| 6 | DELETE | `/api/v1/teacher/assignments/:id` | Guru | Tidak ada | Pesan berhasil |

**Bentuk `questions[]`:**

```json
[
  {
    "order_no": 1,
    "type": "essay",
    "prompt": "Jelaskan perbedaan array dan linked list.",
    "language": null,
    "weight": 30,
    "answer_key": null,
    "alt_keywords": []
  },
  {
    "order_no": 4,
    "type": "short",
    "prompt": "Apa kompleksitas waktu pencarian biner?",
    "language": null,
    "weight": 15,
    "answer_key": "O(log n)",
    "alt_keywords": ["log n", "ologn"]
  }
]
```

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `FORBIDDEN` | Tugas bukan milik guru ini |
| `CLASS_NOT_TAUGHT_BY_YOU` | Guru tidak mengajar kelas itu |
| `ASSIGNMENT_NOT_EDITABLE` | Tugas sudah terbit dan sudah ada siswa yang mengerjakan |
| `INVALID_QUESTION_TYPE` | Jenis soal tidak dikenal |
| `LANGUAGE_REQUIRED` | Soal Kode/Query tidak memilih bahasa |
| `ANSWER_KEY_REQUIRED` | Soal Jawaban Singkat tidak punya kunci |
| `INVALID_WEIGHT` | Bobot soal nol atau negatif |
| `DUPLICATE_ORDER_NO` | Nomor soal dipakai dua kali |
| `VALIDATION_ERROR` | Ada isian wajib yang kosong |

**Yang harus diperhatikan:**
- Tugas baru selalu berstatus `draft`.
- Minimal harus ada satu soal.
- `order_no` harus unik dan berurutan.
- `weight` harus lebih besar dari 0.
- Soal `code` dan `query` wajib punya `language`.
- Soal `short` wajib punya `answer_key`; `alt_keywords` boleh kosong.
- `due_at` wajib di masa depan saat tugas diterbitkan.
- `paste_high` dan `paste_medium` adalah angka 0–100; `paste_high` harus lebih besar dari `paste_medium`.
- Menghapus hanya boleh untuk draf yang belum punya pengerjaan.

**Cara memastikan selesai:**
- Guru bisa membuat tugas 4 jenis soal dan menyimpannya sebagai draf.
- Draf muncul di daftar dengan status `draft`.
- Mengubah draf berhasil; mengubah tugas yang sudah punya pengerjaan ditolak.
- Menghapus draf berhasil; menghapus tugas yang sudah punya pengerjaan ditolak.
- `go test ./...` lulus.

---

### BE-09 — Menerbitkan dan menutup tugas

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-08

**Tujuan sederhana:** Guru bisa menerbitkan tugas agar terlihat oleh siswa, lalu menutupnya saat sudah tidak dipakai.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/assignments/:id/publish` | Guru | Tidak ada | Data tugas dengan `status` menjadi `published` dan `published_at` terisi |
| 2 | POST | `/api/v1/teacher/assignments/:id/close` | Guru | Tidak ada | Data tugas dengan `status` menjadi `closed` |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `FORBIDDEN` | Tugas bukan milik guru ini |
| `ASSIGNMENT_NOT_PUBLISHABLE` | Tugas tidak memenuhi syarat terbit |
| `NO_QUESTIONS` | Tugas belum punya soal |
| `DEADLINE_IN_PAST` | Tenggat sudah lewat |
| `ASSIGNMENT_ALREADY_PUBLISHED` | Tugas sudah terbit |
| `ASSIGNMENT_ALREADY_CLOSED` | Tugas sudah ditutup |
| `ASSIGNMENT_HAS_SUBMISSIONS` | Tugas sudah dikerjakan siswa, tidak boleh diubah |

**Yang harus diperhatikan:**
- Syarat terbit: status masih `draft`, minimal satu soal, semua soal valid, dan `due_at` masih di masa depan.
- Setelah terbit, soal tidak boleh diubah lagi.
- Kalau sudah ada satu saja siswa yang mulai mengerjakan, seluruh isi tugas dikunci. Guru hanya bisa menutup tugas.
- Menutup tugas tidak menghapus jawaban yang sudah ada; siswa yang sudah mulai tetap bisa mengumpulkan.
- Siswa tidak bisa memulai tugas berstatus `closed`.

**Cara memastikan selesai:**
- Tugas draf bisa diterbitkan dan langsung muncul di daftar tugas siswa.
- Menerbitkan tugas tanpa soal ditolak.
- Mengubah soal setelah terbit ditolak.
- Menutup tugas membuat siswa baru tidak bisa memulai.
- `go test ./...` lulus.

### BE-10 — Siswa melihat daftar dan detail tugas

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-09

**Tujuan sederhana:** Siswa bisa melihat tugas yang diberikan ke kelasnya, membaca instruksi dan soalnya, serta mengetahui status pengerjaannya.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/student/dashboard` | Siswa | Tidak ada | `not_started_count`, `in_progress_count`, `submitted_count`, `graded_count`, `nearest_deadlines[]` |
| 2 | GET | `/api/v1/student/assignments` | Siswa | Parameter opsional: `status` (`not_started`/`in_progress`/`submitted`/`graded`/`closed`), `subject_id`, `page`, `limit` | `data.items[]` berisi `id`, `title`, `subject_name`, `class_name`, `due_at`, `status`, `question_count`, `score` (hanya jika sudah dinilai) |
| 3 | GET | `/api/v1/student/assignments/:id` | Siswa | Tidak ada | `id`, `title`, `instructions`, `due_at`, `time_limit_minutes`, `status`, `submission_status`, `submission_id`, `consent_at`, `recording_notice`, `questions[]` (`id`, `order_no`, `type`, `prompt`, `language`, `weight`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `FORBIDDEN` | Tugas bukan untuk kelas siswa ini |
| `ASSIGNMENT_NOT_AVAILABLE` | Tugas masih draf atau sudah ditutup |
| `VALIDATION_ERROR` | Parameter filter tidak sah |

**Yang harus diperhatikan:**
- Siswa hanya melihat tugas dari kelasnya sendiri.
- Tugas berstatus `draft` tidak boleh terlihat sama sekali.
- `questions[]` **tidak boleh** memuat `answer_key` atau `alt_keywords`.
- `recording_notice` berisi teks pemberitahuan bahwa aktivitas mengetik dan berpindah tab dicatat.
- `nearest_deadlines[]` berisi maksimal 5 tugas terdekat: `assignment_id`, `title`, `subject_name`, `due_at`.

**Cara memastikan selesai:**
- Siswa melihat hanya tugas kelasnya.
- Tugas draf tidak muncul.
- Kunci jawaban tidak pernah ikut terkirim.
- `go test ./...` lulus.

---

### BE-11 — Siswa mulai mengerjakan dan menyetujui pencatatan

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-10

**Tujuan sederhana:** Saat siswa menekan tombol mulai dan mencentang persetujuan, server membuat satu pengerjaan resmi beserta tempat jawaban untuk setiap soal.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/student/assignments/:id/start` | Siswa | `consent` harus `true` | `submission_id`, `status`, `started_at`, `expires_at`, `remaining_seconds`, `questions[]` (`question_id`, `answer_id`, `type`, `prompt`, `language`, `weight`, `content`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `CONSENT_REQUIRED` | Siswa belum mencentang persetujuan |
| `ASSIGNMENT_NOT_AVAILABLE` | Tugas belum terbit atau sudah ditutup |
| `DEADLINE_PASSED` | Tenggat sudah lewat |
| `ALREADY_SUBMITTED` | Siswa sudah mengumpulkan tugas ini |
| `SUBMISSION_NOT_FOUND` | Data pengerjaan tidak ada |
| `FORBIDDEN` | Tugas bukan untuk kelas siswa ini |

**Yang harus diperhatikan:**
- Satu siswa hanya punya satu pengerjaan per tugas. Kalau sudah ada dan masih `in_progress`, kembalikan pengerjaan yang sama, jangan membuat baru.
- Saat mulai, server membuat baris `Submission` dan satu `Answer` untuk setiap soal.
- `consent_at` diisi waktu server.
- `started_at` diisi waktu server.
- `expires_at` dihitung dari `started_at` + `time_limit_minutes`; kalau tidak ada batas waktu, gunakan `due_at`.
- Kalau waktu sudah habis tetapi siswa belum mengumpulkan, jawaban terkunci; siswa masih boleh mengumpulkan.

**Cara memastikan selesai:**
- Menekan mulai tanpa centang persetujuan ditolak.
- Menekan mulai dua kali tidak membuat dua pengerjaan.
- Setiap soal mendapat `answer_id` sendiri.
- Siswa dari kelas lain tidak bisa memulai tugas ini.
- `go test ./...` lulus.

---

### BE-12 — Menyimpan jawaban otomatis dan memuat ulang workspace

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-11

**Tujuan sederhana:** Jawaban siswa tersimpan sedikit demi sedikit saat mengetik, dan bisa dimuat lagi setelah refresh atau berpindah perangkat.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/student/submissions/:id/workspace` | Siswa | Tidak ada | `submission_id`, `assignment_id`, `title`, `status`, `started_at`, `expires_at`, `remaining_seconds`, `questions[]` (`question_id`, `answer_id`, `type`, `prompt`, `language`, `weight`, `content`) |
| 2 | PUT | `/api/v1/student/answers/:answerId` | Siswa | `content` | `answer_id`, `saved_at`, `length` |
| 3 | GET | `/api/v1/student/submissions/:id` | Siswa | Tidak ada | Data pengerjaan dan seluruh jawaban; dipakai untuk halaman baca-saja setelah dikumpulkan |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| `ANSWER_NOT_FOUND` | Jawaban tidak ada |
| `FORBIDDEN` | Pengerjaan milik siswa lain |
| `SUBMISSION_LOCKED` | Pengerjaan sudah dikumpulkan atau dinilai |
| `TIME_EXPIRED` | Waktu pengerjaan sudah habis |
| `CONTENT_TOO_LARGE` | Jawaban melebihi 100.000 karakter |

**Yang harus diperhatikan:**
- Siswa hanya boleh membuka pengerjaannya sendiri.
- Simpan jawaban hanya boleh saat status `in_progress` dan waktu belum habis.
- `content` disimpan apa adanya; jangan dipotong tanpa memberi tahu.
- `remaining_seconds` dihitung server, bukan dari jam browser.
- Halaman baca-saja memakai alamat nomor 3 dan tidak boleh menampilkan kunci jawaban.

**Cara memastikan selesai:**
- Mengetik lalu refresh, jawaban tetap ada.
- Menyimpan jawaban setelah waktu habis ditolak.
- Siswa lain tidak bisa membuka workspace ini.
- `go test ./...` lulus.

---

### BE-13 — Mengumpulkan tugas dan melihat hasil

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-12

**Tujuan sederhana:** Siswa bisa mengumpulkan jawaban, lalu melihat nilai dan feedback setelah guru menilai. Soal jawaban singkat dinilai otomatis saat dikumpulkan.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/student/submissions/:id/submit` | Siswa | Tidak ada | `submission_id`, `status` (`submitted`), `submitted_at`, `total_score`, `auto_graded_count` |
| 2 | GET | `/api/v1/student/submissions/:id/result` | Siswa | Tidak ada | `submission_id`, `status`, `total_score`, `general_feedback`, `graded_at`, `answers[]` (`question_id`, `prompt`, `type`, `weight`, `content`, `score`, `feedback`, `auto_graded`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ALREADY_SUBMITTED` | Tugas sudah dikumpulkan |
| `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| `NOT_SUBMITTED` | Hasil diminta sebelum mengumpulkan |
| `FORBIDDEN` | Pengerjaan milik siswa lain |
| `SUBMISSION_LOCKED` | Pengerjaan sudah dinilai |

**Yang harus diperhatikan:**
- Mengumpulkan mengubah status menjadi `submitted`, mengisi `submitted_at`, dan mengunci jawaban.
- Saat mengumpulkan, jalankan penilaian otomatis untuk soal `short` (aturan lengkap ada di BE-17).
- `total_score` sementara diisi dari nilai otomatis; guru bisa mengubahnya lewat BE-17.
- Mengumpulkan setelah waktu habis tetap boleh, tetapi jawaban tidak bisa diubah lagi.
- Hasil hanya boleh dilihat setelah status `submitted` atau `graded`.
- Jangan pernah mengirim `answer_key` ke siswa.

**Cara memastikan selesai:**
- Mengumpulkan mengubah status dan mengunci jawaban.
- Mengumpulkan dua kali ditolak.
- Jawaban singkat yang benar mendapat nilai penuh; yang salah mendapat 0.
- Siswa lain tidak bisa melihat hasil ini.
- `go test ./...` lulus.

---

### BE-14 — Menerima catatan aktivitas dari browser

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-11

**Tujuan sederhana:** Browser mengirim catatan aktivitas secara bertahap: mengetik, menghapus, menempel, menjatuhkan teks, keluar/masuk tab, pindah soal, mulai, dan mengumpulkan. Server menyimpannya dengan urutan yang rapi.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/student/submissions/:id/events` | Siswa | `events[]`; setiap event berisi `seq`, `type`, `answer_id` (boleh `null`), `client_offset_ms`, `payload` | `accepted`, `skipped`, `last_seq` |

**Bentuk `events[]`:**

```json
[
  {
    "seq": 1,
    "type": "type",
    "answer_id": 12,
    "client_offset_ms": 8123,
    "payload": { "position": 0, "text": "Array", "length": 5 }
  },
  {
    "seq": 2,
    "type": "paste",
    "answer_id": 12,
    "client_offset_ms": 15420,
    "payload": { "position": 5, "text": "Linked list", "length": 11 }
  }
]
```

**Isi `payload` per jenis aktivitas:**

| Jenis | Isi `payload` |
|---|---|
| `type` | `position`, `text`, `length` |
| `delete` | `position`, `length` |
| `paste` | `position`, `text`, `length` |
| `drop` | `position`, `text`, `length` |
| `blur`, `focus`, `tab_hidden`, `tab_visible` | `{}` |
| `session_start`, `submit` | `{}` |
| `question_switch` | `from_question_id`, `to_question_id` |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `INVALID_SEQ` | Nomor urut tidak naik |
| `INVALID_EVENT_TYPE` | Jenis aktivitas tidak dikenal |
| `PAYLOAD_TOO_LARGE` | Satu aktivitas melebihi 64 KB |
| `BATCH_TOO_LARGE` | Lebih dari 200 aktivitas dalam satu kiriman |
| `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| `FORBIDDEN` | Pengerjaan milik siswa lain |
| `SUBMISSION_LOCKED` | Pengerjaan sudah dinilai |

**Yang harus diperhatikan:**
- `seq` harus naik dan unik per pengerjaan. Kalau ada `seq` yang sudah pernah tersimpan, lewati (jangan gagalkan seluruh kiriman) agar percobaan ulang aman.
- Server mengisi `created_at` sendiri; waktu dari browser tidak dipercaya.
- `client_offset_ms` adalah selisih waktu dari awal sesi, dipakai untuk replay.
- Aktivitas masih diterima saat status `in_progress` maupun `submitted`; setelah `graded`, tolak.
- Batas satu kiriman 200 aktivitas; frontend mengirim bertahap.
- Jangan menyimpan isi jawaban siswa ke log server.

**Cara memastikan selesai:**
- Mengirim 3 aktivitas berurutan berhasil dan tersimpan dengan `seq` 1, 2, 3.
- Mengirim `seq` yang sama dua kali tidak membuat data dobel.
- Mengirim jenis aktivitas palsu ditolak.
- Aktivitas dari siswa lain ditolak.
- `go test ./...` lulus, termasuk test urutan dan percobaan ulang.

---

### BE-15 — Menghitung metrik dan menampilkan monitoring

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-14

**Tujuan sederhana:** Guru bisa melihat tabel semua siswa pada satu tugas, lengkap dengan status, nilai, dan indikator proses. Angka indikator dihitung server, bukan frontend.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/submissions` | Guru | Parameter opsional: `status`, `search`, `page`, `limit` | `data.items[]` berisi `submission_id`, `student_id`, `student_name`, `status`, `started_at`, `submitted_at`, `total_score`, `paste_ratio`, `paste_count`, `typing_cpm`, `tab_leaves`, `level`, `graded_at` |
| 2 | GET | `/api/v1/teacher/submissions/:id` | Guru | Tidak ada | Data siswa, tugas, `answers[]` (`answer_id`, `question_id`, `prompt`, `type`, `weight`, `content`, `score`, `feedback`, `auto_graded`), `metrics`, `level`, `level_reason` |

**Cara menghitung metrik:**

| Metrik | Cara hitung |
|---|---|
| `paste_ratio` | Karakter dari `paste` + `drop` dibagi seluruh karakter jawaban |
| `paste_count` | Jumlah aktivitas `paste` + `drop` |
| `paste_chars` | Total karakter yang ditempel |
| `typing_cpm` | Karakter yang diketik dibagi menit aktif mengetik |
| `delete_ratio` | Karakter dihapus dibagi karakter diketik |
| `long_pauses` | Jeda antar aktivitas lebih dari 60 detik |
| `tab_leaves` | Jumlah `tab_hidden` + `blur` |
| `tab_hidden_seconds` | Total durasi `tab_hidden` sampai `tab_visible` |
| `tab_leave_before_paste` | Ada `tab_hidden`/`blur` dalam 30 detik sebelum `paste` |
| `level` | Ditentukan dari `paste_ratio` dan ambang tugas |
| `level_reason` | Kalimat netral, contoh: "Sebagian besar teks ditempel" |

**Aturan level:**
- `paste_ratio` lebih besar dari `paste_high` → `tinggi`.
- `paste_ratio` antara `paste_medium` dan `paste_high` → `sedang`.
- Di bawah `paste_medium` → `rendah`.
- Kemiripan antar siswa tidak dihitung di P0.

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| `FORBIDDEN` | Tugas/pengerjaan bukan milik guru ini |

**Yang harus diperhatikan:**
- Guru hanya bisa melihat pengerjaan pada tugas yang dia pegang.
- Metrik dihitung dari `ActivityEvent`, bukan dari angka yang dikirim frontend.
- Gunakan bahasa netral: "indikator", "pola ini konsisten dengan"; jangan memakai kata yang menuduh.
- Jangan menghitung kemiripan; itu di luar P0.

**Cara memastikan selesai:**
- Siswa yang menempel mendapat `paste_ratio` tinggi dan level `tinggi`.
- Siswa yang mengetik sendiri mendapat level `rendah`.
- Angka berubah setelah aktivitas baru dikirim.
- Guru lain tidak bisa membuka data ini.
- `go test ./...` lulus.

---

### BE-16 — Menyediakan data replay dan linimasa

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-15

**Tujuan sederhana:** Guru bisa memutar ulang proses pengetikan dan melihat urutan kejadian sesi, bukan hanya jawaban akhirnya.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/submissions/:id/replay` | Guru | Parameter opsional: `answer_id` | `submission_id`, `answers[]` (`answer_id`, `question_id`, `type`), `events[]` (`seq`, `type`, `answer_id`, `client_offset_ms`, `payload`, `created_at`) |
| 2 | GET | `/api/v1/teacher/submissions/:id/timeline` | Guru | Tidak ada | `items[]` (`at`, `type`, `label`, `duration_ms`, `answer_id`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| `FORBIDDEN` | Pengerjaan bukan milik guru ini |
| `ANSWER_NOT_FOUND` | Soal yang diminta tidak ada di pengerjaan ini |
| `REPLAY_UNAVAILABLE` | Soal yang diminta tidak mendukung replay (`short`) |

**Yang harus diperhatikan:**
- Replay hanya untuk soal `essay`, `code`, dan `query`. Soal `short` dikecualikan.
- Event diurutkan berdasarkan `seq`, bukan waktu.
- `timeline` merangkum kejadian sesi: mulai, pindah soal, keluar tab, kembali, mengumpulkan.
- `label` ditulis dalam bahasa Indonesia dan netral.
- Jangan mengirim data siswa lain.

**Cara memastikan selesai:**
- Replay mengembalikan event mengetik dan menempel sesuai urutan.
- Linimasa menampilkan durasi keluar tab.
- Meminta replay soal `short` ditolak atau kosong dengan penjelasan.
- `go test ./...` lulus.

---

### BE-17 — Menilai jawaban dan penilaian otomatis jawaban singkat

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-13, BE-15

**Tujuan sederhana:** Guru memberi nilai dan feedback per soal, lalu sistem menyimpan total nilai. Soal jawaban singkat bisa dinilai otomatis dari kunci dan kata kunci alternatif.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | PUT | `/api/v1/teacher/submissions/:id/grade` | Guru | `answers[]` (`answer_id`, `score`, `feedback`), `general_feedback` | `submission_id`, `total_score`, `graded_at`, `answers[]` |
| 2 | POST | `/api/v1/teacher/submissions/:id/auto-grade` | Guru | Tidak ada | `updated_count`, `answers[]` (`answer_id`, `score`, `auto_graded`) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `INVALID_SCORE` | Nilai bukan angka atau di luar rentang |
| `SCORE_EXCEEDS_WEIGHT` | Nilai lebih besar dari bobot soal |
| `ANSWER_NOT_IN_SUBMISSION` | Jawaban bukan milik pengerjaan ini |
| `SUBMISSION_NOT_SUBMITTED` | Pengerjaan belum dikumpulkan |
| `SUBMISSION_ALREADY_GRADED` | Pengerjaan sudah dinilai (auto-grade ditolak) |
| `FORBIDDEN` | Pengerjaan bukan milik guru ini |

**Aturan penilaian otomatis:**
- Hanya untuk soal `short`.
- Normalisasi jawaban: huruf kecil, spasi di awal/akhir dibuang, spasi ganda dirapikan.
- Cocokkan dengan `answer_key`; kalau tidak sama, cocokkan dengan salah satu `alt_keywords`.
- Cocok → nilai penuh sebesar `weight`; tidak cocok → 0.
- Tandai `auto_graded = true` agar guru tahu nilai itu berasal dari sistem.
- Guru tetap boleh menimpa nilai otomatis lewat alamat nomor 1.

**Yang harus diperhatikan:**
- `total_score` adalah jumlah nilai semua soal.
- Status berubah menjadi `graded` setelah guru menyimpan nilai.
- `graded_at` dan `graded_by` diisi server.
- Nilai tidak boleh melebihi bobot soal.
- Feedback boleh kosong.

**Cara memastikan selesai:**
- Guru bisa menyimpan nilai dan feedback, lalu siswa melihatnya.
- Jawaban singkat "O(log n)" mendapat nilai penuh; "O(n)" mendapat 0.
- Kata kunci alternatif ikut dikenali.
- Nilai melebihi bobot ditolak.
- `go test ./...` lulus.

---

### BE-18 — Ekspor CSV, data demo, dan test alur inti

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-17

**Tujuan sederhana:** Guru bisa mengunduh nilai dalam bentuk CSV, aplikasi punya data contoh yang siap dipakai demo, dan ada satu test yang memastikan alur utama tidak rusak.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/export.csv` | Guru | Tidak ada | Berkas CSV dengan header `No,Nama Siswa,Email,Status,Nilai,Feedback Umum,Waktu Submit,Indikator` |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `FORBIDDEN` | Tugas bukan milik guru ini |

**Aturan CSV:**
- Hanya berisi siswa yang sudah mengumpulkan atau dinilai.
- Nilai kosong ditulis sebagai string kosong, bukan `0`.
- Teks yang mengandung koma atau tanda kutip dibungkus dengan benar.
- Sel yang dimulai dengan `=`, `+`, `-`, atau `@` diberi awalan `'` agar tidak dijalankan sebagai rumus.
- Berkas memakai UTF-8 dengan BOM agar terbaca di Excel.

**Data demo yang harus dibuat di seeder:**
- 2 kelas: Kelas A dan Kelas B.
- 2 mapel: Pemrograman Dasar dan Basis Data.
- 2 guru: Budi Santoso (Pemrograman Dasar) dan Siti Rahmawati (Basis Data).
- 5 siswa, dengan Andi Pratama di Kelas A.
- 1 tugas terbit berisi 4 soal: essay, code, query, short.
- 2 pengerjaan: satu dikerjakan dengan mengetik, satu banyak menempel.
- 1 pengerjaan sudah dinilai.
- Akun demo: admin, guru, siswa, dengan password yang ditulis di `PANDUAN_RUN_PROJECT.md`.

**Test alur inti yang harus dibuat:**
1. Admin membuat kelas, mapel, guru, dan siswa.
2. Guru membuat tugas 4 soal dan menerbitkannya.
3. Siswa mulai dengan persetujuan, menyimpan jawaban, mengirim aktivitas, lalu mengumpulkan.
4. Guru membuka monitoring, melihat metrik, menilai, dan mengekspor CSV.
5. Siswa melihat nilai dan feedback.

**Yang harus diperhatikan:**
- Test alur inti boleh memakai database uji terpisah; jangan memakai database demo.
- Seeder harus aman dijalankan berulang tanpa membuat data dobel.
- Jangan menaruh password asli pengguna sungguhan di seeder.

**Cara memastikan selesai:**
- CSV terunduh dan bisa dibuka di Excel.
- `go run ./cmd/migrate seed` menghasilkan data demo yang lengkap.
- Test alur inti lulus.
- `go test ./...` lulus.

---

## 6. Task frontend

### FE-01 — Fondasi sambungan ke server

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** tidak ada (boleh paralel dengan BE-01)

**Tujuan sederhana:** Menyiapkan satu pintu untuk semua permintaan ke server, menyimpan tanda login, dan menampilkan pesan kesalahan yang mudah dipahami. Semua halaman lain akan memakai pintu ini.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/ping` | Saat tombol "Uji koneksi" ditekan | Tidak ada | `status` untuk memastikan server hidup |

**Yang dikerjakan:**
- Tambah `frontend/.env.example` berisi `VITE_API_BASE_URL=http://localhost:8080/api/v1`.
- Tambah perantara `/api` di `vite.config.ts` agar tidak terkena masalah CORS saat pengembangan.
- Buat `src/lib/api.ts`:
  - Membongkar bentuk `{ success, message, data, error }`.
  - Melempar kesalahan berisi `status`, `code`, `message`.
  - Mendukung GET, POST, PUT, PATCH, DELETE, parameter pencarian, dan unduhan berkas.
  - Mengirim header `Authorization: Bearer <token>` kalau tanda login ada.
- Buat `src/lib/session.ts`: simpan, ambil, dan hapus tanda login di `localStorage` dengan kunci `learntrace.token`.
- Buat `src/lib/endpoints.ts`: semua alamat API ditulis di satu tempat, tidak berserakan di halaman.
- Buat `src/lib/types.ts`: tipe data bersama untuk pengguna, kelas, mapel, tugas, soal, pengerjaan, aktivitas, dan metrik.
- Buat penanganan `401`: hapus sesi, lalu arahkan ke `/login` dengan pesan "Sesi berakhir, silakan masuk lagi".

**Pemetaan kesalahan:**

| Keadaan | Yang ditampilkan |
|---|---|
| Server tidak bisa dihubungi | "Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi." |
| `401` | Arahkan ke login dengan pesan sesi berakhir |
| `403` | "Anda tidak memiliki akses ke data ini." |
| `404` | "Data tidak ditemukan." |
| `409` | Tampilkan `message` dari server |
| `422` / `VALIDATION_ERROR` | Tampilkan `message` dari server |
| `500` | "Terjadi kesalahan di server. Coba lagi." |

**Cara memastikan selesai:**
- Tombol uji koneksi berhasil memanggil `/ping`.
- Tanda login tersimpan dan terkirim pada permintaan berikutnya.
- Kesalahan `401`, `403`, dan `500` menampilkan pesan yang berbeda.
- `npm run build` dan `npm run lint` lulus.

---

### FE-02 — Login sungguhan, sesi, dan penjagaan halaman

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** FE-01 dan BE-05

**Tujuan sederhana:** Halaman login tidak lagi mencocokkan akun contoh di browser. Login memanggil server, menyimpan tanda login, dan halaman dilindungi sesuai peran. Refresh tidak membuat pengguna keluar.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/auth/login` | Saat form login dikirim | `email`, `password` | `token`, `must_change_password`, `user` (`id`, `name`, `email`, `role`) |
| 2 | GET | `/api/v1/auth/me` | Saat aplikasi dibuka dan saat refresh | Tidak ada | `id`, `name`, `email`, `role`, `is_active`, `must_change_password`, `class_id`, `class_name`, `subject_id`, `subject_name`, `classes[]` |

**Yang dikerjakan:**
- Tulis ulang `AuthProvider` dengan status `loading`, `authenticated`, dan `anonymous`.
- Saat aplikasi dibuka: kalau ada tanda login, panggil `/auth/me`; kalau gagal, hapus sesi dan tampilkan login.
- Hapus `demoAccounts` dan pencocokan password di browser.
- Petakan kesalahan login:
  - `INVALID_CREDENTIALS` → "Email atau password salah."
  - `ACCOUNT_INACTIVE` → "Akun dinonaktifkan. Hubungi Admin."
- Kalau `must_change_password` bernilai `true`, arahkan ke `/ganti-password` dan jangan izinkan membuka halaman lain.
- Setelah login berhasil, arahkan ke beranda sesuai peran.
- Logout cukup menghapus tanda login dan mengembalikan pengguna ke `/login`.
- Ganti identitas palsu di sidebar dengan `user.name` dan `user.role` dari server.
- Tampilkan daftar akun demo hanya saat pengembangan (`import.meta.env.DEV`), bukan di produksi.

**Cara memastikan selesai:**
- Login dengan akun yang dibuat admin berhasil.
- Password salah dan akun nonaktif menampilkan pesan berbeda.
- Refresh halaman tetap masuk.
- Siswa yang membuka alamat guru mendapat halaman 403.
- Tidak ada lagi akun contoh di kode login.

---

### FE-03 — Ganti password dan halaman profil

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** FE-02

**Tujuan sederhana:** Pengguna bisa mengganti password, dan halaman profil menampilkan data diri yang benar dari server.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/auth/change-password` | Saat form ganti password dikirim | `old_password`, `new_password`, `new_password_confirmation` | Pesan berhasil |
| 2 | GET | `/api/v1/auth/me` | Saat halaman profil dibuka | Tidak ada | `name`, `email`, `role`, `class_name`, `subject_name`, `classes[]` |

**Yang dikerjakan:**
- Halaman `/ganti-password` memanggil API, bukan simulasi.
- Validasi di layar: password baru minimal 8 karakter dan konfirmasi harus sama.
- Tampilkan kesalahan `INVALID_OLD_PASSWORD`, `PASSWORD_TOO_SHORT`, dan `PASSWORD_MISMATCH`.
- Setelah berhasil, arahkan ke beranda peran dan hilangkan paksaan ganti password.
- Halaman profil siswa, guru, dan admin memakai `/auth/me`; hapus data profil palsu.
- Sediakan tombol "Ganti password" dari halaman profil.

**Cara memastikan selesai:**
- Password lama yang salah ditolak dengan pesan jelas.
- Password baru bisa dipakai login; password lama tidak bisa.
- Setelah ganti password, pengguna tidak diminta ganti lagi.
- Profil menampilkan nama dan kelas/mapel yang benar.

---

### FE-04 — Rute berparameter dan pola memuat data

**Dikerjakan oleh:** Frontend 2 dan Frontend 3
**Bisa dimulai setelah:** FE-01

**Tujuan sederhana:** Setiap halaman membuka data yang tepat, bukan satu contoh data yang sama. Alamat halaman memuat nomor data, sehingga refresh dan tautan langsung tetap bekerja.

**Alamat API yang dipakai:** tidak ada alamat baru. Task ini menyiapkan cara semua halaman memanggil API.

**Alamat halaman yang diubah:**

| Halaman sekarang | Alamat baru |
|---|---|
| `/siswa/tugas/aktif` | `/siswa/tugas/:assignmentId` |
| `/siswa/tugas/terkirim` | `/siswa/tugas/:assignmentId/terkirim` |
| `/siswa/tugas/ditutup` | `/siswa/tugas/:assignmentId/ditutup` |
| `/siswa/workspace` | `/siswa/workspace/:submissionId` |
| `/siswa/hasil` | `/siswa/hasil/:submissionId` |
| `/guru/kelas/detail` | `/guru/kelas/:classId` |
| `/guru/tugas/detail` | `/guru/tugas/:assignmentId` |
| `/guru/tugas/edit` | `/guru/tugas/:assignmentId/edit` |
| `/guru/monitoring` | `/guru/monitoring/:assignmentId` |
| `/guru/review` | `/guru/review/:submissionId` |
| `/admin/kelas/detail` | `/admin/kelas/:classId` |

**Yang dikerjakan:**
- Ubah `src/app/paths.ts` agar menerima nomor data.
- Buat hook `useResource` sederhana untuk memuat data, menampilkan keadaan memuat/gagal/kosong, dan mencoba lagi.
- Gunakan `useParams` di halaman detail.
- Tampilkan halaman 404 kalau nomor data tidak ada.
- Hapus ketergantungan pada satu `assignmentTitle` dan satu daftar soal yang sama untuk semua halaman.
- Setiap halaman detail memakai nomor dari alamat, bukan angka contoh.

**Cara memastikan selesai:**
- Membuka `/guru/review/12` memuat pengerjaan nomor 12, bukan data contoh.
- Refresh halaman detail tetap menampilkan data yang sama.
- Nomor yang tidak ada menampilkan halaman 404.
- Tidak ada lagi tautan yang mengarah ke halaman tanpa nomor data.

---

### FE-05 — Halaman Pengguna untuk Admin

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** FE-02 dan BE-02

**Tujuan sederhana:** Halaman `/admin/pengguna` yang sekarang memakai data contoh diubah agar memakai data sungguhan. Admin bisa mencari, menambah, mengubah, menonaktifkan, dan mereset password.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/users?page=1&limit=20&role=&search=&status=` | Saat halaman dibuka, saat mencari, mengganti filter, pindah halaman | Parameter `page`, `limit`, `role`, `search`, `status` | `items[]`, `total`, `page`, `limit` |
| 2 | GET | `/api/v1/admin/users/:id` | Saat tombol "Ubah" diklik | Tidak ada | Data lengkap satu pengguna |
| 3 | GET | `/api/v1/admin/user-options` | Saat form tambah/ubah dibuka | Tidak ada | `classes[]`, `subjects[]` |
| 4 | POST | `/api/v1/admin/users` | Saat form tambah disimpan | `name`, `email`, `password`, `role`, `class_id`, `subject_id` | Data pengguna baru |
| 5 | PUT | `/api/v1/admin/users/:id` | Saat form ubah disimpan | `name`, `email`, `class_id`, `subject_id` | Data pengguna terbaru |
| 6 | PATCH | `/api/v1/admin/users/:id/status` | Saat tombol aktif/nonaktif diklik | `is_active` | Status terbaru |
| 7 | POST | `/api/v1/admin/users/:id/reset-password` | Saat tombol reset password diklik | Tidak ada | `temporary_password` |

**Yang dikerjakan:**
- Menghubungkan tabel ke alamat nomor 1.
- Tombol "Tambah pengguna" membuka form; setelah disimpan, tabel langsung diperbarui tanpa refresh.
- Form menyesuaikan peran: guru memilih mapel, siswa memilih kelas.
- Tombol aktif/nonaktif dan reset password memanggil API, lalu menampilkan pesan hasil.
- Password sementara ditampilkan sekali dalam modal, dengan tombol salin.
- Menampilkan keadaan "sedang memuat", "tidak ada data", dan "gagal memuat, coba lagi".
- Menampilkan pesan yang mudah dipahami untuk setiap kode gagal dari BE-02.

**Cara memastikan selesai:**
- Guru yang ditambahkan dari halaman ini bisa login.
- Akun yang dinonaktifkan tidak bisa login.
- Refresh halaman, data tetap ada.
- Password sementara muncul sekali dan bisa disalin.
- Tidak ada lagi data contoh dari `data.ts` di halaman ini.
- `npm run build` dan `npm run lint` lulus.

---

### FE-06 — Halaman Kelas untuk Admin

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-02 dan BE-03

**Tujuan sederhana:** Admin bisa melihat daftar kelas, membuat kelas baru, mengubah nama, dan menghapus kelas kosong.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/classes?search=&page=1&limit=20` | Saat halaman dibuka, mencari, pindah halaman | `search`, `page`, `limit` | `items[]`, `total` |
| 2 | POST | `/api/v1/admin/classes` | Saat form kelas baru disimpan | `name` | Data kelas baru |
| 3 | GET | `/api/v1/admin/classes/:id` | Saat kartu kelas diklik | Tidak ada | Data kelas, `students[]`, `subjects[]` |
| 4 | PUT | `/api/v1/admin/classes/:id` | Saat nama kelas diubah | `name` | Data kelas terbaru |
| 5 | DELETE | `/api/v1/admin/classes/:id` | Saat tombol hapus dikonfirmasi | Tidak ada | Pesan berhasil |

**Yang dikerjakan:**
- Daftar kelas menampilkan jumlah siswa dan jumlah mapel.
- Form tambah/ubah memakai modal yang sudah ada.
- Hapus kelas memakai konfirmasi dan menampilkan alasan kalau `CLASS_NOT_EMPTY`.
- Setelah tambah/ubah/hapus, daftar langsung diperbarui.
- Klik kelas membuka `/admin/kelas/:classId`.

**Cara memastikan selesai:**
- Kelas baru muncul tanpa refresh.
- Nama kelas dobel ditolak dengan pesan jelas.
- Kelas berisi siswa tidak bisa dihapus dan alasannya tampil.
- `npm run build` dan `npm run lint` lulus.

---

### FE-07 — Detail Kelas untuk Admin: siswa dan mapel

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-06 dan BE-03, BE-04

**Tujuan sederhana:** Admin bisa mengelola isi satu kelas: memasukkan atau memindahkan siswa, mengeluarkan siswa, menautkan mapel dan guru, serta melepas tautan.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/classes/:id` | Saat halaman dibuka dan setelah perubahan | Tidak ada | Data kelas, `students[]`, `subjects[]` |
| 2 | GET | `/api/v1/admin/users?role=student&status=active&limit=100` | Saat modal tambah siswa dibuka | `role`, `status`, `limit` | Daftar siswa dan kelasnya sekarang |
| 3 | POST | `/api/v1/admin/classes/:id/students` | Saat siswa ditambahkan atau dipindahkan | `student_id`, `move` | Data keanggotaan |
| 4 | DELETE | `/api/v1/admin/classes/:id/students/:studentId` | Saat siswa dikeluarkan | Tidak ada | Pesan berhasil |
| 5 | GET | `/api/v1/admin/class-subjects?class_id=:id` | Saat halaman dibuka | `class_id` | Daftar mapel dan guru yang tertaut |
| 6 | GET | `/api/v1/admin/teachers/options` | Saat modal tautkan mapel dibuka | Tidak ada | `teachers[]` |
| 7 | GET | `/api/v1/admin/subjects?limit=100` | Saat modal tautkan mapel dibuka | `limit` | `items[]` mapel |
| 8 | POST | `/api/v1/admin/class-subjects` | Saat tautan mapel-guru disimpan | `class_id`, `subject_id`, `teacher_id` | Data penautan |
| 9 | DELETE | `/api/v1/admin/class-subjects/:id` | Saat tautan dilepas | Tidak ada | Pesan berhasil |

**Yang dikerjakan:**
- Bagian "Siswa" menampilkan daftar siswa, tombol tambah, tombol keluarkan.
- Kalau siswa sudah punya kelas lain, tampilkan konfirmasi "Pindahkan dari Kelas X ke kelas ini?" lalu kirim `move: true`.
- Bagian "Mapel & Guru" menampilkan mapel, guru, dan tombol lepas.
- Form penautan hanya menampilkan guru yang mapelnya cocok dengan mapel yang dipilih.
- Tampilkan kesalahan `STUDENT_ALREADY_IN_THIS_CLASS`, `CLASS_SUBJECT_ALREADY_EXISTS`, dan `TEACHER_SUBJECT_MISMATCH`.

**Cara memastikan selesai:**
- Siswa bisa dipindahkan dan hanya muncul di satu kelas.
- Mapel dan guru bisa ditautkan lalu dilepas.
- Guru yang salah tidak muncul sebagai pilihan.
- `npm run build` dan `npm run lint` lulus.

---

### FE-08 — Halaman Mapel dan Dashboard Admin

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** FE-05 dan BE-04, BE-06

**Tujuan sederhana:** Admin bisa mengelola mapel, dan dashboard menampilkan angka serta peringatan data yang belum lengkap.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/subjects?search=&page=1&limit=20` | Saat halaman mapel dibuka | `search`, `page`, `limit` | `items[]`, `total` |
| 2 | GET | `/api/v1/admin/subjects/:id` | Saat tombol ubah diklik | Tidak ada | Data mapel dan `teachers[]` |
| 3 | POST | `/api/v1/admin/subjects` | Saat mapel baru disimpan | `name` | Data mapel baru |
| 4 | PUT | `/api/v1/admin/subjects/:id` | Saat nama mapel diubah | `name` | Data mapel terbaru |
| 5 | DELETE | `/api/v1/admin/subjects/:id` | Saat mapel dihapus | Tidak ada | Pesan berhasil |
| 6 | GET | `/api/v1/admin/dashboard` | Saat dashboard dibuka | Tidak ada | Angka ringkas dan `warnings[]`, `recent_users[]` |

**Yang dikerjakan:**
- Tabel mapel dengan jumlah guru dan jumlah kelas.
- Form tambah/ubah mapel.
- Hapus mapel menampilkan alasan kalau `SUBJECT_IN_USE`.
- Dashboard menampilkan kartu angka: pengguna, guru, siswa, kelas, mapel.
- Daftar peringatan bisa diklik menuju halaman terkait.
- Daftar 5 akun terbaru ditampilkan.

**Cara memastikan selesai:**
- Mapel baru muncul tanpa refresh.
- Mapel yang masih dipakai tidak bisa dihapus dan alasannya tampil.
- Angka dashboard berubah setelah data ditambah.
- `npm run build` dan `npm run lint` lulus.

---

### FE-09 — Dashboard dan Kelas Guru

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-02 dan BE-07

**Tujuan sederhana:** Guru melihat ringkasan tugasnya dan daftar kelas yang dia ajar. Kelas hanya bisa dilihat, tidak bisa diubah.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/dashboard` | Saat dashboard guru dibuka | Tidak ada | `class_count`, `assignment_count`, `submitted_count`, `graded_count`, `pending_review_count`, `nearest_deadlines[]` |
| 2 | GET | `/api/v1/teacher/classes` | Saat halaman kelas dibuka | Tidak ada | `items[]` kelas yang diajar |
| 3 | GET | `/api/v1/teacher/classes/:id` | Saat kelas diklik | Tidak ada | Data kelas, `students[]`, `assignments[]` |

**Yang dikerjakan:**
- Dashboard menampilkan kartu angka dan daftar tenggat terdekat.
- Halaman `/guru/kelas` menampilkan kartu/daftar kelas dengan jumlah siswa dan tugas.
- Halaman `/guru/kelas/:classId` menampilkan daftar siswa dan daftar tugas kelas tersebut.
- Tidak ada tombol tambah/ubah/hapus di halaman kelas guru; semua hanya-baca.
- Tampilkan keadaan memuat, kosong, dan gagal.

**Cara memastikan selesai:**
- Guru hanya melihat kelas yang dia ajar.
- Membuka kelas guru lain menghasilkan 403/404.
- Daftar siswa dan tugas tampil dari API.
- `npm run build` dan `npm run lint` lulus.

---

### FE-10 — Daftar dan Detail Tugas Guru

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-09 dan BE-09

**Tujuan sederhana:** Guru bisa melihat semua tugasnya, membuka detail, menerbitkan, menutup, dan menghapus draf.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments?status=&class_id=&page=1&limit=20` | Saat halaman tugas dibuka, filter diubah, pindah halaman | `status`, `class_id`, `page`, `limit` | `items[]`, `total` |
| 2 | GET | `/api/v1/teacher/assignments/:id` | Saat detail tugas dibuka | Tidak ada | Detail tugas, `questions[]`, ringkasan `submissions[]` |
| 3 | POST | `/api/v1/teacher/assignments/:id/publish` | Saat tombol terbitkan dikonfirmasi | Tidak ada | Data tugas dengan status `published` |
| 4 | POST | `/api/v1/teacher/assignments/:id/close` | Saat tombol tutup dikonfirmasi | Tidak ada | Data tugas dengan status `closed` |
| 5 | DELETE | `/api/v1/teacher/assignments/:id` | Saat draf dihapus | Tidak ada | Pesan berhasil |

**Yang dikerjakan:**
- Daftar tugas dengan filter status dan kelas.
- Detail tugas menampilkan soal, jumlah pengerjaan, dan status.
- Tombol "Terbitkan" hanya muncul untuk draf; tampilkan konfirmasi dan daftar soal yang akan dikunci.
- Tombol "Tutup" hanya muncul untuk tugas terbit.
- Tombol "Hapus" hanya muncul untuk draf.
- Tampilkan kesalahan `NO_QUESTIONS`, `DEADLINE_IN_PAST`, dan `ASSIGNMENT_HAS_SUBMISSIONS` dengan pesan yang jelas.
- Setelah aksi berhasil, status di halaman langsung berubah.

**Cara memastikan selesai:**
- Tugas draf bisa diterbitkan dan status berubah.
- Tugas terbit bisa ditutup.
- Draf bisa dihapus; tugas yang sudah dikerjakan tidak bisa dihapus.
- `npm run build` dan `npm run lint` lulus.

---

### FE-11 — Form Membuat dan Mengubah Tugas

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-10 dan BE-08

**Tujuan sederhana:** Guru bisa menyusun tugas berisi soal 4 jenis, mengatur bobot, tenggat, batas waktu, dan ambang tempel, lalu menyimpannya sebagai draf.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/defaults` | Saat form baru dibuka | Tidak ada | `paste_high`, `paste_medium`, `time_limit_minutes` |
| 2 | GET | `/api/v1/teacher/classes` | Saat form baru dibuka | Tidak ada | Daftar kelas yang boleh dipilih |
| 3 | GET | `/api/v1/teacher/assignments/:id` | Saat form ubah dibuka | Tidak ada | Detail tugas dan `questions[]` |
| 4 | POST | `/api/v1/teacher/assignments` | Saat draf baru disimpan | `class_id`, `title`, `instructions`, `due_at`, `time_limit_minutes`, `paste_high`, `paste_medium`, `questions[]` | Data tugas draf |
| 5 | PUT | `/api/v1/teacher/assignments/:id` | Saat draf diubah | Sama seperti POST | Data tugas terbaru |

**Yang dikerjakan:**
- Form kelas, judul, instruksi, tenggat, batas waktu, ambang tempel.
- Tambah/hapus/urutkan soal.
- Setiap soal: jenis, pertanyaan, bahasa (untuk Kode/Query), bobot, kunci dan kata kunci alternatif (untuk Jawaban Singkat).
- Validasi di layar sebelum kirim: minimal satu soal, bobot lebih dari 0, bahasa wajib untuk Kode/Query, kunci wajib untuk Jawaban Singkat.
- Tampilkan kesalahan dari server per bagian form.
- Setelah simpan, kembali ke detail tugas dengan status draf.

**Cara memastikan selesai:**
- Tugas 4 jenis soal bisa disimpan sebagai draf.
- Soal Kode tanpa bahasa ditolak dengan pesan jelas.
- Soal Jawaban Singkat tanpa kunci ditolak.
- Form ubah memuat soal yang sudah ada dan bisa menyimpan perubahan.
- `npm run build` dan `npm run lint` lulus.

---

### FE-12 — Monitoring dan Ekspor CSV

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** FE-10 dan BE-15, BE-18

**Tujuan sederhana:** Guru melihat status semua siswa pada satu tugas, indikator proses, dan bisa mengunduh nilai dalam bentuk CSV.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id` | Saat halaman monitoring dibuka | Tidak ada | Judul, kelas, status, tenggat |
| 2 | GET | `/api/v1/teacher/assignments/:id/submissions?status=&search=&page=1&limit=20` | Saat halaman dibuka, filter diubah, pindah halaman | `status`, `search`, `page`, `limit` | `items[]` berisi status, nilai, `paste_ratio`, `typing_cpm`, `tab_leaves`, `level` |
| 3 | GET | `/api/v1/teacher/assignments/:id/export.csv` | Saat tombol "Ekspor CSV" ditekan | Tidak ada | Berkas CSV |

**Yang dikerjakan:**
- Tabel monitoring: nama siswa, status, waktu submit, nilai, rasio tempel, level.
- Filter status dan pencarian nama.
- Klik baris membuka `/guru/review/:submissionId`.
- Tombol ekspor mengunduh berkas dari server, bukan membuat CSV di browser.
- Tampilkan keadaan kosong "Belum ada siswa yang mengumpulkan".
- Jangan menghitung level di frontend; pakai nilai dari server.

**Cara memastikan selesai:**
- Tabel menampilkan data siswa yang benar.
- CSV terunduh dan isinya sama dengan tabel.
- Filter dan pencarian bekerja.
- `npm run build` dan `npm run lint` lulus.

---

### FE-13 — Siswa Melihat Tugas dan Memberi Persetujuan

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** FE-04 dan BE-11

**Tujuan sederhana:** Siswa melihat tugas kelasnya, membaca instruksi dan soal, mencentang persetujuan pencatatan, lalu mulai mengerjakan.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/student/dashboard` | Saat dashboard siswa dibuka | Tidak ada | Jumlah tugas per status, `nearest_deadlines[]` |
| 2 | GET | `/api/v1/student/assignments?status=&subject_id=&page=1&limit=20` | Saat halaman Tugas Saya dibuka dan filter diubah | `status`, `subject_id`, `page`, `limit` | `items[]`, `total` |
| 3 | GET | `/api/v1/student/assignments/:id` | Saat detail tugas dibuka | Tidak ada | Judul, instruksi, tenggat, batas waktu, `recording_notice`, `questions[]`, `submission_status`, `submission_id` |
| 4 | POST | `/api/v1/student/assignments/:id/start` | Saat tombol "Mulai mengerjakan" ditekan | `consent: true` | `submission_id`, `expires_at`, `remaining_seconds`, `questions[]` |

**Yang dikerjakan:**
- Dashboard dan daftar tugas memakai data dari server, bukan daftar contoh.
- Detail tugas menampilkan kartu "Yang dicatat" dan teks pemberitahuan dari `recording_notice`.
- Persetujuan berupa **kotak centang yang harus dicentang**, bukan teks statis.
- Tombol mulai nonaktif sampai kotak centang diisi.
- Kalau sudah ada pengerjaan `in_progress`, tombol berubah menjadi "Lanjutkan mengerjakan".
- Kalau sudah dikumpulkan, arahkan ke halaman baca-saja.
- Kalau tugas ditutup atau tenggat lewat, tombol dinonaktifkan dan alasannya ditampilkan.
- Setelah mulai, arahkan ke `/siswa/workspace/:submissionId`.
- Tampilkan kesalahan `CONSENT_REQUIRED`, `DEADLINE_PASSED`, dan `ALREADY_SUBMITTED`.

**Cara memastikan selesai:**
- Siswa tidak bisa mulai tanpa mencentang persetujuan.
- Setelah mulai, pengerjaan terbuka dan nomornya ada di alamat halaman.
- Siswa lain tidak bisa membuka tugas yang bukan kelasnya.
- `npm run build` dan `npm run lint` lulus.

---

### FE-14 — Workspace Siswa: Simpan Otomatis, Timer, dan Kumpulkan

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** FE-13 dan BE-13

**Tujuan sederhana:** Siswa mengerjakan soal, jawabannya tersimpan otomatis, sisa waktu diambil dari server, dan pengumpulan benar-benar tersimpan. Setelah dikumpulkan, jawaban tidak bisa diubah.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/student/submissions/:id/workspace` | Saat workspace dibuka dan saat kembali ke tab | Tidak ada | `remaining_seconds`, `expires_at`, `questions[]` beserta `answer_id` dan `content` |
| 2 | PUT | `/api/v1/student/answers/:answerId` | Sekitar 800 ms setelah siswa berhenti mengetik | `content` | `saved_at`, `length` |
| 3 | POST | `/api/v1/student/submissions/:id/submit` | Saat siswa mengonfirmasi kumpulkan | Tidak ada | Status `submitted`, `submitted_at`, `total_score` |
| 4 | GET | `/api/v1/student/submissions/:id` | Saat membuka halaman terkirim/ditutup | Tidak ada | Data pengerjaan dan jawaban untuk baca-saja |
| 5 | GET | `/api/v1/student/submissions/:id/result` | Saat halaman hasil dibuka | Tidak ada | `total_score`, `general_feedback`, `graded_at`, `answers[]` |

**Yang dikerjakan:**
- Muat jawaban awal dari workspace, bukan dari `starterAnswers`.
- Simpan otomatis dengan jeda 800 ms; tampilkan "Menyimpan...", "Tersimpan pukul HH:MM:SS", dan "Gagal menyimpan, mencoba lagi".
- Kalau simpan gagal, ulangi maksimal 3 kali, lalu tampilkan tombol "Coba lagi".
- Timer memakai `remaining_seconds` dari server. Jangan hanya mengurangi angka di browser; panggil ulang workspace saat tab kembali aktif.
- Saat waktu habis, kunci kotak jawaban dan tampilkan pemberitahuan; tombol kumpulkan tetap aktif.
- Pindah soal memakai daftar soal dari server.
- Konfirmasi kumpulkan menampilkan jumlah soal terjawab dan belum.
- Setelah kumpul berhasil, arahkan ke halaman sukses, lalu halaman baca-saja.
- Halaman hasil menampilkan nilai dan feedback; jangan tampilkan kunci jawaban.
- Tampilkan kesalahan `TIME_EXPIRED`, `SUBMISSION_LOCKED`, dan `ALREADY_SUBMITTED`.

**Cara memastikan selesai:**
- Mengetik lalu refresh, jawaban tetap ada.
- Timer sesuai waktu server, bukan jam komputer.
- Mengumpulkan benar-benar mengubah status dan mengunci jawaban.
- Halaman hasil menampilkan nilai setelah guru menilai.
- `npm run build` dan `npm run lint` lulus.

---

### FE-15 — Pencatat Aktivitas dan CodeMirror

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** FE-14 dan BE-14

**Tujuan sederhana:** Setiap kali siswa mengetik, menghapus, menempel, menjatuhkan teks, atau berpindah tab, aplikasi mencatatnya dan mengirimkannya ke server. Ini inti produk LearnTrace.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/student/submissions/:id/events` | Setiap 3 detik, saat 20 aktivitas terkumpul, saat tab disembunyikan, dan sebelum mengumpulkan | `events[]` (`seq`, `type`, `answer_id`, `client_offset_ms`, `payload`) | `accepted`, `skipped`, `last_seq` |

**Aktivitas yang dicatat:**

| Kejadian di browser | Jenis yang dikirim | Isi `payload` |
|---|---|---|
| Mengetik teks | `type` | `position`, `text`, `length` |
| Menghapus teks | `delete` | `position`, `length` |
| Menempel teks | `paste` | `position`, `text`, `length` |
| Menjatuhkan teks | `drop` | `position`, `text`, `length` |
| Keluar dari kotak jawaban | `blur` | `{}` |
| Kembali ke kotak jawaban | `focus` | `{}` |
| Tab disembunyikan | `tab_hidden` | `{}` |
| Tab kembali terlihat | `tab_visible` | `{}` |
| Mulai mengerjakan | `session_start` | `{}` |
| Pindah soal | `question_switch` | `from_question_id`, `to_question_id` |
| Menekan kumpulkan | `submit` | `{}` |

**Cara kerja antrean:**
- Setiap aktivitas mendapat `seq` naik mulai dari 1 per pengerjaan.
- `client_offset_ms` dihitung dari `performance.now()` dikurangi waktu mulai sesi.
- Kumpulkan aktivitas di memori; kirim setiap 3 detik atau saat jumlahnya 20.
- Kirim juga saat tab disembunyikan dan tepat sebelum mengumpulkan.
- Kalau kiriman gagal, ulangi dengan `seq` yang sama; jangan membuat nomor baru.
- Simpan antrean yang belum terkirim di `sessionStorage` agar tidak hilang saat refresh.
- Setelah server menerima, hapus dari antrean.
- Tampilkan toast "Teks tempelan terdeteksi dan dicatat" dan "Kamu meninggalkan halaman tugas" berdasarkan aktivitas sungguhan, bukan penghitung karangan.
- Hapus angka awal `pastes = 1` dan `leaves = 2`; hitung dari aktivitas.

**CodeMirror:**
- Pasang `@uiw/react-codemirror`, `@codemirror/lang-python`, dan `@codemirror/lang-sql`.
- Muat hanya untuk soal `code` dan `query`, secara lazy agar halaman tidak berat.
- Tetap catat aktivitas dari perubahan editor (bukan hanya dari `<textarea>`).
- Pertahankan nomor baris dan mode bahasa.
- Soal `essay` dan `short` tetap memakai kotak teks biasa.

**Cara memastikan selesai:**
- Mengetik, menghapus, dan menempel menghasilkan baris di `ActivityEvent`.
- Urutan `seq` tidak dobel setelah refresh atau kirim ulang.
- Pindah tab tercatat dan toast muncul.
- Replay di halaman guru bisa memutar aktivitas tersebut.
- Soal Kode dan Query memakai CodeMirror.
- `npm run build` dan `npm run lint` lulus.

---

### FE-16 — Halaman Tinjau: Jawaban, Replay, Linimasa, dan Penilaian

**Dikerjakan oleh:** Frontend 2 (dibantu Frontend 3)
**Bisa dimulai setelah:** FE-12, FE-15, BE-16, BE-17

**Tujuan sederhana:** Guru membuka satu pengerjaan siswa, melihat jawaban dan bagian yang ditempel, memutar replay, membaca linimasa, lalu memberi nilai dan feedback.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/submissions/:id` | Saat halaman Tinjau dibuka | Tidak ada | Jawaban, `metrics`, `level`, `level_reason`, nilai dan feedback yang sudah ada |
| 2 | GET | `/api/v1/teacher/submissions/:id/replay?answer_id=` | Saat tab Replay dibuka atau soal diganti | `answer_id` (opsional) | `answers[]`, `events[]` |
| 3 | GET | `/api/v1/teacher/submissions/:id/timeline` | Saat tab Linimasa dibuka | Tidak ada | `items[]` kejadian sesi |
| 4 | PUT | `/api/v1/teacher/submissions/:id/grade` | Saat tombol simpan nilai ditekan | `answers[]` (`answer_id`, `score`, `feedback`), `general_feedback` | `total_score`, `graded_at` |
| 5 | POST | `/api/v1/teacher/submissions/:id/auto-grade` | Saat tombol "Nilai otomatis jawaban singkat" ditekan | Tidak ada | `updated_count`, `answers[]` |
| 6 | GET | `/api/v1/teacher/assignments/:id/submissions?page=1&limit=20` | Saat guru pindah ke siswa berikutnya/sebelumnya | `page`, `limit` | Daftar pengerjaan untuk navigasi |
| 7 | GET | `/api/v1/teacher/assignments/:id` | Saat header halaman dibutuhkan | Tidak ada | Judul tugas, kelas, tenggat |

**Yang dikerjakan:**
- Tab **Jawaban**: tampilkan jawaban per soal, sorot bagian yang ditempel, dan tampilkan kartu indikator (rasio tempel, jumlah tempelan, karakter per menit, keluar tab, level, alasan level).
- Tab **Replay**: pemutar waktu dengan tombol putar/jeda, kecepatan, dan slider. Teks dibentuk ulang dari event. Klik kejadian untuk melompat ke detik tersebut.
- Tab **Linimasa**: daftar kejadian sesi, termasuk durasi keluar tab. Klik butir untuk melompat ke replay.
- Tab **Penilaian**: input nilai per soal (maksimal sebesar bobot), feedback per soal, feedback umum, tombol nilai otomatis untuk jawaban singkat, dan tombol simpan.
- Tampilkan status simpan: menyimpan, tersimpan, gagal.
- Navigasi siswa sebelumnya/berikutnya tanpa kembali ke monitoring.
- **Hapus atau sembunyikan** tab Kemiripan dan Referensi AI karena di luar P0; jangan biarkan tombol yang tidak berfungsi.
- Tampilkan catatan netral: "Dibuat otomatis dari log. Bukan bukti pelanggaran. Keputusan ada pada guru."

**Cara memastikan selesai:**
- Guru melihat jawaban, sorotan tempelan, metrik, dan level dari server.
- Replay berjalan dari event sungguhan, bukan data contoh.
- Linimasa menampilkan keluar/masuk tab.
- Nilai otomatis jawaban singkat mengisi nilai yang benar.
- Simpan nilai berhasil dan siswa melihat hasilnya.
- Tidak ada tab Kemiripan/AI yang bisa diklik.
- `npm run build` dan `npm run lint` lulus.

---

## 7. Pembagian per orang

| Slot | Task | Catatan |
|---|---|---|
| **Backend 1** | BE-01, BE-02, BE-05, BE-06, BE-14, BE-15, BE-16, BE-17 | Fokus pada aturan database, login, dashboard admin, aktivitas, metrik, replay, penilaian |
| **Backend 2** | BE-01 (bareng), BE-03, BE-04, BE-07, BE-08, BE-09, BE-10, BE-11, BE-12, BE-13, BE-18 | Fokus pada kelas, mapel, tugas, alur siswa, ekspor, data demo |
| **Frontend 1** | FE-01, FE-02, FE-03, FE-05, FE-08 | Fondasi API, sesi, login, halaman pengguna dan mapel |
| **Frontend 2** | FE-04, FE-06, FE-07, FE-09, FE-10, FE-11, FE-12, FE-16 | Halaman admin kelas, guru, monitoring, Tinjau |
| **Frontend 3** | FE-04 (bareng), FE-13, FE-14, FE-15, FE-16 (bantu) | Halaman siswa, workspace, pencatat aktivitas, CodeMirror |

**Aturan bantuan:**
- Kalau salah satu backend selesai lebih cepat, bantu test dan perbaiki kesalahan, jangan mengambil task frontend yang butuh konteks desain.
- Kalau frontend menunggu API, lanjutkan bagian tampilan dan keadaan memuat/gagal; jangan menganggur.
- Setiap task yang selesai langsung dicentang di dokumen ini dan dicatat di PR.

---

## 8. Aturan kolaborasi

- **Pertemuan harian 10 menit:** apa yang selesai, apa yang dikerjakan, apa yang menghambat.
- **Satu task satu cabang:** contoh `feat/BE-02-akun-pengguna`, `feat/FE-15-pencatat-aktivitas`.
- **PR ke `main`:** minimal satu reviewer. Jangan push langsung ke `main`.
- **Perubahan bentuk API:** wajib memperbarui dokumen ini dan memberi tahu frontend pada hari yang sama.
- **Setelah BE-01 selesai:** semua orang menjalankan `go run ./cmd/migrate fresh` satu kali, lalu memberi tahu di grup.
- **Bruno/Postman:** setiap alamat API baru ditambahkan ke koleksi, supaya bisa dicoba tanpa frontend.
- **Jangan commit** `backend/.env`, `node_modules`, atau berkas build.
- **Kalau terhambat lebih dari 2 jam:** tanya di grup, jangan diam sampai akhir hari.

---

## 9. Checklist demo akhir

| No | Yang diuji | Cara menguji | Lulus jika |
|---|---|---|---|
| 1 | Admin menyiapkan data | Login admin, buat mapel, kelas, guru, siswa, tautkan mapel-guru ke kelas | Semua data muncul dan tersimpan setelah refresh |
| 2 | Aturan struktur | Coba siswa masuk dua kelas, guru dua mapel, dua guru untuk satu mapel di kelas yang sama | Semua percobaan ditolak dengan pesan jelas |
| 3 | Wajib ganti password | Login dengan akun baru | Diarahkan ke halaman ganti password dan tidak bisa lewat |
| 4 | Guru membuat tugas | Buat tugas 4 jenis soal, simpan draf, terbitkan | Tugas muncul di daftar siswa kelas itu |
| 5 | Persetujuan siswa | Buka detail tugas, coba mulai tanpa centang, lalu centang | Tanpa centang ditolak; setelah centang workspace terbuka |
| 6 | Simpan otomatis dan peringatan | Ketik, tempel teks, pindah tab | Jawaban tersimpan; muncul pemberitahuan tempel dan pindah tab |
| 7 | Mengumpulkan | Tekan kumpulkan dan konfirmasi | Status berubah, jawaban terkunci |
| 8 | Review guru | Buka monitoring, klik siswa, lihat jawaban | Sorotan tempelan, metrik, dan level tampil |
| 9 | Replay dan linimasa | Buka tab Replay dan Linimasa | Teks terputar ulang; durasi keluar tab terlihat |
| 10 | Nilai otomatis | Buat soal jawaban singkat, jawab benar dan salah | Nilai penuh untuk benar, 0 untuk salah |
| 11 | Penilaian manual | Isi nilai dan feedback, simpan | Total nilai benar; siswa melihat hasilnya |
| 12 | Ekspor CSV | Tekan ekspor di monitoring | Berkas terunduh dan isinya sesuai |
| 13 | Siswa tidak melihat indikator | Buka halaman hasil siswa | Hanya nilai dan feedback, tanpa metrik/level |
| 14 | Izin antar siswa | Siswa A mencoba membuka pengerjaan siswa B lewat alamat | Ditolak 403/404 |
| 15 | Izin antar guru | Guru A membuka tugas/kelas guru B | Ditolak 403/404 |
| 16 | Admin tidak menyentuh data pengerjaan | Admin mencoba alamat submission/answer/event/replay/nilai | Ditolak 403 |
| 17 | Pesan gagal | Matikan server saat menyimpan/mengumpulkan | Muncul pesan jelas dan jawaban tidak hilang |

---

## 10. Risiko dan hal yang harus dijaga

1. **Bentuk API berubah di tengah jalan.** Frontend akan mengejar terus dan waktu habis. Setiap perubahan wajib dicatat di dokumen ini dan diumumkan.
2. **Aktivitas terlalu banyak.** Kirim bertahap, jangan satu permintaan per ketukan. Batasi 200 aktivitas per kiriman.
3. **Timer dimanipulasi.** Sisa waktu selalu dari server; frontend hanya menampilkan.
4. **Database lokal terhapus.** `migrate fresh` hanya dijalankan sekali setelah BE-01 dan hanya di database pengembangan.
5. **Tampilan terlihat selesai padahal masih data contoh.** Setiap task frontend wajib menghapus data contoh di alur yang dikerjakan.
6. **Scope bertambah.** Kemiripan, AI, audit, dan pengaturan sistem tetap di luar P0. Kalau ingin dimasukkan, potong hal lain lebih dulu.
7. **Checkpoint hari ke-6 terlewat.** Jalankan daftar potong di §4.3 tanpa menunda; lebih baik demo inti berjalan daripada semua fitur setengah jadi.
8. **Tidak ada test frontend otomatis.** Kompensasi dengan checklist demo §9 dan `npm run build`/`npm run lint` di setiap PR.

---

## 11. Kalimat penutup untuk tim

Yang dinilai pada demo bukan jumlah halaman, tetapi **satu alur yang benar-benar berjalan dari awal sampai akhir**: admin menyiapkan data, guru menerbitkan tugas, siswa mengerjakan sambil aktivitasnya tercatat, guru melihat bukti proses dan menilai, siswa melihat hasil. Kalau waktu mepet, pastikan alur itu utuh lebih dulu, baru tambah kenyamanan.
