# 16 · AFMS-101 · 102 · 103 Ternak

> **Halaman kanvas:** `ternak` · **Artboard:** 18 · **Komponen layar unik:** 4  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/03-ternak-data-timbang.md`](../rinci/03-ternak-data-timbang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `DaftarTernakScreen` | 5 | abk, farm-manager | ya |
| `FilterTernakSheet` | 1 | — | — |
| `DetailTernakScreen` | 8 | farm-manager, finance | — |
| `UbahTernakScreen` | 4 | — | — |

## 16.1 `Daftar-Ternak` — Layar pertama · cari dan chip bisa dicoba (Play)

**Android:** `DaftarTernakScreen` · `DaftarTernakViewModel` · `DaftarTernakUiState` · route `daftar_ternak`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, finance, super-admin}; `keadaan` ∈ {normal, memuat}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Daftar-Ternak-Layar` | Layar pertama · cari dan chip bisa dicoba (Play) | peran=farm-manager | saring: 0; labelSaring: Filter; keteranganJumlah: Menampilkan 8 dari 120 ternak; slot4: laporan |
| `Daftar-Ternak` | Seluruh isi · Farm Manager | — | (sama dengan varian pertama) |
| `Daftar-Ternak-ABK` | ABK · tanpa tombol Ternak Masuk | peran=abk | slot4: tugas |
| `Daftar-Ternak-Kosong` | Pencarian tidak ditemukan | peran=farm-manager, cari=DMB-09 | q: DMB-09; keteranganJumlah: 0 ternak ditemukan |
| `Daftar-Ternak-Memuat` | Memuat (kerangka abu-abu) | peran=farm-manager, keadaan=memuat | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Master Data Ternak**
  - [Tombol] {{labelSaring}}
  - [Input] input type=`text` placeholder=`Cari eartag…` aria-label=`Cari eartag`
  - [Tombol] Hapus pencarian _(aksi: hapusCari)_
  - [Tombol] Aktif _(toggle/chip, aksi: pilihAktif)_
  - [Tombol] Semua _(toggle/chip, aksi: pilihSemua)_
- _Area:_ Ringkasan
  Sakit
  4
  Dikarantina
  6
  Total Bobot
  3.962 kg
  - _Ulang:_ `{{ daftar }} as it`
  - [Tombol] {{ it.eartag }} {{ it.status }} {{ it.jenis }} {{ it.lokasi }} {{ it.bobot }} {{ it.kondisi }} Karantina
  {{ keteranganJumlah }}
  Ternak tidak ditemukan
  Tidak ada eartag yang cocok dengan “{{q}}”. Periksa kembali atau ubah status dan filter.
  - [Tombol] Hapus pencarian _(aksi: hapusCari)_
  - [Tombol] Ternak Masuk

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const STATUS = {
      'Aktif': ['#ECFDF5', '#047857'],
      'Mati': ['#FEF2F2', '#B91C1C'],
      'Terjual Hidup': ['#F3F4F6', '#374151']
    }
```
```js
const KONDISI = {
      'Sakit': ['#FEF2F2', '#B91C1C'],
      'Lemah': ['#FFFBEB', '#B45309'],
      'Menyusui': ['#F0F9FF', '#0369A1'],
      'Sapih': ['#F0F9FF', '#0369A1'],
      'Adaptasi Ternak Baru': ['#F0F9FF', '#0369A1']
    }
```

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Skeleton/placeholder saat memuat → `Modifier.shimmer` (abu-abu #EEF0F3)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Daftar-Ternak.dc.html`_

---

## 16.2 `Filter-Ternak` — Sheet Filter · 2 filter dipilih

**Android:** `FilterTernakSheet` — sheet milik `DaftarTernakScreen` (state `sheet` di `DaftarTernakUiState`; tanpa rute).  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Filter-Ternak` | Sheet Filter · 2 filter dipilih | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- _Sheet/Dialog:_ **dialog**
- **▸ Filter**
  - [Tombol] Tutup
  Kandang
  - [Tombol] Kandang 2
  Blok
  - [Tombol] Semua blok
  Kelamin
  - [Tombol] Semua _(toggle/chip)_
  - [Tombol] Jantan _(toggle/chip)_
  - [Tombol] Betina _(toggle/chip)_
  Ras
  - [Tombol] Semua ras
  Supplier
  - [Tombol] Semua supplier
  Kondisi
  - [Tombol] Sehat _(toggle/chip)_
  - [Tombol] Sakit _(toggle/chip)_
  - [Tombol] Lemah _(toggle/chip)_
  - [Tombol] Menyusui _(toggle/chip)_
  - [Tombol] Sapih _(toggle/chip)_
  - [Tombol] Adaptasi Ternak Baru _(toggle/chip)_
  Dikarantina
  - [Tombol] Semua _(toggle/chip)_
  - [Tombol] Ya _(toggle/chip)_
  - [Tombol] Tidak _(toggle/chip)_
  - [Tombol] Reset
  - [Tombol] Terapkan (2)

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)

_File referensi: `prototype-src/Filter-Ternak.dc.html`_

---

## 16.3 `Detail-Ternak` — Tab Ringkasan · tab bisa dicoba (Play)

**Android:** `DetailTernakScreen` · `DetailTernakViewModel` · `DetailTernakUiState` · route `detail_ternak/{id}`  
**Parameter/varian yang didukung prototipe:** `tab` ∈ {ringkasan, bobot, kesehatan, mutasi, dokumen}; `peran` ∈ {farm-manager, abk, finance, super-admin}; `keadaan` ∈ {aktif, keluar}; `lapisan` ∈ {none, menu}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Detail-Ternak` | Tab Ringkasan · tab bisa dicoba (Play) | — | eartag: DMB-0142; status: Aktif; bobotTerakhir: 38,5 kg; ketBobot: ditimbang 10 Nov 2026; kenaikan: +10,3 kg; ketKenaikan: 151 g/hari |
| `Detail-Ternak-Bobot` | Tab Bobot | tab=bobot, peran=farm-manager | (sama dengan varian pertama) |
| `Detail-Ternak-Kesehatan` | Tab Kesehatan | tab=kesehatan, peran=farm-manager | (sama dengan varian pertama) |
| `Detail-Ternak-Mutasi` | Tab Mutasi | tab=mutasi, peran=farm-manager | (sama dengan varian pertama) |
| `Detail-Ternak-Dokumen` | Tab Dokumen · kosong | tab=dokumen, peran=farm-manager | (sama dengan varian pertama) |
| `Detail-Ternak-Finance` | Role Finance · ada rupiah, tanpa tombol aksi | tab=ringkasan, peran=finance | identitas: 10 item (Ras, Kelamin, Tanggal lahir) |
| `Detail-Ternak-Keluar` | Ternak sudah keluar | tab=ringkasan, peran=farm-manager, keadaan=keluar | eartag: DMB-0098; status: Mati; bobotTerakhir: 26,4 kg; ketBobot: ditimbang 29 Okt 2026; kenaikan: +1,2 kg; ketKenaikan: 21 g/hari |
| `Detail-Ternak-Menu` | Menu ⋮ Tindakan Lain | tab=ringkasan, peran=farm-manager, lapisan=menu | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Detail Ternak**
  - [Tombol] Tindakan lain _(aksi: bukaMenu)_
  - ⚠ _Pesan:_ Sudah keluar: Mati 10 Nov 2026 · Penyebab: kembung
  {{eartag}}
  Jantan · Garut
  {{status}}
- _Area:_ Ringkasan angka
  Bobot Terakhir
  {{bobotTerakhir}}
  {{ketBobot}}
  Kenaikan Bobot
  {{kenaikan}}
  {{ketKenaikan}}
  Kandang
  {{kandang}}
  {{ketKandang}}
  Akumulasi Biaya
  Rp 2.310.000
  termasuk harga beli
  - [Tombol] Ringkasan _(tab, aksi: keRingkasan)_
  - [Tombol] Bobot _(tab, aksi: keBobot)_
  - [Tombol] Kesehatan _(tab, aksi: keKesehatan)_
  - [Tombol] Mutasi _(tab, aksi: keMutasi)_
  - [Tombol] Dokumen _(tab, aksi: keDokumen)_
  - _Ulang:_ `{{ identitas }} as r`
  {{ r.label }}
  {{ r.nilai }}
  Pertumbuhan bobot (kg)
  Bobot awal
  28,2 kg
  Bobot terakhir
  38,5 kg
  Total kenaikan
  +10,3 kg
  Rata-rata
  151 g/hari
- **Riwayat Bobot**
  - _Ulang:_ `{{ riwayatBobot }} as r`
  - [Tombol] {{ r.tanggal }} {{ r.ket }} {{ r.bobot }} {{ r.selisih }}
  - _Ulang:_ `{{ riwayatSehat }} as r`
  - [Tombol] {{ r.judul }} {{ r.isi }} {{ r.ket }}
  Ternak ini belum pernah dikarantina.
  - _Ulang:_ `{{ riwayatMutasi }} as r`
  {{ r.judul }}
  {{ r.tanggal }}
  {{ r.isi }}
  Belum ada dokumen
  Dokumen yang terkait ternak ini akan muncul di sini.
  - [Tombol] Timbang
  - [Tombol] Kesehatan
  - [Tombol] Mutasi
- _Sheet/Dialog:_ **dialog**
- **Tindakan Lain**
  - [Tombol] Tutup _(aksi: tutupMenu)_
  - [Tombol] Ubah Data
  - [Tombol] Catat Kematian

### Padanan Jetpack Compose

- Tab → `TabRow`/`PrimaryScrollableTabRow` + `HorizontalPager` (opsional)
- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Detail-Ternak.dc.html`_

---

## 16.4 `Ubah-Ternak` — AFMS-103 · Layar pertama · bisa dicoba (Play)

**Android:** `UbahTernakScreen` · `UbahTernakViewModel` · `UbahTernakUiState` · route `ubah_ternak/{id}`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, salah, batal}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Ubah-Ternak` | 103 · Layar pertama · bisa dicoba (Play) | — | eartag: DMB-0142; eartagAsli: DMB-0142; pesanEartag: Eartag sudah ada sebelumnya.; harga: 1.850.000 |
| `Ubah-Ternak-Penuh` | 103 · Seluruh isi | keadaan=awal | (sama dengan varian pertama) |
| `Ubah-Ternak-Salah` | 103 · Eartag sudah dipakai | keadaan=salah | eartag: DMB-0143 |
| `Ubah-Ternak-Batal` | 103 · Buang perubahan | keadaan=batal | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup _(aksi: tutup)_
- **▸ Ubah Ternak**
  Kandang, blok, status, dan bobot tidak diubah di sini. Gunakan Mutasi, Kesehatan, atau Penimbangan.
- **Identitas**
  Eartag
  - [Input] input type=`text` id=`u-eartag`
  - ⚠ _Pesan:_ {{pesanEartag}}
  Kelamin
  - [Tombol] Jantan _(radio, aksi: pJantan)_
  - [Tombol] Betina _(radio, aksi: pBetina)_
  Ras
  (opsional)
  - [Tombol] Garut
  Tanggal lahir
  - [Tombol] 14 Mar 2026
  Warna eartag
  - [Input] input type=`text` id=`u-warna`
  Foto
  (opsional)
  - [Tombol] Ambil atau pilih foto
- **Asal**
  Asal ternak
  - [Tombol] Pembelian _(radio, aksi: pBeli)_
  - [Tombol] Lahir di Farm _(radio, aksi: pLahirFarm)_
  - [Tombol] Titipan Mitra _(radio, aksi: pMitra)_
  Supplier
  (opsional)
  - [Tombol] UD Berkah Ternak
  Tanggal masuk
  - [Tombol] 3 Sep 2026
  Bobot awal
  28,2 kg
  Bobot awal berubah lewat Penimbangan, bukan dari form ini.
  Harga beli
  (opsional)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`u-harga`
  ID induk
  (opsional)
  - [Tombol] Cari eartag induk
  Dipilih dari ternak betina yang sudah terdaftar.
- **Catatan**
  Catatan
  (opsional)
  - [Input] textarea id=`u-catatan`
  - [Tombol] Simpan Perubahan
  - ⚠ _Pesan:_ Data ternak diperbarui.
- _Sheet/Dialog:_ **alertdialog**
- **Buang perubahan?**
  Perubahan pada data {{eartagAsli}} belum disimpan dan akan hilang.
  - [Tombol] Batal _(aksi: lanjut)_
  - [Tombol] Buang _(aksi: buang)_

### Aturan & pesan (terdeteksi dari prototipe)

- Eartag sudah ada sebelumnya.

### Data konstan prototipe (pemetaan status/enum/contoh)

```js
const ASLI = 'DMB-0142';
    const eartag = (s.eartag ?? (keadaan === 'salah' ? 'DMB-0143' : ASLI))
```

### Padanan Jetpack Compose

- Konfirmasi → `AlertDialog`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Ubah-Ternak.dc.html`_

---
