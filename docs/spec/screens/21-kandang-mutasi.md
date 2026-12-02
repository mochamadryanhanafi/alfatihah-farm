# 21 · AFMS-201 · 202 · 203 · 204 · 205 · 206 Kandang & Mutasi

> **Halaman kanvas:** `kandang-mutasi` · **Artboard:** 25 · **Komponen layar unik:** 6  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/05-kandang.md`](../rinci/05-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `DataKandangScreen` | 3 | — | ya |
| `DetailKandangScreen` | 2 | — | — |
| `DetailBlokScreen` | 4 | — | — |
| `MutasiScreen` | 4 | — | ya |
| `BuatMutasiScreen` | 8 | — | — |
| `DetailMutasiScreen` | 4 | — | — |

## 21.1 `Data-Kandang` — AFMS-201 · Layar pertama · chip bisa dicoba (Play)

**Android:** `DataKandangScreen` · `DataKandangViewModel` · `DataKandangUiState` · route `data_kandang`  
**Parameter/varian yang didukung prototipe:** `tampil` ∈ {semua, kosong}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Data-Kandang-Layar` | 201 · Layar pertama · chip bisa dicoba (Play) | tampil=semua | slot4: laporan |
| `Data-Kandang` | 201 · Seluruh isi | — | (sama dengan varian pertama) |
| `Data-Kandang-Kosong` | 201 · Blok kosong | tampil=kosong | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Kandang**
  - [Tombol] Semua kandang _(toggle/chip, aksi: pSemua)_
  - [Tombol] Blok kosong (2) _(toggle/chip, aksi: pKosong)_
  Kandang & kapasitas
  3 kandang
  10 blok · 234 ekor
  Populasi
  120 ekor
  ternak aktif di kandang
  Utilisasi
  51,3%
  batas peringatan 95%
  - [Tombol] Blok kosong 2 dari 10 blok siap menampung 58 ekor _(aksi: pKosong)_
  - _Ulang:_ `{{ kandang }} as k`
  - [Tombol] {{ k.nama }} {{ k.kode }} {{ k.populasi }} / {{ k.kapasitas }} ekor {{ k.persen }} Blok terisi {{ k.blok }} Rata-rata bobot {{ k.bobot }} Sakit {{ k.sakit }}
  Populasi dihitung otomatis dari ternak aktif, tidak diketik manual.
  2 dari 10 blok kosong, siap menampung 58 ekor.
  - _Ulang:_ `{{ kosong }} as g`
- **{{ g.nama }}**
  {{ g.ket }}
  - _Ulang:_ `{{ g.blok }} as b`
  - [Tombol] {{ b.nama }} {{ b.kode }} {{ b.isi }}
  Tidak ada blok kosong di kandang ini.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const HIJAU = '#047857';
    const kandang = [
      { nama: 'Kandang 1', kode: 'K1', populasi: 49, kapasitas: 60, persen: '81,7%', lebar: '81.7%', warna: HIJAU, blok: '4 / 4', bobot: '31,8 kg', sakit: 2, wSakit: '#B91C1C' },
      { nama: 'Kandang 2', kode: 'K2', populasi: 46, kapasitas: 90, persen: '51,1%', lebar: '51.1%', warna: HIJAU, blok: '2 / 3', bobot: '35,2 kg', sakit: 1, wSakit: '#B91C1C' },
      { nama: 'Kandang 3', kode: 'K3', populasi: 25, kapasitas: 84, persen: '29,8%', lebar: '29.8%', warna: HIJAU, blok: '2 / 3', bobot: '29,4 kg', sakit: 1, wSakit: '#B91C1C' }
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Data-Kandang.dc.html`_

---

## 21.2 `Detail-Kandang` — AFMS-202 · Kandang 2

**Android:** `DetailKandangScreen` · `DetailKandangViewModel` · `DetailKandangUiState` · route `detail_kandang/{id}`  
**Parameter/varian yang didukung prototipe:** `kandang` ∈ {k1, k2}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Kandang` | 202 · Kandang 2 | — | nama: Kandang 2; kode: K2; populasi: 46; kapasitas: 90; persen: 51,1%; rata: 35,2 |
| `Detail-Kandang-K1` | 202 · Kandang 1 · blok penuh dan karantina | kandang=k1 | nama: Kandang 1; kode: K1; populasi: 49; kapasitas: 60; persen: 81,7%; rata: 31,8 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ {{nama}}**
  {{kode}} · Alfatihah Farm
  Populasi
  {{populasi}}
  dari kapasitas {{kapasitas}} ekor
  Utilisasi
  {{persen}}
  Rata-rata bobot
  {{rata}}
  kg
  total {{totalBobot}} kg
  Sakit / dikarantina
  {{sakit}}
  / {{karantina}}
  ekor
- **Blok Kandang**
  {{ketBlok}}
  - _Ulang:_ `{{ blok }} as b`
  - [Tombol] {{ b.nama }} {{ b.kode }} {{ b.isi }} /{{ b.maks }} {{ b.bobot }} Penuh {{ b.sakit }} sakit Karantina
  Kosong
  Terisi
  Hampir penuh
  Penuh
- **Lihat Juga**
  - _Ulang:_ `{{ tautan }} as t`
  - [Tombol] {{ t.judul }} {{ t.ket }}
  - [Tombol] Serah Terima Shift

### Aturan & pesan (terdeteksi dari prototipe)

- 4 blok · 0 ekor belum punya blok
- 3 blok · 0 ekor belum punya blok

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = {
      kosong: ['#D1D5DB', '#F9FAFB'], terisi: ['#6EE7B7', '#ECFDF5'], hampir: ['#FCD34D', '#FFFBEB'], penuh: ['#FCA5A5', '#FEF2F2']
    }
```
```js
const DATA = {
      k1: {
        nama: 'Kandang 1', kode: 'K1', populasi: 49, kapasitas: 60, persen: '81,7%', lebar: '81.7%', rata: '31,8', totalBobot: '1.494,6', sakit: 2, karantina: 6,
        ketBlok: '4 blok · 0 ekor belum punya blok',
        blok: [petak('A1', 'K1-A1', 30, 30, '969', 0, ''), petak('A2', 'K1-A2', 13, 20, '404', 0, ''), petak('K1', 'K1-K1', 4, 5, '83', 1, 'karantina'), petak('K2', 'K1-K2', 2, 5, '39', 1, 'karantina')]
      },
      k2: {
        nama: 'Kandang 2', kode: 'K2', populasi: 46, kapasitas: 90, persen: '51,1%', lebar: '51.1%', rata: '35,2', totalBobot: '1.619,2', sakit: 1, karantina: 0,
        ketBlok: '3 blok · 0 ekor belum punya blok',
        blok: [petak('A1', 'K2-A1', 24, 30, '852', 1, ''), petak('A2', 'K2-A2', 22, 30, '767', 0, ''), petak('A3', 'K2-A3', 0, 30, '', 0, '')]
      }
    }
```

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Kandang.dc.html`_

---

## 21.3 `Detail-Blok` — AFMS-203 · Layar pertama · tombol QR bisa dicoba (Play)

**Android:** `DetailBlokScreen` · `DetailBlokViewModel` · `DetailBlokUiState` · route `detail_blok/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {terisi, kosong}; `lapisan` ∈ {none, qr}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Blok-Layar` | 203 · Layar pertama · tombol QR bisa dicoba (Play) | keadaan=terisi | nama: A1; kandang: Kandang 2; kode: K2-A1; total: 24; maks: 30; sisa: 6 |
| `Detail-Blok` | 203 · Seluruh isi | — | (sama dengan varian pertama) |
| `Detail-Blok-QR` | 203 · Tampilkan QR | keadaan=terisi, lapisan=qr | (sama dengan varian pertama) |
| `Detail-Blok-Kosong` | 203 · Blok kosong | keadaan=kosong | nama: A3; kode: K2-A3; total: 0; sisa: 30; bobot: 0,0; ditimbang: Belum ada data timbang |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Blok {{nama}}**
  {{kandang}} · {{kode}}
  - [Tombol] Tampilkan QR blok _(aksi: bukaQr)_
  Populasi saat ini
  {{total}}
  / {{maks}}
  terisi / maks · sisa {{sisa}}
  Total bobot
  {{bobot}}
  kg
  {{ditimbang}}
- _Area:_ Isi blok
  Jantan
  {{jantan}}
  Betina
  {{betina}}
  Sakit
  {{sakit}}
  Dikarantina
  0
  - [Tombol] Catat Kesehatan
  - [Tombol] Serah Terima
- **Bobot Blok**
  - _Ulang:_ `{{ barisBobot }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Update terakhir 12 Nov 2026 09.15 (mutasi, timbang, atau kesehatan).
- **Ternak di Blok**
  {{total}} ekor
  - _Ulang:_ `{{ ternak }} as t`
  - [Tombol] {{ t.eartag }} {{ t.ket }} {{ t.bobot }} {{ t.kondisi }}
  - [Tombol] Lihat semua {{total}} ternak
- **Kejadian Terakhir**
  - _Ulang:_ `{{ kejadian }} as k`
  {{ k.panah }}
  {{ k.eartag }}
  · {{ k.arah }}
  {{ k.rute }}
  {{ k.tanggal }}
  {{ k.oleh }}
  Belum ada ternak di blok ini
  Ternak masuk ke blok lewat Mutasi atau Ternak Masuk.
- _Sheet/Dialog:_ **dialog**
- **QR Blok {{nama}}**
  - [Tombol] Tutup _(aksi: tutupQr)_
  {{kode}}
  {{kandang}} · Blok {{nama}}
  Label QR dicetak lewat web.

### Aturan & pesan (terdeteksi dari prototipe)

- Belum ada data timbang

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const SEHAT = ['#ECFDF5', '#047857']
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Blok.dc.html`_

---

## 21.4 `Mutasi` — AFMS-204 · Layar pertama · chip bisa dicoba (Play)

**Android:** `MutasiScreen` · `MutasiViewModel` · `MutasiUiState` · route `mutasi`  
**Parameter/varian yang didukung prototipe:** `jenis` ∈ {semua, kandang, blok, hewan}; `keadaan` ∈ {normal, kosong, tersimpan}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Mutasi-Layar` | 204 · Layar pertama · chip bisa dicoba (Play) | jenis=semua, keadaan=normal | keterangan: Menampilkan 5 dari 9 mutasi bulan ini; slot4: laporan |
| `Mutasi` | 204 · Seluruh isi | — | (sama dengan varian pertama) |
| `Mutasi-Tersimpan` | 204 · Setelah mutasi tersimpan | jenis=semua, keadaan=tersimpan | (sama dengan varian pertama) |
| `Mutasi-Kosong` | 204 · Belum ada mutasi | jenis=semua, keadaan=kosong | keterangan: Menampilkan 0 dari 9 mutasi bulan ini |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Mutasi**
  - [Tombol] Filter tanggal, kandang, dan blok
  - [Tombol] Semua _(toggle/chip, aksi: pSemua)_
  - [Tombol] Kandang _(toggle/chip, aksi: pKandang)_
  - [Tombol] Blok _(toggle/chip, aksi: pBlok)_
  - [Tombol] Hewan _(toggle/chip, aksi: pHewan)_
- _Area:_ Ringkasan bulan ini
  Mutasi bulan ini
  9
  kandang 2 · blok 5 · hewan 2
  Ternak dipindah bulan ini
  31
  ekor
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.tanggal }} · {{ it.jenis }} {{ it.ekor }} {{ it.dari }} → {{ it.ke }} {{ it.alasan }} {{ it.pic }} {{ it.catatan }}
  {{ keterangan }}
  Belum ada mutasi
  Pindahkan ternak antar kandang atau antar blok lewat tombol Buat Mutasi.
  - ⚠ _Pesan:_ Mutasi MUTASI-2026-11-0010 disimpan: 3 ekor dipindahkan ke Kandang 2 / A1.
  - [Tombol] Buat Mutasi

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = { 'Pemisahan': ['#F3F4F6', '#374151'], 'Kapasitas': ['#F0F9FF', '#0369A1'], 'Karantina · Sakit': ['#FFFBEB', '#B45309'], 'Lainnya': ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Mutasi.dc.html`_

---

## 21.5 `Buat-Mutasi` — AFMS-205 · Langkah 1 Asal · bisa dijalankan sampai langkah 3 (Play)

**Android:** `BuatMutasiScreen` · `BuatMutasiViewModel` · `BuatMutasiUiState` · route `buat_mutasi`  
**Parameter/varian yang didukung prototipe:** `langkah` ∈ {satu, dua, tiga}; `keadaan` ∈ {normal, karantina, ditolak}; `jenis` ∈ {auto, kandang, blok, hewan}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Buat-Mutasi` | 205 · Langkah 1 Asal · bisa dijalankan sampai langkah 3 (Play) | — | langkah: 1; namaLangkah: Asal; asalTeks: Dari Kandang 2 · A2 · 22 ekor; ringkasAsal: Kandang 2 · A2; jumlahKarantina: 0; labelSemua: Pilih semua |
| `Buat-Mutasi-Ternak` | 205 · Langkah 2 Pilih ternak | langkah=dua, keadaan=normal | langkah: 2; namaLangkah: Pilih ternak; jumlah: 3; labelMaju: Lanjut: Tujuan |
| `Buat-Mutasi-Tujuan` | 205 · Langkah 3 Tujuan dan alasan | langkah=tiga, keadaan=normal | langkah: 3; namaLangkah: Tujuan dan alasan; jumlah: 3; labelMaju: Simpan Mutasi |
| `Buat-Mutasi-Karantina` | 205 · Langkah 3 · alasan Karantina | langkah=tiga, keadaan=karantina | langkah: 3; namaLangkah: Tujuan dan alasan; jumlah: 1; kandangTujuan: Kandang 1; blokTujuan: K1 · 4/5; ketBlokTujuan: K1 adalah blok karantina · sisa 1 ekor |
| `Buat-Mutasi-Ditolak` | 205 · Langkah 3 · ditolak server | langkah=tiga, keadaan=ditolak | langkah: 3; namaLangkah: Tujuan dan alasan; jumlah: 1; kandangTujuan: Kandang 1; blokTujuan: K1 · 4/5; ketBlokTujuan: K1 adalah blok karantina · sisa 1 ekor |
| `Buat-Mutasi-Hewan` | 205 · Mutasi Hewan · Langkah 1 · bisa dijalankan (Play) | langkah=satu, keadaan=normal, jenis=hewan | asalTeks: Pilih ternak yang akan dipindah.; keterangan: Selesai adaptasi; ringkasAsal: Kandang 1 · K1; ternak: 6 item (); tampil: 6 ternak; blokTujuan: A2 · 22/30 |
| `Buat-Mutasi-Hewan-Ternak` | 205 · Mutasi Hewan · Langkah 2 · ternak karantina | langkah=dua, keadaan=normal, jenis=hewan | langkah: 2; namaLangkah: Pilih ternak; asalTeks: Pilih ternak yang akan dipindah.; keterangan: Selesai adaptasi; ringkasAsal: Kandang 1 · K1; jumlahKarantina: 3 |
| `Buat-Mutasi-Hewan-Tujuan` | 205 · Mutasi Hewan · Langkah 3 · keluar karantina | langkah=tiga, keadaan=normal, jenis=hewan | langkah: 3; namaLangkah: Tujuan dan alasan; asalTeks: Pilih ternak yang akan dipindah.; keterangan: Selesai adaptasi; ringkasAsal: Kandang 1 · K1; jumlahKarantina: 3 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
  - [Tombol] Langkah sebelumnya _(aksi: mundur)_
- **▸ Buat Mutasi**
  Langkah {{langkah}} dari 3 ·
  {{namaLangkah}}
  Jenis mutasi
  - [Tombol] Mutasi Kandang Pindah ke kandang lain _(radio, aksi: pKandang)_
  - [Tombol] Mutasi Blok Pindah dari satu blok ke blok lain _(radio, aksi: pBlok)_
  - [Tombol] Mutasi Hewan Pindahkan ternak tertentu, misalnya keluar dari karantina _(radio, aksi: pHewan)_
  Tanggal
  - [Tombol] Hari ini · 13 Nov 2026
  Kandang dan blok asal mengikuti lokasi ternak yang dipilih di langkah berikutnya.
  Kandang asal
  - [Tombol] Kandang 2
  Blok asal
  (opsional)
  - [Tombol] A2 (K2-A2) · 22/30
  {{asalTeks}}
  - [Tombol] Dikarantina (6) _(toggle/chip, aksi: pKarantinaSaja)_
  - [Tombol] Semua ternak _(toggle/chip, aksi: pSemuaTernak)_
  - [Input] input type=`text` placeholder=`Cari eartag…` aria-label=`Cari eartag`
  - [Tombol] {{labelSemua}} _(aksi: pilihSemua)_
  {{tampil}}
  - _Ulang:_ `{{ ternak }} as t`
  - [Tombol] {{ t.eartag }} {{ t.ket }} {{ t.lencana }} _(aksi: t.ganti)_
  Tidak ada eartag yang cocok.
  Ternak yang dipilih harus berada di kandang asal yang sama.
  - ⚠ _Pesan:_ Mutasi tidak dapat diproses. Blok K1 adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina.
  Kandang tujuan
  - [Tombol] {{kandangTujuan}}
  Blok tujuan
  - [Tombol] {{blokTujuan}}
  {{ketBlokTujuan}}
  Alasan mutasi
  - _Ulang:_ `{{ alasan }} as a`
  - [Tombol] {{ a.nama }} _(radio, aksi: a.ganti)_
  Alasan karantina
  - [Tombol] Sakit _(radio, aksi: pSakit)_
  - [Tombol] Melahirkan _(radio, aksi: pLahir)_
  Keterangan alasan
  - [Input] input type=`text` id=`b-keterangan`
  Catatan
  (opsional)
  - [Input] textarea id=`b-catatan`
- _Area:_ Ringkasan
  Ringkasan
  {{ringkasAsal}}
  →
  {{ringkasTujuan}}
  {{jumlah}} ekor · {{jenisLabel}} · 13 Nov 2026
  {{jumlah}} ekor akan mulai dikarantina.
  {{jumlahKarantina}} ekor akan selesai karantina.
  {{jumlah}} dipilih
  - [Tombol] {{labelMaju}} _(aksi: maju)_

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const BLOK = [
      ['DMB-0161', 'Jantan · 34,2 kg', 'Sehat'], ['DMB-0163', 'Betina · 31,0 kg', 'Sehat'], ['DMB-0164', 'Jantan · 36,8 kg', 'Sehat'], ['DMB-0165', 'Betina · 29,5 kg', 'Sehat'],
      ['DMB-0167', 'Jantan · 39,1 kg', 'Sehat'], ['DMB-0168', 'Jantan · 35,6 kg', 'Sehat'], ['DMB-0169', 'Betina · 32,3 kg', 'Sehat']
    ]
```
```js
const KARANTINA = [
      ['DMB-0171', 'Kandang 1 · K1 · 21,4 kg', 'Hari ke-6'], ['DMB-0172', 'Kandang 1 · K1 · 20,8 kg', 'Hari ke-6'], ['DMB-0173', 'Kandang 1 · K1 · 22,1 kg', 'Hari ke-6'],
      ['DMB-0117', 'Kandang 1 · K1 · 24,6 kg', 'Hari ke-9'], ['DMB-0143', 'Kandang 1 · K2 · 33,1 kg', 'Hari ke-3'], ['DMB-0128', 'Kandang 1 · K2 · 30,2 kg', 'Hari ke-12']
    ]
```
```js
const LAIN = [['DMB-0142', 'Kandang 2 · A1 · 38,5 kg', 'Sehat'], ['DMB-0155', 'Kandang 2 · A1 · 43,2 kg', 'Sehat'], ['DMB-0161', 'Kandang 2 · A2 · 34,2 kg', 'Sehat']]
```
```js
const DATA = hewan ? (saring === 'karantina' ? KARANTINA : KARANTINA.concat(LAIN))
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Buat-Mutasi.dc.html`_

---

## 21.6 `Detail-Mutasi` — AFMS-206 · Mutasi blok

**Android:** `DetailMutasiScreen` · `DetailMutasiViewModel` · `DetailMutasiUiState` · route `detail_mutasi/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {biasa, karantina, hewan, lama}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Mutasi` | 206 · Mutasi blok | — | jenis: Mutasi Blok; status: Tercatat; dari: Kandang 3; dariBlok: Blok B1 (K3-B1); ke: Kandang 3; keBlok: Blok B2 (K3-B2) |
| `Detail-Mutasi-Karantina` | 206 · Mutasi Hewan · masuk karantina | keadaan=karantina | jenis: Mutasi Hewan; dari: Kandang 2; dariBlok: Blok A1 (K2-A1); ke: Kandang 1; keBlok: Blok K1 (K1-K1); jumlah: 1 ekor dipindahkan |
| `Detail-Mutasi-Hewan` | 206 · Mutasi Hewan · keluar karantina | keadaan=hewan | jenis: Mutasi Hewan; dari: Kandang 1; dariBlok: Blok K2 (K1-K2); ke: Kandang 1; keBlok: Blok A2 (K1-A2); jumlah: 2 ekor dipindahkan |
| `Detail-Mutasi-Lama` | 206 · Mutasi lama berstatus Dikirim | keadaan=lama | jenis: Mutasi Kandang; status: Dikirim; dari: Kandang 1; dariBlok: Blok A2 (K1-A2); keBlok: Blok B1 (K3-B1); jumlah: 2 ekor dikirim |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Mutasi**
  - ⚠ _Pesan:_ Mutasi lama, status Dikirim. Penerimaan dan penyelesaiannya dilakukan lewat web.
  {{jenis}}
  {{status}}
  Asal
  {{dari}}
  {{dariBlok}}
  Tujuan
  {{ke}}
  {{keBlok}}
  {{jumlah}}
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Karantina**
  {{karantina}}
  {{eartagKarantina}}
- **Daftar Ternak**
  {{hitung}}
  - _Ulang:_ `{{ ternak }} as t`
  - [Tombol] {{ t.eartag }} {{ t.ket }} {{ t.kondisi }} {{ t.hasil }}
  {{pencatat}}

### Aturan & pesan (terdeteksi dari prototipe)

- Sudah sehat, kembali ke kawanan

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const SEHAT = ['#ECFDF5', '#047857']
```
```js
const DATA = {
      biasa: {
        jenis: 'Mutasi Blok', status: 'Tercatat', warna: ['#ECFDF5', '#047857'],
        dari: 'Kandang 3', dariBlok: 'Blok B1 (K3-B1)', ke: 'Kandang 3', keBlok: 'Blok B2 (K3-B2)', jumlah: '5 ekor dipindahkan',
        rincian: [
          { label: 'No. mutasi', nilai: 'MUTASI-2026-11-0009' }, { label: 'Tanggal', nilai: '12 Nov 2026' },
          { label: 'Alasan mutasi', nilai: 'Kapasitas' }, { label: 'PIC', nilai: 'Agus' }, { label: 'Catatan', nilai: 'Meratakan isi blok' }
        ],
        karantina: 'Mutasi ini tidak mengubah status karantina.', tKarantina: 400, wKarantina: '#4B5563', eartagKarantina: '',
        hitung: '5 ekor',
        ternak: [
          baris('DMB-0201', 'Blok saat ini B2 · 28,4 kg', 'Sehat', 'Dipindahkan'), baris('DMB-0203', 'Blok saat ini B2 · 30,1 kg', 'Sehat', 'Dipindahkan'),
          baris('DMB-0204', 'Blok saat ini B2 · 27,6 kg', 'Sehat', 'Dipindahkan'), baris('DMB-0207', 'Blok saat ini B2 · 31,9 kg', 'Sehat', 'Dipindahkan'),
          baris('DMB-0210', 'Blok saat ini B2 · 29,3 kg', 'Sehat', 'Dipindahkan')
        ],
        pencatat: 'Dicatat oleh Agus · 12 Nov 2026 07.40'
      },
      karantina: {
        jenis: 'Mutasi Hewan', status: 'Tercatat', warna: ['#ECFDF5', '#047857'],
        dari: 'Kandang 2', dariBlok: 'Blok A1 (K2-A1)', ke: 'Kandang 1', keBlok: 'Blok K1 (K1-K1)', jumlah: '1 ekor dipindahkan',
        rincian: [
          { label: 'No. mutasi', nilai: 'MUTASI-2026-11-0007' }, { label: 'Tanggal', nilai: '5 Nov 2026' },
    // … dipotong, lihat prototipe
```

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Mutasi.dc.html`_

---
