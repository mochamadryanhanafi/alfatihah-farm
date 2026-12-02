# 27 · AFMS-407 · 408 · 409 · 410 Cold Storage

> **Halaman kanvas:** `cold-storage` · **Artboard:** 13 · **Komponen layar unik:** 4  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/08-cold-storage-produk.md`](../rinci/08-cold-storage-produk.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `ColdStorageScreen` | 4 | cold-storage, farm-manager | ya |
| `DetailColdStorageScreen` | 3 | — | — |
| `TerimaKarkasScreen` | 3 | — | — |
| `PenerimaanManualScreen` | 3 | — | — |

## 27.1 `Cold-Storage` — AFMS-407 · Layar pertama · chip tipe bisa dicoba (Play)

**Android:** `ColdStorageScreen` · `ColdStorageViewModel` · `ColdStorageUiState` · route `cold_storage`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {cold-storage, farm-manager, super-admin}; `keadaan` ∈ {normal, diterima}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Cold-Storage-Layar` | 407 · Layar pertama · chip tipe bisa dicoba (Play) | peran=cold-storage, keadaan=normal | totalStok: 312,4; utilisasi: 20,8%; berstok: 14; hampirTotal: 2 |
| `Cold-Storage` | 407 · Seluruh isi · Tim Cold Storage | — | (sama dengan varian pertama) |
| `Cold-Storage-Diterima` | 407 · Setelah karkas diterima | peran=cold-storage, keadaan=diterima | totalStok: 355,8; utilisasi: 23,7%; berstok: 16; hampirTotal: 4 |
| `Cold-Storage-Manajer` | 407 · Farm Manager · hanya melihat | peran=farm-manager, keadaan=normal | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Cold Storage**
  - _Ulang:_ `{{ tipeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Kapasitas total
  1.500
  kg
  Stok saat ini
  {{totalStok}}
  kg
  Utilisasi {{utilisasi}}
  Produk berstok
  {{berstok}}
  stok produk
  Hampir kedaluwarsa
  {{hampirTotal}}
  ≤ 7 hari · sudah kedaluwarsa 0
  Karkas segar menunggu diterima
  POTONG-2026-11-0004
  2 karkas · potong 13 Nov 2026
  - [Tombol] Terima
  - ⚠ _Pesan:_ 1 stok produk belum punya lokasi rak dan perlu ditempatkan.
  - _Ulang:_ `{{ gudang }} as g`
  - [Tombol] {{ g.nama }} {{ g.ket }} {{ g.stok }} / {{ g.kapasitas }} kg {{ g.persen }} Stok produk {{ g.produk }} Hampir kedaluwarsa {{ g.hampir }} Kedaluwarsa 0
  Tidak ada gudang dengan tipe ini.
  - ⚠ _Pesan:_ 2 karkas (43,4 kg) diterima ke Chiller 1 · R2-B.
  - [Tombol] Penerimaan Manual

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      diterima
        ? { nama: 'Chiller 1', tipe: 'Chiller', ket: 'CHL-1 · Chiller · 4 lokasi', stok: '192,0', kapasitas: '500', persen: '38,4%', lebar: '38.4%', produk: 9, hampir: 4 }
        : { nama: 'Chiller 1', tipe: 'Chiller', ket: 'CHL-1 · Chiller · 4 lokasi', stok: '148,6', kapasitas: '500', persen: '29,7%', lebar: '29.7%', produk: 7, hampir: 2 },
      { nama: 'Freezer 1', tipe: 'Freezer', ket: 'FRZ-1 · Freezer · 8 lokasi', stok: '163,8', kapasitas: '1.000', persen: '16,4%', lebar: '16.4%', produk: 7, hampir: 0 }
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Cold-Storage.dc.html`_

---

## 27.2 `Detail-Cold-Storage` — AFMS-408 · Layar pertama · chip lokasi bisa dicoba (Play)

**Android:** `DetailColdStorageScreen` · `DetailColdStorageViewModel` · `DetailColdStorageUiState` · route `detail_cold_storage/{gudangId}`  
**Parameter/varian yang didukung prototipe:** `tampil` ∈ {semua, terisi, kosong}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Cold-Storage-Layar` | 408 · Layar pertama · chip lokasi bisa dicoba (Play) | tampil=semua | (sama dengan varian pertama) |
| `Detail-Cold-Storage` | 408 · Seluruh isi · Chiller 1 | — | (sama dengan varian pertama) |
| `Detail-Cold-Storage-Kosong` | 408 · Chip Lokasi kosong | tampil=kosong | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Chiller 1**
  CHL-1 · Chiller
  - _Ulang:_ `{{ lokasiChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan
  Kapasitas
  500 kg
  Stok
  148,6 kg
  Utilisasi
  29,7%
  Stok produk
  7
  - _Ulang:_ `{{ zona }} as z`
- **{{ z.nama }}**
  {{ z.ket }}
  - _Ulang:_ `{{ z.lokasi }} as l`
  {{ l.kode }}
  {{ l.berat }}
  / {{ l.kapasitas }} kg
  - _Ulang:_ `{{ l.isi }} as p`
  - [Tombol] {{ p.produk }} {{ p.ket }} {{ p.berat }}
  Kosong
  Tidak ada lokasi yang cocok.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const ZONA = [
      { nama: 'Rak 1', semua: [
        lokasi('R1-A', '65,2', [isi('Karkas Domba', 'No. 00021 · kedaluwarsa besok, 14 Nov', '21,9 kg', true), isi('Karkas Domba', 'No. 00022 · kedaluwarsa besok, 14 Nov', '20,8 kg', true), isi('Jeroan', 'No. 00023 · kedaluwarsa 23 Nov 2026', '22,5 kg', false)]),
        lokasi('R1-B', '43,4', [isi('Kepala Domba', 'No. 00018 · kedaluwarsa 9 Des 2026', '13,0 kg', false), isi('Kaki Domba', 'No. 00019 · kedaluwarsa 9 Des 2026', '12,4 kg', false), isi('Jeroan', 'No. 00020 · kedaluwarsa 25 Nov 2026', '18,0 kg', false)])
      ] },
      { nama: 'Rak 2', semua: [
        lokasi('R2-A', '40,0', [isi('Daging Domba Potong', 'No. 00016 · kedaluwarsa 7 Feb 2027', '40,0 kg', false)]),
        lokasi('R2-B', '0', [])
      ] }
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Cold-Storage.dc.html`_

---

## 27.3 `Terima-Karkas` — AFMS-409 · Layar pertama · centang dan pilihan bisa dicoba (Play)

**Android:** `TerimaKarkasScreen` · `TerimaKarkasViewModel` · `TerimaKarkasUiState` · route `terima_karkas/{batchId}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Terima-Karkas` | 409 · Layar pertama · centang dan pilihan bisa dicoba (Play) | — | lokasi: Belum ditempatkan; ketLokasi: Boleh dikosongkan dan ditempatkan nanti. Stok tanpa lokasi …; ketCatat: Tiap karkas dicatat sebagai satu stok produk sendiri.; labelSemua: Kosongkan pilihan; jumlah: 2; total: 43,4 |
| `Terima-Karkas-Terisi` | 409 · Seluruh isi · lokasi sudah dipilih | keadaan=terisi | lokasi: Chiller 1 · R2-B; ketLokasi: R2-B kosong · kapasitas 125 kg. |
| `Terima-Karkas-Salah` | 409 · Belum ada karkas dipilih | keadaan=salah | labelSemua: Pilih semua; jumlah: 0; total: 0,0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Terima ke Cold Storage**
  POTONG-2026-11-0004 · potong 13 Nov 2026
- **1. Penerimaan**
  Produk
  - [Tombol] Karkas Domba
  Masa simpan 5 hari sejak tanggal potong. Kedaluwarsa otomatis 18 Nov 2026.
  Lokasi penyimpanan
  (opsional)
  - [Tombol] {{lokasi}}
  {{ketLokasi}}
  Tanggal terima
  - [Tombol] Hari ini · 13 Nov 2026
  Pencatatan stok
  - [Tombol] Per karkas _(radio, aksi: pPer)_
  - [Tombol] Digabung _(radio, aksi: pGabung)_
  {{ketCatat}}
  Catatan
  (opsional)
  - [Input] input type=`text` id=`t-catatan`
- **2. Pilih Karkas**
  Hanya karkas segar yang belum diterima. Satu karkas hanya dapat diterima satu kali.
  - ⚠ _Pesan:_ Pilih minimal satu karkas untuk diterima.
  - [Tombol] {{labelSemua}} _(aksi: pilihSemua)_
  2 karkas belum diterima
  - _Ulang:_ `{{ karkas }} as k`
  - [Tombol] {{ k.eartag }} {{ k.ket }} {{ k.berat }} _(aksi: k.ganti)_
  {{jumlah}} karkas
  {{total}} kg
  - [Tombol] Terima ke Cold Storage

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      ['DMB-0021', 'KARKAS-2026-11-0015 · Fresh', 21.6],
      ['DMB-0024', 'KARKAS-2026-11-0016 · Fresh', 21.8]
    ]
```

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Terima-Karkas.dc.html`_

---

## 27.4 `Penerimaan-Manual` — AFMS-410 · Layar pertama · kosong (Play)

**Android:** `PenerimaanManualScreen` · `PenerimaanManualViewModel` · `PenerimaanManualUiState` · route `penerimaan_manual`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Penerimaan-Manual` | 410 · Layar pertama · kosong (Play) | — | produk: Pilih produk; ketExp: Kosongkan kedaluwarsa untuk mengikuti masa simpan produk.; lokasi: Belum ditempatkan |
| `Penerimaan-Manual-Terisi` | 410 · Seluruh isi · terisi | keadaan=terisi | produk: Kaki Domba; satuan: set; berat: 9,6; ketExp: Kosongkan kedaluwarsa untuk otomatis: 13 Des 2026 (masa sim…; lokasi: Freezer 1 · F1-C |
| `Penerimaan-Manual-Salah` | 410 · Isian wajib belum lengkap | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Penerimaan Manual**
  Untuk produk di luar alur batch potong, misalnya kepala, kaki, atau daging. Karkas hasil potong diterima lewat tombol Terima di Cold Storage.
  Produk
  - [Tombol] {{produk}}
  - ⚠ _Pesan:_ Produk wajib dipilih.
  Jumlah
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`m-jumlah`
  {{satuan}}
  - ⚠ _Pesan:_ Jumlah wajib diisi.
  Berat
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`m-berat`
  kg
  - ⚠ _Pesan:_ Berat wajib diisi.
  Jumlah mengikuti satuan produk: pcs, set, pack, atau ekor karkas.
  Tanggal terima
  - [Tombol] 13 Nov 2026
  Kedaluwarsa
  (opsional)
  - [Tombol] Otomatis
  {{ketExp}}
  Lokasi penyimpanan
  (opsional)
  - [Tombol] {{lokasi}}
  HPP per kg
  (opsional)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`m-hpp`
  Catatan
  (opsional)
  - [Input] input type=`text` id=`m-catatan`
  - [Tombol] Simpan Penerimaan

### Aturan & pesan (terdeteksi dari prototipe)

- Kosongkan kedaluwarsa untuk otomatis: 13 Des 2026 (masa simpan 30 hari).

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Penerimaan-Manual.dc.html`_

---
