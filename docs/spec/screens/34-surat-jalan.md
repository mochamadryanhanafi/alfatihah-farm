# 34 · AFMS-513 · 514 · 515 Surat Jalan

> **Halaman kanvas:** `surat-jalan` · **Artboard:** 11 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/10-penjualan-tagihan-kirim.md`](../rinci/10-penjualan-tagihan-kirim.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `SuratJalanScreen` | 3 | finance | ya |
| `BuatSuratJalanScreen` | 3 | — | — |
| `DetailSuratJalanScreen` | 5 | finance | — |

## 34.1 `Surat-Jalan` — AFMS-513 · Layar pertama · periode, cari, dan chip bisa dicoba (Play)

**Android:** `SuratJalanScreen` · `SuratJalanViewModel` · `SuratJalanUiState` · route `surat_jalan`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `saring` ∈ {semua, hidup, daging, void}; `peran` ∈ {finance, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Surat-Jalan-Layar` | 513 · Layar pertama · periode, cari, dan chip bisa dicoba (Play) | periode=semua, saring=semua, peran=finance, keadaan=normal | hitung: Menampilkan 7 dari 28 surat jalan; nihilJudul: Tidak ada surat jalan yang cocok; nihilKet: Ubah kata pencarian, jenis, atau periode. |
| `Surat-Jalan` | 513 · Seluruh isi | — | (sama dengan varian pertama) |
| `Surat-Jalan-Kosong` | 513 · Belum ada surat jalan | periode=semua, saring=semua, peran=finance, keadaan=kosong | hitung: Menampilkan 0 dari 28 surat jalan; nihilJudul: Belum ada surat jalan; nihilKet: Surat jalan dibuat dari invoice atau sales order yang sudah… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Surat Jalan**
  - [Tombol] Saring customer
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - [Input] input type=`text` placeholder=`Cari nomor, customer, atau driver…` aria-label=`Cari nomor, customer, atau driver`
  - _Ulang:_ `{{ saringChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as n`
  - [Tombol] {{ n.kode }} {{ n.status }} {{ n.customer }} {{ n.tanggal }} · {{ n.jenis }} · ke {{ n.tujuan }} {{ n.angkut }} {{ n.kirim }} {{ n.isi }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] Buat Surat Jalan

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada surat jalan yang cocok
- Surat jalan dibuat dari invoice atau sales order yang sudah di-submit.
- Ubah kata pencarian, jenis, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = kosong ? []
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Surat-Jalan.dc.html`_

---

## 34.2 `Buat-Surat-Jalan` — AFMS-514 · Dari invoice · item terisi otomatis (Play)

**Android:** `BuatSuratJalanScreen` · `BuatSuratJalanViewModel` · `BuatSuratJalanUiState` · route `buat_surat_jalan?invoiceId=`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {terisi, mandiri, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Buat-Surat-Jalan` | 514 · Dari invoice · item terisi otomatis (Play) | — | sumber: Dari Invoice INV-2026-11-0012 · item terisi otomatis; ketJenis: Cetakan memakai format per jenis ditambah lampiran detail d…; customer: Aqiqah Berkah; tujuan: Jl. Contoh No. 10, Solo; keperluan: Pembelian Domba; unitTujuan: Aqiqah Berkah |
| `Buat-Surat-Jalan-Penuh` | 514 · Seluruh isi | keadaan=terisi | (sama dengan varian pertama) |
| `Buat-Surat-Jalan-Salah` | 514 · Surat jalan mandiri · customer dan item belum diisi | keadaan=salah | sumber: Surat jalan mandiri; customer: Pilih customer; ketItem: Belum ada item. Ketuk Tambah Baris.; nBaris: 0; nJumlah: 0; nBobot: 0,0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Buat Surat Jalan**
  {{sumber}}
- **1. Surat Jalan**
  Nomor
  Otomatis
  Tanggal
  - [Tombol] 13 Nov 2026
  Jenis surat jalan
  - [Tombol] Hewan Hidup _(radio, aksi: pHidup)_
  - [Tombol] Daging / Produk _(radio, aksi: pDaging)_
  {{ketJenis}}
  Nama customer
  - [Tombol] {{customer}} _(aksi: pilihCustomer)_
  - ⚠ _Pesan:_ Customer wajib dipilih.
  Tujuan / alamat kirim
  - [Input] input type=`text` id=`sj-tujuan`
  Terisi dari alamat customer, bisa diubah.
  Keperluan
  - [Input] input type=`text` id=`sj-keperluan`
  Unit asal
  - [Input] input type=`text` id=`sj-asal`
  Unit tujuan
  - [Input] input type=`text` placeholder=`mis. RPH Ampel` id=`sj-unit`
- **2. Pengangkutan**
  Akomodasi
  - [Input] input type=`text` placeholder=`mis. Truk Canter` id=`sj-akomodasi`
  Nomor polisi
  - [Input] input type=`text` placeholder=`AD 1234 XY` id=`sj-nopol`
  Driver
  - [Input] input type=`text` id=`sj-driver`
  Catatan
  (opsional)
  - [Input] input type=`text` id=`sj-catatan`
- **3. Item Barang**
  {{ketItem}}
  - ⚠ _Pesan:_ Tambahkan minimal satu item barang.
  - _Ulang:_ `{{ item }} as i`
  {{ i.judul }}
  - [Tombol] Hapus baris _(aksi: i.hapus)_
  {{ i.ket }}
  Bobot (kg)
  - [Input] input type=`text` inputmode=`decimal` aria-label=`Bobot dalam kg`
  Keterangan
  - [Input] input type=`text` aria-label=`Keterangan`
  - [Tombol] Tambah Baris _(aksi: tambah)_
  {{nBaris}} baris · jumlah {{nJumlah}}
  {{nBobot}} kg
  - [Tombol] Terbitkan Surat Jalan

### Aturan & pesan (terdeteksi dari prototipe)

- Dari Invoice INV-2026-11-0012 · item terisi otomatis
- Cetakan memakai kolom muat, bongkar, dan sudah sampai.
- Belum ada item. Ketuk Tambah Baris.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Buat-Surat-Jalan.dc.html`_

---

## 34.3 `Detail-Surat-Jalan` — AFMS-515 · Layar pertama · sudah diterima customer (Play untuk gulir)

**Android:** `DetailSuratJalanScreen` · `DetailSuratJalanViewModel` · `DetailSuratJalanUiState` · route `detail_surat_jalan/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {dikirim, belum, baru, void}; `lapisan` ∈ {none, berangkat}; `peran` ∈ {finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Surat-Jalan` | 515 · Layar pertama · sudah diterima customer (Play untuk gulir) | — | kode: SJ-2026-10-0015; customer: Aqiqah Berkah; tanggal: 24 Okt 2026; jenis: Hewan Hidup; tujuan: Jl. Contoh No. 10, Solo; angkut: Budi Santoso · Truk Canter AD 1234 XY |
| `Detail-Surat-Jalan-Penuh` | 515 · Seluruh isi | keadaan=dikirim, peran=finance | (sama dengan varian pertama) |
| `Detail-Surat-Jalan-Belum` | 515 · Baru terbit · belum berangkat | keadaan=baru, peran=finance | kode: SJ-2026-11-0006; customer: RM Sate Barokah; tanggal: 13 Nov 2026; jenis: Daging / Produk; tujuan: Jl. Contoh No. 11, Boyolali; angkut: Rahmat · Mobil Chiller AD 9012 CD |
| `Detail-Surat-Jalan-Berangkat` | 515 · Konfirmasi Berangkat | keadaan=belum, lapisan=berangkat, peran=finance | kode: SJ-2026-11-0006; customer: RM Sate Barokah; tanggal: 13 Nov 2026; jenis: Daging / Produk; tujuan: Jl. Contoh No. 11, Boyolali; angkut: Rahmat · Mobil Chiller AD 9012 CD |
| `Detail-Surat-Jalan-Void` | 515 · Void | keadaan=void, peran=finance | kode: SJ-2026-11-0006; customer: RM Sate Barokah; tanggal: 13 Nov 2026; jenis: Daging / Produk; tujuan: Jl. Contoh No. 11, Boyolali; angkut: Rahmat · Mobil Chiller AD 9012 CD |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Surat Jalan**
  {{kode}}
  - ⚠ _Pesan:_ Surat jalan {{kode}} diterbitkan.
  Surat jalan dibatalkan (void).
  Alasan: customer menunda pengambilan.
  - [Tombol] {{customer}}
  {{status}}
  {{tanggal}} · {{jenis}}
  Tujuan: {{tujuan}}
  {{angkut}}
- _Area:_ Ringkasan
  Jumlah baris
  {{nBaris}}
  Jumlah total
  {{nJumlah}}
  Total bobot
  {{nBobot}} kg
- **Pengiriman**
  - [Tombol] {{kodeKirim}} {{ketKirim}} {{statusKirim}}
  Belum berangkat.
  Stok cold storage keluar saat surat jalan ditandai berangkat.
  Tidak ada pengiriman.
- **Item Barang**
  {{nBaris}} baris
  - _Ulang:_ `{{ item }} as i`
  {{ i.no }}
  {{ i.judul }}
  {{ i.ket }}
  {{ i.bobot }}
  {{ i.jumlah }}
  Total · jumlah {{nJumlah}}
  {{nBobot}} kg
- **Informasi**
  - _Ulang:_ `{{ info }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Void surat jalan dilakukan lewat web.
  - [Tombol] Lihat PDF
  - [Tombol] Berangkat _(aksi: bukaBerangkat)_
- _Sheet/Dialog:_ **alertdialog**
- **Tandai berangkat?**
  Surat jalan
  {{kode}}
  ditandai berangkat. Stok cold storage keluar saat ini.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Berangkat _(aksi: tutup)_

### Padanan Jetpack Compose

- Konfirmasi → `AlertDialog`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Surat-Jalan.dc.html`_

---
