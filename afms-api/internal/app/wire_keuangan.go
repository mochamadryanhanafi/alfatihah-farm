package app

import (
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "keuangan": Pendapatan (AFMS-603), Profitabilitas (AFMS-604), Mitra (AFMS-605/606),
// lookup kategori biaya & mitra. Biaya (§5.1) didaftarkan di app.go lewat paket expense.
//
// KOORDINATOR — saat integrasi:
//  1. Ganti keuanganDeps agar mengembalikan adaptor nyata untuk port keuangan.Livestock (Ternak),
//     keuangan.Pens (Kandang), dan keuangan.Products (Gudang/Penjualan). Selama belum, NoPorts dipakai:
//     mitra tampil tanpa ternak, baris Profitabilitas tab Kandang bernama "Kandang" tanpa populasi,
//     dan biaya beralokasi produk masuk baris "Tanpa produk (umum)".
//  2. Domain Penjualan memposting pendapatan lewat keuangan.PostRevenue(ctx, d.Q(ctx), keuangan.RevenueInput{…})
//     (idempoten per SourceRef) dan membatalkannya lewat keuangan.VoidRevenue.
var keuanganDeps = func(d *db.DB) keuangan.Deps { return keuangan.DefaultDeps() }

func registerKeuangan(w wireDeps) {
	svc := keuangan.NewService(keuangan.NewStore(w.DB), keuanganDeps(w.DB))
	h := keuangan.NewHandler(svc)

	w.Handle("GET", "/v1/revenues", h.ListRevenues)
	w.Handle("GET", "/v1/profitability", h.GetProfitability)
	w.Handle("GET", "/v1/partners", h.ListPartners)
	w.Handle("GET", "/v1/partners/{id}", h.GetPartner)
	w.Handle("GET", "/v1/partners/{id}/livestock", h.ListPartnerLivestock)
	w.Handle("GET", "/v1/partners/{id}/contracts", h.ListPartnerContracts)
	w.Handle("GET", "/v1/partners/{id}/ledger", h.ListPartnerLedger)
	w.Handle("GET", "/v1/lookups/expense-categories", h.LookupExpenseCategories)
	w.Handle("GET", "/v1/lookups/partners", h.LookupPartners)
}
