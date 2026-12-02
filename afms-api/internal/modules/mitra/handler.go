package mitra

import (
	"net/http"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service. Rute didaftarkan di internal/app/wire_mitra.go; metadata (izin, 🔁) dari indeks desain.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func stamp(t time.Time) string  { return httpx.FormatDate(t) }
func tstamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }
func tstampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := tstamp(*t)
	return &s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type personDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func person(id, name string) *personDTO {
	if id == "" {
		return nil
	}
	return &personDTO{ID: id, Name: name}
}

type docRefDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

func docRef(id, number string) *docRefDTO {
	if id == "" {
		return nil
	}
	return &docRefDTO{ID: id, Number: number}
}

func page(total int, hasMore bool, next func() string) httpx.Page {
	pg := httpx.Page{Total: total, HasMore: hasMore}
	if hasMore {
		n := next()
		pg.NextCursor = &n
	}
	return pg
}

// ---- Mitra ----------------------------------------------------------------------------------------------

type positionDTO struct {
	InStockCount    int    `json:"in_stock_count"`
	DeadCount       int    `json:"dead_count"`
	TotalWeightG    int64  `json:"total_weight_g"`
	LiabilityAmount *int64 `json:"liability_amount,omitempty"` // 💰 finance.view
}

type partnerDTO struct {
	ID                   string       `json:"id"`
	Code                 string       `json:"code"`
	Name                 string       `json:"name"`
	Status               string       `json:"status"`
	Scheme               string       `json:"scheme"`
	PicName              *string      `json:"pic_name"`
	Phone                *string      `json:"phone"`
	Email                *string      `json:"email"`
	Address              *string      `json:"address"`
	Notes                *string      `json:"notes"`
	BankAccount          *BankAccount `json:"bank_account,omitempty"` // hanya partner.manage
	ActiveLivestockCount int          `json:"active_livestock_count"`
	PenNames             []string     `json:"pen_names"`
	LiabilityAmount      *int64       `json:"liability_amount,omitempty"` // 💰 finance.view
	Position             positionDTO  `json:"position"`
	AllowedActions       []string     `json:"allowed_actions"`
	Version              int          `json:"version"`
}

func toPartnerDTO(p *auth.Principal, v *PartnerView) partnerDTO {
	pt, x := v.Partner, v.Extra
	d := partnerDTO{ID: pt.ID, Code: x.Code, Name: pt.Name, Status: pt.Status, Scheme: pt.Scheme, PicName: strPtr(pt.PicName),
		Phone: strPtr(x.Phone), Email: strPtr(x.Email), Address: strPtr(x.Address), Notes: strPtr(x.Notes),
		ActiveLivestockCount: pt.ActiveLivestockCount, PenNames: pt.PenNames, Version: x.Version, AllowedActions: []string{},
		Position: positionDTO{InStockCount: pt.Position.InStockCount, DeadCount: pt.Position.DeadCount, TotalWeightG: pt.Position.TotalWeightG}}
	if d.PenNames == nil {
		d.PenNames = []string{}
	}
	if p.Can(PermPartnerManage) {
		d.BankAccount = x.Bank
	}
	if p.CanSeeMoney() {
		l := pt.LiabilityAmount
		d.LiabilityAmount = &l
		pl := pt.LiabilityAmount
		d.Position.LiabilityAmount = &pl
		d.AllowedActions = append(d.AllowedActions, "view_ledger")
	}
	return d
}

// CreatePartner — POST /v1/partners.
func (h *Handler) CreatePartner(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b PartnerBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	v, err := h.svc.CreatePartner(r.Context(), p, b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toPartnerDTO(p, v))
}

// UpdatePartner — PATCH /v1/partners/{id}.
func (h *Handler) UpdatePartner(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b PartnerBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	v, err := h.svc.UpdatePartner(r.Context(), p, r.PathValue("id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPartnerDTO(p, v))
}

// ---- Kontrak ------------------------------------------------------------------------------------------

type shareRatioDTO struct {
	First  int `json:"first"`
	Second int `json:"second"`
}

type contractDTO struct {
	ID                   string         `json:"id"`
	Number               string         `json:"number"`
	Status               string         `json:"status"`
	Scheme               string         `json:"scheme"`
	ShareRatio           *shareRatioDTO `json:"share_ratio"`
	StartDate            string         `json:"start_date"`
	EndDate              string         `json:"end_date"`
	LivestockCount       int            `json:"livestock_count"`
	ActiveLivestockCount int            `json:"active_livestock_count"`
	PenNames             []string       `json:"pen_names"`
	Note                 *string        `json:"note"`
	Version              int            `json:"version"`
}

func toContractDTO(c *ContractView) contractDTO {
	d := contractDTO{ID: c.ID, Number: c.Number, Status: c.Status, Scheme: c.Scheme, StartDate: stamp(c.StartDate), EndDate: stamp(c.EndDate),
		LivestockCount: c.LivestockCount, ActiveLivestockCount: c.ActiveLivestockCount, PenNames: c.PenNames, Note: strPtr(c.Note), Version: c.Version}
	if d.PenNames == nil {
		d.PenNames = []string{}
	}
	if c.ShareFirst != nil && c.ShareSecond != nil {
		d.ShareRatio = &shareRatioDTO{First: *c.ShareFirst, Second: *c.ShareSecond}
	}
	return d
}

// CreateContract — POST /v1/partners/{id}/contracts.
func (h *Handler) CreateContract(w http.ResponseWriter, r *http.Request) error {
	var b ContractBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.CreateContract(r.Context(), auth.From(r.Context()), r.PathValue("id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toContractDTO(c))
}

// UpdateContract — PATCH /v1/partners/{id}/contracts/{contract_id}.
func (h *Handler) UpdateContract(w http.ResponseWriter, r *http.Request) error {
	var b ContractPatch
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.UpdateContract(r.Context(), auth.From(r.Context()), r.PathValue("id"), r.PathValue("contract_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toContractDTO(c))
}

// CompleteContract — POST /v1/partners/{id}/contracts/{contract_id}/complete.
func (h *Handler) CompleteContract(w http.ResponseWriter, r *http.Request) error {
	var b CompleteBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.CompleteContract(r.Context(), auth.From(r.Context()), r.PathValue("id"), r.PathValue("contract_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toContractDTO(c))
}

// ---- Klaim --------------------------------------------------------------------------------------------

type claimDTO struct {
	ID          string `json:"id"`
	Number      string `json:"number"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Direction   string `json:"direction"`
	Amount      *int64 `json:"amount,omitempty"` // 💰 finance.view
	Date        string `json:"date"`
	Description string `json:"description"`
	Livestock   *struct {
		ID     string `json:"id"`
		Eartag string `json:"eartag"`
	} `json:"livestock"`
	Contract       *docRefDTO `json:"contract"`
	DecidedBy      *personDTO `json:"decided_by"`
	DecidedAt      *string    `json:"decided_at"`
	DecisionNote   *string    `json:"decision_note"`
	Version        int        `json:"version"`
	AllowedActions []string   `json:"allowed_actions"`
}

type claimSummaryDTO struct {
	OpenCount  int    `json:"open_count"`
	OpenAmount *int64 `json:"open_amount,omitempty"` // 💰 finance.view
}

func toClaimDTO(p *auth.Principal, c *ClaimView) claimDTO {
	d := claimDTO{ID: c.ID, Number: c.Number, Kind: c.Kind, Status: c.Status, Direction: c.Direction, Date: stamp(c.Date), Description: c.Description,
		Contract: docRef(c.ContractID, c.ContractNumber), DecidedBy: person(c.DecidedByID, c.DecidedByName), DecidedAt: tstampPtr(c.DecidedAt),
		DecisionNote: strPtr(c.DecisionNote), Version: c.Version, AllowedActions: []string{}}
	if p.CanSeeMoney() {
		a := c.Amount
		d.Amount = &a
	}
	if c.LivestockID != "" {
		d.Livestock = &struct {
			ID     string `json:"id"`
			Eartag string `json:"eartag"`
		}{ID: c.LivestockID, Eartag: c.Eartag}
	}
	if c.Status == ClaimOpen {
		if p.Can(PermPartnerManage) {
			d.AllowedActions = append(d.AllowedActions, "edit")
		}
		if p.Can(PermSettlementManage) && p.CanSeeMoney() {
			d.AllowedActions = append(d.AllowedActions, "resolve")
		}
	}
	return d
}

// ListClaims — GET /v1/partners/{id}/claims.
func (h *Handler) ListClaims(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur ClaimCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := ClaimFilter{Kind: r.URL.Query().Get("kind"), Limit: lq.Limit + 1, After: cur}
	if len(lq.Status) > 0 {
		f.Status = lq.Status[0]
	}
	items, total, sum, err := h.svc.ListClaims(r.Context(), p, r.PathValue("id"), f)
	if err != nil {
		return err
	}
	more := len(items) > lq.Limit
	if more {
		items = items[:lq.Limit]
	}
	out := make([]claimDTO, 0, len(items))
	for i := range items {
		out = append(out, toClaimDTO(p, &items[i]))
	}
	pg := page(total, more, func() string {
		last := items[len(items)-1]
		return httpx.EncodeCursor(ClaimCursor{Date: stamp(last.Date), ID: last.ID})
	})
	s := claimSummaryDTO{OpenCount: sum.OpenCount}
	if p.CanSeeMoney() {
		a := sum.OpenAmount
		s.OpenAmount = &a
	}
	return httpx.List(w, out, pg, s)
}

// CreateClaim — POST /v1/partners/{id}/claims.
func (h *Handler) CreateClaim(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b ClaimBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.CreateClaim(r.Context(), p, r.PathValue("id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toClaimDTO(p, c))
}

// UpdateClaim — PATCH /v1/partners/{id}/claims/{claim_id}.
func (h *Handler) UpdateClaim(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b ClaimBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.UpdateClaim(r.Context(), p, r.PathValue("id"), r.PathValue("claim_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toClaimDTO(p, c))
}

// ResolveClaim — POST /v1/partners/{id}/claims/{claim_id}/resolve.
func (h *Handler) ResolveClaim(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b ResolveBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	c, err := h.svc.ResolveClaim(r.Context(), p, r.PathValue("id"), r.PathValue("claim_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toClaimDTO(p, c))
}

// ---- Settlement ---------------------------------------------------------------------------------------

type lineDTO struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}

type paymentDTO struct {
	ID              string     `json:"id"`
	Date            string     `json:"date"`
	Amount          int64      `json:"amount"`
	Method          string     `json:"method"`
	ReferenceNumber *string    `json:"reference_number"`
	Note            *string    `json:"note"`
	PaidBy          *personDTO `json:"paid_by"`
}

type cancellationDTO struct {
	By     *personDTO `json:"by"`
	At     string     `json:"at"`
	Reason string     `json:"reason"`
}

type settlementDTO struct {
	ID                string           `json:"id"`
	Number            string           `json:"number"`
	Status            string           `json:"status"`
	Contract          *docRefDTO       `json:"contract"`
	PeriodFrom        string           `json:"period_from"`
	PeriodTo          string           `json:"period_to"`
	Lines             []lineDTO        `json:"lines"`
	NetAmount         int64            `json:"net_amount"`
	PaidAmount        int64            `json:"paid_amount"`
	OutstandingAmount int64            `json:"outstanding_amount"`
	Note              *string          `json:"note"`
	Payments          []paymentDTO     `json:"payments"`
	ApprovedAt        *string          `json:"approved_at"`
	ApprovedBy        *personDTO       `json:"approved_by"`
	Cancellation      *cancellationDTO `json:"cancellation"`
	CreatedBy         *personDTO       `json:"created_by"`
	CreatedAt         string           `json:"created_at"`
	Version           int              `json:"version"`
	AllowedActions    []string         `json:"allowed_actions"`
}

// toSettlementDTO: seluruh endpoint settlement menuntut finance.view (diperiksa service), jadi uang selalu dikirim.
func toSettlementDTO(p *auth.Principal, x *SettlementView) settlementDTO {
	d := settlementDTO{ID: x.ID, Number: x.Number, Status: x.Status, Contract: docRef(x.ContractID, x.ContractNumber),
		PeriodFrom: stamp(x.PeriodFrom), PeriodTo: stamp(x.PeriodTo), NetAmount: x.Net, PaidAmount: x.Paid, OutstandingAmount: x.Outstanding(),
		Note: strPtr(x.Note), ApprovedAt: tstampPtr(x.ApprovedAt), ApprovedBy: person(x.ApprovedByID, x.ApprovedByName),
		CreatedBy: person(x.CreatedByID, x.CreatedByName), CreatedAt: tstamp(x.CreatedAt), Version: x.Version,
		Lines: make([]lineDTO, 0, len(x.Lines)), Payments: make([]paymentDTO, 0, len(x.Payments)), AllowedActions: []string{}}
	for _, l := range x.Lines {
		d.Lines = append(d.Lines, lineDTO{Kind: l.Kind, Description: l.Description, Amount: l.Amount})
	}
	for _, pm := range x.Payments {
		d.Payments = append(d.Payments, paymentDTO{ID: pm.ID, Date: stamp(pm.Date), Amount: pm.Amount, Method: pm.Method,
			ReferenceNumber: strPtr(pm.ReferenceNumber), Note: strPtr(pm.Note), PaidBy: person(pm.PaidByID, pm.PaidByName)})
	}
	if x.CancelledAt != nil {
		d.Cancellation = &cancellationDTO{By: person(x.CancelledByID, x.CancelledByName), At: tstamp(*x.CancelledAt), Reason: x.CancelReason}
	}
	if p.Can(PermSettlementManage) {
		switch x.Status {
		case SettlementDraft:
			d.AllowedActions = append(d.AllowedActions, "approve", "cancel")
		case SettlementApproved:
			if x.Outstanding() > 0 {
				d.AllowedActions = append(d.AllowedActions, "pay")
			}
			if x.Paid == 0 {
				d.AllowedActions = append(d.AllowedActions, "cancel")
			}
		}
	}
	return d
}

type settlementSummaryDTO struct {
	OutstandingAmount int64 `json:"outstanding_amount"`
}

// ListSettlements — GET /v1/partners/{id}/settlements.
func (h *Handler) ListSettlements(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur SettlementCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := SettlementFilter{ContractID: r.URL.Query().Get("contract_id"), Limit: lq.Limit + 1, After: cur}
	if len(lq.Status) > 0 {
		f.Status = lq.Status[0]
	}
	items, total, outstanding, err := h.svc.ListSettlements(r.Context(), p, r.PathValue("id"), f)
	if err != nil {
		return err
	}
	more := len(items) > lq.Limit
	if more {
		items = items[:lq.Limit]
	}
	out := make([]settlementDTO, 0, len(items))
	for i := range items {
		out = append(out, toSettlementDTO(p, &items[i]))
	}
	pg := page(total, more, func() string {
		last := items[len(items)-1]
		return httpx.EncodeCursor(SettlementCursor{At: last.CreatedAt.UTC().Format(time.RFC3339Nano), ID: last.ID})
	})
	return httpx.List(w, out, pg, settlementSummaryDTO{OutstandingAmount: outstanding})
}

type previewDTO struct {
	Lines     []lineDTO       `json:"lines"`
	NetAmount int64           `json:"net_amount"`
	Warnings  []httpx.Warning `json:"warnings"`
}

// PreviewSettlement — POST /v1/partners/{id}/settlements/preview.
func (h *Handler) PreviewSettlement(w http.ResponseWriter, r *http.Request) error {
	var b SettlementBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	pv, err := h.svc.PreviewSettlement(r.Context(), auth.From(r.Context()), r.PathValue("id"), b)
	if err != nil {
		return err
	}
	d := previewDTO{Lines: make([]lineDTO, 0, len(pv.Lines)), NetAmount: pv.Net, Warnings: make([]httpx.Warning, 0, len(pv.Warnings))}
	for _, l := range pv.Lines {
		d.Lines = append(d.Lines, lineDTO{Kind: l.Kind, Description: l.Description, Amount: l.Amount})
	}
	for _, wn := range pv.Warnings {
		d.Warnings = append(d.Warnings, httpx.Warning{Code: wn.Code, Message: wn.Message})
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// CreateSettlement — POST /v1/partners/{id}/settlements.
func (h *Handler) CreateSettlement(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b SettlementBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	x, err := h.svc.CreateSettlement(r.Context(), p, r.PathValue("id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toSettlementDTO(p, x))
}

// ApproveSettlement — POST …/{settlement_id}/approve.
func (h *Handler) ApproveSettlement(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b ActionBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	x, err := h.svc.ApproveSettlement(r.Context(), p, r.PathValue("id"), r.PathValue("settlement_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSettlementDTO(p, x))
}

// PaySettlement — POST …/{settlement_id}/pay.
func (h *Handler) PaySettlement(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b PayBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	x, err := h.svc.PaySettlement(r.Context(), p, r.PathValue("id"), r.PathValue("settlement_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSettlementDTO(p, x))
}

// CancelSettlement — POST …/{settlement_id}/cancel.
func (h *Handler) CancelSettlement(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var b CancelBody
	if err := httpx.Decode(r, &b); err != nil {
		return err
	}
	x, err := h.svc.CancelSettlement(r.Context(), p, r.PathValue("id"), r.PathValue("settlement_id"), b)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSettlementDTO(p, x))
}

var _ = apperr.NotFound
