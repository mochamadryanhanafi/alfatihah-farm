package dokumen

import (
	"fmt"
	"strings"
)

// Tata letak umum dokumen A4: kop, blok meta/pihak, tabel, total, catatan, tanda tangan, footer "Halaman n dari N".

type kv struct{ k, v string }

type col struct {
	title string
	w     float64 // poin
	right bool
}

// docModel adalah isi dokumen yang sudah siap cetak (semua nilai berasal dari data tersimpan; tidak ada hitung ulang).
type docModel struct {
	farmName string
	title    string // "INVOICE"
	number   string
	badge    string // status tebal di kanan atas ("LUNAS", "DIBATALKAN"); boleh kosong
	meta     []kv   // kolom kiri
	party    []kv   // kolom kanan
	cols     []col
	rows     [][]string
	totals   []kv // rata kanan; entri terakhir ditebalkan
	big      string
	notes    []string
	sign     []string // label kotak tanda tangan
	// metadata respons
	fileName     string
	employeeName string
	period       string
}

const (
	marginL = 45.0
	marginR = pageW - 45.0
	marginT = pageH - 48.0
	marginB = 56.0
)

type layout struct {
	doc *pdfDoc
	pg  *pdfPage
	y   float64
	m   *docModel
}

func (l *layout) newPage() {
	l.pg = l.doc.addPage()
	l.y = marginT
}

func (l *layout) ensure(h float64) {
	if l.y-h < marginB {
		l.newPage()
	}
}

func (l *layout) header() {
	m := l.m
	l.pg.text(marginL, l.y-12, 13, true, m.farmName)
	l.pg.textRight(marginR, l.y-14, 18, true, m.title)
	l.y -= 22
	l.pg.textRight(marginR, l.y-8, 10, false, m.number)
	if m.badge != "" {
		l.pg.textRight(marginR, l.y-22, 11, true, m.badge)
	}
	l.y -= 34
	l.pg.line(marginL, l.y, marginR, l.y, 1, 0)
	l.y -= 14
}

func (l *layout) kvBlock() {
	m := l.m
	if len(m.meta) == 0 && len(m.party) == 0 {
		return
	}
	half := (marginR - marginL) / 2
	draw := func(x float64, items []kv) float64 {
		y := l.y
		for _, it := range items {
			l.pg.text(x, y-9, 8.5, false, it.k)
			lines := wrapText(it.v, 10, false, half-20-70)
			if len(lines) == 0 {
				lines = []string{""}
			}
			for i, ln := range lines {
				l.pg.text(x+70, y-9-float64(i)*12, 10, false, ln)
			}
			y -= 14 + float64(len(lines)-1)*12
		}
		return y
	}
	y1 := draw(marginL, m.meta)
	y2 := draw(marginL+half+10, m.party)
	l.y = min(y1, y2) - 6
}

func (l *layout) table() {
	m := l.m
	if len(m.cols) == 0 {
		return
	}
	const pad = 4.0
	head := func() {
		l.ensure(24)
		x := marginL
		l.pg.rect(marginL, l.y-18, marginR-marginL, 18, true, 0.92, false, 0)
		for _, c := range m.cols {
			if c.right {
				l.pg.textRight(x+c.w-pad, l.y-13, 9, true, c.title)
			} else {
				l.pg.text(x+pad, l.y-13, 9, true, c.title)
			}
			x += c.w
		}
		l.y -= 18
	}
	head()
	for _, row := range m.rows {
		cells := make([][]string, len(m.cols))
		maxLines := 1
		for i, c := range m.cols {
			v := ""
			if i < len(row) {
				v = row[i]
			}
			cells[i] = wrapText(v, 9.5, false, c.w-2*pad)
			if len(cells[i]) > maxLines {
				maxLines = len(cells[i])
			}
		}
		h := float64(maxLines)*12 + 6
		if l.y-h < marginB {
			l.newPage()
			head()
		}
		x := marginL
		for i, c := range m.cols {
			for k, ln := range cells[i] {
				if c.right {
					l.pg.textRight(x+c.w-pad, l.y-12-float64(k)*12, 9.5, false, ln)
				} else {
					l.pg.text(x+pad, l.y-12-float64(k)*12, 9.5, false, ln)
				}
			}
			x += c.w
		}
		l.y -= h
		l.pg.line(marginL, l.y, marginR, l.y, 0.4, 0.75)
	}
	l.y -= 8
}

func (l *layout) totals() {
	m := l.m
	for i, t := range m.totals {
		l.ensure(18)
		last := i == len(m.totals)-1
		size := 10.0
		if last {
			size = 11.5
			l.pg.line(marginR-230, l.y-1, marginR, l.y-1, 0.8, 0)
		}
		l.pg.text(marginR-230, l.y-14, size, last, t.k)
		l.pg.textRight(marginR, l.y-14, size, last, t.v)
		l.y -= 17
	}
	l.y -= 6
}

func (l *layout) bigAmount() {
	if l.m.big == "" {
		return
	}
	l.ensure(44)
	l.pg.rect(marginL, l.y-34, marginR-marginL, 34, false, 0.5, true, 1)
	l.pg.text(marginL+12, l.y-23, 17, true, l.m.big)
	l.y -= 46
}

func (l *layout) notes() {
	for _, n := range l.m.notes {
		lines := wrapText(n, 9.5, false, marginR-marginL)
		for _, ln := range lines {
			l.ensure(13)
			l.pg.text(marginL, l.y-10, 9.5, false, ln)
			l.y -= 13
		}
		l.y -= 3
	}
}

func (l *layout) signatures() {
	n := len(l.m.sign)
	if n == 0 {
		return
	}
	l.ensure(96)
	l.y -= 14
	w := (marginR - marginL) / float64(n)
	for i, s := range l.m.sign {
		cx := marginL + w*float64(i) + w/2
		l.pg.textCenter(cx, l.y-8, 9.5, false, s)
		l.pg.line(cx-w/2+16, l.y-66, cx+w/2-16, l.y-66, 0.6, 0)
	}
	l.y -= 76
}

// renderModel membuat PDF dari model; mengembalikan berkas dan jumlah halaman.
func renderModel(m *docModel) ([]byte, int) {
	doc := &pdfDoc{}
	l := &layout{doc: doc, m: m}
	l.newPage()
	l.header()
	l.kvBlock()
	l.table()
	l.totals()
	l.bigAmount()
	l.notes()
	l.signatures()
	total := len(doc.pages)
	for i, p := range doc.pages {
		p.line(marginL, marginB-14, marginR, marginB-14, 0.4, 0.6)
		p.text(marginL, marginB-27, 8, false, m.farmName+" · "+m.title+" "+m.number)
		p.textRight(marginR, marginB-27, 8, false, fmt.Sprintf("Halaman %d dari %d", i+1, total))
	}
	return doc.bytes(), total
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}
