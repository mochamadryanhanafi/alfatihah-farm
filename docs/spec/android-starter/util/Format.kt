package id.afms.mobile.util

import java.text.DecimalFormat
import java.text.DecimalFormatSymbols
import java.time.LocalDate
import java.time.LocalDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

// Sumber: DESIGN.md §4. Butuh minSdk 26 (java.time) atau core library desugaring.
private val ID = Locale.forLanguageTag("id-ID")
private val symbols = DecimalFormatSymbols(ID)                  // titik ribuan, koma desimal
private val rupiahFmt = DecimalFormat("#,##0", symbols)
private val oneDecimalFmt = DecimalFormat("#,##0.0", symbols)
private val threeDecimalFmt = DecimalFormat("#,##0.000", symbols)
private const val MINUS = "−"                              // minus tipografis
val WIB: ZoneId = ZoneId.of("Asia/Jakarta")

private fun String.typoMinus() = replace("-", MINUS)

/** 3850000 -> "Rp 3.850.000". Uang selalu Long rupiah — jangan Double. */
fun Long.toRupiah(): String = "Rp ${rupiahFmt.format(this)}".typoMinus()

/** 160000 -> "Rp 160.000/kg" */
fun Long.toRupiahPerKg(): String = "${toRupiah()}/kg"

/** 38.5 -> "38,5 kg" · -0.3 -> "−0,3 kg" */
fun Double.toKg(): String = "${oneDecimalFmt.format(this)} kg".typoMinus()

/** 29.7 -> "29,7%" */
fun Double.toPercent(): String = "${oneDecimalFmt.format(this)}%".typoMinus()

/** 0.116 -> "0,116" (ADG) */
fun Double.toAdg(): String = threeDecimalFmt.format(this).typoMinus()

// Singkatan bulan tetap sesuai prototipe (tidak bergantung locale perangkat). Agustus = "Agt".
private val bulan = listOf("Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des")

/** 2026-11-13 -> "13 Nov 2026" */
fun LocalDate.toIdShort(): String = "$dayOfMonth ${bulan[monthValue - 1]} $year"

/** 2026-11-13T10:42 -> "13 Nov 2026 10.42" (jam memakai titik) */
fun LocalDateTime.toIdShort(): String =
    "${toLocalDate().toIdShort()} ${"%02d".format(hour)}.${"%02d".format(minute)}"

/** 1–13 Nov 2026 · 28 Okt–3 Nov 2026 · 28 Des 2026–3 Jan 2027 (tanda pisah en) */
fun idRange(start: LocalDate, end: LocalDate): String = when {
    start.year != end.year -> "${start.toIdShort()}–${end.toIdShort()}"
    start.month != end.month -> "${start.dayOfMonth} ${bulan[start.monthValue - 1]}–${end.toIdShort()}"
    else -> "${start.dayOfMonth}–${end.toIdShort()}"
}

/** Form saring laporan: "01/11/2026" */
val FilterDate: DateTimeFormatter = DateTimeFormatter.ofPattern("dd/MM/yyyy")
val IsoDate: DateTimeFormatter = DateTimeFormatter.ISO_LOCAL_DATE

/** "INV-2026-10-0019" · "SERAH-TERIMA-2026-11-0003" -> true */
fun isDocNumber(s: String) = Regex("^[A-Z]{2,6}(-[A-Z]{2,6})?-\\d{4}-\\d{2}-\\d{4}$").matches(s)

/** Input nominal: ambil digit saja, buang nol di depan, tampilkan titik ribuan saat mengetik. */
fun formatNominalInput(raw: String): String {
    val d = raw.filter(Char::isDigit).trimStart('0')
    return d.reversed().chunked(3).joinToString(".").reversed()
}

/** Input desimal (bobot, jumlah): terima koma ATAU titik sebagai desimal. "38,5" / "38.5" -> 38.5 */
fun parseDecimalInput(raw: String): Double? = raw.trim().replace(',', '.').toDoubleOrNull()
