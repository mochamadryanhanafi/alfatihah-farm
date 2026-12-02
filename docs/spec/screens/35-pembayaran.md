# 35 · AFMS-516 · 517 · 518 Pembayaran

> **Halaman kanvas:** `pembayaran` · **Artboard:** 14 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/10-penjualan-tagihan-kirim.md`](../rinci/10-penjualan-tagihan-kirim.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `CatatPembayaranScreen` | 6 | — | — |
| `PembayaranScreen` | 4 | finance, management | ya |
| `DetailPembayaranScreen` | 4 | finance | — |

## 35.1 `Catat-Pembayaran` — AFMS-517 · Dari Aksi Cepat · kosong · pilih invoice, nominal, metode, bukti bisa dicoba (…

**Android:** `CatatPembayaranScreen` · `CatatPembayaranViewModel` · `CatatPembayaranUiState` · route `catat_pembayaran?invoiceId=`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, sebagian, lebih, salah}; `lapisan` ∈ {none, invoice}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Pembayaran` | 517 · Dari Aksi Cepat · kosong · pilih invoice, nominal, metode, bukti bisa dic… | — | invJudul: Pilih invoice; vSisa: Rp 0; ketNominal: Pelunasan. Invoice menjadi Lunas. |
| `Catat-Pembayaran-Pilih` | 517 · Sheet Pilih Invoice | keadaan=awal, lapisan=invoice | (sama dengan varian pertama) |
| `Catat-Pembayaran-Terisi` | 517 · Seluruh isi · dari Detail Invoice · pelunasan | keadaan=terisi | invJudul: INV-2026-10-0019; invKet: Aqiqah Berkah · jatuh tempo 6 Nov 2026; vTotal: Rp 8.600.000; vBayar: Rp 3.000.000; vSisa: Rp 5.600.000; nominal: 5.600.000 |
| `Catat-Pembayaran-Sebagian` | 517 · Pembayaran sebagian | keadaan=sebagian | invJudul: INV-2026-10-0019; invKet: Aqiqah Berkah · jatuh tempo 6 Nov 2026; vTotal: Rp 8.600.000; vBayar: Rp 3.000.000; vSisa: Rp 5.600.000; nominal: 2.000.000 |
| `Catat-Pembayaran-Lebih` | 517 · Kelebihan bayar | keadaan=lebih | invJudul: INV-2026-10-0019; invKet: Aqiqah Berkah · jatuh tempo 6 Nov 2026; vTotal: Rp 8.600.000; vBayar: Rp 3.000.000; vSisa: Rp 5.600.000; nominal: 6.000.000 |
| `Catat-Pembayaran-Salah` | 517 · Invoice dan nominal belum diisi | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Pembayaran**
- **1. Invoice yang Dibayar**
  No. invoice
  - [Tombol] {{invJudul}} {{invKet}} _(aksi: bukaInvoice)_
  - ⚠ _Pesan:_ Invoice wajib dipilih.
  Hanya invoice Belum Lunas atau Dibayar Sebagian.
- _Area:_ Ringkasan invoice
  Total invoice
  {{vTotal}}
  Sudah dibayar
  {{vBayar}}
  Sisa tagihan
  {{vSisa}}
- **2. Detail Pembayaran**
  Nominal
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`b-nominal`
  - [Tombol] Lunasi {{vSisa}} _(aksi: isiLunas)_
  - [Tombol] 50% _(aksi: isiSetengah)_
  - ⚠ _Pesan:_ Nominal wajib diisi, lebih dari 0.
  {{ketNominal}}
  Tanggal bayar
  - [Tombol] Hari ini · 13 Nov 2026
  Metode
  - _Ulang:_ `{{ metode }} as m`
  - [Tombol] {{ m.nama }} _(radio, aksi: m.ganti)_
  Rekening tujuan / bank
  (opsional)
  - [Input] input type=`text` placeholder=`mis. BRI a.n. CV Alfatihah Farm` id=`b-rekening`
  No. referensi / bukti transfer
  (opsional)
  - [Input] input type=`text` id=`b-ref`
  Bukti pembayaran
  (opsional)
  - [Tombol] Kamera _(aksi: lampirkan)_
  - [Tombol] Galeri / berkas _(aksi: lampirkan)_
  bukti-transfer-131126.jpg
  1,2 MB
  - [Tombol] Hapus bukti _(aksi: lepasBukti)_
  JPG, PNG, atau PDF, maksimal 5 MB.
  Catatan
  (opsional)
  - [Input] input type=`text` id=`b-catatan`
  Diterima oleh
  Sarah Wulandari
  . Kwitansi invoice diperbarui otomatis dan menjadi Lunas saat pembayaran penuh.
  - [Tombol] Simpan Pembayaran
- _Sheet/Dialog:_ **dialog**
- **Pilih Invoice**
  5 invoice belum lunas · jatuh tempo terdekat di atas
  - [Tombol] Tutup _(aksi: tutup)_
  - [Input] input type=`text` placeholder=`Cari nomor atau customer…` aria-label=`Cari nomor atau customer`
  - _Ulang:_ `{{ pilihan }} as p`
  - [Tombol] {{ p.kode }} {{ p.customer }} · {{ p.tempo }} sisa {{ p.sisa }} _(aksi: p.pilih)_

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const INVOICE = [
      ['INV-2026-10-0019', 'Aqiqah Berkah', 8600000, 3000000, 'jatuh tempo 6 Nov 2026', true],
      ['INV-2026-11-0004', 'RM Sate Barokah', 4200000, 0, 'jatuh tempo 10 Nov 2026', true],
      ['INV-2026-11-0009', 'RM Sate Barokah', 3200000, 0, 'tempo 19 Nov 2026', false],
      ['INV-2026-11-0006', 'CV Daging Segar Jogja', 2800000, 0, 'tempo 21 Nov 2026', false],
      ['INV-2026-11-0007', 'Yayasan Dompet Peduli', 14000000, 8300000, 'tempo 8 Des 2026', false]
    ]
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Catat-Pembayaran.dc.html`_

---

## 35.2 `Pembayaran` — AFMS-516 · Layar pertama · periode, cari, dan chip metode bisa dicoba (Play)

**Android:** `PembayaranScreen` · `PembayaranViewModel` · `PembayaranUiState` · route `pembayaran`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `metode` ∈ {semua, tunai, transfer, qris, giro, lain}; `peran` ∈ {finance, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pembayaran-Layar` | 516 · Layar pertama · periode, cari, dan chip metode bisa dicoba (Play) | periode=semua, metode=semua, peran=finance, keadaan=normal | nTransaksi: 52; vDiterima: Rp 290.900.000; hitung: Menampilkan 8 dari 52 transaksi; nihilJudul: Tidak ada pembayaran yang cocok; nihilKet: Ubah kata pencarian, metode, atau periode. |
| `Pembayaran` | 516 · Seluruh isi · semua periode | — | (sama dengan varian pertama) |
| `Pembayaran-Management` | 516 · CEO / Management · Bulan Ini · tanpa tombol catat | periode=bulan, metode=semua, peran=management, keadaan=norm… | nTransaksi: 8; vDiterima: Rp 38.250.000; daftar: 6 item (BAYAR-2026-11-0008, BAYAR-2026-11-0007, BAYAR-2026-…; hitung: Menampilkan 6 dari 8 transaksi |
| `Pembayaran-Kosong` | 516 · Belum ada pembayaran | periode=semua, metode=semua, peran=finance, keadaan=kosong | nTransaksi: 0; vDiterima: Rp 0; hitung: Menampilkan 0 dari 0 transaksi; nihilJudul: Belum ada pembayaran; nihilKet: Pembayaran customer muncul di sini setelah dicatat. |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pembayaran**
  - [Tombol] Saring customer dan status
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan
  Jumlah transaksi
  {{nTransaksi}}
  Total diterima
  {{vDiterima}}
  Pembayaran yang dibatalkan tidak dihitung.
  - [Input] input type=`text` placeholder=`Cari nomor, invoice, atau referensi…` aria-label=`Cari nomor, invoice, atau referensi`
  - _Ulang:_ `{{ metodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as p`
  - [Tombol] {{ p.customer }} {{ p.nominal }} {{ p.kode }} · {{ p.tanggal }} {{ p.metode }} · {{ p.invoice }} Dibatalkan
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] Catat Pembayaran

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada pembayaran yang cocok
- Ubah kata pencarian, metode, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NAMA = { tunai: 'Tunai', transfer: 'Transfer Bank', qris: 'QRIS', giro: 'Giro/Cek', lain: 'Lainnya' }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { semua: [52, 290900000], bulan: [8, 38250000] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Pembayaran.dc.html`_

---

## 35.3 `Detail-Pembayaran` — AFMS-518 · Layar pertama · pembayaran sebagian (Play untuk gulir)

**Android:** `DetailPembayaranScreen` · `DetailPembayaranViewModel` · `DetailPembayaranUiState` · route `detail_pembayaran/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {sebagian, baru, void}; `peran` ∈ {finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Pembayaran` | 518 · Layar pertama · pembayaran sebagian (Play untuk gulir) | — | kode: BAYAR-2026-11-0006; nominal: Rp 8.300.000; customer: Yayasan Dompet Peduli; tanggal: 10 Nov 2026; metode: Transfer Bank; terbilang: delapan juta tiga ratus ribu rupiah |
| `Detail-Pembayaran-Penuh` | 518 · Seluruh isi · pembayaran sebagian | keadaan=sebagian, peran=finance | (sama dengan varian pertama) |
| `Detail-Pembayaran-Baru` | 518 · Baru disimpan · pelunasan | keadaan=baru, peran=finance | kode: BAYAR-2026-11-0009; nominal: Rp 5.600.000; customer: Aqiqah Berkah; tanggal: 13 Nov 2026; terbilang: lima juta enam ratus ribu rupiah; berkas: bukti-transfer-131126.jpg |
| `Detail-Pembayaran-Void` | 518 · Dibatalkan (void) | keadaan=void, peran=finance | kode: BAYAR-2026-11-0004; nominal: Rp 2.750.000; coret: line-through; customer: Bapak Hendra; tanggal: 6 Nov 2026; metode: QRIS |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Pembayaran**
  {{kode}}
  - ⚠ _Pesan:_ Pembayaran tersimpan. Kwitansi {{kwitansi}} menjadi {{statusKwitansi}} . Status invoice: {{statusInvoice}} .
  Dibatalkan.
  Alasan: salah pilih invoice. Nominal ini tidak dihitung sebagai pembayaran.
  Nominal diterima
  Dibatalkan
  {{nominal}}
  {{customer}}
  {{tanggal}} · {{metode}}
  Terbilang: {{terbilang}}
- **Rincian**
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Bukti Bayar**
  - [Tombol] {{berkas}} Ketuk untuk melihat
  Tidak ada bukti yang dilampirkan.
- **Kwitansi**
  - [Tombol] {{kwitansi}} {{statusKwitansi}}
- **Invoice Terkait**
  - [Tombol] {{invoice}} {{statusInvoice}}
  - _Ulang:_ `{{ tagihan }} as t`
  {{ t.label }}
  {{ t.nilai }}
  - [Tombol] Catat pembayaran berikutnya
  Void pembayaran dilakukan lewat web.
  - [Tombol] Lihat Kwitansi (PDF)

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const TON = { hijau: ['#ECFDF5', '#047857'], biru: ['#F0F9FF', '#0369A1'], netral: ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Pembayaran.dc.html`_

---
