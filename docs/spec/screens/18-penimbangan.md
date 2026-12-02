# 18 · AFMS-106 · 107 · 108 Penimbangan

> **Halaman kanvas:** `penimbangan` · **Artboard:** 13 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/03-ternak-data-timbang.md`](../rinci/03-ternak-data-timbang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `InputTimbangScreen` | 6 | — | — |
| `KoreksiTimbangSheet` | 2 | — | — |
| `PenimbanganScreen` | 5 | — | ya |

## 18.1 `Input-Timbang` — AFMS-107 · Awal · bisa dicoba (Play)

**Android:** `InputTimbangScreen` · `InputTimbangViewModel` · `InputTimbangUiState` · route `input_timbang?ternakId=`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, tidak-ditemukan, ditolak, peringatan, berhasil}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Input-Timbang` | 107 · Awal · bisa dicoba (Play) | — | selisih: 0,0 kg (0,0%) dari timbang sebelumnya; pesanBobot: Bobot  kg untuk  tidak wajar (batas: 0–250 kg). Periksa kem… |
| `Input-Timbang-Terisi` | Ternak ditemukan, bobot terisi | keadaan=terisi | eartag: DMB-0142; bobot: 39,4; infoTernak: Jantan · Garut · Kandang 2 · A1; bobotLalu: 38,5 kg; tanggalLalu: 10 Nov 2026; selisih: +0,9 kg (+2,3%) dari timbang sebelumnya |
| `Input-Timbang-Tidak-Ditemukan` | Eartag tidak ditemukan | keadaan=tidak-ditemukan | eartag: DMB-9999; pesanBobot: Bobot  kg untuk DMB-9999 tidak wajar (batas: 0–250 kg). Per… |
| `Input-Timbang-Ditolak` | Bobot ditolak server (di luar batas) | keadaan=ditolak | eartag: DMB-0142; infoTernak: Jantan · Garut · Kandang 2 · A1; bobotLalu: 38,5 kg; tanggalLalu: 10 Nov 2026; selisih: +355,5 kg (+923,4%) dari timbang sebelumnya; pesanBobot: Bobot 394 kg untuk DMB-0142 tidak wajar (batas: 0–250 kg). … |
| `Input-Timbang-Peringatan` | Tersimpan dengan peringatan | keadaan=peringatan | ringkasToast: DMB-0143 · 18,0 kg |
| `Input-Timbang-Berhasil` | Tersimpan, siap ternak berikutnya | keadaan=berhasil | ringkasToast: DMB-0142 · 39,4 kg |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Input Timbang**
  Eartag
  - [Input] input type=`text` placeholder=`Ketik atau scan eartag` id=`timbang-eartag`
  - [Tombol] Scan QR eartag
  - ⚠ _Pesan:_ Ternak tidak ditemukan.
  {{infoTernak}}
  Bobot sebelumnya
  {{bobotLalu}}
  · {{tanggalLalu}}
  Bobot
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` id=`timbang-bobot`
  kg
  {{selisih}}
  Perubahannya besar dibanding bobot sebelumnya. Periksa kembali sebelum menyimpan.
  - ⚠ _Pesan:_ {{pesanBobot}}
  Tanggal
  - [Tombol] Hari ini
  Petugas
  - [Tombol] Agus
  Catatan
  (opsional)
  - [Input] input type=`text` id=`timbang-catatan`
  - [Tombol] Simpan _(aksi: simpan)_
  - [Tombol] Simpan & Berikutnya
  - ⚠ _Pesan:_ Bobot tersimpan. {{ringkasToast}}
  - ⚠ _Pesan:_ Bobot tersimpan , namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi. {{ringkasToast}}

### Aturan & pesan (terdeteksi dari prototipe)

- %) dari timbang sebelumnya
- Bobot wajib diisi dan harus lebih dari 0.
- tidak wajar (batas: 0–250 kg). Periksa kembali input.

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Input-Timbang.dc.html`_

---

## 18.2 `Koreksi-Timbang` — AFMS-108 · Sheet Koreksi Bobot

**Android:** `KoreksiTimbangSheet` — sheet milik `PenimbanganScreen` (state `sheet` di UiState induk; tanpa rute).  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Koreksi-Timbang` | 108 · Sheet Koreksi Bobot | — | bobot: 38,9; alasan: Salah baca angka timbangan |
| `Koreksi-Timbang-Salah` | Koreksi · alasan kosong | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- _Sheet/Dialog:_ **dialog**
- **▸ Koreksi Bobot**
  - [Tombol] Tutup
  Bobot tercatat
  DMB-0142 · 10 Nov 2026 · Agus
  38,5 kg
  Bobot baru
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` id=`koreksi-bobot`
  kg
  - ⚠ _Pesan:_ Bobot baru wajib diisi dan harus lebih dari 0.
  Alasan koreksi
  - [Input] input type=`text` placeholder=`Contoh: salah ketik angka` id=`koreksi-alasan`
  - ⚠ _Pesan:_ Alasan koreksi wajib diisi.
  Data lama tidak dihapus, hanya ditandai sudah dikoreksi.
  - [Tombol] Simpan Koreksi

### Aturan & pesan (terdeteksi dari prototipe)

- Salah baca angka timbangan

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Koreksi-Timbang.dc.html`_

---

## 18.3 `Penimbangan` — Layar pertama · tab bisa dicoba (Play)

**Android:** `PenimbanganScreen` · `PenimbanganViewModel` · `PenimbanganUiState` · route `penimbangan`  
**Parameter/varian yang didukung prototipe:** `tab` ∈ {hasil, belum}; `keadaan` ∈ {normal, kosong}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Penimbangan-Layar` | Layar pertama · tab bisa dicoba (Play) | tab=hasil | jumlahHasil: 12; slot4: laporan |
| `Penimbangan` | Tab Hasil Timbang · seluruh isi | — | (sama dengan varian pertama) |
| `Penimbangan-Belum` | Tab Belum Ditimbang | tab=belum | (sama dengan varian pertama) |
| `Penimbangan-Geser` | Geser kartu ke kiri → Koreksi | tab=hasil, geser=true | (sama dengan varian pertama) |
| `Penimbangan-Kosong` | Belum ada penimbangan | tab=hasil, keadaan=kosong | jumlahHasil: 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Penimbangan**
  - [Tombol] Filter
  - [Tombol] Hari sebelumnya
  - [Tombol] Pilih tanggal, sekarang hari ini 13 November 2026
  - [Tombol] Hari berikutnya
  - [Tombol] Hasil Timbang · {{jumlahHasil}} _(tab, aksi: keHasil)_
  - [Tombol] Belum Ditimbang · 15 _(tab, aksi: keBelum)_
- _Area:_ Ringkasan
  Ditimbang
  12 ekor
  Rata-rata Bobot
  34,8 kg
  Belum Pernah
  3 ekor
  - _Ulang:_ `{{ hasil }} as it`
  Koreksi
  - [Tombol] {{ it.eartag }} {{ it.bobot }} {{ it.lokasi }} {{ it.selisih }} {{ it.ket }} {{ it.tanda }}
  Menampilkan 6 dari 12 hasil timbang
  Ternak yang melewati jadwal timbang. Ketuk untuk langsung menimbang.
  - _Ulang:_ `{{ belum }} as it`
  - [Tombol] {{ it.eartag }} {{ it.bobot }} {{ it.lokasi }} {{ it.ket }}
  Menampilkan 6 dari 15 ternak
  Belum ada penimbangan hari ini
  Hasil timbang tanggal ini akan muncul di sini.
  - [Tombol] Input Timbang
  - [Tombol] Input Timbang

### Aturan & pesan (terdeteksi dari prototipe)

- Sebelumnya 38,5 kg · Agus
- Sebelumnya 41,2 kg · Agus
- Sebelumnya 44,6 kg · Agus
- Sebelumnya 27,0 kg · Slamet
- Sebelumnya 32,0 kg · Slamet
- Sebelumnya 29,4 kg · Slamet
- Belum pernah ditimbang sejak masuk

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)
- Swipe kartu → `SwipeToDismissBox` (aksi tersembunyi)

_File referensi: `prototype-src/Penimbangan.dc.html`_

---
