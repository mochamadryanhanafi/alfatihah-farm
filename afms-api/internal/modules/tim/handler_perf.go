package tim

import (
	"net/http"
	"time"

	"afms-api/internal/platform/httpx"
)

type perfItemDTO struct {
	EmployeeID         string `json:"employee_id"`
	EmployeeName       string `json:"employee_name"`
	Month              string `json:"month"`
	Score              int    `json:"score"`
	ScoreTone          string `json:"score_tone"`
	TaskCompletedCount int    `json:"task_completed_count"`
	TaskTotalCount     int    `json:"task_total_count"`
	OnTimeCount        int    `json:"on_time_count"`
}

func toPerfItemDTO(i PerfItem) perfItemDTO {
	return perfItemDTO{EmployeeID: i.EmployeeID, EmployeeName: i.EmployeeName, Month: i.Month, Score: i.Score, ScoreTone: i.Tone,
		TaskCompletedCount: i.Completed, TaskTotalCount: i.Total, OnTimeCount: i.OnTime}
}

type perfSummaryDTO struct {
	Scope           string   `json:"scope"`
	Month           string   `json:"month"`
	AvailableMonths []string `json:"available_months"`
	// Agregat tim: tidak dikirim pada lingkup self (rata-rata skor orang lain bisa disimpulkan).
	TotalTaskCount    *int `json:"total_task_count,omitempty"`
	CompletionPercent *int `json:"completion_percent,omitempty"`
	OnTimePercent     *int `json:"on_time_percent,omitempty"`
	AverageScore      *int `json:"average_score,omitempty"`
}

// ListPerformance — GET /v1/performance
func (h *Handler) ListPerformance(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur PerfCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	var after *PerfCursor
	if lq.Cursor != "" {
		after = &cur
	}
	items, total, sum, err := h.svc.ListPerformance(r.Context(), p, r.URL.Query().Get("month"), lq.Q, lq.Sort, lq.Limit, after)
	if err != nil {
		return err
	}
	out := make([]perfItemDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toPerfItemDTO(it))
	}
	pg := httpx.Page{Total: total}
	if off := cur.Offset*boolInt(after != nil) + len(items); off < total && len(items) > 0 {
		next := httpx.EncodeCursor(PerfCursor{Offset: off})
		pg.NextCursor, pg.HasMore = &next, true
	}
	s := perfSummaryDTO{Scope: sum.Scope, Month: sum.Month, AvailableMonths: sum.AvailableMonths}
	if sum.Scope == ScopeTeam {
		s.TotalTaskCount, s.CompletionPercent, s.OnTimePercent, s.AverageScore = &sum.TotalTasks, &sum.CompletionPct, &sum.OnTimePct, &sum.AverageScore
	}
	return httpx.List(w, out, pg, s)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type kpiDTO struct {
	Key              string `json:"key"`
	Weight           int    `json:"weight"`
	Value            int    `json:"value"`
	Points           int    `json:"points"`
	BasisNumerator   int    `json:"basis_numerator"`
	BasisDenominator int    `json:"basis_denominator"`
}

type noteDTO struct {
	ID         string  `json:"id"`
	Note       *string `json:"note"`
	BonusScore *int    `json:"bonus_score"`
	AuthorName string  `json:"author_name"`
	CreatedAt  string  `json:"created_at"`
}

type perfDetailDTO struct {
	perfItemDTO
	AttendancePercent *float64   `json:"attendance_percent"`
	KPIs              []kpiDTO   `json:"kpis"`
	Notes             *[]noteDTO `json:"notes,omitempty"` // hanya performance.manage; tanpa izin field tidak ada
	AllowedActions    []string   `json:"allowed_actions"`
}

func toPerfDetailDTO(d *PerfDetail) perfDetailDTO {
	out := perfDetailDTO{perfItemDTO: toPerfItemDTO(d.PerfItem), AttendancePercent: d.AttendancePercent,
		KPIs: make([]kpiDTO, 0, len(d.KPIs)), AllowedActions: d.Actions}
	for _, k := range d.KPIs {
		out.KPIs = append(out.KPIs, kpiDTO{Key: k.Key, Weight: k.Weight, Value: k.Value, Points: k.Points, BasisNumerator: k.Numerator, BasisDenominator: k.Denominator})
	}
	if d.ShowNotes {
		notes := make([]noteDTO, 0, len(d.Notes))
		for _, n := range d.Notes {
			notes = append(notes, noteDTO{ID: n.ID, Note: strPtr(n.Note), BonusScore: n.BonusScore, AuthorName: n.AuthorName, CreatedAt: stamp(n.CreatedAt)})
		}
		out.Notes = &notes
	}
	return out
}

// GetPerformance — GET /v1/performance/{id}
func (h *Handler) GetPerformance(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetPerformance(r.Context(), principal(r), r.PathValue("id"), r.URL.Query().Get("month"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPerfDetailDTO(d))
}

// CreatePerformanceNote — POST /v1/performance/{id}/notes (🔁)
func (h *Handler) CreatePerformanceNote(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Month      string      `json:"month"`
		Note       opt[string] `json:"note"`
		BonusScore *int        `json:"bonus_score"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreatePerformanceNote(r.Context(), principal(r), r.PathValue("id"), NoteInput{Month: req.Month, Note: req.Note.Opt, BonusScore: req.BonusScore})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toPerfDetailDTO(d))
}

// --- Gaji --------------------------------------------------------------------------------------------

type payrollListDTO struct {
	ID               string   `json:"id"`
	Number           *string  `json:"number"`
	PeriodFrom       *string  `json:"period_from"`
	PeriodTo         *string  `json:"period_to"`
	Note             *string  `json:"note"`
	CancelledAt      *string  `json:"cancelled_at"`
	CancelReason     *string  `json:"cancel_reason"`
	Employee         refDTO   `json:"employee"`
	Month            string   `json:"month"`
	Status           string   `json:"status"`
	PerformanceScore *int     `json:"performance_score"`
	TotalAmount      int64    `json:"total_amount"`
	HasSlip          bool     `json:"has_slip"`
	ApprovedAt       *string  `json:"approved_at"`
	PaidDate         *string  `json:"paid_date"`
	PaymentMethod    *string  `json:"payment_method"`
	AllowedActions   []string `json:"allowed_actions"`
}

func toPayrollListDTO(p *Payroll) payrollListDTO {
	return payrollListDTO{ID: p.ID, Number: strPtr(p.Number), PeriodFrom: strPtr(p.PeriodFrom), PeriodTo: strPtr(p.PeriodTo), Note: strPtr(p.Note),
		CancelledAt: stampPtr(p.CancelledAt), CancelReason: strPtr(p.CancelReason), Employee: refDTO{ID: p.Employee.ID, Name: p.Employee.Name}, Month: p.Month, Status: p.Status,
		PerformanceScore: p.Score, TotalAmount: p.Total(), HasSlip: p.HasSlip, ApprovedAt: stampPtr(p.ApprovedAt),
		PaidDate: strPtr(p.PaidDate), PaymentMethod: strPtr(p.Method), AllowedActions: p.Actions}
}

type payrollDetailDTO struct {
	payrollListDTO
	BaseSalaryAmount       int64   `json:"base_salary_amount"`
	IncentiveAmount        int64   `json:"incentive_amount"`
	OvertimeAmount         int64   `json:"overtime_amount"`
	PerformanceBonusAmount int64   `json:"performance_bonus_amount"`
	DeductionAmount        int64   `json:"deduction_amount"`
	ApprovedByName         *string `json:"approved_by_name"`
	PaidByName             *string `json:"paid_by_name"`
	Version                int     `json:"version"`
}

func toPayrollDetailDTO(p *Payroll) payrollDetailDTO {
	return payrollDetailDTO{payrollListDTO: toPayrollListDTO(p), BaseSalaryAmount: p.Base, IncentiveAmount: p.Incentive, OvertimeAmount: p.Overtime,
		PerformanceBonusAmount: p.Bonus, DeductionAmount: p.Deduction, ApprovedByName: strPtr(p.ApprovedByName), PaidByName: strPtr(p.PaidByName), Version: p.Version}
}

type payrollSummaryDTO struct {
	Month           *string  `json:"month"`
	AvailableMonths []string `json:"available_months"`
	TotalAmount     int64    `json:"total_amount"`
	EmployeeCount   int      `json:"employee_count"`
	ApprovedCount   int      `json:"approved_count"`
	PaidCount       int      `json:"paid_count"`
}

// ListPayrolls — GET /v1/payrolls
func (h *Handler) ListPayrolls(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur PayrollCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	q := r.URL.Query()
	f := PayrollFilter{Month: q.Get("month"), Status: q.Get("status"), EmployeeID: q.Get("employee_id"), Sort: lq.Sort, Limit: lq.Limit}
	if lq.Cursor != "" {
		f.After = &cur
	}
	items, total, sum, err := h.svc.ListPayrolls(r.Context(), p, f)
	if err != nil {
		return err
	}
	byMonth := f.Sort == "month" || f.Sort == "-month" || (f.Sort == "" && f.EmployeeID != "")
	items, pg := paginate(items, lq.Limit, total, func(x Payroll) any {
		if byMonth {
			return PayrollCursor{K: x.Month, ID: x.ID}
		}
		return PayrollCursor{K: lower(x.Employee.Name), ID: x.ID}
	})
	out := make([]payrollListDTO, 0, len(items))
	for i := range items {
		out = append(out, toPayrollListDTO(&items[i]))
	}
	return httpx.List(w, out, pg, payrollSummaryDTO{Month: strPtr(sum.Month), AvailableMonths: sum.AvailableMonths, TotalAmount: sum.Total,
		EmployeeCount: sum.EmployeeCount, ApprovedCount: sum.ApprovedCount, PaidCount: sum.PaidCount})
}

// GetPayroll — GET /v1/payrolls/{id}
func (h *Handler) GetPayroll(w http.ResponseWriter, r *http.Request) error {
	pr, err := h.svc.GetPayroll(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPayrollDetailDTO(pr))
}

// ApprovePayroll — POST /v1/payrolls/{id}/approve (🔁)
func (h *Handler) ApprovePayroll(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Version *int `json:"version"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	pr, err := h.svc.ApprovePayroll(r.Context(), principal(r), r.PathValue("id"), version)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPayrollDetailDTO(pr))
}

// PayPayroll — POST /v1/payrolls/{id}/pay (🔁)
func (h *Handler) PayPayroll(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Version       *int   `json:"version"`
		PaymentMethod string `json:"payment_method"`
		PaidDate      string `json:"paid_date"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	pr, err := h.svc.PayPayroll(r.Context(), principal(r), r.PathValue("id"), PayInput{Version: version, PaymentMethod: req.PaymentMethod, PaidDate: req.PaidDate})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPayrollDetailDTO(pr))
}
