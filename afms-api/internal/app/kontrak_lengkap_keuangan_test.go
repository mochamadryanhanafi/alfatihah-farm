package app

import (
	"testing"

	"afms-api/internal/platform/id"
)

// klRevActs mencari pendapatan di daftar GET /v1/revenues (semua periode) dan mengembalikan butirnya.
func klRevenue(t *testing.T, e *opsEnv, tok, revID string) map[string]any {
	t.Helper()
	r := e.want(e.get(tok, "/v1/revenues?period=all&limit=100"), 200, "", "daftar pendapatan")
	for _, x := range opsJ(r.Body, "data").([]any) {
		if m, ok := x.(map[string]any); ok && m["id"] == revID {
			return m
		}
	}
	t.Fatalf("pendapatan %s tidak ada di daftar", revID)
	return nil
}

// Biaya & pendapatan: periode terbuka → edit/void; periode tertutup → hanya adjust (period.adjust).
func TestKlBiayaPendapatanAksi(t *testing.T) {
	e := newOpsEnv(t)
	abk := e.h.login("abk@afms.test")
	// finance.view + expense.manage saja: edit, tanpa void/adjust.
	editor := e.user("kleditor", "finance.view", "finance.manage")
	// pemegang finance.void + finance.view tanpa expense.manage: void saja.
	voider := e.user("klfvoid", "finance.view", "finance.void")
	// finance.void tanpa finance.view tidak boleh membuka biaya sama sekali.
	blind := e.user("klblind", "finance.void")

	// --- periode terbuka ---
	ex := e.want(e.post(e.fin, "/v1/expenses", map[string]any{"date": opsToday(), "category_id": DevCategoryOperational, "amount": 125000, "description": "Uji aksi"}), 201, "", "biaya")
	exID := opsS(ex.Body, "data", "id")
	klWant(t, "biaya terbuka finance", e.klActs(e.fin, "/v1/expenses/"+exID), []string{"edit", "void"}, []string{"adjust"})
	klWant(t, "biaya terbuka editor", e.klActs(editor, "/v1/expenses/"+exID), []string{"edit"}, []string{"void", "adjust"})
	klWant(t, "biaya terbuka voider", e.klActs(voider, "/v1/expenses/"+exID), []string{"void"}, []string{"edit", "adjust"})
	if r := e.get(abk, "/v1/expenses/"+exID); r.Status != 403 {
		t.Fatalf("ABK mau 403: %d", r.Status)
	}
	if r := e.get(blind, "/v1/expenses/"+exID); r.Status != 403 {
		t.Fatalf("tanpa finance.view mau 403: %d", r.Status)
	}
	// daftar konsisten dengan detail
	lr := e.want(e.get(e.fin, "/v1/expenses?period=all&limit=100"), 200, "", "daftar biaya")
	found := false
	for _, x := range opsJ(lr.Body, "data").([]any) {
		if m := x.(map[string]any); m["id"] == exID {
			found = true
			klWant(t, "daftar biaya", m["allowed_actions"].([]any), []string{"edit", "void"}, []string{"adjust"})
		}
	}
	if !found {
		t.Fatal("biaya tidak ada di daftar")
	}
	// void → tidak ada aksi
	e.want(e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input", "version": opsF(ex.Body, "data", "version")}), 200, "", "void")
	klWant(t, "biaya void", e.klActs(e.fin, "/v1/expenses/"+exID), nil, []string{"edit", "void", "adjust"})

	// biaya sistem: tidak ada edit/void walau periode terbuka
	sid := id.New()
	e.exec(`INSERT INTO expenses (id, farm_id, number, date, source, source_ref, category_id, amount) VALUES ($1, $2, 'BIAYA-KL-1', $3::date, 'system', 'kl-sys', $4, 1000)`, sid, DevFarmID, opsToday(), DevCategoryOperational)
	klWant(t, "biaya sistem terbuka", e.klActs(e.fin, "/v1/expenses/"+sid), nil, []string{"edit", "void", "adjust"})

	// pendapatan manual lama: void bagi finance.void; tanpa izin/ABK tidak
	mid := id.New()
	e.exec(`INSERT INTO revenues (id, farm_id, number, date, source, party_name, category_name, total_amount) VALUES ($1, $2, 'REV-KL-1', $3::date, 'manual', 'Pihak Lama', 'Lain', 500000)`, mid, DevFarmID, opsToday())
	klWant(t, "pendapatan manual", klActsOf(klRevenue(t, e, e.fin, mid)), []string{"void"}, []string{"adjust"})
	klWant(t, "pendapatan editor", klActsOf(klRevenue(t, e, editor, mid)), nil, []string{"void", "adjust"})
	if r := e.get(abk, "/v1/revenues?period=all"); r.Status != 403 {
		t.Fatalf("ABK mau 403: %d", r.Status)
	}
	// pendapatan dari invoice: tidak ada void
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000))
	rev := e.s(`SELECT id::text FROM revenues WHERE source_ref = $1`, "invoice-"+opsS(r.Body, "data", "document_flow", "invoice", "id"))
	klWant(t, "pendapatan invoice", klActsOf(klRevenue(t, e, e.fin, rev)), nil, []string{"void", "adjust"})
	// void → status void + void_reason, tanpa aksi
	e.want(e.post(e.fin, "/v1/revenues/"+mid+"/void", map[string]any{"reason": "data lama salah"}), 200, "", "void pendapatan")
	vm := klRevenue(t, e, e.fin, mid)
	if vm["status"] != "void" || vm["void_reason"] != "data lama salah" {
		t.Fatalf("pendapatan void: %v", vm)
	}
	klWant(t, "pendapatan void", klActsOf(vm), nil, []string{"void", "adjust"})

	// --- periode TERTUTUP: hanya adjust (period.adjust), bukan edit/void ---
	key, date := monthsAgo(2)
	cex := e.want(e.post(e.fin, "/v1/expenses", map[string]any{"date": date, "category_id": DevCategoryOperational, "amount": 5000}), 201, "", "biaya lama")
	cexID := opsS(cex.Body, "data", "id")
	cmid := id.New()
	e.exec(`INSERT INTO revenues (id, farm_id, number, date, source, party_name, category_name, total_amount) VALUES ($1, $2, 'REV-KL-2', $3::date, 'manual', 'Pihak Lama', 'Lain', 700000)`, cmid, DevFarmID, date)
	klWant(t, "biaya sebelum tutup", e.klActs(e.fin, "/v1/expenses/"+cexID), []string{"edit", "void"}, []string{"adjust"})
	e.want(e.h.closePeriod(e.sup, key), 201, "", "tutup periode")
	// super admin memegang period.adjust; finance (seed) tidak
	klWant(t, "biaya tertutup super admin", e.klActs(e.sup, "/v1/expenses/"+cexID), []string{"adjust"}, []string{"edit", "void"})
	klWant(t, "biaya tertutup finance (period.adjust)", e.klActs(e.fin, "/v1/expenses/"+cexID), []string{"adjust"}, []string{"edit", "void"})
	klWant(t, "biaya tertutup editor (tanpa period.adjust)", e.klActs(editor, "/v1/expenses/"+cexID), nil, []string{"edit", "void", "adjust"})
	adj := e.user("kladjust", "finance.view", "finance.manage", "finance.void", "period.adjust")
	klWant(t, "biaya tertutup pengaju", e.klActs(adj, "/v1/expenses/"+cexID), []string{"adjust"}, []string{"edit", "void"})
	lr = e.want(e.get(adj, "/v1/expenses?period=all&limit=100"), 200, "", "daftar biaya (tertutup)")
	for _, x := range opsJ(lr.Body, "data").([]any) {
		m := x.(map[string]any)
		switch m["id"] {
		case cexID:
			klWant(t, "daftar biaya tertutup", m["allowed_actions"].([]any), []string{"adjust"}, []string{"edit", "void"})
		case exID, sid:
			klWant(t, "daftar biaya terbuka (void/sistem)", m["allowed_actions"].([]any), nil, []string{"adjust", "edit", "void"})
		}
	}
	klWant(t, "pendapatan tertutup pengaju", klActsOf(klRevenue(t, e, adj, cmid)), []string{"adjust"}, []string{"void"})
	klWant(t, "pendapatan tertutup finance", klActsOf(klRevenue(t, e, e.fin, cmid)), []string{"adjust"}, []string{"void"})
	klWant(t, "pendapatan tertutup editor", klActsOf(klRevenue(t, e, editor, cmid)), nil, []string{"void", "adjust"})
	klWant(t, "pendapatan terbuka pengaju", klActsOf(klRevenue(t, e, adj, rev)), nil, []string{"void", "adjust"})
}

func klActsOf(m map[string]any) []any {
	a, _ := m["allowed_actions"].([]any)
	return a
}

// Mutasi lama: filter status baru + allowed_actions daftar konsisten dengan detail.
func TestKlMutasiDaftarKonsisten(t *testing.T) {
	e := gmNewEnv(t)
	pen, dst := devUUID(101), devUUID(97101)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'KL-Tujuan', 'K1-KLT', 5)`, dst, DevFarmID, pen)
	tr := e.gmSent(31, 2, pen, dst, "capacity")
	list := func(tok, q string) []any {
		r := e.do("GET", "/v1/transfers?period=all&"+q, tok, nil, nil)
		if r.Status != 200 {
			t.Fatalf("daftar %s: %d %v", q, r.Status, r.Body)
		}
		a, _ := r.Body["data"].([]any)
		return a
	}
	find := func(items []any, id string) map[string]any {
		for _, x := range items {
			if m := x.(map[string]any); m["id"] == id {
				return m
			}
		}
		return nil
	}
	if m := find(list(e.admin, "status=sent"), tr.id); m == nil || !klHas(m["allowed_actions"], "receive") || klHas(m["allowed_actions"], "complete") {
		t.Fatalf("sent: %v", m)
	}
	// terima semua → received
	gmData(t, e.call("POST", "/v1/transfers/"+tr.id+"/receive", e.admin, map[string]any{"livestock_ids": tr.animals}, ""), 200)
	rec := list(e.admin, "status=received")
	m := find(rec, tr.id)
	if m == nil || m["status"] != "received" || !klHas(m["allowed_actions"], "complete") || klHas(m["allowed_actions"], "receive") {
		t.Fatalf("received (daftar): %v", m)
	}
	// detail identik dalam allowed_actions
	det := gmData(t, e.do("GET", "/v1/transfers/"+tr.id, e.admin, nil, nil), 200)
	if len(det["allowed_actions"].([]any)) != len(m["allowed_actions"].([]any)) || !klHas(det["allowed_actions"], "complete") {
		t.Fatalf("detail vs daftar: %v vs %v", det["allowed_actions"], m["allowed_actions"])
	}
	// pemegang transfer.view saja: daftar tanpa aksi
	_, viewer := e.makeUser("kltv", "transfer.view")
	if m := find(list(viewer, "status=received"), tr.id); m == nil || len(m["allowed_actions"].([]any)) != 0 {
		t.Fatalf("viewer tidak boleh punya aksi: %v", m)
	}
	gmData(t, e.call("POST", "/v1/transfers/"+tr.id+"/complete", e.admin, map[string]any{}, ""), 200)
	m = find(list(e.admin, "status=completed"), tr.id)
	if m == nil || m["status"] != "completed" || len(m["allowed_actions"].([]any)) != 0 {
		t.Fatalf("completed: %v", m)
	}
	if find(list(e.admin, "status=received"), tr.id) != nil {
		t.Fatal("completed tidak boleh muncul di status=received")
	}
	if r := e.do("GET", "/v1/transfers?status=aneh", e.admin, nil, nil); r.Status != 400 {
		t.Fatalf("status aneh mau 400: %d", r.Status)
	}
}

// Settlement preview: period_from == start_date kontrak dan period_to == end_date diterima (rentang inklusif).
func TestKlSettlementBatasInklusif(t *testing.T) {
	e := newMtEnv(t)
	pid := e.newPartner("Mitra Batas KL", "custody")
	r := e.must(e.do("POST", "/v1/partners/"+pid+"/contracts", e.fi, map[string]any{"start_date": mtDay(-60), "end_date": mtDay(-5)}), 201, "kontrak")
	cid := mtS(r.Body, "data", "id")
	pv := func(from, to int) resp {
		return e.do("POST", "/v1/partners/"+pid+"/settlements/preview", e.fi, map[string]any{"contract_id": cid, "period_from": mtDay(from), "period_to": mtDay(to)})
	}
	e.must(pv(-60, -30), 200, "from = start_date")
	e.must(pv(-40, -5), 200, "to = end_date")
	e.must(pv(-60, -5), 200, "from = start dan to = end")
	e.wantField(pv(-61, -30), 422, "validation_failed", "period_from", "Periode settlement tidak valid.")
	e.wantField(pv(-60, -4), 422, "validation_failed", "period_from", "Periode settlement tidak valid.")
	// perpanjang/ubah end_date = start_date (satu hari) harus diterima; sebelum start ditolak
	one := e.must(e.do("POST", "/v1/partners/"+pid+"/contracts", e.fi, map[string]any{"start_date": mtDay(-3), "end_date": mtDay(-2)}), 201, "kontrak 2")
	_ = one
	e.wantField(e.do("PATCH", "/v1/partners/"+pid+"/contracts/"+mtS(one.Body, "data", "id"), e.fi, map[string]any{"version": 1, "end_date": mtDay(-3)}), 200, "", "", "")
}
