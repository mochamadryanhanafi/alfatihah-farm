# 17 · AFMS-104 · 105 Ternak Masuk

> **Halaman kanvas:** `ternak-masuk` · **Artboard:** 7 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/03-ternak-data-timbang.md`](../rinci/03-ternak-data-timbang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `TernakMasukScreen` | 3 | — | ya |
| `CatatTernakMasukScreen` | 4 | — | — |

## 17.1 `Ternak-Masuk` — AFMS-104 · Layar pertama · chip bisa dicoba (Play)

**Android:** `TernakMasukScreen` · `TernakMasukViewModel` · `TernakMasukUiState` · route `ternak_masuk`  
**Parameter/varian yang didukung prototipe:** `periode` ∈ {hari, minggu, bulan, tahun}; `peran` ∈ {farm-manager, abk, finance, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Ternak-Masuk-Layar` | 104 · Layar pertama · chip bisa dicoba (Play) | periode=bulan | nJumlah: 11 ekor; nTotal: 302,5 kg; nRata: 27,5 kg; supplierUtama: UD Berkah Ternak (8 ekor); keterangan: Menampilkan 7 dari 11 ternak; slot4: laporan |
| `Ternak-Masuk` | 104 · Seluruh isi | — | (sama dengan varian pertama) |
| `Ternak-Masuk-Kosong` | 104 · Periode kosong | periode=hari | nJumlah: 0 ekor; nTotal: 0 kg; nRata: 0 kg; supplierUtama: -; keterangan: Menampilkan 0 dari 0 ternak |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Ternak Masuk**
  - [Tombol] Filter
  - [Tombol] Hari Ini _(toggle/chip, aksi: pHari)_
  - [Tombol] Minggu Ini _(toggle/chip, aksi: pMinggu)_
  - [Tombol] Bulan Ini _(toggle/chip, aksi: pBulan)_
  - [Tombol] Tahun Ini _(toggle/chip, aksi: pTahun)_
  - [Tombol] Pilih Tanggal
- _Area:_ Ringkasan
  Jumlah Masuk
  {{nJumlah}}
  Total Bobot Awal
  {{nTotal}}
  Rata-rata
  {{nRata}}
  Supplier utama:
  {{supplierUtama}}
  - _Ulang:_ `{{ grup }} as g`
- **{{ g.judul }}**
  - _Ulang:_ `{{ g.items }} as it`
  - [Tombol] {{ it.eartag }} {{ it.bobot }} {{ it.jenis }} {{ it.asal }}
  {{ keterangan }}
  Belum ada ternak masuk pada periode ini
  Pilih periode lain, atau catat ternak yang baru datang.
  - [Tombol] Catat Ternak Masuk

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- FAB extended (52dp, kanan 16dp, di atas BottomNav) → `ExtendedFloatingActionButton`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Ternak-Masuk.dc.html`_

---

## 17.2 `Catat-Ternak-Masuk` — AFMS-105 · Awal · bisa dicoba (Play)

**Android:** `CatatTernakMasukScreen` · `CatatTernakMasukViewModel` · `CatatTernakMasukUiState` · route `catat_ternak_masuk`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {awal, terisi, salah, berhasil}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Catat-Ternak-Masuk` | 105 · Awal · bisa dicoba (Play) | — | pesanEartag: Eartag wajib diisi.; ras: Pilih ras; lahir: Pilih; labelSumber: Supplier; sumber: Pilih supplier; kandang: Pilih |
| `Catat-Ternak-Masuk-Terisi` | 105 · Terisi lengkap | keadaan=terisi | eartag: DMB-0174; ras: Garut; lahir: 20 Apr 2026; sumber: UD Berkah Ternak; bobot: 27,8; harga: 1.850.000 |
| `Catat-Ternak-Masuk-Salah` | 105 · Eartag kembar dan isian wajib kosong | keadaan=salah | eartag: DMB-0142; pesanEartag: Eartag sudah ada sebelumnya.; eartagTersimpan: DMB-0142 |
| `Catat-Ternak-Masuk-Berhasil` | 105 · Tersimpan: Catat Lagi atau Selesai | keadaan=berhasil | eartag: DMB-0174; ras: Garut; lahir: 20 Apr 2026; sumber: UD Berkah Ternak; bobot: 27,8; harga: 1.850.000 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Ternak Masuk**
- **Identitas**
  Eartag
  - [Input] input type=`text` placeholder=`Contoh: DMB-0174` id=`m-eartag`
  - [Tombol] Scan QR eartag
  - ⚠ _Pesan:_ {{pesanEartag}}
  Kelamin
  - [Tombol] Jantan _(radio, aksi: pJantan)_
  - [Tombol] Betina _(radio, aksi: pBetina)_
  - ⚠ _Pesan:_ Kelamin wajib dipilih.
  Ras
  (opsional)
  - [Tombol] {{ras}}
  Tanggal lahir
  - [Tombol] {{lahir}}
  Warna eartag
  - [Input] input type=`text` id=`m-warna`
  Foto
  (opsional)
  - [Tombol] Ambil atau pilih foto
- **Asal**
  Asal ternak
  - [Tombol] Pembelian _(radio, aksi: pBeli)_
  - [Tombol] Lahir di Farm _(radio, aksi: pLahirFarm)_
  - [Tombol] Titipan Mitra _(radio, aksi: pMitra)_
  {{labelSumber}}
  (opsional)
  - [Tombol] {{sumber}}
  Tanggal masuk
  - [Tombol] Hari ini
  Bobot awal
  - [Input] input type=`text` inputmode=`decimal` placeholder=`0,0` id=`m-bobot`
  kg
  - ⚠ _Pesan:_ Bobot awal wajib diisi.
  Harga beli
  (opsional)
  Rp
  - [Input] input type=`text` inputmode=`numeric` placeholder=`0` id=`m-harga`
- **Penempatan**
  Kandang
  - [Tombol] {{kandang}}
  Blok
  - [Tombol] {{blok}}
  - ⚠ _Pesan:_ Kandang wajib dipilih.
  - ⚠ _Pesan:_ K1 adalah blok karantina. Ternak ini langsung tercatat sedang dikarantina.
  Kondisi
  - [Tombol] {{kondisi}}
  Catatan
  (opsional)
  - [Input] textarea id=`m-catatan`
  - [Tombol] Simpan
- _Sheet/Dialog:_ **alertdialog**
- **Ternak {{eartagTersimpan}} tersimpan**
  Catat lagi akan mempertahankan tanggal, supplier, dan kandang.
  - [Tombol] Selesai _(aksi: tutup)_
  - [Tombol] Catat Lagi _(aksi: lagi)_

### Aturan & pesan (terdeteksi dari prototipe)

- Eartag sudah ada sebelumnya.

### Padanan Jetpack Compose

- Konfirmasi → `AlertDialog`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Catat-Ternak-Masuk.dc.html`_

---
