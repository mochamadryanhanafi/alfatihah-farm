package gudang

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/period"
)

// Config memuat ambang yang "di konfigurasi server" (kontrak §5.4 ⚠).
type Config struct {
	UnusualDeviationPercent int // bobot hidup menyimpang > n% dari bobot terakhir → peringatan weight_unusual
	MinYieldPercent         int // rendemen di luar [Min, Max] → peringatan
	MaxYieldPercent         int
}

// DefaultConfig adalah ambang bawaan.
func DefaultConfig() Config {
	return Config{UnusualDeviationPercent: 20, MinYieldPercent: 40, MaxYieldPercent: 65}
}

// Warning adalah peringatan yang tidak menggagalkan permintaan.
type Warning struct{ Code, Message string }

// Service memuat aturan bisnis modul.
type Service struct {
	d    *db.DB
	st   *Store
	live Livestock
	cfg  Config
	now  func() time.Time
}

// NewService merakit layanan. live = port ke modul Ternak.
func NewService(d *db.DB, live Livestock) *Service {
	return &Service{d: d, st: NewStore(d), live: live, cfg: DefaultConfig(), now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// Store mengembalikan penyimpanan (uji).
func (s *Service) Store() *Store { return s.st }

func (s *Service) today() time.Time {
	y, m, d := s.now().In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

var bulanID = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, date)
	if err != nil {
		return apperr.Internal(err)
	}
	if !closed {
		return nil
	}
	msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulanID[date.Month()-1], date.Year())
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg,
		apperr.Field{Field: field, Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
}

func (s *Service) audit(ctx context.Context, action, entityType, entityID string, changes map[string]any) error {
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: action, EntityType: entityType, EntityID: entityID, Changes: changes}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func tooLong(v string) bool { return utf8.RuneCountInString(strings.TrimSpace(v)) > MaxNoteLen }

// yieldPercent = karkas ÷ hidup × 100, satu desimal (pembulatan setengah ke atas, aritmetika bilangan bulat).
func yieldPercent(part, whole int64) float64 {
	if whole <= 0 {
		return 0
	}
	return float64((part*1000+whole/2)/whole) / 10
}

// percent1 = a ÷ b × 100 satu desimal; 0 bila b = 0.
func percent1(a, b int64) float64 { return yieldPercent(a, b) }

func kgText(g int64) string {
	return strings.Replace(fmt.Sprintf("%.1f", float64(g)/1000), ".", ",", 1)
}

func (s *Service) fmtDate(t time.Time) string { return httpx.FormatDate(t) }

// parseQty memvalidasi string desimal > 0 dengan maksimal 2 desimal; mengembalikan bentuk kanonik.
func parseQty(v string) (canon string, ok bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	intPart, frac, hasDot := strings.Cut(v, ".")
	if intPart == "" || len(intPart) > 10 || (hasDot && (frac == "" || len(frac) > 2)) {
		return "", false
	}
	nonZero := false
	for _, ch := range intPart + frac {
		if ch < '0' || ch > '9' {
			return "", false
		}
		if ch != '0' {
			nonZero = true
		}
	}
	if !nonZero {
		return "", false
	}
	return v, true
}

// parseQtyOrZero seperti parseQty tetapi menerima 0 (selisih penyesuaian).
func parseQtyOrZero(v string) (canon string, isZero, ok bool) {
	if strings.TrimSpace(v) == "" {
		return "0", true, true
	}
	if c, ok := parseQty(v); ok {
		return c, false, true
	}
	t := strings.TrimSpace(v)
	if _, z := strings.CutPrefix(t, "-"); z {
		return "", false, false
	}
	// "0", "0.0", "0.00"
	i, f, _ := strings.Cut(t, ".")
	if strings.Trim(i+f, "0") == "" && i != "" && len(f) <= 2 {
		return "0", true, true
	}
	return "", false, false
}

// ---------------------------------------------------------------------------------------------
// Izin & aksi yang diizinkan
// ---------------------------------------------------------------------------------------------

func isActive(status string) bool {
	return status == BatchScheduled || status == BatchSlaughtering || status == BatchCarcassRecoded
}

// BatchActions = izin × status (§5.3).
func BatchActions(p *auth.Principal, b *Batch) []string {
	a := []string{}
	if p.Can(PermSlaughterManage) {
		if isActive(b.Status) {
			a = append(a, "record_weight")
		}
		if b.Status == BatchSlaughtering || b.Status == BatchCarcassRecoded {
			a = append(a, "complete")
		}
		if b.Status == BatchScheduled && b.SlaughteredCount == 0 {
			a = append(a, "cancel")
		}
	}
	if p.Can(PermInventoryManage) && b.Status == BatchCompleted && b.ReceivableCount > 0 {
		a = append(a, "receive_to_cold_storage")
	}
	return a
}

// ItemActions = aksi per butir.
func ItemActions(p *auth.Principal, b *Batch, it *Item) []string {
	if !p.Can(PermSlaughterManage) || !isActive(b.Status) {
		return []string{}
	}
	if it.Status == ItemScheduled {
		return []string{"record_weight"}
	}
	return []string{"edit_weight"}
}

// StockActions = aksi stok (§5.15); semuanya butuh inventory.manage.
func StockActions(p *auth.Principal, ps *ProductStock) []string {
	a := []string{}
	if !p.Can(PermInventoryManage) {
		return a
	}
	if ps.WeightG > 0 {
		if ps.Location != nil {
			a = append(a, "move")
		} else {
			a = append(a, "place")
		}
	}
	a = append(a, "adjust")
	if ps.WeightG > 0 && StockStatus(ps) != StockReserved {
		a = append(a, "process")
	}
	return a
}

// CanSeeStockCost: HPP & nilai stok dibuka finance.view ATAU inventory.manage (kontrak §5.15 ⚠).
func CanSeeStockCost(p *auth.Principal) bool {
	return p.Can(PermFinanceView) || p.Can(PermInventoryManage)
}

// ---------------------------------------------------------------------------------------------
// Batch potong
// ---------------------------------------------------------------------------------------------

// ListBatchesQuery adalah parameter daftar batch yang sudah divalidasi.
type ListBatchesQuery struct {
	Status   []string
	From, To time.Time
	Asc      bool
	Limit    int
	Offset   int
}

var batchStatuses = map[string]bool{BatchScheduled: true, BatchSlaughtering: true, BatchCarcassRecoded: true, BatchCompleted: true, BatchCancelled: true}

func (s *Service) ListBatches(ctx context.Context, p *auth.Principal, q ListBatchesQuery) ([]Batch, int, BatchSummary, error) {
	for _, st := range q.Status {
		if !batchStatuses[st] {
			return nil, 0, BatchSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var (
		items []Batch
		total int
		sum   BatchSummary
	)
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		items, total, err = s.st.ListBatches(ctx, BatchFilter{FarmID: p.FarmID, Status: q.Status, From: q.From, To: q.To, Asc: q.Asc, Limit: q.Limit, Offset: q.Offset})
		if err != nil {
			return err
		}
		sum, err = s.st.BatchSummary(ctx, p.FarmID, s.today())
		return err
	})
	if err != nil {
		return nil, 0, sum, apperr.Internal(err)
	}
	return items, total, sum, nil
}

func (s *Service) GetBatch(ctx context.Context, p *auth.Principal, batchID string) (*Batch, error) {
	b, err := s.st.GetBatch(ctx, p.FarmID, batchID, false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		return nil, apperr.NotFound()
	}
	return b, nil
}

// CreateBatchInput adalah isian Jadwalkan Potong.
type CreateBatchInput struct {
	SlaughterDate string
	Reason        string
	Note          string
	LivestockIDs  []string
}

func (s *Service) CreateBatch(ctx context.Context, p *auth.Principal, in CreateBatchInput) (*Batch, error) {
	var v apperr.Validation
	date, derr := httpx.ParseDate(in.SlaughterDate)
	if derr != nil {
		v.Add("slaughter_date", apperr.FieldRequired, "Tanggal potong wajib diisi.")
	}
	if in.Reason != ReasonSale && in.Reason != ReasonSick {
		v.Add("reason", apperr.FieldInvalid, "Alasan potong tidak dikenal.")
	}
	if tooLong(in.Note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	switch {
	case len(in.LivestockIDs) == 0:
		v.Add("livestock_ids", apperr.FieldRequired, "Pilih minimal satu ternak untuk dijadwalkan potong.")
	case len(in.LivestockIDs) > MaxBatchHeads:
		v.Add("livestock_ids", apperr.FieldTooLarge, "Maksimal 200 ternak dalam satu batch potong.")
	}
	seen := map[string]bool{}
	for i, lid := range in.LivestockIDs {
		if seen[lid] {
			v.Add(fmt.Sprintf("livestock_ids.%d", i), apperr.FieldDuplicate, "Ternak yang sama dipilih lebih dari sekali.")
		}
		seen[lid] = true
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "slaughter_date"); err != nil {
		return nil, err
	}

	infos, err := s.live.Get(ctx, p.FarmID, in.LivestockIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var missing []apperr.Field
	for i, lid := range in.LivestockIDs {
		if _, ok := infos[lid]; !ok {
			missing = append(missing, apperr.Field{Field: fmt.Sprintf("livestock_ids.%d", i), Code: apperr.FieldNotFound, Message: "Ternak tidak ditemukan."})
		}
	}
	if len(missing) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, "Ternak tidak ditemukan.", missing...)
	}
	locked, err := s.st.LockedLivestock(ctx, p.FarmID, in.LivestockIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var na apperr.Validation
	for i, lid := range in.LivestockIDs {
		inf := infos[lid]
		ok := inf.Status == LivestockActive || (in.Reason == ReasonSick && (inf.Status == LivestockSick || inf.Status == LivestockQuarantine))
		if _, l := locked[lid]; l || !ok {
			na.Add(fmt.Sprintf("livestock_ids.%d", i), apperr.FieldNotAllowed, fmt.Sprintf("Ternak %s tidak tersedia untuk dipotong.", inf.Eartag))
		}
	}
	if err := na.Err(); err != nil {
		return nil, err
	}

	now := s.now()
	b := &Batch{ID: newID(), FarmID: p.FarmID, SlaughterDate: date, Reason: in.Reason, Note: strings.TrimSpace(in.Note),
		CreatedBy: Ref{ID: p.UserID, Name: p.Name}, CreatedAt: now}
	items := make([]Item, 0, len(in.LivestockIDs))
	for _, lid := range in.LivestockIDs {
		inf := infos[lid]
		lw := inf.LastWeightG
		var lwp *int64
		if lw > 0 {
			lwp = &lw
		}
		items = append(items, Item{ID: newID(), LivestockID: lid, Eartag: inf.Eartag, PenName: inf.PenName, BlockName: inf.BlockName, LastWeightG: lwp})
	}
	if err := s.st.InsertBatch(ctx, b, items); err != nil {
		if db.IsUnique(err, "slaughter_batch_items_active_livestock_key") {
			// Kalah balapan dengan batch lain yang memuat ternak yang sama.
			return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
				apperr.Field{Field: "livestock_ids", Code: apperr.FieldNotAllowed, Message: "Ada ternak yang tidak tersedia untuk dipotong."})
		}
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "slaughter_batch.create", "slaughter_batch", b.ID, map[string]any{"number": b.Number, "head_count": len(items), "reason": b.Reason}); err != nil {
		return nil, err
	}
	return s.GetBatch(ctx, p, b.ID)
}

// RecordInput adalah isian Input Bobot Potong.
type RecordInput struct {
	ItemID      string
	LiveG       int64
	CarcassG    int64
	ItemVersion *int
}

// RecordResult adalah hasil record-weight.
type RecordResult struct {
	Item       Item
	Batch      *Batch
	NextItemID string
	Warnings   []Warning
}

const msgWeightRequired = "Bobot hidup dan bobot karkas wajib diisi, lebih dari 0."

func (s *Service) RecordWeight(ctx context.Context, p *auth.Principal, batchID string, in RecordInput) (*RecordResult, error) {
	b, err := s.st.GetBatch(ctx, p.FarmID, batchID, true)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		return nil, apperr.NotFound()
	}
	if b.Status == BatchCompleted || b.Status == BatchCancelled {
		return nil, apperr.StateConflict("Batch potong sudah selesai atau dibatalkan.")
	}
	var v apperr.Validation
	var it *Item
	if in.ItemID != "" {
		if it, err = s.st.GetItem(ctx, b.ID, in.ItemID, true); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if it == nil {
		v.Add("item_id", apperr.FieldNotFound, "Ternak tidak ada di batch ini.")
	}
	weightErr := func(field string, w int64) {
		switch {
		case w == 0:
			v.Add(field, apperr.FieldRequired, msgWeightRequired)
		case w < 0:
			v.Add(field, apperr.FieldTooSmall, msgWeightRequired)
		}
	}
	weightErr("live_weight_g", in.LiveG)
	weightErr("carcass_weight_g", in.CarcassG)
	if in.LiveG > 0 && in.CarcassG > in.LiveG {
		v.Add("carcass_weight_g", apperr.FieldOutOfRange, "Bobot karkas tidak boleh melebihi bobot hidup.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if in.LiveG > MaxWeightG {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Bobot di luar batas yang wajar.",
			apperr.Field{Field: "live_weight_g", Code: apperr.FieldOutOfRange, Message: "Bobot di luar batas yang wajar."})
	}
	if err := s.checkPeriod(ctx, p.FarmID, b.SlaughterDate, "slaughter_date"); err != nil {
		return nil, err
	}
	// Versi butir: wajib untuk Edit; Isi pada butir yang sudah dipotong tanpa versi = basi.
	if it.Status == ItemSlaughtered {
		if in.ItemVersion == nil || *in.ItemVersion != it.Version {
			return nil, apperr.StaleVersion()
		}
	} else if in.ItemVersion != nil && *in.ItemVersion != it.Version {
		return nil, apperr.StaleVersion()
	}

	if it.Status == ItemScheduled {
		car, err := s.st.InsertCarcass(ctx, p.FarmID, b, it, in.LiveG, in.CarcassG)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if err := s.st.MarkItemSlaughtered(ctx, it.ID, car.ID, in.LiveG, in.CarcassG); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := s.live.MarkSlaughtered(ctx, p.FarmID, SlaughterExit{LivestockID: it.LivestockID, BatchID: b.ID, BatchNumber: b.Number,
			Date: b.SlaughterDate, LiveWeightG: in.LiveG, ActorID: p.UserID}); err != nil {
			return nil, apperr.Internal(err)
		}
		status := BatchSlaughtering
		if b.SlaughteredCount+1 >= b.HeadCount {
			status = BatchCarcassRecoded
		}
		if err := s.st.SetBatchStatus(ctx, b.ID, status); err != nil {
			return nil, apperr.Internal(err)
		}
	} else {
		cs, err := s.st.CarcassStatusOfItem(ctx, it.ID)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if cs != "" && cs != CarcassFresh {
			return nil, apperr.StateConflict("Karkas sudah diterima ke cold storage, bobot tidak dapat diubah.")
		}
		if err := s.st.UpdateItemWeights(ctx, it.ID, in.LiveG, in.CarcassG); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := s.live.UpdateSlaughterWeight(ctx, p.FarmID, it.LivestockID, b.ID, in.LiveG); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := s.st.SetBatchStatus(ctx, b.ID, b.Status); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	if err := s.audit(ctx, "slaughter_batch.record_weight", "slaughter_batch", b.ID, map[string]any{
		"eartag": it.Eartag, "live_weight_g": in.LiveG, "carcass_weight_g": in.CarcassG, "edit": it.Status == ItemSlaughtered}); err != nil {
		return nil, err
	}

	nb, err := s.st.GetBatch(ctx, p.FarmID, b.ID, false)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	ni, err := s.st.GetItem(ctx, b.ID, it.ID, false)
	if err != nil || ni == nil {
		return nil, apperr.Internal(fmt.Errorf("butir hilang: %v", err))
	}
	next, err := s.st.NextItemID(ctx, b.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	res := &RecordResult{Item: *ni, Batch: nb, NextItemID: next}
	if s.unusual(it, in) {
		res.Warnings = append(res.Warnings, Warning{"weight_unusual", "Bobot tersimpan, tetapi berbeda jauh dari bobot terakhir. Periksa kembali."})
	}
	return res, nil
}

func (s *Service) unusual(it *Item, in RecordInput) bool {
	if it.LastWeightG != nil && *it.LastWeightG > 0 {
		diff := in.LiveG - *it.LastWeightG
		if diff < 0 {
			diff = -diff
		}
		if diff*100 > *it.LastWeightG*int64(s.cfg.UnusualDeviationPercent) {
			return true
		}
	}
	y := yieldPercent(in.CarcassG, in.LiveG)
	return y < float64(s.cfg.MinYieldPercent) || y > float64(s.cfg.MaxYieldPercent)
}

// CompleteInput adalah isian sheet Selesaikan Batch Potong.
type CompleteInput struct {
	FeePerHead *int64
	Note       string
	Version    *int
}

const maxMoney = 999_999_999_999

func (s *Service) CompleteBatch(ctx context.Context, p *auth.Principal, batchID string, in CompleteInput) (*Batch, error) {
	var v apperr.Validation
	if in.FeePerHead != nil && *in.FeePerHead < 0 {
		v.Add("service_fee_per_head_amount", apperr.FieldTooSmall, "Jasa potong per ekor tidak boleh negatif.")
	}
	if tooLong(in.Note) {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if in.Version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	b, err := s.st.GetBatch(ctx, p.FarmID, batchID, true)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		return nil, apperr.NotFound()
	}
	if b.Version != *in.Version {
		return nil, apperr.StaleVersion()
	}
	if (b.Status != BatchSlaughtering && b.Status != BatchCarcassRecoded) || b.SlaughteredCount == 0 {
		return nil, apperr.StateConflict("Batch belum dapat diselesaikan.")
	}
	var fee int64
	if in.FeePerHead != nil {
		fee = *in.FeePerHead
	}
	if fee > 0 && fee > maxMoney/int64(b.SlaughteredCount) {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "service_fee_per_head_amount", Code: apperr.FieldTooLarge, Message: "Jasa potong terlalu besar."})
	}
	if fee > 0 {
		if err := s.checkPeriod(ctx, p.FarmID, b.SlaughterDate, "slaughter_date"); err != nil {
			return nil, err
		}
	}
	if _, err := s.st.ReleasePendingItems(ctx, b.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.st.DeactivateItems(ctx, b.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	b.CompletionNote = strings.TrimSpace(in.Note)
	if fee > 0 {
		total := fee * int64(b.SlaughteredCount)
		b.FeePerHead, b.FeeTotal = &fee, &total
		expID, expNum, err := postSlaughterCost(ctx, s.d.Q(ctx), b, total)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		b.Cost = &NumRef{ID: expID, Number: expNum}
	} else {
		b.FeePerHead, b.FeeTotal, b.Cost = nil, nil, nil
	}
	if err := s.st.CompleteBatch(ctx, b, s.now()); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "slaughter_batch.complete", "slaughter_batch", b.ID, map[string]any{"number": b.Number, "slaughtered_count": b.SlaughteredCount}); err != nil {
		return nil, err
	}
	return s.GetBatch(ctx, p, b.ID)
}

func (s *Service) CancelBatch(ctx context.Context, p *auth.Principal, batchID, reason string, version *int) (*Batch, error) {
	var v apperr.Validation
	if tooLong(reason) {
		v.Add("reason", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	b, err := s.st.GetBatch(ctx, p.FarmID, batchID, true)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if b == nil {
		return nil, apperr.NotFound()
	}
	if b.Version != *version {
		return nil, apperr.StaleVersion()
	}
	if b.Status != BatchScheduled || b.SlaughteredCount > 0 {
		return nil, apperr.StateConflict("Batch tidak dapat dibatalkan karena sudah ada ternak yang dipotong.")
	}
	if err := s.st.DeactivateItems(ctx, b.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.st.CancelBatch(ctx, b.ID, strings.TrimSpace(reason), s.now()); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.audit(ctx, "slaughter_batch.cancel", "slaughter_batch", b.ID, map[string]any{"number": b.Number}); err != nil {
		return nil, err
	}
	return s.GetBatch(ctx, p, b.ID)
}
