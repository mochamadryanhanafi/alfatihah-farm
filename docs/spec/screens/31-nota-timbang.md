# 31 · AFMS-507 · 508 Nota Timbang

> **Halaman kanvas:** `nota-timbang` · **Artboard:** 7 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/09-penjualan-order.md`](../rinci/09-penjualan-order.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `NotaTimbangScreen` | 3 | — | ya |
| `DetailNotaTimbangScreen` | 4 | — | — |

## 31.1 `Nota-Timbang` — AFMS-507 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play)

**Android:** `NotaTimbangScreen` · `NotaTimbangViewModel` · `NotaTimbangUiState` · route `nota_timbang`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `status` ∈ {semua, draft, selesai, batal}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Nota-Timbang-Layar` | 507 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play) | periode=semua, status=semua, keadaan=normal | nNota: 31; nEkor: 118; nBobot: 4.936,0; nRata: 41,8; hitung: Menampilkan 6 dari 31 nota; nihilJudul: Tidak ada nota yang cocok |
| `Nota-Timbang` | 507 · Seluruh isi · semua periode | — | (sama dengan varian pertama) |
| `Nota-Timbang-Kosong` | 507 · Belum ada nota timbang | periode=semua, status=semua, keadaan=kosong | nNota: 0; nEkor: 0; nBobot: 0,0; nRata: 0,0; hitung: Menampilkan 0 dari 0 nota; nihilJudul: Belum ada nota timbang |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Nota Timbang**
  - [Tombol] Saring customer
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan sesuai saringan
  Nota
  {{nNota}}
  Ekor
  {{nEkor}}
  Total bobot
  {{nBobot}} kg
  Rata-rata
  {{nRata}} kg
  - [Input] input type=`text` placeholder=`Cari nomor, customer, atau eartag…` aria-label=`Cari nomor, customer, atau eartag`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as n`
  - [Tombol] {{ n.kode }} {{ n.status }} {{ n.customer }} {{ n.tanggal }} · {{ n.so }} {{ n.isi }} {{ n.bobot }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}

### Aturan & pesan (terdeteksi dari prototipe)

- Belum ada nota timbang
- Tidak ada nota yang cocok
- Nota timbang dibuat otomatis saat sales order di-submit.
- Ubah kata pencarian, status, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = { draft: ['Draft', '#F3F4F6', '#374151'], selesai: ['Selesai', '#ECFDF5', '#047857'], batal: ['Dibatalkan', '#F3F4F6', '#374151'] }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { semua: [31, 118, 4936.0], bulan: [5, 21, 866.0] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Nota-Timbang.dc.html`_

---

## 31.2 `Detail-Nota-Timbang` — AFMS-508 · Layar pertama · selesai (Play untuk gulir)

**Android:** `DetailNotaTimbangScreen` · `DetailNotaTimbangViewModel` · `DetailNotaTimbangUiState` · route `detail_nota_timbang/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {selesai, draft, batal}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Nota-Timbang` | 508 · Layar pertama · selesai (Play untuk gulir) | — | kode: NT-2026-10-0019; customer: Aqiqah Berkah; tanggal: 23 Okt 2026; status: Selesai; so: SO-2026-10-0019; nEkor: 4 |
| `Detail-Nota-Timbang-Penuh` | 508 · Seluruh isi | keadaan=selesai | (sama dengan varian pertama) |
| `Detail-Nota-Timbang-Draft` | 508 · Draft lama · bobot belum diisi, satu eartag tidak terdaftar | keadaan=draft | kode: NT-2026-10-0009; customer: Warung Bu Tini; tanggal: 9 Okt 2026; status: Draft; nEkor: 2; nBobot: — |
| `Detail-Nota-Timbang-Batal` | 508 · Dibatalkan | keadaan=batal | kode: NT-2026-10-0016; customer: Bapak Hendra; tanggal: 18 Okt 2026; status: Dibatalkan; so: SO-2026-10-0016; nEkor: 1 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Nota Timbang**
  {{kode}}
  Dibuat otomatis saat sales order
  {{so}}
  di-submit.
  Draft lama.
  Input bobot, penyelesaian, dan penghapusan draft dilakukan lewat web.
  Nota timbang dibatalkan.
  Riwayat bobot ternak yang sudah tercatat tetap tersimpan.
  - [Tombol] {{customer}}
  {{status}}
  {{tanggal}}
- _Area:_ Ringkasan
  Total ekor
  {{nEkor}}
  Total bobot
  {{nBobot}}
  Rata-rata bobot
  {{nRata}}
- **Rincian Penimbangan**
  {{nEkor}} ekor
  - _Ulang:_ `{{ baris }} as b`
  - [Tombol] {{ b.no }} {{ b.eartag }} tidak terdaftar {{ b.jenis }} {{ b.bobot }}
  Total {{nEkor}} ekor · rata-rata {{nRata}}
  {{nBobot}}
- **Informasi**
  - _Ulang:_ `{{ info }} as r`
  {{ r.label }}
  {{ r.nilai }}
  {{ r.pil }}
  Void nota timbang dilakukan lewat web. Nota yang dipakai invoice aktif tidak dapat dibatalkan.
  - [Tombol] Lihat PDF

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Nota-Timbang.dc.html`_

---
