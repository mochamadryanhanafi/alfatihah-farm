package gudang

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
)

// FakeLivestock adalah adaptor di memori untuk port Livestock (uji & pengembangan sebelum adaptor modul Ternak
// dirakit koordinator). Isi langsung lewat Add.
type FakeLivestock struct {
	mu          sync.Mutex
	Animals     map[string]LivestockInfo // kunci = ID
	Slaughtered map[string]SlaughterExit // kunci = livestock ID
	LiveWeights map[string]int64         // bobot hidup tercatat pada Ternak Keluar
}

// NewFakeLivestock membuat fake kosong.
func NewFakeLivestock() *FakeLivestock {
	return &FakeLivestock{Animals: map[string]LivestockInfo{}, Slaughtered: map[string]SlaughterExit{}, LiveWeights: map[string]int64{}}
}

// Add menambah/mengganti ternak.
func (f *FakeLivestock) Add(l LivestockInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Animals[l.ID] = l
}

func (f *FakeLivestock) Candidates(_ context.Context, _ string, q CandidateQuery) ([]LivestockInfo, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ex := map[string]bool{}
	for _, id := range q.ExcludeIDs {
		ex[id] = true
	}
	var all []LivestockInfo
	for _, l := range f.Animals {
		ok := l.Status == LivestockActive || (q.IncludeSick && (l.Status == LivestockSick || l.Status == LivestockQuarantine))
		if !ok || ex[l.ID] {
			continue
		}
		if q.PenID != "" && l.PenID != q.PenID {
			continue
		}
		if q.Q != "" && !strings.Contains(strings.ToLower(l.Eartag), strings.ToLower(q.Q)) {
			continue
		}
		all = append(all, l)
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.PenName != b.PenName {
			return a.PenName < b.PenName
		}
		if a.BlockName != b.BlockName {
			return a.BlockName < b.BlockName
		}
		return a.Eartag < b.Eartag
	})
	total := len(all)
	if q.Limit == 0 {
		return nil, total, nil
	}
	if q.Offset > len(all) {
		q.Offset = len(all)
	}
	all = all[q.Offset:]
	if len(all) > q.Limit {
		all = all[:q.Limit]
	}
	return all, total, nil
}

func (f *FakeLivestock) Get(_ context.Context, _ string, ids []string) (map[string]LivestockInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]LivestockInfo{}
	for _, id := range ids {
		if l, ok := f.Animals[id]; ok {
			out[id] = l
		}
	}
	return out, nil
}

func (f *FakeLivestock) MarkSlaughtered(_ context.Context, _ string, in SlaughterExit) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.Animals[in.LivestockID]
	if !ok {
		return errors.New("ternak tidak ada")
	}
	l.Status = LivestockExited
	f.Animals[in.LivestockID] = l
	f.Slaughtered[in.LivestockID] = in
	f.LiveWeights[in.LivestockID] = in.LiveWeightG
	return nil
}

func (f *FakeLivestock) UpdateSlaughterWeight(_ context.Context, _, livestockID, _ string, liveWeightG int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.Slaughtered[livestockID]; !ok {
		return errors.New("catatan Ternak Keluar tidak ada")
	}
	f.LiveWeights[livestockID] = liveWeightG
	return nil
}
