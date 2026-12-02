# 09 · AFMS-711 · 712 Gaji Tim Kandang

> **Halaman kanvas:** `gaji` · **Artboard:** 2 · **Komponen layar unik:** 2  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/13-tim-kandang.md`](../rinci/13-tim-kandang.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `GajiScreen` | 1 | — | ya |
| `GajiDetailScreen` | 1 | — | — |

## 9.1 `Gaji-Layar` — AFMS-711 · Gaji Tim Kandang · daftar per periode (Play)

**Android:** `GajiScreen` · `GajiViewModel` · `GajiUiState` · route `gaji`  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `none`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Gaji-Layar` | 711 · Gaji Tim Kandang · daftar per periode (Play) | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Gaji Tim Kandang**
  Oktober
  November
  Semua
  Draft
  Disetujui
  Dibayar
- _Area:_ Total gaji periode ini
  Total gaji periode ini
  Rp 14.350.000
  4 ABK · 2 disetujui · 1 dibayar
  Agus Setiawan
  Dibayar
  Oktober 2026 · skor 86
  Rp 3.850.000
  Rina Wati
  Disetujui
  Oktober 2026 · skor 78
  Rp 3.200.000
  Joko Prasetyo
  Draft
  Oktober 2026 · skor 88
  Rp 3.300.000
  Dimas Hartono
  Draft
  Oktober 2026 · skor 74
  Rp 4.000.000
  Angka contoh. Pembuatan gaji per bulan tetap dilakukan di website.

_File referensi: `prototype-src/Gaji-Layar.dc.html`_

---

## 9.2 `Gaji-Detail` — AFMS-712 · Detail Gaji · rincian dan persetujuan

**Android:** `GajiDetailScreen` · `GajiDetailViewModel` · `GajiDetailUiState` · route `gaji_detail/{id}`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Gaji-Detail` | 712 · Detail Gaji · rincian dan persetujuan | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Agus Setiawan**
  Gaji Oktober 2026 · Dibayar
- _Area:_ Total diterima
  Total diterima
  Rp 3.850.000
  Dibayar 3 Nov 2026 · transfer · skor performa 86
- **Rincian**
  Gaji pokok
  Rp 2.400.000
  Insentif
  Rp 600.000
  Lembur
  Rp 900.000
  Bonus performa
  Rp 0
  Potongan
  − Rp 50.000
- **Persetujuan dan pembayaran**
  Disetujui oleh Pak Dian · 2 Nov 2026
  Dibayar oleh Bu Sarah · 3 Nov 2026 · metode transfer
  - [Tombol] Slip PDF
  - [Tombol] Sudah dibayar
  Tombol Setujui dan Bayar hanya tampil untuk peran dengan izin kelola gaji. Angka contoh.

_File referensi: `prototype-src/Gaji-Detail.dc.html`_

---
