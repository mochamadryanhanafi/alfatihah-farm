package kandang

import (
	"net/http"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

type categoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type itemDTO struct {
	ID               string       `json:"id"`
	Code             string       `json:"code"`
	Name             string       `json:"name"`
	Category         categoryDTO  `json:"category"`
	Unit             string       `json:"unit"`
	PackageUnit      *string      `json:"package_unit"`
	PackageSizeQty   *string      `json:"package_size_qty"`
	OnHandQty        string       `json:"on_hand_qty"`
	MinQty           string       `json:"min_qty"`
	StockStatus      string       `json:"stock_status"`
	Status           string       `json:"status"`
	InQty            *string      `json:"in_qty,omitempty"`
	OutQty           *string      `json:"out_qty,omitempty"`
	DefaultSupplier  *supplierDTO `json:"default_supplier"`
	AvgPrice         *int64       `json:"avg_price,omitempty"`
	LastPrice        any          `json:"last_price,omitempty"`
	StockValueAmount *int64       `json:"stock_value_amount,omitempty"`
	Version          int          `json:"version"`
	AllowedActions   []string     `json:"allowed_actions"`
}

func toItemDTO(p *auth.Principal, it StockItemView, list bool) itemDTO {
	d := itemDTO{ID: it.ID, Code: it.Code, Name: it.Name, Category: categoryDTO(it.Category), Unit: it.Unit, PackageUnit: strPtr(it.PackageUnit),
		PackageSizeQty: qtyPtrStr(it.PackageSize), OnHandQty: qtyStr(it.OnHand), MinQty: qtyStr(it.Min), StockStatus: it.StockStatus(),
		Status: it.Status, Version: it.Version, AllowedActions: ItemActions(p, &it)}
	if it.DefaultSupplier != nil {
		d.DefaultSupplier = &supplierDTO{ID: it.DefaultSupplier.ID, Name: it.DefaultSupplier.Name}
	}
	if list {
		in, out := qtyStr(it.In), qtyStr(it.Out)
		d.InQty, d.OutQty = &in, &out
	}
	if CanSeeMoney(p) {
		d.AvgPrice, d.StockValueAmount = i64(it.AvgPrice), i64(it.StockValue())
		d.LastPrice = it.LastPrice // *int64 (null bila belum ada)
	}
	return d
}

// ListItems — GET /v1/stock-items
func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "today", 0)
	if err != nil {
		return err
	}
	if len(lp.Status) == 0 {
		lp.Status = []string{ItemActive}
	}
	items, sum, page, err := h.svc.ListItems(r.Context(), p, lp)
	if err != nil {
		return err
	}
	out := make([]itemDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toItemDTO(p, it, true))
	}
	byItem := make([]map[string]any, 0, len(sum.FeedUsedByItem))
	for _, b := range sum.FeedUsedByItem {
		byItem = append(byItem, map[string]any{"item_id": b.ItemID, "name": b.Name, "qty": qtyStr(b.Qty)})
	}
	s := map[string]any{"feed_used_qty": qtyStr(sum.FeedUsed), "feed_unit": sum.FeedUnit, "feed_used_by_item": byItem, "below_minimum_count": sum.BelowMinimum}
	if CanSeeMoney(p) {
		s["usage_value_amount"], s["stock_value_amount"] = sum.UsageValue, sum.StockValue
	}
	return listResp(w, out, page, s)
}

// GetItem — GET /v1/stock-items/{id}
func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	it, err := h.svc.GetItem(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toItemDTO(p, *it, false))
}

type itemRequest struct {
	Version           *int            `json:"version"`
	Name              optJSON[string] `json:"name"`
	CategoryID        optJSON[string] `json:"category_id"`
	Unit              optJSON[string] `json:"unit"`
	PackageUnit       optJSON[string] `json:"package_unit"`
	PackageSizeQty    optJSON[string] `json:"package_size_qty"`
	DefaultSupplierID optJSON[string] `json:"default_supplier_id"`
	MinQty            optJSON[string] `json:"min_qty"`
	LastPrice         optJSON[int64]  `json:"last_price"`
	Status            optJSON[string] `json:"status"`
}

func (q itemRequest) input() ItemInput {
	return ItemInput{Name: q.Name.Opt, CategoryID: q.CategoryID.Opt, Unit: q.Unit.Opt, PackageUnit: q.PackageUnit.Opt,
		PackageSizeQty: q.PackageSizeQty.Opt, DefaultSupplierID: q.DefaultSupplierID.Opt, MinQty: q.MinQty.Opt,
		LastPrice: q.LastPrice.Opt, Status: q.Status.Opt, Version: q.Version}
}

// CreateItem — POST /v1/stock-items (🔁)
func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req itemRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	it, err := h.svc.CreateItem(r.Context(), p, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toItemDTO(p, *it, false))
}

// UpdateItem — PATCH /v1/stock-items/{id}
func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req itemRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if req.LastPrice.Set {
		return badRequestLastPrice()
	}
	if req.Version == nil {
		return versionRequired()
	}
	it, err := h.svc.UpdateItem(r.Context(), p, r.PathValue("id"), req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toItemDTO(p, *it, false))
}

// ListDaily — GET /v1/stock-items/{id}/daily
func (h *Handler) ListDaily(w http.ResponseWriter, r *http.Request) error {
	lp, err := h.parseParams(r, "this_week", 31)
	if err != nil {
		return err
	}
	rows, sum, page, err := h.svc.ListDaily(r.Context(), principal(r), r.PathValue("id"), lp)
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		out = append(out, map[string]any{"date": dateStr(d.Date), "opening_qty": qtyStr(d.Opening), "in_qty": qtyStr(d.In),
			"out_qty": qtyStr(d.Out), "closing_qty": qtyStr(d.Closing)})
	}
	return listResp(w, out, page, map[string]any{"unit": sum.Unit, "in_qty": qtyStr(sum.In), "out_qty": qtyStr(sum.Out)})
}

type movementDTO struct {
	ID             string     `json:"id"`
	Type           string     `json:"type"`
	SourceType     string     `json:"source_type"`
	SourceID       string     `json:"source_id"`
	SourceNumber   *string    `json:"source_number"`
	Date           string     `json:"date"`
	Qty            string     `json:"qty"`
	Unit           string     `json:"unit"`
	Pen            *penRefDTO `json:"pen,omitempty"`
	TimeSlot       *string    `json:"time_slot,omitempty"`
	PackageQty     *string    `json:"package_qty,omitempty"`
	PackageUnit    *string    `json:"package_unit,omitempty"`
	SupplierName   *string    `json:"supplier_name,omitempty"`
	InvoiceNo      *string    `json:"invoice_no,omitempty"`
	BeforeQty      *string    `json:"before_qty,omitempty"`
	AfterQty       *string    `json:"after_qty,omitempty"`
	Note           *string    `json:"note,omitempty"`
	ActorName      string     `json:"actor_name"`
	ValueAmount    *int64     `json:"value_amount,omitempty"`
	AllowedActions []string   `json:"allowed_actions"`
}

// ListMovements — GET /v1/stock-items/{id}/movements
func (h *Handler) ListMovements(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "this_week", 0)
	if err != nil {
		return err
	}
	rows, page, err := h.svc.ListMovements(r.Context(), p, r.PathValue("id"), lp)
	if err != nil {
		return err
	}
	money, purchaseData := CanSeeMoney(p), p.Can(PermMasterView)
	out := make([]movementDTO, 0, len(rows))
	for _, m := range rows {
		d := movementDTO{ID: m.ID, Type: m.Type, SourceType: m.SourceType, SourceID: m.SourceID, SourceNumber: strPtr(m.SourceNumber),
			Date: dateStr(m.Date), Qty: qtyStr(m.Qty), Unit: m.Unit, Pen: penRefPtr(m.Pen), TimeSlot: strPtr(m.TimeSlot),
			PackageQty: qtyPtrStr(m.PackageQty), PackageUnit: strPtr(m.PackageUnit), BeforeQty: qtyPtrStr(m.Before), AfterQty: qtyPtrStr(m.After),
			Note: strPtr(m.Note), ActorName: m.ActorName, AllowedActions: MovementActions(p, &m)}
		if m.SourceType == SrcPurchase {
			if purchaseData {
				d.SupplierName, d.InvoiceNo = strPtr(m.SupplierName), strPtr(m.InvoiceNo)
			}
		}
		if money && (m.SourceType != SrcPurchase || purchaseData) {
			d.ValueAmount = i64(m.Value)
		}
		out = append(out, d)
	}
	return listResp(w, out, page, nil)
}

type itemStateDTO struct {
	OnHandQty   string `json:"on_hand_qty"`
	StockStatus string `json:"stock_status"`
	Version     int    `json:"version"`
}

func toStateDTO(s ItemState) itemStateDTO {
	return itemStateDTO{OnHandQty: qtyStr(s.OnHand), StockStatus: s.Status, Version: s.Version}
}

type adjustmentRequest struct {
	Date        string `json:"date"`
	SystemQty   string `json:"system_qty"`
	PhysicalQty string `json:"physical_qty"`
	Reason      string `json:"reason"`
}

// CreateAdjustment — POST /v1/stock-items/{id}/adjustments (🔁)
func (h *Handler) CreateAdjustment(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req adjustmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	a, err := h.svc.CreateAdjustment(r.Context(), p, r.PathValue("id"), AdjustmentInput(req))
	if err != nil {
		return err
	}
	d := map[string]any{"id": a.ID, "item": itemRef(a.Item), "date": dateStr(a.Date), "before_qty": qtyStr(a.Before), "after_qty": qtyStr(a.After),
		"difference_qty": qtyStr(a.Difference), "reason": a.Reason, "actor": userRef(a.Actor), "item_state": toStateDTO(a.State)}
	if CanSeeMoney(p) {
		d["value_amount"] = a.Value
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

type usageRequest struct {
	Qty       string `json:"qty"`
	Date      string `json:"date"`
	PenID     string `json:"pen_id"`
	OfficerID string `json:"officer_id"`
	Notes     string `json:"notes"`
}

// CreateUsage — POST /v1/stock-items/{id}/usages (🔁)
func (h *Handler) CreateUsage(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req usageRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	u, err := h.svc.CreateUsage(r.Context(), p, r.PathValue("id"), UsageInput(req))
	if err != nil {
		return err
	}
	d := map[string]any{"id": u.ID, "item": itemRef(u.Item), "date": dateStr(u.Date), "qty": qtyStr(u.Qty), "unit": u.Item.Unit,
		"pen": penRef(u.Pen), "officer": userRef(u.Officer), "notes": strPtr(u.Notes), "item_state": toStateDTO(u.State)}
	if CanSeeMoney(p) {
		d["value_amount"] = u.Value
	}
	return httpx.JSON(w, http.StatusCreated, d)
}

type deleteMovementRequest struct {
	MovementID string `json:"movement_id"`
	Reason     string `json:"reason"`
}

// DeleteMovement — POST /v1/stock-items/{id}/delete-movement (🔁)
func (h *Handler) DeleteMovement(w http.ResponseWriter, r *http.Request) error {
	var req deleteMovementRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	st, err := h.svc.DeleteMovement(r.Context(), principal(r), r.PathValue("id"), req.MovementID, req.Reason)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"item_state": toStateDTO(*st)})
}
