package penjualan

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// --- rantai dokumen satu SO ---------------------------------------------------------------------------------

func (s *store) link(ctx context.Context, sql string, args []any, scan func(r rowScanner) (*DocLink, error)) (*DocLink, error) {
	l, err := scan(s.q(ctx).QueryRow(ctx, sql, args...))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return l, nil
}

// docFlow memuat rantai dokumen (dokumen terbaru tiap jenis) tanpa completion_state (dihitung service).
func (s *store) docFlow(ctx context.Context, farmID, soID string, today time.Time) (*DocFlow, error) {
	f := &DocFlow{}
	var err error
	f.WeighNote, err = s.link(ctx, `SELECT id, number, status, head_count, total_weight_g FROM weigh_notes
		WHERE farm_id = $1 AND sales_order_id = $2 ORDER BY created_at DESC LIMIT 1`, []any{farmID, soID}, func(r rowScanner) (*DocLink, error) {
		var l DocLink
		return &l, r.Scan(&l.ID, &l.Number, &l.Status, &l.HeadCount, &l.WeightG)
	})
	if err != nil {
		return nil, err
	}
	f.Invoice, err = s.link(ctx, `SELECT id, number, status, due_date, total_amount FROM invoices
		WHERE farm_id = $1 AND sales_order_id = $2 ORDER BY created_at DESC LIMIT 1`, []any{farmID, soID}, func(r rowScanner) (*DocLink, error) {
		var l DocLink
		var due time.Time
		if err := r.Scan(&l.ID, &l.Number, &l.Status, &due, &l.Amount); err != nil {
			return nil, err
		}
		l.Status = effInvoiceStatus(l.Status, due, today)
		return &l, nil
	})
	if err != nil {
		return nil, err
	}
	f.Receipt, err = s.link(ctx, `SELECT r.id, r.number, r.is_void, i.status, i.paid_amount, r.amount FROM receipts r JOIN invoices i ON i.id = r.invoice_id
		WHERE r.farm_id = $1 AND i.sales_order_id = $2 ORDER BY r.created_at DESC LIMIT 1`, []any{farmID, soID}, func(r rowScanner) (*DocLink, error) {
		var l DocLink
		var void bool
		var base string
		var paid int64
		if err := r.Scan(&l.ID, &l.Number, &void, &base, &paid, &l.Amount); err != nil {
			return nil, err
		}
		l.Status = receiptStatus(void, base, paid)
		return &l, nil
	})
	if err != nil {
		return nil, err
	}
	f.DeliveryNote, err = s.link(ctx, `SELECT id, number, status, date FROM delivery_notes WHERE farm_id = $1 AND sales_order_id = $2
		ORDER BY (status = 'issued') DESC, created_at DESC LIMIT 1`, []any{farmID, soID}, func(r rowScanner) (*DocLink, error) {
		var l DocLink
		var d time.Time
		if err := r.Scan(&l.ID, &l.Number, &l.Status, &d); err != nil {
			return nil, err
		}
		l.Date = &d
		return &l, nil
	})
	if err != nil {
		return nil, err
	}
	f.Shipment, err = s.link(ctx, `SELECT sh.id, coalesce(sh.number, d.number), sh.status, d.date FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id
		WHERE sh.farm_id = $1 AND d.sales_order_id = $2 AND d.status = 'issued' ORDER BY sh.created_at DESC LIMIT 1`, []any{farmID, soID}, func(r rowScanner) (*DocLink, error) {
		var l DocLink
		var d time.Time
		if err := r.Scan(&l.ID, &l.Number, &l.Status, &d); err != nil {
			return nil, err
		}
		l.Date = &d
		return &l, nil
	})
	return f, err
}

// completionInputs: bahan penentu completion_state.
type completionInputs struct {
	Invoices, Unpaid, Delivered int
	HasIssuedDeliveryNote       bool
}

func (s *store) completionInputs(ctx context.Context, farmID, soID string) (completionInputs, error) {
	var in completionInputs
	err := s.q(ctx).QueryRow(ctx, `SELECT
			(SELECT count(*) FROM invoices WHERE farm_id = $1 AND sales_order_id = $2 AND status <> 'cancelled'),
			(SELECT count(*) FROM invoices WHERE farm_id = $1 AND sales_order_id = $2 AND status NOT IN ('paid', 'cancelled')),
			(SELECT count(*) FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id
				WHERE sh.farm_id = $1 AND d.sales_order_id = $2 AND d.status = 'issued' AND sh.status IN ('received', 'completed')),
			EXISTS (SELECT 1 FROM delivery_notes WHERE farm_id = $1 AND sales_order_id = $2 AND status = 'issued')`, farmID, soID).
		Scan(&in.Invoices, &in.Unpaid, &in.Delivered, &in.HasIssuedDeliveryNote)
	return in, err
}

// --- pembuatan dokumen saat submit ----------------------------------------------------------------------------

func (s *store) insertWeighNote(ctx context.Context, w *WeighNote, farmID string, orderDate time.Time, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	w.Number = num
	if _, err := s.q(ctx).Exec(ctx, `INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, sales_order_id, date, head_count, total_weight_g, customer_po, checker_name, note, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		w.ID, farmID, w.Number, w.Status, w.CustomerID, nilIfEmpty(w.SalesOrderID), orderDate, w.HeadCount, w.TotalWeightG,
		nilIfEmpty(w.CustomerPO), nilIfEmpty(w.CheckerName), nilIfEmpty(w.Note), nilIfEmpty(w.CreatedByID)); err != nil {
		return err
	}
	for _, l := range w.Lines {
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO weigh_note_items (id, farm_id, weigh_note_id, seq, eartag, livestock_id, is_registered, category_name, weight_g)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id.New(), farmID, w.ID, l.Seq, l.Eartag, nilIfEmpty(l.LivestockID), l.IsRegistered, nilIfEmpty(l.CategoryName), l.WeightG); err != nil {
			return err
		}
	}
	return nil
}

func (s *store) insertInvoice(ctx context.Context, inv *Invoice, farmID string, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	inv.Number = num
	if _, err := s.q(ctx).Exec(ctx, `INSERT INTO invoices (id, farm_id, number, status, customer_id, sales_order_id, weigh_note_id, invoice_date, due_date, term_days, customer_po,
			subtotal_amount, extra_cost_amount, total_amount, paid_amount, overpaid_amount, amount_in_words, ship_date, ship_address, sale_type, issued_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,0,0,$15,$16,$17,$18,$19,$20)`,
		inv.ID, farmID, inv.Number, inv.BaseStatus, inv.CustomerID, nilIfEmpty(inv.SalesOrderID), nilIfEmpty(inv.WeighNoteID), inv.InvoiceDate, inv.DueDate, inv.TermDays,
		nilIfEmpty(inv.CustomerPO), inv.Subtotal, inv.ExtraCost, inv.Total, inv.AmountInWords, inv.ShipDate, nilIfEmpty(inv.ShipAddress), inv.SaleType, inv.IssuedAt, nilIfEmpty(inv.CreatedByID)); err != nil {
		return err
	}
	for i := range inv.Items {
		it := &inv.Items[i]
		it.ID = id.New()
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO invoice_items (id, farm_id, invoice_id, seq, sales_order_item_id, item_type, title, subtitle, livestock_id, eartag, category_name, breed_name,
				pen_name, block_code, stock_id, product_id, carcass_id, qty, unit, weight_g, price_unit, unit_price, subtotal_amount)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18::numeric / 1000,$19,$20,$21,$22,$23)`,
			it.ID, farmID, inv.ID, i+1, nilIfEmpty(it.SalesOrderItemID), it.ItemType, it.Title, nilIfEmpty(it.Subtitle), nilIfEmpty(it.LivestockID), nilIfEmpty(it.Eartag),
			nilIfEmpty(it.CategoryName), nilIfEmpty(it.BreedName), nilIfEmpty(it.PenName), nilIfEmpty(it.Block), nilIfEmpty(it.StockID), nilIfEmpty(it.ProductID), nilIfEmpty(it.CarcassID),
			it.QtyMilli, it.Unit, it.WeightG, it.PriceUnit, it.UnitPrice, it.Subtotal); err != nil {
			return err
		}
	}
	for _, f := range inv.Fees {
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO invoice_fees (id, farm_id, invoice_id, kind, amount, note) VALUES ($1,$2,$3,$4,$5,$6)`,
			id.New(), farmID, inv.ID, f.Kind, f.Amount, nilIfEmpty(f.Note)); err != nil {
			return err
		}
	}
	return nil
}

func (s *store) insertReceipt(ctx context.Context, r *Receipt, farmID string, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	r.Number = num
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose, kind, receiver_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, r.ID, farmID, r.Number, r.InvoiceID, r.PayerName, r.Date, r.Amount, r.Purpose, r.Kind, nilIfEmpty(r.ReceiverID))
	return err
}

// --- nota timbang ----------------------------------------------------------------------------------------------

// WeighNoteFilter adalah saringan daftar nota timbang.
type WeighNoteFilter struct {
	FarmID     string
	From, To   time.Time
	Status     []string
	Q          string
	CustomerID string
	Page
}

// WeighNoteSummary ikut semua saringan; batal dikecualikan kecuali dipilih eksplisit (A-13).
type WeighNoteSummary struct {
	NoteCount, HeadCount int
	TotalWeightG         int64
	AverageWeightG       int64
}

func (s *store) listWeighNotes(ctx context.Context, f WeighNoteFilter) ([]WeighNote, int, WeighNoteSummary, error) {
	b := &qb{}
	b.add("n.farm_id = ?", f.FarmID)
	b.dateRange("n.date", f.From, f.To)
	explicit := false
	if len(f.Status) > 0 {
		b.add("n.status = ANY(?)", f.Status)
		for _, st := range f.Status {
			if st == WNCancelled {
				explicit = true
			}
		}
	}
	if f.Q != "" {
		p := b.arg(like(f.Q))
		b.conds = append(b.conds, "(n.number ILIKE "+p+" OR c.name ILIKE "+p+" OR EXISTS (SELECT 1 FROM weigh_note_items x WHERE x.weigh_note_id = n.id AND x.eartag ILIKE "+p+"))")
	}
	if f.CustomerID != "" {
		b.add("n.customer_id = ?", f.CustomerID)
	}
	var sum WeighNoteSummary
	var total int
	if err := s.q(ctx).QueryRow(ctx, fmt.Sprintf(`SELECT count(*), coalesce(sum(n.head_count) FILTER (WHERE n.status <> 'cancelled' OR %[1]v), 0)::int,
			coalesce(sum(n.total_weight_g) FILTER (WHERE n.status <> 'cancelled' OR %[1]v), 0)::bigint
		FROM weigh_notes n JOIN customers c ON c.id = n.customer_id WHERE %[2]s`, explicit, b.where()), b.args...).Scan(&total, &sum.HeadCount, &sum.TotalWeightG); err != nil {
		return nil, 0, sum, err
	}
	sum.NoteCount = total
	if sum.HeadCount > 0 {
		sum.AverageWeightG = roundDiv(sum.TotalWeightG, int64(sum.HeadCount))
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT n.id, n.number, n.status, n.customer_id, c.name, n.date, coalesce(n.sales_order_id::text, ''), coalesce(so.number, ''), coalesce(so.status, ''),
			n.head_count, n.total_weight_g
		FROM weigh_notes n JOIN customers c ON c.id = n.customer_id LEFT JOIN sales_orders so ON so.id = n.sales_order_id
		WHERE %s ORDER BY n.date DESC, n.number DESC LIMIT %s OFFSET %s`, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []WeighNote
	for rows.Next() {
		var n WeighNote
		if err := rows.Scan(&n.ID, &n.Number, &n.Status, &n.CustomerID, &n.CustomerName, &n.Date, &n.SalesOrderID, &n.SalesOrderNumber, &n.SalesOrderStatus, &n.HeadCount, &n.TotalWeightG); err != nil {
			return nil, 0, sum, err
		}
		n.Date = civil(n.Date)
		out = append(out, n)
	}
	return out, total, sum, rows.Err()
}

func (s *store) getWeighNote(ctx context.Context, farmID, noteID string, today time.Time) (*WeighNote, error) {
	var n WeighNote
	err := s.q(ctx).QueryRow(ctx, `SELECT n.id, n.number, n.status, n.customer_id, c.name, coalesce(c.address, ''), n.date, coalesce(n.sales_order_id::text, ''), coalesce(so.number, ''), coalesce(so.status, ''),
			n.head_count, n.total_weight_g, coalesce(n.customer_po, ''), coalesce(n.checker_name, ''), coalesce(n.note, ''), coalesce(n.created_by::text, ''), coalesce(u.name, '')
		FROM weigh_notes n JOIN customers c ON c.id = n.customer_id LEFT JOIN sales_orders so ON so.id = n.sales_order_id LEFT JOIN users u ON u.id = n.created_by
		WHERE n.farm_id = $1 AND n.id = $2`, farmID, noteID).
		Scan(&n.ID, &n.Number, &n.Status, &n.CustomerID, &n.CustomerName, &n.CustomerAddress, &n.Date, &n.SalesOrderID, &n.SalesOrderNumber, &n.SalesOrderStatus,
			&n.HeadCount, &n.TotalWeightG, &n.CustomerPO, &n.CheckerName, &n.Note, &n.CreatedByID, &n.CreatedByName)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	n.Date = civil(n.Date)
	rows, err := s.q(ctx).Query(ctx, `SELECT seq, eartag, coalesce(livestock_id::text, ''), is_registered, coalesce(category_name, ''), weight_g FROM weigh_note_items WHERE weigh_note_id = $1 ORDER BY seq`, noteID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var l WeighLine
		if err := rows.Scan(&l.Seq, &l.Eartag, &l.LivestockID, &l.IsRegistered, &l.CategoryName, &l.WeightG); err != nil {
			rows.Close()
			return nil, err
		}
		n.Lines = append(n.Lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	n.Invoice, err = s.link(ctx, `SELECT id, number, status, due_date, total_amount FROM invoices WHERE farm_id = $1 AND weigh_note_id = $2 ORDER BY created_at DESC LIMIT 1`,
		[]any{farmID, noteID}, func(r rowScanner) (*DocLink, error) {
			var l DocLink
			var due time.Time
			if err := r.Scan(&l.ID, &l.Number, &l.Status, &due, &l.Amount); err != nil {
				return nil, err
			}
			l.Status = effInvoiceStatus(l.Status, due, today)
			return &l, nil
		})
	if err != nil {
		return nil, err
	}
	if n.Invoice != nil {
		n.Receipt, err = s.link(ctx, `SELECT r.id, r.number, r.is_void, i.status, i.paid_amount, r.amount FROM receipts r JOIN invoices i ON i.id = r.invoice_id
			WHERE r.farm_id = $1 AND i.weigh_note_id = $2 ORDER BY r.created_at DESC LIMIT 1`, []any{farmID, noteID}, func(r rowScanner) (*DocLink, error) {
			var l DocLink
			var void bool
			var base string
			var paid int64
			if err := r.Scan(&l.ID, &l.Number, &void, &base, &paid, &l.Amount); err != nil {
				return nil, err
			}
			l.Status = receiptStatus(void, base, paid)
			return &l, nil
		})
	}
	return &n, err
}

// --- invoice ----------------------------------------------------------------------------------------------------

// InvoiceFilter adalah saringan daftar invoice.
type InvoiceFilter struct {
	FarmID         string
	From, To       time.Time
	Status         []string
	Q              string
	CustomerID     string
	HasOutstanding bool
	Sort           string // "" (-invoice_date) | "invoice_date" | "due_date" | "-due_date"
	Today          time.Time
	Page
}

// InvoiceSummary: invoice_count termasuk batal; tiga nilai rupiah tidak menjumlahkan batal.
type InvoiceSummary struct {
	InvoiceCount                         int
	TotalAmount, PaidAmount, Outstanding int64
}

const invoiceCols = `i.id, i.number, i.status, i.customer_id, c.name, c.is_active, coalesce(i.sales_order_id::text, ''), coalesce(i.weigh_note_id::text, ''),
	i.invoice_date, i.due_date, i.term_days, coalesce(i.customer_po, ''), i.subtotal_amount, i.extra_cost_amount, i.total_amount, i.paid_amount, i.overpaid_amount,
	i.amount_in_words, i.ship_date, coalesce(i.ship_address, ''), i.sale_type, i.issued_at, coalesce(i.created_by::text, ''), coalesce(u.name, ''),
	coalesce(i.cancelled_by::text, ''), coalesce(cb.name, ''), i.cancelled_at, coalesce(i.cancel_reason, ''), i.version`

const invoiceFrom = ` FROM invoices i JOIN customers c ON c.id = i.customer_id LEFT JOIN users u ON u.id = i.created_by LEFT JOIN users cb ON cb.id = i.cancelled_by`

func scanInvoice(r rowScanner, today time.Time) (*Invoice, error) {
	var i Invoice
	if err := r.Scan(&i.ID, &i.Number, &i.BaseStatus, &i.CustomerID, &i.CustomerName, &i.CustomerActive, &i.SalesOrderID, &i.WeighNoteID,
		&i.InvoiceDate, &i.DueDate, &i.TermDays, &i.CustomerPO, &i.Subtotal, &i.ExtraCost, &i.Total, &i.Paid, &i.Overpaid,
		&i.AmountInWords, &i.ShipDate, &i.ShipAddress, &i.SaleType, &i.IssuedAt, &i.CreatedByID, &i.CreatedByName,
		&i.CancelledByID, &i.CancelledByName, &i.CancelledAt, &i.CancelReason, &i.Version); err != nil {
		return nil, err
	}
	i.InvoiceDate, i.DueDate = civil(i.InvoiceDate), civil(i.DueDate)
	i.ShipDate = civilPtr(i.ShipDate)
	i.Status = effInvoiceStatus(i.BaseStatus, i.DueDate, today)
	return &i, nil
}

func (s *store) listInvoices(ctx context.Context, f InvoiceFilter) ([]Invoice, int, InvoiceSummary, error) {
	b := &qb{}
	today := b.arg(civil(f.Today))
	eff := invoiceEffStatusSQL("i", today)
	b.conds = append(b.conds, today+"::date IS NOT NULL") // pastikan $1 selalu terpakai (tipe parameter dapat disimpulkan)
	b.add("i.farm_id = ?", f.FarmID)
	b.dateRange("i.invoice_date", f.From, f.To)
	if len(f.Status) > 0 {
		b.add(eff+" = ANY(?)", f.Status)
	}
	if f.Q != "" {
		p := b.arg(like(f.Q))
		b.conds = append(b.conds, "(i.number ILIKE "+p+" OR c.name ILIKE "+p+" OR coalesce(i.customer_po, '') ILIKE "+p+")")
	}
	if f.CustomerID != "" {
		b.add("i.customer_id = ?", f.CustomerID)
	}
	if f.HasOutstanding {
		b.conds = append(b.conds, "i.status <> 'cancelled' AND i.total_amount > i.paid_amount")
	}
	var sum InvoiceSummary
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*),
			coalesce(sum(i.total_amount) FILTER (WHERE i.status <> 'cancelled'), 0)::bigint,
			coalesce(sum(i.paid_amount) FILTER (WHERE i.status <> 'cancelled'), 0)::bigint,
			coalesce(sum(greatest(i.total_amount - i.paid_amount, 0)) FILTER (WHERE i.status <> 'cancelled'), 0)::bigint
		FROM invoices i JOIN customers c ON c.id = i.customer_id WHERE `+b.where(), b.args...).Scan(&total, &sum.TotalAmount, &sum.PaidAmount, &sum.Outstanding); err != nil {
		return nil, 0, sum, err
	}
	sum.InvoiceCount = total
	order := "i.invoice_date DESC, i.number DESC"
	switch f.Sort {
	case "invoice_date":
		order = "i.invoice_date, i.number"
	case "due_date":
		order = "i.due_date, i.number"
	case "-due_date":
		order = "i.due_date DESC, i.number DESC"
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s%s WHERE %s ORDER BY %s LIMIT %s OFFSET %s`, invoiceCols, invoiceFrom, b.where(), order, b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows, f.Today)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *inv)
	}
	return out, total, sum, rows.Err()
}

// getInvoice memuat invoice lengkap. forUpdate mengunci barisnya (pembayaran).
func (s *store) getInvoice(ctx context.Context, farmID, invID string, today time.Time, forUpdate bool) (*Invoice, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE OF i"
	}
	inv, err := scanInvoice(s.q(ctx).QueryRow(ctx, `SELECT `+invoiceCols+invoiceFrom+` WHERE i.farm_id = $1 AND i.id = $2`+lock, farmID, invID), today)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return inv, nil
}

// loadInvoiceDetail melengkapi items, biaya, pembayaran, dan tautan dokumen.
func (s *store) loadInvoiceDetail(ctx context.Context, inv *Invoice, farmID string, today time.Time) error {
	rows, err := s.q(ctx).Query(ctx, `SELECT id, coalesce(sales_order_item_id::text, ''), seq, item_type, title, coalesce(subtitle, ''), coalesce(livestock_id::text, ''), coalesce(eartag, ''),
			coalesce(category_name, ''), coalesce(breed_name, ''), coalesce(pen_name, ''), coalesce(block_code, ''), coalesce(stock_id::text, ''), coalesce(product_id::text, ''),
			coalesce(carcass_id::text, ''), qty::text, unit, weight_g, price_unit, unit_price, subtotal_amount
		FROM invoice_items WHERE invoice_id = $1 ORDER BY seq`, inv.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var it InvoiceItem
		var qty string
		if err := rows.Scan(&it.ID, &it.SalesOrderItemID, &it.Seq, &it.ItemType, &it.Title, &it.Subtitle, &it.LivestockID, &it.Eartag, &it.CategoryName, &it.BreedName,
			&it.PenName, &it.Block, &it.StockID, &it.ProductID, &it.CarcassID, &qty, &it.Unit, &it.WeightG, &it.PriceUnit, &it.UnitPrice, &it.Subtotal); err != nil {
			rows.Close()
			return err
		}
		it.QtyMilli = qtyFromNumeric(qty)
		inv.Items = append(inv.Items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	fr, err := s.q(ctx).Query(ctx, `SELECT kind, amount, coalesce(note, '') FROM invoice_fees WHERE invoice_id = $1`, inv.ID)
	if err != nil {
		return err
	}
	for fr.Next() {
		var f Fee
		if err := fr.Scan(&f.Kind, &f.Amount, &f.Note); err != nil {
			fr.Close()
			return err
		}
		inv.Fees = append(inv.Fees, f)
	}
	fr.Close()
	if err := fr.Err(); err != nil {
		return err
	}
	sortFees(inv.Fees)
	// kwitansi invoice ini
	inv.Receipt, err = s.link(ctx, `SELECT id, number, is_void, amount FROM receipts WHERE invoice_id = $1 AND NOT is_void ORDER BY created_at DESC LIMIT 1`, []any{inv.ID},
		func(r rowScanner) (*DocLink, error) {
			var l DocLink
			var void bool
			if err := r.Scan(&l.ID, &l.Number, &void, &l.Amount); err != nil {
				return nil, err
			}
			l.Status = receiptStatus(void, inv.BaseStatus, inv.Paid)
			return &l, nil
		})
	if err != nil {
		return err
	}
	pr, err := s.q(ctx).Query(ctx, `SELECT id, number, payment_date, method, coalesce(reference_number, ''), amount FROM payments
		WHERE invoice_id = $1 AND status = 'posted' ORDER BY payment_date, number`, inv.ID)
	if err != nil {
		return err
	}
	for pr.Next() {
		var pl PaymentLine
		if err := pr.Scan(&pl.ID, &pl.Number, &pl.PaymentDate, &pl.Method, &pl.ReferenceNumber, &pl.Amount); err != nil {
			pr.Close()
			return err
		}
		pl.PaymentDate = civil(pl.PaymentDate)
		if inv.Receipt != nil {
			pl.ReceiptID, pl.ReceiptNumber, pl.ReceiptStatus = inv.Receipt.ID, inv.Receipt.Number, inv.Receipt.Status
		}
		inv.Payments = append(inv.Payments, pl)
	}
	pr.Close()
	if err := pr.Err(); err != nil {
		return err
	}
	if inv.SalesOrderID != "" {
		inv.SalesOrder, err = s.link(ctx, `SELECT id, number, status FROM sales_orders WHERE id = $1`, []any{inv.SalesOrderID}, func(r rowScanner) (*DocLink, error) {
			var l DocLink
			return &l, r.Scan(&l.ID, &l.Number, &l.Status)
		})
		if err != nil {
			return err
		}
	}
	if inv.WeighNoteID != "" {
		inv.WeighNote, err = s.link(ctx, `SELECT id, number, status FROM weigh_notes WHERE id = $1`, []any{inv.WeighNoteID}, func(r rowScanner) (*DocLink, error) {
			var l DocLink
			return &l, r.Scan(&l.ID, &l.Number, &l.Status)
		})
		if err != nil {
			return err
		}
	}
	inv.DeliveryNote, err = s.link(ctx, `SELECT id, number, status FROM delivery_notes WHERE farm_id = $1 AND invoice_id = $2 ORDER BY (status = 'issued') DESC, created_at DESC LIMIT 1`, []any{farmID, inv.ID},
		func(r rowScanner) (*DocLink, error) {
			var l DocLink
			return &l, r.Scan(&l.ID, &l.Number, &l.Status)
		})
	if err != nil {
		return err
	}
	if inv.DeliveryNote != nil {
		inv.Shipment, err = s.link(ctx, `SELECT sh.id, coalesce(sh.number, d.number), sh.status FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id
			WHERE d.id = $1`, []any{inv.DeliveryNote.ID}, func(r rowScanner) (*DocLink, error) {
			var l DocLink
			return &l, r.Scan(&l.ID, &l.Number, &l.Status)
		})
	}
	return err
}

// --- kwitansi -----------------------------------------------------------------------------------------------------

// ReceiptFilter adalah saringan daftar kwitansi.
type ReceiptFilter struct {
	FarmID   string
	From, To time.Time
	Status   []string
	Q        string
	Today    time.Time
	Page
}

// ReceiptSummary: total_amount = Σ nominal tidak batal; paid_amount = Σ nominal berstatus paid.
type ReceiptSummary struct {
	ReceiptCount            int
	TotalAmount, PaidAmount int64
}

const receiptStatusExpr = `(CASE WHEN r.is_void OR i.status = 'cancelled' THEN 'cancelled' WHEN i.status = 'paid' THEN 'paid' WHEN i.paid_amount > 0 THEN 'down_payment' ELSE 'unpaid' END)`

func (s *store) listReceipts(ctx context.Context, f ReceiptFilter) ([]Receipt, int, ReceiptSummary, error) {
	b := &qb{}
	b.add("r.farm_id = ?", f.FarmID)
	b.dateRange("r.date", f.From, f.To)
	if len(f.Status) > 0 {
		b.add(receiptStatusExpr+" = ANY(?)", f.Status)
	}
	if f.Q != "" {
		p := b.arg(like(f.Q))
		b.conds = append(b.conds, "(r.number ILIKE "+p+" OR r.payer_name ILIKE "+p+" OR i.number ILIKE "+p+")")
	}
	var sum ReceiptSummary
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*),
			coalesce(sum(r.amount) FILTER (WHERE `+receiptStatusExpr+` <> 'cancelled'), 0)::bigint,
			coalesce(sum(r.amount) FILTER (WHERE `+receiptStatusExpr+` = 'paid'), 0)::bigint
		FROM receipts r JOIN invoices i ON i.id = r.invoice_id WHERE `+b.where(), b.args...).Scan(&total, &sum.TotalAmount, &sum.PaidAmount); err != nil {
		return nil, 0, sum, err
	}
	sum.ReceiptCount = total
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT r.id, r.number, %s, r.payer_name, r.date, r.amount, r.print_count, i.id, i.number, i.status, i.paid_amount, i.due_date
		FROM receipts r JOIN invoices i ON i.id = r.invoice_id WHERE %s ORDER BY r.date DESC, r.number DESC LIMIT %s OFFSET %s`,
		receiptStatusExpr, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []Receipt
	for rows.Next() {
		var r Receipt
		var invBase string
		var due time.Time
		if err := rows.Scan(&r.ID, &r.Number, &r.Status, &r.PayerName, &r.Date, &r.Amount, &r.PrintCount, &r.InvoiceID, &r.InvoiceNumber, &invBase, &r.InvoicePaid, &due); err != nil {
			return nil, 0, sum, err
		}
		r.Date = civil(r.Date)
		r.InvoiceStatus = effInvoiceStatus(invBase, due, f.Today)
		out = append(out, r)
	}
	return out, total, sum, rows.Err()
}
