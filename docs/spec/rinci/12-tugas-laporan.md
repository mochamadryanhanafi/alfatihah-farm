# 12 · Tugas & Laporan

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`06-tugas`](../screens/06-tugas.md) · [`38-laporan`](../screens/38-laporan.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-704** Tugas · **AFMS-705** Detail Tugas (+ sheet Tandai Selesai, Verifikasi, Tolak) · **AFMS-801** Pusat Laporan · **AFMS-802** Tampilan Laporan (+ sheet Saring & Bagikan).

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama.

---

## AFMS-704 · Tugas

- Artboard: `Tugas-Layar` (ABK, layar pertama), `Tugas` (ABK · Tugas Saya · seluruh isi), `Tugas-Manajer` (Farm Manager · Semua), varian chip `Selesai` (Farm Manager; state `status=selesai` — artboard bernama `Tugas-Selesai` di kanvas terbaru adalah draf lain yang **tidak dipakai**, lihat `../screens/06-tugas.md` §6.4).
- Props: `peran` = `abk|farm-manager|super-admin`; `tab` = `auto|saya|semua`; `status` = `terbuka|terlambat|selesai|semua`.
- Untuk **ABK** layar ini adalah tab utama bottom nav (`Tugas` aktif, slot ke-4 = Tugas) → **tanpa tombol kembali**, judul bergeser 10 dp. Untuk peran lain: tombol kembali tampil, bottom nav `Modul` aktif, slot ke-4 = Laporan.

Kepala (putih): judul `Tugas` + tombol ikon saring (label `Filter tanggal, kategori, dan kandang`); **tab garis-bawah** 2 butir sama lebar (h44, garis 3px `#B84A62`, teks aktif `#99394E` 600): `Tugas Saya (5)` · `Semua`. Default: ABK → Tugas Saya; lainnya → Semua.

Susunan (padding `12 16 120`):

1. Chip status: **`Masih terbuka`** (default) · `Terlambat` · `Selesai` · `Semua status`.
   - *Masih terbuka* = Terlambat + Ditolak / Perlu Perbaikan + Proses + Belum Dikerjakan. *Selesai* = Selesai + Diverifikasi.
2. **Strip 4 kolom**: `Total` 86 · `Selesai` 61 (hijau) · `Terlambat` 7 (merah) · `Belum selesai` 18. Catatan 12/16: `Angka ringkasan untuk bulan ini, seluruh tim.` (tidak mengikuti tab/chip).
3. **Kartu tugas** (jarak 8; ketuk → AFMS-705):
   - Baris 1: judul 16/22 SemiBold (boleh 2 baris) + lencana status.
   - Baris 2 (13/18): `Kebersihan · Kandang 2` (kategori · lokasi).
   - Baris 3 (13/18 abu): kiri tanggal `13 Nov 2026` · kanan `PIC Agus`.
   - Tugas **Terlambat**: garis kartu `#FECACA`.
4. Kaki: `Menampilkan 5 tugas`.
5. **Kosong** (ikon papan klip centang): `Tidak ada tugas di sini` / `Semua tugas pada tampilan ini sudah beres, atau belum ada yang dibuat.`
6. FAB `Buat Tugas` → **AFMS-706** form Buat/Ubah Tugas (`TugasFormScreen`; rincian di `13-tim-kandang.md` §AFMS-706, varian di `../screens/06-tugas.md` §6.1). Pada artboard FAB tampil untuk semua peran, tetapi catatan kanvas menyebut tab Semua & pembuatan tugas untuk peran pengelola → tampilkan FAB hanya bila `can("task.manage")` **dan** server mengizinkan membuat tugas; konfirmasi ke produk apakah ABK boleh membuat tugas (`../README.md` §Pertanyaan terbuka).

| Status tugas | Latar | Teks |
|---|---|---|
| Belum Dikerjakan | `#FFFBEB` | `#B45309` |
| Proses | `#FFFBEB` | `#B45309` |
| Terlambat | `#FEF2F2` | `#B91C1C` |
| Ditolak / Perlu Perbaikan | `#FEF2F2` | `#B91C1C` |
| Selesai | `#ECFDF5` | `#047857` |
| Diverifikasi | `#F0F9FF` | `#0369A1` |
| Dibatalkan | `#F3F4F6` | `#374151` |

Kategori pada contoh: `Kebersihan` · `Pakan & Minum` · `Penimbangan` · `Kesehatan` · `Stok & Opname`.

---

## AFMS-705 · Detail Tugas

- Artboard: `Detail-Tugas` (Belum dikerjakan), `Detail-Tugas-Penuh` (Proses), `Detail-Tugas-Sheet-Selesai`, `Detail-Tugas-Verifikasi` (Farm Manager · menunggu verifikasi), `Detail-Tugas-Tolak` (sheet Tolak), `Detail-Tugas-Diverifikasi`, `Detail-Tugas-Ditolak`.
- Props: `keadaan` = `belum|proses|selesai|diverifikasi|ditolak`; `peran`; `lapisan` = `none|selesai|verifikasi|tolak|tolak-salah`.
- App bar dua baris: `Detail Tugas` / `TUGAS-2026-11-0041`; kanan tombol ikon ⋮ (label `Tindakan lain: ubah, batalkan, buka lagi`) — isi menu tidak digambar di prototipe → **desain pelengkap `15-desain-pelengkap.md` §P-04** (sheet `Tindakan Lain`: Ubah Tugas, Buka Lagi, Batalkan Tugas).

Susunan (padding `12 16 24`, gap 12):

1. **Banner ditolak** (merah, `role=alert`): `**Perlu perbaikan:** Lorong belakang masih kotor, tolong ulangi dan foto ulang. — Dian Prasetyo, 13 Nov 2026 11.40`.
2. **Kartu utama** (padding 14, gap 8): label kategori 12/16 **Bold UPPERCASE ls .06em `#99394E`** (`KEBERSIHAN`) + lencana status; judul **20/26 Bold**; deskripsi 14/20 abu; `13 Nov 2026 · Kandang 2 · semua blok` (13/18).
3. Seksi **`PETUGAS`**: baris min 56 — nama 15/20 SemiBold + shift (`Shift Pagi`); kanan pil h22: **`PIC Utama`** (`#F9E5EA`/`#99394E`) atau `Pendamping` (netral).
4. Kartu kunci-nilai: `Master tugas` · `Dibuat oleh` · `Waktu mulai` · `Waktu selesai` · `Verifikasi` (`Dian Prasetyo · 13 Nov 2026 11.40`). Belum ada → `-`.
5. Seksi **`FOTO BUKTI`** (hanya setelah ditandai selesai): gambar tinggi 168 r14 (ketuk → penampil gambar). Placeholder bila tanpa foto: `Foto bukti dari petugas`.
6. Seksi **`RIWAYAT STATUS`**: baris min 56 — titik 8 (abu `#D1D5DB`; hijau untuk selesai/verifikasi; merah untuk ditolak) + judul 15/20 SemiBold + `13 Nov 2026 07.15 · Agus`. Urutan: `Tugas dibuat` → `Mulai dikerjakan` → `Ditandai selesai` → `Diverifikasi` / `Ditolak — perlu perbaikan`.
7. **Bilah bawah**:
   | Keadaan | Siapa | Tombol |
   |---|---|---|
   | Belum Dikerjakan / Ditolak | petugas (semua peran bisa) | `Mulai Kerjakan` (garis-tepi primer) + `Selesai` (primer) |
   | Proses | petugas | `Selesai` (primer penuh) |
   | Selesai | **bukan ABK** (Farm Manager / Super Admin) | `Tolak` (garis-tepi merah `#B91C1C`) + `Verifikasi` (primer, 1,4) |
   | Selesai (ABK) · Diverifikasi | — | tanpa bilah |

### Sheet · Tandai Selesai

- `Foto bukti (opsional)` — tombol putus-putus h72 r12 (garis `1px dashed #8A92A0`) dengan ikon kamera + `Ambil foto` (buka kamera).
- `Catatan (opsional)` — textarea 2 baris (h68).
- Catatan: `Waktu selesai dicatat otomatis.`
- Tombol primer `Selesai`.

### Sheet · Verifikasi Tugas / Tolak — Perlu Perbaikan

| | Verifikasi | Tolak |
|---|---|---|
| Judul | `Verifikasi Tugas` | `Tolak — Perlu Perbaikan` |
| Isi | `Tugas TUGAS-2026-11-0041 dinyatakan selesai dengan benar.` | `Tugas kembali terbuka dan harus diselesaikan ulang oleh petugas.` |
| Field (textarea 3 baris, h88) | `Catatan verifikasi (opsional)` | `Catatan perbaikan` — **wajib** → `Catatan perbaikan wajib diisi.` |
| Tombol | `Batal` · `Verifikasi` (primer) | `Batal` · `Tolak` (merah `#B91C1C`) |

Alur status: `Belum Dikerjakan → Proses → Selesai → Diverifikasi`; `Selesai → Ditolak / Perlu Perbaikan → (Mulai Kerjakan / Selesai lagi)`. Tugas lewat tenggat tampil `Terlambat` (ditentukan server).

---

## AFMS-801 · Pusat Laporan

- Artboard: `Laporan-Layar`, `Laporan` (daftar utuh · Farm Manager · 43 laporan, tanpa Audit Trail), `Laporan-Kelompok` (Finance · Penjualan & Keuangan), `Laporan-Manajemen` (CEO · kelompok Kontrol, ada Audit Trail), `Laporan-Cari` (hasil cari "piutang"), `Laporan-Nihil`.
- Props: `kelompok` = `semua|ternak|operasional|potong|jual|mitra|kontrol`; `contoh` = `none|piutang|kosong`; `peran` = `farm-manager|finance|management|super-admin`.
- Tab utama bottom nav (`Laporan` aktif) → **tanpa tombol kembali**. Kepala putih (padding `48 16 12`): judul **`Laporan` 22/28 Bold**; kolom cari h44 `Cari laporan, mis. piutang, bobot, mitra`.
- ABK dan Tim Cold Storage tidak punya tab Laporan (lihat `02-beranda-menu.md` §BottomNav).

Susunan (padding `12 16 24`, gap 12). Butir 1–2 disembunyikan saat kolom cari terisi:

1. **Kartu periode**: baris `Periode aktif` + label kanan Bold (`1–13 Nov 2026`); chip: `Hari Ini` · `Minggu Ini` · **`Bulan Ini`** (default) · `Tahun Ini` · `Pilih Tanggal`; catatan 12/16 `Berlaku untuk laporan yang Anda buka berikutnya.` Label periode: Hari Ini `13 Nov 2026` · Minggu Ini `9–13 Nov 2026` · Bulan Ini `1–13 Nov 2026` · Tahun Ini `1 Jan–13 Nov 2026`.
2. Seksi **`TERAKHIR DIBUKA`**: baris menggulir tombol h44 r12 (garis `#E5E7EB`, teks `#99394E` 14/20 SemiBold) — mis. `Laporan Populasi Ternak` · `Laporan Umur Piutang` · `Laporan Laba Rugi`. Simpan lokal per pengguna (maks. beberapa butir terakhir).
3. Chip kelompok (menggulir): **`Semua`** · `Ternak` · `Operasional` · `Pemotongan & Gudang` · `Penjualan & Keuangan` · `Mitra` · `Kontrol`.
4. Per kelompok: header seksi + kanan `11 laporan`; kartu daftar — baris min 64: judul 15/20 SemiBold + keterangan 13/18 + chevron → AFMS-802 dengan periode aktif.
5. Kaki: `43 laporan tersedia untuk Anda` (tanpa saringan) / `2 laporan cocok`.
6. **Kosong** (ikon grafik batang): `Tidak ada laporan yang cocok` / `Coba kata lain, misalnya piutang, bobot, atau mitra.`

Pencarian mencocokkan judul, keterangan, dan nama kelompok.

### Katalog laporan (judul — keterangan persis)

**Ternak (11)**
- `Laporan Populasi Ternak` — Posisi stok per kandang: awal, masuk, mutasi, keluar, akhir.
- `Laporan Populasi per Blok` — Posisi stok per blok dari catatan mutasi.
- `Laporan Ternak Masuk` — Ternak masuk beserta asal, supplier, dan bobot awal.
- `Laporan Ternak Keluar` — Terjual, dipotong, dan mati beserta bobot terakhir.
- `Laporan Kematian Ternak` — Kematian per kandang, penyebab, dan estimasi kerugian.
- `Laporan Bobot & Pertumbuhan` — Bobot awal dan akhir periode, kenaikan, dan ADG per ternak.
- `Laporan Log Penimbangan` — Semua catatan timbang: bobot, selisih, ADG, dan sesi.
- `Perbandingan Sesi Timbang` — Bobot tiga sesi timbang terakhir per ternak.
- `Laporan Kesehatan Ternak` — Catatan kesehatan: penyakit, tindakan, obat, petugas.
- `Laporan Treatment` — Sesi treatment: suntik, obat, vitamin, cukur, potong kuku.
- `Laporan Karantina` — Episode karantina: asal, tanggal mulai dan selesai.

**Operasional (12)**
- `Laporan Kandang` — Kapasitas, populasi, utilisasi, sakit, karantina, kematian.
- `Laporan Mutasi Kandang` — Mutasi antar kandang: asal, tujuan, jumlah, dan status.
- `Laporan Serah Terima Shift` — Jumlah sistem dibanding hitung fisik dan selisihnya.
- `Laporan Pakan` — Pembelian dan pemakaian pakan per item dan kandang.
- `Laporan Performa Tim Kandang` — Tugas, ketepatan waktu, dan aktivitas per ABK.
- `Laporan Gaji Tim Kandang` — Slip gaji: pokok, insentif, lembur, potongan, total.
- `Laporan Kartu Stok Pakan` — Stok awal, masuk, terpakai, dan sisa per item per hari.
- `Laporan Pembelian Pakan` — Pembelian pakan dan obat: jumlah, harga, supplier.
- `Laporan Pemberian Pakan` — Pemakaian pakan harian per kandang dan waktu pemberian.
- `Rekap Pemberian Pakan per Hari` — Total tiap jenis pakan per hari beserta nilainya.
- `Rekap Pemberian Pakan per Bulan` — Total tiap jenis pakan per bulan beserta nilainya.
- `Laporan Biaya Pakan per Batch` — Nilai pakan per batch: per ekor dan per kg pertambahan bobot.

**Pemotongan & Gudang (7)**
- `Laporan Pemotongan` — Batch potong: rencana, dipotong, bobot hidup, total karkas.
- `Laporan Yield Pemotongan` — Bobot hidup, karkas, kepala, kaki, jeroan, dan yield.
- `Laporan Karkas` — Karkas pada periode: ternak asal, bobot, dan status.
- `Laporan Stok Cold Storage` — Stok produk yang masih ada: lokasi, bobot, kedaluwarsa.
- `Laporan Mutasi Stok Gudang` — Penerimaan, pengiriman, penyesuaian, dan opname stok.
- `Laporan Expired & Hampir Expired` — Stok yang sudah atau segera kedaluwarsa.
- `Laporan Pengiriman` — Jumlah dan bobot dikirim dibanding diterima customer.

**Penjualan & Keuangan (10)**
- `Laporan Penjualan` — Rincian item invoice terbit: customer, produk, bobot, nilai.
- `Laporan Batch Penjualan` — Sales order yang di-submit per batch penjualan.
- `Laporan Jasa Aqiqah & Pupuk` — Transaksi jasa potong aqiqah dan penjualan pupuk.
- `Laporan Invoice` — Invoice: jatuh tempo, total, terbayar, sisa, dan status.
- `Laporan Pembayaran` — Pembayaran customer: metode, invoice, dan nominal.
- `Laporan Umur Piutang` — Piutang belum lunas menurut umur: 1–30, 31–60, 61–90 hari.
- `Laporan Biaya` — Biaya per kategori, kelompok, dan alokasi.
- `Laporan Pendapatan` — Pendapatan per kategori, customer, dan invoice sumber.
- `Laporan Laba Rugi` — Pendapatan per kategori dikurangi biaya per kelompok.
- `Laporan Laba Rugi — Riwayat Batch` — Laba dan margin per batch lama.

**Mitra (2)**
- `Laporan Mitra` — Jumlah ternak, bobot stok, dan biaya per mitra.
- `Laporan Settlement Mitra` — Angka sistem, klaim mitra, selisih, dan nominal disepakati.

**Kontrol (1–2)**
- `Laporan Selisih (Variance)` — Selisih angka sistem dan hasil fisik beserta penyelesaiannya.
- `Laporan Audit Trail` — Jejak audit: user, aksi, modul, dan alasan. **Hanya `management` dan `super-admin`.**

Total 43 laporan (44 dengan Audit Trail). Daftar yang benar-benar tampil per peran ditentukan izin dari server — sembunyikan laporan yang tidak diizinkan, jangan tampilkan lalu menolak.

---

## AFMS-802 · Tampilan Laporan (penampil tabel generik)

- Artboard: `Tampilan-Laporan-Layar`, `Tampilan-Laporan` (Laporan Invoice · utuh), `Tampilan-Laporan-Tersaring` (Status Belum Lunas), `Tampilan-Laporan-Saring`, `Tampilan-Laporan-Bagikan`, `Tampilan-Laporan-Kosong`, `Tampilan-Laporan-Terpotong` (> 500 baris, Laporan Log Penimbangan), `Tampilan-Laporan-Lanskap`.
- Props: `laporan` = `invoice|timbang`; `periode` = `hari|minggu|bulan`; `status` = `none|all|draft|issued|partial|paid|overdue|cancelled`; `lapisan` = `none|saring|bagikan`; `ekspor` = `ya|tidak`; `arah` = `tegak|lanskap`.
- **Satu layar untuk semua laporan**: judul, kartu KPI, kolom, baris, baris total, dan pilihan saring semuanya didorong oleh definisi laporan dari server. Bangun sebagai komponen generik (`ReportViewerScreen(reportId)`), bukan 44 layar.

**Kepala** (putih; tegak padding atas 48, lanskap 8): kembali (ikon chevron kiri, bulat 44) · judul 20/26 **Bold** (elipsis) + sub `Periode 1–13 Nov 2026` · tombol ikon **Bagikan** (hanya lanskap) · tombol ikon **corong saring** (label `Saring laporan`; bila ada saringan aktif: titik 10 `#B84A62` bergaris putih di pojok + label `Saring laporan, satu saringan aktif`). Di bawahnya chip periode: `Hari Ini` · `Minggu Ini` · **`Bulan Ini`** · `Tahun Ini` · `Semua` · `Pilih Tanggal`.

Susunan (padding `12 16 24`, gap 12):

1. **Chip saringan aktif** (bila ada): pil h36 garis `#B84A62` latar `#FDF5F7` teks `#99394E` — `Status: Belum Lunas` + ikon ✕ (ketuk = hapus saringan).
2. **Kartu KPI** (padding 14; grid **2 kolom** tegak, **N kolom** lanskap; gap 12): label 11/16 · nilai 15/22 Bold · sub 11/16 opsional. Contoh Laporan Invoice: `Jumlah Invoice` · `Total Tagihan` · `Terbayar` · `Sisa Piutang` · `Jatuh Tempo` (merah bila > 0, sub `1 invoice`). Contoh Log Penimbangan: `Jumlah Penimbangan` 1.284 · `Rata-rata Bobot` 36,8 kg · `Total Selisih` 3.412,6 kg · `Tidak Wajar` 23 (sub `perlu verifikasi`).
3. **Banner terpotong** (kuning r12; bila baris > 500): `Menampilkan 500 baris pertama dari 1.284 baris. Baris total mencakup seluruh data. Bagikan sebagai Excel atau CSV untuk data lengkap.`
4. **Tabel** (kartu r14, gulir horizontal):
   - **Kolom pertama lengket** (sticky kiri; garis kanan `#D1D5DB` di kepala / `#E5E7EB` di baris; teks 13/18 SemiBold).
   - Baris kepala: latar `#F3F4F6`, teks 12/18 SemiBold `#374151`, padding `11 10`.
   - Baris data: padding `13 10`, teks 13/18, `tabular-nums`, satu baris (elipsis); angka rata kanan; garis bawah `#EEF0F3`.
   - **Baris `Total`**: latar `#F9FAFB`, garis atas `#D1D5DB`, teks Bold; sel non-numerik kosong.
   - Lebar kolom tetap per definisi (contoh Invoice: `No. Invoice` 142 · `Tanggal` 100 · `Jatuh Tempo` 100 · `Customer` 172 · `PO Customer` 112 · `Subtotal` 118 · `Diskon` 84 · `Pajak` 84 · `Total` 118 · `Terbayar` 118 · `Sisa` 118 · `Status` 136).
   - Pewarnaan sel: jatuh tempo lewat → merah SemiBold; sisa 0 → abu; kolom `Status` SemiBold berwarna (di laporan ini: Draft `#374151` · Belum Lunas `#0369A1` · Dibayar Sebagian `#B45309` · Lunas `#047857` · Jatuh Tempo `#B91C1C` · Dibatalkan `#6B7280`); selisih/ADG negatif → merah SemiBold. Angka negatif memakai tanda minus tipografis `−`.
   - Kolom Log Penimbangan (16): `Tanggal` · `Eartag` · `Animal ID` · `Kandang` · `Blok` · `Bobot (kg)` · `Bobot Sebelumnya (kg)` · `Tanggal Sebelumnya` · `Selisih (kg)` · `ADG (kg/hari)` · `Sesi Timbang` · `Operator` · `Catatan` · `Tipe` · `Tidak Wajar` · `Alat`.
5. Kaki: `11 baris data` (atau `500 dari 1.284 baris ditampilkan`); tegak saja: `Geser tabel ke samping untuk kolom lain. Putar layar untuk tampilan lebih lebar.`
6. **Kosong** (ikon tabel): `Tidak ada data pada periode atau saringan ini` / `Pilih periode lain atau ubah saringan.`
7. **Bilah bawah** (tegak, bila laporan boleh diekspor): tombol primer h48 16/22 dengan ikon bagikan — `Bagikan`. Pada lanskap bilah hilang, diganti ikon di kepala. `ekspor=tidak` → tanpa keduanya.

**Lanskap** (`Tampilan-Laporan-Lanskap`, 844×390): layar ini **mendukung rotasi** (satu-satunya yang wajib); KPI menjadi satu baris, tabel memakai lebar penuh.

### Sheet · Saring Laporan

- 2 kolom tanggal: `Tanggal Mulai` · `Tanggal Akhir` (format `01/11/2026`).
- Pemilih sesuai laporan — Invoice: `Customer` (`Semua`); Log Penimbangan: `Kandang` · `Blok` · `Sesi Timbang` · `Tipe` · `Tidak Wajar` (masing-masing `Semua`).
- (Invoice) `Status` — chip membungkus: `Semua` · `Semua (termasuk draft & batal)` · `Draft` · `Belum Lunas` · `Dibayar Sebagian` · `Lunas` · `Jatuh Tempo` · `Dibatalkan`; bantuan `Bawaan: hanya invoice terbit. Draft dan batal muncul lewat pilihan status.`
- Tombol: `Reset Filter` (garis-tepi) · `Tampilkan` (primer).

### Sheet · Bagikan Laporan

- Sub: `Laporan Invoice · 1–13 Nov 2026 · 11 baris`.
- 3 baris (min 64) dengan lencana format 44×32 r8 + nama + keterangan + chevron:
  | Lencana | Nama | Keterangan |
  |---|---|---|
  | `PDF` (`#FEF2F2`/`#B91C1C`) | PDF | `Siap dibaca dan dicetak. Maksimal 3.000 baris.` (batas per laporan; Log Penimbangan `400`) |
  | `XLSX` (`#ECFDF5`/`#047857`) | Excel | `Seluruh baris, bisa diolah lagi.` |
  | `CSV` (`#F3F4F6`/`#374151`) | CSV | `Seluruh baris, teks polos.` |
- Memilih → unduh berkas dari server lalu buka *share sheet* Android (`ACTION_SEND` + `FileProvider`). Berkas dibuat server; aplikasi tidak merender PDF/Excel sendiri.

Catatan data: `Laporan Laba Rugi`, `Laporan Biaya`, `Laporan Pendapatan`, piutang, dan gaji memuat rupiah — tidak pernah tersedia untuk ABK.
