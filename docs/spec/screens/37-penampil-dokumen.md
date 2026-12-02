# 37 · AFMS-015 Penampil Dokumen

> **Halaman kanvas:** `penampil-dokumen` · **Artboard:** 8 · **Komponen layar unik:** 1  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/01-umum-auth.md`](../rinci/01-umum-auth.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `PenampilDokumenScreen` | 8 | — | — |

## 37.1 `Penampil-Dokumen` — AFMS-015 · Invoice · perbesar dan Unduh bisa dicoba (Play)

**Android:** `PenampilDokumenScreen` · `PenampilDokumenViewModel` · `PenampilDokumenUiState` · route `penampil_dokumen/{jenis}/{id}`  
**Parameter/varian yang didukung prototipe:** `dokumen` ∈ {invoice, nota-timbang, kwitansi, surat-jalan}; `keadaan` ∈ {tampil, memuat, gagal, tersimpan}; `zoom` ∈ {satu, besar}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Penampil-Dokumen` | 015 · Invoice · perbesar dan Unduh bisa dicoba (Play) | — | judul: Invoice INV-2026-10-0019; berkas: Invoice-INV-2026-10-0019.pdf; nHalaman: 1; pudar: 1 |
| `Penampil-Dokumen-Zoom` | 015 · Diperbesar 150% | dokumen=invoice, keadaan=tampil, zoom=besar | (sama dengan varian pertama) |
| `Penampil-Dokumen-Tersimpan` | 015 · Setelah Unduh | dokumen=invoice, keadaan=tersimpan, zoom=satu | (sama dengan varian pertama) |
| `Penampil-Dokumen-Memuat` | 015 · Memuat | dokumen=invoice, keadaan=memuat, zoom=satu | pudar: 0.45 |
| `Penampil-Dokumen-Gagal` | 015 · Gagal dimuat | dokumen=invoice, keadaan=gagal, zoom=satu | pudar: 0.45 |
| `Penampil-Dokumen-Nota` | 015 · Nota timbang | dokumen=nota-timbang, keadaan=tampil, zoom=satu | judul: Nota Timbang NT-2026-10-0019; berkas: Nota-Timbang-NT-2026-10-0019.pdf |
| `Penampil-Dokumen-Kwitansi` | 015 · Kwitansi lunas | dokumen=kwitansi, keadaan=tampil, zoom=satu | judul: Kwitansi KW-2026-11-0002; berkas: Kwitansi-KW-2026-11-0002.pdf |
| `Penampil-Dokumen-Surat-Jalan` | 015 · Surat jalan · dua halaman | dokumen=surat-jalan, keadaan=tampil, zoom=satu | judul: Surat Jalan SJ-2026-10-0015; berkas: Surat-Jalan-SJ-2026-10-0015.pdf; halaman: 2 item (); nHalaman: 2 |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Tutup
- **▸ {{judul}}**
  {{berkas}}
  - [Tombol] Unduh _(aksi: unduh)_
  - [Tombol] Bagikan
  - _Ulang:_ `{{ halaman }} as h`
  Logo
  Alfatihah Farm
  Alamat dan kontak perusahaan
  {{ h.kop }}
  {{ h.nomor }}
  - _Ulang:_ `{{ h.meta }} as m`
  {{ m.label }}
  {{ m.nilai }}
  {{ h.k1 }}
  {{ h.k2 }}
  {{ h.k3 }}
  {{ h.k4 }}
  - _Ulang:_ `{{ h.baris }} as b`
  {{ b.a }}
  {{ b.b }}
  {{ b.c }}
  {{ b.d }}
  - _Ulang:_ `{{ h.ringkas }} as r`
  {{ r.label }}
  {{ r.nilai }}
  {{ h.catatan }}
  {{ h.cap }}
  Hormat kami,
  Sarah Wulandari
  - ⚠ _Pesan:_ Menyiapkan dokumen…
  PDF sedang dibuat di server. Biasanya selesai dalam beberapa detik.
  - ⚠ _Pesan:_ Dokumen tidak bisa dimuat
  Periksa koneksi internet, lalu coba lagi. Data transaksi Anda tidak berubah.
  - [Tombol] Coba Lagi _(aksi: cobaLagi)_
  - ⚠ _Pesan:_ Tersimpan di perangkat: {{berkas}}
  Halaman 1 dari {{nHalaman}}
  - [Tombol] Perkecil _(aksi: kecil)_
  {{persen}}
  - [Tombol] Perbesar _(aksi: besar)_
  - [Tombol] Unduh _(aksi: unduh)_
  - [Tombol] Bagikan

### Aturan & pesan (terdeteksi dari prototipe)

- Dibuat otomatis saat sales order SO-2026-10-0019 di-submit.

### Padanan Jetpack Compose

- Skeleton/placeholder saat memuat → `Modifier.shimmer` (abu-abu #EEF0F3)
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Penampil-Dokumen.dc.html`_

---
