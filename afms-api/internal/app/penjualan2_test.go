package app

import (
	"context"
	"strings"
	"sync"

	"afms-api/internal/platform/id"
)

func custItem(desc string, price int64) map[string]any {
	return map[string]any{"type": "custom", "description": desc, "qty": 1, "unit_price": price}
}

// buatInvoice membuat dan men-submit SO berisi satu baris custom; mengembalikan (soID, invoiceID).
func (p *ptest) buatInvoice(date string, price int64) (string, string) {
	r := p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": p.custID, "order_date": date, "items": []any{custItem("Jasa uji", price)}})
	want(p.t, r, 201, "")
	d := data(r)
	return str(d, "id"), str(sub(sub(d, "document_flow"), "invoice"), "id")
}

func (p *ptest) bayar(tok, inv string, amount int64, extra map[string]any) resp {
	b := map[string]any{"invoice_id": inv, "amount": amount}
	for k, v := range extra {
		b[k] = v
	}
	return p.post(tok, "/v1/payments", b)
}

func testPembayaran(p *ptest) {
	t := p.t
	inv := p.ids["inv"] // total 9.413.000
	// validasi: semua galat sekaligus
	r := p.post(p.fin, "/v1/payments", map[string]any{"amount": 0, "method": "bitcoin", "payment_date": "2999-01-01"})
	want(t, r, 422, "validation_failed")
	m := fieldMsgs(r)
	if m["invoice_id"] != "Invoice wajib dipilih." || m["amount"] != "Nominal wajib diisi, lebih dari 0." || m["method"] != "Metode pembayaran tidak dikenal." ||
		m["payment_date"] != "Tanggal bayar tidak boleh melewati hari ini." {
		t.Fatalf("%v", m)
	}
	want(t, p.bayar(p.fin, id.New(), 1000, nil), 422, "reference_not_found")
	// bukti bayar: tidak ada → 422
	r = p.bayar(p.fin, inv, 1000, map[string]any{"proof_upload_id": id.New()})
	want(t, r, 422, "reference_not_found")
	if fieldMsgs(r)["proof_upload_id"] != "Bukti pembayaran tidak ditemukan. Unggah ulang." {
		t.Fatal(r.Body)
	}
	if n := p.count(`SELECT count(*) FROM payments WHERE invoice_id = $1`, inv); n != 0 {
		t.Fatal("pembayaran gagal tidak boleh tersimpan")
	}
	// bukti milik pengguna lain → ditolak
	upl := id.New()
	var finUser string
	if err := p.h.app.DB.Pool().QueryRow(context.Background(), `SELECT id::text FROM users WHERE email = 'finance@afms.test'`).Scan(&finUser); err != nil {
		t.Fatal(err)
	}
	p.exec(`INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ($1, $2, $3, 'payment_proof', 'image/jpeg', 1258291, 'proof/bukti-transfer.jpg')`, upl, DevFarmID, finUser)

	// sebagian (dengan bukti)
	key := nk()
	body := map[string]any{"invoice_id": inv, "amount": 1000000, "reference_number": "TRF-1", "proof_upload_id": upl, "payment_date": today()}
	r = p.h.do("POST", "/v1/payments", p.fin, body, key)
	want(t, r, 201, "")
	d := data(r)
	if str(d, "outcome") != "partial" || str(sub(d, "invoice"), "status") != "partially_paid" || str(sub(d, "receipt"), "status") != "down_payment" ||
		str(d, "amount_in_words") != "satu juta rupiah" || num(sub(d, "invoice_summary"), "outstanding_amount") != 8413000 {
		t.Fatalf("sebagian: %v", d)
	}
	pr := sub(d, "proof")
	if str(pr, "file_name") != "bukti-transfer.jpg" || !strings.HasPrefix(str(pr, "url"), "https://files.test/") {
		t.Fatalf("bukti: %v", pr)
	}
	if !strings.HasPrefix(str(d, "number"), "BAYAR-") {
		t.Fatal("nomor")
	}
	// 05 §3: kwitansi baru milik pembayaran ini, nominal = pembayaran, terbilang nominal itu.
	p.ids["rc"] = str(sub(d, "receipt"), "id")
	rcd := data(p.h.do("GET", "/v1/receipts/"+p.ids["rc"], p.fin, nil, nil))
	if num(rcd, "amount") != 1000000 || str(rcd, "amount_in_words") != "satu juta rupiah" || str(rcd, "kind") != "payment" || str(rcd, "status") != "down_payment" ||
		str(rcd, "purpose") != "Pembayaran sebagian Invoice "+str(sub(d, "invoice"), "number") || str(sub(rcd, "payment"), "id") != str(d, "id") ||
		len(sub2(rcd, "payments")) != 1 || str(rcd, "date") != today() {
		t.Fatalf("kwitansi DP: %v", rcd)
	}
	r2 := p.h.do("POST", "/v1/payments", p.fin, body, key)
	if r2.Header.Get("Idempotent-Replayed") != "true" || p.count(`SELECT count(*) FROM payments WHERE invoice_id = $1`, inv) != 1 {
		t.Fatal("replay pembayaran")
	}
	// bukti yang sudah dipakai tidak bisa dipakai lagi
	want(t, p.bayar(p.fin, inv, 1000, map[string]any{"proof_upload_id": upl}), 422, "reference_not_found")
	// invoice dan kwitansi mengikuti
	r = p.h.do("GET", "/v1/invoices/"+inv, p.fin, nil, nil)
	if str(data(r), "status") != "partially_paid" || num(data(r), "paid_amount") != 1000000 || len(sub2(data(r), "payments")) != 1 {
		t.Fatalf("invoice: %v", data(r))
	}
	// periode tertutup
	want(t, p.bayar(p.fin, inv, 1000, map[string]any{"payment_date": "2025-03-05"}), 422, "period_closed")

	// kelebihan bayar: sisa 8.413.000, bayar 9.000.000 → lunas + kelebihan 587.000
	r = p.bayar(p.fin, inv, 9000000, nil)
	want(t, r, 201, "")
	d = data(r)
	ws := r.Body["warnings"].([]any)
	if str(d, "outcome") != "overpaid" || num(d, "overpaid_amount") != 587000 || str(sub(d, "invoice"), "status") != "paid" || str(sub(d, "receipt"), "status") != "paid" ||
		len(ws) != 1 || !strings.Contains(ws[0].(map[string]any)["message"].(string), "Rp 587.000") {
		t.Fatalf("lebih: %v %v", d, ws)
	}
	rc2 := sub(d, "receipt")
	if str(rc2, "id") == p.ids["rc"] || num(data(p.h.do("GET", "/v1/receipts/"+str(rc2, "id"), p.fin, nil, nil)), "amount") != 9000000 {
		t.Fatalf("pelunasan harus kwitansi baru sebesar pembayaran: %v", rc2)
	}
	r = p.h.do("GET", "/v1/invoices/"+inv, p.fin, nil, nil)
	if num(data(r), "paid_amount") != 9413000 || num(data(r), "outstanding_amount") != 0 || num(data(r), "overpaid_amount") != 587000 {
		t.Fatalf("invoice lunas: %v", data(r))
	}
	// tiap pembayaran membawa kwitansinya sendiri; kwitansi DP tetap DP & nominalnya tidak berubah
	pays := sub2(data(r), "payments")
	if len(pays) != 2 || str(sub(pays[0].(map[string]any), "receipt"), "id") != p.ids["rc"] || str(sub(pays[1].(map[string]any), "receipt"), "id") != str(rc2, "id") ||
		str(sub(data(r), "receipt"), "id") != str(rc2, "id") {
		t.Fatalf("kwitansi per pembayaran: %v", data(r))
	}
	rcd = data(p.h.do("GET", "/v1/receipts/"+p.ids["rc"], p.fin, nil, nil))
	if str(rcd, "status") != "down_payment" || num(rcd, "amount") != 1000000 {
		t.Fatalf("kwitansi DP berubah: %v", rcd)
	}
	if n := p.count(`SELECT count(*) FROM receipts WHERE invoice_id = $1 AND NOT is_void`, inv); n != 2 {
		t.Fatalf("kwitansi invoice = %d, want 2", n)
	}
	r = p.bayar(p.fin, inv, 1000, nil)
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Invoice sudah lunas atau dibatalkan." {
		t.Fatal(errMsg(r))
	}
	if len(p.w.revenue) < 3 || p.w.revenue[len(p.w.revenue)-1].Kind != "payment" {
		t.Fatalf("pendapatan pembayaran: %v", p.w.revenue)
	}
	hasNote := false
	for _, n := range p.w.notes {
		hasNote = hasNote || n.Kind == "payment.recorded"
		if strings.Contains(n.Body, "Rp") {
			t.Fatal("notifikasi tidak boleh memuat rupiah")
		}
	}
	if !hasNote {
		t.Fatal("notifikasi pembayaran")
	}
	// detail & daftar pembayaran
	r = p.h.do("GET", "/v1/payments", p.fin, nil, nil)
	if num(sub(r.Body, "summary"), "transaction_count") != 3 || num(sub(r.Body, "summary"), "received_amount") != 10200000 {
		t.Fatalf("ringkasan pembayaran: %v", r.Body["summary"])
	}
	one := arr(r)[0].(map[string]any)
	pd := p.h.do("GET", "/v1/payments/"+str(one, "id"), p.fin, nil, nil)
	want(t, pd, 200, "")
	if len(arr(p.h.do("GET", "/v1/payments?method=cash", p.fin, nil, nil))) != 0 || len(arr(p.h.do("GET", "/v1/payments?method=transfer", p.fin, nil, nil))) != 3 {
		t.Fatal("filter metode")
	}
	want(t, p.h.do("GET", "/v1/payments?method=zzz", p.fin, nil, nil), 400, "bad_request")

	// peran tanpa finance.view mencatat pembayaran: tanpa nominal, peringatan tanpa rupiah
	_, inv2 := p.buatInvoice(today(), 500000)
	r = p.bayar(p.nofin, inv2, 600000, nil)
	want(t, r, 201, "")
	d = data(r)
	for _, k := range []string{"amount", "amount_in_words", "invoice_summary", "overpaid_amount"} {
		if _, bad := d[k]; bad {
			t.Fatalf("field uang %s bocor", k)
		}
	}
	if m := r.Body["warnings"].([]any)[0].(map[string]any)["message"].(string); strings.Contains(m, "Rp") {
		t.Fatal("peringatan bocor nominal")
	}
	want(t, p.bayar(p.mgmt, inv2, 1, nil), 403, "forbidden")

	// pembayaran paralel pada satu invoice: tepat satu berhasil
	_, inv3 := p.buatInvoice(today(), 100000)
	var wg sync.WaitGroup
	res := make([]int, 5)
	for i := range res {
		wg.Add(1)
		go func(i int) { defer wg.Done(); res[i] = p.bayar(p.fin, inv3, 100000, nil).Status }(i)
	}
	wg.Wait()
	ok := 0
	for _, s := range res {
		if s == 201 {
			ok++
		} else if s != 409 {
			t.Fatalf("status tak terduga %v", res)
		}
	}
	if ok != 1 {
		t.Fatalf("pembayaran paralel: %v", res)
	}
	if n := p.count(`SELECT count(*) FROM payments WHERE invoice_id = $1`, inv3); n != 1 {
		t.Fatalf("pembayaran ganda %d", n)
	}

	// overdue = turunan
	soOld, invOld := p.buatInvoice("2020-01-01", 200000)
	_ = soOld
	r = p.h.do("GET", "/v1/invoices/"+invOld, p.fin, nil, nil)
	d = data(r)
	if str(d, "status") != "overdue" || d["is_overdue"] != true || num(d, "overdue_days") < 365 || str(d, "due_date") != "2020-01-15" {
		t.Fatalf("overdue: %v", d)
	}
	if n := len(arr(p.h.do("GET", "/v1/invoices?status=overdue", p.fin, nil, nil))); n != 1 {
		t.Fatalf("filter overdue: %d", n)
	}
	r = p.h.do("GET", "/v1/lookups/open-invoices", p.fin, nil, nil)
	if str(arr(r)[0].(map[string]any), "id") != invOld || arr(r)[0].(map[string]any)["is_overdue"] != true {
		t.Fatalf("open-invoices urut jatuh tempo: %v", r.Body)
	}
	r = p.h.do("GET", "/v1/customers/"+p.custID, p.fin, nil, nil)
	if num(data(r), "overdue_amount") != 200000 || num(data(r), "issued_invoice_count") != 6 {
		t.Fatalf("statistik customer: %v", data(r))
	}
	// pembayaran sebagian pada overdue tetap overdue
	want(t, p.bayar(p.fin, invOld, 50000, nil), 201, "")
	r = p.h.do("GET", "/v1/invoices/"+invOld, p.fin, nil, nil)
	if str(data(r), "status") != "overdue" || num(data(r), "outstanding_amount") != 150000 {
		t.Fatalf("overdue sebagian: %v", data(r))
	}
	// daftar invoice: ringkasan, saringan, urut
	r = p.h.do("GET", "/v1/invoices?has_outstanding=true&sort=due_date", p.fin, nil, nil)
	if str(arr(r)[0].(map[string]any), "id") != invOld {
		t.Fatalf("sort due_date: %v", r.Body)
	}
	want(t, p.h.do("GET", "/v1/invoices?sort=total_amount", p.fin, nil, nil), 400, "bad_request")
	r = p.h.do("GET", "/v1/invoices", p.fin, nil, nil)
	if num(sub(r.Body, "summary"), "invoice_count") != 7 {
		t.Fatalf("ringkasan invoice: %v", r.Body["summary"])
	}
	r = p.h.do("GET", "/v1/receipts?status=paid", p.fin, nil, nil)
	if len(arr(r)) != 3 { // pelunasan inv, inv2 (lebih), inv3 — satu kwitansi per pembayaran
		t.Fatalf("kwitansi paid: %v", len(arr(r)))
	}
	r = p.h.do("GET", "/v1/receipts?status=down_payment", p.fin, nil, nil)
	if len(arr(r)) != 3 { // DP inv, sebagian invOld, + kwitansi seed lama
		t.Fatalf("kwitansi dp: %v", len(arr(r)))
	}
}

func testPengiriman(p *ptest) {
	t := p.t
	inv := p.ids["inv"]
	want(t, p.h.do("GET", "/v1/delivery-notes/prefill?invoice_id="+inv, p.mgr, nil, nil), 403, "forbidden")
	r := p.h.do("GET", "/v1/delivery-notes/prefill?invoice_id="+inv, p.fin, nil, nil)
	want(t, r, 200, "")
	d := data(r)
	items := sub2(d, "items")
	if len(items) != 4 || str(d, "type") != "meat_product" || str(d, "purpose") != "Pembelian Daging Domba" {
		t.Fatalf("prefill: %v", d)
	}
	want(t, p.h.do("GET", "/v1/delivery-notes/prefill?invoice_id="+id.New(), p.fin, nil, nil), 404, "not_found")
	// buat dari invoice; baris tak dikenal ditolak
	var dnItems []any
	for _, it := range items {
		m := it.(map[string]any)
		dnItems = append(dnItems, map[string]any{"invoice_item_id": m["invoice_item_id"], "qty": m["qty"], "weight_g": m["weight_g"]})
	}
	bad := map[string]any{"invoice_id": inv, "type": "meat_product", "customer_id": p.custID, "destination": "Solo", "items": []any{
		map[string]any{"invoice_item_id": id.New()}, map[string]any{"weight_g": -1}}}
	r = p.post(p.fin, "/v1/delivery-notes", bad)
	want(t, r, 422, "validation_failed")
	m := fieldMsgs(r)
	if m["items.1.weight_g"] != "Bobot tidak boleh kurang dari 0." {
		t.Fatal(m)
	}
	r = p.post(p.fin, "/v1/delivery-notes", map[string]any{"invoice_id": inv, "customer_id": p.custID})
	want(t, r, 422, "validation_failed")
	m = fieldMsgs(r)
	if m["type"] != "Jenis surat jalan wajib dipilih." || m["destination"] != "Tujuan / alamat kirim wajib diisi." || m["items"] != "Tambahkan minimal satu item barang." {
		t.Fatal(m)
	}
	body := map[string]any{"invoice_id": inv, "type": "meat_product", "customer_id": p.custID, "destination": "Jl. Baru 1", "driver_name": "Rahmat", "items": dnItems}
	r = p.post(p.fin, "/v1/delivery-notes", body)
	want(t, r, 201, "")
	dn := data(r)
	p.ids["dn"] = str(dn, "id")
	if str(dn, "status") != "issued" || str(dn, "shipment_status") != "not_departed" || num(dn, "line_count") != 4 || num(dn, "total_weight_g") != 119900 || str(dn, "total_qty") != "4" {
		t.Fatalf("SJ: %v", dn)
	}
	sj := sub(dn, "shipment")
	if sj["number"] != nil || str(sj, "status") != "not_departed" {
		t.Fatalf("pengiriman: %v", sj)
	}
	p.ids["sh"] = str(sj, "id")
	r = p.post(p.fin, "/v1/delivery-notes", body)
	want(t, r, 409, "state_conflict")
	want(t, p.h.do("GET", "/v1/delivery-notes/prefill?invoice_id="+inv, p.fin, nil, nil), 409, "state_conflict")
	if !contains(sub2(data(p.h.do("GET", "/v1/delivery-notes/"+p.ids["dn"], p.fin, nil, nil)), "allowed_actions"), "depart") {
		t.Fatal("aksi depart")
	}
	if contains(sub2(data(p.h.do("GET", "/v1/delivery-notes/"+p.ids["dn"], p.mgmt, nil, nil)), "allowed_actions"), "depart") {
		t.Fatal("management tidak boleh depart")
	}
	// SJ mandiri (baris manual) dan SJ void tidak punya efek stok
	note := "Daging domba"
	r = p.post(p.fin, "/v1/delivery-notes", map[string]any{"type": "meat_product", "customer_id": p.custID, "destination": "Boyolali",
		"items": []any{map[string]any{"weight_g": 20000, "qty": "1", "note": note}}})
	want(t, r, 201, "")
	sj2 := str(data(r), "id")
	sh2 := str(sub(data(r), "shipment"), "id")
	if str(sub2(data(r), "items")[0].(map[string]any), "title") != "Baris 1" {
		t.Fatal(data(r))
	}

	// depart: stok kurang → 422 dan semuanya dibatalkan
	stock := p.w.stocks[p.ids["stock"]]
	stock.PhysicalWeightG = 100
	r = p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/depart", map[string]any{})
	want(t, r, 422, "insufficient_stock")
	if errMsg(r) != "Stok Daging Paha tidak cukup untuk dikirim." {
		t.Fatal(errMsg(r))
	}
	if str(data(p.h.do("GET", "/v1/shipments/"+p.ids["sh"], p.fin, nil, nil)), "status") != "not_departed" {
		t.Fatal("status pengiriman harus tetap")
	}
	stock.PhysicalWeightG = 22500
	p.w.soldLivestock, p.w.soldCarcass = nil, nil // MarkSold fake tidak ikut rollback → bersihkan; karkas dikembalikan
	p.w.carcasses[p.ids["carcass"]].Sold = false
	// berangkat
	r = p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/depart", map[string]any{})
	want(t, r, 200, "")
	d = data(r)
	if str(d, "status") != "in_transit" || !strings.HasPrefix(str(d, "number"), "KIRIM-") || d["departed_at"] == nil || !contains(sub2(d, "allowed_actions"), "receive") {
		t.Fatalf("berangkat: %v", d)
	}
	if len(p.w.soldLivestock) != 2 || len(p.w.soldCarcass) != 1 || len(p.w.consumed) != 1 || p.w.consumed[0].WeightG != 20000 || p.w.stocks[p.ids["stock"]].PhysicalWeightG != 2500 || p.w.reserved[p.ids["stock"]] {
		t.Fatalf("efek berangkat: %v %v %v", p.w.soldLivestock, p.w.soldCarcass, p.w.consumed)
	}
	if str(data(p.h.do("GET", "/v1/sales-orders/"+p.ids["so"], p.fin, nil, nil)), "status") != "shipped" {
		t.Fatal("SO harus shipped")
	}
	want(t, p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/depart", map[string]any{}), 409, "state_conflict")
	// alias depart via surat jalan mandiri
	r = p.post(p.fin, "/v1/delivery-notes/"+sj2+"/depart", map[string]any{})
	want(t, r, 200, "")
	if str(sub(data(r), "shipment"), "status") != "in_transit" {
		t.Fatal(data(r))
	}

	// terima: validasi
	r = p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"mode": "per_item"})
	want(t, r, 422, "validation_failed")
	m = fieldMsgs(r)
	if m["recipient_name"] != "Nama penerima wajib diisi." || m["items"] != "Isi penerimaan untuk semua item." {
		t.Fatal(m)
	}
	r = p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"recipient_name": "Pak Hasan", "mode": "total_only", "total_received_qty": "-1"})
	want(t, r, 422, "validation_failed")
	if fieldMsgs(r)["total_received_weight_g"] != "Total bobot diterima wajib diisi." {
		t.Fatal(r.Body)
	}
	r = p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"recipient_name": "Pak Hasan", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 20000,
		"items": []any{}})
	want(t, r, 422, "validation_failed")
	r = p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"recipient_name": "Pak Hasan", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 20000,
		"received_at": "2000-01-01T00:00:00+07:00"})
	want(t, r, 422, "validation_failed")
	if fieldMsgs(r)["received_at"] != "Waktu diterima tidak boleh sebelum berangkat." {
		t.Fatal(r.Body)
	}
	// total saja, sama → tanpa selisih
	r = p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"recipient_name": "Pak Hasan", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 20000})
	want(t, r, 200, "")
	if str(data(r), "status") != "received" || data(r)["has_variance"] != false || r.Body["warnings"] != nil || data(r)["variance"] != nil {
		t.Fatalf("total_only: %v", r.Body)
	}
	want(t, p.post(p.fin, "/v1/shipments/"+sh2+"/receive", map[string]any{"recipient_name": "X", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 1}), 409, "state_conflict")
	// per item dengan selisih berat 300 g
	r = p.h.do("GET", "/v1/shipments/"+p.ids["sh"], p.fin, nil, nil)
	var recv []any
	for _, it := range sub2(data(r), "items") {
		m := it.(map[string]any)
		w := num(m, "shipped_weight_g")
		if str(m, "title") == "Daging Paha" {
			w -= 300
		}
		recv = append(recv, map[string]any{"item_id": m["id"], "received_qty": "1", "received_weight_g": w})
	}
	r = p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/receive", map[string]any{"recipient_name": "Pak Hasan", "mode": "per_item", "items": recv, "note": "ok"})
	want(t, r, 200, "")
	d = data(r)
	ws := r.Body["warnings"].([]any)
	if str(d, "status") != "received" || d["has_variance"] != true || num(d, "weight_diff_g") != -300 || str(d, "qty_diff") != "0" || !strings.HasPrefix(str(sub(d, "variance"), "number"), "SELISIH-") ||
		ws[0].(map[string]any)["code"] != "shipment_variance" || ws[0].(map[string]any)["message"] != "Selisih 0 qty · −0,3 kg. Dicatat otomatis untuk ditindaklanjuti." {
		t.Fatalf("selisih: %v %v", d, ws)
	}
	diffItems := 0
	for _, it := range sub2(d, "items") {
		if it.(map[string]any)["is_different"] == true {
			diffItems++
		}
	}
	if diffItems != 1 {
		t.Fatalf("is_different: %d", diffItems)
	}
	// SO belum siap selesai? invoice lunas + pengiriman diterima → ready
	r = p.h.do("GET", "/v1/sales-orders/"+p.ids["so"], p.fin, nil, nil)
	if str(sub(data(r), "document_flow"), "completion_state") != "ready" || !contains(sub2(data(r), "allowed_actions"), "complete") {
		t.Fatalf("siap selesai: %v", data(r))
	}
	want(t, p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/complete", map[string]any{}), 200, "")
	want(t, p.post(p.fin, "/v1/shipments/"+p.ids["sh"]+"/complete", map[string]any{}), 409, "state_conflict")
	r = p.post(p.fin, "/v1/sales-orders/"+p.ids["so"]+"/complete", map[string]any{})
	want(t, r, 200, "")
	if str(data(r), "status") != "completed" || str(sub(data(r), "document_flow"), "completion_state") != "completed" {
		t.Fatalf("selesai: %v", data(r))
	}
	// belum berangkat → tidak dapat diterima
	r = p.post(p.fin, "/v1/delivery-notes", map[string]any{"type": "meat_product", "customer_id": p.custID, "destination": "X", "items": []any{map[string]any{"note": "a"}}})
	sh3 := str(sub(data(r), "shipment"), "id")
	r = p.post(p.fin, "/v1/shipments/"+sh3+"/receive", map[string]any{"recipient_name": "A", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 1})
	want(t, r, 409, "state_conflict")
	want(t, p.post(p.fin, "/v1/shipments/"+sh3+"/complete", map[string]any{}), 409, "state_conflict")
	// daftar & ringkasan KPI
	r = p.h.do("GET", "/v1/shipments", p.fin, nil, nil)
	s := sub(r.Body, "summary")
	if num(s, "not_departed_count") != 2 || num(s, "in_transit_count") != 0 || num(s, "received_count") != 2 {
		t.Fatalf("KPI: %v", s)
	}
	r = p.h.do("GET", "/v1/shipments?status=not_departed", p.fin, nil, nil)
	if len(arr(r)) != 2 || num(sub(r.Body, "summary"), "received_count") != 2 {
		t.Fatalf("saring status tidak boleh mengubah KPI: %v", r.Body)
	}
	if len(arr(p.h.do("GET", "/v1/delivery-notes?type=live_animal", p.fin, nil, nil))) != 0 || len(arr(p.h.do("GET", "/v1/delivery-notes?type=meat_product", p.fin, nil, nil))) != 4 {
		t.Fatal("filter tipe SJ")
	}
	want(t, p.h.do("GET", "/v1/delivery-notes?status=zzz", p.fin, nil, nil), 400, "bad_request")
}

func contains(a []any, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}
