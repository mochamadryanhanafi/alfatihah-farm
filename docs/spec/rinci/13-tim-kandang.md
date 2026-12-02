# 13 · Tim Kandang — Data ABK, Form Tugas, Perpindahan, Performa, Gaji

> **Paket gabungan AFMS Mobile.** Dokumen ini = rincian visual, validasi, dan navigasi per ID layar. Daftar varian/state (= daftar `@Preview` & test wajib) dan copy hasil ekstraksi: [`05-abk`](../screens/05-abk.md) · [`06-tugas`](../screens/06-tugas.md) · [`07-perpindahan`](../screens/07-perpindahan.md) · [`08-performa`](../screens/08-performa.md) · [`09-gaji`](../screens/09-gaji.md). Nama Composable & rute: `../NAVIGATION.md` §7. Bila berbeda dengan `../prototype-src/`, **prototipe yang benar**.

Cakupan: **AFMS-701** Data ABK · **AFMS-702** Detail ABK (tab Tugas / Perpindahan / Gaji) · **AFMS-703** Tambah / Ubah ABK · **AFMS-706** Buat / Ubah Tugas · **AFMS-707** Perpindahan ABK · **AFMS-708** Catat Perpindahan · **AFMS-709** Performa ABK (daftar + varian “Performa Saya”) · **AFMS-710** Detail Performa · **AFMS-711** Gaji Tim Kandang · **AFMS-712** Detail Gaji.
AFMS-704 Tugas dan AFMS-705 Detail Tugas ada di `12-tugas-laporan.md`.

Ukuran dalam `dp`/`sp` dari artboard 390 × 844, dibaca langsung dari `../prototype-src/`. Token: `../DESIGN.md`. Pola bersama layar daftar (skeleton, tarik-untuk-segarkan, paging, galat): `03-ternak-data-timbang.md` §Pola bersama.

## Aturan umum modul

1. **Artboard modul ini tipis** — kebanyakan layar hanya punya 1–2 artboard dan isinya statis. Keadaan yang **tidak digambar** (memuat, galat jaringan, hasil cari kosong, sukses simpan, galat server) memakai pola baku `../DESIGN.md` §8 dan `StatusScreen`; **teks dan tampilannya diambil dari desain pelengkap `15-desain-pelengkap.md`** (kode `P-NN`), bukan dikarang sendiri oleh agent. Tiap bagian di bawah menutup dengan daftar *Tidak digambar di prototipe* + kode pelengkapnya.
2. **Izin** (nilai mock di `../RBAC.md` §2; sumber kebenaran tetap server):

   | Kebutuhan | Izin | Peran mock yang punya |
   |---|---|---|
   | Melihat Data ABK & Perpindahan | `employee.view` | farm-manager, abk, finance, super-admin |
   | Tambah/ubah ABK, catat perpindahan | `employee.manage` | farm-manager, super-admin |
   | Melihat Performa | `performance.view` | farm-manager, abk, finance, super-admin |
   | Catatan manajer & nilai tambahan | `performance.manage` | farm-manager, super-admin |
   | Melihat Gaji, tab Gaji, seksi Gaji di form | `payroll.view` | farm-manager, finance, super-admin |
   | Setujui / Bayar gaji | `payroll.manage` | finance, super-admin |
   | Buat/ubah tugas | `task.manage` | lihat `../README.md` §Pertanyaan terbuka no. 3 |

   Prototipe menulis `peran = manajer | staff`; `manajer` = pengguna dengan izin kelola di atas. Jangan membandingkan nama peran.
3. **ABK tidak pernah melihat rupiah**: tab Gaji, menu Gaji Tim Kandang, dan seksi Gaji di form ABK tidak dirender tanpa `payroll.view` (bukan sekadar disembunyikan dengan alpha — field-nya juga tidak boleh ada di DTO UI).
4. **Bottom nav** pada layar daftar modul ini: `aktif=modul`, **`tengah=none`** (tanpa tombol Aksi di tengah), `slot4=laporan`. Detail dan form tanpa bottom nav (pengecualian: lihat AFMS-702).
5. **Warna di luar token** yang muncul di artboard modul ini dan penyelesaiannya:

   | Di artboard | Dipakai di | Yang berlaku |
   |---|---|---|
   | Lencana `Disetujui` `#EFF6FF` / `#1D4ED8` | Gaji | nada **info** (`#F0F9FF` / `#0369A1`) — biru di luar palet tidak ditambahkan |
   | Tombol sekunder bergaris `#D1D5DB`, teks `#374151` | `Ganti foto`, `Slip PDF` | `AfmsButton(Secondary)` baku (garis `#8A92A0`, teks `#1F2937`) |
   | Latar avatar inisial | Data ABK, Detail ABK, form | palet avatar di bawah (`AfmsPalette.Avatar*`) |

   Palet avatar inisial (latar / teks), dipilih stabil dari id ABK: `#E0E7FF` / `#3730A3` · `#FCE7F3` / `#9D174D` · `#E0F2FE` / `#075985`; ABK **nonaktif** selalu `#F3F4F6` / `#4B5563`.
6. Catatan kaki berbunyi “Angka contoh.” / “Angka dan tanggal contoh.” / “Angka dan waktu contoh.” adalah **catatan desainer — jangan ditampilkan** di aplikasi. Kalimat lain di catatan kaki yang menjelaskan aturan ke pengguna tetap ditampilkan (ditandai per layar).

---

## AFMS-701 · Data ABK

- Artboard: `ABK-Layar` (normal), `ABK-Kosong`. Komponen: `ABK-Layar` → `AbkScreen`, rute `abk`.
- Props: `keadaan` = `normal|kosong`; `peran` = `manajer|staff`.
- App bar: kembali + judul `Data ABK` (20/28 600); padding bawah kepala 12. Bottom nav tampil (aturan umum no. 4).

Susunan (padding `12 16 120`, gap 12):

1. **Strip ringkasan 3 kolom** (satu kartu r14, garis `#E5E7EB`, pemisah kolom `#EEF0F3`; sel padding `10 4`, rata tengah; label 11/14 `#4B5563`, nilai 16/22 Bold): `ABK aktif` 3 · `Terhubung akun login` 2 · `Nonaktif` 1.
2. **Kolom cari** h44 r12 garis `#8A92A0`, ikon cari 20 `#4B5563` di kiri (padding kiri 42), teks 15/20. Placeholder `Cari nama ABK atau jabatan…`, `contentDescription` `Cari nama ABK atau jabatan`. Debounce 300 ms.
3. **Kartu ABK** (jarak 8; seluruh kartu dapat diketuk → AFMS-702): padding `12 14`, r14, garis `#E5E7EB`, isi berjajar gap 12:
   - Avatar inisial 44 × 44 bulat, 14/20 600 (palet avatar).
   - Kolom teks (gap 2): baris 1 nama 15/20 600 + **lencana status** kanan (h24 r12, titik 6, 12/16 600); baris 2 jabatan 13/18 `#4B5563` (`ABK kandang`, `Tim cold storage`); baris 3 `{lokasi} · {shift}` 13/18 `#4B5563` (`Kandang 2 · Blok A1 · Shift Pagi`).
   - Chevron 20 `#4B5563`.
4. **Kosong** (ikon garis 48 `#6B7280`, rata tengah, strip & kolom cari disembunyikan): `Belum ada data ABK` (16/22 600) / `Tambahkan ABK untuk mulai menempatkan tim ke kandang dan shift.` (14/20 `#4B5563`, maks. 290).
5. **FAB** `Tambah ABK` (h52 r26, ikon + 22, kanan 16, 16 di atas bottom nav) → AFMS-703 mode tambah. Hanya bila `can("employee.manage")`.

| Status ABK | Latar | Teks |
|---|---|---|
| Aktif | `#ECFDF5` | `#047857` |
| Nonaktif | `#F3F4F6` | `#374151` |

Aturan: **gaji pokok tidak pernah tampil di daftar** (catatan prototipe AFMS-701). Pencarian mencocokkan nama atau jabatan.

*Tidak digambar di prototipe*: memuat, hasil cari kosong, galat. Kaki daftar `Menampilkan N dari M …` tidak ada di artboard — jangan ditambahkan.

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-702 · Detail ABK

- Artboard: `ABK-Detail` (tab Tugas), `ABK-Detail-Perpindahan`, `ABK-Detail-Gaji`. **Satu** `AbkDetailScreen`, rute `abk_detail/{id}`, tab di `AbkDetailUiState.tab`.
- App bar: kembali + judul = **nama ABK** (18/24–26 600); di bawahnya **tab pil** (h36 r18, gap 6, padding `0 16 10`): `Tugas` · `Perpindahan` · `Gaji`. Terpilih: garis `#B84A62`, latar `#FDF5F7`, teks `#99394E` 600; lainnya garis `#D1D5DB`, teks `#374151` 500.
- Tab **`Gaji` hanya dirender bila `can("payroll.view")`** — tanpa izin, baris tab hanya berisi dua butir (persis artboard `ABK-Detail` dan `ABK-Detail-Perpindahan`).
- **Bottom nav**: artboard menampilkannya hanya di tab Tugas; tab Perpindahan memakai bilah aksi bawah; tab Gaji tanpa keduanya. **Berlaku: Detail ABK tanpa bottom nav di semua tab** (pola layar detail), bilah aksi hanya di tab Perpindahan.

### Tab Tugas

Susunan (padding `12 16 32`, gap 12):

1. **Kartu profil** (padding `12 14`, r14, berjajar gap 12): avatar 52 × 52 (16/22 600) + kolom (gap 2): `ABK kandang · Shift Pagi` (13/18 `#4B5563`) · `Kandang 2 · Blok A1` (13/18 `#4B5563`) · `Terhubung akun login` (12/16 600 `#047857`; hanya bila akun terhubung).
2. **Grid 2 × 2 “Kinerja bulan ini”** (gap 8; tiap sel kartu padding `12 14`, label 12/16 `#4B5563`, nilai 20/26 Bold): `Tugas bulan ini` 18 · `Tugas selesai` 15 · `Tepat waktu` `13 dari 15` · **`Skor performa`** 86 — sel terakhir berlatar & bergaris `#ECFDF5`, label dan nilai `#047857`.
3. Header seksi **`TUGAS BULAN INI`** (13/18 600 uppercase ls 0,06 em `#4B5563`, margin atas 8).
4. **Kartu tugas** (jarak 8; padding `12 14`, gap 4): baris 1 judul 15/20 600 + lencana status; baris 2 13/18 `#4B5563`, contoh: `Kandang 2 · 12 Nov 2026 · selesai 07.10 · tepat waktu` · `Kandang 2 · 18 Nov 2026 · dimulai 08.00` · `Kandang 2 · tenggat 10 Nov 2026 · selesai 12 Nov 2026`. Kartu **Terlambat** bergaris `#FECACA`. Ketuk kartu → AFMS-705 (lencana & nada sama dengan tabel status di `12-tugas-laporan.md` §AFMS-704).
5. Catatan kaki 12/16 `#6B7280` rata tengah — di artboard: `Tab Gaji hanya tampil untuk peran dengan izin gaji. Perubahan data ABK dilakukan di website.` Kalimat pertama adalah catatan desainer (jangan ditampilkan); kalimat kedua lihat *Ambiguitas* di bawah.

### Tab Perpindahan

Susunan (padding `12 16 120`, gap 12):

1. **Kartu “Penempatan saat ini”** (padding 14, gap 2): label `Penempatan saat ini` 12/16 `#4B5563` · nilai `Kandang 2 · Blok A1 · Shift Pagi` 16/22 600 · `Sejak 17 Nov 2026` 13/18 `#4B5563`.
2. Header seksi **`RIWAYAT PERPINDAHAN`**.
3. **Kartu riwayat** (jarak 8; padding `12 14`, gap 6): baris 1 tanggal 13/18 `#4B5563` + pil jenis kanan (h24 r12, **tanpa titik**, latar `#F0F9FF`, teks `#0369A1`, 12/16 600: `Kandang`, `Blok`, `Shift`, `Kombinasi`, `Masuk`); baris 2 rute 14/20 `{asal} → {tujuan}` (panah `#6B7280`, format sama dengan AFMS-707); entri `Masuk` hanya satu nilai (`Kandang 2 · Blok A1 · Shift Pagi`); baris 3 alasan 13/18 `#4B5563` (`Rotasi kandang mingguan`, `Penempatan awal saat ABK didaftarkan`).
4. Catatan kaki: `Riwayat hanya bisa dibaca.` (tampilkan; buang “Angka dan tanggal contoh.”).
5. **Bilah aksi bawah** (latar putih, garis atas, padding `12 16 12` + inset): tombol primer penuh `Catat Perpindahan` → AFMS-708 dengan ABK terisi. Hanya bila `can("employee.manage")`.

### Tab Gaji (hanya `payroll.view`)

Susunan (padding `12 16 32`, gap 12):

1. **Kartu gaji terakhir** (padding 14, gap 2): `Gaji bulan ini (Oktober 2026)` 12/16 `#4B5563` · **`Rp 3.850.000`** 26/32 Bold · `Dibayar 3 Nov 2026 · skor performa 86` 13/18 `#4B5563`.
2. Header seksi **`RIWAYAT GAJI`**.
3. **Kartu periode** (jarak 8; padding `12 14`, gap 6; ketuk → AFMS-712): baris 1 `Oktober 2026` 15/20 600 + lencana status (dengan titik); baris 2 nominal 16/22 Bold; baris 3 13/18 `#4B5563`: `Skor 86 · slip tersedia` / `Belum disetujui · belum ada slip`.
4. Catatan kaki di artboard seluruhnya catatan desainer — jangan ditampilkan.

Status gaji: tabel di AFMS-711.

**Ambiguitas (diselesaikan di `15-desain-pelengkap.md` §P-06, menunggu persetujuan produk):** catatan kaki tab Tugas berbunyi “Perubahan data ABK dilakukan di website.”, sedangkan artboard `ABK-Form-Ubah` (AFMS-703) menggambar form ubah di HP dan layar detail **tidak punya tombol Ubah**. *Default: form ubah dibangun (rute `abk_form?abkId=`) tetapi tidak dipasang ke tombol mana pun; kalimat catatan kaki ditampilkan.*

*Tidak digambar di prototipe*: memuat, galat, tab kosong (ABK tanpa tugas / tanpa riwayat / tanpa gaji).

**Dilengkapi di `15-desain-pelengkap.md` §P-01, P-06** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-703 · Tambah / Ubah ABK

- Artboard: `ABK-Form` (tambah, 390 × 1400), `ABK-Form-Ubah`. Props: `mode` = `tambah|ubah`; `keadaan` = `normal|salah`. `AbkFormScreen`, rute `abk_form?abkId=`. Hanya `can("employee.manage")`.
- App bar: **✕** (`Tutup`) + judul `Tambah ABK` / `Ubah ABK` (20/28 600). Tanpa bottom nav. Menutup dengan isian → dialog *Buang perubahan*.

Susunan (padding 16, jarak antarblok 16; label → field 6):

| # | Blok | Rincian |
|---|---|---|
| 1 | Foto | avatar 64 × 64 bulat (18/24 600): tambah → latar `#F3F4F6`, isi `+`; ubah → inisial di atas warna avatar. Di kanannya (gap 12) tombol `Ganti foto` h44 r12 (sekunder, 14/20 500) |
| 2 | `Nama lengkap` **\*** | field teks h48, placeholder `Nama sesuai KTP`. Galat: garis 2 dp `#B91C1C` + `Nama wajib diisi.` (13/18 merah) |
| 3 | `Nomor telepon` | field `tel`, placeholder `08xx-xxxx-xxxx` |
| 4 | `Jabatan` | pemilih (h48 + chevron 20 `#4B5563`); kosong `Pilih jabatan` (`#6B7280`); contoh nilai `ABK kandang`, `Tim cold storage`. Sheet daftar radio (`../DESIGN.md` §7 Pemilihan); daftar dari server |
| 5 | `Tanggal masuk` | pemilih tanggal; kosong `Pilih tanggal`; nilai `2 Sep 2026` |
| 6 | `Status` | kontrol segmen 2 butir (wadah `#EEF0F3` r12 padding 4 gap 4; butir h40 r9, 14/20; terpilih latar putih, teks `#1F2937` 600; lainnya transparan, teks `#4B5563` 500): `Aktif` (bawaan) · `Nonaktif` |
| 7 | Kartu `Akun login` | padding `12 14`, r14: judul 15/20 500 + keterangan 12/16 `#4B5563` `Dibuat di website. ABK menerima undangan untuk mengatur kata sandi.`; kanan sakelar 44 × 26 (lintasan `#D1D5DB`, tombol putih 20). **Hanya penunjuk status** (hidup = akun sudah terhubung) — tidak dapat diubah dari HP |
| 8 | Seksi **`PENEMPATAN`** | label `Kandang · Blok · Shift`; kartu r14 padding `12 14` gap 8 berisi nilai 14/20 + keterangan 12/16 `#4B5563`. **Tambah**: latar putih, nilai `Belum ditempatkan`, keterangan `Penempatan hanya diisi saat tambah. Perubahan berikutnya lewat Perpindahan ABK.` **Ubah**: latar `#F3F4F6` (terkunci), nilai `Kandang 2 · Blok A1 · Shift Pagi`, keterangan `Penempatan diubah lewat Perpindahan ABK, bukan di form ini.` |
| 9 | Seksi **`GAJI`** + keterangan 400 `#6B7280` `(hanya peran dengan izin gaji)` | kartu r14 padding `12 14` gap 10, tiga baris label 13/18 `#374151` + nilai 15/20 `#6B7280`: `Gaji pokok` · `Insentif` · `Potongan`. Tambah: semua `Diisi setelah disimpan`. Ubah: `Rp 2.400.000` · `Rp 300.000` · `Rp 0`. **Hanya baca**; seluruh seksi tidak dirender tanpa `payroll.view` |
| 10 | `Catatan` `(opsional)` | textarea, placeholder `Misalnya: pengalaman sebelumnya, keahlian khusus` |

**Bilah aksi bawah**: tombol primer penuh h48 — `Simpan ABK` (tambah) / `Simpan Perubahan` (ubah).

Validasi (saat simpan): hanya **Nama lengkap** yang bertanda wajib dan punya pesan galat. Field lain tidak punya pesan di artboard → jangan mewajibkannya di klien; galat dari server ditampilkan sebagai banner merah di atas form.

*Tidak digambar di prototipe*: cara memilih penempatan saat tambah (kartu hanya menampilkan `Belum ditempatkan` — pemilih kandang/blok/shift tidak ada → `// TODO(design)`; sampai dikonfirmasi, penempatan pertama dicatat lewat AFMS-708), sheet jabatan, alur ganti foto (pakai pemilih foto sistem; unggah lewat HTTPS, bukan galeri publik), sukses simpan (default: kembali ke AFMS-701 dan muat ulang).

**Dilengkapi di `15-desain-pelengkap.md` §P-02, P-03, P-06** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-706 · Buat / Ubah Tugas

- Artboard: `Tugas-Form` (buat, 390 × 1000), `Tugas-Form-Ubah`. Props: `mode` = `tambah|ubah`. `TugasFormScreen`, rute `tugas_form?tugasId=`. Dibuka dari FAB `Buat Tugas` (AFMS-704) dan butir *ubah* menu ⋮ AFMS-705.
- App bar: ✕ `Tutup` + judul `Buat Tugas` / `Ubah Tugas`. Tanpa bottom nav.

Susunan (padding 16, jarak 16):

| # | Blok | Rincian |
|---|---|---|
| 1 | Sumber pekerjaan | kontrol segmen 2 butir (h40 r9; `contentDescription` grup `Sumber pekerjaan`): **`Dari Master Tugas`** (bawaan) · `Tulis sendiri` |
| 2 | `Jobdesk` **\*** | *Dari Master Tugas*: pemilih, kosong `Pilih jobdesk`, contoh `Bersihkan kandang`. *Tulis sendiri*: label dan bentuk field tidak digambar → `// TODO(design)` |
| 3 | `Kategori` | baris chip h36 (gap 8), pilih satu: `Kandang` (terpilih di artboard) · `Pakan` · `Kebersihan` · `Kesehatan`. Daftar kategori dari server |
| 4 | `Tanggal` | pemilih tanggal; bawaan hari ini (`13 Nov 2026`) |
| 5 | `PIC` **\*** | pemilih, kosong `Pilih PIC`. Galat: garis 2 dp merah + `PIC wajib dipilih.` |
| 6 | `Petugas tambahan` `(opsional)` | baris chip membungkus (gap 8): chip petugas h32 r16 latar `#EEF0F3`, 13/18, nama + `×` (`#6B7280`; `contentDescription` `Hapus {nama}`); chip terakhir `+ Tambah petugas` h32 r16 garis **putus-putus** `#8A92A0`, teks `#374151` → sheet pilih ABK |
| 7 | `Lokasi` | dua pemilih berjajar (grid 2 kolom, gap 8): `Pilih kandang` · `Pilih blok` (blok mengikuti kandang terpilih) |
| 8 | `Catatan` `(opsional)` | textarea, placeholder `Misalnya: bawa sekop dan sarung tangan` |
| 9 | Keterangan | 12/16 `#6B7280`: `Tugas tidak memakai jam mulai atau batas waktu. Pekerjaan dicatat selesai oleh petugas di layar Tugas.` |

**Bilah aksi bawah**: `Simpan Tugas` (buat) / `Simpan Perubahan` (ubah).

Validasi (saat simpan): `PIC` wajib (pesan tersedia). `Jobdesk` bertanda wajib tetapi **pesan galatnya tidak digambar** → tampilkan garis merah 2 dp dan `// TODO(design): copy galat jobdesk`; jangan mengarang kalimat.

Catatan konsistensi: keterangan no. 9 menyatakan tugas tanpa batas waktu, sementara daftar tugas kanonik punya status `Terlambat`. Tanggal tugas (blok 4) adalah satu-satunya acuan keterlambatan; status dihitung server.

*Tidak digambar di prototipe*: sheet pilih jobdesk / PIC / petugas / kandang / blok (pakai daftar radio dalam sheet), mode *Tulis sendiri*, sukses simpan (default: buat → AFMS-705 tugas baru; ubah → kembali ke AFMS-705 dan muat ulang).

**Dilengkapi di `15-desain-pelengkap.md` §P-02, P-03, P-05** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-707 · Perpindahan ABK

- Artboard: `Perpindahan-Layar` (normal), `Perpindahan-Kosong`. Props: `keadaan` = `normal|kosong`; `peran` = `manajer|staff`. `PerpindahanScreen`, rute `perpindahan`.
- App bar: kembali + `Perpindahan ABK`. Bottom nav tampil (aturan umum no. 4).

Susunan (padding `12 16 120`, gap 12):

1. **Kartu ringkasan** (padding 14, gap 2): `Perpindahan bulan ini` 12/16 `#4B5563` · angka **26/32 Bold** (`4`) · keterangan 13/18 `#4B5563` (`Dari 3 ABK yang berpindah`).
2. **Kolom cari** h44: placeholder `Cari nama ABK atau kandang…`.
3. **Kartu perpindahan** (jarak 8; padding `12 14`, gap 6; **tidak dapat diketuk** — tidak ada layar detail): baris 1 nama 15/20 600 + tanggal kanan 13/18 `#4B5563` (`17 Nov`); baris 2 pil jenis (h24 r12 tanpa titik, `#F0F9FF` / `#0369A1`): `Kandang` · `Shift` · `Blok` · `Kombinasi`; baris 3 rute 14/20: `{asal} → {tujuan}` (panah `#6B7280`), mis. `Kandang 2 · Blok A1 → Kandang 1 · Blok B2`, `Shift Siang → Shift Pagi`; baris 4 `Shift tujuan: Pagi` 13/18 `#4B5563`; baris 5 alasan 13/18 `#4B5563`.
4. **Kosong**: `Belum ada perpindahan` / `Perpindahan dicatat saat ABK pindah kandang, blok, atau shift. Riwayatnya muncul di sini.` (kartu ringkasan & kolom cari disembunyikan).
5. **FAB** `Catat Perpindahan` → AFMS-708. Hanya bila `can("employee.manage")`.

Arah panah: **`{asal} → {tujuan}` berlaku di kedua tempat** (layar ini dan tab Perpindahan Detail ABK). Artboard `ABK-Detail-Perpindahan` menggambar panah `←` dan data contohnya bertentangan dengan penempatan saat ini di artboard yang sama, jadi tidak dipakai sebagai acuan.

*Tidak digambar di prototipe*: memuat, hasil cari kosong, galat, saring periode (ringkasan selalu “bulan ini”).

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-708 · Catat Perpindahan ABK

- Artboard: `Perpindahan-Form` (390 × 1000). `PerpindahanFormScreen`, rute `perpindahan_form` (opsional `?abkId=` bila dibuka dari Detail ABK). Hanya `can("employee.manage")`.
- App bar: ✕ `Tutup` + judul `Catat Perpindahan`. Tanpa bottom nav.

Susunan (padding 16, jarak 16):

| # | Blok | Rincian |
|---|---|---|
| 1 | `ABK` **\*** | pemilih (contoh `Agus Setiawan`); terisi & terkunci bila dibuka dari Detail ABK |
| 2 | Kartu info | padding `12 14`, r14, gap 6: `Penempatan saat ini (otomatis)` 13/18 `#4B5563` · `Kandang 2 · Blok A1 · Shift Pagi` 15/20 600. Diisi server setelah ABK dipilih |
| 3 | Seksi **`TUJUAN`** | grid 2 kolom (gap 8): `Kandang` pemilih · `Blok` pemilih (h48, chevron 18) |
| 4 | `Shift` | kontrol segmen 3 butir (`contentDescription` grup `Shift tujuan`): `Pagi` · `Siang` · `Malam` |
| 5 | `Tanggal efektif` | pemilih tanggal (`18 Nov 2026`) |
| 6 | `Alasan` **\*** | textarea, placeholder `Misalnya: rotasi kandang mingguan`; di bawahnya bantuan 12/16 `#6B7280`: `Penempatan berubah mulai tanggal efektif. Riwayat perpindahan tidak bisa dihapus dari HP.` |

**Bilah aksi bawah**: tombol primer penuh `Simpan Perpindahan`.

Aturan: jenis perpindahan (`Kandang` / `Blok` / `Shift` / `Kombinasi`) **ditentukan server** dari selisih asal–tujuan, bukan dipilih pengguna. Simpan = aksi berdampak (kunci tombol, `Idempotency-Key`, muat ulang).

Validasi: `ABK` dan `Alasan` bertanda wajib, tetapi **tidak ada artboard galat** → garis merah 2 dp tanpa kalimat karangan, `// TODO(design): copy galat`.

*Tidak digambar di prototipe*: keadaan galat, sukses simpan (default: kembali ke layar asal + muat ulang), sheet pemilih.

**Dilengkapi di `15-desain-pelengkap.md` §P-02, P-03, P-07** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-709 · Performa ABK

- Artboard: `Performa-Layar` (daftar skor semua ABK), `Performa-ABK` (“Performa Saya”). **Satu** `PerformaScreen`, rute `performa`, dua varian.
- Pemilihan varian: **daftar** bila server mengembalikan cakupan seluruh tim; **Performa Saya** bila cakupannya hanya diri sendiri (akun terhubung ke Data ABK tanpa `performance.manage`). Izin mock tidak cukup membedakan keduanya (ABK dan Finance sama-sama `performance.view`) → cakupan harus dari server (`../README.md` §Pertanyaan terbuka no. 4).
- Kepala (kedua varian): kembali + judul, lalu **baris chip periode bulan** (padding `0 16 0 10`, gap 8, h36; `contentDescription` grup `Periode`): `Oktober` · `November` (terpilih). Bottom nav tampil (aturan umum no. 4).

### Varian daftar — judul `Performa ABK`

Susunan (padding `12 16 32`, gap 12):

1. **Grid 2 × 2** (gap 8; sel padding `12 14`, label 12/16, nilai 20/26 Bold): `Total tugas` 74 · `Penyelesaian` `91%` · `Tepat waktu` `82%` · **`Rata-rata skor`** 84 (sel hijau: latar & garis `#ECFDF5`, teks `#047857`).
2. **Kolom cari**: placeholder `Cari nama ABK…`.
3. **Kartu skor** (jarak 8; padding `12 14`, gap 8; ketuk → AFMS-710): baris 1 nama 15/20 600 + **skor** kanan 18/24 Bold; baris 2 (13/18 `#4B5563`, rata kiri-kanan) `Tugas 15 / 18` · `Tepat waktu 13`; baris 3 progress bar tinggi 6 r3, lintasan `#EEF0F3`, lebar isi = skor %.
4. Catatan kaki: `Skor dihitung dari tugas selesai dan ketepatan waktu.` (tampilkan; buang “Angka contoh.”).

| Warna skor & isi progress | Contoh artboard |
|---|---|
| hijau `#047857` | 86, 88 |
| kuning `#B45309` | 78 |

Ambang warna **tidak didefinisikan** di artboard (hanya terlihat ≥ 86 hijau, 78 kuning) → ambil nada dari server; jangan menetapkan ambang di klien.

### Varian “Performa Saya” — judul `Performa Saya`

1. **Kartu skor** (padding 14, latar & garis `#ECFDF5`, gap 2): `Skor saya bulan ini` 12/16 `#047857` · **86** 30/36 Bold `#047857` · `Dihitung dari tugas selesai, ketepatan waktu, dan kehadiran shift.` 13/18 `#065F46`.
2. **Strip 3 kolom**: `Tugas` `15 / 18` · `Tepat waktu` `13` · `Kehadiran shift` `96%`.
3. Header seksi **`RINCIAN SKOR`**; kartu tiga baris (padding `10 14`, pemisah `#EEF0F3`): judul 14/20 600 + poin kanan, keterangan 12/16 `#4B5563`:
   `Penyelesaian tugas` — `40 poin` — `15 dari 18 tugas selesai` · `Ketepatan waktu` — `25 poin` — `13 dari 15 tugas selesai tepat waktu` · `Kehadiran shift` — `21 poin` — `26 dari 27 shift hadir`.
4. Catatan kaki di artboard adalah catatan desainer. Aturannya **wajib dipatuhi**: skor ABK lain dan catatan manajer tidak tampil dan tidak boleh ada di respons untuk pengguna ini.

*Tidak digambar di prototipe*: memuat, kosong (periode tanpa data), galat, hasil cari kosong; daftar periode selain dua chip contoh (bulan-bulan yang tersedia dari server; baris chip menggulir).

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-710 · Detail Performa ABK

- Artboard: `Performa-Detail` (390 × 1000). `PerformaDetailScreen`, rute `performa_detail/{abkId}` + periode terpilih dari AFMS-709.
- App bar dua baris: nama ABK 18/24 600 / `Performa Oktober 2026` 12/16 `#4B5563`. Tanpa bottom nav.

Susunan (padding `12 16 32`, gap 12):

1. **Kartu skor** (padding 14, latar & garis `#ECFDF5`): `Skor performa` 12/16 `#047857` · **86** 30/36 Bold `#047857` · `Dihitung dari tugas, ketepatan waktu, dan kehadiran shift.` 13/18 `#065F46`.
2. **Strip 3 kolom**: `Tugas` `15 / 18` · `Tepat waktu` `13` · `Kehadiran shift` `96%`.
3. Header seksi **`RINCIAN KPI`**; kartu tiga baris: judul 14/20 600 + poin kanan; keterangan 12/16 `#4B5563` berpola `Bobot {b} · nilai {n} · dasar: {uraian}`:
   - `Penyelesaian tugas` — `40 poin` — `Bobot 40 · nilai 83 · dasar: 15 dari 18 tugas selesai`
   - `Ketepatan waktu` — `25 poin` — `Bobot 25 · nilai 87 · dasar: 13 dari 15 tugas selesai tepat waktu`
   - `Kehadiran shift` — `21 poin` — `Bobot 25 · nilai 96 · dasar: 26 dari 27 shift hadir`
4. Header seksi **`CATATAN MANAJER`**; kartu catatan (padding `12 14`, gap 6): isi 14/20 + `Oleh Pak Dian · 15 Nov 2026` 12/16 `#6B7280`. Bisa lebih dari satu.
5. **Kartu isian** (padding `12 14`, gap 10) — **hanya `can("performance.manage")`**: label `Tambah catatan` (13/18 500 `#374151`) + textarea (padding `10 12`, placeholder `Tulis catatan untuk ABK`); label `Nilai tambahan (opsional)` + field h44 keyboard angka, placeholder `0–100`; tombol primer penuh h48 `Simpan Catatan`.
6. Catatan kaki di artboard adalah catatan desainer — jangan ditampilkan.

Aturan: semua angka (skor, bobot, nilai, poin) **dari server** — klien tidak menghitung ulang (contoh artboard sendiri tidak konsisten secara hitung). `Nilai tambahan` hanya menerima bilangan bulat 0–100; nilai di luar rentang ditolak tanpa mengirim.

*Tidak digambar di prototipe*: pesan galat isian (catatan kosong, nilai di luar rentang) → `// TODO(design): copy`; sukses simpan (default: catatan baru muncul di seksi 4, isian dikosongkan); keadaan tanpa catatan; memuat & galat.

**Dilengkapi di `15-desain-pelengkap.md` §P-01, P-08** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-711 · Gaji Tim Kandang

- Artboard: `Gaji-Layar`. `GajiScreen`, rute `gaji`. **Hanya `can("payroll.view")`** — menu tidak tampil untuk ABK.
- Kepala: kembali + `Gaji Tim Kandang`, lalu baris chip periode bulan (`Oktober` · `November`). Bottom nav tampil (aturan umum no. 4).

Susunan (padding `12 16 120`, gap 12):

1. **Chip status** (gap 8; `contentDescription` grup `Status`): **`Semua`** (bawaan) · `Draft` · `Disetujui` · `Dibayar`.
2. **Kartu total** (padding 14, gap 2): `Total gaji periode ini` 12/16 `#4B5563` · **`Rp 14.350.000`** 26/32 Bold · `4 ABK · 2 disetujui · 1 dibayar` 13/18 `#4B5563`. Angka dari server, mengikuti periode (bukan chip status).
3. **Kartu gaji** (jarak 8; padding `12 14`, gap 4; ketuk → AFMS-712): baris 1 nama 15/20 600 + lencana status (dengan titik); baris 2 `Oktober 2026 · skor 86` 13/18 `#4B5563`; baris 3 nominal 16/22 Bold.
4. Catatan kaki: `Pembuatan gaji per bulan tetap dilakukan di website.` (tampilkan; buang “Angka contoh.”). **Tanpa FAB.**

| Status gaji | Nada | Latar | Teks |
|---|---|---|---|
| Draft | neutral | `#F3F4F6` | `#374151` |
| Disetujui | info | `#F0F9FF` | `#0369A1` |
| Dibayar | success | `#ECFDF5` | `#047857` |

*Tidak digambar di prototipe*: memuat, kosong (periode tanpa gaji / saringan tanpa hasil), galat, kolom cari (tidak ada — jangan ditambahkan).

**Dilengkapi di `15-desain-pelengkap.md` §P-01** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.

---

## AFMS-712 · Detail Gaji

- Artboard: `Gaji-Detail` (390 × 1000, status Dibayar). `GajiDetailScreen`, rute `gaji_detail/{id}`. Hanya `payroll.view`.
- App bar dua baris: nama ABK 18/24 600 / `Gaji Oktober 2026 · Dibayar` 12/16 `#4B5563` (`Gaji {periode} · {status}`). Tanpa bottom nav.

Susunan (padding `12 16 32`, gap 12):

1. **Kartu total** (padding 14, gap 2): `Total diterima` 12/16 `#4B5563` · **`Rp 3.850.000`** 30/36 Bold · `Dibayar 3 Nov 2026 · transfer · skor performa 86` 13/18 `#4B5563`.
2. Header seksi **`RINCIAN`**; kartu baris kunci-nilai (padding `10 14`, 14/20, pemisah `#EEF0F3`): `Gaji pokok` `Rp 2.400.000` · `Insentif` `Rp 600.000` · `Lembur` `Rp 900.000` · `Bonus performa` `Rp 0` · **`Potongan`** `− Rp 50.000` — baris potongan seluruhnya `#B91C1C`, minus tipografis U+2212 diikuti spasi.
3. Header seksi **`PERSETUJUAN DAN PEMBAYARAN`**; kartu (padding `12 14`, gap 4, 13/18 `#4B5563`): `Disetujui oleh Pak Dian · 2 Nov 2026` · `Dibayar oleh Bu Sarah · 3 Nov 2026 · metode transfer`. Baris hanya muncul bila tahapnya sudah terjadi.
4. **Dua tombol berjajar** (grid 2 kolom, gap 8, h48 r12, 14/20 600) — di dalam isi, bukan bilah bawah:
   - kiri `Slip PDF` (sekunder) → unduh/tampilkan slip dari server;
   - kanan tombol aksi sesuai status (hanya `can("payroll.manage")`): di artboard status Dibayar → **`Sudah dibayar`** nonaktif (latar `#E5E7EB`, teks `#6B7280`).
5. Catatan kaki di artboard adalah catatan desainer — jangan ditampilkan.

Tombol aksi per status (nama `Setujui` dan `Bayar` berasal dari catatan artboard; tampilannya tidak digambar):

| Status | `payroll.manage` | hanya `payroll.view` |
|---|---|---|
| Draft | `Setujui` (primer) | tombol kanan tidak dirender; `Slip PDF` selebar penuh bila slip ada |
| Disetujui | `Bayar` (primer) | sama |
| Dibayar | `Sudah dibayar` (nonaktif) | sama |

Aturan: `Setujui` dan `Bayar` adalah aksi berdampak — dialog konfirmasi dulu, kunci tombol, `Idempotency-Key`, muat ulang. Total, rincian, dan status **dari server**. `Slip PDF` hanya tampil bila slip tersedia (`slip tersedia` / `belum ada slip` di daftar).

*Tidak digambar di prototipe*: artboard status Draft dan Disetujui, teks dialog konfirmasi Setujui/Bayar, pemilihan metode bayar, tampilan slip (jenis `slip` tidak termasuk empat jenis dokumen AFMS-015 → konfirmasi sebelum memakai Penampil Dokumen; sampai itu, buka berkas lewat `FileProvider`), memuat & galat. Semuanya `// TODO(design)`.

**Dilengkapi di `15-desain-pelengkap.md` §P-01, P-09** — bangun dari sana; catatan `// TODO(design)` dan “default” pada bagian ini digantikan oleh desain pelengkap tersebut.
