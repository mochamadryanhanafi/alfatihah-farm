# NAVIGATION.md — Struktur navigasi & rute (AFMS Mobile)

Satu-satunya peta navigasi paket ini. Peran & izin: `RBAC.md`. Rincian tiap layar: `screens/NN` (varian/state + copy) dan `rinci/NN` (visual, validasi, navigasi per ID) — semua layar punya keduanya.

## 1. Alur aplikasi (root)

```
Splash (AFMS-001, "Menyiapkan aplikasi…", v1.0.0)
 ├─ sesi valid ──────────────► MainScaffold
 └─ tidak ada sesi ──────────► Login (AFMS-002)
                                  ├─ 401 → "Email atau password salah" (Periksa kembali, lalu coba lagi.)
                                  ├─ 403 → "Akun Anda nonaktif" (Hubungi admin farm untuk mengaktifkannya.)
                                  ├─ 429 → "Terlalu banyak percobaan" (Tunggu 1 menit, lalu coba lagi.)
                                  ├─ memproses → tombol "Memproses…" + spinner, field dikunci
                                  └─ sukses → [Pilih Farm (AFMS-013) bila akun punya > 1 farm] → MainScaffold
MainScaffold (Scaffold + AfmsBottomNav + sheet Aksi Cepat)
 ├─ Tab Beranda   → beranda sesuai peran (AFMS-003 / 004 / 005 / 006)
 │     └─ kepala beranda: Cari (011) atau Scan QR (009, Beranda Staff) · Notifikasi (012) · chip Farm (013)
 ├─ Tab Modul     → Menu Modul (007, katalog per izin) → daftar modul → detail → form
 ├─ Tengah        → Sheet Aksi Cepat (008: Scan QR + pintasan per peran) | Scan QR (009) | tersembunyi
 ├─ Slot 4        → Laporan (801) — ABK: Tugas (704) — Tim Cold Storage: kosong
 └─ Tab Akun      → Akun (901) → Ubah Profil · Ubah Password · Bahasa · Tentang & Bantuan · Kelola di Web · Keluar
Global: Notifikasi · Pencarian · Scan QR → Hasil Scan · Penampil Dokumen · StatusScreen (galat)
```

Login: tombol bahasa kecil `ID | EN`, tautan “Lupa password? Hubungi admin farm.” (tidak ada alur reset sendiri), label field **Email** dan **Password**, tombol **Masuk**. Kelima artboard login (`Desain-Awal-Main`, `Login-Memproses`, `Login-Salah-401`, `Login-Nonaktif-403`, `Login-Dibatasi-429`) adalah **satu** `LoginScreen` dengan lima state.

## 2. Jenis layar & bottom navigation

| Jenis | Tombol app bar | Bottom nav | Aksi |
|---|---|---|---|
| **Tab utama** (Beranda, Modul, Laporan, Tugas untuk ABK, Akun) | tanpa kembali | tampil | — |
| **Daftar modul** (dibuka dari Menu Modul) | kembali | tampil, tab `Modul` aktif | FAB bila peran boleh |
| **Detail** | kembali | tidak (pengecualian per layar di §7) | bilah aksi bawah |
| **Form / wizard** | ✕ `Tutup` (kecuali Ubah Profil & Ubah Password: panah kembali, sesuai artboard) | tidak | simpan di bilah bawah |
| **Sheet & dialog** | ✕ / ketuk scrim / geser turun / kembali sistem | — | di dalam sheet |

Urutan slot tetap: **Beranda · Modul · [Tengah] · Laporan/Tugas · Akun**.

| Parameter prototipe | Nilai | Arti |
|---|---|---|
| `aktif` | `beranda` \| `modul` \| `laporan` \| `tugas` \| `akun` | tab yang disorot |
| `tengah` | `aksi` (default) \| `scan` \| `none` | tombol tengah: Aksi Cepat / Scan QR / disembunyikan |
| `slot4` | `laporan` (default) \| `tugas` (ABK) \| `none` (Tim Cold Storage) | tab keempat |

Aturan: layar daftar tingkat-modul → `aktif=modul`; Daftar Tugas untuk ABK → `aktif=tugas`, untuk peran lain → `aktif=modul`. Beberapa layar Tim Kandang (mis. Data ABK) memakai `tengah=none` — ikuti nilai *Bottom Nav* di `screens/NN`.

Implementasi: bilah kustom 5 slot `weight(1f)` di `Scaffold(bottomBar)` (bukan `NavigationBar` M3 bawaan karena ada slot tengah); `navigate(route){ popUpTo(startDestination){ saveState = true }; launchSingleTop = true; restoreState = true }`; tiap tab = nested graph dengan back-stack sendiri.

## 3. Sheet Aksi Cepat (AFMS-008)

Judul **Aksi Cepat**, tombol tutup 44 dp, tombol utama **Scan QR** (56 dp, latar `Primary`), lalu grid pintasan sesuai peran (matriks: `RBAC.md` §4): Timbang, Kesehatan, Pemberian Pakan, Mutasi, Serah Terima, Kematian, Ternak Masuk, Pembelian, Tugas, Sales Order, Pembayaran, Biaya. Super Admin: 12 aksi (area digulir). Rinci: `rinci/02-beranda-menu.md` §AFMS-008.

## 4. Pola navigasi per modul

```
Daftar (chip periode/status + cari + FAB) ─► Detail (tab bila ada, menu ⋮ Tindakan Lain) ─► Form Ubah
        │                                         └─► Sheet aksi (Setujui/Tolak/Koreksi/…)
        └─► FAB "Catat …/Buat …" ─► Form Baru ─► (sukses) detail baru / daftar + banner-toast / "Catat Lagi · Selesai"
```

1. **FAB** hanya jika peran boleh; kanan 16, **16 dp di atas bottom nav**.
2. **Form**: menutup (✕ / kembali sistem) saat ada isian → dialog **Buang perubahan** (contoh nyata: `Ubah-Ternak-Batal`); terapkan pola yang sama pada semua form.
3. **Setelah simpan**: ikuti dokumen layar — layar detail baru dengan banner/toast, atau kembali ke daftar + banner hijau dengan butir baru di atas; input berulang (Ternak Masuk, Timbang) menampilkan **Catat Lagi / Selesai**. Selalu muat ulang data dari server.
4. **Wizard** (Buat Mutasi 3 langkah, Buat Sales Order 4 langkah): indikator langkah, **Lanjut/Kembali**, validasi per langkah; state di satu `ViewModel` yang di-scope ke *nested graph*.
5. **Sheet** = `ModalBottomSheet` yang dikendalikan state layar induk (**bukan rute**).
6. **Kembali sistem**: dari tab non-Beranda → Beranda; dari Beranda → keluar aplikasi.
7. **Galat global** → `StatusScreen(varian)` menggantikan konten (bukan navigasi baru), kecuali `sesi` → hapus sesi + ke Login.
8. **Aksi berdampak** (submit SO, simpan pembayaran, berangkat, terima, posting biaya, proses produk, potong, mutasi): tombol dikunci selama proses, kirim `Idempotency-Key`, muat ulang setelah berhasil.

### Tautan silang yang wajib bekerja

| Dari | Elemen | Ke |
|---|---|---|
| mana pun | eartag `DMB-…` berwarna aksen | AFMS-102 Detail Ternak |
| mana pun | nama customer berwarna aksen + chevron | AFMS-502 |
| mana pun | `SO-…` → 506 · `NT-…` → 508 · `INV-…` → 510 · `KW-…` → 512 · `SJ-…` → 515 · `KIRIM-…` → 520 · `BAYAR-…` → 518 | detail dokumen |
| mana pun | `POTONG-…` → 403 · `KARKAS-…` → 406 · stok `No. 000NN` → 412 | |
| mana pun | `MUTASI-…` → 206 · `SERAH-TERIMA-…` → 209 · `TUGAS-…` → 705 | |
| mana pun | tombol `Lihat PDF` | AFMS-015 Penampil Dokumen |
| Notifikasi (012), Pencarian (011), Hasil Scan (010) | butir hasil | layar detail entitas terkait |

Tautan hanya aktif bila peran boleh membukanya (`RBAC.md` §5: mis. Farm Manager di Detail Customer, Tim Cold Storage di Detail Pengiriman → teks biasa tanpa chevron).

Deep link eksternal (usulan, konfirmasi dulu): `afms://scan/{kodeBlok}` → Hasil Scan; `afms://doc/{jenis}/{id}` → Penampil Dokumen; notifikasi push → detail dokumen terkait.

## 5. Layar galat global (`StatusScreen`, artboard `Status-Umum`, AFMS-014)

| Varian | Pemicu | Judul | Pesan | Tombol |
|---|---|---|---|---|
| `tanpa-koneksi` | `IOException` | Tidak ada koneksi internet | Periksa Wi-Fi atau data seluler Anda, lalu coba lagi. | Coba lagi |
| `server` | galat lain | Server tidak dapat dihubungi | Aplikasi belum bisa terhubung ke server. Coba lagi beberapa saat lagi. | Coba lagi |
| `sesi` | 401 setelah refresh gagal | Sesi Anda berakhir | Demi keamanan, silakan masuk kembali untuk melanjutkan. | Masuk kembali |
| `akses` | 403 | Anda tidak memiliki akses | Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya. | Kembali ke Beranda |
| `tidak-ditemukan` | 404 | Data tidak ditemukan | Data yang Anda buka mungkin sudah dihapus atau dipindahkan. | Kembali ke Beranda |
| `perbarui` | 426 / versi lawas | Aplikasi perlu diperbarui | Versi ini sudah tidak didukung. Perbarui aplikasi untuk melanjutkan. | Perbarui aplikasi |
| `pemeliharaan` | 503 | Sedang pemeliharaan | Sistem sedang diperbarui. Silakan coba lagi nanti. | Coba lagi |

## 6. Scan QR (AFMS-009 / 010)

Keadaan: **Memindai** (kamera + bingkai, scrim 60 %), **Bukan QR blok**, **Izin kamera ditolak** (arahkan ke Pengaturan), **Ketik kode blok** (galat “Kode blok wajib diisi.” / “Blok tidak ditemukan”). Hasil: **Hasil Scan** — blok terisi / penuh / kosong. Implementasi: CameraX + ML Kit Barcode. Rinci: `rinci/01-umum-auth.md`, varian: `screens/14-pencarian-notifikasi.md`.

## 7. Tabel layar & rute (kanonik)

- **Satu baris = satu layar yang dibangun.** Artboard lain dengan ID sama adalah state/tab/sheet dari layar itu (kolom *Catatan*).
- **Composable**: `<Komponen>Screen` + `<Komponen>ViewModel` + `<Komponen>UiState` (nama komponen prototipe tanpa akhiran `-Layar`). Sheet: `<Komponen>Sheet`, tanpa ViewModel/rute sendiri.
- **Rute**: `snake_case` nama komponen + argumen. Implementasikan sebagai rute *type-safe* (`@Serializable data class DetailInvoice(val id: String)`); string di tabel adalah padanannya.
- Kode `P-NN` di kolom *Catatan* / *Spesifikasi* merujuk `rinci/15-desain-pelengkap.md` (desain untuk hal yang tidak digambar di prototipe).
- Kolom *Nav* = bottom nav tampil. Kolom *Spesifikasi* = `screens/NN` · `rinci/NN`.

### Umum & kerangka

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 001 | Splash | `Splash` | `SplashScreen` | `splash` | layar | — | 12 · 01 | |
| 002 | Login | `Desain-Awal-Main` | `LoginScreen` | `login` | layar | — | 12 · 01 | `Login-Memproses` / `-Salah-401` / `-Nonaktif-403` / `-Dibatasi-429` = state |
| 003 | Beranda Super Admin | `Beranda-Super-Admin` | `BerandaSuperAdminScreen` | `beranda` | tab | ya | 13 · 02 | satu rute `beranda`; isi dipilih dari peran |
| 004 | Beranda Manajer (Farm Manager / Management / Auditor) | `Beranda-Manajer` | `BerandaManajerScreen` | `beranda` | tab | ya | 13 · 02 | varian `management`, `auditor` |
| 005 | Beranda Finance | `Beranda-Finance` | `BerandaFinanceScreen` | `beranda` | tab | ya | 13 · 02 | |
| 006 | Beranda Staff (ABK) | `Beranda-Staff` | `BerandaStaffScreen` | `beranda` | tab | ya | 13 · 02 | |
| P-12 | Beranda Tim Cold Storage | — (desain pelengkap) | `BerandaColdStorageScreen` | `beranda` | tab | ya | — · 15 | bukan hasil prototipe; `slot4=none` |
| 007 | Menu Modul | `Menu-Modul` | `MenuModulScreen` | `menu_modul` | tab | ya | 12 · 02 | pencarian menu lokal |
| 008 | Sheet Aksi Cepat | `Aksi-Cepat` | `AksiCepatSheet` | — | sheet | — | 12 · 02 | milik `MainScaffold` |
| 008 | Bottom navigation | `BottomNav`, `Bottom-Nav-Varian` | `AfmsBottomNav` | — | komponen | — | 12 · 02 | `COMPONENTS.md` §1.2 |
| 009 | Scan QR Blok | `Scan-QR` | `ScanQrScreen` | `scan_qr` | layar | — | 14 · 01 | |
| 010 | Hasil Scan | `Hasil-Scan` | `HasilScanScreen` | `hasil_scan/{kodeBlok}` | layar | — | 14 · 01 | |
| 011 | Pencarian global | `Pencarian` | `PencarianScreen` | `pencarian` | layar | — | 14 · 01 | |
| 012 | Notifikasi | `Notifikasi` | `NotifikasiScreen` | `notifikasi` | layar | — | 14 · 01 | |
| 013 | Sheet Pilih Farm | `Pilih-Farm` | `PilihFarmSheet` | — | sheet | — | 12 · 01 | |
| 014 | Status Umum | `Status-Umum` | `StatusScreen` | — | pengganti konten | — | 12 · 01 | 7 varian (§5) |
| 015 | Penampil Dokumen (PDF) | `Penampil-Dokumen` | `PenampilDokumenScreen` | `penampil_dokumen/{jenis}/{id}` | layar | — | 37 · 01 | jenis tambahan `slip-gaji` (P-09) |
| 901 | Akun | `Akun` | `AkunScreen` | `akun` | tab | ya | 15 · 01 | dialog Konfirmasi Keluar |
| 902 | Ubah Profil | `Ubah-Profil` | `UbahProfilScreen` | `ubah_profil` | form | — | 15 · 01 | |
| 903 | Ubah Password | `Ubah-Password` | `UbahPasswordScreen` | `ubah_password` | form | — | 15 · 01 | |
| 904 | Sheet Bahasa | (dalam `Akun`) | bagian `AkunScreen` | — | sheet | — | 15 · 01 | |
| 905 | Tentang & Bantuan | `Tentang` | `TentangScreen` | `tentang` | layar | — | 12 · 01 | |
| 906 | Kelola di Web | `Kelola-Web` | `KelolaWebScreen` | `kelola_web` | layar | — | 10 · 14 | hanya bukan-ABK; `SCOPE-MOBILE-VS-WEB.md` |

### Ternak

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 101 | Master Data Ternak | `Daftar-Ternak` | `DaftarTernakScreen` | `daftar_ternak` | daftar | ya | 16 · 03 | sheet `Filter-Ternak` → `FilterTernakSheet` |
| 102 | Detail Ternak | `Detail-Ternak` | `DetailTernakScreen` | `detail_ternak/{id}` | detail | — | 16 · 03 | tab Ringkasan/Bobot/Kesehatan/Mutasi/Dokumen |
| 103 | Ubah Ternak | `Ubah-Ternak` | `UbahTernakScreen` | `ubah_ternak/{id}` | form | — | 16 · 03 | |
| 104 | Ternak Masuk | `Ternak-Masuk` | `TernakMasukScreen` | `ternak_masuk` | daftar | ya | 17 · 03 | |
| 105 | Catat Ternak Masuk | `Catat-Ternak-Masuk` | `CatatTernakMasukScreen` | `catat_ternak_masuk` | form | — | 17 · 03 | |
| 106 | Penimbangan | `Penimbangan` | `PenimbanganScreen` | `penimbangan` | daftar | ya | 18 · 03 | |
| 107 | Input Timbang | `Input-Timbang` | `InputTimbangScreen` | `input_timbang?ternakId=` | form | — | 18 · 03 | |
| 108 | Sheet Koreksi Bobot | `Koreksi-Timbang` | `KoreksiTimbangSheet` | — | sheet | — | 18 · 03 | milik 106 |
| 109 | Kesehatan & Treatment | `Kesehatan` | `KesehatanScreen` | `kesehatan` | daftar | ya | 19 · 04 | |
| 110 | Catat Kesehatan | `Catat-Kesehatan` | `CatatKesehatanScreen` | `catat_kesehatan?ternakId=` | form | — | 19 · 04 | |
| 111 | Detail Kesehatan | `Detail-Kesehatan` | `DetailKesehatanScreen` | `detail_kesehatan/{id}` | detail | — | 19 · 04 | |
| 112 | Karantina | `Karantina` | `KarantinaScreen` | `karantina` | daftar | ya | 19 · 04 | |
| 113 | Detail Karantina | `Detail-Karantina` | `DetailKarantinaScreen` | `detail_karantina/{id}` | detail | — | 19 · 04 | sheet Akhiri |
| 114 | Ternak Keluar (pantau) | `Ternak-Keluar` | `TernakKeluarScreen` | `ternak_keluar` | daftar | ya | 20 · 04 | FAB `Catat Ternak Keluar` dari desain pelengkap P-10 |
| 115 | Catat Ternak Keluar | `Keluar-Form` | `KeluarFormScreen` | `keluar_form` | form | — | 11 · 14 | titik masuk: FAB di 114 (P-10) |
| 116 | Rincian Ternak Keluar | `Rincian-Keluar` | `RincianKeluarScreen` | `rincian_keluar/{id}` | detail | — | 20 · 04 | |
| 117 | Kematian | `Kematian` | `KematianScreen` | `kematian` | daftar | ya | 20 · 04 | |
| 118 | Catat Kematian | `Catat-Kematian` | `CatatKematianScreen` | `catat_kematian?ternakId=` | form | — | 20 · 04 | |
| 119 | Detail Kematian | `Detail-Kematian` | `DetailKematianScreen` | `detail_kematian/{id}` | detail | — | 20 · 04 | |

### Kandang

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 201 | Data Kandang | `Data-Kandang` | `DataKandangScreen` | `data_kandang` | daftar | ya | 21 · 05 | |
| 202 | Detail Kandang | `Detail-Kandang` | `DetailKandangScreen` | `detail_kandang/{id}` | detail | — | 21 · 05 | |
| 203 | Detail Blok | `Detail-Blok` | `DetailBlokScreen` | `detail_blok/{id}` | detail | — | 21 · 05 | sheet QR |
| 204 | Mutasi | `Mutasi` | `MutasiScreen` | `mutasi` | daftar | ya | 21 · 05 | |
| 205 | Buat Mutasi (3 langkah) | `Buat-Mutasi` | `BuatMutasiScreen` | `buat_mutasi` | wizard | — | 21 · 05 | nested graph |
| 206 | Detail Mutasi | `Detail-Mutasi` | `DetailMutasiScreen` | `detail_mutasi/{id}` | detail | — | 21 · 05 | |
| 207 | Serah Terima Shift | `Serah-Terima` | `SerahTerimaScreen` | `serah_terima` | daftar | ya | 22 · 05 | |
| 208 | Buat Serah Terima | `Buat-Serah-Terima` | `BuatSerahTerimaScreen` | `buat_serah_terima` | form | — | 22 · 05 | |
| 209 | Detail Serah Terima | `Detail-Serah-Terima` | `DetailSerahTerimaScreen` | `detail_serah_terima/{id}` | detail | — | 22 · 05 | |

### Stok & pakan

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 301 | Stok & Persediaan | `Stok-Persediaan` | `StokPersediaanScreen` | `stok_persediaan` | daftar | ya | 23 · 06 | menu ⋮ |
| 302 | Kartu Stok | `Kartu-Stok` | `KartuStokScreen` | `kartu_stok/{itemId}` | detail | — | 23 · 06 | |
| 303 | Pembelian Persediaan | `Pembelian` | `PembelianScreen` | `pembelian` | form | — | 23 · 06 | |
| 304 | Daftar Pembelian | `Daftar-Pembelian` | `DaftarPembelianScreen` | `daftar_pembelian` | daftar | ya | 23 · 06 | |
| 305 | Item Baru / Ubah Item | `Item-Baru` | `ItemBaruScreen` | `item_baru?itemId=` | form | — | 23 · 06 | |
| 306 | Penyesuaian Stok | `Penyesuaian-Stok` | `PenyesuaianStokSheet` | — | sheet | — | 23 · 06 | |
| 307 | Catat Pemakaian (non-pakan) | `Catat-Pemakaian` | `CatatPemakaianSheet` | — | sheet | — | 23 · 06 | |
| 308 | Pemberian Pakan | `Pemberian-Pakan` | `PemberianPakanScreen` | `pemberian_pakan` | daftar | ya | 24 · 06 | |
| 309 | Catat Pemberian Pakan | `Catat-Pemberian-Pakan` | `CatatPemberianPakanScreen` | `catat_pemberian_pakan` | form | — | 24 · 06 | |
| 310 | Detail Pemberian Pakan | `Detail-Pemberian-Pakan` | `DetailPemberianPakanScreen` | `detail_pemberian_pakan/{id}` | detail | — | 24 · 06 | |

### Pemotongan & gudang

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 401 | Pemotongan | `Pemotongan` | `PemotonganScreen` | `pemotongan` | daftar | ya | 25 · 07 | |
| 402 | Jadwalkan Potong | `Jadwalkan-Potong` | `JadwalkanPotongScreen` | `jadwalkan_potong` | form | — | 25 · 07 | |
| 403 | Detail Batch Potong | `Detail-Batch-Potong` | `DetailBatchPotongScreen` | `detail_batch_potong/{id}` | detail | — | 25 · 07 | |
| 404 | Sheet Input Bobot Potong | (dalam `Detail-Batch-Potong`) | bagian `DetailBatchPotongScreen` | — | sheet | — | 25 · 07 | |
| 405 | Karkas | `Karkas` | `KarkasScreen` | `karkas` | daftar | ya | 26 · 07 | |
| 406 | Detail Karkas | `Detail-Karkas` | `DetailKarkasScreen` | `detail_karkas/{id}` | detail | — | 26 · 07 | |
| 407 | Cold Storage | `Cold-Storage` | `ColdStorageScreen` | `cold_storage` | daftar | ya | 27 · 08 | |
| 408 | Detail Cold Storage | `Detail-Cold-Storage` | `DetailColdStorageScreen` | `detail_cold_storage/{gudangId}` | detail | — | 27 · 08 | |
| 409 | Terima ke Cold Storage | `Terima-Karkas` | `TerimaKarkasScreen` | `terima_karkas/{batchId}` | form | — | 27 · 08 | |
| 410 | Penerimaan Manual | `Penerimaan-Manual` | `PenerimaanManualScreen` | `penerimaan_manual` | form | — | 27 · 08 | |
| 411 | Produk Daging Potong | `Produk-Daging` | `ProdukDagingScreen` | `produk_daging` | daftar | ya | 28 · 08 | urut FEFO |
| 412 | Detail Produk | `Detail-Produk` | `DetailProdukScreen` | `detail_produk/{stokId}` | detail | — | 28 · 08 | sheet Pindah, Penyesuaian |
| 413 | Proses Produk | `Proses-Produk` | `ProsesProdukScreen` | `proses_produk/{stokId}` | form | — | 28 · 08 | |

### Penjualan

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 501 | Customer | `Customer` | `CustomerScreen` | `customer` | daftar | ya | 29 · 09 | |
| 502 | Detail Customer | `Detail-Customer` | `DetailCustomerScreen` | `detail_customer/{id}` | detail | — | 29 · 09 | |
| 503 | Tambah / Ubah Customer | `Form-Customer` | `FormCustomerScreen` | `form_customer?customerId=` | form | — | 29 · 09 | |
| 504 | Sales Order | `Sales-Order` | `SalesOrderScreen` | `sales_order` | daftar | ya | 30 · 09 | |
| 505 | Buat Sales Order (4 langkah) | `Buat-Sales-Order` | `BuatSalesOrderScreen` | `buat_sales_order?customerId=` | wizard | — | 30 · 09 | nested graph |
| 506 | Detail Sales Order | `Detail-Sales-Order` | `DetailSalesOrderScreen` | `detail_sales_order/{id}` | detail | — | 30 · 09 | |
| 507 | Nota Timbang | `Nota-Timbang` | `NotaTimbangScreen` | `nota_timbang` | daftar | ya | 31 · 09 | |
| 508 | Detail Nota Timbang | `Detail-Nota-Timbang` | `DetailNotaTimbangScreen` | `detail_nota_timbang/{id}` | detail | — | 31 · 09 | |
| 509 | Invoice | `Invoice` | `InvoiceScreen` | `invoice` | daftar | ya | 32 · 10 | |
| 510 | Detail Invoice | `Detail-Invoice` | `DetailInvoiceScreen` | `detail_invoice/{id}` | detail | — | 32 · 10 | |
| 511 | Kwitansi | `Kwitansi` | `KwitansiScreen` | `kwitansi` | daftar | ya | 33 · 10 | |
| 512 | Detail Kwitansi | `Detail-Kwitansi` | `DetailKwitansiScreen` | `detail_kwitansi/{id}` | detail | — | 33 · 10 | |
| 513 | Surat Jalan | `Surat-Jalan` | `SuratJalanScreen` | `surat_jalan` | daftar | ya | 34 · 10 | |
| 514 | Buat Surat Jalan | `Buat-Surat-Jalan` | `BuatSuratJalanScreen` | `buat_surat_jalan?invoiceId=` | form | — | 34 · 10 | |
| 515 | Detail Surat Jalan | `Detail-Surat-Jalan` | `DetailSuratJalanScreen` | `detail_surat_jalan/{id}` | detail | — | 34 · 10 | |
| 516 | Pembayaran | `Pembayaran` | `PembayaranScreen` | `pembayaran` | daftar | ya | 35 · 10 | |
| 517 | Catat Pembayaran | `Catat-Pembayaran` | `CatatPembayaranScreen` | `catat_pembayaran?invoiceId=` | form | — | 35 · 10 | |
| 518 | Detail Pembayaran | `Detail-Pembayaran` | `DetailPembayaranScreen` | `detail_pembayaran/{id}` | detail | — | 35 · 10 | |
| 519 | Pengiriman | `Pengiriman` | `PengirimanScreen` | `pengiriman` | daftar | ya | 36 · 10 | `slot4=none` untuk Tim Cold Storage |
| 520 | Detail Pengiriman | `Detail-Pengiriman` | `DetailPengirimanScreen` | `detail_pengiriman/{id}` | detail | — | 36 · 10 | sheet Konfirmasi Diterima |
| 521 | Jasa Aqiqah & Pupuk | `Jasa-Pupuk` | `JasaPupukScreen` | `jasa_pupuk` | daftar | ya | 36 · 09 | |

### Keuangan & mitra

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 601 | Biaya | `Biaya` | `BiayaScreen` | `biaya` | daftar | ya | 03 · 11 | sheet Rincian, Saring |
| 602 | Catat / Ubah Biaya | `Form-Biaya` | `FormBiayaScreen` | `form_biaya?biayaId=` | form | — | 03 · 11 | |
| 603 | Pendapatan | `Main` | `PendapatanScreen` | `pendapatan` | daftar | ya | 01 · 11 | komponen prototipe bernama `Main` |
| 604 | Profitabilitas | `Profitabilitas-Layar` | `ProfitabilitasScreen` | `profitabilitas` | layar | ya | 02 · 11 | tab Kandang / Produk |
| 605 | Mitra | `Mitra-Layar` | `MitraScreen` | `mitra` | daftar | ya | 04 · 14 | hanya baca; nilai kewajiban menurut izin |
| 606 | Detail Mitra | `Mitra-Detail` | `MitraDetailScreen` | `mitra_detail/{id}` | detail | ya | 04 · 14 | `Mitra-Kontrak`, `Mitra-Ledger` = tab; hanya baca |

### Tim kandang

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 701 | Data ABK | `ABK-Layar` | `AbkScreen` | `abk` | daftar | ya | 05 · 13 | `tengah=none` |
| 702 | Detail ABK | `ABK-Detail` | `AbkDetailScreen` | `abk_detail/{id}` | detail | — | 05 · 13 | `ABK-Detail-Perpindahan`, `ABK-Detail-Gaji` = tab (Gaji: `payroll.view`); bilah aksi hanya di tab Perpindahan |
| 703 | Tambah / Ubah ABK | `ABK-Form` | `AbkFormScreen` | `abk_form?abkId=` | form | — | 05 · 13 | penempatan dikunci saat ubah; titik masuk mode ubah: tombol Ubah di 702 (P-06) |
| 704 | Tugas | `Tugas` | `TugasScreen` | `tugas` | daftar / tab (ABK) | ya | 06 · 12 | `Tugas-Daftar` = draf, tidak dipakai |
| 705 | Detail Tugas | `Detail-Tugas` | `DetailTugasScreen` | `detail_tugas/{id}` | detail | — | 06 · 12 | sheet Tandai Selesai, Verifikasi, Tolak; menu ⋮ (P-04). `Tugas-Detail` / `-Selesai` / `-Verifikasi` = draf, tidak dipakai |
| 706 | Buat / Ubah Tugas | `Tugas-Form` | `TugasFormScreen` | `tugas_form?tugasId=` | form | — | 06 · 13 | |
| 707 | Perpindahan ABK | `Perpindahan-Layar` | `PerpindahanScreen` | `perpindahan` | daftar | ya | 07 · 13 | |
| 708 | Catat Perpindahan ABK | `Perpindahan-Form` | `PerpindahanFormScreen` | `perpindahan_form` | form | — | 07 · 13 | |
| 709 | Performa ABK | `Performa-Layar` | `PerformaScreen` | `performa` | daftar | ya | 08 · 13 | `Performa-ABK` = varian “skor sendiri” |
| 710 | Detail Performa ABK | `Performa-Detail` | `PerformaDetailScreen` | `performa_detail/{abkId}` | detail | — | 08 · 13 | |
| 711 | Gaji Tim Kandang | `Gaji-Layar` | `GajiScreen` | `gaji` | daftar | ya | 09 · 13 | izin `payroll.view` |
| 712 | Detail Gaji | `Gaji-Detail` | `GajiDetailScreen` | `gaji_detail/{id}` | detail | — | 09 · 13 | Setujui / Bayar: `payroll.manage` (P-09) |

### Laporan

| ID | Layar | Komponen prototipe | Composable | Rute | Jenis | Nav | Spesifikasi | Catatan |
|---|---|---|---|---|---|---|---|---|
| 801 | Pusat Laporan | `Laporan` | `LaporanScreen` | `laporan` | tab | ya | 38 · 12 | Audit Trail: `management`, `super-admin` |
| 802 | Tampilan Laporan (generik) | `Tampilan-Laporan` | `TampilanLaporanScreen` | `tampilan_laporan/{laporanId}` | layar | — | 38 · 12 | satu-satunya layar lanskap |

**Jumlah:** 113 ID layar — 105 layar ber-rute (empat beranda berbagi rute `beranda`) + 8 sheet/komponen tanpa rute — dibangun dari 127 komponen prototipe (446 artboard). ID yang tidak ada di tabel memang tidak ada di kanvas.

## 8. Alur utama antarmodul

**A. Siklus ternak** — `Ternak Masuk (105)` → Master Data (101/102) → `Timbang (107)` berkala → `Kesehatan (110)` / Karantina (112–113) → `Mutasi (205)` → keluar lewat **Penjualan** (alur C), **Pemotongan** (alur B), `Kematian (118)`, atau `Catat Ternak Keluar (115)` untuk hibah/pindah farm/lainnya. Ternak Keluar (114) adalah layar pantau; catatan dari penjualan, kematian, dan pemotongan lahir otomatis.

**B. Pemotongan → gudang** — `Jadwalkan Potong (402)` → batch *Terjadwal* → `Input Bobot (404)` per ekor ⇒ karkas *Fresh* → `Selesaikan Batch` → `Terima ke Cold Storage (409)` ⇒ stok produk → `Pindah / Penyesuaian (412)` → `Proses Produk (413)` ⇒ stok turunan → dijual lewat alur C.

**C. Penjualan → kas** — `Customer (503)` → `Buat Sales Order (505)` → **Submit** ⇒ server membuat Nota Timbang + Invoice + Kwitansi (idempoten) → `Catat Pembayaran (517)` (sebagian / lunas / kelebihan) → `Buat Surat Jalan (514)` → `Berangkat` (stok cold storage keluar) → `Konfirmasi Diterima (520)` (± selisih) → `Selesaikan Sales Order (506)`. Pendapatan (603) terposting otomatis dari invoice.

**D. Operasional harian ABK** — Beranda Staff (006) → `Tugas (704/705)`: Mulai → Selesai (+ foto) → diverifikasi/ditolak Farm Manager. Sheet Aksi Cepat (008). `Scan QR (009)` blok → Hasil Scan (010) → aksi pada blok/ternak.

**E. Stok & pakan** — `Pembelian (303)` menambah stok → `Catat Pemberian Pakan (309)` / `Catat Pemakaian (307)` mengurangi → `Penyesuaian (306)` untuk koreksi → Kartu Stok (302) merekam semuanya. Biaya pakan diposting otomatis ke Biaya (601) sebagai *Sistem*.

**F. Keuangan & laporan** — Biaya manual (602) + biaya Sistem → Biaya (601); Pendapatan (603) dari invoice; Profitabilitas (604) per kandang/produk; Mitra (605–606) hanya baca. Rekap resmi lewat Pusat Laporan (801) → Tampilan Laporan (802) → Bagikan PDF/Excel/CSV.

**G. Tim kandang** — Data ABK (701–703) → Tugas (704–706) → Perpindahan (707–708) → Performa (709–710) → Gaji (711–712). Pembuatan akun ABK, gaji bulanan, dan perubahan data ABK tertentu tetap di web (`SCOPE-MOBILE-VS-WEB.md`).
