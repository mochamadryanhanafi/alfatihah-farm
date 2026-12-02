package gudang

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

func newID() string { return id.New() }

// postSlaughterCost memposting biaya sistem kelompok "slaughter" (jasa potong × ekor dipotong).
func postSlaughterCost(ctx context.Context, q db.Querier, b *Batch, total int64) (string, string, error) {
	return expense.PostSystem(ctx, q, expense.SystemInput{
		FarmID: b.FarmID, Date: b.SlaughterDate, Group: "slaughter", Amount: total,
		Description: "Jasa potong " + b.Number, SourceRef: "slaughter-batch-" + b.ID,
	})
}

// --- desimal qty tanpa float: satuan 1/100 -----------------------------------------------------

func centi(s string) int64 {
	i, f, _ := strings.Cut(strings.TrimSpace(s), ".")
	for len(f) < 2 {
		f += "0"
	}
	n, _ := strconv.ParseInt(i+f[:2], 10, 64)
	return n
}

func centiStr(c int64) string {
	neg := c < 0
	if neg {
		c = -c
	}
	s := fmt.Sprintf("%d.%02d", c/100, c%100)
	s = fmtQty(s)
	if neg {
		return "-" + s
	}
	return s
}

func costPerKg(totalCost, weightG int64) *int64 {
	if weightG <= 0 {
		return nil
	}
	v := (totalCost*1000 + weightG/2) / weightG
	return &v
}

var bulanPendek = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}

// ShortDate memformat tanggal "13 Nov 2026" (Agustus = Agt).
func ShortDate(t time.Time) string {
	t = t.In(httpx.Jakarta)
	return fmt.Sprintf("%d %s %d", t.Day(), bulanPendek[t.Month()-1], t.Year())
}

// ---------------------------------------------------------------------------------------------
// Karkas
// ---------------------------------------------------------------------------------------------

var carcassStatuses = map[string]bool{CarcassFresh: true, CarcassStored: true, CarcassProcessed: true, CarcassShipped: true, CarcassRejected: true}

// ListCarcassesQuery adalah parameter daftar karkas.
type ListCarcassesQuery struct {
	Status   []string
	Q        string
	From, To time.Time
	BatchID  string
	Asc      bool
	Limit    int
	Offset   int
}

func (s *Service) ListCarcasses(ctx context.Context, p *auth.Principal, q ListCarcassesQuery) ([]Carcass, int, CarcassSummary, error) {
	for _, st := range q.Status {
		if !carcassStatuses[st] {
			return nil, 0, CarcassSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	if q.BatchID != "" && !id.Valid(q.BatchID) {
		return nil, 0, CarcassSummary{}, apperr.BadRequest("Parameter slaughter_batch_id tidak valid.")
	}
	var (
		items []Carcass
		total int
		sum   CarcassSummary
	)
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		items, total, err = s.st.ListCarcasses(ctx, CarcassFilter{FarmID: p.FarmID, Status: q.Status, Q: q.Q, From: q.From, To: q.To, BatchID: q.BatchID, Asc: q.Asc, Limit: q.Limit, Offset: q.Offset})
		if err != nil {
			return err
		}
		sum, err = s.st.CarcassSummary(ctx, p.FarmID)
		return err
	})
	if err != nil {
		return nil, 0, sum, apperr.Internal(err)
	}
	return items, total, sum, nil
}

// CarcassDetail = karkas + ternak asal + penyimpanan.
type CarcassDetail struct {
	Carcass
	Livestock *LivestockInfo
	Storage   *ProductStock // nil bila belum diterima
}

func (s *Service) GetCarcass(ctx context.Context, p *auth.Principal, carcassID string) (*CarcassDetail, error) {
	c, err := s.st.GetCarcass(ctx, p.FarmID, carcassID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if c == nil {
		return nil, apperr.NotFound()
	}
	d := &CarcassDetail{Carcass: *c}
	m, err := s.live.Get(ctx, p.FarmID, []string{c.LivestockID})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if inf, ok := m[c.LivestockID]; ok {
		d.Livestock = &inf
	}
	if c.StockID != "" {
		if d.Storage, err = s.st.GetStock(ctx, p.FarmID, c.StockID, s.today(), false); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	return d, nil
}

// Receivable adalah isian awal form Terima ke Cold Storage.
type Receivable struct {
	Batch          *Batch
	Default        *ProductType
	DefaultExpires *time.Time
	Carcasses      []Carcass
	TotalG         int64
	CanReceive     bool
}

func (s *Service) ReceivableCarcasses(ctx context.Context, p *auth.Principal, batchID string) (*Receivable, error) {
	b, err := s.st.GetBatch(ctx, p.FarmID, batchID, false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		return nil, apperr.NotFound()
	}
	cs, err := s.st.ReceivableCarcasses(ctx, p.FarmID, b.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	r := &Receivable{Batch: b, Carcasses: cs}
	for _, c := range cs {
		r.TotalG += c.CarcassWeightG
	}
	if r.Default, err = s.st.DefaultCarcassProduct(ctx, p.FarmID); err != nil {
		return nil, apperr.Internal(err)
	}
	if r.Default != nil {
		e := b.SlaughterDate.AddDate(0, 0, r.Default.ShelfLifeDays)
		r.DefaultExpires = &e
	}
	r.CanReceive = p.Can(PermInventoryManage) && b.Status == BatchCompleted && len(cs) > 0
	return r, nil
}

// ---------------------------------------------------------------------------------------------
// Penerimaan cold storage
// ---------------------------------------------------------------------------------------------

// ReceiveInput adalah isian Terima ke Cold Storage (dari batch).
type ReceiveInput struct {
	BatchID       string
	ProductTypeID string
	LocationID    string
	ReceivedOn    string
	Mode          string
	Note          string
	CarcassIDs    []string
}

// StockBrief adalah ringkasan stok hasil penerimaan.
type StockBrief struct {
	ID, Number string
	WeightG    int64
	ExpiresOn  time.Time
}

// ReceiveResult adalah hasil penerimaan dari batch.
type ReceiveResult struct {
	CarcassCount int
	TotalG       int64
	Location     *LocationRef
	Stocks       []StockBrief
	Warnings     []Warning
}

var warnOverCapacity = Warning{"location_over_capacity", "Isi lokasi melebihi kapasitas rak."}

func (s *Service) capacityWarning(ctx context.Context, locID string) ([]Warning, error) {
	if locID == "" {
		return nil, nil
	}
	stock, capG, err := s.st.LocationLoad(ctx, locID)
	if err != nil {
		return nil, err
	}
	if capG > 0 && stock > capG {
		return []Warning{warnOverCapacity}, nil
	}
	return nil, nil
}

func (s *Service) ReceiveCarcasses(ctx context.Context, p *auth.Principal, in ReceiveInput) (*ReceiveResult, error) {
	var v apperr.Validation
	if in.ProductTypeID == "" {
		v.Add("product_type_id", apperr.FieldRequired, "Produk wajib dipilih.")
	}
	received, derr := httpx.ParseDate(in.ReceivedOn)
	if derr != nil {
		v.Add("received_on", apperr.FieldRequired, "Tanggal terima wajib diisi.")
	}
	if in.Mode != "per_carcass" && in.Mode != "combined" {
		v.Add("recording_mode", apperr.FieldInvalid, "Pencatatan stok tidak dikenal.")
	}
	if tooLong(in.Note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if len(in.CarcassIDs) == 0 {
		v.Add("carcass_ids", apperr.FieldRequired, "Pilih minimal satu karkas untuk diterima.")
	}
	seen := map[string]bool{}
	for i, cid := range in.CarcassIDs {
		if seen[cid] {
			v.Add(fmt.Sprintf("carcass_ids.%d", i), apperr.FieldDuplicate, "Karkas yang sama dipilih lebih dari sekali.")
		}
		seen[cid] = true
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	b, err := s.st.GetBatch(ctx, p.FarmID, in.BatchID, false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		e := apperr.NotFound()
		e.Message = "Batch potong tidak ditemukan."
		return nil, e
	}
	if b.Status != BatchCompleted {
		return nil, apperr.StateConflict("Batch potong belum selesai.")
	}
	if httpx.FormatDate(received) < httpx.FormatDate(b.SlaughterDate) || received.After(s.today()) {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "received_on", Code: apperr.FieldOutOfRange, Message: "Tanggal terima tidak boleh sebelum tanggal potong atau melewati hari ini."})
	}
	if err := s.checkPeriod(ctx, p.FarmID, received, "received_on"); err != nil {
		return nil, err
	}

	var missing []apperr.Field
	pt, err := s.st.GetProductType(ctx, p.FarmID, in.ProductTypeID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if pt == nil {
		missing = append(missing, apperr.Field{Field: "product_type_id", Code: apperr.FieldNotFound, Message: "Jenis produk tidak ditemukan."})
	}
	var loc *LocationRef
	if in.LocationID != "" {
		if loc, err = s.st.GetLocation(ctx, p.FarmID, in.LocationID); err != nil {
			return nil, apperr.Internal(err)
		}
		if loc == nil {
			missing = append(missing, apperr.Field{Field: "location_id", Code: apperr.FieldNotFound, Message: "Lokasi penyimpanan tidak ditemukan."})
		}
	}
	cars, err := s.st.LockCarcasses(ctx, p.FarmID, b.ID, in.CarcassIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	for i, cid := range in.CarcassIDs {
		if _, ok := cars[cid]; !ok {
			missing = append(missing, apperr.Field{Field: fmt.Sprintf("carcass_ids.%d", i), Code: apperr.FieldNotFound, Message: "Karkas tidak ditemukan di batch ini."})
		}
	}
	if len(missing) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, missing[0].Message, missing...)
	}
	for _, cid := range in.CarcassIDs {
		if cars[cid].Status != CarcassFresh {
			return nil, apperr.StateConflict("Satu karkas hanya dapat diterima satu kali. Muat ulang daftar karkas.")
		}
	}

	// HPP: HPP ternak asal + jasa potong per ekor (rumus belum ditetapkan, kontrak §6 butir 4).
	lids := make([]string, 0, len(in.CarcassIDs))
	for _, cid := range in.CarcassIDs {
		lids = append(lids, cars[cid].LivestockID)
	}
	infos, err := s.live.Get(ctx, p.FarmID, lids)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	carcassCost := func(c *Carcass) (int64, bool) {
		inf, ok := infos[c.LivestockID]
		if !ok || inf.CostAmount == nil {
			return 0, false
		}
		cost := *inf.CostAmount
		if b.FeePerHead != nil {
			cost += *b.FeePerHead
		}
		return cost, true
	}

	locID := ""
	if loc != nil {
		locID = loc.ID
	}
	var totalG int64
	for _, cid := range in.CarcassIDs {
		totalG += cars[cid].CarcassWeightG
	}
	receiptID, err := s.st.InsertReceipt(ctx, p.FarmID, "batch", b.ID, pt.ID, locID, in.Mode, strings.TrimSpace(in.Note), p.UserID, received, len(in.CarcassIDs), totalG)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	expires := b.SlaughterDate.AddDate(0, 0, pt.ShelfLifeDays)
	prod := b.SlaughterDate
	res := &ReceiveResult{CarcassCount: len(in.CarcassIDs), TotalG: totalG, Location: loc}

	groups := [][]string{in.CarcassIDs}
	if in.Mode == "per_carcass" {
		groups = groups[:0]
		for _, cid := range in.CarcassIDs {
			groups = append(groups, []string{cid})
		}
	}
	for _, g := range groups {
		var w, cost int64
		known := true
		for _, cid := range g {
			w += cars[cid].CarcassWeightG
			c, ok := carcassCost(cars[cid])
			cost += c
			known = known && ok
		}
		var cpk *int64
		if known {
			cpk = costPerKg(cost, w)
		}
		stockID, num, err := s.st.InsertStock(ctx, NewStockInput{FarmID: p.FarmID, Type: *pt, Qty: strconv.Itoa(len(g)), WeightG: w, LocationID: locID,
			ReceivedOn: received, ProductionOn: &prod, ExpiresOn: expires, CostPerKg: cpk, BatchID: b.ID, ReceiptID: receiptID, ActorID: p.UserID})
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: stockID, Type: MoveReceipt, At: s.now(),
			QtyDelta: strconv.Itoa(len(g)), WeightDeltaG: w, BalanceQty: strconv.Itoa(len(g)), BalanceG: w,
			ToLocationID: locID, ActorID: p.UserID, ActorName: p.Name}); err != nil {
			return nil, apperr.Internal(err)
		}
		for _, cid := range g {
			if err := s.st.LinkCarcass(ctx, stockID, cid); err != nil {
				return nil, apperr.Internal(err)
			}
			if err := s.st.SetCarcassStatus(ctx, cid, CarcassStored, locID, stockID, &received); err != nil {
				return nil, apperr.Internal(err)
			}
		}
		res.Stocks = append(res.Stocks, StockBrief{ID: stockID, Number: num, WeightG: w, ExpiresOn: expires})
	}
	if res.Warnings, err = s.capacityWarning(ctx, locID); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "cold_storage.receive", "slaughter_batch", b.ID, map[string]any{"carcass_count": len(in.CarcassIDs), "total_weight_g": totalG, "mode": in.Mode}); err != nil {
		return nil, err
	}
	return res, nil
}

// ManualInput adalah isian Penerimaan Manual.
type ManualInput struct {
	ProductTypeID string
	Qty           string
	WeightG       int64
	ReceivedOn    string
	ExpiresOn     string // kosong = otomatis
	LocationID    string
	CostPerKg     *int64
	Note          string
}

func (s *Service) ReceiveManual(ctx context.Context, p *auth.Principal, in ManualInput) (*StockDetail, []Warning, error) {
	var v apperr.Validation
	if in.ProductTypeID == "" {
		v.Add("product_type_id", apperr.FieldRequired, "Produk wajib dipilih.")
	}
	qty, qok := parseQty(in.Qty)
	switch {
	case strings.TrimSpace(in.Qty) == "":
		v.Add("qty", apperr.FieldRequired, "Jumlah wajib diisi.")
	case !qok:
		v.Add("qty", apperr.FieldTooSmall, "Jumlah harus lebih dari 0.")
	}
	switch {
	case in.WeightG == 0:
		v.Add("weight_g", apperr.FieldRequired, "Berat wajib diisi.")
	case in.WeightG < 0:
		v.Add("weight_g", apperr.FieldTooSmall, "Berat harus lebih dari 0.")
	case in.WeightG > 1_000_000_000:
		v.Add("weight_g", apperr.FieldTooLarge, "Berat terlalu besar.")
	}
	received, derr := httpx.ParseDate(in.ReceivedOn)
	switch {
	case derr != nil:
		v.Add("received_on", apperr.FieldRequired, "Tanggal terima wajib diisi.")
	case received.After(s.today()):
		v.Add("received_on", apperr.FieldOutOfRange, "Tanggal terima tidak boleh melewati hari ini.")
	}
	var expires time.Time
	hasExpires := strings.TrimSpace(in.ExpiresOn) != ""
	if hasExpires {
		e, err := httpx.ParseDate(in.ExpiresOn)
		switch {
		case err != nil:
			v.Add("expires_on", apperr.FieldInvalid, "Tanggal kedaluwarsa tidak valid.")
		case derr == nil && e.Before(received):
			v.Add("expires_on", apperr.FieldOutOfRange, "Kedaluwarsa tidak boleh sebelum tanggal terima.")
		default:
			expires = e
		}
	}
	if in.CostPerKg != nil && *in.CostPerKg < 0 {
		v.Add("cost_per_kg_price", apperr.FieldTooSmall, "HPP per kg tidak boleh negatif.")
	}
	if tooLong(in.Note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, received, "received_on"); err != nil {
		return nil, nil, err
	}
	var missing []apperr.Field
	pt, err := s.st.GetProductType(ctx, p.FarmID, in.ProductTypeID)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if pt == nil {
		missing = append(missing, apperr.Field{Field: "product_type_id", Code: apperr.FieldNotFound, Message: "Jenis produk tidak ditemukan."})
	}
	var loc *LocationRef
	if in.LocationID != "" {
		if loc, err = s.st.GetLocation(ctx, p.FarmID, in.LocationID); err != nil {
			return nil, nil, apperr.Internal(err)
		}
		if loc == nil {
			missing = append(missing, apperr.Field{Field: "location_id", Code: apperr.FieldNotFound, Message: "Lokasi penyimpanan tidak ditemukan."})
		}
	}
	if len(missing) > 0 {
		return nil, nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, missing[0].Message, missing...)
	}
	if !hasExpires {
		expires = received.AddDate(0, 0, pt.ShelfLifeDays)
	}
	locID := ""
	if loc != nil {
		locID = loc.ID
	}
	receiptID, err := s.st.InsertReceipt(ctx, p.FarmID, "manual", "", pt.ID, locID, "", strings.TrimSpace(in.Note), p.UserID, received, 0, in.WeightG)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	stockID, num, err := s.st.InsertStock(ctx, NewStockInput{FarmID: p.FarmID, Type: *pt, Qty: qty, WeightG: in.WeightG, LocationID: locID,
		ReceivedOn: received, ExpiresOn: expires, CostPerKg: in.CostPerKg, Note: strings.TrimSpace(in.Note), ReceiptID: receiptID, ActorID: p.UserID})
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: stockID, Type: MoveReceipt, At: s.now(),
		QtyDelta: fmtQty(qty), WeightDeltaG: in.WeightG, BalanceQty: fmtQty(qty), BalanceG: in.WeightG, ToLocationID: locID,
		ActorID: p.UserID, ActorName: p.Name, Note: strings.TrimSpace(in.Note)}); err != nil {
		return nil, nil, apperr.Internal(err)
	}
	warns, err := s.capacityWarning(ctx, locID)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "cold_storage.receive_manual", "product_stock", stockID, map[string]any{"number": num, "weight_g": in.WeightG}); err != nil {
		return nil, nil, err
	}
	d, err := s.stockDetail(ctx, p, stockID)
	return d, warns, err
}

// ---------------------------------------------------------------------------------------------
// Stok produk
// ---------------------------------------------------------------------------------------------

// ListStocksQuery adalah parameter daftar stok produk.
type ListStocksQuery struct {
	Condition   string
	Sort        string
	Q           string
	ProductType string
	Warehouse   string
	Limit       int
	Offset      int
}

// StockList adalah hasil daftar + ringkasan.
type StockList struct {
	Items     []ProductStock
	Total     int
	Summary   StockSummary
	WithAging bool
}

func (s *Service) ListStocks(ctx context.Context, p *auth.Principal, q ListStocksQuery) (*StockList, error) {
	if q.Condition == "" {
		q.Condition = "in_stock"
	}
	switch q.Condition {
	case "in_stock", "near_expiry", "expired", "out_of_stock", "all":
	default:
		return nil, apperr.BadRequest("Parameter condition tidak dikenal.")
	}
	if q.Sort == "" {
		q.Sort = "fefo"
	}
	switch q.Sort {
	case "fefo", "fifo", "newest":
	default:
		return nil, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	if q.ProductType != "" && !id.Valid(q.ProductType) || q.Warehouse != "" && !id.Valid(q.Warehouse) {
		return nil, apperr.BadRequest("Parameter filter tidak valid.")
	}
	f := StockFilter{FarmID: p.FarmID, Today: s.today(), Condition: q.Condition, Sort: q.Sort, Q: q.Q,
		ProductType: q.ProductType, Warehouse: q.Warehouse, Limit: q.Limit, Offset: q.Offset}
	out := &StockList{WithAging: q.Condition == "in_stock" || q.Condition == "all"}
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		if out.Items, out.Total, err = s.st.ListStocks(ctx, f); err != nil {
			return err
		}
		out.Summary, err = s.st.StockSummary(ctx, f)
		return err
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

// StockDetail adalah ProductStockDetail.
type StockDetail struct {
	ProductStock
	FefoRank  *int
	Sources   []SourceCarcass
	Recent    []Movement
	Shipments []ShipmentRef
	Status    string
}

func (s *Service) GetStock(ctx context.Context, p *auth.Principal, stockID string) (*StockDetail, error) {
	return s.stockDetail(ctx, p, stockID)
}

func (s *Service) stockDetail(ctx context.Context, p *auth.Principal, stockID string) (*StockDetail, error) {
	ps, err := s.st.GetStock(ctx, p.FarmID, stockID, s.today(), false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if ps == nil {
		return nil, apperr.NotFound()
	}
	d := &StockDetail{ProductStock: *ps, Status: StockStatus(ps)}
	if ps.WeightG > 0 {
		r, err := s.st.FefoRank(ctx, ps)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		d.FefoRank = &r
	}
	if d.Sources, err = s.st.CarcassSources(ctx, ps.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	if len(d.Sources) > 0 {
		lids := make([]string, 0, len(d.Sources))
		for _, c := range d.Sources {
			lids = append(lids, c.LivestockID)
		}
		infos, err := s.live.Get(ctx, p.FarmID, lids)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		for i := range d.Sources {
			d.Sources[i].SupplierName = infos[d.Sources[i].LivestockID].SupplierName
		}
	}
	if d.Recent, _, err = s.st.Movements(ctx, p.FarmID, ps.ID, 5, 0); err != nil {
		return nil, apperr.Internal(err)
	}
	if d.Shipments, err = s.st.Shipments(ctx, p.FarmID, ps.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	return d, nil
}

func (s *Service) ListMovements(ctx context.Context, p *auth.Principal, stockID string, limit, offset int) ([]Movement, int, error) {
	ps, err := s.st.GetStock(ctx, p.FarmID, stockID, s.today(), false)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	if ps == nil {
		return nil, 0, apperr.NotFound()
	}
	m, total, err := s.st.Movements(ctx, p.FarmID, ps.ID, limit, offset)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return m, total, nil
}

// MoveStock memindahkan seluruh stok ke lokasi lain (atau menempatkan stok tanpa lokasi).
func (s *Service) MoveStock(ctx context.Context, p *auth.Principal, stockID, toLocationID, note string) (*StockDetail, []Warning, error) {
	var v apperr.Validation
	if toLocationID == "" {
		v.Add("to_location_id", apperr.FieldRequired, "Lokasi tujuan wajib dipilih.")
	}
	if tooLong(note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	ps, err := s.st.GetStock(ctx, p.FarmID, stockID, s.today(), true)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if ps == nil {
		return nil, nil, apperr.NotFound()
	}
	loc, err := s.st.GetLocation(ctx, p.FarmID, toLocationID)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if loc == nil {
		return nil, nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "to_location_id", Code: apperr.FieldNotFound, Message: "Lokasi tujuan tidak ditemukan."})
	}
	if ps.Location != nil && ps.Location.ID == loc.ID {
		return nil, nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "to_location_id", Code: apperr.FieldNotAllowed, Message: "Lokasi tujuan sama dengan lokasi sekarang."})
	}
	if ps.WeightG == 0 {
		return nil, nil, apperr.StateConflict("Stok habis tidak dapat dipindahkan.")
	}
	from := ""
	if ps.Location != nil {
		from = ps.Location.ID
	}
	if err := s.st.SetStockLocation(ctx, ps.ID, loc.ID); err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: ps.ID, Type: MoveTransfer, At: s.now(), QtyDelta: "0", WeightDeltaG: 0,
		BalanceQty: ps.Qty, BalanceG: ps.WeightG, FromLocationID: from, ToLocationID: loc.ID, ActorID: p.UserID, ActorName: p.Name, Note: strings.TrimSpace(note)}); err != nil {
		return nil, nil, apperr.Internal(err)
	}
	warns, err := s.capacityWarning(ctx, loc.ID)
	if err != nil {
		return nil, nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "product_stock.move", "product_stock", ps.ID, map[string]any{"number": ps.Number, "to_location": loc.Code}); err != nil {
		return nil, nil, err
	}
	d, err := s.stockDetail(ctx, p, ps.ID)
	return d, warns, err
}

// AdjustInput adalah isian Penyesuaian Stok.
type AdjustInput struct {
	Direction    string
	QtyDelta     string
	WeightDeltaG int64
	Date         string
	Reason       string
}

func (s *Service) AdjustStock(ctx context.Context, p *auth.Principal, stockID string, in AdjustInput) (*StockDetail, error) {
	var v apperr.Validation
	if in.Direction != "decrease" && in.Direction != "increase" {
		v.Add("direction", apperr.FieldInvalid, "Arah penyesuaian tidak dikenal.")
	}
	qtyCanon, qtyZero, qok := parseQtyOrZero(in.QtyDelta)
	if !qok {
		v.Add("qty_delta", apperr.FieldInvalid, "Selisih jumlah tidak valid.")
	}
	switch {
	case in.WeightDeltaG < 0:
		v.Add("weight_delta_g", apperr.FieldTooSmall, "Selisih berat tidak boleh negatif.")
	case in.WeightDeltaG > 1_000_000_000:
		v.Add("weight_delta_g", apperr.FieldTooLarge, "Selisih berat terlalu besar.")
	case qok && qtyZero && in.WeightDeltaG == 0:
		v.Add("weight_delta_g", apperr.FieldRequired, "Isi selisih jumlah atau berat yang disesuaikan.")
	}
	date, derr := httpx.ParseDate(in.Date)
	switch {
	case derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldOutOfRange, "Tanggal tidak boleh melewati hari ini.")
	}
	reason := strings.TrimSpace(in.Reason)
	switch {
	case reason == "":
		v.Add("reason", apperr.FieldRequired, "Catatan / alasan penyesuaian wajib diisi.")
	case tooLong(reason):
		v.Add("reason", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "date"); err != nil {
		return nil, err
	}
	ps, err := s.st.GetStock(ctx, p.FarmID, stockID, s.today(), true)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if ps == nil {
		return nil, apperr.NotFound()
	}
	dq, dw := centi(qtyCanon), in.WeightDeltaG
	if in.Direction == "decrease" {
		if dq > centi(ps.Qty) || dw > ps.WeightG {
			return nil, apperr.Unprocessable(apperr.CodeInsufficientStock, "Penyesuaian membuat stok menjadi negatif.",
				apperr.Field{Field: "weight_delta_g", Code: apperr.FieldTooLarge, Message: "Penyesuaian membuat stok menjadi negatif."})
		}
		dq, dw = -dq, -dw
	}
	balQty, balG, err := s.st.ChangeBalance(ctx, ps.ID, centiStr(dq), dw)
	if err != nil {
		if db.PgError(err) != nil && db.PgError(err).Code == db.CodeCheckViolation {
			return nil, apperr.Unprocessable(apperr.CodeInsufficientStock, "Penyesuaian membuat stok menjadi negatif.")
		}
		return nil, apperr.Internal(err)
	}
	now := s.now().In(httpx.Jakarta)
	at := time.Date(date.Year(), date.Month(), date.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), httpx.Jakarta)
	locID := ""
	if ps.Location != nil {
		locID = ps.Location.ID
	}
	if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: ps.ID, Type: MoveAdjustment, At: at, QtyDelta: centiStr(dq), WeightDeltaG: dw,
		BalanceQty: balQty, BalanceG: balG, ToLocationID: locID, ActorID: p.UserID, ActorName: p.Name, Note: reason}); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "product_stock.adjust", "product_stock", ps.ID, map[string]any{
		"number": ps.Number, "direction": in.Direction, "qty_delta": qtyCanon, "weight_delta_g": in.WeightDeltaG}); err != nil {
		return nil, err
	}
	return s.stockDetail(ctx, p, ps.ID)
}

// ProcessOutput adalah satu baris produk hasil proses.
type ProcessOutput struct {
	ProductTypeID string
	Qty           string
	WeightG       int64
	LocationID    string // kosong = sama dengan sumber
}

// ProcessInput adalah isian Proses Produk.
type ProcessInput struct {
	ProcessedOn  string
	InputWeightG int64
	Note         string
	Outputs      []ProcessOutput
}

// ProcessResult adalah hasil proses produk.
type ProcessResult struct {
	Source       ProductStock
	SourceStatus string
	InputG       int64
	OutputG      int64
	ShrinkageG   int64
	YieldPercent float64
	Outputs      []ProductStock
	Warnings     []Warning
}

func (s *Service) ProcessStock(ctx context.Context, p *auth.Principal, stockID string, in ProcessInput) (*ProcessResult, error) {
	src, err := s.st.GetStock(ctx, p.FarmID, stockID, s.today(), true)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if src == nil {
		return nil, apperr.NotFound()
	}
	if src.WeightG == 0 || StockStatus(src) == StockReserved {
		return nil, apperr.StateConflict("Stok ini tidak dapat diproses.")
	}

	var v apperr.Validation
	processed, derr := httpx.ParseDate(in.ProcessedOn)
	switch {
	case derr != nil:
		v.Add("processed_on", apperr.FieldRequired, "Tanggal proses wajib diisi.")
	case httpx.FormatDate(processed) < httpx.FormatDate(src.ReceivedOn), processed.After(s.today()):
		v.Add("processed_on", apperr.FieldOutOfRange, "Tanggal proses tidak boleh sebelum tanggal terima atau melewati hari ini.")
	}
	inputExceeds := false
	switch {
	case in.InputWeightG <= 0:
		v.Add("input_weight_g", apperr.FieldTooSmall, "Berat yang diproses harus lebih dari 0 kg.")
	case in.InputWeightG > src.WeightG:
		inputExceeds = true
		if in.InputWeightG > src.InitialG {
			v.Add("input_weight_g", apperr.FieldTooLarge, "Berat diproses melebihi stok.")
		}
	}
	if tooLong(in.Note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	var sumOut int64
	switch {
	case len(in.Outputs) == 0:
		v.Add("outputs", apperr.FieldRequired, "Isi minimal satu produk hasil beserta beratnya.")
	case len(in.Outputs) > MaxProcessOutputs:
		v.Add("outputs", apperr.FieldTooLarge, "Maksimal 20 baris produk hasil.")
	}
	qtys := make([]string, len(in.Outputs))
	for i, o := range in.Outputs {
		f := func(n string) string { return fmt.Sprintf("outputs.%d.%s", i, n) }
		if o.ProductTypeID == "" {
			v.Add(f("product_type_id"), apperr.FieldRequired, "Produk wajib dipilih.")
		}
		switch q, ok := parseQty(o.Qty); {
		case strings.TrimSpace(o.Qty) == "":
			v.Add(f("qty"), apperr.FieldRequired, "Jumlah wajib diisi.")
		case !ok:
			v.Add(f("qty"), apperr.FieldTooSmall, "Jumlah harus lebih dari 0.")
		default:
			qtys[i] = q
		}
		if o.WeightG <= 0 {
			v.Add(f("weight_g"), apperr.FieldRequired, "Isi minimal satu produk hasil beserta beratnya.")
		}
		sumOut += o.WeightG
	}
	if in.InputWeightG > 0 && sumOut > in.InputWeightG {
		v.Add("outputs", apperr.FieldTooLarge, fmt.Sprintf("Total hasil melebihi berat bahan (%s kg). Kurangi berat hasil.", kgText(in.InputWeightG)))
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if inputExceeds { // melebihi stok terkini tetapi tidak melebihi stok awal: stok berubah sejak form dibuka
		return nil, apperr.Unprocessable(apperr.CodeInsufficientStock, "Berat diproses melebihi stok.",
			apperr.Field{Field: "input_weight_g", Code: apperr.FieldTooLarge, Message: "Berat diproses melebihi stok."})
	}
	if err := s.checkPeriod(ctx, p.FarmID, processed, "processed_on"); err != nil {
		return nil, err
	}

	// Rujukan hasil.
	var missing []apperr.Field
	types := map[string]*ProductType{}
	locs := map[string]*LocationRef{}
	for i, o := range in.Outputs {
		if _, ok := types[o.ProductTypeID]; !ok {
			pt, err := s.st.GetProductType(ctx, p.FarmID, o.ProductTypeID)
			if err != nil {
				return nil, apperr.Internal(err)
			}
			types[o.ProductTypeID] = pt
		}
		if types[o.ProductTypeID] == nil {
			missing = append(missing, apperr.Field{Field: fmt.Sprintf("outputs.%d.product_type_id", i), Code: apperr.FieldNotFound, Message: "Jenis produk tidak ditemukan."})
		}
		if o.LocationID != "" {
			if _, ok := locs[o.LocationID]; !ok {
				l, err := s.st.GetLocation(ctx, p.FarmID, o.LocationID)
				if err != nil {
					return nil, apperr.Internal(err)
				}
				locs[o.LocationID] = l
			}
			if locs[o.LocationID] == nil {
				missing = append(missing, apperr.Field{Field: fmt.Sprintf("outputs.%d.location_id", i), Code: apperr.FieldNotFound, Message: "Lokasi rak tidak ditemukan."})
			}
		}
	}
	if len(missing) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, missing[0].Message, missing...)
	}

	// Stok bahan berkurang.
	whole := in.InputWeightG == src.WeightG
	var dq int64
	if whole {
		dq = -centi(src.Qty)
	}
	balQty, balG, err := s.st.ChangeBalance(ctx, src.ID, centiStr(dq), -in.InputWeightG)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	srcLoc := ""
	if src.Location != nil {
		srcLoc = src.Location.ID
	}
	note := strings.TrimSpace(in.Note)
	if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: src.ID, Type: MoveProcessOut, At: s.now(), QtyDelta: centiStr(dq),
		WeightDeltaG: -in.InputWeightG, BalanceQty: balQty, BalanceG: balG, FromLocationID: srcLoc, ActorID: p.UserID, ActorName: p.Name, Note: note}); err != nil {
		return nil, apperr.Internal(err)
	}

	// HPP hasil: nilai bahan yang diproses dialokasikan proporsional berat → susut menaikkan HPP per kg.
	var cpk *int64
	if src.CostPerKg != nil && sumOut > 0 {
		cpk = costPerKg(in.InputWeightG*(*src.CostPerKg)/1000, sumOut)
	}
	srcCarcasses, err := s.st.StockCarcassIDs(ctx, src.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	res := &ProcessResult{InputG: in.InputWeightG, OutputG: sumOut, ShrinkageG: in.InputWeightG - sumOut, YieldPercent: percent1(sumOut, in.InputWeightG)}
	batchID := ""
	if src.Batch != nil {
		batchID = src.Batch.ID
	}
	warnLocs := map[string]bool{}
	for i, o := range in.Outputs {
		pt := types[o.ProductTypeID]
		locID := srcLoc
		if o.LocationID != "" {
			locID = o.LocationID
		}
		outID, _, err := s.st.InsertStock(ctx, NewStockInput{FarmID: p.FarmID, Type: *pt, Qty: qtys[i], WeightG: o.WeightG, LocationID: locID,
			ReceivedOn: processed, ProductionOn: &processed, ExpiresOn: processed.AddDate(0, 0, pt.ShelfLifeDays), CostPerKg: cpk,
			Note: note, BatchID: batchID, ActorID: p.UserID})
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if _, err := s.st.InsertMovement(ctx, MovementInput{FarmID: p.FarmID, StockID: outID, Type: MoveProcessIn, At: s.now(), QtyDelta: fmtQty(qtys[i]), WeightDeltaG: o.WeightG,
			BalanceQty: fmtQty(qtys[i]), BalanceG: o.WeightG, FromLocationID: srcLoc, ToLocationID: locID, ActorID: p.UserID, ActorName: p.Name, Note: note}); err != nil {
			return nil, apperr.Internal(err)
		}
		for _, cid := range srcCarcasses {
			if err := s.st.LinkCarcass(ctx, outID, cid); err != nil {
				return nil, apperr.Internal(err)
			}
		}
		if locID != "" {
			warnLocs[locID] = true
		}
		ps, err := s.st.GetStock(ctx, p.FarmID, outID, s.today(), false)
		if err != nil || ps == nil {
			return nil, apperr.Internal(fmt.Errorf("stok hasil hilang: %v", err))
		}
		res.Outputs = append(res.Outputs, *ps)
	}
	if err := s.st.MarkCarcassesFromStock(ctx, src.ID, []string{CarcassFresh, CarcassStored}, CarcassProcessed); err != nil {
		return nil, apperr.Internal(err)
	}
	keys := make([]string, 0, len(warnLocs))
	for k := range warnLocs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		w, err := s.capacityWarning(ctx, k)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if len(w) > 0 && len(res.Warnings) == 0 {
			res.Warnings = w
		}
	}
	after, err := s.st.GetStock(ctx, p.FarmID, src.ID, s.today(), false)
	if err != nil || after == nil {
		return nil, apperr.Internal(fmt.Errorf("stok bahan hilang: %v", err))
	}
	res.Source, res.SourceStatus = *after, StockStatus(after)
	if err := s.audit(ctx, "product_stock.process", "product_stock", src.ID, map[string]any{
		"number": src.Number, "input_weight_g": in.InputWeightG, "output_weight_g": sumOut, "outputs": len(in.Outputs)}); err != nil {
		return nil, err
	}
	return res, nil
}

// ---------------------------------------------------------------------------------------------
// Gudang
// ---------------------------------------------------------------------------------------------

// WarehouseSummary adalah strip AFMS-407 (selalu seluruh farm).
type WarehouseSummary struct {
	CapacityG, StockG   int64
	StockCount          int
	NearExpiry, Expired int
	Unplaced            int
	Pending             []PendingBatch
}

func (s *Service) ListWarehouses(ctx context.Context, p *auth.Principal, typ string, limit, offset int) ([]Warehouse, int, WarehouseSummary, error) {
	if typ != "" && typ != "cold_storage" && typ != "chiller" && typ != "freezer" {
		return nil, 0, WarehouseSummary{}, apperr.BadRequest("Parameter type tidak dikenal.")
	}
	var (
		page  []Warehouse
		total int
		sum   WarehouseSummary
	)
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		all, err := s.st.ListWarehouses(ctx, p.FarmID, "", s.today())
		if err != nil {
			return err
		}
		for _, w := range all {
			sum.CapacityG += w.CapacityG
			sum.StockG += w.StockG
			sum.StockCount += w.StockCount
			sum.NearExpiry += w.NearExpiry
			sum.Expired += w.Expired
			if typ == "" || w.Type == typ {
				total++
				page = append(page, w)
			}
		}
		if offset > len(page) {
			offset = len(page)
		}
		page = page[offset:]
		if len(page) > limit {
			page = page[:limit]
		}
		if sum.Unplaced, err = s.st.UnplacedStockCount(ctx, p.FarmID); err != nil {
			return err
		}
		sum.Pending, _, err = s.st.PendingBatches(ctx, p.FarmID, 100, 0)
		return err
	})
	if err != nil {
		return nil, 0, sum, apperr.Internal(err)
	}
	return page, total, sum, nil
}

// Zone adalah kelompok lokasi (rak) dalam gudang.
type Zone struct {
	Name      string
	StockG    int64
	Locations []ZoneLocation
}

// WarehouseView = gudang + zona.
type WarehouseView struct {
	Warehouse
	Zones []Zone
}

func (s *Service) GetWarehouse(ctx context.Context, p *auth.Principal, whID, occupancy string) (*WarehouseView, error) {
	switch occupancy {
	case "", "all", "occupied", "empty":
	default:
		return nil, apperr.BadRequest("Parameter occupancy tidak dikenal.")
	}
	var out *WarehouseView
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		w, err := s.st.GetWarehouse(ctx, p.FarmID, whID, s.today())
		if err != nil || w == nil {
			return err
		}
		locs, err := s.st.WarehouseLocations(ctx, p.FarmID, w.ID, s.today())
		if err != nil {
			return err
		}
		out = &WarehouseView{Warehouse: *w, Zones: []Zone{}}
		idx := map[string]int{}
		for _, l := range locs {
			occupied := len(l.Stocks) > 0
			if occupancy == "occupied" && !occupied || occupancy == "empty" && occupied {
				continue
			}
			i, ok := idx[l.Zone]
			if !ok {
				i = len(out.Zones)
				idx[l.Zone] = i
				out.Zones = append(out.Zones, Zone{Name: l.Zone})
			}
			for _, st := range l.Stocks {
				out.Zones[i].StockG += st.WeightG
			}
			out.Zones[i].Locations = append(out.Zones[i].Locations, l)
		}
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if out == nil {
		return nil, apperr.NotFound()
	}
	return out, nil
}

// ---------------------------------------------------------------------------------------------
// Lookup
// ---------------------------------------------------------------------------------------------

// CandidateList adalah hasil lookup ternak siap potong.
type CandidateList struct {
	Items          []LivestockInfo
	Total          int
	AvailableTotal int
}

func (s *Service) SlaughterCandidates(ctx context.Context, p *auth.Principal, q, penID string, sick bool, limit, offset int) (*CandidateList, error) {
	locked, err := s.st.LockedLivestock(ctx, p.FarmID, nil)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	ex := make([]string, 0, len(locked))
	for k := range locked {
		ex = append(ex, k)
	}
	sort.Strings(ex)
	cq := CandidateQuery{Q: q, PenID: penID, IncludeSick: sick, ExcludeIDs: ex, Limit: limit, Offset: offset}
	items, total, err := s.live.Candidates(ctx, p.FarmID, cq)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	_, all, err := s.live.Candidates(ctx, p.FarmID, CandidateQuery{IncludeSick: sick, ExcludeIDs: ex})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &CandidateList{Items: items, Total: total, AvailableTotal: all}, nil
}

func (s *Service) LookupReceivableBatches(ctx context.Context, p *auth.Principal, limit, offset int) ([]PendingBatch, int, error) {
	items, total, err := s.st.PendingBatches(ctx, p.FarmID, limit, offset)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return items, total, nil
}

func (s *Service) LookupWarehouses(ctx context.Context, p *auth.Principal, typ string, limit, offset int) ([]Warehouse, int, error) {
	if typ != "" && typ != "cold_storage" && typ != "chiller" && typ != "freezer" {
		return nil, 0, apperr.BadRequest("Parameter type tidak dikenal.")
	}
	all, err := s.st.ListWarehouses(ctx, p.FarmID, typ, s.today())
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	total := len(all)
	if offset > total {
		offset = total
	}
	all = all[offset:]
	if len(all) > limit {
		all = all[:limit]
	}
	return all, total, nil
}

func (s *Service) LookupLocations(ctx context.Context, p *auth.Principal, warehouseID, excludeID, q string, limit, offset int) ([]LocationItem, int, error) {
	items, total, err := s.st.ListLocations(ctx, p.FarmID, warehouseID, excludeID, q, limit, offset)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return items, total, nil
}

func (s *Service) LookupProductTypes(ctx context.Context, p *auth.Principal, q, category string, limit, offset int) ([]ProductType, int, error) {
	items, total, err := s.st.ListProductTypes(ctx, p.FarmID, q, category, limit, offset)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return items, total, nil
}
