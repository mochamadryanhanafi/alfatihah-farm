# 38 · AFMS-801 · 802 Laporan

> **Halaman kanvas:** `laporan` · **Artboard:** 14 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/12-tugas-laporan.md`](../rinci/12-tugas-laporan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `LaporanScreen` | 6 | farm-manager, finance, management | ya |
| `TampilanLaporanScreen` | 8 | — | — |

## 38.1 `Laporan` — AFMS-801 · Pusat Laporan · cari, periode, dan kelompok bisa dicoba (Play)

**Android:** `LaporanScreen` · `LaporanViewModel` · `LaporanUiState` · route `laporan`  
**Parameter/varian yang didukung prototipe:** `kelompok` ∈ {semua, ternak, operasional, potong, jual, mitra, kontrol}; `contoh` ∈ {none, piutang, kosong}; `peran` ∈ {farm-manager, finance, management, super-admin}  
**Bottom Nav:** tampil — tab aktif `laporan`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Laporan-Layar` | 801 · Pusat Laporan · cari, periode, dan kelompok bisa dicoba (Play) | kelompok=semua, contoh=none, peran=farm-manager | periodeLabel: 1–13 Nov 2026; hitung: 43 laporan tersedia untuk Anda |
| `Laporan-Cari` | 801 · Hasil cari "piutang" | kelompok=semua, contoh=piutang, peran=farm-manager | q: piutang; kelompok: 1 item (Penjualan & Keuangan); hitung: 1 laporan cocok |
| `Laporan-Nihil` | 801 · Cari tanpa hasil | kelompok=semua, contoh=kosong, peran=farm-manager | q: pajak; hitung: 0 laporan cocok |
| `Laporan-Manajemen` | 801 · CEO / Management · kelompok Kontrol (ada Audit Trail) | kelompok=kontrol, contoh=none, peran=management | kelompok: 1 item (Kontrol); hitung: 2 laporan cocok |
| `Laporan-Kelompok` | 801 · Finance · kelompok Penjualan & Keuangan | kelompok=jual, contoh=none, peran=finance | kelompok: 1 item (Penjualan & Keuangan); hitung: 10 laporan cocok |
| `Laporan` | 801 · Daftar utuh · Farm Manager (43 laporan, tanpa Audit Trail) | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- **▸ Laporan**
  - [Input] input type=`text` placeholder=`Cari laporan, mis. piutang, bobot, mitra` aria-label=`Cari laporan`
  Periode aktif
  {{periodeLabel}}
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Berlaku untuk laporan yang Anda buka berikutnya.
- **Terakhir Dibuka**
  - _Ulang:_ `{{ terakhir }} as t`
  - [Tombol] {{ t.nama }}
  - _Ulang:_ `{{ kelompokChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ kelompok }} as k`
- **{{ k.nama }}**
  {{ k.jumlah }} laporan
  - _Ulang:_ `{{ k.laporan }} as l`
  - [Tombol] {{ l.judul }} {{ l.ket }}
  {{hitung}}
  Tidak ada laporan yang cocok
  Coba kata lain, misalnya piutang, bobot, atau mitra.

### Aturan & pesan (terdeteksi dari prototipe)

- Bobot awal dan akhir periode, kenaikan, dan ADG per ternak.
- Semua catatan timbang: bobot, selisih, ADG, dan sesi.
- Jumlah sistem dibanding hitung fisik dan selisihnya.
- Karkas pada periode: ternak asal, bobot, dan status.
- Stok yang sudah atau segera kedaluwarsa.
- Piutang belum lunas menurut umur: 1–30, 31–60, 61–90 hari.
- Angka sistem, klaim mitra, selisih, dan nominal disepakati.
- Laporan Selisih (Variance)
- Selisih angka sistem dan hasil fisik beserta penyelesaiannya.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const DATA = [
      ['ternak', 'Ternak', [
        ['Laporan Populasi Ternak', 'Posisi stok per kandang: awal, masuk, mutasi, keluar, akhir.'],
        ['Laporan Populasi per Blok', 'Posisi stok per blok dari catatan mutasi.'],
        ['Laporan Ternak Masuk', 'Ternak masuk beserta asal, supplier, dan bobot awal.'],
        ['Laporan Ternak Keluar', 'Terjual, dipotong, dan mati beserta bobot terakhir.'],
        ['Laporan Kematian Ternak', 'Kematian per kandang, penyebab, dan estimasi kerugian.'],
        ['Laporan Bobot & Pertumbuhan', 'Bobot awal dan akhir periode, kenaikan, dan ADG per ternak.'],
        ['Laporan Log Penimbangan', 'Semua catatan timbang: bobot, selisih, ADG, dan sesi.'],
        ['Perbandingan Sesi Timbang', 'Bobot tiga sesi timbang terakhir per ternak.'],
        ['Laporan Kesehatan Ternak', 'Catatan kesehatan: penyakit, tindakan, obat, petugas.'],
        ['Laporan Treatment', 'Sesi treatment: suntik, obat, vitamin, cukur, potong kuku.'],
        ['Laporan Karantina', 'Episode karantina: asal, tanggal mulai dan selesai.']
      ]],
      ['operasional', 'Operasional', [
        ['Laporan Kandang', 'Kapasitas, populasi, utilisasi, sakit, karantina, kematian.'],
        ['Laporan Mutasi Kandang', 'Mutasi antar kandang: asal, tujuan, jumlah, dan status.'],
        ['Laporan Serah Terima Shift', 'Jumlah sistem dibanding hitung fisik dan selisihnya.'],
        ['Laporan Pakan', 'Pembelian dan pemakaian pakan per item dan kandang.'],
        ['Laporan Performa Tim Kandang', 'Tugas, ketepatan waktu, dan aktivitas per ABK.'],
        ['Laporan Gaji Tim Kandang', 'Slip gaji: pokok, insentif, lembur, potongan, total.'],
        ['Laporan Kartu Stok Pakan', 'Stok awal, masuk, terpakai, dan sisa per item per hari.'],
    // … dipotong, lihat prototipe
```
```js
const PERIODE = { hari: ['Hari Ini', '13 Nov 2026'], minggu: ['Minggu Ini', '9–13 Nov 2026'], bulan: ['Bulan Ini', '1–13 Nov 2026'], tahun: ['Tahun Ini', '1 Jan–13 Nov 2026'] }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Laporan.dc.html`_

---

## 38.2 `Tampilan-Laporan` — AFMS-802 · Laporan Invoice · periode, saring, dan Bagikan bisa dicoba (Play)

**Android:** `TampilanLaporanScreen` · `TampilanLaporanViewModel` · `TampilanLaporanUiState` · route `tampilan_laporan/{laporanId}`  
**Parameter/varian yang didukung prototipe:** `laporan` ∈ {invoice, timbang}; `periode` ∈ {hari, minggu, bulan}; `status` ∈ {none, all, draft, issued, partial, paid, overdue, cancelled}; `lapisan` ∈ {none, saring, bagikan}; `ekspor` ∈ {ya, tidak}; `arah` ∈ {tegak, lanskap}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tampilan-Laporan-Layar` | 802 · Laporan Invoice · periode, saring, dan Bagikan bisa dicoba (Play) | laporan=invoice, periode=bulan, status=none, ekspor=ya, ara… | judul: Laporan Invoice; periodeLabel: 1–13 Nov 2026; labelSaring: Saring laporan; statusLabel: Semua; kpiKolom: repeat(2, minmax(0, 1fr)); kepala0: No. Invoice |
| `Tampilan-Laporan` | 802 · Laporan Invoice · utuh | — | (sama dengan varian pertama) |
| `Tampilan-Laporan-Saring` | 802 · Lembar Saring Laporan | laporan=invoice, periode=bulan, status=issued, lapisan=sari… | labelSaring: Saring laporan, satu saringan aktif; statusLabel: Belum Lunas; baris: 3 item (); total: 11 item (Rp 10.200.000, Rp 0, Rp 0); hitung: 3 baris data; bagiBaris: 3 baris |
| `Tampilan-Laporan-Tersaring` | 802 · Saringan aktif · Status Belum Lunas | laporan=invoice, periode=bulan, status=issued, ekspor=ya, a… | labelSaring: Saring laporan, satu saringan aktif; statusLabel: Belum Lunas; baris: 3 item (); total: 11 item (Rp 10.200.000, Rp 0, Rp 0); hitung: 3 baris data; bagiBaris: 3 baris |
| `Tampilan-Laporan-Bagikan` | 802 · Lembar Bagikan · PDF, Excel, CSV | laporan=invoice, periode=bulan, status=none, lapisan=bagika… | (sama dengan varian pertama) |
| `Tampilan-Laporan-Kosong` | 802 · Tidak ada data | laporan=invoice, periode=hari, status=none, ekspor=ya, arah… | periodeLabel: 13 Nov 2026; total: 11 item (Rp 0, Rp 0, Rp 0); hitung: 0 baris data; tglMulai: 13/11/2026; bagiBaris: 0 baris |
| `Tampilan-Laporan-Terpotong` | 802 · Lebih dari 500 baris (Laporan Log Penimbangan) | laporan=timbang, periode=bulan, status=none, ekspor=ya, ara… | judul: Laporan Log Penimbangan; periodeLabel: 1 Jan–13 Nov 2026; kpi: 4 item (Jumlah Penimbangan, Rata-rata Bobot, Total Selisih); potongTeks: Menampilkan 500 baris pertama dari 1.284 baris. Baris total…; kepala0: Tanggal; kepala: 15 item (Eartag, Animal ID, Kandang) |
| `Tampilan-Laporan-Lanskap` | 802 · Lanskap | laporan=invoice, periode=bulan, status=none, ekspor=ya, ara… | kpiKolom: repeat(5, minmax(0, 1fr)) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ {{judul}}**
  Periode {{periodeLabel}}
  - [Tombol] Bagikan laporan _(aksi: bukaBagikan)_
  - [Tombol] {{labelSaring}} _(aksi: bukaSaring)_
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - [Tombol] Hapus saringan status _(aksi: resetSaring)_
- _Area:_ Ringkasan
  - _Ulang:_ `{{ kpi }} as k`
  {{ k.label }}
  {{ k.nilai }}
  {{ k.sub }}
  - ⚠ _Pesan:_ {{potongTeks}}
  {{kepala0}}
  - _Ulang:_ `{{ kepala }} as h`
  {{ h.label }}
  - _Ulang:_ `{{ baris }} as b`
  {{ b.k }}
  - _Ulang:_ `{{ b.sel }} as s`
  {{ s.teks }}
  Total
  - _Ulang:_ `{{ total }} as s`
  {{ s.teks }}
  {{hitung}}
  Geser tabel ke samping untuk kolom lain. Putar layar untuk tampilan lebih lebar.
  Tidak ada data pada periode atau saringan ini
  Pilih periode lain atau ubah saringan.
  - [Tombol] Bagikan _(aksi: bukaBagikan)_
- _Area:_ Saring laporan
- **Saring Laporan**
  - [Tombol] Tutup _(aksi: tutup)_
  Tanggal Mulai
  {{tglMulai}}
  Tanggal Akhir
  {{tglAkhir}}
  - _Ulang:_ `{{ pilihan }} as p`
  {{ p.label }}
  - [Tombol] {{ p.nilai }}
  Status
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  Bawaan: hanya invoice terbit. Draft dan batal muncul lewat pilihan status.
  - [Tombol] Reset Filter _(aksi: resetSaring)_
  - [Tombol] Tampilkan _(aksi: tutup)_
- _Area:_ Bagikan laporan
- **Bagikan Laporan**
  - [Tombol] Tutup _(aksi: tutup)_
  {{judul}} · {{periodeLabel}} · {{bagiBaris}}
  - _Ulang:_ `{{ format }} as f`
  - [Tombol] {{ f.kode }} {{ f.nama }} {{ f.ket }} _(aksi: f.pilih)_

### Aturan & pesan (terdeteksi dari prototipe)

- Siap dibaca dan dicetak. Maksimal

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const PERIODE = { hari: ['Hari Ini', '13 Nov 2026', '13/11/2026', '13/11/2026'], minggu: ['Minggu Ini', '9–13 Nov 2026', '09/11/2026', '13/11/2026'], bulan: ['Bulan Ini', '1–13 Nov 2026', '01/11/2026', '13/11/2026'], tahun: ['Tahun Ini', '1 Jan–13 Nov 2026', '01/01/2026', '13/11/2026'], semua: ['Semua', '', '', ''] }
```
```js
const NAMA_STATUS = { none: 'Semua', all: 'Semua (termasuk draft & batal)', draft: 'Draft', issued: 'Belum Lunas', partial: 'Dibayar Sebagian', paid: 'Lunas', overdue: 'Jatuh Tempo', cancelled: 'Dibatalkan' }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)
- Swipe kartu → `SwipeToDismissBox` (aksi tersembunyi)

_File referensi: `prototype-src/Tampilan-Laporan.dc.html`_

---
