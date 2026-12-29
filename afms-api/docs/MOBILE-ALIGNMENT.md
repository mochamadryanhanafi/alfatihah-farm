# Kecocokan API (as built) ↔ aplikasi Android

Dibuat 2 Des 2026 dari pemeriksaan terhadap **biner API nyata di PostgreSQL** (bukan harness uji). Ditujukan bagi tim yang membangun aplikasi Android dari `docs/spec/` dan `dummy-data/`. Dokumen ini **tidak mengubah** `docs/spec/`; hanya mencatat apa yang perlu disesuaikan.

## 1. Kesimpulan

**Bentuk respons API cocok dengan `dummy-data/` — tidak ada perubahan struktural yang wajib di aplikasi.** Yang perlu disesuaikan hanya konvensi klien (§3), beberapa perilaku yang berbeda dari asumsi spesifikasi (§4), dan beberapa berkas contoh yang keliru (§5). Keputusan produk yang masih terbuka ada di §6.

| Pemeriksaan | Hasil |
|---|---|
| Respons GET: kunci + tipe tiap field vs berkas dummy | **712 dari 719 berkas bersih (99%)** setelah data dibuat lewat API; 4 peran + peran uji tambahan |
| Respons POST pembuatan (201) vs berkas dummy | **30 dari 30 bersih** |
| Dokumen PDF (`/v1/documents/*`), performa, lookup berparameter, prefill | semuanya bersih (dicek manual dengan ID nyata) |
| Varian galat (berkas ber-`error`, 116) | tidak dibandingkan otomatis; di-spot-check (409 slip belum siap, 403 ABK) |

Metode: `node mobile-compare` (skrip sementara, tidak disimpan di repo) memetakan tiap berkas dari tabel README folder dummy ke `METHOD path`, memanggil API nyata dengan 4 peran, lalu membandingkan **kunci dan tipe** (nilai diabaikan; `null` cocok dengan tipe apa pun). Sebuah field dihitung "hilang" hanya bila tidak ada pada **semua** kandidat data nyata.

## 2. Selisih yang ditemukan

| # | Selisih | Arah | Dampak mobile | Tindakan |
|---|---|---|---|---|
| 1 | `GET /v1/receipts/{id}`: `payments[].receipt` (DocRef) tidak dikirim bila data hanya punya pembayaran lama | API ↔ dummy | Kecil: setelah ada pembayaran baru field terkirim (terverifikasi) | Pastikan parser menerima field ini opsional |
| 2 | `GET /v1/lookups/payment-methods` tidak punya `page` dan `sublabel`; mengirim `is_default: true` pada Transfer | dummy salah | Tidak ada | **Perbaiki dummy** (kontrak 01 §5.9: daftar tetap, tanpa paging) |
| 3 | `delivery-notes.prefill.json`: item "DMB-0120 · Betina Muda" dengan subtitle "Garut · Jantan" | dummy salah | Tidak ada | Perbaiki dummy |
| 4 | Kunci kolom 5 laporan berbeda dari dummy: `invoices` (dummy `po_number, discount, tax, outstanding` ↔ API `customer_po, extra, balance`), `weighing-log` (dummy `animal_code, session, operator, device` ↔ API `officer`), `expenses` (API tambah `pen, source`), `feed-purchases` (dummy `quantity, total` ↔ API `qty, amount, invoice_no, category, payment_status, pen`), `audit-trail` (dummy `ref` ↔ API `label`) | dummy ↔ API | Kecil: penampil laporan berbasis `columns[].key` dari respons, bukan kunci tetap | **Putuskan**: samakan dummy ke API (disarankan) atau API ke dummy |
| 3a | API mengirim field **tambahan** yang tidak ada di dummy: `received_count/remaining_count/received_at` (mutasi), `cancellation` (SO), `void` (surat jalan), `allowed_actions` lebih banyak, `version`/`revision` (invoice), `items[].id` (invoice) | API ⊃ dummy | **Wajib**: parser harus mengabaikan kunci tak dikenal (`ignoreUnknownKeys = true`) | Atur di konfigurasi serializer |
| 4 | `GET /v1/home`: varian dipilih dari **kode peran tetap** (`super_admin`, `farm_manager`/`management`/`auditor` → `manager`, `finance`, `abk`→`staff`, `cold_storage`); `home_variant` yang disimpan pada peran **diabaikan** untuk peran kustom (jatuh ke `manager`) | API ≠ kontrak | Kecil bila produksi memakai kode peran baku; berisiko untuk peran kustom | Backend: pakai `home_variant` peran (usulan), atau dokumentasikan |
| 5 | `delivery-notes` `destination_city` diisi dari kota customer, bukan dari `destination` yang dikirim | API | Kecil | Perlu keputusan produk (disengaja?) |

## 3. Konvensi yang wajib dipenuhi klien (terverifikasi di server)

- **`X-Farm-Id` wajib** pada semua permintaan kecuali `/v1/auth/*`, `/v1/me`, `/v1/farms`, `/v1/meta`, `/v1/health`. Tanpa header → `400`. Farm yang bukan keanggotaan → `403 farm_forbidden`. Daftar farm + izin per farm: `GET /v1/me` → `data.farms[].permissions`.
- **`Authorization: Bearer <access_token>`**. Token **buram** (bukan JWT), akses berlaku **900 dtk**, refresh ±30 hari dengan **rotasi** dan toleransi 30 dtk untuk refresh paralel. Tanpa token → `401` pada semua rute non-publik (terverifikasi 300 rute).
- **`Idempotency-Key` wajib** pada semua `POST` bertanda 🔁 (hampir semua yang menulis). Satu kunci per **percobaan logis**; pakai ulang kunci yang sama saat mengirim ulang setelah timeout. Balasan ulang membawa `Idempotent-Replayed`. Kunci sama dengan isi berbeda → `422 idempotency_key_reused`.
- **`X-App-Version`**: di bawah `min_version` (dari `GET /v1/meta`) → `426 upgrade_required`. `meta` dan `health` tidak pernah 426/503.
- **Penanganan galat** (`error.code`): `401` refresh lalu ulang, `403 forbidden`, `404 not_found`, `409 state_conflict|stale_version|duplicate`, `422 validation_failed` (+`fields[]`), `429` (+`Retry-After`), `503 maintenance`. Aksi tombol mengikuti `allowed_actions` bila ada.
- **`Cache-Control: no-store`** kini dikirim pada seluruh `/v1/*` (jangan mengandalkan cache HTTP untuk data).
- **Unggahan** (`POST /v1/uploads`, multipart, field `purpose` + `file`): gambar JPEG/PNG/WebP ≤ 5 MB, PDF ≤ 10 MB (khusus tujuan yang mengizinkan PDF); metadata EXIF **dibuang server**. `purpose` mobile: `task_proof`, `payment_proof`, `livestock_document`, `mortality_proof`, `employee_photo`, `delivery_proof`.
- **URL berkas** (PDF dokumen, ekspor, foto) bertanda tangan dan berlaku **±5 menit**: jangan disimpan; minta ulang saat dibutuhkan.
- **ABK tidak pernah menerima rupiah** pada respons mana pun (terverifikasi pada matriks 300 rute × 4 peran). Field uang hilang, bukan `0`/`null`.

## 4. Perilaku yang berbeda dari asumsi spesifikasi mobile

| Topik (spec `ARCHITECTURE.md` §9) | Kenyataan di API |
|---|---|
| **2. Skema auth** | Token buram + refresh berotasi; `GET /v1/me` mengembalikan `farms[]` dan `permissions[]`; pembatas laju login (`429` + `Retry-After`). |
| **5. Offline** | **Tidak ada dukungan offline** di server. `Idempotency-Key` membuat percobaan ulang aman, tetapi tidak ada antrean/sinkronisasi. Sesuai default spesifikasi (tanpa antrean offline). |
| **7. Ekspor laporan** | Dibuat **server** (CSV/XLSX/PDF) lewat `POST /v1/reports/{id}/exports` → URL bertanda tangan; laporan besar lewat job (`/export-jobs`, `GET /v1/jobs/{id}`). Penampil menampilkan ≤ 500 baris dengan `is_truncated`; batas 200.000 baris per laporan. |
| **8. Notifikasi push (FCM)** | **Belum ada.** Hanya daftar dalam aplikasi (`GET /v1/notifications`, `/unread-count`). Pengirim outbox/FCM belum dibuat — keputusan produk. |
| **Satuan jasa aqiqah & pupuk** (`rinci/09`: "dihitung per karung", "Jumlah karung") | **Tidak tetap** (23 Des 2026): diatur di Master Data. Label form dan kartu memakai `unit` dari `GET /v1/services/catalog`, `items[].unit`, dan `summary.*.quantities`, bukan teks `karung`/`ekor` di aplikasi. |
| **9. Multi-farm** | **Didukung** (header `X-Farm-Id`, `GET /v1/farms`). Peran bisa berbeda per farm. |
| **10. Bahasa Inggris** | **Pesan galat dari server selalu Indonesia**: `Accept-Language: en` didokumentasikan di kontrak tetapi **tidak diimplementasikan** (terverifikasi). Terjemahan EN harus dilakukan klien dengan memetakan `error.code` ke string lokal; pesan per-field (`fields[].message`) tetap Indonesia. Pengaturan `language` pengguna (`PATCH /v1/me`) hanya disimpan. |
| **4/6. Izin `management`, `cold-storage`, `auditor`** | Belum didefinisikan resmi. Peran bisa dibuat lewat `/v1/roles` (izin dipilih admin). Kode peran bawaan yang dikenali beranda: `management`/`auditor` → varian `manager`; `cold_storage` → varian `cold_storage`. |
| **1. Base URL & versi** | `GET /v1/meta` (publik): `server_version`, `app.android.{min_version,latest_version,store_url}`, `maintenance`, `web_url`, `privacy_policy_url`. |
| **README Q15 Kelola di Web** | `GET /v1/web-links` (tautan per kartu, dari server). |
| **README Q12 Nilai kewajiban Mitra** | Hanya bila `finance.view`. |
| **README Q4 Performa** | Cakupan ditentukan server (`self` vs semua) dari izin dan peran. |

## 5. Keputusan backend yang terlihat di data (bukan bug)

- Scan: hanya mencocokkan `eartag` (tidak ada RFID/kode ternak terpisah); kode ternak (`AF-DMB-000142`) diturunkan dari eartag.
- Harga bawaan ternak/produk/karkas **kosong** di seed → baris SO wajib mengisi harga (kontrak).
- `carcass.grade` selalu `null` (tabel `carcasses` tidak punya kolom grade).
- Timbang massal tidak punya endpoint (satu `POST /v1/weighings` per ternak).
- Fitur "dilakukan lewat web" (void, hapus draft, settlement, buat slip gaji, adjustment periode) **tidak** ada pada kontrak mobile; endpoint-nya ada untuk web.

## 6. Keputusan produk yang masih terbuka dan memengaruhi mobile

1. Izin peran `management` / `cold-storage` / `auditor` (spec README Q6).
2. Varian beranda dari `home_variant` peran vs kode peran (selisih #4).
3. Push notification (FCM) — ada atau tidak pada rilis 1.
4. Bahasa Inggris pada rilis 1 (klien-sisi bila ya).
5. Kolom laporan: sumber kebenaran (selisih #4 tabel §2).
6. Foto bukti tugas wajib atau opsional: server punya pengaturan `require_task_proof`; saat ini bawaan `false` (spec README Q1).

## 7. Yang BELUM diperiksa

- Varian galat POST secara menyeluruh (hanya spot-check).
- Isi (bukan bentuk) beranda untuk peran `management`/`cold-storage`/`auditor` (izin yang dipakai uji adalah tebakan).
- Perilaku di jaringan buruk, beban, dan kompatibilitas versi aplikasi lama.
- Aplikasi Android itu sendiri belum ada (hanya spesifikasi).
