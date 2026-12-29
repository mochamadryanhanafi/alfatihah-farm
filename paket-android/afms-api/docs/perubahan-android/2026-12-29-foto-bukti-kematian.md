# Foto bukti kematian punya tujuan unggah sendiri

- **Kontrak:** `endpoints/01-inti-umum.md` §3.12; `endpoints/02-ternak.md` §5.27 (`photo_upload_id`) dan Q-10
- **Aplikasi yang sudah terpasang:** tetap jalan. `livestock_document` masih diterima di `POST /v1/mortalities`.
- **Menunggu deploy:** ya

## Yang berubah di API

`POST /v1/uploads` mengenal `purpose` baru.

| `purpose` | Tipe | Izin |
|---|---|---|
| `mortality_proof` | gambar (JPEG, PNG, WebP) ≤ 5 MB, tanpa PDF | `mortality.manage` |

Sebelumnya foto bukti kematian memakai `livestock_document`, yang butuh `livestock.manage`. Akibatnya ABK boleh mencatat kematian tetapi unggahan fotonya ditolak `403 forbidden`.

`POST /v1/mortalities` tidak berubah: `photo_upload_id` tetap opsional, pesan galatnya sama. Foto ternak (ternak masuk, ubah ternak) tetap memakai `livestock_document`.

Server yang belum diperbarui menjawab `422` pada field `purpose`: `Tujuan unggahan tidak valid.`

## Yang harus dilakukan di Android

1. Tambah tujuan `mortality_proof` di `UploadPurpose` (`core/network/ApiFileRepositories.kt`).
2. Pakai tujuan itu untuk foto di Catat Kematian, AFMS-118 (`ApiKematianRepository.create`).
3. Tampilkan area foto untuk semua yang boleh membuka form itu (`mortality.manage`), termasuk ABK. Jangan lagi bergantung pada `livestock.manage`.

Tidak ada teks baru.

Rilis aplikasi ini hanya setelah API terpasang di produksi. Bila lebih dulu, laporan kematian berfoto gagal untuk semua peran.

## Uji

- ABK (`mortality.manage`, tanpa `livestock.manage`) melihat area foto di Catat Kematian.
- Kiriman dengan foto mengunggah `purpose=mortality_proof`, lalu `photo_upload_id` terisi di laporan.
- Kiriman tanpa foto tidak memanggil `POST /v1/uploads`.
- Ternak masuk dan ubah ternak tetap mengirim `purpose=livestock_document`.
