package penjualan

import (
	"context"
	"fmt"
	"slices"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/salesfee"
)

// nilUUID dipakai bila tidak ada baris yang dikecualikan.
const nilUUID = "00000000-0000-0000-0000-000000000000"

const soCols = `so.id, so.farm_id, so.number, so.status, so.customer_id, c.name, c.is_active, so.order_date, so.sale_type, so.price_basis,
	so.base_price, coalesce(so.customer_po, ''), coalesce(so.note, ''), coalesce(so.sales_batch_number, ''),
	so.subtotal_amount, so.extra_cost_amount, so.total_amount, so.total_qty::text, coalesce(so.qty_unit, ''), so.total_weight_g,
	so.has_weight_override, EXISTS (SELECT 1 FROM invoices x WHERE x.sales_order_id = so.id), so.submitted_at, so.cancelled_at,
	coalesce(so.created_by::text, ''), coalesce(u.name, ''), so.created_at, so.updated_at, so.version`

const soFrom = ` FROM sales_orders so JOIN customers c ON c.id = so.customer_id LEFT JOIN users u ON u.id = so.created_by`

func scanSO(r rowScanner) (*SalesOrder, error) {
	var so SalesOrder
	var qty string
	if err := r.Scan(&so.ID, &so.FarmID, &so.Number, &so.Status, &so.CustomerID, &so.CustomerName, &so.CustomerActive, &so.OrderDate,
		&so.SaleType, &so.PriceBasis, &so.BasePrice, &so.CustomerPO, &so.Note, &so.SalesBatchNumber,
		&so.SubtotalAmount, &so.ExtraCostAmount, &so.TotalAmount, &qty, &so.QtyUnit, &so.TotalWeightG,
		&so.HasWeightOverride, &so.HasDocuments, &so.SubmittedAt, &so.CancelledAt,
		&so.CreatedByID, &so.CreatedByName, &so.CreatedAt, &so.UpdatedAt, &so.Version); err != nil {
		return nil, err
	}
	so.TotalQtyMilli = qtyFromNumeric(qty)
	so.OrderDate = civil(so.OrderDate)
	return &so, nil
}

const itemCols = `it.id, it.item_type, it.title, coalesce(it.subtitle, ''), coalesce(it.livestock_id::text, ''), coalesce(it.eartag, ''),
	coalesce(it.category_name, ''), coalesce(it.breed_name, ''), coalesce(it.pen_name, ''), coalesce(it.block_code, ''),
	coalesce(it.stock_id::text, ''), coalesce(it.product_id::text, ''), coalesce(it.carcass_id::text, ''), coalesce(it.service_id::text, ''),
	coalesce(it.description, ''), it.qty::text, it.unit, it.weight_g, it.last_weight_g, it.is_weight_overridden, it.price_unit,
	it.unit_price, it.price_source, it.subtotal_amount, it.expires_on`

func scanItem(r rowScanner) (*SOItem, error) {
	var it SOItem
	var qty string
	if err := r.Scan(&it.ID, &it.Type, &it.Title, &it.Subtitle, &it.LivestockID, &it.Eartag, &it.CategoryName, &it.BreedName, &it.PenName, &it.Block,
		&it.StockID, &it.ProductID, &it.CarcassID, &it.ServiceID, &it.Description, &qty, &it.Unit, &it.WeightG, &it.LastWeightG,
		&it.WeightOverridden, &it.PriceUnit, &it.UnitPrice, &it.PriceSource, &it.Subtotal, &it.ExpiresOn); err != nil {
		return nil, err
	}
	it.QtyMilli = qtyFromNumeric(qty)
	it.ExpiresOn = civilPtr(it.ExpiresOn)
	return &it, nil
}

// getSO memuat order lengkap (baris + biaya). forUpdate mengunci baris header.
func (s *store) getSO(ctx context.Context, farmID, soID string, forUpdate bool) (*SalesOrder, error) {
	lock := ""
	if forUpdate {
		lock = " FOR UPDATE OF so"
	}
	so, err := scanSO(s.q(ctx).QueryRow(ctx, `SELECT `+soCols+soFrom+` WHERE so.farm_id = $1 AND so.id = $2`+lock, farmID, soID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT `+itemCols+` FROM sales_order_items it WHERE it.sales_order_id = $1 ORDER BY it.seq`, soID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		so.Items = append(so.Items, *it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	fr, err := s.q(ctx).Query(ctx, `SELECT kind, amount, coalesce(note, '') FROM sales_order_fees WHERE sales_order_id = $1`, soID)
	if err != nil {
		return nil, err
	}
	defer fr.Close()
	for fr.Next() {
		var f Fee
		if err := fr.Scan(&f.Kind, &f.Amount, &f.Note); err != nil {
			return nil, err
		}
		so.Fees = append(so.Fees, f)
	}
	sortFees(so.Fees)
	return so, fr.Err()
}

func sortFees(f []Fee) {
	slices.SortStableFunc(f, func(a, b Fee) int { return salesfee.Rank(a.Kind) - salesfee.Rank(b.Kind) })
}

// insertSO menyimpan header + baris + biaya. Nomor dibuat di sini (docseq, tanggal order).
func (s *store) insertSO(ctx context.Context, so *SalesOrder, nextNumber func() (string, error)) error {
	num, err := nextNumber()
	if err != nil {
		return err
	}
	so.Number = num
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO sales_orders
		(id, farm_id, number, status, customer_id, order_date, sale_type, price_basis, base_price, customer_po, note,
		 subtotal_amount, extra_cost_amount, total_amount, total_qty, qty_unit, total_weight_g, has_weight_override, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15::numeric / 1000,$16,$17,$18,$19)`,
		so.ID, so.FarmID, so.Number, so.Status, so.CustomerID, so.OrderDate, so.SaleType, so.PriceBasis, so.BasePrice,
		nilIfEmpty(so.CustomerPO), nilIfEmpty(so.Note), so.SubtotalAmount, so.ExtraCostAmount, so.TotalAmount, so.TotalQtyMilli,
		nilIfEmpty(so.QtyUnit), so.TotalWeightG, so.HasWeightOverride, nilIfEmpty(so.CreatedByID))
	if err != nil {
		return err
	}
	if err := s.insertItems(ctx, so); err != nil {
		return err
	}
	if err := s.insertFees(ctx, so); err != nil {
		return err
	}
	return s.q(ctx).QueryRow(ctx, `SELECT created_at, updated_at, version FROM sales_orders WHERE id = $1`, so.ID).Scan(&so.CreatedAt, &so.UpdatedAt, &so.Version)
}

func (s *store) insertItems(ctx context.Context, so *SalesOrder) error {
	for i := range so.Items {
		it := &so.Items[i]
		if it.ID == "" {
			it.ID = id.New()
		}
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO sales_order_items
			(id, farm_id, sales_order_id, seq, item_type, title, subtitle, livestock_id, eartag, category_name, breed_name, pen_name, block_code,
			 stock_id, product_id, carcass_id, service_id, description, qty, unit, weight_g, last_weight_g, is_weight_overridden,
			 price_unit, unit_price, price_source, subtotal_amount, expires_on)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19::numeric / 1000,$20,$21,$22,$23,$24,$25,$26,$27,$28)`,
			it.ID, so.FarmID, so.ID, i+1, it.Type, it.Title, nilIfEmpty(it.Subtitle), nilIfEmpty(it.LivestockID), nilIfEmpty(it.Eartag),
			nilIfEmpty(it.CategoryName), nilIfEmpty(it.BreedName), nilIfEmpty(it.PenName), nilIfEmpty(it.Block),
			nilIfEmpty(it.StockID), nilIfEmpty(it.ProductID), nilIfEmpty(it.CarcassID), nilIfEmpty(it.ServiceID), nilIfEmpty(it.Description),
			it.QtyMilli, it.Unit, it.WeightG, it.LastWeightG, it.WeightOverridden, it.PriceUnit, it.UnitPrice, it.PriceSource, it.Subtotal, it.ExpiresOn); err != nil {
			return err
		}
	}
	return nil
}

func (s *store) insertFees(ctx context.Context, so *SalesOrder) error {
	for _, f := range so.Fees {
		if _, err := s.q(ctx).Exec(ctx, `INSERT INTO sales_order_fees (id, farm_id, sales_order_id, kind, amount, note) VALUES ($1,$2,$3,$4,$5,$6)`,
			id.New(), so.FarmID, so.ID, f.Kind, f.Amount, nilIfEmpty(f.Note)); err != nil {
			return err
		}
	}
	return nil
}

// saveSO menyimpan perubahan draft (header, baris, biaya diganti seluruhnya) bila versi cocok.
func (s *store) saveSO(ctx context.Context, so *SalesOrder, expect int) (bool, error) {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE sales_orders SET customer_id = $3, order_date = $4, sale_type = $5, price_basis = $6, base_price = $7,
			customer_po = $8, note = $9, subtotal_amount = $10, extra_cost_amount = $11, total_amount = $12, total_qty = $13::numeric / 1000,
			qty_unit = $14, total_weight_g = $15, has_weight_override = $16, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $17`,
		so.ID, so.FarmID, so.CustomerID, so.OrderDate, so.SaleType, so.PriceBasis, so.BasePrice, nilIfEmpty(so.CustomerPO), nilIfEmpty(so.Note),
		so.SubtotalAmount, so.ExtraCostAmount, so.TotalAmount, so.TotalQtyMilli, nilIfEmpty(so.QtyUnit), so.TotalWeightG, so.HasWeightOverride, expect)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM sales_order_items WHERE sales_order_id = $1`, so.ID); err != nil {
		return false, err
	}
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM sales_order_fees WHERE sales_order_id = $1`, so.ID); err != nil {
		return false, err
	}
	for i := range so.Items {
		so.Items[i].ID = ""
	}
	if err := s.insertItems(ctx, so); err != nil {
		return false, err
	}
	if err := s.insertFees(ctx, so); err != nil {
		return false, err
	}
	return true, s.q(ctx).QueryRow(ctx, `SELECT updated_at, version FROM sales_orders WHERE id = $1`, so.ID).Scan(&so.UpdatedAt, &so.Version)
}

// setSOStatus mengubah status (dan cap waktu bila diminta) tanpa menyentuh isi.
func (s *store) setSOStatus(ctx context.Context, soID, status string, submittedAt *time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `UPDATE sales_orders SET status = $2, submitted_at = coalesce($3, submitted_at),
		completed_at = CASE WHEN $2 = 'completed' THEN now() ELSE completed_at END, version = version + 1, updated_at = now() WHERE id = $1`,
		soID, status, submittedAt)
	return err
}

// --- daftar ------------------------------------------------------------------------------------------------

// SOFilter adalah saringan daftar sales order.
type SOFilter struct {
	FarmID     string
	From, To   time.Time
	Status     []string
	Q          string
	CustomerID string
	SaleType   string
	Page
}

// SOSummary: ikut semua saringan; batal tidak dijumlahkan kecuali dipilih eksplisit (A-13).
type SOSummary struct {
	OrderCount   int
	TotalWeightG int64
	TotalAmount  int64
}

func (s *store) listSO(ctx context.Context, f SOFilter) ([]SalesOrder, int, SOSummary, error) {
	b := &qb{}
	b.add("so.farm_id = ?", f.FarmID)
	b.dateRange("so.order_date", f.From, f.To)
	explicitCancelled := false
	if len(f.Status) > 0 {
		b.add("so.status = ANY(?)", f.Status)
		for _, st := range f.Status {
			if st == SOCancelled {
				explicitCancelled = true
			}
		}
	}
	if f.Q != "" {
		p := b.arg(like(f.Q))
		b.conds = append(b.conds, "(so.number ILIKE "+p+" OR c.name ILIKE "+p+" OR coalesce(so.customer_po, '') ILIKE "+p+")")
	}
	if f.CustomerID != "" {
		b.add("so.customer_id = ?", f.CustomerID)
	}
	if f.SaleType != "" {
		b.add("so.sale_type = ?", f.SaleType)
	}
	var sum SOSummary
	var total int
	if err := s.q(ctx).QueryRow(ctx, fmt.Sprintf(`SELECT count(*),
			coalesce(sum(so.total_weight_g) FILTER (WHERE so.status <> 'cancelled' OR %v), 0)::bigint,
			coalesce(sum(so.total_amount) FILTER (WHERE so.status <> 'cancelled' OR %v), 0)::bigint
		FROM sales_orders so JOIN customers c ON c.id = so.customer_id WHERE %s`, explicitCancelled, explicitCancelled, b.where()), b.args...).
		Scan(&total, &sum.TotalWeightG, &sum.TotalAmount); err != nil {
		return nil, 0, sum, err
	}
	sum.OrderCount = total
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %s%s WHERE %s ORDER BY so.order_date DESC, so.number DESC LIMIT %s OFFSET %s`,
		soCols, soFrom, b.where(), b.arg(f.Limit+1), b.arg(f.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []SalesOrder
	for rows.Next() {
		so, err := scanSO(rows)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *so)
	}
	return out, total, sum, rows.Err()
}

// --- kunci & reservasi ---------------------------------------------------------------------------------------

// lockedBy mengembalikan subset ids yang sudah ada di SO aktif lain (selain exclude). kolom = livestock_id | carcass_id.
func (s *store) lockedBy(ctx context.Context, farmID, column string, ids []string, exclude string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	if exclude == "" {
		exclude = nilUUID
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %[1]s::text FROM sales_order_items WHERE farm_id = $1 AND is_active AND %[1]s::text = ANY($2::text[]) AND sales_order_id <> $3`, column), farmID, ids, exclude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}

// lockedIDs mengembalikan semua id (livestock_id | carcass_id) yang terkunci di SO aktif selain exclude.
func (s *store) lockedIDs(ctx context.Context, farmID, column, exclude string) ([]string, error) {
	if exclude == "" {
		exclude = nilUUID
	}
	rows, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT %[1]s::text FROM sales_order_items WHERE farm_id = $1 AND is_active AND %[1]s IS NOT NULL AND sales_order_id <> $2`, column), farmID, exclude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// reservedWeightG = bobot stok (LOT) yang dipesan SO berstatus processing (belum berangkat), selain exclude.
func (s *store) reservedWeightG(ctx context.Context, farmID, stockID, exclude string) (int64, error) {
	if exclude == "" {
		exclude = nilUUID
	}
	var n int64
	err := s.q(ctx).QueryRow(ctx, `SELECT coalesce(sum(it.weight_g), 0)::bigint FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id
		WHERE it.farm_id = $1 AND it.stock_id = $2 AND so.status = 'processing' AND so.id <> $3`, farmID, stockID, exclude).Scan(&n)
	return n, err
}

// reservedQtyMilli = qty produk satuan yang dipesan SO berstatus processing, selain exclude.
func (s *store) reservedQtyMilli(ctx context.Context, farmID, productID, exclude string) (int64, error) {
	if exclude == "" {
		exclude = nilUUID
	}
	var n string
	err := s.q(ctx).QueryRow(ctx, `SELECT coalesce(sum(it.qty), 0)::text FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id
		WHERE it.farm_id = $1 AND it.product_id = $2 AND it.item_type = 'product_unit' AND so.status = 'processing' AND so.id <> $3`, farmID, productID, exclude).Scan(&n)
	return qtyFromNumeric(n), err
}

// --- master jasa ---------------------------------------------------------------------------------------------

// findService mencari jasa aktif; includeInactive hanya untuk submit SO yang sudah diajukan (barisnya tidak dapat diganti lagi).
func (s *store) findService(ctx context.Context, farmID, serviceID string, includeInactive bool) (*ServiceCatalogItem, error) {
	var sc ServiceCatalogItem
	err := s.q(ctx).QueryRow(ctx, `SELECT id, kind, name, unit, default_price FROM sales_services WHERE farm_id = $1 AND id = $2 AND (is_active OR $3)`, farmID, serviceID, includeInactive).
		Scan(&sc.ID, &sc.Kind, &sc.Name, &sc.Unit, &sc.DefaultPrice)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &sc, nil
}

func (s *store) listCatalog(ctx context.Context, farmID string) ([]ServiceCatalogItem, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT id, kind, name, unit, default_price FROM sales_services WHERE farm_id = $1 AND is_active ORDER BY kind, name`, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ServiceCatalogItem{}
	for rows.Next() {
		var sc ServiceCatalogItem
		if err := rows.Scan(&sc.ID, &sc.Kind, &sc.Name, &sc.Unit, &sc.DefaultPrice); err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

// serviceKinds memetakan service_id → kind untuk baris yang dimuat dari basis data.
func (s *store) serviceKinds(ctx context.Context, so *SalesOrder) error {
	for i := range so.Items {
		if so.Items[i].ServiceID == "" {
			continue
		}
		var k string
		if err := s.q(ctx).QueryRow(ctx, `SELECT kind FROM sales_services WHERE id = $1`, so.Items[i].ServiceID).Scan(&k); err != nil {
			return err
		}
		so.Items[i].ServiceKind = k
	}
	return nil
}
