package impor

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// Pembaca/penulis lembar kerja dengan stdlib saja (XLSX = zip + XML; CSV = encoding/csv).

// sheetRow adalah satu baris lembar; Num = nomor baris pada berkas (1 = baris judul).
type sheetRow struct {
	Num   int
	Cells []string
}

var errUnreadable = errors.New("impor: berkas tidak dapat dibaca")

// Batas keras pembacaan (anti zip-bomb): isi XML tak terkompres <= 64 MiB per bagian.
const maxPartBytes = 64 << 20

// readSheet mengenali format dari ISI (bukan nama): zip -> XLSX, selain itu CSV UTF-8.
func readSheet(b []byte) ([]sheetRow, error) {
	if isXLSX(b) {
		return readXLSX(b)
	}
	return readCSV(b)
}

func isXLSX(b []byte) bool { return bytes.HasPrefix(b, []byte("PK\x03\x04")) }

// ---- CSV ------------------------------------------------------------------------------------

func readCSV(b []byte) ([]sheetRow, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if bytes.IndexByte(b, 0) >= 0 { // biner bukan teks
		return nil, errUnreadable
	}
	firstLine := b
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		firstLine = b[:i]
	}
	comma := ','
	best := bytes.Count(firstLine, []byte(","))
	for _, c := range []rune{';', '\t'} {
		if n := bytes.Count(firstLine, []byte(string(c))); n > best {
			comma, best = c, n
		}
	}
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var out []sheetRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errUnreadable
		}
		line, _ := r.FieldPos(0)
		out = append(out, sheetRow{Num: line, Cells: rec})
	}
	return out, nil
}

// ---- XLSX (baca) ----------------------------------------------------------------------------

func zipPart(zr *zip.Reader, name string) ([]byte, bool, error) {
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, true, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxPartBytes+1))
		_ = rc.Close()
		if err != nil {
			return nil, true, err
		}
		if len(data) > maxPartBytes {
			return nil, true, errors.New("bagian terlalu besar")
		}
		return data, true, nil
	}
	return nil, false, nil
}

func readXLSX(b []byte) ([]sheetRow, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, errUnreadable
	}
	sheetPath, err := firstSheetPath(zr)
	if err != nil {
		return nil, errUnreadable
	}
	shared, err := readSharedStrings(zr)
	if err != nil {
		return nil, errUnreadable
	}
	data, ok, err := zipPart(zr, sheetPath)
	if err != nil || !ok {
		return nil, errUnreadable
	}
	rows, err := parseSheetXML(data, shared)
	if err != nil {
		return nil, errUnreadable
	}
	return rows, nil
}

func firstSheetPath(zr *zip.Reader) (string, error) {
	wb, ok, err := zipPart(zr, "xl/workbook.xml")
	if err != nil || !ok {
		return "", errUnreadable
	}
	var book struct {
		Sheets []struct {
			RID string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := xml.Unmarshal(wb, &book); err != nil || len(book.Sheets) == 0 {
		return "", errUnreadable
	}
	rid := book.Sheets[0].RID
	relsData, ok, err := zipPart(zr, "xl/_rels/workbook.xml.rels")
	if err != nil {
		return "", err
	}
	if ok && rid != "" {
		var rels struct {
			Rel []struct {
				ID     string `xml:"Id,attr"`
				Target string `xml:"Target,attr"`
			} `xml:"Relationship"`
		}
		if err := xml.Unmarshal(relsData, &rels); err != nil {
			return "", errUnreadable
		}
		for _, r := range rels.Rel {
			if r.ID == rid {
				t := r.Target
				if strings.HasPrefix(t, "/") {
					return strings.TrimPrefix(t, "/"), nil
				}
				return path.Clean("xl/" + t), nil
			}
		}
	}
	return "xl/worksheets/sheet1.xml", nil
}

func readSharedStrings(zr *zip.Reader) ([]string, error) {
	data, ok, err := zipPart(zr, "xl/sharedStrings.xml")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out []string
	var cur strings.Builder
	inSI, inT := false, false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				cur.Reset()
			case "t":
				inT = inSI
			case "rPh": // pelafalan furigana: lewati isinya
				if err := dec.Skip(); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "si":
				out = append(out, cur.String())
				inSI = false
			}
		case xml.CharData:
			if inT {
				cur.Write(t)
			}
		}
	}
	return out, nil
}

// colIndex mengubah "AB12" menjadi 27 (0-based); -1 bila tidak valid.
func colIndex(ref string) int {
	n, seen := 0, false
	for _, c := range ref {
		if c >= 'A' && c <= 'Z' {
			n = n*26 + int(c-'A'+1)
			seen = true
			continue
		}
		if c >= 'a' && c <= 'z' {
			n = n*26 + int(c-'a'+1)
			seen = true
			continue
		}
		break
	}
	if !seen {
		return -1
	}
	return n - 1
}

func parseSheetXML(data []byte, shared []string) ([]sheetRow, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var rows []sheetRow
	var cur *sheetRow
	autoRow := 0
	var (
		cellCol  int
		cellType string
		val      strings.Builder
		inV, inT bool
		inCell   bool
	)
	const maxCols = 200
	put := func(col int, s string) {
		if col < 0 || col >= maxCols || cur == nil {
			return
		}
		for len(cur.Cells) <= col {
			cur.Cells = append(cur.Cells, "")
		}
		cur.Cells[col] = s
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				autoRow++
				num := autoRow
				for _, a := range t.Attr {
					if a.Name.Local == "r" {
						if n, err := strconv.Atoi(a.Value); err == nil && n > 0 {
							num = n
							autoRow = n
						}
					}
				}
				cur = &sheetRow{Num: num}
			case "c":
				if cur == nil {
					continue
				}
				inCell = true
				cellType = ""
				val.Reset()
				cellCol = len(cur.Cells)
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "r":
						if c := colIndex(a.Value); c >= 0 {
							cellCol = c
						}
					case "t":
						cellType = a.Value
					}
				}
			case "v":
				inV = inCell
			case "t":
				inT = inCell && cellType == "inlineStr"
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				inV = false
			case "t":
				inT = false
			case "c":
				if !inCell {
					continue
				}
				s := strings.TrimSpace(val.String())
				switch cellType {
				case "s":
					if i, err := strconv.Atoi(s); err == nil && i >= 0 && i < len(shared) {
						s = shared[i]
					} else {
						s = ""
					}
				case "b":
					if s == "1" {
						s = "TRUE"
					} else {
						s = "FALSE"
					}
				case "e":
					s = ""
				case "inlineStr", "str", "d":
				default:
					s = normNumber(s)
				}
				put(cellCol, s)
				inCell = false
			case "row":
				if cur != nil {
					rows = append(rows, *cur)
				}
				cur = nil
			}
		case xml.CharData:
			if inV || inT {
				val.Write(t)
			}
		}
	}
	return rows, nil
}

// normNumber merapikan angka ilmiah (2.5E6 menjadi 2500000) agar terbaca sebagai desimal biasa.
func normNumber(s string) string {
	if s == "" || !strings.ContainsAny(s, "eE") {
		return s
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// ---- XLSX (tulis) ---------------------------------------------------------------------------

func colName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

type xlsxSheet struct {
	Name string
	Rows [][]string
}

func sheetXML(rows [][]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for ri, row := range rows {
		fmt.Fprintf(&b, `<row r="%d">`, ri+1)
		for ci, c := range row {
			if c == "" {
				continue
			}
			fmt.Fprintf(&b, `<c r="%s%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, colName(ci), ri+1, xmlEscape(c))
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

// writeXLSX menulis buku kerja minimal valid (sel teks inline).
func writeXLSX(sheets []xlsxSheet) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}
	var ct, wb, rels strings.Builder
	ct.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`)
	wb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	rels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i, s := range sheets {
		n := i + 1
		fmt.Fprintf(&ct, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		fmt.Fprintf(&wb, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEscape(s.Name), n, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
		if err := add(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), sheetXML(s.Rows)); err != nil {
			return nil, err
		}
	}
	ct.WriteString(`</Types>`)
	wb.WriteString(`</sheets></workbook>`)
	rels.WriteString(`</Relationships>`)
	if err := add("[Content_Types].xml", ct.String()); err != nil {
		return nil, err
	}
	if err := add("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`); err != nil {
		return nil, err
	}
	if err := add("xl/workbook.xml", wb.String()); err != nil {
		return nil, err
	}
	if err := add("xl/_rels/workbook.xml.rels", rels.String()); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeCSV menulis CSV UTF-8 (dengan BOM agar Excel membaca UTF-8).
func writeCSV(rows [][]string) []byte {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	return buf.Bytes()
}
