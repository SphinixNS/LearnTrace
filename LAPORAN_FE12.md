# Laporan Implementasi FE-12

**Tanggal:** 12 November 2026
**Task:** FE-12 — Monitoring dan Ekspor CSV
**Status:** Selesai

---

## 1. Ringkasan

Halaman monitoring guru (`/guru/monitoring/:assignmentId`) kini memakai data
nyata dari API, menampilkan tabel siswa lengkap, mendukung filter status,
pencarian nama, paginasi, klik baris menuju halaman Tinjau, dan mengunduh CSV
yang dibuat oleh server. Tidak ada data contoh dari `frontend/src/app/data.ts`
yang dipakai halaman ini.

## 2. File yang Diubah

| File | Perubahan |
|---|---|
| `frontend/src/features/teacher/MonitoringPage.tsx` | Integrasi tabel monitoring, filter/pencarian/paginasi, klik baris, ekspor CSV server, state memuat/kosong/gagal. |
| `frontend/src/lib/types.ts` | `TeacherSubmissionRow.submission_id` menjadi `number \| null` sesuai kontrak BE-15 (siswa `not_started` tidak punya submission). |

Tidak ada perubahan kontrak API, backend, atau kode di luar cakupan FE-12.

## 3. API yang Dipakai

| No | Endpoint | Penggunaan |
|---|---|---|
| 1 | `GET /api/v1/teacher/assignments/:id` | Memuat judul, kelas, mapel, status tugas, dan tenggat. |
| 2 | `GET /api/v1/teacher/assignments/:id/submissions?status=&search=&page=&limit=20` | Memuat tabel siswa; filter status, pencarian nama, dan paginasi. |
| 3 | `GET /api/v1/teacher/assignments/:id/export.csv` | Mengunduh berkas CSV dari server melalui `api.download`. |

## 4. Perilaku Halaman

- **Tabel:** nama siswa, status, waktu submit, nilai, rasio tempel, level, dan
  aksi Tinjau.
- **Indikator proses:** rasio tempel ditampilkan dari `paste_ratio` server,
  dengan keterangan jumlah tempelan, `typing_cpm`, dan jumlah keluar tab.
- **Level:** memakai nilai `level` dari server; frontend hanya merapikan huruf
  awal, tidak menghitung ulang.
- **Filter status:** Semua, Dikerjakan, Dikumpulkan, Dinilai, Belum mulai.
  Setiap perubahan filter mereset halaman ke 1.
- **Pencarian:** nama siswa, ditunda 300 ms agar tidak memanggil server pada
  setiap ketukan; hasil pencarian juga mereset halaman ke 1.
- **Paginasi:** tombol Sebelumnya/Berikutnya memakai `total`, `page`, dan
  `limit` dari server.
- **Klik baris:** membuka `/guru/review/:submissionId`. Baris siswa yang belum
  mulai tidak dapat diklik dan tombol Tinjau dinonaktifkan.
- **Ekspor CSV:** tombol memanggil endpoint server, bukan membuat CSV di
  browser. Nama berkas mengikuti `Content-Disposition` dari server
  (`nilai-tugas-<id>.csv`). Saat gagal, pesan kesalahan tampil dan bisa dicoba
  lagi.
- **Keadaan halaman:** memuat, kosong ("Belum ada siswa yang mengumpulkan"),
  dan gagal dengan tombol "Coba lagi" tersedia.

## 5. Kriteria Selesai

| Kriteria | Status | Bukti |
|---|---|---|
| Tabel data siswa benar | Selesai | Kolom dan nilai diambil dari `items[]` API. |
| CSV terunduh, isi sesuai tabel | Selesai | Unduhan memakai `/export.csv` server; nilai/status/waktu/level berasal dari sumber yang sama. |
| Filter dan pencarian bekerja | Selesai | Query `status` dan `search` dikirim ke server, halaman direset. |
| Halaman memakai API, bukan `app/data.ts` | Selesai | Tidak ada impor dari `app/data.ts`. |
| Memuat/kosong/gagal dan coba lagi | Selesai | `LoadingState`, keadaan kosong, dan `ErrorState` dengan `retry`. |
| `npm run build` dan `npm run lint` lulus | Selesai | Keduanya dijalankan tanpa error. |
| Refresh tidak menghilangkan sesi login | Selesai | Tidak mengubah alur token/sesi; `AuthProvider` tetap memulihkan sesi lewat `/auth/me`. |
| Tidak ada konten jawaban di log/AI | Selesai | Halaman tidak mencatat atau mengirim isi jawaban ke log/layanan AI. |

## 6. Verifikasi

Dijalankan di `frontend/`:

```text
npm ci
npm run build   -> berhasil
npm run lint    -> berhasil (0 error)
npx tsc -b      -> berhasil
```

Catatan: `npm ci` dijalankan karena `node_modules` sebelumnya belum lengkap
(`@uiw/react-codemirror` belum terpasang); `package-lock.json` tidak diubah.
