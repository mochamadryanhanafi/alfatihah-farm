package mitra

import (
	"context"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/db"
)

// StatsLivestock membungkus keuangan.Livestock agar ContractStats memakai keterkaitan ternak-kontrak eksplisit
// (partner_contract_livestock) untuk kontrak yang dibuat/diubah lewat API ini; kontrak lama tetap memakai jendela
// tanggal dari port bawaan (adaptor ternak). PartnerPositions dan ListActive diteruskan apa adanya.
//
// KOORDINATOR: pasang di keuanganDeps agar GET /v1/partners/{id}/contracts konsisten dengan respons tulis, mis.
//
//	dd.Livestock = mitra.NewStatsLivestock(d, dd.Livestock)
type StatsLivestock struct {
	d     *db.DB
	inner keuangan.Livestock
}

// NewStatsLivestock membuat pembungkus; inner nil diganti keuangan.NoPorts.
func NewStatsLivestock(d *db.DB, inner keuangan.Livestock) *StatsLivestock {
	if inner == nil {
		inner = keuangan.NoPorts{}
	}
	return &StatsLivestock{d: d, inner: inner}
}

func (w *StatsLivestock) PartnerPositions(ctx context.Context, farmID string, ids []string) (map[string]keuangan.LivestockPosition, error) {
	return w.inner.PartnerPositions(ctx, farmID, ids)
}

func (w *StatsLivestock) ListActive(ctx context.Context, farmID, partnerID string, q keuangan.LivestockQuery) ([]keuangan.PartnerLivestock, int, error) {
	return w.inner.ListActive(ctx, farmID, partnerID, q)
}

// ContractStats: kontrak eksplisit dari keterkaitan; sisanya dari port bawaan.
func (w *StatsLivestock) ContractStats(ctx context.Context, farmID string, contractIDs []string) (map[string]keuangan.ContractLivestock, error) {
	q := w.d.Q(ctx)
	rows, err := q.Query(ctx, `SELECT id::text FROM partner_contracts WHERE farm_id = $1 AND explicit_livestock AND id = ANY($2::uuid[])`, farmID, validIDs(contractIDs))
	if err != nil {
		return nil, err
	}
	var explicit, rest []string
	isExplicit := map[string]bool{}
	for rows.Next() {
		var cid string
		if err := rows.Scan(&cid); err != nil {
			rows.Close()
			return nil, err
		}
		isExplicit[cid] = true
		explicit = append(explicit, cid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, c := range contractIDs {
		if !isExplicit[c] {
			rest = append(rest, c)
		}
	}
	out := map[string]keuangan.ContractLivestock{}
	if len(rest) > 0 {
		m, err := w.inner.ContractStats(ctx, farmID, rest)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			out[k] = v
		}
	}
	if len(explicit) > 0 {
		m, err := LinkedContractStats(ctx, q, farmID, explicit)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			out[k] = v
		}
	}
	return out, nil
}

func validIDs(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if len(s) == 36 {
			out = append(out, s)
		}
	}
	return out
}
