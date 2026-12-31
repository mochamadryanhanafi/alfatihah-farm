# Cakupan AFMS Web

Sumber: [`../DESIGN.md`](../DESIGN.md) (desain web, 13 menu/halaman, ditulis dari aplikasi Laravel lama yang kini diganti Go + SvelteKit) dan `../../docs/spec/SCOPE-MOBILE-VS-WEB.md` (apa yang sengaja tidak ada di HP).

**Cakupan = seluruh sidebar di `DESIGN.md`**, bukan hanya fitur "lewat web". Web adalah aplikasi lengkap; aplikasi Android adalah subset lapangan darinya. (Versi awal dokumen ini mengira web hanya MVP "lewat web" — itu keliru dan sudah dikoreksi.)

## 1. Peta modul web → desain → API → layar Android

| Menu web (`DESIGN.md`) | Halaman | Dokumen endpoint `afms-api` | Layar Android |
|---|---|---|---|
| Dashboard §4 | `dashboard` | 01 (beranda mobile berbeda bentuk) — **dashboard web belum ada** | AFMS-008 (Beranda) |
| Ternak §5 | Master Data, Ternak Masuk, Penimbangan, Kesehatan, Karantina, Ternak Keluar, Kematian | `02-ternak` | 101–119 |
| Kandang §6 | Data Kandang, Mutasi, Serah Terima, Stok & Persediaan, Pemberian Pakan | `03-kandang-stok` | 201–209, 301–310 |
| Tim Kandang §7 | Data ABK, Tugas, Perpindahan ABK, Performa, Gaji | `06-keuangan-tim-laporan` | 701–712 |
| Pemotongan & Gudang §8 | Pemotongan, Karkas, Cold Storage, Produk Daging | `04-pemotongan-gudang` | 401–413 |
| Penjualan §9 | Customer, Sales Order, Jasa, Nota Timbang, Invoice, Kwitansi, Surat Jalan, Pembayaran, Pengiriman | `05-penjualan` | 501–521 |
| Mitra & Keuangan §10 | Mitra, Biaya, Pendapatan, Profitabilitas, Tutup Periode | `06-keuangan-tim-laporan` (Tutup Periode: **tidak ada**) | 601–606 |
| Laporan §11 | Pusat Laporan (44 laporan), halaman laporan | `06` (laporan mobile: 801–802) | 801–802 |
| Pengaturan §12 | 10 tab: Umum, Master Data, User & Roles, Hak Akses, Audit Trail, Bahasa, Nomor Dokumen, Template Dokumen, Integrasi, Sistem; ditambah Backup dan Email | **hampir semua tidak ada** | 901–906 (sebagian) |
| Topbar & Akun §13 | Scan & Trace, Notifikasi, Pencarian, Profil & Password, Login, Lupa Password, Verifikasi Akun (dua terakhir hanya di web) | `01-inti-umum` (Scan hanya blok; Trace tidak ada) | 009–015, 901–905 |

Aksi yang di HP ditulis "dilakukan lewat web" (void, batalkan, hapus draft, revisi invoice, penerimaan mutasi, tambah mitra/kontrak/settlement, pembuatan gaji bulanan, cetak label QR blok & karkas, lampiran chiller, Adjustment periode tutup, ubah/buat ABK) **harus ada** di halaman web terkait di atas. Daftar lengkapnya: `../../docs/spec/SCOPE-MOBILE-VS-WEB.md` §2.

## 2. Beda web vs Android yang disengaja

| Hal | Web (`DESIGN.md`) | Android (`docs/spec`) |
|---|---|---|
| Bahasa | **ID \| EN** (tombol di topbar & login, tab Bahasa) | Indonesia; ada layar Bahasa (AFMS-904) |
| Peran & izin | **Role dapat dibuat/diatur** (matriks centang ±30 modul × aksi) | Peran tetap + izin string dari server |
| Ternak | 16 tab profil 360°, aksi massal, import/export | Detail ringkas, tanpa aksi massal |
| Laporan | 44 laporan + cetak/PDF/Excel/CSV | 2 layar laporan |
| Bayangan kartu | "sangat tipis" | datar, garis 1 dp |
| Tinggi tombol/field | 40 px, radius 8 px (desktop) | 48 dp, radius 12 dp (sentuh) |
| Dokumen cetak | Pratinjau web, cetak, PDF A4 | Penampil PDF dari server |
| PWA | Banner pasang aplikasi | — |
| Token API | Tab **Integrasi** (token untuk "aplikasi Android/iOS atau sistem lain") | Memakai login API |

## 3. Kesenjangan API (besar)

`afms-api` semula (199 endpoint) dirancang untuk Android. Kesenjangan di bawah ini **sudah didesain sebagai draf** di `../../afms-api/docs/endpoints/07-web-admin.md` (101 endpoint, total 300; belum ditinjau produk, lihat §8 di sana). Daftar kebutuhannya:

- **Pengaturan**: Umum, Nomor Dokumen, Template Dokumen, Integrasi (token), Sistem, Bahasa default.
- **Master Data** ±20 set (Farm, Kandang, Blok, Shift, Master Tugas, Kategori Persediaan, Item Stok, KPI ABK, Penyakit, Obat, Vaksin, Ras, Grade Bobot, Jenis Hewan & Harga, Supplier, Produk, Gudang, Lokasi Simpan, Kategori Biaya/Pendapatan).
- **User, Role, Hak Akses** (matriks), **Audit Trail** (+ ekspor), **Tutup Periode / Buka Kembali / Adjustment**.
- **Dashboard web**, **Trace** (rantai Supplier → Customer), **Scan** selain blok (eartag, RFID, Carcass ID, LOT, nomor pengiriman, batch).
- **Aksi massal & impor/ekspor** (Ternak, Timbang, dll.), **44 laporan** + keluaran cetak/PDF/Excel/CSV.
- **Void / batal / hapus draft / revisi** di domain penjualan dan keuangan; tulis Mitra (kontrak, klaim, settlement); pembuatan slip gaji; cetak label.

Langkah: tulis `../afms-api/docs/endpoints/07-web-admin.md` (dan pecahannya bila terlalu besar), jalankan `routegen`, tinjau bersama produk. **Jangan membangun modul web sebelum kontraknya ada.**

## 4. Hal yang tidak cocok / perlu diputuskan

Aplikasi Laravel lama **diganti** (keputusan W-10): backend `afms-api` (Go), frontend `afms-web` (SvelteKit). Karena itu seluruh fungsi web lama harus ada di API Go (§3), dan data lama harus dimigrasi (**W-18**). Juga terbuka: **W-3** (model izin: matriks web vs izin string API).
