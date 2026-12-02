package kandang

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"

	"afms-api/internal/platform/id"
)

// MemoryLivestock adalah fake in-memory port Livestock untuk uji dan mode dev. BUKAN pengganti adaptor
// produksi: ia tidak ikut transaksi basis data (tidak ikut rollback).
type MemoryLivestock struct {
	mu      sync.Mutex
	animals map[string]*Animal
	Moves   []Relocation // riwayat Relocate (untuk pemeriksaan uji)
}

// NewMemoryLivestock membuat fake kosong.
func NewMemoryLivestock() *MemoryLivestock {
	return &MemoryLivestock{animals: map[string]*Animal{}}
}

// Add menambah/mengganti ternak.
func (m *MemoryLivestock) Add(a Animal) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a.HealthStatus == "" {
		a.HealthStatus = "healthy"
	}
	m.animals[a.ID] = &a
}

// Get mengembalikan salinan ternak (zero value bila tidak ada).
func (m *MemoryLivestock) Get(animalID string) Animal {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a, ok := m.animals[animalID]; ok {
		return *a
	}
	return Animal{}
}

func (m *MemoryLivestock) active(penID, blockID string) []*Animal {
	var out []*Animal
	for _, a := range m.animals {
		if !a.Active || (penID != "" && a.PenID != penID) || (blockID != "" && a.BlockID != blockID) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func statsOf(list []*Animal) Stats {
	var s Stats
	var sum int64
	for _, a := range list {
		s.Population++
		switch a.Sex {
		case "male":
			s.Male++
		case "female":
			s.Female++
		}
		if a.HealthStatus == "sick" {
			s.Sick++
		}
		if a.Quarantined {
			s.Quarantined++
		}
		if a.BlockID == "" {
			s.Unassigned++
		}
		if a.WeightG != nil {
			w := *a.WeightG
			s.Weighed++
			s.TotalWeightG += w
			sum += w
			if s.MaxWeightG == nil || w > *s.MaxWeightG {
				v := w
				s.MaxWeightG = &v
			}
			if s.MinWeightG == nil || w < *s.MinWeightG {
				v := w
				s.MinWeightG = &v
			}
		}
	}
	if s.Weighed > 0 {
		avg := sum / int64(s.Weighed)
		s.AvgWeightG = &avg
	}
	return s
}

func (m *MemoryLivestock) PenStats(_ context.Context, _ string) (map[string]Stats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	by := map[string][]*Animal{}
	for _, a := range m.active("", "") {
		if a.PenID != "" {
			by[a.PenID] = append(by[a.PenID], a)
		}
	}
	out := map[string]Stats{}
	for k, v := range by {
		out[k] = statsOf(v)
	}
	return out, nil
}

func (m *MemoryLivestock) BlockStats(_ context.Context, _ string, penID string) (map[string]Stats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	by := map[string][]*Animal{}
	for _, a := range m.active(penID, "") {
		if a.BlockID != "" {
			by[a.BlockID] = append(by[a.BlockID], a)
		}
	}
	out := map[string]Stats{}
	for k, v := range by {
		out[k] = statsOf(v)
	}
	return out, nil
}

func (m *MemoryLivestock) BlockPreview(_ context.Context, _ string, blockID string, limit int) ([]AnimalPreview, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.active("", blockID)
	sort.Slice(list, func(i, j int) bool { return list[i].Eartag < list[j].Eartag })
	var out []AnimalPreview
	for _, a := range list {
		if len(out) >= limit {
			break
		}
		out = append(out, AnimalPreview{ID: a.ID, Eartag: a.Eartag, Sex: a.Sex, Breed: a.Breed, HealthStatus: a.HealthStatus, WeightG: a.WeightG})
	}
	return out, nil
}

func (m *MemoryLivestock) ActiveCount(_ context.Context, _ string, penID, blockID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.active(penID, blockID)), nil
}

func (m *MemoryLivestock) Locate(_ context.Context, _ string, ids []string, _ bool) ([]Animal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Animal
	for _, i := range ids {
		if a, ok := m.animals[i]; ok {
			out = append(out, *a)
		}
	}
	return out, nil
}

func (m *MemoryLivestock) Candidates(_ context.Context, _ string, q CandidateQuery) (CandidatePage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	scope := m.active(q.PenID, q.BlockID)
	page := CandidatePage{SourcePopulation: len(scope)}
	excl := map[string]bool{}
	for _, e := range q.ExcludeIDs {
		excl[e] = true
	}
	var match []*Animal
	for _, a := range scope {
		if a.Quarantined {
			page.QuarantinedCount++
		}
		if excl[a.ID] || (q.OnlyQuarantined && !a.Quarantined) ||
			(q.Q != "" && !strings.Contains(strings.ToLower(a.Eartag), strings.ToLower(q.Q))) {
			continue
		}
		match = append(match, a)
	}
	sort.Slice(match, func(i, j int) bool { return match[i].Eartag < match[j].Eartag })
	page.Total = len(match)
	for _, a := range match {
		if q.AfterEartag != "" && a.Eartag <= q.AfterEartag {
			continue
		}
		if q.Limit > 0 && len(page.Items) >= q.Limit {
			break
		}
		page.Items = append(page.Items, *a)
	}
	return page, nil
}

func (m *MemoryLivestock) Relocate(_ context.Context, _ string, in Relocation) (map[string]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	days := map[string]int{}
	for _, mv := range in.Moves {
		a, ok := m.animals[mv.LivestockID]
		if !ok {
			continue
		}
		a.PenID, a.BlockID = mv.ToPenID, mv.ToBlockID
		switch mv.Quarantine {
		case "start":
			a.Quarantined, a.QuarantineDay = true, 1
		case "end":
			d := a.QuarantineDay
			if d < 1 {
				d = 1
			}
			days[a.ID] = d
			a.Quarantined, a.QuarantineDay = false, 0
		}
	}
	m.Moves = append(m.Moves, in)
	return days, nil
}

// MemoryVariance adalah fake port Variance: membuat nomor SELISIH berurutan di memori.
type MemoryVariance struct {
	mu    sync.Mutex
	Items []HandoverVariance
}

func (v *MemoryVariance) CreateFromHandover(_ context.Context, _ string, in HandoverVariance) (string, string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Items = append(v.Items, in)
	return id.New(), "SELISIH-" + in.Date.Format("2006-01") + "-" + pad4(len(v.Items)), nil
}

func pad4(n int) string {
	s := "0000" + itoa(n)
	return s[len(s)-4:]
}

func itoa(n int) string { return strconv.Itoa(n) }

// MemoryPlacements adalah fake port Placements: pengguna → kandang.
type MemoryPlacements map[string]string

func (p MemoryPlacements) DefaultPen(_ context.Context, _ string, userID string) (string, error) {
	return p[userID], nil
}
