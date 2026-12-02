# DATA-MODEL.md — Model data AFMS API

Katalog tabel PostgreSQL per modul. **DDL lengkap** baru ada untuk tabel inti dan modul acuan Biaya (`migrations/0001_core.sql`); tabel modul lain ditulis saat modulnya diimplementasikan, dengan kolom diturunkan dari bagian **Skema** di `endpoints/NN-*.md` (skema respons adalah sumber kebenaran bentuk data).

## Konvensi

| Hal | Aturan |
|---|---|
| Kunci utama | `id uuid` — UUID v7 dibuat aplikasi (`platform/id`) |
| Lingkup | setiap tabel bisnis punya `farm_id uuid NOT NULL`; semua query memfilternya; indeks diawali `farm_id` |
| Nomor dokumen | `number text`, unik per `(farm_id, number)`, dari `document_sequences` |
| Uang | `bigint` rupiah · kolom berakhiran `_amount` / `_price` |
| Bobot | `bigint` gram · kolom berakhiran `_weight_g` |
| Kuantitas lain | `numeric(14,3)` + kolom `unit` |
| Tanggal / waktu | `date` untuk tanggal kalender farm · `timestamptz` untuk kejadian |
| Enum | `text` + `CHECK`, nilai sama dengan enum API |
| Konkurensi | `version integer` pada tabel yang bisa di-`PATCH` |
| Hapus | tidak ada hapus fisik untuk transaksi; pakai status (`void`, `cancelled`) atau `deleted_at` + `deleted_reason` |
| Jejak | `created_by`, `created_at`, `updated_at`; perubahan dicatat di `audit_log` |

## Tabel inti (DDL: `migrations/0001_core.sql`)

`farms` · `users` · `roles` · `role_permissions` · `farm_members` · `sessions` · `login_attempts` · `idempotency_keys` · `document_sequences` · `accounting_periods` · `audit_log` · `outbox` · `uploads`

## Tabel per modul

| Modul | Tabel utama | Relasi & catatan |
|---|---|---|
| **Ternak** | `breeds`, `livestock`, `livestock_documents` | `livestock.eartag` unik per farm; `pen_id`, `block_id`, `partner_id`; `status` (aktif, sakit, karantina, keluar, mati); `last_weight_g`, `last_weighed_at` didenormalisasi dari `weighings` |
| | `livestock_intakes` | satu baris per ternak masuk; membuat `livestock` |
| | `weighings` | `livestock_id`, `weight_g`, `weighed_at`; koreksi = baris baru + `corrects_id` + `correction_reason` (riwayat tidak ditimpa); `kind` (rutin, timbang jual) |
| | `health_records`, `quarantines` | episode karantina: `origin_block_id`, `ended_at`, `end_action`; mengakhiri membuat `transfers` |
| | `livestock_exits` | `source` (penjualan, pemotongan, kematian, hibah, pindah farm, lainnya) + rujukan dokumen sumber; nomor `KELUAR-…` |
| | `mortalities` | nomor `MATI-…`; `status` (dilaporkan, disetujui); nilai kerugian 💰 |
| **Kandang** | `pens`, `blocks` | `blocks.code` unik per farm (isi QR); kapasitas; status dihitung dari isi |
| | `transfers`, `transfer_items` | nomor `MUTASI-…`; jenis (kandang, blok, hewan); asal/tujuan |
| | `handovers`, `handover_counts` | nomor `SERAH-TERIMA-…`; hitungan per blok; selisih → `SELISIH-…` |
| **Stok** | `stock_categories`, `stock_items`, `suppliers` | `min_qty`; `last_price` 💰 |
| | `stock_movements` | buku besar stok: `kind` (pembelian, pemakaian, pakan, penyesuaian, hapus), `qty` bertanda, `unit_price` 💰, rujukan sumber; **saldo tidak boleh minus** (diperiksa dalam transaksi dengan kunci baris item) |
| | `stock_purchases`, `stock_purchase_items` | status bayar; memposting `expenses` (sumber sistem) |
| | `feedings`, `feeding_items` | nomor `PAKAN-…`; per kandang; hapus baris dengan alasan mengembalikan stok |
| **Tim kandang** | `positions`, `employees`, `employee_placements` | penempatan (kandang, blok, shift) berhistori; `employees.user_id` opsional |
| | `task_templates`, `tasks`, `task_assignees`, `task_events` | nomor `TUGAS-…`; `task_events` = riwayat status |
| | `employee_transfers` | jenis dihitung server dari selisih asal–tujuan |
| | `performance_scores`, `performance_notes` | per (ABK, bulan); catatan manajer |
| | `payrolls`, `payroll_lines` | per (ABK, bulan); status draft → disetujui → dibayar; dibuat di web |
| **Pemotongan** | `slaughter_batches`, `slaughter_batch_items` | nomor `POTONG-…`; bobot hidup & bobot karkas per ekor |
| | `carcasses` | nomor `KARKAS-…`; status fresh → tersimpan → diproses / terkirim / reject |
| **Gudang** | `warehouses`, `storage_locations` | tipe (cold storage, chiller, freezer); kapasitas gram |
| | `product_types`, `product_stocks` | nomor stok `No. 000NN`; `expires_on`; urut FEFO; HPP 💰 |
| | `product_movements` | terima, pindah, penyesuaian, proses, keluar |
| | `cold_storage_receipts` | dari batch atau manual |
| **Penjualan** | `customers` | jenis; nonaktif (tidak dihapus bila punya transaksi) |
| | `sales_orders`, `sales_order_items`, `sales_order_fees` | nomor `SO-…`; item bertipe ternak / produk berat / produk satuan / karkas / jasa / paket; `idempotency` submit |
| | `weigh_notes`, `weigh_note_items` | nomor `NT-…` |
| | `invoices`, `invoice_items` | nomor `INV-…`; `total_amount`, `paid_amount`; status dihitung dari pembayaran & jatuh tempo |
| | `receipts` | nomor `KW-…`; DP / lunas |
| | `payments` | nomor `BAYAR-…`; metode; `proof_upload_id`; kelebihan bayar |
| | `delivery_notes`, `delivery_note_items` | nomor `SJ-…` |
| | `shipments`, `shipment_receipts` | nomor `KIRIM-…`; penerima; selisih per item |
| **Keuangan** | `expense_categories`, `expenses` | DDL sudah ada; `source` manual / sistem |
| | `revenues` | terposting otomatis dari invoice |
| | `partners`, `partner_contracts`, `partner_ledger_entries` | nomor `KTR-…`; hanya baca dari mobile |
| **Umum** | `notifications`, `notification_reads` | `required_permission` untuk penyaringan; teks tanpa rupiah bagi yang tak berizin |
| | `report_definitions` | katalog laporan + izin |

Profitabilitas, ringkasan beranda, dan angka `summary` daftar **tidak disimpan** — dihitung query (atau *materialized view* bila lambat).

## Invarian yang dijaga di database

- `UNIQUE (farm_id, number)` pada setiap tabel dokumen; `UNIQUE (farm_id, eartag)` pada `livestock`.
- `CHECK (amount > 0)` pada transaksi uang; `CHECK` nilai enum.
- Saldo stok dan stok produk tidak boleh negatif: diperiksa aplikasi dalam transaksi `SERIALIZABLE` atau dengan `SELECT … FOR UPDATE` pada baris induk.
- Satu ternak hanya boleh berada di satu sales order aktif, satu batch potong aktif, dan satu episode karantina aktif (indeks unik parsial).
- Mutasi bertanggal di periode `closed` ditolak di service (`period_closed`); `accounting_periods` dikunci `FOR SHARE` selama transaksi.
