package app

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

// Uji modul home (agregat baca-saja): beranda, pencarian global, resolusi QR blok, kerangka lookup.
// Memakai testdb.NewIntegration (FK utuh = skema produksi) + aplikasi penuh + seed dev semua domain.

func hmEnv(t *testing.T) *harness {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, app: a}
}

func hmExec(t *testing.T, h *harness, sql string, args ...any) {
	t.Helper()
	if _, err := h.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("hmExec: %v\n%s", err, sql)
	}
}

func hmInt(t *testing.T, h *harness, sql string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("hmInt: %v\n%s", err, sql)
	}
	return n
}

func hmToday() string { return httpx.FormatDate(time.Now()) }

func hmGet(h *harness, token, path string) resp { return h.do("GET", path, token, nil, nil) }

func hmData(r resp) map[string]any { d, _ := r.Body["data"].(map[string]any); return d }

func hmMap(v any) map[string]any { m, _ := v.(map[string]any); return m }

func hmList(v any) []any { l, _ := v.([]any); return l }

func hmStrs(v any) []string {
	out := []string{}
	for _, x := range hmList(v) {
		out = append(out, x.(string))
	}
	return out
}

func hmEq(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

// hmMoneyKeys mengumpulkan semua kunci uang (…_amount / amount) di seluruh JSON.
func hmMoneyKeys(v any, path string, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if k == "amount" || strings.HasSuffix(k, "_amount") {
				*out = append(*out, path+"."+k)
			}
			hmMoneyKeys(c, path+"."+k, out)
		}
	case []any:
		for i, c := range x {
			hmMoneyKeys(c, path+"[]", out)
			_ = i
		}
	}
}

// hmNoMoney: tidak ada field uang dan tidak ada teks "Rp " di respons.
func hmNoMoney(t *testing.T, who string, r resp) {
	t.Helper()
	var keys []string
	hmMoneyKeys(r.Body, "", &keys)
	if len(keys) > 0 {
		t.Errorf("%s menerima field uang: %v", who, keys)
	}
	raw, _ := json.Marshal(r.Body)
	if strings.Contains(string(raw), "Rp ") {
		t.Errorf("%s menerima teks rupiah: %s", who, raw)
	}
}

func hmAddAccount(t *testing.T, h *harness, email, roleCode string, perms ...string) string {
	t.Helper()
	ctx := context.Background()
	pool := h.app.DB.Pool()
	var roleID string
	if err := pool.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, false)
		ON CONFLICT (code) DO UPDATE SET label = roles.label RETURNING id`, id.New(), roleCode).Scan(&roleID); err != nil {
		t.Fatal(err)
	}
	for _, p := range perms {
		hmExec(t, h, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2) ON CONFLICT DO NOTHING`, roleID, p)
	}
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	uid := id.New()
	hmExec(t, h, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, email, email, hash)
	hmExec(t, h, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID)
	return h.login(email)
}

type hmTokens struct{ sa, mgr, abk, fin string }

func hmLogins(h *harness) hmTokens {
	return hmTokens{sa: h.login("superadmin@afms.test"), mgr: h.login("manager@afms.test"), abk: h.login("abk@afms.test"), fin: h.login("finance@afms.test")}
}

// hmFarm2 membuat farm kedua dengan data "bocor" (kandang/blok/ternak/customer/invoice/tugas) yang tak boleh muncul
// di mana pun untuk pengguna DevFarm.
const hmFarm2 = "01930000-0000-7000-8000-0000000f0002"

func hmSeedFarm2(t *testing.T, h *harness) {
	t.Helper()
	hmExec(t, h, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, hmFarm2)
	pen, blk, cust, inv := id.New(), id.New(), id.New(), id.New()
	hmExec(t, h, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang Lain', 'ZZ')`, pen, hmFarm2)
	hmExec(t, h, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'A1', 'ZZ-A1', 10)`, blk, hmFarm2, pen)
	hmExec(t, h, `INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id)
		VALUES ($1, $2, 'OTHERFARM-0001', 'male', 'purchase', current_date, 30000, 30000, current_date, $3, $4)`, id.New(), hmFarm2, pen, blk)
	hmExec(t, h, `INSERT INTO customers (id, farm_id, name, type) VALUES ($1, $2, 'Pelanggan OTHERFARM', 'retail')`, cust, hmFarm2)
	hmExec(t, h, `INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-OTHERFARM-1', $3, current_date - 40, current_date - 20, 9000000, 9000000, 'sembilan juta rupiah', 'live_animal')`, inv, hmFarm2, cust)
}

func hmInvoice(t *testing.T, h *harness, number, customerID string, dueAgo int, total, paid int64) string {
	t.Helper()
	status := "unpaid"
	if paid > 0 {
		status = "partially_paid"
	}
	iid := id.New()
	hmExec(t, h, `INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1, $2, $3, $4, $5, current_date - $6::int - 14, current_date - $6::int, $7, $7, $8, 'uji', 'live_animal')`, iid, DevFarmID, number, status, customerID, dueAgo, total, paid)
	return iid
}

// --- pendaftaran rute ---------------------------------------------------------------------------------

func TestHmRuteTerdaftar(t *testing.T) {
	h := hmEnv(t)
	n := 0
	for _, rt := range designedRoutes {
		switch rt.Handler {
		case "home.GetDashboard", "search.Global", "scan.ResolveBlock", "lookup.List":
			n++
			if !h.app.Router.Implemented(rt) {
				t.Errorf("%s %s (%s) belum punya handler nyata", rt.Method, rt.Path, rt.Handler)
			}
		}
	}
	if n != 4 {
		t.Fatalf("rute milik home: mau 4, dapat %d", n)
	}
	// Tanpa token → 401 (bukan 501).
	for _, p := range []string{"/v1/home", "/v1/search?q=ab", "/v1/scan/resolve?code=K1-A1", "/v1/lookups/nama-apa-saja"} {
		if r := h.do("GET", p, "", nil, nil); r.Status != 401 {
			t.Errorf("%s tanpa token: status %d, mau 401", p, r.Status)
		}
	}
}

// --- beranda ------------------------------------------------------------------------------------------

func TestHmDashboardPerPeran(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	cold := hmAddAccount(t, h, "cold@afms.test", "cold_storage", "dashboard.view", "inventory.*", "shipment.*", "carcass.view")

	// Data uang agar kebocoran terdeteksi bila terjadi.
	hmInvoice(t, h, "INV-HM-9001", seedCustPTAqiqah, 10, 5_600_000, 0)
	hmExec(t, h, `INSERT INTO revenues (id, farm_id, number, date, source, party_name, category_name, total_amount) VALUES ($1, $2, 'REV-HM-1', current_date, 'manual', 'X', 'Y', 7000000)`, id.New(), DevFarmID)

	cases := []struct {
		who, token, variant string
		actions             []string
		present, absent     []string
		noMoney             bool
	}{
		{"super_admin", tk.sa, "super_admin", []string{"scan_qr", "sales_order", "purchase", "tasks"},
			[]string{"attention", "livestock_summary", "finance_summary", "quick_actions", "operations"}, []string{"pens", "tasks_today", "placement", "warehouses"}, false},
		{"farm_manager", tk.mgr, "manager", []string{"scan_qr", "weigh", "health", "transfer"},
			[]string{"attention", "livestock_summary", "pens", "operations", "tasks_today", "last_handover"}, []string{"finance_summary", "overdue_invoices", "recent_payments", "placement"}, true},
		{"abk", tk.abk, "staff", []string{"weigh", "health", "feeding", "transfer", "handover", "scan_qr"},
			[]string{"placement", "attention", "livestock_summary", "tasks_today", "stock_alerts", "last_handover"}, []string{"finance_summary", "overdue_invoices", "pens", "operations"}, true},
		{"finance", tk.fin, "finance", []string{"sales_order", "payment", "expense", "customers"},
			[]string{"attention", "finance_summary", "overdue_invoices", "recent_payments", "quick_actions"}, []string{"livestock_summary", "pens", "tasks_today", "operations"}, false},
		{"cold_storage", cold, "cold_storage", []string{"manual_receipt", "cold_storage", "meat_products", "shipments"},
			[]string{"attention", "cold_storage_summary", "warehouses", "shipments_today", "quick_actions"}, []string{"finance_summary", "overdue_invoices", "livestock_summary", "operations"}, true},
	}
	for _, c := range cases {
		r := hmGet(h, c.token, "/v1/home")
		if r.Status != 200 {
			t.Fatalf("%s: status %d %v", c.who, r.Status, r.Body)
		}
		d := hmData(r)
		if d["variant"] != c.variant {
			t.Errorf("%s: variant %v, mau %s", c.who, d["variant"], c.variant)
		}
		if !hmEq(hmStrs(d["quick_actions"]), c.actions) {
			t.Errorf("%s: quick_actions %v, mau %v", c.who, d["quick_actions"], c.actions)
		}
		for _, k := range c.present {
			if _, ok := d[k]; !ok {
				t.Errorf("%s: blok %q hilang", c.who, k)
			}
		}
		for _, k := range c.absent {
			if _, ok := d[k]; ok {
				t.Errorf("%s: blok %q tidak boleh ada", c.who, k)
			}
		}
		if _, ok := d["unread_notification_count"]; !ok {
			t.Errorf("%s: unread_notification_count hilang", c.who)
		}
		if c.noMoney {
			hmNoMoney(t, c.who, r)
		}
		att := hmMap(d["attention"])
		if int(att["total"].(float64)) != len(hmList(att["items"])) {
			t.Errorf("%s: attention.total != jumlah butir", c.who)
		}
	}
}

// ABK yang (secara tak lazim) diberi izin uang tetap tidak menerima rupiah di beranda (varian staff).
func TestHmDashboardABKTanpaRupiahWalauBerizinUang(t *testing.T) {
	h := hmEnv(t)
	hmInvoice(t, h, "INV-HM-9002", seedCustPTAqiqah, 12, 4_000_000, 0)
	hmExec(t, h, `INSERT INTO role_permissions (role_id, permission) SELECT id, p FROM roles, unnest(ARRAY['finance.view', 'invoice.view', 'payment.view', 'sales.view']) p WHERE code = 'abk' ON CONFLICT DO NOTHING`)
	tok := h.login("abk@afms.test")
	r := hmGet(h, tok, "/v1/home")
	if r.Status != 200 || hmData(r)["variant"] != "staff" {
		t.Fatalf("abk: %d %v", r.Status, r.Body)
	}
	hmNoMoney(t, "abk berizin uang", r)
	for _, k := range []string{"finance_summary", "overdue_invoices", "recent_payments"} {
		if _, ok := hmData(r)[k]; ok {
			t.Errorf("blok %s tidak boleh ada di varian staff", k)
		}
	}
	for _, it := range hmList(hmMap(hmData(r)["attention"])["items"]) {
		if k := hmMap(it)["key"]; k != "overdue_tasks" {
			t.Errorf("butir attention %v tidak boleh ada di varian staff", k)
		}
	}
}

func TestHmDashboardPeriodeDanValidasi(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	if r := hmGet(h, tk.fin, "/v1/home?period=bogus"); r.Status != 400 || errCode(r) != "bad_request" {
		t.Fatalf("period tak valid: %d %v", r.Status, r.Body)
	}
	if r := hmGet(h, tk.fin, "/v1/home?period="); r.Status != 200 || hmMap(hmData(r)["finance_summary"])["period"] != "this_month" {
		t.Fatalf("period kosong = this_month: %d %v", r.Status, r.Body)
	}
	for _, p := range []string{"today", "this_week", "this_month", "this_year"} {
		r := hmGet(h, tk.fin, "/v1/home?period="+p)
		if r.Status != 200 || hmMap(hmData(r)["finance_summary"])["period"] != p {
			t.Errorf("period=%s: %d %v", p, r.Status, r.Body)
		}
	}
	// super_admin/manager selalu bulan ini (parameter diabaikan).
	if r := hmGet(h, tk.sa, "/v1/home?period=this_year"); hmMap(hmData(r)["finance_summary"])["period"] != "this_month" {
		t.Errorf("super_admin harus this_month: %v", r.Body)
	}
	// Tanpa dashboard.view → 403.
	noDash := hmAddAccount(t, h, "nodash@afms.test", "tanpa_dashboard", "livestock.view")
	if r := hmGet(h, noDash, "/v1/home"); r.Status != 403 || errCode(r) != "forbidden" {
		t.Errorf("tanpa dashboard.view: %d %v", r.Status, r.Body)
	}
}

// Angka finance_summary harus sama dengan jumlah posted di Pendapatan/Biaya/Invoice (selisih sebelum/sesudah).
func TestHmFinanceSummaryAngka(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	fs := func(period string) map[string]any {
		r := hmGet(h, tk.fin, "/v1/home?period="+period)
		if r.Status != 200 {
			t.Fatalf("%d %v", r.Status, r.Body)
		}
		return hmMap(hmData(r)["finance_summary"])
	}
	num := func(m map[string]any, k string) int64 { return int64(m[k].(float64)) }
	beforeToday, beforeYear := fs("today"), fs("this_year")

	today := hmToday()
	hmExec(t, h, `INSERT INTO revenues (id, farm_id, number, date, source, party_name, category_name, total_amount) VALUES
		($1, $3, 'REV-HM-T', $4::date, 'manual', 'A', 'B', 10000000), ($2, $3, 'REV-HM-V', $4::date, 'manual', 'A', 'B', 3000000)`, id.New(), id.New(), DevFarmID, today)
	hmExec(t, h, `UPDATE revenues SET status = 'void' WHERE farm_id = $1 AND number = 'REV-HM-V'`, DevFarmID) // void tidak dihitung
	hmExec(t, h, `INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount) VALUES ($1, $2, 'BIAYA-HM-T', $3::date, 'manual', $4, 4000000)`, id.New(), DevFarmID, today, DevCategoryOperational)
	hmInvoice(t, h, "INV-HM-9003", seedCustPTAqiqah, 5, 8_000_000, 3_000_000) // sisa 5 jt masuk piutang
	afterToday, afterYear := fs("today"), fs("this_year")

	if d := num(afterToday, "revenue_amount") - num(beforeToday, "revenue_amount"); d != 10_000_000 {
		t.Errorf("Δpendapatan hari ini %d, mau 10000000", d)
	}
	if d := num(afterToday, "expense_amount") - num(beforeToday, "expense_amount"); d != 4_000_000 {
		t.Errorf("Δbiaya hari ini %d, mau 4000000", d)
	}
	if d := num(afterYear, "revenue_amount") - num(beforeYear, "revenue_amount"); d != 10_000_000 {
		t.Errorf("Δpendapatan tahun ini %d", d)
	}
	if d := num(afterToday, "receivable_amount") - num(beforeToday, "receivable_amount"); d != 5_000_000 {
		t.Errorf("Δpiutang %d, mau 5000000", d)
	}
	if num(afterToday, "profit_amount") != num(afterToday, "revenue_amount")-num(afterToday, "expense_amount") {
		t.Errorf("profit != pendapatan − biaya: %v", afterToday)
	}
	// Silang: sama dengan SQL langsung.
	if want := hmInt(t, h, `SELECT coalesce(sum(total_amount), 0) FROM revenues WHERE farm_id = $1 AND status = 'posted' AND date = $2::date`, DevFarmID, today); want != num(afterToday, "revenue_amount") {
		t.Errorf("pendapatan hari ini %d != SQL %d", num(afterToday, "revenue_amount"), want)
	}
	if want := hmInt(t, h, `SELECT coalesce(sum(total_amount - paid_amount), 0) FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid')`, DevFarmID); want != num(afterToday, "receivable_amount") {
		t.Errorf("piutang %d != SQL %d", num(afterToday, "receivable_amount"), want)
	}
	if rev := num(afterToday, "revenue_amount"); rev != 0 {
		m := afterToday["margin_percent"].(float64)
		exp := float64(int64(float64(num(afterToday, "profit_amount"))/float64(rev)*1000+0.5)) / 10
		if m != exp {
			t.Errorf("margin %v, mau %v", m, exp)
		}
	}
}

func TestHmDashboardAttentionDanInvoiceJatuhTempo(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	// Tiga invoice: dua jatuh tempo (sisa 5,6 jt dan 4,2 jt), satu belum jatuh tempo, satu lunas/dibatalkan.
	i1 := hmInvoice(t, h, "INV-HM-1", seedCustPTAqiqah, 19, 5_600_000, 0)
	hmInvoice(t, h, "INV-HM-2", seedCustBuTini, 15, 5_000_000, 800_000)
	hmInvoice(t, h, "INV-HM-3", seedCustBuTini, -10, 9_000_000, 0) // jatuh tempo 10 hari lagi
	hmExec(t, h, `INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-HM-4', 'cancelled', $3, current_date - 30, current_date - 20, 1000000, 1000000, 0, 'uji', 'live_animal')`, id.New(), DevFarmID, seedCustBuTini)

	wantCnt := hmInt(t, h, `SELECT count(*) FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid') AND due_date < current_date AND total_amount > paid_amount`, DevFarmID)
	wantSum := hmInt(t, h, `SELECT coalesce(sum(total_amount - paid_amount), 0) FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid') AND due_date < current_date AND total_amount > paid_amount`, DevFarmID)

	r := hmGet(h, tk.fin, "/v1/home")
	d := hmData(r)
	oi := hmMap(d["overdue_invoices"])
	if int64(oi["count"].(float64)) != wantCnt || int64(oi["outstanding_amount"].(float64)) != wantSum {
		t.Errorf("overdue_invoices %v, mau count=%d sum=%d", oi, wantCnt, wantSum)
	}
	items := hmList(oi["items"])
	if len(items) == 0 || len(items) > 5 {
		t.Fatalf("items overdue: %d", len(items))
	}
	first := hmMap(items[0])
	if first["id"] != i1 || int(first["days_overdue"].(float64)) != 19 {
		t.Errorf("butir pertama = jatuh tempo terlama: %v", first)
	}
	// attention: butir overdue_invoices danger di urutan pertama, subjudul berisi rupiah ringkas.
	att := hmList(hmMap(d["attention"])["items"])
	if len(att) == 0 || hmMap(att[0])["key"] != "overdue_invoices" || hmMap(att[0])["severity"] != "danger" {
		t.Fatalf("attention[0]: %v", att)
	}
	sub, _ := hmMap(att[0])["subtitle"].(string)
	if !strings.HasPrefix(sub, "Sisa tagihan Rp ") {
		t.Errorf("subtitle %q", sub)
	}
	tgt := hmMap(hmMap(att[0])["target"])
	if tgt["screen"] != "AFMS-509" || hmMap(tgt["params"])["status"] != "overdue" {
		t.Errorf("target %v", tgt)
	}
	// Farm Manager tidak punya invoice.view → tidak ada butir/blok invoice dan tidak ada rupiah.
	rm := hmGet(h, tk.mgr, "/v1/home")
	for _, it := range hmList(hmMap(hmData(rm)["attention"])["items"]) {
		if hmMap(it)["key"] == "overdue_invoices" {
			t.Errorf("manager tak boleh menerima overdue_invoices")
		}
	}
	hmNoMoney(t, "manager", rm)
}

func TestHmDashboardTugasDanStaff(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	today := hmToday()

	// Manager: scope all; hitungan dari SQL.
	r := hmGet(h, tk.mgr, "/v1/home")
	tt := hmMap(hmData(r)["tasks_today"])
	if tt["scope"] != "all" {
		t.Errorf("scope manager: %v", tt["scope"])
	}
	wantTotal := hmInt(t, h, `SELECT count(*) FROM tasks WHERE farm_id = $1 AND task_date = $2::date AND status <> 'cancelled'`, DevFarmID, today)
	wantDone := hmInt(t, h, `SELECT count(*) FROM tasks WHERE farm_id = $1 AND task_date = $2::date AND status IN ('completed', 'verified')`, DevFarmID, today)
	if int64(tt["total_count"].(float64)) != wantTotal || int64(tt["done_count"].(float64)) != wantDone {
		t.Errorf("tasks_today %v, mau total=%d done=%d", tt, wantTotal, wantDone)
	}
	if len(hmList(tt["items"])) > 5 {
		t.Errorf("items > 5")
	}

	// ABK terhubung (seed): scope mine + penempatan + ternak kandang sendiri.
	ra := hmGet(h, tk.abk, "/v1/home")
	da := hmData(ra)
	pl := hmMap(da["placement"])
	if pl == nil {
		t.Fatalf("abk terhubung harus punya placement: %v", da)
	}
	penID := hmMap(pl["pen"])["id"].(string)
	ls := hmMap(da["livestock_summary"])
	if ls["scope"] != "own_pen" || ls["scope_pen_name"] != hmMap(pl["pen"])["name"] || ls["pen_count"].(float64) != 1 {
		t.Errorf("livestock_summary staff: %v", ls)
	}
	if want := hmInt(t, h, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND status = 'active' AND pen_id = $2`, DevFarmID, penID); int64(ls["active_count"].(float64)) != want {
		t.Errorf("active_count %v != SQL %d", ls["active_count"], want)
	}
	if hmMap(da["tasks_today"])["scope"] != "mine" {
		t.Errorf("scope abk: %v", hmMap(da["tasks_today"])["scope"])
	}
	wantMine := hmInt(t, h, `SELECT count(*) FROM tasks t WHERE t.farm_id = $1 AND t.task_date = $2::date AND t.status <> 'cancelled'
		AND EXISTS (SELECT 1 FROM task_assignees a JOIN farm_members fm ON fm.employee_id = a.employee_id WHERE a.task_id = t.id AND fm.farm_id = $1
		            AND fm.user_id = (SELECT id FROM users WHERE email = 'abk@afms.test'))`, DevFarmID, today)
	if int64(hmMap(da["tasks_today"])["total_count"].(float64)) != wantMine {
		t.Errorf("tugas milik abk %v != SQL %d", hmMap(da["tasks_today"])["total_count"], wantMine)
	}

	// ABK tak terhubung → placement null, seluruh farm, tugas kosong.
	hmExec(t, h, `UPDATE farm_members SET employee_id = NULL WHERE user_id = (SELECT id FROM users WHERE email = 'abk@afms.test')`)
	ru := hmGet(h, tk.abk, "/v1/home")
	du := hmData(ru)
	if v, ok := du["placement"]; !ok || v != nil {
		t.Errorf("placement harus null eksplisit: %v (ada=%v)", v, ok)
	}
	lu := hmMap(du["livestock_summary"])
	if lu["scope"] != "farm" || lu["scope_pen_name"] != nil {
		t.Errorf("livestock_summary tak terhubung: %v", lu)
	}
	tu := hmMap(du["tasks_today"])
	if tu["scope"] != "mine" || tu["total_count"].(float64) != 0 || len(hmList(tu["items"])) != 0 {
		t.Errorf("tasks_today tak terhubung: %v", tu)
	}
	hmNoMoney(t, "abk tak terhubung", ru)
}

func TestHmDashboardTugasTerlambatDanStokMenipis(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	// Tiga tugas terlambat (tanggal kemarin, belum selesai) + stok pakan di bawah minimum.
	for i := 0; i < 3; i++ {
		hmExec(t, h, `INSERT INTO tasks (id, farm_id, number, title, source, task_date, status) VALUES ($1, $2, $3, 'Tugas uji terlambat', 'custom', current_date - 1, 'not_started')`,
			id.New(), DevFarmID, "TUGAS-HM-"+string(rune('A'+i)))
	}
	wantLate := hmInt(t, h, `SELECT count(*) FROM tasks WHERE farm_id = $1 AND status IN ('not_started', 'in_progress') AND task_date < current_date`, DevFarmID)
	wantLow := hmInt(t, h, `SELECT count(*) FROM stock_items WHERE farm_id = $1 AND status = 'active' AND (on_hand_qty <= 0 OR on_hand_qty < min_qty)`, DevFarmID)

	find := func(token, key string) map[string]any {
		for _, it := range hmList(hmMap(hmData(hmGet(h, token, "/v1/home"))["attention"])["items"]) {
			if hmMap(it)["key"] == key {
				return hmMap(it)
			}
		}
		return nil
	}
	late := find(tk.mgr, "overdue_tasks")
	if late == nil || int64(late["count"].(float64)) != wantLate || late["title"] != "3 tugas terlambat" && wantLate == 3 {
		t.Errorf("overdue_tasks: %v, SQL %d", late, wantLate)
	}
	if late != nil && (late["severity"] != "danger" || late["subtitle"] != "Melewati batas waktu hari ini" || late["short_label"] != "tugas terlambat") {
		t.Errorf("teks overdue_tasks: %v", late)
	}
	if wantLow > 0 {
		lm, ls := find(tk.mgr, "low_stock_items"), find(tk.sa, "low_stock_items")
		if lm == nil || ls == nil || lm["subtitle"] != "Di bawah stok minimum" || ls["subtitle"] != "Perlu pembelian ulang" {
			t.Errorf("low_stock per varian: manager=%v super=%v", lm, ls)
		}
	}
	// Urutan: butir danger lebih dulu daripada warning.
	seenWarn := false
	for _, it := range hmList(hmMap(hmData(hmGet(h, tk.sa, "/v1/home"))["attention"])["items"]) {
		sev := hmMap(it)["severity"]
		if sev == "warning" {
			seenWarn = true
		}
		if sev == "danger" && seenWarn {
			t.Errorf("butir danger setelah warning")
		}
	}
}

func TestHmDashboardColdStorage(t *testing.T) {
	h := hmEnv(t)
	cold := hmAddAccount(t, h, "cold2@afms.test", "cold_storage", "dashboard.view", "inventory.*", "shipment.*", "carcass.view")
	// Stok kedaluwarsa + sudah ada stok tanpa lokasi & hampir kedaluwarsa dari seed.
	hmExec(t, h, `INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, location_id, received_on, expires_on)
		VALUES ($1, $2, '09001', '01930000-0000-7000-8000-000000034001', 1, 5000, 5000, '01930000-0000-7000-8000-000000033101', current_date - 10, current_date - 2)`, id.New(), DevFarmID)
	r := hmGet(h, cold, "/v1/home")
	d := hmData(r)
	wantW := hmInt(t, h, `SELECT coalesce(sum(ps.weight_g), 0) FROM product_stocks ps JOIN storage_locations l ON l.id = ps.location_id
		JOIN warehouses w ON w.id = l.warehouse_id AND w.is_active WHERE ps.farm_id = $1 AND ps.weight_g > 0`, DevFarmID)
	cs := hmMap(d["cold_storage_summary"])
	if int64(cs["stock_weight_g"].(float64)) != wantW {
		t.Errorf("stock_weight_g %v != SQL %d", cs["stock_weight_g"], wantW)
	}
	var sumWh int64
	for _, w := range hmList(d["warehouses"]) {
		sumWh += int64(hmMap(w)["stock_weight_g"].(float64))
	}
	if sumWh != wantW {
		t.Errorf("Σ gudang %d != ringkasan %d", sumWh, wantW)
	}
	keys := map[string]map[string]any{}
	for _, it := range hmList(hmMap(d["attention"])["items"]) {
		keys[hmMap(it)["key"].(string)] = hmMap(it)
	}
	if k := keys["expired_product_stock"]; k == nil || k["severity"] != "danger" || k["count"].(float64) < 1 {
		t.Errorf("expired_product_stock: %v", k)
	}
	if k := keys["product_stock_without_location"]; k == nil || k["count"].(float64) < 1 {
		t.Errorf("product_stock_without_location: %v", k)
	}
	if k := keys["near_expiry_product_stock"]; k == nil {
		t.Errorf("near_expiry_product_stock hilang (seed punya stok 1 hari lagi kedaluwarsa)")
	}
	if k := keys["carcass_awaiting_receipt"]; k != nil {
		if sub, _ := k["subtitle"].(string); !strings.Contains(sub, " · potong ") {
			t.Errorf("subtitle karkas: %q", sub)
		}
	}
	hmNoMoney(t, "cold_storage", r)
	// Butir cold storage tak bocor ke Farm Manager.
	tk := hmLogins(h)
	for _, it := range hmList(hmMap(hmData(hmGet(h, tk.mgr, "/v1/home"))["attention"])["items"]) {
		if k := hmMap(it)["key"].(string); strings.Contains(k, "product_stock") || k == "shipments_not_departed" {
			t.Errorf("butir %s bukan milik varian manager", k)
		}
	}
}

func TestHmDashboardLingkupFarm(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	before := hmData(hmGet(h, tk.sa, "/v1/home"))
	hmSeedFarm2(t, h)
	after := hmData(hmGet(h, tk.sa, "/v1/home"))
	b, _ := json.Marshal(before["livestock_summary"])
	a, _ := json.Marshal(after["livestock_summary"])
	if string(a) != string(b) {
		t.Errorf("ringkasan ternak berubah karena data farm lain:\n%s\n%s", b, a)
	}
	rf := hmGet(h, tk.fin, "/v1/home")
	raw, _ := json.Marshal(rf.Body)
	if strings.Contains(string(raw), "OTHERFARM") || strings.Contains(string(raw), "9000000") {
		t.Errorf("data farm lain bocor ke beranda finance: %s", raw)
	}
	// X-Farm-Id farm lain → 403 farm_forbidden (bukan data).
	if r := h.do("GET", "/v1/home", tk.fin, nil, map[string]string{"X-Farm-Id": hmFarm2}); r.Status != 403 {
		t.Errorf("farm lain: %d %v", r.Status, r.Body)
	}
}

func TestHmDashboardParalel(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	hmInvoice(t, h, "INV-HM-PAR", seedCustPTAqiqah, 7, 2_000_000, 0)
	want, _ := json.Marshal(hmGet(h, tk.fin, "/v1/home").Body)
	var wg sync.WaitGroup
	errs := make(chan string, 24)
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("GET", "/v1/home", nil)
			req.Header.Set("Authorization", "Bearer "+tk.fin)
			req.Header.Set("X-Farm-Id", DevFarmID)
			rec := httptest.NewRecorder()
			h.app.Router.ServeHTTP(rec, req)
			var body map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			got, _ := json.Marshal(body)
			if rec.Code != 200 || string(got) != string(want) {
				errs <- rec.Body.String()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Errorf("respons paralel berbeda/gagal: %s", e)
	}
}

// --- pencarian ----------------------------------------------------------------------------------------

func hmSearch(h *harness, token, qs string) resp { return hmGet(h, token, "/v1/search?"+qs) }

func hmGroups(r resp) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, g := range hmList(hmData(r)["groups"]) {
		out[hmMap(g)["type"].(string)] = hmMap(g)
	}
	return out
}

func TestHmSearchCakupanPerPeran(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	hmInvoice(t, h, "INV-HM-TINI", seedCustBuTini, 3, 2_800_000, 0)

	// q "Tini": customer Bu Tini + invoice milik Bu Tini.
	scopes := func(r resp) []string { return hmStrs(hmData(r)["scopes"]) }
	rs := hmSearch(h, tk.sa, "q=Tini")
	if rs.Status != 200 || !hmEq(scopes(rs), []string{"livestock", "customer", "invoice", "partner", "meat_product", "carcass"}) {
		t.Fatalf("super admin: %d %v", rs.Status, rs.Body)
	}
	gs := hmGroups(rs)
	if gs["customer"] == nil || gs["invoice"] == nil {
		t.Fatalf("super admin harus menemukan customer & invoice: %v", rs.Body)
	}
	inv := hmMap(hmList(gs["invoice"]["items"])[0])
	if inv["total_amount"] == nil || inv["customer_name"] != "Bu Tini" {
		t.Errorf("invoice hit: %v", inv)
	}
	if int(hmData(rs)["total"].(float64)) != int(gs["customer"]["total"].(float64))+int(gs["invoice"]["total"].(float64)) {
		t.Errorf("total != Σ grup")
	}

	rm := hmSearch(h, tk.mgr, "q=Tini")
	if !hmEq(scopes(rm), []string{"livestock", "customer", "partner", "meat_product", "carcass"}) {
		t.Errorf("manager scopes: %v", scopes(rm))
	}
	if g := hmGroups(rm); g["invoice"] != nil || g["customer"] == nil {
		t.Errorf("manager: invoice tak boleh ada, customer harus ada: %v", rm.Body)
	}
	hmNoMoney(t, "manager", rm)

	ra := hmSearch(h, tk.abk, "q=Tini")
	if !hmEq(scopes(ra), []string{"livestock"}) || len(hmGroups(ra)) != 0 || hmData(ra)["total"].(float64) != 0 {
		t.Errorf("abk hanya boleh grup livestock dan Tini tak ditemukan: %v", ra.Body)
	}
	hmNoMoney(t, "abk", ra)

	rf := hmSearch(h, tk.fin, "q=Tini")
	if !hmEq(scopes(rf), []string{"livestock", "customer", "invoice", "partner", "meat_product"}) {
		t.Errorf("finance scopes: %v", scopes(rf)) // finance tanpa karkas
	}
	if hmMap(hmList(hmGroups(rf)["invoice"]["items"])[0])["total_amount"] == nil {
		t.Errorf("finance harus menerima total_amount")
	}
}

func TestHmSearchLivestockKodeLimitDanSaringJenis(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	r := hmSearch(h, tk.abk, "q=DMB&limit=2")
	if r.Status != 200 {
		t.Fatalf("%d %v", r.Status, r.Body)
	}
	g := hmGroups(r)["livestock"]
	if g == nil {
		t.Fatalf("tidak ada grup livestock: %v", r.Body)
	}
	items := hmList(g["items"])
	if len(items) != 2 || int(g["total"].(float64)) < 2 {
		t.Errorf("limit=2: %d butir, total %v", len(items), g["total"])
	}
	want := hmInt(t, h, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND eartag ILIKE '%DMB%'`, DevFarmID)
	if int64(g["total"].(float64)) != want {
		t.Errorf("total %v != SQL %d", g["total"], want)
	}
	re := regexp.MustCompile(`^([A-Z]+)-0*([0-9]+)$`)
	for _, it := range items {
		m := hmMap(it)
		et := m["eartag"].(string)
		sm := re.FindStringSubmatch(et)
		if sm == nil {
			continue
		}
		pad := strings.Repeat("0", 6-len(sm[2])) + sm[2]
		_ = pad
		if !strings.HasPrefix(m["code"].(string), "AF-"+sm[1]+"-") || len(m["code"].(string)) != len("AF-"+sm[1]+"-")+6 {
			t.Errorf("kode %q untuk eartag %q", m["code"], et)
		}
		if m["type"] != "livestock" || m["status"] == nil || m["sex"] == nil {
			t.Errorf("bentuk hit: %v", m)
		}
	}
	// Mencari lewat kode turunan (AF-…).
	if r := hmSearch(h, tk.abk, "q=AF-DMB"); hmData(r)["total"].(float64) < 1 {
		t.Errorf("pencarian lewat kode AF-DMB tidak menemukan apa pun")
	}
	// types: hanya grup yang diminta ∩ berizin.
	rt := hmSearch(h, tk.sa, "q=DMB&types=customer")
	if !hmEq(hmStrs(hmData(rt)["scopes"]), []string{"customer"}) || len(hmGroups(rt)) != 0 {
		t.Errorf("types=customer: %v", rt.Body)
	}
	if r := hmSearch(h, tk.abk, "q=DMB&types=invoice"); !hmEq(hmStrs(hmData(r)["scopes"]), []string{}) || hmData(r)["total"].(float64) != 0 {
		t.Errorf("abk types=invoice harus diabaikan: %v", r.Body)
	}
}

func TestHmSearchValidasi(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	for _, qs := range []string{"q=a", "q=", "q=%20%20a%20", ""} {
		r := hmSearch(h, tk.sa, qs)
		fields, _ := hmMap(r.Body["error"])["fields"].([]any)
		if r.Status != 422 || errCode(r) != "validation_failed" || len(fields) != 1 ||
			hmMap(fields[0])["field"] != "q" || hmMap(fields[0])["code"] != "too_small" || hmMap(fields[0])["message"] != "Ketik minimal 2 huruf atau angka." {
			t.Errorf("%q: %d %v", qs, r.Status, r.Body)
		}
	}
	if r := hmSearch(h, tk.sa, "q="+strings.Repeat("x", 65)); r.Status != 422 {
		t.Errorf("q 65 karakter: %d", r.Status)
	}
	if r := hmSearch(h, tk.sa, "q="+strings.Repeat("x", 64)); r.Status != 200 {
		t.Errorf("q 64 karakter: %d", r.Status)
	}
	for _, qs := range []string{"q=abc&limit=0", "q=abc&limit=21", "q=abc&limit=x", "q=abc&types=hewan"} {
		if r := hmSearch(h, tk.sa, qs); r.Status != 400 || errCode(r) != "bad_request" {
			t.Errorf("%s: %d %v", qs, r.Status, r.Body)
		}
	}
	// Karakter khusus LIKE tidak menjadi wildcard.
	for _, q := range []string{"%25%25", "__", "%5C%5C"} {
		if r := hmSearch(h, tk.sa, "q="+q); r.Status != 200 || hmData(r)["total"].(float64) != 0 {
			t.Errorf("q=%s harus 0 hasil: %v", q, r.Body)
		}
	}
	// Tidak ditemukan: total 0 + groups [] (bukan null).
	r := hmSearch(h, tk.sa, "q=zzzzzzqq")
	if hmData(r)["total"].(float64) != 0 {
		t.Errorf("total: %v", r.Body)
	}
	if g, ok := hmData(r)["groups"].([]any); !ok || len(g) != 0 {
		t.Errorf("groups harus [] : %v", hmData(r)["groups"])
	}
	if r := hmSearch(h, "", "q=abc"); r.Status != 401 {
		t.Errorf("tanpa token: %d", r.Status)
	}
}

func TestHmSearchLingkupFarm(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	hmSeedFarm2(t, h)
	for _, tok := range []string{tk.sa, tk.fin, tk.mgr, tk.abk} {
		for _, q := range []string{"OTHERFARM", "INV-OTHER", "Pelanggan", "Farm%20Lain"} {
			r := hmSearch(h, tok, "q="+q)
			raw, _ := json.Marshal(r.Body)
			if r.Status != 200 || hmData(r)["total"].(float64) != 0 || len(hmList(hmData(r)["groups"])) != 0 {
				t.Errorf("data farm lain bocor (q=%s): %s", q, raw)
			}
		}
	}
}

func TestHmSearchProdukDanKarkas(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)
	// Produk (stok 00001 punya lokasi, Karkas Domba) dan karkas seed.
	r := hmSearch(h, tk.mgr, "q=Karkas")
	g := hmGroups(r)
	if g["meat_product"] == nil {
		t.Fatalf("produk 'Karkas' harus ditemukan: %v", r.Body)
	}
	mp := hmMap(hmList(g["meat_product"]["items"])[0])
	if mp["product_name"] == nil || mp["stock_number"] == nil || mp["weight_g"] == nil {
		t.Errorf("bentuk meat_product: %v", mp)
	}
	hmNoMoney(t, "manager (produk)", r) // tanpa HPP/nilai stok
	var num string
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT number FROM carcasses WHERE farm_id = $1 ORDER BY number LIMIT 1`, DevFarmID).Scan(&num); err != nil {
		t.Skipf("seed tanpa karkas: %v", err)
	}
	rc := hmSearch(h, tk.mgr, "q="+num)
	gc := hmGroups(rc)["carcass"]
	if gc == nil {
		t.Fatalf("karkas %s tidak ditemukan: %v", num, rc.Body)
	}
	ci := hmMap(hmList(gc["items"])[0])
	if ci["number"] != num || ci["weight_g"] == nil {
		t.Errorf("bentuk carcass: %v", ci)
	}
	if _, ok := ci["grade"]; !ok {
		t.Errorf("carcass.grade harus ada (null bila belum tersimpan)")
	}
	// Finance tidak punya carcass.view.
	if _, ok := hmGroups(hmSearch(h, tk.fin, "q="+num))["carcass"]; ok {
		t.Errorf("finance tak boleh menerima grup carcass")
	}
}

// --- scan ---------------------------------------------------------------------------------------------

func TestHmScanResolve(t *testing.T) {
	h := hmEnv(t)
	tk := hmLogins(h)

	r := hmGet(h, tk.abk, "/v1/scan/resolve?code=%20k1-a1%20&source=manual")
	if r.Status != 200 {
		t.Fatalf("%d %v", r.Status, r.Body)
	}
	d := hmData(r)
	if d["code"] != "K1-A1" {
		t.Errorf("code %v", d["code"])
	}
	blk := d["id"].(string)
	occ := hmInt(t, h, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND status = 'active' AND block_id = $2`, DevFarmID, blk)
	if int64(d["occupied_count"].(float64)) != occ {
		t.Errorf("occupied_count %v != SQL %d", d["occupied_count"], occ)
	}
	capa := int64(d["capacity"].(float64))
	rem := capa - occ
	if rem < 0 {
		rem = 0
	}
	if int64(d["remaining_count"].(float64)) != rem {
		t.Errorf("remaining_count %v, mau %d", d["remaining_count"], rem)
	}
	sum := hmInt(t, h, `SELECT coalesce(sum(last_weight_g), 0) FROM livestock WHERE farm_id = $1 AND status = 'active' AND block_id = $2`, DevFarmID, blk)
	if int64(d["total_weight_g"].(float64)) != sum {
		t.Errorf("total_weight_g %v != SQL %d", d["total_weight_g"], sum)
	}
	male := hmInt(t, h, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND status = 'active' AND block_id = $2 AND sex = 'male'`, DevFarmID, blk)
	if int64(d["male_count"].(float64)) != male || int64(d["male_count"].(float64))+int64(d["female_count"].(float64)) != occ {
		t.Errorf("male/female: %v", d)
	}
	if !hmEq(hmStrs(d["allowed_actions"]), []string{"view_block"}) {
		t.Errorf("allowed_actions: %v", d["allowed_actions"])
	}
	if hmMap(d["pen"])["name"] == nil {
		t.Errorf("pen: %v", d["pen"])
	}
	hmNoMoney(t, "abk scan", r)

	// Blok kosong → 200, hitungan 0, bobot null.
	hmExec(t, h, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, '01930000-0000-7000-8000-000000000101', 'HM', 'K1-HM', 10)`, id.New(), DevFarmID)
	re := hmData(hmGet(h, tk.mgr, "/v1/scan/resolve?code=K1-HM"))
	if re["occupied_count"].(float64) != 0 || re["remaining_count"].(float64) != 10 || re["is_full"] != false ||
		re["avg_weight_g"] != nil || re["max_weight_g"] != nil || re["min_weight_g"] != nil || re["last_weighed_on"] != nil || re["total_weight_g"].(float64) != 0 {
		t.Errorf("blok kosong: %v", re)
	}
	// Blok penuh.
	hmExec(t, h, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, '01930000-0000-7000-8000-000000000101', 'HF', 'K1-HF', 1)`, id.New(), DevFarmID)
	hmExec(t, h, `INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, last_weight_g, last_weighed_on, pen_id, block_id, condition)
		SELECT $1, $2, 'HM-FULL-1', 'female', 'purchase', current_date, 30000, 32000, current_date - 3, '01930000-0000-7000-8000-000000000101', b.id, 'sick'
		FROM blocks b WHERE b.code = 'K1-HF'`, id.New(), DevFarmID)
	rf := hmData(hmGet(h, tk.mgr, "/v1/scan/resolve?code=k1-hf"))
	if rf["is_full"] != true || rf["remaining_count"].(float64) != 0 || rf["occupied_count"].(float64) != 1 || rf["sick_count"].(float64) != 1 ||
		rf["avg_weight_g"].(float64) != 32000 || rf["last_weighed_on"] != httpx.FormatDate(time.Now().AddDate(0, 0, -3)) {
		t.Errorf("blok penuh: %v", rf)
	}

	// 404: kamera vs manual (kalimat berbeda), blok farm lain.
	hmSeedFarm2(t, h)
	nc := hmGet(h, tk.abk, "/v1/scan/resolve?code=ZZ-A1&source=camera")
	if nc.Status != 404 || errCode(nc) != "not_found" || hmMap(nc.Body["error"])["message"] != "Kode “ZZ-A1” bukan QR blok kandang." {
		t.Errorf("404 kamera/farm lain: %d %v", nc.Status, nc.Body)
	}
	nm := hmGet(h, tk.abk, "/v1/scan/resolve?code=xx-99&source=manual")
	if nm.Status != 404 || hmMap(nm.Body["error"])["message"] != "Blok “XX-99” tidak ditemukan." {
		t.Errorf("404 manual: %d %v", nm.Status, nm.Body)
	}
	if nd := hmGet(h, tk.abk, "/v1/scan/resolve?code=xx-99"); nd.Status != 404 || !strings.HasPrefix(hmMap(nd.Body["error"])["message"].(string), "Kode “XX-99”") {
		t.Errorf("source bawaan = camera: %v", nd.Body)
	}
	// 422 / 400.
	r422 := hmGet(h, tk.abk, "/v1/scan/resolve?code=%20%20")
	fs, _ := hmMap(r422.Body["error"])["fields"].([]any)
	if r422.Status != 422 || errCode(r422) != "validation_failed" || len(fs) != 1 || hmMap(fs[0])["field"] != "code" || hmMap(fs[0])["message"] != "Kode blok wajib diisi." {
		t.Errorf("422: %d %v", r422.Status, r422.Body)
	}
	if r := hmGet(h, tk.abk, "/v1/scan/resolve"); r.Status != 422 {
		t.Errorf("tanpa code: %d", r.Status)
	}
	if r := hmGet(h, tk.abk, "/v1/scan/resolve?code="+strings.Repeat("A", 65)); r.Status != 422 {
		t.Errorf("code 65: %d", r.Status)
	}
	if r := hmGet(h, tk.abk, "/v1/scan/resolve?code=K1-A1&source=nfc"); r.Status != 400 || errCode(r) != "bad_request" {
		t.Errorf("source buruk: %d %v", r.Status, r.Body)
	}
	// 403 tanpa scan.use; tanpa farm.view → tidak ada view_block.
	noScan := hmAddAccount(t, h, "noscan@afms.test", "tanpa_scan", "dashboard.view", "farm.view")
	if r := hmGet(h, noScan, "/v1/scan/resolve?code=K1-A1"); r.Status != 403 || errCode(r) != "forbidden" {
		t.Errorf("tanpa scan.use: %d %v", r.Status, r.Body)
	}
	scanOnly := hmAddAccount(t, h, "scanonly@afms.test", "hanya_scan", "scan.use")
	if r := hmGet(h, scanOnly, "/v1/scan/resolve?code=K1-A1"); r.Status != 200 || len(hmStrs(hmData(r)["allowed_actions"])) != 0 {
		t.Errorf("tanpa farm.view: %d %v", r.Status, r.Body)
	}
}

// --- lookup umum --------------------------------------------------------------------------------------

var hmLookupOnce sync.Once

func hmRegisterLookup() {
	hmLookupOnce.Do(func() {
		umum.RegisterLookup("hm-things", umum.LookupFunc{
			AnyPermission: []string{"finance.view"}, FilterNames: []string{"kind"},
			Fn: func(ctx context.Context, q umum.LookupQuery) (umum.LookupPage, error) {
				if q.Filters["kind"] == "bad" {
					return umum.LookupPage{}, apperr.BadRequest("Nilai kind tidak dikenal.")
				}
				all := []umum.LookupItem{{ID: id.New(), Label: "Alfa"}, {ID: id.New(), Label: "Beta"}, {ID: id.New(), Label: "Gamma"}}
				var out []umum.LookupItem
				for _, it := range all {
					if q.Q == "" || strings.Contains(strings.ToLower(it.Label), strings.ToLower(q.Q)) {
						out = append(out, it)
					}
				}
				next := ""
				if len(out) > q.Limit {
					out, next = out[:q.Limit], "c1"
				}
				return umum.LookupPage{Items: out, NextCursor: next, Total: len(all)}, nil
			},
		})
	})
}

func TestHmLookupKerangka(t *testing.T) {
	hmRegisterLookup()
	h := hmEnv(t)
	tk := hmLogins(h)
	if r := hmGet(h, tk.fin, "/v1/lookups/tidak-terdaftar"); r.Status != 404 || errCode(r) != "not_found" {
		t.Errorf("nama tak terdaftar: %d %v", r.Status, r.Body)
	}
	if r := hmGet(h, tk.mgr, "/v1/lookups/hm-things"); r.Status != 403 || errCode(r) != "forbidden" {
		t.Errorf("tanpa izin: %d %v", r.Status, r.Body)
	}
	r := hmGet(h, tk.fin, "/v1/lookups/hm-things?limit=2")
	if r.Status != 200 || len(hmList(r.Body["data"])) != 2 || hmMap(r.Body["page"])["has_more"] != true || hmMap(r.Body["page"])["next_cursor"] != "c1" {
		t.Errorf("paging: %d %v", r.Status, r.Body)
	}
	if r := hmGet(h, tk.fin, "/v1/lookups/hm-things?q=ga"); len(hmList(r.Body["data"])) != 1 {
		t.Errorf("q=ga: %v", r.Body)
	}
	if r := hmGet(h, tk.fin, "/v1/lookups/hm-things?kind=bad"); r.Status != 400 {
		t.Errorf("galat provider: %d", r.Status)
	}
	if r := hmGet(h, tk.fin, "/v1/lookups/hm-things?zzz=1"); r.Status != 400 || errCode(r) != "bad_request" {
		t.Errorf("saringan tak dikenal: %d %v", r.Status, r.Body)
	}
	if r := hmGet(h, tk.fin, "/v1/lookups/hm-things?ids=bukan-uuid"); r.Status != 400 {
		t.Errorf("ids buruk: %d", r.Status)
	}
	// Rute lookup spesifik milik domain tetap didahulukan (bukan 404 dari kerangka).
	if r := hmGet(h, tk.mgr, "/v1/lookups/pens"); r.Status != 200 || len(hmList(r.Body["data"])) == 0 {
		t.Errorf("/v1/lookups/pens: %d %v", r.Status, r.Body)
	}
}

// --- unit murni (formatter) di paket home ada di internal/modules/home/home_test.go ---------------------

var _ = time.Now
