# AGENTS.md — Instruksi untuk agent coding (AFMS API, Go)

Berlaku untuk folder `afms-api/` saja. Aplikasi Android punya `AGENTS.md` sendiri di root repo.

## 1. Urutan baca
1. `README.md` — status dan cara menjalankan.
2. `ARCHITECTURE.md` — susunan modul, alur permintaan, aturan lapisan.
3. `docs/API-CONVENTIONS.md` — kontrak umum (wajib dihafal: §2 tipe, §4 amplop, §6 galat, §7 idempotensi, §8 izin & field 💰).
4. `docs/endpoints/NN-*.md` modul yang dikerjakan + `docs/OPEN-QUESTIONS.md`.
5. `internal/modules/expense/` — **implementasi acuan**; tiru susunannya.

## 2. Aturan keras
1. **Dokumen endpoint adalah kontrak.** Nama path, field, enum, kode galat, dan kalimat pesan diambil persis dari `docs/endpoints/`. Jangan mengubah bentuk respons tanpa mengubah dokumennya lebih dulu.
2. **Jangan menjawab sendiri pertanyaan terbuka.** Butir bertanda ⚠ dan isi `docs/OPEN-QUESTIONS.md` adalah keputusan produk; implementasikan *default* yang tertulis dan sebutkan di PR.
3. **Uang `int64` rupiah, bobot `int64` gram.** Tidak ada `float` untuk keduanya, di kode maupun SQL.
4. **Field uang (💰) tidak pernah dikirim tanpa izinnya** — dihilangkan dari JSON (pointer + `omitempty`), bukan `null`, bukan `0`. Setiap modul yang punya field 💰 wajib punya uji “peran tanpa izin tidak menerima field itu”.
5. **Setiap query berlingkup `farm_id`.** Data farm lain dibalas `404`, bukan `403`.
6. **Setiap `POST` bermutasi terdaftar dengan `Idempotent: true`** dan seluruh efeknya berada dalam satu transaksi.
7. **Otorisasi dari izin, bukan nama peran.** `Principal.RoleCode` hanya untuk label dan varian beranda.
8. **Handler tanpa aturan bisnis; service tanpa `net/http`.** Modul tidak saling mengimpor — kebutuhan lintas modul lewat port yang dirakit di `internal/app`.
9. **Validasi mengembalikan semua galat field sekaligus** (`apperr.Validation`), baru kemudian aturan bisnis.
10. **Log tanpa body, query string, data pribadi, atau nominal.**
11. **Tanpa ketergantungan baru** di luar yang tercantum di `ARCHITECTURE.md` §1 tanpa alasan tertulis di PR.
12. **Tidak ada rahasia atau kredensial bawaan di repo.**

## 3. Mengimplementasikan satu endpoint
1. Baca bagian endpoint itu di `docs/endpoints/` (field, galat, aturan, `allowed_actions`).
2. Domain: tambah tipe dan metode port di `<modul>.go`.
3. Service: validasi → aturan bisnis → panggil repo; kalimat galat dari dokumen.
4. Adaptor: `memory.go` untuk uji; `postgres.go` + migrasi untuk produksi.
5. Handler: DTO terpisah dari tipe domain; daftarkan dengan `router.Handle(httpx.Route{…})` memakai **nilai yang sama persis** dengan baris indeks (method, path, izin, 🔁). Stub `501`-nya otomatis tergantikan.
6. Uji end-to-end di `internal/app` atau paket modul: jalur sukses, **setiap** baris tabel galat, peran tanpa izin, lingkup farm, pemutaran ulang idempoten.
7. `gofmt -l . && go vet ./... && go test ./...` harus bersih.

## 4. Mengubah kontrak
Ubah `docs/endpoints/*.md` → `go run ./tools/routegen` → `go test ./...`. `internal/app/routes_gen.go` dan `docs/ROUTES.md` tidak disunting tangan.

**Teruskan ke Android (wajib, dalam commit yang sama).** Berlaku bila yang berubah dipakai aplikasi Android: path, field, enum, kode galat, kalimat pesan, izin, lookup, atau aturan bisnis.
1. Tambah satu catatan di `docs/perubahan-android/` dengan format di `README.md` folder itu.
2. Dari root repo, jalankan `./afms.sh android`. Perintah ini menyalin kontrak dan catatan ke `paket-android/` dan ke proyek Android.
3. Sebutkan nama catatannya di laporan akhir.

Bila Android tidak terpengaruh, catatan tidak perlu, tetapi langkah 2 tetap dijalankan setiap kali dokumen kontrak berubah. Di proyek Android hanya dokumen yang disalin: jangan mengubah kodenya dan jangan commit di sana.

## 5. Konvensi kode
- Nama paket = nama modul di kolom *Handler* (`salesorder`, `coldstorage`); satu paket per modul.
- Galat: kembalikan `*apperr.Error`; galat tak terduga dibungkus `apperr.Internal(err)`.
- Waktu dari `now func() time.Time`; tanggal kalender farm lewat `httpx.ParseDate` / `httpx.FormatDate` (`Asia/Jakarta`).
- ID dari `id.New()` (UUID v7); nomor dokumen dari urutan di repo, tidak pernah dari klien.
- Komentar dan pesan pengguna berbahasa Indonesia; identifier berbahasa Inggris.
