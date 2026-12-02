# 22 · AFMS-207 · 208 · 209 Serah Terima

> **Halaman kanvas:** `serah-terima` · **Artboard:** 10 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/05-kandang.md`](../rinci/05-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `SerahTerimaScreen` | 4 | — | ya |
| `BuatSerahTerimaScreen` | 3 | — | — |
| `DetailSerahTerimaScreen` | 3 | — | — |

## 22.1 `Serah-Terima` — AFMS-207 · Layar pertama · chip bisa dicoba (Play)

**Android:** `SerahTerimaScreen` · `SerahTerimaViewModel` · `SerahTerimaUiState` · route `serah_terima`  
**Parameter/varian yang didukung prototipe:** `tampil` ∈ {semua, selisih}; `keadaan` ∈ {normal, kosong}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Serah-Terima-Layar` | 207 · Layar pertama · chip bisa dicoba (Play) | tampil=semua, keadaan=normal | hariIni: 2; jumlahSelisih: 3; keterangan: Menampilkan 5 serah terima terbaru; judulKosong: Belum ada serah terima; isiKosong: Catat hitung fisik di akhir shift lewat tombol Buat Serah T…; slot4: laporan |
| `Serah-Terima` | 207 · Seluruh isi | — | (sama dengan varian pertama) |
| `Serah-Terima-Selisih` | 207 · Hanya yang berselisih | tampil=selisih, keadaan=normal | daftar: 2 item (); keterangan: Menampilkan 2 dari 3 serah terima berselisih bulan ini; judulKosong: Tidak ada selisih; isiKosong: Semua hitung fisik sesuai dengan sistem. |
| `Serah-Terima-Kosong` | 207 · Belum ada serah terima | tampil=semua, keadaan=kosong | hariIni: 0; jumlahSelisih: 0; keterangan: Menampilkan 0 serah terima terbaru |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Serah Terima Shift**
  - [Tombol] Filter tanggal, kandang, dan shift
  - [Tombol] Semua _(toggle/chip, aksi: pSemua)_
  - [Tombol] Hanya yang berselisih _(toggle/chip, aksi: pSelisih)_
- _Area:_ Ringkasan
  Serah terima hari ini
  {{hariIni}}
  Ada selisih bulan ini
  {{jumlahSelisih}}
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.waktu }} {{ it.selisih }} {{ it.lokasi }} Sistem {{ it.sistem }} · Fisik {{ it.fisik }} Pakan {{ it.pakan }} Air {{ it.air }} {{ it.petugas }}
  {{ keterangan }}
  {{judulKosong}}
  {{isiKosong}}
  - [Tombol] Buat Serah Terima

### Aturan & pesan (terdeteksi dari prototipe)

- dari 3 serah terima berselisih bulan ini
- Belum ada serah terima

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STOK = { 'Cukup': ['#ECFDF5', '#047857'], 'Kurang': ['#FFFBEB', '#B45309'], 'Habis': ['#FEF2F2', '#B91C1C'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Serah-Terima.dc.html`_

---

## 22.2 `Buat-Serah-Terima` — AFMS-208 · Layar pertama · bisa dicoba (Play)

**Android:** `BuatSerahTerimaScreen` · `BuatSerahTerimaViewModel` · `BuatSerahTerimaUiState` · route `buat_serah_terima`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Buat-Serah-Terima` | 208 · Layar pertama · bisa dicoba (Play) | — | penerima: Pilih petugas; kandang: Kandang 1 |
| `Buat-Serah-Terima-Terisi` | 208 · Terisi · seluruh isi | keadaan=terisi | penerima: Slamet; masalah: Pakan konsentrat tinggal sedikit.; lanjut: Ambil pakan dari gudang sebelum pemberian sore. |
| `Buat-Serah-Terima-Salah` | 208 · Isian wajib kosong | keadaan=salah | kandang: Pilih kandang |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Serah Terima Shift**
  Hitung ternak secara fisik di kandang, lalu isi hasilnya.
- **Shift**
  Tanggal
  - [Tombol] Hari ini
  Jam serah terima
  - [Tombol] 14.00
  Shift asal
  - [Tombol] Pagi
  Shift berikutnya
  - [Tombol] Siang
  Petugas menyerahkan
  Agus
  Petugas menerima
  - [Tombol] {{penerima}}
- **Hitung Fisik**
  Kandang
  - [Tombol] {{kandang}}
  Blok
  - [Tombol] Seluruh kandang
  - ⚠ _Pesan:_ Kandang wajib dipilih.
  Pilih blok bila hitung fisik hanya untuk satu blok.
  Jumlah fisik (ekor)
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`h-fisik`
  - ⚠ _Pesan:_ Jumlah fisik wajib diisi.
  Hitung langsung di kandang. Jumlah menurut sistem baru ditampilkan setelah disimpan agar hitungan tidak terpengaruh.
  Sakit
  - [Input] input type=`text` inputmode=`numeric` id=`h-sakit`
  Karantina
  - [Input] input type=`text` inputmode=`numeric` id=`h-karantina`
  Mati
  - [Input] input type=`text` inputmode=`numeric` id=`h-mati`
  Status pakan
  - _Ulang:_ `{{ pakan }} as p`
  - [Tombol] {{ p.nama }} _(radio, aksi: p.ganti)_
  Status air
  - _Ulang:_ `{{ air }} as p`
  - [Tombol] {{ p.nama }} _(radio, aksi: p.ganti)_
- **Catatan**
  Masalah
  (opsional)
  - [Input] textarea placeholder=`Misalnya ternak lepas, pagar rusak, ternak lemas` id=`h-masalah`
  Tindakan lanjutan
  (opsional)
  - [Input] textarea placeholder=`Apa yang harus dikerjakan shift berikutnya` id=`h-lanjut`
  Catatan
  (opsional)
  - [Input] textarea id=`h-catatan`
  - [Tombol] Simpan Serah Terima

### Aturan & pesan (terdeteksi dari prototipe)

- Ambil pakan dari gudang sebelum pemberian sore.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Buat-Serah-Terima.dc.html`_

---

## 22.3 `Detail-Serah-Terima` — AFMS-209 · Sesuai

**Android:** `DetailSerahTerimaScreen` · `DetailSerahTerimaViewModel` · `DetailSerahTerimaUiState` · route `detail_serah_terima/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {sesuai, selisih}; `baru` ∈ {tidak, ya}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Serah-Terima` | 209 · Sesuai | — | subjudul: SERAH-TERIMA-2026-11-0023; pesan: Serah terima SERAH-TERIMA-2026-11-0023 tersimpan. Hitung fi…; sistem: 46; fisik: 46; ketSelisih: sesuai; sakit: 1 |
| `Detail-Serah-Terima-Baru` | 209 · Baru disimpan · sesuai | keadaan=sesuai, baru=ya | (sama dengan varian pertama) |
| `Detail-Serah-Terima-Selisih` | 209 · Baru disimpan · ada selisih | keadaan=selisih, baru=ya | subjudul: SERAH-TERIMA-2026-11-0024; pesan: Serah terima SERAH-TERIMA-2026-11-0024 tersimpan dengan sel…; sistem: 49; fisik: 48; selisih: −1; ketSelisih: fisik lebih sedikit |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Serah Terima**
  {{subjudul}}
  - ⚠ _Pesan:_ {{pesan}}
- _Area:_ Hasil hitung
  Jumlah sistem
  {{sistem}}
  ekor saat disimpan
  Jumlah fisik
  {{fisik}}
  ekor
  Selisih
  {{selisih}}
  {{ketSelisih}}
  - ⚠ _Pesan:_ Selisih SELISIH-2026-11-0003 tercatat untuk ditindaklanjuti.
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Kondisi Kandang**
  Sakit
  {{sakit}}
  Karantina
  {{karantina}}
  Mati
  {{mati}}
  Pakan {{pakan}}
  Air Cukup
- **Catatan**
  - _Ulang:_ `{{ catatan }} as c`
  {{ c.label }}
  {{ c.isi }}
  {{waktuInput}}

### Aturan & pesan (terdeteksi dari prototipe)

- Satu ekor belum ketemu saat hitung ulang. Pakan konsentrat tinggal sedikit.
- tersimpan dengan selisih
- ekor terhadap sistem. Selisih dicatat untuk ditindaklanjuti.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STOK = { 'Cukup': ['#ECFDF5', '#047857'], 'Kurang': ['#FFFBEB', '#B45309'], 'Habis': ['#FEF2F2', '#B91C1C'] }
```

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Serah-Terima.dc.html`_

---
