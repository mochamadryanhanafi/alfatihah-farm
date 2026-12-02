# 07 · Pemotongan & Karkas

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`25-pemotongan`](../screens/25-pemotongan.md) · [`26-karkas`](../screens/26-karkas.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-401** Pemotongan · **AFMS-402** Jadwalkan Potong · **AFMS-403** Detail Batch Potong · **AFMS-404** Input Bobot Potong (sheet) · **AFMS-405** Karkas · **AFMS-406** Detail Karkas.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama. Daftar centang ternak: `05-kandang.md` §AFMS-205 Langkah 2.

## Alur

`Jadwalkan Potong` (pilih ternak) → batch **Terjadwal** → isi bobot per ekor (**Dipotong**; tiap pengisian langsung membuat **Karkas** berstatus *Fresh*) → `Selesaikan Batch` (**Selesai**) → `Terima ke Cold Storage` (AFMS-409). Ternak yang dipotong otomatis tercatat di Ternak Keluar.

| Status batch | Latar | Teks |
|---|---|---|
| Terjadwal | `#F0F9FF` | `#0369A1` |
| Dipotong | `#FFFBEB` | `#B45309` |
| Karkas Tercatat | `#FFFBEB` | `#B45309` |
| Selesai | `#ECFDF5` | `#047857` |
| Dibatalkan | `#F3F4F6` | `#374151` |

---

## AFMS-401 · Pemotongan (daftar batch)

- Artboard: `Pemotongan-Layar`, `Pemotongan` (seluruh isi), `Pemotongan-Kosong`.
- Kepala: judul `Pemotongan`, Filter (`Filter tanggal potong`), chip status: **`Semua`** · `Terjadwal` · `Dipotong` · `Karkas Tercatat` · `Selesai` · `Dibatalkan`.

1. Strip 3 kolom: `Batch aktif` 2 · `Jadwal hari ini` 1 · `Dipotong bulan ini` 14 ekor.
2. Kartu batch (gap 6) — ketuk → AFMS-403:
   - Baris 1: kode `POTONG-2026-11-0005` 15/20 Bold + lencana status.
   - Baris 2: `Tanggal potong 15 Nov 2026 · Dijual` (alasan: `Dijual` / `Sakit`).
   - Baris 3: progress bar tinggi 8 (isi `#B84A62`; **hijau `#047857` saat penuh**) + `dipotong 2 / 6 ekor` (13/18 SemiBold).
3. Kaki: `Menampilkan 5 batch`.
4. **Kosong**: ikon kalender, `Belum ada batch potong`, `Pilih ternak dan tanggal lewat tombol Jadwalkan Potong.`
5. FAB `Jadwalkan Potong` → AFMS-402.

---

## AFMS-402 · Jadwalkan Potong

- Artboard: `Jadwalkan-Potong` (layar pertama), `Jadwalkan-Potong-Terisi`, `Jadwalkan-Potong-Salah` (belum ada ternak dipilih).
- App bar ✕ + `Jadwalkan Potong`. Satu layar dengan dua seksi bernomor.

**Seksi `1. Jadwal`**

| Field | Kontrol | Catatan |
|---|---|---|
| Tanggal potong | tanggal, default `Hari ini · 13 Nov 2026` | bantuan: `Pemotongan dicatat pada tanggal ini.` |
| Alasan potong | segmen `Dijual` (default) / `Sakit` | |
| Catatan `(opsional)` | teks | |

**Seksi `2. Pilih Ternak`** — pengantar: `Hanya ternak yang ada di kandang dan belum masuk batch potong lain.`

- Kolom cari `Cari eartag…`.
- Chip kandang (menggulir): `Semua`, `Kandang 1`, `Kandang 2`, `Kandang 3`.
- Baris kontrol: `Pilih semua yang tampil` / `Kosongkan pilihan` · `Menampilkan 9 dari 114`.
- Daftar centang: eartag 16/20 Bold + `Jantan · Garut · Kandang 1 · A1`; kanan bobot terakhir 15/20 SemiBold.
- Tanpa hasil: `Tidak ada ternak tersedia dengan saringan ini.`

**Bilah bawah**: kiri penghitung dua baris (`6 ekor` 16/20 Bold / `dipilih` 12/16) + tombol utama `Jadwalkan Potong`.

Validasi: minimal satu ternak → `Pilih minimal satu ternak untuk dijadwalkan potong.` (13/18 SemiBold merah di bawah judul seksi 2). Berhasil → AFMS-403 dengan banner `Batch potong POTONG-2026-11-0004 dijadwalkan untuk 6 ekor.`

---

## AFMS-403 · Detail Batch Potong

- Artboard: `Detail-Batch-Potong` (sedang dipotong · interaktif), `Detail-Batch-Potong-Penuh`, `Detail-Batch-Potong-Terjadwal`, `Detail-Batch-Potong-Selesai`, `Detail-Batch-Potong-Bobot` (sheet AFMS-404), `Detail-Batch-Potong-Bobot-Salah`, `Detail-Batch-Potong-Selesaikan` (sheet).
- App bar dua baris: `Batch Potong` + kode. Tombol ⋮ (`Tindakan lain: batalkan batch`) **hanya saat belum ada ternak yang dipotong**.

### Struktur

1. Banner hijau kontekstual (setelah aksi): `Batch potong … dijadwalkan untuk 6 ekor.` · `DMB-0027 sudah dipotong — karkas 20,9 kg tercatat di Karkas.` · `Batch potong … selesai: 6 ekor dipotong.`
2. **Kartu status** (padding 14, gap 12): `Tanggal potong 13 Nov 2026 · Dijual` + lencana status; lalu **stepper 4 tahap** (grid 4 kolom, rata tengah): lingkaran 28 + label 11/14.

   | Tahap | Sudah lewat | Sedang | Belum |
   |---|---|---|---|
   | `Dijadwalkan` → `Dipotong` → `Karkas Tercatat` → `Selesai` | lingkaran `#047857` berisi `✓` putih; label `#1F2937` | lingkaran `#B84A62` berisi nomor putih; label **Bold** | lingkaran `#F3F4F6` nomor `#6B7280`; label `#6B7280` |

3. Strip 4 kolom: `Jumlah` 6 · `Dipotong` 2 (angka `#99394E`) · `Karkas tercatat` 2 (hijau) · `Total karkas` 43,4 kg.
4. Seksi **Daftar Ternak** + `6 ekor dalam batch`. Petunjuk (selama belum selesai): `Ketuk Isi pada ternak yang sudah dipotong, periksa bobot hidup, lalu isi bobot karkas.`
   - Baris min-tinggi 68: eartag 16/20 Bold + lencana kecil (`Terjadwal` biru / `Dipotong` hijau); keterangan `Kandang 1 · A1 · bobot terakhir 41,2 kg` atau `… · hidup 42,0 kg · karkas 21,6 kg`.
   - Tombol kanan tinggi 44: **`Isi`** (utama `#B84A62`) untuk yang belum; **`Edit`** (outline `#8A92A0`) untuk yang sudah. Tombol hilang setelah batch selesai.
   - Urutan: yang belum diisi di atas.
5. Seksi **Ringkasan Hasil Potong** (kunci–nilai): `Total bobot hidup` · `Total karkas` · `Rata-rata karkas` · `Dibuat oleh` · `Selesai` (`-` bila belum).
6. **Bilah bawah** (muncul bila sudah ada ≥ 1 yang dipotong):
   - Belum selesai: teks `4 ekor belum diisi` (13/18) + tombol utama **`Selesaikan Batch`**.
   - Selesai: tombol outline primary **`Terima ke Cold Storage (6)`** → AFMS-409.

### AFMS-404 · Sheet Input Bobot Potong

Judul `Input Bobot Potong` + subjudul `DMB-0027 · Kandang 1 · A1 · bobot terakhir 41,2 kg`.

| Field | Kontrol | Catatan |
|---|---|---|
| Bobot hidup (kg) | tinggi 60, teks **24/32 Bold**; **terisi otomatis dari bobot terakhir** | keterangan kecil `sebelum potong` |
| **Bobot karkas (kg)** | tinggi 60, 24/32 Bold, border 2 `#B84A62`, placeholder `0,0` | keterangan `setelah potong` |

- Salah: `Bobot hidup dan bobot karkas wajib diisi, lebih dari 0.`
- Bantuan: `Bobot hidup terisi dari bobot terakhir ternak. Koreksi bila hasil timbang sebelum potong berbeda. Karkas langsung tercatat di menu Karkas.`
- Tombol: `Simpan` (outline primary) · **`Simpan & Berikutnya`** (utama, bobot 1,5 → langsung membuka ternak berikutnya yang belum diisi).

### Sheet Selesaikan Batch Potong

- (Bila masih ada yang belum dipotong) banner peringatan: `4 ekor belum dipotong — dilepas dari batch dan tetap tersedia di kandang.`
- `Jasa potong per ekor (opsional)` — `Rp` + angka. Bantuan: `Dicatat ke Biaya (kelompok Pemotongan) = jasa × 2 ekor.`
- `Catatan (opsional)`.
- Tombol `Batal` · **`Selesaikan Batch`** (bobot 1,4).

---

## AFMS-405 · Karkas (daftar)

- Artboard: `Karkas-Layar`, `Karkas` (seluruh isi), `Karkas-Fresh`, `Karkas-Kosong`.
- **Tanpa FAB** — karkas tercatat otomatis dari batch potong.
- Kepala: judul `Karkas`, Filter (`Filter tanggal potong`), kolom cari `Cari eartag…`, chip status: **`Semua`** · `Fresh` · `Tersimpan` · `Diproses` · `Terkirim` · `Reject`.

| Status karkas | Arti | Latar | Teks |
|---|---|---|---|
| Fresh | baru dipotong, belum di cold storage | `#FFFBEB` | `#B45309` |
| Tersimpan | di cold storage | `#ECFDF5` | `#047857` |
| Diproses | sudah diolah jadi produk potong | `#F0F9FF` | `#0369A1` |
| Terkirim | sudah dikirim ke customer | `#F3F4F6` | `#374151` |
| Reject | ditolak / tidak layak | `#FEF2F2` | `#B91C1C` |

1. Strip 3 kolom: `Karkas di stok` 4 ekor · `Bobot di stok` 86,1 kg · `Belum masuk cold storage` 2 (angka `#B45309` bila > 0).
2. Kartu karkas (gap 6) — ketuk → AFMS-406:
   - Baris 1: eartag asal 17/22 Bold + lencana status.
   - Baris 2: `Dipotong 13 Nov 2026 · hidup 43,5 kg`; kanan bobot karkas **18/24 Bold** `21,8 kg`.
   - Baris 3: lokasi 13/18 — `Belum masuk cold storage` (SemiBold `#B45309`) · `Chiller 1 · R1-A` · `Tidak di cold storage` (abu).
3. Kaki: `Menampilkan 7 karkas`.
4. **Kosong**: `Belum ada karkas` / `Karkas tercatat otomatis saat bobot potong diisi di batch pemotongan.`

---

## AFMS-406 · Detail Karkas

- Artboard: `Detail-Karkas` (tersimpan), `Detail-Karkas-Fresh`.
- App bar dua baris: `Detail Karkas` + `KARKAS-2026-11-0009`. Baca-saja.

1. **Kartu utama** (padding 14): overline `KARKAS DARI DMB-0088` (12/16 Bold uppercase `#99394E`) + lencana status; bobot **34/42 Bold** `21,9 kg`; `Dipotong 9 Nov 2026 · bobot hidup 43,5 kg`; lokasi 14/20 SemiBold (`Chiller 1 · R1-A` hijau / `Belum masuk cold storage` `#B45309`).
2. Seksi **Asal Ternak** — kartu rincian; baris pertama dan terakhir adalah **tautan** (nilai `#99394E` SemiBold + chevron kecil):
   - `Eartag` → AFMS-102
   - `Kelamin · ras` Jantan · Garut · `Supplier` UD Berkah Ternak · `Tanggal masuk` 20 Jul 2026 · `Kandang / blok terakhir` Kandang 2 · A2 · `Bobot masuk` 26,8 kg
   - `Batch potong` `POTONG-2026-11-0003` → AFMS-403
3. Seksi **Penyimpanan di Cold Storage**:
   - Tersimpan: baris min-tinggi 68 — `Karkas Domba` + `Chiller 1 · R1-A · diterima 9 Nov 2026`; kanan `21,9 kg` 16/20 Bold + chevron → AFMS-412.
   - Fresh: kartu kosong `Belum diterima ke cold storage` / `Karkas segar diterima lewat Terima Karkas di menu Cold Storage.`
4. Catatan: `Label karkas dicetak lewat web.`
