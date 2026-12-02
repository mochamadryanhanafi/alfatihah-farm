package dashboard

import (
	"context"
	"strconv"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// maxTrendDays membatasi rentang seri Ternak Masuk & Keluar agar jumlah titik tetap wajar.
const maxTrendDays = 3660

// Trends — GET /v1/dashboard/trends. Seri tanpa izin DIHILANGKAN dari peta; seri berizin tanpa data tetap `[]`.
// months 1–12 (bawaan 6) hanya untuk finance_monthly.
func (s *Service) Trends(ctx context.Context, p *auth.Principal, f Filters, months int) (map[string]any, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if months < 1 || months > 12 {
		return nil, apperr.BadRequest("Parameter months harus 1–12.")
	}
	if int(f.Period.To.Sub(f.Period.From).Hours()/24) > maxTrendDays {
		return nil, apperr.BadRequest("Rentang tanggal maksimal 10 tahun.")
	}
	out := map[string]any{}
	err := s.db.InReadTx(ctx, func(ctx context.Context) error {
		q := s.db.Q(ctx)
		today := s.Today()
		if p.CanSeeMoney() {
			fm, err := s.financeMonthly(ctx, q, p.FarmID, f, today, months)
			if err != nil {
				return err
			}
			out["finance_monthly"] = fm
		}
		if p.Can("farm.view") {
			pl, err := s.populationVsCapacity(ctx, q, p.FarmID, f)
			if err != nil {
				return err
			}
			out["population_vs_capacity"] = pl
		}
		if p.Can("livestock.view") {
			sc, err := s.statusComposition(ctx, q, p.FarmID, f)
			if err != nil {
				return err
			}
			out["status_composition"] = sc
			ie, err := s.intakeExit(ctx, q, p.FarmID, f)
			if err != nil {
				return err
			}
			out["intake_exit"] = ie
		}
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	return out, nil
}

func (s *Service) financeMonthly(ctx context.Context, q db.Querier, farm string, f Filters, today time.Time, months int) ([]FinanceMonth, error) {
	end := monthStart(today)
	start := end.AddDate(0, -(months - 1), 0)
	last := end.AddDate(0, 1, -1)

	b := &qb{}
	fa := b.add(farm)
	f1, t1 := b.add(start), b.add(last)
	join, cust := "", ""
	if f.CustomerID != "" {
		join = " JOIN invoices i ON i.id = r.invoice_id AND i.farm_id = r.farm_id"
		cust = " AND i.customer_id = " + b.add(f.CustomerID) + "::uuid"
	}
	rev, err := s.monthSums(ctx, q, `SELECT to_char(r.date, 'YYYY-MM'), sum(r.total_amount)::bigint FROM revenues r`+join+
		` WHERE r.farm_id = `+fa+` AND r.status = 'posted' AND r.date BETWEEN `+f1+`::date AND `+t1+`::date`+cust+` GROUP BY 1`, b.args)
	if err != nil {
		return nil, err
	}
	exp, err := s.monthSums(ctx, q, `SELECT to_char(e.date, 'YYYY-MM'), sum(e.amount)::bigint FROM expenses e
		WHERE e.farm_id = $1 AND e.status = 'posted' AND e.date BETWEEN $2::date AND $3::date GROUP BY 1`, []any{farm, start, last})
	if err != nil {
		return nil, err
	}
	out := make([]FinanceMonth, 0, months)
	for m := start; !m.After(end); m = m.AddDate(0, 1, 0) {
		key := m.Format("2006-01")
		out = append(out, FinanceMonth{Month: key, RevenueAmount: rev[key], ExpenseAmount: exp[key], ProfitAmount: rev[key] - exp[key]})
	}
	return out, nil
}

func (s *Service) monthSums(ctx context.Context, q db.Querier, sql string, args []any) (map[string]int64, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return nil, apperr.Internal(err)
		}
		out[k] = v
	}
	return out, internal(rows.Err())
}

// populationVsCapacity: posisi saat ini per kandang aktif; hanya saringan pen_id yang dihormati.
func (s *Service) populationVsCapacity(ctx context.Context, q db.Querier, farm string, f Filters) ([]PenLoad, error) {
	b := &qb{}
	fa := b.add(farm)
	pen := ""
	if f.PenID != "" {
		pen = " AND pn.id = " + b.add(f.PenID) + "::uuid"
	}
	rows, err := q.Query(ctx, `SELECT pn.id::text, pn.name,
			(SELECT coalesce(sum(b.capacity), 0) FROM blocks b WHERE b.farm_id = pn.farm_id AND b.pen_id = pn.id AND b.is_active)::int,
			(SELECT count(*) FROM livestock l WHERE l.farm_id = pn.farm_id AND l.pen_id = pn.id AND l.status = 'active')::int
		FROM pens pn WHERE pn.farm_id = `+fa+` AND pn.is_active`+pen+` ORDER BY pn.name, pn.id`, b.args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []PenLoad{}
	for rows.Next() {
		var l PenLoad
		if err := rows.Scan(&l.Pen.ID, &l.Pen.Name, &l.Capacity, &l.Population); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, l)
	}
	return out, internal(rows.Err())
}

func (s *Service) statusComposition(ctx context.Context, q db.Querier, farm string, f Filters) ([]StatusCount, error) {
	b := &qb{}
	fa := b.add(farm)
	fl := f.livestock(b, "l", false)
	rows, err := q.Query(ctx, `SELECT l.status, count(*) FROM livestock l WHERE l.farm_id = `+fa+fl+` GROUP BY l.status`, b.args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, apperr.Internal(err)
		}
		counts[st] = n
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	out := make([]StatusCount, 0, len(livestockStatuses))
	for _, st := range livestockStatuses {
		out = append(out, StatusCount{Status: st, Count: counts[st]})
	}
	return out, nil
}

// intakeExit: granularity day bila rentang <= 31 hari, selain itu month; semua bucket terisi (0 bila kosong).
func (s *Service) intakeExit(ctx context.Context, q db.Querier, farm string, f Filters) (*IntakeExit, error) {
	days := int(f.Period.To.Sub(f.Period.From).Hours()/24) + 1
	gran, layout, sqlFmt := "day", "2006-01-02", "YYYY-MM-DD"
	if days > 31 {
		gran, layout, sqlFmt = "month", "2006-01", "YYYY-MM"
	}
	count := func(table, dateCol string) (map[string]int, error) {
		b := &qb{}
		fa := b.add(farm)
		from, to := b.add(f.Period.From), b.add(f.Period.To)
		fl := f.livestock(b, "l", false)
		rows, err := q.Query(ctx, `SELECT to_char(x.`+dateCol+`, '`+sqlFmt+`'), count(*) FROM `+table+` x JOIN livestock l ON l.id = x.livestock_id AND l.farm_id = x.farm_id
			WHERE x.farm_id = `+fa+` AND x.`+dateCol+` BETWEEN `+from+`::date AND `+to+`::date`+fl+` GROUP BY 1`, b.args...)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		defer rows.Close()
		out := map[string]int{}
		for rows.Next() {
			var k string
			var n int
			if err := rows.Scan(&k, &n); err != nil {
				return nil, apperr.Internal(err)
			}
			out[k] = n
		}
		return out, internal(rows.Err())
	}
	in, err := count("livestock_intakes", "entry_date")
	if err != nil {
		return nil, err
	}
	ex, err := count("livestock_exits", "date")
	if err != nil {
		return nil, err
	}
	out := &IntakeExit{Granularity: gran, Points: []IntakePoint{}}
	if gran == "day" {
		for d := f.Period.From; !d.After(f.Period.To); d = d.AddDate(0, 0, 1) {
			k := d.Format(layout)
			out.Points = append(out.Points, IntakePoint{Bucket: k, IntakeCount: in[k], ExitCount: ex[k]})
		}
	} else {
		for m := monthStart(f.Period.From); !m.After(f.Period.To); m = m.AddDate(0, 1, 0) {
			k := m.Format(layout)
			out.Points = append(out.Points, IntakePoint{Bucket: k, IntakeCount: in[k], ExitCount: ex[k]})
		}
	}
	return out, nil
}

// ParseMonths membaca parameter months (bawaan 6).
func ParseMonths(s string) (int, error) {
	if s == "" {
		return 6, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 12 {
		return 0, apperr.BadRequest("Parameter months harus 1–12.")
	}
	return n, nil
}
