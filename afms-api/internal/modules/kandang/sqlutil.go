package kandang

import (
	"fmt"
	"strings"
	"time"
)

// qb menyusun klausa WHERE berparameter: tiap "?" pada cond diganti $n.
type qb struct {
	args  []any
	conds []string
}

func (b *qb) add(cond string, v any) {
	b.args = append(b.args, v)
	b.conds = append(b.conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(b.args))))
}

// raw menambah kondisi tanpa parameter.
func (b *qb) raw(cond string) { b.conds = append(b.conds, cond) }

// ref menambahkan nilai ke args dan mengembalikan penanda "$n" untuk dipakai di SQL bebas.
func (b *qb) ref(v any) string {
	b.args = append(b.args, v)
	return fmt.Sprintf("$%d", len(b.args))
}

func (b *qb) where() string { return strings.Join(b.conds, " AND ") }

// dateRange menambahkan batas tanggal inklusif pada kolom col.
func (b *qb) dateRange(col string, from, to time.Time) {
	if !from.IsZero() {
		b.add(col+" >= ?", from)
	}
	if !to.IsZero() {
		b.add(col+" <= ?", to)
	}
}

// qtyCol membaca kolom numeric(14,3) sebagai bigint seperseribu.
func qtyCol(col string) string { return "(" + col + " * 1000)::bigint" }

// qtyArg menulis bigint seperseribu ke numeric.
func qtyArg(n string) string { return n + "::bigint / 1000.0" }

func nilStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
