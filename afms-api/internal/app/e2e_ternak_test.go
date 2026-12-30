package app

// Alur ujung-ke-ujung lintas domain dengan skema produksi (testdb.NewIntegration, FK utuh) dan aplikasi penuh:
// ternak masuk → SO (penjualan, tahan ternak) → submit → surat jalan → berangkat → ternak keluar;
// batch potong → ternak dipotong; mutasi antar blok → populasi blok & PenStats; karantina.
// Pengenal berawalan "ate".

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/httpx"
)

// ateJ menelusuri JSON: kunci peta (string) atau indeks larik (int).
func ateJ(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = m[k]
		case int:
			a, ok := v.([]any)
			if !ok || k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

func ateS(v any, path ...any) string  { s, _ := ateJ(v, path...).(string); return s }
func ateF(v any, path ...any) float64 { f, _ := ateJ(v, path...).(float64); return f }

func (e *ateEnv) must(r resp, status int, what string) resp {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: mau %d, dapat %d: %v", what, status, r.Status, r.Body)
	}
	return r
}

func (e *ateEnv) post(tok, path string, body any) resp {
	return e.h.do("POST", path, tok, body, ateKey())
}

func (e *ateEnv) get(tok, path string) resp { return e.h.do("GET", path, tok, nil, nil) }

func ateToday() string { return httpx.FormatDate(time.Now().In(httpx.Jakarta)) }

// intake mencatat ternak masuk lewat API Ternak dan mengembalikan id ternak.
func (e *ateEnv) intake(tok, eartag string, penID, blockID string, weightG int64) string {
	e.t.Helper()
	r := e.must(e.post(tok, "/v1/livestock-intakes", map[string]any{"eartag": eartag, "sex": "male", "origin": "purchase", "supplier_id": tkSid(3001),
		"entry_date": ateToday(), "initial_weight_g": weightG, "pen_id": penID, "block_id": blockID}), 201, "ternak masuk "+eartag)
	lid := ateS(r.Body, "data", "livestock", "id")
	if lid == "" {
		lid = ateS(r.Body, "data", "livestock_id")
	}
	if lid == "" {
		lid = e.str(`SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = $2`, DevFarmID, eartag)
	}
	return lid
}

func (e *ateEnv) penPopulation(tok, penID string) int {
	e.t.Helper()
	return int(ateF(e.must(e.get(tok, "/v1/pens/"+penID), 200, "detail kandang").Body, "data", "population"))
}

func (e *ateEnv) blockPopulation(tok, blockID string) int {
	e.t.Helper()
	return int(ateF(e.must(e.get(tok, "/v1/blocks/"+blockID), 200, "detail blok").Body, "data", "population"))
}

// customer membuat customer lewat API Penjualan.
func (e *ateEnv) customer(tok, name string) string {
	e.t.Helper()
	return ateS(e.must(e.post(tok, "/v1/customers", map[string]any{"name": name, "type": "reseller", "address": "Jl. Uji 1"}), 201, "customer").Body, "data", "id")
}

// deliveryNote membuat surat jalan hewan hidup dari invoice dan mengembalikan id pengiriman.
func (e *ateEnv) deliveryNote(fin, inv, cust string) string {
	e.t.Helper()
	pf := e.must(e.get(fin, "/v1/delivery-notes/prefill?invoice_id="+inv), 200, "prefill")
	var items []any
	for _, it := range ateJ(pf.Body, "data", "items").([]any) {
		items = append(items, map[string]any{"invoice_item_id": ateS(it, "invoice_item_id"), "qty": ateS(it, "qty"), "weight_g": ateF(it, "weight_g")})
	}
	r := e.must(e.post(fin, "/v1/delivery-notes", map[string]any{"invoice_id": inv, "type": "live_animal", "customer_id": cust, "destination": "Jl. Uji 1", "items": items}), 201, "surat jalan")
	return ateS(r.Body, "data", "shipment", "id")
}

// ---------------------------------------------------------------------------------------------------------
// ternak masuk → SO (tahan ternak) → submit → berangkat → ternak keluar

func TestAteAlurJualTernak(t *testing.T) {
	e := newAteEnv(t)
	sup, fin := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	p0 := e.penPopulation(sup, devUUID(101))
	l1 := e.intake(sup, "ATE-0001", devUUID(101), devUUID(201), 31000)
	l2 := e.intake(sup, "ATE-0002", devUUID(101), devUUID(201), 32000)
	l3 := e.intake(sup, "ATE-0003", devUUID(101), devUUID(202), 33000)
	if got := e.penPopulation(sup, devUUID(101)); got != p0+3 {
		t.Fatalf("populasi kandang setelah masuk: %d, mau %d", got, p0+3)
	}
	cust := e.customer(fin, "Toko Uji Jual")

	// Pemilih hewan hidup menampilkan ternak yang baru masuk.
	r := e.must(e.get(fin, "/v1/sales-orders/item-sources/livestock?q=ATE-"), 200, "pemilih ternak")
	if n := len(ateJ(r.Body, "data").([]any)); n != 3 {
		t.Fatalf("pemilih: %d ternak, mau 3: %v", n, r.Body)
	}

	// SO draft menahan ternak (kunci sejak draft): hilang dari pemilih, tak bisa dipakai SO lain.
	r = e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l3, "unit_price": 50000}}}), 201, "SO draft")
	if ateS(r.Body, "data", "status") != "draft" {
		t.Fatalf("status: %v", r.Body)
	}
	r = e.must(e.get(fin, "/v1/sales-orders/item-sources/livestock?q=ATE-"), 200, "pemilih ternak")
	if n := len(ateJ(r.Body, "data").([]any)); n != 2 {
		t.Fatalf("ternak terkunci harus hilang dari pemilih: %d", n)
	}
	r = e.post(fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l3, "unit_price": 50000}}})
	if r.Status != 422 {
		t.Fatalf("ternak terkunci tak boleh dipakai SO lain: %d %v", r.Status, r.Body)
	}
	// Terkunci tetapi belum keluar: masih aktif di Ternak, tak bisa dicatat keluar manual, tak jadi kandidat potong.
	if e.str(`SELECT status FROM livestock WHERE id = $1`, l3) != "active" {
		t.Fatal("ternak terkunci SO belum keluar")
	}
	r = e.post(sup, "/v1/livestock-exits", map[string]any{"livestock_id": l3, "category": "grant", "exit_date": ateToday()})
	if r.Status != 409 || errCode(r) != "state_conflict" {
		t.Fatalf("keluar manual ternak terkunci: %d %v", r.Status, r.Body)
	}
	r = e.must(e.get(sup, "/v1/lookups/slaughter-candidates?q=ATE-"), 200, "kandidat potong")
	if n := len(ateJ(r.Body, "data").([]any)); n != 2 {
		t.Fatalf("kandidat potong (tanpa yang terkunci SO): %d %v", n, r.Body)
	}

	// Submit SO dengan l1, l2 (bobot l2 diganti → Timbang Jual).
	w := int64(35000)
	r = e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000},
		map[string]any{"type": "livestock", "livestock_id": l2, "unit_price": 50000, "transaction_weight_g": w}}}), 201, "SO submit")
	if ateS(r.Body, "data", "status") != "processing" || ateF(r.Body, "data", "total_amount") != 3300000 {
		t.Fatalf("SO: %v", r.Body)
	}
	inv := ateS(r.Body, "data", "document_flow", "invoice", "id")
	invNo := ateS(r.Body, "data", "document_flow", "invoice", "number")
	soNo := ateS(r.Body, "data", "number")
	if e.n(`SELECT count(*) FROM weighings WHERE livestock_id = $1 AND notes = $2`, l2, "Timbang Jual "+soNo) != 1 || e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, l2) != "35000" {
		t.Fatal("Timbang Jual harus tercatat dan menjadi bobot terakhir")
	}
	for _, l := range []string{l1, l2} {
		if e.str(`SELECT status FROM livestock WHERE id = $1`, l) != "active" {
			t.Fatal("ternak belum keluar sebelum surat jalan berangkat")
		}
	}

	// Surat jalan dari invoice → berangkat.
	ship := e.deliveryNote(fin, inv, cust)
	r = e.must(e.post(fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "berangkat")
	kirim := ateS(r.Body, "data", "number")
	if !strings.HasPrefix(kirim, "KIRIM-") {
		t.Fatalf("pengiriman: %v", r.Body)
	}

	// Ternak keluar: sold_alive + KELUAR-… (customer, invoice), populasi kandang kembali.
	for _, l := range []string{l1, l2} {
		var st, num, cat, srcType, srcID, srcNo, custID, notes string
		if err := e.d.Pool().QueryRow(e.ctx, `SELECT l.status, x.number, x.category, x.source_type, coalesce(x.source_id::text, ''), coalesce(x.source_number, ''), coalesce(x.customer_id::text, ''), coalesce(x.notes, '')
			FROM livestock l JOIN livestock_exits x ON x.livestock_id = l.id WHERE l.id = $1`, l).Scan(&st, &num, &cat, &srcType, &srcID, &srcNo, &custID, &notes); err != nil {
			t.Fatal(err)
		}
		if st != "sold_alive" || !strings.HasPrefix(num, "KELUAR-") || cat != "sold" || srcType != "invoice" || srcID != inv || srcNo != invNo || custID != cust || notes != "Pengiriman "+kirim {
			t.Fatalf("keluar %s: %s %s %s %s %s %s %s %s", l, st, num, cat, srcType, srcID, srcNo, custID, notes)
		}
	}
	if got := e.penPopulation(sup, devUUID(101)); got != p0+1 { // tersisa l3 (terkunci draft)
		t.Fatalf("populasi setelah keluar: %d, mau %d", got, p0+1)
	}
	r = e.must(e.get(sup, "/v1/livestock/"+l1), 200, "detail ternak")
	if ateS(r.Body, "data", "status") != "sold_alive" {
		t.Fatalf("detail: %v", r.Body)
	}
	if r = e.get(sup, "/v1/livestock-exits"); ateF(r.Body, "summary", "sold_count") < 2 {
		t.Fatalf("daftar keluar: %v", r.Body)
	}
	// Berangkat ulang → 409; tidak ada catatan keluar ganda.
	if r = e.post(fin, "/v1/shipments/"+ship+"/depart", map[string]any{}); r.Status != 409 {
		t.Fatalf("berangkat ulang: %d %v", r.Status, r.Body)
	}
	if e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id IN ($1, $2)`, l1, l2) != 2 {
		t.Fatal("tepat satu catatan keluar per ternak")
	}
	// Ternak yang sudah keluar tak dapat dimutasi.
	r = e.post(sup, "/v1/transfers", map[string]any{"type": "animal", "date": ateToday(), "livestock_ids": []string{l1}, "dest_pen_id": devUUID(101), "dest_block_id": devUUID(202), "reason": "separation"})
	if r.Status != 409 || errCode(r) != "state_conflict" {
		t.Fatalf("mutasi ternak keluar: %d %v", r.Status, r.Body)
	}
}

// Satu ternak di surat jalan sudah keluar lewat jalur lain: berangkat gagal dan SELURUH efeknya dibatalkan.
func TestAteBerangkatAtomik(t *testing.T) {
	e := newAteEnv(t)
	sup, fin := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	l1 := e.intake(sup, "ATE-0011", devUUID(101), devUUID(201), 31000)
	l2 := e.intake(sup, "ATE-0012", devUUID(101), devUUID(201), 32000)
	cust := e.customer(fin, "Toko Uji Atomik")
	r := e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000}, map[string]any{"type": "livestock", "livestock_id": l2, "unit_price": 50000}}}), 201, "SO")
	ship := e.deliveryNote(fin, ateS(r.Body, "data", "document_flow", "invoice", "id"), cust)
	// l2 mati sebelum berangkat (jalur lain).
	e.exec(`UPDATE livestock SET status = 'dead' WHERE id = $1`, l2)
	r = e.post(fin, "/v1/shipments/"+ship+"/depart", map[string]any{})
	if r.Status != 422 || errCode(r) != "insufficient_stock" {
		t.Fatalf("berangkat harus gagal: %d %v", r.Status, r.Body)
	}
	if e.str(`SELECT status FROM livestock WHERE id = $1`, l1) != "active" || e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1`, l1) != 0 {
		t.Fatal("ternak pertama harus tetap aktif (rollback)")
	}
	if ateS(e.must(e.get(fin, "/v1/shipments/"+ship), 200, "pengiriman").Body, "data", "status") != "not_departed" {
		t.Fatal("pengiriman harus tetap belum berangkat")
	}
}

// ---------------------------------------------------------------------------------------------------------
// batch potong → ternak dipotong

func TestAteAlurPotongTernak(t *testing.T) {
	e := newAteEnv(t)
	sup := e.h.login("superadmin@afms.test")
	p0 := e.penPopulation(sup, devUUID(101))
	l1 := e.intake(sup, "ATE-0021", devUUID(101), devUUID(201), 40000)
	l2 := e.intake(sup, "ATE-0022", devUUID(101), devUUID(201), 41000)
	if e.penPopulation(sup, devUUID(101)) != p0+2 {
		t.Fatal("populasi setelah masuk")
	}
	r := e.must(e.get(sup, "/v1/lookups/slaughter-candidates?q=ATE-002"), 200, "kandidat")
	if n := len(ateJ(r.Body, "data").([]any)); n != 2 {
		t.Fatalf("kandidat: %d %v", n, r.Body)
	}

	r = e.must(e.post(sup, "/v1/slaughter-batches", map[string]any{"slaughter_date": ateToday(), "reason": "sale", "livestock_ids": []string{l1, l2}}), 201, "batch potong")
	bid, bno := ateS(r.Body, "data", "id"), ateS(r.Body, "data", "number")
	// Terjadwal: ternak masih aktif, hilang dari kandidat, tak bisa dipakai batch lain / keluar manual.
	if e.str(`SELECT status FROM livestock WHERE id = $1`, l1) != "active" {
		t.Fatal("ternak belum dipotong saat batch dijadwalkan")
	}
	r = e.must(e.get(sup, "/v1/lookups/slaughter-candidates?q=ATE-002"), 200, "kandidat")
	if n := len(ateJ(r.Body, "data").([]any)); n != 0 {
		t.Fatalf("kandidat setelah dijadwalkan: %d", n)
	}
	if r = e.post(sup, "/v1/livestock-exits", map[string]any{"livestock_id": l1, "category": "grant", "exit_date": ateToday()}); r.Status != 409 {
		t.Fatalf("keluar manual ternak terjadwal potong: %d %v", r.Status, r.Body)
	}
	d := e.must(e.get(sup, "/v1/slaughter-batches/"+bid), 200, "detail batch")
	item := func(i int) string { return ateS(ateJ(d.Body, "data", "items", i), "id") }
	tagOf := func(i int) string { return ateS(ateJ(d.Body, "data", "items", i), "eartag") }
	lid := map[string]string{"ATE-0021": l1, "ATE-0022": l2}

	// Catat bobot butir pertama → ternak dipotong + KELUAR + populasi turun + karkas.
	i0 := item(0)
	r = e.must(e.post(sup, "/v1/slaughter-batches/"+bid+"/record-weight", map[string]any{"item_id": i0, "live_weight_g": 42000, "carcass_weight_g": 21000}), 200, "catat bobot")
	first := lid[tagOf(0)]
	var st, num, cat, src, srcID, srcNo string
	var w int64
	if err := e.d.Pool().QueryRow(e.ctx, `SELECT l.status, x.number, x.category, x.source_type, coalesce(x.source_id::text, ''), coalesce(x.source_number, ''), x.exit_weight_g
		FROM livestock l JOIN livestock_exits x ON x.livestock_id = l.id WHERE l.id = $1`, first).Scan(&st, &num, &cat, &src, &srcID, &srcNo, &w); err != nil {
		t.Fatal(err)
	}
	if st != "slaughtered" || !strings.HasPrefix(num, "KELUAR-") || cat != "slaughtered" || src != "slaughter" || srcID != bid || srcNo != bno || w != 42000 {
		t.Fatalf("keluar dipotong: %s %s %s %s %s %s %d", st, num, cat, src, srcID, srcNo, w)
	}
	if e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, first) != "42000" {
		t.Fatal("bobot hidup = bobot terakhir")
	}
	if e.penPopulation(sup, devUUID(101)) != p0+1 || e.blockPopulation(sup, devUUID(201)) != 2 { // seed 1 + l2 (l1 keluar)
		t.Fatalf("populasi setelah potong: kandang %d blok %d", e.penPopulation(sup, devUUID(101)), e.blockPopulation(sup, devUUID(201)))
	}
	if ateS(e.must(e.get(sup, "/v1/livestock/"+first), 200, "detail ternak").Body, "data", "status") != "slaughtered" {
		t.Fatal("detail ternak harus slaughtered")
	}
	// Koreksi bobot hidup → catatan keluar & bobot terakhir ikut.
	ver := 2 // butir yang sudah dipotong berversi 2 (kontrak gudang)
	e.must(e.post(sup, "/v1/slaughter-batches/"+bid+"/record-weight", map[string]any{"item_id": i0, "live_weight_g": 43000, "carcass_weight_g": 21500, "item_version": ver}), 200, "koreksi bobot")
	if e.str(`SELECT exit_weight_g::text FROM livestock_exits WHERE livestock_id = $1`, first) != "43000" || e.str(`SELECT last_weight_g::text FROM livestock WHERE id = $1`, first) != "43000" {
		t.Fatal("koreksi bobot harus sampai ke ternak")
	}
	if e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = $1`, first) != 1 {
		t.Fatal("koreksi tidak boleh membuat catatan keluar baru")
	}
	// Butir kedua.
	e.must(e.post(sup, "/v1/slaughter-batches/"+bid+"/record-weight", map[string]any{"item_id": item(1), "live_weight_g": 40500, "carcass_weight_g": 20000}), 200, "butir kedua")
	for _, l := range []string{l1, l2} {
		if e.str(`SELECT status FROM livestock WHERE id = $1`, l) != "slaughtered" {
			t.Fatal("semua ternak batch harus dipotong")
		}
	}
	if e.penPopulation(sup, devUUID(101)) != p0 {
		t.Fatalf("populasi akhir: %d", e.penPopulation(sup, devUUID(101)))
	}
	// Karkas menampilkan ternak asal (termasuk yang sudah keluar).
	cid := e.str(`SELECT id::text FROM carcasses WHERE livestock_id = $1`, first)
	r = e.must(e.get(sup, "/v1/carcasses/"+cid), 200, "detail karkas")
	if !strings.Contains(fmt.Sprint(r.Body["data"]), tagOf(0)) {
		t.Fatalf("karkas harus menampilkan eartag asal: %v", r.Body)
	}
	// Ternak dipotong tak dapat dimutasi.
	r = e.post(sup, "/v1/transfers", map[string]any{"type": "animal", "date": ateToday(), "livestock_ids": []string{first}, "dest_pen_id": devUUID(101), "dest_block_id": devUUID(202), "reason": "separation"})
	if r.Status != 409 {
		t.Fatalf("mutasi ternak dipotong: %d %v", r.Status, r.Body)
	}
	// Batch selesai.
	d = e.must(e.get(sup, "/v1/slaughter-batches/"+bid), 200, "detail batch")
	e.must(e.post(sup, "/v1/slaughter-batches/"+bid+"/complete", map[string]any{"version": ateF(d.Body, "data", "version")}), 200, "selesai")
}

// ---------------------------------------------------------------------------------------------------------
// mutasi antar blok → populasi blok & PenStats; karantina

func TestAteAlurMutasiDanKarantina(t *testing.T) {
	e := newAteEnv(t)
	sup := e.h.login("superadmin@afms.test")
	a90, a91, a93 := e.ls("DMB-0090"), e.ls("DMB-0091"), e.ls("DMB-0093")
	today := ateToday()
	move := func(over map[string]any) resp {
		body := map[string]any{"type": "animal", "date": today, "dest_pen_id": devUUID(101), "dest_block_id": devUUID(202), "reason": "separation"}
		for k, v := range over {
			body[k] = v
		}
		return e.post(sup, "/v1/transfers", body)
	}

	// Mutasi antar blok: A1 (1 ekor) → A2 (1 ekor); populasi blok berpindah, kandang tetap.
	if e.blockPopulation(sup, devUUID(201)) != 1 || e.blockPopulation(sup, devUUID(202)) != 1 || e.penPopulation(sup, devUUID(101)) != 4 {
		t.Fatal("populasi awal")
	}
	r := e.must(move(map[string]any{"livestock_ids": []string{a90}}), 201, "mutasi")
	tno := ateS(r.Body, "data", "number")
	if !strings.HasPrefix(tno, "MUTASI-") || ateS(r.Body, "data", "quarantine_effect") != "none" {
		t.Fatalf("mutasi: %v", r.Body)
	}
	if e.blockPopulation(sup, devUUID(201)) != 0 || e.blockPopulation(sup, devUUID(202)) != 2 || e.penPopulation(sup, devUUID(101)) != 4 {
		t.Fatalf("populasi setelah mutasi: A1=%d A2=%d K1=%d", e.blockPopulation(sup, devUUID(201)), e.blockPopulation(sup, devUUID(202)), e.penPopulation(sup, devUUID(101)))
	}
	if e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a90) != devUUID(202) {
		t.Fatal("lokasi ternak")
	}
	// Riwayat lokasi di Detail Ternak (tab Mutasi) tertaut ke dokumen mutasi.
	r = e.must(e.get(sup, "/v1/livestock/"+a90+"/movements"), 200, "riwayat")
	if ateS(r.Body, "data", 0, "type") != "transfer_in" || !strings.Contains(fmt.Sprint(ateJ(r.Body, "data", 0)), tno) {
		t.Fatalf("riwayat lokasi: %v", r.Body)
	}
	// Statistik kandang pada Detail Kandang: bobot total tetap, ternak pindah blok terlihat di blok tujuan.
	if ateF(e.must(e.get(sup, "/v1/blocks/"+devUUID(202)), 200, "blok").Body, "data", "population") != 2 {
		t.Fatal("blok tujuan")
	}

	// Ternak yang sudah keluar: mutasi ditolak seluruhnya (atomik), tidak ada yang berpindah.
	e.exec(`UPDATE livestock SET status = 'sold_alive' WHERE id = $1`, a93)
	r = move(map[string]any{"livestock_ids": []string{a91, a93}, "dest_block_id": devUUID(203)})
	if r.Status != 409 || errCode(r) != "state_conflict" {
		t.Fatalf("mutasi ternak keluar: %d %v", r.Status, r.Body)
	}
	if e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a91) != devUUID(202) {
		t.Fatal("tidak boleh ada ternak yang berpindah")
	}

	// Karantina: masuk blok karantina membuka episode.
	qblock := devUUID(9901)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'KRN', 'K1-KRN', true, 5)`, qblock, DevFarmID, devUUID(101))
	r = e.must(move(map[string]any{"livestock_ids": []string{a91}, "dest_block_id": qblock, "reason": "quarantine", "quarantine_reason": "sick"}), 201, "mutasi karantina")
	if ateS(r.Body, "data", "quarantine_effect") != "started" || ateF(r.Body, "data", "quarantine_count") != 1 {
		t.Fatalf("efek karantina: %v", r.Body)
	}
	if e.n(`SELECT count(*) FROM quarantines WHERE livestock_id = $1 AND status = 'active' AND source = 'transfer' AND quarantine_block_id = $2 AND origin_block_id = $3`, a91, qblock, devUUID(202)) != 1 ||
		e.str(`SELECT is_quarantined::text FROM livestock WHERE id = $1`, a91) != "true" {
		t.Fatal("episode karantina harus terbuka")
	}
	r = e.must(e.get(sup, "/v1/quarantines?status=active"), 200, "daftar karantina")
	if !strings.Contains(fmt.Sprint(r.Body["data"]), "DMB-0091") {
		t.Fatalf("DMB-0091 harus ada di halaman Karantina: %v", r.Body)
	}
	r = e.must(e.get(sup, "/v1/blocks/"+qblock), 200, "blok karantina")
	if ateF(r.Body, "data", "population") != 1 || ateF(r.Body, "data", "quarantined_count") != 1 {
		t.Fatalf("blok karantina: %v", r.Body)
	}
	// Ternak karantina tidak boleh dijual / dipotong.
	if got := e.must(e.get(sup, "/v1/lookups/slaughter-candidates?q=DMB-0091"), 200, "kandidat").Body; len(ateJ(got, "data").([]any)) != 0 {
		t.Fatalf("ternak karantina bukan kandidat potong: %v", got)
	}

	// Keluar karantina menutup episode; lama karantina dihitung server.
	r = e.must(move(map[string]any{"livestock_ids": []string{a91}, "dest_block_id": devUUID(203), "date": today}), 201, "mutasi keluar karantina")
	if ateS(r.Body, "data", "quarantine_effect") != "ended" || ateF(r.Body, "data", "quarantine_count") != 1 {
		t.Fatalf("efek keluar karantina: %v", r.Body)
	}
	if ateF(r.Body, "data", "quarantine_items", 0, "quarantine_days") != 0 { // dimulai & berakhir hari ini
		t.Fatalf("hari karantina: %v", r.Body)
	}
	if e.str(`SELECT status FROM quarantines WHERE livestock_id = $1`, a91) != "cleared" || e.str(`SELECT is_quarantined::text FROM livestock WHERE id = $1`, a91) != "false" ||
		e.str(`SELECT block_id::text FROM livestock WHERE id = $1`, a91) != devUUID(203) {
		t.Fatal("episode harus ditutup")
	}
	if e.blockPopulation(sup, qblock) != 0 || e.blockPopulation(sup, devUUID(203)) != 2 {
		t.Fatalf("populasi akhir: krn=%d B1=%d", e.blockPopulation(sup, qblock), e.blockPopulation(sup, devUUID(203)))
	}
	r = e.must(e.get(sup, "/v1/quarantines?status=cleared"), 200, "karantina selesai")
	if !strings.Contains(fmt.Sprint(r.Body["data"]), "DMB-0091") {
		t.Fatalf("episode selesai harus tampil: %v", r.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------
// keuangan (Mitra) membaca posisi ternak dari domain Ternak lewat adaptor

func TestAteMitraTernakLewatAPI(t *testing.T) {
	e := newAteEnv(t)
	fin := e.h.login("finance@afms.test")
	e.exec(`UPDATE livestock SET partner_id = $1 WHERE eartag = ANY($2)`, seedPartnerYusuf, []string{"DMB-0090", "DMB-0091", "DMB-0092"})
	e.exec(`UPDATE livestock SET status = 'dead' WHERE eartag = 'DMB-0092'`)

	r := e.must(e.get(fin, "/v1/partners/"+seedPartnerYusuf), 200, "detail mitra")
	if ateF(r.Body, "data", "position", "in_stock_count") != 2 || ateF(r.Body, "data", "position", "dead_count") != 1 || ateF(r.Body, "data", "position", "total_weight_g") != 57000 {
		t.Fatalf("posisi: %v", r.Body)
	}
	r = e.must(e.get(fin, "/v1/partners/"+seedPartnerYusuf+"/livestock"), 200, "ternak mitra")
	if n := len(ateJ(r.Body, "data").([]any)); n != 2 || ateS(r.Body, "data", 0, "eartag") != "DMB-0090" || ateS(r.Body, "data", 0, "pen_name") != "Kandang 1" {
		t.Fatalf("ternak mitra: %v", r.Body)
	}
	r = e.must(e.get(fin, "/v1/partners/"+seedPartnerYusuf+"/contracts"), 200, "kontrak mitra")
	found := false
	for _, c := range ateJ(r.Body, "data").([]any) {
		if ateS(c, "number") == "KTR-2026-0009" {
			found = true
			if ateF(c, "livestock_count") != 3 || ateF(c, "active_livestock_count") != 2 {
				t.Fatalf("kontrak: %v", c)
			}
		}
	}
	if !found {
		t.Fatalf("kontrak aktif tidak ditemukan: %v", r.Body)
	}
	// Mitra lain tanpa ternak → nol.
	r = e.must(e.get(fin, "/v1/partners/"+seedPartnerRatna), 200, "mitra tanpa ternak")
	if ateF(r.Body, "data", "position", "in_stock_count") != 0 {
		t.Fatalf("mitra tanpa ternak: %v", r.Body)
	}
}

// Ternak yang ditahan SO (draft/proposed/processing) tidak boleh dimutasi. Ditolak oleh service kandang dengan
// galat biasa (4xx), bukan lolos lalu ditolak pemicu database dengan 500.
func TestAteMutasiTernakTerkunciSO(t *testing.T) {
	e := newAteEnv(t)
	sup, fin := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	l1 := e.intake(sup, "ATE-0301", devUUID(101), devUUID(201), 31000)
	cust := e.customer(fin, "Toko Uji Kunci")
	e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000}}}), 201, "SO draft menahan ternak")

	before := e.blockPopulation(sup, devUUID(202))
	r := e.post(sup, "/v1/transfers", map[string]any{"type": "animal", "date": ateToday(), "livestock_ids": []string{l1},
		"dest_pen_id": devUUID(101), "dest_block_id": devUUID(202), "reason": "separation"})
	if r.Status < 400 || r.Status >= 500 {
		t.Fatalf("mutasi ternak terkunci SO mau galat 4xx, dapat %d %v", r.Status, r.Body)
	}
	if got := e.blockPopulation(sup, devUUID(202)); got != before {
		t.Fatalf("populasi blok tujuan berubah walau ditolak: %d → %d", before, got)
	}
}

// Ternak yang ditahan SO tidak boleh dijadwalkan potong. Bila lolos ke pemicu database, galatnya 409 yang ramah,
// bukan 500 internal (dilaporkan saat uji web potong).
func TestAteBatchTernakTerkunciSO(t *testing.T) {
	e := newAteEnv(t)
	sup, fin := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	l1 := e.intake(sup, "ATE-0401", devUUID(101), devUUID(201), 31000)
	cust := e.customer(fin, "Toko Uji Batch")
	e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000}}}), 201, "SO draft menahan ternak")

	r := e.post(sup, "/v1/slaughter-batches", map[string]any{"slaughter_date": ateToday(), "reason": "sale", "livestock_ids": []string{l1}})
	if r.Status >= 500 {
		t.Fatalf("batch potong ternak terkunci SO tidak boleh 5xx, dapat %d %v", r.Status, r.Body)
	}
	if r.Status < 400 {
		t.Fatalf("batch potong ternak terkunci SO harus ditolak, dapat %d %v", r.Status, r.Body)
	}
}

// Detail ternak menyebut dokumen yang sedang memakainya (current_activities), disaring izin pemanggil.
func TestAteStatusSekarangTernak(t *testing.T) {
	e := newAteEnv(t)
	sup, fin, abk := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test"), e.h.login("abk@afms.test")
	acts := func(tok, lid string) string {
		t.Helper()
		r := e.must(e.get(tok, "/v1/livestock/"+lid), 200, "detail ternak")
		list, ok := ateJ(r.Body, "data", "current_activities").([]any)
		if !ok {
			t.Fatalf("current_activities harus selalu array: %v", r.Body)
		}
		var out []string
		for _, a := range list {
			if ateS(a, "id") == "" || ateS(a, "number") == "" || ateS(a, "date") == "" || len(a.(map[string]any)) != 5 {
				t.Fatalf("butir: %v", a)
			}
			out = append(out, ateS(a, "kind")+":"+ateS(a, "status"))
		}
		return strings.Join(out, ",")
	}
	want := func(tok, lid, mau, saat string) {
		t.Helper()
		if got := acts(tok, lid); got != mau {
			t.Fatalf("%s: dapat %q, mau %q", saat, got, mau)
		}
	}
	l1 := e.intake(sup, "ATE-0401", devUUID(101), devUUID(201), 31000)
	l2 := e.intake(sup, "ATE-0402", devUUID(101), devUUID(201), 32000)
	want(sup, l1, "", "ternak bebas")

	// Sales Order draft; ABK tanpa sales.view tidak menerima butirnya.
	cust := e.customer(fin, "Toko Uji Status")
	item := []any{map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000}}
	r := e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": cust, "order_date": ateToday(), "items": item}), 201, "SO draft")
	so := ateS(r.Body, "data", "id")
	want(sup, l1, "sales_order:draft", "SO draft")
	want(abk, l1, "", "ABK tanpa sales.view")
	want(sup, l2, "", "ternak lain tidak ikut")
	r = e.must(e.get(sup, "/v1/livestock/"+l1), 200, "detail")
	if got := ateS(ateJ(r.Body, "data", "current_activities").([]any)[0], "id"); got != so {
		t.Fatalf("id SO: %s mau %s", got, so)
	}
	// Farm lain tidak melihat apa pun.
	if x, err := (ateActivities{d: e.d}).Current(e.ctx, "01930000-0000-7000-8000-0000000fffff", l1); err != nil || len(x) != 0 {
		t.Fatalf("lingkup farm: %v %v", x, err)
	}
	// SO batal melepas ternak.
	if _, err := e.d.Pool().Exec(e.ctx, `UPDATE sales_orders SET status = 'cancelled' WHERE id = $1`, so); err != nil {
		t.Fatal(err)
	}
	want(sup, l1, "", "SO dibatalkan")

	// Submit → surat jalan → berangkat.
	r = e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": cust, "order_date": ateToday(), "items": item}), 201, "SO submit")
	ship := e.deliveryNote(fin, ateS(r.Body, "data", "document_flow", "invoice", "id"), cust)
	want(sup, l1, "sales_order:processing,shipment:not_departed", "surat jalan terbit")
	e.must(e.post(fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "berangkat")
	if got := acts(sup, l1); !strings.HasSuffix(got, "shipment:in_transit") || !strings.HasPrefix(got, "sales_order:") {
		t.Fatalf("setelah berangkat: %q", got)
	}

	// Batch potong.
	e.must(e.post(sup, "/v1/slaughter-batches", map[string]any{"slaughter_date": ateToday(), "reason": "sale", "livestock_ids": []string{l2}}), 201, "batch potong")
	want(sup, l2, "slaughter_batch:scheduled", "batch potong")
}

// Invoice yang sudah lunas tetap bisa dipilih di Buat Surat Jalan (scope=deliverable), dan surat jalan dari invoice
// menggerakkan Sales Order sampai selesai. Surat jalan mandiri tidak (sebab Sales Order "macet" 30 Des 2026).
func TestAteSuratJalanInvoiceLunas(t *testing.T) {
	e := newAteEnv(t)
	sup, fin := e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	l1 := e.intake(sup, "ATE-0501", devUUID(101), devUUID(201), 31000)
	cust := e.customer(fin, "Toko Uji Lunas")
	r := e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": cust, "order_date": ateToday(), "items": []any{
		map[string]any{"type": "livestock", "livestock_id": l1, "unit_price": 50000}}}), 201, "SO submit")
	so, inv, total := ateS(r.Body, "data", "id"), ateS(r.Body, "data", "document_flow", "invoice", "id"), ateF(r.Body, "data", "total_amount")
	// Invoice jasa saja: tidak ada barang yang dikirim.
	r = e.must(e.post(fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": cust, "order_date": ateToday(), "items": []any{custItem("Jasa uji", 100000)}}), 201, "SO jasa")
	invJasa := ateS(r.Body, "data", "document_flow", "invoice", "id")
	has := func(scope, id string) bool {
		t.Helper()
		r := e.must(e.get(fin, "/v1/lookups/open-invoices?limit=100&customer_id="+cust+scope), 200, "open-invoices"+scope)
		for _, x := range ateJ(r.Body, "data").([]any) {
			if ateS(x, "id") == id {
				return true
			}
		}
		return false
	}
	e.must(e.post(fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": total, "method": "cash", "payment_date": ateToday()}), 201, "lunas")
	if has("", inv) || has("&scope=outstanding", inv) || !has("&scope=deliverable", inv) || has("&scope=deliverable", invJasa) || !has("", invJasa) {
		t.Fatal("invoice lunas hanya muncul di scope=deliverable; invoice jasa hanya di outstanding")
	}
	if r = e.get(fin, "/v1/lookups/open-invoices?scope=aneh"); r.Status != 400 {
		t.Fatalf("scope tak dikenal: %d", r.Status)
	}
	state := func() string {
		t.Helper()
		return ateS(e.must(e.get(fin, "/v1/sales-orders/"+so), 200, "SO").Body, "data", "document_flow", "completion_state")
	}
	deliver := func(ship string) {
		t.Helper()
		e.must(e.post(fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "berangkat")
		e.must(e.post(fin, "/v1/shipments/"+ship+"/receive", map[string]any{"recipient_name": "Penerima Uji", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 31000}), 200, "diterima")
		e.must(e.post(fin, "/v1/shipments/"+ship+"/complete", map[string]any{}), 200, "selesai")
	}
	// Mandiri: Sales Order, ternak, dan daftar invoice tidak berubah.
	r = e.must(e.post(fin, "/v1/delivery-notes", map[string]any{"type": "live_animal", "customer_id": cust, "destination": "Jl. Uji 1", "items": []any{map[string]any{"qty": "1", "weight_g": 31000}}}), 201, "surat jalan mandiri")
	deliver(ateS(r.Body, "data", "shipment", "id"))
	if state() != "not_delivered" || !has("&scope=deliverable", inv) || e.str(`SELECT status FROM livestock WHERE id = $1`, l1) != "active" {
		t.Fatal("surat jalan mandiri tidak boleh mengubah Sales Order atau ternak")
	}
	// Dari invoice: jalan sampai selesai walau yang mandiri sudah ada.
	ship := e.deliveryNote(fin, inv, cust)
	if has("&scope=deliverable", inv) {
		t.Fatal("invoice yang sudah punya surat jalan harus hilang dari pilihan")
	}
	deliver(ship)
	if state() != "ready" || e.str(`SELECT status FROM livestock WHERE id = $1`, l1) != "sold_alive" {
		t.Fatalf("setelah surat jalan dari invoice: %s", state())
	}
	e.must(e.post(fin, "/v1/sales-orders/"+so+"/complete", map[string]any{}), 200, "SO selesai")
}
