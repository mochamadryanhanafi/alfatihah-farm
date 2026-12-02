package kandang

import (
	"context"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// BlockView adalah blok beserta populasi (dari modul Ternak).
type BlockView struct {
	ID, Name, Code string
	Pen            PenRef
	IsQuarantine   bool
	Capacity       int
	Population     int
	Remaining      int
	FillState      string
	Stats          Stats
	UpdatedAt      time.Time // hanya detail
	Preview        []AnimalPreview
	Events         []BlockEvent
}

// BlockEvent adalah satu kejadian masuk/keluar blok (dari riwayat mutasi).
type BlockEvent struct {
	LivestockID, Eartag, Direction string
	FromPen                        *PenRef
	FromBlock                      *BlockRef
	ToPen                          *PenRef
	ToBlock                        *BlockRef
	Date                           time.Time
	ActorName                      string
	TransferID                     string
}

// PenView adalah kandang beserta agregat.
type PenView struct {
	ID, Name, Code   string
	FarmName         string // hanya detail
	Capacity         int
	Population       int
	UtilizationPct   float64
	BlockCount       int
	FilledBlockCount int
	AvgWeightG       *int64
	TotalWeightG     int64
	SickCount        int
	QuarantinedCount int
	UnassignedCount  int
	Blocks           []BlockView
}

// PenSummary adalah ringkasan seluruh farm (AFMS-201).
type PenSummary struct {
	PenCount, BlockCount, Capacity, Population int
	UtilizationPct                             float64
	EmptyBlockCount, EmptyBlockCapacity        int
}

// loadMaster membaca kandang & blok aktif milik farm beserta populasi dari modul Ternak.
func (s *Service) loadMaster(ctx context.Context, farmID string) (pens []PenView, blocks []BlockView, err error) {
	prow, err := s.q(ctx).Query(ctx, `SELECT id, name, code FROM pens WHERE farm_id = $1 AND is_active ORDER BY name, code`, farmID)
	if err != nil {
		return nil, nil, internal(err)
	}
	for prow.Next() {
		var p PenView
		if err := prow.Scan(&p.ID, &p.Name, &p.Code); err != nil {
			prow.Close()
			return nil, nil, internal(err)
		}
		pens = append(pens, p)
	}
	prow.Close()
	if err := prow.Err(); err != nil {
		return nil, nil, internal(err)
	}
	brow, err := s.q(ctx).Query(ctx, `SELECT b.id, b.name, b.code, p.id, p.name, p.code, b.is_quarantine, b.capacity, b.updated_at
		FROM blocks b JOIN pens p ON p.id = b.pen_id AND p.is_active
		WHERE b.farm_id = $1 AND b.is_active ORDER BY p.code, b.name`, farmID)
	if err != nil {
		return nil, nil, internal(err)
	}
	for brow.Next() {
		var b BlockView
		if err := brow.Scan(&b.ID, &b.Name, &b.Code, &b.Pen.ID, &b.Pen.Name, &b.Pen.Code, &b.IsQuarantine, &b.Capacity, &b.UpdatedAt); err != nil {
			brow.Close()
			return nil, nil, internal(err)
		}
		blocks = append(blocks, b)
	}
	brow.Close()
	if err := brow.Err(); err != nil {
		return nil, nil, internal(err)
	}

	penStats, err := s.ls.PenStats(ctx, farmID)
	if err != nil {
		return nil, nil, internal(err)
	}
	blockStats, err := s.ls.BlockStats(ctx, farmID, "")
	if err != nil {
		return nil, nil, internal(err)
	}
	byPen := map[string][]BlockView{}
	for i := range blocks {
		b := &blocks[i]
		b.Stats = blockStats[b.ID]
		b.Population = b.Stats.Population
		b.Remaining = remaining(b.Population, b.Capacity)
		b.FillState = fillState(b.Population, b.Capacity)
		byPen[b.Pen.ID] = append(byPen[b.Pen.ID], *b)
	}
	for i := range pens {
		p := &pens[i]
		st := penStats[p.ID]
		p.Population = st.Population
		p.AvgWeightG, p.TotalWeightG = st.AvgWeightG, st.TotalWeightG
		p.SickCount, p.QuarantinedCount, p.UnassignedCount = st.Sick, st.Quarantined, st.Unassigned
		p.Blocks = byPen[p.ID]
		sort.Slice(p.Blocks, func(a, b int) bool { return p.Blocks[a].Name < p.Blocks[b].Name })
		p.BlockCount = len(p.Blocks)
		for _, b := range p.Blocks {
			p.Capacity += b.Capacity
			if b.Population > 0 {
				p.FilledBlockCount++
			}
		}
		p.UtilizationPct = pct1(p.Population, p.Capacity)
	}
	return pens, blocks, nil
}

// ListPens — GET /v1/pens (AFMS-201). Ringkasan mencakup seluruh farm dan tidak ikut q.
func (s *Service) ListPens(ctx context.Context, p *auth.Principal, lp ListParams) ([]PenView, PenSummary, httpPage, error) {
	pens, blocks, err := s.loadMaster(ctx, p.FarmID)
	if err != nil {
		return nil, PenSummary{}, httpPage{}, err
	}
	var sum PenSummary
	sum.PenCount, sum.BlockCount = len(pens), len(blocks)
	for _, pn := range pens {
		sum.Capacity += pn.Capacity
		sum.Population += pn.Population
	}
	for _, b := range blocks {
		if b.Population == 0 {
			sum.EmptyBlockCount++
			sum.EmptyBlockCapacity += b.Capacity
		}
	}
	sum.UtilizationPct = pct1(sum.Population, sum.Capacity)

	var out []PenView
	for _, pn := range pens {
		if lp.Q != "" && !strings.Contains(strings.ToLower(pn.Name), strings.ToLower(lp.Q)) &&
			!strings.Contains(strings.ToLower(pn.Code), strings.ToLower(lp.Q)) {
			continue
		}
		out = append(out, pn)
	}
	desc := strings.HasPrefix(lp.Sort, "-")
	key := strings.TrimPrefix(lp.Sort, "-")
	var less func(a, b PenView) bool
	switch key {
	case "", "name":
		less = func(a, b PenView) bool { return a.Name < b.Name }
	case "code":
		less = func(a, b PenView) bool { return a.Code < b.Code }
	case "population":
		less = func(a, b PenView) bool { return a.Population < b.Population }
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			return less(out[j], out[i])
		}
		return less(out[i], out[j])
	})
	page, out := slicePage(out, lp)
	for i := range out {
		out[i].Blocks = nil // daftar tanpa blok
	}
	return out, sum, page, nil
}

// GetPen — GET /v1/pens/{id} (AFMS-202).
func (s *Service) GetPen(ctx context.Context, p *auth.Principal, penID string) (*PenView, error) {
	if !validID(penID) {
		return nil, apperr.NotFound()
	}
	pens, _, err := s.loadMaster(ctx, p.FarmID)
	if err != nil {
		return nil, err
	}
	for i := range pens {
		if pens[i].ID == penID {
			pv := pens[i]
			if err := s.q(ctx).QueryRow(ctx, `SELECT name FROM farms WHERE id = $1`, p.FarmID).Scan(&pv.FarmName); err != nil {
				return nil, internal(err)
			}
			return &pv, nil
		}
	}
	return nil, apperr.NotFound()
}

// ListBlocks — GET /v1/blocks (AFMS-201 tampilan Blok kosong; hasil Scan QR via ?code=).
func (s *Service) ListBlocks(ctx context.Context, p *auth.Principal, lp ListParams) ([]BlockView, BlockSummary, httpPage, error) {
	_, blocks, err := s.loadMaster(ctx, p.FarmID)
	if err != nil {
		return nil, BlockSummary{}, httpPage{}, err
	}
	sum := BlockSummary{BlockCount: len(blocks)}
	for _, b := range blocks {
		if b.Population == 0 {
			sum.EmptyBlockCount++
			sum.EmptyBlockCapacity += b.Capacity
		}
	}
	var out []BlockView
	for _, b := range blocks {
		switch {
		case lp.PenID != "" && b.Pen.ID != lp.PenID:
		case lp.IsEmpty != nil && *lp.IsEmpty && b.Population != 0:
		case lp.IsEmpty != nil && !*lp.IsEmpty && b.Population == 0:
		case lp.Code != "" && b.Code != lp.Code:
		default:
			out = append(out, b)
		}
	}
	page, out := slicePage(out, lp)
	return out, sum, page, nil
}

// BlockSummary adalah ringkasan seluruh farm untuk daftar blok.
type BlockSummary struct{ BlockCount, EmptyBlockCount, EmptyBlockCapacity int }

// GetBlock — GET /v1/blocks/{id} (AFMS-203).
func (s *Service) GetBlock(ctx context.Context, p *auth.Principal, blockID string) (*BlockView, error) {
	if !validID(blockID) {
		return nil, apperr.NotFound()
	}
	br, err := s.blockByID(ctx, p.FarmID, blockID, false)
	if err != nil {
		return nil, err
	}
	if br == nil {
		return nil, apperr.NotFound()
	}
	var capUpdated time.Time
	if err := s.q(ctx).QueryRow(ctx, `SELECT updated_at FROM blocks WHERE id = $1`, blockID).Scan(&capUpdated); err != nil {
		return nil, internal(err)
	}
	stats, err := s.ls.BlockStats(ctx, p.FarmID, br.Pen.ID)
	if err != nil {
		return nil, internal(err)
	}
	st := stats[blockID]
	b := &BlockView{ID: br.ID, Name: br.Name, Code: br.Code, Pen: br.Pen, IsQuarantine: br.IsQuarantine, Capacity: br.Capacity,
		Population: st.Population, Stats: st, UpdatedAt: capUpdated}
	b.Remaining = remaining(b.Population, b.Capacity)
	b.FillState = fillState(b.Population, b.Capacity)
	if st.UpdatedAt != nil && st.UpdatedAt.After(b.UpdatedAt) {
		b.UpdatedAt = *st.UpdatedAt
	}
	if st.Population > 0 {
		if b.Preview, err = s.ls.BlockPreview(ctx, p.FarmID, blockID, 5); err != nil {
			return nil, internal(err)
		}
	}
	if b.Events, err = s.blockEvents(ctx, p.FarmID, blockID, 5); err != nil {
		return nil, err
	}
	if len(b.Events) > 0 {
		var last time.Time
		if err := s.q(ctx).QueryRow(ctx, `SELECT max(t.created_at) FROM transfers t JOIN transfer_items i ON i.transfer_id = t.id
			WHERE t.farm_id = $1 AND (i.to_block_id = $2 OR i.from_block_id = $2)`, p.FarmID, blockID).Scan(&last); err == nil && last.After(b.UpdatedAt) {
			b.UpdatedAt = last
		}
	}
	return b, nil
}

// blockEvents membaca kejadian terakhir blok dari riwayat mutasi (butir mutasi yang menyentuh blok itu).
func (s *Service) blockEvents(ctx context.Context, farmID, blockID string, limit int) ([]BlockEvent, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT i.livestock_id, i.eartag, CASE WHEN i.to_block_id = $2 THEN 'in' ELSE 'out' END,
		       i.from_pen_id, i.from_block_id, i.to_pen_id, i.to_block_id, t.date, coalesce(u.display_name, ''), t.id
		FROM transfer_items i JOIN transfers t ON t.id = i.transfer_id
		LEFT JOIN users u ON u.id = t.created_by
		WHERE i.farm_id = $1 AND (i.to_block_id = $2 OR i.from_block_id = $2)
		ORDER BY t.date DESC, t.created_at DESC, i.eartag LIMIT $3`, farmID, blockID, limit)
	if err != nil {
		return nil, internal(err)
	}
	type raw struct {
		e                                BlockEvent
		fromPen, fromBlock, toPen, toBlk *string
	}
	var raws []raw
	for rows.Next() {
		var r raw
		if err := rows.Scan(&r.e.LivestockID, &r.e.Eartag, &r.e.Direction, &r.fromPen, &r.fromBlock, &r.toPen, &r.toBlk, &r.e.Date, &r.e.ActorName, &r.e.TransferID); err != nil {
			rows.Close()
			return nil, internal(err)
		}
		raws = append(raws, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, internal(err)
	}
	var ids, pids []string
	for _, r := range raws {
		for _, x := range []*string{r.fromBlock, r.toBlk} {
			if x != nil {
				ids = append(ids, *x)
			}
		}
		for _, x := range []*string{r.fromPen, r.toPen} {
			if x != nil {
				pids = append(pids, *x)
			}
		}
	}
	bm, err := s.blockRefs(ctx, farmID, ids...)
	if err != nil {
		return nil, err
	}
	pm, err := s.penRefs(ctx, farmID, pids...)
	if err != nil {
		return nil, err
	}
	out := make([]BlockEvent, 0, len(raws))
	for _, r := range raws {
		e := r.e
		if r.fromPen != nil {
			if v, ok := pm[*r.fromPen]; ok {
				e.FromPen = &v
			}
		}
		if r.fromBlock != nil {
			if v, ok := bm[*r.fromBlock]; ok {
				e.FromBlock = &v
			}
		}
		if r.toPen != nil {
			if v, ok := pm[*r.toPen]; ok {
				e.ToPen = &v
			}
		}
		if r.toBlk != nil {
			if v, ok := bm[*r.toBlk]; ok {
				e.ToBlock = &v
			}
		}
		out = append(out, e)
	}
	return out, nil
}
