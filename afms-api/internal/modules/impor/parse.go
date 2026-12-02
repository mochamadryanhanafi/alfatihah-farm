package impor

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Pembantu penguraian sel: desimal (koma/titik, sama dengan parseDecimalInput Android), rupiah, tanggal, boolean.

var (
	numRe    = regexp.MustCompile(`^[0-9]+([.,][0-9]+)?$`)
	isoRe    = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})([T ].*)?$`)
	dmyRe    = regexp.MustCompile(`^(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{4})$`)
	ymdSlash = regexp.MustCompile(`^(\d{4})/(\d{1,2})/(\d{1,2})$`)
	namedRe  = regexp.MustCompile(`^(\d{1,2})\s+([A-Za-z]+)\.?\s+(\d{4})$`)
	serialRe = regexp.MustCompile(`^\d+(\.\d+)?$`)
)

var monthNames = map[string]int{
	"jan": 1, "januari": 1, "january": 1, "feb": 2, "februari": 2, "february": 2, "mar": 3, "maret": 3, "march": 3,
	"apr": 4, "april": 4, "mei": 5, "may": 5, "jun": 6, "juni": 6, "june": 6, "jul": 7, "juli": 7, "july": 7,
	"agt": 8, "agu": 8, "agustus": 8, "aug": 8, "august": 8, "sep": 9, "sept": 9, "september": 9,
	"okt": 10, "oktober": 10, "oct": 10, "october": 10, "nov": 11, "november": 11, "des": 12, "desember": 12, "dec": 12, "december": 12,
}

// parseDecimal membaca angka desimal dengan koma atau titik. Bila memuat keduanya, pemisah terakhir adalah desimal
// dan yang lain ribuan; titik tunggal diperlakukan desimal ("38.5" = 38,5).
func parseDecimal(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, false
	}
	lastDot, lastComma := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
	switch {
	case lastDot >= 0 && lastComma >= 0:
		if lastComma > lastDot { // 1.234,5
			s = strings.ReplaceAll(s, ".", "")
			s = strings.Replace(s, ",", ".", 1)
		} else { // 1,234.5
			s = strings.ReplaceAll(s, ",", "")
		}
	case lastComma >= 0:
		if strings.Count(s, ",") > 1 { // 1,234,567
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.Replace(s, ",", ".", 1)
		}
	case strings.Count(s, ".") > 1: // 1.234.567
		s = strings.ReplaceAll(s, ".", "")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// parseKgToGram: "38,5" → 38500. Menolak <= 0 dan di atas 1.000.000 kg.
func parseKgToGram(s string) (int64, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), "kg"))
	f, ok := parseDecimal(s)
	if !ok || f <= 0 || f > 1_000_000 {
		return 0, false
	}
	return int64(math.Round(f * 1000)), true
}

// parseKgToGramAllowZero seperti parseKgToGram tetapi menerima 0 (kolom master data opsional).
func parseKgToGramAllowZero(s string) (int64, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), "kg"))
	f, ok := parseDecimal(s)
	if !ok || f < 0 || f > 1_000_000 {
		return 0, false
	}
	return int64(math.Round(f * 1000)), true
}

// parseMoney membaca rupiah utuh: "Rp 2.500.000", "2500000", "2,500,000.00", "2.500.000,00".
func parseMoney(s string) (int64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "idr")
	s = strings.TrimPrefix(strings.TrimSpace(s), "rp")
	s = strings.TrimSpace(strings.TrimSuffix(strings.ReplaceAll(s, " ", ""), ",-"))
	if s == "" || strings.HasPrefix(s, "-") {
		return 0, false
	}
	// Satu jenis pemisah dengan tepat 3 angka di belakangnya = ribuan ("2.500", "2,500").
	if numRe.MatchString(s) {
		for _, sep := range []string{".", ","} {
			if strings.Count(s, sep) == 1 {
				if i := strings.Index(s, sep); len(s)-i-1 == 3 && !strings.Contains(s, otherSep(sep)) {
					s = strings.Replace(s, sep, "", 1)
				}
			}
		}
	}
	f, ok := parseDecimal(s)
	if !ok || f < 0 || f > 1e12 {
		return 0, false
	}
	return int64(math.Round(f)), true
}

func otherSep(s string) string {
	if s == "." {
		return ","
	}
	return "."
}

// parseInt membaca bilangan bulat (boleh "12", "12.0").
func parseInt(s string) (int64, bool) {
	f, ok := parseDecimal(s)
	if !ok || f != math.Trunc(f) || math.Abs(f) > 1e12 {
		return 0, false
	}
	return int64(f), true
}

// parseBool: ya/tidak, true/false, 1/0, aktif/nonaktif, y/n.
func parseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "ya", "y", "true", "1", "aktif", "yes", "benar":
		return true, true
	case "tidak", "t", "n", "false", "0", "nonaktif", "non-aktif", "no", "salah":
		return false, true
	}
	return false, false
}

// parseDateCell menormalkan tanggal ke ISO (YYYY-MM-DD): ISO, DD/MM/YYYY, "13 Nov 2026", YYYY/MM/DD, serial Excel.
func parseDateCell(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	mk := func(y, m, d int) (string, bool) {
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		if t.Year() != y || int(t.Month()) != m || t.Day() != d || y < 1900 || y > 2200 {
			return "", false
		}
		return t.Format("2006-01-02"), true
	}
	atoi := func(x string) int { n, _ := strconv.Atoi(x); return n }
	if m := isoRe.FindStringSubmatch(s); m != nil {
		return mk(atoi(m[1]), atoi(m[2]), atoi(m[3]))
	}
	if m := dmyRe.FindStringSubmatch(s); m != nil {
		return mk(atoi(m[3]), atoi(m[2]), atoi(m[1]))
	}
	if m := ymdSlash.FindStringSubmatch(s); m != nil {
		return mk(atoi(m[1]), atoi(m[2]), atoi(m[3]))
	}
	if m := namedRe.FindStringSubmatch(s); m != nil {
		if mon, ok := monthNames[strings.ToLower(m[2])]; ok {
			return mk(atoi(m[3]), mon, atoi(m[1]))
		}
		return "", false
	}
	if serialRe.MatchString(s) { // serial tanggal Excel (sistem 1900)
		f, _ := strconv.ParseFloat(s, 64)
		if f >= 20000 && f <= 90000 {
			t := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(f))
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// parseTimeCell membaca "HH:MM" (juga "8:00", "08.00", pecahan hari Excel 0,3333).
func parseTimeCell(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	if numRe.MatchString(s) && (strings.ContainsAny(s, ".,")) {
		if f, ok := parseDecimal(s); ok && f >= 0 && f < 1 {
			mins := int(math.Round(f * 24 * 60))
			return time.Date(2000, 1, 1, mins/60, mins%60, 0, 0, time.UTC).Format("15:04"), true
		}
	}
	s = strings.ReplaceAll(s, ".", ":")
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return "", false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return "", false
	}
	return strconv.Itoa(h/10) + strconv.Itoa(h%10) + ":" + strconv.Itoa(m/10) + strconv.Itoa(m%10), true
}

// ---- normalisasi enum ternak ----------------------------------------------------------------

func normSex(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "male", "jantan", "j", "m":
		return "male"
	case "female", "betina", "b", "f":
		return "female"
	}
	return strings.ToLower(strings.TrimSpace(s))
}

func normOrigin(s string) string {
	k := strings.ToLower(strings.TrimSpace(s))
	switch strings.NewReplacer(" ", "", "_", "", "-", "").Replace(k) {
	case "purchase", "pembelian", "beli":
		return "purchase"
	case "bornonfarm", "lahirdifarm", "lahirdikandang", "lahir":
		return "born_on_farm"
	case "partnerconsignment", "titipanmitra", "titipan":
		return "partner_consignment"
	}
	return k
}

func normCondition(s string) string {
	k := strings.ToLower(strings.TrimSpace(s))
	switch k {
	case "sehat":
		return "healthy"
	case "sakit":
		return "sick"
	case "lemah":
		return "weak"
	case "menyusui":
		return "nursing"
	case "disapih", "sapih":
		return "weaned"
	case "adaptasi":
		return "adapting"
	}
	return k
}
