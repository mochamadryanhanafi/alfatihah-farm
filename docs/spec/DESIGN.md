# DESIGN.md — AFMS Mobile (Android)

Sistem desain **tunggal** aplikasi **AFMS Mobile** (Alfatihah Farm Management System — Sistem Manajemen Farm). Berkas ini adalah **satu-satunya sumber token dan komponen**; tidak ada DESIGN.md lain di paket ini.

> **Sumber kebenaran visual:** prototipe *AFMS Mobile — Semua Fitur* (446 artboard · 38 halaman · bingkai 390 × 844), salinan sumbernya ada di `prototype-src/`.
> Semua nilai di bawah **diverifikasi ke sumber prototipe** — bukan dikarang.
> Satuan prototipe `px` dibaca 1:1 sebagai **`dp`** (ukuran, jarak, radius) dan **`sp`** (teks).
> Implementasi: **Kotlin + Jetpack Compose + Material 3**, tema **terang saja**.
> Urutan prioritas bila ada perbedaan: `prototype-src/` → `rinci/NN` (rincian per layar) → berkas ini → `screens/NN` (ringkasan struktur).
> Nilai yang lebih rinci di dokumen layar (mis. garis tab 2 dp vs 3 dp, jarak tombol dialog) **menang untuk layar itu**.

Aplikasi: peternakan, kandang, stok & pakan, tim kandang, pemotongan, cold storage, penjualan, keuangan. Slogan splash: *“Dikelola Amanah, Tumbuh Berkah”*. Versi tampil: `AFMS Mobile v1.0.0` (ambil dari `BuildConfig`).

---

## 1. Prinsip

1. **Dipakai di kandang, satu tangan.** Sering bersarung, cahaya terang. Target sentuh ≥ **44 dp**, tombol utama **48 dp**, aksi utama di bawah layar (bilah aksi bawah atau FAB melebar).
2. **Angka adalah isi utama.** Bobot, jumlah ekor, dan rupiah memakai *tabular figures* (`fontFeatureSettings = "tnum"`) dan bobot huruf tebal; satuan lebih kecil dan lebih pudar.
3. **Satu aksi utama per layar.** Aksi sekunder bergaris-tepi.
4. **Terang, datar, berbatas.** Kartu putih di atas latar `#F8F9FB`, dipisah garis 1 dp — bukan bayangan (pengecualian di §5.4).
5. **Satu warna merek.** Rose `#B84A62` hanya untuk aksi utama, tab/chip terpilih, indikator aktif. Status memakai palet semantik terpisah.
6. **Status selalu berwarna + berlabel.** Warna tidak pernah menjadi satu-satunya pembeda: lencana selalu memuat teks, galat selalu memuat pesan.
7. **Server adalah sumber kebenaran.** Nomor dokumen, status, total, terbilang, PDF, dan izin datang dari server. Aplikasi hanya memvalidasi bentuk masukan dan menghitung pratinjau lokal yang disebut eksplisit di dokumen layar.
8. **Peran membatasi tampilan.** Yang tidak diizinkan **dihilangkan**, bukan dinonaktifkan (`RBAC.md`). ABK tidak pernah melihat nilai rupiah.
9. **Empat keadaan wajib** untuk setiap daftar/detail: memuat (skeleton) · kosong · galat · terisi (§8).
10. **Sopan & amanah.** Bahasa Indonesia, santun, singkat, tidak menyalahkan pengguna. Salam “Assalamu'alaikum” di login dan beranda. Teks antarmuka disalin persis dari dokumen layar.

---

## 2. Warna

Nama token = nama properti di `android-starter/ui/theme/Color.kt` (`AfmsPalette.*`). Layar **tidak boleh** menulis hex.

### 2.1 Merek & permukaan

| Token (`AfmsPalette`) | Hex | Pemakaian |
|---|---|---|
| `Primary` | `#B84A62` | tombol utama, FAB, tab/garis aktif, progress, radio/centang terpilih, ikon/label nav aktif |
| `PrimaryDark` | `#99394E` | teks aksen & tautan, kode dokumen, teks chip/tab terpilih, teks tombol garis-tepi primer, keadaan ditekan |
| `PrimaryContainer` | `#FDF5F7` | latar chip/baris/kartu/radio **terpilih** |
| `PrimaryContainerStrong` | `#F9E5EA` | latar kotak ikon/avatar inisial, pil `PIC Utama` |
| `PrimaryBorderSoft` | `#EBC3CC` | garis kartu sorotan |
| `PrimaryAccent` | `#CF6379` | garis aksen dekoratif (jarang) |
| `ScanLine` | `#F9A8B8` | garis pemindai QR |
| `OnPrimary` | `#FFFFFF` | teks/ikon di atas `Primary` dan warna status pekat |
| `Background` | `#F8F9FB` | latar aplikasi |
| `Surface` | `#FFFFFF` | kartu, app bar, sheet, input, bilah bawah |
| `SurfaceWarm` | `#FBF7F2` | kepala beranda, panel login, kartu “Sering Dipakai” |
| `SurfaceWarmBorder` | `#EDE4D8` | garis permukaan hangat |
| `SurfaceSubtle` | `#F9FAFB` | kartu void/batal, baris total tabel, tile kosong |
| `SurfaceMuted` | `#F3F4F6` | lencana netral, field terkunci, area nonaktif |
| `SurfaceSegment` | `#EEF0F3` | wadah kontrol segmen, lintasan progress, skeleton |

### 2.2 Garis

| Token | Hex | Pemakaian |
|---|---|---|
| `Outline` | `#E5E7EB` | garis kartu, app bar, bilah bawah |
| `Divider` | `#EEF0F3` | pemisah baris dalam kartu |
| `InputBorder` | `#8A92A0` | garis field, **tombol garis-tepi netral**, radio/centang kosong (kontras non-teks ≥ 3:1) |
| `OutlineStrong` | `#D1D5DB` | garis chip tak terpilih, pegangan sheet, garis putus-putus, field terkunci |

### 2.3 Teks

| Token | Hex | Pemakaian |
|---|---|---|
| `TextPrimary` | `#1F2937` | isi utama, judul |
| `TextStrong` | `#374151` | label field, teks chip tak terpilih, ikon netral |
| `TextSecondary` | `#4B5563` | keterangan, label ringkasan, header seksi, label nav tak aktif |
| `TextOnWarm` | `#5B6472` | keterangan di permukaan hangat |
| `TextTertiary` | `#6B7280` | bantuan, kaki daftar, placeholder, `(opsional)` |
| `TextDisabled` | `#9CA3AF` | nonaktif (jangan untuk teks informatif) |

### 2.4 Semantik

`MaterialTheme.afms.<nada>` → `SemanticColor(container, content, border, onContainer)`.

| Nada | Content (teks/ikon) | Container (latar) | Border | Teks gelap di atas container |
|---|---|---|---|---|
| `danger` | `#B91C1C` | `#FEF2F2` | `#FECACA` | `#7F1D1D` (alt. `#991B1B`) |
| `warning` | `#B45309` | `#FFFBEB` | `#FDE68A` | `#78350F` |
| `success` | `#047857` | `#ECFDF5` | `#A7F3D0` | `#065F46` (alt. `#064E3B`) |
| `info` | `#0369A1` | `#F0F9FF` | `#BAE6FD` | `#0C4A6E` |
| `neutral` | `#374151` | `#F3F4F6` | `#E5E7EB` | `#374151` |

Lain-lain: garis tile status peta blok — danger `#FCA5A5` · warning `#FCD34D` · success `#6EE7B7`; `Scrim` `#111827` @ 50 %; `CameraBackground` `#111827`; `PdfCanvas` `#E5E7EB`; `DisabledContainer` `#E5E7EB`. Palet avatar inisial (latar / teks; dipilih stabil dari id orang): `#E0E7FF` / `#3730A3` · `#FCE7F3` / `#9D174D` · `#E0F2FE` / `#075985`; nonaktif `#F3F4F6` / `#4B5563` (`AfmsPalette.Avatar*`).

Hanya **tema terang** yang didesain. Jangan membuat tema gelap atau *dynamic color*.

### 2.5 Status → nada

Aturan umum; tabel persis per layar ada di `STATUS-ENUM.md` dan tiap `rinci/NN`.

| Nada | Dipakai untuk |
|---|---|
| success | Sehat, Aktif, Selesai, Lunas, Terbit, Posted/Terposting, Tersedia, Diterima, Diterima Customer, Sesuai, Disetujui, Clearance |
| warning | Belum Dikerjakan, Proses, Diajukan, Menunggu, Belum Lunas, Dipotong, Hampir Kedaluwarsa, Belum Berangkat, Karantina |
| info | Terjadwal, Diproses, Dikirim, Dalam Perjalanan, DP, Dibayar Sebagian, Dipesan, Diverifikasi, sumber Sistem |
| danger | Sakit, Mati, Terlambat, Jatuh Tempo, Ditolak / Perlu Perbaikan, Kedaluwarsa, selisih |
| neutral | Draft, Dibatalkan, Void, Habis, Closed, Nonaktif, sumber Manual |

### 2.6 Peta ke Material 3 `ColorScheme`

| M3 role | Nilai |
|---|---|
| `primary` / `onPrimary` | `#B84A62` / `#FFFFFF` |
| `primaryContainer` / `onPrimaryContainer` | `#FDF5F7` / `#99394E` |
| `secondary` / `onSecondary` | `#374151` / `#FFFFFF` |
| `secondaryContainer` / `onSecondaryContainer` | `#F3F4F6` / `#374151` |
| `tertiary` / `tertiaryContainer` | `#0369A1` / `#F0F9FF` |
| `background` / `onBackground` | `#F8F9FB` / `#1F2937` |
| `surface` / `onSurface` | `#FFFFFF` / `#1F2937` |
| `surfaceVariant` / `onSurfaceVariant` | `#EEF0F3` / `#4B5563` |
| `outline` / `outlineVariant` | `#8A92A0` / `#E5E7EB` |
| `error` / `onError` | `#B91C1C` / `#FFFFFF` |
| `errorContainer` / `onErrorContainer` | `#FEF2F2` / `#7F1D1D` |
| `scrim` | `#111827` |

Warna semantik tambahan (success/warning/info/neutral) tidak ada di M3 → `AfmsColors` via `CompositionLocal` (`android-starter/ui/theme/Theme.kt`). Atur `tonalElevation = 0` pada `Surface` agar tidak muncul tint.

---

## 3. Tipografi — Inter (400 / 500 / 600 / 700)

Italic hanya untuk slogan dan `Terbilang:`. Semua angka `tnum`. Muat lewat *Downloadable Fonts* atau bundel `res/font/inter_*.ttf` (`android-starter/ui/theme/Type.kt`). Jangan mengganti Inter dengan fonta sistem.

| Token Kotlin | Ukuran/tinggi baris · bobot | Pemakaian |
|---|---|---|
| `AfmsText.DisplayWeigh` | 36/44 · 700 | masukan bobot timbang |
| `AfmsText.DisplayL` | 34/42 · 700 | berat stok di Detail Produk |
| `AfmsText.DisplayM` | 30/38 · 700 | total order, sisa tagihan, nominal kwitansi/pembayaran |
| `AfmsText.DisplayS` | 28/36 · 700 | angka utama kartu sorotan |
| `AfmsText.Kpi` | 26/32 · 700 | angka statistik beranda, total pendapatan |
| `AfmsText.KpiSmall` | 22/30 · 700 | angka grid 2×2, KPI pengiriman (22/28) |
| `AfmsText.TitleScreenLarge` | 22/28 · 700 | judul tab utama (`Laporan`) |
| `AfmsText.Greeting` / `headlineSmall` | 22/28 · 600 | nama pengguna di beranda |
| `titleLarge` | 20/28 · 600 | judul app bar (20/26 bila ada subjudul) |
| `titleMedium` | 18/24 · 600 | judul sheet & dialog |
| `AfmsText.TitleCard` | 17/24 · 700 | nama utama dalam kartu detail |
| `AfmsText.TitleItem` / `titleSmall` | 16/22 · 700 / 600 | kode / judul kartu daftar |
| `labelLarge` / `AfmsText.Number` | 15/20 · 600 | teks tombol, judul baris, nilai kunci-nilai |
| `bodyLarge` | 15/20 · 400 | isi field |
| `bodyMedium` | 14/20 · 400–600 | paragraf, label kunci-nilai |
| `bodySmall` | 13/18 · 400–600 | keterangan, pesan galat, label field (500) |
| `labelMedium` / `AfmsText.Chip` | 13/18 · 600 | chip, tab |
| `AfmsText.Overline` | 13/18 · 600 · UPPERCASE · ls 0,06 em · `#4B5563` | header seksi |
| `AfmsText.Caption` | 12/16 · 400–600 | bantuan field, subjudul app bar, meta daftar |
| `AfmsText.Badge` | 12/16 · 600 | lencana status |
| `AfmsText.Pill` / `labelSmall` | 11/14 · 600 / 500 | pil kecil, label strip ringkasan, label bottom nav |

Aturan: bobot 600 untuk judul & tombol, 500 untuk label nav tak aktif, 700 untuk angka KPI/total dan kode dokumen. Maksimum 1–2 baris untuk judul daftar; sisanya `ellipsis`.

---

## 4. Format data (WAJIB konsisten — `android-starter/util/Format.kt`)

| Jenis | Aturan | Contoh |
|---|---|---|
| Rupiah | `Rp ` + titik ribuan, tanpa desimal; simpan sebagai `Long` | `Rp 3.850.000` |
| Harga per kg | rupiah + `/kg` | `Rp 160.000/kg` |
| Terbilang | huruf kecil + “rupiah”; **teks dari server** | `delapan juta enam ratus ribu rupiah` |
| Berat | 1 desimal, koma desimal, spasi + `kg` | `38,5 kg` · `1.842,5 kg` |
| ADG | 3 desimal | `0,116` |
| Persen | 1 desimal, koma | `29,7%` |
| Negatif | minus tipografis U+2212 | `−0,3 kg` |
| Tanggal | `d MMM yyyy`, bulan singkat tetap: `Jan Feb Mar Apr Mei Jun Jul Agt Sep Okt Nov Des` | `13 Nov 2026` |
| Tanggal + jam | jam dengan titik | `13 Nov 2026 10.42` |
| Rentang / periode | tanda pisah en | `1–13 Nov 2026` |
| Tanggal di form saring laporan | `dd/MM/yyyy` | `01/11/2026` |
| Waktu relatif | | `Hari ini`, `Kemarin`, `39 hari lalu` |
| Kode dokumen | `PREFIX-YYYY-MM-NNNN`, **selalu dibuat server** | `INV-2026-11-0009` |
| Nomor stok produk | `No. ` + 5 digit | `No. 00021` |
| Eartag | `DMB-NNNN` (contoh; pola sebenarnya dari server) | `DMB-0142` |
| Hitungan daftar | | `Menampilkan 14 dari 24 …` |
| Zona waktu | WIB (UTC+7), `Asia/Jakarta` | |

Awalan kode dokumen (terverifikasi di prototipe): `SO` `NT` `INV` `KW` `SJ` `KIRIM` `BAYAR` `REV` `BIAYA` `POTONG` `KARKAS` `MUTASI` `SERAH-TERIMA` `SELISIH` `PAKAN` `KELUAR` `MATI` `TUGAS`.

Gunakan `Locale("id","ID")`; jangan menyusun format dengan penggabungan string manual di layar. Masukan angka: keyboard desimal, terima koma **dan** titik sebagai desimal; rupiah: keyboard angka, pemisah ribuan otomatis saat mengetik.

Kosakata (pakai persis): Posting Biaya, Catat …, Simpan Perubahan, Tandai dibayar, Tandai sembuh, Selesaikan, Setujui / Tolak (catatan wajib), Void (di web), Adjustment (di web), Kelola di Web, Hubungi admin farm.

---

## 5. Bentuk, jarak, ukuran, elevasi

### 5.1 Radius (`AfmsShapes`)

| Token | dp | Pemakaian |
|---|---|---|
| `Xs` | 8 | thumbnail, lencana format |
| `Sm` | 10 | kotak ikon 36, butir segmen, input sel tabel, pil h20 |
| `Field` | **12** | field, tombol, tombol ikon, banner ringkas, lencana status h24 |
| `Card` | **14** | kartu, banner, tile aksi, baris radio |
| `Chip` | **18** | chip saring (h36), tile aksi 56 |
| `Sheet` | **20** | sudut atas sheet, dialog, chip radio h40 |
| `Fab` | 26 | FAB melebar (h52) |
| `Panel` | 28 | panel login |
| `Circle` | 50 % | avatar, pil, titik notifikasi |

### 5.2 Jarak (`Dimens`, grid 4 dp)

| Konteks | Nilai |
|---|---|
| Padding layar | **16** (login 24) |
| Jarak antarkartu dalam daftar (`CardGap`) | **8** |
| Jarak antarblok dalam layar detail/daftar (`BlockGap`) | **12** |
| Jarak antarfield form (`FieldGap`) | **16** |
| Jarak antarseksi beranda (`HomeSectionGap`) | **24** |
| Padding kartu | **12 × 14** (vertikal × horizontal); kartu detail 14 |
| Label → field | 6 |
| Gap ikon–teks / chip–chip | 8 |
| Padding bawah isi bila ada FAB + bottom nav | **120** |

### 5.3 Ukuran komponen baku

| Komponen | Ukuran |
|---|---|
| Tombol utama/sekunder | tinggi **48**, lebar penuh, radius 12 |
| Tombol aksi besar (Scan QR di sheet Aksi Cepat) | 56, radius 14 |
| Field | tinggi **48**, radius 12, padding horizontal 14 |
| Chip / tab pil | tinggi **36**, radius 18, padding horizontal 14 |
| Tombol ikon | **44 × 44**, radius 12 (kepala beranda: 48 × 48, radius 14) |
| FAB melebar | tinggi **52**, radius 26, ikon `+` 22, teks 15/20 600, kanan 16, **16 di atas bottom nav** |
| Baris radio / pilihan sheet | min 52–64, radius 12–14 |
| App bar (baris isi) | **56** + inset status bar |
| Bottom nav | isi 64 + inset navigasi; tombol tengah 56 terangkat 22 |
| Ikon | 24 (nav, app bar), 22 (tutup sheet), 20 (banner); garis 1,8–2, ujung membulat |
| Indikator tab aktif bottom nav | 28 × 3 |
| Pegangan sheet | 36 × 4, radius 2, `#D1D5DB` |
| Lencana notifikasi | min 18, pojok −5/−5 |

### 5.4 Elevasi, scrim, motion

- Antarmuka **datar**: kartu memakai garis 1 dp, **bukan bayangan**. Jangan `Card(elevation = …)`.
- **Hanya dua bayangan** yang ada di prototipe: FAB melebar (`0 6 16 rgba(31,41,55,0.22)`) dan butir aktif kontrol segmen (`0 1 2 rgba(31,41,55,0.16)`). Selain itu elevasi 0.
- Scrim sheet/dialog `#111827` 50 %. Ketuk scrim = tutup, kecuali dialog konfirmasi destruktif atau ada isian belum disimpan.
- Motion minimal: spinner putar linear 0,9 s; transisi layar standar Navigation Compose (fade-through 200–300 ms); sheet slide-up bawaan Material.

---

## 6. Kerangka layar

| Bagian | Spesifikasi |
|---|---|
| Bingkai acuan | 390 × 844. Tinggi artboard > 844 = tampilan “seluruh isi” (hasil gulir) — di Android konten **menggulir**, jangan hardcode tinggi |
| Status bar | ruang atas 48 pada app bar (56 pada kepala beranda/Modul) → `WindowInsets.statusBars` |
| App bar | latar putih, garis bawah `Outline`; baris 56; tombol kembali/✕ 44 × 44 r12; judul `titleLarge`; subjudul opsional 12/16 `TextTertiary`; aksi kanan tombol ikon 44 |
| Kepala daftar | app bar + (kolom cari h44) + baris chip menggulir, padding bawah 12 |
| Isi | menggulir vertikal; padding `12 16` |
| Bilah aksi bawah | latar putih, garis atas `Outline`, padding `12 16 12` + inset navigasi (46 di prototipe = 12 + 34) |
| Bottom navigation | 5 slot: **Beranda · Modul · [Tengah] · Laporan/Tugas · Akun**; aktif: ikon+label `Primary` 600 + indikator 28×3; tak aktif `#4B5563` 500. Aturan slot: `NAVIGATION.md` §2 |
| Sheet | scrim; sudut atas 20; pegangan 36 × 4; baris judul 48–56 + ✕ 44; padding `8 16 12` + inset navigasi |
| Dialog | margin samping 24, r20, padding 20; judul `titleMedium`; isi 14/20 `TextSecondary`; 2 tombol h48 sama lebar, gap 8 |

**Pola kembali:** layar daftar/detail memakai panah **kembali**; layar form/alur penuh memakai **✕** (`Tutup` — konfirmasi “Buang perubahan” bila ada isian). Pengecualian sesuai artboard: **Ubah Profil** dan **Ubah Password** memakai panah kembali. Tab utama bottom nav tidak punya tombol kembali. Bottom nav tampil di tab utama dan layar daftar tingkat modul; tidak tampil di form, sheet, scanner, penampil dokumen (pengecualian per layar: kolom *Bottom nav* di `NAVIGATION.md` §7).

**Kepala beranda:** latar `SurfaceWarm`, garis bawah `SurfaceWarmBorder`; “Assalamu'alaikum,” (13/18 `TextOnWarm`) di atas nama (22/28 600); kanan dua tombol 48 × 48 r14 (putih, garis `SurfaceWarmBorder`): **Beranda Staff** → Scan QR + Notifikasi; **Beranda Manajer / Finance / Super Admin** → Cari + Notifikasi (lencana angka belum dibaca). Rinci per peran: `rinci/02-beranda-menu.md`.

---

## 7. Komponen (API Kotlin: `COMPONENTS.md`)

### Tombol

| Varian | Spesifikasi |
|---|---|
| Primer | h48 r12, latar `Primary`, teks putih 15/20 600; ditekan `PrimaryDark`. Di sheet aksi utama boleh h56; aksi utama Detail Pengiriman h52 16/22 |
| Garis-tepi primer | h48 r12, garis 1 `Primary`, latar putih, teks `PrimaryDark` |
| Garis-tepi netral (sekunder) | garis 1 `InputBorder`, latar putih, teks `TextPrimary` 600 |
| Bahaya | latar `#B91C1C` teks putih; versi garis-tepi: garis & teks `#B91C1C` |
| Sukses | latar `#047857` teks putih (Selesaikan SO, Konfirmasi Diterima, Simpan Penerimaan) |
| Teks | tanpa garis, teks `PrimaryDark` 14/20 600, area sentuh ≥ 44 |
| Ikon | 44 × 44 r12, ikon 22–24 |
| Memuat | teks diganti indikator putar putih 20 + label proses; tidak bisa diketuk ulang |
| Nonaktif | latar `#E5E7EB`, teks `#9CA3AF` — **hanya** bila artboard menggambarnya. Untuk validasi form: tombol tetap aktif, galat ditampilkan saat ditekan |

Pasangan tombol di bilah bawah: sekunder `weight 1`, primer `weight 1.5` (kecuali disebut sama lebar).

### Field

- Label 13/18 · 500 · `TextStrong` di atas field; `(opsional)` 400 `TextTertiary` — **bukan** tanda bintang, kecuali artboard menggambar `*`.
- Kotak h48 r12, garis 1 `InputBorder`, latar putih, teks 15/20.
- **Galat**: garis **2 dp `#B91C1C`** + pesan 13/18 `#B91C1C` di bawah. **Peringatan** (nilai berbeda dari acuan): garis 2 dp `#B45309` + latar `#FFFBEB`. **Fokus**: garis 2 dp `Primary` (tidak digambar di prototipe; ditambahkan demi aksesibilitas).
- **Terkunci**: latar `#F3F4F6`, garis `#D1D5DB`, teks `TextSecondary`.
- Bantuan 12/16 `TextTertiary` di bawah field.
- Awalan `Rp` / sufiks satuan (`kg`, `ekor`, `set`) di dalam kotak, warna `TextSecondary`.
- **Pemilih** (dropdown/tanggal): tampak seperti field + chevron bawah / ikon kalender 20; membuka sheet atau pemilih tanggal Material.
- Textarea: 2–3 baris (h68 / h88), padding `12 14`.

Validasi dijalankan saat **simpan** (bukan saat mengetik), kecuali batas langsung yang disebut di dokumen layar. Sebelum percobaan simpan pertama jangan tampilkan galat; setelah gagal tampilkan **semua** galat sekaligus dan fokus/gulir ke yang pertama. Mengubah isi field menghapus galatnya.

### Chip & segmen

| Komponen | Spesifikasi |
|---|---|
| Chip saring | h36 r18, padding 14, 13/18. Tak terpilih: garis `#D1D5DB`, latar putih, teks `#374151` 500. Terpilih: garis `Primary`, latar `#FDF5F7`, teks `PrimaryDark` 600. Baris chip menggulir horizontal, gap 8 |
| Chip radio (form) | h40 r20, padding 16, 14/20; terpilih garis **2 dp** `Primary` |
| Segmen 2–3 tombol (form) | tombol h48 r12 berjajar gap 8; terpilih garis 2 dp `Primary`, latar `#FDF5F7`, teks `PrimaryDark` 600 |
| Kontrol segmen (tampilan) | wadah `#EEF0F3` r12 padding 3–4; butir h38 r10; aktif latar putih + bayangan tipis, teks `PrimaryDark` 600 |
| Tab garis-bawah | h44, garis bawah 3 dp `Primary`, teks aktif `PrimaryDark` 600, tak aktif `TextSecondary` 500 |

### Lencana & pil

- **Lencana status** (`StatusBadge`): h24 r12, padding 10, titik 6 + teks 12/16 600; warna dari §2.4.
- **Pil kecil** (`SmallPill`): h22 r11 (atau h20 r10), padding 8, 11/14 600, tanpa titik.

### Kartu & daftar

- **Kartu**: latar putih, garis 1 `Outline`, r14, padding 12 × 14.
- **Kartu daftar** (dapat diketuk, tinggi ≥ 56): baris 1 kode/judul + lencana; baris tengah keterangan 13/18; baris bawah keterangan kiri + angka kanan tebal. Kode dokumen `PrimaryDark` 16/22 700.
- **Kartu ringkasan (KPI)**: label 11–12 `TextSecondary`; angka `Kpi`/`KpiSmall`; keterangan 12.
- **Kartu kunci-nilai**: baris min 48, padding `8 14`, label 14/20 `TextSecondary`, nilai 15/20 600 rata kanan, pemisah `Divider`. Nilai kosong ditulis `—`. Nilai tautan berwarna `PrimaryDark`.
- **Strip ringkasan** 2–4 kolom: satu kartu dibagi garis `Divider`; label 11/14, nilai 15–16/22 700 (nilai utama `PrimaryDark`).
- **Header seksi**: gaya `Overline`; boleh ada penghitung kanan 12/16 `TextTertiary` atau tautan aksi.
- **Baris tautan dokumen**: min 56–76, kode + keterangan + pil status + chevron 20 `#6B7280`.
- **Kaki daftar**: 13/18 `TextTertiary` tengah — `Menampilkan N dari M …`.
- **Kartu batal/void**: latar `SurfaceSubtle`; nominal & judul abu dan **dicoret**.

### Umpan balik

| Komponen | Spesifikasi |
|---|---|
| Banner info / peringatan / bahaya / sukses | r14 (r12 versi ringkas), padding 12 × 14 (ringkas 10 × 12), ikon 20 + teks 13/18; warna dari §2.4; kata kunci awal ditebalkan |
| Toast sukses | versi terang: latar `#ECFDF5` garis `#A7F3D0`; versi pekat: latar `#047857` teks putih; mengambang 16 dp dari tepi, di atas bottom nav |
| Progress bar | tinggi 4–8, r setengah tinggi, lintasan `#EEF0F3`, isi `Primary` (hijau `#047857` bila penuh/terbayar) |
| Keadaan kosong | ikon garis 48 `#6B7280` (stroke 1,4) + judul 16/22 600 + isi 14/20 `TextSecondary` maks. lebar 290, rata tengah, margin atas 32–56 |
| Skeleton | blok `#EEF0F3` berdenyut mengikuti bentuk kartu (`rinci/03-ternak-data-timbang.md` §Pola bersama) |
| Galat jaringan / tanpa izin / sesi habis | layar status penuh AFMS-014 (`NAVIGATION.md` §5, `rinci/01-umum-auth.md`) |

### Pemilihan

- **Radio**: 20–22 dp; kosong garis 2 `InputBorder`; terpilih garis 2 `Primary` + titik 10 (atau cincin 6–7 dp). Baris terpilih berlatar `#FDF5F7`.
- **Centang**: 24 dp r6; terpilih latar `Primary` + centang putih.
- **Baris daftar pilih**: min 52–64, dalam satu bingkai r12–14.
- **Daftar radio dalam sheet** adalah pola baku untuk pemilih yang tidak digambar rinci (pilih customer, supplier, kandang, produk, mitra).

### Ikon

Gaya garis (outline), kanvas 24, stroke 1,8–2, ujung & sambungan membulat, warna mengikuti teks. Tidak ada ikon berisi kecuali titik-tiga (⋮). Path SVG asli ada di `prototype-src/` (mis. `Menu-Modul.dc.html`); padanan **Material Symbols Rounded (outlined, weight 400)** boleh dipakai — jangan mencampur gaya.

---

## 8. Keadaan layar (wajib semua daftar/detail)

| Keadaan | Tampilan |
|---|---|
| **Memuat** | skeleton meniru kartu; spinner hanya untuk aksi tombol |
| **Kosong** | pola *Keadaan kosong* (§7) + (jika boleh) tombol aksi. **Kosong karena saringan** dibedakan dari **belum ada data** — teksnya berbeda, ambil dari dokumen layar |
| **Galat jaringan** | `StatusScreen` 7 varian: tanpa koneksi · server · sesi · akses · tidak ditemukan · perbarui · pemeliharaan |
| **Galat validasi** | garis merah 2 dp + pesan; fokus ke field pertama yang salah; banner merah di atas form bila galat dari server (mis. periode ditutup, eartag tidak ditemukan, stok tidak cukup) |
| **Sukses** | banner/toast hijau + kembali ke daftar dengan butir baru di atas, atau layar detail baru, atau “Catat lagi / Selesai” untuk input berulang |
| **Hanya baca** | elemen aksi dihilangkan; banner info bila relevan |

Setiap daftar juga wajib: tarik-untuk-segarkan dan paging saat menggulir.

---

## 9. Aksesibilitas

- Target sentuh ≥ 44 × 44 dp (perluas dengan padding bila visualnya lebih kecil); jarak antar target ≥ 8 dp.
- Setiap tombol ikon wajib `contentDescription` — teksnya ada di dokumen layar (mis. `Kembali`, `Tutup`, `Scan QR`, `Notifikasi, 1 belum dibaca`, `Hapus baris`, `Telepon {nama}`).
- Peran semantik: chip `selected`, tab `Role.Tab`, radio `Role.RadioButton`, switch `Role.Switch`, sheet/dialog modal (fokus ke judul).
- Pesan galat diumumkan (`liveRegion` + `semantics { error() }`); ringkasan langsung (total, selisih) memakai *polite live region*.
- **Skala fonta**: sampai **130 %** tidak boleh ada teks terpotong (kartu tumbuh ke bawah, baris chip tetap menggulir); sampai **200 %** aksi utama tetap terlihat dan dapat dijangkau (pakai `minHeight`, jangan kunci tinggi).
- Kontras: pasangan teks/latar di §2.4 lolos AA; pada putih pakai `#4B5563` atau lebih gelap untuk teks informatif — `#6B7280` hanya bantuan/placeholder, `#8A92A0`/`#9CA3AF` bukan untuk teks informatif.
- Orientasi: potret terkunci. **Hanya AFMS-802 Tampilan Laporan** yang mendukung lanskap.

---

## 10. Kode siap salin

`android-starter/ui/theme/{Color,Type,Shape,Dimens,Theme}.kt` dan `android-starter/util/Format.kt` sudah memuat seluruh token §2–§5 dan format §4. Salin ke `:core:designsystem` / `:core:common` (package `id.afms.mobile`). Catatan Material 3: `ModalBottomSheet` pakai `dragHandle` kustom 36 × 4; `Scaffold` pakai `contentWindowInsets` dan biarkan bilah bawah menangani `navigationBarsPadding()`.

---

## 11. Jangan

- Jangan menambah warna, gradien, bayangan kartu, atau ilustrasi yang tidak ada di berkas ini.
- Jangan menggambar ulang, mewarnai ulang, atau memakai logo di luar tiga layar pada §13.2.
- Jangan memakai skala tipografi bawaan Material tanpa pemetaan §3.
- Jangan menampilkan rupiah, HPP, harga, atau laba kepada peran ABK — termasuk di pencarian, notifikasi, dan detail.
- Jangan menghitung ulang total keuangan, terbilang, nomor dokumen, atau status di klien.
- Jangan memakai data contoh (nama orang, customer, eartag, nominal, tanggal 2026) sebagai data produksi.
- Jangan mendesain sendiri hal yang belum punya artboard (`../../AGENTS.md` §5).

---

## 12. Yang harus dikonfirmasi

1. Placeholder **`[NAMA FARM KEDUA]`**, **`[LOKASI]`**, **`[KONTAK ADMIN FARM]`** (Pilih Farm & Tentang) — isi dari API/konfigurasi.
2. Peran `management`, `cold-storage`, `auditor`: tidak punya daftar izin eksplisit (`RBAC.md` §2).
3. Mode gelap, tablet, dan bahasa Inggris penuh belum didesain (hanya sakelar `ID | EN`).
4. Aset logo yang masih dibutuhkan (versi transparan/vektor, ikon berlapis, warna merek resmi): §13.5.
5. Daftar lengkap pertanyaan terbuka: `README.md` §Pertanyaan terbuka.

---

## 13. Logo & identitas merek

Berkas logo resmi **Alfatihah Farm** ada di `assets/logo/`. Logo adalah **aset gambar jadi** — tidak digambar ulang, tidak diwarnai ulang, tidak dibuat versi sendiri.

### 13.1 Berkas

| Berkas | Ukuran (px) | Isi | Dipakai untuk |
|---|---|---|---|
| `logo-horizontal-2-baris-rapat.png` | 1180 × 447 (rasio 2,64) | simbol + “ALFATIHAH / FARM” dua baris, tepi rapat (margin ±23 px) | **logo utama di aplikasi**: Splash, Login, Tentang & Bantuan |
| `logo-horizontal-2-baris.webp` | 2000 × 667 | susunan sama, dengan ruang kosong lebar | materi di luar aplikasi (dokumen, presentasi) |
| `logo-horizontal-2-baris-4x3.webp` | 1448 × 1086 | susunan sama dalam bingkai 4 : 3 | gambar pratinjau / lembar toko |
| `logo-horizontal-1-baris.webp` | 2000 × 667 | simbol + “ALFATIHAH FARM” satu baris | ruang lebar dan pendek (kop dokumen PDF, header web) — **tidak dipakai di layar aplikasi** |
| `ikon-aplikasi.webp` | 1254 × 1254 | simbol putih di atas kotak membulat merah | sumber **ikon peluncur** (§13.4) |

Semua berkas **berlatar putih buram** (tanpa kanal alfa; putihnya `#FEFEFE`). Warna logo ±`#E9485E`.

### 13.2 Penempatan di aplikasi

Ukuran slot berasal dari prototipe (elemen `<img alt="Alfatihah Farm">`); rasio slot 280 : 106 sama dengan rasio berkas utama, jadi logo tampil **tanpa dipotong dan tanpa ruang sisa**.

| Layar | Ukuran logo (dp) | Latar di bawah logo | Catatan |
|---|---|---|---|
| AFMS-001 Splash | 280 × 106 | putih (pola kisi sudah memudar ke putih di tengah) | di bawahnya `Sistem Manajemen Farm` lalu slogan |
| AFMS-002 Login (kepala) | 280 × 106 | putih, sama dengan Splash | semua lima state login |
| AFMS-905 Tentang & Bantuan (kartu logo) | 232 × 88 | kartu putih | |

Logo **hanya** muncul di tiga layar itu. Jangan menambahkannya ke app bar, kepala beranda, bottom nav, keadaan kosong, atau sheet.

### 13.3 Aturan pakai

- Komponen: `AfmsLogo(size)` (`COMPONENTS.md` §6) — `Image` dengan `ContentScale.Fit`, rasio dikunci 280 : 106, `contentDescription = "Alfatihah Farm"`.
- **Hanya di atas permukaan putih** (`Surface` / kartu putih). Karena berkasnya buram, di atas `Background` `#F8F9FB`, `SurfaceWarm`, atau warna lain akan terlihat kotak putih — jangan dipakai di sana sampai ada versi transparan (§13.5).
- Jangan diberi `tint` / `ColorFilter`, bayangan, garis tepi, sudut membulat, atau latar berwarna. Jangan diregangkan; perkecil dengan rasio tetap. Lebar minimum 160 dp agar tulisan terbaca.
- Ruang kosong di sekeliling logo minimal setinggi huruf “A” pada tulisan (di slot 280 dp ±24 dp); elemen lain tidak boleh masuk ke ruang itu. Jarak 8 dp ke teks `Sistem Manajemen Farm` pada Splash/Login adalah jarak dari prototipe dan tetap dipakai.
- **Warna logo bukan token UI.** Merah logo (±`#E9485E`) lebih terang daripada `Primary` `#B84A62`. Keduanya dibiarkan: jangan mengubah `Primary` mengikuti logo, jangan mewarnai logo mengikuti `Primary`, dan jangan memakai merah logo untuk tombol, teks, atau ikon.
- Pada skala fonta besar logo tidak ikut membesar (ukurannya dp, bukan sp).

### 13.4 Sumber daya Android

| Sumber daya | Dari berkas | Catatan |
|---|---|---|
| `res/drawable-nodpi/logo_alfatihah_farm.png` | `logo-horizontal-2-baris-rapat.png` | 1180 px lebar cukup untuk 280 dp sampai xxxhdpi (1120 px). Boleh dikonversi ke WebP *lossless*; jangan *lossy* (tepi huruf jadi kabur) |
| ikon peluncur `mipmap-*/ic_launcher` | `ikon-aplikasi.webp` | lihat di bawah |

**Ikon peluncur.** `ikon-aplikasi.webp` adalah gambar jadi: kotak membulat merah bergradasi dengan margin putih di sekelilingnya. Itu **belum** berbentuk *adaptive icon* (yang butuh lapisan depan dan lapisan latar terpisah, simbol di dalam zona aman 66 dp dari 108 dp). Sampai berkas berlapis tersedia:
- *Adaptive icon* sementara: latar = warna merah ikon, lapisan depan = `ikon-aplikasi.webp` yang **dipotong ke kotak merahnya** dan diperkecil hingga simbol masuk zona aman. Tandai `// TODO(asset): ganti dengan ikon berlapis resmi`.
- Ikon toko 512 × 512: potong margin putihnya, jangan menambah sudut membulat (toko yang memotong).
- Jangan membuat simbol versi sendiri untuk mengisi lapisan depan.

### 13.5 Aset yang masih dibutuhkan (minta ke pemilik merek)

1. Logo utama **berlatar transparan** (PNG/WebP beralfa) atau **vektor** (SVG) — agar bisa dipakai di atas permukaan selain putih dan tajam di semua kerapatan layar.
2. **Ikon berlapis** untuk *adaptive icon*: simbol saja (putih, transparan) + warna/berkas latar; plus versi *monochrome* untuk ikon bertema Android 13+.
3. Kepastian **warna merek resmi**: logo memakai merah terang, antarmuka memakai rose `#B84A62` dari prototipe. Bila keduanya harus sama, itu perubahan desain yang perlu disetujui dulu (`../../AGENTS.md` §2.16).
