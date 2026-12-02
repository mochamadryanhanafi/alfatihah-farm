# 08 · Cold Storage & Produk Daging

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`27-cold-storage`](../screens/27-cold-storage.md) · [`28-produk-daging`](../screens/28-produk-daging.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-407** Cold Storage · **AFMS-408** Detail Cold Storage · **AFMS-409** Terima ke Cold Storage · **AFMS-410** Penerimaan Manual · **AFMS-411** Produk Daging Potong · **AFMS-412** Detail Produk (+ sheet Pindah/Tempatkan & Penyesuaian Stok) · **AFMS-413** Proses Produk.

Pola bersama: `03-ternak-data-timbang.md` §Pola bersama. Alur hulu: `07-pemotongan-karkas.md`.

## Alur & peran

Batch potong **Selesai** → karkas *Fresh* muncul di kartu "menunggu diterima" (407) → `Terima` (409) → menjadi **stok produk** di lokasi rak → `Pindah Lokasi` / `Penyesuaian Stok` / `Proses` (413, memecah karkas menjadi produk turunan) → dijual (lihat modul Penjualan).

| Peran (`peran`) | Hak |
|---|---|
| `cold-storage` (Tim Cold Storage), `super-admin` | kelola penuh: Terima, Penerimaan Manual, Pindah, Penyesuaian, Proses |
| `farm-manager` | **lihat saja**: tombol `Terima`, FAB `Penerimaan Manual`, tautan `Penyesuaian Stok`, dan bilah aksi bawah **disembunyikan** |

| Status stok | Latar | Teks |
|---|---|---|
| Tersedia | `#ECFDF5` | `#047857` |
| Dipesan | `#F0F9FF` | `#0369A1` |
| Hampir Kedaluwarsa (≤ 7 hari) | `#FFFBEB` | `#B45309` |
| Kedaluwarsa | `#FEF2F2` | `#B91C1C` |
| Habis | `#F3F4F6` | `#374151` |

Nomor stok ditampilkan `No. 00021` (ID 5 digit berawalan nol).

---

## AFMS-407 · Cold Storage

- Artboard: `Cold-Storage-Layar`, `Cold-Storage` (Tim Cold Storage, seluruh isi), `Cold-Storage-Diterima` (sesudah menerima karkas), `Cold-Storage-Manajer` (lihat saja).
- Props: `peran` = `cold-storage|farm-manager|super-admin`; `keadaan` = `normal|diterima`.
- Kepala: judul `Cold Storage`; chip tipe: **`Semua`** · `Cold Storage` · `Chiller` · `Freezer`. Bottom nav tampil.

Susunan atas → bawah:

1. **Toast** (hanya `diterima`, hijau tua `#047857` teks putih): `2 karkas (43,4 kg) diterima ke Chiller 1 · R2-B.`
2. **Grid 2×2** kartu angka (nilai 22/30 Bold):
   | Label | Nilai contoh | Keterangan |
   |---|---|---|
   | `Kapasitas total` | `1.500 kg` | |
   | `Stok saat ini` | `312,4 kg` (warna `#99394E`) | `Utilisasi 20,8%` |
   | `Produk berstok` | `14` | `stok produk` |
   | `Hampir kedaluwarsa` | `2` (warna `#B45309`) | `≤ 7 hari · sudah kedaluwarsa 0` |
   Sesudah penerimaan: `355,8 kg` / `23,7%` / `16` / `4`.
3. **Kartu info biru** `Karkas segar menunggu diterima`: `POTONG-2026-11-0004` / `2 karkas · potong 13 Nov 2026` + tombol `Terima` (h44, primer) → AFMS-409. Tombol disembunyikan untuk `farm-manager`. Kartu hilang bila tidak ada karkas menunggu.
4. **Banner peringatan** (kuning): `1 stok produk belum punya lokasi rak dan perlu ditempatkan.`
5. **Kartu gudang** (ketuk → AFMS-408), satu per gudang:
   - Nama 17/22 Bold + chevron; baris 2 `CHL-1 · Chiller · 4 lokasi`.
   - Stok 26/32 Bold `148,6` + `/ 500 kg`; kanan persen hijau `29,7%`; progress bar tinggi 8 hijau.
   - 3 kotak mini: `Stok produk` 7 · `Hampir kedaluwarsa` 2 (kotak menjadi `#FFFBEB`/teks `#B45309` bila > 0) · `Kedaluwarsa` 0.
   - Contoh kedua: `Freezer 1` — `FRZ-1 · Freezer · 8 lokasi`, `163,8 / 1.000 kg`, `16,4%`, 7 · 0 · 0.
6. Kosong (saringan): `Tidak ada gudang dengan tipe ini.`
7. FAB melebar `Penerimaan Manual` → AFMS-410 (disembunyikan untuk `farm-manager`).

---

## AFMS-408 · Detail Cold Storage

- Artboard: `Detail-Cold-Storage-Layar`, `Detail-Cold-Storage` (Chiller 1, seluruh isi), `Detail-Cold-Storage-Kosong` (saringan tanpa hasil).
- App bar dua baris: `Chiller 1` / `CHL-1 · Chiller`. Chip: **`Semua lokasi`** · `Lokasi terisi` · `Lokasi kosong`.

1. Strip 4 kolom (nilai 15/22 Bold): `Kapasitas` 500 kg · `Stok` 148,6 kg (`#99394E`) · `Utilisasi` 29,7% (hijau) · `Stok produk` 7.
2. **Zona** sebagai header seksi (`Rak 1`, `Rak 2`) dengan catatan kanan `2 lokasi · 108,6 kg`.
3. **Kartu lokasi** (padding 12×14):
   - Kode `R1-A` 16/22 Bold + kanan `**65,2** / 125 kg`; progress bar tinggi 6 `#B84A62`.
   - Baris stok (min 44, garis pemisah atas) → ketuk → AFMS-412: nama produk 14/20 SemiBold; bawahnya `No. 00021 · kedaluwarsa besok, 14 Nov` (12/16; hampir kedaluwarsa = SemiBold `#B45309`, selain itu `#6B7280`); kanan berat 14/20 Bold.
   - **Lokasi kosong**: garis putus-putus `#D1D5DB`, latar `#F9FAFB`, teks `Kosong`.
4. Tanpa hasil: `Tidak ada lokasi yang cocok.`

Data contoh: R1-A → Karkas Domba 21,9 kg & 20,8 kg, Jeroan 22,5 kg · R1-B → Kepala Domba 13,0, Kaki Domba 12,4, Jeroan 18,0 · R2-A → Daging Domba Potong 40,0 kg (kedaluwarsa 7 Feb 2027) · R2-B kosong.

---

## AFMS-409 · Terima ke Cold Storage

- Artboard: `Terima-Karkas`, `Terima-Karkas-Terisi`, `Terima-Karkas-Salah`.
- App bar ✕; judul `Terima ke Cold Storage`; subjudul `POTONG-2026-11-0004 · potong 13 Nov 2026`.

**Seksi `1. Penerimaan`**

| Field | Kontrol | Bantuan / catatan |
|---|---|---|
| Produk | pemilih, default `Karkas Domba` | `Masa simpan 5 hari sejak tanggal potong. Kedaluwarsa otomatis 18 Nov 2026.` |
| Lokasi penyimpanan `(opsional)` | pemilih, default `Belum ditempatkan` | kosong: `Boleh dikosongkan dan ditempatkan nanti. Stok tanpa lokasi tampil sebagai peringatan di Cold Storage.` · terisi `Chiller 1 · R2-B`: `R2-B kosong · kapasitas 125 kg.` |
| Tanggal terima | tanggal, default `Hari ini · 13 Nov 2026` | |
| Pencatatan stok | segmen `Per karkas` (default) / `Digabung` | `Tiap karkas dicatat sebagai satu stok produk sendiri.` / `Semua karkas terpilih dicatat sebagai satu stok produk.` |
| Catatan `(opsional)` | teks | |

**Seksi `2. Pilih Karkas`** — pengantar: `Hanya karkas segar yang belum diterima. Satu karkas hanya dapat diterima satu kali.`

- Baris kontrol: `Pilih semua` / `Kosongkan pilihan` · `2 karkas belum diterima`.
- Baris centang (semua terpilih secara default): eartag + `KARKAS-2026-11-0015 · Fresh`; kanan berat `21,6 kg`.

**Bilah bawah**: penghitung `2 karkas` / `43,4 kg` + tombol utama `Terima ke Cold Storage`.

Validasi: minimal satu karkas → `Pilih minimal satu karkas untuk diterima.` Berhasil → kembali ke AFMS-407 keadaan `diterima` (toast).

---

## AFMS-410 · Penerimaan Manual

- Artboard: `Penerimaan-Manual`, `Penerimaan-Manual-Terisi`, `Penerimaan-Manual-Salah`.
- App bar ✕ `Penerimaan Manual`.
- Banner info: `Untuk produk di luar alur batch potong, misalnya kepala, kaki, atau daging. Karkas hasil potong diterima lewat tombol Terima di Cold Storage.`

| Field | Kontrol | Validasi / bantuan |
|---|---|---|
| Produk | pemilih, placeholder `Pilih produk` | wajib → `Produk wajib dipilih.` |
| Jumlah | desimal, sufiks = satuan produk (mis. `set`) | wajib → `Jumlah wajib diisi.` |
| Berat | desimal, sufiks `kg` | wajib → `Berat wajib diisi.` |
| | | bantuan (di bawah Jumlah+Berat, 2 kolom): `Jumlah mengikuti satuan produk: pcs, set, pack, atau ekor karkas.` |
| Tanggal terima | tanggal | |
| Kedaluwarsa `(opsional)` | tanggal, placeholder `Otomatis` | `Kosongkan kedaluwarsa untuk mengikuti masa simpan produk.` · sesudah produk dipilih: `Kosongkan kedaluwarsa untuk otomatis: 13 Des 2026 (masa simpan 30 hari).` |
| Lokasi penyimpanan `(opsional)` | pemilih, default `Belum ditempatkan` | contoh `Freezer 1 · F1-C` |
| HPP per kg `(opsional)` | rupiah (awalan `Rp`) | |
| Catatan `(opsional)` | teks | |

Tombol bawah: `Simpan Penerimaan`. Contoh terisi: Kaki Domba · 6 set · 9,6 kg.

---

## AFMS-411 · Produk Daging Potong (daftar stok produk)

- Artboard: `Produk-Daging`, `Produk-Daging-Layar`, `Produk-Daging-Hampir`, `Produk-Daging-Kosong`.
- Props: `kondisi` = `ada|hampir|kedaluwarsa|habis|semua`; `peran`; `keadaan` = `normal|kosong`.
- Kepala (putih): kembali + judul `Produk Daging Potong`; kolom cari h44 `Cari produk atau nomor stok…`; chip kondisi (menggulir): **`Ada stok`** · `Hampir kedaluwarsa` · `Kedaluwarsa` · `Habis` · `Semua`. Bottom nav tampil (aktif: Modul).

Susunan (padding `12 16 120`, gap 12):

1. **Strip 3 kolom** mengikuti saringan (nilai 16/22 Bold): `Stok produk` · `Jumlah total` · `Total berat` (`#99394E`, sufiks kg). Contoh: ada `15 / 67 / 321,4` · hampir `2 / 2 / 42,7` · kedaluwarsa `0 / 0 / 0` · habis `1 / 0 / 0` · semua `16 / 67 / 321,4`.
2. **Kartu `Umur stok`** (hanya kondisi `ada`/`semua`): 4 kolom — label 11/14, berat 14/20 Bold, jumlah stok 11/14:
   `0–7 hari` 157,6 kg / 8 stok · `8–30 hari` 115,8 kg / 5 stok · `31–90 hari` 48,0 kg / 2 stok (**berat `#B45309`**) · `> 90 hari` 0 kg / 0 stok.
3. **`Urutan pengambilan`** — kontrol segmen 3 (wadah `#EEF0F3` r12 pad 3; butir h38 r10; aktif = putih, teks `#99394E` 600, bayangan tipis): **`FEFO`** (default) · `FIFO` · `Terbaru`. Keterangan 12/16 di bawahnya:
   - FEFO: `First Expired First Out: keluarkan yang kedaluwarsanya paling dekat lebih dulu.` → urut kedaluwarsa ↑, lalu tanggal terima ↑, lalu ID ↑.
   - FIFO: `First In First Out: keluarkan yang diterima paling lama lebih dulu.` → tanggal terima ↑, ID ↑.
   - Terbaru: `Stok yang paling baru dicatat tampil di atas.` → ID ↓.
4. **Kartu stok** (gap 8; padding 12×14; ketuk → AFMS-412):
   - Baris 1: nama produk 16/22 Bold + lencana status.
   - Baris 2 (13/18): `No. 00021 · Chiller 1 · R1-A`; bila tanpa lokasi → `Belum ditempatkan` SemiBold `#B45309`.
   - Baris 3: berat 18/24 Bold + `kg · jumlah 6 pcs` (13/18); kanan `umur 4 hari` (12/16 `#6B7280`).
   - Baris 4 (13/18): `Kedaluwarsa 14 Nov 2026 · 1 hari lagi` — hampir = SemiBold `#B45309`; kedaluwarsa = SemiBold `#B91C1C`; habis: `Stok habis · kedaluwarsa 30 Okt 2026`.
5. Kaki: `Menampilkan 9 dari 15 stok produk`.
6. **Kosong** (judul 16/22 SemiBold + isi 14/20, tengah):
   | Kondisi | Judul | Isi |
   |---|---|---|
   | belum ada data | `Belum ada stok produk` | `Stok muncul setelah karkas diterima ke cold storage atau lewat Penerimaan Manual.` |
   | chip Kedaluwarsa, tanpa kata cari | `Tidak ada stok kedaluwarsa` | `Semua stok produk masih dalam masa simpan.` |
   | lainnya | `Tidak ada stok yang cocok` | `Ubah kata pencarian atau pilih kondisi stok lain.` |
7. FAB melebar `Penerimaan Manual` → AFMS-410 (disembunyikan untuk `farm-manager`).

Pencarian mencocokkan nama produk dan nomor stok (`No. 00021` maupun `21`).

Data contoh (produk · lokasi · jumlah · berat · status): Karkas Domba · Chiller 1 R1-A · 1 · 21,9 · Hampir Kedaluwarsa | Karkas Domba · R1-A · 1 · 20,8 · Hampir | Jeroan · R1-A · 1 · 22,5 · Tersedia | Jeroan · R1-B · 1 · 18,0 | Kepala Domba · R1-B · 6 pcs · 13,0 | Kaki Domba · R1-B · 6 set · 12,4 | Kulit · *(tanpa lokasi)* · 6 pcs · 9,0 | Daging Domba Potong · Freezer 1 F1-A · 1 · 48,0 | Daging Domba Potong · Chiller 1 R2-A · 1 · 40,0 · **Dipesan** | Karkas Domba · R1-A · 0 · 0 · **Habis**.

---

## AFMS-412 · Detail Produk

- Artboard: `Detail-Produk`, `Detail-Produk-Penuh`, `Detail-Produk-Pindah`, `Detail-Produk-Manajer`, `Detail-Produk-Sesuaikan`, `Detail-Produk-Tanpa-Lokasi`, `Detail-Produk-Sesuaikan-Salah`, `Detail-Produk-Tempatkan-Salah`.
- Props: `keadaan` (`tersimpan|tanpa-lokasi`), `peran`, `lapisan` (`none|pindah|pindah-salah|sesuaikan|sesuaikan-salah`).
- App bar dua baris: `Detail Produk` (20/26) / nomor `No. 00021` (12/16 `#6B7280`).

Susunan (padding `12 16 46`, gap 12):

1. **Kartu utama** (padding 14): nama produk 17/24 Bold + lencana status · berat **34/42 Bold** + `kg` (16/22 Medium `#4B5563`) · `Jumlah 1 · stok awal 21,9 kg` (13/18) · lokasi 14/20 SemiBold: `Chiller 1 · R1-A` (**hijau `#047857`**) atau `Belum ditempatkan` (`#B45309`).
2. **Banner info** (biru): `Urutan FEFO untuk Karkas Domba: **#1**. Stok ini harus dikeluarkan lebih dulu.`
3. **Strip 3 kolom** (label 11/14 · nilai 14/22 Bold · sub 11/14):
   | Kolom | Nilai | Sub |
   |---|---|---|
   | `Kedaluwarsa` | `14 Nov 2026` (warna `#B45309` bila hampir) | `1 hari lagi` |
   | `Umur stok` | `4 hari` | `diterima 9 Nov` |
   | `Nilai stok` | `Rp 1.971.000` | `HPP Rp 90.000 / kg` (atau `Rp 0` / `HPP belum diisi`) |
4. Seksi **`RINCIAN`** — kartu kunci-nilai (baris min 48): `Jenis produk` `PRD-KRK · Karkas` · `Gudang` `Chiller 1` · `Lokasi rak` `R1-A` · `Tanggal produksi` · `Tanggal terima` · `Batch potong` `POTONG-2026-11-0003` (warna `#99394E`, tautan → AFMS-403) · `Catatan` (`—` bila kosong). Varian tanpa lokasi: `PRD-KLT · By-product`, `Gudang —`, `Lokasi rak Belum ditempatkan` (`#B45309`), `Batch potong —`.
5. Seksi **`SUMBER KARKAS`**: baris (min 68) `DMB-0088 · KARKAS-2026-11-0009` / `Potong 9 Nov 2026 · UD Berkah Ternak` + berat `21,9 kg` + chevron → AFMS-406. Bila tak ada: kartu teks `Stok ini tidak terkait karkas (penerimaan manual).`
6. Seksi **`KARTU STOK`** + tautan kanan `Penyesuaian Stok` (teks `#99394E` 14/20 SemiBold, area sentuh 44; hanya pengelola) → sheet B. Baris mutasi: jenis 15/20 SemiBold (`Penerimaan`) · waktu `9 Nov 2026 · 14.20` · keterangan `Ke R1-A · oleh Joko Susilo`; kanan `+21,9 kg` (15/20 Bold hijau; keluar = merah) + `saldo 21,9 kg` (12/16).
7. Seksi **`PENGIRIMAN`**: kosong → `Belum ada pengiriman dari stok ini.`
8. **Bilah aksi bawah** (hanya pengelola; dua tombol sama lebar h48): garis-tepi `Pindah Lokasi` (atau **`Tempatkan`** bila belum berlokasi) → sheet A · primer `Proses` → AFMS-413.

### Sheet A · Pindah Lokasi / Tempatkan Stok

- Judul `Pindah Lokasi` atau `Tempatkan Stok`; subjudul `Lokasi sekarang: R1-A · Chiller 1` (atau `belum ada`); tombol ✕.
- `Lokasi tujuan` — daftar radio dalam satu bingkai r12 (baris min 52): kode 15/20 SemiBold + nama gudang 12/16; kanan isi (`43,4 / 125 kg` atau `kosong`). Terpilih: latar `#FDF5F7`, radio 22 `#B84A62`. Contoh: R1-B, R2-A, R2-B (Chiller 1), F1-C (Freezer 1). Lokasi saat ini tidak ditampilkan.
- `Catatan (opsional)`.
- Tombol: `Batal` (1) · `Simpan` (1,5, primer).
- Validasi: `Lokasi tujuan wajib dipilih.` (bingkai menjadi 2px `#B91C1C`).

### Sheet B · Penyesuaian Stok

- Judul `Penyesuaian Stok`; subjudul `Stok sekarang: jumlah 1 · 21,9 kg`.
- Segmen 2 tombol h48: **`Kurangi stok (−)`** (default) · `Tambah stok (+)` (terpilih: garis 2px `#B84A62`, latar `#FDF5F7`, teks `#99394E`).
- 2 kolom: `Selisih jumlah` · `Selisih berat (kg)` (desimal, placeholder `0`, teks SemiBold).
- Pratinjau langsung: `Stok menjadi **jumlah 1 · 21,4 kg**.`
- `Tanggal` (default `Hari ini · 13 Nov 2026`).
- `Catatan / alasan` (wajib), placeholder `mis. susut, rusak, salah timbang`.
- Catatan kaki: `Penyesuaian dicatat di kartu stok dan audit trail.`
- Tombol: `Batal` · `Simpan Penyesuaian`.

| Validasi | Pesan |
|---|---|
| kedua selisih kosong / 0 | `Isi selisih jumlah atau berat yang disesuaikan.` |
| hasil < 0 (dicek langsung saat mengetik) | `Penyesuaian membuat stok menjadi negatif.` |
| alasan kosong | `Catatan / alasan penyesuaian wajib diisi.` |

---

## AFMS-413 · Proses Produk

- Artboard: `Proses-Produk`, `Proses-Produk-Lebih`, `Proses-Produk-Terisi`.
- Props: `keadaan` = `awal|terisi|lebih` (lebih = total hasil melebihi bahan).
- App bar ✕; judul `Proses Produk`; subjudul `No. 00021 · Karkas Domba`. Isi padding 16, gap 16.

**Seksi `1. Bahan`**

- Kartu kunci-nilai: `Stok tersedia` `jumlah 1 · 21,9 kg` · `Lokasi rak` `R1-A · Chiller 1`.
- 2 kolom: `Tanggal proses` (tanggal, `13 Nov 2026`) · `Berat diproses` (desimal, sufiks `kg`, **default = seluruh stok** `21,9`).
- Bantuan: `Maksimal 21,9 kg. Bila seluruh stok diproses, stok sumber menjadi habis.`
- `Catatan (opsional)`.

**Seksi `2. Hasil`** — pengantar: `Setiap baris menjadi stok produk baru yang tetap terhubung ke karkas dan batch potong sumbernya.`

- Kartu baris hasil (berulang; minimal 1): judul `Hasil 1` + ikon hapus merah (hanya bila baris > 1) · `Produk` (pemilih; placeholder `Pilih produk`; baris pertama default `Daging Domba Potong`) · `Jumlah` (default `1`) · `Berat (kg)` (placeholder `0,0`, SemiBold) · `Lokasi rak` (pemilih; default `Sama dengan sumber (R1-A)`).
- Tombol garis-tepi `+ Tambah Produk Hasil`.
- **Kartu ringkasan** (aria-live): `Total hasil` + nilai 18/24 Bold `15,2 kg`; baris keterangan:
  - belum terisi: `Susut dan rendemen dihitung setelah berat hasil diisi.`
  - normal: `Susut 6,7 kg · rendemen 69,4%` (susut = bahan − total; rendemen = total ÷ bahan × 100, 1 desimal).
  - berlebih (kartu menjadi garis 2px `#B91C1C`, latar `#FEF2F2`, teks merah SemiBold): `Total hasil melebihi berat bahan (21,9 kg). Kurangi berat hasil.`
- Catatan: `Setelah disimpan, karkas sumber ditandai sudah diproses.`

Tombol bawah: `Simpan Proses`.

| Validasi | Pesan |
|---|---|
| berat diproses > stok (langsung) | `Berat diproses melebihi stok.` |
| berat diproses ≤ 0 (saat simpan) | `Berat yang diproses harus lebih dari 0 kg.` |
| tidak ada hasil berbobot (saat simpan) | `Isi minimal satu produk hasil beserta beratnya.` |
| total hasil > bahan | kartu ringkasan merah (lihat atas); simpan ditolak |

Berhasil → kembali ke AFMS-412; stok sumber berkurang/habis, stok hasil baru muncul di AFMS-411.
