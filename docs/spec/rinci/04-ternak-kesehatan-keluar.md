# 04 · Ternak — Kesehatan, Karantina, Ternak Keluar, Kematian

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`11-keluar-form`](../screens/11-keluar-form.md) · [`19-kesehatan`](../screens/19-kesehatan.md) · [`20-ternak-keluar`](../screens/20-ternak-keluar.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-109** Kesehatan & Treatment · **AFMS-110** Catat Kesehatan · **AFMS-111** Detail Kesehatan · **AFMS-112** Karantina · **AFMS-113** Detail Karantina + Sheet Akhiri · **AFMS-114** Ternak Keluar · **AFMS-116** Detail Ternak Keluar · **AFMS-117** Kematian · **AFMS-118** Catat Kematian · **AFMS-119** Detail Kematian.

Pola daftar, kartu, FAB, dialog, banner: `03-ternak-data-timbang.md` §Pola bersama. Field & sheet: `01-umum-auth.md`.

---

## Komponen yang muncul berulang di modul ini

**Strip ringkasan 4 kolom** — sama seperti strip 3 kolom tetapi 4 sel (padding sel `10 4`). Sering diikuti **catatan definisi** 12/16 `#6B7280` (margin `6 2 0`) yang menjelaskan cakupan tiap angka.

**Kartu tautan ternak** (kepala layar detail): kartu yang bisa diketuk, padding `12 10 12 14`, gap 12 — kotak ikon label 40 radius 12 (`#F9E5EA`/`#99394E`), eartag 17/22 Bold, `Betina · Garut · Kandang 1 · K2` 13/18 `#4B5563`, opsional lencana status, chevron. Ketuk → AFMS-102 Detail Ternak.

**Kartu rincian** (kunci–nilai): baris min-tinggi 48, label `#4B5563` 14/20, nilai 15/20 SemiBold rata kanan. Baris terakhir boleh berupa **blok catatan** bertumpuk (label di atas, isi 15/22 Regular di bawah, padding `12 14`).

**Jejak pencatat**: teks 12/16 `#6B7280` di akhir isi, mis. `Dicatat oleh Slamet · 13 Nov 2026 09.12`.

**Banner status selesai** (hijau): min-tinggi 48, radius 14, latar `#ECFDF5`, border `#A7F3D0`, teks `#047857` 14/20 SemiBold, ikon centang-lingkaran.

**Opsi radio berdeskripsi**: kartu min-tinggi 60–64, radius 14, padding `10 14`, gap 12 — indikator radio 22 di kiri, judul 15/20 SemiBold + keterangan 13/18 `#4B5563`. Terpilih: border 2 `#B84A62`, latar `#FDF5F7`.

---

## AFMS-109 · Kesehatan & Treatment (daftar)

- Artboard: `Kesehatan-Layar`, `Kesehatan` (seluruh isi), `Kesehatan-Kosong`.
- Peran: farm-manager, abk, super-admin. Bottom nav tampil.
- Kepala: judul `Kesehatan & Treatment` (satu baris, elipsis), tombol Filter, chip periode: `Hari Ini`, `Minggu Ini`, **`Bulan Ini`**, `Tahun Ini`, `Semua`, `Pilih Tanggal`.

### Isi

1. Strip 4 kolom: `Dikarantina` 6 · `Sakit` 4 · `Penanganan` 23 · `Sembuh` 5. Catatan: `Dikarantina dan Sakit: posisi sekarang. Penanganan dan Sembuh: bulan ini.`
2. Kartu penanganan:
   - Baris 1: eartag 17/22 Bold + tanggal kanan 13/18 `#6B7280`.
   - Baris 2: jenis · keluhan — 14/20 SemiBold `#374151` (`Pengobatan · Nafsu makan turun`, `Health Clearance`, `Obat Cacing`, `Potong Kuku`, `Vitamin`).
   - Baris 3: tindakan · obat dosis — 13/18 `#4B5563` (`Suntik vitamin · B-Kompleks 2 ml`, `Hasil: Cleared`).
   - Baris 4 (margin atas 4): `Petugas: Slamet` + lencana **status sesudah**: `Aktif` (sukses) / `Karantina` (peringatan).
   - Ketuk → AFMS-111.
3. Kaki: `Menampilkan 6 dari 23 penanganan`.
4. **Kosong**: ikon plus-kotak, `Belum ada penanganan pada periode ini`, `Pilih periode lain, atau catat penanganan baru.`
5. FAB `Catat Kesehatan` → AFMS-110 (tampil untuk semua peran yang bisa membuka layar ini).

---

## AFMS-110 · Catat Kesehatan

- Artboard: `Catat-Kesehatan` (awal), `Catat-Kesehatan-Terisi` (status Aktif), `Catat-Kesehatan-Karantina`, `Catat-Kesehatan-Mati`, `Catat-Kesehatan-Salah`.
- App bar ✕ + `Catat Kesehatan`. State `keadaan` = `awal | terisi | karantina | mati | salah`.

| Field | Kontrol | Wajib | Catatan |
|---|---|:-:|---|
| Tanggal | tanggal, default `Hari ini, 13 Nov 2026` | ✓ | |
| Ternak | field eartag (huruf besar, tombol Scan QR di dalam) + tombol outline **`Tambah`** di sampingnya | ✓ min. 1 | Tiap eartag yang ditambahkan menjadi **chip** (tinggi 36, radius 18, latar `#FDF5F7`, border `#F9E5EA`, teks `#99394E` 13/18 SemiBold, tombol ✕ 32). Duplikat diabaikan. Salah: `Tambahkan minimal satu ternak.` Bantuan: `Bisa lebih dari satu ternak untuk penanganan yang sama.` |
| Jenis penanganan | pemilih (`Pilih jenis`) | ✓ | `Jenis penanganan wajib dipilih.` Nilai yang terlihat di desain: Pengobatan, Pemeriksaan, Health Clearance, Obat Cacing, Potong Kuku, Vitamin. Daftar lengkap dari master data server. |
| Penyakit / keluhan `(opsional)` | pemilih yang bisa mengetik nilai baru (`Pilih atau ketik baru`) | – | |
| Tindakan `(opsional)` | teks | – | |
| Obat `(opsional)` | pemilih (`Pilih obat`) — lebar 1,5 bagian | – | dari stok obat |
| Dosis | teks — lebar 1 bagian | – | mis. `2 ml` |
| Petugas | pemilih, default pengguna | ✓ | |
| Status sesudah penanganan | 3 opsi radio berdeskripsi | ✓ | lihat di bawah |
| Hasil / catatan `(opsional)` | textarea 88 | – | |

**Status sesudah penanganan**

| Opsi | Keterangan | Efek pada form |
|---|---|---|
| `Aktif` (default) | `Ternak tetap di kandangnya.` | – |
| `Karantina` | `Ternak dipindah ke blok karantina.` | muncul dua pemilih berdampingan: `Kandang karantina` dan `Blok karantina` (hanya blok bertipe karantina, mis. K1/K2) |
| `Mati` | `Dicatat lewat form Catat Kematian.` | muncul banner info: `Status Mati tidak disimpan di catatan kesehatan. Anda akan diarahkan ke form Catat Kematian, dengan ternak yang sudah dipilih.`; label tombol berubah menjadi **`Lanjut ke Catat Kematian`** |

- Tombol: `Simpan` (atau `Lanjut ke Catat Kematian` → AFMS-118 dengan eartag terbawa; tidak menyimpan catatan kesehatan).
- Berhasil → toast `Catatan kesehatan tersimpan.`

---

## AFMS-111 · Detail Kesehatan

- Artboard: `Detail-Kesehatan`, `Detail-Kesehatan-Konfirmasi`, `Detail-Kesehatan-Sembuh`.
- App bar `Detail Kesehatan` + tombol ⋮ (`Tindakan lain: Ubah`). State `keadaan` = `normal | konfirmasi | sembuh`.

1. (Hanya `sembuh`) banner hijau `Sudah ditandai sembuh`.
2. Kartu tautan ternak (`DMB-0143` / `Betina · Garut · Kandang 1 · K2`).
3. Kartu rincian: `Tanggal` · `Jenis` · `Penyakit / keluhan` · `Tindakan` · `Obat · dosis` (`B-Kompleks · 2 ml`) · `Petugas` · `Status sesudah` (lencana) · `Blok karantina` (`Kandang 1 · K2`, bila ada) · blok `Hasil / catatan`.
4. Jejak: `Dicatat oleh Slamet · 13 Nov 2026 09.12`.
5. Bilah aksi: **`Tandai Sembuh`** (disembunyikan setelah sembuh).

**Dialog konfirmasi**: `Tandai DMB-0143 sembuh?` / `Kondisi ternak kembali Sehat dan karantina yang terkait diakhiri.` / `Batal` · `Tandai Sembuh` (utama).

---

## AFMS-112 · Karantina (daftar episode)

- Artboard: `Karantina-Layar`, `Karantina` (sedang dikarantina), `Karantina-Semua`.
- Kepala: judul `Karantina`, tombol Filter, chip status: **`Karantina`** (default) · `Clearance` · `Mati` · `Semua`.
- **Tanpa FAB** — karantina dibuat lewat Catat Kesehatan, Ternak Masuk (blok karantina), atau Mutasi.

1. Strip 4 kolom: `Dikarantina` 6 · `Sembuh` 5 · `Mati` 1 · `Rata-rata` 6,5 hari. Catatan: `Sembuh: bulan ini. Mati: saat karantina. Rata-rata: lama karantina yang sudah selesai.`
2. Kartu episode:
   - Baris 1: eartag + lama di kanan 15/20 **Bold** (`Hari ke-3` untuk yang berjalan; `7 hari` untuk yang selesai).
   - Baris 2: `Kandang 1 · K2 · mulai 11 Nov 2026` (selesai: `Kandang 1 · K1 · 4–11 Nov 2026`).
   - Baris 3: kondisi — penanganan terakhir, 13/18 `#374151` (`Nafsu makan turun — Suntik vitamin · B-Kompleks · 2 ml`, `Adaptasi ternak baru`, `Health Clearance — Hasil: Cleared`, `Kembung — Mati saat karantina`).
   - Baris 4: `Petugas: Slamet` + lencana: `Karantina` (peringatan) / `Clearance` (sukses) / `Mati` (bahaya).
   - Ketuk → AFMS-113.
3. Kaki: `Menampilkan 6 dari 6 episode` (clearance 18, mati 1, semua 25).

---

## AFMS-113 · Detail Karantina + Sheet Akhiri Karantina

- Artboard: `Detail-Karantina`, `Detail-Karantina-Akhiri` (kembali ke blok asal), `Detail-Karantina-Akhiri-Lain` (pindah ke kandang lain), `Detail-Karantina-Selesai`.
- State: `keadaan` = `aktif | selesai`; `lapisan` = `none | akhiri`; `cara` = `asal | lain | tetap`.

### Layar

1. Kartu kepala (padding 14): eartag 22/28 Bold; `Betina · Garut`; baris lama 14/20 SemiBold — `Karantina Hari ke-3` (aktif) / `Selesai 13 Nov 2026 · 2 hari`. Kanan: lencana `Karantina` / `Clearance`.
2. Kartu 2 × 2: `Blok karantina` Kandang 1 · K2 · `Asal` Kandang 1 · A2 · `Mulai` 11 Nov 2026 · `Hasil` `Belum selesai` / `Clearance`.
3. Seksi **Penanganan Selama Karantina** — baris min-tinggi 72 + chevron (judul `Pengobatan · Nafsu makan turun`; isi `Suntik vitamin · B-Kompleks 2 ml`; `13 Nov 2026 · Slamet`) → AFMS-111.
4. Bilah aksi: **`Akhiri Karantina`** (hilang bila sudah selesai).

### Sheet Akhiri Karantina

Bottom sheet (tinggi maks 780, menggulir), judul `Akhiri Karantina`:

| Field | Kontrol | Catatan |
|---|---|---|
| Tanggal selesai | tanggal, default hari ini | |
| Health clearance | 2 tombol-chip tinggi 44: **`Ya, sudah sehat`** (default) / `Tidak` | |
| Setelah karantina | 3 opsi radio berdeskripsi | |
| → `Kembali ke blok asal` | keterangan = blok asal (`Kandang 1 · A2`) | default |
| → `Pindah ke kandang lain` | `Pilih kandang dan blok tujuan.` | memunculkan dua pemilih: `Kandang tujuan`, `Blok tujuan` |
| → `Tetap di blok ini` | `Ternak tidak dipindahkan.` | |
| Catatan `(opsional)` | teks satu baris | |

Tombol `Akhiri Karantina` → episode selesai, status `Clearance`, ternak dipindah sesuai pilihan (membuat mutasi otomatis bila berpindah).

---

## AFMS-114 · Ternak Keluar (monitoring — tanpa input manual)

- Artboard: `Ternak-Keluar-Layar`, `Ternak-Keluar` (seluruh isi), `Ternak-Keluar-Kosong`.
- Di prototipe layar ini baca-saja (tanpa FAB): data tercatat otomatis dari penjualan, kematian, dan pemotongan. Kanvas terbaru menambah form **AFMS-115 Catat Ternak Keluar** (hibah, pindah farm, lainnya) tanpa titik masuk → **desain pelengkap `15-desain-pelengkap.md` §P-10** menambahkan FAB `Catat Ternak Keluar` (`exit.manage`), pil sumber manual, dan varian Rincian (AFMS-116) untuk catatan manual.
- Kepala: judul `Ternak Keluar`, Filter, chip periode (`Hari Ini`, `Minggu Ini`, **`Bulan Ini`**, `Tahun Ini`, `Pilih Tanggal`).

1. Strip 4 kolom: `Terjual` · `Mati` · `Dipotong` · `Total Keluar`. Catatan: `Tercatat otomatis dari penjualan, kematian, dan pemotongan.`

   | Periode | Terjual | Dipotong | Mati | Total |
   |---|---|---|---|---|
   | hari | 0 | 0 | 0 | 0 |
   | minggu | 0 | 2 | 1 | 3 |
   | bulan | 6 | 14 | 2 | 22 |

2. Kartu:
   - Baris 1: eartag + lencana jenis: `Terjual` (`#ECFDF5`/`#047857`) · `Dipotong` (`#FFFBEB`/`#B45309`) · `Mati` (`#FEF2F2`/`#B91C1C`).
   - Baris 2: `10 Nov 2026 · Kandang 1 · K2` + bobot keluar di kanan.
   - Baris 3: rujukan 13/18 `#6B7280` — `Kematian MATI-2026-11-0002` / `Pemotongan POTONG-2026-11-0003` / `Invoice INV-2026-11-0002 · Catering Amanah`.
   - Ketuk → AFMS-116.
3. Kaki: `Menampilkan 5 dari 22 ternak keluar`.
4. **Kosong**: ikon panah-keluar, `Belum ada ternak keluar pada periode ini`, `Ternak keluar tidak dicatat manual. Penjualan (invoice terbit), kematian, dan pemotongan otomatis mencatatnya di halaman ini.`

---

## AFMS-116 · Detail Ternak Keluar

- Artboard: `Rincian-Keluar` (dari penjualan), `Rincian-Keluar-Potong`, `Rincian-Keluar-Mati`. Parameter `sumber` = `jual | potong | mati`.
- App bar `Detail Ternak Keluar`. Baca-saja.

1. Kartu tautan ternak + lencana kategori (`Buka profil ternak`).
2. Kartu rincian:

   | Label | jual | potong | mati |
   |---|---|---|---|
   | Nomor | `KELUAR-2026-11-0001` | `KELUAR-2026-11-0004` | `KELUAR-2026-11-0006` |
   | Tanggal | 4 Nov 2026 | 9 Nov 2026 | 10 Nov 2026 |
   | Kandang asal | Kandang 2 · A1 | Kandang 2 · A2 | Kandang 1 · K2 |
   | Bobot saat keluar | 42,0 kg | 43,5 kg | 26,4 kg |
   | Bobot terakhir | 41,6 kg | 43,5 kg | 27,1 kg |
   | Customer | Catering Amanah | – | – |
   | PIC | Sarah Wulandari | Dian Prasetyo | Slamet |
   | Keterangan | – | – | `Mati: kembung` |

3. Seksi **Referensi Transaksi** — satu baris tautan min-tinggi 64: kotak ikon dokumen 36 (`#F3F4F6`), jenis sumber 13/18 `#6B7280` (`Invoice` / `Pemotongan` / `Kematian`), kode **15/20 SemiBold `#99394E`** (`INV-2026-11-0002` / `POTONG-2026-11-0003` / `MATI-2026-11-0002`), chevron → AFMS-510 / AFMS-403 / AFMS-119.
4. Jejak: `Tercatat otomatis saat invoice terbit · 4 Nov 2026 14.20` / `Tercatat otomatis saat pemotongan dikonfirmasi · …` / `Tercatat otomatis dari laporan kematian · …`.

---

## AFMS-117 · Kematian (daftar)

- Artboard: `Kematian` (Farm Manager), `Kematian-ABK` (tanpa rupiah).
- Peran: farm-manager, abk, super-admin. Bottom nav tampil.
- Kepala: judul `Kematian`, Filter, chip: `Minggu Ini`, **`Bulan Ini`**, `Tahun Ini`, `Semua`, `Pilih Tanggal`.

1. Strip **2 kolom**: `Mati Bulan Ini` 2 ekor · kolom kedua bergantung peran:
   - Non-ABK: `Kerugian Bulan Ini` → `Rp 4,4 jt`
   - **ABK**: `Menunggu Persetujuan` → `1 catatan`
2. Kartu:
   - Baris 1: eartag + tanggal.
   - Baris 2: `Kandang 1 · K2 · 26,4 kg`.
   - Baris 3: `Penyebab: kembung` (14/20 `#374151`).
   - Baris 4: `Estimasi kerugian **Rp 2.376.000**` — **disembunyikan untuk ABK**.
   - Baris 5: `Petugas: Slamet` + lencana: `Dilaporkan` (peringatan) / `Disetujui` (sukses).
   - Ketuk → AFMS-119.
3. Kaki: `Menampilkan 2 dari 2 catatan`.
4. **Kosong**: ikon centang-lingkaran, `Tidak ada kematian pada periode ini`, `Tidak ada ternak yang mati pada periode yang dipilih.`
5. FAB `Catat Kematian` → AFMS-118.

---

## AFMS-118 · Catat Kematian

- Artboard: `Catat-Kematian` (awal), `Catat-Kematian-Terisi` (Farm Manager), `Catat-Kematian-ABK` (tanpa rupiah), `Catat-Kematian-Konfirmasi`, `Catat-Kematian-Salah`.
- App bar ✕ + `Catat Kematian`. State `keadaan` = `awal | terisi | konfirmasi | salah`.

| Field | Kontrol | Wajib | Catatan |
|---|---|:-:|---|
| Tanggal | tanggal, default hari ini | ✓ | |
| Eartag | teks huruf besar + tombol Scan QR | ✓ | harus ternak yang masih aktif → `Eartag wajib diisi dengan ternak yang masih ada di farm.` |
| *(kartu ternak)* | kartu merah muda: `Jantan · Garut · Kandang 1 · K2` / `Bobot terakhir **26,4 kg** · 29 Okt 2026` | | muncul setelah eartag valid |
| Bobot saat mati | desimal SemiBold + `kg` | ✓ | `Bobot saat mati wajib diisi.` |
| Harga per kg | `Rp` + angka, default `90.000` | – | **disembunyikan untuk ABK**. Bantuan: `Terisi dari pengaturan. Estimasi kerugian **Rp 2.376.000**` (= bobot × harga, dihitung langsung) |
| Penyebab | teks, placeholder `Contoh: kembung, diare` | ✓ | `Penyebab wajib diisi.` |
| Petugas | pemilih | ✓ | |
| Foto bukti `(opsional, maks. 5 MB)` | area unggah putus-putus `Ambil foto` | – | kamera; tolak berkas > 5 MB |
| Catatan `(opsional)` | textarea | – | |

- Tombol `Simpan` → **dialog konfirmasi** (aksi tidak bisa dibatalkan):
  - Judul `Catat kematian DMB-0098?`
  - Isi `Status ternak menjadi Mati dan ternak keluar dari populasi. Catatan ini tidak bisa dibatalkan dari aplikasi.`
  - Tombol `Batal` (outline) · **`Catat Kematian`** (bahaya `#B91C1C`, bobot 1,3).
- Setelah dikonfirmasi → status catatan `Dilaporkan`, menunggu persetujuan manajer; ternak otomatis muncul di Ternak Keluar.

---

## AFMS-119 · Detail Kematian

- Artboard: `Detail-Kematian` (dilaporkan), `Detail-Kematian-Disetujui`, `Detail-Kematian-ABK` (tanpa rupiah dan tombol).
- State `keadaan` = `dilaporkan | disetujui`.

1. (Hanya `disetujui`) banner hijau: `Disetujui oleh Dian Prasetyo · 3 Nov 2026`.
2. Kartu tautan ternak (`DMB-0109` / `Betina · Ekor Gemuk · Kandang 3 · B1`) + lencana `Dilaporkan` / `Disetujui`.
3. Kartu rincian: `Tanggal` 2 Nov 2026 · `Bobot saat mati` 22,8 kg · `Penyebab` Diare · `Petugas` Agus · `Harga per kg` Rp 90.000 · `Estimasi kerugian` Rp 2.052.000 · blok `Catatan`.
   - **ABK**: baris `Harga per kg` dan `Estimasi kerugian` disembunyikan.
4. Seksi **Foto Bukti** — pratinjau tinggi 160, radius 14 (placeholder `#EEF0F3` di artboard); ketuk → penampil gambar layar penuh. Sembunyikan seksi bila tidak ada foto.
5. Jejak: `Dilaporkan oleh Agus · 2 Nov 2026 06.40`.
6. Bilah aksi: **`Setujui`** — hanya untuk farm-manager / super-admin dan hanya saat status `Dilaporkan`.
