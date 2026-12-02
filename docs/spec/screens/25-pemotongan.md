# 25 · AFMS-401 · 402 · 403 · 404 Pemotongan

> **Halaman kanvas:** `pemotongan` · **Artboard:** 13 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/07-pemotongan-karkas.md`](../rinci/07-pemotongan-karkas.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `DetailBatchPotongScreen` | 7 | — | — |
| `PemotonganScreen` | 3 | — | ya |
| `JadwalkanPotongScreen` | 3 | — | — |

## 25.1 `Detail-Batch-Potong` — AFMS-403 · Sedang dipotong · Isi, Simpan & Berikutnya, Selesaikan bisa dijalankan (Play)

**Android:** `DetailBatchPotongScreen` · `DetailBatchPotongViewModel` · `DetailBatchPotongUiState` · route `detail_batch_potong/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {terjadwal, proses, selesai}; `lapisan` ∈ {none, bobot, bobot-salah, selesaikan}; `baru` ∈ {tidak, ya}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Batch-Potong` | 403 · Sedang dipotong · Isi, Simpan & Berikutnya, Selesaikan bisa dijalankan (P… | — | kode: POTONG-2026-11-0004; tanggal: 13 Nov 2026; status: Dipotong; nJumlah: 6; nPotong: 2; totalKarkas: 43,4 kg |
| `Detail-Batch-Potong-Penuh` | 403 · Sedang dipotong · seluruh isi | keadaan=proses, baru=tidak | (sama dengan varian pertama) |
| `Detail-Batch-Potong-Terjadwal` | 403 · Baru dijadwalkan | keadaan=terjadwal, baru=ya | status: Terjadwal; nPotong: 0; totalKarkas: 0,0 kg; pesan: Batch potong POTONG-2026-11-0004 dijadwalkan untuk 6 ekor.; sisa: 6 ekor belum diisi; lepas: 6 ekor belum dipotong — dilepas dari batch dan tetap tersed… |
| `Detail-Batch-Potong-Selesai` | 403 · Batch selesai | keadaan=selesai, baru=tidak | status: Selesai; nPotong: 6; totalKarkas: 126,9 kg; sisa: 0 ekor belum diisi; lepas: 0 ekor belum dipotong — dilepas dari batch dan tetap tersed… |
| `Detail-Batch-Potong-Bobot` | 404 · Input Bobot Potong | keadaan=proses, lapisan=bobot, baru=tidak | targetEartag: DMB-0027; targetKet: Kandang 1 · A1 · bobot terakhir 41,2 kg; hidup: 41,2 |
| `Detail-Batch-Potong-Bobot-Salah` | 404 · Bobot karkas kosong | keadaan=proses, lapisan=bobot-salah, baru=tidak | targetEartag: DMB-0027; targetKet: Kandang 1 · A1 · bobot terakhir 41,2 kg; hidup: 41,2 |
| `Detail-Batch-Potong-Selesaikan` | 403 · Sheet Selesaikan Batch | keadaan=proses, lapisan=selesaikan, baru=tidak | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Batch Potong**
  {{kode}}
  - [Tombol] Tindakan lain: batalkan batch
  - ⚠ _Pesan:_ {{pesan}}
  Tanggal potong {{tanggal}} · Dijual
  {{status}}
  - _Ulang:_ `{{ tahap }} as t`
  {{ t.tanda }}
  {{ t.nama }}
  Jumlah
  {{nJumlah}}
  Dipotong
  {{nPotong}}
  Karkas tercatat
  {{nPotong}}
  Total karkas
  {{totalKarkas}}
- **Daftar Ternak**
  {{nJumlah}} ekor dalam batch
  Ketuk Isi pada ternak yang sudah dipotong, periksa bobot hidup, lalu isi bobot karkas.
  - _Ulang:_ `{{ ternak }} as t`
  {{ t.eartag }}
  {{ t.status }}
  {{ t.ket }}
  - [Tombol] {{ t.tombol }} _(aksi: t.buka)_
- **Ringkasan Hasil Potong**
  - _Ulang:_ `{{ ringkasan }} as r`
  {{ r.label }}
  {{ r.nilai }}
  {{sisa}}
  - [Tombol] Selesaikan Batch _(aksi: bukaSelesai)_
  - [Tombol] Terima ke Cold Storage ({{nPotong}})
- _Sheet/Dialog:_ **dialog**
- **Input Bobot Potong**
  {{targetEartag}} · {{targetKet}}
  - [Tombol] Tutup _(aksi: tutup)_
  Bobot hidup (kg)
  - [Input] input type=`text` inputmode=`decimal` id=`p-hidup`
  sebelum potong
  Bobot karkas (kg)
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` id=`p-karkas`
  setelah potong
  - ⚠ _Pesan:_ Bobot hidup dan bobot karkas wajib diisi, lebih dari 0.
  Bobot hidup terisi dari bobot terakhir ternak. Koreksi bila hasil timbang sebelum potong berbeda. Karkas langsung tercatat di menu Karkas.
  - [Tombol] Simpan _(aksi: simpanBobot)_
  - [Tombol] Simpan & Berikutnya _(aksi: simpanLanjut)_
- _Sheet/Dialog:_ **dialog**
- **Selesaikan Batch Potong**
  - [Tombol] Tutup _(aksi: tutup)_
  - ⚠ _Pesan:_ {{lepas}}
  Jasa potong per ekor
  (opsional)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`p-jasa`
  Dicatat ke Biaya (kelompok Pemotongan) = jasa × {{nPotong}} ekor.
  Catatan
  (opsional)
  - [Input] input type=`text` id=`p-catatan-selesai`
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Selesaikan Batch _(aksi: selesaikan)_

### Aturan & pesan (terdeteksi dari prototipe)

- sudah dipotong — karkas
- ekor belum dipotong — dilepas dari batch dan tetap tersedia di kandang.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      ['DMB-0021', 'Kandang 1 · A1', '42,0'], ['DMB-0024', 'Kandang 1 · A1', '43,5'], ['DMB-0027', 'Kandang 1 · A1', '41,2'],
      ['DMB-0030', 'Kandang 1 · A1', '40,6'], ['DMB-0033', 'Kandang 1 · A1', '39,8'], ['DMB-0036', 'Kandang 1 · A1', '44,1']
    ]
```
```js
const AWAL = {
      terjadwal: {},
      proses: { 'DMB-0021': ['42,0', '21,6'], 'DMB-0024': ['43,5', '21,8'] },
      selesai: { 'DMB-0021': ['42,0', '21,6'], 'DMB-0024': ['43,5', '21,8'], 'DMB-0027': ['41,2', '20,9'], 'DMB-0030': ['40,6', '20,4'], 'DMB-0033': ['39,8', '19,7'], 'DMB-0036': ['44,1', '22,5'] }
    }
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Batch-Potong.dc.html`_

---

## 25.2 `Pemotongan` — AFMS-401 · Layar pertama · chip status bisa dicoba (Play)

**Android:** `PemotonganScreen` · `PemotonganViewModel` · `PemotonganUiState` · route `pemotongan`  
**Parameter/varian yang didukung prototipe:** `status` ∈ {semua, terjadwal, dipotong, selesai}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pemotongan-Layar` | 401 · Layar pertama · chip status bisa dicoba (Play) | status=semua, keadaan=normal | nAktif: 2; nHariIni: 1; nBulan: 14; keterangan: Menampilkan 5 batch |
| `Pemotongan` | 401 · Seluruh isi | — | (sama dengan varian pertama) |
| `Pemotongan-Kosong` | 401 · Belum ada batch | status=semua, keadaan=kosong | nAktif: 0; nHariIni: 0; nBulan: 0; keterangan: Menampilkan 0 batch |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pemotongan**
  - [Tombol] Filter tanggal potong
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan
  Batch aktif
  {{nAktif}}
  Jadwal hari ini
  {{nHariIni}}
  Dipotong bulan ini
  {{nBulan}}
  ekor
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.kode }} {{ it.status }} Tanggal potong {{ it.tanggal }} · {{ it.alasan }} {{ it.hitung }}
  {{ keterangan }}
  Belum ada batch potong
  Pilih ternak dan tanggal lewat tombol Jadwalkan Potong.
  - [Tombol] Jadwalkan Potong

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = { 'Terjadwal': ['#F0F9FF', '#0369A1'], 'Dipotong': ['#FFFBEB', '#B45309'], 'Karkas Tercatat': ['#FFFBEB', '#B45309'], 'Selesai': ['#ECFDF5', '#047857'], 'Dibatalkan': ['#F3F4F6', '#374151'] }
```
```js
const KUNCI = { terjadwal: 'Terjadwal', dipotong: 'Dipotong', 'karkas': 'Karkas Tercatat', selesai: 'Selesai', batal: 'Dibatalkan' }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Pemotongan.dc.html`_

---

## 25.3 `Jadwalkan-Potong` — AFMS-402 · Layar pertama · bisa dicoba (Play)

**Android:** `JadwalkanPotongScreen` · `JadwalkanPotongViewModel` · `JadwalkanPotongUiState` · route `jadwalkan_potong`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Jadwalkan-Potong` | 402 · Layar pertama · bisa dicoba (Play) | — | labelSemua: Pilih semua yang tampil; tampil: Menampilkan 9 dari 114; jumlah: 0 |
| `Jadwalkan-Potong-Terisi` | 402 · Terisi · seluruh isi | keadaan=terisi | jumlah: 6 |
| `Jadwalkan-Potong-Salah` | 402 · Belum ada ternak dipilih | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Jadwalkan Potong**
- **1. Jadwal**
  Tanggal potong
  - [Tombol] Hari ini · 13 Nov 2026
  Pemotongan dicatat pada tanggal ini.
  Alasan potong
  - [Tombol] Dijual _(radio, aksi: pJual)_
  - [Tombol] Sakit _(radio, aksi: pSakit)_
  Catatan
  (opsional)
  - [Input] input type=`text` id=`j-catatan`
- **2. Pilih Ternak**
  Hanya ternak yang ada di kandang dan belum masuk batch potong lain.
  - ⚠ _Pesan:_ Pilih minimal satu ternak untuk dijadwalkan potong.
  - [Input] input type=`text` placeholder=`Cari eartag…` aria-label=`Cari eartag`
  - _Ulang:_ `{{ kandangChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - [Tombol] {{labelSemua}} _(aksi: pilihSemua)_
  {{tampil}}
  - _Ulang:_ `{{ ternak }} as t`
  - [Tombol] {{ t.eartag }} {{ t.ket }} {{ t.bobot }} _(aksi: t.ganti)_
  Tidak ada ternak tersedia dengan saringan ini.
  {{jumlah}} ekor
  dipilih
  - [Tombol] Jadwalkan Potong

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      ['DMB-0021', 'Kandang 1', 'A1', 'Jantan · Garut', '42,0 kg'],
      ['DMB-0024', 'Kandang 1', 'A1', 'Jantan · Garut', '43,5 kg'],
      ['DMB-0027', 'Kandang 1', 'A1', 'Jantan · Ekor Gemuk', '41,2 kg'],
      ['DMB-0030', 'Kandang 1', 'A1', 'Jantan · Garut', '40,6 kg'],
      ['DMB-0033', 'Kandang 1', 'A1', 'Jantan · Garut', '39,8 kg'],
      ['DMB-0036', 'Kandang 1', 'A1', 'Jantan · Ekor Gemuk', '44,1 kg'],
      ['DMB-0155', 'Kandang 2', 'A1', 'Jantan · Garut', '43,2 kg'],
      ['DMB-0167', 'Kandang 2', 'A2', 'Jantan · Garut', '39,1 kg'],
      ['DMB-0207', 'Kandang 3', 'B2', 'Jantan · Ekor Gemuk', '31,9 kg']
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Jadwalkan-Potong.dc.html`_

---
