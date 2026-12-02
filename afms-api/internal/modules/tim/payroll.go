package tim

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/period"
)

// Payroll adalah gaji satu ABK per bulan (kontrak §4.9). Seluruh nilai rupiah hanya dikirim ke pemegang payroll.view
// (endpoint menolak selain itu).
type Payroll struct {
	ID             string
	Employee       Ref
	Month          string
	Status         string
	Score          *int
	HasSlip        bool
	ApprovedAt     *time.Time
	PaidDate       string
	Method         string
	Base           int64
	Incentive      int64
	Overtime       int64
	Bonus          int64
	Deduction      int64
	ApprovedByName string
	PaidByName     string
	Version        int
	Actions        []string
	// Kolom kontrak 07 §7.
	Number       string
	PeriodFrom   string
	PeriodTo     string
	Note         string
	CancelledAt  *time.Time
	CancelReason string
}

// Total = pokok + insentif + lembur + bonus performa − potongan (dihitung server).
func (p *Payroll) Total() int64 { return p.Base + p.Incentive + p.Overtime + p.Bonus - p.Deduction }

// PayrollFilter adalah saringan daftar gaji.
type PayrollFilter struct {
	Month      string
	Status     string
	EmployeeID string
	Sort       string // employee_name | month | -month ("" = bawaan)
	Limit      int
	After      *PayrollCursor
}

// PayrollCursor: K = kunci urut (nama huruf kecil atau bulan), ID = id gaji.
type PayrollCursor struct {
	K  string `json:"k"`
	ID string `json:"id"`
}

// PayrollSummary mengikuti month (dan employee_id), tidak mengikuti status.
type PayrollSummary struct {
	Month           string // kosong = semua bulan
	AvailableMonths []string
	Total           int64
	EmployeeCount   int
	ApprovedCount   int
	PaidCount       int
}

const payrollSelect = `
	SELECT pr.id::text, e.id::text, e.name, pr.month, pr.status, pr.performance_score, pr.has_slip, pr.approved_at,
	       coalesce(pr.paid_date::text, ''), coalesce(pr.payment_method, ''),
	       coalesce(l.base, 0), coalesce(l.inc, 0), coalesce(l.ot, 0), coalesce(l.bonus, 0), coalesce(l.ded, 0),
	       coalesce(pr.approved_by_name, ''), coalesce(pr.paid_by_name, ''), pr.version,
	       coalesce(pr.number, ''), coalesce(pr.period_from::text, ''), coalesce(pr.period_to::text, ''), coalesce(pr.note, ''),
	       pr.cancelled_at, coalesce(pr.cancel_reason, '')
	FROM payrolls pr
	JOIN employees e ON e.id = pr.employee_id
	LEFT JOIN LATERAL (
		SELECT sum(amount) FILTER (WHERE kind = 'base_salary') AS base, sum(amount) FILTER (WHERE kind = 'incentive') AS inc,
		       sum(amount) FILTER (WHERE kind = 'overtime') AS ot, sum(amount) FILTER (WHERE kind = 'performance_bonus') AS bonus,
		       sum(amount) FILTER (WHERE kind = 'deduction') AS ded
		FROM payroll_lines WHERE payroll_id = pr.id) l ON true`

func scanPayroll(r scanner) (*Payroll, error) {
	var p Payroll
	if err := r.Scan(&p.ID, &p.Employee.ID, &p.Employee.Name, &p.Month, &p.Status, &p.Score, &p.HasSlip, &p.ApprovedAt,
		&p.PaidDate, &p.Method, &p.Base, &p.Incentive, &p.Overtime, &p.Bonus, &p.Deduction,
		&p.ApprovedByName, &p.PaidByName, &p.Version,
		&p.Number, &p.PeriodFrom, &p.PeriodTo, &p.Note, &p.CancelledAt, &p.CancelReason); err != nil {
		return nil, err
	}
	return &p, nil
}

// PayrollActions = izin × status (kontrak §5.9).
func PayrollActions(p *auth.Principal, pr *Payroll) []string {
	acts := []string{}
	if p.Can(PermPayrollManage) {
		switch pr.Status {
		case PayrollDraft:
			acts = append(acts, "approve")
		case PayrollApproved:
			acts = append(acts, "pay")
		}
	}
	if pr.HasSlip && p.Can(PermPayrollView) {
		acts = append(acts, "view_slip")
	}
	return acts
}

// ListPayrolls — payroll.List.
func (s *Service) ListPayrolls(ctx context.Context, p *auth.Principal, f PayrollFilter) (items []Payroll, total int, sum PayrollSummary, err error) {
	if f.Month != "" && !ValidMonth(f.Month) {
		return nil, 0, sum, apperr.BadRequest("Parameter month harus berbentuk YYYY-MM.")
	}
	if f.Status != "" && f.Status != PayrollDraft && f.Status != PayrollApproved && f.Status != PayrollPaid && f.Status != PayrollCancelled {
		return nil, 0, sum, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	if f.EmployeeID != "" && !IsUUID(f.EmployeeID) {
		return nil, 0, sum, apperr.BadRequest("Parameter employee_id tidak valid.")
	}
	sortKey := f.Sort
	if sortKey == "" {
		sortKey = "employee_name"
		if f.EmployeeID != "" {
			sortKey = "-month"
		}
	}
	switch sortKey {
	case "employee_name", "month", "-month":
	default:
		return nil, 0, sum, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		// Bulan efektif.
		ab := &qb{}
		aq := `SELECT DISTINCT month FROM payrolls WHERE farm_id = ` + ab.arg(p.FarmID)
		if f.EmployeeID != "" {
			aq += ` AND employee_id = ` + ab.arg(f.EmployeeID) + `::uuid`
		}
		rows, err := q.Query(ctx, aq+` ORDER BY month`, ab.args...)
		if err != nil {
			return err
		}
		sum.AvailableMonths = []string{}
		for rows.Next() {
			var m string
			if err := rows.Scan(&m); err != nil {
				rows.Close()
				return err
			}
			sum.AvailableMonths = append(sum.AvailableMonths, m)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		month := f.Month
		if month == "" && f.EmployeeID == "" && len(sum.AvailableMonths) > 0 {
			month = sum.AvailableMonths[len(sum.AvailableMonths)-1]
		}
		sum.Month = month

		base := func(b *qb, withStatus bool) string {
			c := []string{"pr.farm_id = " + b.arg(p.FarmID)}
			if month != "" {
				c = append(c, "pr.month = "+b.arg(month))
			}
			if f.EmployeeID != "" {
				c = append(c, "pr.employee_id = "+b.arg(f.EmployeeID)+"::uuid")
			}
			if withStatus && f.Status != "" {
				c = append(c, "pr.status = "+b.arg(f.Status))
			}
			return strings.Join(c, " AND ")
		}
		cb := &qb{}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM payrolls pr WHERE `+base(cb, true), cb.args...).Scan(&total); err != nil {
			return err
		}
		keyExpr, dir, cmp := "lower(e.name)", "ASC", ">"
		switch sortKey {
		case "month":
			keyExpr = "pr.month"
		case "-month":
			keyExpr, dir, cmp = "pr.month", "DESC", "<"
		}
		lb := &qb{}
		where := base(lb, true)
		if f.After != nil {
			where += fmt.Sprintf(" AND (%s, pr.id::text) %s (%s::text, %s::text)", keyExpr, cmp, lb.arg(f.After.K), lb.arg(f.After.ID))
		}
		lrows, err := q.Query(ctx, payrollSelect+` WHERE `+where+` ORDER BY `+keyExpr+` `+dir+`, pr.id::text `+dir+` LIMIT `+lb.arg(f.Limit+1), lb.args...)
		if err != nil {
			return err
		}
		defer lrows.Close()
		for lrows.Next() {
			pr, err := scanPayroll(lrows)
			if err != nil {
				return err
			}
			pr.Actions = PayrollActionsFull(p, pr)
			items = append(items, *pr)
		}
		if err := lrows.Err(); err != nil {
			return err
		}
		sb := &qb{}
		return q.QueryRow(ctx, `SELECT coalesce(sum(t.total) FILTER (WHERE pr.status <> 'cancelled'), 0), count(DISTINCT pr.employee_id) FILTER (WHERE pr.status <> 'cancelled'),
				count(*) FILTER (WHERE pr.status = 'approved'), count(*) FILTER (WHERE pr.status = 'paid')
			FROM payrolls pr
			LEFT JOIN LATERAL (SELECT coalesce(sum(CASE WHEN kind = 'deduction' THEN -amount ELSE amount END), 0) AS total
				FROM payroll_lines WHERE payroll_id = pr.id) t ON true
			WHERE `+base(sb, false), sb.args...).Scan(&sum.Total, &sum.EmployeeCount, &sum.ApprovedCount, &sum.PaidCount)
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return items, total, sum, nil
}

func (s *Service) getPayroll(ctx context.Context, farmID, payrollID string, forUpdate bool) (*Payroll, error) {
	if !IsUUID(payrollID) {
		return nil, nil
	}
	sql := payrollSelect + ` WHERE pr.farm_id = $1 AND pr.id = $2`
	if forUpdate {
		sql += ` FOR UPDATE OF pr`
	}
	pr, err := scanPayroll(s.d.Q(ctx).QueryRow(ctx, sql, farmID, payrollID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return pr, nil
}

// GetPayroll — payroll.Get.
func (s *Service) GetPayroll(ctx context.Context, p *auth.Principal, payrollID string) (*Payroll, error) {
	pr, err := s.getPayroll(ctx, p.FarmID, payrollID, false)
	if err != nil {
		return nil, internal(err)
	}
	if pr == nil {
		return nil, apperr.NotFound()
	}
	pr.Actions = PayrollActionsFull(p, pr)
	return pr, nil
}

func stateConflictPayroll() error {
	return apperr.StateConflict("Status gaji sudah berubah. Muat ulang untuk melihat keadaan terbaru.")
}

// ApprovePayroll — payroll.Approve.
func (s *Service) ApprovePayroll(ctx context.Context, p *auth.Principal, payrollID string, version int) (*Payroll, error) {
	pr, err := s.getPayroll(ctx, p.FarmID, payrollID, true)
	if err != nil {
		return nil, internal(err)
	}
	if pr == nil {
		return nil, apperr.NotFound()
	}
	if pr.Status != PayrollDraft {
		return nil, stateConflictPayroll()
	}
	if pr.Version != version {
		return nil, apperr.StaleVersion()
	}
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE payrolls SET status = 'approved', approved_by = $2, approved_by_name = $3, approved_at = $4,
			version = version + 1, updated_at = $4 WHERE id = $1`, pr.ID, p.UserID, p.Name, s.now()); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "payroll.approve", EntityType: "payroll", EntityID: pr.ID}); err != nil {
		return nil, internal(err)
	}
	return s.GetPayroll(ctx, p, pr.ID)
}

// PayInput adalah isian Catat Pembayaran Gaji.
type PayInput struct {
	Version       int
	PaymentMethod string
	PaidDate      string
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// PayPayroll — payroll.Pay. Satu transaksi: status paid, slip, dan biaya sistem (kelompok labor,
// SourceRef "payroll-<id>", tanggal = paid_date) diposting ke Biaya.
func (s *Service) PayPayroll(ctx context.Context, p *auth.Principal, payrollID string, in PayInput) (*Payroll, error) {
	pr, err := s.getPayroll(ctx, p.FarmID, payrollID, true)
	if err != nil {
		return nil, internal(err)
	}
	if pr == nil {
		return nil, apperr.NotFound()
	}
	if pr.Status != PayrollApproved {
		return nil, stateConflictPayroll()
	}
	if pr.Version != in.Version {
		return nil, apperr.StaleVersion()
	}
	var v apperr.Validation
	switch in.PaymentMethod {
	case PayTransfer, PayCash:
	case "":
		v.Add("payment_method", apperr.FieldRequired, "Metode wajib dipilih.")
	default:
		v.Add("payment_method", apperr.FieldInvalid, "Metode wajib dipilih.")
	}
	paid := time.Time{}
	if d, err := httpx.ParseDate(in.PaidDate); in.PaidDate == "" || err != nil {
		v.Add("paid_date", apperr.FieldRequired, "Tanggal bayar wajib diisi.")
	} else {
		paid = d
		approvedDay := ""
		if pr.ApprovedAt != nil {
			approvedDay = Today(*pr.ApprovedAt)
		}
		switch {
		case approvedDay != "" && httpx.FormatDate(d) < approvedDay:
			v.Add("paid_date", apperr.FieldOutOfRange, "Tanggal bayar tidak boleh sebelum tanggal disetujui.")
		case httpx.FormatDate(d) > s.today():
			v.Add("paid_date", apperr.FieldOutOfRange, "Tanggal bayar tidak boleh di masa depan.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	closed, err := period.IsClosed(ctx, q, p.FarmID, paid)
	if err != nil {
		return nil, internal(err)
	}
	if closed {
		msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", monthNames[paid.Month()-1], paid.Year())
		return nil, apperr.Unprocessable(apperr.CodePeriodClosed, msg,
			apperr.Field{Field: "paid_date", Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
	}
	var expenseID any
	if total := pr.Total(); total > 0 {
		eid, _, err := expense.PostSystem(ctx, q, expense.SystemInput{
			FarmID: p.FarmID, Date: paid, Group: "labor", Amount: total,
			Description: "Gaji ABK periode " + pr.Month, SourceRef: "payroll-" + pr.ID,
		})
		if err != nil {
			return nil, internal(err)
		}
		expenseID = eid
	}
	now := s.now()
	if _, err := q.Exec(ctx, `UPDATE payrolls SET status = 'paid', paid_by = $2, paid_by_name = $3, paid_date = $4::date, payment_method = $5,
			has_slip = true, expense_id = $6, version = version + 1, updated_at = $7 WHERE id = $1`,
		pr.ID, p.UserID, p.Name, httpx.FormatDate(paid), in.PaymentMethod, expenseID, now); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "payroll.pay", EntityType: "payroll", EntityID: pr.ID,
		Changes: map[string]any{"method": in.PaymentMethod}}); err != nil {
		return nil, internal(err)
	}
	return s.GetPayroll(ctx, p, pr.ID)
}
