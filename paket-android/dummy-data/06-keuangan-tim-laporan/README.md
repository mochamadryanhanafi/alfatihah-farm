# Dummy data domain 06 — Keuangan, Tim, Laporan

Data contoh (fiktif) untuk `FakeRepository` AFMS Mobile. Kontrak: `afms-api/docs/endpoints/06-keuangan-tim-laporan.md` (43 endpoint) + `afms-api/docs/API-CONVENTIONS.md`. Bentuk respons Biaya mengikuti `afms-api/internal/modules/expense/` (semua field DTO selalu ada, termasuk `created_at`, `updated_at`, `version` pada butir daftar; `period_from`/`period_to` bernilai `null` untuk `period=all`; `summary.row_count` mengikuti saringan `group` tetapi **tidak** `status`).

Layar: AFMS-601–606, 701–712, 801–802 (+ P-04…P-09 dari `rinci/15-desain-pelengkap.md`).

## Aturan berkas

- **Satu berkas = satu badan respons HTTP persis** (`{"data":…}`, `{"data":[…],"page":{…},"summary":{…}}`, atau `{"error":{…}}`). Kode HTTP dan query ada di tabel di bawah, bukan di berkas.
- Nama berkas: `<resource>.<op>[.<varian>].json`. Varian bertanda **KOSONG BELUM ADA DATA** (`*.empty`) dan **KOSONG KARENA SARINGAN** (`*.search-no-match`, `*.filter-empty`) sengaja dibedakan (teks kosong berbeda di layar).
- Uang = int64 rupiah, bobot = int64 gram, tanggal `YYYY-MM-DD`, waktu RFC 3339 `+07:00`, semua tahun 2026. "Sekarang" di dummy = **2026-11-13 10.42** (mengikuti periode `1–13 Nov 2026` di prototipe); tidak ada cap waktu setelahnya (kecuali `expires_at` ekspor).
- Field 💰 yang tidak boleh dilihat **dihilangkan** (bukan `null`/`0`). Varian per peran memakai akhiran `.finance`, `.farm-manager`, `.management`, `.abk`/`.self-abk`/`.abk-other`, atau tercantum di kolom Varian.
- Berkas POST/PATCH sukses memuat objek hasil; PATCH sukses mengganti `version` (+1). 🔁 = endpoint wajib `Idempotency-Key`.
- Daftar bertingkat: `expenses.list` (halaman 1, `limit=14`, total 24) + `expenses.list.page2` (cursor dari halaman 1). Cursor opak = base64 `{"id":"<id baris terakhir>"}`.
- `request_id` galat memakai `01930000-0000-7000-8000-0000000590NN` (bukan entitas).

## Peran yang diasumsikan (izin)

| Peran (`_shared.json`) | Izin domain 06 yang dipakai varian |
|---|---|
| `finance` (Sarah Wulandari) | `finance.*`, `partner.*`, `employee.view`, `performance.view`, `payroll.*`, `report.*` (43 laporan, tanpa `audit.view`) |
| `manager` / Farm Manager (Hadi Prasetyo) | `employee.*`, `task.*`, `performance.*`, `payroll.view`, `partner.view`, `report.*` tanpa `finance.view` |
| `staff` / ABK (Dimas Aryanto, terhubung ke ABK `…5001`) | `employee.view`, `task.*` (hanya sebagai petugas), `performance.view` (lingkup `self`); **tanpa** rupiah, gaji, laporan |
| `management` (Ahmad Fauzi) | `finance.view`, `report.view`, `audit.view`, tanpa `*.manage` |
| `super_admin` (Rahmat Hidayat) | `*` |
| `cold_storage` (Yusuf Maulana) | tidak punya izin domain 06 (varian 403) |

## Berkas ↔ endpoint ↔ layar ↔ varian

| Berkas | Method + path | Layar | HTTP | Varian / keadaan | Query |
|---|---|---|---|---|---|
| `expenses.list.json` | `GET /v1/expenses` | AFMS-601 | 200 | Bulan Ini, halaman 1 (limit=14, total 24), peran finance | `period=this_month&limit=14` |
| `expenses.list.page2.json` | `GET /v1/expenses` | AFMS-601 | 200 | halaman 2 (cursor dari halaman 1; sisa 10 baris) | `period=this_month&limit=14&cursor=<next_cursor halaman 1>` |
| `expenses.list.group-feed.json` | `GET /v1/expenses` | AFMS-601 | 200 | kartu kelompok Pakan diketuk (summary.groups tetap lengkap) | `period=this_month&group=feed` |
| `expenses.list.status-void.json` | `GET /v1/expenses` | AFMS-601 | 200 | chip Void (summary tidak mengikuti status) | `period=this_month&status=void` |
| `expenses.list.status-posted.json` | `GET /v1/expenses` | AFMS-601 | 200 | chip Posted, halaman 1 (total 23) | `period=this_month&status=posted&limit=14` |
| `expenses.list.search-no-match.json` | `GET /v1/expenses` | AFMS-601 | 200 | KOSONG KARENA SARINGAN (q=genset): "Belum ada biaya sesuai saringan" | `period=this_month&q=genset` |
| `expenses.list.empty.json` | `GET /v1/expenses` | AFMS-601 | 200 | KOSONG BELUM ADA DATA (farm tanpa biaya, period=all) | `period=all` |
| `expenses.list.management.json` | `GET /v1/expenses` | AFMS-601 | 200 | peran management: hanya-lihat (allowed_actions kosong, tanpa FAB) | `period=this_month&limit=14` |
| `expenses.list.error-forbidden.json` | `GET /v1/expenses` | AFMS-601 | 403 | galat 403 untuk ABK / Farm Manager / Tim Cold Storage |  |
| `expenses.list.error-bad-request.json` | `GET /v1/expenses` | AFMS-601 | 400 | galat 400: period=custom tanpa from/to | `period=custom` |
| `expenses.get.manual.json` | `GET /v1/expenses/{id}` | AFMS-601 (sheet Rincian), AFMS-602 (ubah) | 200 | biaya manual posted (tombol Ubah Biaya) |  |
| `expenses.get.manual-management.json` | `GET /v1/expenses/{id}` | AFMS-601 (sheet Rincian) | 200 | biaya manual, peran management (tanpa edit) |  |
| `expenses.get.system.json` | `GET /v1/expenses/{id}` | AFMS-601 (sheet Rincian) | 200 | biaya sistem (kotak biru Sistem · feed-tx-48) |  |
| `expenses.get.void.json` | `GET /v1/expenses/{id}` | AFMS-601 (sheet Rincian) | 200 | biaya void (kotak merah + void_reason) |  |
| `expenses.get.not-found.json` | `GET /v1/expenses/{id}` | AFMS-601 | 404 | galat 404 |  |
| `expenses.create.201.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 201 | sukses: BIAYA-2026-11-0025 (toast + keadaan "tersimpan" AFMS-601) |  |
| `expenses.create.201-eartag.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 201 | sukses dengan eartag DMB-0094: kandang & mitra terisi otomatis dari data ternak (nomor 0026 = menyusul 0025) |  |
| `expenses.create.validation-failed.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 422 | galat validasi: field wajib kosong (pola "dicoba") |  |
| `expenses.create.validation-failed-other.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 422 | galat validasi: nominal terlalu besar, keterangan >200, supplier tak ditemukan |  |
| `expenses.create.period-closed.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 422 | galat period_closed (date=2026-10-28): banner merah + field tanggal |  |
| `expenses.create.reference-not-found.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 422 | galat reference_not_found (eartag DMB-9999) |  |
| `expenses.create.forbidden.json` | `POST /v1/expenses` 🔁 | AFMS-602 | 403 | 403 untuk peran tanpa finance.manage (management) |  |
| `expenses.update.200.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 200 | sukses: nominal & keterangan diubah, version 1→2, nomor tetap |  |
| `expenses.update.stale-version.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 409 | galat 409 stale_version |  |
| `expenses.update.state-conflict-system.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 409 | galat 409 state_conflict: biaya sistem |  |
| `expenses.update.state-conflict-void.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 409 | galat 409 state_conflict: biaya void |  |
| `expenses.update.period-closed.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 422 | galat period_closed (tanggal baru/lama di periode CLOSED) |  |
| `expenses.update.validation-failed.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 422 | galat validasi (amount 0) |  |
| `expenses.update.reference-not-found.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 422 | galat reference_not_found |  |
| `expenses.update.not-found.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 404 | galat 404 |  |
| `expenses.update.forbidden.json` | `PATCH /v1/expenses/{id}` | AFMS-602 (ubah) | 403 | 403 tanpa finance.manage |  |
| `revenues.list.json` | `GET /v1/revenues` | AFMS-603 | 200 | Bulan Ini (11 baris: 10 posted + 1 void) | `period=this_month` |
| `revenues.list.all.json` | `GET /v1/revenues` | AFMS-603 | 200 | chip Semua (Nov + Okt) | `period=all` |
| `revenues.list.status-void.json` | `GET /v1/revenues` | AFMS-603 | 200 | chip Void (summary tidak mengikuti status) | `period=this_month&status=void` |
| `revenues.list.search-no-match.json` | `GET /v1/revenues` | AFMS-603 | 200 | KOSONG KARENA SARINGAN: "Tidak ada pendapatan pada saringan ini" | `period=this_month&q=pajak` |
| `revenues.list.empty.json` | `GET /v1/revenues` | AFMS-603 | 200 | KOSONG BELUM ADA DATA: "Belum ada pendapatan" | `period=all` |
| `revenues.list.error-forbidden.json` | `GET /v1/revenues` | AFMS-603 | 403 | 403 (ABK / Farm Manager / Tim Cold Storage) |  |
| `profitability.get.pen.json` | `GET /v1/profitability` | AFMS-604 | 200 | tab Kandang, Bulan Ini | `period=this_month&view=pen` |
| `profitability.get.product.json` | `GET /v1/profitability` | AFMS-604 | 200 | tab Produk, Bulan Ini | `period=this_month&view=product` |
| `profitability.get.empty.json` | `GET /v1/profitability` | AFMS-604 | 200 | KOSONG: "Belum ada data laba pada periode ini" (farm tanpa transaksi posted) | `period=this_month&view=pen` |
| `profitability.get.error-bad-request.json` | `GET /v1/profitability` | AFMS-604 | 400 | 400 view tak dikenal | `view=region` |
| `profitability.get.error-forbidden.json` | `GET /v1/profitability` | AFMS-604 | 403 | 403 (peran tanpa finance.view) |  |
| `partners.list.json` | `GET /v1/partners` | AFMS-605 | 200 | terisi, peran finance (dengan kewajiban) |  |
| `partners.list.farm-manager.json` | `GET /v1/partners` | AFMS-605 | 200 | peran Farm Manager (partner.view tanpa finance.view): tanpa satu pun nilai rupiah |  |
| `partners.list.search-no-match.json` | `GET /v1/partners` | AFMS-605 | 200 | KOSONG KARENA SARINGAN (q=zzz); summary tidak mengikuti q | `q=zzz` |
| `partners.list.empty.json` | `GET /v1/partners` | AFMS-605 | 200 | KOSONG BELUM ADA DATA: "Belum ada mitra" |  |
| `partners.list.error-forbidden.json` | `GET /v1/partners` | AFMS-605 | 403 | 403 (peran tanpa partner.view, mis. ABK) |  |
| `partners.get.pak-yusuf.json` | `GET /v1/partners/{id}` | AFMS-606 | 200 | Pak Yusuf (active), peran finance |  |
| `partners.livestock.pak-yusuf.json` | `GET /v1/partners/{id}/livestock` | AFMS-606 tab Ternak | 200 | ternak aktif Pak Yusuf (10 baris) |  |
| `partners.contracts.pak-yusuf.json` | `GET /v1/partners/{id}/contracts` | AFMS-606 tab Kontrak | 200 | kontrak Pak Yusuf |  |
| `partners.ledger.pak-yusuf.json` | `GET /v1/partners/{id}/ledger` | AFMS-606 tab Ledger | 200 | ledger Pak Yusuf (terbaru di atas) |  |
| `partners.get.pak-hasan.json` | `GET /v1/partners/{id}` | AFMS-606 | 200 | Pak Hasan (active), peran finance |  |
| `partners.get.pak-hasan.farm-manager.json` | `GET /v1/partners/{id}` | AFMS-606 | 200 | Farm Manager: tanpa liability, tab Ledger tidak dirender (allowed_actions kosong) |  |
| `partners.livestock.pak-hasan.json` | `GET /v1/partners/{id}/livestock` | AFMS-606 tab Ternak | 200 | ternak aktif Pak Hasan (12 baris) |  |
| `partners.contracts.pak-hasan.json` | `GET /v1/partners/{id}/contracts` | AFMS-606 tab Kontrak | 200 | kontrak Pak Hasan |  |
| `partners.ledger.pak-hasan.json` | `GET /v1/partners/{id}/ledger` | AFMS-606 tab Ledger | 200 | ledger Pak Hasan (terbaru di atas) |  |
| `partners.get.ibu-ratna.json` | `GET /v1/partners/{id}` | AFMS-606 | 200 | Ibu Ratna (settled), peran finance |  |
| `partners.livestock.ibu-ratna.json` | `GET /v1/partners/{id}/livestock` | AFMS-606 tab Ternak | 200 | KOSONG: mitra lunas tanpa ternak aktif |  |
| `partners.contracts.ibu-ratna.json` | `GET /v1/partners/{id}/contracts` | AFMS-606 tab Kontrak | 200 | kontrak Ibu Ratna |  |
| `partners.ledger.ibu-ratna.json` | `GET /v1/partners/{id}/ledger` | AFMS-606 tab Ledger | 200 | KOSONG: belum ada mutasi |  |
| `partners.get.not-found.json` | `GET /v1/partners/{id}` | AFMS-606 | 404 | galat 404 |  |
| `partners.livestock.not-found.json` | `GET /v1/partners/{id}/livestock` | AFMS-606 tab Ternak | 404 | galat 404 (mitra) |  |
| `partners.contracts.not-found.json` | `GET /v1/partners/{id}/contracts` | AFMS-606 tab Kontrak | 404 | galat 404 (mitra) |  |
| `partners.ledger.error-forbidden.json` | `GET /v1/partners/{id}/ledger` | AFMS-606 tab Ledger | 403 | 403: butuh finance.view DAN partner.view (Farm Manager) |  |
| `partners.ledger.not-found.json` | `GET /v1/partners/{id}/ledger` | AFMS-606 tab Ledger | 404 | galat 404 (mitra) |  |
| `employees.list.json` | `GET /v1/employees` | AFMS-701 | 200 | terisi (8 ABK; identik untuk semua peran: tanpa gaji/telepon/catatan) |  |
| `employees.list.status-inactive.json` | `GET /v1/employees` | AFMS-701 | 200 | saringan status=inactive (summary tidak mengikuti) | `status=inactive` |
| `employees.list.search.json` | `GET /v1/employees` | AFMS-701 | 200 | pencarian q=eko | `q=eko` |
| `employees.list.search-no-match.json` | `GET /v1/employees` | AFMS-701 | 200 | KOSONG KARENA SARINGAN (q=zzz) | `q=zzz` |
| `employees.list.empty.json` | `GET /v1/employees` | AFMS-701 | 200 | KOSONG BELUM ADA DATA: "Belum ada data ABK" |  |
| `employees.list.error-forbidden.json` | `GET /v1/employees` | AFMS-701 | 403 | 403 (peran tanpa employee.view, mis. Tim Cold Storage) |  |
| `employees.get.dimas.manager.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | Dimas Aryanto, peran Farm Manager (employee.manage + payroll.view): semua field |  |
| `employees.get.dimas.finance.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | Finance (payroll.view tanpa employee.manage): ada salary, TANPA phone/notes, allowed_actions kosong |  |
| `employees.get.dimas.self-abk.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | ABK melihat dirinya sendiri: phone & skor ada; TANPA salary/notes |  |
| `employees.get.eko.abk-other.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | ABK melihat ABK lain: tanpa phone/notes/salary dan tanpa performance_score |  |
| `employees.get.joko.unplaced.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | Belum ditempatkan (placement null; AFMS-708 kartu penempatan kosong) |  |
| `employees.get.slamet.inactive.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 200 | ABK Nonaktif (record_transfer tidak ditawarkan) |  |
| `employees.get.not-found.json` | `GET /v1/employees/{id}` | AFMS-702 / 703 / 708 | 404 | galat 404 |  |
| `employees.create.201-no-placement.json` | `POST /v1/employees` 🔁 | AFMS-703 | 201 | sukses tanpa penempatan ("Belum ditempatkan") |  |
| `employees.create.201-placement.json` | `POST /v1/employees` 🔁 | AFMS-703 | 201 | sukses dengan penempatan (server juga membuat StaffTransfer bertipe entry) |  |
| `employees.create.validation-failed.json` | `POST /v1/employees` 🔁 | AFMS-703 | 422 | galat validasi (nama kosong, telepon tak valid, penempatan tak lengkap) |  |
| `employees.create.error-bad-request-salary.json` | `POST /v1/employees` 🔁 | AFMS-703 | 400 | 400: field gaji tidak diterima di body (gaji diatur di web) |  |
| `employees.create.forbidden.json` | `POST /v1/employees` 🔁 | AFMS-703 | 403 | 403 tanpa employee.manage |  |
| `employees.update.200.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 200 | sukses: telepon & catatan diubah, version +1 |  |
| `employees.update.stale-version.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 409 | galat 409 stale_version |  |
| `employees.update.validation-failed.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 422 | galat validasi (nama dikosongkan) |  |
| `employees.update.error-bad-request-placement.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 400 | 400: placement tidak diterima (ubah lewat Perpindahan ABK) |  |
| `employees.update.not-found.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 404 | galat 404 |  |
| `employees.update.forbidden.json` | `PATCH /v1/employees/{id}` | AFMS-703 (ubah) | 403 | 403 tanpa employee.manage |  |
| `tasks.list.mine-open.json` | `GET /v1/tasks` | AFMS-704 | 200 | ABK (Dimas): tab Tugas Saya, chip Masih terbuka (5 tugas, mine_open_count 5) | `scope=mine&status_group=open` |
| `tasks.list.all-open.json` | `GET /v1/tasks` | AFMS-704 | 200 | Farm Manager: tab Semua, Masih terbuka (9 tugas, urut tanggal terlama dulu) | `scope=all&status_group=open` |
| `tasks.list.all-overdue.json` | `GET /v1/tasks` | AFMS-704 | 200 | chip Terlambat (2 tugas) | `scope=all&status_group=overdue` |
| `tasks.list.all-done.json` | `GET /v1/tasks` | AFMS-704 | 200 | chip Selesai (completed + verified = 6) | `scope=all&status_group=done` |
| `tasks.list.all-all.json` | `GET /v1/tasks` | AFMS-704 | 200 | chip Semua status (16 tugas termasuk 1 dibatalkan; -date) | `scope=all&status_group=all` |
| `tasks.list.mine-unlinked.json` | `GET /v1/tasks` | AFMS-704 | 200 | KOSONG: pengguna tidak terhubung ke Data ABK memilih Tugas Saya (mine_open_count 0) | `scope=mine` |
| `tasks.list.filter-empty.json` | `GET /v1/tasks` | AFMS-704 | 200 | KOSONG KARENA SARINGAN: kategori Perbaikan + masih terbuka (tugas Perbaikan satu-satunya dibatalkan) | `scope=all&status_group=open&category_id=<Perbaikan>` |
| `tasks.list.employee-dimas.json` | `GET /v1/tasks` | AFMS-702 tab Tugas | 200 | tab Tugas Detail ABK (employee_id=Dimas, bulan ini, semua status) | `employee_id=<Dimas>&period=this_month&status_group=all` |
| `tasks.list.error-bad-request.json` | `GET /v1/tasks` | AFMS-704 | 400 | 400: status + status_group bersamaan | `status=overdue&status_group=open` |
| `tasks.list.error-forbidden.json` | `GET /v1/tasks` | AFMS-704 | 403 | 403 (peran tanpa task.view) |  |
| `tasks.get.not-started.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Belum Dikerjakan, Farm Manager (edit, start, complete, cancel) |  |
| `tasks.get.not-started.abk.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Belum Dikerjakan, ABK petugas (start, complete) |  |
| `tasks.get.in-progress.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Proses (ada pendamping Rina), Farm Manager |  |
| `tasks.get.overdue.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Terlambat (belum dimulai), Farm Manager |  |
| `tasks.get.rejected.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Ditolak / Perlu Perbaikan (banner rejection), Farm Manager |  |
| `tasks.get.rejected.abk.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Ditolak, ABK petugas (mulai ulang / selesai) |  |
| `tasks.get.completed.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Selesai menunggu verifikasi: Verifikasi / Tolak tersedia untuk Farm Manager |  |
| `tasks.get.completed.abk.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Selesai, ABK: tidak ada aksi (verify/reject bukan untuk ABK) |  |
| `tasks.get.verified.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Diverifikasi (reopen) |  |
| `tasks.get.cancelled.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 200 | Dibatalkan (cancellation, reopen) |  |
| `tasks.get.not-found.json` | `GET /v1/tasks/{id}` | AFMS-705 / 706 | 404 | galat 404 |  |
| `tasks.start.200.json` | `POST /v1/tasks/{id}/start` 🔁 | AFMS-705 | 200 | ABK memulai "Timbang Blok A1" → Proses |  |
| `tasks.start.200-from-rejected.json` | `POST /v1/tasks/{id}/start` 🔁 | AFMS-705 | 200 | ABK memulai ulang tugas Ditolak → Proses (banner rejection hilang) |  |
| `tasks.start.state-conflict.json` | `POST /v1/tasks/{id}/start` 🔁 | AFMS-705 | 409 | galat 409: status sudah berubah |  |
| `tasks.start.forbidden.json` | `POST /v1/tasks/{id}/start` 🔁 | AFMS-705 | 403 | 403: bukan petugas tugas ini |  |
| `tasks.complete.200.json` | `POST /v1/tasks/{id}/complete` 🔁 | AFMS-705 | 200 | ABK menandai selesai dengan foto + catatan (completed_at otomatis, is_on_time true) |  |
| `tasks.complete.200-manager.json` | `POST /v1/tasks/{id}/complete` 🔁 | AFMS-705 | 200 | Farm Manager menandai selesai (verify/reject muncul) |  |
| `tasks.complete.validation-failed-photo.json` | `POST /v1/tasks/{id}/complete` 🔁 | AFMS-705 | 422 | galat 422: farm mewajibkan foto bukti |  |
| `tasks.complete.validation-failed-note.json` | `POST /v1/tasks/{id}/complete` 🔁 | AFMS-705 | 422 | galat 422: catatan > 500 karakter |  |
| `tasks.complete.state-conflict.json` | `POST /v1/tasks/{id}/complete` 🔁 | AFMS-705 | 409 | galat 409 |  |
| `tasks.verify.200.json` | `POST /v1/tasks/{id}/verify` 🔁 | AFMS-705 | 200 | Farm Manager memverifikasi (Selesai → Diverifikasi) |  |
| `tasks.verify.state-conflict.json` | `POST /v1/tasks/{id}/verify` 🔁 | AFMS-705 | 409 | galat 409: status bukan completed |  |
| `tasks.verify.forbidden.json` | `POST /v1/tasks/{id}/verify` 🔁 | AFMS-705 | 403 | 403: ABK tidak boleh memverifikasi |  |
| `tasks.reject.200.json` | `POST /v1/tasks/{id}/reject` 🔁 | AFMS-705 | 200 | Farm Manager menolak (Selesai → Ditolak; completed_at dikosongkan) |  |
| `tasks.reject.validation-failed.json` | `POST /v1/tasks/{id}/reject` 🔁 | AFMS-705 | 422 | galat 422: catatan perbaikan kosong (sheet Tolak) |  |
| `tasks.reject.forbidden.json` | `POST /v1/tasks/{id}/reject` 🔁 | AFMS-705 | 403 | 403: ABK |  |
| `tasks.cancel.200.json` | `POST /v1/tasks/{id}/cancel` 🔁 | AFMS-705 | 200 | Farm Manager membatalkan tugas |  |
| `tasks.cancel.validation-failed.json` | `POST /v1/tasks/{id}/cancel` 🔁 | AFMS-705 | 422 | galat 422: alasan kosong |  |
| `tasks.cancel.state-conflict.json` | `POST /v1/tasks/{id}/cancel` 🔁 | AFMS-705 | 409 | galat 409: status verified/cancelled |  |
| `tasks.reopen.200.json` | `POST /v1/tasks/{id}/reopen` 🔁 | AFMS-705 | 200 | Buka Lagi tugas Diverifikasi (date lampau → status turunan Terlambat) |  |
| `tasks.reopen.state-conflict.json` | `POST /v1/tasks/{id}/reopen` 🔁 | AFMS-705 | 409 | galat 409: status bukan completed/verified/cancelled |  |
| `tasks.create.201.json` | `POST /v1/tasks` 🔁 | AFMS-706 | 201 | Farm Manager membuat tugas dari Master Tugas (TUGAS-2026-11-0017, PIC Eko + pendamping Hendra) |  |
| `tasks.create.201-custom.json` | `POST /v1/tasks` 🔁 | AFMS-706 (P-05) | 201 | mode Tulis sendiri (source=custom; template null) |  |
| `tasks.create.validation-failed.json` | `POST /v1/tasks` 🔁 | AFMS-706 | 422 | galat validasi (jobdesk, tanggal, PIC kosong) |  |
| `tasks.create.validation-failed-custom.json` | `POST /v1/tasks` 🔁 | AFMS-706 (P-05) | 422 | galat validasi mode Tulis sendiri (nama kosong, blok tanpa kandang) |  |
| `tasks.create.forbidden.json` | `POST /v1/tasks` 🔁 | AFMS-706 | 403 | 403: ABK bukan pengelola tim |  |
| `tasks.update.200.json` | `PATCH /v1/tasks/{id}` | AFMS-706 (ubah) | 200 | Ubah Tugas: tanggal dan catatan (version bertambah) |  |
| `tasks.update.state-conflict.json` | `PATCH /v1/tasks/{id}` | AFMS-706 (ubah) | 409 | galat 409: status tidak dapat diubah |  |
| `tasks.update.stale-version.json` | `PATCH /v1/tasks/{id}` | AFMS-706 (ubah) | 409 | galat 409 stale_version |  |
| `tasks.update.validation-failed.json` | `PATCH /v1/tasks/{id}` | AFMS-706 (ubah) | 422 | galat validasi (catatan >500) |  |
| `tasks.update.forbidden.json` | `PATCH /v1/tasks/{id}` | AFMS-706 (ubah) | 403 | 403: bukan pengelola tim |  |
| `employee-transfers.list.json` | `GET /v1/employee-transfers` | AFMS-707 | 200 | terisi (8 perpindahan; tipe entry dikecualikan) |  |
| `employee-transfers.list.employee-dimas.json` | `GET /v1/employee-transfers` | AFMS-702 tab Perpindahan | 200 | riwayat Dimas termasuk entry (employee_id) | `employee_id=<Dimas>` |
| `employee-transfers.list.employee-unplaced.json` | `GET /v1/employee-transfers` | AFMS-702 tab Perpindahan | 200 | KOSONG: ABK belum ditempatkan (Joko) | `employee_id=<Joko>` |
| `employee-transfers.list.search-no-match.json` | `GET /v1/employee-transfers` | AFMS-707 | 200 | KOSONG KARENA SARINGAN (q=zzz) | `q=zzz` |
| `employee-transfers.list.empty.json` | `GET /v1/employee-transfers` | AFMS-707 | 200 | KOSONG BELUM ADA DATA: "Belum ada perpindahan" |  |
| `employee-transfers.list.error-forbidden.json` | `GET /v1/employee-transfers` | AFMS-707 | 403 | 403 (tanpa employee.view) |  |
| `employee-transfers.create.201.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 201 | sukses: pindah blok (type block ditentukan server) |  |
| `employee-transfers.create.201-combination.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 201 | sukses: kandang & shift berubah (combination) |  |
| `employee-transfers.create.validation-failed.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 422 | galat validasi lengkap |  |
| `employee-transfers.create.validation-failed-date.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 422 | galat: tanggal efektif sebelum perpindahan terakhir ABK |  |
| `employee-transfers.create.validation-failed-same.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 (P-07) | 422 | galat banner: tujuan sama dengan penempatan saat ini (tanpa fields) |  |
| `employee-transfers.create.state-conflict-inactive.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 409 | galat 409: ABK nonaktif |  |
| `employee-transfers.create.forbidden.json` | `POST /v1/employee-transfers` 🔁 | AFMS-708 | 403 | 403 tanpa employee.manage (ABK) |  |
| `performance.list.team-nov.json` | `GET /v1/performance` | AFMS-709 | 200 | Performa ABK (team), November (bulan terbaru; 6 ABK) |  |
| `performance.list.team-oct.json` | `GET /v1/performance` | AFMS-709 | 200 | Performa ABK (team), Oktober (7 ABK) | `month=2026-10` |
| `performance.list.self-nov.json` | `GET /v1/performance` | AFMS-709 | 200 | Performa Saya (ABK Dimas): satu baris, tanpa agregat tim |  |
| `performance.list.self-oct.json` | `GET /v1/performance` | AFMS-709 | 200 | Performa Saya, Oktober | `month=2026-10` |
| `performance.list.self-empty-month.json` | `GET /v1/performance` | AFMS-709 | 200 | KOSONG: Performa Saya pada bulan tanpa data | `month=2026-09` |
| `performance.list.search-no-match.json` | `GET /v1/performance` | AFMS-709 | 200 | KOSONG KARENA SARINGAN (q=zzz); agregat tidak mengikuti q | `q=zzz` |
| `performance.list.empty-month.json` | `GET /v1/performance` | AFMS-709 | 200 | KOSONG BELUM ADA DATA pada bulan yang dipilih | `month=2026-09` |
| `performance.list.error-bad-request.json` | `GET /v1/performance` | AFMS-709 | 400 | 400 month salah bentuk | `month=2026-13` |
| `performance.list.error-forbidden.json` | `GET /v1/performance` | AFMS-709 | 403 | 403 (tanpa performance.view, mis. Tim Cold Storage) |  |
| `performance.get.dimas-oct.manager.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 200 | Dimas, Oktober, Farm Manager: kpis + notes + add_note | `month=2026-10` |
| `performance.get.dimas-oct.self-abk.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 200 | Performa Saya (ABK): tanpa notes (field tidak ada), tanpa add_note | `month=2026-10` |
| `performance.get.dimas-nov.manager.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 200 | Dimas, November (bulan berjalan), notes kosong [] | `month=2026-11` |
| `performance.get.eko-oct.finance.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 200 | Finance (lingkup team tanpa performance.manage): skor ada, notes tidak dikirim | `month=2026-10` |
| `performance.get.not-found-other-self.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 404 | 404: ABK (lingkup self) meminta ABK lain |  |
| `performance.get.not-found-no-data.json` | `GET /v1/performance/{id}` | AFMS-710 / 709 (Performa Saya) | 404 | 404: tidak ada data pada month | `month=2026-09` |
| `performance.notes.create.201.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 201 | sukses: catatan baru paling atas; PerformanceDetail terbaru |  |
| `performance.notes.create.validation-failed.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 422 | galat: catatan dan nilai tambahan kosong |  |
| `performance.notes.create.validation-failed-range.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 422 | galat: bonus_score di luar 0–100 |  |
| `performance.notes.create.validation-failed-month.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 422 | galat: periode tidak punya data |  |
| `performance.notes.create.not-found.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 404 | 404 ABK tidak ada |  |
| `performance.notes.create.forbidden.json` | `POST /v1/performance/{id}/notes` 🔁 | AFMS-710 (P-08) | 403 | 403 tanpa performance.manage |  |
| `payrolls.list.json` | `GET /v1/payrolls` | AFMS-711 | 200 | Oktober 2026, peran Finance (payroll.manage): 7 ABK |  |
| `payrolls.list.farm-manager.json` | `GET /v1/payrolls` | AFMS-711 | 200 | Farm Manager (payroll.view saja): tanpa approve/pay |  |
| `payrolls.list.status-draft.json` | `GET /v1/payrolls` | AFMS-711 | 200 | chip Draft (summary tidak mengikuti status) | `month=2026-10&status=draft` |
| `payrolls.list.employee-dimas.json` | `GET /v1/payrolls` | AFMS-702 tab Gaji | 200 | riwayat gaji Dimas (semua bulan, -month; summary.month null) | `employee_id=<Dimas>` |
| `payrolls.list.empty-month.json` | `GET /v1/payrolls` | AFMS-711 | 200 | KOSONG: belum ada gaji pada bulan yang dipilih (dibuat lewat web) | `month=2026-11` |
| `payrolls.list.employee-no-payroll.json` | `GET /v1/payrolls` | AFMS-702 tab Gaji | 200 | KOSONG: ABK baru tanpa riwayat gaji (employee_id=Wahyu) | `employee_id=<ABK baru>` |
| `payrolls.list.error-forbidden-abk.json` | `GET /v1/payrolls` | AFMS-711 / tab Gaji | 403 | 403: ABK tidak pernah menerima data gaji (termasuk gajinya sendiri); tab Gaji tidak dirender |  |
| `payrolls.get.paid.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 200 | Dibayar (Dimas Okt 2026): view_slip |  |
| `payrolls.get.approved.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 200 | Disetujui (Eko): Finance boleh Bayar |  |
| `payrolls.get.draft.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 200 | Draft (Fajar): Finance boleh Setujui |  |
| `payrolls.get.draft.farm-manager.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 200 | Draft, Farm Manager: hanya lihat (allowed_actions kosong) |  |
| `payrolls.get.paid.farm-manager.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 200 | Dibayar, Farm Manager (Slip PDF boleh) |  |
| `payrolls.get.not-found.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 404 | galat 404 |  |
| `payrolls.get.error-forbidden-abk.json` | `GET /v1/payrolls/{id}` | AFMS-712 | 403 | 403 ABK |  |
| `payrolls.approve.200.json` | `POST /v1/payrolls/{id}/approve` 🔁 | AFMS-712 (P-09) | 200 | sukses: Draft → Disetujui |  |
| `payrolls.approve.state-conflict.json` | `POST /v1/payrolls/{id}/approve` 🔁 | AFMS-712 (P-09) | 409 | galat 409: status bukan draft |  |
| `payrolls.approve.stale-version.json` | `POST /v1/payrolls/{id}/approve` 🔁 | AFMS-712 (P-09) | 409 | galat 409 stale_version (angka berubah di web) |  |
| `payrolls.approve.forbidden.json` | `POST /v1/payrolls/{id}/approve` 🔁 | AFMS-712 (P-09) | 403 | 403 tanpa payroll.manage (Farm Manager) |  |
| `payrolls.pay.200.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 200 | sukses: Disetujui → Dibayar (slip dibuat; biaya sistem "Gaji ABK / Karyawan" diposting ke Biaya) |  |
| `payrolls.pay.validation-failed.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 422 | galat validasi: metode kosong + tanggal sebelum persetujuan |  |
| `payrolls.pay.validation-failed-future.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 422 | galat: tanggal bayar di masa depan |  |
| `payrolls.pay.period-closed.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 422 | galat period_closed (paid_date di periode CLOSED) |  |
| `payrolls.pay.state-conflict.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 409 | galat 409: status bukan approved |  |
| `payrolls.pay.stale-version.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 409 | galat 409 stale_version |  |
| `payrolls.pay.forbidden.json` | `POST /v1/payrolls/{id}/pay` 🔁 | AFMS-712 (P-09) | 403 | 403 tanpa payroll.manage |  |
| `reports.list.super-admin.json` | `GET /v1/reports` | AFMS-801 | 200 | Super Admin: 44 laporan termasuk Audit Trail (management identik) |  |
| `reports.list.finance.json` | `GET /v1/reports` | AFMS-801 | 200 | Finance: 43 laporan (tanpa Audit Trail) |  |
| `reports.list.farm-manager.json` | `GET /v1/reports` | AFMS-801 | 200 | Farm Manager (tanpa finance.view): 36 laporan — laporan money_only disembunyikan (lihat Asumsi; spesifikasi layar menyebut 43) |  |
| `reports.list.error-forbidden.json` | `GET /v1/reports` | AFMS-801 | 403 | 403 (ABK / Tim Cold Storage tanpa report.view) |  |
| `reports.get.invoices.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Laporan Invoice, Bulan Ini, 9 baris (bawaan: draft & batal disembunyikan), 1 invoice jatuh tempo | `period=this_month` |
| `reports.get.invoices.status-all.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | saringan Status = Semua (10 baris), chip saringan aktif | `period=this_month&status=all` |
| `reports.get.invoices.status-overdue.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | saringan Status = Jatuh Tempo (1 baris), chip aktif | `period=this_month&status=overdue` |
| `reports.get.invoices.this-week.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | periode Minggu Ini (9–13 Nov): 3 baris | `period=this_week` |
| `reports.get.invoices.empty.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | KOSONG: periode Hari Ini tanpa data ("Tidak ada data pada periode atau saringan ini"); totals null, KPI 0 | `period=today` |
| `reports.get.weighing-log.truncated.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Log Penimbangan, Tahun Ini: DIPOTONG 500 dari 1.284 baris (is_truncated, banner), PDF maks 400 baris | `period=this_year` |
| `reports.get.expenses.finance.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Laporan Biaya (hanya Finance/Management/Super Admin): 23 baris posted, total = summary daftar Biaya | `period=this_month` |
| `reports.get.expenses.error-not-found-farm-manager.json` | `GET /v1/reports/{id}` | AFMS-802 | 404 | 404: laporan money_only tidak diizinkan (Farm Manager) → diperlakukan tidak ada |  |
| `reports.get.feed-purchases.finance.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Pembelian Pakan, Finance: kolom harga & total ada | `period=this_month` |
| `reports.get.feed-purchases.farm-manager.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Pembelian Pakan, Farm Manager: kolom/total/KPI rupiah DIHILANGKAN (kolom, sel, totals, KPI) | `period=this_month` |
| `reports.get.audit-trail.management.json` | `GET /v1/reports/{id}` | AFMS-802 | 200 | Audit Trail (management/super-admin): export null → tombol Bagikan tidak tampil | `period=this_month` |
| `reports.get.audit-trail.error-not-found-finance.json` | `GET /v1/reports/{id}` | AFMS-802 | 404 | 404: Audit Trail untuk peran tanpa audit.view |  |
| `reports.get.error-not-found.json` | `GET /v1/reports/{id}` | AFMS-802 | 404 | 404: slug tidak dikenal |  |
| `reports.get.error-bad-request-filter.json` | `GET /v1/reports/{id}` | AFMS-802 | 400 | 400: parameter saringan bukan milik laporan | `pen_id=<id>` |
| `reports.get.error-bad-request-custom.json` | `GET /v1/reports/{id}` | AFMS-802 | 400 | 400: period=custom tanpa from/to | `period=custom` |
| `reports.get.error-forbidden.json` | `GET /v1/reports/{id}` | AFMS-802 | 403 | 403: tanpa report.view (ABK) |  |
| `reports.exports.201-pdf.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 201 | PDF Laporan Invoice (9 baris) |  |
| `reports.exports.201-xlsx.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 201 | Excel Laporan Invoice |  |
| `reports.exports.201-csv.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 201 | CSV Log Penimbangan (seluruh 1.284 baris, bukan 500) |  |
| `reports.exports.out-of-range-pdf.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 422 | galat 422 out_of_range: PDF Log Penimbangan > 400 baris |  |
| `reports.exports.validation-failed-format.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 422 | galat 422: format tidak didukung |  |
| `reports.exports.validation-failed-period.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 422 | galat 422: period=custom tanpa tanggal + saringan tak dikenal |  |
| `reports.exports.not-found-no-export.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 404 | galat 404: laporan tanpa ekspor (can_export=false, Audit Trail) |  |
| `reports.exports.forbidden.json` | `POST /v1/reports/{id}/exports` 🔁 | AFMS-802 (sheet Bagikan) | 403 | galat 403: tanpa report.view |  |
| `lookups.employees.json` | `GET /v1/lookups/employees` | AFMS-706 / 708 | 200 | ABK aktif (7) |  |
| `lookups.employees.include-inactive.json` | `GET /v1/lookups/employees` | AFMS-706 / 708 | 200 | include_inactive=true: Slamet disabled=true | `include_inactive=true` |
| `lookups.employees.exclude-ids.json` | `GET /v1/lookups/employees` | AFMS-706 | 200 | sheet Tambah Petugas: exclude_ids=<PIC Eko> | `exclude_ids=<Eko>` |
| `lookups.employees.search-no-match.json` | `GET /v1/lookups/employees` | AFMS-706 / 708 | 200 | KOSONG q=zzz | `q=zzz` |
| `lookups.positions.json` | `GET /v1/lookups/positions` | AFMS-703 | 200 | jabatan |  |
| `lookups.task-templates.json` | `GET /v1/lookups/task-templates` | AFMS-706 | 200 | Master Tugas aktif (7) |  |
| `lookups.task-templates.category-kebersihan.json` | `GET /v1/lookups/task-templates` | AFMS-706 | 200 | category_id=Kebersihan | `category_id=<Kebersihan>` |
| `lookups.task-templates.search-no-match.json` | `GET /v1/lookups/task-templates` | AFMS-706 | 200 | KOSONG q=zzz | `q=zzz` |
| `lookups.task-categories.json` | `GET /v1/lookups/task-categories` | AFMS-706 / 704 | 200 | kategori tugas (6) |  |
| `lookups.expense-categories.json` | `GET /v1/lookups/expense-categories` | AFMS-602 / 601 | 200 | kategori aktif (12; urutan master) |  |
| `lookups.expense-categories.group-operational.json` | `GET /v1/lookups/expense-categories` | AFMS-602 / 601 | 200 | group=operational | `group=operational` |
| `lookups.expense-categories.search-no-match.json` | `GET /v1/lookups/expense-categories` | AFMS-602 / 601 | 200 | KOSONG q=zzz | `q=zzz` |
| `lookups.expense-categories.error-forbidden.json` | `GET /v1/lookups/expense-categories` | AFMS-602 | 403 | 403 tanpa finance.view |  |
| `lookups.partners.json` | `GET /v1/lookups/partners` | AFMS-602 (field Mitra) | 200 | bawaan status=active (2 mitra) |  |
| `lookups.partners.status-settled.json` | `GET /v1/lookups/partners` | AFMS-602 (field Mitra) | 200 | status=settled | `status=settled` |
| `lookups.partners.search-no-match.json` | `GET /v1/lookups/partners` | AFMS-602 (field Mitra) | 200 | KOSONG q=zzz | `q=zzz` |
| `lookups.partners.error-forbidden.json` | `GET /v1/lookups/partners` | AFMS-602 (field Mitra) | 403 | 403 tanpa partner.view (field Mitra disembunyikan) |  |

## Asumsi

**Konsistensi antar-berkas (semua dicek skrip, lihat bagian Validasi)**
1. Total/summary cocok dengan isi: `expenses.list` (24 baris = halaman 1 + `page2`; total posted `33.350.000`; `groups` per kelompok), `revenues` (Nov: posted `41.450.000`, 10 posted + 1 void), `profitability` (pendapatan = total Pendapatan Nov, biaya = total Biaya Nov, kedua tab sama-sama menjumlah ke angka itu), `partners` (kewajiban `59.950.000`, ternak aktif = panjang daftar ternak, saldo ledger = kewajiban), `tasks` (16 tugas; ringkasan bulan 15 tidak termasuk 1 dibatalkan; 6+2+7 = 15), performa (agregat tim dihitung dari baris), gaji (total = pokok+insentif+lembur+bonus−potongan; biaya sistem `payroll-21/22` = gaji dibayar), laporan (`totals` = jumlah kolom; KPI = `totals`).
2. Penempatan ABK (`placement`) selalu = tujuan perpindahan terakhir ABK itu (`employee-transfers.list.employee-*`); skor performa di Detail ABK = skor di daftar Performa.
3. Laporan Biaya (`reports.get.expenses.finance`) memuat 23 baris posted dengan total yang sama dengan `expenses.list.summary.total_amount`.

**Selisih dari prototipe / dokumen (diputuskan di sini)**
4. Nama dalam prototipe (Agus, Rina, Joko, Dimas Hartono, Pak Dian, Slamet, Yayasan …) diganti dengan nama dari `_shared.json` (ABK Dimas Aryanto…Hendra Kusuma; Farm Manager Hadi Prasetyo; customer, supplier, mitra, kandang, blok, eartag dari `_shared`). Nama blok mengikuti `_shared` (`A1`; aplikasi merangkai "Blok A1"). `pic.name` = nama panggilan (`Dimas`), `assignees[].name` = nama lengkap.
5. ABK tambahan di rentang domain 06 (karena daftar ABK butuh 8 baris): Rina Wati `…050601`, Joko Prasetyo `…050602` (Tim cold storage, **belum ditempatkan**), Slamet Riyadi `…050603` (**nonaktif**); ABK hasil `POST` `…050604`, `…050605`. Hanya Dimas yang terhubung ke akun login (sesuai `_shared`; prototipe menulis 2 akun). Jabatan: `…050501` ABK kandang, `…050502` Tim cold storage.
6. Tanggal diseragamkan agar tidak melampaui "sekarang": perpindahan Dimas 10 Nov (prototipe 17 Nov), catatan manajer 5 Nov (prototipe 15 Nov), pembayaran gaji Okt 3 Nov dan biaya gajinya bertanggal 3 Nov (prototipe: 12 Nov).
7. **Mitra**: skema `_shared` `titipan` → `custody`, `kerja_sama` → `profit_sharing`. Pak Yusuf (custody, Kandang 2, 10 ekor), Pak Hasan (profit_sharing 60 : 40, Kandang 1 dan 3, 12 ekor), Ibu Ratna `…050301` (`settled`, tanpa ternak). Ternak mitra = 22 dari 44 eartag di `_shared` (`DMB-0090…`); domain 02 perlu tahu bahwa eartag tersebut dimiliki mitra bila memodelkan kepemilikan. `share_ratio.first` diasumsikan pihak farm (kontrak 60 : 40).
8. **Invoice** diselaraskan dengan domain 05 (`05-penjualan/invoices.list.json`): `invoice.id`/`number` di `revenues.*` memakai ID domain 05 (`…040501–040516`), dan Laporan Invoice (`reports.get.invoices*`) memakai nomor, tanggal, jatuh tempo, total, dan terbayar yang sama (dicek skrip untuk 9–10 invoice November). Customer non-`_shared` di domain 05 (RM Sate Barokah, Catering Amanah, Yayasan Dompet Peduli, Toko Pupuk Subur) dipakai sebagai teks (`party_name`/kolom Customer) tanpa ID. Pendapatan lahir per invoice terbit; invoice batal (INV-2026-11-0005) → `REV` berstatus `void`; satu baris `void` manual Oktober (`Pemasukan lain`). Tidak memakai LOT domain 04.
9. **Biaya sistem**: `source_ref` `animal-purchase-N` (4 pembelian ternak non-mitra: `DMB-0104`, `DMB-0120`, `DMB-0112`, `DMB-0121`; supplier `3001/3002`), `feed-tx-41/45/48` (supplier `3003`), `slaughter-12`, `payroll-21/22`. Nomor transaksi ini perlu diselaraskan bila domain 02/03/04 menampilkan transaksi sumbernya.
10. **Performa**: bobot KPI 40/30/30 dan `points = round(weight × nilai ÷ 100)`; skor = jumlah poin (angka prototipe 40/25/25 tidak menjumlah 100 dan poinnya tidak proporsional; skor Dimas Oktober tetap **86**). `score_tone`: ≥ 80 `success`, ≥ 60 `warning`, selain itu `danger` (ambang sebenarnya di server). `bonus_score` tidak memengaruhi skor di dummy (rumus belum diputuskan, kontrak §6 no. 6); catatan contoh bernilai `null`. Kehadiran shift Okt 22–27 dari 27 dan Nov 12–13 dari 13 adalah angka rekaan. Data November dihitung dari daftar tugas (PIC + pendamping), sehingga rendah.
11. **Gaji**: `payrolls.list` bulan Oktober 7 ABK (2 dibayar, 2 disetujui, 3 draft); `approved_count` hanya status `approved` (prototipe menulis "2 disetujui" yang menghitung disetujui + dibayar). Persetujuan Oktober tercatat oleh Super Admin (`approved_by_name: Rahmat Hidayat`) karena Farm Manager hanya `payroll.view` (kontrak §6 no. 7), dibayar Sarah Wulandari. Dimas punya riwayat 3 bulan (Agt draft, Sep dibayar, Okt dibayar). Aksi `approve`/`pay` hanya untuk Finance; Farm Manager hanya `view_slip`.
12. **Laporan**: katalog 44 slug dengan judul/keterangan dari prototipe. Super Admin dan Management 44 (Audit Trail `can_export:false` → `export:null` di hasil), Finance 43, **Farm Manager 36**: laporan `money_only` (`payments`, `receivables-aging`, `expenses`, `revenues`, `profit-loss`, `profit-loss-batch-history`, `partner-settlements`) disembunyikan (kontrak §6 no. 2; spesifikasi layar menyebut 43). Per-laporan `key` kolom, nama KPI, dan isi laporan selain Invoice dan Log Penimbangan (Biaya, Pembelian Pakan, Audit Trail) adalah rancangan dummy karena kontrak tidak mendefinisikannya; label dari prototipe. Log Penimbangan: 1.284 baris dibangkitkan deterministik dari 44 eartag `_shared`, hanya 500 pertama dikirim (`totals`/KPI mencakup 1.284), batas PDF 400. Slug lookup saringan (`pens`, `blocks`, `weighing-sessions`, `customers`, `suppliers`) milik modul lain.
13. **Profitabilitas**: alokasi pendapatan per kandang/produk adalah angka tetap (tidak dapat diturunkan dari invoice dummy); biaya per kandang diturunkan dari `allocation.pen` biaya. Baris `Tanpa kandang (umum)` sengaja **rugi** (margin −71,5 %) untuk menguji warna merah/nilai negatif.
14. **Tugas**: tugas "terlambat" turunan dari `date` < 2026-11-13; 16 tugas, `mine_open_count` Dimas = 5; pengguna Farm Manager tidak terhubung ke Data ABK sehingga `scope=mine` kosong (`tasks.list.mine-unlinked`). Foto bukti URL bertanda tangan dummy `files.example.test`. Aksi respon memakai tugas yang ada tetapi bersifat skenario terpisah (tidak berantai satu sama lain).
15. Detail ABK menunjukkan field per peran: Farm Manager (semua), Finance (ada `salary`, tanpa `phone`/`notes`), ABK sendiri (`phone`, skor; tanpa `salary`/`notes`), ABK lain (tanpa `phone`/`notes`/`salary`/`performance_score`). Daftar ABK, perpindahan, tugas, dan Performa tidak memuat rupiah untuk peran mana pun.
16. Skenario berantai hanya di `expenses`: `create.201` = `BIAYA-2026-11-0025`, `create.201-eartag` = `0026`; `update.200` mengubah `BIAYA-2026-11-0024` (nomor tidak berubah). Respons POST/PATCH lain adalah skenario terpisah terhadap keadaan dasar.

## ID yang dipakai domain lain

- **Memakai `_shared.json`**: pengguna `…010–015`; kandang `…101–103`; blok `…201–224`; ternak `…1001–1044` (4 dibeli di Biaya, 22 milik mitra, 44 di Log Penimbangan); customer `…2001–2006`; supplier `…3001–3003`; mitra `…4001/4002`; ABK `…5001–5005`.
- **Dipakai dari domain 05**: ID & nomor invoice `…040501–040516` (di `revenues.*`).
- **Entitas baru domain 06 (rentang 50000–59999)**:
  - kategori biaya `…050001–050012`; biaya `…050101–050126` (`BIAYA-2026-11-0001…0026`; sumber `animal-purchase-*`, `feed-tx-*`, `slaughter-12`, `payroll-21/22` perlu diselaraskan bila domain lain menampilkan transaksi sumbernya);
  - pendapatan `…050200–050232`; invoice **tidak dibuat di sini** (memakai ID domain 05 `…040501–040516`);
  - mitra Ibu Ratna `…050301`; kontrak `…050351–050355`; ledger `…050400–050413`;
  - jabatan `…050501/2`; ABK `…050601–050605`;
  - tugas `…050701–050718` (`TUGAS-2026-11-0001…0018`); master tugas `…050750–050756`; kategori tugas `…050781–050786`;
  - perpindahan `…050800–050831`; gaji `…050901–050911`; catatan performa `…051001–051003`; `request_id` `…059001+`.
- LOT domain 04 (30001–30008) **tidak dipakai**.

## Validasi

Skrip (Node) memeriksa: semua berkas JSON valid; seluruh UUID bernilai murni berada di `_shared.json`, daftar invoice domain 05, atau rentang 50000–59999 (nomor invoice dicocokkan dengan domain 05); nama `{id,name}` selaras `_shared`; amplop daftar (`page.total/has_more/next_cursor`) dan galat (`code/message/request_id`, `fields[].code` baku); total/summary vs isi daftar (lihat Asumsi 1–3); uang dan bobot bilangan bulat; tahun 2026 dan format waktu `+07:00`; tidak ada cap waktu melewati 2026-11-13 10.42; peran tanpa izin tidak menerima field rupiah/`salary`/`notes`/`phone`. Hasil terakhir: lihat laporan akhir pembuat (semua lulus).
