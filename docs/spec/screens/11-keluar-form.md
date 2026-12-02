# 11 · AFMS-115 Catat Ternak Keluar

> **Halaman kanvas:** `keluar-form` · **Artboard:** 2 · **Komponen layar unik:** 1  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/14-mitra-web-keluar.md`](../rinci/14-mitra-web-keluar.md) (AFMS-115) · [`rinci/04-ternak-kesehatan-keluar.md`](../rinci/04-ternak-kesehatan-keluar.md) (AFMS-114, konteks). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KeluarFormScreen` | 2 | — | — |

## 11.1 `Keluar-Form` — AFMS-115 · Catat Ternak Keluar · form utuh

**Android:** `KeluarFormScreen` · `KeluarFormViewModel` · `KeluarFormUiState` · route `keluar_form`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, salah}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Keluar-Form` | 115 · Catat Ternak Keluar · form utuh | — | eartag: ALF-0091 · Kandang 2; galat: Ada isian wajib yang belum lengkap. Periksa ternak yang dip… |
| `Keluar-Form-Salah` | 115 · Catat Ternak Keluar · isian wajib belum lengkap | keadaan=salah | eartag: Pilih ternak |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ Catat Ternak Keluar**
  Untuk ternak yang keluar dari farm karena hibah, pindah farm, atau alasan lain. Penjualan dan pemotongan dicatat dari modulnya sendiri.
  Ternak (eartag)
  *
  - [Tombol] {{eartag}}
  - ⚠ _Pesan:_ Pilih ternak yang akan dicatat keluar.
  Jenis keluar
  *
  - [Tombol] Hibah _(radio)_
  - [Tombol] Pindah farm _(radio)_
  - [Tombol] Lainnya _(radio)_
  Tanggal keluar
  - [Tombol] 18 Nov 2026
  Bobot saat keluar (kg)
  (opsional)
  - [Input] input type=`text` inputmode=`decimal` placeholder=`mis. 42,5` id=`k-bobot`
  Tujuan
  (opsional)
  - [Input] input type=`text` placeholder=`mis. Yayasan Dompet Peduli` id=`k-tujuan`
  Catatan
  (opsional)
  - [Input] textarea placeholder=`Alasan atau keterangan tambahan` id=`k-catatan`
  - ⚠ _Pesan:_ {{galat}}
  - [Tombol] Simpan Ternak Keluar

### Aturan & pesan (terdeteksi dari prototipe)

- Ada isian wajib yang belum lengkap. Periksa ternak yang dipilih.

### Padanan Jetpack Compose

- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Keluar-Form.dc.html`_

---
