# Panduan Menjalankan Project LearnTrace

Dokumen ini untuk rekan kerja yang baru pertama kali menjalankan project, maupun yang sudah pernah clone dan baru selesai `git pull`.

Isi project:

| Bagian | Teknologi | Folder | Port default |
|---|---|---|---|
| Backend API | Go 1.27 + Gin + GORM + MySQL 8 | `backend/` | `8080` |
| Frontend | React 19 + Vite 8 + Tailwind CSS | `frontend/` | `5173` |

Catatan penting sebelum mulai:

- Backend dan frontend saat ini **berjalan terpisah**. Frontend masih memakai data & login tiruan (mock) di `frontend/src/app/data.ts`, belum memanggil API backend. Jadi frontend tetap bisa dibuka walau backend belum jalan, dan sebaliknya.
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
| Postman (opsional) | versi terbaru | untuk menguji API |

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
├─ postman/           # koleksi Postman untuk test API
├─ PANDUAN_RUN_PROJECT.md
├─ TASKS_BACKEND.md
└─ TASKS_FRONTEND.md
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
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

Keterangan:

- `APP_PORT` = port API. Kalau diganti (mis. `8081`), sesuaikan juga URL di Postman.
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

Data contoh yang dibuat seed:

| Peran | Email | Password |
|---|---|---|
| Admin | `admin@learntrace.test` | `Admin123!` |
| Guru | `guru@learntrace.test` | `Guru123!` |
| Siswa | `siswa@learntrace.test` | `Siswa123!` |

Akun seed punya `must_change_password = true`. Setelah login, ganti password lewat `POST /api/v1/auth/change-password` (contoh ada di koleksi Bruno folder 6).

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

Respons sukses berisi `data.token` (JWT berlaku 24 jam). Simpan token ini untuk memanggil route `/api/v1/protected/...` dengan header `Authorization: Bearer <token>`.

Backend **tidak** punya hot reload. Setiap kali kode Go diubah: `Ctrl+C` lalu `go run ./cmd/server` lagi.

### A.7 Jalankan frontend

Buka terminal **baru**:

```bash
cd frontend
npm install
npm run dev
```

Buka `http://localhost:5173`.

Login di frontend memakai akun demo (bukan akun backend). Klik kartu akun demo di halaman login atau ketik manual:

| Peran | Email | Password | Catatan |
|---|---|---|---|
| Admin | `admin@learntrace.demo` | `Admin123` | |
| Guru | `budi@learntrace.demo` | `Guru1234` | |
| Guru (baru) | `rina@learntrace.demo` | `GuruBaru1` | dipaksa ganti password dulu |
| Siswa | `andi@learntrace.demo` | `Siswa123` | dipaksa ganti password dulu |

Ada juga `nonaktif@learntrace.demo` untuk melihat tampilan akun dinonaktifkan.

Catatan: `package-lock.json` belum ada di repository. `npm install` akan membuatnya di laptop kamu. Jangan commit file itu kecuali tim memang sepakat memakai lockfile.

### A.8 (Opsional) Import koleksi Postman

1. Postman → **Import** → pilih `postman/LearnTrace.postman_collection.json`.
2. Jalankan request **02 – Auth → Login Admin / Login Guru / Login Siswa** lebih dulu (test script mengisi variable token otomatis).
3. Baru jalankan folder **03 – Protected** dan **04 – Kasus negatif**.

Tersedia juga panduan route lengkap di dalam deskripsi koleksi tersebut.

### Checklist "clone berhasil"

- [ ] `backend/.env` sudah dibuat dari `.env.example` dan password DB benar
- [ ] `go run ./cmd/migrate fresh` selesai tanpa error
- [ ] `go run ./cmd/server` menyala di port `8080`
- [ ] `GET /ping` mengembalikan `pong`
- [ ] Login admin backend berhasil (dapat token)
- [ ] `npm run dev` menyala di `http://localhost:5173`
- [ ] Login akun demo frontend berhasil masuk dashboard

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
- Koleksi Postman: `postman/LearnTrace.postman_collection.json`

---

## 5. Ringkasan route backend yang ada

Saat ini backend baru punya route fondasi + autentikasi. Endpoint CRUD (admin/guru/siswa) belum tersedia.

| Method | Path | Akses |
|---|---|---|
| GET | `/ping` | publik |
| GET | `/api/v1/ping` | publik |
| POST | `/api/v1/auth/login` | publik |
| GET | `/api/v1/auth/me` | semua yang login (Bearer token) |
| POST | `/api/v1/auth/change-password` | semua yang login (Bearer token) |
| GET | `/api/v1/protected/profile` | semua yang login (Bearer token) |
| GET | `/api/v1/protected/admin/dashboard` | role `admin` |
| GET | `/api/v1/protected/teacher/dashboard` | role `teacher` |
| GET | `/api/v1/protected/student/dashboard` | role `student` |

Format respons seragam: `{ "success": bool, "message": string, "data": ..., "error": ... }`.
Path yang tidak terdaftar mengembalikan `404` dengan `error: "ROUTE_NOT_FOUND"`.

---

## 6. Troubleshooting

| Gejala | Penyebab & solusi |
|---|---|
| `Gagal koneksi ke database: Access denied for user ...` | `DB_USER`/`DB_PASSWORD` di `backend/.env` salah. Perbaiki lalu jalankan ulang server. |
| `Unknown database 'db_learntrace'` | Database belum dibuat. Jalankan perintah `CREATE DATABASE` di langkah A.2. |
| `Gagal koneksi ... connection refused` | Service MySQL belum jalan, atau `DB_HOST`/`DB_PORT` salah. |
| Server berhenti: `listen tcp :8080: bind: address already in use` | Port dipakai proses lain. Hentikan proses itu, atau ubah `APP_PORT` di `.env` (dan URL Postman). Windows: `netstat -ano \| findstr :8080` lalu `taskkill /PID <PID> /F`. |
| `npm run dev` gagal: port 5173 dipakai | Hentikan proses lain, atau jalankan `npm run dev -- --port 5174` dan tambahkan `http://localhost:5174` ke `ALLOWED_ORIGINS`. |
| `npm install` gagal terkait versi Node | Node terlalu lama untuk Vite 8. Upgrade ke Node 20.19+ / 22.12+. |
| Login backend selalu `401 INVALID_CREDENTIALS` | Database belum di-seed, atau password salah. Jalankan `go run ./cmd/migrate seed` lalu pakai akun `@learntrace.test`. |
| Login di frontend tidak bisa pakai akun `@learntrace.test` | Normal: frontend masih mock. Pakai akun `@learntrace.demo`, atau uji API lewat Postman. |
| Browser error CORS saat frontend memanggil API | Tambahkan origin frontend ke `ALLOWED_ORIGINS` di `backend/.env`, lalu restart backend. |
| `404 ROUTE_NOT_FOUND` di Postman | Path salah, atau endpoint memang belum diimplementasikan. Cek tabel route di bagian 5. |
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
