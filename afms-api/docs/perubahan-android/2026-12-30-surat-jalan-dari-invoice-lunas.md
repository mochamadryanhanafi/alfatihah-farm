# Pemilih invoice untuk Buat Surat Jalan memuat invoice yang sudah lunas

- **Kontrak:** `endpoints/05-penjualan.md`, bagian `GET /v1/lookups/open-invoices` (`scope`) dan `GET /v1/delivery-notes/prefill`
- **Aplikasi yang sudah terpasang:** tetap jalan. Tanpa `scope`, hasilnya sama seperti sebelumnya.
- **Menunggu deploy:** ya

## Yang berubah di API

`GET /v1/lookups/open-invoices` menerima `scope`.

| `scope` | Isi |
|---|---|
| `outstanding` (bawaan) | invoice yang belum lunas; untuk Catat Pembayaran |
| `deliverable` | invoice berisi barang yang belum punya surat jalan, termasuk yang sudah `paid`; untuk Buat Surat Jalan |

Nilai lain dibalas `400 bad_request`. Bentuk butirnya sama.

Aturan lama yang sering terlewat: surat jalan mandiri (`invoice_id` null) tidak terhubung ke Sales Order. Ternak dan stok tidak keluar, dan Sales Order tidak bisa diselesaikan.

## Yang harus dilakukan di Android

1. Di Buat Surat Jalan (AFMS-514), pemilih invoice memakai `scope=deliverable`. Catat Pembayaran (AFMS-517) tidak berubah.
2. Di Detail Sales Order (AFMS-506), tampilkan tombol `Buat Surat Jalan` bila `allowed_actions` memuat `create_delivery_note`. Tombol itu membuka AFMS-514 dengan `invoiceId` dari `document_flow.invoice.id`.

## Uji

- Sales Order yang invoicenya lunas dan belum punya surat jalan: tombol muncul, item terisi dari invoice.
- Setelah surat jalan itu berangkat dan diterima, `completion_state` menjadi `ready`.
- Invoice lunas muncul di pemilih Buat Surat Jalan, tetapi tidak di Catat Pembayaran.
