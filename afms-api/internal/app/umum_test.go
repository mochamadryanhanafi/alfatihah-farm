package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
	"afms-api/internal/testdb"
)

// newUmumHarness: seperti newHarness, tetapi direktori unggahan terisolasi per uji.
func newUmumHarness(t *testing.T, env map[string]string) *harness {
	t.Helper()
	t.Setenv("AFMS_UPLOAD_DIR", t.TempDir())
	t.Setenv("AFMS_WEB_URL", "https://web.afms.test")
	for k, v := range env {
		t.Setenv(k, v)
	}
	d := testdb.New(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, app: a}
}

// addAccount membuat peran + akun + keanggotaan di DevFarmID (sandi = testPassword).
func (h *harness) umumAddAccount(email, roleCode string, canWeb bool, perms ...string) {
	h.t.Helper()
	ctx := context.Background()
	pool := h.app.DB.Pool()
	var roleID string
	if err := pool.QueryRow(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, $3)
		ON CONFLICT (code) DO UPDATE SET can_manage_on_web = EXCLUDED.can_manage_on_web RETURNING id`, id.New(), roleCode, canWeb).Scan(&roleID); err != nil {
		h.t.Fatal(err)
	}
	for _, p := range perms {
		if _, err := pool.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2) ON CONFLICT DO NOTHING`, roleID, p); err != nil {
			h.t.Fatal(err)
		}
	}
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		h.t.Fatal(err)
	}
	uid := id.New()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, email, email, hash); err != nil {
		h.t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) umumRaw(method, path, token string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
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
	return rec
}

func umumData(r resp) map[string]any { d, _ := r.Body["data"].(map[string]any); return d }

func umumFields(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["code"].(string) + "|" + m["message"].(string)
	}
	return out
}

func umumStrs(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

// --- pendaftaran rute ------------------------------------------------------------------------------

func TestUmumRuteTerdaftar(t *testing.T) {
	h := newUmumHarness(t, nil)
	mine := map[string]bool{"account.": true, "meta.": true, "menu.": true, "notification.": true, "upload.": true}
	// Dulu ditunda ke gelombang 2; kini dimiliki modul home dan dokumen dan harus sudah nyata.
	nowReal := map[string]bool{"home.GetDashboard": true, "search.Global": true, "scan.ResolveBlock": true, "document.Get": true, "lookup.List": true}
	implemented := 0
	for _, rt := range designedRoutes {
		prefix := rt.Handler[:strings.Index(rt.Handler, ".")+1]
		route := rt
		switch {
		case mine[prefix]:
			implemented++
			if !h.app.Router.Implemented(route) {
				t.Errorf("%s %s (%s) belum punya handler nyata", rt.Method, rt.Path, rt.Handler)
			}
		case nowReal[rt.Handler]:
			if !h.app.Router.Implemented(route) {
				t.Errorf("%s %s seharusnya sudah nyata (gelombang 2)", rt.Method, rt.Path)
			}
		}
	}
	if implemented != 10 {
		t.Fatalf("endpoint umum yang diimplementasikan mau 10, dapat %d", implemented)
	}
	tok := h.login("manager@afms.test")
	if r := h.do("GET", "/v1/search?q=ab", tok, nil, nil); r.Status == 501 {
		t.Fatalf("search masih stub: %d", r.Status)
	}
}

// --- profil -------------------------------------------------------------------------------------------

func TestUmumUbahProfil(t *testing.T) {
	h := newUmumHarness(t, nil)
	tok := h.login("manager@afms.test")
	me := umumData(h.do("GET", "/v1/me", tok, nil, nil))
	v := int(me["version"].(float64))

	// 400: email bukan field yang diterima (decoder ketat)
	if r := h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "email": "x@y.test"}, nil); r.Status != 400 || errCode(r) != "bad_request" {
		t.Fatalf("email mau 400, dapat %d %s", r.Status, errCode(r))
	}
	// 422: semua galat sekaligus
	r := h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "name": "   ", "phone": "12ab", "language": "fr"}, nil)
	f := umumFields(r)
	if r.Status != 422 || f["name"] != "required|Nama wajib diisi." || f["phone"] != "invalid|Nomor telepon tidak valid." || f["language"] != "invalid|Bahasa tidak didukung." {
		t.Fatalf("422: %d %v", r.Status, f)
	}
	if f := umumFields(h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "name": strings.Repeat("a", 101)}, nil)); f["name"] != "too_long|Nama maksimal 100 karakter." {
		t.Fatalf("nama panjang: %v", f)
	}
	if f := umumFields(h.do("PATCH", "/v1/me", tok, map[string]any{"name": "Baru"}, nil)); f["version"] == "" {
		t.Fatalf("version wajib: %v", f)
	}
	if f := umumFields(h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "name": nil}, nil)); f["name"] != "required|Nama wajib diisi." {
		t.Fatalf("name null: %v", f)
	}
	// sukses: respons = Me (sama dengan GET /v1/me), version naik
	r = h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "name": "  Hadi Prasetyo, S.Pt.  ", "phone": "0812 0000 0111"}, nil)
	d := umumData(r)
	if r.Status != 200 || d["name"] != "Hadi Prasetyo, S.Pt." || d["phone"] != "0812 0000 0111" || int(d["version"].(float64)) != v+1 ||
		d["email"] != "manager@afms.test" || len(d["farms"].([]any)) != 1 {
		t.Fatalf("ubah: %d %v", r.Status, r.Body)
	}
	// persisten
	if again := umumData(h.do("GET", "/v1/me", tok, nil, nil)); again["name"] != "Hadi Prasetyo, S.Pt." {
		t.Fatalf("tidak tersimpan: %v", again)
	}
	// bahasa saja (AFMS-904)
	r = h.do("PATCH", "/v1/me", tok, map[string]any{"version": v + 1, "language": "en"}, nil)
	if d := umumData(r); r.Status != 200 || d["language"] != "en" || int(d["version"].(float64)) != v+2 || d["name"] != "Hadi Prasetyo, S.Pt." {
		t.Fatalf("bahasa: %d %v", r.Status, r.Body)
	}
	// telepon null = hapus
	r = h.do("PATCH", "/v1/me", tok, map[string]any{"version": v + 2, "phone": nil}, nil)
	if d := umumData(r); r.Status != 200 || d["phone"] != nil {
		t.Fatalf("hapus telepon: %d %v", r.Status, r.Body)
	}
	// versi basi → 409 dengan kalimat profil
	r = h.do("PATCH", "/v1/me", tok, map[string]any{"version": v, "name": "Lama"}, nil)
	if r.Status != 409 || errCode(r) != "stale_version" ||
		r.Body["error"].(map[string]any)["message"] != "Data profil sudah diubah di tempat lain. Muat ulang, lalu coba lagi." {
		t.Fatalf("stale: %d %v", r.Status, r.Body)
	}
	// hanya version: tanpa perubahan, versi cocok → 200 tanpa menaikkan; basi → 409
	if r := h.do("PATCH", "/v1/me", tok, map[string]any{"version": v + 3}, nil); r.Status != 200 || int(umumData(r)["version"].(float64)) != v+3 {
		t.Fatalf("tanpa perubahan: %d %v", r.Status, r.Body)
	}
	if r := h.do("PATCH", "/v1/me", tok, map[string]any{"version": 1}, nil); r.Status != 409 {
		t.Fatalf("tanpa perubahan + basi: %d", r.Status)
	}
	// tanpa token
	if r := h.do("PATCH", "/v1/me", "", map[string]any{"version": 1}, nil); r.Status != 401 {
		t.Fatalf("tanpa token mau 401, dapat %d", r.Status)
	}
	// ABK juga boleh mengubah profilnya sendiri
	abk := h.login("abk@afms.test")
	av := int(umumData(h.do("GET", "/v1/me", abk, nil, nil))["version"].(float64))
	if r := h.do("PATCH", "/v1/me", abk, map[string]any{"version": av, "name": "Dimas A."}, nil); r.Status != 200 {
		t.Fatalf("abk: %d %v", r.Status, r.Body)
	}
	// profil pengguna lain tidak berubah
	if m := umumData(h.do("GET", "/v1/me", h.login("finance@afms.test"), nil, nil)); m["name"] == "Dimas A." || m["name"] == "Hadi Prasetyo, S.Pt." {
		t.Fatal("profil pengguna lain ikut berubah")
	}
}

// --- password -------------------------------------------------------------------------------------------

func TestUmumGantiPassword(t *testing.T) {
	h := newUmumHarness(t, nil)
	tokA := h.login("finance@afms.test")
	tokB := h.login("finance@afms.test") // sesi lain
	n := 0
	post := func(tok string, body map[string]any) resp {
		n++
		return h.do("POST", "/v1/me/password", tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("pw-%d", n)})
	}

	// 🔁 wajib
	if r := h.do("POST", "/v1/me/password", tokA, map[string]any{"current_password": testPassword, "new_password": "sandi-baru-123"}, nil); r.Status != 400 {
		t.Fatalf("tanpa Idempotency-Key mau 400, dapat %d", r.Status)
	}
	// kosong / terlalu pendek: semua galat sekaligus
	r := post(tokA, map[string]any{"current_password": "", "new_password": "pendek"})
	f := umumFields(r)
	if r.Status != 422 || f["current_password"] != "required|Password saat ini wajib diisi." || f["new_password"] != "too_small|Password minimal 8 karakter." {
		t.Fatalf("422 kosong: %d %v", r.Status, f)
	}
	if f := umumFields(post(tokA, map[string]any{"current_password": testPassword, "new_password": strings.Repeat("a", 129)})); f["new_password"] == "" {
		t.Fatalf("terlalu panjang harus ditolak: %v", f)
	}
	// password saat ini salah
	r = post(tokA, map[string]any{"current_password": "salah-sekali", "new_password": "sandi-baru-123"})
	if f := umumFields(r); r.Status != 422 || f["current_password"] != "invalid|Password saat ini salah." || len(f) != 1 {
		t.Fatalf("salah: %d %v", r.Status, f)
	}
	// sama dengan yang lama
	r = post(tokA, map[string]any{"current_password": testPassword, "new_password": testPassword})
	if f := umumFields(r); r.Status != 422 || f["new_password"] != "invalid|Password baru harus berbeda dari password saat ini." || len(f) != 1 {
		t.Fatalf("sama: %d %v", r.Status, f)
	}
	// sukses: 204, sesi pemanggil tetap, sesi lain dicabut
	body := map[string]any{"current_password": testPassword, "new_password": "sandi-baru-123"}
	n++
	key := map[string]string{"Idempotency-Key": fmt.Sprintf("pw-%d", n)}
	r = h.do("POST", "/v1/me/password", tokA, body, key)
	if r.Status != 204 {
		t.Fatalf("sukses mau 204, dapat %d %v", r.Status, r.Body)
	}
	if r := h.do("GET", "/v1/me", tokA, nil, nil); r.Status != 200 {
		t.Fatalf("sesi pemanggil harus tetap hidup: %d", r.Status)
	}
	if r := h.do("GET", "/v1/me", tokB, nil, nil); r.Status != 401 {
		t.Fatalf("sesi lain harus dicabut: %d", r.Status)
	}
	// putar ulang idempoten: tidak mengganti lagi (current_password lama sudah tidak cocok bila dieksekusi ulang)
	r2 := h.do("POST", "/v1/me/password", tokA, body, key)
	if r2.Status != 204 || r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	// login dengan sandi baru berhasil, yang lama gagal
	if r := h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": "sandi-baru-123"}, nil); r.Status != 200 {
		t.Fatalf("login sandi baru: %d", r.Status)
	}
	if r := h.do("POST", "/v1/auth/login", "", map[string]string{"email": "finance@afms.test", "password": testPassword}, nil); r.Status != 401 {
		t.Fatalf("sandi lama harus gagal: %d", r.Status)
	}
	// audit tanpa rahasia
	var cnt int
	var txt string
	_ = h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*), coalesce(string_agg(coalesce(changes::text, ''), ''), '') FROM audit_log WHERE action = 'account.change_password'`).Scan(&cnt, &txt)
	if cnt != 1 || strings.Contains(txt, "sandi") {
		t.Fatalf("audit: %d %q", cnt, txt)
	}
}

func TestUmumGantiPasswordRateLimit(t *testing.T) {
	h := newUmumHarness(t, nil)
	tok := h.login("abk@afms.test")
	for i := 0; i < 5; i++ {
		r := h.do("POST", "/v1/me/password", tok, map[string]any{"current_password": "salah", "new_password": "sandi-baru-123"},
			map[string]string{"Idempotency-Key": fmt.Sprintf("rl-%d", i)})
		if r.Status != 422 {
			t.Fatalf("percobaan %d mau 422, dapat %d", i, r.Status)
		}
	}
	r := h.do("POST", "/v1/me/password", tok, map[string]any{"current_password": testPassword, "new_password": "sandi-baru-123"},
		map[string]string{"Idempotency-Key": "rl-6"})
	if r.Status != 429 || errCode(r) != "rate_limited" || r.Header.Get("Retry-After") == "" ||
		r.Body["error"].(map[string]any)["message"] != "Terlalu banyak percobaan. Tunggu 1 menit, lalu coba lagi." {
		t.Fatalf("mau 429: %d %v %v", r.Status, r.Body, r.Header)
	}
	// pengguna lain tidak terkena
	other := h.login("finance@afms.test")
	if r := h.do("POST", "/v1/me/password", other, map[string]any{"current_password": "salah", "new_password": "sandi-baru-123"},
		map[string]string{"Idempotency-Key": "rl-o"}); r.Status != 422 {
		t.Fatalf("pembatas harus per pengguna: %d", r.Status)
	}
}

// --- web-links -------------------------------------------------------------------------------------------

func TestUmumWebLinks(t *testing.T) {
	h := newUmumHarness(t, nil)
	h.umumAddAccount("management@afms.test", "management", true, "dashboard.view", "finance.view", "report.view", "scan.use")
	h.umumAddAccount("auditor@afms.test", "auditor", false, "dashboard.view")
	allowed := func(email string) (int, map[string]string, []any) {
		r := h.do("GET", "/v1/web-links", h.login(email), nil, nil)
		if r.Status != 200 {
			return r.Status, nil, nil
		}
		urls := map[string]string{}
		list := r.Body["data"].([]any)
		for _, x := range list {
			m := x.(map[string]any)
			u, has := m["url"].(string)
			if m["is_allowed"] == true != has {
				t.Fatalf("url harus ada tepat saat diizinkan: %v", m)
			}
			if m["is_allowed"] == true {
				urls[m["key"].(string)] = u
			}
		}
		return 200, urls, list
	}
	keys := func(m map[string]string) string {
		var out []string
		for _, k := range []string{"master_data", "users_access", "audit_trail", "import_excel", "period_close", "document_templates", "system_settings"} {
			if _, ok := m[k]; ok {
				out = append(out, k)
			}
		}
		return strings.Join(out, ",")
	}

	st, sa, list := allowed("superadmin@afms.test")
	if st != 200 || len(list) != 7 || len(sa) != 7 || sa["period_close"] != "https://web.afms.test/tutup-periode" || sa["users_access"] != "https://web.afms.test/pengguna" {
		t.Fatalf("super admin: %d %v", st, sa)
	}
	order := []string{}
	for _, x := range list {
		order = append(order, x.(map[string]any)["key"].(string))
	}
	if strings.Join(order, ",") != "master_data,users_access,audit_trail,import_excel,period_close,document_templates,system_settings" {
		t.Fatalf("urutan kartu: %v", order)
	}
	if _, m, _ := allowed("manager@afms.test"); keys(m) != "master_data,import_excel" || m["master_data"] != "https://web.afms.test/master" {
		t.Fatalf("manager: %v", m)
	}
	if _, m, _ := allowed("finance@afms.test"); keys(m) != "period_close" {
		t.Fatalf("finance: %v", m)
	}
	if _, m, _ := allowed("management@afms.test"); keys(m) != "audit_trail" {
		t.Fatalf("management: %v", m)
	}
	// ABK & auditor (can_manage_on_web = false) → 403
	for _, e := range []string{"abk@afms.test", "auditor@afms.test"} {
		if st, _, _ := allowed(e); st != 403 {
			t.Fatalf("%s mau 403, dapat %d", e, st)
		}
	}
	if r := h.do("GET", "/v1/web-links", "", nil, nil); r.Status != 401 {
		t.Fatalf("tanpa token: %d", r.Status)
	}
}

// --- meta -------------------------------------------------------------------------------------------------

func TestUmumMeta(t *testing.T) {
	h := newUmumHarness(t, map[string]string{"AFMS_SERVER_VERSION": "1.9.0", "AFMS_MIN_APP_VERSION": "1.2.0", "AFMS_ANDROID_STORE_URL": "https://play.test/afms"})
	r := h.do("GET", "/v1/meta", "", nil, map[string]string{"X-App-Version": "0.1.0", "X-App-Platform": "android"})
	d := umumData(r)
	if r.Status != 200 || d["server_version"] != "1.9.0" || d["web_url"] != "https://web.afms.test" || d["privacy_policy_url"] != "https://web.afms.test/kebijakan-privasi" {
		t.Fatalf("meta: %d %v", r.Status, r.Body)
	}
	android := d["app"].(map[string]any)["android"].(map[string]any)
	if android["min_version"] != "1.2.0" || android["latest_version"] != "1.2.0" || android["store_url"] != "https://play.test/afms" {
		t.Fatalf("android: %v", android)
	}
	if m := d["maintenance"].(map[string]any); m["is_active"] != false || m["ends_at"] != nil {
		t.Fatalf("maintenance: %v", m)
	}
	if _, has := d["admin_contact"]; has {
		t.Fatal("admin_contact tidak boleh dikirim tanpa token")
	}
	if _, err := fmt.Sscan(fmt.Sprint(d["server_time"]), new(string)); err != nil || !strings.HasSuffix(d["server_time"].(string), "+07:00") {
		t.Fatalf("server_time: %v", d["server_time"])
	}
	// Cache-Control: max-age=60 (publik)
	rec := h.umumRaw("GET", "/v1/meta", "", nil, nil)
	if rec.Header().Get("Cache-Control") != "max-age=60" {
		t.Fatalf("Cache-Control: %q", rec.Header().Get("Cache-Control"))
	}

	// token sah + X-Farm-Id → admin_contact
	tok := h.login("abk@afms.test")
	r = h.do("GET", "/v1/meta", tok, nil, nil)
	ac, _ := umumData(r)["admin_contact"].(map[string]any)
	if ac["name"] != "Admin Farm Contoh" || ac["phone"] != "0812 0000 0099" {
		t.Fatalf("admin_contact: %v", r.Body)
	}
	// token ada tapi tanpa X-Farm-Id → tanpa kontak
	if r := h.do("GET", "/v1/meta", tok, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 200 || umumData(r)["admin_contact"] != nil {
		t.Fatalf("tanpa farm: %d %v", r.Status, r.Body)
	}
	// token tidak sah DIABAIKAN (bukan 401)
	if r := h.do("GET", "/v1/meta", "token-ngawur", nil, nil); r.Status != 200 || umumData(r)["admin_contact"] != nil {
		t.Fatalf("token tidak sah: %d %v", r.Status, r.Body)
	}
	// farm yang bukan milik pengguna → tanpa kontak (tanpa membocorkan apa pun)
	if r := h.do("GET", "/v1/meta", tok, nil, map[string]string{"X-Farm-Id": id.New()}); r.Status != 200 || umumData(r)["admin_contact"] != nil {
		t.Fatalf("farm asing: %d %v", r.Status, r.Body)
	}
	// farm tanpa kontak → admin_contact dihilangkan
	if _, err := h.app.DB.Pool().Exec(context.Background(), `DELETE FROM farm_admin_contacts`); err != nil {
		t.Fatal(err)
	}
	if r := h.do("GET", "/v1/meta", tok, nil, nil); r.Status != 200 || umumData(r)["admin_contact"] != nil {
		t.Fatalf("tanpa kontak: %d %v", r.Status, r.Body)
	}
}

func TestUmumMetaPemeliharaan(t *testing.T) {
	h := newUmumHarness(t, map[string]string{"AFMS_MAINTENANCE": "true", "AFMS_MAINTENANCE_ENDS_AT": "2026-11-26T15:00:00+07:00"})
	r := h.do("GET", "/v1/meta", "", nil, nil)
	m := umumData(r)["maintenance"].(map[string]any)
	if r.Status != 200 || m["is_active"] != true || m["ends_at"] != "2026-11-26T15:00:00+07:00" {
		t.Fatalf("pemeliharaan: %d %v", r.Status, r.Body)
	}
}

// --- menu -------------------------------------------------------------------------------------------------

func TestUmumMenuPerPeran(t *testing.T) {
	h := newUmumHarness(t, nil)
	mgmt := []string{"dashboard.view", "livestock.view", "weighing.view", "health.view", "mortality.view", "farm.view", "transfer.view", "handover.view",
		"feed.view", "exit.view", "employee.view", "task.view", "performance.view", "payroll.view", "slaughter.view", "carcass.view", "inventory.view",
		"customer.view", "sales.view", "invoice.view", "payment.view", "shipment.view", "partner.view", "finance.view", "report.view", "scan.use", "audit.view"}
	h.umumAddAccount("management@afms.test", "management", true, mgmt...)
	h.umumAddAccount("cold@afms.test", "cold_storage", true, "dashboard.view", "inventory.*", "shipment.*")
	h.umumAddAccount("auditor@afms.test", "auditor", false, "dashboard.view", "livestock.view", "weighing.view", "health.view", "mortality.view", "farm.view",
		"transfer.view", "handover.view", "feed.view", "exit.view", "employee.view", "task.view", "performance.view", "slaughter.view", "carcass.view",
		"inventory.view", "customer.view", "shipment.view", "partner.view", "report.view")

	type want struct {
		groups  string // "kunci:jumlah,…"
		actions string
		scan    bool
		freq    string
		center  string
		slot4   string
	}
	all12 := "weigh,health,feeding,transfer,handover,mortality,livestock_intake,purchase,tasks,sales_order,payment,expense"
	cases := map[string]want{
		"superadmin@afms.test": {"livestock:7,pens:3,stock:2,team:5,slaughter_storage:4,sales:9,partner_finance:4", all12, true, "weighing,feeding,pens,tasks", "actions", "reports"},
		"manager@afms.test":    {"livestock:7,pens:3,stock:2,team:5,slaughter_storage:4,sales:1,partner_finance:1", "weigh,health,feeding,transfer,handover,mortality,livestock_intake,purchase,tasks", true, "weighing,feeding,pens,tasks", "actions", "reports"},
		"abk@afms.test":        {"livestock:7,pens:3,stock:2,team:4", "weigh,health,feeding,transfer,handover,mortality,purchase,tasks", true, "weighing,feeding,pens,tasks", "actions", "tasks"},
		"finance@afms.test":    {"livestock:2,team:4,slaughter_storage:2,sales:9,partner_finance:4", "sales_order,payment,expense", true, "sales_orders,invoices,payments,expenses", "actions", "reports"},
		"management@afms.test": {"livestock:7,pens:3,stock:2,team:5,slaughter_storage:4,sales:9,partner_finance:4", "", true, "weighing,feeding,pens,tasks", "actions", "reports"},
		"cold@afms.test":       {"slaughter_storage:2,sales:1", "manual_receipt,cold_storage,meat_products,shipments", false, "", "actions", "none"},
		"auditor@afms.test":    {"livestock:7,pens:3,stock:2,team:4,slaughter_storage:4,sales:2,partner_finance:1", "", false, "weighing,feeding,pens,tasks", "none", "reports"},
	}
	for email, w := range cases {
		tok := h.login(email)
		rec := h.umumRaw("GET", "/v1/menu", tok, nil, nil)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", email, rec.Code, rec.Body)
		}
		var body struct {
			Data struct {
				Groups []struct {
					Key   string   `json:"key"`
					Items []string `json:"items"`
				} `json:"groups"`
				Frequent     []string `json:"frequent"`
				QuickActions struct {
					HasScan bool     `json:"has_scan"`
					Actions []string `json:"actions"`
				} `json:"quick_actions"`
				BottomNav struct{ Center, Slot4 string } `json:"bottom_nav"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		var gs []string
		for _, g := range body.Data.Groups {
			gs = append(gs, fmt.Sprintf("%s:%d", g.Key, len(g.Items)))
		}
		got := want{strings.Join(gs, ","), strings.Join(body.Data.QuickActions.Actions, ","), body.Data.QuickActions.HasScan,
			strings.Join(body.Data.Frequent, ","), body.Data.BottomNav.Center, body.Data.BottomNav.Slot4}
		if got != w {
			t.Errorf("%s:\n got %+v\nwant %+v", email, got, w)
		}
		// array kosong, bukan null (kontrak klien)
		if strings.Contains(rec.Body.String(), ":null") {
			t.Errorf("%s: tidak boleh ada null: %s", email, rec.Body)
		}
		// tidak ada rupiah di katalog
		if s := rec.Body.String(); strings.Contains(s, "Rp") || strings.Contains(s, "_amount") || strings.Contains(s, "_price") {
			t.Errorf("%s: menu memuat rupiah", email)
		}
	}
	// urutan item dalam grup sesuai katalog §3.7
	tok := h.login("abk@afms.test")
	d := umumData(h.do("GET", "/v1/menu", tok, nil, nil))
	g0 := d["groups"].([]any)[0].(map[string]any)
	if strings.Join(umumStrs(g0["items"]), ",") != "livestock_master,livestock_intake,weighing,health,quarantine,livestock_exit,mortality" {
		t.Fatalf("urutan grup ternak: %v", g0["items"])
	}
}

func TestUmumMenuETag(t *testing.T) {
	h := newUmumHarness(t, nil)
	tok := h.login("manager@afms.test")
	rec := h.umumRaw("GET", "/v1/menu", tok, nil, nil)
	etag := rec.Header().Get("ETag")
	if rec.Code != 200 || etag == "" {
		t.Fatalf("ETag: %d %q", rec.Code, etag)
	}
	if rec := h.umumRaw("GET", "/v1/menu", tok, nil, map[string]string{"If-None-Match": etag}); rec.Code != 304 || rec.Body.Len() != 0 {
		t.Fatalf("mau 304 tanpa badan: %d %d", rec.Code, rec.Body.Len())
	}
	if rec := h.umumRaw("GET", "/v1/menu", tok, nil, map[string]string{"If-None-Match": `"lain"`}); rec.Code != 200 {
		t.Fatalf("etag beda mau 200: %d", rec.Code)
	}
	// peran lain → ETag lain (izin berubah → isi berubah)
	if other := h.umumRaw("GET", "/v1/menu", h.login("abk@afms.test"), nil, nil); other.Header().Get("ETag") == etag {
		t.Fatal("peran berbeda harus ETag berbeda")
	}
	if r := h.do("GET", "/v1/menu", "", nil, nil); r.Status != 401 {
		t.Fatalf("tanpa token: %d", r.Status)
	}
}

// --- notifikasi --------------------------------------------------------------------------------------------

func umumNotifTypes(r resp) string {
	var out []string
	for _, x := range r.Body["data"].([]any) {
		out = append(out, x.(map[string]any)["type"].(string))
	}
	return strings.Join(out, ",")
}

func TestUmumNotifikasiPerPeran(t *testing.T) {
	h := newUmumHarness(t, nil)
	cases := []struct {
		email  string
		types  string
		money  bool
		unread float64
	}{
		{"superadmin@afms.test", "invoice_overdue,weight_anomaly,livestock_sick,feed_stock_low,handover_variance,livestock_death", true, 6},
		{"manager@afms.test", "weight_anomaly,livestock_sick,feed_stock_low,handover_variance,livestock_death", false, 5},
		{"abk@afms.test", "weight_anomaly,livestock_sick,feed_stock_low,livestock_death", false, 4},
		{"finance@afms.test", "invoice_overdue,handover_variance", true, 2},
	}
	for _, c := range cases {
		tok := h.login(c.email)
		r := h.do("GET", "/v1/notifications", tok, nil, nil)
		if r.Status != 200 || umumNotifTypes(r) != c.types {
			t.Errorf("%s: %d %s", c.email, r.Status, umumNotifTypes(r))
			continue
		}
		page := r.Body["page"].(map[string]any)
		if page["total"].(float64) != float64(len(strings.Split(c.types, ","))) || page["has_more"] != false || page["next_cursor"] != nil {
			t.Errorf("%s page: %v", c.email, page)
		}
		if r.Body["summary"].(map[string]any)["unread_count"] != c.unread {
			t.Errorf("%s unread: %v", c.email, r.Body["summary"])
		}
		raw, _ := json.Marshal(r.Body)
		if has := strings.Contains(string(raw), "Rp "); has != c.money {
			t.Errorf("%s: rupiah terlihat=%v, mau %v", c.email, has, c.money)
		}
		uc := h.do("GET", "/v1/notifications/unread-count", tok, nil, nil)
		if umumData(uc)["unread_count"] != c.unread {
			t.Errorf("%s unread-count: %v", c.email, uc.Body)
		}
	}
	// finance: variance tanpa target; invoice dengan target
	r := h.do("GET", "/v1/notifications", h.login("finance@afms.test"), nil, nil)
	items := r.Body["data"].([]any)
	inv, hv := items[0].(map[string]any), items[1].(map[string]any)
	if _, has := hv["target"]; has {
		t.Fatalf("target serah terima harus dihilangkan untuk finance: %v", hv)
	}
	tg := inv["target"].(map[string]any)
	if tg["screen"] != "AFMS-510" || tg["id"] != "01930000-0000-7000-8000-000000007101" || tg["params"] == nil {
		t.Fatalf("target invoice: %v", tg)
	}
	if inv["message"] != "PT Aqiqah Berkah Nusantara · sisa Rp 5.600.000 · terlambat 19 hari." || inv["severity"] != "important" {
		t.Fatalf("invoice: %v", inv)
	}
	// farm manager: kematian tanpa estimasi kerugian
	r = h.do("GET", "/v1/notifications", h.login("manager@afms.test"), nil, nil)
	last := r.Body["data"].([]any)[4].(map[string]any)
	if last["message"] != "Penyebab: kembung." || last["title"] != "Kematian ternak: DMB-0075" {
		t.Fatalf("kematian untuk manager: %v", last)
	}
	// target bertab
	wa := r.Body["data"].([]any)[0].(map[string]any)["target"].(map[string]any)
	if wa["screen"] != "AFMS-102" || wa["params"].(map[string]any)["tab"] != "weight" {
		t.Fatalf("target bobot: %v", wa)
	}
}

func TestUmumNotifikasiPagingDanBaca(t *testing.T) {
	h := newUmumHarness(t, nil)
	tok := h.login("manager@afms.test") // 5 notifikasi terlihat
	p1 := h.do("GET", "/v1/notifications?limit=2", tok, nil, nil)
	page := p1.Body["page"].(map[string]any)
	if len(p1.Body["data"].([]any)) != 2 || page["has_more"] != true || page["next_cursor"] == nil || page["total"].(float64) != 5 {
		t.Fatalf("hal 1: %v", p1.Body)
	}
	seen := umumNotifTypes(p1)
	cur := page["next_cursor"].(string)
	for cur != "" {
		r := h.do("GET", "/v1/notifications?limit=2&cursor="+cur, tok, nil, nil)
		if r.Status != 200 {
			t.Fatalf("kursor: %d %v", r.Status, r.Body)
		}
		seen += "," + umumNotifTypes(r)
		pg := r.Body["page"].(map[string]any)
		cur, _ = pg["next_cursor"].(string)
		if pg["has_more"] == false && cur != "" {
			t.Fatal("has_more=false tetapi ada kursor")
		}
	}
	if seen != "weight_anomaly,livestock_sick,feed_stock_low,handover_variance,livestock_death" {
		t.Fatalf("urutan lintas halaman: %s", seen)
	}
	// parameter salah
	for _, q := range []string{"?limit=0", "?limit=101", "?limit=x", "?filter=foo", "?cursor=bukan-kursor"} {
		if r := h.do("GET", "/v1/notifications"+q, tok, nil, nil); r.Status != 400 {
			t.Errorf("%s mau 400, dapat %d", q, r.Status)
		}
	}

	// tandai satu notifikasi
	all := h.do("GET", "/v1/notifications", tok, nil, nil)
	first := all.Body["data"].([]any)[0].(map[string]any)["id"].(string)
	if r := h.do("POST", "/v1/notifications/"+first+"/read", tok, nil, nil); r.Status != 204 {
		t.Fatalf("read: %d %v", r.Status, r.Body)
	}
	if r := h.do("POST", "/v1/notifications/"+first+"/read", tok, nil, nil); r.Status != 204 { // idempoten, tanpa Idempotency-Key
		t.Fatalf("read ulang: %d", r.Status)
	}
	un := h.do("GET", "/v1/notifications?filter=unread", tok, nil, nil)
	if un.Body["page"].(map[string]any)["total"].(float64) != 4 || un.Body["summary"].(map[string]any)["unread_count"].(float64) != 4 ||
		un.Body["data"].([]any)[0].(map[string]any)["is_read"] != false {
		t.Fatalf("unread: %v", un.Body)
	}
	if again := h.do("GET", "/v1/notifications", tok, nil, nil); again.Body["data"].([]any)[0].(map[string]any)["is_read"] != true ||
		again.Body["summary"].(map[string]any)["unread_count"].(float64) != 4 || again.Body["page"].(map[string]any)["total"].(float64) != 5 {
		t.Fatalf("filter all setelah baca: %v", again.Body)
	}
	// 404: acak, bukan uuid, jenis yang tak boleh dilihat (invoice untuk ABK)
	invID := ""
	for _, x := range h.do("GET", "/v1/notifications", h.login("finance@afms.test"), nil, nil).Body["data"].([]any) {
		if m := x.(map[string]any); m["type"] == "invoice_overdue" {
			invID = m["id"].(string)
		}
	}
	for name, nid := range map[string]string{"acak": id.New(), "bukan uuid": "xyz", "invoice utk manager": invID} {
		if r := h.do("POST", "/v1/notifications/"+nid+"/read", tok, nil, nil); r.Status != 404 || errCode(r) != "not_found" {
			t.Errorf("%s: mau 404, dapat %d %s", name, r.Status, errCode(r))
		}
	}
	// read-all
	r := h.do("POST", "/v1/notifications/read-all", tok, nil, nil)
	if d := umumData(r); r.Status != 200 || d["marked_count"].(float64) != 4 || d["unread_count"].(float64) != 0 {
		t.Fatalf("read-all: %d %v", r.Status, r.Body)
	}
	r = h.do("POST", "/v1/notifications/read-all", tok, nil, nil)
	if d := umumData(r); d["marked_count"].(float64) != 0 || d["unread_count"].(float64) != 0 {
		t.Fatalf("read-all ulang: %v", r.Body)
	}
	if e := h.do("GET", "/v1/notifications?filter=unread", tok, nil, nil); len(e.Body["data"].([]any)) != 0 || e.Body["page"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("unread kosong: %v", e.Body)
	}
	// status baca per pengguna: akun lain tidak terpengaruh
	if n := umumData(h.do("GET", "/v1/notifications/unread-count", h.login("abk@afms.test"), nil, nil))["unread_count"]; n != float64(4) {
		t.Fatalf("abk tidak boleh terpengaruh: %v", n)
	}
	if r := h.do("GET", "/v1/notifications", "", nil, nil); r.Status != 401 {
		t.Fatalf("tanpa token: %d", r.Status)
	}
}

// --- unggah ------------------------------------------------------------------------------------------------

func umumMultipart(t *testing.T, fields map[string]string, file []byte, fileName string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if file != nil {
		hd := textproto.MIMEHeader{}
		hd.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, fileName))
		hd.Set("Content-Type", "application/octet-stream") // klien berbohong: tipe harus dari ISI
		pw, _ := mw.CreatePart(hd)
		_, _ = pw.Write(file)
	}
	_ = mw.Close()
	return buf.Bytes(), mw.FormDataContentType()
}

func (h *harness) umumUpload(tok, key, purpose string, file []byte, name string) resp {
	h.t.Helper()
	body, ct := umumMultipart(h.t, map[string]string{"purpose": purpose}, file, name)
	return h.umumUploadBody(tok, key, body, ct)
}

func (h *harness) umumUploadBody(tok, key string, body []byte, ct string) resp {
	h.t.Helper()
	headers := map[string]string{"Content-Type": ct}
	if key != "" {
		headers["Idempotency-Key"] = key
	}
	rec := h.umumRaw("POST", "/v1/uploads", tok, body, headers)
	out := resp{Status: rec.Code, Header: rec.Header()}
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	}
	return out
}

func umumPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func umumJPEG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	payload := "Exif\x00\x00GPSLatitude=-7.51 lokasi-rahasia"
	seg := []byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	seg = append(seg, payload...)
	return append(append([]byte{0xFF, 0xD8}, seg...), b.Bytes()[2:]...)
}

func TestUmumUnggah(t *testing.T) {
	dir := t.TempDir()
	h := newUmumHarness(t, map[string]string{"AFMS_UPLOAD_DIR": dir})
	finance := h.login("finance@afms.test")
	abk := h.login("abk@afms.test")
	mgr := h.login("manager@afms.test")

	// JPEG ber-EXIF lewat Content-Type palsu: tipe dari isi, metadata dibuang, 201
	src := umumJPEG(t)
	body1, ct1 := umumMultipart(t, map[string]string{"purpose": "task_proof"}, src, "foto.txt")
	r := h.umumUploadBody(abk, "up-1", body1, ct1)
	d := umumData(r)
	if r.Status != 201 || d["content_type"] != "image/jpeg" || d["id"] == nil || d["size"].(float64) >= float64(len(src)) {
		t.Fatalf("jpeg: %d %v", r.Status, r.Body)
	}
	if len(d) != 3 {
		t.Fatalf("hanya id, content_type, size yang boleh dikirim: %v", d)
	}
	// berkas tersimpan di disk, tanpa metadata dan tanpa nama asli
	var stored []byte
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			b, _ := os.ReadFile(p)
			if strings.Contains(p, d["id"].(string)) {
				stored = b
			}
			if strings.Contains(p, "foto") {
				t.Errorf("nama berkas asli dipakai: %s", p)
			}
		}
		return nil
	})
	if stored == nil || bytes.Contains(stored, []byte("lokasi-rahasia")) || int(d["size"].(float64)) != len(stored) {
		t.Fatalf("berkas tersimpan: %d byte, metadata ada=%v", len(stored), bytes.Contains(stored, []byte("lokasi-rahasia")))
	}
	// baris uploads: milik pengguna & farm, belum dirujuk
	var purpose string
	var attached *string
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT purpose, attached_at::text FROM uploads WHERE id = $1 AND farm_id = $2`, d["id"], DevFarmID).Scan(&purpose, &attached); err != nil || purpose != "task_proof" || attached != nil {
		t.Fatalf("baris uploads: %v %v %v", err, purpose, attached)
	}

	// replay idempoten: id sama, tanpa berkas baru
	r2 := h.umumUploadBody(abk, "up-1", body1, ct1) // badan identik (klien yang mengulang permintaan yang sama)
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	body := umumData(r2)
	if body["id"] != d["id"] {
		t.Fatalf("replay harus id sama: %v vs %v", body, d)
	}
	var cnt int
	_ = h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM uploads`).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("replay membuat baris ganda: %d", cnt)
	}

	// PNG & PDF
	if r := h.umumUpload(abk, "up-2", "task_proof", umumPNG(t), "a.png"); r.Status != 201 || umumData(r)["content_type"] != "image/png" {
		t.Fatalf("png: %d %v", r.Status, r.Body)
	}
	pdf := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("x"), 500)...)
	if r := h.umumUpload(finance, "up-3", "payment_proof", pdf, "bukti.pdf"); r.Status != 201 || umumData(r)["content_type"] != "application/pdf" || umumData(r)["size"].(float64) != float64(len(pdf)) {
		t.Fatalf("pdf: %d %v", r.Status, r.Body)
	}
	// PDF ditolak untuk tujuan khusus gambar
	if r := h.umumUpload(abk, "up-4", "task_proof", pdf, "x.pdf"); r.Status != 422 || umumFields(r)["file"] != "not_allowed|Jenis berkas tidak didukung. Gunakan JPG, PNG, WebP, atau PDF." {
		t.Fatalf("pdf utk task_proof: %d %v", r.Status, r.Body)
	}
	// tipe tak didukung (HTML menyamar sebagai .jpg)
	if r := h.umumUpload(abk, "up-5", "task_proof", []byte("<html><script>x</script></html>"), "x.jpg"); r.Status != 422 || umumFields(r)["file"][:11] != "not_allowed" {
		t.Fatalf("html: %d %v", r.Status, r.Body)
	}
	// tanpa file + purpose salah: kedua galat sekaligus
	body2, ct := umumMultipart(t, map[string]string{"purpose": "foo"}, nil, "")
	rec := h.umumRaw("POST", "/v1/uploads", abk, body2, map[string]string{"Content-Type": ct, "Idempotency-Key": "up-6"})
	var er resp
	_ = json.Unmarshal(rec.Body.Bytes(), &er.Body)
	er.Status = rec.Code
	if f := umumFields(er); rec.Code != 422 || f["file"] != "required|Berkas wajib dipilih." || f["purpose"] != "invalid|Tujuan unggahan tidak valid." {
		t.Fatalf("kosong: %d %v", rec.Code, f)
	}
	// 403: tanpa izin purpose (diperiksa sebelum validasi)
	if r := h.umumUpload(abk, "up-7", "payment_proof", pdf, "x.pdf"); r.Status != 403 || errCode(r) != "forbidden" {
		t.Fatalf("abk payment_proof mau 403: %d %v", r.Status, r.Body)
	}
	if r := h.umumUpload(finance, "up-8", "task_proof", umumPNG(t), "x.png"); r.Status != 403 {
		t.Fatalf("finance task_proof mau 403: %d", r.Status)
	}
	if r := h.umumUpload(mgr, "up-9", "livestock_document", pdf, "x.pdf"); r.Status != 201 {
		t.Fatalf("manager livestock_document: %d %v", r.Status, r.Body)
	}
	// 🔁 wajib; bukan multipart → 400; tanpa token → 401
	if r := h.umumUpload(abk, "", "task_proof", umumPNG(t), "a.png"); r.Status != 400 {
		t.Fatalf("tanpa Idempotency-Key mau 400, dapat %d", r.Status)
	}
	if r := h.do("POST", "/v1/uploads", abk, map[string]string{"purpose": "task_proof"}, map[string]string{"Idempotency-Key": "up-10"}); r.Status != 400 {
		t.Fatalf("bukan multipart mau 400, dapat %d", r.Status)
	}
	if r := h.umumUpload("", "up-11", "task_proof", umumPNG(t), "a.png"); r.Status != 401 {
		t.Fatalf("tanpa token: %d", r.Status)
	}
	// kunci sama, isi berbeda → 422 idempotency_key_reused
	if r := h.umumUpload(abk, "up-1", "task_proof", umumPNG(t), "lain.png"); r.Status != 422 {
		t.Fatalf("kunci dipakai ulang: %d", r.Status)
	}
}

// Handler langsung (di luar batas badan 1 MiB milik router, lihat laporan): ukuran 5/10 MB dan berkas terpotong.
func TestUmumUnggahBatasUkuranViaHandler(t *testing.T) {
	h := newUmumHarness(t, nil)
	svc, err := umum.NewService(umum.Deps{DB: h.app.DB, Settings: umum.Settings{UploadDir: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	handler := umum.NewHandler(svc, nil)
	p := &auth.Principal{UserID: id.New(), FarmID: DevFarmID, Permissions: rbac.NewSet("task.manage", "payment.manage")}
	_, _ = h.app.DB.Pool().Exec(context.Background(), `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, 'x', 'x', 'x@x.test', 'x')`, p.UserID)

	call := func(purpose string, file []byte) (int, map[string]any) {
		body, ct := umumMultipart(t, map[string]string{"purpose": purpose}, file, "f")
		req := httptest.NewRequest("POST", "/v1/uploads", bytes.NewReader(body))
		req.Header.Set("Content-Type", ct)
		req = req.WithContext(auth.WithPrincipal(req.Context(), p))
		rec := httptest.NewRecorder()
		if err := handler.CreateUpload(rec, req); err != nil {
			e := apperr.From(err)
			return e.Status, map[string]any{"fields": e.Fields}
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	jpg := umumJPEG(t)
	big := append(append([]byte{}, jpg...), bytes.Repeat([]byte{0}, umum.MaxImageBytes)...)
	if st, out := call("task_proof", big); st != 422 || fmt.Sprint(out["fields"]) != "[{file too_large Ukuran berkas terlalu besar. Maksimal 5 MB untuk gambar dan 10 MB untuk PDF.}]" {
		t.Fatalf("gambar > 5 MB: %d %v", st, out)
	}
	bigPDF := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte{0}, umum.MaxPDFBytes)...)
	if st, out := call("payment_proof", bigPDF); st != 422 || !strings.Contains(fmt.Sprint(out["fields"]), "too_large") {
		t.Fatalf("pdf > 10 MB: %d %v", st, out)
	}
	// jauh melewati batas baca mutlak → tetap 422 too_large, tanpa menghabiskan memori
	huge := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte{0}, umum.MaxPDFBytes+3<<20)...)
	if st, out := call("payment_proof", huge); st != 422 || !strings.Contains(fmt.Sprint(out["fields"]), "too_large") {
		t.Fatalf("badan raksasa: %d %v", st, out)
	}
	okPDF := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte{0}, umum.MaxPDFBytes-20)...)
	if st, out := call("payment_proof", okPDF); st != 201 || out["data"].(map[string]any)["content_type"] != "application/pdf" {
		t.Fatalf("pdf < 10 MB: %d %v", st, out)
	}
}

func TestUmumUnggahParalel(t *testing.T) {
	h := newUmumHarness(t, nil)
	tok := h.login("abk@afms.test")
	png := umumPNG(t)
	var wg sync.WaitGroup
	ids := make([]string, 8)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := h.umumUpload(tok, fmt.Sprintf("par-%d", i), "task_proof", png, "a.png")
			if r.Status != 201 {
				t.Errorf("paralel %d: %d %v", i, r.Status, r.Body)
				return
			}
			ids[i] = umumData(r)["id"].(string)
		}()
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, x := range ids {
		if x == "" || seen[x] {
			t.Fatalf("id harus unik: %v", ids)
		}
		seen[x] = true
	}
}
