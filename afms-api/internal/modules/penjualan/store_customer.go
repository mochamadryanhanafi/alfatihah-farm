package penjualan

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// CustomerFilter adalah saringan daftar customer.
type CustomerFilter struct {
	FarmID   string
	Q        string
	Types    []string
	IsActive *bool
	SortRec  bool // true = piutang terbesar
	Page
}

// CustomerSummary adalah ringkasan seluruh customer farm (tidak ikut saringan, A-10).
type CustomerSummary struct {
	CustomerCount    int
	ReceivableAmount int64
}

const receivableSQL = `coalesce((SELECT sum(greatest(i.total_amount - i.paid_amount, 0)) FROM invoices i
	WHERE i.farm_id = c.farm_id AND i.customer_id = c.id AND i.status <> 'cancelled'), 0)::bigint`

const customerCols = `c.id, c.farm_id, c.name, c.type, coalesce(c.company, ''), coalesce(c.phone, ''), coalesce(c.whatsapp, ''),
	coalesce(c.email, ''), coalesce(c.tax_id, ''), coalesce(c.address, ''), coalesce(c.city, ''), coalesce(c.note, ''),
	c.is_active, c.term_days, c.version, c.created_at, c.updated_at`

func scanCustomer(r rowScanner, extra ...any) (*Customer, error) {
	var c Customer
	dst := []any{&c.ID, &c.FarmID, &c.Name, &c.Type, &c.Company, &c.Phone, &c.WhatsApp, &c.Email, &c.TaxID, &c.Address, &c.City, &c.Note,
		&c.IsActive, &c.TermDays, &c.Version, &c.CreatedAt, &c.UpdatedAt}
	if err := r.Scan(append(dst, extra...)...); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *store) insertCustomer(ctx context.Context, c *Customer, createdBy string) error {
	_, err := s.q(ctx).Exec(ctx, `INSERT INTO customers (id, farm_id, name, type, company, phone, whatsapp, email, tax_id, address, city, note, is_active, term_days, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		c.ID, c.FarmID, c.Name, c.Type, nilIfEmpty(c.Company), nilIfEmpty(c.Phone), nilIfEmpty(c.WhatsApp), nilIfEmpty(c.Email),
		nilIfEmpty(c.TaxID), nilIfEmpty(c.Address), nilIfEmpty(c.City), nilIfEmpty(c.Note), c.IsActive, c.TermDays, nilIfEmpty(createdBy))
	if err != nil {
		return err
	}
	return s.q(ctx).QueryRow(ctx, `SELECT version, created_at, updated_at FROM customers WHERE id = $1`, c.ID).Scan(&c.Version, &c.CreatedAt, &c.UpdatedAt)
}

func (s *store) getCustomer(ctx context.Context, farmID, id string, forUpdate bool) (*Customer, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE OF c"
	}
	var rec int64
	c, err := scanCustomer(s.q(ctx).QueryRow(ctx, `SELECT `+customerCols+`, `+receivableSQL+` FROM customers c WHERE c.farm_id = $1 AND c.id = $2`+lock, farmID, id), &rec)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	c.ReceivableAmount = rec
	return c, nil
}

// updateCustomer menyimpan semua kolom bila versi cocok; ok=false → versi basi.
func (s *store) updateCustomer(ctx context.Context, c *Customer, expect int) (bool, error) {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE customers SET name = $3, type = $4, company = $5, phone = $6, whatsapp = $7, email = $8,
			tax_id = $9, address = $10, note = $11, is_active = $12, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $13`,
		c.ID, c.FarmID, c.Name, c.Type, nilIfEmpty(c.Company), nilIfEmpty(c.Phone), nilIfEmpty(c.WhatsApp), nilIfEmpty(c.Email),
		nilIfEmpty(c.TaxID), nilIfEmpty(c.Address), nilIfEmpty(c.Note), c.IsActive, expect)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	return true, s.q(ctx).QueryRow(ctx, `SELECT version, updated_at FROM customers WHERE id = $1`, c.ID).Scan(&c.Version, &c.UpdatedAt)
}

var nonPhone = regexp.MustCompile(`[-\s]`)

func (s *store) listCustomers(ctx context.Context, f CustomerFilter) ([]Customer, int, CustomerSummary, error) {
	var sum CustomerSummary
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*), coalesce(sum(`+receivableSQL+`), 0)::bigint FROM customers c WHERE c.farm_id = $1`, f.FarmID).
		Scan(&sum.CustomerCount, &sum.ReceivableAmount); err != nil {
		return nil, 0, sum, err
	}
	b := &qb{}
	b.add("c.farm_id = ?", f.FarmID)
	if f.Q != "" {
		qn := nonPhone.ReplaceAllString(f.Q, "")
		cond := "(c.name ILIKE " + b.arg(like(f.Q)) + " OR coalesce(c.company, '') ILIKE " + b.arg(like(f.Q))
		if qn != "" {
			p := b.arg(like(qn))
			cond += " OR regexp_replace(coalesce(c.phone, ''), '[-\\s]', '', 'g') ILIKE " + p +
				" OR regexp_replace(coalesce(c.whatsapp, ''), '[-\\s]', '', 'g') ILIKE " + p
		}
		b.conds = append(b.conds, cond+")")
	}
	if len(f.Types) > 0 {
		b.add("c.type = ANY(?)", f.Types)
	}
	if f.IsActive != nil {
		b.add("c.is_active = ?", *f.IsActive)
	}
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM customers c WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, sum, err
	}
	order := "lower(c.name), c.id"
	if f.SortRec {
		order = "rec DESC, lower(c.name), c.id"
	}
	sql := fmt.Sprintf(`SELECT %s, %s AS rec FROM customers c WHERE %s ORDER BY %s LIMIT %s OFFSET %s`,
		customerCols, receivableSQL, b.where(), order, b.arg(f.Limit+1), b.arg(f.Offset))
	rows, err := s.q(ctx).Query(ctx, sql, b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []Customer
	for rows.Next() {
		var rec int64
		c, err := scanCustomer(rows, &rec)
		if err != nil {
			return nil, 0, sum, err
		}
		c.ReceivableAmount = rec
		out = append(out, *c)
	}
	return out, total, sum, rows.Err()
}

func (s *store) customerStats(ctx context.Context, farmID, id string, today time.Time) (CustomerStats, error) {
	var st CustomerStats
	var avgCount int64
	var avgTotal int64
	var last *time.Time
	err := s.q(ctx).QueryRow(ctx, `SELECT
			coalesce(sum(total_amount) FILTER (WHERE status <> 'cancelled'), 0)::bigint,
			count(*) FILTER (WHERE status <> 'cancelled'),
			coalesce(sum(paid_amount) FILTER (WHERE status <> 'cancelled'), 0)::bigint,
			coalesce(sum(greatest(total_amount - paid_amount, 0)) FILTER (WHERE status <> 'cancelled'), 0)::bigint,
			coalesce(sum(greatest(total_amount - paid_amount, 0)) FILTER (WHERE status IN ('unpaid', 'partially_paid') AND due_date < $3::date), 0)::bigint,
			max(invoice_date) FILTER (WHERE status <> 'cancelled')
		FROM invoices WHERE farm_id = $1 AND customer_id = $2`, farmID, id, civil(today)).
		Scan(&avgTotal, &st.IssuedInvoiceCount, &st.TotalPaidAmount, &st.ReceivableAmount, &st.OverdueAmount, &last)
	if err != nil {
		return st, err
	}
	st.TotalPurchaseAmount = avgTotal
	avgCount = int64(st.IssuedInvoiceCount)
	if avgCount > 0 {
		a := roundDiv(avgTotal, avgCount)
		st.AverageOrderAmount = &a
	}
	st.LastPurchaseDate = civilPtr(last)
	return st, nil
}

// --- riwayat customer ---------------------------------------------------------------------------------

// HistoryRow adalah satu baris riwayat (bentuk umum; hanya sebagian field yang dipakai tiap tab).
type HistoryRow struct {
	ID, Number, Status                  string
	Date                                time.Time
	DueDate                             *time.Time
	TotalAmount, OutstandingAmount      int64
	TotalQtyMilli                       int64
	QtyUnit                             string
	TotalWeightG                        int64
	Method                              string
	InvoiceNumber, ReceiptNumber        string
	Amount                              int64
	DeliveryNoteNumber, DestinationCity string
	ShippedQtyMilli, ShippedWeightG     int64
	WeightDiffG                         *int64
}

func (s *store) historyInvoices(ctx context.Context, farmID, custID string, today time.Time, p Page) ([]HistoryRow, int, error) {
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM invoices WHERE farm_id = $1 AND customer_id = $2`, farmID, custID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT i.id, i.number, `+invoiceEffStatusSQL("i", "$3")+`, i.invoice_date, i.due_date, i.total_amount,
			greatest(i.total_amount - i.paid_amount, 0)::bigint
		FROM invoices i WHERE i.farm_id = $1 AND i.customer_id = $2
		ORDER BY i.invoice_date DESC, i.number DESC LIMIT $4 OFFSET $5`, farmID, custID, civil(today), p.Limit+1, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var r HistoryRow
		var due time.Time
		if err := rows.Scan(&r.ID, &r.Number, &r.Status, &r.Date, &due, &r.TotalAmount, &r.OutstandingAmount); err != nil {
			return nil, 0, err
		}
		r.DueDate = &due
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *store) historySalesOrders(ctx context.Context, farmID, custID string, p Page) ([]HistoryRow, int, error) {
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM sales_orders WHERE farm_id = $1 AND customer_id = $2`, farmID, custID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT id, number, status, order_date, total_qty::text, coalesce(qty_unit, ''), total_weight_g, total_amount
		FROM sales_orders WHERE farm_id = $1 AND customer_id = $2 ORDER BY order_date DESC, number DESC LIMIT $3 OFFSET $4`,
		farmID, custID, p.Limit+1, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var r HistoryRow
		var qty string
		if err := rows.Scan(&r.ID, &r.Number, &r.Status, &r.Date, &qty, &r.QtyUnit, &r.TotalWeightG, &r.TotalAmount); err != nil {
			return nil, 0, err
		}
		r.TotalQtyMilli = qtyFromNumeric(qty)
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *store) historyPayments(ctx context.Context, farmID, custID string, p Page) ([]HistoryRow, int, error) {
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM payments WHERE farm_id = $1 AND customer_id = $2 AND status = 'posted'`, farmID, custID).Scan(&total); err != nil {
		return nil, 0, err
	}
	// Kwitansi milik tiap pembayaran (05 §3); data lama tanpa tautan → kwitansi lama invoice.
	rows, err := s.q(ctx).Query(ctx, `SELECT p.id, p.number, p.payment_date, p.method, i.number, coalesce(k.number, ''), p.amount
		FROM payments p JOIN invoices i ON i.id = p.invoice_id
		LEFT JOIN LATERAL (SELECT r.number FROM receipts r WHERE r.payment_id = p.id OR (r.payment_id IS NULL AND r.invoice_id = p.invoice_id AND NOT r.is_void)
			ORDER BY (r.payment_id IS NULL), r.is_void, r.created_at DESC LIMIT 1) k ON true
		WHERE p.farm_id = $1 AND p.customer_id = $2 AND p.status = 'posted'
		ORDER BY p.payment_date DESC, p.number DESC LIMIT $3 OFFSET $4`, farmID, custID, p.Limit+1, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var r HistoryRow
		if err := rows.Scan(&r.ID, &r.Number, &r.Date, &r.Method, &r.InvoiceNumber, &r.ReceiptNumber, &r.Amount); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}

func (s *store) historyShipments(ctx context.Context, farmID, custID string, p Page) ([]HistoryRow, int, error) {
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id
		WHERE sh.farm_id = $1 AND d.customer_id = $2 AND d.status = 'issued' AND sh.status <> 'cancelled'`, farmID, custID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT sh.id, coalesce(sh.number, ''), d.number, sh.status, d.date, coalesce(d.destination_city, ''),
			coalesce((SELECT sum(qty) FROM delivery_note_items x WHERE x.delivery_note_id = d.id), 0)::text,
			coalesce((SELECT sum(weight_g) FROM delivery_note_items x WHERE x.delivery_note_id = d.id), 0)::bigint, sh.weight_diff_g
		FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id
		WHERE sh.farm_id = $1 AND d.customer_id = $2 AND d.status = 'issued' AND sh.status <> 'cancelled'
		ORDER BY d.date DESC, d.number DESC LIMIT $3 OFFSET $4`, farmID, custID, p.Limit+1, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []HistoryRow
	for rows.Next() {
		var r HistoryRow
		var qty string
		if err := rows.Scan(&r.ID, &r.Number, &r.DeliveryNoteNumber, &r.Status, &r.Date, &r.DestinationCity, &qty, &r.ShippedWeightG, &r.WeightDiffG); err != nil {
			return nil, 0, err
		}
		r.ShippedQtyMilli = qtyFromNumeric(qty)
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// lookupCustomers — GET /v1/lookups/customers.
func (s *store) lookupCustomers(ctx context.Context, farmID, q string, includeInactive bool, p Page) ([]Customer, int, error) {
	b := &qb{}
	b.add("c.farm_id = ?", farmID)
	if !includeInactive {
		b.add("c.is_active")
	}
	if q != "" {
		a, c2 := b.arg(like(q)), b.arg(like(q))
		cond := "(c.name ILIKE " + a + " OR coalesce(c.company, '') ILIKE " + c2
		if qn := nonPhone.ReplaceAllString(q, ""); qn != "" {
			cond += " OR regexp_replace(coalesce(c.phone, ''), '[-\\s]', '', 'g') ILIKE " + b.arg(like(qn))
		}
		b.conds = append(b.conds, cond+")")
	}
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM customers c WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s, 0::bigint FROM customers c WHERE %s ORDER BY lower(c.name), c.id LIMIT %s OFFSET %s`,
		customerCols, b.where(), b.arg(p.Limit+1), b.arg(p.Offset)), b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Customer
	for rows.Next() {
		c, err := scanCustomer(rows, new(int64))
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *c)
	}
	return out, total, rows.Err()
}

var _ = strings.Join
