# Brief agen web — fase 2: aksi tulis terhadap API nyata

Lanjutan `AGENT-BRIEF.md` dan `MODULE-PATTERN.md` (BACA keduanya, plus `AGENTS.md`, `ARCHITECTURE.md`, `DESIGN.md` bagian modul Anda). **Aturannya tetap berlaku kecuali yang diubah di sini.**

## Keadaan sekarang
- Halaman (96) dan menu (51) sudah ada; **semua endpoint API kini NYATA** (300/300), jadi jalur "501 → data contoh" tidak lagi terpakai. Daftar/detail sudah terverifikasi membaca API nyata.
- Yang kurang: **aksi tulis** (form, tombol aksi, dialog konfirmasi). Daftar pasti per potongan kerja Anda: `docs/WRITE-GAP.md` (dihasilkan dari kontrak; pencocokan jalur, bisa meleset beberapa — periksa dulu apakah suatu aksi memang belum ada sebelum membuatnya).
- Acuan hidup untuk pola aksi tulis: `routes/(app)/costs/new`, `costs/[id]` (+ `edit`), `payments/new`, `delivery-notes/[id]`, `sales-orders/[id]`, `mortalities/[id]`. Tiru pola itu (server action memakai `api()`, validasi, kunci tombol, galat).

## Tugas Anda
Untuk **semua baris di bagian WRITE-GAP milik Anda**: bangun UI aksi tulisnya dan **buktikan berfungsi terhadap API nyata**.
- Form: semua field sesuai kontrak (`afms-api/docs/endpoints/NN-*.md`) dan `DESIGN.md`; validasi **saat simpan** menampilkan **semua** galat field sekaligus (dari `error.fields`) di bawah field terkait + pesan umum; fokus ke galat pertama; tombol terkunci selama proses; `Idempotency-Key` otomatis lewat `api()`; galat server (periode ditutup, stok tidak cukup, state conflict, stale version) tampil sebagai banner dengan **pesan API apa adanya**.
- Tombol aksi di halaman detail: tampil **hanya** bila izin + `allowed_actions` mengizinkan (bila respons memuatnya). Aksi berisiko (void, batal, hapus) memakai dialog konfirmasi + alasan bila kontrak mewajibkannya (alasan wajib persis seperti kontrak).
- Sesudah sukses: muat ulang data dari server (jangan hitung sendiri total/status), tampilkan toast/banner sukses, arahkan sesuai desain.
- **Optimistic locking**: kirim `version` bila kontrak mensyaratkannya; 409 `stale_version` → tawarkan muat ulang.
- **Rupiah (💰)**: ABK/peran tanpa izin tidak boleh melihat atau mengirim field 💰; jika field tidak ada di respons, jangan dirender dan jangan tampilkan "Rp 0".
- Jangan mengarang endpoint/field/kode galat/teks. Teks baru yang tak ada di `DESIGN.md`/kontrak: tulis seperlunya, tandai `<!-- TODO(design) -->`.
- Komponen bersama (`lib/ui/*`) **belum** punya dialog/select/textarea: buat komponen lokal di `src/lib/<modul>/ui/` (jangan menyunting `lib/ui/*`). Bila Anda yakin sebuah komponen layak dibagikan, sebut di laporan.
- Di modul Anda, bila setelah pekerjaan Anda jalur fallback data contoh (`sample.ts`, `sample/*.json`, banner "Data contoh") **tidak lagi dirujuk** oleh halaman mana pun milik Anda, hapus (lalu pastikan `check` bersih untuk berkas Anda). Jangan hapus bila masih ada yang merujuk.

## Berkas yang boleh Anda sunting
- Hanya `src/routes/(app)/<path>/…` dan `src/lib/<modul>/…` milik potongan Anda (lihat daftar rute di WRITE-GAP + `lib/nav.ts` untuk memetakan jalur ke modul).
- **DILARANG** menyunting: `lib/nav.ts`, `lib/ui/*`, `lib/server/{api,session,config,list,sample}.ts`, `lib/format`, `tokens.css`, `hooks.server.ts`, `lib/session.ts`, `package.json`, **dan apa pun di `afms-api/`**. Butuh perubahan di sana? Tulis di bagian "Perubahan bersama yang diminta" pada laporan. Bila Anda menemukan **bug backend**, jangan perbaiki: laporkan dengan langkah reproduksi (permintaan, respons, harapan).
- Tidak ada dependensi baru (`bun add` dilarang).

## Membuktikan berfungsi — API nyata, bukan data contoh
Setiap agen memakai **basis data, port API, dan port web sendiri** supaya tidak bentrok. Potongan Anda memberi akhiran `<n>` (A=1, B=2, C=3, D=4, E=5, F=6):
1. Server PostgreSQL uji sudah berjalan: `psql` di `$TEMP/pg16/pgsql/bin/psql.exe -h 127.0.0.1 -p 55432 -U postgres`. Buat DB: `CREATE DATABASE afms_web<n>`.
2. Bangun biner API **ke salinan milik Anda**: `cd afms-api && go build -o "$TEMP/afms-api-web<n>.exe" ./cmd/api` (jangan menyunting `afms-api/`).
3. Jalankan: `AFMS_ENV=dev AFMS_ADDR=127.0.0.1:181<n>0 AFMS_DEV_PASSWORD=Web-Test-1 AFMS_DATABASE_URL="postgres://postgres@127.0.0.1:55432/afms_web<n>?sslmode=disable" AFMS_PUBLIC_BASE_URL=http://127.0.0.1:181<n>0 AFMS_UPLOAD_DIR="$TEMP/afms-web<n>-uploads" "$TEMP/afms-api-web<n>.exe"` (di latar belakang; migrasi + seed jalan otomatis di mode dev; tunggu `/v1/health` = ok). Akun: `superadmin@`, `manager@`, `finance@`, `abk@afms.test`, kata sandi `Web-Test-1`.
4. Web dev: `cd afms-web && AFMS_ADAPTER=node AFMS_API_BASE_URL=http://127.0.0.1:181<n>0 bun --bun run vite dev --port 530<n> --host 127.0.0.1` (latar belakang).
5. Uji tiap aksi lewat HTTP seperti `crawl.mjs` sesi sebelumnya: login via `POST /login` (header `Origin` = basis URL), simpan cookie, lalu kirim form action `POST /<rute>?/<namaAksi>` (`application/x-www-form-urlencoded`, header `Origin`) dan periksa hasilnya **di API** (`GET /v1/...` dengan token, header `X-Farm-Id: 01930000-0000-7000-8000-000000000001`) dan di halaman hasil. Cakup: jalur sukses, **setiap galat validasi**, galat server (mis. periode ditutup), peran tanpa izin (aksi tidak dirender dan action menolak), dan ABK tidak menerima rupiah. Browser (Playwright) opsional; HTTP-level wajib.
6. `cd afms-web && bun run check` — lihat HANYA galat di berkas milik Anda (agen lain sedang mengedit berkas lain; galat mereka bukan urusan Anda). `bun run test` untuk uji unit modul Anda (tambahkan uji untuk helper/label/parsing yang Anda tulis).
7. **Bersihkan**: hentikan server Anda lewat PID **port** (`netstat -ano | grep 181<n>0` lalu `taskkill //PID <pid> //F`; JANGAN `taskkill` berdasarkan nama proses), `DROP DATABASE afms_web<n> WITH (FORCE)`, hapus berkas sementara Anda.

## Laporan akhir (jujur)
- Per baris WRITE-GAP Anda: **dibuat + terbukti** (apa yang Anda jalankan) / **dibuat, belum terbukti** / **ditunda** + alasan.
- Hasil verifikasi yang BENAR-BENAR dijalankan (skrip, jumlah kasus, hasil) vs yang tidak.
- Bug backend ditemukan (reproduksi), ketidakcocokan kontrak ↔ `DESIGN.md`, `TODO(design)` baru.
- **Perubahan bersama yang diminta** (nav/ikon/komponen/izin).
- Berkas yang Anda ubah/buat/hapus.

---

## Tambahan gelombang 2b (formulir pembuatan dokumen inti)

Gelombang 1 menyelesaikan aksi pada dokumen yang SUDAH ada (void, batal, setujui, bayar…). Gelombang 2b membangun **formulir pembuatan/ubah** dokumen inti yang belum punya rute `new`/`edit`. Aturan di atas tetap berlaku, dengan perubahan:

1. **Port & basis data (WAJIB, bentrok port di gelombang 1 membuat satu agen mengubah data agen lain):** pakai persis nilai yang tertulis di tugas Anda untuk DB, port API, dan port web. Jalankan vite dengan **`--strictPort`** (gagal bila port terpakai, jangan pindah otomatis). Sebelum memulai, pastikan port Anda bebas (`netstat -ano | grep <port>`). Jangan pernah mengirim permintaan ke port selain milik Anda.
2. **Backend sedang dilengkapi agen lain** (field `allowed_actions`, `version`, dll. pada GET detail). Jangan menunggu: gate tombol dengan izin + status dokumen, dan baca `allowed_actions`/`version` bila ada. **Jangan menyunting `afms-api/`**; bug backend dilaporkan dengan reproduksi.
3. **`api()` hanya meneruskan `data`.** Bila Anda butuh field tingkat atas respons (mis. `invitation`, `allowed_actions` di luar `data`), jangan mengubah `lib/server/api.ts`; laporkan sebagai permintaan perubahan bersama.
4. **Pembuatan dokumen = aksi berdampak:** satu `Idempotency-Key` per percobaan (dipertahankan saat kirim ulang), tombol terkunci, muat ulang dari server, arahkan ke halaman detail dokumen baru. Nomor dokumen, total, status, terbilang selalu dari server.
5. **Pemilih (lookup):** pilihan kandang/blok/supplier/customer/produk/ternak/dll. memakai `GET /v1/lookups/{nama}` (dan lookup spesifik yang ada di kontrak), dengan pencarian + paging; jangan menyalin daftar ke klien.
6. **Unggahan berkas** (`POST /v1/uploads`, multipart): backend kini menerima gambar ≤ 5 MB, PDF ≤ 10 MB, `import_file`, `company_logo` (≤ 2 MB), `signature` (≤ 1 MB). Sudah ada pembantu di `lib/impor/upload.server.ts` dan `FileField.svelte`; pakai ulang (jangan menyalin) bila butuh unggahan.
7. **Pola dialog/form** yang sudah ada per modul (`lib/kandang/ui`, `lib/penjualan`, `lib/keuangan/ui`, `lib/tim`, `lib/gudang/ui`) boleh Anda **baca dan tiru**, tetapi simpan komponen baru di folder modul Anda.
