# 05 · Penjualan — Customer, Sales Order, Nota Timbang, Invoice, Kwitansi, Surat Jalan, Pembayaran, Pengiriman, Jasa & Pupuk

Mengikuti `../API-CONVENTIONS.md` (amplop, galat, idempotensi, izin, lookup). Dokumen ini hanya menulis hal yang spesifik modul. Sumber kebutuhan: `docs/spec/rinci/09-penjualan-order.md`, `10-penjualan-tagihan-kirim.md`, `15-desain-pelengkap.md` §P-02/§P-11, `screens/29…36`.

## 1. Cakupan

| ID | Layar | Endpoint utama |
|---|---|---|
| AFMS-501 | Customer (daftar) | `GET /v1/customers` |
| AFMS-502 | Detail Customer (+4 tab riwayat) | `GET /v1/customers/{id}` + `…/invoices`, `…/sales-orders`, `…/payments`, `…/shipments` |
| AFMS-503 | Tambah / Ubah Customer | `POST /v1/customers`, `PATCH /v1/customers/{id}` |
| AFMS-504 | Sales Order (daftar) | `GET /v1/sales-orders` |
| AFMS-505 | Buat Sales Order (wizard 4 langkah, sheet sumber item, P-11) | `POST /v1/sales-orders`, `POST …/preview`, `PATCH …/{id}`, `GET …/item-sources/*`, `GET /v1/services/catalog` |
| AFMS-506 | Detail Sales Order | `GET /v1/sales-orders/{id}`, `POST …/propose`, `…/submit`, `…/complete` |
| AFMS-507 / 508 | Nota Timbang (daftar / detail) | `GET /v1/weigh-notes`, `GET /v1/weigh-notes/{id}` |
| AFMS-509 / 510 | Invoice (daftar / detail) | `GET /v1/invoices`, `GET /v1/invoices/{id}` |
| AFMS-511 / 512 | Kwitansi (daftar / detail) | `GET /v1/receipts`, `GET /v1/receipts/{id}` |
| AFMS-513 / 514 / 515 | Surat Jalan (daftar / buat / detail) | `GET|POST /v1/delivery-notes`, `GET …/prefill`, `GET …/{id}`, `POST …/{id}/depart` |
| AFMS-516 / 517 / 518 | Pembayaran (daftar / catat / detail) | `GET|POST /v1/payments`, `GET /v1/payments/{id}` |
| AFMS-519 / 520 | Pengiriman (daftar + KPI / detail) | `GET /v1/shipments`, `GET …/{id}`, `POST …/{id}/depart`, `…/receive`, `…/complete` |
| AFMS-521 | Jasa Aqiqah & Pupuk | `GET /v1/services` |
| P-02 | Pemilih customer, pemilih invoice, metode bayar | `GET /v1/lookups/customers`, `…/open-invoices`, `…/payment-methods` |

**Di luar cakupan (web-only, tidak didesain):** batal/void SO, invoice, nota timbang, kwitansi, pembayaran, surat jalan, pengiriman; hapus draft; ubah surat jalan; ubah/revisi invoice; hapus customer; lampiran rincian biaya mobil chiller; input bobot nota timbang draft lama; tindak lanjut `SELISIH-…`. Status hasil aksi web (`cancelled`, `void`) tetap **dibaca** oleh endpoint di sini.

PDF (`Lihat PDF`, `Lihat Kwitansi (PDF)`) memakai `GET /v1/documents/{type}/{id}` (dok. `01`), dengan `type` ∈ `weigh_note` \| `invoice` \| `receipt` \| `delivery_note`. Unggah bukti bayar memakai `POST /v1/uploads` (`purpose=payment_proof`).

## 2. Indeks endpoint

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/customers` | `customer.view` | AFMS-501 | `customer.List` | |
| POST | `/v1/customers` | `customer.manage` | AFMS-503 | `customer.Create` | 🔁 |
| GET | `/v1/customers/{id}` | `customer.view` | AFMS-502 | `customer.Get` | |
| PATCH | `/v1/customers/{id}` | `customer.manage` | AFMS-503 | `customer.Update` | |
| GET | `/v1/customers/{id}/invoices` | `customer.view` | AFMS-502 | `customer.ListInvoices` | |
| GET | `/v1/customers/{id}/sales-orders` | `customer.view` | AFMS-502 | `customer.ListSalesOrders` | |
| GET | `/v1/customers/{id}/payments` | `customer.view` | AFMS-502 | `customer.ListPayments` | |
| GET | `/v1/customers/{id}/shipments` | `customer.view` | AFMS-502 | `customer.ListShipments` | |
| GET | `/v1/sales-orders` | `sales.view` | AFMS-504 | `salesorder.List` | |
| POST | `/v1/sales-orders` | `sales.manage` | AFMS-505 | `salesorder.Create` | 🔁 |
| POST | `/v1/sales-orders/preview` | `sales.manage` | AFMS-505 | `salesorder.Preview` | |
| GET | `/v1/sales-orders/item-sources/livestock` | `sales.manage` | AFMS-505 | `salesorder.ListLivestockSources` | |
| GET | `/v1/sales-orders/item-sources/products` | `sales.manage` | AFMS-505 | `salesorder.ListProductSources` | |
| GET | `/v1/sales-orders/item-sources/carcasses` | `sales.manage` | AFMS-505 (P-11) | `salesorder.ListCarcassSources` | |
| GET | `/v1/sales-orders/{id}` | `sales.view` | AFMS-506 | `salesorder.Get` | |
| PATCH | `/v1/sales-orders/{id}` | `sales.manage` | AFMS-505 | `salesorder.Update` | |
| POST | `/v1/sales-orders/{id}/propose` | `sales.manage` | AFMS-506 | `salesorder.Propose` | 🔁 |
| POST | `/v1/sales-orders/{id}/submit` | `sales.manage` | AFMS-506 | `salesorder.Submit` | 🔁 |
| POST | `/v1/sales-orders/{id}/complete` | `sales.manage` | AFMS-506 | `salesorder.Complete` | 🔁 |
| GET | `/v1/weigh-notes` | `sales.view` | AFMS-507 | `weighnote.List` | |
| GET | `/v1/weigh-notes/{id}` | `sales.view` | AFMS-508 | `weighnote.Get` | |
| GET | `/v1/invoices` | `invoice.view` | AFMS-509 | `invoice.List` | |
| GET | `/v1/invoices/{id}` | `invoice.view` | AFMS-510 | `invoice.Get` | |
| GET | `/v1/receipts` | `payment.view` | AFMS-511 | `receipt.List` | |
| GET | `/v1/receipts/{id}` | `payment.view` | AFMS-512 | `receipt.Get` | |
| GET | `/v1/delivery-notes` | `sales.view` | AFMS-513 | `deliverynote.List` | |
| POST | `/v1/delivery-notes` | `sales.manage` | AFMS-514 | `deliverynote.Create` | 🔁 |
| GET | `/v1/delivery-notes/prefill` | `sales.manage` | AFMS-514 | `deliverynote.Prefill` | |
| GET | `/v1/delivery-notes/{id}` | `sales.view` | AFMS-515 | `deliverynote.Get` | |
| POST | `/v1/delivery-notes/{id}/depart` | `shipment.manage` | AFMS-515 | `deliverynote.Depart` | 🔁 |
| GET | `/v1/payments` | `payment.view` | AFMS-516 | `payment.List` | |
| POST | `/v1/payments` | `payment.manage` | AFMS-517 | `payment.Create` | 🔁 |
| GET | `/v1/payments/{id}` | `payment.view` | AFMS-518 | `payment.Get` | |
| GET | `/v1/shipments` | `shipment.view` | AFMS-519 | `shipment.List` | |
| GET | `/v1/shipments/{id}` | `shipment.view` | AFMS-520 | `shipment.Get` | |
| POST | `/v1/shipments/{id}/depart` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Depart` | 🔁 |
| POST | `/v1/shipments/{id}/receive` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Receive` | 🔁 |
| POST | `/v1/shipments/{id}/complete` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Complete` | 🔁 |
| GET | `/v1/services` | `sales.view` | AFMS-521 | `service.ListOrders` | |
| GET | `/v1/services/catalog` | `sales.manage` | AFMS-505 | `service.ListCatalog` | |
| GET | `/v1/lookups/customers` | `customer.view` | AFMS-505, AFMS-514, saringan daftar (P-02) | `lookup.Customers` | |
| GET | `/v1/lookups/open-invoices` | `invoice.view` | AFMS-517 | `lookup.OpenInvoices` | |
| GET | `/v1/lookups/payment-methods` | `payment.view` | AFMS-516, AFMS-517 | `lookup.PaymentMethods` | |

**43 endpoint.** Router harus mendaftarkan path statis (`preview`, `item-sources/*`, `prefill`, `catalog`) sebelum pola `{id}`.

### 2.1 Izin, peran, dan field uang 💰

Izin dihitung dari `permissions[]` (tidak ada pengecekan nama peran di server). Pemetaan yang **diasumsikan** untuk peran yang belum didefinisikan `RBAC.md` §2 (⚠ lihat §7 A-1):

| Peran | Izin modul ini | Akibat |
|---|---|---|
| `finance`, `super-admin` | `customer.*`, `sales.*`, `invoice.*`, `payment.*`, `shipment.*`, `finance.*` / `*` | kelola penuh, semua field 💰 |
| `management` ⚠ | `customer.view`, `sales.view`, `invoice.view`, `payment.view`, `shipment.view`, `finance.view` | semua `GET` + field 💰; semua `POST`/`PATCH` → `403 forbidden`; `allowed_actions` selalu `[]` |
| `farm-manager` | `customer.view` saja | hanya `GET /v1/customers*`; baris riwayat `can_open: false`; field 💰 dihilangkan (⚠ A-2) |
| `cold-storage` ⚠ | `shipment.view`, `shipment.manage` (+ `inventory.*`) | hanya `/v1/shipments*`; tidak ada field 💰; rujukan dokumen `can_open: false` |
| `abk` | — | seluruh modul `403 forbidden` |

Aturan 💰 modul ini:

1. Field bertanda 💰 hanya dikirim bila pengguna punya **`finance.view`**. Tanpa izin itu field dihilangkan dari JSON (bukan `null`), termasuk di `summary`, baris riwayat, dan lookup.
2. `sort` atau saringan yang memakai field 💰 (mis. `sort=-receivable_amount`) tanpa `finance.view` → `403 forbidden` (urutan tidak boleh membocorkan nilai).
3. Objek pengiriman (`Shipment*`) **tidak punya field uang sama sekali** — yang diterima `cold-storage` identik dengan peran lain kecuali flag `can_open`.
4. `allowed_actions` = izin × status × aturan bisnis. Aplikasi menampilkan tombol/FAB hanya dari daftar ini (per objek) atau dari izin `*.manage` (FAB daftar).

### 2.2 Rujukan dokumen (`DocRef`) dan flag tautan

Setiap tautan ke dokumen lain memakai objek `DocRef`. `can_open` = pengguna punya izin lihat dokumen sasaran:

| Sasaran | Izin pembuka | Layar tujuan |
|---|---|---|
| customer | `customer.view` | AFMS-502 |
| sales order | `sales.view` | AFMS-506 |
| nota timbang | `sales.view` | AFMS-508 |
| invoice | `invoice.view` | AFMS-510 |
| kwitansi | `payment.view` | AFMS-512 |
| surat jalan | `sales.view` | AFMS-515 |
| pembayaran | `payment.view` | AFMS-518 |
| pengiriman | `shipment.view` | AFMS-520 |
| ternak (eartag) | `livestock.view` | AFMS-102 |

Bila `can_open: false`, server hanya mengirim `number` + `can_open` (tanpa `id`, tanpa `status`) — aplikasi menampilkan teks biasa tanpa chevron. Inilah yang membuat `farm-manager` tidak bisa membuka riwayat customer dan `cold-storage` tidak bisa membuka SJ/invoice/SO dari Detail Pengiriman.

## 3. Enum

Label Indonesia hanya untuk padanan; API tidak mengirim label.

**`customer_type`** — `retail` Retail · `reseller` Reseller · `institution` Instansi · `partner` Partner · `corporate` Corporate · `other` Lainnya.

**`sales_order_status`**

| Nilai | Label | Kunci prototipe |
|---|---|---|
| `draft` | Draft | `draft` |
| `proposed` | Diajukan | `diajukan` |
| `processing` | Diproses | `diproses` |
| `shipped` | Dikirim | `dikirim` |
| `completed` | Selesai | `selesai` |
| `cancelled` | Dibatalkan | `batal` |

**`sale_type`** (jenis penjualan, dihitung server) — `live_animal` Hewan Hidup · `meat_cut` Daging Potong · `carcass` Karkas · `aqiqah_service` Jasa Potong Aqiqah · `fertilizer` Pupuk Kandang (Kohe) ⚠ · `mixed` Campuran.

**`price_basis`** — `per_kg` Per Kg · `per_head` Per Ekor · `package` Paket.

**`item_type`** (baris SO/invoice)

| Nilai | Sumber di sheet `Tambah Item dari` | Mengurangi stok |
|---|---|---|
| `livestock` | Hewan Hidup | ternak keluar |
| `product_weight` | Daging Potong / Produk Cold Storage (stok berbobot) | ya (gram) |
| `product_unit` | Produk Cold Storage satuan (kepala, kaki) | ya (qty) |
| `carcass` | Karkas (P-11) | ya (utuh) |
| `service` | Jasa Aqiqah & Pupuk | tidak |
| `custom` | Paket / Lainnya (P-11) | tidak |

**`service_kind`** — `aqiqah` Jasa Potong Aqiqah · `fertilizer` Pupuk Kandang (Kohe). **Satuan tidak melekat pada jenis** (Des 2026): tiap jasa punya `unit` teks bebas (≤ 20, mis. `ekor`, `karung`, `plastik PE`) yang diatur di Master Data `sales-services` (`07` §6.2.1). Klien menampilkan `unit` dari server apa adanya dan tidak menulis `karung`/`ekor` sendiri.

**`extra_cost_kind`** — `shipping` Ongkir · `chiller` Biaya chiller · `driver` Biaya driver · `driver_overtime` Biaya driver di luar jam kerja · `other` Biaya lainnya. **Nama ini satu-satunya**: layar, PDF invoice, dan pesan server memakainya persis sama (sumber di server: `internal/platform/salesfee`). Bila `note` terisi, keterangannya ditulis dalam kurung sesudah nama — di layar **dan** di PDF, mis. `Biaya lainnya (e-toll)`; urutan baris = urutan daftar ini.

**`completion_state`** (langkah 6 *Alur Dokumen*) — `no_invoice` · `invoice_unpaid` · `not_delivered` ⚠ · `ready` · `completed` · `cancelled`.

**`weigh_note_status`** — `draft` Draft · `completed` Selesai · `cancelled` Dibatalkan.

**`invoice_status`**

| Nilai | Label | Kunci prototipe | Catatan |
|---|---|---|---|
| `unpaid` | Belum Lunas | `belum` | belum ada pembayaran, belum lewat tempo |
| `partially_paid` | Dibayar Sebagian | `sebagian` | ada pembayaran, belum lewat tempo |
| `overdue` | Jatuh Tempo | `telat` | **turunan**: sisa > 0 dan `due_date` < hari ini (Asia/Jakarta) |
| `paid` | Lunas | `lunas` | |
| `cancelled` | Dibatalkan | `batal` | web-only |

**`receipt_status`** — `down_payment` DP (`dp`) · `paid` Lunas (`lunas`) · `cancelled` Dibatalkan (`batal`/void) · `unpaid` Belum Lunas (`belum`) — `unpaid` **hanya** pada kwitansi lama (`kind = auto_from_sales_order`) yang belum dirapikan; kwitansi baru tidak pernah `unpaid`.

**`receipt_kind`** — `payment` Dari pembayaran · `auto_from_sales_order` Otomatis dari sales order (**lama**, tidak diterbitkan lagi).

**Aturan kwitansi (keputusan produk Des 2026, menggantikan "kwitansi otomatis dari sales order").** Kwitansi = bukti uang diterima: **terbit hanya saat pembayaran dicatat**, **satu kwitansi per pembayaran**, `amount` = nominal pembayaran itu, `date` = `payment_date`. Status ditetapkan saat terbit dan tidak berubah oleh pembayaran berikutnya: pembayaran `partial` → `down_payment`; `full` / `overpaid` → `paid`; pembayaran di-void (web), kwitansi di-void, atau invoice batal → `cancelled`. Submit sales order **tidak** lagi membuat kwitansi. Kwitansi lama (`auto_from_sales_order`, nominal = total invoice, bisa terbit sebelum dibayar) dirapikan sekali lewat perintah server `fix-receipts` (pratinjau → commit): ditautkan ke pembayaran bila cocok persis (satu pembayaran, nominal sama), selain itu dibatalkan dengan alasan dan diganti kwitansi per pembayaran.

**`delivery_note_status`** — `issued` Terbit · `void` Void. **`delivery_note_type`** — `live_animal` Hewan Hidup · `meat_product` Daging / Produk.

**`shipment_status`**

| Nilai | Label | Kunci prototipe | Aksi berikutnya |
|---|---|---|---|
| `not_departed` | Belum Berangkat | `belum` | `depart` |
| `in_transit` | Dalam Perjalanan | `jalan` | `receive` |
| `received` | Diterima Customer | `diterima` | `complete` |
| `completed` | Selesai (pil `Closed` di tab riwayat customer) | `selesai` | — |
| `cancelled` | Dibatalkan | — | web-only |

**`payment_method`** — `cash` Tunai · `transfer` Transfer Bank · `qris` QRIS · `giro` Giro/Cek · `other` Lainnya.

**`payment_status`** — `posted` (tanpa lencana) · `void` Dibatalkan.

**`payment_outcome`** — `full` Pelunasan · `partial` Pembayaran sebagian · `overpaid` Kelebihan bayar.

**`carcass_sale_status`** — `fresh` Fresh · `stored` Tersimpan.

**`receive_mode`** — `per_item` Per item · `total_only` Total saja.

## 4. Skema

Tipe mengikuti konvensi §2: `uuid`, `date`, `datetime`, `money` (int64 rupiah), `gram` (int64), `qty` (string desimal). 💰 = hanya dengan `finance.view`.

### 4.1 `DocRef`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | uuid | dihilangkan bila `can_open: false` |
| `number` | string | nomor dokumen (atau nama, untuk customer: field `name`) |
| `status` | string | status dokumen sasaran (enum sesuai jenisnya); dihilangkan bila `can_open: false` |
| `can_open` | bool | lihat §2.2 |

`CustomerRef` = `{ id, name, can_open }`. `UserRef` = `{ id, name }`.

### 4.2 `Customer` (butir daftar) dan `CustomerDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | uuid | |
| `name` | string | |
| `type` | `customer_type` | |
| `company` | string \| null | perusahaan / instansi |
| `phone` | string \| null | Nomor HP, apa adanya |
| `whatsapp` | string \| null | |
| `is_active` | bool | `false` → pil `Nonaktif` |
| `receivable_amount` 💰 | money | piutang berjalan (0 → `Tidak ada piutang`) |

`CustomerDetail` = `Customer` +

| Field | Tipe | Keterangan |
|---|---|---|
| `email`, `tax_id`, `address`, `note` | string \| null | `tax_id` = NPWP |
| `total_purchase_amount` 💰 | money | total invoice terbit (tidak termasuk dibatalkan) |
| `issued_invoice_count` | int | `3 invoice terbit` |
| `total_paid_amount` 💰 | money | |
| `overdue_amount` 💰 | money | 0 → `Tidak ada yang jatuh tempo` |
| `average_order_amount` 💰 | money \| null | `Rata-rata order` |
| `last_purchase_date` | date \| null | `Pembelian terakhir` |
| `version` | int | untuk `PATCH` |
| `allowed_actions` | string[] | `edit`, `create_sales_order` |

### 4.3 `SalesOrderItem`

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | uuid | |
| `type` | `item_type` | |
| `title` | string | eartag / nama produk / nomor karkas / nama jasa / deskripsi (cuplikan saat simpan) |
| `subtitle` | string \| null | cuplikan keterangan, mis. `Jantan Muda · Garut · Kandang 2` |
| `livestock` | `{id, eartag, can_open}` \| null | hanya `livestock` |
| `stock_id` / `product_id` / `carcass_id` / `service_id` | uuid \| null | rujukan sumber sesuai `type` |
| `qty` | qty | ternak & karkas selalu `"1"` |
| `unit` | string | `ekor` \| `kg` \| `pcs` \| `set` \| `paket` \| teks bebas (`custom`, dan `service` = satuan di master jasa, mis. `karung`, `plastik PE`) |
| `weight_g` | gram \| null | bobot transaksi (ternak), berat (produk berat, karkas); `null` untuk satuan/jasa/custom |
| `last_weight_g` | gram \| null | bobot terakhir ternak saat disimpan |
| `is_weight_overridden` | bool | `weight_g` ≠ `last_weight_g` → dicatat sebagai Timbang Jual saat submit |
| `price_unit` | string | penyebut harga: `kg` \| `ekor` \| `paket` \| `pcs` \| `set` \| `karung` \| … |
| `unit_price` 💰 | money | harga efektif (diisi → harga induk → harga bawaan) |
| `price_source` | string | `item` \| `header` \| `default` |
| `subtotal_amount` 💰 | money | dihitung server |
| `expires_on` | date \| null | produk cold storage |

### 4.4 `SalesOrder` (butir daftar) dan `SalesOrderDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | uuid, string | `SO-YYYY-MM-NNNN` |
| `status` | `sales_order_status` | |
| `customer` | `CustomerRef` | |
| `order_date` | date | |
| `sale_type` | `sale_type` | |
| `total_qty` | qty | jumlah ekor / qty |
| `qty_unit` | string \| null | `ekor` bila semua baris berekor; `null` → aplikasi menulis `qty` |
| `total_weight_g` | gram | 0 → bobot disembunyikan |
| `total_amount` 💰 | money | |
| `has_documents` | bool | `true` → `Nota timbang, invoice, dan kwitansi sudah dibuat` (teks prototipe; sejak aturan kwitansi per pembayaran, kwitansi baru ada setelah pembayaran pertama — ⚠ teks perlu disesuaikan desain) |

`SalesOrderDetail` = di atas +

| Field | Tipe | Keterangan |
|---|---|---|
| `price_basis` | `price_basis` | |
| `base_price` 💰 | money \| null | harga induk langkah 1 |
| `customer_po`, `note` | string \| null | |
| `sales_batch_number` | string \| null | `Batch penjualan` ⚠ A-12 |
| `has_weight_override` | bool | sub `bobot saat transaksi` pada strip |
| `items` | `SalesOrderItem[]` | |
| `subtotal_amount` 💰 | money | `Subtotal produk` |
| `extra_costs` 💰 | `[{kind, amount, note}]` | hanya biaya > 0, urutan enum |
| `submitted_at` | datetime \| null | banner `Dokumen dibuat otomatis pada …` |
| `cancelled_at` | datetime \| null | |
| `document_flow` | objek | lihat bawah |
| `created_by` | `UserRef` | |
| `created_at`, `updated_at` | datetime | |
| `version` | int | |
| `allowed_actions` | string[] | `edit`, `propose`, `submit`, `create_delivery_note`, `complete` |

`document_flow`:

| Field | Tipe | Keterangan |
|---|---|---|
| `weigh_note` | `DocRef` + `head_count`, `total_weight_g` \| null | |
| `invoice` | `DocRef` + `total_amount` 💰 \| null | |
| `receipt` | `DocRef` + `amount` 💰 \| null | kwitansi terbaru yang tidak batal (dari pembayaran terakhir); `null` sampai ada pembayaran |
| `delivery_note` | `DocRef` + `date` \| null | |
| `shipment` | `DocRef` + `date` \| null | `number` = `KIRIM-…` (atau nomor SJ bila belum berangkat) |
| `completion_state` | `completion_state` | aplikasi memetakan ke kalimat langkah 6 |

### 4.5 `WeighNote` / `WeighNoteDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | | `NT-YYYY-MM-NNNN` |
| `status` | `weigh_note_status` | |
| `customer` | `CustomerRef` | |
| `date` | date | |
| `sales_order` | `DocRef` \| null | `null` → `tanpa SO` |
| `head_count` | int | |
| `total_weight_g` | gram \| null | `null` → `bobot belum diisi` / `—` |
| `average_weight_g` | gram \| null | |

Detail menambah: `lines[]` = `{ seq, eartag, livestock: {id, eartag, can_open} \| null, is_registered, category_name, weight_g }` (`is_registered: false` → pil `tidak terdaftar`), `customer_address`, `customer_po`, `checker_name`, `created_by`, `note`, `invoice: DocRef \| null`, `receipt: DocRef \| null`, `allowed_actions` (`view_pdf`). Nota timbang **tidak memuat field uang**.

### 4.6 `Invoice` / `InvoiceDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | | `INV-YYYY-MM-NNNN` |
| `status` | `invoice_status` | |
| `customer` | `CustomerRef` | |
| `invoice_date`, `due_date` | date | |
| `is_overdue` | bool | |
| `customer_po` | string \| null | |
| `total_amount` 💰 | money | grand total |
| `paid_amount` 💰 | money | pembayaran `posted`, maksimal = total |
| `outstanding_amount` 💰 | money | `max(0, total − terbayar)` |

Detail menambah:

| Field | Tipe | Keterangan |
|---|---|---|
| `overpaid_amount` 💰 | money | kelebihan bayar tercatat (0 bila tidak ada) |
| `term_days` | int | `Termin` |
| `overdue_days` | int | 0 bila tidak telat |
| `items` | `[{seq, title, subtitle, qty, unit, weight_g, price_unit, unit_price 💰, subtotal_amount 💰}]` | |
| `subtotal_amount` 💰 | money | |
| `extra_costs` 💰 | `[{kind, amount, note}]` | baris terpisah, mis. `Ongkir (antar ke lokasi)` = `kind` + `note` |
| `amount_in_words` 💰 | string | terbilang grand total |
| `payments` | `[{id, number, payment_date, method, reference_number, amount 💰, receipt: DocRef, can_open}]` | hanya `posted`; `receipt` = kwitansi milik pembayaran itu |
| `ship_date` | date \| null | `Tanggal kirim` |
| `ship_address` | string \| null | |
| `sale_type` | `sale_type` | |
| `sales_order`, `weigh_note`, `receipt`, `delivery_note`, `shipment` | `DocRef` \| null | `receipt` = kwitansi terbaru yang tidak batal; `null` sampai ada pembayaran |
| `issued_at` | datetime | |
| `created_by` | `UserRef` | |
| `cancellation` | `{by: UserRef, at, reason}` \| null | |
| `allowed_actions` | string[] | `view_pdf`, `record_payment` |

### 4.7 `Receipt` / `ReceiptDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | | `KW-YYYY-MM-NNNN` |
| `status` | `receipt_status` | |
| `payer_name` | string | `Telah diterima dari` |
| `date` | date | |
| `invoice` | `DocRef` | |
| `amount` 💰 | money | nominal kwitansi = nominal pembayaran yang menerbitkannya |
| `print_count` | int | `dicetak 1×` |

Detail menambah: `amount_in_words` 💰 (terbilang nominal kwitansi), `purpose` (string dibuat server: `Pembayaran sebagian Invoice INV-…` untuk pembayaran `partial`, `Pelunasan Invoice INV-…` untuk `full`/`overpaid`; kwitansi lama mis. `Pembayaran Invoice INV-2026-10-0019 (Jantan Muda)`), `payment: DocRef \| null` (pembayaran yang menerbitkan; `null` untuk kwitansi lama), `paid_amount` 💰, `outstanding_amount` 💰, `payments[]` (bentuk sama dengan invoice), `sales_order: DocRef`, `invoice_total_amount` 💰, `invoice_shipping_amount` 💰 (0 bila tak ada), `due_date`, `kind` (`receipt_kind`), `receiver: UserRef`, `allowed_actions` (`view_pdf`, `record_payment`).

### 4.8 `DeliveryNote` / `DeliveryNoteDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | | `SJ-YYYY-MM-NNNN` |
| `status` | `delivery_note_status` | |
| `type` | `delivery_note_type` | |
| `customer` | `CustomerRef` | |
| `date` | date | |
| `destination` | string | tujuan / alamat kirim |
| `destination_city` | string \| null | untuk `ke Boyolali` ⚠ A-9 |
| `driver_name`, `vehicle`, `plate_number` | string \| null | |
| `shipment_status` | `shipment_status` \| null | `null` bila void |
| `line_count` | int | |
| `total_qty` | qty | |
| `total_weight_g` | gram | |

Detail menambah: `purpose`, `origin_unit`, `destination_unit`, `note`, `void_reason`, `items[]` = `{ id, seq, source_type (livestock|product|carcass|manual), title, subtitle, qty, unit, weight_g, note, invoice_item_id }` (`invoice_item_id` `null` = baris manual), `version` (int, untuk `PATCH`), `shipment: (DocRef + departed_at, received_at) | null`, `invoice`, `sales_order: DocRef | null`, `created_by`, `allowed_actions` (`view_pdf`, `edit`, `depart`). Surat jalan **tidak memuat field uang**.

### 4.9 `Payment` / `PaymentDetail`

| Field | Tipe | Keterangan |
|---|---|---|
| `id`, `number` | | `BAYAR-YYYY-MM-NNNN` |
| `status` | `payment_status` | |
| `customer` | `CustomerRef` | |
| `payment_date` | date | |
| `method` | `payment_method` | |
| `invoice` | `DocRef` | |
| `amount` 💰 | money | nominal diterima |

Detail menambah: `amount_in_words` 💰, `bank_account`, `reference_number`, `note`, `received_by: UserRef`, `proof: {upload_id, file_name, content_type, size, url} | null` (`url` bertanda tangan ≤ 5 menit), `receipt: DocRef`, `invoice_summary` 💰 `{total_amount, paid_amount, outstanding_amount}`, `outcome` (`payment_outcome`), `overpaid_amount` 💰, `void: {reason, at, by} | null`, `allowed_actions` (`view_receipt_pdf`, `record_next_payment`).

### 4.10 `Shipment` / `ShipmentDetail` (tanpa field uang)

| Field | Tipe | Keterangan |
|---|---|---|
| `id` | uuid | 1:1 dengan surat jalan |
| `number` | string \| null | `KIRIM-YYYY-MM-NNNN`; `null` sebelum berangkat |
| `status` | `shipment_status` | |
| `delivery_note` | `DocRef` | `number` = kode kartu/app bar |
| `type` | `delivery_note_type` | |
| `customer_name` | string | teks biasa (kartu pengiriman tidak bertautan ke customer) |
| `date` | date | tanggal surat jalan |
| `destination`, `destination_city` | string | |
| `driver_name`, `vehicle`, `plate_number` | string \| null | |
| `shipped_qty` | qty | |
| `shipped_weight_g` | gram | |
| `received_qty` | qty \| null | `null` sebelum diterima |
| `received_weight_g` | gram \| null | |
| `qty_diff` | qty \| null | diterima − dikirim, bertanda (`"-1"`, `"0"`, `"1"`) |
| `weight_diff_g` | gram \| null | bertanda |
| `has_variance` | bool | |
| `allowed_actions` | string[] | `depart` \| `receive` \| `complete` (maks. satu), + `view_pdf` di detail |

Detail menambah: `items[]` = `{ id, seq, title, subtitle, unit, shipped_qty, shipped_weight_g, received_qty, received_weight_g, is_different }`, `variance: { number, qty_diff, weight_diff_g } | null` (`SELISIH-YYYY-MM-NNNN`), `invoice`, `sales_order: DocRef | null`, `departed_at`, `received_at`, `recipient_name`, `receive_note`, `created_by`, `note`.

## 5. Endpoint

Parameter daftar umum (`limit`, `cursor`, `q`, `period`, `from`, `to`, `status`, `sort`) mengikuti konvensi §5. Chip periode modul ini: `all` (bawaan) · `this_month` · `last_month` · `this_year` · `custom`. Galat umum (401/403/404/422 bentuk baku) tidak diulang.

---

### 5.1 Customer

#### `GET /v1/customers` — AFMS-501

| Query | Tipe | Wajib | Validasi / arti |
|---|---|---|---|
| `q` | string | tidak | cocok pada `name`, `company`, `phone`/`whatsapp` (tanda `-` dan spasi diabaikan di kedua sisi) |
| `type` | `customer_type` | tidak | boleh koma |
| `is_active` | bool | tidak | bawaan: semua (nonaktif tetap tampil) |
| `sort` | string | tidak | `name` (bawaan) \| `-receivable_amount` (perlu `finance.view`, selain itu `403`) |

```json
{ "data": [ { "id": "0193…", "name": "Aqiqah Berkah", "type": "corporate", "company": "PT Aqiqah Berkah Nusantara",
              "phone": "0821-3333-0001", "whatsapp": "0821-3333-0001", "is_active": true, "receivable_amount": 5600000 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 8 },
  "summary": { "customer_count": 8, "receivable_amount": 21500000 } }
```

- `summary.customer_count` dan `summary.receivable_amount` 💰 dihitung untuk **seluruh customer farm** (tidak ikut `q`/`type`) ⚠ A-10; `page.total` ikut saringan (untuk `8 customer sesuai saringan`).
- Butir daftar tidak memuat `allowed_actions`; FAB `Tambah Customer` dari izin `customer.manage`.

#### `POST /v1/customers` 🔁 — AFMS-503 · `PATCH /v1/customers/{id}`

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `name` | string | ya | 1–120 karakter setelah trim | `Nama customer wajib diisi.` |
| `type` | `customer_type` | tidak | bawaan `retail` | ⚠ `Jenis customer tidak dikenal.` |
| `company` | string \| null | tidak | ≤ 120 | ⚠ `Nama perusahaan terlalu panjang.` |
| `phone` | string \| null | tidak | ≤ 20; hanya digit, `+`, `-`, spasi | ⚠ `Nomor HP tidak valid.` |
| `whatsapp` | string \| null | tidak | sama dengan `phone` | ⚠ `Nomor WhatsApp tidak valid.` |
| `email` | string \| null | tidak | bila diisi harus alamat email sah | `Format email tidak valid.` |
| `tax_id` | string \| null | tidak | ≤ 30 | ⚠ `NPWP terlalu panjang.` |
| `is_active` | bool | tidak | bawaan `true` | |
| `address` | string \| null | tidak | ≤ 300 | ⚠ `Alamat terlalu panjang.` |
| `note` | string \| null | tidak | ≤ 500 | ⚠ `Catatan terlalu panjang.` |
| `version` | int | ya (PATCH) | | `409 stale_version` |

- `POST` → `201` + `CustomerDetail`. `PATCH` parsial → `200` + `CustomerDetail`.
- Tidak ada aturan keunikan nama/telepon (spesifikasi tidak menyebutnya) ⚠ A-11. Tidak ada `DELETE` (hapus lewat web).
- Menonaktifkan customer tidak mengubah dokumen berjalan; customer nonaktif `disabled: true` di lookup.

#### `GET /v1/customers/{id}` — AFMS-502

```json
{ "data": { "id": "0193…", "name": "Aqiqah Berkah", "type": "corporate", "company": "PT Aqiqah Berkah Nusantara",
  "phone": "0821-3333-0001", "whatsapp": "0821-3333-0001", "email": null, "tax_id": null, "address": "Jl. Contoh No. 10, Solo",
  "note": null, "is_active": true, "total_purchase_amount": 25250000, "issued_invoice_count": 3,
  "total_paid_amount": 19650000, "receivable_amount": 5600000, "overdue_amount": 5600000,
  "average_order_amount": 8416667, "last_purchase_date": "2026-10-23", "version": 4,
  "allowed_actions": ["edit", "create_sales_order"] } }
```

`allowed_actions`: `edit` (izin `customer.manage`) · `create_sales_order` (izin `sales.manage` **dan** `is_active`). `management`/`farm-manager` → `[]`.

#### Tab riwayat — `GET /v1/customers/{id}/invoices` · `/sales-orders` · `/payments` · `/shipments`

Query: `limit`, `cursor` saja. Urutan: terbaru di atas. Tanpa `summary`. Izin cukup `customer.view`; tiap baris membawa `can_open` (§2.2) dan field 💰 hanya dengan `finance.view`.

| Tab | Field baris |
|---|---|
| invoices | `id`, `number`, `status` (`invoice_status`), `invoice_date`, `due_date`, `total_amount` 💰, `outstanding_amount` 💰, `can_open` |
| sales-orders | `id`, `number`, `status`, `order_date`, `total_qty`, `qty_unit`, `total_weight_g`, `total_amount` 💰, `can_open` |
| payments | `id`, `number`, `payment_date`, `method`, `invoice_number`, `receipt_number`, `amount` 💰, `can_open` |
| shipments | `id`, `number`, `delivery_note_number`, `status`, `date`, `destination_city`, `shipped_qty`, `shipped_weight_g`, `weight_diff_g`, `can_open` |

```json
{ "data": [ { "number": "INV-2026-10-0019", "status": "overdue", "invoice_date": "2026-10-23",
              "due_date": "2026-11-06", "can_open": false } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 } }
```
(contoh untuk `farm-manager`: tanpa `id`, tanpa nominal). Tab payments hanya memuat pembayaran `posted`; tab shipments memuat status `received` dan `completed` serta yang masih berjalan.

---

### 5.2 Sales Order

#### `GET /v1/sales-orders` — AFMS-504

| Query | Tipe | Validasi / arti |
|---|---|---|
| `period`, `from`, `to` | | terhadap `order_date` |
| `status` | `sales_order_status` | boleh koma |
| `q` | string | `number`, nama customer, `customer_po` |
| `customer_id` | uuid | sheet saring |
| `sale_type` | `sale_type` | sheet saring |
| `sort` | | bawaan `-order_date,-number` |

```json
{ "data": [ { "id": "0193…", "number": "SO-2026-11-0012", "status": "draft",
              "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true },
              "order_date": "2026-11-13", "sale_type": "live_animal", "total_qty": "3", "qty_unit": "ekor",
              "total_weight_g": 120600, "total_amount": 6766500, "has_documents": false } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 46 },
  "summary": { "order_count": 46, "total_weight_g": 1842500, "total_amount": 318966500 } }
```

`summary` **ikut semua saringan** (periode, status, `q`, customer, jenis). `total_amount` 💰. Order `cancelled` ikut dihitung hanya bila chip status memilihnya secara eksplisit; pada `status` kosong order batal **tidak** dijumlahkan ke `total_weight_g`/`total_amount` ⚠ A-13.

#### Body sales order (dipakai `POST /v1/sales-orders`, `POST …/preview`, `PATCH …/{id}`)

Header:

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `intent` | string | ya (POST buat) | `save_draft` \| `propose` \| `submit`; tidak dikirim di `preview`/`PATCH` | ⚠ `Aksi simpan tidak dikenal.` |
| `customer_id` | uuid | ya | customer farm ini; untuk `propose`/`submit` harus aktif | `Customer wajib dipilih.` · nonaktif: ⚠ `Customer nonaktif tidak dapat dipakai untuk sales order baru.` |
| `order_date` | date | tidak | bawaan hari ini; tidak di periode tertutup (dicek saat `submit`) | `422 period_closed` ⚠ `Tanggal berada di periode yang sudah ditutup.` |
| `customer_po` | string \| null | tidak | ≤ 60 | ⚠ `PO customer terlalu panjang.` |
| `price_basis` | `price_basis` | tidak | bawaan `per_kg` | ⚠ `Dasar harga tidak dikenal.` |
| `base_price` | money \| null | tidak | > 0 bila diisi | ⚠ `Harga harus lebih dari 0.` |
| `note` | string \| null | tidak | ≤ 500 | ⚠ `Catatan terlalu panjang.` |
| `items` | array | ya untuk `propose`/`submit` | 1–200 baris; `save_draft` boleh kosong ⚠ A-14 | `Tambahkan minimal satu item.` |
| `extra_costs` | objek | tidak | lihat bawah | |

Baris `items[]` — field bersama: `type` (wajib), `unit_price` (money \| null; `null` = pakai harga induk lalu harga bawaan; bila diisi > 0 → ⚠ `Harga harus lebih dari 0.`). Field per tipe:

| `type` | Field | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `livestock` | `livestock_id` | ya | ternak aktif farm ini, belum ada di SO lain yang tidak batal, tidak ganda dalam order | `422 reference_not_found` ⚠ `Ternak tidak ditemukan.` · ⚠ `Ternak sudah ada di sales order lain.` |
| | `transaction_weight_g` | tidak | bawaan = bobot terakhir; > 0; dalam batas bobot modul Penimbangan | ⚠ `Bobot transaksi wajib diisi dan lebih dari 0.` · `422 out_of_range` (pesan modul Penimbangan) |
| `product_weight` | `stock_id` | ya | stok produk berbobot, belum kedaluwarsa, tidak ganda | ⚠ `Stok produk tidak ditemukan.` |
| | `weight_g` | ya | > 0 dan ≤ stok tersedia | ⚠ `Berat wajib diisi dan lebih dari 0.` · `422 insufficient_stock` ⚠ `Berat melebihi stok tersedia.` |
| `product_unit` | `product_id` | ya | produk satuan (kepala, kaki, …) | ⚠ `Produk tidak ditemukan.` |
| | `qty` | ya | bilangan bulat > 0 dan ≤ stok | `Jumlah harus lebih dari 0.` · `422 insufficient_stock` ⚠ `Jumlah melebihi stok tersedia.` |
| `carcass` | `carcass_id` | ya | karkas `fresh`/`stored`, belum terjual, belum ada di SO lain; berat **tidak dikirim** (terkunci, dari timbang karkas) | ⚠ `Karkas tidak ditemukan.` · ⚠ `Karkas sudah ada di sales order lain.` |
| `service` | `service_id` | ya | butir `GET /v1/services/catalog` | ⚠ `Jasa tidak ditemukan.` |
| | `qty` | ya | > 0 (bawaan form `1`) | `Jumlah harus lebih dari 0.` |
| `custom` | `description` | ya | 1–80 karakter | `Deskripsi wajib diisi.` |
| | `qty` | ya | desimal > 0, maks. 3 angka desimal | `Jumlah harus lebih dari 0.` |
| | `unit` | tidak | ≤ 20; bawaan `paket` | ⚠ `Satuan terlalu panjang.` |
| | `unit_price` | ya | > 0 (tidak punya harga bawaan) | `Harga wajib diisi dan lebih dari 0.` |

`extra_costs`:

| Field | Tipe | Validasi | Pesan galat |
|---|---|---|---|
| `shipping_amount`, `chiller_amount`, `driver_amount`, `driver_overtime_amount`, `other_amount` | money | ≥ 0, bawaan 0 | ⚠ `Biaya tidak boleh kurang dari 0.` |
| `shipping_note`, `other_note` | string \| null | ≤ 120 | ⚠ `Keterangan terlalu panjang.` |

**Peringatan biaya terlalu kecil (Des 2026).** Biaya yang dikirim dengan nominal **1–999 rupiah** (di bawah Rp 1.000) tetap **disimpan**, tetapi respons `preview`, `POST`, dan `PATCH` memuat satu `warnings[]` per biaya: `{ "code": "extra_cost_low", "message": "Ongkir di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol." }` ⚠. `0`/kosong = tidak ada biaya, tanpa peringatan. Pesan tidak memuat nominalnya. Aplikasi menampilkan `warnings[].message` apa adanya (dialog submit memakai hasil `preview`).

**Aturan hitung (server adalah sumber angka):**

1. Harga baris = `unit_price` baris → `base_price` → harga bawaan (per jenis hewan / per produk / master jasa). `base_price` **tidak** berlaku untuk `product_unit`, `service`, `custom` (selalu per satuan).
2. `livestock`: `per_kg` → `round(weight_g × harga ÷ 1000)`; `per_head`/`package` → `1 × harga`. `product_weight`/`carcass`: `round(weight_g × harga ÷ 1000)`. `product_unit`/`service`/`custom`: `qty × harga`. Pembulatan setengah ke atas ke rupiah.
3. `subtotal_amount` = Σ baris; `total_amount` = subtotal + Σ `extra_costs`.
4. `sale_type`: semua `livestock` → `live_animal`; semua `product_weight` → `meat_cut`; semua `carcass` → `carcass`; semua `service` aqiqah → `aqiqah_service`; semua `service` pupuk → `fertilizer`; selain itu `mixed` (⚠ A-5).
5. Bila tak ada harga efektif (> 0) untuk suatu baris → `422 validation_failed` pada `items.N.unit_price`: ⚠ `Harga belum tersedia. Isi harga baris ini.`

#### `POST /v1/sales-orders/preview` — AFMS-505 (bilah bawah & langkah 4)

Body = body sales order tanpa `intent`. **Tidak menyimpan apa pun**, tanpa `Idempotency-Key`. Query opsional `exclude_sales_order_id` (Des 2026): saat mengubah draft, isi dengan id draft itu supaya ternak dan karkas miliknya sendiri tidak dianggap terpakai order lain; bukan UUID → `400 bad_request`. Validasi rujukan dan angka tetap berjalan; kelengkapan (`customer_id`, minimal satu item) **tidak** dipaksakan agar bisa dipanggil sejak langkah 2.

```json
{ "data": { "sale_type": "live_animal", "item_count": 3, "total_qty": "3", "qty_unit": "ekor", "total_weight_g": 120600,
    "items": [ { "index": 0, "type": "livestock", "title": "DMB-0142", "subtitle": "Jantan Muda · Garut · Kandang 2",
                 "weight_g": 38500, "last_weight_g": 38500, "is_weight_overridden": false,
                 "unit": "ekor", "price_unit": "kg", "unit_price": 50000, "price_source": "default", "subtotal_amount": 1925000 } ],
    "subtotal_amount": 6616500,
    "extra_costs": [ { "kind": "shipping", "amount": 150000, "note": null } ],
    "extra_cost_total_amount": 150000, "total_amount": 6766500 },
  "warnings": [ { "code": "weight_overridden", "message": "Bobot terakhir 43,2 kg · berbeda, dicatat sebagai Timbang Jual" } ] }
```

`items[].unit` (Des 2026) = satuan yang akan disimpan. Untuk jasa isinya satuan master saat ini, yang bisa berbeda dari satuan draft lama yang sedang diubah.

Aplikasi boleh menghitung reaktif sambil mengetik; angka langkah 4 dan dialog `Submit sales order?` memakai hasil endpoint ini.

#### `POST /v1/sales-orders` 🔁 — AFMS-505

Satu payload untuk tiga tombol langkah 4:

| `intent` | Tombol | Status hasil | Dokumen |
|---|---|---|---|
| `save_draft` | `Simpan sebagai Draft` | `draft` | tidak |
| `propose` | `Simpan & Ajukan` | `proposed` | tidak |
| `submit` | `Submit Sales Order` (setelah dialog) | `processing` | Nota Timbang + Invoice dibuat dalam transaksi yang sama (kwitansi terbit saat pembayaran, §5.7) |

Respons `201` + `SalesOrderDetail` (untuk `submit`, `document_flow` sudah terisi). `Idempotency-Key` yang sama + body sama → respons sama, **tidak ada dokumen ganda**.

| HTTP | `error.code` | Kapan |
|---|---|---|
| 422 | `validation_failed` | lihat tabel body (indeks field `items.N.…`, `extra_costs.…`) |
| 422 | `reference_not_found` | customer / ternak / stok / karkas / jasa tidak ditemukan di farm ini |
| 422 | `insufficient_stock` | berat/jumlah produk melebihi stok tersedia |
| 422 | `out_of_range` | bobot transaksi di luar batas bisnis |
| 422 | `period_closed` | `intent=submit` dan `order_date` di periode tertutup |

Efek samping saat simpan (semua `intent`): ternak dan karkas di dalam order **terkunci** — tidak muncul lagi di `item-sources` order lain sampai order dibatalkan (web). Efek `submit`: lihat `POST …/{id}/submit`.

#### `GET /v1/sales-orders/{id}` — AFMS-506

```json
{ "data": { "id": "0193…", "number": "SO-2026-10-0019", "status": "shipped",
  "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true },
  "order_date": "2026-10-23", "sale_type": "live_animal", "price_basis": "per_kg", "base_price": null,
  "total_qty": "4", "qty_unit": "ekor", "total_weight_g": 170000, "has_weight_override": true,
  "items": [ { "id": "0193…", "type": "livestock", "title": "DMB-0061", "subtitle": "Jantan Muda",
               "livestock": { "id": "0193…", "eartag": "DMB-0061", "can_open": true }, "qty": "1", "unit": "ekor",
               "weight_g": 42000, "last_weight_g": 43200, "is_weight_overridden": true,
               "price_unit": "kg", "unit_price": 50000, "price_source": "default", "subtotal_amount": 2100000 } ],
  "subtotal_amount": 8500000, "extra_costs": [ { "kind": "shipping", "amount": 100000, "note": "antar ke lokasi" } ],
  "total_amount": 8600000, "has_documents": true, "submitted_at": "2026-10-23T10:15:00+07:00", "cancelled_at": null,
  "document_flow": {
    "weigh_note": { "id": "0193…", "number": "NT-2026-10-0019", "status": "completed", "can_open": true, "head_count": 4, "total_weight_g": 170000 },
    "invoice": { "id": "0193…", "number": "INV-2026-10-0019", "status": "overdue", "can_open": true, "total_amount": 8600000 },
    "receipt": { "id": "0193…", "number": "KW-2026-10-0019", "status": "down_payment", "can_open": true, "amount": 8600000 },
    "delivery_note": { "id": "0193…", "number": "SJ-2026-10-0015", "status": "issued", "can_open": true, "date": "2026-10-24" },
    "shipment": { "id": "0193…", "number": "KIRIM-2026-10-0012", "status": "received", "can_open": true, "date": "2026-10-24" },
    "completion_state": "invoice_unpaid" },
  "customer_po": null, "sales_batch_number": null, "note": null,
  "created_by": { "id": "0193…", "name": "Sarah Wulandari" }, "version": 7, "allowed_actions": [] } }
```

`allowed_actions` (semua butuh `sales.manage`):

| Aksi | Tombol | Syarat status |
|---|---|---|
| `edit` | `Ubah` | `draft` |
| `propose` | `Ajukan` | `draft` |
| `submit` | `Submit Sales Order` | `draft`, `proposed` (⚠ A-4) |
| `create_delivery_note` | `Buat Surat Jalan` | sudah di-submit (`processing`), invoice tidak batal, belum ada surat jalan `issued` |
| `complete` | `Selesaikan Sales Order` | `completion_state = ready` |

`completion_state`: `cancelled` bila SO batal → `completed` bila selesai → `no_invoice` (`Sales order belum memiliki invoice terbit.`) → `invoice_unpaid` (`Masih ada invoice yang belum lunas.`) → `not_delivered` (lunas tetapi pengiriman belum `received`/`completed`; ⚠ tanpa kalimat di spesifikasi) → `ready` (`Semua invoice lunas dan barang terkirim. Siap diselesaikan.`).

#### `PATCH /v1/sales-orders/{id}` — tombol `Ubah` (draft)

Body = body sales order tanpa `intent`, + `version` (wajib). Field header parsial; **`items` dan `extra_costs` bila dikirim menggantikan seluruh isi** (bukan gabung). Hanya status `draft`.

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | status bukan `draft` | ⚠ `Sales order yang sudah diajukan tidak dapat diubah.` |
| 409 | `stale_version` | `version` usang | baku |

Ternak/karkas yang dikeluarkan dari order dilepas kuncinya dalam transaksi yang sama.

#### `POST /v1/sales-orders/{id}/propose` 🔁 — tombol `Ajukan`

Body kosong `{}`. `draft` → `proposed`. Validasi kelengkapan dijalankan ulang (`Customer wajib dipilih.`, `Tambahkan minimal satu item.`), dan jasa yang sudah dinonaktifkan ditolak (`422 reference_not_found`, `items.N.service_id`: `Jasa tidak ditemukan.`) seperti pada submit draft. Belum membuat dokumen. Status lain → `409 state_conflict` ⚠ `Sales order sudah diajukan.` Respons `200` + `SalesOrderDetail`.

#### `POST /v1/sales-orders/{id}/submit` 🔁 — tombol `Submit Sales Order`

Body kosong `{}`. Berlaku dari `draft` atau `proposed`. Dalam **satu transaksi**:

1. Validasi ulang seluruh order terhadap keadaan terkini: customer aktif, ternak masih aktif di farm, stok produk cukup, karkas belum terjual, harga efektif tersedia, `order_date` di periode terbuka.
2. SO → `processing`, `submitted_at` diisi.
3. **Nota Timbang** `NT-…` berstatus `completed` — satu baris per ternak (bobot transaksi). Order tanpa ternak tetap mendapat nota (0 ekor) ⚠ A-6.
4. Untuk ternak dengan `is_weight_overridden`: dibuat catatan penimbangan berjenis **Timbang Jual** pada `order_date` — riwayat timbang lama tidak ditimpa; bobot terakhir ternak menjadi bobot transaksi.
5. **Invoice** `INV-…` berstatus `unpaid`: item = baris SO, biaya tambahan sebagai baris terpisah, `due_date = invoice_date + term_days` (⚠ A-7), `amount_in_words` dibuat server.
6. ~~Kwitansi~~ — **tidak lagi dibuat saat submit**; kwitansi terbit per pembayaran (§5.7, aturan kwitansi §3).
7. **Pendapatan** tercatat otomatis dari invoice (modul Keuangan, AFMS-603) pada tanggal invoice.
8. Stok produk cold storage yang dipesan ditandai **dipesan** (status produk `Dipesan`); stok fisik baru keluar saat `depart`.

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | sudah `processing` ke atas / `cancelled` | ⚠ `Sales order sudah di-submit.` |
| 422 | `validation_failed` | order tidak lengkap / ternak sudah tidak tersedia | pesan field terkait (`items.N.…`) |
| 422 | `insufficient_stock` | stok berubah sejak draft | ⚠ `Stok tidak cukup untuk {nama produk}.` |
| 422 | `period_closed` | tanggal di periode tertutup | ⚠ `Tanggal berada di periode yang sudah ditutup.` |

Respons `200` + `SalesOrderDetail`. Pengulangan dengan kunci sama memutar respons; panggilan kedua dengan kunci **baru** pada SO yang sudah di-submit → `409 state_conflict` (tetap tanpa dokumen ganda — nomor dokumen unik per SO di basis data).

#### `POST /v1/sales-orders/{id}/complete` 🔁 — tombol `Selesaikan Sales Order`

Body kosong. Syarat: `completion_state = ready` → SO `completed`. Selain itu `409 state_conflict` dengan pesan sesuai keadaan: `Sales order belum memiliki invoice terbit.` · `Masih ada invoice yang belum lunas.` · ⚠ `Barang belum diterima customer.` · `Sales order dibatalkan.` Respons `200` + `SalesOrderDetail`.

#### Sumber item — `GET /v1/sales-orders/item-sources/livestock`

Sheet `Pilih Hewan Hidup`. Hanya ternak aktif (bukan sakit berat/karantina/keluar/mati sesuai aturan modul Ternak) yang **belum ada di SO lain yang tidak batal**.

| Query | Arti |
|---|---|
| `q` | eartag |
| `pen_id` | chip kandang |
| `exclude_sales_order_id` | saat mengubah draft: ternak milik draft itu tetap tampil |
| `limit`, `cursor` | urut eartag |

```json
{ "data": [ { "livestock_id": "0193…", "eartag": "DMB-0142", "category_name": "Jantan Muda", "breed_name": "Garut",
              "pen_name": "Kandang 2", "last_weight_g": 38500, "last_weighed_on": "2026-11-10",
              "default_price": 50000, "price_unit": "kg" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 14 } }
```
`default_price` 💰 mengikuti `price_basis` yang dikirim lewat query opsional `price_basis` (bawaan `per_kg`); `null` bila belum ada harga bawaan.

#### `GET /v1/sales-orders/item-sources/products`

Sheet `Produk Cold Storage` (dipakai juga oleh *Daging Potong*).

| Query | Arti |
|---|---|
| `q` | nama produk / nomor stok |
| `group` | `meat` (Daging Potong) \| `other` (kepala, kaki, produk lain) \| kosong = semua |
| `limit`, `cursor` | |

```json
{ "data": [ { "stock_id": "0193…", "product_id": "0193…", "name": "Daging Paha", "stock_number": "00023",
              "available_weight_g": 22500, "expires_on": "2026-11-23", "default_price": 40000, "price_unit": "kg" } ],
  "unit_products": [ { "product_id": "0193…", "name": "Kepala Domba", "available_qty": "6", "unit": "pcs",
                       "default_price": 25000, "price_unit": "pcs" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 9 } }
```
- `data` = stok berbobot (`product_weight`), urutan **FEFO** (`expires_on` menaik, lalu nomor stok); stok kedaluwarsa dan stok bersisa 0 tidak dikirim.
- `unit_products` = ringkasan stok satuan (`product_unit`), tidak dipaging.
- `available_*` = stok fisik − yang sudah dipesan SO lain yang di-submit.

#### `GET /v1/sales-orders/item-sources/carcasses` — P-11

Sheet `Pilih Karkas`. Karkas yang belum terjual dan belum ada di SO lain. Query: `q` (nomor karkas / eartag), `status` (`fresh` \| `stored`), `exclude_sales_order_id`, `limit`, `cursor`.

```json
{ "data": [ { "carcass_id": "0193…", "number": "KARKAS-2026-11-0012", "status": "fresh", "eartag": "DMB-0098",
              "weight_g": 21400, "slaughtered_on": "2026-11-12", "default_price": 95000, "price_unit": "kg" } ],
  "page": { "next_cursor": null, "has_more": false, "total": 3 } }
```

#### `GET /v1/services/catalog` — sheet `Jasa Aqiqah & Pupuk`

Tanpa query. Sumber: Master Data `sales-services` (`07` §6.2.1), hanya butir aktif, urut `kind` lalu nama. Nama, satuan, dan harga bawaan diatur di sana; farm yang belum mengisinya menerima `[]`.

**Satuan dicuplik ke baris SO saat disimpan.** Mengubah satuan di master tidak mengubah sales order, invoice, atau laporan yang sudah ada. Submit memakai nama, satuan, jumlah, dan harga yang tersimpan di draft; `service_name` di `GET /v1/services` juga nama yang tersimpan. `PATCH` yang mengirim `items` (dan `preview`) memakai satuan master **saat itu**.

```json
{ "data": [ { "service_id": "0193…", "kind": "aqiqah", "name": "Jasa Potong Aqiqah", "unit": "ekor", "default_price": 150000 },
            { "service_id": "0193…", "kind": "fertilizer", "name": "Pupuk Kandang (Kohe)", "unit": "karung", "default_price": 15000 } ] }
```

---

### 5.3 Nota Timbang

#### `GET /v1/weigh-notes` — AFMS-507

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `date` |
| `status` | `weigh_note_status` |
| `q` | `number`, nama customer, **eartag di dalam nota** |
| `customer_id` | sheet `Saring customer` |
| `sort` | bawaan `-date,-number` |

```json
{ "data": [ { "id": "0193…", "number": "NT-2026-11-0007", "status": "completed",
              "customer": { "id": "0193…", "name": "Catering Amanah", "can_open": true }, "date": "2026-11-08",
              "sales_order": { "id": "0193…", "number": "SO-2026-11-0007", "status": "processing", "can_open": true },
              "head_count": 7, "total_weight_g": 280000, "average_weight_g": 40000 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 31 },
  "summary": { "note_count": 31, "head_count": 118, "total_weight_g": 4936000, "average_weight_g": 41800 } }
```
`summary` ikut semua saringan; nota `cancelled` dikecualikan dari jumlah ekor/bobot kecuali chip `Dibatalkan` dipilih ⚠ A-13. Tanpa `POST` — nota lahir saat SO di-submit.

#### `GET /v1/weigh-notes/{id}` — AFMS-508

```json
{ "data": { "id": "0193…", "number": "NT-2026-10-0019", "status": "completed",
  "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true }, "date": "2026-10-23",
  "head_count": 4, "total_weight_g": 170000, "average_weight_g": 42500,
  "lines": [ { "seq": 1, "eartag": "DMB-0061", "livestock": { "id": "0193…", "eartag": "DMB-0061", "can_open": true },
               "is_registered": true, "category_name": "Jantan Muda", "weight_g": 42000 },
             { "seq": 4, "eartag": "X-991", "livestock": null, "is_registered": false, "category_name": null, "weight_g": 41000 } ],
  "customer_address": "Jl. Contoh No. 10, Solo", "customer_po": null, "checker_name": "Dian Prasetyo",
  "created_by": { "id": "0193…", "name": "Sarah Wulandari" }, "note": null,
  "sales_order": { "id": "0193…", "number": "SO-2026-10-0019", "status": "shipped", "can_open": true },
  "invoice": { "id": "0193…", "number": "INV-2026-10-0019", "status": "overdue", "can_open": true },
  "receipt": { "id": "0193…", "number": "KW-2026-10-0019", "status": "down_payment", "can_open": true },
  "allowed_actions": ["view_pdf"] } }
```
Status `draft` hanya ada pada nota lama (dibuat sebelum penggabungan ke SO); aplikasi hanya membacanya.

---

### 5.4 Invoice

#### `GET /v1/invoices` — AFMS-509

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `invoice_date` |
| `status` | `invoice_status` (koma boleh); `overdue` = turunan |
| `q` | `number`, nama customer, `customer_po` |
| `customer_id` | sheet `Saring customer` |
| `has_outstanding` | `true` → sisa > 0 (dipakai kartu `Total piutang berjalan` AFMS-501) |
| `sort` | bawaan `-invoice_date,-number`; `due_date` tersedia |

```json
{ "data": [ { "id": "0193…", "number": "INV-2026-11-0009", "status": "unpaid",
              "customer": { "id": "0193…", "name": "RM Sate Barokah", "can_open": true },
              "invoice_date": "2026-11-12", "due_date": "2026-11-19", "is_overdue": false, "customer_po": null,
              "total_amount": 3200000, "paid_amount": 0, "outstanding_amount": 3200000 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 42 },
  "summary": { "invoice_count": 42, "total_amount": 312400000, "paid_amount": 290900000, "outstanding_amount": 21500000 } }
```
`summary` ikut semua saringan. Invoice `cancelled` masuk `invoice_count` tetapi **tidak** dijumlahkan ke tiga nilai rupiah. Semua nilai rupiah 💰.

#### `GET /v1/invoices/{id}` — AFMS-510

```json
{ "data": { "id": "0193…", "number": "INV-2026-10-0019", "status": "overdue",
  "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true },
  "invoice_date": "2026-10-23", "due_date": "2026-11-06", "term_days": 14, "is_overdue": true, "overdue_days": 7,
  "items": [ { "seq": 1, "title": "Jantan Muda · DMB-0061", "subtitle": null, "qty": "1", "unit": "ekor",
               "weight_g": 42000, "price_unit": "kg", "unit_price": 50000, "subtotal_amount": 2100000 } ],
  "subtotal_amount": 8500000, "extra_costs": [ { "kind": "shipping", "amount": 100000, "note": "antar ke lokasi" } ],
  "total_amount": 8600000, "paid_amount": 3000000, "outstanding_amount": 5600000, "overpaid_amount": 0,
  "amount_in_words": "delapan juta enam ratus ribu rupiah",
  "payments": [ { "id": "0193…", "number": "BAYAR-2026-10-0031", "payment_date": "2026-10-23", "method": "transfer",
                  "reference_number": "TRF-231026", "amount": 3000000, "can_open": true,
                  "receipt": { "id": "0193…", "number": "KW-2026-10-0019", "status": "down_payment", "can_open": true } } ],
  "ship_date": "2026-10-24", "ship_address": "Jl. Contoh No. 10, Solo", "sale_type": "live_animal",
  "sales_order": { "id": "0193…", "number": "SO-2026-10-0019", "status": "shipped", "can_open": true },
  "weigh_note": { "id": "0193…", "number": "NT-2026-10-0019", "status": "completed", "can_open": true },
  "receipt": { "id": "0193…", "number": "KW-2026-10-0019", "status": "down_payment", "can_open": true },
  "delivery_note": { "id": "0193…", "number": "SJ-2026-10-0015", "status": "issued", "can_open": true },
  "shipment": { "id": "0193…", "number": "KIRIM-2026-10-0012", "status": "received", "can_open": true },
  "issued_at": "2026-10-23T10:15:00+07:00", "created_by": { "id": "0193…", "name": "Sarah Wulandari" },
  "cancellation": null, "allowed_actions": ["view_pdf", "record_payment"] } }
```

- `record_payment`: izin `payment.manage` **dan** status `unpaid` / `partially_paid` / `overdue`.
- Invoice `cancelled`: `cancellation` terisi; `DocRef` terkait tetap membawa status aslinya dari server (kwitansi ikut `cancelled`; aplikasi menampilkan pil `Dibatalkan` untuk semuanya sesuai spesifikasi).
- Tidak ada endpoint tulis invoice (dibuat saat submit SO; ubah/revisi/void lewat web).

---

### 5.5 Kwitansi

#### `GET /v1/receipts` — AFMS-511

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `date` |
| `status` | `receipt_status` |
| `q` | `number`, `payer_name`, nomor invoice |
| `sort` | bawaan `-date,-number` |

```json
{ "data": [ { "id": "0193…", "number": "KW-2026-11-0009", "status": "paid", "payer_name": "RM Sate Barokah",
              "date": "2026-11-12", "invoice": { "id": "0193…", "number": "INV-2026-11-0009", "status": "unpaid", "can_open": true },
              "amount": 3200000, "print_count": 1 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 42 },
  "summary": { "receipt_count": 42, "total_amount": 312400000, "paid_amount": 276850000 } }
```
`summary` ikut semua saringan: `total_amount` 💰 = Σ nominal kwitansi tidak batal (= uang diterima); `paid_amount` 💰 (`Lunas`) = Σ nominal kwitansi berstatus `paid` (pelunasan).

#### `GET /v1/receipts/{id}` — AFMS-512

```json
{ "data": { "id": "0193…", "number": "KW-2026-10-0019", "status": "down_payment", "payer_name": "Aqiqah Berkah",
  "date": "2026-10-23", "amount": 8600000, "amount_in_words": "delapan juta enam ratus ribu rupiah",
  "purpose": "Pembayaran Invoice INV-2026-10-0019 (Jantan Muda)",
  "paid_amount": 3000000, "outstanding_amount": 5600000, "print_count": 1,
  "payments": [ { "id": "0193…", "number": "BAYAR-2026-10-0031", "payment_date": "2026-10-23", "method": "transfer",
                  "amount": 3000000, "can_open": true } ],
  "invoice": { "id": "0193…", "number": "INV-2026-10-0019", "status": "overdue", "can_open": true },
  "sales_order": { "id": "0193…", "number": "SO-2026-10-0019", "status": "shipped", "can_open": true },
  "invoice_total_amount": 8600000, "invoice_shipping_amount": 100000, "due_date": "2026-11-06",
  "kind": "auto_from_sales_order", "receiver": { "id": "0193…", "name": "Sarah Wulandari" },
  "allowed_actions": ["view_pdf", "record_payment"] } }
```

- Status kwitansi ditetapkan oleh pembayaran yang menerbitkannya (`partial` → `down_payment`, `full`/`overpaid` → `paid`); pembayaran di-void, kwitansi di-void, atau invoice batal → `cancelled`. Kwitansi lama (`auto_from_sales_order`) tetap memakai aturan lama (turunan status invoice) sampai dirapikan `fix-receipts`.
- `payments[]` kwitansi baru = satu pembayaran penerbitnya.
- `record_payment`: izin `payment.manage` dan `outstanding_amount > 0` dan status bukan `cancelled`.
- `print_count` bertambah setiap PDF kwitansi diminta lewat `GET /v1/documents/receipt/{id}` ⚠ A-15.

---

### 5.6 Surat Jalan

#### `GET /v1/delivery-notes` — AFMS-513

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `date` |
| `type` | `delivery_note_type` (chip `Hewan Hidup` / `Daging / Produk`) |
| `status` | `issued` \| `void` (chip `Void` = `status=void`); bawaan semua |
| `q` | `number`, nama customer, `driver_name`, `vehicle`, `plate_number` |
| `customer_id` | sheet `Saring customer` |
| `sort` | bawaan `-date,-number` |

```json
{ "data": [ { "id": "0193…", "number": "SJ-2026-11-0006", "status": "issued", "type": "meat_product",
              "customer": { "id": "0193…", "name": "RM Sate Barokah", "can_open": true }, "date": "2026-11-13",
              "destination": "Jl. Contoh No. 11, Boyolali", "destination_city": "Boyolali",
              "driver_name": "Rahmat", "vehicle": "Mobil Chiller", "plate_number": "AD 9012 CD",
              "shipment_status": "not_departed", "line_count": 1, "total_qty": "1", "total_weight_g": 20000 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 28 } }
```
Tanpa `summary`. FAB `Buat Surat Jalan` dari izin `sales.manage`.

#### `GET /v1/delivery-notes/prefill` — AFMS-514 (mode *dari invoice*)

| Query | Wajib | Arti |
|---|---|---|
| `invoice_id` | ya | invoice sumber (rute `buat_surat_jalan?invoiceId=`; tombol di Detail SO memakai invoice SO itu) |
| `delivery_note_id` | tidak | surat jalan yang sedang diubah; syarat "belum punya surat jalan" tidak berlaku untuk surat jalan itu. Dipakai form ubah untuk menawarkan item yang pernah dihapus |

```json
{ "data": { "invoice": { "id": "0193…", "number": "INV-2026-11-0012", "status": "unpaid", "can_open": true },
  "type": "live_animal", "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true },
  "destination": "Jl. Contoh No. 10, Solo", "purpose": "Pembelian Domba",
  "origin_unit": "Alfatihah Farm", "destination_unit": null,
  "items": [ { "invoice_item_id": "0193…", "source_type": "livestock", "title": "DMB-0142 · Jantan Muda",
               "subtitle": "Garut · Jantan · Kandang 2 · K2-A1", "qty": "1", "unit": "ekor", "weight_g": 38500 } ] } }
```
- `type`: semua item ternak → `live_animal`, selain itu `meat_product`. Baris `service`/`custom` **tidak** ikut (bukan barang kirim) ⚠ A-8.
- `409 state_conflict` bila invoice batal (⚠ `Invoice dibatalkan, surat jalan tidak dapat dibuat.`) atau sudah punya surat jalan `issued` (⚠ `Invoice ini sudah memiliki surat jalan.`).
- Surat jalan mandiri **tidak terhubung** ke Sales Order: ternak/stok tidak keluar dan Alur Dokumen tetap `Belum dibuat`. Untuk penjualan yang punya invoice, selalu buat dari invoice (tombol `Buat Surat Jalan` di Detail SO, aksi `create_delivery_note`).
- Mode mandiri tidak memanggil endpoint ini; bawaan `origin_unit` = nama farm aktif, `purpose` = `Pembelian Domba` / `Pembelian Daging Domba` diisi aplikasi dari spesifikasi.

#### `POST /v1/delivery-notes` 🔁 — AFMS-514

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `invoice_id` | uuid \| null | tidak | `null` = surat jalan mandiri; bila diisi: invoice tidak batal, belum punya SJ `issued` | `409 state_conflict` (pesan seperti prefill) |
| `date` | date | tidak | bawaan hari ini | ⚠ `Tanggal tidak valid.` |
| `type` | `delivery_note_type` | ya | | ⚠ `Jenis surat jalan wajib dipilih.` |
| `customer_id` | uuid | ya | bila `invoice_id` diisi harus sama dengan customer invoice | `Customer wajib dipilih.` |
| `destination` | string | ya | 1–300 | ⚠ `Tujuan / alamat kirim wajib diisi.` |
| `purpose` | string \| null | tidak | ≤ 120 | ⚠ `Keperluan terlalu panjang.` |
| `origin_unit`, `destination_unit` | string \| null | tidak | ≤ 80 | ⚠ `Nama unit terlalu panjang.` |
| `vehicle` | string \| null | tidak | ≤ 60 (Akomodasi) | ⚠ `Akomodasi terlalu panjang.` |
| `plate_number` | string \| null | tidak | ≤ 15 | ⚠ `Nomor polisi terlalu panjang.` |
| `driver_name` | string \| null | tidak | ≤ 80 | ⚠ `Nama driver terlalu panjang.` |
| `note` | string \| null | tidak | ≤ 500 | ⚠ `Catatan terlalu panjang.` |
| `items` | array | ya | 1–200 | `Tambahkan minimal satu item barang.` |
| `items[].invoice_item_id` | uuid \| null | tidak | baris dari invoice (harus milik `invoice_id`, tidak ganda); `null` = baris manual | ⚠ `Item tidak ada di invoice ini.` |
| `items[].weight_g` | gram \| null | tidak | ≥ 0 | ⚠ `Bobot tidak boleh kurang dari 0.` |
| `items[].qty` | qty | tidak | > 0; bawaan `"1"` | `Jumlah harus lebih dari 0.` |
| `items[].note` | string \| null | tidak | ≤ 160 (Keterangan; untuk baris manual berisi deskripsi) | ⚠ `Keterangan terlalu panjang.` |

Nomor (`SJ-…`) dibuat server; klien tidak mengirimnya. Respons `201` + `DeliveryNoteDetail`.

Aturan & efek:

1. Surat jalan lahir berstatus `issued` dan server sekaligus membuat **pengiriman** berstatus `not_departed` (1:1). Nomor `KIRIM-…` baru diberikan saat berangkat (⚠ A-3).
2. `title`/`subtitle` baris dari invoice disalin server (cuplikan); baris manual berjudul `Baris {n}`.
3. Belum ada efek stok. Dari invoice milik SO: `document_flow.delivery_note` SO terisi.
4. Sebagian item invoice boleh dihapus dari surat jalan; sisa item yang tidak dikirim tidak dilacak di aplikasi (satu surat jalan aktif per invoice ⚠ A-8).

#### `GET /v1/delivery-notes/{id}` — AFMS-515

```json
{ "data": { "id": "0193…", "number": "SJ-2026-11-0006", "status": "issued", "type": "meat_product",
  "customer": { "id": "0193…", "name": "RM Sate Barokah", "can_open": true }, "date": "2026-11-13",
  "destination": "Jl. Contoh No. 11, Boyolali", "destination_city": "Boyolali",
  "driver_name": "Rahmat", "vehicle": "Mobil Chiller", "plate_number": "AD 9012 CD",
  "line_count": 1, "total_qty": "1", "total_weight_g": 20000, "shipment_status": "not_departed",
  "shipment": { "id": "0193…", "number": null, "status": "not_departed", "can_open": true, "departed_at": null, "received_at": null },
  "items": [ { "id": "0193…", "seq": 1, "source_type": "product", "title": "Daging Paha",
               "subtitle": "No. 00012 · Freezer 1 · F1-A", "qty": "1", "unit": "pcs", "weight_g": 20000, "note": null,
               "invoice_item_id": "0193…" } ],
  "purpose": "Pembelian Daging Domba", "origin_unit": "Alfatihah Farm", "destination_unit": null,
  "invoice": { "id": "0193…", "number": "INV-2026-11-0009", "status": "unpaid", "can_open": true },
  "sales_order": { "id": "0193…", "number": "SO-2026-11-0009", "status": "processing", "can_open": true },
  "created_by": { "id": "0193…", "name": "Sarah Wulandari" }, "note": null, "void_reason": null,
  "version": 1, "allowed_actions": ["view_pdf", "edit", "depart"] } }
```
`depart`: izin `shipment.manage`, status SJ `issued`, pengiriman `not_departed`. SJ `void` → `shipment: null`, `shipment_status: null`. `edit`: izin `sales.manage`, status SJ `issued`, pengiriman belum `completed`; yang boleh diubah bergantung pada `shipment_status` (`07` §6.13.6).

#### `POST /v1/delivery-notes/{id}/depart` 🔁 — dialog `Tandai berangkat?`

Alias dari `POST /v1/shipments/{id}/depart` untuk pengiriman milik surat jalan ini (body, efek, dan galat identik — lihat §5.8). Respons `200` + `DeliveryNoteDetail`.

---

### 5.7 Pembayaran

#### `GET /v1/payments` — AFMS-516

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `payment_date` |
| `method` | `payment_method` (chip) |
| `status` | `posted` \| `void`; bawaan semua (sheet `Saring customer dan status`) |
| `customer_id` | sheet saring |
| `q` | `number`, nomor invoice, `reference_number` |
| `sort` | bawaan `-payment_date,-number` |

```json
{ "data": [ { "id": "0193…", "number": "BAYAR-2026-11-0008", "status": "posted",
              "customer": { "id": "0193…", "name": "Catering Amanah", "can_open": true }, "payment_date": "2026-11-12",
              "method": "transfer", "invoice": { "id": "0193…", "number": "INV-2026-11-0002", "status": "paid", "can_open": true },
              "amount": 12500000 } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 52 },
  "summary": { "transaction_count": 52, "received_amount": 290900000 } }
```
`summary` ikut semua saringan; pembayaran `void` **tidak dihitung** di kedua angka (`Pembayaran yang dibatalkan tidak dihitung.`) walau barisnya tetap tampil. `received_amount` 💰.

#### `POST /v1/payments` 🔁 — AFMS-517

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `invoice_id` | uuid | ya | invoice farm ini berstatus `unpaid` / `partially_paid` / `overdue` | `Invoice wajib dipilih.` · status lain: `409 state_conflict` ⚠ `Invoice sudah lunas atau dibatalkan.` |
| `amount` | money | ya | > 0 (boleh melebihi sisa) | `Nominal wajib diisi, lebih dari 0.` |
| `payment_date` | date | tidak | bawaan hari ini; tidak di masa depan; periode terbuka | ⚠ `Tanggal bayar tidak boleh melewati hari ini.` · `422 period_closed` ⚠ `Tanggal berada di periode yang sudah ditutup.` |
| `method` | `payment_method` | tidak | bawaan `transfer` | ⚠ `Metode pembayaran tidak dikenal.` |
| `bank_account` | string \| null | tidak | ≤ 100 | ⚠ `Rekening tujuan terlalu panjang.` |
| `reference_number` | string \| null | tidak | ≤ 60 | ⚠ `No. referensi terlalu panjang.` |
| `proof_upload_id` | uuid \| null | tidak | unggahan `purpose=payment_proof` milik pengguna, belum dirujuk; JPG/PNG/PDF ≤ 5 MB (`JPG, PNG, atau PDF, maksimal 5 MB.` dipakai sebagai pesan tolak di `POST /v1/uploads`) | `422 reference_not_found` ⚠ `Bukti pembayaran tidak ditemukan. Unggah ulang.` |
| `note` | string \| null | tidak | ≤ 500 | ⚠ `Catatan terlalu panjang.` |

`received_by` = pengguna login (tidak dikirim klien).

```json
{ "data": { "id": "0193…", "number": "BAYAR-2026-11-0009", "status": "posted", "payment_date": "2026-11-13",
    "method": "transfer", "amount": 5600000, "amount_in_words": "lima juta enam ratus ribu rupiah",
    "customer": { "id": "0193…", "name": "Aqiqah Berkah", "can_open": true },
    "bank_account": "BRI a.n. CV Alfatihah Farm", "reference_number": "TRF-131126", "note": null,
    "received_by": { "id": "0193…", "name": "Sarah Wulandari" },
    "proof": { "upload_id": "0193…", "file_name": "bukti-transfer-131126.jpg", "content_type": "image/jpeg", "size": 1258291, "url": "https://…" },
    "receipt": { "id": "0193…", "number": "KW-2026-10-0019", "status": "paid", "can_open": true },
    "invoice": { "id": "0193…", "number": "INV-2026-10-0019", "status": "paid", "can_open": true },
    "invoice_summary": { "total_amount": 8600000, "paid_amount": 8600000, "outstanding_amount": 0 },
    "outcome": "full", "overpaid_amount": 0, "void": null, "allowed_actions": ["view_receipt_pdf"] } }
```

Aturan & efek (satu transaksi, baris invoice dikunci):

| Kondisi (`amount` vs sisa sebelum bayar) | `outcome` | Invoice | Kwitansi | `warnings` |
|---|---|---|---|---|
| = sisa | `full` | `paid` | `paid` | — |
| < sisa | `partial` | `partially_paid` (atau tetap `overdue` bila lewat tempo) | `down_payment` | — |
| > sisa | `overpaid` | `paid`; `overpaid_amount` = selisih | `paid` | `{ "code": "overpayment", "message": "Kelebihan bayar Rp 400.000. Tetap dapat disimpan dan dicatat sebagai kelebihan bayar." }` |

Kolom *Kwitansi* = status kwitansi **baru** `KW-…` yang terbit untuk pembayaran ini (`kind = payment`, `amount` = `amount` pembayaran termasuk kelebihan, `date` = `payment_date`, `amount_in_words` = terbilang nominal itu). Kwitansi pembayaran sebelumnya tidak berubah.

- Kelebihan bayar **tidak memblokir** (`201`), hanya `warnings`. Nominal kelebihan dicatat pada pembayaran dan invoice (`overpaid_amount`); penyelesaiannya (pengembalian/kredit) di luar aplikasi ⚠ A-16.
- Toast `Pembayaran tersimpan. Kwitansi {no} menjadi Lunas. Status invoice: Lunas.` disusun aplikasi dari `receipt.status` + `invoice.status` respons. ⚠ Sejak kwitansi per pembayaran, `{no}` adalah kwitansi baru milik pembayaran ini (kalimat "menjadi" dari prototipe dipertahankan sampai ada teks baru dari desain).
- Setelah invoice `paid`, `completion_state` SO dievaluasi ulang (bisa menjadi `ready`). SO **tidak** otomatis selesai.
- Galat khusus: `409 state_conflict` (invoice sudah lunas/batal — juga saat dua kasir membayar bersamaan), `422 period_closed`, `422 reference_not_found`.

#### `GET /v1/payments/{id}` — AFMS-518

Bentuk sama dengan respons `POST`. Tambahan untuk `void` (web): `status: "void"`, `void: { "reason": "salah pilih invoice", "at": "…", "by": {…} }` — nominal tidak ikut `paid_amount` invoice.

`allowed_actions`: `view_receipt_pdf` (selalu, bila `payment.view`) · `record_next_payment` (izin `payment.manage`, pembayaran `posted`, `invoice_summary.outstanding_amount > 0`, invoice tidak batal).

---

### 5.8 Pengiriman

Seluruh respons pengiriman bebas field uang. `cold-storage` (tanpa `sales.view`/`invoice.view`) menerima `delivery_note`, `invoice`, `sales_order` sebagai `{ "number": "…", "can_open": false }`. PDF surat jalan dari layar ini (`Lihat PDF`) diizinkan dengan `shipment.view` (catatan untuk dok. `01`: tipe `delivery_note` dibuka oleh `sales.view` **atau** `shipment.view`).

#### `GET /v1/shipments` — AFMS-519

| Query | Arti |
|---|---|
| `period`, `from`, `to` | terhadap `date` surat jalan |
| `status` | `shipment_status` (chip & kartu KPI) |
| `q` | nomor surat jalan, nama customer, `driver_name`, `vehicle`, `plate_number` |
| `customer_id` | sheet `Saring customer` |
| `sort` | bawaan `-date,-number` |

```json
{ "data": [ { "id": "0193…", "number": null, "status": "not_departed",
              "delivery_note": { "number": "SJ-2026-11-0006", "can_open": false }, "type": "meat_product",
              "customer_name": "RM Sate Barokah", "date": "2026-11-13",
              "destination": "Jl. Contoh No. 11, Boyolali", "destination_city": "Boyolali",
              "driver_name": "Rahmat", "vehicle": "Mobil Chiller", "plate_number": "AD 9012 CD",
              "shipped_qty": "1", "shipped_weight_g": 20000, "received_qty": null, "received_weight_g": null,
              "qty_diff": null, "weight_diff_g": null, "has_variance": false, "allowed_actions": ["depart"] } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 27 },
  "summary": { "not_departed_count": 1, "in_transit_count": 1, "received_count": 25 } }
```
- `summary` (3 kartu KPI) ikut `period`, `q`, `customer_id` tetapi **tidak ikut `status`** (kartu berfungsi sebagai saringan cepat). `received_count` = `received` + `completed` ⚠ A-17.
- Pengiriman `cancelled` dan milik surat jalan `void` tidak tampil kecuali diminta `status=cancelled`.
- `allowed_actions` per butir (tombol di kartu): butuh `shipment.manage`; `management` → `[]`.

#### `GET /v1/shipments/{id}` — AFMS-520

```json
{ "data": { "id": "0193…", "number": "KIRIM-2026-11-0009", "status": "received",
  "delivery_note": { "id": "0193…", "number": "SJ-2026-11-0004", "status": "issued", "can_open": true },
  "type": "meat_product", "customer_name": "CV Daging Segar Jogja", "date": "2026-11-08",
  "destination": "Jl. Contoh No. 14, Yogyakarta", "destination_city": "Yogyakarta",
  "driver_name": "Rahmat", "vehicle": "Mobil Chiller", "plate_number": "AD 9012 CD",
  "shipped_qty": "2", "shipped_weight_g": 35000, "received_qty": "2", "received_weight_g": 34700,
  "qty_diff": "0", "weight_diff_g": -300, "has_variance": true,
  "variance": { "number": "SELISIH-2026-11-0003", "qty_diff": "0", "weight_diff_g": -300 },
  "items": [ { "id": "0193…", "seq": 1, "title": "Daging Paha", "subtitle": "No. 00012 · Freezer 1 · F1-A", "unit": "pcs",
               "shipped_qty": "1", "shipped_weight_g": 20000, "received_qty": "1", "received_weight_g": 19700, "is_different": true } ],
  "invoice": { "id": "0193…", "number": "INV-2026-11-0004", "status": "paid", "can_open": true },
  "sales_order": { "id": "0193…", "number": "SO-2026-11-0004", "status": "shipped", "can_open": true },
  "departed_at": "2026-11-08T07:30:00+07:00", "received_at": "2026-11-08T11:10:00+07:00",
  "recipient_name": "Pak Hasan", "receive_note": null, "created_by": { "id": "0193…", "name": "Sarah Wulandari" }, "note": null,
  "allowed_actions": ["complete", "view_pdf"] } }
```
Bila penerimaan diisi mode `total_only`, `items[].received_*` bernilai `null` dan `is_different: false`; perbandingan hanya di tingkat total.

#### `POST /v1/shipments/{id}/depart` 🔁 — tombol `Berangkat`

Body kosong `{}` (waktu berangkat = waktu server). Syarat: status `not_departed`, surat jalan `issued`. Dalam satu transaksi:

1. Pengiriman → `in_transit`; `number` `KIRIM-…` dibuat; `departed_at` diisi.
2. **Stok cold storage keluar** untuk baris `product` (gram / qty sesuai baris surat jalan) dan `carcass` (utuh, karkas menjadi terjual); kartu stok mencatat rujukan surat jalan. Stok **tidak boleh minus**.
3. Baris `livestock`: ternak berstatus **keluar**, catatan Ternak Keluar `KELUAR-…` bersumber *penjualan* dibuat otomatis, populasi blok/kandang berkurang (⚠ A-18).
4. SO terkait → `shipped`.
5. Baris `manual` tidak punya efek stok.

| HTTP | `error.code` | Kapan | Pesan |
|---|---|---|---|
| 409 | `state_conflict` | sudah berangkat / surat jalan `void` / pengiriman batal | ⚠ `Pengiriman sudah berangkat atau dibatalkan.` |
| 422 | `insufficient_stock` | stok fisik kurang dari yang dikirim | ⚠ `Stok {nama produk} tidak cukup untuk dikirim.` |
| 422 | `period_closed` | tanggal berangkat di periode tertutup | ⚠ `Tanggal berada di periode yang sudah ditutup.` |

Respons `200` + `ShipmentDetail`.

#### `POST /v1/shipments/{id}/receive` 🔁 — sheet `Konfirmasi Diterima Customer`

| Field | Tipe | Wajib | Validasi | Pesan galat |
|---|---|---|---|---|
| `recipient_name` | string | ya | 1–80 setelah trim | `Nama penerima wajib diisi.` |
| `received_at` | datetime | tidak | bawaan sekarang; ≥ `departed_at`; tidak di masa depan (toleransi 5 menit) | ⚠ `Waktu diterima tidak boleh sebelum berangkat.` · ⚠ `Waktu diterima tidak boleh melewati saat ini.` |
| `mode` | `receive_mode` | ya | | ⚠ `Cara mengisi tidak dikenal.` |
| `items` | array | ya bila `per_item` | tepat satu entri untuk **setiap** item pengiriman | ⚠ `Isi penerimaan untuk semua item.` |
| `items[].item_id` | uuid | ya | item milik pengiriman ini, tidak ganda | ⚠ `Item tidak ada di pengiriman ini.` |
| `items[].received_qty` | qty | ya | ≥ 0 (boleh lebih besar dari dikirim) | ⚠ `Qty diterima tidak boleh kurang dari 0.` |
| `items[].received_weight_g` | gram | ya | ≥ 0 | ⚠ `Bobot diterima tidak boleh kurang dari 0.` |
| `total_received_qty` | qty | ya bila `total_only` | ≥ 0 | ⚠ `Total qty diterima wajib diisi.` |
| `total_received_weight_g` | gram | ya bila `total_only` | ≥ 0 | ⚠ `Total bobot diterima wajib diisi.` |
| `note` | string \| null | tidak | ≤ 500 (Catatan penerimaan) | ⚠ `Catatan terlalu panjang.` |

Field milik mode lain yang ikut dikirim → `422 validation_failed` (`not_allowed`).

Aturan & efek:

1. Syarat status `in_transit`; hasil → `received`, `received_at`, `recipient_name` tersimpan.
2. Server menghitung total diterima (mode `per_item`: Σ baris) dan selisih terhadap yang dikirim (qty dan gram).
3. **Selisih tidak memblokir.** Bila `qty_diff ≠ 0` atau `weight_diff_g ≠ 0`, server membuat catatan `SELISIH-YYYY-MM-NNNN` (tindak lanjut di web) dan respons memuat `variance` + `warnings`: `{ "code": "shipment_variance", "message": "Selisih −1 qty · −39,0 kg. Dicatat otomatis untuk ditindaklanjuti." }`.
4. Tidak ada koreksi stok, ternak, maupun invoice otomatis akibat selisih (⚠ A-19).
5. `completion_state` SO dievaluasi ulang.

Galat khusus: `409 state_conflict` ⚠ `Pengiriman belum berangkat atau sudah diterima.` Respons `200` + `ShipmentDetail`.

#### `POST /v1/shipments/{id}/complete` 🔁 — tombol `Selesai`

Body kosong. `received` → `completed` (menutup pengiriman; tidak mengubah SO). Status lain → `409 state_conflict` ⚠ `Pengiriman belum diterima customer.` Respons `200` + `ShipmentDetail`.

`allowed_actions` pengiriman (butuh `shipment.manage`): `not_departed` → `depart` · `in_transit` → `receive` · `received` → `complete` · `completed`/`cancelled` → tidak ada. `view_pdf` ditambahkan di detail untuk semua yang punya `shipment.view`.

---

### 5.9 Jasa Aqiqah & Pupuk — `GET /v1/services` (AFMS-521)

Daftar **baris jasa** (`item_type = service`) di sales order, satu butir per baris SO.

| Query | Wajib | Arti |
|---|---|---|
| `kind` | ya | `aqiqah` \| `fertilizer` (tab) |
| `q` | tidak | nomor SO, nama customer |
| `limit`, `cursor` | | urutan `-order_date,-number` |

```json
{ "data": [ { "sales_order": { "id": "0193…", "number": "SO-2026-11-0011", "status": "proposed", "can_open": true },
              "customer_name": "Bapak Hendra", "order_date": "2026-11-13", "kind": "aqiqah", "service_name": "Jasa Potong Aqiqah",
              "qty": "2", "unit": "ekor", "unit_price": 150000, "subtotal_amount": 300000, "invoice": null } ],
  "page": { "next_cursor": "eyJ…", "has_more": true, "total": 18 },
  "summary": {
    "aqiqah_this_month": { "amount": 1050000, "order_count": 2, "qty": "7", "unit": "ekor", "quantities": [ { "qty": "7", "unit": "ekor" } ] },
    "fertilizer_this_month": { "amount": 1500000, "order_count": 2, "qty": "100", "unit": "karung/plastik PE",
                               "quantities": [ { "qty": "60", "unit": "karung" }, { "qty": "40", "unit": "plastik PE" } ] },
    "filtered": { "order_count": 18, "qty": "63", "unit": "ekor", "quantities": [ { "qty": "63", "unit": "ekor" } ], "amount": 9450000 } } }
```
- `invoice`: `DocRef` bila SO sudah di-submit; `null` → `Belum di-submit, belum ada invoice`.
- `summary.*_this_month` (2 kartu atas) selalu untuk bulan berjalan dan **kedua** jenis, tidak ikut `kind`/`q`; `summary.filtered` ikut `kind` + `q`. SO `cancelled` tidak dihitung dan tidak ditampilkan. Semua `amount`, `unit_price`, `subtotal_amount` 💰.
- **Satuan di `summary`** mengikuti satuan yang tersimpan di baris SO, bukan nilai tetap. `quantities` = jumlah per satuan (terbesar dulu; `[]` bila tanpa order). `qty` = jumlah semuanya; `unit` = satuan yang dipakai, digabung `/` bila lebih dari satu (mis. `karung/plastik PE`) supaya jumlah campuran tidak berlabel satu satuan. Tanpa order, `unit` = satuan jasa aktif jenis itu di master; master kosong → `""`. `order_count` tidak menghitung ganda order yang memuat dua satuan. `quantities` dan `filtered.unit` baru (Des 2026), tambahan saja.
- Tanpa endpoint tulis: order baru dibuat lewat `POST /v1/sales-orders` dengan baris `service` (FAB dari izin `sales.manage`). Catatan lama pra-penggabungan hanya di web.

---

### 5.10 Lookup (konvensi §10)

Bentuk dasar `{ id, label, sublabel, disabled }`; modul ini menambah field terstruktur agar aplikasi bisa memformat tanggal/rupiah sendiri.

#### `GET /v1/lookups/customers` — sheet `Pilih Customer`, sheet saring daftar

Query: `q` (nama, perusahaan, telepon), `include_inactive` (bawaan `false`; `true` untuk sheet saring), `limit`, `cursor`. Urut nama.

```json
{ "data": [ { "id": "0193…", "label": "Aqiqah Berkah", "sublabel": "Solo", "disabled": false,
              "type": "corporate", "city": "Solo", "address": "Jl. Contoh No. 10, Solo", "is_active": true } ],
  "page": { "next_cursor": null, "has_more": false, "total": 8 } }
```
`address` dipakai mengisi otomatis `Tujuan / alamat kirim` di AFMS-514. Aplikasi menyusun keterangan `{jenis} · {kota}` dari `type` + `city`. Tanpa field uang.

#### `GET /v1/lookups/open-invoices` — sheet `Pilih Invoice`

Hanya invoice dengan sisa > 0 dan tidak batal (`unpaid`, `partially_paid`, `overdue`). Query: `q` (nomor, nama customer), `customer_id`, `limit`, `cursor`. Urutan **jatuh tempo terdekat di atas** (`due_date` menaik).

`scope` (opsional): `outstanding` (bawaan, aturan di atas) · `deliverable` = pemilih invoice di Buat Surat Jalan (AFMS-514). `deliverable` memuat invoice yang **barangnya belum dibuatkan surat jalan**, termasuk yang sudah `paid`: tidak batal, punya minimal satu baris barang (ternak, produk, karkas), belum punya surat jalan `issued`, dan Sales Order-nya belum `completed`/`cancelled`. Urutannya `invoice_date` terbaru di atas. Nilai lain → `400 bad_request`. Bentuk butir sama.

```json
{ "data": [ { "id": "0193…", "label": "INV-2026-10-0019", "sublabel": "Aqiqah Berkah", "disabled": false,
              "customer_name": "Aqiqah Berkah", "due_date": "2026-11-06", "is_overdue": true, "status": "overdue",
              "total_amount": 8600000, "paid_amount": 3000000, "outstanding_amount": 5600000 } ],
  "page": { "next_cursor": null, "has_more": false, "total": 5 } }
```
`page.total` → subjudul `5 invoice belum lunas · jatuh tempo terdekat di atas`. Tiga nilai rupiah 💰 mengisi strip `Total invoice · Sudah dibayar · Sisa tagihan` dan nominal bawaan. Prefill dari Detail Invoice/Kwitansi (`catat_pembayaran?invoiceId=`) memakai `GET /v1/invoices/{id}`.

#### `GET /v1/lookups/payment-methods`

Daftar tetap, tanpa paging: `[{ "id": "cash", "label": "Tunai" }, { "id": "transfer", "label": "Transfer Bank", "is_default": true }, { "id": "qris", "label": "QRIS" }, { "id": "giro", "label": "Giro/Cek" }, { "id": "other", "label": "Lainnya" }]` (masing-masing `disabled: false`). `id` = nilai enum `payment_method` (pengecualian dari aturan ID UUID karena daftar ini enum).

**Driver / kendaraan:** spesifikasi AFMS-514 memakai **teks bebas** (`Driver`, `Akomodasi`, `Nomor polisi`), sehingga **tidak ada lookup** driver/kendaraan.

## 6. Rantai status lintas dokumen (ringkasan aturan bisnis)

| Pemicu (endpoint) | SO | Nota Timbang | Invoice | Kwitansi | Surat Jalan | Pengiriman | Efek lain |
|---|---|---|---|---|---|---|---|
| `POST /sales-orders` `save_draft` | `draft` | — | — | — | — | — | ternak/karkas terkunci untuk order ini |
| `…` `propose` / `POST …/propose` | `proposed` | — | — | — | — | — | — |
| `…` `submit` / `POST …/submit` | `processing` | `completed` | `unpaid` | — (terbit per pembayaran, §3) | — | — | Timbang Jual (bila bobot beda); stok produk *dipesan*; pendapatan tercatat |
| `POST /payments` (sebagian) | — | — | `partially_paid` | terbit baru: `down_payment` | — | — | — |
| `POST /payments` (lunas/lebih) | `completion_state` dievaluasi | — | `paid` | terbit baru: `paid` | — | — | `overpaid_amount` bila lebih |
| *(waktu berjalan)* | — | — | `overdue` (turunan) | — | — | — | dihitung saat baca, tanpa job |
| `POST /delivery-notes` | — | — | — | — | `issued` | `not_departed` | — |
| `POST …/depart` | `shipped` | — | — | — | — | `in_transit` | stok cold storage keluar; karkas terjual; ternak keluar (`KELUAR-…`) |
| `POST /shipments/{id}/receive` | `completion_state` dievaluasi | — | — | — | — | `received` | `SELISIH-…` bila ada selisih |
| `POST /shipments/{id}/complete` | — | — | — | — | — | `completed` | — |
| `POST /sales-orders/{id}/complete` | `completed` | — | — | — | — | — | syarat: semua invoice `paid` + pengiriman `received`/`completed` |

Urutan pembayaran dan pengiriman **bebas** (boleh kirim dulu baru bayar, atau sebaliknya). Semua transisi diputuskan server; setelah aksi apa pun aplikasi memuat ulang detail.

## 7. Asumsi & pertanyaan

Semua butir di bawah adalah keputusan dokumen ini yang **tidak dinyatakan** spesifikasi layar (⚠). Enam teratas paling menentukan.

| # | Topik | Keputusan di sini | Pertanyaan / alternatif |
|---|---|---|---|
| A-1 ⚠ | Izin `management` & `cold-storage` | Diasumsikan seperti tabel §2.1. Aksi tulis memakai `customer.manage`, `sales.manage`, `payment.manage`, `shipment.manage` (tercakup `domain.*` milik `finance`). | Mohon daftar izin resmi kedua peran (RBAC.md §2 belum mendefinisikan). Apakah `cold-storage` perlu `customer.view`? |
| A-2 ⚠ | Rupiah customer untuk `farm-manager` | Field 💰 customer (piutang, total pembelian, nominal riwayat) hanya dengan `finance.view` → `farm-manager` **tidak** menerimanya; `sort=-receivable_amount` → `403`. Dipilih karena paling konservatif. | Artboard `Customer-Manajer` / `Detail-Customer-Manajer` menggambar piutang dan urut *Piutang terbesar* untuk farm-manager. Bila itu yang dimaksud, 💰 customer dibuka oleh `customer.view`. Mana yang berlaku? |
| A-3 ⚠ | Lahirnya pengiriman | Pengiriman dibuat saat surat jalan terbit (`not_departed`, tanpa nomor); nomor `KIRIM-…` diberi saat berangkat. Mendamaikan AFMS-515 (“Berhasil → server membuat catatan Pengiriman”) dengan AFMS-519 (daftar memuat *Belum Berangkat*). | Setuju? Atau `KIRIM-…` dibuat sejak surat jalan terbit? |
| A-4 ⚠ | Submit dari status `proposed` | API mengizinkan `submit` dari `draft` dan `proposed`; `allowed_actions` SO `proposed` berisi `submit`. | Bilah bawah AFMS-506 hanya digambar untuk Draft. Apakah SO *Diajukan* di-submit dari HP, atau menunggu persetujuan di web (maka `allowed_actions` kosong)? Siapa yang menyetujui pengajuan? |
| A-5 ⚠ | `sale_type` | Diturunkan per tipe baris (termasuk `meat_cut`, `carcass`, `fertilizer`). | Langkah 4 hanya menyebut Hewan Hidup / Jasa Potong Aqiqah / Campuran, tetapi daftar memuat *Daging Potong* dan *Karkas*. Order pupuk saja berlabel apa? Produk satuan saja (kepala/kaki) = `mixed`? |
| A-18 ⚠ | Kapan ternak berstatus keluar | Saat `depart` (bersamaan dengan stok keluar), dibuat `KELUAR-…` sumber penjualan. Antara submit dan berangkat ternak tetap aktif tetapi terkunci untuk SO lain. | Atau saat submit SO / saat diterima customer? Apakah ternak terkunci masih boleh ditimbang, dimutasi, dicatat sakit/mati? |
| A-6 ⚠ | Nota timbang untuk order tanpa ternak | Tetap dibuat (0 ekor) karena spesifikasi menyebut tiga dokumen “sekaligus”. | Atau nota hanya untuk order berisi ternak (`document_flow.weigh_note = null`)? |
| A-7 ⚠ | Termin & jatuh tempo | `term_days` dari pengaturan farm/customer (web); wizard tidak punya field termin. `overdue` dihitung saat baca. | Sumber termin: per customer atau global? Bawaan 14 hari? |
| A-8 ⚠ | Surat jalan per invoice | Maksimal satu surat jalan `issued` per invoice; baris jasa/custom tidak ikut prefill; surat jalan mandiri hanya berisi baris manual (tanpa efek stok). | Perlukah pengiriman parsial (beberapa SJ per invoice)? Bolehkah SJ mandiri memilih ternak/stok? |
| A-9 ⚠ | Kota tujuan | `destination_city` / `city` dikirim sebagai field terpisah (untuk `ke Boyolali`, `{jenis} · {kota}`), padahal form customer hanya punya `Alamat`. | Tambah field kota di master customer (web), atau server mengurai dari alamat? Sementara `null` bila tak diketahui. |
| A-10 ⚠ | `summary` daftar customer | Tidak ikut `q`/`type` (angka seluruh farm). | Atau ikut saringan seperti modul lain? |
| A-11 ⚠ | Validasi customer | Tanpa keunikan nama/telepon; batas panjang dan format telepon ditetapkan di sini. | Perlukah cek duplikat (nama + telepon)? |
| A-12 ⚠ | `Batch penjualan` | `sales_batch_number` hanya dibaca, `null` bila tak ada; tidak bisa diisi dari aplikasi. | Dari mana asalnya (pengelompokan di web)? |
| A-13 ⚠ | Dokumen batal di `summary` | Tidak dijumlahkan ke bobot/rupiah kecuali status batal dipilih eksplisit; tetap masuk hitungan jumlah dokumen pada invoice. | Konfirmasi aturan hitung strip untuk dokumen batal. |
| A-14 ⚠ | Draft tanpa item | `save_draft` tetap mewajibkan customer tetapi boleh tanpa item. | Atau draft juga wajib ≥ 1 item (wizard memaksa `Tambahkan minimal satu item.` di langkah 2)? |
| A-15 ⚠ | `print_count` kwitansi | Bertambah tiap PDF kwitansi diminta. | Atau hanya saat dicetak dari web? |
| A-16 ⚠ | Kelebihan bayar | Dicatat sebagai `overpaid_amount`; invoice `paid`; tanpa saldo kredit customer otomatis. | Perlakuan akuntansi: titipan/kredit customer, atau pengembalian manual? |
| A-17 ⚠ | KPI `Sudah diterima` | `received_count` = `received` + `completed`. | Atau hanya `received`? Pil `Closed` di tab riwayat customer = status `completed`? |
| A-19 ⚠ | Dampak selisih penerimaan | Hanya membuat `SELISIH-…`; tidak mengoreksi invoice/stok/ternak. Status tetap `received` (tanpa status khusus *diterima dengan selisih*; ditandai `has_variance`). | Apakah selisih perlu nota kredit/penyesuaian invoice otomatis? |
| A-20 ⚠ | Kunci stok produk | Ternak & karkas terkunci sejak draft; stok produk baru *dipesan* saat submit dan dicek ulang saat submit serta berangkat. | Perlukah reservasi stok produk sejak draft? |
| A-21 ⚠ | Pesan galat bertanda ⚠ | Kalimat baru bergaya spesifikasi untuk kasus yang tidak punya copy (panjang teks, konflik status, stok). | Mohon ditinjau tim produk sebelum masuk `strings.xml`/katalog pesan server. |
| A-22 ⚠ | Pembulatan subtotal | `weight_g × harga ÷ 1000` dibulatkan setengah ke atas per baris. | Konfirmasi aturan pembulatan (per baris vs total). |
