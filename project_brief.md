

# LearnTrace — Project Brief v4

> **Tujuan dokumen:** Konteks lengkap project untuk melanjutkan pengembangan dan menjadi acuan tunggal. Dokumen ini **menggantikan** `LearnTrace_Project_Brief_v3.md`. Jika ada pertentangan antara v3 dan v4, **v4 yang berlaku**.
>
> **Perubahan utama v3 → v4:** Struktur database dirombak total (lihat §13). `User` sekarang khusus auth; profil admin/guru/siswa pindah ke tabel terpisah. Relasi kelas-siswa dan guru-mapel pakai junction table. Skema final ada di `docs/Schema_v4.sql`. Tidak ada soft delete — pakai `is_active` + `ON DELETE RESTRICT`.
>
> Tanda: **[Putus]** = sudah diputuskan. **[Usulan]** = usulan, belum dikonfirmasi. **[Terbuka]** = belum diputuskan.

---

## 0. Perubahan dari v3 ke v4

| Aspek | v3 | v4 (berlaku) |
|---|---|---|
| Tabel akun | `User` dengan `name`, `class_id`, `subject_id` | `User` **hanya auth** (email, password, role). Profil di `Admin`/`Teacher`/`Student` |
| Kelas siswa | `User.class_id` (FK langsung) | **`ClassStudent`** (junction). Satu siswa satu kelas lewat `UNIQUE(student_id)` |
| Mapel guru | `User.subject_id` (FK langsung) | **`TeacherSubject`** (junction). Satu guru satu mapel lewat `UNIQUE(teacher_id)` |
| Soft delete | Dibahas pakai `gorm.Model` | **Tidak ada**. Nonaktifkan pakai `is_active = 0`; cegah hapus pakai `ON DELETE RESTRICT` |
| `ClassSubject` | FK ke `Class` + `Subject` + `Teacher` | Ditambah **FK gabungan `(teacher_id, subject_id)` ke `TeacherSubject`** untuk memastikan mapel guru cocok |
| `ActivityEvent` | `payload`, `created_at` | Ditambah **`seq`** (urutan per submission) dan **`client_offset_ms`** (dasar replay) |
| `AIReferenceAnswer` | `content` saja | Ditambah **`status`** (`success`/`failed`) dan **`error_message`** |
| `Assignment` | Tanpa `published_at` | Ditambah **`published_at`** |
| `Submission` | Tanpa `general_feedback`, `graded_at`, `graded_by` | Ditambah ketiganya |
| `Question` | Tanpa `weight` | Ditambah `weight`, `answer_key`, `alt_keywords` |
| Nama tabel | snake_case (`users`) | **PascalCase** (`User`, `ClassSubject`, `ActivityEvent`) |

---

## 1. Ringkasan Singkat

- **Nama:** LearnTrace
- **Tagline:** *Melihat bagaimana jawaban dibuat*
- **Jenis:** Aplikasi web tugas tertulis digital dengan bukti proses pengerjaan, dengan struktur kelas dan mapel ringan seperti LMS.
- **Konteks:** Mata kuliah IK200 Pemrograman Internet, Prodi Pendidikan Ilmu Komputer, FPMIPA UPI. Dosen: Erlangga, S.Kom., M.T.
- **Stack:** React (Vite) + Tailwind di frontend; Go/Gin + GORM + MySQL di backend; JWT untuk auth; integrasi AI opsional.
- **Bahasa produk:** Indonesia.
- **Peran:** Admin, Guru, Siswa. **[Putus]**

**Satu kalimat:** Admin menyiapkan akun, kelas, dan mapel; siswa mengetik jawaban tugas seperti biasa dan sistem mencatat otomatis *cara teks masuk* (diketik, ditempel, dihapus) serta aktivitas pindah tab; guru melihat indikator, replay pengetikan, dan menilai di satu tempat.

---

## 2. Latar Belakang

Jawaban akhir tidak memperlihatkan bagaimana teks itu dibuat. Guru sulit mengetahui apakah jawaban diketik sendiri, ditempel, atau disalin dari AI. Memeriksa manual puluhan siswa tidak praktis. LearnTrace memberi **bukti perilaku** yang terukur lewat aktivitas biasa di kotak jawaban—**tanpa pengawasan diam-diam**.

---

## 3. Masalah yang Diselesaikan

Jawaban akhir tidak menunjukkan proses. Guru perlu bukti terukur tentang *cara* teks masuk, bukan hanya *hasil*. Sistem mencatat event di kotak jawaban (ketik, hapus, tempel, pindah tab) dan menyajikannya sebagai indikator + replay + ringkasan.

---

## 4. Prinsip Produk

1. **Bukti perilaku, bukan vonis.** Sistem hanya membuktikan *cara teks masuk* (diketik/ditempel), **bukan** membuktikan "ini dari AI".
2. **Bahasa netral.** Dilarang memakai "plagiat", "curang", "pelanggaran", "skor AI", "terbukti" di antarmuka. Gunakan "indikator", "kemiripan", "pola ini konsisten dengan…". Catatan tetap: *"Dibuat otomatis dari log. Bukan bukti plagiarisme. Keputusan ada pada guru."* Kata "plagiarisme" hanya untuk proposal.
3. **Transparan ke siswa.** Siswa diberi tahu sebelum mulai dan diberi peringatan saat tempel atau pindah tab.
4. **Siswa tidak melihat indikator.** Hanya nilai dan feedback.
5. **AI membantu guru, tidak memutuskan.** Level ditentukan kode. AI hanya menulis narasi dan jadi pembanding. Aplikasi jalan penuh tanpa AI.
6. **Sederhana dan layak selesai.** Utamakan alur end-to-end.
7. **Pemisahan Admin dan Guru.** Admin mengelola struktur, tidak menilai, tidak mengakses data proses siswa. **[Putus]**

---

## 5. Cakupan

### 5.1 Tipe soal [Putus]

| Kategori | Input siswa | Catatan |
|---|---|---|
| Essay | Textarea | Log penuh, replay, kemiripan, referensi AI |
| Kode | Editor monospace + nomor baris | **Tidak dijalankan** |
| Query | Editor mode SQL | **Tidak dijalankan**. `type=query`, `language=sql` |
| Jawaban Singkat | Input satu baris | Dinilai otomatis (kunci + kata kunci alternatif). **Dikecualikan** dari kemiripan & referensi AI |

### 5.2 Di luar scope [Putus]

Matematika/rumus, gambar/diagram, drag-drop, upload file, lisan/video, pilihan ganda, menjalankan kode, deteksi tulisan AI berbasis gaya, submit otomatis, mode fullscreen, versi draft, perbandingan versi, refleksi, My Evidence, analytics kelas, landing page, pertanyaan lanjutan AI, registrasi terbuka, banyak akun Admin.

### 5.3 Konteks penggunaan

- Unit kerja = **Tugas** (assignment). Satu tugas berisi beberapa soal.
- Tugas untuk **satu kelas** dalam **satu mapel**. **[Putus]**
- Deadline wajib, batas durasi opsional.
- Konteks: siswa/guru (netral, tanpa nama sekolah).
- Potensi lain (untuk proposal): kuis harian, praktikum, seleksi tertulis, tes masuk.

### 5.4 Struktur organisasi [Putus, versi v4]

- **Admin** membuat kelas, mapel, akun guru, akun siswa, menautkan mapel+guru ke kelas, memasukkan siswa ke kelas.
- **Kelas tidak punya guru pengampu.**
- **Siswa:** tepat **satu kelas** (via `ClassStudent` dengan `UNIQUE(student_id)`).
- **Guru:** tepat **satu mapel** (via `TeacherSubject` dengan `UNIQUE(teacher_id)`), boleh mengajar banyak kelas.
- **Di satu kelas, satu mapel hanya satu guru** (`ClassSubject` dengan `UNIQUE(class_id, subject_id)`).
- Mapel yang sama boleh dipegang guru berbeda di kelas berbeda.
- **Relasi profil:** `User` 1—1 `Admin`/`Teacher`/`Student`. `User` menyimpan email+password+role. Profil menyimpan nama.
- **Aturan validasi backend:**
  - Siswa baru yang sudah punya kelas → tawarkan "pindahkan", bukan kelas kedua.
  - Guru baru yang sudah punya mapel → tidak bisa ditambah mapel lain.
  - `ClassSubject` divalidasi: `teacher_id` harus guru yang memang mengajar `subject_id` itu (dijaga FK gabungan di skema).

Contoh demo: Kelas A dan B; mapel "Pemrograman Dasar" (Dr. Budi Santoso) dan "Basis Data" (Siti Rahmawati); siswa Andi Pratama di Kelas A.

---

## 6. Peran dan Hak Akses

**Admin** (tunggal, di-seed)
- Kelola akun: buat, ubah, nonaktifkan/aktifkan, reset password, impor CSV.
- Kelola kelas: buat, ubah, kelola siswa (tambah/pindah/keluarkan), tautkan mapel+guru.
- Kelola mapel.
- Pengaturan Sistem (koneksi AI, ambang default) dan Log Audit.
- **Tidak boleh** melihat jawaban, log, replay, indikator, kemiripan, atau nilai siswa.

**Siswa**
- Lihat daftar tugas (semua mapel di kelasnya), status, deadline.
- Baca detail, lihat daftar yang dicatat, centang persetujuan, mulai mengerjakan.
- Simpan otomatis, kumpulkan, lihat nilai & feedback, ganti password.

**Guru**
- Lihat kelas tempat mengajar (hanya-baca) + daftar siswa.
- Buat, simpan draf, terbitkan tugas untuk satu kelas dalam mapelnya.
- Pantau status & indikator semua siswa.
- Tinjau jawaban, indikator, replay, kemiripan, referensi AI.
- Nilai + feedback, ekspor nilai CSV, ganti password.

**Aturan izin backend (wajib):**
- Siswa hanya akses submission miliknya + tugas di kelasnya.
- Guru hanya akses kelas/tugas pada penautan `ClassSubject` yang dia pegang.
- Admin **tidak punya** akses ke endpoint submission/answer/event/replay/indikator/nilai.
- Jangan andalkan penyembunyian UI. Semua di backend.

---

## 7. Fitur dan Prioritas

### P0 — wajib
- Login (email+password) JWT + middleware 3 role.
- **Admin:** kelola akun (buat/ubah/nonaktifkan/reset password), kelola kelas + keanggotaan, kelola mapel + penautan. Tanpa ini tidak ada kelas untuk tugas.
- Validasi: 1 siswa 1 kelas; 1 guru 1 mapel; 1 mapel 1 guru per kelas.
- Guru buat/draf/terbitkan tugas dengan soal 4 kategori.
- Siswa lihat tugas, setujui pencatatan, kerjakan, simpan otomatis, kumpulkan.
- Log per jawaban (type/delete/paste/drop) dan per sesi (blur/tab_hidden/tab_visible/mulai/submit).
- Peringatan transparan saat tempel & pindah tab.
- Guru lihat jawaban + highlight tempelan + metrik + level.
- Penilaian dan feedback, siswa lihat hasil.

### P1
- Replay pengetikan.
- Linimasa sesi.
- Kemiripan antar siswa + pencocokan teks tempelan identik.
- Penilaian otomatis jawaban singkat.
- Ekspor nilai CSV.
- Ringkasan proses (narasi AI + fallback templat).
- Pembanding jawaban referensi AI.
- Wajib ganti password saat login pertama.
- Impor CSV akun & keanggotaan.
- Pengaturan Sistem (Admin).
- Log Audit (Admin).

### P2 / opsional
- Saran nilai/feedback AI, penjelas kode, ringkasan miskonsepsi, bank soal, pengacakan, timer lanjutan.

---

## 8. Pencatatan Aktivitas (Log)

### 8.1 Event yang dicatat

| Event | Sumber browser | Data |
|---|---|---|
| `type` | `beforeinput` insertText | posisi, karakter |
| `delete` | `beforeinput` deleteContent* | posisi, jumlah |
| `paste` | `paste` / insertFromPaste | posisi, **isi teks**, panjang |
| `drop` | insertFromDrop | sama |
| `blur`/`focus` | `blur`,`focus` | — |
| `tab_hidden`/`tab_visible` | `visibilitychange` | — |
| `session_start`/`question_switch`/`submit` | aplikasi | — |

**[Putus]** isi teks tempelan disimpan. Pindah tab/blur hanya dicatat + peringatan transparan. Tidak ada submit otomatis. Tidak ada fullscreen.

### 8.2 Integritas & keterbatasan
- **Waktu server** dipakai saat batch diterima (`ActivityEvent.created_at`), bukan waktu browser.
- Event dikirim **bertahap** bersama jawaban. Celah "jawaban ada, log kosong" jadi terlihat.
- Jawaban terakhir di `Answer.content` agar tidak hilang bila tab tertutup.
- **`seq`** = urutan per `submission_id` (diberi frontend, divalidasi backend, `UNIQUE(submission_id, seq)`).
- **`client_offset_ms`** = selisih waktu dari awal sesi (dasar replay).
- **Keterbatasan jujur:** log dari browser bisa dimanipulasi. `blur` bisa terpicu notifikasi. Ketik ulang dari layar lain tidak terdeteksi. IME bisa mempengaruhi deteksi.

### 8.3 Metrik (dihitung backend, tanpa AI)

| Metrik | Cara hitung |
|---|---|
| Persentase diketik vs ditempel | karakter `type` vs `paste`+`drop` |
| Jumlah & ukuran tempelan | hitung `paste`, panjang tiap tempelan |
| Kecepatan mengetik | karakter/menit, termasuk lonjakan |
| Jeda panjang | selang antar event > ambang (mis. 60 detik) |
| Rasio koreksi | `delete` terhadap `type` |
| Keluar tab | jumlah & total durasi `tab_hidden`+`blur` |
| Keluar tab sebelum tempel | ada `tab_hidden` dalam 30 detik sebelum `paste` |
| Kemiripan | skor tertinggi dengan siswa lain |

Contoh output JSON:
```json
{
  "pasted_ratio": 0.82,
  "paste_events": [{"at":"03:12","chars":640},{"at":"03:14","chars":410}],
  "typing_cpm": 38,
  "long_pauses": 1,
  "delete_ratio": 0.01,
  "tab_leaves": 4,
  "tab_leave_before_paste": true,
  "max_similarity": 0.34,
  "level": "tinggi"
}
```

### 8.4 Ambang level

**Kemiripan antar siswa [Putus]:** ≥90% Tinggi, 80–89% Sedang, <80% tidak ditandai.

**Teks ditempel [Usulan]:** >70% Tinggi, 30–70% Sedang, <30% Rendah.

**Level keseluruhan [Usulan]:** tertinggi dari kedua ambang.

**Ambang default oleh Admin [Putus: fitur ada]:** halaman Pengaturan Sistem menyimpan nilai default untuk tugas baru.

**[Terbuka]:** guru boleh ubah ambang per tugas? (saran: ya, karena soal kode pendek sering mirip wajar)

---

## 9. Kemiripan Antar Siswa [Putus]

Hanya **antar jawaban siswa dalam tugas yang sama**. Tidak ada cek ke sumber luar.

**Cara kerja:** normalisasi teks → n-gram (shingles) → Jaccard/cosine → tampilkan pasangan ≥ ambang (80%) + highlight.

**Pencocokan tempelan:** bandingkan `ActivityEvent` bertipe `paste` antar siswa. Dua siswa menempel teks identik = indikator lebih kuat.

**Batasan:** jawaban singkat dikecualikan; soal kode sederhana wajar mirip; rename variabel mengelabui; parafrase tidak tertangkap; MOSS terlalu berat.

Algoritma dipilih (bukan LLM per pasangan): konsisten, bisa dijelaskan, bisa di-highlight, gratis, data tetap di server.

---

## 10. Integrasi AI [Putus]

**Prinsip:** AI membantu guru, tidak ada fitur AI untuk siswa, tidak mendeteksi "tulisan AI", tidak menilai otomatis tanpa tinjauan. Semua fitur AI **opsional** — aplikasi jalan penuh tanpa AI.

### 10.1 Ringkasan Proses dari Log

Alur:
```
Siswa mengetik → [1] Frontend catat event → [2] Backend simpan
→ (guru klik "Buat Ringkasan") → [3] Backend hitung metrik+level
→ [4] AI tulis narasi → [5] Guru lihat ringkasan+replay
```

Aturan:
- AI menerima **hanya metrik, bukan teks jawaban**.
- Prompt melarang menuduh. Gunakan "pola ini konsisten dengan…".
- Output JSON: `summary`, `evidence[]`, `suggestion`.
- Backend validasi level AI = level kode. Kalau beda, **level kode yang dipakai**.
- Dibuat hanya saat guru klik tombol.
- Disimpan di `AnalysisSummary`.
- **Fallback** ke templat kalau AI mati (label "Ringkasan templat").
- Tiap butir bukti bisa diklik untuk loncat ke titik waktu di replay.

### 10.2 Pembanding Jawaban Referensi AI

Saat guru menerbitkan tugas, sistem meminta **5 model AI** menjawab tiap soal Essay/Kode/Query. Disimpan di `AIReferenceAnswer` dengan `provider`, `model`, `status`, `error_message` (kalau gagal), `content`.

- Yang dikirim: **hanya teks soal** (bukan jawaban siswa).
- Biaya: 5 panggilan per soal, bukan per siswa.
- Dibuat saat terbit, sehingga tidak ada delay saat siswa mengerjakan.
- **Keterbatasan:** soal faktual wajar mirip; tier gratis tidak mencakup model yang kemungkinan dipakai siswa. Gunakan bersama indikator log.
- Berlaku untuk Essay/Kode/Query. Jawaban singkat dikecualikan.

### 10.3 Ditolak
- Pertanyaan lanjutan AI.
- Deteksi gaya tulisan AI.
- Nilai otomatis tanpa guru.
- AI per pasangan untuk plagiarisme.

### 10.4 Gateway AI

Backend pakai klien HTTP bergaya OpenAI (`base_url`, `api_key`, daftar model dari konfigurasi). Ganti penyedia tanpa ubah kode.

| Opsi | Ringkas |
|---|---|
| **9Router** (self-hosted) | Gateway open source, endpoint `/v1`, fallback antar penyedia, dashboard port 20128 |
| **OpenRouter** (hosted) | Satu key, banyak model `:free` |
| Langsung ke penyedia | Gemini, Groq, NVIDIA NIM, Mistral, Cloudflare Workers AI |

**[Terbuka]:** 9Router atau OpenRouter. Backend dirancang agar bisa ditunda.

Halaman Pengaturan Sistem menampilkan base URL, API key (tersamar), daftar 5 model + status, tombol "Uji koneksi". Catatan tetap: AI hanya menerima teks soal dan metrik; teks jawaban siswa tidak dikirim; aplikasi jalan penuh tanpa AI.

---

## 11. Alur Pengguna

### Admin
1. Login → dashboard (jumlah pengguna, kelas, mapel, status AI, peringatan).
2. Buat mapel, kelas.
3. Buat akun guru (pilih 1 mapel), akun siswa (pilih 1 kelas), atau impor CSV. Password awal otomatis, tampil sekali.
4. Detail kelas: kelola siswa, tautkan mapel+guru.
5. Reset password, nonaktifkan, pindahkan siswa, pengaturan sistem, Log Audit.

### Login pertama (semua peran)
Login dengan password awal → layar wajib ganti password → dashboard. Lupa: hubungi Admin.

### Siswa
1. Login, lihat tugas (filter per mapel).
2. Detail tugas, baca daftar yang dicatat, centang "Saya mengerti", mulai.
3. Kerjakan: pindah soal, simpan otomatis, toast saat tempel/pindah tab.
4. Kumpulkan: konfirmasi soal terjawab/belum.
5. Lihat nilai + feedback setelah dinilai.

### Guru
1. Login, dashboard.
2. Lihat kelas (hanya-baca).
3. Buat tugas untuk 1 kelas dari kelas yang diajar (mapel otomatis), terbitkan.
4. Pantau tabel status + indikator.
5. Tinjau: highlight tempelan, indikator, ringkasan, kemiripan, referensi AI, replay, linimasa.
6. Nilai + feedback, ekspor CSV.

### Alur demo
Admin siapkan kelas/mapel/akun → guru terbitkan tugas → AI buat referensi → siswa kerjakan (satu mengetik, satu menempel) → submit → guru buka Monitoring → Tinjau → Replay+Ringkasan → nilai.

---

## 12. Model Status

**Status siswa pada tugas:** Belum Mulai → Sedang Dikerjakan → Sudah Submit → Sudah Dinilai. Tidak ada "returned". Setelah submit jawaban terkunci. Satu `Submission` per (assignment, student). **[Usulan]**

**Status tugas:** `draft` → `published` → `closed`. **[Terbuka]:** apakah bisa edit setelah terbit? (saran: kunci soal setelah ada siswa mulai)

**Status akun:** Aktif/Nonaktif. Nonaktif tidak bisa login, data tetap ada. **[Putus]**

---

## 13. Skema Database (v4) — RINGKAS

> **Skema lengkap ada di `docs/Schema_v4.sql`.** Bagian ini hanya ringkasan. Kalau ada konflik antara ringkasan ini dan SQL, **SQL yang berlaku**.

**Prinsip:**
- MySQL 8, InnoDB, `utf8mb4`.
- **Nama tabel PascalCase** (`User`, `ClassSubject`, `ActivityEvent`).
- **Tidak ada soft delete.** Nonaktifkan pakai `is_active`; cegah hapus pakai `ON DELETE RESTRICT`.
- `created_at`/`updated_at` diisi **aplikasi** (tanpa DEFAULT). **Pengecualian:** `ActivityEvent.created_at` dan `AuditLog.created_at` diisi server saat batch diterima.
- Ambang similarity/paste disimpan dalam **persen 0–100**.

**Daftar tabel & relasi utama:**

| Tabel | Fungsi | Catatan |
|---|---|---|
| `User` | Akun login (email, password, role, `is_active`, `must_change_password`) | **Tanpa name**. Profil di tabel terpisah |
| `Admin` | Profil admin (name), 1—1 `User` | Tunggal, di-seed |
| `Teacher` | Profil guru (name), 1—1 `User` | — |
| `Student` | Profil siswa (name), 1—1 `User` | — |
| `Class` | Kelas (name unik). **Tanpa guru pengampu** | — |
| `Subject` | Mapel (name unik) | — |
| `ClassStudent` | Junction kelas-siswa. `UNIQUE(student_id)` | 1 siswa 1 kelas |
| `TeacherSubject` | Junction guru-mapel. `UNIQUE(teacher_id)` + `UNIQUE(teacher_id, subject_id)` untuk FK gabungan | 1 guru 1 mapel |
| `ClassSubject` | Junction kelas-mapel-guru. `UNIQUE(class_id, subject_id)` + FK gabungan `(teacher_id, subject_id)` ke `TeacherSubject` | 1 mapel 1 guru per kelas |
| `Assignment` | Tugas di `class_subject_id`, dibuat `created_by` (Teacher), `due_at`, `time_limit_minutes`, `status`, ambang `similarity_high/medium` & `paste_high/medium`, `ai_reference_enabled`, `published_at` | Ambang default dari Pengaturan Sistem |
| `Question` | Soal per assignment (`order_no` unik per assignment), `type`, `prompt`, `language`, `weight`, `answer_key`, `alt_keywords` | `ON DELETE CASCADE` dari `Assignment` |
| `Submission` | Per (assignment, student) unik. `status`, `consent_at`, `started_at`, `submitted_at`, `total_score`, `general_feedback`, `graded_at`, `graded_by` | Dibuat saat siswa mulai |
| `Answer` | Per (submission, question) unik. `content` (jawaban terakhir), `score`, `feedback`, `auto_graded` | `ON DELETE CASCADE` dari `Submission` |
| `ActivityEvent` | Event log per submission. `answer_id` NULL untuk event sesi. `seq`, `type`, `client_offset_ms`, `payload` (JSON), `created_at` (server) | `UNIQUE(submission_id, seq)` |
| `AnalysisSummary` | Cache ringkasan per answer (`level`, `summary`, `evidence`, `source`=`ai`/`template`) | 1—1 dengan `Answer` |
| `SimilarityResult` | Cache pasangan (`answer_id_a` < `answer_id_b`), `score` (0–1) | Opsional, bisa dihitung saat dibuka |
| `AIReferenceAnswer` | Referensi jawaban AI per (question, model), `provider`, `status`, `error_message`, `content` | `UNIQUE(question_id, model)` |
| `SystemSetting` | Key-value (`key` PK, `value`, `is_secret`, `updated_by`, `updated_at`) | Untuk ambang default, base URL AI, daftar model, API key (terenkripsi) |
| `AuditLog` | Aksi Admin + login (berhasil/gagal). `actor_user_id` (NULL untuk email tak dikenal), `actor_role`, `action`, `target_type`, `target_id`, `detail` (JSON, TANPA konten pengerjaan), `created_at` (server) | — |

**Aturan integritas backend:**
- 1 siswa 1 kelas → `ClassStudent` `UNIQUE(student_id)`.
- 1 guru 1 mapel → `TeacherSubject` `UNIQUE(teacher_id)`.
- 1 mapel 1 guru per kelas → `ClassSubject` `UNIQUE(class_id, subject_id)`.
- `ClassSubject.teacher_id` harus guru yang memang mengajar `subject_id` (dijaga FK gabungan).
- Akun tidak dihapus, hanya `is_active = 0`.
- Kelas yang masih punya siswa/tugas, dan mapel yang masih dipakai, tidak boleh dihapus (RESTRICT).
- `Assignment` juga RESTRICT — tidak bisa dihapus kalau sudah ada `Submission`. Alternatif: status `closed` (tidak tampil di siswa) atau status tambahan `archived` (tidak tampil di guru juga) — **[Terbuka]**.

**Argumen teknis untuk proposal:** satu arsitektur log generik. Menambah jenis soal baru berarti menambah komponen frontend + tipe event, tanpa ubah skema.

---

## 14. Rancangan API (area)

- **Auth:** `POST /auth/login`, `GET /auth/me`, `POST /auth/change-password` (JWT).
- **Admin:** pengguna (CRUD tanpa hapus, nonaktifkan, reset password, impor CSV), kelas + keanggotaan siswa, mapel, penautan kelas-mapel-guru, pengaturan sistem (termasuk uji koneksi AI), Log Audit.
- **Kelas untuk Guru/Siswa:** hanya-baca sesuai peran.
- **Tugas & soal:** CRUD + terbit (oleh guru pada `ClassSubject` yang dia pegang).
- **Submission:** mulai (dengan consent), simpan jawaban, kumpulkan.
- **Event:** unggah batch event per submission (dan per answer).
- **Review guru:** jawaban, metrik, level, linimasa sesi, data replay.
- **Kemiripan:** pasangan di atas ambang, tempelan identik.
- **AI:** buat referensi saat terbit, ambil perbandingan, buat ringkasan proses.
- **Penilaian:** simpan skor+feedback, ekspor CSV.

Endpoint Admin dan endpoint pengerjaan/review **terpisah** secara role. Admin **tidak punya** akses ke submission, answer, event, replay, indikator, nilai.

Jangan membuat skema/API sangat besar sebelum alur disepakati.

---

## 15. Tech Stack dan Deployment

### 15.1 Stack

| Lapisan | Pilihan | Alasan |
|---|---|---|
| Frontend | React (Vite) + Tailwind | Sesuai Figma Make |
| Editor | `textarea` (essay, short), CodeMirror 6 (code, query) | Ringan, mudah tangkap `beforeinput` |
| Backend | Go + Gin | Syarat tugas |
| Database | **MySQL 8** + **GORM** | — |
| Migrasi | **go-migrate** (file migration per tabel, mirip Laravel) | Versioned, `fresh`, `refresh` |
| Auth | JWT + middleware 3 role | — |
| Log/Replay | Batch event via REST, replay di React | Tanpa WebSocket |
| Kemiripan | n-gram + Jaccard/cosine di Go | Tanpa dependensi |
| AI | HTTP client gaya OpenAI, konfigurasi dari env | — |

**Catatan migrasi:** project ini **tidak memakai `AutoMigrate`**. Skema dikelola lewat **file migration** di `migrations/` yang dijalankan `cmd/migrate`.

### 15.2 Hosting

**[Terbuka]:** apakah deployment wajib dari dosen. Kalau tidak wajib, jalankan lokal saat demo.

Pilihan yang dibahas (harga per Oktober 2026, perlu diverifikasi):
- Hosting gratis untuk backend umumnya tidur/kedaluwarsa.
- **Rumahweb VPS** (KVM, Debian/Ubuntu, akses root): paket M 2 GB ~Rp120k/bulan, S 1 GB ~Rp60k.
- Alternatif: IDCloudHost, Biznet Gio, DomaiNesia.
- **Rekomendasi:** 1 VPS 2 GB dengan Docker Compose: Go/Gin + MySQL + (opsional) 9Router + Caddy (HTTPS). Frontend dari VPS yang sama via proxy (hindari CORS). Tambah swap 1–2 GB.

Arsitektur di satu VPS:
```
Internet → Caddy (HTTPS) ─┬→ frontend (file statis React)
                          └→ api (Go/Gin) ─┬→ MySQL
                                           └→ 9router (internal) → AI
```

Semua konfigurasi (DSN, URL API, kunci AI, daftar model) dibaca dari variabel lingkungan sejak awal.

---

## 16. Desain UI (Figma Make)

Desain React+Tailwind, satu `App.tsx` dengan data dummy. Kondisi saat v4:
- **Siswa:** dashboard, Tugas Saya, detail tugas (kartu "Yang dicatat" + consent), workspace (simpan otomatis + toast), konfirmasi kumpulkan, hasil, profil.
- **Guru:** dashboard, kelas, tugas, form buat tugas, monitoring (tabel indikator), Tinjau (tab Jawaban/Replay/Linimasa), kartu Indikator, Ringkasan Proses, Kemiripan, Referensi AI, Penilaian, profil.
- **Login:** pemilih peran demo. Belum ada Admin.
- **Prompt revisi v3:** struktur data baru, login email+password, wajib ganti password, peran Admin (Dashboard, Pengguna, Kelas, Mapel, Pengaturan Sistem, Log Audit), halaman Kelas guru hanya-baca, label mapel + filter di sisi siswa.

Gaya visual: hijau tua `#153b2e`, hijau `#176b4a`, font Manrope + DM Sans, sidebar putih, kartu bergaris tipis, badge. Warna level: Rendah hijau, Sedang amber, Tinggi merah muda lembut.

Data demo fiktif: tugas "Kuis Tertulis 1: Algoritma dan Basis Data", 4 soal (essay array vs linked list; kode Python jumlah bilangan genap; query SQL rata-rata nilai; jawaban singkat kompleksitas pencarian biner, kunci O(log n)). Andi Pratama (Kelas A), Dr. Budi Santoso (Pemrograman Dasar), Siti Rahmawati (Basis Data), Kelas A & B.

---

## 17. Keamanan, Privasi, Integritas

- Otorisasi backend di setiap resource. Siswa tidak akses submission orang lain. Admin tidak akses data pengerjaan.
- Validasi input, penanganan data rusak.
- Password di-hash. Rahasia (JWT secret, kunci API, password DB, password Admin awal) via env, **tidak** di-commit.
- Password awal tampil sekali, wajib ganti saat login pertama. Reset hanya oleh Admin.
- Akun dinonaktifkan, bukan dihapus — riwayat dan nilai utuh.
- Log Audit mencatat aksi admin dan login, **bukan** konten pengerjaan.
- Siswa diberi tahu sebelum mulai dan saat event tercatat. Tidak ada pengawasan tersembunyi.
- Data ke AI: teks soal (referensi) dan metrik (ringkasan). **Tidak ada** teks jawaban siswa.
- Dokumentasikan penyederhanaan keamanan untuk demo, jangan menyiratkan keamanan produksi.
- Jangan klaim aplikasi membuktikan keaslian atau mendeteksi AI.

---

## 18. Kriteria Penerimaan (Demo Inti)

1. Admin login, buat mapel, kelas, akun guru & siswa, masukkan siswa ke kelas, tautkan mapel+guru ke kelas.
2. Sistem tolak: siswa di 2 kelas, guru dengan 2 mapel, 2 guru untuk mapel sama di 1 kelas.
3. User baru wajib ganti password saat login pertama.
4. Guru login, lihat kelas (hanya-baca), buat + terbitkan tugas untuk 1 kelas dengan soal 4 kategori.
5. Siswa login, lihat tugas kelasnya, setujui pencatatan, kerjakan.
6. Jawaban simpan otomatis, siswa dapat notifikasi saat tempel/pindah tab.
7. Siswa kumpulkan. Guru lihat jawaban, highlight tempelan, metrik, level.
8. Guru memutar replay + linimasa sesi.
9. Guru lihat kemiripan antar siswa dengan ambang benar (90%/80%).
10. Guru lihat perbandingan referensi AI + ringkasan (fallback kalau AI mati).
11. Guru nilai + feedback. Siswa lihat.
12. Siswa tidak bisa akses submission orang lain. Guru tidak bisa akses tugas di kelas bukan miliknya.
13. **Admin tidak bisa akses jawaban, log, replay, indikator, atau nilai lewat API.**
14. Aplikasi tampilkan pesan jelas saat simpan/submit gagal.
15. (P1) Admin lihat Log Audit + bisa uji koneksi AI dari Pengaturan Sistem.

---

## 19. Persyaratan Proposal

- **Struktur:** Pendahuluan (latar belakang + SDG terkait pendidikan, tujuan, target pengguna, fitur & teknologi), Perancangan (wireframe, diagram arsitektur berupa DFD/UML, rancangan database), Rencana Kegiatan (pembagian tugas, jadwal), daftar isi/tabel/gambar.
- **Format:** Calibri 12, spasi 1,5. Margin atas/bawah/kanan 2,5 cm, kiri 3 cm. Referensi `(Erlangga, 2018)` atau `(Erlangga et al, 2018)`. Caption "Tabel 1.1", "Gambar 1.1".
- **Pengumpulan:** PDF `Nama_Kelas.pdf` ke Google Drive. Cek Turnitin.
- **Sampul:** judul, nama+NIM anggota, Prodi Pendidikan Ilmu Komputer, FPMIPA UPI, tahun 2026.
- **Saran penyajian:** SDG 4 (pendidikan berkualitas) + integritas akademik. Tulis fitur sebagai "ringkasan proses pengerjaan berbasis AI dan indikator kemungkinan salin-tempel", **bukan** "deteksi AI". Cantumkan keterbatasan jujur (lihat §8.2, §9, §10.2). Daftar pengembangan lanjutan menambah nilai.
- **Dampak v4:** diagram (DFD/UML) harus gambarkan 3 aktor. Use case Admin: kelola pengguna, kelas, mapel, pengaturan, audit. ERD pakai §13 v4 dan `docs/Schema_v4.sql`.

---
