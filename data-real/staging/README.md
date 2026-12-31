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

## `mortality.csv`

85 kematian dari **MASTER DATA** (Status Hewan = Mati), disilangkan dengan sheet **HEWAN MATI** untuk penyebab
kematian. **Hanya 4 dari 85 eartag cocok** antar kedua sheet (format eartag beda total: `AF320` vs `H9453`/`74`
— dua sumber data berbeda, bukan satu). Keputusan pengguna (2026-12-07):

- **Semua 85 baris masuk** (tidak ada yang dikecualikan). 42 di antaranya tidak punya bobot tercatat sama
  sekali (umumnya Cempe/anak lahir mati sebelum sempat ditimbang) → diisi **placeholder 1 gram** (skema
  mewajibkan bobot > 0, CHECK constraint, jadi `0` ditolak database). Ini **BUKAN** bobot sebenarnya — ditandai
  jelas di `notes` tiap baris, dan kerugian finansial baris itu praktis Rp 0 karena placeholder-nya.
- **81 dari 85 baris**: penyebab diisi **`"Penyebab tidak tercatat (data historis)."`** (fakta jujur,
  bukan diagnosis karangan) karena HEWAN MATI tidak punya padanannya.
- **Tanggal kematian** memakai yang paling dekat yang diketahui, **tanpa offset hari dikarang**: HEWAN MATI jika
  cocok (1 baris) → tanggal timbang terakhir (9 baris) → tanggal masuk (33 baris). Disebutkan di `notes` tiap baris.
- **Harga per kg SELALU dari pengaturan farm** (Pengaturan → Umum → "Harga Default Kematian"), bawaan Rp 90.000
  bila belum diisi — isi dulu di web sebelum commit bila ingin angka kerugian lebih akurat untuk data historis ini.
- Status dibuat `reported` (menunggu persetujuan), **tidak** diasumsikan `approved` — setujui manual di web
  (AFMS-119/120) setelah commit bila sudah diperiksa.

## `weighings.csv`

849 riwayat timbang dari sheet **TIMBANG ULANG** (2 duplikat persis dihapus otomatis dari 851 baris asli).
**Tidak membuat ternak baru** — hanya menambah catatan timbang `routine` ke ternak yang **sudah ada** di farm
(hasil `import-real-livestock`/`import-real-sales`/`import-real-mortality`). Eartag yang belum ada di farm
dilewati & dilaporkan (≈317 baris, konsisten dengan baris yang sebelumnya dikecualikan di importer lain).
`livestock.last_weight_g`/`last_weighed_on` diperbarui ke bobot pada tanggal **terbaru** yang benar-benar
tersimpan (dibandingkan per baris, bukan ditimpa buta), jadi urutan baris di sheet tidak memengaruhi hasil akhir.
Aman dijalankan berulang: baris yang persis sama (eartag+tanggal+bobot) dilewati otomatis.

Jalankan **setelah** `import-real-livestock`, `import-real-sales`, dan `import-real-mortality` (perlu ternaknya
sudah ada dulu):
```bash
AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-weighings
AFMS_CONFIRM_IMPORT_REAL=yes AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-weighings --commit
```

## `transfers.csv`

296 mutasi kandang/blok dari sheet **PERPINDAHAN HEWAN** (bersih dari 306 baris asli). **Tidak membuat
dokumen MUTASI-…**: tabel `transfers` mewajibkan `pic_id`/`created_by` berupa akun pengguna nyata, yang tidak
bisa diisi jujur untuk data historis. Dicatat langsung sebagai `livestock_movements` (type `transfer_in`) ke
ternak yang **sudah ada** di farm; `livestock.pen_id`/`block_id` diperbarui ke lokasi pada mutasi **terbaru**
yang tersimpan. **Kolom "Alasan Pindah" dan "Penanggung Jawab" tidak disimpan** — tabel movement di skema tidak
punya kolom catatan bebas; datanya ada di sheet asli bila sewaktu-waktu dibutuhkan.

```bash
AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-transfers
AFMS_CONFIRM_IMPORT_REAL=yes AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-transfers --commit
```

## `health-quarantine.csv`

Dari sheet **RIWAYAT SAKIT** (71 baris) — sheet ini **tidak konsisten** secara umum (kolom "Obat/Tindakan" dan
"Blok Karantina" di banyak baris berisi angka sisa template, bukan data asli; pola sama dengan noise di sheet
invoice). Keputusan pengguna (2026-12-07): hanya impor subset **`Pindah Karantina = Ya`** (39 baris) — satu-
satunya bagian sheet yang terbukti konsisten penuh (blok, obat, tanggal semua masuk akal untuk ke-39 baris ini).
**32 baris sisanya (Pindah Karantina = Tidak/kosong) TIDAK diimpor** — datanya tidak bisa dipercaya.

Dicatat sebagai `health_records` + `quarantines` ke ternak yang **sudah ada** di farm. Catatan penting:
- **Blok asal/karantina diasumsikan berada di kandang terkini ternak** — sheet sumber tak menyebut nama
  kandang, hanya kode blok (mis. "F5"). Disebutkan jelas di `end_notes`.
- **Satu ternak = satu episode karantina aktif** (constraint database): bila sheet mencatat ternak sakit lagi
  sebelum episode sebelumnya sembuh, baris kedua dilewati & dilaporkan — tidak menimpa / tidak mengarang
  penyembuhan.
- Jenis penanganan diturunkan dari kolom "Jumlah Pengobatan" ("Suntik Ke 1" → ras master data "Suntik").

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

Kematian (`import-real-mortality`) — isi dulu **Harga Default Kematian** di web (Pengaturan → Umum) bila mau
angka kerugian akurat, baru jalankan:
```bash
AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-mortality
AFMS_CONFIRM_IMPORT_REAL=yes AFMS_IMPORT_FARM_ID=<farm_id> $C run --rm -v "$(pwd)/data-real:/data-real:ro" api import-real-mortality --commit
```
Setelah commit, buka **Kematian** di web/app dan **setujui** satu per satu (status dibuat `reported`, bukan
`approved` — ini keputusan manusia, bukan sesuatu yang saya asumsikan).

Aman dijalankan ulang (idempoten): eartag yang sudah ada di farm itu dilewati, tidak dobel.

## `feed-purchases.csv` + `feed-usage.csv` (Pakan)

Dari `DATA PAKAN ALFATIHAH FARM.xlsx`: sheet **PEMBELIAN PAKAN** (115 pembelian, Rp 191.940.000) dan **PEMAKAIAN PAKAN
HARIAN** (520 baris). Dibuat ulang dengan `node data-real/staging/tools/extract-feed.cjs`.

- Ditulis lewat layanan Kandang yang sama dengan input manual → stok, harga rata-rata, kartu stok, dan **Biaya sistem
  pembelian pakan** terbentuk otomatis (kartu Biaya dasbor ikut terisi).
- **PIC/petugas** = akun `AFMS_IMPORT_ACTOR_EMAIL` (Excel tidak menyebut akun aplikasi); dicatat di catatan tiap baris.
- **Saldo awal bernilai Rp 0** dibuat bila pemakaian di Excel mendahului/ melebihi pembelian yang tercatat: CF 83 kg
  (23 Jun, sebelum pembelian pertama 1 Jul), Kangkung 66,08 karung, Pollard 2 kg, Sentrat Sapi 18 kg (tidak pernah ada
  catatan pembeliannya). Harga tidak dikarang.
- **Dilewati**: 14 baris pemakaian 2–6 Des tanpa nama kandang (isi manual di aplikasi bila perlu) dan 25 baris kosong.
- Pembelian ke kandang yang belum ada di aplikasi (mis. "Kandang Bondowoso") tetap ditulis tanpa kandang + dicatat.
- Pratinjau = seluruh impor dijalankan lalu dibatalkan, jadi angkanya sama dengan commit. Aman diulang (penanda
  `[XLS-PAKAN-…]` di catatan). Pratinjau juga menampilkan jumlah pembelian/pemberian pakan yang **sudah diinput manual**
  di aplikasi per bulan — periksa agar Desember tidak dobel.

```bash
C="docker compose -f docker-compose.prod.yml --env-file .env.prod"
$C run --rm --no-deps -v "$(pwd)/data-real:/data-real:ro" -e AFMS_IMPORT_FARM_ID=<farm_id> -e AFMS_IMPORT_ACTOR_EMAIL=<email admin> api import-real-feed
$C run --rm --no-deps -v "$(pwd)/data-real:/data-real:ro" -e AFMS_IMPORT_FARM_ID=<farm_id> -e AFMS_IMPORT_ACTOR_EMAIL=<email admin> -e AFMS_CONFIRM_IMPORT_REAL=yes api import-real-feed --commit
```

## `births.csv` (Kelahiran)

Dari sheet **BREEDING  KELAHIRAN** (73 baris) via `node staging/tools/extract-births.cjs`. Perintah:
`api import-real-births [--commit]` (wajib `AFMS_IMPORT_FARM_ID`; commit + `AFMS_CONFIRM_IMPORT_REAL=yes`).

Keputusan pengguna (17 Des 2026):
- **Tidak membuat ternak baru.** Cempe yang sudah ada di farm diisi field **Tanggal lahir** + **induk** (bila
  kosong). Tanggal masuk & bobot awal **tidak** diubah (bobot awal ditimbang saat pendataan, bukan saat lahir —
  memundurkan tanggal masuk merusak ADG).
- Cempe yang tidak ada (7 lahir mati tanpa eartag, cempe tak terdaftar, `Cempe16` ganda) dilewati & dilaporkan.
- Pencocokan lewat eartag lama hanya untuk format `lama/baru` (garis miring) di MASTER DATA; token dengan `-`
  tidak dipakai; induk yang tercatat jantan tidak ditautkan.
- Cempe ber-asal `purchase` di aplikasi, atau yang lahir setelah tanggal masuknya, dilewati (data bertentangan).

Hasil uji dengan CSV staging: 49 tanggal lahir diisi, 23 induk ditautkan, 24 dilewati.

## `slaughter.csv` + `meat-sales.csv` (Pemotongan & penjualan daging)

Dari sheet **HEWAN KELUAR (PRODUKSI DAGING)** (132 ekor, 23 Sep–26 Okt) + MASTER DATA, dan
**PENJUALAN DAGING DOMBA** (7 invoice) via `node staging/tools/extract-slaughter.cjs`. Perintah:
`api import-real-slaughter [--commit]` (wajib `AFMS_IMPORT_FARM_ID`, `AFMS_IMPORT_ACTOR_EMAIL`; commit +
`AFMS_CONFIRM_IMPORT_REAL=yes`).

Keputusan pengguna (17 Des 2026):
- Pemotongan lewat layanan Pemotongan (batch per tanggal, alasan "sale", tanpa jasa potong → tanpa Biaya).
  Ternak yang belum ada dibuat dari MASTER DATA (masuk → dipotong).
- **Semua karkas dianggap sudah keluar cold storage** → status karkas `processed`, tanpa stok gudang.
- Ternak yang di aplikasi sudah berstatus lain (terjual/mati/aktif) **dilewati & dilaporkan**, tidak diubah.
- Penjualan daging = invoice `meat_cut` (baris "Daging domba" per kg + biaya chiller/driver/e-toll), lunas pada
  tanggal bayar Excel (metode "lainnya" — tidak tercatat di sumber), Pendapatan diposting. Stok tidak dikurangi.
  Customer "Yayasan Alfatihah" dibuat bertipe `institution` bila belum ada.

Hasil uji dengan CSV staging: 116 ekor dipotong di 9 batch, 7 konflik, 9 dilewati (eartag ganda);
7 invoice daging Rp 112.563.000.

## Blok kandang (`blocks.csv`)

Sumber: `data-real/Data Blok Kandang Alfatihah Farm.pdf` (DRAF; dipakai atas keputusan pengguna 18 Des 2026).
Kolom `pen,block,capacity` — 83 blok, 2.030 ekor: Kandang 1 (A1–E4, 410), Kandang 2 (A1–F7, 1.095),
Kandang Portable (P1–P21 @25, 525). Kapasitas pasangan "+" / rentang "–" dibagi rata sesuai asumsi PDF.

`api import-real-blocks [--commit]`: membuat kandang/blok yang belum ada (kode `K1-A1`, `K2-F7`, `KP-P1`;
Baris = huruf, Deret = angka) dan menyamakan kapasitas blok yang sudah ada. Kapasitas tidak diturunkan di bawah
jumlah ternak aktif (dilaporkan sebagai konflik). Kandang/blok di luar CSV tidak diubah.

**Kandang Bondowoso (`blocks-bondowoso.csv`)**: blok A–J, kapasitas 30 ekor per blok (total 300), menurut pengguna 31 Des 2026.
Tabel "Blok / Jumlah" dari pengguna adalah **jumlah ternak** per blok, bukan kapasitas: A 17, B 10, C 14, D 16, E 10, F 17, G 9, H 10, I 3,
J 2 (total 108). Versi 29 Des memakai angka itu sebagai kapasitas; menjalankan ulang perintah ini mengoreksinya.
Berkasnya terpisah supaya kapasitas kandang lain yang sudah diubah di web tidak tertimpa. Jalankan dengan
`AFMS_IMPORT_BLOCKS_CSV=data-real/staging/blocks-bondowoso.csv`. Ternak di kandang ini belum punya blok; perintah ini tidak
menempatkannya karena daftar eartag per blok tidak ada di sumber.

## Pemindahan Kandang 3 → Kandang Portable (`relocate.csv`)

Keputusan pengguna 18 Des 2026: Kandang 3 = Kandang Portable. Padanan urut nomor (`1-2→P1, 3→P2, …, 30-31→P21`).
Isi yang melebihi kapasitas blok tujuan (25) dipecah ke blok P terdekat yang masih punya sisa (jenis kelamin
lalu eartag; kelompok bisa tercampur → cek di lapangan).

`api import-real-relocate [--commit]` (jalankan setelah `import-real-blocks`): dokumen MUTASI jenis Kandang, alasan
Lainnya ("Penataan ulang blok sesuai data blok kandang"), tanggal hari ini, catatan `[XLS-PINDAH] …`. Lewat layanan
mutasi yang sama dengan aplikasi (riwayat lokasi, audit, cek kapasitas). Aman diulang.
Simulasi data staging: semua ternak Kandang 3 pindah, 29 dokumen mutasi, 8 pecahan, 0 tersisa.

## Master Obat dan Jenis Hewan & Harga (`medicines.csv`, `animal-types.csv`)

Disetujui pengguna 31 Des 2026.

- `medicines.csv` (`name,unit,aliases,notes`): 15 nama dari kolom "Obat / Tindakan" sheet RIWAYAT SAKIT
  (`DATABASE HEWAN ALFATIHAH FARM 2026.xlsx`). `aliases` = ejaan lain di catatan yang dianggap obat yang sama (pisah `;`).
  Ejaan belum dicocokkan dengan kemasan. **Satuan tidak ada di sumber**: `pcs` hanya isian sementara (kolomnya wajib).
  "Obat Cacing" tanpa merek tidak dimasukkan.
- `animal-types.csv` (`name,price_basis,price`): sheet tersembunyi HARGA (`PENJUALAN HEWAN ALFATIHAH FARM.xlsx`). Satuan harga tidak
  tertulis di sumber; dianggap per kg. Baris "Eceran" (lebih Rp 2.000–3.000) bukan jenis hewan, jadi tidak dimasukkan.

`api import-real-masters [--commit]`: tiap obat dibuat sebagai item Stok & Persediaan berkategori Obat (stok 0; inilah yang dibaca
pilihan obat di Kesehatan) dan sebagai Master Obat yang tertaut ke item itu. Hanya menambah: nama atau ejaan lain yang sudah ada
dilewati, dan harga yang sudah ada tidak diubah. Aman diulang. Wajib `AFMS_IMPORT_FARM_ID` dan `AFMS_IMPORT_ACTOR_EMAIL`.
Item baru berstok 0 tampil Habis di Beranda dan Stok & Persediaan sampai stoknya diisi lewat Pembelian atau Penyesuaian.

## Pembagian ternak tanpa blok ke blok (`placements-bondowoso.csv`)

Kolom `pen,block,count` = jumlah ternak yang seharusnya ada di blok (tabel "Blok / Jumlah" Kandang Bondowoso, total 108).
Keputusan pengguna 31 Des 2026: dibagi menurut jumlah saja, **tanpa daftar eartag**. Eartag di tiap blok karena itu belum tentu sama
dengan kondisi kandang; koreksi lewat Mutasi Hewan setelah dicek.

`api import-real-place [--commit]` (jalankan setelah `import-real-blocks`): mengambil ternak aktif kandang itu yang belum punya blok, urut
jenis kelamin lalu eartag, dan mengisi blok sampai jumlah di CSV. Dicatat sebagai Mutasi Hewan bertanggal hari ini dengan alasan
"Pembagian sementara; eartag belum dicocokkan". Ternak yang terkunci Sales Order atau pemotongan, sedang dimutasi, atau dikarantina tidak disentuh.
Ternak yang sudah punya blok tidak dipindah. Aman diulang. Wajib `AFMS_IMPORT_FARM_ID` dan `AFMS_IMPORT_ACTOR_EMAIL`.

Selisih jumlah: sumber memuat 109 baris Bondowoso, tetapi baris 1274 (S2780) dan 1304 (S2760/S2780) bertabrakan eartag sehingga dilewati
`import-real-livestock`. Yang masuk 107 ekor, jadi blok J terisi 1 dari 2 sampai kedua ternak itu dicek di kandang dan ditambahkan lewat aplikasi;
sesudahnya jalankan ulang perintah ini.
