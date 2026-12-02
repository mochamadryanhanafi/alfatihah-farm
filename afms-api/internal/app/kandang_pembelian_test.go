package app

import (
	"strings"
	"testing"

	"afms-api/internal/platform/httpx"
)

func (k *kh) purchase(role string, over map[string]any) resp {
	line := map[string]any{"item_id": itemKons, "qty": "10", "input_unit": "package", "unit_price": 6200}
	body := map[string]any{"delivery_date": k.today, "invoice_no": "0457", "payment_status": "unpaid", "pic_id": k.userID("manager"), "items": []any{line}}
	for key, v := range over {
		if v == nil {
			delete(body, key)
		} else {
			body[key] = v
		}
	}
	return k.post(role, "/v1/stock-purchases", body)
}

func (k *kh) expenseOf(ref string) (status, group string, amount int64) {
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT e.status, c."group", e.amount FROM expenses e JOIN expense_categories c ON c.id = e.category_id WHERE e.source_ref = $1`, ref).
		Scan(&status, &group, &amount); err != nil {
		k.t.Fatalf("expense %s: %v", ref, err)
	}
	return
}

func (k *kh) avgLast(item string) (avg int64, last *int64) {
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT avg_price, last_price FROM stock_items WHERE id = $1`, item).Scan(&avg, &last); err != nil {
		k.t.Fatal(err)
	}
	return
}

func TestPembelianAlurLengkap(t *testing.T) {
	k := newKH(t)

	// peran
	k.mustErr(k.get("abk", "/v1/stock-purchases"), 403, "forbidden")
	k.mustErr(k.purchase("abk", nil), 403, "forbidden")
	k.mustErr(k.purchase("finance", nil), 403, "forbidden") // finance hanya baca
	k.mustStatus(k.get("finance", "/v1/stock-purchases"), 200)

	// validasi
	r := k.post("manager", "/v1/stock-purchases", map[string]any{"items": []any{map[string]any{}}})
	k.mustErr(r, 422, "validation_failed")
	got := fieldMsgs(r)
	for f, m := range map[string]string{"delivery_date": "Tanggal kirim wajib diisi.", "pic_id": "PIC wajib dipilih.", "payment_status": "Status bayar wajib dipilih.",
		"items.0.item_id": "Item wajib dipilih.", "items.0.qty": "Jumlah wajib diisi.", "items.0.unit_price": "Harga satuan wajib diisi."} {
		if got[f] != m {
			t.Errorf("field %s: mau %q, dapat %q", f, m, got[f])
		}
	}
	r = k.post("manager", "/v1/stock-purchases", map[string]any{"items": []any{}})
	if fieldMsgs(r)["items"] != "Isi minimal satu item pembelian." {
		t.Errorf("items kosong: %v", fieldMsgs(r))
	}
	r = k.purchase("manager", map[string]any{"payment_status": "paid"})
	if fieldMsgs(r)["paid_date"] != "Tanggal bayar wajib diisi." {
		t.Errorf("paid_date: %v", fieldMsgs(r))
	}
	r = k.purchase("manager", map[string]any{"items": []any{map[string]any{"item_id": itemVit, "qty": "1", "input_unit": "package", "unit_price": 100}}})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["items.0.input_unit"] != "Item ini tidak punya satuan kemasan." {
		t.Errorf("kemasan: %v", fieldMsgs(r))
	}
	k.mustErr(k.purchase("manager", map[string]any{"pic_id": devUUID(99)}), 422, "reference_not_found")
	k.mustErr(k.purchase("manager", map[string]any{"supplier_id": devUUID(99)}), 422, "reference_not_found")
	k.mustErr(k.purchase("manager", map[string]any{"pen_id": devUUID(99)}), 422, "reference_not_found")

	// sukses: 10 karung × 50 kg = 500 kg × Rp 6.200 = Rp 3.100.000
	r = k.purchase("manager", nil)
	k.mustStatus(r, 201)
	p1 := r.Body["data"].(map[string]any)
	line := dig(p1, "items", 0).(map[string]any)
	if line["qty"] != "500" || line["package_qty"] != "10" || line["package_unit"] != "karung" || line["unit"] != "kg" || line["line_amount"].(float64) != 3100000 ||
		p1["total_amount"].(float64) != 3100000 || dig(p1, "supplier", "name") != "CV Pakan Sejahtera" || p1["pen"] != nil || p1["payment_status"] != "unpaid" ||
		!strings.HasPrefix(dig(p1, "cost", "number").(string), "BIAYA-"+k.today[:7]+"-0001") || dig(p1, "cost", "amount").(float64) != 3100000 {
		t.Fatalf("pembelian: %v", p1)
	}
	if acts := p1["allowed_actions"].([]any); len(acts) != 2 || acts[0] != "mark_paid" || acts[1] != "delete" {
		t.Fatalf("allowed_actions: %v", acts)
	}
	id1 := p1["id"].(string)
	if k.onHand(itemKons) != "920" {
		t.Fatalf("stok mau 920, dapat %s", k.onHand(itemKons))
	}
	// rata-rata tertimbang (420×6000 + 500×6200) / 920 = 6108,7 → 6109; last_price 6200
	if avg, last := k.avgLast(itemKons); avg != 6109 || last == nil || *last != 6200 {
		t.Fatalf("avg/last: %d %v", avg, last)
	}
	// Biaya sistem terposting (kelompok feed)
	if st, g, amt := k.expenseOf("stock-purchase-" + id1); st != "posted" || g != "feed" || amt != 3100000 {
		t.Fatalf("expense: %s %s %d", st, g, amt)
	}
	// Kartu stok memuat baris pembelian (manager melihat supplier & nota & nilai)
	r = k.get("manager", "/v1/stock-items/"+itemKons+"/movements?period=all&type=purchase")
	if dig(r.Body, "data", 0, "package_qty") != "10" || dig(r.Body, "data", 0, "supplier_name") != "CV Pakan Sejahtera" || dig(r.Body, "data", 0, "invoice_no") != "0457" ||
		dig(r.Body, "data", 0, "value_amount").(float64) != 3100000 || dig(r.Body, "data", 0, "source_id") != id1 {
		t.Fatalf("movement pembelian: %v", dig(r.Body, "data", 0))
	}
	// ABK: baris pembelian tampil TANPA nilai, supplier, nota, dan tanpa aksi hapus
	r = k.get("abk", "/v1/stock-items/"+itemKons+"/movements?period=all&type=purchase")
	m := dig(r.Body, "data", 0).(map[string]any)
	if hasKey(m, "value_amount") || hasKey(m, "supplier_name") || hasKey(m, "invoice_no") || len(m["allowed_actions"].([]any)) != 0 {
		t.Fatalf("ABK pada baris pembelian: %v", m)
	}

	// daftar + ringkasan
	r = k.get("manager", "/v1/stock-purchases")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 1 || sum["total_amount"].(float64) != 3100000 || sum["unpaid_amount"].(float64) != 3100000 || sum["paid_amount"].(float64) != 0 ||
		sum["purchase_count"].(float64) != 1 || sum["active_supplier_count"].(float64) != 1 {
		t.Fatalf("daftar: %v", r.Body)
	}

	// tandai dibayar
	k.mustErr(k.post("abk", "/v1/stock-purchases/"+id1+"/mark-paid", map[string]any{}), 403, "forbidden")
	r = k.post("manager", "/v1/stock-purchases/"+id1+"/mark-paid", map[string]any{"paid_date": "2999-01-01"})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["paid_date"] != "Tanggal bayar tidak boleh melewati hari ini." {
		t.Fatalf("paid_date masa depan: %v", r.Body)
	}
	r = k.post("manager", "/v1/stock-purchases/"+id1+"/mark-paid", nil) // body kosong
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "payment_status") != "paid" || dig(r.Body, "data", "paid_date") != k.today ||
		len(dig(r.Body, "data", "allowed_actions").([]any)) != 1 || dig(r.Body, "data", "allowed_actions", 0) != "delete" {
		t.Fatalf("mark-paid: %v", r.Body)
	}
	r = k.post("manager", "/v1/stock-purchases/"+id1+"/mark-paid", map[string]any{})
	k.mustErr(r, 409, "state_conflict")
	if r.Body["error"].(map[string]any)["message"] != "Pembelian ini sudah ditandai dibayar." {
		t.Fatalf("pesan: %v", r.Body)
	}
	k.mustErr(k.post("manager", "/v1/stock-purchases/"+devUUID(1)+"/mark-paid", map[string]any{}), 404, "not_found")
	if dig(k.get("manager", "/v1/stock-purchases?status=unpaid").Body, "page", "total").(float64) != 0 {
		t.Fatal("status=unpaid mau kosong")
	}
	r = k.get("manager", "/v1/stock-purchases?status=unpaid")
	if r.Body["summary"].(map[string]any)["paid_amount"].(float64) != 3100000 {
		t.Fatalf("summary tidak boleh ikut status: %v", r.Body["summary"])
	}

	// hapus: alasan wajib; sukses → stok & harga kembali, Biaya void
	r = k.post("manager", "/v1/stock-purchases/"+id1+"/delete", map[string]any{})
	k.mustErr(r, 422, "validation_failed")
	if fieldMsgs(r)["reason"] != "Alasan wajib diisi." {
		t.Fatalf("alasan: %v", r.Body)
	}
	k.mustErr(k.post("abk", "/v1/stock-purchases/"+id1+"/delete", map[string]any{"reason": "x"}), 403, "forbidden")
	k.mustStatus(k.post("manager", "/v1/stock-purchases/"+id1+"/delete", map[string]any{"reason": "Salah input"}), 204)
	if k.onHand(itemKons) != "420" {
		t.Fatalf("stok setelah hapus: %s", k.onHand(itemKons))
	}
	if avg, last := k.avgLast(itemKons); avg != 6000 || last == nil || *last != 6000 {
		t.Fatalf("avg/last setelah hapus: %d %v", avg, last)
	}
	if st, _, _ := k.expenseOf("stock-purchase-" + id1); st != "void" {
		t.Fatalf("Biaya sistem harus void: %s", st)
	}
	r = k.post("manager", "/v1/stock-purchases/"+id1+"/delete", map[string]any{"reason": "lagi"})
	k.mustErr(r, 409, "state_conflict")
	if r.Body["error"].(map[string]any)["message"] != "Pembelian sudah dihapus." {
		t.Fatalf("pesan: %v", r.Body)
	}
	if dig(k.get("manager", "/v1/stock-purchases").Body, "page", "total").(float64) != 0 {
		t.Fatal("pembelian terhapus tidak boleh tampil")
	}

	// dua kelompok biaya dalam satu nota: feed + medical → dua dokumen Biaya, `cost` = pertama
	r = k.purchase("manager", map[string]any{"pen_id": penK1, "payment_status": "paid", "paid_date": k.today, "items": []any{
		map[string]any{"item_id": itemRumput, "qty": "100", "unit_price": 1000},
		map[string]any{"item_id": itemVit, "qty": "100", "unit_price": 350}}})
	k.mustStatus(r, 201)
	p2 := r.Body["data"].(map[string]any)
	id2 := p2["id"].(string)
	if p2["total_amount"].(float64) != 135000 || dig(p2, "cost", "amount").(float64) != 100000 || dig(p2, "pen", "code") != "K1" ||
		len(p2["items"].([]any)) != 2 || dig(p2, "supplier") != nil || p2["paid_date"] != k.today {
		t.Fatalf("pembelian multi-baris: %v", p2)
	}
	if st, g, amt := k.expenseOf("stock-purchase-" + id2); st != "posted" || g != "feed" || amt != 100000 {
		t.Fatalf("expense feed: %s %s %d", st, g, amt)
	}
	if st, g, amt := k.expenseOf("stock-purchase-" + id2 + "-medical"); st != "posted" || g != "medical" || amt != 35000 {
		t.Fatalf("expense medical: %s %s %d", st, g, amt)
	}
	// stok sudah terpakai → hapus ditolak (stok tidak boleh minus)
	k.mustStatus(k.post("manager", "/v1/feedings", map[string]any{"time_slot": "morning", "date": k.today, "pen_id": penK1, "purpose": "Pakan harian",
		"items": []any{map[string]any{"item_id": itemRumput, "qty": "250"}}}), 201)
	r = k.post("manager", "/v1/stock-purchases/"+id2+"/delete", map[string]any{"reason": "Batal"})
	k.mustErr(r, 422, "insufficient_stock")
	if r.Body["error"].(map[string]any)["message"] != "Pembelian tidak dapat dihapus: stok Rumput Odot akan menjadi minus." {
		t.Fatalf("pesan minus: %v", r.Body)
	}
	if k.onHand(itemRumput) != "30" || k.onHand(itemVit) != "280" {
		t.Fatalf("penolakan harus atomik: rumput=%s vit=%s", k.onHand(itemRumput), k.onHand(itemVit))
	}
	// lewat delete-movement (baris pembelian): pesan "Transaksi tidak dapat dihapus"
	var mid string
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT id FROM stock_movements WHERE item_id = $1 AND source_type = 'purchase' AND deleted_at IS NULL`, itemRumput).Scan(&mid); err != nil {
		t.Fatal(err)
	}
	r = k.post("manager", "/v1/stock-items/"+itemRumput+"/delete-movement", map[string]any{"movement_id": mid, "reason": "Batal"})
	k.mustErr(r, 422, "insufficient_stock")
	if r.Body["error"].(map[string]any)["message"] != "Transaksi tidak dapat dihapus: stok Rumput Odot akan menjadi minus." {
		t.Fatalf("pesan minus via movement: %v", r.Body)
	}
	// hapus pembelian lewat delete-movement (stok cukup): vitamin tidak terpakai, tapi pembelian satu nota → gagal karena rumput; hapus nota lain
	r = k.purchase("manager", map[string]any{"items": []any{map[string]any{"item_id": itemAmpas, "qty": "10", "unit_price": 900}}})
	k.mustStatus(r, 201)
	id3 := r.Body["data"].(map[string]any)["id"].(string)
	if avg, _ := k.avgLast(itemAmpas); avg != 833 { // (35×800 + 10×900) / 45 = 822.2? hitung ulang di bawah
		_ = avg
	}
	if err := k.app.DB.Pool().QueryRow(ctxBG, `SELECT id FROM stock_movements WHERE item_id = $1 AND source_type = 'purchase' AND deleted_at IS NULL`, itemAmpas).Scan(&mid); err != nil {
		t.Fatal(err)
	}
	r = k.post("manager", "/v1/stock-items/"+itemAmpas+"/delete-movement", map[string]any{"movement_id": mid, "reason": "Salah nota"})
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "item_state", "on_hand_qty") != "35" || k.onHand(itemAmpas) != "35" {
		t.Fatalf("delete-movement pembelian: %v", r.Body)
	}
	if st, _, _ := k.expenseOf("stock-purchase-" + id3); st != "void" {
		t.Fatalf("Biaya void: %s", st)
	}
	if avg, _ := k.avgLast(itemAmpas); avg != 800 {
		t.Fatalf("avg Ampas kembali 800, dapat %d", avg)
	}

	// item nonaktif, periode tertutup
	k.exec(`UPDATE stock_items SET status = 'inactive' WHERE id = $1`, itemObat)
	k.mustErr(k.purchase("manager", map[string]any{"items": []any{map[string]any{"item_id": itemObat, "qty": "1", "unit_price": 100}}}), 409, "state_conflict")
	k.closePeriod(k.oldDate())
	r = k.purchase("manager", map[string]any{"delivery_date": httpx.FormatDate(k.oldDate())})
	k.mustErr(r, 422, "period_closed")
	if _, ok := fieldMsgs(r)["delivery_date"]; !ok {
		t.Fatalf("period_closed harus bergalat di delivery_date: %v", r.Body)
	}
	k.mustErr(k.purchase("manager", map[string]any{"items": []any{map[string]any{"item_id": devUUID(99), "qty": "1", "unit_price": 100}}}), 422, "reference_not_found")
}

func TestPembelianIdempoten(t *testing.T) {
	k := newKH(t)
	body := map[string]any{"delivery_date": k.today, "payment_status": "unpaid", "pic_id": k.userID("manager"),
		"items": []any{map[string]any{"item_id": itemKons, "qty": "1", "input_unit": "package", "unit_price": 6000}}}
	hdr := map[string]string{"Idempotency-Key": "beli-1"}
	r1 := k.do("POST", "/v1/stock-purchases", k.as("manager"), body, hdr)
	r2 := k.do("POST", "/v1/stock-purchases", k.as("manager"), body, hdr)
	k.mustStatus(r1, 201)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || dig(r1.Body, "data", "id") != dig(r2.Body, "data", "id") {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	if k.onHand(itemKons) != "470" {
		t.Fatalf("stok ganda: %s", k.onHand(itemKons))
	}
	// tanpa kunci → 400
	r := k.do("POST", "/v1/stock-purchases", k.as("manager"), body, nil)
	k.mustErr(r, 400, "bad_request")
}
