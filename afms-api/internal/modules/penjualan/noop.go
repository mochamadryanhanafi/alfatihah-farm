package penjualan

import (
	"context"
	"time"
)

// NoopPorts adalah "dunia kosong": tidak ada ternak/stok/karkas, efek keluar diabaikan. Dipakai sampai koordinator
// merakit adaptor sebenarnya di internal/app (wire_penjualan.go). Dengan ini modul tetap hidup — customer, jasa,
// baris custom/jasa, invoice, pembayaran, surat jalan manual berjalan penuh; baris ternak/produk/karkas ditolak
// dengan reference_not_found karena sumbernya memang belum terhubung.
func NoopPorts() Ports {
	return Ports{Livestock: noopLivestock{}, Products: noopProducts{}, Carcasses: noopCarcasses{}, Revenue: noopMisc{}, Notifier: noopMisc{}, Files: noopMisc{}}
}

type noopLivestock struct{}

func (noopLivestock) Get(context.Context, string, string, string) (*LivestockInfo, error) {
	return nil, nil
}
func (noopLivestock) ListAvailable(context.Context, string, LivestockFilter) ([]LivestockInfo, int, error) {
	return nil, 0, nil
}
func (noopLivestock) CheckWeight(context.Context, string, string, int64) error { return nil }
func (noopLivestock) RecordSaleWeighing(context.Context, string, string, int64, time.Time, string) error {
	return nil
}
func (noopLivestock) MarkSold(context.Context, string, string, time.Time, string) error { return nil }

type noopProducts struct{}

func (noopProducts) WeightStock(context.Context, string, string, bool) (*WeightStock, error) {
	return nil, nil
}
func (noopProducts) UnitProduct(context.Context, string, string, bool) (*UnitProduct, error) {
	return nil, nil
}
func (noopProducts) ListWeightStocks(context.Context, string, StockFilter) ([]WeightStock, int, error) {
	return nil, 0, nil
}
func (noopProducts) ListUnitProducts(context.Context, string, string) ([]UnitProduct, error) {
	return nil, nil
}
func (noopProducts) SetReserved(context.Context, string, string, bool) error { return nil }
func (noopProducts) Consume(context.Context, string, ConsumeInput) error     { return nil }

type noopCarcasses struct{}

func (noopCarcasses) Get(context.Context, string, string) (*CarcassInfo, error) { return nil, nil }
func (noopCarcasses) ListAvailable(context.Context, string, CarcassFilter) ([]CarcassInfo, int, error) {
	return nil, 0, nil
}
func (noopCarcasses) MarkSold(context.Context, string, string, time.Time, string) error { return nil }

type noopMisc struct{}

func (noopMisc) PostRevenue(context.Context, RevenueEvent) error { return nil }
func (noopMisc) Notify(context.Context, Notification) error      { return nil }
func (noopMisc) SignedURL(context.Context, string, string, time.Duration) (string, error) {
	return "", nil
}
