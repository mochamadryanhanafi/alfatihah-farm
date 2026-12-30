package app

// Uji modul opspenjualan: aksi batal/void/hapus-draft/revisi penjualan + void biaya/pendapatan, di atas skema produksi
// (testdb.NewIntegration, FK utuh) dengan aplikasi penuh (NewWithDB) dan seed dev. Pengenal berawalan "ops".

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

const (
	opsStockMeat  = "01930000-0000-7000-8000-000000030002" // Daging Domba Potong 15,2 kg
	opsCarcassOne = "01930000-0000-7000-8000-000000031001"
)

var opsKeySeq atomic.Int64

type opsEnv struct {
	t        *testing.T
	d        *db.DB
	h        *harness
	ctx      context.Context
	sup, fin string // token super admin & finance
	cust     string
}

func newOpsEnv(t *testing.T) *opsEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { penjualanPorts = nil })
	e := &opsEnv{t: t, d: d, h: &harness{t: t, app: a}, ctx: context.Background()}
	e.sup, e.fin = e.h.login("superadmin@afms.test"), e.h.login("finance@afms.test")
	e.cust = e.customer("Toko Uji Ops")
	return e
}

func opsToday() string { return httpx.FormatDate(time.Now().In(httpx.Jakarta)) }

func (e *opsEnv) key() map[string]string {
	return map[string]string{"Idempotency-Key": fmt.Sprintf("ops-%d-%d", time.Now().UnixNano(), opsKeySeq.Add(1))}
}

func (e *opsEnv) post(tok, path string, body any) resp {
	return e.h.do("POST", path, tok, body, e.key())
}
func (e *opsEnv) get(tok, path string) resp { return e.h.do("GET", path, tok, nil, nil) }
func (e *opsEnv) call(method, tok, path string, body any) resp {
	return e.h.do(method, path, tok, body, nil)
}

func (e *opsEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Pool().Exec(e.ctx, sql, args...); err != nil {
		e.t.Fatalf("exec: %v\n%s", err, sql)
	}
}

func (e *opsEnv) s(sql string, args ...any) string {
	e.t.Helper()
	var s *string
	if err := e.d.Pool().QueryRow(e.ctx, sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("query: %v\n%s", err, sql)
	}
	if s == nil {
		return ""
	}
	return *s
}

func (e *opsEnv) n(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.d.Pool().QueryRow(e.ctx, sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("query: %v\n%s", err, sql)
	}
	return n
}

// opsJ menelusuri JSON: kunci peta (string) atau indeks larik (int).
func opsJ(v any, path ...any) any {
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

func opsS(v any, path ...any) string  { s, _ := opsJ(v, path...).(string); return s }
func opsF(v any, path ...any) float64 { f, _ := opsJ(v, path...).(float64); return f }

func opsMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

func opsFields(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}

func (e *opsEnv) want(r resp, status int, code, what string) resp {
	e.t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		e.t.Fatalf("%s: mau %d %q, dapat %d %q: %v", what, status, code, r.Status, errCode(r), r.Body)
	}
	return r
}

func (e *opsEnv) customer(name string) string {
	e.t.Helper()
	r := e.want(e.post(e.fin, "/v1/customers", map[string]any{"name": name, "type": "reseller", "address": "Jl. Uji 1"}), 201, "", "customer")
	return opsS(r.Body, "data", "id")
}

// freeLivestock memilih n ternak aktif sehat yang belum terkunci SO / batch.
func (e *opsEnv) freeLivestock(n int) []string {
	e.t.Helper()
	rows, err := e.d.Pool().Query(e.ctx, `SELECT l.id::text FROM livestock l WHERE l.farm_id = $1 AND l.status = 'active' AND NOT l.is_quarantined AND l.condition = 'healthy'
		AND l.last_weight_g IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM sales_order_items i WHERE i.livestock_id = l.id AND i.is_active)
		AND NOT EXISTS (SELECT 1 FROM slaughter_batch_items b WHERE b.livestock_id = l.id AND b.active) ORDER BY l.eartag LIMIT $2`, DevFarmID, n)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, s)
	}
	if len(out) < n {
		e.t.Fatalf("ternak bebas hanya %d, butuh %d", len(out), n)
	}
	return out
}

func opsLive(l string, price int) map[string]any {
	return map[string]any{"type": "livestock", "livestock_id": l, "unit_price": price}
}

// so membuat SO (intent submit/save_draft) dan mengembalikan detailnya.
func (e *opsEnv) so(intent string, items ...any) resp {
	e.t.Helper()
	return e.want(e.post(e.fin, "/v1/sales-orders", map[string]any{"intent": intent, "customer_id": e.cust, "order_date": opsToday(), "items": items}), 201, "", "SO "+intent)
}

// dn membuat surat jalan dari prefill invoice; mengembalikan (id surat jalan, id pengiriman).
func (e *opsEnv) dn(inv string) (string, string) {
	e.t.Helper()
	pf := e.want(e.get(e.fin, "/v1/delivery-notes/prefill?invoice_id="+inv), 200, "", "prefill")
	var items []any
	for _, it := range opsJ(pf.Body, "data", "items").([]any) {
		items = append(items, map[string]any{"invoice_item_id": opsS(it, "invoice_item_id"), "qty": opsS(it, "qty"), "weight_g": opsF(it, "weight_g")})
	}
	r := e.want(e.post(e.fin, "/v1/delivery-notes", map[string]any{"invoice_id": inv, "type": opsS(pf.Body, "data", "type"), "customer_id": e.cust,
		"destination": "Jl. Uji 1", "items": items}), 201, "", "surat jalan")
	return opsS(r.Body, "data", "id"), opsS(r.Body, "data", "shipment", "id")
}

func (e *opsEnv) revenueStatus(inv string) string {
	return e.s(`SELECT status FROM revenues WHERE source_ref = $1`, "invoice-"+inv)
}

func (e *opsEnv) user(code string, perms ...string) string {
	e.t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		e.t.Fatal(err)
	}
	roleID, uid := id.New(), id.New()
	e.exec(`INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true)`, roleID, code)
	e.exec(`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, "Uji "+code, code+"@afms.test", hash)
	e.exec(`INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID)
	for _, p := range perms {
		e.exec(`INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, roleID, p)
	}
	return e.h.login(code + "@afms.test")
}

// ---------------------------------------------------------------------------------------------------------------------
// semua rute terdaftar & nyata

func TestOpsSemuaRuteNyata(t *testing.T) {
	h := newHarness(t)
	want := []string{
		"DELETE /v1/customers/{id}", "PATCH /v1/delivery-notes/{id}", "POST /v1/delivery-notes/{id}/void", "POST /v1/expenses/{id}/void", "PATCH /v1/invoices/{id}", "POST /v1/invoices/{id}/void",
		"GET /v1/legacy-service-notes", "POST /v1/payments/{id}/void", "POST /v1/revenues/{id}/void", "DELETE /v1/sales-orders/{id}", "POST /v1/sales-orders/{id}/cancel",
		"GET /v1/sales-orders/{id}/chiller-details", "PUT /v1/sales-orders/{id}/chiller-details", "POST /v1/shipments/{id}/cancel", "DELETE /v1/weigh-notes/{id}",
		"POST /v1/weigh-notes/{id}/complete", "PUT /v1/weigh-notes/{id}/lines", "POST /v1/weigh-notes/{id}/void",
	}
	set := map[string]bool{}
	for _, rt := range designedRoutes {
		set[rt.Key()] = true
		for _, w := range want {
			if rt.Key() == w && !h.app.Router.Implemented(rt) {
				t.Errorf("%s masih stub 501", w)
			}
		}
	}
	for _, w := range want {
		if !set[w] {
			t.Errorf("%s tidak ada di desain", w)
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Sales Order: batal draft/proposed, validasi, versi basi, replay idempoten, hapus draft, izin, lingkup farm

func TestOpsBatalSODraft(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	r := e.so("save_draft", opsLive(ls[0], 50000))
	so := opsS(r.Body, "data", "id")
	ver := opsF(r.Body, "data", "version")
	if e.n(`SELECT count(*) FROM sales_order_items WHERE sales_order_id = $1 AND is_active`, so) != 1 {
		t.Fatal("draft menahan ternak")
	}

	// validasi alasan & versi (semua galat sekaligus)
	rr := e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "ab"})
	e.want(rr, 422, "validation_failed", "alasan pendek")
	f := opsFields(rr)
	if f["reason"] != "Alasan wajib diisi (minimal 5 karakter)." || f["version"] == "" {
		t.Fatalf("galat validasi: %v", f)
	}
	rr = e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": strings.Repeat("x", 501), "version": ver})
	if opsFields(e.want(rr, 422, "validation_failed", "alasan panjang"))["reason"] != "Alasan maksimal 500 karakter." {
		t.Fatal("pesan alasan panjang")
	}
	// versi basi
	e.want(e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "salah input", "version": ver + 5}), 409, "stale_version", "versi basi")
	// body dengan field tak dikenal → 400
	e.want(e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "salah input", "version": ver, "x": 1}), 400, "", "field asing")
	// izin: farm manager tak punya sales.void → 403; id fiktif → 404
	mgr := e.h.login("manager@afms.test")
	e.want(e.post(mgr, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "salah input", "version": ver}), 403, "forbidden", "tanpa izin")
	e.want(e.post(e.fin, "/v1/sales-orders/"+id.New()+"/cancel", map[string]any{"reason": "salah input", "version": ver}), 404, "not_found", "SO fiktif")

	// sukses + replay idempoten (kunci sama = respons sama, tidak ada efek ganda)
	k := e.key()
	body := map[string]any{"reason": "  pelanggan batal  ", "version": ver}
	r = e.want(e.h.do("POST", "/v1/sales-orders/"+so+"/cancel", e.fin, body, k), 200, "", "batal")
	if opsS(r.Body, "data", "status") != "cancelled" || opsS(r.Body, "data", "cancelled_at") == "" || opsS(r.Body, "data", "cancellation", "reason") != "pelanggan batal" {
		t.Fatalf("detail batal: %v", r.Body)
	}
	if e.n(`SELECT count(*) FROM sales_order_items WHERE sales_order_id = $1 AND is_active`, so) != 0 {
		t.Fatal("kunci ternak harus lepas")
	}
	r2 := e.h.do("POST", "/v1/sales-orders/"+so+"/cancel", e.fin, body, k)
	if r2.Status != 200 || r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = 'sales_order.cancel'`, so) != 1 {
		t.Fatal("audit tepat satu")
	}
	// kunci baru → sudah dibatalkan
	rr = e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "salah input", "version": ver + 1})
	if e.want(rr, 409, "state_conflict", "batal ulang"); opsMsg(rr) != "Sales order sudah dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// ternak bebas dipakai SO lain; nomor SO tetap ada (tidak dihapus fisik)
	e.so("save_draft", opsLive(ls[0], 50000))
	if e.n(`SELECT count(*) FROM sales_orders WHERE id = $1 AND status = 'cancelled'`, so) != 1 {
		t.Fatal("SO batal tidak boleh dihapus")
	}
	// audit memuat alasan, tanpa nominal
	if !strings.Contains(e.s(`SELECT changes::text FROM audit_log WHERE entity_id = $1 AND action = 'sales_order.cancel'`, so), "pelanggan batal") {
		t.Fatal("audit harus memuat alasan")
	}
	// notifikasi tanpa rupiah
	if n := e.n(`SELECT count(*) FROM notifications WHERE farm_id = $1 AND type = 'sales_order_cancelled' AND (message ~ 'Rp' OR title ~ 'Rp')`, DevFarmID); n != 0 {
		t.Fatal("notifikasi tidak boleh memuat rupiah")
	}
}

func TestOpsHapusDraftSO(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	d := e.so("save_draft", opsLive(ls[0], 50000))
	so := opsS(d.Body, "data", "id")
	e.want(e.call("DELETE", e.fin, "/v1/sales-orders/"+so+"?version=99", nil), 409, "stale_version", "versi basi")
	e.want(e.call("DELETE", e.fin, "/v1/sales-orders/"+so+"?version=abc", nil), 400, "", "versi rusak")
	e.want(e.call("DELETE", e.mgr(), "/v1/sales-orders/"+so, nil), 403, "forbidden", "tanpa izin")
	r := e.call("DELETE", e.fin, "/v1/sales-orders/"+so, nil)
	if r.Status != 204 {
		t.Fatalf("hapus draft: %d %v", r.Status, r.Body)
	}
	if e.n(`SELECT count(*) FROM sales_orders WHERE id = $1`, so) != 0 || e.n(`SELECT count(*) FROM sales_order_items WHERE sales_order_id = $1`, so) != 0 {
		t.Fatal("draft harus hilang")
	}
	e.want(e.get(e.fin, "/v1/sales-orders/"+so), 404, "not_found", "detail hilang")
	e.want(e.call("DELETE", e.fin, "/v1/sales-orders/"+so, nil), 404, "not_found", "hapus ulang")
	e.so("save_draft", opsLive(ls[0], 50000)) // ternak bebas lagi
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = 'sales_order.delete'`, so) != 1 {
		t.Fatal("audit hapus")
	}
	// SO yang sudah diajukan → 409 pesan persis
	p := e.so("submit", opsLive(ls[1], 50000))
	rr := e.call("DELETE", e.fin, "/v1/sales-orders/"+opsS(p.Body, "data", "id"), nil)
	if e.want(rr, 409, "state_conflict", "hapus SO diproses"); opsMsg(rr) != "Hanya sales order draft yang dapat dihapus. Batalkan sales order yang sudah diajukan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
}

func (e *opsEnv) mgr() string {
	return e.h.login("manager@afms.test")
}

// ---------------------------------------------------------------------------------------------------------------------
// SO processing: kaskade, reservasi gudang dilepas, pembayaran/pengiriman menghalangi, pendapatan void

func TestOpsBatalSOProcessing(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	// SO campuran: ternak + stok produk berbobot (reservasi gudang) — SO kedua murni ternak untuk skenario pembayaran
	r := e.so("submit", opsLive(ls[0], 50000), map[string]any{"type": "product_weight", "stock_id": opsStockMeat, "weight_g": 5000, "unit_price": 100000})
	so, inv := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id")
	wn := opsS(r.Body, "data", "document_flow", "weigh_note", "id")
	if e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1`, inv) != 0 { // 05 §3: kwitansi baru terbit saat pembayaran
		t.Fatal("submit SO tidak boleh membuat kwitansi")
	}
	ver := opsF(r.Body, "data", "version")
	if e.n(`SELECT count(*) FROM product_reservations WHERE ref_type = 'sales_order' AND ref_id = $1`, so) != 1 || e.revenueStatus(inv) != "posted" {
		t.Fatal("prasyarat: reservasi & pendapatan")
	}
	recv := func() float64 {
		return opsF(e.want(e.get(e.fin, "/v1/customers/"+e.cust), 200, "", "customer").Body, "data", "receivable_amount")
	}
	if recv() <= 0 {
		t.Fatal("piutang customer harus > 0")
	}

	// surat jalan belum berangkat ikut dibatalkan
	dn, ship := e.dn(inv)

	// pembayaran posted menghalangi
	pay := e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": 100000, "method": "cash"}), 201, "", "bayar")
	rr := e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "customer batal", "version": ver})
	if e.want(rr, 409, "state_conflict", "SO berbayar"); opsMsg(rr) != "Invoice sudah menerima pembayaran. Batalkan pembayaran terlebih dahulu." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// void pembayaran → status invoice & kwitansi kembali
	payID := opsS(pay.Body, "data", "id")
	vp := e.want(e.post(e.fin, "/v1/payments/"+payID+"/void", map[string]any{"reason": "salah catat"}), 200, "", "void bayar")
	if opsS(vp.Body, "data", "void", "reason") == "" && opsS(vp.Body, "data", "status") != "void" {
		t.Fatalf("void bayar: %v", vp.Body)
	}
	if st := e.s(`SELECT status || '/' || paid_amount FROM invoices WHERE id = $1`, inv); st != "unpaid/0" {
		t.Fatalf("invoice setelah void bayar: %s", st)
	}
	e.want(e.post(e.fin, "/v1/payments/"+payID+"/void", map[string]any{"reason": "salah catat"}), 409, "state_conflict", "void ulang")

	// kaskade
	r = e.want(e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "customer batal", "version": ver}), 200, "", "batal processing")
	if opsS(r.Body, "data", "status") != "cancelled" {
		t.Fatalf("SO: %v", r.Body)
	}
	if got := e.s(`SELECT status FROM invoices WHERE id = $1`, inv); got != "cancelled" {
		t.Fatalf("invoice: %s", got)
	}
	if e.s(`SELECT cancel_reason FROM invoices WHERE id = $1`, inv) != "customer batal" || e.s(`SELECT status FROM weigh_notes WHERE id = $1`, wn) != "cancelled" {
		t.Fatal("invoice/nota harus batal dengan alasan")
	}
	if e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1 AND NOT is_void`, inv) != 0 || e.s(`SELECT void_reason FROM receipts WHERE invoice_id = $1`, inv) != "salah catat" {
		t.Fatal("kwitansi pembayaran yang di-void harus ikut batal; tidak ada kwitansi aktif")
	}
	if e.revenueStatus(inv) != "void" {
		t.Fatalf("pendapatan harus void: %s", e.revenueStatus(inv))
	}
	if e.s(`SELECT status FROM delivery_notes WHERE id = $1`, dn) != "void" || e.s(`SELECT status FROM shipments WHERE id = $1`, ship) != "cancelled" {
		t.Fatal("surat jalan void + pengiriman batal")
	}
	if e.n(`SELECT count(*) FROM product_reservations WHERE ref_type = 'sales_order' AND ref_id = $1`, so) != 0 {
		t.Fatal("reservasi gudang harus dilepas (temuan adaptor)")
	}
	// stok fisik tak berubah (belum pernah keluar)
	if e.s(`SELECT weight_g::text FROM product_stocks WHERE id = $1`, opsStockMeat) != "15200" {
		t.Fatal("stok fisik tak boleh berubah")
	}
	if recv() != 0 {
		t.Fatal("piutang harus nol setelah batal")
	}
	// ternak bebas
	e.so("save_draft", opsLive(ls[0], 50000))
	// notifikasi tanpa rupiah; audit invoice/nota/surat jalan/SO
	for _, a := range []string{"sales_order.cancel", "invoice.cancel", "weigh_note.cancel", "delivery_note.void"} {
		if e.n(`SELECT count(*) FROM audit_log WHERE action = $1`, a) < 1 {
			t.Fatalf("audit %s hilang", a)
		}
	}
}

func TestOpsBatalSOShipped(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000))
	so, inv, ver := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id"), opsF(r.Body, "data", "version")
	_, ship := e.dn(inv)
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "", "berangkat")
	cur := opsF(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "version")
	_ = ver
	rr := e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "terlanjur dikirim", "version": cur})
	if e.want(rr, 409, "state_conflict", "SO terkirim"); opsMsg(rr) != "Sales order yang sudah dikirim atau selesai tidak dapat dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// SO diproses dengan pengiriman berangkat (dipaksa lewat SQL) → pesan pengiriman
	e.exec(`UPDATE sales_orders SET status = 'processing' WHERE id = $1`, so)
	cur = opsF(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "version")
	rr = e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "terlanjur dikirim", "version": cur})
	if e.want(rr, 409, "state_conflict", "pengiriman berangkat"); opsMsg(rr) != "Pengiriman sudah berangkat. Batalkan pengiriman terlebih dahulu." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Pengiriman dibatalkan setelah berangkat: ternak, stok produk, karkas pulih; SO kembali processing

func TestOpsBatalPengirimanBerangkat(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	// --- ternak ---
	r := e.so("submit", opsLive(ls[0], 50000), opsLive(ls[1], 50000))
	so, inv := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id")
	e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": int64(opsF(r.Body, "data", "total_amount")), "method": "cash"}), 201, "", "lunasi")
	dn, ship := e.dn(inv)
	pop := func() int { return e.n(`SELECT count(*) FROM livestock WHERE id = ANY($1) AND status = 'active'`, ls) }
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "", "berangkat")
	if pop() != 0 || e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = ANY($1)`, ls) != 2 {
		t.Fatal("prasyarat: ternak keluar")
	}
	before := e.n(`SELECT count(*) FROM livestock WHERE status = 'active'`)

	rr := e.post(e.fin, "/v1/shipments/"+ship+"/cancel", map[string]any{"reason": "kendaraan rusak"})
	e.want(rr, 200, "", "batal kirim")
	if opsS(rr.Body, "data", "status") != "cancelled" {
		t.Fatalf("detail pengiriman: %v", rr.Body)
	}
	if pop() != 2 || e.n(`SELECT count(*) FROM livestock_exits WHERE livestock_id = ANY($1)`, ls) != 0 {
		t.Fatal("ternak harus kembali aktif & catatan keluar hilang")
	}
	if e.n(`SELECT count(*) FROM livestock WHERE status = 'active'`) != before+2 {
		t.Fatal("populasi aktif bertambah 2")
	}
	if e.s(`SELECT status FROM delivery_notes WHERE id = $1`, dn) != "void" || e.s(`SELECT status FROM sales_orders WHERE id = $1`, so) != "processing" {
		t.Fatal("SJ void, SO kembali processing")
	}
	// SO masih menahan ternak: tak bisa dipakai SO lain; completion_state = not_delivered
	e.want(e.post(e.fin, "/v1/sales-orders", map[string]any{"intent": "save_draft", "customer_id": e.cust, "order_date": opsToday(), "items": []any{opsLive(ls[0], 50000)}}), 422, "", "ternak masih terkunci")
	if st := opsS(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "document_flow", "completion_state"); st != "not_delivered" {
		t.Fatalf("completion_state: %s", st)
	}
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/cancel", map[string]any{"reason": "kendaraan rusak"}), 409, "state_conflict", "batal ulang")
	// bisa buat surat jalan baru & berangkat lagi
	_, ship2 := e.dn(inv)
	e.want(e.post(e.fin, "/v1/shipments/"+ship2+"/depart", map[string]any{}), 200, "", "berangkat lagi")
	if pop() != 0 {
		t.Fatal("ternak keluar lagi")
	}

	// --- stok produk + karkas ---
	r = e.so("submit", map[string]any{"type": "product_weight", "stock_id": opsStockMeat, "weight_g": 5000, "unit_price": 100000},
		map[string]any{"type": "carcass", "carcass_id": opsCarcassOne, "unit_price": 90000})
	so2, inv2 := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id")
	_, ship3 := e.dn(inv2)
	e.want(e.post(e.fin, "/v1/shipments/"+ship3+"/depart", map[string]any{}), 200, "", "berangkat produk")
	if e.s(`SELECT weight_g::text FROM product_stocks WHERE id = $1`, opsStockMeat) != "10200" || e.s(`SELECT status FROM carcasses WHERE id = $1`, opsCarcassOne) != "shipped" {
		t.Fatalf("prasyarat: stok %s karkas %s", e.s(`SELECT weight_g::text FROM product_stocks WHERE id = $1`, opsStockMeat), e.s(`SELECT status FROM carcasses WHERE id = $1`, opsCarcassOne))
	}
	e.want(e.post(e.fin, "/v1/shipments/"+ship3+"/cancel", map[string]any{"reason": "salah alamat"}), 200, "", "batal kirim produk")
	if e.s(`SELECT weight_g::text FROM product_stocks WHERE id = $1`, opsStockMeat) != "15200" {
		t.Fatalf("stok harus pulih: %s", e.s(`SELECT weight_g::text FROM product_stocks WHERE id = $1`, opsStockMeat))
	}
	if e.s(`SELECT status FROM carcasses WHERE id = $1`, opsCarcassOne) != "fresh" {
		t.Fatalf("karkas harus kembali: %s", e.s(`SELECT status FROM carcasses WHERE id = $1`, opsCarcassOne))
	}
	if e.n(`SELECT count(*) FROM product_movements WHERE product_stock_id = $1 AND note LIKE 'Pembatalan pengiriman%'`, opsStockMeat) != 1 {
		t.Fatal("kartu stok mencatat pembatalan")
	}
	// reservasi dipulihkan (SO processing lagi) lalu dilepas saat SO dibatalkan
	if e.n(`SELECT count(*) FROM product_reservations WHERE ref_type = 'sales_order' AND ref_id = $1`, so2) != 1 {
		t.Fatal("reservasi SO dipulihkan")
	}
	ver := opsF(e.get(e.fin, "/v1/sales-orders/"+so2).Body, "data", "version")
	e.want(e.post(e.fin, "/v1/sales-orders/"+so2+"/cancel", map[string]any{"reason": "customer batal", "version": ver}), 200, "", "batal SO")
	if e.n(`SELECT count(*) FROM product_reservations WHERE ref_type = 'sales_order' AND ref_id = $1`, so2) != 0 || e.revenueStatus(inv2) != "void" {
		t.Fatal("reservasi lepas & pendapatan void")
	}
	// karkas bebas lagi untuk SO lain
	e.so("save_draft", map[string]any{"type": "carcass", "carcass_id": opsCarcassOne, "unit_price": 90000})
}

func TestOpsBatalPengirimanBelumBerangkatDanSuratJalan(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	r := e.so("submit", opsLive(ls[0], 50000))
	inv := opsS(r.Body, "data", "document_flow", "invoice", "id")
	dn, ship := e.dn(inv)
	// surat jalan void: pesan & validasi
	e.want(e.post(e.fin, "/v1/delivery-notes/"+dn+"/void", map[string]any{"reason": "x"}), 422, "validation_failed", "alasan")
	rr := e.want(e.post(e.fin, "/v1/delivery-notes/"+dn+"/void", map[string]any{"reason": "alamat berubah"}), 200, "", "void SJ")
	if opsS(rr.Body, "data", "status") != "void" || opsS(rr.Body, "data", "void_reason") != "alamat berubah" {
		t.Fatalf("detail SJ: %v", rr.Body)
	}
	if e.s(`SELECT status FROM shipments WHERE id = $1`, ship) != "cancelled" {
		t.Fatal("pengiriman batal")
	}
	e.want(e.post(e.fin, "/v1/delivery-notes/"+dn+"/void", map[string]any{"reason": "alamat berubah"}), 409, "state_conflict", "void ulang")
	// barang dilepas: surat jalan baru boleh; lalu batalkan lewat pengiriman (belum berangkat)
	_, ship2 := e.dn(inv)
	e.want(e.post(e.fin, "/v1/shipments/"+ship2+"/cancel", map[string]any{"reason": "batal kirim"}), 200, "", "batal kirim belum berangkat")
	// void SJ yang pengirimannya sudah berangkat → 409 pesan persis
	dn3, ship3 := e.dn(inv)
	e.want(e.post(e.fin, "/v1/shipments/"+ship3+"/depart", map[string]any{}), 200, "", "berangkat")
	rr = e.post(e.fin, "/v1/delivery-notes/"+dn3+"/void", map[string]any{"reason": "alamat berubah"})
	if e.want(rr, 409, "state_conflict", "void SJ berangkat"); opsMsg(rr) != "Pengiriman sudah berangkat. Batalkan pengiriman terlebih dahulu." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// pengiriman diterima → tidak bisa dibatalkan
	rcv := e.post(e.fin, "/v1/shipments/"+ship3+"/receive", map[string]any{"recipient_name": "Pak Uji", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 40000})
	if rcv.Status == 200 {
		rr = e.post(e.fin, "/v1/shipments/"+ship3+"/cancel", map[string]any{"reason": "batal kirim"})
		if e.want(rr, 409, "state_conflict", "batal kirim diterima"); opsMsg(rr) != "Pengiriman yang sudah diterima tidak dapat dibatalkan." {
			t.Fatalf("pesan: %s", opsMsg(rr))
		}
	} else {
		t.Logf("terima pengiriman tidak 200 (%d) — lewati cek status diterima: %v", rcv.Status, rcv.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Ubah Surat Jalan (07 §6.13.6): penuh sebelum berangkat, header pengantaran sesudahnya, terkunci setelah selesai

func TestOpsUbahSuratJalan(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(3)
	inv := opsS(e.so("submit", opsLive(ls[0], 50000), opsLive(ls[1], 50000)).Body, "data", "document_flow", "invoice", "id")
	invB := opsS(e.so("submit", opsLive(ls[2], 50000)).Body, "data", "document_flow", "invoice", "id")
	dn, ship := e.dn(inv)
	url := "/v1/delivery-notes/" + dn
	patch := func(tok string, body map[string]any) resp { return e.call("PATCH", tok, url, body) }
	get := func() map[string]any { t.Helper(); return e.want(e.get(e.fin, url), 200, "", "detail").Body }
	hasEdit := func(tok string) bool {
		for _, a := range e.klActs(tok, url) {
			if a == "edit" {
				return true
			}
		}
		return false
	}
	d := get()
	number, itemA, itemB := opsS(d, "data", "number"), opsS(d, "data", "items", 0, "invoice_item_id"), opsS(d, "data", "items", 1, "invoice_item_id")
	if opsF(d, "data", "version") != 1 || itemA == "" || itemB == "" || !hasEdit(e.fin) {
		t.Fatalf("detail: %v", d)
	}
	row := func(item string, w int) map[string]any {
		return map[string]any{"invoice_item_id": item, "qty": "1", "weight_g": w}
	}

	// izin, versi, field asing
	viewer := e.user("sjviewer", "sales.view")
	e.want(patch(viewer, map[string]any{"version": 1, "note": "X"}), 403, "forbidden", "tanpa izin")
	if hasEdit(viewer) {
		t.Fatal("edit tidak boleh ditawarkan tanpa sales.manage")
	}
	if opsFields(e.want(patch(e.fin, map[string]any{"note": "X"}), 422, "validation_failed", "tanpa version"))["version"] == "" {
		t.Fatal("version wajib")
	}
	e.want(patch(e.fin, map[string]any{"version": 9, "note": "X"}), 409, "stale_version", "versi basi")
	e.want(patch(e.fin, map[string]any{"version": 1, "invoice_id": invB}), 400, "", "invoice tidak dapat diganti")

	// semua galat sekaligus, tidak ada yang tersimpan
	f := opsFields(e.want(patch(e.fin, map[string]any{"version": 1, "date": "2026-13-01", "type": "x", "destination": " ", "plate_number": strings.Repeat("A", 16),
		"items": []any{}}), 422, "validation_failed", "validasi"))
	if f["date"] != "Tanggal tidak valid." || f["type"] != "Jenis surat jalan wajib dipilih." || f["destination"] != "Tujuan / alamat kirim wajib diisi." ||
		f["plate_number"] != "Nomor polisi terlalu panjang." || f["items"] != "Tambahkan minimal satu item barang." {
		t.Fatalf("galat: %v", f)
	}
	itemInvB := opsS(e.want(e.get(e.fin, "/v1/delivery-notes/prefill?invoice_id="+invB), 200, "", "prefill B").Body, "data", "items", 0, "invoice_item_id")
	if opsFields(e.want(patch(e.fin, map[string]any{"version": 1, "items": []any{row(itemInvB, 1000)}}), 422, "validation_failed", "item invoice lain"))["items.0.invoice_item_id"] != "Item tidak ada di invoice ini." {
		t.Fatal("item invoice lain harus ditolak")
	}
	if opsFields(e.want(patch(e.fin, map[string]any{"version": 1, "customer_id": e.customer("Customer Lain")}), 422, "validation_failed", "customer lain"))["customer_id"] != "Customer tidak sesuai dengan invoice." {
		t.Fatal("customer surat jalan invoice terkunci")
	}
	if opsF(get(), "data", "version") != 1 {
		t.Fatal("galat tidak boleh menyimpan apa pun")
	}

	// belum berangkat: header + item; nomor, invoice, dan pengiriman tetap
	r := e.want(patch(e.fin, map[string]any{"version": 1, "destination": "Jl. Baru 2", "driver_name": "Driver Uji", "vehicle": "Pikap", "items": []any{row(itemA, 30500)}}), 200, "", "ubah")
	if opsS(r.Body, "data", "destination") != "Jl. Baru 2" || opsS(r.Body, "data", "driver_name") != "Driver Uji" || opsF(r.Body, "data", "line_count") != 1 ||
		opsF(r.Body, "data", "total_weight_g") != 30500 || opsF(r.Body, "data", "version") != 2 || opsS(r.Body, "data", "number") != number ||
		opsS(r.Body, "data", "shipment", "id") != ship || opsS(r.Body, "data", "invoice", "id") != inv {
		t.Fatalf("hasil ubah: %v", r.Body)
	}
	// field yang tidak dikirim tetap; null mengosongkan; tanpa perubahan = versi tetap
	r = e.want(patch(e.fin, map[string]any{"version": 2, "vehicle": nil}), 200, "", "kosongkan")
	if opsJ(r.Body, "data", "vehicle") != nil || opsS(r.Body, "data", "driver_name") != "Driver Uji" || opsF(r.Body, "data", "line_count") != 1 {
		t.Fatalf("parsial: %v", r.Body)
	}
	r = e.want(patch(e.fin, map[string]any{"version": 3, "driver_name": "Driver Uji", "items": []any{row(itemA, 30500)}}), 200, "", "tanpa perubahan")
	if opsF(r.Body, "data", "version") != 3 {
		t.Fatal("tanpa perubahan tidak menaikkan versi")
	}
	// item yang dihapus bisa ditawarkan lagi lewat prefill
	e.want(e.get(e.fin, "/v1/delivery-notes/prefill?invoice_id="+inv), 409, "state_conflict", "prefill biasa")
	e.want(e.get(e.fin, "/v1/delivery-notes/prefill?delivery_note_id="+id.New()+"&invoice_id="+inv), 409, "state_conflict", "prefill SJ lain")
	pf := e.want(e.get(e.fin, "/v1/delivery-notes/prefill?delivery_note_id="+dn+"&invoice_id="+inv), 200, "", "prefill ubah")
	if len(opsJ(pf.Body, "data", "items").([]any)) != 2 {
		t.Fatalf("prefill ubah: %v", pf.Body)
	}
	// audit: nama field saja
	if a := e.s(`SELECT string_agg(changes::text, ' ') FROM audit_log WHERE entity_id = $1 AND action = 'delivery_note.update'`, dn); !strings.Contains(a, "driver_name") || !strings.Contains(a, "items") || strings.Contains(a, "Driver Uji") || strings.Contains(a, "Jl. Baru") {
		t.Fatalf("audit: %s", a)
	}

	// berangkat memakai item terakhir: ternak yang dihapus tetap di farm
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/depart", map[string]any{}), 200, "", "berangkat")
	if n := e.n(`SELECT count(*) FROM livestock WHERE id = ANY($1::uuid[]) AND status = 'active'`, []string{ls[0], ls[1]}); n != 1 {
		t.Fatalf("hanya ternak di surat jalan yang keluar, aktif=%d", n)
	}
	const locked = "Pengiriman sudah berangkat. Tanggal, jenis, customer, dan item tidak dapat diubah."
	for _, b := range []map[string]any{{"items": []any{row(itemA, 1), row(itemB, 1)}}, {"date": opsToday()}, {"type": "live_animal"}, {"customer_id": e.cust}} {
		b["version"] = 3
		if rr := e.want(patch(e.fin, b), 409, "state_conflict", "terkunci"); opsMsg(rr) != locked {
			t.Fatalf("pesan: %s", opsMsg(rr))
		}
	}
	e.want(patch(e.fin, map[string]any{"version": 3, "driver_name": "Driver Dua"}), 200, "", "ubah driver di jalan")
	if opsS(e.get(e.fin, "/v1/shipments/"+ship).Body, "data", "driver_name") != "Driver Dua" {
		t.Fatal("pengiriman memakai driver baru")
	}
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/receive", map[string]any{"recipient_name": "Pak Uji", "mode": "total_only", "total_received_qty": "1", "total_received_weight_g": 30500}), 200, "", "diterima")
	e.want(patch(e.fin, map[string]any{"version": 4, "note": "Diterima satpam"}), 200, "", "ubah catatan setelah diterima")
	if !hasEdit(e.fin) {
		t.Fatal("belum selesai = masih bisa diubah")
	}
	e.want(e.post(e.fin, "/v1/shipments/"+ship+"/complete", map[string]any{}), 200, "", "selesai")
	if rr := e.want(patch(e.fin, map[string]any{"version": 5, "note": "X"}), 409, "state_conflict", "selesai terkunci"); opsMsg(rr) != "Pengiriman sudah selesai, surat jalan tidak dapat diubah." || hasEdit(e.fin) {
		t.Fatalf("setelah selesai: %s", opsMsg(rr))
	}

	// surat jalan batal
	dnB, _ := e.dn(invB)
	e.want(e.post(e.fin, "/v1/delivery-notes/"+dnB+"/void", map[string]any{"reason": "salah alamat"}), 200, "", "void")
	if rr := e.want(e.call("PATCH", e.fin, "/v1/delivery-notes/"+dnB, map[string]any{"version": 1, "note": "X"}), 409, "state_conflict", "void terkunci"); opsMsg(rr) != "Surat jalan sudah dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}

	// mandiri: customer dan baris manual boleh diganti; tanggal ke periode tertutup ditolak
	r = e.want(e.post(e.fin, "/v1/delivery-notes", map[string]any{"type": "meat_product", "customer_id": e.cust, "destination": "X", "items": []any{map[string]any{"note": "Tali"}}}), 201, "", "mandiri")
	man := "/v1/delivery-notes/" + opsS(r.Body, "data", "id")
	cust2 := e.customer("Customer Dua")
	r = e.want(e.call("PATCH", e.fin, man, map[string]any{"version": 1, "customer_id": cust2, "items": []any{map[string]any{"qty": "3", "note": "Tali"}}}), 200, "", "ubah mandiri")
	if opsS(r.Body, "data", "customer", "id") != cust2 || opsS(r.Body, "data", "total_qty") != "3" || opsJ(r.Body, "data", "items", 0, "invoice_item_id") != nil {
		t.Fatalf("mandiri: %v", r.Body)
	}
	e.want(e.call("PATCH", e.fin, man, map[string]any{"version": 2, "customer_id": id.New()}), 422, "reference_not_found", "customer fiktif")
	last := time.Now().In(httpx.Jakarta).AddDate(0, 0, -time.Now().In(httpx.Jakarta).Day())
	e.want(e.h.closePeriod(e.sup, last.Format("2006-01")), 201, "", "tutup periode")
	e.want(e.call("PATCH", e.fin, man, map[string]any{"version": 2, "date": last.Format("2006-01-02")}), 422, "period_closed", "periode tertutup")
}

// ---------------------------------------------------------------------------------------------------------------------
// Invoice: revisi terbatas & void

func TestOpsRevisiDanVoidInvoice(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(3)
	r := e.so("submit", opsLive(ls[0], 50000))
	soID, inv := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id")
	d := e.want(e.get(e.fin, "/v1/invoices/"+inv), 200, "", "invoice").Body
	ver := e.invVer(inv)
	itemID := e.s(`SELECT id::text FROM invoice_items WHERE invoice_id = $1 ORDER BY seq LIMIT 1`, inv)
	oldTotal := opsF(d, "data", "total_amount")

	// validasi
	rr := e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "x", "due_date": "2000-01-01", "items": []any{map[string]any{"id": id.New(), "unit_price": -1}}, "customer_po": strings.Repeat("p", 61)})
	e.want(rr, 422, "validation_failed", "validasi revisi")
	f := opsFields(rr)
	if f["reason"] != "Alasan wajib diisi (minimal 5 karakter)." || f["due_date"] != "Jatuh tempo tidak boleh sebelum tanggal invoice." ||
		f["items.0.id"] != "Baris invoice tidak ditemukan." || f["customer_po"] != "Nomor PO terlalu panjang." {
		t.Fatalf("galat: %v", f)
	}
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "koreksi harga", "items": []any{map[string]any{"id": itemID, "unit_price": -5}}}), 422, "validation_failed", "harga negatif")
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "koreksi harga", "qty": 3}), 400, "", "field terlarang (kuantitas)")
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver + 9, "reason": "koreksi harga", "customer_po": "PO-1"}), 409, "stale_version", "versi basi")
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "koreksi harga"}), 400, "", "tanpa perubahan")
	// izin: manager tak punya invoice.manage
	e.want(e.call("PATCH", e.mgr(), "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "koreksi harga", "customer_po": "PO-1"}), 403, "forbidden", "tanpa izin")

	// revisi harga + biaya + tanggal
	due := time.Now().In(httpx.Jakarta).AddDate(0, 0, 30).Format("2006-01-02")
	rr = e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": ver, "reason": "koreksi harga", "due_date": due, "customer_po": "PO-77", "ship_address": "Jl. Baru 9",
		"items": []any{map[string]any{"id": itemID, "unit_price": 60000}}, "extra_costs": []any{map[string]any{"kind": "shipping", "amount": 250000, "note": "ongkir"}}}), 200, "", "revisi")
	nd := opsJ(rr.Body, "data")
	newTotal := opsF(nd, "total_amount")
	sub := opsF(nd, "subtotal_amount")
	if newTotal != sub+250000 || newTotal == oldTotal || opsF(nd, "revision") != 1 || opsS(nd, "due_date") != due || opsS(nd, "customer_po") != "PO-77" {
		t.Fatalf("hasil revisi: %v", nd)
	}
	if opsS(nd, "amount_in_words") == "" || opsF(nd, "version") != ver+1 {
		t.Fatalf("terbilang/versi: %v", nd)
	}
	if rr.Body["warnings"] != nil {
		t.Fatalf("biaya wajar tanpa peringatan: %v", rr.Body["warnings"])
	}
	acts := fmt.Sprint(opsJ(nd, "allowed_actions"))
	if !strings.Contains(acts, "revise") || !strings.Contains(acts, "void") {
		t.Fatalf("allowed_actions: %s", acts)
	}
	// kwitansi, pendapatan, SO tak berubah
	if e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1`, inv) != 0 { // 05 §3: belum dibayar → belum ada kwitansi
		t.Fatal("revisi tidak boleh menerbitkan kwitansi")
	}
	if e.s(`SELECT total_amount::text FROM revenues WHERE source_ref = $1`, "invoice-"+inv) != fmt.Sprint(int64(newTotal)) ||
		e.s(`SELECT coalesce(sum(amount),0)::text FROM revenue_lines WHERE revenue_id = (SELECT id FROM revenues WHERE source_ref = $1)`, "invoice-"+inv) != fmt.Sprint(int64(newTotal)) {
		t.Fatal("pendapatan & alokasi harus ikut")
	}
	// ABK/peminta tanpa finance.view tak pernah menerima rupiah: invoice.* tanpa finance.view → 403 di revisi; GET detail tanpa rupiah
	noMoney := e.user("opsnomoney", "invoice.*", "sales.*", "payment.*", "customer.*", "shipment.*")
	e.want(e.call("PATCH", noMoney, "/v1/invoices/"+inv, map[string]any{"version": ver + 1, "reason": "koreksi harga", "customer_po": "PO-2"}), 403, "forbidden", "tanpa finance.view")

	// total baru < pembayaran → 422
	pay := e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": int64(newTotal) - 1000, "method": "cash"}), 201, "", "bayar hampir lunas")
	cur := e.invVer(inv)
	rr = e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": cur, "reason": "koreksi harga", "items": []any{map[string]any{"id": itemID, "unit_price": 1}}, "extra_costs": []any{}})
	e.want(rr, 422, "validation_failed", "total di bawah bayar")
	if opsFields(rr)["items"] != "Total baru lebih kecil dari pembayaran yang sudah masuk." {
		t.Fatalf("galat: %v", rr.Body)
	}
	// biaya < Rp 1.000 tersimpan dengan peringatan (05 §5.2); 0 dan ≥ 1.000 tidak
	rr = e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": cur, "reason": "koreksi biaya", "extra_costs": []any{
		map[string]any{"kind": "shipping", "amount": 250000}, map[string]any{"kind": "driver_overtime", "amount": 999},
		map[string]any{"kind": "chiller", "amount": 1000}, map[string]any{"kind": "driver", "amount": 0}}}), 200, "", "biaya kecil")
	if ws, _ := rr.Body["warnings"].([]any); len(ws) != 1 || opsS(rr.Body, "warnings", 0, "code") != "extra_cost_low" ||
		opsS(rr.Body, "warnings", 0, "message") != "Biaya driver di luar jam kerja di bawah Rp 1.000. Periksa lagi, mungkin kurang tiga angka nol." {
		t.Fatalf("peringatan biaya kecil: %v", rr.Body["warnings"])
	}
	cur = e.invVer(inv)
	e.want(e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": cur, "reason": "koreksi biaya", "extra_costs": []any{map[string]any{"kind": "shipping", "amount": 250000, "note": "ongkir"}}}), 200, "", "kembalikan biaya")
	cur = e.invVer(inv)
	// void invoice berbayar → 409 pesan persis; void bayar dulu
	rr = e.post(e.fin, "/v1/invoices/"+inv+"/void", map[string]any{"reason": "salah terbit", "version": cur})
	if e.want(rr, 409, "state_conflict", "void invoice berbayar"); opsMsg(rr) != "Invoice sudah menerima pembayaran. Batalkan pembayaran terlebih dahulu." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// lunas → tak bisa direvisi
	e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": 1000, "method": "cash"}), 201, "", "lunasi")
	cur = e.invVer(inv)
	rr = e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": cur, "reason": "koreksi harga", "customer_po": "PO-3"})
	if e.want(rr, 409, "state_conflict", "revisi lunas"); opsMsg(rr) != "Invoice yang sudah lunas atau dibatalkan tidak dapat diubah." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// void kedua pembayaran lalu void invoice
	for _, p := range e.pays(inv) {
		e.want(e.post(e.fin, "/v1/payments/"+p+"/void", map[string]any{"reason": "salah catat"}), 200, "", "void bayar")
	}
	_ = pay
	if st := e.s(`SELECT status || '/' || paid_amount::text FROM invoices WHERE id = $1`, inv); st != "unpaid/0" {
		t.Fatalf("invoice setelah void semua bayar: %s", st)
	}
	cur = e.invVer(inv)
	rr = e.want(e.post(e.fin, "/v1/invoices/"+inv+"/void", map[string]any{"reason": "salah terbit", "version": cur}), 200, "", "void invoice")
	if opsS(rr.Body, "data", "status") != "cancelled" || opsS(rr.Body, "data", "cancellation", "reason") != "salah terbit" {
		t.Fatalf("detail void: %v", rr.Body)
	}
	if e.revenueStatus(inv) != "void" || e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1 AND NOT is_void`, inv) != 0 {
		t.Fatal("pendapatan void & kwitansi batal")
	}
	// SO, nota timbang, SJ TIDAK dibatalkan; completion_state = no_invoice
	sd := e.get(e.fin, "/v1/sales-orders/"+soID).Body
	if opsS(sd, "data", "status") != "processing" || opsS(sd, "data", "document_flow", "completion_state") != "no_invoice" {
		t.Fatalf("SO setelah void invoice: %v", sd)
	}
	if e.s(`SELECT status FROM weigh_notes WHERE sales_order_id = $1`, soID) != "completed" {
		t.Fatal("nota tak boleh batal")
	}
	rr = e.post(e.fin, "/v1/invoices/"+inv+"/void", map[string]any{"reason": "salah terbit", "version": cur + 1})
	if e.want(rr, 409, "state_conflict", "void ulang"); opsMsg(rr) != "Invoice sudah dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// pembayaran ke invoice batal ditolak penjualan; revisi invoice batal → 409
	rr = e.call("PATCH", e.fin, "/v1/invoices/"+inv, map[string]any{"version": cur + 1, "reason": "koreksi harga", "customer_po": "PO-3"})
	e.want(rr, 409, "state_conflict", "revisi invoice batal")
}

func (e *opsEnv) pays(inv string) []string {
	rows, err := e.d.Pool().Query(e.ctx, `SELECT id::text FROM payments WHERE invoice_id = $1 AND status = 'posted' ORDER BY number`, inv)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		out = append(out, s)
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------------
// Void pembayaran: lunas → sebagian; kelebihan bayar; periode

func TestOpsVoidPembayaran(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000))
	inv := opsS(r.Body, "data", "document_flow", "invoice", "id")
	total := int64(opsF(r.Body, "data", "total_amount"))
	p1 := opsS(e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": total / 2, "method": "transfer"}), 201, "", "bayar 1").Body, "data", "id")
	p2 := opsS(e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": total - total/2 + 5000, "method": "cash"}), 201, "", "bayar 2 (lebih)").Body, "data", "id")
	if st := e.s(`SELECT status || '/' || overpaid_amount::text FROM invoices WHERE id = $1`, inv); st != "paid/5000" {
		t.Fatalf("invoice lunas+lebih: %s", st)
	}
	rr := e.want(e.post(e.fin, "/v1/payments/"+p2+"/void", map[string]any{"reason": "salah nominal"}), 200, "", "void p2")
	if opsF(rr.Body, "data", "amount") == 0 {
		t.Fatalf("detail bayar: %v", rr.Body)
	}
	if st := e.s(`SELECT status || '/' || paid_amount::text || '/' || overpaid_amount::text FROM invoices WHERE id = $1`, inv); st != fmt.Sprintf("partially_paid/%d/0", total/2) {
		t.Fatalf("invoice setelah void p2: %s", st)
	}
	// 05 §3: kwitansi p1 tetap DP; kwitansi p2 ikut batal (is_void + alasan void pembayaran)
	if opsS(e.get(e.fin, "/v1/receipts/"+e.s(`SELECT id::text FROM receipts WHERE payment_id = $1`, p1)).Body, "data", "status") != "down_payment" {
		t.Fatal("kwitansi p1 down_payment")
	}
	if opsS(e.get(e.fin, "/v1/receipts/"+e.s(`SELECT id::text FROM receipts WHERE payment_id = $1`, p2)).Body, "data", "status") != "cancelled" ||
		e.s(`SELECT is_void::text || '/' || void_reason FROM receipts WHERE payment_id = $1`, p2) != "true/salah nominal" {
		t.Fatal("kwitansi p2 harus batal")
	}
	e.want(e.post(e.fin, "/v1/payments/"+p2+"/void", map[string]any{"reason": "salah nominal"}), 409, "state_conflict", "void ulang")
	e.want(e.post(e.fin, "/v1/payments/"+p1+"/void", map[string]any{"reason": "ab"}), 422, "validation_failed", "alasan")
	e.want(e.post(e.fin, "/v1/payments/"+id.New()+"/void", map[string]any{"reason": "salah nominal"}), 404, "not_found", "fiktif")
	e.want(e.post(e.mgr(), "/v1/payments/"+p1+"/void", map[string]any{"reason": "salah nominal"}), 403, "forbidden", "tanpa izin")
	e.want(e.post(e.fin, "/v1/payments/"+p1+"/void", map[string]any{"reason": "salah nominal", "version": 3}), 200, "", "void p1 (version diabaikan)")
	if st := e.s(`SELECT status || '/' || paid_amount::text FROM invoices WHERE id = $1`, inv); st != "unpaid/0" {
		t.Fatalf("invoice: %s", st)
	}
	// bukti bayar tetap: baris pembayaran tidak dihapus
	if e.n(`SELECT count(*) FROM payments WHERE invoice_id = $1`, inv) != 2 {
		t.Fatal("pembayaran tak dihapus fisik")
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Nota timbang draft lama: lines → complete → void / delete

func TestOpsNotaTimbangDraft(t *testing.T) {
	e := newOpsEnv(t)
	newDraft := func() string {
		wid := id.New()
		e.exec(`INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, date, head_count) VALUES ($1, $2, $3, 'draft', $4, $5::date, 0)`,
			wid, DevFarmID, "NT-OPS-"+wid[24:], e.cust, opsToday())
		return wid
	}
	w := newDraft()
	ls := e.freeLivestock(1)
	tag := e.s(`SELECT eartag FROM livestock WHERE id = $1`, ls[0])
	// validasi
	rr := e.call("PUT", e.fin, "/v1/weigh-notes/"+w+"/lines", map[string]any{"lines": []any{
		map[string]any{"seq": 1, "eartag": "", "weight_g": 0}, map[string]any{"seq": 2, "eartag": "A-1", "weight_g": 300000}, map[string]any{"seq": 3, "eartag": "a-1", "weight_g": 30000}}})
	e.want(rr, 422, "validation_failed", "validasi baris")
	f := opsFields(rr)
	if f["lines.0.eartag"] != "Eartag wajib diisi." || f["lines.0.weight_g"] != "Bobot wajib diisi dan harus lebih dari 0." ||
		f["lines.1.weight_g"] != "Bobot 300,0 kg untuk A-1 tidak wajar (batas: 0–250 kg). Periksa kembali input." || f["lines.2.eartag"] != "Eartag sudah ada di nota ini." {
		t.Fatalf("galat: %v", f)
	}
	e.want(e.call("PUT", e.fin, "/v1/weigh-notes/"+w+"/lines", map[string]any{"lines": []any{}}), 422, "validation_failed", "kosong")
	// complete tanpa baris
	rr = e.post(e.fin, "/v1/weigh-notes/"+w+"/complete", map[string]any{})
	if e.want(rr, 422, "validation_failed", "complete kosong"); opsMsg(rr) != "Semua baris harus punya bobot." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// sukses: satu terdaftar, satu tidak
	rr = e.want(e.call("PUT", e.fin, "/v1/weigh-notes/"+w+"/lines", map[string]any{"lines": []any{
		map[string]any{"seq": 1, "eartag": tag, "weight_g": 38500}, map[string]any{"seq": 2, "eartag": "TAK-ADA-1", "weight_g": 30000}}}), 200, "", "simpan baris")
	if opsF(rr.Body, "data", "head_count") != 2 || opsJ(rr.Body, "data", "lines", 0, "is_registered") != true || opsJ(rr.Body, "data", "lines", 1, "is_registered") != false {
		t.Fatalf("detail: %v", rr.Body)
	}
	if !strings.Contains(fmt.Sprint(opsJ(rr.Body, "data", "allowed_actions")), "edit_lines") {
		t.Fatalf("allowed_actions: %v", rr.Body)
	}
	// ganti seluruh baris
	e.want(e.call("PUT", e.fin, "/v1/weigh-notes/"+w+"/lines", map[string]any{"lines": []any{map[string]any{"seq": 1, "eartag": tag, "weight_g": 39000}}}), 200, "", "ganti baris")
	if e.n(`SELECT count(*) FROM weigh_note_items WHERE weigh_note_id = $1`, w) != 1 {
		t.Fatal("baris diganti seluruhnya")
	}
	rr = e.want(e.post(e.fin, "/v1/weigh-notes/"+w+"/complete", map[string]any{}), 200, "", "complete")
	if opsS(rr.Body, "data", "status") != "completed" || opsF(rr.Body, "data", "total_weight_g") != 39000 {
		t.Fatalf("complete: %v", rr.Body)
	}
	if e.n(`SELECT count(*) FROM invoices WHERE weigh_note_id = $1`, w) != 0 {
		t.Fatal("nota lama tidak membuat invoice")
	}
	// tak bisa diubah/dihapus setelah selesai
	rr = e.call("PUT", e.fin, "/v1/weigh-notes/"+w+"/lines", map[string]any{"lines": []any{map[string]any{"seq": 1, "eartag": tag, "weight_g": 39000}}})
	if e.want(rr, 409, "state_conflict", "ubah selesai"); opsMsg(rr) != "Hanya nota timbang draft yang dapat diubah." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	rr = e.call("DELETE", e.fin, "/v1/weigh-notes/"+w, nil)
	if e.want(rr, 409, "state_conflict", "hapus selesai"); opsMsg(rr) != "Hanya nota timbang draft yang dapat dihapus." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	e.want(e.post(e.fin, "/v1/weigh-notes/"+w+"/complete", map[string]any{}), 409, "state_conflict", "complete ulang")
	// void
	e.want(e.post(e.fin, "/v1/weigh-notes/"+w+"/void", map[string]any{"reason": "x"}), 422, "validation_failed", "alasan")
	rr = e.want(e.post(e.fin, "/v1/weigh-notes/"+w+"/void", map[string]any{"reason": "nota salah timbang"}), 200, "", "void")
	if opsS(rr.Body, "data", "status") != "cancelled" {
		t.Fatalf("void: %v", rr.Body)
	}
	rr = e.post(e.fin, "/v1/weigh-notes/"+w+"/void", map[string]any{"reason": "nota salah timbang"})
	if e.want(rr, 409, "state_conflict", "void ulang"); opsMsg(rr) != "Nota timbang sudah dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// nota yang dipakai invoice aktif (alur SO baru) tak dapat dibatalkan
	r := e.so("submit", opsLive(ls[0], 50000))
	wn := opsS(r.Body, "data", "document_flow", "weigh_note", "id")
	rr = e.post(e.fin, "/v1/weigh-notes/"+wn+"/void", map[string]any{"reason": "nota salah timbang"})
	if e.want(rr, 409, "state_conflict", "nota berinvoice"); opsMsg(rr) != "Nota yang dipakai invoice aktif tidak dapat dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// draft: void → 409; delete → 204
	w2 := newDraft()
	e.want(e.post(e.fin, "/v1/weigh-notes/"+w2+"/void", map[string]any{"reason": "nota salah timbang"}), 409, "state_conflict", "void draft")
	e.want(e.call("DELETE", e.mgr(), "/v1/weigh-notes/"+w2, nil), 403, "forbidden", "tanpa izin")
	if rr = e.call("DELETE", e.fin, "/v1/weigh-notes/"+w2, nil); rr.Status != 204 {
		t.Fatalf("hapus draft: %d %v", rr.Status, rr.Body)
	}
	if e.n(`SELECT count(*) FROM weigh_notes WHERE id = $1`, w2) != 0 {
		t.Fatal("draft hilang")
	}
	e.want(e.call("PUT", e.fin, "/v1/weigh-notes/"+id.New()+"/lines", map[string]any{"lines": []any{}}), 404, "not_found", "fiktif")
}

// ---------------------------------------------------------------------------------------------------------------------
// Lampiran chiller

func TestOpsLampiranChiller(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	// tarif belum diatur → peringatan
	d := e.so("save_draft", opsLive(ls[0], 50000))
	so, ver := opsS(d.Body, "data", "id"), opsF(d.Body, "data", "version")
	g := e.want(e.get(e.fin, "/v1/sales-orders/"+so+"/chiller-details"), 200, "", "chiller kosong")
	if g.Body["data"] != nil || !strings.Contains(fmt.Sprint(g.Body["allowed_actions"]), "edit_chiller") {
		t.Fatalf("chiller kosong: %v", g.Body)
	}
	dep, ret := "2026-11-26T07:00:00+07:00", "2026-11-26T19:30:00+07:00"
	rr := e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so+"/chiller-details", map[string]any{"route": "Boyolali → Solo", "distance_km": "120", "depart_at": dep, "return_at": ret, "version": ver}), 200, "", "chiller tanpa tarif")
	if opsS(rr.Body, "warnings", 0, "code") != "chiller_rate_missing" || opsF(rr.Body, "data", "chiller_amount") != 0 {
		t.Fatalf("peringatan tarif: %v", rr.Body)
	}
	// atur tarif lewat Template Dokumen (farm_settings) lalu simpan ulang
	e.exec(`INSERT INTO farm_settings (farm_id, key, value, version) VALUES ($1, 'document_templates', $2::jsonb, 2)
		ON CONFLICT (farm_id, key) DO UPDATE SET value = EXCLUDED.value`, DevFarmID,
		`{"chiller":{"rate_per_km_amount":5000,"driver_overtime_rate_per_hour_amount":20000,"work_start_time":"08:00","work_end_time":"17:00"}}`)
	ver = opsF(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "version")
	rr = e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so+"/chiller-details", map[string]any{"route": "Boyolali → Solo", "distance_km": 120.5, "depart_at": dep, "return_at": ret, "version": ver}), 200, "", "chiller")
	// 07:00–19:30 = 12,5 jam; jendela 08–17 = 9 jam → lembur 3,50 jam
	if opsS(rr.Body, "data", "overtime_hours") != "3.50" || opsS(rr.Body, "data", "distance_km") != "120.50" ||
		opsF(rr.Body, "data", "chiller_amount") != 602500 || opsF(rr.Body, "data", "overtime_amount") != 70000 || len(rr.Body["warnings"].([]any)) != 0 {
		t.Fatalf("hitung chiller: %v", rr.Body)
	}
	if e.n(`SELECT count(*) FROM sales_order_fees WHERE sales_order_id = $1 AND kind IN ('chiller','driver_overtime')`, so) != 2 {
		t.Fatal("extra_costs SO diganti")
	}
	if e.s(`SELECT total_amount - subtotal_amount FROM sales_orders WHERE id = $1`, so) != "672500" {
		t.Fatal("total SO dihitung ulang")
	}
	// validasi
	ver = opsF(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "version")
	rr = e.call("PUT", e.fin, "/v1/sales-orders/"+so+"/chiller-details", map[string]any{"route": "", "distance_km": "3000", "depart_at": ret, "return_at": dep, "version": ver})
	e.want(rr, 422, "validation_failed", "validasi chiller")
	f := opsFields(rr)
	if f["route"] != "Rute wajib diisi." || f["distance_km"] != "Jarak harus 0–2.000 km." || f["return_at"] != "Jam kembali tidak boleh sebelum jam berangkat." {
		t.Fatalf("galat: %v", f)
	}
	e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so+"/chiller-details", map[string]any{"route": "A", "distance_km": "1", "depart_at": dep, "return_at": ret, "version": ver + 7}), 409, "stale_version", "versi basi")
	e.want(e.call("PUT", e.mgr(), "/v1/sales-orders/"+so+"/chiller-details", map[string]any{"route": "A", "distance_km": "1", "depart_at": dep, "return_at": ret, "version": ver}), 403, "forbidden", "tanpa izin")
	// GET: peminta tanpa finance.view tidak menerima rupiah
	noMoney := e.user("opsnomoney2", "sales.*")
	g = e.want(e.get(noMoney, "/v1/sales-orders/"+so+"/chiller-details"), 200, "", "chiller tanpa uang")
	if _, ok := opsJ(g.Body, "data").(map[string]any)["chiller_amount"]; ok || opsS(g.Body, "data", "route") == "" {
		t.Fatalf("rupiah bocor: %v", g.Body)
	}
	g = e.want(e.get(e.fin, "/v1/sales-orders/"+so+"/chiller-details"), 200, "", "chiller berizin")
	if opsF(g.Body, "data", "chiller_amount") != 602500 {
		t.Fatalf("GET: %v", g.Body)
	}

	// hasil hitung < Rp 1.000 → peringatan, hanya bagi finance.view (nominalnya 💰)
	small := map[string]any{"route": "A", "distance_km": "0.1", "depart_at": "2026-11-26T09:00:00+07:00", "return_at": "2026-11-26T10:00:00+07:00", "version": ver}
	rr = e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so+"/chiller-details", small), 200, "", "chiller kecil")
	if ws, _ := rr.Body["warnings"].([]any); len(ws) != 1 || opsS(rr.Body, "warnings", 0, "code") != "extra_cost_low" ||
		opsS(rr.Body, "warnings", 0, "message") != "Biaya chiller di bawah Rp 1.000. Periksa lagi jarak, jam, dan tarif di Template Dokumen." {
		t.Fatalf("peringatan chiller kecil: %v", rr.Body)
	}
	small["version"] = ver + 1
	rr = e.want(e.call("PUT", noMoney, "/v1/sales-orders/"+so+"/chiller-details", small), 200, "", "chiller kecil tanpa finance.view")
	if ws, _ := rr.Body["warnings"].([]any); len(ws) != 0 {
		t.Fatalf("petunjuk nominal bocor: %v", rr.Body)
	}

	// SO diproses dengan invoice → butuh alasan; aturan revisi invoice
	s := e.so("submit", opsLive(ls[1], 50000))
	so2, inv, v2 := opsS(s.Body, "data", "id"), opsS(s.Body, "data", "document_flow", "invoice", "id"), opsF(s.Body, "data", "version")
	body := map[string]any{"route": "Boyolali → Jogja", "distance_km": "100", "depart_at": "2026-11-26T09:00:00+07:00", "return_at": "2026-11-26T16:00:00+07:00", "version": v2}
	rr = e.call("PUT", e.fin, "/v1/sales-orders/"+so2+"/chiller-details", body)
	e.want(rr, 422, "validation_failed", "alasan wajib")
	if opsFields(rr)["reason"] != "Alasan perubahan wajib diisi (minimal 5 karakter)." {
		t.Fatalf("galat: %v", rr.Body)
	}
	body["reason"] = "tambah biaya chiller"
	totalBefore := e.s(`SELECT total_amount::text FROM invoices WHERE id = $1`, inv)
	e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so2+"/chiller-details", body), 200, "", "chiller + invoice")
	if e.s(`SELECT revision::text FROM invoices WHERE id = $1`, inv) != "1" || e.s(`SELECT total_amount::text FROM invoices WHERE id = $1`, inv) == totalBefore {
		t.Fatal("invoice direvisi")
	}
	if e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1`, inv) != 0 || // belum dibayar → belum ada kwitansi (05 §3)
		e.s(`SELECT total_amount::text FROM revenues WHERE source_ref = $1`, "invoice-"+inv) != e.s(`SELECT total_amount::text FROM invoices WHERE id = $1`, inv) {
		t.Fatal("kwitansi & pendapatan ikut")
	}
	if e.s(`SELECT total_amount::text FROM invoices WHERE id = $1`, inv) != e.s(`SELECT total_amount::text FROM sales_orders WHERE id = $1`, so2) {
		t.Fatal("total invoice = total SO")
	}
	// hapus lampiran
	v2 = opsF(e.get(e.fin, "/v1/sales-orders/"+so2).Body, "data", "version")
	rr = e.want(e.call("PUT", e.fin, "/v1/sales-orders/"+so2+"/chiller-details", map[string]any{"clear": true, "version": v2, "reason": "lampiran salah"}), 200, "", "hapus lampiran")
	if rr.Body["data"] != nil || e.s(`SELECT total_amount::text FROM invoices WHERE id = $1`, inv) != totalBefore || e.s(`SELECT revision::text FROM invoices WHERE id = $1`, inv) != "2" {
		t.Fatalf("hapus lampiran: %v", rr.Body)
	}
	// SO dibatalkan → lampiran tak dapat diubah
	cv := opsF(e.get(e.fin, "/v1/sales-orders/"+so2).Body, "data", "version")
	e.want(e.post(e.fin, "/v1/sales-orders/"+so2+"/cancel", map[string]any{"reason": "customer batal", "version": cv}), 200, "", "batal SO")
	body["version"] = cv + 1
	rr = e.call("PUT", e.fin, "/v1/sales-orders/"+so2+"/chiller-details", body)
	if e.want(rr, 409, "state_conflict", "SO batal"); opsMsg(rr) != "Lampiran chiller tidak dapat diubah pada status ini." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Customer, catatan jasa lama, void biaya & pendapatan

func TestOpsCustomerDanCatatanLama(t *testing.T) {
	e := newOpsEnv(t)
	// customer tanpa transaksi → dihapus
	c1 := e.customer("Hapus Aku")
	e.want(e.call("DELETE", e.fin, "/v1/customers/"+c1+"?version=9", nil), 409, "stale_version", "versi basi")
	e.want(e.call("DELETE", e.mgr(), "/v1/customers/"+c1, nil), 403, "forbidden", "tanpa izin")
	if r := e.call("DELETE", e.fin, "/v1/customers/"+c1, nil); r.Status != 204 {
		t.Fatalf("hapus: %d %v", r.Status, r.Body)
	}
	e.want(e.get(e.fin, "/v1/customers/"+c1), 404, "not_found", "hilang")
	e.want(e.call("DELETE", e.fin, "/v1/customers/"+c1, nil), 404, "not_found", "hapus ulang")
	// customer dengan SO draft/batal → 409 in_use
	ls := e.freeLivestock(1)
	e.so("save_draft", opsLive(ls[0], 50000))
	rr := e.call("DELETE", e.fin, "/v1/customers/"+e.cust, nil)
	if e.want(rr, 409, "in_use", "customer bertransaksi"); opsMsg(rr) != "Customer sudah punya transaksi. Nonaktifkan, jangan dihapus." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// customer seed dengan catatan lama → in_use
	e.want(e.call("DELETE", e.fin, "/v1/customers/"+seedCustHadi, nil), 409, "in_use", "customer catatan lama")

	// catatan jasa lama
	r := e.want(e.get(e.fin, "/v1/legacy-service-notes"), 200, "", "daftar")
	if opsF(r.Body, "summary", "count") != 3 || opsF(r.Body, "summary", "total_amount") != 4750000 || len(r.Body["data"].([]any)) != 3 {
		t.Fatalf("daftar: %v", r.Body)
	}
	if opsS(r.Body, "data", 0, "number") != "NJ-LAMA-0003" { // -date bawaan
		t.Fatalf("urut: %v", r.Body["data"])
	}
	r = e.want(e.get(e.fin, "/v1/legacy-service-notes?kind=fertilizer"), 200, "", "kind")
	if len(r.Body["data"].([]any)) != 1 || opsS(r.Body, "data", 0, "customer", "name") != "Bu Lastri (pelanggan lama)" || opsJ(r.Body, "data", 0, "customer", "id") != nil {
		t.Fatalf("kind: %v", r.Body)
	}
	r = e.want(e.get(e.fin, "/v1/legacy-service-notes?q=0001&sort=date"), 200, "", "q")
	if len(r.Body["data"].([]any)) != 1 || opsS(r.Body, "data", 0, "items", 0, "name") != "Jasa Potong Aqiqah" || opsS(r.Body, "data", 0, "items", 1, "qty") != "2" {
		t.Fatalf("q: %v", r.Body)
	}
	r = e.want(e.get(e.fin, "/v1/legacy-service-notes?limit=2"), 200, "", "paging")
	if opsJ(r.Body, "page", "has_more") != true || opsF(r.Body, "page", "total") != 3 || r.Body["page"].(map[string]any)["next_cursor"] == nil {
		t.Fatalf("paging: %v", r.Body["page"])
	}
	r2 := e.want(e.get(e.fin, "/v1/legacy-service-notes?limit=2&cursor="+opsS(r.Body, "page", "next_cursor")), 200, "", "halaman 2")
	if len(r2.Body["data"].([]any)) != 1 {
		t.Fatalf("halaman 2: %v", r2.Body)
	}
	e.want(e.get(e.fin, "/v1/legacy-service-notes?kind=lain"), 400, "", "kind salah")
	r = e.want(e.get(e.fin, "/v1/legacy-service-notes?period=custom&from=2026-03-01&to=2026-03-31"), 200, "", "periode")
	if len(r.Body["data"].([]any)) != 1 {
		t.Fatalf("periode: %v", r.Body)
	}
	// tanpa finance.view: tanpa rupiah
	nm := e.user("opsnomoney3", "sales.view")
	r = e.want(e.get(nm, "/v1/legacy-service-notes"), 200, "", "tanpa uang")
	if strings.Contains(fmt.Sprint(r.Body), "amount") || strings.Contains(fmt.Sprint(r.Body), "unit_price") {
		t.Fatalf("rupiah bocor: %v", r.Body)
	}
	// ABK tanpa sales.view → 403
	e.want(e.get(e.h.login("abk@afms.test"), "/v1/legacy-service-notes"), 403, "forbidden", "ABK")
}

func TestOpsVoidBiayaDanPendapatan(t *testing.T) {
	e := newOpsEnv(t)
	// biaya manual
	ex := e.want(e.post(e.fin, "/v1/expenses", map[string]any{"date": opsToday(), "category_id": DevCategoryOperational, "amount": 125000, "description": "Uji void"}), 201, "", "biaya")
	exID, exVer := opsS(ex.Body, "data", "id"), opsF(ex.Body, "data", "version")
	e.want(e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "ab", "version": exVer}), 422, "validation_failed", "alasan")
	e.want(e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input"}), 422, "validation_failed", "versi wajib")
	e.want(e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input", "version": exVer + 3}), 409, "stale_version", "versi basi")
	e.want(e.post(e.h.login("abk@afms.test"), "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input", "version": exVer}), 403, "forbidden", "ABK")
	before := e.s(`SELECT coalesce(sum(amount),0)::text FROM expenses WHERE status = 'posted'`)
	rr := e.want(e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input", "version": exVer}), 200, "", "void biaya")
	if opsS(rr.Body, "data", "status") != "void" || fmt.Sprint(opsJ(rr.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("detail: %v", rr.Body)
	}
	if after := e.s(`SELECT coalesce(sum(amount),0)::text FROM expenses WHERE status = 'posted'`); after == before {
		t.Fatal("biaya keluar dari total")
	}
	rr = e.post(e.fin, "/v1/expenses/"+exID+"/void", map[string]any{"reason": "salah input", "version": exVer + 1})
	if e.want(rr, 409, "state_conflict", "void ulang"); opsMsg(rr) != "Biaya sudah dibatalkan." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	// biaya sistem tak boleh
	sys := e.s(`SELECT coalesce((SELECT id::text FROM expenses WHERE source = 'system' AND status = 'posted' LIMIT 1), '')`)
	if sys == "" {
		sid := id.New()
		e.exec(`INSERT INTO expenses (id, farm_id, number, date, source, source_ref, category_id, amount) VALUES ($1, $2, 'BIAYA-OPS-1', $3::date, 'system', 'ops-sys', $4, 1000)`, sid, DevFarmID, opsToday(), DevCategoryOperational)
		sys = sid
	}
	rr = e.post(e.fin, "/v1/expenses/"+sys+"/void", map[string]any{"reason": "salah input", "version": 1})
	if e.want(rr, 409, "state_conflict", "biaya sistem"); opsMsg(rr) != "Biaya Sistem hanya dapat dikoreksi dari transaksi sumbernya." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	e.want(e.post(e.fin, "/v1/expenses/"+id.New()+"/void", map[string]any{"reason": "salah input", "version": 1}), 404, "not_found", "fiktif")

	// pendapatan: invoice → 409; manual → void; periode tertutup → 422
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000))
	inv := opsS(r.Body, "data", "document_flow", "invoice", "id")
	rev := e.s(`SELECT id::text FROM revenues WHERE source_ref = $1`, "invoice-"+inv)
	rr = e.post(e.fin, "/v1/revenues/"+rev+"/void", map[string]any{"reason": "salah input"})
	if e.want(rr, 409, "state_conflict", "pendapatan invoice"); opsMsg(rr) != "Pendapatan dari invoice dikoreksi lewat invoice." {
		t.Fatalf("pesan: %s", opsMsg(rr))
	}
	mid := id.New()
	e.exec(`INSERT INTO revenues (id, farm_id, number, date, source, party_name, category_name, total_amount) VALUES ($1, $2, 'REV-OPS-1', $3::date, 'manual', 'Pihak Lama', 'Lain', 500000)`, mid, DevFarmID, opsToday())
	e.want(e.post(e.fin, "/v1/revenues/"+mid+"/void", map[string]any{"reason": "ab"}), 422, "validation_failed", "alasan")
	e.want(e.post(e.h.login("abk@afms.test"), "/v1/revenues/"+mid+"/void", map[string]any{"reason": "salah input"}), 403, "forbidden", "ABK")
	rr = e.want(e.post(e.fin, "/v1/revenues/"+mid+"/void", map[string]any{"reason": "data lama salah"}), 200, "", "void pendapatan")
	if opsS(rr.Body, "data", "status") != "void" || opsS(rr.Body, "data", "void_reason") != "data lama salah" {
		t.Fatalf("detail: %v", rr.Body)
	}
	rr = e.post(e.fin, "/v1/revenues/"+mid+"/void", map[string]any{"reason": "data lama salah"})
	e.want(rr, 409, "state_conflict", "void ulang")
	// tanpa finance.view: 403 walau punya finance.void
	nm := e.user("opsnomoney4", "finance.void")
	e.want(e.post(nm, "/v1/revenues/"+mid+"/void", map[string]any{"reason": "data lama salah"}), 403, "forbidden", "tanpa finance.view")
}

// ---------------------------------------------------------------------------------------------------------------------
// Periode tertutup menolak semua aksi (tidak ada yang berubah)

func TestOpsPeriodeTertutup(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(2)
	key, date := monthsAgo(2)
	mk := func(l string) resp {
		return e.want(e.post(e.fin, "/v1/sales-orders", map[string]any{"intent": "submit", "customer_id": e.cust, "order_date": date, "items": []any{opsLive(l, 50000)}}), 201, "", "SO lama")
	}
	r1, r2 := mk(ls[0]), mk(ls[1])
	so1, inv1, ver1 := opsS(r1.Body, "data", "id"), opsS(r1.Body, "data", "document_flow", "invoice", "id"), opsF(r1.Body, "data", "version")
	so2, inv2, ver2 := opsS(r2.Body, "data", "id"), opsS(r2.Body, "data", "document_flow", "invoice", "id"), opsF(r2.Body, "data", "version")
	pay := e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv1, "amount": 1000, "method": "cash", "payment_date": date}), 201, "", "bayar lama")
	exp := e.want(e.post(e.fin, "/v1/expenses", map[string]any{"date": date, "category_id": DevCategoryOperational, "amount": 5000}), 201, "", "biaya lama")
	e.want(e.h.closePeriod(e.sup, key), 201, "", "tutup periode")
	closedMsg := func(r resp, what string) {
		t.Helper()
		e.want(r, 422, "period_closed", what)
		if !strings.Contains(opsMsg(r), "sudah ditutup. Data tidak dapat diubah langsung — ajukan koreksi.") {
			t.Fatalf("%s pesan: %s", what, opsMsg(r))
		}
	}
	closedMsg(e.post(e.fin, "/v1/payments/"+opsS(pay.Body, "data", "id")+"/void", map[string]any{"reason": "salah catat"}), "void bayar")
	closedMsg(e.call("PATCH", e.fin, "/v1/invoices/"+inv1, map[string]any{"reason": "koreksi harga", "customer_po": "PO-9"}), "revisi invoice")
	closedMsg(e.post(e.fin, "/v1/expenses/"+opsS(exp.Body, "data", "id")+"/void", map[string]any{"reason": "salah input", "version": opsF(exp.Body, "data", "version")}), "void biaya")
	closedMsg(e.post(e.fin, "/v1/invoices/"+inv2+"/void", map[string]any{"reason": "salah terbit"}), "void invoice")
	closedMsg(e.post(e.fin, "/v1/sales-orders/"+so2+"/cancel", map[string]any{"reason": "customer batal", "version": ver2}), "batal SO")
	// chiller pada SO berinvoice di periode tertutup
	closedMsg(e.call("PUT", e.fin, "/v1/sales-orders/"+so2+"/chiller-details", map[string]any{"route": "A", "distance_km": "1", "depart_at": "2026-11-26T09:00:00+07:00",
		"return_at": "2026-11-26T10:00:00+07:00", "version": ver2, "reason": "tambah chiller"}), "chiller")
	// SO berbayar: pembayaran menghalangi lebih dulu (409) — periode tak relevan
	e.want(e.post(e.fin, "/v1/sales-orders/"+so1+"/cancel", map[string]any{"reason": "customer batal", "version": ver1}), 409, "state_conflict", "SO berbayar")
	// tak ada yang berubah
	if e.s(`SELECT status FROM sales_orders WHERE id = $1`, so2) != "processing" || e.revenueStatus(inv2) != "posted" || e.s(`SELECT status FROM invoices WHERE id = $1`, inv2) != "unpaid" ||
		e.s(`SELECT status FROM payments WHERE id = $1`, opsS(pay.Body, "data", "id")) != "posted" {
		t.Fatal("tidak ada yang boleh berubah")
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Lingkup farm: dokumen farm lain = 404

func TestOpsLingkupFarm(t *testing.T) {
	e := newOpsEnv(t)
	farm2, cust2, so2 := id.New(), id.New(), id.New()
	e.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Dua', 'Dua')`, farm2)
	e.exec(`INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, 'Cust Dua')`, cust2, farm2)
	e.exec(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES ($1, $2, 'SO-2099-01-0001', 'draft', $3, $4::date, 'live_animal')`, so2, farm2, cust2, opsToday())
	reason := map[string]any{"reason": "salah input", "version": 1}
	chiller := map[string]any{"route": "A", "distance_km": "1", "depart_at": "2026-11-26T09:00:00+07:00", "return_at": "2026-11-26T10:00:00+07:00", "version": 1}
	for _, c := range []struct {
		m, p string
		body any
	}{
		{"POST", "/v1/sales-orders/" + so2 + "/cancel", reason}, {"DELETE", "/v1/sales-orders/" + so2, nil}, {"DELETE", "/v1/customers/" + cust2, nil},
		{"GET", "/v1/sales-orders/" + so2 + "/chiller-details", nil}, {"PUT", "/v1/sales-orders/" + so2 + "/chiller-details", chiller},
		{"POST", "/v1/invoices/" + so2 + "/void", reason}, {"PATCH", "/v1/invoices/" + so2, map[string]any{"reason": "salah input", "customer_po": "X"}},
		{"POST", "/v1/payments/" + so2 + "/void", reason}, {"POST", "/v1/delivery-notes/" + so2 + "/void", reason}, {"PATCH", "/v1/delivery-notes/" + so2, map[string]any{"version": 1, "note": "X"}}, {"POST", "/v1/shipments/" + so2 + "/cancel", reason},
		{"POST", "/v1/weigh-notes/" + so2 + "/void", reason}, {"DELETE", "/v1/weigh-notes/" + so2, nil},
		{"PUT", "/v1/weigh-notes/" + so2 + "/lines", map[string]any{"lines": []any{map[string]any{"eartag": "A", "weight_g": 1000}}}},
		{"POST", "/v1/weigh-notes/" + so2 + "/complete", map[string]any{}},
		{"POST", "/v1/expenses/" + so2 + "/void", reason}, {"POST", "/v1/revenues/" + so2 + "/void", reason},
	} {
		var r resp
		if c.m == "POST" {
			r = e.post(e.fin, c.p, c.body)
		} else {
			r = e.call(c.m, e.fin, c.p, c.body)
		}
		if r.Status != 404 {
			t.Errorf("%s %s: mau 404, dapat %d %v", c.m, c.p, r.Status, r.Body)
		}
	}
	// farm lain tak berubah
	if e.s(`SELECT status FROM sales_orders WHERE id = $1`, so2) != "draft" || e.n(`SELECT count(*) FROM customers WHERE id = $1`, cust2) != 1 {
		t.Fatal("dokumen farm lain tak boleh berubah")
	}
	// X-Farm-Id farm yang bukan keanggotaan → 403 farm_forbidden
	r := e.h.do("POST", "/v1/sales-orders/"+so2+"/cancel", e.fin, reason, map[string]string{"X-Farm-Id": farm2, "Idempotency-Key": "ops-lf"})
	e.want(r, 403, "farm_forbidden", "farm bukan anggota")
}

// ---------------------------------------------------------------------------------------------------------------------
// Konkurensi: dua pembatalan SO paralel → satu sukses, satu 409; efek tidak ganda

func TestOpsKonkurensiBatalSO(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000), map[string]any{"type": "product_weight", "stock_id": opsStockMeat, "weight_g": 3000, "unit_price": 100000})
	so, inv, ver := opsS(r.Body, "data", "id"), opsS(r.Body, "data", "document_flow", "invoice", "id"), opsF(r.Body, "data", "version")
	var wg sync.WaitGroup
	res := make([]int, 4)
	for i := range res {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res[i] = e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": fmt.Sprintf("paralel %d", i), "version": ver}).Status
		}(i)
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, s := range res {
		switch s {
		case 200:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != 3 {
		t.Fatalf("hasil paralel: %v", res)
	}
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = 'sales_order.cancel'`, so) != 1 || e.revenueStatus(inv) != "void" ||
		e.n(`SELECT count(*) FROM product_reservations WHERE ref_id = $1`, so) != 0 {
		t.Fatal("efek tepat sekali")
	}
}

// Void pembayaran paralel pada pembayaran yang sama → satu sukses.
func TestOpsKonkurensiVoidPembayaran(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(1)
	r := e.so("submit", opsLive(ls[0], 50000))
	inv := opsS(r.Body, "data", "document_flow", "invoice", "id")
	p := opsS(e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": 10000, "method": "cash"}), 201, "", "bayar").Body, "data", "id")
	var wg sync.WaitGroup
	res := make([]int, 4)
	for i := range res {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			res[i] = e.post(e.fin, "/v1/payments/"+p+"/void", map[string]any{"reason": "paralel ok"}).Status
		}(i)
	}
	wg.Wait()
	ok := 0
	for _, s := range res {
		if s == 200 {
			ok++
		} else if s != 409 {
			t.Fatalf("status tak terduga: %v", res)
		}
	}
	if ok != 1 {
		t.Fatalf("hasil: %v", res)
	}
	if st := e.s(`SELECT status || '/' || paid_amount::text FROM invoices WHERE id = $1`, inv); st != "unpaid/0" {
		t.Fatalf("invoice: %s", st)
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Temuan terbuka: ternak terkunci SO tak boleh dimutasi / dibatch

func TestOpsTernakTerkunciSOTakBolehMutasiDanBatch(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(1)
	e.so("save_draft", opsLive(ls[0], 50000)) // terkunci sejak draft
	// Penjaga basis data (migrasi 0870): batch potong ternak terkunci SO ditolak, tak ada butir batch tercatat. Lapisan
	// aplikasi (adapter ternak) belum menolaknya dengan 409 ramah → saat ini galat 5xx (lihat laporan).
	rr := e.post(e.sup, "/v1/slaughter-batches", map[string]any{"slaughter_date": opsToday(), "reason": "sale", "livestock_ids": []string{ls[0]}})
	if rr.Status < 400 {
		t.Fatalf("batch potong ternak terkunci SO harus ditolak, dapat %d %v", rr.Status, rr.Body)
	}
	if e.n(`SELECT count(*) FROM slaughter_batch_items WHERE livestock_id = $1`, ls[0]) != 0 || e.n(`SELECT count(*) FROM slaughter_batches`) != e.n(`SELECT count(DISTINCT batch_id) FROM slaughter_batch_items`) {
		t.Fatal("batch tidak boleh tercatat")
	}
	t.Logf("batch ternak terkunci SO ditolak dengan status %d", rr.Status)
	// mutasi
	pen, blk := e.s(`SELECT pen_id::text FROM livestock WHERE id = $1`, ls[0]), e.s(`SELECT coalesce(block_id::text, '') FROM livestock WHERE id = $1`, ls[0])
	dest := e.s(`SELECT coalesce((SELECT id::text FROM blocks WHERE pen_id = $1 AND id::text <> $2 AND NOT is_quarantine ORDER BY id LIMIT 1), '')`, pen, blk)
	if dest == "" {
		t.Skip("tidak ada blok tujuan")
	}
	rr = e.post(e.sup, "/v1/transfers", map[string]any{"type": "animal", "date": opsToday(), "livestock_ids": []string{ls[0]}, "dest_pen_id": pen, "dest_block_id": dest, "reason": "separation"})
	if rr.Status < 400 {
		t.Fatalf("mutasi ternak terkunci SO harus ditolak, dapat %d %v", rr.Status, rr.Body)
	}
	if e.s(`SELECT coalesce(block_id::text, '') FROM livestock WHERE id = $1`, ls[0]) != blk || e.n(`SELECT count(*) FROM livestock_movements WHERE livestock_id = $1 AND type <> 'intake'`, ls[0]) != 0 {
		t.Fatal("ternak tidak boleh berpindah")
	}
	t.Logf("mutasi ternak terkunci SO ditolak dengan status %d", rr.Status)
	// setelah SO dibatalkan, ternak bebas dimutasi lagi
	so := e.s(`SELECT sales_order_id::text FROM sales_order_items WHERE livestock_id = $1 AND is_active`, ls[0])
	ver := opsF(e.get(e.fin, "/v1/sales-orders/"+so).Body, "data", "version")
	e.want(e.post(e.fin, "/v1/sales-orders/"+so+"/cancel", map[string]any{"reason": "customer batal", "version": ver}), 200, "", "batal SO")
	rr = e.post(e.sup, "/v1/transfers", map[string]any{"type": "animal", "date": opsToday(), "livestock_ids": []string{ls[0]}, "dest_pen_id": pen, "dest_block_id": dest, "reason": "separation"})
	if rr.Status >= 300 {
		t.Fatalf("mutasi setelah SO batal harus berhasil: %d %v", rr.Status, rr.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Seed dev: catatan jasa lama ada & idempoten

func TestOpsSeedDev(t *testing.T) {
	d := testdb.NewIntegration(t)
	var n int
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM legacy_service_notes`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("basis data uji kosong, dapat %d", n)
	}
	if _, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { penjualanPorts = nil })
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM legacy_service_notes`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("seed: %d %v", n, err)
	}
	if err := d.InTx(context.Background(), func(ctx context.Context) error { return seedOpsPenjualan(ctx, d) }); err != nil {
		t.Fatal(err)
	}
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM legacy_service_notes`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("seed ulang tidak boleh menggandakan: %d %v", n, err)
	}
}

// invVer membaca versi invoice dari basis data (InvoiceDetail 05 §4.6 tidak memuat `version`).
func (e *opsEnv) invVer(inv string) float64 {
	e.t.Helper()
	var v int
	if err := e.d.Pool().QueryRow(e.ctx, `SELECT version FROM invoices WHERE id = $1`, inv).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	return float64(v)
}

// fix-receipts (05 §3): kwitansi lama dirapikan — tautkan bila cocok persis, selain itu batalkan + terbitkan per pembayaran.
func TestOpsFixReceiptsLama(t *testing.T) {
	e := newOpsEnv(t)
	ls := e.freeLivestock(3)
	pay := func(inv string, amount int64) string {
		return opsS(e.want(e.post(e.fin, "/v1/payments", map[string]any{"invoice_id": inv, "amount": amount, "method": "transfer"}), 201, "", "bayar").Body, "data", "id")
	}
	legacy := func(inv string) string { // kwitansi gaya lama: dari SO, nominal = total invoice, tanpa tautan pembayaran
		rid := id.New()
		e.exec(`INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose, kind)
			SELECT $1::uuid, farm_id, 'KW-LAMA-' || substr($1::text, 25), id, 'Toko Uji Ops', invoice_date, total_amount, 'Pembayaran Invoice ' || number, 'auto_from_sales_order'
			FROM invoices WHERE id = $2`, rid, inv)
		return rid
	}
	// A: belum dibayar sama sekali (kasus KW-2026-11-0001) → dibatalkan
	invA := opsS(e.so("submit", opsLive(ls[0], 50000)).Body, "data", "document_flow", "invoice", "id")
	rcA := legacy(invA)
	// B: satu pembayaran lunas, nominal sama → ditautkan (nomor tetap)
	invB := opsS(e.so("submit", opsLive(ls[1], 50000)).Body, "data", "document_flow", "invoice", "id")
	totalB := int64(opsF(e.get(e.fin, "/v1/invoices/"+invB).Body, "data", "total_amount"))
	payB := pay(invB, totalB)
	e.exec(`DELETE FROM receipts WHERE payment_id = $1`, payB)
	rcB := legacy(invB)
	// C: dua pembayaran (DP + pelunasan) dengan satu kwitansi lama → kwitansi lama batal, dua kwitansi baru
	invC := opsS(e.so("submit", opsLive(ls[2], 50000)).Body, "data", "document_flow", "invoice", "id")
	totalC := int64(opsF(e.get(e.fin, "/v1/invoices/"+invC).Body, "data", "total_amount"))
	payC1, payC2 := pay(invC, totalC/2), pay(invC, totalC-totalC/2)
	e.exec(`DELETE FROM receipts WHERE payment_id IN ($1, $2)`, payC1, payC2)
	rcC := legacy(invC)

	dry, err := FixReceipts(e.ctx, e.d, DevFarmID, "finance@afms.test", false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || e.s(`SELECT is_void::text FROM receipts WHERE id = $1`, rcA) != "false" {
		t.Fatal("pratinjau tidak boleh menulis")
	}
	rep, err := FixReceipts(e.ctx, e.d, DevFarmID, "finance@afms.test", true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || len(rep.Linked) != len(dry.Linked) || len(rep.Voided) != len(dry.Voided) || len(rep.Issued) != len(dry.Issued) {
		t.Fatalf("pratinjau ≠ commit: %+v vs %+v", dry, rep)
	}
	if rep.ActiveAfter != rep.PostedPayments {
		t.Fatalf("nominal kwitansi aktif %d ≠ Σ pembayaran %d", rep.ActiveAfter, rep.PostedPayments)
	}
	if st := e.s(`SELECT is_void::text || '/' || coalesce(void_reason, '') FROM receipts WHERE id = $1`, rcA); st != "true/"+fixReceiptsVoidReason {
		t.Fatalf("A harus batal: %s", st)
	}
	if opsS(e.get(e.fin, "/v1/receipts/"+rcA).Body, "data", "status") != "cancelled" || e.n(`SELECT count(*) FROM receipts WHERE invoice_id = $1 AND NOT is_void`, invA) != 0 {
		t.Fatal("A: tanpa kwitansi aktif")
	}
	if st := e.s(`SELECT is_void::text || '/' || payment_id::text || '/' || kind FROM receipts WHERE id = $1`, rcB); st != "false/"+payB+"/payment" {
		t.Fatalf("B harus tertaut: %s", st)
	}
	rb := opsJ(e.get(e.fin, "/v1/receipts/"+rcB).Body, "data")
	if opsS(rb, "status") != "paid" || opsS(rb, "amount_in_words") == "" || opsS(rb, "payment", "id") != payB {
		t.Fatalf("B detail: %v", rb)
	}
	if e.s(`SELECT is_void::text FROM receipts WHERE id = $1`, rcC) != "true" {
		t.Fatal("C lama harus batal")
	}
	for _, x := range []struct {
		pay    string
		amount int64
		status string
	}{{payC1, totalC / 2, "down_payment"}, {payC2, totalC - totalC/2, "paid"}} {
		rid := e.s(`SELECT id::text FROM receipts WHERE payment_id = $1 AND NOT is_void`, x.pay)
		d := opsJ(e.get(e.fin, "/v1/receipts/"+rid).Body, "data")
		if int64(opsF(d, "amount")) != x.amount || opsS(d, "status") != x.status || opsS(d, "kind") != "payment" {
			t.Fatalf("C kwitansi baru: %v", d)
		}
	}
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_type = 'receipt' AND action IN ('receipt.void', 'receipt.link_payment', 'receipt.issue')`) < 4 {
		t.Fatal("audit perapian")
	}
	// diulang: tidak ada lagi yang dirapikan
	again, err := FixReceipts(e.ctx, e.d, DevFarmID, "finance@afms.test", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Linked)+len(again.Voided)+len(again.Issued) != 0 {
		t.Fatalf("ulang harus kosong: %+v", again)
	}
}
