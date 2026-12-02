package id.afms.mobile.ui.theme

import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Shapes
import androidx.compose.ui.unit.dp

// Sumber: DESIGN.md §5.1
object AfmsShapes {
    val Xs = RoundedCornerShape(8.dp)         // thumbnail, lencana format
    val Sm = RoundedCornerShape(10.dp)        // kotak ikon 36, butir segmen, pil h20
    val Field = RoundedCornerShape(12.dp)     // input, tombol, banner ringkas, lencana status h24
    val Card = RoundedCornerShape(14.dp)      // kartu, banner, tile aksi
    val Chip = RoundedCornerShape(18.dp)      // chip tinggi 36
    val Sheet = RoundedCornerShape(topStart = 20.dp, topEnd = 20.dp)
    val Dialog = RoundedCornerShape(20.dp)    // dialog, chip radio h40
    val Fab = RoundedCornerShape(26.dp)       // FAB tinggi 52
    val Panel = RoundedCornerShape(28.dp)     // panel login
    val Circle = CircleShape                  // avatar, pil, titik
}

val AfmsM3Shapes = Shapes(
    extraSmall = RoundedCornerShape(8.dp),
    small = RoundedCornerShape(12.dp),
    medium = RoundedCornerShape(14.dp),
    large = RoundedCornerShape(20.dp),
    extraLarge = RoundedCornerShape(28.dp),
)
