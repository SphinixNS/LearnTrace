# Daftar Task Frontend — LearnTrace

> **Acuan:** `project_brief.md` (v4), `LAPORAN_STATUS_PROJECT.md`, kontrak API di `TASKS_BACKEND.md` §2.
> **Cakupan:** mengganti seluruh data dummy dengan API nyata, menambahkan pencatatan aktivitas, editor kode, replay, penilaian, panel admin, serta merapikan sisa kode demo.
> **Di luar cakupan (P2):** saran nilai AI untuk guru, bank soal, pengacakan, analitik kelas, landing page.
> **Stack tetap:** React 19 + Vite 8 + TypeScript + Tailwind 3 + react-router 7. Tidak menambah state library global kecuali benar-benar perlu.
> **Prasyarat:** endpoint di `TASKS_BACKEND.md` sudah tersedia (urutan pengerjaan frontend ada di §9 dokumen ini).
> **Isi:** **70 task** dalam 5 epic — A Fondasi (14), B Siswa (13), C Guru (17), D Admin (13), E Kualitas (13).

---

## 0. Cara Memakai Daftar Ini

- Format ID: `FE-<Epic><Nomor>`, contoh `FE-B6`. Pakai di judul commit/PR.
- Satu task = satu unit kerja yang bisa diverifikasi di browser.
- Setiap halaman wajib punya: state loading, kosong, error, dan retry — komponennya sudah ada di `components/app/states.tsx`.
- **Definition of Done per task:** tidak ada data hardcode dari `app/data.ts`; error API ditampilkan; otorisasi tidak hanya disembunyikan di UI; `npm run build`, `npm run lint`, dan test relevan lulus.

---

## 1. Yang Sudah Ada (jangan dikerjakan ulang)

| Area | Status |
|---|---|
| Semua layar 3 peran (login, ganti password, 9 rute siswa, 11 rute guru, 8 rute admin, profil, 403/404/sesi berakhir) | ✅ tampilan |
| Sistem desain `components/app/*` + token Tailwind + responsif mobile | ✅ |
| Shell aplikasi, sidebar per peran, navigasi, tombol keluar | ✅ (identitas masih hardcode) |
| Komponen state: loading, error, empty, modal, toast, badge, tabel | ✅ |
| Replay visual berbasis event statis (`replayText`) | ✅ purwarupa |
| Form dan validasi sisi klien (buat tugas, pengaturan, tambah pengguna) | ✅ sebagian |
| Guard rute berbasis state React | ⚠️ perlu diganti sesi nyata |

---

## 2. Keputusan Teknis Awal (pakai sampai ada keputusan lain)

| Topik | Keputusan |
|---|---|
| Base URL API | `VITE_API_BASE_URL` (default dev `http://localhost:8080/api/v1`) + proxy Vite `/api` agar bebas CORS saat dev |
| Penyimpanan token | `localStorage` (kunci `learntrace.token`) + user snapshot; catat risiko XSS sebagai penyederhanaan demo di README |
| Pemulihan sesi | Selalu `GET /auth/me` saat mount; jangan percaya snapshot role di localStorage |
| Otorisasi | Server sumber kebenaran; guard UI hanya untuk UX |
| ID di URL | Wajib: `/siswa/tugas/:assignmentId`, `/siswa/workspace/:submissionId`, `/guru/kelas/:classId`, `/guru/tugas/:assignmentId`, `/guru/monitoring/:assignmentId`, `/guru/review/:submissionId`, `/admin/kelas/:classId`, dll. |
| Editor kode | CodeMirror 6 lewat wrapper `@uiw/react-codemirror` + `@codemirror/lang-python`, `@codemirror/lang-sql`; dimuat lazy |
| Data fetching | Hook kecil buatan sendiri (`useResource`) tanpa menambah React Query; cukup untuk skala demo |
| Level indikator | **Tidak dihitung di frontend**; tampilkan nilai dari backend |

---

## 3. Epic A — Fondasi Integrasi & Sesi

### FE-A1 — Konfigurasi environment & proxy `(P0)`
- [ ] Tambah `frontend/.env.example` berisi `VITE_API_BASE_URL`.
- [ ] Tambah `server.proxy` di `vite.config.ts` untuk `/api` → `http://localhost:8080`.
- [ ] Pastikan `.env*` lokal tetap di-ignore; dokumentasikan di README.
- **AC:** `npm run dev` memanggil API lewat proxy tanpa error CORS.

### FE-A2 — API client terpusat `(P0)`
- [ ] Buat `src/lib/api.ts`: `request<T>()` yang membongkar envelope `{success,message,data,error}`, melempar `ApiError { status, code, message, details }`.
- [ ] Dukung `GET/POST/PUT/PATCH/DELETE`, query params, body JSON, `AbortSignal`, timeout, dan unduhan blob (CSV).
- [ ] Hook global untuk 401: bersihkan sesi lalu arahkan ke `/login` (atau `/sesi-berakhir` bila sedang mengerjakan).
- [ ] Jangan menaruh URL endpoint berserakan di komponen; buat `src/lib/endpoints.ts`.
- **AC:** unit test: sukses, 400, 401, 403, 500, timeout, blob.

### FE-A3 — Penyimpanan sesi `(P0)`
- [ ] `src/lib/session.ts`: `getToken`, `setToken`, `clearSession`, `getSnapshot`.
- [ ] Hapus token otomatis saat 401/expired; jangan simpan password.
- **AC:** refresh halaman tidak menghilangkan sesi selama token valid.

### FE-A4 — Tulis ulang `AuthProvider` `(P0)`
- [ ] Ganti state `role`/`enter`/`finishPasswordChange` dengan `{ status, user, mustChangePassword, login, logout, refreshUser, changePassword }`.
- [ ] `status`: `loading | authenticated | anonymous`.
- [ ] Saat mount: jika ada token → `GET /auth/me`; jika gagal → anonymous.
- [ ] `login()` memanggil API, menyimpan token, memakai `must_change_password` dari server.
- [ ] `changePassword()` memanggil API lalu memperbarui flag dari server.
- **AC:** konteks tidak lagi menerima peran dari pemanggil; semua halaman memakai `user.role`.

### FE-A5 — Guard rute berbasis sesi `(P0)`
- [ ] `RequireAuth`, `RequireRole`, dan `GuestOnly`; tampilkan layar loading saat status `loading` (hindari kedip redirect).
- [ ] Login saat sudah masuk → redirect ke beranda peran.
- [ ] Role tidak cocok → `/403`; token kedaluwarsa saat request → `/login` dengan pesan.
- [ ] Simpan `location.state.from` untuk kembali setelah login.
- **AC:** akses langsung URL guru oleh siswa menghasilkan 403; refresh aman.

### FE-A6 — Halaman login memakai API `(P0)`
- [ ] Hapus `demoAccounts` dan pencocokan lokal; submit ke `POST /auth/login`.
- [ ] Petakan kode error: `INVALID_CREDENTIALS`, `ACCOUNT_INACTIVE`, `INTERNAL_SERVER_ERROR`.
- [ ] State loading (tombol disabled), error inline, `autoComplete` tetap.
- [ ] Bila `must_change_password` → `/ganti-password`; selain itu ke beranda peran.
- [ ] Panel akun demo hanya muncul saat `import.meta.env.DEV`, memakai kredensial seed resmi (BE-L7), tidak di produksi.
- **AC:** login salah/tidak aktif/di-enter menampilkan pesan tepat; tidak ada akun hardcode di jalur produksi.

### FE-A7 — Halaman ganti password memakai API `(P0)`
- [ ] Hapus prefill password lama; kirim `old_password`, `new_password`.
- [ ] Validasi klien: minimal 8 karakter, konfirmasi sama, baru ≠ lama.
- [ ] Setelah sukses: perbarui konteks dan arahkan ke beranda; tangani error server (password lama salah).
- [ ] Bila `mustChangePassword` true, guard memaksa halaman ini dan tidak bisa dilewati.
- **AC:** ganti password nyata mengubah flag di server; login ulang memakai password baru.

### FE-A8 — Logout `(P0)`
- [ ] Bersihkan token + state; arahkan `/login`.
- [ ] Tidak memanggil endpoint (JWT stateless) — dokumentasikan di README.
- **AC:** setelah logout, tombol back tidak membuka halaman terproteksi (guard memeriksa sesi).

### FE-A9 — Identitas nyata di shell `(P0)`
- [ ] Hapus `identityByRole` di `AppShell.tsx`; ambil nama, email, inisial, dan label peran dari `user`.
- [ ] Inisial dihitung dari nama; tampilkan kelas/mapel dari `profile` bila ada.
- **AC:** akun berbeda menampilkan identitas berbeda.

### FE-A10 — Rute berparameter `(P0)`
- [ ] Ubah `src/app/paths.ts` menjadi builder: `paths.student.assignment(id)`, `workspace(submissionId)`, `teacher.review(submissionId)`, `admin.classDetail(classId)`, dst.
- [ ] Perbarui semua pemanggilan `go(...)`, `NavLink`, dan tombol "kembali" yang saat ini memakai path statis.
- [ ] Navigasi "siswa sebelumnya/berikutnya" memakai ID submission, bukan indeks.
- **AC:** setiap halaman detail memuat entitas sesuai URL; tidak ada rute yang menampilkan data orang lain.

### FE-A11 — Pola pengambilan data `(P0)`
- [ ] `src/lib/useResource.ts`: `{ data, loading, error, reload }` dengan pembatalan request saat unmount.
- [ ] Semua halaman memakai pola ini; tidak ada `useEffect` + `fetch` ad hoc.
- **AC:** tidak ada state update setelah unmount; error dapat di-retry.

### FE-A12 — Umpan balik error & toast nyata `(P0)`
- [ ] Ganti semua `window.dispatchEvent(new Event('demo-...'))` dengan alur error API sungguhan.
- [ ] Toast sukses/gagal konsisten; kegagalan simpan/submit menampilkan pesan jelas + tombol coba lagi (brief §18 no. 14).
- [ ] Jangan memberi umpan balik "berhasil" sebelum respons server sukses.
- **AC:** simulasi server mati menampilkan error yang bisa ditindaklanjuti.

### FE-A13 — Hapus data dummy `(P0)`
- [ ] Hapus `frontend/src/app/data.ts` beserta seluruh impor (`tasks`, `questions`, `starterAnswers`, `essayReplay`, `codeReplay`, `demoAccounts`, `initialUsers`, `auditRows`, `downloadCsv`, `replayText`).
- [ ] Pindahkan helper yang masih berguna (format tanggal, `replayText`) ke `src/lib/` dengan tipe event API; pindahkan teks tetap (`indicatorNote`) ke `src/app/copy.ts`.
- [ ] Hapus angka karangan di UI (mis. "Ditempel: 1 kali", "Keluar tab: 2 kali").
- **AC:** `grep -r "app/data" src` kosong; tidak ada nilai statis yang menyerupai data nyata.

### FE-A14 — Tipe API bersama `(P0)`
- [ ] Buat `src/types/api.ts`: `User`, `Assignment`, `Question`, `Submission`, `Answer`, `ActivityEvent`, `Metrics`, `SimilarityPair`, `AIReference`, `AuditLogRow`, `Paged<T>`.
- [ ] Level dari API memakai nilai `rendah | sedang | tinggi` (brief §8.3); UI memetakan ke label `Rendah/Sedang/Tinggi` + warna badge, bukan menghitung sendiri.
- [ ] Hapus tipe duplikat di `app/types.ts` yang tidak lagi dipakai; pertahankan `Role`.
- **AC:** `tsc --noEmit` bersih; tidak ada `any` baru.

---

## 4. Epic B — Siswa

### FE-B1 — Dashboard & daftar tugas `(P0)`
- [ ] Ambil `GET /student/assignments`; dukung filter mapel.
- [ ] Tampilkan status dari server, deadline berformat `id-ID`, jumlah soal, dan label mapel + kelas.
- [ ] Dashboard siswa memakai sumber data yang sama untuk hitungan (tugas aktif, belum mulai, menunggu penilaian) dan tautan "lanjutkan" ke submission yang sedang berjalan.
- [ ] Empty state "Belum ada tugas" dan error + retry.
- **AC:** perubahan data di DB langsung terlihat setelah refresh.

### FE-B2 — Detail tugas + persetujuan `(P0)`
- [ ] Ambil `GET /student/assignments/:id`; tampilkan soal tanpa kunci jawaban (server sudah menyaring).
- [ ] Ganti teks statis "Persetujuan sudah diberikan" dengan **checkbox** "Saya mengerti aktivitas dicatat" + tautan penjelasan.
- [ ] Tombol "Mulai" disabled sampai checkbox dicentang dan `can_start` true.
- [ ] Tampilkan alasan tidak bisa mulai (deadline lewat, sudah submit, tugas ditutup).
- **AC:** consent tidak bisa dilewati; UI mengirim `POST /start` dengan `consent: true`.

### FE-B3 — Mulai pengerjaan `(P0)`
- [ ] `POST /student/assignments/:id/start`; simpan `submission_id`; arahkan ke workspace.
- [ ] Tangani 409 (sudah ada submission) dengan melanjutkan submission yang ada.
- **AC:** klik dua kali tidak membuat submission ganda.

### FE-B4 — Muat workspace dari server `(P0)`
- [ ] `GET /student/submissions/:id`: isi jawaban tersimpan, soal, `remaining_seconds`, status.
- [ ] Judul tugas, mapel, dan kelas dari respons (hapus judul hardcode).
- [ ] Jika status bukan `in_progress` → arahkan ke halaman read-only/hasil.
- **AC:** refresh mempertahankan jawaban dan sisa waktu.

### FE-B5 — CodeMirror 6 untuk Kode & Query `(P0)`
- [ ] Pasang `@uiw/react-codemirror` + `@codemirror/lang-python` + `@codemirror/lang-sql`.
- [ ] Mode gelap menyesuaikan desain workspace; nomor baris asli; `readOnly` saat waktu habis/submit.
- [ ] Ganti textarea + nomor baris tiruan; pertahankan label bahasa.
- [ ] Muat editor secara lazy agar bundle awal tidak membengkak.
- **AC:** indentasi & navigasi keyboard normal; isi tetap tersimpan; tidak ada editor palsu.

### FE-B6 — Pencatat aktivitas (inti produk) `(P0)`
- [ ] Buat `src/lib/eventLogger.ts`:
  - `beforeinput` untuk `insertText` (type) dan `deleteContentBackward/Forward` (delete) dengan posisi & jumlah.
  - `paste` dan `drop` dengan **isi teks**, posisi, panjang.
  - `blur`/`focus`, `visibilitychange`, `session_start`, `question_switch`, `submit`.
  - `seq` naik per submission, `client_offset_ms` dari waktu mulai sesi (monotonic).
- [ ] Untuk CodeMirror, tangkap perubahan dokumen/`beforeinput` lewat `EditorView.domEventHandlers`/transaksi, bukan hanya textarea.
- [ ] Buffer event; flush tiap 3 detik atau 20 event; flush terakhir memakai `navigator.sendBeacon` saat `pagehide`.
- [ ] Kirim ke `POST /student/submissions/:id/events`; tangani `last_seq` untuk sinkronisasi.
- [ ] Jangan mencatat isi jawaban di console/log.
- **AC:** unit test logger: urutan seq, offset, paste text, flush, beacon; event sampai ke server.

### FE-B7 — Simpan otomatis nyata `(P0)`
- [ ] Debounce 800 ms per perubahan jawaban → `PUT .../answers/:questionId`.
- [ ] Status: "Menyimpan…", "Tersimpan HH:mm:ss", "Gagal menyimpan — coba lagi"; retry backoff.
- [ ] Flush jawaban + event sebelum submit.
- [ ] Tangani `TIME_EXPIRED` dengan mengunci editor.
- **AC:** tidak ada kehilangan jawaban saat refresh setelah status "Tersimpan".

### FE-B8 — Peringatan tempel & pindah tab `(P0)`
- [ ] Hitungan "Ditempel" dan "Keluar tab" berasal dari logger, bukan konstanta.
- [ ] Toast transparan saat paste dan saat kembali dari tab lain (brief §8.1).
- [ ] Jangan menampilkan indikator/level ke siswa — hanya pemberitahuan pencatatan.
- **AC:** angka bertambah sesuai aktivitas nyata di sesi itu.

### FE-B9 — Timer dari server `(P0)`
- [ ] Hitung mundur dari `remaining_seconds`; resync setiap kembali fokus dan tiap 60 detik.
- [ ] Saat habis: editor read-only, banner, tombol kumpulkan tetap aktif.
- [ ] Jangan mengandalkan jam klien untuk keputusan server.
- **AC:** ubah jam sistem tidak menambah waktu.

### FE-B10 — Kumpulkan `(P0)`
- [ ] Modal konfirmasi memakai jumlah terjawab nyata.
- [ ] Alur: flush event & jawaban → `POST .../submit` → halaman sukses dengan ID.
- [ ] Tangani 409 (sudah dikumpulkan) dan kegagalan jaringan tanpa kehilangan jawaban.
- **AC:** submit ganda tidak menghasilkan dua submission; pesan gagal jelas.

### FE-B11 — Halaman read-only `(P0)`
- [ ] `/siswa/tugas/terkirim/:submissionId` dan `/ditutup/:assignmentId` memuat data nyata.
- [ ] Setelah submit, jawaban terkunci; tidak ada tombol simpan.
- **AC:** membuka URL workspace setelah submit mengarah ke read-only.

### FE-B12 — Hasil & feedback `(P0)`
- [ ] Ambil `GET /student/submissions/:id/result`; tampilkan skor per soal, total, feedback soal & umum.
- [ ] Sebelum dinilai: tampilkan status "Menunggu penilaian", bukan skor 0.
- [ ] **Tidak** menampilkan metrik, level, kemiripan, atau referensi AI.
- **AC:** siswa tidak bisa menebak indikator dari respons/UI.

### FE-B13 — Test alur siswa `(P0)`
- [ ] Test consent wajib, mulai, autosave (fake timer), logger memanggil endpoint, submit, halaman hasil.
- **AC:** minimal 6 test RTL lulus.

---

## 5. Epic C — Guru

### FE-C1 — Dashboard guru `(P0)`
- [ ] Ambil `GET /teacher/dashboard`; ganti angka statis; tautan ke tugas/kelas.
- **AC:** data milik guru yang login saja.

### FE-C2 — Kelas (hanya-baca) `(P0)`
- [ ] Daftar dari `GET /teacher/classes`; detail dari `GET /teacher/classes/:id`.
- [ ] Tampilkan siswa, mapel, jumlah tugas; tidak ada aksi edit.
- **AC:** guru tidak bisa mengubah keanggotaan dari UI; server menolak bila dipaksa.

### FE-C3 — Daftar tugas `(P0)`
- [ ] Ambil `GET /teacher/assignments`; tab Aktif/Draf/Selesai memetakan `published/draft/closed`.
- [ ] Tampilkan deadline, jumlah soal, jumlah submission, jumlah dinilai.
- **AC:** tab dan hitungan sesuai server.

### FE-C4 — Detail tugas & aksi `(P0)`
- [ ] Muat detail + soal; tombol terbitkan/tutup memanggil API dengan konfirmasi.
- [ ] Sembunyikan aksi yang tidak valid (mis. terbitkan draf tanpa soal).
- [ ] Tampilkan status pembuatan referensi AI (bila aktif).
- **AC:** aksi mengubah status di server dan UI setelah reload.

### FE-C5 — Form buat/edit tugas `(P0)`
- [ ] Muat pilihan kelas–mapel dari `GET /teacher/classes` (gunakan `class_subject_id`).
- [ ] Ambil ambang default dari `GET /teacher/assignments/defaults`; bukan konstanta.
- [ ] Kirim payload lengkap: judul, instruksi, deadline, batas waktu, ambang, `ai_reference_enabled`, soal[] dengan tipe, bahasa, bobot, kunci, `alt_keywords`.
- [ ] Validasi klien: total bobot 100, minimal 1 soal, kunci wajib untuk jawaban singkat, bahasa wajib untuk kode/query.
- [ ] Mode edit memuat data server; soal terkunci bila `questions_locked` (tampilkan alasan).
- [ ] Simpan draf vs terbitkan memakai endpoint berbeda.
- **AC:** tugas baru muncul di daftar siswa kelas terkait setelah terbit.

### FE-C6 — Terbitkan & tutup `(P0)`
- [ ] Tangani error validasi server per field; tampilkan pesan yang bisa ditindaklanjuti.
- [ ] Setelah terbit, arahkan ke detail dengan status baru.
- **AC:** publish gagal tidak mengubah status UI secara optimistis.

### FE-C7 — Monitoring nyata `(P0)`
- [ ] `GET /teacher/assignments/:id/submissions`; hapus `students` hardcode.
- [ ] Kolom: status, % tempelan, keluar tab, kemiripan, level (dari server), waktu submit/nilai.
- [ ] Filter level/status + pencarian; empty state.
- **AC:** level dan angka berasal dari backend; siswa "Belum Mulai" ikut tampil.

### FE-C8 — Ekspor CSV `(P0)`
- [ ] Unduh `GET /teacher/assignments/:id/export.csv` sebagai blob dengan header Authorization.
- [ ] Nama file menyertakan judul tugas; tangani 403/500.
- **AC:** file terbuka benar di Excel (UTF-8).

### FE-C9 — Modal pasangan mirip `(P0)`
- [ ] Ambil `GET /teacher/assignments/:id/similarity`; tampilkan pasangan, skor, nama; tombol "hitung ulang" bila disediakan.
- [ ] Tampilkan catatan netral (bukan tuduhan) dan penjelasan ambang.
- **AC:** hanya pasangan di atas ambang yang tampil; tanpa data → empty state.

### FE-C10 — Halaman Tinjau memuat data nyata `(P0)`
- [ ] `GET /teacher/submissions/:id`; ganti nama siswa, jawaban, skor, dan status statis.
- [ ] Tab Jawaban: highlight tempelan berdasarkan `paste`/`drop` payload (posisi + teks) dari server.
- [ ] Tampilkan metrik dari server (bukan hitungan UI) + level badge.
- [ ] Perbaiki 2 warning lint React Compiler di file ini (setState di effect, inisialisasi `saveGrade`).
- **AC:** membuka dua siswa berbeda menampilkan data berbeda.

### FE-C11 — Replay dari event server `(P0)`
- [ ] `GET /teacher/submissions/:id/replay?answer_id=`; bangun teks pada waktu t dari event nyata (`type/delete/paste/drop`).
- [ ] Kontrol putar/jeda/kecepatan/seek; lompat ke waktu dari butir bukti ringkasan.
- [ ] Tangani soal tanpa event (empty state, bukan replay palsu).
- **AC:** teks akhir replay sama dengan jawaban tersimpan.

### FE-C12 — Linimasa sesi `(P0)`
- [ ] `GET /teacher/submissions/:id/timeline`; tampilkan mulai, pindah soal, blur/tab, tempel, submit dengan waktu.
- **AC:** tab Linimasa tidak memakai data statis.

### FE-C13 — Ringkasan proses `(P1)`
- [ ] Tombol "Buat ringkasan" → `POST /teacher/answers/:id/summary`; state loading/sukses/fallback/error.
- [ ] Tampilkan label "Ringkasan AI" vs "Ringkasan templat" sesuai `source`.
- [ ] Butir `evidence[]` bisa diklik untuk melompat ke replay.
- **AC:** AI mati tetap menghasilkan ringkasan templat; tidak ada teks tuduhan.

### FE-C14 — Perbandingan referensi AI `(P1)`
- [ ] `GET /teacher/answers/:id/references`; tampilkan model, status, isi, dan skor kemiripan.
- [ ] Tandai model yang gagal dengan pesan error ringkas.
- [ ] Sembunyikan bagian ini untuk soal jawaban singkat.
- **AC:** tidak ada data referensi palsu; kegagalan per model terlihat.

### FE-C15 — Penilaian `(P0)`
- [ ] Form skor per soal (maks = bobot) + feedback; feedback umum.
- [ ] `PUT /teacher/submissions/:id/grade`; hitung total di UI untuk pratinjau, verifikasi dari server.
- [ ] State menyimpan/tersimpan/gagal; jangan tandai tersimpan sebelum respons sukses.
- [ ] Setelah dinilai, status berubah dan siswa melihat hasil.
- **AC:** skor melebihi bobot ditolak sebelum kirim; revisi nilai berfungsi.

### FE-C16 — Navigasi antar siswa `(P0)`
- [ ] Tombol sebelumnya/berikutnya memakai daftar submission dari monitoring (query/ID).
- [ ] Nonaktif di ujung daftar; pertahankan filter monitoring saat kembali.
- **AC:** tidak ada tombol yang tidak bereaksi.

### FE-C17 — Test alur guru `(P0)`
- [ ] Test: form validasi bobot, publish, monitoring render level server, replay membangun teks, grading.
- **AC:** minimal 5 test RTL lulus.

---

## 6. Epic D — Admin

### FE-D1 — Dashboard admin `(P0)`
- [ ] `GET /admin/dashboard`: angka pengguna/kelas/mapel/tugas, status AI, peringatan struktur.
- [ ] Tautan peringatan menuju halaman terkait dengan filter.
- **AC:** tidak ada data pengerjaan/nilai di dashboard.

### FE-D2 — Daftar pengguna `(P0)`
- [ ] `GET /admin/users` dengan pencarian, filter peran/status, paginasi server.
- [ ] Ganti `initialUsers`; hapus mutasi lokal.
- **AC:** filter/paginasi konsisten dengan server.

### FE-D3 — Tambah/ubah pengguna `(P0)`
- [ ] Form: peran, nama, email, kelas (siswa) / mapel (guru); opsi dari API.
- [ ] Setelah tambah: tampilkan password sementara **sekali** + tombol salin; jangan disimpan di state global.
- [ ] Ubah: role read-only; email/kelas/mapel dapat diubah sesuai aturan server.
- **AC:** akun baru bisa login; password sementara tidak muncul lagi setelah modal ditutup.

### FE-D4 — Aktif/nonaktifkan `(P0)`
- [ ] Panggil `PATCH /admin/users/:id/status`; konfirmasi; perbarui baris.
- [ ] Cegah menonaktifkan akun sendiri (tombol disabled + alasan).
- **AC:** akun nonaktif langsung gagal login (uji manual).

### FE-D5 — Reset password `(P0)`
- [ ] `POST /admin/users/:id/reset-password`; tampilkan password sementara sekali + salin.
- [ ] Konfirmasi sebelum reset; jelaskan bahwa pengguna wajib ganti saat login.
- **AC:** password lama tidak berlaku setelah reset.

### FE-D6 — Impor CSV `(P1)`
- [ ] Unggah file ke `POST /admin/users/import` dan `/admin/memberships/import`.
- [ ] Tampilkan ringkasan hasil: berhasil, gagal per baris + alasan; unduh template CSV.
- [ ] Batas ukuran file di klien + pesan jelas.
- **AC:** file campuran valid/invalid menampilkan laporan akurat.

### FE-D7 — Kelas `(P0)`
- [ ] Daftar + buat + ubah nama + hapus dari API; hapus disabled dengan alasan bila masih terpakai.
- **AC:** pesan RESTRICT dari server ditampilkan.

### FE-D8 — Detail kelas: siswa `(P0)`
- [ ] Muat siswa dari `GET /admin/classes/:id`; tambah, pindah, keluarkan via API.
- [ ] Saat siswa sudah punya kelas, tawarkan **pindahkan** (bukan menambah kelas kedua).
- [ ] Peringatkan bila siswa punya submission aktif sebelum dipindah.
- **AC:** aturan 1 siswa 1 kelas terlihat di UI dan ditegakkan server.

### FE-D9 — Detail kelas: mapel & guru `(P0)`
- [ ] Tautkan mapel + guru via `POST /admin/class-subjects`; dropdown guru difilter `GET /admin/teachers/options?subject_id=`.
- [ ] Hapus tautan via API; tampilkan alasan bila masih ada tugas.
- [ ] Cegah duplikasi mapel dalam satu kelas di UI.
- **AC:** guru yang tidak mengajar mapel tidak muncul di dropdown.

### FE-D10 — Mapel `(P0)`
- [ ] CRUD `GET/POST/PUT/DELETE /admin/subjects`; hapus disabled + alasan.
- **AC:** perubahan langsung terlihat di form penautan.

### FE-D11 — Pengaturan sistem `(P0)`
- [ ] Muat `GET /admin/settings`; tampilkan key tersamar dari server (bukan `••••9401` statis).
- [ ] Simpan ambang/base URL/daftar model via `PUT`; validasi high > medium.
- [ ] Ganti API key via `PUT /admin/settings/ai-key`; jangan pernah menampilkan key penuh.
- [ ] "Uji koneksi" memanggil `POST /admin/settings/ai-test`; tampilkan status per model.
- **AC:** nilai tersimpan bertahan setelah refresh dan dipakai tugas baru.

### FE-D12 — Log audit `(P1)`
- [ ] `GET /admin/audit-logs` dengan filter aksi + paginasi server; ganti `auditRows`.
- [ ] Tampilkan aktor, aksi, target, waktu; tanpa konten pengerjaan.
- **AC:** filter dan halaman sesuai server.

### FE-D13 — Test panel admin `(P0)`
- [ ] Test: validasi form pengguna, password sementara hanya sekali, reset password, penautan guru-mapel, pengaturan.
- **AC:** minimal 5 test RTL lulus.

---

## 7. Epic E — Berbagi, Pembersihan, Kualitas

### FE-E1 — Profil nyata `(P0)`
- [ ] Hapus `profileByRole`; ambil dari `user`/`/auth/me` (nama, email, peran, kelas/mapel).
- [ ] Modal ganti password memanggil `POST /auth/change-password` dan menangani error.
- **AC:** profil akun berbeda menampilkan data berbeda.

### FE-E2 — Hapus kode mati `(P1)`
- [ ] Hapus `src/components/ui/*` (8 file JSX) dan `src/pages/UiPreview.jsx`; atau pindahkan preview ke rute dev-only bila masih dibutuhkan.
- [ ] Hapus `toast-context.js`, `lib/cn.js` bila tidak dipakai; konsolidasi ke `lib/cn` versi TS.
- [ ] Hapus aset tak terpakai (`assets/react.svg`, `vite.svg`) bila tidak dirujuk.
- **AC:** `npm run build` tetap sukses; tidak ada impor yatim.

### FE-E3 — TypeScript & lint bersih `(P0)`
- [ ] Pastikan `strict` aktif; tidak ada file `.jsx` di jalur aplikasi.
- [ ] Hilangkan `any` implisit, perbaiki 2 warning lint di `ReviewPage`.
- [ ] `npm run lint` 0 warning; `tsc --noEmit` bersih.
- **AC:** CI gagal bila ada error tipe/lint.

### FE-E4 — README & env `(P1)`
- [ ] Perbarui README: TypeScript, `VITE_API_BASE_URL`, cara menjalankan backend, akun demo, catatan keamanan demo (token di localStorage).
- [ ] Hapus klaim `?preview=1` yang tidak berlaku.
- **AC:** pengembang baru bisa menjalankan FE + BE dalam < 15 menit.

### FE-E5 — Audit bahasa & prinsip produk `(P0)`
- [ ] Sisir semua teks: tidak ada "plagiat/curang/skor AI/terbukti"; gunakan "indikator", "pola ini konsisten dengan".
- [ ] Pastikan catatan "Dibuat otomatis dari log. Bukan bukti plagiarisme…" konsisten di semua tempat yang relevan.
- [ ] Pastikan siswa tidak melihat indikator di halaman mana pun.
- **AC:** checklist teks lulus; screenshot tidak diperlukan.

### FE-E6 — Aksesibilitas `(P1)`
- [ ] Label eksplisit untuk semua input; `aria-label` pada tombol ikon.
- [ ] Focus trap + Escape pada modal; focus kembali ke pemicu.
- [ ] Kontras badge level memadai; navigasi keyboard untuk tab/modal.
- **AC:** audit manual keyboard untuk 5 alur utama.

### FE-E7 — QA responsif `(P1)`
- [ ] Uji 360 px, 768 px, 1024 px, 1440 px untuk login, workspace, monitoring, review, detail kelas.
- [ ] Perbaiki tabel/editor yang meluber; pastikan sidebar mobile menutup otomatis.
- **AC:** checklist per halaman lulus tanpa horizontal scroll yang tidak disengaja.

### FE-E8 — Setup test `(P0)`
- [ ] Pasang Vitest + `@testing-library/react` + `jsdom`; skrip `npm run test`, `npm run test:watch`.
- [ ] Mock `fetch` terpusat + helper render dengan router/auth palsu.
- **AC:** `npm run test` berjalan di CI.

### FE-E9 — Test inti `(P0)`
- [ ] API client (error mapping, 401), guard rute, session restore.
- [ ] Event logger: beforeinput, paste, delete, seq, flush, beacon.
- [ ] `replayText` dari event API.
- [ ] Workspace: consent, autosave, timer habis, submit gagal.
- [ ] Review: render metrik, replay, form nilai.
- [ ] Admin: validasi form + password sementara sekali tampil.
- **AC:** minimal 20 test; tidak ada snapshot besar yang rapuh.

### FE-E10 — E2E demo `(ops)`
- [ ] Playwright: login guru → buat & terbitkan tugas → login siswa → setujui → ketik/tempel → submit → guru nilai → siswa lihat hasil.
- **AC:** satu skrip berjalan headless terhadap backend lokal.

### FE-E11 — CI frontend `(P1)`
- [ ] Workflow: `npm ci`, `npm run lint`, `tsc --noEmit`, `npm run build`, `npm run test`.
- **AC:** PR gagal bila salah satu gagal.

### FE-E12 — Code splitting `(P1)`
- [ ] Lazy-load rute per peran + CodeMirror; pecah chunk > 500 kB.
- [ ] Pertahankan loading fallback yang sesuai desain.
- **AC:** bundle awal < 500 kB (warning hilang); navigasi tetap cepat.

### FE-E13 — Checklist demo manual `(P0)`
- [ ] Jalankan §18 no. 1–15 di browser (dua jendela: guru & siswa), catat di `docs/DEMO_CHECKLIST.md`.
- [ ] Pastikan tidak ada tombol yang memberi sukses palsu.
- **AC:** semua langkah P0 bisa diselesaikan tanpa data dummy.

---

## 8. P2 (Opsional — di luar definisi selesai)

- [ ] **Tampilan saran nilai/feedback AI** (guru tetap memutuskan).
- [ ] **Penjelas kode per soal.**
- [ ] **Ringkasan miskonsepsi kelas.**
- [ ] **Bank soal & pengacakan urutan soal.**

---

## 9. Urutan Pengerjaan yang Disarankan

1. **Fondasi:** FE-A1 → A2 → A3 → A14 → A10 → A4 → A5 → A9 → A11 → A12.
2. **Auth:** FE-A6 → A7 → A8 (backend BE-B1/B2 harus siap).
3. **Hapus dummy:** FE-A13 → E2.
4. **Siswa:** FE-B1 → B2 → B3 → B4 → B9 → B7 → B5 → B6 → B8 → B10 → B11 → B12 → B13.
5. **Guru:** FE-C1 → C2 → C3 → C4 → C5 → C6 → C7 → C8 → C9 → C10 → C11 → C12 → C15 → C16 → C13 → C14 → C17.
6. **Admin:** FE-D1 → D2 → D3 → D4 → D5 → D7 → D8 → D10 → D9 → D11 → D12 → D6 → D13.
7. **Penutup:** FE-E1 → E5 → E3 → E4 → E6 → E7 → E8 → E9 → E12 → E11 → E13.

> Catatan: **FE-B6 (event logger) adalah task paling berisiko.** Kerjakan lebih awal setelah workspace bisa memuat data, dan uji dengan event nyata sebelum membangun replay.

---

## 10. Definisi "Frontend Selesai"

- [ ] Tidak ada satu pun data contoh dari `app/data.ts`; semua layar memakai API.
- [ ] Login, ganti password, logout, pemulihan sesi, dan guard peran berjalan nyata.
- [ ] Siswa bisa menyetujui pencatatan, mengerjakan (dengan CodeMirror untuk kode/query), autosave, melihat peringatan tempel/tab, dan submit.
- [ ] Event `type/delete/paste/drop/blur/focus/tab_*` benar-benar terkirim dan sampai ke server.
- [ ] Guru bisa membuat/menerbitkan tugas, memantau, membuka replay & linimasa dari data nyata, melihat kemiripan & referensi AI, dan menilai.
- [ ] Admin bisa mengelola pengguna/kelas/mapel/penautan/pengaturan/audit tanpa data lokal.
- [ ] Level indikator dan CSV berasal dari server; tidak ada perhitungan indikator di frontend.
- [ ] Tidak ada tombol yang memberi umpan balik sukses palsu; kegagalan selalu terlihat.
- [ ] `npm run build`, `tsc --noEmit`, `npm run lint` (0 warning), dan `npm run test` hijau.
- [ ] README, `.env.example`, dan checklist demo diperbarui.
- [ ] Seluruh teks mengikuti prinsip bahasa netral brief §4.2; siswa tidak melihat indikator.

---

## 11. Hal yang Perlu Dikonfirmasi Sebelum Mulai

Task di atas memakai default berikut; ubah bila tim memutuskan lain.

| Isu | Default |
|---|---|
| Token disimpan di `localStorage`? | Ya, untuk demo; alternatif cookie httpOnly butuh perubahan backend |
| Akun demo ditampilkan di halaman login? | Hanya di mode `DEV`, memakai kredensial seed resmi |
| Edit soal setelah terbit? | Form mengunci soal bila server menyatakan `questions_locked` |
| Satu halaman untuk buat & edit tugas? | Ya, dua mode pada `CreateAssignmentPage` |
| Halaman preview komponen dipertahankan? | Tidak; dihapus (FE-E2) |
| E2E Playwright wajib? | Tidak; opsional (FE-E10) |
