# 05 · Kandang — Data Kandang, Blok, Mutasi, Serah Terima Shift

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`21-kandang-mutasi`](../screens/21-kandang-mutasi.md) · [`22-serah-terima`](../screens/22-serah-terima.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-201** Kandang · **AFMS-202** Detail Kandang · **AFMS-203** Detail Blok + Sheet QR · **AFMS-204** Mutasi · **AFMS-205** Buat Mutasi (3 langkah) · **AFMS-206** Detail Mutasi · **AFMS-207** Serah Terima Shift · **AFMS-208** Buat Serah Terima · **AFMS-209** Detail Serah Terima.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama dan `04-ternak-kesehatan-keluar.md` §Komponen.

Struktur data dasar: **Farm → Kandang → Blok → Ternak**. Kode blok = `K{nomor kandang}-{nama blok}` (mis. `K2-A1`). Blok berawalan `K` di dalam kandang (K1, K2) adalah **blok karantina**.

---

## AFMS-201 · Kandang (judul layar: `Kandang`)

- Artboard: `Data-Kandang-Layar`, `Data-Kandang` (seluruh isi), `Data-Kandang-Kosong` (chip Blok kosong).
- Peran: farm-manager, abk, super-admin. Bottom nav tampil. Tanpa FAB (master kandang dikelola di web).
- Kepala: judul `Kandang`; chip tampilan: **`Semua kandang`** | `Blok kosong (2)`.

### Tampilan `Semua kandang`

1. **Grid ringkasan 2 × 2** (kartu min-tinggi 96, angka 22/30 Bold):

   | Kartu | Nilai | Keterangan |
   |---|---|---|
   | `Kandang & kapasitas` | `3 kandang` | `10 blok · 234 ekor` |
   | `Populasi` | `120 ekor` | `ternak aktif di kandang` |
   | `Utilisasi` | `51,3%` (hijau `#047857`) | `batas peringatan 95%` |
   | `Blok kosong` (bisa diketuk, chevron kecil) | `2` + `dari 10 blok` | `siap menampung 58 ekor` → beralih ke chip Blok kosong |

2. **Kartu kandang** (margin atas 12, padding 14) — ketuk → AFMS-202:
   - Baris 1: nama `Kandang 1` 17/22 Bold + chevron. Baris 2: kode `K1` 13/18 `#6B7280`.
   - Baris 3 (margin atas 10): populasi **26/32 Bold** + `/ 60 ekor` (14/20 `#4B5563`); kanan persentase 15/20 Bold berwarna.
   - Progress bar tinggi 8 berwarna sama dengan persentase.
   - Tiga kotak mini (grid 3, gap 8, latar `#F8F9FB`, radius 10, padding `6 2`, rata tengah; label 11/14, nilai 14/20 SemiBold): `Blok terisi` 4 / 4 · `Rata-rata bobot` 31,8 kg · `Sakit` 2 (merah bila > 0).

   | Kandang | Populasi / kapasitas | % | Blok terisi | Rata-rata bobot | Sakit |
   |---|---|---|---|---|---|
   | Kandang 1 (K1) | 49 / 60 | 81,7% | 4 / 4 | 31,8 kg | 2 |
   | Kandang 2 (K2) | 46 / 90 | 51,1% | 2 / 3 | 35,2 kg | 1 |
   | Kandang 3 (K3) | 25 / 84 | 29,8% | 2 / 3 | 29,4 kg | 1 |

3. Catatan kaki: `Populasi dihitung otomatis dari ternak aktif, tidak diketik manual.`

**Warna utilisasi** (bar dan angka): di desain semua contoh berwarna hijau `#047857` (di bawah ambang). Terapkan konsisten dengan nada petak blok: ≥ 95% → peringatan `#B45309`; 100% → bahaya `#B91C1C`.

### Tampilan `Blok kosong`

- Pengantar: `2 dari 10 blok kosong, siap menampung 58 ekor.`
- Per kandang: judul seksi + keterangan kanan (`1 blok · 30 ekor` / `0 blok kosong`), lalu grid 3 kolom petak blok (min-tinggi 84, radius 12, border `#E5E7EB`): nama `A3` 15/20 Bold, kode `K2-A3` 11/14, isi `0 / 30` 13/18. Ketuk → AFMS-203.
- Kandang tanpa blok kosong: `Tidak ada blok kosong di kandang ini.`

---

## AFMS-202 · Detail Kandang

- Artboard: `Detail-Kandang` (Kandang 2), `Detail-Kandang-K1` (blok penuh dan karantina).
- App bar dua baris: judul nama kandang 20/26 SemiBold + subjudul `K2 · Alfatihah Farm` 12/16 `#6B7280`.

1. **Grid 2 × 2** (angka 26/32 Bold):
   - `Populasi` → `46` / `dari kapasitas 90 ekor`
   - `Utilisasi` → `51,1%` (hijau) + progress bar 8
   - `Rata-rata bobot` → `35,2` + `kg` / `total 1.619,2 kg`
   - `Sakit / dikarantina` → `1 / 0` (angka sakit merah) / `ekor`
2. Seksi **Blok Kandang** + keterangan kanan `3 blok · 0 ekor belum punya blok`.
   - Grid 3 kolom **petak blok** (min-tinggi 124, radius 12, rata tengah, gap dalam 1): nama 15/20 Bold; kode 11/14; isi **18/22 Bold** + `/maks` kecil; total bobot `852 kg` 12/16; opsional `PENUH` (11/14 Bold uppercase merah), `1 sakit` (12/16 SemiBold merah), `Karantina` (11/14 `#4B5563`, untuk blok karantina). Ketuk → AFMS-203.
   - **Nada petak** berdasarkan keterisian:

     | Keadaan | Aturan | Border | Latar |
     |---|---|---|---|
     | Kosong | isi = 0 | `#D1D5DB` | `#F9FAFB` |
     | Terisi | 0 < isi/maks < 95% | `#6EE7B7` | `#ECFDF5` |
     | Hampir penuh | isi/maks ≥ 95% | `#FCD34D` | `#FFFBEB` |
     | Penuh | isi ≥ maks | `#FCA5A5` | `#FEF2F2` (angka isi merah) |

   - **Legenda** di bawah grid: kotak 12 radius 3 + label 12/16 `#4B5563`: `Kosong`, `Terisi`, `Hampir penuh`, `Penuh`.
   - Contoh K2: A1 24/30 · 852 kg · 1 sakit; A2 22/30 · 767 kg; A3 0/30. Contoh K1: A1 30/30 **PENUH**; A2 13/20; K1 4/5 (Karantina, 1 sakit); K2 2/5 (Karantina, 1 sakit).
3. Seksi **Lihat Juga** — baris tautan min-tinggi 56: `Ternak di kandang ini` / `46 ekor` → AFMS-101 tersaring · `Mutasi kandang ini` / `Riwayat masuk dan keluar kandang` → AFMS-204 · `Serah terima shift` / `Riwayat serah terima kandang ini` → AFMS-207.
4. Bilah aksi: tombol outline primary **`Serah Terima Shift`** → AFMS-208 dengan kandang terisi.

---

## AFMS-203 · Detail Blok

- Artboard: `Detail-Blok-Layar` (tombol QR interaktif), `Detail-Blok` (seluruh isi), `Detail-Blok-QR` (sheet), `Detail-Blok-Kosong`.
- App bar: judul `Blok A1` + subjudul `Kandang 2 · K2-A1`; kanan tombol ikon berbingkai **Tampilkan QR blok**.

1. Grid 2 kartu: `Populasi saat ini` → `24` + `/ 30` / `terisi / maks · sisa 6` · `Total bobot` → `852,0 kg` / `24 dari 24 ekor ditimbang`.
2. Strip 4 kolom: `Jantan` 14 · `Betina` 10 · `Sakit` 1 (merah) · `Dikarantina` 0.
3. Dua tombol outline primary berdampingan: `Catat Kesehatan` → AFMS-110 · `Serah Terima` → AFMS-208.
4. Seksi **Bobot Blok** (kunci–nilai): `Rata-rata bobot` 35,5 kg · `Bobot tertinggi` 43,2 kg · `Bobot terendah` 27,8 kg · `Penimbangan terbaru` 10 Nov 2026. Catatan: `Update terakhir 12 Nov 2026 09.15 (mutasi, timbang, atau kesehatan).`
5. Seksi **Ternak di Blok** + `24 ekor`: baris min-tinggi 64 — eartag 16/20 Bold + `Jantan · Garut`; kanan bobot 15/20 SemiBold + lencana kecil kondisi (tinggi 20, radius 10, 11/14: `Sehat` hijau / `Sakit` merah). Baris penutup: tombol teks `Lihat semua 24 ternak` (14/20 SemiBold `#99394E`, tinggi 52) → AFMS-101 tersaring blok.
6. Seksi **Kejadian Terakhir**: baris min-tinggi 64 — lingkaran panah 24 (masuk `←` hijau `#ECFDF5`/`#047857`; keluar `→` merah `#FEF2F2`/`#B91C1C`), `DMB-0160 · masuk`, rute `Kandang 2 · A2 → A1`, kanan tanggal + petugas (12/16 `#6B7280`, dua baris).
7. **Blok kosong**: seksi 4–6 diganti keadaan kosong `Belum ada ternak di blok ini` / `Ternak masuk ke blok lewat Mutasi atau Ternak Masuk.`

### Sheet QR Blok

Bottom sheet `QR Blok A1`: gambar QR 208 × 208 (bingkai putih 12, garis luar `#E5E7EB`), kode `K2-A1` 20/26 Bold, lalu `Kandang 2 · Blok A1` dan `Label QR dicetak lewat web.` QR dibangkitkan dari kode blok (mis. pustaka ZXing). Aplikasi hanya menampilkan, tidak mencetak.

---

## AFMS-204 · Mutasi (daftar)

- Artboard: `Mutasi-Layar`, `Mutasi` (seluruh isi), `Mutasi-Tersimpan` (toast), `Mutasi-Kosong`.
- Kepala: judul `Mutasi`, tombol Filter (`Filter tanggal, kandang, dan blok`), chip jenis: **`Semua`** | `Kandang` | `Blok` | `Hewan`.

1. Strip 2 kolom (rata kiri, padding `10 12`, angka 18/24 Bold): `Mutasi bulan ini` → `9` / `kandang 2 · blok 5 · hewan 2` · `Ternak dipindah bulan ini` → `31 ekor`.
2. Kartu mutasi:
   - Baris 1: `12 Nov 2026 · Mutasi Blok` (13/18 `#4B5563`) + jumlah `5 ekor` (15/20 Bold).
   - Baris 2: rute **16/22 SemiBold**: `Kandang 3 · B1 → B2` (panah `#6B7280`).
   - Baris 3: lencana alasan + PIC di kanan (13/18 `#6B7280`).
   - Baris 4 (opsional): efek karantina 13/18 SemiBold hijau `#047857`: `1 ekor mulai dikarantina` / `2 ekor selesai karantina`.
   - Ketuk → AFMS-206.

   | Alasan | Latar | Teks |
   |---|---|---|
   | Pemisahan | `#F3F4F6` | `#374151` |
   | Kapasitas | `#F0F9FF` | `#0369A1` |
   | Karantina · Sakit / Karantina · Melahirkan | `#FFFBEB` | `#B45309` |
   | Lainnya | `#F3F4F6` | `#374151` |

3. Kaki: `Menampilkan 5 dari 9 mutasi bulan ini`.
4. **Kosong**: ikon panah bolak-balik, `Belum ada mutasi`, `Pindahkan ternak antar kandang atau antar blok lewat tombol Buat Mutasi.`
5. **Setelah menyimpan**: toast gelap-hijau di atas FAB — `Mutasi MUTASI-2026-11-0010 disimpan: 3 ekor dipindahkan ke Kandang 2 / A1.`
6. FAB `Buat Mutasi` → AFMS-205.

---

## AFMS-205 · Buat Mutasi (wizard 3 langkah)

- Artboard: `Buat-Mutasi` (L1), `Buat-Mutasi-Ternak` (L2), `Buat-Mutasi-Tujuan` (L3), `Buat-Mutasi-Karantina` (L3 alasan Karantina), `Buat-Mutasi-Ditolak` (L3 ditolak server), `Buat-Mutasi-Hewan` (L1), `Buat-Mutasi-Hewan-Ternak` (L2 ternak karantina), `Buat-Mutasi-Hewan-Tujuan` (L3 keluar karantina).
- State: `langkah` 1–3; `jenis` = `kandang | blok | hewan`.

### Kepala wizard

App bar: langkah 1 memakai tombol **✕ Tutup**; langkah 2–3 memakai **← Langkah sebelumnya**. Judul `Buat Mutasi`. Di bawahnya: `Langkah 2 dari 3 · **Pilih ternak**` (13/18) dan **indikator 3 segmen** tinggi 4 radius 2 gap 6 (terlewati/aktif `#B84A62`, sisanya `#E5E7EB`). Nama langkah: `Asal` → `Pilih ternak` → `Tujuan dan alasan`.

Bilah bawah: tombol utama dengan label `Lanjut: Pilih Ternak` → `Lanjut: Tujuan` → **`Simpan Mutasi`**. Pada langkah 2, di kiri tombol ada penghitung `3 dipilih` (14/20 SemiBold) dan tombol dinonaktifkan (latar `#D1D5DB`) bila belum ada ternak dipilih.

### Langkah 1 · Asal

| Field | Kontrol | Catatan |
|---|---|---|
| Jenis mutasi | 3 opsi radio berdeskripsi (radius 12, radio 20) | `Mutasi Kandang` — `Pindah ke kandang lain` · `Mutasi Blok` — `Pindah dari satu blok ke blok lain` · `Mutasi Hewan` — `Pindahkan ternak tertentu, misalnya keluar dari karantina` |
| Tanggal | tanggal, default `Hari ini · 13 Nov 2026` | |
| Kandang asal | pemilih | hanya Kandang/Blok |
| Blok asal | pemilih, opsi menampilkan isi: `A2 (K2-A2) · 22/30` | **`(opsional)`** hanya untuk Mutasi Kandang; wajib untuk Mutasi Blok |

Untuk **Mutasi Hewan**, field kandang/blok asal diganti banner info: `Kandang dan blok asal mengikuti lokasi ternak yang dipilih di langkah berikutnya.` Mengganti jenis mengosongkan pilihan ternak.

### Langkah 2 · Pilih ternak

- Pengantar: `Dari Kandang 2 · A2 · 22 ekor` (Hewan: `Pilih ternak yang akan dipindah.`).
- (Hanya Hewan) chip saring: **`Dikarantina (6)`** | `Semua ternak`. Catatan bawah: `Ternak yang dipilih harus berada di kandang asal yang sama.`
- Kolom cari `Cari eartag…`.
- Baris kontrol: tombol teks `Pilih semua` / `Kosongkan pilihan` (kiri, `#99394E`) dan penghitung (`Menampilkan 7 dari 22` / `6 ternak`).
- Daftar centang — baris min-tinggi 60: **kotak centang 24** radius 6 (terpilih: latar & border `#B84A62`, centang putih; tidak: border 2 `#8A92A0`); eartag 16/20 Bold + keterangan (`Jantan · 34,2 kg` atau untuk Hewan `Kandang 1 · K1 · 21,4 kg`); lencana kecil kanan (`Sehat` hijau, atau lama karantina `Hari ke-6` kuning). Baris terpilih berlatar `#FDF5F7`.
- Cari tanpa hasil: `Tidak ada eartag yang cocok.`

### Langkah 3 · Tujuan dan alasan

| Field | Kontrol | Catatan |
|---|---|---|
| Kandang tujuan / Blok tujuan | dua pemilih berdampingan; opsi blok menampilkan isi `A1 · 24/30` | keterangan di bawah: `Blok A1 (K2-A1) · sisa 6 ekor` atau `K1 adalah blok karantina · sisa 1 ekor` |
| Alasan mutasi | grid 2 × 2 tombol-chip tinggi 44: `Pemisahan`, `Kapasitas`, `Karantina`, `Lainnya` | |
| Alasan karantina | segmen `Sakit` / `Melahirkan` | **hanya bila alasan = Karantina** |
| Keterangan alasan | teks | **hanya bila alasan = Lainnya** (contoh `Selesai adaptasi`) |
| Catatan `(opsional)` | textarea 68 | |

**Kartu Ringkasan** (di akhir): overline `RINGKASAN` (12/16 Bold uppercase `#99394E`); rute 16/22 SemiBold `Kandang 2 · A2 → Kandang 2 · A1`; `3 ekor · Mutasi Blok · 13 Nov 2026`; baris efek karantina:
- alasan Karantina → `1 ekor akan mulai dikarantina.` (SemiBold `#B45309`)
- Mutasi Hewan keluar dari blok karantina → `3 ekor akan selesai karantina.` (SemiBold `#047857`)

**Penolakan server** (artboard `Buat-Mutasi-Ditolak`): banner bahaya di atas form — **`Mutasi tidak dapat diproses.`** `Blok K1 adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina.`; field Blok tujuan berbingkai merah 2.

Aturan: memindahkan ke blok karantina **wajib** beralasan Karantina; mutasi keluar dari blok karantina menutup episode karantina. Kapasitas blok tujuan divalidasi server. Berhasil → kembali ke AFMS-204 dengan toast.

---

## AFMS-206 · Detail Mutasi

- Artboard: `Detail-Mutasi` (mutasi blok), `Detail-Mutasi-Karantina` (masuk karantina), `Detail-Mutasi-Hewan` (keluar karantina), `Detail-Mutasi-Lama` (status Dikirim).

1. (Hanya mutasi lama) banner peringatan: **`Mutasi lama, status Dikirim.`** `Penerimaan dan penyelesaiannya dilakukan lewat web.`
2. **Kartu rute** (padding 14, gap 10): overline jenis (`MUTASI BLOK`) + lencana status (`Tercatat` hijau; `Dikirim` biru `#F0F9FF`/`#0369A1`); grid tiga kolom `Asal` | panah 24 | `Tujuan` — label 12/16 `#6B7280`, nama kandang 17/22 Bold, `Blok B1 (K3-B1)` 13/18; lalu `5 ekor dipindahkan` 15/20 SemiBold.
3. Kartu rincian: `No. mutasi` `MUTASI-2026-11-0009` · `Tanggal` · `Alasan mutasi` · `PIC` · `Catatan`.
4. Seksi **Karantina** — kartu satu-dua baris:
   - `Mutasi ini tidak mengubah status karantina.` (Regular `#4B5563`)
   - `1 ekor mulai dikarantina` (SemiBold `#B45309`) + daftar eartag `DMB-0117`
   - `2 ekor selesai karantina` (SemiBold `#047857`) + `DMB-0131 · 6 hari, DMB-0134 · 9 hari`
5. Seksi **Daftar Ternak** + jumlah: baris min-tinggi 64 — eartag 16/20 Bold + `Blok saat ini B2 · 28,4 kg`; kanan lencana kondisi + hasil 12/16 `#6B7280` (`Dipindahkan` / `Dalam perjalanan`). Ketuk → AFMS-102.
6. Jejak: `Dicatat oleh Agus · 12 Nov 2026 07.40`.

Layar baca-saja; tidak ada aksi.

---

## AFMS-207 · Serah Terima Shift (daftar)

- Artboard: `Serah-Terima-Layar`, `Serah-Terima` (seluruh isi), `Serah-Terima-Selisih`, `Serah-Terima-Kosong`.
- Kepala: judul `Serah Terima Shift`, tombol Filter (`Filter tanggal, kandang, dan shift`), chip: **`Semua`** | `Hanya yang berselisih`.

1. Strip 2 kolom: `Serah terima hari ini` → `2` · `Ada selisih bulan ini` → `3` (merah bila > 0).
2. Kartu (gap 6):
   - Baris 1: `13 Nov 2026 · Pagi · 14.00` (13/18 `#4B5563`) + **lencana selisih** (teks Bold): `Sesuai` (hijau) atau `−1` / `+1` (merah `#FEF2F2`/`#B91C1C`). Selisih = fisik − sistem.
   - Baris 2: lokasi 16/22 SemiBold (`Kandang 1` atau `Kandang 3 · B1`) + kanan `Sistem 49 · Fisik **48**` (13/18).
   - Baris 3: dua pil kecil (tinggi 22, radius 11, 12/16 SemiBold) `Pakan Cukup` / `Air Cukup` + kanan `Slamet → Agus`.
   - Ketuk → AFMS-209.

   | Status pakan/air | Latar | Teks |
   |---|---|---|
   | Cukup | `#ECFDF5` | `#047857` |
   | Kurang | `#FFFBEB` | `#B45309` |
   | Habis | `#FEF2F2` | `#B91C1C` |

3. Kaki: `Menampilkan 5 serah terima terbaru` / `Menampilkan 2 dari 3 serah terima berselisih bulan ini`.
4. **Kosong**: `Belum ada serah terima` / `Catat hitung fisik di akhir shift lewat tombol Buat Serah Terima.` Saring selisih tanpa hasil: `Tidak ada selisih` / `Semua hitung fisik sesuai dengan sistem.`
5. FAB `Buat Serah Terima` → AFMS-208.

---

## AFMS-208 · Buat Serah Terima

- Artboard: `Buat-Serah-Terima` (layar pertama), `Buat-Serah-Terima-Terisi`, `Buat-Serah-Terima-Salah`.
- App bar ✕ + `Serah Terima Shift`. Pengantar: `Hitung ternak secara fisik di kandang, lalu isi hasilnya.`

| Seksi | Field | Kontrol | Wajib | Catatan |
|---|---|---|:-:|---|
| **Shift** | Tanggal | tanggal, default `Hari ini` | ✓ | |
| | Jam serah terima | pemilih waktu (ikon jam), mis. `14.00` | ✓ | |
| | Shift asal / Shift berikutnya | dua pemilih: `Pagi` (06.00–14.00), `Siang` (14.00–22.00), `Malam` (22.00–06.00) | ✓ | |
| | Petugas menyerahkan | **terkunci** = pengguna yang masuk | – | |
| | Petugas menerima | pemilih (`Pilih petugas`) | ✓ | |
| **Hitung Fisik** | Kandang | pemilih (`Pilih kandang`) | ✓ | `Kandang wajib dipilih.` |
| | Blok | pemilih, default `Seluruh kandang` | – | bantuan: `Pilih blok bila hitung fisik hanya untuk satu blok.` |
| | **Jumlah fisik (ekor)** | di dalam kartu sorot (`#FDF5F7`, border `#EBC3CC`, radius 14, padding `12 14`): field tinggi 60, teks **28/36 Bold**, angka | ✓ | `Jumlah fisik wajib diisi.` |
| | Sakit / Karantina / Mati | tiga field angka sejajar, default `0` | – | |
| | Status pakan | 3 tombol-chip tinggi 44: `Cukup` (default) / `Kurang` / `Habis` | ✓ | |
| | Status air | sama | ✓ | |
| **Catatan** | Masalah `(opsional)` | textarea 88, placeholder `Misalnya ternak lepas, pagar rusak, ternak lemas` | – | |
| | Tindakan lanjutan `(opsional)` | textarea 68, placeholder `Apa yang harus dikerjakan shift berikutnya` | – | |
| | Catatan `(opsional)` | textarea 68 | – | |

> **Aturan penting (hitung buta)**: jumlah menurut sistem **tidak boleh ditampilkan** di form ini. Bantuan di bawah field: `Hitung langsung di kandang. Jumlah menurut sistem baru ditampilkan setelah disimpan agar hitungan tidak terpengaruh.` Jangan memuat atau menampilkan angka sistem sebelum simpan.

Tombol `Simpan Serah Terima` → AFMS-209 dengan banner hasil.

---

## AFMS-209 · Detail Serah Terima

- Artboard: `Detail-Serah-Terima` (sesuai), `Detail-Serah-Terima-Baru` (baru disimpan · sesuai), `Detail-Serah-Terima-Selisih` (baru disimpan · ada selisih).
- App bar dua baris: `Detail Serah Terima` + nomor `SERAH-TERIMA-2026-11-0023`.

1. (Hanya setelah baru disimpan) **banner hasil**:
   - Sesuai (hijau `#ECFDF5`/`#A7F3D0`, teks `#065F46`): `Serah terima SERAH-TERIMA-2026-11-0023 tersimpan. Hitung fisik sesuai dengan sistem.`
   - Selisih (kuning): `Serah terima SERAH-TERIMA-2026-11-0024 tersimpan dengan selisih −1 ekor terhadap sistem. Selisih dicatat untuk ditindaklanjuti.`
2. **Tiga kartu angka** (grid 3, gap 8, min-tinggi 92, angka 26/32 Bold): `Jumlah sistem` 49 / `ekor saat disimpan` · `Jumlah fisik` 48 / `ekor` · `Selisih` — kartu berwarna:
   - sesuai: border `#A7F3D0`, latar `#ECFDF5`, angka `0` hijau, `sesuai`
   - selisih: border `#FECACA`, latar `#FEF2F2`, angka `−1` merah, `fisik lebih sedikit` (atau `fisik lebih banyak`)
3. (Bila selisih) banner peringatan: **`Selisih SELISIH-2026-11-0003`** `tercatat untuk ditindaklanjuti.`
4. Kartu rincian: `Tanggal` · `Jam serah terima` · `Shift asal` `Pagi (06.00–14.00)` · `Shift berikutnya` `Siang (14.00–22.00)` · `Kandang` · `Blok` · `Petugas menyerahkan` · `Petugas menerima`.
5. Seksi **Kondisi Kandang**: strip 3 kolom `Sakit` · `Karantina` · `Mati`; lalu dua pil (tinggi 28, radius 14, titik + 13/18 SemiBold): `Pakan Kurang`, `Air Cukup`.
6. Seksi **Catatan**: tiga blok bertumpuk (label 12/16 `#6B7280`, isi 15/20): `Masalah`, `Tindakan lanjutan`, `Catatan` (kosong ditulis `-`).
7. Jejak: `Waktu input 13 Nov 2026 14.05`.

Baca-saja. Selisih memicu notifikasi "Variance Serah Terima Shift" untuk pemilik izin `variance.view`.
