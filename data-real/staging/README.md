# data-real/staging — berkas antara impor data nyata ke produksi

**Ini data NYATA farm (bukan contoh/dummy).** Berbeda dari `dummy-data/` (fiktif, untuk FakeRepository Android),
folder ini hanya dipakai oleh perintah `afms-api import-real-livestock` untuk menulis ke database **produksi**.

## `livestock-active.csv`

Diekstrak dari `data-real/DATABASE HEWAN ALFATIHAH FARM 2026.xlsx`, sheet **MASTER DATA**, difilter
`Status Hewan = Aktif` (554 dari 1.385 baris — yang sudah **Terjual**/**Mati** belum diimpor, lihat §Lingkup).

Kolom & aturan pemetaan (disetujui pengguna 2026-12-07):

| Kolom CSV | Asal (MASTER DATA) | Catatan |
|---|---|---|
| `eartag_raw` | ID / Eartag Hewan, apa adanya | disimpan di `notes` bila berbeda dari `eartag` |
| `eartag` | ID / Eartag Hewan | bila mengandung `/` (format `lama/baru`, mis. `AF133-AF137/AF936`), dipakai **token setelah `/` terakhir** sebagai eartag aktif — ini riwayat ganti eartag, bukan ternak lain |
| `breed_name` | Jenis Hewan | disimpan apa adanya ke `breeds.name` (campuran ras & kelas umur: Cempe/Betina Tua/Merino/dst — API tidak punya field kelas umur terpisah) |
| `origin` | Asal | `Kelahiran`→`born_on_farm`, `Pembelian`→`purchase` |
| `initial_weight_kg` | Bobot Masuk/Lahir (kg) | `-` → dipakai Bobot Terkini sebagai gantinya (hanya 1 baris, lihat `problems` bila ada) |
| `problems` | — | **non-kosong = baris DILEWATI oleh importer**, tidak ditebak |

### Baris yang sengaja dilewati (lihat kolom `problems`)

- **14 baris, 7 pasang `eartag_tabrakan_dengan_baris_*`**: dua ekor berbeda di xlsx kebetulan diberi eartag
  baru yang sama persis (mis. baris 979 `K5446/A3827` dan baris 1138 `A3827` — bobot, blok, tanggal beda,
  jelas dua ekor). Ini tabrakan di data sumber Anda sendiri, bukan salah baca. **Perlu dicek manual di farm**
  (eartag mana yang sebenarnya dipakai) sebelum dimasukkan.

Jalankan `node dummy-data/../data-real/staging/../../<lihat riwayat percakapan>` — atau lebih mudah, lihat
baris CSV langsung — untuk mengoreksi lalu hapus tanda di `problems` pada baris yang sudah benar.

## Lingkup tahap ini

Hanya **554 ternak Aktif** (snapshot kondisi sekarang: ras, kandang/blok, bobot, 1× catatan masuk + maksimal
1× catatan timbang terkini). **Belum termasuk** (menyusul bersama modul Penjualan/Pemotongan agar
`status`/`Exit` konsisten dengan dokumen sumbernya, bukan ditebak):

- 745 ternak **Terjual** dan 85 **Mati** di MASTER DATA (butuh invoice/pemotongan/kematian asli sebagai
  sumber `Exit`, sesuai `02-ternak.md` §3 `exit_category`/`exit_source_type` — tidak bisa diisi manual tanpa
  dokumen itu);
- riwayat lengkap per kejadian dari sheet `HEWAN MASUK`, `TIMBANG ULANG`, `PERPINDAHAN HEWAN`,
  `RIWAYAT SAKIT`, `HEWAN MATI`, `BREEDING KELAHIRAN` (saat ini hanya snapshot awal+terkini per ekor);
- domain Pakan, Penjualan/Invoice, Surat Jalan, Jobdesk (berkas lain di `data-real/`).

## Cara regenerasi CSV ini dari xlsx

Skrip pembuat (`extract-active.mjs`, Node, tanpa dependensi — membaca xlsx lewat unzip + regex XML manual)
ada di riwayat percakapan yang membuat berkas ini; minta agen menulis ulang bila xlsx sumber berubah.

## `sales-invoices.csv` + `sales-livestock.csv`

Penjualan ternak **hidup** (bukan karkas/produk daging — itu domain Pemotongan, belum dikerjakan). Diekstrak
dari `PENJUALAN HEWAN ALFATIHAH FARM.xlsx` sheet **PENJUALAN DOMBA** (per ekor, 556 baris `Bentuk Jual=Hidup`),
disilangkan dengan **MASTER DATA** (info masuk: ras, asal, kandang awal) dan `DATABASE HEWAN...`/`INVOICE JUAL
DOMBA...xlsx` (nomor invoice). 532/556 baris bersih → **20 invoice**.

Keputusan pengguna (2026-12-07):

- **Nomor invoice/kwitansi/pembayaran dibuat SERVER** (`INV-/KW-/BAYAR-YYYY-MM-NNNN` via docseq), **bukan**
  nomor asli farm (`IJ-0001/SI/AFB/VII/2026` dst). Nomor asli disimpan di `invoices.customer_po` (satu-satunya
  field teks bebas yang tersedia di skema invoice untuk ini) dan di `notes` tiap `livestock_exits`/catatan ternak.
- **Harga per kg dihitung ulang** (`Total Jual/Ekor ÷ Bobot Hidup`), bukan dibaca langsung dari kolom
  "Harga Beli/Jual per Kg" di sheet asli — kolom itu posisinya tidak konsisten di sebagian baris (ketidakrapian
  pengisian sheet mereka sendiri, bukan salah baca).
- **Tanggal bayar historis tidak presisi** di sumber (kolom "Tanggal Bayar" sering kosong/nyasar) → disamakan
  dengan tanggal invoice, ditandai jelas di catatan pembayaran.

### Baris yang dilewati (lihat kolom `problems` di `sales-livestock.csv`)
- `eartag_tidak_ada_di_master_data` (6): ID di sheet penjualan tak ketemu di MASTER DATA ternak.
- `status_master_data_*_bukan_terjual` (6): eartag ada tapi masih berstatus Aktif di MASTER DATA (kemungkinan
  dijual lalu dibeli lagi, atau salah catat).
- `eartag_terjual_ganda_baris_*` (8, 4 pasang): eartag hasil akhir sama antara dua baris berbeda (tabrakan
  penomoran farm sendiri, sama seperti di `livestock-active.csv`).

### Yang BELUM termasuk
- **58 baris "Karkas"** (penjualan produk daging/karkas) di sheet yang sama — domain Pemotongan & Cold Storage,
  menyusul terpisah.
- **Surat Jalan** (12 sheet cetak) & **Pengiriman** — belum dibuatkan `delivery_notes`/`shipments` (field opsional
  di skema, aman ditunda; data tujuan/kendaraan/driver belum diekstrak).
- Invoice yang belum lunas (`IJ-0026`) tetap dibuat berstatus `unpaid` tanpa kwitansi/pembayaran — benar sesuai
  catatan sumbernya.

## Cara menjalankan impor (di server produksi)

```bash
C="docker compose -f docker-compose.prod.yml --env-file .env.prod"
# 1) Cari farm_id produksi (farm asli, BUKAN Farm Contoh):
$C exec db psql -U postgres -c "SELECT id, name FROM farms;"

# 2) Dry-run WAJIB dulu — hanya membaca & mencetak laporan, tidak menulis apa pun:
AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm api import-real-livestock

# 3) Periksa laporan (jumlah ditulis, dilewati, master data baru: ras/supplier/kandang/blok).
#    Blok baru dibuat dengan kapasitas PROVISIONAL = 1 ekor — perbaiki di web (Pengaturan Kandang) setelah commit.

# 4) Baru commit setelah laporan dry-run diperiksa dan backup sudah dibuat:
./deploy/backup.sh
AFMS_CONFIRM_IMPORT_REAL=yes AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm api import-real-livestock --commit
```

Penjualan (`import-real-sales`) sama polanya, dry-run dulu lalu `--commit`:
```bash
AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm api import-real-sales
AFMS_CONFIRM_IMPORT_REAL=yes AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm api import-real-sales --commit
```
Boleh dijalankan sebelum atau sesudah `import-real-livestock` (dua domain terpisah, tidak saling bergantung —
ternak yang terjual dibuat langsung oleh `import-real-sales` sendiri, bukan diambil dari hasil
`import-real-livestock`).

Aman dijalankan ulang (idempoten): eartag yang sudah ada di farm itu dilewati, tidak dobel.
