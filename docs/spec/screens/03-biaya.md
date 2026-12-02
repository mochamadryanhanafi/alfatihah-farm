# 03 · AFMS-601 · 602 Biaya

> **Halaman kanvas:** `biaya` · **Artboard:** 17 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/11-keuangan.md`](../rinci/11-keuangan.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `BiayaScreen` | 10 | finance, management | ya |
| `FormBiayaScreen` | 7 | — | — |

## 3.1 `Biaya` — AFMS-601 · Biaya · kelompok, status, cari, dan kartu bisa dicoba (Play)

**Android:** `BiayaScreen` · `BiayaViewModel` · `BiayaUiState` · route `biaya`  
**Parameter/varian yang didukung prototipe:** `kelompok` ∈ {semua, purchase, feed, medical, slaughter, transport, labor, operational}; `status` ∈ {semua, posted, void}; `peran` ∈ {finance, management, super-admin}; `keadaan` ∈ {normal, tersimpan, kosong}; `lapisan` ∈ {none, manual, sistem, void, saring}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Biaya-Layar` | 601 · Biaya · kelompok, status, cari, dan kartu bisa dicoba (Play) | kelompok=semua, status=semua, peran=finance, keadaan=normal | vTotal: Rp 43.350.000; vBaris: 24; hitung: Menampilkan 14 dari 24; rKode: BIAYA-2026-11-0024; rStatus: Posted; rNominal: Rp 2.650.000 |
| `Biaya-Kelompok` | 601 · Kelompok Operasional dipilih | kelompok=operational, status=semua, peran=finance, keadaan=… | vTotal: Rp 3.420.000; vBaris: 4; daftar: 4 item (BIAYA-2026-11-0022, BIAYA-2026-11-0019, BIAYA-2026-…; hitung: Menampilkan 4 dari 4 |
| `Biaya-Rincian-Manual` | 601 · Rincian biaya manual · bisa diubah | kelompok=semua, status=semua, peran=finance, keadaan=normal… | rKode: BIAYA-2026-11-0022; rNominal: Rp 1.840.000 |
| `Biaya-Rincian-Sistem` | 601 · Rincian biaya dari sistem · hanya baca | kelompok=semua, status=semua, peran=finance, keadaan=normal… | rKode: BIAYA-2026-11-0021; rNominal: Rp 8.000.000; rSumber: feed-tx-48 |
| `Biaya-Rincian-Void` | 601 · Status Void · rincian biaya void | kelompok=semua, status=void, peran=finance, keadaan=normal,… | vTotal: Rp 0; vBaris: 1; daftar: 1 item (BIAYA-2026-11-0015); hitung: Menampilkan 1 dari 1; rKode: BIAYA-2026-11-0015; rStatus: Void |
| `Biaya-Saring` | 601 · Lembar Saring Biaya | kelompok=semua, status=semua, peran=finance, keadaan=normal… | (sama dengan varian pertama) |
| `Biaya-Management` | 601 · CEO / Management · tanpa Catat Biaya | kelompok=semua, status=semua, peran=management, keadaan=nor… | (sama dengan varian pertama) |
| `Biaya-Tersimpan` | 601 · Setelah Posting Biaya | kelompok=semua, status=semua, peran=finance, keadaan=tersim… | vTotal: Rp 43.625.000; vBaris: 25; daftar: 15 item (BIAYA-2026-11-0025, BIAYA-2026-11-0024, BIAYA-2026…; hitung: Menampilkan 15 dari 25; rKode: BIAYA-2026-11-0025; rNominal: Rp 275.000 |
| `Biaya-Kosong` | 601 · Tidak ada hasil | kelompok=semua, status=semua, peran=finance, keadaan=kosong | vTotal: Rp 0; vBaris: 0; q: genset; hitung: Menampilkan 0 dari 0 |
| `Biaya` | 601 · Biaya · daftar utuh | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Biaya**
  - [Tombol] Saring kategori, kandang, dan supplier _(aksi: bukaSaring)_
  - _Ulang:_ `{{ periodeChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip)_
  - ⚠ _Pesan:_ Biaya BIAYA-2026-11-0025 sebesar Rp 275.000 berhasil diposting.
- _Area:_ Ringkasan
  Total Biaya (posted, sesuai saringan)
  {{vTotal}}
  {{vBaris}} baris termasuk void · 1–13 Nov 2026
- **Per Kelompok Biaya**
  - _Ulang:_ `{{ kelompok }} as g`
  - [Tombol] {{ g.nama }} {{ g.total }} {{ g.jumlah }} transaksi · {{ g.persen }}% _(toggle/chip, aksi: g.ganti)_
  - [Input] input type=`text` placeholder=`Cari nomor, keterangan, atau eartag…` aria-label=`Cari nomor, keterangan, atau eartag`
  - _Ulang:_ `{{ statusChip }} as c`
  - [Tombol] {{ c.nama }} _(toggle/chip, aksi: c.ganti)_
  - _Ulang:_ `{{ daftar }} as b`
  - [Tombol] {{ b.kategori }} {{ b.nominal }} {{ b.kode }} · {{ b.tanggal }} {{ b.ket }} Void: {{ b.alasan }} {{ b.alokasi }} {{ b.sumber }} {{ b.status }} _(aksi: b.buka)_
  {{hitung}}
  Biaya bertanda Sistem dibuat otomatis oleh modul lain dan hanya dapat dikoreksi dari transaksi sumbernya. Biaya pada periode yang sudah ditutup hanya dapat dikoreksi melalui Adjustment di web.
  Belum ada biaya sesuai saringan
  Ubah kata pencarian, kelompok, atau status.
  - [Tombol] Catat Biaya
- _Area:_ Rincian biaya
- **Rincian Biaya**
  - [Tombol] Tutup _(aksi: tutup)_
  {{rKode}}
  {{rStatus}}
  {{rNominal}}
  - _Ulang:_ `{{ rBaris }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Void: {{rAlasan}}. Biaya ini tidak lagi dihitung dalam laporan.
  Biaya ini dibuat otomatis oleh sistem ({{rSumber}}) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.
  - [Tombol] Ubah Biaya
  Void biaya dilakukan di web.
- _Area:_ Saring biaya
- **Saring Biaya**
  - [Tombol] Tutup _(aksi: tutup)_
  - _Ulang:_ `{{ saringan }} as p`
  {{ p.label }}
  - [Tombol] {{ p.nilai }}
  - [Tombol] Reset _(aksi: tutup)_
  - [Tombol] Terapkan _(aksi: tutup)_

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const GRUP = { purchase: 'Pembelian Ternak', feed: 'Pakan', medical: 'Obat & Vaksin', slaughter: 'Pemotongan', transport: 'Transport', labor: 'Tenaga Kerja/ABK', operational: 'Operasional', other: 'Lainnya' }
```
```js
const SISA = { jumlah: 10, total: 18910000 }
```
```js
const CONTOH = { manual: P + '22', sistem: P + '21', void: P + '15' }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Biaya.dc.html`_

---

## 3.2 `Form-Biaya` — AFMS-602 · Catat Biaya · kategori dan nominal bisa dicoba (Play)

**Android:** `FormBiayaScreen` · `FormBiayaViewModel` · `FormBiayaUiState` · route `form_biaya?biayaId=`  
**Parameter/varian yang didukung prototipe:** `mode` ∈ {baru, ubah}; `keadaan` ∈ {awal, terisi, salah, eartag, tutup}; `lapisan` ∈ {none, kategori}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Form-Biaya-Layar` | 602 · Catat Biaya · kategori dan nominal bisa dicoba (Play) | mode=baru, keadaan=awal | judul: Catat Biaya; tanggal: 13 Nov 2026; kategori: Pilih kategori; kandang: Tidak dialokasikan; labelSimpan: Posting Biaya |
| `Form-Biaya` | 602 · Catat Biaya · terisi, utuh | — | kategori: Operasional Kandang (Operasional); ket: Sekam 10 karung; kandang: Kandang 2 |
| `Form-Biaya-Kategori` | 602 · Lembar Kategori Biaya | mode=baru, keadaan=terisi, lapisan=kategori | kategori: Operasional Kandang (Operasional); ket: Sekam 10 karung; kandang: Kandang 2 |
| `Form-Biaya-Salah` | 602 · Isian wajib belum lengkap | mode=baru, keadaan=salah | (sama dengan varian pertama) |
| `Form-Biaya-Eartag` | 602 · Eartag tidak ditemukan (ditolak server) | mode=baru, keadaan=eartag | galat: Ternak dengan eartag "DMB-9999" tidak ditemukan.; kategori: Operasional Kandang (Operasional); ket: Sekam 10 karung; eartag: DMB-9999 |
| `Form-Biaya-Tutup` | 602 · Periode sudah ditutup (ditolak server) | mode=baru, keadaan=tutup | galat: Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dap…; tanggal: 28 Okt 2026; kategori: Operasional Kandang (Operasional); ket: Sekam 10 karung; kandang: Kandang 2 |
| `Form-Biaya-Ubah` | 602 · Ubah Biaya | mode=ubah, keadaan=terisi | judul: Ubah Biaya; tanggal: 11 Nov 2026; kategori: Listrik & Air (Operasional); nominal: 1.840.000; ket: Tagihan listrik Oktober; labelSimpan: Simpan Perubahan |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  BIAYA-2026-11-0022
  - ⚠ _Pesan:_ {{galat}}
  Untuk biaya manual. Biaya pakan, kesehatan, pemotongan, dan pembelian ternak diposting otomatis oleh modulnya.
- **Data Biaya**
  Tanggal
  - [Tombol] {{tanggal}}
  Harus berada di periode yang masih terbuka.
  Kategori biaya
  - [Tombol] {{kategori}} _(aksi: bukaKategori)_
  - ⚠ _Pesan:_ Kategori biaya wajib dipilih.
  Nominal
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`b-nominal`
  - ⚠ _Pesan:_ Nominal wajib diisi dan lebih dari 0.
  Supplier / vendor
  (opsional)
  - [Tombol] Tidak ada
  Keterangan
  (opsional)
  - [Input] input type=`text` id=`b-ket`
- **Alokasi Biaya (opsional)**
  Semakin spesifik, semakin akurat profit per kandang, mitra, dan produk.
  Kandang
  - [Tombol] {{kandang}}
  Ternak (eartag)
  - [Input] input type=`text` placeholder=`mis. DMB-0142` id=`b-eartag`
  - ⚠ _Pesan:_ Ternak dengan eartag ini tidak ditemukan.
  Kandang dan mitra ternak terisi otomatis bila dikosongkan.
  Mitra
  - [Tombol] Bukan biaya mitra
  Biaya mitra (non-pembelian) menjadi potongan default settlement.
  Produk
  - [Tombol] Tidak dialokasikan
  - [Tombol] {{labelSimpan}}
- _Area:_ Pilih kategori biaya
- **Kategori Biaya**
  - [Tombol] Tutup _(aksi: tutup)_
  - _Ulang:_ `{{ pilihanKategori }} as k`
  - [Tombol] {{ k.nama }} {{ k.kelompok }} _(radio, aksi: k.ganti)_

### Aturan & pesan (terdeteksi dari prototipe)

- Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.
- Ternak dengan eartag "DMB-9999" tidak ditemukan.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const KATEGORI = [
      ['Pakan', 'Pakan'], ['Gaji ABK / Karyawan', 'Tenaga Kerja/ABK'], ['Obat-obatan', 'Obat & Vaksin'], ['Vaksin', 'Obat & Vaksin'],
      ['Listrik & Air', 'Operasional'], ['Maintenance', 'Operasional'], ['Operasional Kandang', 'Operasional'], ['Lain-lain', 'Lainnya'],
      ['Pembelian Ternak', 'Pembelian Ternak'], ['Jasa Pemotongan', 'Pemotongan'], ['Packaging', 'Pemotongan'], ['Transportasi', 'Transport']
    ]
```

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Form-Biaya.dc.html`_

---
