# MOBILE-API-MAP — peta layar Android ↔ endpoint API

> **Untuk agen coding di Android Studio** (Gemini/Junie/Claude Code, dll.). Dibuat otomatis dari dua sumber: `afms-api/internal/app/routes_gen.go` (kolom *Layar* tiap endpoint) dan tabel §7 `docs/spec/NAVIGATION.md` (ID → Composable → rute). Tidak ada tebakan: baris yang tidak punya pasangan di salah satu sumber dicantumkan terpisah di bagian akhir.
>
> Dibuat 2 Des 2026. Dokumen ini **tidak mengubah** `docs/spec/`. Letakkan salinannya di repo Android (mis. `docs/spec/API-MAP.md`) bila agen tidak bisa membaca folder `afms-api/`.

## 0. Cara memakai
1. Kerjakan layar menurut `AGENTS.md` §4 (loop per modul). Untuk **data**, buka bagian layar ini → lihat daftar endpoint → buka kontrak rinci di `afms-api/docs/endpoints/NN-*.md` dan contoh badan respons di `dummy-data/`.
2. Satu layar boleh memanggil beberapa endpoint; satu endpoint boleh dipakai beberapa layar. 🔁 = wajib `Idempotency-Key`.
3. **Jangan mengarang** field/endpoint. Bila layar butuh data yang tidak ada di daftar, tulis `// TODO(api)` dan laporkan (AGENTS.md §2 aturan 2).
4. Izin di tabel ini = izin server untuk endpoint. Di UI pakai `Session.can("izin")` (RBAC lewat izin, bukan nama peran). ABK tidak pernah menerima rupiah.

## 1. Koneksi (ringkas; rinci di `afms-api/docs/MOBILE-ALIGNMENT.md` §3)
| Hal | Nilai |
|---|---|
| Base URL debug sementara | `http://174.128.205.81:8080/` (HTTP polos: hanya build **debug**, lewat `network_security_config` khusus debug; rilis wajib HTTPS + domain) |
| Header | `Authorization: Bearer <access_token>`; `X-Farm-Id` wajib kecuali `/v1/auth/*`, `/v1/me`, `/v1/farms`, `/v1/meta`, `/v1/health`; `X-App-Version`; `Idempotency-Key` pada 🔁 |
| Token | buram; akses 900 dtk; refresh berotasi (simpan yang baru); 401 → refresh → ulang |
| Respons | amplop `{"data": …}`; galat `{"error": {"code","message","fields[]"}}`; kode: 401, 403, 404, 409 (state_conflict/stale_version/duplicate), 422 (validation_failed), 429 (+Retry-After), 426 (upgrade_required), 503 (maintenance) |
| Serializer | `ignoreUnknownKeys = true` (API mengirim field tambahan di luar dummy) |
| URL berkas/PDF | bertanda tangan, ±5 menit; jangan disimpan |
| Alur awal | `GET /v1/meta` → `POST /v1/auth/login` → `GET /v1/me` (farms[] + permissions) → pilih farm → `GET /v1/home` |

## 2. Peta per layar

### Umum & kerangka

#### AFMS-001 · Splash
- Composable: `SplashScreen` · rute: `splash` · jenis: layar · spesifikasi: 12 · 01
- Endpoint:
  - `POST /v1/auth/refresh` · izin publik
  - `GET /v1/me` · izin login
  - `GET /v1/meta` · izin publik

#### AFMS-002 · Login
- Composable: `LoginScreen` · rute: `login` · jenis: layar · spesifikasi: 12 · 01 · catatan: `Login-Memproses` / `-Salah-401` / `-Nonaktif-403` / `-Dibatasi-429` = state
- Endpoint:
  - `POST /v1/auth/login` · izin publik
  - `GET /v1/me` · izin login

#### AFMS-003 · Beranda Super Admin
- Composable: `BerandaSuperAdminScreen` · rute: `beranda` · jenis: tab · spesifikasi: 13 · 02 · catatan: satu rute `beranda`; isi dipilih dari peran
- Endpoint:
  - `GET /v1/home` · izin dashboard.view
  - `GET /v1/notifications/unread-count` · izin login

#### AFMS-004 · Beranda Manajer (Farm Manager / Management / Auditor)
- Composable: `BerandaManajerScreen` · rute: `beranda` · jenis: tab · spesifikasi: 13 · 02 · catatan: varian `management`, `auditor`
- Endpoint:
  - `GET /v1/home` · izin dashboard.view
  - `GET /v1/notifications/unread-count` · izin login

#### AFMS-005 · Beranda Finance
- Composable: `BerandaFinanceScreen` · rute: `beranda` · jenis: tab · spesifikasi: 13 · 02
- Endpoint:
  - `GET /v1/home` · izin dashboard.view
  - `GET /v1/notifications/unread-count` · izin login

#### AFMS-006 · Beranda Staff (ABK)
- Composable: `BerandaStaffScreen` · rute: `beranda` · jenis: tab · spesifikasi: 13 · 02
- Endpoint:
  - `GET /v1/home` · izin dashboard.view
  - `GET /v1/notifications/unread-count` · izin login

#### P-12 · Beranda Tim Cold Storage
- Composable: `BerandaColdStorageScreen` · rute: `beranda` · jenis: tab · spesifikasi: — · 15 · catatan: bukan hasil prototipe; `slot4=none`
- Endpoint:
  - `GET /v1/home` · izin dashboard.view
  - `GET /v1/notifications/unread-count` · izin login

#### AFMS-007 · Menu Modul
- Composable: `MenuModulScreen` · rute: `menu_modul` · jenis: tab · spesifikasi: 12 · 02 · catatan: pencarian menu lokal
- Endpoint:
  - `GET /v1/menu` · izin login

#### AFMS-008 · Sheet Aksi Cepat
- Composable: `AksiCepatSheet` · rute: `—` · jenis: sheet · spesifikasi: 12 · 02 · catatan: milik `MainScaffold`
- Endpoint:
  - `GET /v1/menu` · izin login

#### AFMS-008 · Bottom navigation
- Composable: `AfmsBottomNav` · rute: `—` · jenis: komponen · spesifikasi: 12 · 02 · catatan: `COMPONENTS.md` §1.2
- Endpoint:
  - `GET /v1/menu` · izin login

#### AFMS-009 · Scan QR Blok
- Composable: `ScanQrScreen` · rute: `scan_qr` · jenis: layar · spesifikasi: 14 · 01
- Endpoint:
  - `GET /v1/scan/resolve` · izin scan.use

#### AFMS-010 · Hasil Scan
- Composable: `HasilScanScreen` · rute: `hasil_scan/{kodeBlok}` · jenis: layar · spesifikasi: 14 · 01
- Endpoint:
  - `GET /v1/scan/resolve` · izin scan.use

#### AFMS-011 · Pencarian global
- Composable: `PencarianScreen` · rute: `pencarian` · jenis: layar · spesifikasi: 14 · 01
- Endpoint:
  - `GET /v1/search` · izin login

#### AFMS-012 · Notifikasi
- Composable: `NotifikasiScreen` · rute: `notifikasi` · jenis: layar · spesifikasi: 14 · 01
- Endpoint:
  - `GET /v1/notifications` · izin login
  - `POST /v1/notifications/read-all` · izin login
  - `POST /v1/notifications/{id}/read` · izin login

#### AFMS-013 · Sheet Pilih Farm
- Composable: `PilihFarmSheet` · rute: `—` · jenis: sheet · spesifikasi: 12 · 01
- Endpoint:
  - `GET /v1/farms` · izin login

#### AFMS-014 · Status Umum
- Composable: `StatusScreen` · rute: `—` · jenis: pengganti konten · spesifikasi: 12 · 01 · catatan: 7 varian (§5)
- Endpoint:
  - `POST /v1/auth/refresh` · izin publik
  - `GET /v1/meta` · izin publik

#### AFMS-015 · Penampil Dokumen (PDF)
- Composable: `PenampilDokumenScreen` · rute: `penampil_dokumen/{jenis}/{id}` · jenis: layar · spesifikasi: 37 · 01 · catatan: jenis tambahan `slip-gaji` (P-09)
- Endpoint:
  - `GET /v1/documents/{type}/{id}` · izin login

#### AFMS-901 · Akun
- Composable: `AkunScreen` · rute: `akun` · jenis: tab · spesifikasi: 15 · 01 · catatan: dialog Konfirmasi Keluar
- Endpoint:
  - `POST /v1/auth/logout` · izin login
  - `GET /v1/me` · izin login
  - `GET /v1/notifications/unread-count` · izin login

#### AFMS-902 · Ubah Profil
- Composable: `UbahProfilScreen` · rute: `ubah_profil` · jenis: form · spesifikasi: 15 · 01
- Endpoint:
  - `PATCH /v1/me` · izin login

#### AFMS-903 · Ubah Password
- Composable: `UbahPasswordScreen` · rute: `ubah_password` · jenis: form · spesifikasi: 15 · 01
- Endpoint:
  - `POST /v1/me/password` 🔁 · izin login

#### AFMS-904 · Sheet Bahasa
- Composable: `bagian AkunScreen` · rute: `—` · jenis: sheet · spesifikasi: 15 · 01
- Endpoint:
  - `PATCH /v1/me` · izin login

#### AFMS-905 · Tentang & Bantuan
- Composable: `TentangScreen` · rute: `tentang` · jenis: layar · spesifikasi: 12 · 01
- Endpoint:
  - `GET /v1/meta` · izin publik

#### AFMS-906 · Kelola di Web
- Composable: `KelolaWebScreen` · rute: `kelola_web` · jenis: layar · spesifikasi: 10 · 14 · catatan: hanya bukan-ABK; `SCOPE-MOBILE-VS-WEB.md`
- Endpoint:
  - `GET /v1/web-links` · izin login

### Ternak

#### AFMS-101 · Master Data Ternak
- Composable: `DaftarTernakScreen` · rute: `daftar_ternak` · jenis: daftar · spesifikasi: 16 · 03 · catatan: sheet `Filter-Ternak` → `FilterTernakSheet`
- Endpoint:
  - `GET /v1/livestock` · izin livestock.view
  - `GET /v1/lookups/breeds` · izin livestock.view

#### AFMS-102 · Detail Ternak
- Composable: `DetailTernakScreen` · rute: `detail_ternak/{id}` · jenis: detail · spesifikasi: 16 · 03 · catatan: tab Ringkasan/Bobot/Kesehatan/Mutasi/Dokumen
- Endpoint:
  - `GET /v1/livestock/{id}` · izin livestock.view
  - `GET /v1/livestock/{id}/documents` · izin livestock.view
  - `GET /v1/livestock/{id}/health-records` · izin livestock.view
  - `GET /v1/livestock/{id}/movements` · izin livestock.view
  - `GET /v1/livestock/{id}/weighings` · izin livestock.view

#### AFMS-103 · Ubah Ternak
- Composable: `UbahTernakScreen` · rute: `ubah_ternak/{id}` · jenis: form · spesifikasi: 16 · 03
- Endpoint:
  - `PATCH /v1/livestock/{id}` · izin livestock.manage
  - `GET /v1/lookups/livestock` · izin livestock.view

#### AFMS-104 · Ternak Masuk
- Composable: `TernakMasukScreen` · rute: `ternak_masuk` · jenis: daftar · spesifikasi: 17 · 03
- Endpoint:
  - `GET /v1/livestock-intakes` · izin livestock.view

#### AFMS-105 · Catat Ternak Masuk
- Composable: `CatatTernakMasukScreen` · rute: `catat_ternak_masuk` · jenis: form · spesifikasi: 17 · 03
- Endpoint:
  - `POST /v1/livestock-intakes` 🔁 · izin livestock.manage

#### AFMS-106 · Penimbangan
- Composable: `PenimbanganScreen` · rute: `penimbangan` · jenis: daftar · spesifikasi: 18 · 03
- Endpoint:
  - `GET /v1/weighings` · izin weighing.view
  - `GET /v1/weighings/overdue` · izin weighing.view

#### AFMS-107 · Input Timbang
- Composable: `InputTimbangScreen` · rute: `input_timbang?ternakId=` · jenis: form · spesifikasi: 18 · 03
- Endpoint:
  - `GET /v1/livestock/resolve` · izin livestock.view
  - `POST /v1/weighings` 🔁 · izin weighing.manage

#### AFMS-108 · Sheet Koreksi Bobot
- Composable: `KoreksiTimbangSheet` · rute: `—` · jenis: sheet · spesifikasi: 18 · 03 · catatan: milik 106
- Endpoint:
  - `POST /v1/weighings/{id}/correct` 🔁 · izin weighing.manage

#### AFMS-109 · Kesehatan & Treatment
- Composable: `KesehatanScreen` · rute: `kesehatan` · jenis: daftar · spesifikasi: 19 · 04
- Endpoint:
  - `GET /v1/health-records` · izin health.view

#### AFMS-110 · Catat Kesehatan
- Composable: `CatatKesehatanScreen` · rute: `catat_kesehatan?ternakId=` · jenis: form · spesifikasi: 19 · 04
- Endpoint:
  - `POST /v1/health-records` 🔁 · izin health.manage
  - `GET /v1/lookups/health-complaints` · izin health.view
  - `GET /v1/lookups/treatment-types` · izin health.view

#### AFMS-111 · Detail Kesehatan
- Composable: `DetailKesehatanScreen` · rute: `detail_kesehatan/{id}` · jenis: detail · spesifikasi: 19 · 04
- Endpoint:
  - `GET /v1/health-records/{id}` · izin health.view
  - `POST /v1/health-records/{id}/mark-recovered` 🔁 · izin health.manage

#### AFMS-112 · Karantina
- Composable: `KarantinaScreen` · rute: `karantina` · jenis: daftar · spesifikasi: 19 · 04
- Endpoint:
  - `GET /v1/quarantines` · izin health.view

#### AFMS-113 · Detail Karantina
- Composable: `DetailKarantinaScreen` · rute: `detail_karantina/{id}` · jenis: detail · spesifikasi: 19 · 04 · catatan: sheet Akhiri
- Endpoint:
  - `GET /v1/quarantines/{id}` · izin health.view
  - `POST /v1/quarantines/{id}/end` 🔁 · izin health.manage

#### AFMS-114 · Ternak Keluar (pantau)
- Composable: `TernakKeluarScreen` · rute: `ternak_keluar` · jenis: daftar · spesifikasi: 20 · 04 · catatan: FAB `Catat Ternak Keluar` dari desain pelengkap P-10
- Endpoint:
  - `GET /v1/livestock-exits` · izin exit.view

#### AFMS-115 · Catat Ternak Keluar
- Composable: `KeluarFormScreen` · rute: `keluar_form` · jenis: form · spesifikasi: 11 · 14 · catatan: titik masuk: FAB di 114 (P-10)
- Endpoint:
  - `POST /v1/livestock-exits` 🔁 · izin exit.manage

#### AFMS-116 · Rincian Ternak Keluar
- Composable: `RincianKeluarScreen` · rute: `rincian_keluar/{id}` · jenis: detail · spesifikasi: 20 · 04
- Endpoint:
  - `GET /v1/livestock-exits/{id}` · izin exit.view

#### AFMS-117 · Kematian
- Composable: `KematianScreen` · rute: `kematian` · jenis: daftar · spesifikasi: 20 · 04
- Endpoint:
  - `GET /v1/mortalities` · izin mortality.view

#### AFMS-118 · Catat Kematian
- Composable: `CatatKematianScreen` · rute: `catat_kematian?ternakId=` · jenis: form · spesifikasi: 20 · 04
- Endpoint:
  - `POST /v1/mortalities` 🔁 · izin mortality.manage
  - `GET /v1/mortalities/defaults` · izin mortality.manage

#### AFMS-119 · Detail Kematian
- Composable: `DetailKematianScreen` · rute: `detail_kematian/{id}` · jenis: detail · spesifikasi: 20 · 04
- Endpoint:
  - `GET /v1/mortalities/{id}` · izin mortality.view
  - `POST /v1/mortalities/{id}/approve` 🔁 · izin mortality.approve

### Kandang

#### AFMS-201 · Data Kandang
- Composable: `DataKandangScreen` · rute: `data_kandang` · jenis: daftar · spesifikasi: 21 · 05
- Endpoint:
  - `GET /v1/blocks` · izin farm.view
  - `GET /v1/pens` · izin farm.view

#### AFMS-202 · Detail Kandang
- Composable: `DetailKandangScreen` · rute: `detail_kandang/{id}` · jenis: detail · spesifikasi: 21 · 05
- Endpoint:
  - `GET /v1/pens/{id}` · izin farm.view

#### AFMS-203 · Detail Blok
- Composable: `DetailBlokScreen` · rute: `detail_blok/{id}` · jenis: detail · spesifikasi: 21 · 05 · catatan: sheet QR
- Endpoint:
  - `GET /v1/blocks/{id}` · izin farm.view

#### AFMS-204 · Mutasi
- Composable: `MutasiScreen` · rute: `mutasi` · jenis: daftar · spesifikasi: 21 · 05
- Endpoint:
  - `GET /v1/transfers` · izin transfer.view

#### AFMS-205 · Buat Mutasi (3 langkah)
- Composable: `BuatMutasiScreen` · rute: `buat_mutasi` · jenis: wizard · spesifikasi: 21 · 05 · catatan: nested graph
- Endpoint:
  - `GET /v1/lookups/blocks` · izin farm.view
  - `GET /v1/lookups/pens` · izin farm.view
  - `POST /v1/transfers` 🔁 · izin transfer.manage
  - `GET /v1/transfers/candidates` · izin transfer.manage

#### AFMS-206 · Detail Mutasi
- Composable: `DetailMutasiScreen` · rute: `detail_mutasi/{id}` · jenis: detail · spesifikasi: 21 · 05
- Endpoint:
  - `GET /v1/transfers/{id}` · izin transfer.view

#### AFMS-207 · Serah Terima Shift
- Composable: `SerahTerimaScreen` · rute: `serah_terima` · jenis: daftar · spesifikasi: 22 · 05
- Endpoint:
  - `GET /v1/handovers` · izin handover.view

#### AFMS-208 · Buat Serah Terima
- Composable: `BuatSerahTerimaScreen` · rute: `buat_serah_terima` · jenis: form · spesifikasi: 22 · 05
- Endpoint:
  - `POST /v1/handovers` 🔁 · izin handover.manage
  - `GET /v1/lookups/shifts` · izin handover.view

#### AFMS-209 · Detail Serah Terima
- Composable: `DetailSerahTerimaScreen` · rute: `detail_serah_terima/{id}` · jenis: detail · spesifikasi: 22 · 05
- Endpoint:
  - `GET /v1/handovers/{id}` · izin handover.view

### Stok & pakan

#### AFMS-301 · Stok & Persediaan
- Composable: `StokPersediaanScreen` · rute: `stok_persediaan` · jenis: daftar · spesifikasi: 23 · 06 · catatan: menu ⋮
- Endpoint:
  - `GET /v1/lookups/stock-categories` · izin feed.view
  - `GET /v1/stock-items` · izin feed.view

#### AFMS-302 · Kartu Stok
- Composable: `KartuStokScreen` · rute: `kartu_stok/{itemId}` · jenis: detail · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/stock-items/{id}` · izin feed.view
  - `GET /v1/stock-items/{id}/daily` · izin feed.view
  - `POST /v1/stock-items/{id}/delete-movement` 🔁 · izin feed.manage
  - `GET /v1/stock-items/{id}/movements` · izin feed.view

#### AFMS-303 · Pembelian Persediaan
- Composable: `PembelianScreen` · rute: `pembelian` · jenis: form · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/lookups/stock-items` · izin feed.view
  - `GET /v1/lookups/suppliers` · izin master.view
  - `POST /v1/stock-purchases` 🔁 · izin master.manage

#### AFMS-304 · Daftar Pembelian
- Composable: `DaftarPembelianScreen` · rute: `daftar_pembelian` · jenis: daftar · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/stock-purchases` · izin master.view
  - `POST /v1/stock-purchases/{id}/delete` 🔁 · izin master.manage
  - `POST /v1/stock-purchases/{id}/mark-paid` 🔁 · izin master.manage

#### AFMS-305 · Item Baru / Ubah Item
- Composable: `ItemBaruScreen` · rute: `item_baru?itemId=` · jenis: form · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/lookups/stock-categories` · izin feed.view
  - `GET /v1/lookups/suppliers` · izin master.view
  - `POST /v1/stock-items` 🔁 · izin master.manage
  - `GET /v1/stock-items/{id}` · izin feed.view
  - `PATCH /v1/stock-items/{id}` · izin master.manage

#### AFMS-306 · Penyesuaian Stok
- Composable: `PenyesuaianStokSheet` · rute: `—` · jenis: sheet · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/stock-items/{id}` · izin feed.view
  - `POST /v1/stock-items/{id}/adjustments` 🔁 · izin feed.manage

#### AFMS-307 · Catat Pemakaian (non-pakan)
- Composable: `CatatPemakaianSheet` · rute: `—` · jenis: sheet · spesifikasi: 23 · 06
- Endpoint:
  - `GET /v1/stock-items/{id}` · izin feed.view
  - `POST /v1/stock-items/{id}/usages` 🔁 · izin feed.manage

#### AFMS-308 · Pemberian Pakan
- Composable: `PemberianPakanScreen` · rute: `pemberian_pakan` · jenis: daftar · spesifikasi: 24 · 06
- Endpoint:
  - `GET /v1/feedings` · izin feed.view

#### AFMS-309 · Catat Pemberian Pakan
- Composable: `CatatPemberianPakanScreen` · rute: `catat_pemberian_pakan` · jenis: form · spesifikasi: 24 · 06
- Endpoint:
  - `POST /v1/feedings` 🔁 · izin feed.manage
  - `GET /v1/feedings/form` · izin feed.manage

#### AFMS-310 · Detail Pemberian Pakan
- Composable: `DetailPemberianPakanScreen` · rute: `detail_pemberian_pakan/{id}` · jenis: detail · spesifikasi: 24 · 06
- Endpoint:
  - `GET /v1/feedings/{id}` · izin feed.view
  - `POST /v1/feedings/{id}/remove-item` 🔁 · izin feed.manage

### Pemotongan & gudang

#### AFMS-401 · Pemotongan
- Composable: `PemotonganScreen` · rute: `pemotongan` · jenis: daftar · spesifikasi: 25 · 07
- Endpoint:
  - `GET /v1/slaughter-batches` · izin slaughter.view

#### AFMS-402 · Jadwalkan Potong
- Composable: `JadwalkanPotongScreen` · rute: `jadwalkan_potong` · jenis: form · spesifikasi: 25 · 07
- Endpoint:
  - `GET /v1/lookups/slaughter-candidates` · izin slaughter.manage
  - `POST /v1/slaughter-batches` 🔁 · izin slaughter.manage

#### AFMS-403 · Detail Batch Potong
- Composable: `DetailBatchPotongScreen` · rute: `detail_batch_potong/{id}` · jenis: detail · spesifikasi: 25 · 07
- Endpoint:
  - `GET /v1/slaughter-batches/{id}` · izin slaughter.view
  - `POST /v1/slaughter-batches/{id}/cancel` 🔁 · izin slaughter.manage
  - `POST /v1/slaughter-batches/{id}/complete` 🔁 · izin slaughter.manage

#### AFMS-404 · Sheet Input Bobot Potong
- Composable: `bagian DetailBatchPotongScreen` · rute: `—` · jenis: sheet · spesifikasi: 25 · 07
- Endpoint:
  - `POST /v1/slaughter-batches/{id}/record-weight` 🔁 · izin slaughter.manage

#### AFMS-405 · Karkas
- Composable: `KarkasScreen` · rute: `karkas` · jenis: daftar · spesifikasi: 26 · 07
- Endpoint:
  - `GET /v1/carcasses` · izin carcass.view

#### AFMS-406 · Detail Karkas
- Composable: `DetailKarkasScreen` · rute: `detail_karkas/{id}` · jenis: detail · spesifikasi: 26 · 07
- Endpoint:
  - `GET /v1/carcasses/{id}` · izin carcass.view

#### AFMS-407 · Cold Storage
- Composable: `ColdStorageScreen` · rute: `cold_storage` · jenis: daftar · spesifikasi: 27 · 08
- Endpoint:
  - `GET /v1/lookups/receivable-slaughter-batches` · izin inventory.view
  - `GET /v1/warehouses` · izin inventory.view

#### AFMS-408 · Detail Cold Storage
- Composable: `DetailColdStorageScreen` · rute: `detail_cold_storage/{gudangId}` · jenis: detail · spesifikasi: 27 · 08
- Endpoint:
  - `GET /v1/warehouses/{id}` · izin inventory.view

#### AFMS-409 · Terima ke Cold Storage
- Composable: `TerimaKarkasScreen` · rute: `terima_karkas/{batchId}` · jenis: form · spesifikasi: 27 · 08
- Endpoint:
  - `POST /v1/cold-storage-receipts` 🔁 · izin inventory.manage
  - `GET /v1/lookups/product-types` · izin inventory.view
  - `GET /v1/lookups/storage-locations` · izin inventory.view
  - `GET /v1/lookups/warehouses` · izin inventory.view
  - `GET /v1/slaughter-batches/{id}/receivable-carcasses` · izin inventory.view

#### AFMS-410 · Penerimaan Manual
- Composable: `PenerimaanManualScreen` · rute: `penerimaan_manual` · jenis: form · spesifikasi: 27 · 08
- Endpoint:
  - `POST /v1/cold-storage-receipts/manual` 🔁 · izin inventory.manage

#### AFMS-411 · Produk Daging Potong
- Composable: `ProdukDagingScreen` · rute: `produk_daging` · jenis: daftar · spesifikasi: 28 · 08 · catatan: urut FEFO
- Endpoint:
  - `GET /v1/product-stocks` · izin inventory.view

#### AFMS-412 · Detail Produk
- Composable: `DetailProdukScreen` · rute: `detail_produk/{stokId}` · jenis: detail · spesifikasi: 28 · 08 · catatan: sheet Pindah, Penyesuaian
- Endpoint:
  - `GET /v1/product-stocks/{id}` · izin inventory.view
  - `POST /v1/product-stocks/{id}/adjust` 🔁 · izin inventory.manage
  - `POST /v1/product-stocks/{id}/move` 🔁 · izin inventory.manage
  - `GET /v1/product-stocks/{id}/movements` · izin inventory.view

#### AFMS-413 · Proses Produk
- Composable: `ProsesProdukScreen` · rute: `proses_produk/{stokId}` · jenis: form · spesifikasi: 28 · 08
- Endpoint:
  - `POST /v1/product-stocks/{id}/process` 🔁 · izin inventory.manage

### Penjualan

#### AFMS-501 · Customer
- Composable: `CustomerScreen` · rute: `customer` · jenis: daftar · spesifikasi: 29 · 09
- Endpoint:
  - `GET /v1/customers` · izin customer.view

#### AFMS-502 · Detail Customer
- Composable: `DetailCustomerScreen` · rute: `detail_customer/{id}` · jenis: detail · spesifikasi: 29 · 09
- Endpoint:
  - `GET /v1/customers/{id}` · izin customer.view
  - `GET /v1/customers/{id}/invoices` · izin customer.view
  - `GET /v1/customers/{id}/payments` · izin customer.view
  - `GET /v1/customers/{id}/sales-orders` · izin customer.view
  - `GET /v1/customers/{id}/shipments` · izin customer.view

#### AFMS-503 · Tambah / Ubah Customer
- Composable: `FormCustomerScreen` · rute: `form_customer?customerId=` · jenis: form · spesifikasi: 29 · 09
- Endpoint:
  - `POST /v1/customers` 🔁 · izin customer.manage
  - `PATCH /v1/customers/{id}` · izin customer.manage

#### AFMS-504 · Sales Order
- Composable: `SalesOrderScreen` · rute: `sales_order` · jenis: daftar · spesifikasi: 30 · 09
- Endpoint:
  - `GET /v1/sales-orders` · izin sales.view

#### AFMS-505 · Buat Sales Order (4 langkah)
- Composable: `BuatSalesOrderScreen` · rute: `buat_sales_order?customerId=` · jenis: wizard · spesifikasi: 30 · 09 · catatan: nested graph
- Endpoint:
  - `GET /v1/lookups/customers` · izin customer.view
  - `POST /v1/sales-orders` 🔁 · izin sales.manage
  - `GET /v1/sales-orders/item-sources/carcasses` · izin sales.manage
  - `GET /v1/sales-orders/item-sources/livestock` · izin sales.manage
  - `GET /v1/sales-orders/item-sources/products` · izin sales.manage
  - `POST /v1/sales-orders/preview` · izin sales.manage
  - `PATCH /v1/sales-orders/{id}` · izin sales.manage
  - `GET /v1/services/catalog` · izin sales.manage

#### AFMS-506 · Detail Sales Order
- Composable: `DetailSalesOrderScreen` · rute: `detail_sales_order/{id}` · jenis: detail · spesifikasi: 30 · 09
- Endpoint:
  - `GET /v1/sales-orders/{id}` · izin sales.view
  - `POST /v1/sales-orders/{id}/complete` 🔁 · izin sales.manage
  - `POST /v1/sales-orders/{id}/propose` 🔁 · izin sales.manage
  - `POST /v1/sales-orders/{id}/submit` 🔁 · izin sales.manage

#### AFMS-507 · Nota Timbang
- Composable: `NotaTimbangScreen` · rute: `nota_timbang` · jenis: daftar · spesifikasi: 31 · 09
- Endpoint:
  - `GET /v1/weigh-notes` · izin sales.view

#### AFMS-508 · Detail Nota Timbang
- Composable: `DetailNotaTimbangScreen` · rute: `detail_nota_timbang/{id}` · jenis: detail · spesifikasi: 31 · 09
- Endpoint:
  - `GET /v1/weigh-notes/{id}` · izin sales.view

#### AFMS-509 · Invoice
- Composable: `InvoiceScreen` · rute: `invoice` · jenis: daftar · spesifikasi: 32 · 10
- Endpoint:
  - `GET /v1/invoices` · izin invoice.view

#### AFMS-510 · Detail Invoice
- Composable: `DetailInvoiceScreen` · rute: `detail_invoice/{id}` · jenis: detail · spesifikasi: 32 · 10
- Endpoint:
  - `GET /v1/invoices/{id}` · izin invoice.view

#### AFMS-511 · Kwitansi
- Composable: `KwitansiScreen` · rute: `kwitansi` · jenis: daftar · spesifikasi: 33 · 10
- Endpoint:
  - `GET /v1/receipts` · izin payment.view

#### AFMS-512 · Detail Kwitansi
- Composable: `DetailKwitansiScreen` · rute: `detail_kwitansi/{id}` · jenis: detail · spesifikasi: 33 · 10
- Endpoint:
  - `GET /v1/receipts/{id}` · izin payment.view

#### AFMS-513 · Surat Jalan
- Composable: `SuratJalanScreen` · rute: `surat_jalan` · jenis: daftar · spesifikasi: 34 · 10
- Endpoint:
  - `GET /v1/delivery-notes` · izin sales.view

#### AFMS-514 · Buat Surat Jalan
- Composable: `BuatSuratJalanScreen` · rute: `buat_surat_jalan?invoiceId=` · jenis: form · spesifikasi: 34 · 10
- Endpoint:
  - `POST /v1/delivery-notes` 🔁 · izin sales.manage
  - `GET /v1/delivery-notes/prefill` · izin sales.manage
  - `GET /v1/lookups/customers` · izin customer.view

#### AFMS-515 · Detail Surat Jalan
- Composable: `DetailSuratJalanScreen` · rute: `detail_surat_jalan/{id}` · jenis: detail · spesifikasi: 34 · 10
- Endpoint:
  - `GET /v1/delivery-notes/{id}` · izin sales.view
  - `POST /v1/delivery-notes/{id}/depart` 🔁 · izin shipment.manage

#### AFMS-516 · Pembayaran
- Composable: `PembayaranScreen` · rute: `pembayaran` · jenis: daftar · spesifikasi: 35 · 10
- Endpoint:
  - `GET /v1/lookups/payment-methods` · izin payment.view
  - `GET /v1/payments` · izin payment.view

#### AFMS-517 · Catat Pembayaran
- Composable: `CatatPembayaranScreen` · rute: `catat_pembayaran?invoiceId=` · jenis: form · spesifikasi: 35 · 10
- Endpoint:
  - `GET /v1/lookups/open-invoices` · izin invoice.view
  - `GET /v1/lookups/payment-methods` · izin payment.view
  - `POST /v1/payments` 🔁 · izin payment.manage

#### AFMS-518 · Detail Pembayaran
- Composable: `DetailPembayaranScreen` · rute: `detail_pembayaran/{id}` · jenis: detail · spesifikasi: 35 · 10
- Endpoint:
  - `GET /v1/payments/{id}` · izin payment.view

#### AFMS-519 · Pengiriman
- Composable: `PengirimanScreen` · rute: `pengiriman` · jenis: daftar · spesifikasi: 36 · 10 · catatan: `slot4=none` untuk Tim Cold Storage
- Endpoint:
  - `GET /v1/shipments` · izin shipment.view
  - `POST /v1/shipments/{id}/complete` 🔁 · izin shipment.manage
  - `POST /v1/shipments/{id}/depart` 🔁 · izin shipment.manage
  - `POST /v1/shipments/{id}/receive` 🔁 · izin shipment.manage

#### AFMS-520 · Detail Pengiriman
- Composable: `DetailPengirimanScreen` · rute: `detail_pengiriman/{id}` · jenis: detail · spesifikasi: 36 · 10 · catatan: sheet Konfirmasi Diterima
- Endpoint:
  - `GET /v1/shipments/{id}` · izin shipment.view
  - `POST /v1/shipments/{id}/complete` 🔁 · izin shipment.manage
  - `POST /v1/shipments/{id}/depart` 🔁 · izin shipment.manage
  - `POST /v1/shipments/{id}/receive` 🔁 · izin shipment.manage

#### AFMS-521 · Jasa Aqiqah & Pupuk
- Composable: `JasaPupukScreen` · rute: `jasa_pupuk` · jenis: daftar · spesifikasi: 36 · 09
- Endpoint:
  - `GET /v1/services` · izin sales.view

### Keuangan & mitra

#### AFMS-601 · Biaya
- Composable: `BiayaScreen` · rute: `biaya` · jenis: daftar · spesifikasi: 03 · 11 · catatan: sheet Rincian, Saring
- Endpoint:
  - `GET /v1/expenses` · izin finance.view
  - `GET /v1/expenses/{id}` · izin finance.view
  - `GET /v1/lookups/expense-categories` · izin finance.view

#### AFMS-602 · Catat / Ubah Biaya
- Composable: `FormBiayaScreen` · rute: `form_biaya?biayaId=` · jenis: form · spesifikasi: 03 · 11
- Endpoint:
  - `POST /v1/expenses` 🔁 · izin finance.manage
  - `GET /v1/expenses/{id}` · izin finance.view
  - `PATCH /v1/expenses/{id}` · izin finance.manage
  - `GET /v1/lookups/expense-categories` · izin finance.view
  - `GET /v1/lookups/partners` · izin partner.view

#### AFMS-603 · Pendapatan
- Composable: `PendapatanScreen` · rute: `pendapatan` · jenis: daftar · spesifikasi: 01 · 11 · catatan: komponen prototipe bernama `Main`
- Endpoint:
  - `GET /v1/revenues` · izin finance.view

#### AFMS-604 · Profitabilitas
- Composable: `ProfitabilitasScreen` · rute: `profitabilitas` · jenis: layar · spesifikasi: 02 · 11 · catatan: tab Kandang / Produk
- Endpoint:
  - `GET /v1/profitability` · izin finance.view

#### AFMS-605 · Mitra
- Composable: `MitraScreen` · rute: `mitra` · jenis: daftar · spesifikasi: 04 · 14 · catatan: hanya baca; nilai kewajiban menurut izin
- Endpoint:
  - `GET /v1/partners` · izin partner.view

#### AFMS-606 · Detail Mitra
- Composable: `MitraDetailScreen` · rute: `mitra_detail/{id}` · jenis: detail · spesifikasi: 04 · 14 · catatan: `Mitra-Kontrak`, `Mitra-Ledger` = tab; hanya baca
- Endpoint:
  - `GET /v1/partners/{id}` · izin partner.view
  - `GET /v1/partners/{id}/contracts` · izin partner.view
  - `GET /v1/partners/{id}/ledger` · izin finance.view
  - `GET /v1/partners/{id}/livestock` · izin partner.view

### Tim kandang

#### AFMS-701 · Data ABK
- Composable: `AbkScreen` · rute: `abk` · jenis: daftar · spesifikasi: 05 · 13 · catatan: `tengah=none`
- Endpoint:
  - `GET /v1/employees` · izin employee.view

#### AFMS-702 · Detail ABK
- Composable: `AbkDetailScreen` · rute: `abk_detail/{id}` · jenis: detail · spesifikasi: 05 · 13 · catatan: `ABK-Detail-Perpindahan`, `ABK-Detail-Gaji` = tab (Gaji: `payroll.view`); bilah aksi hanya di tab Perpindahan
- Endpoint:
  - `GET /v1/employee-transfers` · izin employee.view
  - `GET /v1/employees/{id}` · izin employee.view
  - `GET /v1/payrolls` · izin payroll.view
  - `GET /v1/tasks` · izin task.view

#### AFMS-703 · Tambah / Ubah ABK
- Composable: `AbkFormScreen` · rute: `abk_form?abkId=` · jenis: form · spesifikasi: 05 · 13 · catatan: penempatan dikunci saat ubah; titik masuk mode ubah: tombol Ubah di 702 (P-06)
- Endpoint:
  - `POST /v1/employees` 🔁 · izin employee.manage
  - `GET /v1/employees/{id}` · izin employee.view
  - `PATCH /v1/employees/{id}` · izin employee.manage
  - `GET /v1/lookups/positions` · izin employee.view

#### AFMS-704 · Tugas
- Composable: `TugasScreen` · rute: `tugas` · jenis: daftar / tab (ABK) · spesifikasi: 06 · 12 · catatan: `Tugas-Daftar` = draf, tidak dipakai
- Endpoint:
  - `GET /v1/lookups/task-categories` · izin task.view
  - `GET /v1/tasks` · izin task.view

#### AFMS-705 · Detail Tugas
- Composable: `DetailTugasScreen` · rute: `detail_tugas/{id}` · jenis: detail · spesifikasi: 06 · 12 · catatan: sheet Tandai Selesai, Verifikasi, Tolak; menu ⋮ (P-04). `Tugas-Detail` / `-Selesai` / `-Verifikasi` = draf, tidak dipakai
- Endpoint:
  - `GET /v1/tasks/{id}` · izin task.view
  - `POST /v1/tasks/{id}/complete` 🔁 · izin task.manage
  - `POST /v1/tasks/{id}/reject` 🔁 · izin task.manage
  - `POST /v1/tasks/{id}/start` 🔁 · izin task.manage
  - `POST /v1/tasks/{id}/verify` 🔁 · izin task.manage

#### AFMS-706 · Buat / Ubah Tugas
- Composable: `TugasFormScreen` · rute: `tugas_form?tugasId=` · jenis: form · spesifikasi: 06 · 13
- Endpoint:
  - `GET /v1/lookups/employees` · izin employee.view
  - `GET /v1/lookups/task-categories` · izin task.view
  - `GET /v1/lookups/task-templates` · izin task.view
  - `POST /v1/tasks` 🔁 · izin task.manage
  - `GET /v1/tasks/{id}` · izin task.view
  - `PATCH /v1/tasks/{id}` · izin task.manage

#### AFMS-707 · Perpindahan ABK
- Composable: `PerpindahanScreen` · rute: `perpindahan` · jenis: daftar · spesifikasi: 07 · 13
- Endpoint:
  - `GET /v1/employee-transfers` · izin employee.view

#### AFMS-708 · Catat Perpindahan ABK
- Composable: `PerpindahanFormScreen` · rute: `perpindahan_form` · jenis: form · spesifikasi: 07 · 13
- Endpoint:
  - `POST /v1/employee-transfers` 🔁 · izin employee.manage
  - `GET /v1/employees/{id}` · izin employee.view
  - `GET /v1/lookups/employees` · izin employee.view

#### AFMS-709 · Performa ABK
- Composable: `PerformaScreen` · rute: `performa` · jenis: daftar · spesifikasi: 08 · 13 · catatan: `Performa-ABK` = varian “skor sendiri”
- Endpoint:
  - `GET /v1/performance` · izin performance.view
  - `GET /v1/performance/{id}` · izin performance.view

#### AFMS-710 · Detail Performa ABK
- Composable: `PerformaDetailScreen` · rute: `performa_detail/{abkId}` · jenis: detail · spesifikasi: 08 · 13
- Endpoint:
  - `GET /v1/performance/{id}` · izin performance.view
  - `POST /v1/performance/{id}/notes` 🔁 · izin performance.manage

#### AFMS-711 · Gaji Tim Kandang
- Composable: `GajiScreen` · rute: `gaji` · jenis: daftar · spesifikasi: 09 · 13 · catatan: izin `payroll.view`
- Endpoint:
  - `GET /v1/payrolls` · izin payroll.view

#### AFMS-712 · Detail Gaji
- Composable: `GajiDetailScreen` · rute: `gaji_detail/{id}` · jenis: detail · spesifikasi: 09 · 13 · catatan: Setujui / Bayar: `payroll.manage` (P-09)
- Endpoint:
  - `GET /v1/payrolls/{id}` · izin payroll.view

### Laporan

#### AFMS-801 · Pusat Laporan
- Composable: `LaporanScreen` · rute: `laporan` · jenis: tab · spesifikasi: 38 · 12 · catatan: Audit Trail: `management`, `super-admin`
- Endpoint:
  - `GET /v1/reports` · izin report.view

#### AFMS-802 · Tampilan Laporan (generik)
- Composable: `TampilanLaporanScreen` · rute: `tampilan_laporan/{laporanId}` · jenis: layar · spesifikasi: 38 · 12 · catatan: satu-satunya layar lanskap
- Endpoint:
  - `GET /v1/reports/{id}` · izin report.view
  - `POST /v1/reports/{id}/exports` 🔁 · izin report.view

## 3. Layar yang TIDAK memanggil endpoint (lokal / state / komponen)

Tidak ada endpoint yang menyebut ID ini. Biasanya state, sheet, atau komponen lokal; **bukan** tanda API kurang.

(Tidak ada: setiap layar di tabel §7 disebut oleh minimal satu endpoint.)

## 4. Endpoint untuk Android yang tidak terhubung ke ID layar di §7

Kode `P-NN` = desain pelengkap untuk hal yang tidak digambar di prototipe (`docs/spec/rinci/15-desain-pelengkap.md`); tidak ada baris sendiri di tabel §7 (kecuali P-12). Endpoint yang melayaninya:

- P-09: `GET /v1/documents/{type}/{id}`, `POST /v1/payrolls/{id}/approve`, `POST /v1/payrolls/{id}/pay`
- P-02: `GET /v1/lookups/{name}`, `GET /v1/lookups/livestock`, `GET /v1/lookups/customers`
- P-11: `GET /v1/sales-orders/item-sources/carcasses`
- P-07: `POST /v1/employee-transfers`
- P-06: `POST /v1/employees`, `PATCH /v1/employees/{id}`
- P-08: `POST /v1/performance/{id}/notes`
- P-05: `POST /v1/tasks`
- P-04: `PATCH /v1/tasks/{id}`, `POST /v1/tasks/{id}/cancel`, `POST /v1/tasks/{id}/reopen`

Endpoint tanpa ID layar (umum/lintas layar):

- `GET /v1/health` · izin publik — kolom Layar: "—"
- `POST /v1/uploads` 🔁 · izin login — kolom Layar: "form berfoto/berkas (semua modul)"
- `POST /v1/employees/{id}/invitation` 🔁 · izin user.manage — kolom Layar: "AFMS-ABK-Form, Web §7.1 (Akun login)" (menyebut Web: kemungkinan khusus web/admin; konfirmasi sebelum memanggil dari aplikasi)

## 5. Endpoint khusus web/admin (100) — JANGAN dipanggil dari aplikasi

Ditandai "Web §…" di kontrak. Sengaja tidak ada di aplikasi (`docs/spec/SCOPE-MOBILE-VS-WEB.md`). Daftar lengkap: `afms-api/docs/ROUTES.md`.

## 6. Hal yang masih terbuka (memengaruhi aplikasi)
Lihat `afms-api/docs/MOBILE-ALIGNMENT.md` §2, §4, §6: izin peran `management`/`cold-storage`/`auditor`; varian beranda dari kode peran; push FCM belum ada; `Accept-Language` belum diimplementasikan (galat selalu Indonesia); kolom 5 laporan berbeda dari dummy (pakai `columns[].key` dari respons); timbang massal tidak punya endpoint (satu POST per ternak).
