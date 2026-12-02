# 26 · AFMS-405 · 406 Karkas

> **Halaman kanvas:** `karkas` · **Artboard:** 6 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/07-pemotongan-karkas.md`](../rinci/07-pemotongan-karkas.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KarkasScreen` | 4 | — | ya |
| `DetailKarkasScreen` | 2 | — | — |

## 26.1 `Karkas` — AFMS-405 · Layar pertama · cari dan chip bisa dicoba (Play)

**Android:** `KarkasScreen` · `KarkasViewModel` · `KarkasUiState` · route `karkas`  
**Parameter/varian yang didukung prototipe:** `status` ∈ {semua, fresh, tersimpan}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Karkas-Layar` | 405 · Layar pertama · cari dan chip bisa dicoba (Play) | status=semua, keadaan=normal | nStok: 4 ekor; nBobot: 86,1 kg; nBelum: 2; keterangan: Menampilkan 7 karkas |
| `Karkas` | 405 · Seluruh isi | — | (sama dengan varian pertama) |
| `Karkas-Fresh` | 405 · Chip Fresh · belum masuk cold storage | status=fresh, keadaan=normal | daftar: 2 item (); keterangan: Menampilkan 2 karkas |
| `Karkas-Kosong` | 405 · Belum ada karkas | status=semua, keadaan=kosong | nBobot: 0 kg; nBelum: 0; keterangan: Menampilkan 0 karkas |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Karkas**
  - [Tombol] Filter tanggal potong
  - [Input] input type=`text` placeholder=`Cari eartag…` aria-label=`Cari eartag`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan
  Karkas di stok
  {{nStok}}
  Bobot di stok
  {{nBobot}}
  Belum masuk cold storage
  {{nBelum}}
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.status }} Dipotong {{ it.tanggal }} · hidup {{ it.hidup }} kg {{ it.karkas }} kg {{ it.lokasi }}
  {{ keterangan }}
  Belum ada karkas
  Karkas tercatat otomatis saat bobot potong diisi di batch pemotongan.

### Aturan & pesan (terdeteksi dari prototipe)

- Belum masuk cold storage

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = { 'Fresh': ['#FFFBEB', '#B45309'], 'Tersimpan': ['#ECFDF5', '#047857'], 'Diproses': ['#F0F9FF', '#0369A1'], 'Terkirim': ['#F3F4F6', '#374151'], 'Reject': ['#FEF2F2', '#B91C1C'] }
```
```js
const KUNCI = { fresh: 'Fresh', tersimpan: 'Tersimpan', diproses: 'Diproses', terkirim: 'Terkirim', reject: 'Reject' }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Karkas.dc.html`_

---

## 26.2 `Detail-Karkas` — AFMS-406 · Tersimpan di cold storage

**Android:** `DetailKarkasScreen` · `DetailKarkasViewModel` · `DetailKarkasUiState` · route `detail_karkas/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {tersimpan, fresh}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Karkas` | 406 · Tersimpan di cold storage | — | kode: KARKAS-2026-11-0009; eartag: DMB-0088; status: Tersimpan; karkas: 21,9; tanggal: 9 Nov 2026; hidup: 43,5 |
| `Detail-Karkas-Fresh` | 406 · Fresh · belum masuk cold storage | keadaan=fresh | kode: KARKAS-2026-11-0016; eartag: DMB-0024; status: Fresh; karkas: 21,8; tanggal: 13 Nov 2026; lokasi: Belum masuk cold storage |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Karkas**
  {{kode}}
  Karkas dari {{eartag}}
  {{status}}
  {{karkas}}
  kg
  Dipotong {{tanggal}} · bobot hidup {{hidup}} kg
  {{lokasi}}
- **Asal Ternak**
  - [Tombol] Eartag {{eartag}}
  - _Ulang:_ `{{ asal }} as r`
  {{ r.label }}
  {{ r.nilai }}
  - [Tombol] Batch potong {{batch}}
- **Penyimpanan di Cold Storage**
  - _Ulang:_ `{{ lot }} as l`
  - [Tombol] {{ l.produk }} {{ l.ket }} {{ l.stok }}
  Belum diterima ke cold storage
  Karkas segar diterima lewat Terima Karkas di menu Cold Storage.
  Label karkas dicetak lewat web.

### Aturan & pesan (terdeteksi dari prototipe)

- Belum masuk cold storage

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Karkas.dc.html`_

---
