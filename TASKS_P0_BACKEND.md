# Task Backend P0 — LearnTrace

> **Panduan umum:** [`PANDUAN_TASKS_P0.md`](PANDUAN_TASKS_P0.md) — cara pakai, kondisi awal, batas scope, aturan umum API, jadwal, pembagian, checklist demo, dan risiko.
> **Task frontend:** [`TASKS_P0_FRONTEND.md`](TASKS_P0_FRONTEND.md).
> **Isi:** 18 task, `BE-01` sampai `BE-18`.
> **Aturan API umum:** bentuk jawaban, kode kesalahan, dan status ada di panduan §3.
> **Aturan selesai singkat:** alamat API bisa dicoba lewat Bruno/Postman, `go test ./...` lulus, dan jalur gagal ikut diuji.

## Daftar isi

| ID | Judul |
|---|---|
| `BE-01` | Aturan database yang mencegah data dobel |
| `BE-02` | Mengelola akun pengguna (guru & siswa) |
| `BE-03` | Mengelola kelas dan anggotanya |
| `BE-04` | Mengelola mapel dan penautan guru |
| `BE-05` | Melengkapi login dan keamanan sesi |
| `BE-06` | Dashboard admin |
| `BE-07` | Kelas dan dashboard guru |
| `BE-08` | Membuat dan mengubah draf tugas |
| `BE-09` | Menerbitkan dan menutup tugas |
| `BE-10` | Siswa melihat daftar dan detail tugas |
| `BE-11` | Siswa mulai mengerjakan dan menyetujui pencatatan |
| `BE-12` | Menyimpan jawaban otomatis dan memuat ulang workspace |
| `BE-13` | Mengumpulkan tugas dan melihat hasil |
| `BE-14` | Menerima catatan aktivitas dari browser |
| `BE-15` | Menghitung metrik dan menampilkan monitoring |
| `BE-16` | Menyediakan data replay dan linimasa |
| `BE-17` | Menilai jawaban dan penilaian otomatis jawaban singkat |
| `BE-18` | Ekspor CSV, data demo, dan test alur inti |

---

## Daftar task backend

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
| 1 | GET | `/api/v1/admin/users` | Admin | Parameter opsional: `role` (`teacher`/`student`), `search` (nama/email), `status` (`active`/`inactive`), `page`, `limit` | `data.items[]` berisi `id`, `student_id` (ID profil siswa; `null` untuk guru), `name`, `email`, `role`, `is_active`, `must_change_password`, `class_id`, `class_name`, `subject_id`, `subject_name`; ditambah `data.total`, `data.page`, `data.limit` |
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
| `SESSION_REVOKED` | Tanda login lama sudah tidak berlaku setelah password direset/diubah |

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

**Catatan implementasi:** Endpoint tersedia sebagai `GET /api/v1/admin/dashboard` dan terdaftar pada router produksi. `warnings[]` dikembalikan sebagai objek `{code,message}` dengan kode `STUDENTS_WITHOUT_CLASS`, `TEACHERS_WITHOUT_SUBJECT`, atau `CLASSES_WITHOUT_SUBJECT`; `recent_users[]` berisi maksimal lima akun dari waktu pembuatan terbaru. Tidak ada jawaban/event siswa yang dibaca.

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
| 2 | GET | `/api/v1/student/assignments` | Siswa | Parameter opsional: `status` (`not_started`/`in_progress`/`submitted`/`graded`/`closed`), `subject_id`, `page`, `limit` | `data.items[]` berisi `id`, `title`, `subject_id`, `subject_name`, `class_name`, `due_at`, `status` (status submission), `assignment_status` (`published`/`closed`), `question_count`, `score` (hanya jika sudah dinilai); `data.subject_options[]` untuk filter mapel |
| 3 | GET | `/api/v1/student/assignments/:id` | Siswa | Tidak ada | `id`, `title`, `instructions`, `due_at`, `time_limit_minutes`, `status`, `submission_status`, `submission_id`, `consent_at`, `recording_notice`, `questions[]` (`id`, `order_no`, `type`, `prompt`, `language`, `weight`). Tugas tertutup tetap dapat dibaca siswa kelasnya; draf dan tugas di luar kelas ditolak. |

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

**Catatan perbaikan dashboard (11 Nov 2026):** Subquery penghitungan status pada `GetDashboardCounts` memilih `id` tanpa nama tabel setelah join `Assignment` dan `ClassSubject`, sehingga MySQL mengembalikan `Column 'id' in field list is ambiguous` dan endpoint dashboard merespons 500. Kedua subquery kini memilih `Assignment.id` secara eksplisit.

**Catatan integrasi FE-13 (11 Nov 2026):** Item daftar kini menyertakan `subject_id` dan `assignment_status` secara terpisah dari status submission, serta `subject_options[]` berisi semua mapel di kelas siswa. GET detail melayani tugas `closed` untuk ditampilkan secara baca-saja setelah otorisasi kelas berhasil; tugas `draft` tetap tidak tersedia bagi siswa.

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
**Catatan:** BE-15 adalah acuan monitoring yang terkait; BE-16 dapat dikerjakan terpisah dan tidak diblokir oleh BE-15.

**Tujuan sederhana:** Guru bisa memutar ulang proses pengetikan dan melihat urutan kejadian sesi, bukan hanya jawaban akhirnya.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/submissions/:id/replay` | Guru | Parameter opsional: `answer_id`, `after_seq`, `limit` | `submission_id`, `answers[]` (`answer_id`, `question_id`, `type`), `events[]` (`seq`, `type`, `answer_id`, `client_offset_ms`, `payload`, `created_at`), `has_more` |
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
- Jawaban yang dikirim pada penilaian manual boleh sebagian; jawaban lain tidak
  diubah, dan jawaban tanpa nilai dihitung 0 pada `total_score`.
- Endpoint auto-grade hanya memperbarui nilai jawaban singkat dan total nilai;
  status pengerjaan tetap `submitted` sampai guru menyimpan penilaian manual.
- Auto-grade ditolak setelah pengerjaan berstatus `graded` supaya nilai resmi
  tidak berubah tanpa aksi guru.
- Nilai yang sudah ditetapkan manual tidak ditimpa oleh pemanggilan auto-grade.
- Penilaian manual wajib mengirim minimal satu jawaban; `general_feedback` yang
  tidak dikirim tidak menghapus feedback yang sudah tersimpan.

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
