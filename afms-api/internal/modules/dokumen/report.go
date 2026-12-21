package dokumen

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// PDF laporan (A4 lanskap) bergaya kop farm yang sama dengan dokumen: logo, nama, slogan, alamat, kontak.
// Isinya disiapkan modul laporan (teks sel sudah berformat, kolom/KPI 💰 terlarang sudah dibuang) dan
// diteruskan lewat port yang dirakit di internal/app.

// ReportInput adalah isi laporan siap cetak.
type ReportInput struct {
	Title       string
	Period      string   // "Periode 1 Nov 2026 – 13 Nov 2026"
	Filters     []string // "Label: nilai"
	KPIs        []ReportKPI
	Columns     []ReportColumn
	Rows        [][]string
	Totals      []string // nil = tanpa baris Total
	GeneratedAt time.Time
}

// ReportKPI adalah satu kartu ringkasan.
type ReportKPI struct{ Label, Value, Sub string }

// ReportColumn adalah satu kolom tabel; Width relatif.
type ReportColumn struct {
	Label string
	Width float64
	Right bool
}

// RenderReport membuat PDF laporan dengan kop farm (Pengaturan → Umum) dan logonya.
func (s *Service) RenderReport(ctx context.Context, farmID string, in ReportInput) ([]byte, error) {
	kop := loadLetterhead(ctx, s.d.Q(ctx), farmID)
	return renderReport(kop, s.logoFor(ctx, farmID, kop.logoUploadID), in), nil
}

const (
	rpW, rpH = pageH, pageW // lanskap
	rpL      = 32.0
	rpR      = rpW - 32.0
	rpT      = rpH - 30.0
	rpB      = 44.0
)

// fitText memotong teks dengan "…" agar muat maxW.
func fitText(s string, size float64, bold bool, maxW float64) string {
	if textWidth(s, size, bold) <= maxW {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 {
		rs = rs[:len(rs)-1]
		if t := strings.TrimRight(string(rs), " ") + "…"; textWidth(t, size, bold) <= maxW {
			return t
		}
	}
	return ""
}

func renderReport(kop letterhead, logo *pdfImage, in ReportInput) []byte {
	doc := &pdfDoc{landscape: true, logo: logo}
	pg := doc.addPage()
	y := rpT
	printed := "Dicetak " + fmtDate(in.GeneratedAt.In(jakarta)) + " " + in.GeneratedAt.In(jakarta).Format("15.04")

	// --- kop (halaman 1) ---
	x, leftW, logoBottom := rpL, 380.0, y
	if logo != nil {
		const maxH, maxW = 46.0, 96.0
		h := maxH
		w := h * float64(logo.w) / float64(logo.h)
		if w > maxW {
			w, h = maxW, maxW*float64(logo.h)/float64(logo.w)
		}
		pg.image(rpL, y-h, w, h)
		logoBottom = y - h
		x += w + 10
		leftW -= w + 10
	}
	name := strings.ToUpper(kop.name)
	size := 14.0
	for size > 10 && textWidth(name, size, true) > leftW {
		size -= 0.5
	}
	pg.textF(x, y-13, size, fBold, cBrand, name)
	ly := y - 25
	for _, s := range []string{kop.tagline, kop.address, kop.contact()} {
		for _, ln := range wrapText(s, 8, false, leftW) {
			if ln != "" {
				pg.textF(x, ly, 8, fReg, cMuted, ln)
				ly -= 10
			}
		}
	}
	ly = min(ly, logoBottom-2)
	// Kanan: judul laporan, periode, waktu cetak.
	ry := y - 14
	for _, ln := range wrapText(in.Title, 14, true, 330) {
		pg.textFRight(rpR, ry, 14, fBold, cText, ln)
		ry -= 16
	}
	for _, s := range []string{in.Period, printed} {
		if s != "" {
			pg.textFRight(rpR, ry, 8.5, fReg, cMuted, s)
			ry -= 11
		}
	}
	y = min(ly, ry) - 4
	pg.lineC(rpL, y, rpR, y, 1, cBrand)
	y -= 12

	// --- saringan aktif ---
	if len(in.Filters) > 0 {
		for _, ln := range wrapText("Saringan: "+strings.Join(in.Filters, " · "), 8, false, rpR-rpL) {
			pg.textF(rpL, y-8, 8, fReg, cHeadText, ln)
			y -= 11
		}
		y -= 4
	}

	// --- kartu ringkasan (KPI), maksimal 6 per baris ---
	for i := 0; i < len(in.KPIs); i += 6 {
		row := in.KPIs[i:min(i+6, len(in.KPIs))]
		const gap, h = 8.0, 40.0
		w := (rpR - rpL - gap*5) / 6
		for j, k := range row {
			bx := rpL + float64(j)*(w+gap)
			pg.box(bx, y-h, w, h, &cSoftFill, &cBorder, 0.5)
			pg.textF(bx+7, y-11, 7.5, fReg, cMuted, fitText(k.Label, 7.5, false, w-14))
			pg.textF(bx+7, y-25, 11.5, fBold, cText, fitText(k.Value, 11.5, true, w-14))
			if k.Sub != "" {
				pg.textF(bx+7, y-35, 7, fReg, cMuted, fitText(k.Sub, 7, false, w-14))
			}
		}
		y -= h + 8
	}
	y -= 4

	// --- tabel ---
	fs, rowH := 7.5, 15.0
	if len(in.Columns) > 12 {
		fs, rowH = 6.5, 13.0
	}
	const noW, pad = 26.0, 4.0
	avail := rpR - rpL - noW
	var sum float64
	for _, c := range in.Columns {
		sum += max(c.Width, 1)
	}
	widths := make([]float64, len(in.Columns))
	for i, c := range in.Columns {
		widths[i] = max(c.Width, 1) / sum * avail
	}
	vlines := func(top, bottom float64) {
		xx := rpL
		pg.lineC(xx, top, xx, bottom, 0.4, cBorder)
		xx += noW
		for _, w := range widths {
			pg.lineC(xx, top, xx, bottom, 0.4, cBorder)
			xx += w
		}
	}
	cell := func(xx, w, yy float64, s string, right, bold bool) {
		f := fReg
		if bold {
			f = fBold
		}
		s = fitText(s, fs, bold, w-2*pad)
		if right {
			pg.textFRight(xx+w-pad, yy, fs, f, cText, s)
		} else {
			pg.textF(xx+pad, yy, fs, f, cText, s)
		}
	}
	head := func() {
		h := rowH + 5
		pg.box(rpL, y-h, rpR-rpL, h, &cHeadFill, nil, 0)
		pg.lineC(rpL, y, rpR, y, 0.6, cBorder)
		pg.lineC(rpL, y-h, rpR, y-h, 0.8, cBorder)
		ty := y - h/2 - fs/2 + 1.5
		pg.textF(rpL+pad, ty, fs, fBold, cHeadText, "No")
		xx := rpL + noW
		for i, c := range in.Columns {
			lbl := fitText(c.Label, fs, true, widths[i]-2*pad)
			if c.Right {
				pg.textFRight(xx+widths[i]-pad, ty, fs, fBold, cHeadText, lbl)
			} else {
				pg.textF(xx+pad, ty, fs, fBold, cHeadText, lbl)
			}
			xx += widths[i]
		}
		vlines(y, y-h)
		pg.lineC(rpR, y, rpR, y-h, 0.4, cBorder)
		y -= h
	}
	newPage := func() {
		pg = doc.addPage()
		y = rpT
		// Halaman lanjutan: kepala ringkas.
		pg.textF(rpL, y-10, 9, fBold, cBrand, fitText(strings.ToUpper(kop.name), 9, true, 300))
		pg.textFRight(rpR, y-10, 9, fBold, cText, fitText(in.Title, 9, true, 380))
		if in.Period != "" {
			pg.textFRight(rpR, y-21, 7.5, fReg, cMuted, in.Period)
		}
		y -= 28
		pg.lineC(rpL, y, rpR, y, 0.8, cBrand)
		y -= 10
		head()
	}
	drawRow := func(no string, cells []string, bold bool, fill *rgb) {
		if y-rowH < rpB {
			newPage()
		}
		if fill != nil {
			pg.box(rpL, y-rowH, rpR-rpL, rowH, fill, nil, 0)
		}
		ty := y - rowH/2 - fs/2 + 1.5
		cell(rpL, noW, ty, no, false, bold)
		xx := rpL + noW
		for i, c := range in.Columns {
			v := ""
			if i < len(cells) {
				v = cells[i]
			}
			cell(xx, widths[i], ty, v, c.Right, bold)
			xx += widths[i]
		}
		vlines(y, y-rowH)
		pg.lineC(rpR, y, rpR, y-rowH, 0.4, cBorder)
		y -= rowH
		pg.lineC(rpL, y, rpR, y, 0.4, cBorder)
	}
	if len(in.Columns) > 0 {
		if y-(rowH+5)-rowH < rpB {
			newPage()
		} else {
			head()
		}
		if len(in.Rows) == 0 {
			drawRow("", []string{"Tidak ada data pada periode/filter ini."}, false, nil)
		}
		for i, r := range in.Rows {
			var fill *rgb
			if i%2 == 1 {
				fill = &cZebra
			}
			drawRow(fmt.Sprint(i+1), r, false, fill)
		}
		if in.Totals != nil {
			drawRow("", totalsWithLabel(in.Totals), true, &cHeadFill)
		}
	}

	// --- kaki halaman ---
	total := len(doc.pages)
	for i, p := range doc.pages {
		p.lineC(rpL, rpB-14, rpR, rpB-14, 0.5, cBorder)
		p.textF(rpL, rpB-25, 7, fReg, cMuted, fitText(kop.name+" — AFMS · "+in.Title+" · "+printed, 7, false, 560))
		p.textFRight(rpR, rpB-25, 7, fReg, cMuted, fmt.Sprintf("Halaman %d dari %d", i+1, total))
	}
	return doc.bytes()
}

// totalsWithLabel menaruh "Total" di sel pertama bila sel itu kosong (kolom teks).
func totalsWithLabel(t []string) []string {
	out := append([]string(nil), t...)
	if len(out) > 0 && out[0] == "" {
		out[0] = "Total"
	}
	return out
}

var cZebra = hexRGB(0xfa, 0xfb, 0xfc)
