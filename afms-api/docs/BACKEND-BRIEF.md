# Brief agen — mengimplementasikan endpoint AFMS API di PostgreSQL

Root repo: `c:\Users\who i am\project\afms -design` (Windows, Git Bash). Beberapa agen bekerja bersamaan pada **domain berbeda**; aturan di bawah mencegah saling menimpa. Tugas Anda: mengganti stub `501` endpoint domain Anda dengan implementasi nyata di PostgreSQL, sesuai kontrak di `afms-api/docs/endpoints/`.

## 1. Baca dulu (urut)
1. `afms-api/AGENTS.md` (aturan keras API), `afms-api/ARCHITECTURE.md`, `afms-api/docs/API-CONVENTIONS.md` (§2 tipe, §4 amplop, §5 paging, §6 galat, §7 idempotensi, §8 izin & field 💰), `afms-api/docs/DATA-MODEL.md` (konvensi tabel + katalog).
2. **Kontrak domain Anda**: `afms-api/docs/endpoints/NN-*.md` (field, enum, galat, aturan persis) + bagian "Asumsi & pertanyaan" (ikuti *default* tertulis).
3. **Modul acuan yang SUDAH berjalan di PostgreSQL**: `afms-api/internal/modules/expense/` (`expense.go` domain+port, `service.go` aturan, `handler.go` HTTP+DTO, `postgres.go` SQL, `system.go` posting lintas modul) dan `internal/modules/identity/`. Tiru susunan, pola validasi (`apperr.Validation` semua galat sekaligus), `allowed_actions`, DTO terpisah dari domain, kursor paging.
4. Infrastruktur: `internal/platform/{db,migrate,docseq,period,audit,idem,httpx,apperr,auth,rbac,id}`, `internal/testdb`, `internal/app/{wire.go,seed.go,app_test.go}`, `migrations/0001_core.sql`.
5. Data contoh (untuk bentuk & seed): `dummy-data/NN-*/` (+ `dummy-data/_shared.json`, `dummy-data/README.md` — ketidakselarasan lintas domain diketahui). Kontrak menang atas data contoh.

## 2. Ruang kerja terisolasi (WAJIB)
Jangan menjalankan build/tes langsung di `afms-api/` repo (agen lain menulis di sana).
```sh
R="c:/Users/who i am/project/afms -design/afms-api"; S="$TEMP/ab-<nama-anda>"; rm -rf "$S"; cp -r "$R" "$S"; cd "$S"
export AFMS_TEST_DATABASE_URL="postgres://postgres@127.0.0.1:55432/postgres?sslmode=disable"   # server PostgreSQL 16 lokal SUDAH berjalan
```
Tiap tes membuat basis data sendiri (`testdb.New(t)`), jadi tes paralel antar-agen aman. Kembangkan & verifikasi di `$S`; setelah hijau, salin **hanya berkas milik Anda** ke repo (§3). Jangan menjalankan `go mod tidy` yang menambah dependensi; **tanpa dependensi baru** (pgx sudah ada).

## 3. Kepemilikan berkas
- **Milik Anda**: `internal/modules/<modul>/**` (paket Go bernama modul Anda), `migrations/<RENTANG>_<modul>*.sql`, `internal/app/wire_<modul>.go` (isi `register<Modul>`; pakai `w.Handle("GET", "/v1/…", handler)` — metadata rute otomatis dari desain), `internal/app/seed_<modul>.go` (isi `seed<Modul>`), dan uji `internal/app/<modul>_test.go` + uji di dalam paket modul.
- **Rentang nomor migrasi**: kandang 0100–0199 · ternak 0200–0299 · gudang 0300–0399 · penjualan 0400–0499 · keuangan 0500–0549 · tim 0550–0599 · umum 0600–0649 · admincore 0700–0749 · admintools 0750–0799. (0900 = FK lintas domain, ditulis koordinator.)
- **DILARANG menyunting**: `0001_core.sql` dan migrasi agen lain, `internal/platform/**`, `internal/modules/{expense,identity}` (bila butuh perubahan, tulis di laporan), `internal/app/{app,wire,seed,app_test}.go`, `routes_gen.go`, `docs/endpoints/*`, `go.mod`/`go.sum`, folder agen lain.

## 4. Aturan migrasi
Tanpa `BEGIN/COMMIT` (runner membungkus). Konvensi `DATA-MODEL.md`: `id uuid` (UUID v7 dari aplikasi, `id.New()`), `farm_id uuid NOT NULL REFERENCES farms(id)` di tabel bisnis, uang `bigint` (`*_amount`), bobot `bigint` gram (`*_weight_g`), `version integer` bila bisa di-PATCH, enum = `text` + `CHECK` bernilai persis enum API, `UNIQUE (farm_id, number)` pada dokumen, indeks diawali `farm_id`, tanpa hapus fisik transaksi. **FK hanya ke tabel `0001_core` dan tabel migrasi Anda sendiri.** Rujukan ke tabel domain LAIN (pen, ternak, supplier, mitra, customer, …) = kolom `uuid` biasa dengan komentar `-- FK→<tabel>(id) di 0900`; catat semuanya di laporan (nama kolom → tabel tujuan). Alasan: modul dites terisolasi tanpa migrasi domain lain.

## 5. Aturan lintas modul
- **Dilarang mengimpor paket modul domain lain** dan dilarang `SELECT/UPDATE` tabel domain lain. Pengecualian: paket `expense` (infrastruktur): `expense.PostSystem(ctx, d.Q(ctx), SystemInput{…})` memposting/memperbarui biaya sistem idempoten per `SourceRef`, `expense.VoidSystem(…)` membatalkannya.
- Kebutuhan data/efek di domain lain = **port**: interface kecil yang DIDEFINISIKAN di paket Anda (`ports.go`), dipakai service Anda; uji memakai fake di paket Anda. Koordinator menulis adaptor SQL/pemanggilan modul sebenarnya di `internal/app/wire_*.go` saat integrasi. Beri dokumentasi tiap metode (semantik, transaksi, galat) dan **daftar semua port di laporan akhir**.
- Port harus ikut transaksi permintaan: kirim `ctx` apa adanya (transaksi dibawa lewat `ctx`; repositori memakai `d.Q(ctx)`).
- Periode tertutup: `period.IsClosed(ctx, q, farmID, date)` → galat bisnis `period_closed` (lihat `apperr` & pola di `expense/service.go`).

## 6. Aturan implementasi (ringkas; lengkap di AGENTS.md API)
- Kontrak adalah hukum: path, field, enum, kode galat, kalimat pesan dari dokumen. Jangan mengubah bentuk respons.
- **Transaksi**: router membuka SATU transaksi untuk tiap POST/PATCH/PUT/DELETE dan membatalkannya bila handler mengembalikan galat apa pun. Jangan commit/rollback sendiri. Baca-saja yang butuh snapshot konsisten (daftar + ringkasan) → `d.InReadTx(ctx, …)`. Efek yang harus bertahan walau permintaan berakhir galat jarang ada; bila perlu pakai `d.Pool()` dengan komentar alasan (contoh: `identity.RevokeUserSessions`).
- **Penguncian**: `SELECT … FOR UPDATE` pada baris induk (saldo stok, stok produk, ternak) sebelum memeriksa/menulis; nomor dokumen lewat `docseq.Next` di transaksi pembuat; invarian "satu ternak satu dokumen aktif" lewat indeks unik parsial.
- **Setiap query berlingkup `farm_id`**; sumber daya farm lain → 404 (bukan 403).
- **Uang 💰** dihilangkan dari JSON bila peminta tak berizin (pointer + `omitempty`); tulis uji "peran tanpa izin tidak menerima field itu". ABK tidak pernah menerima rupiah. Izin diperiksa dari `Principal.Can(...)`, bukan nama peran.
- **Idempotensi**: router menangani `Idempotency-Key` untuk rute 🔁; Anda hanya memastikan efek dalam satu transaksi.
- **Audit**: `audit.Write(ctx, d.Q(ctx), audit.Entry{…})` untuk mutasi penting (tanpa nominal mentah/data pribadi di teks bebas).
- **Optimistic lock**: `version` + `WHERE version = $n` → 0 baris = `stale_version`.
- Waktu: tanggal kalender farm `Asia/Jakarta` (`httpx.ParseDate/FormatDate`); jangan `time.Now()` langsung di service (injeksi `now`).
- Komentar/pesan pengguna Bahasa Indonesia; identifier Inggris.

## 7. Seed dev
`seed<Modul>(ctx, d)` mengisi data contoh KECIL tapi koheren untuk web (idempoten: `ON CONFLICT DO NOTHING`; farm = `DevFarmID`; user dari `SeedDev`). Pakai ID/nilai dari `dummy-data/NN-*/` bila memudahkan; rujukan lintas domain boleh uuid tetap dari `dummy-data/_shared.json` (FK baru ditambah di 0900 setelah seed koheren). Jangan membuat seed yang gagal bila tabel domain lain belum ada — seed hanya menyentuh tabel milik Anda.

## 8. Verifikasi (di `$S`)
`gofmt -l .` kosong · `go vet ./...` bersih · `go test ./...` hijau (uji modul + `internal/app/<modul>_test.go`) · **setiap endpoint domain Anda terdaftar** (hitung via `go test` yang membandingkan dengan `designedRoutes`, atau skrip) · tiap baris tabel galat di dokumen diuji · uji per peran (`superadmin|manager|abk|finance@afms.test`, sandi `testPassword` pada harness; izin dari seed) termasuk 403, 💰 hilang, lingkup farm (404), replay idempoten untuk 🔁, dan uji konkurensi (goroutine paralel) untuk penomoran/saldo/penguncian bila relevan. Jalankan uji berulang (`-count=2`) untuk mendeteksi ketergantungan antar uji.

## 9. Laporan akhir (singkat, Bahasa Indonesia)
Endpoint yang diimplementasikan (n dari N, daftar yang ditunda & alasan) · tabel & migrasi dibuat · hasil verifikasi (jumlah uji, `-count=2`, konkurensi) · **Port yang didefinisikan** (paket, nama, semantik) · **Kolom lintas domain tanpa FK** (kolom → tabel tujuan) · seed yang dibuat · ambiguitas/deviasi dari kontrak/hal janggal di dokumen.
