package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Uji modul Ternak: seluruh endpoint lewat router (izin, 💰, lingkup farm, idempotensi, konkurensi).

type tkEnv struct {
	*harness
	dir                *ternak.MemoryDirectory
	sup, mgr, abk, fin string
	seq                atomic.Int64
}

func newTK(t *testing.T) *tkEnv {
	t.Helper()
	var dir *ternak.MemoryDirectory
	old := ternakPorts
	ternakPorts = func(d *db.DB) ternak.Ports {
		dir = tkDevDirectory(d)
		p := dir.Ports()
		p.Costs = ternakCosts{d: d}
		return p
	}
	t.Cleanup(func() { ternakPorts = old })
	h := newHarness(t)
	return &tkEnv{harness: h, dir: dir, sup: h.login("superadmin@afms.test"), mgr: h.login("manager@afms.test"),
		abk: h.login("abk@afms.test"), fin: h.login("finance@afms.test")}
}

func (k *tkEnv) post(tok, path string, body any) resp {
	return k.do("POST", path, tok, body, map[string]string{"Idempotency-Key": fmt.Sprintf("tk-%d", k.seq.Add(1))})
}

func tkData(r resp) map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func tkList(r resp) []any {
	d, _ := r.Body["data"].([]any)
	return d
}

func tkSummary(r resp) map[string]any {
	s, _ := r.Body["summary"].(map[string]any)
	return s
}

func tkField(r resp, field string) (code, msg string) {
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		if m["field"] == field {
			return m["code"].(string), m["message"].(string)
		}
	}
	return "", ""
}

func tkErrMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

func tkExpect(t *testing.T, r resp, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %s, dapat %d %s: %v", status, code, r.Status, errCode(r), r.Body)
	}
}

func tkToday() string { return time.Now().In(httpx.Jakarta).Format("2006-01-02") }

// ID seed dev (lihat seed_ternak.go).
var (
	tkK1A1 = tkSid(201)
	tkK1B2 = tkSid(204)
	tkK2A1 = tkSid(211)
	tkK3B1 = tkSid(223)
	tkK3B2 = tkSid(224) // blok karantina
	tkPen1 = tkSid(101)
	tkPen2 = tkSid(102)
	tkPen3 = tkSid(103)
)

func tkLivestockID(i int) string { return tkSid(1001 + i) } // DMB-0090 + i

func tkAnimal(t *testing.T, k *tkEnv, eartag string) map[string]any {
	t.Helper()
	r := k.do("GET", "/v1/livestock/resolve?eartag="+eartag, k.mgr, nil, nil)
	tkExpect(t, r, 200, "")
	return tkData(r)
}

func tkIntake(eartag string, extra map[string]any) map[string]any {
	b := map[string]any{"eartag": eartag, "sex": "male", "origin": "purchase", "supplier_id": tkSid(3001), "entry_date": tkToday(),
		"initial_weight_g": 27800, "pen_id": tkPen1, "block_id": tkK1A1}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func TestTernakSemuaRuteTerdaftar(t *testing.T) {
	h := newHarness(t)
	n := 0
	for _, rt := range designedRoutes {
		name := rt.Handler
		if name == "livestock.BulkAction" { // rute web (dokumen lain), bukan milik cakupan 02-ternak
			continue
		}
		for _, p := range []string{"livestock.", "intake.", "weighing.", "health.", "quarantine.", "exit.", "mortality.", "lookup.Livestock", "lookup.Breeds", "lookup.TreatmentTypes", "lookup.HealthComplaints"} {
			if strings.HasPrefix(name, p) {
				n++
				if !h.app.Router.Implemented(rt) {
					t.Errorf("rute %s %s (%s) belum punya handler", rt.Method, rt.Path, name)
				}
			}
		}
	}
	if n != 33 {
		t.Fatalf("mau 33 rute modul ternak pada desain, dapat %d", n)
	}
}

func TestTernakDaftarDetailDanIzin(t *testing.T) {
	k := newTK(t)
	r := k.do("GET", "/v1/livestock?status=active", k.mgr, nil, nil)
	tkExpect(t, r, 200, "")
	pg := r.Body["page"].(map[string]any)
	if pg["total"].(float64) != 12 || len(tkList(r)) != 12 {
		t.Fatalf("total mau 12: %v", pg)
	}
	sm := tkSummary(r)
	if sm["sick_count"].(float64) != 1 || sm["quarantined_count"].(float64) != 1 || sm["total_weight_g"].(float64) != 422000 {
		t.Fatalf("summary: %v", sm)
	}
	// saringan & pencarian: summary tidak ikut
	r = k.do("GET", "/v1/livestock?q=0101&limit=5", k.mgr, nil, nil)
	if r.Body["page"].(map[string]any)["total"].(float64) != 1 || tkSummary(r)["sick_count"].(float64) != 1 {
		t.Fatalf("q: %v", r.Body)
	}
	r = k.do("GET", "/v1/livestock?q=ZZZ", k.mgr, nil, nil)
	if r.Body["page"].(map[string]any)["total"].(float64) != 0 || len(tkList(r)) != 0 || tkSummary(r)["sick_count"].(float64) != 1 {
		t.Fatalf("kosong karena saringan: %v", r.Body)
	}
	for _, q := range []string{"condition=sick", "is_quarantined=true", "sex=female", "pen_id=" + tkPen3, "block_id=" + tkK3B2, "sort=-last_weight_g", "sort=-entry_date", "supplier_id=" + tkSid(3001)} {
		if r = k.do("GET", "/v1/livestock?"+q, k.mgr, nil, nil); r.Status != 200 {
			t.Fatalf("%s: %d %v", q, r.Status, r.Body)
		}
	}
	// paging kursor
	r = k.do("GET", "/v1/livestock?limit=5", k.mgr, nil, nil)
	next := r.Body["page"].(map[string]any)["next_cursor"].(string)
	r2 := k.do("GET", "/v1/livestock?limit=5&cursor="+next, k.mgr, nil, nil)
	if tkList(r2)[0].(map[string]any)["eartag"] == tkList(r)[0].(map[string]any)["eartag"] {
		t.Fatal("halaman kedua harus berbeda")
	}
	// galat parameter
	for _, q := range []string{"status=foo", "pen_id=bukan-uuid", "sort=nama", "limit=0", "is_quarantined=maybe", "block_id=" + tkK3B2 + "&pen_id=" + tkPen1} {
		if r = k.do("GET", "/v1/livestock?"+q, k.mgr, nil, nil); r.Status != 400 {
			t.Fatalf("%s mau 400, dapat %d", q, r.Status)
		}
	}
	// tanpa token → 401
	tkExpect(t, k.do("GET", "/v1/livestock", "", nil, nil), 401, "unauthenticated")

	// resolve
	r = k.do("GET", "/v1/livestock/resolve?eartag=%20dmb-0101%20", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	d := tkData(r)
	if d["eartag"] != "DMB-0101" || d["condition"] != "sick" || d["is_quarantined"] != true || d["last_weighed_on"] != "2026-11-10" {
		t.Fatalf("resolve: %v", d)
	}
	r = k.do("GET", "/v1/livestock/resolve?eartag=DMB-9999", k.abk, nil, nil)
	tkExpect(t, r, 404, "not_found")
	if tkErrMsg(r) != "Ternak tidak ditemukan." {
		t.Fatalf("pesan resolve: %s", tkErrMsg(r))
	}
	tkExpect(t, k.do("GET", "/v1/livestock/resolve?eartag=", k.abk, nil, nil), 400, "bad_request")

	// detail: 💰 hanya untuk finance.view; aksi menurut izin
	id := tkLivestockID(1)
	money := func(tok string) (bool, bool, []any) {
		r := k.do("GET", "/v1/livestock/"+id, tok, nil, nil)
		tkExpect(t, r, 200, "")
		d := tkData(r)
		_, a := d["purchase_price_amount"]
		_, b := d["accumulated_cost_amount"]
		return a, b, d["allowed_actions"].([]any)
	}
	if a, b, acts := money(k.sup); !a || !b || len(acts) != 5 {
		t.Fatalf("super-admin: %v %v %v", a, b, acts)
	}
	if a, b, acts := money(k.mgr); a || b || len(acts) != 5 {
		t.Fatalf("manager tanpa 💰 dengan 5 aksi: %v %v %v", a, b, acts)
	}
	if a, b, acts := money(k.fin); !a || !b || len(acts) != 0 {
		t.Fatalf("finance 💰 tanpa aksi: %v %v %v", a, b, acts)
	}
	if a, b, acts := money(k.abk); a || b {
		t.Fatalf("abk tanpa 💰: %v %v %v", a, b, acts)
	} else {
		for _, x := range acts {
			if x == "edit" {
				t.Fatal("abk tidak boleh edit")
			}
		}
	}
	r = k.do("GET", "/v1/livestock/"+id, k.mgr, nil, nil)
	d = tkData(r)
	if d["breed"].(map[string]any)["name"] != "Ekor Gemuk" || d["initial_weight_g"].(float64) != 25000 || d["weight_gain_g"].(float64) != 6000 ||
		d["adg_g_per_day"].(float64) != 88 || d["supplier"].(map[string]any)["name"] != "CV Maju Berkah" {
		t.Fatalf("detail: %v", d)
	}
	tkExpect(t, k.do("GET", "/v1/livestock/"+tkSid(999999), k.mgr, nil, nil), 404, "not_found")
	tkExpect(t, k.do("GET", "/v1/livestock/bukan-uuid", k.mgr, nil, nil), 404, "not_found")

	// ternak karantina: active_quarantine_id terisi; tab mutasi/kesehatan/bobot/dokumen
	qid := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(11), k.mgr, nil, nil))["active_quarantine_id"]
	if qid != tkSid(10501) {
		t.Fatalf("active_quarantine_id: %v", qid)
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(11)+"/movements", k.fin, nil, nil)
	tkExpect(t, r, 200, "")
	if l := tkList(r); len(l) != 2 || l[0].(map[string]any)["type"] != "transfer_in" || l[1].(map[string]any)["type"] != "intake" {
		t.Fatalf("mutasi: %v", l)
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(11)+"/health-records", k.fin, nil, nil)
	tkExpect(t, r, 200, "")
	if len(tkList(r)) != 1 || tkSummary(r)["quarantine_episode_count"].(float64) != 1 {
		t.Fatalf("kesehatan: %v", r.Body)
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(11)+"/weighings", k.fin, nil, nil)
	tkExpect(t, r, 200, "")
	ws := tkList(r)
	if len(ws) != 2 || tkSummary(r)["total_gain_g"].(float64) != 12000 {
		t.Fatalf("bobot: %v", r.Body)
	}
	first := ws[0].(map[string]any)
	if first["previous_weight_g"].(float64) != 25000 || first["delta_weight_g"].(float64) != 12000 || first["delta_percent"].(float64) != 48 ||
		len(first["allowed_actions"].([]any)) != 0 { // finance: hanya livestock.view → tanpa koreksi
		t.Fatalf("baris bobot: %v", first)
	}
	if _, has := first["livestock"]; has {
		t.Fatal("tab Bobot tidak mengulang kartu ternak")
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(11)+"/documents", k.fin, nil, nil)
	tkExpect(t, r, 200, "")
	if len(tkList(r)) != 0 {
		t.Fatalf("dokumen kosong: %v", r.Body)
	}
	// dokumen: file_url bertanda tangan
	if _, err := k.app.DB.Pool().Exec(context.Background(), `INSERT INTO livestock_documents (id, farm_id, livestock_id, name, content_type, size, storage_key) VALUES ($1, $2, $3, 'SKKH.pdf', 'application/pdf', 1000, 'docs/skkh.pdf')`,
		tkSid(10901), DevFarmID, tkLivestockID(11)); err != nil {
		t.Fatal(err)
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(11)+"/documents", k.mgr, nil, nil)
	if l := tkList(r); len(l) != 1 || !strings.Contains(l[0].(map[string]any)["file_url"].(string), "docs/skkh.pdf") {
		t.Fatalf("dokumen: %v", r.Body)
	}
}

func TestTernakUbah(t *testing.T) {
	k := newTK(t)
	id := tkLivestockID(2) // DMB-0092
	path := "/v1/livestock/" + id
	patch := func(tok string, body any) resp { return k.do("PATCH", path, tok, body, nil) }

	r := patch(k.mgr, map[string]any{"version": 1, "eartag": " dmb-0292 ", "eartag_color": "Kuning", "notes": "catatan", "breed_id": tkSid(10101), "birth_date": "2026-03-14"})
	tkExpect(t, r, 200, "")
	d := tkData(r)
	if d["eartag"] != "DMB-0292" || d["version"].(float64) != 2 || d["eartag_color"] != "Kuning" || d["breed"].(map[string]any)["name"] != "Garut" {
		t.Fatalf("ubah: %v", d)
	}
	// versi basi
	tkExpect(t, patch(k.mgr, map[string]any{"version": 1, "notes": "x"}), 409, "stale_version")
	// version wajib
	tkExpect(t, patch(k.mgr, map[string]any{"notes": "x"}), 422, "validation_failed")
	// field terlarang → 400 dengan pesan khusus
	for _, f := range []string{"pen_id", "block_id", "status", "condition", "initial_weight_g"} {
		r = patch(k.mgr, map[string]any{"version": 2, f: "x"})
		tkExpect(t, r, 400, "bad_request")
		if tkErrMsg(r) != "Kandang, blok, status, dan bobot tidak diubah di sini." {
			t.Fatalf("pesan %s: %s", f, tkErrMsg(r))
		}
	}
	tkExpect(t, patch(k.mgr, map[string]any{"version": 2, "tidak_dikenal": 1}), 400, "bad_request")
	// eartag kembar → 409 duplicate + fields
	r = patch(k.mgr, map[string]any{"version": 2, "eartag": "DMB-0090"})
	tkExpect(t, r, 409, "duplicate")
	if c, m := tkField(r, "eartag"); c != "duplicate" || m != "Eartag sudah ada sebelumnya." {
		t.Fatalf("field duplikat: %s %s", c, m)
	}
	// validasi: semua galat sekaligus
	r = patch(k.mgr, map[string]any{"version": 2, "eartag": "", "sex": nil, "birth_date": "2999-01-01", "eartag_color": strings.Repeat("x", 31),
		"notes": strings.Repeat("x", 1001), "breed_id": tkSid(777), "supplier_id": tkSid(3001), "dam_id": tkLivestockID(0), "origin": "purchase", "purchase_price_amount": -1})
	tkExpect(t, r, 422, "validation_failed")
	for f, want := range map[string]string{
		"eartag": "Eartag wajib diisi.", "sex": "Kelamin wajib dipilih.", "birth_date": "Tanggal lahir tidak boleh melewati hari ini.",
		"eartag_color": "Warna eartag terlalu panjang.", "notes": "Catatan terlalu panjang.", "breed_id": "Ras tidak ditemukan.",
		"dam_id": "Induk hanya untuk ternak lahir di farm.",
	} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q, mau %q", f, m, want)
		}
	}
	// induk harus betina terdaftar
	r = patch(k.mgr, map[string]any{"version": 2, "origin": "born_on_farm", "dam_id": tkLivestockID(1)}) // jantan
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "dam_id"); m != "ID induk harus ternak betina yang sudah terdaftar." {
		t.Fatalf("dam: %q", m)
	}
	r = patch(k.mgr, map[string]any{"version": 2, "origin": "born_on_farm", "dam_id": tkLivestockID(0)})
	tkExpect(t, r, 200, "")
	if d := tkData(r); d["dam"].(map[string]any)["eartag"] != "DMB-0090" || d["supplier"] != nil || d["version"].(float64) != 3 {
		t.Fatalf("asal lahir: %v", d)
	}
	// harga beli hanya untuk Pembelian
	r = patch(k.mgr, map[string]any{"version": 3, "purchase_price_amount": 100})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "purchase_price_amount"); m != "Harga beli hanya untuk ternak asal Pembelian." {
		t.Fatalf("harga: %q", m)
	}
	// manager boleh menulis harga beli tetapi tidak menerimanya; super-admin menerimanya
	r = patch(k.mgr, map[string]any{"version": 3, "origin": "purchase", "supplier_id": tkSid(3001), "purchase_price_amount": 1850000})
	tkExpect(t, r, 200, "")
	if _, has := tkData(r)["purchase_price_amount"]; has {
		t.Fatal("manager tidak menerima harga beli")
	}
	d = tkData(k.do("GET", path, k.sup, nil, nil))
	if d["purchase_price_amount"].(float64) != 1850000 {
		t.Fatalf("harga super-admin: %v", d["purchase_price_amount"])
	}
	// biaya sistem diposting dari catatan masuk, lalu dibatalkan saat harga dihapus
	var amount int64
	var status string
	row := k.app.DB.Pool().QueryRow(context.Background(), `SELECT e.amount, e.status FROM expenses e JOIN livestock_intakes i ON e.source_ref = 'livestock-intake-' || i.id::text WHERE i.livestock_id = $1`, id)
	if err := row.Scan(&amount, &status); err != nil || amount != 1850000 || status != "posted" {
		t.Fatalf("biaya sistem: %v %d %s", err, amount, status)
	}
	r = patch(k.mgr, map[string]any{"version": 4, "origin": "partner_consignment", "partner_id": tkSid(4001)})
	tkExpect(t, r, 200, "")
	if d := tkData(k.do("GET", path, k.sup, nil, nil)); d["purchase_price_amount"] != nil || d["partner"].(map[string]any)["name"] != "Pak Yusuf" {
		t.Fatalf("asal berubah mengosongkan harga: %v", d)
	}
	_ = k.app.DB.Pool().QueryRow(context.Background(), `SELECT e.status FROM expenses e JOIN livestock_intakes i ON e.source_ref = 'livestock-intake-' || i.id::text WHERE i.livestock_id = $1`, id).Scan(&status)
	if status != "void" {
		t.Fatalf("biaya sistem harus void, dapat %s", status)
	}
	// tanggal masuk tidak boleh melewati tanggal timbang pertama / hari ini
	r = patch(k.mgr, map[string]any{"version": 5, "entry_date": "2026-11-12"})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "entry_date"); m != "Tanggal masuk tidak boleh melewati tanggal timbang pertama." {
		t.Fatalf("entry_date: %q", m)
	}
	r = patch(k.mgr, map[string]any{"version": 5, "entry_date": "2026-09-01"})
	tkExpect(t, r, 200, "")
	// izin: abk dan finance → 403
	tkExpect(t, patch(k.abk, map[string]any{"version": 6, "notes": "x"}), 403, "forbidden")
	tkExpect(t, patch(k.fin, map[string]any{"version": 6, "notes": "x"}), 403, "forbidden")
	tkExpect(t, k.do("PATCH", "/v1/livestock/"+tkSid(999999), k.mgr, map[string]any{"version": 1}, nil), 404, "not_found")
	// periode tertutup: harga beli di tanggal masuk periode tertutup
	if _, err := k.app.DB.Pool().Exec(context.Background(), `INSERT INTO accounting_periods (farm_id, year, month, status) VALUES ($1, 2026, 9, 'closed')`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	r = patch(k.mgr, map[string]any{"version": 6, "origin": "purchase", "supplier_id": tkSid(3001), "purchase_price_amount": 5})
	tkExpect(t, r, 422, "period_closed")
	// tanpa harga: ubah catatan tetap boleh
	tkExpect(t, patch(k.mgr, map[string]any{"version": 6, "notes": "boleh"}), 200, "")
}

func TestTernakMasuk(t *testing.T) {
	k := newTK(t)
	// sukses: blok biasa + harga beli → biaya sistem Pembelian Ternak
	key := map[string]string{"Idempotency-Key": "masuk-1"}
	body := tkIntake("DMB-0174", map[string]any{"purchase_price_amount": 1850000, "breed_id": tkSid(10101), "eartag_color": "Biru", "notes": "ok"})
	r := k.do("POST", "/v1/livestock-intakes", k.mgr, body, key)
	tkExpect(t, r, 201, "")
	d := tkData(r)
	if d["livestock"].(map[string]any)["eartag"] != "DMB-0174" || d["source_name"] != "CV Sumber Ternak Makmur" || d["quarantine_id"] != nil ||
		d["placement"].(map[string]any)["block_code"] != "A1" || d["initial_weight_g"].(float64) != 27800 {
		t.Fatalf("masuk: %v", d)
	}
	if _, has := d["purchase_price_amount"]; has {
		t.Fatal("respons masuk tanpa field uang")
	}
	// putar ulang idempoten: id sama, tidak ada ternak ganda
	r2 := k.do("POST", "/v1/livestock-intakes", k.mgr, body, key)
	if r2.Status != 201 || tkData(r2)["id"] != d["id"] || r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay: %d %v", r2.Status, r2.Body)
	}
	var n int
	_ = k.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM livestock WHERE eartag = 'DMB-0174'`).Scan(&n)
	if n != 1 {
		t.Fatalf("ternak ganda: %d", n)
	}
	var amount int64
	var group string
	err := k.app.DB.Pool().QueryRow(context.Background(), `SELECT e.amount, c."group" FROM expenses e JOIN expense_categories c ON c.id = e.category_id WHERE e.source_ref = $1 AND e.source = 'system'`,
		"livestock-intake-"+d["id"].(string)).Scan(&amount, &group)
	if err != nil || amount != 1850000 || group != "purchase" {
		t.Fatalf("biaya sistem: %v %d %s", err, amount, group)
	}
	lid := d["livestock"].(map[string]any)["id"].(string)
	det := tkData(k.do("GET", "/v1/livestock/"+lid, k.sup, nil, nil))
	if det["purchase_price_amount"].(float64) != 1850000 || det["accumulated_cost_amount"].(float64) != 1850000 || det["initial_weight_g"].(float64) != 27800 ||
		det["last_weighed_on"] != tkToday() || det["adg_g_per_day"] != nil || det["condition"] != "healthy" {
		t.Fatalf("detail ternak baru: %v", det)
	}
	// bobot awal tercatat (type initial), isi blok bertambah
	ws := tkList(k.do("GET", "/v1/livestock/"+lid+"/weighings", k.mgr, nil, nil))
	if len(ws) != 1 || ws[0].(map[string]any)["type"] != "initial" || ws[0].(map[string]any)["previous_weight_g"] != nil {
		t.Fatalf("bobot awal: %v", ws)
	}
	if k.dir.Occupancy(tkK1A1) != 2 || k.dir.BlockWeight(tkK1A1) != 27800 {
		t.Fatalf("isi blok: %d %d", k.dir.Occupancy(tkK1A1), k.dir.BlockWeight(tkK1A1))
	}
	mv := tkList(k.do("GET", "/v1/livestock/"+lid+"/movements", k.mgr, nil, nil))
	if len(mv) != 1 || mv[0].(map[string]any)["type"] != "intake" || mv[0].(map[string]any)["from"] != nil {
		t.Fatalf("mutasi: %v", mv)
	}

	// daftar + ringkasan
	r = k.do("GET", "/v1/livestock-intakes?period=today", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	sm := tkSummary(r)
	if sm["intake_count"].(float64) != 1 || sm["total_initial_weight_g"].(float64) != 27800 || sm["avg_initial_weight_g"].(float64) != 27800 ||
		sm["top_supplier"].(map[string]any)["count"].(float64) != 1 || len(sm["by_date"].([]any)) != 1 {
		t.Fatalf("ringkasan: %v", sm)
	}
	r = k.do("GET", "/v1/livestock-intakes?period=all&origin=purchase", k.mgr, nil, nil)
	if sm := tkSummary(r); sm["intake_count"].(float64) != 13 {
		t.Fatalf("semua: %v", sm)
	}
	r = k.do("GET", "/v1/livestock-intakes?period=all&q=ZZZ", k.mgr, nil, nil)
	if r.Body["page"].(map[string]any)["total"].(float64) != 0 || tkSummary(r)["intake_count"].(float64) != 13 {
		t.Fatalf("q tidak ikut summary: %v", r.Body)
	}
	tkExpect(t, k.do("GET", "/v1/livestock-intakes?period=custom", k.mgr, nil, nil), 400, "bad_request")
	tkExpect(t, k.do("GET", "/v1/livestock-intakes", k.fin, nil, nil), 200, "")

	// blok karantina → episode karantina otomatis
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0175", map[string]any{"pen_id": tkPen3, "block_id": tkK3B2, "condition": "adapting"}))
	tkExpect(t, r, 201, "")
	d = tkData(r)
	qid, _ := d["quarantine_id"].(string)
	if qid == "" || d["placement"].(map[string]any)["is_quarantine_block"] != true {
		t.Fatalf("karantina otomatis: %v", d)
	}
	q := tkData(k.do("GET", "/v1/quarantines/"+qid, k.mgr, nil, nil))
	if q["source"] != "intake" || q["origin_location"] != nil || q["status"] != "active" || q["duration_days"].(float64) != 1 {
		t.Fatalf("episode: %v", q)
	}
	if det := tkData(k.do("GET", "/v1/livestock/"+d["livestock"].(map[string]any)["id"].(string), k.mgr, nil, nil)); det["is_quarantined"] != true || det["condition"] != "adapting" {
		t.Fatalf("ternak karantina: %v", det)
	}
	// asal Lahir di Farm: source_name = eartag induk; Titipan Mitra
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0176", map[string]any{"origin": "born_on_farm", "supplier_id": nil, "dam_id": tkLivestockID(0)}))
	tkExpect(t, r, 201, "")
	if tkData(r)["source_name"] != "DMB-0090" || tkData(r)["origin"] != "born_on_farm" {
		t.Fatalf("lahir di farm: %v", tkData(r))
	}
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0177", map[string]any{"origin": "partner_consignment", "supplier_id": "", "partner_id": tkSid(4001)}))
	tkExpect(t, r, 201, "")
	if tkData(r)["source_name"] != "Pak Yusuf" {
		t.Fatalf("titipan mitra: %v", tkData(r))
	}
}

func TestTernakMasukValidasi(t *testing.T) {
	k := newTK(t)
	// semua galat sekaligus
	r := k.post(k.mgr, "/v1/livestock-intakes", map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	for f, want := range map[string]string{"eartag": "Eartag wajib diisi.", "sex": "Kelamin wajib dipilih.", "origin": "Asal ternak wajib dipilih.",
		"entry_date": "Tanggal masuk wajib diisi.", "initial_weight_g": "Bobot awal wajib diisi.", "pen_id": "Kandang wajib dipilih."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q, mau %q", f, m, want)
		}
	}
	// eartag kembar sendirian → 409; bersama galat lain → 422 dengan field duplicate
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("dmb-0090", nil))
	tkExpect(t, r, 409, "duplicate")
	if c, m := tkField(r, "eartag"); c != "duplicate" || m != "Eartag sudah ada sebelumnya." {
		t.Fatalf("dup: %s %s", c, m)
	}
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0090", map[string]any{"sex": ""}))
	tkExpect(t, r, 422, "validation_failed")
	if c, _ := tkField(r, "eartag"); c != "duplicate" {
		t.Fatalf("eartag kembar ikut di fields: %v", r.Body)
	}
	if c, _ := tkField(r, "sex"); c != "required" {
		t.Fatal("galat sex juga ada")
	}
	// bobot tak wajar → out_of_range dan tidak tersimpan
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0180", map[string]any{"initial_weight_g": 394000}))
	tkExpect(t, r, 422, "out_of_range")
	if tkErrMsg(r) != "Bobot 394 kg untuk DMB-0180 tidak wajar (batas: 0–250 kg). Periksa kembali input." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	if c, _ := tkField(r, "initial_weight_g"); c != "out_of_range" {
		t.Fatal("field out_of_range")
	}
	tkExpect(t, k.do("GET", "/v1/livestock/resolve?eartag=DMB-0180", k.mgr, nil, nil), 404, "not_found")
	// aturan per field
	cases := []struct {
		name  string
		extra map[string]any
		field string
		msg   string
	}{
		{"tanggal depan", map[string]any{"entry_date": "2999-01-01"}, "entry_date", "Tanggal tidak boleh melewati hari ini."},
		{"lahir setelah masuk", map[string]any{"entry_date": "2026-10-01", "birth_date": "2026-10-02"}, "birth_date", "Tanggal lahir tidak boleh setelah tanggal masuk."},
		{"warna panjang", map[string]any{"eartag_color": strings.Repeat("w", 31)}, "eartag_color", "Warna eartag terlalu panjang."},
		{"ras", map[string]any{"breed_id": tkSid(555)}, "breed_id", "Ras tidak ditemukan."},
		{"supplier", map[string]any{"supplier_id": tkSid(555)}, "supplier_id", "Supplier tidak ditemukan."},
		{"induk betina", map[string]any{"origin": "born_on_farm", "supplier_id": "", "dam_id": tkLivestockID(1)}, "dam_id", "Induk harus ternak betina yang sudah terdaftar."},
		{"mitra", map[string]any{"origin": "partner_consignment", "supplier_id": "", "partner_id": tkSid(555)}, "partner_id", "Mitra tidak ditemukan."},
		{"harga bukan pembelian", map[string]any{"origin": "born_on_farm", "supplier_id": "", "purchase_price_amount": 5}, "purchase_price_amount", "Harga beli hanya untuk ternak asal Pembelian."},
		{"sumber tak sesuai", map[string]any{"origin": "born_on_farm"}, "supplier_id", "Supplier hanya untuk ternak asal Pembelian."},
		{"kandang", map[string]any{"pen_id": tkSid(555)}, "pen_id", "Kandang wajib dipilih."},
		{"blok bukan milik kandang", map[string]any{"pen_id": tkPen2}, "block_id", "Blok tidak ditemukan di kandang ini."},
		{"kondisi", map[string]any{"condition": "gila"}, "condition", "Kondisi wajib dipilih."},
		{"catatan", map[string]any{"notes": strings.Repeat("c", 1001)}, "notes", "Catatan terlalu panjang."},
		{"foto", map[string]any{"photo_upload_id": tkSid(555)}, "photo_upload_id", "Foto tidak dapat dipakai. Unggah ulang."},
	}
	for i, c := range cases {
		r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake(fmt.Sprintf("DMB-02%02d", i), c.extra))
		if r.Status != 422 {
			t.Errorf("%s: mau 422, dapat %d %v", c.name, r.Status, r.Body)
			continue
		}
		if _, m := tkField(r, c.field); m != c.msg {
			t.Errorf("%s: %s = %q, mau %q", c.name, c.field, m, c.msg)
		}
	}
	// blok penuh
	k.dir.SetOccupancy(tkK1A1, 12)
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0300", nil))
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "block_id"); m != "Blok A1 sudah penuh. Pilih blok lain." {
		t.Fatalf("blok penuh: %q", m)
	}
	// foto: unggahan gambar valid diterima, bukan gambar ditolak
	for id, ct := range map[string]string{tkSid(8001): "image/jpeg", tkSid(8002): "application/pdf"} {
		if _, err := k.app.DB.Pool().Exec(context.Background(), `INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ($1, $2, $3, 'livestock_document', $4, 1000, $5)`,
			id, DevFarmID, devUsers[1].id, ct, "u/"+id); err != nil {
			t.Fatal(err)
		}
	}
	tkExpect(t, k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0301", map[string]any{"photo_upload_id": tkSid(8002)})), 422, "validation_failed")
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0302", map[string]any{"photo_upload_id": tkSid(8001), "pen_id": tkPen2, "block_id": tkK2A1}))
	tkExpect(t, r, 201, "")
	det := tkData(k.do("GET", "/v1/livestock/"+tkData(r)["livestock"].(map[string]any)["id"].(string), k.mgr, nil, nil))
	if u, _ := det["photo_url"].(string); !strings.Contains(u, "u/"+tkSid(8001)) {
		t.Fatalf("photo_url: %v", det["photo_url"])
	}
	// periode tertutup + harga beli; tanpa harga tidak diperiksa
	if _, err := k.app.DB.Pool().Exec(context.Background(), `INSERT INTO accounting_periods (farm_id, year, month, status) VALUES ($1, 2026, 8, 'closed')`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	r = k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0303", map[string]any{"entry_date": "2026-08-10", "purchase_price_amount": 1000000, "pen_id": tkPen2, "block_id": tkK2A1}))
	tkExpect(t, r, 422, "period_closed")
	tkExpect(t, k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0304", map[string]any{"entry_date": "2026-08-10", "pen_id": tkPen2, "block_id": tkK2A1})), 201, "")
	// izin
	tkExpect(t, k.post(k.abk, "/v1/livestock-intakes", tkIntake("DMB-0305", nil)), 403, "forbidden")
	tkExpect(t, k.post(k.fin, "/v1/livestock-intakes", tkIntake("DMB-0305", nil)), 403, "forbidden")
	// tanpa Idempotency-Key → 400; field tak dikenal → 400
	tkExpect(t, k.do("POST", "/v1/livestock-intakes", k.mgr, tkIntake("DMB-0306", nil), nil), 400, "bad_request")
	tkExpect(t, k.post(k.mgr, "/v1/livestock-intakes", map[string]any{"eartag": "X", "aneh": 1}), 400, "bad_request")
}

func TestTernakMasukKonkurenEartagSama(t *testing.T) {
	k := newTK(t)
	var wg sync.WaitGroup
	var ok, dup atomic.Int32
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := k.do("POST", "/v1/livestock-intakes", k.mgr, tkIntake("DMB-0900", nil), map[string]string{"Idempotency-Key": fmt.Sprintf("par-%d", i)})
			switch {
			case r.Status == 201:
				ok.Add(1)
			case r.Status == 409 && errCode(r) == "duplicate":
				dup.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}(i)
	}
	wg.Wait()
	if ok.Load() != 1 || dup.Load() != 7 {
		t.Fatalf("mau 1 sukses + 7 duplikat, dapat %d + %d", ok.Load(), dup.Load())
	}
}

func TestTernakPenimbangan(t *testing.T) {
	k := newTK(t)
	today := tkToday()
	// sukses: bobot sebelumnya & selisih; isi bobot blok berubah
	r := k.post(k.abk, "/v1/weighings", map[string]any{"eartag": "dmb-0090", "weight_g": 27000})
	tkExpect(t, r, 201, "")
	d := tkData(r)
	if d["previous_weight_g"].(float64) != 26000 || d["delta_weight_g"].(float64) != 1000 || d["delta_percent"].(float64) != 3.8 || d["is_unusual"] != false ||
		d["date"] != today || d["type"] != "routine" || d["officer"].(map[string]any)["name"] != "Dimas Aryanto" {
		t.Fatalf("timbang: %v", d)
	}
	if _, has := r.Body["warnings"]; has {
		t.Fatal("tanpa peringatan")
	}
	if k.dir.BlockWeight(tkSid(201)) != 1000 {
		t.Fatalf("bobot blok: %d", k.dir.BlockWeight(tkSid(201)))
	}
	det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(0), k.mgr, nil, nil))
	if det["last_weight_g"].(float64) != 27000 || det["last_weighed_on"] != today {
		t.Fatalf("turunan: %v", det)
	}
	// tidak wajar: tersimpan dengan peringatan + notifikasi
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0091", "weight_g": 50000, "date": today, "officer_id": tkSid(5002), "notes": "periksa"})
	tkExpect(t, r, 201, "")
	if !tkData(r)["is_unusual"].(bool) || tkData(r)["officer"].(map[string]any)["name"] != "Eko Saputra" {
		t.Fatalf("unusual: %v", tkData(r))
	}
	w := r.Body["warnings"].([]any)[0].(map[string]any)
	if w["code"] != "weight_unusual" || w["message"] != "Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi." {
		t.Fatalf("warning: %v", w)
	}
	if len(k.dir.Notices) != 1 || k.dir.Notices[0].Kind != "weight_unusual" || k.dir.Notices[0].RequiredPermission != "weighing.manage" {
		t.Fatalf("notifikasi: %v", k.dir.Notices)
	}
	// bobot > 250 kg: out_of_range, tidak tersimpan
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0092", "weight_g": 394000})
	tkExpect(t, r, 422, "out_of_range")
	if tkErrMsg(r) != "Bobot 394 kg untuk DMB-0092 tidak wajar (batas: 0–250 kg). Periksa kembali input." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	if tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(2), k.mgr, nil, nil))["last_weight_g"].(float64) != 36000 {
		t.Fatal("bobot tak wajar tidak boleh tersimpan")
	}
	// galat validasi
	tkExpect(t, k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-9999", "weight_g": 30000}), 422, "reference_not_found")
	r = k.post(k.mgr, "/v1/weighings", map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "weight_g"); m != "Bobot wajib diisi dan harus lebih dari 0." {
		t.Fatalf("weight: %q", m)
	}
	tkExpect(t, k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0093", "weight_g": 0}), 422, "validation_failed")
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0093", "weight_g": 40000, "date": "2026-01-01"})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "date"); m != "Tanggal timbang tidak boleh sebelum tanggal masuk ternak." {
		t.Fatalf("date: %q", m)
	}
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0093", "weight_g": 40000, "date": "2999-01-01"})
	if _, m := tkField(r, "date"); m != "Tanggal tidak boleh melewati hari ini." {
		t.Fatalf("date depan: %q", m)
	}
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0093", "weight_g": 40000, "officer_id": tkSid(777), "notes": strings.Repeat("n", 256)})
	if _, m := tkField(r, "officer_id"); m != "Petugas tidak ditemukan." {
		t.Fatalf("officer: %q", m)
	}
	if _, m := tkField(r, "notes"); m != "Catatan terlalu panjang." {
		t.Fatalf("notes: %q", m)
	}
	// izin: finance 403; tab daftar
	tkExpect(t, k.post(k.fin, "/v1/weighings", map[string]any{"eartag": "DMB-0093", "weight_g": 40000}), 403, "forbidden")
	tkExpect(t, k.do("GET", "/v1/weighings", k.fin, nil, nil), 403, "forbidden")
	r = k.do("GET", "/v1/weighings", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	sm := tkSummary(r)
	if sm["weighed_count"].(float64) != 2 || sm["avg_weight_g"].(float64) != 38500 || sm["never_weighed_count"].(float64) != 0 {
		t.Fatalf("summary: %v", sm)
	}
	if tkList(r)[0].(map[string]any)["livestock"].(map[string]any)["eartag"] != "DMB-0091" { // terbaru dulu
		t.Fatalf("urutan: %v", tkList(r))
	}
	tkExpect(t, k.do("GET", "/v1/weighings?date=2999-01-01", k.abk, nil, nil), 400, "bad_request")
	tkExpect(t, k.do("GET", "/v1/weighings?date=kemarin", k.abk, nil, nil), 400, "bad_request")
	r = k.do("GET", "/v1/weighings?q=0090&is_unusual=false", k.abk, nil, nil)
	if r.Body["page"].(map[string]any)["total"].(float64) != 1 || tkSummary(r)["weighed_count"].(float64) != 2 {
		t.Fatalf("saringan: %v", r.Body)
	}

	// belum ditimbang: ternak baru tanpa timbang rutin muncul paling awal
	tkExpect(t, k.post(k.mgr, "/v1/livestock-intakes", tkIntake("DMB-0500", map[string]any{"pen_id": tkPen2, "block_id": tkK2A1})), 201, "")
	r = k.do("GET", "/v1/weighings/overdue", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	first := tkList(r)[0].(map[string]any)
	if first["livestock"].(map[string]any)["eartag"] != "DMB-0500" || first["last_weighed_on"] != nil || first["days_since_last_weighing"] != nil {
		t.Fatalf("overdue pertama: %v", first)
	}
	for _, x := range tkList(r) {
		if e := x.(map[string]any)["livestock"].(map[string]any)["eartag"]; e == "DMB-0090" || e == "DMB-0091" {
			t.Fatalf("%v baru ditimbang, tidak boleh overdue", e)
		}
	}
	if sm := tkSummary(k.do("GET", "/v1/weighings", k.abk, nil, nil)); sm["never_weighed_count"].(float64) != 1 {
		t.Fatalf("never: %v", sm)
	}
	tkExpect(t, k.do("GET", "/v1/weighings/overdue?pen_id="+tkPen2+"&q=0500", k.abk, nil, nil), 200, "")
}

// Saringan group: baris lewat jadwal tetap terjangkau walau yang belum pernah ditimbang memenuhi halaman pertama,
// dan jumlah tiap kelompok sama dengan angka summary.
func TestTernakBelumDitimbangPerKelompok(t *testing.T) {
	k := newTK(t)
	for _, e := range []string{"DMB-0601", "DMB-0602", "DMB-0603"} {
		tkExpect(t, k.post(k.mgr, "/v1/livestock-intakes", tkIntake(e, map[string]any{"pen_id": tkPen2, "block_id": tkK2A1})), 201, "")
	}
	total := func(r resp) int { return int(r.Body["page"].(map[string]any)["total"].(float64)) }
	all := k.do("GET", "/v1/weighings/overdue?limit=1", k.abk, nil, nil)
	never := k.do("GET", "/v1/weighings/overdue?group=never&limit=1", k.abk, nil, nil)
	late := k.do("GET", "/v1/weighings/overdue?group=late&limit=1", k.abk, nil, nil)
	for _, r := range []resp{all, never, late} {
		tkExpect(t, r, 200, "")
		if len(tkList(r)) != 1 {
			t.Fatalf("baris: %v", r.Body)
		}
	}
	if d := tkList(never)[0].(map[string]any)["last_weighed_on"]; d != nil {
		t.Fatalf("never memuat yang pernah ditimbang: %v", d)
	}
	if d := tkList(late)[0].(map[string]any)["last_weighed_on"]; d == nil {
		t.Fatal("late memuat yang belum pernah ditimbang")
	}
	sm := tkSummary(k.do("GET", "/v1/weighings", k.abk, nil, nil))
	n, o := int(sm["never_weighed_count"].(float64)), int(sm["overdue_count"].(float64))
	if total(never) != n || total(late) != o-n || total(all) != o || n < 3 || o == n {
		t.Fatalf("never %d late %d semua %d; summary %v", total(never), total(late), total(all), sm)
	}
	tkExpect(t, k.do("GET", "/v1/weighings/overdue?group=lain", k.abk, nil, nil), 400, "bad_request")
}

func TestTernakKoreksiBobot(t *testing.T) {
	k := newTK(t)
	r := k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0092", "weight_g": 37000})
	tkExpect(t, r, 201, "")
	wid := tkData(r)["id"].(string)
	url := "/v1/weighings/" + wid + "/correct"
	// validasi
	r = k.post(k.mgr, url, map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "new_weight_g"); m != "Bobot baru wajib diisi dan harus lebih dari 0." {
		t.Fatalf("m: %q", m)
	}
	if _, m := tkField(r, "reason"); m != "Alasan koreksi wajib diisi." {
		t.Fatalf("m: %q", m)
	}
	r = k.post(k.mgr, url, map[string]any{"new_weight_g": 37000, "reason": "x"})
	if _, m := tkField(r, "new_weight_g"); m != "Bobot baru sama dengan bobot tercatat." {
		t.Fatalf("sama: %q", m)
	}
	r = k.post(k.mgr, url, map[string]any{"new_weight_g": 390000, "reason": "x"})
	tkExpect(t, r, 422, "out_of_range")
	tkExpect(t, k.post(k.fin, url, map[string]any{"new_weight_g": 38000, "reason": "x"}), 403, "forbidden")
	tkExpect(t, k.post(k.mgr, "/v1/weighings/"+tkSid(999)+"/correct", map[string]any{"new_weight_g": 38000, "reason": "x"}), 404, "not_found")
	// sukses
	r = k.post(k.mgr, url, map[string]any{"new_weight_g": 38900, "reason": "  Salah baca angka timbangan  "})
	tkExpect(t, r, 201, "")
	d := tkData(r)
	c := d["correction"].(map[string]any)
	if d["correction_state"] != "corrected" || d["weight_g"].(float64) != 38900 || c["replaces_id"] != wid || c["previous_weight_g"].(float64) != 37000 ||
		c["reason"] != "Salah baca angka timbangan" || c["corrected_by"].(map[string]any)["name"] != "Farm Manager Contoh" ||
		d["previous_weight_g"].(float64) != 36000 || d["delta_weight_g"].(float64) != 2900 {
		t.Fatalf("koreksi: %v", d)
	}
	if _, has := d["livestock"]; has {
		t.Fatal("respons koreksi tanpa kartu ternak (contoh kontrak)")
	}
	// lama → superseded; koreksi ulang atas catatan lama = 409
	r = k.post(k.mgr, url, map[string]any{"new_weight_g": 38000, "reason": "x"})
	tkExpect(t, r, 409, "state_conflict")
	if tkErrMsg(r) != "Catatan ini sudah dikoreksi. Muat ulang untuk melihat bobot terbaru." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	ws := tkList(k.do("GET", "/v1/livestock/"+tkLivestockID(2)+"/weighings", k.mgr, nil, nil))
	if len(ws) != 3 || ws[0].(map[string]any)["id"] != d["id"] {
		t.Fatalf("tab bobot menyembunyikan superseded: %v", ws)
	}
	r = k.do("GET", "/v1/livestock/"+tkLivestockID(2)+"/weighings?include_superseded=true", k.mgr, nil, nil)
	if l := tkList(r); len(l) != 4 {
		t.Fatalf("include_superseded: %d", len(l))
	} else {
		for _, x := range l {
			m := x.(map[string]any)
			if m["id"] == wid && (m["correction_state"] != "superseded" || len(m["allowed_actions"].([]any)) != 0) {
				t.Fatalf("lama: %v", m)
			}
		}
	}
	if det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(2), k.mgr, nil, nil)); det["last_weight_g"].(float64) != 38900 {
		t.Fatalf("turunan: %v", det)
	}
	// koreksi bobot awal memperbarui initial_weight_g
	var initID string
	for _, x := range tkList(k.do("GET", "/v1/livestock/"+tkLivestockID(3)+"/weighings", k.mgr, nil, nil)) {
		if m := x.(map[string]any); m["type"] == "initial" {
			initID = m["id"].(string)
		}
	}
	r = k.post(k.mgr, "/v1/weighings/"+initID+"/correct", map[string]any{"new_weight_g": 26000, "reason": "salah catat"})
	tkExpect(t, r, 201, "")
	if det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(3), k.mgr, nil, nil)); det["initial_weight_g"].(float64) != 26000 || det["weight_gain_g"].(float64) != 15000 {
		t.Fatalf("bobot awal: %v", det)
	}
	// konkuren: dua koreksi serentak atas catatan yang sama → satu sukses, satu 409
	r = k.post(k.mgr, "/v1/weighings", map[string]any{"eartag": "DMB-0094", "weight_g": 47000})
	pid := tkData(r)["id"].(string)
	var wg sync.WaitGroup
	var ok, conflict atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := k.post(k.mgr, "/v1/weighings/"+pid+"/correct", map[string]any{"new_weight_g": 47100 + int64(i)*100, "reason": "paralel"})
			switch {
			case r.Status == 201:
				ok.Add(1)
			case r.Status == 409 && errCode(r) == "state_conflict":
				conflict.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}(i)
	}
	wg.Wait()
	if ok.Load() != 1 || conflict.Load() != 5 {
		t.Fatalf("mau 1 sukses + 5 konflik, dapat %d + %d", ok.Load(), conflict.Load())
	}
}

func TestTernakKesehatanKarantina(t *testing.T) {
	k := newTK(t)
	today := tkToday()
	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"date": today, "eartags": []string{"DMB-0090", "dmb-0091", "DMB-0090"}, "treatment_type_id": tkSid(10111), "complaint": "Nafsu makan turun",
			"action": "Suntik vitamin", "medicine_item_id": tkSid(10121), "dose": "2 ml", "status_after": "quarantine", "quarantine_pen_id": tkPen3, "quarantine_block_id": tkK3B2,
			"result_notes": "Dipantau"}
		for kk, v := range extra {
			b[kk] = v
		}
		return b
	}
	// validasi: semua galat sekaligus
	r := k.post(k.abk, "/v1/health-records", map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	for f, want := range map[string]string{"date": "Tanggal wajib diisi.", "eartags": "Tambahkan minimal satu ternak.", "treatment_type_id": "Jenis penanganan wajib dipilih.",
		"status_after": "Status sesudah penanganan wajib dipilih."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q mau %q", f, m, want)
		}
	}
	r = k.post(k.abk, "/v1/health-records", body(map[string]any{"status_after": "dead"}))
	tkExpect(t, r, 422, "validation_failed")
	if c, _ := tkField(r, "status_after"); c != "not_allowed" {
		t.Fatalf("dead: %v", r.Body)
	}
	tkExpect(t, k.post(k.abk, "/v1/health-records", body(map[string]any{"eartags": []string{"DMB-9999"}})), 422, "reference_not_found")
	r = k.post(k.abk, "/v1/health-records", body(map[string]any{"eartags": []string{"DMB-0090", "DMB-9999"}}))
	if _, m := tkField(r, "eartags.1"); m != "Ternak tidak ditemukan." {
		t.Fatalf("eartags.1: %v", r.Body)
	}
	cases := []struct {
		name  string
		extra map[string]any
		field string
		msg   string
	}{
		{"bukan karantina", map[string]any{"quarantine_pen_id": tkPen1, "quarantine_block_id": tkK1A1}, "quarantine_block_id", "Blok A1 bukan blok karantina."},
		{"kandang wajib", map[string]any{"quarantine_pen_id": ""}, "quarantine_pen_id", "Kandang karantina wajib dipilih."},
		{"blok wajib", map[string]any{"quarantine_block_id": ""}, "quarantine_block_id", "Blok karantina wajib dipilih."},
		{"obat", map[string]any{"medicine_item_id": tkSid(555)}, "medicine_item_id", "Obat tidak ditemukan."},
		{"jenis", map[string]any{"treatment_type_id": tkSid(555)}, "treatment_type_id", "Jenis penanganan wajib dipilih."},
		{"keluhan panjang", map[string]any{"complaint": strings.Repeat("k", 121)}, "complaint", "Penyakit / keluhan terlalu panjang."},
		{"dosis panjang", map[string]any{"dose": strings.Repeat("k", 61)}, "dose", "Dosis terlalu panjang."},
		{"tindakan panjang", map[string]any{"action": strings.Repeat("k", 256)}, "action", "Tindakan terlalu panjang."},
		{"petugas", map[string]any{"officer_id": tkSid(555)}, "officer_id", "Petugas tidak ditemukan."},
		{"tanggal depan", map[string]any{"date": "2999-01-01"}, "date", "Tanggal tidak boleh melewati hari ini."},
	}
	for _, c := range cases {
		r = k.post(k.abk, "/v1/health-records", body(c.extra))
		if r.Status != 422 {
			t.Errorf("%s: mau 422, dapat %d", c.name, r.Status)
			continue
		}
		if _, m := tkField(r, c.field); m != c.msg {
			t.Errorf("%s: %s = %q mau %q", c.name, c.field, m, c.msg)
		}
	}
	// kapasitas blok karantina tidak cukup
	k.dir.SetOccupancy(tkK3B2, 7) // 1 ternak sudah di sana (seed) → sisa 1, butuh 2
	r = k.post(k.abk, "/v1/health-records", body(nil))
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "quarantine_block_id"); m != "Blok B2 tidak cukup untuk 2 ekor." {
		t.Fatalf("kapasitas: %q", m)
	}
	k.dir.SetOccupancy(tkK3B2, 1)
	// sukses: duplikat dibuang → 2 catatan, 1 mutasi otomatis, episode karantina, kondisi sakit
	r = k.post(k.abk, "/v1/health-records", body(nil))
	tkExpect(t, r, 201, "")
	d := tkData(r)
	if d["created_count"].(float64) != 2 || len(d["records"].([]any)) != 2 || d["transfer"].(map[string]any)["number"] == "" {
		t.Fatalf("catat: %v", d)
	}
	rec := d["records"].([]any)[0].(map[string]any)
	if rec["status_after"] != "quarantine" || rec["quarantine"].(map[string]any)["location"].(map[string]any)["block_code"] != "B2" ||
		rec["livestock"].(map[string]any)["location"].(map[string]any)["is_quarantine_block"] != true {
		t.Fatalf("catatan: %v", rec)
	}
	if len(k.dir.Transfers) != 1 || len(k.dir.Transfers[0].Moves) != 2 || k.dir.Transfers[0].Kind != "quarantine_in" || k.dir.Transfers[0].Reason != "Karantina · Sakit" {
		t.Fatalf("mutasi otomatis: %+v", k.dir.Transfers)
	}
	if k.dir.Occupancy(tkK3B2) != 3 || k.dir.Occupancy(tkK1A1) != 0 { // B2: 1 seed + 2 masuk; A1: 1 seed keluar
		t.Fatalf("isi blok: B2=%d A1=%d", k.dir.Occupancy(tkK3B2), k.dir.Occupancy(tkK1A1))
	}
	det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(0), k.mgr, nil, nil))
	if det["condition"] != "sick" || det["is_quarantined"] != true || det["active_quarantine_id"] == nil || det["location"].(map[string]any)["block_code"] != "B2" || det["located_since"] != today {
		t.Fatalf("ternak: %v", det)
	}
	mv := tkList(k.do("GET", "/v1/livestock/"+tkLivestockID(0)+"/movements", k.mgr, nil, nil))
	if m := mv[0].(map[string]any); m["type"] != "transfer_in" || m["transfer"] == nil || m["from"].(map[string]any)["block_code"] != "A1" {
		t.Fatalf("mutasi tab: %v", mv[0])
	}
	// daftar kesehatan + summary
	r = k.do("GET", "/v1/health-records?period=all", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	sm := tkSummary(r)
	if sm["treatment_count"].(float64) != 3 || sm["quarantined_count"].(float64) != 3 || sm["sick_count"].(float64) != 3 || sm["recovered_count"].(float64) != 0 {
		t.Fatalf("summary: %v", sm)
	}
	if r = k.do("GET", "/v1/health-records?period=all&q=0090&status_after=quarantine", k.abk, nil, nil); r.Body["page"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("saringan: %v", r.Body)
	}
	tkExpect(t, k.do("GET", "/v1/health-records", k.fin, nil, nil), 403, "forbidden")
	hid := rec["id"].(string)
	r = k.do("GET", "/v1/health-records/"+hid, k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	hd := tkData(r)
	if hd["recorded_by"].(map[string]any)["name"] != "ABK Contoh" || hd["medicine"].(map[string]any)["name"] != "B-Kompleks" || hd["quarantine"] == nil ||
		hd["recovered_at"] != nil || len(hd["allowed_actions"].([]any)) != 1 {
		t.Fatalf("detail: %v", hd)
	}
	// complaint baru tersedia di lookup
	if l := tkList(k.do("GET", "/v1/lookups/health-complaints?q=nafsu", k.abk, nil, nil)); len(l) != 1 {
		t.Fatalf("lookup keluhan: %v", l)
	}

	// karantina: daftar + detail
	r = k.do("GET", "/v1/quarantines?status=active", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	if sm := tkSummary(r); sm["quarantined_count"].(float64) != 3 || sm["avg_duration_days"] != nil {
		t.Fatalf("summary karantina: %v", sm)
	}
	qid := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(0), k.mgr, nil, nil))["active_quarantine_id"].(string)
	r = k.do("GET", "/v1/quarantines/"+qid, k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	q := tkData(r)
	if q["source"] != "health_record" || q["origin_location"].(map[string]any)["block_code"] != "A1" || q["complaint"] != "Nafsu makan turun" ||
		q["last_health_record"].(map[string]any)["dose"] != "2 ml" || len(q["health_records"].([]any)) != 1 || q["allowed_actions"].([]any)[0] != "end" ||
		q["officer"].(map[string]any)["name"] != "Dimas Aryanto" {
		t.Fatalf("detail karantina: %v", q)
	}
	if q["duration_days"].(float64) != 1 {
		t.Fatalf("hari ke-1: %v", q["duration_days"])
	}
	tkExpect(t, k.do("GET", "/v1/quarantines/"+tkSid(999), k.abk, nil, nil), 404, "not_found")
	tkExpect(t, k.do("GET", "/v1/quarantines?livestock_id="+tkLivestockID(0), k.abk, nil, nil), 200, "")

	// Akhiri karantina — validasi
	end := "/v1/quarantines/" + qid + "/end"
	r = k.post(k.abk, end, map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "is_health_cleared"); m != "Health clearance wajib dipilih." {
		t.Fatalf("m: %q", m)
	}
	if _, m := tkField(r, "destination"); m != "Pilihan setelah karantina wajib dipilih." {
		t.Fatalf("m: %q", m)
	}
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "stay", "end_date": "2020-01-01"})
	if _, m := tkField(r, "end_date"); m != "Tanggal selesai tidak boleh sebelum tanggal mulai karantina." {
		t.Fatalf("end_date: %v", r.Body)
	}
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "other_pen"})
	if _, m := tkField(r, "destination_pen_id"); m != "Kandang tujuan wajib dipilih." {
		t.Fatalf("pen tujuan: %v", r.Body)
	}
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "other_pen", "destination_pen_id": tkPen3})
	if _, m := tkField(r, "destination_block_id"); m != "Blok tujuan wajib dipilih." {
		t.Fatalf("blok tujuan: %v", r.Body)
	}
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "other_pen", "destination_pen_id": tkPen3, "destination_block_id": tkK3B2})
	if _, m := tkField(r, "destination_block_id"); !strings.Contains(m, "karantina") {
		t.Fatalf("blok karantina tidak boleh tujuan: %v", r.Body)
	}
	k.dir.SetOccupancy(tkK3B1, 8)
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "other_pen", "destination_pen_id": tkPen3, "destination_block_id": tkK3B1})
	if _, m := tkField(r, "destination_block_id"); m != "Blok B1 sudah penuh. Pilih blok lain." {
		t.Fatalf("blok penuh: %v", r.Body)
	}
	k.dir.SetOccupancy(tkK3B1, 1)
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "stay", "destination_pen_id": tkPen3})
	tkExpect(t, r, 422, "validation_failed")
	k.dir.SetOccupancy(tkK1A1, 12) // blok asal penuh
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "origin_block"})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "destination"); m != "Blok asal sudah penuh. Pilih kandang lain." {
		t.Fatalf("asal penuh: %v", r.Body)
	}
	k.dir.SetOccupancy(tkK1A1, 3)
	// sukses origin_block: mutasi otomatis, kembali ke blok asal, sehat
	r = k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "origin_block", "notes": "sehat"})
	tkExpect(t, r, 200, "")
	q = tkData(r)
	if q["status"] != "cleared" || q["is_health_cleared"] != true || q["destination"] != "origin_block" || q["end_transfer"] == nil || q["end_date"] != today ||
		len(q["allowed_actions"].([]any)) != 0 || q["livestock"].(map[string]any)["location"].(map[string]any)["block_code"] != "A1" || q["end_notes"] != "sehat" {
		t.Fatalf("akhir: %v", q)
	}
	det = tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(0), k.mgr, nil, nil))
	if det["condition"] != "healthy" || det["is_quarantined"] != false || det["active_quarantine_id"] != nil {
		t.Fatalf("ternak sehat: %v", det)
	}
	if m := tkList(k.do("GET", "/v1/livestock/"+tkLivestockID(0)+"/movements", k.mgr, nil, nil))[0].(map[string]any); m["type"] != "transfer_out" {
		t.Fatalf("mutasi keluar: %v", m)
	}
	tkExpect(t, k.post(k.abk, end, map[string]any{"is_health_cleared": true, "destination": "stay"}), 409, "state_conflict")
	tkExpect(t, k.post(k.fin, end, map[string]any{"is_health_cleared": true, "destination": "stay"}), 403, "forbidden")

	// pindah kandang (other_pen) + clearance Tidak (kondisi tetap sakit) pada ternak kedua
	q2 := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(1), k.mgr, nil, nil))["active_quarantine_id"].(string)
	r = k.post(k.abk, "/v1/quarantines/"+q2+"/end", map[string]any{"is_health_cleared": false, "destination": "other_pen", "destination_pen_id": tkPen2, "destination_block_id": tkK2A1})
	tkExpect(t, r, 200, "")
	if q = tkData(r); q["is_health_cleared"] != false || q["livestock"].(map[string]any)["location"].(map[string]any)["pen_name"] != "Kandang 2" {
		t.Fatalf("other_pen: %v", q)
	}
	if det = tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(1), k.mgr, nil, nil)); det["condition"] != "sick" || det["is_quarantined"] != false {
		t.Fatalf("ternak tetap sakit: %v", det)
	}
	if sm := tkSummary(k.do("GET", "/v1/quarantines?status=cleared", k.abk, nil, nil)); sm["recovered_count"].(float64) != 2 || sm["avg_duration_days"] == nil {
		t.Fatalf("summary selesai: %v", sm)
	}

	// Tandai sembuh: ternak seed DMB-0101 (karantina aktif, catatan seed berkeluhan)
	var seedHealth = tkSid(10426)
	r = k.do("GET", "/v1/health-records/"+seedHealth, k.abk, nil, nil)
	if acts := tkData(r)["allowed_actions"].([]any); len(acts) != 1 || acts[0] != "mark_recovered" {
		t.Fatalf("aksi sembuh: %v", acts)
	}
	tkExpect(t, k.post(k.fin, "/v1/health-records/"+seedHealth+"/mark-recovered", map[string]any{}), 403, "forbidden")
	r = k.post(k.abk, "/v1/health-records/"+seedHealth+"/mark-recovered", map[string]any{})
	tkExpect(t, r, 200, "")
	hd = tkData(r)
	if hd["is_recovered"] != true || hd["recovered_at"] == nil || hd["recovered_by"].(map[string]any)["name"] != "ABK Contoh" || len(hd["allowed_actions"].([]any)) != 0 {
		t.Fatalf("sembuh: %v", hd)
	}
	det = tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(11), k.mgr, nil, nil))
	if det["condition"] != "healthy" || det["is_quarantined"] != false || det["location"].(map[string]any)["block_code"] != "B2" { // tidak dipindah (Q-09)
		t.Fatalf("setelah sembuh: %v", det)
	}
	if q = tkData(k.do("GET", "/v1/quarantines/"+tkSid(10501), k.abk, nil, nil)); q["status"] != "cleared" || q["destination"] != "stay" || q["end_transfer"] != nil {
		t.Fatalf("episode: %v", q)
	}
	tkExpect(t, k.post(k.abk, "/v1/health-records/"+seedHealth+"/mark-recovered", nil), 409, "state_conflict")
	// catatan tanpa keluhan & tanpa karantina tidak bisa ditandai sembuh
	r = k.post(k.abk, "/v1/health-records", map[string]any{"date": today, "eartags": []string{"DMB-0095"}, "treatment_type_id": tkSid(10116), "status_after": "active"})
	tkExpect(t, r, 201, "")
	vit := tkData(r)["records"].([]any)[0].(map[string]any)["id"].(string)
	if len(tkData(k.do("GET", "/v1/health-records/"+vit, k.abk, nil, nil))["allowed_actions"].([]any)) != 0 {
		t.Fatal("vitamin tanpa aksi sembuh")
	}
	tkExpect(t, k.post(k.abk, "/v1/health-records/"+vit+"/mark-recovered", nil), 409, "state_conflict")
	if tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(5), k.mgr, nil, nil))["condition"] != "healthy" {
		t.Fatal("tanpa keluhan kondisi tetap sehat")
	}
}

func TestTernakAkhiriKarantinaKonkuren(t *testing.T) {
	k := newTK(t)
	r := k.post(k.abk, "/v1/health-records", map[string]any{"date": tkToday(), "eartags": []string{"DMB-0098"}, "treatment_type_id": tkSid(10111), "complaint": "Diare",
		"status_after": "quarantine", "quarantine_pen_id": tkPen3, "quarantine_block_id": tkK3B2})
	tkExpect(t, r, 201, "")
	qid := tkData(r)["records"].([]any)[0].(map[string]any)["quarantine"].(map[string]any)["id"].(string)
	var wg sync.WaitGroup
	var ok, conflict atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := k.post(k.abk, "/v1/quarantines/"+qid+"/end", map[string]any{"is_health_cleared": true, "destination": "origin_block"})
			switch {
			case r.Status == 200:
				ok.Add(1)
			case r.Status == 409 && errCode(r) == "state_conflict":
				conflict.Add(1)
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}()
	}
	// serentak dengan catatan kesehatan baru untuk ternak yang sama (urutan kunci ternak → episode)
	wg.Add(1)
	go func() {
		defer wg.Done()
		r := k.post(k.abk, "/v1/health-records", map[string]any{"date": tkToday(), "eartags": []string{"DMB-0098"}, "treatment_type_id": tkSid(10116), "status_after": "active"})
		if r.Status != 201 {
			t.Errorf("catat paralel: %d %v", r.Status, r.Body)
		}
	}()
	wg.Wait()
	if ok.Load() != 1 || conflict.Load() != 5 {
		t.Fatalf("mau 1 sukses + 5 konflik, dapat %d + %d", ok.Load(), conflict.Load())
	}
	var n int
	_ = k.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM livestock_movements WHERE livestock_id = $1 AND type = 'transfer_out'`, tkLivestockID(8)).Scan(&n)
	if n != 1 {
		t.Fatalf("mutasi keluar ganda: %d", n)
	}
}

func TestTernakKeluarManual(t *testing.T) {
	k := newTK(t)
	today := tkToday()
	id := tkLivestockID(5) // DMB-0095
	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"livestock_id": id, "category": "grant", "exit_weight_g": 42500, "destination": "Yayasan Dompet Peduli"}
		for kk, v := range extra {
			b[kk] = v
		}
		return b
	}
	// validasi
	r := k.post(k.abk, "/v1/livestock-exits", map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	if tkErrMsg(r) != "Ada isian wajib yang belum lengkap. Periksa ternak yang dipilih." {
		t.Fatalf("banner: %s", tkErrMsg(r))
	}
	for f, want := range map[string]string{"livestock_id": "Pilih ternak yang akan dicatat keluar.", "category": "Jenis keluar wajib dipilih."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q", f, m)
		}
	}
	for _, c := range []string{"sold", "slaughtered", "dead"} {
		r = k.post(k.abk, "/v1/livestock-exits", body(map[string]any{"category": c}))
		if code, _ := tkField(r, "category"); r.Status != 422 || code != "not_allowed" {
			t.Errorf("%s: %d %v", c, r.Status, r.Body)
		}
	}
	r = k.post(k.abk, "/v1/livestock-exits", body(map[string]any{"exit_weight_g": 300000}))
	tkExpect(t, r, 422, "out_of_range")
	r = k.post(k.abk, "/v1/livestock-exits", body(map[string]any{"exit_date": "2020-01-01", "destination": strings.Repeat("d", 121), "notes": strings.Repeat("n", 1001), "exit_weight_g": 0}))
	for f, want := range map[string]string{"exit_date": "Tanggal keluar tidak boleh sebelum tanggal masuk ternak.", "destination": "Tujuan terlalu panjang.",
		"notes": "Catatan terlalu panjang.", "exit_weight_g": "Bobot saat keluar harus lebih dari 0."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q", f, m)
		}
	}
	// karantina → ditolak dengan pesan khusus
	r = k.post(k.abk, "/v1/livestock-exits", body(map[string]any{"livestock_id": tkLivestockID(11)}))
	tkExpect(t, r, 422, "validation_failed")
	if c, m := tkField(r, "livestock_id"); c != "not_allowed" || m != "Ternak sedang dikarantina. Akhiri karantina terlebih dahulu." {
		t.Fatalf("karantina: %v", r.Body)
	}
	// terikat transaksi → 409
	k.dir.SetInUse(id, true)
	r = k.post(k.abk, "/v1/livestock-exits", body(nil))
	tkExpect(t, r, 409, "state_conflict")
	if tkErrMsg(r) != "Ternak sedang dipakai transaksi lain dan belum bisa dicatat keluar." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	k.dir.SetInUse(id, false)
	tkExpect(t, k.post(k.fin, "/v1/livestock-exits", body(nil)), 403, "forbidden")
	occ := k.dir.Occupancy(tkSid(212))
	// sukses
	r = k.post(k.abk, "/v1/livestock-exits", body(nil))
	tkExpect(t, r, 201, "")
	d := tkData(r)
	if !strings.HasPrefix(d["number"].(string), "KELUAR-"+time.Now().In(httpx.Jakarta).Format("2006-01")+"-") || d["category"] != "grant" || d["date"] != today ||
		d["livestock"].(map[string]any)["status"] != "exited" || d["source"].(map[string]any)["type"] != "manual" || d["source"].(map[string]any)["id"] != nil ||
		d["last_weight_g"].(float64) != 29000 || d["pic"].(map[string]any)["name"] != "ABK Contoh" || d["destination"] != "Yayasan Dompet Peduli" ||
		d["origin_location"].(map[string]any)["block_code"] != "A2" || len(d["allowed_actions"].([]any)) != 0 {
		t.Fatalf("keluar: %v", d)
	}
	if k.dir.Occupancy(tkSid(212)) != occ-1 {
		t.Fatalf("isi blok berkurang: %d → %d", occ, k.dir.Occupancy(tkSid(212)))
	}
	// ternak keluar: tidak bisa ditimbang/diubah/dikeluarkan lagi; detail menampilkan exit
	tkExpect(t, k.post(k.abk, "/v1/livestock-exits", body(nil)), 422, "validation_failed")
	r = k.post(k.abk, "/v1/weighings", map[string]any{"eartag": "DMB-0095", "weight_g": 30000})
	tkExpect(t, r, 422, "validation_failed")
	if _, m := tkField(r, "eartag"); m != "Ternak sudah keluar dari farm." {
		t.Fatalf("m: %q", m)
	}
	tkExpect(t, k.do("PATCH", "/v1/livestock/"+id, k.mgr, map[string]any{"version": 1, "notes": "x"}, nil), 409, "state_conflict")
	det := tkData(k.do("GET", "/v1/livestock/"+id, k.mgr, nil, nil))
	if det["status"] != "exited" || det["exit"].(map[string]any)["category"] != "grant" || det["exit_date"] != today || len(det["allowed_actions"].([]any)) != 0 {
		t.Fatalf("detail keluar: %v", det)
	}
	if r = k.do("GET", "/v1/livestock/resolve?eartag=DMB-0095", k.abk, nil, nil); tkData(r)["status"] != "exited" {
		t.Fatalf("resolve ternak keluar tetap dikembalikan: %v", r.Body)
	}
	// daftar + detail
	r = k.do("GET", "/v1/livestock-exits", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	if sm := tkSummary(r); sm["total_count"].(float64) != 1 || sm["sold_count"].(float64) != 0 {
		t.Fatalf("summary: %v", sm)
	}
	tkExpect(t, k.do("GET", "/v1/livestock-exits?category=grant&q=0095&pen_id="+tkPen2, k.abk, nil, nil), 200, "")
	tkExpect(t, k.do("GET", "/v1/livestock-exits?category=foo", k.abk, nil, nil), 400, "bad_request")
	tkExpect(t, k.do("GET", "/v1/livestock-exits", k.fin, nil, nil), 403, "forbidden")
	tkExpect(t, k.do("GET", "/v1/livestock-exits/"+d["id"].(string), k.abk, nil, nil), 200, "")
	tkExpect(t, k.do("GET", "/v1/livestock-exits/"+tkSid(999), k.abk, nil, nil), 404, "not_found")
	// ternak keluar tidak ikut summary populasi aktif
	if sm := tkSummary(k.do("GET", "/v1/livestock", k.mgr, nil, nil)); sm["total_weight_g"].(float64) != 422000-29000 {
		t.Fatalf("populasi aktif: %v", sm)
	}
}

func TestTernakKematian(t *testing.T) {
	k := newTK(t)
	// Seed gudang mengikat DMB-0096 dan DMB-0097 ke batch potong terjadwal; adaptor Commitments nyata (benar) menolak
	// kematian manual untuk ternak yang terkunci. Uji ini menguji alur kematian, jadi lepaskan kuncinya dulu.
	if _, err := k.app.DB.Pool().Exec(context.Background(), `DELETE FROM slaughter_batch_items WHERE livestock_id IN (SELECT id FROM livestock WHERE eartag IN ('DMB-0096', 'DMB-0097'))`); err != nil {
		t.Fatal(err)
	}
	today := tkToday()
	body := func(eartag string, extra map[string]any) map[string]any {
		b := map[string]any{"date": today, "eartag": eartag, "death_weight_g": 26400, "cause": "Kembung", "officer_id": tkSid(5001), "notes": "ditemukan pagi"}
		for kk, v := range extra {
			b[kk] = v
		}
		return b
	}
	// defaults: 💰 hanya untuk finance.view / mortality.approve
	if d := tkData(k.do("GET", "/v1/mortalities/defaults", k.mgr, nil, nil)); d["price_per_kg_amount"].(float64) != 90000 {
		t.Fatalf("defaults: %v", d)
	}
	if d := tkData(k.do("GET", "/v1/mortalities/defaults", k.abk, nil, nil)); len(d) != 0 {
		t.Fatalf("abk tanpa 💰: %v", d)
	}
	tkExpect(t, k.do("GET", "/v1/mortalities/defaults", k.fin, nil, nil), 403, "forbidden")
	// validasi
	r := k.post(k.abk, "/v1/mortalities", map[string]any{})
	tkExpect(t, r, 422, "validation_failed")
	for f, want := range map[string]string{"date": "Tanggal wajib diisi.", "eartag": "Eartag wajib diisi dengan ternak yang masih ada di farm.",
		"death_weight_g": "Bobot saat mati wajib diisi.", "cause": "Penyebab wajib diisi.", "officer_id": "Petugas wajib dipilih."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q", f, m)
		}
	}
	tkExpect(t, k.post(k.abk, "/v1/mortalities", body("DMB-9999", nil)), 422, "reference_not_found")
	r = k.post(k.abk, "/v1/mortalities", body("DMB-0096", map[string]any{"death_weight_g": 394000}))
	tkExpect(t, r, 422, "out_of_range")
	r = k.post(k.abk, "/v1/mortalities", body("DMB-0096", map[string]any{"price_per_kg_amount": 100000}))
	tkExpect(t, r, 422, "validation_failed")
	if c, m := tkField(r, "price_per_kg_amount"); c != "not_allowed" || m != "Harga per kg tidak dapat diisi oleh akun ini." {
		t.Fatalf("harga abk: %v", r.Body)
	}
	r = k.post(k.abk, "/v1/mortalities", body("DMB-0096", map[string]any{"cause": strings.Repeat("c", 121), "notes": strings.Repeat("n", 1001), "date": "2020-01-01"}))
	for f, want := range map[string]string{"cause": "Penyebab terlalu panjang.", "notes": "Catatan terlalu panjang.", "date": "Tanggal kematian tidak boleh sebelum tanggal masuk ternak."} {
		if _, m := tkField(r, f); m != want {
			t.Errorf("%s: %q", f, m)
		}
	}
	tkExpect(t, k.post(k.fin, "/v1/mortalities", body("DMB-0096", nil)), 403, "forbidden")
	k.dir.SetInUse(tkLivestockID(6), true)
	r = k.post(k.abk, "/v1/mortalities", body("DMB-0096", nil))
	tkExpect(t, r, 409, "state_conflict")
	if tkErrMsg(r) != "Ternak sedang dipakai transaksi lain. Hubungi manajer farm." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	k.dir.SetInUse(tkLivestockID(6), false)

	// ABK melapor: tanpa rupiah, tanpa aksi
	r = k.post(k.abk, "/v1/mortalities", body("dmb-0096", nil))
	tkExpect(t, r, 201, "")
	d := tkData(r)
	for _, f := range []string{"loss_amount", "price_per_kg_amount"} {
		if _, has := d[f]; has {
			t.Fatalf("abk tidak boleh menerima %s", f)
		}
	}
	if d["status"] != "reported" || len(d["allowed_actions"].([]any)) != 0 || d["livestock"].(map[string]any)["status"] != "dead" || d["officer"].(map[string]any)["name"] != "Dimas Aryanto" ||
		!strings.HasPrefix(d["number"].(string), "MATI-"+time.Now().In(httpx.Jakarta).Format("2006-01")+"-") || d["reported_by"].(map[string]any)["name"] != "ABK Contoh" || d["exit_id"] == "" {
		t.Fatalf("lapor: %v", d)
	}
	mid := d["id"].(string)
	// catatan keluar otomatis
	ex := tkData(k.do("GET", "/v1/livestock-exits/"+d["exit_id"].(string), k.abk, nil, nil))
	if ex["category"] != "dead" || ex["source"].(map[string]any)["type"] != "mortality" || ex["source"].(map[string]any)["number"] != d["number"] ||
		ex["exit_weight_g"].(float64) != 26400 || ex["cause"] != "Kembung" || ex["source"].(map[string]any)["can_open"] != true {
		t.Fatalf("keluar otomatis: %v", ex)
	}
	// manager melihat kerugian = round(26400 × 90000 / 1000)
	md := tkData(k.do("GET", "/v1/mortalities/"+mid, k.mgr, nil, nil))
	if md["loss_amount"].(float64) != 2376000 || md["price_per_kg_amount"].(float64) != 90000 || md["allowed_actions"].([]any)[0] != "approve" {
		t.Fatalf("manager: %v", md)
	}
	if _, has := tkData(k.do("GET", "/v1/mortalities/"+mid, k.abk, nil, nil))["loss_amount"]; has {
		t.Fatal("abk detail tanpa kerugian")
	}
	// daftar: kolom uang tergantung izin
	r = k.do("GET", "/v1/mortalities", k.abk, nil, nil)
	if _, has := tkSummary(r)["loss_amount"]; has || tkSummary(r)["pending_approval_count"].(float64) != 1 || tkSummary(r)["dead_count"].(float64) != 1 {
		t.Fatalf("abk summary: %v", tkSummary(r))
	}
	if _, has := tkList(r)[0].(map[string]any)["loss_amount"]; has {
		t.Fatal("butir abk tanpa loss_amount")
	}
	r = k.do("GET", "/v1/mortalities?q=MATI&status=reported", k.mgr, nil, nil)
	if tkSummary(r)["loss_amount"].(float64) != 2376000 || tkList(r)[0].(map[string]any)["loss_amount"].(float64) != 2376000 {
		t.Fatalf("manager summary: %v", r.Body)
	}
	tkExpect(t, k.do("GET", "/v1/mortalities", k.fin, nil, nil), 403, "forbidden")
	tkExpect(t, k.do("GET", "/v1/mortalities?status=aneh", k.mgr, nil, nil), 400, "bad_request")
	if len(k.dir.Notices) != 1 || k.dir.Notices[0].Kind != "mortality_reported" || k.dir.Notices[0].RequiredPermission != "mortality.approve" ||
		strings.Contains(k.dir.Notices[0].Body, "Rp") {
		t.Fatalf("notifikasi: %+v", k.dir.Notices)
	}
	// persetujuan
	tkExpect(t, k.post(k.abk, "/v1/mortalities/"+mid+"/approve", map[string]any{}), 403, "forbidden")
	tkExpect(t, k.post(k.mgr, "/v1/mortalities/"+tkSid(999)+"/approve", nil), 404, "not_found")
	r = k.post(k.mgr, "/v1/mortalities/"+mid+"/approve", nil)
	tkExpect(t, r, 200, "")
	md = tkData(r)
	if md["status"] != "approved" || md["approved_by"].(map[string]any)["name"] != "Farm Manager Contoh" || md["approved_at"] == nil || len(md["allowed_actions"].([]any)) != 0 {
		t.Fatalf("disetujui: %v", md)
	}
	r = k.post(k.mgr, "/v1/mortalities/"+mid+"/approve", nil)
	tkExpect(t, r, 409, "state_conflict")
	if tkErrMsg(r) != "Laporan kematian ini sudah disetujui." {
		t.Fatalf("pesan: %s", tkErrMsg(r))
	}
	// kematian di karantina menutup episode (status dead)
	r = k.post(k.mgr, "/v1/mortalities", body("DMB-0101", map[string]any{"price_per_kg_amount": 100000}))
	tkExpect(t, r, 201, "")
	if tkData(r)["loss_amount"].(float64) != 2640000 {
		t.Fatalf("harga manual: %v", tkData(r))
	}
	if q := tkData(k.do("GET", "/v1/quarantines/"+tkSid(10501), k.mgr, nil, nil)); q["status"] != "dead" || q["end_date"] != today {
		t.Fatalf("episode mati: %v", q)
	}
	if sm := tkSummary(k.do("GET", "/v1/quarantines?status=dead", k.mgr, nil, nil)); sm["dead_count"].(float64) != 1 {
		t.Fatalf("summary mati: %v", sm)
	}
	// konkuren: dua laporan serentak untuk ternak yang sama → satu sukses
	var wg sync.WaitGroup
	var ok atomic.Int32
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := k.post(k.abk, "/v1/mortalities", body("DMB-0097", nil))
			switch r.Status {
			case 201:
				ok.Add(1)
			case 422, 409:
			default:
				t.Errorf("tak terduga: %d %v", r.Status, r.Body)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 1 {
		t.Fatalf("mau tepat 1 laporan, dapat %d", ok.Load())
	}
	var n int
	_ = k.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM livestock_exits WHERE category = 'dead' AND livestock_id = $1`, tkLivestockID(7)).Scan(&n)
	if n != 1 {
		t.Fatalf("catatan keluar ganda: %d", n)
	}
}

func TestTernakLookup(t *testing.T) {
	k := newTK(t)
	r := k.do("GET", "/v1/lookups/breeds", k.abk, nil, nil)
	tkExpect(t, r, 200, "")
	if len(tkList(r)) != 3 || tkList(r)[0].(map[string]any)["label"] != "Dorper" {
		t.Fatalf("ras: %v", tkList(r))
	}
	if len(tkList(k.do("GET", "/v1/lookups/breeds?q=garut", k.fin, nil, nil))) != 1 {
		t.Fatal("ras q")
	}
	tkExpect(t, k.do("GET", "/v1/lookups/treatment-types", k.fin, nil, nil), 403, "forbidden")
	if l := tkList(k.do("GET", "/v1/lookups/treatment-types", k.abk, nil, nil)); len(l) != 7 || l[0].(map[string]any)["label"] != "Pengobatan" {
		t.Fatalf("jenis: %v", l)
	}
	if l := tkList(k.do("GET", "/v1/lookups/health-complaints?q=zzz", k.abk, nil, nil)); len(l) != 0 {
		t.Fatalf("keluhan: %v", l)
	}
	r = k.do("GET", "/v1/lookups/livestock?pen_id="+tkPen1+"&limit=3", k.mgr, nil, nil)
	tkExpect(t, r, 200, "")
	it := tkList(r)[0].(map[string]any)
	if it["label"] != "DMB-0090" || it["sublabel"] != "Betina · Garut · Kandang 1" || it["pen_name"] != "Kandang 1" || it["last_weight_g"].(float64) != 26000 || it["disabled"] != false {
		t.Fatalf("lookup ternak: %v", it)
	}
	if r.Body["page"].(map[string]any)["total"].(float64) != 4 || r.Body["page"].(map[string]any)["has_more"] != true {
		t.Fatalf("page: %v", r.Body["page"])
	}
	r = k.do("GET", "/v1/lookups/livestock?sex=female&exclude_id="+tkLivestockID(0)+"&q=DMB", k.mgr, nil, nil)
	for _, x := range tkList(r) {
		if x.(map[string]any)["id"] == tkLivestockID(0) || !strings.HasPrefix(x.(map[string]any)["sublabel"].(string), "Betina") {
			t.Fatalf("induk: %v", x)
		}
	}
	tkExpect(t, k.do("GET", "/v1/lookups/livestock?status=aneh", k.mgr, nil, nil), 400, "bad_request")
	tkExpect(t, k.do("GET", "/v1/lookups/livestock", "", nil, nil), 401, "unauthenticated")
}

// Efek untuk modul lain: kunci/keluar/mutasi (dipakai adaptor koordinator).
func TestTernakEfekUntukModulLain(t *testing.T) {
	k := newTK(t)
	ctx := context.Background()
	svc := ternak.NewService(k.app.DB, ternakPorts(k.app.DB))
	farm := DevFarmID
	err := k.app.DB.InTx(ctx, func(ctx context.Context) error {
		st, err := svc.LockLivestock(ctx, farm, tkLivestockID(8), tkLivestockID(7))
		if err != nil || len(st) != 2 || st[0].ID != tkLivestockID(7) || st[0].Status != "active" || st[0].LastWeightG == nil || *st[0].LastWeightG != 39000 {
			t.Fatalf("lock: %v %+v", err, st)
		}
		if _, err := svc.Snapshot(ctx, farm, tkSid(999999)); apperr.From(err).Status != 404 {
			t.Fatalf("id tak dikenal: %v", err)
		}
		w := int64(41000)
		src := ternak.ExitSource{Type: "invoice", ID: tkSid(40001), Number: "INV-2026-11-0002"}
		res, err := svc.RecordExit(ctx, ternak.ExitRequest{FarmID: farm, LivestockID: tkLivestockID(7), Category: "sold", Date: time.Now().In(httpx.Jakarta), ExitWeightG: &w, Source: src,
			CustomerID: tkSid(2001), CustomerName: "CV Daging Segar Jogja", PIC: ternak.Ref{ID: tkSid(5001), Name: "Dimas Aryanto"}})
		if err != nil || !strings.HasPrefix(res.Number, "KELUAR-") {
			t.Fatalf("RecordExit: %v %+v", err, res)
		}
		if _, err := svc.RecordExit(ctx, ternak.ExitRequest{FarmID: farm, LivestockID: tkLivestockID(7), Category: "sold", Date: time.Now(), Source: src}); apperr.From(err).Status != 409 {
			t.Fatalf("keluar ganda mau 409: %v", err)
		}
		if _, err := svc.RecordExit(ctx, ternak.ExitRequest{FarmID: farm, LivestockID: tkLivestockID(8), Category: "dead", Date: time.Now(), Source: src}); apperr.From(err).Status != 400 {
			t.Fatalf("kategori dead lewat jalur ini ditolak: %v", err)
		}
		if _, err := svc.RecordExit(ctx, ternak.ExitRequest{FarmID: farm, LivestockID: tkLivestockID(8), Category: "slaughtered", Date: time.Now(), Source: ternak.ExitSource{Type: "slaughter", ID: tkSid(30001), Number: "POTONG-2026-11-0001"}}); err != nil {
			t.Fatalf("slaughtered: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	r := k.do("GET", "/v1/livestock-exits?category=sold", k.sup, nil, nil)
	l := tkList(r)
	if len(l) != 1 {
		t.Fatalf("keluar terjual: %v", r.Body)
	}
	s := l[0].(map[string]any)["source"].(map[string]any)
	if s["type"] != "invoice" || s["number"] != "INV-2026-11-0002" || s["customer_name"] != "CV Daging Segar Jogja" || s["can_open"] != false { // super-admin punya '*': harus true
		if s["can_open"] != true {
			t.Fatalf("sumber: %v", s)
		}
	}
	if k.do("GET", "/v1/livestock-exits?category=sold", k.abk, nil, nil); true {
		if x := tkList(k.do("GET", "/v1/livestock-exits?category=sold", k.abk, nil, nil))[0].(map[string]any)["source"].(map[string]any); x["can_open"] != false {
			t.Fatalf("abk tidak bisa membuka invoice: %v", x)
		}
	}
	if det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(7), k.mgr, nil, nil)); det["status"] != "sold_alive" {
		t.Fatalf("status terjual: %v", det["status"])
	}
	if det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(8), k.mgr, nil, nil)); det["status"] != "slaughtered" {
		t.Fatalf("status dipotong: %v", det["status"])
	}

	// mutasi manual dari Kandang: masuk blok karantina membuka episode; keluar menutupnya
	err = k.app.DB.InTx(ctx, func(ctx context.Context) error {
		ev := ternak.TransferEvent{FarmID: farm, Date: time.Now().In(httpx.Jakarta), Transfer: ternak.Ref{ID: tkSid(30800), Name: "MUTASI-2026-11-0099"},
			Moves: []ternak.TransferMove{{LivestockID: tkLivestockID(9), To: ternak.Place{PenID: tkPen3, BlockID: tkK3B2}}}}
		if err := svc.ApplyTransfer(ctx, ev); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	det := tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(9), k.mgr, nil, nil))
	if det["is_quarantined"] != true || det["location"].(map[string]any)["block_code"] != "B2" {
		t.Fatalf("mutasi ke karantina: %v", det)
	}
	q := tkData(k.do("GET", "/v1/quarantines/"+det["active_quarantine_id"].(string), k.mgr, nil, nil))
	if q["source"] != "transfer" || q["origin_location"].(map[string]any)["block_code"] != "A2" {
		t.Fatalf("episode transfer: %v", q)
	}
	err = k.app.DB.InTx(ctx, func(ctx context.Context) error {
		return svc.ApplyTransfer(ctx, ternak.TransferEvent{FarmID: farm, Date: time.Now().In(httpx.Jakarta), Transfer: ternak.Ref{ID: tkSid(30801), Name: "MUTASI-2026-11-0100"},
			Moves: []ternak.TransferMove{{LivestockID: tkLivestockID(9), To: ternak.Place{PenID: tkPen3, BlockID: tkK3B1}}}})
	})
	if err != nil {
		t.Fatal(err)
	}
	det = tkData(k.do("GET", "/v1/livestock/"+tkLivestockID(9), k.mgr, nil, nil))
	q = tkData(k.do("GET", "/v1/quarantines/"+q["id"].(string), k.mgr, nil, nil))
	if det["is_quarantined"] != false || q["status"] != "cleared" || q["destination"] != "other_pen" || q["end_transfer"].(map[string]any)["number"] != "MUTASI-2026-11-0100" {
		t.Fatalf("keluar karantina: %v %v", det, q)
	}
	mv := tkList(k.do("GET", "/v1/livestock/"+tkLivestockID(9)+"/movements", k.mgr, nil, nil))
	if mv[0].(map[string]any)["type"] != "transfer_out" || mv[1].(map[string]any)["type"] != "transfer_in" {
		t.Fatalf("riwayat mutasi: %v", mv)
	}
}

// Ternak di farm lain tidak terlihat (404, bukan 403).
func TestTernakLingkupFarm(t *testing.T) {
	k := newTK(t)
	other := "01930000-0000-7000-8000-0000000000ff"
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO farms (id, name, short_name) VALUES ('` + other + `', 'Farm Lain', 'Lain')`,
		`INSERT INTO livestock (id, farm_id, eartag, sex, status, origin, entry_date, initial_weight_g, pen_id) VALUES ('` + tkSid(70001) + `', '` + other + `', 'LAIN-1', 'male', 'active', 'purchase', '2026-01-01', 20000, '` + tkPen1 + `')`,
	} {
		if _, err := k.app.DB.Pool().Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	tkExpect(t, k.do("GET", "/v1/livestock/"+tkSid(70001), k.sup, nil, nil), 404, "not_found")
	tkExpect(t, k.do("GET", "/v1/livestock/resolve?eartag=LAIN-1", k.sup, nil, nil), 404, "not_found")
	tkExpect(t, k.do("PATCH", "/v1/livestock/"+tkSid(70001), k.sup, map[string]any{"version": 1}, nil), 404, "not_found")
	tkExpect(t, k.do("GET", "/v1/livestock/"+tkSid(70001)+"/weighings", k.sup, nil, nil), 404, "not_found")
	tkExpect(t, k.post(k.sup, "/v1/weighings", map[string]any{"eartag": "LAIN-1", "weight_g": 20000}), 422, "reference_not_found")
	tkExpect(t, k.post(k.sup, "/v1/livestock-exits", map[string]any{"livestock_id": tkSid(70001), "category": "grant"}), 422, "validation_failed")
	r := k.do("GET", "/v1/livestock?q=LAIN", k.sup, nil, nil)
	if r.Body["page"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("daftar tidak boleh memuat farm lain: %v", r.Body)
	}
}

var _ = ternak.DefaultConfig

// ABK mengunggah foto bukti lalu melapor; aplikasi lama yang memakai livestock_document tetap diterima.
func TestTernakKematianFotoBukti(t *testing.T) {
	k := newTK(t)
	if r := k.umumUpload(k.fin, "mp-fin", "mortality_proof", umumPNG(t), "bukti.png"); r.Status != 403 {
		t.Fatalf("finance mau 403: %d %v", r.Status, r.Body)
	}
	cases := []struct{ tok, purpose, eartag string }{
		{k.abk, "mortality_proof", "DMB-0100"},
		{k.mgr, "livestock_document", "DMB-0101"},
	}
	for _, c := range cases {
		up := k.umumUpload(c.tok, "mp-"+c.purpose, c.purpose, umumPNG(t), "bukti.png")
		tkExpect(t, up, 201, "")
		photo := tkData(up)["id"].(string)
		r := k.post(c.tok, "/v1/mortalities", map[string]any{"date": tkToday(), "eartag": c.eartag, "death_weight_g": 26400, "cause": "Kembung",
			"officer_id": tkSid(5001), "photo_upload_id": photo})
		tkExpect(t, r, 201, "")
		d := tkData(k.do("GET", "/v1/mortalities/"+tkData(r)["id"].(string), c.tok, nil, nil))
		if u, _ := d["photo_url"].(string); !strings.Contains(u, photo) {
			t.Fatalf("%s: photo_url = %v", c.purpose, d["photo_url"])
		}
	}
}
