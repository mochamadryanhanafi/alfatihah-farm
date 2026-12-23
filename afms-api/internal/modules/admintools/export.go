package admintools

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"afms-api/internal/platform/auth"
)

// Format dan batas ekspor (WA-26).
const (
	FormatXLSX = "xlsx"
	FormatCSV  = "csv"
	FormatPDF  = "pdf"

	SyncRowLimit  = 5_000   // ≤ → langsung 201; > → Job 202
	MaxExportRows = 200_000 // > → 422 out_of_range

	ContentTypeCSV  = "text/csv; charset=utf-8"
	ContentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	ContentTypePDF  = "application/pdf"
)

// ExportResources adalah enum export_resource (§4).
var ExportResources = map[string]bool{
	"livestock": true, "livestock_intakes": true, "weighings": true, "livestock_exits": true, "stock_items": true,
	"stock_purchases": true, "master_data": true, "invoices": true, "payments": true, "expenses": true, "revenues": true,
	"profitability": true, "audit_logs": true,
}

// DatasetKeys adalah enum dataset_key (§4), dipakai untuk resource master_data.
var DatasetKeys = map[string]bool{
	"farms": true, "pens": true, "blocks": true, "shifts": true, "task-categories": true, "task-templates": true,
	"stock-categories": true, "kpi-definitions": true, "diseases": true, "medicines": true, "vaccines": true, "breeds": true,
	"weight-grades": true, "animal-types": true, "suppliers": true, "products": true, "warehouses": true,
	"storage-locations": true, "expense-categories": true, "revenue-categories": true, "positions": true,
	"treatment-types": true, "mortality-causes": true, "sales-services": true,
}

// ExportRequest adalah permintaan ekspor yang sudah divalidasi bentuknya.
type ExportRequest struct {
	Resource     string         `json:"resource"`
	Format       string         `json:"format"`
	Dataset      string         `json:"dataset,omitempty"`
	Filters      map[string]any `json:"filters,omitempty"`
	SelectionIDs []string       `json:"selection_ids,omitempty"`
}

// Source adalah sumber baris satu ekspor. Dibuat per permintaan oleh Exporter dengan principal pemanggil, sehingga
// lingkup farm, hak pengguna, dan penyembunyian 💰 sama persis dengan query daftar sumbernya (kolom 💰 yang tak
// boleh dilihat TIDAK ada di Columns). Bobot dalam kg 1 desimal (kolom berlabel "(kg)"), tanggal YYYY-MM-DD,
// uang bilangan bulat rupiah.
type Source interface {
	Columns() []string
	// Count menghitung jumlah baris tanpa menuliskannya (menentukan sinkron/asinkron/terlalu besar).
	Count(ctx context.Context) (int, error)
	// Each memanggil fn untuk tiap baris sesuai urutan kolom, tanpa paging. fn error → berhenti.
	Each(ctx context.Context, fn func(row []string) error) error
}

// Exporter adalah SEAM yang didaftarkan domain lain: satu per export_resource.
type Exporter interface {
	Resource() string
	// ViewPermission = izin lihat sumber (dicek di service; export.run dicek router). Tanpa itu → 403.
	ViewPermission() string
	// FilterNames = nama saringan yang diterima (sama dengan query endpoint daftar sumber). Selain itu →
	// 422 `Saringan "{nama}" tidak dikenal.`
	FilterNames() []string
	// Open menyiapkan Source. Nilai saringan salah → kembalikan *apperr.Error 422 validation_failed.
	// ctx membawa Principal (juga di pekerja latar: Principal pemilik pekerjaan dipulihkan dari snapshot izin).
	Open(ctx context.Context, p *auth.Principal, req ExportRequest) (Source, error)
}

// Registry menyimpan Exporter terdaftar. Aman untuk konkurensi.
type Registry struct {
	mu sync.RWMutex
	m  map[string]Exporter
}

// NewRegistry membuat registri kosong.
func NewRegistry() *Registry { return &Registry{m: map[string]Exporter{}} }

// Register mendaftarkan exporter; panic bila resource bukan export_resource atau terdaftar dua kali (kesalahan rakitan).
func (r *Registry) Register(e Exporter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !ExportResources[e.Resource()] {
		panic("admintools: resource ekspor tidak dikenal: " + e.Resource())
	}
	if _, dup := r.m[e.Resource()]; dup {
		panic("admintools: exporter terdaftar dua kali: " + e.Resource())
	}
	r.m[e.Resource()] = e
}

// Get mengembalikan exporter atau nil.
func (r *Registry) Get(resource string) Exporter {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.m[resource]
}

// Resources mengembalikan resource terdaftar (terurut).
func (r *Registry) Resources() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.m))
	for k := range r.m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TableSource adalah Source dari tabel di memori — implementasi generik untuk domain yang sudah punya baris jadi.
type TableSource struct {
	Cols []string
	Rows [][]string
}

func (t TableSource) Columns() []string                  { return t.Cols }
func (t TableSource) Count(context.Context) (int, error) { return len(t.Rows), nil }
func (t TableSource) Each(ctx context.Context, fn func([]string) error) error {
	for _, r := range t.Rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := fn(r); err != nil {
			return err
		}
	}
	return nil
}

// FileExt dan ContentType menurut format.
func FileExt(format string) string { return format }

// ContentType menurut format.
func ContentType(format string) string {
	switch format {
	case FormatXLSX:
		return ContentTypeXLSX
	case FormatPDF:
		return ContentTypePDF
	}
	return ContentTypeCSV
}

// WriteFile menuliskan seluruh Source ke berkas berformat csv atau xlsx. Mengembalikan isi dan jumlah baris.
func WriteFile(ctx context.Context, src Source, format string) ([]byte, int, error) {
	var buf bytes.Buffer
	var n int
	var err error
	switch format {
	case FormatCSV:
		n, err = writeCSV(ctx, &buf, src)
	case FormatXLSX:
		n, err = writeXLSX(ctx, &buf, src)
	default:
		return nil, 0, fmt.Errorf("admintools: format %q tidak didukung penulis generik", format)
	}
	if err != nil {
		return nil, 0, err
	}
	return buf.Bytes(), n, nil
}

// safeCell menetralkan injeksi rumus (CSV/Excel injection): sel teks berawalan = @ tab CR, atau + / - yang
// bukan bilangan, diberi awalan apostrof.
func safeCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '@', '\t', '\r':
		return "'" + s
	case '+', '-':
		if !numberRe.MatchString(s) {
			return "'" + s
		}
	}
	return s
}

var numberRe = regexp.MustCompile(`^[+-]?\d+([.,]\d+)?$`)

// writeCSV: UTF-8 ber-BOM, pemisah koma (WA-26).
func writeCSV(ctx context.Context, buf *bytes.Buffer, src Source) (int, error) {
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(buf)
	cols := src.Columns()
	if err := w.Write(safeRow(cols)); err != nil {
		return 0, err
	}
	n := 0
	err := src.Each(ctx, func(row []string) error {
		n++
		return w.Write(safeRow(padRow(row, len(cols))))
	})
	if err != nil {
		return 0, err
	}
	w.Flush()
	return n, w.Error()
}

func safeRow(r []string) []string {
	out := make([]string, len(r))
	for i, c := range r {
		out[i] = safeCell(c)
	}
	return out
}

func padRow(r []string, n int) []string {
	if len(r) >= n {
		return r[:n]
	}
	return append(append([]string(nil), r...), make([]string, n-len(r))...)
}

// --- xlsx minimal (tanpa dependensi): satu lembar "Data", string inline, bilangan sebagai angka ---------------

var xlsxNumRe = regexp.MustCompile(`^-?(0|[1-9]\d{0,14})(\.\d+)?$`)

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

func writeXLSX(ctx context.Context, buf *bytes.Buffer, src Source) (int, error) {
	zw := zip.NewWriter(buf)
	put := func(name, body string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(body))
		return err
	}
	const xmlHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	files := [][2]string{
		{"[Content_Types].xml", xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", xmlHead + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Data" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
	}
	for _, f := range files {
		if err := put(f[0], f[1]); err != nil {
			return 0, err
		}
	}
	sw, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return 0, err
	}
	var sheet strings.Builder
	flush := func() error {
		_, err := sw.Write([]byte(sheet.String()))
		sheet.Reset()
		return err
	}
	sheet.WriteString(xmlHead + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	cols := src.Columns()
	writeRow := func(r int, cells []string, header bool) {
		fmt.Fprintf(&sheet, `<row r="%d">`, r)
		for i, c := range cells {
			ref := fmt.Sprintf("%s%d", colName(i), r)
			switch {
			case c == "":
			case !header && xlsxNumRe.MatchString(c):
				fmt.Fprintf(&sheet, `<c r="%s"><v>%s</v></c>`, ref, c)
			default:
				fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, xmlEscape(safeCell(c)))
			}
		}
		sheet.WriteString(`</row>`)
	}
	writeRow(1, cols, true)
	n := 0
	err = src.Each(ctx, func(row []string) error {
		n++
		writeRow(n+1, padRow(row, len(cols)), false)
		if sheet.Len() > 1<<16 {
			return flush()
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	if err := flush(); err != nil {
		return 0, err
	}
	return n, zw.Close()
}
