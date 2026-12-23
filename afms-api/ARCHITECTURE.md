# ARCHITECTURE.md — Arsitektur AFMS API (Go)

Backend untuk **AFMS Mobile** (dan website AFMS). Dokumen ini menjelaskan *bagaimana* API dibangun; *apa* kontraknya ada di `docs/API-CONVENTIONS.md` dan `docs/endpoints/`.

> **Penggantian Laravel.** Backend ini **menggantikan** aplikasi AFMS lama yang berbasis Laravel; websitenya diganti SvelteKit (`../afms-web/`). Akibatnya API harus mencakup **seluruh** fungsi web lama, bukan hanya layar Android (kesenjangannya: `../afms-web/docs/SCOPE-WEB.md` §3), dan data lama harus dimigrasi ke PostgreSQL (hash kata sandi, nomor dokumen yang sudah terbit, audit trail, berkas). Pertanyaan terbuka: `../afms-web/docs/OPEN-QUESTIONS.md` W-18 dan W-19. Endpoint web/admin sudah didesain sebagai draf di `docs/endpoints/07-web-admin.md` (total 300); inventaris fitur Laravel lama (job latar, penjadwal, cache) masih dibutuhkan untuk memastikan paritas.

Tanda: **[Ada]** = sudah ada di kerangka kode ini dan teruji · **[Rencana]** = keputusan desain yang belum dikodekan.

## 1. Ringkasan keputusan

| Aspek | Keputusan | Alasan |
|---|---|---|
| Bentuk | **Modular monolith** — satu binari, satu database, modul per domain | 113 layar saling terkait erat (SO → nota → invoice → kwitansi → stok); transaksi lintas modul harus atomik. Tim kecil, satu farm–beberapa farm |
| Bahasa | Go ≥ 1.25 (sama dengan direktif `go` di `go.mod` dan image Docker; dijaga uji `TestGoModSamaDenganDockerfile`) | |
| HTTP | `net/http` + `http.ServeMux` (pola `METHOD /path/{id}`) dibungkus `httpx.Router` **[Ada]** | tanpa framework; registri rute bisa diperiksa uji |
| Gaya API | REST + JSON, aksi status sebagai sub-sumber daya (`POST /sales-orders/{id}/submit`) | cocok dengan alur layar; mudah di-cache dan di-audit |
| Database | PostgreSQL 16 **[Rencana]**; kerangka memakai adaptor memori **[Ada]** | transaksi, `numeric`, kunci baris untuk penomoran |
| Akses data | `pgx/v5` + **sqlc** (SQL ditulis tangan, kode Go dibangkitkan) **[Rencana]** | query eksplisit, tanpa ORM |
| Migrasi | berkas SQL bernomor di `migrations/`, dijalankan `golang-migrate` atau `goose` **[Rencana]**; `0001_core.sql` **[Ada]** | |
| Autentikasi | token opak (akses 15 menit, refresh 30 hari, dirotasi), hanya hash yang disimpan **[Ada]** | bisa dicabut seketika; tanpa pengelolaan kunci JWT |
| Kata sandi | PBKDF2-HMAC-SHA256, 600.000 iterasi (`crypto/pbkdf2`) **[Ada]** | pustaka standar |
| Otorisasi | izin `domain.action` per (pengguna, farm), wildcard `domain.*` dan `*` **[Ada]** | identik dengan `RBAC.md` aplikasi |
| Multi-farm | header `X-Farm-Id`; setiap baris data punya `farm_id` **[Ada di router]** | |
| Idempotensi | `Idempotency-Key` wajib pada semua `POST` bermutasi; respons disimpan 24 jam **[Ada]** | aplikasi dipakai di kandang dengan sinyal buruk |
| Uang / bobot | `int64` rupiah / `int64` gram, tidak pernah float **[Ada]** | |
| Log | `log/slog` JSON; tanpa body, query string, data pribadi, atau nominal **[Ada]** | |
| Ketergantungan luar | kerangka: **nol** (pustaka standar saja) **[Ada]** | |
| Berkas | penyimpanan objek kompatibel S3, URL bertanda tangan **[Rencana]** | |
| PDF & ekspor | dibuat server, pekerjaan latar untuk laporan besar **[Rencana]** | |

## 2. Struktur folder

```
afms-api/
  cmd/api/main.go                 titik masuk: konfigurasi, server, graceful shutdown
  internal/
    app/                          composition root
      app.go                      merakit modul → http.Handler
      routes_gen.go               DIBANGKITKAN: registri semua endpoint pada desain
      seed.go                     data contoh mode dev
      app_test.go                 uji end-to-end lewat HTTP
    platform/                     kode lintas modul, tanpa aturan bisnis
      apperr/                     galat aplikasi → amplop galat
      auth/                       Principal, hash kata sandi
      config/                     variabel lingkungan AFMS_*
      httpx/                      router, rantai middleware, respons, paging, kursor
      id/                         UUID v7, token opak
      idem/                       penyimpanan kunci idempotensi
      rbac/                       evaluasi izin
    modules/
      identity/                   login, sesi, /v1/me            [Ada]
      expense/                    Biaya — IMPLEMENTASI ACUAN      [Ada]
      <modul lain>/               satu paket per kolom Handler di indeks endpoint
  migrations/                     SQL bernomor
  tools/routegen/                 docs/endpoints/*.md → routes_gen.go + docs/ROUTES.md
  docs/
    API-CONVENTIONS.md            kontrak umum
    ROUTES.md                     DIBANGKITKAN: indeks semua endpoint
    DATA-MODEL.md                 tabel & relasi
    endpoints/NN-*.md             desain endpoint per domain (sumber kebenaran kontrak)
```

`internal/` mencegah paket diimpor dari luar modul. Modul **tidak saling mengimpor paket satu sama lain**; kebutuhan lintas modul dinyatakan sebagai *port* (antarmuka kecil) di modul pemakai dan dipenuhi di `internal/app`.

## 3. Susunan satu modul

Empat berkas, tiga lapis. Tiru `internal/modules/expense`.

| Berkas | Lapis | Isi | Boleh mengimpor |
|---|---|---|---|
| `<modul>.go` | domain | tipe, konstanta enum, **port** (`Repo`, port ke modul lain) | pustaka standar |
| `service.go` | aplikasi | validasi, aturan bisnis, transisi status, `AllowedActions` | domain, `platform/apperr`, `platform/auth` |
| `handler.go` | antarmuka | decode request, panggil service, bentuk DTO, daftarkan rute | service, `platform/httpx` |
| `memory.go` / `postgres.go` | infrastruktur | adaptor port | domain |

Aturan:
- **Handler tidak memuat aturan bisnis**; service tidak mengenal `http`.
- **DTO terpisah dari tipe domain.** Field uang pada modul yang juga dibuka peran tanpa `finance.view` bertipe pointer + `omitempty` dan diisi hanya bila `principal.CanSeeMoney()` — field itu *hilang* dari JSON, bukan `null`.
- **Validasi dua tahap**: (1) bentuk — kumpulkan semua galat field sekaligus (`apperr.Validation`) → `422 validation_failed`; (2) aturan yang butuh data lain → galat bisnis tunggal (`period_closed`, `insufficient_stock`, `reference_not_found`, `state_conflict`).
- **Pesan galat** memakai kalimat persis dari spesifikasi layar; kalimat itu hidup di service, bukan di handler.
- **`allowed_actions`** dihitung satu fungsi per modul dari (izin × status × sumber); aplikasi hanya menampilkan tombol dari daftar itu.
- **Lingkup farm**: setiap metode `Repo` menerima `farmID`; data farm lain dibalas `404`.
- Waktu diambil dari `now func() time.Time` di service agar bisa diuji.

## 4. Alur satu permintaan

```
klien ─► httpx.Router.ServeHTTP
          ├─ X-Request-Id (buat bila kosong) + log akses + recover panic
          └─ rantai per rute (dari httpx.Route):
               pemeliharaan? ─► 503 maintenance
               versi aplikasi < minimum? ─► 426 upgrade_required
               Bearer token ─► identity.Service.Authenticate ─► 401 unauthenticated
               X-Farm-Id + keanggotaan ─► 400 / 403 farm_forbidden
               izin rute ─► 403 forbidden
               Idempotency-Key (rute 🔁) ─► putar ulang respons tersimpan | 409 | 422
               handler ─► service ─► repo (satu transaksi)
          ◄─ { "data": … } | { "error": … }
```

Setiap baris tabel **Indeks endpoint** di `docs/endpoints/*.md` menjadi satu `httpx.Route` (method, path, izin, layar, handler, 🔁). `tools/routegen` membangkitkan `internal/app/routes_gen.go` dari tabel itu; endpoint yang belum punya handler didaftarkan sebagai **stub 501** sehingga autentikasi, izin, lingkup farm, dan kewajiban `Idempotency-Key` sudah ditegakkan sejak awal. Mengimplementasikan endpoint = menulis handler dan memanggil `router.Handle` dengan `Route` yang sama; stub-nya otomatis tergantikan.

## 5. Modul dan batasnya

| Dokumen desain | Paket Go (kolom Handler) | Layar |
|---|---|---|
| `endpoints/01-inti-umum.md` | `identity` `account` `meta` `home` `menu` `scan` `search` `notification` `document` `upload` `lookup` `health` | 001–015, 901–906, P-12 |
| `endpoints/02-ternak.md` | `livestock` `intake` `weighing` `health` `quarantine` `exit` `mortality` | 101–119 |
| `endpoints/03-kandang-stok.md` | `pen` `transfer` `handover` `stock` `purchase` `feeding` | 201–209, 301–310 |
| `endpoints/04-pemotongan-gudang.md` | `slaughter` `carcass` `coldstorage` `product` | 401–413 |
| `endpoints/05-penjualan.md` | `customer` `salesorder` `weighnote` `invoice` `receipt` `deliverynote` `payment` `shipment` `service` | 501–521 |
| `endpoints/06-keuangan-tim-laporan.md` | `expense` `revenue` `profitability` `partner` `employee` `task` `stafftransfer` `performance` `payroll` `report` | 601–606, 701–712, 801–802 |

Efek lintas modul yang harus **atomik dalam satu transaksi** (dijalankan service pemilik aksi lewat port, bukan lewat pemanggilan HTTP):

| Aksi | Efek |
|---|---|
| Submit Sales Order | buat Nota Timbang + Invoice (kwitansi terbit saat pembayaran dicatat); tandai ternak/stok *dipesan*; catat Timbang Jual bila bobot berbeda |
| Catat pembayaran | perbarui sisa invoice & status; terbitkan satu kwitansi untuk pembayaran itu |
| Pengiriman berangkat | kurangi stok cold storage (tidak boleh minus); status SO → dikirim |
| Invoice terbit | pendapatan terposting; ternak tercatat keluar |
| Input bobot potong | buat karkas *fresh*; ternak tercatat keluar (pemotongan) |
| Terima ke cold storage | buat stok produk + lokasi; karkas → tersimpan |
| Pemberian pakan / pemakaian | kurangi stok; alokasi biaya ke kandang |
| Pembelian persediaan | tambah stok; posting biaya *Sistem* |
| Catat kematian | status ternak → mati; ternak tercatat keluar |
| Akhiri karantina / mutasi | pindahkan ternak; ubah status |
| Bayar gaji | posting biaya *Sistem*; buat slip |

Pekerjaan yang boleh tertunda (notifikasi, pembuatan PDF, ekspor laporan) memakai **transactional outbox**: baris `outbox` ditulis dalam transaksi yang sama, lalu diproses pekerja latar **[Rencana]**.

## 6. Penyimpanan

- **Sekarang [Ada]**: adaptor memori per modul (`memory.go`), hanya untuk `AFMS_ENV=dev` dan uji. `app.New` menolak berjalan di luar mode dev.
- **Target [Rencana]**: PostgreSQL. Langkah per modul: tulis migrasi → tulis query `sqlc` → buat `postgres.go` yang memenuhi port `Repo` yang sama → ganti perakitan di `internal/app`. Service dan handler tidak berubah.
- **Transaksi**: service menerima `Tx` lewat port `UnitOfWork.Do(ctx, func(ctx) error)`; repo mengambil transaksi dari `context`. Satu permintaan bermutasi = satu transaksi.
- **Penomoran dokumen**: tabel `document_sequences (farm_id, prefix, year, month, last)` dikunci `SELECT … FOR UPDATE` di dalam transaksi pembuat dokumen.
- **Kunci optimistik**: kolom `version` dinaikkan pada tiap `UPDATE … WHERE version = $n`.
- **Idempotensi**: tabel `idempotency_keys`; baris dibuat di awal permintaan (status *proses*), diisi respons di akhir.
- **Audit**: tabel `audit_log` ditulis dalam transaksi yang sama dengan mutasinya.

Rincian tabel: `docs/DATA-MODEL.md`.

## 7. Keamanan

- Token hanya disimpan sebagai SHA-256; pemakaian ulang refresh token lama mencabut semua sesi pengguna **[Ada]**.
- Login: 5 percobaan gagal per menit per (email, IP) → `429` + `Retry-After` **[Ada, per proses]**; produksi memakai penyimpanan bersama (tabel/Redis) **[Rencana]**. Verifikasi kata sandi tetap dijalankan untuk email tak terdaftar agar waktu respons tidak membocorkan keberadaan akun **[Ada]**.
- Izin diperiksa di router *sebelum* handler; pemeriksaan tambahan berbasis data (lingkup diri, status) di service.
- Field uang tidak pernah dikirim tanpa izin (§3). ABK tidak menerima rupiah di endpoint mana pun, termasuk pencarian, notifikasi, dan laporan.
- Decoder JSON ketat (field tak dikenal → 400), body dibatasi 1 MiB **[Ada]**.
- Tidak ada rahasia di repo; kata sandi akun contoh dibaca dari `AFMS_DEV_PASSWORD` **[Ada]**.
- TLS diterminasi di reverse proxy; API hanya menerima dari proxy. `clientIP` membaca alamat koneksi — sesuaikan bila proxy tepercaya menyetel `X-Forwarded-For`.
- CORS: **tidak diperlukan** untuk web (Worker SvelteKit memanggil API dari sisi server; Android native tidak terkena CORS). Aktifkan hanya bila nanti ada klien browser langsung.

### 7a. Penyesuaian untuk topologi web di Cloudflare Worker + API di VPS

| # | Masalah | Akibat bila dibiarkan | Penyesuaian yang diperlukan |
|---|---|---|---|
| 1 | IP klien. Di belakang proxy/Cloudflare semua permintaan web tampak dari satu IP | Batas login 5/menit per (email, IP) tidak adil | **[Ada]** `platform/clientip`: (a) **rahasia edge** — Worker mengirim `X-Afms-Edge-Secret` (= `AFMS_EDGE_SECRET`) dan `X-Afms-Client-Ip`; dipercaya hanya bila rahasia cocok (IP Cloudflare saja tidak cukup: siapa pun bisa lewat Cloudflare); (b) `AFMS_TRUSTED_PROXIES` (CIDR) → baca `CF-Connecting-IP` / `X-Forwarded-For` (dari kanan) hanya bila koneksi dari proxy itu; (c) selain itu alamat koneksi. Diuji `clientip_test.go` |
| 2 | Refresh yang dipakai ulang membatalkan **semua** sesi | Worker tak punya memori bersama: dua refresh paralel dengan token yang sama → pengguna web ter-logout acak | **[Ada]** `identity.RefreshGrace` = 30 detik: refresh token yang baru dirotasi masih diterima (menerbitkan pasangan baru, tanpa mencabut sesi); access token lama tetap berlaku sampai maks. 30 detik setelah rotasi. Di luar itu, pemakaian ulang mencabut semua sesi. Diuji `identity/service_test.go` (jam terkendali). Catatan: dalam masa toleransi, pencuri yang memegang token bocor juga diterima — risiko diterima demi keandalan web |
| 3 | Rate limit & WAF | API publik (dipanggil Android langsung) | Cloudflare (proxy/WAF) di depan API atau Tunnel; batasi asal VPS ke IP Cloudflare bila memakai proxy |
| 4 | Header `Idempotent-Replayed`, `Retry-After`, `Content-Disposition` | BFF harus meneruskannya ke browser | Dicatat di `afms-web`; tidak ada perubahan API |

## 8. Pengujian

| Lapis | Cara | Status |
|---|---|---|
| Unit | `rbac`, validasi service | **[Ada]** `rbac_test.go` |
| End-to-end HTTP | `httptest` terhadap `app.New`: login, rotasi refresh, biaya (idempotensi, validasi, periode tutup, eartag, versi basi), otorisasi | **[Ada]** `app_test.go` |
| Kontrak rute | setiap endpoint pada desain terdaftar tanpa benturan pola dan menolak tanpa token | **[Ada]** `TestSemuaRuteDesainTerdaftar` |
| Integrasi DB | PostgreSQL sungguhan (container) per adaptor `postgres.go` | **[Rencana]** |
| Peran × endpoint | matriks izin dari indeks endpoint; uji khusus “ABK tidak menerima field 💰” per modul | **[Rencana]** |

Perintah: `go build ./... && go vet ./... && go test ./...`.

## 9. Operasional

| Hal | Rancangan |
|---|---|
| Konfigurasi | variabel `AFMS_ENV`, `AFMS_ADDR`, `AFMS_DATABASE_URL`, `AFMS_MIN_APP_VERSION`, `AFMS_MAINTENANCE`, `AFMS_DEV_PASSWORD` |
| Kesehatan | `GET /v1/health` (tanpa token) |
| Pemeliharaan | `AFMS_MAINTENANCE=true` → semua endpoint kecuali `health`/`meta` membalas `503 maintenance` |
| Versi minimum aplikasi | `AFMS_MIN_APP_VERSION` → `426 upgrade_required` untuk `X-App-Platform: android` di bawahnya |
| Henti rapi | SIGINT/SIGTERM → `Shutdown` 15 detik **[Ada]** |
| Batas waktu | header 5 d, baca 15 d, tulis 30 d **[Ada]** |
| Observabilitas | log JSON ber-`request_id`; metrik & trace OpenTelemetry **[Rencana]** |
| Deploy | satu container tanpa state; migrasi dijalankan sebagai langkah terpisah sebelum rilis **[Rencana]** |

## 10. Urutan implementasi yang disarankan

Mengikuti fase aplikasi (`../docs/spec/TASK-PLAN.md`) agar aplikasi bisa berpindah dari `FakeRepository` ke API per modul:

1. PostgreSQL + migrasi inti + adaptor `identity` dan `idem` · `account`, `meta`, `lookup`, `upload`
2. `home`, `menu`, `notification`, `search`, `scan`
3. `livestock`, `intake`, `weighing`, `health`, `quarantine`, `mortality`, `exit`
4. `pen`, `transfer`, `handover`
5. `stock`, `purchase`, `feeding`
6. `employee`, `task`, `stafftransfer`, `performance`, `payroll`
7. `slaughter`, `carcass`, `coldstorage`, `product`
8. `customer`, `salesorder`, `weighnote`, `invoice`, `receipt`, `payment`, `deliverynote`, `shipment`, `service`
9. `expense` (adaptor PostgreSQL), `revenue`, `profitability`, `partner`
10. `report`, `document` (PDF)

Tiap modul selesai bila: handler terdaftar menggantikan stub, uji end-to-end mencakup setiap galat di dokumen endpointnya, dan uji peran membuktikan field 💰 tidak bocor.
