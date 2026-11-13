# Laporan Implementasi BE-24

**Tanggal:** 13 November 2026
**Task:** BE-24 — Referensi jawaban AI saat terbit
**Status:** ✅ Selesai

---

## Ringkasan

BE-24 menambahkan referensi jawaban AI per soal — contoh jawaban yang baik
dari **lima model** Pengaturan Sistem yang dipakai guru sebagai pembanding
saat menilai. Siswa tidak pernah melihat referensi ini.

| Method | Path | Akses |
|---|---|---|
| GET | `/api/v1/teacher/assignments/:id/ai-references` | guru pemilik tugas |
| GET | sama + `?question_id=` | guru pemilik tugas |
| POST | `/api/v1/teacher/questions/:questionId/ai-references` | guru pemilik tugas |

Referensi dibuat **saat tugas berhasil terbit**: untuk tiap soal
`essay`/`code`/`query`, kelima model dipanggil **paralel** (per model maksimum
45 detik, total ±120 detik) dan hasilnya disimpan ke `AIReferenceAnswer`
(`UNIQUE(question_id, model)`) berstatus `success`/`failed`. Soal `short`
tidak dibuatkan referensi. **Terbit tidak boleh gagal gara-gara AI.**

`go test ./...` lulus (test integrasi MySQL otomatis dilewati — MySQL tidak
terpasang di mesin pengerjaan ini).

---

## 1. Keputusan desain (disepakati sebelum mulai)

| Pertanyaan | Keputusan |
|---|---|
| Kolom `provider` diisi dari mana? Settings tidak punya field penyedia | **Diturunkan dari host base URL**: `https://openrouter.ai/api/v1` → `openrouter`, `api.openai.com` → `openai` (awalan `api.`/`www.` dibuang, label pertama dipakai). Tanpa hardcode; tidak ada kunci setting baru. Host tak terbaca → `tidak diketahui`. |
| Endpoint opsional no. 8 (regenerasi satu soal) | **Dikerjakan.** POST menimpa referensi satu soal saja (hapus-lalu-simpan dalam satu transaksi). |
| Butir opsional no. 7 (kemiripan jawaban siswa vs referensi) | **Dilewati** — masuk daftar potong P2. |

## 2. Aturan cakupan

- Referensi hanya untuk soal `essay`, `code`, `query`. Soal `short` tidak
  pernah masuk daftar (`ListReferenceQuestions` menyaring tipe) dan permintaan
  regenerasinya ditolak `400 VALIDATION_ERROR`.
- Yang dikirim ke AI **hanya teks soal** (+ bahasa untuk code/query) — teks
  jawaban siswa tidak pernah dikirim.
- `ai_reference_enabled = false` **atau** AI belum lengkap diatur → **0
  panggilan keluar**; GET tetap sukses dengan `references` kosong dan
  `info = "Referensi AI tidak diaktifkan untuk tugas ini."` (kedua kondisi
  memakai pesan yang sama, sesuai task no. 6).
- Akses hanya guru pemilik tugas: tugas tidak ada → `404
  ASSIGNMENT_NOT_FOUND`, bukan pemiliknya → `403 FORBIDDEN`; siswa/admin
  ditolak middleware peran.
- `generated_at` per soal = `created_at` terbaru dari baris referensinya.

## 3. Waktu dan ketahanan panggilan AI

- Kelima model dipanggil **paralel** (`sync.WaitGroup`); satu model gagal
  tidak memengaruhi model lain.
- Batas **per model 45 detik**, dibatasi sisa **anggaran total 120 detik**;
  sisa anggaran yang sudah pendek membuat timeout menyusut ikut mengecil.
- Setiap model **selalu** punya satu baris hasil: diawali `failed` +
  `"waktu habis"`, lalu diperbarui saat jawaban sukses/kegagalan dikenal.
  Karena itu deadline yang sudah lewat pun menghasilkan 5 baris `waktu habis`
  tanpa satu pun panggilan keluar (diuji).
- Pemanggilan lewat pintu tunggal BE-19 (`aigateway.Chat` via `ChatFunc`,
  bisa ditiru di test). `error_message` memakai bahasa guru, bukan detail
  teknis: `waktu habis`, `API key ditolak penyedia`, `koneksi AI belum
  lengkap`, `server AI tidak bisa dihubungi`, `jawaban kosong dari model`.
- Konten jawaban dipangkas spasi; jawaban kosong dianggap gagal.

## 4. Hubungan dengan alur terbit (BE-09)

- `TeacherService` menerima hook baru `SetAIReferenceGenerator` (interface
  `AIReferenceGenerator`) yang dipanggil `PublishAssignment` **setelah**
  `repo.PublishAssignment` sukses.
- Hook dibungkus `_ =` — **kegagalan apa pun dari pembuatan referensi tidak
  pernah menggagalkan terbit** (dijamin test terpisah dengan generator yang
  selalu error). Bentuk respons publish tidak berubah.
- Interface `TeacherService` bertambah satu metode setter; tidak ada mock
  `TeacherService` lain di repo selain satu test handler, yang ikut
  diperbarui. Wiring `router.go` memasang `TeacherAIReferenceService` sebagai
  generator sekaligus handler GET/POST.

## 5. Regenerasi satu soal (opsional no. 8)

- Hanya pemilik tugas; soal `short` ditolak; referensi tidak diaktifkan atau
  AI belum dikonfigurasi → `400 AI_NOT_CONFIGURED` (berbeda dari jalur
  terbit yang diam — di sini guru secara sadar meminta pembuatan ulang,
  jadi kegagalan konfigurasi memang harus kelihatan).
- Penyimpanan memakai `ReplaceQuestionReferences`: hapus referensi lama soal
  itu lalu simpan baris baru dalam **satu transaksi**, sehingga tidak pernah
  ada campuran hasil lama-baru dan `UNIQUE(question_id, model)` selalu terjaga.
- Respons berisi isi soal + `references[]` baru + `generated_at`.

## 6. Berkas yang ditambah/diubah

**Baru**

| Berkas | Isi |
|---|---|
| `backend/internal/dto/teacher_ai_reference.go` | `AIReferenceItem`, `AIReferenceQuestionItem`, `AIReferenceListResponse` |
| `backend/internal/repository/teacher_ai_reference_repository.go` | interface `AIReferenceRepository` + implementasi GORM (context tugas/soal, daftar soal referensi, daftar baris, replace transaksional) |
| `backend/internal/service/teacher_ai_reference_service.go` | alur BE-24: guard, `callReferenceModels` (5 model paralel, 45s/120s), `providerFromBaseURL`, prompt referensi, regenerasi |
| `backend/internal/service/teacher_ai_reference_service_test.go` | unit test service (sukses 15 baris, disabled, tidak terkonfigurasi, gagal chat, pengelompokan, filter, akses, regenerasi, hook terbit) |
| `backend/internal/service/teacher_ai_reference_internal_test.go` | test internal `callReferenceModels`: deadline lewat → semua `waktu habis` tanpa panggilan; hasil campuran + provider dari host |
| `backend/internal/handler/teacher_ai_reference_handler.go` | parsing param + respons GET/POST |
| `backend/internal/handler/teacher_ai_reference_handler_test.go` | unit test handler + pemetaan error |
| `backend/internal/router/teacher_reference_routes_test.go` | guard peran route (guru ya, siswa/admin/tanpa token tidak) |
| `bruno/LearnTrace API/3. Guru/3.7 Referensi AI/*` | dokumentasi + 5 request Bruno |

**Diubah**

- `backend/internal/service/teacher_service.go` — interface `TeacherService`
  bertambah `SetAIReferenceGenerator`; struct bertambah field
  `referenceGenerator`; `PublishAssignment` memanggil hook setelah terbit
  sukses dengan pengecualian yang sengaja diabaikan.
- `backend/internal/handler/teacher_handler.go` — pemetaan error BE-24 di
  `writeTeacherError` (`QUESTION_NOT_FOUND`, `VALIDATION_ERROR`,
  `AI_NOT_CONFIGURED`).
- `backend/internal/router/router.go` — wiring repo/service/handler BE-24 +
  2 route guru; semua konstruktor wrapper ikut disesuaikan; constructor test
  baru `NewWithTeacherReference`.
- `backend/internal/router/workspace_monitoring_routes_test.go`,
  `student_activity_routes_test.go` — penyesuaian argumen konstruktor router.
- `backend/internal/handler/teacher_handler_test.go` — mock
  `TeacherService` bertambah metode setter (kosong).
- `bruno/LearnTrace API/opencollection.yml` — daftar folder dan ketersediaan
  route sampai BE-24.

## 7. Kode kesalahan

| HTTP | Kode | Penyebab |
|---|---|---|
| 400 | `VALIDATION_ERROR` | ID tugas/soal tidak valid, atau soal `short` |
| 400 | `AI_NOT_CONFIGURED` | Regenerasi saat referensi tidak diaktifkan atau AI belum lengkap diatur |
| 403 | `FORBIDDEN` | Tugas bukan milik guru ini; siswa/admin ditolak middleware |
| 404 | `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| 404 | `QUESTION_NOT_FOUND` | Soal tidak ada dalam tugas ini (termasuk soal `short`) |
| 500 | `INTERNAL_SERVER_ERROR` | Kesalahan server/database |

Kegagalan AI saat jalur terbit **tidak pernah** muncul sebagai kode gagal —
terbit tetap sukses; baris `failed` bisa dilihat lewat GET dan dibuat ulang
lewat POST. Pada regenerasi, kegagalan AI menjadi baris `failed` di respons
(status `success: true`) karena barisnya memang disimpan sebagai hasil.

## 8. Dokumentasi Bruno

Folder baru **3. Guru / 3.7 Referensi AI**:

1. `1. Lihat Daftar Referensi.yml` — GET seluruh soal + contoh respons +
   tabel gagal.
2. `2. Lihat Referensi Satu Soal.yml` — GET dengan `?question_id=`.
3. `3. Buat Ulang Referensi Satu Soal.yml` — POST regenerasi + tabel gagal
   termasuk `AI_NOT_CONFIGURED`.
4. `4. Ditolak - Bukan Guru.yml` — memakai `{{siswaToken}}` → `403 FORBIDDEN`.
5. `5. Referensi Kosong - Info.yml` — kondisi tidak diaktifkan: sukses,
   `references` kosong, `info` terisi.

Semua memakai environment `Local` dan `{{guruToken}}` dari `0. Mulai di Sini`.

## 9. Pengujian

| Perintah | Hasil |
|---|---|
| `go build ./...` | lulus |
| `go vet ./...` | lulus |
| `go test ./...` (tanpa `TEST_MYSQL_DSN`) | lulus semua 16 paket; test integrasi MySQL dilewati otomatis |

Cakupan unit test referensi AI:

- Pembuatan saat terbit: 3 soal non-short × 5 model = **15 baris sukses**,
  `provider = "openrouter"` turunan base URL, konten dan `error_message`
  benar; panggilan AI tepat 15.
- `ai_reference_enabled = false` → 0 panggilan, 0 baris, terbit tetap sukses.
- AI belum terkonfigurasi (base URL tanpa key/model) → 0 panggilan.
- Chat gagal (auth ditolak) → 5 baris `failed` berpesan jelas, fungsi tetap
  sukses (terbit tidak gagal).
- Pengelompokan GET per soal, `generated_at` = `created_at` terbaru,
  `error_message` "waktu habis" ikut tersaji.
- GET tidak diaktifkan → `references` kosong + `info` baku.
- Filter `question_id` mengembalikan satu soal; soal asing →
  `ErrReferenceQuestionNotFound`.
- Akses: tugas tidak ada → `ASSIGNMENT_NOT_FOUND`, bukan pemilik →
  `FORBIDDEN`, profil guru tidak ada → `ErrTeacherProfileNotFound`.
- Regenerasi: sukses menimpa (5 panggilan, replace soal 102 saja); soal
  `short`, tidak diaktifkan, AI belum diatur, soal tidak ada, bukan pemilik —
  semuanya ditolak **tanpa satu pun panggilan AI**.
- Internal `callReferenceModels`: deadline lewat → 0 panggilan, semua baris
  `waktu habis`; hasil campuran sukses/gagal + trim konten + provider
  `openai` dari `api.openai.com`.
- Hook terbit: publish sukses memanggil generator dengan ID tugas yang benar;
  generator yang selalu error **tidak** menggagalkan publish.
- Handler: param tidak valid, filter diteruskan, pemetaan 6 error, POST sukses.
- Route: guru `200`, siswa/admin/tanpa token `401/403` untuk GET dan POST.

> **Catatan lingkungan:** MySQL tidak terpasang di mesin pengerjaan ini, jadi
> test integrasi (termasuk seluruh test integrasi lama) hanya terverifikasi
> sebagai lewati. Bila MySQL tersedia, jalankan
> `TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./...`.

## 10. Catatan untuk pekerjaan berikutnya

- FE yang memakai GET ini sebaiknya menampilkan `info` saat muncul dan
  menandai baris `failed` dengan `error_message`-nya, plus tombol yang
  memanggil POST regenerasi per soal.
- Butir opsional no. 7 (kemiripan jawaban siswa vs referensi) sengaja
  dilewati ke P2; mesin kemiripan BE-22 bisa dipakai ulang nanti.
- `provider` dihitung saat pembuatan dan tersimpan per baris; mengganti
  penyedia di Pengaturan Sistem tidak mengubah baris lama sampai referensi
  dibuat ulang.
- Anggaran total 120 detik berjalan per tugas (soal demi soal berurutan,
  lima model paralel per soal). Tugas dengan sangat banyak soal essay bisa
  membuat publish "berhasil lama"; kalau terasa lambat, anggaran bisa
  dipindah menjadi global per terbit di langkah berikutnya.
