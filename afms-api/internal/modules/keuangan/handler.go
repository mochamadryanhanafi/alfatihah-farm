package keuangan

import (
	"net/http"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service. Rute didaftarkan di internal/app/wire_keuangan.go
// (baris-barisnya harus sama dengan "Indeks endpoint" di docs/endpoints/06-keuangan-tim-laporan.md).
type Handler struct {
	svc *Service
	now func() time.Time
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc, now: svc.Now} }

func stamp(t time.Time) string { return httpx.FormatDate(t) }

// trim memotong hasil yang diminta limit+1 menjadi limit dan melaporkan has_more.
func trim[T any](items []T, limit int) ([]T, bool) {
	if len(items) > limit {
		return items[:limit], true
	}
	return items, false
}

func (h *Handler) listQuery(r *http.Request, defaultPeriod string) (httpx.ListQuery, error) {
	if defaultPeriod != "" && r.URL.Query().Get("period") == "" {
		q := r.URL.Query()
		q.Set("period", defaultPeriod)
		r.URL.RawQuery = q.Encode()
	}
	return httpx.ParseList(r, h.now())
}

func page(total int, hasMore bool, next func() string) httpx.Page {
	pg := httpx.Page{Total: total, HasMore: hasMore}
	if hasMore {
		n := next()
		pg.NextCursor = &n
	}
	return pg
}

// ---- Pendapatan ----------------------------------------------------------------------------------------

type docRefDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

type revenueDTO struct {
	ID             string     `json:"id"`
	Number         string     `json:"number"`
	Date           string     `json:"date"`
	Status         string     `json:"status"`
	PartyName      string     `json:"party_name"`
	CategoryName   string     `json:"category_name"`
	Description    *string    `json:"description"`
	TotalAmount    int64      `json:"total_amount"`
	Source         string     `json:"source"`
	Invoice        *docRefDTO `json:"invoice"`
	VoidReason     *string    `json:"void_reason"`
	AllowedActions []string   `json:"allowed_actions"`
}

type revenueSummaryDTO struct {
	TotalAmount int64 `json:"total_amount"`
	PostedCount int   `json:"posted_count"`
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ListRevenues — GET /v1/revenues. Seluruh endpoint di balik finance.view (router), jadi nilai uang selalu dikirim.
func (h *Handler) ListRevenues(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "this_month")
	if err != nil {
		return err
	}
	var cur RevenueCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	f := RevenueFilter{From: lq.From, To: lq.To, Status: lq.Status, Q: lq.Q, Sort: lq.Sort, Limit: lq.Limit + 1, After: cur}
	items, total, sum, err := h.svc.ListRevenues(r.Context(), p, f)
	if err != nil {
		return err
	}
	items, more := trim(items, lq.Limit)
	out := make([]revenueDTO, 0, len(items))
	for _, it := range items {
		d := revenueDTO{ID: it.ID, Number: it.Number, Date: stamp(it.Date), Status: it.Status, PartyName: it.PartyName,
			CategoryName: it.CategoryName, Description: strPtr(it.Description), TotalAmount: it.TotalAmount, Source: it.Source,
			VoidReason: strPtr(it.VoidReason), AllowedActions: RevenueAllowedActions(p, &it)}
		if it.Source == SourceInvoice && it.InvoiceID != "" {
			d.Invoice = &docRefDTO{ID: it.InvoiceID, Number: it.InvoiceNumber}
		}
		out = append(out, d)
	}
	pg := page(total, more, func() string {
		last := items[len(items)-1]
		return httpx.EncodeCursor(RevenueCursor{Date: stamp(last.Date), Number: last.Number})
	})
	return httpx.List(w, out, pg, revenueSummaryDTO{TotalAmount: sum.TotalAmount, PostedCount: sum.PostedCount})
}

// ---- Profitabilitas -------------------------------------------------------------------------------------

type profitRowDTO struct {
	Name          string   `json:"name"`
	PenID         *string  `json:"pen_id"`
	ProductGroup  *string  `json:"product_group"`
	HeadCount     *int     `json:"head_count"`
	RevenueAmount int64    `json:"revenue_amount"`
	CostAmount    int64    `json:"cost_amount"`
	ProfitAmount  int64    `json:"profit_amount"`
	MarginPercent *float64 `json:"margin_percent"`
}

type profitSummaryDTO struct {
	RevenueAmount int64    `json:"revenue_amount"`
	CostAmount    int64    `json:"cost_amount"`
	ProfitAmount  int64    `json:"profit_amount"`
	MarginPercent *float64 `json:"margin_percent"`
}

// GetProfitability — GET /v1/profitability.
func (h *Handler) GetProfitability(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "this_month")
	if err != nil {
		return err
	}
	rows, sum, err := h.svc.Profitability(r.Context(), p, r.URL.Query().Get("view"), lq.From, lq.To)
	if err != nil {
		return err
	}
	out := make([]profitRowDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, profitRowDTO{Name: row.Name, PenID: strPtr(row.PenID), ProductGroup: strPtr(row.ProductGroup),
			HeadCount: row.HeadCount, RevenueAmount: row.RevenueAmount, CostAmount: row.CostAmount,
			ProfitAmount: row.ProfitAmount, MarginPercent: row.MarginPercent})
	}
	return httpx.List(w, out, httpx.Page{Total: len(out)},
		profitSummaryDTO{RevenueAmount: sum.RevenueAmount, CostAmount: sum.CostAmount, ProfitAmount: sum.ProfitAmount, MarginPercent: sum.MarginPercent})
}

// ---- Mitra -----------------------------------------------------------------------------------------------

type partnerDTO struct {
	ID                   string       `json:"id"`
	Name                 string       `json:"name"`
	Status               string       `json:"status"`
	Scheme               string       `json:"scheme"`
	PicName              *string      `json:"pic_name"`
	ActiveLivestockCount int          `json:"active_livestock_count"`
	PenNames             []string     `json:"pen_names"`
	LiabilityAmount      *int64       `json:"liability_amount,omitempty"` // 💰 finance.view
	Position             *positionDTO `json:"position,omitempty"`
	AllowedActions       *[]string    `json:"allowed_actions,omitempty"`
	// Hanya pada detail (07 §6.14.1): kolom yang dikirim juga oleh POST/PATCH, agar form Ubah Mitra bisa memuat nilai awal.
	Code        *string         `json:"code,omitempty"`
	Phone       *string         `json:"phone,omitempty"`
	Email       *string         `json:"email,omitempty"`
	Address     *string         `json:"address,omitempty"`
	Notes       *string         `json:"notes,omitempty"`
	BankAccount *bankAccountDTO `json:"bank_account,omitempty"` // hanya partner.manage
	Version     *int            `json:"version,omitempty"`
}

type bankAccountDTO struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

type positionDTO struct {
	InStockCount    int    `json:"in_stock_count"`
	DeadCount       int    `json:"dead_count"`
	TotalWeightG    int64  `json:"total_weight_g"`
	LiabilityAmount *int64 `json:"liability_amount,omitempty"` // 💰 finance.view
}

type partnerSummaryDTO struct {
	PartnerCount          int    `json:"partner_count"`
	LivestockInStockCount int    `json:"livestock_in_stock_count"`
	LiabilityAmount       *int64 `json:"liability_amount,omitempty"` // 💰 finance.view
}

func toPartnerDTO(p *auth.Principal, pt *Partner, detail bool) partnerDTO {
	d := partnerDTO{ID: pt.ID, Name: pt.Name, Status: pt.Status, Scheme: pt.Scheme, PicName: strPtr(pt.PicName),
		ActiveLivestockCount: pt.ActiveLivestockCount, PenNames: pt.PenNames}
	if d.PenNames == nil {
		d.PenNames = []string{}
	}
	money := p.CanSeeMoney()
	if money {
		v := pt.LiabilityAmount
		d.LiabilityAmount = &v
	}
	if detail {
		pos := &positionDTO{InStockCount: pt.Position.InStockCount, DeadCount: pt.Position.DeadCount, TotalWeightG: pt.Position.TotalWeightG}
		if money {
			v := pt.LiabilityAmount
			pos.LiabilityAmount = &v
		}
		d.Position = pos
		actions := []string{}
		if money {
			actions = append(actions, "view_ledger")
		}
		d.AllowedActions = &actions
		code, phone, email, address, notes := pt.Code, pt.Phone, pt.Email, pt.Address, pt.Notes
		d.Code, d.Phone, d.Email, d.Address, d.Notes = &code, strPtr(phone), strPtr(email), strPtr(address), strPtr(notes)
		if pt.Version > 0 {
			v := pt.Version
			d.Version = &v
		}
		if p.Can("partner.manage") && (pt.BankName != "" || pt.BankAccountNumber != "" || pt.BankAccountHolder != "") {
			d.BankAccount = &bankAccountDTO{BankName: pt.BankName, AccountNumber: pt.BankAccountNumber, AccountHolder: pt.BankAccountHolder}
		}
	}
	return d
}

// ListPartners — GET /v1/partners.
func (h *Handler) ListPartners(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	desc := false
	switch lq.Sort {
	case "", "name":
	case "-name":
		desc = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var cur PartnerCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	items, total, sum, err := h.svc.ListPartners(r.Context(), p, PartnerFilter{Q: lq.Q, Status: lq.Status, Desc: desc, Limit: lq.Limit + 1, After: cur})
	if err != nil {
		return err
	}
	items, more := trim(items, lq.Limit)
	out := make([]partnerDTO, 0, len(items))
	for i := range items {
		out = append(out, toPartnerDTO(p, &items[i], false))
	}
	pg := page(total, more, func() string {
		last := items[len(items)-1]
		return httpx.EncodeCursor(PartnerCursor{Name: last.NameKey, ID: last.ID})
	})
	s := partnerSummaryDTO{PartnerCount: sum.PartnerCount, LivestockInStockCount: sum.LivestockInStockCount}
	if p.CanSeeMoney() {
		v := sum.LiabilityAmount
		s.LiabilityAmount = &v
	}
	return httpx.List(w, out, pg, s)
}

// GetPartner — GET /v1/partners/{id}.
func (h *Handler) GetPartner(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	pt, err := h.svc.GetPartner(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPartnerDTO(p, pt, true))
}

type partnerLivestockDTO struct {
	LivestockID string  `json:"livestock_id"`
	Eartag      string  `json:"eartag"`
	PenName     *string `json:"pen_name"`
	EntryDate   string  `json:"entry_date"`
	LastWeightG *int64  `json:"last_weight_g"`
}

type eartagCursor struct {
	E string `json:"e"`
}

// ListPartnerLivestock — GET /v1/partners/{id}/livestock. Tanpa nilai rupiah.
func (h *Handler) ListPartnerLivestock(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	desc := false
	switch lq.Sort {
	case "", "eartag":
	case "-eartag":
		desc = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var cur eartagCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	items, total, err := h.svc.ListPartnerLivestock(r.Context(), p, r.PathValue("id"), LivestockQuery{Desc: desc, After: cur.E, Limit: lq.Limit + 1})
	if err != nil {
		return err
	}
	items, more := trim(items, lq.Limit)
	out := make([]partnerLivestockDTO, 0, len(items))
	for _, it := range items {
		out = append(out, partnerLivestockDTO{LivestockID: it.LivestockID, Eartag: it.Eartag, PenName: strPtr(it.PenName),
			EntryDate: stamp(it.EntryDate), LastWeightG: it.LastWeightG})
	}
	pg := page(total, more, func() string { return httpx.EncodeCursor(eartagCursor{E: items[len(items)-1].Eartag}) })
	return httpx.List(w, out, pg, nil)
}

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

// ListPartnerContracts — GET /v1/partners/{id}/contracts. Tanpa nilai rupiah.
func (h *Handler) ListPartnerContracts(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	var cur ContractCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	items, total, err := h.svc.ListContracts(r.Context(), p, r.PathValue("id"), cur, lq.Limit+1)
	if err != nil {
		return err
	}
	items, more := trim(items, lq.Limit)
	out := make([]contractDTO, 0, len(items))
	for _, c := range items {
		d := contractDTO{ID: c.ID, Number: c.Number, Status: c.Status, Scheme: c.Scheme, StartDate: stamp(c.StartDate), EndDate: stamp(c.EndDate), Note: strPtr(c.Note), Version: c.Version,
			LivestockCount: c.LivestockCount, ActiveLivestockCount: c.ActiveLivestockCount, PenNames: c.PenNames}
		if c.ShareFirst != nil && c.ShareSecond != nil {
			d.ShareRatio = &shareRatioDTO{First: *c.ShareFirst, Second: *c.ShareSecond}
		}
		out = append(out, d)
	}
	pg := page(total, more, func() string {
		last := items[len(items)-1]
		return httpx.EncodeCursor(ContractCursor{Date: stamp(last.StartDate), ID: last.ID})
	})
	return httpx.List(w, out, pg, nil)
}

type ledgerDTO struct {
	ID                 string `json:"id"`
	Date               string `json:"date"`
	Description        string `json:"description"`
	Direction          string `json:"direction"`
	Amount             int64  `json:"amount"`
	BalanceAfterAmount int64  `json:"balance_after_amount"`
}

type ledgerSummaryDTO struct {
	BalanceAmount int64 `json:"balance_amount"`
	EntryCount    int   `json:"entry_count"`
}

// ListPartnerLedger — GET /v1/partners/{id}/ledger. Butuh finance.view DAN partner.view.
func (h *Handler) ListPartnerLedger(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	var cur LedgerCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	items, seqs, total, balance, err := h.svc.ListLedger(r.Context(), p, r.PathValue("id"), cur, lq.Limit+1)
	if err != nil {
		return err
	}
	items, more := trim(items, lq.Limit)
	out := make([]ledgerDTO, 0, len(items))
	for _, e := range items {
		out = append(out, ledgerDTO{ID: e.ID, Date: stamp(e.Date), Description: e.Description, Direction: e.Direction,
			Amount: e.Amount, BalanceAfterAmount: e.BalanceAfterAmount})
	}
	pg := page(total, more, func() string {
		return httpx.EncodeCursor(LedgerCursor{Date: stamp(items[len(items)-1].Date), Seq: seqs[len(items)-1]})
	})
	return httpx.List(w, out, pg, ledgerSummaryDTO{BalanceAmount: balance, EntryCount: total})
}

// ---- Lookup ------------------------------------------------------------------------------------------------

type offsetCursor struct {
	O int `json:"o"`
}

func decodeOffset(lq httpx.ListQuery) (int, error) {
	var c offsetCursor
	if err := httpx.DecodeCursor(lq.Cursor, &c); err != nil {
		return 0, err
	}
	if c.O < 0 {
		return 0, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return c.O, nil
}

func lookupPage(w http.ResponseWriter, items []LookupItem, total, offset, limit int, extra string) error {
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		m := map[string]any{"id": it.ID, "label": it.Label, "sublabel": it.Sublabel, "disabled": false}
		if extra != "" {
			m[extra] = it.Extra
		}
		out = append(out, m)
	}
	more := offset+len(items) < total
	pg := page(total, more, func() string { return httpx.EncodeCursor(offsetCursor{O: offset + limit}) })
	return httpx.List(w, out, pg, nil)
}

// LookupExpenseCategories — GET /v1/lookups/expense-categories.
func (h *Handler) LookupExpenseCategories(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	off, err := decodeOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.LookupExpenseCategories(r.Context(), p, r.URL.Query().Get("group"), lq.Q, off, lq.Limit)
	if err != nil {
		return err
	}
	return lookupPage(w, items, total, off, lq.Limit, "group")
}

// LookupPartners — GET /v1/lookups/partners.
func (h *Handler) LookupPartners(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := h.listQuery(r, "")
	if err != nil {
		return err
	}
	off, err := decodeOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.LookupPartners(r.Context(), p, r.URL.Query().Get("status"), lq.Q, off, lq.Limit)
	if err != nil {
		return err
	}
	return lookupPage(w, items, total, off, lq.Limit, "scheme")
}
