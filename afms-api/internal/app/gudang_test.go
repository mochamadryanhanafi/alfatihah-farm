package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// --- bantu (awalan gd agar tidak berbenturan dengan uji modul lain di paket app) ------------------

var gdKey atomic.Int64

func gdPost(h *harness, tok, path string, body any) resp {
	return h.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("gd-%d-%d", time.Now().UnixNano(), gdKey.Add(1))})
}

// gdAt menelusuri JSON: kunci peta atau indeks larik.
func gdAt(v any, path ...any) any {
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

func gdStr(v any, path ...any) string  { s, _ := gdAt(v, path...).(string); return s }
func gdNum(v any, path ...any) float64 { n, _ := gdAt(v, path...).(float64); return n }

func gdWant(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %q, dapat %d %q: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

func gdFields(r resp) map[string]string {
	out := map[string]string{}
	for _, f := range gdAt(r.Body, "error", "fields").([]any) {
		m := f.(map[string]any)
		out[m["field"].(string)+"|"+m["code"].(string)] = m["message"].(string)
	}
	return out
}

func gdToday() time.Time {
	y, m, d := time.Now().In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

func gdDate(offsetDays int) string { return httpx.FormatDate(gdToday().AddDate(0, 0, offsetDays)) }

type gdEnv struct {
	*harness
	live    *gudang.FakeLivestock
	sa, mgr string // token super admin & farm manager
	abk, fi string
	cs      string // token peran cold_storage
}

func newGdEnv(t *testing.T) *gdEnv {
	t.Helper()
	h := newHarness(t)
	v, _ := gudangLivestock.Load(h.app.DB)
	e := &gdEnv{harness: h, live: v.(*gudang.FakeLivestock)}
	e.sa, e.mgr, e.abk, e.fi = h.login("superadmin@afms.test"), h.login("manager@afms.test"), h.login("abk@afms.test"), h.login("finance@afms.test")
	e.cs = e.addRoleUser("cold_storage", "Cold Storage", "coldstorage@afms.test", "slaughter.view", "carcass.view", "inventory.view", "inventory.manage")
	return e
}

// addRoleUser membuat peran + akun pada farm contoh lalu login.
func (e *gdEnv) addRoleUser(code, label, email string, perms ...string) string {
	e.t.Helper()
	ctx := context.Background()
	p := e.app.DB.Pool()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		e.t.Fatal(err)
	}
	var rid string
	if err := p.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $3, true)
		ON CONFLICT (code) DO UPDATE SET label = EXCLUDED.label RETURNING id`, id.New(), code, label).Scan(&rid); err != nil {
		e.t.Fatal(err)
	}
	for _, perm := range perms {
		if _, err := p.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2) ON CONFLICT DO NOTHING`, rid, perm); err != nil {
			e.t.Fatal(err)
		}
	}
	uid := id.New()
	if _, err := p.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, label+" Contoh", email, hash); err != nil {
		e.t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, rid); err != nil {
		e.t.Fatal(err)
	}
	return e.login(email)
}

func (e *gdEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("exec: %v\n%s", err, sql)
	}
}

// animal menambah ternak aktif ke fake modul Ternak.
func (e *gdEnv) animal(eartag string, lastG int64, cost *int64) string {
	lid := id.New()
	e.live.Add(gudang.LivestockInfo{ID: lid, Eartag: eartag, Sex: "male", BreedName: "Garut", SupplierName: "UD Berkah Ternak", EntryDate: gdToday().AddDate(0, -3, 0),
		PenID: "01930000-0000-7000-8000-000000000101", PenName: "Kandang 1", BlockID: "01930000-0000-7000-8000-000000000201", BlockName: "A1",
		LastWeightG: lastG, EntryWeightG: 26800, Status: gudang.LivestockActive, CostAmount: cost})
	return lid
}

func (e *gdEnv) createBatch(date, reason string, ids ...string) resp {
	return gdPost(e.harness, e.sa, "/v1/slaughter-batches", map[string]any{"slaughter_date": date, "reason": reason, "livestock_ids": ids})
}

// ptID mengambil ID jenis produk dari seed.
func (e *gdEnv) ptID(code string) string {
	e.t.Helper()
	var pid string
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT id FROM product_types WHERE farm_id = $1 AND code = $2`, DevFarmID, code).Scan(&pid); err != nil {
		e.t.Fatal(err)
	}
	return pid
}

func (e *gdEnv) locID(code string) string {
	e.t.Helper()
	var lid string
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT id FROM storage_locations WHERE farm_id = $1 AND code = $2`, DevFarmID, code).Scan(&lid); err != nil {
		e.t.Fatal(err)
	}
	return lid
}

// manualStock membuat stok lewat penerimaan manual sebagai cold_storage.
func (e *gdEnv) manualStock(ptCode, qty string, weightG int64, recvOffset int, expires, loc string, cpk any) string {
	e.t.Helper()
	body := map[string]any{"product_type_id": e.ptID(ptCode), "qty": qty, "weight_g": weightG, "received_on": gdDate(recvOffset)}
	if expires != "" {
		body["expires_on"] = expires
	}
	if loc != "" {
		body["location_id"] = e.locID(loc)
	}
	if cpk != nil {
		body["cost_per_kg_price"] = cpk
	}
	r := gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", body)
	gdWant(e.t, r, 201, "")
	return gdStr(r.Body, "data", "id")
}

// --- uji --------------------------------------------------------------------------------------

func TestGudangSemuaRuteTerdaftar(t *testing.T) {
	h := newHarness(t)
	want := []string{
		"GET /v1/slaughter-batches", "POST /v1/slaughter-batches", "GET /v1/slaughter-batches/{id}", "POST /v1/slaughter-batches/{id}/record-weight",
		"POST /v1/slaughter-batches/{id}/complete", "POST /v1/slaughter-batches/{id}/cancel", "GET /v1/slaughter-batches/{id}/receivable-carcasses",
		"GET /v1/carcasses", "GET /v1/carcasses/{id}", "GET /v1/warehouses", "GET /v1/warehouses/{id}", "POST /v1/cold-storage-receipts",
		"POST /v1/cold-storage-receipts/manual", "GET /v1/product-stocks", "GET /v1/product-stocks/{id}", "GET /v1/product-stocks/{id}/movements",
		"POST /v1/product-stocks/{id}/move", "POST /v1/product-stocks/{id}/adjust", "POST /v1/product-stocks/{id}/process",
		"GET /v1/lookups/slaughter-candidates", "GET /v1/lookups/receivable-slaughter-batches", "GET /v1/lookups/warehouses",
		"GET /v1/lookups/storage-locations", "GET /v1/lookups/product-types",
	}
	if len(want) != 24 {
		t.Fatalf("daftar uji harus 24, ada %d", len(want))
	}
	got := 0
	for _, rt := range h.app.Router.Routes() {
		for _, k := range want {
			if rt.Key() == k {
				if !h.app.Router.Implemented(rt) {
					t.Errorf("%s masih stub 501", k)
				}
				got++
			}
		}
	}
	if got != 24 {
		t.Fatalf("rute gudang terdaftar %d dari 24", got)
	}
}

func TestGudangAlurPemotonganSampaiPenerimaan(t *testing.T) {
	e := newGdEnv(t)
	c100, c200 := int64(1_000_000), int64(2_000_000)
	a1, a2, a3 := e.animal("DMB-0901", 42000, &c100), e.animal("DMB-0902", 41000, &c200), e.animal("DMB-0903", 40000, nil)
	today := gdDate(0)

	// Jadwalkan: 201, nomor POTONG-YYYY-MM-NNNN, status scheduled.
	r := e.createBatch(today, "sale", a1, a2, a3)
	gdWant(t, r, 201, "")
	bid := gdStr(r.Body, "data", "id")
	if !strings.HasPrefix(gdStr(r.Body, "data", "number"), "POTONG-"+today[:7]+"-") || gdStr(r.Body, "data", "status") != "scheduled" ||
		gdNum(r.Body, "data", "head_count") != 3 || gdNum(r.Body, "data", "pending_count") != 3 {
		t.Fatalf("batch baru: %v", r.Body)
	}
	acts := fmt.Sprint(gdAt(r.Body, "data", "allowed_actions"))
	if acts != "[record_weight cancel]" {
		t.Fatalf("allowed_actions batch scheduled super admin = %s", acts)
	}

	// Ternak yang sudah di batch aktif: tidak tersedia (422 not_allowed) dan hilang dari kandidat.
	r = e.createBatch(today, "sale", a1)
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["livestock_ids.0|not_allowed"] != "Ternak DMB-0901 tidak tersedia untuk dipotong." {
		t.Fatalf("pesan not_allowed: %v", gdFields(r))
	}
	cand := e.do("GET", "/v1/lookups/slaughter-candidates", e.mgr, nil, nil)
	gdWant(t, cand, 200, "")
	if gdNum(cand.Body, "page", "total") != 0 || gdNum(cand.Body, "summary", "available_total") != 0 {
		t.Fatalf("kandidat harus kosong: %v", cand.Body)
	}

	// Detail: urutan butir, tanpa uang untuk manajer.
	d := e.do("GET", "/v1/slaughter-batches/"+bid, e.mgr, nil, nil)
	gdWant(t, d, 200, "")
	items := gdAt(d.Body, "data", "items").([]any)
	if len(items) != 3 {
		t.Fatalf("butir: %v", items)
	}
	item1 := gdStr(items[0], "id")
	if gdStr(items[0], "eartag") != "DMB-0901" || fmt.Sprint(gdAt(items[0], "allowed_actions")) != "[record_weight]" {
		t.Fatalf("butir pertama: %v", items[0])
	}
	if _, has := d.Body["data"].(map[string]any)["service_fee_total_amount"]; has {
		t.Fatal("manajer tidak boleh menerima field uang")
	}

	// Validasi record-weight.
	rec := func(tok, item string, live, carcass int64, ver any) resp {
		body := map[string]any{"item_id": item, "live_weight_g": live, "carcass_weight_g": carcass}
		if ver != nil {
			body["item_version"] = ver
		}
		return gdPost(e.harness, tok, "/v1/slaughter-batches/"+bid+"/record-weight", body)
	}
	r = rec(e.mgr, item1, 0, 0, nil)
	gdWant(t, r, 422, "validation_failed")
	if f := gdFields(r); f["live_weight_g|required"] != "Bobot hidup dan bobot karkas wajib diisi, lebih dari 0." || f["carcass_weight_g|required"] == "" {
		t.Fatalf("galat bobot kosong: %v", f)
	}
	r = rec(e.mgr, item1, 20000, 30000, nil)
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["carcass_weight_g|out_of_range"] != "Bobot karkas tidak boleh melebihi bobot hidup." {
		t.Fatalf("karkas > hidup: %v", gdFields(r))
	}
	r = rec(e.mgr, item1, 300000, 100000, nil)
	gdWant(t, r, 422, "out_of_range")
	r = rec(e.mgr, id.New(), 40000, 20000, nil)
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["item_id|not_found"] != "Ternak tidak ada di batch ini." {
		t.Fatalf("butir asing: %v", gdFields(r))
	}
	// Peran lihat-saja → 403.
	gdWant(t, rec(e.cs, item1, 40000, 20000, nil), 403, "forbidden")

	// Isi pertama: karkas dibuat, ternak keluar, status slaughtering, next_item_id.
	r = rec(e.mgr, item1, 42000, 21000, nil)
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "data", "item", "status") != "slaughtered" || gdNum(r.Body, "data", "item", "yield_percent") != 50 ||
		!strings.HasPrefix(gdStr(r.Body, "data", "item", "carcass", "number"), "KARKAS-"+today[:7]+"-") ||
		gdStr(r.Body, "data", "batch", "status") != "slaughtering" || gdNum(r.Body, "data", "batch", "pending_count") != 2 ||
		gdStr(r.Body, "data", "next_item_id") == "" || r.Body["warnings"] != nil {
		t.Fatalf("isi pertama: %v", r.Body)
	}
	if e.live.Animals[a1].Status != gudang.LivestockExited || e.live.LiveWeights[a1] != 42000 {
		t.Fatalf("ternak harus keluar dengan bobot 42000: %+v", e.live.Animals[a1])
	}
	// Isi lagi pada butir yang sudah dipotong tanpa item_version → stale_version; versi salah → stale_version.
	gdWant(t, rec(e.mgr, item1, 42000, 21000, nil), 409, "stale_version")
	gdWant(t, rec(e.mgr, item1, 42000, 21000, 9), 409, "stale_version")
	// Edit koreksi (versi 2).
	r = rec(e.mgr, item1, 42000, 21500, 2)
	gdWant(t, r, 200, "")
	if gdNum(r.Body, "data", "item", "carcass_weight_g") != 21500 || gdNum(r.Body, "data", "item", "version") != 3 {
		t.Fatalf("edit: %v", r.Body)
	}
	// Bobot janggal → tersimpan + peringatan.
	items2 := gdAt(e.do("GET", "/v1/slaughter-batches/"+bid, e.mgr, nil, nil).Body, "data", "items").([]any)
	var item2 string
	for _, it := range items2 {
		if gdStr(it, "eartag") == "DMB-0902" {
			item2 = gdStr(it, "id")
		}
	}
	r = rec(e.mgr, item2, 30000, 15000, nil) // terakhir 41000 → menyimpang > 20%
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "warnings", 0, "code") != "weight_unusual" {
		t.Fatalf("mau peringatan weight_unusual: %v", r.Body)
	}

	// Selesaikan: versi basi, lalu sukses dengan jasa potong (uang hanya untuk finance.view).
	cur := e.do("GET", "/v1/slaughter-batches/"+bid, e.mgr, nil, nil)
	ver := gdNum(cur.Body, "data", "version")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/complete", map[string]any{"version": ver - 1}), 409, "stale_version")
	r = gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/complete", map[string]any{"service_fee_per_head_amount": -1, "note": strings.Repeat("x", 501), "version": ver})
	gdWant(t, r, 422, "validation_failed")
	if f := gdFields(r); f["service_fee_per_head_amount|too_small"] != "Jasa potong per ekor tidak boleh negatif." || f["note|too_long"] != "Catatan maksimal 500 karakter." {
		t.Fatalf("validasi selesai: %v", f)
	}
	r = gdPost(e.harness, e.sa, "/v1/slaughter-batches/"+bid+"/complete", map[string]any{"service_fee_per_head_amount": 50000, "note": "ok", "version": ver})
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "data", "status") != "completed" || gdNum(r.Body, "data", "head_count") != 2 || gdNum(r.Body, "data", "pending_count") != 0 ||
		gdNum(r.Body, "data", "service_fee_total_amount") != 100000 || !strings.HasPrefix(gdStr(r.Body, "data", "cost", "number"), "BIAYA-") ||
		gdNum(r.Body, "data", "receivable_carcass_count") != 2 {
		t.Fatalf("selesai: %v", r.Body)
	}
	// Biaya sistem terbentuk (kelompok slaughter, satu baris).
	var n int
	var amount int64
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*), coalesce(sum(e.amount), 0) FROM expenses e JOIN expense_categories c ON c.id = e.category_id
		WHERE e.source_ref = 'slaughter-batch-' || $1 AND c."group" = 'slaughter' AND e.source = 'system'`, bid).Scan(&n, &amount); err != nil || n != 1 || amount != 100000 {
		t.Fatalf("biaya sistem: n=%d amount=%d err=%v", n, amount, err)
	}
	// Butir tertunda (DMB-0903) dilepas → kembali jadi kandidat; batch ulang tidak bisa diselesaikan.
	cand = e.do("GET", "/v1/lookups/slaughter-candidates", e.mgr, nil, nil)
	if gdNum(cand.Body, "page", "total") != 1 || gdStr(cand.Body, "data", 0, "label") != "DMB-0903" || gdStr(cand.Body, "data", 0, "sublabel") != "Jantan · Garut · Kandang 1 · A1" {
		t.Fatalf("kandidat setelah lepas: %v", cand.Body)
	}
	gdWant(t, rec(e.mgr, item1, 42000, 21000, 3), 409, "state_conflict")
	manager := e.do("GET", "/v1/slaughter-batches/"+bid, e.mgr, nil, nil)
	if _, has := manager.Body["data"].(map[string]any)["service_fee_per_head_amount"]; has {
		t.Fatal("manajer tidak boleh menerima jasa potong")
	}
	if gdAt(manager.Body, "data", "allowed_actions").([]any) == nil || len(gdAt(manager.Body, "data", "allowed_actions").([]any)) != 0 {
		t.Fatalf("manajer tanpa aksi pada batch selesai: %v", gdAt(manager.Body, "data", "allowed_actions"))
	}
	cs := e.do("GET", "/v1/slaughter-batches/"+bid, e.cs, nil, nil)
	if fmt.Sprint(gdAt(cs.Body, "data", "allowed_actions")) != "[receive_to_cold_storage]" {
		t.Fatalf("cold storage: %v", gdAt(cs.Body, "data", "allowed_actions"))
	}

	// Karkas: daftar + ringkasan + detail.
	l := e.do("GET", "/v1/carcasses?status=fresh", e.mgr, nil, nil)
	gdWant(t, l, 200, "")
	if gdNum(l.Body, "page", "total") < 2 || gdNum(l.Body, "summary", "not_stored_count") < 2 {
		t.Fatalf("daftar karkas: %v", l.Body)
	}
	var cids []string
	rc := e.do("GET", "/v1/slaughter-batches/"+bid+"/receivable-carcasses", e.cs, nil, nil)
	gdWant(t, rc, 200, "")
	for _, c := range gdAt(rc.Body, "data", "carcasses").([]any) {
		cids = append(cids, gdStr(c, "id"))
	}
	if len(cids) != 2 || gdNum(rc.Body, "data", "total_weight_g") != 36500 || fmt.Sprint(gdAt(rc.Body, "data", "allowed_actions")) != "[receive]" ||
		gdStr(rc.Body, "data", "default_product_type", "code") != "PRD-KRK" || gdStr(rc.Body, "data", "default_expires_on") != gdDate(5) {
		t.Fatalf("receivable: %v", rc.Body)
	}
	if v := e.do("GET", "/v1/slaughter-batches/"+bid+"/receivable-carcasses", e.mgr, nil, nil); fmt.Sprint(gdAt(v.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("manajer lihat-saja: %v", v.Body)
	}

	// Terima per karkas: dua stok, HPP dari ternak + jasa (hanya 1 yang punya HPP lengkap).
	recv := map[string]any{"slaughter_batch_id": bid, "product_type_id": e.ptID("PRD-KRK"), "location_id": e.locID("R2-B"), "received_on": today,
		"recording_mode": "per_carcass", "carcass_ids": cids}
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/cold-storage-receipts", recv), 403, "forbidden")
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts", recv)
	gdWant(t, r, 201, "")
	if gdNum(r.Body, "data", "carcass_count") != 2 || gdNum(r.Body, "data", "total_weight_g") != 36500 || len(gdAt(r.Body, "data", "product_stocks").([]any)) != 2 ||
		gdStr(r.Body, "data", "location", "code") != "R2-B" {
		t.Fatalf("penerimaan: %v", r.Body)
	}
	stockID := gdStr(r.Body, "data", "product_stocks", 0, "id")
	// Karkas hanya diterima sekali.
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts", recv)
	gdWant(t, r, 409, "state_conflict")
	if gdStr(r.Body, "error", "message") != "Satu karkas hanya dapat diterima satu kali. Muat ulang daftar karkas." {
		t.Fatalf("pesan: %v", r.Body)
	}
	cd := e.do("GET", "/v1/carcasses/"+cids[0], e.mgr, nil, nil)
	gdWant(t, cd, 200, "")
	if gdStr(cd.Body, "data", "status") != "stored" || gdStr(cd.Body, "data", "location", "code") != "R2-B" || gdStr(cd.Body, "data", "livestock", "supplier_name") != "UD Berkah Ternak" ||
		gdStr(cd.Body, "data", "storage", "product_name") != "Karkas Domba" || gdStr(cd.Body, "data", "slaughter_batch", "id") != bid {
		t.Fatalf("detail karkas: %v", cd.Body)
	}

	// Detail stok: cold_storage melihat HPP; manajer tidak; HPP dihitung dari ternak asal + jasa potong.
	sd := e.do("GET", "/v1/product-stocks/"+stockID, e.cs, nil, nil)
	gdWant(t, sd, 200, "")
	if gdStr(sd.Body, "data", "status") == "" || gdNum(sd.Body, "data", "fefo_rank") != 2 /* seed 00001 kedaluwarsa lebih dulu */ {
		t.Fatalf("detail stok: %v", sd.Body)
	}
	m := e.do("GET", "/v1/product-stocks/"+stockID, e.mgr, nil, nil)
	for _, f := range []string{"cost_per_kg_price", "stock_value_amount"} {
		if _, has := m.Body["data"].(map[string]any)[f]; has {
			t.Fatalf("manajer tidak boleh menerima %s", f)
		}
	}
	if fmt.Sprint(gdAt(m.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("manajer tanpa aksi stok: %v", m.Body)
	}
	// HPP per kg = (HPP ternak + jasa potong Rp 50.000) ÷ berat karkas: DMB-0901 21.500 g → 48.837; DMB-0902 15.000 g → 136.667.
	got := map[int64]bool{}
	rows, err := e.app.DB.Pool().Query(context.Background(), `SELECT cost_per_kg_price FROM product_stocks WHERE receipt_id IS NOT NULL AND slaughter_batch_id = $1`, bid)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var c *int64
		_ = rows.Scan(&c)
		if c != nil {
			got[*c] = true
		}
	}
	rows.Close()
	if len(got) != 2 || !got[48837] || !got[136667] {
		t.Fatalf("HPP tak sesuai: %v", got)
	}
}

func TestGudangBatalDanIdempotensi(t *testing.T) {
	e := newGdEnv(t)
	a1, a2 := e.animal("DMB-0911", 40000, nil), e.animal("DMB-0912", 40000, nil)
	body := map[string]any{"slaughter_date": gdDate(3), "reason": "sale", "livestock_ids": []string{a1, a2}}
	hdr := map[string]string{"Idempotency-Key": "gd-idem-1"}
	r1 := e.do("POST", "/v1/slaughter-batches", e.mgr, body, hdr)
	gdWant(t, r1, 201, "")
	r2 := e.do("POST", "/v1/slaughter-batches", e.mgr, body, hdr)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || gdStr(r2.Body, "data", "id") != gdStr(r1.Body, "data", "id") {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	var n int
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM slaughter_batches WHERE farm_id = $1 AND created_by IS NOT NULL AND slaughter_date = $2`, DevFarmID, gdDate(3)).Scan(&n)
	if n != 1 {
		t.Fatalf("batch ganda: %d", n)
	}
	bid := gdStr(r1.Body, "data", "id")
	ver := gdNum(r1.Body, "data", "version")
	// Batal: catatan terlalu panjang, versi basi, sukses, lalu ternak tersedia lagi.
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"reason": strings.Repeat("a", 501), "version": ver}), 422, "validation_failed")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"version": ver + 5}), 409, "stale_version")
	gdWant(t, gdPost(e.harness, e.cs, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"version": ver}), 403, "forbidden")
	r := gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"reason": "salah jadwal", "version": ver})
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "data", "status") != "cancelled" || len(gdAt(r.Body, "data", "allowed_actions").([]any)) != 0 {
		t.Fatalf("batal: %v", r.Body)
	}
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"version": gdNum(r.Body, "data", "version")}), 409, "state_conflict")
	gdWant(t, e.createBatch(gdDate(3), "sale", a1, a2), 201, "")
	// Selesaikan batch yang belum ada ternak dipotong → 409.
	r = e.createBatch(gdDate(2), "sale", e.animal("DMB-0913", 40000, nil))
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+gdStr(r.Body, "data", "id")+"/complete", map[string]any{"version": 1}), 409, "state_conflict")
	// Daftar + ringkasan + saringan status.
	l := e.do("GET", "/v1/slaughter-batches?status=cancelled", e.mgr, nil, nil)
	gdWant(t, l, 200, "")
	if gdNum(l.Body, "page", "total") != 1 || gdNum(l.Body, "summary", "active_batch_count") < 2 {
		t.Fatalf("daftar: %v", l.Body)
	}
}

func TestGudangValidasiJadwalDanGalatBisnis(t *testing.T) {
	e := newGdEnv(t)
	sick := e.animal("DMB-0921", 40000, nil)
	info := e.live.Animals[sick]
	info.Status = gudang.LivestockSick
	e.live.Add(info)
	ok := e.animal("DMB-0922", 40000, nil)

	r := gdPost(e.harness, e.sa, "/v1/slaughter-batches", map[string]any{"note": strings.Repeat("x", 501)})
	gdWant(t, r, 422, "validation_failed")
	f := gdFields(r)
	if f["slaughter_date|required"] != "Tanggal potong wajib diisi." || f["reason|invalid"] != "Alasan potong tidak dikenal." ||
		f["note|too_long"] != "Catatan maksimal 500 karakter." || f["livestock_ids|required"] != "Pilih minimal satu ternak untuk dijadwalkan potong." {
		t.Fatalf("semua galat sekaligus: %v", f)
	}
	// Ternak sakit hanya boleh untuk alasan sakit.
	gdWant(t, e.createBatch(gdDate(0), "sale", sick), 422, "validation_failed")
	r = e.createBatch(gdDate(0), "sick", sick)
	gdWant(t, r, 201, "")
	// reference_not_found.
	r = e.createBatch(gdDate(0), "sale", id.New())
	gdWant(t, r, 422, "reference_not_found")
	if gdFields(r)["livestock_ids.0|not_found"] != "Ternak tidak ditemukan." {
		t.Fatalf("not_found: %v", gdFields(r))
	}
	// Periode tertutup.
	y, m, _ := gdToday().Date()
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now())`, DevFarmID, y, int(m))
	r = e.createBatch(gdDate(0), "sale", ok)
	gdWant(t, r, 422, "period_closed")
	// Peran tanpa slaughter.manage / tanpa slaughter.view.
	gdWant(t, gdPost(e.harness, e.cs, "/v1/slaughter-batches", map[string]any{}), 403, "forbidden")
	gdWant(t, e.do("GET", "/v1/slaughter-batches", e.fi, nil, nil), 403, "forbidden")
	gdWant(t, e.do("GET", "/v1/slaughter-batches", e.abk, nil, nil), 403, "forbidden")
	gdWant(t, e.do("GET", "/v1/lookups/slaughter-candidates", e.cs, nil, nil), 403, "forbidden")
	// Parameter tak dikenal → 400.
	gdWant(t, e.do("GET", "/v1/slaughter-batches?status=xyz", e.mgr, nil, nil), 400, "bad_request")
}

func TestGudangPeriodeTertutupPadaRecordDanSelesai(t *testing.T) {
	e := newGdEnv(t)
	a := e.animal("DMB-0931", 40000, nil)
	r := e.createBatch(gdDate(0), "sale", a)
	gdWant(t, r, 201, "")
	bid := gdStr(r.Body, "data", "id")
	itemID := gdStr(r.Body, "data", "items", 0, "id")
	y, m, _ := gdToday().Date()
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now())`, DevFarmID, y, int(m))
	r = gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/record-weight", map[string]any{"item_id": itemID, "live_weight_g": 40000, "carcass_weight_g": 20000})
	gdWant(t, r, 422, "period_closed")
}

func TestGudangLingkupFarm(t *testing.T) {
	e := newGdEnv(t)
	other := "01930000-0000-7000-8000-0000000000f2"
	e.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, other)
	var uid string
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT id FROM users WHERE email = 'superadmin@afms.test'`).Scan(&uid)
	bid, wid, lid, pid, sid := id.New(), id.New(), id.New(), id.New(), id.New()
	e.exec(`INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, created_by) VALUES ($1, $2, 'POTONG-LAIN-1', 'scheduled', current_date, 'sale', $3)`, bid, other, uid)
	e.exec(`INSERT INTO warehouses (id, farm_id, code, name, type) VALUES ($1, $2, 'X-1', 'Gudang Lain', 'chiller')`, wid, other)
	e.exec(`INSERT INTO storage_locations (id, farm_id, warehouse_id, code, zone_name, capacity_weight_g) VALUES ($1, $2, $3, 'Z-1', 'Rak', 1000)`, lid, other, wid)
	e.exec(`INSERT INTO product_types (id, farm_id, code, name, category_name, unit) VALUES ($1, $2, 'X-P', 'Produk Lain', 'Lain', 'pcs')`, pid, other)
	e.exec(`INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, received_on, expires_on) VALUES ($1, $2, '09999', $3, 1, 1000, 1000, current_date, current_date + 5)`, sid, other, pid)
	for _, p := range []string{"/v1/slaughter-batches/" + bid, "/v1/slaughter-batches/" + bid + "/receivable-carcasses", "/v1/warehouses/" + wid, "/v1/product-stocks/" + sid,
		"/v1/product-stocks/" + sid + "/movements", "/v1/carcasses/" + id.New()} {
		gdWant(t, e.do("GET", p, e.sa, nil, nil), 404, "not_found")
	}
	gdWant(t, gdPost(e.harness, e.sa, "/v1/product-stocks/"+sid+"/adjust", map[string]any{"direction": "increase", "weight_delta_g": 10, "date": gdDate(0), "reason": "x"}), 404, "not_found")
	gdWant(t, gdPost(e.harness, e.sa, "/v1/slaughter-batches/"+bid+"/cancel", map[string]any{"version": 1}), 404, "not_found")
	// Lokasi/produk farm lain tidak dikenali (reference_not_found), tidak bocor di lookup.
	r := gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"product_type_id": pid, "qty": "1", "weight_g": 1000, "received_on": gdDate(0)})
	gdWant(t, r, 422, "reference_not_found")
	if l := e.do("GET", "/v1/lookups/storage-locations?q=Z-1", e.cs, nil, nil); gdNum(l.Body, "page", "total") != 0 {
		t.Fatalf("lookup bocor lintas farm: %v", l.Body)
	}
}

func TestGudangPenerimaanManualDanDetailStok(t *testing.T) {
	e := newGdEnv(t)
	// Validasi.
	r := gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"qty": "0", "weight_g": 0, "received_on": gdDate(1), "cost_per_kg_price": -1})
	gdWant(t, r, 422, "validation_failed")
	f := gdFields(r)
	if f["product_type_id|required"] != "Produk wajib dipilih." || f["qty|too_small"] != "Jumlah harus lebih dari 0." || f["weight_g|required"] != "Berat wajib diisi." ||
		f["received_on|out_of_range"] != "Tanggal terima tidak boleh melewati hari ini." || f["cost_per_kg_price|too_small"] != "HPP per kg tidak boleh negatif." {
		t.Fatalf("validasi manual: %v", f)
	}
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"product_type_id": e.ptID("PRD-KKI"), "qty": "6", "weight_g": 9600,
		"received_on": gdDate(0), "expires_on": gdDate(-1)})
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["expires_on|out_of_range"] != "Kedaluwarsa tidak boleh sebelum tanggal terima." {
		t.Fatalf("expires: %v", gdFields(r))
	}
	// Lokasi tak ada.
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"product_type_id": e.ptID("PRD-KKI"), "qty": "6", "weight_g": 9600,
		"received_on": gdDate(0), "location_id": id.New()})
	gdWant(t, r, 422, "reference_not_found")
	if gdFields(r)["location_id|not_found"] != "Lokasi penyimpanan tidak ditemukan." {
		t.Fatalf("lokasi: %v", gdFields(r))
	}
	// 403 untuk manajer/finance/abk.
	for _, tok := range []string{e.mgr, e.fi, e.abk} {
		gdWant(t, gdPost(e.harness, tok, "/v1/cold-storage-receipts/manual", map[string]any{}), 403, "forbidden")
	}
	// Sukses: kedaluwarsa otomatis 30 hari (Kaki Domba), nomor 5 digit berurutan setelah seed (00004).
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"product_type_id": e.ptID("PRD-KKI"), "qty": 6, "weight_g": 9600,
		"received_on": gdDate(0), "location_id": e.locID("F1-C"), "cost_per_kg_price": 70000})
	gdWant(t, r, 201, "")
	if gdStr(r.Body, "data", "number") != "00005" || gdStr(r.Body, "data", "expires_on") != gdDate(30) || gdStr(r.Body, "data", "qty") != "6" || gdStr(r.Body, "data", "unit") != "set" ||
		gdNum(r.Body, "data", "stock_value_amount") != 672000 || gdNum(r.Body, "data", "cost_per_kg_price") != 70000 ||
		gdAt(r.Body, "data", "slaughter_batch") != nil || len(gdAt(r.Body, "data", "source_carcasses").([]any)) != 0 ||
		fmt.Sprint(gdAt(r.Body, "data", "allowed_actions")) != "[move adjust process]" {
		t.Fatalf("manual: %v", r.Body)
	}
	sid := gdStr(r.Body, "data", "id")
	// Finance (finance.view) melihat HPP tetapi tidak punya aksi; manajer tidak melihat HPP.
	fi := e.do("GET", "/v1/product-stocks/"+sid, e.fi, nil, nil)
	gdWant(t, fi, 200, "")
	if gdNum(fi.Body, "data", "cost_per_kg_price") != 70000 || fmt.Sprint(gdAt(fi.Body, "data", "allowed_actions")) != "[]" {
		t.Fatalf("finance: %v", fi.Body)
	}
	// ABK tidak menerima apa pun.
	gdWant(t, e.do("GET", "/v1/product-stocks/"+sid, e.abk, nil, nil), 403, "forbidden")
	// Stok tanpa HPP: dengan izin → null & 0.
	nid := e.manualStock("PRD-KPL", "3", 12000, 0, "", "", nil)
	d := e.do("GET", "/v1/product-stocks/"+nid, e.cs, nil, nil)
	if v, has := d.Body["data"].(map[string]any)["cost_per_kg_price"]; !has || v != nil || gdNum(d.Body, "data", "stock_value_amount") != 0 {
		t.Fatalf("HPP kosong harus null: %v", d.Body)
	}
	if fmt.Sprint(gdAt(d.Body, "data", "allowed_actions")) != "[place adjust process]" {
		t.Fatalf("stok tanpa lokasi: %v", gdAt(d.Body, "data", "allowed_actions"))
	}
	// Tempatkan (move dari tanpa lokasi): kapasitas terlampaui hanya memberi peringatan.
	e.exec(`UPDATE storage_locations SET capacity_weight_g = 5000 WHERE id = $1`, e.locID("F1-B"))
	r = gdPost(e.harness, e.cs, "/v1/product-stocks/"+nid+"/move", map[string]any{"to_location_id": e.locID("F1-B"), "note": "rak baru"})
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "data", "location", "code") != "F1-B" || gdStr(r.Body, "warnings", 0, "code") != "location_over_capacity" ||
		gdStr(r.Body, "data", "recent_movements", 0, "type") != "transfer" || gdNum(r.Body, "data", "recent_movements", 0, "weight_delta_g") != 0 ||
		gdAt(r.Body, "data", "recent_movements", 0, "from_location") != nil {
		t.Fatalf("tempatkan: %v", r.Body)
	}
	// Pindah ke lokasi yang sama / tidak ada / tanpa tujuan.
	r = gdPost(e.harness, e.cs, "/v1/product-stocks/"+nid+"/move", map[string]any{"to_location_id": e.locID("F1-B")})
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["to_location_id|not_allowed"] != "Lokasi tujuan sama dengan lokasi sekarang." {
		t.Fatal(gdFields(r))
	}
	gdWant(t, gdPost(e.harness, e.cs, "/v1/product-stocks/"+nid+"/move", map[string]any{}), 422, "validation_failed")
	gdWant(t, gdPost(e.harness, e.cs, "/v1/product-stocks/"+nid+"/move", map[string]any{"to_location_id": id.New()}), 422, "validation_failed")

	// Kartu stok + paging.
	mv := e.do("GET", "/v1/product-stocks/"+nid+"/movements?limit=1", e.mgr, nil, nil)
	gdWant(t, mv, 200, "")
	if gdNum(mv.Body, "page", "total") != 2 || mv.Body["page"].(map[string]any)["has_more"] != true || gdStr(mv.Body, "data", 0, "type") != "transfer" {
		t.Fatalf("kartu stok hal.1: %v", mv.Body)
	}
	cur := gdStr(mv.Body, "page", "next_cursor")
	mv2 := e.do("GET", "/v1/product-stocks/"+nid+"/movements?limit=1&cursor="+cur, e.mgr, nil, nil)
	if gdStr(mv2.Body, "data", 0, "type") != "receipt" || mv2.Body["page"].(map[string]any)["has_more"] != false {
		t.Fatalf("kartu stok hal.2: %v", mv2.Body)
	}
}

func TestGudangPenyesuaianStok(t *testing.T) {
	e := newGdEnv(t)
	sid := e.manualStock("PRD-KRK", "1", 21900, -1, "", "R1-A", int64(90000))
	adj := func(body map[string]any) resp {
		return gdPost(e.harness, e.cs, "/v1/product-stocks/"+sid+"/adjust", body)
	}
	r := adj(map[string]any{"direction": "x", "date": gdDate(1)})
	gdWant(t, r, 422, "validation_failed")
	f := gdFields(r)
	if f["direction|invalid"] != "Arah penyesuaian tidak dikenal." || f["weight_delta_g|required"] != "Isi selisih jumlah atau berat yang disesuaikan." ||
		f["date|out_of_range"] != "Tanggal tidak boleh melewati hari ini." || f["reason|required"] != "Catatan / alasan penyesuaian wajib diisi." {
		t.Fatalf("validasi: %v", f)
	}
	r = adj(map[string]any{"direction": "decrease", "weight_delta_g": 30000, "date": gdDate(0), "reason": "susut"})
	gdWant(t, r, 422, "insufficient_stock")
	if gdStr(r.Body, "error", "message") != "Penyesuaian membuat stok menjadi negatif." {
		t.Fatal(r.Body)
	}
	r = adj(map[string]any{"direction": "decrease", "weight_delta_g": 500, "date": gdDate(0), "reason": "susut timbang"})
	gdWant(t, r, 200, "")
	if gdNum(r.Body, "data", "weight_g") != 21400 || gdNum(r.Body, "data", "initial_weight_g") != 21900 || gdNum(r.Body, "data", "stock_value_amount") != 1926000 ||
		gdStr(r.Body, "data", "recent_movements", 0, "type") != "adjustment" || gdNum(r.Body, "data", "recent_movements", 0, "weight_delta_g") != -500 ||
		gdStr(r.Body, "data", "recent_movements", 0, "note") != "susut timbang" || gdNum(r.Body, "data", "recent_movements", 0, "balance_weight_g") != 21400 {
		t.Fatalf("kurangi: %v", r.Body)
	}
	r = adj(map[string]any{"direction": "increase", "weight_delta_g": 100, "qty_delta": "1.5", "date": gdDate(0), "reason": "koreksi"})
	gdWant(t, r, 200, "")
	if gdNum(r.Body, "data", "weight_g") != 21500 || gdStr(r.Body, "data", "qty") != "2.5" {
		t.Fatalf("tambah: %v", r.Body)
	}
	// Ke nol → out_of_stock; boleh tambah lagi.
	r = adj(map[string]any{"direction": "decrease", "weight_delta_g": 21500, "qty_delta": "2.5", "date": gdDate(0), "reason": "rusak"})
	gdWant(t, r, 200, "")
	if gdStr(r.Body, "data", "status") != "out_of_stock" || gdNum(r.Body, "data", "weight_g") != 0 || gdAt(r.Body, "data", "fefo_rank") != nil {
		t.Fatalf("habis: %v", r.Body)
	}
	if fmt.Sprint(gdAt(r.Body, "data", "allowed_actions")) != "[adjust]" {
		t.Fatalf("aksi stok habis: %v", gdAt(r.Body, "data", "allowed_actions"))
	}
	gdWant(t, gdPost(e.harness, e.cs, "/v1/product-stocks/"+sid+"/move", map[string]any{"to_location_id": e.locID("R1-B")}), 409, "state_conflict")
	// Periode tertutup.
	y, m, _ := gdToday().Date()
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now())`, DevFarmID, y, int(m))
	gdWant(t, adj(map[string]any{"direction": "increase", "weight_delta_g": 10, "date": gdDate(0), "reason": "x"}), 422, "period_closed")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/product-stocks/"+sid+"/adjust", map[string]any{}), 403, "forbidden")
}

func TestGudangProsesProduk(t *testing.T) {
	e := newGdEnv(t)
	// Stok karkas dari penerimaan batch (agar karkas sumber + batch ikut) — dibuat lewat alur normal.
	c := int64(900_000)
	a := e.animal("DMB-0941", 40000, &c)
	r := e.createBatch(gdDate(0), "sale", a)
	bid, item := gdStr(r.Body, "data", "id"), gdStr(r.Body, "data", "items", 0, "id")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/record-weight", map[string]any{"item_id": item, "live_weight_g": 40000, "carcass_weight_g": 20000}), 200, "")
	ver := gdNum(e.do("GET", "/v1/slaughter-batches/"+bid, e.mgr, nil, nil).Body, "data", "version")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/slaughter-batches/"+bid+"/complete", map[string]any{"version": ver}), 200, "")
	rc := e.do("GET", "/v1/slaughter-batches/"+bid+"/receivable-carcasses", e.cs, nil, nil)
	cid := gdStr(rc.Body, "data", "carcasses", 0, "id")
	r = gdPost(e.harness, e.cs, "/v1/cold-storage-receipts", map[string]any{"slaughter_batch_id": bid, "product_type_id": e.ptID("PRD-KRK"), "received_on": gdDate(0), "recording_mode": "combined", "carcass_ids": []string{cid}})
	gdWant(t, r, 201, "")
	sid := gdStr(r.Body, "data", "product_stocks", 0, "id")
	if gdAt(r.Body, "data", "location") != nil {
		t.Fatalf("tanpa lokasi: %v", r.Body)
	}

	proc := func(body map[string]any) resp {
		return gdPost(e.harness, e.cs, "/v1/product-stocks/"+sid+"/process", body)
	}
	out := func(code string, qty string, g int64) map[string]any {
		return map[string]any{"product_type_id": e.ptID(code), "qty": qty, "weight_g": g}
	}
	r = proc(map[string]any{"input_weight_g": 0, "outputs": []any{}})
	gdWant(t, r, 422, "validation_failed")
	f := gdFields(r)
	if f["processed_on|required"] != "Tanggal proses wajib diisi." || f["input_weight_g|too_small"] != "Berat yang diproses harus lebih dari 0 kg." ||
		f["outputs|required"] != "Isi minimal satu produk hasil beserta beratnya." {
		t.Fatalf("validasi: %v", f)
	}
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 10000, "outputs": []any{out("PRD-DGG", "1", 12000)}})
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["outputs|too_large"] != "Total hasil melebihi berat bahan (10,0 kg). Kurangi berat hasil." {
		t.Fatalf("outputs: %v", gdFields(r))
	}
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 25000, "outputs": []any{out("PRD-DGG", "1", 1000)}})
	gdWant(t, r, 422, "validation_failed")
	if gdFields(r)["input_weight_g|too_large"] != "Berat diproses melebihi stok." {
		t.Fatalf("input: %v", gdFields(r))
	}
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 5000, "outputs": []any{map[string]any{"weight_g": 1000}}})
	gdWant(t, r, 422, "validation_failed")
	if f := gdFields(r); f["outputs.0.product_type_id|required"] != "Produk wajib dipilih." || f["outputs.0.qty|required"] != "Jumlah wajib diisi." {
		t.Fatalf("baris hasil: %v", f)
	}
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 5000, "outputs": []any{map[string]any{"product_type_id": id.New(), "qty": "1", "weight_g": 1000}}})
	gdWant(t, r, 422, "reference_not_found")

	// Proses sebagian (10 kg dari 20 kg → hasil 7 kg; susut 3 kg): qty bahan tidak berubah, karkas → processed.
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 10000, "note": "potong", "outputs": []any{out("PRD-DGG", "2", 7000)}})
	gdWant(t, r, 201, "")
	if gdNum(r.Body, "data", "shrinkage_weight_g") != 3000 || gdNum(r.Body, "data", "yield_percent") != 70 || gdStr(r.Body, "data", "source", "status") != "available" && gdStr(r.Body, "data", "source", "status") != "near_expiry" ||
		gdNum(r.Body, "data", "source", "weight_g") != 10000 || gdStr(r.Body, "data", "source", "qty") != "1" || gdStr(r.Body, "data", "outputs", 0, "unit") != "pcs" {
		t.Fatalf("proses sebagian: %v", r.Body)
	}
	oid := gdStr(r.Body, "data", "outputs", 0, "id")
	// HPP hasil: nilai bahan yang diproses dialokasikan ke hasil → susut menaikkan HPP per kg.
	// Bahan: (900.000 + 0 jasa) ÷ 20 kg = 45.000/kg; 10 kg → 450.000 ÷ 7 kg = 64.286/kg.
	od := e.do("GET", "/v1/product-stocks/"+oid, e.cs, nil, nil)
	if gdNum(od.Body, "data", "cost_per_kg_price") != 64286 || gdStr(od.Body, "data", "slaughter_batch", "id") != bid || len(gdAt(od.Body, "data", "source_carcasses").([]any)) != 1 ||
		gdStr(od.Body, "data", "recent_movements", 0, "type") != "process_in" || gdStr(od.Body, "data", "expires_on") != gdDate(90) || gdStr(od.Body, "data", "production_date") != gdDate(0) {
		t.Fatalf("stok hasil: %v", od.Body)
	}
	cd := e.do("GET", "/v1/carcasses/"+cid, e.mgr, nil, nil)
	if gdStr(cd.Body, "data", "status") != "processed" {
		t.Fatalf("karkas sumber: %v", cd.Body)
	}
	// Proses sisanya sekaligus → bahan habis.
	r = proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 10000, "outputs": []any{out("PRD-DGG", "1", 6000), out("PRD-KLT", "1", 1000)}})
	gdWant(t, r, 201, "")
	if gdStr(r.Body, "data", "source", "status") != "out_of_stock" || gdStr(r.Body, "data", "source", "qty") != "0" || len(gdAt(r.Body, "data", "outputs").([]any)) != 2 {
		t.Fatalf("habis: %v", r.Body)
	}
	gdWant(t, proc(map[string]any{"processed_on": gdDate(0), "input_weight_g": 1, "outputs": []any{out("PRD-DGG", "1", 1)}}), 409, "state_conflict")
	gdWant(t, gdPost(e.harness, e.mgr, "/v1/product-stocks/"+sid+"/process", map[string]any{}), 403, "forbidden")
	// Kartu stok bahan: receipt, process_out ×2.
	mv := e.do("GET", "/v1/product-stocks/"+sid+"/movements", e.mgr, nil, nil)
	if gdNum(mv.Body, "page", "total") != 3 || gdStr(mv.Body, "data", 0, "type") != "process_out" || gdNum(mv.Body, "data", 0, "balance_weight_g") != 0 {
		t.Fatalf("kartu bahan: %v", mv.Body)
	}
}

func TestGudangDaftarStokGudangDanLookup(t *testing.T) {
	e := newGdEnv(t)
	// Seed: 00001 (hampir kedaluwarsa), 00002, 00003, 00004 (tanpa lokasi). Tambah stok kedaluwarsa & habis.
	exp := e.manualStock("PRD-DGG", "2", 5000, -3, gdDate(-1), "R1-B", nil) // kedaluwarsa kemarin
	_ = exp
	gone := e.manualStock("PRD-KLT", "1", 1000, 0, "", "", nil)
	gdWant(t, gdPost(e.harness, e.cs, "/v1/product-stocks/"+gone+"/adjust", map[string]any{"direction": "decrease", "weight_delta_g": 1000, "qty_delta": "1", "date": gdDate(0), "reason": "habis"}), 200, "")

	l := e.do("GET", "/v1/product-stocks", e.mgr, nil, nil) // in_stock + fefo
	gdWant(t, l, 200, "")
	if gdNum(l.Body, "page", "total") != 5 || gdStr(l.Body, "data", 0, "number") != "00005" /* kedaluwarsa kemarin = FEFO pertama */ || gdStr(l.Body, "data", 0, "status") != "expired" ||
		gdStr(l.Body, "data", 1, "number") != "00001" || gdStr(l.Body, "data", 1, "status") != "near_expiry" {
		t.Fatalf("daftar FEFO: %v", l.Body)
	}
	if _, has := l.Body["data"].([]any)[0].(map[string]any)["cost_per_kg_price"]; has {
		t.Fatal("butir daftar tidak memuat uang")
	}
	sum := l.Body["summary"].(map[string]any)
	if gdNum(sum, "stock_count") != 5 || gdStr(sum, "total_qty") != "17" || gdNum(sum, "total_weight_g") != 21900+15200+9600+12000+5000 || len(sum["aging"].([]any)) != 4 {
		t.Fatalf("ringkasan: %v", sum)
	}
	for _, c := range []struct {
		q    string
		want float64
	}{{"condition=expired", 1}, {"condition=near_expiry", 1}, {"condition=out_of_stock", 1}, {"condition=all", 6}, {"q=No.%2000001", 1}, {"q=00001", 1}, {"q=1", 1}, {"q=kaki", 1}} {
		if r := e.do("GET", "/v1/product-stocks?"+c.q, e.fi, nil, nil); r.Status != 200 || gdNum(r.Body, "page", "total") != c.want {
			t.Fatalf("%s: mau total %v, dapat %d %v", c.q, c.want, r.Status, r.Body)
		}
	}
	if r := e.do("GET", "/v1/product-stocks?condition=expired", e.fi, nil, nil); r.Body["summary"].(map[string]any)["aging"] != nil {
		t.Fatal("aging hanya untuk in_stock/all")
	}
	if r := e.do("GET", "/v1/product-stocks?sort=newest", e.mgr, nil, nil); gdStr(r.Body, "data", 0, "number") != "00005" {
		t.Fatalf("newest: %v", r.Body)
	}
	if r := e.do("GET", "/v1/product-stocks?sort=fifo", e.mgr, nil, nil); gdStr(r.Body, "data", 0, "number") != "00002" {
		t.Fatalf("fifo (diterima terlama 10 hari): %v", r.Body)
	}
	// Paging.
	p1 := e.do("GET", "/v1/product-stocks?limit=2", e.mgr, nil, nil)
	p2 := e.do("GET", "/v1/product-stocks?limit=2&cursor="+gdStr(p1.Body, "page", "next_cursor"), e.mgr, nil, nil)
	if gdNum(p1.Body, "page", "total") != 5 || len(p2.Body["data"].([]any)) != 2 || gdStr(p1.Body, "data", 0, "id") == gdStr(p2.Body, "data", 0, "id") {
		t.Fatalf("paging: %v / %v", p1.Body, p2.Body)
	}
	gdWant(t, e.do("GET", "/v1/product-stocks?condition=foo", e.mgr, nil, nil), 400, "bad_request")
	gdWant(t, e.do("GET", "/v1/product-stocks?sort=foo", e.mgr, nil, nil), 400, "bad_request")

	// Gudang.
	w := e.do("GET", "/v1/warehouses", e.mgr, nil, nil)
	gdWant(t, w, 200, "")
	if gdNum(w.Body, "page", "total") != 3 || gdStr(w.Body, "data", 0, "name") != "Chiller Cadangan" || gdNum(w.Body, "summary", "capacity_weight_g") != 9*125000 ||
		gdNum(w.Body, "summary", "unplaced_stock_count") != 1 || gdNum(w.Body, "summary", "expired_count") != 1 || gdNum(w.Body, "summary", "near_expiry_count") != 1 {
		t.Fatalf("gudang: %v", w.Body)
	}
	pending := gdAt(w.Body, "summary", "pending_batches").([]any)
	if len(pending) != 1 || gdNum(pending[0], "carcass_count") != 2 || gdNum(pending[0], "total_weight_g") != 18200+20600 || fmt.Sprint(gdAt(pending[0], "allowed_actions")) != "[]" {
		t.Fatalf("pending: %v", pending)
	}
	if v := e.do("GET", "/v1/warehouses", e.cs, nil, nil); fmt.Sprint(gdAt(v.Body, "summary", "pending_batches", 0, "allowed_actions")) != "[receive]" {
		t.Fatalf("cold storage boleh terima: %v", v.Body)
	}
	if v := e.do("GET", "/v1/warehouses?type=freezer", e.fi, nil, nil); gdNum(v.Body, "page", "total") != 1 || gdNum(v.Body, "summary", "capacity_weight_g") != 9*125000 {
		t.Fatalf("saringan type: %v", v.Body)
	}
	var cs string
	for _, x := range w.Body["data"].([]any) {
		if gdStr(x, "code") == "CS-1" {
			cs = gdStr(x, "id")
		}
	}
	wd := e.do("GET", "/v1/warehouses/"+cs, e.mgr, nil, nil)
	gdWant(t, wd, 200, "")
	zones := gdAt(wd.Body, "data", "zones").([]any)
	if len(zones) != 2 || gdStr(zones[0], "name") != "Rak 1" || gdNum(zones[0], "location_count") != 2 {
		t.Fatalf("zona: %v", wd.Body)
	}
	if st := gdAt(zones[0], "locations", 0, "stocks").([]any); len(st) != 1 || gdStr(st[0], "number") != "00001" || gdStr(zones[0], "locations", 1, "stocks", 0, "status") != "expired" {
		t.Fatalf("stok rak: %v", zones[0])
	}
	if v := e.do("GET", "/v1/warehouses/"+cs+"?occupancy=empty", e.mgr, nil, nil); len(gdAt(v.Body, "data", "zones").([]any)) != 1 ||
		gdStr(v.Body, "data", "zones", 0, "name") != "Rak 2" || gdNum(v.Body, "data", "capacity_weight_g") != 4*125000 {
		t.Fatalf("occupancy=empty: %v", v.Body)
	}
	if v := e.do("GET", "/v1/warehouses/"+cs+"?occupancy=occupied", e.mgr, nil, nil); len(gdAt(v.Body, "data", "zones").([]any)) != 1 || gdNum(v.Body, "data", "zones", 0, "location_count") != 2 {
		t.Fatalf("occupancy=occupied: %v", v.Body)
	}
	gdWant(t, e.do("GET", "/v1/warehouses/"+cs+"?occupancy=x", e.mgr, nil, nil), 400, "bad_request")

	// Lookup.
	if v := e.do("GET", "/v1/lookups/warehouses?type=freezer", e.fi, nil, nil); gdStr(v.Body, "data", 0, "sublabel") != "FRZ-1 · Freezer · 3 lokasi" {
		t.Fatalf("lookup gudang: %v", v.Body)
	}
	cur := e.locID("R1-A")
	if v := e.do("GET", "/v1/lookups/storage-locations?exclude_location_id="+cur, e.cs, nil, nil); gdNum(v.Body, "page", "total") != 8 || gdStr(v.Body, "data", 0, "sublabel") != "Chiller Cadangan" {
		t.Fatalf("lookup lokasi: %v", v.Body)
	}
	if v := e.do("GET", "/v1/lookups/storage-locations?q=r1-a", e.cs, nil, nil); gdNum(v.Body, "page", "total") != 1 || gdNum(v.Body, "data", 0, "meta", "capacity_weight_g") != 125000 {
		t.Fatalf("lookup q: %v", v.Body)
	}
	if v := e.do("GET", "/v1/lookups/product-types?category=Karkas", e.cs, nil, nil); gdNum(v.Body, "page", "total") != 1 || gdStr(v.Body, "data", 0, "sublabel") != "PRD-KRK · Karkas" ||
		gdNum(v.Body, "data", 0, "meta", "shelf_life_days") != 5 || gdAt(v.Body, "data", 0, "meta", "is_default_carcass_product") != true {
		t.Fatalf("lookup produk: %v", v.Body)
	}
	if v := e.do("GET", "/v1/lookups/receivable-slaughter-batches", e.fi, nil, nil); gdNum(v.Body, "page", "total") != 1 || !strings.Contains(gdStr(v.Body, "data", 0, "sublabel"), "2 karkas · potong ") {
		t.Fatalf("lookup batch: %v", v.Body)
	}
	for _, p := range []string{"/v1/warehouses", "/v1/product-stocks", "/v1/lookups/warehouses", "/v1/carcasses"} {
		gdWant(t, e.do("GET", p, e.abk, nil, nil), 403, "forbidden")
	}
	gdWant(t, e.do("GET", "/v1/carcasses", e.fi, nil, nil), 403, "forbidden") // finance tidak punya carcass.view
}

func TestGudangKonkurensiSaldoNomorDanTernak(t *testing.T) {
	e := newGdEnv(t)
	// 1) Penyesuaian kurangi paralel: saldo tidak pernah minus, tepat 3 yang berhasil.
	sid := e.manualStock("PRD-DGG", "10", 10000, 0, "", "R1-A", nil)
	var ok, insuff atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := gdPost(e.harness, e.cs, "/v1/product-stocks/"+sid+"/adjust", map[string]any{"direction": "decrease", "weight_delta_g": 3000, "date": gdDate(0), "reason": "paralel"})
			switch {
			case r.Status == 200:
				ok.Add(1)
			case r.Status == 422 && errCode(r) == "insufficient_stock":
				insuff.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}()
	}
	wg.Wait()
	d := e.do("GET", "/v1/product-stocks/"+sid, e.cs, nil, nil)
	if ok.Load() != 3 || insuff.Load() != 9 || gdNum(d.Body, "data", "weight_g") != 1000 {
		t.Fatalf("saldo: ok=%d insuff=%d weight=%v", ok.Load(), insuff.Load(), gdNum(d.Body, "data", "weight_g"))
	}
	// 2) Nomor stok unik & berurutan di bawah penerimaan paralel.
	nums := make(chan string, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := gdPost(e.harness, e.cs, "/v1/cold-storage-receipts/manual", map[string]any{"product_type_id": e.ptID("PRD-KLT"), "qty": "1", "weight_g": 1000, "received_on": gdDate(0)})
			if r.Status != 201 {
				t.Errorf("manual paralel: %d %v", r.Status, r.Body)
				return
			}
			nums <- gdStr(r.Body, "data", "number")
		}()
	}
	wg.Wait()
	close(nums)
	seen := map[string]bool{}
	for n := range nums {
		if seen[n] {
			t.Fatalf("nomor stok ganda: %s", n)
		}
		seen[n] = true
	}
	if len(seen) != 10 {
		t.Fatalf("mau 10 nomor unik, dapat %d", len(seen))
	}
	// 3) Dua batch bersamaan memuat ternak yang sama: tepat satu berhasil.
	a := e.animal("DMB-0951", 40000, nil)
	var created, rejected atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.createBatch(gdDate(0), "sale", a)
			switch r.Status {
			case 201:
				created.Add(1)
			case 422:
				rejected.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}()
	}
	wg.Wait()
	if created.Load() != 1 || rejected.Load() != 5 {
		t.Fatalf("satu ternak satu batch aktif: dibuat=%d ditolak=%d", created.Load(), rejected.Load())
	}
	// 4) Nomor POTONG unik di bawah pembuatan paralel (ternak berbeda).
	pnums := make(chan string, 8)
	for i := 0; i < 8; i++ {
		an := e.animal(fmt.Sprintf("DMB-096%d", i), 40000, nil)
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.createBatch(gdDate(0), "sale", an)
			if r.Status != 201 {
				t.Errorf("batch paralel: %d %v", r.Status, r.Body)
				return
			}
			pnums <- gdStr(r.Body, "data", "number")
		}()
	}
	wg.Wait()
	close(pnums)
	pseen := map[string]bool{}
	for n := range pnums {
		if pseen[n] {
			t.Fatalf("nomor batch ganda %s", n)
		}
		pseen[n] = true
	}
}

// API paket untuk modul Penjualan: reservasi, konsumsi, pengembalian, FEFO, karkas terkirim.
func TestGudangInventoryUntukPenjualan(t *testing.T) {
	e := newGdEnv(t)
	inv := GudangService(e.app.DB).Inventory()
	ctx := context.Background()
	d := e.app.DB
	older := e.manualStock("PRD-DGG", "10", 10000, -5, gdDate(3), "R1-A", nil)
	newer := e.manualStock("PRD-DGG", "10", 10000, -1, gdDate(40), "R1-A", nil)
	expired := e.manualStock("PRD-DGG", "10", 10000, -9, gdDate(-1), "R1-A", nil)
	ptype := e.ptID("PRD-DGG")

	picks, err := inv.FEFOPicks(ctx, DevFarmID, ptype, 10)
	// stok seed 00002 (Daging, kedaluwarsa +80) ikut; yang kedaluwarsa tidak.
	if err != nil || len(picks) != 3 || picks[0].StockID != older || picks[1].StockID != newer || picks[2].ExpiresOn.Before(picks[1].ExpiresOn) {
		t.Fatalf("FEFO: %v %+v", err, picks)
	}
	ref := gudang.StockRef{Type: "sales_order", ID: id.New(), Number: "SO-1"}
	// Reservasi dalam transaksi pemanggil.
	if err := d.InTx(ctx, func(ctx context.Context) error { return inv.Reserve(ctx, DevFarmID, older, ref, "4", 4000) }); err != nil {
		t.Fatal(err)
	}
	a, _ := inv.CheckStock(ctx, DevFarmID, older)
	if a.Status != gudang.StockReserved || a.ReservedG != 4000 || a.AvailableG != 6000 || a.AvailableQty != "6" {
		t.Fatalf("setelah reservasi: %+v", a)
	}
	// Ada reservasi lain → sisa tidak cukup.
	err = d.InTx(ctx, func(ctx context.Context) error {
		return inv.Reserve(ctx, DevFarmID, older, gudang.StockRef{Type: "sales_order", ID: id.New()}, "7", 7000)
	})
	if err == nil || !strings.Contains(err.Error(), "insufficient_stock") {
		t.Fatalf("mau insufficient_stock: %v", err)
	}
	if err := d.InTx(ctx, func(ctx context.Context) error {
		return inv.Reserve(ctx, DevFarmID, expired, ref, "1", 1000)
	}); err == nil || !strings.Contains(err.Error(), "state_conflict") {
		t.Fatalf("stok kedaluwarsa tidak boleh dipesan: %v", err)
	}
	// Stok yang dipesan tidak bisa diproses (409) tetapi bisa dipindah.
	gdWant(t, gdPost(e.harness, e.cs, "/v1/product-stocks/"+older+"/process", map[string]any{"processed_on": gdDate(0), "input_weight_g": 1000,
		"outputs": []any{map[string]any{"product_type_id": ptype, "qty": "1", "weight_g": 500}}}), 409, "state_conflict")
	// Konsumsi 4 kg milik ref → reservasi lepas, saldo berkurang, mutasi shipment.
	if err := d.InTx(ctx, func(ctx context.Context) error {
		_, err := inv.Consume(ctx, gudang.ConsumeInput{FarmID: DevFarmID, StockID: older, Ref: gudang.StockRef{Type: "shipment", ID: "shp-1", Number: "KIRIM-1"}, Qty: "4", WeightG: 4000, ActorName: "Sistem"})
		return err
	}); err != nil {
		t.Fatalf("konsumsi: %v", err)
	}
	sd := e.do("GET", "/v1/product-stocks/"+older, e.cs, nil, nil)
	// Reservasi SO masih ada (ref berbeda dari ref pengiriman) → konsumsi memakai sisa tak terpesan 6 kg ≥ 4 kg.
	if gdNum(sd.Body, "data", "weight_g") != 6000 || gdStr(sd.Body, "data", "recent_movements", 0, "type") != "shipment" || gdNum(sd.Body, "data", "shipments", 0, "weight_g") != 4000 ||
		gdStr(sd.Body, "data", "shipments", 0, "number") != "KIRIM-1" {
		t.Fatalf("setelah konsumsi: %v", sd.Body)
	}
	// Konsumsi melebihi sisa → tidak minus.
	err = d.InTx(ctx, func(ctx context.Context) error {
		_, err := inv.Consume(ctx, gudang.ConsumeInput{FarmID: DevFarmID, StockID: older, Ref: gudang.StockRef{Type: "shipment", ID: "shp-2"}, Qty: "3", WeightG: 3000})
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "insufficient_stock") {
		t.Fatalf("mau insufficient_stock: %v", err)
	}
	// Lepas reservasi SO, kembalikan 4 kg.
	if err := d.InTx(ctx, func(ctx context.Context) error { return inv.Release(ctx, DevFarmID, ref, "") }); err != nil {
		t.Fatal(err)
	}
	if err := d.InTx(ctx, func(ctx context.Context) error {
		_, err := inv.Return(ctx, gudang.ReturnInput{FarmID: DevFarmID, StockID: older, Ref: gudang.StockRef{Type: "shipment", ID: "shp-1"}, Qty: "4", WeightG: 4000})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a, _ = inv.CheckStock(ctx, DevFarmID, older)
	if a.WeightG != 10000 || a.Status == gudang.StockReserved {
		t.Fatalf("setelah pengembalian: %+v", a)
	}
	// Konkurensi: 10 konsumsi paralel 3 kg dari 10 kg → tepat 3 berhasil, saldo 1 kg.
	var okN atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := d.InTx(ctx, func(ctx context.Context) error {
				_, err := inv.Consume(ctx, gudang.ConsumeInput{FarmID: DevFarmID, StockID: older, Ref: gudang.StockRef{Type: "shipment", ID: fmt.Sprintf("p-%d", i)}, Qty: "3", WeightG: 3000})
				return err
			})
			if err == nil {
				okN.Add(1)
			}
		}(i)
	}
	wg.Wait()
	a, _ = inv.CheckStock(ctx, DevFarmID, older)
	if okN.Load() != 3 || a.WeightG != 1000 {
		t.Fatalf("konsumsi paralel: ok=%d weight=%d", okN.Load(), a.WeightG)
	}
	// Karkas terkirim: karkas dari seed (fresh).
	var cid string
	_ = e.app.DB.Pool().QueryRow(ctx, `SELECT id FROM carcasses WHERE status = 'fresh' ORDER BY number LIMIT 1`).Scan(&cid)
	if err := d.InTx(ctx, func(ctx context.Context) error { return inv.ShipCarcasses(ctx, DevFarmID, []string{cid}) }); err != nil {
		t.Fatal(err)
	}
	if err := d.InTx(ctx, func(ctx context.Context) error { return inv.ShipCarcasses(ctx, DevFarmID, []string{cid}) }); err == nil || !strings.Contains(err.Error(), "state_conflict") {
		t.Fatalf("karkas terkirim tidak boleh dikirim lagi: %v", err)
	}
}
