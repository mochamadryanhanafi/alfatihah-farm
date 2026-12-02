# 20 · AFMS-114 · 116 · 117 · 118 · 119 Ternak Keluar & Kematian

> **Halaman kanvas:** `ternak-keluar` · **Artboard:** 16 · **Komponen layar unik:** 5  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/04-ternak-kesehatan-keluar.md`](../rinci/04-ternak-kesehatan-keluar.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KematianScreen` | 2 | abk | ya |
| `CatatKematianScreen` | 5 | abk, farm-manager | — |
| `DetailKematianScreen` | 3 | abk, farm-manager | — |
| `TernakKeluarScreen` | 3 | — | ya |
| `RincianKeluarScreen` | 3 | — | — |

## 20.1 `Kematian` — AFMS-117 · Farm Manager · chip bisa dicoba (Play)

**Android:** `KematianScreen` · `KematianViewModel` · `KematianUiState` · route `kematian`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, super-admin}; `periode` ∈ {minggu, bulan, tahun}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Kematian` | 117 · Farm Manager · chip bisa dicoba (Play) | — | labelKpi2: Kerugian Bulan Ini; nilaiKpi2: Rp 4,4 jt; keterangan: Menampilkan 2 dari 2 catatan; slot4: laporan |
| `Kematian-ABK` | 117 · ABK · tanpa rupiah | peran=abk | labelKpi2: Menunggu Persetujuan; nilaiKpi2: 1 catatan; slot4: tugas |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Kematian**
  - [Tombol] Filter
  - [Tombol] Minggu Ini _(toggle/chip, aksi: pMinggu)_
  - [Tombol] Bulan Ini _(toggle/chip, aksi: pBulan)_
  - [Tombol] Tahun Ini _(toggle/chip, aksi: pTahun)_
  - [Tombol] Semua
  - [Tombol] Pilih Tanggal
- _Area:_ Ringkasan
  Mati Bulan Ini
  2 ekor
  {{labelKpi2}}
  {{nilaiKpi2}}
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.tanggal }} {{ it.lokasi }} Penyebab: {{ it.penyebab }} Estimasi kerugian {{ it.rugi }} Petugas: {{ it.petugas }} {{ it.status }}
  {{ keterangan }}
  Tidak ada kematian pada periode ini
  Tidak ada ternak yang mati pada periode yang dipilih.
  - [Tombol] Catat Kematian

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Kematian.dc.html`_

---

## 20.2 `Catat-Kematian` — AFMS-118 · Awal · bisa dicoba (Play)

**Android:** `CatatKematianScreen` · `CatatKematianViewModel` · `CatatKematianUiState` · route `catat_kematian?ternakId=`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, konfirmasi, salah}; `peran` ∈ {farm-manager, abk, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Kematian` | 118 · Awal · bisa dicoba (Play) | — | rugi: Rp 0; eartagDialog: DMB-0098 |
| `Catat-Kematian-Terisi` | 118 · Terisi · Farm Manager | keadaan=terisi, peran=farm-manager | eartag: DMB-0098; bobot: 26,4; penyebab: Kembung; rugi: Rp 2.376.000 |
| `Catat-Kematian-ABK` | 118 · Terisi · ABK tanpa rupiah | keadaan=terisi, peran=abk | eartag: DMB-0098; bobot: 26,4; penyebab: Kembung; rugi: Rp 2.376.000 |
| `Catat-Kematian-Konfirmasi` | 118 · Konfirmasi | keadaan=konfirmasi, peran=farm-manager | eartag: DMB-0098; bobot: 26,4; penyebab: Kembung; rugi: Rp 2.376.000 |
| `Catat-Kematian-Salah` | 118 · Isian wajib kosong | keadaan=salah, peran=farm-manager | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Kematian**
  Tanggal
  - [Tombol] Hari ini, 13 Nov 2026
  Eartag
  - [Input] input type=`text` placeholder=`Ketik atau scan eartag` id=`d-eartag`
  - [Tombol] Scan QR eartag
  - ⚠ _Pesan:_ Eartag wajib diisi dengan ternak yang masih ada di farm.
  Jantan · Garut · Kandang 1 · K2
  Bobot terakhir
  26,4 kg
  · 29 Okt 2026
  Bobot saat mati
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` id=`d-bobot`
  kg
  - ⚠ _Pesan:_ Bobot saat mati wajib diisi.
  Harga per kg
  Rp
  - [Input] input type=`text` inputmode=`numeric` id=`d-harga`
  Terisi dari pengaturan. Estimasi kerugian
  {{rugi}}
  Penyebab
  - [Input] input type=`text` placeholder=`Contoh: kembung, diare` id=`d-penyebab`
  - ⚠ _Pesan:_ Penyebab wajib diisi.
  Petugas
  - [Tombol] Slamet
  Foto bukti
  (opsional, maks. 5 MB)
  - [Tombol] Ambil foto
  Catatan
  (opsional)
  - [Input] textarea id=`d-catatan`
  - [Tombol] Simpan
- _Sheet/Dialog:_ **alertdialog**
- **Catat kematian {{eartagDialog}}?**
  Status ternak menjadi Mati dan ternak keluar dari populasi. Catatan ini tidak bisa dibatalkan dari aplikasi.
  - [Tombol] Batal _(aksi: batal)_
  - [Tombol] Catat Kematian _(aksi: batal)_

### Padanan Jetpack Compose

- Konfirmasi → `AlertDialog`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Catat-Kematian.dc.html`_

---

## 20.3 `Detail-Kematian` — AFMS-119 · Dilaporkan · bisa dicoba (Play)

**Android:** `DetailKematianScreen` · `DetailKematianViewModel` · `DetailKematianUiState` · route `detail_kematian/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {dilaporkan, disetujui}; `peran` ∈ {farm-manager, abk, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Kematian` | 119 · Dilaporkan · bisa dicoba (Play) | — | status: Dilaporkan |
| `Detail-Kematian-Disetujui` | 119 · Disetujui | keadaan=disetujui, peran=farm-manager | status: Disetujui |
| `Detail-Kematian-ABK` | 119 · ABK · tanpa rupiah dan tombol | keadaan=dilaporkan, peran=abk | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Kematian**
  - ⚠ _Pesan:_ Disetujui oleh Dian Prasetyo · 3 Nov 2026
  - [Tombol] DMB-0109 Betina · Ekor Gemuk · Kandang 3 · B1 {{status}}
  Tanggal
  2 Nov 2026
  Bobot saat mati
  22,8 kg
  Penyebab
  Diare
  Petugas
  Agus
  Harga per kg
  Rp 90.000
  Estimasi kerugian
  Rp 2.052.000
  Catatan
  Ditemukan pagi hari, sudah lemas sejak kemarin sore.
- **Foto Bukti**
  - [Tombol] Perbesar foto bukti
  Dilaporkan oleh Agus · 2 Nov 2026 06.40
  - [Tombol] Setujui _(aksi: setujui)_

### Padanan Jetpack Compose

- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)

_File referensi: `prototype-src/Detail-Kematian.dc.html`_

---

## 20.4 `Ternak-Keluar` — AFMS-114 · Layar pertama · chip bisa dicoba (Play)

**Android:** `TernakKeluarScreen` · `TernakKeluarViewModel` · `TernakKeluarUiState` · route `ternak_keluar`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, minggu, bulan}; `peran` ∈ {farm-manager, abk, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Ternak-Keluar-Layar` | 114 · Layar pertama · chip bisa dicoba (Play) | periode=bulan | nJual: 6; nPotong: 14; nMati: 2; nTotal: 22; keterangan: Menampilkan 5 dari 22 ternak keluar; slot4: laporan |
| `Ternak-Keluar` | 114 · Seluruh isi | — | (sama dengan varian pertama) |
| `Ternak-Keluar-Kosong` | 114 · Periode kosong | periode=hari | nJual: 0; nPotong: 0; nMati: 0; nTotal: 0; keterangan: Menampilkan 0 dari 0 ternak keluar |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Ternak Keluar**
  - [Tombol] Filter
  - [Tombol] Hari Ini _(toggle/chip, aksi: pHari)_
  - [Tombol] Minggu Ini _(toggle/chip, aksi: pMinggu)_
  - [Tombol] Bulan Ini _(toggle/chip, aksi: pBulan)_
  - [Tombol] Tahun Ini
  - [Tombol] Pilih Tanggal
- _Area:_ Ringkasan
  Terjual
  {{nJual}}
  Mati
  {{nMati}}
  Dipotong
  {{nPotong}}
  Total Keluar
  {{nTotal}}
  Tercatat otomatis dari penjualan, kematian, dan pemotongan.
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.jenis }} {{ it.asal }} {{ it.bobot }} {{ it.rujukan }}
  {{ keterangan }}
  Belum ada ternak keluar pada periode ini
  Ternak keluar tidak dicatat manual. Penjualan (invoice terbit), kematian, dan pemotongan otomatis mencatatnya di halaman ini.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const GAYA = { 'Terjual': ['#ECFDF5', '#047857'], 'Dipotong': ['#FFFBEB', '#B45309'], 'Mati': ['#FEF2F2', '#B91C1C'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Ternak-Keluar.dc.html`_

---

## 20.5 `Rincian-Keluar` — AFMS-116 · Dari penjualan

**Android:** `RincianKeluarScreen` · `RincianKeluarViewModel` · `RincianKeluarUiState` · route `rincian_keluar/{id}`  
**Parameter/varian yang didukung prototipe:** `sumber` ∈ {jual, potong, mati}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Rincian-Keluar` | 116 · Dari penjualan | — | eartag: DMB-0075; jenisTernak: Jantan · Ekor Gemuk; kategori: Terjual; jenisSumber: Invoice; kodeSumber: INV-2026-11-0002; pencatat: Tercatat otomatis saat invoice terbit · 4 Nov 2026 14.20 |
| `Rincian-Keluar-Potong` | 116 · Dari pemotongan | sumber=potong | eartag: DMB-0088; jenisTernak: Jantan · Garut; kategori: Dipotong; rincian: 6 item (Nomor, Tanggal, Kandang asal); jenisSumber: Pemotongan; kodeSumber: POTONG-2026-11-0003 |
| `Rincian-Keluar-Mati` | 116 · Dari laporan kematian | sumber=mati | eartag: DMB-0098; jenisTernak: Betina · Garut; kategori: Mati; rincian: 7 item (Nomor, Tanggal, Kandang asal); jenisSumber: Kematian; kodeSumber: MATI-2026-11-0002 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Ternak Keluar**
  - [Tombol] Buka profil ternak
  - _Ulang:_ `{{ rincian }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Referensi Transaksi**
  - [Tombol] {{jenisSumber}} {{kodeSumber}}
  {{pencatat}}

### Aturan & pesan (terdeteksi dari prototipe)

- Tercatat otomatis saat invoice terbit · 4 Nov 2026 14.20
- Tercatat otomatis saat pemotongan dikonfirmasi · 9 Nov 2026 08.40
- Tercatat otomatis dari laporan kematian · 10 Nov 2026 06.15

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = {
      jual: {
        eartag: 'DMB-0075', jenisTernak: 'Jantan · Ekor Gemuk', kategori: 'Terjual', bJenis: '#ECFDF5', wJenis: '#047857',
        rincian: [
          { label: 'Nomor', nilai: 'KELUAR-2026-11-0001' },
          { label: 'Tanggal', nilai: '4 Nov 2026' },
          { label: 'Kandang asal', nilai: 'Kandang 2 · A1' },
          { label: 'Bobot saat keluar', nilai: '42,0 kg' },
          { label: 'Bobot terakhir', nilai: '41,6 kg' },
          { label: 'Customer', nilai: 'Catering Amanah' },
          { label: 'PIC', nilai: 'Sarah Wulandari' }
        ],
        jenisSumber: 'Invoice', kodeSumber: 'INV-2026-11-0002',
        pencatat: 'Tercatat otomatis saat invoice terbit · 4 Nov 2026 14.20'
      },
      potong: {
        eartag: 'DMB-0088', jenisTernak: 'Jantan · Garut', kategori: 'Dipotong', bJenis: '#FFFBEB', wJenis: '#B45309',
        rincian: [
          { label: 'Nomor', nilai: 'KELUAR-2026-11-0004' },
          { label: 'Tanggal', nilai: '9 Nov 2026' },
          { label: 'Kandang asal', nilai: 'Kandang 2 · A2' },
          { label: 'Bobot saat keluar', nilai: '43,5 kg' },
    // … dipotong, lihat prototipe
```

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Rincian-Keluar.dc.html`_

---
