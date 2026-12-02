package app

// Uji modul impor (orkestrator tulis lintas domain): Impor Excel/CSV (8 endpoint) + Aksi Massal ternak.
// Memakai testdb.NewIntegration (FK utuh = skema produksi), aplikasi penuh, seed dev semua domain.
// Pengenal berawalan "im".

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/config"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

type imEnv struct {
	t      *testing.T
	h      *harness
	store  *umum.LocalStorage
	tokens map[string]string
}

var imSeq atomic.Int64

func newImEnv(t *testing.T) *imEnv {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AFMS_UPLOAD_DIR", dir)
	d := testdb.NewIntegration(t)
	a, err := NewWithDB(context.Background(), config.Config{Env: "dev"}, d, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { penjualanPorts = nil })
	ls, err := umum.NewLocalStorage(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &imEnv{t: t, h: &harness{t: t, app: a}, store: ls, tokens: map[string]string{}}
}

func (e *imEnv) tok(email string) string {
	if t, ok := e.tokens[email]; ok {
		return t
	}
	t := e.h.login(email)
	e.tokens[email] = t
	return t
}

func (e *imEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.h.app.DB.Pool().Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("exec: %v\n%s", err, sql)
	}
}

func (e *imEnv) str(sql string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("str: %v\n%s", err, sql)
	}
	return s
}

func (e *imEnv) n(sql string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatalf("n: %v\n%s", err, sql)
	}
	return n
}

func (e *imEnv) post(tok, path string, body any) resp {
	e.t.Helper()
	return e.h.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("im-%d-%d", time.Now().UnixNano(), imSeq.Add(1))})
}

func (e *imEnv) postKey(tok, path, key string, body any) resp {
	e.t.Helper()
	return e.h.do("POST", path, tok, body, map[string]string{"Idempotency-Key": key})
}

func (e *imEnv) get(tok, path string) resp { return e.h.do("GET", path, tok, nil, nil) }

func (e *imEnv) must(r resp, status int, what string) resp {
	e.t.Helper()
	if r.Status != status {
		e.t.Fatalf("%s: mau %d, dapat %d: %v", what, status, r.Status, r.Body)
	}
	return r
}

func imCSV(rows ...[]string) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.WriteAll(rows)
	return b.Bytes()
}

// upload menaruh berkas sebagai unggahan purpose=import_file milik pengguna email (umum belum memuat purpose ini
// di POST /v1/uploads — lihat laporan — sehingga baris & berkas dibuat langsung).
func (e *imEnv) upload(email string, data []byte) string {
	e.t.Helper()
	uid := e.str(`SELECT id::text FROM users WHERE email = $1`, email)
	up := id.New()
	key := fmt.Sprintf("%s/2026/11/%s", DevFarmID, up)
	if _, err := e.store.Put(context.Background(), key, bytes.NewReader(data)); err != nil {
		e.t.Fatal(err)
	}
	e.exec(`INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ($1, $2, $3, 'import_file', 'text/csv', $4, $5)`,
		up, DevFarmID, uid, len(data), key)
	return up
}

// create mengunggah data lalu POST /v1/imports; mengembalikan respons.
func (e *imEnv) create(email, resource, dataset string, data []byte) resp {
	e.t.Helper()
	body := map[string]any{"resource": resource, "upload_id": e.upload(email, data)}
	if dataset != "" {
		body["dataset"] = dataset
	}
	return e.post(e.tok(email), "/v1/imports", body)
}

func (e *imEnv) createOK(email, resource, dataset string, data []byte) map[string]any {
	e.t.Helper()
	r := e.must(e.create(email, resource, dataset, data), 202, "buat impor")
	return atData(r)
}

func (e *imEnv) rows(email, importID, status string) []any {
	e.t.Helper()
	path := "/v1/imports/" + importID + "/rows?limit=100"
	if status != "" {
		path += "&status=" + status
	}
	r := e.must(e.get(e.tok(email), path), 200, "baris impor")
	l, _ := r.Body["data"].([]any)
	return l
}

func imStr(v any, k string) string {
	m, _ := v.(map[string]any)
	s, _ := m[k].(string)
	return s
}

func imNum(v any, k string) int {
	m, _ := v.(map[string]any)
	f, _ := m[k].(float64)
	return int(f)
}

func imMap(v any, k string) map[string]any {
	m, _ := v.(map[string]any)
	x, _ := m[k].(map[string]any)
	return x
}

// imRow mencari baris pratinjau menurut nomor baris berkas.
func imRow(rows []any, n int) map[string]any {
	for _, r := range rows {
		if imNum(r, "row_number") == n {
			return r.(map[string]any)
		}
	}
	return nil
}

func imErr(row map[string]any, field string) (code, msg string) {
	errs, _ := row["errors"].([]any)
	for _, x := range errs {
		if imStr(x, "field") == field {
			return imStr(x, "code"), imStr(x, "message")
		}
	}
	return "", ""
}

func imHasErr(row map[string]any, field, code string) bool {
	errs, _ := row["errors"].([]any)
	for _, x := range errs {
		if imStr(x, "field") == field && imStr(x, "code") == code {
			return true
		}
	}
	return false
}

func imToday() string { return httpx.FormatDate(time.Now()) }

func imDate(days int) string { return httpx.FormatDate(time.Now().AddDate(0, 0, days)) }

var imIntakeHeader = []string{"eartag", "sex", "origin", "entry_date", "initial_weight_kg", "pen", "block", "breed", "supplier", "purchase_price", "condition", "notes", "dam_eartag", "partner"}

// imIntakeRow membuat baris ternak masuk (sisanya kosong).
func imIntakeRow(kv map[string]string) []string {
	out := make([]string, len(imIntakeHeader))
	for i, h := range imIntakeHeader {
		out[i] = kv[h]
	}
	return out
}

func imGood(eartag string) map[string]string {
	return map[string]string{"eartag": eartag, "sex": "Jantan", "origin": "Pembelian", "entry_date": imToday(), "initial_weight_kg": "30,5", "pen": "K1"}
}

func imWith(base map[string]string, kv map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range kv {
		out[k] = v
	}
	return out
}

const (
	imSuper = "superadmin@afms.test"
	imMgr   = "manager@afms.test"
	imFin   = "finance@afms.test"
	imABK   = "abk@afms.test"
)

// ---------------------------------------------------------------------------------------------------------
// template

func TestImTemplate(t *testing.T) {
	e := newImEnv(t)
	sup, mgr := e.tok(imSuper), e.tok(imMgr)

	r := e.must(e.get(sup, "/v1/import-templates"), 200, "katalog super")
	keys := map[string]map[string]any{}
	for _, x := range r.Body["data"].([]any) {
		keys[imStr(x, "key")] = x.(map[string]any)
	}
	for _, k := range []string{"livestock-intakes", "weighings", "master-data-breeds", "master-data-animal-types", "master-data-pens"} {
		if keys[k] == nil {
			t.Fatalf("template %s tidak ada: %v", k, r.Body)
		}
	}
	if keys["master-data-farms"] != nil {
		t.Fatal("farms tidak boleh diimpor")
	}
	if imStr(keys["livestock-intakes"], "write_permission") != "livestock.manage" || imNum(keys["livestock-intakes"], "max_rows") != 5000 {
		t.Fatalf("template ternak: %v", keys["livestock-intakes"])
	}
	hasCol := func(tpl map[string]any, col string) bool {
		for _, c := range tpl["columns"].([]any) {
			if imStr(c, "key") == col {
				return true
			}
		}
		return false
	}
	if !hasCol(keys["livestock-intakes"], "purchase_price") {
		t.Fatal("super admin (finance.view) harus melihat kolom purchase_price")
	}
	// Farm Manager: tak punya finance.view → kolom 💰 tidak ada di katalog maupun berkas.
	rm := e.must(e.get(mgr, "/v1/import-templates"), 200, "katalog manajer")
	for _, x := range rm.Body["data"].([]any) {
		if imStr(x, "key") == "livestock-intakes" && hasCol(x.(map[string]any), "purchase_price") {
			t.Fatal("kolom 💰 bocor ke peran tanpa finance.view")
		}
	}

	// Unduh XLSX & CSV lewat URL bertanda tangan.
	for _, format := range []string{"", "csv"} {
		path := "/v1/import-templates/livestock-intakes"
		if format != "" {
			path += "?format=csv"
		}
		d := atData(e.must(e.get(mgr, path), 200, "unduh template"))
		u, err := url.Parse(imStr(d, "url"))
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		AdminToolsFileHandler.ServeHTTP(rec, httptest.NewRequest("GET", u.RequestURI(), nil))
		if rec.Code != 200 {
			t.Fatalf("unduh berkas: %d %s", rec.Code, rec.Body.String())
		}
		body, _ := io.ReadAll(rec.Body)
		if int(d["size"].(float64)) != len(body) {
			t.Fatalf("size %v != %d", d["size"], len(body))
		}
		if format == "csv" {
			if !strings.HasSuffix(imStr(d, "filename"), ".csv") || !strings.Contains(string(body), "Eartag!") || strings.Contains(string(body), "Harga Beli") {
				t.Fatalf("csv template: %s", body)
			}
		} else if !bytes.HasPrefix(body, []byte("PK")) || !strings.HasSuffix(imStr(d, "filename"), ".xlsx") {
			t.Fatalf("xlsx template: %q", imStr(d, "filename"))
		}
	}
	// Template tak dikenal / format salah / tanpa izin domain.
	want(t, e.get(sup, "/v1/import-templates/tidak-ada"), 404, "not_found")
	want(t, e.get(sup, "/v1/import-templates/master-data-farms"), 404, "not_found")
	want(t, e.get(sup, "/v1/import-templates/weighings?format=pdf"), 400, "bad_request")
	want(t, e.get(e.tok(imABK), "/v1/import-templates"), 403, "forbidden")
	_, onlyImport := e.h.makeUser("im_only_import", "import.manage")
	if l := e.must(e.get(onlyImport, "/v1/import-templates"), 200, "katalog tanpa izin domain").Body["data"].([]any); len(l) != 0 {
		t.Fatalf("tanpa izin tulis domain katalog harus kosong: %v", l)
	}
	want(t, e.get(onlyImport, "/v1/import-templates/weighings"), 404, "not_found")
}

// ---------------------------------------------------------------------------------------------------------
// ternak masuk: jalur sukses

func TestImTernakMasuk(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	pop0 := e.n(`SELECT count(*) FROM livestock WHERE farm_id = $1`, DevFarmID)
	exp0 := e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1`, DevFarmID)

	data := imCSV(imIntakeHeader,
		imIntakeRow(imWith(imGood("IMP-001"), map[string]string{"block": "K1-A1", "breed": "Garut", "supplier": "CV Maju Berkah", "purchase_price": "Rp 2.500.000", "condition": "Sehat", "notes": "impor"})),
		imIntakeRow(imWith(imGood("IMP-002"), map[string]string{"sex": "female", "origin": "purchase", "initial_weight_kg": "36.2", "pen": "Kandang 1", "block": "A2", "breed": "dorper"})),
		imIntakeRow(imWith(imGood("IMP-003"), map[string]string{"origin": "Lahir di Farm", "initial_weight_kg": "4,1", "pen": "K2", "dam_eartag": "imp-002"})),
	)
	imp := e.createOK(imSuper, "livestock_intakes", "", data)
	if imStr(imp, "status") != "validated" || imNum(imp, "row_count") != 3 || imNum(imp, "valid_count") != 3 || imNum(imp, "error_count") != 0 || imNum(imp, "warning_count") != 0 {
		t.Fatalf("pratinjau: %v", imp)
	}
	if imStr(imp, "resource") != "livestock_intakes" || imp["dataset"] != nil || imp["error"] != nil || imp["commit_summary"] != nil || imStr(imp, "expires_at") == "" {
		t.Fatalf("bentuk impor: %v", imp)
	}
	if acts := fmt.Sprint(imp["allowed_actions"]); acts != "[commit cancel]" {
		t.Fatalf("allowed_actions: %s", acts)
	}
	importID := imStr(imp, "id")

	// Server TIDAK menulis apa pun pada tahap validasi.
	if e.n(`SELECT count(*) FROM livestock WHERE farm_id = $1`, DevFarmID) != pop0 || e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1`, DevFarmID) != exp0 ||
		e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'IMP-%'`) != 0 {
		t.Fatal("validasi tidak boleh menulis data")
	}
	rows := e.rows(imSuper, importID, "")
	if len(rows) != 3 {
		t.Fatalf("baris: %v", rows)
	}
	r2 := imRow(rows, 2)
	d := imMap(r2, "data")
	if imStr(r2, "status") != "valid" || imStr(d, "eartag") != "IMP-001" || d["initial_weight_g"].(float64) != 30500 || imStr(d, "sex") != "male" ||
		imStr(d, "origin") != "purchase" || imStr(d, "pen") != "Kandang 1" || imStr(d, "breed") != "Garut" || imStr(d, "supplier") != "CV Maju Berkah" ||
		d["purchase_price_amount"].(float64) != 2500000 {
		t.Fatalf("data ternormalisasi baris 2: %v", r2)
	}
	if imMap(imRow(rows, 3), "data")["initial_weight_g"].(float64) != 36200 {
		t.Fatalf("baris 3: %v", imRow(rows, 3))
	}
	// Daftar riwayat + detail.
	l := e.must(e.get(sup, "/v1/imports?status=validated&resource=livestock_intakes"), 200, "daftar impor")
	if imNum(l.Body["page"], "total") != 1 {
		t.Fatalf("daftar: %v", l.Body)
	}
	if g := atData(e.must(e.get(sup, "/v1/imports/"+importID), 200, "detail")); imStr(imMap(g, "created_by"), "name") == "" {
		t.Fatalf("detail: %v", g)
	}

	// Commit (replay idempoten: kunci sama = respons sama, data tidak ganda).
	key := "im-commit-1"
	c1 := e.must(e.postKey(sup, "/v1/imports/"+importID+"/commit", key, map[string]any{}), 202, "commit")
	cd := atData(c1)
	if imStr(cd, "status") != "committed" || imNum(imMap(cd, "commit_summary"), "created_count") != 3 || imNum(imMap(cd, "commit_summary"), "skipped_count") != 0 || imStr(cd, "committed_at") == "" {
		t.Fatalf("hasil commit: %v", cd)
	}
	c2 := e.postKey(sup, "/v1/imports/"+importID+"/commit", key, map[string]any{})
	if c2.Status != 202 || c2.Header.Get("Idempotent-Replayed") != "true" || e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'IMP-%'`) != 3 {
		t.Fatalf("replay: %d %v", c2.Status, c2.Header)
	}
	r := e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{})
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Impor sudah diproses." {
		t.Fatalf("pesan: %q", errMsg(r))
	}
	want(t, e.post(sup, "/v1/imports/"+importID+"/cancel", nil), 409, "state_conflict")

	// Efek tiap baris = efek endpoint tunggal: ternak + timbang awal + catatan masuk + biaya pembelian.
	if e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'IMP-%'`) != 3 || e.n(`SELECT count(*) FROM weighings w JOIN livestock l ON l.id = w.livestock_id WHERE l.eartag LIKE 'IMP-%' AND w.type = 'initial'`) != 3 ||
		e.n(`SELECT count(*) FROM livestock_intakes i JOIN livestock l ON l.id = i.livestock_id WHERE l.eartag LIKE 'IMP-%'`) != 3 ||
		e.n(`SELECT count(*) FROM livestock_movements m JOIN livestock l ON l.id = m.livestock_id WHERE l.eartag LIKE 'IMP-%' AND m.type = 'intake'`) != 3 {
		t.Fatal("efek ternak masuk tidak lengkap")
	}
	if e.str(`SELECT l.initial_weight_g::text || '|' || l.condition || '|' || b.code || '|' || p.code || '|' || coalesce(l.purchase_price_amount::text, '')
		FROM livestock l JOIN pens p ON p.id = l.pen_id JOIN blocks b ON b.id = l.block_id WHERE l.eartag = 'IMP-001'`) != "30500|healthy|K1-A1|K1|2500000" {
		t.Fatal("IMP-001 salah")
	}
	if e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1 AND description = 'Pembelian ternak IMP-001' AND amount = 2500000 AND status = 'posted'`, DevFarmID) != 1 ||
		e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1`, DevFarmID) != exp0+1 {
		t.Fatal("biaya pembelian harus terposting tepat satu")
	}
	if e.str(`SELECT d.eartag FROM livestock l JOIN livestock d ON d.id = l.dam_id WHERE l.eartag = 'IMP-003'`) != "IMP-002" {
		t.Fatal("induk IMP-003 harus IMP-002 (baris sebelumnya di berkas yang sama)")
	}
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_type = 'import' AND entity_id = $1 AND action = 'import.import'`, importID) != 1 ||
		e.n(`SELECT count(*) FROM audit_log WHERE action = 'livestock.intake' AND entity_id IN (SELECT id FROM livestock WHERE eartag LIKE 'IMP-%')`) != 3 {
		t.Fatal("audit impor + audit per ternak harus ada")
	}
	// Riwayat: committed; baris pratinjau tetap bisa dibaca.
	if g := atData(e.must(e.get(sup, "/v1/imports/"+importID), 200, "detail")); imStr(g, "status") != "committed" || fmt.Sprint(g["allowed_actions"]) != "[]" || g["expires_at"] != nil {
		t.Fatalf("detail setelah commit: %v", g)
	}
	// Unggahan sudah dilepas ke penyapu (tak bisa dipakai ulang).
	r = e.post(sup, "/v1/imports", map[string]any{"resource": "livestock_intakes", "upload_id": e.str(`SELECT id::text FROM uploads WHERE purpose = 'import_file' ORDER BY created_at LIMIT 1`)})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["upload_id"] != "Berkas tidak ditemukan. Unggah ulang." {
		t.Fatalf("unggahan terpakai: %v", r.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------
// ternak masuk: setiap galat per baris

func TestImTernakMasukGalatPerBaris(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	existing := e.str(`SELECT eartag FROM livestock WHERE farm_id = $1 ORDER BY eartag LIMIT 1`, DevFarmID)
	smallBlk, smallPen := "K3-Z9", "K3" // blok baru berkapasitas 1: baris kedua penuh
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, $4, $5, 1)`, id.New(), DevFarmID, devUUID(103), "Z9", smallBlk)
	pkey, pdate := monthsAgo(2)
	if r := e.h.closePeriod(sup, pkey); r.Status != 200 && r.Status != 201 {
		t.Fatalf("tutup periode: %d %v", r.Status, r.Body)
	}

	cases := []struct {
		name string
		kv   map[string]string
	}{
		/* 2 */ {"valid", imGood("IMP-101")},
		/* 3 */ {"eartag kembar di berkas", imGood("imp-101")},
		/* 4 */ {"eartag sudah ada", imGood(existing)},
		/* 5 */ {"kelamin salah", imWith(imGood("IMP-105"), map[string]string{"sex": "kambing"})},
		/* 6 */ {"asal salah", imWith(imGood("IMP-106"), map[string]string{"origin": "hibah"})},
		/* 7 */ {"tanggal masa depan", imWith(imGood("IMP-107"), map[string]string{"entry_date": imDate(5)})},
		/* 8 */ {"tanggal tak valid", imWith(imGood("IMP-108"), map[string]string{"entry_date": "31/02/2026"})},
		/* 9 */ {"bobot kosong", imWith(imGood("IMP-109"), map[string]string{"initial_weight_kg": ""})},
		/* 10 */ {"bobot bukan angka", imWith(imGood("IMP-110"), map[string]string{"initial_weight_kg": "abc"})},
		/* 11 */ {"bobot tak wajar", imWith(imGood("IMP-111"), map[string]string{"initial_weight_kg": "9999"})},
		/* 12 */ {"kandang tak dikenal", imWith(imGood("IMP-112"), map[string]string{"pen": "K9"})},
		/* 13 */ {"kandang kosong", imWith(imGood("IMP-113"), map[string]string{"pen": ""})},
		/* 14 */ {"blok tak dikenal", imWith(imGood("IMP-114"), map[string]string{"block": "Z9"})},
		/* 15 */ {"ras tak dikenal", imWith(imGood("IMP-115"), map[string]string{"breed": "Sapi"})},
		/* 16 */ {"supplier untuk lahir di farm", imWith(imGood("IMP-116"), map[string]string{"origin": "born_on_farm", "supplier": "CV Maju Berkah"})},
		/* 17 */ {"blok kapasitas 1 ok", imWith(imGood("IMP-117"), map[string]string{"pen": smallPen, "block": smallBlk})},
		/* 18 */ {"blok kapasitas 1 penuh", imWith(imGood("IMP-118"), map[string]string{"pen": smallPen, "block": smallBlk})},
		/* 19 */ {"periode ditutup", imWith(imGood("IMP-119"), map[string]string{"entry_date": pdate})},
		/* 20 */ {"induk tak ditemukan", imWith(imGood("IMP-120"), map[string]string{"origin": "born_on_farm", "dam_eartag": "TIDAK-ADA"})},
		/* 21 */ {"mitra tak dikenal", imWith(imGood("IMP-121"), map[string]string{"origin": "partner_consignment", "partner": "Tidak Ada"})},
		/* 22 */ {"harga tak valid", imWith(imGood("IMP-122"), map[string]string{"purchase_price": "mahal"})},
		/* 23 */ {"harga untuk asal bukan pembelian", imWith(imGood("IMP-123"), map[string]string{"origin": "born_on_farm", "purchase_price": "1000"})},
		/* 24 */ {"galat ganda", imWith(imGood("IMP-124"), map[string]string{"sex": "x", "pen": "K9", "initial_weight_kg": "-3"})},
	}
	rows := [][]string{imIntakeHeader}
	for _, c := range cases {
		rows = append(rows, imIntakeRow(c.kv))
	}
	imp := e.createOK(imSuper, "livestock_intakes", "", imCSV(rows...))
	importID := imStr(imp, "id")
	if imNum(imp, "row_count") != len(cases) {
		t.Fatalf("row_count: %v", imp)
	}
	all := e.rows(imSuper, importID, "")
	row := func(i int) map[string]any {
		r := imRow(all, i+2)
		if r == nil {
			t.Fatalf("baris %d (%s) tidak ada", i+2, cases[i].name)
		}
		return r
	}
	expect := func(i int, field, code, msg string) {
		t.Helper()
		c, m := imErr(row(i), field)
		if c != code || (msg != "" && m != msg) {
			t.Errorf("baris %d (%s): galat %s mau %s/%q, dapat %s/%q: %v", i+2, cases[i].name, field, code, msg, c, m, row(i))
		}
		if imStr(row(i), "status") != "error" {
			t.Errorf("baris %d (%s): status %v", i+2, cases[i].name, row(i)["status"])
		}
	}
	for _, i := range []int{0, 15} {
		if imStr(row(i), "status") != "valid" {
			t.Errorf("baris %d (%s) harus valid: %v", i+2, cases[i].name, row(i))
		}
	}
	expect(1, "eartag", "duplicate", "Eartag kembar dengan baris 2 di berkas ini.")
	expect(2, "eartag", "duplicate", "Eartag sudah ada sebelumnya.")
	expect(3, "sex", "required", "Kelamin wajib dipilih.")
	expect(4, "origin", "required", "Asal ternak wajib dipilih.")
	expect(5, "entry_date", "too_large", "")
	expect(6, "entry_date", "invalid", "Tanggal masuk tidak valid.")
	expect(7, "initial_weight_g", "required", "Bobot awal wajib diisi.")
	expect(8, "initial_weight_g", "invalid", "Bobot awal tidak valid.")
	expect(9, "initial_weight_g", "out_of_range", "")
	expect(10, "pen_id", "not_found", "Kandang tidak ditemukan.")
	expect(11, "pen_id", "required", "Kandang wajib dipilih.")
	expect(12, "block_id", "not_found", "Blok tidak ditemukan di kandang ini.")
	expect(13, "breed_id", "not_found", "Ras tidak ditemukan.")
	expect(14, "supplier_id", "not_allowed", "Supplier hanya untuk ternak asal Pembelian.")
	expect(16, "block_id", "not_allowed", "Blok Z9 sudah penuh. Pilih blok lain.")
	expect(17, "entry_date", "period_closed", "")
	expect(18, "dam_id", "not_found", "")
	expect(19, "partner_id", "not_found", "Mitra tidak ditemukan.")
	expect(20, "purchase_price_amount", "invalid", "Harga beli tidak valid.")
	expect(21, "purchase_price_amount", "not_allowed", "Harga beli hanya untuk ternak asal Pembelian.")
	expect(22, "sex", "required", "")
	if !imHasErr(row(22), "pen_id", "not_found") || !imHasErr(row(22), "initial_weight_g", "invalid") {
		t.Errorf("galat ganda harus melaporkan semua: %v", row(22))
	}
	nErr := imNum(imp, "error_count")
	if nErr != len(cases)-2 || imNum(imp, "valid_count") != 2 || fmt.Sprint(imp["allowed_actions"]) != "[commit cancel]" {
		t.Fatalf("hitungan: %v", imp)
	}
	if errs := e.rows(imSuper, importID, "error"); len(errs) != nErr {
		t.Fatalf("saringan status=error: %d", len(errs))
	}
	if ok := e.rows(imSuper, importID, "valid,warning"); len(ok) != 2 {
		t.Fatalf("saringan valid,warning: %d", len(ok))
	}
	// Paging baris.
	p1 := e.must(e.get(sup, "/v1/imports/"+importID+"/rows?limit=10"), 200, "halaman 1")
	if len(p1.Body["data"].([]any)) != 10 || imNum(p1.Body["page"], "total") != len(cases) || p1.Body["page"].(map[string]any)["has_more"] != true {
		t.Fatalf("paging: %v", p1.Body["page"])
	}
	cur := imStr(p1.Body["page"], "next_cursor")
	p2 := e.must(e.get(sup, "/v1/imports/"+importID+"/rows?limit=100&cursor="+url.QueryEscape(cur)), 200, "halaman 2")
	if len(p2.Body["data"].([]any)) != len(cases)-10 || imNum(imRow(p2.Body["data"].([]any), 12), "row_number") != 12 {
		t.Fatalf("halaman 2: %d baris", len(p2.Body["data"].([]any)))
	}

	// Commit tanpa skip → 422 import_has_errors (tak ada yang tertulis).
	r := e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{"skip_invalid_rows": false})
	want(t, r, 422, "import_has_errors")
	if errMsg(r) != fmt.Sprintf("Masih ada %d baris yang salah. Perbaiki berkas, atau pilih lewati baris yang salah.", nErr) {
		t.Fatalf("pesan: %q", errMsg(r))
	}
	if e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'IMP-%'`) != 0 {
		t.Fatal("tak boleh menulis bila ditolak")
	}
	// Commit dengan skip: hanya 2 baris valid ditulis.
	cd := atData(e.must(e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit skip"))
	if imStr(cd, "status") != "committed" || imNum(imMap(cd, "commit_summary"), "created_count") != 2 || imNum(imMap(cd, "commit_summary"), "skipped_count") != nErr || imNum(cd, "skipped_count") != nErr {
		t.Fatalf("commit skip: %v", cd)
	}
	if e.str(`SELECT string_agg(eartag, ',' ORDER BY eartag) FROM livestock WHERE eartag LIKE 'IMP-%'`) != "IMP-101,IMP-117" {
		t.Fatal("hanya baris valid yang tertulis")
	}
}

// ---------------------------------------------------------------------------------------------------------
// hasil timbang

func TestImHasilTimbang(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	var eartag, prev string
	if err := e.h.app.DB.Pool().QueryRow(context.Background(), `SELECT eartag, last_weight_g::text FROM livestock WHERE farm_id = $1 AND status = 'active' AND last_weight_g IS NOT NULL ORDER BY eartag LIMIT 1`, DevFarmID).Scan(&eartag, &prev); err != nil {
		t.Fatal(err)
	}
	tag2 := e.str(`SELECT eartag FROM livestock WHERE farm_id = $1 AND status = 'active' AND eartag <> $2 ORDER BY eartag LIMIT 1`, DevFarmID, eartag)
	pkey, pdate := monthsAgo(2)
	if r := e.h.closePeriod(sup, pkey); r.Status != 200 && r.Status != 201 {
		t.Fatalf("tutup periode: %d %v", r.Status, r.Body)
	}
	header := []string{"Eartag!", "Bobot (kg)!", "Tanggal", "Catatan"}
	data := imCSV(header,
		[]string{eartag, "39,5", imToday(), "rutin"}, // 2 valid
		[]string{eartag, "39,6", imToday(), ""},      // 3 kembar (eartag+tanggal)
		[]string{"TIDAK-ADA", "30", "", ""},          // 4 tak ditemukan
		[]string{tag2, "9999", "", ""},               // 5 tak wajar (di atas batas)
		[]string{tag2, "", "", ""},                   // 6 bobot kosong
		[]string{tag2, "30", imDate(3), ""},          // 7 tanggal masa depan
		[]string{tag2, "30", "bukan-tanggal", ""},    // 8 tanggal tak valid
		[]string{tag2, "30", pdate, ""},              // 9 periode ditutup
		[]string{tag2, "x", "", ""},                  // 10 bobot bukan angka
		[]string{tag2, "400", "", ""},                // 11 lonjakan: peringatan atau galat batas (lihat bawah)
	)
	imp := e.createOK(imSuper, "weighings", "", data)
	importID := imStr(imp, "id")
	rows := e.rows(imSuper, importID, "")
	if imStr(imRow(rows, 2), "status") == "error" || imMap(imRow(rows, 2), "data")["weight_g"].(float64) != 39500 {
		t.Fatalf("baris 2: %v", imRow(rows, 2))
	}
	chk := func(n int, field, code string) {
		t.Helper()
		if !imHasErr(imRow(rows, n), field, code) {
			t.Errorf("baris %d: mau galat %s/%s: %v", n, field, code, imRow(rows, n))
		}
	}
	chk(3, "eartag", "duplicate")
	chk(4, "eartag", "not_found")
	chk(5, "weight_g", "out_of_range")
	chk(6, "weight_g", "required")
	chk(7, "date", "too_large")
	chk(8, "date", "invalid")
	chk(9, "date", "period_closed")
	chk(10, "weight_g", "invalid")
	// Tidak ada yang tertulis saat validasi.
	if e.n(`SELECT count(*) FROM weighings w JOIN livestock l ON l.id = w.livestock_id WHERE l.eartag = $1 AND w.notes = 'rutin'`, eartag) != 0 {
		t.Fatal("validasi tidak boleh menulis timbang")
	}
	nOK := imNum(imp, "valid_count") + imNum(imp, "warning_count")
	if nOK < 1 {
		t.Fatalf("hitungan: %v", imp)
	}
	cd := atData(e.must(e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit"))
	if imStr(cd, "status") != "committed" || imNum(imMap(cd, "commit_summary"), "created_count") != nOK {
		t.Fatalf("commit: %v", cd)
	}
	if e.n(`SELECT count(*) FROM weighings w JOIN livestock l ON l.id = w.livestock_id WHERE l.eartag = $1 AND w.notes = 'rutin' AND w.weight_g = 39500`, eartag) != 1 {
		t.Fatal("timbang baris 2 harus tercatat")
	}
	// last_weight diperbarui (efek endpoint tunggal).
	if got := e.str(`SELECT last_weight_g::text FROM livestock WHERE eartag = $1`, eartag); got != "39500" {
		t.Fatalf("last_weight_g %s (sebelumnya %s)", got, prev)
	}
	// Peringatan tidak wajar: baris 11 (400 kg dari bobot sekitar 30–40 kg) adalah galat batas atau peringatan; keduanya tak boleh lolos tanpa tanda.
	if st := imStr(imRow(rows, 11), "status"); st == "valid" {
		t.Fatalf("bobot 400 kg harus ditandai: %v", imRow(rows, 11))
	}
}

// ---------------------------------------------------------------------------------------------------------
// master data

func TestImMasterData(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)

	// breeds: nama kembar di berkas, nama sudah ada, kode kembar.
	data := imCSV([]string{"Kode", "Nama!", "Aktif", "Catatan"},
		[]string{"", "Suffolk", "ya", "domba potong"},
		[]string{"RAS-901", "Texel", "", ""},
		[]string{"", "suffolk", "", ""},        // 4: nama kembar (server: sudah ada karena baris 2 sudah dijalankan)
		[]string{"", "Garut", "", ""},          // 5: sudah ada di DB
		[]string{"RAS-901", "Merino", "", ""},  // 6: kode kembar di berkas
		[]string{"", "", "", ""},               // baris kosong dilewati
		[]string{"", "Lacaune", "mungkin", ""}, // 8: aktif tak valid
	)
	imp := e.createOK(imSuper, "master_data", "breeds", data)
	importID := imStr(imp, "id")
	if imStr(imp, "dataset") != "breeds" || imNum(imp, "row_count") != 6 || imNum(imp, "valid_count") != 2 || imNum(imp, "error_count") != 4 {
		t.Fatalf("pratinjau: %v", imp)
	}
	rows := e.rows(imSuper, importID, "")
	if _, m := imErr(imRow(rows, 4), "name"); m == "" {
		t.Errorf("nama kembar harus ditolak: %v", imRow(rows, 4))
	}
	if _, m := imErr(imRow(rows, 5), "name"); m == "" {
		t.Errorf("nama sudah ada harus ditolak: %v", imRow(rows, 5))
	}
	if !imHasErr(imRow(rows, 6), "code", "duplicate") || !imHasErr(imRow(rows, 8), "is_active", "invalid") {
		t.Errorf("baris 6/8: %v %v", imRow(rows, 6), imRow(rows, 8))
	}
	if e.n(`SELECT count(*) FROM breeds WHERE name IN ('Suffolk', 'Texel')`) != 0 {
		t.Fatal("validasi tidak boleh menulis")
	}
	want(t, e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{}), 422, "import_has_errors")
	cd := atData(e.must(e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit"))
	if imNum(imMap(cd, "commit_summary"), "created_count") != 2 || imNum(imMap(cd, "commit_summary"), "skipped_count") != 4 {
		t.Fatalf("commit: %v", cd)
	}
	if e.str(`SELECT string_agg(name || ':' || coalesce(code, ''), ',' ORDER BY name) FROM breeds WHERE name IN ('Suffolk', 'Texel')`) != "Suffolk:RAS-004,Texel:RAS-901" &&
		e.n(`SELECT count(*) FROM breeds WHERE name IN ('Suffolk', 'Texel') AND code IS NOT NULL`) != 2 {
		t.Fatal("kode otomatis/eksplisit")
	}

	// animal-types: enum, uang, rujukan; kolom bertipe campur.
	data = imCSV([]string{"Nama", "Dasar Harga", "Harga Bawaan"},
		[]string{"Domba Uji", "per_kg", "Rp 62.000"},
		[]string{"Kambing Uji", "per_head", "1.500.000"},
		[]string{"Salah Dasar", "per_liter", "100"},
		[]string{"Tanpa Harga", "per_kg", ""},
	)
	imp = e.createOK(imSuper, "master_data", "animal-types", data)
	if imNum(imp, "valid_count") != 2 || imNum(imp, "error_count") != 2 {
		t.Fatalf("animal-types: %v", imp)
	}
	cd = atData(e.must(e.post(sup, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit"))
	if e.str(`SELECT string_agg(name || ':' || default_price_basis || ':' || default_price_amount, ',' ORDER BY name) FROM animal_types WHERE name IN ('Domba Uji', 'Kambing Uji')`) != "Domba Uji:per_kg:62000,Kambing Uji:per_head:1500000" {
		t.Fatal("animal-types tertulis salah")
	}

	// kolom gram dalam kg (warehouses.capacity_weight_g); aturan domain tetap berlaku (weight-grades tumpang-tindih ditolak).
	imp = e.createOK(imSuper, "master_data", "warehouses", imCSV([]string{"Nama", "Jenis", "Kapasitas (kg)"}, []string{"Gudang Uji", "chiller", "1500,5"}))
	if imNum(imp, "valid_count") != 1 {
		t.Fatalf("warehouses: %v", imp)
	}
	e.must(e.post(sup, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{}), 202, "commit gudang")
	if e.str(`SELECT capacity_weight_g::text FROM warehouses WHERE name = 'Gudang Uji'`) != "1500500" {
		t.Fatal("kg → gram")
	}
	imp = e.createOK(imSuper, "master_data", "weight-grades", imCSV([]string{"Nama", "Bobot Minimum (kg)", "Bobot Maksimum (kg)"}, []string{"Grade Uji", "40", "55,5"}))
	if imNum(imp, "error_count") != 1 {
		t.Fatalf("grade tumpang-tindih harus ditolak aturan domain: %v", imp)
	}
	imp = e.createOK(imSuper, "master_data", "blocks", imCSV([]string{"Nama", "Kandang", "Kapasitas", "Baris", "Deret", "Sisi"},
		[]string{"C1", "K1", "10", "1", "1", "left"}, []string{"C2", "Kandang Tak Ada", "10", "1", "2", "right"}))
	if imNum(imp, "valid_count") != 1 || !imHasErr(imRow(e.rows(imSuper, imStr(imp, "id"), ""), 3), "pen_id", "not_found") {
		t.Fatalf("blocks: %v", imp)
	}
	e.must(e.post(sup, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit blocks")
	if e.str(`SELECT p.code || '/' || b.name FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE b.name = 'C1'`) != "K1/C1" {
		t.Fatal("blok baru")
	}

	// Dataset tak boleh / tak ada / wajib.
	for _, c := range []struct{ ds, msg string }{{"farms", "Dataset tidak dapat diimpor."}, {"tidak-ada", "Dataset tidak dapat diimpor."}, {"", "Dataset tidak dapat diimpor."}} {
		r := e.create(imSuper, "master_data", c.ds, imCSV([]string{"Nama"}, []string{"x"}))
		want(t, r, 422, "validation_failed")
		if atFieldMsgs(r)["dataset"] != c.msg {
			t.Errorf("dataset %q: %v", c.ds, r.Body)
		}
	}
	r := e.create(imSuper, "kebun", "", nil)
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["resource"] != "Jenis impor tidak dikenal." {
		t.Fatalf("resource: %v", r.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------
// galat tingkat berkas, xlsx (unduh template → unggah)

func TestImBerkas(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	fail := func(what string, data []byte, code, msg string) {
		t.Helper()
		imp := e.createOK(imSuper, "livestock_intakes", "", data)
		er := imMap(imp, "error")
		if imStr(imp, "status") != "failed" || imStr(er, "code") != code || imStr(er, "message") != msg || imp["row_count"] != nil {
			t.Errorf("%s: %v", what, imp)
		}
		if fmt.Sprint(imp["allowed_actions"]) != "[]" {
			t.Errorf("%s: allowed_actions %v", what, imp["allowed_actions"])
		}
		want(t, e.post(sup, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{}), 409, "state_conflict")
	}
	fail("kolom wajib", imCSV([]string{"eartag", "sex"}, []string{"A", "male"}), "columns_missing", "Kolom wajib tidak ditemukan: Asal, Tanggal Masuk, Bobot Awal (kg), Kandang.")
	fail("kosong (tanpa baris data)", imCSV(imIntakeHeader), "file_empty", "Berkas kosong.")
	fail("kosong total", []byte(""), "file_empty", "Berkas kosong.")
	fail("biner", []byte("PK\x03\x04bukan-zip-sungguhan"), "file_unreadable", "Berkas tidak dapat dibaca.")
	fail("biner 2", []byte{0x00, 0x01, 0x02, 0x03}, "file_unreadable", "Berkas tidak dapat dibaca.")
	big := [][]string{imIntakeHeader}
	for i := 0; i < 5001; i++ {
		big = append(big, imIntakeRow(imGood(fmt.Sprintf("BIG-%05d", i))))
	}
	fail("> 5.000 baris", imCSV(big...), "too_many_rows", "Maksimal 5.000 baris per berkas.")

	// Pemisah titik koma + BOM + judul berlabel Indonesia.
	semi := "\xef\xbb\xbfEartag!;Kelamin!;Asal!;Tanggal Masuk!;Bobot Awal (kg)!;Kandang!\r\nIMP-201;Betina;Pembelian;" + imToday() + ";31,5;K1\r\n"
	imp := e.createOK(imSuper, "livestock_intakes", "", []byte(semi))
	if imStr(imp, "status") != "validated" || imNum(imp, "valid_count") != 1 {
		t.Fatalf("csv titik koma: %v", imp)
	}

	// Unduh template XLSX lalu unggah kembali: dua baris contoh terbaca dari lembar pertama (bukan Petunjuk).
	d := atData(e.must(e.get(sup, "/v1/import-templates/livestock-intakes"), 200, "template"))
	u, _ := url.Parse(imStr(d, "url"))
	rec := httptest.NewRecorder()
	AdminToolsFileHandler.ServeHTTP(rec, httptest.NewRequest("GET", u.RequestURI(), nil))
	if rec.Code != 200 {
		t.Fatalf("unduh: %d", rec.Code)
	}
	imp = e.createOK(imSuper, "livestock_intakes", "", rec.Body.Bytes())
	if imStr(imp, "status") != "validated" || imNum(imp, "row_count") != 2 {
		t.Fatalf("xlsx roundtrip: %v", imp)
	}
	rows := e.rows(imSuper, imStr(imp, "id"), "")
	if imStr(imMap(imRow(rows, 2), "data"), "eartag") != "DMB-0174" || imMap(imRow(rows, 2), "data")["initial_weight_g"].(float64) != 38500 {
		t.Fatalf("baris contoh: %v", imRow(rows, 2))
	}
	// Unggahan tak dikenal / milik orang lain.
	r := e.post(sup, "/v1/imports", map[string]any{"resource": "weighings", "upload_id": id.New()})
	want(t, r, 422, "validation_failed")
	other := e.upload(imMgr, imCSV([]string{"eartag", "weight_kg"}, []string{"X", "1"}))
	r = e.post(sup, "/v1/imports", map[string]any{"resource": "weighings", "upload_id": other})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["upload_id"] != "Berkas tidak ditemukan. Unggah ulang." {
		t.Fatalf("unggahan orang lain: %v", r.Body)
	}
}

// ---------------------------------------------------------------------------------------------------------
// izin per peran, 💰, lingkup farm

func TestImIzinLingkupDanUang(t *testing.T) {
	e := newImEnv(t)
	sup, mgr, abk := e.tok(imSuper), e.tok(imMgr), e.tok(imABK)

	// ABK tak punya import.manage: semua endpoint 403.
	for _, c := range [][2]string{{"GET", "/v1/imports"}, {"POST", "/v1/imports"}, {"GET", "/v1/imports/" + id.New()}, {"POST", "/v1/imports/" + id.New() + "/commit"}, {"POST", "/v1/imports/" + id.New() + "/cancel"}, {"GET", "/v1/imports/" + id.New() + "/rows"}} {
		var r resp
		if c[0] == "GET" {
			r = e.get(abk, c[1])
		} else {
			r = e.post(abk, c[1], map[string]any{})
		}
		want(t, r, 403, "forbidden")
	}
	// import.manage tanpa izin tulis domain → 403 pada POST /v1/imports.
	_, onlyImport := e.h.makeUser("im_only_import", "import.manage")
	for _, res := range []string{"livestock_intakes", "weighings", "master_data"} {
		body := map[string]any{"resource": res, "upload_id": id.New()}
		if res == "master_data" {
			body["dataset"] = "breeds"
		}
		want(t, e.post(onlyImport, "/v1/imports", body), 403, "forbidden")
	}
	// Peran dengan livestock.manage tapi tanpa master.manage: master_data 403, ternak boleh.
	_, ls := e.h.makeUser("im_livestock", "import.manage", "livestock.manage")
	want(t, e.post(ls, "/v1/imports", map[string]any{"resource": "master_data", "dataset": "breeds", "upload_id": id.New()}), 403, "forbidden")

	// 💰: Farm Manager (tanpa finance.view) mengunggah kolom Harga Beli → diabaikan, tak disimpan, tak ada biaya.
	exp0 := e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1`, DevFarmID)
	rowsFile := imCSV(imIntakeHeader, imIntakeRow(imWith(imGood("IMP-301"), map[string]string{"purchase_price": "3000000", "supplier": "CV Maju Berkah"})))
	imp := e.createOK(imMgr, "livestock_intakes", "", rowsFile)
	if imNum(imp, "valid_count") != 1 {
		t.Fatalf("impor manajer: %v", imp)
	}
	mrow := imRow(e.rows(imMgr, imStr(imp, "id"), ""), 2)
	if _, has := imMap(mrow, "data")["purchase_price_amount"]; has {
		t.Fatalf("data baris memuat 💰 untuk manajer: %v", mrow)
	}
	e.must(e.post(mgr, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{}), 202, "commit manajer")
	if e.str(`SELECT coalesce(purchase_price_amount::text, 'null') FROM livestock WHERE eartag = 'IMP-301'`) != "null" || e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1`, DevFarmID) != exp0 {
		t.Fatal("kolom 💰 dari pengimpor tanpa izin harus diabaikan sepenuhnya")
	}
	// Dengan finance.view (super admin) harga tersimpan & biaya terposting; manajer yang membaca barisnya TIDAK melihat harga.
	imp = e.createOK(imSuper, "livestock_intakes", "", imCSV(imIntakeHeader, imIntakeRow(imWith(imGood("IMP-302"), map[string]string{"purchase_price": "3000000"}))))
	if imMap(imRow(e.rows(imSuper, imStr(imp, "id"), ""), 2), "data")["purchase_price_amount"].(float64) != 3000000 {
		t.Fatal("super admin harus melihat harga di pratinjau")
	}
	pm := imRow(e.rows(imMgr, imStr(imp, "id"), ""), 2)
	if _, has := imMap(pm, "data")["purchase_price_amount"]; has {
		t.Fatalf("manajer melihat 💰 pada impor milik orang lain: %v", pm)
	}
	if raw := fmt.Sprint(e.get(mgr, "/v1/imports/"+imStr(imp, "id")).Body); strings.Contains(raw, "3000000") {
		t.Fatalf("detail impor membocorkan nominal: %s", raw)
	}
	e.must(e.post(sup, "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{}), 202, "commit super")
	if e.n(`SELECT count(*) FROM expenses WHERE farm_id = $1 AND description = 'Pembelian ternak IMP-302' AND amount = 3000000`, DevFarmID) != 1 {
		t.Fatal("biaya pembelian dari impor super admin")
	}

	// Lingkup izin pada riwayat: pengguna ls (hanya ternak) tidak melihat impor master data.
	mi := e.createOK(imSuper, "master_data", "breeds", imCSV([]string{"Nama"}, []string{"Ras Lingkup"}))
	l := e.must(e.get(ls, "/v1/imports"), 200, "riwayat ls")
	for _, x := range l.Body["data"].([]any) {
		if imStr(x, "resource") == "master_data" {
			t.Fatalf("riwayat memuat impor di luar izin tulis pemanggil: %v", x)
		}
	}
	want(t, e.get(ls, "/v1/imports/"+imStr(mi, "id")), 404, "not_found")
	want(t, e.post(ls, "/v1/imports/"+imStr(mi, "id")+"/commit", map[string]any{}), 403, "forbidden")
	want(t, e.post(ls, "/v1/imports/"+imStr(mi, "id")+"/cancel", nil), 403, "forbidden")

	// Lingkup farm: pengguna farm lain → 404 (bukan 403), riwayat kosong.
	farm2 := id.New()
	e.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Dua', 'Dua')`, farm2)
	uid2, tok2 := e.h.makeUser("im_farm2", "import.manage", "livestock.manage", "weighing.manage", "master.manage")
	e.exec(`INSERT INTO farm_members (farm_id, user_id, role_id) SELECT $1, $2, role_id FROM farm_members WHERE user_id = $2`, farm2, uid2)
	hdr := map[string]string{"X-Farm-Id": farm2}
	r := e.h.do("GET", "/v1/imports/"+imStr(imp, "id"), tok2, nil, hdr)
	want(t, r, 404, "not_found")
	if l := e.h.do("GET", "/v1/imports", tok2, nil, hdr); l.Status != 200 || len(l.Body["data"].([]any)) != 0 {
		t.Fatalf("riwayat farm lain: %d %v", l.Status, l.Body)
	}
	hdr["Idempotency-Key"] = "im-farm2-commit"
	want(t, e.h.do("POST", "/v1/imports/"+imStr(imp, "id")+"/commit", tok2, map[string]any{}, hdr), 404, "not_found")
	if e.h.do("GET", "/v1/imports/"+imStr(imp, "id")+"/rows", tok2, nil, map[string]string{"X-Farm-Id": farm2}).Status != 404 {
		t.Fatal("baris impor farm lain harus 404")
	}
	// Unggahan milik farm lain tidak bisa dipakai.
	up := e.upload(imSuper, imCSV([]string{"eartag", "weight_kg"}, []string{"X", "1"}))
	r = e.h.do("POST", "/v1/imports", tok2, map[string]any{"resource": "weighings", "upload_id": up}, map[string]string{"X-Farm-Id": farm2, "Idempotency-Key": "im-farm2-create"})
	want(t, r, 422, "validation_failed")
	// Tanpa Idempotency-Key → 400.
	want(t, e.h.do("POST", "/v1/imports", sup, map[string]any{}, nil), 400, "bad_request")
}

// ---------------------------------------------------------------------------------------------------------
// atomik, batal, kedaluwarsa, replay pembuatan

func TestImKomitAtomikBatalKedaluwarsa(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	data := imCSV(imIntakeHeader,
		imIntakeRow(imGood("IMP-401")), imIntakeRow(imGood("IMP-402")), imIntakeRow(imGood("IMP-403")))
	imp := e.createOK(imSuper, "livestock_intakes", "", data)
	importID := imStr(imp, "id")
	if imNum(imp, "valid_count") != 3 {
		t.Fatalf("pratinjau: %v", imp)
	}
	// Konflik baru sebelum commit: eartag baris ke-3 dibuat orang lain → impor gagal, tak ada yang tertulis.
	e.must(e.post(sup, "/v1/livestock-intakes", map[string]any{"eartag": "IMP-403", "sex": "male", "origin": "purchase", "entry_date": imToday(),
		"initial_weight_g": 30000, "pen_id": devUUID(101)}), 201, "ternak tunggal")
	cd := atData(e.must(e.post(sup, "/v1/imports/"+importID+"/commit", map[string]any{}), 202, "commit bentrok"))
	er := imMap(cd, "error")
	if imStr(cd, "status") != "failed" || !strings.HasPrefix(imStr(er, "message"), "Baris 4: ") || imStr(er, "code") != "commit_failed" {
		t.Fatalf("commit bentrok: %v", cd)
	}
	if e.n(`SELECT count(*) FROM livestock WHERE eartag IN ('IMP-401', 'IMP-402')`) != 0 {
		t.Fatal("komit atomik: baris 1–2 tidak boleh tertulis")
	}
	if e.n(`SELECT count(*) FROM weighings w JOIN livestock l ON l.id = w.livestock_id WHERE l.eartag IN ('IMP-401', 'IMP-402')`) != 0 {
		t.Fatal("komit atomik: efek turunan juga dibatalkan")
	}
	if g := atData(e.must(e.get(sup, "/v1/imports/"+importID), 200, "detail")); imStr(g, "status") != "failed" || fmt.Sprint(g["allowed_actions"]) != "[]" {
		t.Fatalf("detail gagal: %v", g)
	}

	// Batal: validated → cancelled; commit sesudahnya 409; baris dibuang.
	imp = e.createOK(imSuper, "livestock_intakes", "", imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-410"))))
	cid := imStr(imp, "id")
	cc := atData(e.must(e.post(sup, "/v1/imports/"+cid+"/cancel", nil), 200, "batal"))
	if imStr(cc, "status") != "cancelled" || fmt.Sprint(cc["allowed_actions"]) != "[]" {
		t.Fatalf("batal: %v", cc)
	}
	r := e.post(sup, "/v1/imports/"+cid+"/commit", map[string]any{})
	want(t, r, 409, "state_conflict")
	want(t, e.post(sup, "/v1/imports/"+cid+"/cancel", nil), 409, "state_conflict")
	if e.n(`SELECT count(*) FROM import_rows WHERE import_id = $1`, cid) != 0 {
		t.Fatal("baris dibuang setelah batal")
	}
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_type = 'import' AND entity_id = $1 AND action = 'import.cancel'`, cid) != 1 {
		t.Fatal("audit batal")
	}

	// Kedaluwarsa 72 jam: tampil expired, commit/batal ditolak.
	imp = e.createOK(imSuper, "livestock_intakes", "", imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-420"))))
	xid := imStr(imp, "id")
	e.exec(`UPDATE imports SET expires_at = now() - interval '1 minute' WHERE id = $1`, xid)
	if g := atData(e.must(e.get(sup, "/v1/imports/"+xid), 200, "detail")); imStr(g, "status") != "expired" || fmt.Sprint(g["allowed_actions"]) != "[]" {
		t.Fatalf("expired: %v", g)
	}
	r = e.post(sup, "/v1/imports/"+xid+"/commit", map[string]any{})
	want(t, r, 409, "state_conflict")
	if errMsg(r) != "Impor sudah kedaluwarsa. Unggah ulang berkas." {
		t.Fatalf("pesan: %q", errMsg(r))
	}
	want(t, e.post(sup, "/v1/imports/"+xid+"/cancel", nil), 409, "state_conflict")
	if l := e.must(e.get(sup, "/v1/imports?status=expired"), 200, "saring expired"); imNum(l.Body["page"], "total") != 1 {
		t.Fatalf("saringan expired: %v", l.Body["page"])
	}
	if n, err := ImporService.PurgeExpired(context.Background()); err != nil || n < 1 {
		t.Fatalf("PurgeExpired: %d %v", n, err)
	}
	if e.n(`SELECT count(*) FROM import_rows WHERE import_id = $1`, xid) != 0 {
		t.Fatal("baris kedaluwarsa harus dibuang")
	}

	// Replay pembuatan (kunci sama): satu impor saja, respons sama.
	up := e.upload(imSuper, imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-430"))))
	body := map[string]any{"resource": "livestock_intakes", "upload_id": up}
	n0 := e.n(`SELECT count(*) FROM imports`)
	r1 := e.postKey(sup, "/v1/imports", "im-create-replay", body)
	r2 := e.postKey(sup, "/v1/imports", "im-create-replay", body)
	if r1.Status != 202 || r2.Status != 202 || r2.Header.Get("Idempotent-Replayed") != "true" || imStr(atData(r1), "id") != imStr(atData(r2), "id") || e.n(`SELECT count(*) FROM imports`) != n0+1 {
		t.Fatalf("replay: %d %d %v", r1.Status, r2.Status, r2.Body)
	}
	// Kunci sama + badan lain → 422 idempotency_key_reused.
	r3 := e.postKey(sup, "/v1/imports", "im-create-replay", map[string]any{"resource": "weighings", "upload_id": up})
	want(t, r3, 422, "validation_failed")
}

// ---------------------------------------------------------------------------------------------------------
// aksi massal

func (e *imEnv) animals(prefix string, n int, pen, block string) []string {
	e.t.Helper()
	var ids []string
	for i := 0; i < n; i++ {
		tag := fmt.Sprintf("%s-%03d", prefix, i+1)
		r := e.must(e.post(e.tok(imSuper), "/v1/livestock-intakes", map[string]any{"eartag": tag, "sex": "male", "origin": "purchase", "entry_date": imToday(),
			"initial_weight_g": 30000 + i*100, "pen_id": pen, "block_id": block}), 201, "ternak "+tag)
		_ = r
		ids = append(ids, e.str(`SELECT id::text FROM livestock WHERE eartag = $1`, tag))
	}
	return ids
}

func imResults(d map[string]any) (ok, failed map[string]string) {
	ok, failed = map[string]string{}, map[string]string{}
	for _, x := range d["results"].([]any) {
		tag := imStr(x, "eartag")
		if imStr(x, "status") == "ok" {
			ok[tag] = ""
		} else {
			failed[tag] = imStr(imMap(x, "error"), "message")
		}
	}
	return
}

func TestImAksiMassal(t *testing.T) {
	e := newImEnv(t)
	sup, mgr, abk := e.tok(imSuper), e.tok(imMgr), e.tok(imABK)
	a := e.animals("BLK", 4, devUUID(101), devUUID(201)) // K1-A1
	bulk := func(tok string, body map[string]any) resp { return e.post(tok, "/v1/livestock/bulk-actions", body) }
	sel := func(ids ...string) map[string]any { return map[string]any{"ids": ids} }

	// ---- validasi permintaan ----
	r := bulk(sup, map[string]any{"action": "terbang", "selection": sel(a[0]), "params": map[string]any{}})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["action"] != "Aksi tidak dikenal." {
		t.Fatalf("aksi: %v", r.Body)
	}
	r = bulk(sup, map[string]any{"action": "change_condition", "params": map[string]any{"condition": "weak"}})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["selection"] != "Pilih ternak terlebih dahulu." {
		t.Fatalf("selection: %v", r.Body)
	}
	r = bulk(sup, map[string]any{"action": "change_condition", "selection": map[string]any{"ids": []string{}}, "params": map[string]any{"condition": "weak"}})
	want(t, r, 422, "validation_failed")
	many := make([]string, 501)
	for i := range many {
		many[i] = id.New()
	}
	r = bulk(sup, map[string]any{"action": "change_condition", "selection": sel(many...), "params": map[string]any{"condition": "weak"}})
	want(t, r, 422, "out_of_range")
	if errMsg(r) != "Maksimal 500 ternak per aksi." {
		t.Fatalf("501: %q", errMsg(r))
	}
	r = bulk(sup, map[string]any{"action": "change_condition", "selection": map[string]any{"ids": []string{a[0]}, "filter": map[string]any{}, "expected_count": 1}, "params": map[string]any{"condition": "weak"}})
	want(t, r, 422, "validation_failed")
	r = bulk(sup, map[string]any{"action": "change_condition", "selection": sel(a[0]), "params": map[string]any{"condition": "sick"}})
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["params.condition"] != "Kondisi Sakit dicatat lewat Kesehatan & Treatment." {
		t.Fatalf("sick: %v", r.Body)
	}
	r = bulk(sup, map[string]any{"action": "move_pen", "selection": sel(a[0]), "params": map[string]any{"to_pen_id": id.New()}})
	want(t, r, 422, "validation_failed")
	r = bulk(sup, map[string]any{"action": "move_pen", "selection": sel(a[0]), "params": map[string]any{"to_pen_id": devUUID(102), "date": imDate(2)}})
	want(t, r, 422, "validation_failed")
	r = bulk(sup, map[string]any{"action": "mark_exited", "selection": sel(a[0]), "params": map[string]any{}})
	want(t, r, 422, "validation_failed")
	r = bulk(sup, map[string]any{"action": "assign_partner", "selection": sel(a[0]), "params": map[string]any{}})
	want(t, r, 422, "validation_failed")
	r = bulk(sup, map[string]any{"action": "assign_partner", "selection": sel(a[0]), "params": map[string]any{"partner_id": id.New()}})
	want(t, r, 422, "validation_failed")

	// ---- izin ----
	want(t, bulk(abk, map[string]any{"action": "change_condition", "selection": sel(a[0]), "params": map[string]any{"condition": "weak"}}), 403, "forbidden")
	_, onlyManage := e.h.makeUser("im_bulk_manage", "livestock.manage")
	for _, c := range []map[string]any{
		{"action": "move_pen", "selection": sel(a[0]), "params": map[string]any{"to_pen_id": devUUID(102), "to_block_id": devUUID(211)}},
		{"action": "mark_exited", "selection": sel(a[0]), "params": map[string]any{"exit_category": "grant"}},
		{"action": "assign_partner", "selection": sel(a[0]), "params": map[string]any{"partner_id": nil}},
	} {
		r = bulk(onlyManage, c)
		want(t, r, 403, "forbidden")
		if errMsg(r) != "Anda tidak memiliki izin untuk aksi ini." {
			t.Fatalf("pesan 403: %q", errMsg(r))
		}
	}
	if r = bulk(onlyManage, map[string]any{"action": "change_condition", "selection": sel(a[0]), "params": map[string]any{"condition": "weak"}}); r.Status != 200 {
		t.Fatalf("change_condition hanya perlu livestock.manage: %d %v", r.Status, r.Body)
	}

	// ---- change_condition ----
	cond := func(id string) string { return e.str(`SELECT condition FROM livestock WHERE id = $1`, id) }
	d := atData(e.must(bulk(sup, map[string]any{"action": "change_condition", "selection": sel(a[1], a[2], id.New()), "params": map[string]any{"condition": "nursing"}}), 200, "kondisi"))
	if imNum(d, "requested") != 3 || imNum(d, "succeeded") != 2 || imNum(d, "failed") != 1 || cond(a[1]) != "nursing" || cond(a[2]) != "nursing" {
		t.Fatalf("kondisi: %v", d)
	}
	if _, bad := imResults(d); len(bad) != 1 || bad[""] != "Ternak tidak ditemukan." {
		t.Fatalf("id tak dikenal: %v", d["results"])
	}
	// dry_run: hasil dihitung tanpa menulis.
	d = atData(e.must(bulk(sup, map[string]any{"action": "change_condition", "dry_run": true, "selection": sel(a[3]), "params": map[string]any{"condition": "weaned"}}), 200, "dry"))
	if d["dry_run"] != true || imNum(d, "succeeded") != 1 || cond(a[3]) != "healthy" {
		t.Fatalf("dry_run: %v cond=%s", d, cond(a[3]))
	}
	// ternak sakit tak diubah (riwayat kesehatan utuh).
	e.exec(`UPDATE livestock SET condition = 'sick' WHERE id = $1`, a[3])
	d = atData(e.must(bulk(sup, map[string]any{"action": "change_condition", "selection": sel(a[3]), "params": map[string]any{"condition": "healthy"}}), 200, "sakit"))
	if _, bad := imResults(d); imNum(d, "failed") != 1 || bad["BLK-004"] != "Ternak sedang sakit. Tandai sembuh lewat Kesehatan & Treatment." || cond(a[3]) != "sick" {
		t.Fatalf("sakit: %v", d)
	}
	e.exec(`UPDATE livestock SET condition = 'healthy' WHERE id = $1`, a[3])
	if e.n(`SELECT count(*) FROM audit_log WHERE entity_type = 'livestock' AND entity_id = $1 AND action = 'livestock.update'`, a[1]) != 1 {
		t.Fatal("audit per ternak")
	}

	// ---- assign_partner ----
	partner := e.str(`SELECT id::text FROM partners WHERE farm_id = $1 ORDER BY id LIMIT 1`, DevFarmID)
	d = atData(e.must(bulk(sup, map[string]any{"action": "assign_partner", "selection": sel(a[0], a[1]), "params": map[string]any{"partner_id": partner}}), 200, "mitra"))
	if imNum(d, "succeeded") != 2 || e.n(`SELECT count(*) FROM livestock WHERE id IN ($1, $2) AND partner_id = $3`, a[0], a[1], partner) != 2 {
		t.Fatalf("mitra: %v", d)
	}
	d = atData(e.must(bulk(sup, map[string]any{"action": "assign_partner", "selection": sel(a[0]), "params": map[string]any{"partner_id": nil}}), 200, "lepas mitra"))
	if imNum(d, "succeeded") != 1 || e.n(`SELECT count(*) FROM livestock WHERE id = $1 AND partner_id IS NULL`, a[0]) != 1 {
		t.Fatalf("lepas mitra: %v", d)
	}

	// ---- move_pen: satu dokumen per kelompok lokasi asal ----
	b := e.animals("MOV", 2, devUUID(102), devUUID(211)) // K2-A1 (kelompok lain)
	pre := e.n(`SELECT count(*) FROM transfers WHERE farm_id = $1`, DevFarmID)
	d = atData(e.must(bulk(mgr, map[string]any{"action": "move_pen", "selection": sel(a[0], a[1], b[0], b[1]),
		"params": map[string]any{"to_pen_id": devUUID(103), "to_block_id": devUUID(221), "reason": "capacity", "note": "uji massal"}}), 200, "pindah"))
	if imNum(d, "succeeded") != 4 || imNum(d, "failed") != 0 || len(d["documents"].([]any)) != 2 || e.n(`SELECT count(*) FROM transfers WHERE farm_id = $1`, DevFarmID) != pre+2 {
		t.Fatalf("pindah: %v", d)
	}
	for _, x := range d["documents"].([]any) {
		if !strings.HasPrefix(imStr(x, "number"), "MUTASI-") {
			t.Fatalf("nomor dokumen: %v", x)
		}
	}
	if e.n(`SELECT count(*) FROM livestock WHERE id IN ($1, $2, $3, $4) AND pen_id = $5 AND block_id = $6`, a[0], a[1], b[0], b[1], devUUID(103), devUUID(221)) != 4 {
		t.Fatal("ternak harus berpindah")
	}
	if e.n(`SELECT count(*) FROM livestock_movements WHERE livestock_id = $1 AND type = 'transfer_in' AND transfer_id IS NOT NULL`, a[0]) < 1 {
		t.Fatal("riwayat lokasi ternak")
	}
	// Sudah di lokasi tujuan, sudah keluar, kapasitas blok (sebagian gagal tak membatalkan yang lain).
	e.exec(`UPDATE blocks SET capacity = (SELECT count(*) FROM livestock WHERE block_id = $1 AND status = 'active') + 2 WHERE id = $1`, devUUID(222)) // sisa kapasitas K3-A2 = 2
	e.exec(`UPDATE livestock SET status = 'exited' WHERE id = $1`, a[3])
	d = atData(e.must(bulk(sup, map[string]any{"action": "move_pen", "selection": sel(a[0], a[2], a[3], b[0], b[1]),
		"params": map[string]any{"to_pen_id": devUUID(103), "to_block_id": devUUID(222)}}), 200, "pindah sebagian"))
	_, bad := imResults(d)
	if imNum(d, "requested") != 5 || bad["BLK-004"] != "Ternak sudah keluar dari farm." {
		t.Fatalf("pindah sebagian: %v", d)
	}
	if imNum(d, "succeeded") != 2 || imNum(d, "failed") != 3 {
		t.Fatalf("kapasitas 2 → 2 berhasil, 3 gagal: %v", d)
	}
	for tag, m := range bad {
		if tag != "BLK-004" && !strings.Contains(m, "tidak cukup") && !strings.Contains(m, "penuh") {
			t.Errorf("galat kapasitas %s: %q", tag, m)
		}
	}
	// Tujuan sama dengan lokasi sekarang.
	d = atData(e.must(bulk(sup, map[string]any{"action": "move_pen", "selection": sel(a[1]),
		"params": map[string]any{"to_pen_id": devUUID(103), "to_block_id": devUUID(221)}}), 200, "tujuan sama"))
	if _, bad := imResults(d); bad["BLK-002"] != "Ternak sudah berada di lokasi tujuan." && imNum(d, "failed") != 1 {
		t.Fatalf("tujuan sama: %v", d)
	}
	// Tanpa to_block_id: server memilih blok yang muat; dry_run tidak membuat dokumen.
	pre = e.n(`SELECT count(*) FROM transfers WHERE farm_id = $1`, DevFarmID)
	d = atData(e.must(bulk(sup, map[string]any{"action": "move_pen", "dry_run": true, "selection": sel(a[2]), "params": map[string]any{"to_pen_id": devUUID(101)}}), 200, "dry pindah"))
	if imNum(d, "succeeded") != 1 || len(d["documents"].([]any)) != 0 || e.n(`SELECT count(*) FROM transfers WHERE farm_id = $1`, DevFarmID) != pre {
		t.Fatalf("dry pindah: %v", d)
	}

	// ---- selection filter + selection_changed ----
	e.exec(`UPDATE livestock SET status = 'active' WHERE id = $1`, a[3])
	filter := map[string]any{"q": "BLK-"}
	cnt := e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'BLK-%' AND status = 'active'`)
	r = bulk(sup, map[string]any{"action": "change_condition", "selection": map[string]any{"filter": filter, "expected_count": cnt + 1}, "params": map[string]any{"condition": "adapting"}})
	want(t, r, 422, "selection_changed")
	if errMsg(r) != "Jumlah ternak berubah sejak dipilih. Muat ulang lalu pilih lagi." {
		t.Fatalf("pesan: %q", errMsg(r))
	}
	d = atData(e.must(bulk(sup, map[string]any{"action": "change_condition", "selection": map[string]any{"filter": filter, "expected_count": cnt}, "params": map[string]any{"condition": "adapting"}}), 200, "filter"))
	if imNum(d, "requested") != cnt || imNum(d, "succeeded") != cnt || e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'BLK-%' AND status = 'active' AND condition = 'adapting'`) != cnt {
		t.Fatalf("filter: %v", d)
	}
	want(t, bulk(sup, map[string]any{"action": "change_condition", "selection": map[string]any{"filter": map[string]any{"bukan": 1}, "expected_count": 1}, "params": map[string]any{"condition": "weak"}}), 400, "bad_request")

	// ---- mark_exited ----
	c := e.animals("EXT", 2, devUUID(101), devUUID(202))
	pre = e.n(`SELECT count(*) FROM livestock_exits WHERE farm_id = $1`, DevFarmID)
	body := map[string]any{"action": "mark_exited", "selection": sel(c[0], c[1]), "params": map[string]any{"exit_category": "grant", "destination": "Pesantren", "note": "hibah"}}
	key := "im-bulk-exit"
	r1 := e.postKey(sup, "/v1/livestock/bulk-actions", key, body)
	d = atData(e.must(r1, 200, "keluar"))
	if imNum(d, "succeeded") != 2 || e.n(`SELECT count(*) FROM livestock_exits WHERE farm_id = $1`, DevFarmID) != pre+2 ||
		e.n(`SELECT count(*) FROM livestock WHERE id IN ($1, $2) AND status = 'exited'`, c[0], c[1]) != 2 {
		t.Fatalf("keluar: %v", d)
	}
	// Replay idempoten: respons sama, tak ada catatan keluar ganda.
	r2 := e.postKey(sup, "/v1/livestock/bulk-actions", key, body)
	if r2.Status != 200 || r2.Header.Get("Idempotent-Replayed") != "true" || e.n(`SELECT count(*) FROM livestock_exits WHERE farm_id = $1`, DevFarmID) != pre+2 {
		t.Fatalf("replay: %d", r2.Status)
	}
	// Ulang dengan kunci baru: sudah keluar → gagal per ternak, tak membuat catatan baru; tak ada aksi balik.
	d = atData(e.must(bulk(sup, body), 200, "keluar lagi"))
	if imNum(d, "failed") != 2 || e.n(`SELECT count(*) FROM livestock_exits WHERE farm_id = $1`, DevFarmID) != pre+2 {
		t.Fatalf("keluar lagi: %v", d)
	}
	if _, bad := imResults(d); bad["EXT-001"] != "Ternak sudah keluar dari farm." {
		t.Fatalf("pesan: %v", bad)
	}

	// ---- lingkup farm ----
	farm2 := id.New()
	e.exec(`INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Tiga', 'Tiga')`, farm2)
	uid2, tok2 := e.h.makeUser("im_bulk_farm2", "livestock.manage", "exit.manage")
	e.exec(`INSERT INTO farm_members (farm_id, user_id, role_id) SELECT $1, $2, role_id FROM farm_members WHERE user_id = $2`, farm2, uid2)
	d = atData(e.must(e.h.do("POST", "/v1/livestock/bulk-actions", tok2, map[string]any{"action": "mark_exited", "selection": sel(a[2]), "params": map[string]any{"exit_category": "other"}},
		map[string]string{"X-Farm-Id": farm2, "Idempotency-Key": "im-bulk-f2"}), 200, "farm lain"))
	if imNum(d, "failed") != 1 || e.str(`SELECT status FROM livestock WHERE id = $1`, a[2]) != "active" {
		t.Fatalf("ternak farm lain harus gagal tak ditemukan: %v", d)
	}
}

// ---------------------------------------------------------------------------------------------------------
// konkurensi & periode ditutup pada aksi massal

func TestImKonkurensiCommit(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	data := imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-501")), imIntakeRow(imGood("IMP-502")), imIntakeRow(imGood("IMP-503")))
	imp := e.createOK(imSuper, "livestock_intakes", "", data)
	importID := imStr(imp, "id")
	const n = 4
	var wg sync.WaitGroup
	codes := make([]int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := e.postKey(sup, "/v1/imports/"+importID+"/commit", fmt.Sprintf("im-par-%d", i), map[string]any{})
			codes[i] = r.Status
		}(i)
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, c := range codes {
		switch c {
		case 202:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != n-1 {
		t.Fatalf("commit paralel: %v (mau tepat satu 202)", codes)
	}
	if e.n(`SELECT count(*) FROM livestock WHERE eartag LIKE 'IMP-5%'`) != 3 {
		t.Fatal("tepat tiga ternak, tanpa ganda")
	}
	// Dua impor berbeda dengan eartag sama dikomit paralel: satu menang, satu gagal bersih (failed), tanpa ganda.
	a := e.createOK(imSuper, "livestock_intakes", "", imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-510"))))
	b := e.createOK(imSuper, "livestock_intakes", "", imCSV(imIntakeHeader, imIntakeRow(imGood("IMP-510"))))
	res := make([]map[string]any, 2)
	for i, x := range []map[string]any{a, b} {
		wg.Add(1)
		go func(i int, x map[string]any) {
			defer wg.Done()
			r := e.postKey(sup, "/v1/imports/"+imStr(x, "id")+"/commit", fmt.Sprintf("im-par2-%d", i), map[string]any{})
			res[i] = atData(r)
		}(i, x)
	}
	wg.Wait()
	st := []string{imStr(res[0], "status"), imStr(res[1], "status")}
	if !((st[0] == "committed" && st[1] == "failed") || (st[0] == "failed" && st[1] == "committed")) || e.n(`SELECT count(*) FROM livestock WHERE eartag = 'IMP-510'`) != 1 {
		t.Fatalf("impor bentrok paralel: %v", st)
	}
}

// Ternak keluar tidak memposting keuangan: modul Ternak tidak memeriksa periode pada keluar manual, sehingga aksi
// massal (yang "persis exit.Create") berperilaku sama dengan endpoint tunggalnya — diuji berdampingan.
func TestImAksiMassalPeriodeDitutup(t *testing.T) {
	e := newImEnv(t)
	sup := e.tok(imSuper)
	ids := e.animals("PRD", 2, devUUID(101), devUUID(201))
	pkey, pdate := monthsAgo(2)
	e.exec(`UPDATE livestock SET entry_date = $1::date - 30 WHERE id = ANY($2::uuid[])`, pdate, ids)
	if r := e.h.closePeriod(sup, pkey); r.Status != 200 && r.Status != 201 {
		t.Fatalf("tutup periode: %d %v", r.Status, r.Body)
	}
	single := e.post(sup, "/v1/livestock-exits", map[string]any{"livestock_id": ids[0], "category": "other", "exit_date": pdate})
	r := e.post(sup, "/v1/livestock/bulk-actions", map[string]any{"action": "mark_exited", "selection": map[string]any{"ids": ids[1:]},
		"params": map[string]any{"exit_category": "other", "exit_date": pdate}})
	d := atData(e.must(r, 200, "massal"))
	if (single.Status == 201) != (imNum(d, "succeeded") == 1) {
		t.Fatalf("massal harus sama dengan endpoint tunggal: tunggal=%d %v; massal=%v", single.Status, single.Body, d)
	}
}

// Ukuran: berkas besar divalidasi sinkron. Dijalankan hanya bila AFMS_IM_BIG=<jumlah baris> (pengukuran manual).
func TestImUkuranBesar(t *testing.T) {
	nStr := os.Getenv("AFMS_IM_BIG")
	if nStr == "" {
		t.Skip("AFMS_IM_BIG belum diatur")
	}
	n, _ := strconv.Atoi(nStr)
	e := newImEnv(t)
	rows := [][]string{imIntakeHeader}
	for i := 0; i < n; i++ {
		rows = append(rows, imIntakeRow(imWith(imGood(fmt.Sprintf("BIG-%05d", i)), map[string]string{"pen": "K3"})))
	}
	t0 := time.Now()
	imp := e.createOK(imSuper, "livestock_intakes", "", imCSV(rows...))
	t.Logf("validasi %d baris: %v (valid=%v error=%v)", n, time.Since(t0), imp["valid_count"], imp["error_count"])
	t0 = time.Now()
	cd := atData(e.must(e.post(e.tok(imSuper), "/v1/imports/"+imStr(imp, "id")+"/commit", map[string]any{"skip_invalid_rows": true}), 202, "commit"))
	t.Logf("commit: %v status=%v", time.Since(t0), cd["status"])
}

// Semua endpoint modul ini (importer.* ×8 + livestock.BulkAction) terdaftar dan bukan stub 501.
func TestImSemuaRuteTerdaftar(t *testing.T) {
	e := newImEnv(t)
	n := 0
	for _, rt := range designedRoutes {
		if strings.HasPrefix(rt.Handler, "importer.") || rt.Handler == "livestock.BulkAction" {
			n++
			if !e.h.app.Router.Implemented(rt) {
				t.Errorf("%s %s (%s) belum terdaftar", rt.Method, rt.Path, rt.Handler)
			}
			if !rt.Idempotent && rt.Method == "POST" {
				t.Errorf("%s %s harus 🔁", rt.Method, rt.Path)
			}
		}
	}
	if n != 9 {
		t.Fatalf("jumlah rute modul impor: %d, mau 9", n)
	}
}
