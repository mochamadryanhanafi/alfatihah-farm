package opspenjualan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// LegacyFilter adalah saringan GET /v1/legacy-service-notes.
type LegacyFilter struct {
	Kind       string // aqiqah | fertilizer | ""
	CustomerID string
	Q          string
	From, To   time.Time
	Ascending  bool
	Offset     int
	Limit      int
}

// LegacyItem adalah satu baris catatan lama.
type LegacyItem struct {
	Name      string
	QtyMilli  int64
	Unit      string
	UnitPrice int64
	Subtotal  int64
}

// LegacyNote adalah catatan jasa lama (hanya-baca).
type LegacyNote struct {
	ID, Number   string
	Date         time.Time
	CustomerID   string // "" = tidak termigrasi
	CustomerName string
	Kind         string
	Items        []LegacyItem
	Total        int64
	Note         string
}

// LegacyResult = halaman + ringkasan.
type LegacyResult struct {
	Items   []LegacyNote
	Total   int
	HasMore bool
	Sum     int64
}

func likeEsc(s string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

// ListLegacyNotes — GET /v1/legacy-service-notes (servicenote.List). Hanya baca; snapshot konsisten (daftar + ringkasan).
func (s *Service) ListLegacyNotes(ctx context.Context, p *auth.Principal, f LegacyFilter) (*LegacyResult, error) {
	if f.Kind != "" && f.Kind != "aqiqah" && f.Kind != "fertilizer" {
		return nil, apperr.BadRequest("Parameter kind tidak dikenal.")
	}
	if f.CustomerID != "" && !validUUID(f.CustomerID) {
		return nil, apperr.BadRequest("Parameter customer_id tidak valid.")
	}
	var res LegacyResult
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		where := []string{"n.farm_id = $1"}
		args := []any{p.FarmID}
		add := func(cond string, v any) {
			args = append(args, v)
			where = append(where, strings.Replace(cond, "?", fmt.Sprintf("$%d", len(args)), 1))
		}
		if f.Kind != "" {
			add("n.kind = ?", f.Kind)
		}
		if f.CustomerID != "" {
			add("n.customer_id = ?", f.CustomerID)
		}
		if f.Q != "" {
			args = append(args, likeEsc(f.Q))
			where = append(where, fmt.Sprintf("(n.number ILIKE $%d OR n.customer_name ILIKE $%d)", len(args), len(args)))
		}
		if !f.From.IsZero() {
			add("n.date >= ?", civil(f.From))
		}
		if !f.To.IsZero() {
			add("n.date <= ?", civil(f.To))
		}
		w := strings.Join(where, " AND ")
		q := s.q(ctx)
		if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(n.total_amount), 0)::bigint FROM legacy_service_notes n WHERE `+w, args...).Scan(&res.Total, &res.Sum); err != nil {
			return err
		}
		order := "n.date DESC, n.number DESC"
		if f.Ascending {
			order = "n.date ASC, n.number ASC"
		}
		limit := f.Limit
		if limit <= 0 {
			limit = 20
		}
		args = append(args, limit+1, f.Offset)
		rows, err := q.Query(ctx, fmt.Sprintf(`SELECT n.id::text, n.number, n.date, coalesce(n.customer_id::text, ''), n.customer_name, n.kind, n.total_amount, coalesce(n.note, '')
			FROM legacy_service_notes n WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`, w, order, len(args)-1, len(args)), args...)
		if err != nil {
			return err
		}
		var notes []LegacyNote
		for rows.Next() {
			var n LegacyNote
			if err := rows.Scan(&n.ID, &n.Number, &n.Date, &n.CustomerID, &n.CustomerName, &n.Kind, &n.Total, &n.Note); err != nil {
				rows.Close()
				return err
			}
			notes = append(notes, n)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(notes) > limit {
			notes, res.HasMore = notes[:limit], true
		}
		for i := range notes {
			irows, err := q.Query(ctx, `SELECT name, qty::text, unit, unit_price, subtotal_amount FROM legacy_service_note_items WHERE note_id = $1 ORDER BY seq`, notes[i].ID)
			if err != nil {
				return err
			}
			for irows.Next() {
				var it LegacyItem
				var qty string
				if err := irows.Scan(&it.Name, &qty, &it.Unit, &it.UnitPrice, &it.Subtotal); err != nil {
					irows.Close()
					return err
				}
				it.QtyMilli = parseMilli(qty)
				notes[i].Items = append(notes[i].Items, it)
			}
			irows.Close()
			if err := irows.Err(); err != nil {
				return err
			}
		}
		res.Items = notes
		return nil
	})
	if err != nil {
		if db.PgError(err) != nil {
			return nil, internalErr(err)
		}
		return nil, apperr.From(err)
	}
	return &res, nil
}
