# Laporan Implementasi BE-23

**Tanggal:** 13 November 2026
**Task:** BE-23 — Ringkasan proses (narasi AI + fallback templat)
**Status:** ✅ Selesai

---

## Ringkasan

BE-23 menambahkan ringkasan proses pengerjaan per jawaban:

| Method | Path | Akses |
|---|---|---|
| POST | `/api/v1/teacher/answers/:answerId/summary` | guru pemilik tugas |
| GET | `/api/v1/teacher/answers/:answerId/summary` | guru pemilik tugas |

Guru menekan "Buat Ringkasan" pada satu jawaban, backend menghitung ulang
metrik dari `ActivityEvent` memakai **mesin hitung BE-15** (tidak ada mesin
kedua), lalu menyusun narasi: dari **AI** bila AI hidup, atau dari **templat**
bila AI mati/timeout/belum dikonfigurasi — keduanya bukan error dan keduanya
lebih jelas daripada sekadar angka.

Respons berisi `answer_id`, `level`, `summary`, `evidence[]`
(`label`, `type`, `seq`, `offset_ms`), `source` (`ai`/`template`), dan
`created_at`. Ringkasan disimpan ke tabel `AnalysisSummary` (satu per
jawaban); membuat lagi **menimpa** yang lama. GET membalas sukses dengan
`data` null bila belum pernah dibuat.

`go test ./...` lulus (test integrasi MySQL otomatis dilewati — MySQL tidak
terpasang di mesin pengerjaan ini).

---

## 1. Aturan cakupan

- Metrik dihitung dari **event jawaban itu saja** (`answer_id` cocok), dengan
  pembilang `paste_ratio` = panjang isi jawaban tersebut (`CHAR_LENGTH`).
  Ringkasan mencerminkan soal yang diringkas, bukan seluruh pengerjaan.
- Hanya pengerjaan berstatus `submitted` atau `graded` (metrik sudah lengkap
  dan terkunci). Selain itu → `409 SUBMISSION_NOT_SUBMITTED`.
- Soal `short` tidak diberi ringkasan (`400 VALIDATION_ERROR`) — selaras dengan
  replay BE-16 yang tidak mendukungnya, sehingga evidence tidak pernah
  menunjuk replay yang tidak ada.
- Jawaban harus milik tugas guru yang login, selain itu `403 FORBIDDEN`.
- Level **selalu** hasil perhitungan kode (`analytics.LevelFor` dari ambang
  tugas `paste_high`/`paste_medium`). Keluaran AI tidak pernah mengubah level.

## 2. Jalur AI

- Prompt disimpan sebagai konstanta di kode (`summarySystemPrompt`), bukan di
  database, supaya bisa ditinjau saat review PR. Prompt memuat larangan wajib:
  bahasa Indonesia, tidak menuduh, tanpa kata "curang/plagiat/menipu",
  gunakan "pola ini konsisten dengan …", keluarkan JSON
  `{"summary", "evidence[]", "suggestion"}`.
- Isi permintaan **hanya metrik**: `paste_ratio`, `paste_count`, `paste_chars`,
  `typing_cpm`, `delete_ratio`, `long_pauses`, `tab_leaves`,
  `tab_hidden_seconds`, `tab_leave_before_paste`, `level`, `level_reason`.
  **Teks jawaban siswa tidak dikirim.**
- Pemanggilan lewat gateway BE-19 (`aigateway.ChatWithFallbackFn` — mencoba
  daftar model dari Pengaturan Sistem berurutan), timeout 60 detik
  (`chatTimeout`). Semua kegagalan AI (`AI_NOT_CONFIGURED`, timeout, gagal
  konek, auth ditolak) **jatuh ke templat**, tidak pernah menjadi error API.
- Validasi keluaran AI: wajib bisa di-parse JSON (pembungkus ```json dibuang
  otomatis) dan memuat `summary` tidak kosong; kalau tidak, jatuh ke templat.
  Kolom `level` dari AI sengaja tidak dibaca; `suggestion` dibaca agar JSON
  dianggap sah tetapi tidak disimpan karena tidak ada di kontrak respons.

## 3. Fallback templat (source `template`)

Kalimat baku disusun dari metrik, contoh:

> "Sebagian besar teks masuk lewat tempel (82%). Tercatat 3 tempelan terbesar
> masing-masing 640, 410, dan 210 karakter. Kecepatan mengetik rata-rata
> sekitar 96 CPM. Tab pengerjaan ditinggalkan 1 kali (total sekitar 40 detik
> di luar tab). Tercatat keluar tab tepat sebelum menempel. Tercatat 1 jeda
> lebih dari satu menit."

Bahasa tetap netral — indikator, bukan tuduhan.

## 4. Evidence

`evidence[]` dipilih **backend** dari event yang sebenarnya, bukan dari
tebakan AI — AI hanya menerima angka agregat tanpa daftar event, jadi hanya
backend yang bisa menjamin `seq` dan `offset_ms` benar-benar cocok dengan data
event (persyaratan "evidence memuat offset_ms yang benar"). AI tetap diminta
menyarankan butir peristiwa penting sesuai bentuk JSON di task, tetapi
penunjuk waktunya diisi backend.

Butir yang dipilih (urut kronologis, maksimal ±6 butir):

| Peristiwa | Penunjuk | Label |
|---|---|---|
| Tempel besar | event `paste`/`drop` dengan karakter terbanyak (3 terbesar) | "Tempel besar (N karakter)" |
| Keluar tab sebelum menempel | event `tab_hidden`/`blur` yang mendahului tempel dalam jendela 30 detik (sama dengan metrik BE-15) | "Keluar tab sebelum menempel" |
| Lonjakan kecepatan | event `type` dengan CPM lokal tertinggi, hanya bila ≥ 1,5× CPM keseluruhan | "Lonjakan kecepatan mengetik (sekitar N CPM)" |
| Jeda panjang | event sebelum jeda > 60 detik | "Jeda panjang sekitar N menit" |

`type` memakai kode netral = jenis event mentah (`paste`, `type`,
`tab_hidden`, `blur`, …); deskripsi manusiawi ada di `label`. Frontend
(FE-21) memakai `seq` + `offset_ms` untuk melompat di tab Replay.

## 5. Penyimpanan

- Tabel `AnalysisSummary` (dari migrasi BE-01) tidak berubah; satu baris per
  jawaban lewat unique index `answer_id`.
- Upsert memakai `ON DUPLICATE KEY UPDATE` dan ikut memperbarui `created_at`,
  sehingga pembuatan ulang benar-benar menimpa ringkasan lama.
- `evidence` disimpan JSON; JSON rusak saat dibaca kembali dikembalikan
  sebagai daftar kosong, bukan 500.

## 6. Berkas yang ditambah/diubah

**Baru**

| Berkas | Isi |
|---|---|
| `backend/internal/service/teacher_summary_service.go` | alur ringkasan: guard, metrik BE-15, prompt AI, validasi keluaran, templat, pemilih evidence, upsert |
| `backend/internal/service/teacher_summary_service_test.go` | unit test service (jalur AI, 3 jalur fallback, evidence, guard, timpa, GET) |
| `backend/internal/handler/teacher_summary_handler.go` | parsing param + respons POST/GET |
| `backend/internal/handler/teacher_summary_handler_test.go` | unit test handler + pemetaan error |
| `backend/internal/router/teacher_summary_routes_test.go` | guard peran route (guru ya, siswa/admin/tanpa token tidak) |
| `backend/internal/repository/teacher_summary_repository_integration_test.go` | test MySQL query context/event/panjang isi + upsert timpa |
| `bruno/LearnTrace API/3. Guru/3.6 Ringkasan Proses/*` | dokumentasi + 4 request Bruno |

*(Catatan: `dto/teacher_summary.go` dan `repository/teacher_summary_repository.go`
sudah disiapkan sebagai WIP sebelum task ini dimulai dan dilengkapi di sini.)*

**Diubah**

- `backend/internal/repository/teacher_summary_repository.go` — interface
  ditambah `ListAnswerEvents` dan `FindAnswerContentLength`; upsert ikut
  memperbarui `created_at`.
- `backend/internal/analytics/metrics.go` — ekspor `PayloadChars()` untuk
  pemilih evidence (WIP yang sudah ada, dilengkapi komentar).
- `backend/internal/handler/teacher_handler.go` — pemetaan error BE-23 di
  `writeTeacherError` (`ANSWER_NOT_FOUND`, `FORBIDDEN`, `VALIDATION_ERROR`).
- `backend/internal/router/router.go` — wiring handler + 2 route guru; semua
  konstruktor wrapper ikut disesuaikan.
- `backend/internal/router/workspace_monitoring_routes_test.go`,
  `student_activity_routes_test.go` — penyesuaian argumen konstruktor router.
- `bruno/LearnTrace API/opencollection.yml` — daftar folder dan ketersediaan
  route sampai BE-23.

## 7. Kode kesalahan

| HTTP | Kode | Penyebab |
|---|---|---|
| 400 | `VALIDATION_ERROR` | ID jawaban tidak valid, atau soal `short` |
| 403 | `FORBIDDEN` | Jawaban bukan milik tugas guru ini; siswa/admin ditolak middleware |
| 404 | `ANSWER_NOT_FOUND` | Jawaban tidak ada |
| 409 | `SUBMISSION_NOT_SUBMITTED` | Pengerjaan belum dikumpulkan |
| 500 | `INTERNAL_SERVER_ERROR` | Kesalahan server/database |

Kegagalan AI **tidak pernah** muncul sebagai kode gagal — AI timeout/gagal
konek/belum dikonfigurasi otomatis jatuh ke ringkasan templat (`source:
"template"`).

## 8. Dokumentasi Bruno

Folder baru **3. Guru / 3.6 Ringkasan Proses**:

1. `1. Buat Ringkasan (AI).yml` — POST utama + contoh respons + tabel gagal.
2. `2. Buat Ulang - Timpa Ringkasan.yml` — menjalankan dua kali, tetap satu
   baris, ringkasan kedua menimpa yang pertama.
3. `3. Baca Ringkasan - Belum Dibuat.yml` — GET sebelum dibuat, `data` null.
4. `4. Ditolak - Bukan Guru.yml` — memakai `{{adminToken}}` → `403 FORBIDDEN`.

Semua memakai environment `Local` dan `{{guruToken}}` dari `0. Mulai di Sini`.

## 9. Pengujian

| Perintah | Hasil |
|---|---|
| `go build ./...` | lulus |
| `go vet ./...` | lulus |
| `go test ./...` (tanpa `TEST_MYSQL_DSN`) | lulus semua paket; test integrasi MySQL dilewati otomatis |

Cakupan unit test ringkasan:

- AI hidup (chat tiruan) → `source = ai`, narasi AI dipakai, **level tetap
  hasil kode** meski AI menyebut level lain, evidence AI (seq 999 fiktif)
  diabaikan dan diganti evidence event asli.
- Prompt berisi metrik + larangan wajib, tanpa isi jawaban.
- Evidence memuat 4 jenis peristiwa penting dengan `seq`/`offset_ms` yang
  cocok dengan event (tempel besar, keluar tab sebelum tempel, lonjakan
  kecepatan, jeda panjang 3 menit).
- AI keluaran bukan JSON / summary kosong / timeout → templat, tidak error,
  ringkasan tetap tersimpan.
- AI tidak dikonfigurasi → langsung templat, 0 panggilan AI.
- Guard: jawaban tidak ada → `404`, bukan pemilik → `403`, soal `short` →
  `400`, belum dikumpulkan → `409`.
- Ringkasan kedua menimpa yang pertama (dua upsert, satu jawaban).
- GET belum dibuat → `(nil, nil)` → handler membalas sukses `data` null.
- Route: guru `200`, siswa/admin/tanpa token `401/403` untuk POST dan GET.

> **Catatan lingkungan:** MySQL tidak terpasang di mesin pengerjaan ini, jadi
> test integrasi (termasuk test integrasi repository baru dan seluruh test
> integrasi lama) hanya terverifikasi sebagai lewati. Bila MySQL tersedia,
> jalankan `TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./...`.

## 10. Catatan untuk pekerjaan berikutnya

- FE-21 bisa langsung memakai kedua endpoint ini; `evidence[].seq` +
  `offset_ms` dipakai untuk melompat di pemutar replay FE-16.
- Ringkasan per jawaban memakai event soal itu saja — angka di ringkasan bisa
  berbeda dari metrik per pengerjaan di halaman Tinjau (BE-15); tampilkan
  konteksnya supaya guru tidak bingung.
- `suggestion` dari AI dibaca tetapi tidak disimpan; kalau nanti kontrak
  respons membutuhkannya, kolom `AnalysisSummary` cukup ditambah satu kolom
  dan diisi di `composeSummary`.
