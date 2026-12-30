package ternak

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Stub aman untuk port yang tidak dipasang (NewService mengisinya) dan MemoryDirectory: fake dalam-memori
// untuk uji dan mode dev sebelum adaptor sungguhan (Kandang, Tim, Gudang, …) dirakit koordinator.

type defaultSettings struct{}

func (defaultSettings) Config(context.Context, string) (Config, error) { return DefaultConfig, nil }

type noopNotifier struct{}

func (noopNotifier) Notify(context.Context, Notice) error { return nil }

type noCommitments struct{}

func (noCommitments) InUse(context.Context, string, string) (bool, error) { return false, nil }

type noActivities struct{}

func (noActivities) Current(context.Context, string, string) ([]Activity, error) { return nil, nil }

type zeroCosts struct{}

func (zeroCosts) Accumulated(context.Context, string, string) (int64, error) { return 0, nil }

type noMedicines struct{}

func (noMedicines) Medicine(context.Context, string, string) (*Ref, error) { return nil, nil }

type fakeFiles struct{}

func (fakeFiles) SignedURL(_ context.Context, key string) (string, error) {
	return "https://files.invalid/signed/" + key + "?exp=300&sig=dummy", nil
}

type memEntity struct {
	farm string
	ref  Ref
}

type memBlock struct {
	farm       string
	id, pen    string
	code       string
	quarantine bool
	capacity   int
}

// MemoryDirectory adalah fake semua port data-rujukan (kandang, blok, supplier, mitra, pegawai, obat),
// Transfers (nomor MUTASI berurutan), Commitments, dan Notifier (mencatat Notices).
type MemoryDirectory struct {
	mu        sync.Mutex
	pens      map[string]memEntity
	blocks    map[string]*memBlock
	suppliers map[string]memEntity
	partners  map[string]memEntity
	employees map[string]memEntity
	medicines map[string]memEntity
	occupied  map[string]int
	weight    map[string]int64
	inUse     map[string]bool
	seq       int
	// Notices adalah notifikasi yang diminta (untuk uji).
	Notices []Notice
	// Transfers adalah dokumen mutasi otomatis yang dibuat (untuk uji).
	Transfers []AutoTransfer
	// Clock dipakai nomor mutasi; bawaan time.Now.
	Clock func() time.Time
}

// NewMemoryDirectory membuat direktori kosong.
func NewMemoryDirectory() *MemoryDirectory {
	return &MemoryDirectory{pens: map[string]memEntity{}, blocks: map[string]*memBlock{}, suppliers: map[string]memEntity{}, partners: map[string]memEntity{},
		employees: map[string]memEntity{}, medicines: map[string]memEntity{}, occupied: map[string]int{}, weight: map[string]int64{},
		inUse: map[string]bool{}, Clock: time.Now}
}

func (m *MemoryDirectory) AddPen(farm, id, name string) {
	m.pens[id] = memEntity{farm, Ref{ID: id, Name: name}}
}
func (m *MemoryDirectory) AddBlock(farm, id, pen, code string, quarantine bool, capacity int) {
	m.blocks[id] = &memBlock{farm: farm, id: id, pen: pen, code: code, quarantine: quarantine, capacity: capacity}
}
func (m *MemoryDirectory) AddSupplier(farm, id, name string) {
	m.suppliers[id] = memEntity{farm, Ref{ID: id, Name: name}}
}
func (m *MemoryDirectory) AddPartner(farm, id, name string) {
	m.partners[id] = memEntity{farm, Ref{ID: id, Name: name}}
}
func (m *MemoryDirectory) AddEmployee(farm, id, name string) {
	m.employees[id] = memEntity{farm, Ref{ID: id, Name: name}}
}
func (m *MemoryDirectory) AddMedicine(farm, id, name string) {
	m.medicines[id] = memEntity{farm, Ref{ID: id, Name: name}}
}

// SetOccupancy menetapkan isi awal blok (ekor).
func (m *MemoryDirectory) SetOccupancy(blockID string, heads int) { m.occupied[blockID] = heads }

// Occupancy membaca isi blok saat ini.
func (m *MemoryDirectory) Occupancy(blockID string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.occupied[blockID]
}

// BlockWeight membaca total bobot blok saat ini (g).
func (m *MemoryDirectory) BlockWeight(blockID string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.weight[blockID]
}

// SetInUse menandai ternak terikat transaksi berjalan (Commitments).
func (m *MemoryDirectory) SetInUse(livestockID string, v bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.inUse[livestockID] = v
}

// Ports memasang direktori ini sebagai semua port yang relevan.
func (m *MemoryDirectory) Ports() Ports {
	return Ports{Places: m, Transfers: m, Parties: m, Medicines: m, Commitments: m, Notifier: m}
}

func (m *MemoryDirectory) get(mp map[string]memEntity, farm, id string) *Ref {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := mp[id]; ok && e.farm == farm {
		r := e.ref
		return &r
	}
	return nil
}

func (m *MemoryDirectory) Pen(_ context.Context, farm, id string) (*Ref, error) {
	return m.get(m.pens, farm, id), nil
}

func (m *MemoryDirectory) Block(_ context.Context, farm, id string) (*BlockInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.blocks[id]
	if !ok || b.farm != farm {
		return nil, nil
	}
	return &BlockInfo{ID: b.id, PenID: b.pen, Code: b.code, IsQuarantine: b.quarantine, Free: b.capacity - m.occupied[b.id]}, nil
}

func (m *MemoryDirectory) Resolve(_ context.Context, farm string, keys []PlaceKey) (map[PlaceKey]Place, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[PlaceKey]Place{}
	for _, k := range keys {
		pen, ok := m.pens[k.PenID]
		if !ok || pen.farm != farm {
			continue
		}
		pl := Place{PenID: k.PenID, PenName: pen.ref.Name, BlockID: k.BlockID}
		if k.BlockID != "" {
			if b, ok := m.blocks[k.BlockID]; ok && b.farm == farm {
				pl.BlockCode, pl.Quarantine = b.code, b.quarantine
			}
		}
		out[k] = pl
	}
	return out, nil
}

func (m *MemoryDirectory) Adjust(_ context.Context, _ string, deltas []BlockDelta) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, d := range deltas {
		m.occupied[d.BlockID] += d.Heads
		m.weight[d.BlockID] += d.WeightG
	}
	return nil
}

func (m *MemoryDirectory) CreateAuto(_ context.Context, t AutoTransfer) (Ref, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	m.Transfers = append(m.Transfers, t)
	d := t.Date
	return Ref{ID: fmt.Sprintf("01930000-0000-7000-8000-%012d", 900000+m.seq), Name: fmt.Sprintf("MUTASI-%04d-%02d-%04d", d.Year(), int(d.Month()), m.seq)}, nil
}

func (m *MemoryDirectory) Supplier(_ context.Context, farm, id string) (*Ref, error) {
	return m.get(m.suppliers, farm, id), nil
}
func (m *MemoryDirectory) Partner(_ context.Context, farm, id string) (*Ref, error) {
	return m.get(m.partners, farm, id), nil
}
func (m *MemoryDirectory) Employee(_ context.Context, farm, id string) (*Ref, error) {
	return m.get(m.employees, farm, id), nil
}
func (m *MemoryDirectory) Medicine(_ context.Context, farm, id string) (*Ref, error) {
	return m.get(m.medicines, farm, id), nil
}

func (m *MemoryDirectory) InUse(_ context.Context, _, livestockID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.inUse[livestockID], nil
}

func (m *MemoryDirectory) Notify(_ context.Context, n Notice) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Notices = append(m.Notices, n)
	return nil
}
