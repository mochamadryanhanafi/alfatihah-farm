package app

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

// Uji agregat dashboard / scan / trace. Memakai skema produksi (FK lintas domain utuh): testdb.NewIntegration + NewWithDB.

type dshEnv struct {
	h                                   *harness
	sa, mgr, abk, fin, noFarm, onlyDash string
	farm2                               string
	carcassID, carcassNo                string
	lotID, lotNo, batchID, batchNo      string
	shipID, shipNo, dnNo                string
	livID, eartag                       string
	blockCode, customerName             string
	overdueID                           string
}

func dshExec(t *testing.T, h *harness, sql string, args ...any) {
	t.Helper()
	if _, err := h.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("dsh sql: %v\n%s", err, sql)
	}
}

func dshAccount(t *testing.T, h *harness, email, role string, perms ...string) string {
	t.Helper()
	ctx := context.Background()
	pool := h.app.DB.Pool()
	var roleID string
	if err := pool.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true)
		ON CONFLICT (code) DO UPDATE SET label = EXCLUDED.label RETURNING id`, id.New(), role).Scan(&roleID); err != nil {
		t.Fatal(err)
	}
	for _, p := range perms {
		dshExec(t, h, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2) ON CONFLICT DO NOTHING`, roleID, p)
	}
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	uid := id.New()
	dshExec(t, h, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, email, email, hash)
	dshExec(t, h, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID)
	return h.login(email)
}

func dshSetup(t *testing.T) *dshEnv {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, app: a}
	e := &dshEnv{h: h}
	ctx := context.Background()
	pool := d.Pool()
	// trace.view bagi farm_manager/finance sudah ada di matriks seed admincore; abk memang tidak punya.
	e.sa, e.mgr, e.abk, e.fin = h.login("superadmin@afms.test"), h.login("manager@afms.test"), h.login("abk@afms.test"), h.login("finance@afms.test")
	e.noFarm = dshAccount(t, h, "dsh-nodash@afms.test", "dsh_none", "livestock.view")
	e.onlyDash = dshAccount(t, h, "dsh-only@afms.test", "dsh_only", "dashboard.view")

	// Data rujukan dari seed.
	if err := pool.QueryRow(ctx, `SELECT id::text, eartag FROM livestock WHERE farm_id = $1 ORDER BY eartag LIMIT 1`, DevFarmID).Scan(&e.livID, &e.eartag); err != nil {
		t.Fatalf("seed ternak kosong: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT code FROM blocks WHERE farm_id = $1 ORDER BY code LIMIT 1`, DevFarmID).Scan(&e.blockCode); err != nil {
		t.Fatal(err)
	}
	var custID string
	if err := pool.QueryRow(ctx, `SELECT id::text, name FROM customers WHERE farm_id = $1 ORDER BY name LIMIT 1`, DevFarmID).Scan(&custID, &e.customerName); err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(httpx.Jakarta)
	day := func(offset int) string { return today.AddDate(0, 0, offset).Format("2006-01-02") }

	// Dua invoice: satu lewat jatuh tempo (Rp 5 jt, belum bayar), satu bayar sebagian (3 jt, terbayar 1 jt, belum jatuh tempo).
	e.overdueID = id.New()
	for _, iv := range []struct {
		id, num, status string
		total, paid     int64
		due             string
	}{
		{e.overdueID, "INV-DSH-0001", "unpaid", 5_000_000, 0, day(-10)},
		{id.New(), "INV-DSH-0002", "partially_paid", 3_000_000, 1_000_000, day(+20)},
		{id.New(), "INV-DSH-0003", "paid", 9_000_000, 9_000_000, day(-30)},
	} {
		dshExec(t, h, `INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
			VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $8, $9, 'x', 'live')`, iv.id, DevFarmID, iv.num, iv.status, custID, day(-40), iv.due, iv.total, iv.paid)
	}
	// Pendapatan & biaya periode ini (selain seed): tepat Rp 10 jt dan Rp 4 jt hari ini.
	rev := id.New()
	dshExec(t, h, `INSERT INTO revenues (id, farm_id, number, date, status, source, party_name, category_name, total_amount) VALUES ($1, $2, 'REV-DSH-0001', $3::date, 'posted', 'manual', 'Uji', 'Uji', 10000000)`, rev, DevFarmID, day(0))
	dshExec(t, h, `INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount) VALUES ($1, $2, 'BIAYA-DSH-0001', $3::date, 'manual', $4, 4000000)`, id.New(), DevFarmID, day(0), DevCategoryOperational)

	// Notifikasi: satu bebas rupiah, satu dengan rupiah + versi polos, satu dengan rupiah tanpa versi polos.
	for i, n := range []struct{ title, msg, plain string }{
		{"Info stok", "Stok pakan menipis.", ""},
		{"Invoice jatuh tempo", "Invoice INV-DSH-0001 Rp 5.000.000 lewat jatuh tempo.", "Invoice INV-DSH-0001 lewat jatuh tempo."},
		{"Rahasia", "Nilai Rp 9.999.999 tercatat.", ""},
	} {
		var plain any
		if n.plain != "" {
			plain = n.plain
		}
		dshExec(t, h, `INSERT INTO notifications (id, farm_id, type, severity, title, message, message_plain, required_permission, created_at)
			VALUES ($1, $2, 'dsh_uji', 'info', $3, $4, $5, 'dashboard.view', now() + make_interval(secs => $6::int))`, id.New(), DevFarmID, n.title, n.msg, plain, i)
	}

	// Rantai trace: karkas seed → LOT → surat jalan → pengiriman.
	if err := pool.QueryRow(ctx, `SELECT c.id::text, c.number, c.slaughter_batch_id::text, sb.number FROM carcasses c JOIN slaughter_batches sb ON sb.id = c.slaughter_batch_id
		WHERE c.farm_id = $1 ORDER BY c.number LIMIT 1`, DevFarmID).Scan(&e.carcassID, &e.carcassNo, &e.batchID, &e.batchNo); err != nil {
		t.Fatalf("seed karkas kosong: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT livestock_id::text, eartag FROM carcasses WHERE id = $1`, e.carcassID).Scan(&e.livID, &e.eartag); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id::text, number FROM product_stocks WHERE farm_id = $1 ORDER BY number LIMIT 1`, DevFarmID).Scan(&e.lotID, &e.lotNo); err != nil {
		t.Fatal(err)
	}
	dshExec(t, h, `INSERT INTO product_stock_carcasses (product_stock_id, carcass_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, e.lotID, e.carcassID)
	dnID := id.New()
	e.dnNo, e.shipNo, e.shipID = "SJ-DSH-0001", "KIRIM-DSH-0001", id.New()
	dshExec(t, h, `INSERT INTO delivery_notes (id, farm_id, number, type, customer_id, date, destination, destination_city) VALUES ($1, $2, $3, 'meat_product', $4, $5::date, 'Gudang Customer', 'Solo')`, dnID, DevFarmID, e.dnNo, custID, day(-1))
	dshExec(t, h, `INSERT INTO delivery_note_items (id, farm_id, delivery_note_id, seq, source_type, title, carcass_id, stock_id, qty, unit, weight_g) VALUES ($1, $2, $3, 1, 'carcass', 'Karkas', $4, $5, 1, 'ekor', 18000)`, id.New(), DevFarmID, dnID, e.carcassID, e.lotID)
	dshExec(t, h, `INSERT INTO shipments (id, delivery_note_id, farm_id, number, status, departed_at) VALUES ($1, $2, $3, $4, 'in_transit', now())`, e.shipID, dnID, DevFarmID, e.shipNo)

	// Farm lain: data tidak boleh bocor.
	e.farm2 = id.New()
	dshExec(t, h, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, e.farm2)
	return e
}

func dshData(t *testing.T, r resp) map[string]any {
	t.Helper()
	d, ok := r.Body["data"].(map[string]any)
	if !ok {
		t.Fatalf("respons tanpa data objek: status %d %v", r.Status, r.Body)
	}
	return d
}

func dshRaw(r resp) string { b, _ := json.Marshal(r.Body); return string(b) }

func dshNum(t *testing.T, v any) int64 {
	t.Helper()
	f, ok := v.(float64)
	if !ok {
		t.Fatalf("bukan angka: %v (%T)", v, v)
	}
	return int64(f)
}

func TestDshDashboard(t *testing.T) {
	e := dshSetup(t)
	h := e.h
	ctx := context.Background()
	pool := h.app.DB.Pool()

	t.Run("izin dan bentuk dasar", func(t *testing.T) {
		if r := h.do("GET", "/v1/dashboard", "", nil, nil); r.Status != 401 {
			t.Fatalf("tanpa token: %d", r.Status)
		}
		if r := h.do("GET", "/v1/dashboard", e.noFarm, nil, nil); r.Status != 403 {
			t.Fatalf("tanpa dashboard.view harus 403: %d", r.Status)
		}
		r := h.do("GET", "/v1/dashboard", e.onlyDash, nil, nil) // hanya dashboard.view: tak ada blok data, tetap 200
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		d := dshData(t, r)
		for _, k := range []string{"population", "intakes", "conditions", "operations", "finance", "slaughter_storage", "overdue_invoices"} {
			if _, has := d[k]; has {
				t.Errorf("blok %s tidak boleh ada tanpa izinnya", k)
			}
		}
		if _, ok := d["latest_alerts"].([]any); !ok {
			t.Errorf("latest_alerts harus berupa array: %v", d["latest_alerts"])
		}
		if raw := dshRaw(r); strings.Contains(raw, "_amount") {
			t.Errorf("rupiah bocor: %s", raw)
		}
	})

	t.Run("super admin: semua blok + angka cocok dengan basis data", func(t *testing.T) {
		r := h.do("GET", "/v1/dashboard", e.sa, nil, nil)
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		d := dshData(t, r)
		meta := d["meta"].(map[string]any)["period"].(map[string]any)
		if meta["key"] != "this_month" {
			t.Errorf("periode bawaan: %v", meta)
		}
		pop := d["population"].(map[string]any)
		var active, male, quar int64
		if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE sex = 'male'), count(*) FILTER (WHERE is_quarantined) FROM livestock WHERE farm_id = $1 AND status = 'active'`, DevFarmID).Scan(&active, &male, &quar); err != nil {
			t.Fatal(err)
		}
		if active == 0 {
			t.Fatal("seed tanpa ternak aktif")
		}
		if dshNum(t, pop["in_stock_count"]) != active || dshNum(t, pop["male_count"]) != male || dshNum(t, pop["quarantined_count"]) != quar {
			t.Errorf("populasi %v ≠ db (%d,%d,%d)", pop, active, male, quar)
		}
		if dshNum(t, pop["male_count"])+dshNum(t, pop["female_count"]) != active {
			t.Errorf("jantan+betina ≠ stok")
		}
		if pop["ready_to_slaughter_count"] != nil {
			t.Errorf("pengaturan kosong → ready_to_slaughter_count harus null: %v", pop["ready_to_slaughter_count"])
		}
		fin := d["finance"].(map[string]any)
		var seedRev, seedExp int64
		_ = pool.QueryRow(ctx, `SELECT coalesce(sum(total_amount),0) FROM revenues WHERE farm_id = $1 AND status = 'posted' AND date BETWEEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta')::date AND (date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + interval '1 month - 1 day')::date`, DevFarmID).Scan(&seedRev)
		_ = pool.QueryRow(ctx, `SELECT coalesce(sum(amount),0) FROM expenses WHERE farm_id = $1 AND status = 'posted' AND date BETWEEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta')::date AND (date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + interval '1 month - 1 day')::date`, DevFarmID).Scan(&seedExp)
		if seedRev < 10_000_000 || dshNum(t, fin["revenue_amount"]) != seedRev || dshNum(t, fin["expense_amount"]) != seedExp ||
			dshNum(t, fin["profit_amount"]) != seedRev-seedExp {
			t.Errorf("finance %v ≠ rev %d exp %d", fin, seedRev, seedExp)
		}
		var wantRecv, wantOdN, wantOdSum int64
		_ = pool.QueryRow(ctx, `SELECT coalesce(sum(total_amount - paid_amount), 0) FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid')`, DevFarmID).Scan(&wantRecv)
		_ = pool.QueryRow(ctx, `SELECT count(*), coalesce(sum(total_amount - paid_amount), 0) FROM invoices WHERE farm_id = $1 AND status IN ('unpaid', 'partially_paid') AND due_date < (now() AT TIME ZONE 'Asia/Jakarta')::date`, DevFarmID).Scan(&wantOdN, &wantOdSum)
		if wantRecv < 7_000_000 || dshNum(t, fin["receivable_amount"]) != wantRecv {
			t.Errorf("piutang: %v ≠ %d", fin["receivable_amount"], wantRecv)
		}
		od := d["overdue_invoices"].(map[string]any)
		if wantOdN < 1 || dshNum(t, od["count"]) != wantOdN || dshNum(t, od["outstanding_amount"]) != wantOdSum {
			t.Errorf("overdue: %v ≠ %d/%d", od, wantOdN, wantOdSum)
		}
		var it map[string]any
		for _, x := range od["items"].([]any) {
			if x.(map[string]any)["number"] == "INV-DSH-0001" {
				it = x.(map[string]any)
			}
		}
		if it == nil || dshNum(t, it["days_overdue"]) != 10 || it["customer_name"] != e.customerName || dshNum(t, it["outstanding_amount"]) != 5_000_000 {
			t.Errorf("item overdue: %v", od["items"])
		}
		ops := d["operations"].(map[string]any)
		for _, k := range []string{"pen_count", "capacity", "utilization_percent", "block_count", "empty_block_count", "weighed_today_count", "transferred_today_count"} {
			if _, ok := ops[k]; !ok {
				t.Errorf("operations.%s hilang", k)
			}
		}
		ss := d["slaughter_storage"].(map[string]any)
		for _, k := range []string{"slaughtered_count", "yield_percent", "carcass_count", "cold_storage_stock_weight_g", "utilization_percent", "near_expiry_count", "expired_count"} {
			if _, ok := ss[k]; !ok {
				t.Errorf("slaughter_storage.%s hilang", k)
			}
		}
		// Disembelih = semua karkas (tanpa saringan periode); rendemen tertimbang.
		var wantCarc, wantLive, wantCw int64
		_ = pool.QueryRow(ctx, `SELECT count(*), coalesce(sum(live_weight_g),0), coalesce(sum(carcass_weight_g),0) FROM carcasses WHERE farm_id = $1`, DevFarmID).Scan(&wantCarc, &wantLive, &wantCw)
		if wantCarc < 1 || dshNum(t, ss["slaughtered_count"]) != wantCarc {
			t.Errorf("slaughtered_count %v ≠ semua karkas %d", ss["slaughtered_count"], wantCarc)
		}
		if y, ok := ss["yield_percent"].(float64); !ok || y != percent1Test(wantCw, wantLive) {
			t.Errorf("yield_percent %v ≠ %v", ss["yield_percent"], percent1Test(wantCw, wantLive))
		}
		old := dshData(t, h.do("GET", "/v1/dashboard?period=custom&from=2001-01-01&to=2001-01-31", e.sa, nil, nil))["slaughter_storage"].(map[string]any)
		if dshNum(t, old["slaughtered_count"]) != wantCarc {
			t.Errorf("periode lain mengubah slaughtered_count: %v", old["slaughtered_count"])
		}
		if len(d["latest_alerts"].([]any)) == 0 || len(d["latest_alerts"].([]any)) > 5 {
			t.Errorf("latest_alerts: %v", d["latest_alerts"])
		}
		if len(d["conditions"].(map[string]any)["items"].([]any)) != 6 {
			t.Errorf("kondisi harus 6 baris")
		}
	})

	t.Run("manager tanpa uang; notifikasi memakai teks polos", func(t *testing.T) {
		r := h.do("GET", "/v1/dashboard", e.mgr, nil, nil)
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		d := dshData(t, r)
		for _, k := range []string{"finance", "overdue_invoices"} {
			if _, has := d[k]; has {
				t.Errorf("manager tidak boleh menerima %s", k)
			}
		}
		raw := dshRaw(r)
		if strings.Contains(raw, "_amount") || strings.Contains(raw, "Rp ") {
			t.Errorf("rupiah bocor ke manager: %s", raw)
		}
		titles := map[string]string{}
		for _, a := range d["latest_alerts"].([]any) {
			m := a.(map[string]any)
			titles[m["title"].(string)] = m["message"].(string)
		}
		if titles["Invoice jatuh tempo"] != "Invoice INV-DSH-0001 lewat jatuh tempo." {
			t.Errorf("harus pakai message_plain: %v", titles)
		}
		if _, has := titles["Rahasia"]; has {
			t.Errorf("notifikasi berisi rupiah tanpa versi polos harus dibuang untuk peran tanpa finance.view")
		}
		// Finance melihat teks asli.
		rf := h.do("GET", "/v1/dashboard", e.fin, nil, nil)
		if !strings.Contains(dshRaw(rf), "Rp 5.000.000") {
			t.Errorf("finance harus melihat message asli: %s", dshRaw(rf))
		}
		if _, ok := dshData(t, rf)["finance"]; !ok {
			t.Errorf("finance harus punya blok finance")
		}
	})

	t.Run("ABK tidak pernah menerima rupiah", func(t *testing.T) {
		r := h.do("GET", "/v1/dashboard?period=this_year", e.abk, nil, nil)
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		if raw := dshRaw(r); strings.Contains(raw, "_amount") || strings.Contains(raw, "Rp ") || strings.Contains(raw, "_price") {
			t.Errorf("rupiah bocor ke ABK: %s", raw)
		}
		d := dshData(t, r)
		if _, has := d["slaughter_storage"]; has {
			if _, c := d["slaughter_storage"].(map[string]any)["cold_storage_stock_weight_g"]; c {
				t.Errorf("ABK tanpa inventory.view tidak boleh menerima stok cold storage")
			}
		}
	})

	t.Run("periode dan saringan", func(t *testing.T) {
		for _, q := range []string{"period=bogus", "period=custom", "period=custom&from=2026-02-01&to=2026-01-01", "period=custom&from=x&to=y",
			"pen_id=bukan-uuid", "customer_id=1", "livestock_status=zzz"} {
			if r := h.do("GET", "/v1/dashboard?"+q, e.sa, nil, nil); r.Status != 400 || errCode(r) != "bad_request" {
				t.Errorf("%s: status %d code %s", q, r.Status, errCode(r))
			}
		}
		r := h.do("GET", "/v1/dashboard?period=custom&from=2026-01-01&to=2026-03-31", e.sa, nil, nil)
		p := dshData(t, r)["meta"].(map[string]any)["period"].(map[string]any)
		if r.Status != 200 || p["from"] != "2026-01-01" || p["to"] != "2026-03-31" || p["key"] != "custom" {
			t.Errorf("custom: %v", r.Body)
		}
		// Rentang lampau: pendapatan 0 dan margin null.
		fin := dshData(t, h.do("GET", "/v1/dashboard?period=custom&from=2001-01-01&to=2001-01-31", e.sa, nil, nil))["finance"].(map[string]any)
		if dshNum(t, fin["revenue_amount"]) != 0 || fin["margin_percent"] != nil {
			t.Errorf("rentang kosong: %v", fin)
		}
		// pen_id: populasi dikurangi ke satu kandang; saringan tercatat di meta.filters_honored.
		var pen string
		var inPen int64
		if err := pool.QueryRow(ctx, `SELECT pen_id::text, count(*) FROM livestock WHERE farm_id = $1 AND status = 'active' GROUP BY pen_id ORDER BY count(*) DESC LIMIT 1`, DevFarmID).Scan(&pen, &inPen); err != nil {
			t.Fatal(err)
		}
		rp := h.do("GET", "/v1/dashboard?pen_id="+pen, e.sa, nil, nil)
		dp := dshData(t, rp)
		if got := dshNum(t, dp["population"].(map[string]any)["in_stock_count"]); got != inPen {
			t.Errorf("pen_id: %d ≠ %d", got, inPen)
		}
		fh := dp["meta"].(map[string]any)["filters_honored"].(map[string]any)
		if fh["population"] == nil || fh["operations"] == nil || fh["finance"] != nil {
			t.Errorf("filters_honored: %v", fh)
		}
		if got := dshNum(t, dp["operations"].(map[string]any)["pen_count"]); got != 1 {
			t.Errorf("operations.pen_count dengan pen_id = %d", got)
		}
		// customer_id: hanya memengaruhi finance; invoice customer lain tidak dihitung.
		other := id.New()
		dshExec(t, h, `INSERT INTO customers (id, farm_id, name) VALUES ($1, $2, 'Customer Lain')`, other, DevFarmID)
		fo := dshData(t, h.do("GET", "/v1/dashboard?customer_id="+other, e.sa, nil, nil))["finance"].(map[string]any)
		if dshNum(t, fo["receivable_amount"]) != 0 || dshNum(t, fo["revenue_amount"]) != 0 {
			t.Errorf("customer_id lain: %v", fo)
		}
		// pengaturan siap potong aktif → hitungan tidak null.
		dshExec(t, h, `INSERT INTO farm_settings (farm_id, key, value) VALUES ($1, 'general', '{"operations":{"slaughter_ready_weight_g": 1000}}') ON CONFLICT (farm_id, key) DO UPDATE SET value = EXCLUDED.value`, DevFarmID)
		pp := dshData(t, h.do("GET", "/v1/dashboard", e.sa, nil, nil))["population"].(map[string]any)
		if pp["ready_to_slaughter_count"] == nil {
			t.Errorf("siap potong harus terisi bila pengaturan ada")
		}
		dshExec(t, h, `DELETE FROM farm_settings WHERE farm_id = $1 AND key = 'general'`, DevFarmID)
	})

	t.Run("lingkup farm", func(t *testing.T) {
		before := dshData(t, h.do("GET", "/v1/dashboard", e.sa, nil, nil))["population"].(map[string]any)["in_stock_count"]
		pen := id.New()
		dshExec(t, h, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'K-Lain', 'KL')`, pen, e.farm2)
		dshExec(t, h, `INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id) VALUES ($1, $2, 'LAIN-1', 'male', 'born_on_farm', current_date, 10000, $3)`, id.New(), e.farm2, pen)
		after := dshData(t, h.do("GET", "/v1/dashboard", e.sa, nil, nil))["population"].(map[string]any)["in_stock_count"]
		if before != after {
			t.Errorf("ternak farm lain ikut terhitung: %v → %v", before, after)
		}
		if r := h.do("GET", "/v1/scan/identify?code=LAIN-1", e.sa, nil, nil); r.Status != 404 {
			t.Errorf("scan ternak farm lain harus 404: %d", r.Status)
		}
	})

	t.Run("tren", func(t *testing.T) {
		r := h.do("GET", "/v1/dashboard/trends", e.sa, nil, nil)
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		d := dshData(t, r)
		fm := d["finance_monthly"].([]any)
		if len(fm) != 6 {
			t.Fatalf("finance_monthly 6 bulan: %d", len(fm))
		}
		last := fm[5].(map[string]any)
		if last["month"] != time.Now().In(httpx.Jakarta).Format("2006-01") || dshNum(t, last["revenue_amount"]) < 10_000_000 ||
			dshNum(t, last["profit_amount"]) != dshNum(t, last["revenue_amount"])-dshNum(t, last["expense_amount"]) {
			t.Errorf("bulan berjalan: %v", last)
		}
		if len(dshData(t, h.do("GET", "/v1/dashboard/trends?months=12", e.sa, nil, nil))["finance_monthly"].([]any)) != 12 {
			t.Errorf("months=12")
		}
		for _, q := range []string{"months=0", "months=13", "months=x", "period=custom"} {
			if r := h.do("GET", "/v1/dashboard/trends?"+q, e.sa, nil, nil); r.Status != 400 {
				t.Errorf("%s: %d", q, r.Status)
			}
		}
		pv := d["population_vs_capacity"].([]any)
		if len(pv) == 0 || pv[0].(map[string]any)["pen"].(map[string]any)["name"] == nil {
			t.Errorf("population_vs_capacity: %v", pv)
		}
		var total int64
		for _, s := range d["status_composition"].([]any) {
			total += dshNum(t, s.(map[string]any)["count"])
		}
		var all int64
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1`, DevFarmID).Scan(&all)
		if len(d["status_composition"].([]any)) != 5 || total != all {
			t.Errorf("status_composition: total %d ≠ %d", total, all)
		}
		ie := d["intake_exit"].(map[string]any)
		if ie["granularity"] != "day" || len(ie["points"].([]any)) < 28 {
			t.Errorf("intake_exit bulan ini harus harian: %v", ie["granularity"])
		}
		iy := dshData(t, h.do("GET", "/v1/dashboard/trends?period=this_year", e.sa, nil, nil))["intake_exit"].(map[string]any)
		if iy["granularity"] != "month" || len(iy["points"].([]any)) != 12 {
			t.Errorf("intake_exit tahun ini harus 12 bulan: %v", iy["granularity"])
		}
		// Manager: tanpa finance_monthly; ABK: tanpa uang sama sekali.
		dm := dshData(t, h.do("GET", "/v1/dashboard/trends", e.mgr, nil, nil))
		if _, has := dm["finance_monthly"]; has {
			t.Errorf("manager tidak boleh menerima finance_monthly")
		}
		if raw := dshRaw(h.do("GET", "/v1/dashboard/trends", e.abk, nil, nil)); strings.Contains(raw, "_amount") {
			t.Errorf("rupiah bocor lewat tren ke ABK: %s", raw)
		}
		// Finance (tanpa farm.view): tanpa population_vs_capacity; punya finance_monthly.
		df := dshData(t, h.do("GET", "/v1/dashboard/trends", e.fin, nil, nil))
		if _, has := df["population_vs_capacity"]; has {
			t.Errorf("finance tanpa farm.view tidak boleh menerima population_vs_capacity")
		}
		if _, has := df["finance_monthly"]; !has {
			t.Errorf("finance harus menerima finance_monthly")
		}
		if r := h.do("GET", "/v1/dashboard/trends", e.noFarm, nil, nil); r.Status != 403 {
			t.Errorf("tanpa dashboard.view: %d", r.Status)
		}
	})
}

func TestDshScanTrace(t *testing.T) {
	e := dshSetup(t)
	h := e.h

	match := func(r resp) []any {
		t.Helper()
		if r.Status != 200 {
			t.Fatalf("status %d %v", r.Status, r.Body)
		}
		return r.Body["data"].([]any)
	}
	hasAction := func(m map[string]any, a string) bool {
		for _, x := range m["allowed_actions"].([]any) {
			if x == a {
				return true
			}
		}
		return false
	}

	t.Run("identify", func(t *testing.T) {
		ms := match(h.do("GET", "/v1/scan/identify?code="+strings.ToLower(e.eartag)+"&source=manual", e.mgr, nil, nil))
		if len(ms) != 1 {
			t.Fatalf("harus 1 butir: %v", ms)
		}
		m := ms[0].(map[string]any)
		if m["kind"] != "livestock" || m["id"] != e.livID || m["code"] != e.eartag || m["qr_payload"] != e.eartag || m["title"] != e.eartag {
			t.Errorf("livestock: %v", m)
		}
		if !hasAction(m, "view_detail") || !hasAction(m, "trace") || len(m["facts"].([]any)) > 6 || len(m["facts"].([]any)) == 0 {
			t.Errorf("aksi/fakta: %v", m)
		}
		// ABK: boleh scan & lihat ternak, tetapi tanpa trace.view → tanpa aksi trace.
		ma := match(h.do("GET", "/v1/scan/identify?code="+e.eartag, e.abk, nil, nil))[0].(map[string]any)
		if hasAction(ma, "trace") || !hasAction(ma, "view_detail") {
			t.Errorf("ABK: %v", ma["allowed_actions"])
		}
		for _, c := range []struct{ code, kind string }{{e.carcassNo, "carcass"}, {e.lotNo, "product_lot"}, {e.shipNo, "shipment"}, {e.dnNo, "delivery_note"}, {e.batchNo, "slaughter_batch"}, {e.blockCode, "block"}} {
			r := h.do("GET", "/v1/scan/identify?code="+c.code, e.sa, nil, nil)
			got := match(r)
			if got[0].(map[string]any)["kind"] != c.kind {
				t.Errorf("%s: %v", c.code, got)
			}
			if strings.Contains(dshRaw(r), "Rp") || strings.Contains(dshRaw(r), "price") {
				t.Errorf("scan memuat rupiah: %s", dshRaw(r))
			}
			if c.kind == "delivery_note" && hasAction(got[0].(map[string]any), "trace") {
				t.Errorf("surat jalan tidak punya aksi trace")
			}
		}
		// Jenis tanpa izin dibuang → 404 yang sama dengan "tidak ada".
		for _, c := range []string{e.carcassNo, e.batchNo, e.shipNo} {
			r := h.do("GET", "/v1/scan/identify?code="+c, e.abk, nil, nil)
			if r.Status != 404 || errCode(r) != "not_found" {
				t.Errorf("ABK scan %s harus 404: %d", c, r.Status)
			}
		}
		// Customer pada fakta pengiriman hanya bila customer.view (ABK tak punya; manager punya).
		fm := dshRaw(h.do("GET", "/v1/scan/identify?code="+e.shipNo, e.fin, nil, nil))
		if !strings.Contains(fm, e.customerName) {
			t.Errorf("finance (customer.view) harus melihat customer: %s", fm)
		}
		r := h.do("GET", "/v1/scan/identify?code=TIDAK-ADA", e.sa, nil, nil)
		if r.Status != 404 || r.Body["error"].(map[string]any)["message"] != `Kode "TIDAK-ADA" tidak ditemukan.` {
			t.Errorf("404: %d %v", r.Status, r.Body)
		}
		for _, q := range []string{"", "code=", "code=%20%20", "code=" + strings.Repeat("A", 65)} {
			if r := h.do("GET", "/v1/scan/identify?"+q, e.sa, nil, nil); r.Status != 422 || errCode(r) != "validation_failed" {
				t.Errorf("%q: %d %s", q, r.Status, errCode(r))
			}
		}
		if r := h.do("GET", "/v1/scan/identify?code=X&source=zzz", e.sa, nil, nil); r.Status != 400 {
			t.Errorf("source salah: %d", r.Status)
		}
		if r := h.do("GET", "/v1/scan/identify?code=X", e.noFarm, nil, nil); r.Status != 403 {
			t.Errorf("tanpa scan.use: %d", r.Status)
		}
	})

	t.Run("trace dari tiap titik", func(t *testing.T) {
		for _, c := range []struct{ typ, id, title string }{
			{"livestock", e.livID, e.eartag}, {"carcass", e.carcassID, e.carcassNo}, {"product-lot", e.lotID, e.lotNo},
			{"shipment", e.shipID, e.shipNo}, {"slaughter-batch", e.batchID, e.batchNo},
		} {
			r := h.do("GET", "/v1/traces/"+c.typ+"/"+c.id, e.sa, nil, nil)
			if r.Status != 200 {
				t.Fatalf("%s: %d %v", c.typ, r.Status, r.Body)
			}
			d := dshData(t, r)
			root := d["root"].(map[string]any)
			if root["type"] != c.typ || root["id"] != c.id || root["title"] != c.title {
				t.Errorf("%s root: %v", c.typ, root)
			}
			chain := d["chain"].([]any)
			if len(chain) != 8 {
				t.Errorf("%s chain: %d simpul", c.typ, len(chain))
			}
			keys := []string{"origin", "livestock", "location", "slaughter", "carcass", "lot", "shipment", "customer"}
			for i, n := range chain {
				if n.(map[string]any)["key"] != keys[i] {
					t.Errorf("urutan simpul %d: %v", i, n)
				}
			}
			state := func(k string) string {
				for _, n := range chain {
					if n.(map[string]any)["key"] == k {
						return n.(map[string]any)["state"].(string)
					}
				}
				return ""
			}
			if state("carcass") != "present" || state("lot") != "present" || state("shipment") != "present" || state("customer") != "present" || state("livestock") != "present" {
				t.Errorf("%s: rantai tidak lengkap: %v", c.typ, chain)
			}
			if len(d["shipments"].([]any)) != 1 || d["shipments"].([]any)[0].(map[string]any)["delivery_note"].(map[string]any)["number"] != e.dnNo {
				t.Errorf("%s shipments: %v", c.typ, d["shipments"])
			}
			if d["is_truncated"] != false {
				t.Errorf("is_truncated")
			}
			if raw := dshRaw(r); strings.Contains(raw, "amount") || strings.Contains(raw, "price") || strings.Contains(raw, "Rp ") {
				t.Errorf("%s: rupiah bocor lewat trace: %s", c.typ, raw)
			}
		}
	})

	t.Run("izin per bagian dan galat", func(t *testing.T) {
		// Finance (trace.view; tanpa farm.view/slaughter.view/carcass.view): bagian itu restricted & hilang.
		r := h.do("GET", "/v1/traces/livestock/"+e.livID, e.fin, nil, nil)
		if r.Status != 200 {
			t.Fatalf("finance: %d %v", r.Status, r.Body)
		}
		d := dshData(t, r)
		for _, k := range []string{"locations", "slaughter", "carcasses"} {
			if _, has := d[k]; has {
				t.Errorf("finance tidak boleh menerima %s", k)
			}
		}
		for _, k := range []string{"livestock", "lots", "shipments"} {
			if _, has := d[k]; !has {
				t.Errorf("finance harus menerima %s", k)
			}
		}
		restricted := map[string]bool{}
		for _, n := range d["chain"].([]any) {
			m := n.(map[string]any)
			restricted[m["key"].(string)] = m["restricted"].(bool)
			if m["restricted"] == true && (m["state"] != "empty" || m["title"] != nil) {
				t.Errorf("simpul restricted harus kosong: %v", m)
			}
		}
		if !restricted["location"] || !restricted["slaughter"] || !restricted["carcass"] || restricted["lot"] || restricted["customer"] || restricted["livestock"] {
			t.Errorf("restricted: %v", restricted)
		}
		// Akar yang tak boleh dilihat → 404 (finance tanpa carcass.view membuka carcass).
		if r := h.do("GET", "/v1/traces/carcass/"+e.carcassID, e.fin, nil, nil); r.Status != 404 {
			t.Errorf("akar tanpa izin lihat: %d", r.Status)
		}
		if r := h.do("GET", "/v1/traces/livestock/"+e.livID, e.abk, nil, nil); r.Status != 403 {
			t.Errorf("ABK tanpa trace.view harus 403: %d", r.Status)
		}
		if r := h.do("GET", "/v1/traces/bogus/"+e.livID, e.sa, nil, nil); r.Status != 404 {
			t.Errorf("tipe tak dikenal: %d", r.Status)
		}
		if r := h.do("GET", "/v1/traces/livestock/bukan-uuid", e.sa, nil, nil); r.Status != 404 {
			t.Errorf("id jelek: %d", r.Status)
		}
		if r := h.do("GET", "/v1/traces/livestock/"+id.New(), e.sa, nil, nil); r.Status != 404 {
			t.Errorf("id tak ada: %d", r.Status)
		}
		// Ternak farm lain → 404.
		pen, lid := id.New(), id.New()
		dshExec(t, h, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'K-Lain', 'KL')`, pen, e.farm2)
		dshExec(t, h, `INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id) VALUES ($1, $2, 'LAIN-1', 'male', 'born_on_farm', current_date, 10000, $3)`, lid, e.farm2, pen)
		if r := h.do("GET", "/v1/traces/livestock/"+lid, e.sa, nil, nil); r.Status != 404 {
			t.Errorf("lintas farm harus 404: %d", r.Status)
		}
	})

	t.Run("terpotong 200 butir", func(t *testing.T) {
		// Satu LOT memuat 205 karkas → bagian carcasses dibatasi 200 dan is_truncated=true.
		var sample string
		if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT livestock_id::text FROM carcasses WHERE farm_id = $1 ORDER BY number LIMIT 1`, DevFarmID).Scan(&sample); err != nil {
			t.Fatal(err)
		}
		dshExec(t, h, `INSERT INTO carcasses (id, farm_id, number, status, slaughter_batch_id, slaughter_item_id, livestock_id, eartag, slaughter_date, live_weight_g, carcass_weight_g)
			SELECT gen_random_uuid(), $1, 'KARKAS-DSH-' || g, 'fresh', c.slaughter_batch_id, c.slaughter_item_id, c.livestock_id, c.eartag, c.slaughter_date, 20000, 10000
			FROM carcasses c, generate_series(1, 205) g WHERE c.farm_id = $1 AND c.livestock_id = $2::uuid`, DevFarmID, sample)
		r := h.do("GET", "/v1/traces/livestock/"+sample, e.sa, nil, nil)
		d := dshData(t, r)
		if len(d["carcasses"].([]any)) != 200 || d["is_truncated"] != true {
			t.Errorf("batas 200: %d truncated=%v", len(d["carcasses"].([]any)), d["is_truncated"])
		}
	})
}

func percent1Test(num, den int64) float64 {
	if den <= 0 {
		return 0
	}
	return math.Round(float64(num)*1000/float64(den)) / 10
}
