package expense

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// Memory adalah adaptor di memori untuk Repo, Periods, dan Refs (pengembangan & uji).
// Peta rujukan diisi langsung oleh seed/uji; kunci = ID (atau EARTAG huruf besar untuk Livestock).
type Memory struct {
	mu    sync.RWMutex
	items map[string]*Expense
	seq   map[string]int // farm|YYYY-MM → urutan terakhir

	Categories map[string]Category
	Suppliers  map[string]Ref
	Pens       map[string]Ref
	Partners   map[string]Ref
	Products   map[string]Ref
	Livestock  map[string]LivestockRef
	Closed     map[string]bool // "farmID|YYYY-MM" → periode ditutup
}

// NewMemory mengembalikan Deps berisi satu Memory untuk ketiga port.
func NewMemory() Deps {
	m := &Memory{
		items: map[string]*Expense{}, seq: map[string]int{},
		Categories: map[string]Category{}, Suppliers: map[string]Ref{}, Pens: map[string]Ref{},
		Partners: map[string]Ref{}, Products: map[string]Ref{}, Livestock: map[string]LivestockRef{},
		Closed: map[string]bool{},
	}
	return Deps{Repo: m, Periods: m, Refs: m}
}

func (m *Memory) List(_ context.Context, f Filter) ([]Expense, int, Summary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q := strings.ToLower(f.Q)
	// base = cocok semua saringan kecuali group dan status.
	match := func(e *Expense) bool {
		if e.FarmID != f.FarmID {
			return false
		}
		if !f.From.IsZero() && e.Date.Before(f.From) || !f.To.IsZero() && e.Date.After(f.To) {
			return false
		}
		if f.CategoryID != "" && e.Category.ID != f.CategoryID {
			return false
		}
		if f.PenID != "" && (e.Allocation.Pen == nil || e.Allocation.Pen.ID != f.PenID) {
			return false
		}
		if f.SupplierID != "" && (e.Supplier == nil || e.Supplier.ID != f.SupplierID) {
			return false
		}
		if q != "" {
			hay := e.Number + " " + e.Description
			if e.Allocation.Livestock != nil {
				hay += " " + e.Allocation.Livestock.Eartag
			}
			if !strings.Contains(strings.ToLower(hay), q) {
				return false
			}
		}
		return true
	}

	var rows []Expense
	var sum Summary
	groups := map[string]*GroupTotal{}
	var postedAll int64
	for _, e := range m.items {
		if !match(e) {
			continue
		}
		if e.Status == StatusPosted {
			g := groups[e.Category.Group]
			if g == nil {
				g = &GroupTotal{Group: e.Category.Group}
				groups[e.Category.Group] = g
			}
			g.TotalAmount += e.Amount
			g.Count++
			postedAll += e.Amount
		}
		if f.Group != "" && e.Category.Group != f.Group {
			continue
		}
		sum.RowCount++
		if e.Status == StatusPosted {
			sum.TotalAmount += e.Amount
		}
		if len(f.Status) > 0 && !contains(f.Status, e.Status) {
			continue
		}
		rows = append(rows, *e)
	}
	for _, g := range groups {
		if g.TotalAmount == 0 {
			continue
		}
		if postedAll > 0 {
			g.SharePercent = math.Round(float64(g.TotalAmount)*1000/float64(postedAll)) / 10
		}
		sum.Groups = append(sum.Groups, *g)
	}
	sort.Slice(sum.Groups, func(i, j int) bool { return sum.Groups[i].TotalAmount > sum.Groups[j].TotalAmount })

	// Terbaru di atas; nomor dokumen sebagai pengikat urutan yang stabil.
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].Date.Equal(rows[j].Date) {
			return rows[i].Date.After(rows[j].Date)
		}
		return rows[i].Number > rows[j].Number
	})
	start := 0
	if f.AfterID != "" {
		for i, e := range rows {
			if e.ID == f.AfterID {
				start = i + 1
				break
			}
		}
	}
	end := min(start+f.Limit, len(rows))
	return rows[start:end], len(rows), sum, nil
}

func (m *Memory) Get(_ context.Context, farmID, id string) (*Expense, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.items[id]
	if !ok || e.FarmID != farmID {
		return nil, nil
	}
	c := *e
	return &c, nil
}

func (m *Memory) Create(_ context.Context, e *Expense) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := e.FarmID + "|" + e.Date.Format("2006-01")
	m.seq[key]++
	e.Number = fmt.Sprintf("BIAYA-%s-%04d", e.Date.Format("2006-01"), m.seq[key])
	c := *e
	m.items[e.ID] = &c
	return nil
}

func (m *Memory) Update(_ context.Context, e *Expense, expectVersion int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.items[e.ID]
	if !ok || cur.Version != expectVersion {
		return false, nil
	}
	c := *e
	c.Version = expectVersion + 1
	m.items[e.ID] = &c
	return true, nil
}

func (m *Memory) IsClosed(_ context.Context, farmID string, date time.Time) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Closed[farmID+"|"+date.Format("2006-01")], nil
}

func (m *Memory) Category(_ context.Context, _ string, id string) (*Category, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if c, ok := m.Categories[id]; ok {
		return &c, nil
	}
	return nil, nil
}

func (m *Memory) ref(src map[string]Ref, id string) (*Ref, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if r, ok := src[id]; ok {
		return &r, nil
	}
	return nil, nil
}

func (m *Memory) Supplier(_ context.Context, _ string, id string) (*Ref, error) {
	return m.ref(m.Suppliers, id)
}
func (m *Memory) Pen(_ context.Context, _ string, id string) (*Ref, error) { return m.ref(m.Pens, id) }
func (m *Memory) Partner(_ context.Context, _ string, id string) (*Ref, error) {
	return m.ref(m.Partners, id)
}
func (m *Memory) Product(_ context.Context, _ string, id string) (*Ref, error) {
	return m.ref(m.Products, id)
}

func (m *Memory) LivestockByEartag(_ context.Context, _ string, eartag string) (*LivestockRef, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if l, ok := m.Livestock[strings.ToUpper(eartag)]; ok {
		return &l, nil
	}
	return nil, nil
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
