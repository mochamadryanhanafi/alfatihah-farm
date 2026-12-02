# AFMS Mobile — Paket Spesifikasi Android (gabungan tunggal)

Paket ini menggabungkan dua ekspor desain **AFMS Mobile** menjadi **satu** spesifikasi yang konsisten untuk agent coding di Android Studio (Kotlin + Jetpack Compose + Material 3):

| Asal | Yang dibawa ke paket ini |
|---|---|
| Paket *android-spec* (ekstraksi otomatis prototipe *AFMS Mobile — Semua Fitur*, 446 artboard) | arsitektur, RBAC, rute, daftar varian/state per layar (`screens/`), sumber prototipe (`prototype-src/`), starter Kotlin |
| Paket *design-md* (uraian desain per ID layar, kanvas *AFMS Mobile — Desain UI*, 418 artboard) | rincian visual, validasi, dan navigasi per layar (`rinci/`), token & komponen yang lebih presisi, aturan kerja tambahan |

Berkas ganda (dua `AGENTS.md`, dua `DESIGN.md`, dua `README.md`, salinan di root, indeks artboard, daftar izin & rute ganda) sudah dilebur. Setiap topik kini punya **satu** dokumen acuan.

## Peta dokumen

| Berkas | Isi | Baca kapan |
|---|---|---|
| [`../../AGENTS.md`](../../AGENTS.md) | Aturan kerja agent, urutan baca, prioritas sumber, template prompt, DoD | **Pertama** (root repo) |
| [`DESIGN.md`](DESIGN.md) | Token warna/tipografi/jarak/radius, komponen, state, format data, aksesibilitas | Sebelum menulis UI apa pun |
| [`COMPONENTS.md`](COMPONENTS.md) | API Compose komponen bersama (`AfmsXxx`) | Fase 1 |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Stack, struktur modul, UDF, domain, aturan bisnis, pertanyaan ke backend | Fase 0 |
| [`RBAC.md`](RBAC.md) | 7 peran, string izin, katalog modul, aksi cepat, perilaku UI per peran | Fase 2 |
| [`NAVIGATION.md`](NAVIGATION.md) | Alur app, jenis layar, bottom nav, galat global, **tabel layar & rute kanonik**, alur antarmodul | Fase 2 dan setiap membuat layar |
| [`SCOPE-MOBILE-VS-WEB.md`](SCOPE-MOBILE-VS-WEB.md) | Yang sengaja **tidak** ada di HP | Sebelum membuat aksi apa pun |
| [`STATUS-ENUM.md`](STATUS-ENUM.md) | Lencana status & nada warna per layar | Saat membuat daftar/detail |
| [`GLOSSARY.md`](GLOSSARY.md) | Istilah domain | Kapan saja |
| [`TASK-PLAN.md`](TASK-PLAN.md) | 13 fase + DoD + checklist | Perencanaan |
| [`screens/`](screens) | **38 dokumen modul**: tiap komponen → varian/state, struktur UI, copy persis, aturan/pesan, data konstan | Saat mengerjakan modul |
| [`rinci/`](rinci) | **14 dokumen rincian** per ID `AFMS-NNN`: ukuran & warna, field + validasi, keadaan, aksi & navigasi | Saat mengerjakan modul |
| [`rinci/15-desain-pelengkap.md`](rinci/15-desain-pelengkap.md) | **Desain pelengkap** `P-01`…`P-12` untuk hal yang tidak digambar di prototipe (bukan hasil prototipe; teks baru) | Saat dokumen layar merujuk kode `P-NN` |
| [`../dummy-data/`](../dummy-data) | **Di luar `docs/spec/`**: data contoh respons API untuk `FakeRepository` (README-nya memuat cara pakai) | Fase 1+ (lapisan data tiap modul) |
| [`assets/logo/`](assets/logo) | Logo resmi Alfatihah Farm (5 berkas) + sumber ikon peluncur; aturan pakai di `DESIGN.md` §13 | Fase 0 (ikon peluncur) dan Fase 2 (Splash, Login, Tentang) |
| [`android-starter/`](android-starter) | `Color/Type/Shape/Dimens/Theme.kt` + `Format.kt` siap salin | Fase 0–1 |
| [`prototype-src/`](prototype-src) | 127 sumber komponen prototipe + `canvas.json` (indeks 446 artboard) | Referensi visual — sumber kebenaran |

`screens/` dan `rinci/` **saling melengkapi, bukan duplikat**: `screens/` menjawab *state apa saja yang harus ada dan teksnya apa*; `rinci/` menjawab *seperti apa tampilannya, bagaimana validasinya, ke mana navigasinya*. Bila berbeda, lihat urutan prioritas di `AGENTS.md` §3.

## Daftar modul

| # | Modul (ID AFMS) | Varian & copy | Rincian | Artboard |
|---|---|---|---|---|
| 01 | 603 Pendapatan | [screens/01](screens/01-pendapatan.md) | [rinci/11](rinci/11-keuangan.md) | 2 |
| 02 | 604 Profitabilitas | [screens/02](screens/02-profitabilitas.md) | [rinci/11](rinci/11-keuangan.md) | 2 |
| 03 | 601 · 602 Biaya | [screens/03](screens/03-biaya.md) | [rinci/11](rinci/11-keuangan.md) | 17 |
| 04 | 605 · 606 Mitra | [screens/04](screens/04-mitra.md) | [rinci/14](rinci/14-mitra-web-keluar.md) | 5 |
| 05 | 701 · 702 · 703 Data ABK | [screens/05](screens/05-abk.md) | [rinci/13](rinci/13-tim-kandang.md) | 7 |
| 06 | 704 · 705 · 706 Tugas | [screens/06](screens/06-tugas.md) | [rinci/12](rinci/12-tugas-laporan.md) (704, 705) · [rinci/13](rinci/13-tim-kandang.md) (706) | 16 |
| 07 | 707 · 708 Perpindahan ABK | [screens/07](screens/07-perpindahan.md) | [rinci/13](rinci/13-tim-kandang.md) | 3 |
| 08 | 709 · 710 Performa ABK | [screens/08](screens/08-performa.md) | [rinci/13](rinci/13-tim-kandang.md) | 3 |
| 09 | 711 · 712 Gaji Tim Kandang | [screens/09](screens/09-gaji.md) | [rinci/13](rinci/13-tim-kandang.md) | 2 |
| 10 | 906 Kelola di Web | [screens/10](screens/10-kelola-web.md) | [rinci/14](rinci/14-mitra-web-keluar.md) | 1 |
| 11 | 115 Catat Ternak Keluar | [screens/11](screens/11-keluar-form.md) | [rinci/14](rinci/14-mitra-web-keluar.md) | 2 |
| 12 | 001 · 002 · 007 · 008 · 013 · 014 · 905 Login, Umum & Menu | [screens/12](screens/12-login-umum.md) | [rinci/01](rinci/01-umum-auth.md) · [rinci/02](rinci/02-beranda-menu.md) | 26 |
| 13 | 003–006 Beranda | [screens/13](screens/13-beranda.md) | [rinci/02](rinci/02-beranda-menu.md) | 13 |
| 14 | 009–012 Scan, Pencarian & Notifikasi | [screens/14](screens/14-pencarian-notifikasi.md) | [rinci/01](rinci/01-umum-auth.md) | 19 |
| 15 | 901–904 Akun | [screens/15](screens/15-akun.md) | [rinci/01](rinci/01-umum-auth.md) | 10 |
| 16 | 101–103 Ternak | [screens/16](screens/16-ternak.md) | [rinci/03](rinci/03-ternak-data-timbang.md) | 18 |
| 17 | 104 · 105 Ternak Masuk | [screens/17](screens/17-ternak-masuk.md) | [rinci/03](rinci/03-ternak-data-timbang.md) | 7 |
| 18 | 106–108 Penimbangan | [screens/18](screens/18-penimbangan.md) | [rinci/03](rinci/03-ternak-data-timbang.md) | 13 |
| 19 | 109–113 Kesehatan & Karantina | [screens/19](screens/19-kesehatan.md) | [rinci/04](rinci/04-ternak-kesehatan-keluar.md) | 18 |
| 20 | 114 · 116–119 Ternak Keluar & Kematian | [screens/20](screens/20-ternak-keluar.md) | [rinci/04](rinci/04-ternak-kesehatan-keluar.md) | 16 |
| 21 | 201–206 Kandang & Mutasi | [screens/21](screens/21-kandang-mutasi.md) | [rinci/05](rinci/05-kandang.md) | 25 |
| 22 | 207–209 Serah Terima | [screens/22](screens/22-serah-terima.md) | [rinci/05](rinci/05-kandang.md) | 10 |
| 23 | 301–307 Stok & Pembelian | [screens/23](screens/23-stok.md) | [rinci/06](rinci/06-stok-pakan.md) | 29 |
| 24 | 308–310 Pemberian Pakan | [screens/24](screens/24-pemberian-pakan.md) | [rinci/06](rinci/06-stok-pakan.md) | 12 |
| 25 | 401–404 Pemotongan | [screens/25](screens/25-pemotongan.md) | [rinci/07](rinci/07-pemotongan-karkas.md) | 13 |
| 26 | 405 · 406 Karkas | [screens/26](screens/26-karkas.md) | [rinci/07](rinci/07-pemotongan-karkas.md) | 6 |
| 27 | 407–410 Cold Storage | [screens/27](screens/27-cold-storage.md) | [rinci/08](rinci/08-cold-storage-produk.md) | 13 |
| 28 | 411–413 Produk Daging | [screens/28](screens/28-produk-daging.md) | [rinci/08](rinci/08-cold-storage-produk.md) | 15 |
| 29 | 501–503 Customer | [screens/29](screens/29-customer.md) | [rinci/09](rinci/09-penjualan-order.md) | 13 |
| 30 | 504–506 Sales Order | [screens/30](screens/30-sales-order.md) | [rinci/09](rinci/09-penjualan-order.md) | 20 |
| 31 | 507 · 508 Nota Timbang | [screens/31](screens/31-nota-timbang.md) | [rinci/09](rinci/09-penjualan-order.md) | 7 |
| 32 | 509 · 510 Invoice | [screens/32](screens/32-invoice.md) | [rinci/10](rinci/10-penjualan-tagihan-kirim.md) | 10 |
| 33 | 511 · 512 Kwitansi | [screens/33](screens/33-kwitansi.md) | [rinci/10](rinci/10-penjualan-tagihan-kirim.md) | 8 |
| 34 | 513–515 Surat Jalan | [screens/34](screens/34-surat-jalan.md) | [rinci/10](rinci/10-penjualan-tagihan-kirim.md) | 11 |
| 35 | 516–518 Pembayaran | [screens/35](screens/35-pembayaran.md) | [rinci/10](rinci/10-penjualan-tagihan-kirim.md) | 14 |
| 36 | 519–521 Pengiriman & Jasa | [screens/36](screens/36-pengiriman.md) | [rinci/10](rinci/10-penjualan-tagihan-kirim.md) · [rinci/09](rinci/09-penjualan-order.md) (521) | 17 |
| 37 | 015 Penampil Dokumen | [screens/37](screens/37-penampil-dokumen.md) | [rinci/01](rinci/01-umum-auth.md) | 8 |
| 38 | 801 · 802 Laporan | [screens/38](screens/38-laporan.md) | [rinci/12](rinci/12-tugas-laporan.md) | 14 |

## Cara memakai

1. Salin **isi folder ini apa adanya** ke root repo Android: `AGENTS.md` di root, spesifikasi di `docs/spec/`. (Folder `_arsip/` berisi cadangan dua paket asli sebelum digabung — jangan ikut disalin; boleh dihapus.)
2. Salin `docs/spec/android-starter/` ke modul `:core:designsystem` (`ui/theme/*`) dan `:core:common` (`util/Format.kt`); sesuaikan package `id.afms.mobile`. Salin logo dari `docs/spec/assets/logo/` ke `res/` sesuai `DESIGN.md` §13.4.
3. Beri agent prompt dari `AGENTS.md` §4 per modul, mengikuti `TASK-PLAN.md` (mulai Fase 0).
4. Review hasil terhadap tabel *Varian layar* di `screens/NN` (= daftar preview/test wajib) dan rincian di `rinci/NN`.

## Keputusan konsistensi

Titik yang berbeda di antara kedua paket, dicek ke `prototype-src/`, dan nilai yang kini berlaku di seluruh paket:

| Topik | Paket android-spec | Paket design-md | **Berlaku** | Dasar |
|---|---|---|---|---|
| Cakupan | 446 artboard, termasuk ABK, Perpindahan, Performa, Gaji, Mitra, form Tugas, Kelola di Web, AFMS-115 | 418 artboard; menyebut modul itu “belum ada artboard” | **446 artboard**; modul tersebut dibangun dari `screens/04–11` | `canvas.json` |
| Singkatan Agustus | `Agu` | `Agt` | **`Agt`** | 6 kemunculan `Agt` di prototipe, 0 `Agu` |
| Bayangan | “elevasi 0 di mana-mana” | FAB & butir segmen aktif berbayang | **Datar, kecuali FAB melebar & butir segmen aktif** | `box-shadow` FAB di 25 komponen |
| Garis tombol sekunder | `#D1D5DB` | `#8A92A0` | **`#8A92A0`** | 175 vs 2 kemunculan |
| Teks chip tak terpilih | `#4B5563` | `#374151` | **`#374151` 500**, garis `#D1D5DB` | sumber prototipe |
| Lencana status | radius 10, 11/16 | h24 r12, titik 6, 12/16 600 + pil kecil h22 r11 11/14 | **Dua komponen**: `StatusBadge` (h24) dan `SmallPill` (h22) | sumber prototipe |
| Tombol tutup form | tidak disebut | form memakai ✕, daftar/detail memakai panah | **Form = ✕ `Tutup`**, daftar/detail = kembali; Ubah Profil & Ubah Password tetap panah kembali | 12 dari 13 form yang dicek memakai `Tutup` |
| AFMS-306 / 307 | “Form” | sheet | **Sheet** (tanpa rute) | `role="dialog"` di sumber |
| Awalan dokumen | memuat `TERIMA` | memuat `SERAH-TERIMA`, `SELISIH` | daftar di `DESIGN.md` §4 | hitung awalan di prototipe |
| Nama token warna | `primaryContainer` = `#FDF5F7` | `primaryContainer` = `#F9E5EA` | **`PrimaryContainer` = `#FDF5F7`** (terpilih), **`PrimaryContainerStrong` = `#F9E5EA`** (kotak ikon); `SurfaceMuted` = `#F3F4F6`, `SurfaceSubtle` = `#F9FAFB` | nama mengikuti starter Kotlin; hex identik |
| Skala fonta | sampai 200 % | sampai 130 % | **130 % tanpa teks terpotong; 200 % aksi utama tetap terjangkau** | gabungan keduanya |
| `minSdk` | 26 | 24+ | **26** | `Format.kt` memakai `java.time` |
| Lanskap | hanya Tampilan Laporan | Tampilan Laporan + penampil dokumen | **Hanya AFMS-802** | satu-satunya artboard 844 × 390 |
| Nama & rute layar | `<Komponen>Screen`, `snake_case` | rute berbasis ID bahasa Inggris | **`<Komponen>Screen` + `snake_case` + argumen**, tabel tunggal di `NAVIGATION.md` §7 | dipakai konsisten di 38 dokumen `screens/` |
| Login | 5 “layar” (`Desain-Awal-Main`, `Login-*`) | 1 layar, 5 keadaan | **1 `LoginScreen`, 5 state** | — |
| `Main` | layar Pendapatan | artboard Login | **`Main` = Pendapatan → `PendapatanScreen`**; Login = `Desain-Awal-Main` | `canvas.json` (kanvas terbaru) |
| Detail Mitra / Detail ABK | 3 layar terpisah per tab | — | **1 layar + tab** | judul artboard “tab Kontrak”, “tab Ledger”, “tab Perpindahan”, “tab Gaji” |
| Performa ABK | 2 layar (`Performa-Layar`, `Performa-ABK`) | — | **1 `PerformaScreen`**, varian menurut izin | judul artboard “untuk ABK · hanya skor sendiri” |
| Akhiran `-Layar` | `AbkLayarScreen`, `MitraLayarScreen`, … | — | **dibuang**: `AbkScreen`, `MitraScreen`, `PerpindahanScreen`, `PerformaScreen`, `GajiScreen`, `ProfitabilitasScreen` | `-Layar` bukan bagian nama layar |
| Tugas (704 / 705) | dua set artboard: `Tugas` + `Detail-Tugas` (interaktif, 10 varian, peran, sheet) **dan** `Tugas-Daftar` / `-Detail` / `-Selesai` / `-Verifikasi` (statis, 1 artboard masing-masing) | hanya set pertama | **Set `Tugas` + `Detail-Tugas`**; set statis ditandai DIGANTIKAN di `screens/06` | hanya set pertama yang punya state, peran, dan galat lengkap — lihat pertanyaan terbuka no. 1 |

## Pertanyaan terbuka (perlu jawaban produk/backend — jangan ditebak)

Default yang dipakai sampai ada jawaban ditulis miring.

1. **Tugas — foto bukti.** Set artboard statis menyebut “Foto bukti wajib diisi sebelum tugas dapat diselesaikan.” dan tombol `Mulai Tugas` / `Tandai Selesai`; set kanonik menyebut foto `(opsional)` dan tombol `Mulai Kerjakan` / `Selesai`. *Default: ikuti set kanonik; kewajiban foto ditegakkan server bila diperlukan.*
2. **AFMS-115 Catat Ternak Keluar**: titik masuk dilengkapi di `rinci/15` §P-10 (FAB di layar 114). **Perlu persetujuan**: mengganti dua kalimat prototipe di layar 114 yang masih berbunyi “tidak dicatat manual”. *Default: FAB dipasang, teks prototipe tidak diubah.*
3. **FAB `Buat Tugas`**: tampil untuk semua peran di artboard. *Default: hanya bila `can("task.manage")` dan server mengizinkan.*
4. **Performa ABK**: apa yang membedakan daftar semua ABK vs “Performa Saya” — izin mock tidak cukup (ABK dan Finance sama-sama `performance.view`). *Default: cakupan dari server; “Performa Saya” untuk akun yang terhubung ke Data ABK tanpa `performance.manage`.*
5. **Beranda Tim Cold Storage**: dilengkapi di `rinci/15` §P-12 (tanpa rupiah; belum punya ID `AFMS-NNN`). **Perlu persetujuan** isi seksi dan Aksi Cepat-nya.
6. **Daftar izin `management`, `cold-storage`, `auditor`** tidak ada di prototipe. *Default: dari server; perilaku UI di `RBAC.md` §5.*
7. **Sheet sumber item Karkas dan Paket / Lainnya**: dilengkapi di `rinci/15` §P-11. **Perlu konfirmasi**: karkas dijual utuh (berat terkunci).
8. **Menu ⋮ Detail Tugas**: dilengkapi di `rinci/15` §P-04. **Perlu konfirmasi** status mana yang boleh diubah/dibatalkan/dibuka lagi (transisi tetap diputuskan server).
9. **Bottom nav di layar detail**: Detail Mitra menampilkannya di ketiga tab (*default: ikuti artboard*); Detail ABK hanya di satu dari tiga tab (*default: tanpa bottom nav di semua tab*).
10. **Tautan kanvas daring** dari paket design-md (<https://claude.ai/artifact/CdQPtkP8yuxorTy6usLMmD>, `#artboard-<Nama>`) merujuk kanvas 418 artboard; beberapa nama artboard berbeda dari kanvas 446 (`Main`, `Pendapatan-Layar`, `Tugas-Selesai`). *Default: pakai `prototype-src/` sebagai acuan; tautan hanya alat bantu lihat.*
11. **Ubah ABK di HP**: artboard form ubah ada, tetapi Detail ABK tidak punya tombol Ubah dan catatannya berbunyi “Perubahan data ABK dilakukan di website.” Dilengkapi di `rinci/15` §P-06: tombol Ubah di Detail ABK + pemilih penempatan saat tambah. **Perlu persetujuan** — bila ditolak, tombol dihapus dan kalimat prototipe ditampilkan lagi.
12. **Nilai kewajiban Mitra & tab Ledger**: prototipe mencatat “belum tentu tampil untuk semua peran”. *Default: hanya bila `can("finance.view")`.*
13. **Detail Gaji**: status Draft/Disetujui, dialog Setujui, sheet pembayaran, dan slip dilengkapi di `rinci/15` §P-09. **Perlu konfirmasi**: pilihan metode (`Transfer` · `Tunai`) dan jenis dokumen `slip-gaji` di Penampil Dokumen.
14. **Form Tugas & Perpindahan**: mode “Tulis sendiri” dan pesan galat dilengkapi di `rinci/15` §P-05 dan §P-07.
15. **Kelola di Web**: URL tiap kartu dan izin per kartu belum didefinisikan.
16. **Logo**: berkas yang ada berlatar putih buram dan ikon aplikasinya belum berlapis; merah logo (±`#E9485E`) berbeda dari `Primary` `#B84A62`. Perlu versi transparan/vektor, ikon berlapis, dan kepastian warna merek (`DESIGN.md` §13.5). *Default: logo dipakai apa adanya di atas putih; warna antarmuka tidak diubah.*
17. Placeholder `[NAMA FARM KEDUA]`, `[LOKASI]`, `[KONTAK ADMIN FARM]`; multi-farm; offline; push; ekspor laporan; terjemahan EN → `ARCHITECTURE.md` §9.

**Tentang desain pelengkap (`rinci/15`)**: seluruhnya memakai komponen dan token yang sudah ada, tetapi **teksnya baru dan belum ditinjau tim produk**. Tinjau sebelum rilis; kode `P-NN` memudahkan pelacakan di commit.

## Batasan paket (jujur)

- **Kontrak API masih draf**: desain 199 endpoint untuk aplikasi ini ada di folder terpisah `afms-api/` (`afms-api/docs/`), belum disahkan tim produk/backend. Sampai disahkan, agent tetap memakai `FakeRepository`; bentuk DTO boleh mengikuti `afms-api/docs/endpoints/` agar peralihannya mudah.
- `screens/` diekstrak otomatis dari markup (urutan teks/tombol/input); ukuran pasti ada di `rinci/` dan `prototype-src/`. Tidak ada screenshot di paket ini.
- `rinci/13` dan `rinci/14` (Tim Kandang, Mitra, Kelola di Web, AFMS-115) ditulis langsung dari `prototype-src/`; artboard modul itu tipis (1–2 per layar, sebagian besar statis), jadi keadaan memuat/galat/sukses dan beberapa pesan validasi **tidak digambar**; semuanya dilengkapi di `rinci/15-desain-pelengkap.md`.
- Berkas Kotlin di `android-starter/` **belum pernah dikompilasi** di dalam proyek; perlakukan sebagai titik awal Fase 0 dan uji unit `Format.kt`.
- Nilai contoh (nama, nominal, tanggal) adalah data dummy.
