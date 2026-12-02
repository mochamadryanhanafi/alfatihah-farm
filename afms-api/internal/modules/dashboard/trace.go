package dashboard

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Jenis akar trace (trace_type, segmen path).
const (
	RootLivestock = "livestock"
	RootCarcass   = "carcass"
	RootLot       = "product-lot"
	RootShipment  = "shipment"
	RootBatch     = "slaughter-batch"
)

// maxTraceItems = batas butir per bagian rantai.
const maxTraceItems = 200

// DocRef adalah rujukan dokumen (05 §4.1); id/status dihilangkan bila tak boleh dibuka.
type DocRef struct {
	ID      string `json:"id,omitempty"`
	Number  string `json:"number"`
	Status  string `json:"status,omitempty"`
	CanOpen bool   `json:"can_open"`
}

// TraceRoot adalah titik awal penelusuran.
type TraceRoot struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

// TraceNode adalah satu simpul rantai.
type TraceNode struct {
	Key        string  `json:"key"`
	State      string  `json:"state"`
	Count      int     `json:"count"`
	Title      *string `json:"title"`
	Restricted bool    `json:"restricted"`
}

// TraceLivestockItem — bagian livestock.
type TraceLivestockItem struct {
	ID             string  `json:"id"`
	Eartag         string  `json:"eartag"`
	Sex            string  `json:"sex"`
	BreedName      *string `json:"breed_name"`
	Status         string  `json:"status"`
	Origin         string  `json:"origin"`
	SourceName     *string `json:"source_name"`
	EntryDate      string  `json:"entry_date"`
	InitialWeightG int64   `json:"initial_weight_g"`
	LastWeightG    *int64  `json:"last_weight_g"`
}

// TraceLocation — bagian locations.
type TraceLocation struct {
	LivestockID string  `json:"livestock_id"`
	Eartag      string  `json:"eartag"`
	Pen         *Ref    `json:"pen"`
	Block       *Ref    `json:"block"`
	FromDate    string  `json:"from_date"`
	ToDate      *string `json:"to_date"`
	Transfer    *DocRef `json:"transfer"`
}

// TraceSlaughter — bagian slaughter.
type TraceSlaughter struct {
	LivestockID    string   `json:"livestock_id"`
	Batch          DocRef   `json:"batch"`
	SlaughterDate  string   `json:"slaughter_date"`
	LiveWeightG    *int64   `json:"live_weight_g"`
	CarcassWeightG *int64   `json:"carcass_weight_g"`
	YieldPercent   *float64 `json:"yield_percent"`
}

// TraceCarcass — bagian carcasses.
type TraceCarcass struct {
	ID              string  `json:"id"`
	Number          string  `json:"number"`
	Eartag          string  `json:"eartag"`
	WeightG         int64   `json:"weight_g"`
	Grade           *string `json:"grade"` // skema karkas belum punya grade → selalu null
	Status          string  `json:"status"`
	StorageLocation *string `json:"storage_location"`
}

// TraceLot — bagian lots.
type TraceLot struct {
	ID          string  `json:"id"`
	Number      string  `json:"number"`
	ProductName string  `json:"product_name"`
	WeightG     int64   `json:"weight_g"`
	ExpiresOn   string  `json:"expires_on"`
	Status      string  `json:"status"`
	Warehouse   *string `json:"warehouse"`
	Location    *string `json:"location"`
}

// TraceShipment — bagian shipments.
type TraceShipment struct {
	ID              string  `json:"id"`
	Number          *string `json:"number"`
	DeliveryNote    DocRef  `json:"delivery_note"`
	Status          string  `json:"status"`
	Date            string  `json:"date"`
	DestinationCity *string `json:"destination_city"`
	Customer        *Ref    `json:"customer"`
}

func strp(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// traceIDs adalah himpunan ID hasil penelusuran.
type traceIDs struct{ L, C, S, D []string }

func union(a []string, b ...string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(a)+len(b))
	for _, x := range append(append([]string{}, a...), b...) {
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func (s *Service) idList(ctx context.Context, q db.Querier, sql string, args ...any) ([]string, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var v *string
		if err := rows.Scan(&v); err != nil {
			return nil, apperr.Internal(err)
		}
		if v != nil {
			out = append(out, *v)
		}
	}
	return out, internal(rows.Err())
}

// rootPerm: izin lihat jenis akar (tanpa itu akar tak boleh dibuka → 404, tidak membocorkan keberadaan).
var rootPerm = map[string]string{RootLivestock: "livestock.view", RootCarcass: "carcass.view", RootLot: "inventory.view",
	RootShipment: "shipment.view", RootBatch: "slaughter.view"}

// Trace — GET /v1/traces/{type}/{id}. Izin trace.view diperiksa router; tiap bagian menuntut izin lihat modulnya.
func (s *Service) Trace(ctx context.Context, p *auth.Principal, typ, rootID string) (map[string]any, error) {
	perm, ok := rootPerm[typ]
	if !ok || !id.Valid(rootID) || !p.Can(perm) {
		return nil, apperr.NotFound()
	}
	var out map[string]any
	err := s.db.InReadTx(ctx, func(ctx context.Context) error {
		q := s.db.Q(ctx)
		var err error
		out, err = s.trace(ctx, q, p, typ, rootID)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	return out, nil
}

func (s *Service) trace(ctx context.Context, q db.Querier, p *auth.Principal, typ, rootID string) (map[string]any, error) {
	farm := p.FarmID
	var title string
	var ids traceIDs
	var err error
	closeFromCarcass := func() error { // C → L (ditambahkan ke L yang sudah ada)
		more, err := s.idList(ctx, q, `SELECT livestock_id::text FROM carcasses WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farm, ids.C)
		ids.L = union(ids.L, more...)
		return err
	}
	stocksOf := func() error { // C → S (selain S yang sudah ada)
		more, err := s.idList(ctx, q, `SELECT product_stock_id::text FROM product_stock_carcasses WHERE product_stock_id IN (SELECT id FROM product_stocks WHERE farm_id = $1) AND carcass_id = ANY($2::uuid[])
			UNION SELECT product_stock_id::text FROM carcasses WHERE farm_id = $1 AND id = ANY($2::uuid[]) AND product_stock_id IS NOT NULL`, farm, ids.C)
		ids.S = union(ids.S, more...)
		return err
	}
	deliveries := func() error {
		ids.D, err = s.idList(ctx, q, `SELECT DISTINCT dni.delivery_note_id::text FROM delivery_note_items dni JOIN delivery_notes dn ON dn.id = dni.delivery_note_id
			WHERE dni.farm_id = $1 AND dn.status = 'issued'
			AND (dni.livestock_id = ANY($2::uuid[]) OR dni.carcass_id = ANY($3::uuid[]) OR dni.stock_id = ANY($4::uuid[]))`, farm, ids.L, ids.C, ids.S)
		return err
	}

	switch typ {
	case RootLivestock:
		if err = q.QueryRow(ctx, `SELECT eartag FROM livestock WHERE farm_id = $1 AND id = $2`, farm, rootID).Scan(&title); err != nil {
			return nil, notFoundOr(err)
		}
		ids.L = []string{rootID}
		if ids.C, err = s.idList(ctx, q, `SELECT id::text FROM carcasses WHERE farm_id = $1 AND livestock_id = $2`, farm, rootID); err != nil {
			return nil, err
		}
		if err = stocksOf(); err != nil {
			return nil, err
		}
		if err = deliveries(); err != nil {
			return nil, err
		}
	case RootCarcass:
		if err = q.QueryRow(ctx, `SELECT number FROM carcasses WHERE farm_id = $1 AND id = $2`, farm, rootID).Scan(&title); err != nil {
			return nil, notFoundOr(err)
		}
		ids.C = []string{rootID}
		if err = closeFromCarcass(); err != nil {
			return nil, err
		}
		if err = stocksOf(); err != nil {
			return nil, err
		}
		if err = deliveries(); err != nil {
			return nil, err
		}
	case RootLot:
		if err = q.QueryRow(ctx, `SELECT number FROM product_stocks WHERE farm_id = $1 AND id = $2`, farm, rootID).Scan(&title); err != nil {
			return nil, notFoundOr(err)
		}
		ids.S = []string{rootID}
		if ids.C, err = s.idList(ctx, q, `SELECT psc.carcass_id::text FROM product_stock_carcasses psc JOIN product_stocks ps ON ps.id = psc.product_stock_id
			WHERE ps.farm_id = $1 AND psc.product_stock_id = $2
			UNION SELECT id::text FROM carcasses WHERE farm_id = $1 AND product_stock_id = $2`, farm, rootID); err != nil {
			return nil, err
		}
		if err = closeFromCarcass(); err != nil {
			return nil, err
		}
		if err = deliveries(); err != nil {
			return nil, err
		}
	case RootBatch:
		if err = q.QueryRow(ctx, `SELECT number FROM slaughter_batches WHERE farm_id = $1 AND id = $2`, farm, rootID).Scan(&title); err != nil {
			return nil, notFoundOr(err)
		}
		if ids.L, err = s.idList(ctx, q, `SELECT livestock_id::text FROM slaughter_batch_items WHERE farm_id = $1 AND batch_id = $2 AND active`, farm, rootID); err != nil {
			return nil, err
		}
		if ids.C, err = s.idList(ctx, q, `SELECT id::text FROM carcasses WHERE farm_id = $1 AND slaughter_batch_id = $2`, farm, rootID); err != nil {
			return nil, err
		}
		if err = closeFromCarcass(); err != nil {
			return nil, err
		}
		if err = stocksOf(); err != nil {
			return nil, err
		}
		if err = deliveries(); err != nil {
			return nil, err
		}
	case RootShipment:
		var dnID string
		var num *string
		var sj string
		if err = q.QueryRow(ctx, `SELECT sh.delivery_note_id::text, sh.number, dn.number FROM shipments sh JOIN delivery_notes dn ON dn.id = sh.delivery_note_id
			WHERE sh.farm_id = $1 AND sh.id = $2`, farm, rootID).Scan(&dnID, &num, &sj); err != nil {
			return nil, notFoundOr(err)
		}
		title = sj
		if num != nil {
			title = *num
		}
		ids.D = []string{dnID}
		if ids.L, err = s.idList(ctx, q, `SELECT livestock_id::text FROM delivery_note_items WHERE farm_id = $1 AND delivery_note_id = $2 AND livestock_id IS NOT NULL`, farm, dnID); err != nil {
			return nil, err
		}
		if ids.C, err = s.idList(ctx, q, `SELECT carcass_id::text FROM delivery_note_items WHERE farm_id = $1 AND delivery_note_id = $2 AND carcass_id IS NOT NULL`, farm, dnID); err != nil {
			return nil, err
		}
		if ids.S, err = s.idList(ctx, q, `SELECT stock_id::text FROM delivery_note_items WHERE farm_id = $1 AND delivery_note_id = $2 AND stock_id IS NOT NULL`, farm, dnID); err != nil {
			return nil, err
		}
		// Ke belakang: karkas milik ternak, ternak asal karkas, lalu LOT dari karkas.
		moreC, err2 := s.idList(ctx, q, `SELECT id::text FROM carcasses WHERE farm_id = $1 AND livestock_id = ANY($2::uuid[])`, farm, ids.L)
		if err2 != nil {
			return nil, err2
		}
		ids.C = union(ids.C, moreC...)
		moreL, err2 := s.idList(ctx, q, `SELECT livestock_id::text FROM carcasses WHERE farm_id = $1 AND id = ANY($2::uuid[])`, farm, ids.C)
		if err2 != nil {
			return nil, err2
		}
		ids.L = union(ids.L, moreL...)
		if err = stocksOf(); err != nil {
			return nil, err
		}
	}

	res := &traceResult{}
	if err := s.loadSections(ctx, q, p, &ids, res); err != nil {
		return nil, err
	}
	return res.render(typ, rootID, title), nil
}

func notFoundOr(err error) error {
	if db.IsNoRows(err) {
		return apperr.NotFound()
	}
	return apperr.Internal(err)
}

// traceResult menampung bagian rantai; bagian tanpa izin tetap nil (restricted).
type traceResult struct {
	livestock  []TraceLivestockItem
	locations  []TraceLocation
	slaughter  []TraceSlaughter
	carcasses  []TraceCarcass
	lots       []TraceLot
	shipments  []TraceShipment
	perm       map[string]bool
	truncated  bool
	origins    []string
	customers  []string
	currentLoc string
}

func trim[T any](rows []T, truncated *bool) []T {
	if len(rows) > maxTraceItems {
		*truncated = true
		return rows[:maxTraceItems]
	}
	return rows
}

func (s *Service) loadSections(ctx context.Context, q db.Querier, p *auth.Principal, ids *traceIDs, r *traceResult) error {
	farm := p.FarmID
	today := s.Today()
	r.perm = map[string]bool{
		"livestock": p.Can("livestock.view"), "locations": p.Can("farm.view"), "slaughter": p.Can("slaughter.view"),
		"carcasses": p.Can("carcass.view"), "lots": p.Can("inventory.view"), "shipments": p.Can("shipment.view"),
		"customer": p.Can("shipment.view") && p.Can("customer.view"),
	}
	lim := maxTraceItems + 1

	if r.perm["livestock"] {
		rows, err := q.Query(ctx, `SELECT l.id::text, l.eartag, l.sex, br.name, l.status, l.origin, coalesce(sp.name, pt.name), l.entry_date::text, l.initial_weight_g, l.last_weight_g
			FROM livestock l LEFT JOIN breeds br ON br.id = l.breed_id LEFT JOIN suppliers sp ON sp.id = l.supplier_id LEFT JOIN partners pt ON pt.id = l.partner_id
			WHERE l.farm_id = $1 AND l.id = ANY($2::uuid[]) ORDER BY l.eartag LIMIT $3`, farm, ids.L, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceLivestockItem
			if err := rows.Scan(&it.ID, &it.Eartag, &it.Sex, &it.BreedName, &it.Status, &it.Origin, &it.SourceName, &it.EntryDate, &it.InitialWeightG, &it.LastWeightG); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			r.livestock = append(r.livestock, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.livestock = trim(r.livestock, &r.truncated)
		if r.livestock == nil {
			r.livestock = []TraceLivestockItem{}
		}
	}
	if r.perm["locations"] {
		canTransfer := p.Can("transfer.view")
		rows, err := q.Query(ctx, `SELECT x.livestock_id, x.eartag, x.pen_id, x.pen_name, x.block_id, x.block_name, x.from_date, x.to_date, x.transfer_id, x.transfer_number FROM (
				SELECT m.livestock_id::text AS livestock_id, l.eartag, pn.id::text AS pen_id, pn.name AS pen_name, b.id::text AS block_id, b.name AS block_name,
					m.date::text AS from_date, (LEAD(m.date) OVER (PARTITION BY m.livestock_id ORDER BY m.date, m.created_at, m.id))::text AS to_date,
					m.transfer_id::text AS transfer_id, m.transfer_number, m.date, m.created_at, m.id
				FROM livestock_movements m JOIN livestock l ON l.id = m.livestock_id
				LEFT JOIN pens pn ON pn.id = m.to_pen_id LEFT JOIN blocks b ON b.id = m.to_block_id
				WHERE m.farm_id = $1 AND m.livestock_id = ANY($2::uuid[])) x
			ORDER BY x.eartag, x.date, x.created_at, x.id LIMIT $3`, farm, ids.L, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceLocation
			var penID, penName, blockID, blockName, trID, trNum *string
			if err := rows.Scan(&it.LivestockID, &it.Eartag, &penID, &penName, &blockID, &blockName, &it.FromDate, &it.ToDate, &trID, &trNum); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			if penID != nil && penName != nil {
				it.Pen = &Ref{ID: *penID, Name: *penName}
			}
			if blockID != nil && blockName != nil {
				it.Block = &Ref{ID: *blockID, Name: *blockName}
			}
			if trNum != nil {
				d := DocRef{Number: *trNum, CanOpen: canTransfer}
				if canTransfer && trID != nil {
					d.ID = *trID
				}
				it.Transfer = &d
			}
			if it.ToDate == nil && it.Pen != nil {
				r.currentLoc = joinParts(it.Pen.Name, blockName0(it.Block))
			}
			r.locations = append(r.locations, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.locations = trim(r.locations, &r.truncated)
		if r.locations == nil {
			r.locations = []TraceLocation{}
		}
	}
	if r.perm["slaughter"] {
		rows, err := q.Query(ctx, `SELECT i.livestock_id::text, sb.id::text, sb.number, sb.status, sb.slaughter_date::text, i.live_weight_g, i.carcass_weight_g
			FROM slaughter_batch_items i JOIN slaughter_batches sb ON sb.id = i.batch_id
			WHERE i.farm_id = $1 AND i.active AND i.status = 'slaughtered' AND i.livestock_id = ANY($2::uuid[])
			ORDER BY sb.slaughter_date, sb.number, i.id LIMIT $3`, farm, ids.L, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceSlaughter
			var bid, bnum, bst string
			if err := rows.Scan(&it.LivestockID, &bid, &bnum, &bst, &it.SlaughterDate, &it.LiveWeightG, &it.CarcassWeightG); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			it.Batch = DocRef{ID: bid, Number: bnum, Status: bst, CanOpen: true}
			if it.LiveWeightG != nil && it.CarcassWeightG != nil && *it.LiveWeightG > 0 {
				y := percent1(*it.CarcassWeightG, *it.LiveWeightG)
				it.YieldPercent = &y
			}
			r.slaughter = append(r.slaughter, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.slaughter = trim(r.slaughter, &r.truncated)
		if r.slaughter == nil {
			r.slaughter = []TraceSlaughter{}
		}
	}
	if r.perm["carcasses"] {
		rows, err := q.Query(ctx, `SELECT c.id::text, c.number, c.eartag, c.carcass_weight_g, c.status, sl.code
			FROM carcasses c LEFT JOIN storage_locations sl ON sl.id = c.location_id
			WHERE c.farm_id = $1 AND c.id = ANY($2::uuid[]) ORDER BY c.number LIMIT $3`, farm, ids.C, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceCarcass
			if err := rows.Scan(&it.ID, &it.Number, &it.Eartag, &it.WeightG, &it.Status, &it.StorageLocation); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			r.carcasses = append(r.carcasses, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.carcasses = trim(r.carcasses, &r.truncated)
		if r.carcasses == nil {
			r.carcasses = []TraceCarcass{}
		}
	}
	if r.perm["lots"] {
		// Tanpa HPP: kolom uang tidak dibaca sama sekali.
		rows, err := q.Query(ctx, `SELECT ps.id::text, ps.number, pt.name, ps.weight_g, ps.expires_on, w.name, sl.code
			FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id
			LEFT JOIN storage_locations sl ON sl.id = ps.location_id LEFT JOIN warehouses w ON w.id = sl.warehouse_id
			WHERE ps.farm_id = $1 AND ps.id = ANY($2::uuid[]) ORDER BY ps.number LIMIT $3`, farm, ids.S, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceLot
			var exp time.Time
			if err := rows.Scan(&it.ID, &it.Number, &it.ProductName, &it.WeightG, &exp, &it.Warehouse, &it.Location); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			it.ExpiresOn = exp.Format("2006-01-02")
			it.Status = stockCondition(it.WeightG, exp, today)
			r.lots = append(r.lots, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.lots = trim(r.lots, &r.truncated)
		if r.lots == nil {
			r.lots = []TraceLot{}
		}
	}
	if r.perm["shipments"] {
		canNote := p.Can("sales.view")
		rows, err := q.Query(ctx, `SELECT sh.id::text, sh.number, dn.id::text, dn.number, dn.status, sh.status, coalesce((sh.departed_at AT TIME ZONE 'Asia/Jakarta')::date, dn.date)::text,
				dn.destination_city, c.id::text, c.name
			FROM delivery_notes dn LEFT JOIN shipments sh ON sh.delivery_note_id = dn.id JOIN customers c ON c.id = dn.customer_id
			WHERE dn.farm_id = $1 AND dn.id = ANY($2::uuid[]) AND sh.id IS NOT NULL ORDER BY dn.date DESC, dn.number DESC LIMIT $3`, farm, ids.D, lim)
		if err != nil {
			return apperr.Internal(err)
		}
		for rows.Next() {
			var it TraceShipment
			var dnID, dnNum, dnStatus, custID, custName string
			if err := rows.Scan(&it.ID, &it.Number, &dnID, &dnNum, &dnStatus, &it.Status, &it.Date, &it.DestinationCity, &custID, &custName); err != nil {
				rows.Close()
				return apperr.Internal(err)
			}
			it.DeliveryNote = DocRef{Number: dnNum, CanOpen: canNote}
			if canNote {
				it.DeliveryNote.ID, it.DeliveryNote.Status = dnID, dnStatus
			}
			if r.perm["customer"] {
				it.Customer = &Ref{ID: custID, Name: custName}
			}
			r.shipments = append(r.shipments, it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return apperr.Internal(err)
		}
		r.shipments = trim(r.shipments, &r.truncated)
		if r.shipments == nil {
			r.shipments = []TraceShipment{}
		}
	}
	return nil
}

func blockName0(b *Ref) string {
	if b == nil {
		return ""
	}
	return b.Name
}

func node(key string, count int, title string, restricted bool) TraceNode {
	if restricted || count == 0 {
		return TraceNode{Key: key, State: "empty", Count: 0, Title: nil, Restricted: restricted}
	}
	return TraceNode{Key: key, State: "present", Count: count, Title: strp(title), Restricted: false}
}

func many(n int, one, unit string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf("%d %s", n, unit)
}

func (r *traceResult) render(typ, rootID, rootTitle string) map[string]any {
	// Simpul asal: nama pemasok/mitra berbeda dari ternak.
	seen := map[string]bool{}
	var origins []string
	for _, l := range r.livestock {
		if l.SourceName != nil && !seen[*l.SourceName] {
			seen[*l.SourceName] = true
			origins = append(origins, *l.SourceName)
		}
	}
	originTitle := ""
	if len(origins) > 0 {
		originTitle = origins[0]
		if len(origins) > 1 {
			originTitle = fmt.Sprintf("%s +%d lainnya", origins[0], len(origins)-1)
		}
	}
	locTitle := r.currentLoc
	if len(r.livestock) != 1 {
		locTitle = fmt.Sprintf("%d catatan lokasi", len(r.locations))
	}
	batchSeen := map[string]bool{}
	for _, sl := range r.slaughter {
		batchSeen[sl.Batch.Number] = true
	}
	slTitle := ""
	if len(r.slaughter) > 0 {
		slTitle = many(len(batchSeen), r.slaughter[0].Batch.Number, "batch")
	}
	custSeen := map[string]bool{}
	var custNames []string
	for _, sh := range r.shipments {
		if sh.Customer != nil && !custSeen[sh.Customer.ID] {
			custSeen[sh.Customer.ID] = true
			custNames = append(custNames, sh.Customer.Name)
		}
	}
	custTitle := ""
	if len(custNames) > 0 {
		custTitle = many(len(custNames), custNames[0], "customer")
	}
	nodes := []TraceNode{
		node("origin", len(origins), originTitle, !r.perm["livestock"]),
		node("livestock", len(r.livestock), func() string {
			if len(r.livestock) == 0 {
				return ""
			}
			return many(len(r.livestock), r.livestock[0].Eartag, "ekor")
		}(), !r.perm["livestock"]),
		node("location", len(r.locations), locTitle, !r.perm["locations"]),
		node("slaughter", len(r.slaughter), slTitle, !r.perm["slaughter"]),
		node("carcass", len(r.carcasses), func() string {
			if len(r.carcasses) == 0 {
				return ""
			}
			return many(len(r.carcasses), r.carcasses[0].Number, "karkas")
		}(), !r.perm["carcasses"]),
		node("lot", len(r.lots), func() string {
			if len(r.lots) == 0 {
				return ""
			}
			return many(len(r.lots), r.lots[0].Number, "LOT")
		}(), !r.perm["lots"]),
		node("shipment", len(r.shipments), func() string {
			if len(r.shipments) == 0 {
				return ""
			}
			first := r.shipments[0].DeliveryNote.Number
			if r.shipments[0].Number != nil {
				first = *r.shipments[0].Number
			}
			return many(len(r.shipments), first, "pengiriman")
		}(), !r.perm["shipments"]),
		node("customer", len(custNames), custTitle, !r.perm["customer"]),
	}
	data := map[string]any{
		"root":         TraceRoot{Type: typ, ID: rootID, Title: rootTitle},
		"chain":        nodes,
		"is_truncated": r.truncated,
	}
	// Bagian tanpa izin dihilangkan; bagian berizin tanpa data tetap [].
	if r.perm["livestock"] {
		data["livestock"] = r.livestock
	}
	if r.perm["locations"] {
		data["locations"] = r.locations
	}
	if r.perm["slaughter"] {
		data["slaughter"] = r.slaughter
	}
	if r.perm["carcasses"] {
		data["carcasses"] = r.carcasses
	}
	if r.perm["lots"] {
		data["lots"] = r.lots
	}
	if r.perm["shipments"] {
		data["shipments"] = r.shipments
	}
	return data
}
