package app

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/dokumen"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

// Uji modul dokumen (awalan dk): PDF dokumen penjualan/slip gaji + cetak label. Skema produksi utuh (NewIntegration).

type dkCounter struct{ n atomic.Int64 }

func (c *dkCounter) Bump(context.Context, string, string) error { c.n.Add(1); return nil }

type dkEnv struct {
	h                                          *harness
	counter                                    *dkCounter
	invoice, wnote, wnoteDraft, receipt, dnote string
	payslip, payDraft                          string
	pen, blockA, blockB                        string
	livestock, carcass, stock                  string
	otherInvoice                               string
}

var dkKey atomic.Int64

func dkPost(h *harness, tok, path string, body any) resp {
	return h.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("dk-%d-%d", time.Now().UnixNano(), dkKey.Add(1))})
}

func dkAt(v any, path ...any) any {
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
func dkStr(v any, path ...any) string  { s, _ := dkAt(v, path...).(string); return s }
func dkNum(v any, path ...any) float64 { n, _ := dkAt(v, path...).(float64); return n }

func dkWant(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %q, dapat %d %q: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

func dkFields(r resp) map[string]string {
	out := map[string]string{}
	fs, _ := dkAt(r.Body, "error", "fields").([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["code"].(string) + "|" + m["message"].(string)
	}
	return out
}

func dkAccount(h *harness, email string, perms ...string) string {
	h.t.Helper()
	ctx := context.Background()
	pool := h.app.DB.Pool()
	var roleID string
	if err := pool.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true) RETURNING id`, id.New(), "dk-"+email).Scan(&roleID); err != nil {
		h.t.Fatal(err)
	}
	for _, p := range perms {
		if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, roleID, p); err != nil {
			h.t.Fatal(err)
		}
	}
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		h.t.Fatal(err)
	}
	uid := id.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, "Pengguna "+email, email, hash); err != nil {
		h.t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID); err != nil {
		h.t.Fatal(err)
	}
	return h.login(email)
}

func dkEnvNew(t *testing.T) *dkEnv {
	t.Helper()
	t.Setenv("AFMS_UPLOAD_DIR", t.TempDir())
	ctr := &dkCounter{}
	DokumenReceiptPrints = ctr
	t.Cleanup(func() { DokumenReceiptPrints = nil })
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, app: a}
	e := &dkEnv{h: h, counter: ctr}
	ctx := context.Background()
	pool := d.Pool()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("fixture: %v\n%s", err, sql)
		}
	}
	var uid string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'finance@afms.test'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	// Penjualan.
	cust := id.New()
	exec(`INSERT INTO customers (id, farm_id, name, address, phone) VALUES ($1, $2, 'PT Berkah Sentosa', 'Jl. Merdeka 1, Solo', '081200000000')`, cust, DevFarmID)
	e.invoice = id.New()
	exec(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, extra_cost_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-2026-11-0019', 'unpaid', $3, '2026-11-13', '2026-11-27', 3500000, 350000, 3850000, 0, 'Tiga juta delapan ratus lima puluh ribu rupiah', 'live_animal')`, e.invoice, DevFarmID, cust)
	for i, it := range []struct {
		title string
		qty   string
		price int64
		sub   int64
	}{{"Domba Garut 38,5 kg", "1", 2000000, 2000000}, {"Domba Ekor Tipis", "2", 750000, 1500000}} {
		exec(`INSERT INTO invoice_items (id, farm_id, invoice_id, seq, item_type, title, qty, unit, price_unit, unit_price, subtotal_amount)
			VALUES ($1, $2, $3, $4, 'livestock', $5, $6::numeric, 'ekor', 'per_head', $7, $8)`, id.New(), DevFarmID, e.invoice, i+1, it.title, it.qty, it.price, it.sub)
	}
	for _, f := range []struct {
		kind, note string
		amount     int64
	}{{"other", "vhs", 100000}, {"driver_overtime", "", 60000}, {"driver", "", 40000}, {"shipping", "antar ke lokasi", 150000}} {
		exec(`INSERT INTO invoice_fees (id, farm_id, invoice_id, kind, amount, note) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))`, id.New(), DevFarmID, e.invoice, f.kind, f.amount, f.note)
	}
	e.wnote, e.wnoteDraft = id.New(), id.New()
	exec(`INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, date, head_count, total_weight_g) VALUES ($1, $2, 'NT-2026-11-0007', 'completed', $3, '2026-11-13', 2, 77000)`, e.wnote, DevFarmID, cust)
	exec(`INSERT INTO weigh_note_items (id, farm_id, weigh_note_id, seq, eartag, category_name, weight_g) VALUES ($1, $2, $3, 1, 'ET-001', 'Jantan', 38500), ($4, $2, $3, 2, 'ET-002', 'Jantan', 38500)`, id.New(), DevFarmID, e.wnote, id.New())
	exec(`INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, date, head_count) VALUES ($1, $2, 'NT-2026-11-0008', 'draft', $3, '2026-11-13', 0)`, e.wnoteDraft, DevFarmID, cust)
	e.receipt = id.New()
	exec(`INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose) VALUES ($1, $2, 'KW-2026-11-0003', $3, 'PT Berkah Sentosa', '2026-11-13', 3850000, 'Pembayaran invoice INV-2026-11-0019')`, e.receipt, DevFarmID, e.invoice)
	e.dnote = id.New()
	exec(`INSERT INTO delivery_notes (id, farm_id, number, type, invoice_id, customer_id, date, destination, destination_city, plate_number, driver_name) VALUES ($1, $2, 'SJ-2026-11-0005', 'live_animal', $3, $4, '2026-11-14', 'Kandang Pembeli', 'Solo', 'AD 1234 XY', 'Pak Sopir')`, e.dnote, DevFarmID, e.invoice, cust)
	exec(`INSERT INTO delivery_note_items (id, farm_id, delivery_note_id, seq, source_type, title, qty, unit, weight_g) VALUES ($1, $2, $3, 1, 'manual', 'Domba Garut', 3, 'ekor', 115500)`, id.New(), DevFarmID, e.dnote)
	// Tim: slip gaji.
	emp := id.New()
	exec(`INSERT INTO employees (id, farm_id, name) VALUES ($1, $2, 'Agus Setiawan')`, emp, DevFarmID)
	e.payslip, e.payDraft = id.New(), id.New()
	exec(`INSERT INTO payrolls (id, farm_id, employee_id, month, status, paid_date, payment_method) VALUES ($1, $2, $3, '2026-10', 'paid', '2026-11-01', 'transfer')`, e.payslip, DevFarmID, emp)
	exec(`INSERT INTO payroll_lines (payroll_id, kind, amount) VALUES ($1, 'base_salary', 2500000), ($1, 'incentive', 300000), ($1, 'deduction', 100000)`, e.payslip)
	exec(`INSERT INTO payrolls (id, farm_id, employee_id, month, status) VALUES ($1, $2, $3, '2026-11', 'draft')`, e.payDraft, DevFarmID, emp)
	// Kandang, ternak, gudang (untuk label).
	e.pen, e.blockA, e.blockB = id.New(), id.New(), id.New()
	exec(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang Uji', 'KZ')`, e.pen, DevFarmID)
	exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'A1', 'KZ-A1', 20), ($4, $2, $3, 'A2', 'KZ-A2', 20)`, e.blockA, DevFarmID, e.pen, e.blockB)
	e.livestock = id.New()
	exec(`INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id, block_id) VALUES ($1, $2, 'ET-DK777', 'male', 'purchase', '2026-10-01', 30000, $3, $4)`, e.livestock, DevFarmID, e.pen, e.blockA)
	batch, item := id.New(), id.New()
	exec(`INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, created_by) VALUES ($1, $2, 'POTONG-2026-11-9001', 'carcass_recorded', '2026-11-10', 'sale', $3)`, batch, DevFarmID, uid)
	exec(`INSERT INTO slaughter_batch_items (id, farm_id, batch_id, livestock_id, eartag) VALUES ($1, $2, $3, $4, 'ET-DK777')`, item, DevFarmID, batch, e.livestock)
	e.carcass = id.New()
	exec(`INSERT INTO carcasses (id, farm_id, number, status, slaughter_batch_id, slaughter_item_id, livestock_id, eartag, slaughter_date, live_weight_g, carcass_weight_g)
		VALUES ($1, $2, 'KARKAS-2026-11-9001', 'fresh', $3, $4, $5, 'ET-DK777', '2026-11-10', 35000, 17250)`, e.carcass, DevFarmID, batch, item, e.livestock)
	ptype := id.New()
	exec(`INSERT INTO product_types (id, farm_id, code, name, category_name, unit) VALUES ($1, $2, 'PRD-DK1', 'Karkas Domba', 'Karkas', 'ekor')`, ptype, DevFarmID)
	e.stock = id.New()
	exec(`INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, received_on, expires_on, cost_per_kg_price)
		VALUES ($1, $2, '09021', $3, 1, 17250, 17250, '2026-11-10', '2026-12-10', 95000)`, e.stock, DevFarmID, ptype)
	// Farm lain: invoice yang tak boleh terlihat.
	otherFarm, otherCust := id.New(), id.New()
	exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, otherFarm)
	exec(`INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, 'Asing')`, otherCust, otherFarm)
	e.otherInvoice = id.New()
	exec(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-LAIN-0001', 'unpaid', $3, '2026-11-13', '2026-11-27', 1000, 1000, 'Seribu rupiah', 'live_animal')`, e.otherInvoice, otherFarm, otherCust)
	return e
}

// dkDownload membuka url bertanda tangan lewat FileHandler dan mengembalikan badan PDF.
func dkDownload(t *testing.T, rawURL string) (int, []byte, http.Header) {
	t.Helper()
	if DokumenFileHandler == nil {
		t.Fatal("DokumenFileHandler belum terisi")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", u.RequestURI(), nil)
	rec := httptest.NewRecorder()
	DokumenFileHandler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes(), rec.Header()
}

func TestDkRuteTerdaftar(t *testing.T) {
	e := dkEnvNew(t)
	n := 0
	for _, rt := range designedRoutes {
		if rt.Handler == "document.Get" || rt.Handler == "label.Create" || rt.Handler == "label.List" {
			n++
			if !e.h.app.Router.Implemented(rt) {
				t.Errorf("%s %s belum punya handler nyata", rt.Method, rt.Path)
			}
		}
	}
	if n != 3 {
		t.Fatalf("endpoint dokumen/label di desain = %d, mau 3", n)
	}
}

func TestDkDokumenPDF(t *testing.T) {
	e := dkEnvNew(t)
	fin := e.h.login("finance@afms.test")
	cases := []struct {
		typ, id, number, fileName string
		wantText                  []string
	}{
		{"invoice", e.invoice, "INV-2026-11-0019", "Invoice-INV-2026-11-0019.pdf", []string{"Rp 3.850.000", "Tiga juta delapan ratus lima puluh ribu rupiah", "PT Berkah Sentosa", `Ongkir \(antar ke lokasi\)`, "Biaya driver di luar jam kerja", `Biaya lainnya \(vhs\)`, "Domba Garut 38,5 kg"}},
		{"weighing-note", e.wnote, "NT-2026-11-0007", "Nota-Timbang-NT-2026-11-0007.pdf", []string{"ET-001", "38,5 kg", "77 kg"}},
		{"receipt", e.receipt, "KW-2026-11-0003", "Kwitansi-KW-2026-11-0003.pdf", []string{"Rp 3.850.000", "Tiga juta delapan ratus lima puluh ribu rupiah", "BELUM DIBAYAR"}},
		{"delivery-note", e.dnote, "SJ-2026-11-0005", "Surat-Jalan-SJ-2026-11-0005.pdf", []string{"AD 1234 XY", "Pak Sopir", "115,5 kg"}},
	}
	for _, c := range cases {
		r := e.h.do("GET", "/v1/documents/"+c.typ+"/"+c.id, fin, nil, nil)
		dkWant(t, r, 200, "")
		if dkStr(r.Body, "data", "status") != "ready" || dkStr(r.Body, "data", "type") != c.typ || dkStr(r.Body, "data", "id") != c.id ||
			dkStr(r.Body, "data", "number") != c.number || dkStr(r.Body, "data", "file_name") != c.fileName ||
			dkStr(r.Body, "data", "content_type") != "application/pdf" || dkNum(r.Body, "data", "page_count") != 1 {
			t.Fatalf("%s: respons %v", c.typ, r.Body)
		}
		if r.Header.Get("Cache-Control") != "private, no-store" {
			t.Fatalf("%s: Cache-Control %q", c.typ, r.Header.Get("Cache-Control"))
		}
		exp, err := time.Parse(time.RFC3339, dkStr(r.Body, "data", "url_expires_at"))
		if err != nil || time.Until(exp) > 5*time.Minute+5*time.Second || time.Until(exp) < 4*time.Minute {
			t.Fatalf("%s: url_expires_at %q (err %v)", c.typ, dkStr(r.Body, "data", "url_expires_at"), err)
		}
		code, pdf, hdr := dkDownload(t, dkStr(r.Body, "data", "url"))
		if code != 200 || hdr.Get("Content-Type") != "application/pdf" {
			t.Fatalf("%s: unduh %d %q", c.typ, code, hdr.Get("Content-Type"))
		}
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.Contains(pdf, []byte("%%EOF")) || !bytes.Contains(pdf, []byte(c.number)) {
			t.Fatalf("%s: PDF tidak valid / tanpa nomor dokumen", c.typ)
		}
		if int(dkNum(r.Body, "data", "size")) != len(pdf) {
			t.Fatalf("%s: size %v != %d", c.typ, dkNum(r.Body, "data", "size"), len(pdf))
		}
		for _, w := range c.wantText {
			if !bytes.Contains(pdf, []byte(w)) {
				t.Errorf("%s: PDF tidak memuat %q", c.typ, w)
			}
		}
		if c.typ == "invoice" { // nama & urutan biaya sama dengan layar (05 §3 extra_cost_kind)
			last := -1
			for _, w := range []string{`Ongkir \(`, "(Biaya driver)", "(Biaya driver di luar jam kerja)", `Biaya lainnya \(`} {
				at := bytes.Index(pdf, []byte(w))
				if at <= last {
					t.Errorf("urutan biaya di PDF salah pada %q (%d ≤ %d)", w, at, last)
				}
				last = at
			}
			for _, old := range []string{"sopir", "Ongkos kirim", "Biaya lain)"} {
				if bytes.Contains(pdf, []byte(old)) {
					t.Errorf("PDF masih memakai nama lama %q", old)
				}
			}
		}
	}
	// Slip gaji: nomor null, nama & periode, total dari komponen tersimpan (2.500.000 + 300.000 − 100.000).
	r := e.h.do("GET", "/v1/documents/payroll-slip/"+e.payslip, fin, nil, nil)
	dkWant(t, r, 200, "")
	d := r.Body["data"].(map[string]any)
	if d["number"] != nil || d["employee_name"] != "Agus Setiawan" || d["period"] != "2026-10" || d["file_name"] != "Slip-Gaji-Agus-Setiawan-2026-10.pdf" {
		t.Fatalf("slip: %v", d)
	}
	_, pdf, _ := dkDownload(t, d["url"].(string))
	if !bytes.Contains(pdf, []byte("Rp 2.700.000")) || !bytes.Contains(pdf, []byte("Gaji pokok")) || !bytes.Contains(pdf, []byte("Oktober 2026")) {
		t.Fatal("isi slip gaji salah")
	}
	// Pencacah cetak kwitansi dipanggil sekali (hanya untuk receipt) dan audit tercatat per penerbitan URL.
	if e.counter.n.Load() != 1 {
		t.Fatalf("pencacah kwitansi = %d, mau 1", e.counter.n.Load())
	}
	var audits int
	if err := e.h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'document.view' AND farm_id = $1 AND request_id IS NOT NULL`, DevFarmID).Scan(&audits); err != nil || audits != 5 {
		t.Fatalf("audit document.view = %d (err %v), mau 5", audits, err)
	}
	// Kop: slogan dari Pengaturan → Umum di bawah nama; lokasi farm ditambahkan bila alamat belum menyebutnya.
	ctx := context.Background()
	if _, err := e.h.app.DB.Pool().Exec(ctx, `UPDATE farms SET location = 'Kabupaten Uji' WHERE id = $1`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.h.app.DB.Pool().Exec(ctx, `INSERT INTO farm_settings (farm_id, key, value) VALUES ($1, 'general', $2)
		ON CONFLICT (farm_id, key) DO UPDATE SET value = farm_settings.value || EXCLUDED.value`, DevFarmID,
		`{"company":{"name":"Farm Kop Uji","tagline":"Slogan Kop Uji","address":"Dusun Uji, Kec. Uji"}}`); err != nil {
		t.Fatal(err)
	}
	r = e.h.do("GET", "/v1/documents/invoice/"+e.invoice, fin, nil, nil)
	dkWant(t, r, 200, "")
	_, pdf, _ = dkDownload(t, dkStr(r.Body, "data", "url"))
	for _, w := range []string{"FARM KOP UJI", "Slogan Kop Uji", "Dusun Uji, Kec. Uji, Kabupaten Uji"} {
		if !bytes.Contains(pdf, []byte(w)) {
			t.Errorf("kop: PDF tidak memuat %q", w)
		}
	}
}

func TestDkDokumenGalat(t *testing.T) {
	e := dkEnvNew(t)
	fin := e.h.login("finance@afms.test")
	abk := e.h.login("abk@afms.test")
	mgr := e.h.login("manager@afms.test")
	sup := e.h.login("superadmin@afms.test")
	// ABK tidak punya satu pun izin dokumen.
	for _, c := range [][2]string{{"invoice", e.invoice}, {"weighing-note", e.wnote}, {"receipt", e.receipt}, {"delivery-note", e.dnote}, {"payroll-slip", e.payslip}} {
		dkWant(t, e.h.do("GET", "/v1/documents/"+c[0]+"/"+c[1], abk, nil, nil), 403, "forbidden")
	}
	// Manager: punya payroll.view tetapi bukan invoice.view/payment.view/sales.view (RBAC dev).
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/"+e.invoice, mgr, nil, nil), 403, "forbidden")
	dkWant(t, e.h.do("GET", "/v1/documents/receipt/"+e.receipt, mgr, nil, nil), 403, "forbidden")
	dkWant(t, e.h.do("GET", "/v1/documents/payroll-slip/"+e.payslip, mgr, nil, nil), 200, "")
	// Jenis tak dikenal, id bukan UUID, id tak ada, farm lain → 404.
	dkWant(t, e.h.do("GET", "/v1/documents/foo/"+e.invoice, fin, nil, nil), 404, "not_found")
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/bukan-uuid", fin, nil, nil), 404, "not_found")
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/"+id.New(), fin, nil, nil), 404, "not_found")
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/"+e.otherInvoice, sup, nil, nil), 404, "not_found")
	// Jenis salah untuk id (receipt id dipakai sebagai invoice) → 404.
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/"+e.receipt, fin, nil, nil), 404, "not_found")
	// Status belum boleh dicetak → 409 state_conflict.
	r := e.h.do("GET", "/v1/documents/weighing-note/"+e.wnoteDraft, fin, nil, nil)
	dkWant(t, r, 409, "state_conflict")
	if dkStr(r.Body, "error", "message") != "Dokumen belum tersedia untuk status ini." {
		t.Fatalf("pesan: %v", r.Body)
	}
	dkWant(t, e.h.do("GET", "/v1/documents/payroll-slip/"+e.payDraft, fin, nil, nil), 409, "state_conflict")
	dkWant(t, e.h.do("GET", "/v1/documents/invoice/"+e.invoice, "", nil, nil), 401, "")
	// URL bertanda tangan: dirusak / farm lain / kedaluwarsa ditolak; tanpa Bearer tetap terbuka bila sah.
	ok := e.h.do("GET", "/v1/documents/invoice/"+e.invoice, fin, nil, nil)
	good := dkStr(ok.Body, "data", "url")
	if code, _, _ := dkDownload(t, good); code != 200 {
		t.Fatalf("url sah = %d", code)
	}
	if code, _, _ := dkDownload(t, good[:len(good)-2]+"xx"); code != 403 {
		t.Fatalf("sig rusak = %d", code)
	}
	if code, _, _ := dkDownload(t, strings.Replace(good, e.invoice, e.otherInvoice, 1)); code != 403 {
		t.Fatalf("id berbeda = %d", code)
	}
	if code, _, _ := dkDownload(t, strings.Replace(good, "/invoice/", "/receipt/", 1)); code != 403 {
		t.Fatalf("jenis berbeda = %d", code)
	}
	if code, _, _ := dkDownload(t, "/dokumen-files/invoice/"+DevFarmID+"/"+e.invoice+"?exp=1&sig=x"); code != 403 {
		t.Fatalf("kedaluwarsa = %d", code)
	}
}

func TestDkSignerKedaluwarsa(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	s := dokumen.NewSigner([]byte("k"), "https://api.test/", func() time.Time { return now })
	u, exp := s.URL("invoice", DevFarmID, "x")
	if !strings.HasPrefix(u, "https://api.test/dokumen-files/invoice/") || !exp.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("url %q exp %v", u, exp)
	}
}

func TestDkDokumenKonkuren(t *testing.T) {
	e := dkEnvNew(t)
	fin := e.h.login("finance@afms.test")
	var wg sync.WaitGroup
	var bad atomic.Int64
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.h.do("GET", "/v1/documents/receipt/"+e.receipt, fin, nil, nil)
			if r.Status != 200 {
				bad.Add(1)
			}
		}()
	}
	wg.Wait()
	if bad.Load() != 0 || e.counter.n.Load() != 8 {
		t.Fatalf("gagal %d, pencacah %d", bad.Load(), e.counter.n.Load())
	}
}

func TestDkLabel(t *testing.T) {
	e := dkEnvNew(t)
	all := dkAccount(e.h, "label-semua@afms.test", "label.print", "farm.view", "carcass.view", "livestock.view", "inventory.view")
	hanyaBlok := dkAccount(e.h, "label-blok@afms.test", "label.print", "farm.view")
	tanpaIzin := dkAccount(e.h, "label-none@afms.test", "farm.view")
	abk := e.h.login("abk@afms.test")

	// Validasi: semua galat sekaligus.
	r := dkPost(e.h, all, "/v1/labels", map[string]any{"copies": 6})
	dkWant(t, r, 422, "validation_failed")
	f := dkFields(r)
	if f["kind"] != "required|Jenis label wajib dipilih." || f["ids"] != "required|Pilih minimal satu item." {
		t.Fatalf("galat: %v", f)
	}
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}, "copies": 6})
	dkWant(t, r, 422, "validation_failed")
	if dkFields(r)["copies"] != "out_of_range|Salinan harus 1–5." {
		t.Fatalf("copies: %v", dkFields(r))
	}
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{id.New(), "bukan-uuid", e.blockA}})
	dkWant(t, r, 422, "validation_failed")
	f = dkFields(r)
	if f["ids.0"] != "not_found|Item tidak ditemukan." || f["ids.1"] != "not_found|Item tidak ditemukan." || len(f) != 2 {
		t.Fatalf("ids: %v", f)
	}
	many := make([]string, 301)
	for i := range many {
		many[i] = id.New()
	}
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": many})
	dkWant(t, r, 422, "out_of_range")
	if dkStr(r.Body, "error", "message") != "Maksimal 300 label per cetak." {
		t.Fatalf("pesan: %v", r.Body)
	}
	// Izin.
	dkWant(t, dkPost(e.h, abk, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}}), 403, "forbidden")
	dkWant(t, dkPost(e.h, tanpaIzin, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}}), 403, "forbidden")
	dkWant(t, dkPost(e.h, hanyaBlok, "/v1/labels", map[string]any{"kind": "carcass", "ids": []string{e.carcass}}), 403, "forbidden")
	// Cetak sukses: 2 blok × 3 salinan = 6 label, 1 halaman.
	key := "dk-label-1"
	hdr := map[string]string{"Idempotency-Key": key}
	r = e.h.do("POST", "/v1/labels", all, map[string]any{"kind": "block_qr", "ids": []string{e.blockA, e.blockB}, "copies": 3}, hdr)
	dkWant(t, r, 201, "")
	printID := dkStr(r.Body, "data", "print_id")
	if dkNum(r.Body, "data", "label_count") != 6 || dkNum(r.Body, "data", "document", "page_count") != 1 ||
		dkStr(r.Body, "data", "document", "content_type") != "application/pdf" ||
		dkStr(r.Body, "data", "document", "filename") != "label-blok-"+time.Now().In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")+".pdf" {
		t.Fatalf("respons: %v", r.Body)
	}
	code, pdf, _ := dkDownload(t, dkStr(r.Body, "data", "document", "url"))
	if code != 200 || !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.Contains(pdf, []byte("KZ-A1")) || !bytes.Contains(pdf, []byte("KZ-A2")) {
		t.Fatalf("PDF label: %d", code)
	}
	if int(dkNum(r.Body, "data", "document", "size")) != len(pdf) {
		t.Fatal("size tidak cocok")
	}
	// Replay idempoten: respons sama, riwayat tidak bertambah.
	r2 := e.h.do("POST", "/v1/labels", all, map[string]any{"kind": "block_qr", "ids": []string{e.blockA, e.blockB}, "copies": 3}, hdr)
	if r2.Status != 201 || dkStr(r2.Body, "data", "print_id") != printID {
		t.Fatalf("replay: %d %v", r2.Status, r2.Body)
	}
	var n int
	_ = e.h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM label_print_items`).Scan(&n)
	if n != 2 {
		t.Fatalf("riwayat = %d, mau 2", n)
	}
	// Cetak ulang tanpa alasan → 422; alasan pendek → 422; dengan alasan → sukses dan is_reprint.
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}})
	dkWant(t, r, 422, "validation_failed")
	if dkFields(r)["reason"] != "required|Alasan cetak ulang wajib diisi." {
		t.Fatalf("reason: %v", dkFields(r))
	}
	dkWant(t, dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}, "reason": "ab"}), 422, "validation_failed")
	dkWant(t, dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA}, "reason": "Label rusak terkena air"}), 201, "")
	// Jenis lain: karkas (barcode), ternak, LOT; tidak memuat rupiah.
	for _, c := range []struct {
		kind, id, want string
	}{{"carcass", e.carcass, "KARKAS-2026-11-9001"}, {"livestock", e.livestock, "ET-DK777"}, {"product_lot", e.stock, "LOT 09021"}} {
		r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": c.kind, "ids": []string{c.id}})
		dkWant(t, r, 201, "")
		_, pdf, _ = dkDownload(t, dkStr(r.Body, "data", "document", "url"))
		if !bytes.Contains(pdf, []byte(c.want)) || bytes.Contains(pdf, []byte("Rp ")) || bytes.Contains(pdf, []byte("95.000")) {
			t.Fatalf("%s: isi label salah / memuat rupiah", c.kind)
		}
	}
	// Banyak label → banyak halaman (22 label → 2 halaman).
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "livestock", "ids": []string{e.livestock}, "copies": 5, "reason": "Cetak ulang massal uji"})
	dkWant(t, r, 201, "")
	r = dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA, e.blockB}, "copies": 5, "reason": "Cetak ulang banyak"})
	dkWant(t, r, 201, "")
	// Riwayat.
	r = e.h.do("GET", "/v1/labels?kind=block_qr", all, nil, nil)
	dkWant(t, r, 200, "")
	items := r.Body["data"].([]any)
	if len(items) != 5 || dkNum(r.Body, "page", "total") != 5 {
		t.Fatalf("riwayat blok: %d %v", len(items), r.Body["page"])
	}
	first := items[0].(map[string]any)
	if first["kind"] != "block_qr" || first["is_reprint"] != true || first["reason"] == nil || dkStr(first, "target", "label") == "" || dkStr(first, "printed_by", "name") == "" {
		t.Fatalf("butir: %v", first)
	}
	last := items[len(items)-1].(map[string]any)
	if last["is_reprint"] != false || last["reason"] != nil {
		t.Fatalf("cetak pertama: %v", last)
	}
	// Urutan -printed_at.
	for i := 1; i < len(items); i++ {
		if items[i-1].(map[string]any)["printed_at"].(string) < items[i].(map[string]any)["printed_at"].(string) {
			t.Fatal("urutan bukan -printed_at")
		}
	}
	// Paging kursor.
	seen := map[string]bool{}
	cur := ""
	for pages := 0; pages < 10; pages++ {
		path := "/v1/labels?kind=block_qr&limit=2"
		if cur != "" {
			path += "&cursor=" + url.QueryEscape(cur)
		}
		r = e.h.do("GET", path, all, nil, nil)
		dkWant(t, r, 200, "")
		for _, it := range r.Body["data"].([]any) {
			sid := it.(map[string]any)["id"].(string)
			if seen[sid] {
				t.Fatalf("butir ganda %s", sid)
			}
			seen[sid] = true
		}
		if dkAt(r.Body, "page", "has_more") != true {
			break
		}
		cur = dkStr(r.Body, "page", "next_cursor")
	}
	if len(seen) != 5 {
		t.Fatalf("paging mengambil %d butir, mau 5", len(seen))
	}
	r = e.h.do("GET", "/v1/labels?target_id="+e.blockB, all, nil, nil)
	if got := len(r.Body["data"].([]any)); got != 2 {
		t.Fatalf("target_id: %d butir", got)
	}
	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	r = e.h.do("GET", "/v1/labels?from="+today+"&to="+today, all, nil, nil)
	if dkNum(r.Body, "page", "total") < 1 {
		t.Fatal("filter tanggal hari ini kosong")
	}
	r = e.h.do("GET", "/v1/labels?from=2020-01-01&to=2020-01-02", all, nil, nil)
	if dkNum(r.Body, "page", "total") != 0 {
		t.Fatal("filter tanggal lama harus kosong")
	}
	dkWant(t, e.h.do("GET", "/v1/labels?kind=zzz", all, nil, nil), 400, "bad_request")
	dkWant(t, e.h.do("GET", "/v1/labels?from=2026-02-01&to=2026-01-01", all, nil, nil), 400, "bad_request")
	// Butir jenis tanpa izin lihat dibuang.
	r = e.h.do("GET", "/v1/labels", hanyaBlok, nil, nil)
	for _, it := range r.Body["data"].([]any) {
		if it.(map[string]any)["kind"] != "block_qr" {
			t.Fatalf("jenis tak berizin bocor: %v", it)
		}
	}
	r = e.h.do("GET", "/v1/labels?kind=carcass", hanyaBlok, nil, nil)
	if len(r.Body["data"].([]any)) != 0 {
		t.Fatalf("carcass harus kosong: %v", r.Body)
	}
	dkWant(t, e.h.do("GET", "/v1/labels", abk, nil, nil), 403, "forbidden")
	// Audit.
	var audits int
	_ = e.h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'label.print' AND entity_type = 'label_print'`).Scan(&audits)
	if audits != 7 {
		t.Fatalf("audit label.print = %d, mau 7", audits)
	}
}

func TestDkLabelHalamanBanyak(t *testing.T) {
	e := dkEnvNew(t)
	all := dkAccount(e.h, "label-hal@afms.test", "label.print", "farm.view")
	// 2 blok × 5 salinan = 10 label (1 halaman); tambahkan blok lagi agar > 21 label: 5 blok × 5 = 25 → 2 halaman.
	ids := []string{e.blockA, e.blockB}
	for i := 0; i < 3; i++ {
		b := id.New()
		if _, err := e.h.app.DB.Pool().Exec(context.Background(), `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, $4, $5, 10)`, b, DevFarmID, e.pen, fmt.Sprintf("B%d", i), fmt.Sprintf("KZ-B%d", i)); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, b)
	}
	r := dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": ids, "copies": 5})
	dkWant(t, r, 201, "")
	if dkNum(r.Body, "data", "label_count") != 25 || dkNum(r.Body, "data", "document", "page_count") != 2 {
		t.Fatalf("halaman: %v", r.Body)
	}
	_, pdf, _ := dkDownload(t, dkStr(r.Body, "data", "document", "url"))
	if !bytes.Contains(pdf, []byte("/Count 2")) {
		t.Fatal("PDF harus 2 halaman")
	}
}

func TestDkLabelKonkuren(t *testing.T) {
	e := dkEnvNew(t)
	all := dkAccount(e.h, "label-par@afms.test", "label.print", "farm.view")
	var wg sync.WaitGroup
	var bad atomic.Int64
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := dkPost(e.h, all, "/v1/labels", map[string]any{"kind": "block_qr", "ids": []string{e.blockA, e.blockB}, "reason": "Cetak ulang paralel"})
			if r.Status != 201 {
				bad.Add(1)
			}
		}()
	}
	wg.Wait()
	var prints, items int
	_ = e.h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*), COALESCE(sum(item_count), 0) FROM label_prints`).Scan(&prints, &items)
	if bad.Load() != 0 || prints != 6 || items != 12 {
		t.Fatalf("gagal %d, cetak %d, item %d", bad.Load(), prints, items)
	}
}

// Logo dari Pengaturan → Umum tercetak di kop PDF (gambar /Im1); mengganti logo memakai unggahan baru.
func TestDkKopLogo(t *testing.T) {
	e := dkEnvNew(t)
	sup := e.h.login("superadmin@afms.test")
	fin := e.h.login("finance@afms.test")
	pdfOf := func() []byte {
		t.Helper()
		r := e.h.do("GET", "/v1/documents/invoice/"+e.invoice, fin, nil, nil)
		dkWant(t, r, 200, "")
		_, pdf, _ := dkDownload(t, dkStr(r.Body, "data", "url"))
		return pdf
	}
	if bytes.Contains(pdfOf(), []byte("/Subtype /Image")) {
		t.Fatal("tanpa logo di pengaturan, PDF tidak boleh memuat gambar")
	}
	up := e.h.umumUpload(sup, "dk-logo-1", "company_logo", umumPNG(t), "logo.png")
	if up.Status != 201 {
		t.Fatalf("unggah logo: %d %v", up.Status, up.Body)
	}
	g := e.h.do("GET", "/v1/settings/general", sup, nil, nil)
	dkWant(t, g, 200, "")
	r := e.h.do("PATCH", "/v1/settings/general", sup, map[string]any{
		"version": dkNum(g.Body, "data", "version"),
		"company": map[string]any{"logo_upload_id": dkStr(up.Body, "data", "id")},
	}, map[string]string{"Idempotency-Key": "dk-logo-patch"})
	dkWant(t, r, 200, "")
	pdf := pdfOf()
	for _, w := range []string{"/XObject << /Im1 ", "/Subtype /Image /Width 8 /Height 8", "/Im1 Do"} {
		if !bytes.Contains(pdf, []byte(w)) {
			t.Fatalf("PDF dengan logo tidak memuat %q", w)
		}
	}
}
