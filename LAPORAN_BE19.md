# Laporan Implementasi BE-19

**Tanggal:** 11 November 2026  
**Task:** BE-19 — Gateway AI (`aigateway`) + Pengaturan Sistem  
**Status:** ✅ Selesai

---

## Ringkasan

Implementasi BE-19 diselesaikan sesuai spesifikasi di `TASKS_P1.md` (line 160–211):

1. Package `internal/pkg/aigateway` — klien HTTP OpenAI-compatible sebagai pintu tunggal seluruh pemanggilan AI backend (dipakai BE-23/24 dan seterusnya).
2. Tiga endpoint Pengaturan Sistem khusus admin: lihat, simpan, dan uji koneksi AI.
3. API key penyedia AI disimpan **terenkripsi** di database dan **tidak pernah** dikembalikan utuh oleh API mana pun.
4. Fallback ambang tempel untuk tugas baru (BE-08) kini membaca Pengaturan Sistem.

`go test ./...` lulus seluruhnya dengan MySQL (`TEST_MYSQL_DSN`) — 12 package `ok`.

---

## 1. Endpoint Pengaturan Sistem

Semua di grup admin (`requireAuth` + `RequireRoles("admin")`).

| Method | Path | Kegunaan |
|---|---|---|
| GET | `/api/v1/admin/settings` | baca pengaturan saat ini |
| PUT | `/api/v1/admin/settings` | simpan pengaturan |
| POST | `/api/v1/admin/settings/test-connection` | uji koneksi ke penyedia AI |

### Response settings (GET/PUT)

```json
{
  "ai_base_url": "https://openrouter.ai/api/v1",
  "ai_api_key_set": true,
  "ai_api_key_masked": "sk-…f4c2",
  "ai_models": ["m1", "m2", "m3", "m4", "m5"],
  "similarity_high": 90,
  "similarity_medium": 80,
  "paste_high": 70,
  "paste_medium": 30,
  "updated_at": "2026-11-11T08:00:00Z",
  "updated_by_name": "Administrator"
}
```

- API key hanya muncul sebagai `ai_api_key_set` (bool) dan `ai_api_key_masked` (3 karakter awal + `…` + 4 terakhir; kunci < 8 karakter seluruhnya jadi `•••`).
- Nilai default bila belum pernah diatur: similarity 90/80, paste 70/30; `ai_base_url` kosong, `ai_api_key_set` false, `ai_models` `[]`.
- `updated_at`/`updated_by_name` diambil dari baris pengaturan yang **terakhir diubah**; `updated_by` menyimpan **ID profil Admin** (bukan ID akun User) karena JWT hanya membawa User.ID.

### Validasi (PUT) & kode error

| HTTP | Kode | Penyebab |
|---|---|---|
| 400 | `VALIDATION_ERROR` | body bukan JSON |
| 400 | `URL_INVALID` | base URL kosong / bukan `http(s)://` / tidak bisa di-parse |
| 400 | `MODEL_LIST_INVALID` | model bukan tepat 5, ada yang kosong atau dobel |
| 400 | `SIMILARITY_RANGE_INVALID` | ambang di luar 0–100 atau high ≤ medium |
| 400 | `PASTE_RANGE_INVALID` | idem untuk ambang tempel |
| 400 | `AI_NOT_CONFIGURED` | uji koneksi saat pengaturan belum lengkap |

`ai_api_key` kosong pada PUT berarti **kunci lama tetap dipakai** — admin tidak perlu mengetik ulang key setiap kali menyimpan.

### Uji koneksi (POST test-connection)

- Mengirim pesan kecil `"Balas satu kata: siap"` ke **model pertama** dengan timeout pendek (15 s), mengukur latency.
- **Sukses:** HTTP 200 `data{ok:true, latency_ms, message}`.
- **Gagal saat mencoba:** tetap HTTP 200 dengan `success=false`, `data{ok:false, latency_ms, message}`, dan kode penyebab di field `error`: `AI_CONNECT_FAILED`, `AI_AUTH_FAILED`, `AI_TIMEOUT`. Alasannya: supaya halaman admin tetap mendapat `ok`/`latency_ms`/`message` lengkap untuk ditampilkan.
- **Belum lengkap sama sekali** (base URL / key / model kosong): `400 AI_NOT_CONFIGURED`.

---

## 2. Package `internal/pkg/aigateway`

Klien HTTP OpenAI-compatible, tidak hardcode penyedia mana pun:

- `Chat(cfg, model, system, user, timeout)` → `POST {base_url}/chat/completions`, header `Authorization: Bearer <key>`, body `{model, messages:[system,user]}`. Timeout default panggilan fitur 60 s.
- `Config{BaseURL, APIKey, Models}` + `IsComplete()` (semua tiga terisi).
- `ChatWithFallback(cfg, ...)` mencoba daftar model berurutan; kegagalan **auth/timeout/konfigurasi** berhenti seketika, kegagalan model tunggal (mis. server 500) mencoba model berikutnya.
- Error domain: `ErrNotConfigured`, `ErrConnectFailed`, `ErrAuthFailed`, `ErrTimeout` — pesan error di-sanitize sehingga **API key tidak pernah muncul** di log/error.
- Konfigurasi dibaca dari tabel `SystemSetting` lewat `SystemSettingService.AIConfig()`; `AI_NOT_CONFIGURED` bila belum lengkap.

Semua perilaku diuji dengan server tiruan `httptest` — `go test ./...` tidak butuh internet.

---

## 3. Enkripsi API Key

Package baru `internal/pkg/crypt`:

- **AES-256-GCM penuh** dengan nonce acak (dua enkripsi nilai sama menghasilkan cipher berbeda).
- Nilai tersimpan diberi prefix `enc:v1:`; nilai tanpa prefix (plaintext lama) tetap terbaca lewat passthrough di `Decrypt` — migrasi tanpa drama.
- Kunci dari env `APP_ENCRYPTION_KEY` (ditambah di `.env.example`, `config.go`, dan blok `.env` di `PANDUAN_RUN_PROJECT.md` A.3).
- **`APP_ENCRYPTION_KEY` kosong = API key disimpan plaintext** (graceful untuk development); aturan "tidak pernah dikembalikan utuh oleh API" tetap berlaku.
- Baris `ai_api_key` ditandai `is_secret = true` di tabel `SystemSetting`.
- Jika kunci enkripsi berubah dan dekripsi gagal, kunci AI dianggap **belum dipasang** (`ai_api_key_set` false) — admin mengisinya lagi; tidak ada nilai rusak yang bocor.

---

## 4. Cache Pengaturan

- Isi settings ditahan di memori ± 60 detik (`settingsCacheTTL`) supaya pemanggilan AI berikutnya tidak membaca tabel setiap kali.
- `Update` membuang cache segera setelah tersimpan, dan menyusun respons langsung dari baris yang baru disimpan (tidak membaca ulang, cache tetap kosong).
- Diuji dengan repo pembungkus penghitung: Get kedua memakai cache, Get setelah Update membaca tabel lagi.

---

## 5. Integrasi BE-08 — Fallback Ambang Tugas Baru

- `gormTeacherRepository.GetAssignmentDefaults` kini membaca `paste_high`/`paste_medium` dari `SystemSetting` (fallback 70/30, dengan validasi `0 < high ≤ 100` dan `medium < high`).
- `teacherService.CreateAssignment`: ambang tempel bersifat **opsional** — bila guru tidak mengisinya (keduanya 0), server memakai ambang dari Pengaturan Sistem; pengisian eksplisit tetap menimpa.
- Validasi `high > medium` tetap berjalan pada nilai hasil fallback.
- Efeknya: admin mengatur ambang default satu tempat (3. Guru di Bruno memakai nilai default 70/30 sampai admin mengubahnya).

---

## 6. Testing

| File | Isi |
|---|---|
| `internal/pkg/crypt/crypt_test.go` | roundtrip, prefix `enc:v1:`, passthrough plaintext, kunci salah gagal, cipher rusak gagal, nonce acak |
| `internal/pkg/aigateway/aigateway_test.go` | `httptest`: path & header benar, sukses, `IsComplete`, auth gagal, connect gagal (500 & server mati), timeout, error tak memuat API key, fallback model |
| `internal/service/system_setting_service_test.go` | default 90/80/70/30, masking, update tanpa key tidak mengubah key, tersimpan terenkripsi & terbaca kembali, 8 kasus validasi, `TestConnection` (4 skenario via `chat` injeksi), cache diisi/dibuang, `PasteDefaults`, dekripsi gagal saat kunci berubah |
| `internal/handler/admin_settings_handler_test.go` | 3 handler: sukses, mapping 4 kode validasi, uji koneksi 200 `success=false` tetap membawa latency, tidak ada `ai_api_key` mentah di respons |
| `internal/router/admin_settings_routes_test.go` | route-level: 401 tanpa token, 403 guru/siswa, 200 admin (3 endpoint) via `NewWithAdminSettings` |
| `internal/service/teacher_service_settings_fallback_test.go` | ambang fallback dipakai saat kosong, isi eksplisit menimpa, validasi tetap jalan |

`go test ./...` (dengan `TEST_MYSQL_DSN=root:@tcp(127.0.0.1:3306)/`): semua `ok`, termasuk test integrasi repository (±48 s) dan router `TestCoreFlow_Integration`.

---

## 7. Keputusan Implementasi

1. **Enkripsi AES-GCM penuh** (bukan varian §3.3 no.4) — disetujui user.
2. **`APP_ENCRYPTION_KEY` kosong = simpan plaintext**, graceful; "tidak pernah dikembalikan utuh" tetap berlaku — disetujui user.
3. **Ambang paste pada CreateAssignment bersifat opsional** dengan fallback ke Pengaturan Sistem bila keduanya 0 — disetujui user.
4. Nilai terenkripsi diberi prefix `enc:v1:`; plaintext lama tetap terbaca (passthrough).
5. `ai_models` disimpan sebagai JSON array di satu baris `SystemSetting`.
6. `SystemSetting.UpdatedBy` = **Admin.ID**; JWT membawa User.ID → tulis lewat `GetAdminByUserID`, baca nama lewat `GetAdminByID`.
7. Uji koneksi gagal → **HTTP 200 `success=false`** dengan `data{ok:false, latency_ms, message}` + kode di field `error`; hanya `AI_NOT_CONFIGURED` yang 400.
8. `TestConnection` memakai field `chat` service yang bisa diinjeksi (bukan `aigateway.ChatWithFallback` langsung) supaya bisa diuji tanpa internet; fallback antar-model hidup di `chatFirstAvailable` service.
9. `ai_api_key_set` false bila dekripsi gagal (kunci enkripsi berubah).

---

## 8. File yang Berubah/Dibuat

**Baru:**
- `backend/internal/pkg/crypt/crypt.go` + `crypt_test.go`
- `backend/internal/pkg/aigateway/aigateway.go` + `aigateway_test.go`
- `backend/internal/repository/system_setting_repository.go`
- `backend/internal/service/system_setting_service.go` + `system_setting_service_test.go`
- `backend/internal/service/teacher_service_settings_fallback_test.go`
- `backend/internal/dto/system_setting.go`
- `backend/internal/handler/admin_settings_handler.go` + `admin_settings_handler_test.go`
- `backend/internal/router/admin_settings_routes_test.go`
- `bruno/LearnTrace API/2. Admin/2.7 Pengaturan Sistem/` (folder.yml + 3 request)
- `LAPORAN_BE19.md` (file ini)

**Diubah:**
- `backend/internal/router/router.go` — wiring settings, route grup admin, `NewWithAdminSettings`, `newWithHandlersAndClass` 9 handler
- `backend/internal/config/config.go` + `backend/.env.example` — `APP_ENCRYPTION_KEY`
- `backend/internal/service/teacher_service.go` + `backend/internal/repository/teacher_repository.go` — fallback ambang BE-08
- `backend/internal/router/student_activity_routes_test.go`, `workspace_monitoring_routes_test.go` — param `nil` tambahan
- `PANDUAN_RUN_PROJECT.md` — blok `.env` A.3 dan bagian 5 (ringkasan 66 route)
