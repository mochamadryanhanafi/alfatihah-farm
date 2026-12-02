package expense

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register — baris-barisnya harus sama dengan "Indeks endpoint" di docs/endpoints/06-keuangan-tim-laporan.md.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle(httpx.Route{Method: "GET", Path: "/v1/expenses", Permission: PermView, Screen: "AFMS-601", Handler: "expense.List"}, h.List)
	r.Handle(httpx.Route{Method: "POST", Path: "/v1/expenses", Permission: PermManage, Screen: "AFMS-602", Handler: "expense.Create", Idempotent: true}, h.Create)
	r.Handle(httpx.Route{Method: "GET", Path: "/v1/expenses/{id}", Permission: PermView, Screen: "AFMS-601", Handler: "expense.Get"}, h.Get)
	r.Handle(httpx.Route{Method: "PATCH", Path: "/v1/expenses/{id}", Permission: PermManage, Screen: "AFMS-602", Handler: "expense.Update"}, h.Update)
}

// --- DTO respons ---------------------------------------------------------------
//
// Modul ini seluruhnya di balik finance.view, jadi field uang selalu dikirim.
// Pada modul yang juga dibuka peran tanpa finance.view, field uang bertipe pointer
// + omitempty dan hanya diisi bila principal.CanSeeMoney().

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type livestockDTO struct {
	ID     string `json:"id"`
	Eartag string `json:"eartag"`
}

type allocationDTO struct {
	Pen       *refDTO       `json:"pen"`
	Livestock *livestockDTO `json:"livestock"`
	Partner   *refDTO       `json:"partner"`
	Product   *refDTO       `json:"product"`
}

type dto struct {
	ID             string        `json:"id"`
	Number         string        `json:"number"`
	Date           string        `json:"date"`
	Status         string        `json:"status"`
	Source         string        `json:"source"`
	SourceRef      *string       `json:"source_ref"`
	Category       refDTO        `json:"category"`
	Group          string        `json:"group"`
	Amount         int64         `json:"amount"`
	Description    *string       `json:"description"`
	Supplier       *refDTO       `json:"supplier"`
	Allocation     allocationDTO `json:"allocation"`
	VoidReason     *string       `json:"void_reason"`
	VoidedAt       *string       `json:"voided_at"`
	CreatedBy      *refDTO       `json:"created_by"`
	CreatedAt      string        `json:"created_at"`
	UpdatedAt      string        `json:"updated_at"`
	Version        int           `json:"version"`
	AllowedActions []string      `json:"allowed_actions"`
}

func ref(r *Ref) *refDTO {
	if r == nil {
		return nil
	}
	return &refDTO{ID: r.ID, Name: r.Name}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func toDTO(p *auth.Principal, e *Expense) dto { return toDTOIn(p, e, false) }

// toDTOIn = toDTO dengan keadaan periode (periodClosed) untuk allowed_actions.
func toDTOIn(p *auth.Principal, e *Expense, periodClosed bool) dto {
	d := dto{
		ID: e.ID, Number: e.Number, Date: httpx.FormatDate(e.Date), Status: e.Status, Source: e.Source,
		SourceRef: strPtr(e.SourceRef), Category: refDTO{ID: e.Category.ID, Name: e.Category.Name}, Group: e.Category.Group,
		Amount: e.Amount, Description: strPtr(e.Description), Supplier: ref(e.Supplier),
		Allocation: allocationDTO{Pen: ref(e.Allocation.Pen), Partner: ref(e.Allocation.Partner), Product: ref(e.Allocation.Product)},
		VoidReason: strPtr(e.VoidReason), CreatedBy: ref(e.CreatedBy),
		CreatedAt: stamp(e.CreatedAt), UpdatedAt: stamp(e.UpdatedAt), Version: e.Version,
		AllowedActions: AllowedActionsIn(p, e, periodClosed),
	}
	if l := e.Allocation.Livestock; l != nil {
		d.Allocation.Livestock = &livestockDTO{ID: l.ID, Eartag: l.Eartag}
	}
	if e.VoidedAt != nil {
		s := stamp(*e.VoidedAt)
		d.VoidedAt = &s
	}
	return d
}

type groupDTO struct {
	Group        string  `json:"group"`
	TotalAmount  int64   `json:"total_amount"`
	Count        int     `json:"count"`
	SharePercent float64 `json:"share_percent"`
}

type summaryDTO struct {
	TotalAmount int64      `json:"total_amount"`
	RowCount    int        `json:"row_count"`
	PeriodFrom  *string    `json:"period_from"`
	PeriodTo    *string    `json:"period_to"`
	Groups      []groupDTO `json:"groups"`
}

type cursor struct {
	ID string `json:"id"`
}

// List — GET /v1/expenses
func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	q := r.URL.Query()
	if q.Get("period") == "" { // bawaan layar AFMS-601: chip "Bulan Ini"
		q.Set("period", "this_month")
		r.URL.RawQuery = q.Encode()
	}
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur cursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := Filter{
		From: lq.From, To: lq.To, Group: q.Get("group"), CategoryID: q.Get("category_id"),
		PenID: q.Get("pen_id"), SupplierID: q.Get("supplier_id"),
		Status: lq.Status, Q: lq.Q, Limit: lq.Limit, AfterID: cur.ID,
	}
	items, total, sum, err := h.svc.List(r.Context(), p, f)
	if err != nil {
		return err
	}
	out := make([]dto, 0, len(items))
	cache := map[string]bool{}
	for i := range items {
		closed, err := h.closedCached(r.Context(), p.FarmID, items[i].Date, cache)
		if err != nil {
			return err
		}
		out = append(out, toDTOIn(p, &items[i], closed))
	}
	page := httpx.Page{Total: total}
	if len(items) == lq.Limit && len(items) > 0 {
		next := httpx.EncodeCursor(cursor{ID: items[len(items)-1].ID})
		page.NextCursor, page.HasMore = &next, true
	}
	s := summaryDTO{TotalAmount: sum.TotalAmount, RowCount: sum.RowCount, Groups: make([]groupDTO, 0, len(sum.Groups))}
	if !lq.From.IsZero() {
		from, to := httpx.FormatDate(lq.From), httpx.FormatDate(lq.To)
		s.PeriodFrom, s.PeriodTo = &from, &to
	}
	for _, g := range sum.Groups {
		s.Groups = append(s.Groups, groupDTO(g))
	}
	return httpx.List(w, out, page, s)
}

// Get — GET /v1/expenses/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	e, err := h.svc.Get(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	closed, err := h.svc.PeriodClosed(r.Context(), p.FarmID, e.Date)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toDTOIn(p, e, closed))
}

// closedCached memoisasi status periode per bulan kalender (satu panggilan per bulan pada daftar).
func (h *Handler) closedCached(ctx context.Context, farmID string, date time.Time, cache map[string]bool) (bool, error) {
	key := date.Format("2006-01")
	if v, ok := cache[key]; ok {
		return v, nil
	}
	v, err := h.svc.PeriodClosed(ctx, farmID, date)
	if err != nil {
		return false, err
	}
	cache[key] = v
	return v, nil
}

// --- request -------------------------------------------------------------------

// opt menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type opt[T any] struct{ Opt[T] }

func (o *opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

type writeRequest struct {
	Version     *int        `json:"version"` // wajib pada PATCH; tidak dipakai POST
	Date        opt[string] `json:"date"`
	CategoryID  opt[string] `json:"category_id"`
	Amount      opt[int64]  `json:"amount"`
	SupplierID  opt[string] `json:"supplier_id"`
	Description opt[string] `json:"description"`
	PenID       opt[string] `json:"pen_id"`
	Eartag      opt[string] `json:"eartag"`
	PartnerID   opt[string] `json:"partner_id"`
	ProductID   opt[string] `json:"product_id"`
}

func (q writeRequest) input() Input {
	return Input{
		Date: q.Date.Opt, CategoryID: q.CategoryID.Opt, Amount: q.Amount.Opt, SupplierID: q.SupplierID.Opt,
		Description: q.Description.Opt, PenID: q.PenID.Opt, Eartag: q.Eartag.Opt,
		PartnerID: q.PartnerID.Opt, ProductID: q.ProductID.Opt,
	}
}

// Create — POST /v1/expenses (🔁)
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req writeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	e, err := h.svc.Create(r.Context(), p, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toDTO(p, e))
}

// Update — PATCH /v1/expenses/{id}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req writeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if req.Version == nil {
		return apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	e, err := h.svc.Update(r.Context(), p, r.PathValue("id"), *req.Version, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toDTO(p, e))
}
