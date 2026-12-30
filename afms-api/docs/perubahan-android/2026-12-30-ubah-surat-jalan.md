# Surat jalan yang belum selesai bisa diubah

- **Kontrak:** `endpoints/07-web-admin.md` §6.13.6 (`PATCH /v1/delivery-notes/{id}`) dan `endpoints/05-penjualan.md` §4.8, §5.6
- **Aplikasi yang sudah terpasang:** tetap jalan. Field dan aksi baru boleh diabaikan.
- **Menunggu deploy:** ya

## Yang berubah di API

- Endpoint baru `PATCH /v1/delivery-notes/{id}` (izin `sales.manage`, wajib `version`).
- `DeliveryNoteDetail` menambah `version` dan `items[].invoice_item_id` (`null` = baris manual).
- `allowed_actions` surat jalan bisa memuat `edit`.
- `GET /v1/delivery-notes/prefill` menerima `delivery_note_id`, supaya item invoice tetap bisa dimuat untuk surat jalan yang sedang diubah.

| Status pengiriman | Yang boleh diubah |
|---|---|
| `not_departed` | semua isian, termasuk item (customer hanya untuk surat jalan mandiri) |
| `in_transit`, `received` | tujuan, keperluan, unit asal, unit tujuan, akomodasi, nomor polisi, driver, catatan |
| `completed`, `cancelled`, atau surat jalan `void` | tidak ada |

## Yang harus dilakukan di Android

1. Wajib: aksi yang tidak dikenal di `allowed_actions` diabaikan, jangan sampai galat. Isi surat jalan bisa berubah setelah dibuat, jadi Detail Surat Jalan (AFMS-515) dan Detail Pengiriman (AFMS-520) selalu dimuat ulang dari server.
2. Mengubah surat jalan dilakukan lewat web. Layar ubah tidak digambar di prototipe, jadi jangan dibuat sebelum ada keputusan desain.

## Uji

- Detail Surat Jalan dengan `allowed_actions` berisi `edit` tampil seperti biasa.
- Setelah driver diubah dari web, Detail Pengiriman menampilkan driver yang baru setelah dimuat ulang.

`dummy-data/05-penjualan/delivery-notes.*.json` belum memuat `version`, `invoice_item_id`, dan `edit`.
