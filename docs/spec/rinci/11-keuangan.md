# 11 · Keuangan — Biaya, Pendapatan, Profitabilitas

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`01-pendapatan`](../screens/01-pendapatan.md) · [`02-profitabilitas`](../screens/02-profitabilitas.md) · [`03-biaya`](../screens/03-biaya.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-601** Biaya (+ sheet Rincian & Saring) · **AFMS-602** Catat / Ubah Biaya · **AFMS-603** Pendapatan · **AFMS-604** Profitabilitas.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama.

## Aturan umum

- Akses: `finance`, `super-admin` (kelola) dan `management`/CEO (lihat saja; FAB `Catat Biaya` dan tombol `Ubah Biaya` disembunyikan). **ABK dan Tim Cold Storage tidak punya akses**; Farm Manager tidak melihat modul ini.
- Biaya **Sistem** diposting otomatis oleh modul lain (pakan, kesehatan, pemotongan, pembelian ternak, gaji) — hanya-baca di sini.
- Void biaya dan koreksi periode yang sudah ditutup dilakukan lewat web (Adjustment).
- Total selalu dihitung server; aplikasi tidak menjumlahkan sendiri di luar tampilan saringan lokal.

| Kelompok biaya (`kelompok`) | Label |
|---|---|
| `purchase` | Pembelian Ternak |
| `feed` | Pakan |
| `medical` | Obat & Vaksin |
| `slaughter` | Pemotongan |
| `transport` | Transport |
| `labor` | Tenaga Kerja/ABK |
| `operational` | Operasional |
| `other` | Lainnya |

| Lencana | Latar | Teks |
|---|---|---|
| Status `Posted` | `#ECFDF5` | `#047857` |
| Status `Void` | `#FEF2F2` | `#B91C1C` |
| Sumber `Sistem` | `#F0F9FF` | `#0369A1` |
| Sumber `Manual` | `#F3F4F6` | `#374151` |

---

## AFMS-601 · Biaya

- Artboard: `Biaya-Layar`, `Biaya` (daftar utuh), `Biaya-Kelompok` (Operasional dipilih), `Biaya-Kosong`, `Biaya-Management`, `Biaya-Tersimpan`, `Biaya-Saring`, `Biaya-Rincian-Manual`, `Biaya-Rincian-Sistem`, `Biaya-Rincian-Void`.
- Props: `kelompok` = `semua|purchase|feed|medical|slaughter|transport|labor|operational`; `status` = `semua|posted|void`; `peran` = `finance|management|super-admin`; `keadaan` = `normal|tersimpan|kosong`; `lapisan` = `none|manual|sistem|void|saring`.
- Kepala: kembali + `Biaya` + tombol ikon saring (label `Saring kategori, kandang, dan supplier`); chip periode `Semua` · **`Bulan Ini`** (default) · `Bulan Lalu` · `Tahun Ini` · `Pilih Tanggal`. Bottom nav tampil.

Susunan (padding `12 16 120`, gap 12):

1. **Toast hijau muda** (hanya `tersimpan`, r12): `Biaya BIAYA-2026-11-0025 sebesar Rp 275.000 berhasil diposting.`
2. **Kartu ringkasan**: label 11/16 `Total Biaya (posted, sesuai saringan)`; nilai **22/30 Bold**; sub 12/16 `24 baris termasuk void · 1–13 Nov 2026`.
3. Seksi **`PER KELOMPOK BIAYA`** — baris kartu menggulir horizontal (lebar 158, padding 10×12, r14), diurutkan dari total terbesar; ketuk = saring kelompok (ketuk lagi = lepas; terpilih: garis `#B84A62`, latar `#FDF5F7`, nama `#99394E`):
   - nama 13/18 SemiBold (elipsis) · total 15/22 Bold · `12 transaksi · 62,4%` (12/16) · progress bar tinggi 4 `#B84A62` (lebar = persen, min 2%).
4. Kolom cari: `Cari nomor, keterangan, atau eartag…`.
5. Chip status: **`Semua`** · `Posted` · `Void`.
6. **Kartu biaya** (ketuk → sheet Rincian):
   - Baris 1: kategori 15/22 SemiBold · kanan nominal 16/22 Bold.
   - Baris 2 (13/18): `BIAYA-2026-11-0024 · 12 Nov 2026`.
   - Baris 3 (13/18): keterangan (`Gaji Tim Kandang Agus Oktober 2026`).
   - (void) baris merah: `Void: Salah input nominal`.
   - (opsional, 12/16 abu) alokasi: `Kandang 2` · `Kandang Karantina · Eartag DMB-0183 · Supplier UD Ternak Makmur`.
   - Baris bawah: kiri lencana sumber (`Sistem`/`Manual`, tanpa titik) · kanan lencana status (`Posted`/`Void`, dengan titik).
   - **Void**: latar `#F9FAFB`; nominal & keterangan abu + dicoret.
7. Kaki: `Menampilkan 14 dari 24`; lalu catatan 12/16: `Biaya bertanda Sistem dibuat otomatis oleh modul lain dan hanya dapat dikoreksi dari transaksi sumbernya. Biaya pada periode yang sudah ditutup hanya dapat dikoreksi melalui Adjustment di web.`
8. **Kosong** (ikon grafik): `Belum ada biaya sesuai saringan` / `Ubah kata pencarian, kelompok, atau status.`
9. FAB `Catat Biaya` → AFMS-602 (bukan `management`).

### Sheet · Rincian Biaya

- Padding `8 16 34`; judul `Rincian Biaya` + ✕.
- Baris kode (13/18 abu) + lencana status; nominal **24/32 Bold** (void: abu + dicoret).
- Kartu kunci-nilai (label 13/18, nilai 14/20 Medium rata kanan): `Tanggal` · `Kategori` · `Kelompok` · `Keterangan` · `Supplier / Vendor` · `Alokasi` · `Sumber` (`Manual` atau `Sistem · feed-tx-48`). Kosong → `—`.
- Kotak sesuai jenis:
  - Void (merah): `Void: Salah input nominal. Biaya ini tidak lagi dihitung dalam laporan.`
  - Sistem (biru): `Biaya ini dibuat otomatis oleh sistem (feed-tx-48) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.`
  - Manual + Posted + pengelola: tombol primer `Ubah Biaya` → AFMS-602 mode ubah; di bawahnya teks tengah `Void biaya dilakukan di web.`

### Sheet · Saring Biaya

- 3 pemilih: `Kategori` (`Semua kategori`) · `Kandang` (`Semua kandang`) · `Supplier` (`Semua supplier`).
- Tombol: `Reset` (garis-tepi) · `Terapkan` (primer), sama lebar, gap 12.

Data contoh: Gaji ABK / Karyawan Rp 2.650.000 (Sistem · payroll-22, Kandang 2) · Listrik & Air Rp 1.840.000 (Manual) · Pakan — Pembelian CF (Complete Feed) 2.000 kg Rp 8.000.000 (Sistem, Supplier CV Pakan Nusantara) · Operasional Kandang Rp 380.000 (**Void**: Salah input nominal) · Pembelian Ternak DMB-0183 Rp 1.900.000 (Sistem, UD Ternak Makmur).

---

## AFMS-602 · Catat / Ubah Biaya

- Artboard: `Form-Biaya-Layar`, `Form-Biaya` (terisi, utuh), `Form-Biaya-Ubah`, `Form-Biaya-Salah`, `Form-Biaya-Eartag`, `Form-Biaya-Tutup`, `Form-Biaya-Kategori`.
- Props: `mode` = `baru|ubah`; `keadaan` = `awal|terisi|salah|eartag|tutup`; `lapisan` = `none|kategori`.
- App bar ✕; judul `Catat Biaya` / `Ubah Biaya` (mode ubah + subjudul kode `BIAYA-2026-11-0022`). Isi padding 16, gap 16.

1. **Banner galat server** (merah, r12; tampil hanya bila server menolak):
   - Periode ditutup: `Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.` (field Tanggal bergaris merah)
   - Eartag tak dikenal: `Ternak dengan eartag "DMB-9999" tidak ditemukan.`
2. Pengantar (mode baru): `Untuk biaya manual. Biaya pakan, kesehatan, pemotongan, dan pembelian ternak diposting otomatis oleh modulnya.`

**Seksi `DATA BIAYA`**

| Field | Kontrol | Validasi / bantuan |
|---|---|---|
| Tanggal | tanggal (default hari ini) | bantuan: `Harus berada di periode yang masih terbuka.` |
| Kategori biaya | pemilih → sheet; placeholder `Pilih kategori`; terisi `Operasional Kandang (Operasional)` | wajib → `Kategori biaya wajib dipilih.` |
| Nominal | rupiah (awalan `Rp`, 16/22 SemiBold, pemisah ribuan otomatis) | wajib → `Nominal wajib diisi dan lebih dari 0.` |
| Supplier / vendor `(opsional)` | pemilih, default `Tidak ada` | |
| Keterangan `(opsional)` | teks | |

**Seksi `ALOKASI BIAYA (opsional)`** — pengantar: `Semakin spesifik, semakin akurat profit per kandang, mitra, dan produk.`

| Field | Kontrol | Bantuan |
|---|---|---|
| Kandang | pemilih, default `Tidak dialokasikan` | |
| Ternak (eartag) | teks, placeholder `mis. DMB-0142` | galat field: `Ternak dengan eartag ini tidak ditemukan.` · bantuan: `Kandang dan mitra ternak terisi otomatis bila dikosongkan.` |
| Mitra | pemilih, default `Bukan biaya mitra` | `Biaya mitra (non-pembelian) menjadi potongan default settlement.` |
| Produk | pemilih, default `Tidak dialokasikan` | |

Tombol bawah: **`Posting Biaya`** (baru) / `Simpan Perubahan` (ubah). Berhasil → AFMS-601 keadaan `tersimpan`.

### Sheet · Kategori Biaya

Daftar radio (tinggi maks 720, menggulir; baris min 52; radio 20 — terpilih cincin 6px `#B84A62`, latar baris `#FDF5F7`, nama SemiBold). Tiap baris: nama kategori 15/20 + kelompok 12/16:

`Pakan` (Pakan) · `Gaji ABK / Karyawan` (Tenaga Kerja/ABK) · `Obat-obatan` (Obat & Vaksin) · `Vaksin` (Obat & Vaksin) · `Listrik & Air` (Operasional) · `Maintenance` (Operasional) · `Operasional Kandang` (Operasional) · `Lain-lain` (Lainnya) · `Pembelian Ternak` (Pembelian Ternak) · `Jasa Pemotongan` (Pemotongan) · `Packaging` (Pemotongan) · `Transportasi` (Transport).

Daftar kategori diambil dari master server — urutan di atas adalah urutan pada artboard. Memilih → menutup sheet.

---

## AFMS-603 · Pendapatan

- Artboard: `Main` (layar pertama; di kanvas lama bernama `Pendapatan-Layar`), `Pendapatan-Kosong`. Composable: `PendapatanScreen`, rute `pendapatan`.
- Props: `periode` = `semua|bulan|tahun` (default `bulan`); `status` = `semua|posted|void`; `keadaan` = `normal|kosong`.
- Kepala: kembali + `Pendapatan`; chip periode **3 butir saja**: `Semua` · **`Bulan Ini`** · `Tahun Ini`. Bottom nav tampil. **Hanya-baca — tanpa FAB** (pendapatan lahir dari invoice).

1. **Kartu total** (padding 14): label 12/16 `Total pendapatan`; nilai **26/32 Bold**; sub 13/18 `3 transaksi terposting`. Hanya menjumlahkan yang berstatus terposting.
2. Kolom cari: `Cari nomor, customer, atau invoice…`.
3. Chip status: **`Semua`** · `Posted` · `Void`.
4. **Kartu pendapatan**:
   - Baris 1: kode `REV-2026-11-0012` (14/20 SemiBold **abu `#4B5563`**, bukan warna primer) + lencana `Terposting` (hijau) / `Dibatalkan` (abu).
   - Baris 2: customer / sumber 15/20 SemiBold · kanan total 16/22 Bold.
   - Baris 3 (13/18): `10 Nov 2026 · Penjualan domba · Paket sate`.
   - Baris 4 (13/18): `Sumber: INV-2026-11-0004` + chevron (hanya bila sumber invoice → ketuk membuka AFMS-510). Sumber `Manual` tanpa chevron.
   - **Dibatalkan**: latar `#F9FAFB`; customer & total abu + dicoret.
5. Kaki: `Menampilkan 3 pendapatan`.
6. **Kosong** (ikon koin): `Belum ada pendapatan` / `Pendapatan tercatat otomatis saat invoice penjualan diposting. Buat sales order untuk memulainya.` · saringan: `Tidak ada pendapatan pada saringan ini` / `Ubah periode, status, atau kata pencarian.`

Catatan label: chip memakai kata `Posted`/`Void`, lencana memakai `Terposting`/`Dibatalkan` — ikuti persis artboard.

---

## AFMS-604 · Profitabilitas

- Artboard: `Profitabilitas-Layar`, `Profitabilitas-Kosong`.
- Props: `periode` = `semua|bulan|tahun` (default `bulan`); `tampilan` = `kandang|produk`; `keadaan` = `normal|kosong`.
- Kepala: kembali + `Profitabilitas`; chip periode `Semua` · **`Bulan Ini`** · `Tahun Ini`. Bottom nav tampil. Hanya-baca.

1. **Grid 2×2** (gap 8; padding 12×14; label 12/16, nilai 17/24 Bold):
   | Kartu | Contoh | Gaya |
   |---|---|---|
   | `Pendapatan` | Rp 64.750.000 | |
   | `Total biaya` | Rp 43.350.000 | |
   | `Profit` | Rp 21.400.000 | latar `#ECFDF5`, label & nilai `#047857` |
   | `Margin` | 33,0% | `—` bila pendapatan 0 |
2. **Kontrol segmen** 2 tab (wadah `#EEF0F3` r12 pad 4; butir h36 r9; aktif putih, teks `#1F2937` 600, bayangan tipis): **`Kandang`** · `Produk`.
3. **Kartu baris** (tidak bisa diketuk; gap 6):
   - Baris 1: nama 15/20 SemiBold (`Kandang 1`) · kanan `84 ekor` (13/18; `—` untuk produk/umum).
   - Baris 2: grid 3 kolom — label 11/14 abu + nilai 13/18: `Pendapatan` · `Biaya` · `Profit` (SemiBold; hijau `#047857`, **merah `#B91C1C` bila negatif**).
   - Baris 3: progress bar tinggi 6 `#B84A62` (lebar = margin × 2,5, dibatasi 4–100%) + kanan `Margin 39,0%` (13/18 SemiBold).
4. Catatan kaki (12/16 tengah): `Hanya baca. Cetak atau PDF lewat website AFMS atau Laporan Laba Rugi.`
5. **Kosong** (ikon grafik garis): `Belum ada data laba pada periode ini` / `Profit dihitung dari pendapatan dan biaya yang sudah terposting. Catat transaksi dulu agar laba bisa dilihat.`

Rumus tampilan: profit = pendapatan − biaya; margin = profit ÷ pendapatan × 100 (1 desimal, koma). Angka ringkasan = jumlah baris tab aktif (dihitung server).

Data contoh — Kandang: Kandang 1 (84 ekor) 24.800.000 / 15.120.000 · Kandang 2 (62 ekor) 18.950.000 / 14.230.000 · Kandang 3 (45 ekor) 13.000.000 / 9.400.000 · `Tanpa kandang (umum)` 8.000.000 / 4.600.000. Produk: `Hewan hidup` 40.000.000 / 27.450.000 · `Karkas` 12.350.000 / 8.200.000 · `Daging potong` 8.400.000 / 5.700.000 · `Jasa aqiqah & pupuk` 4.000.000 / 2.000.000.
