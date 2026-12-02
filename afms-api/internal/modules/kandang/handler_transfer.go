package kandang

import (
	"net/http"
	"strconv"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
)

type transferDTO struct {
	ID               string     `json:"id"`
	Number           string     `json:"number"`
	Type             string     `json:"type"`
	Status           string     `json:"status"`
	Date             string     `json:"date"`
	SourcePen        penRefDTO  `json:"source_pen"`
	SourceBlock      *penRefDTO `json:"source_block"`
	DestPen          penRefDTO  `json:"dest_pen"`
	DestBlock        *penRefDTO `json:"dest_block"`
	LivestockCount   int        `json:"livestock_count"`
	Reason           string     `json:"reason"`
	QuarantineReason *string    `json:"quarantine_reason"`
	ReasonNote       *string    `json:"reason_note"`
	Notes            *string    `json:"notes"`
	PIC              userRefDTO `json:"pic"`
	QuarantineEffect string     `json:"quarantine_effect"`
	QuarantineCount  int        `json:"quarantine_count"`
	AllowedActions   []string   `json:"allowed_actions"`
}

type quarantineItemDTO struct {
	LivestockID    string `json:"livestock_id"`
	Eartag         string `json:"eartag"`
	QuarantineDays *int   `json:"quarantine_days,omitempty"`
}

type transferItemDTO struct {
	LivestockID  string     `json:"livestock_id"`
	Eartag       string     `json:"eartag"`
	CurrentBlock *penRefDTO `json:"current_block"`
	WeightG      *int64     `json:"weight_g"`
	HealthStatus string     `json:"health_status"`
	Result       string     `json:"result"`
}

type transferDetailDTO struct {
	transferDTO
	QuarantineItems []quarantineItemDTO `json:"quarantine_items"`
	Items           []transferItemDTO   `json:"items"`
	CreatedBy       userRefDTO          `json:"created_by"`
	CreatedAt       string              `json:"created_at"`
	// Penerimaan mutasi lama (07 §6.16): jumlah diterima/sisa dihitung dari hasil per ekor.
	ReceivedCount  int     `json:"received_count"`
	RemainingCount int     `json:"remaining_count"`
	ReceivedAt     *string `json:"received_at"`
}

func toTransferDTO(h *Handler, p principalLike, t TransferView) transferDTO {
	d := transferDTO{ID: t.ID, Number: t.Number, Type: t.Type, Status: t.Status, Date: dateStr(t.Date), SourcePen: penRef(t.SourcePen),
		SourceBlock: penRefPtr(t.SourceBlock), DestPen: penRef(t.DestPen), DestBlock: penRefPtr(t.DestBlock), LivestockCount: t.LivestockCount,
		Reason: t.Reason, QuarantineReason: strPtr(t.QuarantineReason), ReasonNote: strPtr(t.ReasonNote), Notes: strPtr(t.Notes),
		PIC: userRef(t.PIC), QuarantineEffect: t.QuarantineEffect, QuarantineCount: t.QuarantineCount, AllowedActions: []string{}}
	// `receive` hanya bagi mutasi lama berstatus Dikirim; aplikasi mobile mengabaikannya (penerimaan lewat web).
	if t.Status == StatusSent && p.Can(PermTransferRecv) {
		d.AllowedActions = append(d.AllowedActions, "receive")
	}
	// `complete` hanya bagi mutasi lama yang sudah berstatus received (07 §6.16); izin transfer.manage (daftar dan detail).
	if t.Status == "received" && p.Can(PermTransferManage) {
		d.AllowedActions = append(d.AllowedActions, "complete")
	}
	return d
}

type principalLike interface{ Can(string) bool }

func toTransferDetail(h *Handler, p principalLike, t TransferView) transferDetailDTO {
	d := transferDetailDTO{transferDTO: toTransferDTO(h, p, t), QuarantineItems: []quarantineItemDTO{}, Items: []transferItemDTO{},
		CreatedBy: userRef(t.CreatedBy), CreatedAt: stamp(t.CreatedAt)}
	for _, q := range t.QuarantineItems {
		d.QuarantineItems = append(d.QuarantineItems, quarantineItemDTO{LivestockID: q.LivestockID, Eartag: q.Eartag, QuarantineDays: q.Days})
	}
	for _, it := range t.Items {
		d.Items = append(d.Items, transferItemDTO{LivestockID: it.LivestockID, Eartag: it.Eartag, CurrentBlock: penRefPtr(it.CurrentBlock),
			WeightG: it.WeightG, HealthStatus: it.HealthStatus, Result: it.Result})
		switch it.Result {
		case "received":
			d.ReceivedCount++
		case ResultInTransit:
			d.RemainingCount++
		}
	}
	if t.ReceivedAt != nil {
		str := stamp(*t.ReceivedAt)
		d.ReceivedAt = &str
	}
	return d
}

// ListTransfers — GET /v1/transfers
func (h *Handler) ListTransfers(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "this_month", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListTransfers(r.Context(), p, lp)
	if err != nil {
		return err
	}
	out := make([]transferDTO, 0, len(items))
	for _, t := range items {
		out = append(out, toTransferDTO(h, p, t))
	}
	return listResp(w, out, page, map[string]any{"transfer_count": sum.TransferCount, "count_by_type": sum.CountByType,
		"livestock_moved_count": sum.LivestockMovedCount})
}

// GetTransfer — GET /v1/transfers/{id}
func (h *Handler) GetTransfer(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	t, err := h.svc.GetTransfer(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTransferDetail(h, p, *t))
}

type candidateDTO struct {
	LivestockID   string     `json:"livestock_id"`
	Eartag        string     `json:"eartag"`
	Sex           string     `json:"sex"`
	WeightG       *int64     `json:"weight_g"`
	Pen           *penRefDTO `json:"pen"`
	Block         *penRefDTO `json:"block"`
	HealthStatus  string     `json:"health_status"`
	IsQuarantined bool       `json:"is_quarantined"`
	QuarantineDay *int       `json:"quarantine_day"`
}

type candidateCursor struct {
	After string `json:"e"`
}

// ListCandidates — GET /v1/transfers/candidates
func (h *Handler) ListCandidates(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	q := r.URL.Query()
	limit := 20
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return apperr.BadRequest("Parameter limit harus 1–100.")
		}
		limit = n
	}
	var cur candidateCursor
	if err := httpx.DecodeCursor(q.Get("cursor"), &cur); err != nil {
		return err
	}
	srcPen, err := uuidParam(r, "source_pen_id")
	if err != nil {
		return err
	}
	srcBlock, err := uuidParam(r, "source_block_id")
	if err != nil {
		return err
	}
	items, total, srcPop, quarantined, next, err := h.svc.ListCandidates(r.Context(), p, CandidateParams{Type: q.Get("type"), SourcePenID: srcPen,
		SourceBlockID: srcBlock, Scope: q.Get("scope"), Q: q.Get("q"), Limit: limit, AfterEartag: cur.After})
	if err != nil {
		return err
	}
	out := make([]candidateDTO, 0, len(items))
	for _, c := range items {
		d := candidateDTO{LivestockID: c.ID, Eartag: c.Eartag, Sex: c.Sex, WeightG: c.WeightG, Pen: penRefPtr(c.Pen), Block: penRefPtr(c.Block),
			HealthStatus: c.HealthStatus, IsQuarantined: c.Quarantined}
		if c.Quarantined {
			day := c.QuarantineDay
			d.QuarantineDay = &day
		}
		out = append(out, d)
	}
	page := httpx.Page{Total: total}
	if next != "" {
		n := httpx.EncodeCursor(candidateCursor{After: next})
		page.NextCursor, page.HasMore = &n, true
	}
	return listResp(w, out, page, map[string]any{"source_population": srcPop, "quarantined_count": quarantined})
}

type transferRequest struct {
	Type             string   `json:"type"`
	Date             string   `json:"date"`
	SourcePenID      string   `json:"source_pen_id"`
	SourceBlockID    string   `json:"source_block_id"`
	LivestockIDs     []string `json:"livestock_ids"`
	DestPenID        string   `json:"dest_pen_id"`
	DestBlockID      string   `json:"dest_block_id"`
	Reason           string   `json:"reason"`
	QuarantineReason string   `json:"quarantine_reason"`
	ReasonNote       string   `json:"reason_note"`
	Notes            string   `json:"notes"`
}

// CreateTransfer — POST /v1/transfers (🔁)
func (h *Handler) CreateTransfer(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var req transferRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	t, err := h.svc.CreateTransfer(r.Context(), p, TransferInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toTransferDetail(h, p, *t))
}

// --- serah terima --------------------------------------------------------------------------

type shiftDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type varianceDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

type handoverDTO struct {
	ID              string     `json:"id"`
	Number          string     `json:"number"`
	Date            string     `json:"date"`
	HandoverTime    string     `json:"handover_time"`
	FromShift       shiftDTO   `json:"from_shift"`
	ToShift         shiftDTO   `json:"to_shift"`
	Pen             penRefDTO  `json:"pen"`
	Block           *penRefDTO `json:"block"`
	SystemCount     int        `json:"system_count"`
	PhysicalCount   int        `json:"physical_count"`
	Difference      int        `json:"difference"`
	SickCount       int        `json:"sick_count"`
	QuarantineCount int        `json:"quarantine_count"`
	DeadCount       int        `json:"dead_count"`
	FeedStatus      string     `json:"feed_status"`
	WaterStatus     string     `json:"water_status"`
	Giver           userRefDTO `json:"giver"`
	Receiver        userRefDTO `json:"receiver"`
	CreatedAt       string     `json:"created_at"`
	AllowedActions  []string   `json:"allowed_actions"`
}

type handoverDetailDTO struct {
	handoverDTO
	Issue    *string      `json:"issue"`
	FollowUp *string      `json:"follow_up"`
	Notes    *string      `json:"notes"`
	Variance *varianceDTO `json:"variance"`
}

func toHandoverDTO(v HandoverView) handoverDTO {
	return handoverDTO{ID: v.ID, Number: v.Number, Date: dateStr(v.Date), HandoverTime: v.HandoverTime,
		FromShift: shiftDTO(v.FromShift), ToShift: shiftDTO(v.ToShift), Pen: penRef(v.Pen), Block: penRefPtr(v.Block),
		SystemCount: v.SystemCount, PhysicalCount: v.PhysicalCount, Difference: v.Difference, SickCount: v.SickCount,
		QuarantineCount: v.QuarantineCount, DeadCount: v.DeadCount, FeedStatus: v.FeedStatus, WaterStatus: v.WaterStatus,
		Giver: userRef(v.Giver), Receiver: userRef(v.Receiver), CreatedAt: stamp(v.CreatedAt), AllowedActions: []string{}}
}

func toHandoverDetail(v HandoverView) handoverDetailDTO {
	d := handoverDetailDTO{handoverDTO: toHandoverDTO(v), Issue: strPtr(v.Issue), FollowUp: strPtr(v.FollowUp), Notes: strPtr(v.Notes)}
	if v.VarianceID != "" {
		d.Variance = &varianceDTO{ID: v.VarianceID, Number: v.VarianceNumber}
	}
	return d
}

// ListHandovers — GET /v1/handovers
func (h *Handler) ListHandovers(w http.ResponseWriter, r *http.Request) error {
	lp, err := h.parseParams(r, "all", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListHandovers(r.Context(), principal(r), lp)
	if err != nil {
		return err
	}
	out := make([]handoverDTO, 0, len(items))
	for _, v := range items {
		out = append(out, toHandoverDTO(v))
	}
	return listResp(w, out, page, map[string]any{"today_count": sum.TodayCount, "difference_count_this_month": sum.DifferenceCountThisMonth})
}

// GetHandover — GET /v1/handovers/{id}
func (h *Handler) GetHandover(w http.ResponseWriter, r *http.Request) error {
	v, err := h.svc.GetHandover(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toHandoverDetail(*v))
}

type handoverRequest struct {
	Date            string `json:"date"`
	HandoverTime    string `json:"handover_time"`
	FromShiftID     string `json:"from_shift_id"`
	ToShiftID       string `json:"to_shift_id"`
	ReceiverID      string `json:"receiver_id"`
	PenID           string `json:"pen_id"`
	BlockID         string `json:"block_id"`
	PhysicalCount   *int   `json:"physical_count"`
	SickCount       int    `json:"sick_count"`
	QuarantineCount int    `json:"quarantine_count"`
	DeadCount       int    `json:"dead_count"`
	FeedStatus      string `json:"feed_status"`
	WaterStatus     string `json:"water_status"`
	Issue           string `json:"issue"`
	FollowUp        string `json:"follow_up"`
	Notes           string `json:"notes"`
}

// CreateHandover — POST /v1/handovers (🔁)
func (h *Handler) CreateHandover(w http.ResponseWriter, r *http.Request) error {
	var req handoverRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	v, err := h.svc.CreateHandover(r.Context(), principal(r), HandoverInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toHandoverDetail(*v))
}
