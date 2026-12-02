# 33 · AFMS-511 · 512 Kwitansi

> **Halaman kanvas:** `kwitansi` · **Artboard:** 8 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/10-penjualan-tagihan-kirim.md`](../rinci/10-penjualan-tagihan-kirim.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KwitansiScreen` | 3 | — | ya |
| `DetailKwitansiScreen` | 5 | finance | — |

## 33.1 `Kwitansi` — AFMS-511 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play)

**Android:** `KwitansiScreen` · `KwitansiViewModel` · `KwitansiUiState` · route `kwitansi`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `status` ∈ {semua, belum, dp, lunas, batal}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Kwitansi-Layar` | 511 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play) | periode=semua, status=semua, keadaan=normal | nKwitansi: 42; vNominal: Rp 312.400.000; vLunas: Rp 276.850.000; hitung: Menampilkan 9 dari 42 kwitansi; nihilJudul: Tidak ada kwitansi yang cocok; nihilKet: Ubah kata pencarian, status, atau periode. |
| `Kwitansi` | 511 · Seluruh isi · semua periode | — | (sama dengan varian pertama) |
| `Kwitansi-Kosong` | 511 · Belum ada kwitansi | periode=semua, status=semua, keadaan=kosong | nKwitansi: 0; vNominal: Rp 0; vLunas: Rp 0; hitung: Menampilkan 0 dari 0 kwitansi; nihilJudul: Belum ada kwitansi; nihilKet: Kwitansi mengikuti sales order dan pembayaran, dan dibuat o… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Kwitansi**
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan sesuai saringan
  Kwitansi
  {{nKwitansi}}
  Total nominal
  {{vNominal}}
  Lunas
  {{vLunas}}
  - [Input] input type=`text` placeholder=`Cari nomor, nama, atau invoice…` aria-label=`Cari nomor, nama, atau invoice`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as k`
  - [Tombol] {{ k.kode }} {{ k.status }} {{ k.dari }} {{ k.tanggal }} · {{ k.invoice }} dicetak {{ k.cetak }}× {{ k.nominal }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada kwitansi yang cocok
- Kwitansi mengikuti sales order dan pembayaran, dan dibuat otomatis saat sales order di-submit.
- Ubah kata pencarian, status, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = { belum: ['Belum Lunas', '#FFFBEB', '#B45309'], dp: ['DP', '#F0F9FF', '#0369A1'], lunas: ['Lunas', '#ECFDF5', '#047857'], batal: ['Dibatalkan', '#F3F4F6', '#374151'] }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { semua: [42, 312400000, 276850000], bulan: [11, 64750000, 37800000] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Kwitansi.dc.html`_

---

## 33.2 `Detail-Kwitansi` — AFMS-512 · Layar pertama · DP (Play untuk gulir)

**Android:** `DetailKwitansiScreen` · `DetailKwitansiViewModel` · `DetailKwitansiUiState` · route `detail_kwitansi/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {dp, lunas, belum, void}; `peran` ∈ {finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Kwitansi` | 512 · Layar pertama · DP (Play untuk gulir) | — | kode: KW-2026-10-0019; dari: Aqiqah Berkah; status: DP; nominal: Rp 8.600.000; terbilang: delapan juta enam ratus ribu rupiah; untuk: Pembayaran Invoice INV-2026-10-0019 (Jantan Muda) |
| `Detail-Kwitansi-Penuh` | 512 · Seluruh isi · DP | keadaan=dp, peran=finance | (sama dengan varian pertama) |
| `Detail-Kwitansi-Lunas` | 512 · Lunas | keadaan=lunas, peran=finance | kode: KW-2026-11-0002; dari: Catering Amanah; status: Lunas; nominal: Rp 12.500.000; terbilang: dua belas juta lima ratus ribu rupiah; untuk: Pembayaran Invoice INV-2026-11-0002 (Jantan Dugul) |
| `Detail-Kwitansi-Belum` | 512 · Belum Lunas · belum ada pembayaran | keadaan=belum, peran=finance | kode: KW-2026-11-0009; dari: RM Sate Barokah; status: Belum Lunas; nominal: Rp 3.200.000; terbilang: tiga juta dua ratus ribu rupiah; untuk: Pembayaran Invoice INV-2026-11-0009 (Daging Domba Potong) |
| `Detail-Kwitansi-Void` | 512 · Dibatalkan | keadaan=void, peran=finance | kode: KW-2026-11-0005; dari: Bapak Hendra; status: Dibatalkan; nominal: Rp 2.750.000; coret: line-through; terbilang: dua juta tujuh ratus lima puluh ribu rupiah |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Kwitansi**
  {{kode}}
  {{status}}.
  Sudah dibayar {{vBayar}}, sisa {{vSisa}}. Kwitansi menjadi Lunas otomatis setelah invoice dibayar penuh.
  Dibatalkan.
  Kwitansi tidak berlaku.
  Telah diterima dari
  {{status}}
  {{dari}}
  Nominal kwitansi
  {{nominal}}
  Terbilang: {{terbilang}}
  Untuk pembayaran:
  {{untuk}}
- _Area:_ Ringkasan
  Sudah dibayar
  {{vBayar}}
  Sisa
  {{vSisa}}
  Dicetak
  {{cetak}}×
- **Pembayaran**
  - _Ulang:_ `{{ bayar }} as b`
  - [Tombol] {{ b.kode }} {{ b.ket }} {{ b.nominal }}
  Belum ada pembayaran.
- **Referensi**
  - _Ulang:_ `{{ referensi }} as r`
  {{ r.label }}
  {{ r.nilai }}
  {{ r.pil }}
  Isi kwitansi diambil dari invoice, pembayaran, data customer, dan pengaturan. Pratinjau cetaknya ada di Lihat PDF.
  - [Tombol] Lihat PDF
  - [Tombol] Catat Pembayaran

### Aturan & pesan (terdeteksi dari prototipe)

- Otomatis dari sales order

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const TON = { hijau: ['#ECFDF5', '#047857'], biru: ['#F0F9FF', '#0369A1'], kuning: ['#FFFBEB', '#B45309'], merah: ['#FEF2F2', '#B91C1C'], netral: ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Kwitansi.dc.html`_

---
