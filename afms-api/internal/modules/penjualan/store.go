package penjualan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// store adalah akses PostgreSQL modul ini. Semua metode memakai d.Q(ctx): di dalam transaksi permintaan ia adalah
// transaksi itu. Semua query berlingkup farm_id.
type store struct{ d *db.DB }

func (s *store) q(ctx context.Context) db.Querier { return s.d.Q(ctx) }

// qb merakit klausa WHERE dengan placeholder bernomor.
type qb struct {
	conds []string
	args  []any
}

// arg menambahkan argumen dan mengembalikan placeholder-nya ("$3").
func (b *qb) arg(v any) string {
	b.args = append(b.args, v)
	return fmt.Sprintf("$%d", len(b.args))
}

// add menambahkan kondisi; setiap "?" diganti placeholder berurutan untuk vals.
func (b *qb) add(cond string, vals ...any) {
	for _, v := range vals {
		cond = strings.Replace(cond, "?", b.arg(v), 1)
	}
	b.conds = append(b.conds, cond)
}

func (b *qb) where() string {
	if len(b.conds) == 0 {
		return "TRUE"
	}
	return strings.Join(b.conds, " AND ")
}

func (b *qb) clone() *qb {
	return &qb{conds: append([]string(nil), b.conds...), args: append([]any(nil), b.args...)}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func like(s string) string { return "%" + escapeLike(s) + "%" }

// dateRange menambahkan batas tanggal inklusif pada kolom col.
func (b *qb) dateRange(col string, from, to time.Time) {
	if !from.IsZero() {
		b.add(col+" >= ?", civil(from))
	}
	if !to.IsZero() {
		b.add(col+" <= ?", civil(to))
	}
}

// Page adalah jendela halaman (offset, limit) untuk daftar.
type Page struct {
	Offset int
	Limit  int
}

// nilIfEmpty mengubah string kosong menjadi NULL.
func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nilIfZeroPtr(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

// rowScanner dipenuhi pgx.Row dan pgx.Rows.
type rowScanner interface{ Scan(...any) error }

// Ekspresi SQL status turunan. today = placeholder tanggal hari ini (tanggal kalender farm).
func invoiceEffStatusSQL(alias, today string) string {
	return fmt.Sprintf(`(CASE WHEN %[1]s.status IN ('paid', 'cancelled') THEN %[1]s.status WHEN %[1]s.due_date < %[2]s::date THEN 'overdue' ELSE %[1]s.status END)`, alias, today)
}

// Status kwitansi diturunkan dari invoice (alias invoice = i) dan kwitansi (alias = r).
func receiptStatusSQL(r, i string) string {
	return fmt.Sprintf(`(CASE WHEN %[1]s.is_void OR %[2]s.status = 'cancelled' THEN 'cancelled' WHEN %[2]s.status = 'paid' THEN 'paid' WHEN %[2]s.paid_amount > 0 THEN 'down_payment' ELSE 'unpaid' END)`, r, i)
}

// effInvoiceStatus menghitung status efektif di Go (sama persis dengan invoiceEffStatusSQL).
func effInvoiceStatus(base string, due, today time.Time) string {
	if base == InvPaid || base == InvCancelled {
		return base
	}
	if civil(due).Before(civil(today)) {
		return InvOverdue
	}
	return base
}

func receiptStatus(isVoid bool, invBase string, invPaid int64) string {
	switch {
	case isVoid || invBase == InvCancelled:
		return RcCancelled
	case invBase == InvPaid:
		return RcPaid
	case invPaid > 0:
		return RcDownPayment
	}
	return RcUnpaid
}

// BumpReceiptPrintCount menambah `print_count` kwitansi tiap PDF kwitansi diminta (A-15). Dipanggil modul Dokumen
// (GET /v1/documents/receipt/{id}) dalam transaksi permintaannya; q = d.Q(ctx).
func BumpReceiptPrintCount(ctx context.Context, q db.Querier, farmID, receiptID string) error {
	_, err := q.Exec(ctx, `UPDATE receipts SET print_count = print_count + 1 WHERE farm_id = $1 AND id = $2`, farmID, receiptID)
	return err
}
