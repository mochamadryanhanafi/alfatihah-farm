package app

import (
	"testing"

	"afms-api/internal/platform/id"
)

// ---------------------------------------------------------------------------------------------------------------------
// Penjualan: allowed_actions aksi baru + blok pembatalan + invoice items[].id/revision/version (kontrak 07 §6.13).

func (e *opsEnv) klActs(tok, path string) []any {
	e.t.Helper()
	r := e.want(e.get(tok, path), 200, "", path)
	a, _ := opsJ(r.Body, "data", "allowed_actions").([]any)
	return a
}

func klWant(t *testing.T, what string, acts []any, want []string, deny []string) {
	t.Helper()
	for _, w := range want {
		if !klHas(acts, w) {
			t.Fatalf("%s: harus memuat %q, dapat %v", what, w, acts)
		}
	}
	for _, d := range deny {
		if klHas(acts, d) {
			t.Fatalf("%s: tidak boleh memuat %q, dapat %v", what, d, acts)
		}
	}
}

func TestKlPenjualanAksiBaru(t *testing.T) {
	e := newOpsEnv(t)
	viewer := e.user("klviewer", "sales.view", "invoice.view", "payment.view", "shipment.view", "customer.view")
	voider := e.user("klvoider", "sales.view", "sales.void", "invoice.view", "invoice.void", "payment.view", "payment.void", "shipment.view", "shipment.void")
	nomoney := e.user("klnomoney", "sales.view", "invoice.view", "invoice.manage", "invoice.void")
	ls := e.freeLivestock(3)

	// --- SO draft: cancel + delete + edit_chiller (finance); pemegang sales.void: tanpa edit_chiller; viewer: tidak ada ---
	r := e.so("save_draft", opsLive(ls[0], 50000))
	draft, dver := opsS(r.Body, "data", "id"), opsF(r.Body, "data", "version")
	klWant(t, "SO draft finance", e.klActs(e.fin, "/v1/sales-orders/"+draft), []string{"cancel", "delete", "edit_chiller", "edit", "submit"}, nil)
	klWant(t, "SO draft voider", e.klActs(voider, "/v1/sales-orders/"+draft), []string{"cancel", "delete"}, []string{"edit_chiller", "edit"})
	klWant(t, "SO draft viewer", e.klActs(viewer, "/v1/sales-orders/"+draft), nil, []string{"cancel", "delete", "edit_chiller"})
	if opsJ(e.get(e.fin, "/v1/sales-orders/"+draft).Body, "data", "cancellation") != nil {
		t.Fatal("SO aktif: cancellation null")
	}
	e.want(e.post(e.fin, "/v1/sales-orders/"+draft+"/cancel", map[string]any{"reason": "pelanggan batal", "version": dver}), 200, "", "batal draft")
	g := e.want(e.get(e.fin, "/v1/sales-orders/"+draft), 200, "", "SO batal").Body
	if opsS(g, "data", "cancellation", "reason") != "pelanggan batal" || opsS(g, "data", "cancellation", "at") == "" || opsS(g, "data", "cancellation", "by", "name") == "" ||
		opsS(g, "data", "status") != "cancelled" {
		t.Fatalf("blok cancellation SO: %v", g)
	}
	klWant(t, "SO batal", e.klActs(e.fin, "/v1/sales-orders/"+draft), nil, []string{"cancel", "delete", "edit_chiller"})

	// --- SO processing + invoice + nota timbang ---
	r = e.so("submit", opsLive(ls[1], 50000))
	so, inv := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id")
	wn := opsS(r.Body, "data", "document_flow", "weigh_note", "id")
	total := int64(opsF(r.Body, "data", "total_amount"))
	klWant(t, "SO processing", e.klActs(e.fin, "/v1/sales-orders/"+so), []string{"cancel", "edit_chiller"}, []string{"delete"})
	// invoice: items[].id, revision, version, revise + void
	d := e.want(e.get(e.fin, "/v1/invoices/"+inv), 200, "", "invoice").Body
	items, _ := opsJ(d, "data", "items").([]any)
	if len(items) == 0 || opsS(items[0], "id") != e.s(`SELECT id::text FROM invoice_items WHERE invoice_id = $1 ORDER BY seq LIMIT 1`, inv) {
		t.Fatalf("items[].id: %v", items)
	}
	if opsF(d, "data", "revision") != 0 || opsF(d, "data", "version") < 1 || opsJ(d, "data", "cancellation") != nil {
		t.Fatalf("revision/version/cancellation: %v", d)
	}
	klWant(t, "invoice fin", e.klActs(e.fin, "/v1/invoices/"+inv), []string{"view_pdf", "record_payment", "revise", "void"}, nil)
	klWant(t, "invoice voider (tanpa invoice.manage)", e.klActs(voider, "/v1/invoices/"+inv), []string{"void"}, []string{"revise"})
	// 💰: tanpa finance.view, revise (PATCH butuh finance.view) tidak ditawarkan dan tak ada rupiah
	klWant(t, "invoice nomoney", e.klActs(nomoney, "/v1/invoices/"+inv), []string{"void"}, []string{"revise"})
	nm := e.want(e.get(nomoney, "/v1/invoices/"+inv), 200, "", "invoice tanpa uang").Body
	nmItems, _ := opsJ(nm, "data", "items").([]any)
	if opsJ(nm, "data", "total_amount") != nil || len(nmItems) == 0 || opsJ(nmItems[0], "unit_price") != nil {
		t.Fatalf("rupiah bocor: %v", nm)
	}
	if opsS(nmItems[0], "id") == "" {
		t.Fatal("id baris tetap ada tanpa finance.view")
	}
	// nota timbang completed + invoice aktif: tanpa void
	klWant(t, "WN dengan invoice aktif", e.klActs(e.fin, "/v1/weigh-notes/"+wn), []string{"view_pdf"}, []string{"void", "delete", "edit_lines", "complete"})

	// pembayaran sebagian: invoice & SO kehilangan void/cancel; pembayaran punya void
	pay := opsS(e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": total / 2, "method": "transfer"}), 201, "", "bayar").Body, "data", "id")
	klWant(t, "invoice dibayar", e.klActs(e.fin, "/v1/invoices/"+inv), []string{"revise"}, []string{"void"})
	klWant(t, "SO dibayar", e.klActs(e.fin, "/v1/sales-orders/"+so), nil, []string{"cancel"})
	klWant(t, "pembayaran fin", e.klActs(e.fin, "/v1/payments/"+pay), []string{"view_receipt_pdf", "void"}, nil)
	klWant(t, "pembayaran voider", e.klActs(voider, "/v1/payments/"+pay), []string{"void"}, nil)
	klWant(t, "pembayaran viewer", e.klActs(viewer, "/v1/payments/"+pay), nil, []string{"void"})
	e.want(e.post(e.fin, "/v1/payments/"+pay+"/void", map[string]any{"reason": "salah catat"}), 200, "", "void bayar")
	pd := e.want(e.get(e.fin, "/v1/payments/"+pay), 200, "", "bayar void").Body
	if opsS(pd, "data", "void", "reason") != "salah catat" || opsS(pd, "data", "status") != "void" {
		t.Fatalf("blok void pembayaran: %v", pd)
	}
	klWant(t, "pembayaran void", e.klActs(e.fin, "/v1/payments/"+pay), nil, []string{"void"})
	klWant(t, "invoice setelah void bayar", e.klActs(e.fin, "/v1/invoices/"+inv), []string{"void"}, nil)

	// surat jalan + pengiriman
	dn, ship := e.dn(inv)
	klWant(t, "SJ", e.klActs(e.fin, "/v1/delivery-notes/"+dn), []string{"view_pdf", "edit", "depart", "void"}, nil)
	klWant(t, "SJ viewer", e.klActs(viewer, "/v1/delivery-notes/"+dn), nil, []string{"edit", "void"})
	klWant(t, "pengiriman belum berangkat", e.klActs(e.fin, "/v1/shipments/"+ship), []string{"depart", "cancel"}, nil)
	klWant(t, "pengiriman voider", e.klActs(voider, "/v1/shipments/"+ship), []string{"cancel"}, []string{"depart"})
	klWant(t, "pengiriman viewer", e.klActs(viewer, "/v1/shipments/"+ship), nil, []string{"cancel", "depart"})
	e.want(e.post(e.fin, "/v1/delivery-notes/"+dn+"/void", map[string]any{"reason": "alamat berubah"}), 200, "", "void SJ")
	dd := e.want(e.get(e.fin, "/v1/delivery-notes/"+dn), 200, "", "SJ void").Body
	if opsS(dd, "data", "void", "reason") != "alamat berubah" || opsS(dd, "data", "void", "by", "name") == "" || opsS(dd, "data", "void_reason") != "alamat berubah" {
		t.Fatalf("blok void SJ: %v", dd)
	}
	klWant(t, "SJ void", e.klActs(e.fin, "/v1/delivery-notes/"+dn), nil, []string{"edit", "void", "depart"})
	sd := e.want(e.get(e.fin, "/v1/shipments/"+ship), 200, "", "pengiriman batal").Body
	if opsS(sd, "data", "status") != "cancelled" || opsS(sd, "data", "cancellation", "reason") == "" {
		t.Fatalf("blok cancellation pengiriman: %v", sd)
	}
	klWant(t, "pengiriman batal", e.klActs(e.fin, "/v1/shipments/"+ship), nil, []string{"cancel", "depart"})

	// void invoice → blok cancellation + nota timbang bisa dibatalkan
	e.want(e.post(e.fin, "/v1/invoices/"+inv+"/void", map[string]any{"reason": "invoice salah", "version": e.invVer(inv)}), 200, "", "void invoice")
	vd := e.want(e.get(e.fin, "/v1/invoices/"+inv), 200, "", "invoice void").Body
	if opsS(vd, "data", "cancellation", "reason") != "invoice salah" {
		t.Fatalf("cancellation invoice: %v", vd)
	}
	klWant(t, "invoice batal", e.klActs(e.fin, "/v1/invoices/"+inv), []string{"view_pdf"}, []string{"revise", "void", "record_payment"})
	klWant(t, "WN tanpa invoice aktif", e.klActs(e.fin, "/v1/weigh-notes/"+wn), []string{"void"}, nil)
	klWant(t, "WN viewer", e.klActs(viewer, "/v1/weigh-notes/"+wn), nil, []string{"void"})
	e.want(e.post(e.fin, "/v1/weigh-notes/"+wn+"/void", map[string]any{"reason": "nota salah"}), 200, "", "void WN")
	wd := e.want(e.get(e.fin, "/v1/weigh-notes/"+wn), 200, "", "WN void").Body
	if opsS(wd, "data", "void", "reason") != "nota salah" || opsS(wd, "data", "status") != "cancelled" || opsS(wd, "data", "void", "by", "name") == "" {
		t.Fatalf("blok void WN: %v", wd)
	}
	klWant(t, "WN batal", e.klActs(e.fin, "/v1/weigh-notes/"+wn), nil, []string{"void"})

	// WN draft lama: edit_lines, complete, delete (+ tanpa izin)
	wid := id.New()
	e.exec(`INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, date, head_count) VALUES ($1, $2, $3, 'draft', $4, $5::date, 0)`, wid, DevFarmID, "NT-KL-"+wid[24:], e.cust, opsToday())
	klWant(t, "WN draft", e.klActs(e.fin, "/v1/weigh-notes/"+wid), []string{"edit_lines", "complete", "delete"}, []string{"void"})
	klWant(t, "WN draft voider", e.klActs(voider, "/v1/weigh-notes/"+wid), []string{"delete"}, []string{"edit_lines", "complete"})
	klWant(t, "WN draft viewer", e.klActs(viewer, "/v1/weigh-notes/"+wid), nil, []string{"delete", "edit_lines", "complete"})

	// revisi menaikkan revision; revision tampil di GET
	r = e.so("submit", opsLive(ls[2], 50000))
	inv2 := opsS(r.Body, "data", "document_flow", "invoice", "id")
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv2, map[string]any{"version": e.invVer(inv2), "reason": "koreksi PO", "customer_po": "PO-KL"}), 200, "", "revisi")
	if opsF(e.get(e.fin, "/v1/invoices/"+inv2).Body, "data", "revision") != 1 {
		t.Fatal("revision harus 1 setelah revisi")
	}

	// customer: delete hanya bila belum punya transaksi dan ada customer.manage
	empty := e.customer("Customer Kosong KL")
	klWant(t, "customer kosong", e.klActs(e.fin, "/v1/customers/"+empty), []string{"edit", "delete"}, nil)
	klWant(t, "customer bertransaksi", e.klActs(e.fin, "/v1/customers/"+e.cust), []string{"edit"}, []string{"delete"})
	klWant(t, "customer viewer", e.klActs(viewer, "/v1/customers/"+empty), nil, []string{"edit", "delete"})
}
