# 28 · AFMS-411 · 412 · 413 Produk Daging

> **Halaman kanvas:** `produk-daging` · **Artboard:** 15 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/08-cold-storage-produk.md`](../rinci/08-cold-storage-produk.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `ProdukDagingScreen` | 4 | cold-storage, farm-manager | ya |
| `DetailProdukScreen` | 8 | cold-storage, farm-manager | — |
| `ProsesProdukScreen` | 3 | — | — |

## 28.1 `Produk-Daging` — AFMS-411 · Layar pertama · cari, chip, dan urutan bisa dicoba (Play)

**Android:** `ProdukDagingScreen` · `ProdukDagingViewModel` · `ProdukDagingUiState` · route `produk_daging`  
**Parameter/varian yang didukung prototipe:** `kondisi` ∈ {ada, hampir, kedaluwarsa, habis, semua}; `peran` ∈ {cold-storage, farm-manager, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Produk-Daging-Layar` | 411 · Layar pertama · cari, chip, dan urutan bisa dicoba (Play) | kondisi=ada, peran=cold-storage, keadaan=normal | nStok: 15; nJumlah: 67; nBerat: 321,4; ketUrutan: First Expired First Out: keluarkan yang kedaluwarsanya pali…; hitung: Menampilkan 9 dari 15 stok produk; nihilJudul: Tidak ada stok yang cocok |
| `Produk-Daging` | 411 · Seluruh isi · Tim Cold Storage | — | (sama dengan varian pertama) |
| `Produk-Daging-Hampir` | 411 · Chip Hampir kedaluwarsa · Farm Manager (hanya melihat) | kondisi=hampir, peran=farm-manager, keadaan=normal | nStok: 2; nJumlah: 2; nBerat: 42,7; stok: 2 item (); hitung: Menampilkan 2 dari 2 stok produk |
| `Produk-Daging-Kosong` | 411 · Chip Kedaluwarsa · tidak ada | kondisi=kedaluwarsa, peran=cold-storage, keadaan=normal | nStok: 0; nJumlah: 0; hitung: Menampilkan 0 dari 0 stok produk; nihilJudul: Tidak ada stok kedaluwarsa; nihilKet: Semua stok produk masih dalam masa simpan. |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Produk Daging Potong**
  - [Input] input type=`text` placeholder=`Cari produk atau nomor stok…` aria-label=`Cari produk atau nomor stok`
  - _Ulang:_ `{{ kondisiChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan sesuai saringan
  Stok produk
  {{nStok}}
  Jumlah total
  {{nJumlah}}
  Total berat
  {{nBerat}} kg
- _Area:_ Umur stok
  Umur stok
  - _Ulang:_ `{{ umur }} as u`
  {{ u.label }}
  {{ u.berat }}
  {{ u.stok }}
  Urutan pengambilan
  - _Ulang:_ `{{ urutanPilihan }} as o`
  - [Tombol] {{ o.nama }} _(radio, aksi: o.ganti)_
  {{ketUrutan}}
  - _Ulang:_ `{{ stok }} as s`
  - [Tombol] {{ s.produk }} {{ s.status }} {{ s.nomor }} · {{ s.lokasi }} {{ s.berat }} kg · {{ s.jumlah }} umur {{ s.umur }} hari {{ s.exp }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] Penerimaan Manual

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada stok kedaluwarsa
- Tidak ada stok yang cocok

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const WARNA = {
      tersedia: ['Tersedia', '#ECFDF5', '#047857'],
      dipesan: ['Dipesan', '#F0F9FF', '#0369A1'],
      hampir: ['Hampir Kedaluwarsa', '#FFFBEB', '#B45309'],
      kedaluwarsa: ['Kedaluwarsa', '#FEF2F2', '#B91C1C'],
      habis: ['Habis', '#F3F4F6', '#374151']
    }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { ada: [15, 67, '321,4'], hampir: [2, 2, '42,7'], kedaluwarsa: [0, 0, '0'], habis: [1, 0, '0'], semua: [16, 67, '321,4'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Produk-Daging.dc.html`_

---

## 28.2 `Detail-Produk` — AFMS-412 · Layar pertama · tombol membuka sheet (Play)

**Android:** `DetailProdukScreen` · `DetailProdukViewModel` · `DetailProdukUiState` · route `detail_produk/{stokId}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {tersimpan, tanpa-lokasi}; `peran` ∈ {cold-storage, farm-manager, super-admin}; `lapisan` ∈ {none, pindah, pindah-salah, sesuaikan, sesuaikan-salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Produk` | 412 · Layar pertama · tombol membuka sheet (Play) | — | nomor: No. 00021; produk: Karkas Domba; status: Hampir Kedaluwarsa; berat: 21,9; awal: 21,9; lokasi: Chiller 1 · R1-A |
| `Detail-Produk-Penuh` | 412 · Seluruh isi · stok dari karkas | keadaan=tersimpan, peran=cold-storage | (sama dengan varian pertama) |
| `Detail-Produk-Tanpa-Lokasi` | 412 · Penerimaan manual · belum ditempatkan | keadaan=tanpa-lokasi, peran=cold-storage | nomor: No. 00024; produk: Kulit; status: Tersedia; berat: 9,0; jumlah: 6 pcs; awal: 9,0 |
| `Detail-Produk-Manajer` | 412 · Farm Manager · hanya melihat | keadaan=tersimpan, peran=farm-manager | (sama dengan varian pertama) |
| `Detail-Produk-Pindah` | 412 · Sheet Pindah Lokasi | keadaan=tersimpan, peran=cold-storage, lapisan=pindah | (sama dengan varian pertama) |
| `Detail-Produk-Tempatkan-Salah` | 412 · Sheet Tempatkan · lokasi belum dipilih | keadaan=tanpa-lokasi, peran=cold-storage, lapisan=pindah-sa… | nomor: No. 00024; produk: Kulit; status: Tersedia; berat: 9,0; jumlah: 6 pcs; awal: 9,0 |
| `Detail-Produk-Sesuaikan` | 412 · Sheet Penyesuaian Stok | keadaan=tersimpan, peran=cold-storage, lapisan=sesuaikan | sBerat: 0,5; alasan: Susut penyimpanan; hasil: jumlah 1 · 21,4 kg |
| `Detail-Produk-Sesuaikan-Salah` | 412 · Sheet Penyesuaian Stok · belum lengkap | keadaan=tersimpan, peran=cold-storage, lapisan=sesuaikan-sa… | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Produk**
  {{nomor}}
  {{produk}}
  {{status}}
  {{berat}}
  kg
  Jumlah {{jumlah}} · stok awal {{awal}} kg
  {{lokasi}}
  Urutan FEFO untuk {{produk}}:
  #1
  . Stok ini harus dikeluarkan lebih dulu.
- _Area:_ Ringkasan
  Kedaluwarsa
  {{exp}}
  {{sisa}}
  Umur stok
  {{umur}}
  {{terimaRingkas}}
  Nilai stok
  {{nilai}}
  {{hpp}}
- **Rincian**
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Sumber Karkas**
  - [Tombol] DMB-0088 · KARKAS-2026-11-0009 Potong 9 Nov 2026 · UD Berkah Ternak 21,9 kg
  Stok ini tidak terkait karkas (penerimaan manual).
- **Kartu Stok**
  - [Tombol] Penyesuaian Stok _(aksi: bukaSesuaikan)_
  - _Ulang:_ `{{ kartu }} as k`
  {{ k.jenis }}
  {{ k.waktu }}
  {{ k.ket }}
  {{ k.berat }}
  saldo {{ k.saldo }}
- **Pengiriman**
  Belum ada pengiriman dari stok ini.
  - [Tombol] {{labelPindah}} _(aksi: bukaPindah)_
  - [Tombol] Proses
- _Sheet/Dialog:_ **dialog**
- **{{judulPindah}}**
  Lokasi sekarang: {{lokasiKini}}
  - [Tombol] Tutup _(aksi: tutup)_
  Lokasi tujuan
  - _Ulang:_ `{{ tujuan }} as t`
  - [Tombol] {{ t.kode }} {{ t.gudang }} {{ t.isi }} _(radio, aksi: t.ganti)_
  - ⚠ _Pesan:_ Lokasi tujuan wajib dipilih.
  Catatan
  (opsional)
  - [Input] input type=`text` id=`pindah-catatan`
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Simpan _(aksi: simpanPindah)_
- _Sheet/Dialog:_ **dialog**
- **Penyesuaian Stok**
  Stok sekarang: jumlah {{jumlah}} · {{berat}} kg
  - [Tombol] Tutup _(aksi: tutup)_
  - [Tombol] Kurangi stok (−) _(radio, aksi: pKurang)_
  - [Tombol] Tambah stok (+) _(radio, aksi: pTambah)_
  Selisih jumlah
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`s-jumlah`
  Selisih berat (kg)
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`s-berat`
  - ⚠ _Pesan:_ {{pesanSelisih}}
  Stok menjadi
  {{hasil}}
  .
  Tanggal
  - [Tombol] Hari ini · 13 Nov 2026
  Catatan / alasan
  - [Input] input type=`text` placeholder=`mis. susut, rusak, salah timbang` id=`s-alasan`
  - ⚠ _Pesan:_ Catatan / alasan penyesuaian wajib diisi.
  Penyesuaian dicatat di kartu stok dan audit trail.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Simpan Penyesuaian _(aksi: simpanSesuai)_

### Aturan & pesan (terdeteksi dari prototipe)

- Isi selisih jumlah atau berat yang disesuaikan.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const LOKASI = [['R1-B', 'Chiller 1', '43,4 / 125 kg'], ['R2-A', 'Chiller 1', '40,0 / 125 kg'], ['R2-B', 'Chiller 1', 'kosong'], ['F1-C', 'Freezer 1', '12,0 / 125 kg']]
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Produk.dc.html`_

---

## 28.3 `Proses-Produk` — AFMS-413 · Layar pertama · isian dan baris hasil bisa dicoba (Play)

**Android:** `ProsesProdukScreen` · `ProsesProdukViewModel` · `ProsesProdukUiState` · route `proses_produk/{stokId}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, lebih}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Proses-Produk` | 413 · Layar pertama · isian dan baris hasil bisa dicoba (Play) | — | bahan: 21,9; pesanBahan: Berat yang diproses harus lebih dari 0 kg.; totalHasil: 0,0; ketRingkas: Susut dan rendemen dihitung setelah berat hasil diisi. |
| `Proses-Produk-Terisi` | 413 · Seluruh isi · terisi | keadaan=terisi | totalHasil: 15,2; ketRingkas: Susut 6,7 kg · rendemen 69,4% |
| `Proses-Produk-Lebih` | 413 · Total hasil melebihi berat bahan | keadaan=lebih | totalHasil: 23,0; ketRingkas: Total hasil melebihi berat bahan (21,9 kg). Kurangi berat h… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Proses Produk**
  No. 00021 · Karkas Domba
- **1. Bahan**
  Stok tersedia
  jumlah 1 · 21,9 kg
  Lokasi rak
  R1-A · Chiller 1
  Tanggal proses
  - [Tombol] 13 Nov 2026
  Berat diproses
  - [Input] input type=`text` inputmode=`decimal` id=`x-bahan`
  kg
  - ⚠ _Pesan:_ {{pesanBahan}}
  Maksimal 21,9 kg. Bila seluruh stok diproses, stok sumber menjadi habis.
  Catatan
  (opsional)
  - [Input] input type=`text` id=`x-catatan`
- **2. Hasil**
  Setiap baris menjadi stok produk baru yang tetap terhubung ke karkas dan batch potong sumbernya.
  - ⚠ _Pesan:_ Isi minimal satu produk hasil beserta beratnya.
  - _Ulang:_ `{{ baris }} as b`
  {{ b.judul }}
  - [Tombol] Hapus baris hasil _(aksi: b.hapus)_
  Produk
  - [Tombol] Produk hasil
  Jumlah
  - [Input] input type=`text` inputmode=`decimal` aria-label=`Jumlah hasil`
  Berat (kg)
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` aria-label=`Berat hasil dalam kg`
  Lokasi rak
  - [Tombol] Lokasi rak hasil
  - [Tombol] Tambah Produk Hasil _(aksi: tambah)_
  Total hasil
  {{totalHasil}} kg
  {{ketRingkas}}
  Setelah disimpan, karkas sumber ditandai sudah diproses.
  - [Tombol] Simpan Proses

### Aturan & pesan (terdeteksi dari prototipe)

- Berat diproses melebihi stok.
- Berat yang diproses harus lebih dari 0 kg.
- Total hasil melebihi berat bahan (

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STOK = 21.9;
    const bahan = s.bahan ?? '21,9';
    const awalBerat = keadaan === 'terisi' ? '15,2' : (keadaan === 'lebih' ? '23,0' : '')
```

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Proses-Produk.dc.html`_

---
