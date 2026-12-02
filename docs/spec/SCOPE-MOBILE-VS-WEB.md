# SCOPE-MOBILE-VS-WEB.md — Apa yang TIDAK dikerjakan di aplikasi HP

Prototipe dengan sengaja membatasi aplikasi Android. Fitur di bawah **tidak boleh dibuat** di aplikasi (tampilkan teks petunjuk persis seperti di prototipe, atau tautan **Kelola di Web**). Semua kalimat diambil dari prototipe.

## 1. Layar “Kelola di Web” (AFMS-906)

Isi layar (urut): `Kelola di Web` · `Fitur berikut tidak tersedia di aplikasi HP. Kelola lewat website AFMS.` · `Master Data` · `Data dasar seperti kandang, jenis pakan, dan kategori biaya.` · `Buka di browser` · `User dan Hak Akses` · `Tambah pengguna, atur peran, dan ubah hak akses.` · `Buka di browser` · `Audit Trail` · `Riwayat perubahan data beserta siapa yang mengubahnya.` · `Buka di browser` · `Import Excel` · `Unggah data massal dari file Excel atau CSV.` · `Buka di browser` · `Tutup Periode` · `Kunci transaksi pada periode yang sudah selesai.` · `Buka di browser` · `Template Dokumen` · `Atur format nota, invoice, kwitansi, dan surat jalan.` · `Buka di browser` · `Pengaturan Sistem` · `Pengaturan umum aplikasi dan integrasi.` · `Buka di browser` · `Tombol hanya tampil untuk peran yang diizinkan. Tautan dibuka di browser.`

Layar ini hanya tampil untuk peran selain ABK (menu Akun). Tautan membuka browser ke website AFMS (URL dari konfigurasi).

## 2. Pernyataan batas per layar

| Layar | Teks petunjuk di prototipe |
|---|---|
| `ABK-Detail` | Tab Gaji hanya tampil untuk peran dengan izin gaji. Perubahan data ABK dilakukan di website. |
| `ABK-Form` | Dibuat di website. ABK menerima undangan untuk mengatur kata sandi. |
| `Biaya` | Biaya bertanda Sistem dibuat otomatis oleh modul lain dan hanya dapat dikoreksi dari transaksi sumbernya. Biaya pada periode yang sudah ditutup hanya dapat dikoreksi melalui Adjustment di web. |
| `Biaya` | Void biaya dilakukan di web. |
| `Buat-Sales-Order` | Lampiran rincian biaya mobil chiller (rute, jarak, jam lembur) diisi lewat web. |
| `Detail-Blok` | Label QR dicetak lewat web. |
| `Detail-Customer` | Menghapus customer dilakukan lewat web. Customer yang sudah punya transaksi hanya dinonaktifkan. |
| `Detail-Invoice` | Kwitansi dibuat otomatis dari sales order dan menjadi Lunas setelah invoice dibayar penuh. Ubah, revisi, dan void invoice dilakukan lewat web. |
| `Detail-Karkas` | Label karkas dicetak lewat web. |
| `Detail-Mutasi` | Penerimaan dan penyelesaiannya dilakukan lewat web. |
| `Detail-Nota-Timbang` | Draft lama. Input bobot, penyelesaian, dan penghapusan draft dilakukan lewat web. |
| `Detail-Nota-Timbang` | Void nota timbang dilakukan lewat web. Nota yang dipakai invoice aktif tidak dapat dibatalkan. |
| `Detail-Pembayaran` | Void pembayaran dilakukan lewat web. |
| `Detail-Pengiriman` | Membatalkan pengiriman dilakukan lewat web. |
| `Detail-Sales-Order` | Membatalkan sales order dan menghapus draft dilakukan lewat web. |
| `Detail-Surat-Jalan` | Void surat jalan dilakukan lewat web. |
| `Gaji-Layar` | Angka contoh. Pembuatan gaji per bulan tetap dilakukan di website. |
| `Item-Baru` | Kategori baru dibuat di web (Master Data). |
| `Jasa-Pupuk` | Catatan dari sebelum digabung ke Sales Order tetap tersimpan dan bisa dilihat serta dicetak lewat web. |
| `Kelola-Web` | Fitur berikut tidak tersedia di aplikasi HP. Kelola lewat website AFMS. |
| `Mitra-Detail` | Hanya baca. Tambah mitra, kontrak, klaim, dan settlement tetap dikerjakan di website. |
| `Mitra-Kontrak` | Hanya baca. Kontrak baru dan perubahan klaim dilakukan di website. Angka contoh. |
| `Mitra-Layar` | Mitra ditambahkan dari website AFMS. Di HP, daftar ini hanya untuk dibaca. |
| `Mitra-Ledger` | Hanya baca. Settlement dan pembayaran dilakukan di website. Angka contoh. |

## 3. Aturan domain tambahan dari teks di atas

1. **Submit Sales Order** membuat **Nota Timbang + Invoice + Kwitansi sekaligus**; kirim ulang **tidak** membuat dokumen ganda (idempoten — kirim `Idempotency-Key`). **Simpan & Ajukan** / **Draft** belum membuat dokumen.
2. **Kwitansi** dibuat otomatis dari Sales Order dan menjadi **Lunas** setelah invoice dibayar penuh.
3. **Customer** tidak dihapus di HP; yang sudah punya transaksi **hanya dinonaktifkan** (di web).
4. **Nota Timbang** yang dipakai invoice aktif **tidak dapat dibatalkan**.
5. **Mutasi**: “Penerimaan dan penyelesaiannya dilakukan lewat web.” (aplikasi hanya membuat & melihat).
6. **Biaya**: biaya sistem hanya dikoreksi dari transaksi sumber; periode tutup → *Adjustment* di web; Void di web; lampiran rincian biaya mobil chiller (rute, jarak, jam lembur) lewat web.
7. **Item stok**: kategori baru dibuat di web (Master Data).
8. **Label QR** (blok) dan **label karkas** dicetak lewat web.
9. **ABK** dibuat di web; ABK menerima undangan untuk mengatur kata sandi; perubahan data ABK di web. Tab Gaji hanya untuk izin gaji.
10. **Mitra**: hanya baca di HP (tambah mitra, kontrak, klaim, settlement di web).
11. **Gaji**: pembuatan gaji per bulan di web; HP hanya melihat/menyetujui sesuai layar.
12. **Produk daging**: urutan **FEFO** (kedaluwarsa terdekat di atas).
13. **Catatan Jasa Aqiqah/Pupuk lama** (sebelum digabung ke Sales Order) tetap tersimpan & dapat dilihat/dicetak lewat web.
