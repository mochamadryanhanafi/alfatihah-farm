# Tugas agen Android: penyesuaian dengan API per 23 Des 2026

Untuk agen yang mengerjakan proyek `alfatihahfarm` (Kotlin + Compose). Aturan `AGENTS.md` di repo Android tetap berlaku.

Nomor baris diambil dari working tree 23 Des 2026 dan bisa bergeser. Cari berdasarkan nama string atau fungsi.
Singkatan path: `net/` = `core/network/`, `sales/` = `feature/sales/`, keduanya di bawah `app/src/main/java/com/example/alfatihahfarm/`.

## Ringkasan

| # | Tugas | Jenis | Menunggu deploy API? |
|---|---|---|---|
| 0 | Perbarui salinan kontrak API | persiapan | tidak |
| 1 | Form tersangkut setelah ditolak server | **bug** | tidak |
| 2 | Bukti bayar dan foto gagal diunggah ulang | **bug** | tidak |
| 3 | Pilihan obat dan blok karantina salah isi | **bug** | tidak |
| 4 | Kwitansi terbit per pembayaran | teks dan label | tidak, sudah di `main` (`f524f74`) |
| 5 | Satuan jasa dan pupuk dari server | data dan teks | ya (`2fcc0e0`), tetapi bisa dikerjakan dulu dengan cadangan di bawah |
| 6 | Peringatan biaya terlalu kecil | fitur kecil | tidak, sudah di `main` (`0a0871a`) |
| 7 | Saran Penyebab Kematian | fitur kecil | tidak, sudah di `main` (`072c576`) |
| 8 | Istilah status sama dengan web | teks | tidak |

Kerjakan 0–3 dulu. "Sudah di `main`" berarti kodenya sudah di-push; pastikan server produksi sudah memakainya sebelum menguji ke sana.

## 0. Perbarui salinan kontrak

`docs/paket-android/afms-api/docs/` di repo Android sudah tertinggal. Salin versi terbaru dari repo API (`afms-api/docs/`):

- `endpoints/02-ternak.md`
- `endpoints/05-penjualan.md`
- `endpoints/06-keuangan-tim-laporan.md`
- `endpoints/07-web-admin.md`
- `MOBILE-ALIGNMENT.md`

Dokumen kontrak lain yang ada di salinan itu masih sama.

## 1. Form tersangkut setelah ditolak server

**Gejala.** Server menolak (mis. `422 Harga harus lebih dari 0.`), pengguna membetulkan isian, lalu menekan Simpan lagi. Jawabannya selalu `Idempotency-Key sudah dipakai untuk permintaan lain.` sampai layar ditutup. Bila isiannya tidak diubah, server memutar ulang penolakan lama walaupun penyebabnya sudah beres.

**Sebab.** `idemKey` di ViewModel hanya diganti saat berhasil. Server menyimpan balasan 4xx untuk kunci itu. Balasan 5xx tidak disimpan.

**Cakupan.** Semua ViewModel yang memakai `idemKey`: 29 berkas di `feature/`. `SalesSave.Failed` dan sejenisnya mencampur galat jaringan dengan 4xx, jadi keputusan ganti kunci **tidak bisa** diambil di ViewModel dari `Rejected`/`Failed`.

**Usulan: perbaiki di satu tempat, `net/ApiClient.kt`.** ViewModel tetap memegang kunci logis. `ApiClient` menambahkan nomor giliran di belakangnya setelah server memberi penolakan pasti.

```kotlin
private val turns = ConcurrentHashMap<String, Int>()
private fun wireKey(key: String) = turns[key]?.let { "$key-$it" } ?: key
// setelah balasan akhir diterima (sesudah refresh 401), bila penolakannya pasti:
turns.merge(key, 1, Int::plus)
```

| Balasan | Kunci untuk kiriman berikutnya |
|---|---|
| 400, 403, 404, 409, 422 | **baru** |
| 409 `idempotency_in_progress` | tetap |
| 422 dengan `fields[].code = idempotency_key_reused` | tetap (lihat catatan) |
| 401, 429, 5xx, timeout, jaringan putus | tetap |

Kiriman ulang otomatis setelah refresh 401 harus memakai kunci yang sama.

**Catatan `idempotency_key_reused`.** Setelah perbaikan ini, galat itu hanya muncul bila kiriman pertama putus di jalan lalu isiannya diubah. Kiriman pertama mungkin sudah tersimpan, jadi jangan membuat kunci baru secara otomatis karena dokumennya bisa ganda. Tampilkan: `Kiriman sebelumnya mungkin sudah tersimpan. Periksa daftarnya sebelum mengirim ulang.` `TODO(design)`

**Uji** (`ApiClientTest`):
- 422 lalu kirim lagi → header kunci berbeda.
- Timeout atau 500 lalu kirim lagi → kunci sama.
- `409 idempotency_in_progress` → kunci sama.
- 401, refresh, kirim ulang → kunci sama.

## 2. Bukti bayar dan foto gagal diunggah ulang

**Gejala.** Pembayaran dengan bukti ditolak sekali atau putus di jalan. Saat disimpan lagi, unggahan buktinya ditolak dengan `Idempotency-Key sudah dipakai untuk permintaan lain.` Tugas 1 saja **tidak** memperbaiki ini, karena unggahan pertamanya berhasil.

**Sebab.** Kunci unggahan tetap (`"$idempotencyKey-proof"`), tetapi `MultipartBody.Builder()` membuat boundary acak di setiap kiriman. Server membandingkan isi mentahnya, sehingga berkas yang sama dianggap isi berbeda.

**Tempat:**
- `net/ApiClient.kt`, fungsi `exec`: `MultipartBody.Builder()`
- `net/ApiPaymentShipmentRepository.kt:108`: `-proof`
- `net/ApiTernakFlowRepositories.kt:140` dan `net/ApiTernakRepository.kt:350`: `-photo`

**Perubahan:**
1. Pakai boundary tetap yang diturunkan dari kunci yang dikirim: `MultipartBody.Builder("afms-$kunci")`. Batas boundary 70 karakter.
2. Tambahkan sidik berkas ke kunci unggahan, mis. `"$idempotencyKey-proof-<16 heksa pertama SHA-256 isi berkas>"`, supaya mengganti foto menghasilkan kunci baru.
3. Nama berkas pada bagian `file` juga harus tetap untuk berkas yang sama.

Dengan boundary tetap, server mengembalikan `id` unggahan yang sama. Isi permintaan pembayarannya pun tetap sama saat dikirim ulang.

**Uji:** unggah berkas yang sama dua kali → badan permintaan identik. Ganti berkas → kunci berbeda.

## 3. Pilihan obat dan blok karantina salah isi

| Tempat | Sekarang | Seharusnya |
|---|---|---|
| `net/ApiKesehatanRepository.kt:187` (obat) | `"category" to "medicine"`, diabaikan server; pakan dan vitamin ikut tampil, lalu ditolak `Obat tidak ditemukan.` bila dipilih | `"kind" to "medicine"` |
| `net/ApiKesehatanRepository.kt:181` (blok karantina) | `"type" to "quarantine"`, diabaikan server; semua blok dianggap karantina | ambil blok per kandang, lalu saring `meta.is_quarantine == true` |
| `net/ApiTernakFlowRepositories.kt:101-103` (ternak masuk) | dua permintaan yang hasilnya sama; semua blok ditandai karantina | satu permintaan, tanda karantina dari `meta.is_quarantine` |

`LookupItem.meta` sudah tersedia. Setelah disaring, kandang tanpa blok karantina menghasilkan daftar kosong, jadi pastikan pemilihnya punya keterangan kosong. Blok karantina ditandai lewat web.

**Uji:** lookup berisi blok campuran → hanya yang `is_quarantine = true` yang masuk `quarantineBlocks`.

## 4. Kwitansi terbit per pembayaran

**Aturan baru** (`05-penjualan.md` §3): kwitansi terbit **hanya saat pembayaran dicatat**, satu kwitansi per pembayaran, sebesar nominal pembayaran itu. Statusnya tidak berubah oleh pembayaran berikutnya. Submit sales order hanya membuat nota timbang dan invoice.

### Teks

Prototipe masih memakai aturan lama, jadi teks di bawah menggantikannya. Tandai `TODO(design)`.

| String | Berkas | Teks baru |
|---|---|---|
| `so_docs_complete` | `strings_fase9b` | `Nota timbang dan invoice sudah dibuat` |
| `bso_submit_note` | `strings_fase9b` | `Submit membuat Nota Timbang dan Invoice sekaligus. Kwitansi terbit saat pembayaran dicatat. Mengirim ulang tidak membuat dokumen ganda. Simpan &amp; Ajukan atau Draft belum membuat dokumen.` |
| `bso_confirm_body` | `strings_fase9b` | `Nota timbang dan invoice akan dibuat otomatis untuk <b>%1$s</b> senilai <b>%2$s</b>. Kwitansi terbit saat pembayaran dicatat.` |
| `dso_kw_none` | `strings_fase9b` | `Terbit otomatis saat pembayaran dicatat.` |
| `dinv_note` | `strings_fase9d` | `Kwitansi terbit otomatis untuk setiap pembayaran yang dicatat. Ubah, revisi, dan pembatalan invoice dilakukan lewat web.` |
| `kw_empty_body` | `strings_fase9d` | `Kwitansi terbit otomatis saat pembayaran dicatat.` |
| `dkw_open` | `strings_fase9d` | `<b>%1$s.</b> Invoice ini sudah dibayar %2$s, sisa %3$s. Pembayaran berikutnya terbit sebagai kwitansi baru.` |
| `dkw_paid` | `strings_fase9d` | `Terbayar (Invoice)` |
| `dkw_rest` | `strings_fase9d` | `Sisa Tagihan Invoice` |
| `cpay_received_by` | `strings_fase9e` | `Diterima oleh <b>%1$s</b>. Kwitansi untuk pembayaran ini terbit otomatis setelah disimpan.` |
| `dpay_saved` | `strings_fase9e` | `Pembayaran tersimpan. Kwitansi %1$s terbit dengan status <b>%2$s</b>. Status invoice: <b>%3$s</b>.` |

Tag `<b>` di berkas XML tetap ditulis `&lt;b&gt;` seperti sekarang.

### Kode

- `net/ApiSalesDocsRepository.kt:268`, `kwDetail`: baris "Jenis" menampilkan kata mentah `payment`. Petakan `payment` → `Dari pembayaran`.
- `sales/InvoiceScreens.kt:543`: hapus chip saringan **Belum Lunas**. Jangan hapus `KwStatus.BelumLunas`, karena kwitansi lama yang belum dirapikan masih bisa berstatus itu dan lencananya tetap harus tampil.
- `receipt` pada sales order dan invoice kini `null` sampai ada pembayaran. Pastikan tampil sebagai "belum ada", bukan galat.

**Uji:** `ApiSalesDocsMapperTest` ditambah kasus `kind = payment`. Kasus `auto_from_sales_order` yang ada tetap lulus.

## 5. Satuan jasa dan pupuk dari server

**Aturan baru:** satuan jasa adalah teks bebas dari Master Data (mis. `plastik PE`), tidak lagi pasti `ekor` atau `karung`. Order lama tetap memakai satuan saat dibuat, jadi satu daftar bisa memuat beberapa satuan.

Contoh `GET /v1/services`:

```json
"fertilizer_this_month": { "amount": 1500000, "order_count": 2, "qty": "100", "unit": "karung/plastik PE",
  "quantities": [ { "qty": "60", "unit": "karung" }, { "qty": "40", "unit": "plastik PE" } ] }
```

### Data (`sales/NotaJasaData.kt`, `JasaMapper` di `net/ApiSalesDocsRepository.kt`)

- `JasaRow`: tambah `unit` dan `serviceName` (dari `service_name`). `qty` jangan dijadikan `Int`, karena `"2.5"` kini tampil sebagai 2.
- `JasaRow.subtotal`: pakai `subtotal_amount` dari server, bukan `qty * price`.
- `JasaMonth` dan ringkasan `filtered`: tambah daftar `quantities`.
- **Cadangan untuk API lama:** bila `quantities` tidak ada, pakai `qty` + `unit`. Bila `unit` juga tidak ada, tampilkan angkanya saja.
- Sesuaikan juga `FakeRepository`-nya.

### Tampilan

| Tempat | Perubahan |
|---|---|
| `sales/BuatSalesOrderScreen.kt:592` | Satu string `Jumlah %1$s` dengan `sv.unit`, atau `Jumlah` bila jasa belum dipilih. Hapus `bso_sv_qty_head` dan `bso_sv_qty_sack`. |
| `bso_src_service_sub` (`strings_fase9b`) | `Per ekor atau per karung` → `Dihitung per satuan` |
| `sales/BuatSalesOrderScreen.kt:573` | Bila `o.services` kosong, tampilkan `Belum ada jasa. Nama, satuan, dan harganya diatur di web: Pengaturan → Master Data → Jasa Aqiqah &amp; Pupuk.` |
| `jp9_month_line_head`, `jp9_month_line_sack` | Satu string `%1$d order · %2$s`, mis. `2 order · 60 karung · 40 plastik PE` |
| `jp9_sum_count_head`, `jp9_sum_count_sack` | Satu label `Jumlah order`; nilainya memakai string di atas |
| `jp9_unit_head`, `jp9_unit_sack` | Hapus, pakai `r.unit` |
| `jp9_item_aqiqah`, `jp9_item_pupuk` di kartu | Pakai `serviceName` |
| `jp9_empty_aqiqah` | `Order jasa potong aqiqah dibuat lewat Sales Order.` |
| `jp9_empty_pupuk` | `Order pupuk dibuat lewat Sales Order.` |

Teks baru ditandai `TODO(design)`.

**Uji:** dua satuan dalam satu bulan tampil terpisah, `2.5` tampil `2,5`, satuan `plastik PE` memberi label `Jumlah plastik PE`, katalog kosong menampilkan keterangan.

## 6. Peringatan biaya terlalu kecil

Server mengirim peringatan bila biaya 1–999 rupiah, tetapi aplikasi mengabaikannya. Biasanya pengguna kurang mengetik tiga angka nol.

1. Sebelum membuka dialog Submit di Buat Sales Order, panggil `POST /v1/sales-orders/preview`. Isinya `SoMapper.body(draft, mode = null, …)`, tanpa `Idempotency-Key`.
2. Tampilkan setiap `warnings[].message` **apa adanya** di dialog, mis. `Ongkir di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol.`
3. Peringatan tidak memblokir Submit. Bila `preview` gagal karena jaringan, dialog tetap terbuka tanpa peringatan.

`ApiResult.warnings` sudah diurai. Pakai `postResult`, bukan `post`.

## 7. Saran Penyebab Kematian

Di `feature/livestock/kematian/CatatKematianScreen.kt:146`, tambahkan saran dari `GET /v1/lookups/mortality-causes` (izin `mortality.view`). Ikuti pola `DiseasePicker` di Catat Kesehatan: pilih dari daftar **atau** ketik bebas.

- Yang dikirim tetap teks `cause`, bukan ID.
- Bila daftarnya kosong atau gagal dimuat, kolomnya tetap bisa diketik.

## 8. Istilah status sama dengan web

| String | Sekarang | Menjadi |
|---|---|---|
| `bya_st_posted`, `rev_chip_posted`, `rev_st_posted` | Posted / Terposting | `Tercatat` |
| `bya_st_void`, `rev_chip_void`, `sj_void` | Void | `Dibatalkan` |
| `bya_total_label` | Total Biaya (posted, sesuai saringan) | `Total Biaya (tercatat, sesuai saringan)` |
| `bya_total_sub` | … baris termasuk void … | `%1$d baris termasuk yang dibatalkan · %2$s` |
| `bya_void_line` | Void: %1$s | `Dibatalkan: %1$s` |
| `bya_d_void` | Void: %1$s. Biaya ini … | `Dibatalkan: %1$s. Biaya ini tidak lagi dihitung dalam laporan.` |
| `bya_d_web` | Void biaya dilakukan di web. | `Pembatalan biaya dilakukan di web.` |
| `rev_total_desc` | Total pendapatan terposting | `Total pendapatan tercatat` |
| `rev_posted_count` | %1$d transaksi terposting | `%1$d transaksi tercatat` |
| `prf_empty_body` | … yang sudah terposting … | ganti `terposting` → `tercatat` |
| `dnt_web_note` | Void nota timbang dilakukan … | `Pembatalan nota timbang dilakukan lewat web. Nota yang dipakai invoice aktif tidak dapat dibatalkan.` |
| `dpay_web_note` | Void pembayaran … | `Pembatalan pembayaran dilakukan lewat web.` |
| `dsj_void` | Surat jalan dibatalkan (void). | `<b>Surat jalan dibatalkan.</b> Alasan: %1$s.` |
| `dsj_web_note` | Void surat jalan … | `Pembatalan surat jalan dilakukan lewat web.` |

Di `net/ApiSalesRepository.kt:309`, surat jalan yang dibatalkan tampil sebagai `Void` dengan pil **hijau**. Ganti menjadi `Dibatalkan` dengan `PillTone.Netral`, seperti dokumen lain.

Hanya teks yang berubah. Nilai API tetap `posted` dan `void`.

## Tidak perlu diubah

- Nama biaya (Ongkir, Biaya chiller, Biaya driver, …): sudah sama dengan server.
- Alamat API produksi.
- Jenis Kegiatan Kesehatan dan Penyakit: sudah dari lookup.
- `exclude_sales_order_id` pada `preview`: hanya untuk mengubah draft, dan aplikasi tidak punya layar itu.

## Selesai bila

- `./gradlew ktlintCheck detekt lintDebug testDebugUnitTest` lulus.
- Uji di tugas 1–5 sudah ditambahkan, dan akun ABK tetap tidak menerima nilai rupiah di layar yang diubah.
- Laporan akhir memuat berkas yang diubah, daftar teks `TODO(design)`, dan hal yang belum bisa diuji karena menunggu deploy.
