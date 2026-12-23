# Perubahan API untuk Android

Satu berkas berisi satu perubahan API yang harus diikuti aplikasi Android. Nama berkas: `YYYY-MM-DD-topik.md`.

Aslinya ada di repo API (`afms-api/docs/perubahan-android/`). Folder ini di repo Android adalah salinan yang ditulis oleh `./afms.sh android`.

## Untuk agen Android

1. Kerjakan dari tanggal terlama. Lewati catatan yang sudah tercantum di `docs/perubahan-api-selesai.md` di repo Android.
2. Setelah selesai, tambahkan satu baris di berkas itu (buat bila belum ada): nama catatan, nomor tugas yang selesai, dan yang belum bisa diuji.
3. Jangan menyunting apa pun di `docs/paket-android/afms-api/docs/`. Bila kontraknya tampak salah, laporkan supaya diperbaiki di repo API.
4. Bila catatan berbeda dengan prototipe, ikuti catatan dan tandai teksnya `TODO(design)`.
5. Perhatikan baris **Menunggu deploy**. Sebelum API-nya terpasang di produksi, uji dengan `FakeRepository`.

## Untuk yang mengubah API

Aturannya ada di `afms-api/AGENTS.md` §4. Perubahan baru selalu menjadi berkas baru. Catatan lama hanya diubah untuk membetulkan kesalahan, dan namanya tidak diganti karena agen Android melacaknya lewat nama.

Jangan menulis data asli (nama customer, nomor telepon, nominal), alamat server, atau rahasia di catatan.

```markdown
# <Apa yang berubah>

- **Kontrak:** `endpoints/NN-….md`, bagian …
- **Aplikasi yang sudah terpasang:** tetap jalan | rusak di layar …
- **Menunggu deploy:** ya | tidak

## Yang berubah di API
Sebelum dan sesudah: path, field, enum, kode galat, kalimat pesan, atau izin.

## Yang harus dilakukan di Android
Layar atau berkas, perilaku baru, dan teks persisnya. Teks baru ditandai `TODO(design)`.

## Uji
Kasus yang harus lulus.
```
