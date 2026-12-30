package penjualan

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

const dnCols = `d.id, d.number, d.status, d.type, d.customer_id, c.name, d.date, d.destination, coalesce(d.destination_city, ''),
	coalesce(d.purpose, ''), coalesce(d.origin_unit, ''), coalesce(d.destination_unit, ''), coalesce(d.vehicle, ''), coalesce(d.plate_number, ''),
	coalesce(d.driver_name, ''), coalesce(d.note, ''), coalesce(d.void_reason, ''),
	coalesce(d.invoice_id::text, ''), coalesce(i.number, ''), coalesce(i.status, ''), i.due_date,
	coalesce(d.sales_order_id::text, ''), coalesce(so.number, ''), coalesce(so.status, ''),
	coalesce(sh.id::text, ''), coalesce(sh.number, ''), coalesce(sh.status, ''), sh.departed_at, sh.received_at,
	coalesce(d.created_by::text, ''), coalesce(u.name, ''),
	(SELECT count(*) FROM delivery_note_items x WHERE x.delivery_note_id = d.id),
	(SELECT coalesce(sum(x.qty), 0)::text FROM delivery_note_items x WHERE x.delivery_note_id = d.id),
	(SELECT coalesce(sum(x.weight_g), 0)::bigint FROM delivery_note_items x WHERE x.delivery_note_id = d.id), d.version`

const dnFrom = ` FROM delivery_notes d JOIN customers c ON c.id = d.customer_id LEFT JOIN invoices i ON i.id = d.invoice_id
	LEFT JOIN sales_orders so ON so.id = d.sales_order_id LEFT JOIN shipments sh ON sh.delivery_note_id = d.id LEFT JOIN users u ON u.id = d.created_by`

func scanDN(r rowScanner, today time.Time) (*DeliveryNote, error) {
	var d DeliveryNote
	var invBase string
	var due *time.Time
	var qty string
	if err := r.Scan(&d.ID, &d.Number, &d.Status, &d.Type, &d.CustomerID, &d.CustomerName, &d.Date, &d.Destination, &d.DestinationCity,
		&d.Purpose, &d.OriginUnit, &d.DestinationUnit, &d.Vehicle, &d.PlateNumber, &d.DriverName, &d.Note, &d.VoidReason,
		&d.InvoiceID, &d.InvoiceNumber, &invBase, &due, &d.SalesOrderID, &d.SalesOrderNumber, &d.SalesOrderStatus,
		&d.ShipmentID, &d.ShipmentNumber, &d.ShipmentStatus, &d.DepartedAt, &d.ReceivedAt, &d.CreatedByID, &d.CreatedByName,
		&d.LineCount, &qty, &d.TotalWeightG, &d.Version); err != nil {
		return nil, err
	}
	d.Date = civil(d.Date)
	d.TotalQtyMilli = qtyFromNumeric(qty)
	if invBase != "" && due != nil {
		d.InvoiceStatus = effInvoiceStatus(invBase, *due, today)
	}
	return &d, nil
}

// DNFilter adalah saringan daftar surat jalan.
type DNFilter struct {
	FarmID     string
	From, To   time.Time
	Type       string
	Status     []string
	Q          string
	CustomerID string
	Today      time.Time
	Page
}

func (s *store) listDeliveryNotes(ctx context.Context, f DNFilter) ([]DeliveryNote, int, error) {
	b := &qb{}
	b.add("d.farm_id = ?", f.FarmID)
	b.dateRange("d.date", f.From, f.To)
	if f.Type != "" {
		b.add("d.type = ?", f.Type)
	}
	if len(f.Status) > 0 {
		b.add("d.status = ANY(?)", f.Status)
	}
	if f.Q != "" {
		x := b.arg(like(f.Q))
		b.conds = append(b.conds, "(d.number ILIKE "+x+" OR c.name ILIKE "+x+" OR coalesce(d.driver_name, '') ILIKE "+x+" OR coalesce(d.vehicle, '') ILIKE "+x+" OR coalesce(d.plate_number, '') ILIKE "+x+")")
	}
	if f.CustomerID != "" {
		b.add("d.customer_id = ?", f.CustomerID)
	}
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM delivery_notes d JOIN customers c ON c.id = d.customer_id WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s%s WHERE %s ORDER BY d.date DESC, d.number DESC LIMIT %s OFFSET %s`, dnCols, dnFrom, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []DeliveryNote
	for rows.Next() {
		d, err := scanDN(rows, f.Today)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *d)
	}
	return out, total, rows.Err()
}

func (s *store) getDeliveryNote(ctx context.Context, farmID, dnID string, today time.Time) (*DeliveryNote, error) {
	d, err := scanDN(s.q(ctx).QueryRow(ctx, `SELECT `+dnCols+dnFrom+` WHERE d.farm_id = $1 AND d.id = $2`, farmID, dnID), today)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT id, coalesce(invoice_item_id::text, ''), seq, source_type, title, coalesce(subtitle, ''), coalesce(livestock_id::text, ''), coalesce(stock_id::text, ''),
			coalesce(product_id::text, ''), coalesce(carcass_id::text, ''), qty::text, unit, weight_g, coalesce(note, '') FROM delivery_note_items WHERE delivery_note_id = $1 ORDER BY seq`, dnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it DeliveryItem
		var qty string
		if err := rows.Scan(&it.ID, &it.InvoiceItemID, &it.Seq, &it.SourceType, &it.Title, &it.Subtitle, &it.LivestockID, &it.StockID, &it.ProductID, &it.CarcassID, &qty, &it.Unit, &it.WeightG, &it.Note); err != nil {
			return nil, err
		}
		it.QtyMilli = qtyFromNumeric(qty)
		d.Items = append(d.Items, it)
	}
	return d, rows.Err()
}

// insertDeliveryNote menyimpan surat jalan + baris + pengiriman not_departed (1:1).
func (s *store) insertDeliveryNote(ctx context.Context, d *DeliveryNote, farmID string, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	d.Number = num
	if _, err := s.q(ctx).Exec(ctx, `INSERT INTO delivery_notes (id, farm_id, number, status, type, invoice_id, sales_order_id, customer_id, date, destination, destination_city,
			purpose, origin_unit, destination_unit, vehicle, plate_number, driver_name, note, created_by)
		VALUES ($1,$2,$3,'issued',$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
		d.ID, farmID, d.Number, d.Type, nilIfEmpty(d.InvoiceID), nilIfEmpty(d.SalesOrderID), d.CustomerID, d.Date, d.Destination, nilIfEmpty(d.DestinationCity),
		nilIfEmpty(d.Purpose), nilIfEmpty(d.OriginUnit), nilIfEmpty(d.DestinationUnit), nilIfEmpty(d.Vehicle), nilIfEmpty(d.PlateNumber), nilIfEmpty(d.DriverName),
		nilIfEmpty(d.Note), nilIfEmpty(d.CreatedByID)); err != nil {
		return err
	}
	if err := s.insertDNItems(ctx, d, farmID); err != nil {
		return err
	}
	d.ShipmentID = id.New()
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO shipments (id, farm_id, delivery_note_id, status) VALUES ($1,$2,$3,'not_departed')`, d.ShipmentID, farmID, d.ID)
	return err
}

func (s *store) insertDNItems(ctx context.Context, d *DeliveryNote, farmID string) error {
	for i := range d.Items {
		it := &d.Items[i]
		it.ID = id.New()
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO delivery_note_items (id, farm_id, delivery_note_id, seq, invoice_item_id, source_type, title, subtitle, livestock_id, stock_id, product_id,
				carcass_id, qty, unit, weight_g, note)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::numeric / 1000,$14,$15,$16)`,
			it.ID, farmID, d.ID, i+1, nilIfEmpty(it.InvoiceItemID), it.SourceType, it.Title, nilIfEmpty(it.Subtitle), nilIfEmpty(it.LivestockID), nilIfEmpty(it.StockID),
			nilIfEmpty(it.ProductID), nilIfEmpty(it.CarcassID), it.QtyMilli, it.Unit, it.WeightG, nilIfEmpty(it.Note)); err != nil {
			return err
		}
	}
	return nil
}

// lockDeliveryNote mengunci surat jalan lalu pengirimannya (urutan sama dengan void/batal) dan memuat isi terkininya.
func (s *store) lockDeliveryNote(ctx context.Context, farmID, dnID string, today time.Time) (*DeliveryNote, error) {
	var x string
	if err := s.q(ctx).QueryRow(ctx, `SELECT id FROM delivery_notes WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, dnID).Scan(&x); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if _, err := s.q(ctx).Exec(ctx, `SELECT id FROM shipments WHERE farm_id = $1 AND delivery_note_id = $2 FOR UPDATE`, farmID, dnID); err != nil {
		return nil, err
	}
	return s.getDeliveryNote(ctx, farmID, dnID, today)
}

// updateDeliveryNote menyimpan header; replaceItems mengganti seluruh baris (hanya sebelum berangkat). false = versi basi.
func (s *store) updateDeliveryNote(ctx context.Context, d *DeliveryNote, farmID string, version int, replaceItems bool) (bool, error) {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE delivery_notes SET type = $4, customer_id = $5, date = $6, destination = $7, destination_city = $8, purpose = $9,
			origin_unit = $10, destination_unit = $11, vehicle = $12, plate_number = $13, driver_name = $14, note = $15, version = version + 1, updated_at = now()
		WHERE farm_id = $1 AND id = $2 AND version = $3`, farmID, d.ID, version, d.Type, d.CustomerID, d.Date, d.Destination, nilIfEmpty(d.DestinationCity),
		nilIfEmpty(d.Purpose), nilIfEmpty(d.OriginUnit), nilIfEmpty(d.DestinationUnit), nilIfEmpty(d.Vehicle), nilIfEmpty(d.PlateNumber), nilIfEmpty(d.DriverName),
		nilIfEmpty(d.Note))
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	if !replaceItems {
		return true, nil
	}
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM delivery_note_items WHERE farm_id = $1 AND delivery_note_id = $2`, farmID, d.ID); err != nil {
		return false, err
	}
	return true, s.insertDNItems(ctx, d, farmID)
}

// invoiceForDN memuat bahan prefill / validasi surat jalan dari invoice (terkunci bila forUpdate).
func (s *store) invoiceItemsForDN(ctx context.Context, invID string) ([]InvoiceItem, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT id, seq, item_type, title, coalesce(subtitle, ''), coalesce(livestock_id::text, ''), coalesce(eartag, ''), coalesce(category_name, ''), coalesce(breed_name, ''),
			coalesce(pen_name, ''), coalesce(block_code, ''), coalesce(stock_id::text, ''), coalesce(product_id::text, ''), coalesce(carcass_id::text, ''), qty::text, unit, weight_g
		FROM invoice_items WHERE invoice_id = $1 ORDER BY seq`, invID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InvoiceItem
	for rows.Next() {
		var it InvoiceItem
		var qty string
		if err := rows.Scan(&it.ID, &it.Seq, &it.ItemType, &it.Title, &it.Subtitle, &it.LivestockID, &it.Eartag, &it.CategoryName, &it.BreedName, &it.PenName, &it.Block,
			&it.StockID, &it.ProductID, &it.CarcassID, &qty, &it.Unit, &it.WeightG); err != nil {
			return nil, err
		}
		it.QtyMilli = qtyFromNumeric(qty)
		out = append(out, it)
	}
	return out, rows.Err()
}

// hasIssuedDN: invoice sudah punya surat jalan terbit selain exceptDN (kosong = tanpa pengecualian).
func (s *store) hasIssuedDN(ctx context.Context, invID, exceptDN string) (bool, error) {
	var ok bool
	err := s.q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM delivery_notes WHERE invoice_id = $1 AND status = 'issued' AND id::text <> $2)`, invID, exceptDN).Scan(&ok)
	return ok, err
}

// --- pengiriman -------------------------------------------------------------------------------------------------

const shCols = `sh.id, coalesce(sh.number, ''), sh.status, d.id, d.number, d.status, d.type, c.name, d.date, d.destination, coalesce(d.destination_city, ''),
	coalesce(d.driver_name, ''), coalesce(d.vehicle, ''), coalesce(d.plate_number, ''),
	(SELECT coalesce(sum(x.qty), 0)::text FROM delivery_note_items x WHERE x.delivery_note_id = d.id),
	(SELECT coalesce(sum(x.weight_g), 0)::bigint FROM delivery_note_items x WHERE x.delivery_note_id = d.id),
	sh.received_qty::text, sh.received_weight_g, sh.qty_diff::text, sh.weight_diff_g, sh.has_variance, coalesce(sh.variance_number, ''),
	coalesce(d.invoice_id::text, ''), coalesce(i.number, ''), coalesce(i.status, ''), i.due_date, coalesce(d.sales_order_id::text, ''), coalesce(so.number, ''), coalesce(so.status, ''),
	sh.departed_at, sh.received_at, coalesce(sh.recipient_name, ''), coalesce(sh.receive_note, ''), coalesce(d.note, ''), coalesce(d.created_by::text, ''), coalesce(u.name, ''),
	coalesce(sh.receive_mode, '')`

const shFrom = ` FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id JOIN customers c ON c.id = d.customer_id
	LEFT JOIN invoices i ON i.id = d.invoice_id LEFT JOIN sales_orders so ON so.id = d.sales_order_id LEFT JOIN users u ON u.id = d.created_by`

func scanShipment(r rowScanner, today time.Time) (*Shipment, error) {
	var sh Shipment
	var shipQty string
	var recQty, diffQty *string
	var invBase string
	var due *time.Time
	if err := r.Scan(&sh.ID, &sh.Number, &sh.Status, &sh.DeliveryNoteID, &sh.DeliveryNoteNumber, &sh.DeliveryNoteStatus, &sh.Type, &sh.CustomerName, &sh.Date,
		&sh.Destination, &sh.DestinationCity, &sh.DriverName, &sh.Vehicle, &sh.PlateNumber, &shipQty, &sh.ShippedWeightG,
		&recQty, &sh.ReceivedWeightG, &diffQty, &sh.WeightDiffG, &sh.HasVariance, &sh.VarianceNumber,
		&sh.InvoiceID, &sh.InvoiceNumber, &invBase, &due, &sh.SalesOrderID, &sh.SalesOrderNumber, &sh.SalesOrderStatus,
		&sh.DepartedAt, &sh.ReceivedAt, &sh.RecipientName, &sh.ReceiveNote, &sh.Note, &sh.CreatedByID, &sh.CreatedByName, &sh.ReceiveMode); err != nil {
		return nil, err
	}
	sh.Date = civil(sh.Date)
	sh.ShippedQtyMilli = qtyFromNumeric(shipQty)
	if recQty != nil {
		v := qtyFromNumeric(*recQty)
		sh.ReceivedQtyMilli = &v
	}
	if diffQty != nil {
		v := qtyFromNumeric(*diffQty)
		sh.QtyDiffMilli = &v
	}
	if invBase != "" && due != nil {
		sh.InvoiceStatus = effInvoiceStatus(invBase, *due, today)
	}
	return &sh, nil
}

// ShipmentFilter adalah saringan daftar pengiriman.
type ShipmentFilter struct {
	FarmID     string
	From, To   time.Time
	Status     []string
	Q          string
	CustomerID string
	Today      time.Time
	Page
}

// ShipmentSummary: tiga kartu KPI (tidak ikut saringan status).
type ShipmentSummary struct{ NotDeparted, InTransit, Received int }

func (s *store) listShipments(ctx context.Context, f ShipmentFilter) ([]Shipment, int, ShipmentSummary, error) {
	base := &qb{}
	base.add("sh.farm_id = ?", f.FarmID)
	base.dateRange("d.date", f.From, f.To)
	if f.Q != "" {
		x := base.arg(like(f.Q))
		base.conds = append(base.conds, "(d.number ILIKE "+x+" OR c.name ILIKE "+x+" OR coalesce(d.driver_name, '') ILIKE "+x+" OR coalesce(d.vehicle, '') ILIKE "+x+" OR coalesce(d.plate_number, '') ILIKE "+x+")")
	}
	if f.CustomerID != "" {
		base.add("d.customer_id = ?", f.CustomerID)
	}
	var sum ShipmentSummary
	live := base.clone()
	live.conds = append(live.conds, "d.status = 'issued' AND sh.status <> 'cancelled'")
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FILTER (WHERE sh.status = 'not_departed'), count(*) FILTER (WHERE sh.status = 'in_transit'),
			count(*) FILTER (WHERE sh.status IN ('received', 'completed'))
		FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id JOIN customers c ON c.id = d.customer_id WHERE `+live.where(), live.args...).
		Scan(&sum.NotDeparted, &sum.InTransit, &sum.Received); err != nil {
		return nil, 0, sum, err
	}
	b := base.clone()
	wantCancelled := false
	for _, st := range f.Status {
		if st == ShCancelled {
			wantCancelled = true
		}
	}
	if !wantCancelled {
		b.conds = append(b.conds, "d.status = 'issued' AND sh.status <> 'cancelled'")
	}
	if len(f.Status) > 0 {
		b.add("sh.status = ANY(?)", f.Status)
	}
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM shipments sh JOIN delivery_notes d ON d.id = sh.delivery_note_id JOIN customers c ON c.id = d.customer_id WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, sum, err
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s%s WHERE %s ORDER BY d.date DESC, d.number DESC LIMIT %s OFFSET %s`, shCols, shFrom, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []Shipment
	for rows.Next() {
		sh, err := scanShipment(rows, f.Today)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *sh)
	}
	return out, total, sum, rows.Err()
}

// getShipment memuat pengiriman lengkap (baris + penerimaan per item). forUpdate mengunci baris pengiriman.
func (s *store) getShipment(ctx context.Context, farmID, shID string, today time.Time, forUpdate bool) (*Shipment, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE OF sh"
	}
	sh, err := scanShipment(s.q(ctx).QueryRow(ctx, `SELECT `+shCols+shFrom+` WHERE sh.farm_id = $1 AND sh.id = $2`+lock, farmID, shID), today)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return sh, s.loadShipmentItems(ctx, sh)
}

func (s *store) getShipmentByDN(ctx context.Context, farmID, dnID string) (string, error) {
	var shID string
	err := s.q(ctx).QueryRow(ctx, `SELECT id FROM shipments WHERE farm_id = $1 AND delivery_note_id = $2`, farmID, dnID).Scan(&shID)
	if err != nil {
		if db.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return shID, nil
}

func (s *store) loadShipmentItems(ctx context.Context, sh *Shipment) error {
	rows, err := s.q(ctx).Query(ctx, `SELECT x.id, x.seq, x.title, coalesce(x.subtitle, ''), x.unit, x.qty::text, x.weight_g, sr.received_qty::text, sr.received_weight_g
		FROM delivery_note_items x LEFT JOIN shipment_receipts sr ON sr.delivery_note_item_id = x.id AND sr.shipment_id = $2
		WHERE x.delivery_note_id = $1 ORDER BY x.seq`, sh.DeliveryNoteID, sh.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	sh.Items = nil
	for rows.Next() {
		var it ShipmentItem
		var qty string
		var rq *string
		if err := rows.Scan(&it.ID, &it.Seq, &it.Title, &it.Subtitle, &it.Unit, &qty, &it.ShippedWeightG, &rq, &it.ReceivedWeightG); err != nil {
			return err
		}
		it.ShippedQtyMilli = qtyFromNumeric(qty)
		if rq != nil {
			v := qtyFromNumeric(*rq)
			it.ReceivedQtyMilli = &v
		}
		sh.Items = append(sh.Items, it)
	}
	return rows.Err()
}

// shipping state transitions ---------------------------------------------------------------------------------

func (s *store) markDeparted(ctx context.Context, shID, number string, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `UPDATE shipments SET status = 'in_transit', number = $2, departed_at = $3 WHERE id = $1`, shID, number, at)
	return err
}

func (s *store) markCompleted(ctx context.Context, shID string, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `UPDATE shipments SET status = 'completed', completed_at = $2 WHERE id = $1`, shID, at)
	return err
}

// receiveInput adalah hasil hitung penerimaan yang disimpan.
type receiveInput struct {
	At             time.Time
	Recipient      string
	Mode           string
	Note           string
	RecvQtyMilli   int64
	RecvWeightG    int64
	QtyDiffMilli   int64
	WeightDiffG    int64
	HasVariance    bool
	VarianceNumber string
	PerItem        map[string][2]int64 // item_id → {qty milli, gram}
}

func (s *store) markReceived(ctx context.Context, shID, farmID string, r receiveInput) error {
	if _, err := s.q(ctx).Exec(ctx, `UPDATE shipments SET status = 'received', received_at = $2, recipient_name = $3, receive_mode = $4, receive_note = $5,
			received_qty = $6::numeric / 1000, received_weight_g = $7, qty_diff = $8::numeric / 1000, weight_diff_g = $9, has_variance = $10, variance_number = $11 WHERE id = $1`,
		shID, r.At, r.Recipient, r.Mode, nilIfEmpty(r.Note), r.RecvQtyMilli, r.RecvWeightG, r.QtyDiffMilli, r.WeightDiffG, r.HasVariance, nilIfEmpty(r.VarianceNumber)); err != nil {
		return err
	}
	for itemID, v := range r.PerItem {
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO shipment_receipts (id, farm_id, shipment_id, delivery_note_item_id, received_qty, received_weight_g)
			VALUES ($1,$2,$3,$4,$5::numeric / 1000,$6)`, id.New(), farmID, shID, itemID, v[0], v[1]); err != nil {
			return err
		}
	}
	return nil
}
