package laporan

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// FileSink menyimpan berkas hasil ekspor dan mengembalikan URL bertanda tangan (berumur ≤ 5 menit). Diimplementasikan
// perakit di internal/app (penyimpanan berkas + penanda tangan milik admintools); uji memakai fake.
type FileSink interface {
	Put(ctx context.Context, farmID, userID, filename, contentType string, data []byte) (url string, expires time.Time, err error)
}

// Service menjalankan laporan.
type Service struct {
	d        *db.DB
	now      func() time.Time
	defs     []*Def
	by       map[string]*Def
	sink     FileSink
	pdfLimit int
	pdf      PDFRenderer // nil = writePDF polos
}

// NewService membuat layanan dengan katalog bawaan (44 laporan). sink boleh nil (Export → 501).
func NewService(d *db.DB, sink FileSink) *Service {
	s := &Service{d: d, now: time.Now, sink: sink, defs: Catalog(), by: map[string]*Def{}}
	for _, df := range s.defs {
		s.by[df.ID] = df
	}
	return s
}

// SetClock mengganti jam (uji).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Catalog mengembalikan seluruh definisi laporan terurut kelompok lalu urutan katalog.
func Catalog() []*Def {
	var all []*Def
	all = append(all, livestockDefs()...)
	all = append(all, operationsDefs()...)
	all = append(all, warehouseDefs()...)
	all = append(all, salesFinanceDefs()...)
	all = append(all, partnerControlDefs()...)
	return all
}

// visible: laporan tampil bagi p bila p punya report.view + izin laporan; laporan serba-rupiah butuh izin uangnya.
func (s *Service) visible(p *auth.Principal, d *Def) bool {
	if !p.Can(PermView) {
		return false
	}
	for _, perm := range d.Perms {
		if !p.Can(perm) {
			return false
		}
	}
	if d.MoneyOnly && !p.Can(d.moneyPerm()) {
		return false
	}
	return true
}

func (s *Service) find(p *auth.Principal, id string) (*Def, error) {
	d := s.by[id]
	if d == nil || !s.visible(p, d) {
		return nil, apperr.NotFound()
	}
	return d, nil
}

// --- katalog -----------------------------------------------------------------

// CatalogItem adalah ReportCatalogItem (§4.10).
type CatalogItem struct {
	ID          string
	Title       string
	Description string
	Group       string
	CanExport   bool
}

// GroupCount adalah ringkasan per kelompok.
type GroupCount struct {
	Group string
	Count int
}

// List — report.List: katalog yang diizinkan, urut kelompok lalu urutan katalog.
func (s *Service) List(p *auth.Principal) ([]CatalogItem, []GroupCount) {
	var items []CatalogItem
	counts := map[string]int{}
	for _, g := range Groups {
		for _, d := range s.defs {
			if d.Group != g || !s.visible(p, d) {
				continue
			}
			items = append(items, CatalogItem{ID: d.ID, Title: d.Title, Description: d.Description, Group: d.Group, CanExport: !d.NoExport})
			counts[g]++
		}
	}
	var gc []GroupCount
	for _, g := range Groups {
		if counts[g] > 0 {
			gc = append(gc, GroupCount{Group: g, Count: counts[g]})
		}
	}
	return items, gc
}

// --- hasil -------------------------------------------------------------------

// ColumnOut adalah kolom pada ReportResult.
type ColumnOut struct {
	Key     string
	Label   string
	Type    string
	Width   int
	Options []Option // hanya status
}

// RowOut adalah satu baris.
type RowOut struct {
	Cells []any
	Tones map[string]string
}

// FilterOut adalah definisi saringan pada ReportResult.
type FilterOut struct {
	Key       string
	Label     string
	Type      string
	Lookup    *string
	Options   []FilterOption
	Default   *string
	DependsOn *string
	Help      *string
}

// ActiveFilter adalah saringan aktif (beda dari bawaan).
type ActiveFilter struct {
	Key        string
	Label      string
	Value      string
	ValueLabel string
}

// FormatInfo adalah satu format ekspor yang tersedia.
type FormatInfo struct {
	Format  string
	MaxRows *int
}

// Result adalah ReportResult (§4.10).
type Result struct {
	ID, Title, Group string
	PeriodFrom       *string
	PeriodTo         *string
	KPIs             []KPI
	Columns          []ColumnOut
	Rows             []RowOut
	Totals           []any // nil → null
	RowCount         int
	TotalRowCount    int
	IsTruncated      bool
	Filters          []FilterOut
	ActiveFilters    []ActiveFilter
	Export           []FormatInfo // nil → export: null
}

// dataset adalah hasil eksekusi penuh (semua baris), sudah bebas kolom 💰 terlarang.
type dataset struct {
	def     *Def
	cols    []Column
	rows    [][]any
	tones   []map[string]string
	totals  []any
	kpis    []KPI
	rng     Range
	filters map[string]string
}

// Run — report.Run: ≤ 500 baris pertama; total & KPI mencakup seluruh data.
func (s *Service) Run(ctx context.Context, p *auth.Principal, id string, rp RunParams) (*Result, error) {
	d, err := s.find(p, id)
	if err != nil {
		return nil, err
	}
	rng, ferr := s.resolveRange(rp.Period, rp.From, rp.To, true)
	if ferr != nil {
		return nil, ferr
	}
	fv, ferr := parseFilters(d, rp.Filters)
	if ferr != nil {
		return nil, ferr
	}
	ds, err := s.exec(ctx, p, d, rng, fv)
	if err != nil {
		return nil, err
	}
	res := &Result{ID: d.ID, Title: d.Title, Group: d.Group, KPIs: ds.kpis, Totals: ds.totals, TotalRowCount: len(ds.rows)}
	if rng.Valid {
		f, t := httpx.FormatDate(rng.From), httpx.FormatDate(rng.To)
		res.PeriodFrom, res.PeriodTo = &f, &t
	}
	for _, c := range ds.cols {
		res.Columns = append(res.Columns, ColumnOut{Key: c.Key, Label: c.Label, Type: c.Type, Width: c.Width, Options: c.Options})
	}
	n := len(ds.rows)
	if n > MaxDisplayRows {
		n = MaxDisplayRows
		res.IsTruncated = true
	}
	res.RowCount = n
	res.Rows = make([]RowOut, 0, n)
	for i := 0; i < n; i++ {
		res.Rows = append(res.Rows, RowOut{Cells: ds.rows[i], Tones: ds.tones[i]})
	}
	res.Filters, res.ActiveFilters = s.describeFilters(ctx, p, d, fv)
	if !d.NoExport {
		res.Export = []FormatInfo{{Format: "pdf", MaxRows: ptr(s.maxPDF(d))}, {Format: "xlsx"}, {Format: "csv"}}
	}
	return res, nil
}

func ptr[T any](v T) *T { return &v }

func (s *Service) describeFilters(ctx context.Context, p *auth.Principal, d *Def, fv map[string]string) ([]FilterOut, []ActiveFilter) {
	outs := make([]FilterOut, 0, len(d.Filters))
	active := []ActiveFilter{}
	for _, f := range d.Filters {
		fo := FilterOut{Key: f.Key, Label: f.Label, Type: f.Type, Options: f.Options}
		if fo.Options == nil {
			fo.Options = []FilterOption{}
		}
		if f.Lookup != "" {
			fo.Lookup = ptr(f.Lookup)
		}
		if f.Default != "" {
			fo.Default = ptr(f.Default)
		}
		if f.DependsOn != "" {
			fo.DependsOn = ptr(f.DependsOn)
		}
		if f.Help != "" {
			fo.Help = ptr(f.Help)
		}
		outs = append(outs, fo)
		if v, ok := fv[f.Key]; ok && v != f.Default {
			active = append(active, ActiveFilter{Key: f.Key, Label: f.Label, Value: v, ValueLabel: s.valueLabel(ctx, p, f, v)})
		}
	}
	return outs, active
}

var lookupTables = map[string][2]string{
	"customers": {"customers", "name"}, "pens": {"pens", "name"}, "blocks": {"blocks", "name"}, "suppliers": {"suppliers", "name"},
	"products": {"product_types", "name"}, "expense-categories": {"expense_categories", "name"}, "partners": {"partners", "name"},
	"employees": {"employees", "name"}, "stock-items": {"stock_items", "name"}, "treatment-types": {"treatment_types", "name"},
	"storage-locations": {"storage_locations", "code"},
}

func (s *Service) valueLabel(ctx context.Context, p *auth.Principal, f FilterDef, v string) string {
	switch f.Type {
	case "select":
		for _, o := range f.Options {
			if o.Value == v {
				return o.Label
			}
		}
	case "boolean":
		if v == "true" {
			return "Ya"
		}
		return "Tidak"
	case "lookup":
		if t, ok := lookupTables[f.Lookup]; ok {
			var name string
			// Nama tabel/kolom dari peta tetap di atas (bukan masukan pengguna).
			if err := s.d.Q(ctx).QueryRow(ctx, fmt.Sprintf(`SELECT %s FROM %s WHERE id = $1::uuid AND farm_id = $2::uuid`, t[1], t[0]), v, p.FarmID).Scan(&name); err == nil {
				return name
			}
		}
	}
	return v
}

// --- periode & saringan ------------------------------------------------------

// resolveRange menghitung rentang periode. strictGET=true → galat 400 bad_request; false → nil, ditangani pemanggil.
func (s *Service) resolveRange(period, from, to string, strictGET bool) (Range, error) {
	if period == "" {
		period = "this_month"
	}
	today := dateOf(s.now())
	switch period {
	case "today":
		return Range{From: today, To: today, Valid: true}, nil
	case "this_week":
		wd := (int(today.Weekday()) + 6) % 7
		return Range{From: today.AddDate(0, 0, -wd), To: today, Valid: true}, nil
	case "this_month":
		return Range{From: time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, httpx.Jakarta), To: today, Valid: true}, nil
	case "this_year":
		return Range{From: time.Date(today.Year(), 1, 1, 0, 0, 0, 0, httpx.Jakarta), To: today, Valid: true}, nil
	case "all":
		return Range{}, nil
	case "custom":
		f, e1 := httpx.ParseDate(from)
		t, e2 := httpx.ParseDate(to)
		if e1 != nil || e2 != nil || t.Before(f) {
			return Range{}, apperr.BadRequest("Parameter from dan to wajib berformat YYYY-MM-DD dan from tidak boleh setelah to.")
		}
		return Range{From: f, To: t, Valid: true}, nil
	}
	return Range{}, apperr.BadRequest("Parameter period tidak dikenal.")
}

func dateOf(t time.Time) time.Time {
	y, m, d := t.In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// parseFilters memvalidasi nilai saringan (kunci milik laporan, bentuk benar). Nilai kosong = tidak dikirim.
func parseFilters(d *Def, raw map[string]string) (map[string]string, error) {
	out := map[string]string{}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := strings.TrimSpace(raw[k])
		var f *FilterDef
		for i := range d.Filters {
			if d.Filters[i].Key == k {
				f = &d.Filters[i]
			}
		}
		if f == nil {
			return nil, apperr.BadRequest(fmt.Sprintf("Parameter %q bukan milik laporan ini.", k))
		}
		if v == "" {
			continue
		}
		if msg := validFilterValue(f, v); msg != "" {
			return nil, apperr.BadRequest(msg)
		}
		out[k] = v
	}
	return out, nil
}

func validFilterValue(f *FilterDef, v string) string {
	switch f.Type {
	case "select":
		for _, o := range f.Options {
			if o.Value == v {
				return ""
			}
		}
		return fmt.Sprintf("Nilai saringan %q tidak valid.", f.Key)
	case "boolean":
		if v == "true" || v == "false" {
			return ""
		}
		return fmt.Sprintf("Nilai saringan %q harus true atau false.", f.Key)
	default:
		if uuidRe.MatchString(v) {
			return ""
		}
		return fmt.Sprintf("Nilai saringan %q harus berupa UUID.", f.Key)
	}
}

// --- eksekusi ----------------------------------------------------------------

func (s *Service) exec(ctx context.Context, p *auth.Principal, d *Def, rng Range, fv map[string]string) (*dataset, error) {
	canMoney := p.Can(d.moneyPerm())
	idx := make(map[string]int, len(d.Columns))
	for i, c := range d.Columns {
		idx[c.Key] = i
	}
	args := []any{p.FarmID, nil, nil, dateOf(s.now())}
	if rng.Valid {
		args[1], args[2] = rng.From, rng.To
	}
	for _, f := range d.Filters {
		if v, ok := fv[f.Key]; ok {
			args = append(args, v)
		} else {
			args = append(args, nil)
		}
	}
	var full [][]any
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		rows, err := s.d.Q(ctx).Query(ctx, wrapSQL(d), args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			if len(vals) != len(d.Columns) {
				return fmt.Errorf("laporan %s: %d kolom SQL, %d kolom definisi", d.ID, len(vals), len(d.Columns))
			}
			for i := range vals {
				vals[i] = coerce(vals[i], d.Columns[i].Type)
			}
			full = append(full, vals)
			if len(full) > MaxQueryRows {
				return apperr.Unprocessable(apperr.CodeOutOfRange, "Data terlalu banyak (maks. 200.000 baris). Persempit periode atau saringan.")
			}
		}
		return rows.Err()
	})
	if err != nil {
		if _, ok := err.(*apperr.Error); ok {
			return nil, err
		}
		return nil, apperr.Internal(err)
	}

	ds := &dataset{def: d, rng: rng, filters: fv}
	var keep []int
	for i, c := range d.Columns {
		if c.Money && !canMoney {
			continue
		}
		keep = append(keep, i)
		ds.cols = append(ds.cols, c)
	}
	visibleKey := map[string]bool{}
	for _, c := range ds.cols {
		visibleKey[c.Key] = true
	}
	rowsH := make([]Row, len(full))
	for i, v := range full {
		rowsH[i] = Row{V: v, idx: idx, today: httpx.FormatDate(args[3].(time.Time))}
	}
	// KPI (dari seluruh baris; KPI uang dibuang bagi yang tak berizin).
	for _, k := range d.KPIs {
		if k.Money && !canMoney {
			continue
		}
		val, sub, tone := k.Calc(rowsH)
		ds.kpis = append(ds.kpis, KPI{Key: k.Key, Label: k.Label, Type: k.Type, Value: val, Sub: sub, Tone: tone})
	}
	// Total.
	if len(d.Totals) > 0 && len(full) > 0 {
		sums := map[string]any{}
		for _, key := range d.Totals {
			i := idx[key]
			sums[key] = sumColumn(full, i, d.Columns[i].Type)
		}
		tot := make([]any, len(keep))
		any_ := false
		for j, i := range keep {
			if v, ok := sums[d.Columns[i].Key]; ok {
				tot[j] = v
				any_ = true
			}
		}
		if any_ { // semua kolom yang dijumlahkan tersembunyi (💰) → totals null
			ds.totals = tot
		}
	}
	// Baris + nada.
	ds.rows = make([][]any, len(full))
	ds.tones = make([]map[string]string, len(full))
	for r, v := range full {
		cells := make([]any, len(keep))
		for j, i := range keep {
			cells[j] = v[i]
		}
		ds.rows[r] = cells
		if d.Tone != nil {
			if t := d.Tone(rowsH[r]); len(t) > 0 {
				m := map[string]string{}
				for k, tone := range t {
					if visibleKey[k] {
						m[k] = tone
					}
				}
				if len(m) > 0 {
					ds.tones[r] = m
				}
			}
		}
	}
	return ds, nil
}

func sumColumn(rows [][]any, i int, typ string) any {
	if typ == TNumber || typ == TPercent {
		var f float64
		for _, r := range rows {
			if v, ok := r[i].(float64); ok {
				f += v
			}
		}
		return round(f, 3)
	}
	var n int64
	for _, r := range rows {
		if v, ok := r[i].(int64); ok {
			n += v
		}
	}
	return n
}

func round(f float64, dec int) float64 {
	m := math.Pow(10, float64(dec))
	return math.Round(f*m) / m
}

// coerce menyeragamkan nilai pgx menurut tipe kolom laporan.
func coerce(v any, typ string) any {
	if v == nil {
		return nil
	}
	switch typ {
	case TInteger, TMoney, TWeight:
		f, ok := toFloat(v)
		if !ok {
			return nil
		}
		return int64(math.Round(f))
	case TNumber:
		f, ok := toFloat(v)
		if !ok {
			return nil
		}
		return round(f, 3)
	case TPercent:
		f, ok := toFloat(v)
		if !ok {
			return nil
		}
		return round(f, 1)
	case TBoolean:
		b, _ := v.(bool)
		return b
	case TDate:
		switch t := v.(type) {
		case time.Time:
			return t.Format("2006-01-02")
		case pgtype.Date:
			return t.Time.Format("2006-01-02")
		case string:
			if len(t) >= 10 {
				return t[:10]
			}
			return t
		}
	case TDateTime:
		if t, ok := v.(time.Time); ok {
			return t.In(httpx.Jakarta).Format(time.RFC3339)
		}
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case int16:
		return float64(n), true
	case int:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case pgtype.Numeric:
		f, err := n.Float64Value()
		if err != nil || !f.Valid {
			return 0, false
		}
		return f.Float64, true
	case string:
		f, err := strconv.ParseFloat(n, 64)
		return f, err == nil
	}
	return 0, false
}

// wrapSQL membungkus SQL laporan agar SEMUA parameter ($1…$n) selalu dirujuk (PostgreSQL menolak parameter yang
// tidak dirujuk / tak berjenis). Tautologi di klausa luar tidak mengubah hasil maupun urutan baris.
func wrapSQL(d *Def) string {
	var b strings.Builder
	b.WriteString("SELECT * FROM (")
	b.WriteString(d.SQL)
	b.WriteString("\n) AS rpt WHERE $1::uuid IS NOT NULL AND ($2::date IS NULL OR $2::date IS NOT NULL) AND ($3::date IS NULL OR $3::date IS NOT NULL) AND $4::date IS NOT NULL")
	for i := range d.Filters {
		fmt.Fprintf(&b, " AND ($%d::text IS NULL OR $%d::text IS NOT NULL)", 5+i, 5+i)
	}
	return b.String()
}

// SetMaxPDF menimpa batas baris PDF semua laporan (0 = pakai batas per laporan). Untuk uji.
func (s *Service) SetMaxPDF(n int) { s.pdfLimit = n }

func (s *Service) maxPDF(d *Def) int {
	if s.pdfLimit > 0 {
		return s.pdfLimit
	}
	return d.maxPDF()
}
