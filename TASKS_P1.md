# Rencana Tugas P1 — LearnTrace

> **Target:** melengkapi fitur P1 dari `project_brief.md` (v4) §7 yang belum dikerjakan — kemiripan antar siswa, ringkasan proses (AI + fallback), referensi jawaban AI, Pengaturan Sistem (Admin), Log Audit (Admin), dan impor CSV.
> **Melanjutkan `TASKS_P0_2MINGGU.md`.** Nomor task lanjut terus: backend mulai dari **BE-19**, frontend mulai dari **FE-17**.
> **Aturan umum** (bentuk respons API, tanda login, kode kesalahan umum, kamus dasar) memakai §0–§3 `TASKS_P0_2MINGGU.md`. Dokumen ini tidak mengulangnya, hanya menambah yang khas P1.
> **Jadwal:** **tidak memakai daftar hari.** Pengerjaan senggang. Urutan dikunci lewat kolom **Bisa dimulai setelah** di setiap task.
> **Catatan penting:** di brief §7, replay/linimasa dan beberapa fitur lain semula ditulis sebagai P1. Rencana P0 sudah memasukkan replay, linimasa, metrik, penilaian otomatis jawaban singkat, dan ekspor CSV ke P0. Jadi P1 di dokumen ini **adalah sisa yang benar-benar belum dikerjakan**, bukan daftar §7 brief apa adanya.
> Kalau ada teks yang bertentangan dengan `project_brief.md`, brief yang berlaku.

---

## 0. Cara memakai dokumen ini

- Satu task = satu hasil yang bisa dilihat atau dicoba. Bukan satu baris pekerjaan kecil.
- ID task: `BE-19` sampai `BE-24` untuk backend, `FE-17` sampai `FE-21` untuk frontend.
- Setiap task berisi: **Tujuan sederhana**, **Alamat API** (yang dibuat oleh backend / yang dipakai oleh frontend), **Yang dikerjakan**, **Kemungkinan jawaban gagal**, **Yang harus diperhatikan**, **Cara memastikan selesai**.
- Kolom **Dikerjakan oleh** memakai slot yang sama dengan P0 (`Backend 1`, `Backend 2`, `Frontend 1`, `Frontend 2`, `Frontend 3`). Ganti dengan nama asli sebelum dibagikan.
- **Bisa dimulai setelah** menunjukkan task yang harus rampung lebih dulu. Task lain boleh dikerjakan paralel.

### Istilah baru di P1 (istilah dasar tetap memakai kamus P0)

| Istilah | Arti singkat |
|---|---|
| **Gateway AI** | Satu "pintu" di backend untuk menghubungi penyedia AI. Semua fitur AI lewat pintu ini, jadi mengganti penyedia hanya tinggal ganti alamat + kunci di Pengaturan Sistem, tanpa mengubah kode. |
| **OpenAI-compatible** | Bentuk permintaan yang dipakai banyak penyedia AI (termasuk OpenRouter): kirim teks ke `/v1/chat/completions`, terima balasan berisi teks. |
| **Model AI** | "Otak" yang dipilih untuk menjawab, mis. `openai/gpt-4o-mini:free`. Tanda `:free` berarti gratis di OpenRouter. |
| **Prompt** | Tulisan perintah yang dikirim ke AI, mis. "Ringkas pola pengerjaan berikut tanpa menuduh." |
| **n-gram (shingle)** | Potongan kata yang diambil berurutan, mis. 3 kata berturut-turut. Dua teks yang punya banyak potongan sama dianggap mirip. |
| **Jaccard** | Cara menghitung kemiripan 0–1: (potongan yang sama) dibagi (seluruh potongan gabungan). 1 = sama persis, 0 = tidak ada yang sama. |
| **Cache** | Hasil perhitungan disimpan dulu supaya tidak dihitung ulang setiap kali dibuka. |
| **Multipart** | Cara mengunggah berkas (mis. CSV) lewat permintaan API. |
| **Audit / jejak** | Catatan otomatis "siapa melakukan apa, kapan", untuk dibaca Admin. |
| **Tersamar (masked)** | Data rahasia ditampilkan sebagian saja, mis. `sk-…f4c2`. |
| **Fallback** | Cadangan yang jalan bila utamanya gagal. Di P1: kalau AI mati, ringkasan tetap ada sebagai "Ringkasan templat". |
| **Anonim** | Dikirim tanpa nama siswa. |

### Aturan "selesai" untuk semua task

**Backend:**
- Alamat API bisa dicoba lewat Bruno (folder yang sesuai).
- Test inti lulus: `go test ./...`.
- Tidak ada data rahasia (API key, password) yang ikut dikembalikan dalam jawaban API atau log server.
- Kesalahan diuji, bukan hanya jalur sukses.

**Frontend:**
- Halaman memakai data dari API, bukan dari `frontend/src/app/data.ts`.
- Ada keadaan **sedang memuat**, **tidak ada data**, dan **gagal memuat, coba lagi**.
- `npm run build` dan `npm run lint` lulus.

**Bersama:**
- Yang boleh dikirim ke AI di P1: **teks soal** (untuk referensi jawaban) dan **metrik** (untuk ringkasan proses). Teks jawaban siswa **tidak** dikirim ke AI di P1. (P2 berbeda — lihat `TASKS_P2.md`.)
- Semua teks hasil AI harus bahasa netral: boleh "indikator", "pola ini konsisten dengan…"; dilarang "menipu", "curang", "terbukti".
- Perubahan bentuk API wajib dicatat di dokumen ini.

---

## 1. Kondisi awal — jangan dikerjakan ulang

P1 dimulai dengan asumsi **seluruh P0 sudah rampung** (lihat `TASKS_P0_2MINGGU.md`, terutama test alur di daftar §9-nya). Yang artinya:

| Bagian | Sudah ada |
|---|---|
| Aturan database | Semua constraint unik gabungan + FK gabungan `ClassSubject(teacher_id, subject_id)` (BE-01) |
| Admin | CRUD akun, kelas + keanggotaan, mapel + penautan, dashboard (BE-02..BE-06) |
| Login | `POST /auth/login`, `GET /auth/me`, `POST /auth/change-password`, wajib ganti password pertama, akun nonaktif ditolak di setiap permintaan (BE-05) |
| Guru | Dashboard, kelas hanya-baca, tugas CRUD + terbit/tutup (BE-07..BE-09) |
| Siswa | Daftar/detail tugas, mulai + consent, workspace + autosave jawaban, kumpulkan + nilai otomatis jawaban singkat, hasil (BE-10..BE-13) |
| Aktivitas | Endpoint batch event dengan `seq` + `client_offset_ms` (BE-14) |
| Monitoring | Metrik & level dihitung backend (BE-15), replay + timeline (BE-16), endpoint penilaian (BE-17), ekspor CSV + seeder demo + test alur inti (BE-18) |
| Frontend | Semua halaman terhubung API: admin, guru, siswa, workspace nyata, pencatat aktivitas + CodeMirror, Monitoring + CSV, Tinjau (jawaban/replay/linimasa/penilaian) — tab Kemiripan & Referensi AI **sengaja disembunyikan** di P0 dan dibuka kembali di P1 |
| Mesin penilaian otomatis | `internal/grading` (jawaban singkat) sudah dipakai BE-13 |

> **Peringatan:** kalau saat memulai P1 masih ada butir P0 yang belum tuntas (mis. pencatat aktivitas atau autosave masih simulasi), **tuntaskan P0 dulu**. Fitur P1 (kemiripan, ringkasan, referensi) semuanya menumpuk di atas data pengerjaan yang asli.

---

## 2. Batas scope

### 2.1 Masuk P1

1. **Kemiripan antar siswa** (n-gram + Jaccard) dan **pencocokan teks tempelan identik**.
2. **Ringkasan proses** — narasi AI dari metrik + fallback templat.
3. **Pembanding jawaban referensi AI** — 5 model menjawab soal saat tugas terbit.
4. **Pengaturan Sistem (Admin)** — koneksi AI (base URL, API key, 5 model, uji koneksi) + ambang default (kemiripan & tempel).
5. **Log Audit (Admin)** — catatan otomatis aksi Admin + login (berhasil/gagal).
6. **Impor CSV akun & keanggotaan** (Admin).

### 2.2 Di luar P1

- **Fitur P2 yang di-ACC** (saran nilai/feedback AI, penjelas kode, ringkasan miskonsepsi) → berada di `TASKS_P2.md` dan **hanya boleh dimulai setelah seluruh P1 rampung**.
- **Ditolak dan tidak dikerjakan** (putusan pemilik project, tidak perlu diusulkan lagi): bank soal, pengacakan soal, timer lanjutan.
- CI, Docker, deployment, dan hosting VPS.
- Test end-to-end otomatis di browser.
- Fitur guru mengubah ambang per tugas (ambang per tugas tetap diambil dari Pengaturan Sistem saat tugas dibuat; perubahan ambang manual per tugas bisa dibahas belakangan).
- Landing page, analytics kelas, dan semua isi §5.2 brief ("di luar scope").

### 2.3 Keputusan yang sudah di-putus

| Hal | Keputusan |
|---|---|
| Penyedia AI | **Mulai dengan OpenRouter.** Kode backend tetap OpenAI-compatible dan membaca `base_url` + `api_key` + daftar model dari Pengaturan Sistem, jadi ganti penyedia cukup ubah setting. [Putus] |
| Biaya AI | Pilih model bertanda `:free` dulu; referensi AI dibuat **per soal** (5 panggilan), bukan per siswa. |
| Data yang boleh ke AI (P1) | Teks soal (referensi) dan metrik (ringkasan). **Teks jawaban siswa tidak dikirim di P1.** [Putus] |
| Aplikasi tanpa AI | Semua fitur AI harus tetap membuat aplikasi berjalan: ada fallback templat atau pesan jelas. Tidak ada fitur P1 yang sampai mati karena AI tidak dikonfigurasi. [Putus] |
| Cakupan kemiripan | Hanya **antar jawaban siswa dalam tugas yang sama**, per soal. Tidak ada cek ke sumber luar. [Putus — brief §9] |
| Pencocokan tempel identik | Dua siswa menempel (paste / drag-drop) teks yang sama (setelah normalisasi, minimal 30 karakter) = indikator lebih kuat. [Putus — brief §9] |
| Soal yang dikecualikan | **Jawaban singkat (`short`)**: tidak dihitung kemiripannya, tidak dibuatkan referensi AI. [Putus — brief §5.1] |
| Ambang kemiripan tulisan | Nilai default yang ditampilkan: ≥ 90% = tinggi, 80–89% = sedang, di bawah 80% tidak ditandai (brief §8.4). Nilainya bisa diatur Admin di Pengaturan Sistem. [Putus] |
| Ambang untuk tugas | Diambil dari Pengaturan Sistem pada saat tugas dibuat; guru **tidak mengubahnya per tugas** di P1. [Putus] |
| Ringkasan proses | Hanya dibuat saat guru menekan tombol; disimpan (cache) di `AnalysisSummary`; level keseluruhan selalu ditentukan kode backend — kalau narasi AI menyebut level lain, yang dipakai level kode. [Putus — brief §10.1] |
| Label sumber ringkasan | Ringkasan dari AI diberi source `ai`; fallback diberi source `template` dan ditulis "Ringkasan templat" di layar. [Putus] |
| Log Audit | Mencatat aksi Admin + login (berhasil/gagal). **Tidak** menyimpan isi pengerjaan siswa. [Putus — brief §13] |
| Impor CSV | Baris yang gagal tidak menghentikan baris lain; setiap baris gagal diberi alasan. [Putus] |
| Nomor task | Melanjutkan P0 (BE-19.., FE-17..) supaya tidak bentrok. [Putus] |

---

## 3. Slot, urutan, dan pengaman

### 3.1 Slot penanggung jawab

| Slot | Fokus utama di P1 |
|---|---|
| **Backend 1** | Gateway AI + Pengaturan Sistem (BE-19), kemiripan antar siswa (BE-22), ringkasan proses (BE-23) |
| **Backend 2** | Log Audit (BE-20), impor CSV (BE-21), referensi jawaban AI saat terbit (BE-24) |
| **Frontend 1** | Halaman Log Audit (FE-18), halaman Impor CSV (FE-19) — semua di sisi Admin |
| **Frontend 2** | Kemiripan di Monitoring + Tinjau (FE-20), Ringkasan + Referensi AI di Tinjau (FE-21) |
| **Frontend 3** | Halaman Pengaturan Sistem (FE-17), membantu integrasi di Tinjau (FE-21) |

### 3.2 Urutan yang dianjurkan

| Tahap | Task | Karena |
|---|---|---|
| 1 | **BE-19** | Fondasi: tanpa Pengaturan Sistem + gateway, BE-23 dan BE-24 tidak punya kunci untuk memanggil AI |
| 1 (paralel) | **BE-20, BE-21, BE-22** | Tidak butuh AI sama sekali — audit, impor CSV, dan kemiripan murni pekerjaan database/perhitungan |
| 2 | **BE-23, BE-24** | Memakai gateway hasil BE-19 |
| 3 (menyusul backend) | **FE-17** (satu-satunya frontend yang menunggu BE-19) | — |
| 3 (paralel) | **FE-18, FE-19, FE-20** | FE boleh memakai data contoh berbentuk sama sambil menunggu, lalu disambung begitu API-nya ada |
| 4 | **FE-21** | Menunggu BE-23 + BE-24 + FE-16 rampung |

Catatan: aturan P0 tetap berlaku — frontend boleh memakai data contoh sementara yang bentuknya sama dengan kontrak API, lalu data contohnya wajib dibuang saat task selesai.

### 3.3 Daftar potong bila waktu mepet

Potong dengan urutan ini (dari atas):

1. **Perbandingan kemiripan jawaban vs referensi AI** (bagian opsional BE-24) — cukup tampilkan referensi berdampingan.
2. **Highlight `matched_parts` di Tinjau** (FE-20) — cukup daftar pasangan di Monitoring.
3. **Pencocokan tempel identik** (BE-22) — cukup kemiripan n-gram antar siswa.
4. **Enkripsi API key tersimpan** (BE-19) — simpan apa adanya, **tetapi** tidak boleh pernah dikembalikan utuh oleh API mana pun.
5. **Regenerasi referensi per soal** (opsional BE-24).
6. **Impor CSV keanggotaan kelas** (BE-21 nomor 2) — impor akun saja.

Keputusan potong diambil dan dicatat di dokumen ini oleh Backend 1 dan Frontend 1.

---

## 4. Task backend

### BE-19 — Gateway AI dan Pengaturan Sistem

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** seluruh P0 rampung (sampai BE-18)

**Tujuan sederhana:** Admin punya satu halaman untuk mengatur koneksi AI dan ambang default, dan backend punya satu pintu (`aigateway`) yang dipakai semua fitur AI berikutnya. Ini fondasi, jadi dikerjakan pertama.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/settings` | Admin | Tidak ada | `ai_base_url`, `ai_api_key_set` (bool), `ai_api_key_masked`, `ai_models[]` (tepat 5), `similarity_high`, `similarity_medium`, `paste_high`, `paste_medium`, `updated_at`, `updated_by_name` |
| 2 | PUT | `/api/v1/admin/settings` | Admin | `ai_base_url`, `ai_api_key` (opsional; kosong = tidak diubah), `ai_models[]`, `similarity_high`, `similarity_medium`, `paste_high`, `paste_medium` | Data pengaturan terbaru (API key tetap tersamar) |
| 3 | POST | `/api/v1/admin/settings/test-connection` | Admin | Tidak ada | `ok` (bool), `latency_ms`, `message` |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `VALIDATION_ERROR` | Ada isian yang kosong atau formatnya salah |
| `URL_INVALID` | Base URL bukan alamat http/https yang sah |
| `MODEL_LIST_INVALID` | Daftar model bukan tepat 5, kosong, atau ada yang dobel |
| `SIMILARITY_RANGE_INVALID` | Ambang kemiripan di luar 0–100 atau `high` tidak lebih besar dari `medium` |
| `PASTE_RANGE_INVALID` | Ambang tempel di luar 0–100 atau `high` tidak lebih besar dari `medium` |
| `AI_NOT_CONFIGURED` | Uji koneksi ditekan padahal base URL / key / model belum lengkap |
| `AI_CONNECT_FAILED` | Server AI tidak bisa dihubungi |
| `AI_AUTH_FAILED` | API key ditolak penyedia |
| `AI_TIMEOUT` | Penyedia tidak menjawab dalam batas waktu |

**Yang dikerjakan:**

1. Buat `internal/pkg/aigateway`: klien HTTP gaya OpenAI-compatible. Fungsi utama: `Chat(model, system, user) (string, error)` yang mengirim ke `{base_url}/chat/completions`. Timeout per panggilan 60 detik (bisa diatur; uji koneksi memakai timeout lebih pendek).
2. `aigateway` membaca `base_url`, `api_key`, dan daftar model dari `SystemSetting` (tabel sudah ada). Kalau belum lengkap, semua fungsi membalas error `AI_NOT_CONFIGURED` — bukan panic.
3. API key disimpan **terenkripsi** (kunci enkripsi dari env, tambah `APP_ENCRYPTION_KEY` di `.env.example`). Enkripsi kalau ingin dipotong (lihat §3.3 no. 4) boleh jadi plaintext, tetapi aturan "tidak pernah dikembalikan utuh" tidak boleh dilepas.
4. GET settings selalu membalas `ai_api_key_set = true/false` dan `ai_api_key_masked` (mis. `sk-…f4c2`), **tidak pernah** kunci asli.
5. Validasi sesuai daftar gagal di atas. Nilai default bila belum pernah diatur: `similarity_high=90`, `similarity_medium=80`, `paste_high=70`, `paste_medium=30` (sesuai brief §8.4).
6. Uji koneksi: kirim pesan kecil ("Balas satu kata: siap") ke model pertama dengan key itu, ukur waktu. Panggilan kecil, murah.
7. Cache isi settings di memori ± 60 detik supaya tidak membaca tabel tiap kali memanggil AI. Cache dibuang saat Admin menyimpan ulang.
8. `aigateway` akan dipakai BE-23 (ringkasan), BE-24 (referensi), dan seluruh P2 — rancang fungsinya sederhana: masuk prompt, keluar teks.

**Yang harus diperhatikan:**
- API key jangan pernah ditulis ke log server atau pesan error.
- Mengganti penyedia (OpenRouter → lain) = mengubah base URL + key + model di Pengaturan Sistem. **Tidak boleh ada penyedia yang dihardcode di kode.**
- Uji pakai server tiruan (mock `net/http` lokal) supaya `go test ./...` tidak butuh internet.
- Semua alamat hanya boleh dibuka Admin.

**Cara memastikan selesai:**
- Admin menyimpan koneksi, uji koneksi sukses bila key benar, dan pesan gagalnya jelas bila key salah / internet mati.
- `ai_api_key` tidak pernah muncul utuh di jawaban API mana pun.
- Ambang yang disimpan dipakai tugas baru (uji bersama BE-08 yang sudah ada).
- `go test ./...` lulus.

---

### BE-20 — Log Audit

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** seluruh P0 rampung (BE-18)

**Tujuan sederhana:** Setiap aksi Admin dan setiap percobaan login (berhasil/gagal) terekam otomatis, dan Admin bisa membacanya di halaman Log Audit dengan filter.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/audit-logs` | Admin | Parameter opsional: `action`, `actor_role`, `actor_email`, `target_type`, `date_from`, `date_to`, `search`, `page`, `limit` | `data.items[]` berisi `id`, `at`, `actor_user_id` (boleh `null`), `actor_email`, `actor_role`, `action`, `target_type`, `target_id`, `detail` (JSON); ditambah `data.total`, `data.page`, `data.limit` |

**Daftar aksi yang wajib terekam (nilai `action`):**

| Aksi | Kapan |
|---|---|
| `LOGIN_SUCCESS` / `LOGIN_FAILED` | Setiap percobaan login. Login gagal memakai `actor_user_id = null` + email dari isi form |
| `PASSWORD_CHANGED` | Siswa/guru/admin mengganti password-nya sendiri |
| `USER_CREATED`, `USER_UPDATED`, `USER_STATUS_CHANGED`, `USER_PASSWORD_RESET`, `USER_SUBJECT_CHANGED` | Aksi Admin di halaman Pengguna |
| `CLASS_CREATED`, `CLASS_UPDATED`, `CLASS_DELETED`, `STUDENT_ADDED`, `STUDENT_REMOVED` | Aksi Admin di halaman Kelas |
| `SUBJECT_CREATED`, `SUBJECT_UPDATED`, `SUBJECT_DELETED` | Aksi Admin di halaman Mapel |
| `LINK_CREATED`, `LINK_REMOVED` | Tautan mapel-guru ke kelas |
| `USERS_IMPORTED`, `MEMBERSHIP_IMPORTED` | Impor CSV (BE-21) |
| `SETTINGS_UPDATED`, `CONNECTION_TESTED` | Halaman Pengaturan Sistem (BE-19) |

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `VALIDATION_ERROR` | Parameter filter tidak sah (mis. format tanggal salah) |

**Yang dikerjakan:**
1. Fungsi penulis audit (`AuditWriter`) dipanggil dari setiap handler/service aksi di daftar atas. Aksi utama berhasil = catat; percobaan login gagal = catat.
2. `detail` berupa JSON kecil berisi keterangan proses, mis. `{"email":"andi@x.y"}` untuk `LOGIN_FAILED`. **Dilarang** menaruh password, hash password, isi jawaban siswa, atau log aktivitas ke `detail`.
3. `created_at` diisi server, `actor_user_id` boleh `null` (login gagal dengan email tak dikenal).
4. Kegagalan menulis audit **tidak boleh menggagalkan** aksi utamanya; cukup dicatat di log server.
5. Filter + paginasi memakai pola P0 (§3.8 P0: `items`, `page`, `limit`, `total`).

**Yang harus diperhatikan:**
- Audit hanya untuk aksi Admin + login. Aksi Guru/Siswa (mengerjakan, menilai, dll.) tidak masuk di sini — mereka sudah tercatat di tabel masing-masing.
- Halaman Log Admin tidak boleh terlihat oleh Guru/Siswa (endpoint memakai grup `admin` yang sudah ada).
- Baris audit tidak boleh bisa diedit/dihapus lewat API.

**Cara memastikan selesai:**
- Admin membuat pengguna → muncul `USER_CREATED` dengan nama target.
- Login salah 2 kali → 2 baris `LOGIN_FAILED` dengan email pengirim.
- Filter `action`, rentang tanggal, dan pencarian email bekerja bersama paginasi.
- `go test ./...` lulus, termasuk test "aksi berhasil tapi penulis audit error → aksi tetap sukses".

---

### BE-21 — Impor CSV akun dan keanggotaan

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-02 rampung (P0). Idealnya BE-20 sudah ada dulu supaya impor ikut tercatat di audit, tapi boleh paralel (audit menyusul).

**Tujuan sederhana:** Admin mengunggah satu berkas CSV untuk membuat banyak akun sekaligus, atau memasukkan banyak siswa ke satu kelas, lalu melihat laporan baris mana yang gagal dan kenapa.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/admin/users/import` | Admin | Multipart berkas CSV; header kolom: `name,email,role,class,subject` | `created_count`, `failed_rows[]` (`row`, `email`, `reason`), `temporary_passwords[]` (`name`, `email`, `temporary_password`) |
| 2 | POST | `/api/v1/admin/classes/:id/students/import` | Admin | Multipart berkas CSV; kolom `email` (satu email per baris, siswa yang sudah dibuat) | `added_count`, `failed_rows[]` (`row`, `email`, `reason`) |

**Aturan berkas CSV:**
- UTF-8, pemisah koma, boleh ada tanda kutip dan `\r\n` (biasanya hasil simpanan Excel). Awas tanda BOM di baris pertama; tolak dengan jelas bila header tidak terbaca.
- Semua baris diproses; baris gagal **tidak** menghentikan baris lain.
- Aturan validasinya identik dengan membuat manual (BE-02): siswa wajib satu kelas, guru wajib satu mapel.
- Akun hasil impor langsung `is_active = true`, `must_change_password = true` (diganti saat login pertama).
- Dalam satu berkas, email yang dobel diperlakukan seperti email terpakai (baris kedua gagal), tidak boleh membuat dua akun satu email.

**Kemungkinan jawaban gagal (tingkat berkas):**

| Kode | Arti |
|---|---|
| `FILE_MISSING` | Berkas tidak ikut terunggah |
| `EMPTY_FILE` | Berkas kosong / hanya header |
| `HEADER_INVALID` | Header kolom tidak cocok |
| `ROWS_TOO_MANY` | Lebih dari 500 baris data |

**Alasan per baris (nilai `reason`):** `ROW_NAME_EMPTY`, `ROW_EMAIL_INVALID`, `ROW_EMAIL_ALREADY_USED`, `ROW_ROLE_INVALID` (bukan `teacher`/`student`), `ROW_CLASS_NOT_FOUND`, `ROW_SUBJECT_NOT_FOUND`, `ROW_STUDENT_ALREADY_HAS_CLASS` (siswa sudah punya kelas — diarahkan ke fitur "pindahkan" manual).

**Yang harus diperhatikan:**
- Form admin manual (POST `/admin/users` dan POST `/admin/classes/:id/students`) **tidak berubah**. Impor hanya pintas massal.
- `temporary_passwords` cukup dikirim sebagai JSON; yang menyusun unduhan CSV-nya adalah frontend, bukan server.
- Semua keberhasilan/gagal impor dicatat ke audit: satu baris `USERS_IMPORTED` / `MEMBERSHIP_IMPORTED` dengan `detail = {"created": N, "failed": N}`.
- Batasi ukuran berkas (mis. 2 MB) dan baris (500) supaya tidak dipakai menekan server.

**Cara memastikan selesai:**
- CSV 10 baris (1 email ganda, 1 mapel yang tidak ada): 8 akun dibuat, 2 gagal dengan alasan jelas di `failed_rows`.
- Akun hasil impor bisa login, lalu wajib ganti password.
- Impor siswa ke kelas: siswa hanya muncul di satu kelas; email yang tidak dikenal masuk `failed_rows` dengan alasan `ROW_STUDENT_NOT_FOUND` (tambahkan kode ini bila dipakai).
- `go test ./...` lulus, termasuk parsing CSV dengan kutip/koma di dalam teks nama.

---

### BE-22 — Kemiripan antar siswa dan pencocokan tempelan identik

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** seluruh P0 rampung (butuh BE-14 event + BE-15 metrik sebagai pembanding alur). **Tidak butuh gateway AI.**

**Tujuan sederhana:** Guru melihat daftar pasangan jawaban siswa yang persamaannya di atas ambang pada satu tugas, termasuk flag "tempelan identik", lengkap dengan potongan teks yang sama untuk disorot. Semua ini dihitung backend (mesin n-gram + Jaccard), bukan frontend.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/similarities` | Guru | Parameter opsional: `question_id`, `page`, `limit` | `data.items[]` per pasangan: `result_id`, `question_id`, `question_prompt`, `student_a {id, name}`, `student_b {id, name}`, `answer_id_a`, `answer_id_b`, `score` (0–1), `level` (`sedang`/`tinggi`), `paste_identical` (bool), `matched_parts[]` (frasa sama untuk disorot); ditambah `data.total/page/limit` |

**Isi `matched_parts[]`:** daftar frasa yang muncul sama di kedua jawaban, mis. `{"text": "delete node dari linked list"}`. Batasnya: minimal 6 kata berurutan sama. Kalau tidak ada frasa sepanjang itu (skor tinggi berasal dari banyak n-gram kecil), kirim daftar kosong.

**Cara hitung (tulis di kode supaya bisa diuji):**
1. Normalisasi teks: huruf kecil, spasi ganda dirapikan, tanda baca dibuang.
2. Potong jadi shingle 3 kata (jawaban dengan kurang dari 3 kata → pakai 1 kata per potongan).
3. Skor = Jaccard (potongan sama ÷ seluruh potongan gabungan), rentang 0–1.
4. Pasangan dibandingkan per soal dalam tugas yang sama. Dikecualikan: soal `short`, jawaban kosong, jawaban kurang dari 10 karakter. Akun siswa yang dinonaktifkan tetap dipasangkan dan dihitung.
5. Pencocokan tempel: kumpulkan payload event `paste` + `drop` milik semua submission tugas itu; normalisasi teksnya; dua submission punya tempel identik (sama persis setelah normalisasi) dengan panjang ≥ 30 karakter → pasangan kedua jawaban diberi `paste_identical = true` (dan ikut masuk daftar hasil meski skor Jaccard di bawah ambang).
6. Hasil pasangan disimpan (cache) ke tabel `SimilarityResult` (`answer_id_a < answer_id_b` unik). Pembukaan kedua memakai cache, jadi tidak menghitung ulang; cache diperbarui hanya kalau salah satu jawaban berubah (`updated_at` lebih baru).

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `FORBIDDEN` | Tugas bukan milik guru ini |
| `VALIDATION_ERROR` | Parameter tidak sah |

**Yang harus diperhatikan:**
- Semua penghitungan di backend. Frontend hanya menggambar. Kalau frontend masih punya penghitung kemiripan lama di `app/levels.ts`, itu dibuang di FE-20.
- Level pakai ambang tugas (`similarity_high/medium` yang terisi saat tugas dibuat dari Pengaturan Sistem). Skor Jaccard dan `paste_identical` itu dua indikator berbeda; keduanya tampil terpisah, jangan digabung jadi satu angka.
- Kode sederhana wajar mirip. Catat keterbatasannya (rename variabel, parafrase tidak tertangkap) di UI — jangan berlebihan klaim "terbukti".
- Kinerja: 30 siswa → 435 pasangan per soal. Batasi: hitung hanya soal yang diminta (atau semua saat halaman dibuka pertama, lalu cache). Kalau berat, proses dalam goroutine dan tampilkan yang sudah jadi.
- Rute hanya boleh diakses `teacher` — siswa dan admin dilarang.

**Cara memastikan selesai:**
- Dua jawaban identik → skor 1.00; dua jawaban tak bertalian → skor mendekati 0.
- Menyisipkan kata lain di antara kalimat menurunkan skor (n-gram bekerja).
- Tempel identik 40 karakter di jawaban yang isinya berbeda → tetap muncul sebagai pasangan `paste_identical`.
- Buka daftar dua kali berurutan → pemanggilan kedua cepat (kena cache).
- Soal `short` tidak pernah menerima pasangan.
- Guru lain membuka tugas ini → 403.
- `go test ./...` lulus, termasuk unit test mesin kemiripan (kasus identik / berbeda / mirip sebagian).

---

### BE-23 — Ringkasan proses (narasi AI + fallback templat)

**Dikerjakan oleh:** Backend 1
**Bisa dimulai setelah:** BE-19 (gateway) dan BE-15 (metrik) rampung

**Tujuan sederhana:** Guru menekan "Buat Ringkasan" pada satu jawaban, backend memakai metrik dari `ActivityEvent` untuk menyusun narasi proses pengerjaan. Kalau AI hidup, narasi ditulis AI dari **metrik saja**; kalau AI mati, narasi disusun templat — keduanya tampil lebih jelas daripada hanya angka.

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/answers/:answerId/summary` | Guru | Tidak ada | `answer_id`, `level`, `summary`, `evidence[]` (`label`, `type`, `seq`, `offset_ms`), `source` (`ai`/`template`), `created_at` |
| 2 | GET | `/api/v1/teacher/answers/:answerId/summary` | Guru | Tidak ada | Ringkasan yang sudah tersimpan, atau `data = null` kalau belum pernah dibuat |

**Yang dikerjakan:**
1. Hitung ulang metrik + level + alasan level dari `ActivityEvent` (pakai ulang mesin hitung BE-15 — jangan buat mesin hitung kedua).
2. Susun prompt untuk AI. Isi permintaannya **hanya metrik**: `paste_ratio`, `paste_count`, `paste_chars`, `typing_cpm`, `delete_ratio`, `long_pauses`, `tab_leaves`, `tab_hidden_seconds`, `tab_leave_before_paste`, `level`, `level_reason`. **Teks jawaban siswa tidak dikirim.** Teks prompt wajib berisi larangan: bahasa Indonesia, tidak menuduh, tanpa kata "curang/plagiat/menipu", gunakan "pola ini konsisten dengan…", keluarkan JSON `{"summary": "...", "evidence": [{"label": "...","type":"...","seq":N,"offset_ms":N}], "suggestion": "..."}` — pemilih butir `evidence` diambil dari peristiwa penting (jumlah tempel besar, lonjakan kecepatan, keluar tab sebelum tempel, jeda panjang).
3. Validasi keluaran AI: wajib bisa di-parse JSON; kalau AI melabelkan level lain, **level kode yang dipakai** (AI tidak pernah mengubah indikator). Kalau hasil tidak bisa dibaca → jatuh ke templat.
4. **Fallback templat** (source `template`): kalimat baku yang disusun dari metrik, mis. "Sebagian besar teks masuk lewat tempel (82%). Tercatat 3 tempelan terbesar masing-masing 640, 410, dan 210 karakter." Kalau AI belum dikonfigurasi (`AI_NOT_CONFIGURED`), **langsung templat**, bukan error — guru tetap mendapatkan ringkasan.
5. `evidence[]` berisi penunjuk waktu (`seq` + `offset_ms`) supaya frontend bisa melompat ke titik itu di replay.
6. Simpan ke tabel `AnalysisSummary` (satu ringkasan per `Answer`). Tekan "Buat Ringkasan" lagi → timpa yang lama.
7. Ringkasan hanya untuk pengerjaan berstatus `submitted` atau `graded` (metriknya sudah lengkap dan terkunci).

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ANSWER_NOT_FOUND` | Jawaban tidak ada |
| `FORBIDDEN` | Bukan jawaban milik tugas guru ini |
| `SUBMISSION_NOT_SUBMITTED` | Pengerjaan belum dikumpulkan |
| `AI_TIMEOUT` | Tidak muncul sebagai kegagalan; AI timeout otomatis jatuh ke templat |

**Yang harus diperhatikan:**
- Level selalu dari kode. Kolom `level` yang disimpan = hasil perhitungan backend, bukan klaim AI.
- Jangan mengirim isi jawaban ke AI. Kalau butuh membaca isi jawabannya, itu fitur P2, bukan di sini.
- Prompt disimpan sebagai konstanta di kode (bukan di database) supaya bisa ditinjau saat review PR.
- Guru lain tidak boleh minta ringkasan jawaban tugas yang bukan miliknya.

**Cara memastikan selesai:**
- AI hidup (mock server lokal): narasi tampil, `source = ai`, level tidak berubah walau AI menyebut level berbeda.
- AI mati / tidak dikonfigurasikan: narasi templat tampil, `source = template`, tidak ada 500.
- Evidence memuat `offset_ms` yang benar (cocok dengan data event).
- Ringkasan kedua menimpa yang pertama.
- Siswa tidak bisa memanggil kedua alamat (403).
- `go test ./...` lulus (uji jalur AI, jalur templat, dan kasus keluaran AI tidak valid).

---

### BE-24 — Referensi jawaban AI saat terbit

**Dikerjakan oleh:** Backend 2
**Bisa dimulai setelah:** BE-19 (gateway) rampung; menyentuh alur publish BE-09 (P0) tanpa mengubah bentuk responsnya

**Tujuan sederhana:** Saat tugas diterbitkan, sistem meminta **5 model AI** menjawab tiap soal Essay/Kode/Query. Hasilnya disimpan sebagai bahan pembanding bagi guru (siswa tidak melihat sama sekali).

**Alamat API yang dibuat:**

| No | Jenis | Alamat | Akses | Isi permintaan | Isi jawaban |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/ai-references` | Guru | Parameter opsional: `question_id` | `data.items[]` per soal: `question_id`, `prompt`, `type`, `references[]` (`provider`, `model`, `status` (`success`/`failed`), `error_message`, `content`), `generated_at` |

**Yang dikerjakan:**
1. Saat `POST /teacher/assignments/:id/publish` **berhasil**, dan tugas mempunyai `ai_reference_enabled = true` **dan** AI terkonfigurasi: untuk tiap soal `essay`/`code`/`query`, minta jawaban dari 5 model milik Pengaturan Sistem. Soal `short` tidak dibuatkan referensi.
2. Kirim ke AI: teks soal (+ `language` untuk kode/query). **Teks jawaban siswa tidak dikirim** (memang belum ada siswa yang mengerjakan saat terbit).
3. Jalankan 5 panggilan per soal **paralel** (goroutine) dengan batas: per model 45 detik, total pembuatan ± 120 detik. Model yang lewat batas → baris status `failed` dengan `error_message = "waktu habis"`.
4. Simpan ke tabel `AIReferenceAnswer` (`UNIQUE(question_id, model)`), `provider` diisi penyedia dari settings (mis. `openrouter`), `status = success|failed`.
5. **Terbit tidak boleh gagal gara-gara AI.** Kalau semua model gagal, tugas tetap terbit; kegagalannya terlihat lewat alamat nomor 1.
6. Kalau `ai_reference_enabled = false` atau AI belum dikonfigurasi → tidak ada panggilan sama sekali; GET membalas `references` kosong + `info = "Referensi AI tidak diaktifkan untuk tugas ini."`
7. Opsional (masuk daftar potong §3.3): hitung kemiripan jawaban siswa vs referensi memakai mesin BE-22 — ditambahkan sebagai `reference_similarity[] {model, score}` di data Tinjau.
8. Regenerasi satu soal (opsional): `POST /teacher/questions/:questionId/ai-references` — menimpa referensi soal itu saja.

**Kemungkinan jawaban gagal:**

| Kode | Arti |
|---|---|
| `ASSIGNMENT_NOT_FOUND` | Tugas tidak ada |
| `QUESTION_NOT_FOUND` | Soal yang diminta tidak ada di tugas ini |
| `AI_NOT_CONFIGURED` | Referensi diminta regenerasi padahal AI belum diatur |
| `FORBIDDEN` | Tugas bukan milik guru ini |

**Yang harus diperhatikan:**
- Pembuatan saat terbit supaya tidak ada antrean lambat saat siswa mulai mengerjakan (biaya: 5 panggilan per soal, sekali).
- Frontend harus menunjukkan bahwa terbit + referensi bisa agak lama (lihat FE-21); backend tetap menjawab publish setelah referensi selesai, jangan diproses di goroutine tanpa status.
- Isi `content` untuk soal kode tak perlu sempurna; yang penting wajar sebagai pembanding.
- Hanya guru pemegang tugas boleh melihat referensi. Siswa dan Admin dilarang.

**Cara memastikan selesai:**
- Tugas 4 soal terbit dengan referensi aktif → 3 soal × 5 model = 15 baris sukses (dengan mock AI), soal `short` 0 baris.
- Key salah → 15 baris status `failed` dengan `error_message` jelas; publish tetap sukses.
- `ai_reference_enabled = false` → 0 baris, tidak ada panggilan keluar.
- GET referensi dipanggil guru lain → 403.
- `go test ./...` lulus (mock gateway; tidak boleh butuh internet).

---

## 5. Task frontend

### FE-17 — Halaman Pengaturan Sistem (Admin)

**Dikerjakan oleh:** Frontend 3
**Bisa dimulai setelah:** BE-19

**Tujuan sederhana:** Halaman `/admin/pengaturan-sistem` terhubung ke API: Admin mengatur koneksi AI, mencoba koneksi, dan mengatur ambang default — semuanya tersimpan sungguhan, bukan state React.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/settings` | Halaman dibuka | — | Nilai pengaturan saat ini + API key tersamar |
| 2 | PUT | `/api/v1/admin/settings` | Tombol Simpan | `ai_base_url`, `ai_api_key` (opsional), `ai_models[]`, ambang | Data terbaru |
| 3 | POST | `/api/v1/admin/settings/test-connection` | Tombol "Uji koneksi" | — | `ok`, `latency_ms`, `message` |

**Yang dikerjakan:**
- Form: base URL, API key (input bertipe rahasia; tampilkan hasil tersamar dari server; **kolom kosong = tidak mengubah**), daftar 5 model (teks yang bisa ditambah/hapus), 4 ambang (kemiripan high/medium, tempel high/medium).
- Validasi meniru server sebelum kirim: base URL sah, model tepat 5 tanpa dobel, `high > medium`.
- Tombol uji koneksi menunjukkan sedang menguji (spinner), lalu hasil + waktu balasan (ms).
- Setelah simpan → toast "Pengaturan tersimpan", data dimuat ulang dari server.
- Error server dipetakan: `URL_INVALID`, `MODEL_LIST_INVALID`, `SIMILARITY_RANGE_INVALID`, `PASTE_RANGE_INVALID`, `FORBIDDEN`.
- Tampilkan catatan tetap di bawah form: *"AI hanya menerima teks soal untuk referensi dan metrik untuk ringkasan. Teks jawaban siswa tidak dikirim. Aplikasi berjalan penuh tanpa AI."*
- Keadaan memuat / gagal memuat / coba lagi.

**Cara memastikan selesai:**
- Simpan → refresh halaman → nilai tetap.
- API key tidak pernah tampil utuh, walau baru disimpan.
- Mengubah ambang lalu membuat tugas baru → ambang tugas baru mengikuti (uji bersama BE-08).
- Nilai uji koneksi beda antara key benar dan salah.
- `npm run build` dan `npm run lint` lulus. Tidak ada lagi data contoh di halaman ini.

---

### FE-18 — Halaman Log Audit (Admin)

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** BE-20

**Tujuan sederhana:** Halaman `/admin/log-audit` menampilkan jejak aksi sungguhan dari server, bisa difilter dan dipaginasi.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/admin/audit-logs?...` | Halaman dibuka / filter berubah / pindah halaman | `action`, `actor_role`, `actor_email`, `target_type`, `date_from`, `date_to`, `page`, `limit` | `items[]`, `total` |

**Yang dikerjakan:**
- Tabel: waktu, pelaku (email + peran), aksi, target, detail.
- Klik baris → perbesar detail JSON (read-only).
- Dropdown filter `action` (daftar aksi di BE-20) dan `actor_role`; input rentang tanggal; pencarian email.
- Aksi login gagal (`LOGIN_FAILED`) diberi warna khusus (mis. amber) supaya mudah dicari.
- Keadaan memuat / kosong ("Tidak ada aktivitas pada rentang ini") / gagal.
- Tampilkan catatan di atas tabel: *"Jejak ini merekam siapa melakukan apa, bukan isi pekerjaan siswa."*

**Cara memastikan selesai:**
- Login salah 2× → dua baris `LOGIN_FAILED` tampil dengan email form.
- Aksi Admin di halaman Pengguna/Kelas/Mapel muncul sendiri (dari BE-20).
- Filter + paginasi bekerja, tidak memanggil ulang seluruh daftar bila hanya parameternya berubah.
- `npm run build` dan `npm run lint` lulus; data `auditRows` dari `app/data.ts` tidak dipakai lagi di halaman ini.

---

### FE-19 — Impor CSV akun & keanggotaan (Admin)

**Dikerjakan oleh:** Frontend 1
**Bisa dimulai setelah:** BE-21

**Tujuan sederhana:** Admin bisa mengunggah CSV membuat banyak akun / memasukkan banyak siswa ke kelas, dengan laporan hasil yang jelas.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/admin/users/import` | Modal "Impor CSV" di Pengguna, saat Admin menekan kirim | Multipart berkas | `created_count`, `failed_rows[]`, `temporary_passwords[]` |
| 2 | POST | `/api/v1/admin/classes/:id/students/import` | Modal di Detail Kelas, saat Admin menekan kirim | Multipart berkas | `added_count`, `failed_rows[]` |

**Yang dikerjakan:**
- Di halaman Pengguna: tombol "Impor CSV" → modal unggah berkas + tombol **"Unduh contoh CSV"** (template dibuat frontend, bukan endpoint).
- Hasil impor ditampilkan sungguhan: jumlah dibuat, daftar baris gagal (nomor baris + email + alasan), dan daftar password sementara.
- Password sementara: tombol "Salin semua" + "Unduh CSV" (frontend yang menyusun CSV-nya).
- Di Detail Kelas admin: tombol "Impor siswa (CSV)" dengan modal serupa, hasil `added_count` + baris gagal.
- Setelah impor, tabel dimuat ulang dari server.
- Kegagalan berkas dipetakan: `FILE_MISSING`, `EMPTY_FILE`, `HEADER_INVALID`, `ROWS_TOO_MANY`, `FILE_TOO_LARGE`.
- Batas ukuran tampilkan di UI (mis. "maksimal 500 baris, 2 MB").

**Cara memastikan selesai:**
- Impor 10 baris dengan 2 baris rusak → 8 dibuat, 2 diberi alasan; tabel Pengguna bertambah tanpa refresh.
- Password sementara bisa disalin dan dipakai login akun baru.
- Impor siswa: siswa pindah/masuk kelas sesuai aturan BE-03.
- `npm run build` dan `npm run lint` lulus.

---

### FE-20 — Kemiripan untuk Guru (Monitoring + Tinjau)

**Dikerjakan oleh:** Frontend 2
**Bisa dimulai setelah:** BE-22 dan FE-12 rampung

**Tujuan sederhana:** Guru melihat pasangan jawaban yang mirip sungguhan dari server (bukan angka karangan), termasuk tempelan identik, dan bisa membuka kedua jawaban yang terlibat.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | GET | `/api/v1/teacher/assignments/:id/similarities` | Tombol "Kemiripan" di Monitoring; tab Kemiripan di Tinjau | `question_id` (opsional) | `items[]` pasangan + `matched_parts[]` |

**Yang dikerjakan:**
- Monitoring: tombol/pintasan "Kemiripan" → modal daftar pasangan: nama A — nama B, nama soal, skor %, level, tanda `Tempelan identik` bila ada. Klik pasangan → buka halaman Tinjau untuk jawaban A (dengan param link `?compare=answerIdB`).
- Tinjau: **buka kembali** tab Kemiripan yang di P0 sengaja disembunyikan. Isinya: pasangan yang melibatkan siswa yang sedang ditinjau.
- Pada tampilan jawaban, sorot bagian yang sama memakai `matched_parts[]` — bungkus frasa yang cocok dengan latar warna. Kalau `matched_parts` kosong, cukup tampilkan skor.
- Tampilkan catatan jujur di bawah daftar: *"Perhitungan otomatis. Kode sederhana wajar mirip; mengganti nama variabel atau menulis ulang tidak tertangkap. Keputusan ada pada guru."*
- Buang sisa kode kemiripan frontend lama (`app/levels.ts` jika masih dipakai di sini) — level datang dari API.
- Keadaan kosong: "Tidak ada pasangan di atas ambang."

**Cara memastikan selesai:**
- Dua siswa yang menempel teks sama muncul sebagai pasangan dengan `Tempelan identik`.
- Sorotan frasa tampil di kedua jawaban.
- Angka yang tampil = hasil backend; dokumen tugas milik guru lain tidak bisa diakses (endpoint menolak dengan 403).
- `npm run build` dan `npm run lint` lulus.

---

### FE-21 — Ringkasan Proses dan Referensi AI di Tinjau

**Dikerjakan oleh:** Frontend 2, dibantu Frontend 3
**Bisa dimulai setelah:** BE-23, BE-24, dan FE-16 rampung

**Tujuan sederhana:** Di halaman Tinjau, guru bisa membuat ringkasan proses (AI atau templat) dan melihat 5 referensi jawaban AI per soal — datang langsung dari server, bukan simulasi.

**Alamat API yang dipakai:**

| No | Jenis | Alamat | Kapan dipanggil | Data yang dikirim | Data yang dipakai |
|---|---|---|---|---|---|
| 1 | POST | `/api/v1/teacher/answers/:answerId/summary` | Tombol "Buat Ringkasan" | — | `summary`, `evidence[]`, `source`, `level` |
| 2 | GET | `/api/v1/teacher/answers/:answerId/summary` | Tab dibuka | — | Ringkasan tersimpan atau kosong |
| 3 | GET | `/api/v1/teacher/assignments/:id/ai-references` | Tab Referensi AI dibuka / ganti soal | `question_id` (opsional) | `references[]` per soal |

**Yang dikerjakan:**
- Kartu "Ringkasan Proses": kalau belum ada → tombol "Buat Ringkasan"; kalau ada → tampil `summary` + badge sumber (`AI`/`Templat` — sesuai `source` server) + butir `evidence[]` yang bisa diklik, dan ketika diklik akan **melompat ke offset itu di tab Replay** (pakai pemutar yang sudah jalan dari FE-16). Tambahkan tombol "Buat ulang".
- Tab "Referensi AI" dibuka kembali (yang disembunyikan di P0 dibuka di sini): pilih soal → daftar 5 referensi (model, status, isi). Kalau `references` kosong + `info`, tampilkan infonya. Soal `short`: tulis "Tidak dibuatkan referensi untuk soal jawaban singkat."
- Kesalahan dipetakan: `AI_TIMEOUT` (pesan "AI tidak menjawab, coba lagi"), `FORBIDDEN`, `NOT_FOUND`.
- Pada alur Terbit (detail tugas guru): bila tugas punya referensi aktif, tombol "Terbitkan" menampilkan keadaan "Menerbitkan + membuat referensi AI…" (proses di BE-24 bisa sampai ~2 menit; beri indikator waktu + pesan bila lebih lama). Kalau hasilnya 0 baris `success`, tampilkan toast "Tugas terbit, tetapi referensi AI gagal dibuat" — usaha terbit itu sendiri dianggap berhasil.
- Catatan tetap: *"Ringkasan dibuat otomatis dari log. Referensi AI hanya pembanding. Bukan bukti pelanggaran. Keputusan ada pada guru."*

**Cara memastikan selesai:**
- Guru klik "Buat Ringkasan" → narasi tampil < 10 detik bila AI hidup; AI mati → templat berlabel, tanpa error merah.
- Evidence diklik → replay lompat ke titik waktu itu.
- Referensi AI tampil per soal; soal `short` tampil penjelasan.
- Terbitkan tugas dengan AI mati → tugas tetap terbit + pesan referensi gagal.
- `npm run build` dan `npm run lint` lulus. Tidak ada simulasi `setTimeout` di jalur ini lagi.

---

## 6. Pembagian per orang

| Slot | Task | Catatan |
|---|---|---|
| **Backend 1** | BE-19, BE-22, BE-23 | Fondasi AI → digunakan BE-23/BE-24; kemiripan berdiri sendiri |
| **Backend 2** | BE-20, BE-21, BE-24 | Audit + impor berpasangan; referensi saat BE-19 siap |
| **Frontend 1** | FE-18, FE-19 | Halaman admin: audit + impor CSV |
| **Frontend 2** | FE-20, FE-21 | Halaman guru: kemiripan, ringkasan, referensi |
| **Frontend 3** | FE-17, bantu FE-21 | Pengaturan Sistem + membantu integrasi Tinjau |

**Aturan bantuan:** sama seperti P0 — yang selesai lebih cepat membantu test/memperbaiki bug, bukan mengambil task milik slot lain tanpa bicara.

---

## 7. Aturan kolaborasi (ringkas — detail di §8 P0)

- Satu task satu cabang, contoh: `feat/BE-22-kemiripan-siswa`, `feat/FE-17-pengaturan-sistem`.
- PR ke `main`, minimal satu reviewer, jangan push langsung ke `main`.
- Setiap alamat API baru masuk koleksi Bruno (folder yang tepat: `2. Admin`, `3. Guru`, dst.) memakai environment `Local`.
- **Jangan commit** `backend/.env` dengan API key asli. Contoh kunci ditaruh di `.env.example` (`APP_ENCRYPTION_KEY`).
- Uji AI di backend memakai mock server; jangan buat test yang butuh kunci/internet sungguhan.
- Semua teks layar hasil AI harus lulus prinsip bahasa netral (§4.2 brief). Review PR menolak kalimat yang menuduh.
- Perubahan bentuk API di tengah jalan → catat di dokumen ini + lapor di grup hari itu juga.

---

## 8. Checklist demo P1 (yang diuji ke dosen/auditor)

| No | Yang diuji | Cara menguji | Lulus jika |
|---|---|---|---|
| 1 | Pengaturan Sistem | Admin isi base URL + key + 5 model, uji koneksi | Terhubung bila key benar; pesan jelas bila salah; data tersimpan setelah refresh |
| 2 | API key tak bocor | Periksa semua jawaban API & log server | Key tidak pernah tampil utuh, baik di respons API maupun log |
| 3 | Log Audit | Login salah 2×, lakukan beberapa aksi admin lain | Baris muncul dengan waktu + pelaku; filter & paginasi bekerja |
| 4 | Impor CSV akun | Unggah 10 baris (2 rusak sengaja) | 8 dibuat, 2 ditolak dengan alasan; password sementara bisa dipakai |
| 5 | Impor keanggotaan | Unggah daftar email siswa ke satu kelas | Semua masuk; email tak dikenal dilaporkan |
| 6 | Referensi AI saat terbit | Terbitkan tugas 4 soal (referensi aktif) | 3 soal × 5 model baris sukses; soal `short` tidak dibuatkan |
| 7 | Referensi mati koneksi | Matikan key, terbitkan lagi | Tugas tetap terbit; referensi berstatus gagal + pesan |
| 8 | Kemiripan | Dua siswa (demo data BE-18 P0) salah satu tempel | Pasangan muncul dengan skor + level; soal `short` tidak muncul |
| 9 | Tempelan identik | Dua siswa menempel teks sama | Pasangan ditandai "Tempelan identik" walau isinya lain |
| 10 | Ringkasan proses | Klik "Buat Ringkasan" jawaban dengan level tinggi | Narasi + evidence datang; level tidak berubah; evidence lompat ke replay |
| 11 | Fallback ringkasan | Matikan AI, klik lagi | Muncul "Ringkasan templat", tidak ada error |
| 12 | Izin | Siswa/Admin mencoba endpoint kemiripan/referensi/summary | 403 semuanya |

---

## 9. Risiko dan pengaman

1. **Kemiripan tinggi pada jawaban kode yang pendek.** Jawaban kode pendek memang cenderung saling mirip. Pengaman: ambang per tugas + catatan keterbatasan di UI + `paste_identical` sebagai indikator terpisah yang lebih kuat.
2. **Kinerja pasangan O(n²).** Pengaman: cache `SimilarityResult`, hitung on-demand, batas siswa per demo kecil.
3. **API key bocor.** Pengaman: enkripsi tersimpan, tidak pernah dikembalikan, tidak di-log, dan tidak ikut commit.
4. **AI lambat saat terbit.** Pengaman: batas per model + paralel + frontend menunjukkan keadaan; publish tidak pernah gagal gara-gara AI.
5. **Kualitas/karakter keluaran AI.** Pengaman: prompt berperaturan + validasi JSON + level dipaksa dari kode + fallback templat.
6. **Impor CSV besar dipakai menekan server.** Pengaman: batas 500 baris + 2 MB.
7. **Audit menumpuk.** Pengaman: paginasi + filter; ditulis ringkas; tidak menulis konten pekerjaan siswa.
8. **Tergantung penyedia.** Pengaman: tabel sistem baca setting — tinggal ganti base URL/model; semua fitur tetap jalan tanpa AI.

---

## 10. Kalimat penutup untuk tim

P1 membuat bukti proses jadi terlihat lengkap oleh guru: pasangan yang mirip, narasi proses, pembanding referensi — semuanya ditata supaya aplikasi **tetap berjalan penuh tanpa AI**. Kalau integrasi AI bermasalah, jalur templat buatan backend tetap jalan dan demo tetap bisa. Kalau alur P0 belum beres, P1 menunggu. Selesaikan berurutan; jangan mulai P1 di atas urutan P0 yang masih bolong.