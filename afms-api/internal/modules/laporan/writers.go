package laporan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/httpx"
)

// --- CSV ---------------------------------------------------------------------

var csvNumRe = regexp.MustCompile(`^[+-]?\d+([.,]\d+)?$`)

// safeCell menetralkan injeksi rumus: sel teks berawalan = @ tab CR, atau + / - yang bukan bilangan, diberi apostrof.
func safeCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '@', '\t', '\r':
		return "'" + s
	case '+', '-':
		if !csvNumRe.MatchString(s) {
			return "'" + s
		}
	}
	return s
}

func isTextCol(c Column) bool {
	switch c.Type {
	case TText, TStatus, TDate, TDateTime, TBoolean:
		return true
	}
	return false
}

// writeCSV: UTF-8 ber-BOM, pemisah koma; seluruh baris, tanpa baris Total.
func writeCSV(w io.Writer, ds *dataset) error {
	if _, err := io.WriteString(w, "\xEF\xBB\xBF"); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	head := make([]string, len(ds.cols))
	for i, c := range ds.cols {
		head[i] = safeCell(c.Label)
	}
	if err := cw.Write(head); err != nil {
		return err
	}
	rec := make([]string, len(ds.cols))
	for _, row := range ds.rows {
		for i, c := range ds.cols {
			s := plainCell(c, row[i])
			if isTextCol(c) {
				s = safeCell(s)
			}
			rec[i] = s
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// --- XLSX (zip + XML buatan sendiri) -------------------------------------------

func colName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r != 0xFFFE && r != 0xFFFF && !(r >= 0xD800 && r <= 0xDFFF)):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Indeks gaya (xl/styles.xml): 0 umum · 1 judul kolom · 2 tanggal · 3 bilangan bulat #,##0 · 4 desimal 0.0 ·
// 5 desimal 0.000 · 6 total (tebal) bulat · 7 total (tebal) desimal · 8 total teks (tebal) · 9 tanggal-waktu.
const xlsxStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<numFmts count="4"><numFmt numFmtId="164" formatCode="yyyy\-mm\-dd"/><numFmt numFmtId="165" formatCode="#,##0.0"/><numFmt numFmtId="166" formatCode="#,##0.000"/><numFmt numFmtId="167" formatCode="yyyy\-mm\-dd\ hh:mm"/></numFmts>
<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>
<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFE5E7EB"/><bgColor indexed="64"/></patternFill></fill></fills>
<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
<cellXfs count="10">
<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
<xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/>
<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
<xf numFmtId="3" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
<xf numFmtId="165" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
<xf numFmtId="166" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
<xf numFmtId="3" fontId="1" fillId="0" borderId="0" xfId="0" applyNumberFormat="1" applyFont="1"/>
<xf numFmtId="165" fontId="1" fillId="0" borderId="0" xfId="0" applyNumberFormat="1" applyFont="1"/>
<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/>
<xf numFmtId="167" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
</cellXfs>
</styleSheet>`

// xlsxSerial menghitung nomor seri tanggal Excel (hari sejak 1899-12-30).
func xlsxSerial(t time.Time) float64 {
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	return t.Sub(base).Hours() / 24
}

func writeXLSX(w io.Writer, ds *dataset) error {
	zw := zip.NewWriter(w)
	put := func(name, body string) error {
		f, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, body)
		return err
	}
	const head = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	for _, f := range [][2]string{
		{"[Content_Types].xml", head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`},
		{"_rels/.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", head + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Laporan" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"xl/styles.xml", xlsxStyles},
	} {
		if err := put(f[0], f[1]); err != nil {
			return err
		}
	}
	sw, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	var sb strings.Builder
	flush := func() error {
		_, err := io.WriteString(sw, sb.String())
		sb.Reset()
		return err
	}
	sb.WriteString(head + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane xSplit="1" ySplit="1" topLeftCell="B2" activePane="bottomRight" state="frozen"/></sheetView></sheetViews><cols>`)
	for i, c := range ds.cols {
		wd := float64(c.Width) / 6.5
		if wd < 10 {
			wd = 10
		}
		fmt.Fprintf(&sb, `<col min="%d" max="%d" width="%.1f" customWidth="1"/>`, i+1, i+1, wd)
	}
	sb.WriteString(`</cols><sheetData>`)
	str := func(ref string, style int, s string) {
		if s == "" {
			return
		}
		fmt.Fprintf(&sb, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, xmlEscape(s))
	}
	num := func(ref string, style int, f float64) {
		fmt.Fprintf(&sb, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style, strconv.FormatFloat(f, 'f', -1, 64))
	}
	sb.WriteString(`<row r="1">`)
	for i, c := range ds.cols {
		str(colName(i)+"1", 1, c.Label)
	}
	sb.WriteString(`</row>`)
	cell := func(i int, c Column, v any, r int, total bool) {
		ref := colName(i) + strconv.Itoa(r)
		if v == nil {
			return
		}
		bold := func(a, b int) int {
			if total {
				return b
			}
			return a
		}
		switch c.Type {
		case TInteger, TMoney:
			if n, ok := v.(int64); ok {
				num(ref, bold(3, 6), float64(n))
			}
		case TWeight:
			if n, ok := v.(int64); ok {
				num(ref, bold(4, 7), float64(n)/1000)
			}
		case TNumber:
			if f, ok := v.(float64); ok {
				num(ref, bold(5, 7), f)
			}
		case TPercent:
			if f, ok := v.(float64); ok {
				num(ref, bold(4, 7), f)
			}
		case TDate:
			if s, ok := v.(string); ok {
				if t, err := time.Parse("2006-01-02", s); err == nil {
					num(ref, 2, xlsxSerial(t))
					return
				}
				str(ref, 0, s)
			}
		case TDateTime:
			if s, ok := v.(string); ok {
				if t, err := time.Parse(time.RFC3339, s); err == nil {
					lt := t.In(httpx.Jakarta)
					num(ref, 9, xlsxSerial(time.Date(lt.Year(), lt.Month(), lt.Day(), lt.Hour(), lt.Minute(), lt.Second(), 0, time.UTC)))
					return
				}
				str(ref, 0, s)
			}
		default:
			str(ref, bold(0, 8), safeCell(plainCell(c, v)))
		}
	}
	for r, row := range ds.rows {
		fmt.Fprintf(&sb, `<row r="%d">`, r+2)
		for i, c := range ds.cols {
			cell(i, c, row[i], r+2, false)
		}
		sb.WriteString(`</row>`)
		if sb.Len() > 1<<16 {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if ds.totals != nil {
		r := len(ds.rows) + 2
		fmt.Fprintf(&sb, `<row r="%d">`, r)
		for i, c := range ds.cols {
			if ds.totals[i] == nil {
				if i == 0 {
					str(colName(0)+strconv.Itoa(r), 8, "Total")
				}
				continue
			}
			cell(i, c, ds.totals[i], r, true)
		}
		sb.WriteString(`</row>`)
	}
	sb.WriteString(`</sheetData></worksheet>`)
	if err := flush(); err != nil {
		return err
	}
	return zw.Close()
}

// --- PDF (stdlib saja; Helvetica baku, WinAnsi) --------------------------------

// Lebar karakter Helvetica (per 1000 em) untuk ASCII 32..126.
var helvWidths = [...]int{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, // 32-47
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, // 48-63
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, // 64-79
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, // 80-95
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, // 96-111
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, // 112-126
}

func textWidth(s string, size float64, bold bool) float64 {
	w := 0
	for _, r := range s {
		if r >= 32 && r <= 126 {
			w += helvWidths[r-32]
		} else {
			w += 556
		}
	}
	f := float64(w) * size / 1000
	if bold {
		f *= 1.06
	}
	return f
}

// pdfBytes mengonversi teks UTF-8 ke WinAnsi (cp1252) untuk operator Tj; karakter di luar jangkauan jadi '?'.
func pdfBytes(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			out = append(out, '\\', byte(r))
		case r >= 32 && r < 127:
			out = append(out, byte(r))
		case r == '–':
			out = append(out, 0x96)
		case r == '—':
			out = append(out, 0x97)
		case r == '…':
			out = append(out, 0x85)
		case r == '’' || r == '‘':
			out = append(out, 0x27)
		case r == '“' || r == '”':
			out = append(out, 0x22)
		case r == '•':
			out = append(out, 0x95)
		case r == '−':
			out = append(out, '-')
		case r >= 0xA0 && r <= 0xFF:
			out = append(out, byte(r))
		default:
			out = append(out, '?')
		}
	}
	return out
}

func fitText(s string, size, maxW float64, bold bool) string {
	if textWidth(s, size, bold) <= maxW {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 {
		rs = rs[:len(rs)-1]
		if t := string(rs) + "..."; textWidth(t, size, bold) <= maxW {
			return t
		}
	}
	return ""
}

type pdfPage struct{ buf bytes.Buffer }

func (p *pdfPage) text(x, y, size float64, bold bool, s string) {
	f := "F1"
	if bold {
		f = "F2"
	}
	fmt.Fprintf(&p.buf, "BT /%s %.1f Tf %.2f %.2f Td (", f, size, x, y)
	p.buf.Write(pdfBytes(s))
	p.buf.WriteString(") Tj ET\n")
}

func (p *pdfPage) rect(x, y, w, h float64, gray float64) {
	fmt.Fprintf(&p.buf, "%.2f g %.2f %.2f %.2f %.2f re f 0 g\n", gray, x, y, w, h)
}

func (p *pdfPage) line(x1, y1, x2, y2 float64, gray float64) {
	fmt.Fprintf(&p.buf, "%.2f G 0.5 w %.2f %.2f m %.2f %.2f l S 0 G\n", gray, x1, y1, x2, y2)
}

func periodLabel(ds *dataset) string {
	if !ds.rng.Valid {
		return "Periode: semua"
	}
	f, t := ds.rng.From, ds.rng.To
	if f.Equal(t) {
		return "Periode " + dateID(httpx.FormatDate(f))
	}
	return "Periode " + dateID(httpx.FormatDate(f)) + " – " + dateID(httpx.FormatDate(t))
}

func writePDF(w io.Writer, ds *dataset, now time.Time) error {
	const (
		pageW, pageH = 841.89, 595.28 // A4 lanskap
		margin       = 28.0
		headH        = 56.0
		rowH         = 13.0
		footH        = 24.0
	)
	size := 7.0
	if len(ds.cols) > 12 {
		size = 6.0
	}
	avail := pageW - 2*margin
	var sum float64
	for _, c := range ds.cols {
		sum += float64(c.Width)
	}
	widths := make([]float64, len(ds.cols))
	for i, c := range ds.cols {
		widths[i] = float64(c.Width) / sum * avail
	}
	numeric := func(c Column) bool {
		switch c.Type {
		case TInteger, TNumber, TPercent, TMoney, TWeight:
			return true
		}
		return false
	}

	// Baris yang akan dicetak: data + (opsional) Total.
	type line struct {
		cells []string
		bold  bool
	}
	var lines []line
	for _, row := range ds.rows {
		cells := make([]string, len(ds.cols))
		for i, c := range ds.cols {
			cells[i] = displayCell(c, row[i])
		}
		lines = append(lines, line{cells: cells})
	}
	if ds.totals != nil {
		cells := make([]string, len(ds.cols))
		for i, c := range ds.cols {
			if ds.totals[i] != nil {
				cells[i] = displayCell(c, ds.totals[i])
			} else if i == 0 {
				cells[i] = "Total"
			}
		}
		lines = append(lines, line{cells: cells, bold: true})
	}

	usable := float64(pageH) - 2*float64(margin) - float64(headH) - float64(footH) - float64(rowH)
	perPage := int(usable / float64(rowH))
	if perPage < 1 {
		perPage = 1
	}
	nPages := (len(lines) + perPage - 1) / perPage
	if nPages == 0 {
		nPages = 1
	}
	pages := make([]*pdfPage, nPages)
	sub := periodLabel(ds) + " · " + thousands(int64(len(ds.rows))) + " baris · Dibuat " + dateTimeID(now.In(httpx.Jakarta).Format(time.RFC3339))
	for pi := 0; pi < nPages; pi++ {
		pg := &pdfPage{}
		pages[pi] = pg
		top := pageH - margin
		pg.text(margin, top-14, 14, true, ds.def.Title)
		pg.text(margin, top-28, 8, false, sub)
		y := top - headH
		// Kepala tabel.
		pg.rect(margin, y-rowH+3, avail, rowH, 0.9)
		x := margin
		for i, c := range ds.cols {
			s := fitText(c.Label, size, widths[i]-6, true)
			if numeric(c) {
				pg.text(x+widths[i]-3-textWidth(s, size, true), y-rowH+6.5, size, true, s)
			} else {
				pg.text(x+3, y-rowH+6.5, size, true, s)
			}
			x += widths[i]
		}
		y -= rowH
		from := pi * perPage
		to := min(from+perPage, len(lines))
		for _, ln := range lines[from:to] {
			x = margin
			for i, c := range ds.cols {
				s := fitText(ln.cells[i], size, widths[i]-6, ln.bold)
				if numeric(c) {
					pg.text(x+widths[i]-3-textWidth(s, size, ln.bold), y-rowH+6.5, size, ln.bold, s)
				} else {
					pg.text(x+3, y-rowH+6.5, size, ln.bold, s)
				}
				x += widths[i]
			}
			pg.line(margin, y-rowH+3, margin+avail, y-rowH+3, 0.85)
			y -= rowH
		}
		pg.text(pageW-margin-60, margin-8, 7, false, fmt.Sprintf("Halaman %d dari %d", pi+1, nPages))
	}

	// Rakit objek PDF: 1 katalog, 2 pages, 3 F1, 4 F2, lalu per halaman: konten (5+2i) dan halaman (6+2i).
	var out bytes.Buffer
	offsets := []int{0}
	obj := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, body)
	}
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	kids := make([]string, nPages)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", 6+2*i)
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), nPages))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, pg := range pages {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", len(offsets)-1, pg.buf.Len())
		out.Write(pg.buf.Bytes())
		out.WriteString("endstream\nendobj\n")
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", pageW, pageH, 5+2*i))
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	_, err := w.Write(out.Bytes())
	return err
}
