# Data dummy domain 05 — Penjualan

Data fiktif untuk `FakeRepository` AFMS Mobile (kontrak: `afms-api/docs/endpoints/05-penjualan.md`, `afms-api/docs/API-CONVENTIONS.md`). Setiap berkas = **satu respons HTTP persis** (`{"data":…}`, `{"data":[…],"page":{…},"summary":{…}}`, `{"error":{…}}`, opsional `warnings`). Nama berkas: `<resource>.<op>[.<varian>].json`.

- **Tanggal acuan "hari ini" = 2026-11-13** (Asia/Jakarta). Status `overdue` dan `overdue_days` dihitung terhadap tanggal itu, bukan tanggal sistem.
- Uang = int64 rupiah, bobot = int64 gram, tanggal ISO 8601, waktu `+07:00`.
- **Daftar penuh** (mis. `invoices.list`) memuat semua baris dalam satu halaman (`has_more=false`). Varian `*.page1` / `*.page2` memperagakan paging (`has_more=true`, `next_cursor` opak); `summary` dan `page.total` identik dengan daftar penuh (summary mengikuti saringan, bukan halaman).
- "kosong belum ada data" = berkas `*.empty`; "kosong karena saringan" = berkas `*.search-no-match` (atau chip tanpa hasil seperti `payments.list.method-other`); teks layar keduanya berbeda.
- Respons **POST/PATCH/aksi** adalah **skenario hipotetis**: hasilnya tidak tercermin di berkas daftar/detail lain (mis. `payments.create.201-full` melunasi INV-2026-10-0019, tetapi `invoices.get.inv-2026-10-0019` tetap Jatuh Tempo). Nomor yang dibuat server memakai "nomor berikutnya": SO-2026-11-0014, SJ-2026-11-0007, BAYAR-2026-11-0009, KIRIM-2026-11-0011, SELISIH-2026-11-0004; ID entitas baru di rentang 42xxx.
- Peran: berkas tanpa akhiran peran = `finance`/`super-admin`. `management`: data identik dengan `allowed_actions: []` (berkas `*.management` hanya contoh; daftar SO/invoice/dst. identik dengan finance karena butir daftar tidak memuat `allowed_actions`, kecuali pengiriman → `shipments.list.management`). `farm-manager`: hanya `customer.view` (field 💰 dihilangkan, baris riwayat `can_open:false`; modul lain `*.403`). `cold-storage`: hanya `/v1/shipments*` (`*.cold-storage`). `abk`: seluruh modul 403 (`customers.list.403` mewakili).

## Tabel berkas

| Berkas | Method + path | Layar | Varian |
|---|---|---|---|
| `customers.list.json` | `GET /v1/customers` | AFMS-501 | terisi, peran finance/super-admin/management (10 customer, semua halaman) |
| `customers.list.page1.json` | `GET /v1/customers?limit=4` | AFMS-501 | halaman pertama (limit=4, has_more=true) |
| `customers.list.page2.json` | `GET /v1/customers?limit=4&cursor=…` | AFMS-501 | halaman kedua |
| `customers.list.type-reseller.json` | `GET /v1/customers?type=reseller` | AFMS-501 | saringan jenis Reseller (`summary` tetap seluruh farm, ⚠ A-10) |
| `customers.list.inactive.json` | `GET /v1/customers?is_active=false` | AFMS-501 | hanya nonaktif |
| `customers.list.sort-receivable.json` | `GET /v1/customers?sort=-receivable_amount` | AFMS-501 | urut Piutang terbesar (perlu finance.view) |
| `customers.list.search-no-match.json` | `GET /v1/customers?q=zzz` | AFMS-501 | kosong karena saringan (`Tidak ada customer yang cocok`) — `summary` tetap seluruh farm |
| `customers.list.empty.json` | `GET /v1/customers` | AFMS-501 | kosong belum ada data (`Belum ada customer`) |
| `customers.list.farm-manager.json` | `GET /v1/customers` | AFMS-501 | peran farm-manager: field 💰 dihilangkan (⚠ A-2) |
| `customers.list.sort-receivable.farm-manager.403.json` | `GET /v1/customers?sort=-receivable_amount` | AFMS-501 | farm-manager tanpa finance.view → 403 |
| `customers.list.403.json` | `GET /v1/customers` | AFMS-501 | ABK: seluruh modul 403 |
| `customers.get.bu-sarah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002006` | AFMS-502 | customer baru tanpa riwayat (`Tidak ada yang jatuh tempo`) |
| `customers.get.bu-tini.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002003` | AFMS-502 | finance |
| `customers.get.catering-amanah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000040003` | AFMS-502 | finance |
| `customers.get.cv-daging-segar-jogja.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002001` | AFMS-502 | finance |
| `customers.get.pak-dian.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002005` | AFMS-502 | finance |
| `customers.get.pak-hadi-wijaya.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002004` | AFMS-502 | finance |
| `customers.get.pt-aqiqah-berkah-nusantara.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002` | AFMS-502 | terisi, ada jatuh tempo |
| `customers.get.rm-sate-barokah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000040001` | AFMS-502 | finance |
| `customers.get.toko-pupuk-subur.json` | `GET /v1/customers/01930000-0000-7000-8000-000000040004` | AFMS-502 | nonaktif (tanpa aksi create_sales_order) |
| `customers.get.yayasan-dompet-peduli.json` | `GET /v1/customers/01930000-0000-7000-8000-000000040002` | AFMS-502 | finance |
| `customers.get.pt-aqiqah-berkah-nusantara.farm-manager.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002` | AFMS-502 | farm-manager: tanpa 💰, allowed_actions [] |
| `customers.get.pt-aqiqah-berkah-nusantara.management.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002` | AFMS-502 | management: semua 💰, allowed_actions [] |
| `customers.get.404.json` | `GET /v1/customers/{id}` | AFMS-502 | tidak ditemukan / farm lain |
| `customers.invoices.pt-aqiqah-berkah-nusantara.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/invoices` | AFMS-502 | tab riwayat invoices, finance |
| `customers.invoices.pt-aqiqah-berkah-nusantara.farm-manager.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/invoices` | AFMS-502 | tab invoices, farm-manager: tanpa id & tanpa nominal, can_open=false |
| `customers.invoices.bu-sarah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002006/invoices` | AFMS-502 | tab invoices kosong (customer baru) |
| `customers.sales-orders.pt-aqiqah-berkah-nusantara.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/sales-orders` | AFMS-502 | tab riwayat sales-orders, finance |
| `customers.sales-orders.pt-aqiqah-berkah-nusantara.farm-manager.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/sales-orders` | AFMS-502 | tab sales-orders, farm-manager: tanpa id & tanpa nominal, can_open=false |
| `customers.sales-orders.bu-sarah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002006/sales-orders` | AFMS-502 | tab sales-orders kosong (customer baru) |
| `customers.payments.pt-aqiqah-berkah-nusantara.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/payments` | AFMS-502 | tab riwayat payments, finance |
| `customers.payments.pt-aqiqah-berkah-nusantara.farm-manager.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/payments` | AFMS-502 | tab payments, farm-manager: tanpa id & tanpa nominal, can_open=false |
| `customers.payments.bu-sarah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002006/payments` | AFMS-502 | tab payments kosong (customer baru) |
| `customers.shipments.pt-aqiqah-berkah-nusantara.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/shipments` | AFMS-502 | tab riwayat shipments, finance |
| `customers.shipments.pt-aqiqah-berkah-nusantara.farm-manager.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002002/shipments` | AFMS-502 | tab shipments, farm-manager: tanpa id & tanpa nominal, can_open=false |
| `customers.shipments.bu-sarah.json` | `GET /v1/customers/01930000-0000-7000-8000-000000002006/shipments` | AFMS-502 | tab shipments kosong (customer baru) |
| `customers.invoices.rm-sate-barokah.page1.json` | `GET /v1/customers/01930000-0000-7000-8000-000000040001/invoices?limit=2` | AFMS-502 | riwayat invoice dengan paging (has_more) |
| `customers.create.201.json` | `POST /v1/customers` | AFMS-503 | berhasil dibuat (customer hipotetis, tidak ada di daftar) |
| `customers.create.422-validation.json` | `POST /v1/customers` | AFMS-503 | galat validasi field |
| `customers.create.403.management.json` | `POST /v1/customers` | AFMS-503 | management/farm-manager: tanpa customer.manage |
| `customers.update.200.json` | `PATCH /v1/customers/01930000-0000-7000-8000-000000002005` | AFMS-503 | ubah parsial berhasil (version naik) |
| `customers.update.409-stale.json` | `PATCH /v1/customers/{id}` | AFMS-503 | version usang |
| `customers.update.422-validation.json` | `PATCH /v1/customers/{id}` | AFMS-503 | galat validasi |
| `sales-orders.list.json` | `GET /v1/sales-orders` | AFMS-504 | terisi (20 SO, semua status; batal tidak dijumlahkan ke summary, ⚠ A-13) |
| `sales-orders.list.page1.json` | `GET /v1/sales-orders?limit=8` | AFMS-504 | halaman pertama (has_more=true), summary mencakup seluruh hasil saringan |
| `sales-orders.list.page2.json` | `GET /v1/sales-orders?limit=8&cursor=…` | AFMS-504 | halaman kedua |
| `sales-orders.list.status-draft.json` | `GET /v1/sales-orders?status=draft` | AFMS-504 | chip Draft |
| `sales-orders.list.status-proposed.json` | `GET /v1/sales-orders?status=proposed` | AFMS-504 | chip Diajukan |
| `sales-orders.list.status-processing.json` | `GET /v1/sales-orders?status=processing` | AFMS-504 | chip Diproses |
| `sales-orders.list.status-shipped.json` | `GET /v1/sales-orders?status=shipped` | AFMS-504 | chip Dikirim |
| `sales-orders.list.status-completed.json` | `GET /v1/sales-orders?status=completed` | AFMS-504 | chip Selesai |
| `sales-orders.list.status-cancelled.json` | `GET /v1/sales-orders?status=cancelled` | AFMS-504 | chip Dibatalkan (batal ikut dijumlahkan karena dipilih eksplisit) |
| `sales-orders.list.this-month.json` | `GET /v1/sales-orders?period=this_month` | AFMS-504 | periode Bulan Ini |
| `sales-orders.list.last-month.json` | `GET /v1/sales-orders?period=last_month` | AFMS-504 | periode Bulan Lalu |
| `sales-orders.list.customer-aqiqah.json` | `GET /v1/sales-orders?customer_id=01930000-0000-7000-8000-000000002002` | AFMS-504 | saring customer |
| `sales-orders.list.sale-type-live-animal.json` | `GET /v1/sales-orders?sale_type=live_animal` | AFMS-504 | saring jenis Hewan Hidup |
| `sales-orders.list.search-no-match.json` | `GET /v1/sales-orders?q=zzz` | AFMS-504 | kosong karena saringan (`Tidak ada sales order yang cocok`) |
| `sales-orders.list.empty.json` | `GET /v1/sales-orders` | AFMS-504 | kosong belum ada data (`Belum ada sales order`) |
| `sales-orders.list.403.json` | `GET /v1/sales-orders` | AFMS-504 | farm-manager / cold-storage / ABK: tanpa sales.view → 403 |
| `sales-orders.get.so-2026-11-0013.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040101` | AFMS-506 | SO-2026-11-0013 · status draft · completion_state no_invoice |
| `sales-orders.get.so-2026-11-0012.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040102` | AFMS-506 | SO-2026-11-0012 · status draft · completion_state no_invoice |
| `sales-orders.get.so-2026-11-0011.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040103` | AFMS-506 | SO-2026-11-0011 · status proposed · completion_state no_invoice |
| `sales-orders.get.so-2026-11-0010.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040104` | AFMS-506 | SO-2026-11-0010 · status processing · completion_state ready |
| `sales-orders.get.so-2026-11-0009.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040105` | AFMS-506 | SO-2026-11-0009 · status processing · completion_state invoice_unpaid |
| `sales-orders.get.so-2026-11-0008.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040106` | AFMS-506 | SO-2026-11-0008 · status completed · completion_state completed |
| `sales-orders.get.so-2026-11-0007.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040107` | AFMS-506 | SO-2026-11-0007 · status shipped · completion_state invoice_unpaid |
| `sales-orders.get.so-2026-11-0006.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040108` | AFMS-506 | SO-2026-11-0006 · status shipped · completion_state invoice_unpaid |
| `sales-orders.get.so-2026-11-0005.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040109` | AFMS-506 | SO-2026-11-0005 · status cancelled · completion_state cancelled |
| `sales-orders.get.so-2026-11-0004.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040110` | AFMS-506 | SO-2026-11-0004 · status shipped · completion_state invoice_unpaid |
| `sales-orders.get.so-2026-11-0003.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040111` | AFMS-506 | SO-2026-11-0003 · status completed · completion_state completed |
| `sales-orders.get.so-2026-11-0002.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040112` | AFMS-506 | SO-2026-11-0002 · status completed · completion_state completed |
| `sales-orders.get.so-2026-11-0001.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040113` | AFMS-506 | SO-2026-11-0001 · status processing · completion_state not_delivered |
| `sales-orders.get.so-2026-10-0027.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040114` | AFMS-506 | SO-2026-10-0027 · status completed · completion_state completed |
| `sales-orders.get.so-2026-10-0024.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040115` | AFMS-506 | SO-2026-10-0024 · status completed · completion_state completed |
| `sales-orders.get.so-2026-10-0022.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040116` | AFMS-506 | SO-2026-10-0022 · status completed · completion_state completed |
| `sales-orders.get.so-2026-10-0021.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040117` | AFMS-506 | SO-2026-10-0021 · status completed · completion_state completed |
| `sales-orders.get.so-2026-10-0019.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040118` | AFMS-506 | SO-2026-10-0019 · status shipped · completion_state invoice_unpaid |
| `sales-orders.get.so-2026-10-0016.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040119` | AFMS-506 | SO-2026-10-0016 · status cancelled · completion_state cancelled |
| `sales-orders.get.so-2026-10-0014.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040120` | AFMS-506 | SO-2026-10-0014 · status completed · completion_state completed |
| `sales-orders.get.so-2026-11-0012.management.json` | `GET /v1/sales-orders/01930000-0000-7000-8000-000000040102` | AFMS-506 | management: baca saja, allowed_actions [] |
| `sales-orders.get.403.json` | `GET /v1/sales-orders/{id}` | AFMS-506 | tanpa sales.view |
| `sales-orders.get.404.json` | `GET /v1/sales-orders/{id}` | AFMS-506 | tidak ditemukan |
| `sales-orders.preview.json` | `POST /v1/sales-orders/preview` | AFMS-505 | Hewan Hidup 3 ekor dengan peringatan bobot berbeda (weight_overridden) |
| `sales-orders.preview.mixed.json` | `POST /v1/sales-orders/preview` | AFMS-505 | Campuran (ternak + jasa aqiqah) + ongkir |
| `sales-orders.preview.422-price-missing.json` | `POST /v1/sales-orders/preview` | AFMS-505 | baris tanpa harga efektif |
| `sales-orders.preview.422-insufficient-stock.json` | `POST /v1/sales-orders/preview` | AFMS-505 | berat produk melebihi stok |
| `sales-orders.create.draft.201.json` | `POST /v1/sales-orders` | AFMS-505 | intent=save_draft → draft (SO hipotetis SO-2026-11-0014, campuran) |
| `sales-orders.create.propose.201.json` | `POST /v1/sales-orders` | AFMS-505 | intent=propose → proposed (tanpa dokumen) |
| `sales-orders.create.submit.201.json` | `POST /v1/sales-orders` | AFMS-505 | intent=submit → processing + Nota Timbang + Invoice + Kwitansi terbit sekaligus |
| `sales-orders.create.422-validation-propose.json` | `POST /v1/sales-orders` | AFMS-505 | intent=propose tanpa customer & item |
| `sales-orders.create.422-validation-items.json` | `POST /v1/sales-orders` | AFMS-505 | galat per baris (items.N.…) dan biaya tambahan |
| `sales-orders.create.422-reference-not-found.json` | `POST /v1/sales-orders` | AFMS-505 | ternak tidak ada di farm ini |
| `sales-orders.create.422-livestock-locked.json` | `POST /v1/sales-orders` | AFMS-505 | ternak terkunci di SO lain |
| `sales-orders.create.422-insufficient-stock.json` | `POST /v1/sales-orders` | AFMS-505 | stok produk tidak cukup (galat server) |
| `sales-orders.create.422-out-of-range.json` | `POST /v1/sales-orders` | AFMS-505 | bobot transaksi di luar batas (pesan modul Penimbangan, ⚠ teks asumsi) |
| `sales-orders.create.422-period-closed.json` | `POST /v1/sales-orders` | AFMS-505 | intent=submit di periode tertutup |
| `sales-orders.create.403.json` | `POST /v1/sales-orders` | AFMS-505 | management: tanpa sales.manage |
| `sales-orders.update.200.json` | `PATCH /v1/sales-orders/01930000-0000-7000-8000-000000040102` | AFMS-505 | ubah draft berhasil |
| `sales-orders.update.409-not-draft.json` | `PATCH /v1/sales-orders/{id}` | AFMS-505 | status bukan draft |
| `sales-orders.update.409-stale.json` | `PATCH /v1/sales-orders/{id}` | AFMS-505 | version usang |
| `sales-orders.propose.200.json` | `POST /v1/sales-orders/01930000-0000-7000-8000-000000040101/propose` | AFMS-506 | Ajukan: draft → proposed (SO-2026-11-0013) |
| `sales-orders.propose.409.json` | `POST /v1/sales-orders/{id}/propose` | AFMS-506 | status bukan draft |
| `sales-orders.propose.422-validation.json` | `POST /v1/sales-orders/{id}/propose` | AFMS-506 | draft tanpa item |
| `sales-orders.submit.200.json` | `POST /v1/sales-orders/01930000-0000-7000-8000-000000040103/submit` | AFMS-506 | Submit: proposed → processing + 3 dokumen (SO-2026-11-0011 jasa aqiqah; nota 0 ekor, ⚠ A-6) |
| `sales-orders.submit.409.json` | `POST /v1/sales-orders/{id}/submit` | AFMS-506 | sudah processing/ dibatalkan |
| `sales-orders.submit.422-insufficient-stock.json` | `POST /v1/sales-orders/{id}/submit` | AFMS-506 | stok berubah sejak draft |
| `sales-orders.submit.422-period-closed.json` | `POST /v1/sales-orders/{id}/submit` | AFMS-506 | tanggal order di periode tertutup |
| `sales-orders.submit.422-livestock-unavailable.json` | `POST /v1/sales-orders/{id}/submit` | AFMS-506 | ternak sudah tidak tersedia saat submit |
| `sales-orders.complete.200.json` | `POST /v1/sales-orders/01930000-0000-7000-8000-000000040104/complete` | AFMS-506 | Selesaikan: ready → completed (SO-2026-11-0010) |
| `sales-orders.complete.409-invoice-unpaid.json` | `POST /v1/sales-orders/{id}/complete` | AFMS-506 | completion_state=invoice_unpaid |
| `sales-orders.complete.409-not-delivered.json` | `POST /v1/sales-orders/{id}/complete` | AFMS-506 | completion_state=not_delivered (⚠) |
| `sales-orders.complete.409-no-invoice.json` | `POST /v1/sales-orders/{id}/complete` | AFMS-506 | completion_state=no_invoice |
| `sales-orders.complete.409-cancelled.json` | `POST /v1/sales-orders/{id}/complete` | AFMS-506 | SO dibatalkan |
| `item-sources.livestock.json` | `GET /v1/sales-orders/item-sources/livestock` | AFMS-505 | sheet Pilih Hewan Hidup, halaman 1 (limit=12 dari 17) |
| `item-sources.livestock.page2.json` | `GET /v1/sales-orders/item-sources/livestock?cursor=…` | AFMS-505 | halaman 2 |
| `item-sources.livestock.pen-kandang-1.json` | `GET /v1/sales-orders/item-sources/livestock?pen_id=…` | AFMS-505 | chip kandang Kandang 1 |
| `item-sources.livestock.edit-draft.json` | `GET /v1/sales-orders/item-sources/livestock?exclude_sales_order_id=01930000-0000-7000-8000-000000040102` | AFMS-505 | saat ubah draft: ternak milik draft tetap tampil |
| `item-sources.livestock.search-no-match.json` | `GET /v1/sales-orders/item-sources/livestock?q=zzz` | AFMS-505 | tidak ada yang cocok |
| `item-sources.livestock.empty.json` | `GET /v1/sales-orders/item-sources/livestock` | AFMS-505 | semua ternak terkunci / belum ada data |
| `item-sources.products.json` | `GET /v1/sales-orders/item-sources/products` | AFMS-505 | sheet Produk Cold Storage (FEFO); unit_products kosong (produk satuan dari domain 04, belum ada ID) |
| `item-sources.products.group-meat.json` | `GET /v1/sales-orders/item-sources/products?group=meat` | AFMS-505 | Daging Potong |
| `item-sources.products.group-other.json` | `GET /v1/sales-orders/item-sources/products?group=other` | AFMS-505 | Produk lain |
| `item-sources.products.empty.json` | `GET /v1/sales-orders/item-sources/products?q=zzz` | AFMS-505 | kosong |
| `item-sources.carcasses.json` | `GET /v1/sales-orders/item-sources/carcasses` | AFMS-505 (P-11) | sheet Pilih Karkas |
| `item-sources.carcasses.status-fresh.json` | `GET /v1/sales-orders/item-sources/carcasses?status=fresh` | AFMS-505 (P-11) | hanya Fresh |
| `item-sources.carcasses.empty.json` | `GET /v1/sales-orders/item-sources/carcasses?q=zzz` | AFMS-505 (P-11) | kosong |
| `services.catalog.json` | `GET /v1/services/catalog` | AFMS-505 | sheet Jasa Aqiqah & Pupuk |
| `weigh-notes.list.json` | `GET /v1/weigh-notes` | AFMS-507 | terisi (18 nota: termasuk nota 0 ekor dari SO non-ternak ⚠ A-6, nota batal, nota draft lama tanpa SO) |
| `weigh-notes.list.page1.json` | `GET /v1/weigh-notes?limit=8` | AFMS-507 | halaman pertama |
| `weigh-notes.list.page2.json` | `GET /v1/weigh-notes?limit=8&cursor=…` | AFMS-507 | halaman kedua |
| `weigh-notes.list.status-completed.json` | `GET /v1/weigh-notes?status=completed` | AFMS-507 | chip Selesai |
| `weigh-notes.list.status-draft.json` | `GET /v1/weigh-notes?status=draft` | AFMS-507 | chip Draft (nota lama, bobot belum diisi) |
| `weigh-notes.list.status-cancelled.json` | `GET /v1/weigh-notes?status=cancelled` | AFMS-507 | chip Dibatalkan |
| `weigh-notes.list.customer-aqiqah.json` | `GET /v1/weigh-notes?customer_id=01930000-0000-7000-8000-000000002002` | AFMS-507 | saring customer |
| `weigh-notes.list.search-eartag.json` | `GET /v1/weigh-notes?q=DMB-0101` | AFMS-507 | cari eartag di dalam nota |
| `weigh-notes.list.search-no-match.json` | `GET /v1/weigh-notes?q=zzz` | AFMS-507 | kosong karena saringan |
| `weigh-notes.list.empty.json` | `GET /v1/weigh-notes` | AFMS-507 | kosong belum ada data |
| `weigh-notes.list.403.json` | `GET /v1/weigh-notes` | AFMS-507 | farm-manager/cold-storage/ABK → 403 |
| `weigh-notes.get.nt-2026-11-0010.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040401` | AFMS-508 | NT-2026-11-0010 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-11-0009.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040402` | AFMS-508 | NT-2026-11-0009 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-11-0008.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040403` | AFMS-508 | NT-2026-11-0008 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-11-0007.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040404` | AFMS-508 | NT-2026-11-0007 · completed |
| `weigh-notes.get.nt-2026-11-0006.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040405` | AFMS-508 | NT-2026-11-0006 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-11-0005.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040406` | AFMS-508 | NT-2026-11-0005 · cancelled · 0 ekor |
| `weigh-notes.get.nt-2026-11-0004.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040407` | AFMS-508 | NT-2026-11-0004 · completed |
| `weigh-notes.get.nt-2026-11-0003.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040408` | AFMS-508 | NT-2026-11-0003 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-11-0002.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040409` | AFMS-508 | NT-2026-11-0002 · completed |
| `weigh-notes.get.nt-2026-11-0001.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040410` | AFMS-508 | NT-2026-11-0001 · completed |
| `weigh-notes.get.nt-2026-10-0027.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040411` | AFMS-508 | NT-2026-10-0027 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-10-0024.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040412` | AFMS-508 | NT-2026-10-0024 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-10-0022.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040413` | AFMS-508 | NT-2026-10-0022 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-10-0021.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040414` | AFMS-508 | NT-2026-10-0021 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-10-0019.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040415` | AFMS-508 | NT-2026-10-0019 · completed |
| `weigh-notes.get.nt-2026-10-0016.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040416` | AFMS-508 | NT-2026-10-0016 · cancelled |
| `weigh-notes.get.nt-2026-10-0014.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040417` | AFMS-508 | NT-2026-10-0014 · completed · 0 ekor |
| `weigh-notes.get.nt-2026-10-0009.json` | `GET /v1/weigh-notes/01930000-0000-7000-8000-000000040418` | AFMS-508 | NT-2026-10-0009 · draft · tanpa SO |
| `weigh-notes.get.404.json` | `GET /v1/weigh-notes/{id}` | AFMS-508 | tidak ditemukan |
| `invoices.list.json` | `GET /v1/invoices` | AFMS-509 | terisi (16 invoice; batal masuk jumlah tetapi bukan rupiah) |
| `invoices.list.page1.json` | `GET /v1/invoices?limit=8` | AFMS-509 | halaman pertama |
| `invoices.list.page2.json` | `GET /v1/invoices?limit=8&cursor=…` | AFMS-509 | halaman kedua |
| `invoices.list.status-unpaid.json` | `GET /v1/invoices?status=unpaid` | AFMS-509 | chip Belum Lunas |
| `invoices.list.status-partially-paid.json` | `GET /v1/invoices?status=partially_paid` | AFMS-509 | chip Dibayar Sebagian |
| `invoices.list.status-overdue.json` | `GET /v1/invoices?status=overdue` | AFMS-509 | chip Jatuh Tempo |
| `invoices.list.status-paid.json` | `GET /v1/invoices?status=paid` | AFMS-509 | chip Lunas |
| `invoices.list.status-cancelled.json` | `GET /v1/invoices?status=cancelled` | AFMS-509 | chip Dibatalkan |
| `invoices.list.this-month.json` | `GET /v1/invoices?period=this_month` | AFMS-509 | chip Bulan Ini |
| `invoices.list.last-month.json` | `GET /v1/invoices?period=last_month` | AFMS-509 | chip Bulan Lalu |
| `invoices.list.has-outstanding.json` | `GET /v1/invoices?has_outstanding=true` | AFMS-509 | kartu Total piutang berjalan (sisa > 0) |
| `invoices.list.sort-due-date.json` | `GET /v1/invoices?sort=due_date` | AFMS-509 | urut jatuh tempo |
| `invoices.list.customer-rm-sate-barokah.json` | `GET /v1/invoices?customer_id=01930000-0000-7000-8000-000000040001` | AFMS-509 | saring customer |
| `invoices.list.search-no-match.json` | `GET /v1/invoices?q=zzz` | AFMS-509 | kosong karena saringan (`Tidak ada invoice yang cocok`) |
| `invoices.list.empty.json` | `GET /v1/invoices` | AFMS-509 | kosong belum ada data (`Belum ada invoice`) |
| `invoices.list.403.json` | `GET /v1/invoices` | AFMS-509 | tanpa invoice.view |
| `invoices.get.inv-2026-11-0010.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040501` | AFMS-510 | INV-2026-11-0010 · paid |
| `invoices.get.inv-2026-11-0009.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040502` | AFMS-510 | INV-2026-11-0009 · unpaid |
| `invoices.get.inv-2026-11-0008.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040503` | AFMS-510 | INV-2026-11-0008 · paid |
| `invoices.get.inv-2026-11-0007.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040504` | AFMS-510 | INV-2026-11-0007 · partially_paid |
| `invoices.get.inv-2026-11-0006.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040505` | AFMS-510 | INV-2026-11-0006 · unpaid |
| `invoices.get.inv-2026-11-0005.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040506` | AFMS-510 | INV-2026-11-0005 · cancelled |
| `invoices.get.inv-2026-11-0004.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040507` | AFMS-510 | INV-2026-11-0004 · overdue |
| `invoices.get.inv-2026-11-0003.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040508` | AFMS-510 | INV-2026-11-0003 · paid |
| `invoices.get.inv-2026-11-0002.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040509` | AFMS-510 | INV-2026-11-0002 · paid |
| `invoices.get.inv-2026-11-0001.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040510` | AFMS-510 | INV-2026-11-0001 · paid |
| `invoices.get.inv-2026-10-0027.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040511` | AFMS-510 | INV-2026-10-0027 · paid |
| `invoices.get.inv-2026-10-0024.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040512` | AFMS-510 | INV-2026-10-0024 · paid |
| `invoices.get.inv-2026-10-0022.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040513` | AFMS-510 | INV-2026-10-0022 · paid |
| `invoices.get.inv-2026-10-0021.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040514` | AFMS-510 | INV-2026-10-0021 · paid |
| `invoices.get.inv-2026-10-0019.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040515` | AFMS-510 | INV-2026-10-0019 · overdue |
| `invoices.get.inv-2026-10-0014.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040516` | AFMS-510 | INV-2026-10-0014 · paid |
| `invoices.get.inv-2026-10-0019.management.json` | `GET /v1/invoices/01930000-0000-7000-8000-000000040515` | AFMS-510 | management: baca saja (tanpa record_payment) |
| `invoices.get.404.json` | `GET /v1/invoices/{id}` | AFMS-510 | tidak ditemukan |
| `receipts.list.json` | `GET /v1/receipts` | AFMS-511 | terisi (16 kwitansi) |
| `receipts.list.page1.json` | `GET /v1/receipts?limit=8` | AFMS-511 | halaman pertama |
| `receipts.list.page2.json` | `GET /v1/receipts?limit=8&cursor=…` | AFMS-511 | halaman kedua |
| `receipts.list.status-unpaid.json` | `GET /v1/receipts?status=unpaid` | AFMS-511 | chip Belum Lunas |
| `receipts.list.status-down-payment.json` | `GET /v1/receipts?status=down_payment` | AFMS-511 | chip DP |
| `receipts.list.status-paid.json` | `GET /v1/receipts?status=paid` | AFMS-511 | chip Lunas |
| `receipts.list.status-cancelled.json` | `GET /v1/receipts?status=cancelled` | AFMS-511 | chip Dibatalkan |
| `receipts.list.search-no-match.json` | `GET /v1/receipts?q=zzz` | AFMS-511 | kosong karena saringan |
| `receipts.list.empty.json` | `GET /v1/receipts` | AFMS-511 | kosong belum ada data |
| `receipts.list.403.json` | `GET /v1/receipts` | AFMS-511 | tanpa payment.view |
| `receipts.get.kw-2026-11-0010.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040601` | AFMS-512 | KW-2026-11-0010 · paid |
| `receipts.get.kw-2026-11-0009.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040602` | AFMS-512 | KW-2026-11-0009 · unpaid |
| `receipts.get.kw-2026-11-0008.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040603` | AFMS-512 | KW-2026-11-0008 · paid |
| `receipts.get.kw-2026-11-0007.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040604` | AFMS-512 | KW-2026-11-0007 · down_payment |
| `receipts.get.kw-2026-11-0006.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040605` | AFMS-512 | KW-2026-11-0006 · unpaid |
| `receipts.get.kw-2026-11-0005.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040606` | AFMS-512 | KW-2026-11-0005 · cancelled |
| `receipts.get.kw-2026-11-0004.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040607` | AFMS-512 | KW-2026-11-0004 · unpaid |
| `receipts.get.kw-2026-11-0003.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040608` | AFMS-512 | KW-2026-11-0003 · paid |
| `receipts.get.kw-2026-11-0002.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040609` | AFMS-512 | KW-2026-11-0002 · paid |
| `receipts.get.kw-2026-11-0001.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040610` | AFMS-512 | KW-2026-11-0001 · paid |
| `receipts.get.kw-2026-10-0027.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040611` | AFMS-512 | KW-2026-10-0027 · paid |
| `receipts.get.kw-2026-10-0024.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040612` | AFMS-512 | KW-2026-10-0024 · paid |
| `receipts.get.kw-2026-10-0022.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040613` | AFMS-512 | KW-2026-10-0022 · paid |
| `receipts.get.kw-2026-10-0021.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040614` | AFMS-512 | KW-2026-10-0021 · paid |
| `receipts.get.kw-2026-10-0019.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040615` | AFMS-512 | KW-2026-10-0019 · down_payment |
| `receipts.get.kw-2026-10-0014.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040616` | AFMS-512 | KW-2026-10-0014 · paid |
| `receipts.get.kw-2026-10-0019.management.json` | `GET /v1/receipts/01930000-0000-7000-8000-000000040615` | AFMS-512 | management: tanpa record_payment |
| `receipts.get.404.json` | `GET /v1/receipts/{id}` | AFMS-512 | tidak ditemukan |
| `delivery-notes.list.json` | `GET /v1/delivery-notes` | AFMS-513 | terisi (10 surat jalan, termasuk 1 void) |
| `delivery-notes.list.page1.json` | `GET /v1/delivery-notes?limit=4` | AFMS-513 | halaman pertama |
| `delivery-notes.list.type-live-animal.json` | `GET /v1/delivery-notes?type=live_animal` | AFMS-513 | chip Hewan Hidup |
| `delivery-notes.list.type-meat-product.json` | `GET /v1/delivery-notes?type=meat_product` | AFMS-513 | chip Daging / Produk |
| `delivery-notes.list.status-void.json` | `GET /v1/delivery-notes?status=void` | AFMS-513 | chip Void |
| `delivery-notes.list.search-no-match.json` | `GET /v1/delivery-notes?q=zzz` | AFMS-513 | kosong karena saringan |
| `delivery-notes.list.empty.json` | `GET /v1/delivery-notes` | AFMS-513 | kosong belum ada data |
| `delivery-notes.list.403.json` | `GET /v1/delivery-notes` | AFMS-513 | tanpa sales.view (cold-storage memakai /shipments) |
| `delivery-notes.get.sj-2026-11-0006.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040701` | AFMS-515 | SJ-2026-11-0006 · terbit · pengiriman not_departed |
| `delivery-notes.get.sj-2026-11-0005.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040702` | AFMS-515 | SJ-2026-11-0005 · terbit · pengiriman in_transit |
| `delivery-notes.get.sj-2026-11-0004.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040703` | AFMS-515 | SJ-2026-11-0004 · terbit · pengiriman received |
| `delivery-notes.get.sj-2026-11-0003.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040704` | AFMS-515 | SJ-2026-11-0003 · terbit · pengiriman completed |
| `delivery-notes.get.sj-2026-11-0002.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040705` | AFMS-515 | SJ-2026-11-0002 · terbit · pengiriman received |
| `delivery-notes.get.sj-2026-11-0001.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040706` | AFMS-515 | SJ-2026-11-0001 · void · pengiriman — |
| `delivery-notes.get.sj-2026-10-0020.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040707` | AFMS-515 | SJ-2026-10-0020 · terbit · pengiriman completed |
| `delivery-notes.get.sj-2026-10-0017.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040708` | AFMS-515 | SJ-2026-10-0017 · terbit · pengiriman completed |
| `delivery-notes.get.sj-2026-10-0015.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040709` | AFMS-515 | SJ-2026-10-0015 · terbit · pengiriman received |
| `delivery-notes.get.sj-2026-10-0009.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040710` | AFMS-515 | SJ-2026-10-0009 · terbit · pengiriman completed |
| `delivery-notes.get.sj-2026-11-0006.management.json` | `GET /v1/delivery-notes/01930000-0000-7000-8000-000000040701` | AFMS-515 | management: tanpa aksi depart |
| `delivery-notes.get.404.json` | `GET /v1/delivery-notes/{id}` | AFMS-515 | tidak ditemukan |
| `delivery-notes.prefill.json` | `GET /v1/delivery-notes/prefill?invoice_id=01930000-0000-7000-8000-000000040510` | AFMS-514 | mode dari invoice (INV-2026-11-0001, SJ lama void sehingga boleh dibuat baru) |
| `delivery-notes.prefill.409-cancelled.json` | `GET /v1/delivery-notes/prefill?invoice_id={INV-2026-11-0005}` | AFMS-514 | invoice batal |
| `delivery-notes.prefill.409-has-sj.json` | `GET /v1/delivery-notes/prefill?invoice_id={INV-2026-11-0009}` | AFMS-514 | invoice sudah punya SJ terbit |
| `delivery-notes.prefill.404.json` | `GET /v1/delivery-notes/prefill?invoice_id=…` | AFMS-514 | invoice tidak ditemukan |
| `delivery-notes.create.201-from-invoice.json` | `POST /v1/delivery-notes` | AFMS-514 | mode dari invoice (SJ hipotetis SJ-2026-11-0007; pengiriman not_departed dibuat otomatis) |
| `delivery-notes.create.201-standalone.json` | `POST /v1/delivery-notes` | AFMS-514 | mode mandiri (tanpa invoice, baris manual) |
| `delivery-notes.create.422-validation.json` | `POST /v1/delivery-notes` | AFMS-514 | galat validasi lengkap |
| `delivery-notes.create.422-item.json` | `POST /v1/delivery-notes` | AFMS-514 | galat baris item |
| `delivery-notes.create.409-has-sj.json` | `POST /v1/delivery-notes` | AFMS-514 | invoice sudah punya SJ terbit |
| `delivery-notes.create.403.json` | `POST /v1/delivery-notes` | AFMS-514 | tanpa sales.manage |
| `shipments.list.json` | `GET /v1/shipments` | AFMS-519 | terisi + 3 kartu KPI (9 pengiriman) |
| `shipments.list.page1.json` | `GET /v1/shipments?limit=4` | AFMS-519 | halaman pertama (summary tidak ikut status) |
| `shipments.list.status-not-departed.json` | `GET /v1/shipments?status=not_departed` | AFMS-519 | KPI/chip Belum Berangkat |
| `shipments.list.status-in-transit.json` | `GET /v1/shipments?status=in_transit` | AFMS-519 | KPI/chip Dalam Perjalanan |
| `shipments.list.status-received.json` | `GET /v1/shipments?status=received,completed` | AFMS-519 | KPI Sudah diterima (received + completed, ⚠ A-17) |
| `shipments.list.search-no-match.json` | `GET /v1/shipments?q=zzz` | AFMS-519 | kosong karena saringan |
| `shipments.list.empty.json` | `GET /v1/shipments` | AFMS-519 | kosong belum ada data |
| `shipments.list.cold-storage.json` | `GET /v1/shipments` | AFMS-519 | peran cold-storage: rujukan SJ can_open=false, aksi depart/receive/complete tetap ada |
| `shipments.list.management.json` | `GET /v1/shipments` | AFMS-519 | management: allowed_actions [] |
| `shipments.list.403.json` | `GET /v1/shipments` | AFMS-519 | ABK / farm-manager: tanpa shipment.view |
| `shipments.get.sj-2026-11-0006.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040901` | AFMS-520 | SJ-2026-11-0006 · not_departed |
| `shipments.get.sj-2026-11-0005.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040902` | AFMS-520 | SJ-2026-11-0005 · in_transit |
| `shipments.get.sj-2026-11-0004.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040903` | AFMS-520 | SJ-2026-11-0004 · received · selisih SELISIH-2026-11-0003 |
| `shipments.get.sj-2026-11-0003.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040904` | AFMS-520 | SJ-2026-11-0003 · completed |
| `shipments.get.sj-2026-11-0002.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040905` | AFMS-520 | SJ-2026-11-0002 · received |
| `shipments.get.sj-2026-10-0020.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040906` | AFMS-520 | SJ-2026-10-0020 · completed |
| `shipments.get.sj-2026-10-0017.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040907` | AFMS-520 | SJ-2026-10-0017 · completed |
| `shipments.get.sj-2026-10-0015.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040908` | AFMS-520 | SJ-2026-10-0015 · received |
| `shipments.get.sj-2026-10-0009.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040909` | AFMS-520 | SJ-2026-10-0009 · completed |
| `shipments.get.sj-2026-11-0005.cold-storage.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040902` | AFMS-520 | cold-storage: SJ/invoice/SO hanya teks (can_open=false) |
| `shipments.get.sj-2026-11-0004.cold-storage.json` | `GET /v1/shipments/01930000-0000-7000-8000-000000040903` | AFMS-520 | cold-storage, diterima dengan selisih |
| `shipments.get.404.json` | `GET /v1/shipments/{id}` | AFMS-520 | tidak ditemukan |
| `shipments.depart.200.json` | `POST /v1/shipments/01930000-0000-7000-8000-000000040901/depart` | AFMS-519/520 | Berangkat: not_departed → in_transit (SJ-2026-11-0006, nomor KIRIM-2026-11-0011 dibuat) |
| `delivery-notes.depart.200.json` | `POST /v1/delivery-notes/01930000-0000-7000-8000-000000040701/depart` | AFMS-515 | Tandai berangkat lewat alias surat jalan (respons DeliveryNoteDetail) |
| `shipments.depart.409.json` | `POST /v1/shipments/{id}/depart` | AFMS-519/520 | sudah berangkat / SJ void |
| `shipments.depart.422-insufficient-stock.json` | `POST /v1/shipments/{id}/depart` | AFMS-519/520 | stok cold storage tidak cukup (galat server) |
| `shipments.depart.422-period-closed.json` | `POST /v1/shipments/{id}/depart` | AFMS-519/520 | periode tertutup |
| `delivery-notes.depart.409.json` | `POST /v1/delivery-notes/{id}/depart` | AFMS-515 | sudah berangkat / void |
| `delivery-notes.depart.422-insufficient-stock.json` | `POST /v1/delivery-notes/{id}/depart` | AFMS-515 | stok tidak cukup |
| `shipments.depart.403.json` | `POST /v1/shipments/{id}/depart` | AFMS-519/520 | management: tanpa shipment.manage |
| `shipments.receive.200-per-item-selisih.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | mode per_item, 1 ekor tidak diterima → selisih −1 qty · −39,0 kg + SELISIH-… (SJ-2026-11-0005) |
| `shipments.receive.200-per-item-sama.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | mode per_item, semua sesuai (tanpa warnings) |
| `shipments.receive.200-total-only.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | mode total_only: items[].received_* null, selisih bobot −0,5 kg |
| `shipments.receive.422-validation.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | galat validasi sheet Konfirmasi Diterima |
| `shipments.receive.422-mode-fields.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | galat angka / field milik mode lain |
| `shipments.receive.409.json` | `POST /v1/shipments/{id}/receive` | AFMS-520 | status bukan in_transit |
| `shipments.complete.200.json` | `POST /v1/shipments/01930000-0000-7000-8000-000000040905/complete` | AFMS-519/520 | Selesai: received → completed (SJ-2026-11-0002) |
| `shipments.complete.409.json` | `POST /v1/shipments/{id}/complete` | AFMS-519/520 | belum diterima |
| `payments.list.json` | `GET /v1/payments` | AFMS-516 | terisi (13 pembayaran, 1 void tidak dihitung di summary) |
| `payments.list.page1.json` | `GET /v1/payments?limit=8` | AFMS-516 | halaman pertama |
| `payments.list.page2.json` | `GET /v1/payments?limit=8&cursor=…` | AFMS-516 | halaman kedua |
| `payments.list.method-cash.json` | `GET /v1/payments?method=cash` | AFMS-516 | chip Tunai |
| `payments.list.method-transfer.json` | `GET /v1/payments?method=transfer` | AFMS-516 | chip Transfer Bank |
| `payments.list.method-qris.json` | `GET /v1/payments?method=qris` | AFMS-516 | chip QRIS |
| `payments.list.method-giro.json` | `GET /v1/payments?method=giro` | AFMS-516 | chip Giro/Cek |
| `payments.list.method-other.json` | `GET /v1/payments?method=other` | AFMS-516 | chip Lainnya (kosong karena saringan) |
| `payments.list.status-void.json` | `GET /v1/payments?status=void` | AFMS-516 | sheet saring status Dibatalkan (summary 0) |
| `payments.list.this-month.json` | `GET /v1/payments?period=this_month` | AFMS-516 | chip Bulan Ini |
| `payments.list.customer-rm-sate-barokah.json` | `GET /v1/payments?customer_id=01930000-0000-7000-8000-000000040001` | AFMS-516 | saring customer |
| `payments.list.search-no-match.json` | `GET /v1/payments?q=zzz` | AFMS-516 | kosong karena saringan |
| `payments.list.empty.json` | `GET /v1/payments` | AFMS-516 | kosong belum ada data |
| `payments.list.403.json` | `GET /v1/payments` | AFMS-516 | tanpa payment.view |
| `payments.get.bayar-2026-11-0011.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041101` | AFMS-518 | BAYAR-2026-11-0011 · posted · qris |
| `payments.get.bayar-2026-11-0010.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041102` | AFMS-518 | BAYAR-2026-11-0010 · posted · transfer |
| `payments.get.bayar-2026-11-0008.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041103` | AFMS-518 | BAYAR-2026-11-0008 · posted · transfer |
| `payments.get.bayar-2026-11-0007.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041104` | AFMS-518 | BAYAR-2026-11-0007 · posted · cash |
| `payments.get.bayar-2026-11-0006.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041105` | AFMS-518 | BAYAR-2026-11-0006 · posted · transfer |
| `payments.get.bayar-2026-11-0005.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041106` | AFMS-518 | BAYAR-2026-11-0005 · posted · transfer |
| `payments.get.bayar-2026-11-0004.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041107` | AFMS-518 | BAYAR-2026-11-0004 · void · qris |
| `payments.get.bayar-2026-11-0003.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041108` | AFMS-518 | BAYAR-2026-11-0003 · posted · giro |
| `payments.get.bayar-2026-11-0001.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041109` | AFMS-518 | BAYAR-2026-11-0001 · posted · cash |
| `payments.get.bayar-2026-10-0035.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041110` | AFMS-518 | BAYAR-2026-10-0035 · posted · transfer |
| `payments.get.bayar-2026-10-0033.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041111` | AFMS-518 | BAYAR-2026-10-0033 · posted · cash |
| `payments.get.bayar-2026-10-0031.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041112` | AFMS-518 | BAYAR-2026-10-0031 · posted · transfer |
| `payments.get.bayar-2026-10-0027.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041113` | AFMS-518 | BAYAR-2026-10-0027 · posted · cash |
| `payments.get.bayar-2026-11-0006.management.json` | `GET /v1/payments/01930000-0000-7000-8000-000000041105` | AFMS-518 | management: tanpa record_next_payment |
| `payments.get.404.json` | `GET /v1/payments/{id}` | AFMS-518 | tidak ditemukan |
| `payments.create.201-full.json` | `POST /v1/payments` | AFMS-517 | pelunasan: invoice → Lunas, kwitansi → Lunas (hipotetis atas INV-2026-10-0019; daftar tidak diubah) |
| `payments.create.201-partial.json` | `POST /v1/payments` | AFMS-517 | pembayaran sebagian: invoice tetap Jatuh Tempo, kwitansi DP |
| `payments.create.201-overpaid.json` | `POST /v1/payments` | AFMS-517 | kelebihan bayar Rp 400.000 + warnings.overpayment (tidak memblokir) |
| `payments.create.422-validation.json` | `POST /v1/payments` | AFMS-517 | galat validasi field |
| `payments.create.409-invoice-closed.json` | `POST /v1/payments` | AFMS-517 | invoice sudah lunas/batal (termasuk dua kasir bersamaan) |
| `payments.create.422-period-closed.json` | `POST /v1/payments` | AFMS-517 | periode tertutup |
| `payments.create.422-proof-not-found.json` | `POST /v1/payments` | AFMS-517 | bukti unggahan hilang |
| `payments.create.403.json` | `POST /v1/payments` | AFMS-517 | management: tanpa payment.manage |
| `services.list.aqiqah.json` | `GET /v1/services?kind=aqiqah` | AFMS-521 | tab Jasa Aqiqah (4 baris, SO batal tidak ditampilkan) |
| `services.list.fertilizer.json` | `GET /v1/services?kind=fertilizer` | AFMS-521 | tab Pupuk (3 baris) |
| `services.list.aqiqah.search.json` | `GET /v1/services?kind=aqiqah&q=Hadi` | AFMS-521 | cari customer; filtered mengikuti q, kartu bulan ini tidak |
| `services.list.aqiqah.search-no-match.json` | `GET /v1/services?kind=aqiqah&q=zzz` | AFMS-521 | kosong karena saringan |
| `services.list.empty.json` | `GET /v1/services?kind=aqiqah` | AFMS-521 | kosong belum ada data |
| `services.list.403.json` | `GET /v1/services?kind=aqiqah` | AFMS-521 | tanpa sales.view |
| `services.list.422-kind.json` | `GET /v1/services` | AFMS-521 | parameter kind wajib (⚠ teks asumsi) |
| `lookups.customers.json` | `GET /v1/lookups/customers` | AFMS-505/514, P-02 | sheet Pilih Customer (aktif saja) |
| `lookups.customers.include-inactive.json` | `GET /v1/lookups/customers?include_inactive=true` | P-02 | sheet saring daftar (nonaktif disabled=true) |
| `lookups.customers.search-no-match.json` | `GET /v1/lookups/customers?q=zzz` | P-02 | kosong |
| `lookups.customers.page1.json` | `GET /v1/lookups/customers?limit=5` | P-02 | paging (has_more) |
| `lookups.open-invoices.json` | `GET /v1/lookups/open-invoices` | AFMS-517 | sheet Pilih Invoice (5 invoice belum lunas, jatuh tempo terdekat di atas) |
| `lookups.open-invoices.customer-rm-sate-barokah.json` | `GET /v1/lookups/open-invoices?customer_id=01930000-0000-7000-8000-000000040001` | AFMS-517 | saring customer |
| `lookups.open-invoices.empty.json` | `GET /v1/lookups/open-invoices?q=zzz` | AFMS-517 | tidak ada invoice belum lunas |
| `lookups.open-invoices.403.json` | `GET /v1/lookups/open-invoices` | AFMS-517 | tanpa invoice.view |
| `lookups.payment-methods.json` | `GET /v1/lookups/payment-methods` | AFMS-516/517 | daftar tetap (id = enum payment_method) |

Catatan path: `{id}` = ID sesuai berkas; `…` pada cursor/ID = nilai opak/placeholder.

**Tidak ada berkas** untuk `GET /v1/documents/{type}/{id}` (PDF) dan `POST /v1/uploads` (milik dok. `01`); ID unggahan bukti bayar (`proof.upload_id`) hanya dirujuk.

## Asumsi

1. **Nama customer** mengikuti `_shared.json`: Aqiqah Berkah (prototipe) → *PT Aqiqah Berkah Nusantara*; Warung Bu Tini → *Bu Tini*; Bapak Hendra → *Pak Hadi Wijaya*. Customer baru (ID 40001–40004): RM Sate Barokah, Yayasan Dompet Peduli, Catering Amanah, Toko Pupuk Subur (nonaktif). *Pak Dian* dan *Bu Sarah* ada di daftar tanpa transaksi (Bu Sarah = contoh "customer baru"). *Pondok Aqiqah Sakinah* (40005) hanya muncul sebagai hasil `customers.create.201`. Total 10 customer; piutang total **Rp 21.500.000** = Σ sisa invoice (cocok dengan angka prototipe).
2. **Eartag** prototipe (DMB-0061, 0075, 0155, …) tidak ada di `_shared.json`, jadi diganti eartag dari `_shared` (tabel di bawah). Bobot transaksi ternak terjual **tidak** disamakan dengan `latest_weight_g` `_shared` (setelah Timbang Jual bobot terakhir = bobot transaksi); hanya SO-2026-11-0012 yang memakai bobot terakhir `_shared`, sedangkan SO-2026-10-0019 dan SO-2026-11-0001 sengaja `is_weight_overridden: true`, dan SO-2026-11-0012 baris DMB-0142 juga. Domain 02 sebaiknya menganggap eartag di tabel sebagai terjual/terkunci.
3. **Harga**: SO ternak yang sudah submit memakai `base_price` 50.000/kg (kecuali SO-2026-10-0019 → harga bawaan jantan 50.000/kg); SO-2026-11-0012 memakai harga bawaan per kategori (Betina Muda 45.000, Jantan Muda 50.000, Jantan Tanduk 65.000). Daging Paha 160.000/kg, karkas 140.000/kg, Daging Sandung 125.000/kg, Jeroan 40.000/kg, jasa aqiqah 150.000/ekor, pupuk 15.000/karung — diturunkan dari total prototipe.
4. **Produk/LOT/karkas milik domain 04 — hanya ID dirujuk**: LOT 30001 (Daging Paha No. 00012, dipesan SO-2026-11-0009), 30002 (Jeroan No. 00023), 30003 (Jeroan No. 00020), 30004–30007 (Daging Paha No. 00008, 00009, 00010, 00006; terjual), 30008 (Daging Sandung No. 00024, tersedia karena SO-2026-11-0005 dibatalkan); karkas 31001 (KARKAS-2026-11-0009, terjual via SO-2026-11-0006), 31002 (KARKAS-2026-11-0012, fresh), 31003 (-0011), 31004 (-0010). **Nama produk, nomor stok, nomor karkas, tanggal kedaluwarsa, dan tempat simpan "Cold Storage Utama" adalah tebakan** — cocokkan dengan domain 04 setelah selesai. `product_id` = `null` dan `unit_products` = `[]` (tidak ada ID produk dari domain 04). Satuan produk berbobot/karkas = `pcs` (qty `"1"`, bobot di `weight_g`).
5. **Status SO "Dikirim"**: SO-2026-11-0007 (SJ-2026-11-0005 *dalam perjalanan*) berstatus `shipped` mengikuti kontrak (SO → `shipped` saat berangkat); prototipe menggambarnya "Diproses". SO-2026-11-0001: SJ void → SO tetap `processing` dengan `completion_state: not_delivered` dan aksi `create_delivery_note`.
6. **A-6 (nota 0 ekor)**: sesuai default kontrak, SO tanpa ternak yang sudah submit tetap memiliki Nota Timbang 0 ekor (`head_count: 0`, `total_weight_g: 0`, `average_weight_g: null`). Akibatnya `weigh-notes.list` berisi 18 baris dengan banyak nota 0 ekor, sedangkan prototipe hanya menggambar nota ternak (**ambiguitas untuk dilaporkan**). Dua nota lama prototipe dipertahankan: NT-2026-10-0016 (batal) dan NT-2026-10-0009 (draft, tanpa SO, bobot kosong, memuat eartag tidak terdaftar `AF-0077` yang sengaja tidak berformat DMB-NNNN — peringatan `validate.js` yang diharapkan).
7. **Ringkasan nota timbang**: `head_count` = Σ ekor nota tidak batal (nota draft ikut); `average_weight_g` = total bobot ÷ ekor pada nota yang bobotnya terisi.
8. **SO jasa/pupuk saja** tidak membutuhkan pengiriman: `completion_state = ready` begitu invoice lunas (SO-2026-11-0010 contoh siap diselesaikan); aksi `create_delivery_note` tidak muncul untuk SO jasa saja.
9. **Nomor dokumen** mengikuti nomor SO (NT/INV/KW memakai akhiran SO yang sama, seperti prototipe). Pengiriman baru bernomor KIRIM-… setelah berangkat; `document_flow.shipment.number` = nomor SJ bila belum berangkat (kontrak §4.4). `invoice_item_id` pada `delivery-notes.prefill` = `id` baris SO (invoice tidak memuat id baris).
10. **SO batal**: SO-2026-11-0005 batal dengan invoice/kwitansi `cancelled` dan pembayaran BAYAR-2026-11-0004 `void` (tidak dihitung di `summary`/`paid_amount`). SO-2026-10-0016 batal membawa nota lama (`has_documents: false`, `submitted_at: null`, tanpa invoice) — kasus warisan prototipe.
11. **Termin** (hari): 7 bawaan; SO-2026-11-0007 30; SO-2026-11-0006, -0002, -10-0019, -10-0027 14; SO-2026-11-0004 6 (dari tanggal jatuh tempo prototipe; ⚠ A-7).
12. **Pesan galat**: teks bertanda ⚠ dokumen dipakai apa adanya. Pesan yang tidak ada di dokumen (ditulis di sini): `forbidden`, `not_found`, `stale_version`, `out_of_range` bobot (`Bobot di luar batas wajar…`), `services.list.422-kind` (`Jenis jasa wajib dipilih.`), `sales-orders.submit.422-livestock-unavailable`.
13. `request_id` galat memakai ID rentang 49xxx. URL bukti bayar `https://files.afms.test/…` (domain .test, tanda tangan dummy).
14. Peran `management`/`cold-storage` mengikuti asumsi dokumen §2.1 (⚠ A-1); `farm-manager` tanpa 💰 (⚠ A-2).
15. `summary` customer selalu seluruh farm (⚠ A-10); SO/NT: dokumen batal tidak dijumlahkan ke bobot/rupiah kecuali chip *Dibatalkan* (⚠ A-13).

## Ternak/karkas yang terpakai (untuk domain 02 / 04)

| SO | Status SO | Eartag | Catatan |
|---|---|---|---|
| SO-2026-11-0012 | draft | DMB-0142, DMB-0167, DMB-0168 | terkunci, belum berangkat |
| SO-2026-11-0007 | shipped | DMB-0101, DMB-0103, DMB-0105, DMB-0107, DMB-0109, DMB-0111, DMB-0113 | berangkat 2026-11-09 → ternak berstatus keluar (A-18) |
| SO-2026-11-0006 | shipped | DMB-0092 (karkas) | berangkat 2026-11-08 → ternak berstatus keluar (A-18) |
| SO-2026-11-0004 | shipped | DMB-0091, DMB-0093 | berangkat 2026-11-05 → ternak berstatus keluar (A-18) |
| SO-2026-11-0002 | completed | DMB-0114, DMB-0115, DMB-0116, DMB-0117, DMB-0118, DMB-0119 | berangkat 2026-11-05 → ternak berstatus keluar (A-18) |
| SO-2026-11-0001 | processing | DMB-0120 | terkunci, belum berangkat |
| SO-2026-10-0019 | shipped | DMB-0094, DMB-0095, DMB-0097, DMB-0104 | berangkat 2026-10-24 → ternak berstatus keluar (A-18) |
| SO-2026-10-0016 | cancelled | DMB-0121 | dibatalkan: ternak tidak terkunci |

Eartag lain pada `item-sources.livestock` (DMB-0090, 0096, 0102, 0106, 0108, 0110, 0112, 0121–0125, 0169–0173) bebas dipilih. DMB-0098/0099/0100 dipakai sebagai eartag karkas 31002–31004 (domain 04 yang menentukan statusnya).

## ID/nomor yang dipakai domain lain

**Domain 06 (Keuangan/Pendapatan)** — invoice terposting sebagai pendapatan pada tanggal invoice (kontrak, langkah 7 submit); pembayaran = penerimaan kas:

| Invoice | Customer | Tgl invoice | Total | Status | Pembayaran (tanggal · metode · nominal) |
|---|---|---|---|---|---|
| INV-2026-11-0010 | PT Aqiqah Berkah Nusantara | 2026-11-12 | Rp 600.000 | paid | 2026-11-12 · qris · Rp 600.000 (BAYAR-2026-11-0011) |
| INV-2026-11-0009 | RM Sate Barokah | 2026-11-12 | Rp 3.200.000 | unpaid | — |
| INV-2026-11-0008 | Catering Amanah | 2026-11-10 | Rp 450.000 | paid | 2026-11-10 · transfer · Rp 450.000 (BAYAR-2026-11-0010) |
| INV-2026-11-0007 | Yayasan Dompet Peduli | 2026-11-08 | Rp 14.000.000 | partially_paid | 2026-11-10 · transfer · Rp 8.300.000 (BAYAR-2026-11-0006) |
| INV-2026-11-0006 | CV Daging Segar Jogja | 2026-11-07 | Rp 2.800.000 | unpaid | — |
| INV-2026-11-0005 | Pak Hadi Wijaya | 2026-11-05 | Rp 2.750.000 | cancelled | — |
| INV-2026-11-0004 | RM Sate Barokah | 2026-11-04 | Rp 4.200.000 | overdue | — |
| INV-2026-11-0003 | Toko Pupuk Subur | 2026-11-03 | Rp 1.500.000 | paid | 2026-11-03 · cash · Rp 1.500.000 (BAYAR-2026-11-0001) |
| INV-2026-11-0002 | Catering Amanah | 2026-11-04 | Rp 12.500.000 | paid | 2026-11-12 · transfer · Rp 12.500.000 (BAYAR-2026-11-0008) |
| INV-2026-11-0001 | Bu Tini | 2026-11-02 | Rp 1.850.000 | paid | 2026-11-09 · transfer · Rp 1.850.000 (BAYAR-2026-11-0005) |
| INV-2026-10-0027 | CV Daging Segar Jogja | 2026-10-31 | Rp 6.400.000 | paid | 2026-11-05 · giro · Rp 6.400.000 (BAYAR-2026-11-0003) |
| INV-2026-10-0024 | Yayasan Dompet Peduli | 2026-10-30 | Rp 1.500.000 | paid | 2026-10-30 · transfer · Rp 1.500.000 (BAYAR-2026-10-0035) |
| INV-2026-10-0022 | Toko Pupuk Subur | 2026-10-29 | Rp 1.200.000 | paid | 2026-10-29 · cash · Rp 1.200.000 (BAYAR-2026-10-0033) |
| INV-2026-10-0021 | RM Sate Barokah | 2026-10-28 | Rp 3.000.000 | paid | 2026-11-11 · cash · Rp 3.000.000 (BAYAR-2026-11-0007) |
| INV-2026-10-0019 | PT Aqiqah Berkah Nusantara | 2026-10-23 | Rp 8.600.000 | overdue | 2026-10-23 · transfer · Rp 3.000.000 (BAYAR-2026-10-0031) |
| INV-2026-10-0014 | RM Sate Barokah | 2026-10-16 | Rp 2.800.000 | paid | 2026-10-20 · cash · Rp 2.800.000 (BAYAR-2026-10-0027) |

Σ invoice tidak batal = Rp 64.600.000; Σ terbayar = Rp 43.100.000; Σ sisa (piutang) = Rp 21.500.000. Invoice dibatalkan INV-2026-11-0005 (Rp 2.750.000) **tidak** boleh menjadi pendapatan; pembayaran void BAYAR-2026-11-0004 bukan kas masuk.

**ID**: customer `_shared` 2001–2006 dan baru 40001–40004 (40005 hanya hipotetis). **Rentang ID milik domain ini**: customer 40001–40005 · SO 40101–40120 · item SO 40201… · nota 40401… · invoice 40501… · kwitansi 40601… · SJ 40701… · item SJ 40801… · pengiriman 40901… · item pengiriman 41001… · pembayaran 41101… · unggahan bukti 41201… · katalog jasa 41301–41302 · hipotetis 42xxx · request_id 49xxx. Pengguna pembuat dokumen = Sarah Wulandari (`_shared` finance, …000013).

**Domain 04**: LOT 30001–30008 dan karkas 31001–31004 (Asumsi 4). **Domain 02**: tabel ternak di atas.

## Hasil validasi

Dijalankan setelah berkas dibuat (`node` skrip pemeriksa + `dummy-data/validate.js`):

```
JSON valid: 340/340
ID dirujuk: 2089 (shared 450, milik 05 1622, domain 04 17)   ← semua ada di _shared.json, rentang 40000–49999, atau LOT/karkas 30001–31008
Invoice dihitung ulang: 16    (Σ item = subtotal; subtotal + biaya = total; Σ pembayaran posted = paid; sisa = max(0,total−terbayar); status turunan vs jatuh tempo 2026-11-13)
Sales order dihitung ulang: 20 (subtotal baris = round(gram×harga/1000) atau qty×harga; total; bobot; nota/invoice/kwitansi/SJ/pengiriman cocok nomor, total, bobot, ekor, eartag)
Cek silang: summary & page.total semua daftar penuh; halaman paging = awalan daftar penuh; Σ piutang customer = Σ sisa invoice = Rp 21.500.000;
            Σ pembayaran posted = Σ terbayar invoice; field 💰 absen pada varian farm-manager; berkas pengiriman/cold-storage tanpa field uang.
OK — tanpa galat.
validate.js: 1296 berkas diperiksa, OK. Peringatan yang diharapkan: eartag "AF-0077" (eartag tidak terdaftar pada NT-2026-10-0009).
```
