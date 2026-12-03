# 06 · Keuangan, Mitra, Tim Kandang, dan Laporan

> Mengikuti `../API-CONVENTIONS.md` sepenuhnya (amplop §4, daftar §5, galat §6, idempotensi §7, izin & 💰 §8, lookup §10). Dokumen ini hanya menulis hal yang spesifik modul.
> Sumber kebutuhan: `docs/spec/rinci/11-keuangan.md`, `12-tugas-laporan.md`, `13-tim-kandang.md`, `14-mitra-web-keluar.md` (AFMS-605/606), `15-desain-pelengkap.md` (P-04 s.d. P-09), `RBAC.md`, `SCOPE-MOBILE-VS-WEB.md`.
> Tanda: 💰 = field uang (dihilangkan dari JSON tanpa izin pembukanya) · 🔁 = wajib `Idempotency-Key` · ⚠ = keputusan dokumen ini / kalimat baru yang tidak ada di spesifikasi layar (lihat §6).

## 1. Cakupan

| Layar | Nama | Paket Go |
|---|---|---|
| AFMS-601 | Biaya (+ sheet Rincian Biaya, Saring Biaya) | `expense` |
| AFMS-602 | Catat / Ubah Biaya (+ sheet Kategori Biaya) | `expense`, `lookup` |
| AFMS-603 | Pendapatan | `revenue` |
| AFMS-604 | Profitabilitas | `profitability` |
| AFMS-605 | Mitra | `partner` |
| AFMS-606 | Detail Mitra (tab Ternak / Kontrak / Ledger) | `partner` |
| AFMS-701 | Data ABK | `employee` |
| AFMS-702 | Detail ABK (tab Tugas / Perpindahan / Gaji) | `employee`, `task`, `stafftransfer`, `payroll` |
| AFMS-703 + P-06 | Tambah / Ubah ABK | `employee`, `lookup` |
| AFMS-704 | Tugas | `task` |
| AFMS-705 + P-04 | Detail Tugas (Tandai Selesai, Verifikasi, Tolak, Tindakan Lain) | `task` |
| AFMS-706 + P-05 | Buat / Ubah Tugas | `task`, `lookup` |
| AFMS-707 | Perpindahan ABK | `stafftransfer` |
| AFMS-708 + P-07 | Catat Perpindahan ABK | `stafftransfer` |
| AFMS-709 | Performa ABK / Performa Saya | `performance` |
| AFMS-710 + P-08 | Detail Performa ABK | `performance` |
| AFMS-711 | Gaji Tim Kandang | `payroll` |
| AFMS-712 + P-09 | Detail Gaji (Setujui, Catat Pembayaran, Slip) | `payroll` |
| AFMS-801 | Pusat Laporan | `report` |
| AFMS-802 | Tampilan Laporan (Saring, Bagikan) | `report` |

**Di luar cakupan (web-only, tidak didesain):** void biaya, Adjustment periode tertutup, tutup periode, pendapatan manual, tambah/ubah mitra, kontrak, klaim, settlement, pembuatan gaji bulanan, pembatalan persetujuan/pembayaran gaji, pembuatan akun login ABK, master kategori biaya / jabatan / master tugas, hapus riwayat perpindahan.

**Dipakai dari dokumen lain (tidak didefinisikan di sini):** `POST /v1/uploads` (§9 konvensi; `purpose` = `task_proof`, `employee_photo`), `GET /v1/documents/{type}/{id}` untuk slip gaji, lookup `suppliers`, `pens`, `blocks`, `products` (nama lookup mengikuti dokumen modul pemiliknya ⚠).

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/expenses` | `finance.view` | AFMS-601 | `expense.List` | |
| POST | `/v1/expenses` | `finance.manage` | AFMS-602 | `expense.Create` | 🔁 |
| GET | `/v1/expenses/{id}` | `finance.view` | AFMS-601 (sheet Rincian), AFMS-602 (ubah) | `expense.Get` | |
| PATCH | `/v1/expenses/{id}` | `finance.manage` | AFMS-602 (ubah) | `expense.Update` | |
| GET | `/v1/revenues` | `finance.view` | AFMS-603 | `revenue.List` | |
| GET | `/v1/profitability` | `finance.view` | AFMS-604 | `profitability.Get` | |
| GET | `/v1/partners` | `partner.view` | AFMS-605 | `partner.List` | |
| GET | `/v1/partners/{id}` | `partner.view` | AFMS-606 | `partner.Get` | |
| GET | `/v1/partners/{id}/livestock` | `partner.view` | AFMS-606 tab Ternak | `partner.ListLivestock` | |
| GET | `/v1/partners/{id}/contracts` | `partner.view` | AFMS-606 tab Kontrak | `partner.ListContracts` | |
| GET | `/v1/partners/{id}/ledger` | `finance.view` | AFMS-606 tab Ledger | `partner.ListLedger` | |
| GET | `/v1/employees` | `employee.view` | AFMS-701 | `employee.List` | |
| POST | `/v1/employees` | `employee.manage` | AFMS-703 (tambah), P-06 | `employee.Create` | 🔁 |
| GET | `/v1/employees/{id}` | `employee.view` | AFMS-702, AFMS-703 (ubah), AFMS-708 | `employee.Get` | |
| PATCH | `/v1/employees/{id}` | `employee.manage` | AFMS-703 (ubah), P-06 | `employee.Update` | |
| GET | `/v1/tasks` | `task.view` | AFMS-704, AFMS-702 tab Tugas | `task.List` | |
| POST | `/v1/tasks` | `task.manage` | AFMS-706 (buat), P-05 | `task.Create` | 🔁 |
| GET | `/v1/tasks/{id}` | `task.view` | AFMS-705, AFMS-706 (ubah) | `task.Get` | |
| PATCH | `/v1/tasks/{id}` | `task.manage` | AFMS-706 (ubah), P-04 | `task.Update` | |
| POST | `/v1/tasks/{id}/start` | `task.manage` | AFMS-705 | `task.Start` | 🔁 |
| POST | `/v1/tasks/{id}/complete` | `task.manage` | AFMS-705 (sheet Tandai Selesai) | `task.Complete` | 🔁 |
| POST | `/v1/tasks/{id}/verify` | `task.manage` | AFMS-705 (sheet Verifikasi Tugas) | `task.Verify` | 🔁 |
| POST | `/v1/tasks/{id}/reject` | `task.manage` | AFMS-705 (sheet Tolak) | `task.Reject` | 🔁 |
| POST | `/v1/tasks/{id}/cancel` | `task.manage` | P-04 (sheet Batalkan Tugas) | `task.Cancel` | 🔁 |
| POST | `/v1/tasks/{id}/reopen` | `task.manage` | P-04 (dialog Buka lagi) | `task.Reopen` | 🔁 |
| GET | `/v1/employee-transfers` | `employee.view` | AFMS-707, AFMS-702 tab Perpindahan | `stafftransfer.List` | |
| POST | `/v1/employee-transfers` | `employee.manage` | AFMS-708, P-07 | `stafftransfer.Create` | 🔁 |
| GET | `/v1/performance` | `performance.view` | AFMS-709 | `performance.List` | |
| GET | `/v1/performance/{id}` | `performance.view` | AFMS-710, AFMS-709 (Performa Saya) | `performance.Get` | |
| POST | `/v1/performance/{id}/notes` | `performance.manage` | AFMS-710, P-08 | `performance.CreateNote` | 🔁 |
| GET | `/v1/payrolls` | `payroll.view` | AFMS-711, AFMS-702 tab Gaji | `payroll.List` | |
| GET | `/v1/payrolls/{id}` | `payroll.view` | AFMS-712 | `payroll.Get` | |
| POST | `/v1/payrolls/{id}/approve` | `payroll.manage` | P-09 (dialog Setujui) | `payroll.Approve` | 🔁 |
| POST | `/v1/payrolls/{id}/pay` | `payroll.manage` | P-09 (sheet Catat Pembayaran Gaji) | `payroll.Pay` | 🔁 |
| GET | `/v1/reports` | `report.view` | AFMS-801 | `report.List` | |
| GET | `/v1/reports/{id}` | `report.view` | AFMS-802 | `report.Run` | |
| POST | `/v1/reports/{id}/exports` | `report.view` | AFMS-802 (sheet Bagikan Laporan) | `report.Export` | 🔁 |
| GET | `/v1/lookups/expense-categories` | `finance.view` | AFMS-602 (sheet Kategori), AFMS-601 (Saring) | `lookup.ExpenseCategories` | |
| GET | `/v1/lookups/partners` | `partner.view` | AFMS-602 (Mitra) | `lookup.Partners` | |
| GET | `/v1/lookups/employees` | `employee.view` | AFMS-706 (PIC, petugas), AFMS-708 (ABK) | `lookup.Employees` | |
| GET | `/v1/lookups/positions` | `employee.view` | AFMS-703 (Jabatan) | `lookup.Positions` | |
| GET | `/v1/lookups/task-templates` | `task.view` | AFMS-706 (Jobdesk) | `lookup.TaskTemplates` | |
| GET | `/v1/lookups/task-categories` | `task.view` | AFMS-706 (Kategori), AFMS-704 (saring) | `lookup.TaskCategories` | |

Jumlah: **43 endpoint**.

Catatan izin (rinci per endpoint di §5):
- **Pengelola tim** = pengguna dengan `employee.manage` (padanan `peran = manajer` di prototipe). Dipakai sebagai syarat **tambahan** pada endpoint tugas tertentu karena `task.manage` juga dimiliki ABK ⚠ (§6 no. 1).
- **Lingkup diri** = akun yang terhubung ke satu baris Data ABK (`employees.user_id`) dan bukan pengelola. Lingkup dihitung server, tidak pernah dikirim klien sebagai klaim.
- Gaji seluruhnya di balik `payroll.view` / `payroll.manage`; `finance.view` **tidak** membuka field gaji.

## 3. Enum

### 3.1 Keuangan

| Enum | Nilai | Label di aplikasi |
|---|---|---|
| `expense_group` | `purchase` | Pembelian Ternak |
| | `feed` | Pakan |
| | `medical` | Obat & Vaksin |
| | `slaughter` | Pemotongan |
| | `transport` | Transport |
| | `labor` | Tenaga Kerja/ABK |
| | `operational` | Operasional |
| | `other` | Lainnya |
| `expense_status` | `posted` | Posted |
| | `void` | Void |
| `expense_source` | `manual` | Manual |
| | `system` | Sistem |
| `revenue_status` | `posted` | chip `Posted` · lencana `Terposting` |
| | `void` | chip `Void` · lencana `Dibatalkan` |
| `revenue_source` | `invoice` | `Sumber: {nomor invoice}` (bisa dibuka) |
| | `manual` | `Manual` |
| `profitability_view` | `pen` | Kandang |
| | `product` | Produk |
| `product_group` ⚠ | `live_animal` | Hewan hidup |
| | `carcass` | Karkas |
| | `meat_cut` | Daging potong |
| | `service` | Jasa aqiqah & pupuk |

### 3.2 Mitra

| Enum | Nilai | Label di aplikasi |
|---|---|---|
| `partner_status` | `active` | Aktif |
| | `settled` | Lunas |
| `partner_scheme` | `profit_sharing` | Bagi hasil |
| | `custody` | Titip ternak |
| `contract_status` | `active` | Aktif |
| | `completed` | Selesai |
| `ledger_direction` | `increase` | menambah kewajiban (`+ Rp …`, merah) |
| | `decrease` | mengurangi kewajiban (`− Rp …`, hijau) |

### 3.3 Tim kandang

| Enum | Nilai | Label di aplikasi |
|---|---|---|
| `employee_status` | `active` | Aktif |
| | `inactive` | Nonaktif |
| `shift` | `morning` | Pagi / Shift Pagi |
| | `afternoon` | Siang / Shift Siang |
| | `night` | Malam / Shift Malam |
| `task_status` | `not_started` | Belum Dikerjakan |
| | `in_progress` | Proses |
| | `overdue` | Terlambat |
| | `rejected` | Ditolak / Perlu Perbaikan |
| | `completed` | Selesai |
| | `verified` | Diverifikasi |
| | `cancelled` | Dibatalkan |
| `task_status_group` | `open` | Masih terbuka (= `overdue` + `rejected` + `in_progress` + `not_started`) |
| | `overdue` | Terlambat |
| | `done` | Selesai (= `completed` + `verified`) |
| | `all` | Semua status |
| `task_scope` | `mine` | Tugas Saya |
| | `all` | Semua |
| `task_source` | `template` | Dari Master Tugas |
| | `custom` | Tulis sendiri |
| `task_assignee_role` | `primary` | PIC Utama |
| | `assistant` | Pendamping |
| `task_event` | `created` | Tugas dibuat |
| | `started` | Mulai dikerjakan |
| | `completed` | Ditandai selesai |
| | `verified` | Diverifikasi |
| | `rejected` | Ditolak — perlu perbaikan |
| | `cancelled` | Tugas dibatalkan |
| | `reopened` | Tugas dibuka lagi |
| `staff_transfer_type` | `pen` | Kandang |
| | `block` | Blok |
| | `shift` | Shift |
| | `combination` | Kombinasi |
| | `entry` | Masuk |
| `performance_scope` | `team` | varian daftar `Performa ABK` |
| | `self` | varian `Performa Saya` |
| `kpi_key` | `task_completion` | Penyelesaian tugas |
| | `punctuality` | Ketepatan waktu |
| | `shift_attendance` | Kehadiran shift |
| `tone` | `success` \| `warning` \| `danger` \| `info` \| `neutral` | nada warna (`DESIGN.md` §2.5); tidak berlabel |
| `payroll_status` | `draft` | Draft |
| | `approved` | Disetujui |
| | `paid` | Dibayar |
| `payroll_payment_method` | `transfer` | Transfer |
| | `cash` | Tunai |

### 3.4 Laporan

| Enum | Nilai | Label di aplikasi |
|---|---|---|
| `report_group` | `livestock` | Ternak |
| | `operations` | Operasional |
| | `slaughter_warehouse` | Pemotongan & Gudang |
| | `sales_finance` | Penjualan & Keuangan |
| | `partner` | Mitra |
| | `control` | Kontrol |
| `report_period` | `today` | Hari Ini |
| | `this_week` | Minggu Ini |
| | `this_month` | Bulan Ini |
| | `this_year` | Tahun Ini |
| | `all` | Semua (hanya di AFMS-802) |
| | `custom` | Pilih Tanggal |
| `report_column_type` | `text` \| `date` \| `datetime` \| `integer` \| `number` \| `percent` \| `money` \| `weight` \| `boolean` \| `status` | menentukan format & perataan sel |
| `report_filter_type` | `select` \| `lookup` \| `boolean` | jenis pemilih di sheet Saring Laporan |
| `export_format` | `pdf` | PDF |
| | `xlsx` | Excel |
| | `csv` | CSV |

## 4. Skema

Objek rujukan ringkas yang dipakai berulang: `Ref` = `{ "id": "…", "name": "…" }`; `DocRef` = `{ "id": "…", "number": "…" }`.

### 4.1 `Expense`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `BIAYA-2026-11-0024`; dibuat server |
| `date` | date | tanggal biaya |
| `status` | `expense_status` | |
| `source` | `expense_source` | |
| `source_ref` | string \| null | rujukan transaksi sumber untuk biaya sistem (`feed-tx-48`, `payroll-22`); `null` untuk manual |
| `category` | `Ref` | kategori biaya |
| `group` | `expense_group` | turunan dari kategori |
| `amount` 💰 | int | `finance.view` (selalu ada — endpoint sendiri menuntut izin ini) |
| `description` | string \| null | keterangan |
| `supplier` | `Ref` \| null | supplier / vendor |
| `allocation` | object | `{ "pen": Ref\|null, "livestock": {"id","eartag"}\|null, "partner": Ref\|null, "product": Ref\|null }` |
| `void_reason` | string \| null | hanya saat `status = void` |
| `voided_at` | datetime \| null | |
| `created_by` | `Ref` \| null | `null` untuk biaya sistem |
| `created_at`, `updated_at` | datetime | |
| `version` | int | untuk `PATCH`; hanya di respons detail |
| `allowed_actions` | string[] | `edit` |

### 4.2 `Revenue`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `REV-2026-11-0012` |
| `date` | date | |
| `status` | `revenue_status` | |
| `party_name` | string | nama customer / sumber (baris 2 kartu) |
| `category_name` | string | mis. `Penjualan domba` |
| `description` | string \| null | mis. `Paket sate` |
| `total_amount` 💰 | int | `finance.view` |
| `source` | `revenue_source` | |
| `invoice` | `DocRef` \| null | terisi bila `source = invoice`; aplikasi menautkan ke AFMS-510 bila pengguna punya `invoice.view` |

### 4.3 `ProfitabilityRow`

| Field | Tipe | Keterangan |
|---|---|---|
| `name` | string | `Kandang 1`, `Tanpa kandang (umum)`, `Hewan hidup` — teks siap tampil dari server |
| `pen_id` | UUID \| null | terisi pada `view=pen`; `null` untuk baris umum |
| `product_group` | `product_group` \| null | terisi pada `view=product` |
| `head_count` | int \| null | `84 ekor`; `null` → `—` |
| `revenue_amount` 💰 | int | `finance.view` |
| `cost_amount` 💰 | int | `finance.view` |
| `profit_amount` 💰 | int | boleh negatif |
| `margin_percent` | number \| null | 1 desimal; `null` bila pendapatan 0 (→ `—`) |

### 4.4 `Partner`, `PartnerLivestock`, `PartnerContract`, `PartnerLedgerEntry`

| Field (`Partner`) | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `name` | string | |
| `status` | `partner_status` | |
| `scheme` | `partner_scheme` | |
| `pic_name` | string \| null | PIC mitra |
| `active_livestock_count` | int | `0` → aplikasi menulis `Tanpa ternak aktif` |
| `pen_names` | string[] | kandang tempat ternak aktif (`["Kandang 2"]`) |
| `liability_amount` 💰 | int | `finance.view`; tanpa izin field tidak dikirim |
| `position` | object | **hanya detail**: `{ "in_stock_count": 42, "dead_count": 1, "total_weight_g": 3240000, "liability_amount": 18750000 }` — `liability_amount` 💰 `finance.view` |
| `allowed_actions` | string[] | **hanya detail**: `view_ledger` |

| Field (`PartnerLivestock`) | Tipe | Keterangan |
|---|---|---|
| `livestock_id` | UUID | tautan ke Detail Ternak bila `livestock.view` |
| `eartag` | string | |
| `pen_name` | string \| null | |
| `entry_date` | date | `Masuk 2 Sep 2026` |
| `last_weight_g` | int \| null | bobot terakhir |

| Field (`PartnerContract`) | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `KTR-2026-0007` (tanpa bulan; apa adanya) |
| `status` | `contract_status` | |
| `scheme` | `partner_scheme` | |
| `share_ratio` | object \| null | `{ "first": 60, "second": 40 }` → `60 : 40`; `null` untuk skema tanpa rasio. Pihak mana yang pertama: §6 no. 14 |
| `start_date`, `end_date` | date | |
| `livestock_count` | int | jumlah ternak kontrak |
| `active_livestock_count` | int | `0` dengan `livestock_count > 0` → `(semua sudah keluar)` |
| `pen_names` | string[] | |

| Field (`PartnerLedgerEntry`) | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `date` | date | |
| `description` | string | `Bagi hasil siklus Oktober` |
| `direction` | `ledger_direction` | |
| `amount` 💰 | int | selalu positif; tanda dari `direction` |
| `balance_after_amount` 💰 | int | saldo berjalan dari server |

### 4.5 `Employee`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `name` | string | |
| `photo_url` | string \| null | URL bertanda tangan ≤ 5 menit; `null` → avatar inisial |
| `status` | `employee_status` | |
| `position` | `Ref` \| null | jabatan |
| `placement` | `Placement` \| null | `null` = `Belum ditempatkan` |
| `has_login_account` | bool | `Terhubung akun login`; hanya-baca |
| `phone` | string \| null | **hanya detail**, hanya untuk `employee.manage` atau diri sendiri ⚠ |
| `join_date` | date \| null | **hanya detail** |
| `notes` | string \| null | **hanya detail**, hanya `employee.manage` ⚠ |
| `monthly_performance` | object | **hanya detail** — lihat `employee.Get` |
| `salary` 💰 | object | **hanya detail**, `payroll.view`: `{ "base_salary_amount", "incentive_amount", "deduction_amount" }`; hanya-baca; tanpa izin objek tidak dikirim |
| `version` | int | **hanya detail** |
| `allowed_actions` | string[] | **hanya detail**: `edit`, `record_transfer` |

`Placement` = `{ "pen": Ref, "block": Ref, "shift": "morning", "since_date": "2026-11-17" }`.

Daftar (`employee.List`) **tidak pernah** memuat `salary`, `phone`, `notes`.

### 4.6 `Task`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `TUGAS-2026-11-0041` |
| `title` | string | nama jobdesk atau nama tugas tulis-sendiri |
| `description` | string \| null | catatan pembuat |
| `status` | `task_status` | `overdue` ditentukan server |
| `category` | `Ref` \| null | |
| `date` | date | tanggal tugas = acuan keterlambatan |
| `pen` | `Ref` \| null | |
| `block` | `Ref` \| null | `null` dengan `pen` terisi → `semua blok` |
| `pic` | `Ref` | PIC utama (id = `employee_id`) |
| `started_at` | datetime \| null | |
| `completed_at` | datetime \| null | |
| `is_on_time` | bool \| null | `null` sebelum selesai |
| `source` | `task_source` | **detail** |
| `template` | `Ref` \| null | **detail** — `Master tugas` |
| `assignees` | object[] | **detail**: `{ "employee_id", "name", "shift", "role" }` |
| `created_by` | `Ref` | **detail** |
| `completion_note` | string \| null | **detail** |
| `proof_photo_url` | string \| null | **detail**; URL bertanda tangan |
| `verification` | object \| null | **detail**: `{ "by_name", "at", "note" }` |
| `rejection` | object \| null | **detail**; terisi selama `status = rejected`: `{ "by_name", "at", "note" }` (banner `Perlu perbaikan`) |
| `cancellation` | object \| null | **detail**: `{ "by_name", "at", "reason" }` |
| `history` | object[] | **detail**: `{ "event": task_event, "at", "actor_name", "note" }`, urut naik |
| `version` | int | **detail** |
| `allowed_actions` | string[] | `edit`, `start`, `complete`, `verify`, `reject`, `cancel`, `reopen` |

### 4.7 `StaffTransfer`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `employee` | `Ref` | |
| `effective_date` | date | |
| `type` | `staff_transfer_type` | ditentukan server |
| `from` | object \| null | `{ "pen": Ref, "block": Ref, "shift" }`; `null` untuk `entry` |
| `to` | object | bentuk sama |
| `reason` | string | |
| `created_by` | `Ref` | |
| `created_at` | datetime | |

### 4.8 `PerformanceSummary`, `PerformanceDetail`, `PerformanceNote`

| Field (`PerformanceSummary`) | Tipe | Keterangan |
|---|---|---|
| `employee_id` | UUID | dipakai sebagai `{id}` di `/v1/performance/{id}` |
| `employee_name` | string | |
| `month` | month | `2026-10` |
| `score` | int | 0–100 |
| `score_tone` | `tone` | nada dari server; klien tidak menetapkan ambang |
| `task_completed_count` | int | `Tugas 15 / 18` |
| `task_total_count` | int | |
| `on_time_count` | int | `Tepat waktu 13` |

`PerformanceDetail` = `PerformanceSummary` + :

| Field | Tipe | Keterangan |
|---|---|---|
| `attendance_percent` | number \| null | `Kehadiran shift 96%` |
| `kpis` | object[] | `{ "key": kpi_key, "weight": 40, "value": 83, "points": 40, "basis_numerator": 15, "basis_denominator": 18 }` — semua angka dari server |
| `notes` | `PerformanceNote`[] | **hanya `performance.manage`**; tanpa izin field tidak dikirim |
| `allowed_actions` | string[] | `add_note` |

| Field (`PerformanceNote`) | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `note` | string \| null | |
| `bonus_score` | int \| null | nilai tambahan 0–100 |
| `author_name` | string | `Oleh Pak Dian` |
| `created_at` | datetime | |

### 4.9 `Payroll`

Seluruh objek hanya dikirim kepada pemegang `payroll.view` (endpoint menolak selain itu).

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `employee` | `Ref` | |
| `month` | month | periode gaji |
| `status` | `payroll_status` | |
| `performance_score` | int \| null | `skor 86` |
| `total_amount` 💰 | int | `payroll.view` |
| `has_slip` | bool | `slip tersedia` / `belum ada slip` |
| `approved_at` | datetime \| null | |
| `paid_date` | date \| null | |
| `payment_method` | `payroll_payment_method` \| null | |
| `base_salary_amount` 💰 | int | **detail** — Gaji pokok |
| `incentive_amount` 💰 | int | **detail** — Insentif |
| `overtime_amount` 💰 | int | **detail** — Lembur |
| `performance_bonus_amount` 💰 | int | **detail** — Bonus performa |
| `deduction_amount` 💰 | int | **detail** — Potongan; positif, aplikasi menulis `− Rp …` |
| `approved_by_name` | string \| null | **detail** |
| `paid_by_name` | string \| null | **detail** |
| `version` | int | **detail** |
| `allowed_actions` | string[] | `approve`, `pay`, `view_slip` |

### 4.10 `ReportCatalogItem`, `ReportResult`

| Field (`ReportCatalogItem`) | Tipe | Keterangan |
|---|---|---|
| `id` | string | **slug** tetap, bukan UUID ⚠ (mis. `invoices`, `weighing-log`) |
| `title` | string | judul persis katalog (`Laporan Invoice`) |
| `description` | string | keterangan persis katalog |
| `group` | `report_group` | |
| `can_export` | bool | |

| Field (`ReportResult`) | Tipe | Keterangan |
|---|---|---|
| `id`, `title`, `group` | | sama dengan katalog |
| `period_from`, `period_to` | date \| null | rentang efektif (`Periode 1–13 Nov 2026`); `null` untuk `period=all` |
| `kpis` | object[] | `{ "key", "label", "type": report_column_type, "value", "sub": string\|null, "tone": tone\|null }` |
| `columns` | object[] | `{ "key", "label", "type", "width": 142, "options": [ { "value", "label", "tone" } ] }`; `options` hanya untuk `type=status` |
| `rows` | object[] | `{ "cells": [ … ], "tones": { "<key kolom>": tone } }`; `cells` sejajar `columns`; maks. 500 |
| `totals` | array \| null | sejajar `columns`; `null` pada sel non-numerik; **mencakup seluruh data**, bukan hanya 500 baris |
| `row_count` | int | jumlah baris yang dikirim |
| `total_row_count` | int | jumlah seluruh baris yang cocok |
| `is_truncated` | bool | `true` bila `total_row_count > 500` |
| `filters` | object[] | definisi saring: `{ "key", "label", "type": report_filter_type, "lookup": string\|null, "options": [ { "value", "label" } ], "default": string\|null, "depends_on": string\|null, "help": string\|null }` |
| `active_filters` | object[] | `{ "key", "label", "value", "value_label" }` → chip `Status: Belum Lunas` |
| `export` | object \| null | `{ "formats": [ { "format": "pdf", "max_rows": 3000 }, { "format": "xlsx", "max_rows": null }, { "format": "csv", "max_rows": null } ] }`; `null` → tanpa tombol `Bagikan` |

Bentuk nilai sel menurut `type`: `money` → integer rupiah; `weight` → integer gram; `date`/`datetime` → string §2 konvensi; `status` → nilai enum (label & nada dari `columns[].options`); `boolean` → `true`/`false`; lainnya → number / string. Sel kosong → `null`.

## 5. Endpoint

Parameter umum daftar (`limit`, `cursor`, `q`, `period`, `from`, `to`, `status`, `sort`) mengikuti §5 konvensi; di bawah hanya ditulis yang didukung dan nilai bawaannya. `period=custom` tanpa `from`/`to`, atau `from > to` → `400 bad_request`.

---

### 5.1 Biaya

#### `GET /v1/expenses` — `expense.List`

Izin `finance.view`. Lingkup: seluruh farm.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period` | enum | `this_month` | `all` \| `this_month` \| `last_month` \| `this_year` \| `custom` (chip `Semua` · `Bulan Ini` · `Bulan Lalu` · `Tahun Ini` · `Pilih Tanggal`) |
| `from`, `to` | date | — | wajib bila `custom` |
| `status` | enum | semua | `posted` \| `void` |
| `group` | `expense_group` | semua | kartu `PER KELOMPOK BIAYA` yang diketuk |
| `category_id` | UUID | — | sheet Saring |
| `pen_id` | UUID | — | sheet Saring; mencocokkan `allocation.pen` |
| `supplier_id` | UUID | — | sheet Saring |
| `q` | string | — | nomor, keterangan, eartag alokasi (awalan/mengandung, tak peka huruf) |
| `sort` | string | `-date` | `date`, `amount`; pengikat `-number` |
| `limit`, `cursor` | | 20 | |

`summary`:

| Field | Tipe | Keterangan |
|---|---|---|
| `total_amount` 💰 | int | jumlah biaya **posted** — mengikuti `period`, `group`, `category_id`, `pen_id`, `supplier_id`, `q`; **tidak** mengikuti `status` (label `Total Biaya (posted, sesuai saringan)`) |
| `row_count` | int | jumlah baris cocok **termasuk void** (`24 baris termasuk void`) |
| `period_from`, `period_to` | date \| null | rentang efektif (`1–13 Nov 2026`); `null` untuk `all` |
| `groups` | object[] | `{ "group", "total_amount" 💰, "count", "share_percent" }` — hanya posted; mengikuti saringan yang sama **kecuali `group`** (agar kartu lain tetap tampil saat satu dipilih); urut `total_amount` menurun; kelompok bernilai 0 tidak dikirim |

`page.total` mengikuti semua saringan termasuk `status` (`Menampilkan 14 dari 24`).

```json
{
  "data": [
    {
      "id": "0193a1c2-7b1e-7c3a-9f0e-2a6d5b1c4e77", "number": "BIAYA-2026-11-0024", "date": "2026-11-12",
      "status": "posted", "source": "system", "source_ref": "payroll-22",
      "category": { "id": "0193…", "name": "Gaji ABK / Karyawan" }, "group": "labor",
      "amount": 2650000, "description": "Gaji Tim Kandang Agus Oktober 2026", "supplier": null,
      "allocation": { "pen": { "id": "0193…", "name": "Kandang 2" }, "livestock": null, "partner": null, "product": null },
      "void_reason": null, "allowed_actions": []
    }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 24 },
  "summary": {
    "total_amount": 43350000, "row_count": 24, "period_from": "2026-11-01", "period_to": "2026-11-13",
    "groups": [ { "group": "feed", "total_amount": 27050000, "count": 12, "share_percent": 62.4 } ]
  }
}
```

Aturan:
- Baris void tetap tampil (kecuali `status=posted`) dengan `void_reason`; tidak dihitung di `total_amount` maupun `groups`.
- Total selalu dari server; aplikasi tidak menjumlah.
- `allowed_actions` per butir: `edit` bila `source = manual` **dan** `status = posted` **dan** pengguna `finance.manage`; selain itu `[]`. Periode tertutup **tidak** menghapus `edit` dari daftar (diperiksa saat `PATCH`, pesan `period_closed`) ⚠.
- Galat khusus: tidak ada selain galat umum (`403 forbidden` untuk ABK, Farm Manager, Tim Cold Storage).

#### `POST /v1/expenses` 🔁 — `expense.Create`

Izin `finance.manage`. Membuat biaya **manual** berstatus `posted` (tombol `Posting Biaya`).

| Field | Tipe | Wajib | Validasi | Pesan galat (`fields[].code`) |
|---|---|---|---|---|
| `date` | date | ya | tanggal sah; berada di periode akuntansi terbuka | `Tanggal wajib diisi.` ⚠ (`required`) · periode tertutup → galat `period_closed` di bawah |
| `category_id` | UUID | ya | kategori aktif milik farm | `Kategori biaya wajib dipilih.` (`required` / `not_found`) |
| `amount` 💰 | int | ya | `> 0`; maks. `999999999999` ⚠ | `Nominal wajib diisi dan lebih dari 0.` (`required` / `too_small`) · `Nominal terlalu besar.` ⚠ (`too_large`) |
| `supplier_id` | UUID \| null | tidak | supplier milik farm | `Supplier tidak ditemukan.` ⚠ (`not_found`) |
| `description` | string \| null | tidak | maks. 200 karakter ⚠ | `Keterangan maksimal 200 karakter.` ⚠ (`too_long`) |
| `pen_id` | UUID \| null | tidak | kandang milik farm | `Kandang tidak ditemukan.` ⚠ (`not_found`) |
| `eartag` | string \| null | tidak | ternak milik farm (status apa pun) | galat `reference_not_found` di bawah |
| `partner_id` | UUID \| null | tidak | mitra milik farm | `Mitra tidak ditemukan.` ⚠ (`not_found`) |
| `product_id` | UUID \| null | tidak | produk milik farm | `Produk tidak ditemukan.` ⚠ (`not_found`) |

Respons `201` + `Expense` lengkap (termasuk `version`, `allowed_actions`). Toast `Biaya {number} sebesar {amount} berhasil diposting.` disusun aplikasi dari respons.

```json
{ "data": { "id": "0193…", "number": "BIAYA-2026-11-0025", "date": "2026-11-13", "status": "posted", "source": "manual",
  "source_ref": null, "category": { "id": "0193…", "name": "Operasional Kandang" }, "group": "operational", "amount": 275000,
  "description": null, "supplier": null,
  "allocation": { "pen": { "id": "0193…", "name": "Kandang 2" }, "livestock": { "id": "0193…", "eartag": "DMB-0142" }, "partner": null, "product": null },
  "version": 1, "allowed_actions": ["edit"] } }
```

| HTTP | `error.code` | Kapan | `error.message` / `fields` |
|---|---|---|---|
| 422 | `validation_failed` | isian tidak lolos tabel di atas | `Ada isian yang belum benar.` + `fields[]` |
| 422 | `period_closed` | `date` jatuh di periode `CLOSED` | `Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.` (`{Bulan YYYY}` dari `date`); `fields: [ { "field": "date", "code": "not_allowed", "message": "Harus berada di periode yang masih terbuka." } ]` |
| 422 | `reference_not_found` | `eartag` tidak dikenal di farm | `Ternak dengan eartag "DMB-9999" tidak ditemukan.`; `fields: [ { "field": "eartag", "code": "not_found", "message": "Ternak dengan eartag ini tidak ditemukan." } ]` |
| 403 | `forbidden` | tanpa `finance.manage` (mis. `management`) | — |

Aturan:
- `number` berformat `BIAYA-YYYY-MM-NNNN`, urutan per (farm, tahun, bulan) dari `date`.
- Bila `eartag` diisi dan `pen_id` / `partner_id` kosong, server mengisi keduanya dari data ternak (kandang saat ini dan mitra pemilik). Nilai yang dikirim klien tidak ditimpa.
- `group` diturunkan dari kategori; klien tidak mengirimnya.
- Biaya berkategori kelompok non-`purchase` dengan `partner_id` terisi menjadi potongan default settlement (dipakai web; tanpa efek pada respons).
- Urutan pemeriksaan: validasi field → `reference_not_found` → `period_closed`.
- Satu transaksi: baris biaya + penomoran + audit.

#### `GET /v1/expenses/{id}` — `expense.Get`

Izin `finance.view`. Mengembalikan `Expense` lengkap (§4.1) untuk sheet Rincian Biaya dan pra-isi form ubah.

```json
{ "data": { "id": "0193…", "number": "BIAYA-2026-11-0019", "date": "2026-11-09", "status": "void", "source": "manual",
  "source_ref": null, "category": { "id": "0193…", "name": "Operasional Kandang" }, "group": "operational", "amount": 380000,
  "description": "Perbaikan pagar", "supplier": null, "allocation": { "pen": null, "livestock": null, "partner": null, "product": null },
  "void_reason": "Salah input nominal", "voided_at": "2026-11-10T09:12:00+07:00",
  "created_by": { "id": "0193…", "name": "Sarah Wulandari" }, "version": 3, "allowed_actions": [] } }
```

`allowed_actions`: `edit` (aturan sama dengan daftar). Aplikasi memilih kotak keterangan dari `status` / `source` (void → merah, sistem → biru memakai `source_ref`, manual + `edit` → tombol `Ubah Biaya`). Galat khusus: `404 not_found`.

#### `PATCH /v1/expenses/{id}` — `expense.Update`

Izin `finance.manage`. Pembaruan parsial: field yang tidak dikirim tidak berubah; `null` mengosongkan field opsional.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `version` | int | ya | sama dengan versi tersimpan | → `409 stale_version` |
| `date`, `category_id`, `amount`, `supplier_id`, `description`, `pen_id`, `eartag`, `partner_id`, `product_id` | sama dengan `POST` | tidak | sama dengan `POST`; `date`, `category_id`, `amount` tidak boleh `null` | sama dengan `POST` |

Respons `200` + `Expense` lengkap (`version` bertambah).

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 409 | `state_conflict` | `source = system` | `Biaya ini dibuat otomatis oleh sistem ({source_ref}) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.` |
| 409 | `state_conflict` | `status = void` | `Biaya yang sudah di-void tidak dapat diubah.` ⚠ |
| 409 | `stale_version` | `version` tidak cocok | `Data sudah diubah pengguna lain. Muat ulang, lalu coba lagi.` ⚠ |
| 422 | `period_closed` | tanggal **lama** atau tanggal **baru** berada di periode `CLOSED` | kalimat `Periode … sudah ditutup (CLOSED). …` dengan bulan periode yang tertutup |
| 422 | `reference_not_found` | `eartag` baru tidak dikenal | sama dengan `POST` |
| 422 | `validation_failed` | isian tidak lolos | sama dengan `POST` |

Aturan: `number` tidak berubah walau `date` pindah bulan ⚠; pengisian otomatis kandang/mitra dari `eartag` hanya berjalan bila `eartag` ikut dikirim; void dan Adjustment tidak tersedia di API mobile.

---

### 5.2 Pendapatan

#### `GET /v1/revenues` — `revenue.List`

Izin `finance.view`. Hanya-baca (pendapatan lahir dari invoice; tidak ada `POST`).

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period` | enum | `this_month` | layar memakai `all` \| `this_month` \| `this_year`; nilai lain §5 konvensi tetap diterima |
| `from`, `to` | date | — | bila `custom` |
| `status` | enum | semua | `posted` \| `void` |
| `q` | string | — | nomor pendapatan, nama customer/sumber, nomor invoice |
| `sort` | string | `-date` | pengikat `-number` |
| `limit`, `cursor` | | 20 | |

`summary`: `total_amount` 💰 (hanya `posted`), `posted_count` (`3 transaksi terposting`) — mengikuti `period` dan `q`, **tidak** mengikuti `status`.

```json
{
  "data": [ { "id": "0193…", "number": "REV-2026-11-0012", "date": "2026-11-10", "status": "posted",
    "party_name": "Aqiqah Berkah", "category_name": "Penjualan domba", "description": "Paket sate",
    "total_amount": 8600000, "source": "invoice", "invoice": { "id": "0193…", "number": "INV-2026-11-0004" } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 },
  "summary": { "total_amount": 64750000, "posted_count": 3 }
}
```

Aturan: baris `void` tetap tampil; tanpa `allowed_actions` (tidak ada aksi). Kosong-tanpa-saringan vs kosong-karena-saringan dibedakan aplikasi dari saringan yang aktif. Galat khusus: tidak ada.

---

### 5.3 Profitabilitas

#### `GET /v1/profitability` — `profitability.Get`

Izin `finance.view`. Hanya-baca.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period` | enum | `this_month` | `all` \| `this_month` \| `this_year` (+ nilai lain §5 konvensi) |
| `from`, `to` | date | — | bila `custom` |
| `view` | `profitability_view` | `pen` | tab `Kandang` / `Produk` |

Respons berbentuk daftar tanpa paging (`page.has_more = false`, `next_cursor = null`); `data` = `ProfitabilityRow[]`.

`summary`: `revenue_amount` 💰, `cost_amount` 💰, `profit_amount` 💰, `margin_percent` (number \| `null` bila pendapatan 0) — **jumlah baris tab aktif**.

```json
{
  "data": [
    { "name": "Kandang 1", "pen_id": "0193…", "product_group": null, "head_count": 84,
      "revenue_amount": 24800000, "cost_amount": 15120000, "profit_amount": 9680000, "margin_percent": 39.0 },
    { "name": "Tanpa kandang (umum)", "pen_id": null, "product_group": null, "head_count": null,
      "revenue_amount": 8000000, "cost_amount": 4600000, "profit_amount": 3400000, "margin_percent": 42.5 }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 },
  "summary": { "revenue_amount": 64750000, "cost_amount": 43350000, "profit_amount": 21400000, "margin_percent": 33.0 }
}
```

Aturan:
- Hanya pendapatan & biaya **posted** yang dihitung. `profit = revenue − cost`; `margin = profit ÷ revenue × 100` dibulatkan 1 desimal di server.
- Baris tanpa alokasi digabung ke satu baris `Tanpa kandang (umum)` (`pen_id = null`); baris ini selalu terakhir. Urutan lain: nama kandang naik / urutan tetap `product_group`.
- Tidak ada data sama sekali → `data: []`, `summary` bernilai 0 dan `margin_percent: null` (keadaan kosong).
- Galat khusus: `400 bad_request` untuk `view` tak dikenal.

---

### 5.4 Mitra (hanya baca)

Tidak ada endpoint tulis. Semua field 💰 di bagian ini dibuka `finance.view`; pemegang `partner.view` tanpa `finance.view` (mock: Farm Manager) menerima mitra, ternak, dan kontrak **tanpa satu pun nilai rupiah**.

#### `GET /v1/partners` — `partner.List`

Izin `partner.view`.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `q` | string | — | nama mitra, nama PIC |
| `status` | enum | semua | `active` \| `settled` (tidak ada chip di layar; disediakan untuk web) |
| `sort` | string | `name` | |
| `limit`, `cursor` | | 20 | |

`summary` (tidak mengikuti `q`/`status`): `partner_count`, `livestock_in_stock_count`, `liability_amount` 💰 (`finance.view`).

```json
{
  "data": [ { "id": "0193…", "name": "Kelompok Tani Makmur", "status": "active", "scheme": "profit_sharing", "pic_name": "Hadi",
    "active_livestock_count": 42, "pen_names": ["Kandang 2"], "liability_amount": 18750000 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 },
  "summary": { "partner_count": 3, "livestock_in_stock_count": 107, "liability_amount": 59950000 }
}
```

Tanpa `allowed_actions` pada butir. Galat khusus: tidak ada.

#### `GET /v1/partners/{id}` — `partner.Get`

Izin `partner.view`. Mengembalikan `Partner` + `position` + `allowed_actions`.

```json
{ "data": { "id": "0193…", "name": "Kelompok Tani Makmur", "status": "active", "scheme": "profit_sharing", "pic_name": "Hadi",
  "active_livestock_count": 42, "pen_names": ["Kandang 2"], "liability_amount": 18750000,
  "position": { "in_stock_count": 42, "dead_count": 1, "total_weight_g": 3240000, "liability_amount": 18750000 },
  "allowed_actions": ["view_ledger"] } }
```

`allowed_actions`: `view_ledger` hanya bila `finance.view` — aplikasi merender tab `Ledger` dan sel `Saldo kewajiban` hanya bila aksi ini ada. Galat khusus: `404 not_found`.

#### `GET /v1/partners/{id}/livestock` — `partner.ListLivestock`

Izin `partner.view`. Ternak mitra yang **masih di stok** (seksi `TERNAK AKTIF`). Parameter: `limit`, `cursor`, `sort` (bawaan `eartag`). `data` = `PartnerLivestock[]`; tanpa `summary`. Tidak memuat nilai rupiah. Galat khusus: `404 not_found` (mitra).

```json
{ "data": [ { "livestock_id": "0193…", "eartag": "DMB-0142", "pen_name": "Kandang 2", "entry_date": "2026-09-02", "last_weight_g": 78400 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 42 } }
```

#### `GET /v1/partners/{id}/contracts` — `partner.ListContracts`

Izin `partner.view`. Parameter: `limit`, `cursor`; urutan `-start_date`. `data` = `PartnerContract[]`; tanpa `summary`; tanpa nilai rupiah.

```json
{ "data": [ { "id": "0193…", "number": "KTR-2026-0007", "status": "active", "scheme": "profit_sharing",
    "share_ratio": { "first": 60, "second": 40 }, "start_date": "2026-09-01", "end_date": "2026-12-31",
    "livestock_count": 42, "active_livestock_count": 42, "pen_names": ["Kandang 2"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 2 } }
```

#### `GET /v1/partners/{id}/ledger` — `partner.ListLedger`

Izin `finance.view` **dan** `partner.view` (keduanya wajib; tanpa salah satu → `403 forbidden`). Parameter: `limit`, `cursor`; urutan terbaru di atas (`-date`, lalu `-created_at`).

`summary`: `balance_amount` 💰 (saldo kewajiban saat ini), `entry_count` (`Dari 3 transaksi terakhir`).

```json
{
  "data": [ { "id": "0193…", "date": "2026-11-02", "description": "Bagi hasil siklus Oktober", "direction": "increase",
    "amount": 4200000, "balance_after_amount": 18750000 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 },
  "summary": { "balance_amount": 18750000, "entry_count": 3 }
}
```

Aturan: arah dan saldo berjalan dari server; `amount` selalu positif. Galat khusus: `403 forbidden`, `404 not_found`.

---

### 5.5 Data ABK

#### `GET /v1/employees` — `employee.List`

Izin `employee.view`. Lingkup: seluruh ABK farm (ABK juga melihat daftar; tanpa field sensitif).

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `q` | string | — | nama atau jabatan |
| `status` | enum | semua | `active` \| `inactive` |
| `sort` | string | `name` | aktif lebih dulu, lalu nama ⚠ |
| `limit`, `cursor` | | 20 | |

`summary` (tidak mengikuti `q`/`status`): `active_count`, `linked_account_count`, `inactive_count`.

```json
{
  "data": [ { "id": "0193…", "name": "Agus Setiawan", "photo_url": null, "status": "active",
    "position": { "id": "0193…", "name": "ABK kandang" },
    "placement": { "pen": { "id": "0193…", "name": "Kandang 2" }, "block": { "id": "0193…", "name": "Blok A1" }, "shift": "morning", "since_date": "2026-11-17" },
    "has_login_account": true } ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 },
  "summary": { "active_count": 3, "linked_account_count": 2, "inactive_count": 1 }
}
```

Aturan: **gaji pokok tidak pernah ada di daftar** untuk peran apa pun. Tanpa `allowed_actions` pada butir (FAB `Tambah ABK` dari izin `employee.manage`).

#### `POST /v1/employees` 🔁 — `employee.Create`

Izin `employee.manage`.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `name` | string | ya | 1–100 karakter setelah dipangkas | `Nama wajib diisi.` (`required`) · `Nama maksimal 100 karakter.` ⚠ (`too_long`) |
| `phone` | string \| null | tidak | 8–15 digit; pemisah `-`/spasi dibuang server | `Nomor telepon tidak valid.` ⚠ (`invalid`) |
| `position_id` | UUID \| null | tidak | jabatan milik farm | `Jabatan tidak ditemukan.` ⚠ (`not_found`) |
| `join_date` | date \| null | tidak | tanggal sah | `Tanggal masuk tidak valid.` ⚠ (`invalid`) |
| `status` | `employee_status` | tidak | bawaan `active` | — |
| `photo_upload_id` | UUID \| null | tidak | unggahan `purpose = employee_photo` milik pengguna, belum dirujuk | `Foto tidak ditemukan. Unggah ulang foto.` ⚠ (`not_found`) |
| `placement` | object \| null | tidak | `{ "pen_id", "block_id", "shift" }`; bila salah satu diisi ketiganya wajib; blok harus milik kandang | `Lengkapi kandang, blok, dan shift.` (`required`, field `placement`) |
| `notes` | string \| null | tidak | maks. 500 karakter ⚠ | `Catatan maksimal 500 karakter.` ⚠ (`too_long`) |

Respons `201` + `Employee` detail.

```json
{ "data": { "id": "0193…", "name": "Budi Santoso", "photo_url": null, "status": "active", "position": null,
  "placement": null, "has_login_account": false, "phone": null, "join_date": "2026-11-18", "notes": null,
  "version": 1, "allowed_actions": ["edit", "record_transfer"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | tabel di atas |
| 403 | `forbidden` | tanpa `employee.manage` |

Aturan:
- `placement` terisi → server sekaligus membuat `StaffTransfer` bertipe `entry` (`from = null`, `effective_date` = `join_date` atau hari ini, `reason` = `Penempatan awal saat ABK didaftarkan`) dalam transaksi yang sama.
- `placement` kosong → ABK tersimpan `Belum ditempatkan`; penempatan pertama lewat `POST /v1/employee-transfers` (yang lalu bertipe `entry`).
- Akun login **tidak** dibuat di sini (web); `has_login_account` selalu `false` pada respons buat.
- Field gaji tidak diterima di body (decoder ketat → `400 bad_request`); gaji diatur di web.

#### `GET /v1/employees/{id}` — `employee.Get`

Izin `employee.view`. Dipakai kepala & kartu profil AFMS-702, pra-isi AFMS-703, dan kartu `Penempatan saat ini (otomatis)` AFMS-708.

```json
{ "data": { "id": "0193…", "name": "Agus Setiawan", "photo_url": "https://…", "status": "active",
  "position": { "id": "0193…", "name": "ABK kandang" },
  "placement": { "pen": { "id": "0193…", "name": "Kandang 2" }, "block": { "id": "0193…", "name": "Blok A1" }, "shift": "morning", "since_date": "2026-11-17" },
  "has_login_account": true, "phone": "081234567890", "join_date": "2026-09-02", "notes": null,
  "monthly_performance": { "month": "2026-11", "task_count": 18, "completed_count": 15, "on_time_count": 13, "performance_score": 86 },
  "salary": { "base_salary_amount": 2400000, "incentive_amount": 300000, "deduction_amount": 0 },
  "version": 4, "allowed_actions": ["edit", "record_transfer"] } }
```

Aturan visibilitas field:

| Field | Dikirim bila |
|---|---|
| `salary` 💰 | `payroll.view` |
| `phone` | `employee.manage`, atau `{id}` adalah diri sendiri ⚠ |
| `notes` | `employee.manage` ⚠ |
| `monthly_performance.performance_score` | lingkup performa `team` (lihat §5.8), atau `{id}` adalah diri sendiri — ABK tidak menerima skor ABK lain |

- `monthly_performance` selalu untuk bulan kalender berjalan; `completed_count` = `completed` + `verified`.
- Tab AFMS-702 memakai endpoint daftar: Tugas → `GET /v1/tasks?employee_id={id}&period=this_month&status_group=all`; Perpindahan → `GET /v1/employee-transfers?employee_id={id}`; Gaji → `GET /v1/payrolls?employee_id={id}`. Tab Gaji dirender hanya bila pengguna `payroll.view`.
- `allowed_actions`: `edit`, `record_transfer` — keduanya hanya `employee.manage`; `record_transfer` hanya bila `status = active` ⚠.
- Galat khusus: `404 not_found`.

#### `PATCH /v1/employees/{id}` — `employee.Update`

Izin `employee.manage`. Parsial.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `version` | int | ya | | → `409 stale_version` |
| `name`, `phone`, `position_id`, `join_date`, `status`, `notes` | sama dengan `POST` | tidak | sama; `name` tidak boleh kosong | sama |
| `photo_upload_id` | UUID \| null | tidak | `null` = `Hapus foto` | sama |

`placement` **tidak diterima** (field tak dikenal → `400 bad_request`): penempatan diubah lewat Perpindahan ABK. Respons `200` + `Employee` detail.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `stale_version` | versi tidak cocok |
| 422 | `validation_failed` | isian tidak lolos |
| 404 | `not_found` | |

Aturan: mengubah `status` ke `inactive` tidak menghapus penempatan maupun riwayat; ABK nonaktif tidak muncul di lookup `employees` (kecuali `include_inactive=true`) dan tidak bisa menjadi PIC tugas baru.

---

### 5.6 Tugas

Mesin status (transisi diputuskan server):

| Dari | Aksi | Ke |
|---|---|---|
| `not_started`, `overdue` (belum dimulai), `rejected` | `start` | `in_progress` |
| `not_started`, `in_progress`, `overdue`, `rejected` | `complete` | `completed` |
| `completed` | `verify` | `verified` |
| `completed` | `reject` | `rejected` |
| semua kecuali `verified`, `cancelled` | `cancel` | `cancelled` |
| `completed`, `verified`, `cancelled` | `reopen` | `not_started` |

- `overdue` adalah status **turunan**: tugas `not_started` / `in_progress` yang `date`-nya sudah lewat (kalender farm) dikembalikan sebagai `overdue`. `rejected` tetap `rejected` walau lewat tanggal ⚠.
- `is_on_time` = tanggal `completed_at` ≤ `date`.
- Aksi pada status yang tidak cocok → `409 state_conflict`, pesan `Status tugas sudah berubah. Muat ulang untuk melihat keadaan terbaru.` ⚠
- Syarat pelaku (di luar izin kolom indeks):

| Aksi | Syarat tambahan |
|---|---|
| `start`, `complete` | pengguna adalah petugas tugas itu (PIC atau pendamping) **atau** pengelola tim |
| `verify`, `reject` | pengelola tim (`employee.manage`) ⚠ — ABK tidak pernah, walau punya `task.manage` |
| `create`, `edit`, `cancel`, `reopen` | pengelola tim ⚠ (menunggu keputusan produk: apakah ABK boleh membuat tugas) |

Pelanggaran syarat → `403 forbidden`. `allowed_actions` sudah menerapkan gabungan izin × syarat × status.

#### `GET /v1/tasks` — `task.List`

Izin `task.view`.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `scope` | `task_scope` | `mine` untuk lingkup diri, selain itu `all` | `mine` = tugas tempat pengguna menjadi PIC / pendamping; pengguna yang tidak terhubung ke Data ABK → `mine` selalu kosong |
| `status_group` | `task_status_group` | `open` | chip status |
| `status` | `task_status` (koma) | — | alternatif `status_group`; bila keduanya dikirim → `400 bad_request` |
| `period` | enum | `all` | saring tanggal (`date`); `custom` + `from`/`to` |
| `category_id` | UUID | — | sheet saring |
| `pen_id` | UUID | — | sheet saring |
| `employee_id` | UUID | — | tugas milik ABK tertentu (tab Tugas AFMS-702); mengabaikan `scope` |
| `sort` | string | `date` untuk `open`/`overdue` (terlama dulu), `-date` lainnya ⚠ | |
| `limit`, `cursor` | | 20 | |

`summary` — **bulan kalender berjalan, seluruh tim; tidak mengikuti parameter apa pun** (`Angka ringkasan untuk bulan ini, seluruh tim.`):

| Field | Keterangan |
|---|---|
| `total_count` | semua tugas bulan ini kecuali `cancelled` |
| `done_count` | `completed` + `verified` |
| `overdue_count` | `overdue` |
| `not_done_count` | `not_started` + `in_progress` + `rejected` (`Belum selesai`) |
| `mine_open_count` | jumlah tugas terbuka milik pengguna → label tab `Tugas Saya (5)`; `0` bila tidak terhubung ke Data ABK |

```json
{
  "data": [ { "id": "0193…", "number": "TUGAS-2026-11-0041", "title": "Bersihkan kandang", "status": "not_started",
    "category": { "id": "0193…", "name": "Kebersihan" }, "date": "2026-11-13",
    "pen": { "id": "0193…", "name": "Kandang 2" }, "block": null, "pic": { "id": "0193…", "name": "Agus" },
    "started_at": null, "completed_at": null, "is_on_time": null, "allowed_actions": ["start", "complete"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 5 },
  "summary": { "total_count": 86, "done_count": 61, "overdue_count": 7, "not_done_count": 18, "mine_open_count": 5 }
}
```

Aturan: `pic.name` adalah nama panggilan/tampil ABK (`PIC Agus`); tidak ada field uang di modul tugas. Galat khusus: `400 bad_request` (kombinasi `status` + `status_group`).

#### `POST /v1/tasks` 🔁 — `task.Create`

Izin `task.manage` + pengelola tim.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `source` | `task_source` | ya | | `Sumber pekerjaan tidak valid.` ⚠ (`invalid`) |
| `template_id` | UUID | bila `source = template` | master tugas aktif milik farm; harus kosong bila `custom` | `Jobdesk wajib dipilih.` (`required` / `not_found`) |
| `title` | string | bila `source = custom` | 1–80 karakter; harus kosong bila `template` | `Nama tugas wajib diisi.` (`required`) · `Nama tugas maksimal 80 karakter.` ⚠ (`too_long`) |
| `category_id` | UUID \| null | tidak | kategori tugas milik farm; kosong + `template` → kategori master tugas | `Kategori tidak ditemukan.` ⚠ (`not_found`) |
| `date` | date | ya | tanggal sah | `Tanggal wajib diisi.` ⚠ (`required`) |
| `pic_employee_id` | UUID | ya | ABK `active` milik farm | `PIC wajib dipilih.` (`required` / `not_found`) |
| `assistant_employee_ids` | UUID[] | tidak | ABK `active`; unik; tidak memuat PIC; maks. 10 ⚠ | `Petugas tambahan tidak valid.` ⚠ (`invalid`) |
| `pen_id` | UUID \| null | tidak | kandang milik farm | `Kandang tidak ditemukan.` ⚠ (`not_found`) |
| `block_id` | UUID \| null | tidak | blok milik `pen_id`; menuntut `pen_id` | `Pilih kandang dahulu.` ⚠ (`invalid`) |
| `notes` | string \| null | tidak | maks. 500 karakter ⚠ | `Catatan maksimal 500 karakter.` ⚠ (`too_long`) |

Respons `201` + `Task` detail (aplikasi membuka AFMS-705 + toast `Tugas berhasil dibuat.`).

```json
{ "data": { "id": "0193…", "number": "TUGAS-2026-11-0042", "title": "Bersihkan kandang", "description": "Bawa sekop dan sarung tangan",
  "status": "not_started", "source": "template", "template": { "id": "0193…", "name": "Bersihkan kandang" },
  "category": { "id": "0193…", "name": "Kebersihan" }, "date": "2026-11-13",
  "pen": { "id": "0193…", "name": "Kandang 2" }, "block": null, "pic": { "id": "0193…", "name": "Agus" },
  "assignees": [ { "employee_id": "0193…", "name": "Agus Setiawan", "shift": "morning", "role": "primary" } ],
  "created_by": { "id": "0193…", "name": "Dian Prasetyo" }, "started_at": null, "completed_at": null, "is_on_time": null,
  "completion_note": null, "proof_photo_url": null, "verification": null, "rejection": null, "cancellation": null,
  "history": [ { "event": "created", "at": "2026-11-13T07:15:00+07:00", "actor_name": "Dian Prasetyo", "note": null } ],
  "version": 1, "allowed_actions": ["edit", "start", "complete", "cancel"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | tabel di atas |
| 403 | `forbidden` | tanpa `task.manage` atau bukan pengelola tim |

Aturan: `number` `TUGAS-YYYY-MM-NNNN` dari `date`; `title` tugas `template` disalin dari master saat dibuat (perubahan master kemudian tidak mengubah tugas lama); tugas tidak punya jam mulai / batas waktu selain `date`; `date` lampau diterima dan langsung berstatus `overdue` ⚠.

#### `GET /v1/tasks/{id}` — `task.Get`

Izin `task.view`. Mengembalikan `Task` detail (§4.6) termasuk `assignees`, `history`, `rejection`, foto bukti. Contoh bentuk: lihat respons `POST /v1/tasks`.

`allowed_actions` (hasil izin × syarat pelaku × status):

| Aksi | Status yang memunculkan | Tombol / menu |
|---|---|---|
| `start` | `not_started`, `overdue` (belum mulai), `rejected` | `Mulai Kerjakan` |
| `complete` | `not_started`, `in_progress`, `overdue`, `rejected` | `Selesai` |
| `verify`, `reject` | `completed` | `Verifikasi`, `Tolak` |
| `edit` | `not_started`, `in_progress`, `overdue`, `rejected` | ⋮ `Ubah Tugas` |
| `reopen` | `completed`, `verified`, `cancelled` | ⋮ `Buka Lagi` |
| `cancel` | semua kecuali `verified`, `cancelled` | ⋮ `Batalkan Tugas` |

Tombol ⋮ dirender bila minimal satu dari `edit` / `reopen` / `cancel` ada. Galat khusus: `404 not_found`.

#### `PATCH /v1/tasks/{id}` — `task.Update`

Izin `task.manage` + pengelola tim. Parsial. Field sama dengan `POST` + `version` (wajib). Mengganti `source` mengosongkan pasangan lamanya (`template_id` ↔ `title`) dan menuntut pasangan barunya.

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 409 | `state_conflict` | status bukan `not_started` / `in_progress` / `overdue` / `rejected` | `Tugas dengan status ini tidak dapat diubah.` ⚠ |
| 409 | `stale_version` | versi tidak cocok | |
| 422 | `validation_failed` | sama dengan `POST` | |

Respons `200` + `Task` detail. Perubahan tidak menambah butir `history` (hanya audit) ⚠.

#### `POST /v1/tasks/{id}/start` 🔁 — `task.Start`

Izin `task.manage` + petugas tugas / pengelola tim. Body kosong `{}`. Efek: `started_at = now`, status `in_progress`, riwayat `started`; `rejection` dikosongkan dari tampilan aktif. Respons `200` + `Task` detail.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | status bukan `not_started` / `overdue` (belum mulai) / `rejected` |
| 403 | `forbidden` | bukan petugas tugas ini dan bukan pengelola |

#### `POST /v1/tasks/{id}/complete` 🔁 — `task.Complete`

Izin `task.manage` + petugas tugas / pengelola tim.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `photo_upload_id` | UUID \| null | tidak | unggahan `purpose = task_proof` milik pengguna, belum dirujuk | `Foto tidak ditemukan. Ambil ulang foto.` ⚠ (`not_found`) |
| `note` | string \| null | tidak | maks. 500 karakter ⚠ | `Catatan maksimal 500 karakter.` ⚠ (`too_long`) |

Efek: `completed_at = now` (dicatat otomatis; klien tidak mengirim waktu), `started_at = completed_at` bila belum pernah dimulai ⚠, status `completed`, riwayat `completed`, `is_on_time` dihitung. Respons `200` + `Task` detail.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | status bukan `not_started` / `in_progress` / `overdue` / `rejected` |
| 422 | `validation_failed` | tabel di atas; juga bila farm mewajibkan foto bukti dan `photo_upload_id` kosong → `Foto bukti wajib diisi sebelum tugas dapat diselesaikan.` (`required`, field `photo_upload_id`) |
| 403 | `forbidden` | bukan petugas / pengelola |

Aturan: kewajiban foto adalah pengaturan farm di server (bawaan: opsional).

#### `POST /v1/tasks/{id}/verify` 🔁 — `task.Verify`

Izin `task.manage` + pengelola tim.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `note` | string \| null | tidak | maks. 500 karakter ⚠ | `Catatan maksimal 500 karakter.` ⚠ (`too_long`) |

Efek: status `verified`, `verification = { by_name, at, note }`, riwayat `verified`. Respons `200` + `Task` detail. Galat: `409 state_conflict` (status bukan `completed`), `403 forbidden`.

#### `POST /v1/tasks/{id}/reject` 🔁 — `task.Reject`

Izin `task.manage` + pengelola tim.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `note` | string | ya | 1–500 karakter setelah dipangkas | `Catatan perbaikan wajib diisi.` (`required`) |

Efek: status `rejected`, `rejection` terisi, `completed_at` dan `is_on_time` dikosongkan (tugas harus diselesaikan ulang), foto bukti lama tetap tersimpan sampai diganti ⚠, riwayat `rejected` dengan `note`. Respons `200` + `Task` detail. Galat: `409 state_conflict`, `422 validation_failed`, `403 forbidden`.

#### `POST /v1/tasks/{id}/cancel` 🔁 — `task.Cancel`

Izin `task.manage` + pengelola tim.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `reason` | string | ya | 1–500 karakter setelah dipangkas | `Alasan wajib diisi.` (`required`) |

Efek: status `cancelled`, `cancellation` terisi, riwayat `cancelled`; tugas tidak lagi dihitung dalam ringkasan dan performa. Respons `200` + `Task` detail. Galat: `409 state_conflict` (status `verified` / `cancelled`), `422 validation_failed`, `403 forbidden`.

#### `POST /v1/tasks/{id}/reopen` 🔁 — `task.Reopen`

Izin `task.manage` + pengelola tim. Body kosong `{}`. Efek: status `not_started` (atau `overdue` bila `date` sudah lewat), `started_at` / `completed_at` / `is_on_time` / `verification` / `cancellation` dikosongkan, riwayat `reopened` (riwayat lama dipertahankan). Respons `200` + `Task` detail. Galat: `409 state_conflict` (status bukan `completed` / `verified` / `cancelled`), `403 forbidden`.

---

### 5.7 Perpindahan ABK

#### `GET /v1/employee-transfers` — `stafftransfer.List`

Izin `employee.view`.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `q` | string | — | nama ABK, nama kandang asal/tujuan |
| `employee_id` | UUID | — | riwayat satu ABK (tab Perpindahan AFMS-702; memuat tipe `entry`) |
| `period` | enum | `all` | tidak ada chip di layar; disediakan untuk web |
| `sort` | string | `-effective_date` | pengikat `-created_at` |
| `limit`, `cursor` | | 20 | |

`summary` — **bulan kalender berjalan, tidak mengikuti parameter**: `month_transfer_count` (`Perpindahan bulan ini`), `month_employee_count` (`Dari 3 ABK yang berpindah`). Tipe `entry` tidak dihitung ⚠.

```json
{
  "data": [ { "id": "0193…", "employee": { "id": "0193…", "name": "Agus Setiawan" }, "effective_date": "2026-11-17", "type": "combination",
    "from": { "pen": { "id": "0193…", "name": "Kandang 2" }, "block": { "id": "0193…", "name": "Blok A1" }, "shift": "afternoon" },
    "to": { "pen": { "id": "0193…", "name": "Kandang 1" }, "block": { "id": "0193…", "name": "Blok B2" }, "shift": "morning" },
    "reason": "Rotasi kandang mingguan", "created_by": { "id": "0193…", "name": "Dian Prasetyo" }, "created_at": "2026-11-16T16:02:00+07:00" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 },
  "summary": { "month_transfer_count": 4, "month_employee_count": 3 }
}
```

Aturan: riwayat hanya-baca (tanpa `PATCH`/`DELETE`, tanpa layar detail, tanpa `allowed_actions`). Layar AFMS-707 (tanpa `employee_id`) tidak menampilkan tipe `entry` → daftar tanpa `employee_id` mengecualikan `entry` ⚠.

#### `POST /v1/employee-transfers` 🔁 — `stafftransfer.Create`

Izin `employee.manage`.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `employee_id` | UUID | ya | ABK `active` milik farm | `ABK wajib dipilih.` (`required` / `not_found`) |
| `pen_id` | UUID | ya | kandang milik farm | `Kandang tujuan wajib dipilih.` ⚠ (`required`) |
| `block_id` | UUID | ya | blok milik `pen_id` | `Blok tujuan wajib dipilih.` ⚠ (`required`) |
| `shift` | `shift` | ya | | `Shift tujuan wajib dipilih.` ⚠ (`required`) |
| `effective_date` | date | ya | tidak lebih awal dari `effective_date` perpindahan terakhir ABK itu ⚠ | `Tanggal efektif wajib diisi.` ⚠ (`required`) · `Tanggal efektif tidak boleh sebelum perpindahan terakhir.` ⚠ (`out_of_range`) |
| `reason` | string | ya | 1–500 karakter setelah dipangkas | `Alasan wajib diisi.` (`required`) |

Respons `201` + `StaffTransfer`.

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 422 | `validation_failed` | tabel di atas | `Ada isian yang belum benar.` + `fields[]` |
| 422 | `validation_failed` | kandang, blok, dan shift tujuan sama persis dengan penempatan saat ini | `Tujuan sama dengan penempatan saat ini. Ubah kandang, blok, atau shift.` (banner; `fields` kosong) |
| 409 | `state_conflict` | ABK `inactive` | `ABK nonaktif tidak dapat dipindahkan.` ⚠ |

Aturan:
- `type` ditentukan server dari selisih asal–tujuan: hanya kandang (dan bloknya) berubah → `pen`; hanya blok dalam kandang yang sama → `block`; hanya shift → `shift`; kandang/blok **dan** shift → `combination`; ABK belum punya penempatan → `entry`.
- `from` diambil server dari penempatan saat ini (klien tidak mengirim asal).
- Penempatan ABK (`Employee.placement`) berubah **mulai `effective_date`**: tanggal ≤ hari ini langsung berlaku; tanggal mendatang berlaku otomatis pada harinya ⚠.
- Satu transaksi: baris perpindahan + pembaruan penempatan + audit.

---

### 5.8 Performa ABK

Lingkup (dihitung server; aplikasi membaca `summary.scope`):

| `scope` | Siapa | Isi respons |
|---|---|---|
| `team` | pemegang `performance.manage`, **atau** pemegang `performance.view` yang akunnya tidak terhubung ke Data ABK (mock: Finance) | semua ABK |
| `self` | akun terhubung ke Data ABK tanpa `performance.manage` (mock: ABK) | **hanya baris dirinya**; tanpa agregat tim, tanpa `notes`, tanpa `bonus_score` |

#### `GET /v1/performance` — `performance.List`

Izin `performance.view`.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `month` | month | bulan terbaru yang punya data | chip periode bulan |
| `q` | string | — | nama ABK (diabaikan pada lingkup `self`) |
| `sort` | string | `-score` ⚠ | `employee_name`, `score` |
| `limit`, `cursor` | | 20 | |

`summary`:

| Field | Lingkup | Keterangan |
|---|---|---|
| `scope` | keduanya | `team` \| `self` |
| `month` | keduanya | bulan efektif |
| `available_months` | keduanya | `["2026-10", "2026-11"]` — chip yang ditampilkan (terlama → terbaru) |
| `total_task_count` | `team` | `Total tugas` |
| `completion_percent` | `team` | `Penyelesaian 91%` |
| `on_time_percent` | `team` | `Tepat waktu 82%` |
| `average_score` | `team` | `Rata-rata skor` |

Field agregat tim **tidak dikirim** pada lingkup `self` (dari keempatnya rata-rata skor orang lain bisa disimpulkan). Agregat tidak mengikuti `q`.

```json
{
  "data": [ { "employee_id": "0193…", "employee_name": "Agus Setiawan", "month": "2026-11", "score": 86, "score_tone": "success",
    "task_completed_count": 15, "task_total_count": 18, "on_time_count": 13 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 },
  "summary": { "scope": "team", "month": "2026-11", "available_months": ["2026-10", "2026-11"],
    "total_task_count": 74, "completion_percent": 91, "on_time_percent": 82, "average_score": 84 }
}
```

Aturan: lingkup `self` → `data` berisi tepat satu butir (atau kosong bila belum ada data periode itu) dan `page.total ≤ 1`; aplikasi lalu memanggil `GET /v1/performance/{employee_id}` untuk strip & `RINCIAN SKOR`. Ambang warna ada di server (`score_tone`). Galat khusus: `400 bad_request` (`month` salah bentuk).

#### `GET /v1/performance/{id}` — `performance.Get`

Izin `performance.view`. `{id}` = `employee_id` ⚠. Parameter: `month` (bawaan sama dengan daftar).

```json
{ "data": { "employee_id": "0193…", "employee_name": "Agus Setiawan", "month": "2026-10", "score": 86, "score_tone": "success",
  "task_completed_count": 15, "task_total_count": 18, "on_time_count": 13, "attendance_percent": 96,
  "kpis": [
    { "key": "task_completion", "weight": 40, "value": 83, "points": 40, "basis_numerator": 15, "basis_denominator": 18 },
    { "key": "punctuality", "weight": 25, "value": 87, "points": 25, "basis_numerator": 13, "basis_denominator": 15 },
    { "key": "shift_attendance", "weight": 25, "value": 96, "points": 21, "basis_numerator": 26, "basis_denominator": 27 } ],
  "notes": [ { "id": "0193…", "note": "Kandang selalu rapi, pertahankan.", "bonus_score": null, "author_name": "Pak Dian", "created_at": "2026-11-15T09:30:00+07:00" } ],
  "allowed_actions": ["add_note"] } }
```

Aturan:
- Lingkup `self` meminta `{id}` selain dirinya → `404 not_found` (tidak membocorkan keberadaan data).
- `notes` hanya dikirim kepada `performance.manage`; urut terbaru di atas. Tanpa izin field **tidak ada** (bukan `[]`).
- Semua angka (skor, bobot, nilai, poin, dasar) dari server; klien tidak menghitung ulang. Kalimat dasar (`15 dari 18 tugas selesai`) disusun aplikasi dari `key` + `basis_*`.
- `allowed_actions`: `add_note` bila `performance.manage`.
- Galat khusus: `404 not_found` (ABK tidak ada, di luar lingkup, atau tanpa data pada `month`) ⚠.

#### `POST /v1/performance/{id}/notes` 🔁 — `performance.CreateNote`

Izin `performance.manage`. `{id}` = `employee_id`.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `month` | month | ya | periode yang punya data performa ABK itu | `Periode tidak valid.` ⚠ (`invalid`) |
| `note` | string \| null | salah satu dari `note` / `bonus_score` | maks. 1000 karakter ⚠ | keduanya kosong → `Isi catatan atau nilai tambahan.` (`required`, field `note`) |
| `bonus_score` | int \| null | salah satu | bilangan bulat 0–100 | `Nilai harus antara 0 dan 100.` (`out_of_range`) |

Respons `201` + `PerformanceDetail` terbaru (catatan baru paling atas, skor dimuat ulang).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | tabel di atas |
| 404 | `not_found` | ABK tidak ada di farm |
| 403 | `forbidden` | tanpa `performance.manage` |

Aturan: catatan tidak bisa diubah/dihapus dari HP; cara `bonus_score` memengaruhi `score` diputuskan server (§6 no. 6); penulis = pengguna yang masuk.

---

### 5.9 Gaji Tim Kandang

Seluruh endpoint menolak pengguna tanpa `payroll.view` dengan `403 forbidden` — **ABK tidak pernah menerima data gaji, termasuk gajinya sendiri**. Tidak ada lingkup-diri di modul ini.

#### `GET /v1/payrolls` — `payroll.List`

Izin `payroll.view`.

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `month` | month | bulan terbaru yang punya gaji; **semua bulan** bila `employee_id` dikirim | chip periode bulan |
| `status` | enum | semua | `draft` \| `approved` \| `paid` |
| `employee_id` | UUID | — | riwayat gaji satu ABK (tab Gaji AFMS-702) |
| `sort` | string | `employee_name`; `-month` bila `employee_id` | |
| `limit`, `cursor` | | 20 | |

`summary` — mengikuti `month` (dan `employee_id`), **tidak** mengikuti `status`:

| Field | Keterangan |
|---|---|
| `month` | bulan efektif (`null` bila semua bulan) |
| `available_months` | bulan yang punya gaji (terlama → terbaru) |
| `total_amount` 💰 | `Total gaji periode ini` — `payroll.view` |
| `employee_count` | `4 ABK` |
| `approved_count` | `2 disetujui` (status `approved`) |
| `paid_count` | `1 dibayar` |

```json
{
  "data": [ { "id": "0193…", "employee": { "id": "0193…", "name": "Agus Setiawan" }, "month": "2026-10", "status": "paid",
    "performance_score": 86, "total_amount": 3850000, "has_slip": true, "approved_at": "2026-11-02T10:05:00+07:00",
    "paid_date": "2026-11-03", "payment_method": "transfer", "allowed_actions": ["view_slip"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 },
  "summary": { "month": "2026-10", "available_months": ["2026-10", "2026-11"], "total_amount": 14350000,
    "employee_count": 4, "approved_count": 2, "paid_count": 1 }
}
```

Aturan: kartu `Gaji bulan ini (…)` di tab Gaji AFMS-702 = butir pertama hasil `?employee_id=`; pembuatan gaji bulanan web-only (tanpa `POST /v1/payrolls`).

#### `GET /v1/payrolls/{id}` — `payroll.Get`

Izin `payroll.view`. `Payroll` lengkap (§4.9).

```json
{ "data": { "id": "0193…", "employee": { "id": "0193…", "name": "Agus Setiawan" }, "month": "2026-10", "status": "paid",
  "performance_score": 86, "total_amount": 3850000, "base_salary_amount": 2400000, "incentive_amount": 600000,
  "overtime_amount": 900000, "performance_bonus_amount": 0, "deduction_amount": 50000,
  "approved_by_name": "Pak Dian", "approved_at": "2026-11-02T10:05:00+07:00",
  "paid_by_name": "Bu Sarah", "paid_date": "2026-11-03", "payment_method": "transfer",
  "has_slip": true, "version": 3, "allowed_actions": ["view_slip"] } }
```

`allowed_actions`:

| Aksi | Kapan | Tombol |
|---|---|---|
| `approve` | `status = draft` + `payroll.manage` | `Setujui` |
| `pay` | `status = approved` + `payroll.manage` | `Bayar` |
| `view_slip` | `has_slip = true` (izin `payroll.view`) | `Slip PDF` |

Status `paid` + `payroll.manage` → tanpa `approve`/`pay`; aplikasi menampilkan `Sudah dibayar` nonaktif dari `status`. Slip: `GET /v1/documents/payroll-slip/{id}` (`type` final mengikuti `endpoints/01-…` ⚠) → URL bertanda tangan; izin `payroll.view`. Galat khusus: `404 not_found`.

`total_amount` = pokok + insentif + lembur + bonus performa − potongan, dihitung server.

#### `POST /v1/payrolls/{id}/approve` 🔁 — `payroll.Approve`

Izin `payroll.manage`. Body:

| Field | Tipe | Wajib | Validasi |
|---|---|---|---|
| `version` | int | ya | → `409 stale_version` (mencegah menyetujui angka yang baru diubah di web) ⚠ |

Efek: status `approved`, `approved_by_name` / `approved_at` terisi. Respons `200` + `Payroll` lengkap.

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 409 | `state_conflict` | status bukan `draft` | `Status gaji sudah berubah. Muat ulang untuk melihat keadaan terbaru.` ⚠ |
| 409 | `stale_version` | versi tidak cocok | |
| 403 | `forbidden` | tanpa `payroll.manage` | |

#### `POST /v1/payrolls/{id}/pay` 🔁 — `payroll.Pay`

Izin `payroll.manage`.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `version` | int | ya | | → `409 stale_version` |
| `payment_method` | `payroll_payment_method` | ya | `transfer` \| `cash` | `Metode wajib dipilih.` ⚠ (`required` / `invalid`) |
| `paid_date` | date | ya | ≥ tanggal `approved_at`; tidak di masa depan ⚠ | `Tanggal bayar tidak boleh sebelum tanggal disetujui.` (`out_of_range`) · `Tanggal bayar tidak boleh di masa depan.` ⚠ (`out_of_range`) |

Efek (satu transaksi): status `paid`, `paid_by_name` / `paid_date` / `payment_method` terisi; slip gaji dibuat (`has_slip = true`); biaya **sistem** kategori `Gaji ABK / Karyawan` (kelompok `labor`, `source_ref = payroll-{n}`, tanggal `paid_date`) diposting ke Biaya ⚠. Respons `200` + `Payroll` lengkap.

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 409 | `state_conflict` | status bukan `approved` | `Status gaji sudah berubah. Muat ulang untuk melihat keadaan terbaru.` ⚠ |
| 409 | `stale_version` | versi tidak cocok | |
| 422 | `validation_failed` | tabel di atas | |
| 422 | `period_closed` | `paid_date` jatuh di periode akuntansi `CLOSED` | `Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.` |

Aturan: tidak ada pembatalan persetujuan/pembayaran di API mobile (web).

---

### 5.10 Laporan

Aturan izin laporan (server adalah otoritas; laporan terlarang **tidak muncul** di katalog, dan membukanya langsung → `404 not_found`):

1. Syarat dasar semua endpoint: `report.view` (ABK dan Tim Cold Storage tidak punya → `403 forbidden`).
2. Tiap definisi laporan punya `required_permissions` (internal server). `audit-trail` hanya untuk peran `management` dan `super-admin` — diwujudkan sebagai izin `audit.view` ⚠.
3. Kolom / KPI bertipe `money` ditandai 💰 di definisi dan **dihilangkan** (kolom, sel, total, KPI) bila pengguna tak punya `finance.view` (laporan `payroll`: `payroll.view`). Laporan yang seluruh isinya rupiah (penanda `money_only`) tidak muncul di katalog bagi pengguna tanpa izin itu ⚠ — lihat §6 no. 2 (bertentangan dengan angka `43 laporan` Farm Manager).

Slug laporan (`id`), 44 butir:

| `group` | `id` → judul |
|---|---|
| `livestock` (11) | `livestock-population` Laporan Populasi Ternak · `livestock-population-by-block` Laporan Populasi per Blok · `livestock-entries` Laporan Ternak Masuk · `livestock-exits` Laporan Ternak Keluar · `livestock-mortality` Laporan Kematian Ternak · `weight-growth` Laporan Bobot & Pertumbuhan · `weighing-log` Laporan Log Penimbangan · `weighing-session-comparison` Perbandingan Sesi Timbang · `livestock-health` Laporan Kesehatan Ternak · `treatments` Laporan Treatment · `quarantine` Laporan Karantina |
| `operations` (12) | `pens` Laporan Kandang · `pen-transfers` Laporan Mutasi Kandang · `shift-handovers` Laporan Serah Terima Shift · `feed` Laporan Pakan · `team-performance` Laporan Performa Tim Kandang · `payroll` Laporan Gaji Tim Kandang · `feed-stock-card` Laporan Kartu Stok Pakan · `feed-purchases` Laporan Pembelian Pakan · `feeding` Laporan Pemberian Pakan · `feeding-daily` Rekap Pemberian Pakan per Hari · `feeding-monthly` Rekap Pemberian Pakan per Bulan · `feed-cost-by-batch` Laporan Biaya Pakan per Batch |
| `slaughter_warehouse` (7) | `slaughter` Laporan Pemotongan · `slaughter-yield` Laporan Yield Pemotongan · `carcasses` Laporan Karkas · `cold-storage-stock` Laporan Stok Cold Storage · `warehouse-movements` Laporan Mutasi Stok Gudang · `expiry` Laporan Expired & Hampir Expired · `shipments` Laporan Pengiriman |
| `sales_finance` (10) | `sales` Laporan Penjualan · `sales-batches` Laporan Batch Penjualan · `aqiqah-fertilizer` Laporan Jasa Aqiqah & Pupuk · `invoices` Laporan Invoice · `payments` Laporan Pembayaran · `receivables-aging` Laporan Umur Piutang · `expenses` Laporan Biaya · `revenues` Laporan Pendapatan · `profit-loss` Laporan Laba Rugi · `profit-loss-batch-history` Laporan Laba Rugi — Riwayat Batch |
| `partner` (2) | `partners` Laporan Mitra · `partner-settlements` Laporan Settlement Mitra |
| `control` (2) | `variance` Laporan Selisih (Variance) · `audit-trail` Laporan Audit Trail |

Judul dan keterangan dikirim server persis seperti katalog di `rinci/12-tugas-laporan.md`.

#### `GET /v1/reports` — `report.List`

Izin `report.view`. Tanpa parameter (pencarian & saring kelompok dilakukan aplikasi atas judul, keterangan, nama kelompok). Tanpa paging: seluruh katalog yang diizinkan (≤ 44) dalam satu respons, urut kelompok lalu urutan katalog.

`summary`: `total_count` (`43 laporan tersedia untuk Anda`), `groups`: `[ { "group", "count" } ]` (`11 laporan`; kelompok kosong tidak dikirim).

```json
{
  "data": [ { "id": "invoices", "title": "Laporan Invoice", "description": "Invoice: jatuh tempo, total, terbayar, sisa, dan status.",
    "group": "sales_finance", "can_export": true } ],
  "page": { "next_cursor": null, "has_more": false, "total": 43 },
  "summary": { "total_count": 43, "groups": [ { "group": "livestock", "count": 11 } ] }
}
```

Aturan: `TERAKHIR DIBUKA` disimpan lokal di perangkat (tanpa endpoint); butir lokal yang tak lagi ada di katalog dibuang aplikasi.

#### `GET /v1/reports/{id}` — `report.Run`

Izin `report.view` + izin laporan. `{id}` = slug. Menjalankan laporan dan mengembalikan definisi + data (`ReportResult`, §4.10).

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period` | `report_period` | `this_month` | periode aktif dari AFMS-801 / chip AFMS-802 |
| `from`, `to` | date | — | wajib bila `custom` (sheet Saring: `Tanggal Mulai` · `Tanggal Akhir`) |
| `<key saringan>` | string | `filters[].default` | satu parameter per `filters[].key` laporan itu (mis. `status=issued`, `customer_id=…`, `pen_id=…`, `is_unusual=true`); parameter yang bukan milik laporan → `400 bad_request` |

Tanpa `limit`/`cursor`: paling banyak **500 baris pertama** menurut urutan bawaan laporan.

```json
{ "data": {
  "id": "invoices", "title": "Laporan Invoice", "group": "sales_finance", "period_from": "2026-11-01", "period_to": "2026-11-13",
  "kpis": [
    { "key": "invoice_count", "label": "Jumlah Invoice", "type": "integer", "value": 11, "sub": null, "tone": null },
    { "key": "overdue_amount", "label": "Jatuh Tempo", "type": "money", "value": 4300000, "sub": "1 invoice", "tone": "danger" } ],
  "columns": [
    { "key": "number", "label": "No. Invoice", "type": "text", "width": 142 },
    { "key": "due_date", "label": "Jatuh Tempo", "type": "date", "width": 100 },
    { "key": "total", "label": "Total", "type": "money", "width": 118 },
    { "key": "status", "label": "Status", "type": "status", "width": 136,
      "options": [ { "value": "issued", "label": "Belum Lunas", "tone": "info" }, { "value": "overdue", "label": "Jatuh Tempo", "tone": "danger" } ] } ],
  "rows": [ { "cells": ["INV-2026-11-0004", "2026-11-10", 8600000, "overdue"], "tones": { "due_date": "danger" } } ],
  "totals": [null, null, 96450000, null],
  "row_count": 11, "total_row_count": 11, "is_truncated": false,
  "filters": [
    { "key": "customer_id", "label": "Customer", "type": "lookup", "lookup": "customers", "options": [], "default": null, "depends_on": null, "help": null },
    { "key": "status", "label": "Status", "type": "select", "lookup": null, "default": null, "depends_on": null,
      "options": [ { "value": "all", "label": "Semua (termasuk draft & batal)" }, { "value": "issued", "label": "Belum Lunas" } ],
      "help": "Bawaan: hanya invoice terbit. Draft dan batal muncul lewat pilihan status." } ],
  "active_filters": [],
  "export": { "formats": [ { "format": "pdf", "max_rows": 3000 }, { "format": "xlsx", "max_rows": null }, { "format": "csv", "max_rows": null } ] }
} }
```

Aturan:
- **Batas 500 baris**: `total_row_count > 500` → `rows` berisi 500 baris pertama, `is_truncated = true`, `row_count = 500`; `totals` dan `kpis` tetap mencakup **seluruh** data. Aplikasi menampilkan banner `Menampilkan 500 baris pertama dari {total_row_count} baris. …`.
- Kolom pertama `columns[0]` adalah kolom lengket. `width` dalam dp.
- Pewarnaan sel dari server: `rows[].tones` (mis. jatuh tempo lewat, selisih negatif → `danger`; sisa 0 → `neutral`); kolom `status` memakai `options[].tone`. Klien tidak menurunkan aturan warna sendiri.
- Pengecualian konvensi §1 (API tidak mengirim label): karena penampil generik, `label` kolom/KPI/saringan/opsi status **dikirim server** dalam bahasa `Accept-Language` ⚠.
- Saringan `type = lookup` memakai `GET /v1/lookups/{lookup}`; `depends_on` menyebut key saringan induk (mis. `block_id` bergantung `pen_id`). Pilihan `Semua` = parameter tidak dikirim.
- `active_filters` hanya memuat saringan yang berbeda dari bawaan (rentang tanggal tidak termasuk).
- Tanpa data → `rows: []`, `totals: null`, `kpis` bernilai 0, `total_row_count: 0`.
- `export = null` bila laporan tidak boleh diekspor.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | slug tidak dikenal **atau** laporan tidak diizinkan untuk pengguna |
| 400 | `bad_request` | parameter saringan bukan milik laporan / nilai salah bentuk |
| 403 | `forbidden` | tanpa `report.view` |

#### `POST /v1/reports/{id}/exports` 🔁 — `report.Export`

Izin `report.view` + izin laporan. Membuat berkas di server dan mengembalikan URL bertanda tangan (§9 konvensi); aplikasi mengunduh lalu membuka *share sheet*.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `format` | `export_format` | ya | termasuk `export.formats` laporan itu | `Format tidak didukung untuk laporan ini.` ⚠ (`not_allowed`) |
| `period` | `report_period` | ya | | `Periode tidak valid.` ⚠ (`invalid`) |
| `from`, `to` | date | bila `custom` | `from ≤ to` | `Tanggal Mulai dan Tanggal Akhir wajib diisi.` ⚠ (`required`) |
| `filters` | object | tidak | `{ "<key>": "<nilai>" }`; key harus milik laporan | `Saringan tidak dikenal.` ⚠ (`invalid`) |

Respons `201`:

```json
{ "data": { "url": "https://files.example/…?sig=…", "filename": "laporan-invoice-2026-11-01_2026-11-13.pdf",
  "content_type": "application/pdf", "size": 84211, "row_count": 11, "expires_at": "2026-11-13T10:47:00+07:00" } }
```

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 422 | `out_of_range` | `format = pdf` dan jumlah baris > `max_rows` laporan (3.000; Log Penimbangan 400) | `PDF maksimal {max_rows} baris. Persempit periode atau bagikan sebagai Excel atau CSV.` ⚠ |
| 422 | `validation_failed` | tabel di atas | |
| 404 | `not_found` | slug tak dikenal / laporan tidak diizinkan / `can_export = false` | |

Aturan: Excel dan CSV memuat **seluruh** baris (tanpa batas 500); kolom 💰 yang tidak boleh dilihat pengguna juga tidak ada di berkas; URL berumur ≤ 5 menit; pemutaran ulang dengan `Idempotency-Key` yang sama mengembalikan berkas yang sama (URL ditandatangani ulang bila sudah kedaluwarsa) ⚠; setiap ekspor dicatat di audit.

---

### 5.11 Lookup

Pola §10 konvensi: `GET /v1/lookups/{name}?q=&limit=&cursor=` → butir `{ "id", "label", "sublabel", "disabled" }`. Field tambahan per lookup ditulis di bawah. Tidak ada lookup yang mengirim nilai rupiah.

| Path | Izin | `label` · `sublabel` | Parameter tambahan | Field tambahan | Catatan |
|---|---|---|---|---|---|
| `/v1/lookups/expense-categories` | `finance.view` | nama kategori · label kelompok (`Operasional`) | `group` (`expense_group`) | `group` | urutan master (bukan abjad); hanya kategori aktif; `q` mencocokkan nama |
| `/v1/lookups/partners` | `partner.view` | nama mitra · skema (`Bagi hasil`) | `status` (bawaan `active`) | `scheme` | untuk field Mitra di AFMS-602 |
| `/v1/lookups/employees` | `employee.view` | nama · `{jabatan} · {kandang} · Shift {shift}` | `include_inactive` (bool, bawaan `false`), `exclude_ids` (UUID dipisah koma — PIC terpilih pada sheet `Tambah Petugas`) | `placement` (`Placement` \| null) | `q` mencocokkan nama; ABK nonaktif (bila diminta) `disabled = true` |
| `/v1/lookups/positions` | `employee.view` | nama jabatan · `null` | — | — | `ABK kandang`, `Tim cold storage` |
| `/v1/lookups/task-templates` | `task.view` | nama jobdesk · nama kategori | `category_id` | `category` (`Ref` \| null) | master tugas aktif; `q` mencocokkan nama |
| `/v1/lookups/task-categories` | `task.view` | nama kategori · `null` | — | — | chip Kategori AFMS-706 & saring AFMS-704 |

Contoh (`expense-categories`):

```json
{ "data": [
    { "id": "0193…", "label": "Pakan", "sublabel": "Pakan", "disabled": false, "group": "feed" },
    { "id": "0193…", "label": "Operasional Kandang", "sublabel": "Operasional", "disabled": false, "group": "operational" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 12 } }
```

Aturan: `sublabel` dikirim server dalam bahasa `Accept-Language` (pola §10); lookup tidak punya `summary` maupun `allowed_actions`; galat khusus: tidak ada. Pengguna `finance.manage` yang membuka field Mitra harus punya `partner.view` (mock Finance: `partner.*`); tanpa itu field Mitra disembunyikan aplikasi.

## 6. Asumsi & pertanyaan

Semua butir di bawah adalah keputusan dokumen ini (⚠) sampai dijawab produk/backend.

**Izin & visibilitas**

1. ⚠ **Siapa boleh membuat / memverifikasi tugas.** Mock RBAC memberi ABK `task.manage`, padahal Verifikasi/Tolak “hanya untuk bukan-ABK” dan FAB `Buat Tugas` masih pertanyaan produk. Keputusan: kolom Izin tetap `task.manage`; `verify`, `reject`, `create`, `edit`, `cancel`, `reopen` menuntut **tambahan** `employee.manage` (pengelola tim). Alternatif yang lebih bersih: izin baru `task.verify` dan `task.assign` (keduanya tercakup `task.*` Farm Manager). Mana yang dipakai?
2. ⚠ **Rupiah di laporan untuk Farm Manager.** Spesifikasi menyebut Farm Manager melihat 43 laporan (termasuk Laba Rugi, Biaya, Gaji), tetapi peran itu tidak punya `finance.view` dan §8 konvensi menyatakan penyembunyian uang berlaku juga untuk laporan. Keputusan (paling konservatif): kolom 💰 dihilangkan dan laporan `money_only` disembunyikan tanpa `finance.view` → Farm Manager akan melihat **kurang dari 43**. Alternatif: `report.view` dinyatakan sebagai izin pembuka rupiah khusus laporan. Perlu keputusan + daftar `required_permissions` per laporan.
3. ⚠ **Audit Trail** dibatasi lewat izin `audit.view` (tidak ada di RBAC.md; diberikan ke `management` dan `super-admin`). Setuju dengan nama izinnya?
4. ⚠ **Lingkup Performa**: `team` = `performance.manage` atau akun tidak terhubung ke Data ABK; `self` = akun terhubung tanpa `performance.manage`. `notes` hanya untuk `performance.manage` (Finance melihat skor tim tanpa catatan manajer). Benar?
5. ⚠ **Skor performa di Detail ABK** (`monthly_performance.performance_score`) hanya dikirim untuk lingkup `team` atau diri sendiri; `phone` hanya `employee.manage`/diri sendiri; `notes` hanya `employee.manage`.
6. ⚠ **Pengaruh `bonus_score`** (nilai tambahan 0–100) terhadap skor akhir tidak dijelaskan spesifikasi (contoh artboard tidak konsisten). Rumus?
7. ⚠ **Persetujuan gaji**: contoh artboard menulis `Disetujui oleh Pak Dian` (Farm Manager) sedangkan Farm Manager hanya `payroll.view`. Siapa yang menyetujui — perlu izin terpisah `payroll.approve`?
8. Izin `management` / `cold-storage` / `auditor` belum ada; dokumen ini mengasumsikan `management` memegang `finance.view`, `report.view`, `audit.view` tanpa `*.manage`.

**Perilaku bisnis**

9. ⚠ **Biaya gaji** diposting sebagai biaya sistem saat `pay` (bukan saat `approve`), tanggal = `paid_date`; karena itu `pay` bisa gagal `period_closed`.
10. ⚠ **`overdue`** diperlakukan sebagai status turunan untuk `not_started`/`in_progress`; `rejected` tidak berubah menjadi `overdue`. `complete` langsung dari `not_started` mengisi `started_at = completed_at`. `reject` mengosongkan `completed_at`.
11. ⚠ **Foto bukti tugas** opsional; kewajiban ditegakkan lewat pengaturan farm di server (pesan dari set artboard statis).
12. ⚠ **Perpindahan bertanggal efektif mendatang** diterima dan berlaku otomatis pada harinya; `effective_date` tidak boleh mendahului perpindahan terakhir. Tipe `entry` tidak dihitung di ringkasan bulan dan tidak tampil di AFMS-707.
13. ⚠ **Alokasi `Produk` pada biaya**: `product_id` merujuk lookup `products` milik modul lain. Apakah yang dimaksud produk stok, atau kelompok produk Profitabilitas (`Hewan hidup` / `Karkas` / `Daging potong` / `Jasa aqiqah & pupuk`)? Enum `product_group` juga asumsi.
14. ⚠ **`share_ratio` kontrak** (`60 : 40`): pihak mana yang pertama (farm atau mitra) tidak dinyatakan; dikirim sebagai `first`/`second` apa adanya.
15. ⚠ `edit` biaya tetap ditawarkan untuk biaya di periode tertutup (penolakan baru saat `PATCH`), agar pengguna melihat pesan `period_closed` dari spesifikasi. Alternatif: kirim `is_period_closed` dan sembunyikan tombol.
16. ⚠ Nomor biaya tidak berubah bila tanggal dipindah ke bulan lain.

**Bentuk API**

17. ⚠ `{id}` pada `/v1/reports/{id}` adalah **slug** (bukan UUID); `{id}` pada `/v1/performance/{id}` adalah `employee_id` + query `month`.
18. ⚠ Penampil laporan mengirim `label` kolom/KPI/opsi dari server (pengecualian aturan “label di aplikasi”). Saringan laporan dikirim sebagai parameter query polos per `key`.
19. ⚠ Ekspor laporan **sinkron** (`POST …/exports` langsung mengembalikan URL). Bila laporan besar butuh > beberapa detik, perlu pola asinkron (`202` + polling)?
20. ⚠ Slip gaji lewat `GET /v1/documents/payroll-slip/{id}`; nilai `type` final dan izinnya harus diselaraskan dengan `endpoints/01-…`.
21. ⚠ Nama lookup lintas modul yang dipakai di sini (`suppliers`, `pens`, `blocks`, `products`, `customers`) mengikuti dokumen pemiliknya; sesuaikan bila berbeda.
22. ⚠ Semua kalimat bertanda ⚠ di tabel validasi/galat adalah teks baru bergaya prototipe dan perlu tinjauan produk. Batas panjang (keterangan 200, catatan 500/1000, nama 100) dan nominal maksimum juga asumsi.
