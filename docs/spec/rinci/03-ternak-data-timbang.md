# 03 · Ternak — Master Data, Ternak Masuk, Penimbangan

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`16-ternak`](../screens/16-ternak.md) · [`17-ternak-masuk`](../screens/17-ternak-masuk.md) · [`18-penimbangan`](../screens/18-penimbangan.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-101** Daftar Ternak (Master Data) + Sheet Filter · **AFMS-102** Detail Ternak · **AFMS-103** Ubah Ternak · **AFMS-104** Ternak Masuk · **AFMS-105** Catat Ternak Masuk · **AFMS-106** Penimbangan · **AFMS-107** Input Timbang · **AFMS-108** Koreksi Bobot.

Token & komponen dasar: `../DESIGN.md`. Pola app bar, field, bottom sheet, toast: `01-umum-auth.md` §Pola bersama.

---

## Pola bersama layar daftar (dipakai di hampir semua modul)

**Kepala daftar** = app bar (Kembali + judul + opsional tombol ikon **Filter** 44 × 44 berbingkai `#E5E7EB` radius 12; lencana jumlah filter aktif seperti lencana notifikasi) lalu, masih di dalam header putih (padding kiri 10, bawah 12, gap 12):
- **Kolom cari** tinggi 44, radius 12, border `#8A92A0`, ikon kaca pembesar kiri, tombol ✕ saat terisi.
- **Baris chip** tinggi 36 radius 18 (aktif: latar `#FDF5F7`, border `#B84A62`, teks `#99394E` SemiBold; nonaktif: putih, border `#D1D5DB`, teks `#374151` Medium). Chip periode standar: `Hari Ini`, `Minggu Ini`, `Bulan Ini`, `Tahun Ini`, `Pilih Tanggal` (membuka date range picker); baris menggulir horizontal bila tidak muat.

**Strip ringkasan 3 kolom**: satu kartu dibagi 3 dengan garis vertikal `#EEF0F3`; tiap sel padding `10 6`, label 11/14 `#4B5563`, nilai 16/22 Bold tabular, rata tengah.

**Kartu butir daftar**: kartu mandiri (bukan baris dalam kartu), margin atas 8, padding `12 14`, radius 14, border `#E5E7EB`, gap 4. Baris 1: pengenal 17/22 **Bold** tabular (kiri) + lencana status / nilai (kanan). Baris 2: 13/18 `#4B5563`. Baris 3: 13/20 `#6B7280` (kiri) + nilai 15/20 SemiBold (kanan).

**Kaki daftar**: teks tengah 13/18 `#4B5563`: `Menampilkan 8 dari 120 ternak` (atau `N ternak ditemukan` saat mencari). Muat halaman berikutnya saat menggulir ke bawah (paging).

**FAB melebar** (aksi tambah utama): tinggi 52, radius 26, latar `#B84A62`, teks putih 15/20 SemiBold, ikon `+` 22, padding `0 20 0 16`, bayangan `0 6 16 rgba(31,41,55,0.22)`; posisi kanan 16, 16 di atas bottom nav. Isi daftar diberi padding bawah 120 agar butir terakhir tidak tertutup.

**Kerangka memuat (skeleton)**: blok 64 radius 14 `#EEF0F3` (pengganti strip ringkasan) + 4 kartu berisi tiga batang (120 × 18 `#E5E7EB`; 190 × 12 dan 140 × 12 `#EEF0F3`, radius 6).

**Tab garis bawah**: tinggi 44, sama lebar; aktif: garis bawah 2 `#B84A62`, teks `#99394E` SemiBold; nonaktif: teks `#4B5563` Medium. Ukuran teks 13/18 (5 tab) atau 14/20 (2 tab).

**Dialog konfirmasi**: margin sisi 24, radius 20, padding 20; judul 18/24 SemiBold; isi 14/20 `#4B5563`; dua tombol sama lebar tinggi 48 gap 12 — kiri outline `#8A92A0` (`Batal`), kanan aksi (utama `#B84A62` atau bahaya `#B91C1C`).

**Field pemilih (dropdown / tanggal)**: tampil seperti field (tinggi 48, radius 12) dengan ikon di kanan — chevron bawah untuk pilihan, kalender untuk tanggal. Nilai kosong berwarna `#6B7280` (`Pilih`, `Pilih ras`, …). Ketuk → bottom sheet daftar pilihan / date picker.

**Tombol segmen (pilihan 2–3)**: tombol sama lebar tinggi 48 (atau 44 untuk 3 opsi, teks 13/18), radius 12. Terpilih: border **2** `#B84A62`, latar `#FDF5F7`, teks `#99394E` SemiBold. Tidak: border 1 `#8A92A0`, latar putih.

**Banner info** (biru): latar `#F0F9FF`, border `#BAE6FD`, radius 14, padding `12 14`, ikon info 20 `#0369A1`, teks 13/18 `#0C4A6E`. **Banner peringatan** (kuning): `#FFFBEB` / `#FDE68A` / ikon `#B45309` / teks `#78350F`. **Banner bahaya**: `#FEF2F2` / `#FECACA` / `#B91C1C` / `#7F1D1D`.

---

## AFMS-101 · Daftar Ternak (judul layar: `Master Data Ternak`)

- Artboard: `Daftar-Ternak-Layar` (interaktif), `Daftar-Ternak` (Farm Manager), `Daftar-Ternak-ABK` (tanpa tombol Ternak Masuk), `Filter-Ternak` (sheet, 2 filter dipilih), `Daftar-Ternak-Kosong`, `Daftar-Ternak-Memuat`.
- Bottom nav tampil, tab **Modul** aktif.
- State: `status` = `aktif (default) | semua`; `q` (cari eartag); `saring` (jumlah filter aktif); `keadaan` = `normal | memuat`.

### Struktur

1. Kepala: judul `Master Data Ternak`, tombol Filter (label aksesibilitas `Filter` / `Filter, 2 aktif`), kolom cari placeholder `Cari eartag…`, chip `Aktif` | `Semua`.
2. Strip ringkasan: `Sakit` 4 · `Dikarantina` 6 · `Total Bobot` 3.962 kg.
3. Kartu ternak:
   - Baris 1: eartag (`DMB-0142`) + lencana **status**.
   - Baris 2: `Jantan · Garut` (kelamin · ras).
   - Baris 3: lokasi `Kandang 2 · A1` (atau `Keluar 10 Nov 2026` bila sudah keluar) + bobot terakhir `38,5 kg`.
   - Baris 4 (opsional, margin atas 4): lencana **kondisi** dan/atau lencana `Karantina` (peringatan).
4. Kaki: `Menampilkan 8 dari 120 ternak` (chip Semua: dari 164).
5. FAB `Ternak Masuk` → AFMS-105 — **hanya `farm-manager` dan `super-admin`**.

| Status ternak | Latar | Teks |
|---|---|---|
| Aktif | `#ECFDF5` | `#047857` |
| Mati | `#FEF2F2` | `#B91C1C` |
| Terjual Hidup | `#F3F4F6` | `#374151` |

| Kondisi | Latar | Teks | Tampil sebagai lencana? |
|---|---|---|---|
| Sehat | – | – | tidak (bawaan) |
| Sakit | `#FEF2F2` | `#B91C1C` | ya |
| Lemah | `#FFFBEB` | `#B45309` | ya |
| Menyusui / Sapih / Adaptasi Ternak Baru | `#F0F9FF` | `#0369A1` | ya |

Ketuk kartu → AFMS-102.

**Kosong** (cari tanpa hasil): `Ternak tidak ditemukan` / `Tidak ada eartag yang cocok dengan “{q}”. Periksa kembali atau ubah status dan filter.` / tombol outline `Hapus pencarian`.

### Sheet Filter

Bottom sheet tinggi (mulai y = 84, isi menggulir, bilah aksi menempel). Judul `Filter`.

| Filter | Kontrol | Pilihan |
|---|---|---|
| Kandang | pemilih | `Semua kandang`, daftar kandang |
| Blok | pemilih | `Semua blok`, daftar blok (bergantung kandang) |
| Kelamin | chip tunggal | `Semua`, `Jantan`, `Betina` |
| Ras | pemilih | `Semua ras`, daftar ras (mis. Garut, Ekor Gemuk) |
| Supplier | pemilih | `Semua supplier`, daftar supplier |
| Kondisi | chip (multi) | `Sehat`, `Sakit`, `Lemah`, `Menyusui`, `Sapih`, `Adaptasi Ternak Baru` |
| Dikarantina | chip tunggal | `Semua`, `Ya`, `Tidak` |

- Pemilih yang sedang berisi nilai ditonjolkan: border `#B84A62`, latar `#FDF5F7`, teks `#99394E` SemiBold.
- Bilah aksi: `Reset` (outline, lebar tetap 112) + **`Terapkan (2)`** (utama; angka = jumlah filter aktif).

---

## AFMS-102 · Detail Ternak

- Artboard: `Detail-Ternak` (tab Ringkasan), `Detail-Ternak-Bobot`, `Detail-Ternak-Kesehatan`, `Detail-Ternak-Mutasi`, `Detail-Ternak-Dokumen` (kosong), `Detail-Ternak-Finance`, `Detail-Ternak-Keluar`, `Detail-Ternak-Menu` (sheet ⋮).
- State: `tab` = `ringkasan | bobot | kesehatan | mutasi | dokumen`; `keadaan` = `aktif | keluar`; `lapisan` = `none | menu`.

### Aturan peran

| Elemen | farm-manager | abk | finance | super-admin |
|---|:-:|:-:|:-:|:-:|
| Kartu `Akumulasi Biaya` + baris `Harga beli` | – | – | ✓ | ✓ |
| Bilah aksi bawah (Timbang / Kesehatan / Mutasi) | ✓ | ✓ | – | ✓ |
| Tombol ⋮ `Tindakan lain` | ✓ | ✓ | – | ✓ |
| Menu `Ubah Data` | ✓ | – | – | ✓ |

Ternak yang **sudah keluar**: bilah aksi dan tombol ⋮ disembunyikan untuk semua peran.

### Struktur

1. App bar `Detail Ternak` + tombol ⋮.
2. (Hanya `keluar`) banner bahaya: **`Sudah keluar: Mati`** / `10 Nov 2026 · Penyebab: kembung`.
3. **Kartu identitas** (padding 14, gap 14): foto 64 × 64 radius 14 (placeholder `#F3F4F6` + ikon kamera 28 `#6B7280`, `contentDescription` `Belum ada foto`); eartag 22/28 Bold; `Jantan · Garut`; lencana status.
4. **Grid angka 2 kolom** (kartu min-tinggi 96, angka 22/32 Bold):
   - `Bobot Terakhir` → `38,5 kg` / `ditimbang 10 Nov 2026`
   - `Kenaikan Bobot` → `+10,3 kg` / `151 g/hari`
   - `Kandang` → `Kandang 2 · A1` / `sejak 10 Sep 2026` (melebar 2 kolom bila kartu biaya tidak tampil; untuk ternak keluar: `lokasi terakhir`)
   - `Akumulasi Biaya` → `Rp 2.310.000` / `termasuk harga beli` (hanya finance & super-admin)
5. **Tab**: `Ringkasan` · `Bobot` · `Kesehatan` · `Mutasi` · `Dokumen`.
6. **Bilah aksi bawah** (3 tombol, gap 8): **`Timbang`** (utama, bobot 1,2) → AFMS-107 dengan eartag terisi · `Kesehatan` (outline primary) → AFMS-110 · `Mutasi` (outline primary) → AFMS-205.

### Isi tiap tab

**Ringkasan** — baris kunci–nilai (label `#4B5563`, nilai rata kanan):

| Label | Contoh | Catatan |
|---|---|---|
| Ras | Garut | |
| Kelamin | Jantan | |
| Tanggal lahir | `14 Mar 2026 · 8 bulan` | usia dihitung |
| Warna eartag | Kuning | |
| Asal | `Pembelian · UD Berkah Ternak` | |
| Tanggal masuk | `3 Sep 2026 · 71 hari` | lama di farm (tanpa hitungan bila sudah keluar) |
| Bobot awal | 28,2 kg | |
| Kondisi | Sehat | |
| Dikarantina | Tidak | |
| Harga beli | Rp 1.850.000 | hanya finance & super-admin |
| Tanggal keluar / Alasan keluar / Bobot keluar | `10 Nov 2026` / `Mati · kembung` / `26,4 kg` | hanya ternak keluar |

**Bobot**
- Kartu grafik `Pertumbuhan bobot (kg)`: grafik garis (garis `#B84A62` tebal 2, area di bawah `#FDF5F7`, titik lingkaran putih bergaris; titik terakhir terisi penuh + label nilai `38,5`); garis kisi `#EEF0F3`; label sumbu 11 `#6B7280` (Y: 28–40; X: `3 Sep`, `Okt`, `10 Nov`). Sediakan `contentDescription` yang merangkum tren.
- Kartu 2 × 2: `Bobot awal` 28,2 kg · `Bobot terakhir` 38,5 kg · `Total kenaikan` +10,3 kg · `Rata-rata` 151 g/hari.
- Seksi **Riwayat Bobot** — baris min-tinggi 64: kiri tanggal 15/20 SemiBold + `Rutin · Agus` (jenis · petugas); kanan bobot 15/20 SemiBold + selisih 13/18 berwarna (`+1,7 kg · +4,6%` hijau `#047857`; turun merah `#B91C1C`; baris pertama `Bobot awal` abu). Ketuk baris (atau geser kiri) → AFMS-108 Koreksi Bobot.

**Kesehatan** — baris min-tinggi 72 + chevron: judul jenis penanganan (`Vitamin`, `Obat Cacing`, `Health Clearance`), isi (`B-Kompleks 2 ml`, `Hasil: Cleared`), `20 Okt 2026 · Agus` (12/16 `#6B7280`). Ketuk → AFMS-111. Catatan di bawah: `Ternak ini belum pernah dikarantina.` (atau riwayat karantina bila ada).

**Mutasi** — baris: judul (`Mutasi Masuk`, `Mutasi Keluar`, `Masuk`) + tanggal kanan; isi `dari Kandang 1 ke Kandang 2 · Blok A1`.

**Dokumen** — kosong: ikon berkas 48, `Belum ada dokumen`, `Dokumen yang terkait ternak ini akan muncul di sini.`

### Sheet Tindakan Lain (⋮)

Bottom sheet `Tindakan Lain`, kartu berisi baris min-tinggi 56:
- `Ubah Data` (ikon pensil, kotak `#F3F4F6`) → AFMS-103 — hanya farm-manager & super-admin.
- `Catat Kematian` (teks & ikon `#B91C1C`, kotak `#FEF2F2`) → AFMS-118 dengan eartag terisi.

---

## AFMS-103 · Ubah Ternak

- Artboard: `Ubah-Ternak` (layar pertama), `Ubah-Ternak-Penuh`, `Ubah-Ternak-Salah` (eartag sudah dipakai), `Ubah-Ternak-Batal` (dialog buang).
- App bar memakai tombol **✕ Tutup** (bukan panah), judul `Ubah Ternak`. Peran: farm-manager, super-admin.

Banner info di atas form: `Kandang, blok, status, dan bobot tidak diubah di sini. Gunakan Mutasi, Kesehatan, atau Penimbangan.`

| Seksi | Field | Kontrol | Wajib | Catatan |
|---|---|---|:-:|---|
| **Identitas** | Eartag | teks SemiBold, huruf besar otomatis | ✓ | kosong → `Eartag wajib diisi.` · duplikat → `Eartag sudah ada sebelumnya.` |
| | Kelamin | segmen `Jantan` / `Betina` | ✓ | |
| | Ras `(opsional)` | pemilih | – | |
| | Tanggal lahir | tanggal | – | separuh lebar |
| | Warna eartag | teks | – | separuh lebar |
| | Foto `(opsional)` | area putus-putus tinggi 64 (border dashed `#8A92A0`), ikon kamera, `Ambil atau pilih foto` | – | kamera atau galeri |
| **Asal** | Asal ternak | 3 chip-tombol tinggi 44: `Pembelian` / `Lahir di Farm` / `Titipan Mitra` | ✓ | |
| | Supplier `(opsional)` | pemilih | – | |
| | Tanggal masuk | tanggal | – | separuh lebar |
| | Bobot awal | **terkunci** (latar `#F3F4F6`, gembok) | – | bantuan: `Bobot awal berubah lewat Penimbangan, bukan dari form ini.` |
| | Harga beli `(opsional)` | angka dengan awalan `Rp` (padding kiri 44) | – | **hanya tampil bila Asal = Pembelian** |
| | ID induk `(opsional)` | tombol cari (ikon kaca pembesar, `Cari eartag induk`) | – | bantuan: `Dipilih dari ternak betina yang sudah terdaftar.` |
| **Catatan** | Catatan `(opsional)` | textarea tinggi 88 | – | |

- Bilah aksi: `Simpan Perubahan`. Berhasil → toast gelap-hijau `Data ternak diperbarui.` lalu kembali ke Detail.
- Menutup dengan perubahan belum disimpan → dialog **`Buang perubahan?`** / `Perubahan pada data DMB-0142 belum disimpan dan akan hilang.` / `Batal` · `Buang` (bahaya). Berlaku juga untuk tombol kembali sistem.

---

## AFMS-104 · Ternak Masuk (daftar)

- Artboard: `Ternak-Masuk-Layar`, `Ternak-Masuk` (seluruh isi), `Ternak-Masuk-Kosong`.
- Kepala: judul `Ternak Masuk`, tombol Filter, chip periode (`Hari Ini`, `Minggu Ini`, **`Bulan Ini`** default, `Tahun Ini`, `Pilih Tanggal`).
- Strip ringkasan: `Jumlah Masuk` · `Total Bobot Awal` · `Rata-rata`. Di bawahnya: `Supplier utama: **UD Berkah Ternak (8 ekor)**` (13/18).

| Periode | Jumlah | Total bobot | Rata-rata | Supplier utama |
|---|---|---|---|---|
| hari | 0 ekor | 0 kg | 0 kg | - |
| minggu | 3 ekor | 82,7 kg | 27,6 kg | UD Berkah Ternak (3 ekor) |
| bulan | 11 ekor | 302,5 kg | 27,5 kg | UD Berkah Ternak (8 ekor) |
| tahun | 96 ekor | 2.611 kg | 27,2 kg | UD Berkah Ternak (61 ekor) |

- Daftar **dikelompokkan per tanggal** — judul seksi `8 Nov 2026 · 3 ekor`. Kartu: eartag + bobot awal; `Jantan · Garut`; `UD Berkah Ternak · Kandang 1 · K1` (asal · penempatan; asal bisa `Lahir di farm`). Ketuk → AFMS-102.
- Kaki: `Menampilkan 7 dari 11 ternak`.
- **Kosong**: ikon panah-masuk, `Belum ada ternak masuk pada periode ini`, `Pilih periode lain, atau catat ternak yang baru datang.`
- FAB `Catat Ternak Masuk` → AFMS-105 — hanya farm-manager & super-admin.

---

## AFMS-105 · Catat Ternak Masuk

- Artboard: `Catat-Ternak-Masuk` (awal), `Catat-Ternak-Masuk-Terisi`, `Catat-Ternak-Masuk-Salah` (eartag kembar + wajib kosong), `Catat-Ternak-Masuk-Berhasil`.
- App bar ✕ + `Catat Ternak Masuk`. State `keadaan` = `awal | terisi | salah | berhasil`.

| Seksi | Field | Kontrol | Wajib | Validasi / catatan |
|---|---|---|:-:|---|
| **Identitas** | Eartag | teks SemiBold huruf besar, placeholder `Contoh: DMB-0174`; tombol **Scan QR eartag** 44 × 44 di dalam field (latar `#F9E5EA`, ikon `#99394E`) | ✓ | `Eartag wajib diisi.` · `Eartag sudah ada sebelumnya.` |
| | Kelamin | segmen `Jantan` / `Betina` (awal: belum ada yang terpilih) | ✓ | `Kelamin wajib dipilih.` (kedua tombol berbingkai merah) |
| | Ras `(opsional)` | pemilih, kosong `Pilih ras` | – | |
| | Tanggal lahir | tanggal, kosong `Pilih` | – | |
| | Warna eartag | teks | – | |
| | Foto `(opsional)` | area unggah putus-putus | – | |
| **Asal** | Asal ternak | `Pembelian` (default) / `Lahir di Farm` / `Titipan Mitra` | ✓ | |
| | *Sumber* `(opsional)` | pemilih; **label berubah mengikuti asal**: `Supplier` (`Pilih supplier`) / `Induk` (`Pilih induk`) / `Mitra` (`Pilih mitra`) | – | |
| | Tanggal masuk | tanggal, default `Hari ini` | ✓ | |
| | Bobot awal | desimal SemiBold dengan akhiran `kg`, placeholder `0,0` | ✓ | harus > 0 → `Bobot awal wajib diisi.` |
| | Harga beli `(opsional)` | `Rp` + angka | – | hanya bila Asal = Pembelian |
| **Penempatan** | Kandang | pemilih | ✓ | `Kandang wajib dipilih.` |
| | Blok | pemilih (bergantung kandang) | – | |
| | *(banner)* | peringatan: `K1 adalah blok karantina. Ternak ini langsung tercatat sedang dikarantina.` | | muncul bila blok terpilih bertipe karantina |
| | Kondisi | pemilih, default `Sehat` (contoh terisi: `Adaptasi Ternak Baru`) | ✓ | |
| | Catatan `(opsional)` | textarea | – | |

- Bilah aksi: `Simpan`.
- **Berhasil** → dialog tengah (rata tengah): lingkaran 56 `#ECFDF5` + centang `#047857`; judul `Ternak DMB-0174 tersimpan`; isi `Catat lagi akan mempertahankan tanggal, supplier, dan kandang.`; tombol `Selesai` (outline → kembali ke daftar) dan **`Catat Lagi`** (utama → kosongkan eartag, bobot, kelamin; pertahankan sisanya).

---

## AFMS-106 · Penimbangan

- Artboard: `Penimbangan-Layar`, `Penimbangan` (tab Hasil Timbang), `Penimbangan-Belum`, `Penimbangan-Geser` (geser kartu → Koreksi), `Penimbangan-Kosong`.
- Peran: farm-manager, abk, super-admin. Bottom nav tampil.
- State: `tab` = `hasil | belum`; `keadaan` = `normal | kosong`.

### Struktur

1. Kepala: judul `Penimbangan`, tombol Filter.
2. **Navigasi tanggal** (padding kiri 10, gap 8): tombol `‹` 44 (`Hari sebelumnya`) · tombol tanggal melebar tinggi 44 (ikon kalender + `Hari ini, 13 Nov 2026`, 15/20 SemiBold, border `#8A92A0`) → date picker · tombol `›` (`Hari berikutnya`) — **nonaktif saat tanggal = hari ini** (latar `#F3F4F6`, border `#E5E7EB`, ikon `#6B7280`).
3. **Tab**: `Hasil Timbang · 12` | `Belum Ditimbang · 15` (angka = jumlah).

### Tab Hasil Timbang

- Strip ringkasan: `Ditimbang` 12 ekor · `Rata-rata Bobot` 34,8 kg · `Belum Pernah` 3 ekor.
- Kartu hasil: baris 1 eartag + bobot (keduanya 17/22 Bold); baris 2 lokasi `Kandang 2 · A1` + selisih berwarna 13/18 SemiBold (`+0,9 kg · +2,3%` hijau; `−9,0 kg · −33,3%` merah); baris 3 `Sebelumnya 38,5 kg · Agus` (13/18 `#6B7280`); lencana opsional:
  - `Tidak wajar` (peringatan `#FFFBEB`/`#B45309`) — perubahan melebihi ambang.
  - `Dikoreksi` (netral `#F3F4F6`/`#374151`).
- **Geser kartu ke kiri** → kartu bergeser 96 dan menyingkap aksi **Koreksi** (latar `#B84A62`, ikon pensil + teks putih 13/18 SemiBold) → AFMS-108. Di Compose: `SwipeToDismissBox` / `AnchoredDraggable` dengan jangkar 96.
- Kaki: `Menampilkan 6 dari 12 hasil timbang`.
- **Kosong**: ikon timbangan, `Belum ada penimbangan hari ini`, `Hasil timbang tanggal ini akan muncul di sini.`, tombol utama `Input Timbang`. (FAB disembunyikan pada keadaan ini.)

### Tab Belum Ditimbang

- Pengantar: `Ternak yang melewati jadwal timbang. Ketuk untuk langsung menimbang.`
- Kartu + chevron: eartag + bobot terakhir; lokasi; keterangan 13/18 SemiBold berwarna:
  - `Terakhir 5 Okt 2026 · 39 hari lalu` → `#B45309`
  - `Belum pernah ditimbang sejak masuk` → `#B91C1C`
- Ketuk → AFMS-107 dengan eartag terisi. Kaki: `Menampilkan 6 dari 15 ternak`.

FAB `Input Timbang` → AFMS-107.

---

## AFMS-107 · Input Timbang

Layar input cepat untuk menimbang banyak ternak berturut-turut.

- Artboard: `Input-Timbang` (awal), `Input-Timbang-Terisi`, `Input-Timbang-Tidak-Ditemukan`, `Input-Timbang-Ditolak`, `Input-Timbang-Peringatan`, `Input-Timbang-Berhasil`.
- App bar ✕ + `Input Timbang`. State `keadaan` = `awal | terisi | tidak-ditemukan | ditolak | peringatan | berhasil`.

### Struktur

1. **Eartag** — field lebih besar: tinggi 52, teks **17/22 SemiBold** huruf besar tabular, placeholder `Ketik atau scan eartag`; tombol **Scan QR eartag** 44 × 44 di dalam field. Tidak ketemu → border merah + `Ternak tidak ditemukan.`
2. **Kartu ternak ditemukan** (muncul setelah eartag valid): latar `#FDF5F7`, border `#F9E5EA`, radius 14, padding `12 14`; kotak ikon label 40 radius 12; baris 1 `Jantan · Garut · Kandang 2 · A1` (14/20 SemiBold); baris 2 `Bobot sebelumnya **38,5 kg** · 10 Nov 2026` (13/18).
3. **Bobot** — field raksasa: tinggi **76**, radius 14, teks **36/44 Bold** rata tengah tabular, placeholder `0,0`, akhiran `kg` 18/24 SemiBold `#4B5563`.
   - Sebelum ternak ditemukan: **nonaktif**, latar `#F3F4F6`, border `#D1D5DB`.
   - Setelah ternak ditemukan: border **2** `#B84A62`, fokus otomatis, keyboard desimal.
   - Di bawahnya, **selisih langsung** (14/20 SemiBold): `+0,9 kg (+2,3%) dari timbang sebelumnya` — hijau bila naik, merah bila turun, abu bila sama.
   - Bila |perubahan| > 30%: peringatan lunak 13/18 `#B45309` `Perubahannya besar dibanding bobot sebelumnya. Periksa kembali sebelum menyimpan.` (tetap boleh disimpan).
4. **Tanggal** (default `Hari ini`) dan **Petugas** (pemilih, default pengguna yang masuk) — berdampingan.
5. **Catatan** `(opsional)` — satu baris.
6. Bilah aksi dua tombol (gap 12): `Simpan` (outline primary, bobot 1) dan **`Simpan & Berikutnya`** (utama, bobot 1,6; juga aksi tombol Enter keyboard).

### Aturan validasi & hasil

| Kondisi | Hasil |
|---|---|
| Eartag tidak dikenal | `Ternak tidak ditemukan.` |
| Bobot kosong / ≤ 0 | `Bobot wajib diisi dan harus lebih dari 0.` |
| Bobot > 250 kg (**ditolak server**) | border merah + `Bobot 394 kg untuk DMB-0142 tidak wajar (batas: 0–250 kg). Periksa kembali input.` Data **tidak** tersimpan. |
| Tersimpan, perubahan ≤ 30% | toast sukses: **`Bobot tersimpan.`** `DMB-0142 · 39,4 kg` |
| Tersimpan, perubahan > 30% | toast **peringatan** (kuning, ikon segitiga): **`Bobot tersimpan`**`, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi.` `DMB-0143 · 18,0 kg` — hasil ditandai `Tidak wajar` dan memicu notifikasi ke manajer. |

Setelah tersimpan: kosongkan Eartag & Bobot, fokus kembali ke Eartag (siap ternak berikutnya); Tanggal dan Petugas dipertahankan. Batas 250 kg dan ambang 30% adalah aturan server — perlakukan pesan server sebagai sumber kebenaran, validasi lokal hanya untuk umpan balik cepat.

---

## AFMS-108 · Sheet Koreksi Bobot

- Artboard: `Koreksi-Timbang`, `Koreksi-Timbang-Salah` (alasan kosong). Bottom sheet di atas Detail Ternak tab Bobot (atau Penimbangan).
- Judul `Koreksi Bobot`.

1. Kartu acuan (latar `#F8F9FB`, border `#E5E7EB`, padding `12 14`): kiri `Bobot tercatat` (13/18 `#4B5563`) + `DMB-0142 · 10 Nov 2026 · Agus` (13/18 `#6B7280`); kanan nilai lama **20/28 Bold** `38,5 kg`.
2. **Bobot baru** — field tinggi 64, teks 30/38 Bold rata tengah, border 2 `#B84A62`, akhiran `kg`. Salah: `Bobot baru wajib diisi dan harus lebih dari 0.`
3. **Alasan koreksi** — teks, placeholder `Contoh: salah ketik angka`. **Wajib** → `Alasan koreksi wajib diisi.`
4. Catatan: `Data lama tidak dihapus, hanya ditandai sudah dikoreksi.`
5. Tombol `Simpan Koreksi`.

Koreksi membuat catatan baru dan menandai catatan lama `Dikoreksi` (jejak audit dipertahankan).
