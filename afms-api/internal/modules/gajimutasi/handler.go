package gajimutasi

import (
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service untuk transfer.Receive dan transfer.Complete.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan rute. handle = wireDeps.Handle.
func (h *Handler) Register(handle func(method, path string, h httpx.HandlerFunc)) {
	handle("POST", "/v1/transfers/{id}/receive", h.Receive)
	handle("POST", "/v1/transfers/{id}/complete", h.Complete)
}

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code,omitempty"`
}

type itemDTO struct {
	LivestockID  string  `json:"livestock_id"`
	Eartag       string  `json:"eartag"`
	CurrentBlock *refDTO `json:"current_block"`
	WeightG      *int64  `json:"weight_g"`
	HealthStatus string  `json:"health_status"`
	Result       string  `json:"result"`
}

type quarantineItemDTO struct {
	LivestockID    string `json:"livestock_id"`
	Eartag         string `json:"eartag"`
	QuarantineDays *int   `json:"quarantine_days,omitempty"`
}

type transferDTO struct {
	ID               string              `json:"id"`
	Number           string              `json:"number"`
	Type             string              `json:"type"`
	Status           string              `json:"status"`
	Date             string              `json:"date"`
	SourcePen        refDTO              `json:"source_pen"`
	SourceBlock      *refDTO             `json:"source_block"`
	DestPen          refDTO              `json:"dest_pen"`
	DestBlock        *refDTO             `json:"dest_block"`
	LivestockCount   int                 `json:"livestock_count"`
	Reason           string              `json:"reason"`
	QuarantineReason *string             `json:"quarantine_reason"`
	ReasonNote       *string             `json:"reason_note"`
	Notes            *string             `json:"notes"`
	PIC              refDTO              `json:"pic"`
	QuarantineEffect string              `json:"quarantine_effect"`
	QuarantineCount  int                 `json:"quarantine_count"`
	AllowedActions   []string            `json:"allowed_actions"`
	ReceivedCount    int                 `json:"received_count"`
	RemainingCount   int                 `json:"remaining_count"`
	ReceivedAt       *string             `json:"received_at"`
	QuarantineItems  []quarantineItemDTO `json:"quarantine_items"`
	Items            []itemDTO           `json:"items"`
	CreatedBy        refDTO              `json:"created_by"`
	CreatedAt        string              `json:"created_at"`
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func toDTO(p *auth.Principal, d *TransferDetail) transferDTO {
	v := d.View
	ref := func(id, name, code string) refDTO { return refDTO{ID: id, Name: name, Code: code} }
	out := transferDTO{ID: v.ID, Number: v.Number, Type: v.Type, Status: d.Status, Date: httpx.FormatDate(v.Date),
		SourcePen: ref(v.SourcePen.ID, v.SourcePen.Name, v.SourcePen.Code), DestPen: ref(v.DestPen.ID, v.DestPen.Name, v.DestPen.Code),
		LivestockCount: v.LivestockCount, Reason: v.Reason, QuarantineReason: strPtr(v.QuarantineReason), ReasonNote: strPtr(v.ReasonNote),
		Notes: strPtr(v.Notes), PIC: ref(v.PIC.ID, v.PIC.Name, ""), QuarantineEffect: v.QuarantineEffect, QuarantineCount: v.QuarantineCount,
		AllowedActions: []string{}, ReceivedCount: d.ReceivedCount, RemainingCount: d.RemainingCount,
		QuarantineItems: []quarantineItemDTO{}, Items: []itemDTO{}, CreatedBy: ref(v.CreatedBy.ID, v.CreatedBy.Name, ""), CreatedAt: stamp(v.CreatedAt)}
	if v.SourceBlock != nil {
		b := ref(v.SourceBlock.ID, v.SourceBlock.Name, v.SourceBlock.Code)
		out.SourceBlock = &b
	}
	if v.DestBlock != nil {
		b := ref(v.DestBlock.ID, v.DestBlock.Name, v.DestBlock.Code)
		out.DestBlock = &b
	}
	if d.ReceivedAt != nil {
		s := stamp(*d.ReceivedAt)
		out.ReceivedAt = &s
	}
	if d.Status == StatusSent && p.Can(PermTransferRecv) {
		out.AllowedActions = append(out.AllowedActions, "receive")
	}
	if d.Status == StatusReceived && p.Can(PermTransferManage) {
		out.AllowedActions = append(out.AllowedActions, "complete")
	}
	for _, q := range v.QuarantineItems {
		out.QuarantineItems = append(out.QuarantineItems, quarantineItemDTO{LivestockID: q.LivestockID, Eartag: q.Eartag, QuarantineDays: q.Days})
	}
	for _, it := range v.Items {
		di := itemDTO{LivestockID: it.LivestockID, Eartag: it.Eartag, WeightG: it.WeightG, HealthStatus: it.HealthStatus, Result: it.Result}
		if it.CurrentBlock != nil {
			b := ref(it.CurrentBlock.ID, it.CurrentBlock.Name, it.CurrentBlock.Code)
			di.CurrentBlock = &b
		}
		out.Items = append(out.Items, di)
	}
	return out
}

// Receive — POST /v1/transfers/{id}/receive (🔁)
func (h *Handler) Receive(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		LivestockIDs []string `json:"livestock_ids"`
		Eartags      []string `json:"eartags"`
		ReceivedDate string   `json:"received_date"`
		Note         *string  `json:"note"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	note := ""
	if req.Note != nil {
		note = *req.Note
	}
	p := auth.From(r.Context())
	d, err := h.svc.Receive(r.Context(), p, r.PathValue("id"), ReceiveInput{LivestockIDs: req.LivestockIDs, Eartags: req.Eartags,
		ReceivedDate: strings.TrimSpace(req.ReceivedDate), Note: note})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toDTO(p, d))
}

// Complete — POST /v1/transfers/{id}/complete (🔁)
func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Note *string `json:"note"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := httpx.Decode(r, &req); err != nil {
			return err
		}
	}
	note := ""
	if req.Note != nil {
		note = *req.Note
	}
	p := auth.From(r.Context())
	d, err := h.svc.Complete(r.Context(), p, r.PathValue("id"), note)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toDTO(p, d))
}
