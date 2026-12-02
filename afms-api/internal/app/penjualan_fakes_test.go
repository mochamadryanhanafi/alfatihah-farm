package app

import (
	"context"
	"strings"
	"sync"
	"time"

	"afms-api/internal/modules/penjualan"
)

// world adalah "dunia" fake untuk port lintas domain Penjualan.
type world struct {
	mu        sync.Mutex
	livestock map[string]*penjualan.LivestockInfo
	stocks    map[string]*penjualan.WeightStock
	units     map[string]*penjualan.UnitProduct
	carcasses map[string]*penjualan.CarcassInfo
	// efek
	soldLivestock []string
	soldCarcass   []string
	weighings     []string
	consumed      []penjualan.ConsumeInput
	revenue       []penjualan.RevenueEvent
	notes         []penjualan.Notification
	reserved      map[string]bool
	maxWeight     int64
}

func newWorld() *world {
	return &world{livestock: map[string]*penjualan.LivestockInfo{}, stocks: map[string]*penjualan.WeightStock{}, units: map[string]*penjualan.UnitProduct{},
		carcasses: map[string]*penjualan.CarcassInfo{}, reserved: map[string]bool{}, maxWeight: 200000}
}

func (w *world) ports() penjualan.Ports {
	return penjualan.Ports{Livestock: (*fLivestock)(w), Products: (*fProducts)(w), Carcasses: (*fCarcasses)(w), Revenue: (*fMisc)(w), Notifier: (*fMisc)(w), Files: (*fMisc)(w)}
}

type fLivestock world

func (f *fLivestock) Get(_ context.Context, _, id, basis string) (*penjualan.LivestockInfo, error) {
	l := f.livestock[id]
	if l == nil {
		return nil, nil
	}
	c := *l
	if basis == "per_head" {
		p := int64(1500000)
		c.DefaultPrice, c.DefaultPriceOf = &p, "ekor"
	}
	return &c, nil
}
func (f *fLivestock) ListAvailable(_ context.Context, _ string, fl penjualan.LivestockFilter) ([]penjualan.LivestockInfo, int, error) {
	ex := map[string]bool{}
	for _, id := range fl.ExcludeIDs {
		ex[id] = true
	}
	var out []penjualan.LivestockInfo
	for _, l := range f.livestock {
		if l.Sellable && !ex[l.ID] && (fl.Q == "" || strings.Contains(strings.ToLower(l.Eartag), strings.ToLower(fl.Q))) {
			out = append(out, *l)
		}
	}
	return out, len(out), nil
}
func (f *fLivestock) CheckWeight(_ context.Context, _, _ string, g int64) error {
	if g > f.maxWeight {
		return &penjualan.WeightRangeError{Message: "Bobot di luar batas wajar. Periksa kembali angka timbangan."}
	}
	return nil
}
func (f *fLivestock) RecordSaleWeighing(_ context.Context, _, id string, g int64, _ time.Time, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.weighings = append(f.weighings, id)
	return nil
}
func (f *fLivestock) MarkSold(_ context.Context, _, id string, _ time.Time, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.soldLivestock = append(f.soldLivestock, id)
	return nil
}

type fProducts world

func (f *fProducts) WeightStock(_ context.Context, _, id string, _ bool) (*penjualan.WeightStock, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s := f.stocks[id]; s != nil {
		c := *s
		return &c, nil
	}
	return nil, nil
}
func (f *fProducts) UnitProduct(_ context.Context, _, id string, _ bool) (*penjualan.UnitProduct, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if u := f.units[id]; u != nil {
		c := *u
		return &c, nil
	}
	return nil, nil
}
func (f *fProducts) ListWeightStocks(_ context.Context, _ string, fl penjualan.StockFilter) ([]penjualan.WeightStock, int, error) {
	var out []penjualan.WeightStock
	for _, s := range f.stocks {
		if s.PhysicalWeightG > 0 {
			out = append(out, *s)
		}
	}
	return out, len(out), nil
}
func (f *fProducts) ListUnitProducts(context.Context, string, string) ([]penjualan.UnitProduct, error) {
	var out []penjualan.UnitProduct
	for _, u := range f.units {
		out = append(out, *u)
	}
	return out, nil
}
func (f *fProducts) SetReserved(_ context.Context, _, id string, r bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reserved[id] = r
	return nil
}
func (f *fProducts) Consume(_ context.Context, _ string, in penjualan.ConsumeInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if in.StockID != "" {
		s := f.stocks[in.StockID]
		if s == nil || s.PhysicalWeightG < in.WeightG {
			name := ""
			if s != nil {
				name = s.Name
			}
			return &penjualan.InsufficientStockError{Name: name}
		}
		s.PhysicalWeightG -= in.WeightG
	} else {
		u := f.units[in.ProductID]
		if u == nil || u.PhysicalQty < in.Qty {
			return &penjualan.InsufficientStockError{Name: "produk"}
		}
		u.PhysicalQty -= in.Qty
	}
	f.consumed = append(f.consumed, in)
	return nil
}

type fCarcasses world

func (f *fCarcasses) Get(_ context.Context, _, id string) (*penjualan.CarcassInfo, error) {
	if c := f.carcasses[id]; c != nil {
		x := *c
		return &x, nil
	}
	return nil, nil
}
func (f *fCarcasses) ListAvailable(_ context.Context, _ string, fl penjualan.CarcassFilter) ([]penjualan.CarcassInfo, int, error) {
	ex := map[string]bool{}
	for _, id := range fl.ExcludeIDs {
		ex[id] = true
	}
	var out []penjualan.CarcassInfo
	for _, c := range f.carcasses {
		if !c.Sold && !ex[c.ID] {
			out = append(out, *c)
		}
	}
	return out, len(out), nil
}
func (f *fCarcasses) MarkSold(_ context.Context, _, id string, _ time.Time, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.carcasses[id]
	if c == nil || c.Sold {
		return &penjualan.InsufficientStockError{Name: "karkas"}
	}
	c.Sold = true
	f.soldCarcass = append(f.soldCarcass, id)
	return nil
}

type fMisc world

func (f *fMisc) PostRevenue(_ context.Context, ev penjualan.RevenueEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revenue = append(f.revenue, ev)
	return nil
}
func (f *fMisc) Notify(_ context.Context, n penjualan.Notification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notes = append(f.notes, n)
	return nil
}
func (f *fMisc) SignedURL(_ context.Context, _, id string, _ time.Duration) (string, error) {
	return "https://files.test/" + id, nil
}
