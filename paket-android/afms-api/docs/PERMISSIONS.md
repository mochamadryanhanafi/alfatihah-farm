# PERMISSIONS.md — Izin yang dipakai endpoint

> Dihasilkan dari `docs/ROUTES.md` dan daftar izin contoh di `../../docs/spec/RBAC.md` §2. Hanya **izin minimum di router**; syarat tambahan di dalam handler (lingkup diri, izin kedua seperti `finance.view` untuk field 💰) ditulis di dokumen endpoint.

Keterangan kolom *Status*: **ada** = tertulis harfiah di `RBAC.md` · **wildcard** = hanya tercakup lewat `domain.*` pada peran contoh · **BARU** = tidak ada di `RBAC.md` sama sekali.

| Izin | Status | Endpoint | Super Admin | Farm Manager | ABK | Finance |
|---|---|---|---|---|---|---|
| `carcass.view` | ada | 2 | ✔ | ✔ | — | — |
| `customer.manage` | wildcard | 2 | ✔ | — | — | ✔ |
| `customer.view` | ada | 7 | ✔ | ✔ | — | ✔ |
| `dashboard.view` | ada | 1 | ✔ | ✔ | ✔ | ✔ |
| `employee.manage` | wildcard | 3 | ✔ | ✔ | — | — |
| `employee.view` | ada | 5 | ✔ | ✔ | ✔ | ✔ |
| `exit.manage` | ada | 1 | ✔ | ✔ | ✔ | — |
| `exit.view` | ada | 2 | ✔ | ✔ | ✔ | — |
| `farm.view` | ada | 6 | ✔ | ✔ | ✔ | — |
| `feed.manage` | wildcard | 6 | ✔ | ✔ | ✔ | — |
| `feed.view` | ada | 8 | ✔ | ✔ | ✔ | — |
| `finance.manage` | wildcard | 2 | ✔ | — | — | ✔ |
| `finance.view` | ada | 6 | ✔ | — | — | ✔ |
| `handover.manage` | wildcard | 1 | ✔ | ✔ | ✔ | — |
| `handover.view` | ada | 3 | ✔ | ✔ | ✔ | — |
| `health.manage` | ada | 3 | ✔ | ✔ | ✔ | — |
| `health.view` | ada | 6 | ✔ | ✔ | ✔ | — |
| `inventory.manage` | **BARU** | 5 | ✔ | — | — | — |
| `inventory.view` | ada | 10 | ✔ | ✔ | — | ✔ |
| `invoice.view` | ada | 3 | ✔ | — | — | ✔ |
| `livestock.manage` | wildcard | 2 | ✔ | ✔ | — | — |
| `livestock.view` | ada | 10 | ✔ | ✔ | ✔ | ✔ |
| `master.manage` | ada | 5 | ✔ | ✔ | — | — |
| `master.view` | ada | 2 | ✔ | ✔ | — | ✔ |
| `mortality.approve` | wildcard | 1 | ✔ | ✔ | — | — |
| `mortality.manage` | ada | 2 | ✔ | ✔ | ✔ | — |
| `mortality.view` | ada | 2 | ✔ | ✔ | ✔ | — |
| `partner.view` | ada | 5 | ✔ | ✔ | — | ✔ |
| `payment.manage` | wildcard | 1 | ✔ | — | — | ✔ |
| `payment.view` | ada | 5 | ✔ | — | — | ✔ |
| `payroll.manage` | ada | 2 | ✔ | — | — | ✔ |
| `payroll.view` | ada | 2 | ✔ | ✔ | — | ✔ |
| `performance.manage` | ada | 1 | ✔ | ✔ | — | — |
| `performance.view` | ada | 2 | ✔ | ✔ | ✔ | ✔ |
| `report.view` | wildcard | 3 | ✔ | ✔ | — | ✔ |
| `sales.manage` | wildcard | 12 | ✔ | — | — | ✔ |
| `sales.view` | ada | 7 | ✔ | — | — | ✔ |
| `scan.use` | ada | 1 | ✔ | ✔ | ✔ | ✔ |
| `shipment.manage` | wildcard | 4 | ✔ | — | — | ✔ |
| `shipment.view` | ada | 2 | ✔ | — | — | ✔ |
| `slaughter.manage` | wildcard | 5 | ✔ | ✔ | — | — |
| `slaughter.view` | ada | 2 | ✔ | ✔ | — | — |
| `task.manage` | ada | 8 | ✔ | ✔ | ✔ | — |
| `task.view` | ada | 4 | ✔ | ✔ | ✔ | — |
| `transfer.manage` | ada | 2 | ✔ | ✔ | ✔ | — |
| `transfer.view` | ada | 2 | ✔ | ✔ | ✔ | — |
| `weighing.manage` | wildcard | 2 | ✔ | ✔ | ✔ | — |
| `weighing.view` | ada | 2 | ✔ | ✔ | ✔ | — |

Endpoint tanpa izin khusus: **15** cukup login (`—`), **4** publik.

Peran `management`, `cold_storage`, dan `auditor` tidak punya daftar izin di spesifikasi; kolomnya sengaja tidak dibuat. Tiap dokumen modul mengandaikan izin kedua peran itu secukupnya untuk layarnya (kira-kira: `management` = izin `*.view` + `finance.view`; `cold_storage` = `inventory.*`, `carcass.view`, `shipment.*`, `slaughter.view`) dan mencatat andaiannya di bagian *Asumsi & pertanyaan* — itu **bukan** daftar resmi.

## Izin yang dirujuk di dalam handler (bukan di router)

| Izin | Dipakai untuk | Status |
|---|---|---|
| `finance.view` | membuka field 💰 di semua modul | ada |
| `mortality.approve` | menyetujui laporan kematian; juga membuka nilai kerugian | wildcard (`mortality.*`) |
| `inventory.manage` | aksi tulis cold storage & produk; membuka HPP / nilai stok | **BARU** |
| `audit.view` | laporan Audit Trail | **BARU** |
| `performance.manage` | catatan manajer & nilai tambahan | wildcard (`performance.*`) |
| `employee.manage` | syarat tambahan verifikasi/tolak/buat/ubah/batal tugas | wildcard (`employee.*`) |
| `master.view` / `master.manage` | baca/tulis pembelian persediaan & item stok; membuka rupiah stok | ada |
| `payroll.view` | tab Gaji, slip gaji | ada |

Semua baris berstatus *wildcard* atau **BARU** perlu disahkan dan ditambahkan ke tabel `role_permissions` sebelum implementasi (lihat `OPEN-QUESTIONS.md`).
