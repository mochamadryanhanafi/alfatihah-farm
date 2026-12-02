package gudang

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service. Rute didaftarkan oleh internal/app/wire_gudang.go lewat metode-metode ini
// (path/izin/🔁 mengikuti indeks endpoint docs/endpoints/04-pemotongan-gudang.md).
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// --- DTO umum -------------------------------------------------------------------------------

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type numRefDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

type locationDTO struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	WarehouseID   string `json:"warehouse_id"`
	WarehouseName string `json:"warehouse_name"`
}

func loc(l *LocationRef) *locationDTO {
	if l == nil {
		return nil
	}
	return &locationDTO{ID: l.ID, Code: l.Code, WarehouseID: l.WarehouseID, WarehouseName: l.WarehouseName}
}

func numRef(n *NumRef) *numRefDTO {
	if n == nil {
		return nil
	}
	return &numRefDTO{ID: n.ID, Number: n.Number}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}

func datePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatDate(*t)
	return &s
}

func actions(a []string) []string {
	if a == nil {
		return []string{}
	}
	return a
}

func warnings(w []Warning) []httpx.Warning {
	var out []httpx.Warning
	for _, x := range w {
		out = append(out, httpx.Warning{Code: x.Code, Message: x.Message})
	}
	return out
}

// reply menulis data (+ peringatan bila ada).
func reply(w http.ResponseWriter, status int, data any, warns []Warning) error {
	if len(warns) > 0 {
		return httpx.JSONWithWarnings(w, status, data, warnings(warns))
	}
	return httpx.JSON(w, status, data)
}

// --- paging berbasis offset (kursor opak) ---------------------------------------------------------

type offsetCursor struct {
	O int `json:"o"`
}

func parseOffset(lq httpx.ListQuery) (int, error) {
	var c offsetCursor
	if err := httpx.DecodeCursor(lq.Cursor, &c); err != nil {
		return 0, err
	}
	if c.O < 0 {
		return 0, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return c.O, nil
}

func pageOf(total, offset, n int) httpx.Page {
	p := httpx.Page{Total: total}
	if n > 0 && offset+n < total {
		next := httpx.EncodeCursor(offsetCursor{O: offset + n})
		p.NextCursor, p.HasMore = &next, true
	}
	return p
}

// sortAsc membaca ?sort=slaughter_date / -slaughter_date.
func sortAsc(lq httpx.ListQuery, field string) (bool, error) {
	switch lq.Sort {
	case "", "-" + field:
		return false, nil
	case field:
		return true, nil
	}
	return false, apperr.BadRequest("Parameter sort tidak dikenal.")
}

// decimal menerima desimal sebagai string JSON ("6", "1.5") maupun angka JSON.
type decimal string

func (d *decimal) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		*d = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*d = decimal(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*d = decimal(n.String())
	return nil
}

// ---------------------------------------------------------------------------------------------
// Batch potong
// ---------------------------------------------------------------------------------------------

type batchListDTO struct {
	ID               string `json:"id"`
	Number           string `json:"number"`
	Status           string `json:"status"`
	SlaughterDate    string `json:"slaughter_date"`
	Reason           string `json:"reason"`
	HeadCount        int    `json:"head_count"`
	SlaughteredCount int    `json:"slaughtered_count"`
}

func (h *Handler) ListBatches(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	asc, err := sortAsc(lq, "slaughter_date")
	if err != nil {
		return err
	}
	items, total, sum, err := h.svc.ListBatches(r.Context(), p, ListBatchesQuery{Status: lq.Status, From: lq.From, To: lq.To, Asc: asc, Limit: lq.Limit, Offset: off})
	if err != nil {
		return err
	}
	out := make([]batchListDTO, 0, len(items))
	for _, b := range items {
		out = append(out, batchListDTO{ID: b.ID, Number: b.Number, Status: b.Status, SlaughterDate: httpx.FormatDate(b.SlaughterDate),
			Reason: b.Reason, HeadCount: b.HeadCount, SlaughteredCount: b.SlaughteredCount})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), map[string]int{
		"active_batch_count": sum.Active, "scheduled_today_count": sum.ScheduledToday, "slaughtered_this_month_count": sum.SlaughteredThisMonth})
}

type itemDTO struct {
	ID             string     `json:"id"`
	LivestockID    string     `json:"livestock_id"`
	Eartag         string     `json:"eartag"`
	Status         string     `json:"status"`
	PenName        string     `json:"pen_name"`
	BlockName      string     `json:"block_name"`
	LastWeightG    *int64     `json:"last_weight_g"`
	LiveWeightG    *int64     `json:"live_weight_g"`
	CarcassWeightG *int64     `json:"carcass_weight_g"`
	YieldPercent   *float64   `json:"yield_percent"`
	Carcass        *numRefDTO `json:"carcass"`
	Version        int        `json:"version"`
	AllowedActions []string   `json:"allowed_actions"`
}

func toItemDTO(p *auth.Principal, b *Batch, it *Item) itemDTO {
	d := itemDTO{ID: it.ID, LivestockID: it.LivestockID, Eartag: it.Eartag, Status: it.Status, PenName: it.PenName, BlockName: it.BlockName,
		LastWeightG: it.LastWeightG, LiveWeightG: it.LiveWeightG, CarcassWeightG: it.CarcassWeightG, Carcass: numRef(it.Carcass),
		Version: it.Version, AllowedActions: actions(ItemActions(p, b, it))}
	if it.LiveWeightG != nil && it.CarcassWeightG != nil {
		y := yieldPercent(*it.CarcassWeightG, *it.LiveWeightG)
		d.YieldPercent = &y
	}
	return d
}

type batchDetailDTO struct {
	ID                 string   `json:"id"`
	Number             string   `json:"number"`
	Status             string   `json:"status"`
	SlaughterDate      string   `json:"slaughter_date"`
	Reason             string   `json:"reason"`
	Note               *string  `json:"note"`
	HeadCount          int      `json:"head_count"`
	SlaughteredCount   int      `json:"slaughtered_count"`
	PendingCount       int      `json:"pending_count"`
	TotalLiveWeightG   int64    `json:"total_live_weight_g"`
	TotalCarcassWeight int64    `json:"total_carcass_weight_g"`
	AvgCarcassWeightG  *int64   `json:"avg_carcass_weight_g"`
	ShrinkageWeightG   *int64   `json:"shrinkage_weight_g"`
	YieldPercent       *float64 `json:"yield_percent"`
	ReceivableCount    int      `json:"receivable_carcass_count"`
	CreatedBy          refDTO   `json:"created_by"`
	CreatedAt          string   `json:"created_at"`
	CompletedAt        *string  `json:"completed_at"`
	CompletionNote     *string  `json:"completion_note"`
	// 💰 hanya untuk finance.view: dihilangkan (omitempty pada interface nil); bila boleh dilihat tapi kosong = null.
	FeePerHead     any       `json:"service_fee_per_head_amount,omitempty"`
	FeeTotal       any       `json:"service_fee_total_amount,omitempty"`
	Cost           any       `json:"cost,omitempty"`
	Items          []itemDTO `json:"items"`
	Version        int       `json:"version"`
	AllowedActions []string  `json:"allowed_actions"`
}

func toBatchDetail(p *auth.Principal, b *Batch) batchDetailDTO {
	d := batchDetailDTO{ID: b.ID, Number: b.Number, Status: b.Status, SlaughterDate: httpx.FormatDate(b.SlaughterDate), Reason: b.Reason,
		Note: strPtr(b.Note), HeadCount: b.HeadCount, SlaughteredCount: b.SlaughteredCount, PendingCount: b.HeadCount - b.SlaughteredCount,
		TotalLiveWeightG: b.TotalLiveG, TotalCarcassWeight: b.TotalCarcassG, ReceivableCount: b.ReceivableCount,
		CreatedBy: refDTO{ID: b.CreatedBy.ID, Name: b.CreatedBy.Name}, CreatedAt: stamp(b.CreatedAt), CompletedAt: stampPtr(b.CompletedAt),
		CompletionNote: strPtr(b.CompletionNote), Items: make([]itemDTO, 0, len(b.Items)), Version: b.Version,
		AllowedActions: actions(BatchActions(p, b))}
	if b.SlaughteredCount > 0 {
		avg := b.TotalCarcassG / int64(b.SlaughteredCount)
		sh := b.TotalLiveG - b.TotalCarcassG
		y := yieldPercent(b.TotalCarcassG, b.TotalLiveG)
		d.AvgCarcassWeightG, d.ShrinkageWeightG, d.YieldPercent = &avg, &sh, &y
	}
	for i := range b.Items {
		d.Items = append(d.Items, toItemDTO(p, b, &b.Items[i]))
	}
	if p.CanSeeMoney() {
		d.FeePerHead, d.FeeTotal = b.FeePerHead, b.FeeTotal // *int64 nil → null
		d.Cost = numRef(b.Cost)
	}
	return d
}

func (h *Handler) GetBatch(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	b, err := h.svc.GetBatch(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toBatchDetail(p, b))
}

type createBatchReq struct {
	SlaughterDate string   `json:"slaughter_date"`
	Reason        string   `json:"reason"`
	Note          string   `json:"note"`
	LivestockIDs  []string `json:"livestock_ids"`
}

func (h *Handler) CreateBatch(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req createBatchReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	b, err := h.svc.CreateBatch(r.Context(), p, CreateBatchInput{SlaughterDate: req.SlaughterDate, Reason: req.Reason, Note: req.Note, LivestockIDs: req.LivestockIDs})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toBatchDetail(p, b))
}

type recordReq struct {
	ItemID         string `json:"item_id"`
	LiveWeightG    int64  `json:"live_weight_g"`
	CarcassWeightG int64  `json:"carcass_weight_g"`
	ItemVersion    *int   `json:"item_version"`
}

type batchBriefDTO struct {
	ID                 string   `json:"id"`
	Status             string   `json:"status"`
	HeadCount          int      `json:"head_count"`
	SlaughteredCount   int      `json:"slaughtered_count"`
	PendingCount       int      `json:"pending_count"`
	TotalCarcassWeight int64    `json:"total_carcass_weight_g"`
	Version            int      `json:"version"`
	AllowedActions     []string `json:"allowed_actions"`
}

func (h *Handler) RecordWeight(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req recordReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.RecordWeight(r.Context(), p, r.PathValue("id"), RecordInput{ItemID: req.ItemID, LiveG: req.LiveWeightG, CarcassG: req.CarcassWeightG, ItemVersion: req.ItemVersion})
	if err != nil {
		return err
	}
	b := res.Batch
	var next *string
	if res.NextItemID != "" {
		next = &res.NextItemID
	}
	itemOut := struct {
		ID             string     `json:"id"`
		Eartag         string     `json:"eartag"`
		Status         string     `json:"status"`
		LiveWeightG    *int64     `json:"live_weight_g"`
		CarcassWeightG *int64     `json:"carcass_weight_g"`
		YieldPercent   *float64   `json:"yield_percent"`
		Carcass        *numRefDTO `json:"carcass"`
		Version        int        `json:"version"`
		AllowedActions []string   `json:"allowed_actions"`
	}{}
	full := toItemDTO(p, b, &res.Item)
	itemOut.ID, itemOut.Eartag, itemOut.Status = full.ID, full.Eartag, full.Status
	itemOut.LiveWeightG, itemOut.CarcassWeightG, itemOut.YieldPercent = full.LiveWeightG, full.CarcassWeightG, full.YieldPercent
	itemOut.Carcass, itemOut.Version, itemOut.AllowedActions = full.Carcass, full.Version, full.AllowedActions
	return reply(w, http.StatusOK, map[string]any{
		"item": itemOut,
		"batch": batchBriefDTO{ID: b.ID, Status: b.Status, HeadCount: b.HeadCount, SlaughteredCount: b.SlaughteredCount,
			PendingCount: b.HeadCount - b.SlaughteredCount, TotalCarcassWeight: b.TotalCarcassG, Version: b.Version, AllowedActions: actions(BatchActions(p, b))},
		"next_item_id": next,
	}, res.Warnings)
}

type completeReq struct {
	FeePerHead *int64 `json:"service_fee_per_head_amount"`
	Note       string `json:"note"`
	Version    *int   `json:"version"`
}

func (h *Handler) CompleteBatch(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req completeReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	b, err := h.svc.CompleteBatch(r.Context(), p, r.PathValue("id"), CompleteInput{FeePerHead: req.FeePerHead, Note: req.Note, Version: req.Version})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toBatchDetail(p, b))
}

type cancelReq struct {
	Reason  string `json:"reason"`
	Version *int   `json:"version"`
}

func (h *Handler) CancelBatch(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req cancelReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	b, err := h.svc.CancelBatch(r.Context(), p, r.PathValue("id"), req.Reason, req.Version)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toBatchDetail(p, b))
}

// ---------------------------------------------------------------------------------------------
// Karkas
// ---------------------------------------------------------------------------------------------

type carcassDTO struct {
	ID             string       `json:"id"`
	Number         string       `json:"number"`
	Eartag         string       `json:"eartag"`
	Status         string       `json:"status"`
	SlaughterDate  string       `json:"slaughter_date"`
	LiveWeightG    int64        `json:"live_weight_g"`
	CarcassWeightG int64        `json:"carcass_weight_g"`
	Location       *locationDTO `json:"location"`
}

func toCarcassDTO(c *Carcass) carcassDTO {
	return carcassDTO{ID: c.ID, Number: c.Number, Eartag: c.Eartag, Status: c.Status, SlaughterDate: httpx.FormatDate(c.SlaughterDate),
		LiveWeightG: c.LiveWeightG, CarcassWeightG: c.CarcassWeightG, Location: loc(c.Location)}
}

func (h *Handler) ListCarcasses(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	asc, err := sortAsc(lq, "slaughter_date")
	if err != nil {
		return err
	}
	items, total, sum, err := h.svc.ListCarcasses(r.Context(), p, ListCarcassesQuery{Status: lq.Status, Q: lq.Q, From: lq.From, To: lq.To,
		BatchID: r.URL.Query().Get("slaughter_batch_id"), Asc: asc, Limit: lq.Limit, Offset: off})
	if err != nil {
		return err
	}
	out := make([]carcassDTO, 0, len(items))
	for i := range items {
		out = append(out, toCarcassDTO(&items[i]))
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), map[string]any{
		"in_stock_count": sum.InStockCount, "in_stock_weight_g": sum.InStockWeightG, "not_stored_count": sum.NotStoredCount})
}

func (h *Handler) GetCarcass(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	d, err := h.svc.GetCarcass(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	out := map[string]any{
		"id": d.ID, "number": d.Number, "eartag": d.Eartag, "status": d.Status, "slaughter_date": httpx.FormatDate(d.SlaughterDate),
		"live_weight_g": d.LiveWeightG, "carcass_weight_g": d.CarcassWeightG, "yield_percent": yieldPercent(d.CarcassWeightG, d.LiveWeightG),
		"location": loc(d.Location), "slaughter_batch": numRefDTO{ID: d.Batch.ID, Number: d.Batch.Number},
		"livestock": nil, "storage": nil,
	}
	if l := d.Livestock; l != nil {
		out["livestock"] = map[string]any{"id": l.ID, "eartag": l.Eartag, "sex": l.Sex, "breed_name": l.BreedName, "supplier_name": strPtr(l.SupplierName),
			"entry_date": httpx.FormatDate(l.EntryDate), "last_pen_name": l.PenName, "last_block_name": l.BlockName, "entry_weight_g": l.EntryWeightG}
	}
	if st := d.Storage; st != nil {
		out["storage"] = map[string]any{"product_stock_id": st.ID, "product_stock_number": st.Number, "product_name": st.Type.Name,
			"location": loc(st.Location), "received_on": datePtr(d.ReceivedOn), "weight_g": d.CarcassWeightG}
	}
	return httpx.JSON(w, http.StatusOK, out)
}

type productTypeDTO struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	CategoryName string `json:"category_name"`
}

func (h *Handler) ListReceivableCarcasses(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	rc, err := h.svc.ReceivableCarcasses(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	cars := make([]map[string]any, 0, len(rc.Carcasses))
	for _, c := range rc.Carcasses {
		cars = append(cars, map[string]any{"id": c.ID, "number": c.Number, "eartag": c.Eartag, "status": c.Status, "carcass_weight_g": c.CarcassWeightG})
	}
	out := map[string]any{
		"slaughter_batch":      map[string]any{"id": rc.Batch.ID, "number": rc.Batch.Number, "slaughter_date": httpx.FormatDate(rc.Batch.SlaughterDate)},
		"default_product_type": nil, "default_expires_on": nil,
		"carcasses": cars, "total_weight_g": rc.TotalG, "allowed_actions": []string{},
	}
	if rc.Default != nil {
		out["default_product_type"] = map[string]any{"id": rc.Default.ID, "code": rc.Default.Code, "name": rc.Default.Name, "unit": rc.Default.Unit, "shelf_life_days": rc.Default.ShelfLifeDays}
		out["default_expires_on"] = datePtr(rc.DefaultExpires)
	}
	if rc.CanReceive {
		out["allowed_actions"] = []string{"receive"}
	}
	return httpx.JSON(w, http.StatusOK, out)
}

// ---------------------------------------------------------------------------------------------
// Gudang
// ---------------------------------------------------------------------------------------------

type warehouseDTO struct {
	ID                 string  `json:"id"`
	Code               string  `json:"code"`
	Name               string  `json:"name"`
	Type               string  `json:"type"`
	LocationCount      int     `json:"location_count"`
	CapacityWeightG    int64   `json:"capacity_weight_g"`
	StockWeightG       int64   `json:"stock_weight_g"`
	UtilizationPercent float64 `json:"utilization_percent"`
	StockCount         int     `json:"stock_count"`
	NearExpiryCount    int     `json:"near_expiry_count"`
	ExpiredCount       int     `json:"expired_count"`
}

func toWarehouseDTO(w *Warehouse) warehouseDTO {
	return warehouseDTO{ID: w.ID, Code: w.Code, Name: w.Name, Type: w.Type, LocationCount: w.LocationCount, CapacityWeightG: w.CapacityG,
		StockWeightG: w.StockG, UtilizationPercent: percent1(w.StockG, w.CapacityG), StockCount: w.StockCount, NearExpiryCount: w.NearExpiry, ExpiredCount: w.Expired}
}

func (h *Handler) ListWarehouses(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	items, total, sum, err := h.svc.ListWarehouses(r.Context(), p, r.URL.Query().Get("type"), lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]warehouseDTO, 0, len(items))
	for i := range items {
		out = append(out, toWarehouseDTO(&items[i]))
	}
	canReceive := p.Can(PermInventoryManage)
	pending := make([]map[string]any, 0, len(sum.Pending))
	for _, b := range sum.Pending {
		a := []string{}
		if canReceive {
			a = append(a, "receive")
		}
		pending = append(pending, map[string]any{"id": b.ID, "number": b.Number, "slaughter_date": httpx.FormatDate(b.SlaughterDate),
			"carcass_count": b.CarcassCount, "total_weight_g": b.TotalWeightG, "allowed_actions": a})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), map[string]any{
		"capacity_weight_g": sum.CapacityG, "stock_weight_g": sum.StockG, "utilization_percent": percent1(sum.StockG, sum.CapacityG),
		"stock_count": sum.StockCount, "near_expiry_count": sum.NearExpiry, "expired_count": sum.Expired,
		"unplaced_stock_count": sum.Unplaced, "pending_batches": pending})
}

func (h *Handler) GetWarehouse(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	v, err := h.svc.GetWarehouse(r.Context(), p, r.PathValue("id"), r.URL.Query().Get("occupancy"))
	if err != nil {
		return err
	}
	zones := make([]map[string]any, 0, len(v.Zones))
	for _, z := range v.Zones {
		locs := make([]map[string]any, 0, len(z.Locations))
		for _, l := range z.Locations {
			var stockG int64
			stocks := make([]map[string]any, 0, len(l.Stocks))
			for _, st := range l.Stocks {
				stockG += st.WeightG
				stocks = append(stocks, map[string]any{"id": st.ID, "number": st.Number, "product_name": st.Type.Name, "weight_g": st.WeightG,
					"expires_on": httpx.FormatDate(st.ExpiresOn), "days_to_expiry": st.DaysToExpiry, "status": StockStatus(&st)})
			}
			locs = append(locs, map[string]any{"id": l.ID, "code": l.Code, "capacity_weight_g": l.CapacityG, "stock_weight_g": stockG, "stocks": stocks})
		}
		zones = append(zones, map[string]any{"name": z.Name, "location_count": len(z.Locations), "stock_weight_g": z.StockG, "locations": locs})
	}
	d := toWarehouseDTO(&v.Warehouse)
	return httpx.JSON(w, http.StatusOK, struct {
		warehouseDTO
		Zones []map[string]any `json:"zones"`
	}{d, zones})
}

// ---------------------------------------------------------------------------------------------
// Penerimaan
// ---------------------------------------------------------------------------------------------

type receiveReq struct {
	SlaughterBatchID string   `json:"slaughter_batch_id"`
	ProductTypeID    string   `json:"product_type_id"`
	LocationID       *string  `json:"location_id"`
	ReceivedOn       string   `json:"received_on"`
	RecordingMode    string   `json:"recording_mode"`
	Note             string   `json:"note"`
	CarcassIDs       []string `json:"carcass_ids"`
}

func deptr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) ReceiveCarcasses(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req receiveReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.ReceiveCarcasses(r.Context(), p, ReceiveInput{BatchID: req.SlaughterBatchID, ProductTypeID: req.ProductTypeID, LocationID: deptr(req.LocationID),
		ReceivedOn: req.ReceivedOn, Mode: req.RecordingMode, Note: req.Note, CarcassIDs: req.CarcassIDs})
	if err != nil {
		return err
	}
	stocks := make([]map[string]any, 0, len(res.Stocks))
	for _, s := range res.Stocks {
		stocks = append(stocks, map[string]any{"id": s.ID, "number": s.Number, "weight_g": s.WeightG, "expires_on": httpx.FormatDate(s.ExpiresOn)})
	}
	return reply(w, http.StatusCreated, map[string]any{"carcass_count": res.CarcassCount, "total_weight_g": res.TotalG, "location": loc(res.Location), "product_stocks": stocks}, res.Warnings)
}

type manualReq struct {
	ProductTypeID string  `json:"product_type_id"`
	Qty           decimal `json:"qty"`
	WeightG       int64   `json:"weight_g"`
	ReceivedOn    string  `json:"received_on"`
	ExpiresOn     *string `json:"expires_on"`
	LocationID    *string `json:"location_id"`
	CostPerKg     *int64  `json:"cost_per_kg_price"`
	Note          string  `json:"note"`
}

func (h *Handler) ReceiveManual(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req manualReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, warns, err := h.svc.ReceiveManual(r.Context(), p, ManualInput{ProductTypeID: req.ProductTypeID, Qty: string(req.Qty), WeightG: req.WeightG,
		ReceivedOn: req.ReceivedOn, ExpiresOn: deptr(req.ExpiresOn), LocationID: deptr(req.LocationID), CostPerKg: req.CostPerKg, Note: req.Note})
	if err != nil {
		return err
	}
	return reply(w, http.StatusCreated, toStockDetail(p, d), warns)
}

// ---------------------------------------------------------------------------------------------
// Stok produk
// ---------------------------------------------------------------------------------------------

func stockBase(ps *ProductStock, status string) map[string]any {
	return map[string]any{
		"id": ps.ID, "number": ps.Number,
		"product_type": productTypeDTO{ID: ps.Type.ID, Code: ps.Type.Code, Name: ps.Type.Name, CategoryName: ps.Type.CategoryName},
		"status":       status, "qty": ps.Qty, "unit": ps.Type.Unit, "weight_g": ps.WeightG, "location": loc(ps.Location),
		"received_on": httpx.FormatDate(ps.ReceivedOn), "expires_on": httpx.FormatDate(ps.ExpiresOn),
		"days_to_expiry": ps.DaysToExpiry, "age_days": ps.AgeDays,
	}
}

func (h *Handler) ListStocks(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	qv := r.URL.Query()
	res, err := h.svc.ListStocks(r.Context(), p, ListStocksQuery{Condition: qv.Get("condition"), Sort: lq.Sort, Q: lq.Q,
		ProductType: qv.Get("product_type_id"), Warehouse: qv.Get("warehouse_id"), Limit: lq.Limit, Offset: off})
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, stockBase(&res.Items[i], StockStatus(&res.Items[i])))
	}
	sum := map[string]any{"stock_count": res.Summary.StockCount, "total_qty": res.Summary.TotalQty, "total_weight_g": res.Summary.TotalG}
	if res.WithAging {
		names := [4]string{"d0_7", "d8_30", "d31_90", "d90_plus"}
		aging := make([]map[string]any, 0, 4)
		for i, n := range names {
			aging = append(aging, map[string]any{"bucket": n, "weight_g": res.Summary.Aging[i].WeightG, "stock_count": res.Summary.Aging[i].Count})
		}
		sum["aging"] = aging
	}
	return httpx.List(w, out, pageOf(res.Total, off, len(res.Items)), sum)
}

func movementDTO(m *Movement) map[string]any {
	return map[string]any{"id": m.ID, "type": m.Type, "occurred_at": stamp(m.OccurredAt), "qty_delta": m.QtyDelta, "weight_delta_g": m.WeightDeltaG,
		"balance_qty": m.BalanceQty, "balance_weight_g": m.BalanceG, "from_location": loc(m.From), "to_location": loc(m.To),
		"actor_name": m.ActorName, "note": strPtr(m.Note)}
}

func toStockDetail(p *auth.Principal, d *StockDetail) map[string]any {
	out := stockBase(&d.ProductStock, d.Status)
	out["initial_weight_g"] = d.InitialG
	out["fefo_rank"] = d.FefoRank
	out["production_date"] = datePtr(d.ProductionOn)
	out["note"] = strPtr(d.Note)
	out["slaughter_batch"] = numRef(d.Batch)
	src := make([]map[string]any, 0, len(d.Sources))
	for _, c := range d.Sources {
		src = append(src, map[string]any{"id": c.ID, "number": c.Number, "eartag": c.Eartag, "slaughter_date": httpx.FormatDate(c.SlaughterDate),
			"supplier_name": strPtr(c.SupplierName), "carcass_weight_g": c.CarcassWeightG})
	}
	out["source_carcasses"] = src
	mv := make([]map[string]any, 0, len(d.Recent))
	for i := range d.Recent {
		mv = append(mv, movementDTO(&d.Recent[i]))
	}
	out["recent_movements"] = mv
	sh := make([]map[string]any, 0, len(d.Shipments))
	for _, s := range d.Shipments {
		sh = append(sh, map[string]any{"id": s.ID, "number": s.Number, "shipped_on": httpx.FormatDate(s.ShippedOn), "weight_g": s.WeightG})
	}
	out["shipments"] = sh
	out["version"] = d.Version
	out["allowed_actions"] = actions(StockActions(p, &d.ProductStock))
	if CanSeeStockCost(p) { // 💰: tanpa izin kedua field dihilangkan; dengan izin tetapi HPP kosong = null / 0
		out["cost_per_kg_price"] = d.CostPerKg
		var val int64
		if d.CostPerKg != nil {
			val = (d.WeightG*(*d.CostPerKg) + 500) / 1000
		}
		out["stock_value_amount"] = val
	}
	return out
}

func (h *Handler) GetStock(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	d, err := h.svc.GetStock(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toStockDetail(p, d))
}

func (h *Handler) ListMovements(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.ListMovements(r.Context(), p, r.PathValue("id"), lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(items))
	for i := range items {
		out = append(out, movementDTO(&items[i]))
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), nil)
}

type moveReq struct {
	ToLocationID string `json:"to_location_id"`
	Note         string `json:"note"`
}

func (h *Handler) MoveStock(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req moveReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, warns, err := h.svc.MoveStock(r.Context(), p, r.PathValue("id"), req.ToLocationID, req.Note)
	if err != nil {
		return err
	}
	return reply(w, http.StatusOK, toStockDetail(p, d), warns)
}

type adjustReq struct {
	Direction    string  `json:"direction"`
	QtyDelta     decimal `json:"qty_delta"`
	WeightDeltaG int64   `json:"weight_delta_g"`
	Date         string  `json:"date"`
	Reason       string  `json:"reason"`
}

func (h *Handler) AdjustStock(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req adjustReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	d, err := h.svc.AdjustStock(r.Context(), p, r.PathValue("id"), AdjustInput{Direction: req.Direction, QtyDelta: string(req.QtyDelta),
		WeightDeltaG: req.WeightDeltaG, Date: req.Date, Reason: req.Reason})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toStockDetail(p, d))
}

type processReq struct {
	ProcessedOn  string `json:"processed_on"`
	InputWeightG int64  `json:"input_weight_g"`
	Note         string `json:"note"`
	Outputs      []struct {
		ProductTypeID string  `json:"product_type_id"`
		Qty           decimal `json:"qty"`
		WeightG       int64   `json:"weight_g"`
		LocationID    *string `json:"location_id"`
	} `json:"outputs"`
}

func (h *Handler) ProcessStock(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req processReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := ProcessInput{ProcessedOn: req.ProcessedOn, InputWeightG: req.InputWeightG, Note: req.Note}
	for _, o := range req.Outputs {
		in.Outputs = append(in.Outputs, ProcessOutput{ProductTypeID: o.ProductTypeID, Qty: string(o.Qty), WeightG: o.WeightG, LocationID: deptr(o.LocationID)})
	}
	res, err := h.svc.ProcessStock(r.Context(), p, r.PathValue("id"), in)
	if err != nil {
		return err
	}
	outs := make([]map[string]any, 0, len(res.Outputs))
	for i := range res.Outputs {
		o := &res.Outputs[i]
		outs = append(outs, map[string]any{"id": o.ID, "number": o.Number, "product_name": o.Type.Name, "qty": o.Qty, "unit": o.Type.Unit,
			"weight_g": o.WeightG, "expires_on": httpx.FormatDate(o.ExpiresOn), "location": loc(o.Location)})
	}
	return reply(w, http.StatusCreated, map[string]any{
		"source":         map[string]any{"id": res.Source.ID, "number": res.Source.Number, "status": res.SourceStatus, "qty": res.Source.Qty, "weight_g": res.Source.WeightG},
		"input_weight_g": res.InputG, "output_weight_g": res.OutputG, "shrinkage_weight_g": res.ShrinkageG, "yield_percent": res.YieldPercent,
		"outputs": outs}, res.Warnings)
}

// ---------------------------------------------------------------------------------------------
// Lookup
// ---------------------------------------------------------------------------------------------

type lookupItem struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Sublabel string         `json:"sublabel"`
	Disabled bool           `json:"disabled"`
	Meta     map[string]any `json:"meta"`
}

func sexLabel(s string) string {
	switch s {
	case "male":
		return "Jantan"
	case "female":
		return "Betina"
	}
	return s
}

func (h *Handler) SlaughterCandidates(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	qv := r.URL.Query()
	res, err := h.svc.SlaughterCandidates(r.Context(), p, lq.Q, qv.Get("pen_id"), qv.Get("reason") == ReasonSick, lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]lookupItem, 0, len(res.Items))
	for _, l := range res.Items {
		sub := fmt.Sprintf("%s · %s · %s · %s", sexLabel(l.Sex), l.BreedName, l.PenName, l.BlockName)
		out = append(out, lookupItem{ID: l.ID, Label: l.Eartag, Sublabel: sub,
			Meta: map[string]any{"last_weight_g": l.LastWeightG, "pen_id": l.PenID, "block_id": l.BlockID}})
	}
	return httpx.List(w, out, pageOf(res.Total, off, len(res.Items)), map[string]int{"available_total": res.AvailableTotal})
}

func (h *Handler) LookupReceivableBatches(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.LookupReceivableBatches(r.Context(), p, lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]lookupItem, 0, len(items))
	for _, b := range items {
		out = append(out, lookupItem{ID: b.ID, Label: b.Number, Sublabel: fmt.Sprintf("%d karkas · potong %s", b.CarcassCount, ShortDate(b.SlaughterDate)),
			Meta: map[string]any{"slaughter_date": httpx.FormatDate(b.SlaughterDate), "carcass_count": b.CarcassCount, "total_weight_g": b.TotalWeightG}})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), nil)
}

var warehouseTypeLabel = map[string]string{"cold_storage": "Cold Storage", "chiller": "Chiller", "freezer": "Freezer"}

func (h *Handler) LookupWarehouses(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.LookupWarehouses(r.Context(), p, r.URL.Query().Get("type"), lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]lookupItem, 0, len(items))
	for _, x := range items {
		out = append(out, lookupItem{ID: x.ID, Label: x.Name, Sublabel: fmt.Sprintf("%s · %s · %d lokasi", x.Code, warehouseTypeLabel[x.Type], x.LocationCount),
			Meta: map[string]any{"code": x.Code, "type": x.Type, "location_count": x.LocationCount}})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), nil)
}

func (h *Handler) LookupLocations(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	qv := r.URL.Query()
	items, total, err := h.svc.LookupLocations(r.Context(), p, qv.Get("warehouse_id"), qv.Get("exclude_location_id"), lq.Q, lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]lookupItem, 0, len(items))
	for _, x := range items {
		out = append(out, lookupItem{ID: x.ID, Label: x.Code, Sublabel: x.WarehouseName,
			Meta: map[string]any{"warehouse_id": x.WarehouseID, "zone_name": x.ZoneName, "stock_weight_g": x.StockG, "capacity_weight_g": x.Cap}})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), nil)
}

func (h *Handler) LookupProductTypes(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lq, err := httpx.ParseList(r, h.svc.now())
	if err != nil {
		return err
	}
	off, err := parseOffset(lq)
	if err != nil {
		return err
	}
	items, total, err := h.svc.LookupProductTypes(r.Context(), p, lq.Q, r.URL.Query().Get("category"), lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]lookupItem, 0, len(items))
	for _, x := range items {
		out = append(out, lookupItem{ID: x.ID, Label: x.Name, Sublabel: x.Code + " · " + x.CategoryName,
			Meta: map[string]any{"code": x.Code, "category_name": x.CategoryName, "unit": x.Unit, "shelf_life_days": x.ShelfLifeDays, "is_default_carcass_product": x.IsDefaultCarcassProduct}})
	}
	return httpx.List(w, out, pageOf(total, off, len(items)), nil)
}

var _ = strconv.Itoa
