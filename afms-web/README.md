# AFMS Web

Frontend web **SvelteKit** untuk AFMS (Alfatihah Farm Management System). Ini pasangan aplikasi Android: semua yang di HP ditulis **"dilakukan lewat web"** dikerjakan di sini (`../docs/spec/SCOPE-MOBILE-VS-WEB.md`).

> **Status (diverifikasi 26 Nov 2026):** 96 halaman dan 51 item menu membaca **API nyata** (PostgreSQL), tanpa data contoh. Aksi tulis: semua aksi pada dokumen yang sudah ada (void, batal, setujui, bayar, aksi massal, impor, pengaturan) **dan** formulir pembuatan dokumen inti (ternak masuk/penimbangan/kesehatan/kematian/ternak keluar, pemberian pakan/mutasi/serah terima/item stok/pembelian, sales order/customer, surat jalan, mutasi ABK, tugas/ABK/slip gaji, mitra/kontrak/klaim/settlement, biaya/pembayaran/adjustment/tutup periode). Tiap alur dibuktikan lewat HTTP terhadap API nyata untuk 4 peran (super-admin, manager, finance, ABK) dan sebagian lewat browser; ABK tidak menerima rupiah. `bun run check` 0 galat, `bun run test` 434 uji lulus, build `adapter-cloudflare` dan `AFMS_ADAPTER=node` berhasil.
>
> **Belum terbukti:** deploy dan koneksi nyata Worker → API di VPS; Docker compose; tampilan HP, skala fonta 200 %, pembaca layar; `BODY_SIZE_LIMIT` pada build Node (bawaan 512 KB menolak unggahan foto lebih besar — atur saat deploy). **Belum dibuat:** Tab Scan (kamera) pada penerimaan mutasi, lookup pengguna untuk penerima serah terima, nota timbang/catatan jasa dibuat dari nol (kontrak tidak punya endpoint-nya). Sisa jalur data contoh (`sample.ts`, banner "Data contoh") tinggal kode mati yang masih dirujuk beberapa pemuat dan belum dibersihkan. ±168 penanda `TODO(design)` menandai teks yang tidak ada di `DESIGN.md`/kontrak.

## Isi

| Berkas | Isi |
|---|---|
| [`DESIGN.md`](DESIGN.md) | **desain web**: token, kerangka, isi tiap halaman |
| [`AGENTS.md`](AGENTS.md) | aturan untuk agent coding yang mengerjakan folder ini |
| `src/lib/tokens.css` | token CSS dari `DESIGN.md` §1 (+ warna status dari Android) |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | stack, struktur, BFF/sesi, pola data, izin |
| [`docs/SCOPE-WEB.md`](docs/SCOPE-WEB.md) | daftar modul web + endpoint API yang **belum ada** |
| [`docs/OPEN-QUESTIONS.md`](docs/OPEN-QUESTIONS.md) | keputusan yang harus diambil sebelum membangun |
| `package.json`, `vite.config.ts`, `tsconfig.json`, `src/` | kerangka SvelteKit minimal |

## Menjalankan (nanti)

Butuh **Bun** (pemasang paket & penjalan skrip) dan Node ≥ 22.17 (runtime Vite/wrangler). Dideploy ke **Cloudflare Workers** (`@sveltejs/adapter-cloudflare` + `wrangler`); API Go berjalan terpisah di VPS.

```sh
bun install
cp .dev.vars.example .dev.vars   # isi AFMS_API_BASE_URL (alamat API)
bun run dev
bun run check && bun run test      # PAKAI `bun run test` (vitest); `bun test` menjalankan test runner Bun, bukan vitest
bun run deploy           # vite build && wrangler deploy (butuh `wrangler login`)
```

Produksi: `AFMS_API_BASE_URL` di `wrangler.jsonc` → `vars`; rahasia (bila ada) lewat `wrangler secret put`. Adapter Cloudflare sudah diuji **build**-nya saja; `wrangler dev`/`deploy` belum pernah dijalankan.

Versi di `package.json` dicek terhadap npm pada 2026-11-25 (`@sveltejs/kit` 3.4, `svelte` 5.59, `vite` 8.3). `typescript` sengaja **^6**, bukan 7: peer dependency SvelteKit meminta `^6.0.0`. SvelteKit 3 **tidak lagi membaca `svelte.config.js`** (konfigurasi lewat `sveltekit({...})` di `vite.config.ts`), tipe `Handle` diimpor dari `@sveltejs/kit/hooks`, modul `$env/*` diganti `$app/env/*` (+ `src/env.ts`; proyek ini membaca `platform.env` Cloudflare, lihat `lib/server/config.ts`), `config.alias` ditandai usang; konfigurasi (adapter) ada di `vite.config.ts`, `tsconfig.json` extends `$app/tsconfig`, dan alias `$lib` diganti **`#lib`** (didefinisikan di `imports` pada `package.json`). Kerangka ini sudah diuji di salinan sementara: `npm install`, `npm run check` (0 galat), `npm test`, dan `npm run build` lolos. Belum ada fitur yang diuji.

## Hubungan dengan folder lain

- `../afms-api/` — backend Go. Web memakai kontrak yang sama (`afms-api/docs/API-CONVENTIONS.md`). **Banyak endpoint web belum didesain** (Pengaturan, Master Data, Role, Audit, Tutup Periode, 44 laporan, Trace) — lihat `docs/SCOPE-WEB.md` §3.
- `../docs/spec/` — spesifikasi aplikasi Android. Token desain (`DESIGN.md` §2–§4) dan format data (rupiah, bobot, tanggal) dipakai ulang agar kedua klien konsisten.
