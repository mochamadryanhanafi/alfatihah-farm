# ARCHITECTURE.md — Arsitektur Android AFMS Mobile

> Dokumen ini berisi **keputusan arsitektur yang disarankan** untuk menerjemahkan prototipe ke aplikasi Android. Hal yang berasal dari prototipe diberi tanda **[Prototipe]**; hal yang usulan teknis diberi tanda **[Usulan]**. Kontrak API/backend **belum ada di prototipe** → lihat §9 (yang harus ditanyakan).

## 1. Ringkasan

| Aspek | Keputusan |
|---|---|
| Bahasa | Kotlin (JVM 17) |
| UI | Jetpack Compose + Material 3 (tema kustom, tanpa elevasi) **[Usulan]** |
| Arsitektur | MVVM + UDF (`UiState` immutable, `UiEvent` satu arah, `Effect` sekali pakai) · Clean-ish: `ui → domain → data` |
| DI | Hilt |
| Navigasi | Navigation Compose (type-safe routes, `@Serializable`) + nested graph per modul/wizard |
| Jaringan | Retrofit + OkHttp + kotlinx.serialization; interceptor auth + refresh token; timeout 15/30 s |
| Penyimpanan lokal | DataStore (profil sesi, bahasa, farm aktif, riwayat cari) — **token** di EncryptedSharedPreferences/Keystore; Room **opsional** (cache baca; antrean tulis bila nanti dibutuhkan offline) |
| Gambar | Coil (foto bukti, dokumen) |
| Kamera / QR | CameraX + ML Kit Barcode Scanning |
| Async | Coroutines + Flow (`stateIn(WhileSubscribed(5_000))`) |
| Logging/Crash | Timber + Crashlytics (opsional) |
| SDK | `minSdk 26` (dibutuhkan `java.time` di `Format.kt`) · `targetSdk` terbaru · `compileSdk` terbaru **[Usulan]** |
| Bahasa UI | `id` default, `en` tersedia (`AppCompatDelegate.setApplicationLocales`) **[Prototipe: sakelar ID/EN]** |
| Orientasi | Potret terkunci kecuali *Tampilan Laporan* (lanskap) **[Prototipe]** |
| Tema | Hanya terang **[Prototipe]** |
| Zona waktu | `Asia/Jakarta` untuk tampilan **[Prototipe: tanggal WIB]** |

Package root disarankan: `id.afms.mobile`.

## 2. Struktur modul Gradle **[Usulan]**

```
:app                       // Application, MainActivity, NavHost root, Hilt entry
:core:designsystem         // Theme, AfmsXxx composables (COMPONENTS.md)
:core:ui                   // pola layar bersama: StatusScreen, EmptyState, Scaffold helper, RoleGate
:core:common               // Format.kt, Result, Dispatchers, Clock, terbilang
:core:network              // Retrofit, interceptor, error mapper
:core:data                 // SessionRepository, DataStore
:core:model                // entitas domain bersama (Session, Role, Money, Period)
:feature:auth              // Splash, Login, Pilih Farm
:feature:home              // Beranda per peran, Notifikasi, Pencarian, Scan QR, Aksi Cepat, Modul
:feature:livestock         // Ternak (16–20): daftar, detail, ubah, masuk, timbang, kesehatan, karantina, keluar, kematian
:feature:farm              // Kandang & Mutasi (21), Serah Terima (22)
:feature:inventory         // Stok & Pembelian (23), Pemberian Pakan (24)
:feature:team              // ABK (05), Tugas (06), Perpindahan (07), Performa (08), Gaji (09)
:feature:slaughter         // Pemotongan (25), Karkas (26), Cold Storage (27), Produk Daging (28)
:feature:sales             // Customer (29), Sales Order (30), Nota Timbang (31), Invoice (32), Kwitansi (33), Surat Jalan (34), Pembayaran (35), Pengiriman & Jasa (36)
:feature:finance           // Biaya (03), Pendapatan (01), Profitabilitas (02), Mitra (04)
:feature:reports           // Laporan (38), Penampil Dokumen (37)
:feature:account           // Akun, Ubah Profil/Password, Bahasa, Tentang, Kelola di Web
```
Angka dalam kurung = nomor file `screens/NN-*.md` yang menjadi spesifikasi modul tersebut; dokumen `rinci/NN` pasangannya ada di `README.md` §Daftar modul. Nama Composable & rute: `NAVIGATION.md` §7.

Dalam tiap `feature:*`:
```
feature/<x>/
  ui/<screen>/ <Screen>Screen.kt  <Screen>ViewModel.kt  <Screen>UiState.kt  <Screen>Preview.kt
  domain/      model + UseCase (hanya bila ada logika; jangan buat use case pass-through)
  data/        <X>Api.kt  <X>Repository.kt  dto/  mapper/
  navigation/  <X>Routes.kt  <X>NavGraph.kt
```

## 3. Pola layar (UDF)

```kotlin
@Immutable data class BiayaUiState(
    val loading: Boolean = true,
    val error: UiError? = null,
    val period: Period = Period.All,
    val group: CostGroup? = null,
    val status: CostStatus? = null,
    val query: String = "",
    val summary: CostSummary? = null,
    val items: List<CostRowUi> = emptyList(),
    val canCreate: Boolean = false,          // dari izin; bukan dari "if (role == ...)" di composable
    val justPosted: String? = null,          // banner sukses
    val sheet: BiayaSheet? = null,           // Rincian / Saring (lapisan prototipe)
)
sealed interface BiayaEvent { data class SelectPeriod(val p: Period): BiayaEvent; data class Search(val q: String): BiayaEvent; /* … */ }
sealed interface BiayaEffect { data class Navigate(val route: Any): BiayaEffect; data class Snack(val text: String): BiayaEffect }
```
- Parameter `keadaan`/`lapisan` di prototipe **bukan** parameter navigasi: `keadaan` = hasil state (`kosong`, `tersimpan`, `salah`, `memuat`…), `lapisan` = sheet/dialog yang terbuka. Petakan ke `UiState` (+ `sheet: …?`).
- Tabel *Varian layar* di tiap `screens/*.md` = daftar **preview & test case wajib** (satu `@Preview` / satu test UI per baris).
- Validasi dilakukan di ViewModel (`dicoba`-pattern prototipe): sebelum submit pertama jangan tampilkan galat; setelah submit gagal tampilkan **semua** galat sekaligus + fokus ke yang pertama.
- Galat server dipetakan ke `UiError` (field error / banner / `StatusVariant`).
- **Aksi berdampak** (submit SO, simpan pembayaran, berangkat, terima, posting biaya, proses produk, potong, mutasi): `submitting = true` mengunci tombol, permintaan membawa header `Idempotency-Key` (UUID per percobaan form), dan setelah berhasil data dimuat ulang dari server.
- **Daftar**: paging saat menggulir + tarik-untuk-segarkan; bedakan kosong-karena-saringan dari belum-ada-data.
- **Server adalah sumber kebenaran** untuk nomor dokumen, status, total/sisa/terbilang, harga bawaan, kedaluwarsa, izin, dan daftar master; klien hanya menghitung pratinjau yang disebut di dokumen layar.

## 4. Navigasi **[Prototipe + Usulan]**

- Root graph: `splash → login → main`; `main` = `Scaffold` dengan `AfmsBottomNav`; setiap tab = nested graph dengan back-stack sendiri (`saveState/restoreState`).
- Route type-safe:
  ```kotlin
  @Serializable data object Beranda
  @Serializable data class LivestockDetail(val id: String, val tab: String = "ringkasan")
  @Serializable data class InvoiceDetail(val id: String)
  ```
- Wizard (Mutasi 3 langkah, Sales Order 4 langkah) = nested graph dengan `ViewModel` bersama (`hiltViewModel(navBackStackEntry(parent))`).
- Sheet, tab detail, dan state (mis. 5 keadaan login) **bukan rute**.
- Daftar layar & rute kanonik: `NAVIGATION.md` §7 (nama di contoh atas hanya ilustrasi sintaks). Aturan bottom nav & sheet: `NAVIGATION.md` §2–4.

## 5. Sesi, peran, dan izin

```kotlin
data class Session(val userId: String, val name: String, val roleCode: String, val roleLabel: String,
                   val permissions: Set<String>, val farmId: String, val canManageOnWeb: Boolean)
```
- `SessionRepository` menyimpan token (EncryptedSharedPreferences/Keystore) + profil; expose `Flow<Session?>`.
- Evaluasi izin dengan `can()` (lihat `RBAC.md` §2) — **jangan** `if (role == "abk")` di UI kecuali untuk label/slot nav.
- 401 → coba refresh sekali → gagal → layar `sesi` (Masuk kembali). 403 → `akses`. 404 → `tidak-ditemukan`. 426/versi lawas → `perbarui`. 503 → `pemeliharaan`. IOException → `tanpa-koneksi`. Lainnya → `server`.
- Login: 401 “Email atau password salah”, 403 “Akun Anda nonaktif”, 429 “Terlalu banyak percobaan — tunggu 1 menit” (tampilkan hitung mundur dari header `Retry-After` bila ada).

## 6. Domain & model data **[Usulan — diturunkan dari layar; verifikasi dengan API]**

| Domain | Entitas utama | Atribut yang terlihat di layar |
|---|---|---|
| Ternak | `Livestock` | eartag `DMB-####`, jenis, kandang/blok, bobot terakhir & tanggal, status (aktif/sakit/karantina/keluar/mati), mitra, tanggal masuk, dokumen |
| | `WeighingRecord` | ternak, bobot (kg, 1 desimal), tanggal, petugas, koreksi (alasan wajib), peringatan di luar batas |
| | `HealthRecord`, `Quarantine` | gejala/penanganan, status (Aktif/Karantina/Mati/Sembuh), blok asal, cara akhir (kembali asal / pindah kandang lain) |
| | `Mortality`, `Exit` | `MATI-…` (dilaporkan/disetujui), `KELUAR-…` sumber: penjualan / pemotongan / kematian |
| Kandang | `Farm`, `Pen` (kandang), `Block` (blok + QR) | kapasitas, jumlah ternak, total bobot, status blok (terisi/penuh/kosong) |
| | `Transfer` (Mutasi) | jenis (blok / hewan), asal, ternak, tujuan, alasan (incl. Karantina), status |
| | `Handover` | serah terima shift, sesuai / selisih |
| Stok | `StockItem`, `StockCard`, `Purchase`, `Adjustment`, `Usage`, `FeedLog` | item (pakan/obat), satuan, minimum, transaksi, harga (disembunyikan dari ABK) |
| Tim | `Employee (ABK)`, `Task`, `Transition`, `Performance`, `Payroll` | status aktif/nonaktif, penempatan (dikunci saat ubah), foto bukti, verifikasi, skor KPI, gaji per periode + persetujuan |
| Pemotongan | `SlaughterBatch`, `Carcass`, `MeatProduct`, `ColdStorage`/`Location` | jadwal→proses→selesai, bobot potong/karkas, fresh→cold storage, kedaluwarsa/hampir, lokasi chiller |
| Penjualan | `Customer`, `SalesOrder`, `WeighNote (Nota Timbang)`, `Invoice`, `Receipt (Kwitansi)`, `Payment`, `DeliveryNote (Surat Jalan)`, `Shipment` | status SO: draft/diajukan/diproses/dikirim/selesai/batal; invoice: belum lunas/jatuh tempo/lunas/dibatalkan; kwitansi DP/lunas/void |
| Keuangan | `Cost`, `Revenue`, `Profitability`, `Partner` (+ kontrak, ledger, settlement) | kelompok biaya (Pembelian Ternak, Pakan, Tenaga Kerja/ABK, Obat & Vaksin, Operasional, Pemotongan, Transport), status Posted/Void, sumber manual/sistem, periode OPEN/CLOSED |
| Lain | `Notification`, `Report`, `Document` | tingkat (peringatan, info…), izin per notifikasi, 43 laporan (+ Audit Trail), format PDF/Excel/CSV |

Aturan domain yang tampak di prototipe (jadikan test):
1. **Periode CLOSED**: transaksi tidak bisa diubah langsung; koreksi lewat *Adjustment* di web (pesan galat server pada `Form-Biaya-Tutup`).
2. **Biaya sistem** (pakan, kesehatan, pemotongan, pembelian ternak) diposting otomatis → hanya-baca di aplikasi; hanya biaya manual yang bisa dibuat/diubah.
3. **Void** tidak dilakukan di aplikasi (“Void biaya dilakukan di web.”).
4. **Stok tidak boleh minus**: pemakaian/pemberian pakan melebihi stok → keadaan `lebih` (ditolak/peringatan).
5. **Bobot** di luar batas ditolak server; di dalam batas tapi janggal → tersimpan **dengan peringatan**.
6. **Koreksi bobot** wajib alasan; **Tolak tugas** wajib catatan; **Hapus catatan pakan** wajib alasan.
7. **Mutasi**: tujuan karantina/keluar karantina mengubah status ternak; mutasi lama berstatus “Dikirim” tetap ditampilkan.
8. **Pembayaran**: sebagian vs pelunasan vs **kelebihan bayar** (tiga keadaan berbeda); invoice berubah Lunas/Jatuh Tempo.
9. **Total hasil proses produk ≤ berat bahan** (keadaan `lebih` pada Proses Produk).
10. **Nama penerima wajib** saat Konfirmasi Diterima pengiriman; selisih per item/ekor memunculkan status *Diterima dengan selisih bobot*.

Aturan tambahan tentang batas fitur HP vs web (Void, Adjustment, Mutasi-terima, Mitra, label cetak, dsb.) ada di **`SCOPE-MOBILE-VS-WEB.md`** — wajib dibaca sebelum membangun aksi apa pun.

## 7. Penanganan angka & uang

- Simpan uang sebagai `Long` rupiah (tanpa desimal) — **jangan `Double`**. Bobot `BigDecimal`/`Double` 1 desimal untuk tampilan; kirim ke API sesuai kontrak.
- Format lewat `util/Format.kt` (`toRupiah()`, `toKg()`, `toPercent()`, `toAdg()`, `toIdShort()`, `idRange()`); input nominal lewat `formatNominalInput`, input desimal lewat `parseDecimalInput` (koma atau titik).
- Hitungan total (Pembelian, Sales Order, Penyesuaian Stok “selisih dihitung langsung”) dihitung **di ViewModel secara reaktif** sambil mengetik, tetapi **angka final dari server** setelah simpan.

## 8. Kualitas & uji

| Lapisan | Alat | Isi minimum |
|---|---|---|
| Unit | JUnit5 + Turbine + MockK | VM per layar: tiap baris “Varian layar”; `can()`; format rupiah/tanggal; terbilang |
| UI | Compose UI test + Robolectric | Per peran: elemen terlarang tidak ada di semantics; validasi form; sheet buka/tutup |
| Screenshot | Paparazzi/Roborazzi | Komponen inti + 1 layar per modul; bandingkan ke artboard |
| Integrasi | MockWebServer | Mapper galat → `UiError`; 401 refresh; 429 hitung mundur |
| Aksesibilitas | `ATF` / Accessibility Scanner | Target ≥ 44 dp, kontras, label |
| Lint | Detekt + ktlint + Android Lint | Larang hex warna & `dp` literal di luar `core:designsystem` (custom lint) |

CI: `./gradlew ktlintCheck detekt lintDebug testDebugUnitTest verifyPaparazziDebug assembleDebug`.

## 9. Yang HARUS ditanyakan ke tim backend/produk sebelum menulis lapisan data

> Draf jawaban untuk butir 1–3 dan 6–7 (auth, kontrak tiap modul, unggah, ekspor) sudah ada di `afms-api/docs/` (folder terpisah di luar `docs/spec/`): `API-CONVENTIONS.md`, `endpoints/NN-*.md`, dan `OPEN-QUESTIONS.md`. Statusnya **draf, belum disahkan**. Data contoh untuk `FakeRepository`: `../../dummy-data/` (di luar `docs/spec/`).

1. **Base URL & versi API.** Layar *Tentang* menampilkan “Versi server 1.9.0” dan alamat server `farmm.my.id` (dummy prototipe) — ambil dari konfigurasi build (`BuildConfig`), bukan hardcode.
2. **Skema auth**: token apa (JWT/opaque), refresh, `Retry-After`, endpoint profil yang mengembalikan `permissions[]` dan `farms[]`.
3. **Kontrak tiap modul** (list + pagination + filter + sort, detail, create/update, aksi seperti approve/void/receive). Prototipe menunjukkan *apa yang tampil*, bukan nama endpoint/field.
4. **Daftar izin untuk `management`, `cold-storage`, `auditor`.**
5. **Offline**: prototipe hanya menggambar “Tanpa koneksi” (tombol Coba lagi), **tidak** ada antrean offline. Jangan membangun offline-first tanpa keputusan produk.
6. **Upload**: foto bukti tugas, bukti bayar, dokumen ternak (batas ukuran, tipe). Unggah lewat HTTPS; jangan simpan ke galeri publik; berkas unduhan dibagikan lewat `FileProvider`.
7. **Ekspor laporan** (PDF/Excel/CSV; “Bagikan”): dibuat server atau klien? Batas 500 baris pada tampilan.
8. **Notifikasi push** (FCM)? Prototipe hanya punya daftar notifikasi dalam aplikasi.
9. **Pilih Farm**: apakah akun bisa multi-farm (sheet AFMS-013 ada, teks farm kedua masih placeholder).
10. **Bahasa Inggris**: apakah semua string perlu diterjemahkan pada rilis 1.
11. **Pertanyaan desain/produk** hasil penggabungan paket (foto bukti tugas, titik masuk AFMS-115, FAB Buat Tugas, varian Performa, beranda Tim Cold Storage): `README.md` §Pertanyaan terbuka.

## 10. Resource & string

- Semua teks UI di `strings.xml` (`values/` = id, `values-en/` = en). Gunakan **teks persis** dari `screens/*.md` (copy prototipe) sebagai nilai `id`. Dilarang membuat copy sendiri tanpa persetujuan.
- Plurals untuk jumlah (“ekor”, “transaksi”). Format placeholder bernomor: `%1$s`.
- Ikon: `ImageVector` di `core:designsystem/icons` atau `material-icons-extended` bergaya outline; ukuran 24 dp.
- Aset gambar: satu-satunya gambar adalah **logo Alfatihah Farm** (`assets/logo/`, aturan di `DESIGN.md` §13) — dipakai di Splash, Login, Tentang, dan ikon peluncur. Tidak ada foto di prototipe; ilustrasi kosong = ikon besar redup.
