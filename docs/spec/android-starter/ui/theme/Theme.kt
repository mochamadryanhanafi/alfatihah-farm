package id.afms.mobile.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

/** DESIGN.md §2.4 — container (latar), content (teks/ikon), border, onContainer (teks gelap di atas container). */
@Immutable
data class SemanticColor(val container: Color, val content: Color, val border: Color, val onContainer: Color)

@Immutable
data class AfmsColors(
    val success: SemanticColor, val warning: SemanticColor,
    val info: SemanticColor, val neutral: SemanticColor, val danger: SemanticColor,
    val primaryDark: Color, val primaryContainerStrong: Color,
    val warmSurface: Color, val warmBorder: Color, val textOnWarm: Color,
    val surfaceSubtle: Color, val surfaceMuted: Color, val segment: Color, val divider: Color,
    val inputBorder: Color, val outlineStrong: Color,
    val textStrong: Color, val textTertiary: Color, val textDisabled: Color, val disabledContainer: Color,
)

private val Light = AfmsColors(
    success = SemanticColor(AfmsPalette.SuccessContainer, AfmsPalette.SuccessContent, AfmsPalette.SuccessBorder, AfmsPalette.SuccessOnContainer),
    warning = SemanticColor(AfmsPalette.WarningContainer, AfmsPalette.WarningContent, AfmsPalette.WarningBorder, AfmsPalette.WarningOnContainer),
    info = SemanticColor(AfmsPalette.InfoContainer, AfmsPalette.InfoContent, AfmsPalette.InfoBorder, AfmsPalette.InfoOnContainer),
    neutral = SemanticColor(AfmsPalette.NeutralContainer, AfmsPalette.NeutralContent, AfmsPalette.Outline, AfmsPalette.NeutralContent),
    danger = SemanticColor(AfmsPalette.ErrorContainer, AfmsPalette.ErrorContent, AfmsPalette.ErrorBorder, AfmsPalette.ErrorOnContainer),
    primaryDark = AfmsPalette.PrimaryDark, primaryContainerStrong = AfmsPalette.PrimaryContainerStrong,
    warmSurface = AfmsPalette.SurfaceWarm, warmBorder = AfmsPalette.SurfaceWarmBorder, textOnWarm = AfmsPalette.TextOnWarm,
    surfaceSubtle = AfmsPalette.SurfaceSubtle, surfaceMuted = AfmsPalette.SurfaceMuted,
    segment = AfmsPalette.SurfaceSegment, divider = AfmsPalette.Divider,
    inputBorder = AfmsPalette.InputBorder, outlineStrong = AfmsPalette.OutlineStrong,
    textStrong = AfmsPalette.TextStrong, textTertiary = AfmsPalette.TextTertiary,
    textDisabled = AfmsPalette.TextDisabled, disabledContainer = AfmsPalette.DisabledContainer,
)

val LocalAfmsColors = staticCompositionLocalOf { Light }
val MaterialTheme.afms: AfmsColors @Composable get() = LocalAfmsColors.current

// DESIGN.md §2.6
private val scheme = lightColorScheme(
    primary = AfmsPalette.Primary, onPrimary = AfmsPalette.OnPrimary,
    primaryContainer = AfmsPalette.PrimaryContainer, onPrimaryContainer = AfmsPalette.PrimaryDark,
    secondary = AfmsPalette.TextStrong, onSecondary = Color.White,
    secondaryContainer = AfmsPalette.SurfaceMuted, onSecondaryContainer = AfmsPalette.TextStrong,
    tertiary = AfmsPalette.InfoContent, tertiaryContainer = AfmsPalette.InfoContainer,
    background = AfmsPalette.Background, onBackground = AfmsPalette.TextPrimary,
    surface = AfmsPalette.Surface, onSurface = AfmsPalette.TextPrimary,
    surfaceVariant = AfmsPalette.SurfaceSegment, onSurfaceVariant = AfmsPalette.TextSecondary,
    outline = AfmsPalette.InputBorder, outlineVariant = AfmsPalette.Outline,
    error = AfmsPalette.ErrorContent, onError = Color.White,
    errorContainer = AfmsPalette.ErrorContainer, onErrorContainer = AfmsPalette.ErrorOnContainer,
    scrim = AfmsPalette.Scrim,
)

/** Rilis 1: hanya tema terang (prototipe tidak punya mode gelap; tanpa dynamic color). */
@Composable
fun AfmsTheme(content: @Composable () -> Unit) {
    CompositionLocalProvider(LocalAfmsColors provides Light) {
        MaterialTheme(colorScheme = scheme, typography = AfmsTypography, shapes = AfmsM3Shapes, content = content)
    }
}
