package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// --- util uji ----------------------------------------------------------------------------------------------------

var keySeq int
var keyMu sync.Mutex

func nk() map[string]string {
	keyMu.Lock()
	defer keyMu.Unlock()
	keySeq++
	return map[string]string{"Idempotency-Key": fmt.Sprintf("pj-%d", keySeq)}
}

func pjData(r resp) map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}
func arr(r resp) []any { a, _ := r.Body["data"].([]any); return a }
func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}
func num(m map[string]any, k string) float64 { f, _ := m[k].(float64); return f }
func sub(m map[string]any, k string) map[string]any {
	s, _ := m[k].(map[string]any)
	return s
}
func pjFieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}
func pjErrMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["message"].(string)
	return s
}
func pjWant(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %q, dapat %d %q: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

type ptest struct {
	t      *testing.T
	h      *harness
	w      *world
	fin    string
	mgr    string
	abk    string
	mgmt   string
	cold   string
	nofin  string
	farm   string
	ids    map[string]string
	custID string
}

func (p *ptest) post(tok, path string, body any) resp {
	return p.h.do("POST", path, tok, body, nk())
}

func (p *ptest) addRole(code, email string, perms ...string) string {
	t := p.t
	ctx := context.Background()
	pool := p.h.app.DB.Pool()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	rid, uid := id.New(), id.New()
	if _, err := pool.Exec(ctx, `INSERT INTO roles (id, code, label) VALUES ($1, $2, $2)`, rid, code); err != nil {
		t.Fatal(err)
	}
	for _, pm := range perms {
		if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, pm); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, code, email, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, rid); err != nil {
		t.Fatal(err)
	}
	return p.h.login(email)
}

func (p *ptest) exec(sql string, args ...any) {
	p.t.Helper()
	if _, err := p.h.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		p.t.Fatal(err)
	}
}

func (p *ptest) count(sql string, args ...any) int {
	var n int
	if err := p.h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		p.t.Fatal(err)
	}
	return n
}

func setupPenjualan(t *testing.T) *ptest {
	w := newWorld()
	penjualanPorts = func() penjualan.Ports { return w.ports() }
	t.Cleanup(func() { penjualanPorts = nil })
	h := newHarness(t)
	p := &ptest{t: t, h: h, w: w, ids: map[string]string{}}
	p.fin, p.mgr, p.abk = h.login("finance@afms.test"), h.login("manager@afms.test"), h.login("abk@afms.test")
	p.mgmt = p.addRole("management_t", "mgmt@afms.test", "customer.view", "sales.view", "invoice.view", "payment.view", "shipment.view", "finance.view")
	p.cold = p.addRole("cold_t", "cold@afms.test", "shipment.view", "shipment.manage")
	p.nofin = p.addRole("nofin_t", "nofin@afms.test", "customer.view", "sales.view", "sales.manage", "invoice.view", "payment.view", "payment.manage", "shipment.view", "shipment.manage")

	// dunia fake
	d1, d2, d3 := id.New(), id.New(), id.New()
	w.livestock[d1] = &penjualan.LivestockInfo{ID: d1, Eartag: "DMB-0142", CategoryName: "Jantan Muda", BreedName: "Garut", PenName: "Kandang 2", Sellable: true, DefaultPrice: i64(50000), DefaultPriceOf: "kg"}
	l1 := int64(38500)
	w.livestock[d1].LastWeightG = &l1
	l2 := int64(43200)
	w.livestock[d2] = &penjualan.LivestockInfo{ID: d2, Eartag: "DMB-0143", CategoryName: "Jantan Muda", BreedName: "Garut", PenName: "Kandang 2", Sellable: true, LastWeightG: &l2, DefaultPrice: i64(50000), DefaultPriceOf: "kg"}
	w.livestock[d3] = &penjualan.LivestockInfo{ID: d3, Eartag: "DMB-0144", CategoryName: "Betina", Sellable: false, LastWeightG: &l1, DefaultPrice: i64(50000)}
	p.ids["ls1"], p.ids["ls2"], p.ids["lsX"] = d1, d2, d3
	for i := 3; i <= 8; i++ { // ternak tambahan untuk uji lain
		x := id.New()
		lw := int64(40000)
		w.livestock[x] = &penjualan.LivestockInfo{ID: x, Eartag: fmt.Sprintf("DMB-01%02d", 40+i), CategoryName: "Jantan Muda", Sellable: true, LastWeightG: &lw, DefaultPrice: i64(50000), DefaultPriceOf: "kg"}
		p.ids[fmt.Sprintf("ls%d", i)] = x
	}
	s1 := id.New()
	exp := dayPtr(40)
	w.stocks[s1] = &penjualan.WeightStock{StockID: s1, ProductID: id.New(), Name: "Daging Paha", StockNumber: "00012", Location: "Cold Storage Utama", PhysicalWeightG: 22500, ExpiresOn: exp, DefaultPrice: i64(160000), IsMeat: true}
	p.ids["stock"] = s1
	u1 := id.New()
	w.units[u1] = &penjualan.UnitProduct{ProductID: u1, Name: "Kepala Domba", PhysicalQty: 6, Unit: "pcs", DefaultPrice: i64(25000)}
	p.ids["unit"] = u1
	c1 := id.New()
	w.carcasses[c1] = &penjualan.CarcassInfo{ID: c1, Number: "KARKAS-2026-11-0012", Status: "fresh", Eartag: "DMB-0098", WeightG: 21400, DefaultPrice: i64(95000)}
	p.ids["carcass"] = c1
	return p
}

func TestPenjualan(t *testing.T) {
	p := setupPenjualan(t)
	for _, step := range []struct {
		name string
		fn   func(*ptest)
	}{
		{"rute", testRuteTerdaftar},
		{"customer", testCustomer},
		{"preview", testPreview},
		{"so-validasi", testSOValidasi},
		{"so-submit", testSOSubmit},
		{"so-draft-ubah", testSODraft},
		{"pembayaran", testPembayaran},
		{"pengiriman", testPengiriman},
		{"jasa-lookup", testJasaLookup},
		{"peran", testPeran},
		{"farm-lain", testFarmLain},
	} {
		t.Run(step.name, func(t *testing.T) { p.t = t; step.fn(p) })
	}
}

// Biaya 1–999 rupiah tetap tersimpan, tetapi preview/POST/PATCH memberi satu peringatan per biaya (05 §5.2).
func TestPenjualanBiayaTerlaluKecil(t *testing.T) {
	p := setupPenjualan(t)
	custID := str(pjData(p.post(p.fin, "/v1/customers", map[string]any{"name": "Customer Biaya", "type": "retail"})), "id")
	if custID == "" {
		t.Fatal("customer tidak dibuat")
	}
	codes := func(r resp) string {
		out := []string{}
		ws, _ := r.Body["warnings"].([]any)
		for _, w := range ws {
			m := w.(map[string]any)
			out = append(out, str(m, "code")+": "+str(m, "message"))
		}
		return strings.Join(out, " | ")
	}
	const hint = " di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol."
	want := "extra_cost_low: Ongkir" + hint + " | extra_cost_low: Biaya lainnya" + hint
	body := func(ec map[string]any) map[string]any {
		return map[string]any{"customer_id": custID, "items": []any{map[string]any{"type": "custom", "description": "Paket", "qty": 1, "unit_price": 100000}}, "extra_costs": ec}
	}
	low := map[string]any{"shipping_amount": 150, "chiller_amount": 1000, "driver_amount": 0, "driver_overtime_amount": 8445, "other_amount": 999, "other_note": "vhs"}

	r := p.h.do("POST", "/v1/sales-orders/preview", p.fin, body(low), nil)
	pjWant(t, r, 200, "")
	if g := codes(r); g != want {
		t.Fatalf("preview: %q", g)
	}
	b := body(low)
	b["intent"] = "save_draft"
	r = p.post(p.fin, "/v1/sales-orders", b)
	pjWant(t, r, 201, "")
	if g := codes(r); g != want || len(sub2(pjData(r), "extra_costs")) != 4 {
		t.Fatalf("POST: %q %v", g, pjData(r)["extra_costs"])
	}
	so, ver := str(pjData(r), "id"), pjData(r)["version"]
	// tanpa extra_costs di body → biaya tersimpan tidak dibocorkan lewat peringatan (peran tanpa finance.view)
	r = p.h.do("PATCH", "/v1/sales-orders/"+so, p.nofin, map[string]any{"version": ver, "note": "catatan"}, nil)
	pjWant(t, r, 200, "")
	if g := codes(r); g != "" {
		t.Fatalf("peringatan bocor: %q", g)
	}
	r = p.h.do("PATCH", "/v1/sales-orders/"+so, p.fin, map[string]any{"version": pjData(r)["version"], "extra_costs": map[string]any{"shipping_amount": 1}}, nil)
	pjWant(t, r, 200, "")
	if g := codes(r); g != "extra_cost_low: Ongkir"+hint {
		t.Fatalf("PATCH: %q", g)
	}
	r = p.h.do("PATCH", "/v1/sales-orders/"+so, p.fin, map[string]any{"version": pjData(r)["version"], "extra_costs": map[string]any{"shipping_amount": 150000}}, nil)
	pjWant(t, r, 200, "")
	if g := codes(r); g != "" {
		t.Fatalf("biaya wajar diberi peringatan: %q", g)
	}
}

func i64(v int64) *int64 { return &v }

// --- rute -----------------------------------------------------------------------------------------------------------

func testRuteTerdaftar(p *ptest) {
	prefix := []string{"customer.", "salesorder.", "weighnote.", "invoice.", "receipt.", "deliverynote.", "payment.", "shipment.", "service."}
	n := 0
	for _, rt := range p.h.app.Router.Routes() {
		if !p.h.app.Router.Implemented(rt) {
			continue
		}
		ok := rt.Handler == "lookup.Customers" || rt.Handler == "lookup.OpenInvoices" || rt.Handler == "lookup.PaymentMethods"
		for _, pf := range prefix {
			ok = ok || strings.HasPrefix(rt.Handler, pf)
		}
		if ok {
			n++
		}
	}
	// 43 endpoint kontrak; DELETE/cancel customer/salesorder/shipment (web-admin) memakai awalan sama tetapi bukan milik modul ini.
	have := 0
	for _, rt := range designedRoutes {
		for _, pf := range prefix {
			if strings.HasPrefix(rt.Handler, pf) {
				have++
			}
		}
	}
	_ = have
	// 44 milik modul penjualan (termasuk PATCH surat jalan) + 14 rute void/batal/hapus-draft/revisi milik opspenjualan (awalan handler sama).
	if n != 58 {
		p.t.Fatalf("endpoint penjualan terimplementasi %d, mau 58", n)
	}
}

// --- customer ------------------------------------------------------------------------------------------------------

func testCustomer(p *ptest) {
	t := p.t
	// ABK: seluruh modul 403.
	pjWant(t, p.h.do("GET", "/v1/customers", p.abk, nil, nil), 403, "forbidden")

	// validasi semua galat sekaligus
	r := p.post(p.fin, "/v1/customers", map[string]any{"name": "  ", "type": "vip", "phone": "abc", "email": "x@y"})
	pjWant(t, r, 422, "validation_failed")
	m := pjFieldMsgs(r)
	if m["name"] != "Nama customer wajib diisi." || m["type"] != "Jenis customer tidak dikenal." || m["phone"] != "Nomor HP tidak valid." || m["email"] != "Format email tidak valid." {
		t.Fatalf("pesan: %v", m)
	}
	key := nk()
	body := map[string]any{"name": "Toko Baru", "type": "reseller", "phone": "0812-1111-2222", "address": "Jl. Baru 1"}
	r = p.h.do("POST", "/v1/customers", p.fin, body, key)
	pjWant(t, r, 201, "")
	c := pjData(r)
	p.custID = str(c, "id")
	if c["is_active"] != true || num(c, "version") != 1 {
		t.Fatalf("detail: %v", c)
	}
	r2 := p.h.do("POST", "/v1/customers", p.fin, body, key)
	if r2.Header.Get("Idempotent-Replayed") != "true" || str(pjData(r2), "id") != p.custID {
		t.Fatal("replay idempoten customer")
	}
	if n := p.count(`SELECT count(*) FROM customers WHERE name = 'Toko Baru'`); n != 1 {
		t.Fatalf("customer ganda: %d", n)
	}
	// PATCH: versi basi, lalu parsial.
	pjWant(t, p.h.do("PATCH", "/v1/customers/"+p.custID, p.fin, map[string]any{"version": 9, "note": "x"}, nil), 409, "stale_version")
	pjWant(t, p.h.do("PATCH", "/v1/customers/"+p.custID, p.fin, map[string]any{"note": "x"}, nil), 422, "validation_failed")
	r = p.h.do("PATCH", "/v1/customers/"+p.custID, p.fin, map[string]any{"version": 1, "note": "catatan"}, nil)
	pjWant(t, r, 200, "")
	if num(pjData(r), "version") != 2 || str(pjData(r), "note") != "catatan" || str(pjData(r), "name") != "Toko Baru" {
		t.Fatalf("patch parsial: %v", pjData(r))
	}
	// pencarian telepon mengabaikan tanda -
	r = p.h.do("GET", "/v1/customers?q=08121111", p.fin, nil, nil)
	if len(arr(r)) != 1 {
		t.Fatalf("cari telepon: %v", r.Body)
	}
	r = p.h.do("GET", "/v1/customers?type=corporate", p.fin, nil, nil)
	if len(arr(r)) != 1 {
		t.Fatalf("filter type: %v", r.Body)
	}
	// paging
	r = p.h.do("GET", "/v1/customers?limit=3", p.fin, nil, nil)
	pg := sub(r.Body, "page")
	if len(arr(r)) != 3 || pg["has_more"] != true || pg["next_cursor"] == nil || num(pg, "total") != 11 {
		t.Fatalf("paging: %v", pg)
	}
	r2 = p.h.do("GET", "/v1/customers?limit=3&cursor="+pg["next_cursor"].(string), p.fin, nil, nil)
	if len(arr(r2)) != 3 || str(arr(r2)[0].(map[string]any), "id") == str(arr(r)[0].(map[string]any), "id") {
		t.Fatal("halaman kedua")
	}
	// farm-manager: hanya baca, tanpa uang, sort piutang 403.
	r = p.h.do("GET", "/v1/customers", p.mgr, nil, nil)
	pjWant(t, r, 200, "")
	if _, ok := arr(r)[0].(map[string]any)["receivable_amount"]; ok {
		t.Fatal("farm-manager tidak boleh menerima receivable_amount")
	}
	if _, ok := sub(r.Body, "summary")["receivable_amount"]; ok {
		t.Fatal("summary harus tanpa uang")
	}
	pjWant(t, p.h.do("GET", "/v1/customers?sort=-receivable_amount", p.mgr, nil, nil), 403, "forbidden")
	pjWant(t, p.h.do("GET", "/v1/customers?sort=-receivable_amount", p.fin, nil, nil), 200, "")
	pjWant(t, p.h.do("GET", "/v1/customers?sort=zzz", p.fin, nil, nil), 400, "bad_request")
	pjWant(t, p.post(p.mgr, "/v1/customers", body), 403, "forbidden")
	r = p.h.do("GET", "/v1/customers/"+p.custID, p.mgr, nil, nil)
	if len(sub2(pjData(r), "allowed_actions")) != 0 {
		t.Fatal("allowed_actions manager harus []")
	}
	r = p.h.do("GET", "/v1/customers/"+p.custID, p.fin, nil, nil)
	if a := sub2(pjData(r), "allowed_actions"); len(a) != 3 { // edit, create_sales_order, + delete (kontrak 07 §6.13.7)
		t.Fatalf("allowed_actions finance: %v", a)
	}
	pjWant(t, p.h.do("GET", "/v1/customers/"+id.New(), p.fin, nil, nil), 404, "not_found")
	pjWant(t, p.h.do("GET", "/v1/customers/bukan-uuid", p.fin, nil, nil), 404, "not_found")
	// riwayat: kosong untuk customer baru; manager tidak dapat membuka (can_open false) — diuji setelah ada dokumen.
	for _, tab := range []string{"invoices", "sales-orders", "payments", "shipments"} {
		r = p.h.do("GET", "/v1/customers/"+p.custID+"/"+tab, p.fin, nil, nil)
		pjWant(t, r, 200, "")
		if num(sub(r.Body, "page"), "total") != 0 {
			t.Fatalf("riwayat %s", tab)
		}
	}
}

func sub2(m map[string]any, k string) []any { a, _ := m[k].([]any); return a }

// --- preview & hitung ---------------------------------------------------------------------------------------------

func lsItem(id string, w *int64) map[string]any {
	m := map[string]any{"type": "livestock", "livestock_id": id}
	if w != nil {
		m["transaction_weight_g"] = *w
	}
	return m
}

func testPreview(p *ptest) {
	t := p.t
	w := int64(43200)
	body := map[string]any{"price_basis": "per_kg", "items": []any{lsItem(p.ids["ls1"], nil), lsItem(p.ids["ls2"], i64(41000))},
		"extra_costs": map[string]any{"shipping_amount": 150000, "shipping_note": "antar"}}
	r := p.h.do("POST", "/v1/sales-orders/preview", p.fin, body, nil)
	pjWant(t, r, 200, "")
	d := pjData(r)
	// 38,5 kg × 50.000 = 1.925.000 ; 41,0 kg × 50.000 = 2.050.000
	if num(d, "subtotal_amount") != 3975000 || num(d, "total_amount") != 4125000 || num(d, "total_weight_g") != 79500 || str(d, "sale_type") != "live_animal" || str(d, "qty_unit") != "ekor" || str(d, "total_qty") != "2" {
		t.Fatalf("hitung: %v", d)
	}
	ws, _ := r.Body["warnings"].([]any)
	if len(ws) != 1 || !strings.Contains(ws[0].(map[string]any)["message"].(string), "Bobot terakhir 43,2 kg") {
		t.Fatalf("peringatan: %v", ws)
	}
	_ = w
	// preview tidak menyimpan apa pun
	if n := p.count(`SELECT count(*) FROM sales_orders WHERE number LIKE 'SO-%' AND status NOT IN ('draft','proposed','processing')`); n != 0 {
		t.Fatal("preview menyimpan")
	}
	// harga induk memenangkan harga bawaan; harga baris memenangkan keduanya
	body["base_price"] = 60000
	r = p.h.do("POST", "/v1/sales-orders/preview", p.fin, body, nil)
	if num(pjData(r), "subtotal_amount") != 38500*60+41000*60 {
		t.Fatalf("harga induk: %v", pjData(r))
	}
	// per_head
	body = map[string]any{"price_basis": "per_head", "items": []any{lsItem(p.ids["ls1"], nil)}}
	r = p.h.do("POST", "/v1/sales-orders/preview", p.fin, body, nil)
	if num(pjData(r), "subtotal_amount") != 1500000 {
		t.Fatalf("per_head: %v", pjData(r))
	}
	// produk berbobot + satuan + karkas + jasa + custom (campuran)
	cat := arr(p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil))
	svc := cat[0].(map[string]any)["service_id"].(string)
	for _, c := range cat {
		if c.(map[string]any)["kind"] == "aqiqah" {
			svc = c.(map[string]any)["service_id"].(string)
		}
	}
	body = map[string]any{"items": []any{
		map[string]any{"type": "product_weight", "stock_id": p.ids["stock"], "weight_g": 20000},
		map[string]any{"type": "product_unit", "product_id": p.ids["unit"], "qty": "2"},
		map[string]any{"type": "carcass", "carcass_id": p.ids["carcass"]},
		map[string]any{"type": "service", "service_id": svc, "qty": "2.5"},
		map[string]any{"type": "custom", "description": "Ongkos kandang", "qty": 1, "unit_price": 99999},
	}}
	r = p.h.do("POST", "/v1/sales-orders/preview", p.fin, body, nil)
	pjWant(t, r, 200, "")
	d = pjData(r)
	// 20 kg×160.000=3.200.000 ; 2×25.000=50.000 ; 21,4 kg×95.000=2.033.000 ; 2,5×150.000=375.000 ; 99.999
	if num(d, "subtotal_amount") != 3200000+50000+2033000+375000+99999 || str(d, "sale_type") != "mixed" {
		t.Fatalf("campuran: %v", d)
	}
}

// --- validasi SO -------------------------------------------------------------------------------------------------

func testSOValidasi(p *ptest) {
	t := p.t
	// propose tanpa customer & item: semua galat sekaligus
	r := p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "propose"})
	pjWant(t, r, 422, "validation_failed")
	m := pjFieldMsgs(r)
	if m["customer_id"] != "Customer wajib dipilih." || m["items"] != "Tambahkan minimal satu item." {
		t.Fatalf("%v", m)
	}
	pjWant(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"customer_id": p.custID}), 422, "validation_failed") // intent hilang
	// galat per baris
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{
		map[string]any{"type": "livestock", "livestock_id": p.ids["ls1"], "transaction_weight_g": 0},
		map[string]any{"type": "custom", "description": "", "qty": 1, "unit_price": 1000},
		map[string]any{"type": "custom", "description": "x", "qty": 1},
		map[string]any{"type": "xx"},
	}, "extra_costs": map[string]any{"shipping_amount": -1}})
	pjWant(t, r, 422, "validation_failed")
	m = pjFieldMsgs(r)
	if m["items.0.transaction_weight_g"] != "Bobot transaksi wajib diisi dan lebih dari 0." || m["items.1.description"] != "Deskripsi wajib diisi." ||
		m["items.2.unit_price"] != "Harga wajib diisi dan lebih dari 0." || m["extra_costs.shipping_amount"] != "Biaya tidak boleh kurang dari 0." || m["items.3.type"] == "" {
		t.Fatalf("%v", m)
	}
	// ternak tak ada / tak aktif
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(id.New(), nil)}})
	pjWant(t, r, 422, "reference_not_found")
	if pjFieldMsgs(r)["items.0.livestock_id"] != "Ternak tidak ditemukan." {
		t.Fatal(r.Body)
	}
	pjWant(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["lsX"], nil)}}), 422, "reference_not_found")
	pjWant(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": id.New(), "items": []any{}}), 422, "reference_not_found")
	// bobot di luar batas (port)
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls1"], i64(999999))}})
	pjWant(t, r, 422, "out_of_range")
	// stok tidak cukup
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{
		map[string]any{"type": "product_weight", "stock_id": p.ids["stock"], "weight_g": 30000}}})
	pjWant(t, r, 422, "insufficient_stock")
	if pjErrMsg(r) != "Berat melebihi stok tersedia." {
		t.Fatal(pjErrMsg(r))
	}
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{
		map[string]any{"type": "product_unit", "product_id": p.ids["unit"], "qty": "7"}}})
	pjWant(t, r, 422, "insufficient_stock")
	// ternak ganda di satu order
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls1"], nil), lsItem(p.ids["ls1"], nil)}})
	pjWant(t, r, 422, "validation_failed")
	// customer nonaktif: draft boleh, propose/submit tidak
	inactive := "01930000-0000-7000-8000-000000040004"
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "propose", "customer_id": inactive, "items": []any{lsItem(p.ids["ls1"], nil)}})
	pjWant(t, r, 422, "validation_failed")
	if pjFieldMsgs(r)["customer_id"] != "Customer nonaktif tidak dapat dipakai untuk sales order baru." {
		t.Fatal(r.Body)
	}
	// tanpa harga efektif
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{
		map[string]any{"type": "livestock", "livestock_id": p.ids["ls3"]}}, "price_basis": "per_kg"})
	pjWant(t, r, 201, "") // ls3 punya harga bawaan; gunakan ternak tanpa harga bawaan di bawah
	p.w.livestock[p.ids["ls4"]].DefaultPrice = nil
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls4"], nil)}})
	pjWant(t, r, 422, "validation_failed")
	if pjFieldMsgs(r)["items.0.unit_price"] != "Harga belum tersedia. Isi harga baris ini." {
		t.Fatal(r.Body)
	}
	p.w.livestock[p.ids["ls4"]].DefaultPrice = i64(50000)
	// tanpa izin: management 403, ABK 403, manager 403
	for _, tok := range []string{p.mgmt, p.abk, p.mgr} {
		pjWant(t, p.post(tok, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID}), 403, "forbidden")
	}
	// tanpa Idempotency-Key
	pjWant(t, p.h.do("POST", "/v1/sales-orders", p.fin, map[string]any{"intent": "save_draft"}, nil), 400, "bad_request")
}

// --- submit ----------------------------------------------------------------------------------------------------

func today() string { return httpx.FormatDate(time.Now()) }

func dayPtr(n int) *time.Time {
	d := time.Now().In(httpx.Jakarta).AddDate(0, 0, n)
	c := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
	return &c
}

func testSOSubmit(p *ptest) {
	t := p.t
	svc := ""
	for _, c := range arr(p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil)) {
		if c.(map[string]any)["kind"] == "aqiqah" {
			svc = c.(map[string]any)["service_id"].(string)
		}
	}
	w43 := int64(40000) // beda dari bobot terakhir ls2 (43,2 kg) → Timbang Jual
	body := map[string]any{"intent": "submit", "customer_id": p.custID, "order_date": today(), "customer_po": "PO-1", "items": []any{
		lsItem(p.ids["ls1"], nil), lsItem(p.ids["ls2"], &w43),
		map[string]any{"type": "product_weight", "stock_id": p.ids["stock"], "weight_g": 20000},
		map[string]any{"type": "carcass", "carcass_id": p.ids["carcass"]},
		map[string]any{"type": "service", "service_id": svc, "qty": "1"},
	}, "extra_costs": map[string]any{"shipping_amount": 100000, "shipping_note": "antar ke lokasi", "other_amount": 5000}}
	key := nk()
	r := p.h.do("POST", "/v1/sales-orders", p.fin, body, key)
	pjWant(t, r, 201, "")
	so := pjData(r)
	p.ids["so"] = str(so, "id")
	// 1.925.000 + 2.000.000 + 3.200.000 + 2.033.000 + 150.000 = 9.308.000 ; + 105.000
	if str(so, "status") != "processing" || num(so, "subtotal_amount") != 9308000 || num(so, "total_amount") != 9413000 || so["has_documents"] != true {
		t.Fatalf("SO: %v", so)
	}
	flow := sub(so, "document_flow")
	nt, inv := sub(flow, "weigh_note"), sub(flow, "invoice")
	// 05 §3: kwitansi baru terbit saat pembayaran — submit SO tidak membuat kwitansi.
	if str(nt, "status") != "completed" || num(nt, "head_count") != 2 || num(nt, "total_weight_g") != 78500 || str(inv, "status") != "unpaid" || flow["receipt"] != nil ||
		num(inv, "total_amount") != 9413000 || str(flow, "completion_state") != "invoice_unpaid" {
		t.Fatalf("flow: %v", flow)
	}
	p.ids["inv"], p.ids["nt"] = str(inv, "id"), str(nt, "id")
	// replay idempoten: respons sama, tidak ada dokumen ganda
	r2 := p.h.do("POST", "/v1/sales-orders", p.fin, body, key)
	if r2.Header.Get("Idempotent-Replayed") != "true" || str(pjData(r2), "id") != p.ids["so"] {
		t.Fatal("replay")
	}
	// submit ulang dengan kunci baru → 409, tetap satu set dokumen
	pjWant(t, p.post(p.fin, "/v1/sales-orders/"+p.ids["so"]+"/submit", map[string]any{}), 409, "state_conflict")
	for _, tbl := range []string{"weigh_notes", "invoices"} {
		if n := p.count(`SELECT count(*) FROM `+tbl+` WHERE sales_order_id = $1`, p.ids["so"]); n != 1 {
			t.Fatalf("%s = %d", tbl, n)
		}
	}
	if n := p.count(`SELECT count(*) FROM receipts WHERE invoice_id = $1`, p.ids["inv"]); n != 0 {
		t.Fatalf("kwitansi sebelum bayar = %d, want 0", n)
	}
	// efek lintas domain
	if len(p.w.weighings) != 1 || p.w.weighings[0] != p.ids["ls2"] {
		t.Fatalf("timbang jual: %v", p.w.weighings)
	}
	if len(p.w.revenue) != 1 || p.w.revenue[0].Kind != "issued" || p.w.revenue[0].Amount != 9413000 || !p.w.reserved[p.ids["stock"]] {
		t.Fatalf("pendapatan/reservasi: %v %v", p.w.revenue, p.w.reserved)
	}
	// detail invoice: terbilang, biaya, uraian
	r = p.h.do("GET", "/v1/invoices/"+p.ids["inv"], p.fin, nil, nil)
	pjWant(t, r, 200, "")
	d := pjData(r)
	if str(d, "amount_in_words") != "sembilan juta empat ratus tiga belas ribu rupiah" || num(d, "outstanding_amount") != 9413000 || num(d, "term_days") != 14 ||
		len(sub2(d, "items")) != 5 || len(sub2(d, "extra_costs")) != 2 {
		t.Fatalf("invoice: %v", d)
	}
	if a := sub2(d, "allowed_actions"); len(a) != 4 { // view_pdf, record_payment, + revise, void (kontrak 07 §6.13.3)
		t.Fatalf("aksi invoice: %v", a)
	}
	r = p.h.do("GET", "/v1/weigh-notes/"+p.ids["nt"], p.fin, nil, nil)
	if _, bad := pjData(r)["total_amount"]; bad || len(sub2(pjData(r), "lines")) != 2 {
		t.Fatalf("nota: %v", pjData(r))
	}
	// SO terkunci: ternak/karkas sama tidak dapat dipakai SO lain; sumber item tidak menampilkannya
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls1"], nil)}})
	pjWant(t, r, 422, "validation_failed")
	if pjFieldMsgs(r)["items.0.livestock_id"] != "Ternak sudah ada di sales order lain." {
		t.Fatal(r.Body)
	}
	r = p.h.do("GET", "/v1/sales-orders/item-sources/livestock", p.fin, nil, nil)
	for _, x := range arr(r) {
		if e := str(x.(map[string]any), "eartag"); e == "DMB-0142" || e == "DMB-0143" {
			t.Fatal("ternak terkunci tampil di sumber")
		}
	}
	r = p.h.do("GET", "/v1/sales-orders/item-sources/livestock?exclude_sales_order_id="+p.ids["so"], p.fin, nil, nil)
	found := false
	for _, x := range arr(r) {
		found = found || str(x.(map[string]any), "eartag") == "DMB-0142"
	}
	if !found {
		t.Fatal("exclude_sales_order_id harus menampilkan ternak milik order itu")
	}
	r = p.h.do("GET", "/v1/sales-orders/item-sources/carcasses", p.fin, nil, nil)
	if len(arr(r)) != 0 {
		t.Fatalf("karkas terkunci: %v", r.Body)
	}
	// stok tersedia = fisik − dipesan
	r = p.h.do("GET", "/v1/sales-orders/item-sources/products", p.fin, nil, nil)
	if len(arr(r)) != 1 || num(arr(r)[0].(map[string]any), "available_weight_g") != 2500 {
		t.Fatalf("produk: %v", r.Body)
	}
	if len(r.Body["unit_products"].([]any)) != 1 {
		t.Fatalf("unit_products: %v", r.Body)
	}
	// SO baru tidak boleh melewati stok yang dipesan
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{
		map[string]any{"type": "product_weight", "stock_id": p.ids["stock"], "weight_g": 3000}}})
	pjWant(t, r, 422, "insufficient_stock")

	// Konkurensi: dua submit paralel pada satu draft (kunci berbeda) → tepat satu berhasil.
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls7"], nil)}})
	pjWant(t, r, 201, "")
	draftID := str(pjData(r), "id")
	var wg sync.WaitGroup
	results := make([]int, 4)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = p.post(p.fin, "/v1/sales-orders/"+draftID+"/submit", map[string]any{}).Status
		}(i)
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, s := range results {
		switch s {
		case 200:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != 3 {
		t.Fatalf("submit paralel: %v", results)
	}
	if n := p.count(`SELECT count(*) FROM invoices WHERE sales_order_id = $1`, draftID); n != 1 {
		t.Fatalf("invoice ganda: %d", n)
	}
	// nomor dokumen unik di bawah beban paralel
	var wg2 sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "order_date": "2026-01-15"})
		}()
	}
	wg2.Wait()
	if n := p.count(`SELECT count(DISTINCT number) FROM sales_orders WHERE order_date = '2026-01-15'`); n != 6 {
		t.Fatalf("nomor SO tidak unik: %d", n)
	}
	// periode tertutup pada submit
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "order_date": "2025-03-10", "items": []any{
		map[string]any{"type": "custom", "description": "Jasa lama", "qty": 1, "unit_price": 1000}}})
	pjWant(t, r, 201, "")
	closedSO := str(pjData(r), "id")
	p.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, 2025, 3, 'closed', now())`, DevFarmID)
	r = p.post(p.fin, "/v1/sales-orders/"+closedSO+"/submit", map[string]any{})
	pjWant(t, r, 422, "period_closed")
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": p.custID, "order_date": "2025-03-11", "items": []any{
		map[string]any{"type": "custom", "description": "Jasa lama", "qty": 1, "unit_price": 1000}}})
	pjWant(t, r, 422, "period_closed")
	if n := p.count(`SELECT count(*) FROM sales_orders WHERE order_date = '2025-03-11'`); n != 0 {
		t.Fatal("transaksi harus dibatalkan penuh saat period_closed")
	}
}

func testSODraft(p *ptest) {
	t := p.t
	r := p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls5"], nil)}})
	pjWant(t, r, 201, "")
	d := pjData(r)
	id0, ver := str(d, "id"), int(num(d, "version"))
	if str(d, "status") != "draft" || len(sub2(d, "allowed_actions")) != 3 {
		t.Fatalf("draft: %v", d)
	}
	// ubah: gantikan isi, lepaskan kunci ternak lama
	r = p.h.do("PATCH", "/v1/sales-orders/"+id0, p.fin, map[string]any{"version": ver, "note": "ubah", "items": []any{lsItem(p.ids["ls6"], nil)}}, nil)
	pjWant(t, r, 200, "")
	if num(pjData(r), "version") != float64(ver+1) || len(sub2(pjData(r), "items")) != 1 {
		t.Fatalf("ubah: %v", pjData(r))
	}
	pjWant(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls5"], nil)}}), 201, "") // kunci ls5 terlepas
	pjWant(t, p.h.do("PATCH", "/v1/sales-orders/"+id0, p.fin, map[string]any{"version": ver, "note": "x"}, nil), 409, "stale_version")
	pjWant(t, p.h.do("PATCH", "/v1/sales-orders/"+id0, p.fin, map[string]any{"note": "x"}, nil), 422, "validation_failed")
	// ajukan
	r = p.post(p.fin, "/v1/sales-orders/"+id0+"/propose", map[string]any{})
	pjWant(t, r, 200, "")
	if str(pjData(r), "status") != "proposed" || p.count(`SELECT count(*) FROM invoices WHERE sales_order_id = $1`, id0) != 0 {
		t.Fatalf("propose: %v", pjData(r))
	}
	pjWant(t, p.post(p.fin, "/v1/sales-orders/"+id0+"/propose", map[string]any{}), 409, "state_conflict")
	r = p.h.do("PATCH", "/v1/sales-orders/"+id0, p.fin, map[string]any{"version": 99, "note": "x"}, nil)
	pjWant(t, r, 409, "state_conflict")
	if pjErrMsg(r) != "Sales order yang sudah diajukan tidak dapat diubah." {
		t.Fatal(pjErrMsg(r))
	}
	// draft kosong tidak dapat diajukan
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID})
	pjWant(t, r, 201, "")
	r = p.post(p.fin, "/v1/sales-orders/"+str(pjData(r), "id")+"/propose", map[string]any{})
	pjWant(t, r, 422, "validation_failed")
	// submit dari proposed
	r = p.post(p.fin, "/v1/sales-orders/"+id0+"/submit", map[string]any{})
	pjWant(t, r, 200, "")
	if str(pjData(r), "status") != "processing" {
		t.Fatal(pjData(r))
	}
	// selesaikan sebelum waktunya
	r = p.post(p.fin, "/v1/sales-orders/"+id0+"/complete", map[string]any{})
	pjWant(t, r, 409, "state_conflict")
	if pjErrMsg(r) != "Masih ada invoice yang belum lunas." {
		t.Fatal(pjErrMsg(r))
	}
	// pembatalan SO (web) melepas kunci ternak — dipicu trigger
	p.exec(`UPDATE sales_orders SET status = 'cancelled' WHERE id = $1`, id0)
	pjWant(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": p.custID, "items": []any{lsItem(p.ids["ls6"], nil)}}), 201, "")
	r = p.post(p.fin, "/v1/sales-orders/"+id0+"/complete", map[string]any{})
	pjWant(t, r, 409, "state_conflict")
	if pjErrMsg(r) != "Sales order dibatalkan." {
		t.Fatal(pjErrMsg(r))
	}
	// nota yang dipakai invoice aktif tidak boleh dibatalkan
	if _, err := p.h.app.DB.Pool().Exec(context.Background(), `UPDATE weigh_notes SET status = 'cancelled' WHERE id = $1`, p.ids["nt"]); err == nil {
		t.Fatal("nota dipakai invoice aktif harus ditolak")
	}
}
