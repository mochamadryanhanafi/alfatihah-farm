# Detail ternak menyebut dokumen yang sedang memakai ternak

- **Kontrak:** `endpoints/02-ternak.md` §4.3 (`current_activities`)
- **Aplikasi yang sudah terpasang:** tetap jalan. Ini field tambahan.
- **Menunggu deploy:** ya

## Yang berubah di API

`GET /v1/livestock/{id}` (dan respons `PATCH`-nya) selalu memuat `current_activities`, daftar `{ kind, id, number, status, date }`. Kosong = `[]`.

| `kind` | Dokumen | Izin |
|---|---|---|
| `sales_order` | Sales Order yang tidak dibatalkan | `sales.view` |
| `shipment` | pengiriman; `number` = nomor Surat Jalan | `shipment.view` |
| `slaughter_batch` | batch potong yang masih mengunci ternak | `slaughter.view` |
| `transfer` | mutasi berstatus `sent` yang belum diterima | `transfer.view` |

Butir yang izinnya tidak dimiliki pemanggil tidak dikirim. Tidak ada nominal dan nama customer.

## Yang harus dilakukan di Android

Tidak ada yang wajib. Prototipe AFMS-102 tidak menggambar bagian ini, jadi jangan ditambahkan ke layar sebelum pemilik memintanya untuk aplikasi.

Pastikan DTO mengabaikan field yang tidak dikenal.

## Uji

- Detail ternak tetap terbuka saat respons memuat `current_activities`, termasuk dengan `kind` yang belum dikenal.
