# dummy-data — data contoh untuk `FakeRepository`

Data **fiktif** (bukan data nyata) untuk membangun aplikasi Android sebelum API sungguhan ada. Bentuk setiap berkas = **persis badan respons HTTP** di `afms-api/docs/endpoints/NN-*.md`, sehingga `FakeRepository` cukup membaca berkas ini dan nanti diganti implementasi Retrofit tanpa mengubah model UI.

```sh
node dummy-data/validate.js      # JSON valid · uang/bobot bilangan bulat · ABK tanpa rupiah · format eartag
```

## Isi

| Folder | Domain | Berkas | Kontrak |
|---|---|---|---|
| `_shared.json` | registri ID bersama (farm, pengguna, kandang, blok, ternak, customer, supplier, mitra, ABK, gudang) | 1 | — |
| `01-inti-umum/` | auth, akun, beranda per peran, menu, scan, pencarian, notifikasi, dokumen, unggah, lookup | 141 | `01-inti-umum.md` |
| `02-ternak/` | ternak, masuk, timbang, kesehatan, karantina, keluar, kematian | 187 | `02-ternak.md` |
| `03-kandang-stok/` | kandang, blok, mutasi, serah terima, stok, pembelian, pakan | 188 | `03-kandang-stok.md` |
| `04-pemotongan-gudang/` | pemotongan, karkas, cold storage, produk/LOT | 196 | `04-pemotongan-gudang.md` |
| `05-penjualan/` | customer, SO, nota, invoice, kwitansi, SJ, pembayaran, pengiriman | 340 | `05-penjualan.md` |
| `06-keuangan-tim-laporan/` | biaya, pendapatan, profitabilitas, mitra, ABK, tugas, performa, gaji, laporan | 244 | `06-keuangan-tim-laporan.md` |

Tiap folder punya `README.md`: tabel **berkas ↔ method+path ↔ layar AFMS-NNN ↔ varian**, daftar **asumsi**, dan **ID yang dipakai domain lain**. Baca itu sebelum memakai berkas.

Nama berkas: `<resource>.<op>[.<varian>].json`. Varian umum: `*.empty` (belum ada data), `*.search-no-match` / `*.filter-empty` (kosong karena saringan — teks UI berbeda), `*.page2…`, `*.error-*` (galat), dan akhiran peran (`.abk`, `.role-abk`, `.farm-manager`, `.finance`, …). Pada varian peran terbatas, field uang **dihilangkan** (bukan `null`/`0`).

## Aturan pakai (Android)

1. Salin ke `app/src/main/assets/dummy/` (atau `debug/assets`), **bukan** ke build rilis. Jangan hardcode isinya di Composable.
2. `FakeRepository` memilih berkas dari parameter (`q`, `page`, `status`, peran dari `Session`). Varian peran memakai `Session.can(...)`, bukan nama peran.
3. Tanggal "hari ini" di dummy **tidak sama** dengan jam perangkat (lihat §Ketidakselarasan). Jangan menghitung ulang "terlambat N hari" dari jam perangkat pada `FakeRepository`; tampilkan nilai di berkas.
4. Token, URL, dan `request_id` di berkas adalah string dummy. Tidak ada rahasia.
5. Jangan menyunting berkas untuk "membetulkan" tampilan; bila data salah, perbaiki di sini dan laporkan.

## Ketidakselarasan lintas domain (diketahui, belum diperbaiki)

Setiap domain **konsisten ke dalam** (summary = isi data, total = jumlah baris, sisa invoice = total − terbayar), tetapi enam domain ditulis paralel dan **belum disatukan sepenuhnya**:

| # | Ketidakselarasan | Dampak | Perbaikan yang disarankan |
|---|---|---|---|
| 1 | **Tanggal "hari ini"**: domain 01 memakai **2026-11-25 14:30**; domain 02–06 memakai **2026-11-13**. | Beranda & notifikasi (01) menghitung "terlambat N hari" terhadap 25 Nov; daftar domain lain terhadap 13 Nov | Samakan semua ke 13 Nov 2026 (angka prototipe) |
| 2 | **Populasi ternak**: `_shared.json` 44 ekor dan domain 03 (kandang/blok: 16/16/12) memakai 44; domain 02 menambah 25 ternak (53 aktif, 69 total). | Jumlah ternak di Data Kandang/beranda ≠ Master Data ternak | Jadikan domain 02 acuan; perbarui `_shared.json` dan hitung ulang populasi blok di 01 & 03 |
| 3 | **Blok karantina**: domain 02 memakai `K3-B2` (6 ekor); domain 03 tidak punya blok karantina, semua ternak `healthy`. | Denah blok & beranda tak menampilkan karantina | Tandai `K3-B2` karantina di domain 03 |
| 4 | **Status ternak**: ternak yang menjadi karkas (domain 04) dan yang terjual (domain 05) masih `aktif` di `_shared.json`/02 pada sebagian kasus; DMB-0098/0099/0100 dipakai domain 04 & 05. | Ternak "keluar" tampil di daftar aktif | Domain 02 menyelaraskan status |
| 5 | **ID/nomor yang dibuat dua domain** untuk benda yang sama (invoice, tugas, serah terima, pengiriman, produk/LOT di 01 vs 04/05/06). | Detail dari beranda (01) bisa menunjuk ID yang tak ada di domain pemilik | Domain 01 mengadopsi ID domain pemilik |
| 6 | **Nama produk/LOT** di domain 05 adalah tebakan (hanya ID LOT yang dirujuk). | Teks produk di invoice ≠ stok cold storage | Cocokkan dengan domain 04 |
| 7 | **Pesan galat generik** (`forbidden`, `not_found`, `stale_version`, `internal`, …) ditulis agen, bukan dari spesifikasi. | Teks tidak resmi | Ganti dengan copy resmi AFMS-014 |
| 8 | **Izin peran `management`, `cold-storage`, `auditor`** diturunkan agen (spesifikasi belum mendefinisikan — `README.md` §Pertanyaan terbuka). | Varian peran itu hanya perkiraan | Tunggu daftar izin resmi |
| 9 | **Skor performa ABK**: bobot 40/30/30 (prototipe 40/25/25 tidak berjumlah 100). **Farm Manager melihat 36 laporan**, bukan 43. | Selisih dengan teks prototipe | Keputusan produk |
| 10 | **Dua keputusan "kontrak vs prototipe" di domain 05**: nota timbang 0 ekor tetap dibuat; SO dengan pengiriman berjalan berstatus `shipped` (prototipe: "Diproses"). | Tampilan bisa berbeda dari artboard | Putuskan: ubah kontrak atau data |

Sampai butir 1–6 diselaraskan, **jangan** mengandalkan angka yang melintasi domain (mis. populasi di beranda = jumlah di Master Data). Domain yang berdiri sendiri (satu layar, satu domain) aman dipakai.

## Cara membuat/menambah berkas
Ikuti kontrak endpoint; ID bersama dari `_shared.json`; ID baru di rentang domain pemilik (01: 07000–07999 · 02: 10000–19999 · 03: 20000–29999 · 04: 30000–39999 · 05: 40000–49999 · 06: 50000–59999). Jalankan `validate.js` sebelum commit.
