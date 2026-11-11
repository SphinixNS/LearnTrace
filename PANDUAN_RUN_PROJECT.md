# Panduan Menjalankan Project LearnTrace

Dokumen ini untuk rekan kerja yang baru pertama kali menjalankan project, maupun yang sudah pernah clone dan baru selesai `git pull`.

Isi project:

| Bagian | Teknologi | Folder | Port default |
|---|---|---|---|
| Backend API | Go 1.27 + Gin + GORM + MySQL 8 | `backend/` | `8080` |
| Frontend | React 19 + Vite 8 + Tailwind CSS | `frontend/` | `5173` |

Catatan penting sebelum mulai:

- Frontend dan backend **sudah tersambung** untuk login, profil, dan seluruh halaman admin. Sebagian halaman guru/siswa masih memakai data contoh karena endpoint backend-nya belum dibuat (BE-07 dan seterusnya), sehingga halaman tersebut bisa gagal memuat data walau backend hidup.
- Backend **butuh MySQL**. Kalau database belum siap, server langsung berhenti dengan pesan `Gagal koneksi ke database`.
- Backend **tidak** auto-migrate saat start. Migrasi dijalankan manual lewat `cmd/migrate`.
- File `backend/.env` **tidak ikut di-commit** (ada di `.gitignore`), jadi setiap orang wajib membuatnya sendiri dari `.env.example`.

---

## 1. Prasyarat (install sekali di laptop)

Versi yang dipakai saat project ini dikembangkan: Go 1.27.1, Node.js 26.5.0, npm 11.17.0, Git 2.45. Minimal yang aman:

| Kebutuhan | Versi minimal | Cek dengan |
|---|---|---|
| Git | 2.30+ | `git --version` |
| Go | 1.27+ (sesuai `backend/go.mod`) | `go version` |
| Node.js + npm | Node 20.19+ atau 22.12+ (syarat Vite 8) | `node -v` dan `npm -v` |
| MySQL Server | 8.x | `mysql --version` |
| Bruno (opsional) | versi terbaru | untuk menguji API lewat koleksi `bruno/LearnTrace API` |

Pastikan juga:

- Service MySQL sudah **running** (Windows: Services → MySQL80 → Start).
- Password user MySQL diketahui (biasanya `root`).
- Terminal yang dipakai: **Git Bash** (disarankan), PowerShell, atau CMD. Contoh perintah di bawah memakai gaya Bash; padanan Windows ada di bagian 7.

---

## 2. Kondisi A — Baru pertama kali clone

### A.1 Clone repository

```bash
git clone <URL_REPO> learntrace
cd learntrace
```

Struktur singkat:

```
learntrace/
├─ backend/           # API Go (cmd/server, cmd/migrate, internal, migrations)
├─ frontend/          # React + Vite
├─ bruno/             # koleksi Bruno untuk test API
├─ PANDUAN_RUN_PROJECT.md
├─ TASKS_P0_BACKEND.md
└─ TASKS_P0_FRONTEND.md
```

### A.2 Siapkan database MySQL

Cukup buat database kosong; tabel dibuat oleh migrasi.

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS db_learntrace CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
```

Kalau lebih nyaman lewat GUI (phpMyAdmin/MySQL Workbench/DBeaver), buat database bernama `db_learntrace` dengan charset `utf8mb4`.

### A.3 Buat file `.env` backend

```bash
cd backend
cp .env.example .env
```

Lalu buka `backend/.env` dan sesuaikan minimal bagian database:

```dotenv
APP_PORT=8080
APP_ENV=development

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=          # isi password MySQL kamu (boleh kosong kalau tanpa password)
DB_NAME=db_learntrace

JWT_SECRET=learntrace-secret-key-change-in-prod
APP_ENCRYPTION_KEY=   # kunci enkripsi data rahasia (mis. API key AI); boleh kosong saat development
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

Keterangan:

- `APP_PORT` = port API. Kalau diganti (mis. `8081`), sesuaikan `BaseUrl` di environment Bruno.
- `ALLOWED_ORIGINS` = origin frontend yang diizinkan CORS. Kalau Vite kamu jalan di port lain, tambahkan di sini.
- `.env` **jangan** di-commit dan jangan dibagikan isinya (berisi password DB).
- Jangan bungkus nilai dengan tanda kutip; tulis `DB_PASSWORD=rahasia`, bukan `DB_PASSWORD="rahasia"`.

### A.4 Unduh dependency Go

```bash
# masih di folder backend/
go mod download
```

Kalau gagal karena jaringan/proxy:

```bash
go env -w GOPROXY=https://proxy.golang.org,direct
go mod download
```

### A.5 Jalankan migrasi + data awal (sekali di awal)

```bash
# masih di folder backend/
go run ./cmd/migrate fresh
```

`fresh` melakukan: hapus semua tabel → jalankan semua migrasi → isi data contoh (seed). Perintah ini **menghapus seluruh data di database `DB_NAME`**, jadi hanya pakai saat pertama kali atau saat memang ingin reset.

Kalau database sudah berisi data dan kamu tidak ingin menghapusnya:

```bash
go run ./cmd/migrate migrate   # jalankan migrasi yang belum dijalankan saja
go run ./cmd/migrate seed      # isi data contoh tanpa menghapus tabel
```

Data contoh yang dibuat seed (BE-18):

| Peran | Email | Password | Nama / Catatan |
|---|---|---|---|
| Admin | `admin@learntrace.test` | `Admin123!` | Administrator |
| Guru | `guru@learntrace.test` | `Guru123!` | Budi Santoso — Pemrograman Dasar |
| Guru | `guru2@learntrace.test` | `Guru123!` | Siti Rahmawati — Basis Data |
| Siswa | `siswa@learntrace.test` | `Siswa123!` | Andi Pratama — Kelas A |
| Siswa | `siswa2@learntrace.test` | `Siswa123!` | Rina Marlina — Kelas A |
| Siswa | `siswa3@learntrace.test` | `Siswa123!` | Fajar Nugroho — Kelas A |
| Siswa | `siswa4@learntrace.test` | `Siswa123!` | Putri Ayu Wulandari — Kelas B |
| Siswa | `siswa5@learntrace.test` | `Siswa123!` | Dimas Saputra — Kelas B |

Selain akun, seed juga membuat data demo siap dipakai:

- 2 kelas (**Kelas A**, **Kelas B**) dan 2 mapel (**Pemrograman Dasar**, **Basis Data**).
- Penautan kelas-mapel-guru: Kelas A ↔ Pemrograman Dasar (Budi Santoso), Kelas B ↔ Basis Data (Siti Rahmawati).
- 1 tugas terbit di Kelas A: **"Kuis Tertulis 1: Algoritma dan Basis Data"** dengan 4 soal (essay, kode Python, query SQL, jawaban singkat) dan tenggat 7 hari.
- 2 pengerjaan tugas itu: **Andi Pratama** mengetik seluruh jawabannya lalu sudah dinilai (total 89, indikator rendah), dan **Rina Marlina** menempel sebagian besar jawabannya (indikator tinggi, menunggu penilaian).
- Data aktivitas lengkap (event ketik, paste, keluar-tab, submit) supaya halaman monitoring guru bisa langsung dicoba.

Seeder aman dijalankan berulang: akun yang sudah ada dilewati, dan tugas demo hanya dibuat kalau belum ada.

Akun seed punya `must_change_password = true`. Setelah login, ganti password lewat `POST /api/v1/auth/change-password` (contoh ada di koleksi Bruno folder **1. Autentikasi & Sesi**).

> Perintah migrasi lain yang tersedia: `go run ./cmd/migrate rollback` (batalkan migrasi terakhir), `reset` (batalkan semua), `refresh` (reset + jalankan ulang). Cek daftar lengkap dengan `go run ./cmd/migrate --help`.

### A.6 Jalankan backend

```bash
# masih di folder backend/
go run ./cmd/server
```

Tanda berhasil:

```
Berhasil terhubung ke database MySQL dengan GORM
Listening and serving HTTP on :8080
```

Verifikasi di terminal lain atau browser:

```bash
curl http://localhost:8080/ping
# {"success":true,"message":"pong","data":{"status":"ok"}}
```

Uji login:

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@learntrace.test","password":"Admin123!"}'
```

Respons sukses berisi `data.token` (JWT berlaku 24 jam). Simpan token ini untuk memanggil route ber-token dengan header `Authorization: Bearer <token>`.

Backend **tidak** punya hot reload. Setiap kali kode Go diubah: `Ctrl+C` lalu `go run ./cmd/server` lagi.

### A.7 Jalankan frontend

Buka terminal **baru**:

```bash
cd frontend
npm install
npm run dev
```

Buka `http://localhost:5173`.

Login di frontend memakai akun backend hasil seed (atau akun yang dibuat admin lewat halaman **Pengguna**). Tidak ada lagi akun demo di browser:

| Peran | Email | Password | Catatan |
|---|---|---|---|
| Admin | `admin@learntrace.test` | `Admin123!` | |
| Guru | `guru@learntrace.test` | `Guru123!` | Budi Santoso, punya tugas demo di Kelas A |
| Guru | `guru2@learntrace.test` | `Guru123!` | Siti Rahmawati |
| Siswa | `siswa@learntrace.test` | `Siswa123!` | Andi Pratama, pengerjaannya sudah dinilai |
| Siswa | `siswa2@learntrace.test` | `Siswa123!` | Rina Marlina, pengerjaannya menunggu penilaian |
| Siswa | `siswa3@learntrace.test` | `Siswa123!` | Fajar Nugroho |
| Siswa | `siswa4@learntrace.test` | `Siswa123!` | Putri Ayu Wulandari |
| Siswa | `siswa5@learntrace.test` | `Siswa123!` | Dimas Saputra |

Frontend akan meminta ganti password setelah login pertama karena akun seed punya `must_change_password = true`. Untuk mencoba tampilan akun nonaktif, nonaktifkan akun lewat menu **Pengguna** di admin lalu login dengan akun itu — jawabannya `403 ACCOUNT_INACTIVE`.

Catatan: `frontend/package-lock.json` sudah ada di repository, jadi `npm install` memakai versi dependency yang sama dengan anggota tim lain.

### A.8 (Opsional) Import koleksi Bruno

1. Bruno → **Import Collection** → pilih folder `bruno/LearnTrace API`.
2. Pilih environment **Local**, lalu jalankan `0.3 Login Admin`, `0.4 Login Guru`, dan `0.5 Login Siswa`.
3. Tempel setiap `data.token` ke variabel `adminToken`, `guruToken`, dan `siswaToken` di environment tersebut. Setelah itu semua request bisa dijalankan tanpa mengedit file.

Panduan urutan dan aturan tiap fitur ada di `opencollection.yml` serta `folder.yml` di setiap folder.

### Checklist "clone berhasil"

- [ ] `backend/.env` sudah dibuat dari `.env.example` dan password DB benar
- [ ] `go run ./cmd/migrate fresh` selesai tanpa error
- [ ] `go run ./cmd/server` menyala di port `8080`
- [ ] `GET /ping` mengembalikan `pong`
- [ ] Login admin backend berhasil (dapat token)
- [ ] `npm run dev` menyala di `http://localhost:5173`
- [ ] Login frontend memakai akun seed berhasil masuk dashboard

---

## 3. Kondisi B — Rutin setelah `git pull`

Backend harus di-restart manual; frontend otomatis reload. Lakukan langkah ini setiap selesai pull.

### B.1 Selalu, urutan umum

```bash
# dari root project
git status          # pastikan tidak ada perubahan lokal yang bentrok
git pull
git log --oneline -5   # lihat commit baru
```

Lalu cek file apa yang berubah, karena aksinya berbeda:

```bash
git diff --name-only HEAD@{1} HEAD
```

### B.2 Aksi backend sesuai file yang berubah

| Yang berubah setelah pull | Yang harus dilakukan |
|---|---|
| `backend/go.mod`, `backend/go.sum` | `cd backend && go mod download` |
| `backend/migrations/*.go` (file baru) | `go run ./cmd/migrate migrate` |
| `backend/.env.example` | bandingkan dengan `.env` lokal, tambahkan variabel baru, isi nilainya |
| `backend/internal/**`, `backend/cmd/**` | restart server (`Ctrl+C`, lalu `go run ./cmd/server`) |
| `backend/` apa pun | idealnya cek `go build ./...` dan `go test ./...` |

Perintah ringkas (aman diulang):

```bash
cd backend
go mod download
go run ./cmd/migrate migrate    # hanya menerapkan migrasi baru, tidak menghapus data
go run ./cmd/server
```

**Jangan** memakai `go run ./cmd/migrate fresh` setelah pull kalau database kamu sudah berisi data — `fresh` menghapus semua tabel dan mengembalikan data ke kondisi seed.

Kalau ada migrasi baru dan hasilnya error karena struktur tabel lama, koordinasi dulu dengan pemilik perubahan; reset (`fresh`) menghilangkan data lokal.

### B.3 Aksi frontend sesuai file yang berubah

| Yang berubah setelah pull | Yang harus dilakukan |
|---|---|
| `frontend/package.json` | `cd frontend && npm install`, lalu restart `npm run dev` |
| `frontend/src/**` | tidak perlu apa-apa (Vite hot reload) |
| `frontend/tailwind.config.js`, `postcss.config.js`, `vite.config.ts`, `index.html` | restart `npm run dev` |
| `frontend/tsconfig*.json` | restart editor/dev server bila type error aneh |

Perintah ringkas:

```bash
cd frontend
npm install       # perlu kalau package.json berubah; kalau tidak, boleh dilewati
npm run dev
```

### B.4 Cek cepat setelah pull

```bash
# backend
cd backend
go build ./... && go test ./...
# kalau ada perubahan migrasi, jalankan dulu:
go run ./cmd/migrate migrate

# frontend
cd ../frontend
npm run build      # pastikan tidak ada error build
```

Lalu buka `http://localhost:8080/ping` dan `http://localhost:5173` untuk memastikan keduanya hidup.

---

## 4. Menjalankan harian (cheat sheet)

Terminal 1 — backend:

```bash
cd backend
go run ./cmd/server
```

Terminal 2 — frontend:

```bash
cd frontend
npm run dev
```

Alamat:

- API: `http://localhost:8080` (health check: `/ping`)
- Frontend: `http://localhost:5173`
- Koleksi API: `bruno/LearnTrace API` (import folder ini di Bruno)

---

## 5. Ringkasan route backend yang ada

Backend saat ini punya **66 route**: 3 publik, 3 untuk semua pengguna yang login, 29 khusus admin, 18 khusus guru, 10 khusus siswa, dan 3 route placeholder. Rincian tiap endpoint (contoh body, contoh respons) ada di koleksi `bruno/LearnTrace API` folder `2. Admin`, `3. Guru`, dan `4. Siswa`.

| Method | Path | Akses |
|---|---|---|
| GET | `/ping` | publik |
| GET | `/api/v1/ping` | publik |
| POST | `/api/v1/auth/login` | publik |
| GET | `/api/v1/auth/me` | semua yang login |
| POST | `/api/v1/auth/change-password` | semua yang login |
| GET | `/api/v1/admin/dashboard` | admin |
| GET | `/api/v1/admin/user-options` | admin |
| GET | `/api/v1/admin/users` | admin |
| GET | `/api/v1/admin/users/:id` | admin |
| POST | `/api/v1/admin/users` | admin |
| PUT | `/api/v1/admin/users/:id` | admin |
| PATCH | `/api/v1/admin/users/:id/status` | admin |
| POST | `/api/v1/admin/users/:id/reset-password` | admin |
| GET | `/api/v1/admin/users/:id/subject-change` | admin |
| POST | `/api/v1/admin/users/:id/subject-change` | admin |
| GET | `/api/v1/admin/classes` | admin |
| POST | `/api/v1/admin/classes` | admin |
| GET | `/api/v1/admin/classes/:id` | admin |
| PUT | `/api/v1/admin/classes/:id` | admin |
| DELETE | `/api/v1/admin/classes/:id` | admin |
| POST | `/api/v1/admin/classes/:id/students` | admin |
| DELETE | `/api/v1/admin/classes/:id/students/:studentId` | admin |
| GET | `/api/v1/admin/subjects` | admin |
| POST | `/api/v1/admin/subjects` | admin |
| GET | `/api/v1/admin/subjects/:id` | admin |
| PUT | `/api/v1/admin/subjects/:id` | admin |
| DELETE | `/api/v1/admin/subjects/:id` | admin |
| GET | `/api/v1/admin/teachers/options` | admin |
| GET | `/api/v1/admin/class-subjects` | admin |
| POST | `/api/v1/admin/class-subjects` | admin |
| DELETE | `/api/v1/admin/class-subjects/:id` | admin |
| GET | `/api/v1/admin/settings` | admin |
| PUT | `/api/v1/admin/settings` | admin |
| POST | `/api/v1/admin/settings/test-connection` | admin |

Route guru (semua di bawah `/api/v1/teacher`, akses guru) — daftar lengkap di Bruno folder `3. Guru`:

| Kelompok | Path |
|---|---|
| Dashboard & kelas | `GET /teacher/dashboard`, `GET /teacher/classes`, `GET /teacher/classes/:id` |
| Tugas (BE-08) | `GET /teacher/assignments/defaults`, `GET|POST /teacher/assignments`, `GET|PUT|DELETE /teacher/assignments/:id` |
| Terbitkan/tutup (BE-09) | `POST /teacher/assignments/:id/publish`, `POST /teacher/assignments/:id/close` |
| Monitoring (BE-15/16) | `GET /teacher/assignments/:id/submissions`, `GET /teacher/submissions/:id`, `GET /teacher/submissions/:id/replay`, `GET /teacher/submissions/:id/timeline` |
| Penilaian (BE-17) | `PUT /teacher/submissions/:id/grade`, `POST /teacher/submissions/:id/auto-grade` |
| Ekspor (BE-18) | `GET /teacher/assignments/:id/export.csv` |

Route siswa (semua di bawah `/api/v1/student`, akses siswa) — daftar lengkap di Bruno folder `4. Siswa`:

| Kelompok | Path |
|---|---|
| Tugas (BE-10/11) | `GET /student/dashboard`, `GET /student/assignments`, `GET /student/assignments/:id`, `POST /student/assignments/:id/start`, `POST /student/submissions/:id/submit`, `GET /student/submissions/:id/result` |
| Workspace (BE-12) | `GET /student/submissions/:id/workspace`, `GET /student/submissions/:id`, `PUT /student/answers/:answerId`, `POST /student/submissions/:id/events` |

Route placeholder lama (masih dipasang): `GET /api/v1/protected/admin/dashboard` (admin), `GET /api/v1/protected/teacher/dashboard` (guru), `GET /api/v1/protected/student/dashboard` (siswa), `GET /api/v1/protected/profile` (semua yang login).

Format respons seragam: `{ "success": bool, "message": string, "data": ..., "error": ... }`.
Path yang tidak terdaftar mengembalikan `404` dengan `error: "ROUTE_NOT_FOUND"`.

---

## 6. Troubleshooting

| Gejala | Penyebab & solusi |
|---|---|
| `Gagal koneksi ke database: Access denied for user ...` | `DB_USER`/`DB_PASSWORD` di `backend/.env` salah. Perbaiki lalu jalankan ulang server. |
| `Unknown database 'db_learntrace'` | Database belum dibuat. Jalankan perintah `CREATE DATABASE` di langkah A.2. |
| `Gagal koneksi ... connection refused` | Service MySQL belum jalan, atau `DB_HOST`/`DB_PORT` salah. |
| Server berhenti: `listen tcp :8080: bind: address already in use` | Port dipakai proses lain. Hentikan proses itu, atau ubah `APP_PORT` di `.env` (dan `BaseUrl` di environment Bruno). Windows: `netstat -ano \| findstr :8080` lalu `taskkill /PID <PID> /F`. |
| `npm run dev` gagal: port 5173 dipakai | Hentikan proses lain, atau jalankan `npm run dev -- --port 5174` dan tambahkan `http://localhost:5174` ke `ALLOWED_ORIGINS`. |
| `npm install` gagal terkait versi Node | Node terlalu lama untuk Vite 8. Upgrade ke Node 20.19+ / 22.12+. |
| Login backend selalu `401 INVALID_CREDENTIALS` | Database belum di-seed, atau password salah. Jalankan `go run ./cmd/migrate seed` lalu pakai akun `@learntrace.test`. |
| Login di frontend gagal padahal akun seed benar | Pastikan backend hidup dan frontend memanggil `BaseUrl` yang benar. Akun `@learntrace.demo` sudah tidak dipakai; gunakan akun `@learntrace.test`. |
| Browser error CORS saat frontend memanggil API | Tambahkan origin frontend ke `ALLOWED_ORIGINS` di `backend/.env`, lalu restart backend. |
| `404 ROUTE_NOT_FOUND` di Bruno | Path salah, `BaseUrl` mengandung `/api/v1` ganda, atau endpoint memang belum diimplementasikan. Cek tabel route di bagian 5. |
| `401 MISSING_TOKEN` / `INVALID_TOKEN_FORMAT` | Header harus `Authorization: Bearer <token>` (pakai spasi, bukan titik dua). |
| `401 SESSION_REVOKED` | Password akun sudah direset/diubah setelah token diterbitkan. Login ulang lalu salin token baru. |
| `403 FORBIDDEN` | Token valid tapi role tidak diizinkan untuk route tersebut. |
| `go: command not found` / `node: command not found` | Belum install, atau PATH belum diperbarui. Restart terminal setelah install. |
| `cp: command not found` (CMD/PowerShell) | Pakai `copy .env.example .env` (CMD) atau `Copy-Item .env.example .env` (PowerShell), atau pakai Git Bash. |
| Perubahan kode Go tidak muncul | Backend tidak hot reload. `Ctrl+C` lalu `go run ./cmd/server` lagi. |

---

## 7. Padanan perintah Windows

| Kebutuhan | Git Bash | CMD | PowerShell |
|---|---|---|---|
| Copy `.env.example` | `cp .env.example .env` | `copy .env.example .env` | `Copy-Item .env.example .env` |
| Hapus folder | `rm -rf node_modules` | `rmdir /s /q node_modules` | `Remove-Item -Recurse -Force node_modules` |
| Lihat port dipakai | `netstat -ano \| grep 8080` | `netstat -ano \| findstr :8080` | `Get-NetTCPConnection -LocalPort 8080` |
| Hentikan proses | `taskkill //PID <PID> //F` | `taskkill /PID <PID> /F` | `Stop-Process -Id <PID> -Force` |
| Set env sementara | `APP_PORT=8081 go run ./cmd/server` | `set APP_PORT=8081 && go run ./cmd/server` | `$env:APP_PORT=8081; go run ./cmd/server` |

Untuk kebutuhan harian, cara paling aman adalah tetap memakai `backend/.env`, bukan mengubah environment variable per terminal.

---

## 8. Aturan kolaborasi

- Jangan commit `backend/.env` (sudah di-ignore, tetap hati-hati).
- Jangan commit `frontend/node_modules/`, `frontend/dist/`, atau binary hasil build.
- Jangan jalankan `migrate fresh` di database yang datanya masih dibutuhkan.
- Setelah menambah dependency Go atau npm, commit `go.mod`/`go.sum` (atau `package.json`) agar rekan lain tahu perlu `go mod download` / `npm install`.
- Setelah menambah migrasi, beri tahu tim agar semua orang menjalankan `go run ./cmd/migrate migrate`.
- Kalau `.env.example` berubah, tulis di deskripsi PR/commit variabel apa yang baru.
