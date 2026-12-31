package kandang

import (
	"net/http"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

type blockDTO struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	Pen          penRefDTO `json:"pen"`
	IsQuarantine bool      `json:"is_quarantine"`
	Capacity     int       `json:"capacity"`
	Population   int       `json:"population"`
	Remaining    int       `json:"remaining"`
	FillState    string    `json:"fill_state"`
	TotalWeightG int64     `json:"total_weight_g"`
	SickCount    int       `json:"sick_count"`
}

func toBlockDTO(b BlockView) blockDTO {
	return blockDTO{ID: b.ID, Name: b.Name, Code: b.Code, Pen: penRef(b.Pen), IsQuarantine: b.IsQuarantine, Capacity: b.Capacity,
		Population: b.Population, Remaining: b.Remaining, FillState: b.FillState, TotalWeightG: b.Stats.TotalWeightG, SickCount: b.Stats.Sick}
}

type previewDTO struct {
	ID           string `json:"id"`
	Eartag       string `json:"eartag"`
	Sex          string `json:"sex"`
	Breed        string `json:"breed"`
	WeightG      *int64 `json:"weight_g"`
	HealthStatus string `json:"health_status"`
}

type locDTO struct {
	Pen   *penRefDTO `json:"pen"`
	Block *penRefDTO `json:"block"`
}

type eventDTO struct {
	LivestockID string `json:"livestock_id"`
	Eartag      string `json:"eartag"`
	Direction   string `json:"direction"`
	From        locDTO `json:"from"`
	To          locDTO `json:"to"`
	Date        string `json:"date"`
	ActorName   string `json:"actor_name"`
	TransferID  string `json:"transfer_id"`
}

type blockDetailDTO struct {
	blockDTO
	WeighedCount     int          `json:"weighed_count"`
	MaleCount        int          `json:"male_count"`
	FemaleCount      int          `json:"female_count"`
	QuarantinedCount int          `json:"quarantined_count"`
	AvgWeightG       *int64       `json:"avg_weight_g"`
	MaxWeightG       *int64       `json:"max_weight_g"`
	MinWeightG       *int64       `json:"min_weight_g"`
	LastWeighingDate *string      `json:"last_weighing_date"`
	UpdatedAt        string       `json:"updated_at"`
	QRPayload        string       `json:"qr_payload"`
	LivestockPreview []previewDTO `json:"livestock_preview"`
	RecentEvents     []eventDTO   `json:"recent_events"`
	AllowedActions   []string     `json:"allowed_actions"`
}

type penDTO struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Code             string      `json:"code"`
	FarmName         *string     `json:"farm_name,omitempty"`
	Capacity         int         `json:"capacity"`
	Population       int         `json:"population"`
	UtilizationPct   float64     `json:"utilization_pct"`
	BlockCount       int         `json:"block_count"`
	FilledBlockCount int         `json:"filled_block_count"`
	AvgWeightG       *int64      `json:"avg_weight_g"`
	TotalWeightG     *int64      `json:"total_weight_g,omitempty"`
	SickCount        int         `json:"sick_count"`
	QuarantinedCount *int        `json:"quarantined_count,omitempty"`
	UnassignedCount  *int        `json:"unassigned_count,omitempty"`
	Blocks           *[]blockDTO `json:"blocks,omitempty"` // nil = daftar kandang; di detail selalu dikirim, walau kosong
	AllowedActions   []string    `json:"allowed_actions"`
}

func penActions(p *auth.Principal) []string {
	if p.Can(PermHandoverManage) {
		return []string{"create_handover"}
	}
	return []string{}
}

func toPenDTO(p *auth.Principal, v PenView, detail bool) penDTO {
	d := penDTO{ID: v.ID, Name: v.Name, Code: v.Code, Capacity: v.Capacity, Population: v.Population, UtilizationPct: v.UtilizationPct,
		BlockCount: v.BlockCount, FilledBlockCount: v.FilledBlockCount, AvgWeightG: v.AvgWeightG, SickCount: v.SickCount, AllowedActions: penActions(p)}
	if detail {
		d.FarmName = &v.FarmName
		d.TotalWeightG, d.QuarantinedCount, d.UnassignedCount = &v.TotalWeightG, &v.QuarantinedCount, &v.UnassignedCount
		blocks := make([]blockDTO, 0, len(v.Blocks))
		for _, b := range v.Blocks {
			blocks = append(blocks, toBlockDTO(b))
		}
		d.Blocks = &blocks
	}
	return d
}

// ListPens — GET /v1/pens
func (h *Handler) ListPens(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListPens(r.Context(), p, lp)
	if err != nil {
		return err
	}
	out := make([]penDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toPenDTO(p, it, false))
	}
	return listResp(w, out, page, map[string]any{"pen_count": sum.PenCount, "block_count": sum.BlockCount, "capacity": sum.Capacity,
		"population": sum.Population, "utilization_pct": sum.UtilizationPct, "utilization_warning_pct": UtilizationWarningPct,
		"empty_block_count": sum.EmptyBlockCount, "empty_block_capacity": sum.EmptyBlockCapacity})
}

// GetPen — GET /v1/pens/{id}
func (h *Handler) GetPen(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	v, err := h.svc.GetPen(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPenDTO(p, *v, true))
}

// ListBlocks — GET /v1/blocks
func (h *Handler) ListBlocks(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lp, err := h.parseParams(r, "", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListBlocks(r.Context(), p, lp)
	if err != nil {
		return err
	}
	out := make([]blockDTO, 0, len(items))
	for _, b := range items {
		out = append(out, toBlockDTO(b))
	}
	return listResp(w, out, page, map[string]any{"block_count": sum.BlockCount, "empty_block_count": sum.EmptyBlockCount,
		"empty_block_capacity": sum.EmptyBlockCapacity})
}

// GetBlock — GET /v1/blocks/{id}
func (h *Handler) GetBlock(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	b, err := h.svc.GetBlock(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	d := blockDetailDTO{blockDTO: toBlockDTO(*b), WeighedCount: b.Stats.Weighed, MaleCount: b.Stats.Male, FemaleCount: b.Stats.Female,
		QuarantinedCount: b.Stats.Quarantined, AvgWeightG: b.Stats.AvgWeightG, MaxWeightG: b.Stats.MaxWeightG, MinWeightG: b.Stats.MinWeightG,
		LastWeighingDate: datePtr(b.Stats.LastWeighingDate), UpdatedAt: stamp(b.UpdatedAt), QRPayload: b.Code,
		LivestockPreview: make([]previewDTO, 0, len(b.Preview)), RecentEvents: make([]eventDTO, 0, len(b.Events)), AllowedActions: []string{}}
	for _, a := range b.Preview {
		d.LivestockPreview = append(d.LivestockPreview, previewDTO{ID: a.ID, Eartag: a.Eartag, Sex: a.Sex, Breed: a.Breed, WeightG: a.WeightG, HealthStatus: a.HealthStatus})
	}
	for _, e := range b.Events {
		d.RecentEvents = append(d.RecentEvents, eventDTO{LivestockID: e.LivestockID, Eartag: e.Eartag, Direction: e.Direction,
			From: locDTO{Pen: penRefPtr(e.FromPen), Block: penRefPtr(e.FromBlock)}, To: locDTO{Pen: penRefPtr(e.ToPen), Block: penRefPtr(e.ToBlock)},
			Date: dateStr(e.Date), ActorName: e.ActorName, TransferID: e.TransferID})
	}
	if p.Can(PermHealthManage) && b.Population > 0 {
		d.AllowedActions = append(d.AllowedActions, "record_health")
	}
	if p.Can(PermHandoverManage) {
		d.AllowedActions = append(d.AllowedActions, "create_handover")
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// --- lookup ---------------------------------------------------------------------------------

type lookupDTO struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Sublabel *string        `json:"sublabel"`
	Disabled bool           `json:"disabled"`
	Meta     map[string]any `json:"meta,omitempty"`
}

func (h *Handler) lookup(w http.ResponseWriter, r *http.Request, fn func(*Service, *http.Request, ListParams) ([]LookupRow, httpx.Page, error)) error {
	lp, err := h.parseParams(r, "", 0)
	if err != nil {
		return err
	}
	rows, page, err := fn(h.svc, r, lp)
	if err != nil {
		return err
	}
	out := make([]lookupDTO, 0, len(rows))
	for _, x := range rows {
		out = append(out, lookupDTO{ID: x.ID, Label: x.Label, Sublabel: x.Sublabel, Disabled: x.Disabled, Meta: x.Meta})
	}
	return listResp(w, out, page, nil)
}

func (h *Handler) LookupPens(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupPens(r.Context(), principal(r), lp)
	})
}

func (h *Handler) LookupBlocks(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupBlocks(r.Context(), principal(r), lp)
	})
}

func (h *Handler) LookupStockItems(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupStockItems(r.Context(), principal(r), lp)
	})
}

func (h *Handler) LookupStockCategories(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupStockCategories(r.Context(), principal(r), lp)
	})
}

func (h *Handler) LookupSuppliers(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupSuppliers(r.Context(), principal(r), lp)
	})
}

func (h *Handler) LookupShifts(w http.ResponseWriter, r *http.Request) error {
	return h.lookup(w, r, func(s *Service, r *http.Request, lp ListParams) ([]LookupRow, httpx.Page, error) {
		return s.LookupShifts(r.Context(), principal(r), lp)
	})
}
