# AFMS API

Backend Go untuk **AFMS Mobile** (Alfatihah Farm Management System). Folder ini berdiri sendiri — terpisah dari paket spesifikasi aplikasi Android di `../docs/spec/` — dan berisi **desain API lengkap** beserta **kerangka kode yang bisa dijalankan**.

> **Menggantikan aplikasi Laravel lama.** Kontrak di sini baru mencakup kebutuhan Android; fungsi web lama yang belum tercakup tercatat di `../afms-web/docs/SCOPE-WEB.md` §3, dan migrasi data di `../afms-web/docs/OPEN-QUESTIONS.md` W-18.

## Isi

| Berkas | Isi |
|---|---|
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | arsitektur: modular monolith, susunan modul, alur permintaan, penyimpanan, keamanan, urutan implementasi |
| [`docs/API-CONVENTIONS.md`](docs/API-CONVENTIONS.md) | kontrak umum: tipe data, header, amplop respons, galat, idempotensi, izin, berkas |
| [`docs/ROUTES.md`](docs/ROUTES.md) | indeks **300 endpoint** (dibangkitkan) |
| [`docs/endpoints/`](docs/endpoints) | desain endpoint per domain: enum, skema, request, respons, galat, aturan bisnis |
| [`docs/PERMISSIONS.md`](docs/PERMISSIONS.md) | izin yang dipakai endpoint × peran contoh (dibangkitkan) |
| [`docs/DATA-MODEL.md`](docs/DATA-MODEL.md) | katalog tabel dan invarian |
| [`docs/OPEN-QUESTIONS.md`](docs/OPEN-QUESTIONS.md) | keputusan produk/backend yang masih terbuka |
| [`migrations/0001_core.sql`](migrations/0001_core.sql) | DDL tabel inti + modul Biaya |
| `cmd/`, `internal/`, `tools/` | kerangka kode Go |

| Dokumen endpoint | Domain | Layar | Endpoint |
|---|---|---|---|
| [`01-inti-umum`](docs/endpoints/01-inti-umum.md) | auth, akun, beranda, menu, scan, pencarian, notifikasi, dokumen, unggah, lookup | 001–015, 901–906 | 21 |
| [`02-ternak`](docs/endpoints/02-ternak.md) | ternak, ternak masuk, timbang, kesehatan, karantina, ternak keluar, kematian | 101–119 | 33 |
| [`03-kandang-stok`](docs/endpoints/03-kandang-stok.md) | kandang, blok, mutasi, serah terima, stok, pembelian, pakan | 201–209, 301–310 | 35 |
| [`04-pemotongan-gudang`](docs/endpoints/04-pemotongan-gudang.md) | pemotongan, karkas, cold storage, produk | 401–413 | 24 |
| [`05-penjualan`](docs/endpoints/05-penjualan.md) | customer, sales order, nota, invoice, kwitansi, surat jalan, pembayaran, pengiriman | 501–521 | 43 |
| [`06-keuangan-tim-laporan`](docs/endpoints/06-keuangan-tim-laporan.md) | biaya, pendapatan, profitabilitas, mitra, ABK, tugas, performa, gaji, laporan | 601–606, 701–712, 801–802 | 43 |
| [`07-web-admin`](docs/endpoints/07-web-admin.md) | **web/admin**: pengaturan, master data, user/role/izin, audit, tutup periode & adjustment, dashboard, trace, impor/ekspor, label, void/batal/revisi, mitra tulis, gaji | — (web, `afms-web/DESIGN.md`) | 101 |

## Status

| Bagian | Status |
|---|---|
| Kontrak 300 endpoint (199 untuk Android + 101 untuk web/admin) | draf lengkap — tiap dokumen punya bagian *Asumsi & pertanyaan*; **belum ditinjau tim produk/backend** |
| Implementasi 300 endpoint | **seluruhnya ada** di PostgreSQL (pgx); modular monolith; satu transaksi per permintaan tulis |
| Platform (router, galat, izin, sesi, idempotensi, paging, penguncian periode, audit) | diimplementasikan dan teruji |
| Uji | per modul dan lintas domain (`internal/app`, FK produksi utuh). **Uji penuh memakan ±25–40 menit** (tiap uji membuat basis data sendiri): jalankan dengan `-timeout 60m` |
| Smoke ke biner nyata | basis data kosong → migrasi + seed dev → login 4 peran → semua GET tanpa parameter: tanpa respons 5xx |
| Spesifikasi OpenAPI | **belum** — kontrak berupa Markdown |
| **Belum terbukti** | beban/performa; `-race` (cgo mati di mesin pengembangan); surel/notifikasi dorong nyata; penyimpanan berkas selain disk lokal; pekerja latar di produksi; migrasi data dari aplikasi Laravel lama (W-18) |
| **Keputusan produk terbuka** | izin peran `management`/`cold-storage`/`auditor`; bobot KPI; laporan Farm Manager (36 dari 43); rumus settlement mitra; timbang massal atomik — lihat `docs/OPEN-QUESTIONS.md` dan `docs/INTEGRATION-TODO.md` |

## Menjalankan

Butuh Go ≥ 1.25 dan PostgreSQL 16. Satu-satunya ketergantungan luar: `pgx` v5.

```sh
# server dev: migrasi dan seed berjalan otomatis di AFMS_ENV=dev (AFMS_AUTO_MIGRATE=false untuk mematikan)
AFMS_ENV=dev AFMS_DEV_PASSWORD='<kata sandi pilihan Anda>' \
AFMS_DATABASE_URL='postgres://user:pass@127.0.0.1:5432/afms?sslmode=disable' go run ./cmd/api

# produksi: terapkan migrasi secara eksplisit, lalu jalankan servernya
AFMS_ENV=prod AFMS_DATABASE_URL=... go run ./cmd/api migrate
```

Uji integrasi butuh server PostgreSQL yang boleh membuat basis data sementara:

```sh
export AFMS_TEST_DATABASE_URL='postgres://postgres@127.0.0.1:5432/postgres?sslmode=disable'
go build ./... && go vet ./... && go test ./... -timeout 60m
```

Tanpa `AFMS_TEST_DATABASE_URL`, uji basis data **dilewati (bukan gagal)** — periksa keluarannya agar tidak mengira lulus. Untuk seluruh stack (db + api + web) lihat `../DEV.md` dan `../afms.sh`.

Variabel lingkungan: `AFMS_ENV`, `AFMS_ADDR`, `AFMS_DATABASE_URL` (wajib), `AFMS_AUTO_MIGRATE`, `AFMS_DEV_PASSWORD` (dev), `AFMS_MIN_APP_VERSION`, `AFMS_MAINTENANCE`, `AFMS_TRUSTED_PROXIES` (CIDR proxy tepercaya, koma) dan `AFMS_EDGE_SECRET` (rahasia bersama dengan Worker web; lihat `ARCHITECTURE.md` §7a). Untuk berkas: **`AFMS_FILE_SIGNING_KEY`** (kunci HMAC URL unduhan — **wajib tetap di produksi**; kosong = acak per proses, sehingga URL yang sudah terbit batal setiap restart), `AFMS_PUBLIC_BASE_URL` (alamat publik API), `AFMS_UPLOAD_DIR` (direktori unggahan), dan `AFMS_WEB_URL`/`AFMS_WEB_BASE_URL` (tautan undangan; salah satunya cukup).

Mode dev membuat empat akun contoh (`superadmin@afms.test`, `manager@afms.test`, `abk@afms.test`, `finance@afms.test`) dengan kata sandi dari `AFMS_DEV_PASSWORD`; tanpa variabel itu tidak ada akun yang dibuat. Farm contoh: `01930000-0000-7000-8000-000000000001`.

```sh
curl -s localhost:8080/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"finance@afms.test","password":"<kata sandi>"}'

curl -s localhost:8080/v1/expenses \
  -H "Authorization: Bearer <access_token>" \
  -H "X-Farm-Id: 01930000-0000-7000-8000-000000000001"
```

Setiap permintaan di luar `/v1/auth`, `/v1/me`, `/v1/farms`, dan `/v1/meta` wajib membawa header `X-Farm-Id`.

Berkas yang diunduh (ekspor, laporan, PDF dokumen, foto/bukti) dilayani lewat URL bertanda tangan di luar `/v1`: `/files/`, `/files/uploads/`, dan `/dokumen-files/` (dirakit oleh `App.Handler()`).

## Mengubah kontrak

Dokumen `docs/endpoints/*.md` adalah sumber kebenaran. Setelah mengubah tabel **Indeks endpoint**:

```sh
go run ./tools/routegen    # memperbarui internal/app/routes_gen.go dan docs/ROUTES.md
go test ./...              # memastikan tidak ada benturan pola rute
```

`routegen` menolak indeks yang salah bentuk: method tak dikenal, path di luar pola `/v1/kebab-case/{param}`, izin bukan satu string, handler bukan `modul.Fungsi`, rute ganda, atau dua path yang hanya berbeda nama parameter.

## Hubungan dengan aplikasi Android

Aplikasi dibangun dengan `FakeRepository` (lihat `../docs/spec/ARCHITECTURE.md` §9). Setelah kontrak di sini disahkan, tiap `Repository` aplikasi diganti implementasi Retrofit terhadap endpoint modulnya; pemetaan `error.code` → tampilan ada di `docs/API-CONVENTIONS.md` §6, dan tombol aksi mengikuti `allowed_actions`.
