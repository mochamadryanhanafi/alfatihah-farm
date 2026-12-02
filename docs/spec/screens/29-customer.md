# 29 · AFMS-501 · 502 · 503 Customer

> **Halaman kanvas:** `customer` · **Artboard:** 13 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/09-penjualan-order.md`](../rinci/09-penjualan-order.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `CustomerScreen` | 4 | farm-manager, finance | ya |
| `DetailCustomerScreen` | 5 | farm-manager, finance | — |
| `FormCustomerScreen` | 4 | — | — |

## 29.1 `Customer` — AFMS-501 · Layar pertama · cari, chip jenis, dan urutan bisa dicoba (Play)

**Android:** `CustomerScreen` · `CustomerViewModel` · `CustomerUiState` · route `customer`  
**Parameter/varian yang didukung prototipe:** `jenis` ∈ {semua, retail, reseller, instansi, partner, corporate, lainnya}; `urut` ∈ {nama, piutang}; `peran` ∈ {finance, farm-manager, management, super-admin}; `keadaan` ∈ {normal, kosong}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Customer-Layar` | 501 · Layar pertama · cari, chip jenis, dan urutan bisa dicoba (Play) | jenis=semua, urut=nama, peran=finance, keadaan=normal | nCustomer: 8; hitung: 8 customer; nihilJudul: Tidak ada customer yang cocok; nihilKet: Ubah kata pencarian atau jenis customer. |
| `Customer` | 501 · Seluruh isi | — | (sama dengan varian pertama) |
| `Customer-Manajer` | 501 · Farm Manager · urut piutang terbesar · tanpa tombol tambah | jenis=semua, urut=piutang, peran=farm-manager, keadaan=norm… | daftar: 8 item (RM Sate Barokah, Yayasan Dompet Peduli, Aqiqah Berk… |
| `Customer-Kosong` | 501 · Belum ada customer | jenis=semua, urut=nama, peran=finance, keadaan=kosong | nCustomer: 0; hitung: 0 customer; nihilJudul: Belum ada customer; nihilKet: Tambahkan customer sebelum membuat sales order. |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Customer**
  - [Input] input type=`text` placeholder=`Cari nama atau telepon…` aria-label=`Cari nama atau telepon`
  - _Ulang:_ `{{ jenisChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Jumlah customer
  {{nCustomer}}
  - [Tombol] Total piutang berjalan Rp 21.500.000
  Urutkan
  - _Ulang:_ `{{ urutPilihan }} as o`
  - [Tombol] {{ o.nama }} _(radio, aksi: o.ganti)_
  - _Ulang:_ `{{ daftar }} as c`
  - [Tombol] {{ c.nama }} Nonaktif {{ c.ket }} {{ c.piutang }}
  - [Tombol] {{ c.labelTelepon }}
  - [Tombol] {{ c.labelWa }}
  {{hitung}}
  {{nihilJudul}}
  {{nihilKet}}
  - [Tombol] Tambah Customer

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada customer yang cocok
- Tambahkan customer sebelum membuat sales order.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NAMA = { retail: 'Retail', reseller: 'Reseller', instansi: 'Instansi', partner: 'Partner', corporate: 'Corporate', lainnya: 'Lainnya' }
```
```js
const DATA = kosong ? []
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Customer.dc.html`_

---

## 29.2 `Detail-Customer` — AFMS-502 · Layar pertama · tab riwayat bisa dicoba (Play)

**Android:** `DetailCustomerScreen` · `DetailCustomerViewModel` · `DetailCustomerUiState` · route `detail_customer/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, baru}; `tab` ∈ {invoice, order, bayar, kirim}; `peran` ∈ {finance, farm-manager, management, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Customer` | 502 · Layar pertama · tab riwayat bisa dicoba (Play) | — | nama: Aqiqah Berkah; ket: Corporate · PT Aqiqah Berkah Nusantara; vBeli: Rp 25.250.000; nInvoice: 3; vBayar: Rp 19.650.000; vPiutang: Rp 5.600.000 |
| `Detail-Customer-Penuh` | 502 · Seluruh isi · tab Riwayat Invoice | keadaan=normal, tab=invoice, peran=finance | (sama dengan varian pertama) |
| `Detail-Customer-Order` | 502 · Tab Sales Order | keadaan=normal, tab=order, peran=finance | riwayat: 4 item (SO-2026-11-0012, SO-2026-10-0019, SO-2026-09-0011) |
| `Detail-Customer-Baru` | 502 · Baru ditambahkan · belum ada transaksi | keadaan=baru, tab=invoice, peran=finance | nama: Pondok Aqiqah Sakinah; ket: Reseller · 0821-3333-0009; vBeli: Rp 0; nInvoice: 0; vBayar: Rp 0; vPiutang: Rp 0 |
| `Detail-Customer-Manajer` | 502 · Farm Manager · hanya melihat | keadaan=normal, tab=invoice, peran=farm-manager | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Customer**
  - ⚠ _Pesan:_ Customer {{nama}} berhasil ditambahkan.
  {{nama}}
  Aktif
  {{ket}}
  - [Tombol] Telepon
  - [Tombol] WhatsApp
  - [Tombol] Email
- _Area:_ Ringkasan
  Total pembelian
  {{vBeli}}
  {{nInvoice}} invoice terbit
  Total dibayar
  {{vBayar}}
  Piutang berjalan
  {{vPiutang}}
  {{ketTelat}}
  - _Ulang:_ `{{ tabList }} as t`
  - [Tombol] {{ t.nama }} _(tab, aksi: t.ganti)_
  - _Ulang:_ `{{ riwayat }} as r`
  - [Tombol] {{ r.kode }} {{ r.ket }} {{ r.nilai }} {{ r.pil }}
  Belum ada data.
- **Profil**
  - _Ulang:_ `{{ profil }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Menghapus customer dilakukan lewat web. Customer yang sudah punya transaksi hanya dinonaktifkan.
  - [Tombol] Ubah
  - [Tombol] Buat Sales Order

### Aturan & pesan (terdeteksi dari prototipe)

- 24 Okt 2026 · Solo · 4 ekor · selisih 0,0 kg
- 15 Sep 2026 · Solo · 3 ekor · selisih −0,4 kg
- 10 Agt 2026 · Solo · 4 ekor · selisih 0,0 kg
- Tidak ada yang jatuh tempo

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const TON = { hijau: ['#ECFDF5', '#047857'], biru: ['#F0F9FF', '#0369A1'], merah: ['#FEF2F2', '#B91C1C'], netral: ['#F3F4F6', '#374151'] }
```
```js
const RIWAYAT = baru ? { invoice: [], order: [], bayar: [], kirim: [] }
```

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Customer.dc.html`_

---

## 29.3 `Form-Customer` — AFMS-503 · Tambah Customer · kosong (Play)

**Android:** `FormCustomerScreen` · `FormCustomerViewModel` · `FormCustomerUiState` · route `form_customer?customerId=`  
**Parameter/varian yang didukung prototipe:** `mode` ∈ {baru, ubah}; `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Form-Customer` | 503 · Tambah Customer · kosong (Play) | — | judul: Tambah Customer; labelSimpan: Simpan Customer |
| `Form-Customer-Terisi` | 503 · Seluruh isi · terisi | mode=baru, keadaan=terisi | nama: Pondok Aqiqah Sakinah; hp: 0821-3333-0009; wa: 0821-3333-0009; alamat: Jl. Contoh No. 21, Klaten |
| `Form-Customer-Salah` | 503 · Nama kosong dan email salah | mode=baru, keadaan=salah | email: sakinah@ |
| `Form-Customer-Ubah` | 503 · Ubah Customer | mode=ubah, keadaan=awal | judul: Ubah Customer; labelSimpan: Simpan Perubahan; nama: Aqiqah Berkah; perusahaan: PT Aqiqah Berkah Nusantara; hp: 0821-3333-0001; wa: 0821-3333-0001 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  Nama customer
  - [Input] input type=`text` id=`c-nama`
  - ⚠ _Pesan:_ Nama customer wajib diisi.
  Jenis customer
  - _Ulang:_ `{{ jenisPilihan }} as j`
  - [Tombol] {{ j.nama }} _(radio, aksi: j.ganti)_
  Perusahaan / instansi
  (opsional)
  - [Input] input type=`text` id=`c-perusahaan`
  Nomor HP
  - [Input] input type=`text` inputmode=`tel` id=`c-hp`
  WhatsApp
  - [Input] input type=`text` inputmode=`tel` id=`c-wa`
  Email
  (opsional)
  - [Input] input type=`text` inputmode=`email` id=`c-email`
  - ⚠ _Pesan:_ Format email tidak valid.
  NPWP
  (opsional)
  - [Input] input type=`text` id=`c-npwp`
  Status
  - [Tombol] Aktif _(radio, aksi: pAktif)_
  - [Tombol] Nonaktif _(radio, aksi: pNon)_
  Alamat
  (opsional)
  - [Input] input type=`text` id=`c-alamat`
  Catatan
  (opsional)
  - [Input] input type=`text` id=`c-catatan`
  - [Tombol] {{labelSimpan}}

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Form-Customer.dc.html`_

---
