# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Farm Manager** (pengguna utama permukaan operasional): mengelola kandang, blok, populasi, kesehatan, timbang, mutasi, tugas, dan serah terima shift ABK. Memakai web **seimbang di HP (di kandang) dan laptop (di kantor)** (dikonfirmasi 18 Des 2026). Tidak menerima nilai rupiah (tanpa izin `finance.view`).
- **Pemilik / Management, Finance, Super Admin**: memakai Dashboard ringkasan (populasi, operasional, keuangan sesuai izin) dan modul penjualan/keuangan/pengaturan.
- **Tim Cold Storage, Auditor**: izin terbatas; detailnya masih keputusan produk (lihat `docs/OPEN-QUESTIONS.md`).
- **ABK / Anak Kandang**: terutama memakai aplikasi Android; tidak pernah menerima nilai rupiah di klien mana pun.

## Product Purpose

AFMS (Alfatihah Farm Management System) adalah sistem manajemen farm untuk Alfatihah Farm Boyolali: pencatatan ternak dari masuk sampai keluar (timbang, kesehatan, karantina, mutasi, kematian, pemotongan), kandang & blok, stok pakan, tim kandang, penjualan, dan keuangan. Web adalah aplikasi lengkap; aplikasi Android adalah subset lapangan darinya. Berhasil bila tim farm bisa memutuskan dan mencatat pekerjaan harian dengan cepat dan datanya bisa dipercaya.

## Operating Context

- Lokasi: kandang di Boyolali (Kandang 1, Kandang 2, Kandang Portable — data blok dari PDF data blok farm); web dibuka di HP di area kandang dan di laptop kantor.
- Alur harian Farm Manager: memeriksa ternak sakit/karantina, isi vs kapasitas blok (termasuk blok kosong sebagai tujuan mutasi), ternak yang belum ditimbang, tugas hari ini dan serah terima shift.
- Blok kandang punya QR (Scan QR membuka blok). Dokumen bernomor (SO, invoice, surat jalan, mutasi) dibuat server.

## Capabilities and Constraints

- Frontend SvelteKit (Svelte 5 runes) ke API Go (`afms-api`); kontrak endpoint di `afms-api/docs/endpoints/` adalah sumber kebenaran. Butir bertanda ⚠ di kontrak adalah keputusan terbuka dan tidak dijawab sendiri.
- **Server adalah sumber kebenaran** untuk nomor dokumen, status, total, izin, daftar master. Klien tidak menghitung ulang angka bisnis.
- **Izin, bukan nama peran.** Elemen dipilih lewat `permissions[]` dari server; `role_code` hanya untuk tampilan. Varian beranda dipilih server (`variant` di `GET /v1/home`).
- Uang = bilangan bulat rupiah; bobot `12.118,4 kg`; tanggal `13 Nov 2026`; zona `Asia/Jakarta`.
- Bahasa antarmuka Indonesia (ID | EN direncanakan). Copy tidak dikarang: teks baru ditandai `TODO(design)` dan ditanyakan.
- Belum ada per blok: jumlah ternak belum ditimbang (hanya per farm/kandang lewat `unweighed_count`).

## Brand Commitments

- Nama: **AFMS — Alfatihah Farm Management System**, farm **Alfatihah Farm Boyolali**.
- Logo adalah aset jadi; tidak digambar ulang atau diberi tint.
- Nilai produk: **amanah, jelas, cepat dipakai di kandang**.

## Evidence on Hand

- Data farm nyata sudah diimpor ke produksi (ternak, kandang, 83 blok dengan kapasitas dari PDF data blok).
- Data contoh untuk pengembangan: `../dummy-data/` dan seed dev API ("Farm Contoh"). Nama orang, nominal, dan eartag di dalamnya adalah dummy.
- Tidak ada testimoni, angka kinerja, atau klaim dampak; jangan dibuat.

## Product Principles

1. **Yang perlu ditindak lebih dulu daripada yang sekadar dicatat**: ternak sakit, blok penuh, dan pekerjaan terlambat harus terlihat sebelum statistik umum.
2. **Setiap angka adalah pintu**: angka ringkasan menaut ke daftar terfilter yang menjelaskannya.
3. **HP adalah kelas satu**: pekerjaan di kandang harus selesai dengan satu tangan di layar kecil, tanpa kehilangan aksi.
4. **Amanah atas data**: tampilkan apa yang dikirim server, tandai data contoh, jangan menyamarkan galat.
5. **Izin membentuk tampilan**: yang tidak diizinkan dihilangkan, bukan dinonaktifkan; rupiah tidak pernah bocor ke peran tanpa izin.

## Accessibility & Inclusion

- Target sentuh ≥ 44 px; status tidak hanya dibedakan dengan warna (selalu ada teks/angka).
- Tetap terbaca pada skala fonta 130 % dan aksi utama tidak hilang pada 200 %.
- Dipakai di luar ruangan di area kandang: kontras teks harus tinggi.
