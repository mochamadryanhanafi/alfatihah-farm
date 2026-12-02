# Pola membangun satu modul web

Berlaku untuk semua halaman menu (`lib/nav.ts`). Acuan hidup: **Dashboard** (`routes/(app)/dashboard`). Baca juga `AGENTS.md`, `ARCHITECTURE.md`, `../DESIGN.md` (bagian halaman terkait), kontrak endpoint di `../../afms-api/docs/endpoints/`, dan data contoh di `../../dummy-data/`.

## Struktur berkas (satu modul = dua folder miliknya sendiri)
```
src/routes/(app)/<path>/            # path = href di lib/nav.ts (kebab-case Inggris)
  +page.server.ts   +page.svelte    # daftar
  [id]/+page.server.ts  +page.svelte  # detail
  new/ ...  (form)  # hanya bila kontrak API punya endpoint tulisnya
src/lib/<modul>/
  types.ts          # tipe respons API (dari dokumen endpoint)
  labels.ts         # label Indonesia enum (API tidak mengirim label)
  sample/*.json     # SEDIKIT data contoh (disalin/dipangkas dari dummy-data/NN-*/)
  sample.ts         # pembaca data contoh (+ paginateSample)
  *.test.ts         # uji (label, sample, helper)
```
Rute spesifik otomatis menimpa placeholder `routes/(app)/[...path]`. Jangan menyunting `lib/nav.ts`, `lib/ui/*` bersama, `lib/server/{api,session,config,list,sample}.ts`, `lib/format`, `tokens.css`, `hooks.server.ts`, layout `(app)` — tambahkan komponen khusus modul di `lib/<modul>/` (atau `lib/ui/<Modul>…svelte` dengan nama unik berawalan modul).

## Daftar (`+page.server.ts`)
1. `const { permissions } = await parent()`; tolak 403 bila tanpa izin lihat (`error(403, msg, {code:'forbidden'})`; pesan dari `+error.svelte`/AFMS-014). Aksi tulis hanya bila `can(permissions, '…')` **dan** `allowed_actions` dari server memuatnya — elemen terlarang **dihilangkan**.
2. Query yang boleh diteruskan: `pickQuery(url, [...])` (daftar putih; kursor `cursor`, pencarian `q`, dst. persis nama di kontrak).
3. `api<T[]>(event, '/v1/…', { query })`. Hasil `ApiOk` memuat `data`, `page`, `summary`.
4. **501 = belum diimplementasikan** (`isNotImplemented(r)`): pakai data contoh (`paginateSample`) dan kembalikan `sample: true` → halaman menampilkan banner `<p class="banner info">… Data contoh …</p>` seperti Dashboard. Galat lain tidak disamarkan: kembalikan `loadError` (pesan dari API) dan tampilkan `EmptyState` + "Coba lagi".
5. Kembalikan juga `filtered` (apakah ada saringan/pencarian) agar empty state membedakan **"belum ada data"** vs **"kosong karena saringan"** (teks berbeda).

## Daftar (`+page.svelte`) — urutan blok = `DESIGN.md` halaman terkait
`PageHeader` (judul + subjudul + tombol aksi) → banner contoh → **kartu stat** (`StatCard`, tautan ke daftar terfilter) → `FilterBar` → `Card pad={false}` berisi `DataTable` + `Pagination`. Halaman memakai `navigating` (`$app/state`) untuk meredupkan konten saat memuat (keadaan *memuat*). Uang `rupiah()`, bobot `weight()`, tanggal `date()/dateTime()` dari `#lib/format/index` — **tidak ada format buatan sendiri**. Status/kondisi dengan `Badge`. Tabel menjadi kartu di HP otomatis (`DataTable`).

## Detail
`[id]/+page.server.ts`: `api('/v1/…/{id}')`; 404 → `error(404, …)` (kode API `not_found`); 403 → error 403. Header: badge status + tombol aksi (hanya yang ada di `allowed_actions`); 3–4 `StatCard`; kartu Informasi (1/3) + kartu tabel (2/3) (`DESIGN.md` §3). **Aksi berisiko** (void/batal) butuh modal + alasan → hanya bila endpoint-nya ada di kontrak; jangan membuat tombol tanpa endpoint.

## Aturan keras (ringkas; lengkap di `AGENTS.md`)
- Jangan mengarang endpoint/field/kode galat/teks; teks dari `DESIGN.md` (label asli) atau kontrak. Bila perlu teks baru yang tidak ada: tulis dan tandai `<!-- TODO(design) -->`.
- **ABK/peran tanpa izin tidak boleh menerima/menampilkan rupiah.** Jangan menebak: tampilkan hanya field yang ada di respons; field 💰 yang tidak dikirim = elemen **tidak dirender** (bukan "Rp 0").
- Server sumber kebenaran: jangan menghitung total/status/terbilang di klien.
- Semua komponen memakai token (`var(--…)`), tanpa hex/px liar; target sentuh ≥ 44 px di HP; kontras & label aksesibel; ikon hanya dari `lib/ui/icons.ts` (boleh menambah ikon di sana **hanya** lewat laporan ke koordinator — gunakan ikon yang ada).
- `#lib/...` untuk impor (`#lib/format/index`, bukan `#lib/format`).
- Kirim `Idempotency-Key` otomatis lewat `api()` untuk POST; kunci tombol selama proses.

## Uji & verifikasi
Uji unit (vitest) untuk label/sample/helper murni. Verifikasi wajib: `npm run check` 0 galat, `npm test` lolos, `AFMS_ADAPTER=node npm run build` dan `npm run build` sukses. Uji nyata bila memungkinkan: API Go dev + `vite dev` + `curl` per peran (`superadmin|manager|abk|finance@afms.test`), pastikan **tanpa rupiah untuk manager/abk** dan 403 untuk peran tanpa izin.
