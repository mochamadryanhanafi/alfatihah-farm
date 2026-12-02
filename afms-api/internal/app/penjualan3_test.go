package app

import (
	"context"
	"strings"

	"afms-api/internal/platform/id"
)

var moneyKeys = []string{"unit_price", "subtotal_amount", "total_amount", "paid_amount", "outstanding_amount", "amount", "receivable_amount", "amount_in_words",
	"extra_costs", "default_price", "base_price", "received_amount", "overpaid_amount", "invoice_summary", "total_purchase_amount", "total_paid_amount",
	"overdue_amount", "average_order_amount", "invoice_total_amount", "invoice_shipping_amount", "extra_cost_total_amount"}

// findMoney mencari kunci uang di JSON mana pun (termasuk summary dan warnings).
func findMoney(v any, path string) string {
	switch x := v.(type) {
	case map[string]any:
		for k, vv := range x {
			for _, mk := range moneyKeys {
				if k == mk {
					return path + "." + k
				}
			}
			if r := findMoney(vv, path+"."+k); r != "" {
				return r
			}
		}
	case []any:
		for _, vv := range x {
			if r := findMoney(vv, path+"[]"); r != "" {
				return r
			}
		}
	}
	return ""
}

func testJasaLookup(p *ptest) {
	t := p.t
	want(t, p.h.do("GET", "/v1/services", p.fin, nil, nil), 422, "validation_failed")
	r := p.h.do("GET", "/v1/services?kind=aqiqah", p.fin, nil, nil)
	want(t, r, 200, "")
	if len(arr(r)) < 3 { // 2 dari seed + 1 dari uji (jasa aqiqah di SO submit)
		t.Fatalf("jasa aqiqah: %d", len(arr(r)))
	}
	s := sub(r.Body, "summary")
	if sub(s, "aqiqah_this_month") == nil || sub(s, "fertilizer_this_month") == nil || sub(s, "filtered") == nil {
		t.Fatalf("ringkasan jasa: %v", s)
	}
	r = p.h.do("GET", "/v1/services?kind=fertilizer&q=zzz", p.fin, nil, nil)
	if len(arr(r)) != 0 {
		t.Fatal("kosong karena saringan")
	}
	r = p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil)
	if len(arr(r)) != 2 {
		t.Fatalf("katalog: %v", r.Body)
	}
	// lookup
	r = p.h.do("GET", "/v1/lookups/customers", p.mgr, nil, nil)
	want(t, r, 200, "")
	if num(sub(r.Body, "page"), "total") != 10 { // 11 customer, 1 nonaktif
		t.Fatalf("lookup customers: %v", r.Body["page"])
	}
	r = p.h.do("GET", "/v1/lookups/customers?include_inactive=true", p.fin, nil, nil)
	if num(sub(r.Body, "page"), "total") != 11 {
		t.Fatal("include_inactive")
	}
	r = p.h.do("GET", "/v1/lookups/payment-methods", p.fin, nil, nil)
	if len(arr(r)) != 5 || arr(r)[1].(map[string]any)["is_default"] != true {
		t.Fatalf("metode: %v", r.Body)
	}
	// nota timbang: daftar, ringkasan, cari eartag
	r = p.h.do("GET", "/v1/weigh-notes?q=DMB-0142", p.fin, nil, nil)
	if len(arr(r)) != 1 || num(sub(r.Body, "summary"), "head_count") != 2 {
		t.Fatalf("cari eartag: %v", r.Body)
	}
	if len(arr(p.h.do("GET", "/v1/weigh-notes?q=zzz", p.fin, nil, nil))) != 0 {
		t.Fatal("nota kosong")
	}
	want(t, p.h.do("GET", "/v1/weigh-notes?status=zzz", p.fin, nil, nil), 400, "bad_request")
	r = p.h.do("GET", "/v1/sales-orders", p.fin, nil, nil)
	if num(sub(r.Body, "summary"), "order_count") < 8 {
		t.Fatalf("ringkasan SO: %v", r.Body["summary"])
	}
	want(t, p.h.do("GET", "/v1/sales-orders?status=zzz", p.fin, nil, nil), 400, "bad_request")
	want(t, p.h.do("GET", "/v1/sales-orders?period=custom", p.fin, nil, nil), 400, "bad_request")
	want(t, p.h.do("GET", "/v1/sales-orders?limit=500", p.fin, nil, nil), 400, "bad_request")
	r = p.h.do("GET", "/v1/sales-orders?sale_type=aqiqah_service", p.fin, nil, nil)
	if len(arr(r)) < 2 {
		t.Fatalf("saring jenis: %d", len(arr(r)))
	}
	// SO batal tidak dijumlahkan kecuali dipilih (A-13)
	canc := p.h.do("GET", "/v1/sales-orders?status=cancelled", p.fin, nil, nil)
	if len(arr(canc)) != 1 || num(sub(canc.Body, "summary"), "total_amount") == 0 {
		t.Fatalf("batal: %v", canc.Body)
	}
}

func testPeran(p *ptest) {
	t := p.t
	soID, invID, rcID, ntID := p.ids["so"], p.ids["inv"], p.ids["rc"], p.ids["nt"]
	// peran tanpa finance.view: tidak ada field uang di endpoint mana pun
	get := []string{"/v1/customers", "/v1/customers/" + p.custID, "/v1/customers/" + p.custID + "/invoices", "/v1/customers/" + p.custID + "/sales-orders",
		"/v1/customers/" + p.custID + "/payments", "/v1/sales-orders", "/v1/sales-orders/" + soID, "/v1/weigh-notes", "/v1/weigh-notes/" + ntID, "/v1/invoices",
		"/v1/invoices/" + invID, "/v1/receipts", "/v1/receipts/" + rcID, "/v1/payments", "/v1/delivery-notes", "/v1/delivery-notes/" + p.ids["dn"], "/v1/shipments",
		"/v1/shipments/" + p.ids["sh"], "/v1/services?kind=aqiqah", "/v1/services/catalog", "/v1/lookups/open-invoices", "/v1/lookups/customers",
		"/v1/sales-orders/item-sources/livestock", "/v1/sales-orders/item-sources/products", "/v1/sales-orders/item-sources/carcasses"}
	for _, path := range get {
		r := p.h.do("GET", path, p.nofin, nil, nil)
		want(t, r, 200, "")
		if k := findMoney(r.Body, ""); k != "" {
			t.Fatalf("%s bocor uang tanpa finance.view: %s", path, k)
		}
	}
	// preview juga tanpa uang
	r := p.h.do("POST", "/v1/sales-orders/preview", p.nofin, map[string]any{"items": []any{lsItem(p.ids["ls8"], nil)}}, nil)
	want(t, r, 200, "")
	if k := findMoney(r.Body, ""); k != "" {
		t.Fatalf("preview bocor %s", k)
	}
	// management: baca penuh dengan uang, tulis 403, allowed_actions []
	for _, path := range []string{"/v1/sales-orders/" + soID, "/v1/invoices/" + invID, "/v1/receipts/" + rcID, "/v1/payments", "/v1/customers/" + p.custID} {
		r := p.h.do("GET", path, p.mgmt, nil, nil)
		want(t, r, 200, "")
		if findMoney(r.Body, "") == "" {
			t.Fatalf("management harus menerima uang di %s", path)
		}
	}
	r = p.h.do("GET", "/v1/sales-orders/"+soID, p.mgmt, nil, nil)
	if len(sub2(data(r), "allowed_actions")) != 0 {
		t.Fatalf("aksi management: %v", data(r)["allowed_actions"])
	}
	for _, path := range []string{"/v1/customers", "/v1/payments", "/v1/delivery-notes", "/v1/sales-orders/" + soID + "/submit", "/v1/shipments/" + p.ids["sh"] + "/depart"} {
		want(t, p.post(p.mgmt, path, map[string]any{}), 403, "forbidden")
	}
	// farm-manager: hanya customer.view
	for _, path := range []string{"/v1/sales-orders", "/v1/invoices", "/v1/receipts", "/v1/payments", "/v1/weigh-notes", "/v1/shipments", "/v1/delivery-notes", "/v1/services?kind=aqiqah",
		"/v1/lookups/open-invoices", "/v1/services/catalog"} {
		want(t, p.h.do("GET", path, p.mgr, nil, nil), 403, "forbidden")
	}
	r = p.h.do("GET", "/v1/customers/"+p.custID+"/invoices", p.mgr, nil, nil)
	want(t, r, 200, "")
	row := arr(r)[0].(map[string]any)
	if _, hasID := row["id"]; hasID || row["can_open"] != false || findMoney(r.Body, "") != "" {
		t.Fatalf("riwayat farm-manager: %v", row)
	}
	// cold-storage: hanya pengiriman; rujukan tidak dapat dibuka; tanpa uang
	for _, path := range []string{"/v1/sales-orders", "/v1/invoices", "/v1/customers", "/v1/delivery-notes", "/v1/payments"} {
		want(t, p.h.do("GET", path, p.cold, nil, nil), 403, "forbidden")
	}
	want(t, p.h.do("GET", "/v1/shipments", p.cold, nil, nil), 200, "")
	r = p.h.do("GET", "/v1/shipments/"+p.ids["sh"], p.cold, nil, nil)
	want(t, r, 200, "")
	d := data(r)
	for _, k := range []string{"delivery_note", "invoice", "sales_order"} {
		ref := sub(d, k)
		if _, hasID := ref["id"]; hasID || ref["can_open"] != false || str(ref, "number") == "" {
			t.Fatalf("%s untuk cold-storage: %v", k, ref)
		}
	}
	if findMoney(r.Body, "") != "" {
		t.Fatal("pengiriman tidak boleh punya uang")
	}
	// cold-storage dapat memberangkatkan (shipment.manage)
	r = p.post(p.fin, "/v1/delivery-notes", map[string]any{"type": "meat_product", "customer_id": p.custID, "destination": "Y", "items": []any{map[string]any{"note": "z"}}})
	want(t, r, 201, "")
	sh := str(sub(data(r), "shipment"), "id")
	want(t, p.post(p.cold, "/v1/shipments/"+sh+"/depart", map[string]any{}), 200, "")
	// ABK: seluruh modul 403
	for _, path := range []string{"/v1/customers", "/v1/sales-orders", "/v1/weigh-notes", "/v1/invoices", "/v1/receipts", "/v1/delivery-notes", "/v1/payments", "/v1/shipments",
		"/v1/services?kind=aqiqah", "/v1/lookups/customers", "/v1/lookups/open-invoices", "/v1/lookups/payment-methods"} {
		want(t, p.h.do("GET", path, p.abk, nil, nil), 403, "forbidden")
	}
	want(t, p.post(p.abk, "/v1/payments", map[string]any{}), 403, "forbidden")
	want(t, p.h.do("GET", "/v1/invoices", "", nil, nil), 401, "unauthenticated")
	r = p.h.do("GET", "/v1/invoices/"+invID, p.fin, nil, nil)
	if findMoney(r.Body, "") == "" {
		t.Fatal("finance harus menerima uang")
	}
}

func testFarmLain(p *ptest) {
	t := p.t
	ctx := context.Background()
	pool := p.h.app.DB.Pool()
	farm2, cust2, so2 := id.New(), id.New(), id.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, []any{farm2}},
		{`INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, 'Customer Farm Lain')`, []any{cust2, farm2}},
		{`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES ($1, $2, 'SO-2026-11-0001', 'draft', $3, '2026-11-01', 'mixed')`, []any{so2, farm2, cust2}},
	} {
		if _, err := pool.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	want(t, p.h.do("GET", "/v1/customers/"+cust2, p.fin, nil, nil), 404, "not_found")
	want(t, p.h.do("GET", "/v1/sales-orders/"+so2, p.fin, nil, nil), 404, "not_found")
	want(t, p.h.do("PATCH", "/v1/customers/"+cust2, p.fin, map[string]any{"version": 1, "name": "x"}, nil), 404, "not_found")
	want(t, p.post(p.fin, "/v1/sales-orders/"+so2+"/submit", map[string]any{}), 404, "not_found")
	want(t, p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust2}), 422, "reference_not_found")
	for _, c := range arr(p.h.do("GET", "/v1/customers?limit=100", p.fin, nil, nil)) {
		if strings.Contains(str(c.(map[string]any), "name"), "Farm Lain") {
			t.Fatal("customer farm lain bocor di daftar")
		}
	}
	want(t, p.h.do("GET", "/v1/customers", p.fin, nil, map[string]string{"X-Farm-Id": farm2}), 403, "farm_forbidden")
}
