# COMPONENTS.md — Katalog komponen bersama (Jetpack Compose)

Bangun **sekali** di `core:designsystem`, pakai di semua modul. Spesifikasi visual mengacu `DESIGN.md`; di sini fokus pada **API Kotlin**, perilaku, dan aksesibilitas. Nama komponen memakai awalan `Afms`.

> Aturan: tidak ada composable fitur yang menulis warna hex, ukuran atau radius langsung. Semua dari `AfmsTheme`/`AfmsPalette`/`Dimens`/`AfmsShapes`/`AfmsText` (`android-starter/ui/theme`). Ukuran & warna persis tiap komponen: `DESIGN.md` §7; bila dokumen `rinci/NN` menyebut nilai lebih rinci untuk satu layar, nilai itu yang dipakai di layar tersebut.

---

## 1. Struktur & kerangka

### 1.1 `AfmsScreenScaffold`
```kotlin
@Composable fun AfmsScreenScaffold(
    title: String,
    onBack: (() -> Unit)? = null,           // null = tanpa tombol kembali (layar tab)
    navIcon: NavIcon = NavIcon.Back,        // Back = panah (daftar/detail) · Close = ✕ "Tutup" (form/wizard)
    subtitle: String? = null,               // mis. nomor dokumen di app bar dua baris (12/16)
    headerExtra: (@Composable ColumnScope.() -> Unit)? = null, // mis. baris chip periode di dalam app bar
    bottomBar: (@Composable () -> Unit)? = null,               // AfmsBottomNav bila layar tingkat-modul
    fab: (@Composable () -> Unit)? = null,
    snackbarHost: @Composable () -> Unit = {},
    content: @Composable (PaddingValues) -> Unit,
)
```
- App bar: tinggi 56 + `statusBarsPadding()`, latar putih, border bawah 1 dp `outlineVariant`; judul `titleLarge` (20/28 600; 20/26 bila ada subjudul); tombol navigasi 44×44 radius 12 (`contentDescription="Kembali"` atau `"Tutup"`).
- Konten dalam `LazyColumn`/`Column` dengan padding horizontal 16, gap antarkartu 8 / antarblok 12, **padding bawah 120** bila ada FAB/bottom nav.
- `bottomBar` juga dipakai untuk **`AfmsBottomActionBar`** (layar detail/form): latar putih, garis atas 1 dp, padding `12 16 12` + `navigationBarsPadding()`; pasangan tombol sekunder `weight(1f)` + primer `weight(1.5f)` kecuali disebut sama lebar.
- `Modifier.imePadding()` untuk layar berform.

### 1.2 `AfmsBottomNav`
```kotlin
enum class NavTab { Beranda, Modul, Laporan, Tugas, Akun }
enum class NavCenter { Aksi, Scan, None }
enum class NavSlot4 { Laporan, Tugas, None }

@Composable fun AfmsBottomNav(
    active: NavTab, center: NavCenter = NavCenter.Aksi, slot4: NavSlot4 = NavSlot4.Laporan,
    onNavigate: (NavTab) -> Unit, onCenter: () -> Unit,
)
```
Urutan: Beranda · Modul · tengah · slot4 · Akun. Aktif: warna `primary`, bobot 600, indikator 28×3. `contentDescription` grup “Navigasi utama”; tombol tengah “Aksi cepat” / “Scan QR”. Tinggi konten ±64 + `navigationBarsPadding()`.

### 1.3 `AfmsModalSheet`
```kotlin
@Composable fun AfmsModalSheet(
    title: String, onDismiss: () -> Unit,
    dismissOnScrim: Boolean = true,
    content: @Composable ColumnScope.() -> Unit,
)
```
`ModalBottomSheet` dengan `shape = AfmsShapes.Sheet`, `containerColor = surface`, `scrimColor = Scrim.copy(0.5f)`, `tonalElevation = 0`, handle 36×4 `#D1D5DB`, header: judul 18/24 600 + tombol tutup 44×44. Padding konten `8 16 12` + inset navigasi. Jangan tutup via scrim bila ada input belum disimpan.

### 1.4 `AfmsConfirmDialog`
```kotlin
@Composable fun AfmsConfirmDialog(
    title: String, message: String, confirmLabel: String, onConfirm: () -> Unit,
    dismissLabel: String = "Batal", onDismiss: () -> Unit, destructive: Boolean = false,
)
```
Dialog kustom: margin samping 24, radius 20, padding 20, judul `titleMedium`, isi 14/20 `TextSecondary`, dua tombol h48 sama lebar gap 8; aksi bahaya (Keluar, Hapus) tombol merah. Contoh teks: Konfirmasi Keluar, Tandai Sembuh, Tandai dibayar, Submit Sales Order, Konfirmasi Berangkat, Konfirmasi Diterima.

---

## 2. Input

### 2.1 `AfmsTextField`
```kotlin
@Composable fun AfmsTextField(
    label: String, value: String, onValueChange: (String) -> Unit,
    modifier: Modifier = Modifier, optional: Boolean = false,   // menambah " (opsional)" pada label
    placeholder: String? = null, helper: String? = null, error: String? = null,
    keyboardType: KeyboardType = KeyboardType.Text, leadingText: String? = null, // "Rp"
    singleLine: Boolean = true, minLines: Int = 1, enabled: Boolean = true,
)
```
Tinggi 48 (textarea 2–3 baris: 68 / 88), radius 12, border 1 dp `inputBorder` → 2 dp `error` bila `error != null` (+ pesan 13/18 di bawah, `liveRegion`), fokus 2 dp `primary`. Label di atas (13/18 500 `TextStrong`) di luar kotak, jarak 6. Parameter tambahan: `warning: String?` (garis 2 dp `#B45309` + latar `#FFFBEB`), `locked: Boolean` (latar `#F3F4F6`, garis `#D1D5DB`), `trailingText: String?` (sufiks satuan `kg`, `ekor`, `set`).

### 2.2 `AfmsNominalField`
Turunan `AfmsTextField` dengan `leadingText="Rp"`, keyboard `Number`, memformat live `formatNominalInput` (titik ribuan), menyimpan `Long`. Validasi umum: “Nominal wajib diisi dan lebih dari 0.”

### 2.2b `AfmsDecimalField`
Untuk bobot/jumlah: keyboard `Decimal`, menerima koma **dan** titik (`parseDecimalInput`), sufiks satuan. Varian besar `AfmsText.DisplayWeigh` (36/44) untuk masukan bobot timbang.

### 2.3 `AfmsSearchField`
Placeholder spesifik layar (mis. “Cari nomor, keterangan, atau eartag…”), ikon cari di kiri, tombol hapus saat terisi, **debounce 300 ms**, `imeAction=Search`. `contentDescription` = teks placeholder tanpa elipsis.

### 2.4 `AfmsSelectField`
Tombol berbentuk field (tinggi 48) yang membuka `AfmsModalSheet` berisi `AfmsRadioRow`; menampilkan nilai terpilih atau placeholder (“Pilih kategori”, warna `textTertiary`). Galat: “Kategori biaya wajib dipilih.”

### 2.4b `AfmsPickerSheet`
```kotlin
@Composable fun <T> AfmsPickerSheet(
    title: String, items: List<PickerItem<T>>, onDismiss: () -> Unit,
    selected: Set<T> = emptySet(), multi: Boolean = false,
    searchPlaceholder: String? = null, onSearch: ((String) -> Unit)? = null,
    state: PickerState = PickerState.Content,          // Loading · Error · Empty · Content
    onConfirm: (Set<T>) -> Unit,
)
data class PickerItem<T>(val key: T, val title: String, val supporting: String? = null, val trailing: String? = null, val enabled: Boolean = true)
```
Sheet pemilih generik untuk semua field pemilih tanpa artboard sendiri (ABK, PIC, jobdesk, jabatan, kandang, blok, ternak, customer, supplier, produk, mitra). Tunggal: ketuk = pilih & tutup. Jamak: tombol `Pilih {n}`. Spesifikasi: `rinci/15-desain-pelengkap.md` §P-02.

### 2.5 `AfmsRadioRow`, `AfmsSegmented`, `AfmsSwitchRow`, `AfmsDateField`
- `AfmsRadioRow(label, supporting, selected, onClick)` — min 56, radius 14, border 1 (`primary` + latar `#FDF5F7` bila terpilih), radio kustom (cincin 7 dp `primary` bila aktif, 2 dp `inputBorder` bila tidak).
- `AfmsSegmentedControl(options, selected, onSelect)` — kontrol segmen **tampilan**: wadah `#EEF0F3` radius 12 padding 3–4; butir h38 r10; aktif putih + bayangan tipis, teks `PrimaryDark` 600.
- `AfmsSegmentedButtons(options, selected, onSelect)` — segmen 2–3 tombol **di form**: tombol h48 r12 berjajar gap 8; terpilih garis 2 dp `primary`, latar `#FDF5F7`.
- `AfmsRadioChips(options, selected, onSelect)` — chip radio form h40 r20; terpilih garis 2 dp `primary`.
- `AfmsCheckbox` — 24 dp r6; terpilih latar `primary` + centang putih.
- `AfmsDateField` — tampil `d MMM yyyy`; membuka `DatePickerDialog`; teks bantu mis. “Harus berada di periode yang masih terbuka.”

---

## 3. Navigasi lokal & filter

### 3.1 `AfmsFilterChips`
```kotlin
@Composable fun <T> AfmsFilterChips(
    items: List<ChipItem<T>>, selected: T, onSelect: (T) -> Unit, modifier: Modifier = Modifier,
)  // LazyRow, gap 8, padding horizontal 16 (atau 10 di app bar), tinggi 36
data class ChipItem<T>(val key: T, val label: String)
```
Contoh set: Periode di Biaya (`Semua · Bulan Ini · Bulan Lalu · Tahun Ini · Pilih Tanggal`; layar lain memakai set periode sendiri — baca `screens/*.md`), Status (`Semua · Posted · Void`), Kelompok biaya (Pembelian Ternak, Pakan, Tenaga Kerja/ABK, Operasional, …).

### 3.2 `AfmsTabs`
Dua gaya — ikuti artboard layarnya: **tab pil** (sama gaya chip) atau **`AfmsUnderlineTabs`** (h44, garis bawah 3 dp `primary`, aktif `PrimaryDark` 600, tak aktif `TextSecondary` 500); dipakai di Detail Ternak (Ringkasan/Bobot/Kesehatan/Mutasi/Dokumen), Detail Mitra (Ternak aktif/Kontrak/Ledger), Detail ABK (Tugas/Perpindahan/Gaji — Gaji hanya izin `payroll.view`), Tugas (Tugas Saya/Semua), Customer (Riwayat Invoice/Sales Order), Jasa & Pupuk (Aqiqah/Pupuk).

---

## 4. Tampilan data

### 4.1 `AfmsCard` / `AfmsListCard`
```kotlin
@Composable fun AfmsCard(modifier: Modifier = Modifier, onClick: (() -> Unit)? = null, content: @Composable ColumnScope.() -> Unit)
@Composable fun AfmsListCard(title: String, subtitle: String?, trailingPrimary: String?, trailingSecondary: String?, badge: StatusUi?, onClick: () -> Unit)
```
Putih, border 1 dp `outlineVariant`, radius 14, padding 12×14, **tanpa elevasi**. Min tinggi 56 saat dapat disentuh. Kode dokumen `PrimaryDark` 16/22 700. Varian `voided = true`: latar `SurfaceSubtle`, judul & nominal abu dan dicoret.

### 4.2 `AfmsKpiCard`
Label (11–12, `textSecondary`) · nilai (`AfmsText.Kpi`/`KpiSmall`, tnum) · keterangan (12). Varian *peringatan* memakai border/latar semantik.

### 4.3 `StatusBadge`
```kotlin
enum class Tone { Success, Warning, Info, Neutral, Danger }
data class StatusUi(val label: String, val tone: Tone)
@Composable fun StatusBadge(status: StatusUi)   // h24 r12, padding 10, titik 6 + teks 12/16 600, container+content semantik
@Composable fun SmallPill(text: String, tone: Tone) // h22 r11 (atau h20 r10), padding 8, 11/14 600, tanpa titik
```
Pemetaan kunci→label→tone per layar ada di `STATUS-ENUM.md`.

### 4.4 `AfmsBanner`
```kotlin
@Composable fun AfmsBanner(tone: Tone, text: String, modifier: Modifier = Modifier, action: (@Composable () -> Unit)? = null)
```
Radius 14 padding 12×14 (versi ringkas: radius 12 padding 10×12), border 1 semantik, ikon 20 di kiri, teks 13/18 dengan kata kunci awal tebal. `role=status` → `liveRegion=Polite`; `role=alert` → `Assertive`.

### 4.5 `AfmsEmptyState`, `AfmsSkeleton`, `AfmsErrorState`
- `AfmsEmptyState(icon, title, message, actionLabel?, onAction?)` — ikon garis 48 `#6B7280`, judul 16/22 600, isi 14/20 maks. lebar 290, rata tengah; aksi opsional (disembunyikan bila peran tak boleh).
- `AfmsSkeleton` — blok `#EEF0F3` radius 14, berdenyut halus; tinggi mengikuti kartu asli (hindari lompatan layout).
- `AfmsErrorState(variant: StatusVariant, onAction)` — memetakan 7 varian `Status-Umum` (`NAVIGATION.md` §5).

### 4.6 `KeyValueCard`, `SummaryStrip`, `SectionHeader`, `DocumentLinkRow`, `ListFooter`, `AfmsProgressBar`, `Timeline`
- `KeyValueCard(rows)` / `KeyValueRow(label, value, link=false)` — baris min 48, padding `8 14`, label 14/20 `TextSecondary`, nilai 15/20 600 rata kanan *tnum*, pemisah `Divider`; nilai kosong `—`; nilai tautan `PrimaryDark`.
- `SummaryStrip(items)` — 2–4 kolom dalam satu kartu, dipisah `Divider`; label 11/14, nilai 15–16/22 700.
- `SectionHeader(title, count?, action?)` — gaya `AfmsText.Overline` (13/18 600 UPPERCASE); penghitung kanan 12/16 atau tautan aksi.
- `DocumentLinkRow(kind, code, status, onClick?)` — min 56–76, kode + keterangan + pil status + chevron; tanpa chevron & tidak dapat diketuk bila peran tak boleh membuka.
- `ListFooter(text)` — 13/18 `TextTertiary` tengah: `Menampilkan N dari M …`.
- `AfmsProgressBar(fraction, complete=false)` — tinggi 4–8, lintasan `#EEF0F3`, isi `primary` (hijau bila penuh).
- `Timeline(steps)` — garis waktu status (Detail Tugas, Detail Sales Order “alur dokumen”).

---

## 5. Aksi

### 5.1 `AfmsButton`
```kotlin
enum class ButtonKind { Primary, OutlinedPrimary, Secondary, Danger, OutlinedDanger, Success, Text }
@Composable fun AfmsButton(text: String, onClick: () -> Unit, modifier: Modifier = Modifier,
    kind: ButtonKind = ButtonKind.Primary, loading: Boolean = false, enabled: Boolean = true, leadingIcon: ImageVector? = null)
```
Tinggi 48 (aksi besar 56), radius 12 (14 untuk 56), teks 15/20 600. `Secondary` = garis 1 dp `InputBorder` + teks `TextPrimary`; `OutlinedPrimary` = garis `primary` + teks `PrimaryDark`; `Success` = latar `#047857`. `loading=true` → spinner putih 20 + label proses dari dokumen layar (mis. “Memproses…”), klik dinonaktifkan. Hindari tombol nonaktif abu-abu untuk validasi: biarkan aktif, lalu tampilkan galat saat dikirim (pola prototipe: `dicoba` → tampilkan semua galat).

### 5.2 `AfmsFab`
`ExtendedFloatingActionButton` tinggi 52, radius 26, `primary`, ikon `+` 22 + label 15/20 600 (“Catat Biaya”, “Tambah ABK”, “Buat Sales Order”), kanan 16, **16 dp di atas bottom nav**; satu dari dua elemen yang boleh berbayang (`0 6 16 rgba(31,41,55,0.22)`). Tampil hanya bila `can(izin)`.

### 5.3 `AfmsSwipeActionCard`
Geser kiri → aksi tersembunyi (contoh: **Koreksi** pada kartu hasil timbang). Sediakan juga tombol alternatif (aksesibilitas): menu ⋮ atau tombol kecil.

### 5.4 `AfmsOverflowMenu`
Menu ⋮ “Tindakan Lain” (Detail Ternak, Stok & Persediaan) — `DropdownMenu`/sheet daftar aksi, item bahaya berwarna merah.

---

## 6. Khusus domain

| Komponen | Dipakai di | Catatan |
|---|---|---|
| `EartagChip` / `EartagField` | Timbang, Catat Kesehatan, Mutasi, Biaya | Format `DMB-####`; cari→ “Ternak dengan eartag … tidak ditemukan.” |
| `StepIndicator(step,total)` | Buat Mutasi (3), Buat Sales Order (4) | Langkah: satu/dua/tiga/empat |
| `PhotoProofPicker` | Selesaikan Tugas (foto bukti + catatan) | CameraX/`PickVisualMedia`; kompres ≤ 1280 px |
| `QrScannerView` | Scan QR | CameraX + ML Kit; bingkai + scrim 60% |
| `DocumentViewer` | Penampil Dokumen (invoice, nota timbang, kwitansi, surat jalan 2 hlm) | Zoom 100/150%; Unduh; keadaan memuat/gagal |
| `TerbilangText` | Invoice, Kwitansi | Fungsi `Long.toTerbilang()` ("delapan juta enam ratus ribu rupiah") |
| `RoleGate(permission)` | Semua | Lihat `RBAC.md` §7 |
| `AfmsLogo(width)` | Splash (280), Login (280), Tentang (232) | `Image(painterResource(R.drawable.logo_alfatihah_farm))`, rasio dikunci 280 : 106, `ContentScale.Fit`, `contentDescription = "Alfatihah Farm"`; tanpa tint/bayangan; hanya di atas permukaan putih — `DESIGN.md` §13 |
| `ReportTable` | Tampilan Laporan | Tabel scroll horizontal, lanskap, batas 500 baris (“Lebih dari 500 baris”) |

---

## 7. Uji komponen
- Satu `@Preview` per komponen × state (normal, error, disabled, loading).
- Uji `semantics`: label, peran, `error`, `selected`.
- Uji ukuran sentuh minimal 44 dp (`assertTouchHeightIsAtLeast(44.dp)`).
- Golden/screenshot test (Paparazzi atau Roborazzi) untuk komponen inti — bandingkan dengan artboard di `prototype-src`.
