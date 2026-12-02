# 36 · AFMS-519 · 520 · 521 Pengiriman & Jasa

> **Halaman kanvas:** `pengiriman` · **Artboard:** 17 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/10-penjualan-tagihan-kirim.md`](../rinci/10-penjualan-tagihan-kirim.md) · [`rinci/09-penjualan-order.md`](../rinci/09-penjualan-order.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `PengirimanScreen` | 4 | cold-storage, management | ya |
| `DetailPengirimanScreen` | 9 | cold-storage, finance, management | — |
| `JasaPupukScreen` | 4 | finance, management | ya |

## 36.1 `Pengiriman` — AFMS-519 · Layar pertama · Tim Cold Storage · kotak status, cari, dan chip bisa dicoba (P…

**Android:** `PengirimanScreen` · `PengirimanViewModel` · `PengirimanUiState` · route `pengiriman`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {semua, bulan}; `status` ∈ {semua, belum, jalan, diterima, selesai}; `peran` ∈ {cold-storage, finance, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pengiriman-Layar` | 519 · Layar pertama · Tim Cold Storage · kotak status, cari, dan chip bisa dico… | periode=semua, status=semua, peran=cold-storage, keadaan=no… | hitung: Menampilkan 6 dari 27 surat jalan; nihilJudul: Tidak ada pengiriman yang cocok; nihilKet: Ubah kata pencarian, status, atau periode. |
| `Pengiriman` | 519 · Seluruh isi | — | (sama dengan varian pertama) |
| `Pengiriman-Management` | 519 · CEO / Management · tanpa tombol aksi | periode=semua, status=semua, peran=management, keadaan=norm… | slot4: laporan |
| `Pengiriman-Kosong` | 519 · Belum ada surat jalan | periode=semua, status=semua, peran=cold-storage, keadaan=ko… | hitung: Menampilkan 0 dari 27 surat jalan; nihilJudul: Belum ada surat jalan; nihilKet: Pengiriman muncul setelah surat jalan dibuat dari sales ord… |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Pengiriman**
  Berdasarkan surat jalan
  - [Tombol] Saring customer
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ kpi }} as k`
  - [Tombol] {{ k.label }} {{ k.nilai }} _(toggle/chip, aksi: k.ganti)_
  - [Input] input type=`text` placeholder=`Cari no. surat jalan, customer, driver…` aria-label=`Cari nomor surat jalan, customer, atau driver`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as n`
  - [Tombol] {{ n.kode }} {{ n.status }} {{ n.customer }} {{ n.tanggal }} · ke {{ n.tujuan }} {{ n.angkut }} {{ n.selisih }} {{ n.isi }}
  - [Tombol] {{ n.aksi }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada pengiriman yang cocok
- Ubah kata pencarian, status, atau periode.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      belum: ['Belum Berangkat', '#FFFBEB', '#B45309', 'Berangkat', true],
      jalan: ['Dalam Perjalanan', '#F0F9FF', '#0369A1', 'Konfirmasi Diterima', true],
      diterima: ['Diterima Customer', '#ECFDF5', '#047857', 'Selesai', false],
      selesai: ['Selesai', '#F3F4F6', '#374151', '', false]
    }
```
```js
const DATA = kosong ? []
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Pengiriman.dc.html`_

---

## 36.2 `Detail-Pengiriman` — AFMS-520 · Dalam perjalanan · tombol membuka sheet (Play)

**Android:** `DetailPengirimanScreen` · `DetailPengirimanViewModel` · `DetailPengirimanUiState` · route `detail_pengiriman/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {belum, jalan, diterima, selisih, selesai}; `lapisan` ∈ {none, berangkat, terima, terima-selisih, terima-salah}; `peran` ∈ {cold-storage, finance, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Pengiriman` | 520 · Dalam perjalanan · tombol membuka sheet (Play) | — | kode: SJ-2026-11-0005; customer: Yayasan Dompet Peduli; tanggal: 9 Nov 2026 · Hewan Hidup; tujuan: Jl. Contoh No. 12, Semarang; angkut: Budi Santoso · Truk Canter AD 1234 XY; status: Dalam Perjalanan |
| `Detail-Pengiriman-Penuh` | 520 · Seluruh isi · dalam perjalanan | keadaan=jalan, peran=cold-storage | (sama dengan varian pertama) |
| `Detail-Pengiriman-Belum` | 520 · Belum berangkat | keadaan=belum, peran=cold-storage | kode: SJ-2026-11-0006; customer: RM Sate Barokah; tanggal: 13 Nov 2026 · Daging / Produk; tujuan: Jl. Contoh No. 11, Boyolali; angkut: Rahmat · Mobil Chiller AD 9012 CD; status: Belum Berangkat |
| `Detail-Pengiriman-Berangkat` | 520 · Konfirmasi Berangkat | keadaan=belum, lapisan=berangkat, peran=cold-storage | kode: SJ-2026-11-0006; customer: RM Sate Barokah; tanggal: 13 Nov 2026 · Daging / Produk; tujuan: Jl. Contoh No. 11, Boyolali; angkut: Rahmat · Mobil Chiller AD 9012 CD; status: Belum Berangkat |
| `Detail-Pengiriman-Terima` | 520 · Sheet Konfirmasi Diterima · per item, sesuai | keadaan=jalan, lapisan=terima, peran=cold-storage | penerima: Pak Hasan |
| `Detail-Pengiriman-Terima-Selisih` | 520 · Sheet Konfirmasi Diterima · satu ekor tidak diterima | keadaan=jalan, lapisan=terima-selisih, peran=cold-storage | penerima: Pak Hasan; ringkas: Selisih −1 qty · −39 kg. Dicatat otomatis untuk ditindaklan… |
| `Detail-Pengiriman-Terima-Salah` | 520 · Sheet Konfirmasi Diterima · nama penerima kosong | keadaan=jalan, lapisan=terima-salah, peran=cold-storage | (sama dengan varian pertama) |
| `Detail-Pengiriman-Selisih` | 520 · Diterima dengan selisih bobot | keadaan=selisih, peran=finance | kode: SJ-2026-11-0004; customer: CV Daging Segar Jogja; tanggal: 8 Nov 2026 · Daging / Produk; tujuan: Jl. Contoh No. 14, Yogyakarta; angkut: Rahmat · Mobil Chiller AD 9012 CD; status: Diterima Customer |
| `Detail-Pengiriman-Selesai` | 520 · Selesai · CEO / Management | keadaan=selesai, peran=management | kode: SJ-2026-10-0015; customer: Aqiqah Berkah; tanggal: 24 Okt 2026 · Hewan Hidup; tujuan: Jl. Contoh No. 10, Solo; status: Selesai; nBaris: 4 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Pengiriman**
  {{kode}}
  - _Ulang:_ `{{ tahap }} as t`
  {{ t.no }}
  {{ t.nama }}
  {{customer}}
  {{status}}
  {{tanggal}}
  Tujuan: {{tujuan}}
  {{angkut}}
- **Dikirim vs Diterima**
  Dikirim
  Diterima
  Selisih
  - _Ulang:_ `{{ banding }} as b`
  {{ b.label }}
  {{ b.kirim }}
  {{ b.terima }}
  {{ b.selisih }}
  Selisih tercatat untuk ditindaklanjuti:
  SELISIH-2026-11-0003
  (−0,3 kg).
- **Item Pengiriman**
  {{nBaris}} baris
  - _Ulang:_ `{{ item }} as i`
  {{ i.no }}
  {{ i.judul }}
  {{ i.ket }}
  {{ i.bobot }}
  {{ i.terima }}
- **Informasi**
  - _Ulang:_ `{{ info }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Membatalkan pengiriman dilakukan lewat web.
  - [Tombol] {{aksi}} _(aksi: aksiUtama)_
  - [Tombol] Lihat PDF
- _Sheet/Dialog:_ **alertdialog**
- **Tandai berangkat?**
  Surat jalan
  {{kode}}
  ditandai berangkat. Stok cold storage keluar saat ini.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Berangkat _(aksi: tutup)_
- _Sheet/Dialog:_ **dialog**
- **Konfirmasi Diterima Customer**
  Dikirim {{dikirimKet}}
  - [Tombol] Tutup _(aksi: tutup)_
  Nama penerima (customer)
  - [Input] input type=`text` id=`t-penerima`
  - ⚠ _Pesan:_ Nama penerima wajib diisi.
  Waktu diterima
  - [Tombol] Sekarang · 13 Nov 2026 14.05
  - _Ulang:_ `{{ caraPilihan }} as o`
  - [Tombol] {{ o.nama }} _(radio, aksi: o.ganti)_
  Item · dikirim
  Qty
  Bobot (kg)
  - _Ulang:_ `{{ terimaItem }} as r`
  {{ r.nama }}
  {{ r.dikirim }}
  - [Input] input type=`text` inputmode=`decimal` aria-label=`{{ r.labelQty }}`
  - [Input] input type=`text` inputmode=`decimal` aria-label=`{{ r.labelBobot }}`
  Total qty diterima
  - [Input] input type=`text` inputmode=`decimal` id=`t-qty`
  Total bobot (kg)
  - [Input] input type=`text` inputmode=`decimal` id=`t-bobot`
  Catatan penerimaan
  (opsional)
  - [Input] input type=`text` placeholder=`mis. 1 ekor mati di perjalanan` id=`t-catatan`
  {{ringkas}}
  - [Tombol] Simpan Penerimaan _(aksi: simpanTerima)_

### Aturan & pesan (terdeteksi dari prototipe)

- kg. Dicatat otomatis untuk ditindaklanjuti.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = [['Belum Berangkat', '#FFFBEB', '#B45309'], ['Dalam Perjalanan', '#F0F9FF', '#0369A1'], ['Diterima Customer', '#ECFDF5', '#047857'], ['Selesai', '#F3F4F6', '#374151']]
```
```js
const AKSI = [['Berangkat', '#B84A62'], ['Konfirmasi Diterima', '#047857'], ['Selesai', '#047857'], ['', '#B84A62']]
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Konfirmasi → `AlertDialog`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Pengiriman.dc.html`_

---

## 36.3 `Jasa-Pupuk` — AFMS-521 · Layar pertama · tab dan cari bisa dicoba (Play)

**Android:** `JasaPupukScreen` · `JasaPupukViewModel` · `JasaPupukUiState` · route `jasa_pupuk`  
**Parameter/varian yang didukung prototipe:** `jenis` ∈ {aqiqah, pupuk}; `peran` ∈ {finance, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Jasa-Pupuk-Layar` | 521 · Layar pertama · tab dan cari bisa dicoba (Play) | jenis=aqiqah, peran=finance, keadaan=normal | vAqiqah: Rp 1.050.000; ketAqiqah: 2 order · 7 ekor; vPupuk: Rp 1.500.000; ketPupuk: 1 order · 100 karung; nOrder: 18 · 63; satuanTotal: ekor |
| `Jasa-Pupuk` | 521 · Seluruh isi · tab Jasa Aqiqah | — | (sama dengan varian pertama) |
| `Jasa-Pupuk-Pupuk` | 521 · Tab Pupuk | jenis=pupuk, peran=finance, keadaan=normal | nOrder: 9 · 420; satuanTotal: karung; vTotal: Rp 6.300.000; daftar: 3 item (SO-2026-11-0013, SO-2026-11-0003, SO-2026-10-0022); hitung: Menampilkan 3 dari 9 order; labelFab: Order Pupuk |
| `Jasa-Pupuk-Kosong` | 521 · Belum ada order · CEO / Management | jenis=aqiqah, peran=management, keadaan=kosong | vAqiqah: Rp 0; ketAqiqah: 0 order · 0 ekor; vPupuk: Rp 0; ketPupuk: 0 order · 0 karung; nOrder: 0 · 0; vTotal: Rp 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Jasa Aqiqah & Pupuk**
  Order baru dibuat lewat Sales Order
  - _Ulang:_ `{{ tabList }} as t`
  - [Tombol] {{ t.nama }} _(tab, aksi: t.ganti)_
  Aqiqah bulan ini
  {{vAqiqah}}
  {{ketAqiqah}}
  Pupuk bulan ini
  {{vPupuk}}
  {{ketPupuk}}
- _Area:_ Ringkasan sesuai saringan
  Jumlah order · {{satuanTotal}}
  {{nOrder}}
  Total sesuai saringan
  {{vTotal}}
  - [Input] input type=`text` placeholder=`Cari no. SO atau customer…` aria-label=`Cari nomor SO atau customer`
  - _Ulang:_ `{{ daftar }} as o`
  - [Tombol] {{ o.kode }} {{ o.status }} {{ o.customer }} {{ o.tanggal }} · {{ o.item }} {{ o.hitung }} {{ o.subtotal }} {{ o.invoice }} {{ o.pil }}
  {{hitung}}
  Catatan dari sebelum digabung ke Sales Order tetap tersimpan dan bisa dilihat serta dicetak lewat web.
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] {{labelFab}}

### Aturan & pesan (terdeteksi dari prototipe)

- Belum di-submit, belum ada invoice
- Tidak ada order yang cocok

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = {
      aqiqah: [
        ['SO-2026-11-0011', '13 Nov 2026', 'Bapak Hendra', 2, 150000, 'diajukan', '', ''],
        ['SO-2026-11-0010', '12 Nov 2026', 'Aqiqah Berkah', 4, 150000, 'diproses', 'INV-2026-11-0010', 'Lunas'],
        ['SO-2026-11-0008', '10 Nov 2026', 'Catering Amanah', 3, 150000, 'selesai', 'INV-2026-11-0008', 'Lunas'],
        ['SO-2026-10-0024', '30 Okt 2026', 'Yayasan Dompet Peduli', 10, 150000, 'selesai', 'INV-2026-10-0024', 'Lunas']
      ],
      pupuk: [
        ['SO-2026-11-0013', '13 Nov 2026', 'Warung Bu Tini', 20, 15000, 'draft', '', ''],
        ['SO-2026-11-0003', '3 Nov 2026', 'Toko Pupuk Subur', 100, 15000, 'selesai', 'INV-2026-11-0003', 'Lunas'],
        ['SO-2026-10-0022', '29 Okt 2026', 'Toko Pupuk Subur', 80, 15000, 'selesai', 'INV-2026-10-0022', 'Lunas']
      ]
    }
```
```js
const RINGKAS = { aqiqah: [18, 63, 9450000], pupuk: [9, 420, 6300000] }
```

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Jasa-Pupuk.dc.html`_

---
