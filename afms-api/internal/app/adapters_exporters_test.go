package app

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/admintools"
	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

// Uji adaptor exporter/peringatan/koreksi pendapatan. Memakai testdb.NewIntegration (FK lintas domain utuh = skema
// produksi) dan data seed dev. Semua pengenal berawalan "aex".

var aexIdem atomic.Int64

// aexNewHarness merakit aplikasi penuh di atas basis data berFK utuh.
func aexNewHarness(t *testing.T) *harness {
	t.Helper()
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, app: a}
}

func (h *harness) aexExec(sql string, args ...any) {
	h.t.Helper()
	if _, err := h.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		h.t.Fatalf("SQL uji: %v\n%s", err, sql)
	}
}

func (h *harness) aexScalar(sql string, args ...any) string {
	h.t.Helper()
	var s string
	if err := h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		h.t.Fatalf("SQL uji: %v\n%s", err, sql)
	}
	return s
}

// aexUser membuat peran + akun dengan izin tertentu; mengembalikan token.
func (h *harness) aexUser(code string, perms ...string) string {
	h.t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		h.t.Fatal(err)
	}
	roleID, uid := id.New(), id.New()
	h.aexExec(`INSERT INTO roles (id, code, label, can_manage_on_web) VALUES ($1, $2, $2, true)`, roleID, code)
	h.aexExec(`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`, uid, "Uji "+code, code+"@afms.test", hash)
	h.aexExec(`INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)`, DevFarmID, uid, roleID)
	for _, p := range perms {
		h.aexExec(`INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, roleID, p)
	}
	return h.login(code + "@afms.test")
}

func (h *harness) aexPost(path, token string, body any) resp {
	h.t.Helper()
	return h.do("POST", path, token, body, map[string]string{"Idempotency-Key": fmt.Sprintf("aex-%d", aexIdem.Add(1))})
}

func aexDownload(t *testing.T, rawURL string) (string, int) {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	AdminToolsFileHandler.ServeHTTP(rec, httptest.NewRequest("GET", u.RequestURI(), nil))
	return rec.Body.String(), rec.Code
}

func aexParseCSV(t *testing.T, body string) [][]string {
	t.Helper()
	if !strings.HasPrefix(body, "\xEF\xBB\xBF") {
		t.Fatalf("CSV harus ber-BOM: %q", body[:min(20, len(body))])
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\xEF\xBB\xBF"))).ReadAll()
	if err != nil {
		t.Fatalf("CSV tidak valid: %v", err)
	}
	return rows
}

// aexExportCSV mengekspor sinkron dan mengembalikan seluruh baris CSV (baris 0 = judul kolom).
func (h *harness) aexExportCSV(tok string, body map[string]any) [][]string {
	h.t.Helper()
	body["format"] = "csv"
	r := h.aexPost("/v1/exports", tok, body)
	want(h.t, r, 201, "")
	text, code := aexDownload(h.t, atData(r)["url"].(string))
	if code != 200 {
		h.t.Fatalf("unduh: %d", code)
	}
	rows := aexParseCSV(h.t, text)
	if int(atData(r)["row_count"].(float64)) != len(rows)-1 {
		h.t.Fatalf("row_count %v != %d baris data", atData(r)["row_count"], len(rows)-1)
	}
	return rows
}

func aexHas(header []string, name string) bool {
	for _, h := range header {
		if h == name {
			return true
		}
	}
	return false
}

func aexColIdx(t *testing.T, header []string, name string) int {
	t.Helper()
	for i, h := range header {
		if h == name {
			return i
		}
	}
	t.Fatalf("kolom %q tidak ada di %v", name, header)
	return -1
}

func aexHasMoney(header []string) bool {
	for _, h := range header {
		if strings.Contains(h, "(Rp)") {
			return true
		}
	}
	return false
}

// --- registri ----------------------------------------------------------------------------------------------------

func TestAexSemuaResourceTerdaftar(t *testing.T) {
	h := aexNewHarness(t)
	got := AdminToolsExporters.Resources()
	var wantRes []string
	for r := range admintools.ExportResources {
		wantRes = append(wantRes, r)
	}
	sort.Strings(wantRes)
	if strings.Join(got, ",") != strings.Join(wantRes, ",") {
		t.Fatalf("exporter terdaftar %v, mau %v", got, wantRes)
	}
	for _, r := range got {
		e := AdminToolsExporters.Get(r)
		if e.ViewPermission() == "" || len(e.FilterNames()) == 0 {
			t.Errorf("%s: izin/saringan kosong", r)
		}
	}
	if len(AdminToolsWarnings) != 1 || AdminToolsRevenue == nil {
		t.Fatalf("peringatan/koreksi tidak terpasang: %v %v", AdminToolsWarnings, AdminToolsRevenue)
	}
	// Perakitan ulang (uji lain) membangun registri baru, bukan menambah (tanpa panic duplikat).
	_ = h
	aexNewHarness(t)
}

// Setiap resource (dan tiap dataset master_data) menghasilkan CSV dan XLSX sah untuk peran berizin penuh.
func TestAexSemuaResourceCSVDanXLSX(t *testing.T) {
	h := aexNewHarness(t)
	sa := h.login("superadmin@afms.test")
	for res := range admintools.ExportResources {
		if res == "master_data" || res == "profitability" {
			continue
		}
		filters := map[string]any{}
		switch res {
		case "livestock_intakes", "livestock_exits", "stock_purchases", "expenses", "revenues":
			filters["period"] = "all"
		}
		rows := h.aexExportCSV(sa, map[string]any{"resource": res, "filters": filters})
		if len(rows[0]) < 3 {
			t.Errorf("%s: kolom terlalu sedikit %v", res, rows[0])
		}
		r := h.aexPost("/v1/exports", sa, map[string]any{"resource": res, "format": "xlsx", "filters": filters})
		want(t, r, 201, "")
		body, code := aexDownload(t, atData(r)["url"].(string))
		if code != 200 || !strings.HasPrefix(body, "PK") {
			t.Errorf("%s xlsx: %d %q", res, code, body[:min(8, len(body))])
		}
	}
	rows := h.aexExportCSV(sa, map[string]any{"resource": "profitability", "filters": map[string]any{"period": "all", "view": "product"}})
	if rows[0][0] != "Produk" {
		t.Fatalf("profitabilitas produk: %v", rows[0])
	}
	// Setiap dataset Master Data harus dikenal ekspor: tombol Export Excel tampil di semua halamannya.
	cat := h.do("GET", "/v1/master-data", sa, nil, nil)
	keys, _ := cat.Body["data"].([]any)
	if len(keys) != len(admintools.DatasetKeys) {
		t.Errorf("katalog %d dataset, ekspor mengenal %d", len(keys), len(admintools.DatasetKeys))
	}
	for _, k := range keys {
		if key, _ := k.(map[string]any)["key"].(string); !admintools.DatasetKeys[key] {
			t.Errorf("dataset %q tidak dikenal ekspor", key)
		}
	}
	svc := h.aexExportCSV(sa, map[string]any{"resource": "master_data", "dataset": "sales-services", "filters": map[string]any{"kind": "fertilizer"}})
	if len(svc) != 2 || strings.Join(svc[1], "|") != "JSA-002|Pupuk Kandang (Kohe)|Pupuk|karung|Aktif" {
		t.Errorf("ekspor jasa: %v", svc)
	}
	implemented, deferred := 0, 0
	for key := range admintools.DatasetKeys {
		r := h.aexPost("/v1/exports", sa, map[string]any{"resource": "master_data", "dataset": key, "format": "csv"})
		switch r.Status {
		case 201:
			implemented++
		case 501:
			deferred++
		default:
			t.Errorf("master_data/%s: %d %v", key, r.Status, r.Body)
		}
	}
	if implemented != 17 || deferred != 7 {
		t.Fatalf("dataset: %d tersedia, %d menunggu tabel masterdata (mau 17/7)", implemented, deferred)
	}
}

// --- livestock ---------------------------------------------------------------------------------------------------

func TestAexLivestockKolomBarisSaringan(t *testing.T) {
	h := aexNewHarness(t)
	h.aexExec(`UPDATE livestock SET purchase_price_amount = 2500000 WHERE farm_id = $1 AND eartag = 'DMB-0090'`, DevFarmID)
	h.aexExec(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount, livestock_id) SELECT $2, $1, 'BIAYA-2026-11-9001', '2026-11-05', 'manual', $3, 180000, id FROM livestock WHERE farm_id = $1 AND eartag = 'DMB-0090'`,
		DevFarmID, id.New(), DevCategoryOperational)
	sa := h.login("superadmin@afms.test")
	all := h.aexExportCSV(sa, map[string]any{"resource": "livestock"})
	if len(all) != 13 {
		t.Fatalf("seed 12 ternak → 13 baris, dapat %d", len(all))
	}
	hd := all[0]
	for _, c := range []string{"Eartag", "Kelamin", "Ras", "Status", "Kondisi", "Kandang", "Blok", "Bobot Awal (kg)", "Bobot Terakhir (kg)", "Harga Beli (Rp)", "Akumulasi Biaya (Rp)"} {
		aexColIdx(t, hd, c)
	}
	var row []string
	for _, r := range all[1:] {
		if r[aexColIdx(t, hd, "Eartag")] == "DMB-0090" {
			row = r
		}
	}
	if row == nil || row[aexColIdx(t, hd, "Kelamin")] != "Betina" || row[aexColIdx(t, hd, "Bobot Awal (kg)")] != "18.0" ||
		row[aexColIdx(t, hd, "Bobot Terakhir (kg)")] != "26.0" || row[aexColIdx(t, hd, "Harga Beli (Rp)")] != "2500000" ||
		row[aexColIdx(t, hd, "Akumulasi Biaya (Rp)")] != "180000" || row[aexColIdx(t, hd, "Kandang")] != "Kandang 1" {
		t.Fatalf("baris DMB-0090: %v", row)
	}

	// Saringan = query daftar: kelamin, q, urutan, selection_ids menggantikan saringan.
	fem := h.aexExportCSV(sa, map[string]any{"resource": "livestock", "filters": map[string]any{"sex": "female", "sort": "-last_weight_g"}})
	if len(fem) != 5 || fem[1][aexColIdx(t, hd, "Bobot Terakhir (kg)")] != "41.0" {
		t.Fatalf("female: %d baris, urut %v", len(fem), fem[1])
	}
	one := h.aexExportCSV(sa, map[string]any{"resource": "livestock", "filters": map[string]any{"q": "0100", "condition": "healthy,sick"}})
	if len(one) != 2 || one[1][0] != "DMB-0100" {
		t.Fatalf("q: %v", one)
	}
	selID := h.aexScalar(`SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = 'DMB-0095'`, DevFarmID)
	sel := h.aexExportCSV(sa, map[string]any{"resource": "livestock", "filters": map[string]any{"sex": "female"}, "selection_ids": []string{selID}})
	if len(sel) != 2 || sel[1][0] != "DMB-0095" {
		t.Fatalf("selection_ids harus menggantikan saringan: %v", sel)
	}
	// Ternak farm lain tidak pernah ikut (lingkup farm).
	other := id.New()
	h.aexExec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Lain', 'FL')`, other)
	h.aexExec(`INSERT INTO livestock (id, farm_id, eartag, sex, origin, entry_date, initial_weight_g, pen_id) SELECT $1, $2, 'ZZ-0001', 'male', 'purchase', '2026-11-01', 10000, pen_id FROM livestock LIMIT 1`, id.New(), other)
	if again := h.aexExportCSV(sa, map[string]any{"resource": "livestock"}); len(again) != 13 {
		t.Fatalf("ternak farm lain bocor: %d", len(again))
	}
}

// --- uang hilang untuk peran tanpa izin ----------------------------------------------------------------------------

func TestAexUangHilangTanpaIzin(t *testing.T) {
	h := aexNewHarness(t)
	cust := h.aexScalar(`SELECT id::text FROM customers WHERE farm_id = $1 ORDER BY name LIMIT 1`, DevFarmID)
	inv := id.New()
	h.aexExec(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-2026-11-9001', 'partially_paid', $3, '2026-11-02', '2026-11-09', 5000000, 5000000, 2000000, 'lima juta rupiah', 'live_animal')`, inv, DevFarmID, cust)
	h.aexExec(`INSERT INTO payments (id, farm_id, number, invoice_id, customer_id, payment_date, method, amount, outcome, reference_number)
		VALUES ($1, $2, 'BAYAR-2026-11-9001', $3, $4, '2026-11-03', 'transfer', 2000000, 'partial', 'TRF-9001')`, id.New(), DevFarmID, inv, cust)
	h.aexExec(`UPDATE livestock SET purchase_price_amount = 1000000 WHERE farm_id = $1`, DevFarmID)

	// Peran seperti ABK: boleh lihat & ekspor, tanpa finance.view / master.view → TIDAK ada kolom uang.
	abkLike := h.aexUser("abk-ekspor", "export.run", "livestock.view", "feed.view", "invoice.view", "payment.view", "audit.view")
	money := h.login("superadmin@afms.test")
	for _, c := range []struct {
		res     string
		filters map[string]any
		moneyHd string
	}{
		{"livestock", nil, "Harga Beli (Rp)"},
		{"livestock_intakes", map[string]any{"period": "all"}, "Harga Beli (Rp)"},
		{"stock_items", nil, "Nilai Stok (Rp)"},
		{"invoices", nil, "Total (Rp)"},
		{"payments", nil, "Nominal (Rp)"},
	} {
		with := h.aexExportCSV(money, map[string]any{"resource": c.res, "filters": c.filters})
		without := h.aexExportCSV(abkLike, map[string]any{"resource": c.res, "filters": c.filters})
		if !aexHas(with[0], c.moneyHd) {
			t.Errorf("%s: peran berizin uang harus punya %q: %v", c.res, c.moneyHd, with[0])
		}
		if aexHasMoney(without[0]) || aexHas(without[0], "Harga Beli (Rp)") {
			t.Errorf("%s: peran tanpa izin uang menerima kolom uang: %v", c.res, without[0])
		}
		if len(with) != len(without) {
			t.Errorf("%s: jumlah baris berbeda (%d vs %d)", c.res, len(with), len(without))
		}
		// Tidak ada nominal di isi sel maupun.
		for _, r := range without[1:] {
			for _, cell := range r {
				if cell == "2500000" || cell == "5000000" || cell == "2000000" || cell == "1000000" {
					t.Errorf("%s: nominal bocor di sel %q", c.res, cell)
				}
			}
		}
	}
	// master.view memberi uang modul stok (finance.view ATAU master.view).
	master := h.aexUser("master-ekspor", "export.run", "feed.view", "master.view")
	if hd := h.aexExportCSV(master, map[string]any{"resource": "stock_items"})[0]; !aexHas(hd, "Nilai Stok (Rp)") {
		t.Errorf("master.view harus melihat nilai stok: %v", hd)
	}
	// Resource yang uangnya inheren menuntut izin lihat: tanpa finance.view → 403.
	for _, res := range []string{"expenses", "revenues", "profitability"} {
		want(t, h.aexPost("/v1/exports", abkLike, map[string]any{"resource": res, "format": "csv"}), 403, "forbidden")
	}
	// Audit: nilai uang pada changes disamarkan tanpa finance.view.
	h.aexExec(`INSERT INTO audit_log (id, farm_id, user_id, action, entity_type, changes) VALUES ($1, $2, (SELECT id FROM users WHERE email = 'superadmin@afms.test'), 'invoice.update', 'invoice',
		'{"total_amount": {"old": 111000, "new": 222000}, "due_date": {"old": "2026-11-10", "new": "2026-11-17"}, "_label": "INV-2026-11-9001"}'::jsonb)`, id.New(), DevFarmID)
	redacted := h.aexExportCSV(abkLike, map[string]any{"resource": "audit_logs"})
	full := h.aexExportCSV(money, map[string]any{"resource": "audit_logs"})
	find := func(rows [][]string) string {
		for _, r := range rows[1:] {
			if r[5] == "INV-2026-11-9001" {
				return r[6]
			}
		}
		return ""
	}
	if got := find(redacted); strings.Contains(got, "111000") || strings.Contains(got, "222000") || !strings.Contains(got, "(disamarkan)") || !strings.Contains(got, "2026-11-17") {
		t.Fatalf("audit tanpa finance.view: %q", got)
	}
	if got := find(full); !strings.Contains(got, "111000 → 222000") {
		t.Fatalf("audit dengan finance.view: %q", got)
	}
}

// --- izin lihat & validasi saringan ---------------------------------------------------------------------------------

func TestAexIzinDanValidasiSaringan(t *testing.T) {
	h := aexNewHarness(t)
	sa := h.login("superadmin@afms.test")
	onlyExport := h.aexUser("hanya-ekspor", "export.run")
	for res := range admintools.ExportResources {
		body := map[string]any{"resource": res, "format": "csv"}
		if res == "master_data" {
			body["dataset"] = "pens"
		}
		want(t, h.aexPost("/v1/exports", onlyExport, body), 403, "forbidden")
	}
	// ABK dev tidak punya export.run (ditolak router).
	want(t, h.aexPost("/v1/exports", h.login("abk@afms.test"), map[string]any{"resource": "livestock", "format": "csv"}), 403, "forbidden")

	bad := func(body map[string]any, field string) {
		t.Helper()
		body["format"] = "csv"
		r := h.aexPost("/v1/exports", sa, body)
		want(t, r, 422, "validation_failed")
		if _, ok := atFieldMsgs(r)[field]; !ok {
			t.Errorf("mau galat di %q: %v", field, r.Body)
		}
	}
	bad(map[string]any{"resource": "livestock", "filters": map[string]any{"warna": "x"}}, "filters.warna")            // nama tak dikenal
	bad(map[string]any{"resource": "livestock", "filters": map[string]any{"sex": "x"}}, "filters.sex")                // enum salah
	bad(map[string]any{"resource": "livestock", "filters": map[string]any{"pen_id": "bukan-uuid"}}, "filters.pen_id") // UUID salah
	bad(map[string]any{"resource": "livestock", "filters": map[string]any{"is_quarantined": "mungkin"}}, "filters.is_quarantined")
	bad(map[string]any{"resource": "expenses", "filters": map[string]any{"period": "kemarin"}}, "filters.period")
	bad(map[string]any{"resource": "expenses", "filters": map[string]any{"period": "custom", "from": "2026-11-10", "to": "2026-11-01"}}, "filters.period")
	bad(map[string]any{"resource": "weighings", "filters": map[string]any{"date": "2999-01-01"}}, "filters.date")
	bad(map[string]any{"resource": "master_data", "dataset": "pens", "filters": map[string]any{"warehouse_id": id.New()}}, "filters.warehouse_id") // saringan milik dataset lain
	bad(map[string]any{"resource": "master_data", "dataset": "warehouses", "filters": map[string]any{"type": "gudang"}}, "filters.type")
	bad(map[string]any{"resource": "profitability", "filters": map[string]any{"view": "semua"}}, "filters.view")
}

// --- saringan & isi per resource -------------------------------------------------------------------------------------

func TestAexIsiDanSaringanPerResource(t *testing.T) {
	h := aexNewHarness(t)
	sa := h.login("superadmin@afms.test")
	cust := h.aexScalar(`SELECT id::text FROM customers WHERE farm_id = $1 ORDER BY name LIMIT 1`, DevFarmID)
	today := httpx.FormatDate(aexToday())

	// Biaya: dua kelompok, satu void.
	cat2 := id.New()
	h.aexExec(`INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, 'Pakan Uji', 'feed')`, cat2, DevFarmID)
	h.aexExec(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount, description) VALUES
		($1, $3, 'BIAYA-2026-11-9101', $4, 'manual', $5, 700000, 'Beli konsentrat'),
		($2, $3, 'BIAYA-2026-11-9102', $4, 'manual', $6, 150000, 'Bensin angkut')`, id.New(), id.New(), DevFarmID, today, cat2, DevCategoryOperational)
	h.aexExec(`UPDATE expenses SET status = 'void', void_reason = 'salah input' WHERE number = 'BIAYA-2026-11-9102'`)
	ex := h.aexExportCSV(sa, map[string]any{"resource": "expenses"})
	if len(ex) != 3 || ex[1][aexColIdx(t, ex[0], "Nomor")] != "BIAYA-2026-11-9102" && ex[1][aexColIdx(t, ex[0], "Nomor")] != "BIAYA-2026-11-9101" {
		t.Fatalf("biaya bulan ini: %v", ex)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "expenses", "filters": map[string]any{"group": "feed"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Nominal (Rp)")] != "700000" || r[1][aexColIdx(t, r[0], "Kelompok")] != "Pakan" {
		t.Fatalf("group=feed: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "expenses", "filters": map[string]any{"status": "void", "q": "bensin"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Alasan Pembatalan")] != "salah input" {
		t.Fatalf("void+q: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "expenses", "filters": map[string]any{"period": "last_month"}}); len(r) != 1 {
		t.Fatalf("bulan lalu seharusnya kosong: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "expenses", "filters": map[string]any{"sort": "amount"}}); r[1][aexColIdx(t, r[0], "Nominal (Rp)")] != "150000" {
		t.Fatalf("sort=amount: %v", r)
	}

	// Pendapatan (seed manual bulan Nov 2026 + satu void).
	h.aexExec(`INSERT INTO revenues (id, farm_id, number, date, status, source, party_name, category_name, total_amount, void_reason) VALUES ($1, $2, 'REV-2026-11-9101', $3, 'void', 'manual', 'Pihak X', 'Lain-lain', 10000, 'batal')`, id.New(), DevFarmID, today)
	rv := h.aexExportCSV(sa, map[string]any{"resource": "revenues", "filters": map[string]any{"period": "all"}})
	if len(rv) != 3 {
		t.Fatalf("pendapatan: %v", rv)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "revenues", "filters": map[string]any{"period": "all", "status": "posted"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Pihak")] != "Pemasukan lain" || r[1][aexColIdx(t, r[0], "Total (Rp)")] != "350000" {
		t.Fatalf("revenues posted: %v", r)
	}

	// Invoice & pembayaran.
	inv1, inv2 := id.New(), id.New()
	h.aexExec(`INSERT INTO invoices (id, farm_id, number, status, customer_id, invoice_date, due_date, subtotal_amount, total_amount, paid_amount, amount_in_words, sale_type, customer_po) VALUES
		($1, $3, 'INV-2026-10-9201', 'unpaid', $4, '2026-10-01', '2026-10-08', 900000, 900000, 0, 'x', 'live_animal', 'PO-77'),
		($2, $3, 'INV-2026-11-9202', 'paid', $4, '2026-11-01', '2026-11-08', 400000, 400000, 400000, 'x', 'live_animal', NULL)`, inv1, inv2, DevFarmID, cust)
	h.aexExec(`INSERT INTO payments (id, farm_id, number, status, invoice_id, customer_id, payment_date, method, amount, outcome) VALUES
		($1, $3, 'BAYAR-2026-11-9201', 'posted', $4, $5, '2026-11-02', 'qris', 400000, 'full'),
		($2, $3, 'BAYAR-2026-11-9202', 'void', $4, $5, '2026-11-03', 'cash', 50000, 'partial')`, id.New(), id.New(), DevFarmID, inv2, cust)
	if r := h.aexExportCSV(sa, map[string]any{"resource": "invoices", "filters": map[string]any{"status": "overdue"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Status")] != "Jatuh Tempo" ||
		r[1][aexColIdx(t, r[0], "Sisa (Rp)")] != "900000" || r[1][aexColIdx(t, r[0], "No. PO Customer")] != "PO-77" {
		t.Fatalf("invoice overdue turunan: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "invoices", "filters": map[string]any{"has_outstanding": true, "q": "PO-77"}}); len(r) != 2 {
		t.Fatalf("has_outstanding(bool JSON)+q: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "invoices", "filters": map[string]any{"period": "custom", "from": "2026-11-01", "to": "2026-11-30", "customer_id": cust}}); len(r) != 2 || r[1][0] != "INV-2026-11-9202" {
		t.Fatalf("invoice periode custom: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "payments", "filters": map[string]any{"status": "void"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Metode")] != "Tunai" || r[1][aexColIdx(t, r[0], "Status")] != "Dibatalkan" {
		t.Fatalf("payments void: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "payments", "filters": map[string]any{"method": []string{"qris", "giro"}}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Invoice")] != "INV-2026-11-9202" {
		t.Fatalf("payments method (array): %v", r)
	}

	// Ternak keluar + timbang rutin + pembelian stok.
	lv := h.aexScalar(`SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = 'DMB-0091'`, DevFarmID)
	h.aexExec(`INSERT INTO livestock_exits (id, farm_id, number, livestock_id, category, source_type, source_number, customer_name, date, origin_pen_id, exit_weight_g)
		SELECT $1, $2, 'KELUAR-2026-11-9301', id, 'sold', 'invoice', 'INV-2026-11-9202', 'RM Sate', $4, pen_id, 31000 FROM livestock WHERE id = $3`, id.New(), DevFarmID, lv, today)
	if r := h.aexExportCSV(sa, map[string]any{"resource": "livestock_exits", "filters": map[string]any{"category": "sold"}}); len(r) != 2 || r[1][aexColIdx(t, r[0], "Eartag")] != "DMB-0091" ||
		r[1][aexColIdx(t, r[0], "Bobot Keluar (kg)")] != "31.0" || r[1][aexColIdx(t, r[0], "Kategori")] != "Terjual" || r[1][aexColIdx(t, r[0], "Dokumen Sumber")] != "INV-2026-11-9202" {
		t.Fatalf("exits: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "livestock_exits", "filters": map[string]any{"category": "dead,grant"}}); len(r) != 1 {
		t.Fatalf("exits kategori lain kosong: %v", r)
	}
	h.aexExec(`INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, officer_name, is_unusual) VALUES
		($1, $2, $3, $4, 'routine', 33000, 'Agus', false)`, id.New(), DevFarmID, lv, today)
	wg := h.aexExportCSV(sa, map[string]any{"resource": "weighings"})
	if len(wg) < 2 {
		t.Fatalf("timbang hari ini: %v", wg)
	}
	for _, r := range wg[1:] {
		if r[aexColIdx(t, wg[0], "Tanggal")] != today {
			t.Fatalf("bawaan = hari ini: %v", r)
		}
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "weighings", "filters": map[string]any{"date": "2026-01-01"}}); len(r) != 1 {
		t.Fatalf("tanggal lain kosong: %v", r)
	}
	item := h.aexScalar(`SELECT id::text FROM stock_items WHERE farm_id = $1 ORDER BY name LIMIT 1`, DevFarmID)
	supplier := h.aexScalar(`SELECT id::text FROM suppliers WHERE farm_id = $1 ORDER BY name LIMIT 1`, DevFarmID)
	user := h.aexScalar(`SELECT id::text FROM users WHERE email = 'superadmin@afms.test'`)
	pur := id.New()
	h.aexExec(`INSERT INTO stock_purchases (id, farm_id, delivery_date, invoice_no, supplier_id, payment_status, pic_id, total_amount) VALUES ($1, $2, $3, '0457', $4, 'unpaid', $5, 3000000)`, pur, DevFarmID, today, supplier, user)
	h.aexExec(`INSERT INTO stock_purchase_items (id, purchase_id, farm_id, item_id, position, qty, input_unit, unit_price, line_amount) VALUES ($1, $2, $3, $4, 1, 500, 'base', 6000, 3000000)`, id.New(), pur, DevFarmID, item)
	if r := h.aexExportCSV(sa, map[string]any{"resource": "stock_purchases", "filters": map[string]any{"status": "unpaid", "item_id": item}}); len(r) != 2 ||
		r[1][aexColIdx(t, r[0], "Total (Rp)")] != "3000000" || !strings.Contains(r[1][aexColIdx(t, r[0], "Item")], " 500 ") || r[1][aexColIdx(t, r[0], "Status Bayar")] != "Belum Dibayar" {
		t.Fatalf("purchases: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "stock_purchases", "filters": map[string]any{"status": "paid"}}); len(r) != 1 {
		t.Fatalf("purchases paid kosong: %v", r)
	}
	// Stok: bawaan hanya aktif; below_minimum; Masuk/Keluar mengikuti periode.
	si := h.aexExportCSV(sa, map[string]any{"resource": "stock_items"})
	if len(si) < 2 {
		t.Fatalf("stock_items: %v", si)
	}
	n := len(si)
	h.aexExec(`UPDATE stock_items SET status = 'inactive' WHERE id = $1`, item)
	if r := h.aexExportCSV(sa, map[string]any{"resource": "stock_items"}); len(r) != n-1 {
		t.Fatalf("nonaktif tidak boleh ikut: %d vs %d", len(r), n-1)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "stock_items", "filters": map[string]any{"status": "inactive,active", "period": "all"}}); len(r) != n {
		t.Fatalf("status=inactive,active: %d vs %d", len(r), n)
	}
	// Master data: filter tambahan per dataset + pencarian.
	if r := h.aexExportCSV(sa, map[string]any{"resource": "master_data", "dataset": "blocks", "filters": map[string]any{"pen_id": tkSid(101)}}); len(r) != 5 || r[1][aexColIdx(t, r[0], "Kandang")] != "Kandang 1" {
		t.Fatalf("blocks pen_id: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "master_data", "dataset": "pens", "filters": map[string]any{"q": "k2"}}); len(r) != 2 || r[1][0] != "K2" {
		t.Fatalf("pens q: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "master_data", "dataset": "breeds", "filters": map[string]any{"is_active": false}}); len(r) != 1 {
		t.Fatalf("breeds nonaktif: %v", r)
	}
	if r := h.aexExportCSV(sa, map[string]any{"resource": "master_data", "dataset": "farms"}); len(r) != 2 {
		t.Fatalf("farms (hanya yang dapat diakses): %v", r)
	}
	// Ternak masuk.
	if r := h.aexExportCSV(sa, map[string]any{"resource": "livestock_intakes", "filters": map[string]any{"period": "all", "origin": "purchase"}}); len(r) < 2 || !aexHas(r[0], "Kandang Penempatan") {
		t.Fatalf("intakes: %v", r)
	}
}

// --- pekerja latar: > 5.000 baris → Job, diproses StartAdminToolsWorker/RunOnce -----------------------------------------

func TestAexPermintaanBesarDiprosesPekerja(t *testing.T) {
	h := aexNewHarness(t)
	sa := h.login("superadmin@afms.test")
	h.aexExec(`INSERT INTO expenses (id, farm_id, number, date, source, category_id, amount, description)
		SELECT gen_random_uuid(), $1, 'BIAYA-2026-11-' || lpad((10000 + g)::text, 6, '0'), '2026-11-10', 'manual', $2, 1000 + g, 'massal ' || g FROM generate_series(1, 5100) g`, DevFarmID, DevCategoryOperational)

	r := h.aexPost("/v1/exports", sa, map[string]any{"resource": "expenses", "format": "csv", "filters": map[string]any{"period": "all"}})
	want(t, r, 202, "")
	jobID := atData(r)["id"].(string)
	if atData(r)["kind"] != "export" || atData(r)["status"] != "queued" {
		t.Fatalf("job: %v", atData(r))
	}
	// Peran tanpa finance.view tidak boleh membuat job ekspor biaya (izin diperiksa sebelum Job dibuat).
	want(t, h.aexPost("/v1/exports", h.aexUser("tanpa-finance", "export.run"), map[string]any{"resource": "expenses", "format": "csv"}), 403, "forbidden")

	found, err := AdminToolsWorker.RunOnce(context.Background())
	if err != nil || !found {
		t.Fatalf("pekerja: %v %v", found, err)
	}
	d := atData(h.do("GET", "/v1/jobs/"+jobID, sa, nil, nil))
	if d["status"] != "succeeded" {
		t.Fatalf("job: %v", d)
	}
	res := d["result"].(map[string]any)
	if int(res["row_count"].(float64)) != 5100 {
		t.Fatalf("row_count: %v", res)
	}
	body, code := aexDownload(t, res["url"].(string))
	rows := aexParseCSV(t, body)
	if code != 200 || len(rows) != 5101 || rows[0][aexColIdx(t, rows[0], "Nominal (Rp)")] != "Nominal (Rp)" {
		t.Fatalf("berkas job: %d baris kode %d", len(rows), code)
	}

	// Job asinkron memakai principal pemilik: peran tanpa uang menerima kolom tanpa uang juga di jalur pekerja.
	abkLike := h.aexUser("abk-job", "export.run", "invoice.view")
	cust := h.aexScalar(`SELECT id::text FROM customers WHERE farm_id = $1 LIMIT 1`, DevFarmID)
	h.aexExec(`INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		SELECT gen_random_uuid(), $1, 'INV-2026-11-' || lpad((10000 + g)::text, 6, '0'), $2, '2026-11-02', '2026-11-30', 1000 + g, 1000 + g, 'x', 'live_animal' FROM generate_series(1, 5010) g`, DevFarmID, cust)
	r = h.aexPost("/v1/exports", abkLike, map[string]any{"resource": "invoices", "format": "csv"})
	want(t, r, 202, "")
	if found, err := AdminToolsWorker.RunOnce(context.Background()); err != nil || !found {
		t.Fatalf("pekerja 2: %v %v", found, err)
	}
	d = atData(h.do("GET", "/v1/jobs/"+atData(r)["id"].(string), abkLike, nil, nil))
	body, _ = aexDownload(t, d["result"].(map[string]any)["url"].(string))
	rows = aexParseCSV(t, body)
	total := h.aexScalar(`SELECT count(*) FROM invoices WHERE farm_id = $1`, DevFarmID)
	if fmt.Sprint(len(rows)-1) != total || len(rows) < 5011 || aexHasMoney(rows[0]) {
		t.Fatalf("job tanpa izin uang: %d baris (invoice %s), header %v", len(rows), total, rows[0])
	}
}

// --- peringatan Tutup Periode --------------------------------------------------------------------------------------

func TestAexPeringatanTutupPeriode(t *testing.T) {
	h := aexNewHarness(t)
	cust := h.aexScalar(`SELECT id::text FROM customers WHERE farm_id = $1 LIMIT 1`, DevFarmID)
	emp := h.aexScalar(`SELECT id::text FROM employees WHERE farm_id = $1 LIMIT 1`, DevFarmID)
	lv := h.aexScalar(`SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = 'DMB-0092'`, DevFarmID)
	oct, octDate := monthsAgo(3)
	t0, _ := httpx.ParseDate(octDate)
	h.aexExec(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES
		($1, $3, 'SO-W-1', 'draft', $4, $5, 'live_animal'), ($2, $3, 'SO-W-2', 'draft', $4, $5, 'live_animal')`, id.New(), id.New(), DevFarmID, cust, octDate)
	h.aexExec(`INSERT INTO sales_orders (id, farm_id, number, status, customer_id, order_date, sale_type) VALUES ($1, $2, 'SO-W-3', 'completed', $3, $4, 'live_animal')`, id.New(), DevFarmID, cust, octDate)
	h.aexExec(`INSERT INTO weigh_notes (id, farm_id, number, status, customer_id, date) VALUES ($1, $2, 'NT-W-1', 'draft', $3, $4)`, id.New(), DevFarmID, cust, octDate)
	h.aexExec(`INSERT INTO payrolls (id, farm_id, employee_id, month, status) VALUES ($1, $2, $3, $4, 'draft')`, id.New(), DevFarmID, emp, oct)
	exit := id.New()
	h.aexExec(`INSERT INTO livestock_exits (id, farm_id, number, livestock_id, category, source_type, date) VALUES ($1, $2, 'KELUAR-W-1', $3, 'dead', 'mortality', $4)`, exit, DevFarmID, lv, octDate)
	h.aexExec(`INSERT INTO mortalities (id, farm_id, number, livestock_id, exit_id, date, death_weight_g, cause, officer_name, price_per_kg_amount, loss_amount, reported_by_name)
		VALUES ($1, $2, 'MATI-W-1', $3, $4, $5, 30000, 'sakit', 'Agus', 0, 0, 'Agus')`, id.New(), DevFarmID, lv, exit, octDate)

	from := time.Date(t0.Year(), t0.Month(), 1, 0, 0, 0, 0, httpx.Jakarta)
	to := from.AddDate(0, 1, -1)
	ws, err := AdminToolsWarnings[0].Warnings(context.Background(), DevFarmID, from, to)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, w := range ws {
		got[w.Code] = w.Count
	}
	if got["draft_sales_orders"] != 2 || got["draft_weigh_notes"] != 1 || got["draft_payrolls"] != 1 || got["unapproved_mortalities"] != 1 || len(got) != 4 {
		t.Fatalf("peringatan: %v", got)
	}
	// Bulan lain bersih; farm lain tidak ikut.
	if ws, err := AdminToolsWarnings[0].Warnings(context.Background(), DevFarmID, from.AddDate(0, -2, 0), from.AddDate(0, -1, -1)); err != nil || len(ws) != 0 {
		t.Fatalf("bulan lain: %v %v", ws, err)
	}
	if ws, err := AdminToolsWarnings[0].Warnings(context.Background(), id.New(), from, to); err != nil || len(ws) != 0 {
		t.Fatalf("farm lain: %v %v", ws, err)
	}
	// Muncul di pratinjau Tutup Periode.
	fin := h.login("finance@afms.test")
	r := h.do("GET", "/v1/accounting-periods/preview?period="+oct, fin, nil, nil)
	want(t, r, 200, "")
	codes := map[string]float64{}
	for _, w := range atData(r)["warnings"].([]any) {
		m := w.(map[string]any)
		codes[m["code"].(string)] = m["count"].(float64)
	}
	if codes["draft_sales_orders"] != 2 || codes["draft_payrolls"] != 1 || codes["unapproved_mortalities"] != 1 || codes["draft_weigh_notes"] != 1 {
		t.Fatalf("preview: %v", codes)
	}
}

// --- koreksi pendapatan end-to-end ------------------------------------------------------------------------------------

func TestAexKoreksiPendapatanEndToEnd(t *testing.T) {
	h := aexNewHarness(t)
	h.grantFinanceAdjust()
	fin, sa := h.login("finance@afms.test"), h.login("superadmin@afms.test")
	key, date := monthsAgo(1)
	day, _ := httpx.ParseDate(date)
	cust := h.aexScalar(`SELECT id::text FROM customers WHERE farm_id = $1 LIMIT 1`, DevFarmID)
	pen1, pen2 := tkSid(101), tkSid(102)

	// Pendapatan sumber dari invoice (FK utuh): Rp 1.000.000 = Kandang 1 (600.000 ternak hidup) + Kandang 2 (400.000 karkas).
	inv := id.New()
	h.aexExec(`INSERT INTO invoices (id, farm_id, number, customer_id, invoice_date, due_date, subtotal_amount, total_amount, amount_in_words, sale_type)
		VALUES ($1, $2, 'INV-KOR-1', $3, $4, $4, 1000000, 1000000, 'satu juta rupiah', 'live_animal')`, inv, DevFarmID, cust, date)
	var srcID, srcNum string
	err := h.app.DB.InTx(context.Background(), func(ctx context.Context) error {
		var e error
		srcID, srcNum, e = keuangan.PostRevenue(ctx, h.app.DB.Q(ctx), keuangan.RevenueInput{FarmID: DevFarmID, SourceRef: "invoice-" + inv, Date: day, PartyName: "Aqiqah Berkah",
			CategoryName: "Penjualan domba", Description: "uji", InvoiceID: inv, InvoiceNumber: "INV-KOR-1",
			Lines: []keuangan.RevenueLine{{PenID: pen1, ProductGroup: "live_animal", Amount: 600000}, {PenID: pen2, ProductGroup: "carcass", Amount: 400000}}})
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	profit := func(view string) map[string]float64 {
		r := h.do("GET", "/v1/profitability?period=all&view="+view, fin, nil, nil)
		want(t, r, 200, "")
		out := map[string]float64{}
		for _, it := range r.Body["data"].([]any) {
			m := it.(map[string]any)
			key := m["name"].(string)
			if s, ok := m["pen_id"].(string); ok {
				key = s
			}
			out[key] = m["revenue_amount"].(float64)
		}
		out["_total"] = r.Body["summary"].(map[string]any)["revenue_amount"].(float64)
		return out
	}
	before := profit("pen")
	if before[pen1] != 600000 || before["_total"] != 1350000 { // + pendapatan manual seed 350.000
		t.Fatalf("sebelum koreksi: %v", before)
	}

	// Sumber: pendapatan tak ditemukan / farm lain → 404 (lewat port).
	want(t, h.aexPost("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": id.New(), "amount_delta": -1000, "reason": "Koreksi pendapatan"}), 404, "not_found")
	// Periode belum ditutup → ditolak (Ubah langsung).
	want(t, h.aexPost("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": srcID, "amount_delta": -1000, "reason": "Koreksi pendapatan"}), 422, "validation_failed")

	want(t, h.closePeriod(fin, key), 201, "")
	r := h.aexPost("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": srcID, "amount_delta": -250000, "reason": "Diskon disepakati setelah tutup buku"})
	want(t, r, 201, "")
	adj := atData(r)
	if adj["source"].(map[string]any)["number"] != srcNum || adj["source"].(map[string]any)["type"] != "revenue" {
		t.Fatalf("sumber adjustment: %v", adj)
	}
	adjID := adj["id"].(string)
	r = h.aexPost("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"version": 1})
	want(t, r, 200, "")
	res := atData(r)["result"].(map[string]any)
	if res["type"] != "revenue" || !strings.HasPrefix(res["number"].(string), "REV-") {
		t.Fatalf("result: %v", res)
	}
	number := atData(r)["number"].(string)

	// Entri koreksi: system, negatif, idempoten per SourceRef, mewarisi pihak & kategori sumber.
	var (
		src, ref, party, cat string
		total                int64
	)
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT source, source_ref, party_name, category_name, total_amount FROM revenues WHERE id = $1`, res["id"]).Scan(&src, &ref, &party, &cat, &total); err != nil {
		t.Fatal(err)
	}
	if src != "system" || ref != "adjustment-"+number || party != "Aqiqah Berkah" || cat != "Penjualan domba" || total != -250000 {
		t.Fatalf("entri: %s %s %s %s %d", src, ref, party, cat, total)
	}
	var lines int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM revenue_lines WHERE revenue_id = $1`, res["id"]).Scan(&lines); err != nil || lines != 2 {
		t.Fatalf("baris alokasi: %d %v", lines, err)
	}

	// Pendapatan: baris negatif tampil, ringkasan menjumlahkan; Profitabilitas per kandang & per produk terkoreksi proporsional.
	rv := h.do("GET", "/v1/revenues?period=all", fin, nil, nil)
	want(t, rv, 200, "")
	if rv.Body["summary"].(map[string]any)["total_amount"].(float64) != 1100000 || rv.Body["summary"].(map[string]any)["posted_count"].(float64) != 3 {
		t.Fatalf("ringkasan pendapatan: %v", rv.Body["summary"])
	}
	neg := false
	for _, it := range rv.Body["data"].([]any) {
		m := it.(map[string]any)
		if m["source"] == "system" && m["total_amount"].(float64) == -250000 && m["invoice"] == nil {
			neg = true
		}
	}
	if !neg {
		t.Fatalf("baris koreksi tidak tampil: %v", rv.Body["data"])
	}
	after := profit("pen")
	if after[pen1] != 450000 || after["_total"] != 1100000 {
		t.Fatalf("profitabilitas kandang: %v", after)
	}
	if prod := profit("product"); prod["_total"] != 1100000 {
		t.Fatalf("profitabilitas produk: %v", prod)
	}
	// Ekspor Pendapatan & Profitabilitas memuat koreksi (nominal negatif).
	exp := h.aexExportCSV(sa, map[string]any{"resource": "revenues", "filters": map[string]any{"period": "all"}})
	foundNeg := false
	for _, row := range exp[1:] {
		if row[aexColIdx(t, exp[0], "Total (Rp)")] == "-250000" && row[aexColIdx(t, exp[0], "Sumber")] == "Sistem" {
			foundNeg = true
		}
	}
	if !foundNeg {
		t.Fatalf("ekspor tanpa koreksi: %v", exp)
	}
	pf := h.aexExportCSV(sa, map[string]any{"resource": "profitability", "filters": map[string]any{"period": "all"}})
	hit := false
	for _, row := range pf[1:] {
		if row[aexColIdx(t, pf[0], "Pendapatan (Rp)")] == "450000" {
			hit = true
		}
	}
	if pf[0][0] != "Kandang" || !hit {
		t.Fatalf("ekspor profitabilitas: %v", pf)
	}

	// Idempoten per SourceRef: posting ulang dengan referensi sama mengembalikan entri yang sama.
	var again admintools.Ref
	err = h.app.DB.InTx(context.Background(), func(ctx context.Context) error {
		var e error
		again, e = AdminToolsRevenue.Post(ctx, admintools.RevenueCorrectionInput{FarmID: DevFarmID, Date: day, AmountDelta: -250000, Description: "ulang", SourceRef: "adjustment-" + number})
		return e
	})
	if err != nil || again.ID != res["id"] {
		t.Fatalf("idempotensi: %+v %v", again, err)
	}
	if n := h.aexScalar(`SELECT count(*) FROM revenues WHERE source_ref = $1`, "adjustment-"+number); n != "1" {
		t.Fatalf("entri ganda: %s", n)
	}
	// Persetujuan serentak/ulang tidak menggandakan (konflik versi) dan koreksi pendapatan void tidak diizinkan.
	want(t, h.aexPost("/v1/adjustments/"+adjID+"/approve", sa, map[string]any{"version": 1}), 409, "")
	if err := h.app.DB.InTx(context.Background(), func(ctx context.Context) error {
		return keuangan.VoidRevenue(ctx, h.app.DB.Q(ctx), DevFarmID, "invoice-"+inv, "batal")
	}); err != nil {
		t.Fatal(err)
	}
	want(t, h.aexPost("/v1/adjustments", fin, map[string]any{"kind": "revenue_correction", "source_id": srcID, "amount_delta": -1, "reason": "Koreksi pendapatan void"}), 422, "validation_failed")
}

// Koreksi bernilai positif dan pembagian dengan pembulatan: jumlah alokasi == nominal koreksi.
func TestAexSplitSisaTerbesar(t *testing.T) {
	for _, c := range []struct {
		delta   int64
		weights []int64
		want    []int64
	}{
		{-250000, []int64{600000, 400000}, []int64{-150000, -100000}},
		{100, []int64{1, 1, 1}, []int64{34, 33, 33}},
		{-100, []int64{1, 1, 1}, []int64{-34, -33, -33}},
		{7, []int64{0, 5}, []int64{0, 7}},
		{9, []int64{0}, []int64{9}},
	} {
		got := aexSplit(c.delta, c.weights)
		var sum int64
		for _, g := range got {
			sum += g
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) || sum != c.delta {
			t.Errorf("aexSplit(%d,%v) = %v, mau %v", c.delta, c.weights, got, c.want)
		}
	}
}

// PostCorrection menolak masukan tak sah dan menulis entri bertanda negatif tanpa mengubah PostRevenue.
func TestAexPostCorrectionValidasi(t *testing.T) {
	h := aexNewHarness(t)
	ctx := context.Background()
	day, _ := httpx.ParseDate("2026-11-10")
	ok := keuangan.CorrectionInput{FarmID: DevFarmID, SourceRef: "adjustment-X-1", Date: day, PartyName: "P", CategoryName: "K",
		Lines: []keuangan.RevenueLine{{ProductGroup: "service", Amount: -500}}}
	for name, mut := range map[string]func(*keuangan.CorrectionInput){
		"tanpa source_ref": func(in *keuangan.CorrectionInput) { in.SourceRef = "" },
		"tanpa baris":      func(in *keuangan.CorrectionInput) { in.Lines = nil },
		"baris nol":        func(in *keuangan.CorrectionInput) { in.Lines = []keuangan.RevenueLine{{ProductGroup: "service"}} },
		"grup salah":       func(in *keuangan.CorrectionInput) { in.Lines = []keuangan.RevenueLine{{ProductGroup: "x", Amount: 1}} },
		"total nol": func(in *keuangan.CorrectionInput) {
			in.Lines = []keuangan.RevenueLine{{ProductGroup: "service", Amount: 5}, {ProductGroup: "service", Amount: -5}}
		},
	} {
		in := ok
		mut(&in)
		if _, _, err := keuangan.PostCorrection(ctx, h.app.DB.Q(ctx), in); err == nil {
			t.Errorf("%s: harus galat", name)
		}
	}
	rid, num, err := keuangan.PostCorrection(ctx, h.app.DB.Q(ctx), ok)
	if err != nil || !strings.HasPrefix(num, "REV-2026-11-") {
		t.Fatalf("post: %v %s", err, num)
	}
	// PostRevenue tetap menolak nominal negatif.
	if _, _, err := keuangan.PostRevenue(ctx, h.app.DB.Q(ctx), keuangan.RevenueInput{FarmID: DevFarmID, SourceRef: "invoice-neg", Date: day, PartyName: "P", CategoryName: "K",
		InvoiceID: id.New(), InvoiceNumber: "INV-N", Lines: []keuangan.RevenueLine{{ProductGroup: "service", Amount: -5}}}); err == nil {
		t.Fatal("PostRevenue harus tetap menolak nominal negatif")
	}
	again, _, err := keuangan.PostCorrection(ctx, h.app.DB.Q(ctx), ok)
	if err != nil || again != rid {
		t.Fatalf("idempoten: %s vs %s %v", again, rid, err)
	}
}

// Audit: ekspor mengikuti saringan daftar (module/action/record) dan mencatat dirinya sendiri sebagai action=export.
func TestAexAuditLogsSaringanDanJejakEkspor(t *testing.T) {
	h := aexNewHarness(t)
	sa := h.login("superadmin@afms.test")
	for i := 0; i < 130; i++ { // > 100: memaksa paging kursor internal
		h.aexExec(`INSERT INTO audit_log (id, farm_id, action, entity_type, changes, created_at) VALUES ($1, $2, 'invoice.update', 'invoice', $3::jsonb, now() - ($4 || ' seconds')::interval)`,
			id.New(), DevFarmID, fmt.Sprintf(`{"_label": "INV-A-%03d", "note": {"old": "a", "new": "b"}}`, i), fmt.Sprint(i))
	}
	rows := h.aexExportCSV(sa, map[string]any{"resource": "audit_logs", "filters": map[string]any{"module": "sales", "action": "update"}})
	if len(rows) != 131 {
		t.Fatalf("paging kursor: %d baris", len(rows))
	}
	seen := map[string]bool{}
	for _, r := range rows[1:] {
		if seen[r[5]] {
			t.Fatalf("duplikat %s", r[5])
		}
		seen[r[5]] = true
		if r[3] != "sales" || r[2] != "update" {
			t.Fatalf("baris di luar saringan: %v", r)
		}
	}
	if n := h.aexScalar(`SELECT count(*) FROM audit_log WHERE action = 'export.export' AND changes->>'resource' = 'audit_logs'`); n != "1" {
		t.Fatalf("jejak audit ekspor: %s", n)
	}
}
