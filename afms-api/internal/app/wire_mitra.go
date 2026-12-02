package app

import (
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/modules/mitra"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen "mitra" (orkestrator tulis lintas domain): 15 endpoint tulis/ledger Mitra Web §10.1
// (docs/endpoints/07-web-admin.md §6.14). Bacaan mitra (daftar, detail, ternak, kontrak, ledger) tetap di
// wire_keuangan.go; paket mitra MEMANGGIL keuangan.Service (GetPartner) dan keuangan.PostLedger, tidak menulis
// ke tabel domain lain.
//
// KOORDINATOR — satu butir sambungan (opsional, tanpa ini perilaku tetap benar untuk kontrak lama/seed):
// pasang mitra.NewStatsLivestock di keuanganDeps agar GET /v1/partners/{id}/contracts menghitung ternak kontrak
// dari keterkaitan eksplisit (partner_contract_livestock) untuk kontrak yang dibuat lewat API ini.
// Lihat mitraKeuanganDeps di bawah.
func registerMitra(w wireDeps) {
	deps := keuanganDeps(w.DB)
	kg := keuangan.NewService(keuangan.NewStore(w.DB), deps)
	svc := mitra.NewService(w.DB, kg, deps.Livestock)
	h := mitra.NewHandler(svc)

	w.Handle("POST", "/v1/partners", h.CreatePartner)
	w.Handle("PATCH", "/v1/partners/{id}", h.UpdatePartner)

	w.Handle("POST", "/v1/partners/{id}/contracts", h.CreateContract)
	w.Handle("PATCH", "/v1/partners/{id}/contracts/{contract_id}", h.UpdateContract)
	w.Handle("POST", "/v1/partners/{id}/contracts/{contract_id}/complete", h.CompleteContract)

	w.Handle("GET", "/v1/partners/{id}/claims", h.ListClaims)
	w.Handle("POST", "/v1/partners/{id}/claims", h.CreateClaim)
	w.Handle("PATCH", "/v1/partners/{id}/claims/{claim_id}", h.UpdateClaim)
	w.Handle("POST", "/v1/partners/{id}/claims/{claim_id}/resolve", h.ResolveClaim)

	w.Handle("GET", "/v1/partners/{id}/settlements", h.ListSettlements)
	w.Handle("POST", "/v1/partners/{id}/settlements/preview", h.PreviewSettlement)
	w.Handle("POST", "/v1/partners/{id}/settlements", h.CreateSettlement)
	w.Handle("POST", "/v1/partners/{id}/settlements/{settlement_id}/approve", h.ApproveSettlement)
	w.Handle("POST", "/v1/partners/{id}/settlements/{settlement_id}/pay", h.PaySettlement)
	w.Handle("POST", "/v1/partners/{id}/settlements/{settlement_id}/cancel", h.CancelSettlement)
}

// mitraKeuanganDeps membungkus Deps keuangan: ContractStats memakai keterkaitan ternak-kontrak eksplisit.
// Dipakai koordinator di keuanganDeps (mis. `keuanganDeps = func(d *db.DB) keuangan.Deps { return mitraKeuanganDeps(d, base(d)) }`).
func mitraKeuanganDeps(d *db.DB, dd keuangan.Deps) keuangan.Deps {
	dd.Livestock = mitra.NewStatsLivestock(d, dd.Livestock)
	return dd
}
