package tim

// Handler HTTP gaji tulis (07-web-admin §6.17): payroll.Create/Update/Cancel dan employee.UpdateSalary.
// Dimiliki agen "gajimutasi"; didaftarkan lewat RegisterGaji (Register bawaan tidak berubah).

import (
	"net/http"

	"afms-api/internal/platform/httpx"
)

// RegisterGaji mendaftarkan endpoint gaji tulis. handle = wireDeps.Handle.
func (h *Handler) RegisterGaji(handle func(method, path string, h httpx.HandlerFunc)) {
	handle("POST", "/v1/payrolls", h.CreatePayrolls)
	handle("PATCH", "/v1/payrolls/{id}", h.UpdatePayroll)
	handle("POST", "/v1/payrolls/{id}/cancel", h.CancelPayroll)
	handle("PUT", "/v1/employees/{id}/salary", h.UpdateSalary)
}

// payrollFullDTO: nilai rupiah 💰 hanya dikirim ke pemegang payroll.view atau payroll.manage; selain itu dihilangkan.
type payrollFullDTO struct {
	ID               string   `json:"id"`
	Number           *string  `json:"number"`
	Employee         refDTO   `json:"employee"`
	Month            string   `json:"month"`
	PeriodFrom       *string  `json:"period_from"`
	PeriodTo         *string  `json:"period_to"`
	Status           string   `json:"status"`
	PerformanceScore *int     `json:"performance_score"`
	Note             *string  `json:"note"`
	HasSlip          bool     `json:"has_slip"`
	ApprovedAt       *string  `json:"approved_at"`
	PaidDate         *string  `json:"paid_date"`
	PaymentMethod    *string  `json:"payment_method"`
	CancelledAt      *string  `json:"cancelled_at"`
	CancelReason     *string  `json:"cancel_reason"`
	Version          int      `json:"version"`
	AllowedActions   []string `json:"allowed_actions"`

	TotalAmount            *int64  `json:"total_amount,omitempty"`
	BaseSalaryAmount       *int64  `json:"base_salary_amount,omitempty"`
	IncentiveAmount        *int64  `json:"incentive_amount,omitempty"`
	OvertimeAmount         *int64  `json:"overtime_amount,omitempty"`
	PerformanceBonusAmount *int64  `json:"performance_bonus_amount,omitempty"`
	DeductionAmount        *int64  `json:"deduction_amount,omitempty"`
	ApprovedByName         *string `json:"approved_by_name,omitempty"`
	PaidByName             *string `json:"paid_by_name,omitempty"`
}

func toPayrollFullDTO(r *http.Request, f *PayrollFull) payrollFullDTO {
	p := principal(r)
	d := payrollFullDTO{ID: f.ID, Number: strPtr(f.Number), Employee: refDTO{ID: f.Employee.ID, Name: f.Employee.Name}, Month: f.Month,
		PeriodFrom: strPtr(f.PeriodFrom), PeriodTo: strPtr(f.PeriodTo), Status: f.Status, PerformanceScore: f.Score, Note: strPtr(f.Note),
		HasSlip: f.HasSlip, ApprovedAt: stampPtr(f.ApprovedAt), PaidDate: strPtr(f.PaidDate), PaymentMethod: strPtr(f.Method),
		CancelledAt: stampPtr(f.CancelledAt), CancelReason: strPtr(f.CancelReason), Version: f.Version, AllowedActions: f.Actions}
	if d.AllowedActions == nil {
		d.AllowedActions = []string{}
	}
	if p.Can(PermPayrollView) || p.Can(PermPayrollManage) {
		t, b, i, o, bo, de := f.Total(), f.Base, f.Incentive, f.Overtime, f.Bonus, f.Deduction
		d.TotalAmount, d.BaseSalaryAmount, d.IncentiveAmount, d.OvertimeAmount, d.PerformanceBonusAmount, d.DeductionAmount = &t, &b, &i, &o, &bo, &de
		d.ApprovedByName, d.PaidByName = strPtr(f.ApprovedByName), strPtr(f.PaidByName)
	}
	return d
}

// CreatePayrolls — POST /v1/payrolls (🔁)
func (h *Handler) CreatePayrolls(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Mode       string  `json:"mode"`
		Month      string  `json:"month"`
		EmployeeID string  `json:"employee_id"`
		PeriodFrom string  `json:"period_from"`
		PeriodTo   string  `json:"period_to"`
		Note       *string `json:"note"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.CreatePayrolls(r.Context(), principal(r), PayrollCreateInput{Mode: req.Mode, Month: req.Month, EmployeeID: req.EmployeeID,
		PeriodFrom: req.PeriodFrom, PeriodTo: req.PeriodTo, Note: req.Note})
	if err != nil {
		return err
	}
	type skipDTO struct {
		Employee refDTO `json:"employee"`
		Reason   string `json:"reason"`
	}
	created := make([]payrollFullDTO, 0, len(res.Created))
	for i := range res.Created {
		created = append(created, toPayrollFullDTO(r, &res.Created[i]))
	}
	skipped := make([]skipDTO, 0, len(res.Skipped))
	for _, s := range res.Skipped {
		skipped = append(skipped, skipDTO{Employee: refDTO{ID: s.Employee.ID, Name: s.Employee.Name}, Reason: s.Reason})
	}
	status := http.StatusCreated
	if len(created) == 0 {
		status = http.StatusOK
	}
	return httpx.JSON(w, status, map[string]any{"created": created, "skipped": skipped})
}

// UpdatePayroll — PATCH /v1/payrolls/{id}
func (h *Handler) UpdatePayroll(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Version                *int        `json:"version"`
		BaseSalaryAmount       *int64      `json:"base_salary_amount"`
		IncentiveAmount        *int64      `json:"incentive_amount"`
		OvertimeAmount         *int64      `json:"overtime_amount"`
		PerformanceBonusAmount *int64      `json:"performance_bonus_amount"`
		DeductionAmount        *int64      `json:"deduction_amount"`
		Note                   opt[string] `json:"note"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	f, err := h.svc.UpdatePayroll(r.Context(), principal(r), r.PathValue("id"), PayrollUpdateInput{Version: version,
		Base: req.BaseSalaryAmount, Incentive: req.IncentiveAmount, Overtime: req.OvertimeAmount, Bonus: req.PerformanceBonusAmount,
		Deduction: req.DeductionAmount, Note: req.Note.Opt})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPayrollFullDTO(r, f))
}

// CancelPayroll — POST /v1/payrolls/{id}/cancel (🔁)
func (h *Handler) CancelPayroll(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Reason  string `json:"reason"`
		Version *int   `json:"version"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	f, err := h.svc.CancelPayroll(r.Context(), principal(r), r.PathValue("id"), version, req.Reason)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPayrollFullDTO(r, f))
}

// UpdateSalary — PUT /v1/employees/{id}/salary
func (h *Handler) UpdateSalary(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Version         *int   `json:"version"`
		BaseSalary      *int64 `json:"base_salary_amount"`
		IncentiveAmount *int64 `json:"incentive_amount"`
		DeductionAmount *int64 `json:"deduction_amount"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.UpdateSalary(r.Context(), principal(r), r.PathValue("id"), SalaryInput{Version: req.Version, Base: req.BaseSalary,
		Incentive: req.IncentiveAmount, Deduction: req.DeductionAmount})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toEmployeeDetailDTO(d))
}
