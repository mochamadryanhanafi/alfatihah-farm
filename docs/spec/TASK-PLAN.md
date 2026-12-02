# TASK-PLAN.md — Urutan implementasi & definisi selesai

Setiap fase = satu atau beberapa PR kecil. Nama Composable/rute tiap layar: `NAVIGATION.md` §7 (jumlah “layar” di bawah = jumlah komponen prototipe; beberapa di antaranya adalah state/tab/sheet dari satu layar). Satu **modul** dianggap selesai bila *semua baris* “Varian layar” di dokumen modulnya punya `@Preview` + test, dan peran yang tidak berhak tidak melihat elemen terlarang.

Hal yang tidak digambar di prototipe dibangun dari **`rinci/15-desain-pelengkap.md`** (kode `P-NN`): P-01–P-03 di Fase 1; P-12 di Fase 3; P-10 di Fase 4; P-04–P-09 di Fase 7; P-11 di Fase 9.

**Definition of Done (per layar):**
1. Visual cocok artboard (token dari `DESIGN.md`, ukuran dari `rinci/NN`, copy persis).
2. Semua state: memuat · kosong · galat · terisi · (galat validasi/server bila form).
3. Peran: elemen terlarang tidak ada di semantics tree.
4. Aksesibilitas: label, peran, target ≥ 44 dp, `liveRegion` untuk pesan.
5. Preview untuk tiap varian + test ViewModel + (komponen inti) screenshot test.
6. Aksi berdampak tahan ketukan ganda (`Idempotency-Key`) dan memuat ulang data dari server; daftar punya tarik-untuk-segarkan + paging.
7. Tidak ada string/warna/ukuran hardcode; tidak ada TODO tanpa tiket.

## Fase 0 — Fondasi proyek
Gradle multi-modul, version catalog, Hilt, lint/detekt/ktlint, CI, `android-starter/` disalin ke `:core:designsystem` & `:core:common`.

Aset merek: `assets/logo/logo-horizontal-2-baris-rapat.png` → `res/drawable-nodpi/logo_alfatihah_farm.png`; ikon peluncur sementara dari `assets/logo/ikon-aplikasi.webp` (`DESIGN.md` §13.4).

**Selesai bila:** Build hijau; `AfmsTheme` + `Format.kt` teruji unit; ikon peluncur terpasang.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 1 — Design system & komponen bersama
Semua komponen `COMPONENTS.md` §1–5 + `StatusBadge` + `AfmsBanner` + Empty/Skeleton/Error; galeri preview (`DesignSystemGallery`).

**Selesai bila:** Screenshot test lulus; tidak ada hex/dp literal di luar designsystem.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 2 — Auth & kerangka
Splash, Login (satu `LoginScreen`, 5 state), sheet Pilih Farm, Tentang, `StatusScreen` (7 varian), `Session`/RBAC, `MainScaffold`, `AfmsBottomNav`, sheet Aksi Cepat, Menu Modul (pencarian modul).

**Spesifikasi:**
- [`screens/12-login-umum.md`](screens/12-login-umum.md) (26 artboard, 12 layar) — rincian: `rinci/01-umum-auth.md` · `rinci/02-beranda-menu.md`

**Selesai bila:** Login→Main berjalan dengan mock; 4 peran menampilkan modul/aksi sesuai `RBAC.md`.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 3 — Beranda & utilitas
Beranda per peran (Manajer/Management, Staff-ABK, Finance, Super Admin), Notifikasi, Pencarian, Scan QR + Hasil Scan, Akun (Ubah Profil, Ubah Password, Bahasa, Keluar), Kelola di Web.

**Spesifikasi:**
- [`screens/13-beranda.md`](screens/13-beranda.md) (13 artboard, 4 layar) — rincian: `rinci/02-beranda-menu.md`
- [`screens/14-pencarian-notifikasi.md`](screens/14-pencarian-notifikasi.md) (19 artboard, 4 layar) — rincian: `rinci/01-umum-auth.md`
- [`screens/15-akun.md`](screens/15-akun.md) (10 artboard, 3 layar) — rincian: `rinci/01-umum-auth.md`
- [`screens/10-kelola-web.md`](screens/10-kelola-web.md) (1 artboard, 1 layar) — rincian: `rinci/14-mitra-web-keluar.md`

**Selesai bila:** Tiap beranda punya state normal/kosong/baik; scan QR memakai kamera nyata.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 4 — Ternak
Daftar/Detail/Ubah Ternak, Ternak Masuk, Penimbangan (+koreksi), Kesehatan & Karantina, Ternak Keluar, Kematian, Catat Ternak Keluar (AFMS-115: form + rute saja, titik masuk menunggu konfirmasi).

**Spesifikasi:**
- [`screens/16-ternak.md`](screens/16-ternak.md) (18 artboard, 4 layar) — rincian: `rinci/03-ternak-data-timbang.md`
- [`screens/17-ternak-masuk.md`](screens/17-ternak-masuk.md) (7 artboard, 2 layar) — rincian: `rinci/03-ternak-data-timbang.md`
- [`screens/18-penimbangan.md`](screens/18-penimbangan.md) (13 artboard, 3 layar) — rincian: `rinci/03-ternak-data-timbang.md`
- [`screens/19-kesehatan.md`](screens/19-kesehatan.md) (18 artboard, 5 layar) — rincian: `rinci/04-ternak-kesehatan-keluar.md`
- [`screens/20-ternak-keluar.md`](screens/20-ternak-keluar.md) (16 artboard, 5 layar) — rincian: `rinci/04-ternak-kesehatan-keluar.md`
- [`screens/11-keluar-form.md`](screens/11-keluar-form.md) (2 artboard, 1 layar) — rincian: `rinci/14-mitra-web-keluar.md`

**Selesai bila:** Semua state & galat server (eartag tidak ditemukan, bobot ditolak) tercakup.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 5 — Kandang & Serah Terima
Data Kandang/Blok (+QR), Mutasi (wizard 3 langkah, 2 jenis), Serah Terima.

**Spesifikasi:**
- [`screens/21-kandang-mutasi.md`](screens/21-kandang-mutasi.md) (25 artboard, 6 layar) — rincian: `rinci/05-kandang.md`
- [`screens/22-serah-terima.md`](screens/22-serah-terima.md) (10 artboard, 3 layar) — rincian: `rinci/05-kandang.md`

**Selesai bila:** Wizard memakai ViewModel bersama; validasi per langkah.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 6 — Stok & Pakan
Stok & Persediaan, Kartu Stok, Pembelian, Penyesuaian, Pemakaian, Item, Pemberian Pakan.

**Spesifikasi:**
- [`screens/23-stok.md`](screens/23-stok.md) (29 artboard, 7 layar) — rincian: `rinci/06-stok-pakan.md`
- [`screens/24-pemberian-pakan.md`](screens/24-pemberian-pakan.md) (12 artboard, 3 layar) — rincian: `rinci/06-stok-pakan.md`

**Selesai bila:** ABK tidak melihat rupiah; stok tidak boleh minus.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 7 — Tim Kandang
Data ABK (Detail ABK = satu layar 3 tab), Tugas (ABK vs Manajer; pakai `Tugas` + `Detail-Tugas`, abaikan bagian bertanda DIGANTIKAN) + form Buat/Ubah Tugas, Perpindahan ABK, Performa (satu layar, dua varian), Gaji.

**Spesifikasi:**
- [`screens/05-abk.md`](screens/05-abk.md) (7 artboard, 5 layar) — rincian: `rinci/13-tim-kandang.md`
- [`screens/06-tugas.md`](screens/06-tugas.md) (16 artboard, 7 layar) — rincian: `rinci/12-tugas-laporan.md` · `rinci/13-tim-kandang.md`
- [`screens/07-perpindahan.md`](screens/07-perpindahan.md) (3 artboard, 2 layar) — rincian: `rinci/13-tim-kandang.md`
- [`screens/08-performa.md`](screens/08-performa.md) (3 artboard, 3 layar) — rincian: `rinci/13-tim-kandang.md`
- [`screens/09-gaji.md`](screens/09-gaji.md) (2 artboard, 2 layar) — rincian: `rinci/13-tim-kandang.md`

**Selesai bila:** Alur tugas: belum→proses→selesai (+ foto bukti)→verifikasi/tolak (catatan perbaikan wajib saat tolak).

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 8 — Pemotongan & Gudang
Pemotongan (jadwal, proses, selesaikan, bobot), Karkas, Cold Storage, Penerimaan, Produk Daging, Proses Produk.

**Spesifikasi:**
- [`screens/25-pemotongan.md`](screens/25-pemotongan.md) (13 artboard, 3 layar) — rincian: `rinci/07-pemotongan-karkas.md`
- [`screens/26-karkas.md`](screens/26-karkas.md) (6 artboard, 2 layar) — rincian: `rinci/07-pemotongan-karkas.md`
- [`screens/27-cold-storage.md`](screens/27-cold-storage.md) (13 artboard, 4 layar) — rincian: `rinci/08-cold-storage-produk.md`
- [`screens/28-produk-daging.md`](screens/28-produk-daging.md) (15 artboard, 3 layar) — rincian: `rinci/08-cold-storage-produk.md`

**Selesai bila:** Peran `cold-storage` mengelola; `farm-manager` hanya lihat.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 9 — Penjualan
Customer, Sales Order (wizard 4 langkah), Nota Timbang, Invoice, Kwitansi, Surat Jalan, Pembayaran, Pengiriman, Jasa & Pupuk.

**Spesifikasi:**
- [`screens/29-customer.md`](screens/29-customer.md) (13 artboard, 3 layar) — rincian: `rinci/09-penjualan-order.md`
- [`screens/30-sales-order.md`](screens/30-sales-order.md) (20 artboard, 3 layar) — rincian: `rinci/09-penjualan-order.md`
- [`screens/31-nota-timbang.md`](screens/31-nota-timbang.md) (7 artboard, 2 layar) — rincian: `rinci/09-penjualan-order.md`
- [`screens/32-invoice.md`](screens/32-invoice.md) (10 artboard, 2 layar) — rincian: `rinci/10-penjualan-tagihan-kirim.md`
- [`screens/33-kwitansi.md`](screens/33-kwitansi.md) (8 artboard, 2 layar) — rincian: `rinci/10-penjualan-tagihan-kirim.md`
- [`screens/34-surat-jalan.md`](screens/34-surat-jalan.md) (11 artboard, 3 layar) — rincian: `rinci/10-penjualan-tagihan-kirim.md`
- [`screens/35-pembayaran.md`](screens/35-pembayaran.md) (14 artboard, 3 layar) — rincian: `rinci/10-penjualan-tagihan-kirim.md`
- [`screens/36-pengiriman.md`](screens/36-pengiriman.md) (17 artboard, 3 layar) — rincian: `rinci/10-penjualan-tagihan-kirim.md` · `rinci/09-penjualan-order.md`

**Selesai bila:** `management` hanya lihat di semua; alur dokumen SO→Surat Jalan→Pengiriman→Invoice→Pembayaran→Kwitansi konsisten.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 10 — Keuangan & Mitra
Biaya (+form), Pendapatan (komponen prototipe `Main`), Profitabilitas, Mitra (daftar + satu Detail Mitra bertab Ternak aktif/Kontrak/Ledger, hanya baca).

**Spesifikasi:**
- [`screens/03-biaya.md`](screens/03-biaya.md) (17 artboard, 2 layar) — rincian: `rinci/11-keuangan.md`
- [`screens/01-pendapatan.md`](screens/01-pendapatan.md) (2 artboard, 1 layar) — rincian: `rinci/11-keuangan.md`
- [`screens/02-profitabilitas.md`](screens/02-profitabilitas.md) (2 artboard, 1 layar) — rincian: `rinci/11-keuangan.md`
- [`screens/04-mitra.md`](screens/04-mitra.md) (5 artboard, 4 layar) — rincian: `rinci/14-mitra-web-keluar.md`

**Selesai bila:** Biaya sistem hanya-baca; periode CLOSED menolak.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 11 — Laporan & Dokumen
Pusat Laporan (43 laporan, kelompok, cari), Tampilan Laporan (saring, bagikan PDF/Excel/CSV, lanskap, >500 baris), Penampil Dokumen (4 jenis, zoom, unduh).

**Spesifikasi:**
- [`screens/38-laporan.md`](screens/38-laporan.md) (14 artboard, 2 layar) — rincian: `rinci/12-tugas-laporan.md`
- [`screens/37-penampil-dokumen.md`](screens/37-penampil-dokumen.md) (8 artboard, 1 layar) — rincian: `rinci/01-umum-auth.md`

**Selesai bila:** Ekspor & bagikan berfungsi; lanskap hanya di tampilan laporan.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

## Fase 12 — Pengerasan
Aksesibilitas (TalkBack), font scale 130 % tanpa teks terpotong & 200 % aksi utama tetap terjangkau, performa daftar (Baseline Profile), uji peran×layar, Pagination, crash reporting, rilis internal.

**Selesai bila:** Checklist rilis di `AGENTS.md` §12 terpenuhi.

- [ ] Implementasi UI
- [ ] State & ViewModel
- [ ] Preview semua varian
- [ ] Test peran & validasi
- [ ] Review aksesibilitas

---
_Cakupan: 38 modul, 446 artboard, 127 komponen prototipe → 113 ID layar (105 layar ber-rute + 8 sheet/komponen tanpa rute). Daftar lengkap layar & rute: `NAVIGATION.md` §7._
