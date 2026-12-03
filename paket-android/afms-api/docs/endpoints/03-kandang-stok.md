# 03 · Kandang, Mutasi, Serah Terima, Stok & Persediaan, Pembelian, Pemberian Pakan

Mengikuti `../API-CONVENTIONS.md`. Dokumen ini hanya menulis hal yang spesifik modul. Sumber kebutuhan: `docs/spec/rinci/05-kandang.md`, `rinci/06-stok-pakan.md`, `screens/21`–`24`, `RBAC.md`, `SCOPE-MOBILE-VS-WEB.md`. Tanda ⚠ = keputusan dokumen ini (tidak dinyatakan spesifikasi layar), dirangkum di §6.

## 1. Cakupan

| ID layar | Layar | Paket Go |
|---|---|---|
| AFMS-201 | Kandang (ringkasan, kartu kandang, tampilan Blok kosong) | `pen` |
| AFMS-202 | Detail Kandang (peta blok, nada petak) | `pen` |
| AFMS-203 | Detail Blok + Sheet QR Blok | `pen` |
| AFMS-204 | Mutasi (daftar) | `transfer` |
| AFMS-205 | Buat Mutasi (wizard 3 langkah) | `transfer` |
| AFMS-206 | Detail Mutasi | `transfer` |
| AFMS-207 | Serah Terima Shift (daftar) | `handover` |
| AFMS-208 | Buat Serah Terima | `handover` |
| AFMS-209 | Detail Serah Terima | `handover` |
| AFMS-301 | Stok & Persediaan | `stock` |
| AFMS-302 | Kartu Stok (Per Hari / Transaksi, hapus transaksi) | `stock` |
| AFMS-303 | Pembelian Persediaan | `purchase` |
| AFMS-304 | Daftar Pembelian (tandai dibayar, hapus) | `purchase` |
| AFMS-305 | Item Baru / Ubah Item | `stock` |
| AFMS-306 | Penyesuaian Stok | `stock` |
| AFMS-307 | Catat Pemakaian (non-pakan) | `stock` |
| AFMS-308 | Pemberian Pakan (daftar) | `feeding` |
| AFMS-309 | Catat Pemberian Pakan | `feeding` |
| AFMS-310 | Detail Pemberian Pakan + Sheet Hapus catatan | `feeding` |

**Di luar cakupan (web-only, tidak didesain):** master kandang/blok (buat/ubah/hapus), cetak label QR blok, **penerimaan & penyelesaian mutasi** berstatus Dikirim, kategori item baru, master supplier, master shift, tindak lanjut selisih (variance).

**Milik modul lain, hanya dirujuk:** daftar ternak tersaring kandang/blok (`GET /v1/livestock?pen_id=&block_id=`, modul Ternak), episode karantina (modul Kesehatan), baris Biaya `BIAYA-…` (modul Keuangan), dokumen selisih `SELISIH-…` (modul Variance), pemilih petugas (`/v1/lookups/employees`, modul Tim Kandang ⚠).

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/pens` | `farm.view` | AFMS-201 | `pen.List` | |
| GET | `/v1/pens/{id}` | `farm.view` | AFMS-202 | `pen.Get` | |
| GET | `/v1/blocks` | `farm.view` | AFMS-201 (Blok kosong) | `pen.ListBlocks` | |
| GET | `/v1/blocks/{id}` | `farm.view` | AFMS-203 | `pen.GetBlock` | |
| GET | `/v1/transfers` | `transfer.view` | AFMS-204 | `transfer.List` | |
| GET | `/v1/transfers/candidates` | `transfer.manage` | AFMS-205 (langkah 2) | `transfer.ListCandidates` | |
| POST | `/v1/transfers` | `transfer.manage` | AFMS-205 | `transfer.Create` | 🔁 |
| GET | `/v1/transfers/{id}` | `transfer.view` | AFMS-206 | `transfer.Get` | |
| GET | `/v1/handovers` | `handover.view` | AFMS-207 | `handover.List` | |
| POST | `/v1/handovers` | `handover.manage` | AFMS-208 | `handover.Create` | 🔁 |
| GET | `/v1/handovers/{id}` | `handover.view` | AFMS-209 | `handover.Get` | |
| GET | `/v1/stock-items` | `feed.view` | AFMS-301 | `stock.ListItems` | |
| POST | `/v1/stock-items` | `master.manage` | AFMS-305 | `stock.CreateItem` | 🔁 |
| GET | `/v1/stock-items/{id}` | `feed.view` | AFMS-302, AFMS-305 (ubah), AFMS-306, AFMS-307 | `stock.GetItem` | |
| PATCH | `/v1/stock-items/{id}` | `master.manage` | AFMS-305 (ubah) | `stock.UpdateItem` | |
| GET | `/v1/stock-items/{id}/daily` | `feed.view` | AFMS-302 (Per Hari) | `stock.ListDaily` | |
| GET | `/v1/stock-items/{id}/movements` | `feed.view` | AFMS-302 (Transaksi) | `stock.ListMovements` | |
| POST | `/v1/stock-items/{id}/adjustments` | `feed.manage` | AFMS-306 | `stock.CreateAdjustment` | 🔁 |
| POST | `/v1/stock-items/{id}/usages` | `feed.manage` | AFMS-307 | `stock.CreateUsage` | 🔁 |
| POST | `/v1/stock-items/{id}/delete-movement` | `feed.manage` | AFMS-302 (Hapus transaksi) | `stock.DeleteMovement` | 🔁 |
| GET | `/v1/stock-purchases` | `master.view` | AFMS-304 | `purchase.List` | |
| POST | `/v1/stock-purchases` | `master.manage` | AFMS-303 | `purchase.Create` | 🔁 |
| POST | `/v1/stock-purchases/{id}/mark-paid` | `master.manage` | AFMS-304 (dialog) | `purchase.MarkPaid` | 🔁 |
| POST | `/v1/stock-purchases/{id}/delete` | `master.manage` | AFMS-304 (hapus) | `purchase.Delete` | 🔁 |
| GET | `/v1/feedings` | `feed.view` | AFMS-308 | `feeding.List` | |
| GET | `/v1/feedings/form` | `feed.manage` | AFMS-309 | `feeding.GetForm` | |
| POST | `/v1/feedings` | `feed.manage` | AFMS-309 | `feeding.Create` | 🔁 |
| GET | `/v1/feedings/{id}` | `feed.view` | AFMS-310 | `feeding.Get` | |
| POST | `/v1/feedings/{id}/remove-item` | `feed.manage` | AFMS-310 (Hapus catatan) | `feeding.RemoveItem` | 🔁 |
| GET | `/v1/lookups/pens` | `farm.view` | AFMS-205, 208, 303, 307, 309, filter | `lookup.Pens` | |
| GET | `/v1/lookups/blocks` | `farm.view` | AFMS-205, 208, 309, filter | `lookup.Blocks` | |
| GET | `/v1/lookups/stock-items` | `feed.view` | AFMS-303, filter 304/308, menu Penyesuaian | `lookup.StockItems` | |
| GET | `/v1/lookups/stock-categories` | `feed.view` | AFMS-301 (chip), AFMS-305 | `lookup.StockCategories` | |
| GET | `/v1/lookups/suppliers` | `master.view` | AFMS-303, AFMS-305, filter 304 | `lookup.Suppliers` | |
| GET | `/v1/lookups/shifts` | `handover.view` | AFMS-208, filter 207 | `lookup.Shifts` | |

**Catatan izin (⚠, lihat §6 A1–A3):**
- `abk` punya `feed.*`, tetapi spesifikasi melarang ABK melihat rupiah serta memakai Pembelian, Daftar Pembelian, dan Item Baru. `RBAC.md` tidak punya izin terpisah untuk itu, sehingga dokumen ini memakai `master.manage` (tulis) dan `master.view` (baca) — dimiliki `farm-manager`/`super-admin`, tidak dimiliki `abk`.
- **Izin uang modul ini** = `finance.view` **atau** `master.view`. `farm-manager` melihat rupiah stok di prototipe tetapi tidak punya `finance.view`, jadi `finance.view` saja tidak cukup. Semua field 💰 di dokumen ini memakai aturan tersebut; tanpa izin, field dihilangkan dari JSON.
- `transfer.receive` ada di daftar izin ABK, tetapi `SCOPE-MOBILE-VS-WEB.md` §3.5 menyatakan penerimaan dilakukan lewat web. Endpoint `POST /v1/transfers/{id}/receive` **tidak didesain di sini** (web-only); lihat §5.2.4.

## 3. Enum

Nilai dikirim API; label Indonesia ada di aplikasi.

| Enum | Nilai | Label aplikasi |
|---|---|---|
| `block.fill_state` | `empty` | Kosong (isi = 0) |
| | `filled` | Terisi (0 < isi/maks < 95%) |
| | `almost_full` | Hampir penuh (isi/maks ≥ 95%) |
| | `full` | Penuh (isi ≥ maks) |
| `transfer.type` | `pen` | Mutasi Kandang |
| | `block` | Mutasi Blok |
| | `animal` | Mutasi Hewan |
| `transfer.status` | `recorded` | Tercatat |
| | `sent` | Dikirim (hanya mutasi lama; diselesaikan di web) |
| `transfer.reason` | `separation` | Pemisahan |
| | `capacity` | Kapasitas |
| | `quarantine` | Karantina |
| | `other` | Lainnya |
| `transfer.quarantine_reason` | `sick` | Sakit (lencana `Karantina · Sakit`) |
| | `birth` | Melahirkan (lencana `Karantina · Melahirkan`) |
| `transfer.quarantine_effect` | `none` | Mutasi ini tidak mengubah status karantina. |
| | `started` | `{n} ekor mulai dikarantina` |
| | `ended` | `{n} ekor selesai karantina` |
| `transfer_item.result` | `moved` | Dipindahkan |
| | `in_transit` | Dalam perjalanan |
| `block_event.direction` | `in` / `out` | masuk / keluar |
| `handover.supply_status` (pakan & air) | `sufficient` | Cukup |
| | `low` | Kurang |
| | `empty` | Habis |
| `stock_item.stock_status` | `safe` | Aman (sisa ≥ minimum dan sisa > 0) |
| | `low` | Menipis (0 < sisa < minimum) |
| | `out` | Habis (sisa = 0) |
| `stock_item.status` | `active` / `inactive` | Aktif / Nonaktif |
| `stock_category.kind` | `feed` | Pakan |
| | `medicine` | Obat |
| | `vitamin` | Vitamin |
| | `supplement` | Suplemen / Mineral |
| | `other` | Lainnya |
| `stock_movement.type` | `purchase` | Pembelian |
| | `usage` | Pemakaian (termasuk pemberian pakan) |
| | `adjustment` | Penyesuaian |
| `stock_movement.source_type` | `purchase` · `feeding` · `usage` · `adjustment` | (tanpa label; menentukan tautan sumber) |
| `input_unit` | `base` | satuan dasar item (mis. `kg`) |
| | `package` | kemasan item (mis. `karung`) |
| `purchase.payment_status` | `unpaid` | Belum Dibayar |
| | `paid` | Sudah Dibayar |
| `feeding.time_slot` | `morning` | Pagi |
| | `midday` | Siang |
| | `evening` | Sore |
| | `night` | Malam |

`health_status` (`healthy` Sehat / `sick` Sakit) dan `sex` (`male` Jantan / `female` Betina) mengikuti dokumen modul Ternak.

## 4. Skema

Objek rujukan ringkas dipakai berulang: `PenRef` = `{ id, name, code }`; `BlockRef` = `{ id, name, code }`; `UserRef` = `{ id, name }`; `ItemRef` = `{ id, name, unit }`.

### 4.1 `Pen` (butir daftar & kepala detail)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `name` | string | `Kandang 1` |
| `code` | string | `K1` |
| `farm_name` | string | subjudul detail (`K2 · Alfatihah Farm`); hanya di detail |
| `capacity` | integer | jumlah kapasitas blok (ekor) |
| `population` | integer | ternak aktif; dihitung server, tidak pernah diketik |
| `utilization_pct` | number | 1 desimal, `population / capacity × 100` |
| `block_count` | integer | |
| `filled_block_count` | integer | blok dengan isi > 0 |
| `avg_weight_g` | integer \| null | rata-rata bobot terakhir ternak yang pernah ditimbang |
| `total_weight_g` | integer | hanya di detail |
| `sick_count` | integer | |
| `quarantined_count` | integer | hanya di detail |
| `unassigned_count` | integer | ternak di kandang tanpa blok (`0 ekor belum punya blok`); hanya di detail |
| `blocks` | `Block[]` | hanya di detail, urut nama |
| `allowed_actions` | string[] | `create_handover` |

### 4.2 `Block`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `name`, `code` | string | `A1`, `K2-A1` (kode = `K{nomor kandang}-{nama blok}`) |
| `pen` | `PenRef` | |
| `is_quarantine` | boolean | blok karantina |
| `capacity` | integer | maks |
| `population` | integer | |
| `remaining` | integer | `max(capacity − population, 0)` |
| `fill_state` | enum | §3 |
| `total_weight_g` | integer | |
| `sick_count` | integer | |

Tambahan di detail (`GET /v1/blocks/{id}`):

| Field | Tipe | Keterangan |
|---|---|---|
| `weighed_count` | integer | `24 dari 24 ekor ditimbang`; 0 → aplikasi menulis `Belum ada data timbang` |
| `male_count`, `female_count`, `quarantined_count` | integer | strip 4 kolom |
| `avg_weight_g`, `max_weight_g`, `min_weight_g` | integer \| null | seksi Bobot Blok |
| `last_weighing_date` | date \| null | |
| `updated_at` | waktu | `Update terakhir …` (mutasi, timbang, atau kesehatan) |
| `qr_payload` | string | isi QR = kode blok (`K2-A1`) ⚠; gambar QR dibuat aplikasi |
| `livestock_preview` | objek[] | maks. 5 ⚠: `{ id, eartag, sex, breed, weight_g, health_status }`; daftar penuh lewat modul Ternak |
| `recent_events` | objek[] | maks. 5 ⚠: `{ livestock_id, eartag, direction, from: {pen, block}, to: {pen, block}, date, actor_name, transfer_id }` |
| `allowed_actions` | string[] | `record_health`, `create_handover` |

### 4.3 `Transfer`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `number` | string | `MUTASI-2026-11-0009` |
| `type`, `status` | enum | §3 |
| `date` | date | |
| `source_pen` | `PenRef` | |
| `source_block` | `BlockRef` \| null | `null` bila ternak berasal dari beberapa blok / tanpa blok |
| `dest_pen` | `PenRef` | |
| `dest_block` | `BlockRef` \| null | |
| `livestock_count` | integer | |
| `reason` | enum | |
| `quarantine_reason` | enum \| null | terisi bila `reason=quarantine` |
| `reason_note` | string \| null | terisi bila `reason=other` (mis. `Selesai adaptasi`) |
| `notes` | string \| null | |
| `pic` | `UserRef` | pembuat mutasi |
| `quarantine_effect` | enum | §3 |
| `quarantine_count` | integer | jumlah ekor mulai/selesai karantina (0 bila `none`) |
| `quarantine_items` | objek[] | hanya detail: `{ livestock_id, eartag, quarantine_days }` (`quarantine_days` hanya untuk `ended`) |
| `items` | `TransferItem[]` | hanya detail |
| `created_by` | `UserRef` | hanya detail |
| `created_at` | waktu | hanya detail (`Dicatat oleh Agus · 12 Nov 2026 07.40`) |
| `allowed_actions` | string[] | lihat §5.2.4 |

`TransferItem`: `{ livestock_id, eartag, current_block: BlockRef|null, weight_g, health_status, result }`.

### 4.4 `Handover`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `number` | string | `SERAH-TERIMA-2026-11-0023` |
| `date` | date | |
| `handover_time` | string `HH:MM` | `14:00` |
| `from_shift`, `to_shift` | objek | `{ id, name, start_time, end_time }` |
| `pen` | `PenRef` | |
| `block` | `BlockRef` \| null | `null` = Seluruh kandang |
| `system_count` | integer | cuplikan populasi sistem **saat disimpan** |
| `physical_count` | integer | |
| `difference` | integer | `physical_count − system_count` |
| `sick_count`, `quarantine_count`, `dead_count` | integer | isian petugas |
| `feed_status`, `water_status` | enum | §3 |
| `giver`, `receiver` | `UserRef` | menyerahkan / menerima |
| `issue`, `follow_up`, `notes` | string \| null | hanya detail; `null` ditulis `-` oleh aplikasi |
| `variance` | objek \| null | hanya detail: `{ id, number }` (`SELISIH-2026-11-0003`); `null` bila sesuai |
| `created_at` | waktu | `Waktu input …` |
| `allowed_actions` | string[] | selalu `[]` (baca-saja) |

### 4.5 `StockItem`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `code` | string | `PKN-001`, dibuat server |
| `name` | string | |
| `category` | objek | `{ id, name, kind }` |
| `unit` | string | satuan dasar (`kg`, `ml`, `botol`, `pcs`) |
| `package_unit` | string \| null | `karung` |
| `package_size_qty` | string \| null | isi per kemasan dalam satuan dasar (`"50"`) |
| `on_hand_qty` | string | sisa stok saat ini (bukan per periode) |
| `min_qty` | string | |
| `stock_status` | enum | §3 |
| `status` | enum | `active` / `inactive` |
| `in_qty`, `out_qty` | string | masuk / terpakai pada periode yang diminta (hanya di daftar) |
| `default_supplier` | objek \| null | `{ id, name }` |
| `avg_price` 💰 | integer | harga beli rata-rata per satuan dasar |
| `last_price` 💰 | integer \| null | harga pembelian terbaru per satuan dasar |
| `stock_value_amount` 💰 | integer | `on_hand_qty × avg_price` |
| `version` | integer | untuk `PATCH` dan penyesuaian |
| `allowed_actions` | string[] | `edit`, `adjust`, `record_usage`, `purchase` |

### 4.6 `StockDailyRow`

`{ date, opening_qty, in_qty, out_qty, closing_qty }` — semua string desimal dalam satuan dasar item.

### 4.7 `StockMovement`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `type`, `source_type` | enum | §3 |
| `source_id` | string | id pembelian / pemberian pakan / pemakaian / penyesuaian |
| `source_number` | string \| null | `PAKAN-2026-11-0034` (hanya `feeding`) |
| `date` | date | |
| `qty` | string | **bertanda**: `"500"` masuk, `"-12"` keluar |
| `unit` | string | satuan dasar |
| `pen` | `PenRef` \| null | kandang alokasi / tujuan |
| `time_slot` | enum \| null | hanya `feeding` |
| `package_qty`, `package_unit` | string \| null | hanya `purchase` yang diisi dalam kemasan (`10 karung`) |
| `supplier_name`, `invoice_no` | string \| null | hanya `purchase` |
| `before_qty`, `after_qty` | string \| null | hanya `adjustment` (`Stok 87,5 → 85`) |
| `note` | string \| null | alasan penyesuaian / keterangan |
| `actor_name` | string | petugas / PIC |
| `value_amount` 💰 | integer | nilai transaksi |
| `allowed_actions` | string[] | `delete` |

### 4.8 `StockPurchase`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `delivery_date` | date | Tanggal kirim |
| `invoice_no` | string \| null | No. nota |
| `supplier` | objek \| null | `{ id, name }` |
| `pen` | `PenRef` \| null | `null` = `Gudang / umum` |
| `payment_status` | enum | |
| `paid_date` | date \| null | |
| `pic` | `UserRef` | |
| `notes` | string \| null | |
| `items` | objek[] | `{ id, item: ItemRef, qty, unit, package_qty, package_unit, unit_price 💰, line_amount 💰 }` — `qty` selalu satuan dasar |
| `total_amount` 💰 | integer | dihitung server |
| `cost` | objek | `{ id, number, amount 💰 }` — Pengeluaran yang diposting otomatis (`BIAYA-2026-11-0021`) |
| `allowed_actions` | string[] | `mark_paid`, `delete` |

Seluruh sumber daya pembelian hanya untuk pemegang `master.view`; ABK menerima `403 forbidden`.

### 4.9 `Feeding`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | string | |
| `number` | string | `PAKAN-2026-11-0037` |
| `date` | date | |
| `time_slot` | enum | |
| `pen` | `PenRef` | |
| `block` | `BlockRef` \| null | `null` = tanpa blok |
| `officer` | `UserRef` | petugas = pengguna yang mencatat |
| `purpose` | string | `Pakan harian` |
| `notes` | string \| null | |
| `items` | `FeedingItem[]` | di daftar: tanpa field uang, tanpa `allowed_actions` |
| `item_count` | integer | `3 jenis pakan` |
| `total_qty` | string | jumlah seluruh baris (satuan dasar) |
| `unit` | string | `kg` |
| `total_value_amount` 💰 | integer | |
| `is_deleted` | boolean | `true` bila seluruh baris sudah dihapus (hanya detail) |
| `created_at` | waktu | hanya detail |
| `allowed_actions` | string[] | `remove_item`, `create_again` |

`FeedingItem`: `{ id, item: ItemRef, qty, unit, avg_price 💰, value_amount 💰, allowed_actions: ["delete"] }`.

## 5. Endpoint

### 5.1 Kandang & blok (`pen`)

#### 5.1.1 `GET /v1/pens` — AFMS-201

Query: `q` (nama/kode kandang), `limit`, `cursor`, `sort` (bawaan `name`). Tanpa saringan periode. Daftar kandang kecil; klien boleh `limit=100`.

```json
{
  "data": [
    { "id": "0193…a1", "name": "Kandang 1", "code": "K1", "capacity": 60, "population": 49,
      "utilization_pct": 81.7, "block_count": 4, "filled_block_count": 4,
      "avg_weight_g": 31800, "sick_count": 2, "allowed_actions": ["create_handover"] }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 },
  "summary": { "pen_count": 3, "block_count": 10, "capacity": 234, "population": 120,
    "utilization_pct": 51.3, "utilization_warning_pct": 95,
    "empty_block_count": 2, "empty_block_capacity": 58 }
}
```

- `summary` mencakup **seluruh farm**, tidak ikut `q`.
- `utilization_warning_pct` dikirim server (bawaan 95) agar teks `batas peringatan 95%` dan warna tidak di-hardcode ⚠.
- Hanya kandang aktif. `allowed_actions`: `create_handover` bila `handover.manage`.
- Galat khusus: tidak ada.

#### 5.1.2 `GET /v1/pens/{id}` — AFMS-202

Mengembalikan `Pen` lengkap dengan `blocks[]` (semua blok, tanpa paging).

```json
{ "data": { "id": "0193…a2", "name": "Kandang 2", "code": "K2", "farm_name": "Alfatihah Farm",
  "capacity": 90, "population": 46, "utilization_pct": 51.1, "block_count": 3, "filled_block_count": 2,
  "avg_weight_g": 35200, "total_weight_g": 1619200, "sick_count": 1, "quarantined_count": 0, "unassigned_count": 0,
  "blocks": [
    { "id": "0193…b1", "name": "A1", "code": "K2-A1", "pen": { "id": "0193…a2", "name": "Kandang 2", "code": "K2" },
      "is_quarantine": false, "capacity": 30, "population": 24, "remaining": 6, "fill_state": "filled",
      "total_weight_g": 852000, "sick_count": 1 }
  ],
  "allowed_actions": ["create_handover"] } }
```

- `fill_state` dihitung server dengan aturan §3 (urutan uji: `empty` → `full` → `almost_full` → `filled`).
- Tautan *Lihat Juga* memakai endpoint lain dengan saringan `pen_id` (`/v1/livestock`, `/v1/transfers`, `/v1/handovers`).
- Galat: `404 not_found`.

#### 5.1.3 `GET /v1/blocks` — AFMS-201 tampilan Blok kosong

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `pen_id` | UUID | – | kandang di farm aktif |
| `is_empty` | boolean | – | `true` → hanya blok dengan `population = 0` |
| `code` | string | – | cocok persis kode blok (dipakai penyelesaian hasil Scan QR ⚠) |
| `limit`, `cursor` | | – | §5 konvensi; urut `pen.code`, `name` |

Respons: `Block[]` (skema §4.2 dasar). `summary`: `{ "block_count": 10, "empty_block_count": 2, "empty_block_capacity": 58 }` untuk seluruh farm (tidak ikut saringan). Aplikasi mengelompokkan per `pen` dan menampilkan `Tidak ada blok kosong di kandang ini.` untuk kandang tanpa butir (daftar kandang dari `GET /v1/pens`).

#### 5.1.4 `GET /v1/blocks/{id}` — AFMS-203 + Sheet QR

```json
{ "data": { "id": "0193…b1", "name": "A1", "code": "K2-A1",
  "pen": { "id": "0193…a2", "name": "Kandang 2", "code": "K2" }, "is_quarantine": false,
  "capacity": 30, "population": 24, "remaining": 6, "fill_state": "filled",
  "total_weight_g": 852000, "weighed_count": 24, "male_count": 14, "female_count": 10,
  "sick_count": 1, "quarantined_count": 0,
  "avg_weight_g": 35500, "max_weight_g": 43200, "min_weight_g": 27800,
  "last_weighing_date": "2026-11-10", "updated_at": "2026-11-12T09:15:00+07:00",
  "qr_payload": "K2-A1",
  "livestock_preview": [ { "id": "0193…c1", "eartag": "DMB-0142", "sex": "male", "breed": "Garut", "weight_g": 38500, "health_status": "healthy" } ],
  "recent_events": [ { "livestock_id": "0193…c9", "eartag": "DMB-0160", "direction": "in",
      "from": { "pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "block": { "id": "…", "name": "A2", "code": "K2-A2" } },
      "to": { "pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "block": { "id": "…", "name": "A1", "code": "K2-A1" } },
      "date": "2026-11-12", "actor_name": "Agus", "transfer_id": "0193…d1" } ],
  "allowed_actions": ["record_health", "create_handover"] } }
```

- Blok kosong: `population=0`, `livestock_preview=[]`, `recent_events=[]`, bobot `null` → aplikasi menampilkan keadaan kosong.
- `allowed_actions`: `record_health` bila `health.manage` dan blok berisi; `create_handover` bila `handover.manage`.
- Cetak label QR: web-only, tidak ada endpoint.
- Galat: `404 not_found`.

### 5.2 Mutasi (`transfer`)

#### 5.2.1 `GET /v1/transfers` — AFMS-204

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `type` | enum | – | `pen` \| `block` \| `animal`; boleh dipisah koma |
| `period`, `from`, `to` | | – | bawaan `this_month` |
| `pen_id` | UUID | – | cocok dengan kandang asal **atau** tujuan |
| `block_id` | UUID | – | cocok dengan blok asal **atau** tujuan |
| `status` | enum | – | `recorded` \| `sent` |
| `limit`, `cursor`, `sort` | | – | bawaan `-date`, lalu `-created_at` |

```json
{
  "data": [ { "id": "0193…d1", "number": "MUTASI-2026-11-0009", "type": "block", "status": "recorded", "date": "2026-11-12",
      "source_pen": { "id": "…", "name": "Kandang 3", "code": "K3" }, "source_block": { "id": "…", "name": "B1", "code": "K3-B1" },
      "dest_pen": { "id": "…", "name": "Kandang 3", "code": "K3" }, "dest_block": { "id": "…", "name": "B2", "code": "K3-B2" },
      "livestock_count": 5, "reason": "capacity", "quarantine_reason": null, "reason_note": null,
      "pic": { "id": "…", "name": "Agus" }, "quarantine_effect": "none", "quarantine_count": 0, "allowed_actions": [] } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 9 },
  "summary": { "transfer_count": 9, "count_by_type": { "pen": 2, "block": 5, "animal": 2 }, "livestock_moved_count": 31 }
}
```

- `summary` = **bulan berjalan** (label layar tetap `Mutasi bulan ini`), **tidak ikut** saringan apa pun ⚠.
- Kaki `Menampilkan 5 dari 9 mutasi bulan ini` memakai `page.total`.

#### 5.2.2 `GET /v1/transfers/candidates` — AFMS-205 langkah 2

Daftar ternak yang boleh dipilih (aktif, belum keluar/mati, tidak sedang `in_transit`).

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `type` | enum | ✓ | `pen` \| `block` \| `animal` |
| `source_pen_id` | UUID | bila `type` ≠ `animal` | |
| `source_block_id` | UUID | bila `type=block` | harus blok dari `source_pen_id` |
| `scope` | string | – | hanya `type=animal`: `quarantined` (bawaan) \| `all` |
| `q` | string | – | awalan/bagian eartag |
| `limit`, `cursor` | | – | urut `eartag` |

```json
{
  "data": [ { "livestock_id": "0193…c5", "eartag": "DMB-0171", "sex": "male", "weight_g": 21400,
      "pen": { "id": "…", "name": "Kandang 1", "code": "K1" }, "block": { "id": "…", "name": "K1", "code": "K1-K1" },
      "health_status": "sick", "is_quarantined": true, "quarantine_day": 6 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 6 },
  "summary": { "source_population": 22, "quarantined_count": 6 }
}
```

- `summary.source_population` = isi asal (`Dari Kandang 2 · A2 · 22 ekor`); `quarantined_count` = angka chip `Dikarantina (6)`. Keduanya tidak ikut `q`.
- `Pilih semua` di aplikasi berlaku untuk butir yang termuat; klien memuat sampai `has_more=false` sebelum memilih semua ⚠.
- Galat: `422 validation_failed` bila parameter wajib kosong.

#### 5.2.3 `POST /v1/transfers` 🔁 — AFMS-205 (Simpan Mutasi)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `type` | enum | ✓ | `pen` \| `block` \| `animal` | ⚠ `Jenis mutasi wajib dipilih.` |
| `date` | date | ✓ | tidak di masa depan | ⚠ `Tanggal mutasi tidak boleh melewati hari ini.` |
| `source_pen_id` | UUID | bila `type` ≠ `animal` | ada di farm | ⚠ `Kandang asal wajib dipilih.` |
| `source_block_id` | UUID | bila `type=block` | blok dari kandang asal | ⚠ `Blok asal wajib dipilih.` |
| `livestock_ids` | UUID[] | ✓ | 1–200, unik; tiap ternak aktif dan berada di asal | ⚠ `Pilih minimal satu ternak.` · beda kandang (jenis `animal`): `Ternak yang dipilih harus berada di kandang asal yang sama.` |
| `dest_pen_id` | UUID | ✓ | `type=pen`: ≠ kandang asal; `type=block`: = kandang asal | ⚠ `Kandang tujuan wajib dipilih.` · ⚠ `Mutasi Kandang harus ke kandang lain.` · ⚠ `Mutasi Blok harus di kandang yang sama.` |
| `dest_block_id` | UUID | ✓ | blok dari kandang tujuan; ≠ blok asal semua ternak | ⚠ `Blok tujuan wajib dipilih.` · ⚠ `Blok tujuan sama dengan blok asal.` |
| `reason` | enum | ✓ | §3 | ⚠ `Alasan mutasi wajib dipilih.` |
| `quarantine_reason` | enum | bila `reason=quarantine` | `sick` \| `birth`; selain itu harus kosong | ⚠ `Alasan karantina wajib dipilih.` |
| `reason_note` | string | bila `reason=other` | 1–120 karakter | ⚠ `Keterangan alasan wajib diisi.` |
| `notes` | string | – | ≤ 500 karakter | |

`type=animal`: `source_pen_id`/`source_block_id` **tidak dikirim**; asal diturunkan server dari lokasi ternak.

Respons `201`: `Transfer` lengkap (bentuk detail). Toast `Mutasi MUTASI-2026-11-0010 disimpan: 3 ekor dipindahkan ke Kandang 2 / A1.` disusun aplikasi dari `number`, `livestock_count`, `dest_pen.name`, `dest_block.name`.

```json
{ "data": { "id": "0193…d2", "number": "MUTASI-2026-11-0010", "type": "block", "status": "recorded", "date": "2026-11-13",
  "source_pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "source_block": { "id": "…", "name": "A2", "code": "K2-A2" },
  "dest_pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "dest_block": { "id": "…", "name": "A1", "code": "K2-A1" },
  "livestock_count": 3, "reason": "separation", "quarantine_effect": "none", "quarantine_count": 0, "allowed_actions": [] } }
```

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `validation_failed` | tujuan blok karantina tetapi `reason` ≠ `quarantine` (`fields[].field = dest_block_id`, `code = not_allowed`) | `error.message`: `Mutasi tidak dapat diproses.` · `fields[].message`: `Blok K1 adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina.` |
| 422 | `validation_failed` | `reason=quarantine` tetapi tujuan bukan blok karantina (`field = reason`) | ⚠ `Alasan Karantina hanya untuk tujuan blok karantina.` |
| 422 | `out_of_range` | jumlah ternak > sisa kapasitas blok tujuan (`field = dest_block_id`, `code = too_large`) | ⚠ `Blok A1 (K2-A1) tidak cukup: sisa 6 ekor.` |
| 422 | `reference_not_found` | ternak/kandang/blok tidak ada di farm (`field = livestock_ids.N` dst.) | ⚠ `Ternak tidak ditemukan.` |
| 409 | `state_conflict` | ada ternak yang sudah pindah/keluar/mati sejak daftar dimuat | ⚠ `Sebagian ternak sudah berpindah atau tidak aktif. Muat ulang daftar ternak.` |

Aturan bisnis:
1. Mutasi dari aplikasi **langsung selesai**: status `recorded`, semua butir `moved`; lokasi ternak (`pen`, `block`) diperbarui dalam transaksi yang sama. Status `sent` hanya milik data lama/web.
2. **Masuk karantina** (`reason=quarantine`, tujuan blok karantina): membuka episode karantina tiap ternak di modul Kesehatan dengan alasan `quarantine_reason` dan blok asal tersimpan; `quarantine_effect=started`.
3. **Keluar karantina** (ternak dari blok karantina ke blok bukan karantina): menutup episode karantina yang aktif; `quarantine_effect=ended`, `quarantine_days` dihitung server. Pindah antar blok karantina tidak mengubah episode ⚠.
4. Satu mutasi hanya punya satu efek karantina; campuran ternak karantina dan bukan-karantina menuju blok biasa → efek `ended` dengan `quarantine_count` = jumlah yang benar-benar dikarantina.
5. Efek samping: riwayat lokasi ternak (tab Mutasi di Detail Ternak), `recent_events` dan `updated_at` blok asal/tujuan, populasi kandang/blok, audit. Tidak ada efek keuangan; tidak dicek terhadap tutup periode ⚠.
6. Penguncian: baris blok tujuan dikunci (`SELECT … FOR UPDATE`) saat cek kapasitas agar dua mutasi bersamaan tidak melampaui maks.

#### 5.2.4 `GET /v1/transfers/{id}` — AFMS-206

Respons: `Transfer` lengkap dengan `items[]`, `quarantine_items[]`, `created_by`, `created_at`.

```json
{ "data": { "id": "0193…d0", "number": "MUTASI-2026-11-0005", "type": "animal", "status": "recorded", "date": "2026-11-09",
  "source_pen": { "id": "…", "name": "Kandang 1", "code": "K1" }, "source_block": { "id": "…", "name": "K2", "code": "K1-K2" },
  "dest_pen": { "id": "…", "name": "Kandang 1", "code": "K1" }, "dest_block": { "id": "…", "name": "A2", "code": "K1-A2" },
  "livestock_count": 2, "reason": "other", "reason_note": "Sudah sehat, kembali ke kawanan", "notes": null,
  "pic": { "id": "…", "name": "Agus" }, "quarantine_effect": "ended", "quarantine_count": 2,
  "quarantine_items": [ { "livestock_id": "…", "eartag": "DMB-0131", "quarantine_days": 6 } ],
  "items": [ { "livestock_id": "…", "eartag": "DMB-0131", "current_block": { "id": "…", "name": "A2", "code": "K1-A2" },
      "weight_g": 28400, "health_status": "healthy", "result": "moved" } ],
  "created_by": { "id": "…", "name": "Agus" }, "created_at": "2026-11-09T07:40:00+07:00", "allowed_actions": [] } }
```

- `items[].current_block` = lokasi ternak **saat ini** (bukan saat mutasi), sesuai teks `Blok saat ini B2`.
- `status=sent`: butir ber-`result=in_transit`; aplikasi menampilkan banner `Mutasi lama, status Dikirim. Penerimaan dan penyelesaiannya dilakukan lewat web.`
- `allowed_actions`: `receive` hanya bila `status=sent` **dan** pengguna punya `transfer.receive`; selain itu `[]`. Aplikasi mobile **mengabaikan** `receive` (layar baca-saja); endpoint penerimaannya web-only ⚠.
- Galat: `404 not_found`.

### 5.3 Serah Terima Shift (`handover`)

#### 5.3.1 `GET /v1/handovers` — AFMS-207

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `period`, `from`, `to` | | – | bawaan `all` (layar menulis `… serah terima terbaru`) ⚠ |
| `pen_id` | UUID | – | |
| `shift_id` | UUID | – | cocok dengan `from_shift` |
| `has_difference` | boolean | – | `true` → hanya `difference ≠ 0` (chip `Hanya yang berselisih`) |
| `limit`, `cursor`, `sort` | | – | bawaan `-date`, `-handover_time` |

```json
{
  "data": [ { "id": "0193…e1", "number": "SERAH-TERIMA-2026-11-0024", "date": "2026-11-13", "handover_time": "14:00",
      "from_shift": { "id": "…", "name": "Pagi", "start_time": "06:00", "end_time": "14:00" },
      "to_shift": { "id": "…", "name": "Siang", "start_time": "14:00", "end_time": "22:00" },
      "pen": { "id": "…", "name": "Kandang 1", "code": "K1" }, "block": null,
      "system_count": 49, "physical_count": 48, "difference": -1,
      "feed_status": "low", "water_status": "sufficient",
      "giver": { "id": "…", "name": "Slamet" }, "receiver": { "id": "…", "name": "Agus" }, "allowed_actions": [] } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 23 },
  "summary": { "today_count": 2, "difference_count_this_month": 3 }
}
```

- `summary` tetap (hari ini / bulan berjalan), tidak ikut saringan ⚠. Kaki `Menampilkan 2 dari 3 serah terima berselisih bulan ini` = jumlah termuat dan `summary.difference_count_this_month`.
- Lingkup: semua serah terima farm (ABK tidak dibatasi ke miliknya) ⚠.

#### 5.3.2 `POST /v1/handovers` 🔁 — AFMS-208

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `date` | date | ✓ | tidak di masa depan | ⚠ `Tanggal wajib diisi.` |
| `handover_time` | string `HH:MM` | ✓ | 00:00–23:59 | ⚠ `Jam serah terima wajib diisi.` |
| `from_shift_id` | UUID | ✓ | shift aktif | ⚠ `Shift asal wajib dipilih.` |
| `to_shift_id` | UUID | ✓ | shift aktif, ≠ `from_shift_id` | ⚠ `Shift berikutnya wajib dipilih.` · ⚠ `Shift berikutnya harus berbeda dari shift asal.` |
| `receiver_id` | UUID | ✓ | pengguna aktif di farm, ≠ pengguna yang masuk | ⚠ `Petugas menerima wajib dipilih.` · ⚠ `Petugas menerima harus berbeda dari petugas menyerahkan.` |
| `pen_id` | UUID | ✓ | | `Kandang wajib dipilih.` |
| `block_id` | UUID | – | blok dari `pen_id`; kosong = Seluruh kandang | ⚠ `Blok tidak ada di kandang ini.` |
| `physical_count` | integer | ✓ | 0–99.999 | `Jumlah fisik wajib diisi.` |
| `sick_count`, `quarantine_count`, `dead_count` | integer | – | ≥ 0, bawaan 0 | ⚠ `Jumlah tidak boleh kurang dari 0.` |
| `feed_status` | enum | ✓ | bawaan aplikasi `sufficient` | ⚠ `Status pakan wajib dipilih.` |
| `water_status` | enum | ✓ | | ⚠ `Status air wajib dipilih.` |
| `issue`, `follow_up`, `notes` | string | – | ≤ 500 karakter | |

`giver` = pengguna dari token; **tidak dikirim** klien.

Respons `201`: `Handover` lengkap (bentuk detail), termasuk `system_count`, `difference`, `variance`.

```json
{ "data": { "id": "0193…e1", "number": "SERAH-TERIMA-2026-11-0024", "date": "2026-11-13", "handover_time": "14:00",
  "pen": { "id": "…", "name": "Kandang 1", "code": "K1" }, "block": null,
  "system_count": 49, "physical_count": 48, "difference": -1,
  "sick_count": 2, "quarantine_count": 6, "dead_count": 0, "feed_status": "low", "water_status": "sufficient",
  "giver": { "id": "…", "name": "Agus" }, "receiver": { "id": "…", "name": "Slamet" },
  "issue": "Satu ekor belum ketemu saat hitung ulang. Pakan konsentrat tinggal sedikit.",
  "follow_up": "Ambil pakan dari gudang sebelum pemberian sore.", "notes": null,
  "variance": { "id": "0193…f3", "number": "SELISIH-2026-11-0003" },
  "created_at": "2026-11-13T14:05:00+07:00", "allowed_actions": [] } }
```

Aturan bisnis:
1. **Hitung buta**: tidak ada endpoint yang dipakai form ini yang mengembalikan jumlah sistem. `system_count` baru ada di respons simpan. Lookup blok untuk form ini dipanggil **tanpa** `with_occupancy` (§5.7).
2. `system_count` = populasi aktif kandang (atau blok) pada saat transaksi simpan, dibekukan; `difference = physical_count − system_count`.
3. `difference ≠ 0` → membuat dokumen selisih (`SELISIH-YYYY-MM-NNNN`, modul Variance) dalam transaksi yang sama dan notifikasi **Variance Serah Terima Shift** untuk pemegang `variance.view`. Serah terima **tidak** mengubah populasi sistem.
4. `sick_count`/`quarantine_count`/`dead_count` hanya catatan pengamatan; tidak membuat catatan kesehatan/kematian.
5. Banner hasil (`… tersimpan. Hitung fisik sesuai dengan sistem.` / `… tersimpan dengan selisih −1 ekor terhadap sistem. Selisih dicatat untuk ditindaklanjuti.`) disusun aplikasi dari `number` dan `difference`.

Galat khusus: `422 reference_not_found` (kandang/blok/shift/petugas tidak ada). Tidak ada `409` khusus.

#### 5.3.3 `GET /v1/handovers/{id}` — AFMS-209

Respons: `Handover` lengkap (contoh sama dengan §5.3.2). Baca-saja; `allowed_actions: []`. Galat: `404 not_found`.

### 5.4 Stok & Persediaan (`stock`)

Aturan umum: `on_hand_qty` tidak pernah negatif; semua transaksi stok mengunci baris item. `avg_price` = rata-rata bergerak tertimbang, diperbarui hanya oleh pembelian (dan pembatalannya). Nilai keluar = `qty × avg_price` saat transaksi, dibulatkan ke rupiah terdekat ⚠.

#### 5.4.1 `GET /v1/stock-items` — AFMS-301

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `q` | string | – | nama item (mengandung, tanpa peka huruf) |
| `period`, `from`, `to` | | – | bawaan `today`; memengaruhi `in_qty`/`out_qty` dan `summary`, **bukan** `on_hand_qty` |
| `category_id` | UUID | – | |
| `below_minimum` | boolean | – | `true` → hanya `stock_status` `low`/`out` |
| `status` | enum | – | bawaan `active` |
| `limit`, `cursor`, `sort` | | – | bawaan urutan kategori lalu `name` ⚠ |

```json
{
  "data": [ { "id": "0193…11", "code": "PKN-001", "name": "Konsentrat",
      "category": { "id": "…", "name": "Pakan", "kind": "feed" }, "unit": "kg",
      "package_unit": "karung", "package_size_qty": "50",
      "on_hand_qty": "420", "min_qty": "100", "stock_status": "safe", "status": "active",
      "in_qty": "0", "out_qty": "33", "version": 7,
      "allowed_actions": ["edit", "adjust", "purchase"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 8 },
  "summary": { "feed_used_qty": "93", "feed_unit": "kg",
    "feed_used_by_item": [ { "item_id": "…", "name": "Rumput Odot", "qty": "54" }, { "item_id": "…", "name": "Konsentrat", "qty": "33" }, { "item_id": "…", "name": "Silase Jagung", "qty": "6" } ],
    "usage_value_amount": 250900, "stock_value_amount": 4412000, "below_minimum_count": 2 }
}
```

- `summary` ikut **periode saja** (tidak ikut `q`, `category_id`, `below_minimum`). `stock_value_amount` dan `below_minimum_count` adalah posisi saat ini.
- `feed_used_qty` hanya item ber-`category.kind=feed`; `feed_used_by_item` urut jumlah menurun (aplikasi meringkas menjadi `Rumput 54 · Konsentrat 33 · Silase 6` / `… · lainnya 101`).
- 💰 `summary.usage_value_amount` (pakan + pemakaian non-pakan), `summary.stock_value_amount`, dan field uang butir (`avg_price`, `last_price`, `stock_value_amount`) hanya untuk izin uang modul ini; contoh di atas untuk Farm Manager dengan field uang butir dihilangkan demi ringkas.
- `allowed_actions` butir: `edit` (`master.manage`), `adjust` (`feed.manage`), `record_usage` (`feed.manage` dan `category.kind ≠ feed`), `purchase` (`master.manage` dan item aktif). FAB `Pembelian`, menu `Daftar Pembelian` dan `Item Baru` ditentukan aplikasi dari izin `master.manage`/`master.view`.

#### 5.4.2 `POST /v1/stock-items` 🔁 — AFMS-305 (Item Baru)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `name` | string | ✓ | 1–80 karakter; unik per farm (tanpa peka huruf) | `Nama item wajib diisi.` · duplikat: ⚠ `Nama item sudah dipakai.` |
| `category_id` | UUID | ✓ | kategori aktif | ⚠ `Kategori wajib dipilih.` |
| `unit` | string | ✓ | 1–10 karakter, huruf kecil; bawaan aplikasi `kg` | ⚠ `Satuan wajib diisi.` |
| `package_unit` | string | – | 1–10 karakter; ≠ `unit` | ⚠ `Kemasan tidak boleh sama dengan satuan.` |
| `package_size_qty` | string desimal | bila `package_unit` diisi | > 0, maks. 3 desimal | `Isi per kemasan wajib diisi bila satuan kemasan diisi.` |
| `default_supplier_id` | UUID | – | | ⚠ `Supplier tidak ditemukan.` |
| `min_qty` | string desimal | – | ≥ 0, bawaan `"0"` | ⚠ `Stok minimum tidak boleh kurang dari 0.` |
| `last_price` 💰 | integer | – | ≥ 0; hanya saat membuat | ⚠ `Harga terakhir tidak boleh kurang dari 0.` |
| `status` | enum | ✓ | `active` \| `inactive` | ⚠ `Status wajib dipilih.` |

Respons `201`: `StockItem` (dengan `code` buatan server, `on_hand_qty: "0"`, `stock_status: "out"`).

Aturan: mendaftarkan item **tidak menambah stok** dan tidak membuat pergerakan. `last_price` awal hanya menjadi bawaan harga di form Pembelian; `avg_price` mulai 0 sampai pembelian pertama. Kode internal `PKN-NNN` berurutan per farm ⚠. Kategori baru: web-only.

Galat khusus: `409 duplicate` (`field = name`), `422 reference_not_found` (kategori/supplier).

#### 5.4.3 `GET /v1/stock-items/{id}` — AFMS-302 (kepala), prefill AFMS-305/306/307

```json
{ "data": { "id": "0193…11", "code": "PKN-001", "name": "Konsentrat",
  "category": { "id": "…", "name": "Pakan", "kind": "feed" }, "unit": "kg",
  "package_unit": "karung", "package_size_qty": "50",
  "on_hand_qty": "420", "min_qty": "100", "stock_status": "safe", "status": "active",
  "default_supplier": { "id": "…", "name": "CV Pakan Sejahtera" },
  "avg_price": 6000, "last_price": 6000, "stock_value_amount": 2520000,
  "version": 7, "allowed_actions": ["edit", "adjust", "purchase"] } }
```

ABK menerima objek yang sama **tanpa** `avg_price`, `last_price`, `stock_value_amount`. Bilah aksi: `Penyesuaian` bila `adjust`; `Catat Pemakaian` bila `record_usage`. Galat: `404 not_found`.

#### 5.4.4 `PATCH /v1/stock-items/{id}` — AFMS-305 (Ubah Item)

Body: field §5.4.2 yang berubah + `version` (wajib). Aturan tambahan:

| Hal | Aturan | Pesan galat |
|---|---|---|
| `last_price` | **tidak diterima** (terkunci; `Harga terakhir mengikuti pembelian terbaru.`) → `400 bad_request` | – |
| `unit` | tidak boleh diubah bila item sudah punya pergerakan stok ⚠ (`code = not_allowed`) | ⚠ `Satuan tidak dapat diubah karena item sudah punya transaksi.` |
| `package_unit` dikosongkan | `package_size_qty` ikut dikosongkan server | – |
| `status=inactive` | item hilang dari pemilih & form pemberian pakan; stok dan riwayat tetap | – |

Respons `200`: `StockItem`. Galat khusus: `409 stale_version`, `409 duplicate`, `404 not_found`.

#### 5.4.5 `GET /v1/stock-items/{id}/daily` — AFMS-302 tab Per Hari

Query: `period` (bawaan `this_week`), `from`, `to`, `limit` (bawaan 31), `cursor`. Urut tanggal **menurun** (baris teratas = hari terbaru).

```json
{
  "data": [ { "date": "2026-11-13", "opening_qty": "453", "in_qty": "0", "out_qty": "33", "closing_qty": "420" },
            { "date": "2026-11-12", "opening_qty": "485", "in_qty": "0", "out_qty": "32", "closing_qty": "453" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 5 },
  "summary": { "unit": "kg", "in_qty": "500", "out_qty": "97" }
}
```

- Satu baris per tanggal kalender dalam rentang sampai hari ini, termasuk hari tanpa transaksi ⚠.
- `in_qty` = pembelian + penyesuaian positif; `out_qty` = pemakaian/pemberian pakan + penyesuaian negatif ⚠ (tabel layar hanya punya kolom Masuk dan Terpakai).
- Tidak ada field uang.

#### 5.4.6 `GET /v1/stock-items/{id}/movements` — AFMS-302 tab Transaksi

Query: `period` (bawaan `this_week`), `from`, `to`, `type` (enum, koma), `limit`, `cursor`, `sort` (bawaan `-date`, `-created_at`). Transaksi yang sudah dihapus tidak ditampilkan.

```json
{
  "data": [
    { "id": "0193…m1", "type": "usage", "source_type": "feeding", "source_id": "0193…p4", "source_number": "PAKAN-2026-11-0034",
      "date": "2026-11-13", "qty": "-12", "unit": "kg", "pen": { "id": "…", "name": "Kandang 2", "code": "K2" },
      "time_slot": "morning", "actor_name": "Agus", "value_amount": 72000, "allowed_actions": ["delete"] },
    { "id": "0193…m2", "type": "purchase", "source_type": "purchase", "source_id": "0193…q1", "source_number": null,
      "date": "2026-11-11", "qty": "500", "unit": "kg", "package_qty": "10", "package_unit": "karung",
      "supplier_name": "CV Pakan Sejahtera", "invoice_no": "0457", "actor_name": "Dian Prasetyo",
      "value_amount": 3000000, "allowed_actions": ["delete"] },
    { "id": "0193…m3", "type": "adjustment", "source_type": "adjustment", "source_id": "0193…r1", "source_number": null,
      "date": "2026-11-08", "qty": "-2.5", "unit": "kg", "before_qty": "87.5", "after_qty": "85",
      "note": "karung sobek", "actor_name": "Dian Prasetyo", "value_amount": 15000, "allowed_actions": ["delete"] }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 }
}
```

- 💰 `value_amount` dihilangkan tanpa izin uang. Untuk pemegang `master.view`-saja pun `supplier_name`/`invoice_no` dikirim; untuk ABK baris `purchase` tetap tampil **tanpa** `value_amount`, `supplier_name`, `invoice_no` ⚠ (ABK tidak punya akses ke data pembelian).
- `allowed_actions.delete`: baris `purchase` butuh `master.manage`; baris lain butuh `feed.manage` ⚠.
- Tanpa `summary`.

#### 5.4.7 `POST /v1/stock-items/{id}/adjustments` 🔁 — AFMS-306

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `date` | date | ✓ | tidak di masa depan; bawaan aplikasi hari ini | ⚠ `Tanggal tidak boleh melewati hari ini.` |
| `system_qty` | string desimal | ✓ | harus sama dengan `on_hand_qty` server saat simpan (penjaga konkurensi) ⚠ | – (lihat `409`) |
| `physical_qty` | string desimal | ✓ | ≥ 0, maks. 3 desimal | `Stok fisik wajib diisi.` |
| `reason` | string | ✓ | 1–200 karakter (setelah trim) | `Alasan penyesuaian wajib diisi.` |

Respons `201`:
```json
{ "data": { "id": "0193…r2", "item": { "id": "0193…11", "name": "Konsentrat", "unit": "kg" }, "date": "2026-11-13",
  "before_qty": "420", "after_qty": "417.5", "difference_qty": "-2.5", "reason": "Hasil hitung fisik gudang",
  "actor": { "id": "…", "name": "Dian Prasetyo" }, "value_amount": 15000,
  "item_state": { "on_hand_qty": "417.5", "stock_status": "safe", "version": 8 } } }
```

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `validation_failed` | `physical_qty` = stok sistem (`field = physical_qty`, `code = invalid`) | `Stok fisik Konsentrat sama dengan stok sistem (420 kg); tidak ada yang dikoreksi.` (juga sebagai `error.message`) |
| 409 | `stale_version` | `system_qty` ≠ `on_hand_qty` saat ini | ⚠ `Stok sistem sudah berubah. Muat ulang lalu hitung kembali selisihnya.` |
| 422 | `period_closed` | `date` di periode tertutup ⚠ | pesan baku konvensi |

Aturan: menyimpan stok sebelum, sesudah, selisih, alasan, petugas (pengguna token), tanggal; membuat pergerakan `adjustment`; **tidak** memposting Pengeluaran dan tidak mengubah `avg_price`. 💰 `value_amount` = `|selisih| × avg_price` (informasi).

#### 5.4.8 `POST /v1/stock-items/{id}/usages` 🔁 — AFMS-307 (item non-pakan)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `qty` | string desimal | ✓ | > 0, maks. 3 desimal, satuan dasar item | `Jumlah dipakai wajib diisi.` |
| `date` | date | ✓ | tidak di masa depan | ⚠ `Tanggal wajib diisi.` |
| `pen_id` | UUID | ✓ | kandang aktif | `Pilih kandang untuk alokasi pemakaian.` |
| `officer_id` | UUID | ✓ | pengguna aktif di farm; bawaan aplikasi pengguna yang masuk | ⚠ `Petugas wajib dipilih.` |
| `notes` | string | – | ≤ 200 karakter | |

Respons `201`:
```json
{ "data": { "id": "0193…u1", "item": { "id": "0193…17", "name": "Vitamin B-Kompleks", "unit": "ml" }, "date": "2026-11-13",
  "qty": "2", "unit": "ml", "pen": { "id": "…", "name": "Kandang 1", "code": "K1" },
  "officer": { "id": "…", "name": "Agus" }, "notes": null, "value_amount": 700,
  "item_state": { "on_hand_qty": "178", "stock_status": "safe", "version": 12 } } }
```

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `insufficient_stock` | `qty` > `on_hand_qty` (`field = qty`) | `Stok Vitamin B-Kompleks tidak cukup: tersedia 180 ml.` |
| 422 | `validation_failed` | item ber-`category.kind = feed` (`code = not_allowed`) | ⚠ `Pemakaian pakan dicatat lewat Pemberian Pakan.` |
| 409 | `state_conflict` | item nonaktif | ⚠ `Item sudah nonaktif.` |
| 422 | `period_closed` | `date` di periode tertutup ⚠ | pesan baku konvensi |

Aturan: mengurangi stok, membuat pergerakan `usage` (`source_type=usage`); nilai = `qty × avg_price` dialokasikan ke kandang (bukan Pengeluaran baru — biaya sudah diakui saat pembelian). 💰 `value_amount` dihilangkan untuk ABK.

#### 5.4.9 `POST /v1/stock-items/{id}/delete-movement` 🔁 — AFMS-302 (Hapus transaksi)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `movement_id` | UUID | ✓ | pergerakan milik item `{id}`, belum dihapus | ⚠ `Transaksi tidak ditemukan.` |
| `reason` | string | ✓ | 1–200 karakter | `Alasan wajib diisi.` |

Respons `200`: `{ "data": { "item_state": { "on_hand_qty": "432", "stock_status": "safe", "version": 9 } } }`.

Aturan per `source_type`:

| `source_type` | Efek | Izin tambahan |
|---|---|---|
| `usage` | stok dikembalikan; pemakaian ditandai dihapus | – |
| `adjustment` | selisih dibalik (stok kembali ke nilai sebelum koreksi ± transaksi sesudahnya) | – |
| `feeding` | setara `POST /v1/feedings/{id}/remove-item` untuk baris itu (§5.6.5) | – |
| `purchase` | setara `POST /v1/stock-purchases/{id}/delete` (§5.5.4): stok dikurangi, Pengeluaran sistem dibatalkan | `master.manage`; tanpa itu `403 forbidden` |

Semua penghapusan bersifat *soft delete* dengan alasan, penghapus, dan waktu tercatat di audit.

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `insufficient_stock` | pembalikan membuat stok minus (mis. hapus pembelian yang sebagian sudah dipakai) | ⚠ `Transaksi tidak dapat dihapus: stok Konsentrat akan menjadi minus.` |
| 409 | `state_conflict` | transaksi sudah dihapus | ⚠ `Transaksi sudah dihapus.` |
| 422 | `period_closed` | tanggal transaksi di periode tertutup | pesan baku konvensi |

### 5.5 Pembelian persediaan (`purchase`)

#### 5.5.1 `GET /v1/stock-purchases` — AFMS-304

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `period`, `from`, `to` | | – | bawaan `this_month`; berdasarkan `delivery_date` |
| `status` | enum | – | `unpaid` \| `paid` |
| `item_id`, `supplier_id`, `pen_id` | UUID | – | sheet Filter |
| `limit`, `cursor`, `sort` | | – | bawaan `-delivery_date`, `-created_at` |

```json
{
  "data": [ { "id": "0193…q1", "delivery_date": "2026-11-11", "invoice_no": "0457",
      "supplier": { "id": "…", "name": "CV Pakan Sejahtera" }, "pen": null,
      "payment_status": "unpaid", "paid_date": null, "pic": { "id": "…", "name": "Dian Prasetyo" },
      "items": [ { "id": "…", "item": { "id": "0193…11", "name": "Konsentrat", "unit": "kg" }, "qty": "500", "unit": "kg",
          "package_qty": "10", "package_unit": "karung", "unit_price": 6000, "line_amount": 3000000 } ],
      "total_amount": 3000000, "cost": { "id": "…", "number": "BIAYA-2026-11-0021", "amount": 3000000 },
      "allowed_actions": ["mark_paid", "delete"] } ],
  "page": { "next_cursor": null, "has_more": false, "total": 5 },
  "summary": { "total_amount": 3940000, "purchase_count": 5, "active_supplier_count": 4,
    "unpaid_amount": 3320000, "paid_amount": 620000 }
}
```

- `summary` ikut periode dan saringan `item_id`/`supplier_id`/`pen_id`; **tidak ikut** `status` (agar kartu Belum/Sudah dibayar tetap utuh saat chip status diganti).
- Pembelian yang dihapus tidak tampil. Semua field uang di sini selalu dikirim karena izin endpoint (`master.view`) sudah termasuk izin uang modul.
- `allowed_actions`: `mark_paid` bila `unpaid` dan `master.manage`; `delete` bila `master.manage`.

#### 5.5.2 `POST /v1/stock-purchases` 🔁 — AFMS-303

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `delivery_date` | date | ✓ | tidak di masa depan ⚠ | ⚠ `Tanggal kirim wajib diisi.` |
| `invoice_no` | string | – | ≤ 40 karakter | |
| `supplier_id` | UUID | – | kosong → server memakai supplier bawaan item baris pertama (boleh tetap kosong) | ⚠ `Supplier tidak ditemukan.` |
| `pen_id` | UUID | – | kosong = `Gudang / umum` | ⚠ `Kandang tidak ditemukan.` |
| `payment_status` | enum | ✓ | `unpaid` \| `paid` | ⚠ `Status bayar wajib dipilih.` |
| `paid_date` | date | bila `paid` | ≥ `delivery_date` tidak disyaratkan; tidak di masa depan; harus kosong bila `unpaid` | ⚠ `Tanggal bayar wajib diisi.` |
| `pic_id` | UUID | ✓ | pengguna aktif di farm | ⚠ `PIC wajib dipilih.` |
| `notes` | string | – | ≤ 200 karakter | |
| `items` | array | ✓ | 1–20 baris; `item_id` unik antar baris | ⚠ `Isi minimal satu item pembelian.` |
| `items[].item_id` | UUID | ✓ | item aktif | `Item wajib dipilih.` |
| `items[].qty` | string desimal | ✓ | > 0, maks. 3 desimal | `Jumlah wajib diisi.` |
| `items[].input_unit` | enum | – | `base` (bawaan) \| `package`; `package` hanya bila item punya kemasan | ⚠ `Item ini tidak punya satuan kemasan.` |
| `items[].unit_price` 💰 | integer | ✓ | > 0; **selalu per satuan dasar** | `Harga satuan wajib diisi.` |

Klien **tidak** mengirim total. Server: `base_qty = qty × package_size_qty` (bila `package`), `line_amount = round(base_qty × unit_price)`, `total_amount = Σ line_amount`.

Respons `201`: `StockPurchase` (bentuk butir §5.5.1). Toast `Pembelian Konsentrat 500 kg dicatat. Pengeluaran BIAYA-2026-11-0021 (Rp 3.000.000) diposting otomatis.` disusun aplikasi dari `items[0]`, `cost.number`, `cost.amount`.

Aturan bisnis & efek samping (satu transaksi):
1. Stok tiap item bertambah `base_qty`; pergerakan `purchase` dibuat per baris.
2. `avg_price` item dihitung ulang (rata-rata tertimbang stok lama + pembelian); `last_price = unit_price`.
3. **Pengeluaran diposting otomatis** ke modul Biaya: satu dokumen `BIAYA-…` per pembelian, sumber *Sistem*, kelompok menurut kategori item — `feed` (Pakan) untuk `kind=feed`, `medical` (Obat & Vaksin) untuk `medicine`/`vitamin`, `operational` untuk lainnya ⚠; nominal = `total_amount`; kandang = `pen_id` (kosong = umum). Bila baris berbeda kelompok, dibuat satu dokumen per kelompok dan `cost` berisi dokumen pertama ⚠.
4. Status bayar pembelian diteruskan ke status bayar Pengeluaran bila modul Biaya memilikinya ⚠.
5. Aplikasi mobile mengirim **tepat satu baris** (form satu item); array disediakan untuk web ⚠.

Galat khusus: `422 period_closed` (`delivery_date` di periode tertutup; `field = delivery_date`), `422 reference_not_found` (item/supplier/kandang/PIC), `409 state_conflict` (item nonaktif: ⚠ `Item sudah nonaktif.`).

#### 5.5.3 `POST /v1/stock-purchases/{id}/mark-paid` 🔁 — dialog `Tandai sudah dibayar?`

Body: `{}` atau `{ "paid_date": "2026-11-13" }` (opsional; bawaan hari ini — `Tanggal bayar dicatat hari ini.`; tidak di masa depan → ⚠ `Tanggal bayar tidak boleh melewati hari ini.`).

Respons `200`: `StockPurchase` dengan `payment_status: "paid"`, `paid_date`, `allowed_actions: ["delete"]`. Toast `Pembelian Konsentrat ditandai sudah dibayar.` disusun aplikasi.

Transisi: `unpaid → paid` (satu arah di mobile; membatalkan tanda bayar = web-only ⚠). Efek samping: status bayar Pengeluaran terkait ikut diperbarui (lihat §5.5.2 butir 4). Tidak mengubah stok.

Galat khusus: `409 state_conflict` (sudah `paid`: ⚠ `Pembelian ini sudah ditandai dibayar.`), `404 not_found`.

#### 5.5.4 `POST /v1/stock-purchases/{id}/delete` 🔁 — hapus pembelian

Body: `reason` (string, wajib, 1–200 karakter → `Alasan wajib diisi.`). Respons `204`.

Aturan: *soft delete*; stok tiap item dikurangi `base_qty`; `avg_price` dihitung ulang tanpa pembelian ini; `last_price` kembali ke pembelian terbaru yang tersisa; dokumen Pengeluaran sistem terkait dibatalkan (void oleh sistem dengan alasan yang sama). Pembelian `paid` boleh dihapus ⚠.

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `insufficient_stock` | sisa stok < jumlah pembelian (sudah terpakai) | ⚠ `Pembelian tidak dapat dihapus: stok Konsentrat akan menjadi minus.` |
| 422 | `period_closed` | `delivery_date` di periode tertutup | pesan baku konvensi |
| 409 | `state_conflict` | sudah dihapus | ⚠ `Pembelian sudah dihapus.` |

### 5.6 Pemberian Pakan (`feeding`)

#### 5.6.1 `GET /v1/feedings` — AFMS-308

| Query | Tipe | Wajib | Validasi |
|---|---|---|---|
| `period`, `from`, `to` | | – | bawaan `today` |
| `pen_id` | UUID | – | |
| `time_slot` | enum | – | boleh dipisah koma |
| `item_id` | UUID | – | catatan yang memuat jenis pakan itu |
| `limit`, `cursor`, `sort` | | – | bawaan `-date`, lalu `time_slot`, `pen.code` ⚠ |

```json
{
  "data": [ { "id": "0193…p5", "number": "PAKAN-2026-11-0035", "date": "2026-11-13", "time_slot": "morning",
      "pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "block": null,
      "officer": { "id": "…", "name": "Agus" }, "purpose": "Pakan harian", "notes": null,
      "items": [ { "id": "…", "item": { "id": "…", "name": "Konsentrat", "unit": "kg" }, "qty": "12", "unit": "kg" },
                 { "id": "…", "item": { "id": "…", "name": "Rumput Odot", "unit": "kg" }, "qty": "20", "unit": "kg" } ],
      "item_count": 2, "total_qty": "32", "unit": "kg" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 },
  "summary": { "total_qty": "93", "unit": "kg",
    "by_item": [ { "item_id": "…", "name": "Rumput Odot", "qty": "54" }, { "item_id": "…", "name": "Konsentrat", "qty": "33" }, { "item_id": "…", "name": "Silase Jagung", "qty": "6" } ],
    "total_value_amount": 250200 }
}
```

- `summary` ikut periode **dan** saringan `pen_id`/`time_slot`/`item_id` ⚠; `by_item` urut jumlah menurun.
- 💰 `summary.total_value_amount` hanya untuk izin uang; butir daftar tidak memuat field uang untuk siapa pun.
- Pengelompokan per tanggal dilakukan aplikasi. Catatan yang seluruh barisnya dihapus tidak tampil.
- Lingkup: seluruh farm (ABK melihat catatan petugas lain) ⚠.

#### 5.6.2 `GET /v1/feedings/form` — AFMS-309 (data awal form)

Query: tidak ada. Mengembalikan nilai bawaan dan daftar **semua item kategori Pakan yang aktif** beserta stok terkini.

```json
{ "data": {
  "default_time_slot": "evening", "default_date": "2026-11-13",
  "officer": { "id": "…", "name": "Agus" },
  "default_pen": { "id": "…", "name": "Kandang 2", "code": "K2" },
  "default_purpose": "Pakan harian",
  "items": [ { "item_id": "0193…11", "name": "Konsentrat", "unit": "kg", "on_hand_qty": "420", "package_unit": "karung", "package_size_qty": "50" },
             { "item_id": "0193…14", "name": "Ampas Tahu", "unit": "kg", "on_hand_qty": "35", "package_unit": null, "package_size_qty": null } ] } }
```

- `default_time_slot` dari jam server (`Asia/Jakarta`): 04.00–10.59 `morning`, 11.00–14.59 `midday`, 15.00–18.59 `evening`, lainnya `night` ⚠.
- `default_pen` = kandang penempatan pengguna (modul Tim Kandang); `null` bila tidak punya penempatan.
- Tanpa field uang.

#### 5.6.3 `POST /v1/feedings` 🔁 — AFMS-309

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `time_slot` | enum | ✓ | §3 | ⚠ `Waktu pemberian wajib dipilih.` |
| `date` | date | ✓ | tidak di masa depan | ⚠ `Tanggal tidak boleh melewati hari ini.` |
| `pen_id` | UUID | ✓ | kandang aktif | `Kandang wajib dipilih.` (kalimat sama dengan AFMS-208) |
| `block_id` | UUID | – | blok dari `pen_id`; kosong = tanpa blok | ⚠ `Blok tidak ada di kandang ini.` |
| `purpose` | string | ✓ | 1–80 karakter; bawaan aplikasi `Pakan harian` | ⚠ `Tujuan wajib diisi.` |
| `notes` | string | – | ≤ 200 karakter | |
| `items` | array | ✓ | ≥ 1 baris; `item_id` unik; aplikasi hanya mengirim baris yang diisi (> 0) | `Isi jumlah minimal satu jenis pakan.` |
| `items[].item_id` | UUID | ✓ | item aktif ber-`category.kind = feed` | ⚠ `Item ini bukan pakan.` |
| `items[].qty` | string desimal | ✓ | > 0, maks. 3 desimal | ⚠ `Jumlah harus lebih dari 0.` |
| `items[].input_unit` | enum | – | `base` (bawaan) \| `package` (hanya item berkemasan) | ⚠ `Item ini tidak punya satuan kemasan.` |

`officer` = pengguna dari token (terkunci di layar); tidak dikirim.

Respons `201`: `Feeding` lengkap (bentuk detail §5.6.4). Banner `Pemberian pakan PAKAN-2026-11-0037 dicatat: 3 jenis pakan, nilai Rp 96.250.` disusun aplikasi dari `number`, `item_count`, `total_value_amount` (tanpa `, nilai …` bila field uang tidak dikirim).

Galat khusus:

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 422 | `insufficient_stock` | ada baris dengan `base_qty` > `on_hand_qty`; **seluruh** permintaan ditolak; satu `fields[]` per baris bermasalah (`field = items.N.qty`) | `error.message`: `Ada jumlah yang melebihi stok.` · `fields[].message`: `Stok Ampas Tahu tidak cukup: tersedia 35 kg.` |
| 422 | `validation_failed` | `items` kosong (`field = items`, `code = required`) | `Isi jumlah minimal satu jenis pakan.` |
| 422 | `period_closed` | `date` di periode tertutup ⚠ | pesan baku konvensi |
| 409 | `state_conflict` | item nonaktif | ⚠ `Item sudah nonaktif.` |

Aturan bisnis & efek samping (satu transaksi, baris item dikunci urut `item_id`):
1. Stok tiap item berkurang `base_qty`; pergerakan `usage` (`source_type=feeding`, `source_number` = nomor pakan) dibuat per baris.
2. `value_amount` baris = `base_qty × avg_price` saat simpan (dibekukan); `total_value_amount` = jumlahnya.
3. **Biaya pakan**: nilai pemakaian dicatat otomatis sebagai **alokasi biaya pakan ke kandang** (dipakai Profitabilitas per kandang), **bukan** dokumen Pengeluaran kas baru — sesuai teks layar `tidak dicatat sebagai biaya baru karena biaya sudah diakui saat pembelian`. Lihat §6 A6 ⚠ (bertentangan dengan `NAVIGATION.md` alur E).
4. Boleh lebih dari satu catatan untuk (tanggal, waktu, kandang) yang sama ⚠.

#### 5.6.4 `GET /v1/feedings/{id}` — AFMS-310

```json
{ "data": { "id": "0193…p7", "number": "PAKAN-2026-11-0037", "date": "2026-11-13", "time_slot": "evening",
  "pen": { "id": "…", "name": "Kandang 2", "code": "K2" }, "block": null,
  "officer": { "id": "…", "name": "Agus" }, "purpose": "Pakan harian", "notes": null,
  "items": [
    { "id": "0193…i1", "item": { "id": "…", "name": "Konsentrat", "unit": "kg" }, "qty": "12", "unit": "kg",
      "avg_price": 6000, "value_amount": 72000, "allowed_actions": ["delete"] },
    { "id": "0193…i3", "item": { "id": "…", "name": "Silase Jagung", "unit": "kg" }, "qty": "5.5", "unit": "kg",
      "avg_price": 1500, "value_amount": 8250, "allowed_actions": ["delete"] } ],
  "item_count": 3, "total_qty": "37.5", "unit": "kg", "total_value_amount": 96250,
  "is_deleted": false, "created_at": "2026-11-13T16:20:00+07:00",
  "allowed_actions": ["remove_item", "create_again"] } }
```

- ABK: tanpa `avg_price`, `value_amount`, `total_value_amount`.
- `allowed_actions`: `remove_item` / `items[].allowed_actions.delete` bila `feed.manage` dan periode terbuka; `create_again` bila `feed.manage`.
- Galat: `404 not_found`.

#### 5.6.5 `POST /v1/feedings/{id}/remove-item` 🔁 — Sheet `Hapus catatan`

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `feeding_item_id` | UUID | ✓ | baris milik catatan `{id}`, belum dihapus | ⚠ `Baris pakan tidak ditemukan.` |
| `reason` | string | ✓ | 1–200 karakter (setelah trim) | `Alasan wajib diisi.` |

Respons `200`: `Feeding` terbaru (baris yang dihapus tidak lagi ada di `items`; total dihitung ulang).

Aturan:
1. **Stok dikembalikan** sebesar jumlah baris; pergerakan `usage` asal ditandai dihapus (hilang dari Kartu Stok); alokasi biaya pakan baris itu dibalik.
2. Alasan, penghapus, dan waktu disimpan (audit).
3. Bila baris terakhir dihapus, catatan menjadi `is_deleted=true`, `items=[]`, hilang dari daftar; nomor tidak dipakai ulang ⚠.

Galat khusus: `409 state_conflict` (baris sudah dihapus: ⚠ `Catatan ini sudah dihapus.`), `422 period_closed` (tanggal catatan di periode tertutup), `404 not_found`.

### 5.7 Lookup (`lookup`)

Bentuk respons mengikuti konvensi §10: `{ "data": [ { "id", "label", "sublabel", "disabled" } ], "page": {…} }`. Parameter umum: `q`, `limit`, `cursor`. Field tambahan di luar empat field baku ditaruh di objek `meta` ⚠.

| Nama | Parameter tambahan | `label` · `sublabel` | `meta` | Catatan |
|---|---|---|---|---|
| `pens` | – | `Kandang 2` · `K2 · 3 blok` | `{ code }` | hanya kandang aktif. Opsi `Gudang / umum` (Pembelian) = nilai kosong, disediakan aplikasi |
| `blocks` | `pen_id` (wajib), `with_occupancy` (boolean, bawaan `false`), `exclude_block_id` | `A1` · `K2-A1` (dengan `with_occupancy=true`: `K2-A1 · 24/30`) | `{ code, is_quarantine }` + bila `with_occupancy`: `{ population, capacity, remaining }` | `with_occupancy=true` untuk Buat Mutasi (`A2 (K2-A2) · 22/30`, `sisa 6 ekor`, `K1 adalah blok karantina`). **Form Serah Terima wajib tanpa `with_occupancy`** (hitung buta). `disabled=true` bila `with_occupancy` dan `remaining=0` |
| `stock-items` | `category_id`, `kind` (enum kategori), `is_feed` (boolean), `status` (bawaan `active`) | `Konsentrat (kg)` · `Pakan · PKN-001` | `{ unit, package_unit, package_size_qty, on_hand_qty, default_supplier_id }` + 💰 `last_price` | `last_price` (isi otomatis Harga satuan di Pembelian) hanya untuk izin uang modul |
| `stock-categories` | – | `Pakan` · `null` | `{ kind }` | urutan tampil chip dari server; chip `Semua` disediakan aplikasi |
| `suppliers` | – | `CV Pakan Sejahtera` · `null` | – | hanya supplier aktif; opsi `Tanpa supplier` = nilai kosong |
| `shifts` | – | `Pagi` · `06.00–14.00` | `{ start_time, end_time }` | master shift dikelola di web |

Contoh `GET /v1/lookups/blocks?pen_id=…&with_occupancy=true`:
```json
{ "data": [ { "id": "0193…b9", "label": "K1", "sublabel": "K1-K1 · 4/5", "disabled": false,
    "meta": { "code": "K1-K1", "is_quarantine": true, "population": 4, "capacity": 5, "remaining": 1 } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 4 } }
```

Galat khusus: `422 validation_failed` bila `pen_id` kosong pada `blocks`.

## 6. Asumsi & pertanyaan

Semua butir di bawah ⚠ = tidak dinyatakan spesifikasi layar; diputuskan di sini dan perlu konfirmasi.

**A. Izin & uang**

| # | Hal | Keputusan di dokumen ini | Pertanyaan |
|---|---|---|---|
| A1 | ABK punya `feed.*`, tetapi `rinci/06` melarang ABK memakai Pembelian, Daftar Pembelian, Item Baru. `RBAC.md` tidak punya izin pembeda | Tulis = `master.manage`, baca pembelian = `master.view` | Perlu izin baru (mis. `feed.purchase`, `feed.item.manage`) atau ubah izin ABK menjadi `feed.view` + `feed.manage` dengan izin terpisah untuk pembelian? Finance mencatat pembelian lewat web tetapi tidak punya `master.manage` |
| A2 | Farm Manager melihat rupiah stok tetapi tidak punya `finance.view` | Izin uang modul ini = `finance.view` **atau** `master.view` | Setujui, atau buat izin khusus (mis. `feed.cost.view`)? Modul lain (Kematian) punya masalah yang sama |
| A3 | `RBAC.md` §4 dan `rinci/02` memberi ABK aksi cepat **Pembelian**, sedangkan `rinci/06` menyatakan ABK tidak mendapat tombol Pembelian | Ikut `rinci/06`: ABK → `403` | Mana yang benar? |
| A4 | `transfer.receive` ada di izin ABK; spesifikasi: penerimaan lewat web | Tidak ada endpoint terima di desain ini; mutasi mobile langsung `recorded`; `allowed_actions` boleh memuat `receive` untuk `sent` tetapi diabaikan mobile | Apakah alur Dikirim → Diterima masih dipakai untuk mutasi baru (antar farm/kandang jauh) atau hanya data lama? |
| A5 | Hak hapus | Hapus baris pakan / pemakaian / penyesuaian = `feed.manage` (termasuk ABK, tanpa batas waktu & tanpa syarat pencatat sendiri); hapus pembelian = `master.manage` | Perlu dibatasi (hanya Farm Manager, atau ABK hanya catatan sendiri di hari yang sama)? Artboard hapus hanya digambar untuk Farm Manager |

**B. Aturan domain**

| # | Hal | Keputusan |
|---|---|---|
| A6 | Biaya pakan. `NAVIGATION.md` alur E: “Biaya pakan diposting otomatis ke Biaya (601) sebagai Sistem”; `rinci/06`: pemakaian “tidak dicatat sebagai biaya baru karena biaya sudah diakui saat pembelian” | Pengeluaran `BIAYA-…` (sumber Sistem) dibuat **saat pembelian**. Pemberian pakan/pemakaian hanya membuat alokasi nilai ke kandang untuk Profitabilitas, tanpa dokumen Biaya baru. **Perlu keputusan akuntansi.** |
| A7 | Kelompok biaya pembelian | `feed` untuk Pakan, `medical` untuk Obat/Vitamin, `operational` untuk lainnya; satu dokumen Biaya per kelompok |
| A8 | Jenis mutasi | Tiga jenis sesuai layar (`pen`, `block`, `animal`), bukan dua. `block` harus dalam satu kandang; `pen` harus beda kandang; blok tujuan wajib |
| A9 | Mutasi Hewan dari beberapa blok dalam satu kandang | Diizinkan; `source_block=null` di kepala, asal per ternak ada di riwayat lokasi |
| A10 | Karantina | Alasan Karantina hanya sah bila tujuan blok karantina; pindah antar blok karantina tidak menutup episode; kapasitas melebihi → `422 out_of_range` |
| A11 | Mutasi & tutup periode | Mutasi dan serah terima tidak dicek terhadap periode akuntansi (tanpa nilai uang) |
| A12 | Ringkasan Mutasi & Serah Terima | Selalu bulan berjalan / hari ini, tidak ikut saringan (label layar tetap) |
| A13 | Serah terima | Penerima ≠ penyerah; shift berikutnya ≠ shift asal; hitungan Sakit/Karantina/Mati hanya catatan; serah terima tidak mengubah populasi; daftar bawaan `period=all` |
| A14 | Hitung buta | Lookup blok punya `with_occupancy`; form Serah Terima tidak boleh memakainya. (ABK tetap bisa melihat populasi di layar Kandang — batasan produk, bukan API) |
| A15 | Pembelian multi-baris | Body memakai `items[]` (1–20) untuk web; layar mobile hanya satu item per pembelian |
| A16 | Nomor dokumen pembelian | Spesifikasi tidak menampilkan nomor pembelian → tidak ada `number`; rujukan memakai `cost.number` |
| A17 | Hapus pembelian/transaksi yang stoknya sudah terpakai | Ditolak `422 insufficient_stock` (stok tidak boleh minus) |
| A18 | Harga rata-rata | Rata-rata bergerak tertimbang; hanya berubah oleh pembelian dan pembatalannya; nilai keluar dibulatkan ke rupiah terdekat. Disimpan integer rupiah per satuan dasar — untuk item murah per satuan kecil (mis. per ml) pembulatan bisa berarti; pertimbangkan menyimpan presisi internal lebih tinggi |
| A19 | Penyesuaian | `system_qty` dikirim klien sebagai penjaga konkurensi (`409 stale_version` bila berubah); penyesuaian positif masuk kolom Masuk, negatif masuk kolom Terpakai di Kartu Stok Per Hari |
| A20 | Tutup periode pada transaksi stok | Pembelian, hapus pembelian, pemakaian, pemberian pakan, penyesuaian, dan penghapusannya ditolak `422 period_closed` bila tanggalnya di periode tertutup |
| A21 | Satuan | `unit` item teks bebas ≤ 10 karakter (prototipe memakai `ml`, `botol` yang tidak ada di daftar satuan konvensi §2). Ringkasan “Pakan terpakai … kg” mengasumsikan semua item Pakan bersatuan `kg` |
| A22 | Ubah item | `unit` terkunci setelah ada transaksi; nama item unik per farm; kode `PKN-NNN` satu deret untuk semua kategori (contoh prototipe: Vitamin = `PKN-007`) |
| A23 | Hapus baris terakhir pemberian pakan | Catatan menjadi `is_deleted`, hilang dari daftar |
| A24 | Bawaan waktu pemberian | Batas jam `morning`/`midday`/`evening`/`night` ditetapkan server (lihat §5.6.2) |
| A25 | Pratinjau di Detail Blok | `livestock_preview` dan `recent_events` masing-masing maks. 5; isi QR = kode blok; `GET /v1/blocks?code=` dipakai untuk membuka blok dari hasil Scan QR |
| A26 | Lookup | Field tambahan di `meta`; pemilih petugas memakai `/v1/lookups/employees` milik modul Tim Kandang — perlu dipastikan mencakup semua pengguna farm (PIC pembelian bisa Farm Manager) |
| A27 | Pesan galat bertanda ⚠ di tabel field | Kalimat baru bergaya spesifikasi; mohon ditinjau tim produk sebelum dibekukan |

**C. Pertanyaan terbuka terpenting**

1. **Izin pembelian & izin melihat rupiah stok** (A1–A3): setujui pemakaian `master.manage`/`master.view`, atau tambah izin baru di `RBAC.md`?
2. **Akuntansi biaya pakan** (A6): diakui saat pembelian saja, atau pemberian pakan juga memposting baris Biaya *Sistem* per kandang?
3. **Mutasi berstatus Dikirim** (A4): masih bisa dibuat (dari web) atau murni data lama? Menentukan nasib `transfer.receive`.
4. **Hak hapus ABK** (A5) dan perilaku hapus pembelian yang stoknya sudah terpakai (A17).
5. **Pembelian multi-item** (A15): apakah satu nota boleh berisi beberapa item, dan apakah pembelian perlu nomor dokumen sendiri (A16)?
6. **Presisi harga rata-rata** (A18) dan satuan bebas (A21).
