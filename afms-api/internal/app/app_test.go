package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
	"context"
)

const testPassword = "sandi-uji-lokal"

type harness struct {
	t   *testing.T
	app *App
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	d := testdb.New(t) // PostgreSQL sementara yang sudah bermigrasi; dilewati bila AFMS_TEST_DATABASE_URL kosong
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, app: a}
}

type resp struct {
	Status int
	Header http.Header
	Body   map[string]any
}

func (h *harness) do(method, path, token string, body any, headers map[string]string) resp {
	h.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			h.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Farm-Id", DevFarmID)
	}
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.app.Router.ServeHTTP(rec, req)
	out := resp{Status: rec.Code, Header: rec.Header()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out.Body); err != nil {
			h.t.Fatalf("respons bukan JSON: %v: %s", err, rec.Body.String())
		}
	}
	return out
}

func (h *harness) login(email string) string {
	h.t.Helper()
	r := h.do("POST", "/v1/auth/login", "", map[string]string{"email": email, "password": testPassword}, nil)
	if r.Status != 200 {
		h.t.Fatalf("login %s: status %d %v", email, r.Status, r.Body)
	}
	return r.Body["data"].(map[string]any)["access_token"].(string)
}

func errCode(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func TestLoginGalat(t *testing.T) {
	h := newHarness(t)
	r := h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": "salah"}, nil)
	if r.Status != 401 || errCode(r) != "invalid_credentials" {
		t.Fatalf("mau 401 invalid_credentials, dapat %d %s", r.Status, errCode(r))
	}
	// Percobaan gagal ke-6 dalam satu menit → 429 + Retry-After.
	for i := 0; i < 4; i++ {
		h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": "salah"}, nil)
	}
	r = h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": "salah"}, nil)
	if r.Status != 429 || r.Header.Get("Retry-After") == "" {
		t.Fatalf("mau 429 + Retry-After, dapat %d %q", r.Status, r.Header.Get("Retry-After"))
	}
}

func TestRefreshRotasiDanToleransi(t *testing.T) {
	h := newHarness(t)
	r := h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": testPassword}, nil)
	old := r.Body["data"].(map[string]any)["refresh_token"].(string)

	r = h.do("POST", "/v1/auth/refresh", "", map[string]string{"refresh_token": old}, nil)
	if r.Status != 200 {
		t.Fatalf("refresh: %d %v", r.Status, r.Body)
	}
	newAccess := r.Body["data"].(map[string]any)["access_token"].(string)

	// Token refresh lama dipakai lagi segera (mis. dua permintaan paralel dari Worker web):
	// dalam masa toleransi (identity.RefreshGrace) diterima, sesi tidak dicabut.
	// Pencabutan di luar masa toleransi diuji di internal/modules/identity (jam terkendali).
	r = h.do("POST", "/v1/auth/refresh", "", map[string]string{"refresh_token": old}, nil)
	if r.Status != 200 {
		t.Fatalf("pemakaian ulang dalam toleransi mau 200, dapat %d %v", r.Status, r.Body)
	}
	r = h.do("GET", "/v1/me", newAccess, nil, nil)
	if r.Status != 200 {
		t.Fatalf("sesi tidak boleh tercabut dalam toleransi, dapat %d", r.Status)
	}
}

func TestBiayaAlurUtama(t *testing.T) {
	h := newHarness(t)
	tok := h.login("finance@afms.test")
	body := map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 250000, "description": "Beli sekop"}
	key := map[string]string{"Idempotency-Key": "k-1"}

	r := h.do("POST", "/v1/expenses", tok, body, key)
	if r.Status != 201 {
		t.Fatalf("buat biaya: %d %v", r.Status, r.Body)
	}
	data := r.Body["data"].(map[string]any)
	if data["number"] != "BIAYA-2026-11-0001" || data["source"] != "manual" || data["status"] != "posted" {
		t.Fatalf("isi tidak sesuai: %v", data)
	}
	if acts := data["allowed_actions"].([]any); len(acts) != 2 || acts[0] != "edit" || acts[1] != "void" { // + void (finance.void; kontrak 07 §6.15)
		t.Fatalf("allowed_actions mau [edit void], dapat %v", acts)
	}
	id := data["id"].(string)

	// Kirim ulang dengan kunci sama → respons sama, tanpa dokumen ganda.
	r2 := h.do("POST", "/v1/expenses", tok, body, key)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || r2.Body["data"].(map[string]any)["id"] != id {
		t.Fatalf("pemutaran ulang idempoten gagal: %d %v", r2.Status, r2.Header)
	}
	// Kunci sama, body berbeda → 422.
	body2 := map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 999}
	if r := h.do("POST", "/v1/expenses", tok, body2, key); r.Status != 422 {
		t.Fatalf("kunci dipakai ulang mau 422, dapat %d", r.Status)
	}

	l := h.do("GET", "/v1/expenses?period=all", tok, nil, nil)
	sum := l.Body["summary"].(map[string]any)
	if l.Status != 200 || l.Body["page"].(map[string]any)["total"].(float64) != 1 || sum["total_amount"].(float64) != 250000 ||
		sum["row_count"].(float64) != 1 || sum["groups"].([]any)[0].(map[string]any)["group"] != "operational" {
		t.Fatalf("daftar tidak sesuai: %v", l.Body)
	}

	// Ubah dengan versi basi → 409 stale_version.
	// PATCH parsial: hanya field yang dikirim yang berubah.
	upd := map[string]any{"amount": 300000, "version": 7}
	if r := h.do("PATCH", "/v1/expenses/"+id, tok, upd, nil); r.Status != 409 || errCode(r) != "stale_version" {
		t.Fatalf("mau 409 stale_version, dapat %d %s", r.Status, errCode(r))
	}
	upd["version"] = 1
	if r := h.do("PATCH", "/v1/expenses/"+id, tok, upd, nil); r.Status != 200 || r.Body["data"].(map[string]any)["version"].(float64) != 2 ||
		r.Body["data"].(map[string]any)["amount"].(float64) != 300000 || r.Body["data"].(map[string]any)["description"] != "Beli sekop" {
		t.Fatalf("ubah gagal: %d %v", r.Status, r.Body)
	}
}

func TestBiayaValidasiDanGalatBisnis(t *testing.T) {
	h := newHarness(t)
	tok := h.login("finance@afms.test")
	post := func(k string, body map[string]any) resp {
		return h.do("POST", "/v1/expenses", tok, body, map[string]string{"Idempotency-Key": k})
	}

	// Semua galat field sekaligus, dengan kalimat layar AFMS-602.
	r := post("v-1", map[string]any{"date": "2026-11-13", "amount": 0})
	if r.Status != 422 || errCode(r) != "validation_failed" {
		t.Fatalf("mau 422 validation_failed, dapat %d %s", r.Status, errCode(r))
	}
	msgs := map[string]string{}
	for _, f := range r.Body["error"].(map[string]any)["fields"].([]any) {
		m := f.(map[string]any)
		msgs[m["field"].(string)] = m["message"].(string)
	}
	if msgs["category_id"] != "Kategori biaya wajib dipilih." || msgs["amount"] != "Nominal wajib diisi dan lebih dari 0." {
		t.Fatalf("pesan galat tidak sesuai: %v", msgs)
	}

	// Periode ditutup.
	if _, err := h.app.DB.Pool().Exec(context.Background(), `INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, 2026, 10, 'closed', now())`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	r = post("v-2", map[string]any{"date": "2026-10-20", "category_id": DevCategoryOperational, "amount": 1000})
	want := "Periode Oktober 2026 sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi."
	if r.Status != 422 || errCode(r) != "period_closed" || r.Body["error"].(map[string]any)["message"] != want {
		t.Fatalf("periode tutup: %d %v", r.Status, r.Body)
	}

	// Eartag tidak dikenal.
	r = post("v-3", map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 1000, "eartag": "DMB-9999"})
	if r.Status != 422 || errCode(r) != "reference_not_found" ||
		r.Body["error"].(map[string]any)["message"] != `Ternak dengan eartag "DMB-9999" tidak ditemukan.` {
		t.Fatalf("eartag: %d %v", r.Status, r.Body)
	}

	// Eartag dikenal → kandang (dan mitra) terisi otomatis dari ternak; nilai kiriman klien tidak ditimpa.
	if _, err := h.app.DB.Pool().Exec(context.Background(), `UPDATE livestock SET partner_id = $1 WHERE farm_id = $2 AND eartag = 'DMB-0090'`, "01930000-0000-7000-8000-000000004001", DevFarmID); err != nil {
		t.Fatal(err)
	}
	r = post("v-3b", map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 2000, "eartag": "dmb-0090"})
	alloc, _ := r.Body["data"].(map[string]any)["allocation"].(map[string]any)
	if r.Status != 201 || alloc["pen"].(map[string]any)["id"] != "01930000-0000-7000-8000-000000000101" || alloc["pen"].(map[string]any)["name"] != "Kandang 1" ||
		alloc["partner"].(map[string]any)["name"] != "Pak Yusuf" || alloc["livestock"].(map[string]any)["eartag"] != "DMB-0090" {
		t.Fatalf("eartag dikenal: %d %v", r.Status, r.Body)
	}
	r = post("v-3c", map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 3000, "eartag": "DMB-0090", "pen_id": "01930000-0000-7000-8000-000000000102"})
	alloc, _ = r.Body["data"].(map[string]any)["allocation"].(map[string]any)
	if r.Status != 201 || alloc["pen"].(map[string]any)["name"] != "Kandang 2" {
		t.Fatalf("kandang kiriman klien tidak boleh ditimpa: %d %v", r.Status, r.Body)
	}
	// Rujukan lain: tidak ada / bukan milik farm → 422 reference_not_found per field.
	for field, val := range map[string]string{"supplier_id": "01930000-0000-7000-8000-00000000dead", "pen_id": "01930000-0000-7000-8000-00000000dead",
		"partner_id": "01930000-0000-7000-8000-00000000dead", "product_id": "01930000-0000-7000-8000-00000000dead"} {
		if r := post("v-3d-"+field, map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 1000, field: val}); r.Status != 422 {
			t.Fatalf("%s tak ada mau 422, dapat %d %v", field, r.Status, r.Body)
		}
	}
	// Rujukan nyata dikenali: supplier, kandang, mitra.
	r = post("v-3e", map[string]any{"date": "2026-11-13", "category_id": DevCategoryOperational, "amount": 4000, "supplier_id": "01930000-0000-7000-8000-000000003001",
		"pen_id": "01930000-0000-7000-8000-000000000101", "partner_id": "01930000-0000-7000-8000-000000004002"})
	if r.Status != 201 || r.Body["data"].(map[string]any)["supplier"].(map[string]any)["name"] != "CV Sumber Ternak Makmur" {
		t.Fatalf("rujukan nyata: %d %v", r.Status, r.Body)
	}
	// Pencarian menurut eartag.
	if l := h.do("GET", "/v1/expenses?period=all&q=dmb-0090", tok, nil, nil); l.Status != 200 || l.Body["page"].(map[string]any)["total"].(float64) != 2 {
		t.Fatalf("cari eartag: %d %v", l.Status, l.Body)
	}

	// Field tak dikenal → 400; tanpa Idempotency-Key → 400.
	if r := post("v-4", map[string]any{"nominal": 1}); r.Status != 400 {
		t.Fatalf("field tak dikenal mau 400, dapat %d", r.Status)
	}
	if r := h.do("POST", "/v1/expenses", tok, map[string]any{}, nil); r.Status != 400 {
		t.Fatalf("tanpa Idempotency-Key mau 400, dapat %d", r.Status)
	}
}

func TestOtorisasi(t *testing.T) {
	h := newHarness(t)
	abk := h.login("abk@afms.test")
	manager := h.login("manager@afms.test")

	// ABK dan Farm Manager tidak punya finance.view → 403, tanpa isi apa pun.
	for name, tok := range map[string]string{"abk": abk, "manager": manager} {
		if r := h.do("GET", "/v1/expenses", tok, nil, nil); r.Status != 403 || errCode(r) != "forbidden" {
			t.Fatalf("%s: mau 403 forbidden, dapat %d %s", name, r.Status, errCode(r))
		}
	}
	// Tanpa token → 401; farm lain → 403 farm_forbidden; tanpa X-Farm-Id → 400.
	if r := h.do("GET", "/v1/expenses", "", nil, nil); r.Status != 401 {
		t.Fatalf("tanpa token mau 401, dapat %d", r.Status)
	}
	other := map[string]string{"X-Farm-Id": "01930000-0000-7000-8000-00000000ffff"}
	if r := h.do("GET", "/v1/expenses", h.login("finance@afms.test"), nil, other); r.Status != 403 || errCode(r) != "farm_forbidden" {
		t.Fatalf("farm lain mau 403 farm_forbidden, dapat %d %s", r.Status, errCode(r))
	}
	if r := h.do("GET", "/v1/expenses", abk, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 400 {
		t.Fatalf("tanpa X-Farm-Id mau 400, dapat %d", r.Status)
	}
	// /v1/me tidak berlingkup farm.
	if r := h.do("GET", "/v1/me", abk, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 200 {
		t.Fatalf("/v1/me mau 200, dapat %d", r.Status)
	}
	if r := h.do("GET", "/v1/tidak-ada", abk, nil, nil); r.Status != 404 {
		t.Fatalf("rute tak dikenal mau 404, dapat %d", r.Status)
	}
}

// Setiap endpoint pada desain harus terdaftar tanpa benturan pola, dan yang belum
// diimplementasikan tetap menegakkan autentikasi sebelum membalas 501.
func TestSemuaRuteDesainTerdaftar(t *testing.T) {
	h := newHarness(t)
	if h.app.Designed < len(designedRoutes) {
		t.Fatalf("rute terdaftar %d < desain %d", h.app.Designed, len(designedRoutes))
	}
	for _, rt := range h.app.Router.Routes() {
		if h.app.Router.Implemented(rt) || rt.Permission == "publik" {
			continue
		}
		req := httptest.NewRequest(rt.Method, rt.Path, nil)
		rec := httptest.NewRecorder()
		h.app.Router.ServeHTTP(rec, req)
		if rec.Code != 401 {
			t.Errorf("%s tanpa token mau 401, dapat %d", rt.Key(), rec.Code)
		}
	}
}

// Akun contoh super admin harus benar-benar punya izin penuh (dulu kunci peran salah ketik → tanpa izin).
func TestSuperAdminContohPunyaIzinPenuh(t *testing.T) {
	h := newHarness(t)
	tok := h.login("superadmin@afms.test")
	r := h.do("GET", "/v1/me", tok, nil, map[string]string{"X-Farm-Id": ""})
	if r.Status != 200 {
		t.Fatalf("/v1/me: %d %v", r.Status, r.Body)
	}
	farms := r.Body["data"].(map[string]any)["farms"].([]any)
	f := farms[0].(map[string]any)
	perms := f["permissions"].([]any)
	if len(perms) != 1 || perms[0] != "*" || f["role_label"] != "Super Admin" {
		t.Fatalf("super admin mau izin [*] dan label Super Admin, dapat %v / %v", perms, f["role_label"])
	}
}
