# Laporan Implementasi BE-22

**Tanggal:** 12 November 2026
**Task:** BE-22 — Kemiripan antar siswa dan pencocokan tempelan identik
**Status:** ✅ Selesai

---

## Ringkasan

BE-22 menambahkan satu endpoint guru untuk melihat pasangan jawaban siswa yang
mirip pada satu tugas, dihitung sepenuhnya di backend:

| Method | Path | Akses |
|---|---|---|
| GET | `/api/v1/teacher/assignments/:id/similarities` | guru pemilik tugas |

Parameter opsional: `question_id`, `page`, `limit`. Respons per pasangan:
`result_id`, `question_id`, `question_prompt`, `student_a`, `student_b`,
`answer_id_a`, `answer_id_b`, `score`, `level`, `paste_identical`,
`matched_parts[]`, ditambah `total/page/limit`.

Perhitungan memakai shingle 3 kata + Jaccard. Pencocokan tempelan identik
memakai payload event `paste`/`drop` (minimal 30 karakter setelah normalisasi)
dan tampil sebagai indikator terpisah dari skor. Hasil disimpan di tabel
`SimilarityResult` sebagai cache.

`go test ./...` lulus, baik tanpa maupun dengan `TEST_MYSQL_DSN` (MySQL lokal),
termasuk test integrasi repository baru dan test migrasi.

---

## 1. Aturan cakupan

- Hanya jawaban **dalam tugas yang sama**, dibandingkan **per soal**.
- Hanya pengerjaan berstatus `submitted` atau `graded`. `in_progress` dan
  `not_started` tidak dibandingkan agar cache tidak terus berubah.
- Soal `short` tidak pernah menerima pasangan.
- Jawaban kosong atau kurang dari 10 karakter dikecualikan.
- Siswa dengan akun nonaktif tetap ikut dibandingkan (tidak difilter
  `is_active`).
- Satu siswa hanya punya satu submission per tugas (unique index), tetapi
  pasangan dengan `student_id` sama tetap dijaga agar tidak muncul.

## 2. Mesin kemiripan (`internal/similarity`)

1. **Normalisasi** — huruf kecil, tanda baca dibuang, spasi ganda dirapikan.
2. **Shingle** — potongan 3 kata; jawaban dengan kurang dari 3 kata memakai
   potongan 1 kata.
3. **Skor Jaccard** — (potongan sama) ÷ (seluruh potongan gabungan), 0–1,
   dibulatkan 4 desimal (sesuai `decimal(5,4)`).
4. **`matched_parts`** — frasa minimal **6 kata berurutan** yang sama.
   Pencarian memakai token kata, lalu teks yang dikembalikan diambil dari
   jawaban A agar huruf besar/kecil dan tanda baca aslinya bisa disorot
   frontend. Frasa yang tumpang tindih tidak dikembalikan dua kali.
5. **Tempelan identik** — teks payload `paste`/`drop` dinormalisasi; dua
   jawaban dianggap `paste_identical` bila memiliki teks yang sama persis
   dengan panjang ≥ 30 karakter. Event dengan `answer_id` null (level sesi)
   ikut dipertimbangkan lewat submission-nya.

Keterbatasan yang disadari (dicatat di Bruno untuk diteruskan ke UI): mengganti
nama variabel, memparafrase, atau menerjemahkan kalimat tidak tertangkap. Kode
sederhana wajar mirip; skor tinggi bukan bukti pelanggaran.

## 3. Level dan ambang

- Ambang dibaca dari tugas (`similarity_high`/`similarity_medium`, persen).
- `score × 100 ≥ high` → `tinggi`; `≥ medium` → `sedang`; di bawahnya → `rendah`.
- Pasangan hanya ditampilkan bila skornya **≥ ambang sedang** (sesuai keputusan
  P1: 80–89% = sedang) **atau** `paste_identical = true`.
- Pasangan yang hanya muncul karena tempelan identik dan skornya di bawah
  ambang memakai `level: "rendah"` apa adanya, supaya level tidak menyesatkan.
  Frontend tetap menampilkan badge `Tempelan identik`.

Urutan hasil: `paste_identical` lebih dulu, lalu skor tertinggi, lalu ID
jawaban. `total` dihitung sebelum paginasi.

## 4. Cache `SimilarityResult`

Migrasi baru `2026_11_12_000001_add_similarity_cache_columns.go`
(`AddSimilarityCacheColumns`) menambahkan:

| Kolom | Tipe | Kegunaan |
|---|---|---|
| `question_id` | `INT(20) NOT NULL` | filter soal + identitas pasangan |
| `level` | `VARCHAR(10) NOT NULL` | level saat dihitung |
| `paste_identical` | `TINYINT NOT NULL` | indikator tempelan identik |
| `matched_parts` | `JSON NULL` | frasa sama yang sudah dihitung |
| `updated_at` | `DATETIME(3) NOT NULL` | invalidasi cache |

Ditambah index `idx_similarityresult_question_id`. Unique pasangan
(`answer_id_a`, `answer_id_b`) dan CHECK `answer_id_a < answer_id_b` dari
migrasi BE-01 tetap berlaku.

Perilaku cache:

- **Seluruh** pasangan yang dihitung disimpan, termasuk yang di bawah ambang,
  supaya pembukaan kedua hanya membaca tabel.
- Cache dipakai ulang bila `updated_at` cache **lebih baru** dari
  `updated_at` kedua jawaban. Bila salah satu jawaban berubah, pasangan
  dihitung ulang dan baris cache diperbarui (ID baris tidak berubah).
- Upsert memakai `ON DUPLICATE KEY UPDATE` (GORM `clause.OnConflict`).
- `matched_parts` disimpan sebagai JSON; bila JSON rusak, API mengembalikan
  daftar kosong (tidak 500).

## 5. Berkas yang ditambah/diubah

**Baru**

| Berkas | Isi |
|---|---|
| `backend/internal/similarity/engine.go` | normalisasi, shingle, Jaccard, matched parts, helper payload |
| `backend/internal/similarity/engine_test.go` | unit test mesin (identik/beda/mirip sebagian/sisipan kata/frasa 6 kata) |
| `backend/internal/dto/teacher_similarity.go` | bentuk respons API |
| `backend/internal/repository/teacher_similarity_repository.go` | query jawaban, event tempelan, cache, cek question_id |
| `backend/internal/repository/teacher_similarity_repository_integration_test.go` | test MySQL query + upsert cache |
| `backend/internal/service/teacher_similarity_service.go` | alur hitung, cache, level, paginasi |
| `backend/internal/service/teacher_similarity_service_test.go` | unit test service (identik, cache, basi, tempelan, short, error) |
| `backend/internal/handler/teacher_similarity_handler.go` | parsing query + respons |
| `backend/internal/handler/teacher_similarity_handler_test.go` | unit test handler |
| `backend/internal/router/teacher_similarity_routes_test.go` | guard peran route |
| `backend/migrations/2026_11_12_000001_add_similarity_cache_columns.go` | migrasi kolom cache |
| `backend/migrations/similarity_cache_migration_test.go` | test migrasi |
| `bruno/LearnTrace API/3. Guru/3.5 Kemiripan/*` | dokumentasi + request Bruno |

**Diubah**

- `backend/internal/model/similarity_result.go` — kolom baru.
- `backend/internal/router/router.go` — handler dan route guru BE-22.
- `backend/internal/handler/teacher_handler.go` — pemetaan
  `ErrSimilarityQuestionInvalid` → `400 VALIDATION_ERROR`.
- `backend/migrations/constraints_migration_test.go` — test "migrasi terakhir"
  dipindahkan ke BE-22; test BE-12 tetap memastikan migrasinya terdaftar.
- `backend/internal/router/workspace_monitoring_routes_test.go`,
  `student_activity_routes_test.go` — penyesuaian argumen konstruktor router.
- `bruno/LearnTrace API/opencollection.yml` — daftar folder dan ketersediaan
  route sampai BE-22.

## 6. Kode kesalahan

| HTTP | Kode | Penyebab |
|---|---|---|
| 400 | `VALIDATION_ERROR` | `question_id`/`page`/`limit` tidak sah, atau `question_id` bukan soal tugas itu |
| 403 | `FORBIDDEN` | tugas bukan milik guru ini; admin/siswa ditolak middleware |
| 404 | `ASSIGNMENT_NOT_FOUND` | tugas tidak ada |
| 500 | `INTERNAL_SERVER_ERROR` | kesalahan server/database |

Tanpa pasangan yang memenuhi ambang, respons tetap `200` dengan `items: []`
dan `total: 0`.

## 7. Dokumentasi Bruno

Folder baru **3. Guru / 3.5 Kemiripan**:

1. `1. Daftar Pasangan Mirip.yml` — request utama + contoh respons + tabel
   kegagalan.
2. `2. Filter Satu Soal.yml` — `?question_id=`.
3. `3. Ditolak - Bukan Guru.yml` — memakai `{{adminToken}}` untuk menunjukkan
   `403 FORBIDDEN`.
4. `folder.yml` — penjelasan cara skor dihitung, cakupan, cache, dan
   keterbatasan.

Semua memakai environment `Local` dan `{{guruToken}}` dari `0. Mulai di Sini`.

## 8. Pengujian

| Perintah | Hasil |
|---|---|
| `go build ./...` | lulus |
| `go test ./...` (tanpa `TEST_MYSQL_DSN`) | lulus; test integrasi MySQL otomatis dilewati |
| `TEST_MYSQL_DSN="root:@tcp(127.0.0.1:3306)/" go test -count=1 ./...` | lulus, termasuk migrasi baru, test integrasi repository kemiripan, dan seluruh alur router |

Cakupan unit test kemiripan:

- dua jawaban identik → skor 1.00, level `tinggi`, `matched_parts` terisi;
- dua jawaban tak bertalian → skor 0 dan tidak muncul;
- menyisipkan kata menurunkan skor;
- jawaban satu kata memakai shingle 1 kata;
- frasa di bawah 6 kata tidak masuk `matched_parts`;
- tempelan identik 40+ karakter pada jawaban berbeda → muncul dengan
  `paste_identical: true` dan `level: "rendah"`;
- soal `short` tidak pernah dipasangkan;
- pembukaan kedua tidak menulis ulang cache; jawaban berubah memicu hitung
  ulang tanpa mengganti `result_id`;
- guru lain → `403`, tugas tidak ada → `404`, `question_id` asing → `400`.

## 9. Catatan untuk pekerjaan berikutnya

- FE-20 dapat langsung memakai bentuk respons ini; `matched_parts` memakai
  ejaan jawaban A sehingga aman untuk disorot.
- Bila nanti muncul kebutuhan membandingkan jawaban `in_progress`, cakupan
  repository cukup diubah di satu query, tetapi cache akan lebih sering basi.
- Perbandingan jawaban siswa vs referensi AI (opsional BE-24) dapat memakai
  `similarity.Score` tanpa perubahan mesin.
