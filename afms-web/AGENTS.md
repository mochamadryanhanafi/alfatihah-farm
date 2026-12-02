# AGENTS.md — Instruksi untuk agent coding (afms-web)

Folder ini adalah frontend web SvelteKit AFMS. Bahasa antarmuka: **Indonesia**.

## Baca dulu
1. `README.md`, `ARCHITECTURE.md` (folder ini).
2. **`DESIGN.md`** — sumber desain web (token, kerangka, isi tiap halaman dan urutan blok). Teks label di sana = copy asli.
3. `docs/SCOPE-WEB.md` — peta modul ↔ API ↔ layar Android, dan endpoint yang belum ada.
4. `docs/OPEN-QUESTIONS.md` — jangan membangun yang bergantung pada pertanyaan terbuka (terutama W-18, W-19).
5. `../afms-api/docs/API-CONVENTIONS.md` dan dokumen endpoint domain yang dikerjakan.
6. `../docs/spec/DESIGN.md` (token, format data), `../docs/spec/RBAC.md`, `../docs/spec/SCOPE-MOBILE-VS-WEB.md`.

## Aturan keras
1. **Jangan mengarang endpoint, field, atau kode galat.** Kontrak ada di `../afms-api/docs/`. Endpoint khusus web **belum ada** — jangan menebak; tulis usulan di `docs/SCOPE-WEB.md` dan tanyakan.
2. **Jangan mengarang copy atau desain.** Ikuti `DESIGN.md` (label, urutan blok, pola halaman). Bila `DESIGN.md` diam atau bertentangan dengan `../docs/spec/` → catat, tandai `TODO(design)`, tanyakan (opsi 2–3 dengan trade-off). `DESIGN.md` ditulis dari aplikasi Laravel lama (kini diganti Go + SvelteKit) dan harus dicocokkan ulang sebelum jadi acuan final; jangan menyalin bug-nya (§14 di sana).
3. **Browser tidak memegang token** (BFF, `ARCHITECTURE.md` §2). Jangan simpan token di `localStorage`/JS.
4. **Izin lewat `can("domain.aksi")`** dan penolakan di `+page.server.ts`; bukan perbandingan nama peran. **ABK tidak pernah melihat rupiah.**
5. **Server sumber kebenaran**: jangan menghitung ulang total, nomor dokumen, status, terbilang di klien.
6. **Token desain saja**: warna/ukuran dari `src/lib/tokens.css`; tanpa hex/px liar di komponen. Warna status memakai nilai Android (`../docs/spec/DESIGN.md` §2.4).
7. **Aksi berdampak** kunci tombol + `Idempotency-Key` + muat ulang setelah berhasil.
8. **Empat state** (memuat/kosong/galat/terisi), paging daftar, validasi saat simpan.
9. **Jangan menambah dependensi besar** tanpa alasan tertulis di PR.
10. **Keamanan & privasi**: tanpa rahasia di repo, tanpa log PII/nominal di produksi, validasi berkas unggahan di server.
11. SvelteKit 3: impor `src/lib` lewat **`#lib/...`** (bukan `$lib`; subpath imports di `package.json` → `imports`, ekstensi `.svelte`/`.css` dipetakan terpisah); konfigurasi di `vite.config.ts` (tidak ada `svelte.config.js`); `Handle` dari `@sveltejs/kit/hooks`; env server dari `platform.env` (bukan `$env/*`).
11a. Menambah modul: buat folder rute `routes/(app)/<path>/` (menimpa placeholder), data lewat `api()` di `+page.server.ts` (jangan `fetch` ke API dari komponen), cek izin di server, ikuti empat state + `DESIGN.md` halaman terkait.
12. Svelte 5: pakai **runes** (`$state`, `$derived`, `$props`), bukan sintaks Svelte 4 (`export let`, `$:`).

## Sebelum menyatakan selesai
`bun run check && bun run test` lolos (bukan `bun test`); modul diuji untuk peran minimal `super-admin`, `farm-manager`, `finance`, `abk`; tidak ada rupiah bocor ke ABK.

## Saat ragu
Berhenti dan tanya bila: perilaku bergantung pada endpoint yang belum ada; izin peran `management`/`cold-storage`/`auditor` diperlukan; ada konflik antara dokumen; menyentuh `docs/OPEN-QUESTIONS.md`.
