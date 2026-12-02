# 15 · AFMS-901 · 902 · 903 · 904 Akun

> **Halaman kanvas:** `akun` · **Artboard:** 10 · **Komponen layar unik:** 3  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/01-umum-auth.md`](../rinci/01-umum-auth.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `AkunScreen` | 4 | abk, farm-manager | ya |
| `UbahProfilScreen` | 3 | — | — |
| `UbahPasswordScreen` | 3 | — | — |

## 15.1 `Akun` — AFMS-901 Akun · Farm Manager · bisa dicoba (Play)

**Android:** `AkunScreen` · `AkunViewModel` · `AkunUiState` · route `akun`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, finance, super-admin}; `lapisan` ∈ {none, keluar, bahasa}  
**Bottom Nav:** tampil — tab aktif `akun`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Akun` | 901 Akun · Farm Manager · bisa dicoba (Play) | — | nama: Dian Prasetyo; inisial: DP; labelPeran: Farm Manager; email: dian@alfatihahfarm.test; slot4: laporan; labelBahasa: Indonesia |
| `Akun-ABK` | 901 Akun · ABK | peran=abk | nama: Agus Setiawan; inisial: AS; labelPeran: ABK / Anak Kandang; email: agus@alfatihahfarm.test; slot4: tugas |
| `Akun-Keluar` | Konfirmasi Keluar | peran=farm-manager, lapisan=keluar | (sama dengan varian pertama) |
| `Akun-Bahasa` | 904 Sheet Bahasa | peran=farm-manager, lapisan=bahasa | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- **▸ Akun**
- _Area:_ Profil
  {{inisial}}
  {{nama}}
  {{labelPeran}} · Alfatihah Farm Boyolali
  {{email}}
  - [Tombol] Ubah Profil
  - [Tombol] Ubah Password
  - [Tombol] Bahasa {{labelBahasa}} _(aksi: bukaBahasa)_
  - [Tombol] Notifikasi 3
  - [Tombol] Tentang & Bantuan
  - [Tombol] Kelola di Web
  - [Tombol] Keluar _(aksi: bukaKeluar)_
  AFMS Mobile v1.0.0
- _Sheet/Dialog:_ **alertdialog**
- **Keluar dari akun?**
  Anda perlu masuk lagi untuk memakai aplikasi di perangkat ini.
  - [Tombol] Batal _(aksi: tutup)_
  - [Tombol] Keluar _(aksi: tutup)_
- _Sheet/Dialog:_ **dialog**
- **Bahasa**
  - [Tombol] Tutup _(aksi: tutup)_
  - [Tombol] Bahasa Indonesia _(radio, aksi: pilihId)_
  - [Tombol] English _(radio, aksi: pilihEn)_
  Bahasa langsung berganti setelah dipilih.

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Konfirmasi → `AlertDialog`
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`

_File referensi: `prototype-src/Akun.dc.html`_

---

## 15.2 `Ubah-Profil` — AFMS-902 Ubah Profil · bisa dicoba (Play)

**Android:** `UbahProfilScreen` · `UbahProfilViewModel` · `UbahProfilUiState` · route `ubah_profil`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, salah, menyimpan, berhasil}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Ubah-Profil` | 902 Ubah Profil · bisa dicoba (Play) | — | nama: Dian Prasetyo; telepon: 0812 0000 1234; labelTombol: Simpan |
| `Ubah-Profil-Salah` | Ubah Profil · nama kosong | keadaan=salah | (sama dengan varian pertama) |
| `Ubah-Profil-Berhasil` | Ubah Profil · berhasil disimpan | keadaan=berhasil | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Ubah Profil**
  Nama lengkap
  - [Input] input type=`text` id=`profil-nama`
  - ⚠ _Pesan:_ Nama wajib diisi.
  Telepon
  (opsional)
  - [Input] input type=`tel` placeholder=`Contoh: 0812 0000 1234` id=`profil-telepon`
  Email
  - [Input] input type=`email` id=`profil-email`
  Email hanya bisa diubah oleh admin.
  - [Tombol] {{labelTombol}}
  - ⚠ _Pesan:_ Profil diperbarui.

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Ubah-Profil.dc.html`_

---

## 15.3 `Ubah-Password` — AFMS-903 Ubah Password · bisa dicoba (Play)

**Android:** `UbahPasswordScreen` · `UbahPasswordViewModel` · `UbahPasswordUiState` · route `ubah_password`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, terisi, salah, berhasil}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Ubah-Password` | 903 Ubah Password · bisa dicoba (Play) | — | jLama: password; jBaru: password; jUlang: password; pesanLama: Password saat ini salah.; labelKekuatan: Lemah |
| `Ubah-Password-Terisi` | Ubah Password · terisi | keadaan=terisi | lama: contoh-lama; baru: Contoh#Baru26; ulang: Contoh#Baru26; labelKekuatan: Kuat |
| `Ubah-Password-Salah` | Ubah Password · salah | keadaan=salah | lama: contoh-lama; baru: Contoh#Baru26; ulang: Contoh#Baru25; labelKekuatan: Kuat |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Ubah Password**
  Password saat ini
  - [Input] input type=`{{jLama}}` id=`sandi-lama`
  - [Tombol] Tampilkan atau sembunyikan password saat ini _(toggle/chip, aksi: mataLama)_
  - ⚠ _Pesan:_ {{pesanLama}}
  Password baru
  - [Input] input type=`{{jBaru}}` id=`sandi-baru`
  - [Tombol] Tampilkan atau sembunyikan password baru _(toggle/chip, aksi: mataBaru)_
  {{labelKekuatan}}
  - ⚠ _Pesan:_ Password minimal 8 karakter.
  Minimal 8 karakter. Lebih kuat bila memakai huruf besar, angka, dan simbol.
  Ulangi password baru
  - [Input] input type=`{{jUlang}}` id=`sandi-ulang`
  - [Tombol] Tampilkan atau sembunyikan ulangi password _(toggle/chip, aksi: mataUlang)_
  - ⚠ _Pesan:_ Ulangi password tidak sama.
  - [Tombol] Simpan Password
  - ⚠ _Pesan:_ Password berhasil diganti.

### Aturan & pesan (terdeteksi dari prototipe)

- Password saat ini wajib diisi.
- Password saat ini salah.

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Ubah-Password.dc.html`_

---
