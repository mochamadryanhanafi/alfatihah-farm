package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"afms-api/internal/modules/masterdata"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

// Uji Master Data generik. Pengenal tingkat-paket berawalan `md`.

type mdEnv struct {
	*harness
	super, manager, finance, abk string
}

func mdNew(t *testing.T) *mdEnv {
	t.Helper()
	d := testdb.NewIntegration(t) // FK utuh = skema produksi
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, app: a}
	return &mdEnv{harness: h, super: h.login("superadmin@afms.test"), manager: h.login("manager@afms.test"),
		finance: h.login("finance@afms.test"), abk: h.login("abk@afms.test")}
}

func mdData(t *testing.T, r resp) map[string]any {
	t.Helper()
	d, ok := r.Body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data bukan objek: status %d %v", r.Status, r.Body)
	}
	return d
}

func mdRows(t *testing.T, r resp) []any {
	t.Helper()
	if r.Status != 200 {
		t.Fatalf("status %d: %v", r.Status, r.Body)
	}
	d, ok := r.Body["data"].([]any)
	if !ok {
		t.Fatalf("data bukan larik: %v", r.Body)
	}
	return d
}

func mdFieldErrs(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["code"].(string) + "|" + m["message"].(string)
	}
	return out
}

func mdMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["message"].(string)
	return s
}

// mdPost membuat baris dan mewajibkan 201.
func (e *mdEnv) mdPost(ds string, body map[string]any) map[string]any {
	e.t.Helper()
	r := e.do("POST", "/v1/master-data/"+ds, e.manager, body, map[string]string{"Idempotency-Key": id.New()})
	if r.Status != 201 {
		e.t.Fatalf("POST %s %v: status %d %v", ds, body, r.Status, r.Body)
	}
	return mdData(e.t, r)
}

func (e *mdEnv) mdWrite(method, path, token string, body any) resp {
	h := map[string]string{}
	if method == "POST" {
		h["Idempotency-Key"] = id.New()
	}
	return e.do(method, path, token, body, h)
}

func (e *mdEnv) mdSQL(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("SQL: %v\n%s", err, sql)
	}
}

// ---- katalog -------------------------------------------------------------------------------

func TestMdKatalog(t *testing.T) {
	e := mdNew(t)
	r := e.do("GET", "/v1/master-data", e.manager, nil, nil)
	rows := mdRows(t, r)
	if len(rows) != 24 {
		t.Fatalf("dataset = %d, want 24", len(rows))
	}
	var keys []string
	for _, x := range rows {
		m := x.(map[string]any)
		keys = append(keys, m["key"].(string))
		for _, k := range []string{"group", "label", "count", "scope", "can_create", "can_delete", "write_permission", "fields", "filters"} {
			if _, ok := m[k]; !ok {
				t.Errorf("%v: kunci %q hilang", m["key"], k)
			}
		}
	}
	want := masterdata.Keys()
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Errorf("urutan katalog %v", keys)
	}
	byKey := map[string]map[string]any{}
	for _, x := range rows {
		m := x.(map[string]any)
		byKey[m["key"].(string)] = m
	}
	if byKey["farms"]["scope"] != "organization" || byKey["farms"]["write_permission"] != "farm.admin" || byKey["pens"]["write_permission"] != "master.manage" {
		t.Errorf("scope/izin tulis: %v %v", byKey["farms"], byKey["pens"])
	}
	for _, k := range []string{"shifts", "kpi-definitions"} {
		if byKey[k]["can_create"] != false || byKey[k]["can_delete"] != false {
			t.Errorf("%s harus tanpa buat/hapus", k)
		}
	}
	if f := byKey["blocks"]["filters"].([]any); len(f) != 1 || f[0] != "pen_id" {
		t.Errorf("filter blocks %v", f)
	}
	// ETag/304.
	etag := r.Header.Get("ETag")
	if etag == "" {
		t.Fatal("ETag kosong")
	}
	if r2 := e.do("GET", "/v1/master-data", e.manager, nil, map[string]string{"If-None-Match": etag}); r2.Status != http.StatusNotModified {
		t.Errorf("If-None-Match → %d", r2.Status)
	}
	// Izin: finance (master.view) boleh baca; ABK tidak; tanpa token 401.
	if r := e.do("GET", "/v1/master-data", e.finance, nil, nil); r.Status != 200 {
		t.Errorf("finance baca katalog: %d", r.Status)
	}
	if r := e.do("GET", "/v1/master-data", e.abk, nil, nil); r.Status != 403 {
		t.Errorf("abk katalog: %d", r.Status)
	}
	if r := e.do("GET", "/v1/master-data", "", nil, nil); r.Status != 401 {
		t.Errorf("tanpa token: %d", r.Status)
	}
	// Katalog identik dengan skema: ref + enum + money.
	f := byKey["animal-types"]["fields"].([]any)
	var money bool
	for _, x := range f {
		if x.(map[string]any)["is_money"] == true {
			money = true
		}
	}
	if !money {
		t.Error("animal-types tanpa field is_money")
	}
}

// ---- CRUD semua dataset yang dapat dibuat -------------------------------------------------------

func TestMdCRUDSemuaDataset(t *testing.T) {
	e := mdNew(t)
	pen := e.mdPost("pens", map[string]any{"name": "Kandang Uji", "type_label": "Uji"})
	if pen["code"] == "" || !strings.HasPrefix(pen["code"].(string), "K") {
		t.Errorf("kode kandang otomatis: %v", pen["code"])
	}
	cat := e.mdPost("task-categories", map[string]any{"name": "Kategori Uji"})
	wh := e.mdPost("warehouses", map[string]any{"name": "Chiller Uji", "type": "chiller", "capacity_weight_g": 500000})
	stockItem := "" // dibuat lewat SQL: item stok tidak bagian master data
	{
		var sc string
		_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT id::text FROM stock_categories WHERE farm_id = $1 LIMIT 1`, DevFarmID).Scan(&sc)
		if sc == "" {
			sc = id.New()
			e.mdSQL(`INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1, $2, 'Kat Uji', 'feed')`, sc, DevFarmID)
		}
		stockItem = id.New()
		e.mdSQL(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit) VALUES ($1, $2, 'ITM-UJI', 'Item Uji', $3, 'kg')`, stockItem, DevFarmID, sc)
	}
	// Grade A contoh tak bertepi atas → beri batas supaya rentang baru muat.
	e.mdSQL(`UPDATE weight_grades SET max_weight_g = 90000 WHERE farm_id = $1 AND max_weight_g IS NULL`, DevFarmID)

	cases := []struct {
		ds    string
		body  map[string]any
		patch map[string]any
		key   string // field khusus yang diperiksa pada respons
		want  any
	}{
		{"pens", map[string]any{"name": "Kandang A", "type_label": "X"}, map[string]any{"type_label": "Y"}, "type_label", "Y"},
		{"blocks", map[string]any{"name": "B1", "pen_id": pen["id"], "capacity": 12, "line_no": 1, "row_no": 2, "side": "right"}, map[string]any{"capacity": 15}, "capacity", float64(15)},
		{"task-categories", map[string]any{"name": "Kat A"}, map[string]any{"name": "Kat A2"}, "name", "Kat A2"},
		{"task-templates", map[string]any{"name": "Jobdesk A", "category_id": cat["id"], "description": "Isi"}, map[string]any{"description": "Baru"}, "description", "Baru"},
		{"stock-categories", map[string]any{"name": "SK A", "kind": "medicine"}, map[string]any{"kind": "vitamin"}, "kind", "vitamin"},
		{"positions", map[string]any{"name": "Mandor"}, map[string]any{"name": "Mandor 2"}, "name", "Mandor 2"},
		{"diseases", map[string]any{"name": "Cacingan", "notes": "n"}, map[string]any{"notes": nil}, "notes", nil},
		{"treatment-types", map[string]any{"name": "Cukur Bulu", "sort_order": 9}, map[string]any{"notes": "rutin"}, "notes", "rutin"},
		{"mortality-causes", map[string]any{"name": "Tersedak", "notes": "n"}, map[string]any{"name": "Tersedak pakan"}, "name", "Tersedak pakan"},
		{"medicines", map[string]any{"name": "Ivermectin", "unit": "ml", "stock_item_id": stockItem}, map[string]any{"unit": "cc"}, "unit", "cc"},
		{"vaccines", map[string]any{"name": "PMK", "stock_item_id": stockItem}, map[string]any{"notes": "booster"}, "notes", "booster"},
		{"breeds", map[string]any{"name": "Garut Uji"}, map[string]any{"notes": "c"}, "notes", "c"},
		{"weight-grades", map[string]any{"name": "Grade Uji", "min_weight_g": 90000, "max_weight_g": 120000, "sort_order": 9}, map[string]any{"max_weight_g": 130000}, "max_weight_g", float64(130000)},
		{"animal-types", map[string]any{"name": "Kambing Uji", "default_price_basis": "per_head", "default_price_amount": 1500000}, map[string]any{"default_price_amount": 1600000}, "default_price_amount", float64(1600000)},
		{"suppliers", map[string]any{"name": "CV Uji", "contact_name": "Budi", "phone": "0812"}, map[string]any{"address": "Jl. Uji"}, "address", "Jl. Uji"},
		{"products", map[string]any{"name": "Hati", "unit": "kg", "shelf_life_days": 30, "default_price_amount": 90000}, map[string]any{"unit": "pcs"}, "unit", "pcs"},
		{"sales-services", map[string]any{"name": "Pupuk Uji", "kind": "fertilizer", "unit": "karung", "default_price_amount": 12000}, map[string]any{"unit": "plastik PE", "kind": "aqiqah"}, "unit", "plastik PE"},
		{"warehouses", map[string]any{"name": "Freezer Uji", "type": "freezer", "capacity_weight_g": 100000, "location_note": "Belakang"}, map[string]any{"capacity_weight_g": 200000}, "capacity_weight_g", float64(200000)},
		{"storage-locations", map[string]any{"name": "Rak Uji", "warehouse_id": wh["id"], "zone": "A", "rack": "1", "bin": "x"}, map[string]any{"bin": "y"}, "bin", "y"},
		{"expense-categories", map[string]any{"name": "Biaya Uji", "group": "other"}, map[string]any{"group": "operational"}, "group", "operational"},
		{"revenue-categories", map[string]any{"name": "Pendapatan Uji"}, map[string]any{"name": "Pendapatan Uji 2"}, "name", "Pendapatan Uji 2"},
	}
	for _, c := range cases {
		t.Run(c.ds, func(t *testing.T) {
			created := e.mdPost(c.ds, c.body)
			rid := created["id"].(string)
			if created["version"] != float64(1) || created["code"] == nil || created["usage_count"] != float64(0) {
				t.Fatalf("respons buat: %v", created)
			}
			acts, _ := created["allowed_actions"].([]any)
			if len(acts) != 2 {
				t.Errorf("allowed_actions %v", acts)
			}
			path := "/v1/master-data/" + c.ds + "/" + rid
			// GET detail
			got := mdData(t, e.do("GET", path, e.manager, nil, nil))
			if got["name"] != created["name"] || got["version"] != float64(1) {
				t.Errorf("detail: %v", got)
			}
			// daftar memuatnya, dengan q
			rows := mdRows(t, e.do("GET", "/v1/master-data/"+c.ds+"?q="+fmt.Sprint(created["code"]), e.manager, nil, nil))
			if len(rows) != 1 {
				t.Errorf("q=kode → %d baris", len(rows))
			}
			if _, has := rows[0].(map[string]any)["version"]; has {
				t.Error("daftar tidak boleh memuat version")
			}
			// PATCH
			body := map[string]any{"version": 1}
			for k, v := range c.patch {
				body[k] = v
			}
			up := e.mdWrite("PATCH", path, e.manager, body)
			if up.Status != 200 {
				t.Fatalf("PATCH: %d %v", up.Status, up.Body)
			}
			ud := mdData(t, up)
			if ud["version"] != float64(2) || ud[c.key] != c.want {
				t.Errorf("setelah PATCH: version=%v %s=%v", ud["version"], c.key, ud[c.key])
			}
			// versi lama → 409
			if r := e.mdWrite("PATCH", path, e.manager, body); r.Status != 409 || errCode(r) != "stale_version" {
				t.Errorf("stale: %d %s", r.Status, errCode(r))
			}
			// nonaktifkan lalu filter is_active
			off := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 2, "is_active": false})
			if off.Status != 200 || mdData(t, off)["is_active"] != false {
				t.Fatalf("nonaktif: %d %v", off.Status, off.Body)
			}
			if n := len(mdRows(t, e.do("GET", "/v1/master-data/"+c.ds+"?is_active=false", e.manager, nil, nil))); n == 0 {
				t.Error("is_active=false kosong")
			}
			// hapus
			if r := e.do("DELETE", path, e.manager, nil, nil); r.Status != 204 {
				t.Fatalf("DELETE: %d %v", r.Status, r.Body)
			}
			if r := e.do("GET", path, e.manager, nil, nil); r.Status != 404 {
				t.Errorf("GET setelah hapus: %d", r.Status)
			}
			if r := e.do("DELETE", path, e.manager, nil, nil); r.Status != 404 {
				t.Errorf("DELETE ulang: %d", r.Status)
			}
		})
	}
	// Setiap perubahan tercatat di audit (module=master).
	var n int
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action LIKE 'master_data.%' AND entity_type = 'suppliers'`).Scan(&n); err != nil || n < 4 {
		t.Errorf("audit suppliers = %d (%v)", n, err)
	}
	r := e.do("GET", "/v1/audit-logs?module=master", e.super, nil, nil)
	if r.Status != 200 || len(mdRows(t, r)) == 0 {
		t.Errorf("audit trail module=master: %d %v", r.Status, r.Body)
	}
}

// ---- validasi ------------------------------------------------------------------------------

func TestMdValidasi(t *testing.T) {
	e := mdNew(t)
	post := func(ds string, body map[string]any) resp {
		return e.mdWrite("POST", "/v1/master-data/"+ds, e.manager, body)
	}
	// Semua galat sekaligus + pesan baku.
	r := post("blocks", map[string]any{"capacity": 0, "side": "tengah"})
	if r.Status != 422 || errCode(r) != "validation_failed" {
		t.Fatalf("blocks kosong: %d %v", r.Status, r.Body)
	}
	fe := mdFieldErrs(r)
	for f, want := range map[string]string{
		"name": "required|Nama wajib diisi.", "pen_id": "required|Kandang wajib diisi.",
		"capacity": "out_of_range|Kapasitas di luar batas (1–1000).", "side": "invalid|Sisi tidak valid.",
		"line_no": "required|Baris wajib diisi.", "row_no": "required|Deret wajib diisi.",
	} {
		if fe[f] != want {
			t.Errorf("%s = %q, want %q", f, fe[f], want)
		}
	}
	pen := e.mdPost("pens", map[string]any{"name": "Kandang V"})
	if fe := mdFieldErrs(post("blocks", map[string]any{"name": "B", "pen_id": id.New(), "capacity": 5, "line_no": 1, "row_no": 1, "side": "left"})); fe["pen_id"] != "not_found|Kandang tidak ditemukan." {
		t.Errorf("rujukan hilang: %v", fe)
	}
	if fe := mdFieldErrs(post("breeds", map[string]any{"name": strings.Repeat("x", 101), "notes": strings.Repeat("y", 501), "code": "abc def"})); fe["name"] != "too_long|Nama maksimal 100 karakter." || fe["notes"] != "too_long|Catatan maksimal 500 karakter." || fe["code"] != "invalid|Kode tidak valid." {
		t.Errorf("breeds: %v", fe)
	}
	if fe := mdFieldErrs(post("breeds", map[string]any{"name": "ok", "code": strings.Repeat("A", 21)})); fe["code"] != "too_long|Kode maksimal 20 karakter." {
		t.Errorf("kode panjang: %v", fe)
	}
	if fe := mdFieldErrs(post("task-templates", map[string]any{"name": strings.Repeat("j", 150), "category_id": nil})); fe["category_id"] != "required|Kategori wajib diisi." || fe["name"] != "" {
		t.Errorf("task-templates (nama ≤ 150): %v", fe)
	}
	if fe := mdFieldErrs(post("animal-types", map[string]any{"name": "X", "default_price_basis": "per_kg", "default_price_amount": -1})); fe["default_price_amount"] != "out_of_range|Harga Bawaan di luar batas (minimal 0)." {
		t.Errorf("harga negatif: %v", fe)
	}
	if fe := mdFieldErrs(post("animal-types", map[string]any{"name": "X", "default_price_basis": "per_kg", "default_price_amount": "10"})); fe["default_price_amount"] != "invalid|Harga Bawaan tidak valid." {
		t.Errorf("harga string: %v", fe)
	}
	if fe := mdFieldErrs(post("animal-types", map[string]any{"name": "X", "default_price_basis": "per_kg", "default_price_amount": 1.5})); fe["default_price_amount"] == "" {
		t.Errorf("harga desimal harus ditolak: %v", fe)
	}
	if fe := mdFieldErrs(post("warehouses", map[string]any{"name": "W", "type": "chiller", "capacity_weight_g": 0})); fe["capacity_weight_g"] != "out_of_range|Kapasitas di luar batas (minimal 1)." {
		t.Errorf("kapasitas gudang: %v", fe)
	}
	if fe := mdFieldErrs(post("products", map[string]any{"name": "P", "unit": "ekor", "shelf_life_days": 4000})); fe["unit"] != "invalid|Satuan tidak valid." || fe["shelf_life_days"] != "out_of_range|Masa Simpan (hari) di luar batas (0–3650)." {
		t.Errorf("products: %v", fe)
	}
	if fe := mdFieldErrs(post("sales-services", map[string]any{"name": "J", "kind": "lain", "unit": "  ", "default_price_amount": 0})); fe["kind"] != "invalid|Jenis tidak valid." || fe["unit"] != "required|Satuan wajib diisi." || fe["default_price_amount"] != "out_of_range|Harga Bawaan di luar batas (minimal 1)." {
		t.Errorf("sales-services: %v", fe)
	}
	if fe := mdFieldErrs(post("sales-services", map[string]any{"name": "J", "kind": "fertilizer", "unit": strings.Repeat("k", 21), "default_price_amount": 1})); fe["unit"] != "too_long|Satuan maksimal 20 karakter." {
		t.Errorf("satuan jasa panjang: %v", fe)
	}
	// Field tak dikenal / hanya-baca / code terkunci → 400.
	for _, c := range []struct {
		ds   string
		body map[string]any
	}{
		{"breeds", map[string]any{"name": "Z", "warna": "x"}},
		{"blocks", map[string]any{"name": "Z", "code": "K1-Z", "pen_id": pen["id"], "capacity": 1, "line_no": 1, "row_no": 1, "side": "left"}},
		{"pens", map[string]any{"name": "Z", "capacity": 99}},
		{"expense-categories", map[string]any{"name": "Z", "group": "other", "is_system": true}},
		{"breeds", map[string]any{"name": "Z", "usage_count": 3}},
	} {
		if r := post(c.ds, c.body); r.Status != 400 || errCode(r) != "bad_request" {
			t.Errorf("%s %v → %d %s", c.ds, c.body, r.Status, errCode(r))
		}
	}
	// Body kosong / bukan objek.
	if r := e.do("POST", "/v1/master-data/breeds", e.manager, nil, map[string]string{"Idempotency-Key": id.New()}); r.Status != 400 {
		t.Errorf("body kosong: %d", r.Status)
	}
	// Dataset tak dikenal → 404; PATCH tanpa version → 422.
	if r := e.do("GET", "/v1/master-data/tidak-ada", e.manager, nil, nil); r.Status != 404 {
		t.Errorf("dataset asing: %d", r.Status)
	}
	b := e.mdPost("breeds", map[string]any{"name": "Dombos"})
	if r := e.mdWrite("PATCH", "/v1/master-data/breeds/"+b["id"].(string), e.manager, map[string]any{"name": "Baru"}); r.Status != 422 || mdFieldErrs(r)["version"] == "" {
		t.Errorf("PATCH tanpa version: %d %v", r.Status, r.Body)
	}
	// Nama kosong pada PATCH.
	if r := e.mdWrite("PATCH", "/v1/master-data/breeds/"+b["id"].(string), e.manager, map[string]any{"version": 1, "name": "  "}); r.Status != 422 || mdFieldErrs(r)["name"] != "required|Nama wajib diisi." {
		t.Errorf("PATCH nama kosong: %d %v", r.Status, r.Body)
	}
	// Parameter daftar salah → 400.
	for _, qs := range []string{"?is_active=ya", "?sort=zzz", "?limit=0", "?cursor=@@"} {
		if r := e.do("GET", "/v1/master-data/breeds"+qs, e.manager, nil, nil); r.Status != 400 {
			t.Errorf("breeds%s → %d", qs, r.Status)
		}
	}
	if r := e.do("GET", "/v1/master-data/blocks?pen_id=bukan-uuid", e.manager, nil, nil); r.Status != 400 {
		t.Errorf("filter pen_id salah: %d", r.Status)
	}
	if r := e.do("GET", "/v1/master-data/warehouses?type=gudang", e.manager, nil, nil); r.Status != 400 {
		t.Errorf("filter type salah: %d", r.Status)
	}
}

// ---- keunikan ------------------------------------------------------------------------------

func TestMdKeunikan(t *testing.T) {
	e := mdNew(t)
	e.mdPost("breeds", map[string]any{"name": "Garut Uji", "code": "g-1"}) // kode dinormalkan ke huruf besar
	r := e.mdWrite("POST", "/v1/master-data/breeds", e.manager, map[string]any{"name": "GARUT UJI"})
	if r.Status != 409 || errCode(r) != "duplicate" || mdFieldErrs(r)["name"] != "duplicate|Nama sudah dipakai." {
		t.Errorf("nama kembar tak peka huruf: %d %v", r.Status, r.Body)
	}
	r = e.mdWrite("POST", "/v1/master-data/breeds", e.manager, map[string]any{"name": "Texel", "code": "G-1"})
	if r.Status != 409 || mdFieldErrs(r)["code"] != "duplicate|Kode sudah dipakai." {
		t.Errorf("kode kembar: %d %v", r.Status, r.Body)
	}
	// Ubah ke nama yang sudah dipakai.
	tx := e.mdPost("breeds", map[string]any{"name": "Texel"})
	if r := e.mdWrite("PATCH", "/v1/master-data/breeds/"+tx["id"].(string), e.manager, map[string]any{"version": 1, "name": "garut uji"}); r.Status != 409 || errCode(r) != "duplicate" {
		t.Errorf("PATCH nama kembar: %d", r.Status)
	}
	// Menyimpan nama sendiri (hanya beda huruf) tidak bentrok dengan dirinya.
	if r := e.mdWrite("PATCH", "/v1/master-data/breeds/"+tx["id"].(string), e.manager, map[string]any{"version": 1, "name": "TEXEL"}); r.Status != 200 {
		t.Errorf("PATCH nama sendiri: %d %v", r.Status, r.Body)
	}
	// Blok unik per kandang; kode blok = kode kandang + nama.
	p1 := e.mdPost("pens", map[string]any{"name": "KP1"})
	p2 := e.mdPost("pens", map[string]any{"name": "KP2"})
	blk := func(pen any, name string) resp {
		return e.mdWrite("POST", "/v1/master-data/blocks", e.manager, map[string]any{"name": name, "pen_id": pen, "capacity": 5, "line_no": 1, "row_no": 1, "side": "left"})
	}
	b1 := blk(p1["id"], "A1")
	if b1.Status != 201 || mdData(t, b1)["code"] != p1["code"].(string)+"-A1" {
		t.Fatalf("blok: %d %v", b1.Status, b1.Body)
	}
	if r := blk(p1["id"], "a1"); r.Status != 409 || errCode(r) != "duplicate" {
		t.Errorf("blok kembar di kandang sama: %d", r.Status)
	}
	if r := blk(p2["id"], "A1"); r.Status != 201 {
		t.Errorf("nama blok sama di kandang lain harus boleh: %d %v", r.Status, r.Body)
	}
	// Lokasi simpan: zona+rak+bin unik per gudang.
	wh := e.mdPost("warehouses", map[string]any{"name": "G1", "type": "chiller", "capacity_weight_g": 1000})
	loc := func(name, bin string) resp {
		return e.mdWrite("POST", "/v1/master-data/storage-locations", e.manager, map[string]any{"name": name, "warehouse_id": wh["id"], "zone": "Z", "rack": "R", "bin": bin})
	}
	l1 := loc("L1", "1")
	if l1.Status != 201 || mdData(t, l1)["code"] != "Z-R-1" {
		t.Fatalf("lokasi: %d %v", l1.Status, l1.Body)
	}
	if r := loc("L2", "1"); r.Status != 409 || errCode(r) != "duplicate" {
		t.Errorf("zona+rak+bin kembar: %d %v", r.Status, r.Body)
	}
	if r := loc("L2", "2"); r.Status != 201 {
		t.Errorf("bin lain: %d %v", r.Status, r.Body)
	}
	// Kode otomatis berurutan: SUP-001, SUP-002 …
	a := e.mdPost("suppliers", map[string]any{"name": "S1"})
	b := e.mdPost("suppliers", map[string]any{"name": "S2"})
	if a["code"] != "SUP-001" || b["code"] != "SUP-002" {
		t.Errorf("kode otomatis %v %v", a["code"], b["code"])
	}
}

// Penulisan paralel: nama/kode otomatis tidak boleh kembar.
func TestMdKonkurensi(t *testing.T) {
	e := mdNew(t)
	var wg sync.WaitGroup
	codes := make([]string, 8)
	st := make([]int, 8)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.mdWrite("POST", "/v1/master-data/suppliers", e.manager, map[string]any{"name": fmt.Sprintf("Sup %d", i)})
			st[i] = r.Status
			if r.Status == 201 {
				codes[i] = mdData(t, r)["code"].(string)
			}
		}()
	}
	wg.Wait()
	seen := map[string]bool{}
	for i, c := range codes {
		if st[i] != 201 || seen[c] {
			t.Fatalf("paralel: status %v kode %v", st, codes)
		}
		seen[c] = true
	}
	// Nama sama paralel: tepat satu yang menang.
	var ok, dup int
	var mu sync.Mutex
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.mdWrite("POST", "/v1/master-data/breeds", e.manager, map[string]any{"name": "Sama"})
			mu.Lock()
			defer mu.Unlock()
			switch r.Status {
			case 201:
				ok++
			case 409:
				dup++
			}
		}()
	}
	wg.Wait()
	if ok != 1 || dup != 5 {
		t.Errorf("nama sama paralel: ok=%d dup=%d", ok, dup)
	}
	// PATCH paralel pada versi yang sama: tepat satu menang.
	b := e.mdPost("breeds", map[string]any{"name": "Ras Paralel"})
	ok, dup = 0, 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.mdWrite("PATCH", "/v1/master-data/breeds/"+b["id"].(string), e.manager, map[string]any{"version": 1, "notes": fmt.Sprint("n", i)})
			mu.Lock()
			defer mu.Unlock()
			switch r.Status {
			case 200:
				ok++
			case 409:
				dup++
			}
		}()
	}
	wg.Wait()
	if ok != 1 || dup != 4 {
		t.Errorf("PATCH versi sama paralel: ok=%d stale=%d", ok, dup)
	}
}

// ---- idempotensi -----------------------------------------------------------------------------

func TestMdIdempotensi(t *testing.T) {
	e := mdNew(t)
	key := id.New()
	do := func() resp {
		return e.do("POST", "/v1/master-data/breeds", e.manager, map[string]any{"name": "Idem"}, map[string]string{"Idempotency-Key": key})
	}
	r1, r2 := do(), do()
	if r1.Status != 201 || r2.Status != 201 || mdData(t, r1)["id"] != mdData(t, r2)["id"] {
		t.Errorf("replay: %d/%d %v", r1.Status, r2.Status, r2.Body)
	}
	if r := e.do("POST", "/v1/master-data/breeds", e.manager, map[string]any{"name": "Idem2"}, nil); r.Status != 400 && r.Status != 422 {
		t.Errorf("tanpa Idempotency-Key: %d", r.Status)
	}
	var n int
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM breeds WHERE name = 'Idem'`).Scan(&n)
	if n != 1 {
		t.Errorf("baris = %d", n)
	}
}

// ---- izin ----------------------------------------------------------------------------------------

func TestMdIzin(t *testing.T) {
	e := mdNew(t)
	br := e.mdPost("breeds", map[string]any{"name": "Izin"})
	path := "/v1/master-data/breeds/" + br["id"].(string)
	// ABK: tak ada akses sama sekali (hilangkan, bukan nonaktifkan → 403).
	for _, c := range []struct{ m, p string }{{"GET", "/v1/master-data/breeds"}, {"GET", path}, {"POST", "/v1/master-data/breeds"}, {"PATCH", path}, {"DELETE", path}} {
		if r := e.mdWrite(c.m, c.p, e.abk, map[string]any{"name": "x", "version": 1}); r.Status != 403 {
			t.Errorf("abk %s %s → %d", c.m, c.p, r.Status)
		}
	}
	// Finance: baca saja.
	if r := e.do("GET", path, e.finance, nil, nil); r.Status != 200 {
		t.Errorf("finance GET: %d", r.Status)
	} else if a, _ := mdData(t, r)["allowed_actions"].([]any); len(a) != 0 {
		t.Errorf("finance allowed_actions: %v", a)
	}
	for _, c := range []struct{ m, p string }{{"POST", "/v1/master-data/breeds"}, {"PATCH", path}, {"DELETE", path}} {
		if r := e.mdWrite(c.m, c.p, e.finance, map[string]any{"name": "x", "version": 1}); r.Status != 403 {
			t.Errorf("finance %s → %d", c.m, r.Status)
		}
	}
	// farms: izin tulis farm.admin. Manager contoh memegang farm.* (mencakup farm.admin); finance tidak punya.
	if r := e.mdWrite("POST", "/v1/master-data/farms", e.finance, map[string]any{"name": "Farm X", "short_name": "X"}); r.Status != 403 {
		t.Errorf("finance buat farm: %d", r.Status)
	}
	// Pengguna dengan master.view tetapi tanpa farm.admin → 403 pada farms walau punya master.manage.
	tok := e.mdUser("md-nofarm@afms.test", "master.view", "master.manage")
	if r := e.mdWrite("POST", "/v1/master-data/farms", tok, map[string]any{"name": "Farm X", "short_name": "X"}); r.Status != 403 {
		t.Errorf("master.manage tanpa farm.admin buat farm: %d", r.Status)
	}
	if r := e.mdWrite("POST", "/v1/master-data/breeds", tok, map[string]any{"name": "Dari Tanpa Farm"}); r.Status != 201 {
		t.Errorf("master.manage buat breeds: %d", r.Status)
	}
	// Farm lain: dataset berlingkup farm → baris farm lain = 404.
	other := id.New()
	e.mdSQL(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'Lain')`, other)
	ob := id.New()
	e.mdSQL(`INSERT INTO breeds (id, farm_id, name) VALUES ($1, $2, 'Ras Lain')`, ob, other)
	for _, m := range []string{"GET", "PATCH", "DELETE"} {
		if r := e.mdWrite(m, "/v1/master-data/breeds/"+ob, e.manager, map[string]any{"version": 1, "name": "z"}); r.Status != 404 {
			t.Errorf("breeds farm lain %s → %d", m, r.Status)
		}
	}
	if n := len(mdRows(t, e.do("GET", "/v1/master-data/breeds?q=Lain", e.manager, nil, nil))); n != 0 {
		t.Errorf("daftar membocorkan farm lain: %d", n)
	}
	// farms (organisasi): hanya farm tempat pengguna menjadi anggota.
	fr := mdRows(t, e.do("GET", "/v1/master-data/farms", e.super, nil, nil))
	if len(fr) != 1 || fr[0].(map[string]any)["id"] != DevFarmID {
		t.Errorf("farms terlihat: %v", fr)
	}
	if r := e.do("GET", "/v1/master-data/farms/"+other, e.super, nil, nil); r.Status != 404 {
		t.Errorf("farm non-anggota: %d", r.Status)
	}
	// Tautkan: superadmin menjadi anggota farm lain → terlihat & dapat diubah.
	e.mdSQL(`INSERT INTO farm_members (farm_id, user_id, role_id) SELECT $1, u.id, fm.role_id FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $2 WHERE u.email = 'superadmin@afms.test'`, other, DevFarmID)
	r := e.mdWrite("PATCH", "/v1/master-data/farms/"+other, e.super, map[string]any{"version": 1, "phone": "021"})
	if r.Status != 200 || mdData(t, r)["phone"] != "021" {
		t.Errorf("PATCH farm anggota: %d %v", r.Status, r.Body)
	}
	if len(mdRows(t, e.do("GET", "/v1/master-data/farms", e.super, nil, nil))) != 2 {
		t.Error("farms setelah ditautkan harus 2")
	}
	// Farm baru: respons buat ada; farm tak dapat dihapus; KPI otomatis tersedia untuk farm baru (trigger).
	nf := e.mdWrite("POST", "/v1/master-data/farms", e.super, map[string]any{"name": "Farm Baru", "short_name": "Baru", "location": "Boyolali"})
	if nf.Status != 201 || !strings.HasPrefix(mdData(t, nf)["code"].(string), "FRM-") {
		t.Fatalf("buat farm: %d %v", nf.Status, nf.Body)
	}
	var kpis int
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM kpi_definitions WHERE farm_id = $1`, mdData(t, nf)["id"]).Scan(&kpis)
	if kpis != 3 {
		t.Errorf("KPI farm baru = %d", kpis)
	}
	// Pembuat otomatis menjadi anggota farm baru (role sama) → farm baru langsung dapat dibuka pembuatnya.
	if r := e.do("GET", "/v1/master-data/farms/"+mdData(t, nf)["id"].(string), e.super, nil, nil); r.Status != 200 {
		t.Errorf("farm baru harus dapat dibuka pembuatnya: %d", r.Status)
	}
	if r := e.do("DELETE", "/v1/master-data/farms/"+other, e.super, nil, nil); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("hapus farm: %d %s", r.Status, errCode(r))
	}
	if fe := mdFieldErrs(e.mdWrite("POST", "/v1/master-data/farms", e.super, map[string]any{"name": "Z"})); fe["short_name"] == "" {
		t.Errorf("short_name wajib: %v", fe)
	}
}

// mdUser membuat pengguna dengan izin tertentu di farm dev dan mengembalikan token.
func (e *mdEnv) mdUser(email string, perms ...string) string {
	e.t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		e.t.Fatal(err)
	}
	uid, rid := id.New(), id.New()
	e.mdSQL(`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, email, email, hash)
	e.mdSQL(`INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true)`, rid, "r-"+email)
	for _, p := range perms {
		e.mdSQL(`INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, p)
	}
	e.mdSQL(`INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, rid)
	return e.login(email)
}

// ---- 💰 --------------------------------------------------------------------------------------------

func TestMdUangHilangTanpaIzin(t *testing.T) {
	e := mdNew(t)
	at := e.mdPost("animal-types", map[string]any{"name": "Domba Uji", "default_price_basis": "per_kg", "default_price_amount": 65000})
	pr := e.mdPost("products", map[string]any{"name": "Produk Uji", "unit": "kg", "default_price_amount": 1000})
	viewOnly := e.mdUser("md-viewonly@afms.test", "master.view")
	has := func(r resp, key string) bool {
		d, ok := r.Body["data"].(map[string]any)
		if ok {
			_, has := d[key]
			return has
		}
		rows, _ := r.Body["data"].([]any)
		if len(rows) == 0 {
			t.Fatalf("tidak ada baris: %v", r.Body)
		}
		_, has := rows[0].(map[string]any)[key]
		return has
	}
	atPath := "/v1/master-data/animal-types/" + at["id"].(string)
	// master.manage → ada; finance.view → ada; hanya master.view → HILANG (bukan null/0).
	for name, tok := range map[string]string{"manager": e.manager, "finance": e.finance, "super": e.super} {
		if !has(e.do("GET", atPath, tok, nil, nil), "default_price_amount") {
			t.Errorf("%s harus menerima default_price_amount", name)
		}
	}
	if r := e.do("GET", atPath, viewOnly, nil, nil); r.Status != 200 || has(r, "default_price_amount") {
		t.Errorf("master.view saja: %d, field uang bocor %v", r.Status, r.Body)
	}
	if r := e.do("GET", "/v1/master-data/animal-types", viewOnly, nil, nil); has(r, "default_price_amount") {
		t.Error("daftar animal-types membocorkan uang")
	}
	if r := e.do("GET", "/v1/master-data/products/"+pr["id"].(string), viewOnly, nil, nil); has(r, "default_price_amount") {
		t.Error("products membocorkan uang")
	}
	if r := e.do("GET", "/v1/master-data/sales-services", viewOnly, nil, nil); has(r, "default_price_amount") || has(r, "default_price") || !has(r, "unit") {
		t.Errorf("sales-services membocorkan uang: %v", r.Body)
	}
	// Audit Trail: perubahan harga disamarkan bagi yang tanpa finance.view (diatur admincore); data lain tetap.
	e.mdWrite("PATCH", atPath, e.manager, map[string]any{"version": 1, "default_price_amount": 70000})
	var chg string
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT changes::text FROM audit_log WHERE entity_type = 'animal-types' AND action = 'master_data.update'`).Scan(&chg)
	if !strings.Contains(chg, "default_price_amount") {
		t.Errorf("audit changes: %s", chg)
	}
}

// ---- aturan khusus dataset ---------------------------------------------------------------------

func TestMdShiftDanKPI(t *testing.T) {
	e := mdNew(t)
	if r := e.mdWrite("POST", "/v1/master-data/shifts", e.manager, map[string]any{"name": "Dini", "start_time": "01:00", "end_time": "05:00"}); r.Status != 409 || errCode(r) != "system_protected" || mdMsg(r) != "Data ini tidak dapat ditambah." {
		t.Errorf("POST shifts: %d %s %q", r.Status, errCode(r), mdMsg(r))
	}
	rows := mdRows(t, e.do("GET", "/v1/master-data/shifts?sort=code", e.manager, nil, nil))
	if len(rows) != 3 {
		t.Fatalf("shifts = %d", len(rows))
	}
	var pagi map[string]any
	for _, x := range rows {
		m := x.(map[string]any)
		if m["name"] == "Pagi" {
			pagi = m
		}
		if a := m["allowed_actions"].([]any); len(a) != 1 || a[0] != "edit" {
			t.Errorf("allowed_actions shift: %v", a)
		}
	}
	if pagi["shift_key"] != "morning" || pagi["start_time"] != "06:00" || pagi["end_time"] != "14:00" {
		t.Errorf("shift Pagi: %v", pagi)
	}
	path := "/v1/master-data/shifts/" + pagi["id"].(string)
	if r := e.do("DELETE", path, e.manager, nil, nil); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("DELETE shift: %d %s", r.Status, errCode(r))
	}
	if fe := mdFieldErrs(e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "start_time": "6:00", "end_time": "25:00"})); fe["start_time"] != "invalid|Jam Mulai tidak valid." || fe["end_time"] != "invalid|Jam Selesai tidak valid." {
		t.Errorf("jam salah: %v", fe)
	}
	if r := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "shift_key": "night"}); r.Status != 400 {
		t.Errorf("shift_key hanya-baca: %d", r.Status)
	}
	r := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "start_time": "05:30", "name": "Pagi Awal"})
	if r.Status != 200 || mdData(t, r)["start_time"] != "05:30" || mdData(t, r)["shift_key"] != "morning" {
		t.Errorf("PATCH shift: %d %v", r.Status, r.Body)
	}

	// KPI: bobot 40/30/30 → total 100; ubah satu → peringatan kpi_weight_sum; kembalikan → tanpa peringatan.
	kp := mdRows(t, e.do("GET", "/v1/master-data/kpi-definitions", e.manager, nil, nil))
	if len(kp) != 3 {
		t.Fatalf("kpi = %d", len(kp))
	}
	first := kp[0].(map[string]any)
	kpath := "/v1/master-data/kpi-definitions/" + first["id"].(string)
	w := first["weight"].(float64)
	r = e.mdWrite("PATCH", kpath, e.manager, map[string]any{"version": 1, "weight": 50})
	warns, _ := r.Body["warnings"].([]any)
	if r.Status != 200 || len(warns) != 1 || warns[0].(map[string]any)["code"] != "kpi_weight_sum" {
		t.Fatalf("peringatan bobot: %d %v", r.Status, r.Body)
	}
	if m := warns[0].(map[string]any)["message"].(string); !strings.HasPrefix(m, "Total bobot KPI aktif ") || !strings.HasSuffix(m, "; harus 100 agar skor dihitung tepat.") {
		t.Errorf("pesan peringatan: %q", m)
	}
	r = e.mdWrite("PATCH", kpath, e.manager, map[string]any{"version": 2, "weight": int(w)})
	if w2, _ := r.Body["warnings"].([]any); r.Status != 200 || len(w2) != 0 {
		t.Errorf("bobot kembali 100: %d %v", r.Status, r.Body)
	}
	if fe := mdFieldErrs(e.mdWrite("PATCH", kpath, e.manager, map[string]any{"version": 3, "weight": 101})); fe["weight"] != "out_of_range|Bobot di luar batas (0–100)." {
		t.Errorf("bobot 101: %v", fe)
	}
	if r := e.mdWrite("POST", "/v1/master-data/kpi-definitions", e.manager, map[string]any{"name": "KPI Baru", "weight": 1}); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("POST kpi: %d", r.Status)
	}
	if r := e.do("DELETE", kpath, e.manager, nil, nil); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("DELETE kpi: %d", r.Status)
	}
}

func TestMdKategoriBiayaSistem(t *testing.T) {
	e := mdNew(t)
	rows := mdRows(t, e.do("GET", "/v1/master-data/expense-categories?q=Gaji", e.manager, nil, nil))
	if len(rows) != 1 {
		t.Fatalf("kategori gaji = %d", len(rows))
	}
	g := rows[0].(map[string]any)
	if g["is_system"] != true || g["group"] != "labor" {
		t.Fatalf("Gaji ABK: %v", g)
	}
	if a := g["allowed_actions"].([]any); len(a) != 2 {
		// sistem: hapus tidak diizinkan
	} else {
		t.Errorf("kategori sistem tak boleh punya aksi delete: %v", a)
	}
	path := "/v1/master-data/expense-categories/" + g["id"].(string)
	if r := e.do("DELETE", path, e.manager, nil, nil); r.Status != 409 || errCode(r) != "system_protected" || mdMsg(r) != "Data bawaan sistem tidak dapat diubah atau dihapus." {
		t.Errorf("DELETE sistem: %d %s %q", r.Status, errCode(r), mdMsg(r))
	}
	if r := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "group": "other"}); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("ubah group sistem: %d", r.Status)
	}
	if r := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "name": "Gaji Baru"}); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("rename sistem: %d", r.Status)
	}
	// Kategori yang dibuat posting otomatis ("… (Sistem)") ikut terlindungi.
	sid := id.New()
	e.mdSQL(`INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, 'Pakan (Sistem)', 'feed')`, sid, DevFarmID)
	if r := e.do("DELETE", "/v1/master-data/expense-categories/"+sid, e.manager, nil, nil); r.Status != 409 || errCode(r) != "system_protected" {
		t.Errorf("DELETE kategori (Sistem): %d", r.Status)
	}
	// Dapat dinonaktifkan.
	if r := e.mdWrite("PATCH", path, e.manager, map[string]any{"version": 1, "is_active": false}); r.Status != 200 {
		t.Errorf("nonaktifkan kategori sistem: %d %v", r.Status, r.Body)
	}
	// Filter group; kategori yang dipakai biaya: tak dapat dihapus (in_use) dan usage_count terisi.
	pakan := mdRows(t, e.do("GET", "/v1/master-data/expense-categories?group=feed&q=Pakan", e.manager, nil, nil))
	if len(pakan) == 0 {
		t.Fatal("filter group=feed kosong")
	}
	cid := pakan[0].(map[string]any)["id"].(string)
	e.mdSQL(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount) VALUES ($1, $2, 'BIAYA-MD-0001', current_date, 'manual', $3, 1000)`, id.New(), DevFarmID, cid)
	d := mdData(t, e.do("GET", "/v1/master-data/expense-categories/"+cid, e.manager, nil, nil))
	if d["usage_count"] != float64(1) {
		t.Errorf("usage_count = %v", d["usage_count"])
	}
	if acts := d["allowed_actions"].([]any); len(acts) != 1 {
		t.Errorf("allowed_actions (dipakai) = %v", acts)
	}
	r := e.do("DELETE", "/v1/master-data/expense-categories/"+cid, e.manager, nil, nil)
	if r.Status != 409 || errCode(r) != "in_use" || mdMsg(r) != "Data dipakai oleh 1 data lain. Nonaktifkan saja, jangan dihapus." {
		t.Errorf("DELETE dipakai: %d %s %q", r.Status, errCode(r), mdMsg(r))
	}
}

func TestMdKandangBlokDanPopulasi(t *testing.T) {
	e := mdNew(t)
	pen := e.mdPost("pens", map[string]any{"name": "Kandang Pop", "code": "kp9"})
	if pen["code"] != "KP9" {
		t.Errorf("kode diubah ke huruf besar: %v", pen["code"])
	}
	blk := e.mdPost("blocks", map[string]any{"name": "A1", "pen_id": pen["id"], "capacity": 10, "line_no": 1, "row_no": 1, "side": "left"})
	if blk["code"] != "KP9-A1" || blk["pen"].(map[string]any)["name"] != "Kandang Pop" {
		t.Fatalf("blok: %v", blk)
	}
	// Kapasitas kandang = jumlah kapasitas blok.
	pd := mdData(t, e.do("GET", "/v1/master-data/pens/"+pen["id"].(string), e.manager, nil, nil))
	if pd["capacity"] != float64(10) || pd["block_count"] != float64(1) || pd["usage_count"] != float64(1) {
		t.Errorf("agregat kandang: %v", pd)
	}
	// Kandang yang punya blok tak dapat dihapus (dipakai).
	if r := e.do("DELETE", "/v1/master-data/pens/"+pen["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus kandang berblok: %d %s", r.Status, errCode(r))
	}
	// Ubah kode kandang → kode blok ikut.
	r := e.mdWrite("PATCH", "/v1/master-data/pens/"+pen["id"].(string), e.manager, map[string]any{"version": 1, "code": "KP10"})
	if r.Status != 200 {
		t.Fatalf("ubah kode kandang: %d %v", r.Status, r.Body)
	}
	if b := mdData(t, e.do("GET", "/v1/master-data/blocks/"+blk["id"].(string), e.manager, nil, nil)); b["code"] != "KP10-A1" {
		t.Errorf("kode blok mengikuti kandang: %v", b["code"])
	}
	// Isi blok dengan 4 ternak aktif.
	for i := 0; i < 4; i++ {
		e.mdSQL(`INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id, block_id) VALUES ($1, $2, $3, 'male', 'purchase', current_date, 20000, $4, $5)`,
			id.New(), DevFarmID, fmt.Sprintf("MD-%d", i), pen["id"], blk["id"])
	}
	bp := "/v1/master-data/blocks/" + blk["id"].(string)
	r = e.mdWrite("PATCH", bp, e.manager, map[string]any{"version": 1, "capacity": 3})
	if r.Status != 422 || mdFieldErrs(r)["capacity"] != "too_small|Kapasitas tidak boleh di bawah jumlah ternak saat ini (4)." {
		t.Errorf("kapasitas < populasi: %d %v", r.Status, r.Body)
	}
	if r := e.mdWrite("PATCH", bp, e.manager, map[string]any{"version": 1, "capacity": 4}); r.Status != 200 {
		t.Errorf("kapasitas = populasi: %d %v", r.Status, r.Body)
	}
	if r := e.mdWrite("PATCH", bp, e.manager, map[string]any{"version": 2, "is_quarantine": true}); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("ubah karantina saat berisi: %d %s", r.Status, errCode(r))
	}
	if r := e.mdWrite("PATCH", bp, e.manager, map[string]any{"version": 2, "is_active": false}); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("nonaktifkan blok berisi: %d", r.Status)
	}
	// Nonaktifkan kandang berisi ternak aktif → 409 in_use.
	if r := e.mdWrite("PATCH", "/v1/master-data/pens/"+pen["id"].(string), e.manager, map[string]any{"version": 2, "is_active": false}); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("nonaktifkan kandang berisi ternak: %d %v", r.Status, r.Body)
	}
	// Ternak keluar → kandang boleh dinonaktifkan.
	e.mdSQL(`UPDATE livestock SET status = 'exited' WHERE farm_id = $1 AND pen_id = $2`, DevFarmID, pen["id"])
	if r := e.mdWrite("PATCH", "/v1/master-data/pens/"+pen["id"].(string), e.manager, map[string]any{"version": 2, "is_active": false}); r.Status != 200 {
		t.Errorf("nonaktifkan kandang kosong: %d %v", r.Status, r.Body)
	}
	// Filter pen_id pada blok; limit + cursor.
	for _, n := range []string{"B2", "B3", "B4"} {
		e.mdPost("blocks", map[string]any{"name": n, "pen_id": pen["id"], "capacity": 5, "line_no": 1, "row_no": 2, "side": "right"})
	}
	pg1 := e.do("GET", "/v1/master-data/blocks?pen_id="+pen["id"].(string)+"&limit=3", e.manager, nil, nil)
	if len(mdRows(t, pg1)) != 3 {
		t.Fatalf("halaman 1: %v", pg1.Body)
	}
	pg, _ := pg1.Body["page"].(map[string]any)
	if pg["has_more"] != true || pg["total"] != float64(4) || pg["next_cursor"] == nil {
		t.Errorf("page: %v", pg)
	}
	pg2 := e.do("GET", "/v1/master-data/blocks?pen_id="+pen["id"].(string)+"&limit=3&cursor="+pg["next_cursor"].(string), e.manager, nil, nil)
	if len(mdRows(t, pg2)) != 1 || pg2.Body["page"].(map[string]any)["has_more"] != false {
		t.Errorf("halaman 2: %v", pg2.Body)
	}
	sum, _ := pg2.Body["summary"].(map[string]any)
	if sum["active_count"] == nil || sum["inactive_count"] == nil {
		t.Errorf("summary: %v", sum)
	}
	// Urutan: nama (bawaan), kode, -updated_at.
	for _, s := range []string{"name", "code", "-updated_at"} {
		if r := e.do("GET", "/v1/master-data/blocks?sort="+s, e.manager, nil, nil); r.Status != 200 {
			t.Errorf("sort=%s: %d", s, r.Status)
		}
	}
}

func TestMdGradeBobotTumpangTindih(t *testing.T) {
	e := mdNew(t)
	// Contoh dev: C 0–25000, B 25000–35000, A ≥ 35000.
	post := func(name string, min, max any) resp {
		return e.mdWrite("POST", "/v1/master-data/weight-grades", e.manager, map[string]any{"name": name, "min_weight_g": min, "max_weight_g": max})
	}
	r := post("Tabrakan", 30000, 40000)
	if r.Status != 422 || mdFieldErrs(r)["min_weight_g"] != "out_of_range|Rentang bobot bertumpuk dengan grade Grade B." {
		t.Errorf("tumpang tindih: %d %v", r.Status, r.Body)
	}
	if r := post("Terbuka", 50000, nil); r.Status != 422 {
		t.Errorf("tanpa batas atas bertabrakan dengan Grade A: %d", r.Status)
	}
	if fe := mdFieldErrs(post("Terbalik", 100, 100)); fe["max_weight_g"] == "" {
		t.Errorf("max ≤ min: %v", fe)
	}
	rows := mdRows(t, e.do("GET", "/v1/master-data/weight-grades?q=Grade%20A", e.manager, nil, nil))
	a := rows[0].(map[string]any)
	e.mdWrite("PATCH", "/v1/master-data/weight-grades/"+a["id"].(string), e.manager, map[string]any{"version": 1, "is_active": false})
	if r := post("Terbuka", 50000, nil); r.Status != 201 {
		t.Errorf("setelah Grade A nonaktif: %d %v", r.Status, r.Body)
	}
	// Batas bersebelahan tidak bertumpuk.
	if r := post("Sela", 45000, 50000); r.Status != 201 {
		t.Errorf("batas bersebelahan: %d %v", r.Status, r.Body)
	}
}

func TestMdGudangKapasitasDanKategoriStok(t *testing.T) {
	e := mdNew(t)
	wh := e.mdPost("warehouses", map[string]any{"name": "Chiller Kap", "type": "chiller", "capacity_weight_g": 10000})
	loc := e.mdPost("storage-locations", map[string]any{"name": "Rak", "warehouse_id": wh["id"], "zone": "A", "rack": "1"})
	pt := e.mdPost("products", map[string]any{"name": "Produk Stok", "unit": "kg"})
	e.mdSQL(`INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, location_id, received_on, expires_on) VALUES ($1, $2, '99001', $3, 1, 6500, 6500, $4, current_date, current_date + 30)`,
		id.New(), DevFarmID, pt["id"], loc["id"])
	wp := "/v1/master-data/warehouses/" + wh["id"].(string)
	r := e.mdWrite("PATCH", wp, e.manager, map[string]any{"version": 1, "capacity_weight_g": 6000})
	if r.Status != 422 || mdFieldErrs(r)["capacity_weight_g"] != "too_small|Kapasitas tidak boleh di bawah stok saat ini (6,5 kg)." {
		t.Errorf("kapasitas < stok: %d %v", r.Status, r.Body)
	}
	if r := e.mdWrite("PATCH", wp, e.manager, map[string]any{"version": 1, "capacity_weight_g": 6500}); r.Status != 200 {
		t.Errorf("kapasitas = stok: %d", r.Status)
	}
	// Gudang punya lokasi; lokasi punya stok: tak dapat dihapus.
	if r := e.do("DELETE", wp, e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus gudang: %d", r.Status)
	}
	if r := e.do("DELETE", "/v1/master-data/storage-locations/"+loc["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus lokasi bertok: %d", r.Status)
	}
	if r := e.do("DELETE", "/v1/master-data/products/"+pt["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus produk bertok: %d", r.Status)
	}
	if n := len(mdRows(t, e.do("GET", "/v1/master-data/storage-locations?warehouse_id="+wh["id"].(string), e.manager, nil, nil))); n != 1 {
		t.Errorf("filter warehouse_id: %d", n)
	}
	for _, x := range mdRows(t, e.do("GET", "/v1/master-data/warehouses?type=freezer", e.manager, nil, nil)) {
		if x.(map[string]any)["type"] != "freezer" {
			t.Errorf("filter type membocorkan %v", x)
		}
	}
	// Kategori stok: jenis tak dapat diubah bila ada item.
	sc := e.mdPost("stock-categories", map[string]any{"name": "Pakan Uji", "kind": "feed"})
	e.mdSQL(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit) VALUES ($1, $2, 'ITM-MD', 'Item MD', $3, 'kg')`, id.New(), DevFarmID, sc["id"])
	r = e.mdWrite("PATCH", "/v1/master-data/stock-categories/"+sc["id"].(string), e.manager, map[string]any{"version": 1, "kind": "medicine"})
	if r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("ubah jenis kategori berisi item: %d %v", r.Status, r.Body)
	}
	if r := e.mdWrite("PATCH", "/v1/master-data/stock-categories/"+sc["id"].(string), e.manager, map[string]any{"version": 1, "name": "Pakan Uji 2"}); r.Status != 200 {
		t.Errorf("ubah nama kategori: %d", r.Status)
	}
	// Produk: satuan lama bebas (mis. 'ekor') dipetakan ke 'pcs' saat dibaca.
	legacy := id.New()
	e.mdSQL(`INSERT INTO product_types (id, farm_id, code, name, category_name, unit) VALUES ($1, $2, 'PRD-LEGACY', 'Karkas Lama', 'Karkas', 'ekor')`, legacy, DevFarmID)
	if d := mdData(t, e.do("GET", "/v1/master-data/products/"+legacy, e.manager, nil, nil)); d["unit"] != "pcs" || d["code"] != "PRD-LEGACY" {
		t.Errorf("produk lama: %v", d)
	}
}

func TestMdRujukanDanPemakaian(t *testing.T) {
	e := mdNew(t)
	// Supplier dipakai ternak/stok: usage_count + tak dapat dihapus.
	sp := e.mdPost("suppliers", map[string]any{"name": "Pemasok Pakai"})
	e.mdSQL(`INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id, supplier_id) SELECT $1, $2, 'MD-SUP', 'male', 'purchase', current_date, 20000, (SELECT id FROM pens WHERE farm_id = $2 LIMIT 1), $3`,
		id.New(), DevFarmID, sp["id"])
	d := mdData(t, e.do("GET", "/v1/master-data/suppliers/"+sp["id"].(string), e.manager, nil, nil))
	if d["usage_count"] != float64(1) {
		t.Errorf("usage_count supplier = %v", d["usage_count"])
	}
	if r := e.do("DELETE", "/v1/master-data/suppliers/"+sp["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus supplier dipakai: %d", r.Status)
	}
	// Ras dipakai ternak.
	br := e.mdPost("breeds", map[string]any{"name": "Ras Dipakai"})
	e.mdSQL(`UPDATE livestock SET breed_id = $1 WHERE farm_id = $2 AND eartag = 'MD-SUP'`, br["id"], DevFarmID)
	if r := e.do("DELETE", "/v1/master-data/breeds/"+br["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus ras dipakai: %d", r.Status)
	}
	// Kandang contoh (seed) berisi blok: tak dapat dihapus; kategori tugas berisi template.
	pens := mdRows(t, e.do("GET", "/v1/master-data/pens", e.manager, nil, nil))
	if len(pens) == 0 || pens[0].(map[string]any)["usage_count"].(float64) == 0 {
		t.Errorf("kandang seed: %v", pens)
	}
	tc := e.mdPost("task-categories", map[string]any{"name": "TC Pakai"})
	e.mdPost("task-templates", map[string]any{"name": "TT Pakai", "category_id": tc["id"]})
	if r := e.do("DELETE", "/v1/master-data/task-categories/"+tc["id"].(string), e.manager, nil, nil); r.Status != 409 || errCode(r) != "in_use" {
		t.Errorf("hapus kategori tugas dipakai: %d", r.Status)
	}
	// Filter category_id pada template.
	if n := len(mdRows(t, e.do("GET", "/v1/master-data/task-templates?category_id="+tc["id"].(string), e.manager, nil, nil))); n != 1 {
		t.Errorf("filter category_id: %d", n)
	}
	// Rujukan ke item stok farm lain ditolak (not_found).
	other := id.New()
	e.mdSQL(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm MD', 'MD')`, other)
	sc := id.New()
	e.mdSQL(`INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1, $2, 'K', 'feed')`, sc, other)
	si := id.New()
	e.mdSQL(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit) VALUES ($1, $2, 'X-1', 'X', $3, 'kg')`, si, other, sc)
	r := e.mdWrite("POST", "/v1/master-data/medicines", e.manager, map[string]any{"name": "Obat X", "stock_item_id": si})
	if r.Status != 422 || mdFieldErrs(r)["stock_item_id"] != "not_found|Item Stok tidak ditemukan." {
		t.Errorf("rujukan lintas farm: %d %v", r.Status, r.Body)
	}
	// Lookup baca-saja (modul umum) tetap bekerja di atas tabel yang sama untuk dataset lama (breeds).
}

// Semua rute master data terdaftar (6) dan bukan stub 501.
func TestMdRuteTerdaftar(t *testing.T) {
	e := mdNew(t)
	n := 0
	for _, rt := range designedRoutes {
		if strings.HasPrefix(rt.Handler, "masterdata.") {
			n++
			if !e.app.Router.Implemented(rt) {
				t.Errorf("%s %s masih stub", rt.Method, rt.Path)
			}
		}
	}
	if n != 6 {
		t.Errorf("rute masterdata di desain = %d, want 6", n)
	}
}

// Master kesehatan baru: Penyebab Kematian & Jenis Kegiatan Kesehatan muncul di lookup; nonaktif → hilang dari pilihan.
func TestMdKesehatanLookup(t *testing.T) {
	e := mdNew(t)
	labels := func(path, token string) []string {
		t.Helper()
		r := e.do("GET", path, token, nil, nil)
		if r.Status != 200 {
			t.Fatalf("GET %s: %d %v", path, r.Status, r.Body)
		}
		var out []string
		for _, x := range mdRows(t, r) {
			out = append(out, x.(map[string]any)["label"].(string))
		}
		return out
	}
	has := func(xs []string, s string) bool {
		for _, x := range xs {
			if x == s {
				return true
			}
		}
		return false
	}
	mc := e.mdPost("mortality-causes", map[string]any{"name": "Kembung Uji"})
	if !strings.HasPrefix(mc["code"].(string), "PKM-") {
		t.Errorf("kode penyebab: %v", mc["code"])
	}
	// ABK pelapor kematian juga butuh saran penyebab.
	if got := labels("/v1/lookups/mortality-causes?q=kembung", e.abk); !has(got, "Kembung Uji") {
		t.Errorf("lookup penyebab (abk): %v", got)
	}
	tt := e.mdPost("treatment-types", map[string]any{"name": "Cukur Uji", "sort_order": 99})
	if !strings.HasPrefix(tt["code"].(string), "KKS-") {
		t.Errorf("kode jenis kegiatan: %v", tt["code"])
	}
	if got := labels("/v1/lookups/treatment-types?limit=100", e.manager); !has(got, "Cukur Uji") || got[len(got)-1] != "Cukur Uji" {
		t.Errorf("lookup jenis kegiatan (urut sort_order): %v", got)
	}
	dz := e.mdPost("diseases", map[string]any{"name": "Penyakit Uji"})
	for _, x := range []struct {
		ds  string
		row map[string]any
	}{{"mortality-causes", mc}, {"treatment-types", tt}, {"diseases", dz}} {
		r := e.mdWrite("PATCH", "/v1/master-data/"+x.ds+"/"+x.row["id"].(string), e.manager, map[string]any{"is_active": false, "version": 1})
		if r.Status != 200 {
			t.Fatalf("nonaktifkan %s: %d %v", x.ds, r.Status, r.Body)
		}
	}
	if got := labels("/v1/lookups/mortality-causes", e.manager); has(got, "Kembung Uji") {
		t.Errorf("penyebab nonaktif masih muncul: %v", got)
	}
	if got := labels("/v1/lookups/treatment-types?limit=100", e.manager); has(got, "Cukur Uji") {
		t.Errorf("jenis kegiatan nonaktif masih muncul: %v", got)
	}
	if got := labels("/v1/lookups/health-complaints?limit=100", e.manager); has(got, "Penyakit Uji") {
		t.Errorf("penyakit nonaktif masih muncul: %v", got)
	}
}
