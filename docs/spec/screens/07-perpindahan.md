# 07 · AFMS-707 · 708 Perpindahan ABK

> **Halaman kanvas:** `perpindahan` · **Artboard:** 3 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/13-tim-kandang.md`](../rinci/13-tim-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `PerpindahanScreen` | 2 | manajer | ya |
| `PerpindahanFormScreen` | 1 | — | — |

## 7.1 `Perpindahan-Layar` — AFMS-707 · Riwayat perpindahan · cari dan kartu bisa dicoba (Play)

**Android:** `PerpindahanScreen` · `PerpindahanViewModel` · `PerpindahanUiState` · route `perpindahan`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, kosong}; `peran` ∈ {manajer, staff}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Perpindahan-Layar` | 707 · Riwayat perpindahan · cari dan kartu bisa dicoba (Play) | — | nBulan: 4; ketBulan: Dari 3 ABK yang berpindah |
| `Perpindahan-Kosong` | 707 · Keadaan kosong | keadaan=kosong, peran=manajer | nBulan: 0; ketBulan: Belum ada perpindahan bulan ini |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Perpindahan ABK**
- _Area:_ Ringkasan perpindahan
  Perpindahan bulan ini
  {{nBulan}}
  {{ketBulan}}
  - [Input] input type=`text` placeholder=`Cari nama ABK atau kandang…` aria-label=`Cari nama ABK atau kandang`
  - _Ulang:_ `{{ daftar }} as o`
  {{ o.nama }}
  {{ o.tanggal }}
  {{ o.jenis }}
  {{ o.asal }}
  →
  {{ o.tujuan }}
  Shift tujuan: {{ o.shift }}
  {{ o.alasan }}
  Belum ada perpindahan
  Perpindahan dicatat saat ABK pindah kandang, blok, atau shift. Riwayatnya muncul di sini.
  - [Tombol] Catat Perpindahan

### Aturan & pesan (terdeteksi dari prototipe)

- Belum ada perpindahan bulan ini

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = kosong ? []
```

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Perpindahan-Layar.dc.html`_

---

## 7.2 `Perpindahan-Form` — AFMS-708 · Catat Perpindahan ABK · form utuh

**Android:** `PerpindahanFormScreen` · `PerpindahanFormViewModel` · `PerpindahanFormUiState` · route `perpindahan_form`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Perpindahan-Form` | 708 · Catat Perpindahan ABK · form utuh | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Perpindahan**
  ABK
  *
  - [Tombol] Agus Setiawan
  Penempatan saat ini (otomatis)
  Kandang 2 · Blok A1 · Shift Pagi
- **Tujuan**
  Kandang
  - [Tombol] Kandang 1
  Blok
  - [Tombol] Blok B2
  Shift
  - [Tombol] Pagi _(radio)_
  - [Tombol] Siang _(radio)_
  - [Tombol] Malam _(radio)_
  Tanggal efektif
  - [Tombol] 18 Nov 2026
  Alasan
  *
  - [Input] textarea placeholder=`Misalnya: rotasi kandang mingguan` id=`p-alasan`
  Penempatan berubah mulai tanggal efektif. Riwayat perpindahan tidak bisa dihapus dari HP.
  - [Tombol] Simpan Perpindahan

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`

_File referensi: `prototype-src/Perpindahan-Form.dc.html`_

---
