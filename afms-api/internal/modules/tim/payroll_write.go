package tim

// Gaji — buat, ubah draf, batalkan, dan gaji pokok ABK (docs/endpoints/07-web-admin.md §6.17).
// Berkas ini dimiliki agen "gajimutasi"; melengkapi payroll.go (daftar/detail/setujui/bayar) tanpa mengubah perilakunya.

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Izin & enum tambahan gaji.
const (
	PermPayrollVoid = "payroll.void"

	PayrollCancelled = "cancelled"

	PayrollModeAll    = "all_active"
	PayrollModeSingle = "single"

	SkipAlreadyExists = "already_exists"
	SkipNoSalary      = "no_salary"

	// MaxSalaryAmount adalah batas atas nominal gaji (rupiah; kontrak §6.17.2).
	MaxSalaryAmount int64 = 100_000_000_000

	maxPayrollNote  = 300
	maxPayrollSpan  = 366 // hari, inklusif
	payrollSrcPrefx = "payroll-"
)

// PayrollFull adalah Payroll + kolom yang ditambahkan kontrak 07 §7.
type PayrollFull struct {
	Payroll
}

// PayrollSkip adalah ABK yang dilewati saat membuat slip massal.
type PayrollSkip struct {
	Employee Ref
	Reason   string
}

// PayrollCreateInput adalah isian Buat Slip Gaji.
type PayrollCreateInput struct {
	Mode, Month, EmployeeID, PeriodFrom, PeriodTo string
	Note                                          *string
}

// PayrollCreateResult adalah hasil Buat Slip Gaji.
type PayrollCreateResult struct {
	Created []PayrollFull
	Skipped []PayrollSkip
}

// PayrollActionsFull = PayrollActions + edit (draft) + cancel (payroll.void; draft/approved/paid), kontrak §6.17.3.
func PayrollActionsFull(p *auth.Principal, pr *Payroll) []string {
	acts := PayrollActions(p, pr)
	if pr.Status == PayrollDraft && p.Can(PermPayrollManage) {
		acts = append(acts, "edit")
	}
	if (pr.Status == PayrollDraft || pr.Status == PayrollApproved || pr.Status == PayrollPaid) && p.Can(PermPayrollVoid) {
		acts = append(acts, "cancel")
	}
	return acts
}

// loadPayrollFull membaca slip lengkap. forUpdate mengunci baris slip.
func (s *Service) loadPayrollFull(ctx context.Context, farmID, payrollID string, forUpdate bool) (*PayrollFull, error) {
	pr, err := s.getPayroll(ctx, farmID, payrollID, forUpdate)
	if err != nil || pr == nil {
		return nil, err
	}
	f := &PayrollFull{Payroll: *pr}
	f.Actions = nil
	return f, nil
}

func (s *Service) payrollResult(ctx context.Context, p *auth.Principal, payrollID string) (*PayrollFull, error) {
	f, err := s.loadPayrollFull(ctx, p.FarmID, payrollID, false)
	if err != nil {
		return nil, internal(err)
	}
	if f == nil {
		return nil, apperr.NotFound()
	}
	f.Actions = PayrollActionsFull(p, &f.Payroll)
	return f, nil
}

func monthLastDay(month string) string {
	t, _ := time.Parse("2006-01", month)
	return t.AddDate(0, 1, -1).Format("2006-01-02")
}

// CreatePayrolls — payroll.Create (§6.17.1). Satu transaksi; menjalankan ulang bulan yang sama tidak membuat slip ganda.
func (s *Service) CreatePayrolls(ctx context.Context, p *auth.Principal, in PayrollCreateInput) (*PayrollCreateResult, error) {
	var v apperr.Validation
	note := ""
	if in.Note != nil {
		note = trimmed(*in.Note)
		if runeLen(note) > maxPayrollNote {
			v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
		}
	}
	var from, to time.Time
	switch in.Mode {
	case PayrollModeAll:
		switch {
		case in.Month == "":
			v.Add("month", apperr.FieldRequired, "Bulan wajib diisi.")
		case !ValidMonth(in.Month):
			v.Add("month", apperr.FieldInvalid, "Bulan harus berbentuk YYYY-MM.")
		case in.Month > MonthOf(s.now()):
			v.Add("month", apperr.FieldOutOfRange, "Bulan tidak boleh di masa depan.")
		}
	case PayrollModeSingle:
		if in.EmployeeID == "" {
			v.Add("employee_id", apperr.FieldRequired, "ABK wajib dipilih.")
		}
		var ef, et error
		if in.PeriodFrom == "" {
			ef = fmt.Errorf("kosong")
		} else {
			from, ef = httpx.ParseDate(in.PeriodFrom)
		}
		if in.PeriodTo == "" {
			et = fmt.Errorf("kosong")
		} else {
			to, et = httpx.ParseDate(in.PeriodTo)
		}
		if ef != nil {
			v.Add("period_from", apperr.FieldRequired, "Tanggal mulai dan selesai wajib diisi.")
		}
		if et != nil {
			v.Add("period_to", apperr.FieldRequired, "Tanggal mulai dan selesai wajib diisi.")
		}
		if ef == nil && et == nil {
			switch {
			case from.After(to):
				v.Add("period_from", apperr.FieldInvalid, "Tanggal mulai tidak boleh setelah tanggal selesai.")
			case int(to.Sub(from).Hours()/24)+1 > maxPayrollSpan:
				v.Add("period_to", apperr.FieldOutOfRange, "Rentang periode maksimal 366 hari.")
			}
		}
	default:
		v.Add("mode", apperr.FieldRequired, "Pilih mode pembuatan slip.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	q := s.d.Q(ctx)
	res := &PayrollCreateResult{Created: []PayrollFull{}, Skipped: []PayrollSkip{}}
	type empRow struct {
		id, name       string
		base, inc, ded int64
	}
	var emps []empRow
	var month, dateFrom, dateTo string
	numDate := time.Time{}

	if in.Mode == PayrollModeAll {
		month = in.Month
		dateFrom, _ = MonthBounds(month)
		dateTo = monthLastDay(month)
		numDate, _ = httpx.ParseDate(dateFrom)
		rows, err := q.Query(ctx, `SELECT id::text, name, base_salary_amount, incentive_amount, deduction_amount FROM employees
			WHERE farm_id = $1 AND status = 'active' AND (join_date IS NULL OR join_date <= $2::date)
			ORDER BY lower(name), id FOR UPDATE`, p.FarmID, dateTo)
		if err != nil {
			return nil, internal(err)
		}
		for rows.Next() {
			var e empRow
			if err := rows.Scan(&e.id, &e.name, &e.base, &e.inc, &e.ded); err != nil {
				rows.Close()
				return nil, internal(err)
			}
			emps = append(emps, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, internal(err)
		}
	} else {
		dateFrom, dateTo = httpx.FormatDate(from), httpx.FormatDate(to)
		month = dateTo[:7]
		numDate = to
		var e empRow
		notFound := apperr.Unprocessable(apperr.CodeReferenceNotFound, "Ada isian yang belum benar.",
			apperr.Field{Field: "employee_id", Code: apperr.FieldNotFound, Message: "ABK tidak ditemukan."})
		if !IsUUID(in.EmployeeID) {
			return nil, notFound
		}
		err := q.QueryRow(ctx, `SELECT id::text, name, base_salary_amount, incentive_amount, deduction_amount FROM employees
			WHERE farm_id = $1 AND id = $2 FOR UPDATE`, p.FarmID, in.EmployeeID).Scan(&e.id, &e.name, &e.base, &e.inc, &e.ded)
		if err != nil {
			if db.IsNoRows(err) {
				return nil, notFound
			}
			return nil, internal(err)
		}
		emps = []empRow{e}
	}

	for _, e := range emps {
		// Irisan dengan slip lain yang belum dibatalkan (slip bulanan = seluruh bulannya).
		var dupNumber, dupMonth *string
		err := q.QueryRow(ctx, `SELECT number, month FROM payrolls
			WHERE farm_id = $1 AND employee_id = $2 AND status <> 'cancelled'
			  AND coalesce(period_from, (month || '-01')::date) <= $4::date
			  AND coalesce(period_to, ((month || '-01')::date + interval '1 month - 1 day')::date) >= $3::date
			ORDER BY created_at LIMIT 1`, p.FarmID, e.id, dateFrom, dateTo).Scan(&dupNumber, &dupMonth)
		dup := err == nil
		if err != nil && !db.IsNoRows(err) {
			return nil, internal(err)
		}
		if in.Mode == PayrollModeAll {
			// Mode massal: satu slip per ABK per bulan; yang sudah punya (slip apa pun bulan itu) dilewati.
			var n int
			if err := q.QueryRow(ctx, `SELECT count(*) FROM payrolls WHERE farm_id = $1 AND employee_id = $2 AND month = $3 AND status <> 'cancelled'`,
				p.FarmID, e.id, month).Scan(&n); err != nil {
				return nil, internal(err)
			}
			if n > 0 || dup {
				res.Skipped = append(res.Skipped, PayrollSkip{Employee: Ref{ID: e.id, Name: e.name}, Reason: SkipAlreadyExists})
				continue
			}
			if e.base <= 0 {
				res.Skipped = append(res.Skipped, PayrollSkip{Employee: Ref{ID: e.id, Name: e.name}, Reason: SkipNoSalary})
				continue
			}
		} else if dup {
			label := "bulan " + *dupMonth
			if dupNumber != nil {
				label = *dupNumber
			}
			return nil, apperr.Duplicate(fmt.Sprintf("Slip gaji ABK ini untuk periode tersebut sudah ada (%s).", label))
		}

		var score *int
		rows, err := s.perfRows(ctx, p.FarmID, month, e.id, "", false)
		if err != nil {
			return nil, internal(err)
		}
		if len(rows) == 1 && rows[0].HasData() {
			sc := ScorePerformance(rows[0].Input()).Score
			score = &sc
		}
		number, err := docseq.Next(ctx, q, p.FarmID, "GAJI", numDate)
		if err != nil {
			return nil, internal(err)
		}
		pid := id.New()
		if _, err := q.Exec(ctx, `INSERT INTO payrolls (id, farm_id, employee_id, month, status, performance_score, number, period_from, period_to, note, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'draft', $5, $6, $7::date, $8::date, $9, 1, $10, $10)`,
			pid, p.FarmID, e.id, month, score, number, dateFrom, dateTo, nz(note), s.now()); err != nil {
			return nil, internal(err)
		}
		for kind, amt := range map[string]int64{"base_salary": e.base, "incentive": e.inc, "overtime": 0, "performance_bonus": 0, "deduction": e.ded} {
			if _, err := q.Exec(ctx, `INSERT INTO payroll_lines (payroll_id, kind, amount) VALUES ($1, $2, $3)`, pid, kind, amt); err != nil {
				return nil, internal(err)
			}
		}
		if err := audit.Write(ctx, q, audit.Entry{Action: "payroll.create", EntityType: "payroll", EntityID: pid,
			Changes: map[string]any{"number": number, "mode": in.Mode, "month": month}}); err != nil {
			return nil, internal(err)
		}
		full, err := s.payrollResult(ctx, p, pid)
		if err != nil {
			return nil, err
		}
		res.Created = append(res.Created, *full)
	}
	return res, nil
}

// PayrollUpdateInput adalah isian Ubah Slip Draf; nil = tidak dikirim.
type PayrollUpdateInput struct {
	Version                                     int
	Base, Incentive, Overtime, Bonus, Deduction *int64
	Note                                        Opt[string]
}

// UpdatePayroll — payroll.Update (§6.17.2). Hanya draft; total dihitung server dan tak boleh negatif.
func (s *Service) UpdatePayroll(ctx context.Context, p *auth.Principal, payrollID string, in PayrollUpdateInput) (*PayrollFull, error) {
	pr, err := s.getPayroll(ctx, p.FarmID, payrollID, true)
	if err != nil {
		return nil, internal(err)
	}
	if pr == nil {
		return nil, apperr.NotFound()
	}
	switch pr.Status {
	case PayrollDraft:
	case PayrollCancelled:
		return nil, apperr.StateConflict("Slip gaji sudah dibatalkan.")
	default:
		return nil, apperr.StateConflict("Slip gaji yang sudah disetujui tidak dapat diubah. Batalkan lebih dulu.")
	}
	if pr.Version != in.Version {
		return nil, apperr.StaleVersion()
	}
	var v apperr.Validation
	amounts := []struct {
		field, kind string
		val         *int64
		cur         *int64
	}{
		{"base_salary_amount", "base_salary", in.Base, &pr.Base},
		{"incentive_amount", "incentive", in.Incentive, &pr.Incentive},
		{"overtime_amount", "overtime", in.Overtime, &pr.Overtime},
		{"performance_bonus_amount", "performance_bonus", in.Bonus, &pr.Bonus},
		{"deduction_amount", "deduction", in.Deduction, &pr.Deduction},
	}
	changed := []string{}
	for _, a := range amounts {
		if a.val == nil {
			continue
		}
		switch {
		case *a.val < 0:
			v.Add(a.field, apperr.FieldTooSmall, "Nominal tidak boleh negatif.")
		case *a.val > MaxSalaryAmount:
			v.Add(a.field, apperr.FieldTooLarge, "Nominal terlalu besar.")
		default:
			*a.cur = *a.val
			changed = append(changed, a.field)
		}
	}
	note := ""
	if in.Note.Set {
		note = trimmed(in.Note.Value)
		if runeLen(note) > maxPayrollNote {
			v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
		}
		changed = append(changed, "note")
	}
	if len(changed) == 0 && !v.Failed() {
		return nil, apperr.BadRequest("Tidak ada isian yang diubah.")
	}
	if !v.Failed() && pr.Total() < 0 {
		v.Add("deduction_amount", apperr.FieldOutOfRange, "Total gaji tidak boleh negatif.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	for _, a := range amounts {
		if a.val == nil {
			continue
		}
		if _, err := q.Exec(ctx, `INSERT INTO payroll_lines (payroll_id, kind, amount) VALUES ($1, $2, $3)
			ON CONFLICT (payroll_id, kind) DO UPDATE SET amount = EXCLUDED.amount`, pr.ID, a.kind, *a.val); err != nil {
			return nil, internal(err)
		}
	}
	if in.Note.Set {
		if _, err := q.Exec(ctx, `UPDATE payrolls SET note = $2 WHERE id = $1`, pr.ID, nz(note)); err != nil {
			return nil, internal(err)
		}
	}
	if _, err := q.Exec(ctx, `UPDATE payrolls SET version = version + 1, updated_at = $2 WHERE id = $1`, pr.ID, s.now()); err != nil {
		return nil, internal(err)
	}
	// Audit: hanya nama field (tanpa nominal).
	if err := audit.Write(ctx, q, audit.Entry{Action: "payroll.update", EntityType: "payroll", EntityID: pr.ID,
		Changes: map[string]any{"fields": changed}}); err != nil {
		return nil, internal(err)
	}
	return s.payrollResult(ctx, p, pr.ID)
}

// CancelPayroll — payroll.Cancel (§6.17.3; pola §5.1). Slip paid: biaya sistem payroll-{id} di-void; periode
// tanggal bayar tertutup → period_closed.
func (s *Service) CancelPayroll(ctx context.Context, p *auth.Principal, payrollID string, version int, reason string) (*PayrollFull, error) {
	pr, err := s.getPayroll(ctx, p.FarmID, payrollID, true)
	if err != nil {
		return nil, internal(err)
	}
	if pr == nil {
		return nil, apperr.NotFound()
	}
	if pr.Status == PayrollCancelled {
		return nil, apperr.StateConflict("Slip gaji sudah dibatalkan.")
	}
	if pr.Version != version {
		return nil, apperr.StaleVersion()
	}
	reason = trimmed(reason)
	var v apperr.Validation
	switch n := runeLen(reason); {
	case n == 0:
		v.Add("reason", apperr.FieldRequired, "Alasan wajib diisi (minimal 5 karakter).")
	case n < 5:
		v.Add("reason", apperr.FieldTooSmall, "Alasan wajib diisi (minimal 5 karakter).")
	case n > maxReason:
		v.Add("reason", apperr.FieldTooLong, "Alasan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	if pr.Status == PayrollPaid {
		paid, err := httpx.ParseDate(pr.PaidDate)
		if err != nil {
			return nil, internal(fmt.Errorf("payroll: paid_date tidak terbaca: %w", err))
		}
		closed, err := period.IsClosed(ctx, q, p.FarmID, paid)
		if err != nil {
			return nil, internal(err)
		}
		if closed {
			msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", monthNames[paid.Month()-1], paid.Year())
			return nil, apperr.Unprocessable(apperr.CodePeriodClosed, msg,
				apperr.Field{Field: "paid_date", Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
		}
		if err := expense.VoidSystem(ctx, q, p.FarmID, payrollSrcPrefx+pr.ID, "Slip gaji dibatalkan"); err != nil {
			return nil, internal(err)
		}
	}
	now := s.now()
	if _, err := q.Exec(ctx, `UPDATE payrolls SET status = 'cancelled', has_slip = false, cancelled_at = $2, cancelled_by = $3, cancelled_by_name = $4,
			cancel_reason = $5, version = version + 1, updated_at = $2 WHERE id = $1`, pr.ID, now, p.UserID, p.Name, reason); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "payroll.cancel", EntityType: "payroll", EntityID: pr.ID,
		Changes: map[string]any{"reason": reason, "from_status": pr.Status}}); err != nil {
		return nil, internal(err)
	}
	return s.payrollResult(ctx, p, pr.ID)
}

// SalaryInput adalah isian Atur Gaji Pokok; nil = tidak dikirim.
type SalaryInput struct {
	Version                    *int
	Base, Incentive, Deduction *int64
}

// UpdateSalary — employee.UpdateSalary (§6.17.4). Hanya memengaruhi slip yang dibuat sesudahnya.
func (s *Service) UpdateSalary(ctx context.Context, p *auth.Principal, empID string, in SalaryInput) (*EmployeeDetail, error) {
	e, err := s.getEmployee(ctx, p.FarmID, empID, true)
	if err != nil {
		return nil, internal(err)
	}
	if e == nil {
		return nil, apperr.NotFound()
	}
	var v apperr.Validation
	if in.Version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	} else if e.Version != *in.Version {
		return nil, apperr.StaleVersion()
	}
	check := func(field string, val *int64, required bool, msgReq string) int64 {
		if val == nil {
			if required {
				v.Add(field, apperr.FieldRequired, msgReq)
			}
			return 0
		}
		switch {
		case *val < 0:
			v.Add(field, apperr.FieldTooSmall, "Nominal tidak boleh negatif.")
		case *val > MaxSalaryAmount:
			v.Add(field, apperr.FieldTooLarge, "Nominal terlalu besar.")
		}
		return *val
	}
	base := check("base_salary_amount", in.Base, true, "Gaji pokok wajib diisi.")
	inc := check("incentive_amount", in.Incentive, false, "")
	ded := check("deduction_amount", in.Deduction, false, "")
	if err := v.Err(); err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	tag, err := q.Exec(ctx, `UPDATE employees SET base_salary_amount = $4, incentive_amount = $5, deduction_amount = $6,
			version = version + 1, updated_at = $7 WHERE id = $1 AND farm_id = $2 AND version = $3`,
		e.ID, p.FarmID, *in.Version, base, inc, ded, s.now())
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	// Audit: nama field saja — nilai uang tidak ditulis (§5.6).
	if err := audit.Write(ctx, q, audit.Entry{Action: "employee.update", EntityType: "employee", EntityID: e.ID,
		Changes: map[string]any{"fields": []string{"base_salary_amount", "incentive_amount", "deduction_amount"}}}); err != nil {
		return nil, internal(err)
	}
	cur, err := s.getEmployee(ctx, p.FarmID, e.ID, false)
	if err != nil || cur == nil {
		return nil, internal(fmt.Errorf("employee: baca ulang gagal: %v", err))
	}
	d, err := s.employeeDetail(ctx, p, cur)
	if err != nil {
		return nil, err
	}
	d.ShowSalary = true // pemegang payroll.manage (izin rute) berhak melihat hasil perubahannya
	return d, nil
}

// EmployeeSalaryActions = allowed_actions tambahan Data ABK (kontrak 07 §7): edit_salary bagi payroll.manage.
func EmployeeSalaryActions(p *auth.Principal) []string {
	if p.Can(PermPayrollManage) {
		return []string{"edit_salary"}
	}
	return nil
}
