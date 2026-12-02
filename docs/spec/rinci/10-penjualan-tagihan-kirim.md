# 10 · Penjualan — Invoice, Kwitansi, Surat Jalan, Pembayaran, Pengiriman

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`32-invoice`](../screens/32-invoice.md) · [`33-kwitansi`](../screens/33-kwitansi.md) · [`34-surat-jalan`](../screens/34-surat-jalan.md) · [`35-pembayaran`](../screens/35-pembayaran.md) · [`36-pengiriman`](../screens/36-pengiriman.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-509** Invoice · **AFMS-510** Detail Invoice · **AFMS-511** Kwitansi · **AFMS-512** Detail Kwitansi · **AFMS-513** Surat Jalan · **AFMS-514** Buat Surat Jalan · **AFMS-515** Detail Surat Jalan · **AFMS-516** Pembayaran · **AFMS-517** Catat Pembayaran · **AFMS-518** Detail Pembayaran · **AFMS-519** Pengiriman · **AFMS-520** Detail Pengiriman.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama. Hulu alur: `09-penjualan-order.md`.

## Aturan umum modul

- Invoice, Nota Timbang, dan Kwitansi **dibuat otomatis oleh server** saat Sales Order di-submit — tidak ada tombol "buat invoice" di aplikasi.
- Kwitansi berubah menjadi **Lunas** otomatis setelah invoice dibayar penuh.
- Ubah / revisi / void dokumen dilakukan **lewat web**; aplikasi hanya menampilkan catatan itu.
- `management` (CEO): lihat saja — tombol `Catat Pembayaran` dan aksi tulis lain disembunyikan.
- Semua PDF dibuat server dan dibuka di AFMS-015 Penampil Dokumen (`01-umum-auth.md`).

| Status invoice | Latar | Teks |
|---|---|---|
| Belum Lunas | `#FFFBEB` | `#B45309` |
| Dibayar Sebagian | `#F0F9FF` | `#0369A1` |
| Jatuh Tempo | `#FEF2F2` | `#B91C1C` |
| Lunas | `#ECFDF5` | `#047857` |
| Dibatalkan | `#F3F4F6` | `#374151` |

| Status kwitansi | Latar | Teks |
|---|---|---|
| Belum Lunas | `#FFFBEB` | `#B45309` |
| DP | `#F0F9FF` | `#0369A1` |
| Lunas | `#ECFDF5` | `#047857` |
| Dibatalkan | `#F3F4F6` | `#374151` |

Chip periode yang dipakai semua daftar di modul ini: **`Semua`** · `Bulan Ini` · `Bulan Lalu` · `Tahun Ini` · `Pilih Tanggal` (yang terakhir membuka pemilih rentang tanggal).

---

## AFMS-509 · Invoice (daftar)

- Artboard: `Invoice`, `Invoice-Layar`, `Invoice-Kosong`, `Invoice-Jatuh-Tempo`.
- Props: `periode` (`semua|bulan`), `status` (`semua|belum|sebagian|telat|lunas|batal`), `keadaan=kosong`.
- Kepala: kembali + `Invoice` + tombol ikon saring (label `Saring customer`); chip periode. Bottom nav tampil. **Tanpa FAB.**

1. **Grid 2×2** kartu angka (label 13/18, nilai 18/28 Bold):
   | Kartu | Contoh (semua) | Bulan ini |
   |---|---|---|
   | `Jumlah invoice` (20/28 Bold) | 42 | 11 |
   | `Total tagihan` (`#99394E`) | Rp 312.400.000 | Rp 64.750.000 |
   | `Terbayar` (`#047857`) | Rp 290.900.000 | Rp 48.850.000 |
   | `Sisa piutang` — kartu kuning (`#FFFBEB`/garis `#FDE68A`, nilai `#B45309`), sub 11/14 `Ketuk: lihat yang jatuh tempo` → mengaktifkan chip `Jatuh Tempo` | Rp 21.500.000 | Rp 15.900.000 |
   Dengan saringan status/kata cari → dihitung dari hasil.
2. Kolom cari: `Cari nomor, customer, atau PO…`.
3. Chip status: **`Semua`** · `Belum Lunas` · `Dibayar Sebagian` · `Jatuh Tempo` · `Lunas` · `Dibatalkan`.
4. **Kartu invoice** (→ AFMS-510): kode `INV-2026-11-0009` 16/22 Bold `#99394E` + lencana; customer 15/20 SemiBold; `12 Nov 2026 · jatuh tempo 19 Nov 2026` (tanggal tempo SemiBold `#B91C1C` bila telat); kiri `Total Rp 3.200.000` · kanan 15/22 Bold: `Sisa Rp 5.600.000` (merah bila telat) / `Lunas` (abu) / `Dibatalkan` (abu).
5. Kaki: `Menampilkan 10 dari 42 invoice` / `2 invoice sesuai saringan`.
6. **Kosong** (ikon dokumen): `Belum ada invoice` / `Invoice dibuat otomatis saat Sales Order di-submit.` · saringan: `Tidak ada invoice yang cocok` / `Ubah kata pencarian, status, atau periode.`

---

## AFMS-510 · Detail Invoice

- Artboard: `Detail-Invoice`, `Detail-Invoice-Lunas`, `Detail-Invoice-Penuh`, `Detail-Invoice-Dibatalkan`, `Detail-Invoice-Management`, `Detail-Invoice-Belum-Bayar`.
- Props: `keadaan` (`jatuh-tempo|lunas|belum-bayar|dibatalkan`), `peran` (`finance|management|super-admin`).
- App bar dua baris: `Detail Invoice` / `INV-2026-10-0019`.

1. **Kartu utama** (padding 14): customer 17/24 Bold `#99394E` + chevron (→ 502) + lencana; label `Sisa tagihan`; nilai **30/38 Bold** (merah `#B91C1C` bila jatuh tempo); progress bar tinggi 8 hijau `#047857` (lebar = terbayar ÷ total); `Terbayar **Rp 3.000.000** dari Rp 8.600.000`.
2. **Banner jatuh tempo** (merah, `role=alert`): `Invoice melewati jatuh tempo (6 Nov 2026), terlambat **7 hari**. Sisa tagihan Rp 5.600.000.`
3. **Banner batal** (merah): `**Dibatalkan** oleh Sarah Wulandari pada 12 Nov 2026 16.40. Alasan: salah input jumlah.`
4. **Strip 3 kolom**: `Tanggal` · `Jatuh tempo` (merah bila telat) · `Termin` (`14 hari`).
5. Seksi **`ITEM`** (kanan `4 baris`): baris min 60 — `Jantan Muda · DMB-0061` / `42,0 kg × Rp 50.000/kg` + jumlah. Rekap: `Subtotal produk` · baris biaya (mis. `Ongkir (antar ke lokasi)`) · **`Grand total`** (17 px Bold `#99394E`, garis atas) · `Terbayar` (hijau) · **`Sisa`** (Bold). Baris terakhir miring: `Terbilang: delapan juta enam ratus ribu rupiah` (teks terbilang dari server).
6. Seksi **`RIWAYAT PEMBAYARAN`**: baris min 76 → AFMS-518 — `BAYAR-2026-10-0031` / `23 Okt 2026 · Transfer Bank · ref. TRF-231026` / `Kwitansi KW-2026-10-0019`; kanan nominal hijau Bold + chevron. Kosong: `Belum ada pembayaran.`
7. Seksi **`INFORMASI`**: `Tanggal kirim` · `Alamat` · `Jenis penjualan` · `No. SO` (tautan → 506) · `No. Nota` (tautan → 508) · `Diterbitkan` (`23 Okt 2026 10.15`) · `Dibuat oleh`.
8. Seksi **`DOKUMEN TERKAIT`**: baris min 56 — label jenis 12/16 + kode 15/20 SemiBold + pil status + chevron: `Kwitansi` (→ 512) · `Surat Jalan` (→ 515) · `Pengiriman` (→ 520). Bila invoice batal semua pil menjadi `Dibatalkan` (netral).
9. Catatan: `Kwitansi dibuat otomatis dari sales order dan menjadi Lunas setelah invoice dibayar penuh. Ubah, revisi, dan void invoice dilakukan lewat web.`
10. **Bilah bawah**: `Lihat PDF` (1, garis-tepi primer) → AFMS-015 · `Catat Pembayaran` (1,5, primer; hanya `finance`/`super-admin` dan status Belum Lunas / Dibayar Sebagian / Jatuh Tempo) → AFMS-517 dengan invoice terisi.

---

## AFMS-511 · Kwitansi (daftar)

- Artboard: `Kwitansi`, `Kwitansi-Layar`, `Kwitansi-Kosong`.
- Props: `periode`, `status` (`semua|belum|dp|lunas|batal`), `keadaan=kosong`.
- Kepala: kembali + `Kwitansi`; chip periode. Bottom nav tampil. Tanpa FAB, tanpa tombol saring.

1. **Strip 3 kolom** (lebar 0,7 : 1,15 : 1,15): `Kwitansi` 42 · `Total nominal` `Rp 312.400.000` (`#99394E`) · `Lunas` `Rp 276.850.000` (hijau).
2. Kolom cari: `Cari nomor, nama, atau invoice…`.
3. Chip status: **`Semua`** · `Belum Lunas` · `DP` · `Lunas` · `Dibatalkan`.
4. **Kartu kwitansi** (→ AFMS-512): kode `KW-2026-11-0009` + lencana; nama pembayar 15/20 SemiBold; `12 Nov 2026 · INV-2026-11-0009`; kiri `dicetak 1×` (abu) · kanan nominal 15/22 Bold. **Dibatalkan**: latar kartu `#F9FAFB`, nominal abu + **dicoret**.
5. Kaki: `Menampilkan 9 dari 42 kwitansi` / `… kwitansi sesuai saringan`.
6. **Kosong** (ikon struk): `Belum ada kwitansi` / `Kwitansi mengikuti sales order dan pembayaran, dan dibuat otomatis saat sales order di-submit.` · saringan: `Tidak ada kwitansi yang cocok` / `Ubah kata pencarian, status, atau periode.`

---

## AFMS-512 · Detail Kwitansi

- Artboard: `Detail-Kwitansi`, `Detail-Kwitansi-Void`, `Detail-Kwitansi-Belum`, `Detail-Kwitansi-Lunas`, `Detail-Kwitansi-Penuh`.
- Props: `keadaan` (`dp|lunas|belum|void`), `peran`.
- App bar dua baris: `Detail Kwitansi` / `KW-2026-10-0019`.

1. **Banner belum lunas** (kuning; tampil bila masih ada sisa): `**DP.** Sudah dibayar Rp 3.000.000, sisa Rp 5.600.000. Kwitansi menjadi Lunas otomatis setelah invoice dibayar penuh.` (kata tebal = nama status).
2. **Banner batal** (merah): `**Dibatalkan.** Kwitansi tidak berlaku.`
3. **Kartu utama**: label `Telah diterima dari` + lencana status; nama 17/24 Bold; label `Nominal kwitansi`; nilai 30/38 Bold `#99394E` (batal: abu + dicoret); miring `Terbilang: …`; garis; `Untuk pembayaran: Pembayaran Invoice INV-2026-10-0019 (Jantan Muda)`.
4. **Strip 3 kolom** (1,2 : 1,2 : 0,6): `Sudah dibayar` (hijau) · `Sisa` (`#B45309` bila > 0) · `Dicetak` `1×`.
5. Seksi **`PEMBAYARAN`**: baris → AFMS-518 — kode `BAYAR-…` (`#99394E`) / `23 Okt 2026 · Transfer Bank` + nominal hijau. Kosong: `Belum ada pembayaran.`
6. Seksi **`REFERENSI`**: `Tanggal` · `No. invoice` (tautan + pil status invoice) · `No. SO` (tautan) · `Total invoice` (`Rp 8.600.000 · termasuk ongkir Rp 100.000`) · `Jatuh tempo` · `Jenis` (`Otomatis dari sales order`) · `Penerima`.
7. Catatan: `Isi kwitansi diambil dari invoice, pembayaran, data customer, dan pengaturan. Pratinjau cetaknya ada di Lihat PDF.`
8. **Bilah bawah**: bila bisa mencatat pembayaran (pengelola + masih ada sisa) → `Lihat PDF` (garis-tepi) + `Catat Pembayaran` (primer, 1,5) → 517. Selain itu `Lihat PDF` menjadi **satu tombol primer penuh**.

---

## AFMS-513 · Surat Jalan (daftar)

- Artboard: `Surat-Jalan`, `Surat-Jalan-Layar`, `Surat-Jalan-Kosong`.
- Props: `periode` (`semua|bulan`), `saring` (`semua|hidup|daging|void`), `peran`, `keadaan=kosong`.
- Kepala: kembali + `Surat Jalan`; chip periode. Bottom nav tampil.

1. Kolom cari: `Cari nomor, customer, atau driver…` (mencocokkan juga nama kendaraan / nomor polisi).
2. Chip jenis: **`Semua`** · `Hewan Hidup` · `Daging / Produk` · `Void`.
3. **Kartu surat jalan** (→ AFMS-515):
   - Baris 1: kode `SJ-2026-11-0006` 16/22 Bold `#99394E` + lencana **`Terbit`** (hijau) / **`Void`** (abu; latar kartu `#F9FAFB`).
   - Baris 2: customer 15/20 SemiBold.
   - Baris 3 (13/18): `13 Nov 2026 · Daging / Produk · ke Boyolali`.
   - Baris 4 (13/18): `Rahmat · Mobil Chiller AD 9012 CD` (driver · akomodasi + nopol).
   - Baris 5: kiri status pengiriman — `Belum berangkat` (SemiBold `#B45309`) / `Dalam Perjalanan` / `Diterima Customer` / `Dibatalkan`; kanan `1 item · 20,0 kg` (15/22 Bold).
4. Kaki: `Menampilkan 7 dari 28 surat jalan` / `… surat jalan sesuai saringan`.
5. **Kosong** (ikon truk): `Belum ada surat jalan` / `Surat jalan dibuat dari invoice atau sales order yang sudah di-submit.` · saringan: `Tidak ada surat jalan yang cocok` / `Ubah kata pencarian, jenis, atau periode.`
6. FAB `Buat Surat Jalan` → AFMS-514 mode mandiri (bukan untuk `management`).

---

## AFMS-514 · Buat Surat Jalan

- Artboard: `Buat-Surat-Jalan`, `Buat-Surat-Jalan-Penuh`, `Buat-Surat-Jalan-Salah`.
- Props: `keadaan` = `terisi` (dari invoice) · `mandiri` (kosong) · `salah`.
- App bar ✕; judul `Buat Surat Jalan`; subjudul `Dari Invoice INV-2026-11-0012 · item terisi otomatis` atau `Surat jalan mandiri`. Isi padding 16, gap 16.

**Seksi `1. Surat Jalan`**

| Field | Kontrol | Catatan |
|---|---|---|
| Nomor | terkunci (latar `#F3F4F6`, garis `#D1D5DB`), isi `Otomatis` | nomor dari server |
| Tanggal | tanggal, default hari ini | 2 kolom bersama Nomor |
| Jenis surat jalan | segmen 2: **`Hewan Hidup`** · `Daging / Produk` | bantuan: `Cetakan memakai format per jenis ditambah lampiran detail domba.` / `Cetakan memakai kolom muat, bongkar, dan sudah sampai.` |
| Nama customer | pemilih (`Pilih customer`) | wajib → `Customer wajib dipilih.` Memilih customer mengisi otomatis tujuan + unit tujuan |
| Tujuan / alamat kirim | teks | bantuan: `Terisi dari alamat customer, bisa diubah.` |
| Keperluan | teks, default `Pembelian Domba` (hidup) / `Pembelian Daging Domba` (daging) | |
| Unit asal · Unit tujuan | 2 kolom teks; asal default = nama farm aktif (`Alfatihah Farm` pada contoh); tujuan placeholder `mis. RPH Ampel` | |

**Seksi `2. Pengangkutan`**

| Field | Kontrol |
|---|---|
| Akomodasi · Nomor polisi | 2 kolom; placeholder `mis. Truk Canter` · `AD 1234 XY` |
| Driver | teks |
| Catatan `(opsional)` | teks |

**Seksi `3. Item Barang`** — pengantar: `Terisi dari invoice. Bobot dan keterangan bisa disesuaikan.` atau `Belum ada item. Ketuk Tambah Baris.`

- Kartu item: judul 16/22 Bold (`DMB-0142 · Jantan Muda`) + ikon hapus merah; keterangan `Garut · Jantan · Kandang 2 · K2-A1`; 2 kolom (0,8 : 1,2): `Bobot (kg)` (SemiBold) · `Keterangan`.
- Tombol garis-tepi `+ Tambah Baris` → baris manual (`Baris 4` / `Baris manual · isi deskripsi di keterangan`).
- Validasi: `Tambahkan minimal satu item barang.`

**Bilah bawah**: baris ringkas `3 baris · jumlah 3` + total `120,6 kg` (17/24 Bold `#99394E`); tombol `Terbitkan Surat Jalan`. Berhasil → AFMS-515 keadaan `baru`.

---

## AFMS-515 · Detail Surat Jalan

- Artboard: `Detail-Surat-Jalan`, `Detail-Surat-Jalan-Void`, `Detail-Surat-Jalan-Belum`, `Detail-Surat-Jalan-Penuh`, `Detail-Surat-Jalan-Berangkat`.
- Props: `keadaan` (`dikirim|belum|baru|void`), `lapisan=berangkat`, `peran`.
- App bar dua baris: `Detail Surat Jalan` / kode.

1. **Toast hijau muda** (hanya `baru`): `Surat jalan SJ-2026-11-0006 diterbitkan.`
2. **Banner void** (merah): `**Surat jalan dibatalkan (void).** Alasan: customer menunda pengambilan.`
3. **Kartu utama**: customer `#99394E` + chevron + lencana `Terbit`/`Void`; `24 Okt 2026 · Hewan Hidup`; `Tujuan: Jl. Contoh No. 10, Solo` (14/20 SemiBold); `Budi Santoso · Truk Canter AD 1234 XY`.
4. **Strip 3 kolom**: `Jumlah baris` · `Jumlah total` · `Total bobot` (`#99394E`).
5. Seksi **`PENGIRIMAN`** — salah satu:
   - Sudah berangkat: baris → AFMS-520 — `KIRIM-2026-10-0012` / `Berangkat 24 Okt 2026 · diterima 24 Okt 2026` + pil status + chevron.
   - Belum: kartu kuning `**Belum berangkat.** Stok cold storage keluar saat surat jalan ditandai berangkat.`
   - Void: `Tidak ada pengiriman.`
6. Seksi **`ITEM BARANG`** (kanan `4 baris`): baris min 64 — nomor urut · judul + keterangan (`Garut · Jantan · Kandang 2 · K2-A1 · Sehat` atau `No. 00012 · Freezer 1 · F1-A`) · kanan bobot Bold + `jumlah 1`. Baris total: `Total · jumlah 4` + `170,0 kg`.
7. Seksi **`INFORMASI`**: `Keperluan` · `Unit asal` · `Unit tujuan` · `Akomodasi` · `Nomor polisi` · `Driver` · `No. invoice` (tautan) · `No. SO` (tautan) · `Dibuat oleh` · `Catatan`.
8. Catatan (pengelola, bukan void): `Void surat jalan dilakukan lewat web.`
9. **Bilah bawah**: belum berangkat + pengelola → `Lihat PDF` (garis-tepi) + **`Berangkat`** (primer 1,5). Selain itu `Lihat PDF` primer penuh.
10. **Dialog** `Tandai berangkat?` — `Surat jalan **SJ-2026-11-0006** ditandai berangkat. Stok cold storage keluar saat ini.` Tombol `Batal` · `Berangkat`. Berhasil → server membuat catatan Pengiriman (`KIRIM-…`) dan mengurangi stok produk.

---

## AFMS-516 · Pembayaran (daftar)

- Artboard: `Pembayaran`, `Pembayaran-Layar`, `Pembayaran-Kosong`, `Pembayaran-Management`.
- Props: `periode` (`semua|bulan`), `metode` (`semua|tunai|transfer|qris|giro|lain`), `peran`, `keadaan=kosong`.
- Kepala: kembali + `Pembayaran`; chip periode. Bottom nav tampil.

1. **Strip 2 kolom**: `Jumlah transaksi` 52 · `Total diterima` `Rp 290.900.000` (hijau). Bulan ini: 8 · Rp 38.250.000. Di bawahnya 12/16 abu: `Pembayaran yang dibatalkan tidak dihitung.`
2. Kolom cari: `Cari nomor, invoice, atau referensi…`.
3. Chip metode: **`Semua metode`** · `Tunai` · `Transfer Bank` · `QRIS` · `Giro/Cek` · `Lainnya`.
4. **Kartu pembayaran** (→ AFMS-518) — susunan berbeda dari daftar lain (**customer & nominal di baris pertama**):
   - Baris 1: customer 15/22 SemiBold · kanan nominal 16/22 Bold **hijau `#047857`**.
   - Baris 2 (13/18): `BAYAR-2026-11-0008 · 12 Nov 2026`.
   - Baris 3 (13/18): `Transfer Bank · INV-2026-11-0002` + (bila batal) lencana `Dibatalkan`.
   - Dibatalkan: latar `#F9FAFB`, nominal abu + dicoret.
5. Kaki: `Menampilkan 8 dari 52 transaksi` / `… transaksi sesuai saringan`.
6. **Kosong** (ikon uang): `Belum ada pembayaran` / `Pembayaran customer muncul di sini setelah dicatat.` · saringan: `Tidak ada pembayaran yang cocok` / `Ubah kata pencarian, metode, atau periode.`
7. FAB `Catat Pembayaran` → AFMS-517 (bukan untuk `management`).

---

## AFMS-517 · Catat Pembayaran

- Artboard: `Catat-Pembayaran`, `Catat-Pembayaran-Lebih`, `Catat-Pembayaran-Pilih`, `Catat-Pembayaran-Salah`, `Catat-Pembayaran-Terisi`, `Catat-Pembayaran-Sebagian`.
- Props: `keadaan` (`awal|terisi|sebagian|lebih|salah`), `lapisan=invoice`.
- App bar ✕ + `Catat Pembayaran`. Isi padding 16, gap 16.

**Seksi `1. Invoice yang Dibayar`**

- `No. invoice` — pemilih dua baris (min 48): placeholder `Pilih invoice`; terisi: kode SemiBold + `Aqiqah Berkah · jatuh tempo 6 Nov 2026`. Petunjuk: `Hanya invoice Belum Lunas atau Dibayar Sebagian.` Validasi: `Invoice wajib dipilih.` Dibuka dari Detail Invoice/Kwitansi → sudah terisi.
- Setelah invoice dipilih: **strip 3 kolom** `Total invoice` · `Sudah dibayar` (hijau) · `Sisa tagihan` (sel berlatar `#FFFBEB`, nilai `#B45309`).

**Seksi `2. Detail Pembayaran`**

| Field | Kontrol | Catatan |
|---|---|---|
| Nominal | input besar **h60, 24/32 Bold**, awalan `Rp` (18/28 SemiBold), keyboard angka, pemisah ribuan otomatis, placeholder `0` | terisi otomatis = sisa tagihan saat invoice dipilih. Wajib → `Nominal wajib diisi, lebih dari 0.` |
| *(chip cepat di bawah nominal)* | `Lunasi Rp 5.600.000` (garis primer) · `50%` (netral) | tampil setelah invoice dipilih |
| *(umpan balik langsung, 13/18 SemiBold)* | = sisa → hijau `Pelunasan. Invoice menjadi Lunas.` · < sisa → biru `#0369A1` `Pembayaran sebagian. Sisa Rp 3.600.000.` · > sisa → merah `Kelebihan bayar Rp 400.000. Tetap dapat disimpan dan dicatat sebagai kelebihan bayar.` | kelebihan bayar **tidak memblokir** simpan |
| Tanggal bayar | tanggal, default `Hari ini · 13 Nov 2026` | |
| Metode | chip radio membungkus (h40 r20): `Tunai` · **`Transfer Bank`** (default) · `QRIS` · `Giro/Cek` · `Lainnya` | nilai API: `cash|transfer|qris|giro|other` |
| Rekening tujuan / bank `(opsional)` | teks, placeholder `mis. BRI a.n. CV Alfatihah Farm` | |
| No. referensi / bukti transfer `(opsional)` | teks | |
| Bukti pembayaran `(opsional)` | 2 tombol garis-tepi h48 dengan ikon: `Kamera` · `Galeri / berkas`. Setelah terlampir: baris berkas (thumbnail 40 r8, nama elipsis `bukti-transfer-131126.jpg`, ukuran `1,2 MB`, tombol ✕ `Hapus bukti`) | bantuan: `JPG, PNG, atau PDF, maksimal 5 MB.` |
| Catatan `(opsional)` | teks | |

- Catatan kaki: `Diterima oleh **Sarah Wulandari**. Kwitansi invoice diperbarui otomatis dan menjadi Lunas saat pembayaran penuh.` (nama = pengguna login).
- Tombol bawah: `Simpan Pembayaran`. Berhasil → AFMS-518 keadaan `baru`.

**Sheet `Pilih Invoice`** — subjudul `5 invoice belum lunas · jatuh tempo terdekat di atas`; cari `Cari nomor atau customer…`; daftar (baris min 64): kode SemiBold + `Aqiqah Berkah · jatuh tempo 6 Nov 2026` (bagian tempo SemiBold merah bila sudah lewat; belum lewat ditulis `tempo 19 Nov 2026`); kanan label `sisa` 11/14 + nilai 15/20 Bold. Baris terpilih berlatar `#FDF5F7`. Memilih → menutup sheet dan mengisi nominal = sisa.

---

## AFMS-518 · Detail Pembayaran

- Artboard: `Detail-Pembayaran`, `Detail-Pembayaran-Baru`, `Detail-Pembayaran-Void`, `Detail-Pembayaran-Penuh`.
- Props: `keadaan` (`sebagian|baru|void`), `peran`.
- App bar dua baris: `Detail Pembayaran` / `BAYAR-2026-11-0006`.

1. **Toast hijau muda** (hanya `baru`): `Pembayaran tersimpan. Kwitansi KW-2026-10-0019 menjadi **Lunas**. Status invoice: **Lunas**.`
2. **Banner void** (merah): `**Dibatalkan.** Alasan: salah pilih invoice. Nominal ini tidak dihitung sebagai pembayaran.`
3. **Kartu utama**: label `Nominal diterima` (+ lencana `Dibatalkan` bila void); nilai 30/38 Bold **hijau** (void: abu + dicoret); customer 15/20 SemiBold; `10 Nov 2026 · Transfer Bank`; miring `Terbilang: …`.
4. Seksi **`RINCIAN`**: `No. pembayaran` · `Tanggal` · `Metode` · `Rekening / bank` · `No. referensi` · `Diterima oleh` · `Catatan`.
5. Seksi **`BUKTI BAYAR`**: baris (thumbnail 44 r8 + nama berkas + `Ketuk untuk melihat` + chevron) → AFMS-015 / penampil gambar. Tanpa bukti: `Tidak ada bukti yang dilampirkan.`
6. Seksi **`KWITANSI`**: baris kode `KW-…` + pil status + chevron → AFMS-512.
7. Seksi **`INVOICE TERKAIT`**: baris kode `INV-…` (`#99394E`) + lencana status + chevron → AFMS-510; lalu 3 baris (min 44): `Total invoice` · `Total terbayar` (hijau) · **`Sisa tagihan`** (Bold); bila masih ada sisa + pengelola: tombol garis-tepi h44 `Catat pembayaran berikutnya` → AFMS-517.
8. Catatan: `Void pembayaran dilakukan lewat web.`
9. **Bilah bawah**: `Lihat Kwitansi (PDF)` (primer penuh) → AFMS-015.

---

## AFMS-519 · Pengiriman (daftar)

- Artboard: `Pengiriman`, `Pengiriman-Layar`, `Pengiriman-Kosong`, `Pengiriman-Management`.
- Props: `periode`, `status` (`semua|belum|jalan|diterima|selesai`), `peran` (`cold-storage|finance|management|super-admin`), `keadaan=kosong`.
- Kepala: kembali + `Pengiriman`; chip periode. Bottom nav tampil (untuk `cold-storage` slot ke-4 kosong; peran lain `Laporan`). Tanpa FAB — pengiriman lahir dari Surat Jalan.

| Status pengiriman | Latar | Teks | Aksi berikutnya |
|---|---|---|---|
| Belum Berangkat | `#FFFBEB` | `#B45309` | `Berangkat` (tombol primer) |
| Dalam Perjalanan | `#F0F9FF` | `#0369A1` | `Konfirmasi Diterima` (tombol primer) |
| Diterima Customer | `#ECFDF5` | `#047857` | `Selesai` (tombol garis-tepi) |
| Selesai | `#F3F4F6` | `#374151` | — |

1. **3 kartu KPI** (grid 3, gap 8, min-h 76; label 12/16, nilai 22/28 Bold) — bisa diketuk sebagai saringan cepat (ketuk lagi = kembali `Semua`; terpilih bergaris 2px warna teksnya):
   `Belum berangkat` 1 (kuning) · `Dalam perjalanan` 1 (biru) · `Sudah diterima` 25 (hijau).
2. Kolom cari: `Cari no. surat jalan, customer, driver…`.
3. Chip status: **`Semua`** · `Belum Berangkat` · `Dalam Perjalanan` · `Diterima Customer` · `Selesai`.
4. **Kartu pengiriman** — area atas (ketuk → AFMS-520): kode **surat jalan** `SJ-2026-11-0006` 16/22 Bold `#99394E` + lencana status; customer; `13 Nov 2026 · ke Boyolali`; `Rahmat · Mobil Chiller AD 9012 CD`; baris bawah: kiri catatan selisih merah SemiBold (mis. `Selisih 0 / −0,3 kg`, kosong bila sesuai) · kanan `jumlah 1 · 20,0 kg` (15/22 Bold). Di bawahnya (bukan `management`) **tombol aksi h44 selebar kartu** sesuai tabel status.
5. Kaki: `Menampilkan 6 dari 27 surat jalan` / `… surat jalan sesuai saringan`.
6. **Kosong** (ikon truk): `Belum ada surat jalan` / `Pengiriman muncul setelah surat jalan dibuat dari sales order atau invoice.` · saringan: `Tidak ada pengiriman yang cocok` / `Ubah kata pencarian, status, atau periode.`

---

## AFMS-520 · Detail Pengiriman

- Artboard: `Detail-Pengiriman`, `Detail-Pengiriman-Belum`, `Detail-Pengiriman-Penuh`, `Detail-Pengiriman-Terima`, `Detail-Pengiriman-Selesai`, `Detail-Pengiriman-Selisih`, `Detail-Pengiriman-Berangkat`, `Detail-Pengiriman-Terima-Salah`, `Detail-Pengiriman-Terima-Selisih`.
- Props: `keadaan` (`belum|jalan|diterima|selisih|selesai`), `lapisan` (`berangkat|terima|terima-selisih|terima-salah`), `peran`.
- App bar dua baris: `Detail Pengiriman` / kode surat jalan.
- `cold-storage` tidak bisa membuka tautan dokumen keuangan (nomor SJ/invoice/SO tampil teks biasa); peran lain tautan `#99394E`.

1. **Indikator 4 tahap** (grid 4, gap 6; sel min-h 48 r10; nomor 11/14 Bold + nama 11/14 SemiBold): `1 Belum Berangkat` · `2 Dalam Perjalanan` · `3 Diterima` · `4 Selesai`. Tahap ≤ tahap kini: latar `#B84A62` teks putih; sesudahnya `#EEF0F3` teks `#6B7280`.
2. **Kartu utama**: customer 17/24 Bold + lencana status; `9 Nov 2026 · Hewan Hidup`; `Tujuan: …` (SemiBold); driver · kendaraan.
3. Seksi **`DIKIRIM VS DITERIMA`** — tabel 4 kolom (1,1 : 1 : 1 : 1): kepala `Dikirim` · `Diterima` · `Selisih`; baris `Qty / ekor` dan `Bobot (kg)`. Sebelum diterima: `—`. Selisih 0 → `Sesuai` (hijau); selain itu `−0,3` / `+1` (merah Bold). Bila ada selisih: `Selisih tercatat untuk ditindaklanjuti: **SELISIH-2026-11-0003** (−0,3 kg).`
4. Seksi **`ITEM PENGIRIMAN`** (kanan `7 baris`): nomor · judul (eartag / produk) + keterangan · kanan bobot Bold + sub `jumlah 1` → sesudah diterima `diterima 1 · 42,0 kg` (merah SemiBold bila berbeda dari yang dikirim).
5. Seksi **`INFORMASI`**: `No. surat jalan` · `No. invoice` · `No. SO` · `Berangkat` (`9 Nov 2026 07.30`) · `Diterima` · `Nama penerima` · `Dibuat oleh` · `Catatan`.
6. Catatan (pengelola, sebelum diterima): `Membatalkan pengiriman dilakukan lewat web.`
7. **Bilah bawah** (kolom): tombol aksi utama **h52, 16/22 SemiBold** (bukan `management`):
   | Tahap | Tombol | Warna | Hasil |
   |---|---|---|---|
   | Belum Berangkat | `Berangkat` | `#B84A62` | dialog konfirmasi |
   | Dalam Perjalanan | `Konfirmasi Diterima` | `#047857` | sheet penerimaan |
   | Diterima Customer | `Selesai` | `#047857` | menutup pengiriman |
   | Selesai | — | | |
   lalu `Lihat PDF` (garis-tepi netral h48).

**Dialog `Tandai berangkat?`** — sama dengan AFMS-515: `Surat jalan **{kode}** ditandai berangkat. Stok cold storage keluar saat ini.` · `Batal` / `Berangkat`.

**Sheet `Konfirmasi Diterima Customer`** (hampir layar penuh, mulai 72 dari atas; isi menggulir, kaki tetap) — subjudul `Dikirim 7 · 280,0 kg`:

| Field | Kontrol | Catatan |
|---|---|---|
| Nama penerima (customer) | teks | wajib → `Nama penerima wajib diisi.` |
| Waktu diterima | tanggal-jam, default `Sekarang · 13 Nov 2026 14.05` | |
| Cara mengisi | kontrol segmen: **`Per item`** · `Total saja` | |
| *(Per item)* | tabel: kepala `Item · dikirim` · `Qty` · `Bobot (kg)`; tiap baris nama + `1 · 41,0 kg` dan 2 input tengah (h44 r10, lebar 64 / 84), default = nilai dikirim. Input yang berbeda dari kiriman bergaris **2px `#B45309`** | |
| *(Total saja)* | 2 kolom: `Total qty diterima` · `Total bobot (kg)` | |
| Catatan penerimaan `(opsional)` | teks, placeholder `mis. 1 ekor mati di perjalanan` | |

- Kaki sheet: ringkasan langsung (13/18 SemiBold) — sesuai → hijau `Diterima 7 · 280,0 kg. Sesuai dengan yang dikirim.` · berbeda → merah `Selisih −1 qty · −39,0 kg. Dicatat otomatis untuk ditindaklanjuti.`; tombol **hijau** `Simpan Penerimaan`.
- Selisih **tidak memblokir** simpan; server membuat catatan `SELISIH-YYYY-MM-NNNN`.

## Rantai status lintas dokumen (ringkas)

`SO Draft → Diajukan → (Submit) Diproses` ⇒ lahir `NT Selesai` + `INV Belum Lunas` + `KW Belum Lunas` → `Buat Surat Jalan` ⇒ `SJ Terbit` + pengiriman `Belum Berangkat` → `Berangkat` ⇒ stok cold storage keluar, SO `Dikirim` → `Konfirmasi Diterima` ⇒ `Diterima Customer` (± `SELISIH`) → pembayaran penuh ⇒ `INV Lunas`, `KW Lunas` → `Selesaikan Sales Order` ⇒ `SO Selesai`. Semua transisi ditentukan server; aplikasi hanya memicu aksi dan memuat ulang status.
