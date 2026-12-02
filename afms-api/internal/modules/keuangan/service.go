package keuangan

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Service memuat aturan bisnis modul (semua endpoint baca-saja).
type Service struct {
	st   *Store
	deps Deps
	Now  func() time.Time
}

// NewService membuat Service. Port yang nil diganti NoPorts.
func NewService(st *Store, deps Deps) *Service {
	if deps.Livestock == nil {
		deps.Livestock = NoPorts{}
	}
	if deps.Pens == nil {
		deps.Pens = NoPorts{}
	}
	if deps.Products == nil {
		deps.Products = NoPorts{}
	}
	return &Service{st: st, deps: deps, Now: time.Now}
}

func internal(err error) error { return apperr.Internal(err) }

func badCursor() error { return apperr.BadRequest("Parameter cursor tidak valid.") }

func validDate(s string) bool {
	_, err := httpx.ParseDate(s)
	return err == nil
}

// ---- Pendapatan --------------------------------------------------------------------------------------------

func (s *Service) ListRevenues(ctx context.Context, p *auth.Principal, f RevenueFilter) ([]Revenue, int, RevenueSummary, error) {
	f.FarmID = p.FarmID
	for _, st := range f.Status {
		if st != StatusPosted && st != StatusVoid {
			return nil, 0, RevenueSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	switch f.Sort {
	case "", "-date", "date", "-number", "number":
	default:
		return nil, 0, RevenueSummary{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	if f.After.Number != "" && (len(f.After.Number) > 40 || (strings.HasSuffix(f.Sort, "date") || f.Sort == "") && !validDate(f.After.Date)) {
		return nil, 0, RevenueSummary{}, badCursor()
	}
	items, total, sum, err := s.st.ListRevenues(ctx, f)
	if err != nil {
		return nil, 0, RevenueSummary{}, internal(err)
	}
	return items, total, sum, nil
}

// ---- Profitabilitas ----------------------------------------------------------------------------------------

func marginPercent(profit, revenue int64) *float64 {
	if revenue == 0 {
		return nil
	}
	m := math.Round(float64(profit)/float64(revenue)*1000) / 10
	return &m
}

// Profitability menghitung pendapatan − biaya (posted) per kandang atau per kelompok produk.
func (s *Service) Profitability(ctx context.Context, p *auth.Principal, view string, from, to time.Time) ([]ProfitRow, ProfitSummary, error) {
	if view == "" {
		view = ViewPen
	}
	if view != ViewPen && view != ViewProduct {
		return nil, ProfitSummary{}, apperr.BadRequest("Parameter view tidak dikenal.")
	}
	rev, err := s.st.RevenueBy(ctx, p.FarmID, view, from, to)
	if err != nil {
		return nil, ProfitSummary{}, internal(err)
	}
	cost, err := s.st.CostBy(ctx, p.FarmID, view, from, to)
	if err != nil {
		return nil, ProfitSummary{}, internal(err)
	}

	var rows []ProfitRow
	if view == ViewPen {
		rows, err = s.penRows(ctx, p.FarmID, rev, cost)
	} else {
		rows, err = s.productRows(ctx, p.FarmID, rev, cost)
	}
	if err != nil {
		return nil, ProfitSummary{}, err
	}
	var sum ProfitSummary
	for i := range rows {
		r := &rows[i]
		r.ProfitAmount = r.RevenueAmount - r.CostAmount
		r.MarginPercent = marginPercent(r.ProfitAmount, r.RevenueAmount)
		sum.RevenueAmount += r.RevenueAmount
		sum.CostAmount += r.CostAmount
	}
	sum.ProfitAmount = sum.RevenueAmount - sum.CostAmount
	sum.MarginPercent = marginPercent(sum.ProfitAmount, sum.RevenueAmount)
	return rows, sum, nil
}

func (s *Service) penRows(ctx context.Context, farmID string, rev, cost map[string]int64) ([]ProfitRow, error) {
	ids := map[string]bool{}
	for k := range rev {
		if k != "" {
			ids[k] = true
		}
	}
	for k := range cost {
		if k != "" {
			ids[k] = true
		}
	}
	idList := make([]string, 0, len(ids))
	for k := range ids {
		idList = append(idList, k)
	}
	infos, err := s.deps.Pens.PenInfos(ctx, farmID, idList)
	if err != nil {
		return nil, internal(err)
	}
	var rows []ProfitRow
	for _, pid := range idList {
		r := ProfitRow{Name: "Kandang", PenID: pid, RevenueAmount: rev[pid], CostAmount: cost[pid]}
		if in, ok := infos[pid]; ok {
			r.Name = in.Name
			hc := in.HeadCount
			r.HeadCount = &hc
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := strings.ToLower(rows[i].Name), strings.ToLower(rows[j].Name)
		if a != b {
			return a < b
		}
		return rows[i].PenID < rows[j].PenID
	})
	if rev[""] != 0 || cost[""] != 0 { // selalu terakhir
		rows = append(rows, ProfitRow{Name: "Tanpa kandang (umum)", RevenueAmount: rev[""], CostAmount: cost[""]})
	}
	return rows, nil
}

func (s *Service) productRows(ctx context.Context, farmID string, rev, cost map[string]int64) ([]ProfitRow, error) {
	// Biaya dialokasikan ke kelompok lewat product_id (port Produk); sisanya "Tanpa produk (umum)".
	var pids []string
	for k := range cost {
		if k != "" {
			pids = append(pids, k)
		}
	}
	groups, err := s.deps.Products.ProductGroups(ctx, farmID, pids)
	if err != nil {
		return nil, internal(err)
	}
	costByGroup := map[string]int64{}
	var unallocated int64
	for k, v := range cost {
		if g, ok := groups[k]; ok && k != "" && validGroup(g) {
			costByGroup[g] += v
		} else {
			unallocated += v
		}
	}
	var rows []ProfitRow
	for _, g := range ProductGroups {
		if rev[g] == 0 && costByGroup[g] == 0 {
			continue
		}
		rows = append(rows, ProfitRow{Name: productGroupName[g], ProductGroup: g, RevenueAmount: rev[g], CostAmount: costByGroup[g]})
	}
	if unallocated != 0 {
		rows = append(rows, ProfitRow{Name: "Tanpa produk (umum)", CostAmount: unallocated})
	}
	return rows, nil
}

// ---- Mitra ---------------------------------------------------------------------------------------------------

func (s *Service) ListPartners(ctx context.Context, p *auth.Principal, f PartnerFilter) ([]Partner, int, PartnerSummary, error) {
	f.FarmID = p.FarmID
	for _, st := range f.Status {
		if st != PartnerActive && st != PartnerSettled {
			return nil, 0, PartnerSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	if f.After.ID != "" && !isUUID(f.After.ID) {
		return nil, 0, PartnerSummary{}, badCursor()
	}
	items, total, err := s.st.ListPartners(ctx, f)
	if err != nil {
		return nil, 0, PartnerSummary{}, internal(err)
	}
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	pos, err := s.deps.Livestock.PartnerPositions(ctx, p.FarmID, ids)
	if err != nil {
		return nil, 0, PartnerSummary{}, internal(err)
	}
	for i := range items {
		applyPosition(&items[i], pos[items[i].ID])
	}

	// Ringkasan tidak mengikuti q/status.
	allIDs, liability, err := s.st.PartnerOverview(ctx, p.FarmID)
	if err != nil {
		return nil, 0, PartnerSummary{}, internal(err)
	}
	allPos, err := s.deps.Livestock.PartnerPositions(ctx, p.FarmID, allIDs)
	if err != nil {
		return nil, 0, PartnerSummary{}, internal(err)
	}
	sum := PartnerSummary{PartnerCount: len(allIDs), LiabilityAmount: liability}
	for _, id := range allIDs {
		sum.LivestockInStockCount += allPos[id].InStockCount
	}
	return items, total, sum, nil
}

func applyPosition(pt *Partner, pos LivestockPosition) {
	pt.Position = pos
	pt.ActiveLivestockCount = pos.InStockCount
	pt.PenNames = pos.PenNames
	if pt.PenNames == nil {
		pt.PenNames = []string{}
	}
}

// GetPartner mengembalikan mitra (404 bila bukan milik farm ini).
func (s *Service) GetPartner(ctx context.Context, p *auth.Principal, partnerID string) (*Partner, error) {
	if !isUUID(partnerID) {
		return nil, apperr.NotFound()
	}
	pt, err := s.st.GetPartner(ctx, p.FarmID, partnerID)
	if err != nil {
		return nil, internal(err)
	}
	if pt == nil {
		return nil, apperr.NotFound()
	}
	pos, err := s.deps.Livestock.PartnerPositions(ctx, p.FarmID, []string{pt.ID})
	if err != nil {
		return nil, internal(err)
	}
	applyPosition(pt, pos[pt.ID])
	return pt, nil
}

func (s *Service) requirePartner(ctx context.Context, p *auth.Principal, partnerID string) error {
	if !isUUID(partnerID) {
		return apperr.NotFound()
	}
	ok, err := s.st.PartnerExists(ctx, p.FarmID, partnerID)
	if err != nil {
		return internal(err)
	}
	if !ok {
		return apperr.NotFound()
	}
	return nil
}

func (s *Service) ListPartnerLivestock(ctx context.Context, p *auth.Principal, partnerID string, q LivestockQuery) ([]PartnerLivestock, int, error) {
	if err := s.requirePartner(ctx, p, partnerID); err != nil {
		return nil, 0, err
	}
	items, total, err := s.deps.Livestock.ListActive(ctx, p.FarmID, partnerID, q)
	if err != nil {
		return nil, 0, internal(err)
	}
	return items, total, nil
}

func (s *Service) ListContracts(ctx context.Context, p *auth.Principal, partnerID string, after ContractCursor, limit int) ([]Contract, int, error) {
	if err := s.requirePartner(ctx, p, partnerID); err != nil {
		return nil, 0, err
	}
	if after.ID != "" && (!isUUID(after.ID) || !validDate(after.Date)) {
		return nil, 0, badCursor()
	}
	items, total, err := s.st.ListContracts(ctx, p.FarmID, partnerID, after, limit)
	if err != nil {
		return nil, 0, internal(err)
	}
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	stats, err := s.deps.Livestock.ContractStats(ctx, p.FarmID, ids)
	if err != nil {
		return nil, 0, internal(err)
	}
	for i := range items {
		st := stats[items[i].ID]
		items[i].LivestockCount, items[i].ActiveLivestockCount, items[i].PenNames = st.Total, st.Active, st.PenNames
		if items[i].PenNames == nil {
			items[i].PenNames = []string{}
		}
	}
	return items, total, nil
}

// ListLedger menuntut finance.view DAN partner.view (router hanya menegakkan finance.view).
func (s *Service) ListLedger(ctx context.Context, p *auth.Principal, partnerID string, after LedgerCursor, limit int) (items []LedgerEntry, seqs []int64, total int, balance int64, err error) {
	if !p.Can(PermFinanceView) || !p.Can(PermPartnerView) {
		return nil, nil, 0, 0, apperr.Forbidden()
	}
	if err = s.requirePartner(ctx, p, partnerID); err != nil {
		return
	}
	if after.Seq != 0 && !validDate(after.Date) {
		return nil, nil, 0, 0, badCursor()
	}
	if items, seqs, err = s.st.ListLedger(ctx, p.FarmID, partnerID, after, limit); err != nil {
		return nil, nil, 0, 0, internal(err)
	}
	if balance, total, err = s.st.LedgerTotals(ctx, p.FarmID, partnerID); err != nil {
		return nil, nil, 0, 0, internal(err)
	}
	return items, seqs, total, balance, nil
}

// ---- Lookup --------------------------------------------------------------------------------------------------

func groupLabel(code string) string {
	for _, g := range ExpenseGroups {
		if g.Code == code {
			return g.Label
		}
	}
	return code
}

func (s *Service) LookupExpenseCategories(ctx context.Context, p *auth.Principal, group, q string, offset, limit int) ([]LookupItem, int, error) {
	if group != "" && groupLabel(group) == group {
		return nil, 0, apperr.BadRequest("Parameter group tidak dikenal.")
	}
	items, total, err := s.st.LookupExpenseCategories(ctx, p.FarmID, group, q, offset, limit)
	if err != nil {
		return nil, 0, internal(err)
	}
	for i := range items {
		items[i].Sublabel = groupLabel(items[i].Extra)
	}
	return items, total, nil
}

func (s *Service) LookupPartners(ctx context.Context, p *auth.Principal, status, q string, offset, limit int) ([]LookupItem, int, error) {
	if status == "" {
		status = PartnerActive
	}
	if status != PartnerActive && status != PartnerSettled {
		return nil, 0, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	items, total, err := s.st.LookupPartners(ctx, p.FarmID, status, q, offset, limit)
	if err != nil {
		return nil, 0, internal(err)
	}
	for i := range items {
		items[i].Sublabel = schemeLabel[items[i].Extra]
	}
	return items, total, nil
}

// RevenueAllowedActions (kontrak 07 §6.15): di periode TERTUTUP hanya "adjust" (period.adjust + finance.view);
// di periode terbuka "void" (finance.void + finance.view) hanya untuk pendapatan manual (data lama) berstatus posted.
func RevenueAllowedActions(p *auth.Principal, r *Revenue) []string {
	actions := []string{}
	if r.Status != StatusPosted || !p.CanSeeMoney() {
		return actions
	}
	if r.PeriodClosed {
		if p.Can("period.adjust") {
			actions = append(actions, "adjust")
		}
		return actions
	}
	if r.Source == SourceManual && p.Can("finance.void") {
		actions = append(actions, "void")
	}
	return actions
}
