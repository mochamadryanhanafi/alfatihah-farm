package kandang

import (
	"context"
	"fmt"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// LookupRow adalah satu butir pemilih (konvensi §10): {id, label, sublabel, disabled, meta}.
type LookupRow struct {
	ID       string
	Label    string
	Sublabel *string
	Disabled bool
	Meta     map[string]any
}

func sub(s string) *string { return &s }

// lookupPage menjalankan kueri berhalaman umum: count + daftar baris dengan fungsi scan.
func (s *Service) lookupPage(ctx context.Context, b *qb, from, order string, cols string, lp ListParams, scan func(scanner) (LookupRow, error)) ([]LookupRow, httpPage, error) {
	q := s.q(ctx)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) `+from+` WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, httpPage{}, internal(err)
	}
	args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
	rows, err := q.Query(ctx, `SELECT `+cols+` `+from+` WHERE `+b.where()+` ORDER BY `+order+
		fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
	if err != nil {
		return nil, httpPage{}, internal(err)
	}
	defer rows.Close()
	var out []LookupRow
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return nil, httpPage{}, internal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, httpPage{}, internal(err)
	}
	more := len(out) > lp.Limit
	if more {
		out = out[:lp.Limit]
	}
	return out, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

// LookupPens — GET /v1/lookups/pens.
func (s *Service) LookupPens(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	b := &qb{}
	b.add("p.farm_id = ?", p.FarmID)
	b.raw("p.is_active")
	if lp.Q != "" {
		ph := b.ref(like(lp.Q))
		b.raw("(p.name ILIKE " + ph + " OR p.code ILIKE " + ph + ")")
	}
	return s.lookupPage(ctx, b, `FROM pens p`, `p.name, p.id`,
		`p.id, p.name, p.code, (SELECT count(*) FROM blocks x WHERE x.pen_id = p.id AND x.is_active)`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			var code string
			var n int
			if err := r.Scan(&row.ID, &row.Label, &code, &n); err != nil {
				return row, err
			}
			row.Sublabel = sub(fmt.Sprintf("%s · %d blok", code, n))
			row.Meta = map[string]any{"code": code}
			return row, nil
		})
}

// LookupBlocks — GET /v1/lookups/blocks. pen_id wajib; with_occupancy menambah isi/kapasitas (JANGAN dipakai form Serah Terima).
func (s *Service) LookupBlocks(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	if lp.PenID == "" || !validID(lp.PenID) {
		return nil, httpPage{}, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "pen_id", apperr.FieldRequired, "Kandang wajib dipilih.")
	}
	var stats map[string]Stats
	if lp.WithOccupy {
		var err error
		if stats, err = s.ls.BlockStats(ctx, p.FarmID, lp.PenID); err != nil {
			return nil, httpPage{}, internal(err)
		}
	}
	b := &qb{}
	b.add("b.farm_id = ?", p.FarmID)
	b.add("b.pen_id = ?", lp.PenID)
	b.raw("b.is_active")
	if lp.ExcludeBlock != "" {
		if !validID(lp.ExcludeBlock) {
			return nil, httpPage{}, apperr.BadRequest("Parameter exclude_block_id tidak valid.")
		}
		b.add("b.id <> ?", lp.ExcludeBlock)
	}
	if lp.Q != "" {
		ph := b.ref(like(lp.Q))
		b.raw("(b.name ILIKE " + ph + " OR b.code ILIKE " + ph + ")")
	}
	return s.lookupPage(ctx, b, `FROM blocks b`, `b.name, b.id`, `b.id, b.name, b.code, b.is_quarantine, b.capacity`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			var code string
			var isQ bool
			var capacity int
			if err := r.Scan(&row.ID, &row.Label, &code, &isQ, &capacity); err != nil {
				return row, err
			}
			row.Sublabel = sub(code)
			row.Meta = map[string]any{"code": code, "is_quarantine": isQ}
			if lp.WithOccupy {
				pop := stats[row.ID].Population
				rem := remaining(pop, capacity)
				row.Sublabel = sub(fmt.Sprintf("%s · %d/%d", code, pop, capacity))
				row.Disabled = rem == 0
				row.Meta["population"], row.Meta["capacity"], row.Meta["remaining"] = pop, capacity, rem
			}
			return row, nil
		})
}

// LookupStockItems — GET /v1/lookups/stock-items. last_price (💰) hanya untuk izin uang modul.
func (s *Service) LookupStockItems(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	b := &qb{}
	b.add("i.farm_id = ?", p.FarmID)
	status := ItemActive
	if len(lp.Status) == 1 && (lp.Status[0] == ItemActive || lp.Status[0] == ItemInactive) {
		status = lp.Status[0]
	} else if len(lp.Status) > 0 {
		return nil, httpPage{}, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	b.add("i.status = ?", status)
	if lp.CategoryID != "" {
		if !validID(lp.CategoryID) {
			return nil, httpPage{}, apperr.BadRequest("Parameter category_id tidak valid.")
		}
		b.add("i.category_id = ?", lp.CategoryID)
	}
	if lp.Kind != "" {
		switch lp.Kind {
		case KindFeed, KindMedicine, KindVitamin, KindSupplement, KindOther:
		default:
			return nil, httpPage{}, apperr.BadRequest("Parameter kind tidak dikenal.")
		}
		b.add("c.kind = ?", lp.Kind)
	}
	if lp.IsFeed != nil {
		if *lp.IsFeed {
			b.raw("c.kind = 'feed'")
		} else {
			b.raw("c.kind <> 'feed'")
		}
	}
	if lp.Q != "" {
		b.add("i.name ILIKE ?", like(lp.Q))
	}
	money := CanSeeMoney(p)
	return s.lookupPage(ctx, b, `FROM stock_items i JOIN stock_categories c ON c.id = i.category_id`, `c.sort_order, c.name, i.name, i.id`,
		`i.id, i.name, i.unit, c.name, i.code, coalesce(i.package_unit, ''), (i.package_size_qty * 1000)::bigint, (i.on_hand_qty * 1000)::bigint,
		 i.default_supplier_id::text, i.last_price`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			var name, unit, cat, code, pkgUnit string
			var pk *int64
			var oh int64
			var sup *string
			var last *int64
			if err := r.Scan(&row.ID, &name, &unit, &cat, &code, &pkgUnit, &pk, &oh, &sup, &last); err != nil {
				return row, err
			}
			row.Label = fmt.Sprintf("%s (%s)", name, unit)
			row.Sublabel = sub(fmt.Sprintf("%s · %s", cat, code))
			meta := map[string]any{"unit": unit, "package_unit": nilIfEmptyAny(pkgUnit), "package_size_qty": nil,
				"on_hand_qty": Qty(oh).String(), "default_supplier_id": sup}
			if pk != nil {
				meta["package_size_qty"] = Qty(*pk).String()
			}
			if money {
				meta["last_price"] = last
			}
			row.Meta = meta
			return row, nil
		})
}

func nilIfEmptyAny(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// LookupStockCategories — GET /v1/lookups/stock-categories.
func (s *Service) LookupStockCategories(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	b := &qb{}
	b.add("c.farm_id = ?", p.FarmID)
	b.raw("c.is_active")
	if lp.Q != "" {
		b.add("c.name ILIKE ?", like(lp.Q))
	}
	return s.lookupPage(ctx, b, `FROM stock_categories c`, `c.sort_order, c.name, c.id`, `c.id, c.name, c.kind`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			var kind string
			if err := r.Scan(&row.ID, &row.Label, &kind); err != nil {
				return row, err
			}
			row.Meta = map[string]any{"kind": kind}
			return row, nil
		})
}

// LookupSuppliers — GET /v1/lookups/suppliers (supplier aktif).
func (s *Service) LookupSuppliers(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	b := &qb{}
	b.add("s.farm_id = ?", p.FarmID)
	b.raw("s.is_active")
	if lp.Q != "" {
		b.add("s.name ILIKE ?", like(lp.Q))
	}
	return s.lookupPage(ctx, b, `FROM suppliers s`, `s.name, s.id`, `s.id, s.name`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			err := r.Scan(&row.ID, &row.Label)
			return row, err
		})
}

// LookupShifts — GET /v1/lookups/shifts.
func (s *Service) LookupShifts(ctx context.Context, p *auth.Principal, lp ListParams) ([]LookupRow, httpPage, error) {
	b := &qb{}
	b.add("h.farm_id = ?", p.FarmID)
	b.raw("h.is_active")
	if lp.Q != "" {
		b.add("h.name ILIKE ?", like(lp.Q))
	}
	return s.lookupPage(ctx, b, `FROM shifts h`, `h.sort_order, h.start_time, h.name`,
		`h.id, h.name, to_char(h.start_time, 'HH24:MI'), to_char(h.end_time, 'HH24:MI')`, lp,
		func(r scanner) (LookupRow, error) {
			var row LookupRow
			var st, en string
			if err := r.Scan(&row.ID, &row.Label, &st, &en); err != nil {
				return row, err
			}
			row.Sublabel = sub(dotTime(st) + "–" + dotTime(en))
			row.Meta = map[string]any{"start_time": st, "end_time": en}
			return row, nil
		})
}

func dotTime(hhmm string) string { return hhmm[:2] + "." + hhmm[3:] }
