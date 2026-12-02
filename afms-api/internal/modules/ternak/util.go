package ternak

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// --- normalisasi & format ----------------------------------------------------------

// NormEartag menormalkan eartag: tanpa spasi tepi, huruf besar.
func NormEartag(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// kgText memformat gram sebagai kg: "394", "38,5".
func kgText(g int64) string {
	v := math.Round(float64(g)/100) / 10
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	return strings.Replace(s, ".", ",", 1)
}

func outOfRangeMsg(g int64, eartag string, max int64) string {
	return fmt.Sprintf("Bobot %s kg untuk %s tidak wajar (batas: 0–%s kg). Periksa kembali input.", kgText(g), eartag, kgText(max))
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// dayNum = nomor hari sipil (zona-agnostik) untuk selisih hari.
func dayNum(t time.Time) int {
	y, m, d := t.Date()
	return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// dateOnly menormalkan ke tengah malam Jakarta pada tanggal sipil t.
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func dateStr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatDate(*t)
	return &s
}

func dateStrV(t time.Time) string { return httpx.FormatDate(t) }

func nilStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func i64p(v int64) *int64 { return &v }

// ageDays = hari berjalan sejak a sampai b.
func ageDays(a, b time.Time) int { return dayNum(b) - dayNum(a) }

// --- pembangun WHERE ----------------------------------------------------------------

// qb membangun klausa WHERE berparameter. "$#" dalam cond diganti "$n".
type qb struct {
	conds []string
	args  []any
}

func (b *qb) add(cond string, v ...any) {
	for _, x := range v {
		b.args = append(b.args, x)
		cond = strings.Replace(cond, "$#", "$"+strconv.Itoa(len(b.args)), 1)
	}
	b.conds = append(b.conds, cond)
}

func (b *qb) where() string {
	if len(b.conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(b.conds, " AND ")
}

func (b *qb) next(v any) string {
	b.args = append(b.args, v)
	return "$" + strconv.Itoa(len(b.args))
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// --- validator ----------------------------------------------------------------------

// vld mengumpulkan semua galat field sekaligus (apperr.Validation tidak membuka isinya).
type vld struct{ f []apperr.Field }

func (v *vld) add(field, code, msg string) {
	v.f = append(v.f, apperr.Field{Field: field, Code: code, Message: msg})
}
func (v *vld) check(ok bool, field, code, msg string) {
	if !ok {
		v.add(field, code, msg)
	}
}
func (v *vld) failed() bool { return len(v.f) > 0 }

// err membangun galat 422. Aturan kode utama:
//   - semua galat bercode out_of_range (satu field) → error.code out_of_range, pesan = pesan field;
//   - refAware dan semua galat bercode not_found → reference_not_found, pesan = pesan field pertama;
//   - selain itu validation_failed dengan banner msg.
func (v *vld) err(banner string, refAware bool) error {
	if !v.failed() {
		return nil
	}
	allCode := func(c string) bool {
		for _, f := range v.f {
			if f.Code != c {
				return false
			}
		}
		return true
	}
	switch {
	case allCode(apperr.FieldOutOfRange) && len(v.f) == 1:
		return apperr.Unprocessable(apperr.CodeOutOfRange, v.f[0].Message, v.f...)
	case refAware && allCode(apperr.FieldNotFound):
		return apperr.Unprocessable(apperr.CodeReferenceNotFound, v.f[0].Message, v.f...)
	}
	return apperr.Unprocessable(apperr.CodeValidationFailed, banner, v.f...)
}

const bannerInvalid = "Ada isian yang belum benar."

// --- parameter query -----------------------------------------------------------------

func badParam(name string) error { return apperr.BadRequest("Parameter " + name + " tidak valid.") }

// qID membaca parameter UUID opsional.
func qID(r *http.Request, name string) (string, error) {
	s := r.URL.Query().Get(name)
	if s == "" {
		return "", nil
	}
	if !id.Valid(s) {
		return "", badParam(name)
	}
	return strings.ToLower(s), nil
}

func qBool(r *http.Request, name string) (*bool, error) {
	s := r.URL.Query().Get(name)
	if s == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		return nil, badParam(name)
	}
	return &b, nil
}

// qEnums membaca parameter enum berkoma dan memvalidasinya.
func qEnums(r *http.Request, name string, allowed map[string]bool) ([]string, error) {
	s := r.URL.Query().Get(name)
	if s == "" {
		return nil, nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if !allowed[p] {
			return nil, badParam(name)
		}
		out = append(out, p)
	}
	return out, nil
}

// qEnum membaca satu enum opsional.
func qEnum(r *http.Request, name string, allowed map[string]bool) (string, error) {
	s := r.URL.Query().Get(name)
	if s != "" && !allowed[s] {
		return "", badParam(name)
	}
	return s, nil
}

// pageParams adalah limit + kursor offset (kursor opak {"o":n}).
type pageParams struct{ Limit, Offset int }

type offsetCursor struct {
	O int `json:"o"`
}

func parsePage(r *http.Request, def, max int) (pageParams, error) {
	p := pageParams{Limit: def}
	if s := r.URL.Query().Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > max {
			return p, apperr.BadRequest(fmt.Sprintf("Parameter limit harus 1–%d.", max))
		}
		p.Limit = n
	}
	var c offsetCursor
	if err := httpx.DecodeCursor(r.URL.Query().Get("cursor"), &c); err != nil {
		return p, err
	}
	if c.O < 0 {
		return p, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	p.Offset = c.O
	return p, nil
}

// pageOf membangun blok page dari jumlah baris yang dikembalikan.
func pageOf(p pageParams, got, total int) httpx.Page {
	pg := httpx.Page{Total: total}
	if got == p.Limit && p.Offset+got < total {
		next := httpx.EncodeCursor(offsetCursor{O: p.Offset + got})
		pg.NextCursor, pg.HasMore = &next, true
	}
	return pg
}

// periodRange membaca period/from/to. Tanpa period dan tanpa from/to memakai defPeriod ("" = tanpa batas).
func periodRange(r *http.Request, now time.Time, defPeriod string) (from, to time.Time, err error) {
	q := r.URL.Query()
	if q.Get("period") == "" && defPeriod != "" {
		q.Set("period", defPeriod)
		r.URL.RawQuery = q.Encode()
	}
	lq, err := httpx.ParseList(r, now)
	if err != nil {
		return from, to, err
	}
	return lq.From, lq.To, nil
}

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai (PATCH parsial).
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// present = dikirim dengan nilai (bukan null, bukan kosong untuk string).
func (o Opt[T]) present() bool { return o.Set && !o.Null }

func validID(s string) bool { return id.Valid(s) }

func parseDay(s string) (time.Time, error) { return httpx.ParseDate(strings.TrimSpace(s)) }
