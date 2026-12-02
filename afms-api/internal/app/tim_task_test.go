package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func ids(items []any) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, it.(map[string]any)["id"].(string))
	}
	return out
}

func tmStrs(v any) []string {
	out := []string{}
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func eq(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

func tTask(n int) string { return tid(52000 + n) }

func TestTimTugasDaftar(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)

	// ABK (Dimas, terhubung ke Data ABK): bawaan Tugas Saya + masih terbuka, terlama dulu.
	r := h.do("GET", "/v1/tasks", tk.abk, nil, nil)
	mustStatus(t, r, 200, "")
	got := ids(tlist(t, r))
	want := []string{tTask(15), tTask(5), tTask(1), tTask(2)}
	if !eq(got, want) {
		t.Fatalf("mine open: mau %v dapat %v", want, got)
	}
	s := tsum(r)
	if s["mine_open_count"].(float64) != 4 {
		t.Fatalf("mine_open_count: %v", s)
	}
	if s["total_count"].(float64) != s["done_count"].(float64)+s["overdue_count"].(float64)+s["not_done_count"].(float64) {
		t.Fatalf("summary tidak konsisten: %v", s)
	}
	first := tlist(t, r)[0].(map[string]any)
	if first["status"] != "overdue" || first["pic"].(map[string]any)["name"] != "Dimas" || first["is_on_time"] != nil {
		t.Fatalf("butir: %v", first)
	}
	// Daftar tidak memuat field detail / rupiah.
	for _, k := range []string{"history", "assignees", "version", "completion_note"} {
		if _, ok := first[k]; ok {
			t.Fatalf("daftar tidak boleh memuat %s", k)
		}
	}
	// Pager.
	p1 := h.do("GET", "/v1/tasks?limit=3", tk.abk, nil, nil)
	if tpage(p1)["has_more"] != true || tpage(p1)["total"].(float64) != 4 {
		t.Fatalf("paging: %v", p1.Body)
	}
	p2 := h.do("GET", "/v1/tasks?limit=3&cursor="+tpage(p1)["next_cursor"].(string), tk.abk, nil, nil)
	if !eq(append(ids(tlist(t, p1)), ids(tlist(t, p2))...), want) {
		t.Fatalf("gabungan halaman: %v %v", p1.Body, p2.Body)
	}
	// Pengelola: bawaan semua; chip lain.
	r = h.do("GET", "/v1/tasks?status_group=open", tk.manager, nil, nil)
	if tpage(r)["total"].(float64) < 5 {
		t.Fatalf("manager open: %v", r.Body)
	}
	r = h.do("GET", "/v1/tasks?status_group=overdue", tk.manager, nil, nil)
	for _, it := range tlist(t, r) {
		if it.(map[string]any)["status"] != "overdue" {
			t.Fatalf("overdue: %v", it)
		}
	}
	r = h.do("GET", "/v1/tasks?status_group=done&scope=all", tk.manager, nil, nil)
	for _, it := range tlist(t, r) {
		if st := it.(map[string]any)["status"]; st != "completed" && st != "verified" {
			t.Fatalf("done: %v", st)
		}
	}
	all := h.do("GET", "/v1/tasks?status_group=all&limit=100", tk.manager, nil, nil)
	hasCancelled := false
	for _, it := range tlist(t, all) {
		if it.(map[string]any)["status"] == "cancelled" {
			hasCancelled = true
		}
	}
	if !hasCancelled {
		t.Fatalf("status_group=all harus memuat dibatalkan")
	}
	// Kosong karena saringan: kategori Perbaikan + terbuka (satu-satunya tugas Perbaikan dibatalkan).
	r = h.do("GET", "/v1/tasks?status_group=open&category_id="+tid(50786), tk.manager, nil, nil)
	if len(tlist(t, r)) != 0 {
		t.Fatalf("kosong karena saringan: %v", r.Body)
	}
	// Per ABK (tab Tugas Detail ABK): memuat juga tugas pendamping.
	r = h.do("GET", "/v1/tasks?employee_id="+tid(5005)+"&status_group=all", tk.manager, nil, nil)
	if !eq(ids(tlist(t, r)), []string{tTask(4), tTask(7)}) && !eq(ids(tlist(t, r)), []string{tTask(7), tTask(4)}) {
		t.Fatalf("tugas Hendra (pendamping): %v", r.Body)
	}
	// status daftar koma; kombinasi status + status_group → 400.
	r = h.do("GET", "/v1/tasks?status=completed,verified", tk.manager, nil, nil)
	mustStatus(t, r, 200, "")
	mustStatus(t, h.do("GET", "/v1/tasks?status=completed&status_group=open", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/tasks?status=bukan", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/tasks?status_group=bukan", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/tasks?scope=bukan", tk.manager, nil, nil), 400, "bad_request")
	mustStatus(t, h.do("GET", "/v1/tasks?category_id=x", tk.manager, nil, nil), 400, "bad_request")
	// Pengguna tidak terhubung ke Data ABK memilih Tugas Saya → kosong, mine_open_count 0.
	r = h.do("GET", "/v1/tasks?scope=mine", tk.manager, nil, nil)
	if len(tlist(t, r)) != 0 || tsum(r)["mine_open_count"].(float64) != 0 {
		t.Fatalf("mine tak terhubung: %v", r.Body)
	}
	// Finance tanpa task.view → 403.
	mustStatus(t, h.do("GET", "/v1/tasks", tk.finance, nil, nil), 403, "forbidden")
}

func TestTimTugasDetailDanAksi(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	get := func(tok string, n int) map[string]any {
		return tdata(t, h.do("GET", "/v1/tasks/"+tTask(n), tok, nil, nil))
	}
	acts := func(d map[string]any) []string { return tmStrs(d["allowed_actions"]) }

	if a := acts(get(tk.manager, 1)); !eq(a, []string{"edit", "start", "complete", "cancel"}) {
		t.Fatalf("manager T1: %v", a)
	}
	if a := acts(get(tk.abk, 1)); !eq(a, []string{"start", "complete"}) {
		t.Fatalf("ABK petugas T1: %v", a)
	}
	if a := acts(get(tk.abk, 4)); len(a) != 0 { // tugas Eko
		t.Fatalf("ABK bukan petugas: %v", a)
	}
	if a := acts(get(tk.manager, 3)); !eq(a, []string{"verify", "reject", "cancel", "reopen"}) {
		t.Fatalf("manager T3 selesai: %v", a)
	}
	if a := acts(get(tk.abk, 3)); len(a) != 0 { // ABK tak pernah verifikasi/tolak
		t.Fatalf("ABK T3: %v", a)
	}
	if a := acts(get(tk.manager, 4)); !eq(a, []string{"reopen"}) {
		t.Fatalf("manager T4 diverifikasi: %v", a)
	}
	if a := acts(get(tk.abk, 5)); !eq(a, []string{"start", "complete"}) {
		t.Fatalf("ABK T5 ditolak: %v", a)
	}
	if a := acts(get(tk.manager, 2)); !eq(a, []string{"edit", "complete", "cancel"}) {
		t.Fatalf("manager T2 proses: %v", a)
	}
	if a := acts(get(tk.manager, 6)); !eq(a, []string{"reopen"}) {
		t.Fatalf("manager T6 dibatalkan: %v", a)
	}
	// Isi detail.
	d := get(tk.manager, 3)
	if d["number"] != "TUGAS-2026-11-0003" || len(d["history"].([]any)) != 3 || d["completion_note"] != "Air minum aman." || d["is_on_time"] != true {
		t.Fatalf("T3: %v", d)
	}
	as := d["assignees"].([]any)
	if len(as) != 1 || as[0].(map[string]any)["role"] != "primary" || as[0].(map[string]any)["shift"] != "morning" {
		t.Fatalf("assignees: %v", as)
	}
	if v := get(tk.manager, 4)["verification"].(map[string]any); v["note"] != "Rapi." || v["by_name"] != "Farm Manager Contoh" {
		t.Fatalf("verification: %v", v)
	}
	if rj := get(tk.manager, 5)["rejection"].(map[string]any); rj["note"] != "Catat kondisi tiap ekor." {
		t.Fatalf("rejection: %v", rj)
	}
	if c := get(tk.manager, 6)["cancellation"].(map[string]any); c["reason"] != "Sudah diperbaiki vendor." {
		t.Fatalf("cancellation: %v", c)
	}
	if get(tk.manager, 7)["status"] != "overdue" {
		t.Fatalf("T7 overdue turunan")
	}
	mustStatus(t, h.do("GET", "/v1/tasks/"+tid(9999), tk.manager, nil, nil), 404, "not_found")
	mustStatus(t, h.do("GET", "/v1/tasks/xx", tk.manager, nil, nil), 404, "not_found")
	mustStatus(t, h.do("GET", "/v1/tasks/"+tTask(1), tk.finance, nil, nil), 403, "forbidden")
}

func TestTimTugasAlurLengkap(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	post := func(path, tok, k string, body map[string]any) resp {
		if body == nil {
			body = map[string]any{}
		}
		return h.do("POST", path, tok, body, key(k))
	}
	future := time.Now().AddDate(0, 0, 3).Format("2006-01-02")

	// Validasi: semua galat sekaligus.
	r := post("/v1/tasks", tk.manager, "tk-v1", map[string]any{"source": "x", "pic_employee_id": tid(9999), "block_id": tid(201), "notes": strings.Repeat("c", 501)})
	mustStatus(t, r, 422, "validation_failed")
	m := fieldMsgs(r)
	for k, v := range map[string]string{"source": "Sumber pekerjaan tidak valid.", "date": "Tanggal wajib diisi.", "pic_employee_id": "PIC wajib dipilih.",
		"block_id": "Pilih kandang dahulu.", "notes": "Catatan maksimal 500 karakter."} {
		if m[k] != v {
			t.Fatalf("%s: %q (%v)", k, m[k], m)
		}
	}
	r = post("/v1/tasks", tk.manager, "tk-v2", map[string]any{"source": "template", "date": future, "pic_employee_id": tid(5001)})
	if fieldMsgs(r)["template_id"] != "Jobdesk wajib dipilih." {
		t.Fatalf("template wajib: %v", r.Body)
	}
	r = post("/v1/tasks", tk.manager, "tk-v3", map[string]any{"source": "custom", "date": future, "pic_employee_id": tid(5001)})
	if fieldMsgs(r)["title"] != "Nama tugas wajib diisi." {
		t.Fatalf("title wajib: %v", r.Body)
	}
	r = post("/v1/tasks", tk.manager, "tk-v4", map[string]any{"source": "custom", "title": strings.Repeat("t", 81), "date": future, "pic_employee_id": tid(5001),
		"assistant_employee_ids": []string{tid(5001)}})
	m = fieldMsgs(r)
	if m["title"] != "Nama tugas maksimal 80 karakter." || m["assistant_employee_ids"] != "Petugas tambahan tidak valid." {
		t.Fatalf("v4: %v", m)
	}
	// Nonaktif tidak bisa jadi PIC; blok bukan milik kandang.
	r = post("/v1/tasks", tk.manager, "tk-v5", map[string]any{"source": "custom", "title": "x", "date": future, "pic_employee_id": tid(50603), "pen_id": tid(101), "block_id": tid(211)})
	m = fieldMsgs(r)
	if m["pic_employee_id"] != "PIC wajib dipilih." || m["block_id"] == "" {
		t.Fatalf("v5: %v", m)
	}
	// Hak: ABK dan Finance tidak boleh membuat.
	body := map[string]any{"source": "template", "template_id": tid(50756), "date": future, "pic_employee_id": tid(5001),
		"assistant_employee_ids": []string{tid(5002)}, "pen_id": tid(101), "block_id": tid(201), "notes": "Bawa sekop"}
	mustStatus(t, post("/v1/tasks", tk.abk, "tk-f1", body), 403, "forbidden")
	mustStatus(t, post("/v1/tasks", tk.finance, "tk-f2", body), 403, "forbidden")

	// Sukses.
	r = post("/v1/tasks", tk.manager, "tk-ok", body)
	mustStatus(t, r, 201, "")
	d := tdata(t, r)
	id := d["id"].(string)
	prefix := "TUGAS-" + future[:7] + "-"
	if !strings.HasPrefix(d["number"].(string), prefix) || d["title"] != "Bersihkan kandang" || d["category"].(map[string]any)["name"] != "Kebersihan" ||
		d["status"] != "not_started" || d["source"] != "template" || d["description"] != "Bawa sekop" || d["pic"].(map[string]any)["name"] != "Dimas" ||
		d["block"].(map[string]any)["name"] != "A1" || len(d["assignees"].([]any)) != 2 || len(d["history"].([]any)) != 1 || d["version"].(float64) != 1 {
		t.Fatalf("hasil buat: %v", d)
	}
	// Replay idempoten.
	r2 := post("/v1/tasks", tk.manager, "tk-ok", body)
	if r2.Header.Get("Idempotent-Replayed") != "true" || tdata(t, r2)["id"] != id {
		t.Fatalf("replay")
	}

	// ABK petugas mulai; ABK lain (bukan petugas) 403; mulai ulang → 409.
	mustStatus(t, post("/v1/tasks/"+tTask(7)+"/start", tk.abk, "tk-s0", nil), 403, "forbidden") // tugas Eko
	r = post("/v1/tasks/"+id+"/start", tk.abk, "tk-s1", nil)
	mustStatus(t, r, 200, "")
	if tdata(t, r)["status"] != "in_progress" || tdata(t, r)["started_at"] == nil {
		t.Fatalf("start: %v", r.Body)
	}
	r = post("/v1/tasks/"+id+"/start", tk.abk, "tk-s2", nil)
	mustStatus(t, r, 409, "state_conflict")
	if errMsg(r) != "Status tugas sudah berubah. Muat ulang untuk melihat keadaan terbaru." {
		t.Fatalf("pesan: %s", errMsg(r))
	}
	// Selesai: catatan terlalu panjang → 422; sukses.
	r = post("/v1/tasks/"+id+"/complete", tk.abk, "tk-c0", map[string]any{"note": strings.Repeat("c", 501)})
	if fieldMsgs(r)["note"] != "Catatan maksimal 500 karakter." {
		t.Fatalf("note panjang: %v", r.Body)
	}
	r = post("/v1/tasks/"+id+"/complete", tk.abk, "tk-c1", map[string]any{"note": "Beres"})
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "completed" || d["completed_at"] == nil || d["is_on_time"] != true || d["completion_note"] != "Beres" {
		t.Fatalf("complete: %v", d)
	}
	if a := tmStrs(d["allowed_actions"]); len(a) != 0 {
		t.Fatalf("ABK setelah selesai tanpa aksi: %v", a)
	}
	// ABK tak boleh verifikasi/tolak/batalkan/buka lagi/ubah.
	abkBody := map[string]map[string]any{"verify": {"note": "x"}, "reject": {"note": "x"}, "cancel": {"reason": "x"}, "reopen": {}}
	for _, act := range []string{"verify", "reject", "cancel", "reopen"} {
		mustStatus(t, post("/v1/tasks/"+id+"/"+act, tk.abk, "tk-x-"+act, abkBody[act]), 403, "forbidden")
	}
	mustStatus(t, h.do("PATCH", "/v1/tasks/"+id, tk.abk, map[string]any{"version": 4}, nil), 403, "forbidden")
	// Tolak tanpa catatan → 422; tolak → rejected, completed_at kosong.
	r = post("/v1/tasks/"+id+"/reject", tk.manager, "tk-r0", nil)
	mustStatus(t, r, 422, "validation_failed")
	if fieldMsgs(r)["note"] != "Catatan perbaikan wajib diisi." {
		t.Fatalf("reject note: %v", r.Body)
	}
	r = post("/v1/tasks/"+id+"/reject", tk.manager, "tk-r1", map[string]any{"note": "Foto kurang jelas"})
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "rejected" || d["completed_at"] != nil || d["is_on_time"] != nil || d["rejection"].(map[string]any)["note"] != "Foto kurang jelas" {
		t.Fatalf("reject: %v", d)
	}
	// ABK mulai ulang dari rejected → proses; banner rejection hilang.
	r = post("/v1/tasks/"+id+"/start", tk.abk, "tk-s3", nil)
	mustStatus(t, r, 200, "")
	if tdata(t, r)["rejection"] != nil {
		t.Fatalf("rejection harus hilang")
	}
	post("/v1/tasks/"+id+"/complete", tk.abk, "tk-c2", nil)
	// Verifikasi; verifikasi ulang → 409.
	r = post("/v1/tasks/"+id+"/verify", tk.manager, "tk-v10", map[string]any{"note": "Bagus"})
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "verified" || d["verification"].(map[string]any)["note"] != "Bagus" {
		t.Fatalf("verify: %v", d)
	}
	mustStatus(t, post("/v1/tasks/"+id+"/verify", tk.manager, "tk-v11", nil), 409, "state_conflict")
	// Batalkan verified → 409; buka lagi → not_started, riwayat dipertahankan.
	mustStatus(t, post("/v1/tasks/"+id+"/cancel", tk.manager, "tk-k0", map[string]any{"reason": "x"}), 409, "state_conflict")
	r = post("/v1/tasks/"+id+"/reopen", tk.manager, "tk-o1", nil)
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["status"] != "not_started" || d["started_at"] != nil || d["completed_at"] != nil || d["verification"] != nil {
		t.Fatalf("reopen: %v", d)
	}
	evs := d["history"].([]any)
	last := evs[len(evs)-1].(map[string]any)["event"]
	if last != "reopened" || len(evs) < 8 {
		t.Fatalf("riwayat: %d %v", len(evs), last)
	}
	// Batalkan: alasan wajib.
	r = post("/v1/tasks/"+id+"/cancel", tk.manager, "tk-k1", nil)
	if fieldMsgs(r)["reason"] != "Alasan wajib diisi." {
		t.Fatalf("alasan: %v", r.Body)
	}
	r = post("/v1/tasks/"+id+"/cancel", tk.manager, "tk-k2", map[string]any{"reason": "Dobel jadwal"})
	mustStatus(t, r, 200, "")
	if tdata(t, r)["cancellation"].(map[string]any)["reason"] != "Dobel jadwal" || tdata(t, r)["status"] != "cancelled" {
		t.Fatalf("cancel: %v", r.Body)
	}
	// Ubah tugas dibatalkan → 409.
	mustStatus(t, h.do("PATCH", "/v1/tasks/"+id, tk.manager, map[string]any{"version": 1}, nil), 409, "state_conflict")
}

func TestTimTugasUbah(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	future := time.Now().AddDate(0, 0, 4).Format("2006-01-02")
	r := h.do("POST", "/v1/tasks", tk.manager, map[string]any{"source": "custom", "title": "Rapikan gudang pakan", "date": future, "pic_employee_id": tid(5002)}, key("ub-1"))
	mustStatus(t, r, 201, "")
	id, ver := tdata(t, r)["id"].(string), tdata(t, r)["version"].(float64)
	if ver != 1 {
		t.Fatalf("versi awal")
	}
	patch := func(body map[string]any) resp { return h.do("PATCH", "/v1/tasks/"+id, tk.manager, body, nil) }
	mustStatus(t, patch(map[string]any{"title": "x"}), 422, "validation_failed") // version wajib
	mustStatus(t, patch(map[string]any{"version": 7, "title": "x"}), 409, "stale_version")
	r = patch(map[string]any{"version": 1, "title": "", "date": ""})
	if fieldMsgs(r)["title"] != "Nama tugas wajib diisi." || fieldMsgs(r)["date"] != "Tanggal wajib diisi." {
		t.Fatalf("patch validasi: %v", r.Body)
	}
	r = patch(map[string]any{"version": 1, "title": "Rapikan gudang", "assistant_employee_ids": []string{tid(5001), tid(5005)}, "notes": "Hari ini"})
	mustStatus(t, r, 200, "")
	d := tdata(t, r)
	if d["title"] != "Rapikan gudang" || d["version"].(float64) != 2 || len(d["assignees"].([]any)) != 3 || d["description"] != "Hari ini" || len(d["history"].([]any)) != 1 {
		t.Fatalf("patch: %v", d)
	}
	// Ganti sumber ke template: title dikosongkan & wajib template; lalu isi template.
	r = patch(map[string]any{"version": 2, "source": "template"})
	if fieldMsgs(r)["template_id"] != "Jobdesk wajib dipilih." {
		t.Fatalf("ganti sumber: %v", r.Body)
	}
	r = patch(map[string]any{"version": 2, "source": "template", "template_id": tid(50751)})
	mustStatus(t, r, 200, "")
	d = tdata(t, r)
	if d["title"] != "Pemberian pakan pagi" || d["source"] != "template" || d["category"].(map[string]any)["name"] != "Pakan & Minum" {
		t.Fatalf("ke template: %v", d)
	}
	// Kosongkan petugas tambahan dan kandang.
	r = patch(map[string]any{"version": 3, "assistant_employee_ids": nil, "pen_id": nil, "block_id": nil})
	mustStatus(t, r, 200, "")
	if len(tdata(t, r)["assignees"].([]any)) != 1 || tdata(t, r)["pen"] != nil {
		t.Fatalf("kosongkan: %v", r.Body)
	}
	// Tugas selesai tidak dapat diubah.
	mustStatus(t, h.do("PATCH", "/v1/tasks/"+tTask(3), tk.manager, map[string]any{"version": 1, "title": "x"}, nil), 409, "state_conflict")
}

func TestTimTugasFotoBukti(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	ctx := context.Background()
	upload := func(id, userID, purpose string) {
		_, err := h.app.DB.Pool().Exec(ctx, `INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ($1, $2, $3, $4, 'image/jpeg', 100, $5)`,
			id, DevFarmID, userID, purpose, "k/"+id)
		if err != nil {
			t.Fatal(err)
		}
	}
	abkUser, mgrUser := "01930000-0000-7000-8000-0000000000a3", "01930000-0000-7000-8000-0000000000a2"
	upload(tid(60001), abkUser, "task_proof")
	upload(tid(60002), mgrUser, "task_proof")     // milik pengguna lain
	upload(tid(60003), abkUser, "employee_photo") // purpose salah
	complete := func(task int, k, photo string) resp {
		return h.do("POST", "/v1/tasks/"+tTask(task)+"/complete", tk.abk, map[string]any{"photo_upload_id": photo}, key(k))
	}
	for i, p := range []string{tid(60002), tid(60003), tid(60999)} {
		r := complete(1, fmt.Sprintf("ft-%d", i), p)
		mustStatus(t, r, 422, "validation_failed")
		if fieldMsgs(r)["photo_upload_id"] != "Foto tidak ditemukan. Ambil ulang foto." {
			t.Fatalf("foto %d: %v", i, r.Body)
		}
	}
	r := complete(1, "ft-ok", tid(60001))
	mustStatus(t, r, 200, "")
	// Unggahan yang sudah dirujuk tidak bisa dipakai lagi.
	r = complete(2, "ft-dup", tid(60001))
	mustStatus(t, r, 422, "validation_failed")
}

func TestTimTugasKonkurensi(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	future := time.Now().AddDate(0, 0, 5).Format("2006-01-02")

	// Penomoran: tugas paralel pada bulan yang sama → nomor unik berurutan.
	const n = 8
	numbers := make([]string, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := h.do("POST", "/v1/tasks", tk.manager, map[string]any{"source": "custom", "title": fmt.Sprintf("Paralel %d", i), "date": future, "pic_employee_id": tid(5001)}, key(fmt.Sprintf("kn-%d", i)))
			if r.Status != 201 {
				t.Errorf("buat paralel %d: %d %v", i, r.Status, r.Body)
				return
			}
			numbers[i] = tdata(t, r)["number"].(string)
		}(i)
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, nb := range numbers {
		if nb == "" || seen[nb] {
			t.Fatalf("nomor ganda/kosong: %v", numbers)
		}
		seen[nb] = true
	}

	// Aksi paralel pada satu tugas dengan kunci berbeda: satu menang, sisanya 409.
	r := h.do("POST", "/v1/tasks", tk.manager, map[string]any{"source": "custom", "title": "Berebut", "date": future, "pic_employee_id": tid(5001)}, key("kn-x"))
	id := tdata(t, r)["id"].(string)
	codes := make([]int, 6)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i] = h.do("POST", "/v1/tasks/"+id+"/start", tk.abk, map[string]any{}, key(fmt.Sprintf("kn-s-%d", i))).Status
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
		t.Fatalf("start paralel: %v", codes)
	}
}

func TestTimTugasLingkupFarm(t *testing.T) {
	h := newHarness(t)
	tk := timLogin(h)
	ctx := context.Background()
	pool := h.app.DB.Pool()
	other := "01930000-0000-7000-8000-00000000f002"
	for _, sql := range []string{
		`INSERT INTO farms (id, name, short_name) VALUES ('` + other + `', 'Farm Lain', 'Lain')`,
		`INSERT INTO employees (id, farm_id, name) VALUES ('` + tid(70001) + `', '` + other + `', 'ABK Farm Lain')`,
		`INSERT INTO tasks (id, farm_id, number, title, source, task_date) VALUES ('` + tid(70002) + `', '` + other + `', 'TUGAS-2026-11-9999', 'Lain', 'custom', '2026-11-01')`,
		`INSERT INTO task_assignees (task_id, employee_id, role) VALUES ('` + tid(70002) + `', '` + tid(70001) + `', 'primary')`,
		`INSERT INTO payrolls (id, farm_id, employee_id, month) VALUES ('` + tid(70003) + `', '` + other + `', '` + tid(70001) + `', '2026-10')`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ method, path, tok string }{
		{"GET", "/v1/employees/" + tid(70001), tk.manager},
		{"GET", "/v1/tasks/" + tid(70002), tk.manager},
		{"GET", "/v1/payrolls/" + tid(70003), tk.finance},
		{"GET", "/v1/performance/" + tid(70001), tk.manager},
	} {
		mustStatus(t, h.do(c.method, c.path, c.tok, nil, nil), 404, "not_found")
	}
	mustStatus(t, h.do("POST", "/v1/tasks/"+tid(70002)+"/start", tk.manager, map[string]any{}, key("farm-s")), 404, "not_found")
	mustStatus(t, h.do("POST", "/v1/payrolls/"+tid(70003)+"/approve", tk.finance, map[string]any{"version": 1}, key("farm-a")), 404, "not_found")
	mustStatus(t, h.do("PATCH", "/v1/employees/"+tid(70001), tk.manager, map[string]any{"version": 1}, nil), 404, "not_found")
	// Tidak muncul di daftar.
	r := h.do("GET", "/v1/employees?q=Farm+Lain", tk.manager, nil, nil)
	if len(tlist(t, r)) != 0 {
		t.Fatalf("daftar bocor lintas farm")
	}
	// Perpindahan / PIC dari farm lain → galat validasi (bukan bocor).
	r = h.do("POST", "/v1/employee-transfers", tk.manager, map[string]any{"employee_id": tid(70001), "pen_id": tid(101), "block_id": tid(201), "shift": "morning", "effective_date": "2026-11-20", "reason": "x"}, key("farm-t"))
	mustStatus(t, r, 422, "validation_failed")
}
