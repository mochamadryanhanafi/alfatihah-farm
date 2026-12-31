package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/httpx"
)

// kh membungkus harness dengan pembantu khusus uji modul Kandang.
type kh struct {
	*harness
	mem   *kandangMemory
	keys  atomic.Int64
	today string
	tok   map[string]string
}

func newKH(t *testing.T) *kh {
	t.Helper()
	h := newHarness(t)
	v, _ := kandangFakes.Load(h.app.DB)
	return &kh{harness: h, mem: v.(*kandangMemory), today: httpx.FormatDate(time.Now().In(httpx.Jakarta)), tok: map[string]string{}}
}

// as mengembalikan token peran (login sekali per peran).
func (k *kh) as(role string) string {
	if t, ok := k.tok[role]; ok {
		return t
	}
	k.tok[role] = k.login(role + "@afms.test")
	return k.tok[role]
}

func (k *kh) get(role, path string) resp { return k.do("GET", path, k.as(role), nil, nil) }

func (k *kh) post(role, path string, body any) resp {
	return k.do("POST", path, k.as(role), body, map[string]string{"Idempotency-Key": fmt.Sprintf("k-%d", k.keys.Add(1))})
}

func (k *kh) patch(role, path string, body any) resp {
	return k.do("PATCH", path, k.as(role), body, nil)
}

// dig menelusuri JSON: kunci string untuk objek, int untuk larik.
func dig(v any, path ...any) any {
	for _, p := range path {
		switch x := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				return nil
			}
			v = m[x]
		case int:
			a, ok := v.([]any)
			if !ok || x >= len(a) {
				return nil
			}
			v = a[x]
		}
	}
	return v
}

func (k *kh) mustStatus(r resp, want int) {
	k.t.Helper()
	if r.Status != want {
		k.t.Fatalf("status mau %d, dapat %d: %v", want, r.Status, r.Body)
	}
}

func (k *kh) mustErr(r resp, status int, code string) {
	k.t.Helper()
	if r.Status != status || errCode(r) != code {
		k.t.Fatalf("mau %d %s, dapat %d %s: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

// fieldMsgs mengumpulkan fields[] galat menjadi peta field → pesan.
func kdFieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	if e, ok := r.Body["error"].(map[string]any); ok {
		if fs, ok := e["fields"].([]any); ok {
			for _, f := range fs {
				m := f.(map[string]any)
				out[m["field"].(string)] = m["message"].(string)
			}
		}
	}
	return out
}

func (k *kh) exec(sql string, args ...any) {
	k.t.Helper()
	if _, err := k.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		k.t.Fatalf("%s: %v", sql, err)
	}
}

func (k *kh) userID(role string) string {
	var id string
	if err := k.app.DB.Pool().QueryRow(context.Background(), `SELECT id FROM users WHERE email = $1`, role+"@afms.test").Scan(&id); err != nil {
		k.t.Fatal(err)
	}
	return id
}

// ids tetap data contoh (seed_kandang.go).
var (
	penK1, penK2, penK3   = devUUID(101), devUUID(102), devUUID(103)
	blkK1A1, blkK1A2      = devUUID(201), devUUID(202)
	blkK1B1, blkK1B2      = devUUID(203), devUUID(204)
	blkK2A1, blkK2A2      = devUUID(211), devUUID(212)
	blkK2B1, blkK2B2      = devUUID(213), devUUID(214)
	blkK3A1               = devUUID(221)
	shiftPagi, shiftSiang = devUUID(21201), devUUID(21202)
	itemKons, itemRumput  = devUUID(20101), devUUID(20102)
	itemAmpas, itemVit    = devUUID(20104), devUUID(20107)
	itemObat              = devUUID(20105)
	catPakan              = devUUID(20001)
)

var animalSeq atomic.Int64

// animals menambah n ternak aktif ke fake dan mengembalikan id-nya.
func (k *kh) animals(n int, pen, block string) []string {
	var ids []string
	for i := 0; i < n; i++ {
		seq := int(animalSeq.Add(1))
		w := int64(30000 + seq*100)
		a := kandang.Animal{ID: devUUID(900000 + seq), Eartag: fmt.Sprintf("DMB-%04d", seq), Sex: "male", Breed: "Garut", Active: true,
			PenID: pen, BlockID: block, WeightG: &w}
		k.mem.Livestock.Add(a)
		ids = append(ids, a.ID)
	}
	return ids
}

func TestKandangRuteTerdaftar(t *testing.T) {
	k := newKH(t)
	want := []string{
		"GET /v1/pens", "GET /v1/pens/{id}", "GET /v1/blocks", "GET /v1/blocks/{id}",
		"GET /v1/transfers", "GET /v1/transfers/candidates", "POST /v1/transfers", "GET /v1/transfers/{id}",
		"GET /v1/handovers", "POST /v1/handovers", "GET /v1/handovers/{id}",
		"GET /v1/stock-items", "POST /v1/stock-items", "GET /v1/stock-items/{id}", "PATCH /v1/stock-items/{id}",
		"GET /v1/stock-items/{id}/daily", "GET /v1/stock-items/{id}/movements", "POST /v1/stock-items/{id}/adjustments",
		"POST /v1/stock-items/{id}/usages", "POST /v1/stock-items/{id}/delete-movement",
		"GET /v1/stock-purchases", "POST /v1/stock-purchases", "POST /v1/stock-purchases/{id}/mark-paid", "POST /v1/stock-purchases/{id}/delete",
		"GET /v1/feedings", "GET /v1/feedings/form", "POST /v1/feedings", "GET /v1/feedings/{id}", "POST /v1/feedings/{id}/remove-item",
		"GET /v1/lookups/pens", "GET /v1/lookups/blocks", "GET /v1/lookups/stock-items", "GET /v1/lookups/stock-categories",
		"GET /v1/lookups/suppliers", "GET /v1/lookups/shifts",
	}
	if len(want) != 35 {
		t.Fatalf("daftar uji harus 35 rute, ada %d", len(want))
	}
	impl := map[string]bool{}
	for _, rt := range k.app.Router.Routes() {
		if k.app.Router.Implemented(rt) {
			impl[rt.Key()] = true
		}
	}
	for _, w := range want {
		if !impl[w] {
			t.Errorf("rute %s belum punya handler nyata", w)
		}
	}
	// Setiap rute 03-kandang-stok.md ada di designedRoutes (tidak diketik ulang).
	designed := map[string]bool{}
	for _, rt := range designedRoutes {
		designed[rt.Key()] = true
	}
	for _, w := range want {
		if !designed[w] {
			t.Errorf("rute %s tidak ada di desain", w)
		}
	}
}

func TestKandangSeedIdempoten(t *testing.T) {
	k := newKH(t)
	if err := seedKandang(context.Background(), k.app.DB); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := k.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM blocks`).Scan(&n); err != nil || n != 12 {
		t.Fatalf("blok mau 12, dapat %d (%v)", n, err)
	}
}

func TestKandangPenBlokDanPeran(t *testing.T) {
	k := newKH(t)
	k.animals(5, penK1, blkK1A1)
	k.animals(2, penK1, "") // tanpa blok
	k.animals(12, penK2, blkK2A1)

	r := k.get("manager", "/v1/pens")
	k.mustStatus(r, 200)
	sum := r.Body["summary"].(map[string]any)
	if dig(r.Body, "page", "total").(float64) != 3 || sum["capacity"].(float64) != 128 || sum["population"].(float64) != 19 ||
		sum["empty_block_count"].(float64) != 10 || sum["utilization_warning_pct"].(float64) != 95 || sum["utilization_pct"].(float64) != 14.8 {
		t.Fatalf("daftar kandang tidak sesuai: %v", r.Body)
	}
	if dig(r.Body, "data", 0, "name") != "Kandang 1" || dig(r.Body, "data", 0, "population").(float64) != 7 || dig(r.Body, "data", 0, "blocks") != nil {
		t.Fatalf("butir kandang 1: %v", dig(r.Body, "data", 0))
	}
	if acts := dig(r.Body, "data", 0, "allowed_actions").([]any); len(acts) != 1 || acts[0] != "create_handover" {
		t.Fatalf("allowed_actions manager: %v", acts)
	}
	// pencarian: summary tetap seluruh farm.
	r = k.get("abk", "/v1/pens?q=Kandang%202")
	k.mustStatus(r, 200)
	if dig(r.Body, "page", "total").(float64) != 1 || r.Body["summary"].(map[string]any)["pen_count"].(float64) != 3 {
		t.Fatalf("pencarian: %v", r.Body)
	}
	// finance tidak punya farm.view.
	k.mustErr(k.get("finance", "/v1/pens"), 403, "forbidden")

	r = k.get("manager", "/v1/pens/"+penK2)
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "farm_name") != "Farm Contoh" || len(dig(r.Body, "data", "blocks").([]any)) != 4 ||
		dig(r.Body, "data", "blocks", 0, "fill_state") != "full" || dig(r.Body, "data", "blocks", 0, "code") != "K2-A1" ||
		dig(r.Body, "data", "blocks", 1, "fill_state") != "empty" {
		t.Fatalf("detail kandang 2: %v", r.Body)
	}
	if dig(k.get("manager", "/v1/pens/"+penK1).Body, "data", "unassigned_count").(float64) != 2 {
		t.Fatal("unassigned_count mau 2")
	}
	// Kandang tanpa blok: `blocks` tetap dikirim sebagai daftar kosong (kontrak 03 §3), bukan dihilangkan.
	k.exec(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang Kosong', 'KZ')`, devUUID(5004), DevFarmID)
	r = k.get("manager", "/v1/pens/"+devUUID(5004))
	k.mustStatus(r, 200)
	if bs, ok := dig(r.Body, "data", "blocks").([]any); !ok || len(bs) != 0 {
		t.Fatalf("kandang tanpa blok: blocks = %v", dig(r.Body, "data", "blocks"))
	}
	k.mustErr(k.get("manager", "/v1/pens/"+devUUID(777)), 404, "not_found")
	k.mustErr(k.get("manager", "/v1/pens/bukan-uuid"), 404, "not_found")

	// Lingkup farm: kandang farm lain → 404.
	other := devUUID(5001)
	k.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'L')`, other)
	k.exec(`INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang X', 'X1')`, devUUID(5002), other)
	k.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'A1', 'X1-A1', 5)`, devUUID(5003), other, devUUID(5002))
	k.mustErr(k.get("manager", "/v1/pens/"+devUUID(5002)), 404, "not_found")
	k.mustErr(k.get("manager", "/v1/blocks/"+devUUID(5003)), 404, "not_found")

	// Blok.
	r = k.get("abk", "/v1/blocks?is_empty=true")
	k.mustStatus(r, 200)
	if dig(r.Body, "page", "total").(float64) != 10 || r.Body["summary"].(map[string]any)["block_count"].(float64) != 12 {
		t.Fatalf("blok kosong: %v", r.Body)
	}
	r = k.get("abk", "/v1/blocks?code=K1-A1")
	if dig(r.Body, "page", "total").(float64) != 1 || dig(r.Body, "data", 0, "population").(float64) != 5 || dig(r.Body, "data", 0, "remaining").(float64) != 7 {
		t.Fatalf("by code: %v", r.Body)
	}
	if dig(k.get("abk", "/v1/blocks?code=K9-Z9").Body, "page", "total").(float64) != 0 {
		t.Fatal("kode tak dikenal mau kosong")
	}
	k.mustStatus(k.get("abk", "/v1/blocks?is_empty=maybe"), 400)
	k.mustStatus(k.get("abk", "/v1/blocks?pen_id=xx"), 400)
	r = k.get("manager", "/v1/blocks/"+blkK1A1)
	k.mustStatus(r, 200)
	if dig(r.Body, "data", "qr_payload") != "K1-A1" || dig(r.Body, "data", "weighed_count").(float64) != 5 ||
		len(dig(r.Body, "data", "livestock_preview").([]any)) != 5 || dig(r.Body, "data", "male_count").(float64) != 5 {
		t.Fatalf("detail blok: %v", r.Body)
	}
	acts := dig(r.Body, "data", "allowed_actions").([]any)
	if len(acts) != 2 || acts[0] != "record_health" || acts[1] != "create_handover" {
		t.Fatalf("allowed_actions blok: %v", acts)
	}
	// blok kosong
	r = k.get("manager", "/v1/blocks/"+blkK3A1)
	if dig(r.Body, "data", "population").(float64) != 0 || len(dig(r.Body, "data", "livestock_preview").([]any)) != 0 ||
		dig(r.Body, "data", "avg_weight_g") != nil || dig(r.Body, "data", "fill_state") != "empty" {
		t.Fatalf("blok kosong: %v", r.Body)
	}
	if acts := dig(r.Body, "data", "allowed_actions").([]any); len(acts) != 1 || acts[0] != "create_handover" {
		t.Fatalf("blok kosong tak boleh record_health: %v", acts)
	}
}

func TestKandangLookups(t *testing.T) {
	k := newKH(t)
	k.animals(4, penK1, blkK1A1)
	r := k.get("abk", "/v1/lookups/pens")
	k.mustStatus(r, 200)
	if dig(r.Body, "page", "total").(float64) != 3 || dig(r.Body, "data", 0, "label") != "Kandang 1" || dig(r.Body, "data", 0, "sublabel") != "K1 · 4 blok" ||
		dig(r.Body, "data", 0, "meta", "code") != "K1" {
		t.Fatalf("lookup pens: %v", r.Body)
	}
	k.mustErr(k.get("abk", "/v1/lookups/blocks"), 422, "validation_failed")
	r = k.get("abk", "/v1/lookups/blocks?pen_id="+penK1)
	if dig(r.Body, "data", 0, "sublabel") != "K1-A1" || dig(r.Body, "data", 0, "meta", "population") != nil {
		t.Fatalf("hitung buta: blok tanpa occupancy tidak boleh memuat populasi: %v", r.Body)
	}
	r = k.get("abk", "/v1/lookups/blocks?pen_id="+penK1+"&with_occupancy=true")
	if dig(r.Body, "data", 0, "sublabel") != "K1-A1 · 4/12" || dig(r.Body, "data", 0, "meta", "remaining").(float64) != 8 {
		t.Fatalf("occupancy: %v", r.Body)
	}
	r = k.get("abk", "/v1/lookups/blocks?pen_id="+penK1+"&exclude_block_id="+blkK1A1)
	if dig(r.Body, "page", "total").(float64) != 3 {
		t.Fatalf("exclude: %v", r.Body)
	}
	k.exec(`UPDATE blocks SET capacity = 4 WHERE id = $1`, blkK1A1)
	r = k.get("abk", "/v1/lookups/blocks?pen_id="+penK1+"&with_occupancy=true")
	if dig(r.Body, "data", 0, "disabled") != true {
		t.Fatalf("blok penuh harus disabled: %v", r.Body)
	}
	// stock-items: last_price (💰) hanya untuk izin uang.
	r = k.get("manager", "/v1/lookups/stock-items?is_feed=true")
	if dig(r.Body, "page", "total").(float64) != 4 || dig(r.Body, "data", 1, "label") != "Konsentrat (kg)" || dig(r.Body, "data", 1, "sublabel") != "Pakan · PKN-001" ||
		dig(r.Body, "data", 1, "meta", "last_price").(float64) != 6000 || dig(r.Body, "data", 1, "meta", "package_size_qty") != "50" {
		t.Fatalf("lookup stock-items manager: %v", r.Body)
	}
	r = k.get("abk", "/v1/lookups/stock-items?is_feed=true")
	if _, has := dig(r.Body, "data", 0, "meta").(map[string]any)["last_price"]; has {
		t.Fatalf("ABK tidak boleh menerima last_price: %v", r.Body)
	}
	r = k.get("abk", "/v1/lookups/stock-categories")
	if dig(r.Body, "page", "total").(float64) != 5 || dig(r.Body, "data", 0, "label") != "Pakan" || dig(r.Body, "data", 0, "sublabel") != nil {
		t.Fatalf("categories: %v", r.Body)
	}
	k.mustErr(k.get("abk", "/v1/lookups/suppliers"), 403, "forbidden")
	r = k.get("manager", "/v1/lookups/suppliers")
	// 2 supplier pakan (domain kandang) + 2 supplier ternak (di-seed untuk modul Ternak; suppliers dimiliki kandang).
	if dig(r.Body, "page", "total").(float64) != 4 {
		t.Fatalf("suppliers: %v", r.Body)
	}
	r = k.get("abk", "/v1/lookups/shifts")
	if dig(r.Body, "data", 0, "label") != "Pagi" || dig(r.Body, "data", 0, "sublabel") != "06.00–14.00" || dig(r.Body, "data", 2, "meta", "end_time") != "06:00" {
		t.Fatalf("shifts: %v", r.Body)
	}
	k.mustErr(k.get("finance", "/v1/lookups/shifts"), 403, "forbidden") // finance tanpa handover.view
}

var _ = strings.Contains
var _ sync.Mutex

var ctxBG = context.Background()

// mut mengubah ternak di fake.
func (k *kh) mut(id string, f func(*kandang.Animal)) {
	a := k.mem.Livestock.Get(id)
	f(&a)
	k.mem.Livestock.Add(a)
}
