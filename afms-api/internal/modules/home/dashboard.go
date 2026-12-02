package home

import (
	"context"
	"math"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Aksi Cepat → izin minimum (docs/endpoints/01-inti-umum.md §3.6).
var actionPerm = map[string]string{
	"scan_qr": "scan.use", "weigh": "weighing.manage", "health": "health.manage", "feeding": "feed.manage",
	"transfer": "transfer.manage", "handover": "handover.manage", "mortality": "mortality.manage",
	"livestock_intake": "livestock.manage", "purchase": "feed.manage", "tasks": "task.view", "sales_order": "sales.manage",
	"payment": "payment.manage", "expense": "finance.manage", "customers": "customer.view",
	"manual_receipt": "inventory.manage", "cold_storage": "inventory.view", "meat_products": "inventory.view",
	"shipments": "shipment.view",
}

// Aksi Cepat beranda per varian (urutan = urutan tampil; §5.10).
var variantActions = map[string][]string{
	VariantManager:     {"scan_qr", "weigh", "health", "transfer"},
	VariantFinance:     {"sales_order", "payment", "expense", "customers"},
	VariantStaff:       {"weigh", "health", "feeding", "transfer", "handover", "scan_qr"},
	VariantSuperAdmin:  {"scan_qr", "sales_order", "purchase", "tasks"},
	VariantColdStorage: {"manual_receipt", "cold_storage", "meat_products", "shipments"},
}

type builder struct {
	s       *Service
	q       db.Querier
	p       *auth.Principal
	farm    string
	today   time.Time
	todayS  string
	variant string
	// money: boleh mengirim rupiah. Staff & cold_storage TIDAK PERNAH menerimanya walau izinnya ada (§5.10).
	money bool
	// ownPen: staff dengan penempatan → lingkup kandang sendiri.
	ownPen string
}

// Dashboard — GET /v1/home. Mengembalikan objek `data` (blok tanpa izin dihilangkan).
func (s *Service) Dashboard(ctx context.Context, p *auth.Principal, period string) (map[string]any, error) {
	switch period {
	case "":
		period = PeriodThisMonth
	case PeriodToday, PeriodThisWeek, PeriodThisMonth, PeriodThisYear:
	default:
		return nil, apperr.BadRequest("Parameter period tidak valid.")
	}
	variant := VariantFor(p)
	if variant != VariantFinance { // super_admin/manager selalu bulan ini; staff/cold_storage tanpa keuangan
		period = PeriodThisMonth
	}
	var out map[string]any
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		b := &builder{s: s, q: s.d.Q(ctx), p: p, farm: p.FarmID, today: s.today(), variant: variant}
		b.todayS = ymd(b.today)
		b.money = p.CanSeeMoney() && variant != VariantStaff && variant != VariantColdStorage
		var err error
		out, err = b.build(ctx, period)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	return out, nil
}

func (b *builder) build(ctx context.Context, period string) (map[string]any, error) {
	d := map[string]any{"variant": b.variant}
	unread := 0
	if b.s.unread != nil {
		n, err := b.s.unread(ctx, b.p)
		if err != nil {
			return nil, err
		}
		unread = n
	}
	d["unread_notification_count"] = unread

	var place *placement
	if b.variant == VariantStaff {
		var err error
		if place, err = b.placement(ctx); err != nil {
			return nil, err
		}
		if place != nil {
			b.ownPen = place.Pen.ID
			d["placement"] = place
		} else {
			d["placement"] = nil
		}
	}

	set := func(key string, f func() (any, error)) error {
		v, err := f()
		if err != nil {
			return err
		}
		d[key] = v
		return nil
	}
	can := b.p.Can

	// attention dikirim di semua varian (staff: hanya tugas terlambat milik sendiri).
	items, err := b.attention(ctx)
	if err != nil {
		return nil, err
	}
	d["attention"] = map[string]any{"total": len(items), "items": items}
	d["quick_actions"] = b.quickActions()

	if (b.variant == VariantManager || b.variant == VariantSuperAdmin || b.variant == VariantStaff) && can("livestock.view") {
		if err := set("livestock_summary", func() (any, error) { return b.livestockSummary(ctx, place) }); err != nil {
			return nil, err
		}
	}
	if (b.variant == VariantManager) && can("farm.view") {
		if err := set("pens", func() (any, error) { return b.pens(ctx) }); err != nil {
			return nil, err
		}
	}
	if b.variant == VariantManager || b.variant == VariantSuperAdmin {
		if err := set("operations", func() (any, error) { return b.operations(ctx) }); err != nil {
			return nil, err
		}
	}
	if b.money && (b.variant == VariantManager || b.variant == VariantSuperAdmin || b.variant == VariantFinance) {
		if err := set("finance_summary", func() (any, error) { return b.financeSummary(ctx, period) }); err != nil {
			return nil, err
		}
	}
	if (b.variant == VariantManager || b.variant == VariantFinance) && can("invoice.view") {
		if err := set("overdue_invoices", func() (any, error) { return b.overdueInvoices(ctx) }); err != nil {
			return nil, err
		}
	}
	if b.variant == VariantFinance && can("payment.view") {
		if err := set("recent_payments", func() (any, error) { return b.recentPayments(ctx) }); err != nil {
			return nil, err
		}
	}
	if (b.variant == VariantManager || b.variant == VariantStaff) && can("task.view") {
		if err := set("tasks_today", func() (any, error) { return b.tasksToday(ctx) }); err != nil {
			return nil, err
		}
	}
	if (b.variant == VariantManager || b.variant == VariantStaff) && can("handover.view") {
		if err := set("last_handover", func() (any, error) { return b.lastHandover(ctx) }); err != nil {
			return nil, err
		}
	}
	if b.variant == VariantStaff && can("feed.view") {
		if err := set("stock_alerts", func() (any, error) { return b.stockAlerts(ctx) }); err != nil {
			return nil, err
		}
	}
	if b.variant == VariantColdStorage {
		if can("inventory.view") {
			if err := set("cold_storage_summary", func() (any, error) { return b.coldSummary(ctx) }); err != nil {
				return nil, err
			}
			if err := set("warehouses", func() (any, error) { return b.warehouses(ctx) }); err != nil {
				return nil, err
			}
		}
		if can("shipment.view") {
			if err := set("shipments_today", func() (any, error) { return b.shipmentsToday(ctx) }); err != nil {
				return nil, err
			}
		}
	}
	return d, nil
}

func (b *builder) quickActions() []string {
	out := []string{}
	for _, a := range variantActions[b.variant] {
		if b.p.Can(actionPerm[a]) {
			out = append(out, a)
		}
	}
	return out
}

// --- penempatan staff -----------------------------------------------------------------------

type refPair struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type placement struct {
	Pen   refPair `json:"pen"`
	Block struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Code string `json:"code"`
	} `json:"block"`
	Shift string `json:"shift"`
}

// placement = penempatan berlaku ABK (baris terbaru dengan effective_date <= hari ini); nil bila akun tak terhubung.
func (b *builder) placement(ctx context.Context) (*placement, error) {
	if b.p.EmployeeID == "" {
		return nil, nil
	}
	var pl placement
	err := b.q.QueryRow(ctx, `SELECT pe.id::text, pe.name, bl.id::text, bl.name, bl.code, pl.shift
		FROM employee_placements pl
		JOIN pens pe ON pe.id = pl.pen_id AND pe.farm_id = pl.farm_id
		JOIN blocks bl ON bl.id = pl.block_id AND bl.farm_id = pl.farm_id
		WHERE pl.farm_id = $1 AND pl.employee_id = $2 AND pl.effective_date <= $3::date
		ORDER BY pl.effective_date DESC, pl.created_at DESC LIMIT 1`, b.farm, b.p.EmployeeID, b.todayS).
		Scan(&pl.Pen.ID, &pl.Pen.Name, &pl.Block.ID, &pl.Block.Name, &pl.Block.Code, &pl.Shift)
	if db.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &pl, nil
}

// --- ringkasan ternak ---------------------------------------------------------------------------

type livestockSummary struct {
	Scope          string  `json:"scope"`
	ScopePenName   *string `json:"scope_pen_name"`
	ActiveCount    int     `json:"active_count"`
	PenCount       int     `json:"pen_count"`
	SickCount      int     `json:"sick_count"`
	QuarantinedCnt int     `json:"quarantined_count"`
	UnweighedCount int     `json:"unweighed_count"`
}

func (b *builder) livestockSummary(ctx context.Context, place *placement) (any, error) {
	cut := ymd(b.today.AddDate(0, 0, -weighIntervalDays))
	var ls livestockSummary
	args := []any{b.farm, cut}
	where := ""
	ls.Scope = "farm"
	if place != nil {
		ls.Scope = "own_pen"
		name := place.Pen.Name
		ls.ScopePenName = &name
		where = " AND l.pen_id = $3"
		args = append(args, place.Pen.ID)
	}
	if err := b.q.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE l.condition = 'sick'), count(*) FILTER (WHERE l.is_quarantined),
			count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM weighings w WHERE w.livestock_id = l.id AND w.type = 'routine'
				AND w.correction_state <> 'superseded' AND w.date >= $2::date))
		FROM livestock l WHERE l.farm_id = $1 AND l.status = 'active'`+where, args...).
		Scan(&ls.ActiveCount, &ls.SickCount, &ls.QuarantinedCnt, &ls.UnweighedCount); err != nil {
		return nil, err
	}
	if place != nil {
		ls.PenCount = 1
	} else if err := b.q.QueryRow(ctx, `SELECT count(*) FROM pens WHERE farm_id = $1 AND is_active`, b.farm).Scan(&ls.PenCount); err != nil {
		return nil, err
	}
	return ls, nil
}

// --- kandang ------------------------------------------------------------------------------------

type penRow struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Occupied int     `json:"occupied_count"`
	Capacity int     `json:"capacity"`
	Percent  float64 `json:"occupancy_percent"`
}

// penRows = kandang aktif + populasi (ternak aktif) + kapasitas (Σ blok aktif); definisi sama dengan Data Kandang.
func (b *builder) penRows(ctx context.Context) ([]penRow, error) {
	rows, err := b.q.Query(ctx, `SELECT p.id::text, p.name, coalesce(o.n, 0), coalesce(c.cap, 0)
		FROM pens p
		LEFT JOIN (SELECT pen_id, count(*) n FROM livestock WHERE farm_id = $1 AND status = 'active' GROUP BY pen_id) o ON o.pen_id = p.id
		LEFT JOIN (SELECT pen_id, sum(capacity) cap FROM blocks WHERE farm_id = $1 AND is_active GROUP BY pen_id) c ON c.pen_id = p.id
		WHERE p.farm_id = $1 AND p.is_active ORDER BY p.name, p.code`, b.farm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []penRow{}
	for rows.Next() {
		var r penRow
		var cap int64
		if err := rows.Scan(&r.ID, &r.Name, &r.Occupied, &cap); err != nil {
			return nil, err
		}
		r.Capacity = int(cap)
		r.Percent = pct1(int64(r.Occupied), cap)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (b *builder) pens(ctx context.Context) (any, error) { return b.penRows(ctx) }

// --- operasional --------------------------------------------------------------------------------

func (b *builder) operations(ctx context.Context) (any, error) {
	op := map[string]any{}
	can := b.p.Can
	monthFrom, monthTo := periodRange(PeriodThisMonth, b.today)
	if can("farm.view") {
		var pens, blocks int
		if err := b.q.QueryRow(ctx, `SELECT (SELECT count(*) FROM pens WHERE farm_id = $1 AND is_active),
			(SELECT count(*) FROM blocks b JOIN pens p ON p.id = b.pen_id AND p.is_active WHERE b.farm_id = $1 AND b.is_active)`, b.farm).Scan(&pens, &blocks); err != nil {
			return nil, err
		}
		op["pen_count"], op["block_count"] = pens, blocks
	}
	if can("weighing.view") {
		var n int
		if err := b.q.QueryRow(ctx, `SELECT count(DISTINCT livestock_id) FROM weighings WHERE farm_id = $1 AND date = $2::date
			AND type = 'routine' AND correction_state <> 'superseded'`, b.farm, b.todayS).Scan(&n); err != nil {
			return nil, err
		}
		op["weighed_today_count"] = n
	}
	if can("transfer.view") {
		var n int
		if err := b.q.QueryRow(ctx, `SELECT coalesce(sum(livestock_count), 0)::int FROM transfers WHERE farm_id = $1 AND date = $2::date`, b.farm, b.todayS).Scan(&n); err != nil {
			return nil, err
		}
		op["transferred_today_count"] = n
	}
	if can("feed.view") {
		qty, unit := "0", "kg"
		err := b.q.QueryRow(ctx, `SELECT trim_scale(sum(abs(m.qty)))::text, i.unit
			FROM stock_movements m JOIN stock_items i ON i.id = m.item_id JOIN stock_categories c ON c.id = i.category_id
			WHERE m.farm_id = $1 AND m.deleted_at IS NULL AND m.type = 'usage' AND m.source_type = 'feeding' AND c.kind = 'feed'
			  AND m.date BETWEEN $2::date AND $3::date
			GROUP BY i.unit ORDER BY sum(abs(m.qty)) DESC LIMIT 1`, b.farm, ymd(monthFrom), ymd(monthTo)).Scan(&qty, &unit)
		if err != nil && !db.IsNoRows(err) {
			return nil, err
		}
		op["feed_used_this_month_qty"], op["unit"] = qty, unit
	}
	if can("slaughter.view") {
		var n int
		if err := b.q.QueryRow(ctx, `SELECT count(*) FROM slaughter_batch_items i JOIN slaughter_batches sb ON sb.id = i.batch_id
			WHERE sb.farm_id = $1 AND i.status = 'slaughtered' AND sb.status <> 'cancelled' AND sb.slaughter_date BETWEEN $2::date AND $3::date`,
			b.farm, ymd(monthFrom), ymd(monthTo)).Scan(&n); err != nil {
			return nil, err
		}
		op["slaughtered_this_month_count"] = n
	}
	if can("inventory.view") {
		sum, err := b.coldStock(ctx)
		if err != nil {
			return nil, err
		}
		op["cold_storage_stock_weight_g"] = sum.weight
	}
	return op, nil
}

// --- keuangan -----------------------------------------------------------------------------------

func (b *builder) financeSummary(ctx context.Context, period string) (any, error) {
	from, to := periodRange(period, b.today)
	var rev, exp, recv int64
	if err := b.q.QueryRow(ctx, `SELECT
		(SELECT coalesce(sum(total_amount), 0)::bigint FROM revenues WHERE farm_id = $1 AND status = 'posted' AND date BETWEEN $2::date AND $3::date),
		(SELECT coalesce(sum(amount), 0)::bigint FROM expenses WHERE farm_id = $1 AND status = 'posted' AND date BETWEEN $2::date AND $3::date),
		(SELECT coalesce(sum(total_amount - paid_amount), 0)::bigint FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid'))`,
		b.farm, ymd(from), ymd(to)).Scan(&rev, &exp, &recv); err != nil {
		return nil, err
	}
	var margin *float64
	if rev != 0 {
		m := math.Round(float64(rev-exp)/float64(rev)*1000) / 10
		margin = &m
	}
	return map[string]any{"period": period, "revenue_amount": rev, "expense_amount": exp, "profit_amount": rev - exp,
		"margin_percent": margin, "receivable_amount": recv}, nil
}

type overdueInvoice struct {
	ID          string `json:"id"`
	Number      string `json:"number"`
	Customer    string `json:"customer_name"`
	DueDate     string `json:"due_date"`
	DaysOverdue int    `json:"days_overdue"`
	Outstanding *int64 `json:"outstanding_amount,omitempty"` // 💰
}

func (b *builder) overdueInvoices(ctx context.Context) (any, error) {
	var cnt int
	var sum int64
	if err := b.q.QueryRow(ctx, `SELECT count(*), coalesce(sum(total_amount - paid_amount), 0)::bigint FROM invoices
		WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid') AND due_date < $2::date AND total_amount > paid_amount`, b.farm, b.todayS).Scan(&cnt, &sum); err != nil {
		return nil, err
	}
	rows, err := b.q.Query(ctx, `SELECT i.id::text, i.number, c.name, i.due_date::text, ($2::date - i.due_date), (i.total_amount - i.paid_amount)
		FROM invoices i JOIN customers c ON c.id = i.customer_id
		WHERE i.farm_id = $1 AND i.status IN ('unpaid', 'partially_paid') AND i.due_date < $2::date AND i.total_amount > i.paid_amount
		ORDER BY i.due_date, i.number LIMIT 5`, b.farm, b.todayS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []overdueInvoice{}
	for rows.Next() {
		var o overdueInvoice
		var out int64
		if err := rows.Scan(&o.ID, &o.Number, &o.Customer, &o.DueDate, &o.DaysOverdue, &out); err != nil {
			return nil, err
		}
		if b.money {
			o.Outstanding = &out
		}
		items = append(items, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	res := map[string]any{"count": cnt, "items": items}
	if b.money {
		res["outstanding_amount"] = sum
	}
	return res, nil
}

type recentPayment struct {
	ID            string `json:"id"`
	Number        string `json:"number"`
	Customer      string `json:"customer_name"`
	Amount        *int64 `json:"amount,omitempty"` // 💰
	PaidOn        string `json:"paid_on"`
	Method        string `json:"method"`
	InvoiceNumber string `json:"invoice_number"`
}

func (b *builder) recentPayments(ctx context.Context) (any, error) {
	rows, err := b.q.Query(ctx, `SELECT p.id::text, p.number, c.name, p.amount, p.payment_date::text, p.method, i.number
		FROM payments p JOIN customers c ON c.id = p.customer_id JOIN invoices i ON i.id = p.invoice_id
		WHERE p.farm_id = $1 AND p.status = 'posted' ORDER BY p.payment_date DESC, p.created_at DESC, p.number DESC LIMIT 5`, b.farm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []recentPayment{}
	for rows.Next() {
		var r recentPayment
		var amt int64
		if err := rows.Scan(&r.ID, &r.Number, &r.Customer, &amt, &r.PaidOn, &r.Method, &r.InvoiceNumber); err != nil {
			return nil, err
		}
		if b.money {
			r.Amount = &amt
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- tugas --------------------------------------------------------------------------------------

type taskItem struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	PenName      *string `json:"pen_name"`
	AssigneeName *string `json:"assignee_name"`
	DueAt        string  `json:"due_at"`
	Status       string  `json:"status"`
	IsOverdue    bool    `json:"is_overdue"`
}

// tasksToday: tugas bertanggal hari ini. Staff = tugas yang menugaskan pengguna (tak terhubung ke Data ABK → kosong).
// Tugas hanya punya tanggal (tanpa jam), jadi due_at = akhir hari tugas (23:59:59 WIB).
func (b *builder) tasksToday(ctx context.Context) (any, error) {
	scope, mine := "all", ""
	args := []any{b.farm, b.todayS}
	if b.variant == VariantStaff {
		scope = "mine"
		args = append(args, b.p.EmployeeID)
		mine = ` AND EXISTS (SELECT 1 FROM task_assignees a WHERE a.task_id = t.id AND a.employee_id = NULLIF($3, '')::uuid)`
	}
	res := map[string]any{"scope": scope, "done_count": 0, "total_count": 0, "items": []taskItem{}}
	var done, total int
	if err := b.q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE t.status IN ('completed', 'verified')), count(*) FROM tasks t
		WHERE t.farm_id = $1 AND t.task_date = $2::date AND t.status <> 'cancelled'`+mine, args...).Scan(&done, &total); err != nil {
		return nil, err
	}
	res["done_count"], res["total_count"] = done, total
	rows, err := b.q.Query(ctx, `SELECT t.id::text, t.title, pe.name,
			(SELECT e.name FROM task_assignees a JOIN employees e ON e.id = a.employee_id WHERE a.task_id = t.id AND a.role = 'primary'),
			t.task_date::text, t.status
		FROM tasks t LEFT JOIN pens pe ON pe.id = t.pen_id
		WHERE t.farm_id = $1 AND t.task_date = $2::date AND t.status <> 'cancelled'`+mine+`
		ORDER BY (t.status IN ('completed', 'verified')), t.number LIMIT 5`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []taskItem{}
	now := b.s.now()
	for rows.Next() {
		var it taskItem
		var day string
		if err := rows.Scan(&it.ID, &it.Title, &it.PenName, &it.AssigneeName, &day, &it.Status); err != nil {
			return nil, err
		}
		due, _ := time.ParseInLocation("2006-01-02 15:04:05", day+" 23:59:59", httpx.Jakarta)
		it.DueAt = due.Format(time.RFC3339)
		it.IsOverdue = (it.Status == "not_started" || it.Status == "in_progress") && now.After(due)
		if it.IsOverdue {
			it.Status = "overdue"
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	res["items"] = items
	return res, nil
}

// --- serah terima -------------------------------------------------------------------------------

func (b *builder) lastHandover(ctx context.Context) (any, error) {
	args := []any{b.farm}
	where := ""
	if b.ownPen != "" {
		where = " AND h.pen_id = $2"
		args = append(args, b.ownPen)
	}
	var id, pen, fromName, toName, fs, ts, day, hhmm, giver, receiver string
	var fo, to, diff int
	err := b.q.QueryRow(ctx, `SELECT h.id::text, pe.name, fs.name, fs.sort_order, ts.name, ts.sort_order, h.date::text, h.handover_time,
			gu.name, ru.name, abs(h.difference)
		FROM handovers h
		JOIN pens pe ON pe.id = h.pen_id
		JOIN shifts fs ON fs.id = h.from_shift_id
		JOIN shifts ts ON ts.id = h.to_shift_id
		JOIN users gu ON gu.id = h.giver_id
		JOIN users ru ON ru.id = h.receiver_id
		WHERE h.farm_id = $1`+where+` ORDER BY h.date DESC, h.handover_time DESC, h.created_at DESC LIMIT 1`, args...).
		Scan(&id, &pen, &fromName, &fo, &toName, &to, &day, &hhmm, &giver, &receiver, &diff)
	if db.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	fs, ts = shiftEnum(fromName, fo), shiftEnum(toName, to)
	at, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, httpx.Jakarta)
	return map[string]any{"id": id, "pen_name": pen, "from_shift": fs, "to_shift": ts, "handed_over_at": at.Format(time.RFC3339),
		"from_name": giver, "to_name": receiver, "variance_count": diff}, nil
}

// --- stok pakan menipis (staff) -----------------------------------------------------------------

func (b *builder) stockAlerts(ctx context.Context) (any, error) {
	out := []map[string]any{}
	var id, name, qty, unit string
	err := b.q.QueryRow(ctx, `SELECT i.id::text, i.name, trim_scale(i.on_hand_qty)::text, i.unit FROM stock_items i
		WHERE i.farm_id = $1 AND i.status = 'active' AND (i.on_hand_qty <= 0 OR i.on_hand_qty < i.min_qty)
		ORDER BY (i.on_hand_qty / NULLIF(i.min_qty, 0)) NULLS FIRST, i.name LIMIT 1`, b.farm).Scan(&id, &name, &qty, &unit)
	if db.IsNoRows(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return append(out, map[string]any{"item_id": id, "item_name": name, "remaining_qty": qty, "unit": unit}), nil
}

// --- cold storage -------------------------------------------------------------------------------

type coldStock struct {
	weight   int64
	count    int
	nearExp  int
	capacity int64
}

// coldStock: stok berbobot yang punya lokasi di gudang aktif (sama dengan jumlah per gudang di modul Gudang).
func (b *builder) coldStock(ctx context.Context) (coldStock, error) {
	var c coldStock
	if err := b.q.QueryRow(ctx, `SELECT coalesce(sum(ps.weight_g), 0)::bigint, count(*), count(*) FILTER (WHERE ps.expires_on - $2::date BETWEEN 0 AND 7)
		FROM product_stocks ps JOIN storage_locations l ON l.id = ps.location_id JOIN warehouses w ON w.id = l.warehouse_id AND w.is_active
		WHERE ps.farm_id = $1 AND ps.weight_g > 0`, b.farm, b.todayS).Scan(&c.weight, &c.count, &c.nearExp); err != nil {
		return c, err
	}
	if err := b.q.QueryRow(ctx, `SELECT coalesce(sum(l.capacity_weight_g), 0)::bigint FROM storage_locations l JOIN warehouses w ON w.id = l.warehouse_id AND w.is_active
		WHERE l.farm_id = $1 AND l.is_active`, b.farm).Scan(&c.capacity); err != nil {
		return c, err
	}
	return c, nil
}

func (b *builder) coldSummary(ctx context.Context) (any, error) {
	c, err := b.coldStock(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"stock_weight_g": c.weight, "utilization_percent": pct1(c.weight, c.capacity),
		"stocked_product_count": c.count, "near_expiry_count": c.nearExp}, nil
}

func (b *builder) warehouses(ctx context.Context) (any, error) {
	rows, err := b.q.Query(ctx, `SELECT w.id::text, w.name,
			coalesce((SELECT sum(ps.weight_g) FROM product_stocks ps JOIN storage_locations l ON l.id = ps.location_id WHERE l.warehouse_id = w.id AND ps.weight_g > 0), 0)::bigint,
			coalesce((SELECT sum(l.capacity_weight_g) FROM storage_locations l WHERE l.warehouse_id = w.id AND l.is_active), 0)::bigint
		FROM warehouses w WHERE w.farm_id = $1 AND w.is_active ORDER BY w.name`, b.farm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, name string
		var stock, capa int64
		if err := rows.Scan(&id, &name, &stock, &capa); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "stock_weight_g": stock, "capacity_weight_g": capa})
	}
	return out, rows.Err()
}

func (b *builder) shipmentsToday(ctx context.Context) (any, error) {
	var total, notDeparted, inTransit int
	if err := b.q.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE s.status = 'not_departed'), count(*) FILTER (WHERE s.status = 'in_transit')
		FROM shipments s JOIN delivery_notes dn ON dn.id = s.delivery_note_id
		WHERE s.farm_id = $1 AND dn.date = $2::date AND dn.status = 'issued' AND s.status <> 'cancelled'`, b.farm, b.todayS).Scan(&total, &notDeparted, &inTransit); err != nil {
		return nil, err
	}
	rows, err := b.q.Query(ctx, `SELECT s.id::text, dn.number, s.status, c.name, dn.destination_city
		FROM shipments s JOIN delivery_notes dn ON dn.id = s.delivery_note_id JOIN customers c ON c.id = dn.customer_id
		WHERE s.farm_id = $1 AND dn.date = $2::date AND dn.status = 'issued' AND s.status <> 'cancelled'
		ORDER BY CASE s.status WHEN 'not_departed' THEN 0 WHEN 'in_transit' THEN 1 ELSE 2 END, dn.number DESC LIMIT 3`, b.farm, b.todayS)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, num, status, cust string
		var city *string
		if err := rows.Scan(&id, &num, &status, &cust, &city); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"id": id, "delivery_note_number": num, "status": status, "customer_name": cust, "destination_city": city})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return map[string]any{"total_count": total, "not_departed_count": notDeparted, "in_transit_count": inTransit, "items": items}, nil
}
