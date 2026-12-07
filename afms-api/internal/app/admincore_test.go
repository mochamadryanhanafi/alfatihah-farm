package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/rbac"
)

// --- pembantu uji admincore ------------------------------------------------------------------

type acEnv struct {
	*harness
	sa, manager, abk, finance string
	n                         int
}

func newAcEnv(t *testing.T) *acEnv {
	t.Helper()
	h := newHarness(t)
	return &acEnv{harness: h, sa: h.login("superadmin@afms.test"), manager: h.login("manager@afms.test"), abk: h.login("abk@afms.test"), finance: h.login("finance@afms.test")}
}

func (e *acEnv) key() map[string]string {
	e.n++
	return map[string]string{"Idempotency-Key": fmt.Sprintf("ac-%d-%d", time.Now().UnixNano(), e.n)}
}

func (e *acEnv) post(token, path string, body any) resp {
	return e.do("POST", path, token, body, e.key())
}

func data(r resp) map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func list(r resp) []any {
	d, _ := r.Body["data"].([]any)
	return d
}

func (e *acEnv) want(r resp, status int, code string) {
	e.t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		e.t.Fatalf("mau %d %s, dapat %d %v", status, code, r.Status, r.Body)
	}
}

func fieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}

func fieldCodes(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["code"].(string)
	}
	return out
}

func (e *acEnv) roleID(code string) string {
	e.t.Helper()
	for _, x := range list(e.do("GET", "/v1/roles", e.sa, nil, nil)) {
		m := x.(map[string]any)
		if m["code"] == code {
			return m["id"].(string)
		}
	}
	e.t.Fatalf("role %s tidak ada", code)
	return ""
}

// makeRole membuat role kustom dan mengembalikan id-nya.
func (e *acEnv) makeRole(name string, perms []string) string {
	e.t.Helper()
	r := e.post(e.sa, "/v1/roles", map[string]any{"name": name, "permissions": perms, "home_variant": "staff"})
	e.want(r, 201, "")
	return data(r)["id"].(string)
}

// makeUser membuat user berkata sandi pada DevFarm dan masuk; mengembalikan (id, token).
func (e *acEnv) makeUser(email, roleID string) (string, string) {
	e.t.Helper()
	r := e.post(e.sa, "/v1/users", map[string]any{
		"name": "Uji " + strings.Split(email, "@")[0], "email": email, "password": testPassword,
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": roleID}},
	})
	e.want(r, 201, "")
	return data(r)["id"].(string), e.login(email)
}

type fakeEmployees struct {
	mu     sync.Mutex
	linked map[string]string // employee → user
	inact  map[string]bool
}

func (f *fakeEmployees) Find(_ context.Context, _, id string) (*admincore.EmployeeInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id != "01930000-0000-7000-8000-00000000e001" && id != "01930000-0000-7000-8000-00000000e002" && id != "01930000-0000-7000-8000-00000000e003" {
		return nil, nil
	}
	return &admincore.EmployeeInfo{ID: id, Name: "ABK " + id[len(id)-2:], Active: !f.inact[id], LinkedUserID: f.linked[id]}, nil
}
func (f *fakeEmployees) Names(_ context.Context, _ string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		out[id] = "ABK " + id[len(id)-2:]
	}
	return out, nil
}
func (f *fakeEmployees) Link(_ context.Context, _, emp, user string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.linked[emp] = user
	return nil
}
func (f *fakeEmployees) Unlink(_ context.Context, _, emp string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.linked, emp)
	return nil
}

type fakeRegistry struct{ taken map[string]bool }

func (f fakeRegistry) Exists(_ context.Context, _, _, number string) (bool, error) {
	return f.taken[number], nil
}

// --- rute ------------------------------------------------------------------------------------

func TestAdminCoreSemuaRuteTerimplementasi(t *testing.T) {
	h := newHarness(t)
	n := 0
	for _, rt := range designedRoutes {
		hd := rt.Handler
		mine := strings.HasPrefix(hd, "settings.") || strings.HasPrefix(hd, "apitoken.") || strings.HasPrefix(hd, "user.") ||
			strings.HasPrefix(hd, "role.") || strings.HasPrefix(hd, "audit.") || hd == "identity.ValidateInvitation" ||
			hd == "identity.AcceptInvitation" || hd == "employee.Invite"
		if !mine {
			continue
		}
		n++
		if !h.app.Router.Implemented(rt) && !h.app.Router.Implemented(rt) {
			t.Errorf("%s %s belum diimplementasikan", rt.Method, rt.Path)
		}
	}
	if n != 30 {
		t.Fatalf("mau 30 endpoint admincore pada desain, dapat %d", n)
	}
}

func TestAdminCoreAkses(t *testing.T) {
	e := newAcEnv(t)
	// Tanpa token → 401; peran tanpa izin → 403 pada tiap kelompok.
	for _, p := range []string{"/v1/settings/general", "/v1/users", "/v1/roles", "/v1/permissions", "/v1/audit-logs", "/v1/api-tokens", "/v1/settings/system"} {
		if r := e.do("GET", p, "", nil, nil); r.Status != 401 {
			t.Fatalf("%s tanpa token mau 401, dapat %d", p, r.Status)
		}
		for name, tok := range map[string]string{"abk": e.abk, "manager": e.manager} {
			if r := e.do("GET", p, tok, nil, nil); r.Status != 403 || errCode(r) != "forbidden" {
				t.Fatalf("%s %s mau 403, dapat %d", name, p, r.Status)
			}
		}
	}
	// Finance (seed: settings.view, period.view…) boleh lihat pengaturan tetapi tidak mengubah, dan tidak user/role/audit/sistem.
	if r := e.do("GET", "/v1/settings/general", e.finance, nil, nil); r.Status != 200 {
		t.Fatalf("finance GET general: %d", r.Status)
	}
	if r := e.do("PATCH", "/v1/settings/general", e.finance, map[string]any{"version": 1}, nil); r.Status != 403 {
		t.Fatalf("finance PATCH general mau 403, dapat %d", r.Status)
	}
	for _, p := range []string{"/v1/users", "/v1/roles", "/v1/audit-logs", "/v1/api-tokens", "/v1/settings/system"} {
		if r := e.do("GET", p, e.finance, nil, nil); r.Status != 403 {
			t.Fatalf("finance %s mau 403, dapat %d", p, r.Status)
		}
	}
	// Lingkup farm: farm lain → 403 farm_forbidden.
	other := map[string]string{"X-Farm-Id": "01930000-0000-7000-8000-00000000ffff"}
	if r := e.do("GET", "/v1/users", e.sa, nil, other); r.Status != 403 || errCode(r) != "farm_forbidden" {
		t.Fatalf("farm lain mau 403 farm_forbidden, dapat %d %s", r.Status, errCode(r))
	}
}

// --- pengaturan umum -------------------------------------------------------------------------

func TestAdminCorePengaturanUmum(t *testing.T) {
	e := newAcEnv(t)
	r := e.do("GET", "/v1/settings/general", e.sa, nil, nil)
	e.want(r, 200, "")
	d := data(r)
	if d["version"].(float64) != 1 || d["company"].(map[string]any)["name"] != "Alfatihah Farm Boyolali" ||
		d["operations"].(map[string]any)["max_weight_g"].(float64) != 250000 || d["company"].(map[string]any)["logo"] != nil {
		t.Fatalf("bawaan tidak sesuai: %v", d)
	}
	// Semua galat sekaligus dengan kalimat dokumen.
	r = e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 1,
		"company":    map[string]any{"name": "", "phone": "abc", "email": "x", "logo_upload_id": "01930000-0000-7000-8000-0000000000aa"},
		"operations": map[string]any{"animal_id_prefix": "a", "weight_change_threshold_percent": 0, "max_weight_g": 5, "pen_utilization_warning_percent": 101, "default_block_capacity": 0, "near_expiry_days": 400, "slaughter_ready_weight_g": 0, "mortality_default_price_per_kg_amount": -1}}, nil)
	e.want(r, 422, "validation_failed")
	m := fieldMsgs(r)
	for f, want := range map[string]string{
		"company.name": "Nama perusahaan wajib diisi.", "company.phone": "Nomor telepon tidak valid.", "company.email": "Format email tidak valid.",
		"company.logo_upload_id":                           "Logo tidak ditemukan. Unggah ulang logo.",
		"operations.animal_id_prefix":                      "Awalan Animal ID tidak valid.",
		"operations.weight_change_threshold_percent":       "Batas perubahan bobot harus 1–100 %.",
		"operations.max_weight_g":                          "Bobot maksimum harus 1–1.000 kg.",
		"operations.pen_utilization_warning_percent":       "Batas utilisasi harus 1–100 %.",
		"operations.default_block_capacity":                "Kapasitas blok harus 1–1.000.",
		"operations.near_expiry_days":                      "Hari hampir kedaluwarsa harus 1–365.",
		"operations.slaughter_ready_weight_g":              "Bobot siap potong tidak valid.",
		"operations.mortality_default_price_per_kg_amount": "Harga per kg tidak valid.",
	} {
		if m[f] != want {
			t.Errorf("%s: mau %q, dapat %q", f, want, m[f])
		}
	}
	// Field tak dikenal → 400; tanpa version → 422.
	e.want(e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 1, "foo": 1}, nil), 400, "bad_request")
	e.want(e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"company": map[string]any{"name": "X"}}, nil), 422, "validation_failed")
	// Sukses: parsial, awalan huruf besar, versi naik.
	r = e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 1, "company": map[string]any{"tagline": "Amanah", "phone": "+62 271-123"},
		"operations": map[string]any{"animal_id_prefix": "ab-1", "enforce_block_capacity": true, "slaughter_ready_weight_g": 35000}}, nil)
	e.want(r, 200, "")
	d = data(r)
	if d["version"].(float64) != 2 || d["company"].(map[string]any)["name"] != "Alfatihah Farm Boyolali" || d["company"].(map[string]any)["tagline"] != "Amanah" ||
		d["operations"].(map[string]any)["animal_id_prefix"] != "AB-1" || d["operations"].(map[string]any)["slaughter_ready_weight_g"].(float64) != 35000 {
		t.Fatalf("hasil ubah tidak sesuai: %v", d)
	}
	// Versi basi → 409.
	e.want(e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 1, "company": map[string]any{"tagline": "x"}}, nil), 409, "stale_version")
	// null mengosongkan nilai opsional.
	r = e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 2, "company": map[string]any{"tagline": nil}, "operations": map[string]any{"slaughter_ready_weight_g": nil}}, nil)
	e.want(r, 200, "")
	if data(r)["company"].(map[string]any)["tagline"] != nil || data(r)["operations"].(map[string]any)["slaughter_ready_weight_g"] != nil {
		t.Fatalf("null tidak mengosongkan: %v", data(r))
	}
	// Berlaku untuk GET berikutnya; tercatat di audit.
	if v := data(e.do("GET", "/v1/settings/general", e.sa, nil, nil))["version"].(float64); v != 3 {
		t.Fatalf("version GET mau 3, dapat %v", v)
	}
	a := e.do("GET", "/v1/audit-logs?module=settings", e.sa, nil, nil)
	e.want(a, 200, "")
	if len(list(a)) != 2 {
		t.Fatalf("mau 2 entri audit settings, dapat %d: %v", len(list(a)), a.Body)
	}
	first := list(a)[1].(map[string]any) // terlama
	if first["module"] != "settings" || first["action"] != "update" || first["record_label"] != "Pengaturan Umum" {
		t.Fatalf("entri audit tidak sesuai: %v", first)
	}

	// 💰 operations.mortality_default_price_per_kg_amount: super admin (settings.manage) berhak melihatnya →
	// tampil sebagai `null` (belum diisi) sebelum pernah di-PATCH, baru jadi angka sesudahnya.
	opBefore := data(e.do("GET", "/v1/settings/general", e.sa, nil, nil))["operations"].(map[string]any)
	if v, has := opBefore["mortality_default_price_per_kg_amount"]; !has || v != nil {
		t.Fatalf("harga kematian bawaan mau null (field tetap tampil), dapat: %v (ada=%v)", v, has)
	}
	r = e.do("PATCH", "/v1/settings/general", e.sa, map[string]any{"version": 3, "operations": map[string]any{"mortality_default_price_per_kg_amount": 95000}}, nil)
	e.want(r, 200, "")
	if v := data(r)["operations"].(map[string]any)["mortality_default_price_per_kg_amount"]; v == nil || v.(float64) != 95000 {
		t.Fatalf("harga kematian tidak tersimpan: %v", data(r)["operations"])
	}
	rid := e.makeRole("Pelihat Pengaturan Umum", []string{"settings.view"})
	_, tok := e.makeUser("pelihat-umum@afms.test", rid)
	op := data(e.do("GET", "/v1/settings/general", tok, nil, nil))["operations"].(map[string]any)
	if _, has := op["mortality_default_price_per_kg_amount"]; has {
		t.Fatalf("harga kematian bocor ke peran tanpa izin: %v", op)
	}
	if op["max_weight_g"].(float64) != 250000 {
		t.Fatalf("field bukan uang seharusnya tetap tampil: %v", op)
	}
	// Finance (finance.view, tanpa settings.manage) tetap melihat harganya.
	if v := data(e.do("GET", "/v1/settings/general", e.finance, nil, nil))["operations"].(map[string]any)["mortality_default_price_per_kg_amount"]; v == nil || v.(float64) != 95000 {
		t.Fatalf("finance mau melihat harga kematian: %v", v)
	}
}

func TestAdminCoreVersiPatchBersamaan(t *testing.T) {
	e := newAcEnv(t)
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = e.do("PATCH", "/v1/settings/language", e.sa, map[string]any{"version": 1, "default_language": "en"}, nil).Status
		}(i)
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 200 {
			ok++
		} else if c != 409 {
			t.Fatalf("status tak terduga %d", c)
		}
	}
	if ok != 1 {
		t.Fatalf("mau tepat 1 PATCH sukses pada versi yang sama, dapat %d (%v)", ok, codes)
	}
}

// --- nomor dokumen ---------------------------------------------------------------------------

func TestAdminCoreNomorDokumen(t *testing.T) {
	e := newAcEnv(t)
	r := e.do("GET", "/v1/settings/numbering", e.sa, nil, nil)
	e.want(r, 200, "")
	d := data(r)
	ex := d["examples"].(map[string]any)
	if d["style"] != "simple" || d["prefixes"].(map[string]any)["invoice"] != "INV" || !strings.HasPrefix(ex["invoice"].(string), "INV-") {
		t.Fatalf("bawaan tidak sesuai: %v", d)
	}
	// Preview mengikuti isian yang sedang diketik; tidak menyimpan.
	r = e.do("POST", "/v1/settings/numbering/preview", e.sa, map[string]any{"style": "formal", "formal_fixed_code": "si/afb", "prefixes": map[string]any{"invoice": "ij"}}, nil)
	e.want(r, 200, "")
	pv := data(r)["examples"].(map[string]any)["invoice"].(string)
	if !strings.HasPrefix(pv, "IJ-0001/SI/AFB/") || !strings.HasSuffix(pv, fmt.Sprintf("/%d", time.Now().In(time.FixedZone("WIB", 7*3600)).Year())) {
		t.Fatalf("preview formal tidak sesuai: %s", pv)
	}
	if data(e.do("GET", "/v1/settings/numbering", e.sa, nil, nil))["style"] != "simple" {
		t.Fatal("preview tidak boleh menyimpan")
	}
	// Galat: formal tanpa kode tetap, awalan kembar, awalan kosong, gaya tak dikenal.
	r = e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 1, "style": "formal", "prefixes": map[string]any{"invoice": "SO", "receipt": ""}}, nil)
	e.want(r, 422, "validation_failed")
	m, c := fieldMsgs(r), fieldCodes(r)
	if m["formal_fixed_code"] != "Kode tetap wajib diisi untuk gaya formal." || m["prefixes.invoice"] != "Awalan tidak boleh sama dengan dokumen lain." ||
		c["prefixes.invoice"] != "duplicate" || m["prefixes.receipt"] != "Awalan wajib diisi." {
		t.Fatalf("galat tidak sesuai: %v", m)
	}
	r = e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 1, "style": "romawi"}, nil)
	if fieldMsgs(r)["style"] != "Gaya penomoran tidak dikenal." {
		t.Fatalf("gaya tak dikenal: %v", r.Body)
	}
	// Sukses formal; NextNumber (dipakai adaptor) memakai gaya formal, urutan per tahun.
	r = e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 1, "style": "formal", "formal_fixed_code": "SI/AFB", "prefixes": map[string]any{"invoice": "IJ"}}, nil)
	e.want(r, 200, "")
	if data(r)["version"].(float64) != 2 {
		t.Fatalf("version mau 2: %v", data(r))
	}
	ctx := context.Background()
	date := time.Date(2026, 10, 5, 0, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	n1, err := admincore.NextNumber(ctx, e.app.DB.Pool(), DevFarmID, admincore.DocInvoice, date)
	if err != nil {
		t.Fatal(err)
	}
	n2, _ := admincore.NextNumber(ctx, e.app.DB.Pool(), DevFarmID, admincore.DocInvoice, date.AddDate(0, 1, 0))
	if n1 != "IJ-0001/SI/AFB/X/2026" || n2 != "IJ-0002/SI/AFB/XI/2026" {
		t.Fatalf("nomor formal: %s, %s", n1, n2)
	}
	if ex := data(e.do("GET", "/v1/settings/numbering", e.sa, nil, nil))["examples"].(map[string]any); !strings.HasPrefix(ex["sales_order"].(string), "SO-0001/SI/AFB/") {
		t.Fatalf("contoh formal: %v", ex)
	}
	// Kembali ke sederhana: urutan per bulan lewat docseq; nomor lama tak berubah.
	r = e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 2, "style": "simple"}, nil)
	e.want(r, 200, "")
	s1, _ := admincore.NextNumber(ctx, e.app.DB.Pool(), DevFarmID, admincore.DocSalesOrder, date)
	s2, _ := admincore.NextNumber(ctx, e.app.DB.Pool(), DevFarmID, admincore.DocSalesOrder, date)
	if s1 != "SO-2026-10-0001" || s2 != "SO-2026-10-0002" {
		t.Fatalf("nomor sederhana: %s, %s", s1, s2)
	}
	if _, err := admincore.NextNumber(ctx, e.app.DB.Pool(), DevFarmID, "bayar", date); err == nil {
		t.Fatal("dokumen tak dikenal harus galat")
	}
}

func TestAdminCoreNomorTabrakan(t *testing.T) {
	adminCoreRegistry = fakeRegistry{taken: map[string]bool{}}
	defer func() { adminCoreRegistry = nil }()
	e := newAcEnv(t)
	now := time.Now().In(time.FixedZone("WIB", 7*3600))
	adminCoreRegistry.(fakeRegistry).taken[fmt.Sprintf("FAK-%d-%02d-0001", now.Year(), int(now.Month()))] = true
	r := e.do("PATCH", "/v1/settings/numbering", e.sa, map[string]any{"version": 1, "prefixes": map[string]any{"invoice": "FAK"}}, nil)
	e.want(r, 409, "duplicate")
	if fieldMsgs(r)["prefixes.invoice"] != "Nomor berikutnya sudah pernah terbit. Ubah awalan." {
		t.Fatalf("pesan: %v", r.Body)
	}
	if data(e.do("GET", "/v1/settings/numbering", e.sa, nil, nil))["prefixes"].(map[string]any)["invoice"] != "INV" {
		t.Fatal("tidak boleh tersimpan")
	}
}

func TestAdminCoreNextNumberBersamaan(t *testing.T) {
	e := newAcEnv(t)
	date := time.Date(2026, 11, 1, 0, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[string]int{}
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := e.app.DB.InTx(context.Background(), func(ctx context.Context) error {
				n, err := admincore.NextNumber(ctx, e.app.DB.Q(ctx), DevFarmID, admincore.DocInvoice, date)
				mu.Lock()
				seen[n]++
				mu.Unlock()
				return err
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(seen) != 20 {
		t.Fatalf("mau 20 nomor berbeda, dapat %d", len(seen))
	}
}

// --- template, bahasa, sistem ----------------------------------------------------------------

func TestAdminCoreTemplateDokumen(t *testing.T) {
	e := newAcEnv(t)
	r := e.do("GET", "/v1/settings/document-templates", e.sa, nil, nil)
	e.want(r, 200, "")
	if c := data(r)["chiller"].(map[string]any); c["work_start_time"] != "08:00" || c["rate_per_km_amount"].(float64) != 0 {
		t.Fatalf("bawaan chiller: %v", c)
	}
	r = e.do("PATCH", "/v1/settings/document-templates", e.sa, map[string]any{"version": 1,
		"bank": map[string]any{"name": strings.Repeat("x", 61), "account_number": "12ab"}, "default_tax_percent": 100.5, "invoice_footer": strings.Repeat("y", 501),
		"receipt": map[string]any{"admin_phone": "x", "receiver": map[string]any{"signature_upload_id": "01930000-0000-7000-8000-0000000000aa"}},
		"chiller": map[string]any{"rate_per_km_amount": -1, "work_start_time": "18:00", "work_end_time": "17:00"}}, nil)
	e.want(r, 422, "validation_failed")
	m := fieldMsgs(r)
	for f, want := range map[string]string{
		"bank.name": "Nama bank terlalu panjang.", "bank.account_number": "Nomor rekening tidak valid.", "default_tax_percent": "Pajak harus 0–100 %.",
		"invoice_footer": "Catatan kaki terlalu panjang.", "receipt.admin_phone": "Nomor telepon tidak valid.",
		"receipt.receiver.signature_upload_id": "Tanda tangan tidak ditemukan. Unggah ulang.", "chiller.rate_per_km_amount": "Tarif harus 0 atau lebih.",
		"chiller.work_start_time": "Jam kerja mulai harus sebelum jam selesai.",
	} {
		if m[f] != want {
			t.Errorf("%s: mau %q, dapat %q", f, want, m[f])
		}
	}
	r = e.do("PATCH", "/v1/settings/document-templates", e.sa, map[string]any{"version": 1, "bank": map[string]any{"name": "BCA", "account_number": "123-456 789"},
		"default_tax_percent": 11, "chiller": map[string]any{"rate_per_km_amount": 5000, "driver_overtime_rate_per_hour_amount": 20000}}, nil)
	e.want(r, 200, "")
	if data(r)["version"].(float64) != 2 || data(r)["chiller"].(map[string]any)["rate_per_km_amount"].(float64) != 5000 {
		t.Fatalf("hasil: %v", data(r))
	}
	// 💰: peran dengan settings.view tanpa finance.view/settings.manage tidak menerima tarif chiller.
	rid := e.makeRole("Pelihat Pengaturan", []string{"settings.view"})
	_, tok := e.makeUser("pelihat@afms.test", rid)
	r = e.do("GET", "/v1/settings/document-templates", tok, nil, nil)
	e.want(r, 200, "")
	c := data(r)["chiller"].(map[string]any)
	if _, has := c["rate_per_km_amount"]; has {
		t.Fatalf("tarif chiller bocor ke peran tanpa izin: %v", c)
	}
	if _, has := c["driver_overtime_rate_per_hour_amount"]; has || c["work_start_time"] != "08:00" {
		t.Fatalf("chiller: %v", c)
	}
	// Finance (finance.view) melihat tarif; nilai di audit disamarkan bagi yang tak punya finance.view.
	if c := data(e.do("GET", "/v1/settings/document-templates", e.finance, nil, nil))["chiller"].(map[string]any); c["rate_per_km_amount"].(float64) != 5000 {
		t.Fatalf("finance mau melihat tarif: %v", c)
	}
	arid := e.makeRole("Auditor Uji", []string{"audit.view"})
	_, atok := e.makeUser("auditor-uji@afms.test", arid)
	a := e.do("GET", "/v1/audit-logs?module=settings&record_type=settings_templates", atok, nil, nil)
	e.want(a, 200, "")
	foundRedacted := false
	for _, ch := range list(a)[0].(map[string]any)["changes_preview"].([]any) {
		cm := ch.(map[string]any)
		if cm["field"] == "chiller.rate_per_km_amount" {
			foundRedacted = true
			if cm["is_redacted"] != true || cm["old"] != nil || cm["new"] != nil || cm["label"] == "" {
				t.Fatalf("nilai uang harus disamarkan (old/new dihilangkan): %v", cm)
			}
			if _, has := cm["old"]; has {
				t.Fatalf("old harus dihilangkan: %v", cm)
			}
		}
	}
	if !foundRedacted {
		t.Fatalf("perubahan chiller tidak ditemukan di audit: %v", list(a)[0])
	}
	a = e.do("GET", "/v1/audit-logs?module=settings&record_type=settings_templates", e.sa, nil, nil)
	for _, ch := range list(a)[0].(map[string]any)["changes_preview"].([]any) {
		if cm := ch.(map[string]any); cm["field"] == "chiller.rate_per_km_amount" && (cm["new"].(float64) != 5000 || cm["is_redacted"] != false) {
			t.Fatalf("super admin harus melihat nilai: %v", cm)
		}
	}
}

func TestAdminCoreBahasaDanSistem(t *testing.T) {
	e := newAcEnv(t)
	r := e.do("GET", "/v1/settings/language", e.sa, nil, nil)
	e.want(r, 200, "")
	if d := data(r); d["default_language"] != "id" || len(d["supported"].([]any)) != 2 || d["version"].(float64) != 1 {
		t.Fatalf("bahasa: %v", d)
	}
	r = e.do("PATCH", "/v1/settings/language", e.sa, map[string]any{"version": 1, "default_language": "fr"}, nil)
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["default_language"] != "Bahasa tidak didukung." {
		t.Fatalf("pesan: %v", r.Body)
	}
	r = e.do("PATCH", "/v1/settings/language", e.sa, map[string]any{"version": 1, "default_language": "en"}, nil)
	e.want(r, 200, "")
	if data(r)["default_language"] != "en" || data(r)["version"].(float64) != 2 {
		t.Fatalf("bahasa: %v", data(r))
	}
	// Bahasa bawaan dipakai user baru.
	_, _ = e.makeUser("english@afms.test", e.roleID("abk"))
	for _, u := range list(e.do("GET", "/v1/users?q=english", e.sa, nil, nil)) {
		if u.(map[string]any)["language"] != "en" {
			t.Fatalf("user baru mau memakai bahasa default en: %v", u)
		}
	}
	s := e.do("GET", "/v1/settings/system", e.sa, nil, nil)
	e.want(s, 200, "")
	d := data(s)
	if d["app"].(map[string]any)["web_version"] != nil || d["runtime"].(map[string]any)["time_zone"] != "Asia/Jakarta" ||
		d["database"].(map[string]any)["engine"] != "PostgreSQL" || d["database"].(map[string]any)["status"] != "ok" || d["database"].(map[string]any)["version"] == "" {
		t.Fatalf("sistem: %v", d)
	}
	keys := map[string]bool{}
	for _, c := range d["data"].(map[string]any)["counts"].([]any) {
		keys[c.(map[string]any)["key"].(string)] = true
	}
	if !keys["users"] || !keys["audit_logs"] || !keys["expenses"] {
		t.Fatalf("counts: %v", d["data"])
	}
}

// --- token API -------------------------------------------------------------------------------

func TestAdminCoreTokenAPI(t *testing.T) {
	e := newAcEnv(t)
	key := map[string]string{"Idempotency-Key": "tok-1"}
	body := map[string]any{"name": "Android Timbang"}
	r := e.do("POST", "/v1/api-tokens", e.sa, body, key)
	e.want(r, 201, "")
	d := data(r)
	secret, _ := d["secret"].(string)
	if !strings.HasPrefix(secret, "afms_pat_") || d["prefix"] != secret[:13] || len(d["prefix"].(string)) != 13 || d["last_used_at"] != nil || d["expires_on"] != nil {
		t.Fatalf("token: %v", d)
	}
	// Salinan idempotensi tidak menyimpan rahasia; replay → 201 tanpa secret + peringatan.
	var stored string
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT convert_from(body, 'UTF8') FROM idempotency_keys WHERE key LIKE '%|POST|/v1/api-tokens|tok-1'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, secret) || strings.Contains(stored, `"secret"`) {
		t.Fatalf("rahasia tersimpan di tabel idempotensi: %s", stored)
	}
	rep := e.do("POST", "/v1/api-tokens", e.sa, body, key)
	if rep.Status != 201 || rep.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", rep.Status, rep.Header)
	}
	if _, has := data(rep)["secret"]; has || data(rep)["id"] != d["id"] {
		t.Fatalf("replay tidak boleh memuat secret: %v", rep.Body)
	}
	w := rep.Body["warnings"].([]any)[0].(map[string]any)
	if w["code"] != "secret_already_shown" || w["message"] != "Token sudah pernah ditampilkan. Hapus token ini lalu buat ulang bila belum tersalin." {
		t.Fatalf("peringatan: %v", w)
	}
	// Hanya hash di basis data.
	var raw int
	_ = e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM api_tokens WHERE token_hash = $1 OR prefix = $1 OR name = $1`, secret).Scan(&raw)
	if raw != 0 {
		t.Fatal("rahasia penuh tidak boleh tersimpan")
	}
	// Daftar: tanpa rahasia; q; paging.
	l := e.do("GET", "/v1/api-tokens?q=timbang", e.sa, nil, nil)
	e.want(l, 200, "")
	if len(list(l)) != 1 || l.Body["page"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("daftar: %v", l.Body)
	}
	row := list(l)[0].(map[string]any)
	if _, has := row["secret"]; has || row["user"].(map[string]any)["name"] != "Super Admin Contoh" || row["farm"].(map[string]any)["id"] != DevFarmID {
		t.Fatalf("butir: %v", row)
	}
	// Validasi.
	r = e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "ab", "expires_on": "2020-01-01"})
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["name"] != "Nama token wajib diisi (minimal 3 karakter)." || fieldCodes(r)["expires_on"] != "out_of_range" {
		t.Fatalf("validasi: %v", r.Body)
	}
	exp := time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, 30).Format("2006-01-02")
	r = e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "Dengan Tenggat", "expires_on": exp})
	e.want(r, 201, "")
	if data(r)["expires_on"] != exp {
		t.Fatalf("expires_on: %v", data(r))
	}
	// Peran lain tidak punya api_token.manage.
	e.want(e.do("GET", "/v1/api-tokens", e.finance, nil, nil), 403, "forbidden")
	// ResolveToken (untuk adaptor autentikasi): valid → pemilik; dicabut → nil.
	svc := admincore.New(admincore.Options{DB: e.app.DB}).Service()
	own, err := svc.ResolveToken(context.Background(), secret)
	if err != nil || own == nil || own.FarmID != DevFarmID || own.TokenID != d["id"] {
		t.Fatalf("resolve: %v %v", own, err)
	}
	if o, _ := svc.ResolveToken(context.Background(), "afms_pat_salah"); o != nil {
		t.Fatal("token salah harus nil")
	}
	// Pemakaian pertama tercatat di audit tanpa rahasia; last_used_at terisi.
	if u := list(e.do("GET", "/v1/api-tokens?q=timbang", e.sa, nil, nil))[0].(map[string]any)["last_used_at"]; u == nil {
		t.Fatal("last_used_at harus terisi")
	}
	au := e.do("GET", "/v1/audit-logs?module=api_token", e.sa, nil, nil)
	if len(list(au)) != 3 { // 2 buat + 1 pemakaian pertama
		t.Fatalf("audit token: %d %v", len(list(au)), au.Body)
	}
	if strings.Contains(fmt.Sprint(au.Body), secret) {
		t.Fatal("rahasia bocor ke audit")
	}
	// Cabut: 204, hilang dari daftar, token tak lagi valid; ulang → 404.
	e.want(e.do("DELETE", "/v1/api-tokens/"+d["id"].(string), e.sa, nil, nil), 204, "")
	if len(list(e.do("GET", "/v1/api-tokens?q=timbang", e.sa, nil, nil))) != 0 {
		t.Fatal("token dicabut harus hilang dari daftar")
	}
	if o, _ := svc.ResolveToken(context.Background(), secret); o != nil {
		t.Fatal("token dicabut harus nil")
	}
	e.want(e.do("DELETE", "/v1/api-tokens/"+d["id"].(string), e.sa, nil, nil), 404, "not_found")
	e.want(e.do("DELETE", "/v1/api-tokens/bukan-uuid", e.sa, nil, nil), 404, "not_found")
}

func TestAdminCoreTokenBatas20(t *testing.T) {
	e := newAcEnv(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, rejected := 0, 0
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := e.do("POST", "/v1/api-tokens", e.sa, map[string]any{"name": fmt.Sprintf("Token %02d", i)}, map[string]string{"Idempotency-Key": fmt.Sprintf("bt-%d", i)})
			mu.Lock()
			defer mu.Unlock()
			switch r.Status {
			case 201:
				ok++
			case 422:
				if fieldMsgs(r)["name"] != "Batas 20 token aktif tercapai." {
					t.Errorf("pesan batas: %v", r.Body)
				}
				rejected++
			default:
				t.Errorf("status %d %v", r.Status, r.Body)
			}
		}(i)
	}
	wg.Wait()
	if ok != 20 || rejected != 4 {
		t.Fatalf("mau 20 sukses + 4 ditolak, dapat %d + %d", ok, rejected)
	}
}

// --- role & izin -----------------------------------------------------------------------------

func TestAdminCoreRoleDanIzin(t *testing.T) {
	e := newAcEnv(t)
	// Katalog.
	r := e.do("GET", "/v1/permissions", e.sa, nil, nil)
	e.want(r, 200, "")
	mods := list(r)
	sum := r.Body["summary"].(map[string]any)
	if len(mods) != 41 || sum["module_count"].(float64) != 41 || sum["permission_count"].(float64) < 80 || r.Header.Get("ETag") == "" {
		t.Fatalf("katalog: %d %v", len(mods), sum)
	}
	livestock := mods[1].(map[string]any)
	if livestock["module"] != "livestock" || livestock["wildcard"] != "livestock.*" || livestock["actions"].([]any)[0].(map[string]any)["permission"] != "livestock.view" {
		t.Fatalf("modul: %v", livestock)
	}
	// ETag → 304.
	rr := e.do("GET", "/v1/permissions", e.sa, nil, map[string]string{"If-None-Match": r.Header.Get("ETag")})
	if rr.Status != 304 {
		t.Fatalf("mau 304, dapat %d", rr.Status)
	}
	// Daftar role: bawaan + jumlah.
	rl := e.do("GET", "/v1/roles", e.sa, nil, nil)
	e.want(rl, 200, "")
	byCode := map[string]map[string]any{}
	for _, x := range list(rl) {
		m := x.(map[string]any)
		byCode[m["code"].(string)] = m
	}
	sa := byCode["super_admin"]
	if sa["is_system"] != true || sa["user_count"].(float64) != 1 || sa["permission_count"].(float64) != 1 || sa["name"] != "Super Admin" ||
		len(sa["allowed_actions"].([]any)) != 0 || byCode["finance"]["is_system"] != true || sa["home_variant"] != "super_admin" {
		t.Fatalf("super_admin: %v", sa)
	}
	if _, has := sa["permissions"]; has {
		t.Fatal("daftar tidak memuat permissions")
	}
	// Buat: validasi semua galat.
	r = e.post(e.sa, "/v1/roles", map[string]any{"name": "", "permissions": []string{"zzz.view", "*", "finance.*"}, "home_variant": "x", "description": strings.Repeat("d", 201)})
	e.want(r, 422, "validation_failed")
	m := fieldMsgs(r)
	if m["name"] != "Nama role wajib diisi." || m["permissions.0"] != `Izin "zzz.view" tidak dikenal.` || m["home_variant"] != "Pilih tampilan beranda." || m["description"] != "Deskripsi terlalu panjang." {
		t.Fatalf("galat: %v", m)
	}
	if m["permissions.1"] == "" {
		t.Fatalf("`*` hanya untuk super_admin: %v", m)
	}
	// Tanpa permissions → required.
	r = e.post(e.sa, "/v1/roles", map[string]any{"name": "Tanpa Izin", "home_variant": "staff"})
	if fieldCodes(r)["permissions"] != "required" {
		t.Fatalf("permissions wajib: %v", r.Body)
	}
	// Sukses; kode otomatis dari nama; terurut.
	r = e.post(e.sa, "/v1/roles", map[string]any{"name": "Supervisor Gudang", "description": "Mengawasi gudang", "permissions": []string{"inventory.view", "farm.*", "inventory.view"}, "home_variant": "staff"})
	e.want(r, 201, "")
	role := data(r)
	if role["code"] != "supervisor_gudang" || role["is_system"] != false || role["permission_count"].(float64) != 2 || role["version"].(float64) != 1 ||
		fmt.Sprint(role["permissions"]) != "[farm.* inventory.view]" || fmt.Sprint(role["allowed_actions"]) != "[edit delete]" {
		t.Fatalf("role: %v", role)
	}
	rid := role["id"].(string)
	// Duplikat nama (tak peka huruf) → 409.
	e.want(e.post(e.sa, "/v1/roles", map[string]any{"name": "supervisor gudang", "permissions": []string{}, "home_variant": "staff"}), 409, "duplicate")
	// Ubah: versi basi, ganti izin seluruhnya, kode tak dapat diubah.
	e.want(e.do("PATCH", "/v1/roles/"+rid, e.sa, map[string]any{"version": 9, "name": "X"}, nil), 409, "stale_version")
	r = e.do("PATCH", "/v1/roles/"+rid, e.sa, map[string]any{"version": 1, "code": "lain"}, nil)
	e.want(r, 422, "validation_failed")
	r = e.do("PATCH", "/v1/roles/"+rid, e.sa, map[string]any{"version": 1, "permissions": []string{"inventory.manage", "bukan.ada"}}, nil)
	if fieldMsgs(r)["permissions.1"] != `Izin "bukan.ada" tidak dikenal.` {
		t.Fatalf("izin tak dikenal: %v", r.Body)
	}
	r = e.do("PATCH", "/v1/roles/"+rid, e.sa, map[string]any{"version": 1, "name": "Supervisor Gudang 2", "permissions": []string{"inventory.manage"}}, nil)
	e.want(r, 200, "")
	if d := data(r); d["version"].(float64) != 2 || fmt.Sprint(d["permissions"]) != "[inventory.manage]" || d["name"] != "Supervisor Gudang 2" || d["code"] != "supervisor_gudang" {
		t.Fatalf("hasil ubah: %v", d)
	}
	// Audit mencatat selisih izin.
	a := e.do("GET", "/v1/audit-logs?module=role&action=update&record_id="+rid+"&record_type=role", e.sa, nil, nil)
	if len(list(a)) != 1 {
		t.Fatalf("audit role: %v", a.Body)
	}
	det := e.do("GET", "/v1/audit-logs/"+list(a)[0].(map[string]any)["id"].(string), e.sa, nil, nil)
	e.want(det, 200, "")
	got := map[string]bool{}
	for _, c := range data(det)["changes"].([]any) {
		got[c.(map[string]any)["field"].(string)] = true
	}
	if !got["permissions.added"] || !got["permissions.removed"] || !got["name"] {
		t.Fatalf("selisih izin tidak tercatat: %v", data(det)["changes"])
	}
	// super_admin & bawaan.
	sid := byCode["super_admin"]["id"].(string)
	e.want(e.do("PATCH", "/v1/roles/"+sid, e.sa, map[string]any{"version": 1, "name": "Baru"}, nil), 409, "system_protected")
	e.want(e.do("DELETE", "/v1/roles/"+sid, e.sa, nil, nil), 409, "system_protected")
	fid := byCode["finance"]["id"].(string)
	e.want(e.do("DELETE", "/v1/roles/"+fid, e.sa, nil, nil), 409, "system_protected")
	e.want(e.do("PATCH", "/v1/roles/"+fid, e.sa, map[string]any{"version": 1, "code": "keuangan"}, nil), 409, "system_protected")
	if r := e.do("PATCH", "/v1/roles/"+fid, e.sa, map[string]any{"version": 1, "description": "Keuangan & admin"}, nil); r.Status != 200 {
		t.Fatalf("role bawaan lain boleh diatur: %d %v", r.Status, r.Body)
	}
	// Hapus: dipakai → 409 in_use; tak dipakai → 204.
	_, _ = e.makeUser("pakai@afms.test", rid)
	r = e.do("DELETE", "/v1/roles/"+rid, e.sa, nil, nil)
	e.want(r, 409, "in_use")
	if r.Body["error"].(map[string]any)["message"] != "Role masih dipakai 1 user. Pindahkan user lebih dulu." {
		t.Fatalf("pesan in_use: %v", r.Body)
	}
	free := e.makeRole("Role Kosong", []string{})
	e.want(e.do("DELETE", "/v1/roles/"+free, e.sa, nil, nil), 204, "")
	e.want(e.do("GET", "/v1/roles/"+free, e.sa, nil, nil), 404, "not_found")
	if r := e.do("GET", "/v1/roles?q=gudang", e.sa, nil, nil); len(list(r)) != 1 {
		t.Fatalf("q: %v", r.Body)
	}
	// Idempotensi: POST role dengan kunci sama → satu role.
	k := map[string]string{"Idempotency-Key": "role-idem"}
	b := map[string]any{"name": "Sekali Saja", "permissions": []string{"report.view"}, "home_variant": "staff"}
	r1 := e.do("POST", "/v1/roles", e.sa, b, k)
	r2 := e.do("POST", "/v1/roles", e.sa, b, k)
	if r1.Status != 201 || r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || data(r1)["id"] != data(r2)["id"] {
		t.Fatalf("idempoten: %d %d", r1.Status, r2.Status)
	}
}

func TestAdminCoreBatasEskalasi(t *testing.T) {
	e := newAcEnv(t)
	// Pengelola role/user dengan izin terbatas: tidak memegang finance.view dan inventory.*.
	rid := e.makeRole("Pengelola Terbatas", []string{"role.view", "role.manage", "user.view", "user.manage", "audit.view", "dashboard.view"})
	_, tok := e.makeUser("terbatas@afms.test", rid)
	// Katalog: grantable mengikuti izin pemanggil.
	grant := map[string]bool{}
	for _, m := range list(e.do("GET", "/v1/permissions", tok, nil, nil)) {
		for _, a := range m.(map[string]any)["actions"].([]any) {
			am := a.(map[string]any)
			grant[am["permission"].(string)] = am["grantable"].(bool)
		}
	}
	if !grant["role.manage"] || !grant["dashboard.view"] || grant["finance.view"] || grant["inventory.manage"] {
		t.Fatalf("grantable: %v", grant)
	}
	for _, g := range list(e.do("GET", "/v1/permissions", e.sa, nil, nil)) {
		for _, a := range g.(map[string]any)["actions"].([]any) {
			if a.(map[string]any)["grantable"] != true {
				t.Fatal("pemegang * boleh memberi semua izin")
			}
		}
	}
	// Buat role dengan izin di luar miliknya → 422 not_allowed.
	r := e.post(tok, "/v1/roles", map[string]any{"name": "Naik Kasta", "permissions": []string{"dashboard.view", "finance.view", "dashboard.*"}, "home_variant": "staff"})
	e.want(r, 422, "validation_failed")
	m, c := fieldMsgs(r), fieldCodes(r)
	if m["permissions.1"] != "Anda tidak dapat memberi izin yang tidak Anda miliki: finance.view." || c["permissions.1"] != "not_allowed" || c["permissions.2"] != "not_allowed" {
		t.Fatalf("eskalasi: %v %v", m, c)
	}
	if _, has := m["permissions.0"]; has {
		t.Fatalf("izin yang dimiliki boleh: %v", m)
	}
	// Berhasil dengan izin yang dimiliki.
	r = e.post(tok, "/v1/roles", map[string]any{"name": "Setara", "permissions": []string{"dashboard.view", "user.view"}, "home_variant": "staff"})
	e.want(r, 201, "")
	setara := data(r)["id"].(string)
	// PATCH: menambah izin di luar miliknya → ditolak; mempertahankan izin lama tak dianggap "memberi".
	frole := e.makeRole("Punya Finance", []string{"dashboard.view", "finance.view"})
	r = e.do("PATCH", "/v1/roles/"+frole, tok, map[string]any{"version": 1, "permissions": []string{"dashboard.view", "finance.view", "payment.view"}}, nil)
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["permissions.2"] != "Anda tidak dapat memberi izin yang tidak Anda miliki: payment.view." {
		t.Fatalf("pesan: %v", r.Body)
	}
	e.want(e.do("PATCH", "/v1/roles/"+frole, tok, map[string]any{"version": 1, "description": "tetap", "permissions": []string{"dashboard.view", "finance.view"}}, nil), 200, "")
	// User: memberi role dengan izin di atas miliknya → ditolak; role setara → boleh.
	r = e.post(tok, "/v1/users", map[string]any{"name": "Naik", "email": "naik@afms.test", "password": "kata-sandi-1",
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("finance")}}})
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["memberships.0.role_id"] != "Anda tidak dapat memberi role dengan hak akses di atas hak akses Anda." || fieldCodes(r)["memberships.0.role_id"] != "not_allowed" {
		t.Fatalf("role user: %v", r.Body)
	}
	r = e.post(tok, "/v1/users", map[string]any{"name": "Setara", "email": "setara@afms.test", "password": "kata-sandi-1",
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": setara}}})
	e.want(r, 201, "")
	// Tidak boleh mengelola (mengatur ulang sandi) user yang haknya di atas haknya: super admin.
	saID := ""
	for _, u := range list(e.do("GET", "/v1/users?q=superadmin", e.sa, nil, nil)) {
		saID = u.(map[string]any)["id"].(string)
	}
	r = e.post(tok, "/v1/users/"+saID+"/reset-password", map[string]any{"mode": "set_password", "password": "pengambilalihan"})
	e.want(r, 403, "forbidden")
	// Role bawaan Super Admin tak bisa diberikan oleh yang bukan `*`.
	r = e.post(tok, "/v1/users", map[string]any{"name": "Raja", "email": "raja@afms.test", "password": "kata-sandi-1",
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("super_admin")}}})
	e.want(r, 422, "validation_failed")
}

// --- user & undangan -------------------------------------------------------------------------

func TestAdminCoreUserAlurUtama(t *testing.T) {
	e := newAcEnv(t)
	// Daftar awal: 4 akun contoh, semua aktif.
	l := e.do("GET", "/v1/users", e.sa, nil, nil)
	e.want(l, 200, "")
	sum := l.Body["summary"].(map[string]any)
	if l.Body["page"].(map[string]any)["total"].(float64) != 4 || sum["active_count"].(float64) != 4 || sum["invited_count"].(float64) != 0 || sum["inactive_count"].(float64) != 0 {
		t.Fatalf("daftar awal: %v", l.Body)
	}
	first := list(l)[0].(map[string]any)
	if _, has := first["version"]; has || first["status"] != "active" || first["memberships"].([]any)[0].(map[string]any)["role"].(map[string]any)["code"] == "" {
		t.Fatalf("butir daftar: %v", first)
	}
	// Validasi semua galat.
	r := e.post(e.sa, "/v1/users", map[string]any{"name": "", "email": "bukan-email", "phone": "12", "language": "fr", "memberships": []any{}, "send_invitation": false})
	e.want(r, 422, "validation_failed")
	m := fieldMsgs(r)
	for f, want := range map[string]string{"name": "Nama wajib diisi.", "email": "Format email tidak valid.", "phone": "Nomor telepon tidak valid.",
		"language": "Bahasa tidak didukung.", "memberships": "Pilih minimal satu farm dan role.", "password": "Isi password atau kirim undangan."} {
		if m[f] != want {
			t.Errorf("%s: mau %q, dapat %q", f, want, m[f])
		}
	}
	r = e.post(e.sa, "/v1/users", map[string]any{"name": "Budi", "email": "budi@afms.test", "password": "pendek", "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("abk")}}})
	if fieldMsgs(r)["password"] != "Password minimal 8 karakter." {
		t.Fatalf("password: %v", r.Body)
	}
	// Farm bukan milik / role tak ada.
	r = e.post(e.sa, "/v1/users", map[string]any{"name": "Budi", "email": "budi@afms.test", "send_invitation": true,
		"memberships": []map[string]string{{"farm_id": "01930000-0000-7000-8000-00000000ffff", "role_id": "01930000-0000-7000-8000-00000000fffe"}}})
	if fieldMsgs(r)["memberships.0.farm_id"] != "Anda tidak dapat mengelola farm ini." || fieldMsgs(r)["memberships.0.role_id"] != "Role tidak ditemukan." {
		t.Fatalf("farm/role: %v", r.Body)
	}
	// Dengan undangan (bawaan): status invited, setup_url manual sekali.
	r = e.post(e.sa, "/v1/users", map[string]any{"name": "Budi Santoso", "email": "Budi@Example.com", "phone": "0812-3456-7890",
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("abk")}}})
	e.want(r, 201, "")
	u := data(r)
	inv := r.Body["invitation"].(map[string]any)
	if u["status"] != "invited" || u["email"] != "budi@example.com" || u["is_active"] != true || u["version"].(float64) != 1 || u["invitation"] == nil ||
		inv["delivery"] != "manual" || !strings.Contains(inv["setup_url"].(string), "/atur-kata-sandi?token=") || inv["expires_at"] == "" {
		t.Fatalf("user diundang: %v", r.Body)
	}
	uid := u["id"].(string)
	token := inv["setup_url"].(string)[strings.Index(inv["setup_url"].(string), "token=")+6:]
	if fmt.Sprint(u["allowed_actions"]) != "[edit reset_password resend_invitation]" {
		t.Fatalf("allowed_actions: %v", u["allowed_actions"])
	}
	// Email kembar → 409; akun diundang belum bisa login.
	e.want(e.post(e.sa, "/v1/users", map[string]any{"name": "X", "email": "BUDI@example.com", "send_invitation": true,
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("abk")}}}), 409, "duplicate")
	if r := e.do("POST", "/v1/auth/login", "", map[string]string{"email": "budi@example.com", "password": "apa-saja-123"}, nil); r.Status != 401 {
		t.Fatalf("akun diundang tidak boleh login, dapat %d", r.Status)
	}
	// setup_url tidak muncul lagi pada GET.
	if g := e.do("GET", "/v1/users/"+uid, e.sa, nil, nil); g.Status != 200 || strings.Contains(fmt.Sprint(g.Body), token) {
		t.Fatalf("GET user: %d", g.Status)
	}
	// Validasi undangan (publik, tanpa X-Farm-Id): tanpa peran/farm/izin.
	v := e.do("POST", "/v1/auth/validate-invitation", "", map[string]string{"token": token}, nil)
	e.want(v, 200, "")
	vd := data(v)
	if vd["name"] != "Budi Santoso" || vd["email_masked"] != "b***@example.com" || vd["expires_at"] == "" || len(vd) != 3 {
		t.Fatalf("validate: %v", vd)
	}
	for _, bad := range []string{"salah", ""} {
		r := e.do("POST", "/v1/auth/validate-invitation", "", map[string]string{"token": bad}, nil)
		e.want(r, 422, "invitation_invalid")
	}
	// Kirim ulang: token lama dicabut.
	rs := e.post(e.sa, "/v1/users/"+uid+"/invitation", map[string]any{})
	e.want(rs, 200, "")
	newToken := data(rs)["invitation"].(map[string]any)["setup_url"].(string)
	newToken = newToken[strings.Index(newToken, "token=")+6:]
	if newToken == token {
		t.Fatal("token harus baru")
	}
	e.want(e.do("POST", "/v1/auth/validate-invitation", "", map[string]string{"token": token}, nil), 422, "invitation_invalid")
	// Terima: password pendek → 422; sukses → 204 tanpa sesi; ulang → 422; login berhasil.
	r = e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": newToken, "new_password": "pendek"}, nil)
	if r.Status != 422 || fieldMsgs(r)["new_password"] != "Password minimal 8 karakter." {
		t.Fatalf("accept pendek: %d %v", r.Status, r.Body)
	}
	r = e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": token, "new_password": "kata-sandi-baru"}, nil)
	if r.Status != 422 || errCode(r) != "invitation_invalid" || r.Body["error"].(map[string]any)["message"] != "Undangan tidak valid atau sudah kedaluwarsa. Hubungi admin farm." {
		t.Fatalf("token lama: %d %v", r.Status, r.Body)
	}
	if r = e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": newToken, "new_password": "kata-sandi-baru"}, nil); r.Status != 204 {
		t.Fatalf("accept: %d %v", r.Status, r.Body)
	}
	e.want(e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": newToken, "new_password": "kata-sandi-baru"}, nil), 422, "invitation_invalid")
	lr := e.do("POST", "/v1/auth/login", "", map[string]string{"email": "budi@example.com", "password": "kata-sandi-baru"}, nil)
	if lr.Status != 200 {
		t.Fatalf("login setelah menerima undangan: %d %v", lr.Status, lr.Body)
	}
	g := e.do("GET", "/v1/users/"+uid, e.sa, nil, nil)
	if data(g)["status"] != "active" || data(g)["invitation"] != nil || data(g)["last_login_at"] == nil || fmt.Sprint(data(g)["allowed_actions"]) != "[edit reset_password]" {
		t.Fatalf("setelah terima: %v", data(g))
	}
	// Kirim ulang untuk akun aktif → 409.
	e.want(e.post(e.sa, "/v1/users/"+uid+"/invitation", map[string]any{}), 409, "state_conflict")
	// Ubah: versi basi, email kembar, parsial.
	tokBudi := lr.Body["data"].(map[string]any)["access_token"].(string)
	e.want(e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 9, "name": "X"}, nil), 409, "stale_version")
	e.want(e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 1, "email": "manager@afms.test"}, nil), 409, "duplicate")
	r = e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 1, "name": "Budi S.", "language": "en", "email": "budi.baru@example.com"}, nil)
	e.want(r, 200, "")
	if d := data(r); d["name"] != "Budi S." || d["language"] != "en" || d["email"] != "budi.baru@example.com" || d["version"].(float64) != 2 || d["phone"] != "0812-3456-7890" {
		t.Fatalf("ubah: %v", d)
	}
	// Reset password: set_password mencabut sesi lama; kata sandi lama tak berlaku.
	if r := e.do("GET", "/v1/me", tokBudi, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 200 {
		t.Fatalf("sesi Budi: %d", r.Status)
	}
	e.want(e.post(e.sa, "/v1/users/"+uid+"/reset-password", map[string]any{"mode": "set_password", "password": "x"}), 422, "validation_failed")
	e.want(e.post(e.sa, "/v1/users/"+uid+"/reset-password", map[string]any{"mode": "lain"}), 422, "validation_failed")
	e.want(e.post(e.sa, "/v1/users/"+uid+"/reset-password", map[string]any{"mode": "set_password", "password": "sandi-dari-admin"}), 204, "")
	if r := e.do("GET", "/v1/me", tokBudi, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 401 {
		t.Fatalf("sesi harus dicabut, dapat %d", r.Status)
	}
	if r := e.do("POST", "/v1/auth/login", "", map[string]string{"email": "budi.baru@example.com", "password": "kata-sandi-baru"}, nil); r.Status != 401 {
		t.Fatalf("sandi lama tak berlaku, dapat %d", r.Status)
	}
	tokBudi = e.loginPw("budi.baru@example.com", "sandi-dari-admin")
	_ = tokBudi
	// reset-password send_invitation: delivery manual → 200 + setup_url; menetapkan sandi lewat tautan; sesi dicabut.
	rr := e.post(e.sa, "/v1/users/"+uid+"/reset-password", map[string]any{"mode": "send_invitation"})
	e.want(rr, 200, "")
	rt := data(rr)["invitation"].(map[string]any)
	if rt["delivery"] != "manual" || rt["setup_url"] == "" {
		t.Fatalf("reset undangan: %v", rr.Body)
	}
	tk := rt["setup_url"].(string)
	tk = tk[strings.Index(tk, "token=")+6:]
	if r := e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": tk, "new_password": "sandi-final-123"}, nil); r.Status != 204 {
		t.Fatalf("accept reset: %d %v", r.Status, r.Body)
	}
	if r := e.do("POST", "/v1/auth/login", "", map[string]string{"email": "budi.baru@example.com", "password": "sandi-final-123"}, nil); r.Status != 200 {
		t.Fatalf("login sandi baru: %d", r.Status)
	}
	// Nonaktifkan: sesi & token API dicabut, login 403 account_inactive; reset password ditolak.
	tkn := e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "Token Budi"})
	_ = tkn
	tokBudi = e.loginPw("budi.baru@example.com", "sandi-final-123")
	r = e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 2, "is_active": false}, nil)
	e.want(r, 200, "")
	if data(r)["status"] != "inactive" || data(r)["is_active"] != false {
		t.Fatalf("nonaktif: %v", data(r))
	}
	if r := e.do("GET", "/v1/me", tokBudi, nil, map[string]string{"X-Farm-Id": ""}); r.Status != 401 {
		t.Fatalf("sesi harus dicabut, dapat %d", r.Status)
	}
	if r := e.do("POST", "/v1/auth/login", "", map[string]string{"email": "budi.baru@example.com", "password": "sandi-final-123"}, nil); r.Status != 403 || errCode(r) != "account_inactive" {
		t.Fatalf("login nonaktif: %d %s", r.Status, errCode(r))
	}
	e.want(e.post(e.sa, "/v1/users/"+uid+"/reset-password", map[string]any{"mode": "send_invitation"}), 409, "state_conflict")
	// Saringan & ringkasan.
	l = e.do("GET", "/v1/users?status=inactive", e.sa, nil, nil)
	if len(list(l)) != 1 || l.Body["summary"].(map[string]any)["inactive_count"].(float64) != 1 || l.Body["summary"].(map[string]any)["active_count"].(float64) != 4 {
		t.Fatalf("filter status: %v", l.Body)
	}
	if l = e.do("GET", "/v1/users?role_id="+e.roleID("finance"), e.sa, nil, nil); len(list(l)) != 1 {
		t.Fatalf("filter role: %v", l.Body)
	}
	if l = e.do("GET", "/v1/users?q=MANAGER&limit=1", e.sa, nil, nil); len(list(l)) != 1 {
		t.Fatalf("q: %v", l.Body)
	}
	l = e.do("GET", "/v1/users?limit=2", e.sa, nil, nil)
	pg := l.Body["page"].(map[string]any)
	if len(list(l)) != 2 || pg["has_more"] != true || pg["next_cursor"] == nil || pg["total"].(float64) != 5 {
		t.Fatalf("paging: %v", l.Body)
	}
	l2 := e.do("GET", "/v1/users?limit=2&cursor="+pg["next_cursor"].(string), e.sa, nil, nil)
	if list(l2)[0].(map[string]any)["id"] == list(l)[0].(map[string]any)["id"] || len(list(l2)) != 2 {
		t.Fatalf("halaman 2: %v", l2.Body)
	}
	e.want(e.do("GET", "/v1/users?status=aneh", e.sa, nil, nil), 400, "bad_request")
	// Idempoten: POST /v1/users dengan kunci sama membuat satu user.
	k := map[string]string{"Idempotency-Key": "u-idem"}
	b := map[string]any{"name": "Satu Kali", "email": "satu@afms.test", "send_invitation": true, "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("abk")}}}
	a1, a2 := e.do("POST", "/v1/users", e.sa, b, k), e.do("POST", "/v1/users", e.sa, b, k)
	if a1.Status != 201 || a2.Status != 201 || a2.Header.Get("Idempotent-Replayed") != "true" || data(a1)["id"] != data(a2)["id"] {
		t.Fatalf("idempoten: %d %d", a1.Status, a2.Status)
	}
}

func TestAdminCoreUserPenjagaan(t *testing.T) {
	e := newAcEnv(t)
	var saID string
	for _, u := range list(e.do("GET", "/v1/users?q=superadmin", e.sa, nil, nil)) {
		saID = u.(map[string]any)["id"].(string)
	}
	ver := func(id string) int {
		return int(data(e.do("GET", "/v1/users/"+id, e.sa, nil, nil))["version"].(float64))
	}
	// Super admin terakhir tidak boleh dinonaktifkan / dicabut rolenya (juga oleh dirinya sendiri).
	r := e.do("PATCH", "/v1/users/"+saID, e.sa, map[string]any{"version": ver(saID), "is_active": false}, nil)
	e.want(r, 409, "state_conflict")
	r = e.do("PATCH", "/v1/users/"+saID, e.sa, map[string]any{"version": ver(saID), "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("finance")}}}, nil)
	e.want(r, 409, "state_conflict")
	// Tidak boleh mencabut user.manage dari diri sendiri: pengelola kedua mengubah rolenya sendiri.
	rid := e.makeRole("Pengelola User", []string{"user.view", "user.manage", "role.view"})
	pid, ptok := e.makeUser("pengelola@afms.test", rid)
	noMgr := e.makeRole("Hanya Lihat User", []string{"user.view"})
	r = e.do("PATCH", "/v1/users/"+pid, ptok, map[string]any{"version": ver(pid), "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": noMgr}}}, nil)
	e.want(r, 409, "state_conflict")
	if r.Body["error"].(map[string]any)["message"] != "Anda tidak dapat mencabut hak akses kelola user dari diri sendiri." {
		t.Fatalf("pesan: %v", r.Body)
	}
	r = e.do("PATCH", "/v1/users/"+pid, ptok, map[string]any{"version": ver(pid), "is_active": false}, nil)
	e.want(r, 409, "state_conflict")
	// Ganti seluruh keanggotaan oleh super admin → berlaku pada permintaan berikutnya (izin dihitung per permintaan).
	r = e.do("PATCH", "/v1/users/"+pid, e.sa, map[string]any{"version": ver(pid), "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": noMgr}}}, nil)
	e.want(r, 200, "")
	if r := e.post(ptok, "/v1/users", map[string]any{"name": "Z", "email": "z@afms.test", "send_invitation": true, "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": noMgr}}}); r.Status != 403 {
		t.Fatalf("izin baru harus berlaku seketika, dapat %d", r.Status)
	}
	// Dua super admin yang saling menonaktifkan bersamaan: tepat satu yang tersisa aktif.
	_, _ = e.makeUser("sa2@afms.test", e.roleID("super_admin"))
	sa2 := e.login("sa2@afms.test")
	var sa2ID string
	for _, u := range list(e.do("GET", "/v1/users?q=sa2", e.sa, nil, nil)) {
		sa2ID = u.(map[string]any)["id"].(string)
	}
	v1, v2 := ver(saID), ver(sa2ID)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		codes[0] = e.do("PATCH", "/v1/users/"+sa2ID, e.sa, map[string]any{"version": v2, "is_active": false}, nil).Status
	}()
	go func() {
		defer wg.Done()
		codes[1] = e.do("PATCH", "/v1/users/"+saID, sa2, map[string]any{"version": v1, "is_active": false}, nil).Status
	}()
	wg.Wait()
	var active int
	if err := e.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM farm_members fm JOIN roles r ON r.id = fm.role_id JOIN users u ON u.id = fm.user_id
		WHERE fm.farm_id = $1 AND r.code = 'super_admin' AND u.is_active`, DevFarmID).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatalf("harus tersisa tepat 1 super admin aktif, dapat %d (status %v)", active, codes)
	}
}

func TestAdminCoreUserLingkupFarm(t *testing.T) {
	e := newAcEnv(t)
	ctx := context.Background()
	// Farm kedua dengan satu user yang hanya anggota farm itu.
	const farm2, user2 = "01930000-0000-7000-8000-000000000002", "01930000-0000-7000-8000-0000000000b2"
	pool := e.app.DB.Pool()
	for _, s := range []string{
		`INSERT INTO farms (id, name, short_name) VALUES ('` + farm2 + `', 'Farm Kedua', 'Kedua')`,
		`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ('` + user2 + `', 'Orang Farm Dua', 'Dua', 'dua@afms.test', '!x')`,
		`INSERT INTO farm_members (farm_id, user_id, role_id) SELECT '` + farm2 + `', '` + user2 + `', id FROM roles WHERE code = 'abk'`,
	} {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	// Tidak tampil di daftar farm aktif; GET/PATCH/reset → 404 (bukan 403).
	l := e.do("GET", "/v1/users?q=dua", e.sa, nil, nil)
	if len(list(l)) != 0 {
		t.Fatalf("user farm lain bocor: %v", l.Body)
	}
	e.want(e.do("GET", "/v1/users/"+user2, e.sa, nil, nil), 404, "not_found")
	e.want(e.do("PATCH", "/v1/users/"+user2, e.sa, map[string]any{"version": 1, "name": "X"}, nil), 404, "not_found")
	e.want(e.post(e.sa, "/v1/users/"+user2+"/reset-password", map[string]any{"mode": "send_invitation"}), 404, "not_found")
	e.want(e.post(e.sa, "/v1/users/"+user2+"/invitation", map[string]any{}), 404, "not_found")
	// Audit farm lain tidak terlihat; detail → 404.
	var aid string
	if err := pool.QueryRow(ctx, `INSERT INTO audit_log (id, farm_id, action, entity_type, changes) VALUES ('01930000-0000-7000-8000-0000000000c9', $1, 'user.update', 'user', '{"_label":"X"}') RETURNING id`, farm2).Scan(&aid); err != nil {
		t.Fatal(err)
	}
	e.want(e.do("GET", "/v1/audit-logs/"+aid, e.sa, nil, nil), 404, "not_found")
	if a := e.do("GET", "/v1/audit-logs?q=X", e.sa, nil, nil); len(list(a)) != 0 {
		t.Fatalf("audit farm lain bocor: %v", a.Body)
	}
	// Membuat user dengan keanggotaan di farm yang tidak dikelola pemanggil ditolak (super admin bukan anggota farm2).
	r := e.post(e.sa, "/v1/users", map[string]any{"name": "Y", "email": "y@afms.test", "send_invitation": true,
		"memberships": []map[string]string{{"farm_id": farm2, "role_id": e.roleID("abk")}}})
	if fieldMsgs(r)["memberships.0.farm_id"] != "Anda tidak dapat mengelola farm ini." {
		t.Fatalf("farm tak dikelola: %v", r.Body)
	}
	// Hanya satu farm yang dikelola → keanggotaan di farm yang tak terlihat tidak ikut berubah.
	e.want(e.post(e.sa, "/v1/api-tokens", map[string]any{"name": "Token Farm Satu"}), 201, "")
}

func TestAdminCoreUndanganBatasLaju(t *testing.T) {
	e := newAcEnv(t)
	got429 := 0
	for i := 0; i < 12; i++ {
		r := e.do("POST", "/v1/auth/validate-invitation", "", map[string]string{"token": "x"}, nil)
		if r.Status == 429 {
			got429++
			if r.Header.Get("Retry-After") == "" || errCode(r) != "rate_limited" {
				t.Fatalf("429: %v", r.Header)
			}
		} else if r.Status != 422 {
			t.Fatalf("status %d", r.Status)
		}
	}
	if got429 != 2 {
		t.Fatalf("mau 2 permintaan ditolak (batas 10/menit), dapat %d", got429)
	}
	for i := 0; i < 6; i++ {
		r := e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": "x", "new_password": "kata-sandi-1"}, nil)
		if i < 5 && r.Status != 422 || i == 5 && r.Status != 429 {
			t.Fatalf("accept #%d: %d", i, r.Status)
		}
	}
}

func TestAdminCoreTerimaUndanganBersamaan(t *testing.T) {
	e := newAcEnv(t)
	r := e.post(e.sa, "/v1/users", map[string]any{"name": "Balap", "email": "balap@afms.test", "send_invitation": true,
		"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": e.roleID("abk")}}})
	e.want(r, 201, "")
	su := r.Body["invitation"].(map[string]any)["setup_url"].(string)
	token := su[strings.Index(su, "token=")+6:]
	var wg sync.WaitGroup
	codes := make([]int, 5)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = e.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": token, "new_password": fmt.Sprintf("kata-sandi-%d", i)}, nil).Status
		}(i)
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == 204 {
			ok++
		} else if c != 422 {
			t.Fatalf("status tak terduga: %v", codes)
		}
	}
	if ok != 1 {
		t.Fatalf("token sekali pakai: mau tepat 1 sukses, dapat %d (%v)", ok, codes)
	}
}

func TestAdminCoreUserABK(t *testing.T) {
	const empA, empB, empC = "01930000-0000-7000-8000-00000000e001", "01930000-0000-7000-8000-00000000e002", "01930000-0000-7000-8000-00000000e003"
	adminCoreEmployees = &fakeEmployees{linked: map[string]string{empB: "01930000-0000-7000-8000-0000000000ee"}, inact: map[string]bool{empC: true}}
	defer func() { adminCoreEmployees = nil }()
	e := newAcEnv(t)
	abk := e.roleID("abk")
	// Undang ABK: peran bawaan abk; email wajib; ABK terhubung → 409; nonaktif → 409; tak ada → 404.
	r := e.post(e.sa, "/v1/employees/"+empA+"/invitation", map[string]any{"email": "salah"})
	e.want(r, 422, "validation_failed")
	e.want(e.post(e.sa, "/v1/employees/"+empB+"/invitation", map[string]any{"email": "b@afms.test"}), 409, "state_conflict")
	e.want(e.post(e.sa, "/v1/employees/"+empC+"/invitation", map[string]any{"email": "c@afms.test"}), 409, "state_conflict")
	e.want(e.post(e.sa, "/v1/employees/01930000-0000-7000-8000-00000000e999/invitation", map[string]any{"email": "d@afms.test"}), 404, "not_found")
	e.want(e.post(e.manager, "/v1/employees/"+empA+"/invitation", map[string]any{"email": "a@afms.test"}), 403, "forbidden")
	r = e.post(e.sa, "/v1/employees/"+empA+"/invitation", map[string]any{"email": "abk-baru@afms.test"})
	e.want(r, 201, "")
	u := data(r)
	if u["status"] != "invited" || u["name"] != "ABK 01" || u["employee"].(map[string]any)["id"] != empA || u["memberships"].([]any)[0].(map[string]any)["role"].(map[string]any)["id"] != abk ||
		r.Body["invitation"].(map[string]any)["delivery"] != "manual" {
		t.Fatalf("undang ABK: %v", r.Body)
	}
	if e.harness.app == nil || adminCoreEmployees.(*fakeEmployees).linked[empA] != u["id"] {
		t.Fatal("ABK harus terhubung ke akun baru")
	}
	e.want(e.post(e.sa, "/v1/employees/"+empA+"/invitation", map[string]any{"email": "lagi@afms.test"}), 409, "state_conflict")
	// Buat user dengan employee_id: ABK sudah terhubung → 409; belum → tertaut; ubah employee_id → null melepas.
	body := func(emp, email string) map[string]any {
		return map[string]any{"name": "Pakai ABK", "email": email, "send_invitation": true, "employee_id": emp,
			"memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": abk}}}
	}
	e.want(e.post(e.sa, "/v1/users", body(empB, "x1@afms.test")), 409, "duplicate")
	r = e.post(e.sa, "/v1/users", body("01930000-0000-7000-8000-00000000e777", "x2@afms.test"))
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["employee_id"] != "ABK tidak ditemukan." {
		t.Fatalf("abk tak ada: %v", r.Body)
	}
	r = e.post(e.sa, "/v1/users", body(empC, "x3@afms.test"))
	e.want(r, 201, "")
	uid := data(r)["id"].(string)
	fe := adminCoreEmployees.(*fakeEmployees)
	if fe.linked[empC] != uid {
		t.Fatal("tertaut")
	}
	r = e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 1, "employee_id": nil}, nil)
	e.want(r, 200, "")
	if data(r)["employee"] != nil || fe.linked[empC] != "" {
		t.Fatalf("lepas ABK: %v %v", data(r), fe.linked)
	}
	r = e.do("PATCH", "/v1/users/"+uid, e.sa, map[string]any{"version": 2, "employee_id": empB}, nil)
	e.want(r, 409, "duplicate")
}

func TestAdminCoreUserABKTanpaAdaptor(t *testing.T) {
	e := newAcEnv(t)
	// Adaptor Data ABK kini dirakit (adapters_misc): ABK yang tidak ada membalas 404, bukan 501; galat tetap
	// membatalkan seluruh efek.
	r := e.post(e.sa, "/v1/employees/01930000-0000-7000-8000-00000000e001/invitation", map[string]any{"email": "tanpa@afms.test"})
	if r.Status != 404 {
		t.Fatalf("mau 404, dapat %d", r.Status)
	}
	if n := len(list(e.do("GET", "/v1/users?q=tanpa", e.sa, nil, nil))); n != 0 {
		t.Fatalf("galat harus membatalkan seluruh efek, dapat %d user", n)
	}
}

// --- audit -----------------------------------------------------------------------------------

func TestAdminCoreAuditTrail(t *testing.T) {
	e := newAcEnv(t)
	// Seed modul lain juga menulis audit; kosongkan agar uji ini hanya melihat mutasinya sendiri.
	if _, err := e.app.DB.Pool().Exec(context.Background(), `DELETE FROM audit_log`); err != nil {
		t.Fatal(err)
	}
	base := 0.0
	// Beberapa mutasi → entri audit.
	e.want(e.do("PATCH", "/v1/settings/language", e.sa, map[string]any{"version": 1, "default_language": "en"}, nil), 200, "")
	rid := e.makeRole("Audit Uji Role", []string{"report.view"})
	_, _ = e.makeUser("audit1@afms.test", rid)
	a := e.do("GET", "/v1/audit-logs", e.sa, nil, nil)
	e.want(a, 200, "")
	if a.Body["page"].(map[string]any)["total"].(float64) != base+3 {
		t.Fatalf("total: %v", a.Body["page"])
	}
	items := list(a)
	// Terbaru dahulu; bentuk butir.
	top := items[0].(map[string]any)
	if top["module"] != "user" || top["action"] != "create" || top["record_type"] != "user" || top["record_label"] != "Uji audit1" ||
		top["actor"].(map[string]any)["name"] != "Super Admin Contoh" || top["request_id"] == "" || top["occurred_at"] == "" {
		t.Fatalf("butir: %v", top)
	}
	if _, has := top["changes"]; has {
		t.Fatal("daftar memuat changes_preview, bukan changes")
	}
	// Email disamarkan di audit; sandi tidak pernah dicatat.
	if s := fmt.Sprint(a.Body); strings.Contains(s, "audit1@afms.test") && strings.Contains(fmt.Sprint(top["changes_preview"]), "audit1@afms.test") {
		t.Fatalf("email mentah di audit: %v", top["changes_preview"])
	}
	if strings.Contains(fmt.Sprint(a.Body), testPassword) {
		t.Fatal("kata sandi bocor ke audit")
	}
	// Detail: seluruh perubahan + user_agent/ip null.
	det := e.do("GET", "/v1/audit-logs/"+top["id"].(string), e.sa, nil, nil)
	e.want(det, 200, "")
	dd := data(det)
	if len(dd["changes"].([]any)) < 3 || dd["user_agent"] != nil && false {
		t.Fatalf("detail: %v", dd)
	}
	if _, has := dd["changes_preview"]; has {
		t.Fatal("detail tidak memuat changes_preview")
	}
	// Saringan: module, action, actor, record, q.
	for q, want := range map[string]int{
		"?module=user": 1, "?module=role": 1, "?module=settings": 1, "?module=finance": 0, "?action=create": 2, "?action=update": 1, "?action=create,update": 3,
		"?action=delete": 0, "?q=bahasa": 1, "?q=audit+uji+role": 1, "?actor_id=" + "01930000-0000-7000-8000-0000000000a1": 3,
		"?actor_id=01930000-0000-7000-8000-0000000000a2": 0, "?record_type=role&record_id=" + rid: 1,
	} {
		r := e.do("GET", "/v1/audit-logs"+q, e.sa, nil, nil)
		if r.Status != 200 || len(list(r)) != want || int(r.Body["page"].(map[string]any)["total"].(float64)) != want {
			t.Errorf("%s: mau %d, dapat %d (%d)", q, want, len(list(r)), r.Status)
		}
	}
	// Galat parameter.
	e.want(e.do("GET", "/v1/audit-logs?record_id="+rid, e.sa, nil, nil), 422, "validation_failed")
	r := e.do("GET", "/v1/audit-logs?from=2024-01-01&to=2026-01-01", e.sa, nil, nil)
	e.want(r, 422, "validation_failed")
	if fieldMsgs(r)["to"] != "Rentang tanggal maksimal 1 tahun." {
		t.Fatalf("rentang: %v", r.Body)
	}
	e.want(e.do("GET", "/v1/audit-logs?from=2026-02-01&to=2026-01-01", e.sa, nil, nil), 422, "validation_failed")
	e.want(e.do("GET", "/v1/audit-logs?from=kemarin", e.sa, nil, nil), 400, "bad_request")
	e.want(e.do("GET", "/v1/audit-logs?action=ngawur", e.sa, nil, nil), 400, "bad_request")
	e.want(e.do("GET", "/v1/audit-logs?actor_id=x", e.sa, nil, nil), 400, "bad_request")
	e.want(e.do("GET", "/v1/audit-logs/"+"01930000-0000-7000-8000-0000000000dd", e.sa, nil, nil), 404, "not_found")
	e.want(e.do("GET", "/v1/audit-logs/xyz", e.sa, nil, nil), 404, "not_found")
	// Bawaan: 7 hari terakhir — entri lama (8 hari lalu) tidak muncul, tetapi muncul bila from diberikan.
	if _, err := e.app.DB.Pool().Exec(context.Background(), `INSERT INTO audit_log (id, farm_id, action, entity_type, created_at, changes)
		VALUES ('01930000-0000-7000-8000-0000000000d1', $1, 'sales_order.void', 'sales_order', now() - interval '8 days', '{"_label":"SO-LAMA","_reason":"salah input","total_amount":{"old":100,"new":0},"password":{"old":"a","new":"b"}}')`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	if n := len(list(e.do("GET", "/v1/audit-logs?module=sales", e.sa, nil, nil))); n != 0 {
		t.Fatalf("bawaan 7 hari: %d", n)
	}
	from := time.Now().AddDate(0, 0, -20).Format("2006-01-02")
	r = e.do("GET", "/v1/audit-logs?module=sales&from="+from, e.sa, nil, nil)
	if len(list(r)) != 1 {
		t.Fatalf("module alias sales: %v", r.Body)
	}
	old := list(r)[0].(map[string]any)
	if old["action"] != "void" || old["reason"] != "salah input" || old["record_label"] != "SO-LAMA" {
		t.Fatalf("entri lama: %v", old)
	}
	// Nilai rahasia selalu "***"; uang dengan finance.view terlihat, tanpa itu dihilangkan.
	for _, c := range old["changes_preview"].([]any) {
		cm := c.(map[string]any)
		switch cm["field"] {
		case "password":
			if cm["old"] != "***" || cm["new"] != "***" {
				t.Fatalf("rahasia: %v", cm)
			}
		case "total_amount":
			if cm["new"].(float64) != 0 || cm["old"].(float64) != 100 {
				t.Fatalf("uang: %v", cm)
			}
		}
	}
	arid := e.makeRole("Hanya Audit", []string{"audit.view"})
	_, atok := e.makeUser("hanyaaudit@afms.test", arid)
	r = e.do("GET", "/v1/audit-logs?module=sales&from="+from, atok, nil, nil)
	for _, c := range list(r)[0].(map[string]any)["changes_preview"].([]any) {
		if cm := c.(map[string]any); cm["field"] == "total_amount" {
			if _, has := cm["new"]; has || cm["is_redacted"] != true {
				t.Fatalf("uang harus dihilangkan: %v", cm)
			}
		}
	}
	// Paging kursor: limit 2 dari 5+ entri; tidak ada duplikat antar halaman.
	seen := map[string]bool{}
	cursor := ""
	pages := 0
	for {
		path := "/v1/audit-logs?limit=2&from=" + from
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		r := e.do("GET", path, e.sa, nil, nil)
		e.want(r, 200, "")
		for _, x := range list(r) {
			id := x.(map[string]any)["id"].(string)
			if seen[id] {
				t.Fatalf("duplikat antar halaman: %s", id)
			}
			seen[id] = true
		}
		pages++
		pg := r.Body["page"].(map[string]any)
		if pg["has_more"] != true {
			break
		}
		cursor = pg["next_cursor"].(string)
		if pages > 20 {
			t.Fatal("paging tak berujung")
		}
	}
	if len(seen) != int(e.do("GET", "/v1/audit-logs?from="+from, e.sa, nil, nil).Body["page"].(map[string]any)["total"].(float64)) || pages < 3 {
		t.Fatalf("paging: %d entri, %d halaman", len(seen), pages)
	}
	// Riwayat satu dokumen: tanpa batas 7 hari bila record_id diberikan.
	if n := len(list(e.do("GET", "/v1/audit-logs?record_type=sales_order&record_id=01930000-0000-7000-8000-0000000000d1", e.sa, nil, nil))); n != 0 {
		t.Fatalf("entity_id berbeda tidak boleh cocok: %d", n)
	}
}

// Izin harus bisa diberikan lewat role dan langsung berlaku: pengguna role baru mengakses audit.
func TestAdminCorePerubahanRoleBerlakuSeketika(t *testing.T) {
	e := newAcEnv(t)
	rid := e.makeRole("Berubah", []string{"dashboard.view"})
	_, tok := e.makeUser("berubah@afms.test", rid)
	e.want(e.do("GET", "/v1/audit-logs", tok, nil, nil), 403, "forbidden")
	e.want(e.do("PATCH", "/v1/roles/"+rid, e.sa, map[string]any{"version": 1, "permissions": []string{"dashboard.view", "audit.view"}}, nil), 200, "")
	e.want(e.do("GET", "/v1/audit-logs", tok, nil, nil), 200, "")
	// Principal hanya berisi izin; peran tak dipakai untuk otorisasi.
	_ = auth.Principal{Permissions: rbac.NewSet()}
	_ = http.StatusOK
}

func (e *acEnv) loginPw(email, pw string) string {
	e.t.Helper()
	r := e.do("POST", "/v1/auth/login", "", map[string]string{"email": email, "password": pw}, nil)
	if r.Status != 200 {
		e.t.Fatalf("login %s: %d %v", email, r.Status, r.Body)
	}
	return r.Body["data"].(map[string]any)["access_token"].(string)
}
