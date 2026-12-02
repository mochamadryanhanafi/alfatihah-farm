# RBAC.md — Peran, izin, dan visibilitas (AFMS Mobile)

> Diekstrak dari logika prototipe (`Menu-Modul`, `Aksi-Cepat`, `Notifikasi`, `Akun`, dan 32 layar yang punya pengecekan peran).
> **Aturan emas:** server adalah otoritas izin. Aplikasi hanya **menyembunyikan** UI yang tidak relevan; setiap aksi tetap divalidasi server (403 → layar *Tidak memiliki akses*).

## 1. Peran

| Kode peran | Label di aplikasi | Beranda | Bottom nav (tengah · slot 4) | Catatan |
|---|---|---|---|---|
| `super-admin` | Super Admin | AFMS-003 | Aksi · Laporan | Izin `*` (semua). Aksi cepat 12 (digulir). |
| `farm-manager` | Farm Manager | AFMS-004 | Aksi · Laporan | Operasional kandang, tim, pemotongan; lihat Customer & Mitra (baca). Tidak melihat Invoice/Pembayaran/Biaya. |
| `abk` | ABK / Anak Kandang | AFMS-006 | Aksi · **Tugas** | Operasional lapangan. **Tanpa nilai rupiah**, tanpa Ternak Masuk, tanpa Gaji. Slot-4 bottom nav = **Tugas**. |
| `finance` | Finance / Admin | AFMS-005 | Aksi · Laporan | Penjualan & keuangan penuh, Biaya, Pendapatan, Profitabilitas, Gaji. Aksi cepat: Sales Order, Pembayaran, Biaya. |
| `management` | CEO / Management | AFMS-004 (varian) | Aksi · Laporan | **Hanya melihat** (tanpa tombol buat/catat/ubah) pada penjualan, biaya, pembayaran, pengiriman. Punya Audit Trail di Laporan. |
| `cold-storage` | Tim Cold Storage | desain pelengkap P-12 (`rinci/15-desain-pelengkap.md`; tidak ada artboard) | Aksi · *(kosong)* | Mengelola Cold Storage, Produk Daging, Pengiriman (konfirmasi berangkat/diterima). Slot-4 nav pada Pengiriman disembunyikan. |
| `auditor` | Auditor | AFMS-004 (varian, tanpa seksi Aksi Cepat di beranda) | Aksi · Laporan | Lihat saja. Hanya dirujuk di kode `Beranda-Manajer`; **tidak ada artboard khusus** — tanyakan produk sebelum membangun. |

Profil contoh di prototipe (data dummy, jangan di-hardcode): Farm Manager *Dian Prasetyo*, ABK *Agus Setiawan*, Finance *Sarah Wulandari*, Super Admin *Ahmad Fauzi*. Tautan **“Kelola di Web”** hanya tampil untuk peran selain ABK (`web: true`).

## 2. String izin (`permission`)

Format `domain.aksi`. Wildcard `domain.*` mencakup semua aksi domain; `*` mencakup semuanya. Algoritma prototipe:

```kotlin
fun Set<String>.can(p: String) = any { it == "*" || it == p || (it.endsWith(".*") && p.startsWith(it.dropLast(1))) }
```

| Peran | Izin (dari `Menu-Modul`) |
|---|---|
| `super-admin` | `*` |
| `farm-manager` | `dashboard.view`, `livestock.*`, `weighing.*`, `health.*`, `mortality.*`, `farm.*`, `transfer.*`, `handover.*`, `feed.*`, `batch.*`, `slaughter.*`, `carcass.view`, `inventory.view`, `variance.*`, `report.*`, `scan.use`, `exit.*`, `master.view`, `master.manage`, `partner.view`, `customer.view`, `employee.*`, `task.*`, `performance.*`, `payroll.view` |
| `abk` | `dashboard.view`, `livestock.view`, `weighing.*`, `health.view`, `health.manage`, `mortality.view`, `mortality.manage`, `farm.view`, `transfer.view`, `transfer.manage`, `transfer.receive`, `handover.*`, `feed.*`, `scan.use`, `exit.view`, `exit.manage`, `employee.view`, `task.view`, `task.manage`, `performance.view` |
| `finance` | `dashboard.view`, `livestock.view`, `customer.*`, `sales.*`, `invoice.*`, `payment.*`, `shipment.*`, `partner.*`, `settlement.*`, `finance.*`, `period.manage`, `report.*`, `variance.view`, `variance.manage`, `master.view`, `batch.view`, `inventory.view`, `scan.use`, `employee.view`, `performance.view`, `payroll.*` |
| `management`, `cold-storage` | **Tidak didefinisikan di prototipe.** Minta daftar izin dari backend (`GET /me` → `permissions[]`). Perilaku UI-nya (lihat §5) bisa diturunkan dari layar. |

> Implementasi: **jangan** menyalin tabel ini ke kode produksi. Ambil `permissions: List<String>` dari endpoint profil/login dan evaluasi dengan fungsi `can()` di atas. Tabel ini untuk uji & mock.

## 3. Katalog Modul → izin minimum (menu *Modul*)

Item tampil jika `can(izin)`; kelompok kosong disembunyikan.

| Kelompok | Item menu | Izin | Dokumen layar (rincian: lihat `README.md` §Daftar modul) |
|---|---|---|---|
| Ternak | Master Data | `livestock.view` | `screens/16-ternak.md` |
| | Ternak Masuk | `livestock.view` | `screens/17-ternak-masuk.md` |
| | Penimbangan | `weighing.view` | `screens/18-penimbangan.md` |
| | Kesehatan & Treatment | `health.view` | `screens/19-kesehatan.md` |
| | Karantina | `health.view` | `screens/19-kesehatan.md` |
| | Ternak Keluar | `exit.view` | `screens/20-ternak-keluar.md` |
| | Kematian | `mortality.view` | `screens/20-ternak-keluar.md` |
| Kandang | Data Kandang | `farm.view` | `screens/21-kandang-mutasi.md` |
| | Mutasi | `transfer.view` | `screens/21-kandang-mutasi.md` |
| | Serah Terima Shift | `handover.view` | `screens/22-serah-terima.md` |
| Stok & Persediaan | Stok & Persediaan | `feed.view` | `screens/23-stok.md` |
| | Pemberian Pakan | `feed.view` | `screens/24-pemberian-pakan.md` |
| Tim Kandang | Data ABK | `employee.view` | `screens/05-abk.md` |
| | Tugas | `task.view` | `screens/06-tugas.md` |
| | Perpindahan ABK | `employee.view` | `screens/07-perpindahan.md` |
| | Performa ABK | `performance.view` | `screens/08-performa.md` |
| | Gaji Tim Kandang | `payroll.view` | `screens/09-gaji.md` |
| Pemotongan & Gudang | Pemotongan | `slaughter.view` | `screens/25-pemotongan.md` |
| | Karkas | `carcass.view` | `screens/26-karkas.md` |
| | Cold Storage | `inventory.view` | `screens/27-cold-storage.md` |
| | Produk Daging Potong | `inventory.view` | `screens/28-produk-daging.md` |
| Penjualan | Customer | `customer.view` | `screens/29-customer.md` |
| | Sales Order | `sales.view` | `screens/30-sales-order.md` |
| | Jasa Aqiqah & Pupuk | `sales.view` | `screens/36-pengiriman.md` |
| | Nota Timbang | `sales.view` | `screens/31-nota-timbang.md` |
| | Invoice | `invoice.view` | `screens/32-invoice.md` |
| | Kwitansi | `payment.view` | `screens/33-kwitansi.md` |
| | Surat Jalan | `sales.view` | `screens/34-surat-jalan.md` |
| | Pembayaran | `payment.view` | `screens/35-pembayaran.md` |
| | Pengiriman | `shipment.view` | `screens/36-pengiriman.md` |
| Mitra & Keuangan | Mitra | `partner.view` | `screens/04-mitra.md` |
| | Biaya | `finance.view` | `screens/03-biaya.md` |
| | Pendapatan | `finance.view` | `screens/01-pendapatan.md` |
| | Profitabilitas | `finance.view` | `screens/02-profitabilitas.md` |

Modul “sering dipakai” (4 pintasan di layar Modul): `finance` → Sales Order, Invoice, Pembayaran, Biaya; peran lain → Penimbangan, Pemberian Pakan, Data Kandang, Tugas.

### Hasil evaluasi per peran (dari prototipe)

| Peran | Modul yang tampil |
|---|---|
| `super-admin` | Semua 7 kelompok (34 item) |
| `farm-manager` | Ternak (7), Kandang (3), Stok (2), Tim Kandang (5 termasuk Gaji), Pemotongan & Gudang (4), Penjualan → **Customer saja**, Mitra & Keuangan → **Mitra saja** |
| `abk` | Ternak (7), Kandang (3), Stok (2), Tim Kandang → Data ABK, Tugas, Perpindahan, Performa (**tanpa Gaji**) |
| `finance` | Ternak → Master Data & Ternak Masuk; Tim Kandang (Data ABK, Perpindahan, Performa, Gaji); Cold Storage & Produk Daging; Penjualan (9, penuh); Mitra & Keuangan (4, penuh) |

## 4. Aksi Cepat (tombol tengah bottom nav)

Sheet **Aksi Cepat**: tombol besar **Scan QR** (56 dp) lalu grid aksi.

| Aksi | `farm-manager` (9) | `abk` (8) | `finance` (3) | `super-admin` (12) |
|---|---|---|---|---|
| Timbang | ✔ | ✔ | | ✔ |
| Kesehatan | ✔ | ✔ | | ✔ |
| Pemberian Pakan | ✔ | ✔ | | ✔ |
| Mutasi | ✔ | ✔ | | ✔ |
| Serah Terima | ✔ | ✔ | | ✔ |
| Kematian | ✔ | ✔ | | ✔ |
| Ternak Masuk | ✔ | — | | ✔ |
| Pembelian | ✔ | ✔ | | ✔ |
| Tugas | ✔ | ✔ | | ✔ |
| Sales Order | | | ✔ | ✔ |
| Pembayaran | | | ✔ | ✔ |
| Biaya | | | ✔ | ✔ |

`cold-storage` tidak punya kolom di prototipe; isi Aksi Cepat-nya ada di desain pelengkap `rinci/15-desain-pelengkap.md` §P-12 (Penerimaan Manual, Cold Storage, Produk Daging, Pengiriman; tanpa tombol Scan QR kecuali ada `scan.use`).

## 5. Perilaku UI per peran (diturunkan dari layar)

| Aturan | Berlaku di | Sumber |
|---|---|---|
| **Sembunyikan semua nilai rupiah** untuk `abk` | Kematian (list, catat, detail), Pemberian Pakan (list, detail), Stok & Kartu Stok, Notifikasi (tanpa gaji/invoice/rupiah) | `Kematian`, `Catat-Kematian`, `Pemberian-Pakan`, `Detail-Pemberian-Pakan`, `Stok-Persediaan`, `Kartu-Stok` |
| Tombol **Ternak Masuk / tambah ternak** hanya `farm-manager`, `super-admin` | Daftar Ternak, Ternak Masuk | `bolehTambah` |
| Tombol **Ubah ternak** hanya `farm-manager`, `super-admin` | Detail Ternak | `bolehUbah` |
| Nilai **rupiah** di Detail Ternak hanya `finance`, `super-admin`; aksi (menu ⋮) disembunyikan untuk `finance` | Detail Ternak | `uang`, `bolehAksi` |
| **Hanya-lihat untuk `management`** (tanpa FAB/tombol aksi) | Biaya, Sales Order, Surat Jalan, Kwitansi, Pembayaran, Jasa & Pupuk, Pengiriman, Detail Invoice, Detail Pembayaran | `kelola = peran !== 'management'` |
| **Hanya-lihat untuk `farm-manager`** pada Cold Storage / Produk Daging | Cold Storage, Detail Produk | `kelola = peran !== 'farm-manager'` |
| Tombol **tambah/ubah Customer** hanya `finance`, `super-admin`. Di Detail Customer, baris riwayat (invoice/order) **bisa dibuka** (tautan `#99394E` + panah) kecuali untuk `farm-manager` (teks biasa, tanpa panah) | Customer, Detail Customer | `kelola`, `bolehBuka` |
| **Data ABK / Perpindahan**: kelola hanya `manajer` (= farm-manager/super-admin) | Data ABK (`AbkScreen`), Perpindahan ABK (`PerpindahanScreen`) | `kelola` |
| **Performa ABK**: pengelola melihat daftar skor semua ABK; ABK hanya skor sendiri (satu `PerformaScreen`, dua varian) | Performa ABK | artboard `Performa-Layar` vs `Performa-ABK` |
| **Mitra**: hanya baca untuk semua peran (kelola di web). Nilai kewajiban & tab Ledger hanya bila `can("finance.view")` (default; konfirmasi) | Mitra, Detail Mitra | `SCOPE-MOBILE-VS-WEB.md`, `rinci/14-mitra-web-keluar.md` |
| **Gaji**: `Setujui` / `Bayar` hanya `payroll.manage`; `payroll.view` hanya melihat | Gaji, Detail Gaji | `rinci/13-tim-kandang.md` §AFMS-712 |
| **Catatan manajer & nilai tambahan** Performa hanya `performance.manage`; ABK tidak menerima skor ABK lain maupun catatan manajer | Performa, Detail Performa | `rinci/13-tim-kandang.md` §AFMS-709–710 |
| **Tab Gaji** di Detail ABK dan menu Gaji Tim Kandang hanya bila `can("payroll.view")` | Detail ABK, Gaji | judul artboard `ABK-Detail-Gaji` |
| **Audit Trail** di Laporan hanya `management` & `super-admin`; `farm-manager` melihat 43 laporan tanpa Audit Trail | Pusat Laporan | `audit` |
| Pengiriman: `cold-storage` mengelola; `management` hanya melihat. Di Detail Pengiriman, tautan ke dokumen sumber berwarna `#99394E` (bisa dibuka) kecuali untuk `cold-storage` (teks biasa `#1F2937`) | Pengiriman, Detail Pengiriman | `kelola`, `bolehBuka` |
| Pencarian: placeholder & kategori hasil bergantung peran (`ABK`: “Cari eartag…” + riwayat eartag saja; lain: “Cari eartag, nama, atau nomor…”) | Pencarian | `petunjuk` |
| Tugas: ABK melihat **Tugas Saya** + kirim bukti; Farm Manager melihat **Semua** + verifikasi (setujui/tolak, catatan wajib). Verifikasi/Tolak hanya untuk bukan-ABK | Tugas, Detail Tugas | `abk` |
| **Modul Penjualan dan Keuangan tidak tersedia untuk ABK**; ABK tidak melihat rupiah/HPP/harga di pencarian, notifikasi, laporan, maupun detail | semua | `rinci/*` |
| **Kelola di Web** ditampilkan kecuali ABK | Akun | `web` |

## 6. Izin pada notifikasi

`Notifikasi` memfilter item berdasarkan izin: `super-admin: *`; `farm-manager: livestock.*, weighing.*, health.*, mortality.*, farm.*, transfer.*, handover.*, feed.*, variance.*, payroll.view`; `abk: livestock.view, weighing.*, health.view, health.manage, mortality.view, mortality.manage, farm.view, transfer.view, handover.*, feed.*`; `finance: livestock.view, invoice.*, payment.*, finance.*, variance.view, inventory.view, payroll.*`. Rupiah di teks notifikasi hanya jika `can("finance.view")`.

## 7. Implementasi Android yang disarankan

```kotlin
@Immutable data class Session(val userId: String, val role: String, val permissions: Set<String>, val farmId: String)
fun Session.can(p: String) = permissions.can(p)

@Composable fun RequirePermission(p: String, session: Session, content: @Composable () -> Unit) { if (session.can(p)) content() }
// Navigasi: tolak route jika !can(izin route) → navigate("status/akses")
// Data: repository mengembalikan DTO tanpa field rupiah untuk peran tanpa finance.view (defense in depth)
```

Uji wajib: snapshot tiap layar × peran (`@PreviewParameter`) untuk memastikan elemen terlarang **tidak ada di semantics tree**.

## 8. Lampiran — pengecekan peran per layar (otomatis dari prototipe)

Nama di kolom pertama adalah **nama komponen prototipe**; padanan Composable-nya ada di `NAVIGATION.md` §7. Kondisi `peran === …` di bawah adalah logika prototipe — di Android terjemahkan ke `can("izin")`, jangan membandingkan nama peran.

| Layar (komponen) | Kondisi di kode prototipe |
|---|---|
| `ABK-Layar` | `kelola = (this.props.peran ?? 'manajer') === 'manajer'` |
| `Beranda-Manajer` | `management = peran === 'management'`<br>`auditor = peran === 'auditor'` |
| `Biaya` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Cold-Storage` | `kelola = (this.props.peran ?? 'cold-storage') !== 'farm-manager'` |
| `Customer` | `kelola = peran === 'finance' \|\| peran === 'super-admin'` |
| `Daftar-Ternak` | `bolehTambah = peran === 'farm-manager' \|\| peran === 'super-admin'` |
| `Detail-Customer` | `kelola = peran === 'finance' \|\| peran === 'super-admin'`<br>`bolehBuka = peran !== 'farm-manager'` |
| `Detail-Invoice` | `bolehBayar = (this.props.peran ?? 'finance') !== 'management'` |
| `Detail-Kematian` | `abk = peran === 'abk'` |
| `Detail-Kwitansi` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Detail-Pembayaran` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Detail-Pemberian-Pakan` | `abk = peran === 'abk'` |
| `Detail-Pengiriman` | `kelola = peran !== 'management'`<br>`bolehBuka = peran !== 'cold-storage'` |
| `Detail-Produk` | `kelola = (this.props.peran ?? 'cold-storage') !== 'farm-manager'` |
| `Detail-Sales-Order` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Detail-Surat-Jalan` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Detail-Ternak` | `uang = peran === 'finance' \|\| peran === 'super-admin'`<br>`bolehAksi = !keluar && peran !== 'finance'`<br>`bolehUbah = peran === 'farm-manager' \|\| peran === 'super-admin'` |
| `Detail-Tugas` | `abk = peran === 'abk'` |
| `Jasa-Pupuk` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Kartu-Stok` | `abk = (this.props.peran ?? 'farm-manager') === 'abk'` |
| `Kematian` | `uang = peran !== 'abk'` |
| `Laporan` | `audit = peran === 'management' \|\| peran === 'super-admin'` |
| `Pembayaran` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Pemberian-Pakan` | `abk = peran === 'abk'` |
| `Pengiriman` | `kelola = peran !== 'management'` |
| `Perpindahan-Layar` | `kelola = (this.props.peran ?? 'manajer') === 'manajer'` |
| `Produk-Daging` | `kelola = (this.props.peran ?? 'cold-storage') !== 'farm-manager'` |
| `Sales-Order` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Stok-Persediaan` | `abk = peran === 'abk'` |
| `Surat-Jalan` | `kelola = (this.props.peran ?? 'finance') !== 'management'` |
| `Ternak-Masuk` | `bolehTambah = peran === 'farm-manager' \|\| peran === 'super-admin'` |
| `Tugas` | `abk = peran === 'abk'` |
