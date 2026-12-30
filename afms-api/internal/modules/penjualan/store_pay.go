package penjualan

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
)

// --- kwitansi (detail) -------------------------------------------------------------------------------------

func (s *store) getReceipt(ctx context.Context, farmID, rcID string, today time.Time) (*Receipt, error) {
	var r Receipt
	var invBase string
	var due time.Time
	err := s.q(ctx).QueryRow(ctx, `SELECT r.id, r.number, `+receiptStatusExpr+`, r.payer_name, r.date, r.amount, r.purpose, r.kind, r.print_count,
			coalesce(r.receiver_id::text, ''), coalesce(u.name, ''), i.id, i.number, i.status, i.due_date, i.total_amount, i.paid_amount,
			coalesce((SELECT f.amount FROM invoice_fees f WHERE f.invoice_id = i.id AND f.kind = 'shipping'), 0),
			coalesce(i.sales_order_id::text, ''), coalesce(so.number, ''), coalesce(so.status, ''),
			coalesce(rp.id::text, ''), coalesce(rp.number, ''), coalesce(rp.status, ''), coalesce(r.amount_in_words, '')
		`+receiptFrom+` LEFT JOIN users u ON u.id = r.receiver_id LEFT JOIN sales_orders so ON so.id = i.sales_order_id
		WHERE r.farm_id = $1 AND r.id = $2`, farmID, rcID).
		Scan(&r.ID, &r.Number, &r.Status, &r.PayerName, &r.Date, &r.Amount, &r.Purpose, &r.Kind, &r.PrintCount, &r.ReceiverID, &r.ReceiverName,
			&r.InvoiceID, &r.InvoiceNumber, &invBase, &due, &r.InvoiceTotal, &r.InvoicePaid, &r.InvoiceExtraShipping, &r.SalesOrderID, &r.SalesOrderNumber, &r.SalesOrderStatus,
			&r.PaymentID, &r.PaymentNumber, &r.PaymentStatus, &r.AmountInWords)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	r.Date, r.DueDate = civil(r.Date), civil(due)
	r.InvoiceStatus = effInvoiceStatus(invBase, due, today)
	// Kwitansi per pembayaran: hanya pembayaran penerbitnya. Kwitansi lama: semua pembayaran invoice.
	payQ, payArg := `SELECT id, number, payment_date, method, amount FROM payments WHERE invoice_id = $1 AND status = 'posted' ORDER BY payment_date, number`, r.InvoiceID
	if r.PaymentID != "" {
		payQ, payArg = `SELECT id, number, payment_date, method, amount FROM payments WHERE id = $1 AND status = 'posted'`, r.PaymentID
	}
	rows, err := s.q(ctx).Query(ctx, payQ, payArg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pl PaymentLine
		if err := rows.Scan(&pl.ID, &pl.Number, &pl.PaymentDate, &pl.Method, &pl.Amount); err != nil {
			return nil, err
		}
		pl.PaymentDate = civil(pl.PaymentDate)
		r.Payments = append(r.Payments, pl)
	}
	return &r, rows.Err()
}

// --- pembayaran -----------------------------------------------------------------------------------------------

// PaymentFilter adalah saringan daftar pembayaran.
type PaymentFilter struct {
	FarmID     string
	From, To   time.Time
	Methods    []string
	Status     []string
	CustomerID string
	Q          string
	Today      time.Time
	Page
}

// PaymentSummary tidak menghitung pembayaran void.
type PaymentSummary struct {
	TransactionCount int
	ReceivedAmount   int64
}

const paymentCols = `p.id, p.number, p.status, p.customer_id, c.name, p.payment_date, p.method, coalesce(p.bank_account, ''), coalesce(p.reference_number, ''), coalesce(p.note, ''),
	p.amount, coalesce(p.proof_upload_id::text, ''), p.outcome, p.overpaid_amount, coalesce(p.received_by::text, ''), coalesce(ru.name, ''),
	coalesce(p.void_reason, ''), p.voided_at, coalesce(p.voided_by::text, ''), coalesce(vu.name, ''),
	i.id, i.number, i.status, i.due_date, i.total_amount, i.paid_amount`

const paymentFrom = ` FROM payments p JOIN customers c ON c.id = p.customer_id JOIN invoices i ON i.id = p.invoice_id
	LEFT JOIN users ru ON ru.id = p.received_by LEFT JOIN users vu ON vu.id = p.voided_by`

func scanPayment(r rowScanner, today time.Time) (*Payment, error) {
	var p Payment
	var invBase string
	var due time.Time
	if err := r.Scan(&p.ID, &p.Number, &p.Status, &p.CustomerID, &p.CustomerName, &p.PaymentDate, &p.Method, &p.BankAccount, &p.ReferenceNumber, &p.Note,
		&p.Amount, &p.ProofUploadID, &p.Outcome, &p.Overpaid, &p.ReceivedByID, &p.ReceivedByName,
		&p.VoidReason, &p.VoidedAt, &p.VoidedByID, &p.VoidedByName,
		&p.InvoiceID, &p.InvoiceNumber, &invBase, &due, &p.InvoiceTotal, &p.InvoicePaid); err != nil {
		return nil, err
	}
	p.PaymentDate = civil(p.PaymentDate)
	p.InvoiceStatus = effInvoiceStatus(invBase, due, today)
	return &p, nil
}

func (s *store) listPayments(ctx context.Context, f PaymentFilter) ([]Payment, int, PaymentSummary, error) {
	b := &qb{}
	b.add("p.farm_id = ?", f.FarmID)
	b.dateRange("p.payment_date", f.From, f.To)
	if len(f.Methods) > 0 {
		b.add("p.method = ANY(?)", f.Methods)
	}
	if len(f.Status) > 0 {
		b.add("p.status = ANY(?)", f.Status)
	}
	if f.CustomerID != "" {
		b.add("p.customer_id = ?", f.CustomerID)
	}
	if f.Q != "" {
		x := b.arg(like(f.Q))
		b.conds = append(b.conds, "(p.number ILIKE "+x+" OR i.number ILIKE "+x+" OR coalesce(p.reference_number, '') ILIKE "+x+")")
	}
	var sum PaymentSummary
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE p.status = 'posted'), coalesce(sum(p.amount) FILTER (WHERE p.status = 'posted'), 0)::bigint
		FROM payments p JOIN invoices i ON i.id = p.invoice_id WHERE `+b.where(), b.args...).Scan(&total, &sum.TransactionCount, &sum.ReceivedAmount); err != nil {
		return nil, 0, sum, err
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s%s WHERE %s ORDER BY p.payment_date DESC, p.number DESC LIMIT %s OFFSET %s`,
		paymentCols, paymentFrom, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []Payment
	for rows.Next() {
		p, err := scanPayment(rows, f.Today)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *p)
	}
	return out, total, sum, rows.Err()
}

func (s *store) getPayment(ctx context.Context, farmID, payID string, today time.Time) (*Payment, error) {
	p, err := scanPayment(s.q(ctx).QueryRow(ctx, `SELECT `+paymentCols+paymentFrom+` WHERE p.farm_id = $1 AND p.id = $2`, farmID, payID), today)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	// Kwitansi milik pembayaran ini (05 §3); data lama tanpa tautan → kwitansi lama invoice.
	p.Receipt, err = s.link(ctx, receiptLinkSQL+` WHERE r.payment_id = $1 ORDER BY r.is_void, r.created_at DESC LIMIT 1`, []any{p.ID}, scanReceiptLink)
	if err == nil && p.Receipt == nil {
		p.Receipt, err = s.link(ctx, receiptLinkSQL+` WHERE r.invoice_id = $1 AND r.payment_id IS NULL`+receiptLatest, []any{p.InvoiceID}, scanReceiptLink)
	}
	return p, err
}

func (s *store) insertPayment(ctx context.Context, p *Payment, farmID string, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	p.Number = num
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO payments (id, farm_id, number, status, invoice_id, customer_id, payment_date, method, amount, bank_account, reference_number, note,
			proof_upload_id, outcome, overpaid_amount, received_by)
		VALUES ($1,$2,$3,'posted',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		p.ID, farmID, p.Number, p.InvoiceID, p.CustomerID, p.PaymentDate, p.Method, p.Amount, nilIfEmpty(p.BankAccount), nilIfEmpty(p.ReferenceNumber), nilIfEmpty(p.Note),
		nilIfEmpty(p.ProofUploadID), p.Outcome, p.Overpaid, nilIfEmpty(p.ReceivedByID))
	return err
}

func (s *store) postedSum(ctx context.Context, invID string) (int64, error) {
	var n int64
	err := s.q(ctx).QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM payments WHERE invoice_id = $1 AND status = 'posted'`, invID).Scan(&n)
	return n, err
}

func (s *store) setInvoicePaid(ctx context.Context, invID string, paid, overpaid int64, status string) error {
	_, err := s.q(ctx).Exec(ctx, `UPDATE invoices SET paid_amount = $2, overpaid_amount = $3, status = $4, version = version + 1, updated_at = now() WHERE id = $1`, invID, paid, overpaid, status)
	return err
}

// UploadRow adalah baris tabel inti uploads.
type UploadRow struct {
	ID, UserID, Purpose, ContentType, StorageKey string
	Size                                         int64
	Attached                                     bool
}

func (s *store) getUpload(ctx context.Context, farmID, uploadID string) (*UploadRow, error) {
	var u UploadRow
	var attached *time.Time
	err := s.q(ctx).QueryRow(ctx, `SELECT id, user_id, purpose, content_type, size, storage_key, attached_at FROM uploads WHERE farm_id = $1 AND id = $2`, farmID, uploadID).
		Scan(&u.ID, &u.UserID, &u.Purpose, &u.ContentType, &u.Size, &u.StorageKey, &attached)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	u.Attached = attached != nil
	return &u, nil
}

func (s *store) attachUpload(ctx context.Context, uploadID string) (bool, error) {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE uploads SET attached_at = now() WHERE id = $1 AND attached_at IS NULL`, uploadID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// --- lookup invoice terbuka ----------------------------------------------------------------------------------

// OpenInvoice adalah butir pemilih invoice.
type OpenInvoice struct {
	ID, Number, CustomerName, Status string
	DueDate                          time.Time
	IsOverdue                        bool
	Total, Paid, Outstanding         int64
}

func (s *store) lookupOpenInvoices(ctx context.Context, farmID, q, customerID string, deliverable bool, today time.Time, pg Page) ([]OpenInvoice, int, error) {
	b := &qb{}
	t := b.arg(civil(today))
	b.conds = append(b.conds, t+"::date IS NOT NULL")
	b.add("i.farm_id = ?", farmID)
	order := "i.due_date, i.number"
	if deliverable {
		order = "i.invoice_date DESC, i.number DESC"
		b.conds = append(b.conds, `i.status <> 'cancelled'
			AND EXISTS (SELECT 1 FROM invoice_items it WHERE it.invoice_id = i.id AND it.item_type IN ('livestock', 'product_weight', 'product_unit', 'carcass'))
			AND NOT EXISTS (SELECT 1 FROM delivery_notes d WHERE d.invoice_id = i.id AND d.status = 'issued')
			AND NOT EXISTS (SELECT 1 FROM sales_orders so WHERE so.id = i.sales_order_id AND so.status IN ('completed', 'cancelled'))`)
	} else {
		b.conds = append(b.conds, "i.status IN ('unpaid', 'partially_paid') AND i.total_amount > i.paid_amount")
	}
	if q != "" {
		x := b.arg(like(q))
		b.conds = append(b.conds, "(i.number ILIKE "+x+" OR c.name ILIKE "+x+")")
	}
	if customerID != "" {
		b.add("i.customer_id = ?", customerID)
	}
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM invoices i JOIN customers c ON c.id = i.customer_id WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT i.id, i.number, c.name, `+invoiceEffStatusSQL("i", t)+`, i.due_date, i.total_amount, i.paid_amount
		FROM invoices i JOIN customers c ON c.id = i.customer_id WHERE %s ORDER BY %s LIMIT %s OFFSET %s`, b.where(), order, b.arg(pg.Limit+1), b.arg(pg.Offset)), b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []OpenInvoice
	for rows.Next() {
		var o OpenInvoice
		if err := rows.Scan(&o.ID, &o.Number, &o.CustomerName, &o.Status, &o.DueDate, &o.Total, &o.Paid); err != nil {
			return nil, 0, err
		}
		o.DueDate = civil(o.DueDate)
		o.IsOverdue = o.Status == InvOverdue
		if d := o.Total - o.Paid; d > 0 {
			o.Outstanding = d
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}
