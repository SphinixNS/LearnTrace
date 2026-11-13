# Laporan Implementasi BE-25

**Tanggal:** 13 November 2026
**Task:** BE-25 — Saran nilai dan feedback AI (P2)
**Status:** ✅ Selesai

---

## Ringkasan

BE-25 menambahkan endpoint saran nilai AI di halaman Tinjau:

| Method | Path | Akses |
|---|---|---|
| POST | `/api/v1/teacher/submissions/:id/ai-suggestion` | guru pemilik tugas |

Guru menekan tombol "Saran nilai (AI)", backend menyusun payload dari **data
Tinjau** (BE-15) — teks tiap soal (prompt, bobot, tipe; soal `short` ikut
kunci jawabannya), **teks jawaban siswa**, nilai & feedback yang sudah ada,
dan indikator proses ringkas (metrik + level) — lalu meminta usulan ke AI.
Respons berisi `suggestions[]` (`answer_id`, `question_id`, `question_prompt`,
`type`, `weight`, `suggested_score` yang dijamin 0..bobot,
`suggested_feedback`), `general_feedback_suggestion`, `model_used`, dan
`created_at`.

**Tidak disimpan database.** Menekan tombol lagi memanggil AI lagi. Keluaran
AI tidak pernah langsung mengubah `Answer.score`/`total_score`/status — yang
berhak menulis itu BE-17 dari form guru.

`go test ./...` lulus (mock gateway, tanpa jaringan).

---

## 1. Keputusan desain (disepakati sebelum mulai)

| Pertanyaan | Keputusan |
|---|---|
| Saran soal `short` | **Salin skor auto-grade** yang tersimpan (teks saran mengutip: "Mengikuti hasil penilaian otomatis."). Soal short yang **belum** dinilai otomatis tetap dikirim ke AI dengan kunci jawabannya, jadi tetap ada saran. |
| Butir payload "kemiripan dengan referensi AI" | **Dilewati** — opsional BE-24 no. 7 tidak jalan, tidak ada nilai kemiripan tersimpan. |

## 2. Payload dan prompt

- Payload disusun dari `GetSubmissionDetail` (dipakai ulang lewat interface
  `SuggestionDetailProvider`) — tidak ada mesin hitung metrik kedua; metrik,
  level, dan `level_reason` persis seperti yang tampil di Tinjau.
- Isi payload: `tugas` (judul/kelas/mapel), `soal_dan_jawaban[]`
  (`question_id`, `prompt`, `tipe`, `bobot`, `kunci_jawaban` untuk short,
  `jawaban_siswa`, `nilai_sekarang`, `feedback_sekarang`), dan
  `indikator_proses` (agregat metrik + level + alasan level).
- **Nama dan email siswa tidak pernah masuk prompt** (dijamin test). Isi log
  mentah tidak dikirim — hanya agregat.
- System prompt berisi aturan wajib task: bahasa Indonesia santun, tidak
  menuduh (tanpa kata "curang/plagiat/menipu"), `suggested_score` antara 0
  dan bobot, feedback boleh kosong, satu soal satu saran, keluarkan JSON.
  Prompt disimpan sebagai konstanta kode (`suggestionSystemPrompt`).
- Pemanggilan lewat gateway BE-19: `aigateway.ChatWithFallbackFn` (coba
  daftar model berurutan), timeout 60 detik (`chatTimeout` yang sama dengan
  BE-23). `model_used` langsung dari gateway.

## 3. Validasi keluaran dan jangkar skor

- Keluaran di-parse JSON (pembungkus ```json dibuang, sama seperti BE-23).
- **Jangkar**: skor < 0 → 0; skor > bobot → bobot ("di luar → potong"); skor
  dibulatkan dua desimal. Skor non-numerik atau NaN/Inf → saran itu dianggap
  tidak sah.
- **Soal tanpa saran sah tidak dikirim** — hanya saran soal yang valid yang
  masuk respons.
- Keluaran tidak bisa dibaca → **diulang sekali**; tetap gagal →
  `AI_RESPONSE_INVALID` (dijamin tepat 2 panggilan AI).
- Sisa kosong total (tidak ada satu pun saran sah) → `AI_RESPONSE_INVALID`,
  bukan daftar kosong.

## 4. Guard dan keamanan

- Akses: pengerjaan harus milik tugas guru yang login (diperiksa
  `findOwnedSubmission` di jalur BE-15) → bukan miliknya `403 FORBIDDEN`,
  tidak ada → `404 SUBMISSION_NOT_FOUND`, profil guru tidak ada → 403.
- Status wajib `submitted` atau `graded`; selain itu `409
  SUBMISSION_NOT_SUBMITTED` (belum dikumpulkan → tolak, sesuai task).
- AI belum dikonfigurasi → `400 AI_NOT_CONFIGURED` sebelum satu pun panggilan
  keluar (dijamin 0 panggilan di test).
- Teks jawaban siswa dikirim ke AI **hanya karena guru menekan tombol**;
  tidak ada pemanggilan otomatris.
- Catatan audit tidak perlu (bukan aksi Admin); pemakaian terekam di log
  server Gin biasa (method+path saja, isi jawaban tidak pernah masuk log).

## 5. Pemetaan kode kesalahan

| HTTP | Kode | Penyebab |
|---|---|---|
| 400 | `VALIDATION_ERROR` | ID pengerjaan tidak valid |
| 400 | `AI_NOT_CONFIGURED` | Base URL / API key / model belum lengkap |
| 403 | `FORBIDDEN` | Pengerjaan bukan milik guru ini |
| 404 | `SUBMISSION_NOT_FOUND` | Pengerjaan tidak ada |
| 409 | `SUBMISSION_NOT_SUBMITTED` | Belum dikumpulkan |
| 502 | `AI_AUTH_FAILED` | Key ditolak penyedia |
| 502 | `AI_TIMEOUT` | Penyedia terlalu lambat |
| 502 | `AI_UNAVAILABLE` | Penyedia tidak bisa dihubungi |
| 502 | `AI_RESPONSE_INVALID` | Keluaran tidak bisa dibaca, sudah diulang sekali |

Keputusan pemetaan HTTP: `AI_NOT_CONFIGURED` → 400 (konsisten dengan handler
Pengaturan Sistem BE-19); kegagalan upstream AI → **502 Bad Gateway** karena
backend sehat, penyedianya yang bermasalah — bukan 500, supaya FE bisa
menampilkan pesan `AI_*` yang tepat tanpa menganggap server rusak.

## 6. Berkas yang ditambah/diubah

**Baru**

| Berkas | Isi |
|---|---|
| `backend/internal/dto/teacher_ai_suggestion.go` | `AISuggestionAnswer`, `AISuggestionResponse` |
| `backend/internal/service/teacher_ai_suggestion_service.go` | alur BE-25: guard, penyusunan payload, prompt, retry sekali, jangkar skor, pemetaan error AI |
| `backend/internal/service/teacher_ai_suggestion_service_test.go` | unit test service (sukses, guard, not configured, 3 kegagalan gateway, retry, semua saran tidak sah, jangkar, prompt tanpa nama siswa) |
| `backend/internal/handler/teacher_ai_suggestion_handler.go` | parsing param + respons POST |
| `backend/internal/handler/teacher_ai_suggestion_handler_test.go` | unit test handler + pemetaan 8 error |
| `backend/internal/router/teacher_suggestion_routes_test.go` | guard peran route |
| `bruno/LearnTrace API/3. Guru/3.8 Saran Nilai AI/*` | dokumentasi + 4 request Bruno |

**Diubah**

- `backend/internal/repository/teacher_repository.go` — interface
  `TeacherRepository` bertambah `ListShortAnswerKeys` (BE-25).
- `backend/internal/repository/teacher_grading_repository.go` — implementasi
  `ListShortAnswerKeys`: kunci jawaban soal short satu pengerjaan (1 query,
  join `Answer`↔`Question`).
- `backend/internal/handler/teacher_handler.go` — pemetaan error BE-25 di
  `writeTeacherError` (5 kode `AI_*`).
- `backend/internal/router/router.go` — wiring handler + route POST; semua
  konstruktor wrapper ikut disesuaikan; constructor test baru
  `NewWithTeacherSuggestion`.
- `backend/internal/router/workspace_monitoring_routes_test.go`,
  `student_activity_routes_test.go` — penyesuaian argumen konstruktor router.
- `backend/internal/service/teacher_service_test.go` — mock
  `TeacherRepository` bertambah `ListShortAnswerKeys`.
- `bruno/LearnTrace API/opencollection.yml` — daftar folder dan ketersediaan
  route sampai BE-25.

## 7. Dokumentasi Bruno

Folder baru **3. Guru / 3.8 Saran Nilai AI**:

1. `1. Minta Saran Nilai.yml` — POST utama + contoh respons lengkap + tabel
   gagal 9 baris.
2. `2. Ditolak - Belum Dikumpulkan.yml` — pengerjaan `in_progress` → 409.
3. `3. Ditolak - Bukan Guru.yml` — token `{{siswaToken}}` → 403.
4. `4. Gagal - AI Tidak Tersedia.yml` — 502 dengan variasi kode `AI_*`.

Semua memakai environment `Local` dan `{{guruToken}}` dari `0. Mulai di Sini`.

## 8. Pengujian

| Perintah | Hasil |
|---|---|
| `go build ./...` | lulus |
| `go vet ./...` | lulus |
| `go test ./...` (mock gateway) | lulus semua 16 paket |

Cakupan unit test saran nilai:

- Sukses campuran: 4 soal (essay, short dinilai-auto, short belum, code) →
  4 saran; AI dipanggil tepat 1×; payload AI berisi 3 soal (short dinilai
  tidak dikirim); `model_used` dari gateway; feedback umum tersaji.
- Jangkar: skor AI 20 untuk bobot 15 → 15; skor −3 → 0; semua saran dijamin
  0..bobot.
- Soal short dinilai-auto → skor salinan + teks "Mengikuti hasil penilaian
  otomatis."; feedback kosong dari AI → `null`.
- Prompt: payload memuat teks jawaban + kunci jawaban, **tidak memuat**
  nama/email siswa; system prompt memuat aturan wajib.
- Guard: `in_progress` → `SUBMISSION_NOT_SUBMITTED` tanpa panggilan AI;
  tidak ada → `SUBMISSION_NOT_FOUND`; bukan pemilik → `FORBIDDEN`.
- `AI_NOT_CONFIGURED` → ditolak sebelum panggilan (0 panggilan).
- Gateway gagal: auth → `AI_AUTH_FAILED`, timeout → `AI_TIMEOUT`,
  connect → `AI_UNAVAILABLE`.
- Keluaran tidak sah: dua kali gagal → `AI_RESPONSE_INVALID` dengan tepat
  2 panggilan; gagal lalu sah → sukses; `suggestions` kosong → invalid;
  semua skor tidak sah → invalid.
- Handler: param tidak valid, sukses, pemetaan 8 error (400/403/404/409/502).
- Route: guru `200`, siswa/admin/tanpa token `401/403`.

> **Catatan lingkungan:** MySQL tidak terpasang di mesin pengerjaan ini;
> `ListShortAnswerKeys` baru terverifikasi lewat build + review query, belum
> lewat test integrasi. Bila MySQL tersedia, jalankan
> `TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./...`.

## 9. Catatan untuk pekerjaan berikutnya

- BE-26/BE-27 mengikuti pola yang sama (payload data Tinjau → gateway →
  validasi JSON → kode `AI_*`); interface `SuggestionDetailProvider` dan
  helper `suggestionCallError` bisa jadi acuan.
- FE-22 tinggal memetakan: tombol "Saran nilai (AI)" → isi form penilaian
  BE-17 dengan `suggestions[]` ( guru tetap bisa menimpa semua angka );
  kode 502 `AI_*` → pesan "coba lagi".
- Jika nanti butir opsional "kemiripan vs referensi AI" (BE-24 no. 7)
  dikerjakan, `suggestionPayloadAnswer` cukup ditambah satu field dan
  diisi dari hasil mesin BE-22 — tidak ada perubahan kontrak respons.
