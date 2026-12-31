# API-CONVENTIONS.md — Kontrak umum AFMS API

Berlaku untuk **semua** endpoint. Dokumen endpoint per modul (`docs/endpoints/NN-*.md`) hanya menulis hal yang spesifik; sisanya mengikuti berkas ini.

Klien utama: aplikasi Android **AFMS Mobile** (spesifikasi di `../../docs/spec/`). Website AFMS memakai API yang sama; fitur khusus web (void, adjustment, master data, tutup periode, dll.) **di luar cakupan desain ini** dan ditandai *web-only* bila disinggung.

## 1. Dasar

| Hal | Aturan |
|---|---|
| Base path | `/v1` (versi mayor di path; perubahan tak kompatibel → `/v2`) |
| Format | JSON UTF-8; `Content-Type: application/json` (kecuali unggah berkas: `multipart/form-data`) |
| Penamaan path | bahasa Inggris, `kebab-case`, jamak: `/v1/sales-orders/{id}` |
| Penamaan field | bahasa Inggris, `snake_case` |
| Nilai enum | bahasa Inggris, `snake_case` huruf kecil (`partially_paid`). **Label Indonesia ada di aplikasi** (lihat `STATUS-ENUM.md` di spesifikasi); API tidak mengirim label status |
| Pesan untuk pengguna | **Bahasa Indonesia**, dikirim server di `error.message` / `fields[].message` / `warnings[].message`, memakai kalimat persis dari spesifikasi layar |
| Field kosong | `null` untuk “belum ada nilai”; field yang **tidak boleh dilihat** peran tersebut **tidak dikirim sama sekali** (bukan `null`) — lihat §8 |
| Field tak dikenal di request | ditolak `400 bad_request` (decoder ketat) |

## 2. Tipe data

| Jenis | Bentuk di JSON | Contoh | Catatan |
|---|---|---|---|
| ID | string UUID v7 | `"0193a1c2-7b1e-7c3a-9f0e-2a6d5b1c4e77"` | field `id`, rujukan `*_id` |
| Nomor dokumen | string | `"INV-2026-11-0009"` | field `number`; **selalu dibuat server**, tidak pernah dikirim klien |
| Eartag | string | `"DMB-0142"` | field `eartag` |
| Uang | integer rupiah (int64) | `3850000` | sufiks `_amount` / `_price`; tidak ada desimal, tidak ada float |
| Bobot | integer **gram** (int64) | `38500` (= 38,5 kg) | sufiks `_weight_g`; klien menampilkan kg 1 desimal |
| Kuantitas lain (stok, jumlah) | string desimal | `"12.5"` | sufiks `_qty`, disertai `unit` (`kg`, `pcs`, `set`, `ekor`, `karung`, `paket`) |
| Persen / skor / ADG | number | `29.7`, `86`, `0.116` | hanya untuk tampilan; tidak dipakai menghitung uang |
| Tanggal | string `YYYY-MM-DD` | `"2026-11-13"` | tanggal kalender farm (`Asia/Jakarta`) |
| Waktu | string RFC 3339 dengan offset | `"2026-11-13T10:42:00+07:00"` | sufiks `_at` |
| Periode bulan | string `YYYY-MM` | `"2026-10"` | |
| Boolean | `true` / `false` | | awalan `is_` / `has_` / `can_` |
| Terbilang | string | `"delapan juta enam ratus ribu rupiah"` | dibuat server (`amount_in_words`) |

## 3. Header

| Header | Arah | Wajib | Isi |
|---|---|---|---|
| `Authorization: Bearer <access_token>` | req | semua kecuali `/v1/auth/login`, `/v1/auth/refresh`, `/v1/health`, `/v1/meta` | token akses |
| `X-Farm-Id` | req | semua endpoint berlingkup farm (semua kecuali `auth`, `me`, `farms`, `meta`, `health`) | UUID farm aktif; pengguna harus terdaftar di farm itu, selain itu `403 farm_forbidden` |
| `X-App-Version` | req | ya (klien mobile) | `1.0.0`; di bawah versi minimum → `426 upgrade_required` |
| `X-App-Platform` | req | ya | `android` \| `web` |
| `Accept-Language` | req | tidak | `id` (bawaan) \| `en` — bahasa pesan |
| `Idempotency-Key` | req | **wajib** pada endpoint bertanda 🔁 | UUID per percobaan aksi (§7) |
| `X-Request-Id` | req/res | tidak / ya | bila klien tidak mengirim, server membuat; selalu dikembalikan dan dicatat di log |
| `Retry-After` | res | pada `429`, `503` | detik |
| `Idempotent-Replayed: true` | res | saat respons diputar ulang | |

## 4. Amplop respons

**Satu objek**
```json
{ "data": { "id": "…", "number": "INV-2026-11-0009" } }
```

**Daftar**
```json
{
  "data": [ { "id": "…" } ],
  "page": { "next_cursor": "eyJpZCI6…", "has_more": true, "total": 42 },
  "summary": { "total_amount": 312400000 }
}
```
- `page.total` = jumlah seluruh butir yang cocok dengan saringan (untuk teks `Menampilkan 10 dari 42 …`).
- `summary` = angka ringkasan layar (strip/kartu KPI); isinya ditulis per endpoint. Dihitung server untuk saringan periode yang sama; tiap endpoint menyebut apakah `summary` ikut saringan status/pencarian atau tidak.

**Aksi berhasil tanpa isi**: `204 No Content`.

**Peringatan tanpa menggagalkan** (mis. bobot janggal tetapi tersimpan):
```json
{ "data": { "id": "…" }, "warnings": [ { "code": "weight_unusual", "message": "…" } ] }
```

**Aksi yang diizinkan pada sumber daya** — setiap objek detail (dan butir daftar yang punya tombol) memuat:
```json
"allowed_actions": ["edit", "submit", "record_payment"]
```
Aplikasi menampilkan tombol **hanya** bila aksinya ada di daftar ini (hasil gabungan izin pengguna × status dokumen × aturan bisnis). Nama aksi ditulis per endpoint.

## 5. Daftar: paging, saringan, urutan

| Parameter | Arti |
|---|---|
| `limit` | 1–100, bawaan 20 |
| `cursor` | nilai `page.next_cursor` dari respons sebelumnya (opak) |
| `q` | kata pencarian (kolom yang dicari ditulis per endpoint) |
| `period` | `today` \| `this_week` \| `this_month` \| `last_month` \| `this_year` \| `all` \| `custom` |
| `from`, `to` | `YYYY-MM-DD`, wajib bila `period=custom` |
| `status` | nilai enum; boleh dipisah koma untuk beberapa nilai |
| `sort` | nama field, awalan `-` untuk menurun; bawaan ditulis per endpoint |

Saringan lain (`pen_id`, `customer_id`, …) ditulis per endpoint. Urutan bawaan daftar transaksi: terbaru di atas.

## 6. Galat

```json
{
  "error": {
    "code": "validation_failed",
    "message": "Ada isian yang belum benar.",
    "fields": [
      { "field": "amount", "code": "required", "message": "Nominal wajib diisi dan lebih dari 0." }
    ],
    "request_id": "0193a1c2-…"
  }
}
```
- `message` siap ditampilkan (banner). `fields` hanya ada pada galat validasi; `field` memakai nama field request (titik untuk bersarang: `items.0.price`).
- Aplikasi memetakan **kode HTTP + `error.code`**, bukan teks pesan.

| HTTP | `error.code` | Kapan | Tampilan di aplikasi |
|---|---|---|---|
| 400 | `bad_request` | JSON rusak, field tak dikenal, parameter salah bentuk | banner |
| 401 | `invalid_credentials` | login: email/password salah | galat login 401 |
| 401 | `unauthenticated` | token tidak ada / kedaluwarsa / dicabut | coba refresh sekali → layar *Sesi berakhir* |
| 403 | `account_inactive` | login: akun nonaktif | galat login 403 |
| 403 | `password_change_required` | password sementara belum diganti (`01` §5.24); di Android juga dijawab saat login | akhiri sesi, tampilkan `message` di layar login |
| 403 | `forbidden` | izin tidak cukup | layar *Tidak memiliki akses* |
| 403 | `farm_forbidden` | pengguna bukan anggota farm di `X-Farm-Id` | sama |
| 404 | `not_found` | sumber daya tidak ada **atau** di luar farm/hak pengguna | layar *Data tidak ditemukan* |
| 409 | `state_conflict` | aksi tidak berlaku untuk status saat ini | banner + muat ulang |
| 409 | `stale_version` | `version` tidak cocok (diubah orang lain) | banner + muat ulang |
| 409 | `idempotency_in_progress` | kunci yang sama masih diproses | coba lagi setelah `Retry-After` |
| 409 | `duplicate` | melanggar keunikan (mis. eartag sudah ada) | galat field |
| 422 | `validation_failed` | isian tidak lolos validasi | galat per field |
| 422 | `period_closed` | tanggal jatuh di periode akuntansi yang ditutup | banner + field tanggal |
| 422 | `insufficient_stock` | stok tidak cukup / akan minus | banner / field |
| 422 | `out_of_range` | nilai di luar batas bisnis (mis. bobot) | galat field |
| 422 | `reference_not_found` | rujukan di body tidak ditemukan (mis. eartag) | galat field |
| 426 | `upgrade_required` | versi aplikasi tidak didukung | layar *Aplikasi perlu diperbarui* |
| 429 | `rate_limited` | terlalu banyak permintaan / percobaan login | hitung mundur dari `Retry-After` |
| 500 | `internal` | galat tak terduga | layar *Server tidak dapat dihubungi* |
| 503 | `maintenance` | pemeliharaan | layar *Sedang pemeliharaan* |

Kode `fields[].code` baku: `required`, `invalid`, `too_long`, `too_small`, `too_large`, `not_found`, `not_allowed`, `duplicate`, `out_of_range`.

Server **tidak pernah** membocorkan keberadaan data lintas farm: sumber daya milik farm lain → `404`, bukan `403`.

## 7. Idempotensi & konkurensi

- Endpoint bertanda 🔁 (semua `POST` yang membuat data atau mengubah status) **wajib** menerima `Idempotency-Key`. Tanpa header → `400 bad_request`.
- Server menyimpan (kunci, pengguna, method, path, hash body) + respons selama **24 jam**. Permintaan ulang dengan kunci dan body sama → respons yang sama + `Idempotent-Replayed: true`. Kunci sama dengan body berbeda → `422 validation_failed` (`code: idempotency_key_reused`).
- Aplikasi membuat satu kunci per **percobaan form** dan memakainya ulang saat mengirim ulang karena galat jaringan.
- Pembaruan (`PATCH`) mengirim `version` (integer dari respons detail). Tidak cocok → `409 stale_version`.
- Semua mutasi berjalan dalam satu transaksi database; penomoran dokumen memakai tabel urutan per (farm, awalan, tahun, bulan) dengan kunci baris.

## 8. Keamanan, sesi, dan izin

- **Token**: `access_token` opak (acak 256-bit, disimpan ter-hash di server), umur 15 menit; `refresh_token` opak, umur 30 hari, **dirotasi** setiap refresh (token lama dicabut; pemakaian ulang token lama mencabut seluruh sesi). Logout mencabut sesi.
- **Izin**: string `domain.action` (`livestock.view`, `sales.*`, `*`) — daftar dan aturan pencocokannya identik dengan `RBAC.md` di spesifikasi aplikasi. Tiap endpoint menyebut **satu izin minimum** di kolom *Izin*. Izin dihitung per farm (peran pengguna bisa berbeda antar farm).
- **Penyembunyian nilai uang**: field bertanda 💰 hanya dikirim bila pengguna punya `finance.view` (atau izin lain yang disebut endpoint). Tanpa izin, field **dihilangkan dari JSON**. Ini berlaku juga untuk hasil pencarian, notifikasi, dan laporan. Pengguna tanpa izin tidak boleh bisa menyimpulkan nilainya dari field lain.
- **Lingkup data**: semua query difilter `farm_id` dari `X-Farm-Id`. Peran berlingkup-diri (mis. ABK melihat tugas/performa sendiri) ditulis per endpoint sebagai *lingkup*.
- **Pembatasan laju**: login 5 percobaan/menit per (email, IP) → `429` + `Retry-After: 60`; endpoint lain 120 permintaan/menit per pengguna.
- **Audit**: setiap mutasi dicatat (siapa, kapan, farm, aksi, id sumber daya, ringkasan perubahan, `request_id`). Log aplikasi tidak memuat data pribadi customer maupun nominal.
- **Transport**: hanya HTTPS. Unduhan berkas memakai URL bertanda tangan berumur pendek (≤ 5 menit).

## 9. Berkas

- **Unggah**: `POST /v1/uploads` (`multipart/form-data`: `file`, `purpose`) → `{ "data": { "id": "…", "content_type": "image/jpeg", "size": 183422 } }`. `purpose`: `task_proof` \| `payment_proof` \| `livestock_document` \| `mortality_proof` \| `employee_photo` \| `delivery_proof`. Batas: gambar JPEG/PNG/WebP ≤ 5 MB, PDF ≤ 10 MB. ID unggahan lalu dirujuk di body endpoint lain (`photo_upload_id`). Unggahan yang tidak dirujuk dihapus setelah 24 jam.
- **Dokumen PDF** (nota, invoice, kwitansi, surat jalan, slip gaji): `GET /v1/documents/{type}/{id}` → URL bertanda tangan + nama berkas (rinci di `endpoints/01-…`). PDF dibuat server.
- **Ekspor laporan**: dibuat server, respons URL bertanda tangan.

## 10. Daftar pilihan (lookup)

Semua pemilih di aplikasi memakai pola yang sama: `GET /v1/lookups/{name}?q=&limit=&cursor=` → `{ "data": [ { "id": "…", "label": "Kandang 2", "sublabel": "4 blok", "disabled": false } ], "page": {…} }`. Nama lookup dan parameter tambahannya ditulis di dokumen modul pemiliknya.

## 11. Ketentuan tambahan (hasil penyelarasan dokumen modul)

- **Pengecualian 🔁**: `POST /v1/auth/login|refresh|logout` tidak memakai `Idempotency-Key` (tiap login adalah sesi baru; refresh dan logout aman diulang). Aksi yang secara alami idempoten (`…/notifications/{id}/read`, `read-all`) juga tidak. Semua `POST` lain yang membuat data atau mengubah status wajib 🔁.
- **`GET /v1/health` dan `GET /v1/meta`** tidak pernah membalas `426` maupun `503 maintenance`, agar Splash dan pemantau bisa membaca status. `health` membalas `{ "data": { "status": "ok" | "unavailable" } }` (200 / 503) tanpa amplop galat.
- **`sort` bernama**: selain nama field, endpoint boleh mendefinisikan nilai bernama (`fefo`, `fifo`, `newest`, `largest_receivable`) bila urutannya gabungan beberapa kolom; nilainya ditulis di dokumen endpoint.
- **`meta` pada lookup**: respons lookup boleh memuat objek `meta` di samping `data` untuk informasi satu-kali (mis. ringkasan stok satuan) — bukan untuk data per butir.
- **`unit`**: daftar di §2 ditambah `pack`. Daftar satuan lengkap adalah master data; nilai di §2 hanya yang dipakai layar mobile.
- **`{id}` bukan UUID** diperbolehkan untuk sumber daya berkatalog tetap: laporan memakai slug (`/v1/reports/{id}` = `invoice-report`), performa memakai `employee_id` dengan `?month=`.
- **`error.message` galat global** = judul + pesan layar AFMS-014 digabung (mis. `Sesi Anda berakhir. Demi keamanan, silakan masuk kembali untuk melanjutkan.`); aplikasi tetap memetakan dari `error.code`.
- **`role_code`** bernilai `snake_case` (`farm_manager`, `super_admin`, `cold_storage`) — hanya untuk label dan pemilihan varian beranda; otorisasi selalu dari `permissions[]`.
- **Izin di luar daftar `RBAC.md`**: dokumen modul memakai beberapa izin `domain.manage` / `domain.approve` yang di data contoh hanya tercakup lewat wildcard `domain.*`, dan satu izin yang benar-benar baru. Daftarnya di `PERMISSIONS.md`; semuanya perlu disahkan sebelum implementasi.

## 12. Templat dokumen endpoint

Setiap `docs/endpoints/NN-*.md` berurutan:

1. **Cakupan** — ID layar `AFMS-NNN` / kode `P-NN` yang dilayani.
2. **Indeks endpoint** — satu tabel dengan kolom **persis**: `| Method | Path | Izin | Layar | Handler | 🔁 |` (kolom terakhir berisi `🔁` atau kosong). `Handler` berbentuk `modul.NamaFungsi`.
3. **Enum** — nilai enum modul + label Indonesia yang dipakai aplikasi.
4. **Skema** — tiap objek sebagai tabel `| Field | Tipe | Keterangan |`; field uang ditandai 💰.
5. **Endpoint** — per endpoint: query/body (tabel field + validasi + pesan galat persis), contoh respons ringkas, tabel galat khusus, aturan bisnis, `allowed_actions`.
6. **Asumsi & pertanyaan** — hal yang tidak dinyatakan spesifikasi layar dan diputuskan di sini (ditandai ⚠).
