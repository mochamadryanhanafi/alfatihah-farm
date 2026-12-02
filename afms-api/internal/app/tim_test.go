package app

import (
	"fmt"
	"strings"
	"testing"
)

// --- bantu --------------------------------------------------------------------------------------

func tdata(t *testing.T, r resp) map[string]any {
	t.Helper()
	d, ok := r.Body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data bukan objek: status %d %v", r.Status, r.Body)
	}
	return d
}

func tlist(t *testing.T, r resp) []any {
	t.Helper()
	d, ok := r.Body["data"].([]any)
	if !ok {
		t.Fatalf("data bukan daftar: status %d %v", r.Status, r.Body)
	}
	return d
}

func tsum(r resp) map[string]any { s, _ := r.Body["summary"].(map[string]any); return s }

func tpage(r resp) map[string]any { s, _ := r.Body["page"].(map[string]any); return s }

func key(k string) map[string]string { return map[string]string{"Idempotency-Key": k} }

func tmFieldMsgs(r resp) map[string]string {
	out := map[string]string{}
	e, _ := r.Body["error"].(map[string]any)
	fs, _ := e["fields"].([]any)
	for _, f := range fs {
		m := f.(map[string]any)
		out[m["field"].(string)] = m["message"].(string)
	}
	return out
}

func tmErrMsg(r resp) string {
	e, _ := r.Body["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

func tmMustStatus(t *testing.T, r resp, want int, code string) {
	t.Helper()
	if r.Status != want || (code != "" && errCode(r) != code) {
		t.Fatalf("mau %d %s, dapat %d %s: %v", want, code, r.Status, errCode(r), r.Body)
	}
}

type tokens struct{ admin, manager, abk, finance string }

func timLogin(h *harness) tokens {
	return tokens{h.login("superadmin@afms.test"), h.login("manager@afms.test"), h.login("abk@afms.test"), h.login("finance@afms.test")}
}

func nameOf(v any) string { return v.(map[string]any)["name"].(string) }

// --- rute --------------------------------------------------------------------------------------

func TestTimSemuaRuteTerimplementasi(t *testing.T) {
	h := newHarness(t)
	n := 0
	for _, rt := range h.app.Router.Routes() {
		hd := rt.Handler
		mine := strings.HasPrefix(hd, "employee.") || strings.HasPrefix(hd, "task.") || strings.HasPrefix(hd, "stafftransfer.") ||
			strings.HasPrefix(hd, "performance.") || strings.HasPrefix(hd, "payroll.") ||
			hd == "lookup.Employees" || hd == "lookup.Positions" || hd == "lookup.TaskTemplates" || hd == "lookup.TaskCategories"
		// Endpoint tulis web-only (07-web-admin: undangan, gaji pokok, buat/ubah/batal gaji) dimiliki agen admincore.
		if map[string]bool{"employee.Invite": true, "employee.UpdateSalary": true, "payroll.Create": true, "payroll.Update": true, "payroll.Cancel": true}[hd] {
			continue
		}
		if !mine {
			continue
		}
		n++
		if !h.app.Router.Implemented(rt) {
			t.Errorf("%s (%s) belum terimplementasi", rt.Key(), hd)
		}
	}
	if n != 27 {
		t.Fatalf("mau 27 endpoint modul tim, dapat %d", n)
	}
}

// --- Data ABK ------------------------------------------------------------------------------

func TestTimEmployeesDaftarDanDetail(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	r := h.do("GET", "/v1/employees", tk.manager, nil, nil)
	tmMustStatus(t, r, 200, "")
	if tpage(r)["total"].(float64) != 8 {
		t.Fatalf("total mau 8: %v", r.Body)
	}
	s := tsum(r)
	if s["active_count"].(float64) != 7 || s["inactive_count"].(float64) != 1 || s["linked_account_count"].(float64) != 1 {
		t.Fatalf("summary: %v", s)
	}
	first := tlist(t, r)[0].(map[string]any)
	for _, k := range []string{"phone", "salary", "notes"} {
		if _, ok := first[k]; ok {
			t.Fatalf("daftar tidak boleh memuat %s", k)
		}
	}
	// Nonaktif paling akhir; urut nama di antara yang aktif.
	items := tlist(t, r)
	if items[len(items)-1].(map[string]any)["status"] != "inactive" || nameOf(items[0]) != "Dimas Aryanto" {
		t.Fatalf("urutan: %v", items)
	}
	if first["placement"].(map[string]any)["pen"].(map[string]any)["name"] != "Kandang 1" {
		t.Fatalf("placement: %v", first["placement"])
	}

	// Paging.
	p1 := h.do("GET", "/v1/employees?limit=3", tk.abk, nil, nil)
	if len(tlist(t, p1)) != 3 || tpage(p1)["has_more"] != true {
		t.Fatalf("halaman 1: %v", p1.Body)
	}
	p2 := h.do("GET", "/v1/employees?limit=3&cursor="+tpage(p1)["next_cursor"].(string), tk.abk, nil, nil)
	if len(tlist(t, p2)) != 3 || nameOf(tlist(t, p2)[0]) == nameOf(tlist(t, p1)[0]) {
		t.Fatalf("halaman 2: %v", p2.Body)
	}
	// Pencarian & saringan.
	if r := h.do("GET", "/v1/employees?q=cold", tk.manager, nil, nil); len(tlist(t, r)) != 1 || nameOf(tlist(t, r)[0]) != "Joko Prasetyo" {
		t.Fatalf("cari jabatan: %v", r.Body)
	}
	if r := h.do("GET", "/v1/employees?status=inactive", tk.manager, nil, nil); len(tlist(t, r)) != 1 {
		t.Fatalf("status inactive: %v", r.Body)
	}
	if r := h.do("GET", "/v1/employees?q=zzz", tk.manager, nil, nil); len(tlist(t, r)) != 0 || tsum(r)["active_count"].(float64) != 7 {
		t.Fatalf("kosong karena saringan: summary tidak boleh mengikuti q: %v", r.Body)
	}
	tmMustStatus(t, h.do("GET", "/v1/employees?status=x", tk.manager, nil, nil), 400, "bad_request")

	dimas, eko := tid(5001), tid(5002)
	// Manager: phone & notes ada, gaji tidak (tanpa payroll.view? manager punya payroll.view → gaji ada).
	m := tdata(t, h.do("GET", "/v1/employees/"+dimas, tk.manager, nil, nil))
	if _, ok := m["phone"]; !ok {
		t.Fatalf("manager harus melihat phone: %v", m)
	}
	if _, ok := m["notes"]; !ok {
		t.Fatalf("manager harus melihat notes")
	}
	if m["salary"].(map[string]any)["base_salary_amount"].(float64) != 2400000 {
		t.Fatalf("manager (payroll.view) melihat salary: %v", m["salary"])
	}
	if acts := m["allowed_actions"].([]any); len(acts) != 2 {
		t.Fatalf("allowed_actions: %v", acts)
	}
	// Finance: gaji ya, phone/notes tidak, tanpa aksi.
	f := tdata(t, h.do("GET", "/v1/employees/"+dimas, tk.finance, nil, nil))
	if _, ok := f["phone"]; ok {
		t.Fatalf("finance tidak boleh melihat phone")
	}
	if _, ok := f["notes"]; ok {
		t.Fatalf("finance tidak boleh melihat notes")
	}
	if _, ok := f["salary"]; !ok {
		t.Fatalf("finance (payroll.view) melihat salary")
	}
	if a := f["allowed_actions"].([]any); len(a) != 1 || a[0] != "edit_salary" { // payroll.manage saja (tanpa employee.manage/user.manage)
		t.Fatalf("finance hanya edit_salary: %v", a)
	}
	// ABK diri sendiri: phone & skor ada; tanpa salary/notes (ABK tidak pernah menerima rupiah).
	self := tdata(t, h.do("GET", "/v1/employees/"+dimas, tk.abk, nil, nil))
	if _, ok := self["phone"]; !ok {
		t.Fatalf("ABK melihat phone sendiri")
	}
	for _, k := range []string{"salary", "notes"} {
		if _, ok := self[k]; ok {
			t.Fatalf("ABK tidak boleh melihat %s", k)
		}
	}
	if _, ok := self["monthly_performance"].(map[string]any)["performance_score"]; !ok {
		t.Fatalf("ABK melihat skor sendiri: %v", self["monthly_performance"])
	}
	// ABK lain: tanpa phone/notes/salary/skor.
	other := tdata(t, h.do("GET", "/v1/employees/"+eko, tk.abk, nil, nil))
	for _, k := range []string{"phone", "salary", "notes"} {
		if _, ok := other[k]; ok {
			t.Fatalf("ABK lain: %s tidak boleh ada", k)
		}
	}
	if _, ok := other["monthly_performance"].(map[string]any)["performance_score"]; ok {
		t.Fatalf("skor ABK lain tidak boleh dikirim")
	}
	// 404: tidak ada & bukan UUID.
	tmMustStatus(t, h.do("GET", "/v1/employees/"+tid(9999), tk.manager, nil, nil), 404, "not_found")
	tmMustStatus(t, h.do("GET", "/v1/employees/bukan-uuid", tk.manager, nil, nil), 404, "not_found")
	// Belum ditempatkan.
	joko := tdata(t, h.do("GET", "/v1/employees/"+tid(50602), tk.manager, nil, nil))
	if joko["placement"] != nil {
		t.Fatalf("Joko belum ditempatkan: %v", joko["placement"])
	}
}

func TestTimEmployeesTulis(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	// Validasi: semua galat sekaligus.
	r := h.do("POST", "/v1/employees", tk.manager, map[string]any{
		"name": "  ", "phone": "12", "position_id": tid(9999), "join_date": "bukan-tanggal", "placement": map[string]any{"pen_id": tid(101)},
		"notes": strings.Repeat("x", 501),
	}, key("emp-v1"))
	tmMustStatus(t, r, 422, "validation_failed")
	m := tmFieldMsgs(r)
	want := map[string]string{
		"name": "Nama wajib diisi.", "phone": "Nomor telepon tidak valid.", "position_id": "Jabatan tidak ditemukan.",
		"join_date": "Tanggal masuk tidak valid.", "placement": "Lengkapi kandang, blok, dan shift.", "notes": "Catatan maksimal 500 karakter.",
	}
	for k, v := range want {
		if m[k] != v {
			t.Fatalf("pesan %s: mau %q dapat %q (%v)", k, v, m[k], m)
		}
	}
	r = h.do("POST", "/v1/employees", tk.manager, map[string]any{"name": strings.Repeat("a", 101)}, key("emp-v2"))
	if tmFieldMsgs(r)["name"] != "Nama maksimal 100 karakter." {
		t.Fatalf("nama panjang: %v", r.Body)
	}
	// Blok bukan milik kandang.
	r = h.do("POST", "/v1/employees", tk.manager, map[string]any{"name": "Budi", "placement": map[string]any{"pen_id": tid(101), "block_id": tid(211), "shift": "morning"}}, key("emp-v3"))
	tmMustStatus(t, r, 422, "validation_failed")
	if tmFieldMsgs(r)["placement.block_id"] == "" {
		t.Fatalf("blok salah kandang: %v", r.Body)
	}
	// Gaji di body → 400; tanpa hak → 403; tanpa kunci → 400.
	tmMustStatus(t, h.do("POST", "/v1/employees", tk.manager, map[string]any{"name": "Budi", "salary": map[string]any{"base_salary_amount": 1}}, key("emp-g")), 400, "bad_request")
	tmMustStatus(t, h.do("POST", "/v1/employees", tk.abk, map[string]any{"name": "Budi"}, key("emp-f1")), 403, "forbidden")
	tmMustStatus(t, h.do("POST", "/v1/employees", tk.finance, map[string]any{"name": "Budi"}, key("emp-f2")), 403, "forbidden")
	tmMustStatus(t, h.do("POST", "/v1/employees", tk.manager, map[string]any{"name": "Budi"}, nil), 400, "bad_request")

	// Sukses dengan penempatan → entry.
	body := map[string]any{"name": " Budi Santoso ", "phone": "0812-3456 7890", "join_date": "2026-11-18",
		"placement": map[string]any{"pen_id": tid(102), "block_id": tid(211), "shift": "night"}, "notes": "Baru"}
	r = h.do("POST", "/v1/employees", tk.manager, body, key("emp-ok"))
	tmMustStatus(t, r, 201, "")
	d := tdata(t, r)
	if d["name"] != "Budi Santoso" || d["phone"] != "081234567890" || d["has_login_account"] != false || d["version"].(float64) != 1 {
		t.Fatalf("hasil buat: %v", d)
	}
	pl := d["placement"].(map[string]any)
	if pl["shift"] != "night" || pl["since_date"] != "2026-11-18" || pl["block"].(map[string]any)["name"] != "A1" {
		t.Fatalf("placement: %v", pl)
	}
	id := d["id"].(string)
	// Replay idempoten.
	r2 := h.do("POST", "/v1/employees", tk.manager, body, key("emp-ok"))
	if r2.Status != 201 || r2.Header.Get("Idempotent-Replayed") != "true" || tdata(t, r2)["id"] != id {
		t.Fatalf("replay: %d %v", r2.Status, r2.Header)
	}
	tr := h.do("GET", "/v1/employee-transfers?employee_id="+id, tk.manager, nil, nil)
	items := tlist(t, tr)
	if len(items) != 1 || items[0].(map[string]any)["type"] != "entry" || items[0].(map[string]any)["from"] != nil ||
		items[0].(map[string]any)["reason"] != "Penempatan awal saat ABK didaftarkan" {
		t.Fatalf("entry: %v", tr.Body)
	}
	// Tanpa penempatan.
	r = h.do("POST", "/v1/employees", tk.manager, map[string]any{"name": "Citra"}, key("emp-ok2"))
	tmMustStatus(t, r, 201, "")
	if tdata(t, r)["placement"] != nil {
		t.Fatalf("tanpa penempatan")
	}

	// PATCH: versi basi, placement/gaji ditolak, status nonaktif.
	tmMustStatus(t, h.do("PATCH", "/v1/employees/"+id, tk.manager, map[string]any{"name": "X", "version": 9}, nil), 409, "stale_version")
	tmMustStatus(t, h.do("PATCH", "/v1/employees/"+id, tk.manager, map[string]any{"version": 1, "placement": map[string]any{}}, nil), 400, "bad_request")
	tmMustStatus(t, h.do("PATCH", "/v1/employees/"+id, tk.manager, map[string]any{"name": "X"}, nil), 422, "validation_failed")
	tmMustStatus(t, h.do("PATCH", "/v1/employees/"+id, tk.abk, map[string]any{"name": "X", "version": 1}, nil), 403, "forbidden")
	r = h.do("PATCH", "/v1/employees/"+id, tk.manager, map[string]any{"version": 1, "name": "", "phone": "1"}, nil)
	if tmFieldMsgs(r)["name"] != "Nama wajib diisi." || tmFieldMsgs(r)["phone"] == "" {
		t.Fatalf("patch validasi: %v", r.Body)
	}
	r = h.do("PATCH", "/v1/employees/"+id, tk.manager, map[string]any{"version": 1, "status": "inactive", "notes": nil, "phone": nil}, nil)
	tmMustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "inactive" || d["version"].(float64) != 2 || d["notes"] != nil || d["name"] != "Budi Santoso" {
		t.Fatalf("patch: %v", d)
	}
	if acts := d["allowed_actions"].([]any); len(acts) != 1 || acts[0] != "edit" {
		t.Fatalf("nonaktif: tanpa record_transfer: %v", acts)
	}
	tmMustStatus(t, h.do("PATCH", "/v1/employees/"+tid(9999), tk.manager, map[string]any{"version": 1}, nil), 404, "not_found")
}

// --- Perpindahan ---------------------------------------------------------------------------

func TestTimPerpindahan(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	post := func(k string, tok string, body map[string]any) resp {
		return h.do("POST", "/v1/employee-transfers", tok, body, key(k))
	}
	good := func() map[string]any {
		return map[string]any{"employee_id": tid(5005), "pen_id": tid(101), "block_id": tid(202), "shift": "morning", "effective_date": "2026-11-20", "reason": "Rotasi"}
	}
	// Daftar bawaan: tanpa entry.
	l := h.do("GET", "/v1/employee-transfers", tk.manager, nil, nil)
	for _, it := range tlist(t, l) {
		if it.(map[string]any)["type"] == "entry" {
			t.Fatalf("daftar AFMS-707 tidak boleh memuat entry")
		}
	}
	// Semua galat sekaligus.
	r := post("t-1", tk.manager, map[string]any{})
	tmMustStatus(t, r, 422, "validation_failed")
	m := tmFieldMsgs(r)
	for k, v := range map[string]string{"employee_id": "ABK wajib dipilih.", "pen_id": "Kandang tujuan wajib dipilih.", "block_id": "Blok tujuan wajib dipilih.",
		"shift": "Shift tujuan wajib dipilih.", "effective_date": "Tanggal efektif wajib diisi.", "reason": "Alasan wajib diisi."} {
		if m[k] != v {
			t.Fatalf("%s: %q (%v)", k, m[k], m)
		}
	}
	// Hak.
	tmMustStatus(t, post("t-2", tk.abk, good()), 403, "forbidden")
	tmMustStatus(t, post("t-3", tk.finance, good()), 403, "forbidden")
	// Tujuan sama persis (Hendra: Kandang 2 / A2 / morning).
	same := good()
	same["pen_id"], same["block_id"] = tid(102), tid(212)
	r = post("t-4", tk.manager, same)
	tmMustStatus(t, r, 422, "validation_failed")
	if tmErrMsg(r) != "Tujuan sama dengan penempatan saat ini. Ubah kandang, blok, atau shift." || len(tmFieldMsgs(r)) != 0 {
		t.Fatalf("pesan sama: %v", r.Body)
	}
	// Nonaktif → 409.
	in := good()
	in["employee_id"] = tid(50603)
	r = post("t-5", tk.manager, in)
	tmMustStatus(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "ABK nonaktif tidak dapat dipindahkan." {
		t.Fatalf("pesan nonaktif: %s", tmErrMsg(r))
	}
	// Tanggal sebelum perpindahan terakhir (Hendra: 2026-10-05).
	in = good()
	in["effective_date"] = "2026-10-01"
	r = post("t-6", tk.manager, in)
	if tmFieldMsgs(r)["effective_date"] != "Tanggal efektif tidak boleh sebelum perpindahan terakhir." {
		t.Fatalf("tanggal: %v", r.Body)
	}
	// Jenis dihitung server: kandang+blok berubah → pen; blok saja → block; shift saja → shift; kombinasi.
	cases := []struct {
		emp                  int
		pen, block           int
		shift, date, wantTyp string
	}{
		{5005, 101, 202, "morning", "2026-11-20", "pen"},           // K2/A2 morning → K1/A2 morning
		{5005, 101, 201, "morning", "2026-11-21", "block"},         // blok dalam kandang yang sama
		{5005, 101, 201, "night", "2026-11-22", "shift"},           // shift saja
		{5005, 103, 221, "afternoon", "2026-11-23", "combination"}, // kandang/blok + shift
	}
	for i, c := range cases {
		body := map[string]any{"employee_id": tid(c.emp), "pen_id": tid(c.pen), "block_id": tid(c.block), "shift": c.shift, "effective_date": c.date, "reason": "Uji"}
		r := post(fmt.Sprintf("t-c%d", i), tk.manager, body)
		tmMustStatus(t, r, 201, "")
		d := tdata(t, r)
		if d["type"] != c.wantTyp || d["from"] == nil {
			t.Fatalf("kasus %d: mau %s dapat %v", i, c.wantTyp, d)
		}
	}
	// Penempatan ABK ikut berubah (hanya yang berlaku s.d. hari ini: tanggal efektif 2026-11 sudah lewat atau tidak, bergantung jam;
	// pastikan placement terbaru terbaca bila tanggal <= hari ini).
	// Joko (belum ditempatkan) → entry.
	body := map[string]any{"employee_id": tid(50602), "pen_id": tid(103), "block_id": tid(222), "shift": "night", "effective_date": "2026-11-18", "reason": "Penempatan pertama"}
	r = post("t-j", tk.manager, body)
	tmMustStatus(t, r, 201, "")
	if tdata(t, r)["type"] != "entry" || tdata(t, r)["from"] != nil {
		t.Fatalf("entry: %v", r.Body)
	}
	// Replay idempoten tidak menggandakan.
	r2 := post("t-j", tk.manager, body)
	if r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay")
	}
	// Ringkasan & daftar per ABK memuat entry.
	l = h.do("GET", "/v1/employee-transfers?employee_id="+tid(50602), tk.abk, nil, nil)
	if len(tlist(t, l)) != 1 {
		t.Fatalf("riwayat Joko: %v", l.Body)
	}
	if tsum(h.do("GET", "/v1/employee-transfers", tk.manager, nil, nil)) == nil {
		t.Fatalf("summary")
	}
}
