# 02 · Beranda, Menu Modul, Aksi Cepat, Bottom Navigation

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`12-login-umum`](../screens/12-login-umum.md) · [`13-beranda`](../screens/13-beranda.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-003** Beranda Super Admin · **AFMS-004** Beranda Manajer · **AFMS-005** Beranda Finance · **AFMS-006** Beranda Staff (ABK) · **AFMS-007** Menu Modul · **AFMS-008** Sheet Aksi Cepat + Bottom Navigation.

Semua ukuran dalam `dp` (teks dalam `sp`), diambil 1:1 dari artboard 390 × 844. Token warna/tipografi merujuk ke `../DESIGN.md`.
Link artboard: `https://claude.ai/artifact/CdQPtkP8yuxorTy6usLMmD#artboard-<NamaArtboard>`.

---

## Kerangka bersama semua Beranda

Urutan dari atas ke bawah, satu `LazyColumn` yang menggulir di atas bottom nav yang menempel:

1. **Header hangat** (`surfaceWarm #FBF7F2`, garis bawah `#EDE4D8`), padding `56 16 16` (56 = status bar + jarak), gap antarbaris 12.
   - Kiri: salam `Assalamu'alaikum,` (13/18, `#5B6472`) lalu nama pengguna (20/28 SemiBold; di Beranda Staff 22/28).
   - Kanan: dua tombol ikon 44 × 44, radius 12, latar putih, border `#EDE4D8`, ikon 22 warna `#374151`, jarak 8.
     - Manajer / Finance / Super Admin: **Cari** → AFMS-011, **Notifikasi** → AFMS-012.
     - Staff (ABK): **Scan QR** → AFMS-009, **Notifikasi**. Ukuran tombol 48 × 48, radius 14, ikon 24.
     - Lencana notifikasi: pil min-lebar 20, tinggi 20, radius 10, latar `#B84A62`, teks putih 11/16 Bold, border 2 `#FBF7F2`, posisi `top -5, right -5`. Sembunyikan bila 0. `contentDescription`: `Notifikasi, N belum dibaca`.
   - Baris chip (tinggi 28, radius 999, gap 8):
     - Chip peran: latar `#F9E5EA`, teks `#99394E` 12/16 SemiBold. Isi: `Super Admin` / `Farm Manager` / `Management` / `Auditor` / `Finance`.
     - Chip farm: latar putih, border `#EDE4D8`, ikon pin 14, teks `#374151` 12/16 Medium. Contoh: `Boyolali`. Ketuk → AFMS-013 Sheet Pilih Farm.
2. **Isi** padding `20 16 44` (Manajer `20 16 24`, Finance `16 16 44`), jarak antarseksi **24**, jarak judul seksi ke isi **10**.
3. **Bottom navigation** menempel di bawah (lihat bagian AFMS-008).

**Judul seksi** (dipakai di seluruh aplikasi): 13/20 SemiBold, UPPERCASE, letter-spacing 0.06em, warna `#4B5563`. Opsional di kanan: tautan teks `Lihat semua` (13/20 SemiBold `#99394E`, area sentuh diperluas 12 vertikal / 8 horizontal).

**Kartu daftar**: wadah putih, border 1 `#E5E7EB`, radius 14, anak-anak dipisah garis `#EEF0F3`.

**Baris "Perlu Perhatian"**: min-tinggi 64, padding `10 10 10 14`, gap 12 → kotak ikon 36 × 36 radius 10 (latar & warna ikon mengikuti tingkat: bahaya `#FEF2F2`/`#B91C1C`, peringatan `#FFFBEB`/`#B45309`), judul 15/20 SemiBold, subjudul 13/18 `#6B7280`, chevron kanan 20 `#6B7280`. Lencana jumlah di samping judul seksi: tinggi 20, radius 10, latar `#FEF2F2`, teks `#B91C1C` 12/20 Bold.

**Kartu statistik** (grid 2 kolom, gap 12): min-tinggi 96, padding `12 14`, radius 14, border `#E5E7EB`. Baris 1: titik 8 × 8 berwarna + label 13/18 `#4B5563`. Baris 2: angka 26/32 Bold (nilai rupiah 22/32 Bold), `tabular-nums`. Baris 3: keterangan 12/16 `#6B7280`. Seluruh kartu bisa diketuk.

**Tile aksi cepat (tanpa bingkai)**: ikon dalam kotak 56 × 56 radius 18 latar `#F9E5EA` ikon 24 `#99394E`, label 12/16 Medium di bawah (gap 6).

**Baris kunci–nilai**: min-tinggi 48, padding `8 14`, label kiri 14/20 `#374151`, nilai kanan 15/20 SemiBold `tabular-nums`.

**Lencana status** (pil): tinggi 24, radius 12, padding horizontal 10, titik 6 + teks 12/16 SemiBold. Varian warna di `../DESIGN.md` §Status.

---

> **Beranda Tim Cold Storage** tidak digambar di prototipe → desain pelengkap `15-desain-pelengkap.md` §P-12 (`BerandaColdStorageScreen`, termasuk isi Sheet Aksi Cepat untuk peran itu).

## AFMS-004 · Beranda Manajer

- Artboard: `Beranda-Manajer-Layar` (layar pertama), `Beranda-Manajer` (seluruh isi · Farm Manager), `Beranda-Manajer-Management` (seluruh isi · Management).
- Peran: `farm-manager` (default), `management`, `auditor`.
- Bottom nav: Beranda (aktif) · Modul · **Aksi** · Laporan · Akun.

### Urutan seksi

| # | Seksi | Isi | Aturan peran |
|---|---|---|---|
| 1 | Header | Salam + nama (`Pak Dian`), Cari, Notifikasi (3), chip peran, chip farm `Boyolali` | Label chip peran: `Farm Manager` / `Management` / `Auditor` |
| 2 | **Perlu Perhatian** (lencana `3`) | Kartu daftar berisi baris perhatian | Semua |
| 3 | **Ringkasan** | Grid 2 × 2 kartu statistik | Semua |
| 4 | **Aksi Cepat** | Baris tile 83 lebar, gap 8: Scan QR, Timbang, Kesehatan, Mutasi | `auditor`: seksi disembunyikan. `management`: hanya **Scan QR**. `farm-manager`: keempatnya |
| 5 | **Kandang** | Kartu daftar okupansi per kandang | Semua |
| 6 | **Operasional** | Baris kunci–nilai | Semua |
| 7 | **Penjualan & Keuangan** | Grid 2 kartu statistik | **Hanya `management`** |
| 8 | **Tugas Hari Ini** + `2 dari 5 selesai` + `Lihat semua` | Kartu daftar tugas | Semua |
| 9 | **Serah Terima Terakhir** | Satu kartu | Semua |

### Isi contoh (pakai sebagai data pratinjau / mock)

**Perlu Perhatian**

| Tingkat | Judul | Subjudul | Tujuan |
|---|---|---|---|
| bahaya (ikon jam) | `2 tugas terlambat` | `Melewati batas waktu hari ini` | AFMS-704 Tugas (saring terlambat) |
| peringatan (ikon kotak) | `3 item stok menipis` | `Di bawah stok minimum` | AFMS-301 Stok (saring rendah) |
| peringatan (ikon papan klip) | `Selisih serah terima Kandang 2` | `Shift pagi · selisih 1 ekor` | AFMS-209 Detail Serah Terima |

**Ringkasan** (warna titik)

| Label | Titik | Nilai | Keterangan | Tujuan |
|---|---|---|---|---|
| Ternak Aktif | `#047857` | `120` | `ekor di 3 kandang` | AFMS-101 |
| Sakit | `#B91C1C` | `4` | `ekor dalam perawatan` | AFMS-109 |
| Dikarantina | `#B45309` | `6` | `ekor` | AFMS-112 |
| Belum Ditimbang | `#0369A1` | `15` | `ekor melewati jadwal` | AFMS-106 tab Belum Ditimbang |

**Kandang** — tiap baris: padding `12 14`, gap 8. Baris atas: nama (15/20 SemiBold) dan kanan `49 / 60 ekor · 82%` (13/20 `#4B5563`, persen SemiBold `#1F2937`). Baris bawah: progress bar tinggi 8 radius 4, track `#EEF0F3`, isi `#B84A62`. Ketuk → AFMS-202 Detail Kandang.

| Kandang | Terisi / kapasitas | % |
|---|---|---|
| Kandang 1 | 49 / 60 ekor | 82% |
| Kandang 2 | 46 / 90 ekor | 51% |
| Kandang 3 | 25 / 84 ekor | 30% |

**Operasional**: `Timbang hari ini` → `12 ekor` · `Mutasi hari ini` → `3 ekor` · `Pakan terpakai bulan ini` → `1.850 kg`.

**Penjualan & Keuangan** (management): `Pendapatan` → `Rp 186,5 jt` / `bulan ini` · `Invoice Jatuh Tempo` → `2` / `Rp 24,8 jt belum dibayar`.

**Tugas Hari Ini** — baris min-tinggi 64, padding `10 14`: judul 15/20 SemiBold, subjudul `Kandang · Nama ABK` 13/18 `#6B7280`, lencana status di kanan.

| Tugas | Lokasi · petugas | Status |
|---|---|---|
| Timbang rutin Blok A1 | Kandang 1 · Slamet | Terlambat (bahaya) |
| Semprot disinfektan | Kandang 3 · Wawan | Terlambat (bahaya) |
| Bersihkan Kandang 2 | Kandang 2 · Agus | Proses (peringatan) |
| Pemberian pakan pagi | Kandang 1 · Agus | Selesai (sukses) |
| Cek air minum | Kandang 3 · Slamet | Selesai (sukses) |

**Serah Terima Terakhir**: `Kandang 2 · Shift pagi ke siang` / `Hari ini 14.00 · Agus ke Slamet` / lencana peringatan `Selisih 1 ekor`, chevron kanan → AFMS-209.

---

## AFMS-005 · Beranda Finance

- Artboard: `Beranda-Finance-Layar` (chip periode interaktif), `Beranda-Finance` (seluruh isi), `Beranda-Finance-Beres` (tidak ada yang perlu perhatian).
- Peran: Finance. Bottom nav: Beranda · Modul · **Aksi** · Laporan · Akun.
- State: `periode` = `hari | minggu | bulan (default) | tahun`; `keadaan` = `normal | beres`.

### Urutan seksi

1. **Header** — nama `Bu Sarah`, Cari, Notifikasi (2), chip `Finance`, chip farm.
2. **Chip periode** — 4 chip sama lebar, tinggi 36, radius 18, gap 8, teks 13/18: `Hari Ini`, `Minggu Ini`, `Bulan Ini`, `Tahun Ini`.
   - Aktif: latar `#FDF5F7`, border `#B84A62`, teks `#99394E` SemiBold.
   - Nonaktif: latar putih, border `#D1D5DB`, teks `#374151` Medium.
3. **Grid KPI 2 × 2** (angka 22/32 Bold, tidak membungkus):

| Label | Titik | Keterangan |
|---|---|---|
| Pendapatan | `#047857` | mengikuti periode: `hari ini` / `minggu ini` / `bulan ini` / `tahun ini` |
| Biaya | `#B45309` | sama |
| Laba | `#99394E` | `margin 35,9%` |
| Piutang Customer | `#0369A1` | `posisi hari ini` (tidak ikut periode) |

   Data contoh per periode:

| Periode | Pendapatan | Biaya | Laba | Margin |
|---|---|---|---|---|
| hari | Rp 6,4 jt | Rp 2,1 jt | Rp 4,3 jt | margin 67,2% |
| minggu | Rp 31,5 jt | Rp 19,8 jt | Rp 11,7 jt | margin 37,1% |
| bulan | Rp 136,0 jt | Rp 87,2 jt | Rp 48,8 jt | margin 35,9% |
| tahun | Rp 1,42 M | Rp 0,96 M | Rp 0,46 M | margin 32,4% |

   Piutang: `Rp 21,5 jt` (normal) / `Rp 11,7 jt` (beres).

4. **Perlu Perhatian** (lencana `4`):

| Tingkat | Judul | Subjudul |
|---|---|---|
| bahaya | `2 invoice jatuh tempo` | `Sisa tagihan Rp 9,8 jt` |
| peringatan | `3 pembelian belum dibayar` | `Persediaan · Rp 14,6 jt` |
| peringatan | `1 sales order masih draft` | `Belum diterbitkan` |
| peringatan | `Gaji menunggu pembayaran` | `Tim Kandang · periode Oktober 2026` |

   **State `beres`**: lencana disembunyikan, daftar diganti satu kartu (min-tinggi 64, padding `10 14`): kotak ikon 36 latar `#ECFDF5` ikon centang `#047857`, judul `Tidak ada yang perlu perhatian`, subjudul `Tagihan dan pembayaran dalam keadaan baik.`

5. **Aksi Cepat** — grid 4 kolom tile tanpa bingkai: `Sales Order` → AFMS-505, `Catat Pembayaran` → AFMS-517, `Catat Biaya` → AFMS-602, `Customer` → AFMS-501.
6. **Invoice Jatuh Tempo** + `Lihat semua` → AFMS-509 (chip Jatuh Tempo). Baris: padding `12 14`; atas kiri nomor invoice (15/20 SemiBold tabular), kanan nominal (15/20 SemiBold); subjudul `Customer · jatuh tempo 6 Nov 2026`; lencana bahaya `Terlambat 7 hari` (margin atas 6).
   - Contoh: `INV-2026-10-0019` · `Rp 5.600.000` · `Aqiqah Berkah · jatuh tempo 6 Nov 2026` · `Terlambat 7 hari`; `INV-2026-11-0004` · `Rp 4.200.000` · `RM Sate Barokah · jatuh tempo 10 Nov 2026` · `Terlambat 3 hari`.
   - **State `beres`** → kartu kosong (padding `24 20`, rata tengah): ikon kwitansi-centang 48 `#6B7280`, judul 16/22 SemiBold `Tidak ada invoice jatuh tempo`, isi 14/20 `#4B5563` `Semua tagihan masih dalam masa pembayaran.`
7. **Pembayaran Terakhir** + `Lihat semua` → AFMS-516. Baris: nama customer + nominal, subjudul `12 Nov 2026 · Transfer · INV-2026-11-0002`. Ketuk → AFMS-518.

---

## AFMS-006 · Beranda Staff (ABK)

- Artboard: `Beranda-Staff-Layar`, `Beranda-Staff` (seluruh isi), `Beranda-Staff-Tanpa-Tugas`, `Beranda-Staff-Belum-Terhubung`.
- Peran: ABK. Bottom nav: Beranda · Modul · **Aksi** · **Tugas** · Akun (slot ke-4 = Tugas, bukan Laporan).
- State `keadaan` = `normal | tanpa-tugas | belum-terhubung`.
- **Prinsip ABK**: target sentuh lebih besar (tombol header 48, judul baris 16/20, tile aksi 104 tinggi), **tanpa nilai rupiah** di mana pun.

### Urutan seksi

1. **Header** — nama `Agus` (22/28), tombol Scan QR + Notifikasi (1).
   - Normal: chip penempatan (latar `#F9E5EA`, ikon rumah) `Kandang 2 · Blok A1` + chip putih (ikon jam) `Shift Pagi`.
   - `belum-terhubung`: hanya chip putih `Semua kandang`.
2. **Banner info** (hanya `belum-terhubung`): latar `#F0F9FF`, border `#BAE6FD`, radius 14, padding `12 14`, ikon info 20 `#0369A1`; judul 14/20 SemiBold `Akun belum dihubungkan ke Data ABK`; isi 13/18 `#0C4A6E` `Anda melihat seluruh kandang. Hubungi Farm Manager untuk mengatur kandang, blok, dan shift Anda.`
3. **Tugas Hari Ini** + `Lihat semua` → AFMS-704.
   - Kepala kartu: `2 dari 5 selesai` (14/20 SemiBold) dan kanan `3 tersisa` (`#4B5563`); progress bar tinggi 8, isi **`#047857`** (hijau, bukan primary), 40%.
   - Baris tugas min-tinggi 60: judul 16/20 SemiBold, subjudul `Tenggat 10.00`, lencana status. Contoh: `Bersihkan Kandang 2` · Proses; `Timbang Blok A1` · `Tenggat 15.00` · Belum Dikerjakan; `Pemberian pakan sore` · `Tenggat 16.00` · Belum Dikerjakan. (Keduanya memakai warna peringatan.)
   - **State `tanpa-tugas`**: kartu kosong padding `28 20`, ikon centang-kotak 48, judul `Tidak ada tugas hari ini`, isi `Tugas baru dari Farm Manager akan muncul di sini.`
4. **Aksi Cepat** — grid **3 kolom**, gap 8, tile **berbingkai** tinggi 104, radius 14, border `#E5E7EB`, kotak ikon 48 radius 16 ikon 28, label 13/16 SemiBold:
   `Timbang` → AFMS-107 · `Kesehatan` → AFMS-110 · `Pemberian Pakan` → AFMS-309 · `Mutasi` → AFMS-205 · `Serah Terima Shift` → AFMS-208 · **`Scan QR`** → AFMS-009 (tile ditonjolkan: latar & border `#B84A62`, teks putih, kotak ikon `#99394E`).
5. **Kandang Saya** (judul menjadi `Semua Kandang` bila `belum-terhubung`) — grid 2 × 2:

| Label | normal | belum-terhubung |
|---|---|---|
| Ternak | `46` · `ekor di Kandang 2` | `120` · `ekor di 3 kandang` |
| Sakit | `2` · `ekor dalam perawatan` | `4` |
| Dikarantina | `1` · `ekor` | `6` |
| Belum Ditimbang | `9` · `ekor melewati jadwal` | `15` |

   Di bawah grid: satu baris peringatan `Stok CF menipis` / `Sisa 300 kg, di bawah stok minimum` → AFMS-302 Kartu Stok.
6. **Serah Terima Terakhir** — `Kandang 2 · Shift malam ke pagi` / `Hari ini 06.00 · Slamet ke Agus` / lencana sukses `Sesuai, tanpa selisih`.

---

## AFMS-003 · Beranda Super Admin

- Artboard: `Beranda-Super-Admin-Layar`, `Beranda-Super-Admin` (seluruh isi), `Beranda-Super-Admin-Baik`.
- State `keadaan` = `normal | baik`. Bottom nav: Beranda · Modul · **Aksi** · Laporan · Akun.

### Urutan seksi

1. **Header** — `Pak Ahmad`, Cari, Notifikasi (6; lencana hilang saat `baik`), chip `Super Admin`, chip farm.
2. **Perlu Perhatian** (lencana `6`) + `Lihat semua`:
   - `2 invoice jatuh tempo` / `Sisa tagihan Rp 9,8 jt` (bahaya)
   - `2 tugas terlambat` / `Melewati batas waktu hari ini` (bahaya)
   - `3 item stok di bawah minimum` / `Perlu pembelian ulang` (peringatan)
   - Baris ringkas penutup (min-tinggi 48, latar `#F8F9FB`, teks 14/20 Medium `#374151`, chevron): `3 hal lain: belum ditimbang, kandang hampir penuh, persetujuan`.
   - **Aturan**: tampilkan maksimal 3 butir teratas; sisanya diringkas di baris penutup yang membuka daftar lengkap.
   - **State `baik`**: kartu sukses `Semua berjalan baik` / `Tidak ada yang perlu ditindaklanjuti saat ini.`; lencana dan `Lihat semua` disembunyikan.
3. **Ringkasan** — grid 2 × 2: `Ternak Aktif` 120 / `ekor di 3 kandang` · `Sakit & Dikarantina` 10 / `4 sakit · 6 dikarantina` · `Pendapatan` `Rp 136,0 jt` / `bulan ini` (titik `#99394E`) · `Piutang Customer` `Rp 21,5 jt` / `posisi hari ini`.
4. **Aksi Cepat** — grid 4 kolom: `Scan QR`, `Sales Order`, `Pembelian`, `Tugas`.
5. **Operasional** — `Kandang & blok` → `3 kandang · 12 blok`; `Timbang hari ini` → `12 ekor`; `Mutasi hari ini` → `3 ekor`; `Ternak disembelih bulan ini` → `14 ekor`; `Stok cold storage` → `486 kg`.
6. **Keuangan Bulan Ini** — `Biaya` → `Rp 87,2 jt`; `Laba` → `Rp 48,8 jt`.
7. **Modul** + tautan `Semua modul` → AFMS-007. Kartu putih padding 8 berisi grid 4 kolom pintasan (kotak ikon 44 radius 14, label 12/16 Medium): `Ternak`, `Penjualan`, `Stok & Persediaan`, `Tim Kandang`.

---

## AFMS-007 · Menu Modul

- Artboard: `Menu-Modul-Layar` (interaktif), `Menu-Modul` (Farm Manager), `Menu-Modul-ABK`, `Menu-Modul-Finance`, `Menu-Modul-Cari` (ada hasil), `Menu-Modul-Cari-Kosong`.
- Tab bottom nav **Modul** aktif. Slot ke-4: `Tugas` untuk ABK, `Laporan` untuk peran lain.

### Struktur

1. **Header putih** (garis bawah `#E5E7EB`, padding `56 16 12`): judul `Modul` 20/28 SemiBold; kolom cari tinggi 44, radius 12, border `#8A92A0`, ikon kaca pembesar kiri, placeholder `Cari menu…`, tombol ✕ `Hapus pencarian` muncul bila ada teks.
2. **Sering Dipakai** — kartu hangat (`#FBF7F2`, border `#EDE4D8`, radius 14, padding 8), grid 4 kolom; kotak ikon 44 radius 14 **berlatar `#B84A62` ikon putih** (penanda pintasan).
   - Finance: `Sales Order`, `Invoice`, `Pembayaran`, `Biaya`.
   - Peran lain: `Penimbangan`, `Pemberian Pakan`, `Data Kandang`, `Tugas`.
   - Hanya tampilkan butir yang diizinkan untuk peran tersebut.
3. **Grup modul** — tiap grup: judul seksi, lalu kartu putih (padding 8) berisi grid 4 kolom; kotak ikon 44 latar `#F9E5EA` ikon `#99394E`; label 12/16 Medium rata tengah (boleh 2 baris). Jarak antargrup 24. Grup tanpa butir yang diizinkan **disembunyikan**.

### Katalog menu dan izin

| Grup | Menu | Izin yang dibutuhkan | Layar tujuan |
|---|---|---|---|
| **Ternak** | Master Data | `livestock.view` | AFMS-101 Daftar Ternak |
| | Ternak Masuk | `livestock.view` | AFMS-104 |
| | Penimbangan | `weighing.view` | AFMS-106 |
| | Kesehatan & Treatment | `health.view` | AFMS-109 |
| | Karantina | `health.view` | AFMS-112 |
| | Ternak Keluar | `exit.view` | AFMS-114 |
| | Kematian | `mortality.view` | AFMS-117 |
| **Kandang** | Data Kandang | `farm.view` | AFMS-201 |
| | Mutasi | `transfer.view` | AFMS-204 |
| | Serah Terima Shift | `handover.view` | AFMS-207 |
| **Stok & Persediaan** | Stok & Persediaan | `feed.view` | AFMS-301 |
| | Pemberian Pakan | `feed.view` | AFMS-308 |
| **Tim Kandang** | Data ABK | `employee.view` | AFMS-701 (`../screens/05-abk.md`) |
| | Tugas | `task.view` | AFMS-704 |
| | Perpindahan ABK | `employee.view` | AFMS-707 (`../screens/07-perpindahan.md`) |
| | Performa ABK | `performance.view` | AFMS-709 (`../screens/08-performa.md`) |
| | Gaji Tim Kandang | `payroll.view` | AFMS-711 (`../screens/09-gaji.md`) |
| **Pemotongan & Gudang** | Pemotongan | `slaughter.view` | AFMS-401 |
| | Karkas | `carcass.view` | AFMS-405 |
| | Cold Storage | `inventory.view` | AFMS-407 |
| | Produk Daging Potong | `inventory.view` | AFMS-411 |
| **Penjualan** | Customer | `customer.view` | AFMS-501 |
| | Sales Order | `sales.view` | AFMS-504 |
| | Jasa Aqiqah & Pupuk | `sales.view` | AFMS-521 |
| | Nota Timbang | `sales.view` | AFMS-507 |
| | Invoice | `invoice.view` | AFMS-509 |
| | Kwitansi | `payment.view` | AFMS-511 |
| | Surat Jalan | `sales.view` | AFMS-513 |
| | Pembayaran | `payment.view` | AFMS-516 |
| | Pengiriman | `shipment.view` | AFMS-519 |
| **Mitra & Keuangan** | Mitra | `partner.view` | AFMS-605 (`../screens/04-mitra.md`) |
| | Biaya | `finance.view` | AFMS-601 |
| | Pendapatan | `finance.view` | AFMS-603 |
| | Profitabilitas | `finance.view` | AFMS-604 |

> Semua menu di katalog sudah punya artboard. Rincian modul Tim Kandang (ABK, Perpindahan, Performa, Gaji) ada di `13-tim-kandang.md`, Mitra di `14-mitra-web-keluar.md` — jangan memakai placeholder "Segera hadir".

### Izin per peran (dipakai untuk menyaring menu)

Aturan pencocokan: izin persis sama, atau pola `prefix.*` cocok dengan semua izin berawalan `prefix.`, atau `*` berarti semua.

Daftar izin per peran (`super-admin`, `farm-manager`, `abk`, `finance`) **hanya ditulis di satu tempat**: `../RBAC.md` §2 (isinya identik dengan desain layar ini).

Sumber kebenaran izin tetap **server** (respons login/profil). Daftar di atas adalah isi desain dan dipakai sebagai nilai awal/mock.

### Pencarian menu (lokal, tanpa jaringan)

- Cocokkan `query.trim().lowercase()` terhadap **nama menu** atau **nama grup** (substring).
- **Ada hasil**: judul seksi `N menu ditemukan`; kartu daftar, baris min-tinggi 64: kotak ikon 40 radius 12, nama menu 15/20 SemiBold, nama grup 13/18 `#6B7280`, chevron.
- **Kosong** (margin atas 72, rata tengah): ikon cari-minus 48 `#6B7280`; judul 16/22 SemiBold `Menu tidak ditemukan`; isi 14/20 `#4B5563` `Tidak ada menu yang cocok dengan “{query}”. Coba kata lain, misalnya “timbang”.`; tombol outline tinggi 48 `Hapus pencarian` (border `#B84A62`, teks `#99394E`).

---

## AFMS-008 · Sheet Aksi Cepat + Bottom Navigation

### Bottom Navigation (komponen `AfmsBottomNav`)

- Artboard: `BottomNav` (komponen), `Bottom-Nav-Varian` (2 varian).
- Tinggi total 98 = **64 isi + 34 safe area bawah** (di Android pakai `WindowInsets.navigationBars`, jangan hard-code 34). Latar putih, garis atas 1 `#E5E7EB`, padding horizontal 8.
- 5 slot sama lebar: **Beranda** · **Modul** · **tombol tengah** · **slot ke-4** · **Akun**.
- Butir biasa: ikon 24 (stroke 1.8), label 11/14, gap 3.
  - Aktif: warna `#B84A62`, SemiBold, plus indikator garis 28 × 3 di tepi atas (radius bawah 3).
  - Nonaktif: `#4B5563`, Medium.
- Tombol tengah: lingkaran 56, latar `#B84A62`, ikon putih 26, **border putih 4**, terangkat 22 di atas bar; label 11/14 SemiBold `#1F2937` di bawahnya.

| Parameter | Nilai | Hasil |
|---|---|---|
| `tengah` | `aksi` (default) | Ikon `+`, label `Aksi`, `contentDescription` `Aksi cepat` → membuka Sheet Aksi Cepat |
| | `scan` | Ikon bingkai QR, label `Scan QR` → AFMS-009 |
| | `none` | Tombol tengah disembunyikan |
| `slot4` | `laporan` (default) | Tab **Laporan** → AFMS-801 |
| | `tugas` | Tab **Tugas** → AFMS-704 (dipakai ABK) |
| | `none` | Slot disembunyikan; bila tombol tengah ada, Akun melebar 2× |
| `aktif` | `beranda \| modul \| laporan \| tugas \| akun` | Tab yang disorot |

Pemakaian per peran: ABK → `tengah=aksi, slot4=tugas`. Farm Manager / Management / Finance / Super Admin → `tengah=aksi, slot4=laporan`.

### Sheet Aksi Cepat (modal bottom sheet)

- Artboard: `Aksi-Cepat` (Farm Manager · 9 aksi), `Aksi-Cepat-ABK` (8), `Aksi-Cepat-Finance` (3), `Aksi-Cepat-Super-Admin` (12, digulir).
- Scrim `rgba(17,24,39,0.5)` di atas layar asal. Sheet putih, radius atas 20, padding `8 16 50`.
- Urutan: **handle** 36 × 4 radius 2 `#D1D5DB` (tengah) → baris judul tinggi 48: `Aksi Cepat` 18/24 SemiBold + tombol ✕ `Tutup` 44 × 44 → tombol utama **`Scan QR`** lebar penuh tinggi 56 radius 14 latar `#B84A62` teks putih 15/20 SemiBold dengan ikon 24 → grid aksi (margin atas 16).
- Grid: **3 kolom**, gap 8, tinggi maksimum 356 lalu menggulir. Tile: tinggi 100, radius 14, border `#E5E7EB`, padding `10 6 8`; kotak ikon 40 radius 12 latar `#F9E5EA` ikon 24 `#99394E`; label 13/16 Medium rata tengah.

| Kunci | Label | Tujuan | farm-manager | abk | finance | super-admin |
|---|---|---|:-:|:-:|:-:|:-:|
| timbang | Timbang | AFMS-107 | ✓ | ✓ | – | ✓ |
| kesehatan | Kesehatan | AFMS-110 | ✓ | ✓ | – | ✓ |
| pakan | Pemberian Pakan | AFMS-309 | ✓ | ✓ | – | ✓ |
| mutasi | Mutasi | AFMS-205 | ✓ | ✓ | – | ✓ |
| serah | Serah Terima | AFMS-208 | ✓ | ✓ | – | ✓ |
| kematian | Kematian | AFMS-118 | ✓ | ✓ | – | ✓ |
| masuk | Ternak Masuk | AFMS-105 | ✓ | – | – | ✓ |
| pembelian | Pembelian | AFMS-303 | ✓ | ✓ | – | ✓ |
| tugas | Tugas | AFMS-704 | ✓ | ✓ | – | ✓ |
| so | Sales Order | AFMS-505 | – | – | ✓ | ✓ |
| bayar | Pembayaran | AFMS-517 | – | – | ✓ | ✓ |
| biaya | Biaya | AFMS-602 | – | – | ✓ | ✓ |

Urutan tile mengikuti urutan baris tabel. Menutup sheet: ketuk ✕, ketuk scrim, geser turun, atau tombol kembali sistem.
