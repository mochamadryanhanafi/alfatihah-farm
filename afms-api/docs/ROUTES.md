# ROUTES.md — Indeks seluruh endpoint

> Dihasilkan oleh `go run ./tools/routegen` dari `docs/endpoints/*.md`. Jangan disunting tangan.

Jumlah endpoint: **312**. 🔁 = wajib `Idempotency-Key`.

## [01-inti-umum.md](endpoints/01-inti-umum.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| POST | `/v1/auth/forgot-password` | `publik` | Web halaman Lupa Password | `identity.ForgotPassword` |  |
| POST | `/v1/auth/login` | `publik` | AFMS-002 | `identity.Login` |  |
| POST | `/v1/auth/logout` | `—` | AFMS-901 | `identity.Logout` |  |
| POST | `/v1/auth/refresh` | `publik` | AFMS-001, AFMS-014 | `identity.Refresh` |  |
| GET | `/v1/documents/{type}/{id}` | `—` | AFMS-015, P-09 | `document.Get` |  |
| GET | `/v1/farms` | `—` | AFMS-013 | `identity.ListFarms` |  |
| GET | `/v1/health` | `publik` | — | `system.Health` |  |
| GET | `/v1/home` | `dashboard.view` | AFMS-003, AFMS-004, AFMS-005, AFMS-006, P-12 | `home.GetDashboard` |  |
| GET | `/v1/lookups/{name}` | `—` | P-02 | `lookup.List` |  |
| GET | `/v1/me` | `—` | AFMS-001, AFMS-002, AFMS-901 | `identity.GetMe` |  |
| PATCH | `/v1/me` | `—` | AFMS-902, AFMS-904 | `account.UpdateProfile` |  |
| POST | `/v1/me/email-code` | `—` | AFMS-903, Web halaman Verifikasi Akun | `account.SendEmailCode` | 🔁 |
| POST | `/v1/me/first-login` | `—` | Web halaman Verifikasi Akun | `account.CompleteFirstLogin` | 🔁 |
| POST | `/v1/me/password` | `—` | AFMS-903 | `account.ChangePassword` | 🔁 |
| GET | `/v1/menu` | `—` | AFMS-007, AFMS-008 | `menu.GetCatalog` |  |
| GET | `/v1/meta` | `publik` | AFMS-001, AFMS-014, AFMS-905 | `meta.Get` |  |
| GET | `/v1/notifications` | `—` | AFMS-012 | `notification.List` |  |
| POST | `/v1/notifications/read-all` | `—` | AFMS-012 | `notification.MarkAllRead` |  |
| GET | `/v1/notifications/unread-count` | `—` | AFMS-003–006, P-12, AFMS-901 | `notification.UnreadCount` |  |
| POST | `/v1/notifications/{id}/read` | `—` | AFMS-012 | `notification.MarkRead` |  |
| GET | `/v1/scan/resolve` | `scan.use` | AFMS-009, AFMS-010 | `scan.ResolveBlock` |  |
| GET | `/v1/search` | `—` | AFMS-011 | `search.Global` |  |
| POST | `/v1/uploads` | `—` | form berfoto/berkas (semua modul) | `upload.Create` | 🔁 |
| GET | `/v1/web-links` | `—` | AFMS-906 | `account.ListWebLinks` |  |

## [02-ternak.md](endpoints/02-ternak.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/health-records` | `health.view` | AFMS-109 | `health.List` |  |
| POST | `/v1/health-records` | `health.manage` | AFMS-110 | `health.Create` | 🔁 |
| GET | `/v1/health-records/{id}` | `health.view` | AFMS-111 | `health.Get` |  |
| POST | `/v1/health-records/{id}/mark-recovered` | `health.manage` | AFMS-111 | `health.MarkRecovered` | 🔁 |
| GET | `/v1/livestock` | `livestock.view` | AFMS-101 | `livestock.List` |  |
| GET | `/v1/livestock-exits` | `exit.view` | AFMS-114 | `exit.List` |  |
| POST | `/v1/livestock-exits` | `exit.manage` | AFMS-115 | `exit.Create` | 🔁 |
| GET | `/v1/livestock-exits/{id}` | `exit.view` | AFMS-116 | `exit.Get` |  |
| GET | `/v1/livestock-intakes` | `livestock.view` | AFMS-104 | `intake.List` |  |
| POST | `/v1/livestock-intakes` | `livestock.manage` | AFMS-105 | `intake.Create` | 🔁 |
| GET | `/v1/livestock/resolve` | `livestock.view` | AFMS-107, 110, 118 | `livestock.ResolveEartag` |  |
| GET | `/v1/livestock/{id}` | `livestock.view` | AFMS-102, 103 | `livestock.Get` |  |
| PATCH | `/v1/livestock/{id}` | `livestock.manage` | AFMS-103 | `livestock.Update` |  |
| GET | `/v1/livestock/{id}/documents` | `livestock.view` | AFMS-102 (tab Dokumen) | `livestock.ListDocuments` |  |
| GET | `/v1/livestock/{id}/health-records` | `livestock.view` | AFMS-102 (tab Kesehatan) | `livestock.ListHealthRecords` |  |
| GET | `/v1/livestock/{id}/movements` | `livestock.view` | AFMS-102 (tab Mutasi) | `livestock.ListMovements` |  |
| GET | `/v1/livestock/{id}/weighings` | `livestock.view` | AFMS-102 (tab Bobot) | `livestock.ListWeighings` |  |
| GET | `/v1/lookups/breeds` | `livestock.view` | AFMS-101 (Filter), 103, 105 | `lookup.Breeds` |  |
| GET | `/v1/lookups/health-complaints` | `health.view` | AFMS-110 | `lookup.HealthComplaints` |  |
| GET | `/v1/lookups/livestock` | `livestock.view` | AFMS-103, 105, 115 (P-02) | `lookup.Livestock` |  |
| GET | `/v1/lookups/mortality-causes` | `mortality.view` | AFMS-118 | `lookup.MortalityCauses` |  |
| GET | `/v1/lookups/treatment-types` | `health.view` | AFMS-110 | `lookup.TreatmentTypes` |  |
| GET | `/v1/mortalities` | `mortality.view` | AFMS-117 | `mortality.List` |  |
| POST | `/v1/mortalities` | `mortality.manage` | AFMS-118 | `mortality.Create` | 🔁 |
| GET | `/v1/mortalities/defaults` | `mortality.manage` | AFMS-118 | `mortality.Defaults` |  |
| GET | `/v1/mortalities/{id}` | `mortality.view` | AFMS-119 | `mortality.Get` |  |
| POST | `/v1/mortalities/{id}/approve` | `mortality.approve` | AFMS-119 | `mortality.Approve` | 🔁 |
| GET | `/v1/quarantines` | `health.view` | AFMS-112 | `quarantine.List` |  |
| GET | `/v1/quarantines/{id}` | `health.view` | AFMS-113 | `quarantine.Get` |  |
| POST | `/v1/quarantines/{id}/end` | `health.manage` | AFMS-113 (sheet Akhiri) | `quarantine.End` | 🔁 |
| GET | `/v1/weighings` | `weighing.view` | AFMS-106 (tab Hasil Timbang) | `weighing.List` |  |
| POST | `/v1/weighings` | `weighing.manage` | AFMS-107 | `weighing.Create` | 🔁 |
| GET | `/v1/weighings/overdue` | `weighing.view` | AFMS-106 (tab Belum Ditimbang) | `weighing.ListOverdue` |  |
| POST | `/v1/weighings/{id}/correct` | `weighing.manage` | AFMS-108 | `weighing.Correct` | 🔁 |

## [03-kandang-stok.md](endpoints/03-kandang-stok.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/blocks` | `farm.view` | AFMS-201 (Blok kosong) | `pen.ListBlocks` |  |
| GET | `/v1/blocks/{id}` | `farm.view` | AFMS-203 | `pen.GetBlock` |  |
| GET | `/v1/feedings` | `feed.view` | AFMS-308 | `feeding.List` |  |
| POST | `/v1/feedings` | `feed.manage` | AFMS-309 | `feeding.Create` | 🔁 |
| GET | `/v1/feedings/form` | `feed.manage` | AFMS-309 | `feeding.GetForm` |  |
| GET | `/v1/feedings/{id}` | `feed.view` | AFMS-310 | `feeding.Get` |  |
| POST | `/v1/feedings/{id}/remove-item` | `feed.manage` | AFMS-310 (Hapus catatan) | `feeding.RemoveItem` | 🔁 |
| GET | `/v1/handovers` | `handover.view` | AFMS-207 | `handover.List` |  |
| POST | `/v1/handovers` | `handover.manage` | AFMS-208 | `handover.Create` | 🔁 |
| GET | `/v1/handovers/{id}` | `handover.view` | AFMS-209 | `handover.Get` |  |
| GET | `/v1/lookups/blocks` | `farm.view` | AFMS-205, 208, 309, filter | `lookup.Blocks` |  |
| GET | `/v1/lookups/pens` | `farm.view` | AFMS-205, 208, 303, 307, 309, filter | `lookup.Pens` |  |
| GET | `/v1/lookups/shifts` | `handover.view` | AFMS-208, filter 207 | `lookup.Shifts` |  |
| GET | `/v1/lookups/stock-categories` | `feed.view` | AFMS-301 (chip), AFMS-305 | `lookup.StockCategories` |  |
| GET | `/v1/lookups/stock-items` | `feed.view` | AFMS-303, filter 304/308, menu Penyesuaian | `lookup.StockItems` |  |
| GET | `/v1/lookups/suppliers` | `master.view` | AFMS-303, AFMS-305, filter 304 | `lookup.Suppliers` |  |
| GET | `/v1/pens` | `farm.view` | AFMS-201 | `pen.List` |  |
| GET | `/v1/pens/{id}` | `farm.view` | AFMS-202 | `pen.Get` |  |
| GET | `/v1/stock-items` | `feed.view` | AFMS-301 | `stock.ListItems` |  |
| POST | `/v1/stock-items` | `master.manage` | AFMS-305 | `stock.CreateItem` | 🔁 |
| GET | `/v1/stock-items/{id}` | `feed.view` | AFMS-302, AFMS-305 (ubah), AFMS-306, AFMS-307 | `stock.GetItem` |  |
| PATCH | `/v1/stock-items/{id}` | `master.manage` | AFMS-305 (ubah) | `stock.UpdateItem` |  |
| POST | `/v1/stock-items/{id}/adjustments` | `feed.manage` | AFMS-306 | `stock.CreateAdjustment` | 🔁 |
| GET | `/v1/stock-items/{id}/daily` | `feed.view` | AFMS-302 (Per Hari) | `stock.ListDaily` |  |
| POST | `/v1/stock-items/{id}/delete-movement` | `feed.manage` | AFMS-302 (Hapus transaksi) | `stock.DeleteMovement` | 🔁 |
| GET | `/v1/stock-items/{id}/movements` | `feed.view` | AFMS-302 (Transaksi) | `stock.ListMovements` |  |
| POST | `/v1/stock-items/{id}/usages` | `feed.manage` | AFMS-307 | `stock.CreateUsage` | 🔁 |
| GET | `/v1/stock-purchases` | `master.view` | AFMS-304 | `purchase.List` |  |
| POST | `/v1/stock-purchases` | `master.manage` | AFMS-303 | `purchase.Create` | 🔁 |
| POST | `/v1/stock-purchases/{id}/delete` | `master.manage` | AFMS-304 (hapus) | `purchase.Delete` | 🔁 |
| POST | `/v1/stock-purchases/{id}/mark-paid` | `master.manage` | AFMS-304 (dialog) | `purchase.MarkPaid` | 🔁 |
| GET | `/v1/transfers` | `transfer.view` | AFMS-204 | `transfer.List` |  |
| POST | `/v1/transfers` | `transfer.manage` | AFMS-205 | `transfer.Create` | 🔁 |
| GET | `/v1/transfers/candidates` | `transfer.manage` | AFMS-205 (langkah 2) | `transfer.ListCandidates` |  |
| GET | `/v1/transfers/{id}` | `transfer.view` | AFMS-206 | `transfer.Get` |  |

## [04-pemotongan-gudang.md](endpoints/04-pemotongan-gudang.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/carcasses` | `carcass.view` | AFMS-405 | `carcass.List` |  |
| GET | `/v1/carcasses/{id}` | `carcass.view` | AFMS-406 | `carcass.Get` |  |
| POST | `/v1/cold-storage-receipts` | `inventory.manage` | AFMS-409 | `coldstorage.ReceiveCarcasses` | 🔁 |
| POST | `/v1/cold-storage-receipts/manual` | `inventory.manage` | AFMS-410 | `coldstorage.ReceiveManual` | 🔁 |
| GET | `/v1/lookups/product-types` | `inventory.view` | AFMS-409, 410, 413 | `lookup.ProductTypes` |  |
| GET | `/v1/lookups/receivable-slaughter-batches` | `inventory.view` | AFMS-407 | `lookup.ReceivableSlaughterBatches` |  |
| GET | `/v1/lookups/slaughter-candidates` | `slaughter.manage` | AFMS-402 | `lookup.SlaughterCandidates` |  |
| GET | `/v1/lookups/storage-locations` | `inventory.view` | AFMS-409, 410, 412, 413 | `lookup.StorageLocations` |  |
| GET | `/v1/lookups/warehouses` | `inventory.view` | AFMS-409, 410 | `lookup.Warehouses` |  |
| GET | `/v1/product-stocks` | `inventory.view` | AFMS-411 | `product.ListStocks` |  |
| GET | `/v1/product-stocks/{id}` | `inventory.view` | AFMS-412 | `product.GetStock` |  |
| POST | `/v1/product-stocks/{id}/adjust` | `inventory.manage` | AFMS-412 | `product.AdjustStock` | 🔁 |
| POST | `/v1/product-stocks/{id}/move` | `inventory.manage` | AFMS-412 | `product.MoveStock` | 🔁 |
| GET | `/v1/product-stocks/{id}/movements` | `inventory.view` | AFMS-412 | `product.ListMovements` |  |
| POST | `/v1/product-stocks/{id}/process` | `inventory.manage` | AFMS-413 | `product.ProcessStock` | 🔁 |
| GET | `/v1/slaughter-batches` | `slaughter.view` | AFMS-401 | `slaughter.ListBatches` |  |
| POST | `/v1/slaughter-batches` | `slaughter.manage` | AFMS-402 | `slaughter.CreateBatch` | 🔁 |
| GET | `/v1/slaughter-batches/{id}` | `slaughter.view` | AFMS-403 | `slaughter.GetBatch` |  |
| POST | `/v1/slaughter-batches/{id}/cancel` | `slaughter.manage` | AFMS-403 | `slaughter.CancelBatch` | 🔁 |
| POST | `/v1/slaughter-batches/{id}/complete` | `slaughter.manage` | AFMS-403 | `slaughter.CompleteBatch` | 🔁 |
| GET | `/v1/slaughter-batches/{id}/receivable-carcasses` | `inventory.view` | AFMS-409 | `coldstorage.ListReceivableCarcasses` |  |
| POST | `/v1/slaughter-batches/{id}/record-weight` | `slaughter.manage` | AFMS-404 | `slaughter.RecordWeight` | 🔁 |
| GET | `/v1/warehouses` | `inventory.view` | AFMS-407 | `coldstorage.ListWarehouses` |  |
| GET | `/v1/warehouses/{id}` | `inventory.view` | AFMS-408 | `coldstorage.GetWarehouse` |  |

## [05-penjualan.md](endpoints/05-penjualan.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/customers` | `customer.view` | AFMS-501 | `customer.List` |  |
| POST | `/v1/customers` | `customer.manage` | AFMS-503 | `customer.Create` | 🔁 |
| GET | `/v1/customers/{id}` | `customer.view` | AFMS-502 | `customer.Get` |  |
| PATCH | `/v1/customers/{id}` | `customer.manage` | AFMS-503 | `customer.Update` |  |
| GET | `/v1/customers/{id}/invoices` | `customer.view` | AFMS-502 | `customer.ListInvoices` |  |
| GET | `/v1/customers/{id}/payments` | `customer.view` | AFMS-502 | `customer.ListPayments` |  |
| GET | `/v1/customers/{id}/sales-orders` | `customer.view` | AFMS-502 | `customer.ListSalesOrders` |  |
| GET | `/v1/customers/{id}/shipments` | `customer.view` | AFMS-502 | `customer.ListShipments` |  |
| GET | `/v1/delivery-notes` | `sales.view` | AFMS-513 | `deliverynote.List` |  |
| POST | `/v1/delivery-notes` | `sales.manage` | AFMS-514 | `deliverynote.Create` | 🔁 |
| GET | `/v1/delivery-notes/prefill` | `sales.manage` | AFMS-514 | `deliverynote.Prefill` |  |
| GET | `/v1/delivery-notes/{id}` | `sales.view` | AFMS-515 | `deliverynote.Get` |  |
| POST | `/v1/delivery-notes/{id}/depart` | `shipment.manage` | AFMS-515 | `deliverynote.Depart` | 🔁 |
| GET | `/v1/invoices` | `invoice.view` | AFMS-509 | `invoice.List` |  |
| GET | `/v1/invoices/{id}` | `invoice.view` | AFMS-510 | `invoice.Get` |  |
| GET | `/v1/lookups/customers` | `customer.view` | AFMS-505, AFMS-514, saringan daftar (P-02) | `lookup.Customers` |  |
| GET | `/v1/lookups/open-invoices` | `invoice.view` | AFMS-517 | `lookup.OpenInvoices` |  |
| GET | `/v1/lookups/payment-methods` | `payment.view` | AFMS-516, AFMS-517 | `lookup.PaymentMethods` |  |
| GET | `/v1/payments` | `payment.view` | AFMS-516 | `payment.List` |  |
| POST | `/v1/payments` | `payment.manage` | AFMS-517 | `payment.Create` | 🔁 |
| GET | `/v1/payments/{id}` | `payment.view` | AFMS-518 | `payment.Get` |  |
| GET | `/v1/receipts` | `payment.view` | AFMS-511 | `receipt.List` |  |
| GET | `/v1/receipts/{id}` | `payment.view` | AFMS-512 | `receipt.Get` |  |
| GET | `/v1/sales-orders` | `sales.view` | AFMS-504 | `salesorder.List` |  |
| POST | `/v1/sales-orders` | `sales.manage` | AFMS-505 | `salesorder.Create` | 🔁 |
| GET | `/v1/sales-orders/item-sources/carcasses` | `sales.manage` | AFMS-505 (P-11) | `salesorder.ListCarcassSources` |  |
| GET | `/v1/sales-orders/item-sources/livestock` | `sales.manage` | AFMS-505 | `salesorder.ListLivestockSources` |  |
| GET | `/v1/sales-orders/item-sources/products` | `sales.manage` | AFMS-505 | `salesorder.ListProductSources` |  |
| POST | `/v1/sales-orders/preview` | `sales.manage` | AFMS-505 | `salesorder.Preview` |  |
| GET | `/v1/sales-orders/{id}` | `sales.view` | AFMS-506 | `salesorder.Get` |  |
| PATCH | `/v1/sales-orders/{id}` | `sales.manage` | AFMS-505 | `salesorder.Update` |  |
| POST | `/v1/sales-orders/{id}/complete` | `sales.manage` | AFMS-506 | `salesorder.Complete` | 🔁 |
| POST | `/v1/sales-orders/{id}/propose` | `sales.manage` | AFMS-506 | `salesorder.Propose` | 🔁 |
| POST | `/v1/sales-orders/{id}/submit` | `sales.manage` | AFMS-506 | `salesorder.Submit` | 🔁 |
| GET | `/v1/services` | `sales.view` | AFMS-521 | `service.ListOrders` |  |
| GET | `/v1/services/catalog` | `sales.manage` | AFMS-505 | `service.ListCatalog` |  |
| GET | `/v1/shipments` | `shipment.view` | AFMS-519 | `shipment.List` |  |
| GET | `/v1/shipments/{id}` | `shipment.view` | AFMS-520 | `shipment.Get` |  |
| POST | `/v1/shipments/{id}/complete` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Complete` | 🔁 |
| POST | `/v1/shipments/{id}/depart` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Depart` | 🔁 |
| POST | `/v1/shipments/{id}/receive` | `shipment.manage` | AFMS-519, AFMS-520 | `shipment.Receive` | 🔁 |
| GET | `/v1/weigh-notes` | `sales.view` | AFMS-507 | `weighnote.List` |  |
| GET | `/v1/weigh-notes/{id}` | `sales.view` | AFMS-508 | `weighnote.Get` |  |

## [06-keuangan-tim-laporan.md](endpoints/06-keuangan-tim-laporan.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/employee-transfers` | `employee.view` | AFMS-707, AFMS-702 tab Perpindahan | `stafftransfer.List` |  |
| POST | `/v1/employee-transfers` | `employee.manage` | AFMS-708, P-07 | `stafftransfer.Create` | 🔁 |
| GET | `/v1/employees` | `employee.view` | AFMS-701 | `employee.List` |  |
| POST | `/v1/employees` | `employee.manage` | AFMS-703 (tambah), P-06 | `employee.Create` | 🔁 |
| GET | `/v1/employees/{id}` | `employee.view` | AFMS-702, AFMS-703 (ubah), AFMS-708 | `employee.Get` |  |
| PATCH | `/v1/employees/{id}` | `employee.manage` | AFMS-703 (ubah), P-06 | `employee.Update` |  |
| GET | `/v1/expenses` | `finance.view` | AFMS-601 | `expense.List` |  |
| POST | `/v1/expenses` | `finance.manage` | AFMS-602 | `expense.Create` | 🔁 |
| GET | `/v1/expenses/{id}` | `finance.view` | AFMS-601 (sheet Rincian), AFMS-602 (ubah) | `expense.Get` |  |
| PATCH | `/v1/expenses/{id}` | `finance.manage` | AFMS-602 (ubah) | `expense.Update` |  |
| GET | `/v1/lookups/employees` | `employee.view` | AFMS-706 (PIC, petugas), AFMS-708 (ABK) | `lookup.Employees` |  |
| GET | `/v1/lookups/expense-categories` | `finance.view` | AFMS-602 (sheet Kategori), AFMS-601 (Saring) | `lookup.ExpenseCategories` |  |
| GET | `/v1/lookups/partners` | `partner.view` | AFMS-602 (Mitra) | `lookup.Partners` |  |
| GET | `/v1/lookups/positions` | `employee.view` | AFMS-703 (Jabatan) | `lookup.Positions` |  |
| GET | `/v1/lookups/task-categories` | `task.view` | AFMS-706 (Kategori), AFMS-704 (saring) | `lookup.TaskCategories` |  |
| GET | `/v1/lookups/task-templates` | `task.view` | AFMS-706 (Jobdesk) | `lookup.TaskTemplates` |  |
| GET | `/v1/partners` | `partner.view` | AFMS-605 | `partner.List` |  |
| GET | `/v1/partners/{id}` | `partner.view` | AFMS-606 | `partner.Get` |  |
| GET | `/v1/partners/{id}/contracts` | `partner.view` | AFMS-606 tab Kontrak | `partner.ListContracts` |  |
| GET | `/v1/partners/{id}/ledger` | `finance.view` | AFMS-606 tab Ledger | `partner.ListLedger` |  |
| GET | `/v1/partners/{id}/livestock` | `partner.view` | AFMS-606 tab Ternak | `partner.ListLivestock` |  |
| GET | `/v1/payrolls` | `payroll.view` | AFMS-711, AFMS-702 tab Gaji | `payroll.List` |  |
| GET | `/v1/payrolls/{id}` | `payroll.view` | AFMS-712 | `payroll.Get` |  |
| POST | `/v1/payrolls/{id}/approve` | `payroll.manage` | P-09 (dialog Setujui) | `payroll.Approve` | 🔁 |
| POST | `/v1/payrolls/{id}/pay` | `payroll.manage` | P-09 (sheet Catat Pembayaran Gaji) | `payroll.Pay` | 🔁 |
| GET | `/v1/performance` | `performance.view` | AFMS-709 | `performance.List` |  |
| GET | `/v1/performance/{id}` | `performance.view` | AFMS-710, AFMS-709 (Performa Saya) | `performance.Get` |  |
| POST | `/v1/performance/{id}/notes` | `performance.manage` | AFMS-710, P-08 | `performance.CreateNote` | 🔁 |
| GET | `/v1/profitability` | `finance.view` | AFMS-604 | `profitability.Get` |  |
| GET | `/v1/reports` | `report.view` | AFMS-801 | `report.List` |  |
| GET | `/v1/reports/{id}` | `report.view` | AFMS-802 | `report.Run` |  |
| POST | `/v1/reports/{id}/exports` | `report.view` | AFMS-802 (sheet Bagikan Laporan) | `report.Export` | 🔁 |
| GET | `/v1/revenues` | `finance.view` | AFMS-603 | `revenue.List` |  |
| GET | `/v1/tasks` | `task.view` | AFMS-704, AFMS-702 tab Tugas | `task.List` |  |
| POST | `/v1/tasks` | `task.manage` | AFMS-706 (buat), P-05 | `task.Create` | 🔁 |
| GET | `/v1/tasks/{id}` | `task.view` | AFMS-705, AFMS-706 (ubah) | `task.Get` |  |
| PATCH | `/v1/tasks/{id}` | `task.manage` | AFMS-706 (ubah), P-04 | `task.Update` |  |
| POST | `/v1/tasks/{id}/cancel` | `task.manage` | P-04 (sheet Batalkan Tugas) | `task.Cancel` | 🔁 |
| POST | `/v1/tasks/{id}/complete` | `task.manage` | AFMS-705 (sheet Tandai Selesai) | `task.Complete` | 🔁 |
| POST | `/v1/tasks/{id}/reject` | `task.manage` | AFMS-705 (sheet Tolak) | `task.Reject` | 🔁 |
| POST | `/v1/tasks/{id}/reopen` | `task.manage` | P-04 (dialog Buka lagi) | `task.Reopen` | 🔁 |
| POST | `/v1/tasks/{id}/start` | `task.manage` | AFMS-705 | `task.Start` | 🔁 |
| POST | `/v1/tasks/{id}/verify` | `task.manage` | AFMS-705 (sheet Verifikasi Tugas) | `task.Verify` | 🔁 |

## [07-web-admin.md](endpoints/07-web-admin.md)

| Method | Path | Izin | Layar | Handler | 🔁 |
|---|---|---|---|---|---|
| GET | `/v1/accounting-periods` | `period.view` | Web §10.5 Tutup Periode | `period.List` |  |
| POST | `/v1/accounting-periods` | `period.manage` | Web §10.5 (modal Tutup Periode) | `period.Close` | 🔁 |
| GET | `/v1/accounting-periods/preview` | `period.manage` | Web §10.5 (modal Tutup Periode) | `period.PreviewClose` |  |
| POST | `/v1/accounting-periods/{id}/reopen` | `period.manage` | Web §10.5 (modal Buka Kembali) | `period.Reopen` | 🔁 |
| GET | `/v1/adjustments` | `period.view` | Web §10.5 (Adjustment) | `adjustment.List` |  |
| POST | `/v1/adjustments` | `period.adjust` | Web §10.2, §10.3, §10.5 (ajukan) | `adjustment.Create` | 🔁 |
| GET | `/v1/adjustments/{id}` | `period.view` | Web §10.5 (Adjustment) | `adjustment.Get` |  |
| POST | `/v1/adjustments/{id}/approve` | `period.approve` | Web §10.5 (Adjustment) | `adjustment.Approve` | 🔁 |
| POST | `/v1/adjustments/{id}/reject` | `period.approve` | Web §10.5 (Adjustment) | `adjustment.Reject` | 🔁 |
| GET | `/v1/api-tokens` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.List` |  |
| POST | `/v1/api-tokens` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.Create` | 🔁 |
| DELETE | `/v1/api-tokens/{id}` | `api_token.manage` | Web §12.9 Integrasi | `apitoken.Revoke` |  |
| GET | `/v1/audit-logs` | `audit.view` | Web §12.5 Audit Trail | `audit.List` |  |
| GET | `/v1/audit-logs/{id}` | `audit.view` | Web §12.5 (Detail) | `audit.Get` |  |
| POST | `/v1/auth/accept-invitation` | `publik` | Web halaman Atur Kata Sandi | `identity.AcceptInvitation` |  |
| POST | `/v1/auth/validate-invitation` | `publik` | Web halaman Atur Kata Sandi | `identity.ValidateInvitation` |  |
| DELETE | `/v1/customers/{id}` | `customer.manage` | Web §9.1 (Hapus Customer) | `customer.Delete` |  |
| GET | `/v1/dashboard` | `dashboard.view` | Web §4 Dashboard | `dashboard.Get` |  |
| GET | `/v1/dashboard/trends` | `dashboard.view` | Web §4 Dashboard (Tren) | `dashboard.GetTrends` |  |
| PATCH | `/v1/delivery-notes/{id}` | `sales.manage` | Web §9.7 (Ubah Surat Jalan) | `deliverynote.Update` |  |
| POST | `/v1/delivery-notes/{id}/void` | `sales.void` | Web §9.7 (Void Surat Jalan) | `deliverynote.Void` | 🔁 |
| POST | `/v1/employees/{id}/invitation` | `user.manage` | AFMS-ABK-Form, Web §7.1 (Akun login) | `employee.Invite` | 🔁 |
| PUT | `/v1/employees/{id}/salary` | `payroll.manage` | Web §7.1 (seksi Gaji) | `employee.UpdateSalary` |  |
| POST | `/v1/expenses/{id}/void` | `finance.void` | Web §10.2 (modal Void Biaya) | `expense.Void` | 🔁 |
| POST | `/v1/exports` | `export.run` | Web §5–§10 (Export Excel/CSV) | `exporter.Create` | 🔁 |
| GET | `/v1/import-templates` | `import.manage` | Web §5.1–5.3 (Import Massal) | `importer.ListTemplates` |  |
| GET | `/v1/import-templates/{resource}` | `import.manage` | Web (Unduh template) | `importer.GetTemplate` |  |
| GET | `/v1/imports` | `import.manage` | Web (Riwayat impor) | `importer.List` |  |
| POST | `/v1/imports` | `import.manage` | Web (Unggah) | `importer.Create` | 🔁 |
| GET | `/v1/imports/{id}` | `import.manage` | Web (Validasi / Pratinjau) | `importer.Get` |  |
| POST | `/v1/imports/{id}/cancel` | `import.manage` | Web (Batalkan impor) | `importer.Cancel` | 🔁 |
| POST | `/v1/imports/{id}/commit` | `import.manage` | Web (Proses impor) | `importer.Commit` | 🔁 |
| GET | `/v1/imports/{id}/rows` | `import.manage` | Web (Pratinjau baris) | `importer.ListRows` |  |
| PATCH | `/v1/invoices/{id}` | `invoice.manage` | Web §9.5 (Ubah / Revisi Invoice) | `invoice.Revise` |  |
| POST | `/v1/invoices/{id}/void` | `invoice.void` | Web §9.5 (Void Invoice) | `invoice.Void` | 🔁 |
| GET | `/v1/jobs/{id}` | `—` | Web (status pekerjaan latar) | `job.Get` |  |
| GET | `/v1/labels` | `label.print` | Web §8.2 (Riwayat Cetak Label) | `label.List` |  |
| POST | `/v1/labels` | `label.print` | Web §5.1, §6.1, §8.2, §8.4 (Cetak Label) | `label.Create` | 🔁 |
| GET | `/v1/legacy-service-notes` | `sales.view` | Web §9.3 (Riwayat Sebelum Digabung) | `servicenote.List` |  |
| POST | `/v1/livestock/bulk-actions` | `livestock.manage` | Web §5.1 (bar aksi massal) | `livestock.BulkAction` | 🔁 |
| GET | `/v1/master-data` | `master.view` | Web §12.2 Master Data (beranda) | `masterdata.ListDatasets` |  |
| GET | `/v1/master-data/{dataset}` | `master.view` | Web §12.2 (daftar per data) | `masterdata.List` |  |
| POST | `/v1/master-data/{dataset}` | `master.manage` | Web §12.2 (Tambah) | `masterdata.Create` | 🔁 |
| DELETE | `/v1/master-data/{dataset}/{id}` | `master.manage` | Web §12.2 (Hapus) | `masterdata.Delete` |  |
| GET | `/v1/master-data/{dataset}/{id}` | `master.view` | Web §12.2 (Ubah) | `masterdata.Get` |  |
| PATCH | `/v1/master-data/{dataset}/{id}` | `master.manage` | Web §12.2 (Ubah) | `masterdata.Update` |  |
| POST | `/v1/partners` | `partner.manage` | Web §10.1 (Tambah Mitra) | `partner.Create` | 🔁 |
| PATCH | `/v1/partners/{id}` | `partner.manage` | Web §10.1 (Ubah Mitra) | `partner.Update` |  |
| GET | `/v1/partners/{id}/claims` | `partner.view` | Web §10.1 (tab Klaim) | `partner.ListClaims` |  |
| POST | `/v1/partners/{id}/claims` | `partner.manage` | Web §10.1 (tab Klaim) | `partner.CreateClaim` | 🔁 |
| PATCH | `/v1/partners/{id}/claims/{claim_id}` | `partner.manage` | Web §10.1 (tab Klaim) | `partner.UpdateClaim` |  |
| POST | `/v1/partners/{id}/claims/{claim_id}/resolve` | `settlement.manage` | Web §10.1 (tab Klaim) | `partner.ResolveClaim` | 🔁 |
| POST | `/v1/partners/{id}/contracts` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.CreateContract` | 🔁 |
| PATCH | `/v1/partners/{id}/contracts/{contract_id}` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.UpdateContract` |  |
| POST | `/v1/partners/{id}/contracts/{contract_id}/complete` | `partner.manage` | Web §10.1 (tab Kontrak) | `partner.CompleteContract` | 🔁 |
| GET | `/v1/partners/{id}/settlements` | `settlement.view` | Web §10.1 (tab Settlement) | `partner.ListSettlements` |  |
| POST | `/v1/partners/{id}/settlements` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.CreateSettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/preview` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.PreviewSettlement` |  |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/approve` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.ApproveSettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/cancel` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.CancelSettlement` | 🔁 |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/pay` | `settlement.manage` | Web §10.1 (tab Settlement) | `partner.PaySettlement` | 🔁 |
| POST | `/v1/payments/{id}/void` | `payment.void` | Web §9.8 (modal Void) | `payment.Void` | 🔁 |
| POST | `/v1/payrolls` | `payroll.manage` | Web §7.5 (Buat Slip Gaji) | `payroll.Create` | 🔁 |
| PATCH | `/v1/payrolls/{id}` | `payroll.manage` | Web §7.5 (Ubah) | `payroll.Update` |  |
| POST | `/v1/payrolls/{id}/cancel` | `payroll.void` | Web §7.5 (Batalkan) | `payroll.Cancel` | 🔁 |
| GET | `/v1/permissions` | `role.view` | Web §12.4 (matriks modul × aksi) | `role.ListPermissions` |  |
| POST | `/v1/reports/{id}/export-jobs` | `report.view` | Web §11.2 (Export besar) | `report.ExportAsync` | 🔁 |
| POST | `/v1/revenues/{id}/void` | `finance.void` | Web §10.3 (Void pendapatan manual lama) | `revenue.Void` | 🔁 |
| GET | `/v1/roles` | `role.view` | Web §12.4 Hak Akses | `role.List` |  |
| POST | `/v1/roles` | `role.manage` | Web §12.4 (Tambah Role) | `role.Create` | 🔁 |
| DELETE | `/v1/roles/{id}` | `role.manage` | Web §12.4 (Hapus) | `role.Delete` |  |
| GET | `/v1/roles/{id}` | `role.view` | Web §12.4 (Atur Role) | `role.Get` |  |
| PATCH | `/v1/roles/{id}` | `role.manage` | Web §12.4 (Atur Role) | `role.Update` |  |
| DELETE | `/v1/sales-orders/{id}` | `sales.void` | Web §9.2 (Hapus draft) | `salesorder.DeleteDraft` |  |
| POST | `/v1/sales-orders/{id}/cancel` | `sales.void` | Web §9.2 (Batalkan SO) | `salesorder.Cancel` | 🔁 |
| GET | `/v1/sales-orders/{id}/chiller-details` | `sales.view` | Web §9.2, §9.5 (Lampiran Chiller) | `salesorder.GetChillerDetails` |  |
| PUT | `/v1/sales-orders/{id}/chiller-details` | `sales.manage` | Web §9.2, §9.5 (Lampiran Chiller) | `salesorder.SaveChillerDetails` |  |
| GET | `/v1/scan/identify` | `scan.use` | Web §13.1 Scan & Trace | `scan.Identify` |  |
| GET | `/v1/settings/backups` | `system.backup` | Web §12.11 Backup | `backup.List` |  |
| POST | `/v1/settings/backups` | `system.backup` | Web §12.11 Backup (Backup Sekarang) | `backup.Create` | 🔁 |
| PUT | `/v1/settings/backups/drive` | `system.backup` | Web §12.11 Backup (Pasang Google Drive) | `backup.SetDrive` |  |
| GET | `/v1/settings/document-templates` | `settings.view` | Web §12.8 Template Dokumen | `settings.GetTemplates` |  |
| PATCH | `/v1/settings/document-templates` | `settings.manage` | Web §12.8 Template Dokumen | `settings.UpdateTemplates` |  |
| GET | `/v1/settings/email` | `system.email` | Web §12.12 Email | `email.Get` |  |
| PATCH | `/v1/settings/email` | `system.email` | Web §12.12 Email (Keamanan Akun) | `email.UpdatePolicy` |  |
| PUT | `/v1/settings/email` | `system.email` | Web §12.12 Email (Pengirim) | `email.Update` |  |
| POST | `/v1/settings/email/test` | `system.email` | Web §12.12 Email (Kirim Email Percobaan) | `email.SendTest` | 🔁 |
| GET | `/v1/settings/general` | `settings.view` | Web §12.1 Umum | `settings.GetGeneral` |  |
| PATCH | `/v1/settings/general` | `settings.manage` | Web §12.1 Umum | `settings.UpdateGeneral` |  |
| GET | `/v1/settings/language` | `settings.view` | Web §12.6 Bahasa | `settings.GetLanguage` |  |
| PATCH | `/v1/settings/language` | `settings.manage` | Web §12.6 Bahasa | `settings.UpdateLanguage` |  |
| GET | `/v1/settings/numbering` | `settings.view` | Web §12.7 Nomor Dokumen | `settings.GetNumbering` |  |
| PATCH | `/v1/settings/numbering` | `settings.manage` | Web §12.7 Nomor Dokumen | `settings.UpdateNumbering` |  |
| POST | `/v1/settings/numbering/preview` | `settings.view` | Web §12.7 (contoh nomor berikutnya) | `settings.PreviewNumbering` |  |
| GET | `/v1/settings/system` | `system.view` | Web §12.10 Sistem | `settings.GetSystem` |  |
| POST | `/v1/shipments/{id}/cancel` | `shipment.void` | Web §9.9 (modal Batalkan Pengiriman) | `shipment.Cancel` | 🔁 |
| GET | `/v1/traces/{type}/{id}` | `trace.view` | Web §13.1 (Hasil Trace), §8.4 (Trace LOT) | `trace.Get` |  |
| POST | `/v1/transfers/{id}/complete` | `transfer.manage` | Web §6.2 (stepper Selesai) | `transfer.Complete` | 🔁 |
| POST | `/v1/transfers/{id}/receive` | `transfer.receive` | Web §6.2 (Konfirmasi Penerimaan) | `transfer.Receive` | 🔁 |
| GET | `/v1/users` | `user.view` | Web §12.3 User & Roles | `user.List` |  |
| POST | `/v1/users` | `user.manage` | Web §12.3 (Tambah User) | `user.Create` | 🔁 |
| GET | `/v1/users/{id}` | `user.view` | Web §12.3 (Ubah) | `user.Get` |  |
| PATCH | `/v1/users/{id}` | `user.manage` | Web §12.3 (Ubah) | `user.Update` |  |
| POST | `/v1/users/{id}/invitation` | `user.manage` | Web §12.3 (kirim ulang undangan) | `user.ResendInvitation` | 🔁 |
| POST | `/v1/users/{id}/reset-password` | `user.manage` | Web §12.3 (seksi Password) | `user.ResetPassword` | 🔁 |
| DELETE | `/v1/weigh-notes/{id}` | `sales.void` | Web §9.4 (Hapus draft) | `weighnote.DeleteDraft` |  |
| POST | `/v1/weigh-notes/{id}/complete` | `sales.manage` | Web §9.4 (nota draft lama) | `weighnote.Complete` | 🔁 |
| PUT | `/v1/weigh-notes/{id}/lines` | `sales.manage` | Web §9.4 (nota draft lama) | `weighnote.SaveLines` |  |
| POST | `/v1/weigh-notes/{id}/void` | `sales.void` | Web §9.4 (Void nota timbang) | `weighnote.Void` | 🔁 |
