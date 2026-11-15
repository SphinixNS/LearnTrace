# Rencana Tugas P2 — LearnTrace

> **Target:** tiga fitur P2 yang di-ACC pemilik project — **saran nilai/feedback AI, penjelas kode, ringkasan miskonsepsi**. Ketiganya bantuan AI untuk guru.
> **Melanjutkan `TASKS_P1.md`.** Nomor task lanjut terus: backend mulai dari **BE-25**, frontend mulai dari **FE-22**.
> **Aturan umum** memakai §0–§3 `TASKS_P0_2MINGGU.md`; istilah P1 (gateway AI, prompt, model, fallback) memakai kamus `TASKS_P1.md`.
> **Jadwal:** **tidak memakai daftar hari** (pengerjaan senggang). Urutan dikunci lewat **Bisa dimulai setelah**. Item task memakai slot yang sama (`Backend 1/2`, `Frontend 1/2/3`).
> **Syarat mutlak:** P2 dikerjakan **setelah seluruh P1 rampung** — ketiga fitur ini memakai gateway AI (BE-19), data referensi (BE-24), dan mesin kemiripan (BE-22).
> Kalau ada teks yang bertentangan dengan `project_brief.md`, brief yang berlaku.

---

## 1. Status fitur P2 (putusan pemilik project, 9 November 2026)

| # | Fitur | Status | Catatan |
|---|---|---|---|
| 1 | **Saran nilai/feedback AI** | ✅ **ACC — dikerjakan** (BE-25 + FE-22) | AI mengusulkan angka nilai + teks feedback sebagai acuan guru; guru tetap memutus dan bisa menimpa |
| 2 | **Penjelas kode** | ✅ **ACC — dikerjakan** (BE-26 + FE-23) | AI menjelaskan isi kode/query jawaban siswa supaya guru menilai lebih cepat. Kode **tidak dijalankan** (tetap aturan §5.1 brief) |
| 3 | **Ringkasan miskonsepsi** | ✅ **ACC — dikerjakan** (BE-27 + FE-24) | AI merangkum pola salah yang berulang di banyak siswa pada satu soal |
| 4 | Bank soal | ❌ **Ditolak** | Tidak dikerjakan, tidak diusulkan ulang |
| 5 | Pengacakan soal | ❌ **Ditolak** | Tidak dikerjakan, tidak diusulkan ulang |
| 6 | Timer lanjutan | ❌ **Ditolak** | Tidak dikerjakan, tidak diusulkan ulang |

---

## 2. Batas scope dan keputusan P2

### 2.1 Di luar P2

- Semua butir 4–6 di tabel atas (ditolak).
- Hosting/deployment, CI, Docker, test browser E2E.
- Fitur AI untuk siswa dalam bentuk apa pun. [Putus — brief §4.5]
- Revisi P0/P1 lain (kalau P0/P1 punya sisa bug, perbaiki di sana, jangan dibawa ke P2).

### 2.2 Keputusan khas P2 — **penting, beda dari P1**

| Hal | Keputusan |
|---|---|
| **Teks jawaban siswa boleh dikirim ke AI** | Di P1 dilarang (lihat §0 P1). Di P2, ketiga fitur ACC memang butuh membaca jawaban siswa, jadi **teks jawaban siswa dikirim ke penyedia AI** saat guru **sengaja menekan tombol** fitur ini. [Putus baru] |
| Transparansi | UI menampilkan keterangan tetap di dekat setiap tombol AI: *"Teks jawaban akan dikirim ke penyedia AI. Bukan bukti pelanggaran. Keputusan ada pada guru."* |
| Sifat hasil | Semua keluaran AI = **saran**. Tidak pernah otomatis menimpa/tersimpan sebagai nilai resmi; guru mengkopi manual atau menekan "Pakai saran" yang mengisi form, lalu menyimpan lewat alur penilaian yang sudah ada (BE-17). |
| Prompt | Wajib bahasa netral, tidak menuduh, bahasa Indonesia. Dilarang kata "curang/plagiat/menipu/terbukti". Keluaran AI tidak pernah mengubah indikator/metrik/level yang dihitung kode. |
| Tanpa AI | Ketiga fitur **tidak punya fallback wajib** (berbeda dari ringkasan proses P1): kalau AI belum dikonfigurasi, tombol menampilkan pesan jelas "AI belum dikonfigurasi. Hubungi Admin di Pengaturan Sistem." — bukan templat, bukan error 500. Aplikasi tetap berjalan penuh tanpa menekan tombol-tombol ini. |
| Penyimpanan | Keluaran saran AI **tidak disimpan database** (diambil ulang setiap guru memintanya). Yang tersimpan tetap nilai resmi dari form penilaian. |
| Penyedia | Sama seperti P1: OpenRouter dulu, lewat `aigateway` BE-19. P2 **tidak** membuat penyedia/klien AI baru. |

### 2.3 Kondisi awal — jangan dikerjakan ulang

Seluruh P1 rampung, khususnya:

| Bagian | Kenapa P2 butuh |
|---|---|
| BE-19 — `aigateway` + Pengaturan Sistem | Satu-satunya pintu memanggil AI; ketiga task P2 memakai fungsinya |
| BE-17 — endpoint penilaian (`/grade`) | Saran nilai akhirnya jadi nilai resmi lewat sini |
| BE-22 — mesin kemiripan | Bisa disebut sebagai kontras/salah satu sinyal di saran nilai; ringkasan miskonsepsi memakai pola jawaban |
| BE-24 — referensi AI | Penjelas kode bisa memakai referensi model sebagai lawan bicara jawaban siswa |
| FE-16 — halaman Tinjau lengkap | Semua UI P2 lahir di halaman Tinjau / Monitoring yang sudah nyata |

> **Peringatan:** kalau data pengerjaan siswa masih berasal dari data contoh, fitur P2 jadi sia-sia. P2 adalah fitur terakhir; pastikan **P0 + P1 utuh dulu**.

---

## 3. Slot, urutan, dan pengaman

### 3.1 Slot penanggung jawab

| Slot | Fokus utama di P2 |
|---|---|
| **Backend 1** | Saran nilai/feedback AI (BE-25), penjelas kode (BE-26) — karena paling dekat dengan gateway + data Tinjau |
| **Backend 2** | Ringkasan miskonsepsi (BE-27) — agregasi di tingkat tugas/soal + izin guru |
| **Frontend 2** | Panel saran nilai di tab Penilaian (FE-22), kartu ringkasan miskonsepsi (FE-24) |
| **Frontend 3** | Panel penjelas kode (FE-23) — menyandingkan dengan editor CodeMirror |
| **Frontend 1** | Tugas utamanya di admin; di P2 berperan sebagai reviewer/tester UI guru + menyiapkan koleksi Bruno |

### 3.2 Urutan yang dianjurkan

| Tahap | Task | Karena |
|---|---|---|
| 1 | **BE-25** | Fondasi alur: menggabungkan data Tinjau ke prompt; BE-26/BE-27 mengikuti pola yang sama |
| 2 (paralel) | **BE-26, BE-27** | Satu-satunya perbedaan: prompt + payload |
| 3 | **FE-22, FE-23, FE-24** | Boleh paralel; FE-22/FE-23 semuanya di halaman Tinjau, FE-24 di halaman Detail Tugas guru |
| 4 | Demo + checklist §6 | — |

Catatan: FE boleh memakai data contoh sementara selama bentuknya sama dengan kontrak API.

### 3.3 Daftar potong bila waktu mepet

Potong dengan urutan ini (dari atas):

1. **Penjelas kode** (BE-26 + FE-23) — paling opsional dari ketiganya; guru masih bisa cek manual.
2. **Ringkasan miskonsepsi** (BE-27 + FE-24) — butuh banyak siswa supaya berguna.
3. **Saran nilai** dipertahankan sampai akhir karena paling memudahkan guru.

Jangan memotong aturan netral/prompt: itu yang menjaga nama baik aplikasi saat demo.

---

## 4. Task backend

### BE-25 — Saran nilai dan feedback AI

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** seluruh P1 rampung (khususnya BE-19 + BE-17)

**Tujuan sederhana:** Di halaman Tinjau, guru menekan tombol "Saran nilai (AI)" dan mendapat **usulan** angka nilai per soal + teks feedback per soal + feedback umum. AI bukan pemberi nilai terakhir; guru menyimpan keputusan lewat form penilaian yang sudah ada.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/submissions/:id/ai-suggestion` | Guru | Tidak ada | `suggestions[]` (`answer_id`, `question_id`, `question_prompt`, `type`, `weight`, `suggested_score` (0–`weight`), `suggested_feedback`), `general_feedback_suggestion`, `model_used`, `created_at` |

**Yang dikerjakan:**
1. Validasi: pengerjaan milik guru ini (gabungan tugas ↔ `ClassSubject`), status `submitted` atau `graded`. Belum dikumpulkan → tolak.
2. Susun payload untuk AI: teks setiap soal (prompt, bobot, tipe; untuk soal `short` ikut kunci jawabannya supaya AI tahu jawaban benar), **teks jawaban siswa** (boleh dikirim di P2 — lihat §2.2), nilai & feedback yang sudah ada, ringkasan indikator proses (metrik + level, ringkas, tanpa isi log mentah), dan nilai kemiripan dengan referensi AI (kalau opsional BE-24 sudah jalan).
3. Prompt wajib berisi aturan: bahasa Indonesia netral, tidak menuduh, `suggested_score` harus antara 0 dan `weight` soal, feedback boleh kosong, satu soal satu saran. Keluarkan JSON.
4. Validasi keluaran: parse JSON; jangkar angka (skor tidak boleh melebihi bobot; di luar → potong atau ulang sekali; tetap salah → hanya saran soal yang valid yang dikirim).
5. **Tidak disimpan database.** Hasil langsung dibalas ke guru. Tekan lagi → dicoba lagi.
6. Catatan audit: tidak perlu (bukan aksi Admin); tetap catat pemakainya ke log server biasa tanpa isi jawaban (jumlah karakter boleh, teks jangan).
7. Timeout gateway 60 detik. Kalau gagal → `AI_TIMEOUT` yang dipetakan frontend jadi pesan.

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `FORBIDDEN` | Pengerjaan bukan milik guru ini |
| `SUBMISSION_NOT_FOUND` | Data pengerjaan tidak ada |
| `SUBMISSION_NOT_SUBMITTED` | Belum dikumpulkan |
| `AI_NOT_CONFIGURED` | Gateway belum punya base URL / key / model lengkap |
| `AI_UNAVAILABLE` / `AI_CONNECT_FAILED` | Penyedia tidak bisa dihubungi |
| `AI_AUTH_FAILED` | Key ditolak |
| `AI_TIMEOUT` | Penyedia terlalu lambat |
| `AI_RESPONSE_INVALID` | Keluaran tidak bisa dibaca / tidak sah, sudah diulang sekali |

**Yang harus diperhatikan:**
- Keluaran AI **tidak pernah** langsung mengganti `Answer.score` / `total_score` / status `graded`. Yang berhak menulis itu BE-17 dari form guru.
- Isi jawaban siswa dikirim ke AI hanya karena guru menekan tombol. Tidak ada permintaan otomatis.
- Untuk soal `short`, saran nilai boleh mengikuti penilaian otomatis (sudah jalan di BE-13/BE-17) — tetap mengikuti hasil auto-grade; saran hanya mengutip.
- Jangan kirim nama siswa ke prompt; cukup "siswa" satu orang, konteksnya satu pengerjaan.

**Cara memastikan selesai:**
- Guru menekan tombol pada pengerjaan `submitted` (mock AI lokal) → saran + feedback umum datang; semua `suggested_score` ≤ bobot.
- Menyimpan nilai tetap lewat BE-17 (saran tidak mengubah nilai dengan sendirinya).
- Pengerjaan `in_progress` → 409/400 sesuai daftar kode; bukan saran.
- AI mati → kode jelas, tidak ada 500; frontend tidak simpan data sementara.
- `go test ./...` lulus (mock gateway): skor dijangkar ke bobot, prompt tanpa nama siswa, keluaran AI tidak valid menghasilkan kode gagal yang tepat.

---

### BE-26 — Penjelas kode

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-19 rampung; boleh dimulai bersamaan dengan BE-25

**Tujuan sederhana:** Untuk jawaban tipe `code`/`query`, guru menekan "Jelaskan kode" dan mendapat penjelasan bertingkat (apa yang dilakukan, bagian yang berpotensi salah, cara kerjanya) — membantu guru menilai tanpa menjalankan apa pun.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/answers/:answerId/ai-explanation` | Guru | Tidak ada | `answer_id`, `question_id`, `explanation` (teks panjang, siap tampil), `issues[]` (`description` + opsional `line`), `summary` (1 kalimat), `model_used`, `created_at` |

**Yang dikerjakan:**
1. Validasi tipe: hanya `code` dan `query`. Selain itu → `TYPE_NOT_SUPPORTED`.
2. Payload untuk AI: prompt soal + `language` + **teks kode jawaban** (kalau kosong/terlalu pendek, tolak `CONTENT_EMPTY`).
3. Prompt aturan: jelaskan dengan bahasa lugas; daftar masalah kalau ada (masing-masing 1 kalimat + nomor baris kalau yakin); **jangan menuduh siswa**; bahasa Indonesia; keluar JSON `{"explanation","summary","issues":[...]}`; jangan jalankan kode, hanya baca.
4. Opsional (potong kalau sempit): lampirkan referensi AI soal itu (BE-24) supaya AI bisa menilai "seberapa mendekati jawaban contoh" — beri label sebagai pembanding.
5. Timeout 60 detik; kegagalannya memakai daftar kode di BE-25.
6. Tidak disimpan database.

**Kemungkinan jawaban gagal:** sama pola BE-25, ditambah:

| Kode | Arti |
|---|---|
| `TYPE_NOT_SUPPORTED` | Jawaban bukan tipe kode/query |
| `CONTENT_EMPTY` | Jawaban kosong / terlalu pendek untuk dijelaskan |

**Yang harus diperhatikan:**
- Kode **tidak pernah dijalankan** (aturan tetap §5.1 brief), tidak ada perintah `exec`, tidak ada sandbox.
- Penjelasan bukan vonis. Yang berguna bukan "kode ini salah", tetapi "bagian X belum menangani kasus Y".
- Nomor baris hanya disebut kalau yakin; pemisahan baris beda antar bahasa. AI harus cermat menyebut nomor, atau tidak menyebut sama sekali.

**Cara memastikan selesai:**
- Jawaban kode lokal (mock) → `explanation` + `issues` tampil dengan konteks soal yang benar.
- Jawaban tipe `essay` → `TYPE_NOT_SUPPORTED`, tidak dijawab.
- Jawaban kosong → `CONTENT_EMPTY`.
- AI mati → kode jelas.
- `go test ./...` lulus (uji tipe yang ditolak, isi kosong, validasi JSON).

---

### BE-27 — Ringkasan miskonsepsi per soal

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-19 rampung; lebih baik BE-22 sudah jalan (untuk sinyal kemiripan antar jawaban) dan BE-25 sudah mencontohkan pola payload

**Tujuan sederhana:** Guru di halaman Detail Tugas memilih satu soal dan menekan "Ringkasan miskonsepsi": AI membaca sekian jawaban siswa yang sudah dikumpulkan untuk soal itu dan merangkum pola salah yang berulang, disertai saran pembahasan perbaikan. Nama siswa tidak dikirim.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary` | Guru | Tidak ada | `question_id`, `answers_count` (jumlah jawaban yang dibaca), `summary`, `patterns[]` (`pattern`, `rough_share` opsional), `suggestion`, `anonymized` (selalu `true`), `model_used`, `created_at` |

**Yang dikerjakan:**
1. Validasi: soal milik tugas + tugas milik guru ini; tipe `essay`/`code`/`query` (jawaban singkat dinilai benar/salah baku, jadi tidak bermakna untuk pola miskonsepsi — kembalikan `TYPE_NOT_SUPPORTED`).
2. Butuh minimal **5** jawaban terkumpul (`submitted`/`graded`) — di bawah itu `TOO_FEW_ANSWERS`, supaya AI tidak membuat kesan pola dari 1–2 jawaban.
3. Payload untuk AI: teks soal, **daftar jawaban tanpa nama** (mis. `Jawaban 1..N` dalam urutan diacak supaya pemiliknya tidak bisa ditebak), metrik ringkas per jawaban (rasio tempel, cpm) sebagai sinyal pola pengerjaan, dan ringkasan kemiripan dari BE-22 (opsional).
4. Aturan prompt: bahasa Indonesia netral; ringkas pola yang berulang (mis. "semua jawaban menganggap array dan linked list saling menggantikan"); jangan menyebut kelompok siswa; keluarkan JSON `{"summary","patterns":[...],"suggestion"}`; saran berupa pembahasan pembelajaran, bukan label soal.
5. Batas payload: kalau jawaban sangat panjang, ambil maksimal per jawaban (mis. 4.000 karakter) supaya prompt tidak meledak; beri tanda bahwa jawaban dipotong.
6. Timeout 60 detik; kegagalannya memakai daftar kode di BE-25.
7. Tidak disimpan database.

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` / `QUESTION_NOT_FOUND` | Tugas/soal tidak ada |
| `FORBIDDEN` | Bukan tugas milik guru ini |
| `TYPE_NOT_SUPPORTED` | Soal `short` dikecualikan |
| `TOO_FEW_ANSWERS` | Kurang dari 5 jawaban terkumpul |
| `AI_NOT_CONFIGURED` / `AI_UNAVAILABLE` / `AI_TIMEOUT` / `AI_RESPONSE_INVALID` | Seperti BE-25 |

**Yang harus diperhatikan:**
- **Anonim wajib.** Tidak ada nama / kelas / email siswa di prompt; karena identitasnya tidak dikirim, pola tidak bisa ditelusuri balik ke siswa tertentu.
- Respons diberi `anonymized = true` supaya frontend bisa menampilkan catatan ini di layar.
- Untuk kode/query, pola miskonsepsi biasanya lebih terstruktur (mis. lupa menangani kasus kosong); biarkan AI mengelompokkan sendiri, jangan paksa taksonomi di promptnya.

**Cara memastikan selesai:**
- Soal `essay` dengan 6 jawaban (mock) → rangkuman + pola, dan prompt yang dikirim tidak mengandung nama siswa atau email (uji isi payload).
- 3 jawaban saja → `TOO_FEW_ANSWERS` dengan pesan yang jelas.
- Ada jawaban yang lebih panjang dari batas per jawaban → dipotong dan diberi tanda potong.
- AI mati → kode gagal yang jelas.
- Guru lain meminta tugas yang bukan miliknya → 403.
- `go test ./...` lulus.

---

## 5. Task frontend

### FE-22 — Panel "Saran nilai (AI)" di tab Penilaian

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** BE-25 dan FE-16 rampung

**Tujuan sederhana:** Guru menekan "Saran nilai (AI)", saran datang dari server, dan guru bisa menyalin/mengisinya ke form penilaian yang sudah ada — penyimpanan tetap lewat tombol simpan yang lama.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/submissions/:id/ai-suggestion` | Tombol "Saran nilai (AI)" | — | `suggestions[]`, `general_feedback_suggestion`, `model_used` |

**Yang dikerjakan:**
- Panel baru di tab Penilaian (bukan mengganti form): spinner saat meminta, lalu daftar saran per soal (nilai usulan vs bobot + teks feedback) + saran feedback umum.
- Tombol **"Pakai saran"** per butir → mengisi kolom nilai/feedback form (bisa diubah lagi); tombol "Pakai semua". Tidak ada penyimpanan otomatis apa pun di sini — simpan tetap tombol "Simpan Nilai" yang sudah ada.
- Tampilkan nama model yang dipakai (`model_used`) supaya guru tahu sumber saran.
- Keterangan tetap di atas panel: *"Teks jawaban dikirim ke penyedia AI. Semua saran bisa diubah. Bukan bukti pelanggaran. Keputusan ada pada guru."*
- Kesalahan dipetakan: `AI_NOT_CONFIGURED` ("AI belum dikonfigurasi, hubungi Admin"), `AI_TIMEOUT` ("AI tidak menjawab, coba lagi"), `FORBIDDEN`, `SUBMISSION_NOT_SUBMITTED` ("Kumpulkan dulu sebelum minta saran").
- Soal `short` pada saran: bila saran mengikuti hasil auto-grade, tampil "dinilai otomatis oleh sistem".

**Cara memastikan selesai:**
- Saran muncul dan mengisi form tanpa menyimpan apa pun sampai guru menekan simpan.
- Simpan tetap jalan lewat BE-17; total nilai tidak berubah tanpa aksi guru.
- AI mati/TIMEOUT → pesan jelas, tidak ada 500 mentah yang tampil.
- Pengerjaan belum dikumpulkan → pesan "Kumpulkan dulu sebelum minta saran", bukan tampilan kosong.
- `npm run build` dan `npm run lint` lulus.

**Catatan implementasi FE-22:** Panel meminta saran hanya setelah klik guru melalui `POST /teacher/submissions/:id/ai-suggestion`. Saran dan feedback umum hanya mengisi state form, menandai perubahan belum disimpan, dan tetap harus disimpan lewat tombol nilai yang sudah ada. Pesan persetujuan pengiriman teks jawaban tampil dekat tombol; error AI dipetakan ke pesan yang netral dan bisa dicoba ulang. Saran jawaban singkat yang memakai hasil auto-grade diberi label sistem.

---

### FE-23 — Panel "Penjelas kode" di Tinjau

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** BE-26 dan FE-16 rampung

**Tujuan sederhana:** Di tab Jawaban untuk soal `code`/`query`, guru menekan "Jelaskan kode" dan membaca penjelasan + daftar bagian yang berpotensi salah (nomor baris kalau ada).

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/answers/:answerId/ai-explanation` | Tombol "Jelaskan kode" pada jawaban aktif | — | `explanation`, `issues[]`, `summary`, `model_used` |

**Yang dikerjakan:**
- Tombol hanya tampil untuk soal `code`/`query`; soal lain tidak menampilkan apa pun.
- Hasil tampil dalam kartu: `summary` (1 kalimat) di atas, `explanation` sebagai paragraf, `issues[]` sebagai daftar (nomor baris bila disediakan).
- Kolom pembanding tetap tersedia: jawaban siswa tampil di sisi kiri dengan CodeMirror, penjelasan di sisi kanan.
- Keterangan tetap: *"Kode tidak dijalankan. AI membaca teksnya saja. Bukan bukti pelanggaran."*
- Kesalahan dipetakan seperti BE-26 (`TYPE_NOT_SUPPORTED` tak terlihat karena tombol hilang; `CONTENT_EMPTY` — "Jawaban masih kosong"; `AI_*` seperti FE-22).

**Cara memastikan selesai:**
- Klik → penjelasan muncul; klik soal `short` tidak menampilkan tombol ini.
- Jawaban kosong tidak menyebabkan request percuma (tombolnya tetap ada, tapi pesan yang muncul adalah keterangan "isi jawaban masih kosong").
- AI mati → pesan jelas.
- `npm run build` dan `npm run lint` lulus.

**Catatan implementasi FE-23:** Untuk tipe `code`/`query`, kartu penjelas hanya meminta data melalui `POST /teacher/answers/:answerId/ai-explanation` setelah klik. Kartu menampilkan CodeMirror read-only di samping summary, explanation, daftar isu, dan model dari server. Jawaban di bawah ambang isi ditolak di frontend tanpa request; hasil tidak menyentuh nilai atau indikator.

---

### FE-24 — Kartu "Ringkasan miskonsepsi" di Detail Tugas Guru

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** BE-27 dan FE-10 rampung

**Tujuan sederhana:** Di halaman Detail Tugas guru, pilih satu soal dulu, lalu minta ringkasan pola salah yang berulang dari jawaban-jawaban siswa yang sudah dikumpulkan.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/assignments/:id/questions/:questionId/misconception-summary` | Tombol pada soal yang dipilih | — | `summary`, `patterns[]`, `suggestion`, `answers_count`, `anonymized` |

**Yang dikerjakan:**
- Di daftar soal Detail Tugas (status `published`/`closed`), tiap soal `essay`/`code`/`query` punya pintasan kecil "Ringkasan miskonsepsi". Soal `short` tidak menampilkannya.
- Modal/kartu hasil: jumlah jawaban dibaca (`answers_count`), ringkasan, daftar pola (`patterns[]`), dan `suggestion` pembahasan. Tampilkan label "Jawaban anonim" — `anonymized = true`.
- Keterangan tetap: *"Jawaban dikirim dalam bentuk anonim. AI membaca teks jawaban. Bukan vonis atas siswa mana pun."*
- Kesalahan dipetakan: `TOO_FEW_ANSWERS` ("Jawaban terkumpul masih < 5"), `TYPE_NOT_SUPPORTED`, `AI_*` seperti FE-22.
- Tidak menampilkan nama siswa di pola — hanya polanya.

**Cara memastikan selesai:**
- Klik → ringkasan datang, anonim ditegaskan di layar.
- Dengan < 5 jawaban → pesan yang jelas, bukan tampilan kosong.
- AI mati → pesan jelas.
- `npm run build` dan `npm run lint` lulus.

**Catatan implementasi FE-24:** Pintaasan hanya muncul untuk soal `essay`/`code`/`query` pada tugas `published`/`closed`. Shortcut membuka modal; permintaan baru dikirim setelah guru menekan tombol konfirmasi di samping keterangan privasi. Modal memakai respons endpoint nyata, menampilkan hasil hanya jika server mengonfirmasi `anonymized: true`, dan tidak merender nama siswa. Kode `TOO_FEW_ANSWERS` serta kegagalan AI punya pesan dan aksi coba lagi.

---

## 6. Pembagian per orang

| Slot | Task | Catatan |
|---|---|---|
| **Backend 1** | BE-25, BE-26 | Membuat pola payload + prompt yang dipakai BE-27 |
| **Backend 2** | BE-27 | Menunggu BE-25 selesai dulu supaya mengikuti pola payload yang sama |
| **Frontend 2** | FE-22, FE-24 | Tab Penilaian + Detail Tugas |
| **Frontend 3** | FE-23 | Editor + panel penjelasan |
| **Frontend 1** | Reviewer/tester UI + Bruno | Memasukkan semua endpoint P2 ke koleksi Bruno & menguji izin per peran |

---

## 7. Aturan kolaborasi (ringkas — sama seperti P0/P1)

- Satu task satu cabang (`feat/BE-25-saran-nilai`, dst.). PR → review → merge.
- Bruno: setiap endpoint P2 masuk folder `3. Guru`/`2. Admin` yang tepat, beserta contoh respons.
- Jangan commit API key; `.env.example` sudah cukup.

---

## 8. Checklist demo P2

| No | Yang diuji | Cara menguji | Lulus jika |
|---|---|---|---|
| 1 | Saran nilai | Klik "Saran nilai (AI)" pada pengerjaan `submitted` | Saran tampil; tidak menyimpan apa-apa sampai guru menekan simpan; guru bisa pakai/ubah/tolak semuanya |
| 2 | Penjelas kode | Soal `code`, klik "Jelaskan kode" | Penjelasan tampil; kode tidak dijalankan |
| 3 | Ringkasan miskonsepsi | Klik pada soal yang punya ≥ 5 jawaban | Ringkasan + pola tampil; label anonim jelas |
| 4 | Tanpa AI | Kosongkan Pengaturan Sistem | Ketiga tombol menampilkan pesan "AI belum dikonfigurasi", bukan 500 |
| 5 | Aturan izin | Siswa/Admin mencoba ketiga endpoint | 403 semuanya |
| 6 | Bahasa netral | Periksa semua teks keluaran demo | Tanpa kata menuduh; level/status tidak diubah oleh AI |

---

## 9. Risiko dan pengaman

1. **Mengirim isi jawaban siswa ke AI.** Pengaman: hanya saat guru menekan tombol; UI menampilkan keterangan transparan; ingatkan saat demo bahwa di P1 tidak ada isi jawaban yang dikirim.
2. **Keluaran AI menuduh.** Pengaman: prompt menolak kata-kata menuduh + review PR menolak kalimat menuduh; putusan tetap di guru, bukan AI.
3. **Biaya/kuota OpenRouter.** Pengaman: pakai model `:free`; pemakaian manual per klik, bukan batch.
4. **AI lambat/jeda.** Pengaman: timeout 60 detik + respons tidak disimpan → coba lagi murah.
5. **Ketergantungan P1 bermasalah.** Pengaman: BE-19/BE-22/BE-24 harus benar-benar rampung sebelum P2 dimulai; kalau tidak, tunda P2.
6. **Regresi akibat P2.** Pengaman: P2 hanya menambah endpoint baru + panel; jangan menyentuh file P0/P1 kecuali menambah pintasan kecil.

---

## 10. Kalimat penutup untuk tim

P2 adalah alat bantu untuk guru: saran nilai, penjelasan kode, pola miskonsepsi. Ketiganya bergantung pada fondasi AI P1 dan tidak punya jalur wajib — kalau semua bagian AI bermasalah, demo tetap bisa berjalan dengan aplikasi P0+P1 penuh. Kerjakan P2 tepat setelah P1 selesai; jangan mulai P2 selama P0/P1 masih berbug.
