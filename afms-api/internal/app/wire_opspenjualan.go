package app

import (
	"afms-api/internal/modules/opspenjualan"
	"afms-api/internal/modules/penjualan"
)

// Dimiliki oleh agen modul "opspenjualan": orkestrator tulis lintas domain untuk batal/void/hapus-draft/revisi
// penjualan (docs/endpoints/07-web-admin.md §6.13) dan void biaya/pendapatan manual (§6.15) — 17 endpoint.
//
// Efek lintas domain memakai API publik paket domain (tanpa SQL tulis ke tabel domain lain bila service menyediakannya):
//   - Pendapatan  → miscRevenue (penjualan.Revenue): PostRevenue(issued) memperbarui, PostRevenue(cancelled) =
//     keuangan.VoidRevenue (menutup temuan "tidak ada pemancar event cancelled");
//   - Stok/karkas → gudang.Service.Inventory (Release reservasi, Return bobot, UnshipCarcass);
//   - Ternak      → ternak.Service.ReverseSaleExit (pengiriman berangkat lalu dibatalkan).
//
// Detail dokumen pada respons dibaca lewat rute GET aplikasi sendiri (w.router) dalam transaksi yang sama.
func registerOpsPenjualan(w wireDeps) {
	d := w.DB
	var rev penjualan.Revenue = miscRevenue{d: d}
	svc := opspenjualan.NewService(d, opspenjualan.Deps{
		Revenue: rev,
		Gudang:  GudangService(d),
		Ternak:  ateCoreOf(d).service(),
	})
	h := opspenjualan.NewHandler(svc, w.router)
	for _, b := range h.Bindings() {
		w.Handle(b.Method, b.Path, b.Fn)
	}
}
