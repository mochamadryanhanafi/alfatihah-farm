package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/modules/identity"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
	"afms-api/internal/testdb"
)

// --- bantu (awalan ami agar tidak berbenturan dengan uji lain di paket app) ----------------------

type amiEnv struct {
	*harness
	d             *db.DB
	fin, mgr, abk string
	sa            string
	seq           atomic.Int64
}

func newAmiEnv(t *testing.T) *amiEnv {
	t.Helper()
	d := testdb.NewIntegration(t) // FK lintas domain utuh = skema produksi
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, app: a}
	return &amiEnv{harness: h, d: d, fin: h.login("finance@afms.test"), mgr: h.login("manager@afms.test"),
		abk: h.login("abk@afms.test"), sa: h.login("superadmin@afms.test")}
}

func (e *amiEnv) post(tok, path string, body any) resp {
	return e.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("ami-%d-%d", time.Now().UnixNano(), e.seq.Add(1))})
}

func amiWant(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %q, dapat %d %q: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

func amiMap(v any) map[string]any   { m, _ := v.(map[string]any); return m }
func amiList(v any) []any           { a, _ := v.([]any); return a }
func amiData(r resp) map[string]any { return amiMap(r.Body["data"]) }
func amiStr(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func (e *amiEnv) count(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.d.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("%v\n%s", err, sql)
	}
	return n
}

func (e *amiEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("%v\n%s", err, sql)
	}
}

var amiRollback = errors.New("ami: rollback uji")

// tx menjalankan fn di dalam transaksi yang SELALU dibatalkan (uji kontrak port tanpa efek samping antar subuji).
func (e *amiEnv) tx(fn func(ctx context.Context)) {
	e.t.Helper()
	err := e.d.InTx(context.Background(), func(ctx context.Context) error {
		fn(ctx)
		return amiRollback
	})
	if !errors.Is(err, amiRollback) {
		e.t.Fatalf("tx: %v", err)
	}
}

func amiToday() string { return httpx.FormatDate(time.Now().In(httpx.Jakarta)) }

const (
	amiCust    = "01930000-0000-7000-8000-000000002001" // CV Daging Segar Jogja (seed)
	amiStock   = "01930000-0000-7000-8000-000000030002" // Daging Domba Potong, 15.200 g (seed)
	amiStockK  = "01930000-0000-7000-8000-000000030001" // Karkas Domba (jenis karkas), 21.900 g
	amiStockBP = "01930000-0000-7000-8000-000000030004" // Kepala Domba (By-product), 12.000 g
	amiCarcA   = "01930000-0000-7000-8000-000000031001" // KARKAS fresh 18.200 g
	amiCarcB   = "01930000-0000-7000-8000-000000031002" // KARKAS fresh 20.600 g
)

// submitSO membuat + submit SO: daging 5 kg × Rp 100.000 + karkas A × Rp 90.000/kg + satu baris custom Rp 100.000.
func (e *amiEnv) submitSO(t *testing.T) (soID, invID string, total int64) {
	t.Helper()
	r := e.post(e.fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": amiCust, "order_date": amiToday(), "items": []any{
		map[string]any{"type": "product_weight", "stock_id": amiStock, "weight_g": 5000, "unit_price": 100000},
		map[string]any{"type": "carcass", "carcass_id": amiCarcA, "unit_price": 90000},
		map[string]any{"type": "custom", "description": "Ongkos kandang", "qty": 1, "unit_price": 100000},
	}})
	amiWant(t, r, 201, "")
	d := amiData(r)
	inv := amiMap(amiMap(d["document_flow"])["invoice"])
	return amiStr(d, "id"), amiStr(inv, "id"), int64(inv["total_amount"].(float64))
}

// submitCarcass membuat + submit SO berisi satu karkas.
func (e *amiEnv) submitCarcass(t *testing.T, carcass string) (soID, invID string) {
	t.Helper()
	r := e.post(e.fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": amiCust, "order_date": amiToday(), "items": []any{
		map[string]any{"type": "carcass", "carcass_id": carcass, "unit_price": 90000},
	}})
	amiWant(t, r, 201, "")
	d := amiData(r)
	return amiStr(d, "id"), amiStr(amiMap(amiMap(d["document_flow"])["invoice"]), "id")
}

// --- alur ujung-ke-ujung ---------------------------------------------------------------------

func TestAmiE2EPenjualanKeKeuanganGudang(t *testing.T) {
	e := newAmiEnv(t)

	// 1) SO submit → invoice terbit; stok DIPESAN (bukan berkurang); pendapatan tercatat.
	soID, invID, total := e.submitSO(t)
	if total != 500000+1638000+100000 {
		t.Fatalf("total invoice %d", total)
	}
	if n := e.count(`SELECT count(*) FROM product_reservations WHERE product_stock_id = $1 AND ref_type = 'sales_order' AND ref_id = $2 AND weight_g = 5000`, amiStock, soID); n != 1 {
		t.Fatalf("reservasi gudang = %d", n)
	}
	if n := e.count(`SELECT count(*) FROM product_stocks WHERE id = $1 AND weight_g = 15200`, amiStock); n != 1 {
		t.Fatal("stok fisik tidak boleh berkurang saat submit")
	}
	r := e.do("GET", "/v1/revenues?period=all", e.fin, nil, nil)
	amiWant(t, r, 200, "")
	var rev map[string]any
	for _, x := range amiList(r.Body["data"]) {
		if amiStr(amiMap(amiMap(x)["invoice"]), "id") == invID {
			rev = amiMap(x)
		}
	}
	if rev == nil || rev["total_amount"].(float64) != float64(total) || rev["status"] != "posted" || rev["source"] != "invoice" || rev["party_name"] != "CV Daging Segar Jogja" {
		t.Fatalf("pendapatan di /v1/revenues: %v", rev)
	}
	// alokasi: daging potong / karkas / lain-lain; jumlah = total
	groups := map[string]int64{}
	rows, err := e.d.Pool().Query(context.Background(), `SELECT product_group, sum(amount)::bigint FROM revenue_lines l JOIN revenues r ON r.id = l.revenue_id WHERE r.invoice_id = $1 GROUP BY 1`, invID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var g string
		var s int64
		_ = rows.Scan(&g, &s)
		groups[g] = s
	}
	rows.Close()
	if groups["meat_cut"] != 500000 || groups["carcass"] != 1638000 || groups["service"] != 100000 || len(groups) != 3 {
		t.Fatalf("alokasi pendapatan: %v", groups)
	}
	// peran tanpa finance.view tidak boleh membaca pendapatan
	amiWant(t, e.do("GET", "/v1/revenues", e.mgr, nil, nil), 403, "forbidden")

	// 2) Pembayaran penuh → pendapatan TIDAK bertambah (diakui saat invoice terbit), notifikasi tercipta tanpa rupiah.
	pay := e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": invID, "amount": total, "method": "transfer", "payment_date": amiToday()})
	amiWant(t, pay, 201, "")
	if n := e.count(`SELECT count(*) FROM revenues WHERE invoice_id = $1 AND status = 'posted'`, invID); n != 1 {
		t.Fatalf("pendapatan ganda setelah bayar: %d", n)
	}
	var msg string
	var plain *string
	if err := e.d.Pool().QueryRow(context.Background(), `SELECT message, message_plain FROM notifications WHERE type = 'payment_recorded' AND target_id = $1`, amiStr(amiData(pay), "id")).Scan(&msg, &plain); err != nil {
		t.Fatalf("notifikasi pembayaran: %v", err)
	}
	if strings.Contains(msg, "Rp") || !strings.Contains(msg, "tercatat") {
		t.Fatalf("notifikasi: %q", msg)
	}

	// 3) Surat jalan → berangkat: stok BERKURANG, reservasi hilang, karkas terjual.
	pre := e.do("GET", "/v1/delivery-notes/prefill?invoice_id="+invID, e.fin, nil, nil)
	amiWant(t, pre, 200, "")
	var items []any
	for _, it := range amiList(amiData(pre)["items"]) {
		m := amiMap(it)
		items = append(items, map[string]any{"invoice_item_id": m["invoice_item_id"], "qty": m["qty"], "weight_g": m["weight_g"]})
	}
	dn := e.post(e.fin, "/v1/delivery-notes", map[string]any{"invoice_id": invID, "type": "meat_product", "customer_id": amiCust, "destination": "Solo", "items": items})
	amiWant(t, dn, 201, "")
	shID := amiStr(amiMap(amiData(dn)["shipment"]), "id")
	dep := e.post(e.fin, "/v1/shipments/"+shID+"/depart", map[string]any{})
	amiWant(t, dep, 200, "")
	if n := e.count(`SELECT count(*) FROM product_stocks WHERE id = $1 AND weight_g = 10200`, amiStock); n != 1 {
		t.Fatal("stok daging harus 15.200 − 5.000 = 10.200 g setelah berangkat")
	}
	if n := e.count(`SELECT count(*) FROM product_reservations WHERE product_stock_id = $1`, amiStock); n != 0 {
		t.Fatal("reservasi harus dilepas")
	}
	if n := e.count(`SELECT count(*) FROM product_movements WHERE product_stock_id = $1 AND type = 'shipment' AND weight_delta_g = -5000 AND ref_type = 'sales_order' AND ref_id = $2`, amiStock, soID); n != 1 {
		t.Fatal("kartu stok pengiriman")
	}
	if n := e.count(`SELECT count(*) FROM carcasses WHERE id = $1 AND status = 'shipped'`, amiCarcA); n != 1 {
		t.Fatal("karkas harus shipped")
	}
	if n := e.count(`SELECT count(*) FROM notifications WHERE type = 'shipment_departed' AND target_id = $1`, shID); n != 1 {
		t.Fatal("notifikasi berangkat")
	}

	// 4) Invoice dibatalkan → pendapatan void (kejadian "cancelled"; kontrak tidak punya endpoint pembatalan invoice).
	_, inv2 := e.submitCarcass(t, amiCarcB)
	e.exec(`UPDATE invoices SET status = 'cancelled', cancelled_at = now() WHERE id = $1`, inv2)
	err = e.d.InTx(context.Background(), func(ctx context.Context) error {
		return miscRevenue{d: e.d}.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "cancelled", InvoiceID: inv2, InvoiceNumber: "INV-X"})
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT count(*) FROM revenues WHERE invoice_id = $1 AND status = 'void'`, inv2); n != 1 {
		t.Fatal("pendapatan harus void")
	}
	r = e.do("GET", "/v1/revenues?period=all&status=void", e.fin, nil, nil)
	if len(amiList(r.Body["data"])) != 1 {
		t.Fatalf("daftar void: %v", r.Body)
	}
	// posting ulang pada invoice batal tidak menghidupkan pendapatan (ErrRevenueVoided ditelan)
	err = e.d.InTx(context.Background(), func(ctx context.Context) error {
		return miscRevenue{d: e.d}.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "issued", InvoiceID: inv2, InvoiceNumber: "INV-X", Date: time.Now()})
	})
	if err != nil || e.count(`SELECT count(*) FROM revenues WHERE invoice_id = $1 AND status = 'posted'`, inv2) != 0 {
		t.Fatalf("posting ulang: %v", err)
	}
}

// --- penomoran formal untuk INV ------------------------------------------------------------------

func TestAmiPenomoranFormalBerlaku(t *testing.T) {
	e := newAmiEnv(t)
	simple := regexp.MustCompile(`^INV-\d{4}-\d{2}-\d{4}$`)
	_, inv1 := e.submitCarcass(t, amiCarcA)
	var n1 string
	if err := e.d.Pool().QueryRow(context.Background(), `SELECT number FROM invoices WHERE id = $1`, inv1).Scan(&n1); err != nil || !simple.MatchString(n1) {
		t.Fatalf("bawaan harus tetap sederhana: %q %v", n1, err)
	}
	// ganti ke gaya formal dengan awalan faktur "IJ"
	r := e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 1, "style": "formal", "formal_fixed_code": "SI/AFB", "prefixes": map[string]any{"invoice": "IJ"}}, nil)
	amiWant(t, r, 200, "")
	_, inv2 := e.submitCarcass(t, amiCarcB)
	var n2, so, rc string
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT number FROM invoices WHERE id = $1`, inv2).Scan(&n2)
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT s.number FROM sales_orders s JOIN invoices i ON i.sales_order_id = s.id WHERE i.id = $1`, inv2).Scan(&so)
	// kwitansi terbit saat pembayaran (05 §3)
	amiWant(t, e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv2, "amount": 1000, "method": "transfer", "payment_date": amiToday()}), 201, "")
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT number FROM receipts WHERE invoice_id = $1`, inv2).Scan(&rc)
	romans := [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}
	now := time.Now().In(httpx.Jakarta)
	wantInv := fmt.Sprintf("IJ-0001/SI/AFB/%s/%d", romans[now.Month()-1], now.Year())
	if n2 != wantInv {
		t.Fatalf("INV formal = %q, mau %q", n2, wantInv)
	}
	if !strings.HasPrefix(so, "SO-0001/SI/AFB/") || !strings.HasPrefix(rc, "KW-0001/SI/AFB/") {
		t.Fatalf("SO/KW formal: %q %q", so, rc)
	}
	// nomor non-penjualan (pendapatan REV) tidak berubah
	var rev string
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT number FROM revenues WHERE invoice_id = $1`, inv2).Scan(&rev)
	if !regexp.MustCompile(`^REV-\d{4}-\d{2}-\d{4}$`).MatchString(rev) {
		t.Fatalf("REV: %q", rev)
	}
	// registri nomor: nomor yang sudah terbit terdeteksi tabrakan
	reg := miscRegistry{d: e.d}
	if ok, err := reg.Exists(context.Background(), DevFarmID, admincore.DocInvoice, wantInv); err != nil || !ok {
		t.Fatalf("Exists: %v %v", ok, err)
	}
	if ok, _ := reg.Exists(context.Background(), DevFarmID, admincore.DocInvoice, "IJ-9999/X"); ok {
		t.Fatal("Exists palsu")
	}
	if ok, _ := reg.Exists(context.Background(), DevFarmID, "bukan_dokumen", "x"); ok {
		t.Fatal("jenis dokumen tak dikenal")
	}
}

// --- kontrak per port ------------------------------------------------------------------------

func TestAmiPortProdukKarkasGudang(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	p := miscProducts{d: e.d}
	c := miscCarcasses{d: e.d}

	ws, err := p.WeightStock(ctx, DevFarmID, amiStock, true)
	if err != nil || ws == nil || ws.PhysicalWeightG != 15200 || !ws.IsMeat || ws.StockNumber != "00002" || ws.Name != "Daging Domba Potong" || ws.ExpiresOn == nil || ws.Location == "" {
		t.Fatalf("WeightStock: %+v %v", ws, err)
	}
	if w, _ := p.WeightStock(ctx, DevFarmID, id.New(), false); w != nil {
		t.Fatal("stok tak ada harus nil")
	}
	if w, _ := p.WeightStock(ctx, DevFarmID, "bukan-uuid", false); w != nil {
		t.Fatal("uuid rusak harus nil")
	}
	if w, _ := p.WeightStock(ctx, id.New(), amiStock, false); w != nil {
		t.Fatal("farm lain harus nil")
	}
	if u, _ := p.UnitProduct(ctx, DevFarmID, id.New(), false); u != nil {
		t.Fatal("tidak ada stok satuan")
	}
	meat, total, err := p.ListWeightStocks(ctx, DevFarmID, penjualan.StockFilter{Group: "meat", Limit: 10})
	if err != nil || total != len(meat) || len(meat) == 0 {
		t.Fatalf("ListWeightStocks meat: %v %v", meat, err)
	}
	for _, s := range meat {
		if !s.IsMeat || s.ProductID == "01930000-0000-7000-8000-000000034001" {
			t.Fatalf("daging memuat bukan-daging/karkas: %+v", s)
		}
	}
	other, _, _ := p.ListWeightStocks(ctx, DevFarmID, penjualan.StockFilter{Group: "other", Limit: 10})
	for _, s := range other {
		if s.IsMeat || s.StockID == amiStockK {
			t.Fatalf("other memuat daging/karkas: %+v", s)
		}
	}
	if found, _, _ := p.ListWeightStocks(ctx, DevFarmID, penjualan.StockFilter{Q: "00004", Limit: 10}); len(found) != 1 || found[0].StockID != amiStockBP {
		t.Fatalf("cari nomor: %+v", found)
	}
	if page, tot, _ := p.ListWeightStocks(ctx, DevFarmID, penjualan.StockFilter{Limit: 1, Offset: 1}); len(page) != 1 || tot < 2 {
		t.Fatalf("paging: %d %d", len(page), tot)
	}

	// Consume: kurang → InsufficientStockError; cukup → berkurang + idempoten per (SJ, stok).
	e.tx(func(ctx context.Context) {
		var ise *penjualan.InsufficientStockError
		err := p.Consume(ctx, DevFarmID, penjualan.ConsumeInput{StockID: amiStock, WeightG: 99999, On: time.Now(), RefType: "delivery_note", RefID: id.New(), RefNumber: "SJ-X"})
		if !errors.As(err, &ise) || ise.Name != "Daging Domba Potong" {
			t.Fatalf("stok kurang: %v", err)
		}
	})
	e.tx(func(ctx context.Context) {
		in := penjualan.ConsumeInput{StockID: amiStock, WeightG: 1000, On: time.Now(), RefType: "delivery_note", RefID: id.New(), RefNumber: "SJ-ABC"}
		for i := 0; i < 2; i++ {
			if err := p.Consume(ctx, DevFarmID, in); err != nil {
				t.Fatal(err)
			}
		}
		var w int64
		_ = e.d.Q(ctx).QueryRow(ctx, `SELECT weight_g FROM product_stocks WHERE id = $1`, amiStock).Scan(&w)
		if w != 14200 {
			t.Fatalf("idempoten: stok %d", w)
		}
		if err := p.Consume(ctx, DevFarmID, penjualan.ConsumeInput{ProductID: id.New(), Qty: 1, RefType: "delivery_note", RefID: id.New()}); err == nil {
			t.Fatal("produk satuan harus ditolak")
		}
	})

	// Karkas.
	ci, err := c.Get(ctx, DevFarmID, amiCarcA)
	if err != nil || ci == nil || ci.Status != "fresh" || ci.WeightG != 18200 || ci.Sold || ci.Eartag == "" || ci.SlaughteredOn == nil {
		t.Fatalf("Carcasses.Get: %+v %v", ci, err)
	}
	if x, _ := c.Get(ctx, id.New(), amiCarcA); x != nil {
		t.Fatal("farm lain")
	}
	all, tot, err := c.ListAvailable(ctx, DevFarmID, penjualan.CarcassFilter{Limit: 10})
	if err != nil || tot != 2 || len(all) != 2 {
		t.Fatalf("ListAvailable: %v %d %v", all, tot, err)
	}
	if ex, tot, _ := c.ListAvailable(ctx, DevFarmID, penjualan.CarcassFilter{ExcludeIDs: []string{amiCarcA}, Limit: 10}); tot != 1 || ex[0].ID != amiCarcB {
		t.Fatalf("exclude: %v", ex)
	}
	if f, _, _ := c.ListAvailable(ctx, DevFarmID, penjualan.CarcassFilter{Q: "0002", Status: "fresh", Limit: 10}); len(f) != 1 || f[0].ID != amiCarcB {
		t.Fatalf("cari: %v", f)
	}
	if f, _, _ := c.ListAvailable(ctx, DevFarmID, penjualan.CarcassFilter{Status: "stored", Limit: 10}); len(f) != 0 {
		t.Fatal("tidak ada karkas stored")
	}
	e.tx(func(ctx context.Context) {
		if err := c.MarkSold(ctx, DevFarmID, amiCarcA, time.Now(), "KIRIM-1"); err != nil {
			t.Fatal(err)
		}
		var ise *penjualan.InsufficientStockError
		if err := c.MarkSold(ctx, DevFarmID, amiCarcA, time.Now(), "KIRIM-2"); !errors.As(err, &ise) {
			t.Fatalf("sudah terjual: %v", err)
		}
		if x, _ := c.Get(ctx, DevFarmID, amiCarcA); x == nil || !x.Sold {
			t.Fatal("Sold")
		}
		if err := c.MarkSold(ctx, DevFarmID, id.New(), time.Now(), "KIRIM-3"); !errors.As(err, &ise) {
			t.Fatal("karkas tak ada")
		}
	})
	// karkas yang sudah di cold storage: bobotnya ikut keluar dari stok, idempoten per ref
	e.tx(func(ctx context.Context) {
		_, _ = e.d.Q(ctx).Exec(ctx, `UPDATE carcasses SET status = 'stored', product_stock_id = $2 WHERE id = $1`, amiCarcB, amiStockK)
		if err := c.MarkSold(ctx, DevFarmID, amiCarcB, time.Now(), "KIRIM-9"); err != nil {
			t.Fatal(err)
		}
		if err := c.MarkSold(ctx, DevFarmID, amiCarcB, time.Now(), "KIRIM-9"); err != nil {
			t.Fatalf("idempoten per ref: %v", err)
		}
		var w int64
		_ = e.d.Q(ctx).QueryRow(ctx, `SELECT weight_g FROM product_stocks WHERE id = $1`, amiStockK).Scan(&w)
		if w != 21900-20600 {
			t.Fatalf("stok karkas: %d", w)
		}
	})

	// keuangan.Products.ProductGroups
	pg := miscProductGroups{d: e.d}
	g, err := pg.ProductGroups(ctx, DevFarmID, []string{"01930000-0000-7000-8000-000000034001", "01930000-0000-7000-8000-000000034002", id.New(), "bukan-uuid"})
	if err != nil || g["01930000-0000-7000-8000-000000034001"] != "carcass" || g["01930000-0000-7000-8000-000000034002"] != "meat_cut" || len(g) != 2 {
		t.Fatalf("ProductGroups: %v %v", g, err)
	}
	if g2, _ := pg.ProductGroups(ctx, id.New(), []string{"01930000-0000-7000-8000-000000034001"}); len(g2) != 0 {
		t.Fatal("farm lain")
	}
}

func TestAmiPortPendapatanAlokasiKandang(t *testing.T) {
	e := newAmiEnv(t)
	// invoice sintetis: ternak (kandang 102) + produk daging + custom + biaya tambahan 100.000 → alokasi proporsional
	inv := id.New()
	e.exec(`INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, extra_cost_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-SINTETIS-1', $3, current_date, current_date + 14, 3000000, 100000, 3100000, 'x', 'mixed')`, inv, DevFarmID, amiCust)
	items := []struct {
		typ   string
		sub   int64
		ls    any
		prod  any
		title string
	}{
		{"livestock", 2000000, "01930000-0000-7000-8000-000000001005", nil, "Ternak"}, // DMB-0094 di kandang 102
		{"product_weight", 800000, nil, "01930000-0000-7000-8000-000000034002", "Daging"},
		{"custom", 200000, nil, nil, "Lain"},
	}
	for i, it := range items {
		e.exec(`INSERT INTO invoice_items (id, farm_id, invoice_id, seq, item_type, title, livestock_id, product_id, qty, unit, price_unit, unit_price, subtotal_amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, 'pcs', 'kg', 1, $9)`, id.New(), DevFarmID, inv, i+1, it.typ, it.title, it.ls, it.prod, it.sub)
	}
	err := e.d.InTx(context.Background(), func(ctx context.Context) error {
		r := miscRevenue{d: e.d}
		ev := penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "issued", InvoiceID: inv, InvoiceNumber: "INV-SINTETIS-1", CustomerID: amiCust, CustomerName: "CV Daging Segar Jogja", Date: time.Now(), Amount: 3100000}
		if err := r.PostRevenue(ctx, ev); err != nil {
			return err
		}
		ev.Kind = "payment" // tidak menggandakan
		ev.PaymentID = id.New()
		return r.PostRevenue(ctx, ev)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT count(*) FROM revenues WHERE invoice_id = $1 AND total_amount = 3100000 AND category_name = 'Penjualan Campuran'`, inv); n != 1 {
		t.Fatal("pendapatan sintetis")
	}
	var sum int64
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT sum(amount) FROM revenue_lines l JOIN revenues r ON r.id = l.revenue_id WHERE r.invoice_id = $1`, inv).Scan(&sum)
	if sum != 3100000 {
		t.Fatalf("jumlah alokasi %d", sum)
	}
	var penAmt int64
	_ = e.d.Pool().QueryRow(context.Background(), `SELECT amount FROM revenue_lines l JOIN revenues r ON r.id = l.revenue_id WHERE r.invoice_id = $1 AND l.product_group = 'live_animal' AND l.pen_id = '01930000-0000-7000-8000-000000000102'`, inv).Scan(&penAmt)
	if penAmt != 2000000+66666+2 { // 66.666 proporsional + sisa pembulatan 2 ke baris terbesar
		t.Fatalf("alokasi ternak ke kandang: %d", penAmt)
	}
	// payment untuk invoice yang belum punya pendapatan → memastikan barisnya ada
	inv3 := id.New()
	e.exec(`INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-SINTETIS-2', $3, current_date, current_date + 14, 500000, 500000, 'x', 'live_animal')`, inv3, DevFarmID, amiCust)
	e.exec(`INSERT INTO invoice_items (id, farm_id, invoice_id, seq, item_type, title, qty, unit, price_unit, unit_price, subtotal_amount) VALUES ($1, $2, $3, 1, 'custom', 'x', 1, 'pcs', 'pcs', 1, 500000)`, id.New(), DevFarmID, inv3)
	err = e.d.InTx(context.Background(), func(ctx context.Context) error {
		return miscRevenue{d: e.d}.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "payment", InvoiceID: inv3, InvoiceNumber: "INV-SINTETIS-2", CustomerID: amiCust, CustomerName: "CV Daging Segar Jogja", PaymentID: id.New(), Date: time.Now(), Amount: 100})
	})
	if err != nil || e.count(`SELECT count(*) FROM revenues WHERE invoice_id = $1 AND total_amount = 500000`, inv3) != 1 {
		t.Fatalf("payment tanpa pendapatan: %v", err)
	}
	// periode tertutup → period_closed (terbit dan batal)
	y, m, _ := time.Now().In(httpx.Jakarta).Date()
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status) VALUES ($1, $2, $3, 'closed') ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`, DevFarmID, y, int(m))
	err = e.d.InTx(context.Background(), func(ctx context.Context) error {
		return miscRevenue{d: e.d}.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "cancelled", InvoiceID: inv, InvoiceNumber: "INV-SINTETIS-1"})
	})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != apperr.CodePeriodClosed {
		t.Fatalf("batal di periode tertutup: %v", err)
	}
	inv4 := id.New()
	e.exec(`INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-SINTETIS-3', $3, current_date, current_date + 14, 100, 100, 'x', 'live_animal')`, inv4, DevFarmID, amiCust)
	err = e.d.InTx(context.Background(), func(ctx context.Context) error {
		return miscRevenue{d: e.d}.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: DevFarmID, Kind: "issued", InvoiceID: inv4, InvoiceNumber: "INV-SINTETIS-3", CustomerID: amiCust, CustomerName: "X", Date: time.Now()})
	})
	if !errors.As(err, &ae) || ae.Code != apperr.CodePeriodClosed {
		t.Fatalf("terbit di periode tertutup: %v", err)
	}
	if err := (miscRevenue{d: e.d}).PostRevenue(context.Background(), penjualan.RevenueEvent{Kind: "aneh"}); err == nil {
		t.Fatal("kejadian tak dikenal harus galat")
	}
}

type amiTrue struct{}

func (amiTrue) InUse(context.Context, string, string) (bool, error) { return true, nil }

func TestAmiPortKomitmenPengaturanABKStatistik(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	com := miscCommitments{d: e.d}
	const ls = "01930000-0000-7000-8000-000000001001"  // DMB-0090
	const lsB = "01930000-0000-7000-8000-000000001007" // DMB-0096: batch potong aktif (seed)
	if used, err := com.InUse(ctx, DevFarmID, ls); err != nil || used {
		t.Fatalf("awal: %v %v", used, err)
	}
	if used, _ := com.InUse(ctx, DevFarmID, lsB); !used {
		t.Fatal("ternak di batch potong aktif harus terikat")
	}
	if used, _ := com.InUse(ctx, DevFarmID, "bukan-uuid"); used {
		t.Fatal("uuid rusak")
	}
	so := id.New()
	e.exec(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES ($1, $2, 'SO-SINTETIS-1', 'draft', $3, current_date, 'live_animal')`, so, DevFarmID, amiCust)
	e.exec(`INSERT INTO sales_order_items (id, farm_id, sales_order_id, seq, item_type, title, livestock_id, qty, unit, price_unit, unit_price, price_source, subtotal_amount)
		VALUES ($1, $2, $3, 1, 'livestock', 'x', $4, 1, 'ekor', 'ekor', 1000, 'item', 1000)`, id.New(), DevFarmID, so, ls)
	if used, _ := com.InUse(ctx, DevFarmID, ls); !used {
		t.Fatal("ternak di SO draft aktif harus terikat")
	}
	e.exec(`UPDATE sales_orders SET status = 'cancelled' WHERE id = $1`, so) // trigger melepas kunci
	if used, _ := com.InUse(ctx, DevFarmID, ls); used {
		t.Fatal("SO batal melepas ternak")
	}
	// port semula digabung (fake uji: true menang)
	if used, _ := (miscCommitments{prev: amiTrue{}, d: e.d}).InUse(ctx, DevFarmID, ls); !used {
		t.Fatal("port semula harus ikut")
	}

	// pengaturan farm → ternak.Config; tanpa operations → bawaan
	set := miscTernakSettings{d: e.d}
	cfg, err := set.Config(ctx, DevFarmID)
	if err != nil || cfg != ternak.DefaultConfig {
		t.Fatalf("bawaan: %+v %v", cfg, err)
	}
	e.exec(`UPDATE farm_settings SET value = value || '{"operations":{"max_weight_g":180000,"weight_change_threshold_percent":25,"require_task_proof":true}}'::jsonb WHERE farm_id = $1 AND key = 'general'`, DevFarmID)
	cfg, _ = set.Config(ctx, DevFarmID)
	if cfg.MaxWeightG != 180000 || cfg.UnusualPercent != 25 || cfg.OverdueDays != ternak.DefaultConfig.OverdueDays {
		t.Fatalf("pengaturan: %+v", cfg)
	}
	if ok, err := TimRequireProofPhoto(ctx, e.d, DevFarmID); err != nil || !ok {
		t.Fatalf("RequireProofPhoto: %v %v", ok, err)
	}
	if ok, _ := TimRequireProofPhoto(ctx, e.d, id.New()); ok {
		t.Fatal("farm lain tanpa pengaturan")
	}

	// EmployeeDirectory
	emp := miscEmployees{d: e.d}
	const (
		e1 = "01930000-0000-7000-8000-000000005001"
		e3 = "01930000-0000-7000-8000-000000050603" // nonaktif
	)
	info, err := emp.Find(ctx, DevFarmID, e1)
	if err != nil || info == nil || info.Name != "Dimas Aryanto" || !info.Active {
		t.Fatalf("Find: %+v %v", info, err)
	}
	if i3, _ := emp.Find(ctx, DevFarmID, e3); i3 == nil || i3.Active {
		t.Fatal("nonaktif")
	}
	if x, _ := emp.Find(ctx, id.New(), e1); x != nil {
		t.Fatal("farm lain")
	}
	if x, _ := emp.Find(ctx, DevFarmID, "bukan-uuid"); x != nil {
		t.Fatal("uuid rusak")
	}
	names, _ := emp.Names(ctx, DevFarmID, []string{e1, id.New(), "x"})
	if len(names) != 1 || names[e1] != "Dimas Aryanto" {
		t.Fatalf("Names: %v", names)
	}
	var uid string
	_ = e.d.Pool().QueryRow(ctx, `SELECT id FROM users WHERE email = 'abk@afms.test'`).Scan(&uid)
	if err := emp.Link(ctx, DevFarmID, e1, uid); err != nil {
		t.Fatal(err)
	}
	if info, _ = emp.Find(ctx, DevFarmID, e1); info.LinkedUserID != uid {
		t.Fatalf("Link: %+v", info)
	}
	if err := emp.Unlink(ctx, DevFarmID, e1); err != nil {
		t.Fatal(err)
	}
	if info, _ = emp.Find(ctx, DevFarmID, e1); info.LinkedUserID != "" {
		t.Fatal("Unlink")
	}

	// DomainStats lewat Informasi Sistem
	r := e.do("GET", "/v1/settings/system", e.sa, nil, nil)
	amiWant(t, r, 200, "")
	got := map[string]float64{}
	for _, c := range amiList(amiMap(amiData(r)["data"])["counts"]) {
		m := amiMap(c)
		got[amiStr(m, "key")], _ = m["count"].(float64)
	}
	if got["livestock"] < 12 || got["employees"] < 5 || got["customers"] < 5 || got["invoices"] < 1 || got["sales_orders"] < 4 {
		t.Fatalf("counts: %v", got)
	}
	e.exec(`INSERT INTO notifications (id, farm_id, type, severity, title, message, required_permission) VALUES ($1, $2, 'x_uji', 'info', 'T', 'M', 'farm.view')`, id.New(), DevFarmID)
	r = e.do("GET", "/v1/settings/system", e.sa, nil, nil)
	if amiMap(amiData(r)["data"])["last_alert_at"] == nil {
		t.Fatal("last_alert_at harus terisi")
	}
}

// --- ABK: employee.Invite hidup -----------------------------------------------------------------

func TestAmiUndangABK(t *testing.T) {
	e := newAmiEnv(t)
	const e1 = "01930000-0000-7000-8000-000000005002"
	r := e.post(e.sa, "/v1/employees/"+e1+"/invitation", map[string]any{"email": "eko.abk@afms.test"})
	amiWant(t, r, 201, "")
	if e.count(`SELECT count(*) FROM farm_members fm JOIN users u ON u.id = fm.user_id WHERE u.email = 'eko.abk@afms.test' AND fm.employee_id = $1`, e1) != 1 {
		t.Fatal("akun harus terhubung ke ABK")
	}
	// ABK sudah punya akun → galat; ABK tak ada → galat
	r = e.post(e.sa, "/v1/employees/"+e1+"/invitation", map[string]any{"email": "lain@afms.test"})
	if r.Status < 400 || r.Status == 501 {
		t.Fatalf("ABK sudah punya akun harus ditolak: %d %v", r.Status, r.Body)
	}
	r = e.post(e.sa, "/v1/employees/"+id.New()+"/invitation", map[string]any{"email": "x@afms.test"})
	if r.Status != 404 && r.Status != 422 {
		t.Fatalf("ABK tak ada: %d %v", r.Status, r.Body)
	}
}

// --- notifikasi ----------------------------------------------------------------------------------

func TestAmiNotifikasiTanpaRupiahUntukPeranTakBerizin(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	// notifikasi ternak berisi rupiah → pembaca tanpa finance.view hanya menerima versi polos
	err := e.d.InTx(ctx, func(ctx context.Context) error {
		n := miscTernakNotifier{d: e.d}
		return n.Notify(ctx, ternak.Notice{FarmID: DevFarmID, Kind: "mortality_reported", Level: "warning", RequiredPermission: "mortality.view",
			Title: "Kematian ternak: DMB-0090", Body: "Penyebab: sakit. Estimasi kerugian Rp 1.350.000.", EntityType: "mortality", EntityID: id.New()})
	})
	if err != nil {
		t.Fatal(err)
	}
	var msg, plain string
	if err := e.d.Pool().QueryRow(ctx, `SELECT message, message_plain FROM notifications WHERE type = 'livestock_death' AND title = 'Kematian ternak: DMB-0090'`).Scan(&msg, &plain); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "Rp 1.350.000") || strings.Contains(plain, "Rp") || !strings.Contains(plain, "Penyebab: sakit") {
		t.Fatalf("pesan %q / polos %q", msg, plain)
	}
	read := func(tok string) string {
		r := e.do("GET", "/v1/notifications", tok, nil, nil)
		amiWant(t, r, 200, "")
		for _, x := range amiList(r.Body["data"]) {
			if m := amiMap(x); m["type"] == "livestock_death" && m["title"] == "Kematian ternak: DMB-0090" {
				return amiStr(m, "message")
			}
		}
		return ""
	}
	if m := read(e.mgr); m == "" || strings.Contains(m, "Rp") {
		t.Fatalf("farm_manager (tanpa finance.view) menerima: %q", m)
	}
	// Dedup: notifikasi yang sama (kunci sama) tidak ganda
	for i := 0; i < 2; i++ {
		err := e.d.InTx(ctx, func(ctx context.Context) error {
			return miscPenjualanNotifier{d: e.d}.Notify(ctx, penjualan.Notification{FarmID: DevFarmID, Kind: "shipment.variance", Title: "Selisih penerimaan pengiriman",
				Body: "Pengiriman KIRIM-1 diterima dengan selisih.", RequiredPermission: "shipment.view", RefType: "shipment", RefID: "01930000-0000-7000-8000-00000000aaaa"})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if e.count(`SELECT count(*) FROM notifications WHERE type = 'shipment_variance' AND severity = 'warning' AND target_screen = 'AFMS-520'`) != 1 {
		t.Fatal("dedup / pemetaan jenis")
	}
	if err := (miscPenjualanNotifier{d: e.d}).Notify(ctx, penjualan.Notification{FarmID: DevFarmID, Kind: "aneh"}); err == nil {
		t.Fatal("jenis tak dikenal harus galat")
	}
	// weight_unusual → weight_anomaly (jenis baku) dengan izin dari Notice
	err = e.d.InTx(ctx, func(ctx context.Context) error {
		return miscTernakNotifier{d: e.d}.Notify(ctx, ternak.Notice{FarmID: DevFarmID, Kind: "weight_unusual", Level: "warning", RequiredPermission: "weighing.manage", Title: "Bobot tidak wajar: DMB-0090", Body: "Bobot berubah.", EntityID: "01930000-0000-7000-8000-000000001001"})
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.count(`SELECT count(*) FROM notifications WHERE type = 'weight_anomaly' AND required_permission = 'weighing.manage' AND target_screen = 'AFMS-102'`) != 1 {
		t.Fatal("weight_anomaly")
	}
}

// --- berkas ------------------------------------------------------------------------------------

func TestAmiURLBerkasBertandaTangan(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	var up *umum.Upload
	err := e.d.InTx(ctx, func(ctx context.Context) error {
		p := &auth.Principal{FarmID: DevFarmID, Permissions: rbac.NewSet("*")}
		_ = e.d.Pool().QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'finance@afms.test'`).Scan(&p.UserID)
		var err error
		up, err = umum.Default().CreateUpload(auth.WithPrincipal(ctx, p), p, umum.UploadInput{Purpose: "payment_proof", File: buf.Bytes(), FileParts: 1})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	f := miscPenjualanFiles{d: e.d, sig: miscSignerFromEnv()}
	u, err := f.SignedURL(ctx, DevFarmID, up.ID, time.Hour) // ttl dibatasi 5 menit
	if err != nil || !strings.Contains(u, "/files/uploads/"+up.StorageKey+"?") {
		t.Fatalf("URL: %q %v", u, err)
	}
	pu, _ := url.Parse(u)
	exp, _ := time.ParseDuration("0s")
	_ = exp
	if time.Until(time.Unix(mustInt64(pu.Query().Get("exp")), 0)) > 5*time.Minute+5*time.Second {
		t.Fatal("URL berlaku lebih dari 5 menit")
	}
	if other, _ := f.SignedURL(ctx, id.New(), up.ID, time.Minute); other != "" {
		t.Fatal("farm lain → kosong")
	}
	if none, err := f.SignedURL(ctx, DevFarmID, id.New(), time.Minute); none != "" || err != nil {
		t.Fatal("unggahan tak ada → kosong tanpa galat")
	}
	serve := func(raw string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", raw, nil)
		rec := httptest.NewRecorder()
		UploadFileHandler.ServeHTTP(rec, req)
		return rec
	}
	rec := serve(pu.RequestURI())
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || rec.Body.Len() == 0 || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unduh: %d %v", rec.Code, rec.Header())
	}
	bad := strings.Replace(pu.RequestURI(), "sig=", "sig=0", 1)
	if serve(bad).Code != http.StatusForbidden {
		t.Fatal("tanda tangan salah harus 403")
	}
	sg := miscSignerFromEnv()
	past := time.Now().Add(-time.Minute).Unix()
	if serve(fmt.Sprintf("/files/uploads/%s?exp=%d&sig=%s", up.StorageKey, past, sg.mac(up.StorageKey, past))).Code != http.StatusForbidden {
		t.Fatal("kedaluwarsa harus 403")
	}
	if serve("/files/uploads/"+DevFarmID+"/2026/11/"+id.New()+"?exp=1&sig=x").Code != http.StatusForbidden {
		t.Fatal("tanpa tanda tangan sah")
	}
	// tanda tangan sah tetapi berkas tak ada → 404
	key := DevFarmID + "/2026/11/" + id.New()
	exp2 := time.Now().Add(time.Minute).Unix()
	if serve(fmt.Sprintf("/files/uploads/%s?exp=%d&sig=%s", key, exp2, sg.mac(key, exp2))).Code != http.StatusNotFound {
		t.Fatal("berkas tak ada → 404")
	}
	// adaptor lain memakai penanda tangan yang sama
	if s, _ := (miscURLSigner{sig: sg}).Sign(ctx, up.StorageKey, time.Minute); !strings.Contains(s, up.StorageKey) {
		t.Fatal("URLSigner")
	}
	if s, _ := TimFileURLs().SignedURL(ctx, up.ID, up.StorageKey, time.Minute); !strings.Contains(s, up.StorageKey) {
		t.Fatal("tim")
	}
	if s, _ := TimFileURLs().SignedURL(ctx, up.ID, "", time.Minute); s != "" {
		t.Fatal("tim tanpa kunci → kosong")
	}
	if s, _ := (miscTernakFiles{sig: sg}).SignedURL(ctx, up.StorageKey); !strings.Contains(s, up.StorageKey) {
		t.Fatal("ternak")
	}
}

func mustInt64(s string) int64 {
	var n int64
	_, _ = fmt.Sscan(s, &n)
	return n
}

// --- token API -----------------------------------------------------------------------------------

func TestAmiAutentikasiTokenAPI(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	r := e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "Integrasi Timbang"})
	amiWant(t, r, 201, "")
	secret := amiStr(amiData(r), "secret")
	tokID := amiStr(amiData(r), "id")
	idSvc := identity.NewService(identity.NewPostgres(e.d))
	a := MiscAPIAuthenticator(e.d, idSvc)

	p, err := a.Authenticate(ctx, secret, DevFarmID)
	if err != nil {
		t.Fatal(err)
	}
	if p.FarmID != DevFarmID || !p.Can("sales.manage") || !p.Can("finance.view") {
		t.Fatalf("token super admin harus punya izin domain operasional: %v", p.Permissions.List())
	}
	for _, denied := range []string{"user.manage", "user.view", "role.manage", "api_token.manage", "settings.manage", "settings.view"} {
		if p.Can(denied) {
			t.Fatalf("WA-7: token tidak boleh punya %s", denied)
		}
	}
	if q, _ := a.Authenticate(ctx, secret, ""); q == nil || q.FarmID != "" || q.Can("sales.manage") {
		t.Fatal("tanpa farm: tanpa izin")
	}
	var fe *apperr.Error
	if _, err := a.Authenticate(ctx, secret, id.New()); !errors.As(err, &fe) || fe.Code != apperr.CodeFarmForbidden {
		t.Fatalf("farm lain: %v", err)
	}
	if _, err := a.Authenticate(ctx, "afms_pat_tidakdikenal0000000000000000", DevFarmID); !errors.As(err, &fe) || fe.Code != apperr.CodeUnauthenticated {
		t.Fatalf("token tak dikenal: %v", err)
	}
	// token non-PAT diteruskan ke identity (sesi biasa)
	if q, err := a.Authenticate(ctx, e.fin, DevFarmID); err != nil || q.Can("user.manage") || !q.Can("payment.manage") {
		t.Fatalf("sesi biasa: %v %v", q, err)
	}
	// 120 permintaan/menit per token (4 permintaan sudah dipakai di atas: 3 PAT sah + ... hitung ulang dari nol)
	pa := a.(*miscPATAuth)
	pa.hits = map[string][]time.Time{}
	for i := 0; i < miscPATLimit; i++ {
		if _, err := pa.Authenticate(ctx, secret, DevFarmID); err != nil {
			t.Fatalf("permintaan %d: %v", i, err)
		}
	}
	if _, err := pa.Authenticate(ctx, secret, DevFarmID); !errors.As(err, &fe) || fe.Code != apperr.CodeRateLimited || fe.RetryAfter < 1 {
		t.Fatalf("batas laju: %v", err)
	}
	// dicabut → 401
	e.exec(`UPDATE api_tokens SET revoked_at = now() WHERE id = $1`, tokID)
	pa.hits = map[string][]time.Time{}
	if _, err := pa.Authenticate(ctx, secret, DevFarmID); !errors.As(err, &fe) || fe.Code != apperr.CodeUnauthenticated {
		t.Fatalf("dicabut: %v", err)
	}
}

// Token milik peran non-super: izin = izin peran SAAT permintaan (dicabut di basis data → hilang di token).
func TestAmiTokenAPIIzinPemilikSaatIni(t *testing.T) {
	e := newAmiEnv(t)
	ctx := context.Background()
	r := e.post(e.fin, "/v1/api-tokens", map[string]any{"name": "Token Finance"})
	if r.Status == 201 {
		t.Skip("finance dapat membuat token; uji izin dinamis memakai super admin di bawah")
	}
	r = e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "Token SA"})
	amiWant(t, r, 201, "")
	secret := amiStr(amiData(r), "secret")
	a := MiscAPIAuthenticator(e.d, identity.NewService(identity.NewPostgres(e.d)))
	// pindahkan pemilik ke peran finance → izin token mengikuti peran baru, bukan salinan saat dibuat
	e.exec(`UPDATE farm_members SET role_id = (SELECT id FROM roles WHERE code = 'finance') WHERE user_id = (SELECT id FROM users WHERE email = 'superadmin@afms.test')`)
	p, err := a.Authenticate(ctx, secret, DevFarmID)
	if err != nil || !p.Can("payment.manage") || p.Can("user.manage") {
		t.Fatalf("izin saat ini: %v %v", p, err)
	}
	if p.Can("slaughter.manage") {
		t.Fatalf("finance tidak punya slaughter.manage: %v", p.Permissions.List())
	}
}
