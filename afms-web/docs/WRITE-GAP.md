# Celah aksi tulis web (dihasilkan otomatis)

Endpoint tulis di kontrak yang jalurnya **belum dipanggil** dari kode `afms-web/src` (pencocokan jalur, perkiraan: bisa meleset beberapa).
Semua endpoint di bawah sudah NYATA di API. Kolom Idem = wajib `Idempotency-Key`.

## A-mitra-keuangan (18)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/accounting-periods/{id}/reopen` | period.Reopen | period.manage | Web §10.5 (modal Buka Kembali) | ya |
| POST | `/v1/adjustments` | adjustment.Create | period.adjust | Web §10.2, §10.3, §10.5 (ajukan) | ya |
| POST | `/v1/adjustments/{id}/approve` | adjustment.Approve | period.approve | Web §10.5 (Adjustment) | ya |
| POST | `/v1/adjustments/{id}/reject` | adjustment.Reject | period.approve | Web §10.5 (Adjustment) | ya |
| POST | `/v1/expenses/{id}/void` | expense.Void | finance.void | Web §10.2 (modal Void Biaya) | ya |
| POST | `/v1/partners/{id}/claims` | partner.CreateClaim | partner.manage | Web §10.1 (tab Klaim) | ya |
| PATCH | `/v1/partners/{id}/claims/{claim_id}` | partner.UpdateClaim | partner.manage | Web §10.1 (tab Klaim) | tidak |
| POST | `/v1/partners/{id}/claims/{claim_id}/resolve` | partner.ResolveClaim | settlement.manage | Web §10.1 (tab Klaim) | ya |
| POST | `/v1/partners/{id}/contracts` | partner.CreateContract | partner.manage | Web §10.1 (tab Kontrak) | ya |
| PATCH | `/v1/partners/{id}/contracts/{contract_id}` | partner.UpdateContract | partner.manage | Web §10.1 (tab Kontrak) | tidak |
| POST | `/v1/partners/{id}/contracts/{contract_id}/complete` | partner.CompleteContract | partner.manage | Web §10.1 (tab Kontrak) | ya |
| POST | `/v1/partners/{id}/settlements` | partner.CreateSettlement | settlement.manage | Web §10.1 (tab Settlement) | ya |
| POST | `/v1/partners/{id}/settlements/preview` | partner.PreviewSettlement | settlement.manage | Web §10.1 (tab Settlement) | tidak |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/approve` | partner.ApproveSettlement | settlement.manage | Web §10.1 (tab Settlement) | ya |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/cancel` | partner.CancelSettlement | settlement.manage | Web §10.1 (tab Settlement) | ya |
| POST | `/v1/partners/{id}/settlements/{settlement_id}/pay` | partner.PaySettlement | settlement.manage | Web §10.1 (tab Settlement) | ya |
| POST | `/v1/payments/{id}/void` | payment.Void | payment.void | Web §9.8 (modal Void) | ya |
| POST | `/v1/revenues/{id}/void` | revenue.Void | finance.void | Web §10.3 (Void pendapatan manual lama) | ya |

## B-penjualan (13)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/delivery-notes/{id}/depart` | deliverynote.Depart | shipment.manage | AFMS-515 | ya |
| POST | `/v1/sales-orders/preview` | salesorder.Preview | sales.manage | AFMS-505 | tidak |
| POST | `/v1/sales-orders/{id}/complete` | salesorder.Complete | sales.manage | AFMS-506 | ya |
| POST | `/v1/sales-orders/{id}/propose` | salesorder.Propose | sales.manage | AFMS-506 | ya |
| POST | `/v1/sales-orders/{id}/submit` | salesorder.Submit | sales.manage | AFMS-506 | ya |
| POST | `/v1/delivery-notes/{id}/void` | deliverynote.Void | sales.void | Web §9.7 (Void Surat Jalan) | ya |
| POST | `/v1/invoices/{id}/void` | invoice.Void | invoice.void | Web §9.5 (Void Invoice) | ya |
| POST | `/v1/sales-orders/{id}/cancel` | salesorder.Cancel | sales.void | Web §9.2 (Batalkan SO) | ya |
| PUT | `/v1/sales-orders/{id}/chiller-details` | salesorder.SaveChillerDetails | sales.manage | Web §9.2, §9.5 (Lampiran Chiller) | tidak |
| POST | `/v1/shipments/{id}/cancel` | shipment.Cancel | shipment.void | Web §9.9 (modal Batalkan Pengiriman) | ya |
| POST | `/v1/weigh-notes/{id}/complete` | weighnote.Complete | sales.manage | Web §9.4 (nota draft lama) | ya |
| PUT | `/v1/weigh-notes/{id}/lines` | weighnote.SaveLines | sales.manage | Web §9.4 (nota draft lama) | tidak |
| POST | `/v1/weigh-notes/{id}/void` | weighnote.Void | sales.void | Web §9.4 (Void nota timbang) | ya |

## C-ternak-kandang (10)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/feedings/{id}/remove-item` | feeding.RemoveItem | feed.manage | AFMS-310 (Hapus catatan) | ya |
| POST | `/v1/stock-items/{id}/adjustments` | stock.CreateAdjustment | feed.manage | AFMS-306 | ya |
| POST | `/v1/stock-items/{id}/delete-movement` | stock.DeleteMovement | feed.manage | AFMS-302 (Hapus transaksi) | ya |
| POST | `/v1/stock-items/{id}/usages` | stock.CreateUsage | feed.manage | AFMS-307 | ya |
| POST | `/v1/stock-purchases` | purchase.Create | master.manage | AFMS-303 | ya |
| POST | `/v1/stock-purchases/{id}/delete` | purchase.Delete | master.manage | AFMS-304 (hapus) | ya |
| POST | `/v1/stock-purchases/{id}/mark-paid` | purchase.MarkPaid | master.manage | AFMS-304 (dialog) | ya |
| POST | `/v1/livestock/bulk-actions` | livestock.BulkAction | livestock.manage | Web §5.1 (bar aksi massal) | ya |
| POST | `/v1/transfers/{id}/complete` | transfer.Complete | transfer.manage | Web §6.2 (stepper Selesai) | ya |
| POST | `/v1/transfers/{id}/receive` | transfer.Receive | transfer.receive | Web §6.2 (Konfirmasi Penerimaan) | ya |

## D-gudang-pemotongan (9)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/cold-storage-receipts` | coldstorage.ReceiveCarcasses | inventory.manage | AFMS-409 | ya |
| POST | `/v1/cold-storage-receipts/manual` | coldstorage.ReceiveManual | inventory.manage | AFMS-410 | ya |
| POST | `/v1/product-stocks/{id}/adjust` | product.AdjustStock | inventory.manage | AFMS-412 | ya |
| POST | `/v1/product-stocks/{id}/move` | product.MoveStock | inventory.manage | AFMS-412 | ya |
| POST | `/v1/product-stocks/{id}/process` | product.ProcessStock | inventory.manage | AFMS-413 | ya |
| POST | `/v1/slaughter-batches/{id}/cancel` | slaughter.CancelBatch | slaughter.manage | AFMS-403 | ya |
| POST | `/v1/slaughter-batches/{id}/complete` | slaughter.CompleteBatch | slaughter.manage | AFMS-403 | ya |
| POST | `/v1/slaughter-batches/{id}/record-weight` | slaughter.RecordWeight | slaughter.manage | AFMS-404 | ya |
| POST | `/v1/labels` | label.Create | label.print | Web §5.1, §6.1, §8.2, §8.4 (Cetak Label) | ya |

## E-tim (12)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/payrolls/{id}/approve` | payroll.Approve | payroll.manage | P-09 (dialog Setujui) | ya |
| POST | `/v1/payrolls/{id}/pay` | payroll.Pay | payroll.manage | P-09 (sheet Catat Pembayaran Gaji) | ya |
| POST | `/v1/performance/{id}/notes` | performance.CreateNote | performance.manage | AFMS-710, P-08 | ya |
| POST | `/v1/tasks/{id}/cancel` | task.Cancel | task.manage | P-04 (sheet Batalkan Tugas) | ya |
| POST | `/v1/tasks/{id}/complete` | task.Complete | task.manage | AFMS-705 (sheet Tandai Selesai) | ya |
| POST | `/v1/tasks/{id}/reject` | task.Reject | task.manage | AFMS-705 (sheet Tolak) | ya |
| POST | `/v1/tasks/{id}/reopen` | task.Reopen | task.manage | P-04 (dialog Buka lagi) | ya |
| POST | `/v1/tasks/{id}/start` | task.Start | task.manage | AFMS-705 | ya |
| POST | `/v1/tasks/{id}/verify` | task.Verify | task.manage | AFMS-705 (sheet Verifikasi Tugas) | ya |
| POST | `/v1/employees/{id}/invitation` | employee.Invite | user.manage | AFMS-ABK-Form, Web §7.1 (Akun login) | ya |
| PUT | `/v1/employees/{id}/salary` | employee.UpdateSalary | payroll.manage | Web §7.1 (seksi Gaji) | tidak |
| POST | `/v1/payrolls/{id}/cancel` | payroll.Cancel | payroll.void | Web §7.5 (Batalkan) | ya |

## F-pengaturan-admin (6)

| Metode | Jalur | Handler | Izin | Layar desain | Idem |
|---|---|---|---|---|---|
| POST | `/v1/imports` | importer.Create | import.manage | Web (Unggah) | ya |
| POST | `/v1/imports/{id}/cancel` | importer.Cancel | import.manage | Web (Batalkan impor) | ya |
| POST | `/v1/imports/{id}/commit` | importer.Commit | import.manage | Web (Proses impor) | ya |
| POST | `/v1/reports/{id}/export-jobs` | report.ExportAsync | report.view | Web §11.2 (Export besar) | ya |
| POST | `/v1/users/{id}/invitation` | user.ResendInvitation | user.manage | Web §12.3 (kirim ulang undangan) | ya |
| POST | `/v1/users/{id}/reset-password` | user.ResetPassword | user.manage | Web §12.3 (seksi Password) | ya |

