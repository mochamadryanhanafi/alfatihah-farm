# 10 · AFMS-906 Kelola di Web

> **Halaman kanvas:** `kelola-web` · **Artboard:** 1 · **Komponen layar unik:** 1  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/14-mitra-web-keluar.md`](../rinci/14-mitra-web-keluar.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `KelolaWebScreen` | 1 | — | — |

## 10.1 `Kelola-Web` — AFMS-906 · Kelola di Web · daftar fitur web dan tautan

**Android:** `KelolaWebScreen` · `KelolaWebViewModel` · `KelolaWebUiState` · route `kelola_web`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Kelola-Web` | 906 · Kelola di Web · daftar fitur web dan tautan | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Kelola di Web**
  Fitur berikut tidak tersedia di aplikasi HP. Kelola lewat website AFMS.
  Master Data
  Data dasar seperti kandang, jenis pakan, dan kategori biaya.
  - [Tombol] Buka di browser
  User dan Hak Akses
  Tambah pengguna, atur peran, dan ubah hak akses.
  - [Tombol] Buka di browser
  Audit Trail
  Riwayat perubahan data beserta siapa yang mengubahnya.
  - [Tombol] Buka di browser
  Import Excel
  Unggah data massal dari file Excel atau CSV.
  - [Tombol] Buka di browser
  Tutup Periode
  Kunci transaksi pada periode yang sudah selesai.
  - [Tombol] Buka di browser
  Template Dokumen
  Atur format nota, invoice, kwitansi, dan surat jalan.
  - [Tombol] Buka di browser
  Pengaturan Sistem
  Pengaturan umum aplikasi dan integrasi.
  - [Tombol] Buka di browser
  Tombol hanya tampil untuk peran yang diizinkan. Tautan dibuka di browser.

_File referensi: `prototype-src/Kelola-Web.dc.html`_

---
