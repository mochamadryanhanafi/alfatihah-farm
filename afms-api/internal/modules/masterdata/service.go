package masterdata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Record adalah satu baris dataset (objek datar: bidang umum + field khusus).
type Record map[string]any

// Service menjalankan aturan Master Data. Semua query berlingkup farm (atau keanggotaan, untuk `farms`).
type Service struct{ d *db.DB }

func NewService(d *db.DB) *Service { return &Service{d: d} }

type hooks struct {
	// validate dipanggil setelah semua field lolos pemeriksaan tipe. Boleh menambah galat field (sc.v) dan
	// mengembalikan galat bisnis (409 …). sc.extra = kolom tambahan yang harus ikut ditulis.
	validate func(sc *saveCtx) error
	// after dipanggil setelah baris tertulis (efek lanjutan di tabel milik dataset yang sama).
	after func(sc *saveCtx) error
	// warnings dipanggil setelah PATCH.
	warnings func(ctx context.Context, q db.Querier, farmID string) ([]httpx.Warning, error)
}

// saveCtx membawa keadaan satu penulisan ke hook dataset.
type saveCtx struct {
	ctx    context.Context
	q      db.Querier
	ds     *Dataset
	farmID string
	create bool
	rowID  string
	old    Record         // nilai tersimpan (nil saat buat)
	in     map[string]any // nilai yang dikirim (bertipe); nil = dikosongkan
	fin    map[string]any // old ditimpa in
	v      *apperr.Validation
	extra  map[string]any // kolom tambahan → nilai
}

func (sc *saveCtx) has(key string) bool { _, ok := sc.in[key]; return ok }

func (sc *saveCtx) str(key string) string {
	v, ok := sc.fin[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func (sc *saveCtx) num(key string) (int64, bool) {
	v, ok := sc.fin[key]
	if !ok || v == nil {
		return 0, false
	}
	switch n := v.(type) {
	case int64:
		return n, true
	case json.Number:
		x, err := n.Int64()
		return x, err == nil
	}
	return 0, false
}

func (sc *saveCtx) boolean(key string) bool {
	b, _ := sc.fin[key].(bool)
	return b
}

// changed melaporkan apakah field dikirim DAN berbeda dari nilai tersimpan.
func (sc *saveCtx) changed(key string) bool {
	nv, ok := sc.in[key]
	if !ok {
		return false
	}
	if sc.old == nil {
		return true
	}
	return !equalVal(sc.old[key], nv)
}

func equalVal(a, b any) bool { return fmt.Sprint(a) == fmt.Sprint(b) }

// ---------------------------------------------------------------------------------------------
// Akses
// ---------------------------------------------------------------------------------------------

func (s *Service) dataset(key string) (*Dataset, error) {
	ds := find(key)
	if ds == nil {
		return nil, apperr.NotFound()
	}
	return ds, nil
}

func canWrite(p *auth.Principal, ds *Dataset) bool {
	return p.Can(PermManage) && (ds.WritePerm == PermManage || p.Can(ds.WritePerm))
}

// MoneyVisible: field uang master dikirim bila finance.view ATAU master.manage (WA-8). ABK tak punya keduanya.
func MoneyVisible(p *auth.Principal) bool { return p.Can(permFinance) || p.Can(PermManage) }

// ---------------------------------------------------------------------------------------------
// SQL
// ---------------------------------------------------------------------------------------------

type qb struct{ args []any }

func (b *qb) arg(v any) string {
	b.args = append(b.args, v)
	return "$" + strconv.Itoa(len(b.args))
}

func quote(col string) string { return `"` + col + `"` }

func fieldExpr(f Field) string {
	e := f.Sel
	if e == "" {
		e = "t." + quote(f.col())
	}
	if f.Type == TTime {
		e = `to_char(` + e + `, 'HH24:MI')`
	}
	return e
}

func nameExpr(ds *Dataset) string {
	if ds.NameExpr != "" {
		return ds.NameExpr
	}
	return "t.name"
}

// rowExpr membangun ekspresi jsonb satu baris (alias tabel t).
func rowExpr(ds *Dataset) string {
	var pairs []string
	add := func(k, e string) { pairs = append(pairs, "'"+k+"', "+e) }
	add("id", "t.id")
	add("code", "t.code")
	add("name", nameExpr(ds))
	add("is_active", "t.is_active")
	add("usage_count", "("+ds.Usage+")")
	add("created_at", "t.created_at")
	add("updated_at", "t.updated_at")
	add("version", "t.version")
	if ds.SystemExpr != "" {
		add("_system", "("+ds.SystemExpr+")")
	} else {
		add("_system", "false")
	}
	for _, f := range ds.Fields {
		if f.Key == "code" {
			continue
		}
		add(f.Key, fieldExpr(f))
		if f.Type == TRef {
			add(strings.TrimSuffix(f.Key, "_id"),
				`(SELECT jsonb_build_object('id', r.id, 'name', r.name) FROM `+refTable[f.Ref]+` r WHERE r.id = t.`+quote(f.col())+`)`)
		}
	}
	return "jsonb_build_object(" + strings.Join(pairs, ", ") + ")::text"
}

func decodeRow(txt string) (Record, error) {
	dec := json.NewDecoder(strings.NewReader(txt))
	dec.UseNumber()
	var r Record
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	return r, nil
}

// scope menambahkan kondisi lingkup (farm, atau keanggotaan untuk `farms`).
func scope(ds *Dataset, p *auth.Principal, b *qb) string {
	if ds.Scope == "organization" {
		return "t.id IN (SELECT m.farm_id FROM farm_members m WHERE m.user_id = " + b.arg(p.UserID) + " AND m.is_active)"
	}
	return "t.farm_id = " + b.arg(p.FarmID)
}

func (s *Service) loadRow(ctx context.Context, q db.Querier, ds *Dataset, p *auth.Principal, rowID string, lock, bypassScope bool) (Record, error) {
	if !id.Valid(rowID) {
		return nil, apperr.NotFound()
	}
	b := &qb{}
	where := "t.id = " + b.arg(rowID)
	if !bypassScope {
		where += " AND " + scope(ds, p, b)
	} else if ds.Scope != "organization" {
		where += " AND t.farm_id = " + b.arg(p.FarmID)
	}
	sql := "SELECT " + rowExpr(ds) + " FROM " + ds.Table + " t WHERE " + where
	if lock {
		sql += " FOR UPDATE OF t"
	}
	var txt string
	if err := q.QueryRow(ctx, sql, b.args...).Scan(&txt); err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	r, err := decodeRow(txt)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return r, nil
}

// ---------------------------------------------------------------------------------------------
// Baca
// ---------------------------------------------------------------------------------------------

// DatasetInfo = Dataset §5.7 (+ field skema).
type DatasetInfo struct {
	DS    *Dataset
	Count int
}

// ListDatasets mengembalikan katalog beserta jumlah baris (termasuk nonaktif).
func (s *Service) ListDatasets(ctx context.Context, p *auth.Principal) ([]DatasetInfo, error) {
	var out []DatasetInfo
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		for _, ds := range catalog {
			b := &qb{}
			var n int
			if err := q.QueryRow(ctx, "SELECT count(*) FROM "+ds.Table+" t WHERE "+scope(ds, p, b), b.args...).Scan(&n); err != nil {
				return err
			}
			if ds.Scope == "organization" && n == 0 {
				continue // tanpa keanggotaan → tak boleh dibaca
			}
			out = append(out, DatasetInfo{DS: ds, Count: n})
		}
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

// ListQuery adalah parameter daftar yang sudah divalidasi handler.
type ListQuery struct {
	Q         string
	ActiveSet bool
	Active    bool
	Sort      string // name | code | -updated_at
	Filters   map[string]string
	Limit     int
	Offset    int
}

// Summary = ringkasan seluruh dataset.
type Summary struct {
	ActiveCount   int `json:"active_count"`
	InactiveCount int `json:"inactive_count"`
}

// List mengembalikan baris (limit+1 dibaca untuk mendeteksi halaman berikut), total terfilter, dan ringkasan.
func (s *Service) List(ctx context.Context, p *auth.Principal, key string, lq ListQuery) (rows []Record, hasMore bool, total int, sum Summary, ds *Dataset, err error) {
	if ds, err = s.dataset(key); err != nil {
		return
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		b := &qb{}
		conds := []string{scope(ds, p, b)}
		base := strings.Join(conds, " AND ")
		if err := q.QueryRow(ctx, "SELECT count(*) FILTER (WHERE t.is_active), count(*) FILTER (WHERE NOT t.is_active) FROM "+ds.Table+" t WHERE "+base, b.args...).
			Scan(&sum.ActiveCount, &sum.InactiveCount); err != nil {
			return err
		}
		if lq.Q != "" {
			a := b.arg(likeEscape(lq.Q))
			conds = append(conds, "(t.name ILIKE '%' || "+a+" || '%' ESCAPE '\\' OR t.code ILIKE '%' || "+a+" || '%' ESCAPE '\\')")
		}
		if lq.ActiveSet {
			conds = append(conds, "t.is_active = "+b.arg(lq.Active))
		}
		for _, f := range ds.Filters {
			if v, ok := lq.Filters[f.Key]; ok {
				conds = append(conds, "t."+quote(f.Col)+" = "+b.arg(v))
			}
		}
		where := strings.Join(conds, " AND ")
		if err := q.QueryRow(ctx, "SELECT count(*) FROM "+ds.Table+" t WHERE "+where, b.args...).Scan(&total); err != nil {
			return err
		}
		order := "lower(t.name), t.id"
		switch lq.Sort {
		case "code":
			order = "t.code NULLS LAST, lower(t.name), t.id"
		case "-updated_at":
			order = "t.updated_at DESC, t.id"
		}
		lim, off := b.arg(lq.Limit+1), b.arg(lq.Offset)
		rs, err := q.Query(ctx, "SELECT "+rowExpr(ds)+" FROM "+ds.Table+" t WHERE "+where+" ORDER BY "+order+" LIMIT "+lim+" OFFSET "+off, b.args...)
		if err != nil {
			return err
		}
		defer rs.Close()
		for rs.Next() {
			var txt string
			if err := rs.Scan(&txt); err != nil {
				return err
			}
			r, err := decodeRow(txt)
			if err != nil {
				return err
			}
			rows = append(rows, r)
		}
		return rs.Err()
	})
	if err != nil {
		return nil, false, 0, Summary{}, ds, apperr.From(err)
	}
	if len(rows) > lq.Limit {
		rows, hasMore = rows[:lq.Limit], true
	}
	return
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Get mengembalikan satu baris.
func (s *Service) Get(ctx context.Context, p *auth.Principal, key, rowID string) (Record, *Dataset, error) {
	ds, err := s.dataset(key)
	if err != nil {
		return nil, nil, err
	}
	r, err := s.loadRow(ctx, s.d.Q(ctx), ds, p, rowID, false, false)
	return r, ds, err
}

// ---------------------------------------------------------------------------------------------
// Tulis
// ---------------------------------------------------------------------------------------------

func lockWrite(ctx context.Context, q db.Querier, ds *Dataset, farmID string) error {
	scopeKey := farmID
	if ds.Scope == "organization" {
		scopeKey = "org"
	}
	_, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "masterdata:"+ds.lockKey()+":"+scopeKey)
	return err
}

type fieldMsg struct{ code, msg string }

func msgRequired(label string) fieldMsg {
	return fieldMsg{apperr.FieldRequired, label + " wajib diisi."}
}
func msgInvalid(label string) fieldMsg { return fieldMsg{apperr.FieldInvalid, label + " tidak valid."} }

const (
	implicitMaxInt   = 2147483647
	implicitMaxMoney = 1_000_000_000_000 // Rp 1 triliun
	implicitMaxGram  = 1_000_000_000_000 // 1.000.000 ton
)

func rangeMsg(label string, min, max *int64) string {
	switch {
	case min != nil && max != nil:
		return fmt.Sprintf("%s di luar batas (%d–%d).", label, *min, *max)
	case min != nil:
		return fmt.Sprintf("%s di luar batas (minimal %d).", label, *min)
	case max != nil:
		return fmt.Sprintf("%s di luar batas (maksimal %d).", label, *max)
	}
	return label + " tidak valid."
}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

// parseField memeriksa satu field. Mengembalikan (nilai bertipe | nil, ok). ok=false = galat sudah dicatat.
func (sc *saveCtx) parseField(f Field, raw json.RawMessage) (any, bool) {
	fail := func(m fieldMsg) (any, bool) { sc.v.Add(f.Key, m.code, m.msg); return nil, false }
	if isNull(raw) {
		if f.Required {
			return fail(msgRequired(f.Label))
		}
		return nil, true
	}
	switch f.Type {
	case TString, TText:
		var str string
		if err := json.Unmarshal(raw, &str); err != nil {
			return fail(msgInvalid(f.Label))
		}
		str = strings.TrimSpace(str)
		if str == "" {
			if f.Required {
				return fail(msgRequired(f.Label))
			}
			return nil, true
		}
		if f.MaxLen != nil && utf8.RuneCountInString(str) > *f.MaxLen {
			return fail(fieldMsg{apperr.FieldTooLong, fmt.Sprintf("%s maksimal %d karakter.", f.Label, *f.MaxLen)})
		}
		return str, true
	case TInteger, TGram, TMoney:
		if len(bytes.TrimSpace(raw)) > 0 && bytes.TrimSpace(raw)[0] == '"' {
			return fail(msgInvalid(f.Label))
		}
		var n json.Number
		if err := json.Unmarshal(raw, &n); err != nil {
			return fail(msgInvalid(f.Label))
		}
		v, err := n.Int64()
		if err != nil {
			return fail(msgInvalid(f.Label))
		}
		min, max := f.Min, f.Max
		if min == nil && f.Type != TInteger {
			z := int64(0)
			min = &z // uang & bobot tidak boleh negatif
		}
		hardMax := int64(implicitMaxInt)
		switch f.Type {
		case TMoney:
			hardMax = implicitMaxMoney
		case TGram:
			hardMax = implicitMaxGram
		}
		if (min != nil && v < *min) || (max != nil && v > *max) {
			return fail(fieldMsg{apperr.FieldOutOfRange, rangeMsg(f.Label, min, max)})
		}
		if v > hardMax {
			return fail(fieldMsg{apperr.FieldOutOfRange, rangeMsg(f.Label, nil, &hardMax)})
		}
		return v, true
	case TBoolean:
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return fail(msgInvalid(f.Label))
		}
		return b, true
	case TEnum:
		var str string
		if err := json.Unmarshal(raw, &str); err != nil {
			return fail(msgInvalid(f.Label))
		}
		for _, e := range f.Enum {
			if e == str {
				return str, true
			}
		}
		if str == "" && f.Required {
			return fail(msgRequired(f.Label))
		}
		return fail(msgInvalid(f.Label))
	case TTime:
		var str string
		if err := json.Unmarshal(raw, &str); err != nil || !timeRe.MatchString(strings.TrimSpace(str)) {
			return fail(msgInvalid(f.Label))
		}
		return strings.TrimSpace(str), true
	case TRef:
		var str string
		if err := json.Unmarshal(raw, &str); err != nil {
			return fail(msgInvalid(f.Label))
		}
		str = strings.TrimSpace(str)
		if str == "" {
			if f.Required {
				return fail(msgRequired(f.Label))
			}
			return nil, true
		}
		ok := false
		if id.Valid(str) {
			var one int
			err := sc.q.QueryRow(sc.ctx, `SELECT 1 FROM `+refTable[f.Ref]+` WHERE farm_id = $1 AND id = $2`, sc.farmID, str).Scan(&one)
			ok = err == nil
		}
		if !ok {
			return fail(fieldMsg{apperr.FieldNotFound, f.Label + " tidak ditemukan."})
		}
		return str, true
	}
	return fail(msgInvalid(f.Label))
}

// parseBody memeriksa seluruh body dan mengisi sc.in. Field tak dikenal → 400.
func (sc *saveCtx) parseBody(body map[string]json.RawMessage) error {
	ds := sc.ds
	allowed := map[string]bool{"name": true, "is_active": true, "version": true}
	if !ds.CodeLocked {
		allowed["code"] = true
	}
	for _, f := range ds.Fields {
		if !f.ReadOnly {
			allowed[f.Key] = true
		}
	}
	for k := range body {
		if !allowed[k] {
			return apperr.BadRequest(fmt.Sprintf("Field %q tidak dikenal atau tidak dapat diubah.", k))
		}
	}
	sc.in = map[string]any{}
	if raw, ok := body["name"]; ok {
		var str string
		if isNull(raw) || json.Unmarshal(raw, &str) != nil && !isNull(raw) {
			if isNull(raw) {
				sc.v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
			} else {
				sc.v.Add("name", apperr.FieldInvalid, "Nama tidak valid.")
			}
		} else if str = strings.TrimSpace(str); str == "" {
			sc.v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
		} else if utf8.RuneCountInString(str) > ds.nameMax() {
			sc.v.Add("name", apperr.FieldTooLong, fmt.Sprintf("Nama maksimal %d karakter.", ds.nameMax()))
		} else {
			sc.in["name"] = str
		}
	} else if sc.create {
		sc.v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
	}
	if raw, ok := body["code"]; ok {
		var str string
		switch {
		case isNull(raw):
		case json.Unmarshal(raw, &str) != nil:
			sc.v.Add("code", apperr.FieldInvalid, "Kode tidak valid.")
		default:
			str = normCode(str)
			switch {
			case str == "":
			case utf8.RuneCountInString(str) > 20:
				sc.v.Add("code", apperr.FieldTooLong, "Kode maksimal 20 karakter.")
			case !codeRe.MatchString(str):
				sc.v.Add("code", apperr.FieldInvalid, "Kode tidak valid.")
			default:
				sc.in["code"] = str
			}
		}
	}
	if raw, ok := body["is_active"]; ok {
		var bv bool
		if err := json.Unmarshal(raw, &bv); err != nil {
			sc.v.Add("is_active", apperr.FieldInvalid, "Status tidak valid.")
		} else {
			sc.in["is_active"] = bv
		}
	}
	for _, f := range ds.Fields {
		if f.ReadOnly {
			continue
		}
		raw, present := body[f.Key]
		if !present {
			if sc.create && f.Required {
				sc.v.Add(f.Key, apperr.FieldRequired, f.Label+" wajib diisi.")
			}
			continue
		}
		if val, ok := sc.parseField(f, raw); ok {
			sc.in[f.Key] = val
		}
	}
	return nil
}

func (s *Service) nextCode(ctx context.Context, q db.Querier, ds *Dataset, farmID string) (string, error) {
	sep := "-?"
	if ds.CodeNoDash {
		sep = ""
	}
	re := "^" + ds.CodePrefix + sep + "([0-9]+)$"
	var n int
	var err error
	if ds.Scope == "organization" {
		err = q.QueryRow(ctx, `SELECT COALESCE(max(substring(code from $1)::int), 0) + 1 FROM `+ds.Table+` WHERE code ~ $1`, re).Scan(&n)
	} else {
		err = q.QueryRow(ctx, `SELECT COALESCE(max(substring(code from $2)::int), 0) + 1 FROM `+ds.Table+` WHERE farm_id = $1 AND code ~ $2`, farmID, re).Scan(&n)
	}
	if err != nil {
		return "", err
	}
	if ds.CodeNoDash {
		return fmt.Sprintf("%s%d", ds.CodePrefix, n), nil
	}
	return fmt.Sprintf("%s-%03d", ds.CodePrefix, n), nil
}

func dupErr(field, msg string) *apperr.Error {
	e := apperr.Duplicate(msg)
	e.Fields = []apperr.Field{{Field: field, Code: apperr.FieldDuplicate, Message: msg}}
	return e
}

// checkUnique memeriksa keunikan code dan name (tanpa peka huruf) terhadap baris lain.
func (s *Service) checkUnique(sc *saveCtx) error {
	ds := sc.ds
	farmCond, args := "", []any{}
	next := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
	if ds.Scope != "organization" {
		farmCond = "farm_id = " + next(sc.farmID) + " AND "
	}
	self := ""
	if sc.rowID != "" {
		self = " AND id <> " + next(sc.rowID)
	}
	exists := func(cond string, extra ...any) (bool, error) {
		a := append(append([]any{}, args...), extra...)
		var one int
		err := sc.q.QueryRow(sc.ctx, `SELECT 1 FROM `+ds.Table+` WHERE `+farmCond+cond+self+` LIMIT 1`, a...).Scan(&one)
		if err != nil {
			if db.IsNoRows(err) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
	n0 := len(args)
	// code
	if code, _ := sc.fin["code"].(string); code != "" && !ds.CodeLocked && (sc.create || sc.changed("code")) {
		ph := "$" + strconv.Itoa(n0+1)
		if dup, err := exists("code = "+ph, code); err != nil {
			return apperr.Internal(err)
		} else if dup {
			return dupErr("code", "Kode sudah dipakai.")
		}
	}
	// name
	nameChanged := sc.create || sc.changed("name")
	if ds.NameScope != "" {
		nameChanged = nameChanged || sc.changed(ds.NameScope)
	}
	if name := sc.str("name"); name != "" && nameChanged {
		ph := "$" + strconv.Itoa(n0+1)
		cond := "lower(name) = lower(" + ph + ")"
		extra := []any{name}
		if ds.NameScope != "" {
			f, _ := ds.field(ds.NameScope)
			extra = append(extra, sc.str(ds.NameScope))
			cond += " AND " + quote(f.col()) + " = $" + strconv.Itoa(n0+2)
		}
		if dup, err := exists(cond, extra...); err != nil {
			return apperr.Internal(err)
		} else if dup {
			return dupErr("name", "Nama sudah dipakai.")
		}
	}
	return nil
}

func jsonVal(v any) any {
	if n, ok := v.(json.Number); ok {
		if i, err := n.Int64(); err == nil {
			return i
		}
	}
	return v
}

// columnValue menyiapkan nilai kolom + ekspresi placeholder bertipe.
func placeholder(b *qb, f *Field, v any) string {
	if f != nil {
		switch f.Type {
		case TTime:
			return b.arg(v) + "::text::time"
		}
		if f.NullZero && v == nil {
			return b.arg(int64(0))
		}
	}
	return b.arg(v)
}

// Create — POST /v1/master-data/{dataset}.
func (s *Service) Create(ctx context.Context, p *auth.Principal, key string, body map[string]json.RawMessage) (Record, *Dataset, error) {
	ds, err := s.dataset(key)
	if err != nil {
		return nil, nil, err
	}
	if !canWrite(p, ds) {
		return nil, ds, apperr.Forbidden()
	}
	if !ds.CanCreate {
		return nil, ds, systemProtected("Data ini tidak dapat ditambah.")
	}
	q := s.d.Q(ctx)
	if err := lockWrite(ctx, q, ds, p.FarmID); err != nil {
		return nil, ds, apperr.Internal(err)
	}
	sc := &saveCtx{ctx: ctx, q: q, ds: ds, farmID: p.FarmID, create: true, v: &apperr.Validation{}, extra: map[string]any{}}
	if err := sc.parseBody(body); err != nil {
		return nil, ds, err
	}
	sc.fin = map[string]any{"is_active": true}
	for k, v := range sc.in {
		sc.fin[k] = v
	}
	if err := sc.v.Err(); err != nil {
		return nil, ds, err
	}
	if ds.hooks.validate != nil {
		if err := ds.hooks.validate(sc); err != nil {
			return nil, ds, err
		}
		if err := sc.v.Err(); err != nil {
			return nil, ds, err
		}
	}
	if code, _ := sc.in["code"].(string); code == "" && !ds.CodeLocked {
		c, err := s.nextCode(ctx, q, ds, p.FarmID)
		if err != nil {
			return nil, ds, apperr.Internal(err)
		}
		sc.in["code"], sc.fin["code"] = c, c
	}
	if err := s.checkUnique(sc); err != nil {
		return nil, ds, err
	}

	sc.rowID = id.New()
	b := &qb{}
	cols := []string{"id"}
	vals := []string{b.arg(sc.rowID)}
	if ds.Scope != "organization" {
		cols, vals = append(cols, "farm_id"), append(vals, b.arg(p.FarmID))
	}
	put := func(col string, f *Field, v any) {
		cols = append(cols, quote(col))
		vals = append(vals, placeholder(b, f, v))
	}
	if !ds.CodeLocked {
		put("code", nil, sc.in["code"])
	}
	put("name", nil, sc.in["name"])
	if v, ok := sc.in["is_active"]; ok {
		put("is_active", nil, v)
	}
	for _, f := range ds.Fields {
		if v, ok := sc.in[f.Key]; ok && !f.ReadOnly {
			f := f
			put(f.col(), &f, v)
		}
	}
	for col, v := range ds.InsertExtra {
		put(col, nil, v)
	}
	for col, v := range sc.extra {
		put(col, nil, v)
	}
	if _, err := q.Exec(ctx, `INSERT INTO `+ds.Table+` (`+strings.Join(cols, ", ")+`) VALUES (`+strings.Join(vals, ", ")+`)`, b.args...); err != nil {
		if db.IsUnique(err, "") {
			return nil, ds, dupErr("name", "Nama sudah dipakai.")
		}
		return nil, ds, apperr.Internal(err)
	}
	if ds.hooks.after != nil {
		if err := ds.hooks.after(sc); err != nil {
			return nil, ds, err
		}
	}
	changes := map[string]any{}
	for k, v := range sc.in {
		changes[k] = map[string]any{"old": nil, "new": v}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "master_data.create", EntityType: ds.Key, EntityID: sc.rowID, Changes: changes}); err != nil {
		return nil, ds, apperr.Internal(err)
	}
	r, err := s.loadRow(ctx, q, ds, p, sc.rowID, false, true)
	return r, ds, err
}

func systemProtected(msg string) *apperr.Error {
	return &apperr.Error{Status: 409, Code: "system_protected", Message: msg}
}

func inUse(msg string) *apperr.Error {
	return &apperr.Error{Status: 409, Code: "in_use", Message: msg}
}

const msgSystemRow = "Data bawaan sistem tidak dapat diubah atau dihapus."

// Update — PATCH /v1/master-data/{dataset}/{id}.
func (s *Service) Update(ctx context.Context, p *auth.Principal, key, rowID string, version int, body map[string]json.RawMessage) (Record, *Dataset, []httpx.Warning, error) {
	ds, err := s.dataset(key)
	if err != nil {
		return nil, nil, nil, err
	}
	if !canWrite(p, ds) {
		return nil, ds, nil, apperr.Forbidden()
	}
	q := s.d.Q(ctx)
	if err := lockWrite(ctx, q, ds, p.FarmID); err != nil {
		return nil, ds, nil, apperr.Internal(err)
	}
	old, err := s.loadRow(ctx, q, ds, p, rowID, true, false)
	if err != nil {
		return nil, ds, nil, err
	}
	if v, _ := jsonVal(old["version"]).(int64); int(v) != version {
		return nil, ds, nil, apperr.StaleVersion()
	}
	sc := &saveCtx{ctx: ctx, q: q, ds: ds, farmID: p.FarmID, rowID: rowID, old: old, v: &apperr.Validation{}, extra: map[string]any{}}
	if err := sc.parseBody(body); err != nil {
		return nil, ds, nil, err
	}
	sc.fin = map[string]any{}
	for k, v := range old {
		sc.fin[k] = jsonVal(v)
	}
	for k, v := range sc.in {
		sc.fin[k] = v
	}
	if err := sc.v.Err(); err != nil {
		return nil, ds, nil, err
	}
	if sys, _ := old["_system"].(bool); sys {
		for _, k := range ds.SystemLocks {
			if sc.changed(k) {
				return nil, ds, nil, systemProtected(msgSystemRow)
			}
		}
	}
	if ds.hooks.validate != nil {
		if err := ds.hooks.validate(sc); err != nil {
			return nil, ds, nil, err
		}
		if err := sc.v.Err(); err != nil {
			return nil, ds, nil, err
		}
	}
	if err := s.checkUnique(sc); err != nil {
		return nil, ds, nil, err
	}

	// Kolom yang benar-benar berubah.
	b := &qb{}
	var sets []string
	changes := map[string]any{}
	setCol := func(col string, f *Field, v any) { sets = append(sets, quote(col)+" = "+placeholder(b, f, v)) }
	if sc.changed("code") && !ds.CodeLocked {
		if v, _ := sc.in["code"].(string); v != "" {
			setCol("code", nil, v)
			changes["code"] = map[string]any{"old": old["code"], "new": v}
		}
	}
	for _, k := range []string{"name", "is_active"} {
		if sc.changed(k) {
			setCol(k, nil, sc.in[k])
			changes[k] = map[string]any{"old": old[k], "new": sc.in[k]}
		}
	}
	for _, f := range ds.Fields {
		if f.ReadOnly || !sc.changed(f.Key) {
			continue
		}
		f := f
		setCol(f.col(), &f, sc.in[f.Key])
		changes[f.Key] = map[string]any{"old": old[f.Key], "new": sc.in[f.Key]}
	}
	for col, v := range sc.extra {
		if len(changes) > 0 || col != "" {
			setCol(col, nil, v)
		}
	}
	if len(changes) == 0 && len(sc.extra) == 0 {
		return s.respondUpdate(ctx, q, ds, p, rowID)
	}
	sets = append(sets, "version = version + 1", "updated_at = now()")
	where := "id = " + b.arg(rowID) + " AND version = " + b.arg(version)
	if ds.Scope != "organization" {
		where += " AND farm_id = " + b.arg(p.FarmID)
	}
	tag, err := q.Exec(ctx, `UPDATE `+ds.Table+` SET `+strings.Join(sets, ", ")+` WHERE `+where, b.args...)
	if err != nil {
		if db.IsUnique(err, "") {
			return nil, ds, nil, dupErr("name", "Nama sudah dipakai.")
		}
		return nil, ds, nil, apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ds, nil, apperr.StaleVersion()
	}
	if ds.hooks.after != nil {
		if err := ds.hooks.after(sc); err != nil {
			return nil, ds, nil, err
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "master_data.update", EntityType: ds.Key, EntityID: rowID, Changes: changes}); err != nil {
		return nil, ds, nil, apperr.Internal(err)
	}
	return s.respondUpdate(ctx, q, ds, p, rowID)
}

func (s *Service) respondUpdate(ctx context.Context, q db.Querier, ds *Dataset, p *auth.Principal, rowID string) (Record, *Dataset, []httpx.Warning, error) {
	r, err := s.loadRow(ctx, q, ds, p, rowID, false, false)
	if err != nil {
		return nil, ds, nil, err
	}
	var warns []httpx.Warning
	if ds.hooks.warnings != nil {
		if warns, err = ds.hooks.warnings(ctx, q, p.FarmID); err != nil {
			return nil, ds, nil, apperr.Internal(err)
		}
	}
	return r, ds, warns, nil
}

// Delete — DELETE /v1/master-data/{dataset}/{id}.
func (s *Service) Delete(ctx context.Context, p *auth.Principal, key, rowID string, version *int) error {
	ds, err := s.dataset(key)
	if err != nil {
		return err
	}
	if !canWrite(p, ds) {
		return apperr.Forbidden()
	}
	q := s.d.Q(ctx)
	if err := lockWrite(ctx, q, ds, p.FarmID); err != nil {
		return apperr.Internal(err)
	}
	old, err := s.loadRow(ctx, q, ds, p, rowID, true, false)
	if err != nil {
		return err
	}
	if !ds.CanDelete {
		return systemProtected(msgSystemRow)
	}
	if sys, _ := old["_system"].(bool); sys {
		return systemProtected(msgSystemRow)
	}
	if version != nil {
		if v, _ := jsonVal(old["version"]).(int64); int(v) != *version {
			return apperr.StaleVersion()
		}
	}
	if n, _ := jsonVal(old["usage_count"]).(int64); n > 0 {
		return inUse(fmt.Sprintf("Data dipakai oleh %d data lain. Nonaktifkan saja, jangan dihapus.", n))
	}
	where := "id = $1"
	args := []any{rowID}
	if ds.Scope != "organization" {
		where += " AND farm_id = $2"
		args = append(args, p.FarmID)
	}
	if _, err := q.Exec(ctx, `DELETE FROM `+ds.Table+` WHERE `+where, args...); err != nil {
		if db.IsForeignKey(err, "") {
			return inUse("Data dipakai oleh data lain. Nonaktifkan saja, jangan dihapus.")
		}
		return apperr.Internal(err)
	}
	changes := map[string]any{"name": map[string]any{"old": old["name"], "new": nil}}
	if err := audit.Write(ctx, q, audit.Entry{Action: "master_data.delete", EntityType: ds.Key, EntityID: rowID, Changes: changes}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// stamp memformat waktu ke RFC3339 zona Asia/Jakarta.
func stamp(v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999-07:00", "2006-01-02T15:04:05.999999-07"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.In(httpx.Jakarta).Format(time.RFC3339)
		}
	}
	return s
}
