# 12 · AFMS-001 · 002 · 007 · 008 · 013 · 014 · 905 Login, Umum & Menu

> **Halaman kanvas:** `login-umum` · **Artboard:** 26 · **Komponen layar unik:** 12  
> Sumber: prototipe *AFMS Mobile — Semua Fitur*. Layar bertanda *(Play)* di prototipe = versi interaktif; artboard lain = keadaan statis (state) dari komponen yang sama.  
> **Rincian visual, validasi & navigasi (per ID layar):** [`rinci/01-umum-auth.md`](../rinci/01-umum-auth.md) · [`rinci/02-beranda-menu.md`](../rinci/02-beranda-menu.md). Dokumen ini = daftar varian/state + struktur + copy hasil ekstraksi prototipe.

## Ringkasan

| Komponen (Compose) | Artboard | Peran yang digambar | Bottom Nav |
|---|---|---|---|
| `LoginScreen` | 1 | — | — |
| `LoginScreen` (state Memproses) | 1 | — | — |
| `LoginScreen` (state Salah401) | 1 | — | — |
| `LoginScreen` (state Nonaktif403) | 1 | — | — |
| `LoginScreen` (state Dibatasi429) | 1 | — | — |
| `AksiCepatSheet` | 4 | abk, finance, super-admin | — |
| `AfmsBottomNav` (komponen) | 1 | — | ya |
| `MenuModulScreen` | 6 | abk, farm-manager, finance | ya |
| `SplashScreen` | 1 | — | — |
| `PilihFarmSheet` | 1 | — | — |
| `TentangScreen` | 1 | — | — |
| `StatusScreen` | 7 | — | — |

## 12.1 `Desain-Awal-Main` — Normal

**Android:** `LoginScreen` · `LoginViewModel` · `LoginUiState` · route `login`  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, memproses, salah, nonaktif, dibatasi}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Desain-Awal-Main` | Normal | — | jenisSandi: password; labelMata: Tampilkan password |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
- **Assalamu'alaikum**
  Silakan masuk menggunakan akun Anda.
  Email
  - [Input] input type=`email` placeholder=`Email Anda` id=`afms-email`
  Password
  - [Input] input type=`{{jenisSandi}}` placeholder=`Password Anda` id=`afms-sandi`
  - _Jika:_ `{'value': '{{ tersembunyi }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tampil }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] {{labelMata}} _(toggle/chip, aksi: gantiTampil)_
  - _Jika:_ `{'value': '{{ salah }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Email atau password salah Periksa kembali, lalu coba lagi.
  - _Jika:_ `{'value': '{{ nonaktif }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Akun Anda nonaktif Hubungi admin farm untuk mengaktifkannya.
  - _Jika:_ `{'value': '{{ dibatasi }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Terlalu banyak percobaan Tunggu 1 menit, lalu coba lagi.
  - _Jika:_ `{'value': '{{ sibuk }}', 'hint-placeholder-val': '{{ false }}'}`
  - _Jika:_ `{'value': '{{ tidakSibuk }}', 'hint-placeholder-val': '{{ true }}'}`
  - [Tombol] Memproses… Masuk
  Lupa password?
  Hubungi admin farm.
  - [Tombol] Bahasa Indonesia _(toggle/chip)_
  - [Tombol] English _(toggle/chip)_
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Desain-Awal-Main.dc.html`_

---

## 12.2 `Login-Memproses` — Memproses

**Android:** bukan layar terpisah — **state `memproses`** dari `LoginScreen` (`LoginUiState`), rute `login`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, memproses, salah, nonaktif, dibatasi}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Login-Memproses` | Memproses | — | emailVal: nama@alfatihahfarm.test; sandiVal: contohsandi; jenisSandi: password; labelMata: Tampilkan password |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
- **Assalamu'alaikum**
  Silakan masuk menggunakan akun Anda.
  Email
  - [Input] input type=`email` placeholder=`Email Anda` id=`afms-email`
  Password
  - [Input] input type=`{{jenisSandi}}` placeholder=`Password Anda` id=`afms-sandi`
  - _Jika:_ `{'value': '{{ tersembunyi }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tampil }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] {{labelMata}} _(toggle/chip, aksi: gantiTampil)_
  - _Jika:_ `{'value': '{{ salah }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Email atau password salah Periksa kembali, lalu coba lagi.
  - _Jika:_ `{'value': '{{ nonaktif }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Akun Anda nonaktif Hubungi admin farm untuk mengaktifkannya.
  - _Jika:_ `{'value': '{{ dibatasi }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Terlalu banyak percobaan Tunggu 1 menit, lalu coba lagi.
  - _Jika:_ `{'value': '{{ sibuk }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tidakSibuk }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] Memproses… Masuk
  Lupa password?
  Hubungi admin farm.
  - [Tombol] Bahasa Indonesia _(toggle/chip)_
  - [Tombol] English _(toggle/chip)_
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Login-Memproses.dc.html`_

---

## 12.3 `Login-Salah-401` — 401 · Email atau password salah

**Android:** bukan layar terpisah — **state galat 401** dari `LoginScreen` (`LoginUiState`), rute `login`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, memproses, salah, nonaktif, dibatasi}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Login-Salah-401` | 401 · Email atau password salah | — | emailVal: nama@alfatihahfarm.test; jenisSandi: password; labelMata: Tampilkan password |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
- **Assalamu'alaikum**
  Silakan masuk menggunakan akun Anda.
  Email
  - [Input] input type=`email` placeholder=`Email Anda` id=`afms-email`
  Password
  - [Input] input type=`{{jenisSandi}}` placeholder=`Password Anda` id=`afms-sandi`
  - _Jika:_ `{'value': '{{ tersembunyi }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tampil }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] {{labelMata}} _(toggle/chip, aksi: gantiTampil)_
  - _Jika:_ `{'value': '{{ salah }}', 'hint-placeholder-val': '{{ true }}'}`
  - ⚠ _Pesan:_ Email atau password salah Periksa kembali, lalu coba lagi.
  - _Jika:_ `{'value': '{{ nonaktif }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Akun Anda nonaktif Hubungi admin farm untuk mengaktifkannya.
  - _Jika:_ `{'value': '{{ dibatasi }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Terlalu banyak percobaan Tunggu 1 menit, lalu coba lagi.
  - _Jika:_ `{'value': '{{ sibuk }}', 'hint-placeholder-val': '{{ false }}'}`
  - _Jika:_ `{'value': '{{ tidakSibuk }}', 'hint-placeholder-val': '{{ true }}'}`
  - [Tombol] Memproses… Masuk
  Lupa password?
  Hubungi admin farm.
  - [Tombol] Bahasa Indonesia _(toggle/chip)_
  - [Tombol] English _(toggle/chip)_
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Login-Salah-401.dc.html`_

---

## 12.4 `Login-Nonaktif-403` — 403 · Akun nonaktif

**Android:** bukan layar terpisah — **state galat 403** dari `LoginScreen` (`LoginUiState`), rute `login`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, memproses, salah, nonaktif, dibatasi}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Login-Nonaktif-403` | 403 · Akun nonaktif | — | emailVal: nama@alfatihahfarm.test; jenisSandi: password; labelMata: Tampilkan password |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
- **Assalamu'alaikum**
  Silakan masuk menggunakan akun Anda.
  Email
  - [Input] input type=`email` placeholder=`Email Anda` id=`afms-email`
  Password
  - [Input] input type=`{{jenisSandi}}` placeholder=`Password Anda` id=`afms-sandi`
  - _Jika:_ `{'value': '{{ tersembunyi }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tampil }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] {{labelMata}} _(toggle/chip, aksi: gantiTampil)_
  - _Jika:_ `{'value': '{{ salah }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Email atau password salah Periksa kembali, lalu coba lagi.
  - _Jika:_ `{'value': '{{ nonaktif }}', 'hint-placeholder-val': '{{ true }}'}`
  - ⚠ _Pesan:_ Akun Anda nonaktif Hubungi admin farm untuk mengaktifkannya.
  - _Jika:_ `{'value': '{{ dibatasi }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Terlalu banyak percobaan Tunggu 1 menit, lalu coba lagi.
  - _Jika:_ `{'value': '{{ sibuk }}', 'hint-placeholder-val': '{{ false }}'}`
  - _Jika:_ `{'value': '{{ tidakSibuk }}', 'hint-placeholder-val': '{{ true }}'}`
  - [Tombol] Memproses… Masuk
  Lupa password?
  Hubungi admin farm.
  - [Tombol] Bahasa Indonesia _(toggle/chip)_
  - [Tombol] English _(toggle/chip)_
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Login-Nonaktif-403.dc.html`_

---

## 12.5 `Login-Dibatasi-429` — 429 · Terlalu banyak percobaan

**Android:** bukan layar terpisah — **state galat 429** dari `LoginScreen` (`LoginUiState`), rute `login`.  
**Parameter/varian yang didukung prototipe:** `keadaan` ∈ {normal, memproses, salah, nonaktif, dibatasi}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Login-Dibatasi-429` | 429 · Terlalu banyak percobaan | — | emailVal: nama@alfatihahfarm.test; jenisSandi: password; labelMata: Tampilkan password |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
- **Assalamu'alaikum**
  Silakan masuk menggunakan akun Anda.
  Email
  - [Input] input type=`email` placeholder=`Email Anda` id=`afms-email`
  Password
  - [Input] input type=`{{jenisSandi}}` placeholder=`Password Anda` id=`afms-sandi`
  - _Jika:_ `{'value': '{{ tersembunyi }}', 'hint-placeholder-val': '{{ true }}'}`
  - _Jika:_ `{'value': '{{ tampil }}', 'hint-placeholder-val': '{{ false }}'}`
  - [Tombol] {{labelMata}} _(toggle/chip, aksi: gantiTampil)_
  - _Jika:_ `{'value': '{{ salah }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Email atau password salah Periksa kembali, lalu coba lagi.
  - _Jika:_ `{'value': '{{ nonaktif }}', 'hint-placeholder-val': '{{ false }}'}`
  - ⚠ _Pesan:_ Akun Anda nonaktif Hubungi admin farm untuk mengaktifkannya.
  - _Jika:_ `{'value': '{{ dibatasi }}', 'hint-placeholder-val': '{{ true }}'}`
  - ⚠ _Pesan:_ Terlalu banyak percobaan Tunggu 1 menit, lalu coba lagi.
  - _Jika:_ `{'value': '{{ sibuk }}', 'hint-placeholder-val': '{{ false }}'}`
  - _Jika:_ `{'value': '{{ tidakSibuk }}', 'hint-placeholder-val': '{{ true }}'}`
  - [Tombol] Memproses… Masuk
  Lupa password?
  Hubungi admin farm.
  - [Tombol] Bahasa Indonesia _(toggle/chip)_
  - [Tombol] English _(toggle/chip)_
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Chip filter (toggle) → `LazyRow` + `FilterChip`
- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Pesan galat → teks error + `semantics{liveRegion=Assertive}`

_File referensi: `prototype-src/Login-Dibatasi-429.dc.html`_

---

## 12.6 `Aksi-Cepat` — Farm Manager · 9 aksi

**Android:** `AksiCepatSheet` — sheet milik `MainScaffold` (tanpa rute; dibuka tombol tengah bottom nav).  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, finance, super-admin}; `latar` ∈ {beranda, polos}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Aksi-Cepat` | Farm Manager · 9 aksi | — | (sama dengan varian pertama) |
| `Aksi-Cepat-ABK` | ABK · 8 aksi | peran=abk, latar=polos | (sama dengan varian pertama) |
| `Aksi-Cepat-Finance` | Finance · 3 aksi | peran=finance, latar=polos | (sama dengan varian pertama) |
| `Aksi-Cepat-Super-Admin` | Super Admin · 12 aksi (digulir) | peran=super-admin, latar=polos | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - _Jika:_ `{'value': '{{ latarBeranda }}', 'hint-placeholder-val': '{{ true }}'}`
- _Sheet/Dialog:_ **dialog**
- **▸ Aksi Cepat**
  - [Tombol] Tutup
  - [Tombol] Scan QR
  - [Tombol] Timbang
  - [Tombol] Kesehatan
  - [Tombol] Pemberian Pakan
  - [Tombol] Mutasi
  - [Tombol] Serah Terima
  - [Tombol] Kematian
  - [Tombol] Ternak Masuk
  - [Tombol] Pembelian
  - [Tombol] Tugas
  - [Tombol] Sales Order
  - [Tombol] Pembayaran
  - [Tombol] Biaya

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)

_File referensi: `prototype-src/Aksi-Cepat.dc.html`_

---

## 12.7 `Bottom-Nav-Varian` — Bottom navigation · 2 varian

**Android:** bukan layar — artboard dokumentasi komponen `AfmsBottomNav` (`../COMPONENTS.md` §1.2).  
**Bottom Nav:** tampil — tab aktif `beranda`, tombol tengah `aksi`, slot-4 `laporan`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Bottom-Nav-Varian` | Bottom navigation · 2 varian | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- **Super Admin, Farm Manager, Finance**
  Punya izin input dan laporan: slot ke-4 Laporan.
- **ABK / Anak Kandang**
  Tanpa izin laporan: slot ke-4 menjadi Tugas.

_File referensi: `prototype-src/Bottom-Nav-Varian.dc.html`_

---

## 12.8 `Menu-Modul` — Layar pertama · bisa dicoba (Play)

**Android:** `MenuModulScreen` · `MenuModulViewModel` · `MenuModulUiState` · route `menu_modul`  
**Parameter/varian yang didukung prototipe:** `peran` ∈ {farm-manager, abk, finance, super-admin}  
**Bottom Nav:** tampil — tab aktif `modul`, tombol tengah `aksi`, slot-4 `{{slot4}}`.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Menu-Modul-Layar` | Layar pertama · bisa dicoba (Play) | peran=farm-manager | jumlahHasil: 0; slot4: laporan |
| `Menu-Modul` | Seluruh isi · Farm Manager | — | (sama dengan varian pertama) |
| `Menu-Modul-ABK` | Seluruh isi · ABK | peran=abk | grup: 4 item (Ternak, Kandang, Stok & Persediaan); slot4: tugas |
| `Menu-Modul-Finance` | Seluruh isi · Finance | peran=finance | grup: 5 item (Ternak, Tim Kandang, Pemotongan & Gudang); sering: 4 item (Sales Order, Invoice, Pembayaran) |
| `Menu-Modul-Cari` | Pencarian · ada hasil | peran=farm-manager, cari=ternak | q: ternak; hasil: 7 item (Master Data, Ternak Masuk, Penimbangan); jumlahHasil: 7 |
| `Menu-Modul-Cari-Kosong` | Pencarian · tidak ditemukan | peran=farm-manager, cari=absensi | q: absensi |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- **▸ Modul**
  - [Input] input type=`text` placeholder=`Cari menu…` aria-label=`Cari menu`
  - [Tombol] Hapus pencarian _(aksi: hapusCari)_
- **Sering Dipakai**
  - _Ulang:_ `{{ sering }} as it`
  - [Tombol] {{ it.nama }}
  - _Ulang:_ `{{ grup }} as g`
- **{{ g.nama }}**
  - _Ulang:_ `{{ g.items }} as it`
  - [Tombol] {{ it.nama }}
- **{{ jumlahHasil }} menu ditemukan**
  - _Ulang:_ `{{ hasil }} as it`
  - [Tombol] {{ it.nama }} {{ it.grup }}
  Menu tidak ditemukan
  Tidak ada menu yang cocok dengan “{{q}}”. Coba kata lain, misalnya “timbang”.
  - [Tombol] Hapus pencarian _(aksi: hapusCari)_

### Padanan Jetpack Compose

- Form → `OutlinedTextField` + state validasi; tombol simpan di bawah (48dp); `imePadding()`
- Kolom cari → `SearchBar`/`OutlinedTextField` dengan debounce 300 ms
- Daftar dinamis → `LazyColumn` (`key` = id domain)

_File referensi: `prototype-src/Menu-Modul.dc.html`_

---

## 12.9 `Splash` — AFMS-001 Splash

**Android:** `SplashScreen` · `SplashViewModel` · `SplashUiState` · route `splash`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Splash` | 001 Splash | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  Sistem Manajemen Farm
  Dikelola Amanah, Tumbuh Berkah
  - ⚠ _Pesan:_ Menyiapkan aplikasi…
  AFMS Mobile v1.0.0

### Padanan Jetpack Compose

- Spinner loading (putar 0,9 s) → `CircularProgressIndicator`
- Banner/toast status → `Snackbar` atau banner inline (`role=status` → `liveRegion=Polite`)

_File referensi: `prototype-src/Splash.dc.html`_

---

## 12.10 `Pilih-Farm` — AFMS-013 Sheet Pilih Farm

**Android:** `PilihFarmSheet` — sheet (tanpa rute); dibuka dari chip farm di kepala beranda dan setelah login bila akun punya > 1 farm.  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Pilih-Farm` | 013 Sheet Pilih Farm | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- _Sheet/Dialog:_ **dialog**
- **▸ Pilih Farm**
  - [Tombol] Tutup
  - [Tombol] Alfatihah Farm Boyolali Farm aktif _(radio)_
  - [Tombol] [NAMA FARM KEDUA] [LOKASI] _(radio)_
  Beranda dan semua daftar akan menampilkan data farm yang dipilih.

### Padanan Jetpack Compose

- Bottom sheet → `ModalBottomSheet` (radius atas 20dp, handle 36×4dp)
- Pilihan tunggal → `RadioButton` row / `SingleChoiceSegmentedButtonRow`

_File referensi: `prototype-src/Pilih-Farm.dc.html`_

---

## 12.11 `Tentang` — AFMS-905 Tentang & Bantuan

**Android:** `TentangScreen` · `TentangViewModel` · `TentangUiState` · route `tentang`  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Tentang` | 905 Tentang & Bantuan | — | (sama dengan varian pertama) |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

  - [Tombol] Kembali
- **▸ Tentang & Bantuan**
  Sistem Manajemen Farm
- **Aplikasi**
  Versi aplikasi
  1.0.0
  Versi server
  1.9.0
  Alamat server
  farmm.my.id
- **Bantuan**
  - [Tombol] Hubungi admin farm [KONTAK ADMIN FARM]
  - [Tombol] Kebijakan Privasi
  © 2026 Alfatihah Farm Boyolali

_File referensi: `prototype-src/Tentang.dc.html`_

---

## 12.12 `Status-Umum` — AFMS-014 · Tanpa koneksi

**Android:** `StatusScreen(varian)` di `:core:ui` — menggantikan konten layar yang gagal (bukan rute tersendiri; lihat `../NAVIGATION.md` §5).  
**Parameter/varian yang didukung prototipe:** `varian` ∈ {tanpa-koneksi, server, sesi, akses, tidak-ditemukan, perbarui, pemeliharaan}  

### Varian layar (state)

| Artboard | Keterangan | Parameter | Nilai dinamis (baris pertama = baseline; baris lain = yang berbeda) |
|---|---|---|---|
| `Status-Umum` | 014 · Tanpa koneksi | — | judul: Tidak ada koneksi internet; pesan: Periksa Wi-Fi atau data seluler Anda, lalu coba lagi.; tombol: Coba lagi |
| `Status-Server` | 014 · Server tidak terjangkau | varian=server | judul: Server tidak dapat dihubungi; pesan: Aplikasi belum bisa terhubung ke server. Coba lagi beberapa… |
| `Status-Sesi` | 014 · Sesi berakhir | varian=sesi | judul: Sesi Anda berakhir; pesan: Demi keamanan, silakan masuk kembali untuk melanjutkan.; tombol: Masuk kembali |
| `Status-Akses` | 014 · Tidak memiliki akses | varian=akses | judul: Anda tidak memiliki akses; pesan: Halaman ini tidak termasuk hak akses akun Anda. Hubungi adm…; tombol: Kembali ke Beranda |
| `Status-Tidak-Ditemukan` | 014 · Data tidak ditemukan | varian=tidak-ditemukan | judul: Data tidak ditemukan; pesan: Data yang Anda buka mungkin sudah dihapus atau dipindahkan.; tombol: Kembali ke Beranda |
| `Status-Perbarui` | 014 · Aplikasi perlu diperbarui | varian=perbarui | judul: Aplikasi perlu diperbarui; pesan: Versi ini sudah tidak didukung. Perbarui aplikasi untuk mel…; tombol: Perbarui aplikasi |
| `Status-Pemeliharaan` | 014 · Sedang pemeliharaan | varian=pemeliharaan | judul: Sedang pemeliharaan; pesan: Sistem sedang diperbarui. Silakan coba lagi nanti. |

### Struktur UI (urut dari atas ke bawah)

_`{{nama}}` = nilai dinamis (lihat tabel varian). Teks lain = copy tetap yang harus dipakai persis (Bahasa Indonesia)._

- **▸ {{ judul }}**
  {{ pesan }}
  - [Tombol] {{ tombol }}

### Aturan & pesan (terdeteksi dari prototipe)

- Tidak ada koneksi internet
- Server tidak dapat dihubungi
- Aplikasi belum bisa terhubung ke server. Coba lagi beberapa saat lagi.
- Data yang Anda buka mungkin sudah dihapus atau dipindahkan.
- Versi ini sudah tidak didukung. Perbarui aplikasi untuk melanjutkan.

_File referensi: `prototype-src/Status-Umum.dc.html`_

---
