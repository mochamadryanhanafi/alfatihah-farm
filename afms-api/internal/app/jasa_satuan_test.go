package app

import (
	"fmt"
	"strings"
	"testing"
)

// Satuan jasa (pupuk/aqiqah) diatur di Master Data `sales-services` (05 §5.2 & §5.9, 07 §6.2.1).
func TestJasaSatuanDiatur(t *testing.T) {
	p := setupPenjualan(t)
	ds := "/v1/master-data/sales-services"
	// Data demo digeser ke bulan lain supaya angka "bulan ini" hanya berisi order uji ini.
	if _, err := p.h.app.DB.Pool().Exec(t.Context(), `UPDATE sales_orders SET order_date = order_date - 62 WHERE farm_id = $1`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	// Mulai dari master kosong seperti farm baru: tidak ada satuan "karung" bawaan.
	if _, err := p.h.app.DB.Pool().Exec(t.Context(), `UPDATE sales_services SET is_active = false WHERE farm_id = $1`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	if n := len(arr(p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil))); n != 0 {
		t.Fatalf("katalog tanpa jasa aktif: %d", n)
	}
	stat := func(tok, key string) (map[string]any, string) {
		t.Helper()
		r := p.h.do("GET", "/v1/services?kind=fertilizer&q=Customer+Pupuk", tok, nil, nil)
		pjWant(t, r, 200, "")
		s := sub(sub(r.Body, "summary"), key)
		out := ""
		for _, x := range sub2(s, "quantities") {
			m := x.(map[string]any)
			out += str(m, "qty") + " " + str(m, "unit") + ";"
		}
		if s["quantities"] == nil {
			t.Fatalf("quantities harus larik: %v", s)
		}
		return s, fmt.Sprintf("%v order · %s [%s] · %s", s["order_count"], str(s, "qty"), str(s, "unit"), out)
	}
	if _, g := stat(p.fin, "filtered"); g != "0 order · 0 [] · " {
		t.Fatalf("master kosong: %q", g)
	}

	// Manajer membuat jasa pupuk bersatuan "karung".
	r := p.post(p.mgr, ds, map[string]any{"name": "Pupuk Uji Satuan", "kind": "fertilizer", "unit": "karung", "default_price_amount": 15000})
	pjWant(t, r, 201, "")
	svc := str(pjData(r), "id")
	if _, g := stat(p.fin, "filtered"); g != "0 order · 0 [karung] · " {
		t.Fatalf("tanpa order, satuan dari master: %q", g)
	}

	custID := str(pjData(p.post(p.fin, "/v1/customers", map[string]any{"name": "Customer Pupuk", "type": "retail"})), "id")
	so := func(intent, qty string) string {
		t.Helper()
		r := p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": intent, "customer_id": custID, "items": []any{map[string]any{"type": "service", "service_id": svc, "qty": qty}}})
		pjWant(t, r, 201, "")
		return str(pjData(r), "id")
	}
	item := func(id string) map[string]any {
		return sub2(pjData(p.h.do("GET", "/v1/sales-orders/"+id, p.fin, nil, nil)), "items")[0].(map[string]any)
	}
	oldDraft, editDraft := so("save_draft", "100"), so("save_draft", "10")
	proposed := so("save_draft", "1")
	pjWant(t, p.post(p.fin, "/v1/sales-orders/"+proposed+"/propose", map[string]any{}), 200, "")

	// Kemasan diganti: satuan, nama, dan harga di master berubah.
	pjWant(t, p.h.do("PATCH", ds+"/"+svc, p.mgr, map[string]any{"version": 1, "unit": "plastik PE", "name": "Pupuk Plastik", "default_price_amount": 20000}, nil), 200, "")
	if it := item(oldDraft); str(it, "unit") != "karung" || str(it, "price_unit") != "karung" {
		t.Fatalf("draft lama ikut berubah: %v", it)
	}
	newSO := so("submit", "40")
	if it := item(newSO); str(it, "unit") != "plastik PE" || str(it, "price_unit") != "plastik PE" || num(it, "subtotal_amount") != 800000 {
		t.Fatalf("order baru: %v", it)
	}

	// Submit draft lama: 100 karung × Rp 15.000 tetap 100 karung di SO DAN invoice, bukan "100 plastik PE".
	r = p.post(p.fin, "/v1/sales-orders/"+oldDraft+"/submit", map[string]any{})
	pjWant(t, r, 200, "")
	inv := str(sub(sub(pjData(r), "document_flow"), "invoice"), "id")
	ii := sub2(pjData(p.h.do("GET", "/v1/invoices/"+inv, p.fin, nil, nil)), "items")[0].(map[string]any)
	if str(ii, "unit") != "karung" || str(ii, "price_unit") != "karung" || str(ii, "title") != "Pupuk Uji Satuan" || num(ii, "subtotal_amount") != 1500000 {
		t.Fatalf("invoice draft lama: %v", ii)
	}
	if it := item(oldDraft); str(it, "unit") != "karung" || str(it, "title") != "Pupuk Uji Satuan" {
		t.Fatalf("SO setelah submit: %v", it)
	}

	// Mengirim ulang items (Ubah) memakai satuan master saat itu; pratinjau sudah memberitahukannya.
	r = p.h.do("POST", "/v1/sales-orders/preview", p.fin, map[string]any{"items": []any{map[string]any{"type": "service", "service_id": svc, "qty": "10"}}}, nil)
	pjWant(t, r, 200, "")
	if it := sub2(pjData(r), "items")[0].(map[string]any); str(it, "unit") != "plastik PE" {
		t.Fatalf("pratinjau: %v", it)
	}
	d := pjData(p.h.do("GET", "/v1/sales-orders/"+editDraft, p.fin, nil, nil))
	pjWant(t, p.h.do("PATCH", "/v1/sales-orders/"+editDraft, p.fin, map[string]any{"version": d["version"], "items": []any{map[string]any{"type": "service", "service_id": svc, "qty": "10"}}}, nil), 200, "")
	if it := item(editDraft); str(it, "unit") != "plastik PE" {
		t.Fatalf("ubah draft: %v", it)
	}

	// Dua satuan dalam satu periode tidak saling menimpa; order yang memuat keduanya dihitung satu.
	r = p.post(p.mgr, ds, map[string]any{"name": "Pupuk Curah", "kind": "fertilizer", "unit": "kg", "default_price_amount": 1000})
	pjWant(t, r, 201, "")
	svcKg := str(pjData(r), "id")
	r = p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": custID, "items": []any{
		map[string]any{"type": "service", "service_id": svc, "qty": "5"}, map[string]any{"type": "service", "service_id": svcKg, "qty": "2.5"}}})
	pjWant(t, r, 201, "")
	const want = "5 order · 158.5 [karung/plastik PE/kg] · 101 karung;55 plastik PE;2.5 kg;"
	s, g := stat(p.fin, "filtered")
	if g != want || num(s, "amount") != 1500000+15000+800000+200000+100000+2500 {
		t.Fatalf("filtered: %q %v", g, s["amount"])
	}
	if _, g := stat(p.fin, "fertilizer_this_month"); g != want {
		t.Fatalf("bulan ini: %q", g)
	}
	if s, _ := stat(p.nofin, "filtered"); s["amount"] != nil {
		t.Fatalf("rupiah bocor: %v", s)
	}

	// Daftar memakai nama yang tersimpan di baris, sama dengan SO dan invoice.
	names := map[string]int{}
	for _, x := range arr(p.h.do("GET", "/v1/services?kind=fertilizer&q=Customer+Pupuk", p.fin, nil, nil)) {
		m := x.(map[string]any)
		names[str(m, "service_name")+"/"+str(m, "unit")]++
	}
	if len(names) != 3 || names["Pupuk Uji Satuan/karung"] != 2 || names["Pupuk Plastik/plastik PE"] != 3 || names["Pupuk Curah/kg"] != 1 {
		t.Fatalf("nama jasa di daftar: %v", names)
	}

	// Jenis terkunci setelah dipakai; jasa terpakai tidak dapat dihapus, tetapi dapat dinonaktifkan.
	r = p.h.do("PATCH", ds+"/"+svc, p.mgr, map[string]any{"version": 2, "kind": "aqiqah"}, nil)
	pjWant(t, r, 409, "in_use")
	if m := pjErrMsg(r); m != "Jenis tidak dapat diubah karena jasa sudah dipakai di 5 baris sales order." {
		t.Fatalf("pesan jenis terkunci: %q", m)
	}
	pjWant(t, p.h.do("DELETE", ds+"/"+svc, p.mgr, nil, nil), 409, "in_use")
	pjWant(t, p.h.do("PATCH", ds+"/"+svc, p.fin, map[string]any{"version": 2, "unit": "x"}, nil), 403, "forbidden")
	pjWant(t, p.h.do("PATCH", ds+"/"+svc, p.mgr, map[string]any{"version": 2, "is_active": false}, nil), 200, "")
	if cat := arr(p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil)); len(cat) != 1 || str(cat[0].(map[string]any), "unit") != "kg" {
		t.Fatalf("katalog setelah nonaktif: %v", cat)
	}
	r = p.post(p.fin, "/v1/sales-orders/"+editDraft+"/submit", map[string]any{})
	pjWant(t, r, 422, "")
	if m := pjFieldMsgs(r)["items.0.service_id"]; !strings.Contains(m, "Jasa tidak ditemukan.") {
		t.Fatalf("draft dengan jasa nonaktif: %v", r.Body)
	}
	// Ajukan tidak boleh menjadi jalan memutar untuk draft dengan jasa nonaktif.
	r = p.post(p.fin, "/v1/sales-orders/"+editDraft+"/propose", map[string]any{})
	pjWant(t, r, 422, "reference_not_found")
	if m := pjFieldMsgs(r)["items.0.service_id"]; !strings.Contains(m, "Jasa tidak ditemukan.") {
		t.Fatalf("ajukan dengan jasa nonaktif: %v", r.Body)
	}
	// Order yang sudah diajukan tidak dapat diganti barisnya, jadi tetap dapat di-submit dengan isi yang tersimpan.
	pjWant(t, p.post(p.fin, "/v1/sales-orders/"+proposed+"/submit", map[string]any{}), 200, "")
	if it := item(proposed); str(it, "unit") != "karung" || num(it, "subtotal_amount") != 15000 {
		t.Fatalf("order diajukan: %v", it)
	}
}

// Mengubah draft yang berisi ternak: pratinjau tidak boleh menolak ternak milik draft itu sendiri (05 §5.2 preview).
func TestPratinjauUbahDraftBerisiTernak(t *testing.T) {
	p := setupPenjualan(t)
	src := arr(p.h.do("GET", "/v1/sales-orders/item-sources/livestock", p.fin, nil, nil))
	cat := arr(p.h.do("GET", "/v1/services/catalog", p.fin, nil, nil))
	if len(src) == 0 || len(cat) == 0 {
		t.Fatalf("data demo: %d ternak, %d jasa", len(src), len(cat))
	}
	custID := str(pjData(p.post(p.fin, "/v1/customers", map[string]any{"name": "Customer Campur", "type": "retail"})), "id")
	items := []any{
		map[string]any{"type": "livestock", "livestock_id": str(src[0].(map[string]any), "livestock_id"), "transaction_weight_g": 30000, "unit_price": 50000},
		map[string]any{"type": "service", "service_id": str(cat[0].(map[string]any), "service_id"), "qty": "1"}}
	r := p.post(p.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": custID, "items": items})
	pjWant(t, r, 201, "")
	so := str(pjData(r), "id")
	preview := func(query string) resp {
		return p.h.do("POST", "/v1/sales-orders/preview"+query, p.fin, map[string]any{"customer_id": custID, "items": items}, nil)
	}
	r = preview("?exclude_sales_order_id=" + so)
	pjWant(t, r, 200, "")
	if n := len(sub2(pjData(r), "items")); n != 2 || num(pjData(r), "total_amount") <= 1500000 {
		t.Fatalf("pratinjau ubah draft: %v", pjData(r))
	}
	// Order baru dan order lain tetap ditolak: ternaknya memang sudah dipakai draft tadi.
	r = preview("")
	pjWant(t, r, 422, "")
	if m := pjFieldMsgs(r)["items.0.livestock_id"]; !strings.Contains(m, "Ternak sudah ada di sales order lain.") {
		t.Fatalf("order baru: %v", r.Body)
	}
	pjWant(t, preview("?exclude_sales_order_id="+custID), 422, "")
	pjWant(t, preview("?exclude_sales_order_id=abc"), 400, "bad_request")
}
