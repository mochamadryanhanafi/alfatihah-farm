# 09 · Penjualan — Customer, Sales Order, Nota Timbang, Jasa & Pupuk

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`29-customer`](../screens/29-customer.md) · [`30-sales-order`](../screens/30-sales-order.md) · [`31-nota-timbang`](../screens/31-nota-timbang.md) · [`36-pengiriman`](../screens/36-pengiriman.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-501** Customer · **AFMS-502** Detail Customer · **AFMS-503** Tambah/Ubah Customer · **AFMS-504** Sales Order · **AFMS-505** Buat Sales Order (4 langkah) · **AFMS-506** Detail Sales Order · **AFMS-507** Nota Timbang · **AFMS-508** Detail Nota Timbang · **AFMS-521** Jasa & Pupuk.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama. Lanjutan alur (invoice → pengiriman): `10-penjualan-tagihan-kirim.md`.

## Alur & peran

`Customer` → `Sales Order` (Draft → Diajukan → Diproses → Dikirim → Selesai / Dibatalkan) → `Nota Timbang` → `Invoice` → `Pembayaran` + `Kwitansi` → `Surat Jalan` → `Pengiriman`.

| Peran | Hak di modul ini |
|---|---|
| `finance`, `super-admin` | kelola penuh (tambah/ubah customer, buat SO) |
| `management` (CEO) | lihat saja — FAB dan bilah aksi disembunyikan; baris riwayat tetap bisa dibuka |
| `farm-manager` | lihat Customer saja; baris riwayat **tidak bisa dibuka** (kode berwarna teks biasa, tanpa chevron). Tidak punya akses Sales Order |
| `abk` | tidak punya akses (modul rupiah) |

| Status SO | Latar | Teks |
|---|---|---|
| Draft | `#F3F4F6` | `#374151` |
| Diajukan | `#FFFBEB` | `#B45309` |
| Diproses | `#F0F9FF` | `#0369A1` |
| Dikirim | `#F0F9FF` | `#0369A1` |
| Selesai | `#ECFDF5` | `#047857` |
| Dibatalkan | `#F3F4F6` | `#374151` |

Jenis customer: `Retail` · `Reseller` · `Instansi` · `Partner` · `Corporate` · `Lainnya`.

---

## AFMS-501 · Customer

- Artboard: `Customer`, `Customer-Layar`, `Customer-Kosong`, `Customer-Manajer`.
- Props: `jenis` = `semua|retail|reseller|instansi|partner|corporate|lainnya`; `urut` = `nama|piutang`; `peran` = `finance|farm-manager|management|super-admin`; `keadaan` = `normal|kosong`.
- Kepala: kembali + `Customer`; kolom cari `Cari nama atau telepon…`; chip jenis: **`Semua`** · `Retail` · `Reseller` · `Instansi` · `Partner` · `Corporate` · `Lainnya`. Bottom nav tampil.

1. **2 kartu sejajar**: `Jumlah customer` (20/28 Bold) · kartu kuning (`#FFFBEB`, garis `#FDE68A`, bisa diketuk → daftar Invoice belum lunas) `Total piutang berjalan` `Rp 21.500.000` (18/28 Bold `#B45309`).
2. **`Urutkan`** + 2 chip radio: **`Nama`** · `Piutang terbesar`.
3. **Kartu customer** (gap 8). Area kiri (ketuk → AFMS-502):
   - Nama 16/22 Bold (elipsis) + pil `Nonaktif` (h22, abu) bila nonaktif — kartu nonaktif `alpha 0.7`.
   - Keterangan 13/18: `Corporate · PT Aqiqah Berkah Nusantara · 0821-3333-0001` (jenis · perusahaan bila berbeda dari nama · telepon).
   - Piutang 14/20: `Piutang Rp 5.600.000` (Bold `#B45309`) atau `Tidak ada piutang` (`#6B7280`).
   - Kanan: 2 tombol ikon 44 — telepon (`#374151`, `ACTION_DIAL`) dan WhatsApp (`#047857`, buka `wa.me`). Label aksesibilitas `Telepon {nama}` / `WhatsApp {nama}`.
4. Kaki: `8 customer` (+ ` sesuai saringan` bila ada saringan/kata cari).
5. **Kosong** (ikon orang 48): `Belum ada customer` / `Tambahkan customer sebelum membuat sales order.` · saringan: `Tidak ada customer yang cocok` / `Ubah kata pencarian atau jenis customer.`
6. FAB `Tambah Customer` → AFMS-503 (hanya `finance`/`super-admin`).

Pencarian mencocokkan nama, perusahaan, dan telepon (abaikan tanda `-`).

---

## AFMS-502 · Detail Customer

- Artboard: `Detail-Customer`, `Detail-Customer-Baru`, `Detail-Customer-Order`, `Detail-Customer-Penuh`, `Detail-Customer-Manajer`.
- Props: `tab` (`invoice|order|bayar|kirim`), `keadaan=baru`, `peran`.
- App bar: kembali + `Detail Customer`.

1. **Toast hijau muda** (hanya `baru`): `Customer Pondok Aqiqah Sakinah berhasil ditambahkan.`
2. **Kartu identitas** (padding 14): nama 18/24 Bold + lencana `Aktif` (hijau) / `Nonaktif`; keterangan `Corporate · PT Aqiqah Berkah Nusantara`; 3 tombol garis-tepi h44 sama lebar dengan ikon 18: `Telepon` · `WhatsApp` (teks hijau `#047857`) · `Email`.
3. **Strip 3 kolom** (nilai 13/22 Bold):
   | Kolom | Nilai | Sub |
   |---|---|---|
   | `Total pembelian` | `Rp 25.250.000` (`#99394E`) | `3 invoice terbit` |
   | `Total dibayar` | `Rp 19.650.000` (hijau) | |
   | `Piutang berjalan` | `Rp 5.600.000` (`#B45309`) | `Jatuh tempo Rp 5.600.000` (SemiBold `#B91C1C`) atau `Tidak ada yang jatuh tempo` |
4. **Tab chip** (menggulir): **`Riwayat Invoice`** · `Sales Order` · `Pembayaran` · `Pengiriman`.
5. **Daftar riwayat** dalam satu kartu (baris min 72): kode 15/20 SemiBold `#99394E` + keterangan 13/18; kanan nilai 15/20 Bold + pil kecil h22; chevron. Ketuk → detail dokumen terkait (510 / 506 / 518 / 520). Kosong: `Belum ada data.`
   | Tab | Keterangan baris | Nilai | Pil |
   |---|---|---|---|
   | Invoice | `23 Okt 2026 · tempo 6 Nov 2026 · sisa Rp 5.600.000` | total invoice | `Jatuh Tempo` (merah) / `Lunas` (hijau) |
   | Sales Order | `13 Nov 2026 · 3 ekor · 120,6 kg` | total SO | status SO |
   | Pembayaran | `23 Okt 2026 · Transfer Bank · INV-2026-10-0019` | nominal | nomor kwitansi `KW-2026-10-0019` (netral) |
   | Pengiriman | `24 Okt 2026 · Solo · 4 ekor · selisih 0,0 kg` | `170,0 kg` | `Diterima Customer` (hijau) / `Closed` (netral) |
6. Seksi **`PROFIL`** (kunci-nilai): `Jenis customer` · `NPWP` · `Rata-rata order` · `Pembelian terakhir` · `Telepon` · `WhatsApp` · `Email` · `Alamat` · `Catatan` (`—` bila kosong).
7. Catatan (hanya pengelola): `Menghapus customer dilakukan lewat web. Customer yang sudah punya transaksi hanya dinonaktifkan.`
8. **Bilah bawah** (hanya pengelola): `Ubah` (1, garis-tepi) → AFMS-503 · `Buat Sales Order` (1,5, primer) → AFMS-505 dengan customer terisi.

---

## AFMS-503 · Tambah / Ubah Customer

- Artboard: `Form-Customer`, `Form-Customer-Ubah`, `Form-Customer-Salah`, `Form-Customer-Terisi`.
- Props: `mode` = `baru|ubah`; `keadaan` = `awal|terisi|salah`.
- App bar ✕; judul `Tambah Customer` / `Ubah Customer`. Isi padding 16, gap 16.

| Field | Kontrol | Validasi |
|---|---|---|
| Nama customer | teks | wajib → `Nama customer wajib diisi.` |
| Jenis customer | chip radio membungkus (h40 r20; terpilih garis 2px `#B84A62`, latar `#FDF5F7`): `Retail` (default) · `Reseller` · `Instansi` · `Partner` · `Corporate` · `Lainnya` | |
| Perusahaan / instansi `(opsional)` | teks | |
| Nomor HP · WhatsApp | 2 kolom, keyboard telepon | |
| Email `(opsional)` | keyboard email | bila diisi harus valid → `Format email tidak valid.` |
| NPWP `(opsional)` | teks | |
| Status | segmen 2 tombol h48: `Aktif` (default) · `Nonaktif` | |
| Alamat `(opsional)` | teks | |
| Catatan `(opsional)` | teks | |

Tombol bawah: `Simpan Customer` / `Simpan Perubahan`. Berhasil (baru) → AFMS-502 keadaan `baru`.

---

## AFMS-504 · Sales Order (daftar)

- Artboard: `Sales-Order`, `Sales-Order-Layar`, `Sales-Order-Kosong`, `Sales-Order-Diproses`.
- Props: `periode` = `semua|bulan`; `status` = `semua|draft|diajukan|diproses|dikirim|selesai|batal`; `peran` = `finance|management|super-admin`.
- Kepala: kembali + `Sales Order` + tombol ikon saring (44, bergaris; label `Saring customer dan jenis penjualan`); chip periode: **`Semua`** · `Bulan Ini` · `Bulan Lalu` · `Tahun Ini` · `Pilih Tanggal`. Bottom nav tampil.

1. **Strip 3 kolom**: `Sales order` 46 · `Total bobot` `1.842,5 kg` · `Total order` `Rp 318.966.500` (15/22 Bold `#99394E`). Bulan ini: 12 · 824,6 kg · Rp 71.666.500. Bila status/kata cari aktif, strip dihitung dari hasil saringan.
2. Kolom cari h44: `Cari nomor, customer, atau PO…`.
3. Chip status (menggulir): **`Semua`** · `Draft` · `Diajukan` · `Diproses` · `Dikirim` · `Selesai` · `Dibatalkan`.
4. **Kartu SO** (gap 8, ketuk → AFMS-506):
   - Baris 1: kode `SO-2026-11-0012` 16/22 Bold `#99394E` + lencana status.
   - Baris 2: customer 15/20 SemiBold.
   - Baris 3 (13/18): `13 Nov 2026 · Hewan Hidup`.
   - Baris 4: kiri `3 ekor · 120,6 kg` (bobot disembunyikan bila 0); kanan total 15/22 Bold `Rp 6.766.500`.
   - Baris 5 (opsional, hijau 12/16 SemiBold + ikon centang-lingkaran): `Nota timbang, invoice, dan kwitansi sudah dibuat`.
5. Kaki: `Menampilkan 9 dari 46 sales order` atau `3 sales order sesuai saringan`.
6. **Kosong** (ikon troli): `Belum ada sales order` / `Semua penjualan dimulai dari sales order: ternak hidup, daging, karkas, kepala dan kaki, jasa aqiqah, pupuk.` · saringan: `Tidak ada sales order yang cocok` / `Ubah kata pencarian, status, atau periode.`
7. FAB `Buat Sales Order` → AFMS-505 (disembunyikan untuk `management`).

Jenis penjualan yang muncul di data: `Hewan Hidup` · `Daging Potong` · `Karkas` · `Jasa Potong Aqiqah` (rinci di AFMS-505).

Data contoh: SO-2026-11-0012 Aqiqah Berkah · Hewan Hidup · 3 ekor · 120,6 kg · Rp 6.766.500 · Draft | SO-2026-11-0011 Bapak Hendra · Jasa Potong Aqiqah · 2 ekor · Rp 300.000 · Diajukan | SO-2026-11-0009 RM Sate Barokah · Daging Potong · qty 1 · 20,0 kg · Rp 3.200.000 · Diproses ✓ | SO-2026-11-0004 RM Sate Barokah · Hewan Hidup · 2 ekor · 84,0 kg · Rp 4.200.000 · Dikirim ✓ | SO-2026-11-0002 Catering Amanah · 6 ekor · 250,0 kg · Rp 12.500.000 · Selesai ✓.

---

## AFMS-505 · Buat Sales Order (wizard 4 langkah)

- Artboard: `Buat-Sales-Order`, `Buat-Sales-Order-Item`, `Buat-Sales-Order-Jasa`, `Buat-Sales-Order-Biaya`, `Buat-Sales-Order-Salah`, `Buat-Sales-Order-Produk`, `Buat-Sales-Order-Submit`, `Buat-Sales-Order-Sumber`, `Buat-Sales-Order-Ternak`, `Buat-Sales-Order-Ringkasan`.
- Props: `langkah` (`satu|dua|tiga|empat`), `keadaan` (`awal|terisi|salah`), `lapisan` (`none|sumber|ternak|produk|jasa|submit`).
- App bar ✕; judul `Buat Sales Order`; subjudul `Langkah {n} dari 4 · {Order|Item|Biaya|Ringkasan}`; di bawahnya **indikator 4 ruas** (ruas ≤ langkah aktif `#B84A62`, sisanya `#E5E7EB`).
- **Bilah bawah tetap**: baris ringkas kiri `3 item · 120,6 kg · termasuk biaya Rp 150.000` + kanan total (`Rp 6.766.500`, Bold `#99394E`); lalu tombol:
  - Langkah 1–3: `Kembali` (garis-tepi; disembunyikan di langkah 1) · `Lanjut` (primer).
  - Langkah 4: `Submit Sales Order` (primer, lebar penuh) → baris `Kembali` · `Simpan & Ajukan` (garis-tepi primer) → tombol teks `Simpan sebagai Draft`.

### Langkah 1 · Order

| Field | Kontrol | Catatan |
|---|---|---|
| Nama customer | pemilih (placeholder `Pilih customer`; terisi = SemiBold) → sheet pilih customer | wajib → `Customer wajib dipilih.` |
| Tanggal | tanggal, default hari ini `13 Nov 2026` | 2 kolom bersama PO |
| PO customer `(ops.)` | teks | |
| Dasar harga | segmen 3: **`Per Kg`** · `Per Ekor` · `Paket` | |
| Harga / kg · / ekor · / paket `(opsional)` | rupiah (awalan `Rp`, pemisah ribuan otomatis, placeholder `0`) | bantuan: `Kosong = harga per jenis hewan atau harga bawaan produk. Kepala, kaki, jasa aqiqah, dan pupuk selalu dihitung per satuan.` |
| Catatan `(opsional)` | teks | |

### Langkah 2 · Item

1. Strip 3 kolom: `Item` · `Jumlah ekor / qty` · `Total bobot` (kg).
2. Kosong: `Belum ada item. Pilih ternak, daging, karkas, produk cold storage, atau tambahkan baris jasa.` · validasi saat `Lanjut`: `Tambahkan minimal satu item.`
3. **Kartu item** (berulang): judul (eartag / nama produk) + kanan subtotal + ikon hapus; keterangan (`Jantan Muda · Garut · Kandang 2`); 2 kolom input:
   | Tipe item | Input A | Input B |
   |---|---|---|
   | Ternak | `Bobot transaksi (kg)` (default = bobot terakhir) | `Harga / kg` (atau `/ ekor` bila dasar bukan Per Kg) |
   | Produk berat | `Berat (kg)` | `Harga / kg` |
   | Produk satuan / jasa | `Jumlah (pcs|set|ekor|karung)` | `Harga / {satuan}` |
   - Placeholder harga = harga bawaan (atau harga induk langkah 1 bila diisi). Harga kosong → pakai bawaan.
   - Catatan bawah kartu (12/16): ternak → `Bobot terakhir 43,2 kg`; bila bobot transaksi ≠ bobot terakhir: input A menjadi garis 2px `#B45309` + latar `#FFFBEB`, catatan SemiBold `#B45309` `Bobot terakhir 43,2 kg · berbeda, dicatat sebagai Timbang Jual`. Produk → `Maksimal sesuai stok. Kedaluwarsa 23 Nov 2026.` Jasa → `Tidak mengurangi stok cold storage.`
4. Tombol garis-tepi `+ Tambah Item` → sheet **Tambah Item dari**.
5. Catatan kaki: `Bobot terakhir berasal dari riwayat timbang dan tidak bisa diubah. Bila bobot transaksi berbeda, saat Submit dicatat sebagai Timbang Jual tanpa menimpa riwayat lama. Harga kosong = harga bawaan.`

Rumus subtotal: ternak = (dasar Per Kg ? bobot transaksi : 1) × harga; produk/jasa = nilai input A × harga. Harga baris = harga diisi → harga induk → harga bawaan.

### Langkah 3 · Biaya

- Banner info: `Semua biaya di sini opsional. Ditagihkan di invoice sebagai baris terpisah, tidak digabung ke harga produk.`
- 5 field rupiah (placeholder `0`), sebagian dengan field keterangan teks di bawahnya:
  | Label | Placeholder keterangan |
  |---|---|
  | `Ongkir` | `Metode kirim, mis. mobil chiller, pick-up` |
  | `Biaya chiller` | — |
  | `Biaya driver` | — |
  | `Biaya driver di luar jam kerja` | — |
  | `Biaya lainnya` | `Keterangan, mis. e-toll, parkir` |
- Catatan: `Lampiran rincian biaya mobil chiller (rute, jarak, jam lembur) diisi lewat web.`

### Langkah 4 · Ringkasan

- Kartu kunci-nilai: `Customer` · `Tanggal` · `Jenis penjualan` (otomatis: `Hewan Hidup` bila semua ternak; `Jasa Potong Aqiqah` bila semua jasa; selain itu `Campuran`) · `Dasar harga` · `Jumlah · bobot` (`3 · 120,6 kg`).
- Seksi `ITEM`: baris judul + `43,0 kg × Rp 50.000` + subtotal; rekap: `Subtotal produk` · tiap biaya > 0 (baris sendiri) · **`Total order`** (17 px Bold `#99394E`, garis atas).
- Catatan: `Submit membuat Nota Timbang, Invoice, dan Kwitansi sekaligus. Mengirim ulang tidak membuat dokumen ganda. Simpan & Ajukan atau Draft belum membuat dokumen.` → **Submit wajib idempoten** (kirim idempotency key).

### Sheet & dialog

- **`Tambah Item dari`** — daftar sumber (judul + keterangan):
  `Hewan Hidup` — `Ternak tersedia, dipilih per eartag` · `Daging Potong` — `Stok daging di cold storage atau baris produk` · `Karkas` — `Karkas segar atau tersimpan yang belum terjual` · `Produk Cold Storage` — `Kepala, kaki, dan produk lain` · `Jasa Aqiqah & Pupuk` — `Per ekor atau per karung` · `Paket / Lainnya` — `Baris bebas dengan deskripsi sendiri`.
  > Artboard hanya menggambar sheet untuk Hewan Hidup, Produk Cold Storage (dipakai juga oleh Daging Potong), dan Jasa. Sheet **Karkas** dan **Paket / Lainnya** tidak digambar di prototipe → **desain pelengkap `15-desain-pelengkap.md` §P-11** (termasuk bentuk kartu item kedua tipe itu). Pemilih customer: §P-02.
- **`Pilih Hewan Hidup`** (subjudul `Ternak yang sudah di sales order lain tidak tampil`): cari `Cari eartag…`; chip kandang `Semua` · `Kandang 1..3`; daftar centang — eartag + `Jantan Muda · Garut · Kandang 2`; kanan bobot `38,5 kg` + harga `Rp 50.000/kg`. Ternak yang sudah ada di order: `alpha 0.5`, tercentang, sufiks ` · sudah dipilih`, tidak bisa diketuk. Tombol bawah: `Tambahkan 2 ternak` / nonaktif `Pilih ternak dahulu`.
- **`Produk Cold Storage`** (subjudul `Urutan FEFO: kedaluwarsa terdekat di atas`): baris ringkas stok satuan (`Kepala Domba · stok 6 pcs`, `Kaki Domba · stok 6 set`); daftar stok — nama, `No. 00023 · stok 22,5 kg`, `Kedaluwarsa 23 Nov 2026 · Rp 40.000/kg` + tombol `Tambah` (menjadi `Dipilih`, alpha 0.5 bila sudah). Catatan: `Stok berkurang saat pengiriman berangkat dan tidak bisa minus. Jumlah dan berat yang diambil diatur di kartu item.`
- **`Jasa Aqiqah & Pupuk`** (subjudul `Dihitung per satuan, tidak mengurangi stok cold storage`): radio kartu `Jasa Potong Aqiqah` — `Rp 150.000 / ekor` · `Pupuk Kandang (Kohe)` — `Rp 15.000 / karung`; `Jumlah ekor` / `Jumlah karung` (default `1`) + `Harga / satuan` (placeholder harga bawaan); tombol `Tambah Baris`.
- **Dialog konfirmasi** `Submit sales order?` — `Nota timbang, invoice, dan kwitansi akan dibuat otomatis untuk **Aqiqah Berkah** senilai **Rp 6.766.500**.` Tombol `Batal` · `Submit`. Berhasil → AFMS-506 keadaan `baru`.

Contoh terisi: DMB-0142 38,5 kg × Rp 50.000 · DMB-0155 43,0 kg (bobot terakhir 43,2) × Rp 50.000 · DMB-0167 39,1 kg × Rp 65.000 · ongkir Rp 150.000 → total Rp 6.766.500.

---

## AFMS-506 · Detail Sales Order

- Artboard: `Detail-Sales-Order`, `Detail-Sales-Order-Baru`, `Detail-Sales-Order-Batal`, `Detail-Sales-Order-Draft`, `Detail-Sales-Order-Penuh`, `Detail-Sales-Order-Siap-Selesai`.
- Props: `keadaan` (`draft|baru|dikirim|siap-selesai|batal`), `peran`.
- App bar dua baris: `Detail Sales Order` / kode `SO-2026-10-0019`.

1. **Banner submit** (bila sudah di-submit): `**Sales Order berhasil dibuat.** Dokumen dibuat otomatis pada 13 Nov 2026 10.42.` (hijau muda, sesaat setelah submit) atau versi netral (putih, garis abu) `**Sales order sudah di-submit.** Dokumen dibuat otomatis pada 23 Okt 2026 10.15.`
2. **Banner batal** (merah): `**Sales order dibatalkan.** Ternak atau stok di dalamnya dapat dipilih lagi untuk order lain.`
3. **Kartu utama**: nama customer 17/24 Bold `#99394E` + chevron (→ AFMS-502) + lencana status; `23 Okt 2026 · Hewan Hidup`; label `Total order`; nilai **30/38 Bold `#99394E`**; `termasuk ongkir Rp 100.000` (bila ada).
4. **Strip 3 kolom**: `Jumlah ekor / qty` · `Total bobot` (+ sub `bobot saat transaksi` warna `#B45309` bila ada bobot yang diubah) · `Dasar harga` `Per Kg`.
5. Seksi **`ALUR DOKUMEN`** — daftar bernomor 6 langkah (bulatan 24: hijau bila sudah ada dokumen, abu bila belum):
   | # | Judul | Bila ada dokumen (kode `#99394E` + keterangan + pil status + chevron) | Bila belum |
   |---|---|---|---|
   | 1 | Nota Timbang | `NT-2026-10-0019` · `4 ekor · 170,0 kg` · `Selesai` → 508 | draft: `Ajukan sales order lalu Submit. Nota timbang dibuat otomatis.` / `Belum ada nota timbang.` |
   | 2 | Invoice | `INV-…` · total · `Belum Lunas` (kuning) / `Jatuh Tempo` (merah) / `Lunas` (hijau) → 510 | `Belum ada invoice.` |
   | 3 | Kwitansi | `KW-…` · total · `Belum Lunas` / `DP` (biru) / `Lunas` → 512 | `Dibuat otomatis saat Submit dan menjadi Lunas setelah invoice dibayar penuh.` |
   | 4 | Surat Jalan | `SJ-…` · tanggal · `Terbit` → 515 | `Belum ada surat jalan.` + tombol garis-tepi h40 **`Buat Surat Jalan`** (pengelola, setelah submit) → 514 |
   | 5 | Pengiriman | `KIRIM-…` · tanggal · `Diterima Customer` → 520 | `Status pengiriman diperbarui di menu Pengiriman, berdasarkan Surat Jalan.` |
   | 6 | Selesai | — | `Sales order belum memiliki invoice terbit.` / `Masih ada invoice yang belum lunas.` / hijau `Semua invoice lunas dan barang terkirim. Siap diselesaikan.` / `Sales order dibatalkan.` |
6. Seksi **`ITEM PESANAN`** (kanan: `4 baris`): baris min 64 — `DMB-0061 · Jantan Muda` / `42,0 kg × Rp 50.000/kg` / (opsional, SemiBold `#B45309`) `Bobot terakhir 43,2 kg, diubah saat transaksi`; kanan subtotal. Rekap: `Subtotal` · `Ongkir` · **`Total`**.
7. Seksi **`INFORMASI`**: `PO customer` · `Batch penjualan` · `Dibuat oleh` · `Catatan`.
8. Catatan: `Membatalkan sales order dan menghapus draft dilakukan lewat web.`
9. **Bilah bawah** (pengelola saja):
   | Keadaan | Tombol |
   |---|---|
   | Draft | `Submit Sales Order` (primer) + baris `Ubah` (garis-tepi) · `Ajukan` (garis-tepi primer) |
   | Siap selesai (semua lunas + terkirim) | `Selesaikan Sales Order` (**hijau `#047857`**) |
   | lainnya | tanpa bilah |

---

## AFMS-507 · Nota Timbang (daftar)

- Artboard: `Nota-Timbang`, `Nota-Timbang-Layar`, `Nota-Timbang-Kosong`.
- Props: `periode` (`semua|bulan`), `status` (`semua|draft|selesai|batal`), `keadaan=kosong`.
- Kepala: kembali + `Nota Timbang` + tombol ikon saring (label `Saring customer`); chip periode: **`Semua`** · `Bulan Ini` · `Bulan Lalu` · `Tahun Ini` · `Pilih Tanggal`. Bottom nav tampil. **Tanpa FAB** — nota dibuat otomatis saat SO di-submit.

1. **Strip 4 kolom**: `Nota` 31 · `Ekor` 118 · `Total bobot` `4.936,0 kg` (`#99394E`) · `Rata-rata` `41,8 kg`. Bulan ini: 5 · 21 · 866,0 kg. Dengan saringan → dihitung dari hasil.
2. Kolom cari: `Cari nomor, customer, atau eartag…` (mencocokkan juga eartag di dalam nota).
3. Chip status: **`Semua`** · `Draft` · `Selesai` · `Dibatalkan`.
4. **Kartu nota** (→ AFMS-508): kode `NT-2026-11-0007` 16/22 Bold `#99394E` + lencana (`Draft` abu · `Selesai` hijau · `Dibatalkan` abu); customer 15/20 SemiBold; `8 Nov 2026 · SO-2026-11-0007` (atau `tanpa SO`); kiri `7 ekor · rata-rata 40,0 kg` (atau `2 ekor · bobot belum diisi`); kanan total `280,0 kg` 15/22 Bold (atau `—`).
5. Kaki: `Menampilkan 6 dari 31 nota` / `2 nota sesuai saringan`.
6. **Kosong** (ikon timbangan): `Belum ada nota timbang` / `Nota timbang dibuat otomatis saat sales order di-submit.` · saringan: `Tidak ada nota yang cocok` / `Ubah kata pencarian, status, atau periode.`

---

## AFMS-508 · Detail Nota Timbang

- Artboard: `Detail-Nota-Timbang`, `Detail-Nota-Timbang-Batal`, `Detail-Nota-Timbang-Draft`, `Detail-Nota-Timbang-Penuh`.
- Props: `keadaan` (`selesai|draft|batal`).
- App bar dua baris: `Detail Nota Timbang` / `NT-2026-10-0019`.

1. **Banner sesuai keadaan**:
   - Selesai (putih, ikon centang hijau): `Dibuat otomatis saat sales order **SO-2026-10-0019** di-submit.`
   - Draft (kuning): `**Draft lama.** Input bobot, penyelesaian, dan penghapusan draft dilakukan lewat web.`
   - Batal (merah): `**Nota timbang dibatalkan.** Riwayat bobot ternak yang sudah tercatat tetap tersimpan.`
2. **Kartu utama**: customer 17/24 Bold `#99394E` + chevron (→ 502) + lencana status; tanggal.
3. **Strip 3 kolom**: `Total ekor` · `Total bobot` (`#99394E`) · `Rata-rata bobot` (`—` bila belum ada bobot).
4. Seksi **`RINCIAN PENIMBANGAN`** (kanan `4 ekor`): baris min 56 — nomor urut (lebar 24, abu) · eartag 15/20 SemiBold `#99394E` (→ AFMS-102 Detail Ternak) + jenis (`Jantan Muda`) · kanan bobot 15/20 Bold. Eartag yang tidak ada di database: teks biasa + pil kuning h20 **`tidak terdaftar`** (tidak bisa diketuk). Baris total: `Total 4 ekor · rata-rata 42,5 kg` + `170,0 kg` (17/22 Bold `#99394E`).
5. Seksi **`INFORMASI`**: `Alamat customer` · `PO customer` · `Checker / penimbang` · `Dibuat oleh` · `No. SO` (tautan `#99394E` → 506) · `No. invoice` (tautan + pil status, mis. `Jatuh Tempo` merah → 510) · `No. kwitansi` (tautan + pil, mis. `DP` biru → 512) · `Catatan`.
6. Catatan (hanya Selesai): `Void nota timbang dilakukan lewat web. Nota yang dipakai invoice aktif tidak dapat dibatalkan.`
7. **Bilah bawah**: `Lihat PDF` (primer) → AFMS-015 Penampil Dokumen (jenis *Nota timbang*).

---

## AFMS-521 · Jasa Aqiqah & Pupuk

- Artboard: `Jasa-Pupuk`, `Jasa-Pupuk-Layar`, `Jasa-Pupuk-Pupuk`, `Jasa-Pupuk-Kosong`.
- Props: `jenis` (`aqiqah|pupuk`), `peran` (`finance|management|super-admin`), `keadaan=kosong`.
- App bar dua baris: `Jasa Aqiqah & Pupuk` / `Order baru dibuat lewat Sales Order`; di bawahnya **kontrol segmen** 2 tab: **`Jasa Aqiqah`** · `Pupuk` (mengganti tab mengosongkan kata cari). Bottom nav tampil.

1. **2 kartu sejajar** (kartu tab aktif bergaris 2px — aqiqah `#B84A62`, pupuk `#047857`):
   - `Aqiqah bulan ini` — `Rp 1.050.000` (18/28 Bold `#99394E`) — `2 order · 7 ekor`.
   - `Pupuk bulan ini` — `Rp 1.500.000` (18/28 Bold `#047857`) — `1 order · 100 karung`.
2. **Strip 2 kolom**: `Jumlah order · ekor` (atau `· karung`) → `18 · 63` · `Total sesuai saringan` → `Rp 9.450.000`. Pupuk: `9 · 420` · `Rp 6.300.000`.
3. Kolom cari: `Cari no. SO atau customer…`.
4. **Kartu order** (→ AFMS-506): kode SO `#99394E` + lencana status SO; customer; `13 Nov 2026 · Jasa Potong Aqiqah` (atau `Pupuk Kandang (Kohe)`); kiri `2 ekor × Rp 150.000` · kanan subtotal `Rp 300.000`; **baris kaki** (garis atas): nomor invoice `INV-2026-11-0010` (`#99394E`) + pil `Lunas` — atau teks abu `Belum di-submit, belum ada invoice`.
5. Kaki: `Menampilkan 4 dari 18 order` / `1 order sesuai pencarian`; lalu catatan `Catatan dari sebelum digabung ke Sales Order tetap tersimpan dan bisa dilihat serta dicetak lewat web.`
6. **Kosong** (ikon papan klip): `Belum ada order` / aqiqah `Order jasa potong aqiqah dibuat lewat Sales Order, dihitung per ekor.` · pupuk `Order pupuk dibuat lewat Sales Order, dihitung per karung.` · pencarian: `Tidak ada order yang cocok` / `Ubah kata pencarian.`
7. FAB (bukan untuk `management`): `Order Jasa Aqiqah` / `Order Pupuk` → AFMS-505 dengan sheet Jasa terbuka dan jenis terpilih.

Harga bawaan: Jasa Potong Aqiqah Rp 150.000/ekor · Pupuk Kandang (Kohe) Rp 15.000/karung (ambil dari master harga server, jangan di-hardcode).
