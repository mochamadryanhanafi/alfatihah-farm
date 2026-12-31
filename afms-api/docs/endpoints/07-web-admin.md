# 07 · Web Admin — Pengaturan, Master Data, User & Hak Akses, Audit, Periode, Dashboard, Scan & Trace, Impor/Ekspor, Label, Aksi Void/Batal/Revisi, Mitra (tulis), Gaji (tulis)

> **DRAF** — Mengikuti `../API-CONVENTIONS.md` (selanjutnya **KONV**). Dokumen ini hanya menulis endpoint **tambahan** yang dibutuhkan aplikasi web (SvelteKit, `afms-web/`) dan belum ada di dokumen `01`–`06` (199 endpoint). Aplikasi Laravel lama digantikan; seluruh fungsinya harus ada di API Go ini.
> Sumber kebutuhan: `afms-web/DESIGN.md` (§4 Dashboard, §5–§10 aksi per halaman, §11 Laporan, §12 Pengaturan, §13 Scan & Trace), `afms-web/docs/SCOPE-WEB.md` §1–§3, `docs/spec/SCOPE-MOBILE-VS-WEB.md`, `docs/spec/RBAC.md`, `docs/spec/rinci/14-mitra-web-keluar.md`.
> Tanda: 💰 = field uang (dihilangkan dari JSON tanpa izin pembukanya, KONV §8) · 🔁 = wajib `Idempotency-Key` · ⚠ = keputusan dokumen ini / kalimat baru yang belum ada di spesifikasi (lihat §8).
> Klien: web memakai `X-App-Platform: web`. Endpoint di sini boleh dipanggil klien lain yang punya izinnya, tetapi **aplikasi Android tidak memakainya** (kecuali yang disebut di dokumen lain).

## 1. Cakupan

### 1.1 Butir yang didesain di sini

| Butir (permintaan) | Halaman web (`DESIGN.md`) | Bagian | Jumlah endpoint |
|---|---|---|---|
| A. Pengaturan: Umum, Nomor Dokumen, Template Dokumen, Bahasa default, Informasi Sistem, Token API, Backup | §12.1, 12.6–12.11 | §6.1 | 16 |
| B. Master Data (24 set) — pola generik `/v1/master-data/{dataset}` | §12.2 | §6.2 | 6 |
| C. User, Role, Hak Akses, undangan/atur kata sandi, Audit Trail | §12.3–12.5, AFMS-ABK-Form | §6.3–§6.5 | 17 |
| D. Tutup Periode, Buka Kembali, Adjustment (+ persetujuan) | §10.5 | §6.6 | 9 |
| E. Dashboard web, Scan & Trace, ekspor, impor, pekerjaan latar, aksi massal ternak, label cetak | §4, §5.1, §8.2, §11, §13.1 | §6.7–§6.12 | 18 |
| F. Void/batal/hapus draft/revisi (penjualan, keuangan, mutasi), Mitra (tulis), Gaji (buat/ubah/batal, gaji pokok), lampiran chiller, catatan jasa lama | §6.2, §9, §10.1–10.3, §7.5 | §6.13–§6.17 | 38 |
| **Total** | | | **104** |

### 1.2 Sudah ada di dokumen `01`–`06` (tidak ditulis ulang)

| Butir | Sudah ada di | Catatan |
|---|---|---|
| Bahasa per pengguna (tombol ID \| EN, tab Bahasa pribadi) | `01` `PATCH /v1/me` | Hanya **bahasa default sistem** yang baru (§6.1.4) |
| Profil & Password (`profile.edit`) | `01` `GET/PATCH /v1/me`, `POST /v1/me/password` | |
| Login, refresh, logout | `01` `/v1/auth/*` | Hanya `accept-invitation` / `validate-invitation` yang baru |
| Notifikasi (daftar, baca, tandai semua) | `01` `/v1/notifications…` | Filter `severity`/`type` untuk web: usulan di §7 |
| Pencarian global (6 kelompok termasuk LOT, Karkas) | `01` `GET /v1/search` | |
| Scan blok QR | `01` `GET /v1/scan/resolve` | Scan kode lain: `GET /v1/scan/identify` (baru) |
| Dokumen PDF invoice, nota timbang, kwitansi, surat jalan, slip gaji | `01` `GET /v1/documents/{type}/{id}` | Hanya `type` baru `legacy-service-note` (§7) |
| Pusat Laporan: katalog 44 laporan, jalankan, ekspor PDF/Excel/CSV sinkron | `06` `GET /v1/reports`, `GET /v1/reports/{id}`, `POST /v1/reports/{id}/exports` | Hanya varian **asinkron** untuk laporan besar yang baru (§6.9) |
| Item Stok & Persediaan (buat, ubah, nonaktifkan) | `03` `POST/GET/PATCH /v1/stock-items` | Dikeluarkan dari katalog master data (§6.2) |
| Pembelian persediaan (tandai dibayar, hapus), hapus transaksi stok, hapus catatan pakan | `03` | |
| ABK buat / ubah / nonaktifkan (`status=inactive`), Perpindahan ABK | `06` `POST/PATCH /v1/employees…`, `/v1/employee-transfers` | Yang baru: undangan akun login (§6.3.2) dan gaji pokok (§6.17.4) |
| Customer tambah / ubah / nonaktifkan (`is_active=false`) | `05` `POST/PATCH /v1/customers` | Yang baru: **hapus** (§6.13.7) |
| Jadwal potong: batalkan batch | `04` `POST /v1/slaughter-batches/{id}/cancel` | |
| Tugas: batalkan / buka lagi / verifikasi | `06` `/v1/tasks/{id}/…` | |
| Gaji: setujui, bayar | `06` `POST /v1/payrolls/{id}/approve`, `…/pay` | Yang baru: buat, ubah draft, batal (§6.17) |
| Kematian: setujui; Karantina: akhiri; Timbang: koreksi | `02` | |
| Pemeriksaan `period_closed` pada transaksi baru | semua modul (`422 period_closed`) | Mekanisme tutup/buka periodenya baru (§6.6) |
| Lookup baca-saja (`breeds`, `suppliers`, `pens`, `blocks`, `shifts`, `positions`, `expense-categories`, `task-categories`, `task-templates`, `warehouses`, `storage-locations`, …) | `01`–`06` `GET /v1/lookups/{name}` | Nama lookup untuk dataset baru = kunci dataset (§6.2.1); data tulis lewat master data |

### 1.3 Tidak didesain (tanpa dasar di dokumen sumber) — lihat §8

Pembersihan cache sistem (`TODO(design)` di `DESIGN.md` §12.10), snapshot performa, simpan/ubah catatan kesehatan, ubah ternak massal selain empat aksi di §6.10, pengiriman push, **pemulihan** (restore) dan pengunduhan backup dari UI.

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/settings/general` | `settings.view` | Web §12.1 Umum | `settings.GetGeneral` | |
| PATCH | `/v1/settings/general` | `settings.manage` | Web §12.1 Umum | `settings.UpdateGeneral` | |
| GET | `/v1/settings/numbering` | `settings.view` | Web §12.7 Nomor Dokumen | `settings.GetNumbering` | |
| PATCH | `/v1/settings/numbering` | `settings.manage` | Web §12.7 Nomor Dokumen | `settings.UpdateNumbering` | |
| POST | `/v1/settings/numbering/preview` | `settings.view` | Web §12.7 (contoh nomor berikutnya) | `settings.PreviewNumbering` | |
| GET | `/v1/settings/document-templates` | `settings.view` | Web §12.8 Template Dokumen | `settings.GetTemplates` | |
| PATCH | `/v1/settings/document-templates` | `settings.manage` | Web §12.8 Template Dokumen | `settings.UpdateTemplates` | |
| GET | `/v1/settings/language` | `settings.view` | Web §12.6 Bahasa | `settings.GetLanguage` | |
| PATCH | `/v1/settings/language` | `settings.manage` | Web §12.6 Bahasa | `settings.UpdateLanguage` | |
| GET | `/v1/settings/system` | `system.view` | Web §12.10 Sistem | `settings.GetSystem` | |
| GET | `/v1/settings/backups` | `system.backup` | Web §12.11 Backup | `backup.List` | |
| POST | `/v1/settings/backups` | `system.backup` | Web §12.11 Backup (Backup Sekarang) | `backup.Create` | 🔁 |
| PUT | `/v1/settings/backups/drive` | `system.backup` | Web §12.11 Backup (Pasang Google Drive) | `backup.SetDrive` | |
| GET | `/v1/settings/email` | `system.email` | Web §12.12 Email | `email.Get` | |
| PUT | `/v1/settings/email` | `system.email` | Web §12.12 Email (Pengirim) | `email.Update` | |
| PATCH | `/v1/settings/email` | `system.email` | Web §12.12 Email (Keamanan Akun) | `email.UpdatePolicy` | |
| POST | `/v1/settings/email/test` | `system.email` | Web §12.12 Email (Kirim Email Percobaan) | `email.SendTest` | 🔁 |
| GET | `/v1/api-tokens` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.List` | |
| POST | `/v1/api-tokens` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.Create` | 🔁 |
| DELETE | `/v1/api-tokens/{id}` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.Revoke` | |
| GET | `/v1/master-data` | `master.view` | Web §12.2 Master Data (beranda) | `masterdata.ListDatasets` | |
| GET | `/v1/master-data/{dataset}` | `master.view` | Web §12.2 (daftar per data) | `masterdata.List` | |
| POST | `/v1/master-data/{dataset}` | `master.manage` | Web §12.2 (Tambah) | `masterdata.Create` | 🔁 |
| GET | `/v1/master-data/{dataset}/{id}` | `master.view` | Web §12.2 (Ubah) | `masterdata.Get` | |
| PATCH | `/v1/master-data/{dataset}/{id}` | `master.manage` | Web §12.2 (Ubah) | `masterdata.Update` | |
| DELETE | `/v1/master-data/{dataset}/{id}` | `master.manage` | Web §12.2 (Hapus) | `masterdata.Delete` | |
| GET | `/v1/users` | `user.view` | Web §12.3 User & Roles | `user.List` | |
| POST | `/v1/users` | `user.manage` | Web §12.3 (Tambah User) | `user.Create` | 🔁 |
| GET | `/v1/users/{id}` | `user.view` | Web §12.3 (Ubah) | `user.Get` | |
| PATCH | `/v1/users/{id}` | `user.manage` | Web §12.3 (Ubah) | `user.Update` | |
| POST | `/v1/users/{id}/reset-password` | `user.manage` | Web §12.3 (seksi Password) | `user.ResetPassword` | 🔁 |
| POST | `/v1/users/{id}/invitation` | `user.manage` | Web §12.3 (kirim ulang undangan) | `user.ResendInvitation` | 🔁 |
| POST | `/v1/employees/{id}/invitation` | `user.manage` | AFMS-ABK-Form, Web §7.1 (Akun login) | `employee.Invite` | 🔁 |
| POST | `/v1/auth/validate-invitation` | `publik` | Web halaman Atur Kata Sandi | `identity.ValidateInvitation` | |
| POST | `/v1/auth/accept-invitation` | `publik` | Web halaman Atur Kata Sandi | `identity.AcceptInvitation` | |
| GET | `/v1/roles` | `role.view` | Web §12.4 Hak Akses | `role.List` | |
| POST | `/v1/roles` | `role.manage` | Web §12.4 (Tambah Role) | `role.Create` | 🔁 |
| GET | `/v1/roles/{id}` | `role.view` | Web §12.4 (Atur Role) | `role.Get` | |
| PATCH | `/v1/roles/{id}` | `role.manage` | Web §12.4 (Atur Role) | `role.Update` | |
| DELETE | `/v1/roles/{id}` | `role.manage` | Web §12.4 (Hapus) | `role.Delete` | |
| GET | `/v1/permissions` | `role.view` | Web §12.4 (matriks modul × aksi) | `role.ListPermissions` | |
| GET | `/v1/audit-logs` | `audit.view` | Web §12.5 Audit Trail | `audit.List` | |
| GET | `/v1/audit-logs/{id}` | `audit.view` | Web §12.5 (Detail) | `audit.Get` | |
| GET | `/v1/accounting-periods` | `period.view` | Web §10.5 Tutup Periode | `period.List` | |
| GET | `/v1/accounting-periods/preview` | `period.manage` | Web §10.5 (modal Tutup Periode) | `period.PreviewClose` | |
| POST | `/v1/accounting-periods` | `period.manage` | Web §10.5 (modal Tutup Periode) | `period.Close` | 🔁 |
| POST | `/v1/accounting-periods/{id}/reopen` | `period.manage` | Web §10.5 (modal Buka Kembali) | `period.Reopen` | 🔁 |
| GET | `/v1/adjustments` | `period.view` | Web §10.5 (Adjustment) | `adjustment.List` | |
| POST | `/v1/adjustments` | `period.adjust` | Web §10.2, §10.3, §10.5 (ajukan) | `adjustment.Create` | 🔁 |
| GET | `/v1/adjustments/{id}` | `period.view` | Web §10.5 (Adjustment) | `adjustment.Get` | |
| POST | `/v1/adjustments/{id}/approve` | `period.approve` | Web §10.5 (Adjustment) | `adjustment.Approve` | 🔁 |
| POST | `/v1/adjustments/{id}/reject` | `period.approve` | Web §10.5 (Adjustment) | `adjustment.Reject` | 🔁 |
| GET | `/v1/dashboard` | `dashboard.view` | Web §4 Dashboard | `dashboard.Get` | |
| GET | `/v1/dashboard/trends` | `dashboard.view` | Web §4 Dashboard (Tren) | `dashboard.GetTrends` | |
| GET | `/v1/scan/identify` | `scan.use` | Web §13.1 Scan & Trace | `scan.Identify` | |
| GET | `/v1/traces/{type}/{id}` | `trace.view` | Web §13.1 (Hasil Trace), §8.4 (Trace LOT) | `trace.Get` | |
| POST | `/v1/reports/{id}/export-jobs` | `report.view` | Web §11.2 (Export besar) | `report.ExportAsync` | 🔁 |
| GET | `/v1/jobs/{id}` | `—` | Web (status pekerjaan latar) | `job.Get` | |
| POST | `/v1/exports` | `export.run` | Web §5–§10 (Export Excel/CSV) | `exporter.Create` | 🔁 |
| GET | `/v1/import-templates` | `import.manage` | Web §5.1–5.3 (Import Massal) | `importer.ListTemplates` | |
| GET | `/v1/import-templates/{resource}` | `import.manage` | Web (Unduh template) | `importer.GetTemplate` | |
| GET | `/v1/imports` | `import.manage` | Web (Riwayat impor) | `importer.List` | |
| POST | `/v1/imports` | `import.manage` | Web (Unggah) | `importer.Create` | 🔁 |
| GET | `/v1/imports/{id}` | `import.manage` | Web (Validasi / Pratinjau) | `importer.Get` | |
| GET | `/v1/imports/{id}/rows` | `import.manage` | Web (Pratinjau baris) | `importer.ListRows` | |
| POST | `/v1/imports/{id}/commit` | `import.manage` | Web (Proses impor) | `importer.Commit` | 🔁 |
| POST | `/v1/imports/{id}/cancel` | `import.manage` | Web (Batalkan impor) | `importer.Cancel` | 🔁 |
| POST | `/v1/livestock/bulk-actions` | `livestock.manage` | Web §5.1 (bar aksi massal) | `livestock.BulkAction` | 🔁 |
| POST | `/v1/labels` | `label.print` | Web §5.1, §6.1, §8.2, §8.4 (Cetak Label) | `label.Create` | 🔁 |
| GET | `/v1/labels` | `label.print` | Web §8.2 (Riwayat Cetak Label) | `label.List` | |
| POST | `/v1/sales-orders/{id}/cancel` | `sales.void` | Web §9.2 (Batalkan SO) | `salesorder.Cancel` | 🔁 |
| DELETE | `/v1/sales-orders/{id}` | `sales.void` | Web §9.2 (Hapus draft) | `salesorder.DeleteDraft` | |
| GET | `/v1/sales-orders/{id}/chiller-details` | `sales.view` | Web §9.2, §9.5 (Lampiran Chiller) | `salesorder.GetChillerDetails` | |
| PUT | `/v1/sales-orders/{id}/chiller-details` | `sales.manage` | Web §9.2, §9.5 (Lampiran Chiller) | `salesorder.SaveChillerDetails` | |
| PUT | `/v1/weigh-notes/{id}/lines` | `sales.manage` | Web §9.4 (nota draft lama) | `weighnote.SaveLines` | |
| POST | `/v1/weigh-notes/{id}/complete` | `sales.manage` | Web §9.4 (nota draft lama) | `weighnote.Complete` | 🔁 |
| POST | `/v1/weigh-notes/{id}/void` | `sales.void` | Web §9.4 (Void nota timbang) | `weighnote.Void` | 🔁 |
| DELETE | `/v1/weigh-notes/{id}` | `sales.void` | Web §9.4 (Hapus draft) | `weighnote.DeleteDraft` | |
| PATCH | `/v1/invoices/{id}` | `invoice.manage` | Web §9.5 (Ubah / Revisi Invoice) | `invoice.Revise` | |
| POST | `/v1/invoices/{id}/void` | `invoice.void` | Web §9.5 (Void Invoice) | `invoice.Void` | 🔁 |
| POST | `/v1/payments/{id}/void` | `payment.void` | Web §9.8 (modal Void) | `payment.Void` | 🔁 |
| PATCH | `/v1/delivery-notes/{id}` | `sales.manage` | Web §9.7 (Ubah Surat Jalan) | `deliverynote.Update` | |
| POST | `/v1/delivery-notes/{id}/void` | `sales.void` | Web §9.7 (Void Surat Jalan) | `deliverynote.Void` | 🔁 |
| POST | `/v1/shipments/{id}/cancel` | `shipment.void` | Web §9.9 (modal Batalkan Pengiriman) | `shipment.Cancel` | 🔁 |
| DELETE | `/v1/customers/{id}` | `customer.manage` | Web §9.1 (Hapus Customer) | `customer.Delete` | |
| GET | `/v1/legacy-service-notes` | `sales.view` | Web §9.3 (Riwayat Sebelum Digabung) | `servicenote.List` | |
| POST | `/v1/expenses/{id}/void` | `finance.void` | Web §10.2 (modal Void Biaya) | `expense.Void` | 🔁 |
| POST | `/v1/revenues/{id}/void` | `finance.void` | Web §10.3 (Void pendapatan manual lama) | `revenue.Void` | 🔁 |
| POST | `/v1/transfers/{id}/receive` | `transfer.receive` | Web §6.2 (Konfirmasi Penerimaan) | `transfer.Receive` | 🔁 |
| POST | `/v1/transfers/{id}/complete` | `transfer.manage` | Web §6.2 (stepper Selesai) | `transfer.Complete` | 🔁 |
| POST | `/v1/partners` | `partner.manage` | Web §10.1 (Tambah Mitra) | `partner.Create` | 🔁 |
| PATCH | `/v1/partners/{id}` | `partner.manage` | Web §10.1 (Ubah Mitra) | `partner.Update` | |
| POST | `/v1/partners/{id}/contracts` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.CreateContract` | 🔁 |
| PATCH | `/v1/partners/{id}/contracts/{contract_id}` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.UpdateContract` | |
| POST | `/v1/partners/{id}/contracts/{contract_id}/complete` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.CompleteContract` | 🔁 |
| GET | `/v1/partners/{id}/claims` | `partner.view` | Web §10.1 (tab Klaim) | `partner.ListClaims` | |
| POST | `/v1/partners/{id}/claims` | `partner.manage` | Web §10.1 (tab Klaim) | `partner.CreateClaim` | 🔁 |
| PATCH | `/v1/partners/{id}/claims/{claim_id}` | `partner.manage` | Web §10.1 (tab Klaim) | `partner.UpdateClaim` | |
| POST | `/v1/partners/{id}/claims/{claim_id}/resolve` | `settlement.manage` | Web §10.1 (tab Klaim) | `partner.ResolveClaim` | 🔁 |
| GET | `/v1/partners/{id}/settlements` | `settlement.view` | Web §10.1 (tab Settlement) | `partner.ListSettlements` | |
| POST | `/v1/partners/{id}/settlements/preview` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.PreviewSettlement` | |
| POST | `/v1/partners/{id}/settlements` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.CreateSettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/approve` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.ApproveSettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/pay` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.PaySettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/cancel` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.CancelSettlement` | 🔁 |
| POST | `/v1/payrolls` | `payroll.manage` | Web §7.5 (Buat Slip Gaji) | `payroll.Create` | 🔁 |
| PATCH | `/v1/payrolls/{id}` | `payroll.manage` | Web §7.5 (Ubah) | `payroll.Update` | |
| POST | `/v1/payrolls/{id}/cancel` | `payroll.void` | Web §7.5 (Batalkan) | `payroll.Cancel` | 🔁 |
| PUT | `/v1/employees/{id}/salary` | `payroll.manage` | Web §7.1 (seksi Gaji) | `employee.UpdateSalary` | |

Jumlah: **111 endpoint**. Catatan 🔁: semua `POST` yang membuat data/mengubah status bertanda 🔁. **Pengecualian** (alasan di §8 WA-6): tiga `POST` **tanpa efek tulis** — `settings/numbering/preview`, `partners/{id}/settlements/preview`, `auth/validate-invitation` — dan satu `POST` publik, `auth/accept-invitation` (tanpa identitas pengguna untuk kunci; token undangan sekali pakai menjamin keamanan ulang). `PUT`, `PATCH`, dan `DELETE` tidak memakai 🔁 (sudah idempoten atau dijaga `version`, KONV §7).

Pola path: tidak ada dua pola yang berbeda hanya pada nama parameter; literal (`preview`, `bulk-actions`, `identify`, `trends`) hanya berdampingan dengan `{param}` pada kedalaman yang **lebih tangguh** (literal selalu lebih spesifik daripada `{param}` di segmen yang sama pada ServeMux Go 1.22+; tidak ada pasangan `/a/{x}/b` vs `/a/b/{y}`). Pemeriksaan terhadap `ROUTES.md`: tidak ada `method + path` yang sama dengan 199 rute lama.

## 3. Izin baru

Pola `domain.aksi`, algoritma `can()` sama dengan `RBAC.md` §2 (`domain.*` dan `*`). **Matriks peran di bawah adalah asumsi** — matriks peran web belum resmi (OPEN-QUESTIONS W-3). ✔ = diberi; — = tidak; `(w)` = hanya lewat wildcard `domain.*` pada peran contoh (RBAC.md: Finance punya `invoice.*`, `payment.*`, `shipment.*`, `partner.*`, `settlement.*`, `finance.*`, `payroll.*`; Farm Manager punya `farm.*`, `transfer.*`).

| Izin | Arti | Super Admin | Farm Manager | Finance | Management | Tim Cold Storage | ABK |
|---|---|---|---|---|---|---|---|
| `settings.view` | lihat Umum, Nomor Dokumen, Template, Bahasa default | ✔ | — | ✔ | ✔ | — | — |
| `settings.manage` | ubah pengaturan di atas | ✔ | — | — | — | — | — |
| `system.view` | Informasi Sistem & Pemeliharaan (versi, jumlah data) | ✔ | — | — | — | — | — |
| `system.backup` | lihat riwayat, menjalankan backup seluruh sistem (semua farm), dan memasang tujuan Google Drive | ✔ | — | — | — | — | — |
| `system.email` | mengatur akun email pengirim seluruh sistem dan sakelar keamanan akun (§6.1.8) | ✔ | — | — | — | — | — |
| `api_token.manage` | lihat semua / buat / cabut token API | ✔ | — | — | — | — | — |
| `user.view` | lihat daftar & detail user | ✔ | — | — | ✔ | — | — |
| `user.manage` | buat/ubah user, reset password, undangan | ✔ | — | — | — | — | — |
| `role.view` | lihat role & matriks hak akses | ✔ | — | — | ✔ | — | — |
| `role.manage` | buat/ubah/hapus role & hak akses | ✔ | — | — | — | — | — |
| `audit.view` | Audit Trail (+ ekspor lewat `export.run`) — sudah BARU di `PERMISSIONS.md` | ✔ | — | — | ✔ | — | — |
| `period.view` | lihat periode & Adjustment | ✔ | — | ✔ | ✔ | — | — |
| `period.manage` | tutup / buka kembali periode — **sudah ada** harfiah di `RBAC.md` (Finance) | ✔ | — | ✔ | — | — | — |
| `period.adjust` | mengajukan Adjustment | ✔ | — | ✔ | — | — | — |
| `period.approve` | menyetujui/menolak Adjustment (pemisahan tugas: bukan pengaju) | ✔ | — | — | — | — | — |
| `trace.view` | Trace rantai Supplier → Customer | ✔ | ✔ | ✔ | ✔ | ✔ | — |
| `import.manage` | impor massal (+ izin tulis domainnya, §6.11) | ✔ | ✔ | — | — | — | — |
| `export.run` | ekspor Excel/CSV daftar (+ izin lihat domainnya) | ✔ | ✔ | ✔ | ✔ | ✔ | — |
| `label.print` | cetak label QR/karkas/LOT | ✔ | ✔ | — | — | ✔ | — |
| `sales.void` | batalkan/hapus draft SO, void nota timbang, void surat jalan | ✔ | — | (w) ✔ | — | — | — |
| `invoice.manage` | ubah/revisi invoice | ✔ | — | (w) ✔ | — | — | — |
| `invoice.void` | void invoice | ✔ | — | (w) ✔ | — | — | — |
| `payment.void` | void pembayaran | ✔ | — | (w) ✔ | — | — | — |
| `shipment.void` | batalkan pengiriman | ✔ | — | (w) ✔ | — | (w) ✔ | — |
| `finance.void` | void biaya manual & pendapatan manual lama | ✔ | — | (w) ✔ | — | — | — |
| `payroll.void` | batalkan slip gaji | ✔ | — | (w) ✔ | — | — | — |
| `partner.manage` | tulis mitra, kontrak, klaim | ✔ | — | (w) ✔ | — | — | — |
| `settlement.view` | lihat settlement mitra | ✔ | — | (w) ✔ | — | — | — |
| `settlement.manage` | buat/setujui/bayar/batalkan settlement, putuskan klaim | ✔ | — | (w) ✔ | — | — | — |
| `farm.admin` | membuat/mengubah **Farm** (dataset `farms`) | ✔ | — | — | — | — | — |

Izin yang sudah ada dan dipakai dokumen ini tanpa perubahan: `dashboard.view`, `scan.use`, `report.view`, `master.view`, `master.manage`, `livestock.manage`, `transfer.manage`, `transfer.receive` (harfiah di `RBAC.md`, ABK), `sales.view`, `sales.manage`, `customer.manage`, `employee.manage`, `payroll.manage`, `partner.view`.

Aturan izin ganda (router memeriksa **satu** izin minimum di kolom *Izin*; handler memeriksa izin kedua yang disebut tiap endpoint): `exports` → izin lihat sumbernya; `imports` → izin tulis sumbernya; `livestock/bulk-actions` → `transfer.manage` / `exit.manage` menurut aksi; `labels` → izin lihat sumbernya; `traces` → izin lihat tiap bagian rantai (§6.8); Adjustment → `finance.view` (semua nilainya uang).

## 4. Enum

Nilai dikirim API (`snake_case`); label Indonesia hanya padanan untuk web.

| Enum | Nilai | Label |
|---|---|---|
| `dataset_key` | `farms` · `pens` · `blocks` · `shifts` · `task-categories` ⚠ · `task-templates` · `stock-categories` · `kpi-definitions` · `diseases` · `treatment-types` · `mortality-causes` · `medicines` · `vaccines` · `breeds` · `weight-grades` · `animal-types` · `suppliers` · `products` · `sales-services` · `warehouses` · `storage-locations` · `expense-categories` · `revenue-categories` · `positions` ⚠ | lihat §6.2.1 |
| `dataset_group` | `location` · `operations` · `health` · `livestock` · `relations` · `product_warehouse` · `finance` | Lokasi · Operasional · Kesehatan · Ternak · Relasi · Produk & Gudang · Keuangan |
| `field_type` | `string` · `text` · `integer` · `decimal` · `boolean` · `date` · `time` · `enum` · `ref` · `money` 💰 · `gram` · `percent` | |
| `numbering_style` | `simple` | Sederhana (`INV-2026-10-0001`) |
| | `formal` | Formal (`IJ-0022/SI/AFB/X/2026`) |
| `numbering_doc` | `sales_order` · `weigh_note` · `invoice` · `receipt` · `delivery_note` | Sales Order · Nota Timbang · Invoice · Kwitansi · Surat Jalan |
| `user_status` | `active` · `invited` · `inactive` | Aktif · Diundang · Nonaktif |
| `home_variant` | `super_admin` · `manager` · `finance` · `staff` · `cold_storage` | KONV/`01` §3.2 |
| `audit_action` | `create` · `update` · `delete` · `void` · `cancel` · `approve` · `reject` · `close` · `reopen` · `export` · `import` · `login` · `other` | badge berwarna |
| `period_status` | `closed` | Ditutup (CLOSED) |
| | `open` | Dibuka kembali |
| `adjustment_kind` ⚠ | `expense_correction` · `revenue_correction` | Koreksi Biaya · Koreksi Pendapatan |
| `adjustment_status` | `pending` · `approved` · `rejected` | Menunggu · Disetujui · Ditolak |
| `scan_kind` | `livestock` · `carcass` · `product_lot` · `shipment` · `delivery_note` · `slaughter_batch` · `block` | Ternak · Karkas · LOT · Pengiriman · Surat Jalan · Batch Potong · Blok |
| `trace_type` (segmen path) | `livestock` · `carcass` · `product-lot` · `shipment` · `slaughter-batch` | |
| `trace_node_key` | `origin` · `livestock` · `location` · `slaughter` · `carcass` · `lot` · `shipment` · `customer` | Supplier/Mitra · Ternak · Kandang & Blok · Pemotongan · Karkas · LOT · Pengiriman · Customer |
| `job_status` | `queued` · `running` · `succeeded` · `failed` · `expired` | Antre · Berjalan · Selesai · Gagal · Kedaluwarsa |
| `job_kind` | `export` · `report_export` | |
| `export_resource` | `livestock` · `livestock_intakes` · `weighings` · `livestock_exits` · `stock_items` · `stock_purchases` · `master_data` · `invoices` · `payments` · `expenses` · `revenues` · `profitability` · `audit_logs` | |
| `import_resource` | `livestock_intakes` · `weighings` · `master_data` | Ternak Masuk · Hasil Timbang · Master Data (+ `dataset`) |
| `import_status` | `validating` · `validated` · `failed` · `committing` · `committed` · `cancelled` · `expired` | Memvalidasi · Siap diproses · Gagal · Memproses · Selesai · Dibatalkan · Kedaluwarsa |
| `import_row_status` | `valid` · `warning` · `error` | |
| `bulk_action` | `move_pen` · `assign_partner` · `change_condition` · `mark_exited` | Pindah Kandang · Tetapkan Mitra · Ubah Kondisi · Ubah Status (keluar) |
| `label_kind` | `block_qr` · `carcass` · `livestock` · `product_lot` | Label QR Blok · Label Karkas · Label QR Ternak · Label QR LOT |
| `claim_kind` ⚠ | `mortality` · `cost` · `other` | Kematian · Biaya · Lainnya |
| `claim_status` ⚠ | `open` · `approved` · `rejected` | Terbuka · Disetujui · Ditolak |
| `settlement_status` ⚠ | `draft` · `approved` · `paid` · `cancelled` | Draft · Disetujui · Dibayar · Dibatalkan |
| `settlement_line_kind` ⚠ | `profit_share` · `cost_deduction` · `claim` · `manual` | Bagi hasil · Potongan biaya · Klaim · Manual |

**Penambahan nilai pada enum dokumen lain** (diminta; lihat §7): `transfer.status` += `received`, `completed` · `transfer_item.result` += `received`, `missing` · `payroll_status` += `cancelled` · `upload_purpose` += `company_logo`, `signature`, `import_file`.

**Kode galat baru** (melengkapi KONV §6; aplikasi memetakan HTTP + `error.code`, kode tak dikenal jatuh ke banner umum menurut HTTP):

| HTTP | `error.code` | Arti |
|---|---|---|
| 409 | `in_use` | data masih dipakai data lain; tidak boleh dihapus (hanya dinonaktifkan) |
| 409 | `system_protected` | data bawaan sistem (role `super_admin`, kategori sistem, shift bawaan) tidak boleh diubah/dihapus |
| 422 | `selection_changed` | jumlah butir terpilih (`select all matching`) berbeda dari `expected_count` |
| 422 | `import_has_errors` | impor tidak dapat diproses karena masih ada baris `error` |
| 422 | `invitation_invalid` | token undangan salah / kedaluwarsa / sudah dipakai |
| 422 | `email_failed` | email tidak dapat dikirim (§6.1.8, `01` §5.23) |

## 5. Skema & pola bersama

Rujukan ringkas: `Ref` = `{ "id", "name" }`; `DocRef` = `{ "id", "number" }`; `PersonRef` = `{ "id", "name" }`.

### 5.1 Pola aksi pembatalan (`cancel`, `void`, `delete`, `revise`) — berlaku untuk §6.13–§6.17

- Body aksi `POST …/void|cancel`: `{ "reason": string, "version": int }`. `reason` **wajib**, di-trim, 5–500 karakter: `Alasan wajib diisi (minimal 5 karakter).` ⚠ (`required` / `too_small`) · `Alasan maksimal 500 karakter.` ⚠ (`too_long`). `version` = `version` dari respons detail dokumen (tidak cocok → `409 stale_version`); wajib bila detail dokumen punya `version`, selain itu diabaikan.
- Respons `200` + objek detail dokumen terbaru (status baru, `allowed_actions` baru). `DELETE` → `204`; versi di query `?version=` (opsional ⚠, bila ada dan tidak cocok → `409 stale_version`).
- Seluruh efek ganda (dokumen turunan, stok, ternak, kwitansi, pendapatan) berjalan **dalam satu transaksi**; gagal di tengah → tidak ada yang berubah.
- Tanggal dokumen di periode `closed` → `422 period_closed`, pesan persis `Periode {Bulan YYYY} sudah ditutup. Data tidak dapat diubah langsung — ajukan koreksi.` (kalimat `06` §5.9). Koreksi hanya lewat Adjustment (§6.6).
- Setiap aksi dicatat di Audit Trail dengan `reason` (§6.5). Dokumen yang dibatalkan **tidak pernah dihapus fisik**; nomornya tetap dan tidak dipakai ulang.
- `allowed_actions` baru pada detail dokumen lama (diminta di §7): `cancel`, `void`, `delete`, `revise`, `edit_chiller`, `receive`, `complete` — hanya bila status memungkinkan **dan** pengguna punya izinnya.

Galat bersama (tidak diulang per endpoint):

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa izin di kolom *Izin* |
| 404 | `not_found` | dokumen tidak ada / di luar farm |
| 409 | `state_conflict` | status saat ini tidak mengizinkan aksi — `error.message` menyebut penyebab (kalimat per endpoint) |
| 409 | `stale_version` | `version` tidak cocok |
| 422 | `validation_failed` | `reason` kosong/salah bentuk |
| 422 | `period_closed` | tanggal dokumen di periode `closed` |

### 5.2 `Job` (pekerjaan latar belakang) — dipakai `exports`, `report export-jobs`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `kind` | `job_kind` | |
| `status` | `job_status` | |
| `progress_percent` | integer \| null | 0–100; `null` bila tak diketahui |
| `created_at`, `finished_at` | datetime | `finished_at` `null` selama belum selesai |
| `result` | objek \| null | hanya `succeeded`: `{ "url", "filename", "content_type", "size", "row_count", "expires_at" }` — `url` bertanda tangan ≤ 5 menit (KONV §8); setiap `GET /v1/jobs/{id}` menandatangani ulang selama berkas masih disimpan (24 jam, lalu `status=expired`) |
| `error` | `{ code, message }` \| null | hanya `failed`; pesan siap tampil |

Aturan: pekerjaan **milik pembuatnya** (pengguna lain, termasuk pemegang `*`, → `404`). Klien melakukan polling tiap 2 detik (header `Retry-After` pada respons `202`/`running` menyarankan jeda). Pekerjaan `running` > 15 menit → `failed` (`internal`).

### 5.3 `Selection` (aksi massal & ekspor terpilih)

| Field | Tipe | Keterangan |
|---|---|---|
| `ids` | UUID[] | 1–500; **atau** |
| `filter` | object | seluruh hasil saringan daftar sumber (nama & arti parameter sama dengan query endpoint daftarnya, mis. `GET /v1/livestock`) — "Pilih semua hasil filter" |
| `expected_count` | integer | wajib bila `filter`; server menghitung ulang, tidak sama → `422 selection_changed` (`Jumlah ternak berubah sejak dipilih. Muat ulang lalu pilih lagi.` ⚠). Batas 500 butir per permintaan (`422 out_of_range`, `Maksimal 500 ternak per aksi.` ⚠) |

Tepat satu dari `ids` / `filter` (`Pilih ternak terlebih dahulu.` ⚠, `required`; keduanya → `not_allowed`).

### 5.4 `Role`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `code` | string | `snake_case`, dibuat server dari nama bila kosong; tidak berubah (dipakai `role_code`, `01` §3.1) |
| `name` | string | 1–60 |
| `description` | string \| null | ≤ 200 |
| `is_system` | boolean | role bawaan (badge `bawaan`): `super_admin` tidak dapat diubah/dihapus; role bawaan lain boleh diatur, tidak boleh dihapus |
| `home_variant` | `home_variant` | pilihan beranda mobile ⚠ (`01` §5.10: "server memilih `variant` dari konfigurasi peran") |
| `can_manage_on_web` | boolean | sumber `FarmAccess.can_manage_on_web` (`01` §4.4) |
| `user_count` | integer | |
| `permission_count` | integer | |
| `permissions` | string[] | **hanya detail** — pola `domain.action`, `domain.*`, `*` |
| `version` | integer | hanya detail |
| `allowed_actions` | string[] | `edit`, `delete` (`delete` hanya bila `is_system=false` dan `user_count=0`) |

### 5.5 `User`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `name`, `email` | string | |
| `phone` | string \| null | |
| `language` | enum `id` \| `en` | |
| `status` | `user_status` | |
| `is_active` | boolean | `false` ⇔ `status=inactive` |
| `last_login_at` | datetime \| null | |
| `memberships` | `[{ "farm": Ref, "role": { "id","code","name" } }]` | hanya farm yang boleh dikelola pemanggil |
| `employee` | `Ref` \| null | Data ABK terhubung |
| `invitation` | `{ "sent_at", "expires_at" }` \| null | hanya `status=invited` |
| `email_verified_at` | datetime \| null | saat pemilik membuktikan email ini miliknya; kosong lagi bila email diubah |
| `must_change_password` | boolean | password dibuat/direset admin dan belum diganti pemiliknya |
| `version` | integer | hanya detail |
| `allowed_actions` | string[] | `edit`, `reset_password`, `resend_invitation` (hanya `invited`), `require_password_change` (sakelar login pertama berlaku, akun aktif lain yang belum ditandai) |

### 5.6 `AuditLog`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `occurred_at` | datetime | |
| `actor` | `{ id, name }` \| null | `null` = sistem |
| `action` | `audit_action` | |
| `module` | string | kunci domain (`sales`, `finance`, `livestock`, `master`, `period`, `settings`, `user`, `role`, …) |
| `record_type` | string | mis. `invoice`, `expense`, `pen` |
| `record_id` | UUID \| null | |
| `record_label` | string \| null | nomor / nama saat kejadian (`INV-2026-11-0009`) |
| `changes_preview` | `Change[]` | **daftar**: maks. 4 field (nilai lama dicoret merah → baru hijau di web) |
| `changes` | `Change[]` | **detail**: seluruh field |
| `reason` | string \| null | alasan yang diketik pengguna (void, buka periode, …) |
| `ip` | string \| null | |
| `user_agent` | string \| null | hanya detail |
| `request_id` | string | KONV §3 |

`Change` = `{ "field": "due_date", "label": "Jatuh Tempo", "old": "2026-11-10", "new": "2026-11-17", "is_redacted": false }`. Aturan visibilitas: field uang 💰 hanya bila `finance.view` — tanpa izin, `old` dan `new` **dihilangkan** dan `is_redacted=true` (label tetap); nilai rahasia (kata sandi, token, `secret`) **tidak pernah dicatat** (dicatat `"***"`); `label` dikirim server menurut `Accept-Language`.

### 5.7 `Dataset` (katalog master data, §6.2.1) dan `DatasetField`

| Field (`Dataset`) | Tipe | Keterangan |
|---|---|---|
| `key` | `dataset_key` | segmen path |
| `group` | `dataset_group` | |
| `label` | string | `Kandang`, `Jenis Hewan & Harga`, … (menurut `Accept-Language`) |
| `count` | integer | jumlah baris (termasuk nonaktif) |
| `scope` | `farm` \| `organization` | `farms` berlingkup organisasi (sisanya farm di `X-Farm-Id`) |
| `can_create`, `can_delete` | boolean | `false` untuk `shifts`, `kpi-definitions` (kunci tetap) dan kategori sistem |
| `write_permission` | string | izin tambahan penulisan (`farm.admin` untuk `farms`, selain itu `master.manage`) |
| `fields` | `DatasetField[]` | **skema field** (selain bidang umum) |
| `filters` | `string[]` | parameter saring tambahan di daftar (mis. `pen_id`) |

| Field (`DatasetField`) | Tipe | Keterangan |
|---|---|---|
| `key` | string | nama field di JSON |
| `label` | string | label form |
| `type` | `field_type` | |
| `required` | boolean | |
| `read_only` | boolean | dihitung server |
| `max_length`, `min`, `max` | integer \| null | batas bila relevan |
| `enum` | string[] \| null | nilai sah bila `type=enum` |
| `ref` | `dataset_key` \| null | dataset rujukan bila `type=ref` |
| `is_money` | boolean | 💰 |

## 6. Endpoint

Parameter daftar umum (`limit`, `cursor`, `q`, `period`, `from`, `to`, `status`, `sort`) mengikuti KONV §5. Galat umum KONV §6 (`401`, `403 forbidden`, `404`, `422 validation_failed`, `429`) tidak diulang; di bawah hanya galat khusus. Semua endpoint berlingkup farm (`X-Farm-Id` wajib) kecuali `auth/*`.

---

### 6.1 Pengaturan (Web §12.1, §12.6–§12.10)

Setiap kelompok pengaturan adalah **singleton per farm** dengan `version`. `PATCH` mengirim `version` + field yang berubah (field tak dikenal → `400`); respons `200` + objek lengkap dengan `version` baru. Nilai berlaku untuk permintaan berikutnya (cache server ≤ 60 detik). Setiap perubahan dicatat di Audit Trail (`module=settings`).

#### 6.1.1 `GET /v1/settings/general` · `PATCH /v1/settings/general` — `settings.GetGeneral` / `settings.UpdateGeneral`

`GeneralSettings`:

| Field | Tipe | Wajib (PATCH) | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `version` | integer | ya | cocok | `409 stale_version` |
| `company.name` | string | — | 1–120 | `Nama perusahaan wajib diisi.` |
| `company.tagline` | string \| null | — | ≤ 200 | `Tagline terlalu panjang.` |
| `company.address` | string \| null | — | ≤ 300 | `Alamat terlalu panjang.` |
| `company.phone` | string \| null | — | digit, `+`, `-`, spasi; ≤ 30 | `Nomor telepon tidak valid.` |
| `company.email` | string \| null | — | format email | `Format email tidak valid.` |
| `company.payment_info` | string \| null | — | ≤ 500 (Info Rekening Pembayaran, teks bebas) | `Info rekening terlalu panjang.` |
| `company.logo_upload_id` | UUID \| null | — | unggahan `purpose=company_logo` (PNG/JPEG/WebP ≤ 2 MB ⚠); `null` = `Hapus logo` | `Logo tidak ditemukan. Unggah ulang logo.` |
| `operations.animal_id_prefix` | string | — | 2–12, `[A-Z0-9-]` (huruf besar otomatis); hanya memengaruhi `code` ternak **baru** | `Awalan Animal ID tidak valid.` |
| `operations.weight_change_threshold_percent` | number | — | 1–100; ambang `is_unusual` (`02` §5.13, bawaan 30) | `Batas perubahan bobot harus 1–100 %.` |
| `operations.max_weight_g` | integer | — | 1.000–1.000.000 gram; batas `out_of_range` bobot (bawaan 250.000) | `Bobot maksimum harus 1–1.000 kg.` |
| `operations.pen_utilization_warning_percent` | integer | — | 1–100; ambang banner Data Kandang dan `pen_almost_full` | `Batas utilisasi harus 1–100 %.` |
| `operations.default_block_capacity` | integer | — | 1–1.000; bawaan form Blok baru | `Kapasitas blok harus 1–1.000.` |
| `operations.enforce_block_capacity` | boolean | — | `true` = penempatan di atas kapasitas ditolak (`Blok {kode} sudah penuh. Pilih blok lain.`, `02`) | — |
| `operations.near_expiry_days` | integer | — | 1–365; ambang `near_expiry` produk (`04`, bawaan 7) | `Hari hampir kedaluwarsa harus 1–365.` |
| `operations.slaughter_ready_weight_g` ⚠ | integer \| null | — | ambang `Siap Potong` Dashboard (§6.7); `null` = hitungan disembunyikan | `Bobot siap potong tidak valid.` |
| `operations.require_task_proof` ⚠ | boolean | — | `true` = `complete` tugas wajib berfoto (`06` §6 no. 11) | — |
| `operations.mortality_default_price_per_kg_amount` 💰 ⚠ | integer \| null | — | ≥ 0; `null` = pakai bawaan modul (Rp 90.000/kg, `02` §4.9); **hanya boleh diisi/dilihat** oleh pemilik `finance.view`/`settings.manage` (tanpa izin → `422` `not_allowed` saat PATCH; field dihilangkan — bukan `null` — saat GET) | `Harga per kg tidak dapat diisi oleh akun ini.` · `Harga per kg tidak valid.` |
| `updated_at` | datetime | respons | | |

`company.logo` pada respons = `{ "url": "…signed…", "content_type", "size" } | null` (URL ≤ 5 menit). Field *Pajak Default Invoice* dan *Catatan Kaki Invoice* yang ikut muncul di tab Umum pada `DESIGN.md` **dimiliki** `document-templates` (§6.1.3, ⚠ WA-4) agar tidak ada dua sumber.

`operations.mortality_default_price_per_kg_amount` adalah **sumber** nilai bawaan `GET /v1/mortalities/defaults` (`02` §5.26, "Terisi dari pengaturan") dan `price_per_kg_amount` pada `POST /v1/mortalities` bila pengguna tidak mengirim harga sendiri (`02` §5.27). Mengubahnya **tidak** mengubah `loss_amount` kematian yang sudah tercatat (dibekukan saat dibuat, sama seperti WA-4).

Galat khusus: `409 stale_version` · `422 validation_failed`.

#### 6.1.2 `GET /v1/settings/numbering` · `PATCH /v1/settings/numbering` · `POST /v1/settings/numbering/preview` — `settings.GetNumbering` / `UpdateNumbering` / `PreviewNumbering`

`NumberingSettings`:

| Field | Tipe | Validasi | Keterangan / pesan galat ⚠ |
|---|---|---|---|
| `version` | integer | wajib di PATCH | |
| `style` | `numbering_style` | `simple` \| `formal` | `Gaya penomoran tidak dikenal.` |
| `formal_fixed_code` | string \| null | wajib bila `style=formal`; ≤ 30; `[A-Z0-9/]` | bagian tetap gaya formal (`SI/AFB`); `Kode tetap wajib diisi untuk gaya formal.` |
| `prefixes` | objek `{ sales_order, weigh_note, invoice, receipt, delivery_note }` | tiap nilai 1–10 karakter `[A-Z0-9]`, **berbeda satu sama lain** | `Awalan wajib diisi.` · `Awalan tidak boleh sama dengan dokumen lain.` (`duplicate`, field `prefixes.invoice`) |
| `examples` | objek (hanya baca) | | contoh nomor **berikutnya** per dokumen |

Bawaan: `style=simple`, `prefixes = { sales_order: "SO", weigh_note: "NT", invoice: "INV", receipt: "KW", delivery_note: "SJ" }` (sama dengan nomor di `05`).

Rumus: `simple` → `{prefix}-{YYYY}-{MM}-{urut 4 digit}` (`INV-2026-10-0001`; urutan per farm, awalan, tahun, bulan — KONV §7). `formal` → `{prefix}-{urut 4 digit}/{formal_fixed_code}/{bulan romawi}/{YYYY}` (`IJ-0022/SI/AFB/X/2026`; urutan per farm, awalan, **tahun** ⚠ WA-5).

`POST /v1/settings/numbering/preview` (tanpa efek tulis, tanpa 🔁): body = `style`, `formal_fixed_code`, `prefixes` (nilai yang **sedang diketik**, belum disimpan) → `{ "data": { "examples": { "sales_order": "SO-2026-11-0013", "invoice": "INV-2026-11-0010", … } } }`. Dipanggil web per ketukan (debounce) agar `Contoh nomor berikutnya` tampil langsung. Validasi sama dengan PATCH, tanpa `version`.

Aturan:
- Perubahan **hanya** berlaku untuk nomor yang terbit sesudahnya; nomor lama tidak berubah (`Nomor yang sudah terbit tidak berubah.`).
- Nomor tak boleh bertabrakan dengan nomor yang sudah terbit: bila nomor berikutnya menurut konfigurasi baru sudah ada → `409 duplicate` (`fields[].field = prefixes.{dokumen}`, `Nomor berikutnya sudah pernah terbit. Ubah awalan.` ⚠).
- Nomor dokumen lain (`BAYAR-`, `KIRIM-`, `BIAYA-`, `MUTASI-`, `GAJI-`, …) **tidak** dapat dikonfigurasi.

#### 6.1.3 `GET /v1/settings/document-templates` · `PATCH /v1/settings/document-templates` — `settings.GetTemplates` / `settings.UpdateTemplates`

| Field | Tipe | Validasi | Pesan galat ⚠ |
|---|---|---|---|
| `version` | integer | wajib di PATCH | |
| `bank.name` | string \| null | ≤ 60 | `Nama bank terlalu panjang.` |
| `bank.account_number` | string \| null | digit, spasi, `-`; ≤ 40 | `Nomor rekening tidak valid.` |
| `bank.account_holder` | string \| null | ≤ 100 | `Nama pemilik rekening terlalu panjang.` |
| `signatory.name`, `signatory.title` | string \| null | ≤ 100 | |
| `default_tax_percent` | number | 0–100, 1 desimal | `Pajak harus 0–100 %.` |
| `invoice_footer` | string \| null | ≤ 500 | `Catatan kaki terlalu panjang.` |
| `receipt.instagram` | string \| null | ≤ 60 | |
| `receipt.admin_phone` | string \| null | seperti telepon | `Nomor telepon tidak valid.` |
| `receipt.note` | string \| null | ≤ 300 | |
| `receipt.receiver`, `receipt.approver` | `{ name, title, signature_upload_id }` | `name`/`title` ≤ 100; `signature_upload_id` = unggahan `purpose=signature` (PNG/JPEG/WebP ≤ 1 MB ⚠), `null` = hapus | `Tanda tangan tidak ditemukan. Unggah ulang.` |
| `chiller.rate_per_km_amount` 💰 | integer | ≥ 0 | `Tarif harus 0 atau lebih.` |
| `chiller.driver_overtime_rate_per_hour_amount` 💰 | integer | ≥ 0 | |
| `chiller.work_start_time`, `chiller.work_end_time` | `HH:MM` | mulai < selesai | `Jam kerja mulai harus sebelum jam selesai.` |

Respons memuat `receipt.receiver.signature` / `approver.signature` = `{ "url" (signed ≤ 5 menit) } | null`. Field 💰 (`chiller.*_amount`) dikirim bila `finance.view` **atau** `settings.manage` ⚠. Dipakai: dokumen PDF (kop, rekening, tanda tangan, catatan), pajak bawaan invoice (`05`), dan perhitungan lampiran chiller (§6.13.4). Perubahan **tidak** mengubah dokumen yang sudah terbit (PDF baru memakai nilai saat dibuat; PDF lama tidak dibuat ulang ⚠ WA-4).

#### 6.1.4 `GET /v1/settings/language` · `PATCH /v1/settings/language` — `settings.GetLanguage` / `settings.UpdateLanguage`

`{ "data": { "default_language": "id", "supported": ["id", "en"], "version": 2 } }`. PATCH: `version`, `default_language` (`id` \| `en`; `Bahasa tidak didukung.` ⚠). Bahasa bawaan dipakai untuk pesan bila `Accept-Language` tak ada dan untuk pengguna baru; **tidak** mengubah `Me.language` pengguna yang sudah ada (`01` `PATCH /v1/me`). Kotak `Bahasa saat ini` di web = `default_language`.

#### 6.1.5 `GET /v1/settings/system` — `settings.GetSystem`

Izin `system.view`. Hanya baca; tanpa rahasia, alamat host, kredensial, atau path server.

```json
{ "data": {
  "app": { "api_version": "1.9.0", "build": "2026.11.20-3f9a1c", "web_version": null },
  "runtime": { "environment": "production", "time_zone": "Asia/Jakarta", "server_time": "2026-11-25T09:00:00+07:00" },
  "database": { "engine": "PostgreSQL", "version": "16.3", "status": "ok" },
  "data": {
    "counts": [ { "key": "livestock", "label": "Ternak", "count": 421 }, { "key": "users", "label": "User", "count": 12 } ],
    "last_alert_at": "2026-11-25T06:40:00+07:00"
  },
  "maintenance_notes": [ "Backup basis data harian 02.00 WIB." ]
} }
```
Aturan: `web_version` selalu `null` (web mengisi versinya sendiri). `counts` = jumlah baris data utama (`livestock`, `users`, `employees`, `customers`, `sales_orders`, `invoices`, `expenses`, `audit_logs`) pada farm aktif. `last_alert_at` = notifikasi terakhir dibuat. `maintenance_notes` dari konfigurasi server (catatan backup/scheduler). Baris queue/cache/session Laravel lama **tidak ada padanannya**; tombol *Bersihkan Cache* tidak didesain (§1.3, `DESIGN.md` §12.10 `TODO(design)`).

#### 6.1.6 Token API — `apitoken.List` / `apitoken.Create` / `apitoken.Revoke`

`ApiToken`:

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `name` | string | nama perangkat/aplikasi |
| `prefix` | string | 13 karakter awal token (`afms_pat_ab12`) untuk dikenali; token penuh tidak dapat dibaca lagi |
| `user` | `PersonRef` | pemilik token |
| `created_at`, `last_used_at` | datetime | `last_used_at` `null` = belum pernah dipakai |
| `expires_on` | date \| null | |
| `farm` | `Ref` | farm tempat token dibuat |

- `GET /v1/api-tokens` — tabel *Token Aktif* (Nama · User · Dibuat · Terakhir Dipakai). Hanya token **aktif** (belum dicabut/kedaluwarsa), semua pemilik di farm aktif. Paging KONV §5; `sort` bawaan `-created_at`; `q` = nama.
- `POST /v1/api-tokens` 🔁 — body `name` (wajib, 3–60: `Nama token wajib diisi (minimal 3 karakter).` ⚠), `expires_on` (opsional; besok s.d. 365 hari ⚠). Respons `201`:
```json
{ "data": { "id": "0193…", "name": "Android Timbang", "prefix": "afms_pat_ab12", "user": { "id": "…", "name": "Ahmad Fauzi" },
  "created_at": "2026-11-25T09:00:00+07:00", "last_used_at": null, "expires_on": null, "farm": { "id": "…", "name": "Alfatihah Farm Boyolali" },
  "secret": "afms_pat_ab12…token-lengkap…" } }
```
  `secret` **hanya muncul di respons ini** (banner hijau di web). Pemutaran ulang `Idempotency-Key` yang sama mengembalikan `201` **tanpa** `secret` dan `warnings: [{ "code": "secret_already_shown", "message": "Token sudah pernah ditampilkan. Hapus token ini lalu buat ulang bila belum tersalin." }]` ⚠ (rahasia tidak disimpan di tabel idempotensi). Batas 20 token aktif per pengguna → `422 validation_failed` (`Batas 20 token aktif tercapai.` ⚠, field `name`).
- `DELETE /v1/api-tokens/{id}` → `204`; efek seketika; mencabut token milik siapa pun di farm aktif.

Aturan keamanan token API ⚠ (WA-7):
- Dikirim sebagai `Authorization: Bearer afms_pat_…`; **bertindak sebagai pemiliknya** dengan izin pemilik **saat permintaan** (bukan salinan izin saat dibuat), terikat ke farm tempat dibuat (`X-Farm-Id` lain → `403 farm_forbidden`).
- Tidak dapat memanggil `/v1/auth/*`, `/v1/me/password`, `/v1/api-tokens…`, `/v1/users…`, `/v1/roles…`, `/v1/permissions`, `/v1/settings/*` → `403 forbidden` (`Token API tidak dapat mengakses endpoint ini.`).
- Disimpan sebagai hash (SHA-256) di server; 120 permintaan/menit per token; menonaktifkan pemilik atau menghapus keanggotaan farmnya mencabut seluruh tokennya; pembuatan/pencabutan/penggunaan pertama dicatat di Audit Trail tanpa `secret`.

---

#### 6.1.7 `GET /v1/settings/backups` · `POST /v1/settings/backups` — `backup.List` / `backup.Create` · `PUT /v1/settings/backups/drive` — `backup.SetDrive`

Izin `system.backup`. Backup mencakup **seluruh sistem (semua farm)**, bukan hanya farm aktif: basis data dan berkas unggahan (foto/bukti). Karena itu tabelnya tidak ber-`farm_id`, dan isinya **tidak dapat diunduh** lewat API.

```json
{ "data": {
  "enabled": true, "drive_enabled": true, "drive_source": "app", "schedule_time": "02:00", "keep_days": 14,
  "is_running": false, "last_success_at": "2026-12-31T02:01:10+07:00",
  "items": [ { "id": "…", "trigger": "scheduled", "status": "succeeded", "requested_by": null,
    "created_at": "2026-12-31T02:00:05+07:00", "finished_at": "2026-12-31T02:01:10+07:00",
    "database_size": 482133, "photo_count": 214, "photo_size": 88210332, "new_photo_count": 6,
    "local_available": true, "drive_status": "sent", "message": null } ]
} }
```
- `trigger`: `scheduled` \| `manual`. `status`: `queued` \| `running` \| `succeeded` \| `partial` (tersimpan di server, tetapi gagal terkirim ke Drive) \| `failed`. `drive_status`: `sent` \| `failed` \| `off` (Drive belum dipasang) \| `null` (belum selesai).
- `items` = 30 terakhir, terbaru dulu. `requested_by` = `{ "id", "name" }` untuk `manual`. `photo_count`/`photo_size` = seluruh foto yang tersimpan di backup; `new_photo_count` = yang baru pada backup itu. `local_available` = salinan basis datanya masih ada di server (dihapus setelah `keep_days` hari). `message` = sebab gagal, aman ditampilkan. `last_success_at` = terakhir kali `succeeded`.
- Terjadwal sekali sehari mulai `schedule_time` WIB; bila server mati saat itu, dijalankan begitu hidup lagi pada hari yang sama. Foto di Drive hanya dikirim sekali (yang gagal terkirim ikut di backup berikutnya). Berkas di Drive tidak pernah dihapus oleh sistem.
- `POST` tanpa body → `202` satu item `queued`. Galat: `409 state_conflict` `Backup masih berjalan. Tunggu sampai selesai.` ⚠ · `422 out_of_range` `Backup belum diaktifkan di server.` ⚠ (saat `enabled=false`). Tercatat di audit (`backup.create`).
- `drive_source`: `server` (dari konfigurasi server; menang dan mengunci isian di web) \| `app` (diisi lewat `PUT`) \| `null`. Alamat dan kunci **tidak pernah** dikirim balik.
- `PUT …/drive` mengganti tujuan pengiriman backup. Body: `url`, `secret`, `current_password` (semua wajib). Tujuan baru menerima seluruh basis data, karena itu password pemanggil diminta (batas percobaan sama dengan ganti password: 5/menit → `429`), alamat dibatasi ke Google Apps Script, dan dicatat di audit (`backup.set_drive`, tanpa alamat/kunci). `secret` disimpan terenkripsi. Berlaku mulai backup berikutnya; `200` = isi `GET`.

| Field | Aturan | Pesan ⚠ |
|---|---|---|
| `url` | `https://script.google.com/macros/s/…/exec` (atau `/a/macros/{domain}/s/…/exec`) | `Alamat harus dari Google Apps Script dan berakhiran /exec.` |
| `secret` | 32–128 huruf/angka | `Kunci harus 32–128 huruf atau angka.` |
| `current_password` | password pemanggil | `Password saat ini wajib diisi.` · `Password saat ini salah.` |

`409 state_conflict` `Google Drive sudah diatur di server.` ⚠ bila `drive_source=server` · `422 out_of_range` bila `enabled=false`.

#### 6.1.8 `GET` · `PUT` · `PATCH /v1/settings/email` · `POST /v1/settings/email/test` — `email.Get` / `email.Update` / `email.UpdatePolicy` / `email.SendTest`

Izin `system.email`. Satu akun email pengirim untuk **seluruh sistem (semua farm)**: undangan, atur ulang kata sandi, kode verifikasi, dan pemberitahuan. Siapa pun yang menguasai server email dapat membaca tautan itu, karena itu `PUT` dan `PATCH` meminta password pemanggil (5 percobaan/menit → `429`) dan tercatat di audit tanpa nilai (`email.update`, `email.update_policy`).

```json
{ "data": {
  "configured": true, "active": true, "link_ready": true,
  "host": "smtp.example.com", "port": 465, "username": "sistem@example.com", "password_set": true,
  "sender_email": "sistem@example.com", "sender_name": "Alfatihah Farm",
  "tested_at": "2026-12-31T14:02:10+07:00", "last_sent_at": "2026-12-31T14:02:10+07:00",
  "last_error": null, "last_error_at": null,
  "require_first_login": false, "require_change_code": false, "first_login_pending": 3
} }
```
- `active` = tersimpan **dan** email percobaan pernah diterima server email dengan pengaturan sekarang. Selama `false`, undangan memakai tautan manual, lupa password tidak tersedia, dan kedua sakelar tidak berlaku, sehingga tidak ada akun yang terkunci karena email salah atur.
- `link_ready` = alamat web (`AFMS_WEB_URL`) sudah diatur di server. Bila `false`, tautan tidak dikirim lewat email.
- Password email disimpan terenkripsi dan **tidak pernah** dikirim balik. `last_error` adalah sebab yang aman ditampilkan.
- `first_login_pending` = jumlah akun aktif yang akan diminta verifikasi saat `require_first_login` menyala.

`PUT` (mengganti pengirim):

| Field | Aturan | Pesan ⚠ |
|---|---|---|
| `host` | nama server, bukan alamat IP; tujuan di jaringan internal ditolak saat mengirim | `Nama server email tidak valid.` |
| `port` | `465` (TLS) \| `587` \| `2525` (STARTTLS wajib) | `Port harus 465, 587, atau 2525.` |
| `username` | 1–254 | `Username wajib diisi.` |
| `password` | ≤ 256; boleh dikosongkan hanya bila `host`, `port`, dan `username` tidak berubah | `Password email wajib diisi.` |
| `sender_email` | format email | `Format email tidak valid.` |
| `sender_name` | 1–100 | `Nama pengirim wajib diisi.` |
| `current_password` | password akun pemanggil | sama dengan §6.1.7 |

Setiap `PUT` mengosongkan `tested_at`. Respons `200` = isi `GET`.

`PATCH` (sakelar): `require_first_login`, `require_change_code` (boolean, opsional), `current_password` (wajib). Menyalakan saat `active=false` → `409 state_conflict` `Kirim email percobaan sampai berhasil sebelum menyalakan ini.` ⚠.

`POST …/test`: body `to` (opsional; bawaan email pemanggil). Berhasil → `200` = isi `GET` dengan `tested_at` baru (server email **menerima** pesan; kotak masuk tetap perlu diperiksa). Gagal → `422 email_failed` dengan sebab. Belum tersimpan → `409 state_conflict` `Simpan pengaturan email dulu.` ⚠. Paling banyak 5 percobaan/menit → `429`.

Pemberitahuan dan tautan lupa password diantrekan bersama transaksinya, lalu dikirim di latar belakang dan dicoba ulang (paling banyak 5 kali, selama isinya masih berlaku). Undangan dan kode dikirim langsung supaya kegagalannya segera terlihat.

### 6.2 Master Data generik (Web §12.2)

**Keputusan desain:** satu kelompok endpoint `/v1/master-data/{dataset}` untuk **24 set data referensi**, bukan 24 × 5 endpoint terpisah. Alasan: `DESIGN.md` §12.2 menyatakan "satu pola untuk semua" (daftar bertabel dengan Cari/Semua status/Export, form satu seksi, Ubah/Hapus, kode boleh kosong = otomatis). Ketegasan tipe dijaga oleh **katalog** (`GET /v1/master-data`): tiap dataset punya daftar field bertipe (`field_type`, wajib, batas, enum, rujukan) yang divalidasi server; field tak dikenal → `400 bad_request`; tipe/batas salah → `422 validation_failed` dengan `fields[]` baku. Tabel skema tiap dataset ada di §6.2.1 dan identik dengan isi katalog. Data dengan aturan bisnis khusus **tetap punya endpoint sendiri** (`stock-items` `03`, customer `05`, mitra `06`/§6.14, ABK `06`) dan **tidak** ada di katalog ini.

#### 6.2.1 `GET /v1/master-data` — `masterdata.ListDatasets`

Izin `master.view`. Tanpa paging. Respons `{ "data": Dataset[] }` urut grup lalu urutan `DESIGN.md` §12.2; mendukung `ETag`/`304` (skema berubah hanya bersama rilis). Dataset yang tak boleh dibaca pengguna (mis. `farms` tanpa keanggotaan) tidak dikirim.

```json
{ "data": [ { "key": "blocks", "group": "location", "label": "Blok Kandang", "count": 24, "scope": "farm",
  "can_create": true, "can_delete": true, "write_permission": "master.manage", "filters": ["pen_id"],
  "fields": [ { "key": "pen_id", "label": "Kandang", "type": "ref", "required": true, "read_only": false, "ref": "pens",
                "max_length": null, "min": null, "max": null, "enum": null, "is_money": false } ] } ] }
```

**Bidang umum** (semua dataset; tidak diulang di katalog):

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `code` | string \| null | ≤ 20, `[A-Z0-9-]`; **kosong saat buat = kode otomatis** (`{AWALAN}-{nnn}`); unik per (farm, dataset) → `409 duplicate` (`Kode sudah dipakai.` ⚠) |
| `name` | string | 1–100, wajib (`Nama wajib diisi.`), unik per (farm, dataset) tanpa peka huruf (`Nama sudah dipakai.` ⚠, `409 duplicate`); `blocks` unik per kandang, `storage-locations` per gudang |
| `is_active` | boolean | bawaan `true`; filter `Semua status` |
| `usage_count` | integer | jumlah data lain yang merujuk (hanya baca) |
| `created_at`, `updated_at` | datetime | |
| `version` | integer | hanya detail dan respons tulis |
| `allowed_actions` | string[] | `edit`, `delete` (`delete` hanya `can_delete` dan `usage_count = 0` dan bukan sistem) |

**Field khusus per dataset.** Notasi: `nama:tipe` · `!` wajib · `(≤n)` panjang maks · `→x` rujukan ke dataset/lookup `x` · `[a\|b]` enum · `🔒` hanya baca · `💰` uang (dikirim bila `finance.view` **atau** `master.manage` ⚠ WA-8).

| Dataset | Grup | Field khusus | Filter tambahan | Aturan |
|---|---|---|---|---|
| `farms` | `location` | `short_name:string!(≤20)` · `location:string(≤120)` · `address:text(≤300)` · `phone:string(≤30)` | — | `scope=organization`; izin tulis `farm.admin`; **tidak dapat dihapus** (nonaktifkan); pembuat otomatis menjadi anggota farm baru dengan role yang sama seperti di farm aktif (`X-Farm-Id`) — pengguna lain ditautkan lewat §6.3.1 |
| `pens` | `location` | `type_label:string(≤30)` ⚠ · `capacity:integer🔒` (jumlah kapasitas blok) · `block_count:integer🔒` | — | kode bawaan `K{n}`; nonaktifkan/hapus saat ada ternak aktif → `409 in_use` |
| `blocks` | `location` | `pen_id:→pens!` · `capacity:integer!(1–1000)` · `is_quarantine:boolean` · `line_no:integer!(≥1)` · `row_no:integer!(≥1)` · `side:[left\|right]!` · `code:string🔒` (`K2-A1`) | `pen_id` | `code` = `K{no. kandang}-{name}`; `capacity` < populasi saat ini → `422 validation_failed` (`Kapasitas tidak boleh di bawah jumlah ternak saat ini ({n}).` ⚠); `is_quarantine` tak dapat diubah bila ada ternak |
| `shifts` | `operations` | `shift_key:[morning\|afternoon\|night]🔒` · `start_time:time!` · `end_time:time!` | — | `can_create=false`, `can_delete=false` (kunci enum `shift` dipakai Tim Kandang); hanya nama dan jam yang dapat diubah |
| `task-categories` ⚠ | `operations` | — | — | sumber lookup `task-categories` (`06`) |
| `task-templates` | `operations` | `category_id:→task-categories!` · `description:text(≤500)` | `category_id` | `name` = JOBDESK (≤ 150 untuk dataset ini) |
| `stock-categories` | `operations` | `kind:[feed\|medicine\|vitamin\|supplement\|other]!` | `kind` | `kind` tak dapat diubah bila ada item stok |
| `kpi-definitions` | `operations` | `kpi_key:[task_completion\|punctuality\|shift_attendance]🔒` · `weight:integer!(0–100)` | — | `can_create=false`, `can_delete=false`; jumlah `weight` KPI aktif ≠ 100 → **peringatan** `kpi_weight_sum` (`Total bobot KPI aktif {n}; harus 100 agar skor dihitung tepat.`), bukan galat ⚠ WA-9 |
| `diseases` | `health` | `notes:text(≤500)` | — | label `Master Penyakit`; sumber lookup `health-complaints` (`02` §5.30) — hanya butir aktif |
| `treatment-types` | `health` | `sort_order:integer` · `notes:text(≤500)` | — | label `Jenis Kegiatan Kesehatan`; urutan di pilihan AFMS-110 = `sort_order` lalu nama; tabel `treatment_types` (wajib di tiap catatan kesehatan, `02` AFMS-110); sumber lookup `treatment-types`; kode bawaan `KKS-{nnn}`; tak dapat dihapus bila dipakai catatan kesehatan (nonaktifkan) |
| `mortality-causes` | `health` | `notes:text(≤500)` | — | label `Penyebab Kematian`; sumber lookup `mortality-causes` (`02` §5.30); kode bawaan `PKM-{nnn}`. **Saran, bukan rujukan:** catatan kematian tetap menyimpan `cause` sebagai teks, sehingga mengubah/menghapus butir master tidak mengubah catatan lama; `usage_count` = jumlah catatan kematian dengan penyebab bernama sama (tanpa peka huruf) |
| `medicines` | `health` | `unit:string(≤20)` · `stock_item_id:→stock-items` · `notes:text(≤500)` | — | `stock_item_id` merujuk item stok `03` (opsional) |
| `vaccines` | `health` | `stock_item_id:→stock-items` · `notes:text(≤500)` | — | |
| `breeds` | `livestock` | `notes:text(≤500)` | — | |
| `weight-grades` | `livestock` | `min_weight_g:gram!(≥0)` · `max_weight_g:gram` (`null` = tanpa batas atas; > `min`) · `sort_order:integer` | — | rentang tak boleh tumpang tindih → `422 validation_failed` (`Rentang bobot bertumpuk dengan grade {nama}.` ⚠) |
| `animal-types` | `livestock` | `default_price_basis:[per_kg\|per_head]!` · `default_price_amount:money💰!(≥0)` | — | harga bawaan = sumber `price_source=default` di Sales Order (`05`) |
| `suppliers` | `relations` | `contact_name:string(≤100)` · `phone:string(≤30)` · `address:text(≤300)` · `notes:text(≤500)` | — | |
| `products` | `product_warehouse` | `unit:[kg\|pcs]!` · `shelf_life_days:integer(0–3650)` · `default_price_amount:money💰(≥0)` | — | `kg` = stok berbobot, `pcs` = satuan (`item_type` di `05`); `shelf_life_days` dipakai server menghitung tanggal kedaluwarsa (`04`) |
| `sales-services` | `product_warehouse` | `kind:[aqiqah\|fertilizer]!` · `unit:string!(≤20)` · `default_price_amount:money💰!(≥1)` | `kind` | label `Jasa Aqiqah & Pupuk`; sumber `GET /v1/services/catalog` (`05` §5.2), hanya butir aktif; `unit` teks bebas (mis. `ekor`, `karung`, `plastik PE`) dan juga penyebut harga; kode bawaan `JSA-{nnn}`. Perubahan nama/satuan/harga **tidak** mengubah sales order dan invoice yang sudah tersimpan (dicuplik di barisnya). `kind` tak dapat diubah bila sudah dipakai baris sales order → `409 in_use` (`Jenis tidak dapat diubah karena jasa sudah dipakai di {n} baris sales order.` ⚠). Dinonaktifkan → hilang dari pilihan; draft yang masih memakainya ditolak saat itemnya disimpan ulang, diajukan, atau di-submit (`Jasa tidak ditemukan.`) sampai barisnya diganti; order yang sudah **diajukan** sebelum jasanya dinonaktifkan tetap dapat di-submit dengan nama, satuan, dan harga tersimpan karena barisnya tidak dapat diganti lagi. Tanpa lookup: pemilih jasa memakai `GET /v1/services/catalog` |
| `warehouses` | `product_warehouse` | `type:[cold_storage\|chiller\|freezer]!` · `capacity_weight_g:gram!(>0)` · `location_note:string(≤200)` | `type` | kapasitas < stok saat ini → `422` |
| `storage-locations` | `product_warehouse` | `warehouse_id:→warehouses!` · `zone:string!(≤20)` · `rack:string!(≤20)` · `bin:string(≤20)` · `capacity_weight_g:gram` · `code:string🔒` (`{zone}-{rack}-{bin}`) | `warehouse_id` | unik per gudang (`zone`+`rack`+`bin`) |
| `expense-categories` | `finance` | `group:[purchase\|feed\|medical\|slaughter\|transport\|labor\|operational\|other]!` · `is_system:boolean🔒` | `group` | `is_system=true` (mis. `Gaji ABK / Karyawan`, kategori posting otomatis): tak dapat dihapus, `group` tak dapat diubah → `409 system_protected` |
| `revenue-categories` | `finance` | `is_system:boolean🔒` | — | seperti di atas |
| `positions` ⚠ | `operations` | — | — | sumber lookup `positions` (Jabatan ABK, `06`) |

Dataset dikeluarkan dari katalog karena sudah ada: `stock-items` (`03`). "Diatur di Menu Lain" pada `DESIGN.md` §12.2 (Customer, Mitra, Stok & Persediaan) juga **bukan** dataset di sini.

Lookup untuk dataset baru dilayani `GET /v1/lookups/{name}` (`01` §5, `lookup.List`) dengan `name` = kunci dataset dan hanya butir `is_active=true` (kecuali `include_inactive=true`); izin lookup mengikuti modul pemakainya (mis. `breeds` → `livestock.view`).

#### 6.2.2 `GET /v1/master-data/{dataset}` — `masterdata.List`

| Query | Tipe | Keterangan |
|---|---|---|
| `q` | string | cocok pada `code`, `name` (awalan/mengandung, tak peka huruf) |
| `is_active` | boolean | bawaan: semua (`Semua status`) |
| `sort` | string | `name` (bawaan) · `code` · `-updated_at` |
| *filter tambahan* | | per dataset (kolom *Filter tambahan*): salah → `400 bad_request` |
| `limit`, `cursor` | | KONV §5 |

Respons: `data` = `DatasetRecord[]` — objek **datar**: bidang umum + field khusus dataset itu (nama field persis katalog); relasi `ref` dikirim sebagai `{field}_id` **dan** `{field}` (`Ref`), mis. `pen_id` + `pen`. `summary` = `{ "active_count", "inactive_count" }` seluruh dataset (tak ikut `q`/saringan). `page.total` ikut saringan.

```json
{ "data": [ { "id": "0193…", "code": "K2-A1", "name": "A1", "is_active": true, "usage_count": 24,
  "pen_id": "0193…", "pen": { "id": "0193…", "name": "Kandang 2" }, "capacity": 30, "is_quarantine": false,
  "line_no": 1, "row_no": 1, "side": "left", "created_at": "…", "updated_at": "…", "allowed_actions": ["edit"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 1 }, "summary": { "active_count": 24, "inactive_count": 0 } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | `{dataset}` bukan kunci katalog, atau dataset tak boleh dibaca pemanggil |

#### 6.2.3 `POST /v1/master-data/{dataset}` 🔁 · `GET …/{id}` · `PATCH …/{id}` · `DELETE …/{id}`

- `POST` — body = bidang umum (`code`, `name`, `is_active`) + field khusus **bertipe katalog**; hanya field `read_only=false`. Respons `201` + `DatasetRecord` (detail, dengan `version`).
- `GET` — `200` + `DatasetRecord` detail (untuk form Ubah).
- `PATCH` — `version` wajib + field berubah; `200` + `DatasetRecord`. Dapat memuat `warnings[]` (mis. `kpi_weight_sum`).
- `DELETE` — `204`; `?version=` opsional.

Pesan validasi baku ⚠ (`{label}` = `DatasetField.label`): `{label} wajib diisi.` (`required`) · `{label} maksimal {n} karakter.` (`too_long`) · `{label} tidak valid.` (`invalid`) · `{label} tidak ditemukan.` (`not_found`, rujukan) · `{label} di luar batas ({min}–{max}).` (`out_of_range`). Keunikan: `409 duplicate` (`Kode sudah dipakai.` / `Nama sudah dipakai.`, `fields[].field` = `code`/`name`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 404 | `not_found` | dataset/baris tak ada |
| 409 | `duplicate` | `code`/`name` kembar |
| 409 | `stale_version` | `PATCH` dengan `version` lama |
| 409 | `system_protected` | `POST` pada dataset `can_create=false` (`Data ini tidak dapat ditambah.`), `DELETE`/ubah data bawaan (`Data bawaan sistem tidak dapat diubah atau dihapus.` ⚠) |
| 409 | `in_use` | `DELETE` bila `usage_count > 0` (`Data dipakai oleh {n} data lain. Nonaktifkan saja, jangan dihapus.`) atau nonaktifkan `pens` yang masih berisi ternak |
| 403 | `forbidden` | tanpa `master.manage`, atau dataset `farms` tanpa `farm.admin` |
| 422 | `validation_failed` | tipe/batas salah (semua galat dikembalikan sekaligus) |

Aturan: nonaktifkan = `PATCH is_active=false`; butir nonaktif tidak muncul di lookup/pemilih form baru tetapi tetap tampil di data lama. Mengubah `name`/`code` memengaruhi tampilan data yang merujuk (referensi), **tidak** cuplikan yang disimpan dokumen terbit (mis. judul baris SO). Semua perubahan dicatat di Audit Trail (`module=master`, `record_type={dataset}`). Menulis `farms` berlingkup organisasi: `X-Farm-Id` tetap wajib (farm tempat pengguna memegang `farm.admin`).

---

### 6.3 User & akun (Web §12.3, AFMS-ABK-Form)

#### 6.3.1 User — `user.List` / `user.Create` / `user.Get` / `user.Update`

`GET /v1/users` — izin `user.view`. User yang punya keanggotaan di farm `X-Farm-Id`.

| Query | Tipe | Keterangan |
|---|---|---|
| `q` | string | nama, email |
| `role_id` | UUID | |
| `status` | `user_status` | boleh koma |
| `sort` | string | `name` (bawaan) · `-last_login_at` |

`summary`: `active_count`, `invited_count`, `inactive_count` (seluruh farm, tak ikut saringan). Butir = `User` (§5.5) tanpa `version`.

`POST /v1/users` 🔁 — izin `user.manage`.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `name` | string | ya | 1–100 | `Nama wajib diisi.` |
| `email` | string | ya | di-trim, huruf kecil, format email, ≤ 254; unik se-organisasi | `Email wajib diisi.` · `Format email tidak valid.` · `409 duplicate`: `Email sudah terdaftar.` |
| `phone` | string \| null | tidak | 8–15 digit | `Nomor telepon tidak valid.` |
| `language` | `id` \| `en` | tidak | bawaan = bahasa default (§6.1.4) | |
| `memberships` | `[{ farm_id, role_id }]` | ya | ≥ 1; farm harus yang boleh dikelola pemanggil (`user.manage` di farm itu); `role_id` ada | `Pilih minimal satu farm dan role.` · `Anda tidak dapat memberi role dengan hak akses di atas hak akses Anda.` (`not_allowed`, field `memberships.0.role_id`) |
| `employee_id` | UUID \| null | tidak | Data ABK yang belum terhubung (`employees.user_id` kosong) | `409 duplicate`: `ABK sudah terhubung ke akun lain.` |
| `is_active` | boolean | tidak | bawaan `true` | |
| `password` | string | tidak | 8–128; **atau** `send_invitation = true` | `Password minimal 8 karakter.` |
| `send_invitation` | boolean | tidak | bawaan `true` bila `password` kosong; tepat satu dari (`password`, `send_invitation=true`) | `Isi password atau kirim undangan.` (`required`) |

Respons `201`: `{ "data": User, "invitation": { "expires_at", "delivery": "email" | "manual", "setup_url": "…" } | null }`; `setup_url` **hanya** bila `delivery=manual` (email belum aktif, §6.1.8, atau gagal terkirim) dan hanya sekali. `delivery_failed=true` ⇔ email aktif tetapi pengirimannya gagal. Password yang diisi admin adalah password sementara (`must_change_password=true`). `status=invited` bila tanpa `password`, selain itu `active`.

`GET /v1/users/{id}` → `User` detail (`version`). `PATCH /v1/users/{id}` — `version` + `name`, `email`, `phone`, `language`, `is_active`, `memberships` (**ganti seluruhnya**), `employee_id`; respons `200` + `User`. Aturan:
- `email` boleh diubah admin (`01`: *Email hanya bisa diubah oleh admin*); email baru dipakai login berikutnya; sesi aktif tetap. `email_verified_at` dikosongkan, dan tautan yang sudah terkirim lewat email ke alamat lama **dicabut** (akun `invited` perlu dikirimi undangan lagi; tautan manual tetap berlaku).
- `is_active=false` → mencabut **semua sesi dan token API** user; login berikutnya mendapat `Akun Anda nonaktif…` (`01` §5.1).
- Penjagaan: tidak boleh menonaktifkan/mencabut role `super_admin` dari **super admin terakhir** farm (`409 state_conflict`, `Tidak dapat menonaktifkan super admin terakhir.` ⚠); tidak boleh mencabut hak `user.manage` dari **diri sendiri** (`409 state_conflict`, `Anda tidak dapat mencabut hak akses kelola user dari diri sendiri.` ⚠).
- Menghapus keanggotaan farm tertentu: tidak dengan `DELETE` — kirim `memberships` tanpa farm itu.
- Perubahan `memberships` berlaku pada permintaan berikutnya user (izin dihitung per permintaan).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `duplicate` | email kembar / ABK sudah terhubung |
| 409 | `stale_version` | `version` lama |
| 409 | `state_conflict` | penjagaan super admin terakhir / diri sendiri |
| 422 | `validation_failed` | tabel di atas |

#### 6.3.2 Atur kata sandi & undangan — `user.ResetPassword`, `user.ResendInvitation`, `employee.Invite`, `identity.ValidateInvitation`, `identity.AcceptInvitation`

**Alur** (AFMS-ABK-Form: *Dibuat di website. ABK menerima undangan untuk mengatur kata sandi.*): admin membuat/menautkan akun → server mengirim **undangan** berisi tautan sekali pakai → penerima membuka halaman web *Atur Kata Sandi* → `validate-invitation` → `accept-invitation` → akun `active`, lalu login biasa.

`POST /v1/employees/{id}/invitation` 🔁 — izin `user.manage` **dan** `employee.manage`. Membuat akun login untuk Data ABK dan mengundangnya.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `email` | string | ya | format email; unik se-organisasi | `Email wajib diisi.` · `Format email tidak valid.` · `409 duplicate`: `Email sudah terdaftar.` |
| `role_id` | UUID \| null | tidak | `null` = role bawaan ABK (`abk`); batas eskalasi sama seperti §6.3.1 | `Role tidak ditemukan.` |

Respons `201`: `{ "data": User, "invitation": { "expires_at", "delivery", "setup_url"? } }`. Efek (satu transaksi): membuat `User` `status=invited`, keanggotaan farm `X-Farm-Id` dengan role itu, `employees.user_id` terisi (`has_login_account=true`), undangan terkirim. ABK sudah punya akun → `409 state_conflict` (`ABK sudah punya akun login.`). ABK nonaktif → `409 state_conflict` (`ABK nonaktif tidak dapat diberi akun.` ⚠).

`POST /v1/users/{id}/invitation` 🔁 — izin `user.manage`. Mengirim ulang undangan; token lama **dicabut**; hanya `status=invited` (lainnya `409 state_conflict`: `Undangan hanya untuk akun berstatus Diundang.`). Respons `200` `{ "data": { "invitation": {…} } }`.

`POST /v1/users/{id}/reset-password` 🔁 — izin `user.manage` (seksi Password di form Ubah).

| Field | Tipe | Wajib | Validasi |
|---|---|---|---|
| `mode` | `send_invitation` \| `set_password` \| `require_change` | ya | |
| `password` | string | bila `set_password` | 8–128 (`Password minimal 8 karakter.`) |

`send_invitation` → email berisi tautan atur ulang (berlaku 7 hari ⚠); kata sandi lama tetap berlaku sampai dipakai. `set_password` → admin menentukan kata sandi (disampaikan lewat jalur aman; **disarankan** `send_invitation`). Password yang ditentukan admin untuk akun lain menjadi password sementara (`must_change_password=true`). `require_change` → password tetap, tetapi pemiliknya harus verifikasi email dan menggantinya saat login berikutnya; hanya bila `require_first_login` berlaku (`409 state_conflict` `Nyalakan dulu verifikasi login pertama di Pengaturan → Email.` ⚠), untuk akun `active` selain diri sendiri. Semuanya **mencabut semua sesi** user (kecuali sesi pemanggil bila mengubah dirinya). Respons `204`; bila `mode=send_invitation` dan `delivery=manual` → `200` + `{ "data": { "invitation": { "delivery": "manual", "setup_url": "…", "expires_at": "…" } } }` ⚠. Tidak boleh pada akun `inactive` (`409 state_conflict`).

`POST /v1/auth/validate-invitation` (publik) — body `{ "token": string }` → `200` `{ "data": { "name": "Budi Santoso", "email_masked": "b***@example.com", "expires_at": "…" } }`. Tidak memuat peran/farm/izin. Dibatasi 10 percobaan/menit per IP (`429`). Token tak sah → `422 invitation_invalid`.

`POST /v1/auth/accept-invitation` (publik) — body:

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `token` | string | ya | belum dipakai, belum kedaluwarsa (7 hari ⚠; tautan lupa password 30 menit) | `422 invitation_invalid`: `Undangan tidak valid atau sudah kedaluwarsa. Hubungi admin farm.` |
| `new_password` | string | ya | 8–128 | `Password minimal 8 karakter.` |

Respons `204`; **tidak** membuat sesi (pengguna login lewat `POST /v1/auth/login`). Efek: kata sandi diset, `status=active`, `must_change_password=false`, `email_verified_at` terisi bila tautannya dikirim lewat email, token undangan dihabiskan, sesi lama (jika ada) dicabut. Dibatasi 5 percobaan/menit per IP. Pemutaran ulang setelah berhasil → `422 invitation_invalid` (token sudah habis) — itulah jaminan "tanpa 🔁" (WA-6). Token undangan acak 256-bit, disimpan ter-hash, dikirim hanya di tautan; tidak masuk log.

---

### 6.4 Role & Hak Akses (Web §12.4)

Izin dibaca **per permintaan** dari role keanggotaan farm (KONV §8); perubahan role langsung berlaku (≤ 60 detik karena cache) dan dicatat di Audit Trail dengan selisih daftar izin. Role berlingkup organisasi (satu definisi dipakai semua farm; penugasan per farm lewat `memberships`) ⚠ WA-3.

#### `GET /v1/permissions` — `role.ListPermissions`

Katalog matriks **Modul × Aksi** ↔ string izin (±30+ baris modul). Izin `role.view`. Tanpa paging; `ETag`.

```json
{ "data": [
  { "module": "livestock", "label": "Ternak", "wildcard": "livestock.*",
    "actions": [ { "key": "view", "permission": "livestock.view", "label": "Lihat", "grantable": true },
                 { "key": "manage", "permission": "livestock.manage", "label": "Kelola", "grantable": true } ] } ],
  "summary": { "module_count": 41, "permission_count": 96 } }
```
`grantable=false` bila pemanggil sendiri tidak memegang izin itu (batas eskalasi di bawah). Isi katalog = semua string izin yang diperiksa server (`PERMISSIONS.md` + §3 dokumen ini); modul sebagai kunci domain (`dashboard`, `livestock`, `weighing`, `health`, `mortality`, `exit`, `farm`, `transfer`, `handover`, `feed`, `variance`, `batch`, `slaughter`, `carcass`, `inventory`, `scan`, `customer`, `sales`, `invoice`, `payment`, `shipment`, `partner`, `settlement`, `finance`, `period`, `report`, `master`, `employee`, `task`, `performance`, `payroll`, `audit`, `settings`, `system`, `user`, `role`, `api_token`, `import`, `export`, `label`, `trace`). Aksi bergantung modul (`view`, `manage`, `approve`, `receive`, `void`, `adjust`, `use`, …).

#### `GET /v1/roles` · `POST /v1/roles` 🔁 · `GET /v1/roles/{id}` · `PATCH /v1/roles/{id}` · `DELETE /v1/roles/{id}` — `role.*`

`GET /v1/roles` — izin `role.view`; `q` (nama); tanpa paging (jumlah kecil); butir `Role` (§5.4) tanpa `permissions`; kartu: nama + badge `bawaan`, deskripsi, `N user · N hak akses`.

`POST /v1/roles` 🔁 (izin `role.manage`) dan `PATCH` (`version` + field berubah):

| Field | Tipe | Wajib (POST) | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `name` | string | ya | 1–60; unik (tak peka huruf) | `Nama role wajib diisi.` · `409 duplicate`: `Nama role sudah dipakai.` |
| `code` | string | tidak | `snake_case` 2–30; bawaan dari `name`; tak dapat diubah | `Kode role tidak valid.` |
| `description` | string \| null | tidak | ≤ 200 | `Deskripsi terlalu panjang.` |
| `permissions` | string[] | ya | tiap butir ada di katalog atau `domain.*` (domain dikenal); `*` **hanya** untuk role `super_admin` | `Izin "{izin}" tidak dikenal.` (`not_found`, field `permissions.{n}`) · `Anda tidak dapat memberi izin yang tidak Anda miliki: {izin}.` (`not_allowed`) |
| `home_variant` | `home_variant` | ya | | `Pilih tampilan beranda.` |
| `can_manage_on_web` | boolean | tidak | bawaan `false` | |

`PATCH`: `permissions` **mengganti seluruhnya** (tombol *Pilih semua / Hanya lihat / Kosongkan* hanya urusan klien — API menerima daftar eksplisit). Respons `201`/`200` + `Role` detail (`permissions` terurut). Penjagaan: role `super_admin` tak dapat diubah (`409 system_protected`); role bawaan lain boleh diubah izinnya, tidak boleh dihapus/diganti `code`; **batas eskalasi** — pemanggil hanya dapat memberi izin yang ia pegang (pemegang `*` bebas).

`DELETE /v1/roles/{id}` → `204`; `409 in_use` bila `user_count > 0` (`Role masih dipakai {n} user. Pindahkan user lebih dulu.`); `409 system_protected` untuk role bawaan.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `duplicate` | nama/kode kembar |
| 409 | `stale_version` | `version` lama |
| 409 | `system_protected` | ubah `super_admin` / hapus role bawaan |
| 409 | `in_use` | hapus role yang masih dipakai |
| 422 | `validation_failed` | tabel di atas |

---

### 6.5 Audit Trail (Web §12.5)

#### `GET /v1/audit-logs` — `audit.List`

Izin `audit.view`. Hanya baca; data audit **tidak dapat diubah/dihapus** lewat API apa pun. Urut tetap `-occurred_at` (tanpa `sort`).

| Query | Tipe | Keterangan |
|---|---|---|
| `q` | string | `record_label`, nama user, `reason`, `ip` (mengandung, tak peka huruf) |
| `from`, `to` | date | tanggal kalender farm; bawaan 7 hari terakhir ⚠; rentang maks. 366 hari (`422 validation_failed`, `Rentang tanggal maksimal 1 tahun.`) |
| `actor_id` | UUID | |
| `module` | string | kunci domain |
| `action` | `audit_action` | boleh koma |
| `record_type`, `record_id` | string, UUID | riwayat satu dokumen (tab *Audit* ternak 360°, *Riwayat* mitra); `record_id` wajib bersama `record_type` |
| `limit`, `cursor` | | KONV §5 (maks. 100) |

Respons: `data` = `AuditLog[]` (§5.6) dengan `changes_preview` (maks. 4 field); `page.total` ikut saringan. Contoh butir:

```json
{ "id": "0193…", "occurred_at": "2026-11-25T08:41:00+07:00", "actor": { "id": "…", "name": "Sarah Wulandari" },
  "action": "update", "module": "sales", "record_type": "invoice", "record_id": "0193…", "record_label": "INV-2026-11-0009",
  "changes_preview": [ { "field": "due_date", "label": "Jatuh Tempo", "old": "2026-11-10", "new": "2026-11-17", "is_redacted": false } ],
  "reason": "Permintaan customer", "ip": "203.0.113.10", "request_id": "0193…" }
```

Ekspor Excel/CSV: `POST /v1/exports` dengan `resource=audit_logs` (§6.9; menuntut `audit.view` + `export.run`); setiap ekspor dicatat sebagai audit `export`.

#### `GET /v1/audit-logs/{id}` — `audit.Get`

`200` + `AuditLog` dengan `changes` (seluruh field, tabel *Nilai Lama → Nilai Baru*) dan `user_agent`. `404 not_found` di luar farm. Aturan 💰 / rahasia: §5.6. Tidak ada galat khusus.

---

### 6.6 Tutup Periode, Buka Kembali, Adjustment (Web §10.5)

Periode = **bulan kalender** (`YYYY-MM`, `Asia/Jakarta`). Periode `closed` mengunci semua transaksi **bertanggal** di dalamnya di seluruh modul: membuat, mengubah, membatalkan/void, atau menggeser tanggal ke/dari periode itu → `422 period_closed` (pesan `Tanggal berada di periode yang sudah ditutup.` atau pesan penuh §5.1). Koreksi hanya lewat **Adjustment** bertanggal di periode yang masih terbuka.

`AccountingPeriod`:

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | satu baris per bulan |
| `period` | string | `2026-10` |
| `date_from`, `date_to` | date | rentang (`2026-10-01`–`2026-10-31`) |
| `status` | `period_status` | `closed` · `open` (dibuka kembali) |
| `closed_at`, `closed_by` | datetime, `PersonRef` | penutupan **terakhir** |
| `note` | string \| null | catatan penutupan |
| `reopened_at`, `reopened_by`, `reopen_reason` | datetime, `PersonRef`, string \| null | kolom *Dibuka Kembali* |
| `pending_adjustment_count` | integer | Adjustment `pending` yang menyasar dokumen di periode ini |
| `version` | integer | |
| `allowed_actions` | string[] | `reopen` (status `closed`, izin `period.manage`, dan tidak ada periode **sesudahnya** yang `closed`) |

#### `GET /v1/accounting-periods` — `period.List`

| Query | Tipe | Keterangan |
|---|---|---|
| `q` | string | `period`, `note` |
| `status` | `period_status` | |
| `year` | integer | |
| `sort` | string | `-period` (bawaan) · `period` |

`summary` (seluruh farm, tak ikut saringan): `closed_count` (*Periode Ditutup*), `last_closed_period` (`YYYY-MM` \| null; *Terakhir Ditutup*), `pending_adjustment_count` (*Adjustment Menunggu Persetujuan*).

#### `GET /v1/accounting-periods/preview?period=YYYY-MM` — `period.PreviewClose`

Izin `period.manage`. Isi peringatan modal *Tutup Periode*. Tanpa efek tulis.

```json
{ "data": { "period": "2026-10", "date_from": "2026-10-01", "date_to": "2026-10-31", "can_close": true,
  "warnings": [ { "code": "draft_sales_orders", "message": "3 sales order masih draft pada periode ini.", "count": 3 } ] } }
```
`can_close=false` bila periode belum berakhir (`reason_code: "not_ended"`) atau sudah `closed` (`already_closed`). `warnings[]` bersifat **nasihat** ⚠ (WA-14): `draft_sales_orders`, `draft_weigh_notes`, `draft_payrolls`, `unapproved_mortalities`, `pending_adjustments`, masing-masing `{n} … ` bahasa Indonesia siap tampil. `period` salah bentuk → `422 validation_failed` (`Periode tidak valid.`).

#### `POST /v1/accounting-periods` 🔁 — `period.Close` (Tutup Periode)

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `period` | string | ya | `YYYY-MM`; sudah berakhir (bulan < bulan berjalan) | `Periode tidak valid.` · `Periode yang belum berakhir tidak dapat ditutup.` |
| `note` | string \| null | tidak | ≤ 500 | `Catatan maksimal 500 karakter.` |
| `acknowledge_warnings` | boolean | bila `preview` punya peringatan | harus `true` | `Ada {n} peringatan. Centang konfirmasi untuk melanjutkan.` (`required`) |

Respons `201` + `AccountingPeriod` (`200` bila periode itu sudah berstatus `open` dan ditutup lagi — baris yang sama dipakai ulang; riwayat ada di Audit Trail).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | periode sudah `closed` (`Periode sudah ditutup.`) |
| 422 | `validation_failed` | tabel di atas |

Efek: kunci berlaku seketika untuk permintaan berikutnya; draft yang tertinggal tetap ada tetapi `submit`/pembayaran bertanggal di periode itu ditolak `period_closed`; audit `close`.

#### `POST /v1/accounting-periods/{id}/reopen` 🔁 — `period.Reopen` (Buka Kembali)

Body: `reason` (wajib, aturan §5.1), `version`. Respons `200` + `AccountingPeriod` (`status=open`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | status bukan `closed` (`Periode ini sudah terbuka.`) · ada periode sesudahnya yang `closed` (`Buka kembali periode setelahnya terlebih dahulu.` ⚠ WA-14) |
| 409 | `stale_version` | |

Efek: transaksi bertanggal di periode itu dapat diubah langsung lagi; Adjustment `pending` yang menyasarnya tetap `pending` (dapat ditolak, tidak otomatis batal); audit `reopen` dengan alasan.

#### Adjustment — `adjustment.*`

`Adjustment` ⚠ (bentuk didefinisikan di sini; spesifikasi hanya menyebut "koreksi lewat Adjustment"):

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | UUID, string | `ADJ-YYYY-MM-NNNN` |
| `kind` | `adjustment_kind` | |
| `status` | `adjustment_status` | |
| `source` | `{ type: "expense" \| "revenue", id, number, date }` | dokumen yang dikoreksi (di periode `closed`) |
| `source_period` | string | `YYYY-MM` |
| `effective_date` | date | tanggal pencatatan koreksi (periode **terbuka**) |
| `amount_delta` 💰 | integer | rupiah **bertanda**, ≠ 0 (positif menambah, negatif mengurangi) |
| `category` | `Ref` \| null | kategori entri koreksi (bawaan = kategori dokumen sumber) |
| `description` | string \| null | ≤ 200 |
| `reason` | string | alasan pengaju |
| `requested_by`, `requested_at` | `PersonRef`, datetime | |
| `decided_by`, `decided_at`, `decision_note` | `PersonRef` \| null, datetime \| null, string \| null | |
| `result` | `{ type, id, number }` \| null | entri yang dibuat saat disetujui |
| `version` | integer | |
| `allowed_actions` | string[] | `approve`, `reject` (hanya `pending`, `period.approve`, dan pemanggil **bukan** pengaju) |

Seluruh Adjustment adalah uang: endpoint ini menuntut `finance.view` **di dalam handler** selain izin di kolom *Izin* (tanpa itu `403 forbidden`); `amount_delta` tetap ditandai 💰 untuk konsistensi.

`GET /v1/adjustments` — `period.view`. Query: `status`, `kind`, `period` (`YYYY-MM` periode sumber), `q` (nomor, nomor sumber, deskripsi), `sort` (`-requested_at` bawaan), paging. `summary`: `pending_count`, `approved_count`, `rejected_count`. `GET /v1/adjustments/{id}` → detail.

`POST /v1/adjustments` 🔁 — `period.adjust` (+ `finance.view`):

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `kind` | `adjustment_kind` | ya | | `Jenis koreksi wajib dipilih.` |
| `source_id` | UUID | ya | `expense` untuk `expense_correction`, `revenue` untuk `revenue_correction`; **di periode `closed`** | `Dokumen sumber wajib dipilih.` · `404`/`not_found` · `Dokumen sumber tidak berada di periode yang ditutup. Ubah langsung.` (`not_allowed`) |
| `effective_date` | date | tidak | bawaan hari ini; ≤ hari ini; di periode **tidak** `closed` | `Tanggal efektif harus di periode yang masih terbuka.` (`period_closed`) |
| `amount_delta` | integer | ya | ≠ 0; \|nilai\| ≤ 100.000.000.000 | `Nominal koreksi tidak boleh 0.` (`invalid`) |
| `category_id` | UUID \| null | tidak | kategori biaya/pendapatan yang cocok dengan `kind` | `Kategori tidak ditemukan.` |
| `description` | string \| null | tidak | ≤ 200 | `Keterangan maksimal 200 karakter.` |
| `reason` | string | ya | aturan §5.1 | `Alasan wajib diisi (minimal 5 karakter).` |

Respons `201` + `Adjustment` (`status=pending`). Mengajukan **tidak** mengubah angka apa pun.

`POST /v1/adjustments/{id}/approve` 🔁 — `period.approve`. Body: `note` (opsional, ≤ 300), `version`. Efek (satu transaksi): `status=approved`; membuat entri koreksi bertanggal `effective_date` — `expense_correction` → baris Biaya `source=system`, `source_ref=adjustment-{n}`, nominal `amount_delta` (negatif = kredit/pengurang ⚠ WA-15); `revenue_correction` → baris Pendapatan setara; `result` terisi; audit `approve`. Respons `200` + `Adjustment`.
`POST /v1/adjustments/{id}/reject` 🔁 — `period.approve`. Body: `note` **wajib** (5–500), `version`. `status=rejected`; tidak ada entri; audit `reject`.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `finance.view`; pemanggil = pengaju (`Pengaju tidak dapat menyetujui atau menolak koreksi sendiri.` ⚠) |
| 409 | `state_conflict` | status bukan `pending` (`Koreksi sudah diputuskan.`) |
| 409 | `stale_version` | |
| 422 | `period_closed` | `effective_date` sudah masuk periode `closed` saat disetujui |
| 422 | `validation_failed` | tabel di atas |

---

### 6.7 Dashboard web (Web §4)

Berbeda bentuk dari `GET /v1/home` (mobile). Setiap blok **dihilangkan** bila izinnya tidak ada; tanpa `finance.view` tidak ada satu pun field 💰 (blok `finance`, `overdue_invoices` hilang; `trends.finance_monthly` hilang). Kalender `Asia/Jakarta`. Boleh di-cache server ≤ 30 detik per (pengguna, farm, saringan).

#### `GET /v1/dashboard` — `dashboard.Get`

| Query | Tipe | Keterangan |
|---|---|---|
| `period` | enum | `today` \| `this_week` \| `this_month` (bawaan) \| `this_year` \| `custom` (kartu periode *Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini · Custom*) |
| `from`, `to` | date | wajib bila `custom`; `from > to` → `400 bad_request` |
| `pen_id`, `partner_id`, `animal_type_id` | UUID | panel filter (Kandang, Mitra, Jenis Ternak) |
| `customer_id` | UUID | filter Customer |
| `livestock_status` | `livestock_status` | filter Status ternak |

(*Farm* pada panel filter = header `X-Farm-Id`, bukan query.) `meta.filters_honored` menyebut saringan mana yang dihormati tiap blok: `population`/`intakes`/`conditions`/`slaughter_storage` → `pen_id`, `partner_id`, `animal_type_id`, `livestock_status`; `operations` → `pen_id`; `finance`/`overdue_invoices` → `customer_id` saja ⚠ (WA-12).

| Blok | Izin | Isi |
|---|---|---|
| `meta` | — | `period` `{ key, from, to }` (subjudul *Periode: {label}* disusun web), `filters_honored` |
| `population` | `livestock.view` | `in_stock_count` (`status=active`), `male_count`, `female_count`, `active_count` ⚠, `ready_to_slaughter_count` (bobot terakhir ≥ `slaughter_ready_weight_g`; `null` bila pengaturan kosong), `sick_count`, `quarantined_count`, `sold_count`, `slaughtered_count`, `exited_count` (= terjual + dipotong), `dead_count` — `sold/slaughtered/exited/dead` dihitung **dalam periode**, sisanya posisi saat ini |
| `intakes` | `livestock.view` | `today`, `this_week`, `this_month` masing-masing `{ head_count, initial_weight_g }`; `top_supplier` `{ id, name, head_count }` \| null (bulan ini) |
| `conditions` | `livestock.view` | `items` `[{ "condition": livestock_condition, "count" }]`, `quarantined_count` |
| `operations` | per field | `pen_count`, `capacity`, `utilization_percent` (`farm.view`) · `block_count` (`farm.view`) · `empty_block_count` · `weighed_today_count` (`weighing.view`) · `transferred_today_count` (`transfer.view`) — posisi **hari ini** |
| `finance` | `finance.view` | `revenue_amount` 💰, `expense_amount` 💰, `profit_amount` 💰, `margin_percent`, `receivable_amount` 💰 (posisi hari ini); periode mengikuti `period` |
| `slaughter_storage` | per field | `slaughtered_count` = semua karkas yang pernah tercatat (status apa pun, **tanpa saringan periode**), `yield_percent` = rata-rata rendemen tertimbang Σ berat karkas ÷ Σ bobot hidup × 100, `null` bila belum ada karkas (`slaughter.view`; keputusan pemilik produk 17 Des 2026) · `carcass_count` (`carcass.view`) · `cold_storage_stock_weight_g`, `utilization_percent`, `near_expiry_count`, `expired_count` (`inventory.view`) |
| `latest_alerts` | — | maks. 5 `Notification` (`01` §4.12; saring izin seperti `GET /v1/notifications`) |
| `overdue_invoices` | `invoice.view` | `count`, `outstanding_amount` 💰, `items[]` maks. 10: `id`, `number`, `customer_name`, `due_date`, `days_overdue`, `outstanding_amount` 💰 |

Contoh (Farm Manager — tanpa blok keuangan):
```json
{ "data": { "meta": { "period": { "key": "this_month", "from": "2026-11-01", "to": "2026-11-30" }, "filters_honored": { "population": ["pen_id"] } },
  "population": { "in_stock_count": 421, "male_count": 255, "female_count": 166, "active_count": 398, "ready_to_slaughter_count": 64,
                  "sick_count": 12, "quarantined_count": 11, "sold_count": 20, "slaughtered_count": 8, "exited_count": 28, "dead_count": 2 },
  "operations": { "pen_count": 3, "capacity": 480, "utilization_percent": 87.7, "block_count": 24, "empty_block_count": 1,
                  "weighed_today_count": 30, "transferred_today_count": 4 } } }
```

#### `GET /v1/dashboard/trends` — `dashboard.GetTrends`

Query: saringan yang sama dengan §6.7 + `months` (1–12, bawaan 6; jendela `finance_monthly` berakhir bulan berjalan).

| Seri | Izin | Isi |
|---|---|---|
| `finance_monthly` | `finance.view` | `[{ "month": "2026-06", "revenue_amount" 💰, "expense_amount" 💰, "profit_amount" 💰 }]` (*Pendapatan, Biaya & Laba — 6 Bulan*); hanya `customer_id` dihormati |
| `population_vs_capacity` | `farm.view` | `[{ "pen": Ref, "population", "capacity" }]` (posisi saat ini) |
| `status_composition` | `livestock.view` | `[{ "status": livestock_status, "count" }]` (seluruh status; posisi saat ini) |
| `intake_exit` | `livestock.view` | `granularity` (`day` bila rentang ≤ 31 hari, selain itu `month`) + `points` `[{ "bucket": "2026-11-03" \| "2026-11", "intake_count", "exit_count" }]` mengikuti `period`/`from`/`to` |

Seri tanpa izin **dihilangkan** (web mengganti grafik pertama dengan *Ternak Masuk & Keluar*, `DESIGN.md` §4 catatan). Galat: `400 bad_request` (parameter salah), `403 forbidden` (tanpa `dashboard.view`).

---

### 6.8 Scan & Trace (Web §13.1)

#### `GET /v1/scan/identify` — `scan.Identify`

Mengenali **kode apa pun**: eartag, kode ternak, RFID, nomor karkas, nomor LOT/stok produk, nomor pengiriman/surat jalan, nomor batch potong, kode blok. Melengkapi `GET /v1/scan/resolve` (`01`, khusus blok untuk Android).

| Query | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `code` | string | ya | di-trim, huruf besar; 1–64 | `Kode wajib diisi.` ⚠ (`required`) |
| `source` | `camera` \| `manual` | tidak | hanya memilih kalimat galat | `400 bad_request` |

Pencocokan **persis** (tak peka huruf), hanya di farm aktif, hanya jenis yang boleh dilihat pengguna: ternak → `eartag`, `code`, `rfid_tag` ⚠ (WA-13; field RFID belum ada di `02`); karkas → `number`; LOT → nomor stok; pengiriman → `KIRIM-…`; surat jalan → `SJ-…`; batch potong → nomor batch; blok → `code`. Respons `200`:

```json
{ "data": [ { "kind": "livestock", "id": "0193…", "code": "DMB-0142", "qr_payload": "DMB-0142",
  "title": "DMB-0142", "subtitle": "Jantan · Garut · Kandang 2 · A1",
  "facts": [ { "key": "status", "label": "Status", "value": "Aktif" }, { "key": "last_weight", "label": "Bobot terakhir", "value": "38,5 kg" } ],
  "allowed_actions": ["view_detail", "trace"] } ] }
```

Aturan:
- `data` berisi **1 butir** pada kasus normal; **>1** hanya bila kode yang sama cocok dengan beberapa jenis (pengguna memilih).
- `allowed_actions`: `view_detail` (izin lihat jenisnya: `livestock.view`, `carcass.view`, `inventory.view`, `shipment.view`, `sales.view`, `slaughter.view`, `farm.view`); `trace` (jenis `livestock`/`carcass`/`product_lot`/`shipment`/`slaughter_batch` **dan** `trace.view`). Jenis yang tak boleh dilihat dibuang dari hasil; bila semua terbuang → `404` yang sama dengan "tidak ada" (tidak membocorkan keberadaan).
- `facts` = teks siap tampil (maks. 6, `label`/`value` menurut `Accept-Language`); **tanpa rupiah**; fakta yang menyangkut data berizin lain (mis. nama customer pada pengiriman) hanya bila `customer.view`.
- `qr_payload` = isi QR yang ditampilkan di kartu hasil (= `code`).

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 404 | `not_found` | tidak ada kecocokan | `Kode "{code}" tidak ditemukan.` ⚠ (kotak amber di web) |
| 422 | `validation_failed` | `code` kosong | |

#### `GET /v1/traces/{type}/{id}` — `trace.Get`

Rantai asal-usul dari titik mana pun: `{type}` ∈ `trace_type`, `{id}` = `ScanMatch.id`. Izin `trace.view`; **tiap bagian rantai tetap menuntut izin lihat modulnya** (bagian tanpa izin → `restricted=true` dan array-nya dihilangkan). **Tanpa field uang sama sekali.**

Arah penelusuran: dari `livestock` → asal, riwayat lokasi, pemotongan, karkas, LOT, pengiriman, customer; dari `carcass` → ternak asal + LOT yang memuatnya + pengiriman; dari `product-lot` → karkas/ternak sumber + pengiriman + customer; dari `shipment` → barang yang dikirim lalu ke belakang; dari `slaughter-batch` → ternak, karkas, ke depan.

```json
{ "data": {
  "root": { "type": "livestock", "id": "0193…", "title": "DMB-0142" },
  "chain": [
    { "key": "origin", "state": "present", "count": 1, "title": "UD Berkah Ternak", "restricted": false },
    { "key": "livestock", "state": "present", "count": 1, "title": "DMB-0142", "restricted": false },
    { "key": "location", "state": "present", "count": 2, "title": "Kandang 2 · A1", "restricted": false },
    { "key": "slaughter", "state": "empty", "count": 0, "title": null, "restricted": false },
    { "key": "customer", "state": "empty", "count": 0, "title": null, "restricted": true } ],
  "livestock": [ { "id": "…", "eartag": "DMB-0142", "sex": "male", "breed_name": "Garut", "status": "active", "origin": "purchase",
                   "source_name": "UD Berkah Ternak", "entry_date": "2026-09-02", "initial_weight_g": 27800, "last_weight_g": 38500 } ],
  "locations": [ { "livestock_id": "…", "eartag": "DMB-0142", "pen": { "id": "…", "name": "Kandang 1" }, "block": { "id": "…", "name": "K1" },
                   "from_date": "2026-09-02", "to_date": "2026-09-10", "transfer": null } ],
  "slaughter": [], "carcasses": [], "lots": [], "shipments": [], "is_truncated": false } }
```

| Bagian | Item | Izin |
|---|---|---|
| `livestock` | `id`, `eartag`, `sex`, `breed_name`, `status`, `origin`, `source_name`, `entry_date`, `initial_weight_g`, `last_weight_g` | `livestock.view` |
| `locations` | `livestock_id`, `eartag`, `pen`, `block`, `from_date`, `to_date` (`null` = sekarang), `transfer` `DocRef` \| null | `farm.view` |
| `slaughter` | `livestock_id`, `batch` `DocRef`, `slaughter_date`, `live_weight_g`, `carcass_weight_g`, `yield_percent` | `slaughter.view` |
| `carcasses` | `id`, `number`, `eartag`, `weight_g`, `grade`, `status` (`carcass_status`), `storage_location` | `carcass.view` |
| `lots` | `id`, `number`, `product_name`, `weight_g`, `expires_on`, `status`, `warehouse`, `location` | `inventory.view` |
| `shipments` | `id`, `number` \| null, `delivery_note` `DocRef`, `status` (`shipment_status`), `date`, `destination_city`, `customer` `{ id, name }` \| null (`customer.view`; selain itu `null`) | `shipment.view` |

`chain[]`: `state` `present` (ada data) / `empty` (simpul bergaris putus); `count`; `title` ringkasan simpul. Tiap bagian maks. **200** butir; terpotong → `is_truncated=true`. Galat: `404 not_found` (`{type}`/`{id}` tak ada atau di luar farm), `403 forbidden` (tanpa `trace.view`).

---

### 6.9 Ekspor & pekerjaan latar belakang (Web §5–§11)

#### `POST /v1/exports` 🔁 — `exporter.Create`

Ekspor **Excel/CSV daftar** halaman web (*Export Excel*, *Export CSV*, *Export Terpilih*). Laporan Pusat Laporan tetap lewat `06` (`POST /v1/reports/{id}/exports`) atau §6.9 `export-jobs`.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `resource` | `export_resource` | ya | | `Jenis ekspor tidak dikenal.` |
| `format` | `export_format` | ya | `xlsx` \| `csv`; `pdf` **hanya** `profitability` | `Format tidak didukung untuk data ini.` (`not_allowed`) |
| `dataset` | `dataset_key` | bila `resource=master_data` | | `Dataset wajib dipilih.` |
| `filters` | object | tidak | **nama & nilai = query endpoint daftar sumber** (tabel di bawah); salah → `422 validation_failed` (`Saringan "{nama}" tidak dikenal.`, `invalid`) | |
| `selection_ids` | UUID[] | tidak | hanya `resource=livestock` (*Export Terpilih*), 1–500; menggantikan `filters` | `Pilih ternak terlebih dahulu.` |

| `resource` | Daftar sumber (query & semantik saringan) | Izin lihat (handler) | Catatan |
|---|---|---|---|
| `livestock` | `GET /v1/livestock` | `livestock.view` | kolom 💰 (harga beli, akumulasi biaya) hanya `finance.view` |
| `livestock_intakes` | `GET /v1/livestock-intakes` | `livestock.view` | 💰 harga beli |
| `weighings` | `GET /v1/weighings` | `weighing.view` | |
| `livestock_exits` | `GET /v1/livestock-exits` | `exit.view` | |
| `stock_items` | `GET /v1/stock-items` | `feed.view` | 💰 nilai stok: izin uang modul (`finance.view` atau `master.view`) |
| `stock_purchases` | `GET /v1/stock-purchases` | `master.view` | 💰 |
| `master_data` | `GET /v1/master-data/{dataset}` | `master.view` | 💰 harga: aturan WA-8 |
| `invoices` | `GET /v1/invoices` | `invoice.view` | 💰 `finance.view` |
| `payments` | `GET /v1/payments` | `payment.view` | 💰 |
| `expenses` | `GET /v1/expenses` | `finance.view` | |
| `revenues` | `GET /v1/revenues` | `finance.view` | |
| `profitability` | `GET /v1/profitability` | `finance.view` | `format=pdf` diizinkan (tombol *Cetak/PDF*) |
| `audit_logs` | `GET /v1/audit-logs` | `audit.view` | nilai 💰 pada `changes` disamarkan tanpa `finance.view` |

Aturan: server menjalankan **query daftar yang sama** (lingkup farm, hak pengguna, penyembunyian 💰 sama persis) **tanpa paging** dan menuliskan seluruh baris, urutan kolom = tabel web; label kolom menurut `Accept-Language`; tanggal `YYYY-MM-DD`; uang bilangan bulat rupiah; **bobot dalam kg, 1 desimal** (kolom berlabel `(kg)`) ⚠; CSV UTF-8 ber-BOM, pemisah koma. Kolom 💰 yang tak boleh dilihat **tidak ada** di berkas. Setiap ekspor dicatat di Audit Trail (`action=export`, `resource`, `filters`, `row_count`).

Respons bergantung ukuran:
- ≤ **5.000 baris** → `201` `{ "data": { "url", "filename", "content_type", "size", "row_count", "expires_at" } }` (sama dengan `06` `POST /v1/reports/{id}/exports`; URL ≤ 5 menit).
- > 5.000 baris → `202` `{ "data": Job }` (§5.2; `kind=export`), header `Retry-After: 2`.
- > **200.000 baris** → `422 out_of_range` (`Data terlalu banyak (maks. 200.000 baris). Persempit saringan.` ⚠).

Pemutaran ulang `Idempotency-Key` yang sama mengembalikan respons yang sama (URL ditandatangani ulang; Job yang sama).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `export.run`, atau tanpa izin lihat sumbernya |
| 422 | `validation_failed` | tabel field |
| 422 | `out_of_range` | > 200.000 baris |

#### `POST /v1/reports/{id}/export-jobs` 🔁 — `report.ExportAsync`

Varian **asinkron** `06` `POST /v1/reports/{id}/exports` untuk laporan besar (web memakainya bila `total_row_count` besar). Body, validasi, pesan galat, aturan izin laporan dan penyembunyian 💰 **identik** dengan endpoint `06` (`format`, `period`, `from`, `to`, `filters`). Perbedaan: **selalu** `202` + `{ "data": Job }` (`kind=report_export`); `result` berisi objek yang sama dengan respons `06`; `format=pdf` tetap tunduk `max_rows` (melebihi → `422 out_of_range` **saat permintaan**, bukan gagal belakangan). Galat khusus: tidak ada selain `06`.

#### `GET /v1/jobs/{id}` — `job.Get`

Izin `—` (login; pekerjaan **milik pemanggil**, selain itu `404`). Respons `200` `{ "data": Job }` (§5.2). `status=succeeded` → `result.url` baru ditandatangani setiap kali; `expired` → `result` `null`. `404 not_found` bila bukan milik pemanggil / tak ada.

---

### 6.10 Aksi massal ternak (Web §5.1)

#### `POST /v1/livestock/bulk-actions` 🔁 — `livestock.BulkAction`

Bar aksi massal Master Data Ternak: *Pindah Kandang*, *Tetapkan Mitra*, *Ubah Status*, *Ubah Kondisi*. (*Export Terpilih* = §6.9; *Cetak Label QR* = §6.12.) Izin router `livestock.manage`; izin tambahan per aksi di tabel.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `action` | `bulk_action` | ya | | `Aksi tidak dikenal.` |
| `selection` | `Selection` (§5.3) | ya | maks. **500** ternak | `Pilih ternak terlebih dahulu.` · `Maksimal 500 ternak per aksi.` (`out_of_range`) · `422 selection_changed` |
| `params` | object | ya | menurut aksi | |
| `dry_run` | boolean | tidak | bawaan `false`; `true` = hitung hasil tanpa menulis | |

`params` per aksi:

| `action` | `params` | Izin tambahan | Aturan |
|---|---|---|---|
| `move_pen` | `to_pen_id`! · `to_block_id` · `reason` (`separation` \| `capacity` \| `quarantine` \| `other`, bawaan `other`) · `note` (≤ 255) · `date` (bawaan hari ini; ≤ hari ini) | `transfer.manage` | membuat **satu dokumen Mutasi per kelompok lokasi asal** (`03` `transfer.Create`, status `recorded`); seluruh aturan kapasitas blok & karantina `03` berlaku (blok penuh bila `enforce_block_capacity`) |
| `assign_partner` | `partner_id` (UUID \| `null` = lepas mitra) | `partner.view` | mengisi/mengosongkan pemilik (`partner`) ternak `status=active`; `null` ditolak bila ternak terikat kontrak mitra aktif |
| `change_condition` | `condition`! (`healthy` \| `weak` \| `nursing` \| `weaned` \| `adapting`) | — | `sick` **tidak** tersedia (`Kondisi Sakit dicatat lewat Kesehatan & Treatment.`) agar riwayat kesehatan tetap utuh |
| `mark_exited` | `exit_category`! (`grant` \| `farm_transfer` \| `other`) · `exit_date` (bawaan hari ini) · `destination` (≤ 120) · `note` (≤ 500) | `exit.manage` | = *Ubah Status* → keluar: membuat catatan `KELUAR-…` per ternak persis seperti `02` `exit.Create`; **tidak ada** aksi balik ke aktif; terjual/dipotong/mati hanya dari modulnya |

Respons `200` (juga bila sebagian gagal; galat tingkat permintaan = `4xx`):
```json
{ "data": { "action": "move_pen", "dry_run": false, "requested": 12, "succeeded": 11, "failed": 1,
  "documents": [ { "id": "…", "number": "MUTASI-2026-11-0012" } ],
  "results": [ { "livestock_id": "…", "eartag": "DMB-0142", "status": "ok", "error": null },
               { "livestock_id": "…", "eartag": "DMB-0150", "status": "failed", "error": { "code": "validation_failed", "message": "Blok K1 sudah penuh. Pilih blok lain." } } ] } }
```
Aturan: tiap ternak diproses **terpisah** (kegagalan satu ekor tidak membatalkan yang lain); dokumen yang dibuat dipisah per kelompok; `status=ok` pada `dry_run` berarti "akan berhasil". Pemutaran ulang idempoten (hasil sama). Setiap aksi dicatat di audit per ternak. Galat per ternak memakai pesan modul pemiliknya: `Ternak sudah keluar dari farm.` · `Ternak sudah berada di lokasi tujuan.` ⚠ · `Ternak terikat kontrak mitra aktif.` ⚠ · `period_closed`.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | izin tambahan aksi tidak ada (`Anda tidak memiliki izin untuk aksi ini.` ⚠) |
| 422 | `validation_failed` | field/`params` salah |
| 422 | `out_of_range` | > 500 ternak |
| 422 | `selection_changed` | `expected_count` tak cocok |

---

### 6.11 Impor Excel/CSV (Web §5.1–§5.3, Kelola di Web → *Import Excel*)

**Alur:** unduh template → unggah berkas (`POST /v1/uploads`, `purpose=import_file`) → `POST /v1/imports` (validasi) → pratinjau & perbaiki → `commit` → hasil. Berkas `.xlsx` atau `.csv` (UTF-8), ≤ **5 MB** dan ≤ **5.000 baris data**, lembar pertama.

`Import`:

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `resource` | `import_resource` | |
| `dataset` | `dataset_key` \| null | bila `master_data` |
| `status` | `import_status` | |
| `file_name` | string | |
| `row_count`, `valid_count`, `warning_count`, `error_count` | integer \| null | `null` selama `validating` |
| `skipped_count` | integer \| null | baris `error` yang dilewati saat `commit` |
| `commit_summary` | `{ created_count, skipped_count }` \| null | hanya `committed` |
| `error` | `{ code, message }` \| null | hanya `failed` (galat tingkat berkas) |
| `created_by`, `created_at` | `PersonRef`, datetime | |
| `committed_at`, `expires_at` | datetime \| null | `validated` kedaluwarsa 72 jam ⚠ |
| `allowed_actions` | string[] | `commit` (`validated`, dan `error_count = 0` **atau** pengguna boleh melewati baris salah), `cancel` (`validating`, `validated`) |

#### `GET /v1/import-templates` · `GET /v1/import-templates/{resource}` — `importer.ListTemplates` / `importer.GetTemplate`

Katalog: `{ "data": [ { "key": "livestock-intakes", "resource": "livestock_intakes", "dataset": null, "label": "Ternak Masuk", "write_permission": "livestock.manage", "max_rows": 5000, "columns": [ { "key": "eartag", "label": "Eartag", "type": "string", "required": true, "example": "DMB-0174", "notes": null } ] } ] }`. Hanya template yang **boleh diimpor pemanggil** (izin tulis domainnya) yang dikirim. `key` = `{resource}` di path; untuk master data `master-data-{dataset}` (mis. `master-data-breeds`), satu per dataset dengan `can_create=true` (kecuali `farms`).

Kolom template tetap:

| Template | Kolom (`!` wajib) |
|---|---|
| `livestock-intakes` | `eartag!` · `sex!` (`male`/`female` atau `Jantan`/`Betina`) · `origin!` (`purchase`/`born_on_farm`/`partner_consignment` atau labelnya) · `entry_date!` · `initial_weight_kg!` · `pen!` (kode/nama kandang) · `block` · `breed` (nama/kode ras) · `birth_date` · `eartag_color` · `supplier` · `dam_eartag` · `partner` · `purchase_price` 💰 (hanya bila pengimpor `finance.view`) · `condition` · `notes` |
| `weighings` | `eartag!` · `weight_kg!` · `date` (bawaan hari ini) · `notes` |
| `master-data-{dataset}` | `code`, `name!`, `is_active` + semua field `read_only=false` dataset itu (rujukan ditulis dengan **kode atau nama**) |

Kolom ditulis dengan kunci **atau** label Indonesia pada baris judul; desimal dengan koma atau titik (`parseDecimalInput`, sama dengan Android); bobot dalam kg → dikonversi ke gram.

`GET /v1/import-templates/{resource}` → `200` `{ "data": { "url", "filename": "template-ternak-masuk.xlsx", "content_type", "size", "expires_at" } }` (URL ≤ 5 menit); `?format=csv` untuk CSV. Berkas memuat baris judul + 2 baris contoh + lembar *Petunjuk* (xlsx). `404 not_found` bila `{resource}` tak dikenal atau tak boleh diimpor pemanggil.

#### `GET /v1/imports` — `importer.List`

Riwayat impor farm aktif. Query: `resource`, `status` (boleh koma), `sort` (`-created_at` bawaan), paging.

#### `POST /v1/imports` 🔁 — `importer.Create`

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `resource` | `import_resource` | ya | pengguna punya izin tulis domainnya: `livestock_intakes` → `livestock.manage`; `weighings` → `weighing.manage`; `master_data` → `master.manage` | `Jenis impor tidak dikenal.` · `403 forbidden` |
| `dataset` | `dataset_key` | bila `master_data` | dataset `can_create=true`, bukan `farms` | `Dataset tidak dapat diimpor.` |
| `upload_id` | UUID | ya | unggahan `purpose=import_file`, `.xlsx`/`.csv` ≤ 5 MB, milik pengguna | `Berkas tidak ditemukan. Unggah ulang.` |

Respons `202` `{ "data": Import }` (`status=validating`); selesai → `validated` atau `failed`. Server **tidak menulis apa pun** pada tahap ini. Validasi per baris memakai aturan dan **kalimat galat yang sama** dengan endpoint tunggal (`02` `intake.Create`, `weighing.Create`, §6.2.3), ditambah: eartag/kode kembar **di dalam berkas** (`duplicate`), rujukan nama tak ditemukan (`not_found`), tanggal di periode `closed` (`period_closed`). Kegagalan tingkat berkas → `status=failed`, `error`: `Kolom wajib tidak ditemukan: {kolom}.` · `Berkas kosong.` · `Maksimal 5.000 baris per berkas.` · `Berkas tidak dapat dibaca.`

#### `GET /v1/imports/{id}` · `GET /v1/imports/{id}/rows` — `importer.Get` / `importer.ListRows`

`GET …/{id}` → `Import` (polling tiap 2 detik selama `validating`/`committing`; `Retry-After: 2`). `GET …/{id}/rows` — pratinjau baris:

| Query | Tipe | Keterangan |
|---|---|---|
| `status` | `import_row_status` | boleh koma; `error` untuk daftar perbaikan |
| `limit`, `cursor` | | maks. 100 |

Butir: `{ "row_number": 7, "status": "error", "data": { "eartag": "DMB-0150", "weight_g": 38500 }, "errors": [ { "field": "eartag", "code": "duplicate", "message": "Eartag sudah ada sebelumnya." } ], "warnings": [ { "code": "weight_unusual", "message": "Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi." } ] }` — `data` = nilai **setelah normalisasi** (bobot gram, tanggal ISO, rujukan jadi nama). 💰 (`purchase_price`) dihilangkan tanpa `finance.view`. Baris disimpan 72 jam setelah `validated`, 30 hari setelah `committed` ⚠.

#### `POST /v1/imports/{id}/commit` 🔁 — `importer.Commit`

Body: `{ "skip_invalid_rows": false }` (bawaan `false`). Syarat: `status=validated`. Bila `error_count > 0` dan `skip_invalid_rows=false` → `422 import_has_errors` (`Masih ada {n} baris yang salah. Perbaiki berkas, atau pilih lewati baris yang salah.`). Respons `202` `{ "data": Import }` (`status=committing`) → `committed` dengan `commit_summary`.

Aturan: seluruh baris `valid`/`warning` ditulis dalam **satu transaksi** (semua atau tidak sama sekali); bila saat `commit` terjadi konflik baru (mis. eartag kembar dibuat orang lain, stok, periode ditutup) → impor `failed` dengan `error` yang menyebut baris pertama bermasalah dan **tidak ada** data yang tertulis ⚠ (WA-11). Efek tiap baris = efek endpoint tunggalnya (ternak masuk: ternak + timbang awal + mutasi masuk + karantina bila blok karantina + biaya pembelian bila ada harga; timbang: catatan timbang + `last_weight`; master data: baris baru). Impor **hanya membuat** data baru (tidak memperbarui yang ada) ⚠. Audit `import` + ringkasan; audit baris per entitas mengikuti modulnya.

#### `POST /v1/imports/{id}/cancel` 🔁 — `importer.Cancel`

`status` ∈ (`validating`, `validated`) → `cancelled`; berkas unggahan dihapus. Respons `200` + `Import`.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `import.manage` atau izin tulis domainnya |
| 404 | `not_found` | impor tak ada / bukan farm ini |
| 409 | `state_conflict` | `commit`/`cancel` pada status yang tak mengizinkan (`Impor sudah diproses.` · `Impor belum selesai divalidasi.` ⚠) |
| 422 | `validation_failed` | field `POST` |
| 422 | `import_has_errors` | `commit` dengan baris `error` |

---

### 6.12 Cetak label (Web §5.1, §6.1, §8.2, §8.4)

#### `POST /v1/labels` 🔁 — `label.Create`

Membuat **PDF label** dan mencatat riwayat cetak. Lembar A4, label **60 × 40 mm, 3 per baris** (ukuran dari `DESIGN.md` §8.2; sama untuk semua jenis ⚠ WA-16).

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `kind` | `label_kind` | ya | | `Jenis label wajib dipilih.` |
| `ids` | UUID[] | ya | 1–300; milik farm; sesuai `kind` (blok, karkas, ternak, stok produk/LOT) | `Pilih minimal satu item.` · `Maksimal 300 label per cetak.` (`out_of_range`) · `Item tidak ditemukan.` (`not_found`, `ids.{n}`) |
| `copies` | integer | tidak | 1–5, bawaan 1 | `Salinan harus 1–5.` |
| `reason` | string | **wajib bila ada item yang sudah pernah dicetak** (cetak ulang) | 5–300 | `Alasan cetak ulang wajib diisi.` |

Isi label (tanpa rupiah): `block_qr` — QR kode blok (`K2-A1`, = `qr_payload` `03`), nama kandang/blok; `carcass` — QR + kode (`number`), bobot (kg), grade, barcode; `livestock` — QR eartag, eartag, kode ternak; `product_lot` — QR nomor LOT, produk, berat, tanggal kedaluwarsa.

Izin lihat sumber (handler): `block_qr` → `farm.view`; `carcass` → `carcass.view`; `livestock` → `livestock.view`; `product_lot` → `inventory.view`.

Respons `201`:
```json
{ "data": { "print_id": "0193…", "label_count": 12,
  "document": { "url": "https://files.example/…?sig=…", "filename": "label-karkas-2026-11-25.pdf", "content_type": "application/pdf",
                "size": 91233, "page_count": 2, "expires_at": "2026-11-25T09:05:00+07:00" } } }
```
Pemutaran ulang `Idempotency-Key` yang sama → PDF yang sama dan **tidak** menambah riwayat. Efek: satu baris riwayat per item per permintaan (`GET /v1/labels`); audit `other` (`label_print`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `label.print` atau izin lihat sumber |
| 422 | `validation_failed` | tabel di atas (cetak ulang tanpa `reason`) |
| 422 | `out_of_range` | > 300 item |

#### `GET /v1/labels` — `label.List`

Riwayat cetak (tabel *Riwayat Cetak Label* pada Detail Karkas). Query: `kind`, `target_id`, `from`, `to`, paging (`-printed_at`). Butir: `{ "id", "print_id", "kind", "target": { "id", "label" }, "copies", "printed_at", "printed_by": PersonRef, "reason": string | null, "is_reprint": boolean }`. Izin lihat sumber dicek per `kind` (butir jenis tak berizin dibuang).

---

### 6.13 Penjualan: batal, void, hapus draft, revisi (Web §9)

Semua endpoint bagian ini mengikuti **§5.1** (body `reason` + `version`, galat bersama, efek satu transaksi, `period_closed`). Nama status dari `05` §3. Dokumen yang dibatalkan tetap terbaca di daftar/detail (`05`) dengan status `cancelled`/`void` dan blok pembatalan (`cancellation` / `void`).

#### 6.13.1 Sales Order — `salesorder.Cancel`, `salesorder.DeleteDraft`

`POST /v1/sales-orders/{id}/cancel` 🔁 — `sales.void`. Respons `200` + `SalesOrderDetail` (`status=cancelled`, `cancelled_at` terisi).

| Status SO | Boleh? | Efek |
|---|---|---|
| `draft`, `proposed` | ya | `cancelled`; kunci ternak/karkas dan reservasi stok produk dilepas |
| `processing` | ya, **bila** syarat di bawah terpenuhi | kaskade: nota timbang → `cancelled`; invoice → `cancelled` (`cancellation`); kwitansi → `cancelled`; surat jalan → `void` + pengiriman → `cancelled`; baris Pendapatan sumber invoice → `void`; kunci/reservasi dilepas; piutang customer dihitung ulang |
| `shipped`, `completed` | tidak | `409 state_conflict` — `Sales order yang sudah dikirim atau selesai tidak dapat dibatalkan.` |
| `cancelled` | tidak | `409 state_conflict` — `Sales order sudah dibatalkan.` |

Syarat `processing`: tidak ada pembayaran `posted` pada invoicenya (`409 state_conflict`, `Invoice sudah menerima pembayaran. Batalkan pembayaran terlebih dahulu.`) dan pengiriman belum berangkat (`409 state_conflict`, `Pengiriman sudah berangkat. Batalkan pengiriman terlebih dahulu.`). Semua tanggal dokumen turunan diperiksa: ada yang di periode `closed` → `422 period_closed` (tidak ada yang berubah).

`DELETE /v1/sales-orders/{id}` — `sales.void`; hanya `draft` (belum pernah diajukan dan tanpa dokumen turunan) → `204` (hapus lunak; nomor tidak dipakai ulang; kunci dilepas). Selain itu `409 state_conflict` — `Hanya sales order draft yang dapat dihapus. Batalkan sales order yang sudah diajukan.`.

#### 6.13.2 Nota Timbang draft lama & void — `weighnote.SaveLines`, `Complete`, `Void`, `DeleteDraft`

Nota `draft` hanya ada pada data lama (SO baru langsung `completed`, `05`). Semua endpoint ini mengembalikan `WeighNoteDetail`.

- `PUT /v1/weigh-notes/{id}/lines` — `sales.manage`. Body: `{ "lines": [ { "seq": 1, "eartag": "DMB-0142", "weight_g": 38500 } ] }` (**mengganti seluruh baris**; 1–200 baris). Hanya `draft` (`409 state_conflict`, `Hanya nota timbang draft yang dapat diubah.` ⚠). Validasi: `eartag` 1–30 (tidak harus terdaftar — baris tak terdaftar `is_registered=false`); `weight_g` > 0 dan ≤ batas bobot (`Bobot wajib diisi dan harus lebih dari 0.` · `out_of_range`: `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.`); eartag kembar dalam nota → `422` `duplicate` (`Eartag sudah ada di nota ini.` ⚠). Respons `200`.
- `POST /v1/weigh-notes/{id}/complete` 🔁 — `sales.manage`. `draft` → `completed`; semua baris harus berbobot (`422 validation_failed`, `Semua baris harus punya bobot.` ⚠); menghitung `head_count`, `total_weight_g`, `average_weight_g`. Tidak membuat invoice (nota lama).
- `POST /v1/weigh-notes/{id}/void` 🔁 — `sales.void`. `completed` → `cancelled`. Dipakai invoice aktif (bukan `cancelled`) → `409 state_conflict` — `Nota yang dipakai invoice aktif tidak dapat dibatalkan.` (kalimat spesifikasi). `draft` → pakai `DELETE`.
- `DELETE /v1/weigh-notes/{id}` — `sales.void`; hanya `draft` (`409 state_conflict`, `Hanya nota timbang draft yang dapat dihapus.`) → `204`.

`allowed_actions` baru pada `WeighNoteDetail`: `edit_lines`, `complete` (`draft`), `void` (`completed` tanpa invoice aktif), `delete` (`draft`).

#### 6.13.3 Invoice — ubah/revisi & void — `invoice.Revise`, `invoice.Void`

`PATCH /v1/invoices/{id}` — `invoice.manage` (+ `finance.view` di handler). **Revisi terbatas**: hanya hal yang tidak memengaruhi stok/ternak. Body (hanya field yang berubah; field lain, mis. kuantitas, bobot, item baru, customer → `400 bad_request`):

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `version` | integer | ya | cocok | `409 stale_version` |
| `reason` | string | ya | §5.1 | `Alasan wajib diisi (minimal 5 karakter).` |
| `due_date` | date | tidak | ≥ `invoice_date` | `Jatuh tempo tidak boleh sebelum tanggal invoice.` |
| `customer_po` | string \| null | tidak | ≤ 60 | `Nomor PO terlalu panjang.` |
| `ship_date` | date \| null | tidak | | |
| `ship_address` | string \| null | tidak | ≤ 300 | `Alamat kirim terlalu panjang.` |
| `items` | `[{ id, unit_price }]` | tidak | `id` = baris invoice ini; `unit_price` 💰 integer ≥ 0 | `Harga satuan tidak boleh negatif.` · `Baris invoice tidak ditemukan.` (`not_found`, `items.{n}.id`) |
| `extra_costs` | `[{ kind, amount, note }]` | tidak | **mengganti seluruhnya**; `kind` ∈ `extra_cost_kind`; `amount` ≥ 0; `note` ≤ 120 | `Biaya tambahan tidak valid.` |

Efek (satu transaksi): server menghitung ulang subtotal baris (`weight_g × harga ÷ 1000`, bulat setengah ke atas per baris, `05` A-22), `total_amount`, `outstanding_amount`, `amount_in_words`, status (`unpaid`/`partially_paid`/`overdue`); baris Pendapatan sumber invoice menyesuaikan; kwitansi **tidak** berubah (nominal kwitansi = uang yang sudah diterima per pembayaran, `05` §3; hanya kwitansi lama `auto_from_sales_order` yang masih mengikuti total); `revision` +1 dan PDF `GET /v1/documents/invoice/{id}` memakai isi terbaru; audit `update` dengan alasan dan selisih. Respons `200` + `InvoiceDetail` (+ `revision`); biaya di `extra_costs` yang di bawah Rp 1.000 tetap disimpan dengan `warnings[]` kode `extra_cost_low` (aturan & pesan sama dengan `05` §5.2).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | status `paid`/`cancelled` (`Invoice yang sudah lunas atau dibatalkan tidak dapat diubah.`) |
| 422 | `validation_failed` | total baru < pembayaran yang sudah masuk (`Total baru lebih kecil dari pembayaran yang sudah masuk.`, field `items`) · tabel di atas |
| 422 | `period_closed` | `invoice_date` di periode `closed` |

`POST /v1/invoices/{id}/void` 🔁 — `invoice.void`. Body §5.1. Syarat: tidak ada pembayaran `posted` — **termasuk invoice lunas** (`409 state_conflict`, `Invoice sudah menerima pembayaran. Batalkan pembayaran terlebih dahulu.`); status bukan `cancelled` (`Invoice sudah dibatalkan.`). Efek: invoice `cancelled` + `cancellation { by, at, reason }`; kwitansi → `cancelled`; baris Pendapatan sumber invoice → `void`; piutang customer dihitung ulang; `completion_state` SO → `no_invoice`. **Tidak** membatalkan SO, nota timbang, surat jalan, atau pengiriman (batalkan SO bila seluruh transaksi dibatalkan, §6.13.1) ⚠ WA-18. Respons `200` + `InvoiceDetail`.

`allowed_actions` baru: `revise` (status `unpaid`/`partially_paid`/`overdue` dan `invoice.manage`), `void` (`invoice.void`, tanpa pembayaran `posted`).

#### 6.13.4 Lampiran biaya mobil chiller — `salesorder.GetChillerDetails`, `salesorder.SaveChillerDetails`

*Lampiran rincian biaya mobil chiller (rute, jarak, jam lembur) diisi lewat web* (`SCOPE-MOBILE-VS-WEB.md`). Satu lampiran per Sales Order; ikut tampil di *Lampiran Chiller* invoice dan lampiran PDF invoice.

`ChillerDetails`:

| Field | Tipe | Keterangan |
|---|---|---|
| `route` | string | ≤ 300 (`Rute wajib diisi.` ⚠) |
| `distance_km` | string desimal | 0–2.000, 2 desimal (`Jarak harus 0–2.000 km.` ⚠) |
| `depart_at`, `return_at` | datetime | `return_at` ≥ `depart_at`, selisih ≤ 72 jam (`Jam kembali tidak boleh sebelum jam berangkat.` ⚠) |
| `overtime_hours` | string desimal | **hitung server**, 2 desimal — jam di luar jendela kerja `chiller.work_start_time`–`work_end_time` (§6.1.3) per hari kalender `Asia/Jakarta` |
| `chiller_amount` 💰 | integer | **hitung server**: `distance_km × rate_per_km_amount`, bulat setengah ke atas |
| `overtime_amount` 💰 | integer | **hitung server**: `overtime_hours × driver_overtime_rate_per_hour_amount`, bulat setengah ke atas |
| `rate_per_km_amount` 💰, `driver_overtime_rate_per_hour_amount` 💰 | integer | tarif yang dipakai (salinan saat disimpan) |
| `work_start_time`, `work_end_time` | `HH:MM` | jendela yang dipakai |
| `updated_at` | datetime | |

`GET /v1/sales-orders/{id}/chiller-details` — `sales.view`. Respons `{ "data": ChillerDetails | null, "allowed_actions": ["edit_chiller"] }`; field 💰 hanya `finance.view`.

`PUT /v1/sales-orders/{id}/chiller-details` — `sales.manage`. Body: `route`, `distance_km`, `depart_at`, `return_at`, `version` (versi SO), `reason` (**wajib bila SO sudah punya invoice**: `Alasan perubahan wajib diisi (minimal 5 karakter).`), atau `{ "clear": true, "version": n, … }` untuk menghapus lampiran. Efek: `extra_costs` SO bertipe `chiller` dan `driver_overtime` **diganti** oleh `chiller_amount`/`overtime_amount` (nol → baris dihapus; jenis biaya lain tidak disentuh); total dihitung ulang; bila invoice ada, berlaku **semua aturan & efek revisi invoice** §6.13.3 (Pendapatan, `revision`, kwitansi pembayaran tidak berubah, tidak boleh membuat total < pembayaran, `period_closed`). Respons `200` `{ "data": ChillerDetails, "warnings": [] }`; tarif belum diatur → `warnings: [{ "code": "chiller_rate_missing", "message": "Tarif chiller belum diatur di Template Dokumen." }]` (jumlah 0). Hasil hitung di bawah Rp 1.000 (tetapi > 0) → `warnings[]` kode `extra_cost_low`, mis. `Biaya chiller di bawah Rp 1.000. Periksa lagi jarak, jam, dan tarif di Template Dokumen.` ⚠ — hanya bagi peminta ber-izin `finance.view`, karena nominalnya 💰.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | SO `shipped`/`completed`/`cancelled` (`Lampiran chiller tidak dapat diubah pada status ini.`) · invoice `paid`/`cancelled` |
| 409 | `stale_version` | |
| 422 | `validation_failed` | tabel field / `reason` hilang |
| 422 | `period_closed` | |

#### 6.13.5 Pembayaran — `payment.Void`

`POST /v1/payments/{id}/void` 🔁 — `payment.void`. Body §5.1 (`version` diabaikan: detail pembayaran tidak punya `version`; `409 state_conflict` menjaga status). Status `posted` → `void` (`409 state_conflict`, `Pembayaran sudah dibatalkan.`). Efek: `void { reason, at, by }`; invoice `paid_amount`/`outstanding_amount`/`overpaid_amount`/`status` dihitung ulang (`paid` → `partially_paid`/`unpaid`/`overdue` menurut sisa dan jatuh tempo); kwitansi milik pembayaran ini → `cancelled` (di-void dengan alasan yang sama; kwitansi pembayaran lain tidak berubah — aturan kwitansi per pembayaran `05` §3); pencatatan Pendapatan/kas dibalik; piutang customer naik; bukti bayar tetap tersimpan. `422 period_closed` bila `payment_date` di periode `closed`. Respons `200` + `PaymentDetail` (`allowed_actions` hanya `view_receipt_pdf`).

#### 6.13.6 Surat Jalan & Pengiriman — `deliverynote.Update`, `deliverynote.Void`, `shipment.Cancel`

`PATCH /v1/delivery-notes/{id}` — `sales.manage`. Mengubah surat jalan yang **belum selesai**. Parsial: field yang tidak dikirim tidak berubah, `null` mengosongkan field opsional. `version` wajib. Nomor `SJ-…` tidak berubah.

| Status pengiriman | Yang boleh diubah |
|---|---|
| `not_departed` | `date`, `type`, `customer_id` (hanya surat jalan mandiri), `items`, dan semua field di baris berikut |
| `in_transit`, `received` | `destination`, `purpose`, `origin_unit`, `destination_unit`, `vehicle`, `plate_number`, `driver_name`, `note` |
| `completed`, `cancelled`, atau surat jalan `void` | tidak ada |

Validasi dan pesan tiap field sama dengan `POST /v1/delivery-notes` (`05` §5.6). `items` bila dikirim **mengganti seluruh baris**; baris dari invoice memakai `invoice_item_id` milik invoice surat jalan ini. Invoice sumber tidak dapat diganti (batalkan surat jalan, lalu buat yang baru).

| HTTP | `code` | Kapan |
|---|---|---|
| 404 | `not_found` | bukan milik farm aktif |
| 409 | `state_conflict` | SJ `void` (`Surat jalan sudah dibatalkan.`) · pengiriman `completed`/`cancelled` (`Pengiriman sudah selesai, surat jalan tidak dapat diubah.`) · sudah berangkat tetapi `date`/`type`/`customer_id`/`items` dikirim (`Pengiriman sudah berangkat. Tanggal, jenis, customer, dan item tidak dapat diubah.`) |
| 409 | `stale_version` | `version` tidak cocok |
| 422 | `validation_failed` | per field; `version` tidak dikirim; `customer_id` diganti pada surat jalan dari invoice (`Customer tidak sesuai dengan invoice.`) |
| 422 | `reference_not_found` | `customer_id` tidak ditemukan |
| 422 | `period_closed` | `date` diganti dari atau ke periode `closed` |

Belum ada efek stok: ternak dan stok baru keluar saat berangkat, memakai item terakhir. Audit `delivery_note.update` hanya mencatat nama field yang berubah. Respons `200` + `DeliveryNoteDetail`.

`POST /v1/delivery-notes/{id}/void` 🔁 — `sales.void`. Status `issued` → `void` (`void_reason` terisi). Pengiriman harus `not_departed` (selain itu `409 state_conflict`, `Pengiriman sudah berangkat. Batalkan pengiriman terlebih dahulu.`); efek: pengiriman → `cancelled`, barang dilepas (dapat dimasukkan ke surat jalan baru), `completion_state` SO → `not_delivered`. `422 period_closed` bila tanggal surat jalan di periode `closed`. Respons `200` + `DeliveryNoteDetail`.

`POST /v1/shipments/{id}/cancel` 🔁 — `shipment.void`. Status `not_departed` atau `in_transit` → `cancelled`; `received`/`completed`/`cancelled` → `409 state_conflict` (`Pengiriman yang sudah diterima tidak dapat dibatalkan.` · `Pengiriman sudah dibatalkan.`). Efek: surat jalan → `void`; bila `in_transit` (barang sudah dianggap keluar saat berangkat, OPEN-QUESTIONS B1) ternak dikembalikan `status=active` di lokasi terakhirnya, karkas/stok produk dikembalikan (pergerakan `shipment` dibalik), `completion_state` SO → `not_delivered`. `422 period_closed` bila tanggal berangkat di periode `closed`. Respons `200` + `ShipmentDetail`.

`allowed_actions` baru: surat jalan `edit`, `void`; pengiriman `cancel`.

#### 6.13.7 Customer — `customer.Delete`

`DELETE /v1/customers/{id}` — `customer.manage`; `?version=` opsional. Customer yang **pernah** punya transaksi apa pun (SO termasuk draft/batal, nota timbang, invoice, kwitansi, pembayaran, surat jalan) → `409 in_use` — `Customer sudah punya transaksi. Nonaktifkan, jangan dihapus.` (spesifikasi: *yang sudah punya transaksi hanya dinonaktifkan*; nonaktifkan = `PATCH is_active=false`, `05`). Tanpa transaksi → `204` (hapus lunak; audit `delete`). `allowed_actions` `CustomerDetail` += `delete`.

#### 6.13.8 Catatan Jasa Aqiqah & Pupuk lama — `servicenote.List`

`GET /v1/legacy-service-notes` — `sales.view`. Catatan dari **sebelum digabung ke Sales Order** tetap tersimpan, dapat dilihat dan dicetak lewat web (`SCOPE-MOBILE-VS-WEB.md`). **Hanya baca** (hasil migrasi data lama; tidak ada endpoint tulis).

| Query | Tipe | Keterangan |
|---|---|---|
| `kind` | `service_kind` | `aqiqah` · `fertilizer` (tab *Jasa Aqiqah* / *Pupuk*) |
| `customer_id` | UUID | |
| `period`, `from`, `to` | | KONV §5; bawaan `all` |
| `q` | string | nomor, nama customer |
| `sort` | string | `-date` (bawaan) |

Butir `LegacyServiceNote`: `id`, `number` (nomor lama, apa adanya), `date`, `customer` `{ id \| null, name }`, `kind`, `items` `[{ name, qty (string desimal), unit, unit_price 💰, subtotal_amount 💰 }]`, `total_amount` 💰, `note` \| null, `allowed_actions` (`view_pdf`). `summary`: `count`, `total_amount` 💰. PDF: `GET /v1/documents/legacy-service-note/{id}` (§7). Galat khusus: tidak ada.

---

### 6.14 Mitra — tulis (Web §10.1)

Menambah tulis ke `06` (baca: `partner.List/Get/ListLivestock/ListContracts/ListLedger`). Seluruh nilai uang tunduk 💰 `finance.view` (OPEN-QUESTIONS A8). Penambahan field pada objek `06` §4.4 ada di §7.

#### 6.14.1 Mitra — `partner.Create`, `partner.Update`

`POST /v1/partners` 🔁 · `PATCH /v1/partners/{id}` (`version` + field berubah) — `partner.manage`:

| Field | Tipe | Wajib (POST) | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `name` | string | ya | 1–120; unik (tak peka huruf) | `Nama mitra wajib diisi.` · `409 duplicate`: `Nama mitra sudah dipakai.` |
| `scheme` | `partner_scheme` | ya | `PATCH` ditolak bila ada kontrak `active` | `Skema pembayaran wajib dipilih.` · `409 state_conflict`: `Skema tidak dapat diubah selama ada kontrak aktif.` |
| `pic_name` | string \| null | tidak | ≤ 100 | `Nama PIC terlalu panjang.` |
| `phone` | string \| null | tidak | 8–15 digit | `Nomor telepon tidak valid.` |
| `email` | string \| null | tidak | format email | `Format email tidak valid.` |
| `address` | string \| null | tidak | ≤ 300 | `Alamat terlalu panjang.` |
| `notes` | string \| null | tidak | ≤ 500 | `Catatan terlalu panjang.` |
| `bank_account` | `{ bank_name, account_number, account_holder }` \| null | tidak | ≤ 60 / ≤ 40 digit-spasi-`-` / ≤ 100 | `Nomor rekening tidak valid.` |

Respons `201`/`200` + `Partner` detail (`06` §4.4) + `code` (`MTR-001`, otomatis ⚠), `email`, `address`, `notes`, `bank_account` (**hanya** `partner.manage`), `version`. `status` (`active`/`settled`) **dihitung server** (⚠ WA-22): `settled` bila semua kontrak `completed` dan saldo kewajiban 0; tidak dapat diisi klien.

#### 6.14.2 Kontrak — `partner.CreateContract`, `partner.UpdateContract`, `partner.CompleteContract`

`POST /v1/partners/{id}/contracts` 🔁 — `partner.manage`:

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `scheme` | `partner_scheme` | tidak | bawaan = skema mitra; harus sama | `Skema kontrak harus sama dengan skema mitra.` (`not_allowed`) |
| `share_ratio` | `{ first, second }` | wajib bila `profit_sharing`; dilarang bila `custody` | bilangan bulat ≥ 0, jumlah **100** | `Rasio bagi hasil harus berjumlah 100.` · `Skema titip ternak tidak memakai rasio.` (`not_allowed`) |
| `start_date`, `end_date` | date | ya | `end_date` ≥ `start_date` | `Tanggal mulai wajib diisi.` · `Tanggal akhir tidak boleh sebelum tanggal mulai.` |
| `livestock_ids` | UUID[] | tidak | ≤ 500; ternak `status=active` dengan `partner` = mitra ini (lihat `bulk-actions` `assign_partner`, §6.10) dan **belum** di kontrak aktif lain | `Ternak {eartag} bukan milik mitra ini.` · `Ternak {eartag} sudah ada di kontrak aktif lain.` (`duplicate`, `livestock_ids.{n}`) |
| `note` | string \| null | tidak | ≤ 500 | `Catatan terlalu panjang.` |

Respons `201` + `PartnerContract` (`06` §4.4; nomor `KTR-YYYY-NNNN`, `status=active`, `version`). Mitra berstatus `settled` kembali `active`.

`PATCH /v1/partners/{id}/contracts/{contract_id}` — `partner.manage`; hanya kontrak `active` (`409 state_conflict`, `Kontrak sudah selesai.`). Body: `version`, `end_date`, `note`, `share_ratio` (ditolak bila sudah ada settlement bukan-`cancelled`: `409 state_conflict`, `Rasio tidak dapat diubah: sudah ada settlement.`), `add_livestock_ids[]`, `remove_livestock_ids[]` (ternak yang sudah masuk settlement `approved`/`paid` tidak boleh dilepas: `Ternak {eartag} sudah masuk settlement.`). Respons `200` + `PartnerContract`.

`POST /v1/partners/{id}/contracts/{contract_id}/complete` 🔁 — `partner.manage`. Body: `version`, `note` (opsional ≤ 500). `active` → `completed`. Ditolak bila ada settlement `draft`/`approved` (`409 state_conflict`, `Selesaikan atau batalkan settlement yang berjalan lebih dulu.`). Status mitra dihitung ulang. Respons `200` + `PartnerContract`.

#### 6.14.3 Klaim — `partner.ListClaims`, `CreateClaim`, `UpdateClaim`, `ResolveClaim` ⚠

Klaim = tuntutan keuangan terkait ternak/kontrak mitra yang, bila **disetujui**, menambah/mengurangi **kewajiban farm** pada ledger mitra. (Spesifikasi hanya menyebut "klaim" dan "perubahan klaim"; bentuk ini keputusan dokumen — WA-23.)

`PartnerClaim`:

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | UUID, string | `KLM-YYYY-NNNN` |
| `kind` | `claim_kind` | |
| `status` | `claim_status` | |
| `direction` | `ledger_direction` | `increase` menambah kewajiban farm, `decrease` mengurangi |
| `amount` 💰 | integer | > 0 |
| `date` | date | tanggal kejadian |
| `description` | string | ≤ 300 |
| `livestock` | `{ id, eartag }` \| null | |
| `contract` | `DocRef` \| null | |
| `decided_by`, `decided_at`, `decision_note` | | |
| `version` | integer | |
| `allowed_actions` | string[] | `edit`, `resolve` (hanya `open`) |

- `GET /v1/partners/{id}/claims` — `partner.view`. Query `status`, `kind`, paging (`-date`). `summary`: `open_count`, `open_amount` 💰. Tanpa `finance.view`: `amount`, `open_amount` dihilangkan.
- `POST /v1/partners/{id}/claims` 🔁 — `partner.manage` + `finance.view` (handler): `kind` (`Jenis klaim wajib dipilih.`), `direction` (`Arah klaim wajib dipilih.`), `amount` (`Nominal wajib diisi dan lebih dari 0.`), `date` (≤ hari ini), `description` (`Keterangan wajib diisi.`, ≤ 300), `livestock_id`/`contract_id` opsional (milik mitra ini). Respons `201` (`status=open`).
- `PATCH /v1/partners/{id}/claims/{claim_id}` — `partner.manage`; hanya `open` (`409 state_conflict`, `Klaim sudah diputuskan.`); `version` + `kind`, `direction`, `amount`, `date`, `description`, `livestock_id`, `contract_id`.
- `POST /v1/partners/{id}/claims/{claim_id}/resolve` 🔁 — `settlement.manage` (+ `finance.view`). Body: `decision` (`approve` \| `reject`), `note` (**wajib** bila `reject`, 5–500), `version`. `approve` → `status=approved`, entri ledger mitra (`direction`, `amount`, uraian `Klaim {nomor}`, tanggal hari ini); `reject` → `rejected`, tanpa entri. `422 period_closed` bila tanggal hari ini sudah di periode `closed` (praktis tidak terjadi). Respons `200`.

#### 6.14.4 Settlement — `partner.ListSettlements`, `PreviewSettlement`, `CreateSettlement`, `ApproveSettlement`, `PaySettlement`, `CancelSettlement` ⚠

Seluruh endpoint settlement menuntut `finance.view` **di handler** (seluruh isinya uang); tanpa itu `403 forbidden`.

`Settlement`:

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | UUID, string | `STL-YYYY-MM-NNNN` |
| `status` | `settlement_status` | |
| `contract` | `DocRef` | |
| `period_from`, `period_to` | date | |
| `lines` | `[{ kind: settlement_line_kind, description, amount 💰 }]` | `amount` bertanda: positif = menambah kewajiban farm ke mitra |
| `net_amount` 💰 | integer | jumlah `lines`; > 0 farm berutang, < 0 mitra berutang |
| `paid_amount`, `outstanding_amount` 💰 | integer | hanya dari pembayaran; `outstanding = max(net,0) − paid` |
| `payments` | `[{ id, date, amount 💰, method, reference_number, note, paid_by: PersonRef }]` | |
| `approved_at`, `approved_by` | | |
| `cancellation` | `{ by, at, reason }` \| null | |
| `created_by`, `created_at` | | |
| `version` | integer | |
| `allowed_actions` | string[] | `approve` (`draft`), `pay` (`approved`, `outstanding > 0`), `cancel` (`draft`/`approved` tanpa pembayaran) — semuanya `settlement.manage` |

- `GET /v1/partners/{id}/settlements` — `settlement.view`. Query `status`, `contract_id`, paging (`-created_at`). `summary`: `outstanding_amount` 💰.
- `POST /v1/partners/{id}/settlements/preview` (tanpa efek tulis) dan `POST /v1/partners/{id}/settlements` 🔁 — `settlement.manage`. Body bersama: `contract_id` (kontrak mitra ini; `Kontrak wajib dipilih.`), `period_from`, `period_to` (dalam rentang kontrak, `period_to` ≤ hari ini; `Periode settlement tidak valid.`), `manual_lines` `[{ description (1–150), amount (integer ≠ 0) }]` opsional (kind `manual`), `note` (hanya POST, ≤ 300). Server menyusun `lines`: **`profit_share`** (hasil bagi menurut `share_ratio` untuk skema bagi hasil, atau tarif titip untuk `custody`), **`cost_deduction`** (biaya teralokasi ke ternak/mitra dalam periode), **`claim`** (klaim `approved` yang belum diselesaikan) — **rumus rinci belum ada di spesifikasi (WA-22)**; hasil preview = persis isi yang akan disimpan. `preview` → `200` `{ "data": { "lines": […], "net_amount": …, "warnings": [] } }`; `POST` → `201` `Settlement` (`status=draft`) dan menandai klaim yang terpakai. Periode tumpang tindih dengan settlement bukan-`cancelled` pada kontrak yang sama → `409 duplicate` (`Periode tumpang tindih dengan settlement {nomor}.`).
- `POST …/{settlement_id}/approve` 🔁 — `draft` → `approved`; mencatat **satu entri ledger** (`increase` bila `net_amount > 0`, `decrease` bila < 0; uraian `Settlement {nomor}`; nominal = |net|); `version` wajib. `422 period_closed` bila tanggal hari ini di periode `closed`.
- `POST …/{settlement_id}/pay` 🔁 — `approved` saja. Body: `payment_date` (bawaan hari ini; ≤ hari ini; periode terbuka), `amount` (1 s.d. `outstanding_amount`; `Nominal melebihi sisa settlement.`), `method` (`transfer` \| `cash`), `reference_number` (≤ 60), `note` (≤ 255), `version`. Efek: menambah baris `payments`; entri ledger `decrease` (`Pembayaran settlement {nomor}`); `outstanding` turun; bila 0 → `status=paid`; status mitra dihitung ulang. Pembayaran sebagian diperbolehkan.
- `POST …/{settlement_id}/cancel` 🔁 — Body §5.1. `draft` → `cancelled` (klaim yang terpakai dilepas); `approved` tanpa pembayaran → `cancelled` + entri ledger pembalik (`Pembatalan settlement {nomor}`); dengan pembayaran → `409 state_conflict` (`Settlement sudah dibayar sebagian. Tidak dapat dibatalkan.`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 403 | `forbidden` | tanpa `finance.view` |
| 409 | `state_conflict` | aksi tak berlaku pada status (`Status settlement sudah berubah. Muat ulang untuk melihat keadaan terbaru.`) |
| 409 | `stale_version`, `duplicate` | |
| 422 | `validation_failed`, `period_closed` | |

---

### 6.15 Keuangan — void biaya & pendapatan (Web §10.2, §10.3)

Mengikuti §5.1. Koreksi pada periode `closed` **bukan** void: gunakan Adjustment (§6.6).

`POST /v1/expenses/{id}/void` 🔁 — `finance.void` (+ `finance.view` di handler). Body: `reason`, `version`. Hanya `source=manual` dan `status=posted`:

| HTTP | `error.code` | Kapan | `error.message` |
|---|---|---|---|
| 409 | `state_conflict` | `source=system` | `Biaya Sistem hanya dapat dikoreksi dari transaksi sumbernya.` (kalimat spesifikasi) |
| 409 | `state_conflict` | sudah `void` | `Biaya sudah dibatalkan.` ⚠ |
| 422 | `period_closed` | `date` di periode `closed` | pesan §5.1 |

Efek: `status=void`, `void_reason`, `voided_at`; keluar dari semua total (`summary.total_amount`, laporan); nomor tetap. Respons `200` + `Expense` (`allowed_actions: []`).

`POST /v1/revenues/{id}/void` 🔁 — `finance.void` (+ `finance.view`). Body: `reason` (`version` diabaikan; `Revenue` tidak punya `version`). Hanya `source=manual` (data lama) dan `status=posted`; `source=invoice` → `409 state_conflict` (`Pendapatan dari invoice dikoreksi lewat invoice.`). `status=void`; respons `200` + `Revenue` (+ `void_reason`). `422 period_closed` seperti di atas.

`allowed_actions` baru: `Expense` `void` (manual, posted) dan `adjust` (di periode `closed`, `period.adjust`); `Revenue` `void` (manual lama) dan `adjust`.

---

### 6.16 Mutasi — penerimaan & penyelesaian (Web §6.2)

Untuk mutasi berstatus `sent` (data lama / alur *Dikirim → Diterima*; `03` §5.2.4, OPEN-QUESTIONS B7). Mutasi dari aplikasi tetap langsung `recorded` (terminal). Alur: `sent` → (`receive` semua ternak) → `received` → (`complete`) → `completed`.

`POST /v1/transfers/{id}/receive` 🔁 — `transfer.receive`.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `livestock_ids` | UUID[] | salah satu | tab *Centang* | `Pilih atau scan minimal satu ternak.` (`required`, `livestock_ids`) |
| `eartags` | string[] | salah satu | tab *Scan* / *Tempel*; huruf besar otomatis; gabungan dengan `livestock_ids` tanpa duplikat | |
| `received_date` | date | tidak | bawaan hari ini; ≥ tanggal mutasi; ≤ hari ini; periode terbuka | `Tanggal terima tidak boleh sebelum tanggal mutasi.` · `422 period_closed` |
| `note` | string \| null | tidak | ≤ 255 | `Catatan terlalu panjang.` |

Respons `200` + `Transfer` detail (`03`) dengan `received_count`, `remaining_count`, `received_at` (terisi saat semua diterima). Aturan: status harus `sent` (`409 state_conflict`, `Mutasi ini tidak menunggu penerimaan.`); tiap ternak harus butir mutasi ini dengan `result=in_transit` — bukan butir → `422 validation_failed` (`eartags.{n}`, `not_found`: `Ternak {eartag} bukan bagian dari mutasi ini.`); sudah diterima → `duplicate` (`Ternak {eartag} sudah diterima.`). Efek per ternak (satu transaksi): `result=received`, lokasi ternak pindah ke tujuan (aturan kapasitas/karantina `03` berlaku; blok karantina → episode karantina dibuka), pergerakan `transfer_in` pada `received_date`. Penerimaan **sebagian** diperbolehkan (status tetap `sent`, `remaining_count > 0`); penerimaan ternak terakhir → status `received`.

`POST /v1/transfers/{id}/complete` 🔁 — `transfer.manage`. Body: `note` (opsional, ≤ 500). Hanya `received` → `completed`; `sent` → `409 state_conflict` (`Selesaikan penerimaan seluruh ternak lebih dulu.`); `completed` → `409` (`Mutasi sudah selesai.`); `recorded` → `409` (`Mutasi ini sudah langsung tercatat.`). Respons `200` + `Transfer`. Tidak ada jalur menutup mutasi dengan ternak yang belum diterima (WA-21).

`allowed_actions` `Transfer`: `receive` (`sent` + `transfer.receive`), `complete` (`received` + `transfer.manage`); mobile tetap mengabaikannya (`03`).

---

### 6.17 Gaji — buat, ubah, batal, gaji pokok (Web §7.1, §7.5)

Melengkapi `06` (`payroll.List/Get/Approve/Pay`). Seluruh endpoint menuntut izin gaji; `finance.view` **tidak** membuka gaji (`06` §2). Penambahan field pada `Payroll` (`number`, `period_from`, `period_to`, `note`, status `cancelled`, `cancelled_at`, `cancel_reason`) ada di §7.

#### 6.17.1 `POST /v1/payrolls` 🔁 — `payroll.Create` (Buat Slip Gaji)

Dua kartu pada web: *Semua ABK Aktif (per bulan)* dan *Satu ABK, Periode Bebas*.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `mode` | `all_active` \| `single` | ya | | `Pilih mode pembuatan slip.` |
| `month` | string `YYYY-MM` | bila `all_active` | bulan berjalan atau sebelumnya | `Bulan wajib diisi.` · `Bulan tidak boleh di masa depan.` |
| `employee_id` | UUID | bila `single` | Data ABK di farm ini (nonaktif boleh, mis. gaji terakhir) | `ABK wajib dipilih.` · `ABK tidak ditemukan.` |
| `period_from`, `period_to` | date | bila `single` | `from ≤ to`; rentang ≤ 366 hari | `Tanggal mulai dan selesai wajib diisi.` · `Tanggal mulai tidak boleh setelah tanggal selesai.` |
| `note` | string \| null | tidak | ≤ 300 | `Catatan terlalu panjang.` |

Efek: membuat slip **`draft`** bernomor `GAJI-YYYY-MM-NNNN` ⚠. Komponen awal diambil dari gaji pokok ABK (§6.17.4): `base_salary_amount`, `incentive_amount`, `deduction_amount`; `overtime_amount` dan `performance_bonus_amount` mulai **0** (rumus belum ada — OPEN-QUESTIONS B12; diisi lewat `PATCH`); `performance_score` dari modul Performa untuk bulan itu. `all_active`: semua ABK `active` yang sudah bergabung pada akhir bulan; yang **dilewati**: sudah punya slip bukan-`cancelled` untuk bulan itu (`already_exists`), belum punya gaji pokok (`no_salary`). `single`: slip lain bukan-`cancelled` milik ABK itu yang periodenya **beririsan** → `409 duplicate` (`Slip gaji ABK ini untuk periode tersebut sudah ada ({nomor}).`); `month` = bulan `period_to`. Menjalankan ulang bulan yang sama tidak membuat slip ganda.

Respons `201` (`200` bila `created` kosong): `{ "data": { "created": [ Payroll ], "skipped": [ { "employee": Ref, "reason": "already_exists" | "no_salary" } ] } }` — `Payroll` bentuk daftar `06` §4.9. Tidak memposting biaya (biaya baru saat `pay`).

#### 6.17.2 `PATCH /v1/payrolls/{id}` — `payroll.Update` (Ubah slip draft)

Hanya `draft` (`409 state_conflict`, `Slip gaji yang sudah disetujui tidak dapat diubah. Batalkan lebih dulu.`). Body: `version` + salah satu dari `base_salary_amount`, `incentive_amount`, `overtime_amount`, `performance_bonus_amount`, `deduction_amount` (integer 0–100.000.000.000; `Nominal tidak boleh negatif.`), `note`. Server menghitung `total_amount` = gaji pokok + insentif + lembur + bonus − potongan; hasil negatif → `422 validation_failed` (`Total gaji tidak boleh negatif.`). Respons `200` + `Payroll` detail.

#### 6.17.3 `POST /v1/payrolls/{id}/cancel` 🔁 — `payroll.Cancel` (Batalkan)

Izin `payroll.void`. Body §5.1. Status `draft`, `approved`, atau `paid` → `cancelled` (`cancelled_at`, `cancel_reason`; `has_slip=false`). Untuk `paid`: pembayaran dibatalkan dan baris Biaya sistem `payroll-{n}` di-`void`; bila `paid_date` di periode `closed` → `422 period_closed` (gunakan Adjustment). `cancelled` → `409 state_conflict` (`Slip gaji sudah dibatalkan.`). Slip pengganti untuk periode yang sama boleh dibuat lagi (§6.17.1). Respons `200` + `Payroll`. `allowed_actions` `Payroll` += `edit` (`draft`), `cancel`.

#### 6.17.4 `PUT /v1/employees/{id}/salary` — `employee.UpdateSalary`

Mengatur **gaji pokok ABK** (`06` `POST/PATCH /v1/employees` tidak menerima field gaji). Izin `payroll.manage`.

| Field | Tipe | Wajib | Validasi | Pesan galat ⚠ |
|---|---|---|---|---|
| `version` | integer | ya | `version` Data ABK | `409 stale_version` |
| `base_salary_amount` 💰 | integer | ya | 0–100.000.000.000 | `Gaji pokok wajib diisi.` · `Nominal tidak boleh negatif.` |
| `incentive_amount` 💰 | integer | tidak | bawaan 0 | |
| `deduction_amount` 💰 | integer | tidak | bawaan 0 | |

Respons `200` + `Employee` detail (blok `salary` terisi). Hanya memengaruhi slip yang dibuat **sesudahnya**; slip yang ada tidak berubah. Audit `update` (nilai uang disamarkan tanpa `finance.view`/`payroll.view`, §5.6).

---

## 7. Perubahan yang diminta pada dokumen lain

Dokumen ini **tidak** menyunting berkas lain; berikut perubahan yang perlu dimasukkan agar kontrak konsisten (tinjau bersama produk, lalu jalankan `routegen`).

| Dokumen | Perubahan |
|---|---|
| `API-CONVENTIONS.md` | §3: token API `afms_pat_…` sebagai `Authorization: Bearer` (§6.1.6). §6: lima kode galat baru (§4 dokumen ini). §7: `PUT`/`PATCH`/`DELETE` tanpa 🔁; pengecualian `POST` tanpa efek tulis dan `POST` publik `auth/accept-invitation`. §9: `purpose` += `company_logo` (PNG/JPEG/WebP ≤ 2 MB), `signature` (≤ 1 MB), `import_file` (`.xlsx`/`.csv` ≤ 5 MB). §9: pola pekerjaan latar belakang (`Job`, §5.2). |
| `01-inti-umum.md` | `upload_purpose` (§3.12) += tiga nilai di atas (izin: `settings.manage`, `settings.manage`, `import.manage`). `document_type` (§3.11) += `legacy-service-note` (izin `sales.view`, judul `Nota {nomor}`, berkas `Nota-{nomor}.pdf`). `web_link_key` (§3.13): izin tombol → `master_data` `master.manage` · `users_access` `user.view` · `audit_trail` `audit.view` · `import_excel` `import.manage` · `period_close` `period.manage` · `document_templates` `settings.view` · `system_settings` `settings.view` (menutup ⚠ "belum terdefinisi"). `GET /v1/notifications`: tambah `severity` dan `type` (filter web, `DESIGN.md` §13.2). `FarmAccess.can_manage_on_web` dan `home_variant` bersumber dari `Role` (§5.4). Samakan nama tipe dokumen: `01` memakai `weighing-note`/`delivery-note`, `05` memakai `weigh_note`/`delivery_note`. |
| `02-ternak.md` | `Livestock`: tambah `rfid_tag` ⚠, `animal_type` (`Ref`, Jenis Hewan), `partner` (`Ref`). `GET /v1/livestock`: filter web `sex`, `breed_id`, `animal_type_id`, `supplier_id`, `partner_id`, `condition`, `is_quarantined`, `health_clearance`. |
| `03-kandang-stok.md` | `transfer.status` += `received`, `completed`; `transfer_item.result` += `received`, `missing`; `Transfer` += `received_count`, `remaining_count`, `received_at`; `allowed_actions` `receive`/`complete` berlaku untuk web. Penulisan kandang/blok/shift/supplier/kategori: via `master-data` (§6.2). |
| `04-pemotongan-gudang.md` | Detail Karkas: `label_print_count`; Detail LOT: tombol *Trace* (`allowed_actions` `trace`) dan *Label QR* (`print_label`). |
| `05-penjualan.md` | `allowed_actions` baru: SO `cancel`, `delete`, `edit_chiller`; Nota Timbang `edit_lines`, `complete`, `void`, `delete`; Invoice `revise`, `void`; Pembayaran `void`; Surat Jalan `edit`, `void`; Pengiriman `cancel`; Customer `delete`. `InvoiceDetail` += `revision`. `DeliveryNoteDetail` += `version`, `items[].invoice_item_id`. Cakupan "web-only" (§1) menunjuk dokumen ini. |
| `06-keuangan-tim-laporan.md` | `Payroll` += `number`, `period_from`, `period_to`, `note`, `cancelled_at`, `cancel_reason`; `payroll_status` += `cancelled`. `Partner` += `code`, `email`, `address`, `notes`, `bank_account` (hanya `partner.manage`); `PartnerContract` += `note`, `version`. `GET /v1/expenses` += `partner_id` (tab *Biaya* mitra). `Expense`/`Revenue` `allowed_actions` += `void`, `adjust`; `Revenue` += `void_reason`. `Employee.allowed_actions` += `invite`, `edit_salary`. `GET /v1/partners/{id}/ledger`: entri dari klaim/settlement memuat `source` `{ type, id, number }`. |
| `PERMISSIONS.md`, `ROUTES.md` | dihasilkan ulang (izin baru §3). |

## 8. Asumsi & pertanyaan

Semua butir di bawah adalah keputusan dokumen ini (⚠) sampai dijawab produk/backend. Penomoran `WA-n` (Web Admin); `W-n` merujuk `afms-web/docs/OPEN-QUESTIONS.md`.

**Izin & peran**

1. **WA-1 ⚠ Matriks peran web belum resmi (W-3).** Tabel §3 adalah asumsi; `management`, `cold_storage`, `auditor` belum punya daftar izin resmi (OPEN-QUESTIONS A1). Sahkan nama 28 izin di §3 (26 benar-benar baru; `period.manage` sudah ada di `RBAC.md`, `audit.view` sudah ditandai BARU di `PERMISSIONS.md`) dan siapa memegangnya. Khususnya: apakah Finance boleh `settings.view`, dan `period.approve` hanya Super Admin (pemisahan tugas dengan `period.adjust`)?
2. **WA-2 ⚠ Bentuk API.** Master data memakai pola generik (§6.2) alih-alih 21 × 5 endpoint — setujui? `DELETE`/`PUT` dipakai (belum ada di konvensi; semua dokumen lama memakai `POST …/delete`); apakah harus diseragamkan ke `POST …/delete`?
3. **WA-3 ⚠ Role global atau per farm.** Diasumsikan satu definisi role per organisasi dengan penugasan per farm (`memberships`). Bila role harus per farm, `role.*` dan `user.*` berlingkup `X-Farm-Id` murni dan `farms` tak dapat dikelola dari satu sesi.
4. **WA-8 ⚠ Rupiah di master data.** Harga bawaan (`animal-types`, `products`, `sales-services`) dikirim bila `finance.view` **atau** `master.manage` — berarti Farm Manager (pemegang `master.manage`) melihat harga, bertentangan dengan A3 "konservatif". Alternatif: hanya `finance.view` (maka Farm Manager tidak dapat mengubah harga). Pilih satu.

**Pengaturan & akun**

5. **WA-4 ⚠ Duplikasi di `DESIGN.md`.** *Info Rekening Pembayaran*, *Catatan Kaki Invoice*, dan *Pajak Default Invoice* muncul di tab Umum **dan** Template Dokumen. Di sini: `payment_info` (teks bebas) milik Umum; `invoice_footer`, `default_tax_percent`, rekening terstruktur milik Template. Benar? Dokumen yang sudah terbit tidak dibuat ulang saat template berubah.
6. **WA-5 ⚠ Penomoran formal.** Arti `IJ-0022/SI/AFB/X/2026` ditafsirkan `{awalan}-{urut}/{kode tetap = SI/AFB}/{bulan romawi}/{tahun}` dengan urutan **per tahun** (gaya sederhana per bulan, KONV §7). Konfirmasi arti kode tetap dan periode reset urutan; apakah nomor lama gaya sederhana tetap valid berdampingan.
7. **WA-6 ⚠ Pengecualian 🔁** (permintaan: semua `POST` bermutasi 🔁): `auth/accept-invitation` dikecualikan (publik, tanpa identitas untuk kunci idempotensi; token sekali pakai menggantikan; sama dengan `login`/`refresh`, KONV §11); tiga `POST` tanpa efek tulis (`numbering/preview`, `settlements/preview`, `validate-invitation`) mengikuti preseden `POST /v1/sales-orders/preview`. Setujui atau beri 🔁 dengan kunci per (IP, hash token).
8. **WA-7 ⚠ Token API.** Bertindak sebagai pemiliknya dengan izin saat itu, terikat satu farm, tanpa akses ke endpoint administrasi, batas 20 token, `expires_on` opsional. Apakah token perlu **scope** terpisah (mis. hanya baca)? Pemakaian oleh "aplikasi Android/iOS" (`DESIGN.md` §12.9) bertentangan dengan alur login 15 menit — apakah token API memang menggantikan login di klien tertentu?
9. **WA-9 ⚠ KPI ABK.** Bobot KPI aktif ≠ 100 hanya memberi peringatan, bukan galat (mengedit satu per satu mustahil bila ditolak). Rumus skor saat total ≠ 100 (dinormalkan?) belum ada (B12).
10. **WA-10 Saluran undangan.** Diputuskan pemilik 31 Des 2026: email SMTP yang diatur di web (§6.1.8); selain itu `manual` + `setup_url` sekali tampil. Tautan berlaku 7 hari ⚠.

**Impor/ekspor/aksi massal**

11. **WA-11 ⚠ Impor.** Hanya **membuat** data (tidak memperbarui); komit atomik satu transaksi (semua atau tidak sama sekali; ≤ 5.000 baris, ≤ 5 MB); tiga sumber: Ternak Masuk, Hasil Timbang, Master Data. *Import Massal* di Master Data Ternak (`DESIGN.md` §5.1) diperlakukan sama dengan Ternak Masuk — benar, atau maksudnya memperbarui data ternak yang ada (upsert)? Perlukah impor Customer, Mitra, Biaya?
12. **WA-12 ⚠ Dashboard.** Definisi *Total Ternak (di stok)* vs *Ternak Aktif* (diasumsikan `status=active` vs aktif tanpa karantina/sakit); ambang *Siap Potong* butuh pengaturan baru `slaughter_ready_weight_g`; saringan Dashboard hanya memengaruhi blok yang bisa mengaitkannya (`meta.filters_honored`) — mis. Keuangan tidak menghormati Kandang/Mitra/Jenis. Setuju? Grafik Tren memakai seri terpisah (`/trends`).
13. **WA-13 ⚠ RFID & Scan.** `DESIGN.md` §13.1 menyebut RFID, tetapi `02` tidak punya field `rfid_tag` pada ternak. Diadakan sebagai usulan (§7). Format nomor batch potong dan LOT untuk pencocokan juga belum didefinisikan (dipakai apa adanya dari `04`).
14. **WA-14 ⚠ Periode.** Peringatan penutupan (`draft_*`, `unapproved_mortalities`, `pending_adjustments`) adalah nasihat usulan; buka kembali hanya bila tak ada periode sesudahnya yang `closed`; periode hanya bulanan dan hanya bulan yang sudah berakhir; menutup tidak harus berurutan.
15. **WA-15 ⚠ Adjustment.** Bentuk dirancang di sini (spesifikasi hanya menyebut nama): koreksi Biaya/Pendapatan di periode tertutup berupa **entri baru bertanggal periode terbuka**, nominal bertanda (negatif = kredit; konsekuensi: `Expense.amount` dapat negatif untuk entri `source=system`); pengaju ≠ penyetuju. Belum tercakup: koreksi Pembayaran, Invoice, stok, gaji (gaji dibatalkan lewat §6.17.3 hanya bila periode terbuka). Cukup?
16. **WA-16 ⚠ Label.** Ukuran 60×40 mm, 3 per baris dari spesifikasi **karkas**; diterapkan juga ke label blok/ternak/LOT. Konten label blok/ternak/LOT disusun usulan. Batas 300 label per cetak.

**Aksi void/batal/revisi**

17. **WA-17 ⚠ Kaskade pembatalan SO** (`processing`): hanya bila tanpa pembayaran dan pengiriman belum berangkat; selain itu pembatalan bertahap (void pembayaran → batalkan pengiriman → batalkan SO). Cukup, atau perlu pembatalan "satu klik" dengan pembalikan pembayaran?
18. **WA-18 ⚠ Void invoice tidak membatalkan SO** (SO tetap `processing`, `completion_state=no_invoice`) dan tidak ada endpoint "terbitkan ulang invoice". Apakah void invoice sebaiknya otomatis mengembalikan SO ke `draft`/membatalkannya?
19. **WA-19 ⚠ Revisi invoice** dibatasi: tanggal, PO, alamat/tanggal kirim, **harga satuan**, biaya tambahan. Kuantitas/bobot/barang/customer tidak dapat direvisi (harus void + buat ulang, karena memengaruhi stok/ternak). Nilai `due_date` boleh diubah walau sebagian dibayar. Sesuai? Spesifikasi tidak merinci "ubah/revisi".
20. **WA-20 ⚠ Rumus chiller**: `jarak × tarif/km` dan lembur = jam di luar jendela kerja × tarif/jam, dari Template Dokumen; hasil menimpa baris `chiller` dan `driver_overtime` pada biaya tambahan SO. Spesifikasi hanya menyebut "rute, jarak, jam lembur" — konfirmasi rumus (mis. perjalanan pulang-pergi, pembulatan jam).
21. **WA-21 ⚠ Mutasi.** `Draft` pada stepper web `Draft → Dikirim → Diterima → Selesai` **tidak didesain** (mutasi baru langsung `recorded`); bagaimana mutasi baru yang butuh penerimaan dibuat? Ternak yang hilang saat transit tak punya jalur penutupan (tidak ada `missing` lewat API; enum disediakan untuk keputusan berikutnya). Lokasi ternak `sent` berubah baru saat diterima (di data lama lokasi mungkin sudah berubah).
22. **WA-22 ⚠ Settlement & status mitra.** Rumus bagi hasil/titip, alokasi biaya ke ternak mitra, dan posting ke Biaya **belum ada** di spesifikasi; di sini settlement hanya mencatat entri ledger (`increase` saat disetujui, `decrease` saat dibayar) tanpa memposting Biaya/Pendapatan. Status mitra `settled` dihitung (kontrak selesai dan saldo 0). Perlu rumus resmi sebelum implementasi.
23. **WA-23 ⚠ Klaim mitra.** Definisi "klaim" tidak ada di spesifikasi; bentuk (jenis, arah, nominal, persetujuan → entri ledger) adalah usulan. Apa yang sebenarnya diklaim (kematian ternak titipan? biaya tambahan?) dan siapa yang memutuskan?
24. **WA-24 ⚠ Gaji.** Nomor slip `GAJI-YYYY-MM-NNNN`, status `cancelled`, `period_from/to` untuk "Periode Bebas" adalah tambahan; lembur dan bonus performa mulai 0 (rumus B12); pembatalan slip `paid` men-void Biaya sistem. Siapa boleh membatalkan slip yang sudah dibayar?
25. **WA-25 ⚠ Di luar butir yang diminta tetapi terdeteksi di `DESIGN.md` dan tidak didesain** (tanpa dasar kontrak): *Kembalikan ke Kandang*/*Tutup sebagai Reject* pada batch potong, ubah catatan kesehatan, *Simpan Snapshot* performa, tombol *Setujui* Ternak Keluar, banner mutasi "belum selesai", `Cetak/Download PDF` Profitabilitas selain ekspor (§6.9), *Tandai Semua Dibaca* (sudah ada, `01`), pemilihan Farm di topbar (sudah ada, `01`). Tambahkan ke dokumen berikutnya bila dibutuhkan.

**Teknis**

26. **WA-26 ⚠ Ekspor daftar**: sinkron ≤ 5.000 baris, selebihnya `Job` (maks. 200.000 baris); bobot di berkas dalam **kg** (konvensi API: gram); CSV UTF-8 BOM. `export.run` baru dan terpisah dari izin lihat. Laporan Pusat Laporan: ekspor sinkron `06` dipertahankan, `export-jobs` untuk yang besar (permintaan `06` §6 no. 19 "perlu pola asinkron?" dijawab ya).
27. **WA-27 ⚠ Kalimat galat bertanda ⚠** di dokumen ini adalah teks baru bergaya spesifikasi; label dataset/field/izin dikirim server menurut `Accept-Language` (pengecualian konvensi §1 yang sama dengan `06` §5.10 untuk penampil generik). Perlu tinjauan produk.
28. **WA-28 ⚠ Audit Trail**: `module` = kunci domain; ekspor lewat `exports`; retensi dan lama simpan belum ditetapkan (diasumsikan selamanya, tidak dapat diubah); nilai 💰 dan rahasia disamarkan (§5.6); bawaan rentang 7 hari dan maks. 1 tahun per permintaan.
29. **WA-29 ⚠ Migrasi data lama (W-18).** `legacy-service-notes` hanya baca dan bergantung pada migrasi dari aplikasi Laravel; bila catatan lama tidak dimigrasikan, endpoint ini dan kartu *Riwayat Sebelum Digabung* dihapus.
30. **WA-30 ⚠ Pembersihan cache**, pemulihan backup, dan baris queue/session pada *Sistem* tidak didesain (`DESIGN.md` §12.10 `TODO(design)`).
