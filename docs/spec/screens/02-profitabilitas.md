# 02 · AFMS-604 Profitabilitas

> **Halaman kanvas:** `profitabilitas` · **Artboard:** 2 · **Komponen layar unik:** 1  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/11-keuangan.md`](../rinci/11-keuangan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `ProfitabilitasScreen` | 2 | — | ya |

## 2.1 `Profitabilitas-Layar` — AFMS-604 · Layar pertama (Play)

**Android:** `ProfitabilitasScreen` · `ProfitabilitasViewModel` · `ProfitabilitasUiState` · route `profitabilitas`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan, tahun}; `tampilan` ∈ {kandang, produk}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Profitabilitas-Layar` | 604 · Layar pertama (Play) | — | kPendapatan: Rp 64.750.000; kBiaya: Rp 43.350.000; kProfit: Rp 21.400.000; kMargin: 33,1%; catatan: Hanya baca. Cetak atau PDF lewat website AFMS atau Laporan … |
| `Profitabilitas-Kosong` | 604 · Keadaan kosong | keadaan=kosong, periode=bulan, tampilan=kandang | kPendapatan: Rp 0; kBiaya: Rp 0; kProfit: Rp 0; kMargin: — |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Profitabilitas**
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan laba
  Pendapatan
  {{kPendapatan}}
  Total biaya
  {{kBiaya}}
  Profit
  {{kProfit}}
  Margin
  {{kMargin}}
  - [Tombol] Kandang _(tab, aksi: tabKandang)_
  - [Tombol] Produk _(tab, aksi: tabProduk)_
  - _Ulang:_ `{{ daftar }} as o`
  {{ o.nama }}
  {{ o.ekor }}
  Pendapatan
  {{ o.pendapatan }}
  Biaya
  {{ o.biaya }}
  Profit
  {{ o.profit }}
  Margin {{ o.margin }}
  {{catatan}}
  Belum ada data laba pada periode ini
  Profit dihitung dari pendapatan dan biaya yang sudah terposting. Catat transaksi dulu agar laba bisa dilihat.

### Aturan & pesan (terdeteksi dari prototipe)

- Hanya baca. Cetak atau PDF lewat website AFMS atau Laporan Laba Rugi.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const KANDANG = [
      ['Kandang 1', '84 ekor', 24800000, 15120000],
      ['Kandang 2', '62 ekor', 18950000, 14230000],
      ['Kandang 3', '45 ekor', 13000000, 9400000],
      ['Tanpa kandang (umum)', '—', 8000000, 4600000]
    ]
```
```js
const PRODUK = [
      ['Hewan hidup', '—', 40000000, 27450000],
      ['Karkas', '—', 12350000, 8200000],
      ['Daging potong', '—', 8400000, 5700000],
      ['Jasa aqiqah & pupuk', '—', 4000000, 2000000]
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Profitabilitas-Layar.dc.html`_

---
