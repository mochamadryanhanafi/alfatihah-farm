package admintools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// AdjustmentStore memenuhi AdjustmentRepo di PostgreSQL.
type AdjustmentStore struct{ d *db.DB }

// NewAdjustmentStore membuat adaptor PostgreSQL untuk Adjustment.
func NewAdjustmentStore(d *db.DB) *AdjustmentStore { return &AdjustmentStore{d: d} }

const selectAdjustment = `
	SELECT a.id, a.farm_id, a.number, a.kind, a.status, a.source_type, a.source_id, a.source_number, a.source_date,
	       a.source_period, a.effective_date, a.amount_delta, a.category_id, coalesce(a.category_name, ''),
	       coalesce(a.description, ''), a.reason, a.requested_by, coalesce(ru.name, ''), a.requested_at,
	       a.decided_by, coalesce(du.name, ''), a.decided_at, coalesce(a.decision_note, ''),
	       a.result_type, a.result_id, a.result_number, a.version
	FROM adjustments a
	JOIN users ru ON ru.id = a.requested_by
	LEFT JOIN users du ON du.id = a.decided_by`

func scanAdjustment(r rowScanner) (*Adjustment, error) {
	var (
		a                    Adjustment
		catID, decBy         *string
		catName, decName     string
		resType, resID, resN *string
	)
	if err := r.Scan(&a.ID, &a.FarmID, &a.Number, &a.Kind, &a.Status, &a.Source.Type, &a.Source.ID, &a.Source.Number, &a.Source.Date,
		&a.SourcePeriod, &a.EffectiveDate, &a.AmountDelta, &catID, &catName,
		&a.Description, &a.Reason, &a.RequestedBy.ID, &a.RequestedBy.Name, &a.RequestedAt,
		&decBy, &decName, &a.DecidedAt, &a.DecisionNote,
		&resType, &resID, &resN, &a.Version); err != nil {
		return nil, err
	}
	if catID != nil {
		a.Category = &Ref{ID: *catID, Name: catName}
	}
	if decBy != nil {
		a.DecidedBy = &Ref{ID: *decBy, Name: decName}
	}
	if resID != nil && resType != nil && resN != nil {
		a.Result = &ResultRef{Type: *resType, ID: *resID, Number: *resN}
	}
	return &a, nil
}

func (s *AdjustmentStore) List(ctx context.Context, f AdjFilter) ([]Adjustment, int, AdjSummary, error) {
	var sum AdjSummary
	var items []Adjustment
	var total int
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'pending'), count(*) FILTER (WHERE status = 'approved'),
				count(*) FILTER (WHERE status = 'rejected') FROM adjustments WHERE farm_id = $1`, f.FarmID).Scan(&sum.Pending, &sum.Approved, &sum.Rejected); err != nil {
			return err
		}
		where := []string{"a.farm_id = $1"}
		args := []any{f.FarmID}
		add := func(cond string, v any) {
			args = append(args, v)
			where = append(where, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
		}
		if len(f.Statuses) > 0 {
			add("a.status = ANY(?)", f.Statuses)
		}
		if f.Kind != "" {
			add("a.kind = ?", f.Kind)
		}
		if f.SourcePeriod != "" {
			add("a.source_period = ?", f.SourcePeriod)
		}
		if f.Q != "" {
			add("(a.number ILIKE ? OR a.source_number ILIKE ? OR a.description ILIKE ?)", "%"+escapeLike(f.Q)+"%")
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM adjustments a WHERE `+strings.Join(where, " AND "), args...).Scan(&total); err != nil {
			return err
		}
		order, cmp := "DESC", "<"
		if f.Asc {
			order, cmp = "ASC", ">"
		}
		if !f.AfterAt.IsZero() {
			args = append(args, f.AfterAt, f.AfterID)
			where = append(where, fmt.Sprintf("(a.requested_at, a.id) %s ($%d, $%d::uuid)", cmp, len(args)-1, len(args)))
		}
		args = append(args, f.Limit)
		rows, err := q.Query(ctx, selectAdjustment+` WHERE `+strings.Join(where, " AND ")+
			` ORDER BY a.requested_at `+order+`, a.id `+order+fmt.Sprintf(` LIMIT $%d`, len(args)), args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanAdjustment(rows)
			if err != nil {
				return err
			}
			items = append(items, *a)
		}
		return rows.Err()
	})
	return items, total, sum, err
}

func (s *AdjustmentStore) get(ctx context.Context, farmID, adjID, lock string) (*Adjustment, error) {
	a, err := scanAdjustment(s.d.Q(ctx).QueryRow(ctx, selectAdjustment+` WHERE a.farm_id = $1 AND a.id = $2`+lock, farmID, adjID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return a, nil
}

func (s *AdjustmentStore) Get(ctx context.Context, farmID, adjID string) (*Adjustment, error) {
	return s.get(ctx, farmID, adjID, "")
}

func (s *AdjustmentStore) GetForUpdate(ctx context.Context, farmID, adjID string) (*Adjustment, error) {
	return s.get(ctx, farmID, adjID, " FOR UPDATE OF a")
}

func (s *AdjustmentStore) Insert(ctx context.Context, a *Adjustment) error {
	var catID, catName any
	if a.Category != nil {
		catID, catName = a.Category.ID, a.Category.Name
	}
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO adjustments (id, farm_id, number, kind, status, source_type, source_id, source_number,
			source_date, source_period, effective_date, amount_delta, category_id, category_name, description, reason,
			requested_by, requested_at, version)
		VALUES ($1, $2, $3, $4, 'pending', $5, $6, $7, $8, $9, $10, $11, $12, $13, NULLIF($14, ''), $15, $16, $17, 1)`,
		a.ID, a.FarmID, a.Number, a.Kind, a.Source.Type, a.Source.ID, a.Source.Number, a.Source.Date, a.SourcePeriod,
		a.EffectiveDate, a.AmountDelta, catID, catName, a.Description, a.Reason, a.RequestedBy.ID, a.RequestedAt)
	return err
}

func (s *AdjustmentStore) Decide(ctx context.Context, a *Adjustment, expectVersion int) (bool, error) {
	var resType, resID, resNum any
	if a.Result != nil {
		resType, resID, resNum = a.Result.Type, a.Result.ID, a.Result.Number
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE adjustments SET status = $3, decided_by = $4, decided_at = $5, decision_note = NULLIF($6, ''),
			result_type = $7, result_id = $8, result_number = $9, version = version + 1
		WHERE id = $1 AND farm_id = $2 AND version = $10 AND status = 'pending'`,
		a.ID, a.FarmID, a.Status, a.DecidedBy.ID, a.DecidedAt, a.DecisionNote, resType, resID, resNum, expectVersion)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *AdjustmentStore) NextNumber(ctx context.Context, farmID string, date time.Time) (string, error) {
	return docseq.Next(ctx, s.d.Q(ctx), farmID, "ADJ", date)
}

func (s *AdjustmentStore) ExpenseSource(ctx context.Context, farmID, expenseID string) (*SourceDoc, error) {
	var d SourceDoc
	var status string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT e.id, e.number, e.date, e.status, c.id, c.name
		FROM expenses e JOIN expense_categories c ON c.id = e.category_id
		WHERE e.farm_id = $1 AND e.id = $2`, farmID, expenseID).Scan(&d.ID, &d.Number, &d.Date, &status, &d.CategoryID, &d.CategoryName)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	d.Type, d.Void = "expense", status == "void"
	return &d, nil
}

func (s *AdjustmentStore) ExpenseCategory(ctx context.Context, farmID, categoryID string) (*Ref, error) {
	var r Ref
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id, name FROM expense_categories WHERE farm_id = $1 AND id = $2`, farmID, categoryID).Scan(&r.ID, &r.Name)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

// PostExpense menulis baris Biaya koreksi. Tidak memakai expense.PostSystem karena PostSystem menolak nominal
// negatif dan memilih kategori dari kelompok, sedangkan Adjustment butuh nominal bertanda dan kategori eksplisit
// (WA-15). Pola identik: nomor BIAYA dari docseq, source = 'system', source_ref unik (idempoten per Adjustment).
func (s *AdjustmentStore) PostExpense(ctx context.Context, in ExpenseCorrection) (Ref, error) {
	q := s.d.Q(ctx)
	var existing Ref
	err := q.QueryRow(ctx, `SELECT id, number FROM expenses WHERE farm_id = $1 AND source = 'system' AND source_ref = $2`, in.FarmID, in.SourceRef).Scan(&existing.ID, &existing.Name)
	if err == nil {
		return existing, nil
	}
	if !db.IsNoRows(err) {
		return Ref{}, err
	}
	number, err := docseq.Next(ctx, q, in.FarmID, "BIAYA", in.Date)
	if err != nil {
		return Ref{}, err
	}
	rid := id.New()
	var cat any
	if in.CategoryID != "" {
		cat = in.CategoryID
	}
	if cat == nil {
		return Ref{}, fmt.Errorf("admintools: kategori biaya koreksi kosong")
	}
	_, err = q.Exec(ctx, `INSERT INTO expenses (id, farm_id, number, date, status, source, source_ref, category_id, amount, description)
		VALUES ($1, $2, $3, $4, 'posted', 'system', $5, $6, $7, NULLIF($8, ''))`,
		rid, in.FarmID, number, in.Date, in.SourceRef, cat, in.AmountDelta, in.Description)
	if err != nil {
		return Ref{}, err
	}
	return Ref{ID: rid, Name: number}, nil
}
