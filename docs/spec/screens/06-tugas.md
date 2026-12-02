# 06 · AFMS-704 · 705 · 706 Tugas

> **Halaman kanvas:** `tugas` · **Artboard:** 16 · **Komponen layar unik:** 7  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/12-tugas-laporan.md`](../rinci/12-tugas-laporan.md) (AFMS-704, 705) · [`rinci/13-tim-kandang.md`](../rinci/13-tim-kandang.md) (AFMS-706). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `TugasFormScreen` | 2 | — | — |
| ~~`TugasDaftarScreen`~~ (digantikan) | 1 | — | ya |
| ~~`TugasDetailScreen`~~ (digantikan) | 1 | — | — |
| ~~`TugasSelesaiScreen`~~ (digantikan) | 1 | — | — |
| ~~`TugasVerifikasiScreen`~~ (digantikan) | 1 | — | — |
| `TugasScreen` | 3 | abk, farm-manager | ya |
| `DetailTugasScreen` | 7 | abk, farm-manager | — |

## 6.1 `Tugas-Form` — AFMS-706 · Buat Tugas · form utuh

**Android:** `TugasFormScreen` · `TugasFormViewModel` · `TugasFormUiState` · route `tugas_form?tugasId=`  
**Parameter/varian yang didukung prototipe:** `mode` ∈ {tambah, ubah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Form` | 706 · Buat Tugas · form utuh | — | judul: Buat Tugas; labelTugas: Jobdesk; tugas: Pilih jobdesk; tanggal: 13 Nov 2026; pic: Pilih PIC; kandang: Pilih kandang |
| `Tugas-Form-Ubah` | 706 · Ubah Tugas · jobdesk dan lokasi terisi | mode=ubah | judul: Ubah Tugas; tugas: Bersihkan kandang; tanggal: 12 Nov 2026; pic: Agus Setiawan; kandang: Kandang 2; blok: Blok A1 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  - [Tombol] Dari Master Tugas _(radio)_
  - [Tombol] Tulis sendiri _(radio)_
  {{labelTugas}}
  *
  - [Tombol] {{tugas}}
  Kategori
  Kandang
  Pakan
  Kebersihan
  Kesehatan
  Tanggal
  - [Tombol] {{tanggal}}
  PIC
  *
  - [Tombol] {{pic}}
  - ⚠ _Pesan:_ PIC wajib dipilih.
  Petugas tambahan
  (opsional)
  Rina Wati
  ×
  Joko Prasetyo
  ×
  + Tambah petugas
  Lokasi
  - [Tombol] {{kandang}}
  - [Tombol] {{blok}}
  Catatan
  (opsional)
  - [Input] textarea placeholder=`Misalnya: bawa sekop dan sarung tangan` id=`t-catatan`
  {{catatan}}
  Tugas tidak memakai jam mulai atau batas waktu. Pekerjaan dicatat selesai oleh petugas di layar Tugas.
  - [Tombol] {{labelSimpan}}

### Aturan & pesan (terdeteksi dari prototipe)

- Pastikan saluran air bersih sebelum sore.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Tugas-Form.dc.html`_

---

## 6.2 `Tugas-Daftar` — AFMS-704 · Daftar Tugas · tab Tugas Saya dan Semua (Play)

> ⚠ **DIGANTIKAN — jangan diimplementasikan sebagai layar.** Artboard ini adalah draf statis alternatif untuk ID yang sama. Implementasi kanonik: `Tugas` (§6.6). Bagian ini disimpan hanya sebagai referensi; bila teksnya bertentangan dengan versi kanonik, versi kanonik yang berlaku (lihat `../README.md` §Keputusan konsistensi).

**Android:** — (tidak ada; lihat catatan di atas)  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `tugas`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Daftar` | 704 · Daftar Tugas · tab Tugas Saya dan Semua (Play) | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Tugas**
  - [Tombol] Tugas Saya _(tab)_
  - [Tombol] Semua _(tab)_
  Hari ini · 18 Nov 2026
- _Area:_ Ringkasan tugas
  Total
  5
  Selesai
  2
  Terlambat
  1
  Belum selesai
  3
  Bersihkan kandang
  Terlambat
  Kebersihan · Kandang 2 · Blok A1
  PIC Agus · tenggat 17 Nov 2026
  Pemberian pakan siang
  Proses
  Pakan & Minum · Kandang 1 · Blok B2
  PIC Rina · tenggat 18 Nov 2026
  Cek air minum
  Selesai
  Kesehatan · Kandang 3 · Blok C1
  PIC Agus · selesai 08.45
  Ketuk kartu untuk membuka detail tugas. Tab Semua hanya tampil untuk peran yang mengelola tugas. Angka contoh.
  - [Tombol] Buat Tugas

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`

_File referensi: `prototype-src/Tugas-Daftar.dc.html`_

---

## 6.3 `Tugas-Detail` — AFMS-705 · Detail Tugas · status dan garis waktu

> ⚠ **DIGANTIKAN — jangan diimplementasikan sebagai layar.** Artboard ini adalah draf statis alternatif untuk ID yang sama. Implementasi kanonik: `Detail-Tugas` (§6.7). Bagian ini disimpan hanya sebagai referensi; bila teksnya bertentangan dengan versi kanonik, versi kanonik yang berlaku (lihat `../README.md` §Keputusan konsistensi).

**Android:** — (tidak ada; lihat catatan di atas)  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Detail` | 705 · Detail Tugas · status dan garis waktu | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Bersihkan kandang**
  Kebersihan · Kandang 2 · Blok A1
- _Area:_ Status tugas
  Status
  Terlambat
  Tenggat 17 Nov 2026
- _Area:_ Rincian tugas
  PIC
  Agus Setiawan
  Petugas tambahan
  Rina Wati
  Catatan
  Pastikan saluran air bersih
  Bukti
  Belum ada foto
- **Riwayat status**
- _Area:_ Garis waktu
  Dibuat
  · 12 Nov 2026, 07.00 oleh Hadi
  Proses
  · 15 Nov 2026, 08.10 oleh Agus
  Terlambat
  · otomatis setelah tenggat
  Foto bukti diambil dari kamera di dalam aplikasi. Angka dan waktu contoh.
  - [Tombol] Mulai Tugas

_File referensi: `prototype-src/Tugas-Detail.dc.html`_

---

## 6.4 `Tugas-Selesai` — AFMS-705 · Selesaikan Tugas · foto bukti dan catatan

> ⚠ **DIGANTIKAN — jangan diimplementasikan sebagai layar.** Artboard ini adalah draf statis alternatif untuk ID yang sama. Implementasi kanonik: sheet *Tandai Selesai* pada `Detail-Tugas` (§6.7). Bagian ini disimpan hanya sebagai referensi; bila teksnya bertentangan dengan versi kanonik, versi kanonik yang berlaku (lihat `../README.md` §Keputusan konsistensi).

**Android:** — (tidak ada; lihat catatan di atas)  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Selesai` | 705 · Selesaikan Tugas · foto bukti dan catatan | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- _Area:_ Selesaikan tugas
- **Selesaikan tugas**
  Bersihkan kandang · Kandang 2 · Blok A1
  Foto bukti
  *
  Ambil foto dari kamera. Foto dikompres sebelum dikirim.
  Foto bukti wajib diisi sebelum tugas dapat diselesaikan.
  Catatan
  (opsional)
  - [Input] textarea placeholder=`Misalnya: saluran air sudah dibersihkan` id=`sl-catatan`
  - [Tombol] Batal
  - [Tombol] Tandai Selesai

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)

_File referensi: `prototype-src/Tugas-Selesai.dc.html`_

---

## 6.5 `Tugas-Verifikasi` — AFMS-705 · Verifikasi Tugas · setujui atau tolak

> ⚠ **DIGANTIKAN — jangan diimplementasikan sebagai layar.** Artboard ini adalah draf statis alternatif untuk ID yang sama. Implementasi kanonik: sheet *Verifikasi / Tolak* pada `Detail-Tugas` (§6.7). Bagian ini disimpan hanya sebagai referensi; bila teksnya bertentangan dengan versi kanonik, versi kanonik yang berlaku (lihat `../README.md` §Keputusan konsistensi).

**Android:** — (tidak ada; lihat catatan di atas)  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Verifikasi` | 705 · Verifikasi Tugas · setujui atau tolak | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- _Area:_ Verifikasi tugas
- **Verifikasi tugas**
  Bersihkan kandang · diselesaikan Agus, 17 Nov 2026 pukul 16.20
  Foto bukti (contoh)
  Alasan penolakan
  (wajib jika ditolak)
  - [Input] textarea placeholder=`Misalnya: area belakang belum dibersihkan` id=`vf-alasan`
  Tugas yang ditolak kembali ke status Perlu Perbaikan dan dikerjakan ulang oleh petugas.
  - [Tombol] Tolak
  - [Tombol] Verifikasi

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)

_File referensi: `prototype-src/Tugas-Verifikasi.dc.html`_

---

## 6.6 `Tugas` — AFMS-704 · ABK · layar pertama · tab dan chip bisa dicoba (Play)

**Android:** `TugasScreen` · `TugasViewModel` · `TugasUiState` · route `tugas`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {abk, farm-manager, super-admin}; `tab` ∈ {auto, saya, semua}; `status` ∈ {terbuka, terlambat, selesai, semua}  
**Bottom Nav:** tampil — tab aktif `{{navAktif}}`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tugas-Layar` | 704 · ABK · layar pertama · tab dan chip bisa dicoba (Play) | peran=abk, tab=auto, status=terbuka | nSaya: 5; keterangan: Menampilkan 5 tugas; navAktif: tugas; slot4: tugas |
| `Tugas` | 704 · ABK · Tugas Saya · seluruh isi | — | (sama dengan varian pertama) |
| `Tugas-Manajer` | 704 · Farm Manager · Semua | peran=farm-manager, tab=semua, status=terbuka | daftar: 6 item (Cek stok obat dan vitamin, Bersihkan tempat minum K…; keterangan: Menampilkan 6 tugas; navAktif: modul; slot4: laporan |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Tugas**
  - [Tombol] Filter tanggal, kategori, dan kandang
  - [Tombol] Tugas Saya ({{nSaya}}) _(tab, aksi: pSaya)_
  - [Tombol] Semua _(tab, aksi: pSemua)_
  - _Ulang:_ `{{ saring }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan bulan ini
  Total
  86
  Selesai
  61
  Terlambat
  7
  Belum selesai
  18
  Angka ringkasan untuk bulan ini, seluruh tim.
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.judul }} {{ it.status }} {{ it.kategori }} · {{ it.lokasi }} {{ it.tanggal }} {{ it.pic }}
  {{ keterangan }}
  Tidak ada tugas di sini
  Semua tugas pada tampilan ini sudah beres, atau belum ada yang dibuat.
  - [Tombol] Buat Tugas

### Aturan & pesan (terdeteksi dari prototipe)

- Ditolak / Perlu Perbaikan

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = {
      'Terlambat': ['#FEF2F2', '#B91C1C'], 'Ditolak / Perlu Perbaikan': ['#FEF2F2', '#B91C1C'], 'Proses': ['#FFFBEB', '#B45309'], 'Belum Dikerjakan': ['#FFFBEB', '#B45309'],
      'Selesai': ['#ECFDF5', '#047857'], 'Diverifikasi': ['#F0F9FF', '#0369A1'], 'Dibatalkan': ['#F3F4F6', '#374151']
    }
```
```js
const BUKA = ['Terlambat', 'Ditolak / Perlu Perbaikan', 'Proses', 'Belum Dikerjakan']
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Tugas.dc.html`_

---

## 6.7 `Detail-Tugas` — AFMS-705 · Belum dikerjakan · bisa dijalankan (Play)

**Android:** `DetailTugasScreen` · `DetailTugasViewModel` · `DetailTugasUiState` · route `detail_tugas/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {belum, proses, selesai, diverifikasi, ditolak}; `peran` ∈ {abk, farm-manager, super-admin}; `lapisan` ∈ {none, selesai, verifikasi, tolak, tolak-salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Tugas` | 705 · Belum dikerjakan · bisa dijalankan (Play) | — | status: Belum Dikerjakan; catatanTolak: Lorong belakang masih kotor, tolong ulangi dan foto ulang.; judulSheet: Verifikasi Tugas; isiSheet: Tugas TUGAS-2026-11-0041 dinyatakan selesai dengan benar.; labelNota: Catatan verifikasi; labelKirim: Verifikasi |
| `Detail-Tugas-Penuh` | 705 · Proses · seluruh isi | keadaan=proses, peran=abk | status: Proses; riwayat: 2 item (Tugas dibuat, Mulai dikerjakan) |
| `Detail-Tugas-Sheet-Selesai` | 705 · Sheet Tandai Selesai | keadaan=proses, peran=abk, lapisan=selesai | status: Proses; riwayat: 2 item (Tugas dibuat, Mulai dikerjakan) |
| `Detail-Tugas-Ditolak` | 705 · Ditolak · perlu perbaikan | keadaan=ditolak, peran=abk | status: Ditolak / Perlu Perbaikan; riwayat: 4 item (Tugas dibuat, Mulai dikerjakan, Ditandai selesai) |
| `Detail-Tugas-Verifikasi` | 705 · Farm Manager · menunggu verifikasi | keadaan=selesai, peran=farm-manager | status: Selesai; riwayat: 3 item (Tugas dibuat, Mulai dikerjakan, Ditandai selesai) |
| `Detail-Tugas-Tolak` | 705 · Farm Manager · sheet Tolak (catatan wajib) | keadaan=selesai, peran=farm-manager, lapisan=tolak-salah | status: Selesai; riwayat: 3 item (Tugas dibuat, Mulai dikerjakan, Ditandai selesai); judulSheet: Tolak — Perlu Perbaikan; isiSheet: Tugas kembali terbuka dan harus diselesaikan ulang oleh pet…; labelNota: Catatan perbaikan; labelKirim: Tolak |
| `Detail-Tugas-Diverifikasi` | 705 · Diverifikasi | keadaan=diverifikasi, peran=abk | status: Diverifikasi; riwayat: 4 item (Tugas dibuat, Mulai dikerjakan, Ditandai selesai) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Tugas**
  TUGAS-2026-11-0041
  - [Tombol] Tindakan lain: ubah, batalkan, buka lagi
  - ⚠ _Pesan:_ Perlu perbaikan: {{catatanTolak}} — Dian Prasetyo, 13 Nov 2026 11.40
  Kebersihan
  {{status}}
- **Bersihkan Kandang 2**
  Sapu lantai dan lorong, angkat kotoran ke tempat kompos, bilas tempat pakan, lalu taburi kapur di bagian yang basah.
  13 Nov 2026 · Kandang 2 · semua blok
- **Petugas**
  Agus
  Shift Pagi
  PIC Utama
  Slamet
  Shift Pagi
  Pendamping
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Foto Bukti**
  Foto bukti dari petugas
- **Riwayat Status**
  - _Ulang:_ `{{ riwayat }} as h`
  {{ h.judul }}
  {{ h.ket }}
  - [Tombol] Mulai Kerjakan _(aksi: mulai)_
  - [Tombol] Selesai _(aksi: bukaSelesai)_
  - [Tombol] Tolak _(aksi: bukaTolak)_
  - [Tombol] Verifikasi _(aksi: bukaVerif)_
- _Sheet/Dialog:_ **dialog**
- **Tandai Selesai**
  - [Tombol] Tutup _(aksi: tutup)_
  Foto bukti
  (opsional)
  - [Tombol] Ambil foto
  Catatan
  (opsional)
  - [Input] textarea id=`t-catatan`
  Waktu selesai dicatat otomatis.
  - [Tombol] Selesai _(aksi: selesai)_
- _Sheet/Dialog:_ **dialog**
- **{{judulSheet}}**
  - [Tombol] Tutup _(aksi: tutup)_
  {{isiSheet}}
  {{labelNota}}
  (opsional)
  - [Input] textarea id=`t-nota`
  - ⚠ _Pesan:_ Catatan perbaikan wajib diisi.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] {{labelKirim}} _(aksi: kirim)_

### Aturan & pesan (terdeteksi dari prototipe)

- Ditolak / Perlu Perbaikan
- Ditolak — perlu perbaikan
- Tugas kembali terbuka dan harus diselesaikan ulang oleh petugas.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      belum: ['Belum Dikerjakan', '#FFFBEB', '#B45309'], proses: ['Proses', '#FFFBEB', '#B45309'], selesai: ['Selesai', '#ECFDF5', '#047857'],
      diverifikasi: ['Diverifikasi', '#F0F9FF', '#0369A1'], ditolak: ['Ditolak / Perlu Perbaikan', '#FEF2F2', '#B91C1C']
    }
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Tugas.dc.html`_

---
