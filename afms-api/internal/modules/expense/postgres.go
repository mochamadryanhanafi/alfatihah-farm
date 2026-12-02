package expense

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/period"
)

// Postgres memenuhi Repo, Periods, dan Refs di PostgreSQL. Modul acuan: modul lain meniru pola ini
// (d.Q(ctx), SQL eksplisit, penomoran lewat docseq, periode lewat period, keunikan lewat constraint).
type Postgres struct{ d *db.DB }

// NewPostgres mengembalikan Deps berisi satu Postgres untuk ketiga port.
func NewPostgres(d *db.DB) Deps {
	p := &Postgres{d: d}
	return Deps{Repo: p, Periods: p, Refs: p}
}

// --- Repo -------------------------------------------------------------------------

const selectExpense = `
	SELECT e.id, e.farm_id, e.number, e.date, e.status, e.source, coalesce(e.source_ref, ''),
	       c.id, c.name, c."group", e.amount, coalesce(e.description, ''),
	       e.supplier_id, e.pen_id, e.livestock_id, e.partner_id, e.product_id,
	       coalesce(e.void_reason, ''), e.voided_at, e.created_by, coalesce(u.name, ''),
	       e.created_at, e.updated_at, e.version,
	       sp.name, pn.name, pt.name, pr.name, lv.eartag, lv.pen_id, lp.name, lv.partner_id, lpt.name
	FROM expenses e
	JOIN expense_categories c ON c.id = e.category_id
	LEFT JOIN users u ON u.id = e.created_by
	LEFT JOIN suppliers sp ON sp.id = e.supplier_id
	LEFT JOIN pens pn ON pn.id = e.pen_id
	LEFT JOIN partners pt ON pt.id = e.partner_id
	LEFT JOIN product_types pr ON pr.id = e.product_id
	LEFT JOIN livestock lv ON lv.id = e.livestock_id
	LEFT JOIN pens lp ON lp.id = lv.pen_id
	LEFT JOIN partners lpt ON lpt.id = lv.partner_id`

type rowScanner interface{ Scan(...any) error }

func scanExpense(r rowScanner) (*Expense, error) {
	var (
		e                                          Expense
		supplier, pen, livestock, partner, product *string
		createdBy                                  *string
		createdByName                              string
		// nama rujukan (LEFT JOIN; nil bila tak ada) + kandang/mitra ternak saat ini
		supplierName, penName, partnerName, productName, eartag *string
		lvPenID, lvPenName, lvPartnerID, lvPartnerName          *string
	)
	if err := r.Scan(&e.ID, &e.FarmID, &e.Number, &e.Date, &e.Status, &e.Source, &e.SourceRef,
		&e.Category.ID, &e.Category.Name, &e.Category.Group, &e.Amount, &e.Description,
		&supplier, &pen, &livestock, &partner, &product,
		&e.VoidReason, &e.VoidedAt, &createdBy, &createdByName,
		&e.CreatedAt, &e.UpdatedAt, &e.Version,
		&supplierName, &penName, &partnerName, &productName, &eartag, &lvPenID, &lvPenName, &lvPartnerID, &lvPartnerName); err != nil {
		return nil, err
	}
	str := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	if supplier != nil {
		e.Supplier = &Ref{ID: *supplier, Name: str(supplierName)}
	}
	if pen != nil {
		e.Allocation.Pen = &Ref{ID: *pen, Name: str(penName)}
	}
	if partner != nil {
		e.Allocation.Partner = &Ref{ID: *partner, Name: str(partnerName)}
	}
	if product != nil {
		e.Allocation.Product = &Ref{ID: *product, Name: str(productName)}
	}
	if livestock != nil {
		ls := &LivestockRef{ID: *livestock, Eartag: str(eartag)}
		if lvPenID != nil {
			ls.Pen = &Ref{ID: *lvPenID, Name: str(lvPenName)}
		}
		if lvPartnerID != nil {
			ls.Partner = &Ref{ID: *lvPartnerID, Name: str(lvPartnerName)}
		}
		e.Allocation.Livestock = ls
	}
	if createdBy != nil {
		e.CreatedBy = &Ref{ID: *createdBy, Name: createdByName}
	}
	return &e, nil
}

// baseWhere = semua saringan kecuali kelompok dan status (dasar kartu "per kelompok").
func baseWhere(f Filter, args *[]any) []string {
	var conds []string
	add := func(cond string, v any) {
		*args = append(*args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(*args))))
	}
	add("e.farm_id = ?", f.FarmID)
	if !f.From.IsZero() {
		add("e.date >= ?", f.From)
	}
	if !f.To.IsZero() {
		add("e.date <= ?", f.To)
	}
	if f.CategoryID != "" {
		add("e.category_id = ?", f.CategoryID)
	}
	if f.PenID != "" {
		add("e.pen_id = ?", f.PenID)
	}
	if f.SupplierID != "" {
		add("e.supplier_id = ?", f.SupplierID)
	}
	if f.Q != "" {
		// Nomor, keterangan, dan eartag ternak yang dialokasikan.
		add("(e.number ILIKE ? OR e.description ILIKE ? OR EXISTS (SELECT 1 FROM livestock lq WHERE lq.id = e.livestock_id AND lq.eartag ILIKE ?))", "%"+escapeLike(f.Q)+"%")
	}
	return conds
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (p *Postgres) List(ctx context.Context, f Filter) ([]Expense, int, Summary, error) {
	q := p.d.Q(ctx)
	var sum Summary

	build := func(withGroup, withStatus bool) (string, []any) {
		var args []any
		c := append([]string(nil), baseWhere(f, &args)...)
		if withGroup && f.Group != "" {
			args = append(args, f.Group)
			c = append(c, fmt.Sprintf(`c."group" = $%d`, len(args)))
		}
		if withStatus && len(f.Status) > 0 {
			args = append(args, f.Status)
			c = append(c, fmt.Sprintf(`e.status = ANY($%d)`, len(args)))
		}
		return strings.Join(c, " AND "), args
	}
	from := ` FROM expenses e JOIN expense_categories c ON c.id = e.category_id WHERE `

	// Kartu per kelompok: baris posted yang cocok dasar (tanpa saringan kelompok & status).
	w, args := build(false, false)
	rows, err := q.Query(ctx, `SELECT c."group", sum(e.amount)::bigint, count(*)`+from+w+` AND e.status = 'posted' GROUP BY c."group"`, args...)
	if err != nil {
		return nil, 0, sum, err
	}
	var postedAll int64
	for rows.Next() {
		var g GroupTotal
		if err := rows.Scan(&g.Group, &g.TotalAmount, &g.Count); err != nil {
			rows.Close()
			return nil, 0, sum, err
		}
		postedAll += g.TotalAmount
		sum.Groups = append(sum.Groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, sum, err
	}
	kept := sum.Groups[:0]
	for _, g := range sum.Groups {
		if g.TotalAmount == 0 {
			continue
		}
		if postedAll > 0 {
			g.SharePercent = math.Round(float64(g.TotalAmount)*1000/float64(postedAll)) / 10
		}
		kept = append(kept, g)
	}
	sum.Groups = kept
	sort.Slice(sum.Groups, func(i, j int) bool { return sum.Groups[i].TotalAmount > sum.Groups[j].TotalAmount })

	// Ringkasan: dasar + kelompok (termasuk void untuk RowCount; total hanya posted).
	w, args = build(true, false)
	if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(e.amount) FILTER (WHERE e.status = 'posted'), 0)::bigint`+from+w, args...).
		Scan(&sum.RowCount, &sum.TotalAmount); err != nil {
		return nil, 0, sum, err
	}

	// Daftar: dasar + kelompok + status.
	w, args = build(true, true)
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*)`+from+w, args...).Scan(&total); err != nil {
		return nil, 0, sum, err
	}
	listSQL := selectExpense + ` WHERE ` + w
	if f.AfterID != "" {
		args = append(args, f.AfterID)
		listSQL += fmt.Sprintf(` AND (e.date, e.number) < (SELECT a.date, a.number FROM expenses a WHERE a.id = $%d AND a.farm_id = e.farm_id)`, len(args))
	}
	args = append(args, f.Limit)
	listSQL += fmt.Sprintf(` ORDER BY e.date DESC, e.number DESC LIMIT $%d`, len(args))
	// selectExpense memakai alias c/u/e yang sama dengan w, sehingga w bisa dipakai ulang.
	rs, err := q.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rs.Close()
	var out []Expense
	for rs.Next() {
		e, err := scanExpense(rs)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *e)
	}
	return out, total, sum, rs.Err()
}

func (p *Postgres) Get(ctx context.Context, farmID, id string) (*Expense, error) {
	e, err := scanExpense(p.d.Q(ctx).QueryRow(ctx, selectExpense+` WHERE e.farm_id = $1 AND e.id = $2`, farmID, id))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return e, nil
}

func nullID(r *Ref) any {
	if r == nil || r.ID == "" {
		return nil
	}
	return r.ID
}

func (p *Postgres) Create(ctx context.Context, e *Expense) error {
	q := p.d.Q(ctx)
	num, err := docseq.Next(ctx, q, e.FarmID, "BIAYA", e.Date)
	if err != nil {
		return err
	}
	e.Number = num
	var livestockID any
	if e.Allocation.Livestock != nil {
		livestockID = e.Allocation.Livestock.ID
	}
	var createdBy any
	if e.CreatedBy != nil {
		createdBy = e.CreatedBy.ID
	}
	_, err = q.Exec(ctx, `INSERT INTO expenses
		(id, farm_id, number, date, status, source, source_ref, category_id, amount, description,
		 supplier_id, pen_id, livestock_id, partner_id, product_id, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,$9,NULLIF($10,''),$11,$12,$13,$14,$15,$16)`,
		e.ID, e.FarmID, e.Number, e.Date, e.Status, e.Source, e.SourceRef, e.Category.ID, e.Amount, e.Description,
		nullID(e.Supplier), nullID(e.Allocation.Pen), livestockID, nullID(e.Allocation.Partner), nullID(e.Allocation.Product), createdBy)
	if err != nil {
		return err
	}
	return q.QueryRow(ctx, `SELECT created_at, updated_at, version FROM expenses WHERE id = $1`, e.ID).Scan(&e.CreatedAt, &e.UpdatedAt, &e.Version)
}

func (p *Postgres) Update(ctx context.Context, e *Expense, expectVersion int) (bool, error) {
	var livestockID any
	if e.Allocation.Livestock != nil {
		livestockID = e.Allocation.Livestock.ID
	}
	tag, err := p.d.Q(ctx).Exec(ctx, `UPDATE expenses SET
			date = $3, category_id = $4, amount = $5, description = NULLIF($6, ''),
			supplier_id = $7, pen_id = $8, livestock_id = $9, partner_id = $10, product_id = $11,
			status = $12, void_reason = NULLIF($13, ''), voided_at = $14,
			version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $15`,
		e.ID, e.FarmID, e.Date, e.Category.ID, e.Amount, e.Description,
		nullID(e.Supplier), nullID(e.Allocation.Pen), livestockID, nullID(e.Allocation.Partner), nullID(e.Allocation.Product),
		e.Status, e.VoidReason, e.VoidedAt, expectVersion)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	return true, p.d.Q(ctx).QueryRow(ctx, `SELECT updated_at, version FROM expenses WHERE id = $1`, e.ID).Scan(&e.UpdatedAt, &e.Version)
}

// --- Periods ------------------------------------------------------------------------

func (p *Postgres) IsClosed(ctx context.Context, farmID string, date time.Time) (bool, error) {
	return period.IsClosed(ctx, p.d.Q(ctx), farmID, date)
}

// --- Refs ---------------------------------------------------------------------------

func (p *Postgres) Category(ctx context.Context, farmID, id string) (*Category, error) {
	var c Category
	err := p.d.Q(ctx).QueryRow(ctx, `SELECT id, name, "group" FROM expense_categories WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, id).
		Scan(&c.ID, &c.Name, &c.Group)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}
