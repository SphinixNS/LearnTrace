# Daftar Task Backend — LearnTrace

> **Acuan:** `project_brief.md` (v4), `LAPORAN_STATUS_PROJECT.md`
> **Cakupan:** seluruh P0 + P1 pada brief §7, ditambah perbaikan ketidaksesuaian yang ditemukan saat audit.
> **Di luar cakupan (P2, opsional):** saran nilai AI, penjelas kode, ringkasan miskonsepsi, bank soal, pengacakan, timer lanjutan. Tidak dihitung dalam definisi selesai.
> **Asumsi:** MySQL 8 + GORM + go-migrate (tanpa `AutoMigrate`), Go 1.27, API `REST /api/v1`, bahasa pesan Indonesia, JWT stateless.
> **Isi:** **104 task** dalam 12 epic — A Fondasi (11), B Auth (6), C Admin (20), D Tugas Guru (10), E Pengerjaan (9), F Event (6), G Metrik/Replay (7), H Kemiripan (6), I AI (9), J Penilaian (5), K Audit/Keamanan (6), L Kualitas/Demo (9).

---

## 0. Cara Memakai Daftar Ini

- Satu task = satu unit kerja yang bisa selesai dan diverifikasi dalam ½–2 hari.
- Format ID: `BE-<Epic><Nomor>`, contoh `BE-B2`. Pakai ID ini di judul commit/PR.
- Kerjakan **epic A lebih dulu** — beberapa task lain bergantung pada perbaikan skema.
- Tanda `(P0)` wajib untuk demo inti §18; `(P1)` wajib untuk kelengkapan produk; `(ops)` boleh ditunda.
- Setiap task backend wajib menyertakan: validasi input, otorisasi per-resource, kode error yang konsisten, dan test.
- **Definition of Done per task:** kode + test lulus (`go test ./...`) + `go vet ./...` bersih + endpoint terdaftar di `router.go` + tidak ada konten jawaban siswa masuk ke log/AI (kecuali metrik).

---

## 1. Yang Sudah Ada (jangan dikerjakan ulang)

| Area | Status |
|---|---|
| Config env, koneksi MySQL/GORM, runner migrasi + `fresh`/`seed` | ✅ |
| 19 tabel + model GORM | ✅ (dengan perbaikan di epic A) |
| Seeder dasar 3 akun + kelas + mapel + junction | ✅ (dataset demo di BE-L7) |
| JWT generate/validate, middleware `Authenticate` + `RequireRoles`, CORS | ✅ (dengan perbaikan di BE-A8/B4) |
| Format respons seragam + `NoRoute` 404 | ✅ |
| `POST /auth/login` (bcrypt, `is_active`, JWT 24 jam) | ✅ (audit login di BE-K3) |
| Unit test auth/jwt/middleware/migrasi | ✅ |

---

## 2. Kontrak API Target

Semua di bawah prefix `/api/v1`. Format respons tetap `{success, message, data, error}`.

### Auth
| Method | Path | Akses | Status |
|---|---|---|---|
| POST | `/auth/login` | publik | ✅ ada |
| GET | `/auth/me` | semua login | BE-B1 |
| POST | `/auth/change-password` | semua login | BE-B2 |

### Admin (role `admin` saja)
| Method | Path | Status |
|---|---|---|
| GET | `/admin/dashboard` | BE-C15 |
| GET/POST | `/admin/users` | BE-C2, BE-C3 |
| PUT | `/admin/users/:id` | BE-C4 |
| PATCH | `/admin/users/:id/status` | BE-C5 |
| POST | `/admin/users/:id/reset-password` | BE-C6 |
| POST | `/admin/users/import` | BE-C7 |
| POST | `/admin/memberships/import` | BE-C8 |
| GET/POST | `/admin/classes` | BE-C9 |
| GET | `/admin/classes/:id` | BE-C10 |
| PUT/DELETE | `/admin/classes/:id` | BE-C9 |
| POST | `/admin/classes/:id/students` | BE-C11 |
| PATCH/DELETE | `/admin/classes/:id/students/:studentId` | BE-C11 |
| GET/POST | `/admin/subjects` | BE-C12 |
| PUT/DELETE | `/admin/subjects/:id` | BE-C12 |
| GET | `/admin/teachers/options` | BE-C14 |
| GET/POST | `/admin/class-subjects` | BE-C13 |
| DELETE | `/admin/class-subjects/:id` | BE-C13 |
| GET/PUT | `/admin/settings` | BE-C16 |
| PUT | `/admin/settings/ai-key` | BE-C17 |
| POST | `/admin/settings/ai-test` | BE-C18 |
| GET | `/admin/audit-logs` | BE-C19 |

### Guru (role `teacher` saja — **admin tidak diizinkan**)
| Method | Path | Status |
|---|---|---|
| GET | `/teacher/dashboard` | BE-D9 |
| GET | `/teacher/classes` | BE-D1 |
| GET | `/teacher/classes/:id` | BE-D1 |
| GET/POST | `/teacher/assignments` | BE-D8, BE-D2 |
| GET | `/teacher/assignments/defaults` | BE-D10 |
| GET/PUT/DELETE | `/teacher/assignments/:id` | BE-D8, BE-D2, BE-D7 |
| POST | `/teacher/assignments/:id/publish` | BE-D4 |
| POST | `/teacher/assignments/:id/close` | BE-D5 |
| GET | `/teacher/assignments/:id/submissions` | BE-G6 |
| GET | `/teacher/assignments/:id/similarity` | BE-H3 |
| GET | `/teacher/assignments/:id/export.csv` | BE-J4 |
| GET | `/teacher/submissions/:id` | BE-G5 |
| GET | `/teacher/submissions/:id/replay` | BE-G3 |
| GET | `/teacher/submissions/:id/timeline` | BE-G4 |
| GET/POST | `/teacher/answers/:id/summary` | BE-I5, BE-I7 |
| GET | `/teacher/answers/:id/references` | BE-I8 |
| PUT | `/teacher/submissions/:id/grade` | BE-J1 |

### Siswa (role `student` saja)
| Method | Path | Status |
|---|---|---|
| GET | `/student/assignments` | BE-E1 |
| GET | `/student/assignments/:id` | BE-E2 |
| POST | `/student/assignments/:id/start` | BE-E3 |
| GET | `/student/submissions/:id` | BE-E4 |
| PUT | `/student/submissions/:id/answers/:questionId` | BE-E5 |
| POST | `/student/submissions/:id/submit` | BE-E6 |
| POST | `/student/submissions/:id/events` | BE-F1 |
| GET | `/student/submissions/:id/result` | BE-E7 |

---

## 3. Epic A — Perbaikan Skema & Fondasi (kerjakan pertama)

### BE-A1 — Hapus soft delete `(P0)`
- [ ] Hapus `DeletedAt gorm.DeletedAt` dari model `Assignment`, `Class`, `Subject`, `Question`; hapus import `gorm.io/gorm` bila tak terpakai.
- [ ] Buat migrasi baru yang men-drop kolom `deleted_at` di keempat tabel (jangan edit migrasi lama yang mungkin sudah dijalankan).
- [ ] Perbarui komentar seeder yang masih menyebut soft delete.
- **AC:** `grep -r "DeletedAt" internal/` kosong; migrasi jalan di DB kosong dan DB lama; test lama tetap lulus.

### BE-A2 — Tambah constraint unik gabungan `(P0)`
> DSL go-migrate belum mendukung unique composite (lihat komentar di file migrasi). Gunakan migrasi dengan SQL mentah (`ALTER TABLE`), dijalankan sekali dan tercatat.
- [ ] `Submission` → `UNIQUE(assignment_id, student_id)`
- [ ] `Answer` → `UNIQUE(submission_id, question_id)`
- [ ] `ActivityEvent` → `UNIQUE(submission_id, seq)`
- [ ] `Question` → `UNIQUE(assignment_id, order_no)`
- [ ] `ClassSubject` → `UNIQUE(class_id, subject_id)`
- [ ] `TeacherSubject` → `UNIQUE(teacher_id, subject_id)` (prasyarat FK gabungan BE-A3)
- [ ] `AIReferenceAnswer` → `UNIQUE(question_id, model)`
- [ ] `SimilarityResult` → `UNIQUE(answer_id_a, answer_id_b)` + `CHECK (answer_id_a < answer_id_b)`
- **AC:** insert duplikat ditolak DB; test integrasi membuktikan tiap constraint; nama index konsisten `uq_<tabel>_<kolom>`.

### BE-A3 — FK gabungan `ClassSubject → TeacherSubject` `(P0)`
- [ ] Tambah `FOREIGN KEY (teacher_id, subject_id) REFERENCES TeacherSubject(teacher_id, subject_id) ON DELETE RESTRICT ON UPDATE RESTRICT`.
- [ ] Pastikan urutan kolom index di `TeacherSubject` cocok `(teacher_id, subject_id)`.
- **AC:** menautkan guru ke mapel yang bukan mapelnya ditolak di level DB (bukan hanya service); test integrasi.

### BE-A4 — Kolom JSON yang benar `(P1)`
- [ ] Ubah `ActivityEvent.payload`, `Question.alt_keywords`, `AuditLog.detail` dari `text` ke `json` (nullable).
- [ ] Validasi `json.Valid` sebelum simpan; tolak payload rusak dengan 400.
- **AC:** payload rusak tidak bisa masuk; query JSON MySQL berfungsi; migrasi mengubah tipe tanpa kehilangan data (uji di DB berisi data contoh).

### BE-A5 — Presisi waktu `ActivityEvent.created_at` `(P1)`
- [ ] Ubah ke `DATETIME(3)` (cek dukungan DSL; jika tidak, `ALTER TABLE ... MODIFY`).
- [ ] Pastikan pengisian tetap dari server, bukan browser.
- **AC:** dua event dalam milidetik berbeda bisa diurutkan; `seq` tetap penentu utama.

### BE-A6 — Guard perintah `migrate fresh` `(P0)`
- [ ] Tolak `fresh` bila `APP_ENV=production` atau DB name mengandung `prod`; minta flag `--force`.
- [ ] Cetak target host + nama DB sebelum eksekusi dan minta konfirmasi interaktif (kecuali `--yes`).
- **AC:** `fresh` tanpa izin tidak menghapus apa pun; pesan jelas.

### BE-A7 — Validasi konfigurasi `(P1)`
- [ ] Tolak start bila `JWT_SECRET` kosong/panjang < 32 karakter atau masih nilai default saat `APP_ENV=production`.
- [ ] Tambah field config baru: `SETTINGS_ENCRYPTION_KEY`, `AI_BASE_URL`, `AI_MODELS`, `AI_TIMEOUT_SECONDS`, `APP_BASE_URL`.
- [ ] Pesan error menyebut variabel env yang kurang, tanpa mencetak nilainya.
- **AC:** start gagal dengan pesan jelas bila config wajib tidak ada; test unit `config.Load`.

### BE-A8 — Perbaiki CORS `(P1)`
- [ ] Jangan pernah kirim `Access-Control-Allow-Origin: *` bersama `Allow-Credentials: true`.
- [ ] Refleksikan origin hanya bila ada di allowlist; tambah `Vary: Origin`.
- [ ] Pertahankan preflight `OPTIONS` 204.
- **AC:** test CORS: origin asing tidak mendapat header allow-origin; origin sah mendapat keduanya; preflight tetap 204.

### BE-A9 — Dokumentasi skema `(P1)`
- [ ] Hasilkan `docs/Schema_v4.sql` dari DB hasil migrasi (`mysqldump --no-data --routines=false`), rapikan.
- [ ] Tambah `docs/README.md` singkat: cara regenerasi, catatan bahwa SQL adalah acuan bila berbeda dengan ringkasan brief.
- **AC:** file ada, dapat diimpor ke DB kosong, isinya memuat seluruh constraint hasil BE-A2/A3.

### BE-A10 — CHECK constraint nilai enum `(P1)`
- [ ] `User.role IN ('admin','teacher','student')`
- [ ] `Assignment.status IN ('draft','published','closed')`
- [ ] `Submission.status IN ('not_started','in_progress','submitted','graded')`
- [ ] `Question.type IN ('essay','code','query','short')`
- [ ] Ambang `0..100` dan `high > medium` untuk similarity & paste.
- **AC:** nilai di luar daftar ditolak DB; test integrasi per constraint.

### BE-A11 — Index untuk monitoring `(P1)`
- [ ] `Submission(assignment_id, status)`, `ActivityEvent(submission_id, answer_id, seq)`, `Answer(submission_id)`.
- [ ] Cek `EXPLAIN` untuk query daftar submission per tugas.
- **AC:** tidak ada full table scan pada query monitoring.

---

## 4. Epic B — Auth Lengkap

### BE-B1 — `GET /auth/me` `(P0)`
- [ ] Handler + service: ambil `user_id` dari context, load user + profil peran.
- [ ] Respons: `{ id, email, role, name, must_change_password, profile: { id, class?: { id, name }, subject?: { id, name } } }` — nama kelas/mapel ikut dikirim agar UI tidak perlu request tambahan.
- [ ] Tolak 401 bila token tidak valid; 403 bila akun nonaktif.
- **AC:** refresh frontend bisa memulihkan sesi; test handler + service.

### BE-B2 — `POST /auth/change-password` `(P0)`
- [ ] Body `{ old_password, new_password }`; verifikasi password lama dengan bcrypt.
- [ ] Tolak password baru sama dengan lama, < 8 karakter; hash bcrypt cost 12.
- [ ] Set `must_change_password = false`; catat audit `password_changed`.
- [ ] Respons tanpa data sensitif. Catat sebagai keterbatasan demo: token lama tetap sah sampai kedaluwarsa (tidak ada `token_version`); status akun tetap dicek ulang di BE-B3.
- **AC:** flag di DB berubah; login berikutnya tidak lagi dipaksa ganti; test jalur sukses/gagal.

### BE-B3 — Cek status akun di middleware `(P0)`
- [ ] `Authenticate` memuat user dari DB (minimal kolom `role`, `is_active`) setiap request; tolak 401/403 bila nonaktif atau role berubah.
- [ ] Gunakan role dari DB, bukan hanya klaim JWT, agar perubahan role/nonaktif langsung berlaku.
- **AC:** akun yang dinonaktifkan langsung kehilangan akses meski token belum kedaluwarsa; test.

### BE-B4 — Pisahkan rute Admin dan Guru `(P0)`
- [ ] Hapus `"admin"` dari `RequireRoles` grup `/teacher`; pastikan grup `/student` tetap hanya `student`.
- [ ] Tambah test bahwa admin mendapat 403 pada seluruh endpoint guru/siswa, termasuk submission/review/nilai.
- [ ] Dokumentasikan matriks akses di `README` backend.
- **AC:** kriteria §18 no. 13 lulus; test role matrix.

### BE-B5 — Utilitas kebijakan password `(P1)`
- [ ] Fungsi bersama: panjang minimal, tidak sama dengan email, hash bcrypt, generator password sementara (≥ 10 karakter, mudah dibaca).
- [ ] Dipakai oleh change-password, reset password admin, dan impor CSV.
- **AC:** unit test semua aturan; tidak ada password plaintext tersimpan/log.

### BE-B6 — Test auth menyeluruh `(P0)`
- [ ] Test `me`, `change-password`, token kedaluwarsa, akun nonaktif, role berubah, admin ditolak di rute guru.
- [ ] Perbarui test lama bila respons login berubah.
- **AC:** `go test ./...` hijau; cakupan service auth ≥ 80%.

---

## 5. Epic C — Admin: Akun, Kelas, Mapel, Pengaturan, Audit

### BE-C1 — Repository profil pengguna `(P0)`
- [ ] Repository GORM untuk `User` + `Admin/Teacher/Student`, termasuk preload relasi, pencarian, paginasi, dan transaksi pembuatan akun+profil.
- [ ] Error sentinel: `ErrEmailTaken`, `ErrNotFound`, `ErrConflict`.
- **AC:** unit/integration test repository dengan DB uji.

### BE-C2 — Daftar pengguna `(P0)`
- [ ] `GET /admin/users?role=&status=&q=&page=&limit=`; urut nama; sertakan kelas/mapel tiap pengguna.
- [ ] Respons menyertakan `total`, `page`, `limit`.
- **AC:** filter, pencarian, paginasi benar; test handler.

### BE-C3 — Buat pengguna `(P0)`
- [ ] Body: `role` (`teacher`/`student` saja — admin tunggal dari seed), `name`, `email`, `class_id?` (siswa), `subject_id?` (guru).
- [ ] Buat `User` + profil dalam satu transaksi; password sementara acak; `must_change_password = true`.
- [ ] Validasi: email unik, kelas/mapel ada, guru hanya 1 mapel, siswa hanya 1 kelas (tawarkan "pindahkan" lewat C11, bukan buat kelas kedua).
- [ ] Respons mengembalikan password sementara **sekali**; catat audit.
- **AC:** akun bisa login dan dipaksa ganti password; duplikasi email/kelas/mapel ditolak; test.

### BE-C4 — Ubah pengguna `(P0)`
- [ ] `PUT /admin/users/:id`: nama, email (unik), kelas siswa / mapel guru.
- [ ] Role **tidak** dapat diubah setelah dibuat (keputusan default; dokumentasikan).
- [ ] Catat audit perubahan (tanpa password).
- **AC:** perubahan tercermin di `/auth/me`; email bentrok 409; test.

### BE-C5 — Aktif/nonaktifkan akun `(P0)`
- [ ] `PATCH /admin/users/:id/status` body `{ is_active }`.
- [ ] Larang menonaktifkan akun sendiri (admin tunggal).
- [ ] Catat audit; dampak langsung ke middleware BE-B3.
- **AC:** akun nonaktif tidak bisa login dan token lama tidak berlaku; test.

### BE-C6 — Reset password `(P0)`
- [ ] `POST /admin/users/:id/reset-password` → password sementara baru, `must_change_password = true`, tampil sekali di respons.
- [ ] Catat audit (tanpa password).
- **AC:** password lama tidak berlaku; login memaksa ganti; test.

### BE-C7 — Impor akun CSV `(P1)`
- [ ] `POST /admin/users/import` (multipart) dengan format kolom: `role, name, email, class, subject`; `role` hanya `guru`/`siswa`.
- [ ] Validasi per baris; proses dalam transaksi atau kumpulkan error per baris tanpa menggagalkan semua (pilih: simpan baris valid, laporkan yang gagal).
- [ ] Respons: `{ created: [{name,email,temp_password}], failed: [{row,reason}] }`.
- [ ] Batas ukuran file & jumlah baris; audit ringkasan impor.
- **AC:** file campuran valid/invalid menghasilkan laporan akurat; password sementara hanya di respons; test.

### BE-C8 — Impor keanggotaan CSV `(P1)`
- [ ] `POST /admin/memberships/import` untuk siswa→kelas dan guru→mapel.
- [ ] Terapkan aturan 1–1 dengan opsi pindahkan; laporkan konflik per baris.
- **AC:** siswa dengan kelas lama dipindahkan sesuai aturan; guru dengan mapel lain ditolak; test.

### BE-C9 — CRUD kelas `(P0)`
- [ ] `GET/POST /admin/classes`, `PUT/DELETE /admin/classes/:id`; nama unik.
- [ ] Hapus hanya bila tidak ada siswa/tugas (`ON DELETE RESTRICT`); kembalikan pesan yang menjelaskan.
- [ ] Audit setiap aksi.
- **AC:** kelas terpakai tidak bisa dihapus; test.

### BE-C10 — Detail kelas `(P0)`
- [ ] `GET /admin/classes/:id`: data kelas, daftar siswa (nama/email/status), daftar `ClassSubject` (mapel + guru), jumlah tugas & submission untuk indikator hapus.
- **AC:** satu request cukup untuk halaman detail; test.

### BE-C11 — Kelola keanggotaan siswa `(P0)`
- [ ] `POST /admin/classes/:id/students` (tambah), `PATCH .../students/:studentId` (pindah), `DELETE .../students/:studentId` (keluarkan).
- [ ] Siswa hanya boleh 1 kelas: penambahan saat sudah punya kelas → 409 dengan kode `STUDENT_ALREADY_IN_CLASS` + saran pindah.
- [ ] Cegah siswa punya submission aktif dipindah kelas tanpa peringatan (keputusan: tetap izinkan, catat audit + peringatan di respons).
- **AC:** aturan 1 siswa 1 kelas terjaga; test.

### BE-C12 — CRUD mapel `(P0)`
- [ ] `GET/POST /admin/subjects`, `PUT/DELETE /admin/subjects/:id`; nama unik.
- [ ] Hapus ditolak bila masih dipakai `TeacherSubject`/`ClassSubject`.
- **AC:** test RESTRICT + audit.

### BE-C13 — Penautan kelas–mapel–guru `(P0)`
- [ ] `GET/POST /admin/class-subjects`, `DELETE /admin/class-subjects/:id`.
- [ ] Validasi: `teacher_id` benar-benar mengajar `subject_id` (DB FK BE-A3), unik per `(class_id, subject_id)`.
- [ ] Tolak menghapus tautan bila sudah ada tugas (RESTRICT).
- **AC:** dua guru untuk mapel sama di satu kelas ditolak; test.

### BE-C14 — Opsi guru untuk penautan `(P1)`
- [ ] `GET /admin/teachers/options?subject_id=` → daftar guru yang mengajar mapel tsb (untuk dropdown UI).
- **AC:** hanya guru dengan mapel sesuai yang muncul.

### BE-C15 — Dashboard admin `(P0)`
- [ ] `GET /admin/dashboard`: jumlah siswa/guru/kelas/mapel/tugas aktif, status konfigurasi AI (aktif/tidak + jumlah model terdaftar), peringatan struktur (siswa tanpa kelas, guru tanpa mapel, kelas tanpa mapel).
- [ ] **Tidak** menyertakan data pengerjaan, indikator, atau nilai.
- **AC:** test memastikan payload bebas data submission.

### BE-C16 — Pengaturan sistem `(P0)`
- [ ] `GET/PUT /admin/settings`: ambang default similarity/paste, `ai_base_url`, `ai_models` (5), `ai_enabled`.
- [ ] Key API **tidak** dikembalikan; hanya status tersamar (`••••1234`).
- [ ] Validasi ambang `0..100`, high > medium; simpan ke `SystemSetting`.
- **AC:** nilai dipakai sebagai default tugas baru; test.

### BE-C17 — Simpan API key terenkripsi `(P1)`
- [ ] `PUT /admin/settings/ai-key`: enkripsi AES-GCM dengan `SETTINGS_ENCRYPTION_KEY`, simpan `is_secret = 1`.
- [ ] Jangan pernah mengembalikan key penuh; jangan log.
- **AC:** DB tidak menyimpan plaintext; dekripsi hanya di service AI; test.

### BE-C18 — Uji koneksi AI `(P1)`
- [ ] `POST /admin/settings/ai-test`: panggil tiap model dengan prompt minimal; kembalikan status per model + pesan error ringkas.
- [ ] Timeout pendek (mis. 10 detik/model) agar UI tidak menggantung.
- **AC:** hasil per model benar; kegagalan tidak membuat server error 500; test dengan mock HTTP.

### BE-C19 — Daftar log audit `(P1)`
- [ ] `GET /admin/audit-logs?action=&actor=&page=&limit=` urut terbaru.
- [ ] Jangan sertakan detail konten pengerjaan (hanya metadata aksi).
- **AC:** filter & paginasi benar; test.

### BE-C20 — Test aturan struktur `(P0)`
- [ ] Test API: siswa 2 kelas, guru 2 mapel, 2 guru untuk 1 mapel di kelas yang sama, tautan guru-mapel tidak cocok.
- [ ] Pastikan pesan error dapat ditampilkan UI (kode error stabil).
- **AC:** keempat kasus §18 no. 2 lulus lewat HTTP test.

---

## 6. Epic D — Kelas & Tugas (Guru)

### BE-D1 — Kelas guru (hanya-baca) `(P0)`
- [ ] `GET /teacher/classes` dan `GET /teacher/classes/:id` hanya untuk `ClassSubject` milik guru.
- [ ] Detail: daftar siswa (nama/email/status akun), daftar `ClassSubject` (`id`, nama mapel, nama guru), jumlah tugas — `class_subject_id` dipakai form buat tugas.
- **AC:** guru lain mendapat 404/403; test.

### BE-D2 — CRUD draf tugas `(P0)`
- [ ] `POST /teacher/assignments`, `PUT /teacher/assignments/:id` (draft), simpan tugas + soal sekaligus.
- [ ] Field: `class_subject_id`, `title`, `instructions`, `due_at`, `time_limit_minutes?`, ambang similarity/paste, `ai_reference_enabled`, `questions[]`.
- [ ] Ambang default diambil dari `SystemSetting` bila tidak dikirim.
- **AC:** draf tersimpan utuh dengan urutan soal; guru pemilik `ClassSubject` terverifikasi; test.

### BE-D3 — Validasi tugas & soal `(P0)`
- [ ] `due_at` harus di masa depan; `time_limit_minutes` ≥ 0.
- [ ] Total bobot = 100 (mengikuti UI), tiap bobot > 0.
- [ ] `type` ∈ essay/code/query/short; `language` wajib untuk code/query; `answer_key` + `alt_keywords` wajib untuk short.
- [ ] Minimal 1 soal; maksimum wajar (mis. 50).
- **AC:** tiap aturan punya test + pesan error spesifik.

### BE-D4 — Terbitkan tugas `(P0)`
- [ ] `POST /teacher/assignments/:id/publish`: status `published`, `published_at` = sekarang.
- [ ] Tolak bila soal kosong/tidak valid; tolak bila sudah published.
- [ ] Picu pembuatan referensi AI (BE-I3) bila `ai_reference_enabled` — **tidak boleh memperlambat/menggagalkan publish**.
- **AC:** siswa langsung melihat tugas setelah publish; AI gagal tidak membatalkan publish; test.

### BE-D5 — Tutup tugas `(P0)`
- [ ] `POST /teacher/assignments/:id/close`: status `closed`; siswa tidak bisa mulai/menyimpan lagi; submission yang sudah ada tetap bisa dinilai.
- **AC:** test start/save ditolak setelah closed.

### BE-D6 — Aturan edit setelah terbit `(P0)`
- [ ] Metadata (judul, instruksi, deadline, ambang) boleh diubah.
- [ ] Soal dikunci bila sudah ada submission berstatus `in_progress`/`submitted`/`graded`; kembalikan 409 `QUESTIONS_LOCKED`.
- **AC:** perubahan soal ditolak setelah siswa mulai; test.

### BE-D7 — Hapus draf `(P1)`
- [ ] `DELETE /teacher/assignments/:id` hanya status `draft` dan belum ada submission; jika published → arahkan ke `close`.
- **AC:** hapus tugas terbit ditolak dengan pesan jelas.

### BE-D8 — Daftar & detail tugas guru `(P0)`
- [ ] `GET /teacher/assignments?status=`: judul, kelas, mapel, status, deadline, jumlah soal, jumlah submission, jumlah dinilai.
- [ ] `GET /teacher/assignments/:id`: detail + soal + status + `submission_count` + `questions_locked` (untuk form edit).
- **AC:** hanya tugas pada `ClassSubject` guru; test isolasi antar guru.

### BE-D9 — Dashboard guru `(P0)`
- [ ] `GET /teacher/dashboard`: jumlah kelas, tugas aktif, submission menunggu penilaian, ringkasan per tugas terbaru.
- [ ] Tanpa data siswa lain di luar kelasnya.
- **AC:** test kepemilikan data.

### BE-D10 — Default ambang untuk form tugas `(P0)`
- [ ] `GET /teacher/assignments/defaults` → `{ similarity_high, similarity_medium, paste_high, paste_medium, ai_reference_enabled }` dari `SystemSetting` (fallback ke nilai default bila belum diatur).
- [ ] Hanya untuk guru; jangan membocorkan konfigurasi AI/API key.
- **AC:** form guru memakai nilai yang sama dengan default sistem; test.

---

## 7. Epic E — Pengerjaan Siswa

### BE-E1 — Daftar tugas siswa `(P0)`
- [ ] `GET /student/assignments?subject=`: hanya `published`/`closed` untuk kelas siswa; status per siswa (`Belum Mulai`/`Sedang Dikerjakan`/`Sudah Submit`/`Sudah Dinilai`), deadline, mapel, jumlah soal.
- [ ] Sertakan bendera `can_start` (deadline belum lewat, belum submit, status published).
- **AC:** siswa tidak melihat tugas kelas lain; test.

### BE-E2 — Detail tugas siswa `(P0)`
- [ ] `GET /student/assignments/:id`: info tugas, daftar soal **tanpa** `answer_key`/`alt_keywords`, durasi, aturan pencatatan, status submission.
- [ ] Tolak akses bila tugas bukan untuk kelas siswa.
- **AC:** tidak ada kebocoran kunci jawaban; test serialisasi.

### BE-E3 — Mulai pengerjaan + consent `(P0)`
- [ ] `POST /student/assignments/:id/start` body `{ consent: true }`; tolak bila consent bukan true.
- [ ] Validasi: published, belum lewat deadline, siswa di kelas, belum submit.
- [ ] Buat `Submission` (idempoten: jika sudah ada `in_progress`, kembalikan yang sama) + `consent_at`.
- [ ] Tentukan `started_at`; kembalikan `remaining_seconds` (null bila tanpa batas).
- **AC:** satu submission per (assignment, student) — dijaga unique BE-A2; test double-start.

### BE-E4 — Payload workspace `(P0)`
- [ ] `GET /student/submissions/:id`: status, sisa waktu, daftar soal, jawaban tersimpan, `consent_at`, `server_time`.
- [ ] Hanya pemilik submission; 403 untuk siswa lain.
- **AC:** refresh halaman mengembalikan jawaban yang tersimpan; test.

### BE-E5 — Simpan jawaban `(P0)`
- [ ] `PUT /student/submissions/:id/answers/:questionId` body `{ content }`; upsert `Answer`.
- [ ] Hanya saat `in_progress` dan waktu belum habis; tolak bila sudah submit/closed.
- [ ] Batas panjang konten (mis. 100.000 karakter); soal harus milik tugas submission.
- **AC:** autosave idempoten; setelah submit ditolak 409; test.

### BE-E6 — Kumpulkan `(P0)`
- [ ] `POST /student/submissions/:id/submit`: set `submitted_at`, status `submitted`; kunci jawaban.
- [ ] Hitung penilaian otomatis jawaban singkat (BE-J3): simpan skor per jawaban dengan `auto_graded = 1`; **jangan** isi `total_score` (diisi saat guru menyimpan nilai).
- [ ] Tolak submit ganda; izinkan submit tanpa semua soal terjawab (dengan data jumlah terjawab di respons).
- [ ] Picu perhitungan kemiripan (BE-H5) secara asynchronous.
- **AC:** submit ganda tidak membuat baris baru; test; status model sesuai brief §12.

### BE-E7 — Hasil siswa `(P0)`
- [ ] `GET /student/submissions/:id/result`: hanya bila `graded`; kembalikan skor per soal, total, feedback per soal, feedback umum, waktu penilaian.
- [ ] **Tidak** mengembalikan indikator, level, kemiripan, metrik, atau data replay (brief §4.4).
- **AC:** respons setelah submit tapi belum dinilai → 409/404 dengan pesan; test tidak ada field terlarang.

### BE-E8 — Penegakan waktu `(P0)`
- [ ] Server menghitung `remaining_seconds = started_at + time_limit - now`; tolak simpan setelah habis (403/409 dengan kode `TIME_EXPIRED`).
- [ ] Submit setelah waktu habis tetap diizinkan.
- [ ] Deadline tugas juga ditegakkan untuk mulai & simpan.
- **AC:** ubah jam klien tidak berpengaruh; test dengan waktu dimanipulasi.

### BE-E9 — Test alur siswa `(P0)`
- [ ] Skenario: mulai → simpan → refresh → submit → akses lagi ditolak → hasil setelah dinilai.
- **AC:** test HTTP end-to-end dengan DB uji.

---

## 8. Epic F — Pencatatan Event

### BE-F1 — Endpoint batch event `(P0)`
- [ ] `POST /student/submissions/:id/events`, body `{ events: [{ seq, type, client_offset_ms, answer_id?, payload? }] }`.
- [ ] Validasi: maksimal 200 event/batch, ukuran body maksimal (mis. 256 KB), `client_offset_ms` ≥ 0.
- [ ] Timestamp `created_at` **selalu** dari server; abaikan waktu dari klien.
- **AC:** batch tersimpan atomik; test.

### BE-F2 — Idempotensi & urutan `(P0)`
- [ ] Gunakan `UNIQUE(submission_id, seq)` (BE-A2); event duplikat diabaikan/ditolak dengan 200 idempoten (pilih: `INSERT ... ON DUPLICATE KEY UPDATE` atau skip).
- [ ] Tolak `seq` yang tidak naik dalam satu batch; respons menyertakan `last_seq` agar klien bisa menyelaraskan.
- **AC:** kirim ulang batch yang sama tidak menggandakan data; test.

### BE-F3 — Skema payload per tipe `(P0)`
- [ ] `type`: `type`, `delete`, `paste`, `drop`, `blur`, `focus`, `tab_hidden`, `tab_visible`, `session_start`, `question_switch`, `submit`.
- [ ] `paste`/`drop`: `{ position, text, length }`; `type`: `{ position, text }`; `delete`: `{ position, count }`; event sesi tanpa `answer_id`.
- [ ] Tolak tipe tidak dikenal; validasi ukuran `text` (mis. ≤ 50.000).
- **AC:** tipe/payload salah ditolak 400 dengan kode jelas; test per tipe.

### BE-F4 — Otorisasi & status `(P0)`
- [ ] Hanya pemilik submission; hanya saat `in_progress` (event `submit` boleh tepat saat submit).
- [ ] `answer_id` harus milik submission yang sama.
- **AC:** siswa lain / submission selesai ditolak; test.

### BE-F5 — Kinerja & transaksi `(P1)`
- [ ] Simpan batch dalam satu transaksi; hindari query per event.
- [ ] Sediakan endpoint/strategi `sendBeacon` (menerima `text/plain` JSON) atau pastikan CORS/header mengizinkannya.
- **AC:** 200 event tersimpan < 200 ms di DB lokal; test beban ringan.

### BE-F6 — Test event `(P1)`
- [ ] Duplikat seq, urutan salah, tipe salah, payload terlalu besar, akses lintas siswa, event setelah submit.
- **AC:** semua kasus punya test.

---

## 9. Epic G — Metrik, Level, Replay, Linimasa

### BE-G1 — Service metrik `(P0)`
- [ ] Hitung per jawaban: `pasted_ratio` (karakter `type` vs `paste`+`drop`), `paste_events[{at,chars}]`, `typing_cpm` (kecualikan jeda > 60 dtk), `long_pauses`, `delete_ratio`, `tab_leaves`, `tab_leave_duration_seconds`, `tab_leave_before_paste` (≤ 30 dtk sebelum paste).
- [ ] Rumus didokumentasikan di komentar + test dengan fixture event.
- **AC:** hasil sama untuk fixture yang sama; nilai 0/edge case aman (tanpa event).

### BE-G2 — Level indikator `(P0)`
- [ ] Level paste: `pasted_ratio * 100 > paste_high` → `tinggi`; `>= paste_medium` → `sedang`; selain itu `rendah` (ambang dalam persen 0–100). Level similarity: `score * 100 >= similarity_high` → `tinggi`, `>= similarity_medium` → `sedang`, di bawah itu tidak ditandai (`null`). Level total = yang tertinggi; serialisasi API memakai huruf kecil.
- [ ] **Level hanya dihitung backend**, disertakan di respons review/monitoring.
- [ ] Test batas: tepat 70, 70.1, 30, 90, 80.
- **AC:** frontend tidak perlu menghitung level lagi; test batas lulus.

### BE-G3 — Endpoint replay `(P0)`
- [ ] `GET /teacher/submissions/:id/replay?answer_id=`: event terurut `seq`, field minimal `{ seq, type, client_offset_ms, payload, created_at }`.
- [ ] Validasi kepemilikan guru lewat `ClassSubject`.
- **AC:** guru lain 403; urutan benar; test.

### BE-G4 — Endpoint linimasa `(P0)`
- [ ] `GET /teacher/submissions/:id/timeline`: event sesi + ringkasan per soal (mulai, selesai, jumlah event, tempelan, keluar tab).
- **AC:** data cukup untuk tab Linimasa tanpa request tambahan; test.

### BE-G5 — Detail submission untuk review `(P0)`
- [ ] `GET /teacher/submissions/:id`: siswa, status, waktu, jawaban per soal + bobot, metrik, level, skor & feedback, ringkasan (bila ada), referensi AI (bila ada), pasangan mirip tertinggi.
- **AC:** satu request untuk halaman Tinjau; tidak membocorkan data ke guru non-pemilik; test.

### BE-G6 — Baris monitoring `(P0)`
- [ ] `GET /teacher/assignments/:id/submissions`: per siswa status, `pasted_ratio`, `tab_leaves`, `max_similarity`, `level`, `submitted_at`, `graded_at`.
- [ ] Sertakan siswa yang belum mulai (left join kelas).
- [ ] Paginasi/limit untuk kelas besar.
- **AC:** satu query set (hindari N+1); test.

### BE-G7 — Test & optimasi metrik `(P1)`
- [ ] Test performa untuk 1.000 event/soal; pastikan query memakai index.
- **AC:** waktu respons monitoring < 1 dtk untuk 40 siswa × 4 soal.

---

## 10. Epic H — Kemiripan Antar Siswa

### BE-H1 — Utilitas teks `(P0)`
- [ ] Normalisasi: lowercase, hapus tanda baca/whitespace berlebih, seragamkan spasi.
- [ ] Shingles kata (n = 5) → himpunan; Jaccard similarity `0..1`.
- [ ] Test: identik = 1.0, tanpa irisan = 0, parafrase ringan < 0.8.
- **AC:** fungsi murni + unit test tanpa DB.

### BE-H2 — Hitung pasangan per tugas `(P0)`
- [ ] Ambil jawaban berstatus submitted untuk soal essay/code/query; **kecualikan** `short`.
- [ ] Hitung semua pasangan `(a<b)`; simpan skor `0..1` (Jaccard), satu baris per pasangan (simpan yang tertinggi bila dihitung ulang).
- [ ] Batasi jumlah jawaban (mis. 200) dan jalankan di goroutine agar tidak memblokir submit.
- **AC:** hasil deterministik; test dengan 4 jawaban contoh.

### BE-H3 — Simpan & sajikan pasangan `(P0)`
- [ ] Upsert `SimilarityResult` (unique pasangan dari BE-A2); endpoint `GET /teacher/assignments/:id/similarity` mengembalikan pasangan dengan `score * 100 ≥ similarity_medium` + nama siswa + skor.
- [ ] Sediakan `recompute=true` untuk guru memicu ulang.
- **AC:** hanya pasangan di atas ambang yang tampil; test ambang 80/90.

### BE-H4 — Pencocokan tempelan identik `(P1)`
- [ ] Bandingkan isi `paste`/`drop` antar siswa pada tugas yang sama (hash teks ternormalisasi).
- [ ] Kembalikan pasangan + potongan teks + waktu + jumlah karakter.
- **AC:** dua siswa menempel teks sama terdeteksi; teks berbeda tidak; test.

### BE-H5 — Pemicu perhitungan `(P1)`
- [ ] Jalankan saat submit dan saat guru membuka monitoring bila cache kosong/kedaluwarsa.
- [ ] Cegah perhitungan paralel ganda per tugas (mutex/flag di memori cukup untuk demo).
- **AC:** tidak ada duplikasi baris; test konkurensi ringan.

### BE-H6 — Test kemiripan `(P1)`
- [ ] Identik, parafrase, rename variabel, jawaban singkat dikecualikan, ambang batas.
- **AC:** semua kasus punya test.

---

## 11. Epic I — Integrasi AI (Opsional untuk Jalan, Wajib untuk P1)

### BE-I1 — Klien AI gaya OpenAI `(P0)`
- [ ] HTTP client dengan `base_url`, `api_key`, `model`, timeout, retry terbatas, parsing error penyedia.
- [ ] Tidak ada dependency SDK vendor; hanya `net/http`.
- **AC:** unit test dengan `httptest` untuk sukses/timeout/401/500.

### BE-I2 — Pemuat konfigurasi AI `(P1)`
- [ ] Baca `SystemSetting` (base URL, models, key terenkripsi) dengan fallback env.
- [ ] Validasi daftar model (maks 5, tidak kosong).
- **AC:** AI bisa dimatikan total tanpa memengaruhi fitur lain.

### BE-I3 — Referensi jawaban saat terbit `(P1)`
- [ ] Untuk tiap soal essay/code/query, panggil 5 model dengan **hanya teks soal** (plus instruksi bahasa).
- [ ] Simpan `AIReferenceAnswer` (`provider`, `model`, `status`, `error_message`, `content`).
- [ ] Jangan pernah mengirim jawaban siswa.
- **AC:** 5 baris per soal; kegagalan per model dicatat tanpa menggagalkan publish; test payload.

### BE-I4 — Status pembuatan referensi `(P1)`
- [ ] Jalankan asinkron; endpoint detail tugas menyertakan status (`pending`/sebagian selesai) agar UI bisa menampilkan.
- [ ] Batas waktu total (mis. 60 dtk) lalu tandai gagal.
- **AC:** publish tetap cepat; UI bisa mengetahui progres.

### BE-I5 — Ringkasan proses `(P1)`
- [ ] `POST /teacher/answers/:id/summary`: kirim **hanya metrik** (bukan teks jawaban) + level hasil kode.
- [ ] Prompt melarang menuduh, memakai frasa "pola ini konsisten dengan…"; output JSON `{ summary, evidence[], suggestion }`.
- [ ] Validasi level AI = level kode; bila beda, pakai level kode.
- [ ] Simpan `AnalysisSummary` (`source = ai`).
- **AC:** tidak ada teks jawaban di payload AI; test validasi JSON & level.

### BE-I6 — Fallback templat `(P1)`
- [ ] Bila AI mati/timeout/JSON invalid → hasilkan ringkasan dari templat berisi metrik; `source = template`.
- **AC:** fitur tetap berjalan; test.

### BE-I7 — Ambil ringkasan `(P1)`
- [ ] `GET /teacher/answers/:id/summary` mengembalikan cache; `404` bila belum dibuat.
- **AC:** guru pemilik saja; test.

### BE-I8 — Perbandingan referensi `(P1)`
- [ ] `GET /teacher/answers/:id/references`: referensi AI untuk soal tsb + skor kemiripan terhadap jawaban siswa (pakai BE-H1), dikembalikan apa adanya tanpa vonis.
- **AC:** soal singkat tidak memiliki referensi; test.

### BE-I9 — Test guardrail AI `(P1)`
- [ ] Assert payload tidak memuat `Answer.content`; AI gagal tidak memblokir publish/review; error key tidak bocor di respons.
- **AC:** test khusus guardrail.

---

## 12. Epic J — Penilaian & Ekspor

### BE-J1 — Simpan penilaian `(P0)`
- [ ] `PUT /teacher/submissions/:id/grade` body `{ answers: [{ answer_id, score, feedback }], general_feedback }`.
- [ ] Validasi skor `0..weight` per soal; semua answer milik submission; status harus `submitted` (atau `graded` untuk revisi).
- [ ] Hitung `total_score`, set `graded_at`, `graded_by`, status `graded`.
- **AC:** siswa melihat hasil; total benar; test.

### BE-J2 — Otorisasi penilaian `(P0)`
- [ ] Hanya guru pemilik `ClassSubject` tugas; admin ditolak (BE-B4).
- **AC:** test guru lain 403.

### BE-J3 — Penilaian otomatis jawaban singkat `(P0)`
- [ ] Normalisasi jawaban; cocokkan dengan `answer_key` dan `alt_keywords`; skor penuh atau 0; tandai `auto_graded`.
- [ ] Dipakai saat submit; guru tetap bisa menimpa.
- **AC:** "O(log n)", "o(log n)", "log n" cocok sesuai kunci; test.

### BE-J4 — Ekspor nilai CSV `(P1)`
- [ ] `GET /teacher/assignments/:id/export.csv`: kolom siswa, email, status, skor per soal, total, waktu submit/dinilai.
- [ ] UTF-8 BOM agar Excel benar; nama file aman; otorisasi guru.
- **AC:** isi sesuai data; test handler (header & baris).

### BE-J5 — Test penilaian `(P1)`
- [ ] Skor melebihi bobot, answer bukan milik submission, total, revisi nilai, akses lintas guru.
- **AC:** semua test lulus.

---

## 13. Epic K — Audit & Keamanan Lintas Fitur

### BE-K1 — Service audit `(P1)`
- [ ] Fungsi `Write(actorUserID?, actorRole?, action, targetType?, targetID?, detail?)`; konstanta aksi (`user.create`, `user.deactivate`, `user.reset_password`, `class.create`, `link.create`, `settings.update`, `password_changed`, `login.success`, `login.failed`, dll.).
- [ ] `detail` hanya metadata (tanpa konten jawaban/event).
- **AC:** unit test service + pemakaian konsisten.

### BE-K2 — Hook audit aksi admin `(P1)`
- [ ] Semua endpoint admin di epic C menulis audit (termasuk impor & reset password, tanpa password).
- **AC:** test memastikan baris audit muncul dengan aktor benar.

### BE-K3 — Hook audit login `(P1)`
- [ ] Login sukses & gagal dicatat; email tak dikenal → `actor_user_id` null, `actor_role` null.
- [ ] Jangan simpan password; simpan IP & user agent di `detail`.
- **AC:** test login gagal/sukses.

### BE-K4 — Test larangan konten `(P1)`
- [ ] Test memastikan `AuditLog.detail` tidak pernah memuat isi jawaban, tempelan, atau event.
- **AC:** test negatif.

### BE-K5 — Matriks otorisasi `(P0)`
- [ ] Test tabel: admin × (submission/answer/event/replay/summary/grade) → 403; siswa × submission orang lain → 403; guru × tugas kelas lain → 403; tanpa token → 401.
- **AC:** seluruh sel matriks punya test.

### BE-K6 — Kebersihan rahasia & error `(P1)`
- [ ] Pastikan respons error tidak memuat SQL/stack trace; log tidak memuat token/password/API key.
- [ ] Pastikan `Authorization` tidak tercatat di log Gin secara default (sesuaikan logger bila perlu).
- **AC:** audit log & console bersih; test/review manual.

---

## 14. Epic L — Kualitas, Demo, Dokumentasi

### BE-L1 — Unit test service inti `(P0)`
- [ ] Metrik, level, kemiripan, penilaian otomatis, auth.
- **AC:** `go test ./...` hijau; tidak ada test yang di-skip tanpa alasan.

### BE-L2 — Handler test endpoint baru `(P0)`
- [ ] Gunakan `httptest` + service tiruan; minimal happy path + 1 error per endpoint.
- **AC:** cakupan handler naik signifikan; tidak ada panic.

### BE-L3 — Integration test dengan MySQL `(P1)`
- [ ] Sediakan skrip/test bertag (`-tags=integration`) yang menjalankan migrasi pada DB uji, lalu menguji constraint (BE-A2/A3/A10) dan alur inti.
- [ ] Jangan jalankan `fresh` pada DB default pengembang.
- **AC:** bisa dijalankan lokal & CI dengan service MySQL.

### BE-L4 — CI backend `(P1)`
- [ ] Workflow: `go vet`, `go test ./...`, `go build ./...`; cache module.
- **AC:** PR gagal bila test/vet gagal.

### BE-L5 — README backend `(P1)`
- [ ] Setup, env, `migrate up/fresh/seed`, akun demo, daftar endpoint, matriks peran, catatan keamanan demo.
- **AC:** pengembang baru bisa menjalankan dalam < 15 menit.

### BE-L6 — Perbarui `.env.example` `(P1)`
- [ ] Tambah variabel baru (BE-A7), beri komentar; jangan sertakan rahasia nyata.
- **AC:** `cp .env.example .env` + `migrate fresh` berjalan (dengan nilai dev).

### BE-L7 — Seed skenario demo `(P0)`
- [ ] Data sesuai brief §16: Kelas A & B; mapel Pemrograman Dasar (Dr. Budi Santoso) & Basis Data (Siti Rahmawati); siswa Andi Pratama, Maya Ananda, Raka Aditya, Siti Nurhaliza, Dina Maharani, Farhan Akbar, Citra Lestari, Rizky Maulana.
- [ ] Satu tugas terbit "Kuis Tertulis 1: Algoritma dan Basis Data" dengan 4 tipe soal dan bobot 30/30/25/15.
- [ ] Satu submission Andi dengan event realistis (mengetik, satu tempelan besar, keluar tab sebelum tempel) untuk demo replay/metrik.
- [ ] Satu submission sudah dinilai untuk demo hasil siswa.
- [ ] Akun demo dengan password yang didokumentasikan; `must_change_password = false` untuk akun demo utama (kecuali satu akun untuk demo ganti password).
- **AC:** `migrate fresh` menghasilkan skenario §11 "Alur demo" yang siap dipakai.

### BE-L8 — Docker Compose + Caddy `(ops)`
- [ ] Compose: MySQL, API, (opsional) 9Router, Caddy untuk HTTPS & file statis frontend.
- **AC:** `docker compose up` menghasilkan API sehat; hanya bila deployment diminta dosen (brief §15.2 masih terbuka).

### BE-L9 — Verifikasi kriteria demo `(P0)`
- [ ] Jalankan manual checklist §18 no. 1–15 lewat HTTP/Postman, catat hasil di `docs/DEMO_CHECKLIST.md`.
- **AC:** semua P0 lulus; yang gagal dicatat sebagai isu terbuka.

---

## 15. P2 (Opsional — di luar definisi selesai)

- [ ] **Saran nilai/feedback AI** (guru tetap memutuskan).
- [ ] **Penjelas kode otomatis.**
- [ ] **Ringkasan miskonsepsi kelas.**
- [ ] **Bank soal & pengacakan urutan.**
- [ ] **Timer lanjutan (auto-submit)** — hanya jika brief berubah.

---

## 16. Urutan Pengerjaan yang Disarankan

1. **Fondasi:** BE-A1 → A2 → A3 → A10 → A6 → A7 → A8 → A9 → A4 → A5 → A11.
2. **Auth:** BE-B3 → B4 → B1 → B2 → B5 → B6 (+ K1/K3 audit login).
3. **Admin:** BE-C1 → C3 → C2 → C4 → C5 → C6 → C9 → C10 → C11 → C12 → C13 → C14 → C16 → C17 → C18 → C15 → C19 → C7 → C8 → C20.
4. **Tugas:** BE-D1 → D2 → D3 → D8 → D4 → D5 → D6 → D7 → D9.
5. **Pengerjaan:** BE-E1 → E2 → E3 → E4 → E5 → E6 → E7 → E8 → E9.
6. **Event:** BE-F1 → F3 → F4 → F2 → F5 → F6.
7. **Review & nilai:** BE-G1 → G2 → G3 → G4 → G5 → G6 → G7 → J1 → J2 → J3 → J4 → J5.
8. **P1 cerdas:** BE-H1 → H2 → H3 → H4 → H5 → H6 → I1 → I2 → I3 → I4 → I5 → I6 → I7 → I8 → I9.
9. **Penutup:** BE-K4 → K5 → K2 → K6 → L1 → L2 → L3 → L4 → L5 → L6 → L7 → L9.

---

## 17. Definisi "Backend Selesai"

- [ ] Seluruh task `(P0)` dan `(P1)` di atas tercentang.
- [ ] `go test ./...`, `go vet ./...`, `go build ./...` hijau; test integrasi lulus di MySQL 8.
- [ ] Semua endpoint pada §2 ada dan terdokumentasi.
- [ ] Matriks otorisasi §18 no. 12–13 lulus otomatis (test).
- [ ] Admin tidak memiliki satu pun endpoint yang mengembalikan jawaban, event, replay, metrik, atau nilai.
- [ ] Tidak ada data pengerjaan siswa yang dikirim ke AI; hanya teks soal & metrik.
- [ ] `docs/Schema_v4.sql` sinkron dengan migrasi.
- [ ] `migrate fresh` menghasilkan skenario demo lengkap (BE-L7) dan guard `fresh` aktif.
- [ ] README + `.env.example` bisa dipakai pengembang baru tanpa bertanya.

---

## 18. Keputusan Default untuk Hal yang Masih `[Terbuka]` di Brief

Perubahan ini dipakai di task di atas; koreksi bila dosen/tim memutuskan lain.

| Isu brief | Default yang dipakai |
|---|---|
| Guru boleh ubah ambang per tugas? | **Ya** (UI sudah mendukung), default dari `SystemSetting` |
| Edit tugas setelah terbit? | Metadata boleh; soal dikunci setelah ada submission (BE-D6) |
| Status `archived`? | Tidak; cukup `closed` |
| Deployment wajib? | Tidak; Docker opsional (BE-L8) |
| Gateway AI (9Router vs OpenRouter)? | Tidak dikunci; klien OpenAI-compatible + base URL dari setting |
| Siapa boleh akses rute guru? | Hanya `teacher`; admin **tidak** |
| Bobot soal harus 100? | Ya, mengikuti UI "Total 100 poin" |
| Penilaian otomatis jawaban singkat mengisi `total_score`? | Tidak; skor auto disimpan per jawaban, `total_score` diisi saat guru menyimpan nilai |
