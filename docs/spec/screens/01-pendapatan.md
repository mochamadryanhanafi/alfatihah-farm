# 01 · AFMS-603 Pendapatan

> **Halaman kanvas:** `pendapatan` · **Artboard:** 2 · **Komponen layar unik:** 1  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/11-keuangan.md`](../rinci/11-keuangan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `PendapatanScreen` | 2 | — | ya |

## 1.1 `Main` — AFMS-603 · Layar pertama (Play)

**Android:** `PendapatanScreen` · `PendapatanViewModel` · `PendapatanUiState` · route `pendapatan`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan, tahun}; `status` ∈ {semua, posted, void}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Main` | 603 · Layar pertama (Play) | — | vTotal: Rp 7.200.000; nPosted: 3; hitung: Menampilkan 3 pendapatan; nihilJudul: Tidak ada pendapatan pada saringan ini; nihilKet: Ubah periode, status, atau kata pencarian. |
| `Pendapatan-Kosong` | 603 · Keadaan kosong | keadaan=kosong, periode=bulan, status=semua | vTotal: Rp 0; nPosted: 0; hitung: Menampilkan 0 pendapatan; nihilJudul: Belum ada pendapatan; nihilKet: Pendapatan tercatat otomatis saat invoice penjualan diposti… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pendapatan**
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Total pendapatan terposting
  Total pendapatan
  {{vTotal}}
  {{nPosted}} transaksi terposting
  - [Input] input type=`text` placeholder=`Cari nomor, customer, atau invoice…` aria-label=`Cari nomor, customer, atau invoice`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as o`
  - [Tombol] {{ o.kode }} {{ o.status }} {{ o.customer }} {{ o.total }} {{ o.tanggal }} · {{ o.isi }} Sumber: {{ o.sumber }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada pendapatan pada saringan ini
- Pendapatan tercatat otomatis saat invoice penjualan diposting. Buat sales order untuk memulainya.
- Ubah periode, status, atau kata pencarian.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = { posted: ['Terposting', '#ECFDF5', '#047857'], void: ['Dibatalkan', '#F3F4F6', '#374151'] }
```
```js
const DATA = kosong ? []
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Main.dc.html`_

---
