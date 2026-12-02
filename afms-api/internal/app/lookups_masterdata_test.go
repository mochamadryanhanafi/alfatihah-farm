package app

import "testing"

// Pengenal tingkat-paket berawalan `mdl`.

func TestMdlLookupDatasetMasterData(t *testing.T) {
	e := mdNew(t)
	for _, name := range []string{"revenue-categories", "medicines", "vaccines", "weight-grades", "animal-types"} {
		r := e.do("GET", "/v1/lookups/"+name+"?limit=2", e.super, nil, nil)
		if r.Status != 200 {
			t.Fatalf("%s: status %d %v", name, r.Status, r.Body)
		}
		if _, ok := r.Body["data"].([]any); !ok {
			t.Fatalf("%s: data bukan larik: %v", name, r.Body)
		}
	}

	// Seed master data berisi 2 jenis hewan: pencarian, paging, dan batas jumlah.
	all := mdRows(t, e.do("GET", "/v1/lookups/animal-types?limit=100", e.super, nil, nil))
	if len(all) < 2 {
		t.Fatalf("seed jenis hewan harus ada, dapat %d", len(all))
	}
	first := all[0].(map[string]any)
	if first["id"] == "" || first["label"] == "" {
		t.Fatalf("butir lookup: %v", first)
	}
	one := e.do("GET", "/v1/lookups/animal-types?limit=1", e.super, nil, nil)
	if got := len(mdRows(t, one)); got != 1 {
		t.Fatalf("limit=1 mau 1 butir, dapat %d", got)
	}
	q := e.do("GET", "/v1/lookups/animal-types?q="+first["label"].(string)[:2]+"&limit=100", e.super, nil, nil)
	if len(mdRows(t, q)) == 0 {
		t.Fatalf("pencarian awalan nama harus menemukan butir: %v", q.Body)
	}
	if none := e.do("GET", "/v1/lookups/animal-types?q=zzzz-tidak-ada", e.super, nil, nil); len(mdRows(t, none)) != 0 {
		t.Fatalf("pencarian tanpa hasil harus kosong: %v", none.Body)
	}

	// ABK tanpa master.view ditolak; nama yang tak terdaftar 404.
	if r := e.do("GET", "/v1/lookups/animal-types", e.abk, nil, nil); r.Status != 403 {
		t.Fatalf("ABK mau 403, dapat %d", r.Status)
	}
	if r := e.do("GET", "/v1/lookups/tidak-ada-lookup", e.super, nil, nil); r.Status != 404 {
		t.Fatalf("nama tak dikenal mau 404, dapat %d", r.Status)
	}
	// Lookup domain yang punya rute khusus tetap didahulukan (bukan jatuh ke generik).
	if r := e.do("GET", "/v1/lookups/pens", e.super, nil, nil); r.Status != 200 {
		t.Fatalf("lookup pens: status %d %v", r.Status, r.Body)
	}
}
