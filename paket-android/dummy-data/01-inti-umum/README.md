# Dummy data 01 — Inti & Umum

Data contoh (fiktif) untuk `FakeRepository` domain **01 Inti & Umum**. Kontrak: `afms-api/docs/endpoints/01-inti-umum.md` + `afms-api/docs/API-CONVENTIONS.md`. Tiap berkas = **badan respons HTTP persis** (`{"data":…}`, `{"data":[…],"page":…}`, atau `{"error":…}`). Status HTTP, header (`Retry-After`, `Idempotent-Replayed`), dan respons tanpa badan (`204`) dicatat di kolom Varian, bukan di berkas.

Aturan data: uang = int64 rupiah; bobot = int64 gram; tanggal `YYYY-MM-DD`; waktu RFC 3339 `+07:00`; "sekarang" dummy = **2026-11-25T14:30:00+07:00** (Rabu). Field uang (💰) **dihilangkan** (bukan null/0) untuk peran tanpa `finance.view`/izin terkait. Token = string jelas-dummy (`dummy-access-token-…`).

Berkas: **141** (semua valid JSON).

## Peran → pengguna → beranda

| Peran (`role_code`) | Pengguna (_shared) | `display_name` | Varian beranda | Catatan |
|---|---|---|---|---|
| `super_admin` | Rahmat Hidayat (…0010) | Pak Rahmat | `super_admin` | **2 farm** (Boyolali + farm kedua) |
| `farm_manager` | Hadi Prasetyo (…0011) | Pak Hadi | `manager` | tanpa rupiah |
| `abk` | Dimas Aryanto (…0012) | Dimas | `staff` | Kandang 1 · Blok K1-A1 · Pagi (employee …5001); tanpa Kelola di Web |
| `finance` | Sarah Wulandari (…0013) | Bu Sarah | `finance` | |
| `cold_storage` | Yusuf Maulana (…0014) | Yusuf | `cold_storage` | tanpa `scan.use`, tanpa rupiah |
| `management` | Ahmad Fauzi (…0015) | Pak Ahmad | `manager` | lihat-saja, rupiah ada |
| `auditor` | Indra Kusuma (**baru**, …7001) | Pak Indra | `manager` | lihat-saja, tanpa rupiah, tanpa Aksi Cepat |

Di _shared.json peran ditulis `manager`/`staff`; di berkas ini dipakai enum API (`farm_manager`/`abk`, dok. §3.1).

## Daftar berkas

| Berkas | Method + path | Layar | Varian / HTTP |
|---|---|---|---|
| `auth.login.ok.json` | `POST /v1/auth/login` | AFMS-002 | 200 · Farm Manager (1 farm → langsung beranda) |
| `auth.login.ok.multi-farm.json` | `POST /v1/auth/login` | AFMS-002 → AFMS-013 | 200 · Super Admin (2 farm → Pilih Farm) |
| `auth.login.ok.abk.json` | `POST /v1/auth/login` | AFMS-002 | 200 · ABK (tanpa Kelola di Web, employee terhubung) |
| `auth.login.401.json` | `POST /v1/auth/login` | AFMS-002 (state salah) | 401 invalid_credentials |
| `auth.login.403-nonaktif.json` | `POST /v1/auth/login` | AFMS-002 (state nonaktif) | 403 account_inactive |
| `auth.login.429.json` | `POST /v1/auth/login` | AFMS-002 (state dibatasi) | 429 rate_limited (header `Retry-After: 60`) |
| `auth.login.422.json` | `POST /v1/auth/login` | AFMS-002 | 422 field kosong |
| `auth.login.422-email-format.json` | `POST /v1/auth/login` | AFMS-002 | 422 format email salah |
| `auth.refresh.ok.json` | `POST /v1/auth/refresh` | AFMS-001, AFMS-014 | 200 TokenPair (tanpa user) |
| `auth.refresh.401.json` | `POST /v1/auth/refresh` | AFMS-014 (sesi) | 401 token kedaluwarsa / sudah dirotasi |
| `auth.refresh.403.json` | `POST /v1/auth/refresh` | AFMS-014 | 403 akun dinonaktifkan sejak login |
| `me.get.super-admin.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · Super Admin (2 farm) |
| `me.get.farm-manager.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · Farm Manager |
| `me.get.abk.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · ABK / Anak Kandang |
| `me.get.finance.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · Finance / Admin |
| `me.get.cold-storage.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · Tim Cold Storage |
| `me.get.management.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · CEO / Management |
| `me.get.auditor.json` | `GET /v1/me` | AFMS-001, AFMS-002, AFMS-901 | 200 · Auditor |
| `me.get.abk.unlinked.json` | `GET /v1/me` | AFMS-006 (belum-terhubung) | 200 · ABK dengan `employee: null` |
| `me.get.401.json` | `GET /v1/me` | AFMS-001, AFMS-014 | 401 |
| `me.get.403-inactive.json` | `GET /v1/me` | AFMS-014 | 403 · akses dicabut (farms kosong) |
| `me.update.ok.json` | `PATCH /v1/me` | AFMS-902 | 200 · nama & telepon diubah, `version` naik |
| `me.update.ok.language-en.json` | `PATCH /v1/me` | AFMS-904 | 200 · `{version, language:"en"}` |
| `me.update.422.json` | `PATCH /v1/me` | AFMS-902 (state salah) | 422 |
| `me.update.409-stale.json` | `PATCH /v1/me` | AFMS-902 | 409 stale_version |
| `me.update.400-email.json` | `PATCH /v1/me` | AFMS-902 | 400 · body memuat `email` |
| `me.password.422-wrong-current.json` | `POST /v1/me/password` | AFMS-903 (state salah) | 422 password saat ini salah |
| `me.password.422-required.json` | `POST /v1/me/password` | AFMS-903 | 422 kosong / terlalu pendek |
| `me.password.422-same.json` | `POST /v1/me/password` | AFMS-903 | 422 sama dengan password lama |
| `me.password.429.json` | `POST /v1/me/password` | AFMS-903 | 429 |
| `farms.list.json` | `GET /v1/farms` | AFMS-013 | 200 · 2 farm (Super Admin) |
| `farms.list.single.json` | `GET /v1/farms` | AFMS-013 | 200 · 1 farm |
| `web-links.list.json` | `GET /v1/web-links` | AFMS-906 | 200 · Super Admin (7 tombol aktif) |
| `web-links.list.farm-manager.json` | `GET /v1/web-links` | AFMS-906 | 200 · Farm Manager |
| `web-links.list.finance.json` | `GET /v1/web-links` | AFMS-906 | 200 · Finance / Admin |
| `web-links.list.management.json` | `GET /v1/web-links` | AFMS-906 | 200 · CEO / Management |
| `web-links.list.403.json` | `GET /v1/web-links` | AFMS-906 | 403 · ABK (`can_manage_on_web=false`) |
| `meta.get.json` | `GET /v1/meta` | AFMS-001, AFMS-014 | 200 · tanpa token (tanpa `admin_contact`) |
| `meta.get.authenticated.json` | `GET /v1/meta` | AFMS-905 | 200 · token + `X-Farm-Id` (dengan `admin_contact`) |
| `meta.get.maintenance.json` | `GET /v1/meta` | AFMS-001 → AFMS-014 (pemeliharaan) | 200 · `maintenance.is_active=true` |
| `meta.get.upgrade-required.json` | `GET /v1/meta` | AFMS-001 → AFMS-014 (perbarui) | 200 · versi klien 1.0.0 < `min_version` |
| `health.get.ok.json` | `GET /v1/health` | — | 200 |
| `health.get.503.json` | `GET /v1/health` | — | 503 (bukan amplop galat) |
| `errors.400.bad-request.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 400 bad_request (banner) |
| `errors.401.unauthenticated.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 401 → coba refresh sekali → StatusScreen `sesi` |
| `errors.403.forbidden.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 403 → StatusScreen `akses` |
| `errors.403.farm-forbidden.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 403 → StatusScreen `akses` |
| `errors.404.not-found.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 404 → StatusScreen `tidak-ditemukan` |
| `errors.426.upgrade-required.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 426 → StatusScreen `perbarui` |
| `errors.429.rate-limited.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 429 (`Retry-After`) |
| `errors.500.internal.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 500 → StatusScreen `server` |
| `errors.503.maintenance.json` | `(semua) galat global KONV §6 / dok. §4.1` | AFMS-014 | 503 → StatusScreen `pemeliharaan` (`Retry-After`) |
| `menu.get.super-admin.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · Super Admin |
| `menu.get.farm-manager.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · Farm Manager |
| `menu.get.abk.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · ABK / Anak Kandang |
| `menu.get.finance.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · Finance / Admin |
| `menu.get.cold-storage.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · Tim Cold Storage |
| `menu.get.management.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · CEO / Management |
| `menu.get.auditor.json` | `GET /v1/menu` | AFMS-007, AFMS-008 | 200 · Auditor |
| `home.get.manager.json` | `GET /v1/home` | AFMS-004 | 200 · Farm Manager (tanpa rupiah) |
| `home.get.management.json` | `GET /v1/home` | AFMS-004 | 200 · Management (seksi Penjualan & Keuangan, hanya Scan QR) |
| `home.get.auditor.json` | `GET /v1/home` | AFMS-004 | 200 · Auditor (tanpa Aksi Cepat, tanpa rupiah) |
| `home.get.finance.json` | `GET /v1/home` | AFMS-005 | 200 · Finance, `period=this_month` (bawaan) |
| `home.get.finance.beres.json` | `GET /v1/home` | AFMS-005 (beres) | 200 · `attention.total=0`, tidak ada invoice jatuh tempo |
| `home.get.finance.period-today.json` | `GET /v1/home?period=today` | AFMS-005 | 200 · chip Hari Ini |
| `home.get.finance.period-this-week.json` | `GET /v1/home?period=this_week` | AFMS-005 | 200 · chip Minggu Ini |
| `home.get.finance.period-this-year.json` | `GET /v1/home?period=this_year` | AFMS-005 | 200 · chip Tahun Ini |
| `home.get.super-admin.json` | `GET /v1/home` | AFMS-003 | 200 · Super Admin (6 butir perhatian) |
| `home.get.super-admin.baik.json` | `GET /v1/home` | AFMS-003 (baik) | 200 · `attention.total=0`, notifikasi 0 |
| `home.get.staff.json` | `GET /v1/home` | AFMS-006 | 200 · ABK terhubung (Kandang 1 · Blok A1 · Pagi), tanpa rupiah |
| `home.get.staff.no-tasks.json` | `GET /v1/home` | AFMS-006 (tanpa-tugas) | 200 · `tasks_today.total_count=0` |
| `home.get.staff.unlinked.json` | `GET /v1/home` | AFMS-006 (belum-terhubung) | 200 · `placement=null`, `scope=farm` |
| `home.get.cold-storage.json` | `GET /v1/home` | P-12 | 200 · Tim Cold Storage (5 butir perhatian) |
| `home.get.cold-storage.baik.json` | `GET /v1/home` | P-12 (baik) | 200 · `attention.total=0` |
| `home.get.403.json` | `GET /v1/home` | AFMS-014 (akses) | 403 · tanpa `dashboard.view` |
| `home.get.400-period.json` | `GET /v1/home?period=quarterly` | — | 400 |
| `scan.resolve.ok.json` | `GET /v1/scan/resolve?code=K2-A1` | AFMS-010 | 200 · blok terisi |
| `scan.resolve.full.json` | `GET /v1/scan/resolve?code=K3-A1` | AFMS-010 (penuh) | 200 · `is_full=true` (fixture state; lihat Asumsi) |
| `scan.resolve.empty.json` | `GET /v1/scan/resolve?code=K3-B2` | AFMS-010 (kosong) | 200 · blok kosong (fixture state; lihat Asumsi) |
| `scan.resolve.404.json` | `GET /v1/scan/resolve?code=TAG-7781&source=camera` | AFMS-009 (tidak-dikenali) | 404 · `source=camera` |
| `scan.resolve.404-manual.json` | `GET /v1/scan/resolve?code=K2-A9&source=manual` | AFMS-009 (ketik-salah) | 404 · `source=manual` |
| `scan.resolve.422.json` | `GET /v1/scan/resolve?code=` | AFMS-009 (ketik-salah) | 422 |
| `scan.resolve.403.json` | `GET /v1/scan/resolve` | AFMS-014 (akses) | 403 · tanpa `scan.use` (Cold Storage, Auditor) |
| `search.global.json` | `GET /v1/search?q=014` | AFMS-011 | 200 · Super Admin, 6 cakupan |
| `search.global.finance.json` | `GET /v1/search?q=014` | AFMS-011 | 200 · Finance (5 grup, tanpa Karkas, invoice + rupiah) |
| `search.global.farm-manager.json` | `GET /v1/search?q=014` | AFMS-011 | 200 · Farm Manager (5 grup, tanpa Invoice) |
| `search.global.abk.json` | `GET /v1/search?q=014` | AFMS-011 | 200 · ABK (hanya Ternak, tanpa rupiah) |
| `search.global.name.json` | `GET /v1/search?q=pak` | AFMS-011 (nama) | 200 · hasil Customer + Mitra |
| `search.global.livestock-status.json` | `GET /v1/search?q=dmb-00` | AFMS-011 | 200 · lencana Terjual Hidup / Mati / Aktif, `total` > butir tampil |
| `search.global.empty.json` | `GET /v1/search?q=DMB-9999` | AFMS-011 (kosong) | 200 · `total=0`, `groups=[]` |
| `search.global.422.json` | `GET /v1/search?q=0` | AFMS-011 | 422 · `q` < 2 karakter |
| `notifications.list.json` | `GET /v1/notifications` | AFMS-012 | 200 · Super Admin (7 notifikasi, 5 belum dibaca) |
| `notifications.list.farm-manager.json` | `GET /v1/notifications` | AFMS-012 | 200 · Farm Manager (tanpa invoice, tanpa rupiah) |
| `notifications.list.finance.json` | `GET /v1/notifications` | AFMS-012 | 200 · Finance (invoice + variance tanpa `target`) |
| `notifications.list.abk.json` | `GET /v1/notifications` | AFMS-012 (ABK) | 200 · ABK (tanpa invoice/variance/rupiah) |
| `notifications.list.management.json` | `GET /v1/notifications` | AFMS-012 | 200 · Management (dengan rupiah) |
| `notifications.list.unread.json` | `GET /v1/notifications?filter=unread` | AFMS-012 (belum) | 200 · chip Belum dibaca · 5 |
| `notifications.list.unread-empty.json` | `GET /v1/notifications?filter=unread` | AFMS-012 (Semua sudah dibaca) | 200 · kosong, `unread_count=0` |
| `notifications.list.empty.json` | `GET /v1/notifications` | AFMS-012 (kosong) | 200 · Belum ada notifikasi (mis. Tim Cold Storage) |
| `notifications.list.paged-1.json` | `GET /v1/notifications?limit=3` | AFMS-012 (paging) | 200 · halaman 1 |
| `notifications.list.paged-2.json` | `GET /v1/notifications?limit=3&cursor=dummy-cursor-notif-3` | AFMS-012 (paging) | 200 · halaman 2 |
| `notifications.list.paged-3.json` | `GET /v1/notifications?limit=3&cursor=dummy-cursor-notif-6` | AFMS-012 (paging) | 200 · halaman terakhir |
| `notifications.unread-count.json` | `GET /v1/notifications/unread-count` | AFMS-003–006, P-12, AFMS-901 | 200 · Super Admin |
| `notifications.unread-count.abk.json` | `GET /v1/notifications/unread-count` | AFMS-006, AFMS-901 | 200 · ABK |
| `notifications.unread-count.zero.json` | `GET /v1/notifications/unread-count` | AFMS-901 | 200 · lencana disembunyikan |
| `notifications.mark-read.404.json` | `POST /v1/notifications/{id}/read` | AFMS-012 | 404 (sukses = 204 tanpa badan) |
| `notifications.read-all.json` | `POST /v1/notifications/read-all` | AFMS-012 | 200 |
| `notifications.read-all.zero.json` | `POST /v1/notifications/read-all` | AFMS-012 | 200 · tidak ada yang ditandai |
| `documents.get.invoice.json` | `GET /v1/documents/invoice/{id}` | AFMS-015 (invoice) | 200 ready |
| `documents.get.weighing-note.json` | `GET /v1/documents/weighing-note/{id}` | AFMS-015 (nota timbang) | 200 ready |
| `documents.get.receipt.json` | `GET /v1/documents/receipt/{id}` | AFMS-015 (kwitansi) | 200 ready |
| `documents.get.delivery-note.json` | `GET /v1/documents/delivery-note/{id}` | AFMS-015 (surat jalan, 2 halaman) | 200 ready |
| `documents.get.payroll-slip.json` | `GET /v1/documents/payroll-slip/{id}` | AFMS-015, P-09 (slip gaji) | 200 ready |
| `documents.get.processing.json` | `GET /v1/documents/invoice/{id}` | AFMS-015 (memuat) | 202 · `Retry-After: 2` |
| `documents.get.404.json` | `GET /v1/documents/{type}/{id}` | AFMS-014 | 404 |
| `documents.get.403.json` | `GET /v1/documents/{type}/{id}` | AFMS-014 | 403 · mis. ABK |
| `documents.get.409-not-ready.json` | `GET /v1/documents/payroll-slip/{id}` | AFMS-015 / P-09 | 409 · slip sebelum gaji dibayar |
| `documents.get.500.json` | `GET /v1/documents/invoice/{id}` | AFMS-015 (gagal) | 500 · PDF gagal dibuat |
| `uploads.create.201.json` | `POST /v1/uploads` | form berfoto | 201 · gambar JPEG |
| `uploads.create.201-pdf.json` | `POST /v1/uploads` | AFMS-517, AFMS-102 (Dokumen) | 201 · PDF |
| `uploads.create.201-png.json` | `POST /v1/uploads` | form berfoto | 201 · PNG |
| `uploads.create.422-type.json` | `POST /v1/uploads` | form berfoto | 422 jenis berkas |
| `uploads.create.422-size.json` | `POST /v1/uploads` | form berfoto | 422 ukuran |
| `uploads.create.422-required.json` | `POST /v1/uploads` | form berfoto | 422 file/purpose kosong |
| `uploads.create.403.json` | `POST /v1/uploads` | form berfoto | 403 · tanpa izin `purpose` |
| `lookups.pens.json` | `GET /v1/lookups/pens` | P-02 | 200 · sheet pemilih kandang |
| `lookups.pens.by-ids.json` | `GET /v1/lookups/pens?ids={id}` | P-02 (form ubah) | 200 · label butir terpilih |
| `lookups.pens.paged-1.json` | `GET /v1/lookups/pens?limit=2` | P-02 (paging) | 200 · halaman 1 |
| `lookups.pens.paged-2.json` | `GET /v1/lookups/pens?limit=2&cursor=dummy-cursor-pens-2` | P-02 (paging) | 200 · halaman terakhir |
| `lookups.pens.empty-search.json` | `GET /v1/lookups/pens?q=zzz` | P-02 (Tidak ada pilihan yang cocok) | 200 · kosong karena `q` |
| `lookups.blocks.json` | `GET /v1/lookups/blocks?pen_id=01930000-0000-7000-8000-000000000101` | P-02 | 200 · saringan induk-anak `pen_id` |
| `lookups.blocks.disabled.json` | `GET /v1/lookups/blocks?pen_id=01930000-0000-7000-8000-000000000102` | P-02 (butir redup) | 200 · `disabled=true` |
| `lookups.customers.json` | `GET /v1/lookups/customers` | P-02 | 200 |
| `lookups.employees.json` | `GET /v1/lookups/employees` | P-02 | 200 |
| `lookups.partners.json` | `GET /v1/lookups/partners` | P-02 | 200 |
| `lookups.warehouses.json` | `GET /v1/lookups/warehouses` | P-02 | 200 |
| `lookups.shifts.json` | `GET /v1/lookups/shifts` | P-02 (statis, id = kunci) | 200 |
| `lookups.payment-methods.json` | `GET /v1/lookups/payment-methods` | P-02 (statis) | 200 |
| `lookups.unknown.404.json` | `GET /v1/lookups/{name tak terdaftar}` | P-02 | 404 |
| `lookups.forbidden.403.json` | `GET /v1/lookups/customers` | P-02 | 403 · tanpa izin minimum lookup |
| `lookups.bad-filter.400.json` | `GET /v1/lookups/pens?foo=1` | P-02 | 400 |

Respons tanpa badan (tidak ada berkas): `POST /v1/auth/logout` 204 · `POST /v1/me/password` 204 · `POST /v1/notifications/{id}/read` 204.

## Asumsi

1. **"Sekarang" dummy = 2026-11-25 14:30 (+07:00)**; semua "terlambat N hari", "hari ini/kemarin" dihitung dari tanggal ini (jatuh tempo 6 Nov → terlambat 19 hari; 10 Nov → 15 hari). Angka prototipe (mis. "terlambat 7 hari") disesuaikan.
2. **Nama & data mengikuti _shared.json, bukan prototipe**: pengguna (Rahmat/Hadi/Dimas/…), customer (PT Aqiqah Berkah Nusantara, CV Daging Segar Jogja, Bu Tini, …), ABK, gudang (Cold Storage Utama, Chiller Cadangan), kapasitas kandang (48/48/32) dan blok (maks. 12/12/8). Nama prototipe (Pak Dian, Agus, Aqiqah Berkah, RM Sate Barokah, Chiller 1, kapasitas blok 30) **tidak dipakai**. Sapaan `display_name` diturunkan dari nama depan + sapaan (P-7).
3. **Populasi mengikuti 44 ternak di _shared**: 16 / 16 / 12 ekor di Kandang 1 / 2 / 3 → aktif 44, blok K2-A1 = 4 ekor (4 jantan). Karena itu tidak ada kandang ≥ 80 %, sehingga butir `pen_almost_full` **tidak** muncul di beranda dan notifikasi (prototipe memuatnya). Angka sakit 4 · karantina 3 · belum ditimbang 6 dan angka ABK (Kandang 1: 2 · 1 · 3) adalah karangan yang konsisten.
4. **Fixture state** `scan.resolve.full.json` (K3-A1 8/8) dan `scan.resolve.empty.json` (K3-B2 0/8) sengaja **tidak** konsisten dengan jumlah ternak _shared — hanya untuk menguji state `Penuh`/`Kosong`.
5. **Farm kedua**: prototipe hanya memuat placeholder `[NAMA FARM KEDUA]`/`[LOKASI]`. Dummy: `Alfatihah Farm Cabang Contoh` · `short_name` `Cabang` · `location` `Lokasi contoh (diisi dari data)` (ID _shared …0002). Hanya Super Admin terdaftar di dua farm; peran lain satu farm. Izin farm kedua dianggap sama.
6. **Izin peran tak terdefinisi (P-1)**: `management` = semua `*.view` relevan + `finance.view`, `scan.use`, `audit.view`, tanpa `*.manage`. `auditor` = `*.view` operasional tanpa rupiah (`finance/invoice/payment/sales/payroll.view`) dan tanpa `scan.use`. `cold_storage` = `dashboard.view`, `inventory.*`, `shipment.*`. Daftar resmi menunggu produk.
7. **Sheet Aksi Cepat (`menu.quick_actions.actions`)**: pemetaan literal §3.6 akan memberi Farm Manager/Management aksi tambahan (cold storage, tugas). Agar sesuai matriks spesifikasi: super-admin 12, farm-manager 9, abk 8, finance 3 (hasil pemetaan literal), **management & auditor `[]`** (management hanya tombol Scan QR; auditor tanpa tombol tengah → `bottom_nav.center = none`), **cold-storage 4 aksi cold storage** (tanpa Scan QR). Aksi cold storage hanya untuk Tim Cold Storage.
8. **`frequent`**: Finance → `sales_orders, invoices, payments, expenses`; peran lain `weighing, feeding, pens, tasks` disaring izin (Tim Cold Storage `[]`). Management memakai set non-keuangan.
9. **Butir Perlu Perhatian per varian** (dok. §3.5, P-4): super_admin = invoice jatuh tempo, tugas terlambat, stok di bawah minimum, belum ditimbang, pembelian belum dibayar, persetujuan (6; "persetujuan" tanpa `target`/`subtitle` karena ⚠ belum didefinisikan; hanya `*`). manager = tugas terlambat, stok menipis, selisih serah terima, belum ditimbang (+ invoice jatuh tempo bila `invoice.view` → Management). finance = 4 butir prototipe. staff = `{total:0, items:[]}`. cold_storage = 5 butir P-12 (batch `POTONG-2026-11-0003`). Format "Rp 9,8 jt" dirender server dan dihapus (subjudul `null`) tanpa `finance.view`.
10. **`Target.params`** (belum diselaraskan modul pemilik): `{"status":"overdue"}`, `{"filter":"low"}`, `{"tab":"unweighed"}`, `{"tab":"weight"}`, `{"status":"draft"}`, `{"status":"not_departed"|"expired"|"near_expiry"}`.
11. **Notifikasi**: tingkat semua `warning` kecuali `livestock_death` = `important` (prototipe menampilkan "Peringatan"; menimpa dugaan ⚠ di §3.10). Notifikasi `handover_variance` untuk Finance **tanpa `target`** karena Finance tak punya `handover.view`. Status baca per pengguna (set berbeda per peran). Kematian memakai eartag **DMB-0075** (bukan DMB-0098 prototipe, karena DMB-0098 aktif di _shared); sakit = DMB-0167 (K1-A2); bobot janggal = DMB-0142 (30,0 kg = bobot terakhir _shared).
12. **Pencarian**: `customer_type` memakai enum modul 05 (`corporate`/`retail`; perusahaan → corporate, perorangan → retail). Ternak memakai enum modul 02 (`male`/`female`, `active`/`sold_alive`/`dead`). `grade` karkas `A` (enum modul 04 belum ditemukan). `sex` DMB-0142 = `female` mengikuti _shared (prototipe: Jantan). `scopes` selalu dikirim.
13. **Dokumen**: `url` = `https://files.afms.test/signed/…?sig=dummy-signature` (tidak nyata); nama berkas slip gaji `Slip-Gaji-{Nama-Dipisah-Strip}-{YYYY-MM}.pdf` (spasi → strip). Pesan 409 memakai kalimat ⚠ `Dokumen belum tersedia untuk status ini.`. PDF asinkron: `documents.get.processing.json` untuk `202`.
14. **Meta**: `web_url`/`privacy_policy_url` = `https://web.afms.test/…`, `store_url` = `https://play.google.com/store/apps/details?id=com.example.afms` (dummy). `server_version` 1.9.0 (prototipe). `admin_contact` hanya di varian terautentikasi (`Admin Farm Boyolali`, telepon dummy).
15. **Web links**: izin tombol memakai usulan P-3 (`user.manage`, `import.manage`, `template.manage`, `system.manage`, `audit.view`). Hasil: Super Admin 7 aktif; Farm Manager hanya `master_data`; Finance hanya `period_close`; Management hanya `audit_trail`.
16. **Pesan galat yang tak tertulis di dokumen** (copy usulan ⚠): `Parameter saringan tidak dikenal untuk daftar ini.`, `Permintaan tidak valid.`, `Parameter period tidak valid.`, `Terlalu banyak permintaan. Coba lagi sebentar lagi.`, `Data profil sudah diubah di tempat lain. Muat ulang, lalu coba lagi.`, `Permintaan tidak valid: field "email" tidak dikenal.`.
17. **`recent_payments[].number`** memakai awalan `PAY-` (format nomor pembayaran belum ditemukan di dokumen). Nomor invoice/SJ/KW/NT mengikuti dokumen penjualan.
18. **Lookups**: dokumen 01 hanya mengikat kerangka; contoh hanya untuk lookup yang datanya ada di _shared (`pens`, `blocks`, `customers`, `employees`, `partners`, `warehouses`) dan dua lookup statis (`shifts`, `payment-methods`). Tanpa rupiah. Lookup domain lain ditulis domain pemiliknya.
19. **Beranda Management** memakai data keuangan yang sama dengan Finance (Rp 136,0 jt bulan ini; 2 invoice jatuh tempo Rp 9,8 jt), bukan angka prototipe Management (Rp 186,5 jt / Rp 24,8 jt), agar satu dunia data konsisten. `finance_summary` Super Admin & Management selalu `this_month`.
20. **Satuan**: `remaining_qty` / `feed_used_this_month_qty` string desimal (`"300"`, `"1850"`); `utilization_percent`/`occupancy_percent`/`margin_percent` number. `cold_storage_stock_weight_g` 312.400 g = 148.600 + 163.800 (utilisasi 20,8 % dari kapasitas 1.500.000 g).
21. **`validate.js` (di luar folder ini)** memberi 12 *false positive* pada berkas ABK: kunci kontrak `total`, `total_count`, dan `remaining_qty` (sisa stok pakan, bukan rupiah) cocok dengan regex uang. Tidak ada rupiah di berkas ABK (diperiksa terpisah: tak ada `Rp`, `*_amount`, `*_price`). Saran: kecualikan kunci `total`, `total_count`, `remaining_qty`.

## ID baru yang dipakai domain lain

Entitas milik domain lain yang **belum ada di _shared** sehingga diberi ID dari rentang 07000–07999 (domain pemilik sebaiknya mengadopsi ID ini atau memberi tahu agar disesuaikan):

| Entitas | ID | Nilai |
|---|---|---|
| User Auditor (domain 01) | …7001 | Indra Kusuma · auditor@afms.test |
| Invoice | …7101 · 7102 · 7103 | INV-2026-10-0019 (PT Aqiqah Berkah Nusantara, jatuh tempo 2026-11-06, sisa Rp 5.600.000) · INV-2026-11-0004 (CV Daging Segar Jogja, jatuh tempo 2026-11-10, sisa Rp 4.200.000) · INV-2026-10-0014 (Bu Tini, total Rp 2.800.000). Nomor lain di `recent_payments` (INV-2026-11-0001/0002/0003, INV-2026-10-0021) hanya berupa teks nomor, belum ber-ID. |
| Nota timbang · Kwitansi · Surat jalan · Gaji (slip) | …7111 · 7121 · 7131 · 7141 | NT-2026-10-0019 · KW-2026-11-0002 · SJ-2026-10-0015 · slip Eko Saputra 2026-10 (ID gaji) |
| Pembayaran | …7151–7154 | PAY-2026-11-0009 … 0006 |
| Notifikasi | …7201–7207 | domain 01 |
| Tugas | …7301–7305 (semua) · …7311–7315 (Dimas) | judul/tenggat: lihat `home.get.manager.json` dan `home.get.staff.json` |
| Serah terima | …7401 (Kandang 2, selisih 1 ekor, Eko → Hendra) · …7402 (Kandang 1, malam → pagi, sesuai) | |
| Item stok CF | …7411 | sisa 300 kg, minimum 500 kg |
| Produk daging (stok 00014) · Karkas | …7501 · …7511 | Karkas Domba 18.400 g, Cold Storage Utama · KARKAS-2026-11-0014, 21.600 g, grade A |
| Pengiriman | …7521 (SJ-2026-11-0021, belum berangkat, Yogyakarta) · …7522 (SJ-2026-11-0020, dalam perjalanan, Surakarta) · …7523 (SJ-2026-11-0019, diterima, Boyolali) | |
| Batch pemotongan | …7531 | POTONG-2026-11-0003, potong 2026-11-24 |
| Kasus sakit · Catatan kematian | …7601 · …7611 | DMB-0167 (gejala nafsu makan turun) · DMB-0075 (kembung, estimasi rugi Rp 2.400.000) |
| Ternak non-aktif | …7701 · …7702 | DMB-0075 (`dead`, Ekor Gemuk, jantan) · DMB-0014 (`sold_alive`, Ekor Gemuk, jantan) |
| Unggahan | …7801–7803 | domain 01 |
| `request_id` galat | …7901–79NN | nilai tiruan |

Farm kedua memakai ID _shared …0002 (nama/lokasi diisi di sini).
