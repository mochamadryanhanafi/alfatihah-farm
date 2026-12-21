package dokumen

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var bulanSingkat = [12]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}
var bulanPanjang = [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// fmtRupiah: 3850000 → "Rp 3.850.000" (kalimat tampilan dokumen; nilai berasal dari kolom tersimpan, tidak dihitung ulang).
func fmtRupiah(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.FormatInt(v, 10)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := "Rp " + strings.Join(parts, ".")
	if neg {
		out = "-" + out
	}
	return out
}

// fmtKg: gram → "38,5 kg" (maksimal 2 desimal, nol di belakang dibuang).
func fmtKg(g int64) string {
	whole, frac := g/1000, g%1000
	if frac < 0 {
		frac = -frac
	}
	f := fmt.Sprintf("%03d", frac)
	f = strings.TrimRight(f[:2], "0") // 2 desimal (pembulatan ke bawah)
	if f == "" {
		return fmt.Sprintf("%d kg", whole)
	}
	return fmt.Sprintf("%d,%s kg", whole, f)
}

// fmtDate: "13 Nov 2026".
func fmtDate(t time.Time) string {
	t = t.In(jakarta)
	return fmt.Sprintf("%d %s %d", t.Day(), bulanSingkat[t.Month()-1], t.Year())
}

// fmtMonth: "2026-11" → "November 2026".
func fmtMonth(ym string) string {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return ym
	}
	return fmt.Sprintf("%s %d", bulanPanjang[t.Month()-1], t.Year())
}

// fmtQty: bilangan dari numeric Postgres ("2.500" / "3") → "2,5" / "3".
func fmtQty(s string) string {
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return strings.Replace(s, ".", ",", 1)
}

var jakarta = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}()

// fileSafe membuat bagian nama berkas aman: huruf/angka/titik/strip, spasi → strip.
func fileSafe(s string) string {
	var sb strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.':
			sb.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && sb.Len() > 0 {
				sb.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(sb.String(), "-")
}

// Code 39: pola 9 elemen (n = sempit, w = lebar), bar & spasi bergantian dimulai dari bar.
var code39 = map[rune]string{
	'0': "nnnwwnwnn", '1': "wnnwnnnnw", '2': "nnwwnnnnw", '3': "wnwwnnnnn", '4': "nnnwwnnnw",
	'5': "wnnwwnnnn", '6': "nnwwwnnnn", '7': "nnnwnnwnw", '8': "wnnwnnwnn", '9': "nnwwnnwnn",
	'A': "wnnnnwnnw", 'B': "nnwnnwnnw", 'C': "wnwnnwnnn", 'D': "nnnnwwnnw", 'E': "wnnnwwnnn",
	'F': "nnwnwwnnn", 'G': "nnnnnwwnw", 'H': "wnnnnwwnn", 'I': "nnwnnwwnn", 'J': "nnnnwwwnn",
	'K': "wnnnnnnww", 'L': "nnwnnnnww", 'M': "wnwnnnnwn", 'N': "nnnnwnnww", 'O': "wnnnwnnwn",
	'P': "nnwnwnnwn", 'Q': "nnnnnnwww", 'R': "wnnnnnwwn", 'S': "nnwnnnwwn", 'T': "nnnnwnwwn",
	'U': "wwnnnnnnw", 'V': "nwwnnnnnw", 'W': "wwwnnnnnn", 'X': "nwnnwnnnw", 'Y': "wwnnwnnnn",
	'Z': "nwwnwnnnn", '-': "nwnnnnwnw", '.': "wwnnnnwnn", ' ': "nwwnnnwnn", '*': "nwnnwnwnn",
}

// code39Supported melaporkan apakah s (huruf besar, angka, "-", ".", spasi) bisa dibarcode.
func code39Supported(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r == '*' {
			return false
		}
		if _, ok := code39[r]; !ok {
			return false
		}
	}
	return true
}

// drawBarcode39 menggambar barcode Code 39 (dengan awal/akhir '*') berlebar total ≤ maxW pada (x, y) setinggi h.
func (p *pdfPage) drawBarcode39(s string, x, y, maxW, h float64) {
	full := "*" + s + "*"
	units := 0.0 // sempit = 1, lebar = 3, spasi antar-karakter = 1
	for range full {
		units += 6 + 3*3 + 1
	}
	units--
	unit := maxW / units
	cur := x
	for i, r := range full {
		pat := code39[r]
		for k, c := range pat {
			w := unit
			if c == 'w' {
				w = 3 * unit
			}
			if k%2 == 0 {
				p.rect(cur, y, w, h, true, 0, false, 0)
			}
			cur += w
		}
		if i < len(full)-1 {
			cur += unit
		}
	}
}

// fmtDateLong: "10 Oktober 2026" (tempat & tanggal tanda tangan).
func fmtDateLong(t time.Time) string {
	t = t.In(jakarta)
	return fmt.Sprintf("%d %s %d", t.Day(), bulanPanjang[t.Month()-1], t.Year())
}
