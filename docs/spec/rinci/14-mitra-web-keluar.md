# 14 · Mitra, Kelola di Web, Catat Ternak Keluar

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`04-mitra`](../screens/04-mitra.md) · [`10-kelola-web`](../screens/10-kelola-web.md) · [`11-keluar-form`](../screens/11-keluar-form.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-605** Mitra · **AFMS-606** Detail Mitra (tab Ternak / Kontrak / Ledger) · **AFMS-906** Kelola di Web · **AFMS-115** Catat Ternak Keluar.

Ukuran dalam `dp`/`sp` dari artboard 390 × 844, dibaca langsung dari `../prototype-src/`. Token: `../DESIGN.md`. Pola bersama layar daftar: `03-ternak-data-timbang.md` §Pola bersama.

## Aturan umum

1. Ketiga modul ini hanya punya 1–2 artboard per layar. Keadaan yang tidak digambar memakai **desain pelengkap `15-desain-pelengkap.md`** (kode `P-NN`) — agent tidak mengarang teks sendiri.
2. Catatan kaki “Angka contoh.” adalah catatan desainer — jangan ditampilkan. Kalimat “Hanya baca. …” **ditampilkan** (itu penjelasan batas fitur untuk pengguna, lihat `../SCOPE-MOBILE-VS-WEB.md`).
3. Warna di luar token: garis kartu saldo `#F3C4CE` → pakai `PrimaryBorderSoft` (`#EBC3CC`); tombol `Buka di browser` bergaris `#D1D5DB` → `AfmsButton(Secondary)` baku.

---

## AFMS-605 · Mitra

- Artboard: `Mitra-Layar` (normal), `Mitra-Kosong`. Props: `keadaan` = `normal|kosong`. `MitraScreen`, rute `mitra`. Izin `partner.view`.
- **Hanya baca untuk semua peran**: tanpa FAB, tanpa tombol tulis. Tambah mitra, kontrak, klaim, settlement dikerjakan di web.
- App bar: kembali + `Mitra` (20/28 600). Bottom nav tampil: `aktif=modul`, `tengah=none`, `slot4=laporan`.

Susunan (padding `12 16 120`, gap 12):

1. **Strip ringkasan 3 kolom** (sel padding `10 4`, label 11/14 `#4B5563`, pemisah `#EEF0F3`): `Jumlah mitra` 3 (16/22 Bold) · `Ternak di stok` 107 (16/22 Bold) · **`Kewajiban`** `Rp 59.950.000` (14/22 Bold `#99394E`).
2. **Kolom cari** h44: placeholder `Cari nama mitra atau PIC…`.
3. **Kartu mitra** (jarak 8; padding `12 14`, gap 4; ketuk → AFMS-606): baris 1 nama 15/20 600 + lencana status (h24 r12, titik 6); baris 2 `PIC {pic} · {skema}` 13/18 `#4B5563` (`PIC Hadi · Bagi hasil`, `PIC Dimas · Titip ternak`); baris 3 kiri ringkasan ternak 13/18 `#4B5563` (`42 ekor aktif · Kandang 2`, `Tanpa ternak aktif`) · kanan **kewajiban** 15/22 Bold `#1F2937` (`Rp 18.750.000`).
4. **Kosong**: `Belum ada mitra` / `Mitra ditambahkan dari website AFMS. Di HP, daftar ini hanya untuk dibaca.` (strip & kolom cari disembunyikan).

| Status mitra | Latar | Teks |
|---|---|---|
| Aktif | `#ECFDF5` | `#047857` |
| Lunas | `#F3F4F6` | `#374151` |

**Nilai rupiah kewajiban** (kolom strip, angka kanan kartu, kartu saldo, seluruh tab Ledger): prototipe mencatat *“Kewajiban ke mitra belum tentu tampil untuk semua peran”*. *Default: tampil hanya bila `can("finance.view")`; tanpa izin itu kolom `Kewajiban`, angka kanan kartu, kartu `Saldo kewajiban`, dan tab `Ledger` tidak dirender dan tidak ada di DTO UI.* Farm Manager (mock: `partner.view` tanpa `finance.view`) dengan demikian melihat mitra, ternak, dan kontrak tanpa rupiah — konfirmasikan ke produk (`../README.md` §Pertanyaan terbuka).

*Tidak digambar di prototipe*: memuat, hasil cari kosong, galat.

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-606 · Detail Mitra

- Artboard: `Mitra-Detail` (tab Ternak), `Mitra-Kontrak`, `Mitra-Ledger`. **Satu** `MitraDetailScreen`, rute `mitra_detail/{id}`, tab di `MitraDetailUiState.tab`. Hanya baca.
- App bar dua baris: nama mitra (20/26 600 pada tab Ternak; 18/24 pada tab lain — pakai **18/24** di semua tab) / `Bagi hasil · PIC Hadi` 12/16 `#4B5563` (`{skema} · PIC {pic}`). Di bawahnya **tab pil** (h36 r18, gap 6, padding `0 16 10`; `contentDescription` grup `Bagian mitra`): `Ternak` · `Kontrak` · `Ledger`.
- **Bottom nav tampil di ketiga tab** (`aktif=modul`, `tengah=none`) — pengecualian dari pola detail, mengikuti artboard.

### Tab Ternak

Susunan (padding `12 16 32`, gap 12):

1. **Grid 2 × 2 “Posisi mitra”** (gap 8; sel padding `12 14`, label 12/16 `#4B5563`, nilai 20/26 Bold): `Masih di stok` `42 ekor` · `Mati` `1 ekor` · `Total bobot` `3.240 kg` · **`Saldo kewajiban`** `Rp 18.750.000` — sel terakhir latar `#FDF5F7`, garis `PrimaryBorderSoft`, label `#99394E`, nilai 17/24 Bold `#99394E`.
2. Header seksi **`TERNAK AKTIF`** (13/18 600 uppercase ls 0,06 em).
3. **Kartu ternak** (jarak 8; padding `12 14`, gap 4): baris 1 eartag 15/20 600 (`DMB-0142`) + kandang kanan 13/18 `#4B5563`; baris 2 `Masuk 2 Sep 2026 · bobot terakhir 78,4 kg` 13/18 `#4B5563`. Eartag → AFMS-102 Detail Ternak bila `can("livestock.view")` (tautan silang baku, `../NAVIGATION.md` §4).
4. Catatan kaki 12/16 `#6B7280` rata tengah: `Hanya baca. Tambah mitra, kontrak, klaim, dan settlement tetap dikerjakan di website.`

### Tab Kontrak

1. **Kartu kontrak** (jarak 12; padding `12 14`, gap 6): baris 1 nomor 15/20 600 (`KTR-2026-0007`) + lencana status; baris 2 `Bagi hasil 60 : 40 · 1 Sep – 31 Des 2026` 13/18 `#4B5563`; baris 3 `Ternak: 42 ekor · Kandang 2` / `Ternak: 30 ekor (semua sudah keluar)`.
2. Catatan kaki: `Hanya baca. Kontrak baru dan perubahan klaim dilakukan di website.`

| Status kontrak | Latar | Teks |
|---|---|---|
| Aktif | `#ECFDF5` | `#047857` |
| Selesai | `#F3F4F6` | `#374151` |

Nomor kontrak berformat `KTR-YYYY-NNNN` (tanpa bulan — berbeda dari dokumen lain; tampilkan apa adanya dari server). Artboard menulis rentang dengan spasi di sekitar tanda pisah (`1 Sep – 31 Des 2026`) dan singkatan `Ags`; **yang berlaku tetap format baku** `../DESIGN.md` §4: `1 Sep–31 Des 2026`, Agustus = `Agt`.

### Tab Ledger (hanya dengan izin melihat nilai kewajiban)

1. **Kartu saldo** (padding 14, latar `#FDF5F7`, garis `PrimaryBorderSoft`, gap 2): `Saldo kewajiban saat ini` 12/16 `#99394E` · **`Rp 18.750.000`** 26/32 Bold `#99394E` · `Dari 3 transaksi terakhir` 13/18 `#4B5563`.
2. Header seksi **`MUTASI`**; satu kartu berisi baris (padding `10 14`, pemisah `#EEF0F3`): baris 1 (14/20 600, rata kiri-kanan) uraian + nominal bertanda; baris 2 `2 Nov 2026 · saldo Rp 18.750.000` 12/16 `#4B5563`.
3. Catatan kaki: `Hanya baca. Settlement dan pembayaran dilakukan di website.`

| Mutasi | Tanda & warna | Contoh |
|---|---|---|
| menambah kewajiban | `+ Rp …` **merah** `#B91C1C` | `Bagi hasil siklus Oktober` `+ Rp 4.200.000` · `Pembelian ternak tambahan` `+ Rp 6.000.000` |
| mengurangi kewajiban | `− Rp …` **hijau** `#047857` (minus U+2212) | `Pembayaran sebagian` `− Rp 3.000.000` |

Warna mengikuti sudut pandang farm (kewajiban bertambah = merah). Arah dan saldo berjalan **dari server**; klien tidak menjumlah.

*Tidak digambar di prototipe*: memuat, galat, tab kosong (tanpa ternak aktif / tanpa kontrak / tanpa mutasi), paging mutasi.

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-906 · Kelola di Web

- Artboard: `Kelola-Web`. `KelolaWebScreen`, rute `kelola_web`. Dibuka dari baris **Kelola di Web** di Akun (AFMS-901) — baris itu **tidak tampil untuk ABK**.
- App bar: kembali + `Kelola di Web`. Tanpa bottom nav.

Susunan (padding `12 16 32`, gap 12):

1. Pengantar 14/20 `#4B5563`: `Fitur berikut tidak tersedia di aplikasi HP. Kelola lewat website AFMS.`
2. **Tujuh kartu** (padding `12 14`, r14, gap 8): judul 15/20 600 · keterangan 13/18 `#4B5563` · tombol `Buka di browser` (artboard h40 r12, 14/20 600 — beri area sentuh ≥ 44):

   | Judul | Keterangan |
   |---|---|
   | `Master Data` | `Data dasar seperti kandang, jenis pakan, dan kategori biaya.` |
   | `User dan Hak Akses` | `Tambah pengguna, atur peran, dan ubah hak akses.` |
   | `Audit Trail` | `Riwayat perubahan data beserta siapa yang mengubahnya.` |
   | `Import Excel` | `Unggah data massal dari file Excel atau CSV.` |
   | `Tutup Periode` | `Kunci transaksi pada periode yang sudah selesai.` |
   | `Template Dokumen` | `Atur format nota, invoice, kwitansi, dan surat jalan.` |
   | `Pengaturan Sistem` | `Pengaturan umum aplikasi dan integrasi.` |

3. Catatan kaki 12/16 `#6B7280` rata tengah: `Tombol hanya tampil untuk peran yang diizinkan. Tautan dibuka di browser.`

Aturan:
- `Buka di browser` membuka **browser eksternal** (`Intent.ACTION_VIEW` / Custom Tabs) ke halaman web terkait. **URL tiap kartu dari konfigurasi/server** — jangan di-hardcode; sesi web terpisah dari sesi aplikasi (jangan menyisipkan token ke URL).
- Kartu yang tidak diizinkan untuk peran pengguna: **tombolnya** tidak dirender (sesuai catatan kaki); daftar izin per kartu dari server. Perkiraan dari `../RBAC.md`: Master Data → `master.manage`; Tutup Periode → `period.manage`; Audit Trail → `management` / `super-admin`; sisanya belum terdefinisi → tanyakan.
- Layar statis: tidak ada memuat/kosong; bila daftar izin gagal dimuat, sembunyikan semua tombol dan tampilkan pola galat baku.

---

## AFMS-115 · Catat Ternak Keluar

- Artboard: `Keluar-Form` (terisi), `Keluar-Form-Salah`. Props: `keadaan` = `normal|salah`. `KeluarFormScreen`, rute `keluar_form`. Izin `exit.manage`.
- **Titik masuk tidak digambar di prototipe** → dilengkapi di `15-desain-pelengkap.md` §P-10: FAB `Catat Ternak Keluar` di AFMS-114 untuk `exit.manage` (penyesuaian dua kalimat di AFMS-114 menunggu persetujuan produk).
- App bar: ✕ `Tutup` + `Catat Ternak Keluar` (20/28 600). Tanpa bottom nav. Menutup dengan isian → dialog *Buang perubahan*.

Susunan (padding 16, jarak 16; label → field 6):

| # | Blok | Rincian |
|---|---|---|
| 1 | Pengantar | 13/18 `#4B5563`: `Untuk ternak yang keluar dari farm karena hibah, pindah farm, atau alasan lain. Penjualan dan pemotongan dicatat dari modulnya sendiri.` |
| 2 | `Ternak (eartag)` **\*** | pemilih h48 + chevron 20; kosong `Pilih ternak` (`#6B7280`); terisi `{eartag} · {kandang}` (`ALF-0091 · Kandang 2`). Galat: garis 2 dp `#B91C1C` + `Pilih ternak yang akan dicatat keluar.` |
| 3 | `Jenis keluar` **\*** | kontrol segmen 3 butir (wadah `#EEF0F3` r12 padding 4; butir h40 r9, 13/18): **`Hibah`** (bawaan) · `Pindah farm` · `Lainnya` |
| 4 | `Tanggal keluar` | pemilih tanggal; bawaan hari ini (`18 Nov 2026`) |
| 5 | `Bobot saat keluar (kg)` `(opsional)` | field desimal (`parseDecimalInput`: koma atau titik), placeholder `mis. 42,5` |
| 6 | `Tujuan` `(opsional)` | field teks, placeholder `mis. Yayasan Dompet Peduli` |
| 7 | `Catatan` `(opsional)` | textarea, placeholder `Alasan atau keterangan tambahan` |
| 8 | Banner galat | hanya saat validasi gagal: r12, padding `10 12`, latar `#FEF2F2`, garis `#FECACA`, teks 13/18 `#1F2937`, `role=alert`: `Ada isian wajib yang belum lengkap. Periksa ternak yang dipilih.` |

**Bilah aksi bawah**: tombol primer penuh h48 `Simpan Ternak Keluar`.

Aturan:
- Validasi saat simpan: `Ternak` wajib (pesan di field **dan** banner di bawah form); `Jenis keluar` selalu punya nilai bawaan.
- Hanya ternak berstatus aktif di farm yang dapat dipilih; daftar dari server. Penjualan, pemotongan, dan kematian **bukan** jenis di form ini — ketiganya tercatat otomatis dari modulnya.
- Simpan = aksi berdampak (mengubah status ternak menjadi keluar): kunci tombol, `Idempotency-Key`, muat ulang. Nomor `KELUAR-…` dibuat server.
- Awalan eartag pada contoh (`ALF-`) berbeda dari contoh lain (`DMB-`) — keduanya data contoh; pola eartag dari server.

*Tidak digambar di prototipe*: sheet pilih ternak (pakai pola cari eartag + daftar radio), sukses simpan (default: AFMS-116 Rincian Ternak Keluar untuk catatan baru), galat server, dialog konfirmasi sebelum simpan.

**Dilengkapi di `15-desain-pelengkap.md` §P-02, P-03, P-10** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.
