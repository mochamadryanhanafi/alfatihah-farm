# 13 · AFMS-003 · 004 · 005 · 006 Beranda

> **Halaman kanvas:** `beranda` · **Artboard:** 13 · **Komponen layar unik:** 4  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/02-beranda-menu.md`](../rinci/02-beranda-menu.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `BerandaManajerScreen` | 3 | farm-manager, management | — |
| `BerandaStaffScreen` | 4 | — | ya |
| `BerandaFinanceScreen` | 3 | — | ya |
| `BerandaSuperAdminScreen` | 3 | — | ya |

## 13.1 `Beranda-Manajer` — Layar pertama (sebelum digulir)

**Android:** `BerandaManajerScreen` · `BerandaManajerViewModel` · `BerandaManajerUiState` · route `beranda_manajer`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, management, auditor}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Beranda-Manajer-Layar` | Layar pertama (sebelum digulir) | peran=farm-manager | labelPeran: Farm Manager |
| `Beranda-Manajer` | Seluruh isi · Farm Manager | — | (sama dengan varian pertama) |
| `Beranda-Manajer-Management` | Seluruh isi · Management | peran=management | labelPeran: Management |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Assalamu'alaikum,
- **▸ Pak Dian**
  - [Tombol] Cari
  - [Tombol] Notifikasi, 3 belum dibaca
  {{labelPeran}}
  Boyolali
- **Perlu Perhatian**
  3
  - [Tombol] 2 tugas terlambat Melewati batas waktu hari ini
  - [Tombol] 3 item stok menipis Di bawah stok minimum
  - [Tombol] Selisih serah terima Kandang 2 Shift pagi · selisih 1 ekor
- **Ringkasan**
  - [Tombol] Ternak Aktif 120 ekor di 3 kandang
  - [Tombol] Sakit 4 ekor dalam perawatan
  - [Tombol] Dikarantina 6 ekor
  - [Tombol] Belum Ditimbang 15 ekor melewati jadwal
  - _Jika:_ `{'value': '{{ adaAksi }}', 'hint-placeholder-val': '{{ true }}'}`
- **Aksi Cepat**
  - [Tombol] Scan QR
  - _Jika:_ `{'value': '{{ bisaTulis }}', 'hint-placeholder-val': '{{ true }}'}`
  - [Tombol] Timbang
  - [Tombol] Kesehatan
  - [Tombol] Mutasi
- **Kandang**
  - [Tombol] Kandang 1 49 / 60 ekor · 82%
  - [Tombol] Kandang 2 46 / 90 ekor · 51%
  - [Tombol] Kandang 3 25 / 84 ekor · 30%
- **Operasional**
  Timbang hari ini
  12 ekor
  Mutasi hari ini
  3 ekor
  Pakan terpakai bulan ini
  1.850 kg
  Siap potong
  8 ekor
  - _Jika:_ `{'value': '{{ lihatKeuangan }}', 'hint-placeholder-val': '{{ false }}'}`
- **Penjualan & Keuangan**
  - [Tombol] Pendapatan Rp 186,5 jt bulan ini
  - [Tombol] Invoice Jatuh Tempo 2 Rp 24,8 jt belum dibayar
- **Tugas Hari Ini**
  2 dari 5 selesai
  Lihat semua
  - [Tombol] Timbang rutin Blok A1 Kandang 1 · Slamet Terlambat
  - [Tombol] Semprot disinfektan Kandang 3 · Wawan Terlambat
  - [Tombol] Bersihkan Kandang 2 Kandang 2 · Agus Proses
  - [Tombol] Pemberian pakan pagi Kandang 1 · Agus Selesai
  - [Tombol] Cek air minum Kandang 3 · Slamet Selesai
- **Serah Terima Terakhir**
  - [Tombol] Kandang 2 · Shift pagi ke siang Hari ini 14.00 · Agus ke Slamet Selisih 1 ekor
- _Area:_ Navigasi utama
  Beranda
  Modul
  - [Tombol] Aksi cepat
  Laporan
  Akun

_File referensi: `prototype-src/Beranda-Manajer.dc.html`_

---

## 13.2 `Beranda-Staff` — Layar pertama (sebelum digulir)

**Android:** `BerandaStaffScreen` · `BerandaStaffViewModel` · `BerandaStaffUiState` · route `beranda_staff`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, tanpa-tugas, belum-terhubung}  
**Bottom Nav:** tampil — tab aktif `beranda`, tombol tengah `aksi`, slot-4 `tugas`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Beranda-Staff-Layar` | Layar pertama (sebelum digulir) | keadaan=normal | judulKandang: Kandang Saya; nTernak: 46; ketTernak: ekor di Kandang 2; nSakit: 2; nKarantina: 1; nBelum: 9 |
| `Beranda-Staff` | Seluruh isi · ABK | — | (sama dengan varian pertama) |
| `Beranda-Staff-Tanpa-Tugas` | Tidak ada tugas hari ini | keadaan=tanpa-tugas | (sama dengan varian pertama) |
| `Beranda-Staff-Belum-Terhubung` | Akun belum dihubungkan ke Data ABK | keadaan=belum-terhubung | judulKandang: Semua Kandang; nTernak: 120; ketTernak: ekor di 3 kandang; nSakit: 4; nKarantina: 6; nBelum: 15 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Assalamu'alaikum,
- **▸ Agus**
  - [Tombol] Scan QR
  - [Tombol] Notifikasi, 1 belum dibaca
  Kandang 2 · Blok A1
  Shift Pagi
  Semua kandang
  - ⚠ _Pesan:_ Akun belum dihubungkan ke Data ABK Anda melihat seluruh kandang. Hubungi Farm Manager untuk mengatur kandang, blok, dan shift Anda.
- **Tugas Hari Ini**
  Lihat semua
  2 dari 5 selesai
  3 tersisa
  - [Tombol] Bersihkan Kandang 2 Tenggat 10.00 Proses
  - [Tombol] Timbang Blok A1 Tenggat 15.00 Belum Dikerjakan
  - [Tombol] Pemberian pakan sore Tenggat 16.00 Belum Dikerjakan
  Tidak ada tugas hari ini
  Tugas baru dari Farm Manager akan muncul di sini.
- **Aksi Cepat**
  - [Tombol] Timbang
  - [Tombol] Kesehatan
  - [Tombol] Pemberian Pakan
  - [Tombol] Mutasi
  - [Tombol] Serah Terima Shift
  - [Tombol] Scan QR
- **{{judulKandang}}**
  - [Tombol] Ternak {{nTernak}} {{ketTernak}}
  - [Tombol] Sakit {{nSakit}} ekor dalam perawatan
  - [Tombol] Dikarantina {{nKarantina}} ekor
  - [Tombol] Belum Ditimbang {{nBelum}} ekor melewati jadwal
  - [Tombol] Stok CF menipis Sisa 300 kg, di bawah stok minimum
- **Serah Terima Terakhir**
  - [Tombol] Kandang 2 · Shift malam ke pagi Hari ini 06.00 · Slamet ke Agus Sesuai, tanpa selisih

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)

_File referensi: `prototype-src/Beranda-Staff.dc.html`_

---

## 13.3 `Beranda-Finance` — Layar pertama · chip periode bisa dicoba (Play)

**Android:** `BerandaFinanceScreen` · `BerandaFinanceViewModel` · `BerandaFinanceUiState` · route `beranda_finance`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, minggu, bulan, tahun}; `keadaan` ∈ {normal, beres}  
**Bottom Nav:** tampil — tab aktif `beranda`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Beranda-Finance-Layar` | Layar pertama · chip periode bisa dicoba (Play) | keadaan=normal | vPendapatan: Rp 136,0 jt; vBiaya: Rp 87,2 jt; vLaba: Rp 48,8 jt; ketLaba: margin 35,9%; ketPeriode: bulan ini; vPiutang: Rp 21,5 jt |
| `Beranda-Finance` | Seluruh isi · Finance | — | (sama dengan varian pertama) |
| `Beranda-Finance-Beres` | Tidak ada yang perlu perhatian | keadaan=beres | vPiutang: Rp 11,7 jt |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Assalamu'alaikum,
- **▸ Bu Sarah**
  - [Tombol] Cari
  - [Tombol] Notifikasi, 2 belum dibaca
  Finance
  Boyolali
  - [Tombol] Hari Ini _(toggle/chip, aksi: pilihHari)_
  - [Tombol] Minggu Ini _(toggle/chip, aksi: pilihMinggu)_
  - [Tombol] Bulan Ini _(toggle/chip, aksi: pilihBulan)_
  - [Tombol] Tahun Ini _(toggle/chip, aksi: pilihTahun)_
  - [Tombol] Pendapatan {{vPendapatan}} {{ketPeriode}}
  - [Tombol] Biaya {{vBiaya}} {{ketPeriode}}
  - [Tombol] Laba {{vLaba}} {{ketLaba}}
  - [Tombol] Piutang Customer {{vPiutang}} posisi hari ini
- **Perlu Perhatian**
  4
  - [Tombol] 2 invoice jatuh tempo Sisa tagihan Rp 9,8 jt
  - [Tombol] 3 pembelian belum dibayar Persediaan · Rp 14,6 jt
  - [Tombol] 1 sales order masih draft Belum diterbitkan
  - [Tombol] Gaji menunggu pembayaran Tim Kandang · periode Oktober 2026
  Tidak ada yang perlu perhatian
  Tagihan dan pembayaran dalam keadaan baik.
- **Aksi Cepat**
  - [Tombol] Sales Order
  - [Tombol] Catat Pembayaran
  - [Tombol] Catat Biaya
  - [Tombol] Customer
- **Invoice Jatuh Tempo**
  Lihat semua
  - [Tombol] INV-2026-10-0019 Rp 5.600.000 Aqiqah Berkah · jatuh tempo 6 Nov 2026 Terlambat 7 hari
  - [Tombol] INV-2026-11-0004 Rp 4.200.000 RM Sate Barokah · jatuh tempo 10 Nov 2026 Terlambat 3 hari
  Tidak ada invoice jatuh tempo
  Semua tagihan masih dalam masa pembayaran.
- **Pembayaran Terakhir**
  Lihat semua
  - [Tombol] Catering Amanah Rp 12.500.000 12 Nov 2026 · Transfer · INV-2026-11-0002
  - [Tombol] RM Sate Barokah Rp 3.000.000 11 Nov 2026 · Tunai · INV-2026-10-0021
  - [Tombol] Warung Bu Tini Rp 1.850.000 9 Nov 2026 · Transfer · INV-2026-11-0001

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`

_File referensi: `prototype-src/Beranda-Finance.dc.html`_

---

## 13.4 `Beranda-Super-Admin` — Layar pertama (sebelum digulir)

**Android:** `BerandaSuperAdminScreen` · `BerandaSuperAdminViewModel` · `BerandaSuperAdminUiState` · route `beranda_super_admin`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, baik}  
**Bottom Nav:** tampil — tab aktif `beranda`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Beranda-Super-Admin-Layar` | Layar pertama (sebelum digulir) | keadaan=normal | labelLonceng: Notifikasi, 6 belum dibaca |
| `Beranda-Super-Admin` | Seluruh isi · Super Admin | — | (sama dengan varian pertama) |
| `Beranda-Super-Admin-Baik` | Semua berjalan baik | keadaan=baik | labelLonceng: Notifikasi |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Assalamu'alaikum,
- **▸ Pak Ahmad**
  - [Tombol] Cari
  - [Tombol] {{labelLonceng}}
  Super Admin
  Boyolali
- **Perlu Perhatian**
  6
  Lihat semua
  - [Tombol] 2 invoice jatuh tempo Sisa tagihan Rp 9,8 jt
  - [Tombol] 2 tugas terlambat Melewati batas waktu hari ini
  - [Tombol] 3 item stok di bawah minimum Perlu pembelian ulang
  - [Tombol] 3 hal lain: belum ditimbang, kandang hampir penuh, persetujuan
  Semua berjalan baik
  Tidak ada yang perlu ditindaklanjuti saat ini.
- **Ringkasan**
  - [Tombol] Ternak Aktif 120 ekor di 3 kandang
  - [Tombol] Sakit & Dikarantina 10 4 sakit · 6 dikarantina
  - [Tombol] Pendapatan Rp 136,0 jt bulan ini
  - [Tombol] Piutang Customer Rp 21,5 jt posisi hari ini
- **Aksi Cepat**
  - [Tombol] Scan QR
  - [Tombol] Sales Order
  - [Tombol] Pembelian
  - [Tombol] Tugas
- **Operasional**
  Kandang & blok
  3 kandang · 12 blok
  Timbang hari ini
  12 ekor
  Mutasi hari ini
  3 ekor
  Ternak disembelih bulan ini
  14 ekor
  Stok cold storage
  486 kg
- **Keuangan Bulan Ini**
  Biaya
  Rp 87,2 jt
  Laba
  Rp 48,8 jt
- **Modul**
  Semua modul
  - [Tombol] Ternak
  - [Tombol] Penjualan
  - [Tombol] Stok & Persediaan
  - [Tombol] Tim Kandang

### Aturan & pesan (terdeteksi dari prototipe)

- Notifikasi, 6 belum dibaca

_File referensi: `prototype-src/Beranda-Super-Admin.dc.html`_

---
