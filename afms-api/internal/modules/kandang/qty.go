package kandang

import (
	"fmt"
	"math/big"
	"strings"
)

// Qty adalah kuantitas desimal dalam seperseribu satuan ("12.5" = 12500). Tidak ada float untuk stok:
// semua hitungan memakai bilangan bulat; kolom basis data numeric(14,3) dibaca `(col*1000)::bigint`
// dan ditulis `$n::bigint / 1000.0`.
type Qty int64

// maxQty membatasi satu isian (satuan dasar): 99.999.999,999.
const maxQty Qty = 99_999_999_999

// ParseQty membaca string desimal tak bertanda dengan maksimal 3 desimal ("12", "12.5", "0.250").
func ParseQty(s string) (Qty, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" || len(whole) > 12 || (hasDot && (frac == "" || len(frac) > 3)) {
		return 0, false
	}
	var n int64
	for _, c := range whole {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	for len(frac) < 3 {
		frac += "0"
	}
	for _, c := range frac {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n = n*1000 + int64(frac[0]-'0')*100 + int64(frac[1]-'0')*10 + int64(frac[2]-'0')
	if Qty(n) > maxQty {
		return 0, false
	}
	return Qty(n), true
}

// String menulis bentuk API: tanpa nol di belakang koma ("420", "2.5", "-2.5").
func (q Qty) String() string {
	sign := ""
	v := int64(q)
	if v < 0 {
		sign, v = "-", -v
	}
	whole, frac := v/1000, v%1000
	if frac == 0 {
		return fmt.Sprintf("%s%d", sign, whole)
	}
	return fmt.Sprintf("%s%d.%s", sign, whole, strings.TrimRight(fmt.Sprintf("%03d", frac), "0"))
}

// mulDivRound menghitung round(a*b/d) setengah-ke-atas dengan big.Int (tanpa luapan). ok=false bila hasil
// tidak muat int64 atau d == 0. a, b, d tidak negatif.
func mulDivRound(a, b, d int64) (int64, bool) {
	if d == 0 {
		return 0, false
	}
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	n.Mul(n, big.NewInt(2))
	n.Add(n, big.NewInt(d))
	n.Div(n, new(big.Int).Mul(big.NewInt(d), big.NewInt(2)))
	if !n.IsInt64() {
		return 0, false
	}
	return n.Int64(), true
}

// value menghitung nilai rupiah = round(qty × harga per satuan dasar).
func value(q Qty, price int64) int64 {
	if q < 0 {
		q = -q
	}
	v, _ := mulDivRound(int64(q), price, 1000)
	return v
}

// pct1 menghitung persentase satu desimal: round(part/total × 1000)/10.
func pct1(part, total int) float64 {
	if total <= 0 {
		return 0
	}
	v, _ := mulDivRound(int64(part), 1000, int64(total))
	return float64(v) / 10
}
