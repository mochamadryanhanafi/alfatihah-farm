package id.afms.mobile.ui.theme

import androidx.compose.material3.Typography
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.googlefonts.Font
import androidx.compose.ui.text.googlefonts.GoogleFont
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import id.afms.mobile.R

// Sumber: DESIGN.md §3.
// Butuh: implementation("androidx.compose.ui:ui-text-google-fonts") + res/values/font_certs.xml
// (atau bundel inter_regular/medium/semibold/bold/medium_italic.ttf ke res/font dan ganti FontFamily di bawah).
private val provider = GoogleFont.Provider(
    providerAuthority = "com.google.android.gms.fonts",
    providerPackage = "com.google.android.gms",
    certificates = R.array.com_google_android_gms_fonts_certs,
)
private val inter = GoogleFont("Inter")
val InterFamily = FontFamily(
    Font(googleFont = inter, fontProvider = provider, weight = FontWeight.Normal),
    Font(googleFont = inter, fontProvider = provider, weight = FontWeight.Medium),
    Font(googleFont = inter, fontProvider = provider, weight = FontWeight.SemiBold),
    Font(googleFont = inter, fontProvider = provider, weight = FontWeight.Bold),
)

// Semua gaya memakai angka tabular ("tnum").
private fun t(size: Int, line: Int, w: FontWeight) = TextStyle(
    fontFamily = InterFamily, fontSize = size.sp, lineHeight = line.sp, fontWeight = w,
    fontFeatureSettings = "tnum",
)

/** Token di luar skala M3 (angka besar, kartu, lencana, nav). */
object AfmsText {
    val DisplayWeigh = t(36, 44, FontWeight.Bold)       // masukan bobot timbang
    val DisplayL = t(34, 42, FontWeight.Bold)           // berat stok Detail Produk
    val DisplayM = t(30, 38, FontWeight.Bold)           // total order, sisa tagihan
    val DisplayS = t(28, 36, FontWeight.Bold)           // angka kartu sorotan
    val Kpi = t(26, 32, FontWeight.Bold)                // statistik beranda
    val KpiSmall = t(22, 30, FontWeight.Bold)           // grid 2x2
    val TitleScreenLarge = t(22, 28, FontWeight.Bold)   // judul tab utama
    val Greeting = t(22, 28, FontWeight.SemiBold)       // nama di beranda
    val TitleCard = t(17, 24, FontWeight.Bold)          // nama utama kartu detail
    val TitleItem = t(16, 22, FontWeight.Bold)          // kode/judul kartu daftar
    val Number = t(15, 20, FontWeight.SemiBold)         // nilai kunci-nilai
    val Overline = t(13, 18, FontWeight.SemiBold).copy(letterSpacing = 0.06.em) // tampilkan .uppercase()
    val Chip = t(13, 18, FontWeight.SemiBold)
    val Caption = t(12, 16, FontWeight.Normal)          // bantuan field, meta daftar
    val Badge = t(12, 16, FontWeight.SemiBold)          // lencana status h24
    val Pill = t(11, 14, FontWeight.SemiBold)           // pil kecil h22
    val NavLabel = t(11, 14, FontWeight.Medium)         // label bottom nav tak aktif
}

val AfmsTypography = Typography(
    headlineSmall = t(22, 28, FontWeight.SemiBold),
    titleLarge = t(20, 28, FontWeight.SemiBold),      // judul app bar
    titleMedium = t(18, 24, FontWeight.SemiBold),     // judul sheet & dialog
    titleSmall = t(16, 22, FontWeight.SemiBold),
    bodyLarge = t(15, 20, FontWeight.Normal),         // isi field
    bodyMedium = t(14, 20, FontWeight.Normal),
    bodySmall = t(13, 18, FontWeight.Normal),         // keterangan, pesan galat
    labelLarge = t(15, 20, FontWeight.SemiBold),      // tombol
    labelMedium = t(13, 18, FontWeight.SemiBold),     // chip, tab
    labelSmall = t(11, 14, FontWeight.Medium),
)
