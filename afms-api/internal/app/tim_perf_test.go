package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTimPerformaTim(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	// Oktober: Dimas 5 tugas (4 selesai, 3 tepat waktu, hadir 26/27), Eko 1/1 (hadir 24/27), Fajar hanya kehadiran 27/27.
	r := h.do("GET", "/v1/performance?month=2026-10", tk.manager, nil, nil)
	mustStatus(t, r, 200, "")
	s := tsum(r)
	if s["scope"] != "team" || s["month"] != "2026-10" || s["total_task_count"].(float64) != 6 || s["completion_percent"].(float64) != 83 ||
		s["on_time_percent"].(float64) != 80 || s["average_score"].(float64) != 94 {
		t.Fatalf("summary: %v", s)
	}
	months := strs(s["available_months"])
	if len(months) < 2 || months[0] != "2026-10" {
		t.Fatalf("available_months: %v", months)
	}
	for _, m := range months {
		if m > time.Now().Format("2006-01") {
			t.Fatalf("bulan mendatang tidak boleh muncul: %v", months)
		}
	}
	items := tlist(t, r)
	if len(items) != 3 {
		t.Fatalf("3 ABK berdata: %v", items)
	}
	// Urut -score: Fajar 100, Eko 97, Dimas 84.
	want := []struct {
		name  string
		score float64
		tone  string
	}{{"Fajar Nugroho", 100, "success"}, {"Eko Saputra", 97, "success"}, {"Dimas Aryanto", 84, "warning"}}
	for i, w := range want {
		it := items[i].(map[string]any)
		if it["employee_name"] != w.name || it["score"].(float64) != w.score || it["score_tone"] != w.tone {
			t.Fatalf("baris %d: %v", i, it)
		}
	}
	dimas := items[2].(map[string]any)
	if dimas["task_completed_count"].(float64) != 4 || dimas["task_total_count"].(float64) != 5 || dimas["on_time_count"].(float64) != 3 {
		t.Fatalf("hitungan Dimas: %v", dimas)
	}
	// Pencarian nama; agregat tidak mengikuti q.
	r = h.do("GET", "/v1/performance?month=2026-10&q=eko", tk.manager, nil, nil)
	if len(tlist(t, r)) != 1 || tsum(r)["average_score"].(float64) != 94 {
		t.Fatalf("q: %v", r.Body)
	}
	r = h.do("GET", "/v1/performance?month=2026-10&sort=employee_name", tk.manager, nil, nil)
	if nameOf(map[string]any{"name": tlist(t, r)[0].(map[string]any)["employee_name"]}) != "Dimas Aryanto" {
		t.Fatalf("sort nama: %v", r.Body)
	}
	// Paging.
	p1 := h.do("GET", "/v1/performance?month=2026-10&limit=2", tk.manager, nil, nil)
	if len(tlist(t, p1)) != 2 || tpage(p1)["has_more"] != true {
		t.Fatalf("paging: %v", p1.Body)
	}
	p2 := h.do("GET", "/v1/performance?month=2026-10&limit=2&cursor="+tpage(p1)["next_cursor"].(string), tk.manager, nil, nil)
	if len(tlist(t, p2)) != 1 || tpage(p2)["has_more"] != false {
		t.Fatalf("halaman 2: %v", p2.Body)
	}
	// Bulan tanpa data → kosong; salah bentuk → 400; sort tak dikenal → 400.
	if r := h.do("GET", "/v1/performance?month=2026-09", tk.manager, nil, nil); len(tlist(t, r)) != 0 {
		t.Fatalf("bulan kosong")
	}
	mustStatus(t, h.do("GET", "/v1/performance?month=2026-13", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/performance?sort=xx", tk.manager, nil, nil), 400, "bad_request")
	// Bulan bawaan = terbaru yang punya data (≤ bulan berjalan).
	r = h.do("GET", "/v1/performance", tk.finance, nil, nil)
	mustStatus(t, r, 200, "")
	if tsum(r)["scope"] != "team" {
		t.Fatalf("finance (tak terhubung ABK) = team: %v", tsum(r))
	}
}

func TestTimPerformaSelfDanDetail(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	dimas, eko := tid(5001), tid(5002)

	// ABK: lingkup self — satu baris, tanpa agregat tim.
	r := h.do("GET", "/v1/performance?month=2026-10", tk.abk, nil, nil)
	mustStatus(t, r, 200, "")
	s := tsum(r)
	if s["scope"] != "self" {
		t.Fatalf("scope: %v", s)
	}
	for _, k := range []string{"total_task_count", "completion_percent", "on_time_percent", "average_score"} {
		if _, ok := s[k]; ok {
			t.Fatalf("agregat tim %s tidak boleh dikirim ke ABK", k)
		}
	}
	items := tlist(t, r)
	if len(items) != 1 || items[0].(map[string]any)["employee_id"] != dimas || tpage(r)["total"].(float64) != 1 {
		t.Fatalf("self: %v", r.Body)
	}
	// q diabaikan pada self.
	if r := h.do("GET", "/v1/performance?month=2026-10&q=zzz", tk.abk, nil, nil); len(tlist(t, r)) != 1 {
		t.Fatalf("q diabaikan pada self")
	}
	// Bulan tanpa data: kosong.
	if r := h.do("GET", "/v1/performance?month=2026-09", tk.abk, nil, nil); len(tlist(t, r)) != 0 {
		t.Fatalf("self bulan kosong")
	}

	// Detail: manager lihat kpis + notes + add_note.
	r = h.do("GET", "/v1/performance/"+dimas+"?month=2026-10", tk.manager, nil, nil)
	mustStatus(t, r, 200, "")
	d := tdata(t, r)
	kpis := d["kpis"].([]any)
	if len(kpis) != 3 || d["score"].(float64) != 84 || d["attendance_percent"].(float64) != 96 {
		t.Fatalf("detail: %v", d)
	}
	k0 := kpis[0].(map[string]any)
	if k0["key"] != "task_completion" || k0["weight"].(float64) != 40 || k0["points"].(float64) != 32 || k0["basis_numerator"].(float64) != 4 || k0["basis_denominator"].(float64) != 5 || k0["value"].(float64) != 80 {
		t.Fatalf("kpi 0: %v", k0)
	}
	if k1 := kpis[1].(map[string]any); k1["key"] != "punctuality" || k1["points"].(float64) != 23 || k1["basis_numerator"].(float64) != 3 || k1["basis_denominator"].(float64) != 4 {
		t.Fatalf("kpi 1: %v", k1)
	}
	if notes := d["notes"].([]any); len(notes) != 1 || notes[0].(map[string]any)["author_name"] != "Farm Manager Contoh" {
		t.Fatalf("notes: %v", d["notes"])
	}
	if a := strs(d["allowed_actions"]); !eq(a, []string{"add_note"}) {
		t.Fatalf("aksi: %v", a)
	}
	// ABK diri sendiri: tanpa notes (field tidak ada) dan tanpa aksi.
	d = tdata(t, h.do("GET", "/v1/performance/"+dimas+"?month=2026-10", tk.abk, nil, nil))
	if _, ok := d["notes"]; ok {
		t.Fatalf("ABK tidak boleh menerima notes")
	}
	if len(d["allowed_actions"].([]any)) != 0 {
		t.Fatalf("ABK tanpa aksi")
	}
	// ABK meminta ABK lain → 404.
	mustStatus(t, h.do("GET", "/v1/performance/"+eko+"?month=2026-10", tk.abk, nil, nil), 404, "not_found")
	// Finance: skor ada, notes tidak.
	d = tdata(t, h.do("GET", "/v1/performance/"+eko+"?month=2026-10", tk.finance, nil, nil))
	if _, ok := d["notes"]; ok || d["score"].(float64) != 97 {
		t.Fatalf("finance: %v", d)
	}
	// Tanpa data pada bulan → 404; bulan salah → 400; ABK tak ada → 404.
	mustStatus(t, h.do("GET", "/v1/performance/"+dimas+"?month=2026-09", tk.manager, nil, nil), 404, "not_found")
	mustStatus(t, h.do("GET", "/v1/performance/"+dimas+"?month=x", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/performance/"+tid(9999)+"?month=2026-10", tk.manager, nil, nil), 404, "not_found")
}

func TestTimPerformaCatatan(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	dimas := tid(5001)
	post := func(k, tok, id string, body map[string]any) resp {
		return h.do("POST", "/v1/performance/"+id+"/notes", tok, body, key(k))
	}
	// Hak.
	mustStatus(t, post("n-1", tk.abk, dimas, map[string]any{"month": "2026-10", "note": "x"}), 403, "forbidden")
	mustStatus(t, post("n-2", tk.finance, dimas, map[string]any{"month": "2026-10", "note": "x"}), 403, "forbidden")
	// 404 ABK.
	mustStatus(t, post("n-3", tk.manager, tid(9999), map[string]any{"month": "2026-10", "note": "x"}), 404, "not_found")
	// Validasi.
	r := post("n-4", tk.manager, dimas, map[string]any{"month": "2026-10"})
	if fieldMsgs(r)["note"] != "Isi catatan atau nilai tambahan." {
		t.Fatalf("kosong: %v", r.Body)
	}
	r = post("n-5", tk.manager, dimas, map[string]any{"month": "2026-10", "bonus_score": 101})
	if fieldMsgs(r)["bonus_score"] != "Nilai harus antara 0 dan 100." {
		t.Fatalf("rentang: %v", r.Body)
	}
	r = post("n-6", tk.manager, dimas, map[string]any{"month": "2026-09", "note": "x"})
	if fieldMsgs(r)["month"] != "Periode tidak valid." {
		t.Fatalf("periode: %v", r.Body)
	}
	r = post("n-7", tk.manager, dimas, map[string]any{"note": "x"})
	if fieldMsgs(r)["month"] != "Periode tidak valid." {
		t.Fatalf("periode kosong: %v", r.Body)
	}
	r = post("n-8", tk.manager, dimas, map[string]any{"month": "2026-10", "note": strings.Repeat("c", 1001)})
	if fieldMsgs(r)["note"] != "Catatan maksimal 1000 karakter." {
		t.Fatalf("panjang: %v", r.Body)
	}
	// Sukses: catatan baru paling atas; skor tidak berubah (bonus tidak memengaruhi skor).
	body := map[string]any{"month": "2026-10", "note": "Disiplin sekali", "bonus_score": 80}
	r = post("n-ok", tk.manager, dimas, body)
	mustStatus(t, r, 201, "")
	d := tdata(t, r)
	notes := d["notes"].([]any)
	if len(notes) != 2 || notes[0].(map[string]any)["note"] != "Disiplin sekali" || notes[0].(map[string]any)["bonus_score"].(float64) != 80 || d["score"].(float64) != 84 {
		t.Fatalf("hasil: %v", d)
	}
	// Replay idempoten tidak menggandakan catatan.
	r2 := post("n-ok", tk.manager, dimas, body)
	if r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay")
	}
	got := tdata(t, h.do("GET", "/v1/performance/"+dimas+"?month=2026-10", tk.manager, nil, nil))
	if len(got["notes"].([]any)) != 2 {
		t.Fatalf("catatan ganda: %v", got["notes"])
	}
	// Hanya bonus.
	r = post("n-ok2", tk.manager, dimas, map[string]any{"month": "2026-10", "bonus_score": 0})
	mustStatus(t, r, 201, "")
	if n0 := tdata(t, r)["notes"].([]any)[0].(map[string]any); n0["note"] != nil || n0["bonus_score"].(float64) != 0 {
		t.Fatalf("bonus saja: %v", n0)
	}
}

func TestTimLookups(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	r := h.do("GET", "/v1/lookups/positions", tk.manager, nil, nil)
	mustStatus(t, r, 200, "")
	if len(tlist(t, r)) != 2 || tlist(t, r)[0].(map[string]any)["label"] != "ABK kandang" || tlist(t, r)[0].(map[string]any)["sublabel"] != nil {
		t.Fatalf("positions: %v", r.Body)
	}
	// Employees: hanya aktif; sublabel; nonaktif bila diminta (disabled).
	r = h.do("GET", "/v1/lookups/employees", tk.abk, nil, nil)
	mustStatus(t, r, 200, "")
	if tpage(r)["total"].(float64) != 7 {
		t.Fatalf("aktif: %v", r.Body)
	}
	dim := tlist(t, r)[0].(map[string]any)
	if dim["label"] != "Dimas Aryanto" || dim["sublabel"] != "ABK kandang · Kandang 1 · Shift Pagi" || dim["disabled"] != false {
		t.Fatalf("butir: %v", dim)
	}
	if joko := h.do("GET", "/v1/lookups/employees?q=joko", tk.manager, nil, nil); tlist(t, joko)[0].(map[string]any)["sublabel"] != "Tim cold storage" {
		t.Fatalf("tanpa penempatan: %v", joko.Body)
	}
	r = h.do("GET", "/v1/lookups/employees?include_inactive=true", tk.manager, nil, nil)
	items := tlist(t, r)
	if len(items) != 8 || items[7].(map[string]any)["disabled"] != true {
		t.Fatalf("include_inactive: %v", r.Body)
	}
	r = h.do("GET", "/v1/lookups/employees?exclude_ids="+tid(5001)+","+tid(5002), tk.manager, nil, nil)
	if tpage(r)["total"].(float64) != 5 {
		t.Fatalf("exclude_ids: %v", r.Body)
	}
	mustStatus(t, h.do("GET", "/v1/lookups/employees?exclude_ids=xx", tk.manager, nil, nil), 400, "bad_request")
	p1 := h.do("GET", "/v1/lookups/employees?limit=3", tk.manager, nil, nil)
	p2 := h.do("GET", "/v1/lookups/employees?limit=3&cursor="+tpage(p1)["next_cursor"].(string), tk.manager, nil, nil)
	if len(tlist(t, p2)) != 3 || tlist(t, p2)[0].(map[string]any)["id"] == tlist(t, p1)[0].(map[string]any)["id"] {
		t.Fatalf("paging lookup")
	}
	// Kategori & master tugas.
	r = h.do("GET", "/v1/lookups/task-categories", tk.abk, nil, nil)
	if len(tlist(t, r)) != 6 || tlist(t, r)[0].(map[string]any)["label"] != "Kebersihan" {
		t.Fatalf("kategori: %v", r.Body)
	}
	r = h.do("GET", "/v1/lookups/task-templates", tk.manager, nil, nil)
	if tpage(r)["total"].(float64) != 7 {
		t.Fatalf("templates: %v", r.Body)
	}
	r = h.do("GET", "/v1/lookups/task-templates?category_id="+tid(50783), tk.manager, nil, nil)
	if len(tlist(t, r)) != 3 || tlist(t, r)[0].(map[string]any)["sublabel"] != "Pakan & Minum" || tlist(t, r)[0].(map[string]any)["category"].(map[string]any)["name"] != "Pakan & Minum" {
		t.Fatalf("filter kategori: %v", r.Body)
	}
	if r := h.do("GET", "/v1/lookups/task-templates?q=zzz", tk.manager, nil, nil); len(tlist(t, r)) != 0 {
		t.Fatalf("q kosong")
	}
	// Finance: tanpa task.view → 403; employee.view → ok.
	mustStatus(t, h.do("GET", "/v1/lookups/task-templates", tk.finance, nil, nil), 403, "forbidden")
	mustStatus(t, h.do("GET", "/v1/lookups/employees", tk.finance, nil, nil), 200, "")
}

// --- Gaji ---------------------------------------------------------------------------------------

func payrollOf(n int) string { return tid(50900 + n) }

func TestTimGajiBacaDanIzin(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	// ABK tidak pernah menerima data gaji (termasuk gajinya sendiri).
	mustStatus(t, h.do("GET", "/v1/payrolls", tk.abk, nil, nil), 403, "forbidden")
	mustStatus(t, h.do("GET", "/v1/payrolls/"+payrollOf(1), tk.abk, nil, nil), 403, "forbidden")
	mustStatus(t, h.do("GET", "/v1/payrolls?employee_id="+tid(5001), tk.abk, nil, nil), 403, "forbidden")
	mustStatus(t, h.do("POST", "/v1/payrolls/"+payrollOf(3)+"/approve", tk.abk, map[string]any{"version": 1}, key("g-a")), 403, "forbidden")

	r := h.do("GET", "/v1/payrolls", tk.finance, nil, nil)
	mustStatus(t, r, 200, "")
	s := tsum(r)
	if s["month"] != "2026-10" || s["total_amount"].(float64) != 13850000 || s["employee_count"].(float64) != 4 ||
		s["approved_count"].(float64) != 1 || s["paid_count"].(float64) != 1 {
		t.Fatalf("summary: %v", s)
	}
	items := tlist(t, r)
	if len(items) != 4 || items[0].(map[string]any)["employee"].(map[string]any)["name"] != "Dimas Aryanto" || items[0].(map[string]any)["total_amount"].(float64) != 3850000 {
		t.Fatalf("daftar: %v", items)
	}
	// Status tidak memengaruhi summary.
	r = h.do("GET", "/v1/payrolls?status=draft", tk.manager, nil, nil)
	if len(tlist(t, r)) != 2 || tsum(r)["total_amount"].(float64) != 13850000 {
		t.Fatalf("status: %v", r.Body)
	}
	// Per ABK: semua bulan, -month; month null.
	r = h.do("GET", "/v1/payrolls?employee_id="+tid(5001), tk.finance, nil, nil)
	if len(tlist(t, r)) != 1 || tsum(r)["month"] != nil {
		t.Fatalf("per ABK: %v", r.Body)
	}
	// Bulan tanpa gaji.
	if r := h.do("GET", "/v1/payrolls?month=2026-09", tk.finance, nil, nil); len(tlist(t, r)) != 0 {
		t.Fatalf("bulan kosong")
	}
	mustStatus(t, h.do("GET", "/v1/payrolls?month=zz", tk.finance, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/payrolls?status=zz", tk.finance, nil, nil), 400, "bad_request")
	// Paging.
	p1 := h.do("GET", "/v1/payrolls?limit=3", tk.finance, nil, nil)
	p2 := h.do("GET", "/v1/payrolls?limit=3&cursor="+tpage(p1)["next_cursor"].(string), tk.finance, nil, nil)
	if len(tlist(t, p1)) != 3 || len(tlist(t, p2)) != 1 {
		t.Fatalf("paging gaji")
	}

	get := func(tok string, n int) map[string]any {
		return tdata(t, h.do("GET", "/v1/payrolls/"+payrollOf(n), tok, nil, nil))
	}
	// Aksi per status & izin.
	if a := strs(get(tk.finance, 3)["allowed_actions"]); !eq(a, []string{"approve", "edit", "cancel"}) { // + edit/cancel (payroll.manage, payroll.void; kontrak 07 §6.17.3)
		t.Fatalf("draft finance: %v", a)
	}
	if a := strs(get(tk.finance, 2)["allowed_actions"]); !eq(a, []string{"pay", "cancel"}) {
		t.Fatalf("approved finance: %v", a)
	}
	if a := strs(get(tk.finance, 1)["allowed_actions"]); !eq(a, []string{"view_slip", "cancel"}) {
		t.Fatalf("paid finance: %v", a)
	}
	if a := strs(get(tk.manager, 3)["allowed_actions"]); len(a) != 0 {
		t.Fatalf("draft manager (payroll.view saja): %v", a)
	}
	d := get(tk.finance, 1)
	if d["base_salary_amount"].(float64) != 2400000 || d["overtime_amount"].(float64) != 900000 || d["deduction_amount"].(float64) != 50000 || d["total_amount"].(float64) != 3850000 ||
		d["paid_date"] != "2026-11-03" || d["payment_method"] != "transfer" || d["approved_by_name"] != "Super Admin Contoh" || d["has_slip"] != true {
		t.Fatalf("detail: %v", d)
	}
	mustStatus(t, h.do("GET", "/v1/payrolls/"+tid(9999), tk.finance, nil, nil), 404, "not_found")

	// Manager tanpa payroll.manage tidak boleh menyetujui/membayar.
	mustStatus(t, h.do("POST", "/v1/payrolls/"+payrollOf(3)+"/approve", tk.manager, map[string]any{"version": 1}, key("g-m1")), 403, "forbidden")
	mustStatus(t, h.do("POST", "/v1/payrolls/"+payrollOf(2)+"/pay", tk.manager, map[string]any{"version": 1, "payment_method": "cash", "paid_date": "2026-11-10"}, key("g-m2")), 403, "forbidden")
}

func TestTimGajiSetujuiDanBayar(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	ctx := context.Background()
	approve := func(k string, n int, body map[string]any) resp {
		return h.do("POST", "/v1/payrolls/"+payrollOf(n)+"/approve", tk.finance, body, key(k))
	}
	pay := func(k string, n int, body map[string]any) resp {
		return h.do("POST", "/v1/payrolls/"+payrollOf(n)+"/pay", tk.finance, body, key(k))
	}
	// Setujui: version wajib; stale; status salah; sukses; replay.
	mustStatus(t, approve("a-0", 3, map[string]any{}), 422, "validation_failed")
	mustStatus(t, approve("a-1", 3, map[string]any{"version": 9}), 409, "stale_version")
	r := approve("a-2", 1, map[string]any{"version": 1}) // sudah dibayar
	mustStatus(t, r, 409, "state_conflict")
	if errMsg(r) != "Status gaji sudah berubah. Muat ulang untuk melihat keadaan terbaru." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	r = approve("a-ok", 3, map[string]any{"version": 1})
	mustStatus(t, r, 200, "")
	d := tdata(t, r)
	if d["status"] != "approved" || d["version"].(float64) != 2 || d["approved_by_name"] != "Finance Contoh" || d["approved_at"] == nil || !eq(strs(d["allowed_actions"]), []string{"pay", "cancel"}) {
		t.Fatalf("approve: %v", d)
	}
	if r2 := approve("a-ok", 3, map[string]any{"version": 1}); r2.Header.Get("Idempotent-Replayed") != "true" || r2.Status != 200 {
		t.Fatalf("replay approve: %d", r2.Status)
	}
	mustStatus(t, approve("a-3", 3, map[string]any{"version": 2}), 409, "state_conflict")

	// Bayar: validasi.
	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
	future := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	r = pay("p-0", 2, map[string]any{"version": 1})
	if fieldMsgs(r)["payment_method"] != "Metode wajib dipilih." {
		t.Fatalf("metode: %v", r.Body)
	}
	r = pay("p-1", 2, map[string]any{"version": 1, "payment_method": "cash", "paid_date": future})
	if fieldMsgs(r)["paid_date"] != "Tanggal bayar tidak boleh di masa depan." {
		t.Fatalf("masa depan: %v", r.Body)
	}
	r = pay("p-2", 2, map[string]any{"version": 1, "payment_method": "cash", "paid_date": "2026-11-01"}) // disetujui 2026-11-04
	if fieldMsgs(r)["paid_date"] != "Tanggal bayar tidak boleh sebelum tanggal disetujui." {
		t.Fatalf("sebelum disetujui: %v", r.Body)
	}
	mustStatus(t, pay("p-3", 2, map[string]any{"version": 5, "payment_method": "cash", "paid_date": today}), 409, "stale_version")
	mustStatus(t, pay("p-4", 1, map[string]any{"version": 1, "payment_method": "cash", "paid_date": today}), 409, "state_conflict") // sudah dibayar
	mustStatus(t, pay("p-5", 4, map[string]any{"version": 1, "payment_method": "cash", "paid_date": today}), 409, "state_conflict") // masih draft

	// Periode tertutup → 422 period_closed (tidak ada efek: status tetap approved, tanpa biaya).
	y, m := time.Now().Year(), int(time.Now().Month())
	if _, err := h.app.DB.Pool().Exec(ctx, `INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now())`, DevFarmID, y, m); err != nil {
		t.Fatal(err)
	}
	r = pay("p-6", 2, map[string]any{"version": 1, "payment_method": "transfer", "paid_date": today})
	mustStatus(t, r, 422, "period_closed")
	if !strings.Contains(errMsg(r), "sudah ditutup (CLOSED)") {
		t.Fatalf("pesan periode: %s", errMsg(r))
	}
	var cnt int
	if err := h.app.DB.Pool().QueryRow(ctx, `SELECT count(*) FROM expenses WHERE source_ref = $1`, "payroll-"+payrollOf(2)).Scan(&cnt); err != nil || cnt != 0 {
		t.Fatalf("tanpa biaya saat periode tertutup: %d %v", cnt, err)
	}
	if _, err := h.app.DB.Pool().Exec(ctx, `UPDATE accounting_periods SET status = 'open', closed_at = NULL WHERE farm_id = $1 AND year = $2 AND month = $3`, DevFarmID, y, m); err != nil {
		t.Fatal(err)
	}

	// Bayar sukses: status, slip, biaya sistem labor bernilai total.
	body := map[string]any{"version": 1, "payment_method": "transfer", "paid_date": today}
	r = pay("p-ok", 2, body)
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "paid" || d["has_slip"] != true || d["paid_by_name"] != "Finance Contoh" || d["paid_date"] != today || d["payment_method"] != "transfer" ||
		d["version"].(float64) != 2 || !eq(strs(d["allowed_actions"]), []string{"view_slip", "cancel"}) {
		t.Fatalf("pay: %v", d)
	}
	var amount int64
	var group, source, date string
	err := h.app.DB.Pool().QueryRow(ctx, `SELECT e.amount, c."group", e.source, e.date::text FROM expenses e JOIN expense_categories c ON c.id = e.category_id WHERE e.source_ref = $1`,
		"payroll-"+payrollOf(2)).Scan(&amount, &group, &source, &date)
	if err != nil || amount != 3500000 || group != "labor" || source != "system" || date != today {
		t.Fatalf("biaya sistem: %v %d %s %s %s", err, amount, group, source, date)
	}
	// Replay tidak menggandakan biaya; bayar lagi → 409.
	if r2 := pay("p-ok", 2, body); r2.Header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay pay")
	}
	mustStatus(t, pay("p-again", 2, map[string]any{"version": 2, "payment_method": "transfer", "paid_date": today}), 409, "state_conflict")
	if err := h.app.DB.Pool().QueryRow(ctx, `SELECT count(*) FROM expenses WHERE source_ref = $1`, "payroll-"+payrollOf(2)).Scan(&cnt); err != nil || cnt != 1 {
		t.Fatalf("satu biaya: %d", cnt)
	}
	// Biaya muncul di modul Biaya (manual/sistem, hanya baca) untuk Finance.
	if l := h.do("GET", "/v1/expenses?period=all&q=Gaji", tk.finance, nil, nil); l.Status != 200 || tpage(l)["total"].(float64) < 1 {
		t.Fatalf("biaya gaji di daftar biaya: %v", l.Body)
	}
}

func TestTimGajiKonkurensi(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	codes := make([]int, 6)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = h.do("POST", "/v1/payrolls/"+payrollOf(4)+"/approve", tk.finance, map[string]any{"version": 1}, key(fmt.Sprintf("gk-%d", i))).Status
		}(i)
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, c := range codes {
		switch c {
		case 200:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != len(codes)-1 {
		t.Fatalf("approve paralel: %v", codes)
	}
}

// Seed idempoten: menjalankan SeedDev lagi tidak menggandakan data Tim Kandang.
func TestTimSeedIdempoten(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	count := func() [4]int {
		var c [4]int
		for i, tbl := range []string{"employees", "employee_placements", "tasks", "payrolls"} {
			if err := h.app.DB.Pool().QueryRow(ctx, `SELECT count(*) FROM `+tbl).Scan(&c[i]); err != nil {
				t.Fatal(err)
			}
		}
		return c
	}
	before := count()
	if _, err := SeedDev(ctx, h.app.DB, testPassword); err != nil {
		t.Fatal(err)
	}
	if after := count(); after != before || before[0] != 8 || before[2] != 13 || before[3] != 4 {
		t.Fatalf("seed tidak idempoten / jumlah tak sesuai: %v → %v", before, after)
	}
	// Akun ABK contoh tertaut ke Data ABK Dimas.
	var emp string
	if err := h.app.DB.Pool().QueryRow(ctx, `SELECT employee_id::text FROM farm_members WHERE user_id = $1`, timUserABK).Scan(&emp); err != nil || emp != tid(5001) {
		t.Fatalf("tautan akun ABK: %v %v", emp, err)
	}
}
