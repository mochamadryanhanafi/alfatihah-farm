# 24 · AFMS-308 · 309 · 310 Pemberian Pakan

> **Halaman kanvas:** `pemberian-pakan` · **Artboard:** 12 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/06-stok-pakan.md`](../rinci/06-stok-pakan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `CatatPemberianPakanScreen` | 4 | — | — |
| `PemberianPakanScreen` | 4 | abk, farm-manager | ya |
| `DetailPemberianPakanScreen` | 4 | abk, farm-manager | — |

## 24.1 `Catat-Pemberian-Pakan` — AFMS-309 · Layar pertama · bisa diisi (Play)

**Android:** `CatatPemberianPakanScreen` · `CatatPemberianPakanViewModel` · `CatatPemberianPakanUiState` · route `catat_pemberian_pakan`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, lebih, kosong}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Pemberian-Pakan` | 309 · Layar pertama · bisa diisi (Play) | — | tujuan: Pakan harian; ringkas: Belum ada pakan yang diisi |
| `Catat-Pemberian-Pakan-Terisi` | 309 · Terisi · seluruh isi | keadaan=terisi | ringkas: 3 jenis pakan · 37,5 kg |
| `Catat-Pemberian-Pakan-Lebih` | 309 · Melebihi stok | keadaan=lebih | ringkas: Ada jumlah yang melebihi stok. |
| `Catat-Pemberian-Pakan-Kosong` | 309 · Belum ada jumlah diisi | keadaan=kosong | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Pemberian Pakan**
  Waktu pemberian
  - _Ulang:_ `{{ waktu }} as w`
  - [Tombol] {{ w.nama }} _(radio, aksi: w.ganti)_
  Tanggal
  - [Tombol] Hari ini
  Petugas
  Agus
  Kandang
  - [Tombol] Kandang 2
  Blok
  (opsional)
  - [Tombol] Tanpa blok
- **Jumlah Pakan**
  Kosongkan pakan yang tidak diberikan. Stok berkurang saat disimpan.
  - ⚠ _Pesan:_ Isi jumlah minimal satu jenis pakan.
  - _Ulang:_ `{{ pakan }} as p`
  {{ p.nama }}
  {{ p.stok }}
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` aria-label=`{{ p.label }}`
  - [Tombol] Ganti satuan _(aksi: p.gantiSatuan)_
  {{ p.satuan }}
  - ⚠ _Pesan:_ {{ p.pesan }}
  Tujuan
  - [Input] input type=`text` id=`p-tujuan`
  Keterangan
  (opsional)
  - [Input] input type=`text` id=`p-keterangan`
  {{ringkas}}
  - [Tombol] Simpan Pemberian Pakan

### Aturan & pesan (terdeteksi dari prototipe)

- Ada jumlah yang melebihi stok.
- Belum ada pakan yang diisi

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const ITEM = [
      { id: 'konsentrat', nama: 'Konsentrat', stok: 420, kemasan: 50 },
      { id: 'rumput', nama: 'Rumput Odot', stok: 180, kemasan: 0 },
      { id: 'silase', nama: 'Silase Jagung', stok: 640, kemasan: 0 },
      { id: 'ampas', nama: 'Ampas Tahu', stok: 35, kemasan: 0 }
    ]
```
```js
const AWAL = {
      awal: {}, kosong: {},
      terisi: { konsentrat: '12', rumput: '20', silase: '5,5' },
      lebih: { konsentrat: '12', rumput: '20', ampas: '40' }
    }
```

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Catat-Pemberian-Pakan.dc.html`_

---

## 24.2 `Pemberian-Pakan` — AFMS-308 · Layar pertama · chip periode bisa dicoba (Play)

**Android:** `PemberianPakanScreen` · `PemberianPakanViewModel` · `PemberianPakanUiState` · route `pemberian_pakan`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, minggu, bulan}; `peran` ∈ {farm-manager, abk, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pemberian-Pakan-Layar` | 308 · Layar pertama · chip periode bisa dicoba (Play) | periode=hari, peran=farm-manager, keadaan=normal | namaPeriode: hari ini; totalKg: 93,0; nilai: Rp 250.200; slot4: laporan |
| `Pemberian-Pakan` | 308 · Farm Manager · seluruh isi | — | (sama dengan varian pertama) |
| `Pemberian-Pakan-ABK` | 308 · ABK · tanpa nilai rupiah | periode=hari, peran=abk, keadaan=normal | slot4: tugas |
| `Pemberian-Pakan-Kosong` | 308 · Periode kosong | periode=hari, peran=abk, keadaan=kosong | nilai: Rp 0; slot4: tugas |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pemberian Pakan**
  - [Tombol] Filter kandang, waktu, dan jenis pakan
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Pakan terpakai {{namaPeriode}}
  {{totalKg}}
  kg
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.nama }}
  {{ r.jumlah }}
  Belum ada pemberian pakan pada periode ini.
  Nilai pemakaian {{namaPeriode}}
  {{nilai}}
  Jumlah terpakai × harga beli rata-rata; bukan pengeluaran kas baru.
  - _Ulang:_ `{{ grup }} as g`
- **{{ g.tanggal }}**
  - _Ulang:_ `{{ g.items }} as it`
  - [Tombol] {{ it.waktu }} {{ it.kandang }} {{ it.total }} {{ it.isi }} {{ it.petugas }}
  Belum ada pemberian pakan pada periode ini
  Catat pakan yang diberikan lewat tombol Catat Pemberian.
  - [Tombol] Catat Pemberian

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const RINGKAS = {
      hari: { nama: 'hari ini', kg: '93,0', nilai: 'Rp 250.200', rincian: [['Rumput Odot', '54 kg'], ['Konsentrat', '33 kg'], ['Silase Jagung', '6 kg']] },
      minggu: { nama: 'minggu ini', kg: '612,5', nilai: 'Rp 1.642.000', rincian: [['Rumput Odot', '348 kg'], ['Konsentrat', '216 kg'], ['Silase Jagung', '41,5 kg'], ['Ampas Tahu', '7 kg']] },
      bulan: { nama: 'bulan ini', kg: '1.284,0', nilai: 'Rp 3.451.600', rincian: [['Rumput Odot', '731 kg'], ['Konsentrat', '452 kg'], ['Silase Jagung', '86 kg'], ['Ampas Tahu', '15 kg']] }
    }
```
```js
const HARI_INI = { tanggal: 'Hari ini · 13 Nov 2026', items: [
      { waktu: 'Pagi', kandang: 'Kandang 1', total: '36 kg', isi: 'Konsentrat 14 kg · Rumput Odot 22 kg', petugas: 'Slamet' },
      { waktu: 'Pagi', kandang: 'Kandang 2', total: '38 kg', isi: 'Konsentrat 12 kg · Rumput Odot 20 kg · Silase Jagung 6 kg', petugas: 'Agus' },
      { waktu: 'Pagi', kandang: 'Kandang 3', total: '19 kg', isi: 'Konsentrat 7 kg · Rumput Odot 12 kg', petugas: 'Agus' }
    ] }
```
```js
const KEMARIN = { tanggal: '12 Nov 2026', items: [
      { waktu: 'Sore', kandang: 'Kandang 2', total: '37,5 kg', isi: 'Konsentrat 12 kg · Rumput Odot 20 kg · Silase Jagung 5,5 kg', petugas: 'Agus · Pakan sore' },
      { waktu: 'Sore', kandang: 'Kandang 1', total: '35 kg', isi: 'Konsentrat 14 kg · Rumput Odot 21 kg', petugas: 'Slamet' }
    ] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Pemberian-Pakan.dc.html`_

---

## 24.3 `Detail-Pemberian-Pakan` — AFMS-310 · Farm Manager · tombol hapus bisa dicoba (Play)

**Android:** `DetailPemberianPakanScreen` · `DetailPemberianPakanViewModel` · `DetailPemberianPakanUiState` · route `detail_pemberian_pakan/{id}`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, super-admin}; `baru` ∈ {tidak, ya}; `lapisan` ∈ {none, hapus, hapus-salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Pemberian-Pakan` | 310 · Farm Manager · tombol hapus bisa dicoba (Play) | — | pesan: Pemberian pakan PAKAN-2026-11-0037 dicatat: 3 jenis pakan, …; hitung: 3 jenis pakan; total: 37,5 kg · Rp 96.250; isiHapus: Hapus  dari pemberian pakan ini? |
| `Detail-Pemberian-Pakan-Baru` | 310 · Baru disimpan | peran=farm-manager, baru=ya | (sama dengan varian pertama) |
| `Detail-Pemberian-Pakan-ABK` | 310 · ABK · tanpa nilai rupiah | peran=abk, baru=ya | pesan: Pemberian pakan PAKAN-2026-11-0037 dicatat: 3 jenis pakan.; total: 37,5 kg |
| `Detail-Pemberian-Pakan-Hapus` | 310 · Hapus catatan (alasan wajib) | peran=farm-manager, baru=tidak, lapisan=hapus-salah | isiHapus: Hapus Silase Jagung dari pemberian pakan ini? |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Pemberian Pakan**
  PAKAN-2026-11-0037
  - ⚠ _Pesan:_ {{pesan}}
  Sore
  Kandang 2
  13 Nov 2026 · tanpa blok · petugas Agus
  Tujuan
  Pakan harian
  Keterangan
  -
- **Rincian Pakan**
  {{hitung}}
  - _Ulang:_ `{{ baris }} as b`
  {{ b.nama }}
  {{ b.harga }}
  {{ b.jumlah }}
  {{ b.nilai }}
  - [Tombol] {{ b.labelHapus }} _(aksi: b.hapus)_
  Total
  {{total}}
  Nilai pemakaian = jumlah × harga beli rata-rata; tidak dicatat sebagai biaya baru karena biaya sudah diakui saat pembelian.
  - [Tombol] Catat Pemberian Lagi
- _Sheet/Dialog:_ **dialog**
- **Hapus catatan**
  - [Tombol] Tutup _(aksi: tutup)_
  {{isiHapus}} Stok akan dikembalikan.
  Alasan menghapus
  - [Input] textarea id=`d-alasan`
  - ⚠ _Pesan:_ Alasan wajib diisi.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Hapus _(aksi: yakinHapus)_

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      ['Konsentrat', '12 kg', 'Rp 6.000 / kg', 'Rp 72.000', 12, 72000],
      ['Rumput Odot', '20 kg', 'Rp 800 / kg', 'Rp 16.000', 20, 16000],
      ['Silase Jagung', '5,5 kg', 'Rp 1.500 / kg', 'Rp 8.250', 5.5, 8250]
    ]
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Pemberian-Pakan.dc.html`_

---
