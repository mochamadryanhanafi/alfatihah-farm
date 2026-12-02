# 05 · AFMS-701 · 702 · 703 Data ABK

> **Halaman kanvas:** `abk` · **Artboard:** 7 · **Komponen layar unik:** 5  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/13-tim-kandang.md`](../rinci/13-tim-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `AbkScreen` | 2 | manajer | ya |
| `AbkDetailScreen` | 1 | — | ya |
| `AbkFormScreen` | 2 | — | — |
| `AbkDetailScreen` (tab Perpindahan) | 1 | — | — |
| `AbkDetailScreen` (tab Gaji) | 1 | — | — |

## 5.1 `ABK-Layar` — AFMS-701 · Data ABK · cari dan kartu bisa dicoba (Play)

**Android:** `AbkScreen` · `AbkViewModel` · `AbkUiState` · route `abk`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, kosong}; `peran` ∈ {manajer, staff}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `ABK-Layar` | 701 · Data ABK · cari dan kartu bisa dicoba (Play) | — | nAktif: 3; nLogin: 2; nNonaktif: 1 |
| `ABK-Kosong` | 701 · Keadaan kosong | keadaan=kosong, peran=manajer | nAktif: 0; nLogin: 0; nNonaktif: 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Data ABK**
- _Area:_ Ringkasan ABK
  ABK aktif
  {{nAktif}}
  Terhubung akun login
  {{nLogin}}
  Nonaktif
  {{nNonaktif}}
  - [Input] input type=`text` placeholder=`Cari nama ABK atau jabatan…` aria-label=`Cari nama ABK atau jabatan`
  - _Ulang:_ `{{ daftar }} as o`
  - [Tombol] {{ o.inisial }} {{ o.nama }} {{ o.status }} {{ o.jabatan }} {{ o.lokasi }} · {{ o.shift }}
  Belum ada data ABK
  Tambahkan ABK untuk mulai menempatkan tim ke kandang dan shift.
  - [Tombol] Tambah ABK

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = kosong ? []
```
```js
const STATUS = { Aktif: ['#ECFDF5', '#047857'], Nonaktif: ['#F3F4F6', '#374151'] }
```

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/ABK-Layar.dc.html`_

---

## 5.2 `ABK-Detail` — AFMS-702 · Detail ABK · tab Tugas dan kinerja

**Android:** `AbkDetailScreen` · `AbkDetailViewModel` · `AbkDetailUiState` · route `abk_detail/{id}`  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `ABK-Detail` | 702 · Detail ABK · tab Tugas dan kinerja | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Agus Setiawan**
  - [Tombol] Tugas _(tab)_
  - [Tombol] Perpindahan _(tab)_
- _Area:_ Profil ABK
  AG
  ABK kandang · Shift Pagi
  Kandang 2 · Blok A1
  Terhubung akun login
- _Area:_ Kinerja bulan ini
  Tugas bulan ini
  18
  Tugas selesai
  15
  Tepat waktu
  13 dari 15
  Skor performa
  86
- **Tugas bulan ini**
  Pemberian pakan pagi
  Selesai
  Kandang 2 · 12 Nov 2026 · selesai 07.10 · tepat waktu
  Timbang Blok A1
  Proses
  Kandang 2 · 18 Nov 2026 · dimulai 08.00
  Bersihkan kandang
  Terlambat
  Kandang 2 · tenggat 10 Nov 2026 · selesai 12 Nov 2026
  Tab Gaji hanya tampil untuk peran dengan izin gaji. Perubahan data ABK dilakukan di website.

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/ABK-Detail.dc.html`_

---

## 5.3 `ABK-Form` — AFMS-703 · Tambah ABK · form utuh

**Android:** `AbkFormScreen` · `AbkFormViewModel` · `AbkFormUiState` · route `abk_form?abkId=`  
**Parameter/varian yang didukung prototipe:** `mode` ∈ {tambah, ubah}; `keadaan` ∈ {normal, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `ABK-Form` | 703 · Tambah ABK · form utuh | — | judul: Tambah ABK; inisial: +; jabatan: Pilih jabatan; masuk: Pilih tanggal; penempatan: Belum ditempatkan; ketPenempatan: Penempatan hanya diisi saat tambah. Perubahan berikutnya le… |
| `ABK-Form-Ubah` | 703 · Ubah ABK · penempatan dikunci | mode=ubah, keadaan=normal | judul: Ubah ABK; inisial: AG; nama: Agus Setiawan; telp: 0812-3456-7890; jabatan: ABK kandang; masuk: 2 Sep 2026 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  {{inisial}}
  - [Tombol] Ganti foto
  Nama lengkap
  *
  - [Input] input type=`text` placeholder=`Nama sesuai KTP` id=`a-nama`
  - ⚠ _Pesan:_ Nama wajib diisi.
  Nomor telepon
  - [Input] input type=`tel` placeholder=`08xx-xxxx-xxxx` id=`a-telp`
  Jabatan
  - [Tombol] {{jabatan}}
  Tanggal masuk
  - [Tombol] {{masuk}}
  Status
  - [Tombol] Aktif _(radio)_
  - [Tombol] Nonaktif _(radio)_
  Akun login
  Dibuat di website. ABK menerima undangan untuk mengatur kata sandi.
- **Penempatan**
  Kandang · Blok · Shift
  {{penempatan}}
  {{ketPenempatan}}
- **Gaji (hanya peran dengan izin gaji)**
  Gaji pokok
  {{gajiPokok}}
  Insentif
  {{insentif}}
  Potongan
  {{potongan}}
  Catatan
  (opsional)
  - [Input] textarea placeholder=`Misalnya: pengalaman sebelumnya, keahlian khusus` id=`a-catatan`
  {{catatan}}
  - [Tombol] {{labelSimpan}}

### Aturan & pesan (terdeteksi dari prototipe)

- Penempatan hanya diisi saat tambah. Perubahan berikutnya lewat Perpindahan ABK.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/ABK-Form.dc.html`_

---

## 5.4 `ABK-Detail-Perpindahan` — AFMS-702 · Detail ABK · tab Perpindahan

**Android:** bukan layar terpisah — **tab `Perpindahan`** dari `AbkDetailScreen` (`AbkDetailUiState.tab`), rute `abk_detail/{id}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `ABK-Detail-Perpindahan` | 702 · Detail ABK · tab Perpindahan | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Agus Setiawan**
  - [Tombol] Tugas _(tab)_
  - [Tombol] Perpindahan _(tab)_
- _Area:_ Penempatan saat ini
  Penempatan saat ini
  Kandang 2 · Blok A1 · Shift Pagi
  Sejak 17 Nov 2026
- **Riwayat perpindahan**
  17 Nov 2026
  Kandang
  Kandang 1 · Blok B2
  ←
  Kandang 2 · Blok A1
  Rotasi kandang mingguan
  2 Sep 2026
  Masuk
  Kandang 2 · Blok A1 · Shift Pagi
  Penempatan awal saat ABK didaftarkan
  Riwayat hanya bisa dibaca. Angka dan tanggal contoh.
  - [Tombol] Catat Perpindahan

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/ABK-Detail-Perpindahan.dc.html`_

---

## 5.5 `ABK-Detail-Gaji` — AFMS-702 · Detail ABK · tab Gaji (hanya peran payroll.view)

**Android:** bukan layar terpisah — **tab `Gaji`** dari `AbkDetailScreen` (hanya bila `can("payroll.view")`), rute `abk_detail/{id}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `ABK-Detail-Gaji` | 702 · Detail ABK · tab Gaji (hanya peran payroll.view) | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Agus Setiawan**
  - [Tombol] Tugas _(tab)_
  - [Tombol] Perpindahan _(tab)_
  - [Tombol] Gaji _(tab)_
- _Area:_ Gaji terakhir
  Gaji bulan ini (Oktober 2026)
  Rp 3.850.000
  Dibayar 3 Nov 2026 · skor performa 86
- **Riwayat gaji**
  Oktober 2026
  Dibayar
  Rp 3.850.000
  Skor 86 · slip tersedia
  September 2026
  Dibayar
  Rp 3.600.000
  Skor 84 · slip tersedia
  Agustus 2026
  Draft
  Rp 3.400.000
  Belum disetujui · belum ada slip
  Tab ini hanya tampil untuk peran dengan izin gaji. ABK tidak melihat tab Gaji. Angka contoh.

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)

_File referensi: `prototype-src/ABK-Detail-Gaji.dc.html`_

---
