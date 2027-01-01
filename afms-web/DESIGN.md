# DESIGN.md — AFMS (Alfatihah Farm Management System)

Dokumen desain untuk seluruh menu sidebar. Urutan blok di tiap halaman sama dengan urutan di layar (atas ke bawah). Label memakai teks asli aplikasi. Nama halaman (mis. `animals.index`) dipakai sebagai pengenal; asalnya dari aplikasi Laravel lama yang kini **diganti Go + SvelteKit** (lihat `docs/OPEN-QUESTIONS.md` W-10). Path URL sebenarnya: W-4.

**Daftar isi**

1. [Prinsip & Token Visual](#1-prinsip--token-visual)
2. [Kerangka Aplikasi](#2-kerangka-aplikasi)
3. [Pola Berulang](#3-pola-berulang)
4. [Dashboard](#4-dashboard)
5. [Ternak](#5-ternak)
6. [Kandang](#6-kandang)
7. [Tim Kandang](#7-tim-kandang)
8. [Pemotongan & Gudang](#8-pemotongan--gudang)
9. [Penjualan](#9-penjualan)
10. [Mitra & Keuangan](#10-mitra--keuangan)
11. [Laporan](#11-laporan)
12. [Pengaturan](#12-pengaturan)
13. [Topbar & Akun](#13-topbar--akun)
14. [Temuan & Inkonsistensi](#14-temuan--inkonsistensi)

---

## 1. Prinsip & Token Visual

**Prinsip:** satu pola halaman untuk semua menu; kartu stat adalah tautan ke daftar terfilter; data finansial hanya tampil untuk role keuangan; aksi berisiko selalu lewat modal yang meminta alasan; HP diperlakukan sebagai kelas satu (tabel menjadi kartu).

### Warna

| Peran | Nilai | Catatan |
|---|---|---|
| Aksen (brand-600) | `#b84a62` | Tombol primary, tab aktif |
| Aksen lembut (brand-100) | `#f9e5ea` | Latar item aktif |
| Latar | `#f8f9fb` | Background halaman |
| Kartu | `#ffffff` | Panel |
| Teks | `#1f2937` | |
| Teks sekunder | `#6b7280` | |
| Garis | `#e5e7eb` | Border 1px |

Warna status di luar aksen: **hijau** (baik), **amber** (perhatian), **merah** (bahaya), **biru** (info).

### Huruf & bentuk

- **Inter** untuk semua teks; angka tabular di kolom nominal.
- **Kartu:** latar putih, garis 1px, radius 14px, bayangan sangat tipis.
- **Tombol:** tinggi 40px, radius 8px. Varian: primary (pink), secondary (garis), dark, success, danger, ghost.
- **Judul seksi:** 11–12px, huruf besar, letter-spacing renggang.
- **Ikon:** Lucide, satu gaya.

### Penegasan (tampilan lebih tegas)

> **Diubah 19 Des 2026** (keputusan pemilik produk: tampilan jangan monoton, tingkat "sedang"). Berlaku untuk seluruh aplikasi lewat komponen bersama di `src/lib/ui/` dan kerangka `(app)`. Semua warna tetap diturunkan dari token di atas (tanpa hex baru); status tetap selalu disertai teks/angka.

- **Kartu stat:** latar bergradasi lembut sesuai nada (netral = brand, merah, amber, hijau), pita 4px di tepi atas, garis tepi senada; angka 30px/800 (26px di HP), label 12px/700 huruf besar.
- **Judul halaman (H1):** 30px/800 di desktop, 24px/800 di HP, dengan garis aksen brand 44×4px di bawah judul.
- **Tabel:** kepala tabel berlatar brand tipis, huruf besar 12px/700, garis bawah 2px; sorot baris dan baris kaki bernuansa brand.
- **Tombol:** teks 700; primary berbayang brand; secondary bergaris gelap dan berubah ke brand saat disorot.
- **Badge:** teks 700, garis tepi lebih tegas sesuai nada.
- **Topbar:** pita brand 3px di tepi atas, judul 800. **Tab bawah HP:** tab aktif berlatar brand tipis dengan garis atas brand.
- **Kartu biasa:** tetap putih; bayangan sedikit lebih terasa (`--shadow-card`).

---

## 2. Kerangka Aplikasi

Layout `(app)` — membungkus semua halaman setelah login (di aplikasi lama: `layouts/app.blade.php`).

### Desktop

- **Sidebar** 264px: logo "AF · Alfatihah Farm", lalu menu: Dashboard, Ternak ▸, Kandang ▸, Tim Kandang ▸, Pemotongan & Gudang ▸, Penjualan ▸, Mitra & Keuangan ▸, Laporan, Pengaturan; versi AFMS di dasar.
- **Topbar** 64px: judul · kotak cari global ("Cari eartag, invoice, customer, LOT…") · Farm · ID | EN · Scan QR · Notifikasi · Profil ▾.

### Header halaman (di atas setiap konten)

1. Tab Pengaturan (hanya di halaman Pengaturan)
2. Link **Kembali**, lalu H1 judul dan subjudul di kiri
3. Slot tombol aksi di kanan (di HP menjadi baris yang bisa digeser)
4. Pesan flash
5. Isi halaman, lebar maksimum **1440px**

### HP

- **App bar** 56px: tombol menu/kembali · judul · cari · Scan QR · notifikasi.
- **Tab bawah:** Beranda · Ternak · Timbang · Kesehatan · Menu.
- **Menu** membuka laci berisi sidebar penuh, pilihan bahasa, Profil & Password, Keluar.
- **Banner pasang aplikasi (PWA)** di atas tab bawah.

---

## 3. Pola Berulang

### Halaman daftar (pola baku)

1. **Kartu stat** — 2 per baris di HP, 3–4 di desktop.
2. **Filter bar** — kotak cari, Tanggal Mulai/Akhir (opsional), select, *Filter lanjutan* (garis putus), tombol Tampilkan, Reset.
3. **Kartu tabel** tanpa padding; ikon aksi di kolom terakhir dengan tooltip.
4. **Pagination** di dasar kartu; **empty state** di dalam tabel, sering dengan tombol aksi.

### Perilaku di HP

- Filter bar hanya menampilkan kotak cari; tombol **Filter** (dengan angka filter aktif) membuka sisanya.
- Setiap tabel berubah menjadi **satu kartu per baris** (label dari judul kolom).
- Tabel yang tetap digeser menyamping diberi penanda khusus.

### Halaman form & detail

- **Form:** `FormSection` berjudul, isi 2 kolom, tombol **Simpan** dan **Batal** di bawah.
- **Detail:** badge status + tombol aksi di header, 3–4 stat, lalu kartu Informasi (1/3) di samping kartu tabel (2/3).
- **Aksi berisiko** (void, batalkan, tolak) lewat modal yang meminta alasan.

### Dokumen cetak

Layout terpisah (`layouts/document`): kop, meta nomor/tanggal, stempel status, tabel, terbilang, tanda tangan. Tersedia sebagai pratinjau web, cetak, dan PDF A4.

### Konvensi notasi di dokumen ini

| Simbol | Arti |
|---|---|
| **[Primary]** | Tombol aksi utama (pink) |
| `Filter+` | Filter lanjutan (garis putus) |
| ☐ | Checkbox filter |
| ▾ | Select |

---

## 4. Dashboard

Satu halaman ringkasan; setiap kartu stat adalah tautan ke daftar terfilter.

**Route:** `dashboard` · **Judul:** Dashboard · **Subjudul:** Periode: {label}

**Urutan blok**

1. **Kartu periode (segmented):** Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini · Custom
2. **Panel filter** (dibuka tombol Filter; tanggal hanya untuk Custom): Farm, Kandang, Mitra, Customer, Jenis Ternak, Status
3. **Ringkasan Populasi** (4 stat)
   - Total Ternak (di stok) — Jantan · Betina
   - Ternak Aktif — Siap Potong
   - Sakit & Dikarantina
   - Ternak Keluar — terjual + dipotong · Mati
4. **Baris 2fr / 1fr**
   - *Ternak Masuk:* 3 kolom (Hari Ini · Minggu Ini · Bulan Ini; ekor + bobot awal), Supplier utama bulan ini, aksi "Lihat semua"
   - *Kondisi Ternak:* daftar badge kondisi + jumlah; baris terakhir Dikarantina
5. **Operasional** (4 stat): Kandang (utilisasi % · kapasitas) · Blok · Timbang Hari Ini · Mutasi Hari Ini
6. **Keuangan** (hanya role keuangan, 4 stat): Pendapatan · Biaya · Laba (+ Margin %) · Piutang Customer
7. **Pemotongan & Gudang** (4 stat): Ternak Disembelih (rendemen %) · Total Karkas · Stok Cold Storage (% kapasitas) · Hampir/Sudah Kedaluwarsa
8. **Tren** (baris 2fr / 1fr, 4 grafik)
   - Pendapatan, Biaya & Laba — 6 Bulan
   - Populasi vs Kapasitas Kandang
   - Komposisi Status Ternak
   - Ternak Masuk & Keluar (periode)
9. **Baris 1fr / 1fr**
   - *Peringatan Terbaru:* ikon tingkat · judul · pesan · waktu; aksi "Semua notifikasi"
   - *Invoice Jatuh Tempo:* tabel (Invoice, Customer, Jatuh Tempo, Sisa Tagihan), tanpa pagination

> **Catatan:** tanpa hak keuangan, seksi Keuangan hilang dan grafik pertama diganti Ternak Masuk & Keluar.

### 4a. Beranda Denah (Farm Manager) — `beranda`

Halaman pendaratan untuk pengguna dengan `farm.view` **tanpa** `finance.view` **dan** varian beranda server `manager` (`GET /v1/home`). Peran lain diarahkan ke Dashboard; Dashboard tetap ada di menu. Ditambahkan 18 Des 2026 (hasil kritik desain; pilihan pengguna: tata letak "Per kandang (tab)"). Copy dari AFMS-004 (`../docs/spec/rinci/02-beranda-menu.md`).

**Route:** `/beranda` · **Judul:** `Assalamu'alaikum, {nama}` · **Subjudul:** `{peran} · {farm}`

1. **Perlu Perhatian** (lencana jumlah): butir `attention` dari server; tiap baris menaut ke daftar terkait. Disembunyikan bila kosong.
2. **Tab kandang** (`?kandang={id}`, persen utilisasi kecil di tiap tab; digeser menyamping di HP).
3. **Kartu kandang terpilih:** nama · kode (tautan ke detail kandang); strip 4 angka bergaris rambut — Populasi (x/y ekor + bar utilisasi) · Sakit · Dikarantina · Blok Kosong — tiap angka menaut ke daftar terfilter; **denah petak ringkas** (satu petak per blok: nama, isi/kapasitas, lencana merah jumlah sakit; warna mengikuti isian; blok karantina bergaris putus) + legenda.
4. **Aksi Cepat:** Scan QR · Timbang · Kesehatan · Mutasi (disaring server).
5. **Tugas Hari Ini** + `{n} dari {m} selesai` + `Lihat semua`.
6. **Serah Terima Terakhir:** `{kandang} · Shift {dari} ke {ke}` / waktu · petugas / lencana `Selisih {n} ekor` atau `Sesuai, tanpa selisih`.
7. **Ringkasan** (seluruh farm, 2×2): Ternak Aktif · Sakit · Dikarantina · Belum Ditimbang — paling bawah agar tidak tertukar dengan angka kandang.

Strip angka kandang 2×2 di HP, satu baris (Populasi 2fr) mulai 640 px. Petak denah membesar di desktop dan menulis keadaannya (`Terisi`/`Penuh`/…/`Karantina`); blok karantina bergaris putus amber 2 px (ada di legenda). Desktop (≥ 1100 px): kolom kiri 2fr (tab + kartu kandang), kolom kanan 1fr (1, 4–7). HP: 1 → 2 → 3 → 4 → 5 → 6 → 7. Belum ditimbang hanya per farm (API belum punya angka per kandang/blok).

---

## 5. Ternak

Tujuh halaman. **Master Data** adalah pusatnya; Karantina dan Ternak Keluar hanya untuk memantau.

### 5.1 Master Data — `animals.index`

*Pusat database seluruh domba — aktif maupun yang sudah keluar. Ternak baru dicatat lewat Ternak Masuk.*

**Aksi header:** Export Excel · Export CSV · Import Massal

1. **Stat (grid 6 kolom, 2 di HP):** Populasi Aktif (Jantan · Betina, lebar 2 kolom) · Siap Potong · Sakit · Dikarantina · Total Bobot (rata-rata)
2. **Chip status:** Semua · Aktif · Terjual · Dipotong · Mati
3. **Filter:** cari eartag, kandang, blok, kelamin, ras, jenis hewan, `+` supplier, `+` kondisi, `+` Dikarantina, `+` Health Clearance
4. **Bar aksi massal** (menempel, muncul saat ada baris dipilih): "n ekor dipilih" · Pilih semua hasil filter · aksi Pindah Kandang, Tetapkan Mitra, Ubah Status, Ubah Kondisi, Export Terpilih (Excel), Cetak Label QR · field tambahan sesuai aksi · tombol Jalankan
5. **Tabel:** Pilih · Eartag · Jenis Hewan · Ras · Kelamin · Status · Kondisi · Dikarantina · Kandang · Blok · Bobot · ADG · Tgl Masuk · Tgl Keluar · Timbang Terakhir · Asal/Supplier
   - Header berkelompok: Identitas · Status · Lokasi · Bobot · Riwayat; kolom Eartag menempel di kiri
   - Aksi baris: Lihat · Ubah
   - Kosong: "Tidak ada ternak yang cocok dengan filter" + Catat Ternak Masuk

**Halaman terkait**

- **Ubah Ternak:** seksi Identitas (Eartag, Jenis Hewan, Ras, Kelamin, Tanggal Lahir, Warna Eartag, Foto) · Asal Ternak (Asal, Supplier, Tanggal Masuk, Harga Beli, Bobot Awal, ID Induk) · Catatan.
- **Detail ternak (profil 360°):** header dengan badge Status, Kondisi, Dikarantina, Health Clearance + tombol Telusur, Label QR, Ubah · 4 stat (Kandang, Bobot Terakhir, Kenaikan Bobot, Akumulasi Biaya) · **16 tab:** Ringkasan, Identitas, Riwayat Bobot, Pertumbuhan, Kesehatan, Treatment, Pakan, Mutasi Kandang, Pembelian, Biaya, Pemotongan, Karkas, Penjualan & Kirim, Dokumen, Linimasa, Audit.

### 5.2 Ternak Masuk — `animals.incoming`

*Ternak yang masuk ke farm pada periode: supplier, tanggal masuk, bobot awal, jenis kelamin.*

**Aksi header:** Export Excel · Export CSV · Import Massal · **[Primary] Catat Ternak Masuk**

1. **Kartu filter:** periode (Hari Ini · Minggu Ini · Bulan Ini · Custom); lanjutan: tanggal (Custom), kandang, supplier
2. **Stat (4):** Jumlah Masuk · Total Bobot Awal · Supplier Utama · Rata-rata Bobot Awal
3. **Baris 2fr / 1fr**
   - *Daftar Ternak Masuk:* Tanggal Masuk · Supplier · Eartag · Jenis Hewan · Ras · Kelamin · Bobot Awal · Kandang · Blok
   - *Ringkasan per Tanggal & Supplier:* Tanggal · Supplier · Jumlah · Total Bobot (+ baris Total)

**Form Catat Ternak Masuk:** Identitas · Asal Ternak (Bobot Awal bisa diisi) · Penempatan Awal (Kandang, Blok, kondisi karantina bila kandang karantina) · Catatan.

### 5.3 Penimbangan — `weighings.index`

*Pilih tanggal, catat bobot lewat satu tombol input (satu ekor atau per kandang) atau import Excel/CSV.*

**Aksi header:** Export Excel · Import Excel/CSV · **[Primary] Input Timbang**

1. **Baris tanggal:** Tanggal penimbangan · tombol Hari ini
2. **Stat (4):** Ditimbang pada {tanggal} · Rata-rata Bobot · Belum Pernah Ditimbang · Sudah ≥ N Hari Tidak Ditimbang
3. **Dua kartu berdampingan**
   - *Belum Pernah Ditimbang:* tombol Mulai Timbang, Export, Lihat daftar; daftar Eartag, Kandang, Blok, Bobot Awal, Tanggal Masuk + aksi Timbang
   - *Sudah ≥ N Hari Tidak Ditimbang:* tombol sama; daftar Eartag, Kandang, Blok, Tgl Timbang Terakhir, Belum Ditimbang + aksi Timbang
4. **Hasil Penimbangan** (filter di dalam kartu: cari eartag, kandang, blok, ☐ Tampilkan yang dikoreksi): Tanggal · Eartag · Kandang · Blok · Bobot Awal · Bobot Timbang (kg) · Selisih (kg) · Operator · Catatan
   - Aksi baris: Lihat · Koreksi Bobot (modal)
   - Kaki: tautan "Riwayat penimbangan semua tanggal" (Pusat Laporan)

**Modal Input Timbang (2 tab)**

- *Satu ekor:* Tanggal, Eartag + Cek (ketik/scan), Bobot Awal, Bobot Timbang Sekarang, Petugas, Catatan
- *Per kandang / blok:* Tanggal, Kandang, Blok, Muat Daftar Ternak, lalu tabel isian bobot dengan hitungan langsung

### 5.4 Kesehatan & Treatment — `health.index`

*Pemeriksaan, pengobatan, suntik, vaksinasi, vitamin, obat cacing, cukur, potong kuku — dengan status setelah penanganan.*

**Aksi header:** Laporan · **[Primary] Catat Kesehatan**

1. **Stat (4):** Dikarantina aktif · Sakit · Penanganan bulan ini · Sembuh bulan ini
2. **Tab** (hanya bila ada data treatment lama): Catatan kesehatan · Jadwal treatment (lama)
3. **Filter:** cari eartag/penyakit/tindakan, tanggal, jenis, status, kandang, blok, petugas
4. **Tabel:** Tanggal · Eartag · Kandang · Blok · Jenis · Penyakit/keluhan · Tindakan · Obat · Petugas · Status setelah penanganan · Catatan
   - Aksi baris: Detail · Ubah · Sembuh

**Form Catat/Ubah:** satu seksi 2 kolom — Tanggal, Eartag (banyak sekaligus, scan), Kandang & Blok otomatis, Jenis, Penyakit/keluhan, Tindakan, Obat + Dosis, Petugas, Status setelah penanganan. Kandang/Blok karantina muncul bila status Karantina.

**Detail:** kiri (2/3) Detail Catatan Kesehatan; kanan kartu Ternak dan kartu Episode Karantina.

### 5.5 Karantina — `quarantines.index`

*Monitoring saja. Ternak masuk daftar dari Catat Ternak Masuk atau Kesehatan & Treatment.*

**Aksi header:** Laporan Karantina

1. **Stat (4):** Dikarantina aktif · Sembuh bulan ini · Mati Saat Karantina · Rata-rata Lama Karantina
2. **Tab:** Sedang Karantina · Riwayat (selesai) · Semua
3. **Filter:** cari eartag/alasan, kandang, blok
4. **Tabel:** Eartag · Jenis ternak · Kondisi terbaru · Kandang · Blok · Tanggal mulai · Lama karantina (hari) · Status · Selesai · Petugas · Catatan terbaru
   - Baris aktif berlatar amber; Status dan Selesai hanya di tab selain Sedang Karantina
   - Aksi baris: Detail · Kesehatan & Treatment

**Detail:** header dengan badge hari ke-N, Sembuh, Selesai Karantina · 4 stat (Hari ke/Total Hari, Blok Karantina, Asal, Hasil) · kartu Detail Karantina · tabel Catatan Kesehatan Selama Karantina · modal Selesai Karantina.

### 5.6 Ternak Keluar — `exits.index`

*Pantauan ternak yang keluar dari farm — terjual, mati, dan dipotong dicatat otomatis oleh modul masing-masing.*

**Aksi header:** Excel · CSV

1. **Stat (4):** Total Terjual · Total Mati · Total Dipotong · Total Ternak Keluar
2. **Filter:** cari nomor/eartag, tanggal, kandang asal, blok asal, kategori keluar
3. **Tabel:** Tanggal · Eartag · Kategori Keluar · Kandang Asal · Blok Asal · Bobot saat Keluar · Referensi Transaksi
   - Baris yang dibatalkan tampil pudar; aksi baris: Detail

**Detail (satu kolom, lebar sedang):** badge kategori, Disetujui / tombol Setujui · kartu Detail Ternak Keluar · kartu Foto Bukti.

### 5.7 Kematian — `mortalities.index`

*Catatan kematian — bobot saat mati × harga per kg = estimasi kerugian; ternak keluar dari stok saat dicatat.*

**Aksi header:** Laporan · **[Danger/Amber] Catat Kematian**

1. **Stat (4):** Mati Bulan Ini · Kerugian Bulan Ini · Total Ekor (sesuai filter) · Total Kerugian (sesuai filter)
2. **Filter:** cari eartag/penyebab, tanggal, kandang, blok, penyebab, status
3. **Tabel:** Tanggal · Eartag · Kandang · Blok · Bobot Saat Mati · Harga/kg · Estimasi Kerugian · Penyebab · Petugas · Status; kaki "Total (sesuai filter)"

**Form Catat Kematian:** satu seksi — Tanggal Kematian, Eartag + Cek, Kandang/Blok otomatis, Bobot Saat Mati, Harga per Kg, Total Estimasi Kerugian (hitung langsung), Penyebab, Petugas, Catatan, Foto bukti.

**Detail:** kiri (2/3) rincian kematian; kanan kartu Status + kartu Foto Bukti.

> Judul halaman ("Kematian Ternak") berbeda dari label menu ("Kematian").

---

## 6. Kandang

Lima halaman. Data Kandang memakai **kartu dan denah**, bukan tabel; stok dikelola lewat modal.

### 6.1 Data Kandang — `barns.index`

*Kandang 1, 2, 3 — kapasitas dan populasi dihitung otomatis dari data ternak.*

**Aksi header:** Kelola Master Kandang

1. **Stat (4):** Kandang & Kapasitas · Populasi · Utilisasi · Blok Kosong
2. **Banner peringatan** (amber/merah) bila utilisasi melewati batas
3. **Grid kartu kandang (1/2/3 kolom):** nama, kode · tipe; populasi/kapasitas ekor, persen, bar utilisasi berwarna; 3 angka kecil (Blok, Rata² Bobot, Sakit)
4. **Denah Blok** — tab: Semua blok · Blok kosong (n)
   - Satu kartu per kandang, aksi Cetak QR Blok
   - Denah: kolom Line N, baris posisi, penanda Kiri/Kanan
   - Petak blok: nama, kode, terisi/maks, total kg, jumlah sakit; warna mengikuti isian
   - Legenda: Kosong · Terisi · Hampir penuh · Penuh · Jumlah sakit

**Detail kandang:** tombol Serah Terima Shift · 4 stat (Populasi, Utilisasi, Rata-rata Bobot, Sakit/Dikarantina + bar) · kartu Blok Kandang (petak + Cetak QR) · kartu Ternak di Kandang (filter + tabel 10 kolom) · 2 kolom: Pergerakan Terakhir | Mutasi Terbaru + Serah Terima Shift Terbaru.

**Detail blok (satu kolom, untuk HP):** kartu identitas + QR dengan 2 tombol besar (Catat Kesehatan, Serah Terima) · 4 stat (Populasi Saat Ini, Jantan, Betina, Sakit) · kartu Bobot Blok · Ringkasan · Daftar Ternak di Blok · Kejadian Terakhir (linimasa).

> Judul halaman ("Kandang") berbeda dari label menu ("Data Kandang").

### 6.2 Mutasi — `transfers.index`

*Pindah ternak antar kandang atau antar blok — langsung tercatat saat disimpan.*

**Aksi header:** **[Primary] Buat Mutasi**

1. **Stat (2):** Mutasi Bulan Ini · Ternak Dipindah Bulan Ini
2. **Banner amber bersyarat:** mutasi lama yang belum selesai (daftar tautan kode)
3. **Filter:** cari nomor/kandang/blok/eartag, tanggal, jenis, `+` kandang asal, `+` kandang tujuan, `+` blok
4. **Tabel:** Tanggal · Jenis Mutasi · Kandang/Blok Asal · Kandang/Blok Tujuan · Alasan Mutasi · Jumlah Ekor · PIC

**Buat Mutasi (3 langkah):** (1) Jenis, Asal & Tujuan, dengan info sisa kapasitas tujuan · (2) Pilih Ternak: tabel bercentang, saring, Pilih semua yang tampil · (3) Scan / Tempel Eartag.

**Detail:** kartu Informasi Mutasi (2/3) + kartu Karantina atau stepper **Draft → Dikirim → Diterima → Selesai** · kartu Konfirmasi Penerimaan (tab Centang / Scan / Tempel) atau Daftar Ternak.

### 6.3 Serah Terima Shift — `handovers.index`

*Hitung fisik per kandang/blok dibandingkan dengan stok sistem.*

**Aksi header:** **[Primary] Input Serah Terima**

1. **Stat (2 dari grid 4):** Serah Terima Hari Ini · Ada Selisih Bulan Ini
2. **Filter:** cari nomor/kandang/blok/masalah, tanggal, kandang, shift, ☐ Hanya yang ada selisih
3. **Tabel:** No. · Tanggal · Shift · Kandang/Blok · Sistem · Fisik · Selisih · Pakan · Air · Dari → Kepada

**Form (satu kolom sempit):** seksi Shift · Hitung Fisik (kotak besar "Jumlah fisik") · Catatan.

**Detail:** 3 stat (Jumlah Sistem, Jumlah Fisik, Selisih) · banner variance · kartu Detail Serah Terima.

### 6.4 Stok & Persediaan — `feed.index`

*Pakan, obat, vitamin, dan persediaan lain: beli, simpan, pakai, sisa, stok minimum.*

**Aksi header:** **[Primary] Pembelian** · Daftar Pembelian · Excel · Lainnya ▾ (Item Baru, Penyesuaian)

1. **Tab periode:** Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini · Semua · Pilih Tanggal
2. **Stat (4):** Pakan Terpakai {periode} (kg + rincian per jenis) · Nilai Pemakaian · Nilai Stok Tersisa · Item di Bawah Minimum
3. **Stok per Item** (filter di dalam kartu: cari nama, kategori, `+` supplier, `+` status stok, `+` status item): Nama · Supplier · Kategori · Satuan · Sisa Stok · Stok Minimum · Status · Stok Masuk · Stok Terpakai · Harga Beli Rata-rata · Nilai Stok Tersisa · Nilai Pemakaian
   - Aksi baris: Kartu stok · Ubah (modal); kaki: baris Total; tanpa pagination

**Modal:** Pembelian Persediaan · Penyesuaian Stok (sistem vs fisik) · Item Baru · Ubah Item.

**Kartu Stok per item:** tab periode, 4 stat, tabel Kartu Stok per Hari (saldo berjalan), tabel Transaksi.

**Daftar Pembelian:** tab periode, 4 stat, 2 kartu (Per Supplier | Per Item per Bulan), tabel 13 kolom.

### 6.5 Pemberian Pakan — `feedings.index`

*Catatan pemberian pakan harian per kandang.*

**Aksi header:** **[Primary] Catat Pemberian**

1. **Tab periode** (sama seperti 6.4)
2. **Stat (2):** Pakan Terpakai {periode} (rincian per jenis) · Nilai Pemakaian {periode}
3. **Filter di dalam kartu** (tanpa kotak cari): Kandang, Waktu, Jenis pakan
4. **Daftar Pemberian Pakan:** Tanggal · Waktu · Kandang · Jenis Pakan · Jumlah · Satuan · Nilai · Petugas · Keterangan; aksi Detail · Hapus catatan

**Form:** kartu Data Pemberian (Tanggal, Waktu dengan 4 tombol, Kandang, Blok, Petugas, Tujuan, Keterangan) + kartu Jumlah Pakan (satu baris per item: stok, jumlah, satuan).

**Detail:** kartu data, lalu tabel Rincian Pakan dengan Total.

---

## 7. Tim Kandang

Lima halaman. Tugas punya tampilan kartu khusus HP; Performa adalah dasbor, bukan daftar.

### 7.1 Data ABK — `employees.index`

*Tim kandang: penempatan kandang/blok/shift, akun login, dan data gaji.*

**Aksi header:** Pindahkan ABK · **[Primary] Tambah ABK**

1. **Stat (3):** ABK Aktif · Terhubung Akun Login · Nonaktif
2. **Filter:** cari nama/HP, kandang, shift, status
3. **Tabel:** Nama · No. HP · Jabatan · Kandang · Blok · Shift · Tanggal Masuk · Status · Akun login; aksi Detail · Ubah · Pindahkan

**Form Tambah/Ubah:** seksi Identitas · Penempatan Awal (hanya saat tambah) · Gaji.

**Detail:** header dengan badge, Ubah, Pindahkan, Nonaktifkan, Performa · 4 stat (Tugas Bulan Ini, Tugas Selesai, Tepat Waktu, Skor Performa Bulan Ini) · **5 tab:** Ringkasan, Riwayat Perpindahan, Tugas, Aktivitas, Gaji.

### 7.2 Tugas — `tasks.index`

*Jadwal operasional tim kandang: PIC, petugas, tenggat, bukti, dan verifikasi.*

**Aksi header:** Master Tugas · Tugas Saya (n) · **[Primary] Tambah Tugas**

1. **Stat (4):** Total Tugas Bulan Ini · Selesai · Terlambat · Belum Selesai
2. **Filter:** cari nomor/JOBDESK/PIC, tanggal, status, kategori, kandang, blok, ABK, master tugas, ☐ Hanya tugas saya
3. **Tabel (desktop):** Tanggal · Kategori · JOBDESK · PIC · Waktu Mulai · Waktu Selesai · Status Pengerjaan; aksi Detail · Mulai Kerjakan · Selesai · Buka Lagi · Verifikasi
   - **HP:** daftar kartu (kategori, JOBDESK, tanggal/kandang, PIC, badge) dengan tombol besar **Mulai Kerjakan** dan **Selesai**

**Form:** seksi Tugas · Jadwal · Petugas & Lokasi.

**Detail:** kiri (2/3) kartu Tandai Selesai (foto bukti, catatan) + kartu Detail Tugas; kanan kartu Petugas + Riwayat Status (linimasa). Modal: Verifikasi, Tolak — Perlu Perbaikan, Batalkan.

### 7.3 Perpindahan ABK — `employee-movements.index`

*Riwayat pindah farm/kandang/blok/shift — tidak dapat diubah.*

**Aksi header:** **[Primary] Pindahkan ABK**

1. **Filter:** cari nomor/nama ABK/alasan, tanggal, ABK, jenis
2. **Tabel:** Tanggal Efektif · No. · ABK · Jenis · Farm/Kandang Asal · Farm/Kandang Tujuan · Shift Tujuan · Alasan · Disetujui oleh (tanpa aksi baris)

**Form:** seksi ABK & Tanggal (asal terisi otomatis) · Penempatan Baru (tujuan, alasan, persetujuan).

### 7.4 Performa ABK — `performance.index`

*Periode: {label} · dihitung otomatis dari tugas dan aktivitas sistem.*

**Judul halaman:** Dashboard Performa Tim Kandang (berbeda dari label menu).

**Aksi header:** Simpan Snapshot · Laporan

1. **Kartu filter:** periode (segmented; hari/minggu/bulan/rentang); lanjutan: farm, kandang, blok, shift, ABK
2. **Stat (8, 2 baris):** Total Tugas · Penyelesaian · Tepat Waktu · Keterlambatan · Jumlah Aktivitas · Jumlah Koreksi · Kehadiran Shift · Rata-rata Skor (bobot KPI)
3. **Baris 2fr / 1fr**
   - *Leaderboard:* # · Nama · Tugas · Selesai · Terlambat · Tepat Waktu · Aktivitas · Koreksi · Skor (hijau ≥ 80, kuning ≥ 60, merah di bawahnya)
   - *Grafik Skor per ABK*

**Performa per ABK:** 4 stat (Skor, Tugas, Tepat Waktu, Kehadiran Shift) · kiri: Komponen Skor (KPI, Bobot, Nilai, Kontribusi), Aktivitas Sistem, Tugas pada Periode · kanan: Catatan Manager (form), Snapshot Tersimpan.

### 7.5 Gaji Tim Kandang — `payrolls.index`

*Slip gaji per ABK per periode: draft → disetujui → dibayar (tercatat sebagai biaya Gaji ABK).*

**Aksi header:** Laporan · **[Primary] Buat Slip Gaji**

1. **Filter:** cari nomor/nama ABK, bulan, status, ABK
2. **Tabel:** No. · Periode · ABK · Gaji Pokok · Insentif · Lembur · Bonus · Potongan · Total · Skor · Status; aksi Detail · Slip Gaji (cetak)
   - Kaki: "Total n slip gaji (sesuai filter) · dibayar Rp…"

**Buat Slip Gaji:** 2 kartu berdampingan — *Semua ABK Aktif (per bulan)* | *Satu ABK, Periode Bebas*.

**Detail:** header (Slip Gaji, Download PDF, Ubah, Setujui/Bayar, Batalkan) · 4 stat (Total Diterima, Skor Performa, Tugas, Kehadiran Shift) · kartu Rincian (2/3) + kartu Informasi.

**Dokumen SLIP GAJI:** Diterima oleh · Ringkasan Periode · tabel komponen + TOTAL DITERIMA · Terbilang · 3 tanda tangan.

---

## 8. Pemotongan & Gudang

Empat halaman. Cold Storage memakai grid kartu gudang; yang lain memakai tabel.

### 8.1 Pemotongan — `slaughter.index`

*Dijadwalkan → Dipotong → Karkas Tercatat → Selesai.*

**Aksi header:** Jadwal Potong · **[Primary] Jadwalkan Potong**

1. **Stat (3):** Batch Aktif (belum selesai) · Jadwal Hari Ini · Dipotong Bulan Ini (ekor)
2. **Filter:** cari no. batch, tanggal, status
3. **Tabel:** No. Batch · Tanggal Potong · Alasan Potong · Jumlah · Dipotong · Status; aksi Detail

**Jadwalkan Potong:** (1) Jadwal — Tanggal Potong, Alasan Potong, Catatan · (2) Pilih Ternak — saring langsung + tabel bercentang. **Bar menempel di bawah:** jumlah terpilih, total bobot, Batal, Simpan Jadwal.

**Detail batch:** stepper 4 langkah · 4 stat (Jumlah, Dipotong, Karkas Tercatat, Total Bobot Karkas) · kartu Informasi Batch + Ringkasan Hasil Potong · tabel Daftar Ternak. **Modal:** Hasil Potong, Batalkan, Selesaikan, Kembalikan ke Kandang, Tutup sebagai Reject.

### 8.2 Karkas — `carcasses.index`

*Stok karkas per ternak — eartag asal, bobot hidup, bobot karkas, lokasi penyimpanan.*

1. **Stat (3):** Karkas di Stok (ekor) · Bobot Karkas di Stok (kg) · Belum Masuk Cold Storage (karkas segar)
2. **Filter:** cari eartag, tanggal, status stok
3. **Toolbar:** "n karkas dipilih" · tombol **Cetak Label Karkas**
4. **Tabel:** Pilih · Eartag Asal · Tanggal Potong · Bobot Hidup · Bobot Karkas · Status Stok · Lokasi Penyimpanan (tanpa aksi baris; eartag adalah tautan ke detail)

**Cetak label:** halaman konfirmasi (alasan cetak ulang), lalu lembar label 60×40 mm, 3 per baris: QR, kode, bobot, grade, barcode.

**Detail karkas:** 3 kolom — kartu Karkas (QR, bobot besar, yield) · Asal/Riwayat · LOT yang Memuat Karkas Ini · tabel Riwayat Cetak Label.

### 8.3 Cold Storage — `storages.index`

*Kapasitas dan stok per gudang dingin.*

**Aksi header:** **[Primary] Penerimaan Manual**

1. **Stat (4):** Kapasitas Total (kg) · Stok Saat Ini (Utilisasi %) · LOT Berstok · Hampir Kedaluwarsa (Sudah Kedaluwarsa n)
2. **Dua pemberitahuan bersyarat:** karkas segar menunggu diterima (tautan per batch) · LOT berstok belum punya lokasi
3. **Filter:** cari kode/nama gudang, tipe
4. **Grid kartu gudang (1/2/3 kolom):** nama, kode · tipe · jumlah lokasi, badge status; stok/kapasitas kg, utilisasi %, bar kapasitas (hijau; amber ≥ 75%; merah ≥ 90%); 3 angka kecil (LOT, Hampir Kedaluwarsa, Sudah Kedaluwarsa); pagination di bawah grid

**Detail gudang:** 4 stat (Kapasitas, Stok, Utilisasi, LOT Berstok) · filter · satu kartu per zona berisi petak lokasi (kode, rak · bin, bar isi, tautan LOT).

### 8.4 Produk Daging Potong — `lots.index?type=meat`

*Stok produk cold storage (daging, karkas, kepala, kaki) — urutan FEFO/FIFO, kedaluwarsa, dan umur stok.*

**Aksi header:** Excel · CSV · **[Primary] Penerimaan Manual**

1. **Baris 1fr / 1fr:** stat (Jumlah Total, Total Berat kg) | kartu **Umur Stok** (4 kelompok: 0–7, 8–30, 31–90, > 90 hari; kg + jumlah LOT)
2. **Filter:** cari LOT/produk, tanggal, produk, gudang, status, kondisi stok, urutan
3. **Tab urutan pengambilan** (di dalam kartu tabel): FEFO · FIFO · Terbaru
4. **Tabel LOT:** # · LOT · Produk · Lokasi Rak · Jumlah · Berat · Produksi · Diterima · Kedaluwarsa · Sisa Hari · Umur Stok · Status
   - Baris kedaluwarsa berlatar merah, hampir kedaluwarsa amber; aksi Detail · Trace

**Form Penerimaan Manual:** satu seksi — Produk, Jumlah, Berat, Tanggal Terima, Tanggal Kedaluwarsa, Lokasi, HPP per kg, Catatan.

**Detail LOT:** header (TRACE, Label QR, Pindah Lokasi, Proses, Penyesuaian Stok) · 4 stat (Stok Berat, Kedaluwarsa, Umur Stok, Nilai Stok) · kartu Detail LOT (QR) + Sumber: Karkas/Ternak · tabel Kartu Stok · tabel Pengiriman.

---

## 9. Penjualan

Sembilan halaman. **Sales Order** adalah satu-satunya pintu input; dokumen lain terbentuk otomatis dan halamannya untuk mencari, melihat, mencetak.

**Alur dokumen:** Sales Order → Nota Timbang → Invoice → Kwitansi → Surat Jalan → Pengiriman → Selesai.

### 9.1 Customer — `customers.index`

*Data pelanggan dan piutang berjalan.*

**Aksi header:** **[Primary] Tambah Customer**

1. **Stat (2 dari grid 4):** Jumlah Customer · Total Piutang Berjalan
2. **Filter:** cari nama/telepon, tipe, status
3. **Tabel:** Nama Customer · Jenis · Kontak · Piutang · Status; aksi Detail · Ubah

**Form:** satu seksi Data Customer, 2 kolom (10 field).

**Detail:** 3 stat (Total Pembelian, Total Dibayar, Piutang Berjalan) · kartu Profil (1/3) + kartu bertab (2/3): Riwayat Invoice, Sales Order, Pembayaran, Pengiriman.

### 9.2 Sales Order — `sales-orders.index`

*Satu pintu semua penjualan: ternak hidup, daging, karkas, kepala & kaki, jasa aqiqah, pupuk.*

**Aksi header:** **[Primary] Buat Sales Order**

1. **Filter (tanpa kartu stat):** cari nomor/customer/PO, tanggal, status, customer, jenis penjualan
2. **Tabel (desktop):** No. SO · Tanggal · Nama Customer · PO/Jenis · Harga · Ekor/Qty · Bobot (kg) · Total · Dokumen · Status; aksi Detail · Ubah
   - Kaki: Total n sales order (sesuai filter) + qty, bobot, total
   - **HP:** kartu berisi No. SO + badge, customer, tanggal · PO, ekor · kg + total

**Form Buat/Ubah**

1. Seksi Informasi Utama
2. **Kartu pemilih item bertab:** Hewan Hidup · Tempel Eartag · Daging Potong · Karkas · Produk Cold Storage · Jasa Aqiqah & Pupuk · Paket · Lainnya
3. Kartu keranjang: 5 angka ringkas + tabel item
4. Seksi Biaya Pengiriman & Chiller
5. Tombol: **Submit Sales Order**, Simpan & Ajukan, Simpan sebagai Draft, Batal

**Detail:** 4 stat (Jumlah Ekor/Qty, Total Bobot, Harga, Total Order) · kiri: Informasi + **Alur Dokumen** · kanan (2/3): Item Pesanan.

### 9.3 Jasa Aqiqah & Pupuk — `service-sales.index`

*Ringkasan order jasa potong aqiqah dan pupuk — order baru dibuat lewat Sales Order.*

**Aksi header:** **[Primary] Order Jasa Aqiqah / Order Pupuk** · Laporan

1. **Stat (3):** Aqiqah Bulan Ini · Pupuk Bulan Ini · Total (sesuai filter). Jumlah memakai satuan yang tersimpan di order (`100 karung · 50 plastik PE`); kartu Jumlah Order dihapus (Des 2026), angkanya ada di kaki tabel: `Total {n} order (sesuai filter) · {jumlah} {satuan}`. Tombol header **Atur Jasa & Satuan** membuka Master Data bagi yang boleh mengubahnya
2. **Tab:** Jasa Aqiqah · Pupuk
3. **Filter:** cari no. SO/customer, tanggal, customer
4. **Tabel (per baris item SO):** No. SO · Tanggal · Nama Customer · Item · Jumlah · Harga · Subtotal · Status · Invoice (tanpa aksi baris); kartu tambahan bersyarat: Riwayat Sebelum Digabung ke Sales Order

**Dokumen NOTA:** kop · meta · stempel · info 2 kolom · tabel + Total · Terbilang, bank, Catatan · tanda tangan.

### 9.4 Nota Timbang — `weighing-notes.index`

*Dibuat otomatis saat sales order di-submit — cari, lihat, cetak, unduh PDF.*

1. **Filter:** cari nomor/customer/eartag, tanggal, status, customer
2. **Tabel:** No. Nota · Tanggal · Nama Customer · No. SO · Checker · Ekor · Total Bobot (kg) · Rata-rata (kg) · Status; aksi Detail · Cetak · Unduh PDF; kaki "Total n nota (sesuai filter)"

**Detail:** 3 stat (Total Ekor, Total Bobot, Rata-rata Bobot) · kartu Informasi (1/3) + Rincian Penimbangan (2/3).

**Dokumen NOTA TIMBANG:** stempel · info 2 kolom · tabel slot timbang (3 blok kolom bila > 10 ekor) · ringkasan · 3 tanda tangan.

### 9.5 Invoice — `invoices.index`

*Dibuat otomatis dari Sales Order — status pembayaran dan piutang.*

**Aksi header:** Excel · CSV

1. **Stat (4):** Jumlah Invoice · Total Tagihan · Terbayar · Sisa Piutang
2. **Filter:** cari nomor/customer/PO, tanggal, status, customer
3. **Tabel (desktop):** No. Invoice · Tanggal · Jatuh Tempo · Nama Customer · PO Customer · Ongkir · Total · Terbayar · Sisa · Status; aksi Detail · Ubah (draft) · Cetak · Unduh PDF
   - **HP:** kartu berisi kode + badge, customer, tanggal · jatuh tempo, sisa + total

**Ubah draft:** seksi Header Invoice · kartu Item (tabel bisa diedit) · Biaya Pengiriman & Chiller · Catatan + kartu Total.

**Detail:** 4 stat (Total Invoice, Terbayar, Sisa Tagihan, Jatuh Tempo) · kiri: Informasi, Dokumen Terkait · kanan: Item (total + terbilang), Lampiran Chiller, Riwayat Pembayaran.

**Dokumen INVOICE:** stempel · info 2 kolom · tabel item · Terbilang + bank + Catatan | tabel total sampai Grand Total · tanda tangan. Lampiran: rincian chiller, nota timbang.

### 9.6 Kwitansi — `receipts.index`

*Mengikuti Sales Order dan pembayaran — Belum Lunas sampai invoice dibayar penuh.*

1. **Stat (3 dari grid 4, tanpa ikon):** Jumlah Kwitansi · Total Nominal · Lunas
2. **Filter:** cari nomor/nama/invoice, tanggal, status
3. **Tabel:** No. Kwitansi · Tanggal · Diterima Dari · Untuk Pembayaran · No. Invoice · No. Pembayaran · Nominal · Dicetak · Status; aksi **Cetak · PDF (tombol teks)**

**Detail:** 4 stat (Nominal Kwitansi, Sudah Dibayar, Sisa, Dicetak) · kartu Detail Kwitansi + Referensi · Pratinjau Kwitansi selebar penuh.

**Dokumen E-KWITANSI:** kop + kontak · Telah Diterima Dari | panel Kwitansi · Untuk Pembayaran · tabel + TOTAL · Terbilang · 3 tanda tangan · Catatan.

### 9.7 Surat Jalan — `delivery-notes.index`

*Dokumen pengantar barang ke customer.*

**Aksi header:** **[Primary] Buat Surat Jalan**

1. **Filter:** cari nomor/customer/driver, tanggal, status, customer, jenis
2. **Tabel:** No. SJ · Tanggal · Nama Customer · Tujuan · Driver/Kendaraan · No. Invoice · No. Pengiriman · Item · Bobot (kg) · Status; aksi Detail · Cetak

**Form:** seksi Header Surat Jalan (13 field) · kartu Item Barang.

**Detail:** 3 stat (Jumlah Baris, Jumlah Total, Total Bobot) · kartu Informasi (1/3) + Item Barang (2/3).

**Dokumen SURAT JALAN:** stempel · info 2 kolom · tabel (versi hewan hidup atau daging) · ketentuan · 3 tanda tangan · Lampiran Detail Domba.

### 9.8 Pembayaran — `payments.index`

*Penerimaan pembayaran customer.*

**Aksi header:** Excel · CSV · **[Primary] Terima Pembayaran**

1. **Stat (2 dari grid 4):** Jumlah Transaksi · Total Diterima (yang dibatalkan tidak dihitung)
2. **Filter:** cari nomor/invoice/referensi, tanggal, metode, customer, status
3. **Tabel:** No. · Tanggal · No. Invoice · Nama Customer · Metode · Referensi · Nominal · No. Kwitansi · Status; aksi Detail · Cetak Kwitansi; kaki "Total n transaksi"

**Form Terima Pembayaran:** seksi Invoice yang Dibayar (pilih invoice + 3 kotak angka) · Detail Pembayaran (tanggal, metode, nominal, rekening, bukti).

**Detail:** 2 kartu — Detail Pembayaran | Invoice Terkait · modal Void.

### 9.9 Pengiriman — `shipments.index`

*Monitoring pengiriman berdasarkan Surat Jalan.*

**Aksi header:** Surat Jalan

1. **Stat (3):** Belum Berangkat · Dalam Perjalanan · Sudah Diterima (semua dalam satuan surat jalan)
2. **Filter:** cari no. surat jalan/customer/driver, tanggal, status, customer
3. **Tabel (satu baris per surat jalan):** No. Surat Jalan · Tanggal · Customer · Tujuan · Driver · Kendaraan · Jumlah · Status Pengiriman; aksi Berangkat / Konfirmasi Diterima / Selesai · Detail

**Detail:** stepper 4 langkah · kartu **Dikirim vs Diterima** (dengan Selisih) · kartu Informasi (1/3) + Item Pengiriman (2/3). **Modal:** Konfirmasi Diterima Customer, Batalkan Pengiriman.

---

## 10. Mitra & Keuangan

Lima halaman. Biaya dan Pendapatan menaruh ringkasan di atas tabel; Profitabilitas adalah laporan bertab.

### 10.1 Mitra — `partners.index`

*Pemilik ternak titipan/kerja sama — terpisah dari customer.*

**Aksi header:** **[Primary] Tambah Mitra**

1. **Stat (3 dari grid 4):** Jumlah Mitra · Ternak Mitra di Stok (ekor) · Total Kewajiban ke Mitra (saldo ledger semua mitra)
2. **Filter:** cari kode/nama/PIC/telepon, status, skema
3. **Tabel:** Kode · Nama Mitra · PIC/Kontak · Skema · Ternak Aktif · Kewajiban · Status; aksi Profil · Ubah

**Form:** 3 seksi — Identitas Mitra · Skema Pembayaran · Rekening Bank.

**Profil mitra:** **8 tab** — Ringkasan, Kontrak, Ternak, Biaya, Klaim, Ledger, Settlement, Riwayat. Ringkasan: 4 stat + kartu Profil Mitra + Skema & Kontrak Aktif.

### 10.2 Biaya — `costs.index`

*Seluruh biaya — manual dan otomatis dari sistem (pakan, kesehatan, pemotongan, pembelian ternak …).*

**Aksi header:** Excel · CSV · **[Primary] Input Biaya**

1. **Baris 1fr / 2fr**
   - *Total Biaya (posted, sesuai filter):* angka rupiah besar, jumlah baris · rentang tanggal, grafik kecil
   - *Rincian per Kelompok Biaya:* Kelompok · Transaksi · Total · % · Bar
2. **Filter:** cari nomor/keterangan/eartag, tanggal, kategori, kelompok, farm, kandang, mitra, supplier, status
3. **Tabel:** No. · Tanggal · Kategori · Keterangan · Alokasi · Sumber · Nominal · Status; aksi Ubah · Void (hanya biaya manual); kaki "Total posted (seluruh hasil filter)"
   - Catatan kaki: biaya *Sistem* dan periode tertutup hanya dikoreksi lewat Adjustment

**Form Input/Ubah:** seksi Data Biaya · Alokasi Biaya (opsional: Farm, Kandang, Ternak, Mitra, Produk). Modal Void Biaya.

### 10.3 Pendapatan — `revenues.index`

*Pendapatan dari transaksi penjualan dan pembayaran.*

**Aksi header:** Excel · CSV (tanpa tombol tambah: pendapatan datang dari penjualan)

1. **Baris 1fr / 1fr:** stat *Total Pendapatan (posted, sesuai filter)* | kartu *Per Kategori* (5 kategori teratas + nominal)
2. **Filter:** cari keterangan/customer/invoice, tanggal, kategori, customer, status
3. **Tabel:** Tanggal · Kategori · Keterangan · Customer · Sumber · Nominal · Status; aksi Ubah · Void (hanya data manual lama); kaki "Total posted"

### 10.4 Profitabilitas — `profitability.index`

*Pendapatan − Pembelian − Pakan − Obat − Pemotongan − Transport − Tenaga Kerja − Operasional = Profit.*

**Aksi header:** Cetak/PDF · Excel · CSV

1. **Form filter** di paling atas: Periode, tanggal (hanya Custom), Farm
2. **Stat (4):** Pendapatan · Total Biaya · Profit · Margin (profit ÷ pendapatan)
3. **Baris 1fr / 2fr**
   - *Laporan Laba Rugi:* Pendapatan 100% → 7 baris kelompok biaya dengan % → Total Biaya → Profit + margin
   - *Tren Bulanan:* batang + garis, dan donat biaya (donat disembunyikan di HP)
4. **Tab:** Profit per Kandang · Profit per Produk
5. **Tabel:** Kandang/Produk · Pendapatan · 7 kolom kelompok biaya · Total Biaya · Profit · Margin; baris Total + catatan kaki cara atribusi

### 10.5 Tutup Periode — `period-locks.index`

*Periode yang CLOSED mengunci semua transaksi bertanggal di dalamnya — koreksi hanya melalui Adjustment.*

**Aksi header:** Adjustment (N menunggu) · **[Primary] Tutup Periode**

1. **Stat (3):** Periode Ditutup (status CLOSED) · Terakhir Ditutup · Adjustment Menunggu Persetujuan
2. **Filter:** cari nama periode/catatan, status, tahun
3. **Tabel:** Periode · Rentang Tanggal · Status · Ditutup · Catatan · Dibuka Kembali; aksi Buka Kembali

**Modal:** *Tutup Periode* (Bulan, Tahun, Catatan, peringatan) · *Buka Kembali Periode* (Alasan).

---

## 11. Laporan

Dua tingkat: katalog laporan, lalu satu pola halaman yang sama untuk semua laporan.

### 11.1 Pusat Laporan — `reports.index`

*Semua laporan mendukung rentang tanggal bebas, cetak, PDF, Excel, dan CSV.*

1. **Kartu periode:** Tanggal Mulai · Tanggal Akhir · Pakai Periode
2. **Tautan cepat:** Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini
3. **Pencarian langsung** (menyaring kartu di halaman): "Cari laporan… (mis. piutang, bobot, mitra)"
4. **Seksi per grup, grid kartu laporan (1/2/3 kolom):** tiap kartu berisi ikon, judul, deskripsi
   - Ternak 11 · Operasional 12 · Pemotongan & Gudang 7 · Penjualan & Keuangan 10 · Mitra 2 · Kontrol 2
   - Total **44 laporan**; yang tidak boleh diakses disembunyikan

### 11.2 Halaman laporan — `reports.show`

**Judul/deskripsi:** {Judul laporan} / {Deskripsi laporan}

1. **Kartu filter:** Tanggal Mulai · Tanggal Akhir · filter per laporan · Tampilkan · Reset Filter
2. **Periode cepat:** Hari Ini · Minggu Ini · Bulan Ini · Tahun Ini · Semua
3. **Baris tombol keluaran:** Cetak Laporan · Download PDF · Export Excel · Export CSV · teks periode rata kanan
4. **Stat KPI ringkas** (opsional, 4 kartu)
5. **Kartu tabel data:** No + kolom dinamis per laporan
   - Tabel bergulir (maks. 70% tinggi layar); baris subtotal disorot; banner amber bila hasil dipotong
   - Kaki: baris total + teks jumlah baris; kosong: "Tidak ada data pada periode/filter ini."

---

## 12. Pengaturan

Satu menu berisi **sepuluh tab**. Baris tab tampil di atas judul halaman dan bisa digeser menyamping; menu membuka tab pertama yang boleh diakses.

**Baris tab:** Umum · Master Data · User & Roles · Hak Akses · Audit Trail · Bahasa · Nomor Dokumen · Template Dokumen · Integrasi · Sistem

### 12.1 Umum — `settings.edit`

*Identitas perusahaan pada dokumen cetak dan ambang batas operasional.*

- **Identitas Perusahaan (kop dokumen), 2 kolom:** Nama Perusahaan, Tagline, Alamat, Telepon/WhatsApp, Email, Info Rekening Pembayaran, Catatan Kaki Invoice, Logo (unggah, pratinjau, Hapus logo)
- **Parameter Operasional, 3 kolom:** Awalan Animal ID · Batas Perubahan Bobot Tidak Wajar (%) · Bobot Maksimum per Ekor (kg) · Batas Peringatan Utilisasi Kandang (%) · Kapasitas blok default · Batasi penempatan di atas kapasitas · Hampir Expired (hari) · Pajak Default Invoice (%)
- Kaki form: **Simpan Pengaturan**

### 12.2 Master Data — `master.home`

*Data referensi yang dipakai seluruh modul.*

**Seksi per grup, grid kartu tautan (1/2/4 kolom)**; tiap kartu: nama data, N data, panah.

| Grup | Isi |
|---|---|
| Lokasi | Farm, Kandang, Blok Kandang |
| Operasional | Shift Kerja, Master Tugas, Kategori Persediaan, Item Stok & Persediaan, KPI ABK |
| Kesehatan | Master Penyakit, Master Obat, Master Vaksin |
| Ternak | Ras Ternak, Grade Bobot, Jenis Hewan & Harga |
| Relasi | Supplier |
| Produk & Gudang | Produk, Jasa Aqiqah & Pupuk (jenis, satuan bebas, harga bawaan), Storage/Gudang, Lokasi Simpan (Rak/Bin) |
| Keuangan | Kategori Biaya, Kategori Pendapatan |
| Diatur di Menu Lain | Customer, Mitra, Stok & Persediaan |

**Daftar per data (satu pola untuk semua):** tombol Export Excel, Tambah {nama} · filter Cari…, Semua status · tabel kolom sesuai data, bisa diurutkan, aksi Ubah/Hapus, pagination.

**Form per data:** satu seksi Informasi Utama; kode boleh dikosongkan untuk kode otomatis.

### 12.3 User & Roles — `users.index`

*Akun pengguna, role, dan bahasa tampilannya.*

**Aksi header:** Hak Akses · **[Primary] Tambah User**

- **Filter:** cari nama/email, role, status
- **Tabel:** Nama · Email · Role · Farm · No. HP · Bahasa · Login Terakhir · Status; aksi Ubah
- **Form:** seksi Informasi Utama (Nama, Email, No. HP, Role, Farm, Bahasa, Akun aktif) · seksi Password (Password, Ulangi Password)

### 12.4 Hak Akses — `roles.index`

*Hak akses diatur per role. Setiap perubahan tercatat di audit trail.*

**Aksi header:** **[Primary] Tambah Role**

- **Grid kartu role (2/4 kolom), bukan tabel:** nama role + badge bawaan · deskripsi · kaki "N user · N hak akses" · ikon aksi Atur, Hapus
- **Atur Role:** seksi Informasi Utama (Nama Role, Deskripsi) · kartu Hak Akses dengan tombol Pilih semua, Hanya lihat, Kosongkan · **matriks 2 kolom:** Modul | deretan centang per aksi (30 baris modul)

### 12.5 Audit Trail — `audit.index`

*Siapa mengubah apa, kapan, dari mana, dan alasannya. Data audit tidak dapat diubah.*

**Aksi header:** Export Excel · Export CSV

- **Filter:** cari record/user/alasan/IP, tanggal, user, modul, aksi
- **Tabel:** Waktu · User · Aksi (badge berwarna) · Modul · Record · Perubahan (nilai lama merah dicoret → nilai baru hijau, maks. 4 field) · Alasan · IP; aksi Detail
- **Detail:** kartu daftar data 4 kolom · kartu Nilai Lama → Nilai Baru (Kolom, Nilai Lama, Nilai Baru)

### 12.6 Bahasa — `settings.language`

*Bahasa tampilan sistem. Setiap user dapat mengganti bahasa sendiri lewat tombol ID | EN di bagian atas.*

Form sempit, satu seksi **Bahasa Default**: select Bahasa Default · kotak info "Bahasa saat ini" · tombol Simpan.

### 12.7 Nomor Dokumen — `settings.numbering`

*Format penomoran dokumen penjualan. Nomor yang sudah terbit tidak berubah.*

- **Gaya Penomoran, 2 kolom:** Sederhana (`INV-2026-10-0001`) atau Formal (`IJ-0022/SI/AFB/X/2026`); Kode tetap (gaya formal)
- **Prefix per Dokumen, 3 kolom:** Invoice, Nota Timbang, Kwitansi, Surat Jalan, Sales Order; di bawah tiap field "Contoh nomor berikutnya" (pratinjau langsung); tombol Simpan

### 12.8 Template Dokumen — `settings.templates`

*Informasi yang tampil di invoice, nota timbang, kwitansi, dan surat jalan.*

- **Rekening Pembayaran (3 kolom):** Nama Bank, Nomor Rekening, Atas Nama
- **Tanda Tangan & Catatan (3 kolom):** Nama Penandatangan, Jabatan/Keterangan, Pajak Default Invoice (%), Catatan Kaki Invoice
- **Kwitansi:** Instagram, No. HP Admin, Catatan Kwitansi; 2 panel berdampingan *Penerima (Admin)* | *Mengetahui (Manajer)*, masing-masing nama, jabatan, unggah tanda tangan + pratinjau
- **Pengiriman Chiller (4 kolom):** Tarif Chiller per Km, Tarif Lembur Driver per Jam, Jam Kerja Mulai, Jam Kerja Selesai · tombol Simpan

### 12.9 Integrasi — `settings.integrations`

*Token API untuk aplikasi Android/iOS atau sistem lain.*

- **Banner hijau** setelah token dibuat: token baru ditampilkan **satu kali** untuk disalin
- **Baris 1fr / 2fr:** kartu *Buat Token API* (nama perangkat/aplikasi, tombol Buat Token, kotak Cara pakai) | tabel *Token Aktif* (Nama · User · Dibuat · Terakhir Dipakai; aksi Hapus; kosong "Belum ada token API.")

### 12.10 Sistem — `settings.system`

*Informasi teknis dan pemeliharaan.*

**Baris 1fr / 1fr:** kartu *Informasi Sistem* (daftar 2 kolom: versi aplikasi, versi API (Go), versi web (SvelteKit), Database, lingkungan, zona waktu; baris queue/cache/session dari Laravel lama **belum ada padanannya** — TODO(design)) | kartu *Data & Pemeliharaan* (jumlah baris per data utama, alert terakhir dibuat, tombol Bersihkan Cache [TODO(design): API Go belum punya cache untuk dibersihkan], catatan backup dan scheduler).

### 12.11 Backup — `settings.backup`

*Salinan database dan foto seluruh farm, disimpan di server dan Google Drive.* Diminta pemilik 31 Des 2026; tidak ada di aplikasi Laravel lama, teksnya TODO(design). Izin `system.backup`.

**Atas:** banner bila backup terakhir gagal / lebih dari 36 jam · kartu ringkasan (Terakhir berhasil, Jadwal otomatis, Google Drive, Foto tersimpan) + tombol *Backup Sekarang* · kartu *Google Drive* (langkah pemasangan, Kunci + *Buat Kunci*, Alamat web app, Password akun; setelah terpasang hanya *Ganti Tujuan*). **Bawah:** tabel *Riwayat Backup* (Waktu, Dijalankan, Status, Database, Foto, Di Server, Google Drive). Tanpa tombol unduh atau pulihkan.

### 12.12 Email — `settings.email`

*Alamat pengirim undangan, kode verifikasi, dan pemberitahuan untuk semua farm.* Diminta pemilik 31 Des 2026; tidak ada di aplikasi Laravel lama, teksnya TODO(design). Izin `system.email` (bawaan: super admin).

**Atas:** banner bila pengiriman terakhir gagal. **Kartu:** *Pengirim* (badge Belum diatur / Belum dicoba / Aktif; form Server email, Port, Username, Password email, Email pengirim, Nama pengirim, Password akun, tombol *Pakai Gmail*; setelah tersimpan hanya ringkasan + *Ubah Pengirim*) · *Email Percobaan* (Kirim ke + *Kirim Email Percobaan*) · *Keamanan Akun* (dua sakelar + Password akun; terkunci sampai email percobaan berhasil). Password email tidak pernah ditampilkan.

**Tampilan email yang dikirim** (diminta pemilik 1 Jan 2027; `afms-api/internal/modules/email/message.go`): kartu putih maks. 560px di latar merah muda pucat, garis merek di atas, logo farm di tengah, judul, isi rata tengah, tombol atau kode 6 angka di tengah, lalu catatan dan tautan cadangan.

---

## 13. Topbar & Akun

Halaman yang dibuka dari topbar, bukan dari sidebar, ditambah halaman login.

### 13.1 Scan & Trace — `scan.index`

*Scan QR/barcode atau ketik kode: eartag, RFID, Carcass ID, LOT, nomor pengiriman, batch potong.*

**Satu kolom di tengah (lebar sempit)**

1. Kartu: input besar "Ketik / scan kode…" + tombol Cari
2. Pemindai kamera: area baca, tombol Scan dengan Kamera / Tutup Kamera
3. Di bawahnya salah satu: kartu hasil (jenis, judul, QR, fakta, tombol besar **Detail** dan **Trace**), kotak amber "tidak ditemukan", atau teks petunjuk

**Hasil Trace:** tombol Cetak, Scan Lain · **kartu rantai** berupa kotak simpul berderet (bertumpuk di HP) dari Supplier/Mitra sampai Customer; simpul aktif disorot, simpul kosong bergaris putus · grid 2 kolom kartu tabel: Ternak & Asal · Riwayat Kandang & Blok · Pemotongan & Karkas · LOT Produk · Pengiriman & Customer (selebar penuh).

### 13.2 Notifikasi — `notifications.index`

*Peringatan operasional: kandang penuh, ternak sakit, kematian, selisih, invoice jatuh tempo, hampir expired, dll.*

**Aksi header:** Tandai Semua Dibaca

1. **Filter (tanpa kotak cari):** Belum dibaca/Semua · tingkat · jenis
2. **Daftar kartu notifikasi, bukan tabel:** ikon bulat tingkat (merah, amber, biru) · judul + badge jenis · pesan · waktu · kanan: ikon Buka dan Tandai dibaca · yang sudah dibaca tampil pudar · pagination

### 13.3 Pencarian — `search`

*Hasil untuk "kata kunci".*

1. **Form cari** (hanya di HP; di desktop memakai kotak cari topbar)
2. **Satu kartu per kelompok hasil:** judul "Kelompok (jumlah)" — Ternak, Customer, Invoice, Mitra, LOT, Karkas; baris dengan judul tebal berwarna aksen di kiri dan keterangan di kanan; seluruh baris adalah tautan

### 13.4 Profil & Password — `profile.edit`

- Seksi **Informasi Utama:** Nama, No. HP, Email (hanya baca), Bahasa
- Seksi **Password:** Password Saat Ini, Password Baru, Ulangi Password Baru · Kode dari Email + *Kirim Kode* (hanya bila sakelarnya menyala, §12.12) · tombol *Lupa password?* (kirim tautan atur ulang ke email akun, tanpa mengetik email) · tombol Simpan

### 13.5 Login — `login`

**Judul:** Masuk ke Sistem · **Subjudul:** Silakan masuk menggunakan akun Anda.

Halaman berdiri sendiri (tanpa kerangka aplikasi). Dua kolom: panel identitas (≥ 50%) · kolom formulir 45% (melebar sampai 50%, maks. 524px, di layar 901–1165px). Bertumpuk di ≤ 900px.

- **Kiri — identitas (gradasi mawar → marun + pola "Terasering"; tanpa foto, tanpa logo):** sapaan dua baris "Selamat datang di" / **"Alfatihah Farm"** · motto "Dikelola Amanah, Tumbuh Berkah". Pola teras = alur ladang di logo yang diperbanyak, menyapu dari kiri-bawah ke kanan-atas; sapaan berada di ruang tenang kiri-atas, di luar pola. Pola digambar sebagai SVG inline (`src/lib/login/terraces.ts`), warnanya hanya dari token `--login-*` (`src/lib/tokens.css`). Satu gerak saat halaman dibuka (terang merambat dari sudut kanan-bawah); mati bila pengguna meminta gerak dikurangi.
- **Kanan — kartu login (maks. 460px) di atas latar krem hangat:** pilihan bahasa ID | EN · judul + subjudul · pesan flash · Email · Password (tombol lihat/sembunyi) · Ingat saya · Lupa password? (membuka §13.6) · tombol **Masuk** selebar penuh · kaki: versi AFMS · nama perusahaan
- **≤ 900px:** pita identitas di atas kartu, tingginya mengikuti tinggi layar (152px sampai 30% layar): sapaan di kiri-atas, teras naik dari dasar pita ke kanan. Di HP kartu menempel pita; di tablet potret kartu dipusatkan di sisa ruang. HP mendatar: pita dipadatkan (120px).

> **Diubah 15 Des 2026** (keputusan pemilik produk): logo, tagline, 4 petak fitur, dan foto peternakan di panel kiri diganti gradasi + pola dan sapaan "Selamat datang di Alfatihah Farm". Ini satu-satunya latar bergradasi + berpola di web; halaman lain tetap flat (§1).
> `TODO(design)`: Splash/Login Android memakai pola kisi bintang delapan di atas latar putih (`../docs/spec/rinci/01-umum-auth.md`). Motif login web (teras) berbeda dari itu — putuskan apakah keduanya perlu disamakan.

### 13.6 Lupa Password — `password.request`

Diminta pemilik 31 Des 2026, teksnya TODO(design). Kartu tunggal di tengah (maks. 460px, `ui/AuthCard.svelte`, sama dengan Atur Kata Sandi): Email + *Kirim Tautan*. Pesan setelah kirim selalu sama, terdaftar atau tidak.

### 13.7 Verifikasi & Buat Password Baru — `account.verify`

Diminta pemilik 31 Des 2026, teksnya TODO(design). Muncul setelah login bila password dibuatkan admin dan sakelar §12.12 menyala; halaman lain tertutup sampai selesai. Kartu yang sama: Kode dari Email + *Kirim Kode* (hitung mundur 60 detik), Password Baru, Ulangi Password Baru · *Simpan dan Masuk* · *Keluar*.

---

## 14. Temuan & Inkonsistensi

Catatan dari pembacaan kode yang layak dirapikan saat desain disempurnakan.

| # | Area | Temuan | Saran |
|---|---|---|---|
| 1 | Kematian | Judul halaman "Kematian Ternak" ≠ label menu "Kematian" | Samakan judul dan label |
| 2 | Data Kandang | Judul "Kandang" ≠ label menu "Data Kandang" | Samakan |
| 3 | Performa ABK | Judul "Dashboard Performa Tim Kandang" ≠ label menu | Samakan |
| 4 | Stat grid | Beberapa halaman memakai grid 4 kolom tetapi hanya mengisi 2–3 kartu (Serah Terima, Customer, Kwitansi, Pembayaran, Mitra) | Sesuaikan jumlah kolom dengan jumlah kartu |
| 5 | Sales Order | Tidak ada kartu stat di halaman daftar, berbeda dari Invoice/Pembayaran | Pertimbangkan 3–4 stat ringkas |
| 6 | Produk Daging Potong | Parameter `type=meat` dari menu tidak dipakai controller tetapi dihitung sebagai filter aktif, sehingga tombol **Reset** selalu tampil | Jangan hitung `type` sebagai filter aktif |
| 7 | Filter | Pola filter beragam: di luar kartu (mayoritas), di dalam kartu (Penimbangan, Stok, Pakan), tanpa kotak cari (Pakan, Notifikasi, Performa) | Tetapkan satu pola, kecualikan dengan alasan jelas |
| 8 | Pendapatan | Tidak ada tombol tambah (disengaja: datang dari penjualan) | Tambahkan teks bantu di subjudul agar tidak dikira hilang |

---

*Sumber: komposisi halaman dibaca dari file Blade aplikasi AFMS lama (Laravel), kini diganti Go + SvelteKit. Cocokkan kembali dengan aplikasi lama sebelum dipakai sebagai acuan final.*
