package id.afms.mobile.ui.theme

import androidx.compose.ui.graphics.Color

// Sumber: DESIGN.md §2 (diverifikasi ke prototipe AFMS Mobile). Satu-satunya tempat hex boleh ditulis.
object AfmsPalette {
    // Merek
    val Primary = Color(0xFFB84A62)
    val PrimaryDark = Color(0xFF99394E)             // teks aksen, onPrimaryContainer, keadaan ditekan
    val PrimaryContainer = Color(0xFFFDF5F7)        // latar chip/baris/kartu terpilih
    val PrimaryContainerStrong = Color(0xFFF9E5EA)  // latar kotak ikon/avatar, pil "PIC Utama"
    val PrimaryBorderSoft = Color(0xFFEBC3CC)       // garis kartu sorotan
    val PrimaryAccent = Color(0xFFCF6379)           // garis aksen dekoratif
    val ScanLine = Color(0xFFF9A8B8)                // garis pemindai QR
    val OnPrimary = Color(0xFFFFFFFF)

    // Permukaan
    val Background = Color(0xFFF8F9FB)
    val Surface = Color(0xFFFFFFFF)
    val SurfaceWarm = Color(0xFFFBF7F2)             // kepala beranda, panel login
    val SurfaceWarmBorder = Color(0xFFEDE4D8)
    val SurfaceSubtle = Color(0xFFF9FAFB)           // kartu void/batal, baris total
    val SurfaceMuted = Color(0xFFF3F4F6)            // lencana netral, field terkunci
    val SurfaceSegment = Color(0xFFEEF0F3)          // kontrol segmen, lintasan progress, skeleton
    val DisabledContainer = Color(0xFFE5E7EB)
    val CameraBackground = Color(0xFF111827)
    val PdfCanvas = Color(0xFFE5E7EB)

    // Garis
    val Outline = Color(0xFFE5E7EB)                 // kartu, app bar, bilah bawah
    val Divider = Color(0xFFEEF0F3)                 // pemisah baris dalam kartu
    val InputBorder = Color(0xFF8A92A0)             // field, tombol garis-tepi netral, radio kosong
    val OutlineStrong = Color(0xFFD1D5DB)           // chip tak terpilih, pegangan sheet, field terkunci

    // Teks
    val TextPrimary = Color(0xFF1F2937)
    val TextStrong = Color(0xFF374151)
    val TextSecondary = Color(0xFF4B5563)
    val TextTertiary = Color(0xFF6B7280)
    val TextOnWarm = Color(0xFF5B6472)
    val TextDisabled = Color(0xFF9CA3AF)
    val Scrim = Color(0xFF111827)                   // pakai alpha 0.5f

    // Semantik: container / content / border / onContainer (teks gelap di atas container)
    val SuccessContainer = Color(0xFFECFDF5); val SuccessContent = Color(0xFF047857)
    val SuccessBorder = Color(0xFFA7F3D0); val SuccessOnContainer = Color(0xFF065F46)
    val WarningContainer = Color(0xFFFFFBEB); val WarningContent = Color(0xFFB45309)
    val WarningBorder = Color(0xFFFDE68A); val WarningOnContainer = Color(0xFF78350F)
    val ErrorContainer = Color(0xFFFEF2F2); val ErrorContent = Color(0xFFB91C1C)
    val ErrorBorder = Color(0xFFFECACA); val ErrorOnContainer = Color(0xFF7F1D1D)
    val InfoContainer = Color(0xFFF0F9FF); val InfoContent = Color(0xFF0369A1)
    val InfoBorder = Color(0xFFBAE6FD); val InfoOnContainer = Color(0xFF0C4A6E)
    val NeutralContainer = Color(0xFFF3F4F6); val NeutralContent = Color(0xFF374151)

    // Avatar inisial (latar to teks); pilih stabil dari id orang, nonaktif selalu AvatarInactive
    val AvatarTones = listOf(
        Color(0xFFE0E7FF) to Color(0xFF3730A3),
        Color(0xFFFCE7F3) to Color(0xFF9D174D),
        Color(0xFFE0F2FE) to Color(0xFF075985),
    )
    val AvatarInactive = Color(0xFFF3F4F6) to Color(0xFF4B5563)

    // Garis tile status (peta blok kandang)
    val DangerTileBorder = Color(0xFFFCA5A5)
    val WarningTileBorder = Color(0xFFFCD34D)
    val SuccessTileBorder = Color(0xFF6EE7B7)
}
