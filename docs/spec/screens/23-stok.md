# 23 · AFMS-301 · 302 · 303 · 304 · 305 · 306 · 307 Stok & Pembelian

> **Halaman kanvas:** `stok` · **Artboard:** 29 · **Komponen layar unik:** 7  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/06-stok-pakan.md`](../rinci/06-stok-pakan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `StokPersediaanScreen` | 5 | abk, farm-manager | ya |
| `KartuStokScreen` | 4 | abk, farm-manager | — |
| `PembelianScreen` | 3 | — | — |
| `DaftarPembelianScreen` | 5 | — | ya |
| `PenyesuaianStokSheet` | 4 | — | — |
| `CatatPemakaianSheet` | 4 | — | — |
| `ItemBaruScreen` | 4 | — | — |

## 23.1 `Stok-Persediaan` — AFMS-301 · Layar pertama · cari, chip, dan menu bisa dicoba (Play)

**Android:** `StokPersediaanScreen` · `StokPersediaanViewModel` · `StokPersediaanUiState` · route `stok_persediaan`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, bulan}; `peran` ∈ {farm-manager, abk, super-admin}; `saring` ∈ {semua, rendah}; `lapisan` ∈ {none, menu}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Stok-Persediaan-Layar` | 301 · Layar pertama · cari, chip, dan menu bisa dicoba (Play) | periode=hari, peran=farm-manager, saring=semua | namaPeriode: hari ini; pakanKg: 93,0; pakanRincian: Rumput 54 · Konsentrat 33 · Silase 6; nilaiPakai: Rp 250.900; kolomRingkas: repeat(2, minmax(0, 1fr)); slot4: laporan |
| `Stok-Persediaan` | 301 · Farm Manager · seluruh isi | — | (sama dengan varian pertama) |
| `Stok-Persediaan-ABK` | 301 · ABK · tanpa rupiah dan tanpa Pembelian | periode=hari, peran=abk, saring=semua | kolomRingkas: minmax(0, 1fr); slot4: tugas; menu: 1 item (Penyesuaian) |
| `Stok-Persediaan-Rendah` | 301 · Item di bawah minimum | periode=hari, peran=farm-manager, saring=rendah | daftar: 2 item (Ampas Tahu, Povidone Iodine) |
| `Stok-Persediaan-Menu` | 301 · Menu Tindakan Lain | periode=hari, peran=farm-manager, saring=semua, lapisan=menu | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Stok & Persediaan**
  - [Tombol] Tindakan lain _(aksi: bukaMenu)_
  - [Input] input type=`text` placeholder=`Cari nama item…` aria-label=`Cari nama item`
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Pakan terpakai {{namaPeriode}}
  {{pakanKg}}
  kg
  {{pakanRincian}}
  Nilai pemakaian {{namaPeriode}}
  {{nilaiPakai}}
  bukan pengeluaran kas baru
  Nilai stok tersisa
  Rp 4.412.000
  - [Tombol] Item di bawah minimum 2 _(toggle/chip, aksi: gantiRendah)_
  - _Ulang:_ `{{ kategoriChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.nama }} {{ it.kategori }} {{ it.status }} {{ it.sisa }} {{ it.satuan }} min {{ it.min }} {{ it.satuan }} {{ it.gerak }}
  Sisa stok adalah posisi saat ini. Masuk dan terpakai mengikuti periode yang dipilih.
  Tidak ada item yang cocok
  Ubah kata cari, kategori, atau saringan stok minimum.
  - [Tombol] Pembelian
- _Sheet/Dialog:_ **dialog**
- **Tindakan Lain**
  - [Tombol] Tutup _(aksi: tutupMenu)_
  - _Ulang:_ `{{ menu }} as m`
  - [Tombol] {{ m.judul }} {{ m.ket }}

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const NADA = { 'Aman': ['#ECFDF5', '#047857'], 'Menipis': ['#FFFBEB', '#B45309'], 'Habis': ['#FEF2F2', '#B91C1C'] }
```
```js
const DATA = [
      ['Konsentrat', 'Pakan', '420', 'kg', '100', 'Aman', hari ? [0, 33] : [500, 452]],
      ['Rumput Odot', 'Pakan', '180', 'kg', '100', 'Aman', hari ? [0, 54] : [800, 731]],
      ['Silase Jagung', 'Pakan', '640', 'kg', '150', 'Aman', hari ? [0, 6] : [0, 86]],
      ['Ampas Tahu', 'Pakan', '35', 'kg', '50', 'Menipis', hari ? [0, 0] : [50, 15]],
      ['Obat Cacing', 'Obat', '12', 'botol', '5', 'Aman', hari ? [0, 0] : [0, 3]],
      ['Povidone Iodine', 'Obat', '0', 'botol', '2', 'Habis', hari ? [0, 0] : [0, 2]],
      ['Vitamin B-Kompleks', 'Vitamin', '180', 'ml', '100', 'Aman', hari ? [0, 2] : [0, 46]],
      ['Mineral Blok', 'Suplemen / Mineral', '6', 'pcs', '4', 'Aman', hari ? [0, 0] : [10, 4]]
    ]
```
```js
const MENU = [
      { judul: 'Daftar Pembelian', ket: 'Riwayat pembelian dan status bayar', hanyaKelola: true },
      { judul: 'Penyesuaian', ket: 'Samakan stok sistem dengan hitungan fisik', hanyaKelola: false },
      { judul: 'Item Baru', ket: 'Daftarkan jenis barang baru', hanyaKelola: true }
    ]
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Stok-Persediaan.dc.html`_

---

## 23.2 `Kartu-Stok` — AFMS-302 · Per Hari · tab bisa dicoba (Play)

**Android:** `KartuStokScreen` · `KartuStokViewModel` · `KartuStokUiState` · route `kartu_stok/{itemId}`  
**Parameter/varian yang didukung prototipe:** `item` ∈ {pakan, obat}; `tab` ∈ {hari, transaksi}; `peran` ∈ {farm-manager, abk, super-admin}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Kartu-Stok` | 302 · Per Hari · tab bisa dicoba (Play) | — | nama: Konsentrat; kategori: Pakan; kode: PKN-001; satuan: kg; kemasan: 1 karung = 50 kg; status: Aman |
| `Kartu-Stok-Transaksi` | 302 · Tab Transaksi | item=pakan, tab=transaksi, peran=farm-manager | (sama dengan varian pertama) |
| `Kartu-Stok-Obat` | 302 · Item bukan pakan · ada Catat Pemakaian | item=obat, tab=transaksi, peran=farm-manager | nama: Vitamin B-Kompleks; kategori: Vitamin; kode: PKN-007; satuan: ml; kemasan: 1 botol = 100 ml; harga: Rp 350 / ml |
| `Kartu-Stok-ABK` | 302 · ABK · tanpa rupiah | item=pakan, tab=transaksi, peran=abk | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ {{nama}}**
  Kartu stok · {{kategori}} · {{kode}}
  - [Tombol] Per Hari _(tab, aksi: pHari)_
  - [Tombol] Transaksi _(tab, aksi: pTx)_
  Sisa stok
  {{sisa}}
  {{satuan}}
  {{status}}
  Stok minimum
  {{minimum}}
  {{satuan}}
  {{kemasan}}
  Harga beli rata-rata
  {{harga}}
  Nilai stok tersisa
  {{nilaiStok}}
  - [Tombol] Hari Ini
  - [Tombol] Minggu Ini _(toggle/chip)_
  - [Tombol] Bulan Ini
  - [Tombol] Pilih Tanggal
  Tanggal
  Awal
  Masuk
  Terpakai
  Sisa
  - _Ulang:_ `{{ harian }} as h`
  {{ h.tanggal }}
  {{ h.awal }}
  {{ h.masuk }}
  {{ h.pakai }}
  {{ h.sisa }}
  Angka dalam {{satuan}}. Baris teratas adalah hari terbaru.
  - _Ulang:_ `{{ transaksi }} as t`
  {{ t.jenis }}
  {{ t.jumlah }}
  {{ t.ket }}
  {{ t.tanggal }}
  {{ t.nilai }}
  - [Tombol] Hapus transaksi
  - [Tombol] Penyesuaian
  - [Tombol] Catat Pemakaian

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const JENIS = { 'Pembelian': ['#ECFDF5', '#047857'], 'Pemakaian': ['#F3F4F6', '#374151'], 'Penyesuaian': ['#FFFBEB', '#B45309'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Kartu-Stok.dc.html`_

---

## 23.3 `Pembelian` — AFMS-303 · Layar pertama · total dihitung langsung (Play)

**Android:** `PembelianScreen` · `PembelianViewModel` · `PembelianUiState` · route `pembelian`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pembelian` | 303 · Layar pertama · total dihitung langsung (Play) | — | item: Konsentrat (kg); satuan: kg; ketSatuan: Bisa diisi dalam karung (1 karung = 50 kg).; total: Rp 0; rumus: Jumlah × harga satuan; supplier: CV Pakan Sejahtera |
| `Pembelian-Terisi` | 303 · Terisi · seluruh isi | keadaan=terisi | satuan: karung; ketSatuan: 1 karung = 50 kg · masuk stok 500 kg; total: Rp 3.000.000; rumus: 500 kg × Rp 6.000 |
| `Pembelian-Salah` | 303 · Isian wajib kosong | keadaan=salah | item: Pilih item; supplier: Supplier bawaan item |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Pembelian Persediaan**
  Pembelian menambah stok dan otomatis tercatat sebagai Pengeluaran. Tidak perlu dicatat lagi di Biaya.
  Item
  - [Tombol] {{item}}
  - ⚠ _Pesan:_ Item wajib dipilih.
  Jumlah
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`b-jumlah`
  Satuan input
  - [Tombol] {{satuan}} _(aksi: gantiSatuan)_
  - ⚠ _Pesan:_ Jumlah wajib diisi.
  {{ketSatuan}}
  Harga satuan
  (per kg)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`b-harga`
  - ⚠ _Pesan:_ Harga satuan wajib diisi.
- _Area:_ Total
  Total harga
  {{total}}
  {{rumus}}
  Tanggal kirim
  - [Tombol] Hari ini
  No. nota
  (opsional)
  - [Input] input type=`text` id=`b-nota`
  Supplier
  - [Tombol] {{supplier}}
  Kandang tujuan
  - [Tombol] Gudang / umum
  Status bayar
  - [Tombol] Belum Dibayar _(radio, aksi: pBelum)_
  - [Tombol] Sudah Dibayar _(radio, aksi: pSudah)_
  Tanggal bayar
  - [Tombol] Hari ini
  PIC
  - [Tombol] Dian Prasetyo
  Keterangan
  (opsional)
  - [Input] input type=`text` id=`b-ket`
  - [Tombol] Simpan Pembelian

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Pembelian.dc.html`_

---

## 23.4 `Daftar-Pembelian` — AFMS-304 · Layar pertama · chip dan Tandai dibayar bisa dicoba (Play)

**Android:** `DaftarPembelianScreen` · `DaftarPembelianViewModel` · `DaftarPembelianUiState` · route `daftar_pembelian`  
**Parameter/varian yang didukung prototipe:** `status` ∈ {semua, belum, sudah}; `keadaan` ∈ {normal, kosong, tersimpan, konfirmasi}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Daftar-Pembelian-Layar` | 304 · Layar pertama · chip dan Tandai dibayar bisa dicoba (Play) | status=semua, keadaan=normal | nTotal: Rp 3.940.000; nNota: 5; nBelum: Rp 3.320.000; nSudah: Rp 620.000 |
| `Daftar-Pembelian` | 304 · Seluruh isi | — | (sama dengan varian pertama) |
| `Daftar-Pembelian-Konfirmasi` | 304 · Konfirmasi tandai dibayar | status=semua, keadaan=konfirmasi | isiDialog: Konsentrat 11 Nov 2026, Rp 3.000.000. |
| `Daftar-Pembelian-Tersimpan` | 304 · Setelah pembelian tersimpan | status=semua, keadaan=tersimpan | toast: Pembelian Konsentrat 500 kg dicatat. Pengeluaran BIAYA-2026… |
| `Daftar-Pembelian-Kosong` | 304 · Periode kosong | status=semua, keadaan=kosong | nTotal: Rp 0; nNota: 0; nBelum: Rp 0; nSudah: Rp 0 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Daftar Pembelian**
  - [Tombol] Filter item, supplier, dan kandang
  - [Tombol] Minggu Ini
  - [Tombol] Bulan Ini _(toggle/chip)_
  - [Tombol] Tahun Ini
  - [Tombol] Pilih Tanggal
  Nilai pembelian
  {{nTotal}}
  {{nNota}} nota pembelian
  Supplier aktif
  4
  pada periode ini
  Belum dibayar
  {{nBelum}}
  Sudah dibayar
  {{nSudah}}
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as it`
  {{ it.tanggal }}
  {{ it.status }}
  {{ it.item }}
  {{ it.total }}
  {{ it.jumlah }}
  {{ it.sumber }}
  - [Tombol] Tandai dibayar _(aksi: it.bayar)_
  {{ it.lunas }}
  - [Tombol] {{ it.labelHapus }}
  Belum ada pembelian pada periode ini
  Catat barang yang masuk lewat tombol Pembelian.
  - ⚠ _Pesan:_ {{toast}}
  - [Tombol] Pembelian
- _Sheet/Dialog:_ **alertdialog**
- **Tandai sudah dibayar?**
  {{isiDialog}} Tanggal bayar dicatat hari ini.
  - [Tombol] Batal _(aksi: batal)_
  - [Tombol] Tandai Dibayar _(aksi: yakin)_

### Aturan & pesan (terdeteksi dari prototipe)

- Pembelian Konsentrat 500 kg dicatat. Pengeluaran BIAYA-2026-11-0021 (Rp 3.000.000) diposting otomatis.
- ditandai sudah dibayar.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = keadaan === 'kosong' ? []
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Konfirmasi → `AlertDialog`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Daftar-Pembelian.dc.html`_

---

## 23.5 `Penyesuaian-Stok` — AFMS-306 · Awal · selisih dihitung langsung (Play)

**Android:** `PenyesuaianStokSheet` — sheet (tanpa rute) yang dibuka dari `StokPersediaanScreen` / `KartuStokScreen`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, sama, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Penyesuaian-Stok` | 306 · Awal · selisih dihitung langsung (Play) | — | selisih: - |
| `Penyesuaian-Stok-Terisi` | 306 · Terisi | keadaan=terisi | fisik: 417,5; selisih: −2,5 kg; alasan: Karung sobek, sebagian tumpah |
| `Penyesuaian-Stok-Sama` | 306 · Stok fisik sama dengan sistem | keadaan=sama | selisih: 0 kg; alasan: Hasil hitung fisik gudang |
| `Penyesuaian-Stok-Salah` | 306 · Alasan kosong | keadaan=salah | fisik: 417,5; selisih: −2,5 kg |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Konsentrat
- _Sheet/Dialog:_ **dialog**
- **▸ Penyesuaian Stok**
  - [Tombol] Tutup
  - ⚠ _Pesan:_ Stok fisik Konsentrat sama dengan stok sistem (420 kg); tidak ada yang dikoreksi.
  Item
  Konsentrat
  Tanggal
  - [Tombol] Hari ini
  Stok sistem
  420
  kg
  Stok fisik
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`s-fisik`
  Selisih
  {{selisih}}
  - ⚠ _Pesan:_ Stok fisik wajib diisi.
  Alasan penyesuaian
  - [Input] textarea placeholder=`Misalnya hasil hitung fisik gudang, pakan rusak atau berjamur` id=`s-alasan`
  - ⚠ _Pesan:_ Alasan penyesuaian wajib diisi.
  Sistem menyimpan stok sebelum, stok sesudah, selisih, alasan, petugas, dan tanggal. Penyesuaian tidak dicatat sebagai pengeluaran.
  - [Tombol] Simpan Penyesuaian

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Penyesuaian-Stok.dc.html`_

---

## 23.6 `Catat-Pemakaian` — AFMS-307 · Awal · bisa dicoba (Play)

**Android:** `CatatPemakaianSheet` — sheet (tanpa rute) yang dibuka dari `StokPersediaanScreen` / `KartuStokScreen`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, lebih, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Pemakaian` | 307 · Awal · bisa dicoba (Play) | — | pesanJumlah: Jumlah dipakai wajib diisi.; kandang: Pilih kandang |
| `Catat-Pemakaian-Terisi` | 307 · Terisi | keadaan=terisi | kandang: Kandang 1; ket: Suntik vitamin DMB-0143 |
| `Catat-Pemakaian-Lebih` | 307 · Melebihi stok | keadaan=lebih | pesanJumlah: Stok Vitamin B-Kompleks tidak cukup: tersedia 180 ml.; kandang: Kandang 1 |
| `Catat-Pemakaian-Salah` | 307 · Isian wajib kosong | keadaan=salah | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Vitamin B-Kompleks
- _Sheet/Dialog:_ **dialog**
- **▸ Catat Pemakaian**
  Vitamin B-Kompleks
  - [Tombol] Tutup
  Jumlah dipakai (ml)
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0` id=`k-jumlah`
  Tanggal
  - [Tombol] Hari ini
  Stok tersedia: 180 ml
  - ⚠ _Pesan:_ {{pesanJumlah}}
  Kandang
  - [Tombol] {{kandang}} _(aksi: pilihKandang)_
  Petugas
  - [Tombol] Slamet
  - ⚠ _Pesan:_ Pilih kandang untuk alokasi pemakaian.
  Keterangan
  (opsional)
  - [Input] input type=`text` placeholder=`Misalnya pengobatan cacing blok A1` id=`k-ket`
  Untuk obat, vitamin, dan persediaan lain. Pemakaian pakan dicatat lewat Pemberian Pakan.
  - [Tombol] Simpan Pemakaian

### Aturan & pesan (terdeteksi dari prototipe)

- Jumlah dipakai wajib diisi.

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Catat-Pemakaian.dc.html`_

---

## 23.7 `Item-Baru` — AFMS-305 · Item Baru · bisa dicoba (Play)

**Android:** `ItemBaruScreen` · `ItemBaruViewModel` · `ItemBaruUiState` · route `item_baru?itemId=`  
**Parameter/varian yang didukung prototipe:** `mode` ∈ {baru, ubah}; `keadaan` ∈ {awal, terisi, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Item-Baru` | 305 · Item Baru · bisa dicoba (Play) | — | judul: Item Baru; labelSimpan: Simpan Item; kategori: Pakan; satuan: kg; ketKemasan: Kemasan opsional, misalnya 1 karung = 50 kg.; supplier: Tanpa supplier |
| `Item-Baru-Terisi` | 305 · Item Baru · terisi, seluruh isi | mode=baru, keadaan=terisi | nama: Dedak Halus; kemasan: karung; ketKemasan: 1 karung = 50 kg. Jumlah bisa diisi dalam karung.; supplier: CV Pakan Sejahtera |
| `Item-Baru-Salah` | 305 · Item Baru · isian wajib kosong | mode=baru, keadaan=salah | kemasan: karung |
| `Item-Ubah` | 305 · Ubah Item | mode=ubah, keadaan=awal | judul: Ubah Item; labelSimpan: Simpan Perubahan; nama: Konsentrat; kemasan: karung; ketKemasan: 1 karung = 50 kg. Jumlah bisa diisi dalam karung.; supplier: CV Pakan Sejahtera |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  Mendaftarkan item tidak menambah stok. Stok bertambah lewat Pembelian.
  Nama item
  - [Input] input type=`text` id=`i-nama`
  - ⚠ _Pesan:_ Nama item wajib diisi.
  Kategori
  - [Tombol] {{kategori}}
  Kategori baru dibuat di web (Master Data).
  Satuan
  - [Input] input type=`text` id=`i-satuan`
  Kemasan
  - [Input] input type=`text` placeholder=`karung` id=`i-kemasan`
  Isi kemasan
  - [Input] input type=`text` inputmode=`decimal` placeholder=`50` id=`i-isi`
  - ⚠ _Pesan:_ Isi per kemasan wajib diisi bila satuan kemasan diisi.
  {{ketKemasan}}
  Supplier bawaan
  (opsional)
  - [Tombol] {{supplier}}
  Stok minimum
  - [Input] input type=`text` inputmode=`decimal` id=`i-min`
  Harga terakhir
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`i-harga`
  Harga terakhir
  Rp 6.000
  Harga terakhir mengikuti pembelian terbaru.
  Status
  - [Tombol] Aktif _(radio, aksi: pAktif)_
  - [Tombol] Nonaktif _(radio, aksi: pNon)_
  Kode internal
  {{kode}}
  - [Tombol] {{labelSimpan}}

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Item-Baru.dc.html`_

---
