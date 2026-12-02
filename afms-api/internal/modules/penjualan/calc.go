package penjualan

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Semua hitungan uang memakai bilangan bulat (rupiah int64, kuantitas dalam seperseribu / "milli"); tidak ada float.

const (
	maxUnitPrice = 1_000_000_000 // Rp 1 miliar per satuan; menjaga hasil kali bobot × harga tetap di bawah batas int64
	maxWeightG   = 100_000_000   // 100 ton
	maxQtyMilli  = 1_000_000_000 // 1.000.000 satuan
)

// roundDiv membagi a/b dibulatkan setengah ke atas (a ≥ 0, b > 0).
func roundDiv(a, b int64) int64 { return (a + b/2) / b }

// byWeight = round(weightG × pricePerKg ÷ 1000), setengah ke atas ke rupiah (docs §5.2 aturan hitung 2, A-22).
func byWeight(weightG, pricePerKg int64) int64 { return roundDiv(weightG*pricePerKg, 1000) }

// byQty = round(qtyMilli × price ÷ 1000).
func byQty(qtyMilli, price int64) int64 { return roundDiv(qtyMilli*price, 1000) }

// ParseQty membaca kuantitas desimal ("12.5", "3") menjadi seperseribu. Maks. 3 angka desimal, > 0.
func ParseQty(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return 0, false
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" || (hasDot && (frac == "" || len(frac) > 3)) {
		return 0, false
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w > maxQtyMilli/1000 {
		return 0, false
	}
	for len(frac) < 3 {
		frac += "0"
	}
	f, _ := strconv.ParseInt(frac, 10, 64)
	v := w*1000 + f
	return v, v > 0
}

// FormatQty menulis seperseribu sebagai string desimal tanpa nol di belakang ("3", "12.5", "0.25").
func FormatQty(milli int64) string {
	neg := ""
	if milli < 0 {
		neg, milli = "-", -milli
	}
	w, f := milli/1000, milli%1000
	if f == 0 {
		return neg + strconv.FormatInt(w, 10)
	}
	return neg + strconv.FormatInt(w, 10) + "." + strings.TrimRight(fmt.Sprintf("%03d", f), "0")
}

// qtyFromNumeric membaca teks numeric PostgreSQL ("12.500") menjadi seperseribu.
func qtyFromNumeric(s string) int64 {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	for len(frac) < 3 {
		frac += "0"
	}
	w, _ := strconv.ParseInt(whole, 10, 64)
	f, _ := strconv.ParseInt(frac[:3], 10, 64)
	v := w*1000 + f
	if neg {
		return -v
	}
	return v
}

// kgText menulis gram sebagai kilogram 1 desimal berkoma: 38500 → "38,5". Dibulatkan setengah ke atas.
func kgText(g int64) string {
	neg := ""
	if g < 0 {
		neg, g = "−", -g
	}
	tenths := (g + 50) / 100
	return fmt.Sprintf("%s%d,%d", neg, tenths/10, tenths%10)
}

// rupiahText menulis "Rp 3.850.000".
func rupiahText(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := ""
	if n < 0 {
		neg, s = "-", s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return "Rp " + neg + b.String()
}

var satuan = [...]string{"", "satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh", "sebelas"}

// spell mengeja n ≥ 0 dalam bahasa Indonesia (tanpa kata "rupiah"); 0 → "".
func spell(n int64) string {
	join := func(a, b string) string {
		if b == "" {
			return a
		}
		return a + " " + b
	}
	switch {
	case n == 0:
		return ""
	case n < 12:
		return satuan[n]
	case n < 20:
		return satuan[n-10] + " belas"
	case n < 100:
		return join(satuan[n/10]+" puluh", spell(n%10))
	case n < 200:
		return join("seratus", spell(n-100))
	case n < 1000:
		return join(satuan[n/100]+" ratus", spell(n%100))
	case n < 2000:
		return join("seribu", spell(n-1000))
	}
	for _, u := range []struct {
		v    int64
		name string
	}{{1_000_000_000_000_000, "kuadriliun"}, {1_000_000_000_000, "triliun"}, {1_000_000_000, "miliar"}, {1_000_000, "juta"}, {1000, "ribu"}} {
		if n >= u.v {
			return join(spell(n/u.v)+" "+u.name, spell(n%u.v))
		}
	}
	return ""
}

// Terbilang menulis nominal rupiah dalam kata: 8600000 → "delapan juta enam ratus ribu rupiah".
func Terbilang(n int64) string {
	if n <= 0 {
		return "nol rupiah"
	}
	return spell(n) + " rupiah"
}

// signedQty / signedKg menulis selisih bertanda untuk pesan peringatan ("−1", "+2", "0").
func signedQty(milli int64) string {
	switch {
	case milli < 0:
		return "−" + FormatQty(-milli)
	case milli > 0:
		return "+" + FormatQty(milli)
	}
	return "0"
}

func signedKg(g int64) string {
	switch {
	case g < 0:
		return "−" + kgText(-g)
	case g > 0:
		return "+" + kgText(g)
	}
	return "0,0"
}

// --- tanggal kalender -----------------------------------------------------------------------------------

// civil mengubah t menjadi tanggal kalender (00:00 UTC) menurut Y/M/D t sendiri — bentuk yang sama dengan hasil
// pembacaan kolom `date`, sehingga perbandingan tanggal aman.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func civilPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := civil(*t)
	return &c
}
