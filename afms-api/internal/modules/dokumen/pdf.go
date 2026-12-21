package dokumen

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Penulis PDF minimal (stdlib saja): halaman A4, font standar Helvetika (tidak perlu disematkan; reguler, tebal,
// miring, tebal-miring), teks, garis, persegi, warna RGB. Keluaran deterministik (tanpa stempel waktu) sehingga PDF yang sama bisa dibuat ulang.

// Ukuran A4 dalam poin (1 pt = 1/72 inci).
const (
	pageW = 595.28
	pageH = 841.89
	mm    = 72.0 / 25.4
)

// Lebar glyph Helvetica / Helvetica-Bold (AFM, per 1000 em) untuk ASCII 32–126.
var helvW = [95]int{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
}

var helvBoldW = [95]int{
	278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
	975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556,
	333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
	611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584,
}

// winAnsi mengubah teks UTF-8 menjadi byte WinAnsi (cp1252); karakter di luar jangkauan menjadi '?'.
func winAnsi(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			out = append(out, ' ')
		case r >= 32 && r < 127, r >= 0xA0 && r <= 0xFF:
			out = append(out, byte(r))
		case r == '–':
			out = append(out, 0x96)
		case r == '—':
			out = append(out, 0x97)
		case r == '•':
			out = append(out, 0x95)
		case r == '…':
			out = append(out, 0x85)
		case r == '‘' || r == '’':
			out = append(out, '\'')
		case r == '“' || r == '”':
			out = append(out, '"')
		default:
			out = append(out, '?')
		}
	}
	return out
}

// font adalah varian Helvetika standar. Lebar glyph miring sama dengan tegaknya.
type font int

const (
	fReg font = iota
	fBold
	fItalic
	fBoldItalic
)

func (f font) bold() bool { return f == fBold || f == fBoldItalic }

func (f font) res() string { return [...]string{"F1", "F2", "F3", "F4"}[f] }

// rgb adalah warna isi/garis (0–1 per kanal).
type rgb [3]float64

func hexRGB(r, g, b int) rgb { return rgb{float64(r) / 255, float64(g) / 255, float64(b) / 255} }

func (c rgb) op(fill bool) string {
	o := "RG"
	if fill {
		o = "rg"
	}
	return pdfNum(c[0]) + " " + pdfNum(c[1]) + " " + pdfNum(c[2]) + " " + o
}

// textWidth menghitung lebar teks dalam poin.
func textWidth(s string, size float64, bold bool) float64 {
	tbl := &helvW
	if bold {
		tbl = &helvBoldW
	}
	w := 0
	for _, b := range winAnsi(s) {
		if b >= 32 && b < 127 {
			w += tbl[b-32]
		} else {
			w += 556
		}
	}
	return float64(w) * size / 1000
}

// wrapText memecah teks menjadi baris yang muat dalam maxW (pemecahan di spasi; kata terlalu panjang dipotong).
func wrapText(s string, size float64, bold bool, maxW float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		cur := ""
		flush := func() {
			if cur != "" {
				lines = append(lines, cur)
				cur = ""
			}
		}
		for _, w := range words {
			for textWidth(w, size, bold) > maxW && utf8.RuneCountInString(w) > 1 { // kata melebihi lebar kolom
				cut := []rune(w)
				n := len(cut)
				for n > 1 && textWidth(string(cut[:n]), size, bold) > maxW {
					n--
				}
				flush()
				lines = append(lines, string(cut[:n]))
				w = string(cut[n:])
			}
			cand := w
			if cur != "" {
				cand = cur + " " + w
			}
			if cur != "" && textWidth(cand, size, bold) > maxW {
				flush()
				cur = w
			} else {
				cur = cand
			}
		}
		flush()
	}
	return lines
}

// pdfPage adalah satu halaman: aliran konten operator PDF.
type pdfPage struct{ b bytes.Buffer }

func pdfNum(f float64) string {
	s := fmt.Sprintf("%.2f", f)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}

func pdfEscape(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		switch c {
		case '(', ')', '\\':
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case '\r':
			sb.WriteString(`\r`)
		default:
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

// text menulis teks hitam di (x, y) = pangkal garis dasar kiri.
func (p *pdfPage) text(x, y, size float64, bold bool, s string) {
	f := fReg
	if bold {
		f = fBold
	}
	p.textF(x, y, size, f, rgb{}, s)
}

// textF menulis teks dengan varian font dan warna.
func (p *pdfPage) textF(x, y, size float64, f font, c rgb, s string) {
	if s == "" {
		return
	}
	fmt.Fprintf(&p.b, "BT %s /%s %s Tf %s %s Td (%s) Tj ET\n", c.op(true), f.res(), pdfNum(size), pdfNum(x), pdfNum(y), pdfEscape(winAnsi(s)))
}

func (p *pdfPage) textFRight(xRight, y, size float64, f font, c rgb, s string) {
	p.textF(xRight-textWidth(s, size, f.bold()), y, size, f, c, s)
}

func (p *pdfPage) textFCenter(xc, y, size float64, f font, c rgb, s string) {
	p.textF(xc-textWidth(s, size, f.bold())/2, y, size, f, c, s)
}

// lineC menggambar garis berwarna.
func (p *pdfPage) lineC(x1, y1, x2, y2, w float64, c rgb) {
	fmt.Fprintf(&p.b, "%s %s w %s %s m %s %s l S\n", c.op(false), pdfNum(w), pdfNum(x1), pdfNum(y1), pdfNum(x2), pdfNum(y2))
}

// box mengisi (fill ≠ nil) dan/atau menggaris (stroke ≠ nil) persegi; (x, y) = pojok kiri bawah.
func (p *pdfPage) box(x, y, w, h float64, fill, stroke *rgb, lineW float64) {
	if fill != nil {
		fmt.Fprintf(&p.b, "%s %s %s %s %s re f\n", fill.op(true), pdfNum(x), pdfNum(y), pdfNum(w), pdfNum(h))
	}
	if stroke != nil {
		fmt.Fprintf(&p.b, "%s %s w %s %s %s %s re S\n", stroke.op(false), pdfNum(lineW), pdfNum(x), pdfNum(y), pdfNum(w), pdfNum(h))
	}
	p.b.WriteString("0 g 0 G\n")
}

func (p *pdfPage) textRight(xRight, y, size float64, bold bool, s string) {
	p.text(xRight-textWidth(s, size, bold), y, size, bold, s)
}

func (p *pdfPage) textCenter(xc, y, size float64, bold bool, s string) {
	p.text(xc-textWidth(s, size, bold)/2, y, size, bold, s)
}

func (p *pdfPage) line(x1, y1, x2, y2, w float64, gray float64) {
	fmt.Fprintf(&p.b, "%s G %s w %s %s m %s %s l S\n", pdfNum(gray), pdfNum(w), pdfNum(x1), pdfNum(y1), pdfNum(x2), pdfNum(y2))
}

// rect menggambar persegi: fill=true mengisi hitam (gray 0) / abu; stroke=true menggaris.
func (p *pdfPage) rect(x, y, w, h float64, fill bool, gray float64, stroke bool, lineW float64) {
	switch {
	case fill:
		fmt.Fprintf(&p.b, "%s g %s %s %s %s re f\n", pdfNum(gray), pdfNum(x), pdfNum(y), pdfNum(w), pdfNum(h))
	case stroke:
		fmt.Fprintf(&p.b, "%s G %s w %s %s %s %s re S\n", pdfNum(gray), pdfNum(lineW), pdfNum(x), pdfNum(y), pdfNum(w), pdfNum(h))
	}
	if fill {
		p.b.WriteString("0 g\n")
	}
}

// image menggambar logo dokumen (/Im1) dengan pojok kiri bawah (x, y) dan ukuran w×h poin.
func (p *pdfPage) image(x, y, w, h float64) {
	fmt.Fprintf(&p.b, "q %s 0 0 %s %s %s cm /Im1 Do Q\n", pdfNum(w), pdfNum(h), pdfNum(x), pdfNum(y))
}

// pdfDoc mengumpulkan halaman lalu menuliskannya sebagai berkas PDF 1.4. logo (boleh nil) ditanam sekali
// sebagai /Im1 dan dirujuk sumber daya semua halaman.
type pdfDoc struct {
	pages     []*pdfPage
	logo      *pdfImage
	landscape bool // true = A4 lanskap (laporan); bawaan A4 potret
}

func (d *pdfDoc) addPage() *pdfPage {
	p := &pdfPage{}
	d.pages = append(d.pages, p)
	return p
}

// bytes menyusun berkas: 1 katalog, 2 daftar halaman, 3–6 font F1–F4, lalu pasangan (halaman, konten) per halaman.
func (d *pdfDoc) bytes() []byte {
	if len(d.pages) == 0 {
		d.addPage()
	}
	var out bytes.Buffer
	offsets := []int{}
	writeObj := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	writeObj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, len(d.pages))
	for i := range d.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 7+i*2)
	}
	writeObj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(d.pages)))
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Oblique /Encoding /WinAnsiEncoding >>")
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-BoldOblique /Encoding /WinAnsiEncoding >>")
	// Logo (bila ada) ditulis setelah semua halaman: objek 7+2n (gambar) dan 8+2n (SMask, bila transparan).
	w, h := pageW, pageH
	if d.landscape {
		w, h = pageH, pageW
	}
	xobj := ""
	if d.logo != nil {
		xobj = fmt.Sprintf(" /XObject << /Im1 %d 0 R >>", 7+2*len(d.pages))
	}
	for i, p := range d.pages {
		writeObj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R /F4 6 0 R >>%s >> /Contents %d 0 R >>",
			pdfNum(w), pdfNum(h), xobj, 8+i*2))
		// Aliran tidak dikompres agar teks (mis. nomor dokumen) tetap terbaca alat sederhana; berkas kecil.
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", len(offsets), p.b.Len())
		out.Write(p.b.Bytes())
		out.WriteString("\nendstream\nendobj\n")
	}
	if img := d.logo; img != nil {
		stream := func(dict string, data []byte) {
			offsets = append(offsets, out.Len())
			fmt.Fprintf(&out, "%d 0 obj\n<< %s /Length %d >>\nstream\n", len(offsets), dict, len(data))
			out.Write(data)
			out.WriteString("\nendstream\nendobj\n")
		}
		smask := ""
		if img.alpha != nil {
			smask = fmt.Sprintf(" /SMask %d 0 R", 8+2*len(d.pages))
		}
		stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode%s",
			img.w, img.h, smask), img.rgb)
		if img.alpha != nil {
			stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode",
				img.w, img.h), img.alpha)
		}
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}
