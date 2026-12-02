package dokumen

import (
	"errors"
)

// Pembuat QR Code kecil (ISO 18004) tanpa dependensi: mode byte, koreksi galat M, versi 1–6 (ukuran 21–41 modul).
// Cukup untuk payload label (kode blok, nomor karkas, eartag, nomor LOT) sampai 106 byte. Payload lebih panjang
// ditolak (errQRTooLong); pemanggil tidak menggambar QR (teks tetap tercetak).

var errQRTooLong = errors.New("dokumen: payload QR terlalu panjang (maks. 106 byte)")

// Tabel per versi (indeks = versi-1) untuk koreksi galat M: kata data total, kata koreksi per blok, jumlah blok.
var (
	qrDataCW   = [6]int{16, 28, 44, 64, 86, 108}
	qrECCW     = [6]int{10, 16, 26, 18, 24, 16}
	qrBlocks   = [6]int{1, 1, 1, 2, 2, 4}
	qrAlignPos = [6]int{0, 18, 22, 26, 30, 34} // pusat pola penjajaran tunggal (baris = kolom); 0 = tak ada
)

// --- GF(256), polinomial 0x11D ---

var gfExp [512]byte
var gfLog [256]int

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = i
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[gfLog[a]+gfLog[b]]
}

// rsGenerator menghasilkan polinomial pembangkit berderajat n (koefisien tanpa suku utama, dari pangkat tertinggi).
func rsGenerator(n int) []byte {
	g := []byte{1}
	for i := 0; i < n; i++ {
		next := make([]byte, len(g)+1)
		for j, c := range g {
			next[j] ^= c
			next[j+1] ^= gfMul(c, gfExp[i])
		}
		g = next
	}
	return g[1:]
}

// rsRemainder menghitung kata koreksi galat untuk data.
func rsRemainder(data []byte, ecLen int) []byte {
	gen := rsGenerator(ecLen)
	rem := make([]byte, ecLen)
	for _, d := range data {
		factor := d ^ rem[0]
		copy(rem, rem[1:])
		rem[ecLen-1] = 0
		for i, c := range gen {
			rem[i] ^= gfMul(c, factor)
		}
	}
	return rem
}

// qrMatrix adalah hasil: modules[y][x] = true (gelap).
type qrMatrix struct {
	size    int
	modules [][]bool
}

type qrBuilder struct {
	size    int
	mod     [][]bool
	fn      [][]bool // modul fungsi (bukan data)
	version int
}

func newQRBuilder(version int) *qrBuilder {
	size := 17 + 4*version
	b := &qrBuilder{size: size, version: version}
	b.mod = make([][]bool, size)
	b.fn = make([][]bool, size)
	for i := range b.mod {
		b.mod[i] = make([]bool, size)
		b.fn[i] = make([]bool, size)
	}
	return b
}

func (b *qrBuilder) setFn(x, y int, dark bool) {
	b.mod[y][x] = dark
	b.fn[y][x] = true
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (b *qrBuilder) drawFunctionPatterns() {
	n := b.size
	for i := 0; i < n; i++ { // pola waktu
		b.setFn(6, i, i%2 == 0)
		b.setFn(i, 6, i%2 == 0)
	}
	finder := func(cx, cy int) { // pusat pola pencari + pemisah
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				x, y := cx+dx, cy+dy
				if x < 0 || y < 0 || x >= n || y >= n {
					continue
				}
				d := max(abs(dx), abs(dy))
				b.setFn(x, y, d != 2 && d != 4)
			}
		}
	}
	finder(3, 3)
	finder(n-4, 3)
	finder(3, n-4)
	if c := qrAlignPos[b.version-1]; c != 0 {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				b.setFn(c+dx, c+dy, max(abs(dx), abs(dy)) != 1)
			}
		}
	}
	b.drawFormat(0) // cadangkan area format
}

// drawFormat menulis 15 bit informasi format (koreksi galat M + mask) pada kedua salinan.
func (b *qrBuilder) drawFormat(mask int) {
	data := (0 << 3) | mask // ECC M = 00
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (bits>>uint(i))&1 == 1 }
	n := b.size
	for i := 0; i <= 5; i++ {
		b.setFn(8, i, bit(i))
	}
	b.setFn(8, 7, bit(6))
	b.setFn(8, 8, bit(7))
	b.setFn(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		b.setFn(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		b.setFn(n-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		b.setFn(8, n-15+i, bit(i))
	}
	b.setFn(8, n-8, true) // modul gelap
}

func (b *qrBuilder) placeData(codewords []byte) {
	n := b.size
	bitIdx := 0
	total := len(codewords) * 8
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := ((right + 1) & 2) == 0
				y := vert
				if upward {
					y = n - 1 - vert
				}
				if b.fn[y][x] {
					continue
				}
				if bitIdx < total {
					b.mod[y][x] = (codewords[bitIdx>>3]>>(7-uint(bitIdx&7)))&1 == 1
					bitIdx++
				} // sisa bit (7 pada versi 2–6) tetap terang
			}
		}
	}
}

func maskFn(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}

func (b *qrBuilder) applyMask(mask int) {
	for y := 0; y < b.size; y++ {
		for x := 0; x < b.size; x++ {
			if !b.fn[y][x] && maskFn(mask, x, y) {
				b.mod[y][x] = !b.mod[y][x]
			}
		}
	}
}

func (b *qrBuilder) penalty() int {
	n := b.size
	score := 0
	// N1: deret ≥ 5 modul sewarna (baris & kolom); N3: pola mirip pencari.
	runScore := func(get func(i int) bool) {
		run := 1
		for i := 1; i < n; i++ {
			if get(i) == get(i-1) {
				run++
			} else {
				if run >= 5 {
					score += 3 + run - 5
				}
				run = 1
			}
		}
		if run >= 5 {
			score += 3 + run - 5
		}
		// N3
		for i := 0; i+11 <= n; i++ {
			p1, p2 := true, true
			pat1 := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
			pat2 := [11]bool{false, false, false, false, true, false, true, true, true, false, true}
			for k := 0; k < 11; k++ {
				v := get(i + k)
				if v != pat1[k] {
					p1 = false
				}
				if v != pat2[k] {
					p2 = false
				}
			}
			if p1 {
				score += 40
			}
			if p2 {
				score += 40
			}
		}
	}
	for y := 0; y < n; y++ {
		yy := y
		runScore(func(i int) bool { return b.mod[yy][i] })
	}
	for x := 0; x < n; x++ {
		xx := x
		runScore(func(i int) bool { return b.mod[i][xx] })
	}
	// N2: blok 2×2 sewarna.
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if b.mod[y][x] {
				dark++
			}
			if x+1 < n && y+1 < n {
				c := b.mod[y][x]
				if c == b.mod[y][x+1] && c == b.mod[y+1][x] && c == b.mod[y+1][x+1] {
					score += 3
				}
			}
		}
	}
	// N4: proporsi modul gelap.
	total := n * n
	k := (abs(dark*20-total*10)+total-1)/total - 1
	if k > 0 {
		score += k * 10
	}
	return score
}

// qrEncode membuat matriks QR untuk data (mode byte, koreksi galat M).
func qrEncode(data []byte) (*qrMatrix, error) {
	version := 0
	for v := 1; v <= 6; v++ {
		if 4+8+8*len(data) <= qrDataCW[v-1]*8 {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, errQRTooLong
	}
	dataCW := qrDataCW[version-1]
	// Aliran bit: mode 0100, panjang 8 bit, data, terminator, isian.
	var bits []byte
	put := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, byte((val>>uint(i))&1))
		}
	}
	put(0x4, 4)
	put(len(data), 8)
	for _, c := range data {
		put(int(c), 8)
	}
	for i := 0; i < 4 && len(bits) < dataCW*8; i++ {
		bits = append(bits, 0)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, 0)
	}
	cw := make([]byte, 0, dataCW)
	for i := 0; i < len(bits); i += 8 {
		var v byte
		for k := 0; k < 8; k++ {
			v = v<<1 | bits[i+k]
		}
		cw = append(cw, v)
	}
	for pad := byte(0xEC); len(cw) < dataCW; pad ^= 0xEC ^ 0x11 {
		cw = append(cw, pad)
	}
	// Bagi ke blok (semua blok sama besar pada versi 1–6 / M), hitung koreksi, lalu interleave.
	nb, ec := qrBlocks[version-1], qrECCW[version-1]
	per := dataCW / nb
	blocks := make([][]byte, nb)
	ecs := make([][]byte, nb)
	for i := 0; i < nb; i++ {
		blocks[i] = cw[i*per : (i+1)*per]
		ecs[i] = rsRemainder(blocks[i], ec)
	}
	final := make([]byte, 0, dataCW+nb*ec)
	for i := 0; i < per; i++ {
		for j := 0; j < nb; j++ {
			final = append(final, blocks[j][i])
		}
	}
	for i := 0; i < ec; i++ {
		for j := 0; j < nb; j++ {
			final = append(final, ecs[j][i])
		}
	}
	// Susun matriks; pilih mask berpenalti terendah.
	best := -1
	var bestB *qrBuilder
	for mask := 0; mask < 8; mask++ {
		b := newQRBuilder(version)
		b.drawFunctionPatterns()
		b.placeData(final)
		b.applyMask(mask)
		b.drawFormat(mask)
		if p := b.penalty(); best < 0 || p < best {
			best, bestB = p, b
		}
	}
	return &qrMatrix{size: bestB.size, modules: bestB.mod}, nil
}

// drawQR menggambar QR pada halaman: pojok kiri-bawah (x, y), sisi total `side` poin (termasuk zona hening 2 modul).
func (p *pdfPage) drawQR(m *qrMatrix, x, y, side float64) {
	const quiet = 2
	cell := side / float64(m.size+2*quiet)
	for r := 0; r < m.size; r++ {
		for c := 0; c < m.size; c++ {
			if m.modules[r][c] {
				p.rect(x+float64(c+quiet)*cell, y+side-float64(r+quiet+1)*cell, cell+0.02, cell+0.02, true, 0, false, 0)
			}
		}
	}
}
