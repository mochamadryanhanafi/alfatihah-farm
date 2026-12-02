# 15 · Desain Pelengkap — yang tidak digambar di prototipe

> **Status: desain tambahan, BUKAN hasil prototipe.** Dokumen ini mengisi hal yang muncul di menu/tombol/alur tetapi tidak punya artboard. Seluruhnya disusun **hanya dari komponen, token, dan pola yang sudah ada** (`../DESIGN.md`, `03-ternak-data-timbang.md` §Pola bersama, `01-umum-auth.md` §Pola bersama) — tidak ada warna, ukuran, atau komponen baru.
> **Semua teks antarmuka di dokumen ini adalah teks baru** (ditulis mengikuti gaya kalimat prototipe), kecuali yang ditandai *(prototipe)*. Teks boleh direvisi tim produk; simpan di `strings.xml` seperti teks lain.
> Kedudukan: berlaku **hanya** untuk hal yang memang tidak ada di `../prototype-src/`. Bila suatu saat prototipe menggambarnya, prototipe yang menang dan bagian terkait di sini dihapus. Tiap butir berkode `P-NN` — sebutkan kodenya di commit/PR (mis. `feat(gaji): P-09 setujui & bayar`).

| Kode | Isi | Melengkapi |
|---|---|---|
| P-01 | Keadaan baku: memuat, galat muat, hasil cari kosong, tab kosong, galat simpan, sukses | semua layar `13-…` dan `14-…` |
| P-02 | Sheet pemilih generik (tunggal & jamak) | semua field pemilih tanpa artboard |
| P-03 | Dialog *Buang perubahan* generik | semua form |
| P-04 | Menu ⋮ Detail Tugas: ubah, batalkan, buka lagi | AFMS-705 |
| P-05 | Form Tugas: mode *Tulis sendiri*, pesan galat, sukses | AFMS-706 |
| P-06 | ABK: penempatan saat tambah, ganti foto, tombol Ubah, sukses | AFMS-702, 703 |
| P-07 | Catat Perpindahan: pesan galat, sukses | AFMS-708 |
| P-08 | Detail Performa: pesan galat isian, tanpa catatan | AFMS-710 |
| P-09 | Detail Gaji: status Draft & Disetujui, Setujui, Bayar, slip | AFMS-712 |
| P-10 | Catat Ternak Keluar: titik masuk, pilih ternak, konfirmasi, sukses | AFMS-114, 115, 116 |
| P-11 | Buat Sales Order: sheet *Karkas* dan *Paket / Lainnya* | AFMS-505 |
| P-12 | Beranda Tim Cold Storage + Aksi Cepat-nya | peran `cold-storage` |

Hal yang **tetap keputusan produk/backend** (bukan soal tampilan, tidak diisi di sini): daftar izin `management` / `cold-storage` / `auditor`, kewajiban foto bukti tugas, siapa boleh membuat tugas, visibilitas nilai kewajiban mitra, URL & izin kartu Kelola di Web, kontrak API. Lihat `../README.md` §Pertanyaan terbuka.

---

## P-01 · Keadaan baku

Dipakai oleh setiap layar yang artboard-nya tidak menggambar keadaan tersebut.

### Memuat (skeleton)

Blok `#EEF0F3` berdenyut, bentuk mengikuti isi nyata agar tata letak tidak melompat. Kepala layar (app bar, tab, chip) tetap tampil nyata.

| Tata letak layar | Skeleton |
|---|---|
| Daftar dengan strip/kartu ringkasan | 1 blok tinggi 64 r14 + 4 kartu (tiga batang: 120 × 18 `#E5E7EB`; 190 × 12 dan 140 × 12 `#EEF0F3`, r6) — sama dengan pola bersama `03` |
| Daftar dengan grid 2 × 2 | 4 blok tinggi 72 r14 (grid gap 8) + 3 kartu |
| Detail dengan kartu angka besar | 1 blok tinggi 96 r14 + 1 blok tinggi 64 + 3 baris tinggi 44 |
| Form mode ubah (memuat data awal) | 5 pasang: batang label 90 × 12 + blok field tinggi 48 r12 |
| Sheet pemilih | 5 baris tinggi 56 r12 |

### Galat muat

- **Layar penuh gagal dimuat** → `StatusScreen` (AFMS-014) menggantikan isi, kepala tetap; tombol `Coba lagi` *(prototipe)* mengulang permintaan.
- **Tarik-untuk-segarkan / halaman berikutnya gagal** saat data lama masih tampil → banner bahaya ringkas di atas isi (r12, padding `10 12`): `Gagal memuat data terbaru.` + tombol teks kanan `Coba lagi`. Data lama tetap tampil.
- **Sheet pemilih gagal** → di dalam sheet: teks 14/20 `#4B5563` rata tengah `Daftar tidak dapat dimuat.` + tombol garis-tepi h44 `Coba lagi`.

### Hasil cari / saringan kosong

Ikon kaca pembesar 48 `#6B7280`, judul 16/22 600, isi 14/20 `#4B5563` maks. 290. Strip ringkasan dan kolom cari **tetap tampil** (berbeda dari kosong-belum-ada-data yang menyembunyikannya).

| Layar | Judul | Isi |
|---|---|---|
| AFMS-701 Data ABK | `Tidak ada ABK yang cocok` | `Ubah kata pencarian.` |
| AFMS-707 Perpindahan ABK | `Tidak ada perpindahan yang cocok` | `Ubah kata pencarian.` |
| AFMS-709 Performa ABK | `Tidak ada ABK yang cocok` | `Ubah kata pencarian.` |
| AFMS-711 Gaji (saringan status) | `Tidak ada gaji yang cocok` | `Ubah status atau periode.` |
| AFMS-605 Mitra | `Tidak ada mitra yang cocok` | `Ubah kata pencarian.` |

### Belum ada data (yang tidak digambar)

Pola *Keadaan kosong* (`../DESIGN.md` §7), ditempatkan di area isi tab/seksi.

| Tempat | Judul | Isi |
|---|---|---|
| AFMS-702 tab Tugas | `Belum ada tugas bulan ini` | `Tugas yang ditugaskan ke ABK ini akan muncul di sini.` |
| AFMS-702 tab Perpindahan (riwayat) | `Belum ada riwayat perpindahan` | `Perpindahan kandang, blok, atau shift akan tercatat di sini.` |
| AFMS-702 tab Gaji | `Belum ada data gaji` | `Gaji dibuat per bulan di website.` |
| AFMS-709 periode tanpa data | `Belum ada data performa` | `Skor dihitung setelah ada tugas pada periode ini.` |
| AFMS-711 periode tanpa gaji | `Belum ada gaji periode ini` | `Pembuatan gaji per bulan dilakukan di website.` |
| AFMS-606 tab Ternak | `Tanpa ternak aktif` *(frasa prototipe)* | `Ternak mitra yang masih di stok akan muncul di sini.` |
| AFMS-606 tab Kontrak | `Belum ada kontrak` | `Kontrak dibuat di website.` |
| AFMS-606 tab Ledger | `Belum ada mutasi` | `Bagi hasil dan pembayaran akan tercatat di sini.` |

### Galat simpan & sukses

- **Galat validasi** tanpa artboard: garis 2 dp `#B91C1C` + pesan 13/18 di bawah field; teks pesan ada di tiap butir P di bawah. Pola kalimat: `{Nama field} wajib diisi.` / `{Nama field} wajib dipilih.` (sama dengan prototipe: `Nama wajib diisi.`, `PIC wajib dipilih.`).
- **Galat server saat simpan**: banner bahaya di atas form (`role=alert`), berisi **pesan dari server**. Bila server tidak memberi pesan: `Data belum tersimpan. Periksa koneksi, lalu coba lagi.` Isian tidak dihapus; tombol aktif kembali.
- **Sukses**: toast sukses terang (`#ECFDF5` / `#A7F3D0` / `#047857`, 14/20 600, ikon centang 20), tampil ±4 detik di layar tujuan, `liveRegion` polite. Teks per aksi ada di tiap butir.

---

## P-02 · Sheet pemilih generik (`AfmsPickerSheet`)

Satu komponen untuk semua field pemilih yang tidak punya artboard. Kerangka sheet baku (pegangan 36 × 4, judul 18/24 600 + ✕ 44, padding `8 16 12` + inset), tinggi maks. 85 % layar, isi menggulir.

Susunan:

1. **Kolom cari** h44 (hanya bila butir > 8 atau data dari server): ikon cari kiri, ✕ saat terisi, debounce 300 ms.
2. **Daftar pilihan** dalam satu bingkai r14 garis `#E5E7EB`, baris min 56, padding `8 14`, pemisah `#EEF0F3`: judul 15/20 600 + keterangan 13/18 `#4B5563` (opsional) + indikator di kanan.
   - **Tunggal**: radio 22 (kosong cincin 2 `#8A92A0`; terpilih cincin 7 `#B84A62`); baris terpilih berlatar `#FDF5F7`. **Ketuk = pilih dan sheet langsung tertutup** (tanpa tombol konfirmasi).
   - **Jamak**: centang 24 r6; bilah bawah sheet berisi tombol primer h48 `Pilih {n}` — nonaktif bertulisan `Pilih dahulu` saat belum ada yang dicentang (meniru `Pilih ternak dahulu` *(prototipe)*).
   - Butir yang tidak boleh dipilih: alpha 0,5, tidak dapat diketuk, sufiks keterangan (mis. ` · sudah dipilih` *(prototipe)*).
3. **Kosong**: `Tidak ada pilihan yang cocok` / `Ubah kata pencarian.` — tanpa data sama sekali: `Belum ada data` / `Data dasar dikelola di website.`

| Pemakaian | Judul sheet | Placeholder cari | Judul baris · keterangan | Mode |
|---|---|---|---|---|
| ABK (708), PIC (706) | `Pilih ABK` / `Pilih PIC` | `Cari nama ABK…` | nama · `{jabatan} · {kandang} · Shift {shift}` | tunggal; hanya ABK aktif |
| Petugas tambahan (706) | `Tambah Petugas` | `Cari nama ABK…` | sama; PIC terpilih tidak ditampilkan | jamak |
| Jobdesk (706) | `Pilih Jobdesk` | `Cari jobdesk…` | nama jobdesk · kategori | tunggal |
| Jabatan (703) | `Pilih Jabatan` | — | nama jabatan | tunggal |
| Kandang | `Pilih Kandang` | — | nama kandang · `{n} blok` | tunggal |
| Blok | `Pilih Blok` | — | nama blok · kode blok | tunggal; nonaktif sampai kandang dipilih (field blok menampilkan `Pilih kandang dahulu`) |
| Ternak (115) | `Pilih Ternak` | `Cari eartag…` *(prototipe)* | eartag · `{jenis} · {kandang}` + bobot terakhir di kanan | tunggal; chip kandang `Semua` · `Kandang 1..n` di bawah kolom cari |
| Customer (505, 514, 517) | `Pilih Customer` | `Cari nama customer…` | nama · `{jenis} · {kota}` | tunggal |
| Supplier (303) | `Pilih Supplier` | `Cari nama supplier…` | nama | tunggal |
| Produk / item stok | `Pilih Produk` / `Pilih Item` | `Cari nama produk…` | nama · stok | tunggal |
| Mitra (602) | `Pilih Mitra` | `Cari nama mitra…` | nama · skema | tunggal |

Field pemilih yang sudah punya artboard sheet sendiri (kategori biaya, hewan hidup, produk cold storage, jasa, farm, bahasa) **tetap memakai artboard-nya**.

---

## P-03 · Dialog *Buang perubahan* generik

Untuk semua form yang ditutup (✕ atau kembali sistem) saat ada isian belum disimpan. Dialog baku (margin 24, r20, padding 20, dua tombol h48 sama lebar):

- Judul `Buang perubahan?` *(prototipe)*
- Isi `Isian yang belum disimpan akan hilang.` — bila form mengubah data bernomor/bernama, pakai pola prototipe: `Perubahan pada data {pengenal} belum disimpan dan akan hilang.`
- Tombol `Batal` (garis-tepi) · `Buang` (bahaya) *(prototipe)*

Form yang belum disentuh ditutup langsung tanpa dialog.

---

## P-04 · Detail Tugas — menu ⋮ *Tindakan lain* (AFMS-705)

Tombol ⋮ di app bar (`contentDescription` `Tindakan lain: ubah, batalkan, buka lagi` *(prototipe)*) **hanya dirender bila `can("task.manage")` dan minimal satu tindakan tersedia**.

### Sheet `Tindakan Lain`

Daftar tindakan dalam satu bingkai r14, baris min 56 (ikon garis 24 + judul 15/20 600 + keterangan 13/18 `#4B5563`); tindakan yang tidak tersedia **tidak ditampilkan**.

| Tindakan | Keterangan | Tersedia saat status | Hasil |
|---|---|---|---|
| `Ubah Tugas` | `Ganti jobdesk, PIC, tanggal, atau lokasi` | Belum Dikerjakan · Proses · Terlambat · Ditolak / Perlu Perbaikan | → AFMS-706 mode ubah |
| `Buka Lagi` | `Kembalikan ke Belum Dikerjakan` | Selesai · Diverifikasi · Dibatalkan | dialog konfirmasi |
| `Batalkan Tugas` (judul & ikon `#B91C1C`) | `Tugas tidak dikerjakan dan tidak dihitung` | semua kecuali Diverifikasi · Dibatalkan | sheet alasan |

### Sheet `Batalkan Tugas`

Meniru sheet `Hapus catatan` *(prototipe, `06-stok-pakan.md`)*:

- Isi 14/20 `#4B5563`: `Tugas {nomor} dibatalkan dan tidak lagi dihitung dalam performa.`
- Field `Alasan membatalkan` — textarea h68, **wajib** → `Alasan wajib diisi.` *(prototipe)*
- Tombol `Batal` (garis-tepi) · `Batalkan Tugas` (bahaya).
- Sukses → tetap di Detail Tugas, status **`Dibatalkan`** (nada neutral — sudah ada di tabel status tugas), toast `Tugas dibatalkan.`; riwayat status bertambah `Tugas dibatalkan` (titik abu) + `{tanggal jam} · {nama}`. Bilah aksi bawah hilang.

### Dialog `Buka lagi tugas ini?`

- Isi `Status kembali ke Belum Dikerjakan dan tugas dapat dikerjakan ulang.`
- Tombol `Batal` · `Buka Lagi` (primer).
- Sukses → status `Belum Dikerjakan`, toast `Tugas dibuka lagi.`; riwayat bertambah `Tugas dibuka lagi`.

Ketiganya aksi berdampak (kunci tombol, `Idempotency-Key`, muat ulang). Transisi status tetap diputuskan server; bila ditolak, tampilkan pesan server di banner bahaya dalam sheet/dialog.

---

## P-05 · Form Tugas (AFMS-706)

1. **Mode `Tulis sendiri`** (segmen sumber pekerjaan): field pemilih `Jobdesk` diganti field teks berlabel **`Nama tugas`** \* — h48, placeholder `Misalnya: perbaiki pagar Blok C1`, maks. 80 karakter. Blok lain tidak berubah. Berganti mode mengosongkan nilai jobdesk/nama tugas.
2. **Pesan galat** (saat simpan): `Jobdesk wajib dipilih.` · `Nama tugas wajib diisi.` · `PIC wajib dipilih.` *(prototipe)*.
3. **Sukses**: buat → AFMS-705 tugas baru + toast `Tugas berhasil dibuat.`; ubah → kembali ke AFMS-705 + toast `Perubahan disimpan.`
4. Tombol simpan saat proses: indikator putar + `Menyimpan…`.

---

## P-06 · Data ABK (AFMS-702, 703)

### Tombol Ubah di Detail ABK

Tombol ikon pensil 44 × 44 di kanan app bar Detail ABK (`contentDescription` `Ubah ABK`), **hanya `can("employee.manage")`** → AFMS-703 mode ubah. Dengan tombol ini, kalimat catatan kaki tab Tugas “Perubahan data ABK dilakukan di website.” **tidak ditampilkan** (bertentangan dengan form ubah yang digambar) — perlu persetujuan produk; bila ditolak, hapus tombol dan tampilkan kembali kalimatnya.

### Penempatan pada mode tambah

Seksi `PENEMPATAN` mode **tambah** diganti tiga kontrol (mode ubah tetap kartu terkunci *(prototipe)*):

1. Grid 2 kolom (gap 8): pemilih `Kandang` (`Pilih kandang`) · pemilih `Blok` (`Pilih blok`; nonaktif sampai kandang dipilih) — P-02.
2. `Shift` — kontrol segmen 3 butir `Pagi` · `Siang` · `Malam` (sama dengan AFMS-708); tanpa pilihan bawaan.
3. Bantuan 12/16 `#6B7280` *(prototipe)*: `Penempatan hanya diisi saat tambah. Perubahan berikutnya lewat Perpindahan ABK.`

Penempatan **opsional**: bila ketiganya kosong, ABK tersimpan sebagai `Belum ditempatkan` *(prototipe)*. Bila salah satu diisi, ketiganya wajib → `Lengkapi kandang, blok, dan shift.`

### Sheet `Foto ABK`

Dibuka tombol `Ganti foto`. Daftar tindakan (baris min 56, ikon 24): `Ambil foto` (kamera) · `Pilih dari galeri` (pemilih foto sistem, tanpa izin penyimpanan) · `Hapus foto` (teks `#B91C1C`; hanya bila ada foto). Foto dipotong persegi dan dikompres (sisi panjang ≤ 1280 px) sebelum diunggah lewat HTTPS; tidak disimpan ke galeri publik.

### Sukses & galat

- Tambah → kembali ke AFMS-701 (butir baru di atas) + toast `ABK berhasil ditambahkan.`
- Ubah → kembali ke AFMS-702 + toast `Perubahan disimpan.`
- Tombol saat proses: `Menyimpan…`. Galat server: banner P-01.

---

## P-07 · Catat Perpindahan ABK (AFMS-708)

Pesan galat (saat simpan):

| Keadaan | Tempat | Teks |
|---|---|---|
| ABK belum dipilih | di bawah field ABK | `ABK wajib dipilih.` |
| Alasan kosong | di bawah textarea (di atas bantuan) | `Alasan wajib diisi.` *(prototipe)* |
| Kandang, blok, dan shift tujuan sama persis dengan penempatan saat ini | banner bahaya di atas form | `Tujuan sama dengan penempatan saat ini. Ubah kandang, blok, atau shift.` |

Sebelum ABK dipilih, kartu *Penempatan saat ini (otomatis)* menampilkan `—`. Kandang/blok/shift tujuan terisi awal dengan penempatan saat ini agar pengguna cukup mengubah yang berbeda.

Sukses → kembali ke layar asal (AFMS-707 atau tab Perpindahan AFMS-702) + toast `Perpindahan berhasil dicatat.`; butir baru di atas daftar.

---

## P-08 · Detail Performa ABK (AFMS-710)

- Kartu isian (hanya `performance.manage`), validasi saat `Simpan Catatan`:
  - catatan **dan** nilai tambahan sama-sama kosong → di bawah textarea: `Isi catatan atau nilai tambahan.`
  - nilai bukan bilangan bulat 0–100 → di bawah field nilai: `Nilai harus antara 0 dan 100.`
- Sukses → catatan baru muncul paling atas di seksi `CATATAN MANAJER`, isian dikosongkan, toast `Catatan disimpan.`; skor dimuat ulang dari server.
- Tanpa catatan: di bawah header `CATATAN MANAJER` tampil kartu berisi teks 14/20 `#4B5563` `Belum ada catatan.` (bukan pola kosong beserta ikon — seksi ini kecil).

---

## P-09 · Detail Gaji — status Draft & Disetujui (AFMS-712)

Susunan layar sama dengan artboard status Dibayar; yang berbeda:

| Bagian | Draft | Disetujui | Dibayar *(prototipe)* |
|---|---|---|---|
| Subjudul app bar | `Gaji Oktober 2026 · Draft` | `Gaji Oktober 2026 · Disetujui` | `Gaji Oktober 2026 · Dibayar` |
| Label kartu total | `Total gaji` | `Total gaji` | `Total diterima` |
| Keterangan kartu total | `Belum disetujui · skor performa 86` | `Disetujui 2 Nov 2026 · skor performa 86` | `Dibayar 3 Nov 2026 · transfer · skor performa 86` |
| Seksi persetujuan | kartu berisi `Belum disetujui.` | `Disetujui oleh Pak Dian · 2 Nov 2026` | dua baris |
| Tombol kiri | — (belum ada slip) | — | `Slip PDF` |
| Tombol kanan (`payroll.manage`) | `Setujui` (primer) | `Bayar` (primer) | `Sudah dibayar` (nonaktif) |

Bila hanya satu tombol yang dirender, tombol itu selebar penuh. Tanpa `payroll.manage` dan tanpa slip → baris tombol tidak dirender.

### Dialog `Setujui gaji ini?`

- Isi: `Gaji **{nama}** periode {periode} senilai **{total}** disetujui dan siap dibayar.`
- Tombol `Batal` · `Setujui` (primer). Sukses → status `Disetujui`, toast `Gaji disetujui.`

### Sheet `Catat Pembayaran Gaji`

- Baris ringkas (kartu kunci-nilai): `ABK` {nama} · `Periode` {periode} · `Total` {total} (nilai 15/20 600).
- `Metode` — segmen 2 tombol form (h48 r12; terpilih garis 2 dp `Primary`): `Transfer` (bawaan) · `Tunai`.
- `Tanggal bayar` — pemilih tanggal, bawaan hari ini; tidak boleh sebelum tanggal disetujui → `Tanggal bayar tidak boleh sebelum tanggal disetujui.`
- Catatan 12/16 `#6B7280`: `Slip gaji dibuat otomatis setelah pembayaran dicatat.`
- Tombol `Batal` (garis-tepi, 1) · `Catat Pembayaran` (primer, 1,5). Sukses → status `Dibayar`, toast `Pembayaran gaji dicatat.`; tombol `Slip PDF` muncul.

### Slip

`Slip PDF` → AFMS-015 Penampil Dokumen dengan jenis baru **`slip-gaji`** (rute `penampil_dokumen/slip-gaji/{id}`): judul app bar `Slip Gaji`, subjudul `{nama} · {periode}`; perilaku perbesar/unduh/galat sama dengan jenis lain. Berkas PDF dibuat server.

Setujui dan Bayar = aksi berdampak (kunci tombol, `Idempotency-Key`, muat ulang). Tidak ada pembatalan persetujuan/pembayaran di HP (dilakukan di website).

---

## P-10 · Catat Ternak Keluar (AFMS-114, 115, 116)

### Titik masuk

**FAB `Catat Ternak Keluar`** di AFMS-114 (posisi & ukuran FAB baku), **hanya `can("exit.manage")`** → AFMS-115. Bottom nav AFMS-114 tetap.

Akibatnya dua kalimat *(prototipe)* di AFMS-114 perlu disesuaikan — **perlu persetujuan produk**:

| Tempat | Teks prototipe | Usulan |
|---|---|---|
| keterangan kepala | `Tercatat otomatis dari penjualan, kematian, dan pemotongan.` | `Penjualan, kematian, dan pemotongan tercatat otomatis. Hibah dan pindah farm dicatat manual.` |
| isi keadaan kosong | `Ternak keluar tidak dicatat manual. Penjualan (invoice terbit), kematian, dan pemotongan otomatis mencatatnya di halaman ini.` | `Penjualan (invoice terbit), kematian, dan pemotongan tercatat otomatis di halaman ini. Hibah dan pindah farm dicatat lewat tombol Catat Ternak Keluar.` |

Sampai disetujui: FAB dipasang, teks prototipe dibiarkan apa adanya.

### Alur form

1. Field `Ternak (eartag)` → sheet `Pilih Ternak` (P-02); hanya ternak berstatus aktif. Terpilih → field menampilkan `{eartag} · {kandang}` *(prototipe)*.
2. `Simpan Ternak Keluar` → validasi → **dialog `Catat ternak keluar?`**: `**{eartag}** dicatat keluar dari farm sebagai **{jenis}** pada {tanggal}. Ternak tidak lagi tampil sebagai ternak aktif.` Tombol `Batal` · `Simpan` (primer).
3. Sukses → AFMS-116 Rincian Ternak Keluar untuk catatan baru + toast `Ternak keluar berhasil dicatat.`

### AFMS-116 untuk catatan manual

Artboard AFMS-116 hanya punya sumber penjualan, pemotongan, dan kematian. Untuk catatan manual pakai susunan yang sama dengan:

- lencana/pil sumber: `Hibah` · `Pindah Farm` · `Lainnya` (nada neutral);
- kartu kunci-nilai: `Tanggal keluar` · `Jenis keluar` · `Bobot saat keluar` (`—` bila kosong) · `Tujuan` (`—` bila kosong) · `Dicatat oleh` · `Catatan`;
- **tanpa** baris tautan dokumen sumber (tidak ada invoice/batch/laporan kematian).

Di daftar AFMS-114, kartu catatan manual memakai pil sumber yang sama.

---

## P-11 · Buat Sales Order — sheet *Karkas* dan *Paket / Lainnya* (AFMS-505)

### Sheet `Pilih Karkas`

Meniru sheet `Produk Cold Storage` *(prototipe)*:

- Subjudul 13/18 `#4B5563`: `Karkas yang sudah di sales order lain tidak tampil`.
- Kolom cari `Cari nomor karkas atau eartag…`; chip: **`Semua`** · `Fresh` · `Tersimpan`.
- Daftar (baris min 72 dalam bingkai r14): baris 1 nomor `KARKAS-2026-11-0012` 15/20 600 + pil status (`Fresh` nada warning · `Tersimpan` nada success); baris 2 `{eartag} · {berat} kg` 13/18 `#4B5563`; baris 3 `Potong {tanggal} · {harga}/kg` 13/18 `#4B5563`; kanan tombol h36 `Tambah` → menjadi `Dipilih` (alpha 0,5) setelah ditambahkan.
- Catatan kaki 12/16: `Karkas dijual utuh. Stok berkurang saat pengiriman berangkat.`
- Kosong: `Belum ada karkas yang bisa dijual` / `Karkas muncul setelah batch potong selesai.`

**Kartu item tipe Karkas** di langkah 2: judul nomor karkas, keterangan `{eartag} · karkas`; Input A `Berat (kg)` **terkunci** (berat karkas, field berpola terkunci) · Input B `Harga / kg` (placeholder harga bawaan). Catatan bawah kartu: `Karkas dijual utuh, berat mengikuti hasil timbang karkas.` Subtotal = berat × harga.

### Sheet `Paket / Lainnya`

Meniru sheet `Jasa Aqiqah & Pupuk` *(prototipe)*:

- Subjudul: `Baris bebas, tidak mengurangi stok`.
- `Deskripsi` \* — field teks, placeholder `Misalnya: paket aqiqah 2 ekor + masak`, maks. 80 karakter → `Deskripsi wajib diisi.`
- Grid 2 kolom: `Jumlah` (desimal, bawaan `1`) → `Jumlah harus lebih dari 0.` · `Satuan` (teks, bawaan `paket`).
- `Harga / satuan` \* — rupiah → `Harga wajib diisi dan lebih dari 0.`
- Tombol primer `Tambah Baris` *(prototipe)*.

**Kartu item tipe Paket / Lainnya**: judul = deskripsi; Input A `Jumlah ({satuan})` · Input B `Harga / {satuan}`. Catatan: `Tidak mengurangi stok cold storage.` *(prototipe, dipakai jasa)*. Di ringkasan langkah 4, order yang memuat baris ini berjenis `Campuran` (aturan prototipe tidak berubah).

---

## P-12 · Beranda Tim Cold Storage

`BerandaColdStorageScreen`, rute `beranda` (dipilih dari peran `cold-storage`, sama seperti beranda lain). Belum punya ID `AFMS-NNN` — jangan mengarang nomor; rujuk sebagai **P-12**. Memakai *Kerangka bersama semua Beranda* (`02-beranda-menu.md`). **Tanpa nilai rupiah di mana pun.**

Bottom nav: Beranda · Modul · **Aksi** · *(slot 4 kosong)* · Akun.

### Urutan seksi

1. **Header hangat** — salam + nama; tombol **Cari** dan **Notifikasi**; chip peran `Tim Cold Storage` *(label peran prototipe)* + chip farm.
2. **PERLU PERHATIAN** (lencana jumlah; maks. 3 butir, sisanya diringkas — aturan beranda Super Admin). Urutan prioritas:

   | Butir | Subjudul | Tingkat | Ke |
   |---|---|---|---|
   | `{n} stok produk kedaluwarsa` | `Pisahkan dan sesuaikan stok` | bahaya | AFMS-411 chip `Kedaluwarsa` |
   | `{n} pengiriman belum berangkat` | `Dijadwalkan hari ini` | peringatan | AFMS-519 chip `Belum Berangkat` |
   | `{n} karkas menunggu diterima` | `{nomor batch} · potong {tanggal}` | peringatan | AFMS-409 |
   | `{n} stok produk hampir kedaluwarsa` | `≤ 7 hari` | peringatan | AFMS-411 chip `Hampir Kedaluwarsa` |
   | `{n} stok produk belum punya lokasi` | `Perlu ditempatkan di rak` | peringatan | AFMS-411 |

   Tanpa butir: kartu sukses `Semua berjalan baik` / `Tidak ada yang perlu ditindaklanjuti saat ini.` *(prototipe)*
3. **RINGKASAN** — grid 2 × 2 kartu statistik (angka 26/32 Bold):

   | Label | Nilai contoh | Keterangan | Ke |
   |---|---|---|---|
   | `Stok saat ini` | `312,4 kg` | `Utilisasi 20,8%` | AFMS-407 |
   | `Produk berstok` | `14` | `stok produk` | AFMS-411 |
   | `Hampir kedaluwarsa` | `2` (titik `#B45309`) | `≤ 7 hari` | AFMS-411 |
   | `Pengiriman hari ini` | `3` | `1 belum berangkat · 1 dalam perjalanan` | AFMS-519 |

   Label dan keterangan tiga kartu pertama memakai frasa AFMS-407 *(prototipe)*.
4. **AKSI CEPAT** — grid 4 kolom tile tanpa bingkai (kotak ikon 56 r18 `#F9E5EA`, label 12/16): `Penerimaan Manual` → AFMS-410 · `Cold Storage` → AFMS-407 · `Produk Daging` → AFMS-411 · `Pengiriman` → AFMS-519.
5. **GUDANG** + `Lihat semua` → AFMS-407 — kartu daftar, baris kunci–nilai (min 48): nama gudang (`Chiller 1`, `Freezer 1`) → `148,6 / 500 kg` + chevron → AFMS-408.
6. **PENGIRIMAN HARI INI** + `Lihat semua` → AFMS-519 — maks. 3 baris (min 64): nomor surat jalan 15/20 600 `#99394E` + lencana status; subjudul `{customer} · ke {kota}` → AFMS-520. Kosong: baris teks 14/20 `#4B5563` `Tidak ada pengiriman hari ini.`

### Sheet Aksi Cepat untuk `cold-storage`

Kerangka AFMS-008. Tombol besar **Scan QR tidak dirender** (QR hanya untuk blok kandang; dirender kembali bila server memberi `scan.use`). Grid aksi: `Penerimaan Manual` → AFMS-410 · `Cold Storage` → AFMS-407 · `Produk Daging` → AFMS-411 · `Pengiriman` → AFMS-519.

### Keadaan

- Memuat: header nyata + skeleton (3 baris tinggi 64, 4 blok tinggi 96, 4 lingkaran 56).
- Galat muat: `StatusScreen` di area isi, header dan bottom nav tetap.
- Tiap seksi tampil hanya bila pengguna punya izin modulnya (`inventory.view` untuk stok/produk/gudang, `shipment.view` untuk pengiriman); seksi tanpa izin tidak dirender.
