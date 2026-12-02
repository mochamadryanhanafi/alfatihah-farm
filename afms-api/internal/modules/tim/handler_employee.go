package tim

import (
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
)

// --- Data ABK ------------------------------------------------------------------------------------

type placementDTO struct {
	Pen       refDTO `json:"pen"`
	Block     refDTO `json:"block"`
	Shift     string `json:"shift"`
	SinceDate string `json:"since_date"`
}

func placementOf(p *Place) *placementDTO {
	if p == nil {
		return nil
	}
	return &placementDTO{Pen: refDTO{ID: p.PenID, Name: p.PenName}, Block: refDTO{ID: p.BlockID, Name: p.BlockName}, Shift: p.Shift, SinceDate: p.Since}
}

type employeeListDTO struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	PhotoURL        *string       `json:"photo_url"`
	Status          string        `json:"status"`
	Position        *refDTO       `json:"position"`
	Placement       *placementDTO `json:"placement"`
	HasLoginAccount bool          `json:"has_login_account"`
}

func toEmployeeListDTO(e *Employee) employeeListDTO {
	return employeeListDTO{ID: e.ID, Name: e.Name, PhotoURL: strPtr(e.PhotoURL), Status: e.Status, Position: refPtr(e.Position),
		Placement: placementOf(e.Placement), HasLoginAccount: e.HasLogin}
}

// toEmployeeDetailDTO membangun objek detail; field yang tak boleh dilihat peminta TIDAK dikirim (bukan null).
func toEmployeeDetailDTO(d *EmployeeDetail) map[string]any {
	out := map[string]any{
		"id": d.ID, "name": d.Name, "photo_url": strPtr(d.PhotoURL), "status": d.Status, "position": refPtr(d.Position),
		"placement": placementOf(d.Placement), "has_login_account": d.HasLogin, "join_date": datePtr(d.JoinDate),
		"version": d.Version, "allowed_actions": d.Actions,
	}
	mp := map[string]any{"month": d.Month, "task_count": d.TaskCount, "completed_count": d.CompletedCnt, "on_time_count": d.OnTimeCount}
	if d.Score != nil {
		mp["performance_score"] = *d.Score
	}
	out["monthly_performance"] = mp
	if d.ShowPhone {
		out["phone"] = strPtr(d.Phone)
	}
	if d.ShowNotes {
		out["notes"] = strPtr(d.Notes)
	}
	if d.ShowSalary { // 💰 payroll.view
		out["salary"] = map[string]any{"base_salary_amount": d.Base, "incentive_amount": d.Incentive, "deduction_amount": d.Deduction}
	}
	return out
}

// ListEmployees — GET /v1/employees
func (h *Handler) ListEmployees(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur EmployeeCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := EmployeeFilter{Q: lq.Q, Status: r.URL.Query().Get("status"), Limit: lq.Limit}
	if sort := lq.Sort; sort != "" && sort != "name" {
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	if lq.Cursor != "" {
		f.After = &cur
	}
	items, total, sum, err := h.svc.ListEmployees(r.Context(), p, f)
	if err != nil {
		return err
	}
	items, pg := paginate(items, lq.Limit, total, func(e Employee) any {
		rank := 1
		if e.Status == EmployeeActive {
			rank = 0
		}
		return EmployeeCursor{R: rank, N: strings.ToLower(e.Name), ID: e.ID}
	})
	if err := h.svc.FillEmployeeList(r.Context(), p.FarmID, items); err != nil {
		return internal(err)
	}
	out := make([]employeeListDTO, 0, len(items))
	for i := range items {
		out = append(out, toEmployeeListDTO(&items[i]))
	}
	return httpx.List(w, out, pg, map[string]int{"active_count": sum.Active, "linked_account_count": sum.Linked, "inactive_count": sum.Inactive})
}

// GetEmployee — GET /v1/employees/{id}
func (h *Handler) GetEmployee(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetEmployee(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toEmployeeDetailDTO(d))
}

type placementReq struct {
	PenID   *string `json:"pen_id"`
	BlockID *string `json:"block_id"`
	Shift   *string `json:"shift"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type employeeCreateReq struct {
	Name          opt[string]   `json:"name"`
	Phone         opt[string]   `json:"phone"`
	PositionID    opt[string]   `json:"position_id"`
	JoinDate      opt[string]   `json:"join_date"`
	Status        opt[string]   `json:"status"`
	PhotoUploadID opt[string]   `json:"photo_upload_id"`
	Placement     *placementReq `json:"placement"`
	Notes         opt[string]   `json:"notes"`
}

// employeePatchReq sengaja tanpa placement/gaji: field itu → 400 (decoder ketat).
type employeePatchReq struct {
	Version       *int        `json:"version"`
	Name          opt[string] `json:"name"`
	Phone         opt[string] `json:"phone"`
	PositionID    opt[string] `json:"position_id"`
	JoinDate      opt[string] `json:"join_date"`
	Status        opt[string] `json:"status"`
	PhotoUploadID opt[string] `json:"photo_upload_id"`
	Notes         opt[string] `json:"notes"`
}

// CreateEmployee — POST /v1/employees (🔁)
func (h *Handler) CreateEmployee(w http.ResponseWriter, r *http.Request) error {
	var req employeeCreateReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := EmployeeInput{Name: req.Name.Opt, Phone: req.Phone.Opt, PositionID: req.PositionID.Opt, JoinDate: req.JoinDate.Opt,
		Status: req.Status.Opt, PhotoUploadID: req.PhotoUploadID.Opt, Notes: req.Notes.Opt}
	if req.Placement != nil {
		in.Placement = &PlacementInput{PenID: deref(req.Placement.PenID), BlockID: deref(req.Placement.BlockID), Shift: deref(req.Placement.Shift)}
	}
	d, err := h.svc.CreateEmployee(r.Context(), principal(r), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toEmployeeDetailDTO(d))
}

// UpdateEmployee — PATCH /v1/employees/{id}
func (h *Handler) UpdateEmployee(w http.ResponseWriter, r *http.Request) error {
	var req employeePatchReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	version, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	in := EmployeeInput{Name: req.Name.Opt, Phone: req.Phone.Opt, PositionID: req.PositionID.Opt, JoinDate: req.JoinDate.Opt,
		Status: req.Status.Opt, PhotoUploadID: req.PhotoUploadID.Opt, Notes: req.Notes.Opt}
	d, err := h.svc.UpdateEmployee(r.Context(), principal(r), r.PathValue("id"), version, in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toEmployeeDetailDTO(d))
}

// --- Perpindahan ABK ---------------------------------------------------------------------------

type transferPlaceDTO struct {
	Pen   refDTO `json:"pen"`
	Block refDTO `json:"block"`
	Shift string `json:"shift"`
}

func transferPlace(p *Place) *transferPlaceDTO {
	if p == nil {
		return nil
	}
	return &transferPlaceDTO{Pen: refDTO{ID: p.PenID, Name: p.PenName}, Block: refDTO{ID: p.BlockID, Name: p.BlockName}, Shift: p.Shift}
}

type transferDTO struct {
	ID            string            `json:"id"`
	Employee      refDTO            `json:"employee"`
	EffectiveDate string            `json:"effective_date"`
	Type          string            `json:"type"`
	From          *transferPlaceDTO `json:"from"`
	To            *transferPlaceDTO `json:"to"`
	Reason        string            `json:"reason"`
	CreatedBy     *refDTO           `json:"created_by"`
	CreatedAt     string            `json:"created_at"`
}

func toTransferDTO(t *Transfer) transferDTO {
	return transferDTO{ID: t.ID, Employee: refDTO{ID: t.Employee.ID, Name: t.Employee.Name}, EffectiveDate: t.EffectiveDate, Type: t.Type,
		From: transferPlace(t.From), To: transferPlace(&t.To), Reason: t.Reason, CreatedBy: refPtr(t.CreatedBy), CreatedAt: stamp(t.CreatedAt)}
}

// ListTransfers — GET /v1/employee-transfers
func (h *Handler) ListTransfers(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	if lq.Sort != "" && lq.Sort != "-effective_date" {
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var cur TransferCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := TransferFilter{Q: lq.Q, EmployeeID: r.URL.Query().Get("employee_id"), Limit: lq.Limit}
	if !lq.From.IsZero() {
		f.From, f.To = httpx.FormatDate(lq.From), httpx.FormatDate(lq.To)
	}
	if lq.Cursor != "" {
		f.After = &cur
	}
	items, total, sum, err := h.svc.ListTransfers(r.Context(), p, f)
	if err != nil {
		return err
	}
	items, pg := paginate(items, lq.Limit, total, func(t Transfer) any { return TransferCursor{D: t.EffectiveDate, ID: t.ID} })
	if err := h.svc.FillTransfers(r.Context(), p.FarmID, items); err != nil {
		return internal(err)
	}
	out := make([]transferDTO, 0, len(items))
	for i := range items {
		out = append(out, toTransferDTO(&items[i]))
	}
	return httpx.List(w, out, pg, map[string]int{"month_transfer_count": sum.MonthTransfers, "month_employee_count": sum.MonthEmployees})
}

type transferReq struct {
	EmployeeID    string `json:"employee_id"`
	PenID         string `json:"pen_id"`
	BlockID       string `json:"block_id"`
	Shift         string `json:"shift"`
	EffectiveDate string `json:"effective_date"`
	Reason        string `json:"reason"`
}

// CreateTransfer — POST /v1/employee-transfers (🔁)
func (h *Handler) CreateTransfer(w http.ResponseWriter, r *http.Request) error {
	var req transferReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	t, err := h.svc.CreateTransfer(r.Context(), principal(r), TransferInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toTransferDTO(t))
}

// --- Lookup -------------------------------------------------------------------------------------------

type lookupDTO struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Sublabel *string `json:"sublabel"`
	Disabled bool    `json:"disabled"`
}

type lookupEmployeeDTO struct {
	lookupDTO
	Placement *placementDTO `json:"placement"`
}

type lookupTemplateDTO struct {
	lookupDTO
	Category *refDTO `json:"category"`
}

func lookupFilter(r *http.Request) (LookupFilter, httpx.ListQuery, error) {
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return LookupFilter{}, lq, err
	}
	var cur LookupCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return LookupFilter{}, lq, err
	}
	f := LookupFilter{Q: lq.Q, Limit: lq.Limit, CategoryID: r.URL.Query().Get("category_id")}
	if lq.Cursor != "" {
		f.After = &cur
	}
	return f, lq, nil
}

func lookupDTOs(items []LookupItem, withCategory bool) []any {
	out := make([]any, 0, len(items))
	for _, it := range items {
		base := lookupDTO{ID: it.ID, Label: it.Label, Sublabel: strPtr(it.Sublabel)}
		if withCategory {
			out = append(out, lookupTemplateDTO{lookupDTO: base, Category: refPtr(it.Category)})
		} else {
			out = append(out, base)
		}
	}
	return out
}

func (h *Handler) lookupSimple(w http.ResponseWriter, r *http.Request, call func(f LookupFilter) ([]LookupItem, int, error), withCategory bool) error {
	f, lq, err := lookupFilter(r)
	if err != nil {
		return err
	}
	items, total, err := call(f)
	if err != nil {
		return err
	}
	items, pg := paginate(items, lq.Limit, total, func(i LookupItem) any { return i.Cursor() })
	return httpx.List(w, lookupDTOs(items, withCategory), pg, nil)
}

// LookupPositions — GET /v1/lookups/positions
func (h *Handler) LookupPositions(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple(w, r, func(f LookupFilter) ([]LookupItem, int, error) {
		return h.svc.LookupPositions(r.Context(), principal(r), f)
	}, false)
}

// LookupTaskCategories — GET /v1/lookups/task-categories
func (h *Handler) LookupTaskCategories(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple(w, r, func(f LookupFilter) ([]LookupItem, int, error) {
		return h.svc.LookupTaskCategories(r.Context(), principal(r), f)
	}, false)
}

// LookupTaskTemplates — GET /v1/lookups/task-templates
func (h *Handler) LookupTaskTemplates(w http.ResponseWriter, r *http.Request) error {
	return h.lookupSimple(w, r, func(f LookupFilter) ([]LookupItem, int, error) {
		return h.svc.LookupTaskTemplates(r.Context(), principal(r), f)
	}, true)
}

// LookupEmployees — GET /v1/lookups/employees
func (h *Handler) LookupEmployees(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur EmployeeCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	q := r.URL.Query()
	f := EmployeeFilter{Q: lq.Q, Limit: lq.Limit, OnlyActive: q.Get("include_inactive") != "true"}
	if x := q.Get("exclude_ids"); x != "" {
		for _, id := range strings.Split(x, ",") {
			id = strings.TrimSpace(id)
			if !IsUUID(id) {
				return apperr.BadRequest("Parameter exclude_ids harus berisi UUID dipisah koma.")
			}
			f.Exclude = append(f.Exclude, id)
		}
	}
	if lq.Cursor != "" {
		f.After = &cur
	}
	items, total, _, err := h.svc.ListEmployees(r.Context(), p, f)
	if err != nil {
		return err
	}
	items, pg := paginate(items, lq.Limit, total, func(e Employee) any {
		rank := 1
		if e.Status == EmployeeActive {
			rank = 0
		}
		return EmployeeCursor{R: rank, N: strings.ToLower(e.Name), ID: e.ID}
	})
	if err := h.svc.FillEmployeeList(r.Context(), p.FarmID, items); err != nil {
		return internal(err)
	}
	out := make([]lookupEmployeeDTO, 0, len(items))
	for i := range items {
		e := &items[i]
		out = append(out, lookupEmployeeDTO{
			lookupDTO: lookupDTO{ID: e.ID, Label: e.Name, Sublabel: strPtr(EmployeeSublabel(e)), Disabled: e.Status != EmployeeActive},
			Placement: placementOf(e.Placement),
		})
	}
	return httpx.List(w, out, pg, nil)
}
