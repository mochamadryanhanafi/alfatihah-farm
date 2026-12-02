package app

import (
	"sync"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "gudang". Rute: indeks endpoint docs/endpoints/04-pemotongan-gudang.md (24 endpoint).
// Seed dev ada di seed_gudang.go.

// gudangLivestock memegang adaptor port gudang.Livestock per basis data.
// TODO(integrasi): koordinator mengganti newGudangLivestock dengan adaptor modul Ternak/Kandang (SQL/pemanggilan
// modul sebenarnya). Selama belum, dipakai gudang.FakeLivestock (memori) agar modul dapat dites terisolasi.
var (
	gudangLivestock    sync.Map // *db.DB → gudang.Livestock
	newGudangLivestock = func(*db.DB) gudang.Livestock { return gudang.NewFakeLivestock() }
	gudangServices     sync.Map // *db.DB → *gudang.Service
)

// GudangService mengembalikan layanan gudang milik basis data itu (dipakai adaptor modul Penjualan:
// GudangService(d).Inventory()). nil bila registerGudang belum berjalan.
func GudangService(d *db.DB) *gudang.Service {
	if v, ok := gudangServices.Load(d); ok {
		return v.(*gudang.Service)
	}
	return nil
}

func registerGudang(w wireDeps) {
	live := newGudangLivestock(w.DB)
	gudangLivestock.Store(w.DB, live)
	svc := gudang.NewService(w.DB, live)
	gudangServices.Store(w.DB, svc)
	h := gudang.NewHandler(svc)

	w.Handle("GET", "/v1/slaughter-batches", h.ListBatches)
	w.Handle("POST", "/v1/slaughter-batches", h.CreateBatch)
	w.Handle("GET", "/v1/slaughter-batches/{id}", h.GetBatch)
	w.Handle("POST", "/v1/slaughter-batches/{id}/record-weight", h.RecordWeight)
	w.Handle("POST", "/v1/slaughter-batches/{id}/complete", h.CompleteBatch)
	w.Handle("POST", "/v1/slaughter-batches/{id}/cancel", h.CancelBatch)
	w.Handle("GET", "/v1/slaughter-batches/{id}/receivable-carcasses", h.ListReceivableCarcasses)
	w.Handle("GET", "/v1/carcasses", h.ListCarcasses)
	w.Handle("GET", "/v1/carcasses/{id}", h.GetCarcass)
	w.Handle("GET", "/v1/warehouses", h.ListWarehouses)
	w.Handle("GET", "/v1/warehouses/{id}", h.GetWarehouse)
	w.Handle("POST", "/v1/cold-storage-receipts", h.ReceiveCarcasses)
	w.Handle("POST", "/v1/cold-storage-receipts/manual", h.ReceiveManual)
	w.Handle("GET", "/v1/product-stocks", h.ListStocks)
	w.Handle("GET", "/v1/product-stocks/{id}", h.GetStock)
	w.Handle("GET", "/v1/product-stocks/{id}/movements", h.ListMovements)
	w.Handle("POST", "/v1/product-stocks/{id}/move", h.MoveStock)
	w.Handle("POST", "/v1/product-stocks/{id}/adjust", h.AdjustStock)
	w.Handle("POST", "/v1/product-stocks/{id}/process", h.ProcessStock)
	w.Handle("GET", "/v1/lookups/slaughter-candidates", h.SlaughterCandidates)
	w.Handle("GET", "/v1/lookups/receivable-slaughter-batches", h.LookupReceivableBatches)
	w.Handle("GET", "/v1/lookups/warehouses", h.LookupWarehouses)
	w.Handle("GET", "/v1/lookups/storage-locations", h.LookupLocations)
	w.Handle("GET", "/v1/lookups/product-types", h.LookupProductTypes)
}
