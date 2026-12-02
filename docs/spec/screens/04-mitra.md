# 04 · AFMS-605 · 606 Mitra

> **Halaman kanvas:** `mitra` · **Artboard:** 5 · **Komponen layar unik:** 4  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/14-mitra-web-keluar.md`](../rinci/14-mitra-web-keluar.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `MitraScreen` | 2 | — | ya |
| `MitraDetailScreen` | 1 | — | ya |
| `MitraDetailScreen` (tab Kontrak) | 1 | — | ya |
| `MitraDetailScreen` (tab Ledger) | 1 | — | ya |

## 4.1 `Mitra-Layar` — AFMS-605 · Daftar Mitra · ringkasan dan cari bisa dicoba (Play)

**Android:** `MitraScreen` · `MitraViewModel` · `MitraUiState` · route `mitra`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Mitra-Layar` | 605 · Daftar Mitra · ringkasan dan cari bisa dicoba (Play) | — | nMitra: 3; nTernak: 107; vKewajiban: Rp 59.950.000 |
| `Mitra-Kosong` | 605 · Keadaan kosong | keadaan=kosong | nMitra: 0; nTernak: 0; vKewajiban: Rp 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Mitra**
- _Area:_ Ringkasan mitra
  Jumlah mitra
  {{nMitra}}
  Ternak di stok
  {{nTernak}}
  Kewajiban
  {{vKewajiban}}
  - [Input] input type=`text` placeholder=`Cari nama mitra atau PIC…` aria-label=`Cari nama mitra atau PIC`
  - _Ulang:_ `{{ daftar }} as o`
  - [Tombol] {{ o.nama }} {{ o.status }} PIC {{ o.pic }} · {{ o.skema }} {{ o.ternak }} {{ o.kewajiban }}
  Belum ada mitra
  Mitra ditambahkan dari website AFMS. Di HP, daftar ini hanya untuk dibaca.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = kosong ? []
```
```js
const STATUS = { Aktif: ['#ECFDF5', '#047857'], Lunas: ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Mitra-Layar.dc.html`_

---

## 4.2 `Mitra-Detail` — AFMS-606 · Detail Mitra · ternak aktif

**Android:** `MitraDetailScreen` · `MitraDetailViewModel` · `MitraDetailUiState` · route `mitra_detail/{id}`  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Mitra-Detail` | 606 · Detail Mitra · ternak aktif | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pak Hadi Susanto**
  Bagi hasil · PIC Hadi
  - [Tombol] Ternak _(tab)_
  - [Tombol] Kontrak _(tab)_
  - [Tombol] Ledger _(tab)_
- _Area:_ Posisi mitra
  Masih di stok
  42 ekor
  Mati
  1 ekor
  Total bobot
  3.240 kg
  Saldo kewajiban
  Rp 18.750.000
- **Ternak aktif**
  DMB-0142
  Kandang 2
  Masuk 2 Sep 2026 · bobot terakhir 78,4 kg
  DMB-0151
  Kandang 2
  Masuk 2 Sep 2026 · bobot terakhir 81,0 kg
  DMB-0163
  Kandang 2
  Masuk 9 Sep 2026 · bobot terakhir 74,2 kg
  Hanya baca. Tambah mitra, kontrak, klaim, dan settlement tetap dikerjakan di website.

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/Mitra-Detail.dc.html`_

---

## 4.3 `Mitra-Kontrak` — AFMS-606 · Detail Mitra · tab Kontrak

**Android:** bukan layar terpisah — **tab `Kontrak`** dari `MitraDetailScreen` (`MitraDetailUiState.tab`), rute `mitra_detail/{id}`.  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Mitra-Kontrak` | 606 · Detail Mitra · tab Kontrak | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pak Hadi Susanto**
  Bagi hasil · PIC Hadi
  - [Tombol] Ternak _(tab)_
  - [Tombol] Kontrak _(tab)_
  - [Tombol] Ledger _(tab)_
  KTR-2026-0007
  Aktif
  Bagi hasil 60 : 40 · 1 Sep – 31 Des 2026
  Ternak: 42 ekor · Kandang 2
  KTR-2026-0002
  Selesai
  Bagi hasil 60 : 40 · 1 Mar – 31 Ags 2026
  Ternak: 30 ekor (semua sudah keluar)
  Hanya baca. Kontrak baru dan perubahan klaim dilakukan di website. Angka contoh.

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/Mitra-Kontrak.dc.html`_

---

## 4.4 `Mitra-Ledger` — AFMS-606 · Detail Mitra · tab Ledger

**Android:** bukan layar terpisah — **tab `Ledger`** dari `MitraDetailScreen` (`MitraDetailUiState.tab`), rute `mitra_detail/{id}`.  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Mitra-Ledger` | 606 · Detail Mitra · tab Ledger | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pak Hadi Susanto**
  Bagi hasil · PIC Hadi
  - [Tombol] Ternak _(tab)_
  - [Tombol] Kontrak _(tab)_
  - [Tombol] Ledger _(tab)_
- _Area:_ Saldo kewajiban
  Saldo kewajiban saat ini
  Rp 18.750.000
  Dari 3 transaksi terakhir
- **Mutasi**
  Bagi hasil siklus Oktober
  + Rp 4.200.000
  2 Nov 2026 · saldo Rp 18.750.000
  Pembayaran sebagian
  − Rp 3.000.000
  28 Okt 2026 · saldo Rp 14.550.000
  Pembelian ternak tambahan
  + Rp 6.000.000
  15 Okt 2026 · saldo Rp 17.550.000
  Hanya baca. Settlement dan pembayaran dilakukan di website. Angka contoh.

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/Mitra-Ledger.dc.html`_

---
