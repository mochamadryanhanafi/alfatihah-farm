# 14 · AFMS-009 · 010 · 011 · 012 Scan, Pencarian & Notifikasi

> **Halaman kanvas:** `pencarian-notifikasi` · **Artboard:** 19 · **Komponen layar unik:** 4  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/01-umum-auth.md`](../rinci/01-umum-auth.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `NotifikasiScreen` | 5 | abk, super-admin | — |
| `PencarianScreen` | 6 | abk, farm-manager, finance | — |
| `ScanQrScreen` | 5 | — | — |
| `HasilScanScreen` | 3 | — | — |

## 14.1 `Notifikasi` — Super Admin · bisa dicoba (Play)

**Android:** `NotifikasiScreen` · `NotifikasiViewModel` · `NotifikasiUiState` · route `notifikasi`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {super-admin, farm-manager, finance, abk}; `keadaan` ∈ {normal, belum, kosong}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Notifikasi` | Super Admin · bisa dicoba (Play) | — | jumlahBelum: 5 |
| `Notifikasi-Penuh` | Seluruh isi · Super Admin | peran=super-admin, keadaan=normal | (sama dengan varian pertama) |
| `Notifikasi-ABK` | Seluruh isi · ABK (tanpa gaji, invoice, rupiah) | peran=abk, keadaan=normal | jumlahBelum: 3 |
| `Notifikasi-Belum-Dibaca` | Saringan: belum dibaca | keadaan=belum | grup: 1 item (Hari ini) |
| `Notifikasi-Kosong` | Belum ada notifikasi | keadaan=kosong | jumlahBelum: 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Notifikasi**
  - [Tombol] Semua _(toggle/chip, aksi: pilihSemua)_
  - [Tombol] Belum dibaca · {{jumlahBelum}} _(toggle/chip, aksi: pilihBelum)_
  - [Tombol] Tandai semua dibaca _(aksi: tandaiSemua)_
  - _Ulang:_ `{{ grup }} as g`
- **{{ g.nama }}**
  - _Ulang:_ `{{ g.items }} as it`
  - [Tombol] {{ it.aria }} _(aksi: it.buka)_
  Semua sudah dibaca
  Tidak ada notifikasi yang belum dibaca.
  - [Tombol] Lihat semua notifikasi _(aksi: pilihSemua)_
  Belum ada notifikasi
  Peringatan dari sistem, seperti stok menipis atau invoice jatuh tempo, akan muncul di sini.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const GAYA = {
      penting: { label: 'Penting', warna: '#B91C1C', bg: '#FEF2F2' },
      peringatan: { label: 'Peringatan', warna: '#B45309', bg: '#FFFBEB' },
      info: { label: 'Info', warna: '#0369A1', bg: '#F0F9FF' }
    }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Notifikasi.dc.html`_

---

## 14.2 `Pencarian` — AFMS-011 · Awal · bisa dicoba (Play)

**Android:** `PencarianScreen` · `PencarianViewModel` · `PencarianUiState` · route `pencarian`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, finance, super-admin}; `contoh` ∈ {none, angka, nama, kosong}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pencarian` | 011 · Awal · bisa dicoba (Play) | — | petunjuk: Cari eartag, nama, atau nomor…; cakupan: Ternak, Customer, Mitra, Produk Daging Potong, Karkas; ringkas: 0 hasil untuk “” |
| `Pencarian-Hasil` | 011 · Hasil · Farm Manager | peran=farm-manager, contoh=angka | ringkas: 5 hasil untuk “014”; grup: 3 item (Ternak, Produk Daging Potong, Karkas) |
| `Pencarian-Finance` | 011 · Hasil · Finance | peran=finance, contoh=angka | cakupan: Ternak, Customer, Invoice, Mitra, Produk Daging Potong; ringkas: 5 hasil untuk “014”; grup: 3 item (Ternak, Invoice, Produk Daging Potong) |
| `Pencarian-ABK` | 011 · Hasil · ABK | peran=abk, contoh=angka | petunjuk: Cari eartag…; riwayat: 2 item (); cakupan: Ternak; ringkas: 3 hasil untuk “014”; grup: 1 item (Ternak) |
| `Pencarian-Nama` | 011 · Cari nama | peran=farm-manager, contoh=nama | q: barokah; ringkas: 2 hasil untuk “barokah”; grup: 2 item (Customer, Mitra) |
| `Pencarian-Kosong` | 011 · Tidak ditemukan | peran=farm-manager, contoh=kosong | q: DMB-9999; ringkas: 0 hasil untuk “DMB-9999” |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
  - [Input] input type=`text` placeholder=`{{petunjuk}}` aria-label=`Cari`
  - [Tombol] Hapus pencarian _(aksi: hapusCari)_
  - ⚠ _Pesan:_ Ketik minimal 2 huruf atau angka.
- **Pencarian Terakhir**
  - [Tombol] Hapus _(aksi: hapusRiwayat)_
  - _Ulang:_ `{{ riwayat }} as r`
  - [Tombol] {{ r.kata }} _(aksi: r.pakai)_
  Mencari di: {{cakupan}}.
  - ⚠ _Pesan:_ {{ringkas}}
  - _Ulang:_ `{{ grup }} as g`
- **{{ g.nama }}**
  {{ g.jumlah }}
  - _Ulang:_ `{{ g.items }} as it`
  - [Tombol] {{ it.judul }} {{ it.ket }} {{ it.status }}
  Tidak ditemukan
  Tidak ada hasil untuk “{{q}}”. Periksa ejaannya, atau coba kata lain. Pencarian mencakup {{cakupan}}.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const CONTOH = { angka: '014', nama: 'barokah', kosong: 'DMB-9999' }
```
```js
const IZIN = {
      'farm-manager': ['Ternak', 'Customer', 'Mitra', 'Produk Daging Potong', 'Karkas'],
      'abk': ['Ternak'],
      'finance': ['Ternak', 'Customer', 'Invoice', 'Mitra', 'Produk Daging Potong'],
      'super-admin': ['Ternak', 'Customer', 'Invoice', 'Mitra', 'Produk Daging Potong', 'Karkas']
    }
```
```js
const WARNA = { 'Aktif': ['#ECFDF5', '#047857'], 'Terjual Hidup': ['#F3F4F6', '#374151'], 'Mati': ['#FEF2F2', '#B91C1C'] }
```
```js
const DATA = [
      ['Ternak', 'DMB-0142', 'AF-DMB-000142 · Jantan · Garut', 'Aktif'],
      ['Ternak', 'DMB-0143', 'AF-DMB-000143 · Betina · Garut', 'Aktif'],
      ['Ternak', 'DMB-0014', 'AF-DMB-000014 · Jantan · Ekor Gemuk', 'Terjual Hidup'],
      ['Ternak', 'DMB-0098', 'AF-DMB-000098 · Betina · Garut', 'Mati'],
      ['Ternak', 'DMB-0075', 'AF-DMB-000075 · Jantan · Ekor Gemuk', 'Terjual Hidup'],
      ['Customer', 'Catering Amanah', 'Corporate', ''],
      ['Customer', 'RM Sate Barokah', 'Reseller', ''],
      ['Customer', 'Aqiqah Berkah', 'Retail', ''],
      ['Invoice', 'INV-2026-10-0014', 'RM Sate Barokah · Rp 2.800.000', ''],
      ['Invoice', 'INV-2026-10-0019', 'Aqiqah Berkah · Rp 5.600.000', ''],
      ['Invoice', 'INV-2026-11-0004', 'RM Sate Barokah · Rp 4.200.000', ''],
      ['Mitra', 'Mitra Tani Barokah', 'Mitra', ''],
      ['Produk Daging Potong', 'Karkas Domba', 'No. 00014 · Chiller 1 · 18,4 kg', ''],
      ['Produk Daging Potong', 'Karkas Domba', 'No. 00022 · Chiller 1 · 21,0 kg', ''],
      ['Karkas', 'KARKAS-2026-11-0014', '21,6 kg · Grade A', '']
    ]
```

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Pencarian.dc.html`_

---

## 14.3 `Scan-QR` — AFMS-009 · Memindai · bisa dicoba (Play)

**Android:** `ScanQrScreen` · `ScanQrViewModel` · `ScanQrUiState` · route `scan_qr`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {memindai, tidak-dikenali, izin-ditolak, ketik, ketik-salah}; `peran` ∈ {farm-manager, abk, finance, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Scan-QR` | 009 · Memindai · bisa dicoba (Play) | — | pesanKode: Kode blok wajib diisi. |
| `Scan-QR-Tidak-Dikenali` | 009 · Bukan QR blok | keadaan=tidak-dikenali | (sama dengan varian pertama) |
| `Scan-QR-Izin` | 009 · Izin kamera ditolak | keadaan=izin-ditolak | (sama dengan varian pertama) |
| `Scan-QR-Ketik` | 009 · Ketik kode blok | keadaan=ketik | (sama dengan varian pertama) |
| `Scan-QR-Ketik-Salah` | 009 · Blok tidak ditemukan | keadaan=ketik-salah | kode: K2-A9; pesanKode: Blok “K2-A9” tidak ditemukan. |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  BLOK A1 · K2-A1
  - [Tombol] Tutup
- **▸ Scan QR**
  - [Tombol] Senter _(toggle/chip, aksi: gantiSenter)_
  Arahkan kamera ke QR blok kandang.
  Untuk melihat jumlah ternak dan total bobot di blok itu.
  - ⚠ _Pesan:_ Kode “TAG-7781” bukan QR blok kandang. Kamera tetap aktif, coba pindai lagi atau ketik kode bloknya.
- **Izin kamera belum diberikan**
  AFMS memerlukan kamera untuk memindai QR blok. Izinkan kamera di pengaturan HP, atau ketik kode bloknya.
  - [Tombol] Buka Pengaturan
  - [Tombol] Ketik Kode Blok _(aksi: bukaKetik)_
- _Sheet/Dialog:_ **dialog**
- **Ketik Kode Blok**
  - [Tombol] Tutup _(aksi: tutupKetik)_
  Kode blok
  - [Input] input type=`text` placeholder=`Contoh: K2-A1` id=`s-kode`
  - ⚠ _Pesan:_ {{pesanKode}}
  - ⚠ _Pesan:_ Blok ditemukan. Membuka hasil…
  Kode blok tercetak di bawah QR pada label blok.
  - [Tombol] Cari

### Aturan & pesan (terdeteksi dari prototipe)

- Kode blok wajib diisi.

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Scan-QR.dc.html`_

---

## 14.4 `Hasil-Scan` — AFMS-010 · Blok terisi

**Android:** `HasilScanScreen` · `HasilScanViewModel` · `HasilScanUiState` · route `hasil_scan/{kodeBlok}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {terisi, penuh, kosong}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Hasil-Scan` | 010 · Blok terisi | — | nama: A1; kandang: Kandang 2; kode: K2-A1; total: 24; isi: 24 / 30 terisi · sisa 6; bobot: 852,0 |
| `Hasil-Scan-Penuh` | 010 · Blok penuh | keadaan=penuh | kandang: Kandang 1; kode: K1-A1; total: 30; isi: 30 / 30 terisi · penuh; bobot: 968,8; ditimbang: 28 dari 30 ekor punya data timbang |
| `Hasil-Scan-Kosong` | 010 · Blok kosong | keadaan=kosong | nama: A3; kode: K2-A3; total: 0; isi: 0 / 30 terisi · sisa 30; bobot: 0,0; ditimbang: Belum ada data timbang |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Hasil Scan**
  Blok
- **{{nama}}**
  {{kandang}} · {{kode}}
  Penuh
  Total ternak
  {{total}}
  ekor
  {{isi}}
  Total bobot
  {{bobot}}
  kg
  {{ditimbang}}
- **Bobot Blok**
  - _Ulang:_ `{{ barisBobot }} as r`
  {{ r.label }}
  {{ r.nilai }}
- **Isi Blok**
- _Area:_ Isi blok
  Jantan
  {{jantan}}
  Betina
  {{betina}}
  Sakit
  {{sakit}}
  Dikarantina
  {{karantina}}
  Belum ada ternak di blok ini
  Ternak masuk ke blok lewat Mutasi atau Ternak Masuk.
  - [Tombol] Lihat Detail Blok
  - [Tombol] Scan Lagi

### Aturan & pesan (terdeteksi dari prototipe)

- Belum ada data timbang

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = {
      terisi: {
        nama: 'A1', kandang: 'Kandang 2', kode: 'K2-A1', total: 24, isi: '24 / 30 terisi · sisa 6', bobot: '852,0',
        ditimbang: '24 dari 24 ekor punya data timbang',
        barisBobot: [
          { label: 'Rata-rata bobot', nilai: '35,5 kg' },
          { label: 'Bobot tertinggi', nilai: '43,2 kg' },
          { label: 'Bobot terendah', nilai: '27,8 kg' },
          { label: 'Penimbangan terbaru', nilai: '10 Nov 2026' }
        ],
        jantan: 14, betina: 10, sakit: 1, karantina: 0
      },
      penuh: {
        nama: 'A1', kandang: 'Kandang 1', kode: 'K1-A1', total: 30, isi: '30 / 30 terisi · penuh', bobot: '968,8',
        ditimbang: '28 dari 30 ekor punya data timbang',
        barisBobot: [
          { label: 'Rata-rata bobot', nilai: '34,6 kg' },
          { label: 'Bobot tertinggi', nilai: '41,5 kg' },
          { label: 'Bobot terendah', nilai: '24,9 kg' },
          { label: 'Penimbangan terbaru', nilai: '12 Nov 2026' }
        ],
        jantan: 18, betina: 12, sakit: 0, karantina: 0
    // … dipotong, lihat prototipe
```

### Padanan Jetpack Compose

- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Hasil-Scan.dc.html`_

---
