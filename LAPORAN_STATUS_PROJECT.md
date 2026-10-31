# Laporan Status Project LearnTrace

> **Disusun:** 27 Oktober 2026
> **Acuan:** `project_brief.md` (Project Brief v4)
> **Cakupan:** seluruh isi repositori (`backend/`, `frontend/`, migrasi, seeder, konfigurasi, riwayat git)
> **Sifat:** audit kondisi kode apa adanya (bukan rencana kerja)

---

## 1. Ringkasan Eksekutif

Project ini **belum menjadi satu aplikasi yang berjalan end-to-end**. Saat ini ada dua artefak terpisah:

1. **Backend Go/Gin** — fondasi teknis sudah rapi (config, DB, migrasi 19 tabel, seeder, JWT, middleware role, CORS, format respons seragam, unit test), tetapi **fitur bisnis baru satu: login**. Seluruh endpoint admin, tugas, submission, event, penilaian, kemiripan, dan AI **belum ada**.
2. **Frontend React** — **seluruh layar untuk 3 peran sudah di-slicing** (login, ganti password, 9 rute siswa, 11 rute guru, 8 rute admin, 403/404/sesi berakhir) dengan kualitas visual dan responsif yang baik, **tetapi 100% memakai data hardcode** di `frontend/src/app/data.ts`. Tidak ada satu pun pemanggilan HTTP ke backend.

**Jawaban singkat untuk pertanyaan "login sudah belum?":**
API login **sudah ada dan lulus test**, tetapi **login dari aplikasi belum berfungsi**. Halaman login frontend masih memvalidasi array akun demo di browser, menyimpan peran di state React (bukan token), dan tidak pernah memanggil `POST /api/v1/auth/login`. Jadi backend-nya siap, sambungannya belum dibuat.

**Perkiraan kemajuan (bukan angka resmi):**

| Lapisan | Kemajuan | Keterangan |
|---|---|---|
| UI/desain frontend | ±85% | Semua layar & state desain ada; sisa integrasi data nyata |
| Integrasi frontend ↔ backend | ±0% | Tidak ada API client, token, atau fetch sama sekali |
| Backend fitur P0 | ±15–20% | Login + otorisasi role + skema DB; sisanya belum |
| Skema database | ±70% | 19 tabel ada, tetapi constraint integritas kunci belum dibuat |
| Kesiapan demo §18 brief | ±20% | Hari ini hanya bisa *walkthrough UI* dengan akun demo palsu |

Riwayat git (13 commit, 6 PR) konsisten dengan tahap ini: M0 (repo, migrasi, seeder, keamanan dasar, komponen UI) + M1-01 (API login) + slicing desain. Belum ada commit fitur M1/M2 berikutnya.

---

## 2. Yang Benar-benar Diverifikasi (bukti, bukan asumsi)

| Pemeriksaan | Hasil |
|---|---|
| `go test ./...` (backend) | **Lulus semua**: `handler`, `middleware`, `pkg/jwt`, `service`, `migrations` |
| `npm run build` (frontend) | **Sukses** (Vite 8/Rolldown); ada peringatan chunk > 500 kB |
| `npm run lint` (Oxlint) | **0 error, 2 warning** — keduanya di `frontend/src/features/teacher/ReviewPage.tsx` (React Compiler: `setState` di dalam effect dan pembacaan `saveGrade` saat inisialisasi) |
| Migrasi/seed di MySQL sungguhan | **Tidak diverifikasi** — tidak ada MySQL di lingkungan ini (`mysql` tidak terpasang, port 3306 tidak listen). Test migrasi hanya memakai mock driver dan memeriksa prefix `CREATE TABLE` |
| Login end-to-end lewat HTTP | **Tidak bisa dijalankan** tanpa MySQL, karena `database.Connect` memanggil `log.Fatalf` bila koneksi gagal |
| Test frontend | **Tidak ada** (tidak ada file test, tidak ada test runner di `frontend/package.json`) |

---

## 3. Struktur & Stack

```
/
├── project_brief.md          # acuan tunggal (v4)
├── backend/                  # Go 1.27, Gin, GORM, MySQL 8, go-migrate
│   ├── cmd/server            # entrypoint API
│   ├── cmd/migrate           # entrypoint migrasi + perintah fresh/seed
│   ├── internal/{config,database,handler,middleware,model,pkg,repository,response,router,seeder,service}
│   └── migrations/           # 19 file migrasi + schema_test.go
└── frontend/                 # React 19 + Vite 8 + Tailwind 3 + TypeScript + react-router 7
    └── src/{app,components,context,features,lib,pages,styles}
```

Catatan stack:
- Frontend **campuran**: mayoritas `.tsx` (hasil slicing), tetapi masih ada 8 file `.jsx` di `components/ui` (hasil M0-13) dan satu `.jsx` halaman pratinjau.
- **CodeMirror 6 tidak terpasang.** `package.json` tidak memuat dependency editor; brief §15.1 mewajibkan CodeMirror 6 untuk soal Kode/Query.
- Tailwind 3 (bukan v4), sesuai konfigurasi token desain di `tailwind.config.js`.

---

## 4. Backend: Apa yang Sudah Ada

### 4.1 Fondasi (selesai, kualitas baik)
- **Konfigurasi env** (`internal/config/config.go`): port, DB, JWT secret, allowed origins, default aman untuk dev.
- **Koneksi MySQL + GORM** (`internal/database/mysql.go`), DSN `utf8mb4&parseTime`.
- **Runner migrasi** (`cmd/migrate`): perintah bawaan go-migrate + `fresh` (drop semua tabel → migrasi → seed) dan `seed`.
- **19 tabel** sudah dibuat sebagai file migrasi, lengkap dengan model GORM di `internal/model/`:
  `User`, `Admin`, `Teacher`, `Student`, `Class`, `Subject`, `ClassStudent`, `TeacherSubject`, `ClassSubject`, `Assignment`, `Question`, `Submission`, `Answer`, `ActivityEvent`, `AnalysisSummary`, `SimilarityResult`, `AIReferenceAnswer`, `SystemSetting`, `AuditLog`.
- **Seeder** (`internal/seeder/seeder.go`): 3 akun (admin/guru/siswa), 1 kelas, 1 mapel, penautan `TeacherSubject` + `ClassSubject` + `ClassStudent`.
- **JWT** (`internal/pkg/jwt`): generate + validasi, error `ErrExpiredToken` terpisah.
- **Middleware**: `Authenticate` (Bearer, format token, expired), `RequireRoles` (case-insensitive, 401/403), `CORS` (origin dari env).
- **Format respons seragam** (`response.Success/Error/AbortWithError`) + handler `NoRoute` 404 JSON.
- **Arsitektur berlapis dan testable**: `router.NewWithHandler` memungkinkan injeksi handler untuk test; repository punya interface; service punya interface.
- **Unit test** untuk handler login, service login, JWT, middleware/CORS/role, dan blueprint migrasi.

### 4.2 Fitur bisnis (hampir kosong)
Satu-satunya endpoint bisnis:

| Method | Path | Status |
|---|---|---|
| POST | `/api/v1/auth/login` | **Ada** — bcrypt, cek `is_active`, JWT 24 jam, respons `{token, must_change_password, user{id,email,role,name}}` |
| GET | `/ping`, `/api/v1/ping` | Ada (health) |
| GET | `/api/v1/protected/profile` | Placeholder (echo claims) |
| GET | `/api/v1/protected/{admin,teacher,student}/dashboard` | **Placeholder** — hanya balasan "Selamat datang" |

Selain itu **belum ada apa pun**. Daftar endpoint yang diwajibkan brief §14 dan sama sekali belum ada:

- **Auth:** `GET /auth/me`, `POST /auth/change-password`, logout/refresh, reset password oleh admin.
- **Admin:** CRUD pengguna (tanpa hapus), aktivasi/nonaktivasi, reset password, impor CSV; CRUD kelas + keanggotaan siswa (tambah/pindah/keluarkan); CRUD mapel; penautan kelas–mapel–guru; pengaturan sistem + uji koneksi AI; log audit.
- **Kelas (guru/siswa)**: daftar kelas hanya-baca, detail, daftar siswa.
- **Tugas & soal:** CRUD, simpan draf, terbitkan (`published_at`), tutup, validasi kepemilikan `ClassSubject`.
- **Submission:** mulai (dengan consent), simpan jawaban (autosave), kumpulkan.
- **Event:** unggah batch, validasi `seq`, penyimpanan `payload`, timestamp server.
- **Review guru:** jawaban, metrik, level, linimasa, data replay.
- **Kemiripan:** perhitungan n-gram + Jaccard/cosine, pasangan di atas ambang, pencocokan tempelan identik.
- **AI:** pembuatan 5 referensi saat terbit, fallback, ringkasan proses (AI + templat), validasi level AI = level kode.
- **Penilaian:** simpan skor + feedback, `graded_at/graded_by`, ekspor CSV.
- **Audit log:** penulisan otomatis untuk aksi admin & login.

**Konsekuensi:** semua aturan otorisasi per-resource (§6, §17) belum bisa ditegakkan karena resource-nya belum ada. Yang ada baru otorisasi tingkat peran pada 3 rute placeholder.

---

## 5. Frontend: Apa yang Sudah Ada

### 5.1 Halaman & alur yang sudah di-slicing

**Auth**
- `/login` — dua kolom, panel kiri bergaya log aktivitas, form email/password, "Lupa password?" (info hubungi Admin), daftar akun demo yang bisa diklik untuk mengisi form, error state (termasuk akun nonaktif).
- `/ganti-password` — form password lama/baru/konfirmasi + validasi minimal 8 karakter.
- `/403`, `/404`, `/sesi-berakhir`.

**Siswa (9 rute)**
- Dashboard, Tugas Saya (filter/daftar status), detail tugas (kartu "Yang dicatat" + keterangan persetujuan), workspace pengerjaan, konfirmasi kumpul, sukses, hasil/nilai, tugas terkirim & ditutup (read-only), profil.

**Guru (11 rute)**
- Dashboard, Kelas + detail kelas (hanya-baca), Tugas + detail tugas (modal ubah deadline/tutup), form Buat Tugas (4 tipe soal, bobot, batas waktu, ambang indikator, toggle referensi AI), mode draf & mode terbit, Monitoring (tabel status + indikator + filter + ekspor CSV + modal pasangan mirip), **Tinjau** (tab Jawaban/Replay/Linimasa, highlight tempelan, kartu indikator, ringkasan proses AI + fallback, perbandingan kemiripan & referensi AI, form penilaian per soal + feedback umum, simpan nilai), profil.

**Admin (8 rute)**
- Dashboard, Pengguna (tabel, filter, paginasi, modal tambah/ubah, impor CSV + hasil impor, reset password, aktif/nonaktif, state loading/error), Kelas + detail kelas (kelola siswa, tautkan mapel+guru, pindahkan siswa), Mapel, Pengaturan Sistem (koneksi AI, 5 model, uji koneksi, ambang default dengan validasi), Log Audit (filter + paginasi), profil.

**Kualitas UI:** konsisten dengan brief §16 — hijau `#153b2e`/`#176b4a`, Manrope + DM Sans, sidebar putih, kartu bergaris, badge level Rendah/Sedang/Tinggi, breakpoint mobile (`max-[760px]`, `max-[1080px]`). Bahasa Indonesia dan nada netral ("Bukan bukti…", "indikator") sudah diterapkan dengan baik.

### 5.2 Sifat datanya: seluruhnya dummy
- Sumber data tunggal: `frontend/src/app/data.ts` (judul tugas, 4 soal, jawaban awal, daftar tugas, baris audit, daftar pengguna, event replay esai & kode, `replayText()`, `downloadCsv()`). Autentikasi tidak lagi memakai data contoh browser.
- Daftar siswa Monitoring juga hardcode di dalam file halamannya (`MonitoringPage.tsx`).
- Interaksi disimulasikan: `setTimeout` untuk "tersimpan", uji koneksi AI, muat ulang tabel, kirim tugas, buat ringkasan; `window.dispatchEvent(new Event('demo-...'))` untuk memicu state error.
- Perubahan data (tambah pengguna, aktif/nonaktif, simpan pengaturan) hanya hidup di `useState` dan hilang saat refresh.
- Ekspor CSV berjalan di browser saja (Blob), bukan dari backend.

### 5.3 Autentikasi frontend
- Login memakai `POST /auth/login`, menyimpan token di `localStorage`, dan memulihkan sesi lewat `GET /auth/me` saat aplikasi dibuka atau di-refresh.
- `AuthProvider` mengelola status `loading`, `authenticated`, dan `anonymous`; rute dilindungi menurut status, peran, dan kewajiban ganti password.
- Identitas sidebar memakai nama dan peran dari server. Login tidak lagi mencocokkan akun contoh atau menampilkan password contoh.
- Halaman ganti password masih perlu disambungkan ke API perubahan password; setelah aksinya selesai, sesi lama dihapus dan pengguna harus login ulang.

### 5.4 Pencatatan aktivitas: belum ada
`WorkspacePage.tsx` hanya:
- `onPaste` → menambah penghitung `pastes` dan toast;
- `visibilitychange`/`blur`/`focus` → menambah penghitung `leaves` dan toast;
- autosave palsu ke state lokal.

Yang **tidak ada**: listener `beforeinput` untuk `insertText`/`deleteContent*`, pencatatan `drop`, posisi & isi teks tempelan, `seq`, `client_offset_ms`, antrean batch, pengiriman event, dan penyimpanan `Answer.content` ke server. Padahal ini inti produk (brief §8). Angka awal di UI (`Ditempel: 1 kali`, `Keluar tab: 2 kali`) juga angka karangan, bukan hasil pencatatan — bertentangan dengan prinsip transparansi.

### 5.5 Replay, kemiripan, AI
- **Replay** di halaman Tinjau sudah berjalan secara visual dari `essayReplay`/`codeReplay` (data statis) dengan `replayText()` dan pemutar waktu. Ini purwarupa yang bagus, tetapi bukan dari `ActivityEvent` server.
- **Kemiripan** hanya deretan angka hardcode (86%, 93%, 84%…) dan level dihitung di frontend (`app/levels.ts`), bukan backend.
- **Ringkasan AI** hanya transisi state (`idle → loading → success/fallback/error`) setelah 900 ms; tidak ada panggilan AI, tidak ada `AnalysisSummary`.
- **Referensi AI** statis; tidak ada 5 model, tidak ada `AIReferenceAnswer`.

---

## 6. Database & Migrasi: Kesesuaian dengan Brief §13

### 6.1 Sudah sesuai
- 19 tabel dengan nama PascalCase, semua model + migrasi ada.
- `User` hanya auth (email, password_hash, role, is_active, must_change_password); profil dipisah ke `Admin`/`Teacher`/`Student`.
- Junction `ClassStudent` (unique `student_id`), `TeacherSubject` (unique `teacher_id`), `ClassSubject`.
- `ActivityEvent` punya `seq`, `answer_id` nullable, `client_offset_ms`, `payload`, `created_at`.
- `Assignment` punya ambang similarity/paste (persen), `ai_reference_enabled`, `published_at`.
- `Submission` punya `general_feedback`, `graded_at`, `graded_by`; `Question` punya `weight`, `answer_key`, `alt_keywords`.
- `SystemSetting` key-value dengan `is_secret`; `AuditLog` dengan `actor_user_id` nullable.

### 6.2 Belum sesuai / belum lengkap (penting)

| # | Temuan | Bukti | Dampak |
|---|---|---|---|
| D1 | **Constraint unik gabungan tidak dibuat** | Komentar eksplisit di migrasi: `Submission(assignment_id, student_id)`, `Answer(submission_id, question_id)`, `ActivityEvent(submission_id, seq)`, `Question(assignment_id, order_no)`, `ClassSubject(class_id, subject_id)`, `TeacherSubject(teacher_id, subject_id)`, `AIReferenceAnswer(question_id, model)`, `SimilarityResult(answer_id_a, answer_id_b)` | Kriteria penerimaan §18 no. 2 (tolak siswa 2 kelas / 2 guru 1 mapel / duplikat submission) **tidak bisa dijamin**; replay bisa punya `seq` ganda |
| D2 | **FK gabungan `ClassSubject(teacher_id, subject_id) → TeacherSubject` tidak ada** | `migrations/..._create_class_subject_table.go` hanya 3 FK tunggal; komentar menyebut belum bisa lewat DSL | Guru bisa ditautkan ke mapel yang bukan mapelnya — aturan inti brief §5.4 |
| D3 | **Masih ada soft delete** | `deleted_at` + `gorm.DeletedAt` pada model & migrasi `Assignment`, `Class`, `Subject`, `Question` | Brief v4 menegaskan **tidak ada soft delete**; aturan "nonaktifkan pakai `is_active` + `ON DELETE RESTRICT`" jadi kabur |
| D4 | **Tipe kolom JSON tidak dipakai** | `ActivityEvent.payload` dan `Question.alt_keywords` = `text` (bukan kolom JSON MySQL) | Validasi/kueri isi payload lebih rapuh; brief menyebut "payload (JSON)" |
| D5 | **`ActivityEvent.created_at` = `DATETIME` tanpa presisi** | Komentar migrasi: `DATETIME(3)` turun jadi `DATETIME` | Event dalam detik yang sama tidak bisa diurutkan dengan andal; `seq` seharusnya penentu, tetapi belum ada unique-nya (lihat D1) |
| D6 | **`docs/Schema_v4.sql` tidak ada** | Brief §13: "Skema lengkap ada di `docs/Schema_v4.sql`… SQL yang berlaku". Folder `docs/` tidak ada | Acuan tunggal skema hilang; migrasi DSL tidak bisa mengekspresikan constraint, jadi tidak ada sumber kebenaran |
| D7 | **`cmd/migrate fresh` menghapus SEMUA tabel di database aktif** | `internal/database/migrate.go` → `GetTables()` lalu `DROP TABLE` semuanya | Berbahaya bila diarahkan ke DB berisi data; sebaiknya dibatasi ke DB development |

Catatan positif: migrasi sudah memakai `ON DELETE RESTRICT/CASCADE` untuk FK tunggal, sesuai semangat brief.

---

## 7. Pertanyaan Khusus: "Login-nya sudah belum?"

**Jawaban: setengah. Backend selesai, aplikasi belum bisa login sungguhan.**

### 7.1 Yang sudah ada (backend, teruji)
`POST /api/v1/auth/login` → `AuthHandler.Login` → `authService.Login` → `UserRepository.FindByEmail` (preload profil Admin/Teacher/Student):
1. Validasi body (`required,email`).
2. `bcrypt.CompareHashAndPassword`.
3. Tolak `is_active = false` → 403 `ACCOUNT_INACTIVE`.
4. Terbitkan JWT (id, email, role, 24 jam).
5. Respons `{ token, must_change_password, user }` (nama diambil dari tabel profil per peran).

Error yang ditangani: 400 format salah, 401 kredensial salah, 403 akun nonaktif, 500 internal. Test mencakup keempat jalur + format token.

### 7.2 Yang belum ada
| Kebutuhan (brief §7 P0/P1, §11, §14) | Status |
|---|---|
| Frontend memanggil API login | ❌ Tidak ada `fetch`/axios sama sekali |
| Menyimpan token (memory/localStorage) + mengirim `Authorization` | ❌ |
| `GET /auth/me` untuk memulihkan sesi setelah refresh | ❌ (frontend & backend) |
| `POST /auth/change-password` | ❌ (backend); UI hanya simulasi |
| Memperbarui `must_change_password` setelah ganti password | ❌ — seeder menyetel `true` untuk **semua** akun, jadi akun seed akan selalu diminta ganti password |
| Logout yang membatalkan token | ❌ (hanya hapus state) |
| Reset password oleh Admin (API) | ❌ |
| Penjagaan akun nonaktif pada request berikutnya | ❌ — token lama tetap sah sampai kedaluwarsa |
| Login dicatat ke Log Audit | ❌ |
| Kesesuaian akun demo | ❌ frontend `admin@learntrace.demo / Admin123`; seeder `admin@learntrace.test / Admin123!` (pola sama untuk guru & siswa) |
| Wajib ganti password saat login pertama | ⚠️ hanya flag di state React + daftar `firstLogin` hardcode; tidak dari server |

### 7.3 Alur login yang benar-benar terjadi hari ini
```
Buka /login → ketik email & password → submit()
  → cari di demoAccounts (array hardcode)
  → jika cocok: enter(role, firstLogin)  // set state React
  → navigate(roleHome[role])
Tidak ada request HTTP. Refresh browser → kembali ke /login.
```

**Kesimpulan:** integrasi login adalah pekerjaan pertama yang harus diselesaikan sebelum fitur lain, karena seluruh otorisasi per-resource bergantung padanya.

---

## 8. Daftar Ketidaksesuaian dengan Project Brief

Diurutkan berdasarkan tingkat kepentingan.

| # | Ketidaksesuaian | Bukti | Tingkat |
|---|---|---|---|
| K1 | **Frontend dan backend belum tersambung sama sekali** | Tidak ada `fetch`/`axios`/API client di `frontend/src`; `package.json` tanpa library HTTP | **Kritis** |
| K2 | **Constraint integritas inti belum ada di DB** (D1, D2) | Komentar migrasi; hanya unique kolom tunggal | **Kritis** |
| K3 | **Admin diberi akses rute guru** — melanggar pemisahan peran | `router.go`: `teacherGroup.Use(middleware.RequireRoles("teacher", "admin"))`; brief §4.7 & §6: Admin tidak boleh menyentuh data pengerjaan | **Tinggi** |
| K4 | **Tidak ada mekanisme consent yang bisa dicentang** | `AssignmentDetailPage.tsx` hanya teks statis "Persetujuan sudah diberikan pada 12 Mei 2026"; brief §7 P0 & §11: siswa harus **mencentang** "Saya mengerti" → `Submission.consent_at` | **Tinggi** |
| K5 | **Rute frontend tidak punya parameter ID** | `paths.ts`: `/siswa/tugas/aktif`, `/guru/kelas/detail`, `/guru/review`, dst. | **Tinggi** (blocker integrasi; tidak bisa memuat entitas tertentu) |
| K6 | **Level indikator dihitung di frontend** | `frontend/src/app/levels.ts` (`>70` Tinggi, `>=30` Sedang; similarity `>=90/>=80`) | **Sedang** — brief §4.5/§8.3: level ditentukan kode **backend** |
| K7 | **Pencatatan event inti produk belum ada** | `WorkspacePage` hanya `onPaste` + visibility counter; tidak ada `beforeinput`, `seq`, batch, endpoint | **Kritis** (ini nilai jual produk) |
| K8 | **Soft delete masih dipakai** (D3) | `deleted_at` pada 4 model/migrasi | **Sedang** |
| K9 | **CodeMirror 6 tidak dipakai** | Tidak ada dependency; editor Kode/Query memakai `<textarea>` + nomor baris tiruan | **Sedang** — brief §15.1 |
| K10 | **Angka indikator awal di workspace karangan** | `useState(1)` untuk paste, `useState(2)` untuk tab leave | **Sedang** — melanggar prinsip transparansi §4.3 |
| K11 | **Akun & data demo tidak konsisten dengan brief §5.4/§16** | Seeder: `admin@learntrace.test`, "Guru Contoh", "Siswa Contoh", kelas "XII RPL 1", mapel "Pemrograman Web". Brief/desain: "Dr. Budi Santoso", "Andi Pratama", Kelas A/B, Pemrograman Dasar & Basis Data | **Rendah–Sedang** |
| K12 | **Dua design system hidup berdampingan** | `components/ui/*` (8 file JSX, M0-13) vs `components/app/*` (TSX, dipakai semua halaman). `UiPreview.jsx` tidak dirutekan dan `main.tsx` tidak membaca `?preview=1` meski README mengklaim begitu | **Rendah** |
| K13 | **README frontend usang** | Menyebut "source JavaScript/JSX" padahal kode utama TypeScript; klaim preview tidak berlaku | **Rendah** |
| K14 | **CORS `Allow-Credentials: true` dengan fallback `*`** | `middleware/cors.go`; kombinasi ini ditolak browser; tidak ada header `Vary: Origin` | **Rendah** |
| K15 | **JWT secret default ikut di `.env.example`** dan tidak ada validasi panjang/keberadaan secret saat start | `config.go` + `.env.example` | **Rendah** (demo) / **Tinggi** (produksi) |
| K16 | **Server mati total bila DB tidak tersedia** | `log.Fatalf` di `database.Connect` | **Rendah** |
| K17 | **Tidak ada test frontend** dan tidak ada CI | Tidak ada file test; tidak ada workflow | **Rendah–Sedang** |
| K18 | **`docs/Schema_v4.sql` hilang** (D6) | Folder `docs/` tidak ada | **Rendah** |

Hal yang **sudah sesuai** dan layak dipertahankan: pemisahan `User` vs profil, penamaan tabel, format respons API, penanganan error login, gaya visual, nada bahasa netral, pemisahan navigasi per peran, dan struktur folder fitur per peran.

---

## 9. Kesiapan Terhadap Kriteria Penerimaan Demo (§18)

| # | Kriteria | Status hari ini |
|---|---|---|
| 1 | Admin buat mapel, kelas, akun, masukkan siswa, tautkan mapel+guru | ❌ UI saja, tidak tersimpan, tidak ada API |
| 2 | Sistem tolak siswa 2 kelas / guru 2 mapel / 2 guru 1 mapel | ❌ Tidak ada validasi API; unique gabungan DB juga belum ada |
| 3 | User baru wajib ganti password saat login pertama | ⚠️ Tampilan ada, alur nyata belum (tidak ada endpoint, flag tidak direset) |
| 4 | Guru lihat kelas, buat + terbitkan tugas 4 kategori | ❌ UI saja |
| 5 | Siswa lihat tugas, setujui pencatatan, kerjakan | ❌ UI saja; consent tidak bisa dicentang |
| 6 | Autosave + notifikasi tempel/pindah tab | ⚠️ Notifikasi & "tersimpan" palsu; tidak ada data tersimpan |
| 7 | Guru lihat jawaban, highlight tempelan, metrik, level | ⚠️ Tampilan statis; metrik tidak dihitung |
| 8 | Replay + linimasa sesi | ⚠️ Replay berjalan dari event hardcode, bukan log server |
| 9 | Kemiripan dengan ambang 90/80 | ⚠️ Angka statis; perhitungan tidak ada |
| 10 | Referensi AI + ringkasan + fallback | ⚠️ Simulasi transisi state |
| 11 | Guru nilai + feedback; siswa lihat | ⚠️ Form ada; tidak tersimpan |
| 12 | Siswa tidak bisa akses submission lain; guru tidak bisa akses kelas lain | ❌ Belum bisa diuji; endpoint belum ada |
| 13 | Admin tidak bisa akses jawaban/log/nilai lewat API | ⚠️ Kebetulan benar karena endpoint belum ada, **tetapi** middleware saat ini mengizinkan admin ke rute guru (K3) |
| 14 | Pesan jelas saat simpan/submit gagal | ⚠️ State error UI ada, tidak terhubung kegagalan nyata |
| 15 | (P1) Log Audit + uji koneksi AI | ⚠️ UI ada; tidak ada data/endpoint |

---

## 10. Prioritas Pekerjaan Berikutnya (saran urutan)

**Fase A — Menyambungkan autentikasi (paling mendesak)**
1. API client frontend + penyimpanan token + header `Authorization` + penanganan 401.
2. `GET /auth/me` dan pemulihan sesi; guard rute berbasis sesi nyata.
3. `POST /auth/change-password` + reset `must_change_password`.
4. Logout, pencatatan login ke `AuditLog`, samakan kredensial seeder dengan UI.
5. Hapus `admin` dari `RequireRoles` rute guru.

**Fase B — Admin & struktur (prasyarat data)**
6. Endpoint pengguna (buat/ubah/nonaktif/reset/impor CSV), kelas + keanggotaan, mapel, penautan, pengaturan sistem, log audit.
7. Validasi 1 siswa 1 kelas, 1 guru 1 mapel, 1 mapel 1 guru per kelas — **plus** constraint DB (D1/D2) agar benar-benar dijaga.

**Fase C — Tugas, pengerjaan, dan log (inti produk)**
8. CRUD + terbitkan tugas, soal 4 kategori.
9. Submission mulai (consent) + simpan jawaban + kumpulkan.
10. Pencatatan event (`beforeinput`, paste, drop, blur/visibility) dengan `seq` & `client_offset_ms` + endpoint batch.
11. Ganti `<textarea>` Kode/Query dengan CodeMirror 6.

**Fase D — Peninjauan & penilaian**
12. Metrik + level di backend, linimasa, data replay dari `ActivityEvent`.
13. Halaman Tinjau memakai data nyata (replay, highlight tempelan).
14. Simpan nilai + feedback, ekspor CSV server-side.

**Fase E — P1**
15. Kemiripan (n-gram + Jaccard) & pencocokan tempelan identik.
16. Integrasi AI (5 referensi saat terbit, ringkasan + fallback templat, validasi level).
17. Perbaikan deviasi: hapus soft delete, tipe JSON, `docs/Schema_v4.sql`, bersihkan `components/ui`/`UiPreview`, perbarui README, perbaiki CORS.

---

## 11. Risiko Teknis yang Perlu Diwaspadai

1. **`seq` belum unik per submission.** Replay adalah fitur utama; tanpa unique index dan validasi backend, urutan event bisa rusak dan tidak terdeteksi.
2. **Timestamp event tanpa presisi milidetik.** Bila `seq` gagal, tidak ada cara menentukan urutan event di detik yang sama.
3. **`fresh` berbahaya.** Satu salah arah `DB_NAME` bisa menghapus seluruh isi DB; tambahkan konfirmasi/guard `APP_ENV`.
4. **Token tetap sah setelah akun dinonaktifkan.** Perlu cek status user di middleware atau token versi pendek.
5. **Kebocoran peran.** Begitu endpoint submission dibuat, `RequireRoles("teacher","admin")` yang sekarang ada berpotensi memberi Admin akses data pengerjaan — bertentangan langsung dengan §6/§18 no. 13.
6. **Tidak ada CI.** Regresi backend saat ini hanya tertangkap bila `go test ./...` dijalankan manual; frontend tanpa test sama sekali.
7. **UI yang "terlihat selesai" berisiko disalahartikan.** Banyak tombol memberi umpan balik sukses palsu; untuk demo ke dosen, sebaiknya diberi penanda "mode prototipe" sampai integrasi selesai.

---

## 12. Kesimpulan

- **Fondasi project sehat.** Struktur backend berlapis, migrasi versioned, seeder, test, dan sistem desain frontend sudah tertata. Tidak ada masalah arsitektur besar yang perlu dibongkar.
- **Tetapi produknya belum jalan.** Dengan 13 commit, posisi project realistis: **M0 selesai, M1-01 (API login) selesai, slicing UI selesai** — dan di situlah pekerjaan berhenti.
- **Login: backend sudah, aplikasi belum.** Ini satu kesatuan pekerjaan yang harus dituntaskan lebih dulu (Fase A) karena semua fitur lain bergantung pada identitas & otorisasi.
- **Yang paling perlu perhatian bukan jumlah fitur, melainkan tiga hal:** (1) integrasi FE–BE, (2) constraint integritas DB yang saat ini belum menjaga aturan inti, dan (3) pencatatan event — tanpa itu, LearnTrace belum punya nilai pembeda yang dijanjikan brief.
- Perkiraan kasar untuk mencapai demo inti §18: **2–4 minggu kerja fokus** untuk backend + integrasi, dengan asumsi UI yang ada dipakai ulang (bukan dirombak) dan AI/similarity ditunda ke tahap akhir.

---

### Lampiran: daftar file kunci

| Area | File |
|---|---|
| Entry API | `backend/cmd/server/main.go`, `backend/internal/router/router.go` |
| Auth | `backend/internal/handler/auth_handler.go`, `backend/internal/service/auth_service.go`, `backend/internal/repository/user_repository.go`, `backend/internal/pkg/jwt/jwt.go` |
| Otorisasi | `backend/internal/middleware/auth.go`, `backend/internal/middleware/role.go` |
| Skema | `backend/migrations/*.go`, `backend/internal/model/*.go` |
| Seeder | `backend/internal/seeder/seeder.go` |
| Rute & guard FE | `frontend/src/App.tsx`, `frontend/src/app/paths.ts`, `frontend/src/app/nav.ts`, `frontend/src/context/AuthProvider.tsx` |
| Data dummy | `frontend/src/app/data.ts` |
| Login FE | `frontend/src/features/auth/LoginPage.tsx`, `frontend/src/features/auth/PasswordChangePage.tsx` |
| Inti pengerjaan | `frontend/src/features/student/WorkspacePage.tsx` |
| Inti peninjauan | `frontend/src/features/teacher/MonitoringPage.tsx`, `frontend/src/features/teacher/ReviewPage.tsx` |
