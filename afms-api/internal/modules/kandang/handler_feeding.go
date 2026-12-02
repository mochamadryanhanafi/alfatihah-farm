package kandang

import (
	"net/http"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

type feedingItemDTO struct {
	ID             string     `json:"id"`
	Item           itemRefDTO `json:"item"`
	Qty            string     `json:"qty"`
	Unit           string     `json:"unit"`
	AvgPrice       *int64     `json:"avg_price,omitempty"`
	ValueAmount    *int64     `json:"value_amount,omitempty"`
	AllowedActions *[]string  `json:"allowed_actions,omitempty"`
}

type feedingDTO struct {
	ID             string           `json:"id"`
	Number         string           `json:"number"`
	Date           string           `json:"date"`
	TimeSlot       string           `json:"time_slot"`
	Pen            penRefDTO        `json:"pen"`
	Block          *penRefDTO       `json:"block"`
	Officer        userRefDTO       `json:"officer"`
	Purpose        string           `json:"purpose"`
	Notes          *string          `json:"notes"`
	Items          []feedingItemDTO `json:"items"`
	ItemCount      int              `json:"item_count"`
	TotalQty       string           `json:"total_qty"`
	Unit           string           `json:"unit"`
	TotalValueAmt  *int64           `json:"total_value_amount,omitempty"`
	IsDeleted      *bool            `json:"is_deleted,omitempty"`
	CreatedAt      *string          `json:"created_at,omitempty"`
	AllowedActions *[]string        `json:"allowed_actions,omitempty"`
}

func toFeedingDTO(p *auth.Principal, f FeedingView, detail bool) feedingDTO {
	d := feedingDTO{ID: f.ID, Number: f.Number, Date: dateStr(f.Date), TimeSlot: f.TimeSlot, Pen: penRef(f.Pen), Block: penRefPtr(f.Block),
		Officer: userRef(f.Officer), Purpose: f.Purpose, Notes: strPtr(f.Notes), Items: make([]feedingItemDTO, 0, len(f.Items)),
		ItemCount: len(f.Items), TotalQty: qtyStr(f.TotalQty), Unit: f.Unit}
	money := CanSeeMoney(p)
	canRemove := detail && p.Can(PermFeedManage) && f.PeriodOpen
	for _, l := range f.Items {
		it := feedingItemDTO{ID: l.ID, Item: itemRef(l.Item), Qty: qtyStr(l.Qty), Unit: l.Item.Unit}
		if detail {
			if money {
				it.AvgPrice, it.ValueAmount = i64(l.AvgPrice), i64(l.Value)
			}
			acts := []string{}
			if canRemove {
				acts = append(acts, "delete")
			}
			it.AllowedActions = &acts
		}
		d.Items = append(d.Items, it)
	}
	// Daftar tanpa field uang bagi siapa pun; total nilai hanya di detail.
	if detail {
		if money {
			d.TotalValueAmt = i64(f.TotalValue)
		}
		del, created := f.IsDeleted, stamp(f.CreatedAt)
		d.IsDeleted, d.CreatedAt = &del, &created
		acts := []string{}
		if canRemove {
			acts = append(acts, "remove_item")
		}
		if p.Can(PermFeedManage) {
			acts = append(acts, "create_again")
		}
		d.AllowedActions = &acts
	}
	return d
}

// ListFeedings — GET /v1/feedings
func (h *Handler) ListFeedings(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "today", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListFeedings(r.Context(), p, lp)
	if err != nil {
		return err
	}
	out := make([]feedingDTO, 0, len(items))
	for _, f := range items {
		out = append(out, toFeedingDTO(p, f, false))
	}
	by := make([]map[string]any, 0, len(sum.ByItem))
	for _, b := range sum.ByItem {
		by = append(by, map[string]any{"item_id": b.ItemID, "name": b.Name, "qty": qtyStr(b.Qty)})
	}
	s := map[string]any{"total_qty": qtyStr(sum.TotalQty), "unit": sum.Unit, "by_item": by}
	if CanSeeMoney(p) {
		s["total_value_amount"] = sum.TotalValue
	}
	return listResp(w, out, page, s)
}

// GetFeeding — GET /v1/feedings/{id}
func (h *Handler) GetFeeding(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	f, err := h.svc.GetFeeding(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toFeedingDTO(p, *f, true))
}

// GetFeedingForm — GET /v1/feedings/form
func (h *Handler) GetFeedingForm(w http.ResponseWriter, r *http.Request) error {
	f, err := h.svc.GetFeedingForm(r.Context(), principal(r))
	if err != nil {
		return err
	}
	items := make([]map[string]any, 0, len(f.Items))
	for _, it := range f.Items {
		items = append(items, map[string]any{"item_id": it.ItemID, "name": it.Name, "unit": it.Unit, "on_hand_qty": qtyStr(it.OnHand),
			"package_unit": strPtr(it.PackageUnit), "package_size_qty": qtyPtrStr(it.PackageSize)})
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"default_time_slot": f.DefaultTimeSlot, "default_date": dateStr(f.DefaultDate),
		"officer": userRef(f.Officer), "default_pen": penRefPtr(f.DefaultPen), "default_purpose": f.DefaultPurpose, "items": items})
}

type feedingLineRequest struct {
	ItemID    string `json:"item_id"`
	Qty       string `json:"qty"`
	InputUnit string `json:"input_unit"`
}

type feedingRequest struct {
	TimeSlot string               `json:"time_slot"`
	Date     string               `json:"date"`
	PenID    string               `json:"pen_id"`
	BlockID  string               `json:"block_id"`
	Purpose  string               `json:"purpose"`
	Notes    string               `json:"notes"`
	Items    []feedingLineRequest `json:"items"`
}

// CreateFeeding — POST /v1/feedings (🔁)
func (h *Handler) CreateFeeding(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req feedingRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := FeedingInput{TimeSlot: req.TimeSlot, Date: req.Date, PenID: req.PenID, BlockID: req.BlockID, Purpose: req.Purpose, Notes: req.Notes}
	for _, l := range req.Items {
		in.Items = append(in.Items, FeedingLineInput(l))
	}
	f, err := h.svc.CreateFeeding(r.Context(), p, in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toFeedingDTO(p, *f, true))
}

// RemoveFeedingItem — POST /v1/feedings/{id}/remove-item (🔁)
func (h *Handler) RemoveFeedingItem(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req struct {
		FeedingItemID string `json:"feeding_item_id"`
		Reason        string `json:"reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	f, err := h.svc.RemoveFeedingItem(r.Context(), p, r.PathValue("id"), req.FeedingItemID, req.Reason)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toFeedingDTO(p, *f, true))
}
