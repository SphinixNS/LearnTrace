# Panduan Tugas P0 — LearnTrace

> **Target:** demo inti, yaitu alur **Admin menyiapkan data → Guru membuat tugas → Siswa mengerjakan → aktivitas tercatat → Guru meninjau dan menilai**.
> **Tim:** 5 orang — 2 backend, 3 frontend.
> **Cara kerja:** backend dan frontend berjalan paralel sejak awal. Bentuk API disepakati lebih dulu, frontend boleh memakai data contoh sementara yang bentuknya sama dengan API.
> **Acuan:** `project_brief.md` (v4) dan `LAPORAN_STATUS_PROJECT.md`.
> **Arsip:** `TASKS_P0_2MINGGU.md` adalah versi gabungan sebelum dipecah. Pakai tiga file kerja di bawah ini.

### File kerja

| File | Isi |
|---|---|
| `PANDUAN_TASKS_P0.md` | File ini: cara pakai, kondisi awal, batas scope, aturan umum API, jadwal, pembagian, checklist demo, dan risiko |
| `TASKS_P0_BACKEND.md` | 18 task backend, `BE-01` sampai `BE-18` |
| `TASKS_P0_FRONTEND.md` | 16 task frontend, `FE-01` sampai `FE-16` |

---

## 0. Cara memakai daftar ini

- Satu task = satu hasil yang bisa dilihat atau dicoba. Bukan satu baris pekerjaan kecil.
- ID task: `BE-01` sampai `BE-18` ada di `TASKS_P0_BACKEND.md`; `FE-01` sampai `FE-16` ada di `TASKS_P0_FRONTEND.md`.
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
- Perubahan bentuk API harus langsung dicatat di file task terkait dan panduan ini agar tidak ada yang tertinggal.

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

**Yang belum ada dan menjadi isi daftar tugas ini:**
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

Keputusan potong diambil oleh Backend 1 dan Frontend 1 di akhir hari ke-6, lalu dicatat di panduan ini.

---

## 5. Task backend

Seluruh **18 task backend** ada di file [`TASKS_P0_BACKEND.md`](TASKS_P0_BACKEND.md). Setiap task memuat tujuan sederhana, daftar alamat API yang dibuat, aturan, kemungkinan jawaban gagal, dan cara memastikan selesai.

---

## 6. Task frontend

Seluruh **16 task frontend** ada di file [`TASKS_P0_FRONTEND.md`](TASKS_P0_FRONTEND.md). Setiap task memuat tujuan sederhana, daftar alamat API yang dipakai, aturan, dan cara memastikan selesai.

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
- Setiap task yang selesai langsung dicentang di file task masing-masing dan dicatat di PR.

---

## 8. Aturan kolaborasi

- **Pertemuan harian 10 menit:** apa yang selesai, apa yang dikerjakan, apa yang menghambat.
- **Satu task satu cabang:** contoh `feat/BE-02-akun-pengguna`, `feat/FE-15-pencatat-aktivitas`.
- **PR ke `main`:** minimal satu reviewer. Jangan push langsung ke `main`.
- **Perubahan bentuk API:** wajib memperbarui panduan ini dan file task terkait, lalu memberi tahu frontend pada hari yang sama.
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

1. **Bentuk API berubah di tengah jalan.** Frontend akan mengejar terus dan waktu habis. Setiap perubahan wajib dicatat di file task terkait dan panduan ini, lalu diumumkan.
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
