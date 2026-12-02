# Brief agen — membangun modul web AFMS secara paralel

Root repo: `c:\Users\who i am\project\afms -design` (Windows, Git Bash). Beberapa agen bekerja bersamaan pada modul **berbeda**; aturan di bawah mencegah saling menimpa.

## 1. Baca dulu (urut)
1. `afms-web/AGENTS.md`, `afms-web/ARCHITECTURE.md`, **`afms-web/docs/MODULE-PATTERN.md`** (pola wajib).
2. `afms-web/DESIGN.md` — hanya bagian halaman milik Anda (urutan blok & label asli = sumber kebenaran tampilan).
3. Kontrak endpoint (nama field/enum/galat persis): `afms-api/docs/endpoints/NN-*.md` + `afms-api/docs/API-CONVENTIONS.md` (§4 amplop, §5 paging, §6 galat, §8 izin & 💰).
4. **Kode acuan**: `afms-web/src/routes/(app)/dashboard/*`, `afms-web/src/lib/dashboard/*`, komponen bersama `afms-web/src/lib/ui/*` (`Button, Card, PageHeader, EmptyState, StatCard, Badge, DataTable, Pagination, FilterBar, Icon, charts/*`), `afms-web/src/lib/server/{api,list,sample}.ts`, `afms-web/src/lib/format/index.ts` (rupiah/weight/date/dateTime/percent), `afms-web/src/lib/auth/can.ts`, `afms-web/src/lib/nav.ts` (href + izin tiap menu).
5. Data contoh yang sudah jadi: `dummy-data/NN-*/` (+ `dummy-data/README.md`: ketidakselarasan lintas domain diketahui). Modul tanpa dummy-data: buat contoh kecil **dari kontrak**.

## 2. Ruang kerja terisolasi (WAJIB — jangan menjalankan check/build langsung di `afms-web/`)
```sh
W="c:/Users/who i am/project/afms -design/afms-web"; S="$TEMP/aw-<nama-anda>"; rm -rf "$S"; mkdir -p "$S"
cp -r "$W/src" "$W/static" "$W/package.json" "$W/bun.lock" "$W/vite.config.ts" "$W/tsconfig.json" "$W/wrangler.jsonc" "$S/"
cd "$S" && bun install        # ±10 dtk (cache); JANGAN pakai junction/symlink node_modules
```
Kembangkan & verifikasi **di `$S`**. Setelah hijau, salin **hanya folder milik Anda** ke repo (lihat §3) — misalnya `cp -r "$S/src/routes/(app)/invoices" "$W/src/routes/(app)/"` dan `cp -r "$S/src/lib/invoice" "$W/src/lib/"`. Jangan menimpa berkas bersama.

## 3. Kepemilikan berkas
- **Milik Anda**: folder rute `src/routes/(app)/<path>/…` untuk halaman yang ditugaskan, dan `src/lib/<modul>/…` (nama modul Anda sendiri, unik). Komponen khusus modul → `src/lib/<modul>/` (atau `src/lib/ui/<Modul>Xxx.svelte` berawalan modul).
- **DILARANG menyunting**: `src/lib/nav.ts`, `src/lib/ui/*` yang sudah ada, `src/lib/server/*` yang sudah ada, `src/lib/format/*`, `src/lib/auth/*`, `src/lib/tokens.css`, `src/app.css`, `src/hooks.server.ts`, `src/routes/(app)/+layout*`, `src/routes/(app)/[...path]/*`, `src/routes/+*`, `package.json`, `bun.lock`, `vite.config.ts`, konfigurasi apa pun, dan folder agen lain. **Tanpa dependensi baru.** Bila butuh perubahan bersama (ikon baru, izin menu, komponen), tulis di laporan akhir bagian "Perubahan bersama yang diminta"; sementara gunakan yang ada / buat versi lokal.

## 4. Cakupan & prioritas
Utamakan **daftar + detail yang lengkap dan benar** (semua blok `DESIGN.md`, empat state: memuat/kosong [dibedakan: belum ada data vs kosong karena saringan]/galat/terisi, paging kursor, saringan, tabel→kartu di HP, izin, tanpa rupiah untuk peran tanpa izin). Form/aksi tulis **hanya** bila endpoint tulisnya ada di kontrak dan Anda sempat menyelesaikannya dengan baik (server action memakai `api()`, validasi saat simpan menampilkan semua galat, kunci tombol, `Idempotency-Key` otomatis; bila API membalas 501 tampilkan pesan jelas — jangan pura-pura berhasil). Jangan setengah jadi: lebih baik daftar+detail rapi dan aksi tulis dicatat "belum".
- **Data contoh**: bila `api()` membalas 501 pakai data contoh (`paginateSample`) dan tampilkan banner "Data contoh" (seperti Dashboard). Salin hanya sedikit berkas JSON yang perlu (daftar, 2–4 detail, kosong) ke `src/lib/<modul>/sample/` — jangan menyalin ratusan berkas. Jangan membaca `dummy-data/` saat runtime (di luar root proyek web).
- Jangan mengarang endpoint/field/kode galat/teks. Teks baru yang tak ada di `DESIGN.md`/kontrak: tulis seperlunya dan tandai `<!-- TODO(design) -->`.
- **Uang**: tampilkan hanya bila field ada di respons; jangan pernah "Rp 0" pengganti field yang tak dikirim. Manager/ABK tidak boleh melihat rupiah — uji dengan data contoh yang di-`prune` per izin.
- Status/label enum: peta label Indonesia dari kontrak (`labels.ts`); enum tak dikenal ditampilkan apa adanya.

## 5. Verifikasi (wajib, di `$S`)
`npm run check` (0 galat) → `npm test` (lolos; tulis uji murni untuk label/sample/helper) → `AFMS_ADAPTER=node npm run build` dan `npm run build` sukses.
**Uji nyata** (port unik milik Anda, agar tak bentrok): bangun API sendiri
`cd "$W/../afms-api" && CGO_ENABLED=0 go build -o "$S/api.exe" ./cmd/api`, jalankan
`(AFMS_ENV=dev AFMS_ADDR=127.0.0.1:<APIPORT> AFMS_DEV_PASSWORD=sandi-uji-123 AFMS_EDGE_SECRET=edge-uji "$S/api.exe" > "$S/api.log" 2>&1 &)` dan web
`(cd "$S" && AFMS_ADAPTER=node AFMS_API_BASE_URL=http://127.0.0.1:<APIPORT> AFMS_EDGE_SECRET=edge-uji npx vite dev --port <WEBPORT> > "$S/vite.log" 2>&1 &)`; tunggu `http://localhost:<WEBPORT>/login` = 200. Login via `curl -c cj -X POST http://localhost:<WEBPORT>/login -H "Origin: http://localhost:<WEBPORT>" -H "Accept: text/html" -d "email=<akun>&password=sandi-uji-123"` untuk akun `superadmin|manager|abk|finance@afms.test`; `curl -b cj` ke halaman Anda; periksa 200/403/404 sesuai izin, isi (banner contoh, judul, kolom), dan **tidak ada "Rp" untuk manager/abk**. Cek `vite.log` bebas galat/peringatan baru. **Matikan hanya proses Anda** lewat PID yang listen di port Anda (`netstat -ano | grep LISTENING | grep :<port> | awk '{print $NF}'` lalu `taskkill //F //T //PID <pid>`); **jangan** `taskkill` berdasarkan nama image.
Catatan alat: gunakan tool Write/Edit untuk berkas (heredoc bash rapuh dengan tanda kutip/backslash); `$lib` tidak ada — pakai `#lib/...`; `#lib/format/index` (bukan `#lib/format`); `goto` tanpa `keepFocus`; `error(status, 'pesan', {code})`.

## 6. Laporan akhir (singkat, Bahasa Indonesia)
Halaman/rute yang dibangun · hasil verifikasi (jumlah uji, build, uji nyata per peran) · endpoint yang masih 501 (jalur data contoh) · aksi tulis yang dibuat/ditunda · **Perubahan bersama yang diminta** (nav/ikon/komponen/izin) · ambiguitas & `TODO(design)` · hal di kontrak yang janggal/tidak cocok dengan `DESIGN.md`.
