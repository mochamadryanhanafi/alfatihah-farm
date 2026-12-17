package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// notificationRetentionDays = masa tampil notifikasi (sama dengan modul umum).
const notificationRetentionDays = 90

// Service menghitung Dashboard dan Tren. Hanya membaca; semua query berlingkup farm_id.
type Service struct {
	db  *db.DB
	now func() time.Time
}

// NewService membuat Service; now nil = waktu sistem.
func NewService(d *db.DB, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{db: d, now: now}
}

// Today adalah tanggal kalender farm hari ini.
func (s *Service) Today() time.Time { return dayStart(s.now()) }

// honored: saringan yang dihormati tiap blok (§6.7).
var honored = map[string][]string{
	"population":        {"pen_id", "partner_id", "animal_type_id", "livestock_status"},
	"intakes":           {"pen_id", "partner_id", "animal_type_id", "livestock_status"},
	"conditions":        {"pen_id", "partner_id", "animal_type_id", "livestock_status"},
	"slaughter_storage": {"pen_id", "partner_id", "animal_type_id", "livestock_status"},
	"operations":        {"pen_id"},
	"finance":           {"customer_id"},
	"overdue_invoices":  {"customer_id"},
}

type farmSettings struct {
	slaughterReadyG *int64
	nearExpiryDays  int
}

func (s *Service) settings(ctx context.Context, q db.Querier, farmID string) (farmSettings, error) {
	out := farmSettings{nearExpiryDays: 7}
	var ready, near *string
	err := q.QueryRow(ctx, `SELECT value #>> '{operations,slaughter_ready_weight_g}', value #>> '{operations,near_expiry_days}'
		FROM farm_settings WHERE farm_id = $1 AND key = 'general'`, farmID).Scan(&ready, &near)
	if err != nil {
		if db.IsNoRows(err) {
			return out, nil
		}
		return out, apperr.Internal(err)
	}
	if ready != nil {
		if n, e := strconv.ParseInt(*ready, 10, 64); e == nil && n > 0 {
			out.slaughterReadyG = &n
		}
	}
	if near != nil {
		if n, e := strconv.Atoi(*near); e == nil && n > 0 {
			out.nearExpiryDays = n
		}
	}
	return out, nil
}

func internal(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	return apperr.Internal(err)
}

// Get — GET /v1/dashboard.
func (s *Service) Get(ctx context.Context, p *auth.Principal, f Filters) (*Dashboard, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	out := &Dashboard{LatestAlerts: []Alert{}}
	err := s.db.InReadTx(ctx, func(ctx context.Context) error {
		q := s.db.Q(ctx)
		farm := p.FarmID
		today := s.Today()
		set, err := s.settings(ctx, q, farm)
		if err != nil {
			return err
		}
		money := p.CanSeeMoney()
		supplied := f.supplied()
		out.Meta = Meta{
			Period:         MetaPeriod{Key: f.Period.Key, From: httpx.FormatDate(f.Period.From), To: httpx.FormatDate(f.Period.To)},
			FiltersHonored: map[string][]string{},
		}
		mark := func(block string) {
			var used []string
			for _, name := range honored[block] {
				if supplied[name] {
					used = append(used, name)
				}
			}
			if len(used) > 0 {
				out.Meta.FiltersHonored[block] = used
			}
		}

		if p.Can("livestock.view") {
			if out.Population, err = s.population(ctx, q, farm, f, set); err != nil {
				return err
			}
			if out.Intakes, err = s.intakes(ctx, q, farm, f, today); err != nil {
				return err
			}
			if out.Conditions, err = s.conditions(ctx, q, farm, f); err != nil {
				return err
			}
			mark("population")
			mark("intakes")
			mark("conditions")
		}
		if ops, err := s.operations(ctx, q, p, f, today); err != nil {
			return err
		} else if len(ops) > 0 {
			out.Operations = ops
			mark("operations")
		}
		if money {
			if out.Finance, err = s.finance(ctx, q, farm, f); err != nil {
				return err
			}
			mark("finance")
			if p.Can("invoice.view") {
				if out.OverdueInvoices, err = s.overdue(ctx, q, farm, f, today); err != nil {
					return err
				}
				mark("overdue_invoices")
			}
		}
		if ss, err := s.slaughterStorage(ctx, q, p, f, today, set); err != nil {
			return err
		} else if len(ss) > 0 {
			out.SlaughterStore = ss
			if p.Can("slaughter.view") {
				mark("slaughter_storage")
			}
		}
		if out.LatestAlerts, err = s.alerts(ctx, q, p, 5); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------
// Blok
// ---------------------------------------------------------------------------------------------

func (s *Service) population(ctx context.Context, q db.Querier, farm string, f Filters, set farmSettings) (*Population, error) {
	out := &Population{}
	b := &qb{}
	fa := b.add(farm)
	var readyG int64
	if set.slaughterReadyG != nil {
		readyG = *set.slaughterReadyG
	}
	rd := b.add(readyG)
	fl := f.livestock(b, "l", false)
	var ready int
	err := q.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE l.status = 'active'),
			count(*) FILTER (WHERE l.status = 'active' AND l.sex = 'male'),
			count(*) FILTER (WHERE l.status = 'active' AND l.sex = 'female'),
			count(*) FILTER (WHERE l.status = 'active' AND NOT l.is_quarantined AND l.condition <> 'sick'),
			count(*) FILTER (WHERE l.status = 'active' AND l.last_weight_g >= `+rd+`),
			count(*) FILTER (WHERE l.status = 'active' AND l.condition = 'sick'),
			count(*) FILTER (WHERE l.status = 'active' AND l.is_quarantined)
		FROM livestock l WHERE l.farm_id = `+fa+fl, b.args...).
		Scan(&out.InStockCount, &out.MaleCount, &out.FemaleCount, &out.ActiveCount, &ready, &out.SickCount, &out.QuarantinedCount)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if set.slaughterReadyG != nil {
		out.ReadyToSlaughterCount = &ready
	}

	b = &qb{}
	fa = b.add(farm)
	from, to := b.add(f.Period.From), b.add(f.Period.To)
	fl = f.livestock(b, "l", false)
	if err := q.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE e.category = 'sold'),
			count(*) FILTER (WHERE e.category = 'slaughtered'),
			count(*) FILTER (WHERE e.category = 'dead')
		FROM livestock_exits e JOIN livestock l ON l.id = e.livestock_id AND l.farm_id = e.farm_id
		WHERE e.farm_id = `+fa+` AND e.date BETWEEN `+from+`::date AND `+to+`::date`+fl, b.args...).
		Scan(&out.SoldCount, &out.SlaughteredCount, &out.DeadCount); err != nil {
		return nil, apperr.Internal(err)
	}
	out.ExitedCount = out.SoldCount + out.SlaughteredCount
	return out, nil
}

func (s *Service) intakes(ctx context.Context, q db.Querier, farm string, f Filters, today time.Time) (*Intakes, error) {
	wFrom := weekStart(today)
	wTo := wFrom.AddDate(0, 0, 6)
	mFrom := monthStart(today)
	mTo := mFrom.AddDate(0, 1, -1)
	b := &qb{}
	fa := b.add(farm)
	t, w1, w2, m1, m2 := b.add(today), b.add(wFrom), b.add(wTo), b.add(mFrom), b.add(mTo)
	fl := f.livestock(b, "l", false)
	out := &Intakes{}
	if err := q.QueryRow(ctx, `SELECT
			count(*) FILTER (WHERE i.entry_date = `+t+`::date), coalesce(sum(i.initial_weight_g) FILTER (WHERE i.entry_date = `+t+`::date), 0)::bigint,
			count(*) FILTER (WHERE i.entry_date BETWEEN `+w1+`::date AND `+w2+`::date), coalesce(sum(i.initial_weight_g) FILTER (WHERE i.entry_date BETWEEN `+w1+`::date AND `+w2+`::date), 0)::bigint,
			count(*) FILTER (WHERE i.entry_date BETWEEN `+m1+`::date AND `+m2+`::date), coalesce(sum(i.initial_weight_g) FILTER (WHERE i.entry_date BETWEEN `+m1+`::date AND `+m2+`::date), 0)::bigint
		FROM livestock_intakes i JOIN livestock l ON l.id = i.livestock_id AND l.farm_id = i.farm_id
		WHERE i.farm_id = `+fa+` AND i.entry_date BETWEEN LEAST(`+w1+`::date, `+m1+`::date) AND GREATEST(`+w2+`::date, `+m2+`::date)`+fl, b.args...).
		Scan(&out.Today.HeadCount, &out.Today.InitialWeight, &out.ThisWeek.HeadCount, &out.ThisWeek.InitialWeight, &out.ThisMonth.HeadCount, &out.ThisMonth.InitialWeight); err != nil {
		return nil, apperr.Internal(err)
	}

	b = &qb{}
	fa = b.add(farm)
	m1, m2 = b.add(mFrom), b.add(mTo)
	fl = f.livestock(b, "l", false)
	var ts TopSupplier
	err := q.QueryRow(ctx, `SELECT s.id::text, s.name, count(*)
		FROM livestock_intakes i JOIN livestock l ON l.id = i.livestock_id AND l.farm_id = i.farm_id
		JOIN suppliers s ON s.id = i.supplier_id AND s.farm_id = i.farm_id
		WHERE i.farm_id = `+fa+` AND i.entry_date BETWEEN `+m1+`::date AND `+m2+`::date`+fl+`
		GROUP BY s.id, s.name ORDER BY count(*) DESC, s.name, s.id LIMIT 1`, b.args...).Scan(&ts.ID, &ts.Name, &ts.HeadCount)
	switch {
	case err == nil:
		out.TopSupplier = &ts
	case db.IsNoRows(err):
	default:
		return nil, apperr.Internal(err)
	}
	return out, nil
}

func (s *Service) conditions(ctx context.Context, q db.Querier, farm string, f Filters) (*Conditions, error) {
	b := &qb{}
	fa := b.add(farm)
	fl := f.livestock(b, "l", false)
	rows, err := q.Query(ctx, `SELECT l.condition, count(*) FROM livestock l WHERE l.farm_id = `+fa+` AND l.status = 'active'`+fl+` GROUP BY l.condition`, b.args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			return nil, apperr.Internal(err)
		}
		counts[c] = n
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	out := &Conditions{Items: make([]ConditionCount, 0, len(livestockConditions))}
	for _, c := range livestockConditions {
		out.Items = append(out.Items, ConditionCount{Condition: c, Count: counts[c]})
	}
	b = &qb{}
	fa = b.add(farm)
	fl = f.livestock(b, "l", false)
	if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE l.farm_id = `+fa+` AND l.status = 'active' AND l.is_quarantined`+fl, b.args...).Scan(&out.QuarantinedCount); err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

// operations: tiap field punya izin sendiri; kosong bila tak ada satu pun yang diizinkan.
func (s *Service) operations(ctx context.Context, q db.Querier, p *auth.Principal, f Filters, today time.Time) (map[string]any, error) {
	out := map[string]any{}
	farm := p.FarmID
	if p.Can("farm.view") {
		b := &qb{}
		fa := b.add(farm)
		pen := ""
		if f.PenID != "" {
			pen = " AND pn.id = " + b.add(f.PenID) + "::uuid"
		}
		var penCount int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM pens pn WHERE pn.farm_id = `+fa+` AND pn.is_active`+pen, b.args...).Scan(&penCount); err != nil {
			return nil, apperr.Internal(err)
		}
		var blocks, empty int
		var capacity int64
		if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(b.capacity), 0)::bigint,
				count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM livestock l WHERE l.farm_id = b.farm_id AND l.block_id = b.id AND l.status = 'active'))
			FROM blocks b JOIN pens pn ON pn.id = b.pen_id WHERE b.farm_id = `+fa+` AND b.is_active AND pn.is_active`+pen, b.args...).Scan(&blocks, &capacity, &empty); err != nil {
			return nil, apperr.Internal(err)
		}
		lb := &qb{}
		lfa := lb.add(farm)
		lpen := ""
		if f.PenID != "" {
			lpen = " AND l.pen_id = " + lb.add(f.PenID) + "::uuid"
		}
		var pop int64
		if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock l JOIN pens pn ON pn.id = l.pen_id WHERE l.farm_id = `+lfa+` AND l.status = 'active' AND pn.is_active`+lpen, lb.args...).Scan(&pop); err != nil {
			return nil, apperr.Internal(err)
		}
		out["pen_count"] = penCount
		out["capacity"] = capacity
		out["utilization_percent"] = percent1(pop, capacity)
		out["block_count"] = blocks
		out["empty_block_count"] = empty
	}
	if p.Can("weighing.view") {
		b := &qb{}
		fa := b.add(farm)
		d := b.add(today)
		pen := ""
		if f.PenID != "" {
			pen = " AND l.pen_id = " + b.add(f.PenID) + "::uuid"
		}
		var n int
		if err := q.QueryRow(ctx, `SELECT count(DISTINCT w.livestock_id) FROM weighings w JOIN livestock l ON l.id = w.livestock_id AND l.farm_id = w.farm_id
			WHERE w.farm_id = `+fa+` AND w.date = `+d+`::date AND w.correction_state <> 'superseded'`+pen, b.args...).Scan(&n); err != nil {
			return nil, apperr.Internal(err)
		}
		out["weighed_today_count"] = n
	}
	if p.Can("transfer.view") {
		b := &qb{}
		fa := b.add(farm)
		d := b.add(today)
		pen := ""
		if f.PenID != "" {
			ph := b.add(f.PenID)
			pen = " AND (t.source_pen_id = " + ph + "::uuid OR t.dest_pen_id = " + ph + "::uuid)"
		}
		var n int64
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(t.livestock_count), 0)::bigint FROM transfers t WHERE t.farm_id = `+fa+` AND t.date = `+d+`::date`+pen, b.args...).Scan(&n); err != nil {
			return nil, apperr.Internal(err)
		}
		out["transferred_today_count"] = n
	}
	return out, nil
}

// finance 💰: dipanggil hanya bila finance.view. Saringan yang dihormati: customer_id (pendapatan & piutang;
// biaya tidak punya customer sehingga tidak tersaring).
func (s *Service) finance(ctx context.Context, q db.Querier, farm string, f Filters) (*FinanceBlock, error) {
	rev, exp, err := s.revExp(ctx, q, farm, f.Period.From, f.Period.To, f.CustomerID)
	if err != nil {
		return nil, err
	}
	b := &qb{}
	fa := b.add(farm)
	cust := ""
	if f.CustomerID != "" {
		cust = " AND i.customer_id = " + b.add(f.CustomerID) + "::uuid"
	}
	var recv int64
	if err := q.QueryRow(ctx, `SELECT coalesce(sum(i.total_amount - i.paid_amount), 0)::bigint FROM invoices i
		WHERE i.farm_id = `+fa+` AND i.status IN ('unpaid', 'partially_paid')`+cust, b.args...).Scan(&recv); err != nil {
		return nil, apperr.Internal(err)
	}
	out := &FinanceBlock{RevenueAmount: rev, ExpenseAmount: exp, ProfitAmount: rev - exp, ReceivableAmount: recv}
	if rev > 0 {
		m := percent1(rev-exp, rev)
		out.MarginPercent = &m
	}
	return out, nil
}

// revExp menjumlah pendapatan (posted) dan biaya (posted, termasuk koreksi sistem bertanda) dalam rentang.
func (s *Service) revExp(ctx context.Context, q db.Querier, farm string, from, to time.Time, customerID string) (rev, exp int64, err error) {
	b := &qb{}
	fa := b.add(farm)
	f1, t1 := b.add(from), b.add(to)
	join, cust := "", ""
	if customerID != "" {
		join = " JOIN invoices i ON i.id = r.invoice_id AND i.farm_id = r.farm_id"
		cust = " AND i.customer_id = " + b.add(customerID) + "::uuid"
	}
	if err = q.QueryRow(ctx, `SELECT coalesce(sum(r.total_amount), 0)::bigint FROM revenues r`+join+`
		WHERE r.farm_id = `+fa+` AND r.status = 'posted' AND r.date BETWEEN `+f1+`::date AND `+t1+`::date`+cust, b.args...).Scan(&rev); err != nil {
		return 0, 0, apperr.Internal(err)
	}
	if err = q.QueryRow(ctx, `SELECT coalesce(sum(e.amount), 0)::bigint FROM expenses e WHERE e.farm_id = $1 AND e.status = 'posted' AND e.date BETWEEN $2::date AND $3::date`,
		farm, from, to).Scan(&exp); err != nil {
		return 0, 0, apperr.Internal(err)
	}
	return rev, exp, nil
}

func (s *Service) overdue(ctx context.Context, q db.Querier, farm string, f Filters, today time.Time) (*OverdueInvoices, error) {
	b := &qb{}
	fa := b.add(farm)
	td := b.add(today)
	cust := ""
	if f.CustomerID != "" {
		cust = " AND i.customer_id = " + b.add(f.CustomerID) + "::uuid"
	}
	where := ` FROM invoices i JOIN customers c ON c.id = i.customer_id WHERE i.farm_id = ` + fa +
		` AND i.status IN ('unpaid', 'partially_paid') AND i.due_date < ` + td + `::date AND i.total_amount > i.paid_amount` + cust
	out := &OverdueInvoices{Items: []OverdueItem{}}
	if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(i.total_amount - i.paid_amount), 0)::bigint`+where, b.args...).Scan(&out.Count, &out.OutstandingAmount); err != nil {
		return nil, apperr.Internal(err)
	}
	rows, err := q.Query(ctx, `SELECT i.id::text, i.number, c.name, i.due_date::text, (`+td+`::date - i.due_date), (i.total_amount - i.paid_amount)`+where+
		` ORDER BY i.due_date, i.number LIMIT 10`, b.args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var it OverdueItem
		if err := rows.Scan(&it.ID, &it.Number, &it.CustomerName, &it.DueDate, &it.DaysOverdue, &it.OutstandingAmount); err != nil {
			return nil, apperr.Internal(err)
		}
		out.Items = append(out.Items, it)
	}
	return out, internal(rows.Err())
}

func (s *Service) slaughterStorage(ctx context.Context, q db.Querier, p *auth.Principal, f Filters, today time.Time, set farmSettings) (map[string]any, error) {
	out := map[string]any{}
	farm := p.FarmID
	if p.Can("slaughter.view") {
		// Semua karkas yang pernah tercatat (keputusan pemilik produk 17 Des 2026): tanpa saringan periode, status
		// karkas apa pun (fresh/stored/processed/shipped/rejected — semuanya sudah disembelih). Rendemen = rata-rata
		// tertimbang Σ karkas ÷ Σ hidup. Saringan ternak (kandang, mitra, jenis, status) tetap dihormati.
		b := &qb{}
		fa := b.add(farm)
		fl := f.livestock(b, "l", false)
		var n int
		var live, carc int64
		if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(c.live_weight_g), 0)::bigint, coalesce(sum(c.carcass_weight_g), 0)::bigint
			FROM carcasses c LEFT JOIN livestock l ON l.id = c.livestock_id AND l.farm_id = c.farm_id
			WHERE c.farm_id = `+fa+fl, b.args...).Scan(&n, &live, &carc); err != nil {
			return nil, apperr.Internal(err)
		}
		out["slaughtered_count"] = n
		if live > 0 {
			out["yield_percent"] = percent1(carc, live)
		} else {
			out["yield_percent"] = nil
		}
	}
	if p.Can("carcass.view") {
		var n int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM carcasses WHERE farm_id = $1 AND status IN ('fresh', 'stored')`, farm).Scan(&n); err != nil {
			return nil, apperr.Internal(err)
		}
		out["carcass_count"] = n
	}
	if p.Can("inventory.view") {
		var stock, capacity int64
		var near, expired int
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(ps.weight_g), 0)::bigint,
				count(*) FILTER (WHERE ps.weight_g > 0 AND ps.expires_on - $2::date BETWEEN 0 AND $3),
				count(*) FILTER (WHERE ps.weight_g > 0 AND ps.expires_on < $2::date)
			FROM product_stocks ps JOIN storage_locations sl ON sl.id = ps.location_id
			WHERE ps.farm_id = $1 AND sl.is_active`, farm, today, set.nearExpiryDays).Scan(&stock, &near, &expired); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(sl.capacity_weight_g), 0)::bigint FROM storage_locations sl JOIN warehouses w ON w.id = sl.warehouse_id
			WHERE sl.farm_id = $1 AND sl.is_active AND w.is_active`, farm).Scan(&capacity); err != nil {
			return nil, apperr.Internal(err)
		}
		out["cold_storage_stock_weight_g"] = stock
		out["utilization_percent"] = percent1(stock, capacity)
		out["near_expiry_count"] = near
		out["expired_count"] = expired
	}
	return out, nil
}

// alerts: notifikasi terakhir yang boleh dilihat p (sama dengan GET /v1/notifications); tanpa finance.view
// dipakai message_plain dan notifikasi yang teksnya memuat rupiah tanpa versi polos dibuang.
func (s *Service) alerts(ctx context.Context, q db.Querier, p *auth.Principal, limit int) ([]Alert, error) {
	out := []Alert{}
	since := s.now().AddDate(0, 0, -notificationRetentionDays)
	perms, err := q.Query(ctx, `SELECT DISTINCT required_permission FROM notifications WHERE farm_id = $1 AND created_at > $2`, p.FarmID, since)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	allowed := []string{}
	for perms.Next() {
		var perm string
		if err := perms.Scan(&perm); err != nil {
			perms.Close()
			return nil, apperr.Internal(err)
		}
		if p.Can(perm) {
			allowed = append(allowed, perm)
		}
	}
	perms.Close()
	if err := perms.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	if len(allowed) == 0 {
		return out, nil
	}
	moneyFilter := ""
	if !p.CanSeeMoney() {
		moneyFilter = ` AND n.title NOT LIKE '%Rp %' AND n.title NOT LIKE '%Rp.%' AND (n.message_plain IS NOT NULL OR (n.message NOT LIKE '%Rp %' AND n.message NOT LIKE '%Rp.%'))`
	}
	rows, err := q.Query(ctx, `SELECT n.id::text, n.type, n.severity, n.title, n.message, n.message_plain, n.target_screen, n.target_id, n.target_params, n.target_permission, n.created_at,
			EXISTS (SELECT 1 FROM notification_reads r WHERE r.notification_id = n.id AND r.user_id = $3)
		FROM notifications n
		WHERE n.farm_id = $1 AND n.created_at > $2 AND (n.user_id IS NULL OR n.user_id = $3) AND n.required_permission = ANY($4)`+moneyFilter+`
		ORDER BY n.created_at DESC, n.id DESC LIMIT $5`, p.FarmID, since, p.UserID, allowed, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			a                          Alert
			plain, tScreen, tID, tPerm *string
			params                     []byte
			at                         time.Time
		)
		if err := rows.Scan(&a.ID, &a.Type, &a.Severity, &a.Title, &a.Message, &plain, &tScreen, &tID, &params, &tPerm, &at, &a.IsRead); err != nil {
			return nil, apperr.Internal(err)
		}
		if plain != nil && !p.CanSeeMoney() {
			a.Message = *plain
		}
		a.CreatedAt = at.In(httpx.Jakarta).Format(time.RFC3339)
		if tScreen != nil && (tPerm == nil || p.Can(*tPerm)) {
			t := &AlertTarget{Screen: *tScreen, ID: tID, Params: map[string]any{}}
			if len(params) > 0 {
				_ = json.Unmarshal(params, &t.Params)
			}
			a.Target = t
		}
		out = append(out, a)
	}
	return out, internal(rows.Err())
}
