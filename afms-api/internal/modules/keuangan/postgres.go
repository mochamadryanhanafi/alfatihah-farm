package keuangan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// Store adalah akses PostgreSQL modul ini. Semua query berlingkup farm_id; memakai d.Q(ctx) sehingga
// ikut transaksi permintaan bila ada.
type Store struct{ d *db.DB }

// NewStore membuat Store.
func NewStore(d *db.DB) *Store { return &Store{d: d} }

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// argList membantu membangun WHERE dengan placeholder bernomor.
type argList struct {
	args  []any
	conds []string
}

func (a *argList) add(cond string, v any) {
	a.args = append(a.args, v)
	a.conds = append(a.conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(a.args))))
}

func (a *argList) where() string { return strings.Join(a.conds, " AND ") }

func (a *argList) clone() *argList {
	return &argList{args: append([]any(nil), a.args...), conds: append([]string(nil), a.conds...)}
}

// ---- Pendapatan --------------------------------------------------------------------------------------------

func (s *Store) ListRevenues(ctx context.Context, f RevenueFilter) (items []Revenue, total int, sum RevenueSummary, err error) {
	q := s.d.Q(ctx)
	base := &argList{}
	base.add("r.farm_id = ?", f.FarmID)
	if !f.From.IsZero() {
		base.add("r.date >= ?", f.From)
	}
	if !f.To.IsZero() {
		base.add("r.date <= ?", f.To)
	}
	if f.Q != "" {
		base.add("(r.number ILIKE ? OR r.party_name ILIKE ? OR r.invoice_number ILIKE ?)", "%"+escapeLike(f.Q)+"%")
	}

	// Ringkasan: periode + q, tanpa status.
	if err = q.QueryRow(ctx, `SELECT coalesce(sum(r.total_amount) FILTER (WHERE r.status = 'posted'), 0)::bigint,
			count(*) FILTER (WHERE r.status = 'posted') FROM revenues r WHERE `+base.where(), base.args...).
		Scan(&sum.TotalAmount, &sum.PostedCount); err != nil {
		return nil, 0, sum, err
	}

	list := base.clone()
	if len(f.Status) > 0 {
		list.add("r.status = ANY(?)", f.Status)
	}
	if err = q.QueryRow(ctx, `SELECT count(*) FROM revenues r WHERE `+list.where(), list.args...).Scan(&total); err != nil {
		return nil, 0, sum, err
	}

	order := ""
	switch f.Sort {
	case "", "-date":
		order = "r.date DESC, r.number DESC"
		if f.After.Number != "" {
			list.args = append(list.args, f.After.Date, f.After.Number)
			n := len(list.args)
			list.conds = append(list.conds, fmt.Sprintf("(r.date, r.number) < ($%d::date, $%d)", n-1, n))
		}
	case "date":
		order = "r.date ASC, r.number ASC"
		if f.After.Number != "" {
			list.args = append(list.args, f.After.Date, f.After.Number)
			n := len(list.args)
			list.conds = append(list.conds, fmt.Sprintf("(r.date, r.number) > ($%d::date, $%d)", n-1, n))
		}
	case "-number":
		order = "r.number DESC"
		if f.After.Number != "" {
			list.add("r.number < ?", f.After.Number)
		}
	case "number":
		order = "r.number ASC"
		if f.After.Number != "" {
			list.add("r.number > ?", f.After.Number)
		}
	}
	list.args = append(list.args, f.Limit)
	rows, err := q.Query(ctx, `SELECT r.id, r.number, r.date, r.status, r.source, r.party_name, r.category_name, coalesce(r.description, ''),
			r.total_amount, r.invoice_id::text, coalesce(r.invoice_number, ''), coalesce(r.void_reason, '')
		FROM revenues r WHERE `+list.where()+` ORDER BY `+order+fmt.Sprintf(` LIMIT $%d`, len(list.args)), list.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var r Revenue
		var inv *string
		if err = rows.Scan(&r.ID, &r.Number, &r.Date, &r.Status, &r.Source, &r.PartyName, &r.CategoryName, &r.Description,
			&r.TotalAmount, &inv, &r.InvoiceNumber, &r.VoidReason); err != nil {
			return nil, 0, sum, err
		}
		if inv != nil {
			r.InvoiceID = *inv
		}
		items = append(items, r)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, sum, err
	}
	rows.Close()
	closed, err := s.closedMonths(ctx, f.FarmID)
	if err != nil {
		return nil, 0, sum, err
	}
	for i := range items {
		items[i].PeriodClosed = closed[items[i].Date.Year()*100+int(items[i].Date.Month())]
	}
	return items, total, sum, nil
}

// ---- Profitabilitas ----------------------------------------------------------------------------------------

// sums menjalankan query "kunci, jumlah" menjadi peta; kunci NULL menjadi "".
func (s *Store) sums(ctx context.Context, sql string, args ...any) (map[string]int64, error) {
	rows, err := s.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] += v
	}
	return out, rows.Err()
}

func periodConds(a *argList, col string, from, to time.Time) {
	if !from.IsZero() {
		a.add(col+" >= ?", from)
	}
	if !to.IsZero() {
		a.add(col+" <= ?", to)
	}
}

// RevenueBy mengembalikan pendapatan posted per "pen" (pen_id, "" = tanpa kandang) atau "product" (product_group).
func (s *Store) RevenueBy(ctx context.Context, farmID, view string, from, to time.Time) (map[string]int64, error) {
	a := &argList{}
	a.add("r.farm_id = ?", farmID)
	a.conds = append(a.conds, "r.status = 'posted'")
	periodConds(a, "r.date", from, to)
	col := "l.pen_id::text"
	if view == ViewProduct {
		col = "l.product_group"
	}
	return s.sums(ctx, `SELECT coalesce(`+col+`, ''), sum(l.amount)::bigint FROM revenue_lines l JOIN revenues r ON r.id = l.revenue_id
		WHERE `+a.where()+` GROUP BY 1`, a.args...)
}

// CostBy mengembalikan biaya posted (tabel inti expenses) per "pen" (pen_id) atau "product" (product_id).
func (s *Store) CostBy(ctx context.Context, farmID, view string, from, to time.Time) (map[string]int64, error) {
	a := &argList{}
	a.add("e.farm_id = ?", farmID)
	a.conds = append(a.conds, "e.status = 'posted'")
	periodConds(a, "e.date", from, to)
	col := "e.pen_id::text"
	if view == ViewProduct {
		col = "e.product_id::text"
	}
	return s.sums(ctx, `SELECT coalesce(`+col+`, ''), sum(e.amount)::bigint FROM expenses e WHERE `+a.where()+` GROUP BY 1`, a.args...)
}

// ---- Mitra --------------------------------------------------------------------------------------------------

const liabilitySQL = `coalesce((SELECT sum(CASE l.direction WHEN 'increase' THEN l.amount ELSE -l.amount END)
	FROM partner_ledger_entries l WHERE l.partner_id = p.id AND l.farm_id = p.farm_id), 0)::bigint`

func (s *Store) ListPartners(ctx context.Context, f PartnerFilter) (items []Partner, total int, err error) {
	q := s.d.Q(ctx)
	w := &argList{}
	w.add("p.farm_id = ?", f.FarmID)
	if len(f.Status) > 0 {
		w.add("p.status = ANY(?)", f.Status)
	}
	if f.Q != "" {
		w.add("(p.name ILIKE ? OR p.pic_name ILIKE ?)", "%"+escapeLike(f.Q)+"%")
	}
	if err = q.QueryRow(ctx, `SELECT count(*) FROM partners p WHERE `+w.where(), w.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order, cmp := "lower(p.name), p.id", ">"
	if f.Desc {
		order, cmp = "lower(p.name) DESC, p.id DESC", "<"
	}
	if f.After.ID != "" {
		w.args = append(w.args, f.After.Name, f.After.ID)
		n := len(w.args)
		w.conds = append(w.conds, fmt.Sprintf("(lower(p.name), p.id) %s ($%d, $%d::uuid)", cmp, n-1, n))
	}
	w.args = append(w.args, f.Limit)
	rows, err := q.Query(ctx, `SELECT p.id, p.name, p.status, p.scheme, coalesce(p.pic_name, ''), lower(p.name), `+liabilitySQL+`
		FROM partners p WHERE `+w.where()+` ORDER BY `+order+fmt.Sprintf(` LIMIT $%d`, len(w.args)), w.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Partner
		if err = rows.Scan(&p.ID, &p.Name, &p.Status, &p.Scheme, &p.PicName, &p.NameKey, &p.LiabilityAmount); err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

// PartnerOverview: jumlah mitra, id semua mitra (untuk menjumlah ternak di stok), dan total kewajiban farm.
func (s *Store) PartnerOverview(ctx context.Context, farmID string) (ids []string, liability int64, err error) {
	q := s.d.Q(ctx)
	rows, err := q.Query(ctx, `SELECT id FROM partners WHERE farm_id = $1`, farmID)
	if err != nil {
		return nil, 0, err
	}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return nil, 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	err = q.QueryRow(ctx, `SELECT coalesce(sum(CASE direction WHEN 'increase' THEN amount ELSE -amount END), 0)::bigint
		FROM partner_ledger_entries WHERE farm_id = $1`, farmID).Scan(&liability)
	return ids, liability, err
}

// GetPartner mengembalikan nil, nil bila tidak ada di farm itu.
func (s *Store) GetPartner(ctx context.Context, farmID, id string) (*Partner, error) {
	var p Partner
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT p.id, p.name, p.status, p.scheme, coalesce(p.pic_name, ''), `+liabilitySQL+`,
		coalesce(p.code, ''), coalesce(p.phone, ''), coalesce(p.email, ''), coalesce(p.address, ''), coalesce(p.notes, ''),
		coalesce(p.bank_name, ''), coalesce(p.bank_account_number, ''), coalesce(p.bank_account_holder, ''), p.version
		FROM partners p WHERE p.id = $1 AND p.farm_id = $2`, id, farmID).
		Scan(&p.ID, &p.Name, &p.Status, &p.Scheme, &p.PicName, &p.LiabilityAmount,
			&p.Code, &p.Phone, &p.Email, &p.Address, &p.Notes, &p.BankName, &p.BankAccountNumber, &p.BankAccountHolder, &p.Version)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (s *Store) PartnerExists(ctx context.Context, farmID, id string) (bool, error) {
	var ok bool
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partners WHERE id = $1 AND farm_id = $2)`, id, farmID).Scan(&ok)
	return ok, err
}

func (s *Store) ListContracts(ctx context.Context, farmID, partnerID string, after ContractCursor, limit int) (items []Contract, total int, err error) {
	q := s.d.Q(ctx)
	if err = q.QueryRow(ctx, `SELECT count(*) FROM partner_contracts WHERE farm_id = $1 AND partner_id = $2`, farmID, partnerID).Scan(&total); err != nil {
		return nil, 0, err
	}
	args := []any{farmID, partnerID}
	cond := ""
	if after.ID != "" {
		args = append(args, after.Date, after.ID)
		cond = ` AND (c.start_date, c.id) < ($3::date, $4::uuid)`
	}
	args = append(args, limit)
	rows, err := q.Query(ctx, `SELECT c.id, c.number, c.status, c.scheme, c.share_first, c.share_second, c.start_date, c.end_date, coalesce(c.note, ''), c.version
		FROM partner_contracts c WHERE c.farm_id = $1 AND c.partner_id = $2`+cond+
		fmt.Sprintf(` ORDER BY c.start_date DESC, c.id DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Contract
		if err = rows.Scan(&c.ID, &c.Number, &c.Status, &c.Scheme, &c.ShareFirst, &c.ShareSecond, &c.StartDate, &c.EndDate, &c.Note, &c.Version); err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func (s *Store) ListLedger(ctx context.Context, farmID, partnerID string, after LedgerCursor, limit int) (items []LedgerEntry, seqs []int64, err error) {
	args := []any{farmID, partnerID}
	cond := ""
	if after.Seq != 0 {
		args = append(args, after.Date, after.Seq)
		cond = ` AND (l.date, l.seq) < ($3::date, $4::bigint)`
	}
	args = append(args, limit)
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id, l.date, l.description, l.direction, l.amount, l.balance_after_amount, l.seq
		FROM partner_ledger_entries l WHERE l.farm_id = $1 AND l.partner_id = $2`+cond+
		fmt.Sprintf(` ORDER BY l.date DESC, l.seq DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e LedgerEntry
		var seq int64
		if err = rows.Scan(&e.ID, &e.Date, &e.Description, &e.Direction, &e.Amount, &e.BalanceAfterAmount, &seq); err != nil {
			return nil, nil, err
		}
		items = append(items, e)
		seqs = append(seqs, seq)
	}
	return items, seqs, rows.Err()
}

// LedgerTotals: saldo kewajiban saat ini (jumlah arah) dan jumlah entri.
func (s *Store) LedgerTotals(ctx context.Context, farmID, partnerID string) (balance int64, count int, err error) {
	err = s.d.Q(ctx).QueryRow(ctx, `SELECT coalesce(sum(CASE direction WHEN 'increase' THEN amount ELSE -amount END), 0)::bigint, count(*)
		FROM partner_ledger_entries WHERE farm_id = $1 AND partner_id = $2`, farmID, partnerID).Scan(&balance, &count)
	return balance, count, err
}

// ---- Lookup -------------------------------------------------------------------------------------------------

func (s *Store) LookupExpenseCategories(ctx context.Context, farmID, group, q string, offset, limit int) (items []LookupItem, total int, err error) {
	w := &argList{}
	w.add("c.farm_id = ?", farmID)
	w.conds = append(w.conds, "c.is_active")
	if group != "" {
		w.add(`c."group" = ?`, group)
	}
	if q != "" {
		w.add("c.name ILIKE ?", "%"+escapeLike(q)+"%")
	}
	conn := s.d.Q(ctx)
	if err = conn.QueryRow(ctx, `SELECT count(*) FROM expense_categories c WHERE `+w.where(), w.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	// Urutan master: kelompok menurut urutan enum, lalu nama.
	var order strings.Builder
	order.WriteString("CASE c.\"group\" ")
	for i, g := range ExpenseGroups {
		fmt.Fprintf(&order, "WHEN '%s' THEN %d ", g.Code, i)
	}
	order.WriteString("ELSE 99 END, lower(c.name), c.id")
	w.args = append(w.args, limit, offset)
	rows, err := conn.Query(ctx, `SELECT c.id, c.name, c."group" FROM expense_categories c WHERE `+w.where()+
		` ORDER BY `+order.String()+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(w.args)-1, len(w.args)), w.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var it LookupItem
		if err = rows.Scan(&it.ID, &it.Label, &it.Extra); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

func (s *Store) LookupPartners(ctx context.Context, farmID, status, q string, offset, limit int) (items []LookupItem, total int, err error) {
	w := &argList{}
	w.add("p.farm_id = ?", farmID)
	w.add("p.status = ?", status)
	if q != "" {
		w.add("p.name ILIKE ?", "%"+escapeLike(q)+"%")
	}
	conn := s.d.Q(ctx)
	if err = conn.QueryRow(ctx, `SELECT count(*) FROM partners p WHERE `+w.where(), w.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	w.args = append(w.args, limit, offset)
	rows, err := conn.Query(ctx, `SELECT p.id, p.name, p.scheme FROM partners p WHERE `+w.where()+
		fmt.Sprintf(` ORDER BY lower(p.name), p.id LIMIT $%d OFFSET $%d`, len(w.args)-1, len(w.args)), w.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var it LookupItem
		if err = rows.Scan(&it.ID, &it.Label, &it.Extra); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

// closedMonths mengembalikan bulan periode yang sudah ditutup (kunci = tahun*100 + bulan). Baca-saja, tanpa kunci.
func (s *Store) closedMonths(ctx context.Context, farmID string) (map[int]bool, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT year, month FROM accounting_periods WHERE farm_id = $1 AND status = 'closed'`, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var y, m int
		if err := rows.Scan(&y, &m); err != nil {
			return nil, err
		}
		out[y*100+m] = true
	}
	return out, rows.Err()
}
