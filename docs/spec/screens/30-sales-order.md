# 30 · AFMS-504 · 505 · 506 Sales Order

> **Halaman kanvas:** `sales-order` · **Artboard:** 20 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/09-penjualan-order.md`](../rinci/09-penjualan-order.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `BuatSalesOrderScreen` | 10 | — | — |
| `SalesOrderScreen` | 4 | finance, management | ya |
| `DetailSalesOrderScreen` | 6 | finance | — |

## 30.1 `Buat-Sales-Order` — AFMS-505 · Langkah 1 Order · kosong · seluruh alur bisa dicoba (Play)

**Android:** `BuatSalesOrderScreen` · `BuatSalesOrderViewModel` · `BuatSalesOrderUiState` · route `buat_sales_order?customerId=`  
**Parameter/varian yang didukung prototipe:** `langkah` ∈ {satu, dua, tiga, empat}; `keadaan` ∈ {awal, terisi, salah}; `lapisan` ∈ {none, sumber, ternak, produk, jasa, submit}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Buat-Sales-Order` | 505 · Langkah 1 Order · kosong · seluruh alur bisa dicoba (Play) | — | nomor: 1; namaLangkah: Order; customer: Pilih customer; perDasar: / kg; nItem: 0; nBobot: 0,0 |
| `Buat-Sales-Order-Item` | 505 · Langkah 2 Item · 3 ternak, satu bobot transaksi berbeda | langkah=dua, keadaan=terisi | nomor: 2; namaLangkah: Item; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Biaya` | 505 · Langkah 3 Biaya | langkah=tiga, keadaan=terisi | nomor: 3; namaLangkah: Biaya; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Ringkasan` | 505 · Langkah 4 Ringkasan | langkah=empat, keadaan=terisi | nomor: 4; namaLangkah: Ringkasan; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Sumber` | 505 · Sheet Tambah Item dari… | langkah=dua, keadaan=terisi, lapisan=sumber | nomor: 2; namaLangkah: Item; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Ternak` | 505 · Sheet Pilih Hewan Hidup | langkah=dua, keadaan=awal, lapisan=ternak | nomor: 2; namaLangkah: Item; labelTambahTernak: Tambahkan 2 ternak |
| `Buat-Sales-Order-Produk` | 505 · Sheet Produk Cold Storage | langkah=dua, keadaan=terisi, lapisan=produk | nomor: 2; namaLangkah: Item; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Jasa` | 505 · Sheet Jasa Aqiqah & Pupuk | langkah=dua, keadaan=terisi, lapisan=jasa | nomor: 2; namaLangkah: Item; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Submit` | 505 · Konfirmasi Submit | langkah=empat, keadaan=terisi, lapisan=submit | nomor: 4; namaLangkah: Ringkasan; customer: Aqiqah Berkah; nItem: 3; nBobot: 120,6; item: 3 item (DMB-0142, DMB-0155, DMB-0167) |
| `Buat-Sales-Order-Salah` | 505 · Lanjut tanpa item | langkah=dua, keadaan=salah | nomor: 2; namaLangkah: Item |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Buat Sales Order**
  Langkah {{nomor}} dari 4 · {{namaLangkah}}
  - _Ulang:_ `{{ ruas }} as r`
  Nama customer
  - [Tombol] {{customer}} _(aksi: pilihCustomer)_
  - ⚠ _Pesan:_ Customer wajib dipilih.
  Tanggal
  - [Tombol] 13 Nov 2026
  PO customer
  (ops.)
  - [Input] input type=`text` id=`so-po`
  Dasar harga
  - _Ulang:_ `{{ dasarPilihan }} as o`
  - [Tombol] {{ o.nama }} _(radio, aksi: o.ganti)_
  Harga {{perDasar}}
  (opsional)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`so-harga`
  Kosong = harga per jenis hewan atau harga bawaan produk. Kepala, kaki, jasa aqiqah, dan pupuk selalu dihitung per satuan.
  Catatan
  (opsional)
  - [Input] input type=`text` id=`so-catatan`
- _Area:_ Ringkasan item
  Item
  {{nItem}}
  Jumlah ekor / qty
  {{nQty}}
  Total bobot
  {{nBobot}} kg
  - ⚠ _Pesan:_ Tambahkan minimal satu item.
  Belum ada item. Pilih ternak, daging, karkas, produk cold storage, atau tambahkan baris jasa.
  - _Ulang:_ `{{ item }} as i`
  {{ i.judul }}
  {{ i.subtotal }}
  - [Tombol] Hapus item _(aksi: i.hapus)_
  {{ i.ket }}
  {{ i.labelA }}
  - [Input] input type=`text` inputmode=`decimal` aria-label=`{{ i.labelA }}`
  {{ i.labelH }}
  - [Input] input type=`text` inputmode=`numeric` placeholder=`{{ i.bawaan }}` aria-label=`{{ i.labelH }}`
  {{ i.catatan }}
  - [Tombol] Tambah Item _(aksi: bukaSumber)_
  Bobot terakhir berasal dari riwayat timbang dan tidak bisa diubah. Bila bobot transaksi berbeda, saat Submit dicatat sebagai Timbang Jual tanpa menimpa riwayat lama. Harga kosong = harga bawaan.
  Semua biaya di sini opsional. Ditagihkan di invoice sebagai baris terpisah, tidak digabung ke harga produk.
  - _Ulang:_ `{{ biaya }} as b`
  {{ b.label }}
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` aria-label=`{{ b.label }}`
  - [Input] input type=`text` placeholder=`{{ b.contohKet }}` aria-label=`{{ b.labelKet }}`
  Lampiran rincian biaya mobil chiller (rute, jarak, jam lembur) diisi lewat web.
  - _Ulang:_ `{{ ringkas }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Item**
  - _Ulang:_ `{{ item }} as i`
  {{ i.judul }}
  {{ i.hitung }}
  {{ i.subtotal }}
  - _Ulang:_ `{{ rekap }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Submit membuat Nota Timbang, Invoice, dan Kwitansi sekaligus. Mengirim ulang tidak membuat dokumen ganda. Simpan & Ajukan atau Draft belum membuat dokumen.
  {{ketTotal}}
  {{grandTotal}}
  - [Tombol] Kembali _(aksi: mundur)_
  - [Tombol] Lanjut _(aksi: maju)_
  - [Tombol] Submit Sales Order _(aksi: bukaSubmit)_
  - [Tombol] Kembali _(aksi: mundur)_
  - [Tombol] Simpan & Ajukan
  - [Tombol] Simpan sebagai Draft
- _Sheet/Dialog:_ **dialog**
- **Tambah Item dari**
  - [Tombol] Tutup _(aksi: tutup)_
  - _Ulang:_ `{{ sumber }} as s`
  - [Tombol] {{ s.nama }} {{ s.ket }} _(aksi: s.buka)_
- _Sheet/Dialog:_ **dialog**
- **Pilih Hewan Hidup**
  Ternak yang sudah di sales order lain tidak tampil
  - [Tombol] Tutup _(aksi: tutup)_
  - [Input] input type=`text` placeholder=`Cari eartag…` aria-label=`Cari eartag`
  - _Ulang:_ `{{ kandangChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ calon }} as t`
  - [Tombol] {{ t.eartag }} {{ t.ket }} {{ t.bobot }} {{ t.harga }} _(aksi: t.ganti)_
  - [Tombol] {{labelTambahTernak}} _(aksi: tambahTernak)_
- _Sheet/Dialog:_ **dialog**
- **Produk Cold Storage**
  Urutan FEFO: kedaluwarsa terdekat di atas
  - [Tombol] Tutup _(aksi: tutup)_
  Kepala Domba · stok 6 pcs
  Kaki Domba · stok 6 set
  - _Ulang:_ `{{ stokProduk }} as p`
  {{ p.nama }}
  {{ p.stok }}
  {{ p.ket }}
  - [Tombol] {{ p.label }} _(aksi: p.tambah)_
  Stok berkurang saat pengiriman berangkat dan tidak bisa minus. Jumlah dan berat yang diambil diatur di kartu item.
- _Sheet/Dialog:_ **dialog**
- **Jasa Aqiqah & Pupuk**
  Dihitung per satuan, tidak mengurangi stok cold storage
  - [Tombol] Tutup _(aksi: tutup)_
  - _Ulang:_ `{{ jasaPilihan }} as j`
  - [Tombol] {{ j.nama }} {{ j.harga }} _(radio, aksi: j.ganti)_
  {{labelJumlahJasa}}
  - [Input] input type=`text` inputmode=`decimal` id=`jasa-jumlah`
  Harga / satuan
  - [Input] input type=`text` inputmode=`numeric` placeholder=`{{bawaanJasa}}` id=`jasa-harga`
  - [Tombol] Tambah Baris _(aksi: tambahJasa)_
- _Sheet/Dialog:_ **alertdialog**
- **Submit sales order?**
  Nota timbang, invoice, dan kwitansi akan dibuat otomatis untuk
  {{customer}}
  senilai
  {{grandTotal}}
  .
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Submit _(aksi: tutup)_

### Aturan & pesan (terdeteksi dari prototipe)

- Karkas segar atau tersimpan yang belum terjual

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const URUT = ['satu', 'dua', 'tiga', 'empat']
```
```js
const NAMA = ['Order', 'Item', 'Biaya', 'Ringkasan']
```
```js
const TERNAK = [
      ['DMB-0142', 'Jantan Muda', 'Garut', 'Kandang 2', 38.5, 50000],
      ['DMB-0144', 'Jantan Muda', 'Garut', 'Kandang 2', 36.2, 50000],
      ['DMB-0155', 'Jantan Muda', 'Garut', 'Kandang 2', 43.2, 50000],
      ['DMB-0156', 'Betina Muda', 'Ekor Gemuk', 'Kandang 2', 34.8, 45000],
      ['DMB-0167', 'Jantan Tanduk', 'Garut', 'Kandang 2', 39.1, 65000],
      ['DMB-0207', 'Jantan Muda', 'Ekor Gemuk', 'Kandang 3', 31.9, 50000],
      ['DMB-0211', 'Jantan Dugul', 'Garut', 'Kandang 3', 33.4, 50000]
    ]
```
```js
const BIAYA = [['ongkir', 'Ongkir', 'Metode kirim, mis. mobil chiller, pick-up'], ['chiller', 'Biaya chiller', ''], ['driver', 'Biaya driver', ''], ['lembur', 'Biaya driver di luar jam kerja', ''], ['lain', 'Biaya lainnya', 'Keterangan, mis. e-toll, parkir']]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Konfirmasi → `AlertDialog`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Buat-Sales-Order.dc.html`_

---

## 30.2 `Sales-Order` — AFMS-504 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play)

**Android:** `SalesOrderScreen` · `SalesOrderViewModel` · `SalesOrderUiState` · route `sales_order`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `status` ∈ {semua, draft, diajukan, diproses, dikirim, selesai, batal}; `peran` ∈ {finance, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Sales-Order-Layar` | 504 · Layar pertama · periode, cari, dan chip status bisa dicoba (Play) | periode=semua, status=semua, peran=finance, keadaan=normal | nOrder: 46; nBobot: 1.842,5; vTotal: Rp 318.966.500; hitung: Menampilkan 9 dari 46 sales order; nihilJudul: Tidak ada sales order yang cocok; nihilKet: Ubah kata pencarian, status, atau periode. |
| `Sales-Order` | 504 · Seluruh isi · semua periode | — | (sama dengan varian pertama) |
| `Sales-Order-Diproses` | 504 · Chip Diproses · CEO / Management (tanpa tombol buat) | periode=semua, status=diproses, peran=management, keadaan=n… | nOrder: 3; nBobot: 320,0; vTotal: Rp 20.000.000; daftar: 3 item (SO-2026-11-0009, SO-2026-11-0007, SO-2026-11-0006); hitung: 3 sales order sesuai saringan |
| `Sales-Order-Kosong` | 504 · Belum ada sales order | periode=semua, status=semua, peran=finance, keadaan=kosong | nOrder: 0; nBobot: 0,0; vTotal: Rp 0; hitung: Menampilkan 0 dari 0 sales order; nihilJudul: Belum ada sales order; nihilKet: Semua penjualan dimulai dari sales order: ternak hidup, dag… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Sales Order**
  - [Tombol] Saring customer dan jenis penjualan
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
- _Area:_ Ringkasan sesuai saringan
  Sales order
  {{nOrder}}
  Total bobot
  {{nBobot}} kg
  Total order
  {{vTotal}}
  - [Input] input type=`text` placeholder=`Cari nomor, customer, atau PO…` aria-label=`Cari nomor, customer, atau PO`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as o`
  - [Tombol] {{ o.kode }} {{ o.status }} {{ o.customer }} {{ o.tanggal }} · {{ o.jenis }} {{ o.isi }} {{ o.total }} Nota timbang, invoice, dan kwitansi sudah dibuat
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] Buat Sales Order

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada sales order yang cocok
- Ubah kata pencarian, status, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      draft: ['Draft', '#F3F4F6', '#374151'], diajukan: ['Diajukan', '#FFFBEB', '#B45309'], diproses: ['Diproses', '#F0F9FF', '#0369A1'],
      dikirim: ['Dikirim', '#F0F9FF', '#0369A1'], selesai: ['Selesai', '#ECFDF5', '#047857'], batal: ['Dibatalkan', '#F3F4F6', '#374151']
    }
```
```js
const DATA = kosong ? []
```
```js
const RINGKAS = { semua: [46, 1842.5, 318966500], bulan: [12, 824.6, 71666500] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Sales-Order.dc.html`_

---

## 30.3 `Detail-Sales-Order` — AFMS-506 · Layar pertama · sudah dikirim, invoice jatuh tempo (Play untuk gulir)

**Android:** `DetailSalesOrderScreen` · `DetailSalesOrderViewModel` · `DetailSalesOrderUiState` · route `detail_sales_order/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {draft, baru, dikirim, siap-selesai, batal}; `peran` ∈ {finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Sales-Order` | 506 · Layar pertama · sudah dikirim, invoice jatuh tempo (Play untuk gulir) | — | kode: SO-2026-10-0019; customer: Aqiqah Berkah; tanggal: 23 Okt 2026; jenis: Hewan Hidup; status: Dikirim; total: Rp 8.600.000 |
| `Detail-Sales-Order-Penuh` | 506 · Seluruh isi · alur dokumen lengkap | keadaan=dikirim, peran=finance | (sama dengan varian pertama) |
| `Detail-Sales-Order-Baru` | 506 · Baru di-submit · Buat Surat Jalan | keadaan=baru, peran=finance | kode: SO-2026-11-0012; tanggal: 13 Nov 2026; status: Diproses; total: Rp 6.766.500; ongkir: Rp 150.000; judulSubmit: Sales Order berhasil dibuat. |
| `Detail-Sales-Order-Draft` | 506 · Draft · Submit, Ubah, Ajukan | keadaan=draft, peran=finance | kode: SO-2026-11-0012; tanggal: 13 Nov 2026; status: Draft; total: Rp 6.766.500; ongkir: Rp 150.000; qty: 3 |
| `Detail-Sales-Order-Siap-Selesai` | 506 · Lunas dan terkirim · siap diselesaikan | keadaan=siap-selesai, peran=finance | kode: SO-2026-11-0002; customer: Catering Amanah; tanggal: 4 Nov 2026; total: Rp 12.500.000; ongkir: Rp 0; waktuSubmit: 4 Nov 2026 14.20 |
| `Detail-Sales-Order-Batal` | 506 · Dibatalkan | keadaan=batal, peran=finance | kode: SO-2026-11-0012; tanggal: 13 Nov 2026; status: Dibatalkan; total: Rp 6.766.500; ongkir: Rp 150.000; qty: 3 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Sales Order**
  {{kode}}
  - ⚠ _Pesan:_ {{judulSubmit}} Dokumen dibuat otomatis pada {{waktuSubmit}}.
  Sales order dibatalkan.
  Ternak atau stok di dalamnya dapat dipilih lagi untuk order lain.
  - [Tombol] {{customer}}
  {{status}}
  {{tanggal}} · {{jenis}}
  Total order
  {{total}}
  termasuk ongkir {{ongkir}}
- _Area:_ Ringkasan
  Jumlah ekor / qty
  {{qty}}
  Total bobot
  {{bobot}} kg
  bobot saat transaksi
  Dasar harga
  Per Kg
- **Alur Dokumen**
  - _Ulang:_ `{{ alur }} as a`
  {{ a.nomor }}
  {{ a.judul }}
  - [Tombol] {{ a.kode }} {{ a.ket }} {{ a.pil }}
  {{ a.kosong }}
  - [Tombol] Buat Surat Jalan
- **Item Pesanan**
  {{nItem}} baris
  - _Ulang:_ `{{ item }} as i`
  {{ i.judul }}
  {{ i.hitung }}
  {{ i.ubah }}
  {{ i.subtotal }}
  - _Ulang:_ `{{ rekap }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Informasi**
  - _Ulang:_ `{{ info }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Membatalkan sales order dan menghapus draft dilakukan lewat web.
  - [Tombol] Submit Sales Order
  - [Tombol] Ubah
  - [Tombol] Ajukan
  - [Tombol] Selesaikan Sales Order

### Aturan & pesan (terdeteksi dari prototipe)

- Sales order belum memiliki invoice terbit.
- Ajukan sales order lalu Submit. Nota timbang dibuat otomatis.
- Masih ada invoice yang belum lunas.
- Belum ada nota timbang.
- Dibuat otomatis saat Submit dan menjadi Lunas setelah invoice dibayar penuh.
- Belum ada surat jalan.
- Sales order sudah di-submit.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const TON = { hijau: ['#ECFDF5', '#047857'], biru: ['#F0F9FF', '#0369A1'], kuning: ['#FFFBEB', '#B45309'], merah: ['#FEF2F2', '#B91C1C'], netral: ['#F3F4F6', '#374151'] }
```
```js
const JUDUL = ['Nota Timbang', 'Invoice', 'Kwitansi', 'Surat Jalan', 'Pengiriman']
```
```js
const KOSONG = [k.kosong1 || 'Belum ada nota timbang.', 'Belum ada invoice.', 'Dibuat otomatis saat Submit dan menjadi Lunas setelah invoice dibayar penuh.', 'Belum ada surat jalan.', 'Status pengiriman diperbarui di menu Pengiriman, berdasarkan Surat Jalan.']
```

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Sales-Order.dc.html`_

---
