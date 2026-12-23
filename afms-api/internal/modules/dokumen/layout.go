package dokumen

import (
	"fmt"
	"strings"
	"time"
)

// Tata letak umum dokumen A4 bergaya kop surat: kop farm (nama, alamat, kontak) + judul & nomor di kanan,
// blok pihak/meta dua kolom, tabel bergaris dengan baris total, kotak terbilang + kotak total, kotak rekening,
// catatan, tanda tangan, kalimat penutup, footer "Halaman n dari N".

type kv struct{ k, v string }

type col struct {
	title string
	w     float64 // poin
	right bool
}

// signer adalah satu kotak tanda tangan: label di atas, nama & jabatan (boleh kosong) di bawah garis.
type signer struct{ label, name, title string }

// payInfo adalah kotak "Pembayaran mohon ditransfer ke" (invoice).
type payInfo struct {
	holder, account, bank string
	freeText              string // dipakai bila rekening terstruktur kosong (general.company.payment_info)
	note                  string
}

// docModel adalah isi dokumen yang sudah siap cetak (semua nilai berasal dari data tersimpan; tidak ada hitung ulang).
type docModel struct {
	kop       letterhead
	title     string // "INVOICE"
	subtitle  string // baris kecil di bawah judul (mis. "Invoice Penjualan"); boleh kosong
	number    string
	headRight []kv   // di bawah judul: No., Tanggal, …
	badge     string // status tebal di kanan atas ("LUNAS", "DIBATALKAN"); boleh kosong
	party     []kv   // kolom kiri (nilai pertama ditebalkan)
	meta      []kv   // kolom kanan
	// strong: label party/meta yang nilainya ditebalkan. Nilai tebal boleh "utama\nketerangan": keterangan
	// dicetak biasa di belakangnya, mis. "Budi\n(CV Maju)" atau "Tempo 30 hari\n(jatuh tempo 9 Nov 2026)".
	strong    map[string]bool
	cols      []col
	rows      [][]string // sel boleh berbaris "\n": baris pertama utama, berikutnya teks kecil abu
	foot      []string   // baris total tabel; kosong = tanpa
	words     string     // terbilang
	totals    []kv       // kotak total; entri terakhir ditebalkan
	big       string
	pay       *payInfo
	notes     []string
	signPlace bool      // true = satu blok "Kota, tanggal / Hormat kami, / nama farm" di kanan
	signDate  time.Time // tanggal pada blok signPlace
	signers   []signer
	logo      *pdfImage // logo farm dari Pengaturan → Umum; nil = kop tanpa logo
	closing   string    // kalimat penutup (mis. footer invoice dari template)
	// metadata respons
	fileName     string
	employeeName string
	period       string
}

const (
	marginL = 45.0
	marginR = pageW - 45.0
	marginT = pageH - 42.0
	marginB = 56.0
)

// Warna dokumen (nilai brand & netral sama dengan token web: brand-600 #b84a62, brand-700 #99394e).
var (
	cBrand     = hexRGB(0xb8, 0x4a, 0x62)
	cBrandDark = hexRGB(0x99, 0x39, 0x4e)
	cText      = hexRGB(0x1f, 0x29, 0x37)
	cMuted     = hexRGB(0x6b, 0x72, 0x80)
	cHeadText  = hexRGB(0x37, 0x41, 0x51)
	cBorder    = hexRGB(0xd1, 0xd5, 0xdb)
	cHeadFill  = hexRGB(0xee, 0xf2, 0xf6)
	cSoftFill  = hexRGB(0xf6, 0xf8, 0xfa)
	cOK        = hexRGB(0x15, 0x80, 0x3d)
	cDanger    = hexRGB(0xb9, 0x1c, 0x1c)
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

func badgeColor(b string) rgb {
	switch b {
	case "LUNAS":
		return cOK
	case "DIBATALKAN", "JATUH TEMPO":
		return cDanger
	}
	return cBrandDark
}

func (l *layout) header() {
	m, k, p := l.m, l.m.kop, l.pg
	top := l.y
	// Kiri: logo (bila ada) lalu identitas farm di sebelah kanannya.
	x, leftW, logoBottom := marginL, 300.0, top
	if img := l.doc.logo; img != nil {
		const maxH, maxW = 56.0, 110.0
		h := maxH
		w := h * float64(img.w) / float64(img.h)
		if w > maxW {
			w, h = maxW, maxW*float64(img.h)/float64(img.w)
		}
		p.image(marginL, top-h, w, h)
		logoBottom = top - h
		x += w + 12
		leftW -= w + 12
	}
	name := strings.ToUpper(k.name)
	size := 16.0
	for size > 11 && textWidth(name, size, true) > leftW { // nama panjang diperkecil agar tidak menabrak judul
		size -= 0.5
	}
	p.textF(x, top-15, size, fBold, cBrand, name)
	y := top - 28
	for _, s := range []string{k.tagline, k.address, k.contact()} {
		for _, ln := range wrapText(s, 8.5, false, leftW) {
			if ln == "" {
				continue
			}
			p.textF(x, y, 8.5, fReg, cMuted, ln)
			y -= 11
		}
	}
	y = min(y, logoBottom-2)
	// Kanan: judul, label-nilai, status.
	p.textFRight(marginR, top-16, 19, fBold, cText, m.title)
	ry := top - 32
	if m.subtitle != "" {
		p.textFRight(marginR, ry, 9, fBold, cHeadText, m.subtitle)
		ry -= 15
	}
	for _, it := range m.headRight {
		vw := textWidth(it.v, 9, true)
		p.textFRight(marginR, ry, 9, fBold, cText, it.v)
		p.textFRight(marginR-vw-10, ry, 8.5, fReg, cMuted, it.k)
		ry -= 13
	}
	if m.badge != "" {
		p.textFRight(marginR, ry-2, 10.5, fBold, badgeColor(m.badge), m.badge)
		ry -= 16
	}
	l.y = min(y, ry) - 6
	p.lineC(marginL, l.y, marginR, l.y, 1.2, cBrand)
	l.y -= 14
}

func (l *layout) kvBlock() {
	m := l.m
	if len(m.meta) == 0 && len(m.party) == 0 {
		return
	}
	// Kolom kiri (pihak) sedikit lebih lebar dari kanan (meta), seperti invoice cetak pada umumnya.
	leftW := (marginR - marginL) * 0.56
	rightW := marginR - marginL - leftW
	const labelW, gap, size, lh = 88.0, 8.0, 9.5, 12.0
	type piece struct {
		s string
		f font
		x float64 // geser dari awal kolom nilai
	}
	// valueLines menyusun baris nilai; nilai tebal dengan keterangan menaruh keterangan sebaris bila muat.
	valueLines := func(v string, bold bool, w float64) [][]piece {
		var out [][]piece
		if !bold {
			for _, ln := range wrapText(v, size, false, w) {
				out = append(out, []piece{{ln, fReg, 0}})
			}
			return out
		}
		main, note, _ := strings.Cut(v, "\n")
		for _, ln := range wrapText(main, size, true, w) {
			out = append(out, []piece{{ln, fBold, 0}})
		}
		words := strings.Fields(note)
		// Kata-kata keterangan mengisi sisa baris terakhir dulu, sisanya dibungkus di baris berikutnya.
		if n := len(out); n > 0 && len(words) > 0 {
			x := textWidth(out[n-1][0].s, size, true) + textWidth(" ", size, false)
			k := 0
			for k < len(words) && x+textWidth(strings.Join(words[:k+1], " "), size, false) <= w {
				k++
			}
			if k > 0 {
				out[n-1] = append(out[n-1], piece{strings.Join(words[:k], " "), fReg, x})
				words = words[k:]
			}
		}
		for _, ln := range wrapText(strings.Join(words, " "), size, false, w) {
			if ln != "" {
				out = append(out, []piece{{ln, fReg, 0}})
			}
		}
		return out
	}
	draw := func(x, colW float64, items []kv, boldFirst bool) float64 {
		y := l.y
		valW := colW - labelW - gap - 14
		for i, it := range items {
			lines := valueLines(it.v, (boldFirst && i == 0) || m.strong[it.k], valW)
			if len(lines) == 0 {
				lines = [][]piece{{{"-", fReg, 0}}}
			}
			l.pg.textF(x, y-9, 8.5, fReg, cMuted, it.k)
			l.pg.textF(x+labelW, y-9, 9, fReg, cMuted, ":")
			for j, ln := range lines {
				for _, pc := range ln {
					l.pg.textF(x+labelW+gap+pc.x, y-9-float64(j)*lh, size, pc.f, cText, pc.s)
				}
			}
			y -= 14 + float64(len(lines)-1)*lh
		}
		return y
	}
	y1 := draw(marginL, leftW, m.party, true)
	y2 := draw(marginL+leftW+8, rightW-8, m.meta, false)
	l.y = min(y1, y2) - 8
}

// cellLines memecah sel: baris pertama ukuran utama, baris berikutnya kecil (keterangan).
func cellLines(v string, w float64) (main []string, sub []string) {
	parts := strings.Split(v, "\n")
	main = wrapText(parts[0], 9.5, false, w)
	for _, s := range parts[1:] {
		sub = append(sub, wrapText(s, 8, false, w)...)
	}
	return main, sub
}

func (l *layout) table() {
	m := l.m
	if len(m.cols) == 0 {
		return
	}
	const pad = 5.0
	width := marginR - marginL
	vlines := func(top, bottom float64) {
		x := marginL
		for _, c := range m.cols[:len(m.cols)-1] {
			x += c.w
			l.pg.lineC(x, top, x, bottom, 0.5, cBorder)
		}
		l.pg.lineC(marginL, top, marginL, bottom, 0.5, cBorder)
		l.pg.lineC(marginR, top, marginR, bottom, 0.5, cBorder)
	}
	head := func() {
		// Judul kolom boleh dua baris (mis. "QTY (EKOR)").
		maxL := 1
		heads := make([][]string, len(m.cols))
		for i, c := range m.cols {
			heads[i] = wrapText(strings.ToUpper(c.title), 8, true, c.w-2*pad)
			maxL = max(maxL, len(heads[i]))
		}
		h := float64(maxL)*10 + 12
		l.ensure(h + 24)
		l.pg.box(marginL, l.y-h, width, h, &cHeadFill, nil, 0)
		x := marginL
		for i, c := range m.cols {
			for j, ln := range heads[i] {
				yy := l.y - 14 - float64(j)*10
				if c.right {
					l.pg.textFRight(x+c.w-pad, yy, 8, fBold, cHeadText, ln)
				} else {
					l.pg.textF(x+pad, yy, 8, fBold, cHeadText, ln)
				}
			}
			x += c.w
		}
		l.pg.lineC(marginL, l.y, marginR, l.y, 0.5, cBorder)
		l.pg.lineC(marginL, l.y-h, marginR, l.y-h, 0.8, cBorder)
		vlines(l.y, l.y-h)
		l.y -= h
	}
	head()
	drawRow := func(row []string, f font, fill *rgb) {
		mains := make([][]string, len(m.cols))
		subs := make([][]string, len(m.cols))
		inline := make([]string, len(m.cols))
		hMax := 0.0
		for i, c := range m.cols {
			v := ""
			if i < len(row) {
				v = row[i]
			}
			mains[i], subs[i] = cellLines(v, c.w-2*pad)
			// Keterangan pendek ditaruh sebaris di belakang teks utama (mis. "Domba Jantan — AFB-039 · Dorper").
			if !c.right && len(mains[i]) == 1 && len(subs[i]) == 1 &&
				textWidth(mains[i][0], 9.5, f.bold())+textWidth("  "+subs[i][0], 8, false) <= c.w-2*pad {
				inline[i] = subs[i][0]
				subs[i] = nil
			}
			hMax = max(hMax, float64(len(mains[i]))*12+float64(len(subs[i]))*10)
		}
		h := hMax + 9
		if l.y-h < marginB {
			l.newPage()
			head()
		}
		if fill != nil {
			l.pg.box(marginL, l.y-h, width, h, fill, nil, 0)
		}
		x := marginL
		for i, c := range m.cols {
			yy := l.y - 13
			put := func(s string, size float64, ff font, cc rgb) {
				if c.right {
					l.pg.textFRight(x+c.w-pad, yy, size, ff, cc, s)
				} else {
					l.pg.textF(x+pad, yy, size, ff, cc, s)
				}
			}
			for _, ln := range mains[i] {
				put(ln, 9.5, f, cText)
				if inline[i] != "" {
					l.pg.textF(x+pad+textWidth(ln, 9.5, f.bold())+6, yy, 8, fReg, cMuted, inline[i])
				}
				yy -= 12
			}
			for _, ln := range subs[i] {
				put(ln, 8, fReg, cMuted)
				yy -= 10
			}
			x += c.w
		}
		vlines(l.y, l.y-h)
		l.y -= h
		l.pg.lineC(marginL, l.y, marginR, l.y, 0.5, cBorder)
	}
	for _, row := range m.rows {
		drawRow(row, fReg, nil)
	}
	if len(m.foot) > 0 {
		drawRow(m.foot, fBold, &cHeadFill)
	}
	l.y -= 14
}

// summary: kotak terbilang (kiri) dan kotak total (kanan), sejajar atasnya.
func (l *layout) summary() {
	m := l.m
	if m.words == "" && len(m.totals) == 0 {
		return
	}
	const rowH = 20.0
	totW := 210.0
	wordsW := marginR - marginL - totW - 14
	if len(m.totals) == 0 {
		wordsW = marginR - marginL
	}
	var wl []string
	if m.words != "" {
		wl = wrapText(m.words, 10, true, wordsW-20)
	}
	wordsH := 0.0
	if len(wl) > 0 {
		wordsH = 24 + float64(len(wl))*13
	}
	// Nama biaya bisa membawa keterangan (≤ 120 karakter): label dilipat agar tidak menabrak nominalnya.
	type totRow struct {
		lines []string
		size  float64
		f     font
		h     float64
	}
	totRows := make([]totRow, len(m.totals))
	totH := 0.0
	for i, t := range m.totals {
		r := totRow{size: 9, f: fReg}
		if i == len(m.totals)-1 {
			r.size, r.f = 11, fBold
		}
		r.lines = wrapText(t.k, r.size, r.f.bold(), totW-16-textWidth(t.v, r.size, r.f.bold())-8)
		r.h = max(rowH, float64(len(r.lines))*11+9)
		totRows[i] = r
		totH += r.h
	}
	l.ensure(max(wordsH, totH) + 4)
	top := l.y
	if len(wl) > 0 {
		l.pg.box(marginL, top-wordsH, wordsW, wordsH, &cSoftFill, &cBorder, 0.5)
		l.pg.textF(marginL+10, top-14, 7.5, fBold, cMuted, "TERBILANG")
		for i, ln := range wl {
			l.pg.textF(marginL+10, top-29-float64(i)*13, 10, fBoldItalic, cText, ln)
		}
	}
	if len(m.totals) > 0 {
		x := marginR - totW
		y := top
		for i, t := range m.totals {
			r := totRows[i]
			if i == len(m.totals)-1 {
				l.pg.box(x, y-r.h, totW, r.h, &cSoftFill, nil, 0)
			}
			l.pg.box(x, y-r.h, totW, r.h, nil, &cBorder, 0.5)
			for j, ln := range r.lines {
				l.pg.textF(x+8, y-13.5-float64(j)*11, r.size, r.f, cText, ln)
			}
			l.pg.textFRight(marginR-8, y-13.5, r.size, r.f, cText, t.v)
			y -= r.h
		}
	}
	l.y = top - max(wordsH, totH) - 14
}

func (l *layout) bigAmount() {
	if l.m.big == "" {
		return
	}
	l.ensure(46)
	l.pg.box(marginL, l.y-36, marginR-marginL, 36, &cSoftFill, &cBrand, 1)
	l.pg.textF(marginL+12, l.y-24, 17, fBold, cBrandDark, l.m.big)
	l.y -= 48
}

// payBoxHeight & drawPayBox: kotak rekening (lebar 300 pt) di kiri; tinggi dihitung lebih dulu agar bisa
// disejajarkan dengan blok tanda tangan di kanannya.
func (l *layout) payBox() (draw func(top float64), h float64) {
	pi := l.m.pay
	if pi == nil {
		return nil, 0
	}
	w := 300.0
	type line struct {
		label, val string
		size       float64
		f          font
	}
	var lines []line
	if pi.account != "" || pi.holder != "" || pi.bank != "" {
		if pi.holder != "" {
			lines = append(lines, line{"", strings.ToUpper(pi.holder), 11, fBold})
		}
		if pi.account != "" {
			lines = append(lines, line{"A/C No.", pi.account, 9.5, fBold})
		}
		if pi.bank != "" {
			lines = append(lines, line{"Bank", pi.bank, 9.5, fBold})
		}
	} else {
		for _, ln := range wrapText(pi.freeText, 9.5, false, w-20) {
			lines = append(lines, line{"", ln, 9.5, fReg})
		}
	}
	noteL := wrapText(pi.note, 7.5, false, w-20)
	h = 26 + float64(len(lines))*14 + float64(len(noteL))*10 + 6
	return func(top float64) {
		l.pg.box(marginL, top-h, w, h, nil, &cBorder, 0.6)
		l.pg.textF(marginL+10, top-14, 7.5, fBold, cMuted, "PEMBAYARAN MOHON DITRANSFER KE:")
		y := top - 30
		for _, ln := range lines {
			x := marginL + 10
			if ln.label != "" {
				l.pg.textF(x, y, 8.5, fReg, cMuted, ln.label)
				x += 42
			}
			l.pg.textF(x, y, ln.size, ln.f, cText, ln.val)
			y -= 14
		}
		for _, ln := range noteL {
			l.pg.textF(marginL+10, y-1, 7.5, fReg, cMuted, ln)
			y -= 10
		}
	}, h
}

func (l *layout) notes() {
	for _, n := range l.m.notes {
		lines := wrapText(n, 9.5, false, marginR-marginL)
		for _, ln := range lines {
			l.ensure(13)
			l.pg.textF(marginL, l.y-10, 9.5, fReg, cText, ln)
			l.y -= 13
		}
		l.y -= 3
	}
}

func (l *layout) signatures() {
	m := l.m
	if m.signPlace {
		// Kotak rekening (kiri) dan blok "Hormat kami" (kanan) sejajar, seperti invoice cetak biasa.
		drawPay, payH := l.payBox()
		const signH = 122.0
		l.ensure(max(payH, signH+16) + 6)
		top := l.y
		if drawPay != nil {
			drawPay(top)
		}
		sy := top - 16
		cx := marginR - 95
		place := fmtDateLong(m.signDate)
		if m.kop.city != "" {
			place = m.kop.city + ", " + place
		}
		l.pg.textFCenter(cx, sy-10, 9.5, fReg, cText, place)
		l.pg.textFCenter(cx, sy-23, 9.5, fReg, cText, "Hormat kami,")
		l.pg.textFCenter(cx, sy-36, 9.5, fBold, cText, m.kop.name)
		l.pg.lineC(cx-75, sy-92, cx+75, sy-92, 0.6, cText)
		under := firstNonEmpty(m.kop.signName, m.kop.name)
		l.pg.textFCenter(cx, sy-104, 8.5, fReg, cMuted, under)
		if m.kop.signTitle != "" && m.kop.signName != "" {
			l.pg.textFCenter(cx, sy-115, 8, fReg, cMuted, m.kop.signTitle)
		}
		l.y = top - max(payH, signH+16) - 10
		return
	}
	if drawPay, payH := l.payBox(); drawPay != nil {
		l.ensure(payH + 6)
		drawPay(l.y)
		l.y -= payH + 14
	}
	n := len(m.signers)
	if n == 0 {
		return
	}
	l.ensure(104)
	l.y -= 14
	// Kotak selebar sepertiga halaman: 1 penanda tangan di kanan, 2 di kiri & kanan, 3 merata.
	w := (marginR - marginL) / 3
	slots := map[int][]int{1: {2}, 2: {0, 2}}[n]
	if n > 3 {
		w = (marginR - marginL) / float64(n)
	}
	for i, s := range m.signers {
		slot := i
		if slots != nil {
			slot = slots[i]
		}
		cx := marginL + w*float64(slot) + w/2
		l.pg.textFCenter(cx, l.y-8, 9.5, fReg, cText, s.label)
		l.pg.lineC(cx-w/2+22, l.y-66, cx+w/2-22, l.y-66, 0.6, cText)
		if s.name != "" {
			l.pg.textFCenter(cx, l.y-78, 9, fBold, cText, s.name)
		}
		if s.title != "" {
			l.pg.textFCenter(cx, l.y-89, 8, fReg, cMuted, s.title)
		}
	}
	l.y -= 96
}

func (l *layout) closing() {
	if l.m.closing == "" {
		return
	}
	for _, ln := range wrapText(l.m.closing, 9, false, marginR-marginL) {
		l.ensure(14)
		l.pg.textF(marginL, l.y-10, 9, fReg, cMuted, ln)
		l.y -= 12
	}
}

// renderModel membuat PDF dari model; mengembalikan berkas dan jumlah halaman.
func renderModel(m *docModel) ([]byte, int) {
	doc := &pdfDoc{logo: m.logo}
	l := &layout{doc: doc, m: m}
	l.newPage()
	l.header()
	l.kvBlock()
	l.table()
	l.bigAmount()
	l.summary()
	l.notes()
	l.signatures()
	l.closing()
	total := len(doc.pages)
	for i, p := range doc.pages {
		p.lineC(marginL, marginB-16, marginR, marginB-16, 0.5, cBorder)
		p.textF(marginL, marginB-28, 7.5, fReg, cMuted, m.kop.name+" — AFMS · "+m.title+" "+m.number)
		p.textFRight(marginR, marginB-28, 7.5, fReg, cMuted, fmt.Sprintf("Halaman %d dari %d", i+1, total))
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
