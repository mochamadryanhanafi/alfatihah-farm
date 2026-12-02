# 04 · Pemotongan & Gudang — desain endpoint

Mengikuti `../API-CONVENTIONS.md` (amplop, galat, idempotensi, izin, lookup). Dokumen ini hanya menulis hal yang spesifik modul. Sumber kebutuhan: `docs/spec/rinci/07-pemotongan-karkas.md`, `docs/spec/rinci/08-cold-storage-produk.md`, `docs/spec/screens/25…28-*.md`, `docs/spec/RBAC.md`, `docs/spec/ARCHITECTURE.md` §6.

Tanda: 🔁 = wajib `Idempotency-Key` · 💰 = field uang (dihilangkan dari JSON tanpa izin pembukanya) · ⚠ = keputusan dokumen ini, bukan dari spesifikasi layar (dirangkum di §6).

## 1. Cakupan

| ID layar | Layar | Dilayani oleh |
|---|---|---|
| AFMS-401 | Pemotongan (daftar batch) | `GET /v1/slaughter-batches` |
| AFMS-402 | Jadwalkan Potong | `GET /v1/lookups/slaughter-candidates`, `POST /v1/slaughter-batches` |
| AFMS-403 | Detail Batch Potong (+ sheet Selesaikan, menu batalkan) | `GET /v1/slaughter-batches/{id}`, `…/complete`, `…/cancel` |
| AFMS-404 | Sheet Input Bobot Potong | `POST /v1/slaughter-batches/{id}/record-weight` |
| AFMS-405 | Karkas (daftar) | `GET /v1/carcasses` |
| AFMS-406 | Detail Karkas | `GET /v1/carcasses/{id}` |
| AFMS-407 | Cold Storage | `GET /v1/warehouses` |
| AFMS-408 | Detail Cold Storage | `GET /v1/warehouses/{id}` |
| AFMS-409 | Terima ke Cold Storage | `GET /v1/slaughter-batches/{id}/receivable-carcasses`, `POST /v1/cold-storage-receipts` |
| AFMS-410 | Penerimaan Manual | `POST /v1/cold-storage-receipts/manual` |
| AFMS-411 | Produk Daging Potong | `GET /v1/product-stocks` |
| AFMS-412 | Detail Produk (+ sheet Pindah/Tempatkan, Penyesuaian Stok) | `GET /v1/product-stocks/{id}`, `…/movements`, `…/move`, `…/adjust` |
| AFMS-413 | Proses Produk | `POST /v1/product-stocks/{id}/process` |

Di luar cakupan (*web-only* / modul lain): cetak label karkas, master gudang/lokasi/jenis produk, penandaan karkas `reject`, pengeluaran stok karena pengiriman (modul Penjualan: aksi *Berangkat*), Beranda Tim Cold Storage P-12 (modul Beranda).

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/slaughter-batches` | `slaughter.view` | AFMS-401 | `slaughter.ListBatches` | |
| POST | `/v1/slaughter-batches` | `slaughter.manage` | AFMS-402 | `slaughter.CreateBatch` | 🔁 |
| GET | `/v1/slaughter-batches/{id}` | `slaughter.view` | AFMS-403 | `slaughter.GetBatch` | |
| POST | `/v1/slaughter-batches/{id}/record-weight` | `slaughter.manage` | AFMS-404 | `slaughter.RecordWeight` | 🔁 |
| POST | `/v1/slaughter-batches/{id}/complete` | `slaughter.manage` | AFMS-403 | `slaughter.CompleteBatch` | 🔁 |
| POST | `/v1/slaughter-batches/{id}/cancel` | `slaughter.manage` | AFMS-403 | `slaughter.CancelBatch` | 🔁 |
| GET | `/v1/slaughter-batches/{id}/receivable-carcasses` | `inventory.view` | AFMS-409 | `coldstorage.ListReceivableCarcasses` | |
| GET | `/v1/carcasses` | `carcass.view` | AFMS-405 | `carcass.List` | |
| GET | `/v1/carcasses/{id}` | `carcass.view` | AFMS-406 | `carcass.Get` | |
| GET | `/v1/warehouses` | `inventory.view` | AFMS-407 | `coldstorage.ListWarehouses` | |
| GET | `/v1/warehouses/{id}` | `inventory.view` | AFMS-408 | `coldstorage.GetWarehouse` | |
| POST | `/v1/cold-storage-receipts` | `inventory.manage` | AFMS-409 | `coldstorage.ReceiveCarcasses` | 🔁 |
| POST | `/v1/cold-storage-receipts/manual` | `inventory.manage` | AFMS-410 | `coldstorage.ReceiveManual` | 🔁 |
| GET | `/v1/product-stocks` | `inventory.view` | AFMS-411 | `product.ListStocks` | |
| GET | `/v1/product-stocks/{id}` | `inventory.view` | AFMS-412 | `product.GetStock` | |
| GET | `/v1/product-stocks/{id}/movements` | `inventory.view` | AFMS-412 | `product.ListMovements` | |
| POST | `/v1/product-stocks/{id}/move` | `inventory.manage` | AFMS-412 | `product.MoveStock` | 🔁 |
| POST | `/v1/product-stocks/{id}/adjust` | `inventory.manage` | AFMS-412 | `product.AdjustStock` | 🔁 |
| POST | `/v1/product-stocks/{id}/process` | `inventory.manage` | AFMS-413 | `product.ProcessStock` | 🔁 |
| GET | `/v1/lookups/slaughter-candidates` | `slaughter.manage` | AFMS-402 | `lookup.SlaughterCandidates` | |
| GET | `/v1/lookups/receivable-slaughter-batches` | `inventory.view` | AFMS-407 | `lookup.ReceivableSlaughterBatches` | |
| GET | `/v1/lookups/warehouses` | `inventory.view` | AFMS-409, 410 | `lookup.Warehouses` | |
| GET | `/v1/lookups/storage-locations` | `inventory.view` | AFMS-409, 410, 412, 413 | `lookup.StorageLocations` | |
| GET | `/v1/lookups/product-types` | `inventory.view` | AFMS-409, 410, 413 | `lookup.ProductTypes` | |

**Peta peran → izin modul ini**

| Peran | Izin | Akibat |
|---|---|---|
| `super-admin` | `*` | semua |
| `farm-manager` | `slaughter.*`, `carcass.view`, `inventory.view` | kelola pemotongan; Cold Storage & Produk **lihat saja** (semua `POST` gudang → `403 forbidden`; `allowed_actions` gudang selalu `[]`) |
| `cold-storage` | ⚠ `slaughter.view`, `carcass.view`, `inventory.view`, `inventory.manage` (+ izin pengiriman di modul Penjualan) | kelola gudang; pemotongan lihat saja |
| `finance` | `inventory.view` | lihat Cold Storage & Produk Daging |

`inventory.manage` dan `slaughter.manage` tidak tertulis harfiah di `RBAC.md` (yang ada `slaughter.*` dan `inventory.view`); keduanya mengikuti pola `domain.aksi` dokumen itu ⚠.

## 3. Enum

**`slaughter_batch_status`**

| Nilai | Label | Arti |
|---|---|---|
| `scheduled` | Terjadwal | belum ada ternak yang diisi bobotnya |
| `slaughtering` | Dipotong | sebagian ternak sudah diisi |
| `carcass_recorded` | Karkas Tercatat | semua ternak sudah diisi, batch belum diselesaikan ⚠ |
| `completed` | Selesai | |
| `cancelled` | Dibatalkan | |

Tahap stepper AFMS-403 (`Dijadwalkan` → `Dipotong` → `Karkas Tercatat` → `Selesai`) diturunkan aplikasi dari `status`.

**`slaughter_reason`**: `sale` = Dijual · `sick` = Sakit.

**`slaughter_item_status`**: `scheduled` = Terjadwal · `slaughtered` = Dipotong.

**`carcass_status`**

| Nilai | Label | Arti |
|---|---|---|
| `fresh` | Fresh | baru dipotong, belum di cold storage |
| `stored` | Tersimpan | di cold storage |
| `processed` | Diproses | sudah diolah jadi produk potong |
| `shipped` | Terkirim | sudah dikirim ke customer |
| `rejected` | Reject | ditolak / tidak layak |

**`warehouse_type`**: `cold_storage` = Cold Storage · `chiller` = Chiller · `freezer` = Freezer.

**`product_stock_status`** (dihitung server saat dibaca; tidak disimpan)

| Nilai | Label | Aturan (urutan prioritas ⚠) |
|---|---|---|
| `out_of_stock` | Habis | `weight_g = 0` |
| `expired` | Kedaluwarsa | `expires_on` < hari ini |
| `reserved` | Dipesan | dipakai sales order aktif (modul Penjualan) |
| `near_expiry` | Hampir Kedaluwarsa | `expires_on` − hari ini ≤ 7 hari |
| `available` | Tersedia | selain di atas |

**`stock_condition`** (saringan chip AFMS-411): `in_stock` = Ada stok · `near_expiry` = Hampir kedaluwarsa · `expired` = Kedaluwarsa · `out_of_stock` = Habis · `all` = Semua.

**`stock_sort`**: `fefo` = FEFO · `fifo` = FIFO · `newest` = Terbaru.

**`location_occupancy`** (chip AFMS-408): `all` = Semua lokasi · `occupied` = Lokasi terisi · `empty` = Lokasi kosong.

**`receipt_recording_mode`**: `per_carcass` = Per karkas · `combined` = Digabung.

**`adjustment_direction`**: `decrease` = Kurangi stok (−) · `increase` = Tambah stok (+).

**`stock_movement_type`** — label `Penerimaan` dari spesifikasi; label lain ⚠ (kartu stok hanya menggambar satu baris):

| Nilai | Label |
|---|---|
| `receipt` | Penerimaan |
| `transfer` | Pindah Lokasi ⚠ |
| `adjustment` | Penyesuaian Stok ⚠ |
| `process_out` | Proses (bahan) ⚠ |
| `process_in` | Hasil Proses ⚠ |
| `shipment` | Pengiriman ⚠ |

## 4. Skema

Semua berat integer gram. Rujukan ringkas memakai bentuk `{ "id", "number" }` atau `{ "id", "name" }`.

### 4.1 `SlaughterBatch` (butir daftar)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `POTONG-2026-11-0005`; dibuat server |
| `status` | `slaughter_batch_status` | |
| `slaughter_date` | date | Tanggal potong |
| `reason` | `slaughter_reason` | |
| `head_count` | integer | jumlah ternak dalam batch |
| `slaughtered_count` | integer | sudah diisi bobot (= karkas tercatat) |

### 4.2 `SlaughterBatchDetail` = 4.1 ditambah

| Field | Tipe | Keterangan |
|---|---|---|
| `note` | string \| null | |
| `pending_count` | integer | `head_count − slaughtered_count` (teks `4 ekor belum diisi`) |
| `total_live_weight_g` | integer | hanya ternak yang sudah dipotong |
| `total_carcass_weight_g` | integer | |
| `avg_carcass_weight_g` | integer \| null | `null` bila belum ada |
| `shrinkage_weight_g` | integer \| null | total hidup − total karkas ⚠ (tidak tampil di HP; dipakai laporan) |
| `yield_percent` | number \| null | total karkas ÷ total hidup × 100, 1 desimal ⚠ |
| `receivable_carcass_count` | integer | karkas `fresh` batch ini (angka pada `Terima ke Cold Storage (6)`) |
| `created_by` | `{ id, name }` | Dibuat oleh |
| `created_at` | datetime | |
| `completed_at` | datetime \| null | |
| `completion_note` | string \| null | |
| `service_fee_per_head_amount` | integer \| null | 💰 `finance.view` |
| `service_fee_total_amount` | integer \| null | 💰 `finance.view` |
| `cost` | `{ id, number }` \| null | 💰 `finance.view` — biaya sistem yang terbentuk |
| `items` | `SlaughterItem[]` | urut: `scheduled` dulu, lalu `slaughtered`; dalam kelompok urut eartag |
| `version` | integer | |
| `allowed_actions` | string[] | lihat §5.3 |

### 4.3 `SlaughterItem`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `livestock_id` | UUID | |
| `eartag` | string | |
| `status` | `slaughter_item_status` | |
| `pen_name`, `block_name` | string | `Kandang 1`, `A1` (posisi saat dijadwalkan) |
| `last_weight_g` | integer \| null | bobot terakhir; nilai awal isian *Bobot hidup* |
| `live_weight_g` | integer \| null | terisi setelah dipotong |
| `carcass_weight_g` | integer \| null | |
| `yield_percent` | number \| null | ⚠ |
| `carcass` | `{ id, number }` \| null | |
| `version` | integer | dikirim balik saat `Edit` |
| `allowed_actions` | string[] | `record_weight` (tombol `Isi`) \| `edit_weight` (tombol `Edit`) \| kosong |

### 4.4 `Carcass` (butir daftar) dan `CarcassDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `KARKAS-2026-11-0009` |
| `eartag` | string | eartag asal |
| `status` | `carcass_status` | |
| `slaughter_date` | date | |
| `live_weight_g` | integer | |
| `carcass_weight_g` | integer | |
| `location` | `StorageLocationRef` \| null | hanya saat `stored`. `fresh` + `null` → `Belum masuk cold storage`; status lain + `null` → `Tidak di cold storage` |

`CarcassDetail` menambah:

| Field | Tipe | Keterangan |
|---|---|---|
| `yield_percent` | number | ⚠ |
| `livestock` | objek | `id`, `eartag`, `sex`, `breed_name`, `supplier_name` \| null, `entry_date`, `last_pen_name`, `last_block_name`, `entry_weight_g` (enum `sex` milik modul Ternak) |
| `slaughter_batch` | `{ id, number }` | tautan → AFMS-403 |
| `storage` | objek \| null | `product_stock_id`, `product_stock_number`, `product_name`, `location` (`StorageLocationRef` \| null), `received_on`, `weight_g`; `null` bila belum diterima |

Tanpa `allowed_actions` (layar baca-saja).

### 4.5 `StorageLocationRef`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | lokasi rak |
| `code` | string | `R1-A` |
| `warehouse_id` | UUID | |
| `warehouse_name` | string | `Chiller 1` |

### 4.6 `Warehouse` (butir daftar)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `code` | string | `CHL-1` |
| `name` | string | `Chiller 1` |
| `type` | `warehouse_type` | |
| `location_count` | integer | |
| `capacity_weight_g` | integer | |
| `stock_weight_g` | integer | |
| `utilization_percent` | number | 1 desimal |
| `stock_count` | integer | stok produk dengan berat > 0 |
| `near_expiry_count` | integer | |
| `expired_count` | integer | |

### 4.7 `WarehouseDetail` = 4.6 ditambah

| Field | Tipe | Keterangan |
|---|---|---|
| `zones` | `Zone[]` | urut nama |
| `Zone.name` | string | `Rak 1` |
| `Zone.location_count` | integer | mengikuti saringan |
| `Zone.stock_weight_g` | integer | |
| `Zone.locations` | `Location[]` | |
| `Location.id`, `Location.code` | UUID, string | |
| `Location.capacity_weight_g` | integer | |
| `Location.stock_weight_g` | integer | |
| `Location.stocks` | `LocationStock[]` | kosong → kartu `Kosong`; urut FEFO |
| `LocationStock` | objek | `id`, `number`, `product_name`, `weight_g`, `expires_on`, `days_to_expiry`, `status` |

### 4.8 `ProductStock` (butir daftar)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `number` | string | `"00021"` — nomor urut per farm, 5 digit berawalan nol; aplikasi menambah awalan `No. ` |
| `product_type` | `{ id, code, name, category_name }` | `PRD-KRK`, `Karkas Domba`, `Karkas` |
| `status` | `product_stock_status` | |
| `qty` | string desimal | `"6"` |
| `unit` | string | satuan produk (`pcs`, `set`, `ekor`, …) |
| `weight_g` | integer | berat saat ini |
| `location` | `StorageLocationRef` \| null | `null` → `Belum ditempatkan` |
| `received_on` | date | |
| `expires_on` | date | |
| `days_to_expiry` | integer | negatif bila sudah lewat |
| `age_days` | integer | hari sejak `received_on` |

### 4.9 `ProductStockDetail` = 4.8 ditambah

| Field | Tipe | Keterangan |
|---|---|---|
| `initial_weight_g` | integer | `stok awal` |
| `fefo_rank` | integer \| null | urutan FEFO di antara stok ber-berat > 0 dari jenis produk yang sama; `null` bila habis |
| `production_date` | date \| null | Tanggal produksi |
| `note` | string \| null | |
| `slaughter_batch` | `{ id, number }` \| null | |
| `source_carcasses` | objek[] | `id`, `number`, `eartag`, `slaughter_date`, `supplier_name` \| null, `carcass_weight_g`. Kosong → `Stok ini tidak terkait karkas (penerimaan manual).` |
| `cost_per_kg_price` | integer \| null | 💰 `finance.view` atau `inventory.manage` ⚠ — `null` = `HPP belum diisi` |
| `stock_value_amount` | integer | 💰 sama; `weight_g × cost_per_kg_price ÷ 1000`, dibulatkan ke rupiah; `0` bila HPP kosong |
| `recent_movements` | `StockMovement[]` | 5 mutasi terbaru; sisanya lewat `/movements` |
| `shipments` | objek[] | `id`, `number`, `shipped_on`, `weight_g` (data modul Penjualan ⚠); kosong → `Belum ada pengiriman dari stok ini.` |
| `version` | integer | |
| `allowed_actions` | string[] | lihat §5.15 |

### 4.10 `StockMovement`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | UUID | |
| `type` | `stock_movement_type` | |
| `occurred_at` | datetime | |
| `qty_delta` | string desimal bertanda | `"-1"`, `"6"` |
| `weight_delta_g` | integer bertanda | `21900`, `-500`; `0` untuk `transfer` |
| `balance_qty` | string desimal | |
| `balance_weight_g` | integer | `saldo` |
| `from_location`, `to_location` | `StorageLocationRef` \| null | |
| `actor_name` | string | `oleh Joko Susilo` |
| `note` | string \| null | alasan / catatan |

Aplikasi menyusun keterangan baris (`Ke R1-A · oleh …`) dari field ini; API tidak mengirim kalimat jadi.

## 5. Endpoint

### 5.1 `GET /v1/slaughter-batches` — daftar batch (AFMS-401)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `status` | `slaughter_batch_status` (boleh koma) | tidak | tanpa nilai = `Semua` |
| `period`, `from`, `to` | §5 konvensi | tidak | menyaring `slaughter_date` (`Filter tanggal potong`); bawaan `all` |
| `limit`, `cursor` | | tidak | |
| `sort` | | tidak | bawaan `-slaughter_date`, lalu `-number` |

```json
{
  "data": [
    { "id": "0193a1c2-7b1e-7c3a-9f0e-2a6d5b1c4e77", "number": "POTONG-2026-11-0005", "status": "scheduled",
      "slaughter_date": "2026-11-15", "reason": "sale", "head_count": 6, "slaughtered_count": 0 }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 5 },
  "summary": { "active_batch_count": 2, "scheduled_today_count": 1, "slaughtered_this_month_count": 14 }
}
```

`summary` (**tidak** ikut saringan status maupun periode ⚠ — selalu keadaan farm saat ini):

| Field | Strip | Hitungan |
|---|---|---|
| `active_batch_count` | `Batch aktif` | status `scheduled`, `slaughtering`, `carcass_recorded` |
| `scheduled_today_count` | `Jadwal hari ini` | batch aktif dengan `slaughter_date` = hari ini |
| `slaughtered_this_month_count` | `Dipotong bulan ini` (ekor) | ternak yang diisi bobotnya pada batch ber-`slaughter_date` bulan berjalan |

Butir daftar tanpa `allowed_actions`. FAB `Jadwalkan Potong` tampil bila sesi punya `slaughter.manage`.

### 5.2 `POST /v1/slaughter-batches` 🔁 — jadwalkan potong (AFMS-402)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `slaughter_date` | date | ya | tanggal sah; tidak di periode tertutup | `required`: `Tanggal potong wajib diisi.` ⚠ |
| `reason` | `slaughter_reason` | ya | | `invalid`: `Alasan potong tidak dikenal.` ⚠ |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |
| `livestock_ids` | UUID[] | ya | 1–200 butir, unik | `required`: `Pilih minimal satu ternak untuk dijadwalkan potong.` |
| `livestock_ids.N` | UUID | | ternak ada di farm, berada di kandang, belum masuk batch potong aktif lain | `not_allowed`: `Ternak {eartag} tidak tersedia untuk dipotong.` ⚠ |

Respons `201` → `SlaughterBatchDetail` (status `scheduled`). Banner `Batch potong {number} dijadwalkan untuk {head_count} ekor.` disusun aplikasi dari respons.

```json
{ "data": { "id": "0193a1c2-…", "number": "POTONG-2026-11-0004", "status": "scheduled", "slaughter_date": "2026-11-13",
            "reason": "sale", "head_count": 6, "slaughtered_count": 0, "pending_count": 6,
            "allowed_actions": ["record_weight", "cancel"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | tabel di atas |
| 422 | `reference_not_found` | `livestock_ids.N` tidak ada di farm ini (`fields[].code = not_found`) |
| 422 | `period_closed` | `slaughter_date` di periode tertutup |

Aturan bisnis:
- Ternak “tersedia” = status aktif di kandang (bukan keluar/mati) dan tidak menjadi butir batch `scheduled`/`slaughtering`/`carcass_recorded` lain. Ternak sakit/karantina boleh dipilih bila `reason = sick` ⚠ (lihat §6).
- Menjadwalkan **belum** mengubah status ternak; ternak hanya dikunci dari batch potong lain.
- Pengecekan ketersediaan dan penyisipan butir berjalan dalam satu transaksi dengan kunci baris ternak (dua batch bersamaan tidak boleh memuat ternak yang sama).

### 5.3 `GET /v1/slaughter-batches/{id}` — detail batch (AFMS-403)

Tanpa query. Respons `SlaughterBatchDetail`.

```json
{
  "data": {
    "id": "0193a1c2-…", "number": "POTONG-2026-11-0004", "status": "slaughtering",
    "slaughter_date": "2026-11-13", "reason": "sale", "note": null,
    "head_count": 6, "slaughtered_count": 2, "pending_count": 4,
    "total_live_weight_g": 85500, "total_carcass_weight_g": 43400, "avg_carcass_weight_g": 21700,
    "shrinkage_weight_g": 42100, "yield_percent": 50.8, "receivable_carcass_count": 2,
    "created_by": { "id": "0193…", "name": "Dian Prasetyo" }, "created_at": "2026-11-13T07:05:00+07:00",
    "completed_at": null, "completion_note": null,
    "items": [
      { "id": "0193…a1", "livestock_id": "0193…b1", "eartag": "DMB-0027", "status": "scheduled",
        "pen_name": "Kandang 1", "block_name": "A1", "last_weight_g": 41200,
        "live_weight_g": null, "carcass_weight_g": null, "yield_percent": null, "carcass": null,
        "version": 1, "allowed_actions": ["record_weight"] },
      { "id": "0193…a2", "livestock_id": "0193…b2", "eartag": "DMB-0021", "status": "slaughtered",
        "pen_name": "Kandang 1", "block_name": "A1", "last_weight_g": 42000,
        "live_weight_g": 42000, "carcass_weight_g": 21600, "yield_percent": 51.4,
        "carcass": { "id": "0193…c2", "number": "KARKAS-2026-11-0015" },
        "version": 2, "allowed_actions": ["edit_weight"] }
    ],
    "version": 3,
    "allowed_actions": ["record_weight", "complete"]
  }
}
```

`allowed_actions` batch:

| Aksi | Elemen UI | Syarat |
|---|---|---|
| `record_weight` | tombol `Isi` / `Edit` aktif | `slaughter.manage` + status `scheduled`/`slaughtering`/`carcass_recorded` |
| `complete` | bilah bawah `Selesaikan Batch` | `slaughter.manage` + status `slaughtering`/`carcass_recorded` (≥ 1 ternak dipotong) |
| `cancel` | menu ⋮ `Tindakan lain: batalkan batch` | `slaughter.manage` + status `scheduled` (belum ada ternak dipotong) |
| `receive_to_cold_storage` | `Terima ke Cold Storage (n)` | `inventory.manage` + status `completed` + `receivable_carcass_count > 0` |

`farm-manager` tidak memegang `inventory.manage`, sehingga tombol `Terima ke Cold Storage` tidak muncul untuknya ⚠ (lihat §6).

### 5.4 `POST /v1/slaughter-batches/{id}/record-weight` 🔁 — isi / ubah bobot potong (AFMS-404)

Satu endpoint untuk `Isi` (pertama kali) dan `Edit` (koreksi). `Simpan` dan `Simpan & Berikutnya` memanggil endpoint yang sama; perbedaannya hanya di aplikasi (membuka `next_item_id`).

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `item_id` | UUID | ya | butir milik batch ini | `not_found`: `Ternak tidak ada di batch ini.` ⚠ |
| `live_weight_g` | integer | ya | > 0 | `required`/`too_small`: `Bobot hidup dan bobot karkas wajib diisi, lebih dari 0.` |
| `carcass_weight_g` | integer | ya | > 0; ≤ `live_weight_g` | `required`/`too_small`: `Bobot hidup dan bobot karkas wajib diisi, lebih dari 0.` · `out_of_range`: `Bobot karkas tidak boleh melebihi bobot hidup.` ⚠ |
| `item_version` | integer | hanya saat `Edit` | sama dengan `SlaughterItem.version` | → `409 stale_version` |

Respons `200`:

```json
{
  "data": {
    "item": { "id": "0193…a1", "eartag": "DMB-0027", "status": "slaughtered", "live_weight_g": 41200,
              "carcass_weight_g": 20900, "yield_percent": 50.7,
              "carcass": { "id": "0193…c3", "number": "KARKAS-2026-11-0017" },
              "version": 2, "allowed_actions": ["edit_weight"] },
    "batch": { "id": "0193a1c2-…", "status": "slaughtering", "head_count": 6, "slaughtered_count": 3,
               "pending_count": 3, "total_carcass_weight_g": 64300, "version": 4,
               "allowed_actions": ["record_weight", "complete"] },
    "next_item_id": "0193…a4"
  }
}
```

- `next_item_id` = butir `scheduled` berikutnya menurut urutan daftar (`null` bila semua sudah diisi → sheet ditutup).
- Banner `DMB-0027 sudah dipotong — karkas 20,9 kg tercatat di Karkas.` disusun aplikasi dari `item`.
- `warnings[]` kode `weight_unusual` bila bobot tersimpan tetapi janggal (bobot hidup menyimpang jauh dari `last_weight_g`, atau rendemen di luar rentang wajar; ambang di konfigurasi server ⚠). Pesan: `Bobot tersimpan, tetapi berbeda jauh dari bobot terakhir. Periksa kembali.` ⚠

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | batch `completed`/`cancelled`; pesan `Batch potong sudah selesai atau dibatalkan.` ⚠ |
| 409 | `state_conflict` | `Edit` pada karkas yang statusnya bukan `fresh`; pesan `Karkas sudah diterima ke cold storage, bobot tidak dapat diubah.` ⚠ |
| 409 | `stale_version` | `item_version` tidak cocok, atau `Isi` pada butir yang sudah `slaughtered` tanpa `item_version` |
| 422 | `out_of_range` | bobot di luar batas bisnis (batas sama dengan modul Penimbangan) |
| 422 | `period_closed` | `slaughter_date` batch di periode tertutup |

Aturan bisnis — **`Isi` (butir `scheduled` → `slaughtered`)**, satu transaksi:
1. Simpan `live_weight_g`, `carcass_weight_g`; hitung susut (`live − carcass`) dan rendemen (`carcass ÷ live × 100`, 1 desimal).
2. Buat **Karkas** (`KARKAS-YYYY-MM-NNNN`, status `fresh`, tanggal potong = `slaughter_date` batch).
3. Modul Ternak: status ternak → keluar (dipotong); buat catatan **Ternak Keluar** (`KELUAR-…`, sumber pemotongan, rujukan batch, bobot = `live_weight_g`); ternak dilepas dari kandang/blok (jumlah & total bobot blok berkurang).
4. `live_weight_g` dicatat sebagai penimbangan terakhir ternak bila berbeda dari `last_weight_g` ⚠.
5. Status batch: `scheduled` → `slaughtering`; menjadi `carcass_recorded` saat `pending_count = 0`.

**`Edit`** (butir `slaughtered`): hanya memperbarui bobot pada butir, karkas, dan catatan Ternak Keluar; tidak membuat karkas baru; hanya selama batch belum `completed` dan karkas masih `fresh`.

### 5.5 `POST /v1/slaughter-batches/{id}/complete` 🔁 — selesaikan batch (sheet Selesaikan Batch Potong)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `service_fee_per_head_amount` | integer 💰 | tidak | ≥ 0; `null`/`0` = tanpa biaya | `too_small`: `Jasa potong per ekor tidak boleh negatif.` ⚠ |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |
| `version` | integer | ya | sama dengan `SlaughterBatchDetail.version` | → `409 stale_version` |

Field `service_fee_per_head_amount` boleh **dikirim** oleh pemegang `slaughter.manage` (form menampilkannya), tetapi hanya **dikembalikan** kepada pemegang `finance.view`.

Respons `200` → `SlaughterBatchDetail` (status `completed`). Banner `Batch potong {number} selesai: {slaughtered_count} ekor dipotong.` disusun aplikasi.

```json
{ "data": { "id": "0193a1c2-…", "number": "POTONG-2026-11-0004", "status": "completed", "head_count": 2,
            "slaughtered_count": 2, "pending_count": 0, "receivable_carcass_count": 2,
            "completed_at": "2026-11-13T10:42:00+07:00", "allowed_actions": [] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | belum ada ternak dipotong, atau batch sudah `completed`/`cancelled`; pesan `Batch belum dapat diselesaikan.` ⚠ |
| 409 | `stale_version` | batch berubah sejak dimuat (mis. bobot baru diisi orang lain) |
| 422 | `period_closed` | `slaughter_date` di periode tertutup dan ada biaya yang harus diposting |

Aturan bisnis (satu transaksi):
1. Butir yang masih `scheduled` **dilepas dari batch** (dihapus dari `items`; `head_count` menjadi jumlah yang dipotong); ternaknya tetap aktif di kandang dan kembali muncul di `slaughter-candidates`. Aplikasi menampilkan peringatan `{n} ekor belum dipotong — dilepas dari batch dan tetap tersedia di kandang.` sebelum mengirim.
2. Bila `service_fee_per_head_amount > 0`: modul Keuangan memposting **satu Biaya sistem** kelompok *Pemotongan* = jasa × `slaughtered_count`, tanggal = `slaughter_date`, sumber = batch ini (hanya-baca di aplikasi; koreksi dari web).
3. Status → `completed`, `completed_at` = waktu server. Tombol `Isi`/`Edit` hilang (`allowed_actions` butir kosong).
4. Karkas `fresh` batch ini mulai tampil di kartu `Karkas segar menunggu diterima` (AFMS-407) dan lookup `receivable-slaughter-batches`.

### 5.6 `POST /v1/slaughter-batches/{id}/cancel` 🔁 — batalkan batch (menu ⋮ AFMS-403)

Spesifikasi hanya menggambar tombolnya (`Tindakan lain: batalkan batch`, hanya saat belum ada ternak yang dipotong); isi dialog tidak digambar ⚠.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `reason` | string | tidak ⚠ | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |
| `version` | integer | ya | | → `409 stale_version` |

Respons `200` → `SlaughterBatchDetail` (status `cancelled`, `allowed_actions: []`).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | sudah ada ternak dipotong atau status bukan `scheduled`; pesan `Batch tidak dapat dibatalkan karena sudah ada ternak yang dipotong.` ⚠ |

Aturan: semua ternak dilepas (tetap aktif di kandang); tidak ada karkas, Ternak Keluar, maupun biaya yang terbentuk; batch tetap tampil di daftar dengan status `Dibatalkan`.

### 5.7 `GET /v1/slaughter-batches/{id}/receivable-carcasses` — isi awal form Terima (AFMS-409)

Memakai `inventory.view` (bukan `slaughter.view`) supaya Tim Cold Storage dapat membuka form tanpa izin modul pemotongan.

```json
{
  "data": {
    "slaughter_batch": { "id": "0193a1c2-…", "number": "POTONG-2026-11-0004", "slaughter_date": "2026-11-13" },
    "default_product_type": { "id": "0193…p1", "code": "PRD-KRK", "name": "Karkas Domba", "unit": "ekor", "shelf_life_days": 5 },
    "default_expires_on": "2026-11-18",
    "carcasses": [
      { "id": "0193…c2", "number": "KARKAS-2026-11-0015", "eartag": "DMB-0021", "status": "fresh", "carcass_weight_g": 21600 },
      { "id": "0193…c4", "number": "KARKAS-2026-11-0016", "eartag": "DMB-0024", "status": "fresh", "carcass_weight_g": 21800 }
    ],
    "total_weight_g": 43400,
    "allowed_actions": ["receive"]
  }
}
```

- `carcasses` hanya berisi karkas `fresh` yang belum diterima. Kosong → `carcasses: []`, `allowed_actions: []`.
- `default_expires_on` = `slaughter_date` + `shelf_life_days` produk bawaan (`Masa simpan 5 hari sejak tanggal potong. Kedaluwarsa otomatis 18 Nov 2026.`). Bila pengguna mengganti produk, aplikasi menghitung ulang pratinjau dari `meta.shelf_life_days` lookup; nilai final dari server.
- `allowed_actions: ["receive"]` hanya untuk pemegang `inventory.manage` pada batch `completed`.
- Galat: `404 not_found` (batch tidak ada / farm lain).

### 5.8 `GET /v1/carcasses` — daftar karkas (AFMS-405)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `status` | `carcass_status` (boleh koma) | tidak | tanpa nilai = `Semua` |
| `q` | string | tidak | mencari `eartag` (awalan/sebagian, tidak peka huruf besar) dan `number` |
| `period`, `from`, `to` | | tidak | menyaring `slaughter_date` (`Filter tanggal potong`); bawaan `all` |
| `slaughter_batch_id` | UUID | tidak | ⚠ untuk tautan dari batch |
| `limit`, `cursor`, `sort` | | tidak | bawaan `-slaughter_date`, lalu `-number` |

```json
{
  "data": [
    { "id": "0193…c9", "number": "KARKAS-2026-11-0009", "eartag": "DMB-0088", "status": "stored",
      "slaughter_date": "2026-11-09", "live_weight_g": 43500, "carcass_weight_g": 21900,
      "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" } }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 7 },
  "summary": { "in_stock_count": 4, "in_stock_weight_g": 86100, "not_stored_count": 2 }
}
```

`summary` (**tidak** ikut saringan status/pencarian/periode ⚠):

| Field | Strip | Hitungan |
|---|---|---|
| `in_stock_count` | `Karkas di stok` (ekor) | status `fresh` + `stored` |
| `in_stock_weight_g` | `Bobot di stok` | jumlah `carcass_weight_g` keduanya |
| `not_stored_count` | `Belum masuk cold storage` | status `fresh` |

### 5.9 `GET /v1/carcasses/{id}` — detail karkas (AFMS-406)

```json
{
  "data": {
    "id": "0193…c9", "number": "KARKAS-2026-11-0009", "eartag": "DMB-0088", "status": "stored",
    "slaughter_date": "2026-11-09", "live_weight_g": 43500, "carcass_weight_g": 21900, "yield_percent": 50.3,
    "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
    "livestock": { "id": "0193…b9", "eartag": "DMB-0088", "sex": "male", "breed_name": "Garut",
                   "supplier_name": "UD Berkah Ternak", "entry_date": "2026-07-20",
                   "last_pen_name": "Kandang 2", "last_block_name": "A2", "entry_weight_g": 26800 },
    "slaughter_batch": { "id": "0193…s3", "number": "POTONG-2026-11-0003" },
    "storage": { "product_stock_id": "0193…k1", "product_stock_number": "00021", "product_name": "Karkas Domba",
                 "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
                 "received_on": "2026-11-09", "weight_g": 21900 }
  }
}
```

- Tidak memuat field uang.
- Tautan `Eartag` → AFMS-102 hanya aktif bila sesi punya `livestock.view`; `Batch potong` → `slaughter.view`; baris penyimpanan → `inventory.view` (ditentukan aplikasi dari izin sesi).
- Transisi `carcass_status` (seluruhnya oleh server, tidak ada aksi langsung di layar karkas):

| Dari → ke | Pemicu |
|---|---|
| (baru) → `fresh` | §5.4 `Isi` |
| `fresh` → `stored` | §5.12 penerimaan dari batch |
| `stored` → `processed` | §5.19 proses stok yang bersumber dari karkas ini |
| `fresh`/`stored` → `shipped` | pengiriman *Berangkat* (modul Penjualan) |
| → `rejected` | *web-only* ⚠ |

### 5.10 `GET /v1/warehouses` — Cold Storage (AFMS-407)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `type` | `warehouse_type` | tidak | chip tipe; tanpa nilai = `Semua` |
| `limit`, `cursor` | | tidak | bawaan urut `name` |

```json
{
  "data": [
    { "id": "0193…w1", "code": "CHL-1", "name": "Chiller 1", "type": "chiller", "location_count": 4,
      "capacity_weight_g": 500000, "stock_weight_g": 148600, "utilization_percent": 29.7,
      "stock_count": 7, "near_expiry_count": 2, "expired_count": 0 },
    { "id": "0193…w2", "code": "FRZ-1", "name": "Freezer 1", "type": "freezer", "location_count": 8,
      "capacity_weight_g": 1000000, "stock_weight_g": 163800, "utilization_percent": 16.4,
      "stock_count": 7, "near_expiry_count": 0, "expired_count": 0 }
  ],
  "page": { "next_cursor": null, "has_more": false, "total": 2 },
  "summary": {
    "capacity_weight_g": 1500000, "stock_weight_g": 312400, "utilization_percent": 20.8,
    "stock_count": 14, "near_expiry_count": 2, "expired_count": 0, "unplaced_stock_count": 1,
    "pending_batches": [
      { "id": "0193a1c2-…", "number": "POTONG-2026-11-0004", "slaughter_date": "2026-11-13",
        "carcass_count": 2, "total_weight_g": 43400, "allowed_actions": ["receive"] }
    ]
  }
}
```

`summary` (**tidak** ikut saringan `type` — selalu seluruh farm):

| Field | Elemen layar |
|---|---|
| `capacity_weight_g` | `Kapasitas total` |
| `stock_weight_g`, `utilization_percent` | `Stok saat ini` · `Utilisasi 20,8%` |
| `stock_count` | `Produk berstok` |
| `near_expiry_count`, `expired_count` | `Hampir kedaluwarsa` · `≤ 7 hari · sudah kedaluwarsa 0` |
| `unplaced_stock_count` | banner `{n} stok produk belum punya lokasi rak dan perlu ditempatkan.` (sembunyi bila 0) |
| `pending_batches[]` | kartu `Karkas segar menunggu diterima` (batch `completed` yang masih punya karkas `fresh`; kartu hilang bila kosong) |

- `pending_batches[].allowed_actions`: `["receive"]` bila `inventory.manage`; `[]` untuk `farm-manager`/`finance` (tombol `Terima` hilang).
- `stock_weight_g` gudang hanya menghitung stok yang sudah berlokasi; stok tanpa lokasi masuk `summary.stock_weight_g` ⚠ (lihat §6).
- FAB `Penerimaan Manual` tampil bila sesi punya `inventory.manage`.
- Toast `{n} karkas ({berat} kg) diterima ke {gudang} · {rak}.` berasal dari respons §5.12, bukan dari endpoint ini.

### 5.11 `GET /v1/warehouses/{id}` — detail gudang (AFMS-408)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `occupancy` | `location_occupancy` | tidak | bawaan `all`; zona tanpa lokasi yang cocok tidak dikirim |

Tanpa paging: satu gudang dikirim utuh (lokasi per gudang sedikit) ⚠.

```json
{
  "data": {
    "id": "0193…w1", "code": "CHL-1", "name": "Chiller 1", "type": "chiller", "location_count": 4,
    "capacity_weight_g": 500000, "stock_weight_g": 148600, "utilization_percent": 29.7,
    "stock_count": 7, "near_expiry_count": 2, "expired_count": 0,
    "zones": [
      { "name": "Rak 1", "location_count": 2, "stock_weight_g": 108600,
        "locations": [
          { "id": "0193…l1", "code": "R1-A", "capacity_weight_g": 125000, "stock_weight_g": 65200,
            "stocks": [
              { "id": "0193…k1", "number": "00021", "product_name": "Karkas Domba", "weight_g": 21900,
                "expires_on": "2026-11-14", "days_to_expiry": 1, "status": "near_expiry" }
            ] }
        ] },
      { "name": "Rak 2", "location_count": 2, "stock_weight_g": 40000,
        "locations": [
          { "id": "0193…l4", "code": "R2-B", "capacity_weight_g": 125000, "stock_weight_g": 0, "stocks": [] }
        ] }
    ]
  }
}
```

- Angka kepala (`capacity_weight_g`, `stock_weight_g`, …) **tidak** ikut saringan `occupancy`; `Zone.location_count` dan `Zone.stock_weight_g` ikut.
- Stok habis (`weight_g = 0`) tidak dimuat di `stocks`.
- Tanpa `allowed_actions` (layar tidak punya tombol aksi). `zones: []` → `Tidak ada lokasi yang cocok.`

### 5.12 `POST /v1/cold-storage-receipts` 🔁 — terima karkas dari batch (AFMS-409)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `slaughter_batch_id` | UUID | ya | batch `completed` di farm ini | `not_found`: `Batch potong tidak ditemukan.` ⚠ |
| `product_type_id` | UUID | ya | jenis produk aktif | `required`: `Produk wajib dipilih.` |
| `location_id` | UUID \| null | tidak | lokasi rak aktif; `null` = `Belum ditempatkan` | `not_found`: `Lokasi penyimpanan tidak ditemukan.` ⚠ |
| `received_on` | date | ya | ≥ tanggal potong batch; ≤ hari ini | `required`: `Tanggal terima wajib diisi.` ⚠ · `out_of_range`: `Tanggal terima tidak boleh sebelum tanggal potong atau melewati hari ini.` ⚠ |
| `recording_mode` | `receipt_recording_mode` | ya | | `invalid`: `Pencatatan stok tidak dikenal.` ⚠ |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |
| `carcass_ids` | UUID[] | ya | ≥ 1, unik, semuanya karkas batch tersebut | `required`: `Pilih minimal satu karkas untuk diterima.` |

Respons `201`:

```json
{
  "data": {
    "carcass_count": 2, "total_weight_g": 43400,
    "location": { "id": "0193…l4", "code": "R2-B", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
    "product_stocks": [
      { "id": "0193…k7", "number": "00025", "weight_g": 21600, "expires_on": "2026-11-18" },
      { "id": "0193…k8", "number": "00026", "weight_g": 21800, "expires_on": "2026-11-18" }
    ]
  }
}
```

Aplikasi menyusun toast `2 karkas (43,4 kg) diterima ke Chiller 1 · R2-B.` dari `carcass_count`, `total_weight_g`, `location` (bila `location = null`: kalimat tanpa lokasi ditentukan desain aplikasi ⚠).

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | batch belum `completed`; pesan `Batch potong belum selesai.` ⚠ |
| 409 | `state_conflict` | salah satu karkas bukan `fresh` (sudah diterima / dikirim); pesan `Satu karkas hanya dapat diterima satu kali. Muat ulang daftar karkas.` ⚠ |
| 422 | `reference_not_found` | `product_type_id` / `location_id` / `carcass_ids.N` tidak ditemukan |
| 422 | `period_closed` | `received_on` di periode tertutup |

Aturan bisnis (satu transaksi, kunci baris karkas):
1. `per_carcass`: satu `ProductStock` per karkas (`qty = "1"`, `weight_g` = bobot karkas). `combined`: satu `ProductStock` (`qty` = jumlah karkas, `weight_g` = total) yang terhubung ke semua karkas terpilih.
2. `expires_on` = `slaughter_date` batch + `shelf_life_days` jenis produk (selalu otomatis pada alur ini); `production_date` = `slaughter_date`; `initial_weight_g` = berat diterima.
3. Karkas → `stored`; `location` karkas mengikuti stok.
4. Kartu stok: satu mutasi `receipt` per stok (`to_location` = lokasi atau `null`).
5. `cost_per_kg_price` stok hasil dihitung server dari HPP ternak asal + biaya pemotongan (rumus belum ditetapkan ⚠ — lihat §6); tidak pernah dikirim klien pada alur ini.
6. Kapasitas lokasi **tidak** memblokir penerimaan; bila terlampaui, respons memuat `warnings[]` kode `location_over_capacity`, pesan `Isi lokasi melebihi kapasitas rak.` ⚠

### 5.13 `POST /v1/cold-storage-receipts/manual` 🔁 — penerimaan manual (AFMS-410)

Untuk produk di luar alur batch potong (kepala, kaki, daging, dsb.); stok tidak terhubung ke karkas maupun batch.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `product_type_id` | UUID | ya | jenis produk aktif | `required`: `Produk wajib dipilih.` |
| `qty` | string desimal | ya | > 0, maks. 2 desimal; satuan mengikuti produk (tidak dikirim) | `required`: `Jumlah wajib diisi.` · `too_small`: `Jumlah harus lebih dari 0.` ⚠ |
| `weight_g` | integer | ya | > 0 | `required`: `Berat wajib diisi.` · `too_small`: `Berat harus lebih dari 0.` ⚠ |
| `received_on` | date | ya | ≤ hari ini | `required`: `Tanggal terima wajib diisi.` ⚠ · `out_of_range`: `Tanggal terima tidak boleh melewati hari ini.` ⚠ |
| `expires_on` | date \| null | tidak | ≥ `received_on`; `null` = `received_on` + `shelf_life_days` | `out_of_range`: `Kedaluwarsa tidak boleh sebelum tanggal terima.` ⚠ |
| `location_id` | UUID \| null | tidak | `null` = `Belum ditempatkan` | `not_found`: `Lokasi penyimpanan tidak ditemukan.` ⚠ |
| `cost_per_kg_price` | integer \| null 💰 | tidak | ≥ 0 | `too_small`: `HPP per kg tidak boleh negatif.` ⚠ |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |

Respons `201` → `ProductStockDetail` (field 💰 sesuai izin).

```json
{ "data": { "id": "0193…k9", "number": "00027", "product_type": { "id": "0193…p4", "code": "PRD-KKI", "name": "Kaki Domba", "category_name": "By-product" },
            "status": "available", "qty": "6", "unit": "set", "weight_g": 9600, "initial_weight_g": 9600,
            "location": { "id": "0193…l7", "code": "F1-C", "warehouse_id": "0193…w2", "warehouse_name": "Freezer 1" },
            "received_on": "2026-11-13", "expires_on": "2026-12-13", "source_carcasses": [], "slaughter_batch": null,
            "allowed_actions": ["move", "adjust", "process"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | tabel di atas |
| 422 | `reference_not_found` | produk / lokasi tidak ditemukan |
| 422 | `period_closed` | `received_on` di periode tertutup |

Aturan: membuat satu `ProductStock` + mutasi `receipt`; `unit` disalin dari jenis produk; `production_date = null`; peringatan kapasitas sama dengan §5.12 butir 6. Tidak memposting biaya (HPP hanya nilai persediaan) ⚠.

### 5.14 `GET /v1/product-stocks` — Produk Daging Potong (AFMS-411)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `condition` | `stock_condition` | tidak | bawaan `in_stock` |
| `sort` | `stock_sort` | tidak | bawaan `fefo` (nilai bernama, bukan nama field ⚠) |
| `q` | string | tidak | nama produk (sebagian) dan nomor stok; `No. 00021`, `00021`, dan `21` semuanya cocok |
| `product_type_id` | UUID | tidak | ⚠ dipakai pemilih stok modul Penjualan |
| `warehouse_id` | UUID | tidak | ⚠ |
| `limit`, `cursor` | | tidak | |

Arti `condition`:

| Nilai | Butir yang cocok |
|---|---|
| `in_stock` | `weight_g > 0` (termasuk yang hampir/sudah kedaluwarsa dan yang dipesan) |
| `near_expiry` | `weight_g > 0` dan `0 ≤ days_to_expiry ≤ 7` |
| `expired` | `weight_g > 0` dan `days_to_expiry < 0` |
| `out_of_stock` | `weight_g = 0` |
| `all` | semua |

Urutan: `fefo` → `expires_on` ↑, `received_on` ↑, `number` ↑ · `fifo` → `received_on` ↑, `number` ↑ · `newest` → `number` ↓.

```json
{
  "data": [
    { "id": "0193…k1", "number": "00021",
      "product_type": { "id": "0193…p1", "code": "PRD-KRK", "name": "Karkas Domba", "category_name": "Karkas" },
      "status": "near_expiry", "qty": "1", "unit": "ekor", "weight_g": 21900,
      "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
      "received_on": "2026-11-09", "expires_on": "2026-11-14", "days_to_expiry": 1, "age_days": 4 }
  ],
  "page": { "next_cursor": "eyJpZCI6…", "has_more": true, "total": 15 },
  "summary": {
    "stock_count": 15, "total_qty": "67", "total_weight_g": 321400,
    "aging": [
      { "bucket": "d0_7", "weight_g": 157600, "stock_count": 8 },
      { "bucket": "d8_30", "weight_g": 115800, "stock_count": 5 },
      { "bucket": "d31_90", "weight_g": 48000, "stock_count": 2 },
      { "bucket": "d90_plus", "weight_g": 0, "stock_count": 0 }
    ]
  }
}
```

`summary` **ikut** `condition` (strip `mengikuti saringan`), **tidak** ikut `q` ⚠:

| Field | Elemen layar |
|---|---|
| `stock_count` | `Stok produk` |
| `total_qty` | `Jumlah total` — penjumlahan `qty` lintas satuan, tanpa `unit` (meniru prototipe) ⚠ |
| `total_weight_g` | `Total berat` |
| `aging[]` | kartu `Umur stok` (`0–7 hari`, `8–30 hari`, `31–90 hari`, `> 90 hari`) berdasarkan `age_days`; hanya dikirim untuk `condition` = `in_stock`/`all` |

- Butir daftar tidak memuat field uang dan tidak punya `allowed_actions`.
- `page.total` → `Menampilkan 9 dari 15 stok produk`.
- Pembeda keadaan kosong: aplikasi memakai `page.total = 0` + ada/tidaknya `q`/`condition`; untuk “belum ada data sama sekali” gunakan `condition=all` tanpa `q` dengan `total = 0`.

### 5.15 `GET /v1/product-stocks/{id}` — detail produk (AFMS-412)

```json
{
  "data": {
    "id": "0193…k1", "number": "00021",
    "product_type": { "id": "0193…p1", "code": "PRD-KRK", "name": "Karkas Domba", "category_name": "Karkas" },
    "status": "near_expiry", "qty": "1", "unit": "ekor", "weight_g": 21900, "initial_weight_g": 21900,
    "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
    "fefo_rank": 1, "production_date": "2026-11-09", "received_on": "2026-11-09",
    "expires_on": "2026-11-14", "days_to_expiry": 1, "age_days": 4,
    "cost_per_kg_price": 90000, "stock_value_amount": 1971000,
    "slaughter_batch": { "id": "0193…s3", "number": "POTONG-2026-11-0003" }, "note": null,
    "source_carcasses": [
      { "id": "0193…c9", "number": "KARKAS-2026-11-0009", "eartag": "DMB-0088",
        "slaughter_date": "2026-11-09", "supplier_name": "UD Berkah Ternak", "carcass_weight_g": 21900 }
    ],
    "recent_movements": [
      { "id": "0193…m1", "type": "receipt", "occurred_at": "2026-11-09T14:20:00+07:00",
        "qty_delta": "1", "weight_delta_g": 21900, "balance_qty": "1", "balance_weight_g": 21900,
        "from_location": null,
        "to_location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
        "actor_name": "Joko Susilo", "note": null }
    ],
    "shipments": [],
    "version": 1,
    "allowed_actions": ["move", "adjust", "process"]
  }
}
```

`allowed_actions` (semua butuh `inventory.manage`; `farm-manager`/`finance` selalu `[]` → tautan `Penyesuaian Stok` dan bilah aksi bawah hilang):

| Aksi | Elemen UI | Syarat tambahan |
|---|---|---|
| `move` | `Pindah Lokasi` | `location ≠ null`, `weight_g > 0` |
| `place` | `Tempatkan` | `location = null`, `weight_g > 0` |
| `adjust` | tautan `Penyesuaian Stok` | — (boleh pada stok habis untuk koreksi tambah ⚠) |
| `process` | `Proses` | `weight_g > 0`, status bukan `reserved` ⚠ |

- 💰 `cost_per_kg_price`, `stock_value_amount`: dikirim bila sesi punya `finance.view` **atau** `inventory.manage` ⚠. Tanpa itu kedua field dihilangkan dan aplikasi menyembunyikan kolom `Nilai stok`.
- Banner FEFO (`Urutan FEFO untuk {produk}: #{fefo_rank}. Stok ini harus dikeluarkan lebih dulu.`): kalimat kedua hanya untuk `fefo_rank = 1`; banner hilang bila `null` ⚠.
- `source_carcasses` berisi > 1 butir pada stok hasil mode `combined`; stok hasil §5.19 mewarisi karkas & batch stok bahannya.

### 5.16 `GET /v1/product-stocks/{id}/movements` — kartu stok (AFMS-412)

| Query | Tipe | Wajib | Aturan |
|---|---|---|---|
| `limit`, `cursor` | | tidak | urut `-occurred_at` |

Respons daftar `StockMovement` (§4.10) + `page`; tanpa `summary`. Dipakai bila mutasi lebih dari 5 (`recent_movements`). Tidak memuat field uang.

### 5.17 `POST /v1/product-stocks/{id}/move` 🔁 — Pindah Lokasi / Tempatkan Stok (sheet A)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `to_location_id` | UUID | ya | lokasi rak aktif di farm; ≠ lokasi sekarang | `required`: `Lokasi tujuan wajib dipilih.` · `not_found`: `Lokasi tujuan tidak ditemukan.` ⚠ · `not_allowed`: `Lokasi tujuan sama dengan lokasi sekarang.` ⚠ |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |

Respons `200` → `ProductStockDetail` (lokasi baru, mutasi `transfer` teratas di `recent_movements`).

```json
{ "data": { "id": "0193…k1", "number": "00021",
            "location": { "id": "0193…l2", "code": "R1-B", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" },
            "version": 2, "allowed_actions": ["move", "adjust", "process"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | stok habis (`weight_g = 0`); pesan `Stok habis tidak dapat dipindahkan.` ⚠ |
| 422 | `validation_failed` | tabel di atas |

Aturan: seluruh stok berpindah (tidak ada pindah sebagian — sheet tidak punya isian jumlah); mutasi `transfer` dengan `weight_delta_g = 0`, `from_location` (`null` untuk *Tempatkan*) dan `to_location`; karkas sumber berstatus `stored` ikut berpindah lokasi; utilisasi lokasi asal/tujuan dihitung ulang; peringatan kapasitas seperti §5.12 butir 6.

### 5.18 `POST /v1/product-stocks/{id}/adjust` 🔁 — Penyesuaian Stok (sheet B)

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `direction` | `adjustment_direction` | ya | | `invalid`: `Arah penyesuaian tidak dikenal.` ⚠ |
| `qty_delta` | string desimal | tidak | ≥ 0 (tanpa tanda; arah dari `direction`); bawaan `"0"` | lihat baris gabungan |
| `weight_delta_g` | integer | tidak | ≥ 0; bawaan `0` | lihat baris gabungan |
| (`qty_delta` + `weight_delta_g`) | | | minimal salah satu > 0 | `required` pada `weight_delta_g`: `Isi selisih jumlah atau berat yang disesuaikan.` |
| `date` | date | ya | ≤ hari ini; tidak di periode tertutup | `required`: `Tanggal wajib diisi.` ⚠ · `out_of_range`: `Tanggal tidak boleh melewati hari ini.` ⚠ |
| `reason` | string | ya | 1–500 karakter | `required`: `Catatan / alasan penyesuaian wajib diisi.` |

Respons `200` → `ProductStockDetail` (saldo baru; mutasi `adjustment` teratas).

```json
{ "data": { "id": "0193…k1", "number": "00021", "status": "near_expiry", "qty": "1", "weight_g": 21400,
            "stock_value_amount": 1926000, "version": 2, "allowed_actions": ["move", "adjust", "process"] } }
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `insufficient_stock` | `direction = decrease` dan hasil jumlah atau berat < 0; pesan `Penyesuaian membuat stok menjadi negatif.` |
| 422 | `period_closed` | `date` di periode tertutup |
| 422 | `validation_failed` | tabel di atas |

Aturan: saldo baru = saldo ± selisih, dihitung server dari saldo terkini (pratinjau `Stok menjadi jumlah 1 · 21,4 kg.` hanya di aplikasi); mutasi `adjustment` menyimpan `reason` sebagai `note`; dicatat di audit trail (`Penyesuaian dicatat di kartu stok dan audit trail.`); bila berat menjadi 0 → status `out_of_stock`; `initial_weight_g` tidak berubah. Tidak memposting biaya/selisih ke Keuangan ⚠ (lihat §6).

### 5.19 `POST /v1/product-stocks/{id}/process` 🔁 — Proses Produk (AFMS-413)

`{id}` = stok bahan. Isi awal form (stok tersedia, lokasi rak) diambil dari §5.15.

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `processed_on` | date | ya | ≥ `received_on` stok; ≤ hari ini | `required`: `Tanggal proses wajib diisi.` ⚠ · `out_of_range`: `Tanggal proses tidak boleh sebelum tanggal terima atau melewati hari ini.` ⚠ |
| `input_weight_g` | integer | ya | > 0; ≤ `weight_g` stok | `too_small`: `Berat yang diproses harus lebih dari 0 kg.` · `too_large`: `Berat diproses melebihi stok.` |
| `note` | string | tidak | ≤ 500 karakter | `too_long`: `Catatan maksimal 500 karakter.` ⚠ |
| `outputs` | objek[] | ya | 1–20 baris; Σ `weight_g` ≤ `input_weight_g` | `required`: `Isi minimal satu produk hasil beserta beratnya.` · `too_large`: `Total hasil melebihi berat bahan ({input} kg). Kurangi berat hasil.` |
| `outputs.N.product_type_id` | UUID | ya | jenis produk aktif | `required`: `Produk wajib dipilih.` |
| `outputs.N.qty` | string desimal | ya | > 0 | `required`: `Jumlah wajib diisi.` |
| `outputs.N.weight_g` | integer | ya | > 0 | `required`/`too_small`: `Isi minimal satu produk hasil beserta beratnya.` |
| `outputs.N.location_id` | UUID \| null | tidak | `null` = `Sama dengan sumber` (lokasi stok bahan, boleh tetap tanpa lokasi) | `not_found`: `Lokasi rak tidak ditemukan.` ⚠ |

Aplikasi tidak mengirim baris hasil yang kosong seluruhnya; baris yang terisi sebagian divalidasi seperti tabel.

Respons `201`:

```json
{
  "data": {
    "source": { "id": "0193…k1", "number": "00021", "status": "out_of_stock", "qty": "0", "weight_g": 0 },
    "input_weight_g": 21900, "output_weight_g": 15200, "shrinkage_weight_g": 6700, "yield_percent": 69.4,
    "outputs": [
      { "id": "0193…ka", "number": "00028", "product_name": "Daging Domba Potong", "qty": "1", "unit": "pcs",
        "weight_g": 15200, "expires_on": "2026-12-13",
        "location": { "id": "0193…l1", "code": "R1-A", "warehouse_id": "0193…w1", "warehouse_name": "Chiller 1" } }
    ]
  }
}
```

| HTTP | `error.code` | Kapan |
|---|---|---|
| 409 | `state_conflict` | stok bahan habis, atau berstatus `reserved`; pesan `Stok ini tidak dapat diproses.` ⚠ |
| 422 | `insufficient_stock` | `input_weight_g` > stok terkini (berubah sejak form dibuka); pesan `Berat diproses melebihi stok.` |
| 422 | `validation_failed` | tabel di atas (total hasil > bahan → `field = outputs`, `code = too_large`) |
| 422 | `reference_not_found` | produk / lokasi hasil tidak ditemukan |
| 422 | `period_closed` | `processed_on` di periode tertutup |

Aturan bisnis (satu transaksi, kunci baris stok bahan):
1. **Total hasil ≤ berat bahan** (`ARCHITECTURE.md` §6 butir 9). Susut = `input_weight_g − Σ outputs.weight_g`; rendemen = `Σ ÷ input × 100`, 1 desimal. Susut tidak menjadi stok.
2. Stok bahan: `weight_g −= input_weight_g`; mutasi `process_out`. Bila seluruh stok diproses → `weight_g = 0`, `qty = "0"`, status `out_of_stock`. Proses sebagian: `qty` tidak berubah ⚠.
3. Tiap baris hasil menjadi `ProductStock` baru (nomor baru, mutasi `process_in`) yang **tetap terhubung ke karkas dan batch potong sumbernya**; `production_date` = `received_on` = `processed_on`; `expires_on` = `processed_on` + `shelf_life_days` jenis produk hasil ⚠.
4. Karkas sumber (bila ada) → `processed` (`Setelah disimpan, karkas sumber ditandai sudah diproses.`), termasuk pada proses sebagian ⚠.
5. HPP hasil: nilai bahan yang diproses (`input_weight_g × cost_per_kg_price` bahan) dialokasikan ke baris hasil proporsional berat, sehingga susut menaikkan HPP per kg hasil ⚠. Bila HPP bahan `null`, HPP hasil `null`.
6. Peringatan kapasitas seperti §5.12 butir 6.

### 5.20 Lookup milik modul ini

Bentuk baku §10 konvensi (`id`, `label`, `sublabel`, `disabled`) ditambah objek `meta` berisi nilai yang dibutuhkan layar ⚠. Semua menerima `q`, `limit`, `cursor`.

**`GET /v1/lookups/slaughter-candidates`** — ternak siap potong (AFMS-402 seksi 2)

| Query | Aturan |
|---|---|
| `q` | eartag (`Cari eartag…`) |
| `pen_id` | chip kandang (daftar kandang dari lookup `pens` modul Kandang) |
| `reason` | ⚠ `sick` ikut memuat ternak sakit/karantina |

Isi: ternak aktif di kandang yang belum masuk batch potong aktif. `label` = eartag; `sublabel` = `Jantan · Garut · Kandang 1 · A1` (disusun server dari master); `meta`: `last_weight_g`, `pen_id`, `block_id`. `page.total` mengikuti `q`/`pen_id`; untuk `Menampilkan 9 dari 114` respons juga memuat `summary.available_total` (tanpa saringan) ⚠. Urut kandang, blok, eartag.

```json
{ "data": [ { "id": "0193…b1", "label": "DMB-0021", "sublabel": "Jantan · Garut · Kandang 1 · A1", "disabled": false,
              "meta": { "last_weight_g": 42000, "pen_id": "0193…n1", "block_id": "0193…o1" } } ],
  "page": { "next_cursor": null, "has_more": false, "total": 9 }, "summary": { "available_total": 114 } }
```

**`GET /v1/lookups/receivable-slaughter-batches`** — batch potong siap diterima

Batch `completed` yang masih punya karkas `fresh`. `label` = `POTONG-2026-11-0004`; `sublabel` = `2 karkas · potong 13 Nov 2026`; `meta`: `slaughter_date`, `carcass_count`, `total_weight_g`. Sumber data yang sama dengan `summary.pending_batches` §5.10; dipakai titik masuk lain (mis. Beranda Tim Cold Storage).

**`GET /v1/lookups/warehouses`** — gudang

Query `type` (`warehouse_type`). `label` = `Chiller 1`; `sublabel` = `CHL-1 · Chiller · 4 lokasi`; `meta`: `code`, `type`, `location_count`.

**`GET /v1/lookups/storage-locations`** — lokasi/rak

| Query | Aturan |
|---|---|
| `warehouse_id` | opsional; tanpa nilai = semua gudang (sheet Pindah menampilkan lintas gudang) |
| `exclude_location_id` | lokasi saat ini tidak ditampilkan (sheet A) |
| `q` | kode lokasi / nama gudang |

`label` = `R1-B`; `sublabel` = `Chiller 1`; `meta`: `warehouse_id`, `zone_name`, `stock_weight_g`, `capacity_weight_g` (→ `43,4 / 125 kg` atau `kosong`; bantuan `R2-B kosong · kapasitas 125 kg.`). Lokasi nonaktif tidak dikirim. Urut gudang, kode.

**`GET /v1/lookups/product-types`** — jenis produk

| Query | Aturan |
|---|---|
| `q` | nama / kode |
| `category` | ⚠ opsional, nilai dari master (mis. menyaring bawaan `Karkas Domba` pada AFMS-409) |

`label` = `Kaki Domba`; `sublabel` = `PRD-KKI · By-product`; `meta`: `code`, `category_name`, `unit`, `shelf_life_days` (→ sufiks isian *Jumlah* dan bantuan `Kosongkan kedaluwarsa untuk otomatis: 13 Des 2026 (masa simpan 30 hari).`), `is_default_carcass_product` ⚠.

## 6. Asumsi & pertanyaan

Keputusan yang tidak dinyatakan spesifikasi layar (semua ⚠):

| # | Topik | Keputusan di dokumen ini | Perlu konfirmasi |
|---|---|---|---|
| 1 | Izin tulis | `slaughter.manage` dan `inventory.manage` sebagai izin aksi tulis; `cold-storage` = `slaughter.view`, `carcass.view`, `inventory.view`, `inventory.manage` | Daftar izin resmi `cold-storage` (RBAC.md: “tidak didefinisikan”) |
| 2 | Tombol `Terima ke Cold Storage` di AFMS-403 | hanya untuk `inventory.manage`; `farm-manager` (pengelola batch) tidak melihatnya karena ia lihat-saja di Cold Storage | Apakah Farm Manager boleh menerima dari layar batch? |
| 3 | HPP / Nilai stok 💰 | dibuka oleh `finance.view` **atau** `inventory.manage`; `farm-manager` tidak menerima (padahal artboard `Detail-Produk-Manajer` menggambar isi yang sama) | Siapa yang boleh melihat HPP & nilai stok? |
| 4 | HPP stok dari karkas | dihitung server (HPP ternak + biaya pemotongan), rumus belum ada; HPP hasil proses dialokasikan proporsional berat | Rumus HPP karkas & alokasi hasil proses |
| 5 | Status `carcass_recorded` | = semua ternak batch sudah diisi tetapi batch belum diselesaikan | Makna persis `Karkas Tercatat` vs `Dipotong` |
| 6 | Saat ternak “keluar” | pada pengisian bobot (bukan saat batch selesai); `Edit` bobot ikut memperbarui Ternak Keluar | Benar per ekor saat diisi? |
| 7 | Ternak sakit/karantina | boleh dijadwalkan bila alasan `Sakit` | Aturan kelayakan ternak untuk tiap alasan |
| 8 | Batalkan batch | endpoint `cancel` dengan `reason` opsional; dialog tidak digambar | Copy dialog & apakah alasan wajib |
| 9 | Validasi bobot | karkas ≤ hidup ditolak; bobot janggal → `warnings` (`weight_unusual`), ambang di konfigurasi | Batas & ambang resmi |
| 10 | Syarat penerimaan | batch harus `completed` (rinci 08 §Alur), walau contoh prototipe menampilkan batch 2/6 di kartu menunggu | Boleh menerima sebelum batch selesai? |
| 11 | Kapasitas lokasi | tidak memblokir; hanya `warnings` `location_over_capacity` | Blokir atau peringatan? |
| 12 | Stok tanpa lokasi | dihitung di ringkasan farm, tidak di gudang mana pun | Apakah ikut `Stok saat ini`/utilisasi? |
| 13 | Prioritas status stok | `out_of_stock` > `expired` > `reserved` > `near_expiry` > `available`; chip kondisi memakai aturan tanggal/berat, bukan status | Status untuk stok dipesan yang juga hampir kedaluwarsa |
| 14 | `Dipesan` | ditentukan modul Penjualan (sales order aktif); stok `reserved` tidak dapat diproses; pindah & penyesuaian tetap boleh | Kapan stok menjadi/berhenti `Dipesan`; reservasi sebagian? |
| 15 | Proses sebagian | `qty` bahan tidak berubah; karkas sumber langsung `processed`; kedaluwarsa hasil = tanggal proses + masa simpan produk hasil | Aturan `qty` & kedaluwarsa hasil |
| 16 | Penyesuaian & keuangan | tidak memposting biaya/selisih persediaan | Perlu jurnal susut/rusak? |
| 17 | `Jumlah total` | penjumlahan `qty` lintas satuan tanpa `unit` (meniru prototipe) | Tetap dijumlah lintas satuan? |
| 18 | Satuan `pack` | bantuan layar menyebut `pcs, set, pack, atau ekor karkas`; konvensi §2 hanya memuat `paket` | Tambah `pack` ke daftar `unit` konvensi, atau samakan dengan `paket`? |
| 19 | `sort` bernama & `meta` lookup | `sort` bernilai `fefo` / `fifo` / `newest` dan objek `meta` pada lookup menyimpang tipis dari §5/§10 konvensi | Setujui perluasan konvensi |
| 20 | Karkas `rejected` | tidak ada aksi di HP; dianggap *web-only* | Siapa & di mana menandai Reject? |
| 21 | Label mutasi kartu stok | hanya `Penerimaan` yang ada di spesifikasi; label lain usulan | Copy resmi tiap jenis mutasi |
| 22 | Pesan galat bertanda ⚠ | kalimat baru bergaya spesifikasi untuk kasus yang tidak digambar | Tinjau copy |
