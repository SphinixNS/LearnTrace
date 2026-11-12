# Task Frontend P0 — LearnTrace

> **Panduan umum:** [`PANDUAN_TASKS_P0.md`](PANDUAN_TASKS_P0.md) — cara pakai, kondisi awal, batas scope, aturan umum API, jadwal, pembagian, checklist demo, dan risiko.
> **Task backend:** [`TASKS_P0_BACKEND.md`](TASKS_P0_BACKEND.md).
> **Isi:** 16 task, `FE-01` sampai `FE-16`.
> **Aturan API umum:** bentuk jawaban, kode kesalahan, dan status ada di panduan §3.
> **Aturan selesai singkat:** halaman memakai API (bukan `data.ts`), ada keadaan memuat/kosong/gagal, serta `npm run build` dan `npm run lint` lulus.

## Daftar isi

| ID | Judul |
|---|---|
| `FE-01` | Fondasi sambungan ke server |
| `FE-02` | Login sungguhan, sesi, dan penjagaan halaman |
| `FE-03` | Ganti password dan halaman profil |
| `FE-04` | Rute berparameter dan pola memuat data |
| `FE-05` | Halaman Pengguna untuk Admin |
| `FE-06` | Halaman Kelas untuk Admin |
| `FE-07` | Detail Kelas untuk Admin: siswa dan mapel |
| `FE-08` | Halaman Mapel dan Dashboard Admin |
| `FE-09` | Dashboard dan Kelas Guru |
| `FE-10` | Daftar dan Detail Tugas Guru |
| `FE-11` | Form Membuat dan Mengubah Tugas |
| `FE-12` | Monitoring dan Ekspor CSV |
| `FE-13` | Siswa Melihat Tugas dan Memberi Persetujuan |
| `FE-14` | Workspace Siswa: Simpan Otomatis, Timer, dan Kumpulkan |
| `FE-15` | Pencatat Aktivitas dan CodeMirror |
| `FE-16` | Halaman Tinjau: Jawaban, Replay, Linimasa, dan Penilaian |

---

## Daftar task frontend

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
- Kalau ada respons `401 SESSION_REVOKED` (password direset/diubah), hapus tanda login dan arahkan ke `/login`.
- Setelah ganti password berhasil, hapus tanda login lama lalu minta pengguna login ulang; backend sudah membatalkan token lama.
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

**Catatan kontrak:** tidak ada perubahan bentuk API. Halaman detail memakai endpoint yang sudah ditetapkan pada FE-07, FE-09, FE-10, FE-13, FE-14, dan FE-16.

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

**Catatan implementasi (FE-07):**
- Tidak ada perubahan bentuk API yang merusak. Halaman memakai kesembilan alamat di atas sesuai panduan §3.
- `GET /admin/users` kini juga mengirim `student_id` (ID profil `Student`). Endpoint keanggotaan kelas memakai ID profil ini, bukan `id` akun `User`, sehingga tombol pindah tidak lagi berakhir dengan `STUDENT_NOT_FOUND`. Field ini hanya tambahan; `id` tetap ID akun untuk halaman Pengguna.
- Konfirmasi pemindahan memakai `class_id`/`class_name` dari daftar siswa; bila data itu sudah tidak cocok, balasan `STUDENT_ALREADY_HAS_CLASS` tetap memunculkan konfirmasi yang sama sebelum mengirim `move: true`.
- Pilihan guru disaring di layar dari `subject_id` pada `/admin/teachers/options`, dan server tetap menolak dengan `TEACHER_SUBJECT_MISMATCH` sebagai pengaman.
- Impor CSV keanggotaan dihapus dari halaman ini karena di luar P0 (§2.2); halaman tidak lagi memakai `frontend/src/app/data.ts`.
- `GET /admin/subjects`, `GET /admin/teachers/options`, dan `/admin/class-subjects` kini terdaftar di router produksi (sebelumnya handler BE-04 belum dipasang pada `router.New`).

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

**Catatan implementasi (FE-08):**
- Daftar mapel memakai pencarian/paginasi API; tambah, ubah, dan hapus memanggil endpoint BE-04. Konflik `SUBJECT_IN_USE` ditampilkan dengan pesan khusus.
- Dashboard memakai `GET /admin/dashboard`, menampilkan total pengguna/guru/siswa/kelas/mapel, warning dengan `code` dan `message`, serta maksimal 5 akun terbaru. Dashboard tidak meminta data pengerjaan/jawaban siswa.
- Backend BE-06 kini menyediakan endpoint dashboard DB-backed. `warnings[]` berbentuk objek `{code,message}` sesuai §6; kode warning yang didukung `STUDENTS_WITHOUT_CLASS`, `TEACHERS_WITHOUT_SUBJECT`, dan `CLASSES_WITHOUT_SUBJECT`.
- Tidak ada perubahan bentuk request API mapel; `warnings[]` mengikuti bentuk objek yang telah ditetapkan kontrak BE-06, bukan string.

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

**Catatan implementasi (FE-09):**
- Dashboard memakai `GET /teacher/dashboard`, halaman kelas memakai `GET /teacher/classes`, dan detail kelas memakai `GET /teacher/classes/:id`; ketiganya tidak lagi memakai data contoh dari `frontend/src/app/data.ts`.
- Bentuk detail kelas mengikuti respons BE-07: `subjects[]`, `students[]`, dan `assignments[]`. Jumlah siswa/tugas dihitung dari panjang array karena detail kelas tidak mengirim `subject_name`, `student_count`, atau `assignment_count`.
- `nearest_deadlines[]` memakai field `assignment_id`, `title`, `class_name`, dan `due_at` sesuai BE-07.
- Balasan 403 ditampilkan sebagai keadaan gagal dengan tombol coba lagi; 404 memakai halaman tidak ditemukan. Tidak ada tombol tambah/ubah/hapus di halaman kelas guru.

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

**Catatan implementasi (FE-10):**
- Daftar tugas memakai `/teacher/assignments` dengan filter status/kelas dan paginasi; pilihan kelas memakai `/teacher/classes`. Detail memakai `/teacher/assignments/:id`.
- Terbitkan, tutup, dan hapus draf hanya tersedia pada status yang sesuai, memakai konfirmasi, dan memanggil endpoint BE-09. Daftar soal yang dikunci ditampilkan sebelum menerbitkan.
- Setelah aksi berhasil, status daftar diarahkan ke tab yang sesuai. `NO_QUESTIONS`, `DEADLINE_IN_PAST`, dan `ASSIGNMENT_HAS_SUBMISSIONS` ditampilkan dengan pesan khusus.
- Tidak ada perubahan kontrak API. Halaman daftar/detail tidak lagi memakai data tugas dari `frontend/src/app/data.ts`; tidak membaca atau mencatat konten jawaban siswa.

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

**Catatan implementasi:** Dashboard, daftar, detail, dan mulai tugas terhubung ke endpoint FE-13. Konfirmasi mulai memakai checkbox wajib dan mengirim `consent: true`; respons mulai diarahkan ke workspace menggunakan `submission_id`. Implementasi hanya mengubah frontend.

**Catatan integrasi:** Respons daftar BE-10 kini menyertakan `subject_id` dan `assignment_status` agar mapel dapat dipilih dan tugas tertutup dapat dikenali tanpa mengacaukan status submission. Detail tugas tertutup tetap dapat dibaca oleh siswa yang berhak di kelasnya; draf tetap ditolak. Tombol mulai untuk tugas tutup/tenggat lewat nonaktif, sedangkan pengerjaan yang sudah berjalan tetap dapat dilanjutkan.

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** FE-04 dan BE-11

**Tujuan sederhana:** Siswa melihat tugas kelasnya, membaca instruksi dan soal, mencentang persetujuan pencatatan, lalu mulai mengerjakan.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/student/dashboard` | Saat dashboard siswa dibuka | Tidak ada | Jumlah tugas per status, `nearest_deadlines[]` |
| 2 | GET | `/api/v1/student/assignments?status=&subject_id=&page=1&limit=20` | Saat halaman Tugas Saya dibuka dan filter diubah | `status`, `subject_id`, `page`, `limit` | `items[]` (`subject_id`, `assignment_status`), `subject_options[]`, `total` |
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

**Catatan implementasi (11 Nov 2026):** Filter mapel memakai `subject_options[]` dari API; assignment dan status submission dibedakan, sehingga tugas tertutup tetap dapat dibuka secara baca-saja tanpa menawarkan mulai baru. BE-10 mengembalikan detail tugas tertutup hanya setelah memverifikasi kelas siswa.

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

**Catatan implementasi FE-14:** Workspace memakai GET workspace untuk soal, jawaban, dan timer; PUT answer untuk autosave 800 ms (maksimal tiga retry otomatis dan retry manual); serta POST submit sebelum membuka halaman sukses dan baca-saja. Timer disegarkan ulang dari server saat tab aktif kembali. Kode `TIME_EXPIRED`, `SUBMISSION_LOCKED`, dan `ALREADY_SUBMITTED` ditangani pada alur simpan/kumpul.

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

**Catatan implementasi FE-16:** Halaman tinjau memuat detail, replay, linimasa, dan daftar navigasi melalui API guru. Replay mengambil seluruh halaman event dengan `after_seq` (tanpa `answer_id`) supaya event dapat dipakai untuk sorotan tempelan lintas soal; penanda tempelan hanya ditampilkan bila teks hasil rekonstruksi cocok dengan jawaban server. Tab Kemiripan/Referensi AI tidak ditampilkan. Input editor tidak lagi mengirim event `blur`/`focus`, karena server menghitung `blur` sebagai tab-leave sedangkan hitungan siswa hanya berdasarkan `visibilitychange`; mulai pengerjaan baru, hitungan guru tidak akan bertambah karena blur editor. Data event lama tetap memerlukan koreksi backend agar nilainya berubah. Auto-grade diikuti pemeriksaan dan penyimpanan nilai oleh guru. Validasi `tsc`, lint, dan build berhasil; build menampilkan peringatan ukuran chunk di atas 500 kB.
