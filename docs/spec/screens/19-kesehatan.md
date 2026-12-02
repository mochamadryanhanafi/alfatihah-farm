# 19 · AFMS-109 · 110 · 111 · 112 · 113 Kesehatan & Karantina

> **Halaman kanvas:** `kesehatan` · **Artboard:** 18 · **Komponen layar unik:** 5  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/04-ternak-kesehatan-keluar.md`](../rinci/04-ternak-kesehatan-keluar.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KesehatanScreen` | 3 | — | ya |
| `CatatKesehatanScreen` | 5 | — | — |
| `DetailKesehatanScreen` | 3 | — | — |
| `KarantinaScreen` | 3 | — | ya |
| `DetailKarantinaScreen` | 4 | — | — |

## 19.1 `Kesehatan` — AFMS-109 · Layar pertama · chip bisa dicoba (Play)

**Android:** `KesehatanScreen` · `KesehatanViewModel` · `KesehatanUiState` · route `kesehatan`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, minggu, bulan, tahun, semua}; `keadaan` ∈ {normal, kosong}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Kesehatan-Layar` | 109 · Layar pertama · chip bisa dicoba (Play) | periode=bulan | keterangan: Menampilkan 6 dari 23 penanganan; slot4: laporan |
| `Kesehatan` | 109 · Seluruh isi | — | (sama dengan varian pertama) |
| `Kesehatan-Kosong` | 109 · Periode tanpa penanganan | periode=hari, keadaan=kosong | keterangan: Menampilkan 0 dari 1 penanganan |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Kesehatan & Treatment**
  - [Tombol] Filter
  - [Tombol] Hari Ini _(toggle/chip, aksi: pHari)_
  - [Tombol] Minggu Ini _(toggle/chip, aksi: pMinggu)_
  - [Tombol] Bulan Ini _(toggle/chip, aksi: pBulan)_
  - [Tombol] Tahun Ini _(toggle/chip, aksi: pTahun)_
  - [Tombol] Semua _(toggle/chip, aksi: pSemua)_
  - [Tombol] Pilih Tanggal
- _Area:_ Ringkasan
  Dikarantina
  6
  Sakit
  4
  Penanganan
  23
  Sembuh
  5
  Dikarantina dan Sakit: posisi sekarang. Penanganan dan Sembuh: bulan ini.
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.tanggal }} {{ it.jenis }} {{ it.tindakan }} Petugas: {{ it.petugas }} {{ it.status }}
  {{ keterangan }}
  Belum ada penanganan pada periode ini
  Pilih periode lain, atau catat penanganan baru.
  - [Tombol] Catat Kesehatan

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const AKTIF = ['#ECFDF5', '#047857']
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Kesehatan.dc.html`_

---

## 19.2 `Catat-Kesehatan` — AFMS-110 · Awal · bisa dicoba (Play)

**Android:** `CatatKesehatanScreen` · `CatatKesehatanViewModel` · `CatatKesehatanUiState` · route `catat_kesehatan?ternakId=`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, karantina, mati, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Kesehatan` | 110 · Awal · bisa dicoba (Play) | — | jenis: Pilih jenis; penyakit: Pilih atau ketik baru; obat: Pilih obat; labelSimpan: Simpan |
| `Catat-Kesehatan-Terisi` | 110 · Terisi, status Aktif | keadaan=terisi | ternak: 2 item (); jenis: Pengobatan; penyakit: Nafsu makan turun; tindakan: Suntik vitamin; obat: B-Kompleks; dosis: 2 ml |
| `Catat-Kesehatan-Karantina` | 110 · Status Karantina | keadaan=karantina | ternak: 2 item (); jenis: Pengobatan; penyakit: Nafsu makan turun; tindakan: Suntik vitamin; obat: B-Kompleks; dosis: 2 ml |
| `Catat-Kesehatan-Mati` | 110 · Status Mati | keadaan=mati | ternak: 2 item (); jenis: Pengobatan; penyakit: Nafsu makan turun; tindakan: Suntik vitamin; obat: B-Kompleks; dosis: 2 ml |
| `Catat-Kesehatan-Salah` | 110 · Isian wajib kosong | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Kesehatan**
  Tanggal
  - [Tombol] Hari ini, 13 Nov 2026
  Ternak
  - [Input] input type=`text` placeholder=`Ketik atau scan eartag` id=`k-eartag`
  - [Tombol] Scan QR eartag
  - [Tombol] Tambah _(aksi: tambah)_
  - _Ulang:_ `{{ ternak }} as t`
  {{ t.eartag }}
  - [Tombol] {{ t.aria }} _(aksi: t.hapus)_
  - ⚠ _Pesan:_ Tambahkan minimal satu ternak.
  Bisa lebih dari satu ternak untuk penanganan yang sama.
  Jenis penanganan
  - [Tombol] {{jenis}}
  - ⚠ _Pesan:_ Jenis penanganan wajib dipilih.
  Penyakit / keluhan
  (opsional)
  - [Tombol] {{penyakit}}
  Tindakan
  (opsional)
  - [Input] input type=`text` id=`k-tindakan`
  Obat
  (opsional)
  - [Tombol] {{obat}}
  Dosis
  - [Input] input type=`text` id=`k-dosis`
  Petugas
  - [Tombol] Slamet
  Status sesudah penanganan
  - [Tombol] Aktif Ternak tetap di kandangnya. _(radio, aksi: pilihAktif)_
  - [Tombol] Karantina Ternak dipindah ke blok karantina. _(radio, aksi: pilihKarantina)_
  - [Tombol] Mati Dicatat lewat form Catat Kematian. _(radio, aksi: pilihMati)_
  Kandang karantina
  - [Tombol] Kandang 1
  Blok karantina
  - [Tombol] K2
  - ⚠ _Pesan:_ Status Mati tidak disimpan di catatan kesehatan. Anda akan diarahkan ke form Catat Kematian, dengan ternak yang sudah dipilih.
  Hasil / catatan
  (opsional)
  - [Input] textarea id=`k-hasil`
  - [Tombol] {{labelSimpan}}
  - ⚠ _Pesan:_ Catatan kesehatan tersimpan.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Catat-Kesehatan.dc.html`_

---

## 19.3 `Detail-Kesehatan` — AFMS-111 · Detail Kesehatan · bisa dicoba (Play)

**Android:** `DetailKesehatanScreen` · `DetailKesehatanViewModel` · `DetailKesehatanUiState` · route `detail_kesehatan/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, konfirmasi, sembuh}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Kesehatan` | 111 · Detail Kesehatan · bisa dicoba (Play) | — | (sama dengan varian pertama) |
| `Detail-Kesehatan-Konfirmasi` | 111 · Konfirmasi Tandai Sembuh | keadaan=konfirmasi | (sama dengan varian pertama) |
| `Detail-Kesehatan-Sembuh` | 111 · Sudah sembuh | keadaan=sembuh | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Kesehatan**
  - [Tombol] Tindakan lain: Ubah
  - ⚠ _Pesan:_ Sudah ditandai sembuh
  - [Tombol] DMB-0143 Betina · Garut · Kandang 1 · K2
  Tanggal
  13 Nov 2026
  Jenis
  Pengobatan
  Penyakit / keluhan
  Nafsu makan turun
  Tindakan
  Suntik vitamin
  Obat · dosis
  B-Kompleks · 2 ml
  Petugas
  Slamet
  Status sesudah
  Karantina
  Blok karantina
  Kandang 1 · K2
  Hasil / catatan
  Dipantau ulang besok pagi.
  Dicatat oleh Slamet · 13 Nov 2026 09.12
  - [Tombol] Tandai Sembuh _(aksi: buka)_
- _Sheet/Dialog:_ **alertdialog**
- **Tandai DMB-0143 sembuh?**
  Kondisi ternak kembali Sehat dan karantina yang terkait diakhiri.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Tandai Sembuh _(aksi: sembuhkan)_

### Padanan Jetpack Compose

- Konfirmasi → `AlertDialog`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)

_File referensi: `prototype-src/Detail-Kesehatan.dc.html`_

---

## 19.4 `Karantina` — AFMS-112 · Karantina · chip bisa dicoba (Play)

**Android:** `KarantinaScreen` · `KarantinaViewModel` · `KarantinaUiState` · route `karantina`  
**Parameter/varian yang didukung prototipe:** `status` ∈ {aktif, clearance, mati, semua}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Karantina-Layar` | 112 · Karantina · chip bisa dicoba (Play) | status=aktif | keterangan: Menampilkan 6 dari 6 episode |
| `Karantina` | 112 · Seluruh isi · sedang dikarantina | — | (sama dengan varian pertama) |
| `Karantina-Semua` | 112 · Chip Semua | status=semua | daftar: 8 item (); keterangan: Menampilkan 8 dari 25 episode |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Karantina**
  - [Tombol] Filter
  - [Tombol] Karantina _(toggle/chip, aksi: pAktif)_
  - [Tombol] Clearance _(toggle/chip, aksi: pClear)_
  - [Tombol] Mati _(toggle/chip, aksi: pMati)_
  - [Tombol] Semua _(toggle/chip, aksi: pSemua)_
- _Area:_ Ringkasan
  Dikarantina
  6
  Sembuh
  5
  Mati
  1
  Rata-rata
  6,5 hari
  Sembuh: bulan ini. Mati: saat karantina. Rata-rata: lama karantina yang sudah selesai.
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.lama }} {{ it.lokasi }} {{ it.kondisi }} Petugas: {{ it.petugas }} {{ it.status }}
  {{ keterangan }}

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const GAYA = { aktif: ['Karantina', '#FFFBEB', '#B45309'], clearance: ['Clearance', '#ECFDF5', '#047857'], mati: ['Mati', '#FEF2F2', '#B91C1C'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Karantina.dc.html`_

---

## 19.5 `Detail-Karantina` — AFMS-113 · Detail Karantina · bisa dicoba (Play)

**Android:** `DetailKarantinaScreen` · `DetailKarantinaViewModel` · `DetailKarantinaUiState` · route `detail_karantina/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {aktif, selesai}; `lapisan` ∈ {none, akhiri}; `cara` ∈ {asal, lain, tetap}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Karantina` | 113 · Detail Karantina · bisa dicoba (Play) | — | lama: Karantina Hari ke-3; status: Karantina; hasil: Belum selesai |
| `Detail-Karantina-Akhiri` | 113 · Sheet Akhiri · kembali ke blok asal | lapisan=akhiri, cara=asal | (sama dengan varian pertama) |
| `Detail-Karantina-Akhiri-Lain` | 113 · Sheet Akhiri · pindah ke kandang lain | lapisan=akhiri, cara=lain | (sama dengan varian pertama) |
| `Detail-Karantina-Selesai` | 113 · Karantina selesai | keadaan=selesai | lama: Selesai 13 Nov 2026 · 2 hari; status: Clearance; hasil: Clearance |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Karantina**
  DMB-0143
  Betina · Garut
  {{lama}}
  {{status}}
- _Area:_ Ringkasan
  Blok karantina
  Kandang 1 · K2
  Asal
  Kandang 1 · A2
  Mulai
  11 Nov 2026
  Hasil
  {{hasil}}
- **Penanganan Selama Karantina**
  - [Tombol] Pengobatan · Nafsu makan turun Suntik vitamin · B-Kompleks 2 ml 13 Nov 2026 · Slamet
  - [Tombol] Pemeriksaan · Nafsu makan turun Dipindah ke karantina 11 Nov 2026 · Slamet
  - [Tombol] Akhiri Karantina _(aksi: buka)_
- _Sheet/Dialog:_ **dialog**
- **Akhiri Karantina**
  - [Tombol] Tutup _(aksi: tutup)_
  Tanggal selesai
  - [Tombol] Hari ini, 13 Nov 2026
  Health clearance
  - [Tombol] Ya, sudah sehat _(toggle/chip, aksi: clearYa)_
  - [Tombol] Tidak _(toggle/chip, aksi: clearTidak)_
  Setelah karantina
  - [Tombol] Kembali ke blok asal Kandang 1 · A2 _(radio, aksi: pAsal)_
  - [Tombol] Pindah ke kandang lain Pilih kandang dan blok tujuan. _(radio, aksi: pLain)_
  - [Tombol] Kandang tujuan
  - [Tombol] Blok tujuan
  - [Tombol] Tetap di blok ini Ternak tidak dipindahkan. _(radio, aksi: pTetap)_
  Catatan
  (opsional)
  - [Input] input type=`text` id=`a-catatan`
  - [Tombol] Akhiri Karantina _(aksi: selesai)_

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`

_File referensi: `prototype-src/Detail-Karantina.dc.html`_

---
