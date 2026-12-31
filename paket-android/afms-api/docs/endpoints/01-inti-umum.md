# 01 · Inti & Umum — auth, akun, meta, beranda, menu, scan, pencarian, notifikasi, dokumen, unggah, lookup

Mengikuti `../API-CONVENTIONS.md` (selanjutnya **KONV**). Dokumen ini hanya menulis hal yang spesifik. Sumber kebutuhan: `docs/spec/rinci/01-umum-auth.md`, `rinci/02-beranda-menu.md`, `rinci/14-mitra-web-keluar.md` §AFMS-906, `rinci/15-desain-pelengkap.md` §P-02 · §P-09 · §P-12, `RBAC.md`, `NAVIGATION.md`.

## 1. Cakupan

| Layar | Dilayani oleh |
|---|---|
| AFMS-001 Splash | `GET /v1/meta` → (bila ada token) `GET /v1/me`; `POST /v1/auth/refresh` saat 401 |
| AFMS-002 Login | `POST /v1/auth/login` |
| AFMS-003 · 004 · 005 · 006 · P-12 Beranda | `GET /v1/home` |
| AFMS-007 Menu Modul · AFMS-008 Aksi Cepat + bottom nav | `GET /v1/menu` |
| AFMS-009 Scan QR · AFMS-010 Hasil Scan | `GET /v1/scan/resolve` |
| AFMS-011 Pencarian | `GET /v1/search` (riwayat cari disimpan **lokal** di perangkat — tidak ada endpoint) |
| AFMS-012 Notifikasi (+ lencana di beranda & Akun) | `/v1/notifications…` |
| AFMS-013 Pilih Farm | `GET /v1/farms` (atau `farms[]` dari `/v1/me`); farm aktif = header `X-Farm-Id`, disimpan klien |
| AFMS-014 Status Umum | kode galat KONV §6 + §4.1 dokumen ini |
| AFMS-015 Penampil Dokumen (+ `slip-gaji` P-09) | `GET /v1/documents/{type}/{id}` |
| AFMS-901 Akun · 902 Ubah Profil · 904 Bahasa | `GET /v1/me`, `PATCH /v1/me`, `POST /v1/auth/logout` |
| AFMS-903 Ubah Password | `POST /v1/me/password` |
| AFMS-905 Tentang & Bantuan | `GET /v1/meta` |
| AFMS-906 Kelola di Web | `GET /v1/web-links` |
| P-02 Sheet pemilih generik | `GET /v1/lookups/{name}` (kerangka; isi per modul) |
| Semua form berfoto/berkas | `POST /v1/uploads` |

Di luar cakupan: push/FCM, pencarian menu (lokal di aplikasi), isi PDF.

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| POST | `/v1/auth/login` | publik | AFMS-002 | `identity.Login` | |
| POST | `/v1/auth/refresh` | publik | AFMS-001, AFMS-014 | `identity.Refresh` | |
| POST | `/v1/auth/logout` | — | AFMS-901 | `identity.Logout` | |
| POST | `/v1/auth/forgot-password` | publik | Web halaman Lupa Password | `identity.ForgotPassword` | |
| GET | `/v1/me` | — | AFMS-001, AFMS-002, AFMS-901 | `identity.GetMe` | |
| GET | `/v1/farms` | — | AFMS-013 | `identity.ListFarms` | |
| PATCH | `/v1/me` | — | AFMS-902, AFMS-904 | `account.UpdateProfile` | |
| POST | `/v1/me/password` | — | AFMS-903 | `account.ChangePassword` | 🔁 |
| POST | `/v1/me/email-code` | — | AFMS-903, Web halaman Verifikasi Akun | `account.SendEmailCode` | 🔁 |
| POST | `/v1/me/first-login` | — | Web halaman Verifikasi Akun | `account.CompleteFirstLogin` | 🔁 |
| GET | `/v1/web-links` | — | AFMS-906 | `account.ListWebLinks` | |
| GET | `/v1/meta` | publik | AFMS-001, AFMS-014, AFMS-905 | `meta.Get` | |
| GET | `/v1/home` | `dashboard.view` | AFMS-003, AFMS-004, AFMS-005, AFMS-006, P-12 | `home.GetDashboard` | |
| GET | `/v1/menu` | — | AFMS-007, AFMS-008 | `menu.GetCatalog` | |
| GET | `/v1/scan/resolve` | `scan.use` | AFMS-009, AFMS-010 | `scan.ResolveBlock` | |
| GET | `/v1/search` | — | AFMS-011 | `search.Global` | |
| GET | `/v1/notifications` | — | AFMS-012 | `notification.List` | |
| GET | `/v1/notifications/unread-count` | — | AFMS-003–006, P-12, AFMS-901 | `notification.UnreadCount` | |
| POST | `/v1/notifications/{id}/read` | — | AFMS-012 | `notification.MarkRead` | |
| POST | `/v1/notifications/read-all` | — | AFMS-012 | `notification.MarkAllRead` | |
| GET | `/v1/documents/{type}/{id}` | — | AFMS-015, P-09 | `document.Get` | |
| POST | `/v1/uploads` | — | form berfoto/berkas (semua modul) | `upload.Create` | 🔁 |
| GET | `/v1/lookups/{name}` | — | P-02 | `lookup.List` | |
| GET | `/v1/health` | publik | — | `system.Health` | |

Catatan kolom **Izin**: `—` = cukup login (+ `X-Farm-Id` bila berlingkup farm). Endpoint bertanda `—` yang isinya bergantung izin (`menu`, `search`, `notifications`, `documents`, `uploads`, `lookups`, `web-links`) menyaring/menolak **di dalam** handler menurut tabel izin pada rinciannya.

Lingkup farm: `auth/*`, `me`, `me/password`, `farms`, `meta`, `health` **tanpa** `X-Farm-Id`; sisanya **wajib** `X-Farm-Id`.

## 3. Enum

### 3.1 `role_code` (hanya untuk tampilan/telemetri — aplikasi **tidak boleh** bercabang pada nilai ini; pakai `permissions[]`)

| Nilai | Kode di spesifikasi | Label (`role_label`) |
|---|---|---|
| `super_admin` | `super-admin` | Super Admin |
| `farm_manager` | `farm-manager` | Farm Manager |
| `abk` | `abk` | ABK / Anak Kandang |
| `finance` | `finance` | Finance / Admin (chip beranda: `Finance`) |
| `management` | `management` | CEO / Management (chip beranda: `Management`) |
| `cold_storage` | `cold-storage` | Tim Cold Storage |
| `auditor` | `auditor` | Auditor |

### 3.2 `home_variant`

| Nilai | Layar | Composable |
|---|---|---|
| `super_admin` | AFMS-003 | `BerandaSuperAdminScreen` |
| `manager` | AFMS-004 (Farm Manager / Management / Auditor) | `BerandaManajerScreen` |
| `finance` | AFMS-005 | `BerandaFinanceScreen` |
| `staff` | AFMS-006 | `BerandaStaffScreen` |
| `cold_storage` | P-12 | `BerandaColdStorageScreen` |

### 3.3 `language`: `id` (Bahasa Indonesia / `Indonesia`) · `en` (English)

### 3.4 `severity`

| Konteks | Nilai | Label |
|---|---|---|
| Perlu Perhatian (beranda) | `danger` · `warning` | (tanpa label; warna bahaya / peringatan) |
| Notifikasi | `important` · `warning` · `info` | Penting · Peringatan · Info |

### 3.5 `attention_key` (butir *Perlu Perhatian*) — teks dirender server per varian beranda

| Nilai | Judul (`title`) | Subjudul (`subtitle`) | Tingkat | Tujuan | Izin butir |
|---|---|---|---|---|---|
| `overdue_tasks` | `{n} tugas terlambat` | `Melewati batas waktu hari ini` | danger | AFMS-704 `status=overdue` | `task.view` |
| `low_stock_items` | manager: `{n} item stok menipis` · super_admin: `{n} item stok di bawah minimum` | `Di bawah stok minimum` · `Perlu pembelian ulang` | warning | AFMS-301 `filter=low` | `feed.view` |
| `handover_variance` | `Selisih serah terima {kandang}` | `Shift {shift} · selisih {n} ekor` | warning | AFMS-209 `{id}` | `variance.view` |
| `overdue_invoices` | `{n} invoice jatuh tempo` | 💰 `Sisa tagihan Rp {x}` | danger | AFMS-509 `status=overdue` | `invoice.view` |
| `unpaid_purchases` | `{n} pembelian belum dibayar` | `Persediaan` 💰 `· Rp {x}` | warning | AFMS-304 ⚠ | `finance.view` |
| `draft_sales_orders` | `{n} sales order masih draft` | `Belum diterbitkan` | warning | AFMS-504 `status=draft` | `sales.view` |
| `payroll_awaiting_payment` | `Gaji menunggu pembayaran` | `Tim Kandang · periode {Bulan YYYY}` | warning | AFMS-711 | `payroll.view` |
| `unweighed_livestock` | ⚠ `{n} ternak belum ditimbang` | ⚠ `Melewati jadwal timbang` | warning | AFMS-106 tab Belum Ditimbang | `weighing.view` |
| `pen_almost_full` | ⚠ `Kandang hampir penuh: {kandang}` | ⚠ `Populasi {a} dari kapasitas {b} ({p} %)` | warning | AFMS-202 `{id}` | `farm.view` |
| `pending_approvals` | ⚠ `{n} menunggu persetujuan` | ⚠ (belum didefinisikan) | warning | ⚠ | ⚠ |
| `expired_product_stock` | `{n} stok produk kedaluwarsa` | `Pisahkan dan sesuaikan stok` | danger | AFMS-411 `status=expired` | `inventory.view` |
| `shipments_not_departed` | `{n} pengiriman belum berangkat` | `Dijadwalkan hari ini` | warning | AFMS-519 `status=not_departed` | `shipment.view` |
| `carcass_awaiting_receipt` | `{n} karkas menunggu diterima` | `{nomor batch} · potong {tanggal}` | warning | AFMS-409 `{batch_id}` | `inventory.view` |
| `near_expiry_product_stock` | `{n} stok produk hampir kedaluwarsa` | `≤ 7 hari` | warning | AFMS-411 `status=near_expiry` | `inventory.view` |
| `product_stock_without_location` | `{n} stok produk belum punya lokasi` | `Perlu ditempatkan di rak` | warning | AFMS-411 | `inventory.view` |

`short_label` (untuk baris penutup Super Admin `3 hal lain: belum ditimbang, kandang hampir penuh, persetujuan`): dari spesifikasi hanya `belum ditimbang`, `kandang hampir penuh`, `persetujuan`; butir lain ⚠ ditulis server dengan gaya sama.

### 3.6 `action_key` (Aksi Cepat: sheet AFMS-008 dan seksi *Aksi Cepat* di beranda)

| Nilai | Label sheet (label beranda bila beda) | Tujuan | Izin minimum ⚠ |
|---|---|---|---|
| `scan_qr` | Scan QR | AFMS-009 | `scan.use` |
| `weigh` | Timbang | AFMS-107 | `weighing.manage` |
| `health` | Kesehatan | AFMS-110 | `health.manage` |
| `feeding` | Pemberian Pakan | AFMS-309 | `feed.manage` |
| `transfer` | Mutasi | AFMS-205 | `transfer.manage` |
| `handover` | Serah Terima (beranda Staff: `Serah Terima Shift`) | AFMS-208 | `handover.manage` |
| `mortality` | Kematian | AFMS-118 | `mortality.manage` |
| `livestock_intake` | Ternak Masuk | AFMS-105 | `livestock.manage` |
| `purchase` | Pembelian | AFMS-303 | `feed.manage` |
| `tasks` | Tugas | AFMS-704 | `task.view` |
| `sales_order` | Sales Order | AFMS-505 | `sales.manage` |
| `payment` | Pembayaran (beranda Finance: `Catat Pembayaran`) | AFMS-517 | `payment.manage` |
| `expense` | Biaya (beranda Finance: `Catat Biaya`) | AFMS-602 | `finance.manage` |
| `customers` | Customer | AFMS-501 | `customer.view` |
| `manual_receipt` | Penerimaan Manual | AFMS-410 | `inventory.manage` |
| `cold_storage` | Cold Storage | AFMS-407 | `inventory.view` |
| `meat_products` | Produk Daging | AFMS-411 | `inventory.view` |
| `shipments` | Pengiriman | AFMS-519 | `shipment.view` |

Pemetaan izin di atas menghasilkan persis matriks `RBAC.md` §4 untuk `farm-manager` (9), `abk` (8), `finance` (3), `super-admin` (12), dan “`management`: hanya Scan QR”.

### 3.7 Katalog menu (`menu_group` → `menu_item`) — urutan = urutan tampil

| `group` | Label grup | `item` | Label menu | Izin | Layar |
|---|---|---|---|---|---|
| `livestock` | Ternak | `livestock_master` | Master Data | `livestock.view` | AFMS-101 |
| | | `livestock_intake` | Ternak Masuk | `livestock.view` | AFMS-104 |
| | | `weighing` | Penimbangan | `weighing.view` | AFMS-106 |
| | | `health` | Kesehatan & Treatment | `health.view` | AFMS-109 |
| | | `quarantine` | Karantina | `health.view` | AFMS-112 |
| | | `livestock_exit` | Ternak Keluar | `exit.view` | AFMS-114 |
| | | `mortality` | Kematian | `mortality.view` | AFMS-117 |
| `pens` | Kandang | `pens` | Data Kandang | `farm.view` | AFMS-201 |
| | | `transfers` | Mutasi | `transfer.view` | AFMS-204 |
| | | `handovers` | Serah Terima Shift | `handover.view` | AFMS-207 |
| `stock` | Stok & Persediaan | `stock` | Stok & Persediaan | `feed.view` | AFMS-301 |
| | | `feeding` | Pemberian Pakan | `feed.view` | AFMS-308 |
| `team` | Tim Kandang | `employees` | Data ABK | `employee.view` | AFMS-701 |
| | | `tasks` | Tugas | `task.view` | AFMS-704 |
| | | `employee_transfers` | Perpindahan ABK | `employee.view` | AFMS-707 |
| | | `performance` | Performa ABK | `performance.view` | AFMS-709 |
| | | `payroll` | Gaji Tim Kandang | `payroll.view` | AFMS-711 |
| `slaughter_storage` | Pemotongan & Gudang | `slaughter` | Pemotongan | `slaughter.view` | AFMS-401 |
| | | `carcasses` | Karkas | `carcass.view` | AFMS-405 |
| | | `cold_storage` | Cold Storage | `inventory.view` | AFMS-407 |
| | | `meat_products` | Produk Daging Potong | `inventory.view` | AFMS-411 |
| `sales` | Penjualan | `customers` | Customer | `customer.view` | AFMS-501 |
| | | `sales_orders` | Sales Order | `sales.view` | AFMS-504 |
| | | `services` | Jasa Aqiqah & Pupuk | `sales.view` | AFMS-521 |
| | | `weighing_notes` | Nota Timbang | `sales.view` | AFMS-507 |
| | | `invoices` | Invoice | `invoice.view` | AFMS-509 |
| | | `receipts` | Kwitansi | `payment.view` | AFMS-511 |
| | | `delivery_notes` | Surat Jalan | `sales.view` | AFMS-513 |
| | | `payments` | Pembayaran | `payment.view` | AFMS-516 |
| | | `shipments` | Pengiriman | `shipment.view` | AFMS-519 |
| `partner_finance` | Mitra & Keuangan | `partners` | Mitra | `partner.view` | AFMS-605 |
| | | `expenses` | Biaya | `finance.view` | AFMS-601 |
| | | `revenues` | Pendapatan | `finance.view` | AFMS-603 |
| | | `profitability` | Profitabilitas | `finance.view` | AFMS-604 |

Label dan ikon ada di aplikasi (dipetakan dari `item`); server hanya mengirim kunci yang lolos izin.

### 3.8 `bottom_nav`

| Field | Nilai | Arti (parameter prototipe) |
|---|---|---|
| `center` | `actions` · `scan` · `none` | `tengah` = `aksi` · `scan` · `none` |
| `slot4` | `reports` · `tasks` · `none` | `slot4` = `laporan` · `tugas` · `none` |

### 3.9 `search_type` (urutan = urutan grup tampil)

| Nilai | Judul grup | Izin grup | Layar tujuan |
|---|---|---|---|
| `livestock` | Ternak | `livestock.view` | AFMS-102 |
| `customer` | Customer | `customer.view` | AFMS-502 |
| `invoice` | Invoice | `invoice.view` | AFMS-510 |
| `partner` | Mitra | `partner.view` | AFMS-606 ⚠ |
| `meat_product` | Produk Daging Potong | `inventory.view` | AFMS-412 |
| `carcass` | Karkas | `carcass.view` | AFMS-406 |

Pemetaan ini menghasilkan persis cakupan per peran di spesifikasi (Farm Manager: 5 grup tanpa Invoice; ABK: Ternak; Finance: 5 grup tanpa Karkas; Super Admin: 6).

### 3.10 `notification_type`

| Nilai | Izin | Tingkat bawaan | Judul | Pesan | Tujuan |
|---|---|---|---|---|---|
| `invoice_overdue` | `invoice.view` | ⚠ important | `Invoice jatuh tempo: {nomor}` | `{customer}` 💰 `· sisa Rp {x}` `· terlambat {n} hari.` | AFMS-510 |
| `weight_anomaly` | `weighing.view` | ⚠ warning | `Bobot tidak wajar: {eartag}` | `Bobot berubah dari {a} kg menjadi {b} kg. Mohon verifikasi.` | AFMS-102 `tab=weight` |
| `livestock_sick` | `health.view` | ⚠ warning | `Ternak sakit: {eartag}` | `Gejala: {gejala}.` | AFMS-111 |
| `feed_stock_low` | `feed.view` | ⚠ warning | `Stok pakan menipis: {item}` | `Stok {a} {unit} di bawah minimum {b} {unit}.` | AFMS-302 |
| `handover_variance` | `variance.view` | ⚠ warning | `Variance Serah Terima Shift: {kandang}` | `Expected vs actual berbeda {n} ekor.` | AFMS-209 |
| `pen_almost_full` | `farm.view` | ⚠ info | `Kandang hampir penuh: {kandang}` | `Populasi {a} dari kapasitas {b} ({p} %).` | AFMS-202 |
| `livestock_death` | `mortality.view` | important | `Kematian ternak: {eartag}` | `Penyebab: {penyebab}.` 💰 ` Estimasi kerugian Rp {x}.` | AFMS-119 |

Bagian bertanda 💰 hanya dirender bila `finance.view`. Jenis notifikasi gaji/pembayaran/stok gudang (izin `payroll.*`, `payment.*`, `inventory.view` ada di daftar saring `RBAC.md` §6) **belum punya copy di spesifikasi** → §6 P-5.

### 3.11 `document_type` (segmen path)

| Nilai path | `jenis` di rute aplikasi | Judul app bar | `file_name` | Izin | Layar asal |
|---|---|---|---|---|---|
| `invoice` | `invoice` | `Invoice {nomor}` | `Invoice-{nomor}.pdf` | `invoice.view` | AFMS-510 |
| `weighing-note` | `nota-timbang` | `Nota Timbang {nomor}` | `Nota-Timbang-{nomor}.pdf` | `sales.view` | AFMS-508 |
| `receipt` | `kwitansi` | `Kwitansi {nomor}` | `Kwitansi-{nomor}.pdf` | `payment.view` | AFMS-512 |
| `delivery-note` | `surat-jalan` | `Surat Jalan {nomor}` | `Surat-Jalan-{nomor}.pdf` | `sales.view` | AFMS-515 |
| `payroll-slip` | `slip-gaji` | `Slip Gaji` (subjudul `{nama} · {periode}`) | ⚠ `Slip-Gaji-{nama}-{YYYY-MM}.pdf` | `payroll.view` | AFMS-712 |

### 3.12 `upload_purpose` (KONV §9)

| Nilai | Dipakai untuk | Tipe diterima | Izin ⚠ |
|---|---|---|---|
| `task_proof` | foto bukti tugas (AFMS-705) | gambar | `task.manage` |
| `payment_proof` | bukti bayar (AFMS-517) | gambar, PDF | `payment.manage` |
| `livestock_document` | dokumen ternak (AFMS-102 tab Dokumen) | gambar, PDF | `livestock.manage` |
| `mortality_proof` | foto bukti kematian (AFMS-118) | gambar | `mortality.manage` |
| `employee_photo` | foto ABK (P-06) | gambar | `employee.manage` |
| `delivery_proof` | bukti pengiriman (AFMS-520) | gambar | `shipment.manage` |

### 3.13 `web_link_key` (AFMS-906; urutan = urutan kartu)

| Nilai | Judul kartu | Izin tombol ⚠ |
|---|---|---|
| `master_data` | Master Data | `master.manage` |
| `users_access` | User dan Hak Akses | ⚠ belum terdefinisi |
| `audit_trail` | Audit Trail | ⚠ peran `management` / `super-admin` |
| `import_excel` | Import Excel | ⚠ belum terdefinisi |
| `period_close` | Tutup Periode | `period.manage` |
| `document_templates` | Template Dokumen | ⚠ belum terdefinisi |
| `system_settings` | Pengaturan Sistem | ⚠ belum terdefinisi |

Judul & keterangan kartu adalah copy tetap aplikasi.

## 4. Skema

### 4.1 Pesan galat global (isi `error.message`; aplikasi memetakan kode → `StatusScreen`)

| HTTP · `error.code` | `error.message` (judul + pesan persis AFMS-014) | Varian |
|---|---|---|
| 401 `unauthenticated` | `Sesi Anda berakhir. Demi keamanan, silakan masuk kembali untuk melanjutkan.` | `sesi` |
| 403 `forbidden` / `farm_forbidden` | `Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.` | `akses` |
| 403 `password_change_required` | `Password sementara harus diganti dulu. Buka AFMS di browser untuk memverifikasi email dan membuat password baru.` ⚠ | kembali ke Login |
| 404 `not_found` | `Data tidak ditemukan. Data yang Anda buka mungkin sudah dihapus atau dipindahkan.` | `tidak-ditemukan` |
| 426 `upgrade_required` | `Aplikasi perlu diperbarui. Versi ini sudah tidak didukung. Perbarui aplikasi untuk melanjutkan.` | `perbarui` |
| 500 `internal` | `Server tidak dapat dihubungi. Aplikasi belum bisa terhubung ke server. Coba lagi beberapa saat lagi.` | `server` |
| 503 `maintenance` | `Sedang pemeliharaan. Sistem sedang diperbarui. Silakan coba lagi nanti.` | `pemeliharaan` |
| 422 `validation_failed` (banner) | `Ada isian yang belum benar.` (KONV §6) | — |

Urutan pemeriksaan tiap permintaan: `503 maintenance` → `426 upgrade_required` → `429` → `401` → `403 farm_forbidden` → `403 password_change_required` → `403 forbidden` → validasi. `GET /v1/meta` dan `GET /v1/health` **tidak pernah** menjawab 426/503-pemeliharaan (agar Splash bisa membaca statusnya).

### 4.2 `Target` — tujuan navigasi (beranda, notifikasi)

| Field | Tipe | Keterangan |
|---|---|---|
| `screen` | string | ID layar `AFMS-NNN` (peta rute: `NAVIGATION.md` §7) |
| `id` | string \| null | ID sumber daya untuk layar detail |
| `params` | object | saringan/tab awal, mis. `{ "status": "overdue" }`, `{ "tab": "weight" }`; kosong `{}` |

Server hanya mengirim `Target` yang boleh dibuka pengguna; bila tidak boleh, field `target` **dihilangkan** (baris tampil tanpa chevron).

### 4.3 `Me`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `name` | string | nama lengkap |
| `display_name` | string | nama sapaan di kepala beranda (`Assalamu'alaikum, {display_name}`) ⚠ |
| `email` | string | hanya-baca (`Email hanya bisa diubah oleh admin.`) |
| `phone` | string \| null | |
| `language` | enum §3.3 | preferensi tersimpan |
| `version` | integer | untuk `PATCH /v1/me` |
| `must_change_password` | boolean | `true` = password sementara belum diganti; hanya §5.24 yang bisa dipakai |
| `password_code_required` | boolean | `true` = ubah password (§5.7) memerlukan `email_code` |
| `farms` | `FarmAccess[]` | minimal 1; urut nama |

### 4.4 `FarmAccess` (izin dihitung **per farm**)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | nilai `X-Farm-Id` |
| `name` | string | mis. `Alfatihah Farm Boyolali` |
| `short_name` | string | teks chip farm, mis. `Boyolali` ⚠ |
| `location` | string \| null | keterangan baris di sheet Pilih Farm (farm tidak aktif) |
| `role_code` | enum §3.1 | |
| `role_label` | string | teks chip peran & kartu profil |
| `permissions` | string[] | pola `domain.action`, `domain.*`, `*` (algoritma `can()` di `RBAC.md` §2) |
| `can_manage_on_web` | boolean | baris **Kelola di Web** di Akun tampil bila `true` |
| `employee` | `LinkedEmployee` \| null | `null` = akun belum dihubungkan ke Data ABK |

### 4.5 `LinkedEmployee`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | ID Data ABK (AFMS-702) |
| `name` | string | |
| `pen` | `{id, name}` \| null | penempatan kandang |
| `block` | `{id, name, code}` \| null | |
| `shift` | string \| null | enum shift dokumen Tim Kandang (`morning` = Pagi, …) |

### 4.6 `TokenPair`

| Field | Tipe | Keterangan |
|---|---|---|
| `access_token` | string | opak; umur 15 menit |
| `refresh_token` | string | opak; umur 30 hari; dirotasi |
| `token_type` | string | selalu `Bearer` |
| `expires_in` | integer | detik sisa umur `access_token` (900) |
| `refresh_expires_at` | waktu | |

### 4.7 `Meta`

| Field | Tipe | Keterangan |
|---|---|---|
| `server_version` | string | baris `Versi server` (AFMS-905) |
| `server_time` | waktu | |
| `app.android.min_version` | string | di bawah ini → 426 |
| `app.android.latest_version` | string | |
| `app.android.store_url` | string | tombol `Perbarui aplikasi` |
| `maintenance.is_active` | boolean | |
| `maintenance.ends_at` | waktu \| null | perkiraan selesai |
| `web_url` | string | alamat dasar website AFMS |
| `privacy_policy_url` | string | baris `Kebijakan Privasi` |
| `admin_contact` | `{ name, phone }` | subteks `Hubungi admin farm`; **hanya dikirim** bila permintaan membawa token sah + `X-Farm-Id` ⚠ |

### 4.8 `Dashboard` (respons `GET /v1/home`) — tiap blok **dihilangkan** bila izinnya tidak ada

| Field / blok | Tipe | Izin blok | Keterangan |
|---|---|---|---|
| `variant` | enum §3.2 | — | tata letak yang dipakai |
| `unread_notification_count` | integer | — | lencana lonceng |
| `placement` | `{ pen, block, shift }` \| null | — | hanya `variant=staff`; `null` = belum terhubung (chip `Semua kandang` + banner info) |
| `attention` | `{ total, items: AttentionItem[] }` | — (per butir, §3.5) | urut prioritas; **semua** butir dikirim, aplikasi memotong 3 teratas bila varian memintanya |
| `quick_actions` | `action_key[]` | per aksi (§3.6) | isi seksi *Aksi Cepat* beranda; `[]` → seksi disembunyikan |
| `livestock_summary` | objek | `livestock.view` | `scope` (`farm` \| `own_pen`), `scope_pen_name`, `active_count`, `pen_count`, `sick_count`, `quarantined_count`, `unweighed_count` |
| `finance_summary` | objek | `finance.view` | `period`, 💰 `revenue_amount`, 💰 `expense_amount`, 💰 `profit_amount`, `margin_percent`, 💰 `receivable_amount` (posisi hari ini, tidak ikut periode) |
| `overdue_invoices` | objek | `invoice.view` | `count`, 💰 `outstanding_amount`, `items[]` (maks. 5): `id`, `number`, `customer_name`, `due_date`, `days_overdue`, 💰 `outstanding_amount` |
| `recent_payments` | array (maks. 5) | `payment.view` | `id`, `number`, `customer_name`, 💰 `amount`, `paid_on`, `method`, `invoice_number` |
| `pens` | array | `farm.view` | `id`, `name`, `occupied_count`, `capacity`, `occupancy_percent` |
| `operations` | objek | per field | `pen_count` + `block_count` (`farm.view`), `weighed_today_count` (`weighing.view`), `transferred_today_count` (`transfer.view`), `feed_used_this_month_qty` + `unit` (`feed.view`), `slaughtered_this_month_count` (`slaughter.view`), `cold_storage_stock_weight_g` (`inventory.view`) |
| `tasks_today` | objek | `task.view` | `scope` (`all` \| `mine`), `done_count`, `total_count`, `items[]` (maks. 5): `id`, `title`, `pen_name`, `assignee_name`, `due_at`, `status`, `is_overdue` |
| `last_handover` | objek \| null | `handover.view` | `id`, `pen_name`, `from_shift`, `to_shift`, `handed_over_at`, `from_name`, `to_name`, `variance_count` (0 = `Sesuai, tanpa selisih`; >0 = `Selisih {n} ekor`) |
| `stock_alerts` | array (maks. 1) | `feed.view` | hanya `variant=staff`: `item_id`, `item_name`, `remaining_qty`, `unit` (`Stok CF menipis` / `Sisa 300 kg, di bawah stok minimum`) — **tanpa** nilai rupiah |
| `cold_storage_summary` | objek | `inventory.view` | `stock_weight_g`, `utilization_percent`, `stocked_product_count`, `near_expiry_count` |
| `warehouses` | array | `inventory.view` | `id`, `name`, `stock_weight_g`, `capacity_weight_g` |
| `shipments_today` | objek | `shipment.view` | `total_count`, `not_departed_count`, `in_transit_count`, `items[]` (maks. 3): `id`, `delivery_note_number`, `status`, `customer_name`, `destination_city` |

Enum `tasks_today.items[].status`, `method`, `shipments_today.items[].status`, `shift` mengikuti dokumen modul pemiliknya (Tugas, Pembayaran, Pengiriman, Tim Kandang).

### 4.9 `AttentionItem`

| Field | Tipe | Keterangan |
|---|---|---|
| `key` | enum §3.5 | juga dipakai aplikasi memilih ikon |
| `severity` | `danger` \| `warning` | |
| `count` | integer \| null | `{n}` pada judul |
| `title` | string | siap tampil |
| `subtitle` | string \| null | siap tampil; bagian 💰 dihilangkan tanpa `finance.view` |
| `short_label` | string | untuk baris ringkas `N hal lain: …` |
| `target` | `Target` | |

### 4.10 `BlockScanResult` (AFMS-010) — tanpa field uang

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | ID blok (→ AFMS-203) |
| `code` | string | `K2-A1` |
| `name` | string | `A1` |
| `pen` | `{id, name}` | `Kandang 2` |
| `capacity` | integer | |
| `occupied_count` | integer | `Total ternak` |
| `remaining_count` | integer | `sisa 6` |
| `is_full` | boolean | lencana `Penuh` |
| `total_weight_g` | integer | `Total bobot` |
| `weighed_count` | integer | `{weighed_count} dari {occupied_count} ekor punya data timbang` |
| `avg_weight_g`, `max_weight_g`, `min_weight_g` | integer \| null | `null` bila belum ada data timbang |
| `last_weighed_on` | tanggal \| null | `Penimbangan terbaru` |
| `male_count`, `female_count`, `sick_count`, `quarantined_count` | integer | seksi *Isi Blok* |
| `allowed_actions` | string[] | `view_block` (bila `farm.view`) |

### 4.11 `SearchItem` — field bersama `type`, `id`; sisanya per jenis

| `type` | Field | Tampil sebagai |
|---|---|---|
| `livestock` | `eartag`, `code`, `sex`, `breed_name`, `status` | judul `DMB-0142`; keterangan `AF-DMB-000142 · Jantan · Garut`; lencana `Aktif` / `Terjual Hidup` / `Mati` |
| `customer` | `name`, `customer_type` | nama; `Corporate` / `Reseller` / `Retail` |
| `invoice` | `number`, `customer_name`, 💰 `total_amount` (`finance.view`) | nomor; `Customer · Rp nominal` (tanpa izin: `Customer` saja) |
| `partner` | `name` | nama; `Mitra` |
| `meat_product` | `product_name`, `stock_number`, `warehouse_name`, `weight_g` | nama produk; `No. 00014 · Chiller 1 · 18,4 kg` |
| `carcass` | `number`, `weight_g`, `grade` | `KARKAS-2026-11-0014`; `21,6 kg · Grade A` |

Enum `sex`, `status` ternak, `customer_type`, `grade` mengikuti dokumen modul pemiliknya.

### 4.12 `Notification`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `type` | enum §3.10 | |
| `severity` | enum §3.4 | |
| `title` | string | siap tampil |
| `message` | string | siap tampil; bagian 💰 hanya bila `finance.view` |
| `is_read` | boolean | per pengguna |
| `created_at` | waktu | aplikasi mengelompokkan `Hari ini` / `Kemarin` / `Minggu ini` dan memformat jam/tanggal |
| `target` | `Target` | dihilangkan bila layar tujuan tidak boleh dibuka |

### 4.13 `Document`

| Field | Tipe | Keterangan |
|---|---|---|
| `type` | enum §3.11 | |
| `id` | UUID | ID dokumen sumber |
| `status` | `ready` \| `processing` | |
| `number` | string \| null | nomor dokumen (judul app bar); `null` untuk `payroll-slip` |
| `employee_name`, `period` | string, `YYYY-MM` | hanya `payroll-slip` (subjudul) |
| `file_name` | string | subjudul app bar & nama unduhan |
| `page_count` | integer | `Halaman 1 dari N` |
| `content_type` | string | `application/pdf` |
| `size` | integer | byte |
| `url` | string | URL bertanda tangan (≤ 5 menit); hanya saat `ready` |
| `url_expires_at` | waktu | |

### 4.14 `Upload` (KONV §9): `id` UUID · `content_type` string · `size` integer (byte)

### 4.15 `LookupItem` (KONV §10)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | UUID, atau kunci untuk lookup statis |
| `label` | string | judul baris |
| `sublabel` | string \| null | keterangan baris |
| `disabled` | boolean | butir tampil redup & tidak dapat diketuk |
| `extra` | object | opsional; field tambahan yang didefinisikan dokumen modul pemilik (mis. bobot terakhir) ⚠ |

## 5. Endpoint

### 5.1 `POST /v1/auth/login` — `identity.Login`

Body:

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `email` | string | ya | di-trim, huruf kecil; format email; ≤ 254 | ⚠ `Email wajib diisi.` · ⚠ `Format email tidak valid.` |
| `password` | string | ya | 1–128 karakter; tidak di-trim | ⚠ `Password wajib diisi.` |

Respons `200`:
```json
{ "data": {
  "access_token": "…", "refresh_token": "…", "token_type": "Bearer",
  "expires_in": 900, "refresh_expires_at": "2026-12-22T09:00:00+07:00",
  "user": { "id": "…", "name": "…", "display_name": "…", "email": "…", "phone": null,
            "language": "id", "version": 3, "farms": [ { "id": "…", "name": "…", "short_name": "…",
              "location": null, "role_code": "farm_manager", "role_label": "Farm Manager",
              "permissions": ["dashboard.view", "livestock.*"], "can_manage_on_web": true, "employee": null } ] }
} }
```

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 401 | `invalid_credentials` | email tidak dikenal **atau** password salah (tidak dibedakan) | `Email atau password salah. Periksa kembali, lalu coba lagi.` |
| 403 | `account_inactive` | kredensial benar, akun nonaktif **atau** tidak terdaftar di farm mana pun ⚠ | `Akun Anda nonaktif. Hubungi admin farm untuk mengaktifkannya.` |
| 403 | `password_change_required` | kredensial benar, password sementara belum diganti, **dan** `X-App-Platform: android` (halaman verifikasi hanya ada di web); sesi tidak dibuat | §4.1 |
| 429 | `rate_limited` | > 5 percobaan/menit per (email, IP); `Retry-After: 60` | `Terlalu banyak percobaan. Tunggu 1 menit, lalu coba lagi.` |
| 422 | `validation_failed` | field kosong/salah bentuk | `fields[]` di atas |

Aturan:
- `account_inactive` hanya dijawab **setelah** password terverifikasi (tidak membocorkan keberadaan akun).
- Percobaan gagal maupun berhasil dihitung pembatas laju; verifikasi password waktu-konstan.
- Bahasa pesan mengikuti `Accept-Language` (sakelar `ID | EN` di layar login); login berhasil **tidak** mengubah `user.language`.
- Web dengan `user.must_change_password=true` mendapat sesi, lalu diarahkan ke halaman Verifikasi Akun (§5.24).
- `farms.length > 1` → aplikasi membuka Pilih Farm; `= 1` → langsung beranda.
- Tidak memakai `Idempotency-Key` (belum ada identitas pengguna; tiap login = sesi baru).

### 5.2 `POST /v1/auth/refresh` — `identity.Refresh`

Body: `refresh_token` (string, wajib). Respons `200`: `{ "data": TokenPair }` (tanpa `user`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 401 | `unauthenticated` | token tidak dikenal / kedaluwarsa / sudah dirotasi (pemakaian ulang → **seluruh sesi pengguna dicabut**) |
| 403 | `account_inactive` | akun dinonaktifkan sejak login |

Aplikasi: satu kali refresh per 401 (serialkan permintaan paralel); gagal → `StatusScreen(sesi)`.

### 5.3 `POST /v1/auth/logout` — `identity.Logout`

Tanpa body. Mencabut sesi (access + refresh) milik token pemanggil. Respons `204`. `401` → aplikasi tetap menghapus sesi lokal. Dipanggil setelah dialog `Keluar dari akun?` → `Keluar`.

### 5.4 `GET /v1/me` — `identity.GetMe`

Respons `200`: `{ "data": Me }` (§4.3). Dipanggil Splash (cek sesi), setelah ganti farm (segarkan izin), dan saat Akun dibuka.

Aturan: `farms[]` hanya farm tempat pengguna aktif; izin & peran per farm. Kartu profil = `name`, `{role_label} · {farm.name}`, `email`; inisial avatar dihitung aplikasi. Bila `farms` kosong (akses dicabut saat sesi hidup) → `403 account_inactive`.

### 5.5 `GET /v1/farms` — `identity.ListFarms`

Daftar ringkas untuk sheet Pilih Farm tanpa memuat ulang profil. Tanpa paging (jumlah kecil).
```json
{ "data": [ { "id": "…", "name": "Alfatihah Farm Boyolali", "short_name": "Boyolali", "location": null, "role_label": "Farm Manager" } ] }
```
Aturan: farm aktif ditentukan **klien** lewat `X-Farm-Id` (server tidak menyimpan “farm aktif”). Setelah memilih, aplikasi memanggil `GET /v1/me` bila profil lebih tua dari sesi layar, lalu memuat ulang semua layar. Keterangan `Farm aktif` dan catatan kaki adalah copy aplikasi.

### 5.6 `PATCH /v1/me` — `account.UpdateProfile`

Body (kirim hanya field yang berubah + `version`):

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `version` | integer | ya | cocok dengan `Me.version` | `409 stale_version` |
| `name` | string | tidak | di-trim; 1–100 karakter | `Nama wajib diisi.` · ⚠ `Nama maksimal 100 karakter.` |
| `phone` | string \| null | tidak | `null`/kosong = hapus; hanya angka, spasi, `+`; 8–15 digit | ⚠ `Nomor telepon tidak valid.` |
| `language` | enum §3.3 | tidak | `id` \| `en` | ⚠ `Bahasa tidak didukung.` |

`email` **bukan** field yang diterima → `400 bad_request` (decoder ketat). Respons `200`: `{ "data": Me }` dengan `version` baru. Toast `Profil diperbarui.` adalah copy aplikasi. AFMS-904 (Bahasa) mengirim `{ "version": n, "language": "en" }`; locale aplikasi berganti seketika tanpa menunggu respons, dan kegagalan simpan tidak membatalkannya ⚠.

### 5.7 `POST /v1/me/password` — `account.ChangePassword` 🔁

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `current_password` | string | ya | cocok dengan password tersimpan | kosong: `Password saat ini wajib diisi.` · tidak cocok (`code: invalid`): `Password saat ini salah.` |
| `new_password` | string | ya | 8–128 karakter; berbeda dari `current_password` | `Password minimal 8 karakter.` · ⚠ `Password baru harus berbeda dari password saat ini.` |
| `email_code` | string | bila `Me.password_code_required` | 6 digit dari §5.23 dengan `purpose=change_password` | kosong: `Masukkan kode yang dikirim ke email Anda.` ⚠ · salah/kedaluwarsa: §5.23 |

Respons `204`. Toast `Password berhasil diganti.` adalah copy aplikasi.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | lihat tabel (`fields[].field` = `current_password` / `new_password` / `email_code`) |
| 429 | `rate_limited` | > 5 percobaan/menit per pengguna ⚠ |

Aturan: `Ulangi password baru` (`Ulangi password tidak sama.`) dan meter kekuatan hanya divalidasi di aplikasi — field konfirmasi **tidak dikirim**. Berhasil → semua sesi **lain** pengguna dicabut; sesi pemanggil tetap ⚠. Kode baru diperiksa setelah password saat ini benar. Bila email aktif (`07` §6.1.8), pemilik akun menerima pemberitahuan. Body tidak pernah masuk log; hash idempotensi dihitung dari body tetapi body tidak disimpan.

### 5.8 `GET /v1/web-links` — `account.ListWebLinks`

Selalu mengembalikan 7 butir berurutan (§3.13).
```json
{ "data": [
  { "key": "master_data", "is_allowed": true, "url": "https://…/master" },
  { "key": "users_access", "is_allowed": false }
] }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | `can_manage_on_web = false` di farm aktif (mis. ABK) |

Aturan: `url` **dihilangkan** bila `is_allowed=false` (tombol `Buka di browser` tidak dirender). URL berasal dari konfigurasi server, tanpa token/kredensial; sesi web terpisah. Galat muat → semua tombol disembunyikan + pola galat baku (P-01).

### 5.9 `GET /v1/meta` — `meta.Get`

Publik; `Authorization` + `X-Farm-Id` opsional (menambah `admin_contact`). `Cache-Control: max-age=60`.
```json
{ "data": {
  "server_version": "1.9.0", "server_time": "2026-11-22T09:00:00+07:00",
  "app": { "android": { "min_version": "1.0.0", "latest_version": "1.0.0", "store_url": "https://…" } },
  "maintenance": { "is_active": false, "ends_at": null },
  "web_url": "https://…", "privacy_policy_url": "https://…",
  "admin_contact": { "name": "…", "phone": "…" }
} }
```
Aturan:
- Splash: `maintenance.is_active` → `StatusScreen(pemeliharaan)`; versi aplikasi < `min_version` → `StatusScreen(perbarui)`; selain itu lanjut cek sesi.
- AFMS-905: `Versi aplikasi` dari build; `Versi server` = `server_version`; `Alamat server` = host base URL di konfigurasi build (bukan dari API).
- Token tidak sah pada permintaan ini **diabaikan** (bukan 401); `admin_contact` dihilangkan.
- Tidak memuat rahasia, nama basis data, atau detail infrastruktur.

### 5.10 `GET /v1/home` — `home.GetDashboard`

**Keputusan desain:** satu endpoint untuk kelima beranda. Server memilih `variant` dari konfigurasi peran pengguna di farm aktif, lalu mengisi blok §4.8 **menurut izin**. Alasan: empat beranda memakai blok yang sama (perhatian, ringkasan ternak, tugas, serah terima); varian `management`/`auditor` tidak perlu endpoint sendiri (bedanya hanya blok mana yang lolos izin); penyembunyian rupiah dilakukan di satu tempat.

| Query | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `period` | enum | tidak | `today` \| `this_week` \| `this_month` (bawaan) \| `this_year`; hanya memengaruhi `finance_summary` (chip `Hari Ini`/`Minggu Ini`/`Bulan Ini`/`Tahun Ini`) | `400 bad_request` |

Blok per varian (yang dirender aplikasi; blok lain yang ikut terkirim diabaikan):

| `variant` | Blok dipakai |
|---|---|
| `manager` | `attention`, `livestock_summary`, `quick_actions`, `pens`, `operations` (timbang, mutasi, pakan), `finance_summary` + `overdue_invoices` (seksi *Penjualan & Keuangan*, hanya bila terkirim), `tasks_today`, `last_handover` |
| `finance` | `finance_summary`, `attention`, `quick_actions`, `overdue_invoices`, `recent_payments` |
| `staff` | `placement`, `tasks_today` (`scope=mine`), `quick_actions`, `livestock_summary`, `stock_alerts`, `last_handover` |
| `super_admin` | `attention`, `livestock_summary`, `finance_summary`, `quick_actions`, `operations` (semua field) |
| `cold_storage` | `attention`, `cold_storage_summary`, `quick_actions`, `warehouses`, `shipments_today` |

Contoh (`variant=staff`, ABK — tidak ada satu pun field 💰):
```json
{ "data": {
  "variant": "staff", "unread_notification_count": 1,
  "placement": { "pen": { "id": "…", "name": "Kandang 2" }, "block": { "id": "…", "name": "A1", "code": "K2-A1" }, "shift": "morning" },
  "attention": { "total": 0, "items": [] },
  "quick_actions": ["weigh", "health", "feeding", "transfer", "handover", "scan_qr"],
  "livestock_summary": { "scope": "own_pen", "scope_pen_name": "Kandang 2", "active_count": 46, "pen_count": 1,
                         "sick_count": 2, "quarantined_count": 1, "unweighed_count": 9 },
  "tasks_today": { "scope": "mine", "done_count": 2, "total_count": 5,
                   "items": [ { "id": "…", "title": "Timbang Blok A1", "pen_name": "Kandang 2", "assignee_name": "…",
                                "due_at": "2026-11-22T15:00:00+07:00", "status": "not_started", "is_overdue": false } ] },
  "stock_alerts": [ { "item_id": "…", "item_name": "CF", "remaining_qty": "300", "unit": "kg" } ],
  "last_handover": { "id": "…", "pen_name": "Kandang 2", "from_shift": "night", "to_shift": "morning",
                     "handed_over_at": "2026-11-22T06:00:00+07:00", "from_name": "…", "to_name": "…", "variance_count": 0 }
} }
```

Aturan bisnis:
- **Rupiah**: `finance_summary`, `overdue_invoices.*amount`, `recent_payments[].amount`, dan bagian rupiah pada `attention.items[].subtitle` hanya untuk `finance.view`. Pengguna tanpa izin itu (ABK, Farm Manager, Tim Cold Storage) tidak menerima satu pun angka rupiah; `variant=staff` dan `variant=cold_storage` **tidak pernah** memuat blok keuangan walau izinnya ada.
- `period`: `finance_summary.revenue_amount/expense_amount/profit_amount/margin_percent` mengikuti periode; `receivable_amount` selalu posisi hari ini. Varian `super_admin`/`manager` selalu memakai `this_month` (parameter diabaikan).
- `attention`: `variant=finance` dengan `total=0` → kartu `Tidak ada yang perlu perhatian`; `super_admin`/`cold_storage` dengan `total=0` → `Semua berjalan baik`; `super_admin`/`cold_storage` menampilkan 3 teratas + baris ringkas dari `short_label` sisanya.
- `quick_actions` beranda: `manager` → subset dari `scan_qr, weigh, health, transfer`; `finance` → `sales_order, payment, expense, customers`; `staff` → `weigh, health, feeding, transfer, handover, scan_qr`; `super_admin` → `scan_qr, sales_order, purchase, tasks`; `cold_storage` → `manual_receipt, cold_storage, meat_products, shipments`. Tiap aksi disaring izin §3.6 (sehingga `management` hanya menerima `scan_qr`, dan peran tanpa izin apa pun menerima `[]` → seksi hilang seperti varian Auditor).
- Lingkup `staff`: bila `placement != null`, `livestock_summary` dan `stock_alerts` dibatasi kandang penempatan (`scope=own_pen`, judul `Kandang Saya`); bila `null` → seluruh farm (`scope=farm`, judul `Semua Kandang`). `tasks_today.scope=mine` = tugas yang menugaskan pengguna; peran lain `scope=all`.
- “Hari ini”/“bulan ini” memakai kalender `Asia/Jakarta`. Tidak ada paging; tiap daftar dibatasi seperti §4.8. Boleh di-cache server ≤ 30 detik per (pengguna, farm, periode).
- Pintasan *Modul* di beranda Super Admin (Ternak, Penjualan, Stok & Persediaan, Tim Kandang) statis di aplikasi dan disaring dari `GET /v1/menu`.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `dashboard.view` |

### 5.11 `GET /v1/menu` — `menu.GetCatalog`

**Keputusan desain:** satu respons untuk Menu Modul, *Sering Dipakai*, isi sheet Aksi Cepat, dan konfigurasi bottom nav — semuanya turunan izin di farm aktif dan dimuat sekali setelah login / ganti farm.
```json
{ "data": {
  "groups": [ { "key": "livestock", "items": ["livestock_master", "livestock_intake", "weighing"] },
              { "key": "pens", "items": ["pens", "transfers", "handovers"] } ],
  "frequent": ["weighing", "feeding", "pens", "tasks"],
  "quick_actions": { "has_scan": true, "actions": ["weigh", "health", "feeding", "transfer", "handover", "mortality", "purchase", "tasks"] },
  "bottom_nav": { "center": "actions", "slot4": "tasks" }
} }
```
Aturan:
- `groups`: katalog §3.7 disaring `can(izin)`; grup tanpa butir **tidak dikirim**; urutan tetap.
- `frequent`: maks. 4 kunci `menu_item`, sudah disaring izin. Bawaan per konfigurasi peran: peran keuangan → `sales_orders, invoices, payments, expenses`; lainnya → `weighing, feeding, pens, tasks`. Statis (bukan statistik pemakaian) ⚠.
- `quick_actions.actions`: urutan baris tabel AFMS-008 lalu aksi cold storage, disaring §3.6; `has_scan` = `can("scan.use")` (tombol besar **Scan QR**; `false` untuk Tim Cold Storage kecuali diberi `scan.use`).
- `bottom_nav.slot4`: `reports` bila `can("report.view")`; selain itu `tasks` bila `can("task.view")`; selain itu `none`. `center`: `actions` bila `has_scan` atau `actions` tidak kosong; selain itu `none` ⚠.
- Pencarian menu (`Cari menu…`) lokal di aplikasi — tidak ada parameter `q`.
- Respons tidak memuat rupiah. `ETag` didukung (`304` bila izin tidak berubah).

### 5.12 `GET /v1/scan/resolve` — `scan.ResolveBlock`

| Query | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `code` | string | ya | di-trim, dijadikan huruf besar; 1–64 karakter | `Kode blok wajib diisi.` |
| `source` | enum | tidak | `camera` (bawaan) \| `manual` — hanya memilih kalimat galat | `400 bad_request` |

Respons `200`: `{ "data": BlockScanResult }` (§4.10), contoh ringkas:
```json
{ "data": { "id": "…", "code": "K2-A1", "name": "A1", "pen": { "id": "…", "name": "Kandang 2" },
  "capacity": 30, "occupied_count": 24, "remaining_count": 6, "is_full": false,
  "total_weight_g": 852000, "weighed_count": 24, "avg_weight_g": 35500, "max_weight_g": 43200, "min_weight_g": 27800,
  "last_weighed_on": "2026-11-10", "male_count": 14, "female_count": 10, "sick_count": 1, "quarantined_count": 0,
  "allowed_actions": ["view_block"] } }
```

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 422 | `validation_failed` | `code` kosong | `Kode blok wajib diisi.` (`fields[].field = code`) |
| 404 | `not_found` | `source=manual`, blok tidak ada di farm aktif | `Blok “{code}” tidak ditemukan.` |
| 404 | `not_found` | `source=camera`, isi QR bukan kode blok farm ini | `Kode “{code}” bukan QR blok kandang.` |
| 403 | `forbidden` | tanpa `scan.use` | §4.1 |

Aturan: pencocokan tidak peka huruf besar/kecil, hanya di farm aktif (blok farm lain → 404). Di layar ini 404 ditangani **setempat** (banner peringatan, kamera tetap aktif / field salah) — bukan `StatusScreen`. Blok kosong tetap `200` dengan hitungan 0 dan bobot `null`. Tidak ada rupiah. `allowed_actions`: `view_block` → tombol `Lihat Detail Blok` (AFMS-203); `Scan Lagi` selalu ada.

### 5.13 `GET /v1/search` — `search.Global`

| Query | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `q` | string | ya | di-trim; 2–64 karakter | `Ketik minimal 2 huruf atau angka.` |
| `types` | string | tidak | daftar `search_type` dipisah koma; yang tak berizin diabaikan | `400 bad_request` |
| `limit` | integer | tidak | butir per grup, 1–20, bawaan 5 | `400 bad_request` |

Respons `200`:
```json
{ "data": {
  "query": "014", "total": 5,
  "scopes": ["livestock", "customer", "invoice", "partner", "meat_product"],
  "groups": [
    { "type": "livestock", "total": 2, "items": [ { "type": "livestock", "id": "…", "eartag": "DMB-0142", "code": "AF-DMB-000142", "sex": "male", "breed_name": "Garut", "status": "active" } ] },
    { "type": "invoice", "total": 1, "items": [ { "type": "invoice", "id": "…", "number": "INV-2026-10-0014", "customer_name": "…", "total_amount": 2800000 } ] }
  ] } }
```
Kolom yang dicari (awalan/substring, tidak peka huruf): ternak → `eartag`, `code`; customer → nama; invoice → nomor, nama customer; mitra → nama; produk → nama produk, nomor stok; karkas → nomor.

Aturan:
- **Cakupan** = grup §3.9 yang izinnya dimiliki pengguna; grup lain tidak dicari dan tidak dikirim. `scopes` selalu dikirim (untuk `Mencari di: …` dan teks kosong `Pencarian mencakup {cakupan}`); sebelum ada kueri, aplikasi menurunkan cakupan yang sama dari `permissions[]` dengan tabel §3.9.
- Grup tanpa hasil tidak dikirim; `total=0` + `groups=[]` → keadaan `Tidak ditemukan`. Ringkasan `{total} hasil untuk “{query}”` disusun aplikasi.
- **Rupiah**: `invoice.total_amount` 💰 hanya bila `finance.view`; tidak ada field uang lain. ABK hanya menerima grup `livestock`.
- Tidak ada paging; “lihat lebih banyak” = membuka daftar modul terkait dengan `q` yang sama ⚠.
- **Riwayat cari** (`Pencarian Terakhir`, `Hapus`) disimpan lokal per pengguna (spesifikasi) — tidak ada endpoint. Kata pencarian tidak dicatat di log aplikasi server.
- Dipanggil dengan debounce ± 300 ms; pembatas laju umum 120/menit berlaku.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | `q` < 2 karakter (`fields[].field = q`, `code: too_small`) |

### 5.14 `GET /v1/notifications` — `notification.List`

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `filter` | enum | tidak | `all` (bawaan, chip `Semua`) \| `unread` (chip `Belum dibaca · N`) |
| `limit`, `cursor` | | tidak | KONV §5 |

Respons `200` (urut `created_at` menurun):
```json
{ "data": [ { "id": "…", "type": "livestock_death", "severity": "important",
              "title": "Kematian ternak: DMB-0098", "message": "Penyebab: kembung.",
              "is_read": false, "created_at": "2026-11-22T13:00:00+07:00",
              "target": { "screen": "AFMS-119", "id": "…", "params": {} } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 1 },
  "summary": { "unread_count": 1 } }
```
Aturan:
- **Saring izin saat baca**: tiap notifikasi menyimpan `type` → izin (§3.10) dan farm; hanya yang `can(izin)` di farm aktif yang dikembalikan/dihitung. Perubahan peran langsung berlaku.
- **Rupiah**: `title`/`message` dirender saat baca; bagian 💰 hanya bila `finance.view`. Notifikasi yang seluruhnya soal uang (invoice, gaji) tidak dapat muncul untuk ABK karena izin jenisnya tidak dimiliki.
- `summary.unread_count` **tidak** ikut `filter` (selalu jumlah belum dibaca yang terlihat). `page.total` ikut `filter`.
- `filter=unread` kosong → `Semua sudah dibaca`; `filter=all` kosong → `Belum ada notifikasi` (copy aplikasi).
- Status dibaca per pengguna. Retensi 90 hari ⚠.

### 5.15 `GET /v1/notifications/unread-count` — `notification.UnreadCount`

Respons `200`: `{ "data": { "unread_count": 3 } }`. Aturan saring sama dengan §5.14. Untuk lencana lonceng beranda dan baris `Notifikasi` di Akun; beranda juga menerimanya lewat `GET /v1/home`.

### 5.16 `POST /v1/notifications/{id}/read` — `notification.MarkRead`

Tanpa body. Respons `204`. Idempoten secara alami (menandai ulang tidak mengubah apa pun) → tanpa `Idempotency-Key` ⚠. Dipanggil saat baris diketuk, sebelum navigasi ke `target`; kegagalannya tidak menghalangi navigasi.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | ID tidak ada, milik farm lain, atau jenisnya tidak boleh dilihat pengguna |

### 5.17 `POST /v1/notifications/read-all` — `notification.MarkAllRead`

Tanpa body. Menandai dibaca semua notifikasi yang **terlihat** oleh pengguna di farm aktif dan dibuat ≤ waktu permintaan. Respons `200`: `{ "data": { "marked_count": 5, "unread_count": 0 } }`. Idempoten secara alami ⚠. Tombol `Tandai semua dibaca` nonaktif di aplikasi bila `unread_count = 0`.

### 5.18 `GET /v1/documents/{type}/{id}` — `document.Get`

`type` = §3.11; `id` = ID dokumen sumber (invoice, nota timbang, kwitansi, surat jalan, atau gaji).

Respons `200` (siap):
```json
{ "data": { "type": "invoice", "id": "…", "status": "ready", "number": "INV-2026-10-0019",
            "file_name": "Invoice-INV-2026-10-0019.pdf", "page_count": 1,
            "content_type": "application/pdf", "size": 84211,
            "url": "https://…signed…", "url_expires_at": "2026-11-22T09:05:00+07:00" } }
```
Respons `202` (masih dibuat; header `Retry-After: 2`): `{ "data": { "type": "invoice", "id": "…", "status": "processing" } }` — aplikasi menampilkan `Menyiapkan dokumen…` dan mengulang `GET` yang sama (maks. ± 30 detik, lalu state `gagal`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | `type` tidak dikenal; dokumen tidak ada / milik farm lain |
| 403 | `forbidden` | tanpa izin jenis dokumen (§3.11) |
| 409 | `state_conflict` | dokumen belum bisa dicetak: `payroll-slip` sebelum gaji berstatus dibayar; dokumen berstatus draft ⚠ — pesan ⚠ `Dokumen belum tersedia untuk status ini.` |
| 500 | `internal` | pembuatan PDF gagal → state `Dokumen tidak bisa dimuat` + `Coba Lagi` |

Aturan:
- PDF dibuat server dari data + templat (templat diatur di web). Hasil di-cache per (dokumen, `version` dokumen, templat); perubahan dokumen membatalkan cache.
- `url` berumur ≤ 5 menit, sekali unduh cukup; aplikasi mengunduh ke cache privat lalu merender (`PdfRenderer`). Untuk **Unduh/Bagikan** setelah kedaluwarsa, panggil ulang endpoint ini. URL tidak boleh dicatat di log.
- **Uang**: isi PDF invoice, kwitansi, dan slip gaji memuat rupiah; aksesnya dibuka oleh izin jenis dokumen (`invoice.view`, `payment.view`, `payroll.view`) — bukan `finance.view` — sejalan dengan layar asalnya. JSON respons sendiri tidak memuat field uang. ABK tidak memiliki satu pun izin di §3.11.
- `page_count` dipakai untuk `Halaman 1 dari N`; `file_name` dipakai untuk subjudul dan toast `Tersimpan di perangkat: {namaBerkas}`.
- Setiap pembuatan URL dicatat di audit (siapa, dokumen, `request_id`).

### 5.19 `POST /v1/uploads` — `upload.Create` 🔁

`multipart/form-data`:

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `file` | berkas | ya | tepat satu bagian; tidak kosong | ⚠ `Berkas wajib dipilih.` |
| | | | tipe dideteksi dari **isi** (bukan nama/`Content-Type` klien): JPEG/PNG/WebP, atau PDF bila `purpose` mengizinkan (§3.12) | ⚠ `Jenis berkas tidak didukung. Gunakan JPG, PNG, WebP, atau PDF.` (`code: not_allowed`) |
| | | | gambar ≤ 5 MB; PDF ≤ 10 MB | ⚠ `Ukuran berkas terlalu besar. Maksimal 5 MB untuk gambar dan 10 MB untuk PDF.` (`code: too_large`) |
| `purpose` | enum §3.12 | ya | nilai dikenal | ⚠ `Tujuan unggahan tidak valid.` |

Respons `201`: `{ "data": { "id": "…", "content_type": "image/jpeg", "size": 183422 } }`

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa izin `purpose` (§3.12) |
| 422 | `validation_failed` | lihat tabel (`fields[].field` = `file` / `purpose`) |

Aturan:
- Berkas disimpan privat, berlingkup (farm, pengunggah, `purpose`); hanya pengunggah yang boleh merujuk `id`-nya, sekali, dalam 24 jam, dan hanya pada field yang `purpose`-nya cocok — selain itu endpoint perujuk menjawab `422 reference_not_found`. Unggahan yang tidak dirujuk dihapus setelah 24 jam.
- Metadata EXIF (termasuk lokasi) dibuang; nama berkas asli tidak dipakai sebagai nama simpan. Tidak ada URL publik; tampilan kembali lewat URL bertanda tangan pada objek pemiliknya.
- Hash idempotensi dihitung dari `purpose` + checksum isi berkas.

### 5.20 `GET /v1/lookups/{name}` — `lookup.List`

Kerangka umum sheet pemilih (P-02). **Nama lookup, izin minimum, kolom yang dicari, parameter saringan, dan isi `extra` ditulis di dokumen modul pemiliknya**; dokumen ini hanya mengikat kontrak berikut.

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `q` | string | tidak | 0–64 karakter; kosong = semua (debounce 300 ms di aplikasi) |
| `limit`, `cursor` | | tidak | KONV §5 (bawaan 20) |
| `ids` | string | tidak | UUID dipisah koma (maks. 50) — mengambil label butir terpilih saat form ubah dibuka; mengabaikan `q` |
| `exclude_ids` | string | tidak | UUID dipisah koma — butir yang sudah dipilih tidak dikembalikan |
| *(saringan khusus)* | | | per lookup, mis. induk-anak `pen_id` untuk blok |

Respons `200`:
```json
{ "data": [ { "id": "…", "label": "Kandang 2", "sublabel": "4 blok", "disabled": false } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | `name` tidak terdaftar |
| 403 | `forbidden` | tanpa izin minimum lookup itu |
| 400 | `bad_request` | parameter saringan tak dikenal untuk lookup itu |

Aturan kerangka:
- `name`: `kebab-case` jamak bahasa Inggris. Semua lookup berlingkup `X-Farm-Id` dan hanya mengembalikan butir **aktif** kecuali dokumen pemilik menyatakan lain.
- `label`/`sublabel` siap tampil dan **tidak pernah memuat rupiah** kecuali dokumen pemilik menandainya 💰 dengan izinnya; `extra` tunduk aturan yang sama.
- `disabled=true` → butir tampil redup, tidak dapat diketuk; alasannya (mis. ` · sudah dipilih`) menjadi bagian `sublabel`.
- Urutan bawaan: `label` menaik. `page.total = 0` tanpa `q` → `Belum ada data` / `Data dasar dikelola di website.`; dengan `q` → `Tidak ada pilihan yang cocok` / `Ubah kata pencarian.` (copy aplikasi).
- Izin lookup = izin **baca** entitasnya atau izin **kelola** form pemakainya, mana pun yang dimiliki (agar pemilih tetap berfungsi bagi peran yang boleh mengisi form tetapi tidak boleh membuka daftar entitas itu) ⚠.

### 5.21 `GET /v1/health` — `system.Health`

Publik, tanpa header wajib, tidak terkena 426/pemeliharaan/pembatas laju pengguna. Respons `200`: `{ "data": { "status": "ok" } }`; basis data/penyimpanan tak terjangkau → `503` dengan `{ "data": { "status": "unavailable" } }` ⚠ (bukan amplop galat; untuk pemantau/penyeimbang beban). Tidak memuat versi maupun detail infrastruktur (versi ada di `/v1/meta`).

### 5.22 `POST /v1/auth/forgot-password` — `identity.ForgotPassword`

Publik, tanpa `Idempotency-Key` (sama dengan login). Body: `email` (string, wajib; pesan sama dengan §5.1).

Respons `204` **selalu sama**, baik email terdaftar maupun tidak, supaya keberadaan akun tidak bocor. Bila akunnya aktif dan punya farm, server mengirim tautan sekali pakai ke halaman *Atur Kata Sandi* (`07` §6.3.2) yang berlaku **30 menit**. Password lama tetap berlaku sampai tautan dipakai. Paling banyak 3 tautan per akun per jam; selebihnya diabaikan diam-diam.

| HTTP | `error.code` | Kapan | Pesan ⚠ |
|---|---|---|---|
| 409 | `state_conflict` | pengiriman email belum aktif di server | `Lupa password lewat email belum aktif. Hubungi admin farm.` |
| 429 | `rate_limited` | > 5 permintaan/menit per IP | §5.1 |

### 5.23 `POST /v1/me/email-code` — `account.SendEmailCode` 🔁

Mengirim kode 6 digit ke email akun pemanggil. Body: `purpose` = `first_login` \| `change_password`.

Respons `200`: `{ "data": { "email_masked": "b***@example.com", "expires_at": "…", "resend_after": 60 } }`. Kode berlaku **10 menit**, sekali pakai, dan hanya untuk `purpose` serta alamat email saat dikirim. Kode baru membatalkan kode sebelumnya.

| HTTP | `error.code` | Kapan | Pesan ⚠ |
|---|---|---|---|
| 409 | `state_conflict` | `purpose` tidak diperlukan akun ini | `Kode email tidak diperlukan untuk akun ini.` |
| 422 | `email_failed` | server email menolak atau tidak terjangkau; ulangi dengan `Idempotency-Key` baru | `Email gagal dikirim. Coba lagi beberapa saat lagi, atau hubungi admin farm.` |
| 429 | `rate_limited` | < 60 detik sejak kode terakhir, atau > 5 kode/jam; `Retry-After` | `Kode baru saja dikirim. Tunggu sebentar sebelum meminta lagi.` · `Terlalu banyak permintaan kode. Coba lagi nanti.` |

Kode salah dijawab `422 validation_failed` pada field `email_code`: `Kode salah. Periksa lagi email Anda.` ⚠. Setelah 5 kali salah, kedaluwarsa, atau sudah dipakai: `Kode sudah tidak berlaku. Minta kode baru.` ⚠. Hanya sidik kode yang disimpan; kode tidak masuk log.

### 5.24 `POST /v1/me/first-login` — `account.CompleteFirstLogin` 🔁

Menyelesaikan login pertama akun yang passwordnya dibuatkan admin. Berlaku bila sakelar *login pertama* di Pengaturan → Email menyala (`07` §6.1.8) dan `Me.must_change_password=true`.

Selama belum selesai, semua endpoint menjawab `403 password_change_required`, kecuali `GET /v1/me`, `POST /v1/auth/logout`, §5.23, dan endpoint ini. Token API (`07` §6.1.6) tidak terpengaruh dan tidak bisa memakai §5.23–§5.24.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `email_code` | string | ya | 6 digit, `purpose=first_login` | §5.7 / §5.23 |
| `new_password` | string | ya | 8–128; berbeda dari password sementara | sama dengan §5.7 |

Respons `204`: password diganti, email tercatat terverifikasi, sesi lain dan undangan yang tersisa dicabut; sesi pemanggil tetap. `409 state_conflict` `Akun ini tidak perlu verifikasi login pertama.` ⚠ bila tidak berlaku.

## 6. Asumsi & pertanyaan

### Pertanyaan terbuka (perlu jawaban produk/backend)

- **P-1 ⚠ Izin `management`, `cold-storage`, `auditor`.** Tidak didefinisikan di spesifikasi. Dokumen ini mengandaikan: `management` punya izin `*.view` + `finance.view` tanpa `*.manage`; `cold-storage` punya `dashboard.view`, `inventory.*`, `shipment.*` tanpa `finance.view`/`scan.use`/`report.view`/`task.view`; `auditor` hanya `*.view` tanpa `scan.use`. Mohon daftar resminya, serta nilai `home_variant` tiap peran.
- **P-2 ⚠ Kontak admin farm.** Per farm atau satu untuk seluruh sistem? Dokumen ini: per farm, hanya terkirim di `/v1/meta` bila terautentikasi; layar Login tidak menampilkan kontak. Bentuk kontak (nama + telepon, atau tautan WhatsApp)?
- **P-3 ⚠ Izin tombol Kelola di Web** untuk `users_access`, `import_excel`, `document_templates`, `system_settings`, dan `audit_trail` (spesifikasi menyebut berbasis peran, sedangkan aturan RBAC melarang cek nama peran) — usul izin baru `user.manage`, `import.manage`, `template.manage`, `system.manage`, `audit.view`.
- **P-4 ⚠ Butir Perlu Perhatian tanpa copy lengkap**: `unweighed_livestock`, `pen_almost_full`, `pending_approvals` hanya punya label ringkas di spesifikasi; judul/subjudul/tujuan di §3.5 adalah usulan. “Persetujuan” merujuk persetujuan apa (gaji, mutasi, penyesuaian stok)?
- **P-5 ⚠ Jenis notifikasi di luar tujuh contoh** (gaji, pembayaran diterima, stok produk kedaluwarsa, tugas ditugaskan/ditolak): belum ada judul/pesan/tingkat. Tingkat bawaan enam jenis di §3.10 juga usulan (spesifikasi hanya menetapkan `Kematian ternak` = penting). Apakah ABK hanya menerima notifikasi kandang penempatannya?
- **P-6 ⚠ Akun aktif tanpa farm.** Dijawab `403 account_inactive` (kalimat “Akun Anda nonaktif”). Perlu kode/kalimat tersendiri?
- **P-7 ⚠ Nama sapaan** (`Pak Dian`, `Bu Sarah`, `Agus`): field `display_name` diisi admin di web, atau diturunkan dari nama? Bawaan: nama depan.
- **P-8 ⚠ Multi-farm.** Diasumsikan didukung (izin per farm, `X-Farm-Id`). Bila rilis 1 hanya satu farm, `GET /v1/farms` tetap ada tetapi selalu satu butir.
- **P-9 ⚠ Slip gaji**: nama berkas (`Slip-Gaji-{nama}-{YYYY-MM}.pdf`) dan apakah ABK boleh membuka slip **miliknya sendiri** (saat ini tidak: ABK tanpa `payroll.view`).

### Keputusan yang diambil di dokumen ini

- ⚠ `error.message` galat global/login = **judul + pesan** spesifikasi digabung menjadi satu kalimat banner; aplikasi yang punya layar khusus memakai string sendiri berdasarkan kode.
- ⚠ Satu endpoint beranda (`/v1/home`) dan satu endpoint menu (`/v1/menu`, mencakup Aksi Cepat + bottom nav) alih-alih endpoint per peran.
- ⚠ Teks *Perlu Perhatian* dan notifikasi (`title`, `subtitle`, `message`) dirender server (termasuk format ringkas `Rp 9,8 jt`) agar bagian rupiah bisa dibuang di server; angka KPI tetap integer rupiah penuh dan diringkas aplikasi.
- ⚠ Pemetaan `action_key` → izin (§3.6), `search_type` → izin (§3.9), `upload_purpose` → izin (§3.12): diturunkan agar cocok dengan matriks peran di spesifikasi; `purchase` memakai `feed.manage`.
- ⚠ `Target` memakai ID layar `AFMS-NNN` + `params`; nilai `params` (`status=overdue`, `tab=weight`, …) harus diselaraskan dengan enum dokumen modul masing-masing.
- ⚠ Bahasa disimpan sebagai `Me.language` lewat `PATCH /v1/me` (tanpa endpoint khusus); bahasa pesan server tetap dari `Accept-Language`.
- ⚠ Scan memakai query `?code=` (bukan segmen path) karena isi QR sembarang bisa memuat karakter tak aman; `source` hanya membedakan kalimat 404.
- ⚠ `document_type` di path berbahasa Inggris (`weighing-note`, `receipt`, `delivery-note`, `payroll-slip`); aplikasi memetakan dari `jenis` rute. Pembuatan PDF boleh asinkron (`202` + `Retry-After`).
- ⚠ Tanpa 🔁: `auth/*` (belum ada identitas / semantik rotasi sendiri) dan `notifications/*/read`, `read-all` (idempoten alami). Dengan 🔁: `me/password`, `uploads`.
- ⚠ Ganti password mencabut sesi lain; pembatas laju 5/menit. Login tidak membedakan email tak dikenal dari password salah.
- ⚠ Field baru di luar spesifikasi: `short_name` farm, `display_name`, `LookupItem.extra`, `lookups?ids=&exclude_ids=`, `home.stock_alerts`, retensi notifikasi 90 hari, `health` 503 tanpa amplop galat.
- ⚠ Hasil pencarian `partner` diarahkan ke AFMS-606 (spesifikasi tidak menulis tujuannya); *Perlu Perhatian* `unpaid_purchases` ke AFMS-304.
- ⚠ Semua kalimat bertanda ⚠ pada kolom *Pesan galat* (login kosong, telepon, bahasa, unggah, dokumen) tidak ada di spesifikasi layar dan perlu persetujuan copy.
