# 32 · AFMS-509 · 510 Invoice

> **Halaman kanvas:** `invoice` · **Artboard:** 10 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/10-penjualan-tagihan-kirim.md`](../rinci/10-penjualan-tagihan-kirim.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `DetailInvoiceScreen` | 6 | finance, management | — |
| `InvoiceScreen` | 4 | — | ya |

## 32.1 `Detail-Invoice` — AFMS-510 · Layar pertama · jatuh tempo, dibayar sebagian (Play untuk gulir)

**Android:** `DetailInvoiceScreen` · `DetailInvoiceViewModel` · `DetailInvoiceUiState` · route `detail_invoice/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {jatuh-tempo, lunas, belum-bayar, dibatalkan}; `peran` ∈ {finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Invoice` | 510 · Layar pertama · jatuh tempo, dibayar sebagian (Play untuk gulir) | — | kode: INV-2026-10-0019; customer: Aqiqah Berkah; status: Jatuh Tempo; sisa: Rp 5.600.000; terbayar: Rp 3.000.000; total: Rp 8.600.000 |
| `Detail-Invoice-Penuh` | 510 · Seluruh isi · jatuh tempo | keadaan=jatuh-tempo, peran=finance | (sama dengan varian pertama) |
| `Detail-Invoice-Lunas` | 510 · Lunas | keadaan=lunas, peran=finance | kode: INV-2026-11-0002; customer: Catering Amanah; status: Lunas; sisa: Rp 0; terbayar: Rp 12.500.000; total: Rp 12.500.000 |
| `Detail-Invoice-Belum-Bayar` | 510 · Belum Lunas · belum ada pembayaran | keadaan=belum-bayar, peran=finance | kode: INV-2026-11-0009; customer: RM Sate Barokah; status: Belum Lunas; sisa: Rp 3.200.000; terbayar: Rp 0; total: Rp 3.200.000 |
| `Detail-Invoice-Dibatalkan` | 510 · Dibatalkan | keadaan=dibatalkan, peran=finance | kode: INV-2026-11-0009; customer: RM Sate Barokah; status: Dibatalkan; sisa: Rp 0; terbayar: Rp 0; total: Rp 3.200.000 |
| `Detail-Invoice-Management` | 510 · CEO / Management · hanya melihat | keadaan=jatuh-tempo, peran=management | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Invoice**
  {{kode}}
  - [Tombol] {{customer}}
  {{status}}
  Sisa tagihan
  {{sisa}}
  Terbayar
  {{terbayar}}
  dari {{total}}
  - ⚠ _Pesan:_ Invoice melewati jatuh tempo ({{tempo}}), terlambat {{telat}} hari . Sisa tagihan {{sisa}}.
  Dibatalkan
  oleh Sarah Wulandari pada 12 Nov 2026 16.40. Alasan: salah input jumlah.
- _Area:_ Ringkasan
  Tanggal
  {{tanggal}}
  Jatuh tempo
  {{tempo}}
  Termin
  {{termin}}
- **Item**
  {{nItem}} baris
  - _Ulang:_ `{{ item }} as i`
  {{ i.nama }}
  {{ i.ket }}
  {{ i.jumlah }}
  - _Ulang:_ `{{ rekap }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Terbilang: {{terbilang}}
- **Riwayat Pembayaran**
  - _Ulang:_ `{{ bayar }} as b`
  - [Tombol] {{ b.kode }} {{ b.ket }} {{ b.kwitansi }} {{ b.nominal }}
  Belum ada pembayaran.
- **Informasi**
  - _Ulang:_ `{{ info }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Dokumen Terkait**
  - _Ulang:_ `{{ dokumen }} as d`
  - [Tombol] {{ d.jenis }} {{ d.kode }} {{ d.status }}
  Kwitansi dibuat otomatis dari sales order dan menjadi Lunas setelah invoice dibayar penuh. Ubah, revisi, dan void invoice dilakukan lewat web.
  - [Tombol] Lihat PDF
  - [Tombol] Catat Pembayaran

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      telat: ['Jatuh Tempo', '#FEF2F2', '#B91C1C'], lunas: ['Lunas', '#ECFDF5', '#047857'],
      belum: ['Belum Lunas', '#FFFBEB', '#B45309'], batal: ['Dibatalkan', '#F3F4F6', '#374151']
    }
```
```js
const TON = { hijau: ['#ECFDF5', '#047857'], biru: ['#F0F9FF', '#0369A1'], kuning: ['#FFFBEB', '#B45309'], netral: ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Invoice.dc.html`_

---

## 32.2 `Invoice` — AFMS-509 · Layar pertama · periode, cari, status, dan kotak Sisa piutang bisa dicoba (Pla…

**Android:** `InvoiceScreen` · `InvoiceViewModel` · `InvoiceUiState` · route `invoice`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `status` ∈ {semua, belum, sebagian, telat, lunas, batal}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Invoice-Layar` | 509 · Layar pertama · periode, cari, status, dan kotak Sisa piutang bisa dicoba… | periode=semua, status=semua, keadaan=normal | nInvoice: 42; vTotal: Rp 312.400.000; vBayar: Rp 290.900.000; vSisa: Rp 21.500.000; hitung: Menampilkan 10 dari 42 invoice; nihilJudul: Tidak ada invoice yang cocok |
| `Invoice` | 509 · Seluruh isi · semua periode | — | (sama dengan varian pertama) |
| `Invoice-Jatuh-Tempo` | 509 · Chip Jatuh Tempo | periode=semua, status=telat, keadaan=normal | nInvoice: 2; vTotal: Rp 12.800.000; vBayar: Rp 3.000.000; vSisa: Rp 9.800.000; daftar: 2 item (INV-2026-11-0004, INV-2026-10-0019); hitung: 2 invoice sesuai saringan |
| `Invoice-Kosong` | 509 · Belum ada invoice | periode=semua, status=semua, keadaan=kosong | nInvoice: 0; vTotal: Rp 0; vBayar: Rp 0; vSisa: Rp 0; hitung: Menampilkan 0 dari 0 invoice; nihilJudul: Belum ada invoice |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Invoice**
  - [Tombol] Saring customer
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Jumlah invoice
  {{nInvoice}}
  Total tagihan
  {{vTotal}}
  Terbayar
  {{vBayar}}
  - [Tombol] Sisa piutang {{vSisa}} Ketuk: lihat yang jatuh tempo _(aksi: lihatTelat)_
  - [Input] input type=`text` placeholder=`Cari nomor, customer, atau PO…` aria-label=`Cari nomor, customer, atau PO`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as v`
  - [Tombol] {{ v.kode }} {{ v.status }} {{ v.customer }} {{ v.tanggal }} · jatuh tempo {{ v.tempo }} Total {{ v.total }} {{ v.sisa }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada invoice yang cocok
- Invoice dibuat otomatis saat Sales Order di-submit.
- Ubah kata pencarian, status, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      belum: ['Belum Lunas', '#FFFBEB', '#B45309'], sebagian: ['Dibayar Sebagian', '#F0F9FF', '#0369A1'],
      telat: ['Jatuh Tempo', '#FEF2F2', '#B91C1C'], lunas: ['Lunas', '#ECFDF5', '#047857'], batal: ['Dibatalkan', '#F3F4F6', '#374151']
    }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { semua: [42, 312400000, 290900000, 21500000], bulan: [11, 64750000, 48850000, 15900000] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Invoice.dc.html`_

---
