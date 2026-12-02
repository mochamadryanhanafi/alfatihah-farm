package tim

import (
	"context"
	"fmt"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// LookupItem adalah butir pemilih sederhana (jabatan, kategori tugas, master tugas).
type LookupItem struct {
	ID       string
	Label    string
	Sublabel string
	Category *Ref // hanya master tugas
	k1, k2   string
}

// LookupCursor adalah posisi terakhir pada urutan (k1, k2, id).
type LookupCursor struct {
	K1 string `json:"a"`
	K2 string `json:"b"`
	ID string `json:"id"`
}

// Cursor mengembalikan kursor untuk butir ini.
func (i LookupItem) Cursor() LookupCursor { return LookupCursor{K1: i.k1, K2: i.k2, ID: i.ID} }

// LookupFilter adalah parameter lookup umum.
type LookupFilter struct {
	Q          string
	CategoryID string // hanya master tugas
	Limit      int
	After      *LookupCursor
}

// lookupSimple menjalankan satu query lookup berurut (k1, k2, id).
//
//	from: klausa FROM (tanpa WHERE); conds: kondisi tambahan; k1/k2: ekspresi kunci (text); cols: kolom label dan sublabel.
func (s *Service) lookupSimple(ctx context.Context, farmID string, f LookupFilter, from, k1, k2, labelCol, subCol, catCols string, extra func(*qb) []string, nameCol string) (items []LookupItem, total int, err error) {
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		conds := func(b *qb) string {
			c := []string{"x.farm_id = " + b.arg(farmID)}
			if f.Q != "" {
				c = append(c, nameCol+" ILIKE "+b.arg("%"+escapeLike(f.Q)+"%"))
			}
			if extra != nil {
				c = append(c, extra(b)...)
			}
			return strings.Join(c, " AND ")
		}
		cb := &qb{}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM `+from+` WHERE `+conds(cb), cb.args...).Scan(&total); err != nil {
			return err
		}
		lb := &qb{}
		where := conds(lb)
		if f.After != nil {
			where += fmt.Sprintf(" AND (%s, %s, x.id::text) > (%s::text, %s::text, %s::text)", k1, k2, lb.arg(f.After.K1), lb.arg(f.After.K2), lb.arg(f.After.ID))
		}
		rows, err := q.Query(ctx, `SELECT x.id::text, `+labelCol+`, `+subCol+`, `+catCols+`, `+k1+`, `+k2+` FROM `+from+` WHERE `+where+
			` ORDER BY `+k1+`, `+k2+`, x.id::text LIMIT `+lb.arg(f.Limit+1), lb.args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var it LookupItem
			var catID, catName string
			if err := rows.Scan(&it.ID, &it.Label, &it.Sublabel, &catID, &catName, &it.k1, &it.k2); err != nil {
				return err
			}
			if catID != "" {
				it.Category = &Ref{ID: catID, Name: catName}
			}
			items = append(items, it)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, 0, internal(err)
	}
	return items, total, nil
}

// LookupPositions — lookup.Positions.
func (s *Service) LookupPositions(ctx context.Context, p *auth.Principal, f LookupFilter) ([]LookupItem, int, error) {
	return s.lookupSimple(ctx, p.FarmID, f, `positions x`, `lower(x.name)`, `''::text`, `x.name`, `''::text`, `'', ''`,
		func(*qb) []string { return []string{"x.is_active"} }, `x.name`)
}

// LookupTaskCategories — lookup.TaskCategories.
func (s *Service) LookupTaskCategories(ctx context.Context, p *auth.Principal, f LookupFilter) ([]LookupItem, int, error) {
	return s.lookupSimple(ctx, p.FarmID, f, `task_categories x`, `lpad(x.sort_order::text, 8, '0')`, `lower(x.name)`, `x.name`, `''::text`, `'', ''`,
		func(*qb) []string { return []string{"x.is_active"} }, `x.name`)
}

// LookupTaskTemplates — lookup.TaskTemplates. sublabel = nama kategori.
func (s *Service) LookupTaskTemplates(ctx context.Context, p *auth.Principal, f LookupFilter) ([]LookupItem, int, error) {
	if f.CategoryID != "" && !IsUUID(f.CategoryID) {
		return nil, 0, apperr.BadRequest("Parameter category_id tidak valid.")
	}
	return s.lookupSimple(ctx, p.FarmID, f, `task_templates x LEFT JOIN task_categories c ON c.id = x.category_id`,
		`lower(x.name)`, `''::text`, `x.name`, `coalesce(c.name, '')`, `coalesce(c.id::text, ''), coalesce(c.name, '')`,
		func(b *qb) []string {
			c := []string{"x.is_active"}
			if f.CategoryID != "" {
				c = append(c, "x.category_id = "+b.arg(f.CategoryID))
			}
			return c
		}, `x.name`)
}

// EmployeeSublabel menyusun "{jabatan} · {kandang} · Shift {shift}" dari bagian yang ada.
func EmployeeSublabel(e *Employee) string {
	var parts []string
	if e.Position != nil {
		parts = append(parts, e.Position.Name)
	}
	if e.Placement != nil {
		if e.Placement.PenName != "" {
			parts = append(parts, e.Placement.PenName)
		}
		if l := shiftLabel[e.Placement.Shift]; l != "" {
			parts = append(parts, "Shift "+l)
		}
	}
	return strings.Join(parts, " · ")
}
