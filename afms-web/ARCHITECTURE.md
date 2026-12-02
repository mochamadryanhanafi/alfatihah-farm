# Arsitektur AFMS Web

## 1. Stack

| Lapisan | Pilihan | Alasan |
|---|---|---|
| Framework | SvelteKit 3 + Svelte 5 (runes) | permintaan produk |
| Bahasa | TypeScript, `strict` | kontrak API bertipe |
| Build & hosting | Vite 8, **`adapter-cloudflare`** (di `vite.config.ts`), `wrangler.jsonc` | web berjalan di **Cloudflare Workers**; API Go di VPS terpisah (§2b) |
| Uji | Vitest (unit), Playwright (e2e) | |
| Gaya | CSS biasa + variabel token (`src/lib/tokens.css`, dari [`DESIGN.md`](DESIGN.md) §1) | tanpa pustaka UI besar tanpa alasan tertulis |
| Huruf | Inter (self-host), angka tabular | `DESIGN.md` §1 |
| Ikon | Lucide, satu gaya (belum dipasang — W-12) | `DESIGN.md` §1 |
| i18n | ID \| EN (belum dipilih pustakanya — lihat `docs/OPEN-QUESTIONS.md`) | web memiliki tombol bahasa |
| Grafik | belum diputuskan (W-11) | Dashboard §4, Profitabilitas §10.4 |

Tidak menambah dependensi besar tanpa alasan tertulis di PR.

## 2. Sesi & token (BFF)

API memakai token buram: *access* 15 menit, *refresh* 30 hari yang dirotasi; pemakaian ulang refresh membatalkan semua sesi (`afms-api/ARCHITECTURE.md`).

**Keputusan:** browser **tidak pernah memegang token**. Server SvelteKit bertindak sebagai *backend-for-frontend*:

1. `POST /login` (form action) → server memanggil `POST /v1/auth/login`, menyimpan refresh token di **cookie `HttpOnly; Secure; SameSite=Lax`**.
2. `hooks.server.ts` memuat sesi, memperbarui access token (rotasi refresh) bila perlu, mengisi `event.locals.session`.
3. Semua panggilan API lewat `src/lib/server/api.ts` (menambah `Authorization`, `X-Farm-Id`, `Idempotency-Key`). Komponen klien memanggil `+server.ts`/form action, bukan API langsung.

Manfaat: tidak ada CORS, tidak ada token di JS/`localStorage`, rotasi refresh terpusat. Bila diputuskan SPA murni, bagian ini berubah — lihat `docs/OPEN-QUESTIONS.md` W-2.

## 2b. Topologi: Worker (web) ↔ VPS (API)

```
Browser ──HTTPS──▶ Cloudflare Worker (SvelteKit, BFF) ──HTTPS──▶ API Go di VPS ──▶ PostgreSQL
Aplikasi Android ─────────────────HTTPS──────────────────────────▶ API Go di VPS
```

Akibatnya:

1. **Tidak perlu CORS**: browser hanya bicara ke Worker (satu origin). Aplikasi Android (native) tidak terkena CORS.
2. **Kode server SvelteKit berjalan di runtime Workers**, bukan Node: jangan memakai `fs`, `process.env`, atau pustaka yang butuh Node tanpa `nodejs_compat` (sudah diaktifkan di `wrangler.jsonc`). Batas CPU/ukuran permintaan berlaku; unduhan PDF/Excel **dialirkan** (stream), tidak dibuffer.
3. **IP klien**: API hanya melihat IP Worker. `src/lib/server/api.ts` **wajib** mengirim `X-Afms-Edge-Secret` (rahasia `AFMS_EDGE_SECRET`, `wrangler secret put`) dan `X-Afms-Client-Ip` (alamat pengunjung dari `event.getClientAddress()`); API mempercayainya hanya bila rahasia cocok (`afms-api/ARCHITECTURE.md` §7a, sudah diimplementasikan).
4. **Refresh token & konkurensi**: Worker tanpa memori bersama; dua permintaan paralel bisa sama-sama merotasi refresh token. API memberi **masa toleransi 30 detik** (`RefreshGrace`, sudah diimplementasikan): refresh lama masih diterima dan access token lama tetap berlaku sementara. Tetap simpan pasangan token terbaru di cookie; jangan mengandalkan toleransi untuk pemakaian rutin.
5. **Jangan cache respons API** di Cloudflare (`Cache-Control: no-store` / `cf: {cacheTtl: 0}`); data pribadi dan finansial.
6. **VPS**: terminasi TLS di reverse proxy; batasi akses asal ke IP Cloudflare atau pakai Cloudflare Tunnel supaya port API tidak terbuka bebas. Karena aplikasi Android memanggil API langsung, API tetap publik — rate limit dan WAF dibutuhkan.
7. **Latensi**: Worker → VPS menambah satu lompatan; satu halaman sebaiknya memanggil API paralel, bukan berantai.

## 2a. Kerangka & pola halaman (dari [`DESIGN.md`](DESIGN.md) §2–§3)

- **Desktop**: sidebar 264 px (Dashboard, Ternak ▸, Kandang ▸, Tim Kandang ▸, Pemotongan & Gudang ▸, Penjualan ▸, Mitra & Keuangan ▸, Laporan, Pengaturan) + topbar 64 px (judul, cari global, Farm, ID|EN, Scan QR, Notifikasi, Profil). Isi maks. 1440 px.
- **HP** (kelas satu): app bar 56 px, tab bawah (Beranda · Ternak · Timbang · Kesehatan · Menu), menu = laci sidebar; tabel menjadi **satu kartu per baris**.
- **Pola halaman daftar**: kartu stat → filter bar → kartu tabel → pagination/empty state. **Detail**: badge status + aksi di header, 3–4 stat, kartu Informasi (1/3) + kartu tabel (2/3). **Aksi berisiko** lewat modal yang meminta alasan.
- Komponen bersama yang pasti dibutuhkan: `StatCard` (tautan ke daftar terfilter), `FilterBar` (+ filter lanjutan), `DataTable` (→ kartu di HP, kolom menempel, header berkelompok, aksi massal), `Pagination`, `EmptyState`, `Modal` (alasan), `Stepper`, `StatusBadge`, `FormSection`, `Tabs`, `DocumentLayout` (kop, stempel, terbilang, tanda tangan; cetak/PDF A4).

## 3. Struktur

```
src/
  hooks.server.ts            # sesi, X-Farm-Id, header keamanan
  lib/
    server/                  # hanya server: api.ts, session.ts
    api/                     # tipe & fungsi per domain (dibangkitkan/ditulis dari kontrak)
    auth/can.ts              # can("domain.aksi") — izin dari server
    format/                  # rupiah, bobot, tanggal (selaras Format.kt)
    ui/                      # komponen bersama
    tokens.css               # variabel dari DESIGN.md
  routes/
    (auth)/login
    (app)/                   # butuh sesi; layout memuat farm aktif + izin
      dashboard/ animals/ barns/ ... settings/   # satu folder per menu DESIGN.md (nama path: W-4)
                                                 # peta modul ↔ API: docs/SCOPE-WEB.md §1
```

Nama rute memakai **kebab-case**, selaras path API.

## 4. Aturan yang diwarisi dari aplikasi Android

1. **Server sumber kebenaran**: nomor dokumen, status, total, terbilang, izin. Klien hanya menampilkan.
2. **RBAC lewat izin** (`can("domain.aksi")`), bukan nama peran. Elemen terlarang **dihilangkan**; pemeriksaan sebenarnya tetap di API. Rute juga menolak (403) di `+page.server.ts` bila tanpa izin — jangan hanya menyembunyikan tombol.
3. **Tombol aksi mengikuti `allowed_actions`** dari respons.
4. **Nilai rupiah** disembunyikan dari peran tanpa izin (`💰` field tidak dikirim API; jangan menebak di klien). **ABK tidak pernah melihat rupiah.**
5. **Uang `int64` rupiah**, bobot `int64` gram: di JS pakai `number` hanya jika < 2^53; ada uji. Format: `Rp 3.850.000`, `38,5 kg`, `13 Nov 2026`, zona `Asia/Jakarta`.
6. **Aksi berdampak**: kunci tombol, kirim `Idempotency-Key`, muat ulang data setelah berhasil. Galat server (`error.code`) dipetakan seperti `API-CONVENTIONS.md` §6.
7. **Empat state**: memuat · kosong · galat · terisi; daftar: paging + beda "kosong karena saringan" vs "belum ada data".
8. **Validasi saat simpan**, tampilkan semua galat sekaligus dengan pesan persis dari dokumen.
9. **Jangan mengarang copy atau desain.** Teks dari spesifikasi; hal yang belum ada → tandai `TODO(design)` dan tanyakan.

## 5. Keamanan

- Header: CSP ketat, `X-Content-Type-Options`, `Referrer-Policy`, `frame-ancestors 'none'`.
- Perlindungan CSRF: `SameSite=Lax` + pemeriksaan `Origin` bawaan SvelteKit untuk form; endpoint mutasi lain memeriksa `Origin` juga.
- Tanpa rahasia di repo; `.dev.vars`/`.env` diabaikan git. Hanya `PUBLIC_*` yang boleh ke browser. Konfigurasi server dibaca lewat `$env/dynamic/private` (Workers: `vars` dan `secret`, bukan `process.env`).
- Jangan log PII (customer, telepon) atau nominal di produksi.
- Impor Excel/CSV, unggahan, dan pratinjau berkas: validasi tipe dan ukuran di server.
- Berkas unduhan dialirkan lewat server (BFF), bukan tautan bertoken di klien.

## 6. Aksesibilitas & perangkat

Responsif: desktop untuk tabel/formulir besar, HP kelas satu (§2a). Navigasi keyboard penuh, fokus terlihat, label pada semua input, kontras mengikuti token. Skala fonta 200 % tanpa kehilangan aksi utama.

## 7. Urutan pengerjaan yang disarankan

0. Putuskan W-3, W-4, **W-18** (migrasi data Laravel → PostgreSQL) di `docs/OPEN-QUESTIONS.md`.
1. Fondasi: `hooks.server.ts`, `api.ts`, login, pemilih farm, `can()`, format, kerangka (§2a), komponen bersama.
2. Modul yang endpointnya sudah didesain (`docs/SCOPE-WEB.md` §1), mulai dari alur uang (Penjualan) lalu Ternak.
3. Modul yang butuh API baru (`SCOPE-WEB.md` §3: Pengaturan, Master Data, Role, Audit, Tutup Periode, Laporan, Trace) setelah kontraknya disahkan.
