package gudang

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ---------------------------------------------------------------------------------------------
// Karkas
// ---------------------------------------------------------------------------------------------

const carcassSelect = `
	SELECT c.id, c.number, c.eartag, c.status, c.slaughter_date, c.live_weight_g, c.carcass_weight_g,
	       l.id, l.code, w.id, w.name, c.livestock_id, b.id, b.number, c.received_on, coalesce(c.product_stock_id::text, '')
	FROM carcasses c
	JOIN slaughter_batches b ON b.id = c.slaughter_batch_id
	LEFT JOIN storage_locations l ON l.id = c.location_id
	LEFT JOIN warehouses w ON w.id = l.warehouse_id`

func scanCarcass(r rowScanner) (*Carcass, error) {
	var (
		c                  Carcass
		lID, lCode, wi, wn *string
	)
	if err := r.Scan(&c.ID, &c.Number, &c.Eartag, &c.Status, &c.SlaughterDate, &c.LiveWeightG, &c.CarcassWeightG,
		&lID, &lCode, &wi, &wn, &c.LivestockID, &c.Batch.ID, &c.Batch.Number, &c.ReceivedOn, &c.StockID); err != nil {
		return nil, err
	}
	c.Location = locRef(lID, lCode, wi, wn)
	return &c, nil
}

// CarcassFilter adalah saringan daftar karkas.
type CarcassFilter struct {
	FarmID   string
	Status   []string
	Q        string
	From, To time.Time
	BatchID  string
	Asc      bool
	Limit    int
	Offset   int
}

func (s *Store) ListCarcasses(ctx context.Context, f CarcassFilter) ([]Carcass, int, error) {
	q := s.d.Q(ctx)
	args := []any{f.FarmID}
	where := "c.farm_id = $1"
	add := func(cond string, v ...any) {
		for _, x := range v {
			args = append(args, x)
			cond = strings.Replace(cond, "?", fmt.Sprintf("$%d", len(args)), 1)
		}
		where += " AND " + cond
	}
	if len(f.Status) > 0 {
		add("c.status = ANY(?)", f.Status)
	}
	if f.Q != "" {
		add("(c.eartag ILIKE ? OR c.number ILIKE ?)", "%"+escapeLike(f.Q)+"%", "%"+escapeLike(f.Q)+"%")
	}
	if !f.From.IsZero() {
		add("c.slaughter_date BETWEEN ? AND ?", f.From, f.To)
	}
	if f.BatchID != "" {
		add("c.slaughter_batch_id = ?", f.BatchID)
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM carcasses c WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	dir := "DESC"
	if f.Asc {
		dir = "ASC"
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := q.Query(ctx, carcassSelect+" WHERE "+where+fmt.Sprintf(" ORDER BY c.slaughter_date %s, c.number %s LIMIT $%d OFFSET $%d", dir, dir, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Carcass
	for rows.Next() {
		c, err := scanCarcass(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *c)
	}
	return out, total, rows.Err()
}

// CarcassSummary adalah strip AFMS-405 (tidak ikut saringan).
type CarcassSummary struct {
	InStockCount, NotStoredCount int
	InStockWeightG               int64
}

func (s *Store) CarcassSummary(ctx context.Context, farmID string) (CarcassSummary, error) {
	var sm CarcassSummary
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FILTER (WHERE status IN ('fresh', 'stored')),
			coalesce(sum(carcass_weight_g) FILTER (WHERE status IN ('fresh', 'stored')), 0),
			count(*) FILTER (WHERE status = 'fresh')
		FROM carcasses WHERE farm_id = $1`, farmID).Scan(&sm.InStockCount, &sm.InStockWeightG, &sm.NotStoredCount)
	return sm, err
}

func (s *Store) GetCarcass(ctx context.Context, farmID, carcassID string) (*Carcass, error) {
	if !id.Valid(carcassID) {
		return nil, nil
	}
	c, err := scanCarcass(s.d.Q(ctx).QueryRow(ctx, carcassSelect+` WHERE c.farm_id = $1 AND c.id = $2`, farmID, carcassID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return c, nil
}

// ReceivableCarcasses = karkas fresh milik batch (belum diterima).
func (s *Store) ReceivableCarcasses(ctx context.Context, farmID, batchID string) ([]Carcass, error) {
	rows, err := s.d.Q(ctx).Query(ctx, carcassSelect+` WHERE c.farm_id = $1 AND c.slaughter_batch_id = $2 AND c.status = 'fresh' ORDER BY c.number`, farmID, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Carcass
	for rows.Next() {
		c, err := scanCarcass(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// LockCarcasses mengunci karkas menurut ID (urut ID, cegah deadlock) dan mengembalikan yang ada di farm & batch.
func (s *Store) LockCarcasses(ctx context.Context, farmID, batchID string, ids []string) (map[string]*Carcass, error) {
	rows, err := s.d.Q(ctx).Query(ctx, carcassSelect+` WHERE c.farm_id = $1 AND c.slaughter_batch_id = $2 AND c.id::text = ANY($3) ORDER BY c.id FOR UPDATE OF c`, farmID, batchID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*Carcass{}
	for rows.Next() {
		c, err := scanCarcass(rows)
		if err != nil {
			return nil, err
		}
		out[c.ID] = c
	}
	return out, rows.Err()
}

// CarcassSources memuat karkas sumber sebuah stok.
func (s *Store) CarcassSources(ctx context.Context, stockID string) ([]SourceCarcass, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT c.id, c.number, c.eartag, c.slaughter_date, c.carcass_weight_g, c.livestock_id
		FROM product_stock_carcasses sc JOIN carcasses c ON c.id = sc.carcass_id WHERE sc.product_stock_id = $1 ORDER BY c.number`, stockID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceCarcass
	for rows.Next() {
		var c SourceCarcass
		if err := rows.Scan(&c.ID, &c.Number, &c.Eartag, &c.SlaughterDate, &c.CarcassWeightG, &c.LivestockID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------------------------
// Master: jenis produk, lokasi
// ---------------------------------------------------------------------------------------------

const ptSelect = `SELECT id, code, name, category_name, unit, shelf_life_days, is_default_carcass_product FROM product_types`

func scanPT(r rowScanner) (*ProductType, error) {
	var p ProductType
	if err := r.Scan(&p.ID, &p.Code, &p.Name, &p.CategoryName, &p.Unit, &p.ShelfLifeDays, &p.IsDefaultCarcassProduct); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetProductType mengembalikan jenis produk aktif; nil, nil bila tidak ada.
func (s *Store) GetProductType(ctx context.Context, farmID, ptID string) (*ProductType, error) {
	if !id.Valid(ptID) {
		return nil, nil
	}
	p, err := scanPT(s.d.Q(ctx).QueryRow(ctx, ptSelect+` WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, ptID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (s *Store) DefaultCarcassProduct(ctx context.Context, farmID string) (*ProductType, error) {
	p, err := scanPT(s.d.Q(ctx).QueryRow(ctx, ptSelect+` WHERE farm_id = $1 AND is_active AND is_default_carcass_product ORDER BY name LIMIT 1`, farmID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

// ListProductTypes untuk lookup.
func (s *Store) ListProductTypes(ctx context.Context, farmID, q, category string, limit, offset int) ([]ProductType, int, error) {
	args := []any{farmID}
	where := "farm_id = $1 AND is_active"
	if q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		where += fmt.Sprintf(" AND (name ILIKE $%d OR code ILIKE $%d)", len(args), len(args))
	}
	if category != "" {
		args = append(args, category)
		where += fmt.Sprintf(" AND lower(category_name) = lower($%d)", len(args))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM product_types WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, offset)
	rows, err := s.d.Q(ctx).Query(ctx, ptSelect+" WHERE "+where+fmt.Sprintf(" ORDER BY name, code LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []ProductType
	for rows.Next() {
		p, err := scanPT(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	return out, total, rows.Err()
}

// GetLocation mengembalikan lokasi rak aktif; nil, nil bila tidak ada.
func (s *Store) GetLocation(ctx context.Context, farmID, locID string) (*LocationRef, error) {
	if !id.Valid(locID) {
		return nil, nil
	}
	var l LocationRef
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT l.id, l.code, w.id, w.name FROM storage_locations l JOIN warehouses w ON w.id = l.warehouse_id
		WHERE l.farm_id = $1 AND l.id = $2 AND l.is_active AND w.is_active`, farmID, locID).Scan(&l.ID, &l.Code, &l.WarehouseID, &l.WarehouseName)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

// LocationLoad mengembalikan isi (g) dan kapasitas (g) lokasi.
func (s *Store) LocationLoad(ctx context.Context, locID string) (stockG, capG int64, err error) {
	err = s.d.Q(ctx).QueryRow(ctx, `SELECT coalesce((SELECT sum(weight_g) FROM product_stocks WHERE location_id = $1), 0),
		(SELECT capacity_weight_g FROM storage_locations WHERE id = $1)`, locID).Scan(&stockG, &capG)
	return
}

// LocationItem untuk lookup lokasi.
type LocationItem struct {
	LocationRef
	ZoneName    string
	StockG, Cap int64
}

func (s *Store) ListLocations(ctx context.Context, farmID, warehouseID, excludeID, q string, limit, offset int) ([]LocationItem, int, error) {
	args := []any{farmID}
	where := "l.farm_id = $1 AND l.is_active AND w.is_active"
	if warehouseID != "" {
		args = append(args, warehouseID)
		where += fmt.Sprintf(" AND l.warehouse_id::text = $%d", len(args))
	}
	if excludeID != "" {
		args = append(args, excludeID)
		where += fmt.Sprintf(" AND l.id::text <> $%d", len(args))
	}
	if q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		where += fmt.Sprintf(" AND (l.code ILIKE $%d OR w.name ILIKE $%d)", len(args), len(args))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM storage_locations l JOIN warehouses w ON w.id = l.warehouse_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, offset)
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id, l.code, w.id, w.name, l.zone_name, l.capacity_weight_g,
			coalesce((SELECT sum(ps.weight_g) FROM product_stocks ps WHERE ps.location_id = l.id), 0)
		FROM storage_locations l JOIN warehouses w ON w.id = l.warehouse_id WHERE `+where+
		fmt.Sprintf(` ORDER BY w.name, l.code LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []LocationItem
	for rows.Next() {
		var li LocationItem
		if err := rows.Scan(&li.ID, &li.Code, &li.WarehouseID, &li.WarehouseName, &li.ZoneName, &li.Cap, &li.StockG); err != nil {
			return nil, 0, err
		}
		out = append(out, li)
	}
	return out, total, rows.Err()
}

// ---------------------------------------------------------------------------------------------
// Stok produk
// ---------------------------------------------------------------------------------------------

const stockSelect = `
	SELECT ps.id, ps.farm_id, ps.number, pt.id, pt.code, pt.name, pt.category_name, pt.unit, pt.shelf_life_days,
	       ps.qty::text, ps.weight_g, ps.initial_weight_g, l.id, l.code, w.id, w.name,
	       ps.received_on, ps.production_date, ps.expires_on, ps.cost_per_kg_price, coalesce(ps.note, ''),
	       sb.id, sb.number, ps.version,
	       coalesce((SELECT sum(r.weight_g) FROM product_reservations r WHERE r.product_stock_id = ps.id), 0),
	       coalesce((SELECT sum(r.qty) FROM product_reservations r WHERE r.product_stock_id = ps.id), 0)::text,
	       EXISTS (SELECT 1 FROM product_reservations r WHERE r.product_stock_id = ps.id),
	       (ps.expires_on - $1::date), ($1::date - ps.received_on), ps.created_at, coalesce(ps.receipt_id::text, '')
	FROM product_stocks ps
	JOIN product_types pt ON pt.id = ps.product_type_id
	LEFT JOIN storage_locations l ON l.id = ps.location_id
	LEFT JOIN warehouses w ON w.id = l.warehouse_id
	LEFT JOIN slaughter_batches sb ON sb.id = ps.slaughter_batch_id`

func scanStock(r rowScanner) (*ProductStock, error) {
	var (
		p                      ProductStock
		lID, lCode, wID, wName *string
		bID, bNum              *string
		reservedQty            string
		qty                    string
	)
	if err := r.Scan(&p.ID, &p.FarmID, &p.Number, &p.Type.ID, &p.Type.Code, &p.Type.Name, &p.Type.CategoryName, &p.Type.Unit, &p.Type.ShelfLifeDays,
		&qty, &p.WeightG, &p.InitialG, &lID, &lCode, &wID, &wName,
		&p.ReceivedOn, &p.ProductionOn, &p.ExpiresOn, &p.CostPerKg, &p.Note,
		&bID, &bNum, &p.Version, &p.ReservedG, &reservedQty, &p.Reserved, &p.DaysToExpiry, &p.AgeDays, &p.CreatedAt, &p.ReceiptID); err != nil {
		return nil, err
	}
	p.Qty, p.ReservedQty = fmtQty(qty), fmtQty(reservedQty)
	p.Location = locRef(lID, lCode, wID, wName)
	if bID != nil {
		p.Batch = &NumRef{ID: *bID, Number: deref(bNum)}
	}
	return &p, nil
}

// StockStatus menghitung status stok menurut prioritas (§3 kontrak).
func StockStatus(p *ProductStock) string {
	switch {
	case p.WeightG == 0:
		return StockOut
	case p.DaysToExpiry < 0:
		return StockExpired
	case p.Reserved:
		return StockReserved
	case p.DaysToExpiry <= NearExpiryDays:
		return StockNearExpiry
	}
	return StockAvailable
}

// StockFilter adalah saringan daftar stok produk.
type StockFilter struct {
	FarmID      string
	Today       time.Time
	Condition   string // in_stock | near_expiry | expired | out_of_stock | all
	Sort        string // fefo | fifo | newest
	Q           string
	ProductType string
	Warehouse   string
	Limit       int
	Offset      int
}

func stockWhere(f StockFilter, withQ bool) (string, []any) {
	args := []any{f.Today, f.FarmID}
	where := "ps.farm_id = $2 AND $1::date IS NOT NULL"
	add := func(cond string, v any) {
		args = append(args, v)
		where += " AND " + strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args)))
	}
	switch f.Condition {
	case "in_stock":
		where += " AND ps.weight_g > 0"
	case "near_expiry":
		where += " AND ps.weight_g > 0 AND ps.expires_on - $1::date BETWEEN 0 AND 7"
	case "expired":
		where += " AND ps.weight_g > 0 AND ps.expires_on < $1::date"
	case "out_of_stock":
		where += " AND ps.weight_g = 0"
	}
	if f.ProductType != "" {
		add("ps.product_type_id::text = ?", f.ProductType)
	}
	if f.Warehouse != "" {
		add("l.warehouse_id::text = ?", f.Warehouse)
	}
	if withQ && f.Q != "" {
		like := "%" + escapeLike(f.Q) + "%"
		digits := strings.TrimSpace(f.Q)
		if len(digits) >= 3 && strings.EqualFold(digits[:3], "no.") {
			digits = strings.TrimSpace(digits[3:])
		}
		allDigits := digits != "" && len(digits) <= 5
		for _, ch := range digits {
			if ch < '0' || ch > '9' {
				allDigits = false
			}
		}
		if allDigits {
			args = append(args, like, "00000"[:5-len(digits)]+digits)
			where += fmt.Sprintf(" AND (pt.name ILIKE $%d OR pt.code ILIKE $%d OR ps.number = $%d)", len(args)-1, len(args)-1, len(args))
		} else {
			add("(pt.name ILIKE ? OR pt.code ILIKE ?)", like)
		}
	}
	return where, args
}

// stockJoins dipakai count/agregat (tanpa subquery besar stockSelect).
const stockJoins = ` FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id
	LEFT JOIN storage_locations l ON l.id = ps.location_id`

// ListStocks mengembalikan halaman stok, total (mengikuti q), dan ringkasan (mengikuti condition, tidak q).
func (s *Store) ListStocks(ctx context.Context, f StockFilter) ([]ProductStock, int, error) {
	q := s.d.Q(ctx)
	where, args := stockWhere(f, true)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*)`+stockJoins+` WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := "ps.expires_on, ps.received_on, ps.number"
	switch f.Sort {
	case "fifo":
		order = "ps.received_on, ps.number"
	case "newest":
		order = "ps.number DESC"
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := q.Query(ctx, stockSelect+" WHERE "+where+fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", order, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []ProductStock
	for rows.Next() {
		p, err := scanStock(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *p)
	}
	return out, total, rows.Err()
}

// StockSummary adalah strip AFMS-411.
type StockSummary struct {
	StockCount int
	TotalQty   string
	TotalG     int64
	Aging      [4]struct {
		WeightG int64
		Count   int
	}
}

func (s *Store) StockSummary(ctx context.Context, f StockFilter) (StockSummary, error) {
	where, args := stockWhere(f, false)
	var sm StockSummary
	var tq string
	var a [8]int64
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*), coalesce(sum(ps.qty), 0)::text, coalesce(sum(ps.weight_g), 0),
			coalesce(sum(ps.weight_g) FILTER (WHERE $1::date - ps.received_on <= 7), 0), count(*) FILTER (WHERE $1::date - ps.received_on <= 7),
			coalesce(sum(ps.weight_g) FILTER (WHERE $1::date - ps.received_on BETWEEN 8 AND 30), 0), count(*) FILTER (WHERE $1::date - ps.received_on BETWEEN 8 AND 30),
			coalesce(sum(ps.weight_g) FILTER (WHERE $1::date - ps.received_on BETWEEN 31 AND 90), 0), count(*) FILTER (WHERE $1::date - ps.received_on BETWEEN 31 AND 90),
			coalesce(sum(ps.weight_g) FILTER (WHERE $1::date - ps.received_on > 90), 0), count(*) FILTER (WHERE $1::date - ps.received_on > 90)`+
		stockJoins+` WHERE `+where, args...).Scan(&sm.StockCount, &tq, &sm.TotalG,
		&a[0], &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7])
	if err != nil {
		return sm, err
	}
	sm.TotalQty = fmtQty(tq)
	for i := 0; i < 4; i++ {
		sm.Aging[i].WeightG, sm.Aging[i].Count = a[2*i], int(a[2*i+1])
	}
	return sm, nil
}

// GetStock memuat satu stok; lock = FOR UPDATE (menunggu transaksi lain yang mengubah saldo).
func (s *Store) GetStock(ctx context.Context, farmID, stockID string, today time.Time, lock bool) (*ProductStock, error) {
	if !id.Valid(stockID) {
		return nil, nil
	}
	sql := stockSelect + ` WHERE ps.farm_id = $2 AND ps.id = $3`
	if lock {
		sql += ` FOR UPDATE OF ps`
	}
	p, err := scanStock(s.d.Q(ctx).QueryRow(ctx, sql, today, farmID, stockID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

// FefoRank = urutan FEFO di antara stok berbobot jenis produk yang sama.
func (s *Store) FefoRank(ctx context.Context, p *ProductStock) (int, error) {
	var n int
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) + 1 FROM product_stocks WHERE farm_id = $1 AND product_type_id = $2 AND weight_g > 0
		AND (expires_on, received_on, number) < ($3::date, $4::date, $5)`, p.FarmID, p.Type.ID, p.ExpiresOn, p.ReceivedOn, p.Number).Scan(&n)
	return n, err
}

// NextStockNumber mengambil nomor stok berikutnya (atomik per farm), format 5 digit.
func (s *Store) NextStockNumber(ctx context.Context, farmID string) (string, error) {
	var last int
	err := s.d.Q(ctx).QueryRow(ctx, `INSERT INTO product_stock_counters (farm_id, last) VALUES ($1, 1)
		ON CONFLICT (farm_id) DO UPDATE SET last = product_stock_counters.last + 1 RETURNING last`, farmID).Scan(&last)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%05d", last), nil
}

// NewStockInput adalah isian stok baru.
type NewStockInput struct {
	FarmID       string
	Type         ProductType
	Qty          string
	WeightG      int64
	LocationID   string
	ReceivedOn   time.Time
	ProductionOn *time.Time
	ExpiresOn    time.Time
	CostPerKg    *int64
	Note         string
	BatchID      string
	ReceiptID    string
	ActorID      string
}

// InsertStock membuat stok baru (belum ada mutasi); mengembalikan id & nomor.
func (s *Store) InsertStock(ctx context.Context, in NewStockInput) (stockID, number string, err error) {
	number, err = s.NextStockNumber(ctx, in.FarmID)
	if err != nil {
		return "", "", err
	}
	stockID = id.New()
	_, err = s.d.Q(ctx).Exec(ctx, `INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, location_id,
			received_on, production_date, expires_on, cost_per_kg_price, note, slaughter_batch_id, receipt_id, created_by)
		VALUES ($1, $2, $3, $4, $5::numeric, $6, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		stockID, in.FarmID, number, in.Type.ID, in.Qty, in.WeightG, nilStr(in.LocationID), in.ReceivedOn, in.ProductionOn, in.ExpiresOn,
		in.CostPerKg, nilStr(in.Note), nilStr(in.BatchID), nilStr(in.ReceiptID), nilStr(in.ActorID))
	return
}

// MovementInput adalah satu baris kartu stok.
type MovementInput struct {
	FarmID, StockID, Type        string
	At                           time.Time
	QtyDelta                     string
	WeightDeltaG                 int64
	BalanceQty                   string
	BalanceG                     int64
	FromLocationID, ToLocationID string
	ActorID, ActorName, Note     string
	RefType, RefID, RefNumber    string
}

func (s *Store) InsertMovement(ctx context.Context, m MovementInput) (string, error) {
	mid := id.New()
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO product_movements (id, farm_id, product_stock_id, type, occurred_at, qty_delta, weight_delta_g,
			balance_qty, balance_weight_g, from_location_id, to_location_id, actor_id, actor_name, note, ref_type, ref_id, ref_number)
		VALUES ($1, $2, $3, $4, $5, $6::numeric, $7, $8::numeric, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		mid, m.FarmID, m.StockID, m.Type, m.At, m.QtyDelta, m.WeightDeltaG, m.BalanceQty, m.BalanceG,
		nilStr(m.FromLocationID), nilStr(m.ToLocationID), nilStr(m.ActorID), m.ActorName, nilStr(m.Note),
		nilStr(m.RefType), nilStr(m.RefID), nilStr(m.RefNumber))
	return mid, err
}

// ChangeBalance menambah/mengurangi saldo (stok harus sudah dikunci FOR UPDATE); CHECK tabel menjaga saldo tak minus.
func (s *Store) ChangeBalance(ctx context.Context, stockID, dQty string, dWeight int64) (balQty string, balG int64, err error) {
	err = s.d.Q(ctx).QueryRow(ctx, `UPDATE product_stocks SET qty = qty + $2::numeric, weight_g = weight_g + $3, version = version + 1, updated_at = now()
		WHERE id = $1 RETURNING qty::text, weight_g`, stockID, dQty, dWeight).Scan(&balQty, &balG)
	balQty = fmtQty(balQty)
	return
}

func (s *Store) SetStockLocation(ctx context.Context, stockID, locID string) error {
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE product_stocks SET location_id = $2, version = version + 1, updated_at = now() WHERE id = $1`, stockID, nilStr(locID)); err != nil {
		return err
	}
	// Karkas sumber berstatus stored ikut berpindah.
	_, err := q.Exec(ctx, `UPDATE carcasses SET location_id = $2, updated_at = now()
		WHERE status = 'stored' AND id IN (SELECT carcass_id FROM product_stock_carcasses WHERE product_stock_id = $1)`, stockID, nilStr(locID))
	return err
}

func (s *Store) StockCarcassIDs(ctx context.Context, stockID string) ([]string, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT carcass_id::text FROM product_stock_carcasses WHERE product_stock_id = $1`, stockID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) LinkCarcass(ctx context.Context, stockID, carcassID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO product_stock_carcasses (product_stock_id, carcass_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, stockID, carcassID)
	return err
}

// SetCarcassStatus mengubah status karkas; locID "" = tanpa lokasi.
func (s *Store) SetCarcassStatus(ctx context.Context, carcassID, status, locID string, stockID string, receivedOn *time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE carcasses SET status = $2, location_id = $3, product_stock_id = coalesce($4, product_stock_id),
		received_on = coalesce($5, received_on), updated_at = now() WHERE id = $1`, carcassID, status, nilStr(locID), nilStr(stockID), receivedOn)
	return err
}

// MarkCarcassesFromStock menandai karkas sumber stok (status tertentu → baru).
func (s *Store) MarkCarcassesFromStock(ctx context.Context, stockID string, from []string, to string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE carcasses SET status = $3, location_id = NULL, updated_at = now()
		WHERE status = ANY($2) AND id IN (SELECT carcass_id FROM product_stock_carcasses WHERE product_stock_id = $1)`, stockID, from, to)
	return err
}

func (s *Store) InsertReceipt(ctx context.Context, farmID, source, batchID, ptID, locID, mode, note, actorID string, receivedOn time.Time, count int, totalG int64) (string, error) {
	rid := id.New()
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO cold_storage_receipts (id, farm_id, source, slaughter_batch_id, product_type_id, location_id, received_on,
			recording_mode, carcass_count, total_weight_g, note, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		rid, farmID, source, nilStr(batchID), ptID, nilStr(locID), receivedOn, nilStr(mode), count, totalG, nilStr(note), actorID)
	return rid, err
}

// Movements mengembalikan kartu stok (terbaru dulu).
func (s *Store) Movements(ctx context.Context, farmID, stockID string, limit, offset int) ([]Movement, int, error) {
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM product_movements WHERE farm_id = $1 AND product_stock_id = $2`, farmID, stockID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.d.Q(ctx).Query(ctx, `
		SELECT m.id, m.type, m.occurred_at, m.qty_delta::text, m.weight_delta_g, m.balance_qty::text, m.balance_weight_g,
		       fl.id, fl.code, fw.id, fw.name, tl.id, tl.code, tw.id, tw.name, m.actor_name, coalesce(m.note, ''),
		       coalesce(m.ref_type, ''), coalesce(m.ref_id, '')
		FROM product_movements m
		LEFT JOIN storage_locations fl ON fl.id = m.from_location_id LEFT JOIN warehouses fw ON fw.id = fl.warehouse_id
		LEFT JOIN storage_locations tl ON tl.id = m.to_location_id LEFT JOIN warehouses tw ON tw.id = tl.warehouse_id
		WHERE m.farm_id = $1 AND m.product_stock_id = $2 ORDER BY m.occurred_at DESC, m.seq DESC LIMIT $3 OFFSET $4`, farmID, stockID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Movement
	for rows.Next() {
		var (
			m                      Movement
			a, b, c, d, e, f, g, h *string
			qd, bq                 string
		)
		if err := rows.Scan(&m.ID, &m.Type, &m.OccurredAt, &qd, &m.WeightDeltaG, &bq, &m.BalanceG,
			&a, &b, &c, &d, &e, &f, &g, &h, &m.ActorName, &m.Note, &m.RefType, &m.RefID); err != nil {
			return nil, 0, err
		}
		m.QtyDelta, m.BalanceQty = fmtQty(qd), fmtQty(bq)
		m.From, m.To = locRef(a, b, c, d), locRef(e, f, g, h)
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// ShipmentRef adalah pengiriman yang mengeluarkan stok (data dari pemanggil Consume).
type ShipmentRef struct {
	ID, Number string
	ShippedOn  time.Time
	WeightG    int64
}

func (s *Store) Shipments(ctx context.Context, farmID, stockID string) ([]ShipmentRef, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT coalesce(ref_id, ''), coalesce(ref_number, ''), occurred_at, -weight_delta_g
		FROM product_movements WHERE farm_id = $1 AND product_stock_id = $2 AND type = 'shipment' AND ref_type = 'shipment' AND weight_delta_g < 0
		ORDER BY occurred_at DESC, seq DESC`, farmID, stockID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ShipmentRef
	for rows.Next() {
		var sh ShipmentRef
		if err := rows.Scan(&sh.ID, &sh.Number, &sh.ShippedOn, &sh.WeightG); err != nil {
			return nil, err
		}
		out = append(out, sh)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------------------------
// Gudang
// ---------------------------------------------------------------------------------------------

// Warehouse adalah satu gudang dengan agregat.
type Warehouse struct {
	ID, Code, Name, Type string
	LocationCount        int
	CapacityG, StockG    int64
	StockCount           int
	NearExpiry, Expired  int
}

// PendingBatch adalah batch selesai yang masih punya karkas fresh.
type PendingBatch struct {
	ID, Number    string
	SlaughterDate time.Time
	CarcassCount  int
	TotalWeightG  int64
}

const warehouseSelect = `
	SELECT w.id, w.code, w.name, w.type, lc.n, lc.cap, coalesce(s.wg, 0), coalesce(s.n, 0), coalesce(s.near, 0), coalesce(s.exp, 0)
	FROM warehouses w
	LEFT JOIN LATERAL (SELECT count(*) n, coalesce(sum(l.capacity_weight_g), 0) cap FROM storage_locations l
	                   WHERE l.warehouse_id = w.id AND l.is_active) lc ON true
	LEFT JOIN LATERAL (SELECT sum(ps.weight_g) wg, count(*) n,
	                          count(*) FILTER (WHERE ps.expires_on - $2::date BETWEEN 0 AND 7) near,
	                          count(*) FILTER (WHERE ps.expires_on < $2::date) exp
	                   FROM product_stocks ps JOIN storage_locations l ON l.id = ps.location_id
	                   WHERE l.warehouse_id = w.id AND ps.weight_g > 0) s ON true`

func scanWarehouse(r rowScanner) (*Warehouse, error) {
	var w Warehouse
	if err := r.Scan(&w.ID, &w.Code, &w.Name, &w.Type, &w.LocationCount, &w.CapacityG, &w.StockG, &w.StockCount, &w.NearExpiry, &w.Expired); err != nil {
		return nil, err
	}
	return &w, nil
}

// ListWarehouses mengembalikan gudang aktif (urut nama). typ "" = semua.
func (s *Store) ListWarehouses(ctx context.Context, farmID, typ string, today time.Time) ([]Warehouse, error) {
	args := []any{farmID, today}
	where := "w.farm_id = $1 AND w.is_active"
	if typ != "" {
		args = append(args, typ)
		where += " AND w.type = $3"
	}
	rows, err := s.d.Q(ctx).Query(ctx, warehouseSelect+" WHERE "+where+" ORDER BY w.name", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Warehouse
	for rows.Next() {
		w, err := scanWarehouse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

func (s *Store) GetWarehouse(ctx context.Context, farmID, whID string, today time.Time) (*Warehouse, error) {
	if !id.Valid(whID) {
		return nil, nil
	}
	w, err := scanWarehouse(s.d.Q(ctx).QueryRow(ctx, warehouseSelect+" WHERE w.farm_id = $1 AND w.id = $3 AND w.is_active", farmID, today, whID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return w, nil
}

// ZoneLocation = lokasi dalam gudang beserta stoknya.
type ZoneLocation struct {
	ID, Code, Zone string
	CapacityG      int64
	Stocks         []ProductStock
}

// WarehouseLocations memuat lokasi aktif gudang beserta stok berbobot (urut FEFO).
func (s *Store) WarehouseLocations(ctx context.Context, farmID, whID string, today time.Time) ([]ZoneLocation, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT id, code, zone_name, capacity_weight_g FROM storage_locations
		WHERE farm_id = $1 AND warehouse_id = $2 AND is_active ORDER BY zone_name, code`, farmID, whID)
	if err != nil {
		return nil, err
	}
	var locs []ZoneLocation
	idx := map[string]int{}
	for rows.Next() {
		var l ZoneLocation
		if err := rows.Scan(&l.ID, &l.Code, &l.Zone, &l.CapacityG); err != nil {
			rows.Close()
			return nil, err
		}
		idx[l.ID] = len(locs)
		locs = append(locs, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	srows, err := s.d.Q(ctx).Query(ctx, stockSelect+` WHERE ps.farm_id = $2 AND l.warehouse_id = $3 AND ps.weight_g > 0
		ORDER BY ps.expires_on, ps.received_on, ps.number`, today, farmID, whID)
	if err != nil {
		return nil, err
	}
	defer srows.Close()
	for srows.Next() {
		p, err := scanStock(srows)
		if err != nil {
			return nil, err
		}
		if p.Location != nil {
			if i, ok := idx[p.Location.ID]; ok {
				locs[i].Stocks = append(locs[i].Stocks, *p)
			}
		}
	}
	return locs, srows.Err()
}

func (s *Store) UnplacedStockCount(ctx context.Context, farmID string) (int, error) {
	var n int
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM product_stocks WHERE farm_id = $1 AND weight_g > 0 AND location_id IS NULL`, farmID).Scan(&n)
	return n, err
}

// PendingBatches = batch completed dengan karkas fresh.
func (s *Store) PendingBatches(ctx context.Context, farmID string, limit, offset int) ([]PendingBatch, int, error) {
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(DISTINCT b.id) FROM slaughter_batches b JOIN carcasses c ON c.slaughter_batch_id = b.id AND c.status = 'fresh'
		WHERE b.farm_id = $1 AND b.status = 'completed'`, farmID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT b.id, b.number, b.slaughter_date, count(c.id), coalesce(sum(c.carcass_weight_g), 0)
		FROM slaughter_batches b JOIN carcasses c ON c.slaughter_batch_id = b.id AND c.status = 'fresh'
		WHERE b.farm_id = $1 AND b.status = 'completed' GROUP BY b.id ORDER BY b.slaughter_date, b.number LIMIT $2 OFFSET $3`, farmID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []PendingBatch
	for rows.Next() {
		var p PendingBatch
		if err := rows.Scan(&p.ID, &p.Number, &p.SlaughterDate, &p.CarcassCount, &p.TotalWeightG); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

// ---------------------------------------------------------------------------------------------
// Reservasi (dipakai Inventory untuk modul Penjualan)
// ---------------------------------------------------------------------------------------------

// ReservedExcept = jumlah reservasi aktif stok selain milik (refType, refID).
func (s *Store) ReservedExcept(ctx context.Context, stockID, refType, refID string) (g int64, qty string, err error) {
	err = s.d.Q(ctx).QueryRow(ctx, `SELECT coalesce(sum(weight_g), 0), coalesce(sum(qty), 0)::text FROM product_reservations
		WHERE product_stock_id = $1 AND NOT (ref_type = $2 AND ref_id = $3)`, stockID, refType, refID).Scan(&g, &qty)
	qty = fmtQty(qty)
	return
}

func (s *Store) UpsertReservation(ctx context.Context, farmID, stockID, refType, refID, qty string, weightG int64) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO product_reservations (id, farm_id, product_stock_id, ref_type, ref_id, qty, weight_g)
		VALUES ($1, $2, $3, $4, $5, $6::numeric, $7)
		ON CONFLICT (product_stock_id, ref_type, ref_id) DO UPDATE SET qty = EXCLUDED.qty, weight_g = EXCLUDED.weight_g`,
		id.New(), farmID, stockID, refType, refID, qty, weightG)
	return err
}

func (s *Store) DeleteReservations(ctx context.Context, farmID, refType, refID, stockID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `DELETE FROM product_reservations WHERE farm_id = $1 AND ref_type = $2 AND ref_id = $3
		AND ($4 = '' OR product_stock_id::text = $4)`, farmID, refType, refID, stockID)
	return err
}
