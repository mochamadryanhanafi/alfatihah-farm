# Pertanyaan terbuka — AFMS Web

Diperbarui setelah `../DESIGN.md` (desain web) tersedia. W-1, W-5, W-8 terjawab olehnya; W-10 terjawab oleh keputusan produk.

## Terjawab

| # | Pertanyaan semula | Jawaban dari `DESIGN.md` |
|---|---|---|
| W-1 | Desain visual web? | Ada: token, kerangka, pola halaman, 13 menu. Palet sama dengan Android (`#B84A62`, `#F8F9FB`, `#1F2937`, garis `#E5E7EB`). Tinggal dinilai di §Selaras di bawah. |
| W-5 | Web hanya fitur "lewat web"? | **Tidak.** Web = aplikasi lengkap (sidebar penuh); Android = subset lapangan. |
| W-8 | Bahasa? | **ID \| EN**. Butuh i18n. |
| W-10 | Apakah menggantikan aplikasi Laravel lama? | **Ya, diganti.** Backend → Go (`afms-api`), frontend → SvelteKit (`afms-web`). Konsekuensinya di W-18, W-19. |

## Terbuka

| # | Pertanyaan | Default yang saya sarankan | Dampak |
|---|---|---|---|
| W-2 | SSR + BFF (cookie HttpOnly) atau SPA? | BFF/SSR (`ARCHITECTURE.md` §2). Selaras dengan tab Integrasi? Token API tab itu terpisah dari sesi pengguna | Auth |
| W-3 | **Model izin**: web punya matriks role × ±30 modul × aksi, role bisa dibuat; API Go memakai string `domain.aksi` dan peran bawaan. Apakah matriks web = string izin API (1 modul × aksi = 1 izin), dan siapa yang menyusun daftar resminya? | Satu centang = satu string izin; daftar dari `PERMISSIONS.md` diperluas | RBAC, DB |
| W-4 | Path URL: nama halaman lama (`animals.index`) berbahasa Inggris. Pakai path Inggris kebab (`/animals`) selaras API, atau Indonesia (`/ternak`)? Juga path tautan "Buka di browser" dari HP (AFMS-906). | Inggris kebab-case | Tautan Android |
| W-6 | Siapa mengesahkan kontrak endpoint web (`SCOPE-WEB.md` §3)? | Draf `07-web-admin.md`, tinjau bersama | Blok semua modul |
| W-7 | Pemilih **Farm** di topbar: satu per sesi atau bebas pindah? (`X-Farm-Id`) | Pemilih di topbar, simpan di sesi | Sesi |
| W-9 | Hosting: **web di Cloudflare Workers, API di VPS** (sudah diputuskan). Sisa: domain (mis. `app.` dan `api.`), apakah API dilewatkan Cloudflare (proxy/Tunnel) atau langsung, siapa menyimpan rahasia. | API di balik Cloudflare Tunnel atau proxy + firewall asal | Keamanan, IP klien |
| W-11 | **Grafik** dashboard & profitabilitas (batang+garis, donat, 4 grafik tren): pustaka (mis. Chart.js, ±70 KB) atau SVG buatan sendiri? | SVG sendiri bila hanya 3–4 jenis; selain itu pustaka kecil | Dependensi |
| W-12 | **Ikon**: `DESIGN.md` menyebut Lucide; Android memakai gaya garis yang sama. Pakai `@lucide/svelte`? | Ya (kecil, bisa tree-shake) | Dependensi |
| W-13 | **PWA** (banner pasang) dan HP kelas satu (tab bawah, tabel → kartu): masuk MVP? | Ya untuk responsif; PWA ditunda | Ukuran proyek |
| W-14 | Urutan pengerjaan modul: 44 laporan + 10 tab pengaturan + ±45 halaman daftar sangat besar. Mulai dari mana? | Fondasi → Penjualan (alur uang) → Ternak → sisanya | Rencana |
| W-15 | **Temuan §14 `DESIGN.md`** (8 inkonsistensi: judul ≠ label menu, grid stat berlebih, pola filter beragam, dll.): diperbaiki di implementasi atau dibiarkan seperti aplikasi lama? | Samakan judul & label (#1–3), tetapkan satu pola filter (#7); lainnya ikut | Konsistensi |
| W-16 | **Lupa password**: web login punya tautan "Lupa password?" membuka kotak bantuan; Android: "Hubungi admin farm", tanpa alur reset. Samakan: tanpa reset mandiri? | Ya, tanpa reset mandiri | Auth |
| W-17 | **Dokumen cetak/PDF** (Invoice, Nota, Kwitansi, Surat Jalan, Slip Gaji, label 60×40 mm): dirender di mana (server Go, SvelteKit, atau layanan lain)? Android mengambil PDF dari server. | Server API menghasilkan PDF; web hanya pratinjau + tombol | Arsitektur API |
| **W-18** | **Migrasi data** dari database Laravel lama (MySQL/MariaDB?) ke PostgreSQL: skema, nomor dokumen yang sudah terbit (format Sederhana/Formal tetap berlaku), akun & hash password (Laravel bcrypt ≠ PBKDF2-SHA256 di API Go), audit trail lama, berkas unggahan (foto, tanda tangan, logo). Perlu salinan skema lama. | Skrip impor sekali jalan; pengguna wajib atur ulang kata sandi (atau API menerima bcrypt saat login pertama lalu mengganti hash) | Data, auth |
| **W-19** | **Paritas fungsi**: aplikasi lama punya fitur yang belum didesain di API Go (queue/job latar, scheduler pembuat notifikasi/alert, cache, token API tab Integrasi, ekspor/impor Excel & CSV, PDF A4). Mana yang dibawa? | Inventaris fitur dari aplikasi lama, lalu putuskan satu per satu; job latar dan penjadwal dikerjakan di Go (goroutine + tabel antrean) | `afms-api` |

## Selaras dengan `docs/spec/DESIGN.md` (Android)

| Aspek | Web | Android | Status |
|---|---|---|---|
| Aksen | `#B84A62` | `#B84A62` | sama |
| Latar / kartu | `#F8F9FB` / `#FFFFFF` | sama | sama |
| Teks / sekunder / garis | `#1F2937` / `#6B7280` / `#E5E7EB` | `TextPrimary` / `TextTertiary` / `Outline` (nilai sama) | sama |
| Huruf | Inter | Inter | sama |
| Warna status (hijau/amber/merah/biru) | tidak ada nilai di web | `#047857` / `#B45309` / `#B91C1C` / `#0369A1` (+ container) | **pakai nilai Android** |
| Radius kartu | 14 px | 14 dp | sama |
| Tombol/field | 40 px, r 8 | 48 dp, r 12 | beda disengaja (desktop) |
| Bayangan | tipis | tidak ada | beda disengaja |
| Ikon | Lucide, garis | garis 24, stroke 1,8–2 | gaya sama |
