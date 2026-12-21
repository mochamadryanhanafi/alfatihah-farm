package laporan

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// ExportRequest adalah body POST /v1/reports/{id}/exports (dan export-jobs).
type ExportRequest struct {
	Format  string         `json:"format"`
	Period  string         `json:"period,omitempty"`
	From    string         `json:"from,omitempty"`
	To      string         `json:"to,omitempty"`
	Filters map[string]any `json:"filters,omitempty"`
}

// File adalah berkas hasil.
type File struct {
	Filename    string
	ContentType string
	Data        []byte
	RowCount    int
}

// ExportResult adalah respons 201 report.Export.
type ExportResult struct {
	URL         string
	Filename    string
	ContentType string
	Size        int
	RowCount    int
	ExpiresAt   time.Time
}

// Format ekspor.
const (
	FormatPDF  = "pdf"
	FormatXLSX = "xlsx"
	FormatCSV  = "csv"

	ContentTypePDF  = "application/pdf"
	ContentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	ContentTypeCSV  = "text/csv; charset=utf-8"
)

// validateExport memeriksa body persis seperti tabel validasi §5.10 (semua galat sekaligus).
func (s *Service) validateExport(d *Def, req ExportRequest) (Range, map[string]string, error) {
	var v apperr.Validation
	switch req.Format {
	case FormatPDF, FormatXLSX, FormatCSV:
	default:
		v.Add("format", apperr.FieldNotAllowed, "Format tidak didukung untuk laporan ini.")
	}
	var rng Range
	switch req.Period {
	case "today", "this_week", "this_month", "this_year", "all":
		rng, _ = s.resolveRange(req.Period, "", "", false)
	case "custom":
		f, e1 := httpx.ParseDate(req.From)
		t, e2 := httpx.ParseDate(req.To)
		switch {
		case req.From == "" || req.To == "":
			v.Add("from", apperr.FieldRequired, "Tanggal Mulai dan Tanggal Akhir wajib diisi.")
		case e1 != nil || e2 != nil:
			v.Add("from", apperr.FieldInvalid, "Tanggal Mulai dan Tanggal Akhir harus berformat YYYY-MM-DD.")
		case t.Before(f):
			v.Add("to", apperr.FieldInvalid, "Tanggal Akhir tidak boleh sebelum Tanggal Mulai.")
		default:
			rng = Range{From: f, To: t, Valid: true}
		}
	default:
		v.Add("period", apperr.FieldInvalid, "Periode tidak valid.")
	}
	fv := map[string]string{}
	for k, raw := range req.Filters {
		var f *FilterDef
		for i := range d.Filters {
			if d.Filters[i].Key == k {
				f = &d.Filters[i]
			}
		}
		if f == nil {
			v.Add("filters", apperr.FieldInvalid, "Saringan tidak dikenal.")
			continue
		}
		var str string
		switch x := raw.(type) {
		case nil:
			continue
		case string:
			str = strings.TrimSpace(x)
		case bool:
			str = strconv.FormatBool(x)
		case float64:
			str = strconv.FormatFloat(x, 'f', -1, 64)
		default:
			v.Add("filters."+k, apperr.FieldInvalid, "Nilai saringan tidak valid.")
			continue
		}
		if str == "" {
			continue
		}
		if msg := validFilterValue(f, str); msg != "" {
			v.Add("filters."+k, apperr.FieldInvalid, "Nilai saringan tidak valid.")
			continue
		}
		fv[k] = str
	}
	if v.Failed() {
		return Range{}, nil, v.Err()
	}
	return rng, fv, nil
}

func (s *Service) pdfLimitErr(d *Def, rows int) error {
	if rows > s.maxPDF(d) {
		return apperr.Unprocessable(apperr.CodeOutOfRange,
			fmt.Sprintf("PDF maksimal %s baris. Persempit periode atau bagikan sebagai Excel atau CSV.", thousands(int64(s.maxPDF(d)))))
	}
	return nil
}

// Prepare memvalidasi permintaan ekspor tanpa menghasilkan berkas (dipakai export-jobs di admintools): izin & 404,
// body, dan batas baris PDF. Hanya baca.
func (s *Service) Prepare(ctx context.Context, p *auth.Principal, id string, req ExportRequest) error {
	d, err := s.findExportable(p, id)
	if err != nil {
		return err
	}
	rng, fv, err := s.validateExport(d, req)
	if err != nil {
		return err
	}
	if req.Format == FormatPDF {
		ds, err := s.exec(ctx, p, d, rng, fv)
		if err != nil {
			return err
		}
		return s.pdfLimitErr(d, len(ds.rows))
	}
	return nil
}

func (s *Service) findExportable(p *auth.Principal, id string) (*Def, error) {
	d, err := s.find(p, id)
	if err != nil {
		return nil, err
	}
	if d.NoExport {
		return nil, apperr.NotFound()
	}
	return d, nil
}

// Render menghasilkan berkas (dipanggil pekerja latar maupun Export). Kolom 💰 terlarang tidak ada di berkas.
func (s *Service) Render(ctx context.Context, p *auth.Principal, id string, req ExportRequest) (*File, error) {
	d, err := s.findExportable(p, id)
	if err != nil {
		return nil, err
	}
	rng, fv, err := s.validateExport(d, req)
	if err != nil {
		return nil, err
	}
	ds, err := s.exec(ctx, p, d, rng, fv)
	if err != nil {
		return nil, err
	}
	if req.Format == FormatPDF {
		if err := s.pdfLimitErr(d, len(ds.rows)); err != nil {
			return nil, err
		}
	}
	f := &File{Filename: exportFilename(d, rng, req.Format), RowCount: len(ds.rows)}
	var buf bytes.Buffer
	switch req.Format {
	case FormatCSV:
		f.ContentType = ContentTypeCSV
		err = writeCSV(&buf, ds)
	case FormatXLSX:
		f.ContentType = ContentTypeXLSX
		err = writeXLSX(&buf, ds)
	default:
		f.ContentType = ContentTypePDF
		if s.pdf != nil {
			var b []byte
			if b, err = s.pdf(ctx, p.FarmID, s.pdfReport(ctx, p, ds)); err == nil {
				buf.Write(b)
			}
		} else {
			err = writePDF(&buf, ds, s.now())
		}
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	f.Data = buf.Bytes()
	return f, nil
}

// Export — report.Export (sinkron): membuat berkas, menyimpannya, mengaudit, dan mengembalikan URL bertanda tangan.
func (s *Service) Export(ctx context.Context, p *auth.Principal, id string, req ExportRequest) (*ExportResult, error) {
	if s.sink == nil {
		return nil, apperr.NotImplemented()
	}
	f, err := s.Render(ctx, p, id, req)
	if err != nil {
		return nil, err
	}
	url, exp, err := s.sink.Put(ctx, p.FarmID, p.UserID, f.Filename, f.ContentType, f.Data)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	changes := map[string]any{"report_id": id, "format": req.Format, "period": req.Period, "row_count": f.RowCount}
	if len(req.Filters) > 0 {
		changes["filters"] = req.Filters
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "export.export", EntityType: "report", Changes: changes}); err != nil {
		return nil, apperr.Internal(err)
	}
	return &ExportResult{URL: url, Filename: f.Filename, ContentType: f.ContentType, Size: len(f.Data), RowCount: f.RowCount, ExpiresAt: exp}, nil
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func exportFilename(d *Def, rng Range, format string) string {
	base := strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(d.Title), "-"), "-")
	span := "semua"
	if rng.Valid {
		span = httpx.FormatDate(rng.From) + "_" + httpx.FormatDate(rng.To)
	}
	return base + "-" + span + "." + format
}

// --- format tampilan ----------------------------------------------------------

var monthsID = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}

func thousands(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func decID(f float64, dec int) string {
	s := strconv.FormatFloat(f, 'f', dec, 64)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	ip, fp, _ := strings.Cut(s, ".")
	n, _ := strconv.ParseInt(ip, 10, 64)
	out := thousands(n)
	if fp != "" {
		out += "," + fp
	}
	if neg {
		out = "-" + out
	}
	return out
}

func dateID(iso string) string {
	t, err := time.Parse("2006-01-02", iso[:min(10, len(iso))])
	if err != nil {
		return iso
	}
	return fmt.Sprintf("%d %s %d", t.Day(), monthsID[t.Month()-1], t.Year())
}

func dateTimeID(iso string) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return iso
	}
	t = t.In(httpx.Jakarta)
	return fmt.Sprintf("%d %s %d %02d.%02d", t.Day(), monthsID[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

func optionLabel(c Column, v any) string {
	s, _ := v.(string)
	for _, o := range c.Options {
		if o.Value == s {
			return o.Label
		}
	}
	return s
}

// plainCell: teks untuk CSV (mesin-ramah: bilangan titik desimal, bobot kg, tanggal ISO).
func plainCell(c Column, v any) string {
	if v == nil {
		return ""
	}
	switch c.Type {
	case TInteger, TMoney:
		if n, ok := v.(int64); ok {
			return strconv.FormatInt(n, 10)
		}
	case TWeight:
		if n, ok := v.(int64); ok {
			return strconv.FormatFloat(float64(n)/1000, 'f', 1, 64)
		}
	case TNumber:
		if f, ok := v.(float64); ok {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
	case TPercent:
		if f, ok := v.(float64); ok {
			return strconv.FormatFloat(f, 'f', 1, 64)
		}
	case TBoolean:
		if b, ok := v.(bool); ok {
			if b {
				return "Ya"
			}
			return "Tidak"
		}
	case TStatus:
		return optionLabel(c, v)
	case TDateTime:
		if s, ok := v.(string); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				return t.In(httpx.Jakarta).Format("2006-01-02 15:04")
			}
		}
	}
	return fmt.Sprint(v)
}

// displayCell: teks untuk PDF (gaya Indonesia).
func displayCell(c Column, v any) string {
	if v == nil {
		return ""
	}
	switch c.Type {
	case TInteger, TMoney:
		if n, ok := v.(int64); ok {
			return thousands(n)
		}
	case TWeight:
		if n, ok := v.(int64); ok {
			return decID(float64(n)/1000, 1)
		}
	case TNumber:
		if f, ok := v.(float64); ok {
			return decID(f, 2)
		}
	case TPercent:
		if f, ok := v.(float64); ok {
			return decID(f, 1) + "%"
		}
	case TDate:
		if s, ok := v.(string); ok {
			return dateID(s)
		}
	case TDateTime:
		if s, ok := v.(string); ok {
			return dateTimeID(s)
		}
	case TBoolean, TStatus:
		return plainCell(c, v)
	}
	return fmt.Sprint(v)
}
