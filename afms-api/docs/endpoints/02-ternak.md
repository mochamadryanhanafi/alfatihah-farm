# 02 · Ternak — Master Data, Ternak Masuk, Penimbangan, Kesehatan, Karantina, Ternak Keluar, Kematian

Mengikuti `../API-CONVENTIONS.md` (amplop, galat, idempotensi, izin, 💰). Dokumen ini hanya menulis hal yang spesifik modul. Sumber kebutuhan: `docs/spec/rinci/03-ternak-data-timbang.md`, `rinci/04-ternak-kesehatan-keluar.md`, `rinci/14-mitra-web-keluar.md` §AFMS-115, `rinci/15-desain-pelengkap.md` §P-02 & §P-10, `screens/11`, `screens/16`–`20`.

## 1. Cakupan

| ID layar | Layar | Paket handler |
|---|---|---|
| AFMS-101 | Master Data Ternak + sheet Filter | `livestock` |
| AFMS-102 | Detail Ternak (tab Ringkasan / Bobot / Kesehatan / Mutasi / Dokumen) | `livestock` |
| AFMS-103 | Ubah Ternak | `livestock` |
| AFMS-104 · 105 | Ternak Masuk (daftar) · Catat Ternak Masuk | `intake` |
| AFMS-106 · 107 · 108 | Penimbangan · Input Timbang · sheet Koreksi Bobot | `weighing` |
| AFMS-109 · 110 · 111 | Kesehatan & Treatment · Catat Kesehatan · Detail Kesehatan | `health` |
| AFMS-112 · 113 | Karantina · Detail Karantina + sheet Akhiri Karantina | `quarantine` |
| AFMS-114 · 115 · 116 | Ternak Keluar (pantau) · Catat Ternak Keluar (P-10) · Rincian Ternak Keluar | `exit` |
| AFMS-117 · 118 · 119 | Kematian · Catat Kematian · Detail Kematian | `mortality` |
| P-02 | Sheet pemilih: Ternak, Ras, Jenis penanganan, Penyakit/keluhan | `lookup` |

**Di luar cakupan** (tidak ada di spesifikasi layar / khusus web): hapus ternak, void/pembatalan catatan timbang–kesehatan–kematian–ternak keluar, penolakan laporan kematian, ubah catatan kesehatan (lihat §6 Q-07), unggah dokumen ternak dari aplikasi (lihat §6 Q-10), pembuatan karantina langsung (karantina hanya terbentuk dari Catat Kesehatan, Ternak Masuk ke blok karantina, atau Mutasi).

Semua endpoint di dokumen ini berlingkup farm (`X-Farm-Id` wajib). Tidak ada lingkup-diri: semua peran berizin melihat seluruh data farm aktif.

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/livestock` | `livestock.view` | AFMS-101 | `livestock.List` | |
| GET | `/v1/livestock/resolve` | `livestock.view` | AFMS-107, 110, 118 | `livestock.ResolveEartag` | |
| GET | `/v1/livestock/{id}` | `livestock.view` | AFMS-102, 103 | `livestock.Get` | |
| PATCH | `/v1/livestock/{id}` | `livestock.manage` | AFMS-103 | `livestock.Update` | |
| GET | `/v1/livestock/{id}/weighings` | `livestock.view` | AFMS-102 (tab Bobot) | `livestock.ListWeighings` | |
| GET | `/v1/livestock/{id}/health-records` | `livestock.view` | AFMS-102 (tab Kesehatan) | `livestock.ListHealthRecords` | |
| GET | `/v1/livestock/{id}/movements` | `livestock.view` | AFMS-102 (tab Mutasi) | `livestock.ListMovements` | |
| GET | `/v1/livestock/{id}/documents` | `livestock.view` | AFMS-102 (tab Dokumen) | `livestock.ListDocuments` | |
| GET | `/v1/livestock-intakes` | `livestock.view` | AFMS-104 | `intake.List` | |
| POST | `/v1/livestock-intakes` | `livestock.manage` | AFMS-105 | `intake.Create` | 🔁 |
| GET | `/v1/weighings` | `weighing.view` | AFMS-106 (tab Hasil Timbang) | `weighing.List` | |
| GET | `/v1/weighings/overdue` | `weighing.view` | AFMS-106 (tab Belum Ditimbang) | `weighing.ListOverdue` | |
| POST | `/v1/weighings` | `weighing.manage` | AFMS-107 | `weighing.Create` | 🔁 |
| POST | `/v1/weighings/{id}/correct` | `weighing.manage` | AFMS-108 | `weighing.Correct` | 🔁 |
| GET | `/v1/health-records` | `health.view` | AFMS-109 | `health.List` | |
| POST | `/v1/health-records` | `health.manage` | AFMS-110 | `health.Create` | 🔁 |
| GET | `/v1/health-records/{id}` | `health.view` | AFMS-111 | `health.Get` | |
| POST | `/v1/health-records/{id}/mark-recovered` | `health.manage` | AFMS-111 | `health.MarkRecovered` | 🔁 |
| GET | `/v1/quarantines` | `health.view` | AFMS-112 | `quarantine.List` | |
| GET | `/v1/quarantines/{id}` | `health.view` | AFMS-113 | `quarantine.Get` | |
| POST | `/v1/quarantines/{id}/end` | `health.manage` | AFMS-113 (sheet Akhiri) | `quarantine.End` | 🔁 |
| GET | `/v1/livestock-exits` | `exit.view` | AFMS-114 | `exit.List` | |
| POST | `/v1/livestock-exits` | `exit.manage` | AFMS-115 | `exit.Create` | 🔁 |
| GET | `/v1/livestock-exits/{id}` | `exit.view` | AFMS-116 | `exit.Get` | |
| GET | `/v1/mortalities` | `mortality.view` | AFMS-117 | `mortality.List` | |
| GET | `/v1/mortalities/defaults` | `mortality.manage` | AFMS-118 | `mortality.Defaults` | |
| POST | `/v1/mortalities` | `mortality.manage` | AFMS-118 | `mortality.Create` | 🔁 |
| GET | `/v1/mortalities/{id}` | `mortality.view` | AFMS-119 | `mortality.Get` | |
| POST | `/v1/mortalities/{id}/approve` | `mortality.approve` | AFMS-119 | `mortality.Approve` | 🔁 |
| GET | `/v1/lookups/livestock` | `livestock.view` | AFMS-103, 105, 115 (P-02) | `lookup.Livestock` | |
| GET | `/v1/lookups/breeds` | `livestock.view` | AFMS-101 (Filter), 103, 105 | `lookup.Breeds` | |
| GET | `/v1/lookups/treatment-types` | `health.view` | AFMS-110 | `lookup.TreatmentTypes` | |
| GET | `/v1/lookups/health-complaints` | `health.view` | AFMS-110 | `lookup.HealthComplaints` | |
| GET | `/v1/lookups/mortality-causes` | `mortality.view` | AFMS-118 | `lookup.MortalityCauses` | |

Catatan izin (rinci di §6): `livestock.manage` dan `mortality.approve` tidak tertulis harfiah di `RBAC.md` tetapi tercakup wildcard `livestock.*` / `mortality.*` milik `farm-manager` dan `*` milik `super-admin`; `abk` (hanya `livestock.view`, `mortality.view`, `mortality.manage`) dan `finance` (hanya `livestock.view`) otomatis tidak lolos — sesuai `bolehTambah`, `bolehUbah`, dan tombol `Setujui` di prototipe.

## 3. Enum

Label Indonesia hanya untuk acuan pemetaan di aplikasi; API tidak mengirim label.

**`livestock_status`** — status ternak (lencana AFMS-101/102)

| Nilai | Label | Catatan |
|---|---|---|
| `active` | Aktif | masih di populasi farm |
| `dead` | Mati | dari laporan kematian |
| `sold_alive` | Terjual Hidup | dari invoice terbit |
| `slaughtered` | Dipotong ⚠ | label dipinjam dari kategori Ternak Keluar; lencana Master Data tidak digambar |
| `exited` | Keluar ⚠ | keluar manual (hibah / pindah farm / lainnya); lencana tidak digambar |

**`sex`**: `male` Jantan · `female` Betina.

**`livestock_condition`**: `healthy` Sehat · `sick` Sakit · `weak` Lemah · `nursing` Menyusui · `weaned` Sapih · `adapting` Adaptasi Ternak Baru.

**`livestock_origin`**: `purchase` Pembelian · `born_on_farm` Lahir di Farm · `partner_consignment` Titipan Mitra.

**`weighing_type`**: `initial` Bobot awal · `routine` Rutin.

**`weighing_correction_state`**: `none` (tanpa lencana) · `corrected` Dikoreksi (catatan pengganti yang berlaku) · `superseded` (catatan lama; tidak tampil bawaan).

**`health_status_after`**: `active` Aktif · `quarantine` Karantina. (`Mati` di form **tidak pernah dikirim** — aplikasi mengalihkan ke AFMS-118.)

**`quarantine_status`**: `active` Karantina · `cleared` Clearance · `dead` Mati.

**`quarantine_source`**: `health_record` · `intake` · `transfer` (asal terbentuknya episode; tanpa label).

**`quarantine_destination`** (pilihan `Setelah karantina`): `origin_block` Kembali ke blok asal · `other_pen` Pindah ke kandang lain · `stay` Tetap di blok ini.

**`exit_category`**

| Nilai | Label | Sumber | Bisa dipilih di AFMS-115 |
|---|---|---|---|
| `sold` | Terjual | `invoice` | tidak |
| `slaughtered` | Dipotong | `slaughter` | tidak |
| `dead` | Mati | `mortality` | tidak |
| `grant` | Hibah | `manual` | ya (bawaan) |
| `farm_transfer` | Pindah Farm (segmen form: `Pindah farm`) | `manual` | ya |
| `other` | Lainnya | `manual` | ya |

**`exit_source_type`**: `invoice` Invoice · `slaughter` Pemotongan · `mortality` Kematian · `manual` (tanpa baris referensi).

**`mortality_status`**: `reported` Dilaporkan · `approved` Disetujui.

**`movement_type`** (tab Mutasi): `intake` Masuk · `transfer_in` Mutasi Masuk · `transfer_out` Mutasi Keluar.

## 4. Skema

Semua bobot integer gram (`_weight_g`). Field 💰 **dihilangkan dari JSON** bila izin pembukanya tidak dimiliki.

### 4.1 Objek bersama

**`Location`** — posisi kandang/blok (`Kandang 2 · A1`)

| Field | Tipe | Keterangan |
|---|---|---|
| `pen_id` | ID | kandang |
| `pen_name` | string | `Kandang 2` |
| `block_id` | ID \| null | blok (boleh kosong) |
| `block_code` | string \| null | `A1` |
| `is_quarantine_block` | boolean | blok bertipe karantina |

**`LivestockRef`** — kartu tautan ternak / kartu ternak ditemukan

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `eartag` | string | |
| `sex` | `sex` | |
| `breed_name` | string \| null | ras |
| `status` | `livestock_status` | |
| `location` | `Location` \| null | lokasi sekarang; untuk ternak keluar = lokasi terakhir |

**`PersonRef`**: `{ "id": ID, "name": string }` — petugas / pencatat / penyetuju.

### 4.2 `Livestock` (butir daftar AFMS-101)

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `eartag`, `sex`, `breed_name`, `status`, `location` | | seperti `LivestockRef` |
| `condition` | `livestock_condition` | lencana kondisi (kecuali `healthy`) |
| `is_quarantined` | boolean | lencana `Karantina` |
| `last_weight_g` | integer \| null | bobot terakhir |
| `exit_date` | tanggal \| null | terisi bila sudah keluar (`Keluar 10 Nov 2026`) |

### 4.3 `LivestockDetail` (AFMS-102/103) — `Livestock` ditambah:

| Field | Tipe | Keterangan |
|---|---|---|
| `photo_url` | string \| null | URL bertanda tangan ≤ 5 menit |
| `breed` | `{id,name}` \| null | untuk prefill form |
| `birth_date` | tanggal \| null | usia dihitung aplikasi |
| `eartag_color` | string \| null | |
| `origin` | `livestock_origin` | |
| `supplier` / `partner` | `{id,name}` \| null | sumber sesuai `origin` |
| `dam` | `{id,eartag}` \| null | induk |
| `entry_date` | tanggal | tanggal masuk |
| `initial_weight_g` | integer | bobot awal (hanya-baca) |
| `last_weighed_on` | tanggal \| null | `ditimbang 10 Nov 2026` |
| `weight_gain_g` | integer | `last − initial` (boleh negatif) |
| `adg_g_per_day` | number \| null | `151` g/hari |
| `located_since` | tanggal \| null | `sejak 10 Sep 2026` |
| `active_quarantine_id` | ID \| null | episode berjalan |
| `current_activities` | objek[] | dokumen yang sedang memakai ternak ini, lihat di bawah; `[]` bila tidak ada |
| `notes` | string \| null | |
| `purchase_price_amount` 💰 | integer \| null | `finance.view` |
| `accumulated_cost_amount` 💰 | integer | `finance.view`; termasuk harga beli |
| `exit` | objek \| null | `{ exit_id, category, date, exit_weight_g, cause }` — banner `Sudah keluar: …` & baris Tanggal/Alasan/Bobot keluar |
| `version` | integer | untuk `PATCH` |
| `allowed_actions` | string[] | lihat §5.3 |

**`current_activities[]`** — `{ kind, id, number, status, date }`. Dipakai web untuk tautan “Status Sekarang”. Tanpa nominal dan tanpa nama customer.

| `kind` | Dokumen (`id`, `number`) | Kapan muncul | `status` | Izin |
|---|---|---|---|---|
| `sales_order` | Sales Order | ternak ada di Sales Order yang tidak dibatalkan (termasuk draft, dan sesudah terjual) | status Sales Order (`05`) | `sales.view` |
| `shipment` | `id` pengiriman, `number` nomor Surat Jalan | ada di surat jalan terbit yang pengirimannya tidak dibatalkan | `shipment_status` (`05`) | `shipment.view` |
| `slaughter_batch` | batch potong | batch masih mengunci ternak | status batch (`04`) | `slaughter.view` |
| `transfer` | Mutasi | mutasi `sent` dan ternak ini belum diterima | `sent` | `transfer.view` |

Urutan tetap seperti tabel. Butir yang izinnya tidak dimiliki pemanggil **dihilangkan**. Karantina dan ternak keluar tidak diulang di sini: pakai `active_quarantine_id` dan `exit`.

### 4.4 `Intake` (butir AFMS-104)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | id catatan masuk |
| `livestock` | `LivestockRef` | ketuk → AFMS-102 |
| `entry_date` | tanggal | pengelompokan per tanggal |
| `initial_weight_g` | integer | |
| `origin` | `livestock_origin` | |
| `source_name` | string \| null | nama supplier / mitra / eartag induk; `null` → aplikasi menampilkan label asal (`Lahir di farm`) |
| `placement` | `Location` | penempatan saat masuk |

### 4.5 `Weighing`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `livestock` | `LivestockRef` | |
| `date` | tanggal | |
| `type` | `weighing_type` | |
| `weight_g` | integer | |
| `previous_weight_g` | integer \| null | `Sebelumnya 38,5 kg`; `null` untuk `initial` |
| `delta_weight_g` | integer \| null | `weight − previous` |
| `delta_percent` | number \| null | 1 desimal |
| `is_unusual` | boolean | lencana `Tidak wajar` |
| `correction_state` | `weighing_correction_state` | lencana `Dikoreksi` bila `corrected` |
| `correction` | objek \| null | `{ replaces_id, previous_weight_g, reason, corrected_by: PersonRef, corrected_at }` pada catatan pengganti |
| `officer` | `PersonRef` | petugas |
| `notes` | string \| null | |
| `created_at` | waktu | |
| `allowed_actions` | string[] | `["correct"]` atau `[]` |

**`OverdueLivestock`** (tab Belum Ditimbang): `livestock: LivestockRef`, `last_weight_g`, `last_weighed_on: tanggal|null` (`null` = `Belum pernah ditimbang sejak masuk`), `days_since_last_weighing: integer|null`.

### 4.6 `HealthRecord`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `livestock` | `LivestockRef` | satu catatan = satu ternak |
| `date` | tanggal | |
| `treatment_type` | `{id,name}` | jenis penanganan (master data) |
| `complaint` | string \| null | penyakit / keluhan |
| `action` | string \| null | tindakan |
| `medicine` | `{id,name}` \| null | item stok obat |
| `dose` | string \| null | teks bebas (`2 ml`) |
| `result_notes` | string \| null | hasil / catatan (`Hasil: Cleared` dirangkai aplikasi) |
| `officer` | `PersonRef` | |
| `status_after` | `health_status_after` | |
| `is_recovered` | boolean | banner `Sudah ditandai sembuh` |
| *hanya detail:* `quarantine` | `{ id, location: Location }` \| null | baris `Blok karantina` |
| *hanya detail:* `recovered_at`, `recovered_by` | waktu \| null, `PersonRef` \| null | |
| *hanya detail:* `recorded_by`, `created_at` | `PersonRef`, waktu | jejak `Dicatat oleh …` |
| *hanya detail:* `allowed_actions` | string[] | `["mark_recovered"]` atau `[]` |

### 4.7 `Quarantine`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | episode |
| `livestock` | `LivestockRef` | |
| `status` | `quarantine_status` | |
| `source` | `quarantine_source` | |
| `quarantine_location` | `Location` | blok karantina |
| `origin_location` | `Location` \| null | blok asal (`null` bila masuk langsung dari Ternak Masuk) |
| `start_date` | tanggal | |
| `end_date` | tanggal \| null | |
| `duration_days` | integer | berjalan: hari ke-N (mulai = hari ke-1); selesai: lama total |
| `complaint` | string \| null | kondisi (`Nafsu makan turun`, `Adaptasi ternak baru` dirangkai aplikasi dari `source=intake`) |
| `last_health_record` | `HealthRecord` (ringkas) \| null | penanganan terakhir selama episode |
| `officer` | `PersonRef` \| null | petugas penanganan terakhir / pembuat episode |
| *hanya detail:* `is_health_cleared` | boolean \| null | `null` selama berjalan |
| *hanya detail:* `destination` | `quarantine_destination` \| null | |
| *hanya detail:* `end_transfer` | `{id,number}` \| null | mutasi otomatis saat diakhiri |
| *hanya detail:* `end_notes` | string \| null | |
| *hanya detail:* `health_records` | `HealthRecord[]` (ringkas) | seksi `Penanganan Selama Karantina`, terbaru di atas |
| *hanya detail:* `allowed_actions` | string[] | `["end"]` atau `[]` |

### 4.8 `Exit`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `number` | string | `KELUAR-2026-11-0001` |
| `livestock` | `LivestockRef` | |
| `category` | `exit_category` | |
| `date` | tanggal | |
| `origin_location` | `Location` \| null | `Kandang asal` |
| `exit_weight_g` | integer \| null | `—` bila kosong (manual) |
| `source` | objek | `{ type: exit_source_type, id: ID\|null, number: string\|null, customer_name: string\|null, can_open: boolean }` — `can_open` = pengguna berizin membuka dokumen sumber (`invoice.view` / `slaughter.view` / `mortality.view`) |
| *hanya detail:* `last_weight_g` | integer \| null | `Bobot terakhir` |
| *hanya detail:* `customer` | `{id,name}` \| null | hanya `sold` |
| *hanya detail:* `pic` | `PersonRef` \| null | PIC transaksi sumber / `Dicatat oleh` untuk manual |
| *hanya detail:* `cause` | string \| null | hanya `dead` (`Mati: kembung` dirangkai aplikasi) |
| *hanya detail:* `destination` | string \| null | `Tujuan` (manual) |
| *hanya detail:* `notes` | string \| null | manual |
| *hanya detail:* `recorded_at` | waktu | jejak `Tercatat otomatis … · 4 Nov 2026 14.20` |
| *hanya detail:* `allowed_actions` | string[] | selalu `[]` (baca-saja) |

Tidak ada field uang pada `Exit` (harga jual tidak dikirim di modul ini).

### 4.9 `Mortality`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `number` | string | `MATI-2026-11-0002` |
| `livestock` | `LivestockRef` | `location` = lokasi saat mati |
| `date` | tanggal | |
| `death_weight_g` | integer | |
| `cause` | string | |
| `officer` | `PersonRef` | |
| `status` | `mortality_status` | |
| `loss_amount` 💰 | integer | estimasi kerugian; `finance.view` **atau** `mortality.approve` |
| *hanya detail:* `price_per_kg_amount` 💰 | integer | izin sama |
| *hanya detail:* `notes` | string \| null | |
| *hanya detail:* `photo_url` | string \| null | URL bertanda tangan ≤ 5 menit |
| *hanya detail:* `exit_id` | ID | catatan Ternak Keluar otomatis |
| *hanya detail:* `reported_by`, `created_at` | `PersonRef`, waktu | jejak `Dilaporkan oleh …` |
| *hanya detail:* `approved_by`, `approved_at` | `PersonRef` \| null, waktu \| null | banner `Disetujui oleh …` |
| *hanya detail:* `allowed_actions` | string[] | `["approve"]` atau `[]` |

## 5. Endpoint

Galat umum (§6 konvensi: `400/401/403/404/426/429/500/503`) berlaku di semua endpoint dan tidak diulang. Tabel *Galat khusus* hanya memuat yang spesifik. Pesan bertanda ⚠ = kalimat baru (tidak ada di spesifikasi layar).

Aturan validasi bersama:

| Aturan | Galat | Pesan |
|---|---|---|
| Tanggal transaksi melewati hari ini (zona farm) | `422 validation_failed` · `too_large` | ⚠ `Tanggal tidak boleh melewati hari ini.` |
| Bobot apa pun di luar 1–250.000 g | `422 out_of_range` · `out_of_range` | lihat tiap endpoint |
| Ternak sudah keluar dipakai pada aksi yang butuh ternak aktif | `422 validation_failed` · `not_allowed` | ⚠ `Ternak sudah keluar dari farm.` (kecuali endpoint yang punya kalimat sendiri) |
| `officer_id` bukan pegawai aktif farm | `422 reference_not_found` · `not_found` | ⚠ `Petugas tidak ditemukan.` |

### 5.1 `GET /v1/livestock` — daftar Master Data

Query:

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `status` | `livestock_status` (koma) | tanpa saringan | chip `Aktif` → `status=active`; chip `Semua` → parameter tidak dikirim |
| `q` | string | – | cocok awalan/isi **eartag** (tak peka huruf besar) |
| `pen_id` | ID | – | Filter · Kandang |
| `block_id` | ID | – | Filter · Blok (harus milik `pen_id` bila keduanya ada; selain itu `400`) |
| `sex` | `sex` | – | Filter · Kelamin |
| `breed_id` | ID | – | Filter · Ras |
| `supplier_id` | ID | – | Filter · Supplier |
| `condition` | `livestock_condition` (koma) | – | Filter · Kondisi (multi) |
| `is_quarantined` | boolean | – | Filter · Dikarantina `Ya`/`Tidak` |
| `sort` | `eartag` \| `-last_weight_g` \| `-entry_date` | `eartag` | |
| `limit`, `cursor` | | 20 | |

`summary` (strip `Sakit · Dikarantina · Total Bobot`) — dihitung atas **populasi aktif farm**, **tidak** ikut `status`, `q`, maupun saringan sheet:

| Field | Tipe | Keterangan |
|---|---|---|
| `sick_count` | integer | ternak aktif berkondisi `sick` |
| `quarantined_count` | integer | ternak aktif `is_quarantined` |
| `total_weight_g` | integer | jumlah `last_weight_g` ternak aktif |

`page.total` mengikuti semua saringan (`Menampilkan 8 dari 120 ternak` / `0 ternak ditemukan`). Butir daftar tidak memuat `allowed_actions`; tombol FAB `Ternak Masuk` ditentukan aplikasi dari izin `livestock.manage`.

```json
{
  "data": [
    { "id": "0193…e77", "eartag": "DMB-0142", "sex": "male", "breed_name": "Garut", "status": "active",
      "condition": "healthy", "is_quarantined": false, "last_weight_g": 38500, "exit_date": null,
      "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false } }
  ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 120 },
  "summary": { "sick_count": 4, "quarantined_count": 6, "total_weight_g": 3962000 }
}
```

### 5.2 `GET /v1/livestock/resolve` — cari ternak dari eartag (ketik / scan)

Dipakai field eartag di Input Timbang, Catat Kesehatan (tombol `Tambah`), dan Catat Kematian untuk menampilkan *kartu ternak ditemukan* sebelum simpan.

| Parameter | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `eartag` | string | ya | dinormalkan huruf besar, tanpa spasi tepi; cocok persis | kosong → `400 bad_request` |

Respons: `LivestockRef` + `condition`, `is_quarantined`, `last_weight_g`, `last_weighed_on`. Ternak yang sudah keluar **tetap dikembalikan** (aplikasi membaca `status`).

```json
{ "data": { "id": "…", "eartag": "DMB-0142", "sex": "male", "breed_name": "Garut", "status": "active",
  "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false },
  "condition": "healthy", "is_quarantined": false, "last_weight_g": 38500, "last_weighed_on": "2026-11-10" } }
```

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 404 | `not_found` | eartag tidak ada di farm aktif | `Ternak tidak ditemukan.` — khusus endpoint ini aplikasi menampilkannya sebagai **galat field eartag**, bukan layar *Data tidak ditemukan* |

### 5.3 `GET /v1/livestock/{id}` — detail ternak

Respons `LivestockDetail`. Satu panggilan melayani kepala, grid angka, dan tab Ringkasan; tab lain memakai §5.5–5.8.

`allowed_actions`:

| Aksi | Elemen UI | Syarat |
|---|---|---|
| `weigh` | tombol `Timbang` | `status=active` × `weighing.manage` |
| `record_health` | tombol `Kesehatan` | `status=active` × `health.manage` |
| `transfer` | tombol `Mutasi` | `status=active` × `transfer.manage` |
| `edit` | menu `Ubah Data` | `status=active` × `livestock.manage` |
| `record_mortality` | menu `Catat Kematian` | `status=active` × `mortality.manage` |

Bilah aksi tampil bila salah satu dari tiga aksi pertama ada; tombol ⋮ tampil bila `edit` atau `record_mortality` ada. `finance` (hanya `livestock.view`) menerima `[]`; ternak keluar selalu `[]`.

```json
{ "data": {
  "id": "…", "eartag": "DMB-0142", "sex": "male", "breed_name": "Garut", "breed": { "id": "…", "name": "Garut" },
  "status": "active", "condition": "healthy", "is_quarantined": false, "photo_url": null,
  "birth_date": "2026-03-14", "eartag_color": "Kuning", "origin": "purchase",
  "supplier": { "id": "…", "name": "UD Berkah Ternak" }, "partner": null, "dam": null,
  "entry_date": "2026-09-03", "initial_weight_g": 28200, "last_weight_g": 38500, "last_weighed_on": "2026-11-10",
  "weight_gain_g": 10300, "adg_g_per_day": 151,
  "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false },
  "located_since": "2026-09-10", "active_quarantine_id": null, "notes": null,
  "current_activities": [{ "kind": "sales_order", "id": "…", "number": "SO-2026-11-0007", "status": "draft", "date": "2026-11-12" }],
  "purchase_price_amount": 1850000, "accumulated_cost_amount": 2310000,
  "exit": null, "version": 4,
  "allowed_actions": ["weigh", "record_health", "transfer", "edit", "record_mortality"]
} }
```
(Contoh untuk `super-admin`. Untuk `farm-manager`/`abk` kedua field `*_amount` tidak ada di JSON.)

### 5.4 `PATCH /v1/livestock/{id}` — ubah ternak

Hanya field yang dikirim yang berubah. `pen_id`, `block_id`, `status`, `condition`, `initial_weight_g` **bukan** field endpoint ini (dikirim → `400 bad_request`): `Kandang, blok, status, dan bobot tidak diubah di sini.`

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `version` | integer | ya | sama dengan versi tersimpan | `409 stale_version` |
| `eartag` | string | – | tidak kosong, ≤ 30, dinormalkan huruf besar; unik per farm | kosong: `Eartag wajib diisi.` · kembar (`409 duplicate`, `fields[eartag].code=duplicate`): `Eartag sudah ada sebelumnya.` |
| `sex` | `sex` | – | tidak boleh `null` | `Kelamin wajib dipilih.` |
| `breed_id` | ID \| null | – | ada di master ras | ⚠ `Ras tidak ditemukan.` |
| `birth_date` | tanggal \| null | – | ≤ hari ini, ≤ `entry_date` bila `origin≠born_on_farm` tidak dipaksa | ⚠ `Tanggal lahir tidak boleh melewati hari ini.` |
| `eartag_color` | string \| null | – | ≤ 30 | ⚠ `Warna eartag terlalu panjang.` |
| `photo_upload_id` | ID \| null | – | unggahan `purpose=livestock_document` (lihat Q-10), gambar ≤ 5 MB; `null` menghapus foto | ⚠ `Foto tidak dapat dipakai. Unggah ulang.` |
| `origin` | `livestock_origin` | – | | ⚠ `Asal ternak wajib dipilih.` |
| `supplier_id` | ID \| null | – | supplier aktif | ⚠ `Supplier tidak ditemukan.` |
| `partner_id` | ID \| null | – | mitra aktif | ⚠ `Mitra tidak ditemukan.` |
| `dam_id` | ID \| null | – | ternak **betina** terdaftar di farm, bukan dirinya sendiri | ⚠ `ID induk harus ternak betina yang sudah terdaftar.` |
| `entry_date` | tanggal | – | ≤ hari ini; tidak melewati tanggal timbang pertama setelah bobot awal | ⚠ `Tanggal masuk tidak boleh melewati hari ini.` |
| `purchase_price_amount` 💰 | integer \| null | – | ≥ 0; hanya bila `origin=purchase` (hasil akhir) — selain itu harus `null`/tidak dikirim | ⚠ `Harga beli hanya untuk ternak asal Pembelian.` |
| `notes` | string \| null | – | ≤ 1000 | ⚠ `Catatan terlalu panjang.` |

Respons `200` + `LivestockDetail` terbaru (`version` naik). Toast aplikasi: `Data ternak diperbarui.`

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `stale_version` | `version` tidak cocok |
| 409 | `duplicate` | eartag dipakai ternak lain di farm (termasuk ternak yang sudah keluar) |
| 409 | `state_conflict` | ternak sudah keluar (`status≠active`) — ⚠ `Ternak sudah keluar dan tidak dapat diubah.` |
| 422 | `validation_failed` | lihat tabel field |
| 422 | `period_closed` | perubahan `purchase_price_amount`/`entry_date` menyentuh periode akuntansi tertutup |

Aturan bisnis:
- Mengubah `origin` dari `purchase` ke nilai lain mengosongkan `purchase_price_amount` (dan mengoreksi biaya sistem *Pembelian Ternak* terkait di modul Biaya — lihat Q-04).
- `purchase_price_amount` **boleh ditulis** oleh pemilik `livestock.manage` walau tanpa `finance.view`; nilainya tetap tidak dikembalikan kepadanya (Q-03).
- Dicatat di audit (ringkasan perubahan tanpa nominal).

### 5.5 `GET /v1/livestock/{id}/weighings` — tab Bobot

Query: `limit` (bawaan 50, maks. 100), `cursor`, `include_superseded` (boolean, bawaan `false`). Urutan `-date,-created_at`. Data = `Weighing[]` (tanpa `livestock` berulang — field `livestock` dihilangkan pada endpoint ini). Grafik `Pertumbuhan bobot (kg)` digambar aplikasi dari daftar yang sama.

`summary` (kartu 2 × 2): `initial_weight_g`, `last_weight_g`, `total_gain_g`, `adg_g_per_day` (number \| null).

`allowed_actions` per butir: `["correct"]` bila pengguna punya `weighing.manage`, ternak `active`, dan `correction_state≠superseded`; selain itu `[]`.

```json
{ "data": [
    { "id": "…", "date": "2026-11-10", "type": "routine", "weight_g": 38500, "previous_weight_g": 36800,
      "delta_weight_g": 1700, "delta_percent": 4.6, "is_unusual": false, "correction_state": "none", "correction": null,
      "officer": { "id": "…", "name": "Agus" }, "notes": null, "created_at": "2026-11-10T07:14:00+07:00",
      "allowed_actions": ["correct"] }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 7 },
  "summary": { "initial_weight_g": 28200, "last_weight_g": 38500, "total_gain_g": 10300, "adg_g_per_day": 151 } }
```

### 5.6 `GET /v1/livestock/{id}/health-records` — tab Kesehatan

Query: `limit`, `cursor`. Urutan `-date,-created_at`. Data = `HealthRecord[]` ringkas (tanpa `livestock`). `summary.quarantine_episode_count` (integer): `0` → aplikasi menampilkan `Ternak ini belum pernah dikarantina.`; `> 0` → aplikasi memuat riwayat lewat `GET /v1/quarantines?livestock_id={id}`.

Izin `livestock.view` (bukan `health.view`) karena `finance` membuka Detail Ternak; tautan ke AFMS-111 hanya aktif bila pengguna punya `health.view`.

### 5.7 `GET /v1/livestock/{id}/movements` — tab Mutasi

Query: `limit`, `cursor`. Urutan terbaru di atas. Butir:

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | ID | |
| `type` | `movement_type` | judul baris |
| `date` | tanggal | |
| `from` | `Location` \| null | `null` untuk `intake` |
| `to` | `Location` | |
| `transfer` | `{id,number}` \| null | dokumen `MUTASI-…` (tautan ke AFMS-206 bila `transfer.view`) |

```json
{ "data": [ { "id": "…", "type": "transfer_in", "date": "2026-09-10",
    "from": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K1", "is_quarantine_block": true },
    "to": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false },
    "transfer": { "id": "…", "number": "MUTASI-2026-09-0004" } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 2 } }
```

### 5.8 `GET /v1/livestock/{id}/documents` — tab Dokumen

Query: `limit`, `cursor`. Butir: `id`, `name` (string), `content_type`, `size` (integer byte), `uploaded_at` (waktu), `uploaded_by` (`PersonRef`), `file_url` (URL bertanda tangan ≤ 5 menit). Daftar kosong → `Belum ada dokumen`. Tidak ada endpoint tulis di cakupan mobile (Q-10).

### 5.9 `GET /v1/livestock-intakes` — daftar Ternak Masuk

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period`, `from`, `to` | | `this_month` | atas `entry_date`; chip `Hari Ini`/`Minggu Ini`/`Bulan Ini`/`Tahun Ini`/`Pilih Tanggal` |
| `q` | string | – | eartag ⚠ (kolom cari tidak digambar) |
| `supplier_id`, `pen_id`, `origin` | | – | isi sheet Filter ⚠ (sheet tidak digambar) |
| `sort` | `-entry_date` | `-entry_date,-created_at` | |
| `limit`, `cursor` | | 20 | |

`summary` — mengikuti periode **dan** saringan Filter, tidak mengikuti `q`:

| Field | Tipe | Keterangan |
|---|---|---|
| `intake_count` | integer | `Jumlah Masuk` (ekor) |
| `total_initial_weight_g` | integer | `Total Bobot Awal` |
| `avg_initial_weight_g` | integer | `Rata-rata` (0 bila kosong) |
| `top_supplier` | `{id,name,count}` \| null | `Supplier utama: UD Berkah Ternak (8 ekor)`; `null` → `-` |
| `by_date` | `[{date,count}]` | judul seksi `8 Nov 2026 · 3 ekor` (jumlah penuh per tanggal, tidak terpengaruh paging) |

```json
{ "data": [ { "id": "…", "entry_date": "2026-11-08", "initial_weight_g": 27800, "origin": "purchase", "source_name": "UD Berkah Ternak",
    "livestock": { "id": "…", "eartag": "DMB-0174", "sex": "male", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K1", "is_quarantine_block": true } },
    "placement": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K1", "is_quarantine_block": true } } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 11 },
  "summary": { "intake_count": 11, "total_initial_weight_g": 302500, "avg_initial_weight_g": 27500,
    "top_supplier": { "id": "…", "name": "UD Berkah Ternak", "count": 8 }, "by_date": [ { "date": "2026-11-08", "count": 3 } ] } }
```

Tidak ada field uang di daftar ini (harga beli tidak ditampilkan).

### 5.10 `POST /v1/livestock-intakes` 🔁 — catat ternak masuk

Satu permintaan = satu ekor. `Catat Lagi` = permintaan baru dengan `Idempotency-Key` baru.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `eartag` | string | ya | tidak kosong, ≤ 30, huruf besar; unik per farm | `Eartag wajib diisi.` · kembar (`409 duplicate`): `Eartag sudah ada sebelumnya.` |
| `sex` | `sex` | ya | | `Kelamin wajib dipilih.` |
| `breed_id` | ID | – | master ras | ⚠ `Ras tidak ditemukan.` |
| `birth_date` | tanggal | – | ≤ `entry_date` | ⚠ `Tanggal lahir tidak boleh setelah tanggal masuk.` |
| `eartag_color` | string | – | ≤ 30 | ⚠ `Warna eartag terlalu panjang.` |
| `photo_upload_id` | ID | – | gambar ≤ 5 MB | ⚠ `Foto tidak dapat dipakai. Unggah ulang.` |
| `origin` | `livestock_origin` | ya | | ⚠ `Asal ternak wajib dipilih.` |
| `supplier_id` | ID | – | hanya `origin=purchase` | ⚠ `Supplier tidak ditemukan.` |
| `dam_id` | ID | – | hanya `origin=born_on_farm`; ternak betina terdaftar | ⚠ `Induk harus ternak betina yang sudah terdaftar.` |
| `partner_id` | ID | – | hanya `origin=partner_consignment` | ⚠ `Mitra tidak ditemukan.` |
| `entry_date` | tanggal | ya | ≤ hari ini | ⚠ `Tanggal masuk wajib diisi.` |
| `initial_weight_g` | integer | ya | > 0 | `Bobot awal wajib diisi.` · > 250.000 (`422 out_of_range`): `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.` |
| `purchase_price_amount` 💰 | integer | – | ≥ 0; hanya `origin=purchase` | ⚠ `Harga beli hanya untuk ternak asal Pembelian.` |
| `pen_id` | ID | ya | kandang aktif farm | `Kandang wajib dipilih.` |
| `block_id` | ID | – | milik `pen_id`; kapasitas belum penuh | ⚠ `Blok tidak ditemukan di kandang ini.` · ⚠ `Blok {kode} sudah penuh. Pilih blok lain.` |
| `condition` | `livestock_condition` | – | bawaan `healthy` | ⚠ `Kondisi wajib dipilih.` |
| `notes` | string | – | ≤ 1000 | ⚠ `Catatan terlalu panjang.` |

Field sumber yang tidak sesuai `origin` → `422 validation_failed` · `not_allowed`.

Respons `201`:
```json
{ "data": { "id": "…", "entry_date": "2026-11-13", "initial_weight_g": 27800, "origin": "purchase", "source_name": "UD Berkah Ternak",
    "livestock": { "id": "…", "eartag": "DMB-0174", "sex": "male", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K1", "is_quarantine_block": true } },
    "placement": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K1", "is_quarantine_block": true },
    "quarantine_id": "0193…a10" } }
```
`quarantine_id` terisi bila blok penempatan bertipe karantina (selain itu `null`). Judul dialog sukses `Ternak DMB-0174 tersimpan` dirangkai aplikasi dari `livestock.eartag`.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `duplicate` | eartag sudah ada (`fields[eartag]`) |
| 422 | `validation_failed` | tabel field (semua galat dikembalikan sekaligus: eartag kembar **dan** wajib kosong seperti artboard `Catat-Ternak-Masuk-Salah` → bila ada galat validasi lain, eartag kembar ikut di `fields` dengan `code=duplicate` dan HTTP `422`) |
| 422 | `out_of_range` | bobot awal > 250 kg |
| 422 | `period_closed` | `entry_date` di periode tertutup **dan** ada `purchase_price_amount` |

Efek samping (satu transaksi):
1. Membuat `Livestock` (`status=active`, `condition`, lokasi) dan catatan `Weighing` `type=initial` (petugas = pengguna).
2. Membuat `movement` `type=intake`; jumlah isi & total bobot blok (modul Kandang) bertambah.
3. Blok bertipe karantina → membuka episode `Quarantine` (`source=intake`, `origin_location=null`), `is_quarantined=true`. Banner `K1 adalah blok karantina. Ternak ini langsung tercatat sedang dikarantina.` ditampilkan aplikasi dari `is_quarantine_block` lookup blok sebelum simpan.
4. `origin=purchase` dengan harga → memposting biaya sistem kelompok *Pembelian Ternak* (modul Biaya; Q-04) dan menjadi awal `accumulated_cost_amount`.

### 5.11 `GET /v1/weighings` — tab Hasil Timbang

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `date` | tanggal | hari ini | navigasi tanggal `‹ › `; > hari ini → `400` |
| `q` | string | – | eartag ⚠ |
| `pen_id`, `block_id`, `officer_id`, `is_unusual` | | – | isi sheet Filter ⚠ (tidak digambar) |
| `include_superseded` | boolean | `false` | sertakan catatan lama yang sudah dikoreksi |
| `sort` | `-created_at` | `-created_at` | |
| `limit`, `cursor` | | 20 | |

Hanya `type=routine` (bobot awal tercatat di Ternak Masuk). `summary` — mengikuti `date`, **tidak** mengikuti `q`/Filter:

| Field | Tipe | Keterangan |
|---|---|---|
| `weighed_count` | integer | `Ditimbang` (ekor unik; = angka tab `Hasil Timbang · 12`) |
| `avg_weight_g` | integer | `Rata-rata Bobot` |
| `never_weighed_count` | integer | `Belum Pernah` — ternak aktif tanpa timbang rutin sejak masuk (posisi sekarang) |
| `overdue_count` | integer | angka tab `Belum Ditimbang · 15` (posisi sekarang); **termasuk** `never_weighed_count` |

```json
{ "data": [ { "id": "…", "date": "2026-11-13", "type": "routine", "weight_g": 39400, "previous_weight_g": 38500,
    "delta_weight_g": 900, "delta_percent": 2.3, "is_unusual": false, "correction_state": "none", "correction": null,
    "livestock": { "id": "…", "eartag": "DMB-0142", "sex": "male", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false } },
    "officer": { "id": "…", "name": "Agus" }, "notes": null, "created_at": "2026-11-13T07:02:00+07:00", "allowed_actions": ["correct"] } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 12 },
  "summary": { "weighed_count": 12, "avg_weight_g": 34800, "never_weighed_count": 3, "overdue_count": 15 } }
```

### 5.12 `GET /v1/weighings/overdue` — tab Belum Ditimbang

Ternak **aktif** yang melewati jadwal timbang (selang hari = pengaturan farm, Q-06) atau belum pernah ditimbang sejak masuk. Query: `q` ⚠, `pen_id` ⚠, `block_id` ⚠, `group`, `limit`, `cursor`. `group` memilih satu kelompok: `never` = belum pernah ditimbang sejak masuk, `late` = pernah ditimbang tetapi sudah lewat jadwal; kosong = keduanya; nilai lain → `400`. Tanpa saringan lain, `page.total` untuk `never` = `never_weighed_count` dan untuk `late` = `overdue_count` − `never_weighed_count` (§5.11). Urutan: belum pernah ditimbang dulu, lalu `days_since_last_weighing` terbesar. Data = `OverdueLivestock[]`; `page.total` = `Menampilkan 6 dari 15 ternak`. Tanpa `summary`.

```json
{ "data": [ { "livestock": { "id": "…", "eartag": "DMB-0121", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A2", "is_quarantine_block": false } },
    "last_weight_g": 31200, "last_weighed_on": "2026-10-05", "days_since_last_weighing": 39 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 15 } }
```

### 5.13 `POST /v1/weighings` 🔁 — input timbang

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `eartag` | string | ya | ternak ada di farm (`422 reference_not_found`) dan `status=active` | `Ternak tidak ditemukan.` · sudah keluar: ⚠ `Ternak sudah keluar dari farm.` |
| `weight_g` | integer | ya | > 0 | `Bobot wajib diisi dan harus lebih dari 0.` |
| | | | ≤ 250.000 (`422 out_of_range`) | `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.` (contoh: `Bobot 394 kg untuk DMB-0142 tidak wajar (batas: 0–250 kg). Periksa kembali input.`) |
| `date` | tanggal | – | bawaan hari ini; ≥ `entry_date` ternak; ≤ hari ini | ⚠ `Tanggal timbang tidak boleh sebelum tanggal masuk ternak.` |
| `officer_id` | ID | – | bawaan pegawai milik pengguna | ⚠ `Petugas tidak ditemukan.` |
| `notes` | string | – | ≤ 255 | ⚠ `Catatan terlalu panjang.` |

Respons `201` = `Weighing`. Bila |`delta_percent`| > 30 terhadap bobot sebelumnya (catatan berlaku terakhir sebelum `date`), data **tetap tersimpan** dengan `is_unusual=true` dan `warnings`:

```json
{ "data": { "id": "…", "date": "2026-11-13", "type": "routine", "weight_g": 18000, "previous_weight_g": 27000,
    "delta_weight_g": -9000, "delta_percent": -33.3, "is_unusual": true, "correction_state": "none", "correction": null,
    "livestock": { "id": "…", "eartag": "DMB-0143", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
    "officer": { "id": "…", "name": "Slamet" }, "notes": null, "created_at": "2026-11-13T07:20:00+07:00", "allowed_actions": ["correct"] },
  "warnings": [ { "code": "weight_unusual", "message": "Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi." } ] }
```
Tanpa peringatan, aplikasi menampilkan toast `Bobot tersimpan.` + `{eartag} · {bobot} kg` dari `data`.

| HTTP | `error.code` | `fields[].field` | Kapan |
|---|---|---|---|
| 422 | `reference_not_found` | `eartag` | eartag tidak dikenal |
| 422 | `validation_failed` | `eartag` / `weight_g` / `date` | ternak sudah keluar; bobot kosong/≤ 0; tanggal salah |
| 422 | `out_of_range` | `weight_g` | bobot > 250 kg — **tidak tersimpan** |

Aturan bisnis:
- Batas 0–250 kg dan ambang 30 % adalah pengaturan server (nilai bawaan dari spesifikasi; pesan memuat batas aktual).
- Memperbarui `last_weight_g`/`last_weighed_on`/`adg_g_per_day` ternak dan total bobot blok bila `date` adalah timbang terbaru.
- `is_unusual=true` → membuat notifikasi tingkat peringatan untuk pemilik izin `weighing.manage` berperan pengelola (modul Notifikasi; Q-12).
- Beberapa timbang untuk ternak dan tanggal yang sama **diperbolehkan** (Q-06); kekeliruan diperbaiki lewat Koreksi.

### 5.14 `POST /v1/weighings/{id}/correct` 🔁 — koreksi bobot

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `new_weight_g` | integer | ya | > 0 | `Bobot baru wajib diisi dan harus lebih dari 0.` |
| | | | ≤ 250.000 (`422 out_of_range`) | `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.` |
| | | | ≠ bobot tercatat | ⚠ `Bobot baru sama dengan bobot tercatat.` |
| `reason` | string | ya | tidak kosong setelah di-trim, ≤ 255 | `Alasan koreksi wajib diisi.` |

Respons `201` = `Weighing` **pengganti** (`correction_state=corrected`, `correction.replaces_id={id}`, `date`/`type`/`officer` disalin dari catatan lama). `warnings[weight_unusual]` dapat menyertai seperti §5.13.

```json
{ "data": { "id": "0193…b02", "date": "2026-11-10", "type": "routine", "weight_g": 38900, "previous_weight_g": 36800,
    "delta_weight_g": 2100, "delta_percent": 5.7, "is_unusual": false, "correction_state": "corrected",
    "correction": { "replaces_id": "0193…a41", "previous_weight_g": 38500, "reason": "Salah baca angka timbangan",
      "corrected_by": { "id": "…", "name": "Dian Prasetyo" }, "corrected_at": "2026-11-13T10:42:00+07:00" },
    "officer": { "id": "…", "name": "Agus" }, "notes": null, "created_at": "2026-11-13T10:42:00+07:00", "allowed_actions": ["correct"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | catatan sudah `superseded` (sudah dikoreksi orang lain) atau ternak sudah keluar — ⚠ `Catatan ini sudah dikoreksi. Muat ulang untuk melihat bobot terbaru.` |
| 422 | `validation_failed` / `out_of_range` | tabel field |

Aturan bisnis: catatan lama **tidak dihapus** — menjadi `superseded` (`Data lama tidak dihapus, hanya ditandai sudah dikoreksi.`). Koreksi atas catatan `type=initial` memperbarui `initial_weight_g` ternak (`Bobot awal berubah lewat Penimbangan`). Turunan (`last_weight_g`, `weight_gain_g`, ADG, `delta_*` catatan sesudahnya, total bobot blok) dihitung ulang. Tercatat di audit dengan alasan.

### 5.15 `GET /v1/health-records` — daftar Kesehatan & Treatment

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period`, `from`, `to` | | `this_month` | atas `date`; chip termasuk `Semua` → `all` |
| `q` | string | – | eartag ⚠ |
| `livestock_id`, `treatment_type_id`, `status_after`, `pen_id`, `officer_id` | | – | isi sheet Filter ⚠ (tidak digambar) |
| `sort` | `-date` | `-date,-created_at` | |
| `limit`, `cursor` | | 20 | |

`summary`:

| Field | Tipe | Lingkup |
|---|---|---|
| `quarantined_count` | integer | `Dikarantina` — **posisi sekarang**, tidak ikut periode/saringan |
| `sick_count` | integer | `Sakit` — posisi sekarang |
| `treatment_count` | integer | `Penanganan` — jumlah catatan pada periode terpilih (tidak ikut `q`/Filter) |
| `recovered_count` | integer | `Sembuh` — catatan yang ditandai sembuh pada periode terpilih (atas `recovered_at`) |

Butir = `HealthRecord` tanpa field *hanya detail*; tanpa `allowed_actions` (kartu hanya dibuka).

```json
{ "data": [ { "id": "…", "date": "2026-11-13", "treatment_type": { "id": "…", "name": "Pengobatan" }, "complaint": "Nafsu makan turun",
    "action": "Suntik vitamin", "medicine": { "id": "…", "name": "B-Kompleks" }, "dose": "2 ml", "result_notes": "Dipantau ulang besok pagi.",
    "livestock": { "id": "…", "eartag": "DMB-0143", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
    "officer": { "id": "…", "name": "Slamet" }, "status_after": "quarantine", "is_recovered": false } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 23 },
  "summary": { "quarantined_count": 6, "sick_count": 4, "treatment_count": 23, "recovered_count": 5 } }
```

### 5.16 `POST /v1/health-records` 🔁 — catat kesehatan

Satu permintaan boleh memuat banyak ternak; server membuat **satu `HealthRecord` per ternak** secara atomik (semua atau tidak sama sekali).

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `date` | tanggal | ya | ≤ hari ini | ⚠ `Tanggal wajib diisi.` |
| `eartags` | string[] | ya | 1–50 butir; duplikat dibuang diam-diam; tiap eartag ada (`422 reference_not_found`, `fields[].field=eartags.{i}`) dan `active` | kosong: `Tambahkan minimal satu ternak.` · tidak dikenal: `Ternak tidak ditemukan.` · sudah keluar: ⚠ `Ternak sudah keluar dari farm.` |
| `treatment_type_id` | ID | ya | master jenis penanganan aktif | `Jenis penanganan wajib dipilih.` |
| `complaint` | string | – | ≤ 120; nilai baru disimpan sebagai pilihan lookup berikutnya | ⚠ `Penyakit / keluhan terlalu panjang.` |
| `action` | string | – | ≤ 255 | ⚠ `Tindakan terlalu panjang.` |
| `medicine_item_id` | ID | – | item stok berkategori obat | ⚠ `Obat tidak ditemukan.` |
| `dose` | string | – | ≤ 60 | ⚠ `Dosis terlalu panjang.` |
| `officer_id` | ID | – | bawaan pegawai milik pengguna | ⚠ `Petugas tidak ditemukan.` |
| `status_after` | `health_status_after` | ya | `active` \| `quarantine`; nilai lain (termasuk `dead`) → `not_allowed` | ⚠ `Status sesudah penanganan wajib dipilih.` |
| `quarantine_pen_id` | ID | bila `quarantine` | kandang aktif | ⚠ `Kandang karantina wajib dipilih.` |
| `quarantine_block_id` | ID | bila `quarantine` | milik kandang tsb., **bertipe karantina**, kapasitas cukup untuk seluruh ternak yang belum berada di blok itu | ⚠ `Blok karantina wajib dipilih.` · ⚠ `Blok {kode} bukan blok karantina.` · ⚠ `Blok {kode} tidak cukup untuk {n} ekor.` |
| `result_notes` | string | – | ≤ 1000 | ⚠ `Catatan terlalu panjang.` |

Respons `201`:
```json
{ "data": { "created_count": 2,
    "records": [ { "id": "…", "date": "2026-11-13", "livestock": { "id": "…", "eartag": "DMB-0143", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
        "treatment_type": { "id": "…", "name": "Pengobatan" }, "status_after": "quarantine", "is_recovered": false, "quarantine": { "id": "…", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } } } ],
    "transfer": { "id": "…", "number": "MUTASI-2026-11-0011" } } }
```
`transfer` = mutasi otomatis yang dibuat (bila ada ternak yang berpindah), selain itu `null`. Toast aplikasi: `Catatan kesehatan tersimpan.`

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `reference_not_found` | salah satu eartag / rujukan master tidak ditemukan |
| 422 | `validation_failed` | tabel field |

Aturan bisnis:
- `complaint` terisi → `condition` ternak menjadi `sick` (Q-05). Tanpa `complaint` (mis. Vitamin, Potong Kuku) kondisi tidak berubah.
- `status_after=quarantine`: untuk tiap ternak yang belum punya episode berjalan → membuka `Quarantine` (`source=health_record`, `origin_location` = lokasi sekarang, `start_date=date`), `is_quarantined=true`, dan memindahkan ternak ke blok karantina lewat **satu** dokumen Mutasi otomatis (modul Kandang; alasan Karantina · Sakit; langsung selesai). Ternak yang sudah berada di episode berjalan: catatan hanya ditautkan ke episode itu (dipindah bila bloknya berbeda).
- `status_after=active` pada ternak yang sedang dikarantina: catatan ditautkan ke episode berjalan; episode **tidak** diakhiri (pengakhiran lewat §5.18 atau §5.21).
- Stok obat **tidak** dikurangi dan biaya **tidak** diposting oleh endpoint ini karena `dose` teks bebas (Q-08).

### 5.17 `GET /v1/health-records/{id}` — detail kesehatan

Respons `HealthRecord` lengkap.

`allowed_actions`: `mark_recovered` (tombol `Tandai Sembuh`) bila `health.manage` × `is_recovered=false` × ternak `active` × (`complaint` terisi **atau** `status_after=quarantine`). Tombol ⋮ `Tindakan lain: Ubah` tidak punya aksi di API ini (Q-07).

```json
{ "data": { "id": "…", "date": "2026-11-13", "treatment_type": { "id": "…", "name": "Pengobatan" }, "complaint": "Nafsu makan turun",
  "action": "Suntik vitamin", "medicine": { "id": "…", "name": "B-Kompleks" }, "dose": "2 ml", "result_notes": "Dipantau ulang besok pagi.",
  "livestock": { "id": "…", "eartag": "DMB-0143", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
  "officer": { "id": "…", "name": "Slamet" }, "status_after": "quarantine", "is_recovered": false,
  "quarantine": { "id": "…", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
  "recovered_at": null, "recovered_by": null, "recorded_by": { "id": "…", "name": "Slamet" }, "created_at": "2026-11-13T09:12:00+07:00",
  "allowed_actions": ["mark_recovered"] } }
```

### 5.18 `POST /v1/health-records/{id}/mark-recovered` 🔁 — tandai sembuh

Tanpa body (`{}`). Respons `200` = `HealthRecord` terbaru (`is_recovered=true`, `allowed_actions=[]`).

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | sudah ditandai sembuh; ternak sudah keluar; catatan tidak memenuhi syarat `mark_recovered` | ⚠ `Catatan ini sudah ditandai sembuh atau tidak dapat ditandai sembuh.` |

Aturan bisnis (`Kondisi ternak kembali Sehat dan karantina yang terkait diakhiri.`):
- `is_recovered=true`, `recovered_at`, `recovered_by`; `condition` ternak → `healthy`.
- Episode karantina berjalan milik ternak (bila ada) diakhiri: `status=cleared`, `end_date=hari ini`, `is_health_cleared=true`, `destination=stay`; `is_quarantined=false`. Ternak **tidak dipindahkan** dan tidak ada mutasi dibuat (Q-09).

### 5.19 `GET /v1/quarantines` — daftar episode karantina

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `status` | `quarantine_status` (koma) | tanpa saringan | chip `Karantina` → `active` (bawaan layar), `Clearance` → `cleared`, `Mati` → `dead`, `Semua` → tidak dikirim |
| `livestock_id` | ID | – | riwayat karantina di Detail Ternak |
| `q` | string | – | eartag ⚠ |
| `pen_id`, `block_id` | ID | – | isi sheet Filter ⚠ (tidak digambar) |
| `sort` | `-start_date` | `-start_date` | |
| `limit`, `cursor` | | 20 | |

`summary` — tidak ikut `status`/`q`/Filter:

| Field | Tipe | Lingkup |
|---|---|---|
| `quarantined_count` | integer | `Dikarantina` — episode `active` sekarang |
| `recovered_count` | integer | `Sembuh` — episode `cleared` dengan `end_date` di **bulan berjalan** |
| `dead_count` | integer | `Mati` — episode `dead` (mati saat karantina) di bulan berjalan ⚠ |
| `avg_duration_days` | number \| null | `Rata-rata` — rata-rata lama episode yang sudah selesai (1 desimal) |

```json
{ "data": [ { "id": "…", "status": "active", "source": "health_record",
    "livestock": { "id": "…", "eartag": "DMB-0143", "sex": "female", "breed_name": "Garut", "status": "active", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
    "quarantine_location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true },
    "origin_location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "A2", "is_quarantine_block": false },
    "start_date": "2026-11-11", "end_date": null, "duration_days": 3, "complaint": "Nafsu makan turun",
    "last_health_record": { "id": "…", "date": "2026-11-13", "treatment_type": { "id": "…", "name": "Pengobatan" }, "action": "Suntik vitamin", "medicine": { "id": "…", "name": "B-Kompleks" }, "dose": "2 ml", "result_notes": null },
    "officer": { "id": "…", "name": "Slamet" } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 6 },
  "summary": { "quarantined_count": 6, "recovered_count": 5, "dead_count": 1, "avg_duration_days": 6.5 } }
```

### 5.20 `GET /v1/quarantines/{id}` — detail karantina

Respons `Quarantine` lengkap (termasuk `health_records`). `allowed_actions`: `end` (tombol `Akhiri Karantina`) bila `health.manage` × `status=active`.

### 5.21 `POST /v1/quarantines/{id}/end` 🔁 — akhiri karantina

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `end_date` | tanggal | – | bawaan hari ini; ≥ `start_date`; ≤ hari ini | ⚠ `Tanggal selesai tidak boleh sebelum tanggal mulai karantina.` |
| `is_health_cleared` | boolean | ya | `Ya, sudah sehat` = `true` | ⚠ `Health clearance wajib dipilih.` |
| `destination` | `quarantine_destination` | ya | `origin_block` hanya bila `origin_location` ada dan bloknya masih aktif | ⚠ `Pilihan setelah karantina wajib dipilih.` · ⚠ `Blok asal tidak tersedia. Pilih kandang lain.` |
| `destination_pen_id` | ID | bila `other_pen` | kandang aktif | ⚠ `Kandang tujuan wajib dipilih.` |
| `destination_block_id` | ID | bila `other_pen` | milik kandang tujuan; **bukan** blok karantina; kapasitas cukup | ⚠ `Blok tujuan wajib dipilih.` · ⚠ `Blok {kode} sudah penuh. Pilih blok lain.` |
| `notes` | string | – | ≤ 255 | ⚠ `Catatan terlalu panjang.` |

`destination_*` dikirim bersama `destination≠other_pen` → `422 validation_failed` · `not_allowed`.

Respons `200` = `Quarantine` lengkap:
```json
{ "data": { "id": "…", "status": "cleared", "start_date": "2026-11-11", "end_date": "2026-11-13", "duration_days": 2,
  "is_health_cleared": true, "destination": "origin_block", "end_transfer": { "id": "…", "number": "MUTASI-2026-11-0012" },
  "end_notes": null, "allowed_actions": [] } }
```
(field lain `Quarantine` dihilangkan dari contoh.)

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | episode sudah `cleared`/`dead` |
| 422 | `validation_failed` | tabel field; kapasitas blok asal penuh (`fields[destination]`, ⚠ `Blok asal sudah penuh. Pilih kandang lain.`) |

Aturan bisnis:
- Transisi `active → cleared` (lencana `Clearance`); `is_quarantined=false`.
- `is_health_cleared=true` → `condition` ternak `healthy`; `false` → kondisi tidak diubah, episode tetap berakhir `cleared` (Q-09).
- `origin_block` / `other_pen` → membuat dokumen **Mutasi otomatis** (modul Kandang, nomor `MUTASI-…`, jenis mutasi hewan keluar karantina, langsung selesai) dan `movement` `transfer_out`/`transfer_in`; `stay` → tanpa mutasi, `end_transfer=null`.
- Sebaliknya, mutasi manual keluar dari blok karantina (modul Kandang) menutup episode lewat logika yang sama dengan `destination=other_pen`.

### 5.22 `GET /v1/livestock-exits` — daftar Ternak Keluar

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period`, `from`, `to` | | `this_month` | atas `date` |
| `q` | string | – | eartag atau `number` ⚠ |
| `category` | `exit_category` (koma) | – | isi sheet Filter ⚠ (tidak digambar) |
| `pen_id` | ID | – | kandang asal ⚠ |
| `sort` | `-date` | `-date,-created_at` | |
| `limit`, `cursor` | | 20 | |

`summary` — mengikuti periode, tidak mengikuti `q`/Filter:

| Field | Tipe | Keterangan |
|---|---|---|
| `sold_count` | integer | `Terjual` |
| `dead_count` | integer | `Mati` |
| `slaughtered_count` | integer | `Dipotong` |
| `total_count` | integer | `Total Keluar` — **termasuk** keluar manual (hibah / pindah farm / lainnya), sehingga bisa lebih besar dari jumlah tiga kolom lain |

```json
{ "data": [ { "id": "…", "number": "KELUAR-2026-11-0001", "category": "sold", "date": "2026-11-04", "exit_weight_g": 42000,
    "livestock": { "id": "…", "eartag": "DMB-0075", "sex": "male", "breed_name": "Ekor Gemuk", "status": "sold_alive", "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false } },
    "origin_location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false },
    "source": { "type": "invoice", "id": "…", "number": "INV-2026-11-0002", "customer_name": "Catering Amanah", "can_open": false } } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 22 },
  "summary": { "sold_count": 6, "dead_count": 2, "slaughtered_count": 14, "total_count": 22 } }
```

Butir tanpa `allowed_actions`. FAB `Catat Ternak Keluar` ditentukan aplikasi dari izin `exit.manage`.

### 5.23 `POST /v1/livestock-exits` 🔁 — catat ternak keluar manual

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `livestock_id` | ID | ya | ternak farm ini, `status=active` | `Pilih ternak yang akan dicatat keluar.` (kosong, tidak ditemukan — `reference_not_found`, maupun tidak aktif — `not_allowed`) |
| `category` | `exit_category` | ya | hanya `grant` \| `farm_transfer` \| `other`; `sold`/`slaughtered`/`dead` → `not_allowed` | ⚠ `Jenis keluar wajib dipilih.` |
| `exit_date` | tanggal | – | bawaan hari ini; ≥ `entry_date` ternak; ≤ hari ini | ⚠ `Tanggal keluar tidak boleh sebelum tanggal masuk ternak.` |
| `exit_weight_g` | integer | – | > 0; ≤ 250.000 (`out_of_range`) | ⚠ `Bobot saat keluar harus lebih dari 0.` · `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.` |
| `destination` | string | – | ≤ 120 | ⚠ `Tujuan terlalu panjang.` |
| `notes` | string | – | ≤ 1000 | ⚠ `Catatan terlalu panjang.` |

Khusus endpoint ini, `error.message` pada `422 validation_failed` = `Ada isian wajib yang belum lengkap. Periksa ternak yang dipilih.` (banner di bawah form).

Respons `201` = `Exit` lengkap (`source.type=manual`, `source.id/number=null`, `pic` = pengguna). Aplikasi membuka AFMS-116 dengan toast `Ternak keluar berhasil dicatat.`

```json
{ "data": { "id": "…", "number": "KELUAR-2026-11-0007", "category": "grant", "date": "2026-11-18", "exit_weight_g": 42500,
  "livestock": { "id": "…", "eartag": "ALF-0091", "sex": "male", "breed_name": "Garut", "status": "exited", "location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false } },
  "origin_location": { "pen_id": "…", "pen_name": "Kandang 2", "block_id": "…", "block_code": "A1", "is_quarantine_block": false },
  "source": { "type": "manual", "id": null, "number": null, "customer_name": null, "can_open": false },
  "last_weight_g": 41600, "customer": null, "pic": { "id": "…", "name": "Dian Prasetyo" }, "cause": null,
  "destination": "Yayasan Dompet Peduli", "notes": null, "recorded_at": "2026-11-18T09:05:00+07:00", "allowed_actions": [] } }
```

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | ternak terikat transaksi berjalan (dipesan di Sales Order aktif, dijadwalkan potong) | ⚠ `Ternak sedang dipakai transaksi lain dan belum bisa dicatat keluar.` |
| 422 | `validation_failed` | tabel field; ternak sedang dikarantina (`fields[livestock_id].code=not_allowed`) | ⚠ `Ternak sedang dikarantina. Akhiri karantina terlebih dahulu.` (Q-11) |
| 422 | `out_of_range` | `exit_weight_g` > 250 kg | |

Aturan bisnis: ternak `active → exited`; dikeluarkan dari isi & total bobot blok; nomor `KELUAR-…` dari urutan (farm, `KELUAR`, tahun, bulan) yang **sama** dengan catatan otomatis. Tidak ada posting biaya/pendapatan (Q-04). Tidak dapat dibatalkan dari API mobile.

Catatan otomatis (bukan endpoint): modul Penjualan (invoice terbit → `sold`, ternak `sold_alive`), Pemotongan (pemotongan dikonfirmasi → `slaughtered`), dan §5.27 (laporan kematian → `dead`) memanggil layanan internal `exit.Record` di dalam transaksi masing-masing.

### 5.24 `GET /v1/livestock-exits/{id}` — rincian ternak keluar

Respons `Exit` lengkap. `allowed_actions` selalu `[]`.

Pemetaan tampilan: `source.type≠manual` → seksi `Referensi Transaksi` (tautan aktif hanya bila `source.can_open`; rute: `invoice`→AFMS-510, `slaughter`→AFMS-403, `mortality`→AFMS-119) + jejak `Tercatat otomatis …`; `manual` → kartu `Tanggal keluar · Jenis keluar · Bobot saat keluar · Tujuan · Dicatat oleh · Catatan` tanpa seksi referensi (P-10).

### 5.25 `GET /v1/mortalities` — daftar Kematian

| Parameter | Tipe | Bawaan | Keterangan |
|---|---|---|---|
| `period`, `from`, `to` | | `this_month` | atas `date`; chip `Minggu Ini`/`Bulan Ini`/`Tahun Ini`/`Semua`/`Pilih Tanggal` |
| `status` | `mortality_status` (koma) | tanpa saringan | isi sheet Filter ⚠ |
| `q` | string | – | eartag atau `number` ⚠ |
| `pen_id` | ID | – | ⚠ |
| `sort` | `-date` | `-date,-created_at` | |
| `limit`, `cursor` | | 20 | |

`summary` — mengikuti periode, tidak mengikuti `status`/`q`/Filter:

| Field | Tipe | Keterangan |
|---|---|---|
| `dead_count` | integer | `Mati Bulan Ini` (ekor pada periode terpilih) |
| `pending_approval_count` | integer | `Menunggu Persetujuan` — catatan `reported` pada periode (kolom kedua untuk pengguna tanpa izin uang) |
| `loss_amount` 💰 | integer | `Kerugian Bulan Ini`; `finance.view` atau `mortality.approve`. Aplikasi memilih kolom kedua: ada `loss_amount` → Kerugian; tidak ada → Menunggu Persetujuan |

```json
{ "data": [ { "id": "…", "number": "MATI-2026-11-0002", "date": "2026-11-10", "death_weight_g": 26400, "cause": "kembung",
    "livestock": { "id": "…", "eartag": "DMB-0098", "sex": "female", "breed_name": "Garut", "status": "dead", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
    "officer": { "id": "…", "name": "Slamet" }, "status": "reported", "loss_amount": 2376000 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 2 },
  "summary": { "dead_count": 2, "pending_approval_count": 1, "loss_amount": 4428000 } }
```
Untuk `abk`: `loss_amount` tidak ada di butir maupun `summary`. Butir tanpa `allowed_actions` (persetujuan hanya dari detail).

### 5.26 `GET /v1/mortalities/defaults` — nilai awal form Catat Kematian

Respons: `{ "data": { "price_per_kg_amount": 90000 } }` — 💰 hanya bila `finance.view` atau `mortality.approve`; tanpa izin respons `{ "data": {} }` dan aplikasi menyembunyikan field `Harga per kg`. Nilai dari pengaturan farm (`Terisi dari pengaturan.`).

### 5.27 `POST /v1/mortalities` 🔁 — catat kematian

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `date` | tanggal | ya | ≥ `entry_date` ternak; ≤ hari ini | ⚠ `Tanggal wajib diisi.` |
| `eartag` | string | ya | ternak farm ini dan `status=active` | `Eartag wajib diisi dengan ternak yang masih ada di farm.` (kosong · tidak dikenal `reference_not_found` · sudah keluar `not_allowed`) |
| `death_weight_g` | integer | ya | > 0; ≤ 250.000 (`out_of_range`) | `Bobot saat mati wajib diisi.` · `Bobot {kg} kg untuk {eartag} tidak wajar (batas: 0–250 kg). Periksa kembali input.` |
| `price_per_kg_amount` 💰 | integer | – | ≥ 0; **hanya boleh dikirim** oleh pemilik `finance.view`/`mortality.approve` (tanpa izin → `422` · `not_allowed`); tidak dikirim → nilai pengaturan | ⚠ `Harga per kg tidak dapat diisi oleh akun ini.` |
| `cause` | string | ya | tidak kosong, ≤ 120 | `Penyebab wajib diisi.` |
| `officer_id` | ID | ya | pegawai aktif | ⚠ `Petugas wajib dipilih.` |
| `photo_upload_id` | ID | – | unggahan `purpose=mortality_proof` (aplikasi lama: `livestock_document`, tetap diterima); gambar ≤ 5 MB (batas ditegakkan di `POST /v1/uploads`) | ⚠ `Foto bukti tidak dapat dipakai. Unggah ulang.` |
| `notes` | string | – | ≤ 1000 | ⚠ `Catatan terlalu panjang.` |

Respons `201` = `Mortality` lengkap (`status=reported`; field 💰 sesuai izin).

```json
{ "data": { "id": "…", "number": "MATI-2026-11-0002", "date": "2026-11-10", "death_weight_g": 26400, "cause": "Kembung",
  "livestock": { "id": "…", "eartag": "DMB-0098", "sex": "female", "breed_name": "Garut", "status": "dead", "location": { "pen_id": "…", "pen_name": "Kandang 1", "block_id": "…", "block_code": "K2", "is_quarantine_block": true } },
  "officer": { "id": "…", "name": "Slamet" }, "status": "reported", "notes": null, "photo_url": null, "exit_id": "0193…c06",
  "reported_by": { "id": "…", "name": "Slamet" }, "created_at": "2026-11-10T06:15:00+07:00", "approved_by": null, "approved_at": null,
  "allowed_actions": [] } }
```
(Contoh untuk `abk`: tanpa `loss_amount`/`price_per_kg_amount`, tanpa aksi.)

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | ternak terikat transaksi berjalan yang harus dilepas dulu (Sales Order aktif / jadwal potong) — ⚠ `Ternak sedang dipakai transaksi lain. Hubungi manajer farm.` |
| 422 | `reference_not_found` / `validation_failed` / `out_of_range` | tabel field |

Aturan bisnis (aksi tidak bisa dibatalkan dari aplikasi):
1. Nomor `MATI-YYYY-MM-NNNN`; `status=reported` (menunggu persetujuan).
2. `loss_amount = round(death_weight_g × price_per_kg_amount / 1000)` — disimpan saat dibuat (contoh 26.400 g × Rp 90.000 = Rp 2.376.000).
3. Ternak **langsung** `active → dead`, dikeluarkan dari isi blok; dibuat catatan `Exit` otomatis (`category=dead`, `source.type=mortality`, `exit_weight_g=death_weight_g`, `cause`).
4. Episode karantina berjalan milik ternak → `status=dead`, `end_date=date`.
5. Notifikasi ke pemilik `mortality.approve` (tanpa rupiah untuk penerima tanpa izin uang).

### 5.28 `GET /v1/mortalities/{id}` — detail kematian

Respons `Mortality` lengkap. `allowed_actions`: `approve` (tombol `Setujui`) bila `mortality.approve` × `status=reported`.

```json
{ "data": { "id": "…", "number": "MATI-2026-11-0001", "date": "2026-11-02", "death_weight_g": 22800, "cause": "Diare",
  "livestock": { "id": "…", "eartag": "DMB-0109", "sex": "female", "breed_name": "Ekor Gemuk", "status": "dead", "location": { "pen_id": "…", "pen_name": "Kandang 3", "block_id": "…", "block_code": "B1", "is_quarantine_block": false } },
  "officer": { "id": "…", "name": "Agus" }, "status": "reported", "price_per_kg_amount": 90000, "loss_amount": 2052000,
  "notes": "Ditemukan pagi hari, sudah lemas sejak kemarin sore.", "photo_url": "https://…sig=…", "exit_id": "…",
  "reported_by": { "id": "…", "name": "Agus" }, "created_at": "2026-11-02T06:40:00+07:00", "approved_by": null, "approved_at": null,
  "allowed_actions": ["approve"] } }
```

### 5.29 `POST /v1/mortalities/{id}/approve` 🔁 — setujui laporan kematian

Tanpa body (`{}`). Respons `200` = `Mortality` lengkap (`status=approved`, `approved_by`, `approved_at`, `allowed_actions=[]`).

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | status bukan `reported` | ⚠ `Laporan kematian ini sudah disetujui.` |
| 422 | `period_closed` | `date` laporan di periode akuntansi tertutup (hanya bila persetujuan memposting kerugian — Q-04) | pesan baku modul Keuangan |

Aturan bisnis: transisi tunggal `reported → approved`; tidak ada penolakan/pembatalan di mobile. Penyetuju boleh sama dengan pelapor (Q-02). Status ternak dan catatan `Exit` tidak berubah (sudah dibuat di §5.27).

### 5.30 Lookup milik modul ini

Pola §10 konvensi: `GET /v1/lookups/{name}?q=&limit=&cursor=` → `[{ id, label, sublabel, disabled }]`.

| Lookup | Parameter tambahan | `label` · `sublabel` | Dipakai |
|---|---|---|---|
| `livestock` | `status` (bawaan `active`), `sex`, `pen_id`, `exclude_id`, `is_quarantined` | eartag · `{kelamin} · {ras} · {kandang}` dirangkai server (`Jantan · Garut · Kandang 2`) + field tambahan `last_weight_g` (integer \| null) dan `pen_name` | AFMS-115 `Pilih Ternak` (chip kandang → `pen_id`); AFMS-103 `ID induk` & AFMS-105 `Induk` (`sex=female`, `exclude_id`) |
| `breeds` | – | nama ras · – | Filter AFMS-101, AFMS-103, AFMS-105 |
| `treatment-types` | – | nama jenis penanganan (Pengobatan, Pemeriksaan, Health Clearance, Obat Cacing, Potong Kuku, Vitamin, …) · – | AFMS-110 |
| `health-complaints` | – | nama penyakit/keluhan · – (hanya butir aktif; master `Penyakit` dinonaktifkan → hilang dari pilihan); `q` tanpa hasil → aplikasi menawarkan nilai ketikan sebagai teks baru (dikirim sebagai `complaint` string, bukan ID) | AFMS-110 |
| `mortality-causes` | – | nama penyebab kematian (master `Penyebab Kematian`, `07` §6.2.1) · –; hanya butir aktif; urut nama. **Saran, bukan rujukan:** form tetap mengirim `cause` sebagai teks (§5.27) — `q` tanpa hasil → nilai ketikan dikirim apa adanya. Kontrak §5.27 tidak berubah (aplikasi lama tetap valid) | AFMS-118 (web: form Catat Kematian) |

`q` pada `livestock` mencari eartag. `disabled=true` tidak dipakai di AFMS-115 (ternak tidak aktif tidak dikembalikan sama sekali).

Lookup **milik modul lain** yang dipakai form di dokumen ini (nama diasumsikan; kontraknya di dokumen pemilik): `pens`, `blocks` (parameter `pen_id`, `type=quarantine|regular`; butir memuat `is_quarantine_block` dan sisa kapasitas), `suppliers`, `partners`, `employees` (pemilih `Petugas`), `stock-items` (parameter `category=medicine` untuk pemilih `Obat`).

## 6. Asumsi & pertanyaan

Semua butir di bawah adalah keputusan dokumen ini yang **tidak dinyatakan** spesifikasi layar (⚠). Opsi bawaan dipilih yang paling konservatif.

| # | Topik | Keputusan di dokumen ini ⚠ | Yang perlu dikonfirmasi |
|---|---|---|---|
| Q-01 | String izin tulis | `livestock.manage` (ubah ternak, ternak masuk) dan `mortality.approve` (setujui) — keduanya tidak tertulis harfiah di `RBAC.md`, tercakup wildcard `farm-manager` | Tambahkan ke katalog izin resmi? Izin untuk `management`/`cold-storage`/`auditor` pada modul ini belum ada |
| Q-02 | Rupiah di Kematian | 💰 dibuka oleh `finance.view` **atau** `mortality.approve`, karena prototipe menampilkan kerugian ke `farm-manager` (tanpa `finance.view`) tetapi tidak ke `abk` | Lebih baik izin khusus (mis. `mortality.cost`)? Bolehkah pelapor menyetujui laporannya sendiri? |
| Q-03 | Harga beli di Ubah Ternak | `purchase_price_amount` dan `accumulated_cost_amount` hanya dibaca oleh `finance.view`; pemilik `livestock.manage` boleh **menulis** harga beli tanpa menerima nilainya kembali. Artboard `Ubah-Ternak` menampilkan `1.850.000` terisi untuk Farm Manager — bertentangan dengan aturan Detail Ternak | Apakah Farm Manager boleh melihat harga beli (di form saja / di detail juga)? |
| Q-04 | Efek ke Keuangan | Ternak Masuk asal Pembelian + harga → biaya sistem *Pembelian Ternak*; keluar manual tidak memposting apa pun; kerugian kematian tidak diposting oleh modul ini | Kapan kerugian kematian diakui (saat dilaporkan / disetujui / tidak sama sekali)? Apakah `period_closed` berlaku untuk Ternak Masuk tanpa harga, timbang, kesehatan? |
| Q-05 | Kondisi `Sakit` | Kondisi berubah `sick` bila `complaint` terisi; kembali `healthy` lewat Tandai Sembuh / Akhiri Karantina dengan clearance. Form tidak punya field Kondisi | Aturan sebenarnya penentu `Sakit`? Bagaimana kondisi `Lemah`/`Menyusui`/`Sapih` diubah setelah ternak masuk (tidak ada layar mobile)? |
| Q-06 | Penimbangan | Batas 0–250 kg & ambang 30 % = pengaturan server; selang jadwal timbang (penentu *Belum Ditimbang*) = pengaturan farm; timbang ganda per ternak per hari diizinkan; `GET /v1/weighings` memakai `date` tunggal, bukan `period`; daftar hanya memuat catatan berlaku (`superseded` disembunyikan), lencana `Dikoreksi` ada di catatan **pengganti** | Nilai selang jadwal? Lencana `Dikoreksi` di catatan lama atau pengganti? Siapa penerima notifikasi *Tidak wajar*? |
| Q-07 | `Tindakan lain: Ubah` di Detail Kesehatan | Tombol ⋮ ada di prototipe tetapi form ubah catatan kesehatan tidak digambar → **tidak ada** `PATCH /v1/health-records/{id}` | Bangun endpoint ubah (field mana yang boleh diubah, sampai kapan)? |
| Q-08 | Obat & stok | `dose` teks bebas → stok obat tidak dikurangi, biaya kesehatan tidak diposting dari Catat Kesehatan | Perlukah `medicine_qty` + `unit` terstruktur agar stok & biaya sistem (*Obat & Vaksin*) terisi otomatis? |
| Q-09 | Akhir karantina | `Health clearance = Tidak` tetap mengakhiri episode dengan status `cleared` (kondisi ternak tidak diubah). *Tandai Sembuh* mengakhiri episode dengan `destination=stay` (ternak tidak dipindah, tanpa mutasi). `Tandai Sembuh` hanya tersedia bila ada `complaint` atau `status_after=quarantine` | Status apa untuk clearance `Tidak`? Saat Tandai Sembuh, ternak otomatis kembali ke blok asal? |
| Q-10 | Foto & dokumen | Foto bukti kematian memakai `mortality_proof` (izin `mortality.manage`, supaya ABK bisa mengirimnya). Foto ternak belum punya `purpose` sendiri → sementara memakai `livestock_document`. Tab Dokumen hanya-baca (tanpa unggah dari HP); `file_url` bertanda tangan dikirim langsung di daftar | Tambah `purpose` `livestock_photo`? Dari mana dokumen ternak berasal (web saja)? |
| Q-11 | Catat Ternak Keluar | Ternak yang sedang dikarantina atau terikat Sales Order / jadwal potong **ditolak**; `Total Keluar` mencakup keluar manual; status ternak hasil keluar manual = `exited` (label lencana belum ada), hasil potong = `slaughtered` | Bolehkah ternak karantina dihibahkan/dipindah farm? Label lencana Master Data untuk `exited`/`slaughtered`? Kolom strip untuk keluar manual? |
| Q-12 | Ringkasan & saringan | `summary` Master Data = populasi aktif farm (tidak ikut saringan); `Penanganan`/`Sembuh` dan `Mati`/`Kerugian` mengikuti chip periode walau label prototipe tertulis “bulan ini”; isi sheet Filter di AFMS-104/106/109/112/114/117 dan kolom cari di luar AFMS-101 tidak digambar — parameter bertanda ⚠ adalah usulan minimal | Daftar saringan resmi tiap layar; apakah label strip ikut berubah mengikuti periode |
| Q-13 | Eartag | Unik per farm termasuk ternak yang sudah keluar (eartag tidak dipakai ulang); dinormalkan huruf besar; pola (`DMB-`/`ALF-`) tidak divalidasi | Bolehkah eartag ternak keluar dipakai ulang? Ada pola wajib per farm? |
| Q-14 | `Petugas` | `officer_id` merujuk pegawai (lookup `employees`); bila tidak dikirim, server memakai pegawai yang tertaut ke pengguna | Bagaimana bila pengguna (mis. `super-admin`) tidak punya data pegawai — wajib pilih? |
| Q-15 | `GET /v1/livestock/resolve` | `404 not_found` dipetakan aplikasi ke galat field (`Ternak tidak ditemukan.`), menyimpang dari pemetaan baku 404 → layar *Data tidak ditemukan* | Setuju pengecualian ini, atau pakai `200` dengan `data: null`? |
