# 01 · Layar Umum, Login, Akun, Notifikasi, Pencarian, Scan QR, Penampil Dokumen

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`12-login-umum`](../screens/12-login-umum.md) · [`14-pencarian-notifikasi`](../screens/14-pencarian-notifikasi.md) · [`15-akun`](../screens/15-akun.md) · [`37-penampil-dokumen`](../screens/37-penampil-dokumen.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-001** Splash · **AFMS-002** Login · **AFMS-013** Sheet Pilih Farm · **AFMS-014** Status Umum · **AFMS-905** Tentang & Bantuan · **AFMS-901–904** Akun, Ubah Profil, Ubah Password, Bahasa · **AFMS-012** Notifikasi · **AFMS-011** Pencarian · **AFMS-009/010** Scan QR & Hasil Scan · **AFMS-015** Penampil Dokumen.

Ukuran dalam `dp`/`sp` dari artboard 390 × 844. Token merujuk ke `../DESIGN.md`.

---

## Pola bersama modul ini

**App bar layar dalam** (dipakai hampir semua layar non-tab): latar putih, garis bawah `#E5E7EB`, padding atas 48 (status bar), baris tinggi 56, padding kiri 6 / kanan 16. Tombol **Kembali** 44 × 44 (ikon panah kiri 24, `#1F2937`), lalu judul 20/28 SemiBold. Tidak ada elevasi/bayangan.

**Bilah aksi bawah** (form): latar putih, garis atas `#E5E7EB`, padding `12 16 46` (46 = 12 + safe area; di Android pakai inset navigasi), berisi tombol utama lebar penuh tinggi 48.

**Field form**: label 13/18 Medium `#374151` → jarak 6 → input tinggi 48, radius 12, border 1 `#8A92A0`, teks 15/20, padding horizontal 14. Jarak antarfield 16. Keterangan `(opsional)` di label: Regular `#6B7280`.
- Fokus: outline 2 `#B84A62`.
- Salah: border **2** `#B91C1C` + pesan 13/18 `#B91C1C` di bawah field.
- Terkunci/readonly: latar `#F3F4F6`, border `#D1D5DB`, teks `#4B5563`, ikon gembok 20 di kanan.
- Bantuan: 13/18 `#4B5563`.

**Toast sukses (inline)**: mengambang 16 dari tepi, di atas bilah aksi; min-tinggi 48, radius 12, latar `#ECFDF5`, border `#A7F3D0`, teks `#047857` 14/20 SemiBold, ikon centang-lingkaran 20.

**Bottom sheet**: scrim `rgba(17,24,39,0.5)`; sheet putih radius atas 20, padding `8 16 50`; handle 36 × 4 `#D1D5DB`; baris judul tinggi 48 (judul 18/24 SemiBold + tombol ✕ 44).

**Opsi radio berbentuk kartu** (Pilih Farm, Bahasa): min-tinggi 56–64, radius 14, padding `8–10 14`.
- Terpilih: border `#B84A62`, latar `#FDF5F7`. Tidak terpilih: border `#D1D5DB`, latar putih.
- Indikator radio 22: terpilih = cincin 7 `#B84A62` isi putih; tidak = cincin 2 `#8A92A0`.

**Keadaan kosong standar**: rata tengah, margin atas 72–96; ikon garis 48 `#6B7280` (stroke 1.4); judul 16/22 SemiBold; isi 14/20 `#4B5563` maks-lebar 280; opsional tombol outline tinggi 48.

---

## AFMS-001 · Splash

- Artboard: `Splash`.
- Latar putih dengan **pola kisi bintang delapan** (tile 64 × 64, garis `#B84A62` opasitas 9% dan 6%) yang dipudarkan ke putih di tengah oleh gradien radial elips.
- Pada y = 300: logo **Alfatihah Farm** 280 × 106 — `AfmsLogo`, berkas `../assets/logo/logo-horizontal-2-baris-rapat.png` (aturan pakai: `../DESIGN.md` §13; jangan digambar ulang) → `Sistem Manajemen Farm` (14/20 `#4B5563`) → slogan `Dikelola Amanah, Tumbuh Berkah` (13/18 Medium **Italic** `#99394E`). Gap 8.
- 40 di bawahnya: spinner 20 (lingkaran `#B84A62` 25% + busur `#B84A62`, putaran 0,9 dtk linear) + teks `Menyiapkan aplikasi…` (13/18 `#4B5563`).
- Kaki, 50 dari bawah: `AFMS Mobile v1.0.0` (12/16 `#6B7280`) — ambil dari `BuildConfig.VERSION_NAME`.
- Alur: cek sesi tersimpan → ada & valid: Beranda sesuai peran; tidak: AFMS-002 Login; versi tidak didukung: AFMS-014 `perbarui`; pemeliharaan: AFMS-014 `pemeliharaan`.

---

## AFMS-002 · Login

- Artboard: `Desain-Awal-Main` (normal; di kanvas lama bernama `Main` — di kanvas terbaru nama `Main` dipakai layar Pendapatan), `Login-Memproses`, `Login-Salah-401`, `Login-Nonaktif-403`, `Login-Dibatasi-429`.
- State `keadaan` = `normal | memproses | salah | nonaktif | dibatasi`.

### Struktur

1. **Kepala** tinggi 268, latar putih + pola kisi yang sama dengan Splash, padding `56 24 0`, rata tengah, gap 6: logo 280 × 106 (`AfmsLogo`, berkas yang sama dengan Splash) → `Sistem Manajemen Farm` (14/20 `#4B5563`) → garis aksen 40 × 2 `#CF6379` (margin atas 10) → slogan italic `Dikelola Amanah, Tumbuh Berkah`.
2. **Panel form** mengisi sisa layar: latar `#FBF7F2`, garis atas `#EDE4D8`, **radius atas 28**, padding `28 24 34`.
   - Judul `Assalamu'alaikum` (20/28 SemiBold), sub `Silakan masuk menggunakan akun Anda.` (14/20 `#5B6472`).
   - Form (margin atas 24, gap 16):
     - **Email** — ikon amplop 20 di kiri (`#5B6472`, padding kiri input 44), placeholder `Email Anda`, keyboard email.
     - **Password** — ikon gembok kiri, placeholder `Password Anda`, tombol mata 44 × 44 di kanan (`Tampilkan password` / `Sembunyikan password`).
     - **Banner galat** (hanya satu, sesuai state) — lihat tabel.
     - Tombol **`Masuk`** tinggi 48, radius 12, margin atas 8.
   - `Lupa password? Hubungi admin farm.` (13/18, bagian kedua Medium `#1F2937`), margin atas 16, rata tengah. Tidak ada alur reset mandiri.
   - Kaki (menempel bawah): pemilih bahasa `ID | EN` (tombol min 44 × 44; aktif: `#99394E` SemiBold bergaris bawah; nonaktif `#4B5563` Medium; pemisah 1 × 14 `#D1D5DB`) lalu `AFMS Mobile v1.0.0`.

### State

| State | Pemicu | Field | Tombol | Banner |
|---|---|---|---|---|
| `normal` | awal | kosong, aktif | `Masuk`, latar `#B84A62` | – |
| `memproses` | setelah submit | dinonaktifkan, latar `#F3F4F6` | spinner putih 18 + `Memproses…`, latar `#99394E`, nonaktif | – |
| `salah` | HTTP **401** | email tetap terisi, password dikosongkan | `Masuk` | bahaya: **`Email atau password salah`** / `Periksa kembali, lalu coba lagi.` |
| `nonaktif` | HTTP **403** | sama | `Masuk` | bahaya (ikon lingkaran-coret): **`Akun Anda nonaktif`** / `Hubungi admin farm untuk mengaktifkannya.` |
| `dibatasi` | HTTP **429** | sama | nonaktif: latar `#E5E7EB`, teks `#6B7280` | peringatan (ikon jam): **`Terlalu banyak percobaan`** / `Tunggu 1 menit, lalu coba lagi.` |

Banner galat: radius 12, padding `12 14`, ikon 18, judul SemiBold 13/18 + isi 13/18.
- Bahaya: latar `#FEF2F2`, border `#FECACA`, judul `#B91C1C`, isi `#7F1D1D`.
- Peringatan: latar `#FFFBEB`, border `#FDE68A`, judul `#B45309`, isi `#78350F`.

Saat `dibatasi`, aktifkan lagi tombol setelah jeda dari server (header `Retry-After` bila ada; bawaan 60 detik). Setelah sukses: simpan token dengan aman (EncryptedSharedPreferences/DataStore terenkripsi), muat profil + izin, lalu ke Beranda sesuai peran.

---

## AFMS-013 · Sheet Pilih Farm

- Artboard: `Pilih-Farm`. Dibuka dari chip farm di header Beranda.
- Bottom sheet berjudul `Pilih Farm`; daftar opsi radio-kartu (gap 8), min-tinggi 64: kotak ikon pin 36 radius 10, nama farm 15/20 SemiBold, keterangan 13/18 `#4B5563`.
  - Terpilih: kotak ikon `#F9E5EA`/`#99394E`, keterangan `Farm aktif`, centang 24 `#99394E` di kanan. Contoh: `Alfatihah Farm Boyolali`.
  - Lainnya: kotak ikon `#F3F4F6`/`#374151`. Artboard memakai placeholder `[NAMA FARM KEDUA]` / `[LOKASI]` — isi dari API, **jangan mengarang nama farm**.
- Catatan kaki: `Beranda dan semua daftar akan menampilkan data farm yang dipilih.`
- Memilih farm → tutup sheet, simpan pilihan, muat ulang data semua layar.

---

## AFMS-014 · Status Umum (layar penuh)

- Artboard: `Status-Umum` (tanpa koneksi), `Status-Server`, `Status-Sesi`, `Status-Akses`, `Status-Tidak-Ditemukan`, `Status-Perbarui`, `Status-Pemeliharaan`.
- Satu composable `StatusScreen(varian)`; isi rata tengah vertikal, padding horizontal 32: lingkaran 96 latar `#F9E5EA` berisi ikon garis 44 `#99394E` → judul 20/28 SemiBold (margin atas 24) → pesan 15/22 `#4B5563` maks-lebar 300 (margin atas 8) → tombol utama lebar penuh tinggi 48 (margin atas 28).

| Varian | Ikon | Judul | Pesan | Tombol | Aksi tombol |
|---|---|---|---|---|---|
| `tanpa-koneksi` | wifi dicoret | `Tidak ada koneksi internet` | `Periksa Wi-Fi atau data seluler Anda, lalu coba lagi.` | `Coba lagi` | ulangi permintaan |
| `server` | server | `Server tidak dapat dihubungi` | `Aplikasi belum bisa terhubung ke server. Coba lagi beberapa saat lagi.` | `Coba lagi` | ulangi permintaan |
| `sesi` | jam | `Sesi Anda berakhir` | `Demi keamanan, silakan masuk kembali untuk melanjutkan.` | `Masuk kembali` | hapus sesi → Login |
| `akses` | gembok | `Anda tidak memiliki akses` | `Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.` | `Kembali ke Beranda` | ke Beranda |
| `tidak-ditemukan` | cari-silang | `Data tidak ditemukan` | `Data yang Anda buka mungkin sudah dihapus atau dipindahkan.` | `Kembali ke Beranda` | ke Beranda |
| `perbarui` | unduh | `Aplikasi perlu diperbarui` | `Versi ini sudah tidak didukung. Perbarui aplikasi untuk melanjutkan.` | `Perbarui aplikasi` | buka Play Store |
| `pemeliharaan` | penggeser | `Sedang pemeliharaan` | `Sistem sedang diperbarui. Silakan coba lagi nanti.` | `Coba lagi` | ulangi permintaan |

Pemetaan yang disarankan: tanpa jaringan → `tanpa-koneksi`; timeout/5xx → `server`; 401 di luar login → `sesi`; 403 → `akses`; 404 → `tidak-ditemukan`; 426 → `perbarui`; 503 → `pemeliharaan`.

---

## AFMS-905 · Tentang & Bantuan

- Artboard: `Tentang`. App bar `Tentang & Bantuan`. Isi padding `16 16 50`, gap 12.
1. Kartu logo (padding `24 16 20`, rata tengah): logo 232 × 88 (`AfmsLogo`, `../assets/logo/logo-horizontal-2-baris-rapat.png`; kartu harus putih — `../DESIGN.md` §13.3) + `Sistem Manajemen Farm`.
2. Seksi **Aplikasi** — baris kunci–nilai: `Versi aplikasi` → `1.0.0`; `Versi server` → `1.9.0`; `Alamat server` → `farmm.my.id`. (Ambil dari build config dan endpoint info server.)
3. Seksi **Bantuan** — baris bernavigasi (kotak ikon 36 latar `#F3F4F6` ikon `#374151`, teks 15/20 Medium):
   - `Hubungi admin farm` + subteks kontak. Artboard memakai placeholder `[KONTAK ADMIN FARM]` → isi dari konfigurasi/API. Chevron kanan.
   - `Kebijakan Privasi` + ikon tautan-keluar → buka di browser.
4. Kaki: `© 2026 Alfatihah Farm Boyolali` (12/16 `#6B7280`, rata tengah).

---

## AFMS-901 · Akun

- Artboard: `Akun` (Farm Manager), `Akun-ABK`, `Akun-Keluar` (dialog), `Akun-Bahasa` (sheet).
- Tab bottom nav **Akun** aktif (slot ke-4: `Tugas` untuk ABK, selain itu `Laporan`).
- State `lapisan` = `none | keluar | bahasa`.

### Struktur

1. Header putih: judul `Akun` (padding `56 16 12`).
2. **Kartu profil** (padding 14, gap 14): avatar inisial lingkaran 56 (latar `#F9E5EA`, teks `#99394E` 20/24 SemiBold); nama 17/22 SemiBold; `Peran · Alfatihah Farm Boyolali` 13/18 `#4B5563`; email 13/18 `#6B7280`.
3. Kartu menu 1 (baris min-tinggi 56, kotak ikon 36, teks 15/20 Medium, chevron): `Ubah Profil` → AFMS-902 · `Ubah Password` → AFMS-903.
4. Kartu menu 2: `Bahasa` (nilai di kanan 13/18 `#6B7280`: `Indonesia` / `English`) → sheet AFMS-904 · `Notifikasi` (lencana jumlah belum dibaca: latar `#B84A62`, teks putih 12 Bold) → AFMS-012.
5. Kartu menu 3: `Tentang & Bantuan` → AFMS-905 · `Kelola di Web` (buka web admin) — **disembunyikan untuk ABK**.
6. Tombol **`Keluar`** outline bahaya: tinggi 48, border & teks `#B91C1C`, ikon keluar 20, margin atas 8.
7. `AFMS Mobile v1.0.0`.

Label peran & data contoh:

| Peran | Nama | Inisial | Label | Email contoh | Kelola di Web |
|---|---|---|---|---|:-:|
| farm-manager | Dian Prasetyo | DP | Farm Manager | dian@alfatihahfarm.test | ✓ |
| abk | Agus Setiawan | AS | ABK / Anak Kandang | agus@alfatihahfarm.test | – |
| finance | Sarah Wulandari | SW | Finance / Admin | sarah@alfatihahfarm.test | ✓ |
| super-admin | Ahmad Fauzi | AF | Super Admin | ahmad@alfatihahfarm.test | ✓ |

(Nama dan email di atas adalah data contoh desain berdomain `.test`, bukan data nyata.)

### Dialog Konfirmasi Keluar

Dialog tengah (margin kiri/kanan 24, radius 20, padding 20): judul `Keluar dari akun?` (18/24 SemiBold); isi `Anda perlu masuk lagi untuk memakai aplikasi di perangkat ini.` (14/20 `#4B5563`); dua tombol sama lebar tinggi 48, gap 12: `Batal` (outline `#8A92A0`) dan `Keluar` (latar `#B91C1C`, teks putih). `Keluar` → hapus sesi → Login.

### AFMS-904 · Sheet Bahasa

Bottom sheet `Bahasa`, dua opsi radio-kartu min-tinggi 56: `Bahasa Indonesia`, `English`. Catatan: `Bahasa langsung berganti setelah dipilih.` Memilih → terapkan locale (per-app language), tutup sheet.

---

## AFMS-902 · Ubah Profil

- Artboard: `Ubah-Profil`, `Ubah-Profil-Salah` (nama kosong), `Ubah-Profil-Berhasil`.
- State `keadaan` = `normal | salah | menyimpan | berhasil`.

| Field | Jenis | Wajib | Aturan / pesan |
|---|---|:-:|---|
| Nama lengkap | teks | ✓ | kosong → `Nama wajib diisi.` |
| Telepon `(opsional)` | telepon | – | placeholder `Contoh: 0812 0000 1234` |
| Email | readonly + gembok | – | bantuan `Email hanya bisa diubah oleh admin.` |

Bilah aksi: tombol `Simpan`; saat menyimpan → `Menyimpan…`, latar `#99394E`, field dinonaktifkan. Berhasil → toast `Profil diperbarui.`

---

## AFMS-903 · Ubah Password

- Artboard: `Ubah-Password`, `Ubah-Password-Terisi`, `Ubah-Password-Salah`.
- State `keadaan` = `normal | terisi | salah | berhasil`.

| Field | Aturan | Pesan salah |
|---|---|---|
| Password saat ini | wajib | kosong: `Password saat ini wajib diisi.` · ditolak server: `Password saat ini salah.` |
| Password baru | min. 8 karakter | `Password minimal 8 karakter.` |
| Ulangi password baru | harus sama | `Ulangi password tidak sama.` |

Tiap field punya tombol mata 44 × 44 (ikon mata; tambah garis coret saat teks terlihat).

**Meter kekuatan** (muncul begitu Password baru terisi): 4 segmen tinggi 6 radius 3 gap 4 + label 13/18 SemiBold di kanan.
- Skor: +1 panjang ≥ 8; +1 ada huruf kecil **dan** besar; +1 ada angka; +1 ada simbol. Bila panjang < 8, skor dibatasi maksimal 1.
- Skor ≥ 3 → `Kuat` `#047857`; skor 2 → `Sedang` `#B45309`; lainnya → `Lemah` `#B91C1C`.
- Segmen ke-n berwarna tingkat bila skor ≥ n (segmen 1 selalu berwarna begitu ada isi); sisanya `#E5E7EB`.

Bantuan tetap di bawah Password baru: `Minimal 8 karakter. Lebih kuat bila memakai huruf besar, angka, dan simbol.`
Tombol `Simpan Password`. Berhasil → kosongkan field + toast `Password berhasil diganti.`

---

## AFMS-012 · Notifikasi

- Artboard: `Notifikasi` (interaktif · Super Admin), `Notifikasi-Penuh`, `Notifikasi-ABK` (tanpa gaji, invoice, rupiah), `Notifikasi-Belum-Dibaca`, `Notifikasi-Kosong`.
- State `keadaan` = `normal | belum | kosong`; `peran` menentukan isi.

### Struktur

1. App bar `Notifikasi`; di bawah judul (padding kiri 10): chip saring `Semua` dan `Belum dibaca · N` (chip tinggi 36 radius 18, gaya aktif/nonaktif sama seperti chip periode) dan di kanan tombol teks **`Tandai semua dibaca`** (13/18 SemiBold `#99394E`; `#6B7280` + nonaktif bila N = 0).
2. Daftar dikelompokkan per hari — judul seksi: `Hari ini`, `Kemarin`, `Minggu ini` (jarak antarseksi 20).
3. **Baris notifikasi** min-tinggi 72, padding `12 12 12 14`, rata atas:
   - Kotak ikon 36 radius 10 berwarna tingkat.
   - Judul 15/20 (SemiBold bila belum dibaca, Medium bila sudah) + waktu di kanan 12/20 `#6B7280` (`13.00` untuk hari ini/kemarin, `10 Nov` untuk lebih lama).
   - Pesan 13/18 `#4B5563`.
   - Label tingkat 12/16 SemiBold berwarna tingkat (margin atas 4).
   - **Belum dibaca**: latar baris `#FDF5F7` + titik 8 `#B84A62` di kanan atas.
   - Ketuk → tandai dibaca dan buka layar terkait.

| Tingkat | Label | Warna | Latar ikon | Ikon |
|---|---|---|---|---|
| penting | `Penting` | `#B91C1C` | `#FEF2F2` | segitiga seru |
| peringatan | `Peringatan` | `#B45309` | `#FFFBEB` | lingkaran seru |
| info | `Info` | `#0369A1` | `#F0F9FF` | lingkaran i |

### Jenis notifikasi dan izin

| Izin | Judul contoh | Pesan contoh | Tujuan |
|---|---|---|---|
| `invoice.view` | `Invoice jatuh tempo: INV-2026-10-0019` | `Aqiqah Berkah · sisa Rp 5.600.000 · terlambat 7 hari.` | AFMS-510 |
| `weighing.view` | `Bobot tidak wajar: DMB-0142` | `Bobot berubah dari 38,5 kg menjadi 31,0 kg. Mohon verifikasi.` | AFMS-102 tab Bobot |
| `health.view` | `Ternak sakit: DMB-0143` | `Gejala: nafsu makan turun.` | AFMS-111 |
| `feed.view` | `Stok pakan menipis: CF` | `Stok 300 kg di bawah minimum 500 kg.` | AFMS-302 |
| `variance.view` | `Variance Serah Terima Shift: Kandang 2` | `Expected vs actual berbeda 1 ekor.` | AFMS-209 |
| `farm.view` | `Kandang hampir penuh: Kandang 1` | `Populasi 49 dari kapasitas 60 (82 %).` | AFMS-202 |
| `mortality.view` | `Kematian ternak: DMB-0098` (penting) | `Penyebab: kembung. Estimasi kerugian Rp 2.400.000.` | AFMS-119 |

**Aturan rupiah**: bagian `Estimasi kerugian Rp …` hanya tampil bila pengguna punya `finance.view`. Untuk ABK pesan menjadi `Penyebab: kembung.` saja, dan notifikasi invoice/gaji tidak muncul sama sekali.

### Keadaan kosong

- Saring `Belum dibaca` tetapi semua sudah dibaca: ikon centang-lingkaran, `Semua sudah dibaca`, `Tidak ada notifikasi yang belum dibaca.`, tombol outline `Lihat semua notifikasi`.
- Tidak ada notifikasi sama sekali: ikon lonceng, `Belum ada notifikasi`, `Peringatan dari sistem, seperti stok menipis atau invoice jatuh tempo, akan muncul di sini.`

---

## AFMS-011 · Pencarian (global)

- Artboard: `Pencarian` (awal), `Pencarian-Hasil` (Farm Manager), `Pencarian-Finance`, `Pencarian-ABK`, `Pencarian-Nama`, `Pencarian-Kosong`.
- App bar berisi tombol Kembali + kolom cari yang **langsung fokus**: tinggi 44, radius 12, **border 2 `#B84A62`**, ikon kaca pembesar kiri, tombol ✕ bila ada teks. Placeholder: `Cari eartag, nama, atau nomor…` (ABK: `Cari eartag…`).

### Cakupan per peran

| Peran | Grup yang dicari (urutan tampil) |
|---|---|
| farm-manager | Ternak, Customer, Mitra, Produk Daging Potong, Karkas |
| abk | Ternak |
| finance | Ternak, Customer, Invoice, Mitra, Produk Daging Potong |
| super-admin | Ternak, Customer, Invoice, Mitra, Produk Daging Potong, Karkas |

### State

1. **Awal** (kurang dari 2 karakter):
   - Tepat 1 karakter → petunjuk `Ketik minimal 2 huruf atau angka.`
   - **Pencarian Terakhir** + tombol teks `Hapus`: kartu daftar, baris min-tinggi 52 (ikon jam, kata kunci 15/20, ikon panah-isi kiri atas). Ketuk → isi kolom cari. Simpan riwayat lokal per pengguna.
   - Catatan kaki: `Mencari di: Ternak, Customer, Mitra, Produk Daging Potong, Karkas.` (mengikuti cakupan peran).
2. **Hasil** (≥ 2 karakter, ada hasil): ringkasan `7 hasil untuk “014”` (13/18 `#4B5563`), lalu per grup: judul seksi + jumlah `N hasil` di kanan (12/16 `#6B7280`), kartu daftar dengan baris min-tinggi 60 (judul 15/20 SemiBold tabular, keterangan 13/18 `#4B5563`, lencana status opsional, chevron).
   - Ternak: judul eartag `DMB-0142`, keterangan `AF-DMB-000142 · Jantan · Garut`, lencana `Aktif` (sukses) / `Terjual Hidup` (netral `#F3F4F6`/`#374151`) / `Mati` (bahaya). → AFMS-102.
   - Customer: nama, keterangan jenis (`Corporate` / `Reseller` / `Retail`). → AFMS-502.
   - Invoice: nomor, `Customer · Rp nominal`. → AFMS-510.
   - Mitra: nama, `Mitra`.
   - Produk Daging Potong: nama produk, `No. 00014 · Chiller 1 · 18,4 kg`. → AFMS-412.
   - Karkas: `KARKAS-2026-11-0014`, `21,6 kg · Grade A`. → AFMS-406.
3. **Kosong**: ikon cari-minus 48; `Tidak ditemukan`; `Tidak ada hasil untuk “{query}”. Periksa ejaannya, atau coba kata lain. Pencarian mencakup {cakupan}.`

Pencarian dijalankan ke server dengan debounce (± 300 ms) dan hanya saat panjang ≥ 2.

---

## AFMS-009 · Scan QR Blok

- Artboard: `Scan-QR` (memindai), `Scan-QR-Tidak-Dikenali`, `Scan-QR-Izin`, `Scan-QR-Ketik`, `Scan-QR-Ketik-Salah`.
- State `keadaan` = `memindai | tidak-dikenali | izin-ditolak | ketik | ketik-salah`.
- Layar **gelap** penuh (`#111827`), pratinjau kamera di belakang (CameraX + ML Kit Barcode).

### Struktur

- App bar transparan di atas kamera: tombol ✕ `Tutup` (putih), judul `Scan QR` (20/28 SemiBold putih), tombol **Senter** lingkaran 44 (mati: latar `rgba(17,24,39,0.6)` ikon putih; menyala: latar putih ikon `#111827`). Senter disembunyikan bila izin ditolak.
- **Bingkai bidik** 260 × 260 di tengah (y = 218): empat siku 44 × 44, garis putih tebal 4, radius sudut 16; garis pindai horizontal 2 `#F9A8B8` berpendar.
- Petunjuk di bawah bingkai (y = 506, rata tengah): `Arahkan kamera ke QR blok kandang.` (15/22 putih) + `Untuk melihat jumlah ternak dan total bobot di blok itu.` (13/18 `#D1D5DB`).
- Tombol bawah (46 dari bawah): **`Ketik Kode Blok`** outline putih tinggi 48, latar `rgba(17,24,39,0.6)`, ikon keyboard.

### State

| State | Tampilan |
|---|---|
| `memindai` | kamera + bingkai + petunjuk |
| `tidak-dikenali` | petunjuk diganti banner peringatan (latar `#FFFBEB`, teks `#78350F` 14/20, ikon segitiga `#B45309`): **`Kode “TAG-7781” bukan QR blok kandang.`** `Kamera tetap aktif, coba pindai lagi atau ketik kode bloknya.` Kamera **tidak** berhenti. |
| `izin-ditolak` | tanpa kamera: lingkaran 72 `#1F2937` ikon kamera-coret; judul `Izin kamera belum diberikan` (18/24 SemiBold); isi `AFMS memerlukan kamera untuk memindai QR blok. Izinkan kamera di pengaturan HP, atau ketik kode bloknya.` (14/20 `#D1D5DB`); tombol utama `Buka Pengaturan`. Tombol `Ketik Kode Blok` tetap ada. |
| `ketik` | bottom sheet `Ketik Kode Blok` di atas scrim |
| `ketik-salah` | sheet dengan field salah |

### Sheet Ketik Kode Blok

- Field `Kode blok`: placeholder `Contoh: K2-A1`, teks 15/20 **SemiBold**, otomatis huruf besar.
- Bantuan: `Kode blok tercetak di bawah QR pada label blok.`
- Tombol `Cari`.
- Salah: kosong → `Kode blok wajib diisi.`; tidak ada → `Blok “K2-A9” tidak ditemukan.`
- Ketemu: teks sukses `Blok ditemukan. Membuka hasil…` (13/18 `#047857`) lalu → AFMS-010.

QR yang valid berisi kode blok (contoh `K2-A1`, format `K{nomor kandang}-{nama blok}`). Scan berhasil → AFMS-010.

---

## AFMS-010 · Hasil Scan

- Artboard: `Hasil-Scan` (blok terisi), `Hasil-Scan-Penuh`, `Hasil-Scan-Kosong`.
- App bar `Hasil Scan`. Isi padding `12 16 24`, gap 12.

1. **Kartu identitas blok** (padding 14): overline `BLOK` (12/16 Bold uppercase ls 0.06em `#99394E`); nama blok **24/30 Bold** (`A1`); `Kandang 2 · K2-A1` (13/18 `#4B5563`). Kanan: lencana bahaya `Penuh` bila terisi = kapasitas.
2. **Dua kartu angka** (grid 2, min-tinggi 112, padding 14):
   - `Total ternak` → angka **30/36 Bold** + satuan `ekor` (15/20 Medium `#4B5563`) → `24 / 30 terisi · sisa 6` (12/16 `#6B7280`; merah `#B91C1C` + `· penuh` bila penuh).
   - `Total bobot` → `852,0` + `kg` → `24 dari 24 ekor punya data timbang`.
3. Seksi **Bobot Blok** — baris kunci–nilai: `Rata-rata bobot` 35,5 kg · `Bobot tertinggi` 43,2 kg · `Bobot terendah` 27,8 kg · `Penimbangan terbaru` 10 Nov 2026.
4. Seksi **Isi Blok** — kartu 4 kolom dipisah garis vertikal: `Jantan` 14 · `Betina` 10 · `Sakit` 1 (angka merah bila > 0) · `Dikarantina` 0. Label 11/14 `#4B5563`, angka 16/22 Bold.
5. **Blok kosong** (total 0): seksi 3–4 diganti keadaan kosong — ikon rumah 48, `Belum ada ternak di blok ini`, `Ternak masuk ke blok lewat Mutasi atau Ternak Masuk.` Kartu angka menampilkan `0`, `0 / 30 terisi · sisa 30`, `0,0`, `Belum ada data timbang`.
6. **Bilah aksi bawah** dua tombol sama lebar (gap 8): `Lihat Detail Blok` (outline `#8A92A0`) → AFMS-203; **`Scan Lagi`** (utama, ikon QR) → kembali ke AFMS-009.

---

## AFMS-015 · Penampil Dokumen (PDF)

Dipakai oleh **semua** tombol "Lihat PDF" (invoice, nota timbang, kwitansi, surat jalan).

- Artboard: `Penampil-Dokumen` (invoice), `Penampil-Dokumen-Zoom` (150%), `Penampil-Dokumen-Tersimpan`, `Penampil-Dokumen-Memuat`, `Penampil-Dokumen-Gagal`, `Penampil-Dokumen-Nota`, `Penampil-Dokumen-Kwitansi`, `Penampil-Dokumen-Surat-Jalan` (2 halaman).
- Parameter: `dokumen` = `invoice | nota-timbang | kwitansi | surat-jalan`; `keadaan` = `tampil | memuat | gagal | tersimpan`.

### Struktur

1. **App bar**: tombol ✕ `Tutup`; judul 17/24 SemiBold satu baris (elipsis), mis. `Invoice INV-2026-10-0019`; subjudul nama berkas 12/16 `#6B7280`, mis. `Invoice-INV-2026-10-0019.pdf`; kanan dua tombol ikon 44: **Unduh**, **Bagikan** (warna `#9CA3AF` + nonaktif saat memuat/gagal).
2. **Area dokumen**: latar kanvas `#E5E7EB`, padding 16, halaman putih berbayangan `0 2 8 rgba(31,41,55,0.18)`, jarak antarhalaman 12, gulir dua arah. Lebar halaman dasar 326 (rasio A4 326 × 461) dikali skala.
3. **Bilah bawah** (padding `10 16 46`):
   - Baris 1: `Halaman 1 dari N` (14/20 `#4B5563`) dan kontrol zoom: tombol `−` / `+` 44 × 44 border `#D1D5DB` radius 12, di tengah persen 14/20 SemiBold (`100%`). Langkah 50%, **minimum 100%, maksimum 200%**.
   - Baris 2: `Unduh` (outline primary, bobot 1) + `Bagikan` (utama, bobot 1,5), tinggi 48.
   - Saat memuat/gagal seluruh bilah bawah opasitas 0,45 dan tidak bereaksi.

### State

| State | Tampilan |
|---|---|
| `memuat` | spinner 44 (track `#D1D5DB`, busur `#B84A62`); `Menyiapkan dokumen…` (16/22 SemiBold); `PDF sedang dibuat di server. Biasanya selesai dalam beberapa detik.` |
| `gagal` | ikon berkas-silang 48 `#B91C1C`; `Dokumen tidak bisa dimuat`; `Periksa koneksi internet, lalu coba lagi. Data transaksi Anda tidak berubah.`; tombol utama `Coba Lagi` |
| `tampil` | dokumen + kontrol aktif |
| `tersimpan` | toast gelap-hijau mengambang di atas bilah bawah (latar `#047857`, teks putih 14/20 Medium, radius 12, bayangan): `Tersimpan di perangkat: {namaBerkas}` |

### Penamaan berkas

| Dokumen | Judul | Nama berkas |
|---|---|---|
| Invoice | `Invoice {nomor}` | `Invoice-{nomor}.pdf` |
| Nota timbang | `Nota Timbang {nomor}` | `Nota-Timbang-{nomor}.pdf` |
| Kwitansi | `Kwitansi {nomor}` | `Kwitansi-{nomor}.pdf` |
| Surat jalan | `Surat Jalan {nomor}` | `Surat-Jalan-{nomor}.pdf` |

Format nomor: `INV-YYYY-MM-NNNN`, `NT-YYYY-MM-NNNN`, `KW-YYYY-MM-NNNN`, `SJ-YYYY-MM-NNNN`, `SO-YYYY-MM-NNNN`.

> **Catatan implementasi**: PDF **dibuat oleh server**. Aplikasi hanya mengunduh dan menampilkannya (mis. `PdfRenderer`), menyimpan ke Unduhan (`MediaStore.Downloads`), dan membagikan lewat `FileProvider` + `ACTION_SEND`. Isi halaman di artboard (kop, tabel, cap `LUNAS`, tanda tangan) hanyalah ilustrasi tata letak dokumen server — **jangan** membangun ulang isi dokumen di aplikasi.

Isi dokumen pada artboard, sebagai acuan untuk mengenali tiap jenis:
- **Invoice**: kop `INVOICE`; meta Purchaser, Tanggal, Alamat, Pembayaran, Termin, No. SO; kolom `NO · DESKRIPSI · Bobot (kg) · Jumlah`; ringkasan Subtotal Produk, Ongkir, **Grand Total**; baris terbilang.
- **Nota timbang**: kop `NOTA TIMBANG`; meta Pembeli, Tanggal, Alamat, Checker; kolom `NO · EARTAG · Jenis · Bobot (kg)`; ringkasan Total ekor, Rata-rata, **Total bobot**; catatan `Dibuat otomatis saat sales order … di-submit.`
- **Kwitansi**: kop `KWITANSI`; meta Diterima dari, Tanggal, Untuk, Metode; ringkasan Total, Sudah dibayar, **Sisa**; cap miring `LUNAS` hijau bila lunas.
- **Surat jalan**: kop `SURAT JALAN`; meta Customer, Tanggal, Tujuan, Keperluan, Akomodasi, Driver; kolom `NO · JENIS HEWAN · Qty · Bobot (kg)`; halaman 2 `LAMPIRAN` berisi rincian per ekor (`EARTAG · RAS · KANDANG`, Kelamin, Bobot).
