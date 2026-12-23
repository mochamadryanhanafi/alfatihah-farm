package app

// Dimiliki oleh agen integrasi "adapters-exporters": menyambungkan titik sambung modul admintools
// (internal/modules/admintools/ports.go, export.go, wire_admintools.go) ke tabel domain lain:
//
//   - AdminToolsExporters : satu Exporter untuk SETIAP nilai enum export_resource (07-web-admin §4/§6.9, 13 nilai;
//     resource master_data melayani dataset_key lewat req.Dataset). SQL baca-saja langsung ke tabel domain.
//   - AdminToolsWarnings  : WarningSource Tutup Periode (draft_sales_orders, draft_weigh_notes, draft_payrolls,
//     unapproved_mortalities).
//   - AdminToolsRevenue   : RevenueCorrection (Adjustment revenue_correction → keuangan.PostCorrection).
//
// AdminToolsReports (ReportExporter) sengaja TIDAK disentuh: dimiliki agen "laporan".
//
// Aturan umum exporter: saringan = persis query daftar endpoint sumbernya (nama & semantik & bawaan periode), lingkup
// farm_id pada setiap query, kolom 💰 hanya bila principal punya izin uang yang sama dengan endpoint daftar domainnya
// (ABK tidak pernah), bobot kg 1 desimal, tanggal YYYY-MM-DD, uang bilangan bulat rupiah. Kolom 💰 yang tak boleh dilihat
// TIDAK ada di Columns.

import (
	"context"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/modules/admintools"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// aexNow adalah jam adaptor ekspor (diganti uji).
var aexNow = time.Now

var (
	aexOverrideMu sync.Mutex
	aexOverrides  []admintools.Exporter
)

// aexOverride memasang exporter pengganti (uji): dipakai adaptExporters pada perakitan aplikasi berikutnya menggantikan
// exporter bawaan untuk resource yang sama. Mengembalikan fungsi pembersih.
func aexOverride(e admintools.Exporter) (restore func()) {
	aexOverrideMu.Lock()
	defer aexOverrideMu.Unlock()
	aexOverrides = append(aexOverrides, e)
	return func() {
		aexOverrideMu.Lock()
		defer aexOverrideMu.Unlock()
		for i, x := range aexOverrides {
			if x == e {
				aexOverrides = append(aexOverrides[:i:i], aexOverrides[i+1:]...)
				return
			}
		}
	}
}

// adaptExporters dipanggil registerAll SEBELUM registerAdminTools. Dipanggil sekali per aplikasi; dalam uji ada banyak
// aplikasi per proses, jadi registri dibangun ULANG (terikat ke basis data aplikasi ini), bukan ditambah.
func adaptExporters(w wireDeps) {
	reg := admintools.NewRegistry()
	override := map[string]admintools.Exporter{}
	aexOverrideMu.Lock()
	for _, e := range aexOverrides {
		override[e.Resource()] = e
	}
	aexOverrideMu.Unlock()
	for _, e := range aexExporters(w.DB) {
		if o, ok := override[e.Resource()]; ok {
			reg.Register(o)
			continue
		}
		reg.Register(e)
	}
	AdminToolsExporters = reg

	// Peringatan Tutup Periode: pasang bila belum ada sumber lain (uji memasang fake; produksi kosong).
	var others []admintools.WarningSource
	for _, s := range AdminToolsWarnings {
		if _, mine := s.(*aexWarnings); !mine {
			others = append(others, s)
		}
	}
	if len(others) == 0 {
		others = []admintools.WarningSource{&aexWarnings{d: w.DB}}
	}
	AdminToolsWarnings = others

	// Koreksi pendapatan: jangan menimpa pengganti eksternal (uji).
	if cur := AdminToolsRevenue; cur == nil {
		AdminToolsRevenue = &aexRevenue{d: w.DB}
	} else if _, mine := cur.(*aexRevenue); mine {
		AdminToolsRevenue = &aexRevenue{d: w.DB}
	}
}

// ---------------------------------------------------------------------------------------------------------
// Exporter generik
// ---------------------------------------------------------------------------------------------------------

type aexOpenFunc func(ctx context.Context, d *db.DB, p *auth.Principal, req admintools.ExportRequest, f *aexF) (admintools.Source, error)

type aexExporter struct {
	d     *db.DB
	res   string
	perm  string
	names []string
	open  aexOpenFunc
}

func (e *aexExporter) Resource() string       { return e.res }
func (e *aexExporter) ViewPermission() string { return e.perm }
func (e *aexExporter) FilterNames() []string  { return e.names }

func (e *aexExporter) Open(ctx context.Context, p *auth.Principal, req admintools.ExportRequest) (admintools.Source, error) {
	f := newAexF(req.Filters)
	src, err := e.open(ctx, e.d, p, req, f)
	if f.v.Failed() {
		return nil, f.v.Err()
	}
	if err != nil {
		return nil, err
	}
	return src, nil
}

func aexExporters(d *db.DB) []admintools.Exporter {
	x := func(res, perm string, names []string, open aexOpenFunc) admintools.Exporter {
		return &aexExporter{d: d, res: res, perm: perm, names: names, open: open}
	}
	return []admintools.Exporter{
		x("livestock", "livestock.view", []string{"status", "q", "pen_id", "block_id", "sex", "breed_id", "supplier_id", "condition", "is_quarantined", "sort"}, aexLivestock),
		x("livestock_intakes", "livestock.view", []string{"period", "from", "to", "q", "supplier_id", "pen_id", "origin", "sort"}, aexIntakes),
		x("weighings", "weighing.view", []string{"date", "q", "pen_id", "block_id", "officer_id", "is_unusual", "include_superseded", "sort"}, aexWeighings),
		x("livestock_exits", "exit.view", []string{"period", "from", "to", "q", "category", "pen_id", "sort"}, aexExits),
		x("stock_items", "feed.view", []string{"q", "period", "from", "to", "category_id", "below_minimum", "status", "sort"}, aexStockItems),
		x("stock_purchases", "master.view", []string{"period", "from", "to", "status", "item_id", "supplier_id", "pen_id", "sort"}, aexPurchases),
		x("master_data", "master.view", []string{"q", "is_active", "sort", "pen_id", "category_id", "kind", "type", "warehouse_id", "group"}, aexMasterData),
		x("invoices", "invoice.view", []string{"period", "from", "to", "status", "q", "customer_id", "has_outstanding", "sort"}, aexInvoices),
		x("payments", "payment.view", []string{"period", "from", "to", "method", "status", "customer_id", "q", "sort"}, aexPayments),
		x("expenses", "finance.view", []string{"period", "from", "to", "status", "group", "category_id", "pen_id", "supplier_id", "partner_id", "q", "sort"}, aexExpenses),
		x("revenues", "finance.view", []string{"period", "from", "to", "status", "q", "sort"}, aexRevenues),
		x("profitability", "finance.view", []string{"period", "from", "to", "view"}, aexProfitability),
		x("audit_logs", "audit.view", []string{"q", "from", "to", "actor_id", "module", "action", "record_type", "record_id"}, aexAudit),
	}
}

// ---------------------------------------------------------------------------------------------------------
// Saringan (nama & nilai = query endpoint daftar)
// ---------------------------------------------------------------------------------------------------------

type aexF struct {
	vals url.Values
	v    apperr.Validation
}

func newAexF(m map[string]any) *aexF {
	f := &aexF{vals: url.Values{}}
	for k, raw := range m {
		switch x := raw.(type) {
		case nil:
		case string:
			f.vals.Set(k, strings.TrimSpace(x))
		case bool:
			f.vals.Set(k, strconv.FormatBool(x))
		case float64:
			f.vals.Set(k, strconv.FormatFloat(x, 'f', -1, 64))
		case int:
			f.vals.Set(k, strconv.Itoa(x))
		case []any:
			parts := make([]string, 0, len(x))
			for _, e := range x {
				parts = append(parts, strings.TrimSpace(fmt.Sprint(e)))
			}
			f.vals.Set(k, strings.Join(parts, ","))
		default:
			f.v.Add("filters."+k, apperr.FieldInvalid, fmt.Sprintf("Nilai saringan %q tidak valid.", k))
		}
	}
	return f
}

func (f *aexF) bad(name string) {
	f.v.Add("filters."+name, apperr.FieldInvalid, fmt.Sprintf("Nilai saringan %q tidak valid.", name))
}

func (f *aexF) str(name string) string { return f.vals.Get(name) }

func (f *aexF) uuid(name string) string {
	s := f.vals.Get(name)
	if s != "" && !id.Valid(s) {
		f.bad(name)
		return ""
	}
	return s
}

// enums membaca nilai dipisah koma yang semuanya harus ada di allowed.
func (f *aexF) enums(name string, allowed ...string) []string {
	s := f.vals.Get(name)
	if s == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		ok := false
		for _, a := range allowed {
			if a == p {
				ok = true
			}
		}
		if !ok {
			f.bad(name)
			return nil
		}
		out = append(out, p)
	}
	return out
}

func (f *aexF) enum(name string, allowed ...string) string {
	e := f.enums(name, allowed...)
	if len(e) > 1 {
		f.bad(name)
		return ""
	}
	if len(e) == 1 {
		return e[0]
	}
	return ""
}

func (f *aexF) boolean(name string) *bool {
	s := f.vals.Get(name)
	if s == "" {
		return nil
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		f.bad(name)
		return nil
	}
	return &b
}

func (f *aexF) date(name string) time.Time {
	s := f.vals.Get(name)
	if s == "" {
		return time.Time{}
	}
	d, err := httpx.ParseDate(s)
	if err != nil {
		f.bad(name)
	}
	return d
}

// period meniru httpx.ParseList (period/from/to) dengan bawaan def bila period tidak dikirim.
func (f *aexF) period(def string) (from, to time.Time) {
	q := url.Values{}
	per := f.vals.Get("period")
	if per == "" {
		per = def
	}
	if per != "" {
		q.Set("period", per)
	}
	for _, k := range []string{"from", "to"} {
		if s := f.vals.Get(k); s != "" {
			q.Set(k, s)
		}
	}
	lq, err := httpx.ParseList(&http.Request{URL: &url.URL{RawQuery: q.Encode()}}, aexNow())
	if err != nil {
		f.v.Add("filters.period", apperr.FieldInvalid, apperr.From(err).Message)
		return time.Time{}, time.Time{}
	}
	return lq.From, lq.To
}

// ---------------------------------------------------------------------------------------------------------
// Pembangun SQL
// ---------------------------------------------------------------------------------------------------------

type aexCol struct{ head, expr string }

type aexQ struct {
	args  []any
	conds []string
}

// arg menambah argumen dan mengembalikan penanda "$n".
func (q *aexQ) arg(v any) string {
	q.args = append(q.args, v)
	return "$" + strconv.Itoa(len(q.args))
}

// add menambah kondisi; tiap "?" diganti penanda argumen berurutan.
func (q *aexQ) add(cond string, vals ...any) {
	for _, v := range vals {
		cond = strings.Replace(cond, "?", q.arg(v), 1)
	}
	q.conds = append(q.conds, cond)
}

func (q *aexQ) raw(cond string) { q.conds = append(q.conds, cond) }

func (q *aexQ) dates(col string, from, to time.Time) {
	if !from.IsZero() {
		q.add(col+" >= ?", from)
	}
	if !to.IsZero() {
		q.add(col+" <= ?", to)
	}
}

func aexLike(s string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

// aexSource adalah Source berbasis satu query SELECT teks.
type aexSource struct {
	d         *db.DB
	cols      []aexCol
	from      string
	countFrom string // kosong = from
	q         *aexQ
	order     string
}

func (s *aexSource) Columns() []string {
	out := make([]string, len(s.cols))
	for i, c := range s.cols {
		out[i] = c.head
	}
	return out
}

func (s *aexSource) where() string {
	if len(s.q.conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(s.q.conds, " AND ")
}

func (s *aexSource) Count(ctx context.Context) (int, error) {
	from := s.countFrom
	if from == "" {
		from = s.from
	}
	var n int
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM `+from+s.where(), s.q.args...).Scan(&n)
	return n, err
}

func (s *aexSource) Each(ctx context.Context, fn func(row []string) error) error {
	exprs := make([]string, len(s.cols))
	for i, c := range s.cols {
		exprs[i] = "(" + c.expr + ")::text"
	}
	sql := `SELECT ` + strings.Join(exprs, ", ") + ` FROM ` + s.from + s.where()
	if s.order != "" {
		sql += ` ORDER BY ` + s.order
	}
	rows, err := s.d.Q(ctx).Query(ctx, sql, s.q.args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	vals := make([]*string, len(s.cols))
	ptrs := make([]any, len(s.cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		row := make([]string, len(vals))
		for i, v := range vals {
			if v != nil {
				row[i] = *v
			}
		}
		if err := fn(row); err != nil {
			return err
		}
	}
	return rows.Err()
}

// --- ekspresi SQL bantu -----------------------------------------------------------------------------------

func aexKg(col string) string  { return `to_char(round(` + col + ` / 1000.0, 1), 'FM999999990.0')` }
func aexDay(col string) string { return `to_char(` + col + `, 'YYYY-MM-DD')` }
func aexYN(col string) string  { return `CASE WHEN ` + col + ` THEN 'Ya' ELSE 'Tidak' END` }
func aexTxt(col string) string { return `coalesce(` + col + `::text, '')` }
func aexQty(col string) string { return `trim_scale(` + col + `)` }

func aexLbl(col string, m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("CASE " + col)
	for _, k := range keys {
		b.WriteString(" WHEN '" + k + "' THEN '" + m[k] + "'")
	}
	b.WriteString(" ELSE " + col + "::text END")
	return b.String()
}

var (
	aexSexL       = map[string]string{"male": "Jantan", "female": "Betina"}
	aexLsStatusL  = map[string]string{"active": "Aktif", "dead": "Mati", "sold_alive": "Terjual Hidup", "slaughtered": "Dipotong", "exited": "Keluar"}
	aexCondL      = map[string]string{"healthy": "Sehat", "sick": "Sakit", "weak": "Lemah", "nursing": "Menyusui", "weaned": "Sapih", "adapting": "Adaptasi"}
	aexOriginL    = map[string]string{"purchase": "Beli", "born_on_farm": "Lahir di Farm", "partner_consignment": "Titipan Mitra"}
	aexExitCatL   = map[string]string{"sold": "Terjual", "slaughtered": "Dipotong", "dead": "Mati", "grant": "Hibah", "farm_transfer": "Pindah Farm", "other": "Lainnya"}
	aexDocStatusL = map[string]string{"posted": "Tercatat", "void": "Dibatalkan"}
	aexGroupL     = map[string]string{"purchase": "Pembelian", "feed": "Pakan", "medical": "Kesehatan", "slaughter": "Pemotongan", "transport": "Transportasi", "labor": "Tenaga Kerja", "operational": "Operasional", "other": "Lainnya"}
	aexKindL      = map[string]string{"feed": "Pakan", "medicine": "Obat", "vitamin": "Vitamin", "supplement": "Suplemen", "other": "Lainnya"}
	aexPayStateL  = map[string]string{"unpaid": "Belum Dibayar", "paid": "Sudah Dibayar"}
	aexInvStatusL = map[string]string{"unpaid": "Belum Dibayar", "partially_paid": "Dibayar Sebagian", "paid": "Lunas", "cancelled": "Dibatalkan", "overdue": "Jatuh Tempo"}
	aexMethodL    = map[string]string{"cash": "Tunai", "transfer": "Transfer", "qris": "QRIS", "giro": "Giro", "other": "Lainnya"}
	aexSourceL    = map[string]string{"manual": "Manual", "system": "Sistem", "invoice": "Invoice"}
)

func aexMoneyOf(p *auth.Principal) bool { return p.CanSeeMoney() }

// aexMoneyModule = izin uang modul Kandang/Stok (finance.view ATAU master.view).
func aexMoneyModule(p *auth.Principal) bool { return p.Can("finance.view") || p.Can("master.view") }

func aexToday() time.Time {
	t := aexNow().In(httpx.Jakarta)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, httpx.Jakarta)
}

// ---------------------------------------------------------------------------------------------------------
// 1. livestock — GET /v1/livestock
// ---------------------------------------------------------------------------------------------------------

func aexLivestock(_ context.Context, d *db.DB, p *auth.Principal, req admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("l.farm_id = ?", p.FarmID)
	order := "l.eartag, l.id"
	if len(req.SelectionIDs) > 0 { // Export Terpilih menggantikan saringan
		q.add("l.id = ANY(?)", req.SelectionIDs)
	} else {
		if s := f.enums("status", "active", "dead", "sold_alive", "slaughtered", "exited"); len(s) > 0 {
			q.add("l.status = ANY(?)", s)
		}
		if s := f.str("q"); s != "" {
			q.add(`l.eartag ILIKE ? ESCAPE '\'`, aexLike(s))
		}
		if s := f.uuid("pen_id"); s != "" {
			q.add("l.pen_id = ?", s)
		}
		if s := f.uuid("block_id"); s != "" {
			q.add("l.block_id = ?", s)
		}
		if s := f.enum("sex", "male", "female"); s != "" {
			q.add("l.sex = ?", s)
		}
		if s := f.uuid("breed_id"); s != "" {
			q.add("l.breed_id = ?", s)
		}
		if s := f.uuid("supplier_id"); s != "" {
			q.add("l.supplier_id = ?", s)
		}
		if s := f.enums("condition", "healthy", "sick", "weak", "nursing", "weaned", "adapting"); len(s) > 0 {
			q.add("l.condition = ANY(?)", s)
		}
		if b := f.boolean("is_quarantined"); b != nil {
			q.add("l.is_quarantined = ?", *b)
		}
		switch f.enum("sort", "eartag", "-last_weight_g", "-entry_date") {
		case "-last_weight_g":
			order = "l.last_weight_g DESC NULLS LAST, l.eartag, l.id"
		case "-entry_date":
			order = "l.entry_date DESC, l.eartag, l.id"
		}
	}
	cols := []aexCol{
		{"Eartag", "l.eartag"}, {"Kelamin", aexLbl("l.sex", aexSexL)}, {"Ras", "coalesce(br.name, '')"},
		{"Status", aexLbl("l.status", aexLsStatusL)}, {"Kondisi", aexLbl("l.condition", aexCondL)},
		{"Dikarantina", aexYN("l.is_quarantined")}, {"Kandang", "coalesce(pn.name, '')"}, {"Blok", "coalesce(bk.code, '')"},
		{"Asal", aexLbl("l.origin", aexOriginL)}, {"Supplier", "coalesce(sp.name, '')"}, {"Mitra", "coalesce(pt.name, '')"},
		{"Tanggal Masuk", aexDay("l.entry_date")}, {"Bobot Awal (kg)", aexKg("l.initial_weight_g")},
		{"Bobot Terakhir (kg)", aexKg("l.last_weight_g")}, {"Tanggal Timbang Terakhir", aexDay("l.last_weighed_on")},
	}
	if aexMoneyOf(p) { // 💰 harga beli & akumulasi biaya: finance.view (sama dengan GET /v1/livestock/{id})
		cols = append(cols,
			aexCol{"Harga Beli (Rp)", aexTxt("l.purchase_price_amount")},
			aexCol{"Akumulasi Biaya (Rp)", `coalesce((SELECT sum(e.amount) FROM expenses e WHERE e.farm_id = l.farm_id AND e.livestock_id = l.id AND e.status = 'posted'), 0)`})
	}
	return &aexSource{d: d, cols: cols, q: q, order: order, from: `livestock l
		LEFT JOIN breeds br ON br.id = l.breed_id LEFT JOIN pens pn ON pn.id = l.pen_id LEFT JOIN blocks bk ON bk.id = l.block_id
		LEFT JOIN suppliers sp ON sp.id = l.supplier_id LEFT JOIN partners pt ON pt.id = l.partner_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 2. livestock_intakes — GET /v1/livestock-intakes
// ---------------------------------------------------------------------------------------------------------

func aexIntakes(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("i.farm_id = ?", p.FarmID)
	from, to := f.period("this_month")
	q.dates("i.entry_date", from, to)
	if s := f.str("q"); s != "" {
		q.add(`l.eartag ILIKE ? ESCAPE '\'`, aexLike(s))
	}
	if s := f.uuid("supplier_id"); s != "" {
		q.add("i.supplier_id = ?", s)
	}
	if s := f.uuid("pen_id"); s != "" {
		q.add("i.placement_pen_id = ?", s)
	}
	if s := f.enum("origin", "purchase", "born_on_farm", "partner_consignment"); s != "" {
		q.add("i.origin = ?", s)
	}
	f.enum("sort", "-entry_date")
	cols := []aexCol{
		{"Tanggal Masuk", aexDay("i.entry_date")}, {"Eartag", "l.eartag"}, {"Kelamin", aexLbl("l.sex", aexSexL)},
		{"Ras", "coalesce(br.name, '')"}, {"Asal", aexLbl("i.origin", aexOriginL)},
		{"Sumber", "coalesce(i.source_name, sp.name, '')"}, {"Kandang Penempatan", "coalesce(pn.name, '')"},
		{"Blok Penempatan", "coalesce(bk.code, '')"}, {"Bobot Awal (kg)", aexKg("i.initial_weight_g")},
	}
	if aexMoneyOf(p) { // 💰 harga beli (di luar daftar mobile; hanya finance.view)
		cols = append(cols, aexCol{"Harga Beli (Rp)", aexTxt("l.purchase_price_amount")})
	}
	return &aexSource{d: d, cols: cols, q: q, order: "i.entry_date DESC, i.created_at DESC, i.id DESC", from: `livestock_intakes i
		JOIN livestock l ON l.id = i.livestock_id LEFT JOIN breeds br ON br.id = l.breed_id LEFT JOIN suppliers sp ON sp.id = i.supplier_id
		LEFT JOIN pens pn ON pn.id = i.placement_pen_id LEFT JOIN blocks bk ON bk.id = i.placement_block_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 3. weighings — GET /v1/weighings (hasil timbang rutin pada satu tanggal; bawaan hari ini)
// ---------------------------------------------------------------------------------------------------------

func aexWeighings(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("w.farm_id = ?", p.FarmID)
	today := aexToday()
	day := today
	if s := f.date("date"); !s.IsZero() {
		if s.After(today) {
			f.bad("date")
		}
		day = s
	}
	q.add("w.date = ?", day)
	q.raw("w.type = 'routine'")
	if b := f.boolean("include_superseded"); b == nil || !*b {
		q.raw("w.correction_state <> 'superseded'")
	}
	if s := f.str("q"); s != "" {
		q.add(`l.eartag ILIKE ? ESCAPE '\'`, aexLike(s))
	}
	if s := f.uuid("pen_id"); s != "" {
		q.add("l.pen_id = ?", s)
	}
	if s := f.uuid("block_id"); s != "" {
		q.add("l.block_id = ?", s)
	}
	if s := f.uuid("officer_id"); s != "" {
		q.add("w.officer_id = ?", s)
	}
	if b := f.boolean("is_unusual"); b != nil {
		q.add("w.is_unusual = ?", *b)
	}
	f.enum("sort", "-created_at")
	cols := []aexCol{
		{"Tanggal", aexDay("w.date")}, {"Eartag", "l.eartag"}, {"Kandang", "coalesce(pn.name, '')"}, {"Blok", "coalesce(bk.code, '')"},
		{"Bobot (kg)", aexKg("w.weight_g")}, {"Bobot Sebelumnya (kg)", aexKg("prev.weight_g")},
		{"Selisih (kg)", aexKg("w.weight_g - prev.weight_g")},
		{"Perubahan (%)", "round((w.weight_g - prev.weight_g) * 100.0 / prev.weight_g, 1)"},
		{"Tidak Wajar", aexYN("w.is_unusual")},
		{"Koreksi", `CASE w.correction_state WHEN 'corrected' THEN 'Hasil koreksi' WHEN 'superseded' THEN 'Digantikan koreksi' ELSE '' END`},
		{"Petugas", "w.officer_name"}, {"Catatan", "coalesce(w.notes, '')"},
	}
	return &aexSource{d: d, cols: cols, q: q, order: "w.created_at DESC, w.id DESC", from: `weighings w
		JOIN livestock l ON l.id = w.livestock_id LEFT JOIN pens pn ON pn.id = l.pen_id LEFT JOIN blocks bk ON bk.id = l.block_id
		LEFT JOIN LATERAL (SELECT x.weight_g FROM weighings x WHERE x.livestock_id = w.livestock_id AND x.correction_state <> 'superseded' AND x.id <> w.id
			AND (x.date, x.seq_at) < (w.date, w.seq_at) ORDER BY x.date DESC, x.seq_at DESC LIMIT 1) prev ON true`,
		countFrom: `weighings w JOIN livestock l ON l.id = w.livestock_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 4. livestock_exits — GET /v1/livestock-exits
// ---------------------------------------------------------------------------------------------------------

func aexExits(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("x.farm_id = ?", p.FarmID)
	from, to := f.period("this_month")
	q.dates("x.date", from, to)
	if s := f.str("q"); s != "" {
		q.add(`(l.eartag ILIKE ? ESCAPE '\' OR x.number ILIKE ? ESCAPE '\')`, aexLike(s), aexLike(s))
	}
	if s := f.enums("category", "sold", "slaughtered", "dead", "grant", "farm_transfer", "other"); len(s) > 0 {
		q.add("x.category = ANY(?)", s)
	}
	if s := f.uuid("pen_id"); s != "" {
		q.add("x.origin_pen_id = ?", s)
	}
	f.enum("sort", "-date")
	cols := []aexCol{
		{"Nomor", "x.number"}, {"Tanggal", aexDay("x.date")}, {"Eartag", "l.eartag"}, {"Kelamin", aexLbl("l.sex", aexSexL)},
		{"Ras", "coalesce(br.name, '')"}, {"Kategori", aexLbl("x.category", aexExitCatL)},
		{"Kandang Asal", "coalesce(pn.name, '')"}, {"Blok Asal", "coalesce(bk.code, '')"},
		{"Bobot Keluar (kg)", aexKg("x.exit_weight_g")}, {"Dokumen Sumber", "coalesce(x.source_number, '')"},
		{"Customer", "coalesce(x.customer_name, '')"}, {"Tujuan", "coalesce(x.destination, '')"},
		{"Penyebab", "coalesce(x.cause, '')"}, {"PIC", "coalesce(x.pic_name, '')"}, {"Catatan", "coalesce(x.notes, '')"},
	}
	return &aexSource{d: d, cols: cols, q: q, order: "x.date DESC, x.created_at DESC, x.id DESC", from: `livestock_exits x
		JOIN livestock l ON l.id = x.livestock_id LEFT JOIN breeds br ON br.id = l.breed_id
		LEFT JOIN pens pn ON pn.id = x.origin_pen_id LEFT JOIN blocks bk ON bk.id = x.origin_block_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 5. stock_items — GET /v1/stock-items (periode memengaruhi Masuk/Keluar saja; bawaan hari ini, status aktif)
// ---------------------------------------------------------------------------------------------------------

func aexStockItems(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("i.farm_id = ?", p.FarmID)
	statuses := f.enums("status", "active", "inactive")
	if len(statuses) == 0 {
		statuses = []string{"active"}
	}
	q.add("i.status = ANY(?)", statuses)
	if s := f.str("q"); s != "" {
		q.add(`i.name ILIKE ? ESCAPE '\'`, aexLike(s))
	}
	if s := f.uuid("category_id"); s != "" {
		q.add("i.category_id = ?", s)
	}
	if b := f.boolean("below_minimum"); b != nil && *b {
		q.raw("(i.on_hand_qty <= 0 OR i.on_hand_qty < i.min_qty)")
	}
	from, to := f.period("today")
	cond := "m.item_id = i.id AND m.farm_id = i.farm_id AND m.deleted_at IS NULL"
	if !from.IsZero() {
		cond += " AND m.date >= " + q.arg(from)
	}
	if !to.IsZero() {
		cond += " AND m.date <= " + q.arg(to)
	}
	order := "c.sort_order, c.name, i.name, i.id"
	switch f.enum("sort", "name", "-name") {
	case "name":
		order = "i.name, i.id"
	case "-name":
		order = "i.name DESC, i.id"
	}
	cols := []aexCol{
		{"Kode", "i.code"}, {"Nama", "i.name"}, {"Kategori", "c.name"}, {"Jenis Kategori", aexLbl("c.kind", aexKindL)},
		{"Satuan", "i.unit"}, {"Kemasan", "coalesce(i.package_unit, '')"}, {"Isi per Kemasan", `coalesce(` + aexQty("i.package_size_qty") + `::text, '')`},
		{"Stok", aexQty("i.on_hand_qty")}, {"Stok Minimum", aexQty("i.min_qty")},
		{"Status Stok", `CASE WHEN i.on_hand_qty <= 0 THEN 'Habis' WHEN i.on_hand_qty < i.min_qty THEN 'Menipis' ELSE 'Aman' END`},
		{"Masuk (periode)", aexQty("mv.qin")}, {"Keluar (periode)", aexQty("mv.qout")},
		{"Status", `CASE i.status WHEN 'active' THEN 'Aktif' ELSE 'Nonaktif' END`},
	}
	if aexMoneyModule(p) { // 💰 nilai stok: izin uang modul (finance.view atau master.view)
		cols = append(cols,
			aexCol{"Harga Rata-rata (Rp)", "i.avg_price"}, aexCol{"Harga Terakhir (Rp)", aexTxt("i.last_price")},
			aexCol{"Nilai Stok (Rp)", "round(i.on_hand_qty * i.avg_price)::bigint"})
	}
	join := `stock_items i JOIN stock_categories c ON c.id = i.category_id`
	return &aexSource{d: d, cols: cols, q: q, order: order, from: join + `
		LEFT JOIN LATERAL (SELECT coalesce(sum(m.qty) FILTER (WHERE m.qty > 0), 0) AS qin, coalesce(-sum(m.qty) FILTER (WHERE m.qty < 0), 0) AS qout
			FROM stock_movements m WHERE ` + cond + `) mv ON true`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 6. stock_purchases — GET /v1/stock-purchases (bawaan bulan ini atas delivery_date; izin master.view ⇒ uang selalu ada)
// ---------------------------------------------------------------------------------------------------------

func aexPurchases(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("sp.farm_id = ?", p.FarmID)
	q.raw("sp.deleted_at IS NULL")
	from, to := f.period("this_month")
	q.dates("sp.delivery_date", from, to)
	if s := f.enums("status", "unpaid", "paid"); len(s) > 0 {
		q.add("sp.payment_status = ANY(?)", s)
	}
	if s := f.uuid("item_id"); s != "" {
		q.add("EXISTS (SELECT 1 FROM stock_purchase_items x WHERE x.purchase_id = sp.id AND x.item_id = ?)", s)
	}
	if s := f.uuid("supplier_id"); s != "" {
		q.add("sp.supplier_id = ?", s)
	}
	if s := f.uuid("pen_id"); s != "" {
		q.add("sp.pen_id = ?", s)
	}
	f.enum("sort", "-delivery_date")
	cols := []aexCol{
		{"Tanggal Kirim", aexDay("sp.delivery_date")}, {"No. Faktur", "coalesce(sp.invoice_no, '')"}, {"Supplier", "coalesce(s.name, '')"},
		{"Kandang", "coalesce(pn.name, '')"},
		{"Item", `coalesce((SELECT string_agg(it.name || ' ' || trim_scale(pi.qty)::text || ' ' || it.unit, '; ' ORDER BY pi.position)
			FROM stock_purchase_items pi JOIN stock_items it ON it.id = pi.item_id WHERE pi.purchase_id = sp.id), '')`},
		{"Total (Rp)", "sp.total_amount"}, {"Status Bayar", aexLbl("sp.payment_status", aexPayStateL)},
		{"Tanggal Bayar", aexDay("sp.paid_date")}, {"PIC", "coalesce(u.name, '')"}, {"Catatan", "coalesce(sp.notes, '')"},
	}
	return &aexSource{d: d, cols: cols, q: q, order: "sp.delivery_date DESC, sp.created_at DESC, sp.id DESC", from: `stock_purchases sp
		LEFT JOIN suppliers s ON s.id = sp.supplier_id LEFT JOIN pens pn ON pn.id = sp.pen_id LEFT JOIN users u ON u.id = sp.pic_id`,
		countFrom: `stock_purchases sp`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 7. master_data — GET /v1/master-data/{dataset}
// ---------------------------------------------------------------------------------------------------------

type aexDS struct {
	from    string
	cols    []aexCol
	code    string            // ekspresi kode ("" = dataset tanpa kode)
	name    string            // ekspresi nama (cari & urut)
	updated string            // ekspresi updated_at ("" = urut -updated_at jatuh ke nama)
	active  string            // ekspresi boolean aktif
	farm    string            // kondisi lingkup; "" = x.farm_id
	extra   map[string]string // saringan tambahan → kondisi (satu "?")
	enumVal map[string][]string
}

var aexStatusCol = func(active string) aexCol {
	return aexCol{"Status", `CASE WHEN ` + active + ` THEN 'Aktif' ELSE 'Nonaktif' END`}
}

// aexDatasets memetakan dataset_key → sumber. Dataset yang tabelnya belum ada (kpi-definitions, diseases, medicines,
// vaccines, weight-grades, animal-types, revenue-categories) → 501 sampai modul masterdata membuat tabelnya.
func aexDatasets() map[string]aexDS {
	st := aexStatusCol("x.is_active")
	return map[string]aexDS{
		"farms": {from: "farms x", name: "x.name", active: "x.is_active", farm: "x.id IN (SELECT m.farm_id FROM farm_members m WHERE m.user_id = ?)",
			cols: []aexCol{{"Nama", "x.name"}, {"Nama Singkat", "x.short_name"}, {"Lokasi", "coalesce(x.location, '')"}, st}},
		"pens": {from: "pens x", code: "x.code", name: "x.name", updated: "x.updated_at", active: "x.is_active",
			cols: []aexCol{{"Kode", "x.code"}, {"Nama", "x.name"}, {"Kapasitas", "(SELECT coalesce(sum(b.capacity), 0) FROM blocks b WHERE b.pen_id = x.id)"},
				{"Jumlah Blok", "(SELECT count(*) FROM blocks b WHERE b.pen_id = x.id)"}, st}},
		"blocks": {from: "blocks x JOIN pens pn ON pn.id = x.pen_id", code: "x.code", name: "x.name", updated: "x.updated_at", active: "x.is_active",
			cols:  []aexCol{{"Kode", "x.code"}, {"Nama", "x.name"}, {"Kandang", "pn.name"}, {"Kapasitas", "x.capacity"}, {"Karantina", aexYN("x.is_quarantine")}, st},
			extra: map[string]string{"pen_id": "x.pen_id = ?"}},
		"shifts": {from: "shifts x", name: "x.name", active: "x.is_active",
			cols: []aexCol{{"Nama", "x.name"}, {"Jam Mulai", "to_char(x.start_time, 'HH24:MI')"}, {"Jam Selesai", "to_char(x.end_time, 'HH24:MI')"}, st}},
		"task-categories": {from: "task_categories x", name: "x.name", active: "x.is_active",
			cols: []aexCol{{"Nama", "x.name"}, {"Urutan", "x.sort_order"}, st}},
		"task-templates": {from: "task_templates x LEFT JOIN task_categories tc ON tc.id = x.category_id", name: "x.name", active: "x.is_active",
			cols:  []aexCol{{"Nama", "x.name"}, {"Kategori", "coalesce(tc.name, '')"}, st},
			extra: map[string]string{"category_id": "x.category_id = ?"}},
		"stock-categories": {from: "stock_categories x", name: "x.name", active: "x.is_active",
			cols:  []aexCol{{"Nama", "x.name"}, {"Jenis", aexLbl("x.kind", aexKindL)}, st},
			extra: map[string]string{"kind": "x.kind = ?"}, enumVal: map[string][]string{"kind": {"feed", "medicine", "vitamin", "supplement", "other"}}},
		"breeds":    {from: "breeds x", name: "x.name", active: "x.is_active", cols: []aexCol{{"Nama", "x.name"}, st}},
		"suppliers": {from: "suppliers x", name: "x.name", active: "x.is_active", cols: []aexCol{{"Nama", "x.name"}, st}},
		"products": {from: "product_types x", code: "x.code", name: "x.name", active: "x.is_active",
			cols: []aexCol{{"Kode", "x.code"}, {"Nama", "x.name"}, {"Kategori", "x.category_name"}, {"Satuan", "x.unit"}, {"Masa Simpan (hari)", "x.shelf_life_days"}, st}},
		"warehouses": {from: "warehouses x", code: "x.code", name: "x.name", active: "x.is_active",
			cols:  []aexCol{{"Kode", "x.code"}, {"Nama", "x.name"}, {"Jenis", aexLbl("x.type", map[string]string{"cold_storage": "Cold Storage", "chiller": "Chiller", "freezer": "Freezer"})}, st},
			extra: map[string]string{"type": "x.type = ?"}, enumVal: map[string][]string{"type": {"cold_storage", "chiller", "freezer"}}},
		"storage-locations": {from: "storage_locations x JOIN warehouses w ON w.id = x.warehouse_id", code: "x.code", name: "x.zone_name", active: "x.is_active",
			cols:  []aexCol{{"Kode", "x.code"}, {"Zona", "x.zone_name"}, {"Gudang", "w.name"}, {"Kapasitas (kg)", aexKg("x.capacity_weight_g")}, st},
			extra: map[string]string{"warehouse_id": "x.warehouse_id = ?"}},
		"expense-categories": {from: "expense_categories x", name: "x.name", active: "x.is_active",
			cols:  []aexCol{{"Nama", "x.name"}, {"Kelompok", aexLbl(`x."group"`, aexGroupL)}, st},
			extra: map[string]string{"group": `x."group" = ?`}, enumVal: map[string][]string{"group": {"purchase", "feed", "medical", "slaughter", "transport", "labor", "operational", "other"}}},
		"positions": {from: "positions x", name: "x.name", active: "x.is_active", cols: []aexCol{{"Nama", "x.name"}, st}},
		"treatment-types": {from: "treatment_types x", code: "x.code", name: "x.name", updated: "x.updated_at", active: "x.is_active",
			cols: []aexCol{{"Kode", "coalesce(x.code, '')"}, {"Nama", "x.name"}, {"Urutan", "x.sort_order"}, {"Catatan", "coalesce(x.notes, '')"}, st}},
		"mortality-causes": {from: "mortality_causes x", code: "x.code", name: "x.name", updated: "x.updated_at", active: "x.is_active",
			cols: []aexCol{{"Kode", "coalesce(x.code, '')"}, {"Nama", "x.name"}, {"Catatan", "coalesce(x.notes, '')"}, st}},
		// Harga bawaan 💰 tidak diekspor, sama seperti products.
		"sales-services": {from: "sales_services x", code: "x.code", name: "x.name", updated: "x.updated_at", active: "x.is_active",
			cols: []aexCol{{"Kode", "coalesce(x.code, '')"}, {"Nama", "x.name"}, {"Jenis", aexLbl("x.kind", map[string]string{"aqiqah": "Jasa Aqiqah", "fertilizer": "Pupuk"})},
				{"Satuan", "x.unit"}, st},
			extra: map[string]string{"kind": "x.kind = ?"}, enumVal: map[string][]string{"kind": {"aqiqah", "fertilizer"}}},
	}
}

var aexDatasetExtras = []string{"pen_id", "category_id", "kind", "type", "warehouse_id", "group"}

func aexMasterData(_ context.Context, d *db.DB, p *auth.Principal, req admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	ds, ok := aexDatasets()[req.Dataset]
	if !ok {
		if admintools.DatasetKeys[req.Dataset] {
			return nil, apperr.NotImplemented() // tabel dataset belum ada (modul masterdata)
		}
		f.v.Add("dataset", apperr.FieldInvalid, "Dataset tidak dikenal.")
		return nil, nil
	}
	q := &aexQ{}
	if ds.farm != "" {
		q.add(ds.farm, p.UserID)
	} else {
		q.add("x.farm_id = ?", p.FarmID)
	}
	if s := f.str("q"); s != "" {
		like := aexLike(s)
		if ds.code != "" {
			q.add(`(`+ds.name+` ILIKE ? ESCAPE '\' OR `+ds.code+` ILIKE ? ESCAPE '\')`, like, like)
		} else {
			q.add(ds.name+` ILIKE ? ESCAPE '\'`, like)
		}
	}
	if b := f.boolean("is_active"); b != nil {
		q.add(ds.active+" = ?", *b)
	}
	for _, name := range aexDatasetExtras {
		if f.vals.Get(name) == "" {
			continue
		}
		cond, known := ds.extra[name]
		if !known {
			f.v.Add("filters."+name, apperr.FieldInvalid, fmt.Sprintf("Saringan %q tidak dikenal.", name))
			continue
		}
		if allowed := ds.enumVal[name]; allowed != nil {
			if v := f.enum(name, allowed...); v != "" {
				q.add(cond, v)
			}
		} else if v := f.uuid(name); v != "" {
			q.add(cond, v)
		}
	}
	order := ds.name + ", x.id"
	switch f.enum("sort", "name", "code", "-updated_at") {
	case "code":
		if ds.code != "" {
			order = ds.code + ", x.id"
		}
	case "-updated_at":
		if ds.updated != "" {
			order = ds.updated + " DESC, x.id"
		}
	}
	return &aexSource{d: d, cols: ds.cols, q: q, order: order, from: ds.from}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 8. invoices — GET /v1/invoices (tanpa bawaan periode; status efektif 'overdue' turunan)
// ---------------------------------------------------------------------------------------------------------

func aexInvoices(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	today := q.arg(aexToday())
	eff := `(CASE WHEN i.status IN ('paid', 'cancelled') THEN i.status WHEN i.due_date < ` + today + `::date THEN 'overdue' ELSE i.status END)`
	q.raw(today + "::date IS NOT NULL") // pastikan penanda selalu terpakai (tipe parameter dapat disimpulkan)
	q.add("i.farm_id = ?", p.FarmID)
	from, to := f.period("")
	q.dates("i.invoice_date", from, to)
	if s := f.enums("status", "unpaid", "partially_paid", "paid", "cancelled", "overdue"); len(s) > 0 {
		q.add(eff+" = ANY(?)", s)
	}
	if s := f.str("q"); s != "" {
		like := aexLike(s)
		q.add(`(i.number ILIKE ? ESCAPE '\' OR c.name ILIKE ? ESCAPE '\' OR coalesce(i.customer_po, '') ILIKE ? ESCAPE '\')`, like, like, like)
	}
	if s := f.uuid("customer_id"); s != "" {
		q.add("i.customer_id = ?", s)
	}
	if b := f.boolean("has_outstanding"); b != nil && *b {
		q.raw("i.status <> 'cancelled' AND i.total_amount > i.paid_amount")
	}
	order := "i.invoice_date DESC, i.number DESC"
	switch f.enum("sort", "-invoice_date", "invoice_date", "due_date", "-due_date") {
	case "invoice_date":
		order = "i.invoice_date, i.number"
	case "due_date":
		order = "i.due_date, i.number"
	case "-due_date":
		order = "i.due_date DESC, i.number DESC"
	}
	cols := []aexCol{
		{"Nomor", "i.number"}, {"Tanggal", aexDay("i.invoice_date")}, {"Jatuh Tempo", aexDay("i.due_date")}, {"Customer", "c.name"},
		{"No. PO Customer", "coalesce(i.customer_po, '')"}, {"Status", aexLbl(eff, aexInvStatusL)},
	}
	if aexMoneyOf(p) { // 💰 total/terbayar/sisa: finance.view
		cols = append(cols, aexCol{"Total (Rp)", "i.total_amount"}, aexCol{"Terbayar (Rp)", "i.paid_amount"},
			aexCol{"Sisa (Rp)", "greatest(i.total_amount - i.paid_amount, 0)"})
	}
	return &aexSource{d: d, cols: cols, q: q, order: order, from: `invoices i JOIN customers c ON c.id = i.customer_id`}, nil
}

// aexLbl dengan ekspresi CASE sebagai kolom: bungkus agar aman dipakai ulang.

// ---------------------------------------------------------------------------------------------------------
// 9. payments — GET /v1/payments
// ---------------------------------------------------------------------------------------------------------

func aexPayments(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("p.farm_id = ?", p.FarmID)
	from, to := f.period("")
	q.dates("p.payment_date", from, to)
	if s := f.enums("method", "cash", "transfer", "qris", "giro", "other"); len(s) > 0 {
		q.add("p.method = ANY(?)", s)
	}
	if s := f.enums("status", "posted", "void"); len(s) > 0 {
		q.add("p.status = ANY(?)", s)
	}
	if s := f.uuid("customer_id"); s != "" {
		q.add("p.customer_id = ?", s)
	}
	if s := f.str("q"); s != "" {
		like := aexLike(s)
		q.add(`(p.number ILIKE ? ESCAPE '\' OR i.number ILIKE ? ESCAPE '\' OR coalesce(p.reference_number, '') ILIKE ? ESCAPE '\')`, like, like, like)
	}
	f.enum("sort", "-payment_date")
	cols := []aexCol{
		{"Nomor", "p.number"}, {"Tanggal", aexDay("p.payment_date")}, {"Customer", "c.name"}, {"Invoice", "i.number"},
		{"Metode", aexLbl("p.method", aexMethodL)}, {"Status", aexLbl("p.status", aexDocStatusL)}, {"No. Referensi", "coalesce(p.reference_number, '')"},
	}
	if aexMoneyOf(p) { // 💰 nominal: finance.view
		cols = append(cols, aexCol{"Nominal (Rp)", "p.amount"})
	}
	return &aexSource{d: d, cols: cols, q: q, order: "p.payment_date DESC, p.number DESC", from: `payments p
		JOIN invoices i ON i.id = p.invoice_id JOIN customers c ON c.id = p.customer_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 10. expenses — GET /v1/expenses (finance.view ⇒ uang selalu ada)
// ---------------------------------------------------------------------------------------------------------

func aexExpenses(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("e.farm_id = ?", p.FarmID)
	from, to := f.period("this_month")
	q.dates("e.date", from, to)
	if s := f.enums("status", "posted", "void"); len(s) > 0 {
		q.add("e.status = ANY(?)", s)
	}
	if s := f.enum("group", "purchase", "feed", "medical", "slaughter", "transport", "labor", "operational", "other"); s != "" {
		q.add(`c."group" = ?`, s)
	}
	if s := f.uuid("category_id"); s != "" {
		q.add("e.category_id = ?", s)
	}
	if s := f.uuid("pen_id"); s != "" {
		q.add("e.pen_id = ?", s)
	}
	if s := f.uuid("supplier_id"); s != "" {
		q.add("e.supplier_id = ?", s)
	}
	if s := f.uuid("partner_id"); s != "" {
		q.add("e.partner_id = ?", s)
	}
	if s := f.str("q"); s != "" {
		like := aexLike(s)
		q.add(`(e.number ILIKE ? ESCAPE '\' OR e.description ILIKE ? ESCAPE '\' OR EXISTS (SELECT 1 FROM livestock lq WHERE lq.id = e.livestock_id AND lq.eartag ILIKE ? ESCAPE '\'))`, like, like, like)
	}
	order := "e.date DESC, e.number DESC"
	switch f.enum("sort", "-date", "date", "amount", "-amount", "number", "-number") {
	case "date":
		order = "e.date, e.number"
	case "amount":
		order = "e.amount, e.number"
	case "-amount":
		order = "e.amount DESC, e.number DESC"
	case "number":
		order = "e.number"
	case "-number":
		order = "e.number DESC"
	}
	cols := []aexCol{
		{"Nomor", "e.number"}, {"Tanggal", aexDay("e.date")}, {"Status", aexLbl("e.status", aexDocStatusL)}, {"Sumber", aexLbl("e.source", aexSourceL)},
		{"Kategori", "c.name"}, {"Kelompok", aexLbl(`c."group"`, aexGroupL)}, {"Keterangan", "coalesce(e.description, '')"},
		{"Supplier", "coalesce(sp.name, '')"}, {"Kandang", "coalesce(pn.name, '')"}, {"Eartag", "coalesce(l.eartag, '')"},
		{"Mitra", "coalesce(pt.name, '')"}, {"Nominal (Rp)", "e.amount"}, {"Alasan Pembatalan", "coalesce(e.void_reason, '')"},
	}
	return &aexSource{d: d, cols: cols, q: q, order: order, from: `expenses e JOIN expense_categories c ON c.id = e.category_id
		LEFT JOIN suppliers sp ON sp.id = e.supplier_id LEFT JOIN pens pn ON pn.id = e.pen_id
		LEFT JOIN livestock l ON l.id = e.livestock_id LEFT JOIN partners pt ON pt.id = e.partner_id`,
		countFrom: `expenses e JOIN expense_categories c ON c.id = e.category_id`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 11. revenues — GET /v1/revenues
// ---------------------------------------------------------------------------------------------------------

func aexRevenues(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	q := &aexQ{}
	q.add("r.farm_id = ?", p.FarmID)
	from, to := f.period("this_month")
	q.dates("r.date", from, to)
	if s := f.enums("status", "posted", "void"); len(s) > 0 {
		q.add("r.status = ANY(?)", s)
	}
	if s := f.str("q"); s != "" {
		like := aexLike(s)
		q.add(`(r.number ILIKE ? ESCAPE '\' OR r.party_name ILIKE ? ESCAPE '\' OR r.invoice_number ILIKE ? ESCAPE '\')`, like, like, like)
	}
	order := "r.date DESC, r.number DESC"
	switch f.enum("sort", "-date", "date", "-number", "number") {
	case "date":
		order = "r.date, r.number"
	case "-number":
		order = "r.number DESC"
	case "number":
		order = "r.number"
	}
	cols := []aexCol{
		{"Nomor", "r.number"}, {"Tanggal", aexDay("r.date")}, {"Status", aexLbl("r.status", aexDocStatusL)}, {"Sumber", aexLbl("r.source", aexSourceL)},
		{"Pihak", "r.party_name"}, {"Kategori", "r.category_name"}, {"Keterangan", "coalesce(r.description, '')"},
		{"No. Invoice", "coalesce(r.invoice_number, '')"}, {"Total (Rp)", "r.total_amount"}, {"Alasan Pembatalan", "coalesce(r.void_reason, '')"},
	}
	return &aexSource{d: d, cols: cols, q: q, order: order, from: `revenues r`}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 12. profitability — GET /v1/profitability (memakai keuangan.Service agar angka identik dengan layar)
// ---------------------------------------------------------------------------------------------------------

func aexProfitability(ctx context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	from, to := f.period("this_month")
	view := f.enum("view", keuangan.ViewPen, keuangan.ViewProduct)
	if f.v.Failed() {
		return nil, nil
	}
	svc := keuangan.NewService(keuangan.NewStore(d), keuanganDeps(d))
	rows, _, err := svc.Profitability(ctx, p, view, from, to)
	if err != nil {
		return nil, err
	}
	first := "Kandang"
	cols := []string{first, "Jumlah Ternak", "Pendapatan (Rp)", "Biaya (Rp)", "Laba (Rp)", "Margin (%)"}
	if view == keuangan.ViewProduct {
		cols = []string{"Produk", "Jumlah Ternak", "Pendapatan (Rp)", "Biaya (Rp)", "Laba (Rp)", "Margin (%)"}
	}
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		head, margin := "", ""
		if r.HeadCount != nil {
			head = strconv.Itoa(*r.HeadCount)
		}
		if r.MarginPercent != nil {
			margin = strconv.FormatFloat(*r.MarginPercent, 'f', 1, 64)
		}
		out = append(out, []string{r.Name, head, strconv.FormatInt(r.RevenueAmount, 10), strconv.FormatInt(r.CostAmount, 10),
			strconv.FormatInt(r.ProfitAmount, 10), margin})
	}
	return admintools.TableSource{Cols: cols, Rows: out}, nil
}

// ---------------------------------------------------------------------------------------------------------
// 13. audit_logs — GET /v1/audit-logs (memakai admincore.Service: saringan, bawaan 7 hari, penyamaran 💰 identik)
// ---------------------------------------------------------------------------------------------------------

type aexAuditSource struct {
	svc *admincore.Service
	p   *auth.Principal
	f   admincore.AuditFilter
}

func aexAudit(_ context.Context, d *db.DB, p *auth.Principal, _ admintools.ExportRequest, f *aexF) (admintools.Source, error) {
	af := admincore.AuditFilter{Q: f.str("q"), Module: f.str("module"), RecordType: f.str("record_type")}
	af.From, af.To = f.date("from"), f.date("to")
	af.ActorID, af.RecordID = f.uuid("actor_id"), f.uuid("record_id")
	if s := f.str("action"); s != "" {
		af.Actions = strings.Split(s, ",")
	}
	if f.v.Failed() {
		return nil, nil
	}
	svc := admincore.New(admincore.Options{DB: d, Now: aexNow}).Service()
	return &aexAuditSource{svc: svc, p: p, f: af}, nil
}

func (s *aexAuditSource) Columns() []string {
	return []string{"Waktu", "Pengguna", "Aksi", "Modul", "Jenis Catatan", "Catatan", "Perubahan (ringkas)", "Alasan"}
}

func (s *aexAuditSource) Count(ctx context.Context) (int, error) {
	f := s.f
	f.Limit = 1
	_, total, _, err := s.svc.ListAudit(ctx, s.p, f)
	return total, err
}

func (s *aexAuditSource) Each(ctx context.Context, fn func(row []string) error) error {
	f := s.f
	f.Limit = 100
	for {
		items, _, more, err := s.svc.ListAudit(ctx, s.p, f)
		if err != nil {
			return err
		}
		for _, e := range items {
			var ch []string
			for _, c := range e.Changes {
				if c.IsRedacted {
					ch = append(ch, c.Label+": (disamarkan)")
				} else {
					ch = append(ch, fmt.Sprintf("%s: %v → %v", c.Label, aexAny(c.Old), aexAny(c.New)))
				}
			}
			row := []string{e.OccurredAt.In(httpx.Jakarta).Format("2006-01-02 15:04"), e.ActorName, e.Action, e.Module, e.RecordType,
				aexDeref(e.RecordLabel), strings.Join(ch, "; "), aexDeref(e.Reason)}
			if err := fn(row); err != nil {
				return err
			}
		}
		if !more || len(items) == 0 {
			return nil
		}
		cur, err := admincore.ParseAuditCursor(admincore.EncodeAuditCursor(items[len(items)-1]))
		if err != nil {
			return err
		}
		f.Cursor = cur
	}
}

func aexAny(v any) any {
	if v == nil {
		return ""
	}
	return v
}

func aexDeref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ---------------------------------------------------------------------------------------------------------
// WarningSource — peringatan Tutup Periode (nasihat)
// ---------------------------------------------------------------------------------------------------------

type aexWarnings struct{ d *db.DB }

// Warnings menghitung butir menggantung pada [from, to] (tanggal kalender farm, inklusif):
//   - draft_sales_orders    : sales_orders status draft dengan order_date di rentang;
//   - draft_weigh_notes     : weigh_notes status draft dengan date di rentang;
//   - draft_payrolls        : payrolls status draft untuk bulan (YYYY-MM) yang beririsan dengan rentang;
//   - unapproved_mortalities: mortalities status reported (belum disetujui) dengan date di rentang.
//
// Hanya baca, berlingkup farm; butir bernilai 0 dihilangkan.
func (w *aexWarnings) Warnings(ctx context.Context, farmID string, from, to time.Time) ([]admintools.WarningCount, error) {
	q := w.d.Q(ctx)
	fm, tm := httpx.FormatDate(from)[:7], httpx.FormatDate(to)[:7]
	checks := []struct {
		code, sql string
		args      []any
	}{
		{"draft_sales_orders", `SELECT count(*) FROM sales_orders WHERE farm_id = $1 AND status = 'draft' AND order_date BETWEEN $2 AND $3`, []any{farmID, from, to}},
		{"draft_weigh_notes", `SELECT count(*) FROM weigh_notes WHERE farm_id = $1 AND status = 'draft' AND date BETWEEN $2 AND $3`, []any{farmID, from, to}},
		{"draft_payrolls", `SELECT count(*) FROM payrolls WHERE farm_id = $1 AND status = 'draft' AND month BETWEEN $2 AND $3`, []any{farmID, fm, tm}},
		{"unapproved_mortalities", `SELECT count(*) FROM mortalities WHERE farm_id = $1 AND status = 'reported' AND date BETWEEN $2 AND $3`, []any{farmID, from, to}},
	}
	var out []admintools.WarningCount
	for _, c := range checks {
		var n int
		if err := q.QueryRow(ctx, c.sql, c.args...).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			out = append(out, admintools.WarningCount{Code: c.code, Count: n})
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------------------
// RevenueCorrection — Adjustment revenue_correction → pendapatan koreksi bertanda
// ---------------------------------------------------------------------------------------------------------

type aexRevenue struct{ d *db.DB }

// Source mencari pendapatan di farm (nil, nil → 404). Kategori pendapatan bertipe teks (revenues.category_name), jadi
// CategoryID dibiarkan kosong: Adjustment tanpa kategori eksplisit memakai kategori pendapatan sumber saat Post.
func (a *aexRevenue) Source(ctx context.Context, farmID, revenueID string) (*admintools.SourceDoc, error) {
	if !id.Valid(revenueID) {
		return nil, nil
	}
	var doc admintools.SourceDoc
	var status string
	err := a.d.Q(ctx).QueryRow(ctx, `SELECT id::text, number, date, status, category_name FROM revenues WHERE farm_id = $1 AND id = $2`,
		farmID, revenueID).Scan(&doc.ID, &doc.Number, &doc.Date, &status, &doc.CategoryName)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	doc.Type, doc.Void = "revenue", status == keuangan.StatusVoid
	return &doc, nil
}

// categoryName membaca nama kategori dari master `revenue_categories` bila modul masterdata sudah membuatnya
// (to_regclass); selain itu nil. Tabel itu belum ada di skema Keuangan (kategori pendapatan = teks).
func (a *aexRevenue) categoryName(ctx context.Context, farmID, categoryID string) (*string, error) {
	if !id.Valid(categoryID) {
		return nil, nil
	}
	q := a.d.Q(ctx)
	var exists bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('revenue_categories') IS NOT NULL`).Scan(&exists); err != nil || !exists {
		return nil, err
	}
	var name string
	err := q.QueryRow(ctx, `SELECT name FROM revenue_categories WHERE farm_id = $1 AND id = $2`, farmID, categoryID).Scan(&name)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &name, nil
}

func (a *aexRevenue) Category(ctx context.Context, farmID, categoryID string) (*admintools.Ref, error) {
	name, err := a.categoryName(ctx, farmID, categoryID)
	if err != nil || name == nil {
		return nil, err
	}
	return &admintools.Ref{ID: categoryID, Name: *name}, nil
}

// Post menulis pendapatan koreksi (source = system) lewat keuangan.PostCorrection, idempoten per SourceRef
// ("adjustment-<nomor>"). Pihak, kategori (bila tak eksplisit) dan alokasi kandang/produk diwarisi dari pendapatan sumber:
// nominal koreksi dibagi proporsional terhadap baris alokasi sumber (sisa pembulatan ke baris terbesar), sehingga
// Profitabilitas per kandang dan per produk ikut terkoreksi.
func (a *aexRevenue) Post(ctx context.Context, in admintools.RevenueCorrectionInput) (admintools.Ref, error) {
	q := a.d.Q(ctx)
	number := strings.TrimPrefix(in.SourceRef, "adjustment-")
	var srcID string
	if err := q.QueryRow(ctx, `SELECT source_id::text FROM adjustments WHERE farm_id = $1 AND number = $2 AND kind = 'revenue_correction'`,
		in.FarmID, number).Scan(&srcID); err != nil {
		return admintools.Ref{}, fmt.Errorf("adapters: adjustment %q tidak ditemukan: %w", number, err)
	}
	var party, category string
	if err := q.QueryRow(ctx, `SELECT party_name, category_name FROM revenues WHERE farm_id = $1 AND id = $2`, in.FarmID, srcID).Scan(&party, &category); err != nil {
		return admintools.Ref{}, fmt.Errorf("adapters: pendapatan sumber koreksi: %w", err)
	}
	if name, err := a.categoryName(ctx, in.FarmID, in.CategoryID); err != nil {
		return admintools.Ref{}, err
	} else if name != nil {
		category = *name
	}
	rows, err := q.Query(ctx, `SELECT coalesce(pen_id::text, ''), product_group, amount FROM revenue_lines WHERE farm_id = $1 AND revenue_id = $2 ORDER BY product_group, pen_id NULLS FIRST, id`, in.FarmID, srcID)
	if err != nil {
		return admintools.Ref{}, err
	}
	var lines []keuangan.RevenueLine
	var weights []int64
	for rows.Next() {
		var l keuangan.RevenueLine
		if err := rows.Scan(&l.PenID, &l.ProductGroup, &l.Amount); err != nil {
			rows.Close()
			return admintools.Ref{}, err
		}
		lines = append(lines, l)
		w := l.Amount
		if w < 0 {
			w = -w
		}
		weights = append(weights, w)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return admintools.Ref{}, err
	}
	if len(lines) == 0 { // pendapatan manual lama tanpa alokasi
		lines, weights = []keuangan.RevenueLine{{ProductGroup: "service"}}, []int64{1}
	}
	shares := aexSplit(in.AmountDelta, weights)
	var out []keuangan.RevenueLine
	for i, l := range lines {
		if shares[i] != 0 {
			out = append(out, keuangan.RevenueLine{PenID: l.PenID, ProductGroup: l.ProductGroup, Amount: shares[i]})
		}
	}
	rid, num, err := keuangan.PostCorrection(ctx, q, keuangan.CorrectionInput{FarmID: in.FarmID, SourceRef: in.SourceRef, Date: in.Date,
		PartyName: party, CategoryName: category, Description: in.Description, Lines: out})
	if err != nil {
		return admintools.Ref{}, err
	}
	return admintools.Ref{ID: rid, Name: num}, nil
}

// aexSplit membagi delta (bertanda) menurut bobot (≥ 0) dengan metode sisa terbesar; jumlah hasil == delta.
func aexSplit(delta int64, weights []int64) []int64 {
	out := make([]int64, len(weights))
	var total int64
	for _, w := range weights {
		total += w
	}
	if total == 0 {
		out[0] = delta
		return out
	}
	abs := delta
	sign := int64(1)
	if abs < 0 {
		abs, sign = -abs, -1
	}
	type rem struct {
		i int
		r *big.Int
	}
	rems := make([]rem, len(weights))
	var given int64
	for i, w := range weights {
		num := new(big.Int).Mul(big.NewInt(abs), big.NewInt(w))
		quo, r := new(big.Int).QuoRem(num, big.NewInt(total), new(big.Int))
		out[i] = quo.Int64()
		given += out[i]
		rems[i] = rem{i, r}
	}
	sort.SliceStable(rems, func(a, b int) bool { return rems[a].r.Cmp(rems[b].r) > 0 })
	for k := int64(0); k < abs-given; k++ {
		out[rems[int(k)%len(rems)].i]++
	}
	for i := range out {
		out[i] *= sign
	}
	return out
}
