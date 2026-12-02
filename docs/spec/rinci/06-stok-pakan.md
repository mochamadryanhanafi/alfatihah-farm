# 06 · Stok & Persediaan, Pembelian, Pemberian Pakan

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`23-stok`](../screens/23-stok.md) · [`24-pemberian-pakan`](../screens/24-pemberian-pakan.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-301** Stok & Persediaan · **AFMS-302** Kartu Stok · **AFMS-303** Pembelian Persediaan · **AFMS-304** Daftar Pembelian · **AFMS-305** Item Baru / Ubah Item · **AFMS-306** Penyesuaian Stok · **AFMS-307** Catat Pemakaian · **AFMS-308** Pemberian Pakan · **AFMS-309** Catat Pemberian Pakan · **AFMS-310** Detail Pemberian Pakan.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama.

## Aturan rupiah untuk ABK (berlaku di seluruh modul ini)

Peran `abk` **tidak pernah melihat nilai rupiah**: kartu "Nilai pemakaian", baris "Nilai stok tersisa", harga beli, nilai per transaksi, dan total rupiah disembunyikan. ABK juga tidak mendapat tombol Pembelian, menu Daftar Pembelian, dan menu Item Baru.

## Aturan akuntansi yang tercermin di copy

- **Pembelian** menambah stok dan otomatis memposting Pengeluaran (biaya). Tidak perlu dicatat lagi di Biaya.
- **Pemakaian / pemberian pakan** mengurangi stok; nilainya (jumlah × harga beli rata-rata) *bukan* pengeluaran kas baru.
- **Penyesuaian** mengoreksi stok tanpa dicatat sebagai pengeluaran.
- Mendaftarkan item tidak menambah stok.

---

## AFMS-301 · Stok & Persediaan

- Artboard: `Stok-Persediaan-Layar`, `Stok-Persediaan` (Farm Manager), `Stok-Persediaan-ABK`, `Stok-Persediaan-Rendah` (saring di bawah minimum), `Stok-Persediaan-Menu` (sheet).
- Bottom nav tampil. State: `periode`, `kategori`, `q`, `rendah` (toggle), `lapisan` = `none | menu`.

### Struktur

1. Kepala: judul `Stok & Persediaan`, tombol ⋮ `Tindakan lain`; kolom cari `Cari nama item…`; chip periode (`Hari Ini`, `Minggu Ini`, `Bulan Ini`, `Tahun Ini`, `Pilih Tanggal`).
2. **Kartu ringkasan** (grid 2 kolom; **1 kolom untuk ABK**):
   - `Pakan terpakai hari ini` → `93,0 kg` (angka 22/30 Bold **`#99394E`**) / `Rumput 54 · Konsentrat 33 · Silase 6`
   - `Nilai pemakaian hari ini` → `Rp 250.900` / `bukan pengeluaran kas baru` — *bukan ABK*
   - Bulan ini: `1.284,0 kg` / `Rumput 731 · Konsentrat 452 · lainnya 101`; `Rp 3.527.600`.
3. Kartu dua baris:
   - `Nilai stok tersisa` → `Rp 4.412.000` — *bukan ABK*
   - **`Item di bawah minimum`** → `2` (Bold `#B45309`) + chevron — baris **toggle**: ketuk menyaring daftar ke item non-Aman; saat aktif latar baris `#FFFBEB`.
4. Chip kategori (menggulir, tepi-ke-tepi): `Semua`, `Pakan`, `Obat`, `Vitamin`, `Suplemen / Mineral`, `Lainnya`.
5. **Kartu item** (gap 6) — ketuk → AFMS-302:
   - Baris 1: nama 16/22 SemiBold + kategori 12/16 `#6B7280` di bawahnya; kanan lencana status.
   - Baris 2: sisa **24/30 Bold** + satuan (14/20 Medium `#4B5563`); kanan `min 100 kg` (13/18 `#6B7280`). Angka sisa merah bila `Habis`.
   - Baris 3: `Hari ini: masuk +0 · terpakai −33` (mengikuti periode: `Bulan ini: masuk +500 · terpakai −452`).

   | Status stok | Aturan | Latar | Teks |
   |---|---|---|---|
   | Aman | sisa ≥ minimum | `#ECFDF5` | `#047857` |
   | Menipis | 0 < sisa < minimum | `#FFFBEB` | `#B45309` |
   | Habis | sisa = 0 | `#FEF2F2` | `#B91C1C` |

   Data contoh: Konsentrat 420 kg (min 100) · Rumput Odot 180 kg (100) · Silase Jagung 640 kg (150) · Ampas Tahu 35 kg (50, Menipis) · Obat Cacing 12 botol (5) · Povidone Iodine 0 botol (2, Habis) · Vitamin B-Kompleks 180 ml (100) · Mineral Blok 6 pcs (4).

6. Catatan kaki: `Sisa stok adalah posisi saat ini. Masuk dan terpakai mengikuti periode yang dipilih.`
7. **Kosong**: ikon kotak, `Tidak ada item yang cocok`, `Ubah kata cari, kategori, atau saringan stok minimum.`
8. FAB `Pembelian` → AFMS-303 — *bukan ABK*.

### Sheet Tindakan Lain

Baris min-tinggi 60 (judul 15/20 Medium + keterangan 13/18 `#6B7280` + chevron):

| Menu | Keterangan | Tujuan | ABK |
|---|---|---|:-:|
| `Daftar Pembelian` | `Riwayat pembelian dan status bayar` | AFMS-304 | – |
| `Penyesuaian` | `Samakan stok sistem dengan hitungan fisik` | AFMS-306 (pilih item dulu) | ✓ |
| `Item Baru` | `Daftarkan jenis barang baru` | AFMS-305 | – |

---

## AFMS-302 · Kartu Stok

- Artboard: `Kartu-Stok` (Per Hari), `Kartu-Stok-Transaksi`, `Kartu-Stok-Obat` (item bukan pakan · ada Catat Pemakaian), `Kartu-Stok-ABK`.
- App bar dua baris: nama item 20/26 SemiBold + `Kartu stok · Pakan · PKN-001`. Di bawahnya **tab** (garis bawah 3, teks 15/20): `Per Hari` | `Transaksi`.

1. **Grid kartu**: `Sisa stok` → `420 kg` + lencana status kecil (tinggi 22) · `Stok minimum` → `100 kg` / `1 karung = 50 kg` · `Harga beli rata-rata` → `Rp 6.000 / kg` · `Nilai stok tersisa` → `Rp 2.520.000` (dua terakhir *bukan ABK*; angka 18/26 Bold).
2. Chip periode: `Hari Ini`, **`Minggu Ini`**, `Bulan Ini`, `Pilih Tanggal`.
3. **Tab Per Hari** — tabel dalam kartu, 5 kolom rata kanan (kolom pertama rata kiri), rasio lebar `1.3 : 1 : 1 : 1 : 1.1`:
   - Kepala (latar `#F8F9FB`, 11/14 SemiBold `#4B5563`): `Tanggal` · `Awal` · `Masuk` · `Terpakai` · `Sisa`.
   - Baris min-tinggi 48, 14/20 tabular: tanggal & awal `#4B5563`; **Masuk** hijau Bold `#047857` bila > 0 (abu bila 0); Sisa Bold.
   - Contoh: `13 Nov · 453 · 0 · 33 · 420`; `11 Nov · 17 · 500 · 32 · 485`.
   - Catatan: `Angka dalam kg. Baris teratas adalah hari terbaru.`
4. **Tab Transaksi** — kartu per transaksi (padding `12 6 12 14`):
   - Pil jenis (tinggi 22): `Pembelian` (`#ECFDF5`/`#047857`) · `Pemakaian` (`#F3F4F6`/`#374151`) · `Penyesuaian` (`#FFFBEB`/`#B45309`); kanan jumlah 16/22 Bold (`+500 kg` hijau; `−12 kg` netral).
   - Keterangan 13/18 `#4B5563`: `Kandang 2 · Pagi · PAKAN-2026-11-0034 · Agus` / `10 karung · CV Pakan Sejahtera · Nota 0457` / `Stok 87,5 → 85 · karung sobek · Dian Prasetyo`.
   - Baris bawah: tanggal + nilai rupiah di kanan (*bukan ABK*).
   - Tombol ikon tempat sampah 44 (merah) `Hapus transaksi` → konfirmasi dengan alasan (lihat pola hapus di AFMS-310).
5. Bilah aksi: `Penyesuaian` (outline primary) → AFMS-306 · **`Catat Pemakaian`** (utama) → AFMS-307 — **hanya untuk item non-pakan** (pakan dicatat lewat Pemberian Pakan).

---

## AFMS-303 · Pembelian Persediaan

- Artboard: `Pembelian` (layar pertama · total dihitung langsung), `Pembelian-Terisi`, `Pembelian-Salah`.
- App bar ✕ + `Pembelian Persediaan`. Peran: farm-manager, super-admin (dan finance lewat web).

Banner info: `Pembelian menambah stok dan otomatis tercatat sebagai Pengeluaran. Tidak perlu dicatat lagi di Biaya.`

| Field | Kontrol | Wajib | Catatan |
|---|---|:-:|---|
| Item | pemilih (`Pilih item`), mis. `Konsentrat (kg)` | ✓ | `Item wajib dipilih.` |
| Jumlah | desimal, teks **18/24 Bold** | ✓ | `Jumlah wajib diisi.` |
| Satuan input | pemilih lebar 132: `kg` ↔ `karung` (satuan dasar ↔ kemasan item) | – | bantuan: `Bisa diisi dalam karung (1 karung = 50 kg).` → setelah pilih karung: `1 karung = 50 kg · masuk stok 500 kg` |
| Harga satuan `(per kg)` | `Rp` + angka SemiBold; terisi otomatis dari harga terakhir item | ✓ | `Harga satuan wajib diisi.` Selalu per **satuan dasar** |
| **Total harga** | kartu sorot (`#FDF5F7`, border `#EBC3CC`): label, nilai **26/32 Bold** `Rp 3.000.000`, rumus 12/16 `500 kg × Rp 6.000` (kosong: `Jumlah × harga satuan`) | – | dihitung langsung saat mengetik |
| Tanggal kirim | tanggal, default `Hari ini` | ✓ | |
| No. nota `(opsional)` | teks | – | |
| Supplier | pemilih; default supplier bawaan item | – | |
| Kandang tujuan | pemilih, default `Gudang / umum` | – | |
| Status bayar | segmen `Belum Dibayar` (default) / `Sudah Dibayar` | ✓ | `Sudah Dibayar` memunculkan field **Tanggal bayar** |
| PIC | pemilih, default pengguna | ✓ | |
| Keterangan `(opsional)` | teks | – | |

Tombol `Simpan Pembelian` → AFMS-304 dengan toast: `Pembelian Konsentrat 500 kg dicatat. Pengeluaran BIAYA-2026-11-0021 (Rp 3.000.000) diposting otomatis.`

---

## AFMS-304 · Daftar Pembelian

- Artboard: `Daftar-Pembelian-Layar`, `Daftar-Pembelian`, `Daftar-Pembelian-Konfirmasi`, `Daftar-Pembelian-Tersimpan`, `Daftar-Pembelian-Kosong`.
- Kepala: judul `Daftar Pembelian`, Filter (`Filter item, supplier, dan kandang`), chip periode (`Minggu Ini`, **`Bulan Ini`**, `Tahun Ini`, `Pilih Tanggal`).

1. Grid 2 × 2 (angka 19/28 Bold): `Nilai pembelian` `Rp 3.940.000` / `5 nota pembelian` · `Supplier aktif` `4` / `pada periode ini` · `Belum dibayar` `Rp 3.320.000` (warna `#B45309`; hijau bila 0) · `Sudah dibayar` `Rp 620.000` (hijau).
2. Chip status: **`Semua`** | `Belum Dibayar` | `Sudah Dibayar`.
3. Kartu pembelian (bukan tombol; aksi di dalamnya):
   - Baris 1: tanggal + lencana `Belum Dibayar` (peringatan) / `Sudah Dibayar` (sukses).
   - Baris 2: item 16/22 SemiBold + total 16/22 Bold.
   - Baris 3: `500 kg · 10 karung · Rp 6.000 / kg`.
   - Baris 4: `CV Pakan Sejahtera · Nota 0457 · Dian Prasetyo` (13/18 `#6B7280`).
   - Baris aksi: tombol outline primary tinggi 44 **`Tandai dibayar`** (bila belum) atau teks hijau `Dibayar 9 Nov 2026`; kanan tombol ikon hapus merah (`Hapus pembelian Konsentrat`).
4. **Dialog** `Tandai sudah dibayar?` / `Konsentrat 11 Nov 2026, Rp 3.000.000. Tanggal bayar dicatat hari ini.` / `Batal` · `Tandai Dibayar` → toast `Pembelian Konsentrat ditandai sudah dibayar.`
5. **Kosong**: ikon troli, `Belum ada pembelian pada periode ini`, `Catat barang yang masuk lewat tombol Pembelian.`
6. FAB `Pembelian` → AFMS-303.

---

## AFMS-305 · Item Baru / Ubah Item

- Artboard: `Item-Baru`, `Item-Baru-Terisi`, `Item-Baru-Salah`, `Item-Ubah`.
- Judul `Item Baru` / `Ubah Item`; tombol `Simpan Item` / `Simpan Perubahan`.
- (Hanya mode baru) banner info: `Mendaftarkan item tidak menambah stok. Stok bertambah lewat Pembelian.`

| Field | Kontrol | Wajib | Catatan |
|---|---|:-:|---|
| Nama item | teks | ✓ | `Nama item wajib diisi.` |
| Kategori | pemilih | ✓ | bantuan: `Kategori baru dibuat di web (Master Data).` |
| Satuan | teks, default `kg` | ✓ | tiga field sejajar (grid 3) |
| Kemasan | teks, placeholder `karung` | – | |
| Isi kemasan | desimal, placeholder `50` | bersyarat | **wajib bila Kemasan diisi** → `Isi per kemasan wajib diisi bila satuan kemasan diisi.` |
| *(bantuan)* | | | `Kemasan opsional, misalnya 1 karung = 50 kg.` → setelah terisi: `1 karung = 50 kg. Jumlah bisa diisi dalam karung.` |
| Supplier bawaan `(opsional)` | pemilih (`Tanpa supplier`) | – | |
| Stok minimum | desimal SemiBold, default `0` | – | |
| Harga terakhir | baru: `Rp` + angka · **ubah: terkunci** (`Rp 6.000`) dengan bantuan `Harga terakhir mengikuti pembelian terbaru.` | – | |
| Status | segmen `Aktif` (default) / `Nonaktif` | ✓ | |
| Kode internal | terkunci: `Dibuat otomatis` (baru) / `PKN-001` (ubah) | – | |

---

## AFMS-306 · Penyesuaian Stok (bottom sheet)

- Artboard: `Penyesuaian-Stok` (awal · selisih dihitung langsung), `Penyesuaian-Stok-Terisi`, `Penyesuaian-Stok-Sama`, `Penyesuaian-Stok-Salah`.
- Bottom sheet di atas Kartu Stok. Judul `Penyesuaian Stok`.

| Field | Kontrol | Catatan |
|---|---|---|
| Item | terkunci (`Konsentrat`) | separuh lebar |
| Tanggal | tanggal, default `Hari ini` | separuh lebar |
| Stok sistem | terkunci, tinggi 56, **18/24 Bold** `420 kg` | grid 3 kolom |
| **Stok fisik** | desimal, tinggi 56, 18/24 Bold | wajib → `Stok fisik wajib diisi.` |
| Selisih | hasil hitung langsung, tinggi 56 | `−2,5 kg` merah (`#FEF2F2`/border `#FECACA`) · `+… kg` hijau (`#ECFDF5`/`#A7F3D0`) · `-` atau `0 kg` netral (`#F3F4F6`) |
| Alasan penyesuaian | textarea 68, placeholder `Misalnya hasil hitung fisik gudang, pakan rusak atau berjamur` | **wajib** → `Alasan penyesuaian wajib diisi.` |

- Catatan: `Sistem menyimpan stok sebelum, stok sesudah, selisih, alasan, petugas, dan tanggal. Penyesuaian tidak dicatat sebagai pengeluaran.`
- Tombol `Simpan Penyesuaian`.
- **Ditolak bila fisik = sistem**: banner bahaya `Stok fisik Konsentrat sama dengan stok sistem (420 kg); tidak ada yang dikoreksi.` + field Stok fisik berbingkai merah.

---

## AFMS-307 · Catat Pemakaian (bottom sheet, item non-pakan)

- Artboard: `Catat-Pemakaian`, `Catat-Pemakaian-Terisi`, `Catat-Pemakaian-Lebih`, `Catat-Pemakaian-Salah`.
- Judul `Catat Pemakaian` + subjudul nama item (`Vitamin B-Kompleks`).

| Field | Kontrol | Wajib | Pesan |
|---|---|:-:|---|
| Jumlah dipakai (ml) | desimal, tinggi 56, **20/26 Bold**; label memuat satuan item | ✓ | bantuan `Stok tersedia: 180 ml` · kosong: `Jumlah dipakai wajib diisi.` · melebihi: `Stok Vitamin B-Kompleks tidak cukup: tersedia 180 ml.` |
| Tanggal | tanggal (tinggi 56) | ✓ | |
| Kandang | pemilih (`Pilih kandang`) | ✓ | `Pilih kandang untuk alokasi pemakaian.` |
| Petugas | pemilih | ✓ | |
| Keterangan `(opsional)` | teks, placeholder `Misalnya pengobatan cacing blok A1` | – | |

Catatan: `Untuk obat, vitamin, dan persediaan lain. Pemakaian pakan dicatat lewat Pemberian Pakan.` Tombol `Simpan Pemakaian`.

---

## AFMS-308 · Pemberian Pakan (daftar)

- Artboard: `Pemberian-Pakan-Layar`, `Pemberian-Pakan` (Farm Manager), `Pemberian-Pakan-ABK`, `Pemberian-Pakan-Kosong`.
- Kepala: judul `Pemberian Pakan`, Filter (`Filter kandang, waktu, dan jenis pakan`), chip periode (**`Hari Ini`**, `Minggu Ini`, `Bulan Ini`, `Pilih Tanggal`).

1. **Kartu total** (padding 14): `Pakan terpakai hari ini` → **26/32 Bold `#99394E`** `93,0 kg`; di bawah garis pemisah, rincian per jenis (13/18 `#4B5563`, nama kiri – jumlah kanan): Rumput Odot 54 kg · Konsentrat 33 kg · Silase Jagung 6 kg. Kosong: `Belum ada pemberian pakan pada periode ini.`
2. **Kartu nilai** (*bukan ABK*): `Nilai pemakaian hari ini` → `Rp 250.200` / `Jumlah terpakai × harga beli rata-rata; bukan pengeluaran kas baru.`
3. Daftar **dikelompokkan per tanggal** (judul seksi `Hari ini · 13 Nov 2026`, `12 Nov 2026`). Kartu (gap 6):
   - Baris 1: pil waktu (tinggi 24, `#F9E5EA`/`#99394E`: `Pagi` / `Siang` / `Sore` / `Malam`) + kandang 16/22 SemiBold; kanan total 15/20 Bold `36 kg`.
   - Baris 2: `Konsentrat 14 kg · Rumput Odot 22 kg`.
   - Baris 3: petugas (+ keterangan): `Slamet` / `Agus · Pakan sore`.
   - Ketuk → AFMS-310.
4. **Kosong**: ikon ember pakan, `Belum ada pemberian pakan pada periode ini`, `Catat pakan yang diberikan lewat tombol Catat Pemberian.`
5. FAB `Catat Pemberian` → AFMS-309.

---

## AFMS-309 · Catat Pemberian Pakan

- Artboard: `Catat-Pemberian-Pakan` (layar pertama), `Catat-Pemberian-Pakan-Terisi`, `Catat-Pemberian-Pakan-Lebih`, `Catat-Pemberian-Pakan-Kosong`.
- App bar ✕ + `Catat Pemberian Pakan`.

| Field | Kontrol | Catatan |
|---|---|---|
| Waktu pemberian | 4 tombol segmen sama lebar tinggi 48: `Pagi`, `Siang`, `Sore`, `Malam` | default mengikuti jam saat ini |
| Tanggal | tanggal, default `Hari ini` | |
| Petugas | **terkunci** = pengguna | |
| Kandang | pemilih | default kandang penempatan ABK |
| Blok `(opsional)` | pemilih, default `Tanpa blok` | |

**Seksi Jumlah Pakan** — pengantar: `Kosongkan pakan yang tidak diberikan. Stok berkurang saat disimpan.`

Satu **kartu per jenis pakan** (semua item kategori Pakan yang aktif), padding `12 14`, gap 10:
- Kiri: nama 16/20 SemiBold + info stok 12/16 `#6B7280` (`Stok 420 kg · 1 karung = 50 kg` atau `Stok 180 kg`).
- Tengah: input angka lebar 84 tinggi 48, teks **18/24 Bold** rata kanan, placeholder `0`.
- Kanan (lebar 76): tombol satuan `kg ⌄` ↔ `karung` **hanya bila item punya kemasan**; selain itu teks `kg`.
- Melebihi stok: kartu & input berbingkai merah 2 + pesan `Stok Ampas Tahu tidak cukup: tersedia 35 kg.`

| Field | Catatan |
|---|---|
| Tujuan | teks, default `Pakan harian` |
| Keterangan `(opsional)` | teks |

**Bilah bawah**: baris ringkas 13/18 `#4B5563` lalu tombol `Simpan Pemberian Pakan`:
- `Belum ada pakan yang diisi` · `3 jenis pakan · 37,5 kg` · `Ada jumlah yang melebihi stok.`

Validasi: minimal satu jenis pakan terisi → `Isi jumlah minimal satu jenis pakan.` (13/18 SemiBold merah di bawah judul seksi). Berhasil → AFMS-310 dengan banner.

---

## AFMS-310 · Detail Pemberian Pakan

- Artboard: `Detail-Pemberian-Pakan` (Farm Manager), `Detail-Pemberian-Pakan-Baru`, `Detail-Pemberian-Pakan-ABK`, `Detail-Pemberian-Pakan-Hapus` (alasan wajib).
- App bar dua baris: `Detail Pemberian Pakan` + `PAKAN-2026-11-0037`.

1. (Baru disimpan) banner hijau: `Pemberian pakan PAKAN-2026-11-0037 dicatat: 3 jenis pakan, nilai Rp 96.250.` (ABK: tanpa `, nilai …`).
2. Kartu kepala: pil waktu `Sore` + `Kandang 2` 18/24 Bold; `13 Nov 2026 · tanpa blok · petugas Agus`.
3. Kartu rincian: `Tujuan` Pakan harian · `Keterangan` -.
4. Seksi **Rincian Pakan** + `3 jenis pakan`: baris min-tinggi 64 — nama 15/20 SemiBold + harga `Rp 6.000 / kg` (*bukan ABK*); kanan jumlah 16/20 Bold + nilai `Rp 72.000` (*bukan ABK*); tombol ikon hapus merah 44. Baris **Total** (latar `#F8F9FB`, min-tinggi 52): `37,5 kg · Rp 96.250` (ABK: `37,5 kg`).
5. Catatan (*bukan ABK*): `Nilai pemakaian = jumlah × harga beli rata-rata; tidak dicatat sebagai biaya baru karena biaya sudah diakui saat pembelian.`
6. Bilah aksi: tombol outline primary `Catat Pemberian Lagi` → AFMS-309.

### Sheet Hapus catatan (pola hapus beralasan)

Bottom sheet `Hapus catatan`: `Hapus Silase Jagung dari pemberian pakan ini? Stok akan dikembalikan.`; field **Alasan menghapus** (textarea 68, **wajib** → `Alasan wajib diisi.`); tombol `Batal` (outline) · `Hapus` (bahaya). Pola ini dipakai ulang untuk hapus transaksi di Kartu Stok dan hapus pembelian.
