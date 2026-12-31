# Kode email saat ubah password dan password sementara

- **Kontrak:** `endpoints/01-inti-umum.md` §4.1, §4.3 (`Me`), §5.1, §5.7, §5.22–§5.24
- **Aplikasi yang sudah terpasang:** tetap jalan selama kedua sakelar di web Pengaturan → Email mati (bawaannya mati). Bila sakelar kode dinyalakan, Ubah Password di versi lama selalu ditolak karena belum punya kolom kode.
- **Menunggu deploy:** ya

## Yang berubah di API

`Me` (dari `GET /v1/me` dan `POST /v1/auth/login`) menambah dua boolean:

| Field | Arti bila `true` |
|---|---|
| `password_code_required` | ubah password memerlukan kode dari email |
| `must_change_password` | password dibuatkan admin dan belum diganti; di Android tidak pernah sampai ke layar karena login sudah ditolak |

**Ubah password.** Endpoint baru `POST /v1/me/email-code` dengan body `{"purpose": "change_password"}` dan `Idempotency-Key`:

| Status | Arti |
|---|---|
| 200 | `{email_masked, expires_at, resend_after}`; `resend_after` = detik sampai boleh meminta lagi |
| 409 `state_conflict` | kode tidak diperlukan; muat ulang `Me` |
| 422 `email_failed` | email gagal terkirim; tampilkan `message` |
| 429 | terlalu sering; tunggu sesuai header `Retry-After` |

`POST /v1/me/password` menerima `email_code` (6 digit, berlaku 10 menit, sekali pakai). Galatnya `422 validation_failed` pada field `email_code`:

- `Masukkan kode yang dikirim ke email Anda.`
- `Kode salah. Periksa lagi email Anda.`
- `Kode sudah tidak berlaku. Minta kode baru.` (kedaluwarsa, sudah dipakai, atau 5 kali salah)

**Password sementara.** Galat baru `403 password_change_required` dengan pesan `Password sementara harus diganti dulu. Buka AFMS di browser untuk memverifikasi email dan membuat password baru.` Muncul di:

- `POST /v1/auth/login` dari Android walau email dan password benar; sesi tidak dibuat.
- Endpoint mana pun di tengah sesi, bila akun masih ditandai.

`POST /v1/me/first-login` dan `POST /v1/auth/forgot-password` hanya dipakai web.

## Yang harus dilakukan di Android

1. **AFMS-002 Login:** pada `403 password_change_required`, tampilkan `message` dari server di banner galat Login. Jangan disamakan dengan email/password salah atau dengan 403 "tidak punya akses".
2. **Penanganan galat umum:** kode yang sama di tengah sesi menghapus sesi lokal dan kembali ke Login dengan `message` itu.
3. **AFMS-903 Ubah Password**, hanya bila `Me.password_code_required`:
   - Tambah kolom `Kode dari Email` (papan ketik angka) dan tombol `Kirim Kode`. Prototipe tidak menggambarnya, jadi tandai `TODO(design)`.
   - Setelah terkirim: `Kode dikirim ke {email_masked}. Berlaku 10 menit. Periksa juga folder spam.` dan tombol menjadi `Kirim Ulang ({detik})`, nonaktif sampai hitungan habis.
   - Kirim `email_code` bersama password. Galat field tampil di bawah kolomnya.
   - Kunci tombol selama proses. Jangan menyimpan atau mencatat kode di log.
4. Bila `false`, layar tetap seperti sekarang dan `email_code` tidak dikirim.
5. Muat ulang `Me` saat layar Ubah Password dibuka, karena sakelar bisa berubah kapan saja.
6. Teks `Lupa password? Hubungi admin farm.` di Login tetap.

Setelah versi ini terpasang di semua HP, laporkan ke pemilik supaya sakelar **Wajib kode email saat ubah password** boleh dinyalakan.

## Uji

- `password_code_required = false`: kolom kode tidak ada dan ubah password berjalan seperti semula.
- `true`: kode kosong, salah, dan kedaluwarsa menampilkan pesan masing-masing di kolom kode.
- `email_failed` dan 429 saat meminta kode tidak menghapus isian password.
- Login dengan `403 password_change_required` tetap di Login, menampilkan pesan server, dan tidak menyimpan token.
- Kode yang sama di tengah sesi mengakhiri sesi satu kali, tanpa berulang.

`dummy-data/` belum memuat kedua field `Me` ini; anggap `false` bila tidak ada.
