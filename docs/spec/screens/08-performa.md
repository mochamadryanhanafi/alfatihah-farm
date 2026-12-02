# 08 · AFMS-709 · 710 Performa ABK

> **Halaman kanvas:** `performa` · **Artboard:** 3 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/13-tim-kandang.md`](../rinci/13-tim-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `PerformaScreen` | 1 | — | ya |
| `PerformaDetailScreen` | 1 | — | — |
| `PerformaScreen` (varian skor sendiri) | 1 | — | ya |

## 8.1 `Performa-Layar` — AFMS-709 · Performa ABK · daftar skor per ABK

**Android:** `PerformaScreen` · `PerformaViewModel` · `PerformaUiState` · route `performa`  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Performa-Layar` | 709 · Performa ABK · daftar skor per ABK | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Performa ABK**
  Oktober
  November
- _Area:_ Ringkasan performa
  Total tugas
  74
  Penyelesaian
  91%
  Tepat waktu
  82%
  Rata-rata skor
  84
  - [Input] input type=`text` placeholder=`Cari nama ABK…` aria-label=`Cari nama ABK`
  Agus Setiawan
  86
  Tugas 15 / 18
  Tepat waktu 13
  Rina Wati
  78
  Tugas 12 / 15
  Tepat waktu 9
  Joko Prasetyo
  88
  Tugas 10 / 10
  Tepat waktu 9
  Angka contoh. Skor dihitung dari tugas selesai dan ketepatan waktu.

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms

_File referensi: `prototype-src/Performa-Layar.dc.html`_

---

## 8.2 `Performa-Detail` — AFMS-710 · Detail Performa ABK · rincian KPI dan catatan manajer

**Android:** `PerformaDetailScreen` · `PerformaDetailViewModel` · `PerformaDetailUiState` · route `performa_detail/{abkId}`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Performa-Detail` | 710 · Detail Performa ABK · rincian KPI dan catatan manajer | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Agus Setiawan**
  Performa Oktober 2026
- _Area:_ Ringkasan skor
  Skor performa
  86
  Dihitung dari tugas, ketepatan waktu, dan kehadiran shift.
- _Area:_ Ringkasan KPI
  Tugas
  15 / 18
  Tepat waktu
  13
  Kehadiran shift
  96%
- **Rincian KPI**
  Penyelesaian tugas
  40 poin
  Bobot 40 · nilai 83 · dasar: 15 dari 18 tugas selesai
  Ketepatan waktu
  25 poin
  Bobot 25 · nilai 87 · dasar: 13 dari 15 tugas selesai tepat waktu
  Kehadiran shift
  21 poin
  Bobot 25 · nilai 96 · dasar: 26 dari 27 shift hadir
- **Catatan manajer**
  Konsisten di kandang 2. Perlu lebih cepat saat tugas pagi.
  Oleh Pak Dian · 15 Nov 2026
  Tambah catatan
  - [Input] textarea placeholder=`Tulis catatan untuk ABK` id=`pf-catatan`
  Nilai tambahan (opsional)
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0–100`
  - [Tombol] Simpan Catatan
  Isian catatan dan nilai hanya untuk peran dengan izin kelola performa. Angka contoh.

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`

_File referensi: `prototype-src/Performa-Detail.dc.html`_

---

## 8.3 `Performa-ABK` — AFMS-709 · Performa untuk ABK · hanya skor sendiri

**Android:** bukan layar terpisah — **varian "skor sendiri"** dari `PerformaScreen` untuk pengguna tanpa izin kelola performa (mis. ABK), rute `performa`. Lihat `../README.md` §Keputusan konsistensi.  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Performa-ABK` | 709 · Performa untuk ABK · hanya skor sendiri | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Performa Saya**
  Oktober
  November
- _Area:_ Skor saya
  Skor saya bulan ini
  86
  Dihitung dari tugas selesai, ketepatan waktu, dan kehadiran shift.
- _Area:_ Ringkasan tugas saya
  Tugas
  15 / 18
  Tepat waktu
  13
  Kehadiran shift
  96%
- **Rincian skor**
  Penyelesaian tugas
  40 poin
  15 dari 18 tugas selesai
  Ketepatan waktu
  25 poin
  13 dari 15 tugas selesai tepat waktu
  Kehadiran shift
  21 poin
  26 dari 27 shift hadir
  ABK hanya melihat skornya sendiri. Skor ABK lain dan catatan manajer tidak tampil di sini. Angka contoh.

_File referensi: `prototype-src/Performa-ABK.dc.html`_

---
