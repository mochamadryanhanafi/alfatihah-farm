package admintools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// PeriodStore memenuhi PeriodRepo di PostgreSQL.
type PeriodStore struct{ d *db.DB }

// NewPeriodStore membuat adaptor PostgreSQL untuk periode.
func NewPeriodStore(d *db.DB) *PeriodStore { return &PeriodStore{d: d} }

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

type rowScanner interface{ Scan(...any) error }

// --- Period ---------------------------------------------------------------------

const selectPeriod = `
	SELECT ap.id, ap.farm_id, ap.year, ap.month, ap.status, ap.closed_at, ap.closed_by, coalesce(cu.name, ''),
	       coalesce(ap.note, ''), ap.reopened_at, ap.reopened_by, coalesce(ru.name, ''), coalesce(ap.reopen_reason, ''),
	       ap.version,
	       (SELECT count(*) FROM adjustments a WHERE a.farm_id = ap.farm_id AND a.status = 'pending'
	          AND a.source_period = to_char(make_date(ap.year, ap.month, 1), 'YYYY-MM'))
	FROM accounting_periods ap
	LEFT JOIN users cu ON cu.id = ap.closed_by
	LEFT JOIN users ru ON ru.id = ap.reopened_by`

func scanPeriod(r rowScanner) (*Period, error) {
	var (
		p                  Period
		closedBy, reopenBy *string
		cName, rName       string
	)
	if err := r.Scan(&p.ID, &p.FarmID, &p.Year, &p.Month, &p.Status, &p.ClosedAt, &closedBy, &cName,
		&p.Note, &p.ReopenedAt, &reopenBy, &rName, &p.ReopenReason, &p.Version, &p.Pending); err != nil {
		return nil, err
	}
	if closedBy != nil {
		p.ClosedBy = &Ref{ID: *closedBy, Name: cName}
	}
	if reopenBy != nil {
		p.ReopenedBy = &Ref{ID: *reopenBy, Name: rName}
	}
	return &p, nil
}

func (pg *PeriodStore) List(ctx context.Context, f PeriodFilter) ([]Period, int, PeriodSummary, int, error) {
	var sum PeriodSummary
	last := -1
	err := pg.d.InReadTx(ctx, func(ctx context.Context) error {
		q := pg.d.Q(ctx)
		// Ringkasan & periode closed terakhir: seluruh farm, tak ikut saringan.
		var lastYM *int
		var lastKey *string
		if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'closed'),
				max(year * 12 + month - 1) FILTER (WHERE status = 'closed'),
				to_char(make_date((max(year * 12 + month - 1) FILTER (WHERE status = 'closed')) / 12,
				                  (max(year * 12 + month - 1) FILTER (WHERE status = 'closed')) % 12 + 1, 1), 'YYYY-MM')
			FROM accounting_periods WHERE farm_id = $1 AND closed_at IS NOT NULL`, f.FarmID).Scan(&sum.ClosedCount, &lastYM, &lastKey); err != nil {
			return err
		}
		if lastYM != nil {
			last = *lastYM
			sum.LastClosed = *lastKey
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM adjustments WHERE farm_id = $1 AND status = 'pending'`, f.FarmID).Scan(&sum.PendingAdjustments); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, 0, sum, last, err
	}

	where := []string{"ap.farm_id = $1", "ap.closed_at IS NOT NULL"}
	args := []any{f.FarmID}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	if f.Q != "" {
		add(`(to_char(make_date(ap.year, ap.month, 1), 'YYYY-MM') ILIKE ? OR ap.note ILIKE ?)`, "%"+escapeLike(f.Q)+"%")
	}
	if f.Status != "" {
		add("ap.status = ?", f.Status)
	}
	if f.Year != 0 {
		add("ap.year = ?", f.Year)
	}
	var total int
	if err := pg.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM accounting_periods ap WHERE `+strings.Join(where, " AND "), args...).Scan(&total); err != nil {
		return nil, 0, sum, last, err
	}
	order := "DESC"
	cmp := "<"
	if !f.Desc {
		order, cmp = "ASC", ">"
	}
	if f.AfterYM >= 0 {
		add(`(ap.year * 12 + ap.month - 1) `+cmp+` ?`, f.AfterYM)
	}
	args = append(args, f.Limit)
	rows, err := pg.d.Q(ctx).Query(ctx, selectPeriod+` WHERE `+strings.Join(where, " AND ")+
		` ORDER BY ap.year `+order+`, ap.month `+order+fmt.Sprintf(` LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, 0, sum, last, err
	}
	defer rows.Close()
	var items []Period
	for rows.Next() {
		p, err := scanPeriod(rows)
		if err != nil {
			return nil, 0, sum, last, err
		}
		items = append(items, *p)
	}
	return items, total, sum, last, rows.Err()
}

func (pg *PeriodStore) Get(ctx context.Context, farmID, periodID string) (*Period, error) {
	p, err := scanPeriod(pg.d.Q(ctx).QueryRow(ctx, selectPeriod+` WHERE ap.farm_id = $1 AND ap.id = $2`, farmID, periodID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (pg *PeriodStore) GetMonth(ctx context.Context, farmID string, year, month int) (*Period, error) {
	p, err := scanPeriod(pg.d.Q(ctx).QueryRow(ctx, selectPeriod+` WHERE ap.farm_id = $1 AND ap.year = $2 AND ap.month = $3`, farmID, year, month))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (pg *PeriodStore) EnsureOpenRow(ctx context.Context, farmID string, year, month int) error {
	_, err := pg.d.Q(ctx).Exec(ctx, `INSERT INTO accounting_periods (farm_id, year, month, id) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		farmID, year, month, id.New())
	return err
}

const lockPeriod = `SELECT id, farm_id, year, month, status, closed_at, version FROM accounting_periods `

func scanLocked(r rowScanner) (*Period, error) {
	var p Period
	if err := r.Scan(&p.ID, &p.FarmID, &p.Year, &p.Month, &p.Status, &p.ClosedAt, &p.Version); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (pg *PeriodStore) LockMonth(ctx context.Context, farmID string, year, month int) (*Period, error) {
	if err := pg.EnsureOpenRow(ctx, farmID, year, month); err != nil {
		return nil, err
	}
	return scanLocked(pg.d.Q(ctx).QueryRow(ctx, lockPeriod+`WHERE farm_id = $1 AND year = $2 AND month = $3 FOR UPDATE`, farmID, year, month))
}

func (pg *PeriodStore) LockID(ctx context.Context, farmID, periodID string) (*Period, error) {
	return scanLocked(pg.d.Q(ctx).QueryRow(ctx, lockPeriod+`WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, periodID))
}

func (pg *PeriodStore) MarkClosed(ctx context.Context, p *Period, by, note string) error {
	// clock_timestamp: closed_at = saat penguncian benar-benar didapat, bukan awal transaksi.
	_, err := pg.d.Q(ctx).Exec(ctx, `UPDATE accounting_periods SET status = 'closed', closed_at = clock_timestamp(), closed_by = $2,
			note = NULLIF($3, ''), version = version + 1, updated_at = now() WHERE id = $1`, p.ID, by, note)
	return err
}

func (pg *PeriodStore) MarkReopened(ctx context.Context, p *Period, by, reason string) error {
	_, err := pg.d.Q(ctx).Exec(ctx, `UPDATE accounting_periods SET status = 'open', reopened_at = clock_timestamp(), reopened_by = $2,
			reopen_reason = $3, version = version + 1, updated_at = now() WHERE id = $1`, p.ID, by, reason)
	return err
}

func (pg *PeriodStore) HasClosedAfter(ctx context.Context, farmID string, year, month int) (bool, error) {
	var ok bool
	err := pg.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounting_periods WHERE farm_id = $1 AND status = 'closed'
		AND (year * 12 + month - 1) > $2)`, farmID, ym(year, month)).Scan(&ok)
	return ok, err
}

func (pg *PeriodStore) CountPendingAdjustments(ctx context.Context, farmID, period string) (int, error) {
	var n int
	err := pg.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM adjustments WHERE farm_id = $1 AND status = 'pending' AND source_period = $2`, farmID, period).Scan(&n)
	return n, err
}

// EnsureOpenRowsAll menyiapkan baris terbuka bulan [now-months, now] untuk semua farm aktif (dipakai pekerja latar).
func (pg *PeriodStore) EnsureOpenRowsAll(ctx context.Context, now time.Time, months int) error {
	cur := today(now)
	_, err := pg.d.Q(ctx).Exec(ctx, `
		INSERT INTO accounting_periods (farm_id, year, month, id)
		SELECT f.id, extract(year FROM m)::int, extract(month FROM m)::int, gen_random_uuid()
		FROM farms f
		CROSS JOIN generate_series(make_date($1, $2, 1) - make_interval(months => $3), make_date($1, $2, 1), interval '1 month') AS m
		WHERE f.is_active
		ON CONFLICT DO NOTHING`, cur.Year(), int(cur.Month()), months)
	return err
}
