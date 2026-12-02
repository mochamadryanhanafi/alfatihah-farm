package laporan

import "math"

// Nada (tone) baku.
const (
	toneNeutral = "neutral"
	toneInfo    = "info"
	toneSuccess = "success"
	toneWarning = "warning"
	toneDanger  = "danger"
)

func col(key, label, typ string, w int) Column {
	return Column{Key: key, Label: label, Type: typ, Width: w}
}

func money(key, label string, w int) Column {
	return Column{Key: key, Label: label, Type: TMoney, Width: w, Money: true}
}

func statusCol(key, label string, w int, opts ...Option) Column {
	return Column{Key: key, Label: label, Type: TStatus, Width: w, Options: opts}
}

func opt(v, l, tone string) Option { return Option{Value: v, Label: l, Tone: tone} }

func fopt(v, l string) FilterOption { return FilterOption{Value: v, Label: l} }

func lookupF(key, label, lookup string) FilterDef {
	return FilterDef{Key: key, Label: label, Type: "lookup", Lookup: lookup}
}

func selectF(key, label string, opts ...FilterOption) FilterDef {
	return FilterDef{Key: key, Label: label, Type: "select", Options: opts}
}

func boolF(key, label string) FilterDef { return FilterDef{Key: key, Label: label, Type: "boolean"} }

func sp(s string) *string { return &s }

// dr = klausa rentang tanggal pada kolom bertipe date.
func dr(c string) string {
	return "($2::date IS NULL OR " + c + " >= $2::date) AND ($3::date IS NULL OR " + c + " <= $3::date)"
}

// drTS = klausa rentang tanggal kalender farm (Asia/Jakarta) pada kolom timestamptz.
func drTS(c string) string {
	return dr("(" + c + " AT TIME ZONE 'Asia/Jakarta')::date")
}

// --- KPI ---------------------------------------------------------------------

func kCount(key, label string) KPIDef {
	return KPIDef{Key: key, Label: label, Type: TInteger, Calc: func(rows []Row) (any, *string, *string) {
		return int64(len(rows)), nil, nil
	}}
}

func kCountIf(key, label string, pred func(Row) bool, sub string, tone string) KPIDef {
	return KPIDef{Key: key, Label: label, Type: TInteger, Calc: func(rows []Row) (any, *string, *string) {
		var n int64
		for _, r := range rows {
			if pred(r) {
				n++
			}
		}
		var s, t *string
		if sub != "" {
			s = sp(sub)
		}
		if tone != "" && n > 0 {
			t = sp(tone)
		}
		return n, s, t
	}}
}

func sumOf(rows []Row, c string) float64 {
	var f float64
	for _, r := range rows {
		f += r.Float(c)
	}
	return f
}

func kSum(key, label, typ, c string, isMoney bool) KPIDef {
	return KPIDef{Key: key, Label: label, Type: typ, Money: isMoney, Calc: func(rows []Row) (any, *string, *string) {
		f := sumOf(rows, c)
		if typ == TNumber || typ == TPercent {
			return math.Round(f*1000) / 1000, nil, nil
		}
		return int64(math.Round(f)), nil, nil
	}}
}

func kAvg(key, label, typ, c string) KPIDef {
	return KPIDef{Key: key, Label: label, Type: typ, Calc: func(rows []Row) (any, *string, *string) {
		var f float64
		var n int
		for _, r := range rows {
			if !r.Nil(c) {
				f += r.Float(c)
				n++
			}
		}
		if n == 0 {
			if typ == TNumber || typ == TPercent {
				return float64(0), nil, nil
			}
			return int64(0), nil, nil
		}
		avg := f / float64(n)
		if typ == TNumber || typ == TPercent {
			return math.Round(avg*1000) / 1000, nil, nil
		}
		return int64(math.Round(avg)), nil, nil
	}}
}

// kSumIf menjumlahkan kolom c hanya pada baris yang memenuhi pred.
func kSumIf(key, label, typ, c string, isMoney bool, pred func(Row) bool, subFn func(n int) string, tone string) KPIDef {
	return KPIDef{Key: key, Label: label, Type: typ, Money: isMoney, Calc: func(rows []Row) (any, *string, *string) {
		var f float64
		var n int
		for _, r := range rows {
			if pred(r) {
				f += r.Float(c)
				n++
			}
		}
		var s, t *string
		if subFn != nil && n > 0 {
			s = sp(subFn(n))
		}
		if tone != "" && f > 0 {
			t = sp(tone)
		}
		return int64(math.Round(f)), s, t
	}}
}
