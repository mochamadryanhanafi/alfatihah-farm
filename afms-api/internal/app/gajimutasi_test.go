package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Uji agen "gajimutasi": gaji tulis (payroll.Create/Update/Cancel, employee.UpdateSalary) dan mutasi lama
// (transfer.Receive/Complete). Basis data = testdb.NewIntegration (FK utuh) + aplikasi penuh (NewWithDB).

const gmMaxSalary = 100_000_000_000

type gmEnv struct {
	*aplEnv
	admin, manager, abk, finance string
	keySeq                       atomic.Int64
}

func gmNewEnv(t *testing.T) *gmEnv {
	t.Helper()
	e := &gmEnv{aplEnv: aplNewEnv(t)}
	e.admin, e.manager, e.abk, e.finance = e.login("superadmin@afms.test"), e.login("manager@afms.test"), e.login("abk@afms.test"), e.login("finance@afms.test")
	return e
}

func (e *gmEnv) call(method, path, tok string, body any, key string) resp {
	if key == "" {
		key = fmt.Sprintf("gm-%d", e.keySeq.Add(1))
	}
	return e.do(method, path, tok, body, map[string]string{"Idempotency-Key": key})
}

func gmData(t *testing.T, r resp, status int) map[string]any {
	t.Helper()
	return aplData(t, r, status)
}

func gmErr(t *testing.T, r resp, status int, code string) map[string]string {
	t.Helper()
	if r.Status != status || errCode(r) != code {
		t.Fatalf("mau %d %s, dapat %d %s: %v", status, code, r.Status, errCode(r), r.Body)
	}
	return tmFieldMsgs(r)
}

func gmNum(v any) int64 { f, _ := v.(float64); return int64(f) }

func gmMonth() string { return aplToday().Format("2006-01") }

func gmEmp(n int) string { return tid(n) }

func gmCtx() context.Context { return context.Background() }

func TestGmRuteTerimplementasi(t *testing.T) {
	h := newHarness(t)
	want := map[string]bool{"employee.UpdateSalary": true, "payroll.Create": true, "payroll.Update": true, "payroll.Cancel": true,
		"transfer.Receive": true, "transfer.Complete": true}
	n := 0
	for _, rt := range h.app.Router.Routes() {
		if want[rt.Handler] {
			n++
			if !h.app.Router.Implemented(rt) {
				t.Errorf("%s (%s) belum terimplementasi", rt.Key(), rt.Handler)
			}
		}
	}
	if n != len(want) {
		t.Fatalf("mau %d rute, dapat %d", len(want), n)
	}
}

// Gaji pokok ABK: izin, validasi, versi, 💰 dan audit tanpa nominal.
func TestGmGajiPokok(t *testing.T) {
	e := gmNewEnv(t)
	emp := gmEmp(5001)
	path := "/v1/employees/" + emp + "/salary"
	var ver int
	e.scan(`SELECT version FROM employees WHERE id = $1`, []any{emp}, &ver)

	body := map[string]any{"version": ver, "base_salary_amount": 2750000, "incentive_amount": 150000}
	for _, tok := range []string{e.abk, e.manager} { // ABK dan Farm Manager (hanya payroll.view) ditolak
		if r := e.call("PUT", path, tok, body, ""); r.Status != 403 {
			t.Fatalf("tanpa payroll.manage mau 403: %d %v", r.Status, r.Body)
		}
	}
	f := gmErr(t, e.call("PUT", path, e.finance, map[string]any{"version": ver, "incentive_amount": -1, "deduction_amount": gmMaxSalary + 1}, ""), 422, "validation_failed")
	if f["base_salary_amount"] != "Gaji pokok wajib diisi." || f["incentive_amount"] != "Nominal tidak boleh negatif." || f["deduction_amount"] == "" {
		t.Fatalf("galat validasi: %v", f)
	}
	gmErr(t, e.call("PUT", path, e.finance, map[string]any{"version": ver + 5, "base_salary_amount": 1}, ""), 409, "stale_version")
	e.aplFarmBSetup()
	e.exec(`INSERT INTO employees (id, farm_id, name) VALUES ($1, $2, 'ABK Farm B')`, gmEmp(95001), aplFarmB)
	if r := e.call("PUT", "/v1/employees/"+gmEmp(95001)+"/salary", e.finance, body, ""); r.Status != 404 {
		t.Fatalf("ABK farm lain mau 404: %d", r.Status)
	}

	d := gmData(t, e.call("PUT", path, e.finance, body, "gm-salary-1"), 200)
	sal, _ := d["salary"].(map[string]any)
	if gmNum(sal["base_salary_amount"]) != 2750000 || gmNum(sal["incentive_amount"]) != 150000 || gmNum(sal["deduction_amount"]) != 0 || gmNum(d["version"]) != int64(ver+1) {
		t.Fatalf("hasil gaji pokok: %v", d)
	}
	r2 := e.call("PUT", path, e.finance, body, "gm-salary-1") // PUT bukan rute 🔁: kirim ulang = versi basi (tak diterapkan dua kali)
	if r2.Status != 409 || errCode(r2) != "stale_version" {
		t.Fatalf("kirim ulang PUT mau 409 stale_version: %d %v", r2.Status, r2.Body)
	}
	var v2 int
	e.scan(`SELECT version FROM employees WHERE id = $1`, []any{emp}, &v2)
	if v2 != ver+1 {
		t.Fatalf("versi bertambah sekali: %d", v2)
	}
	var changes string
	e.scan(`SELECT changes::text FROM audit_log WHERE entity_type = 'employee' AND entity_id = $1 AND action = 'employee.update' ORDER BY created_at DESC LIMIT 1`, []any{emp}, &changes)
	if strings.Contains(changes, "2750000") || strings.Contains(changes, "150000") {
		t.Fatalf("audit memuat nominal: %s", changes)
	}
	// ABK tak pernah menerima blok gaji
	if r := e.do("GET", "/v1/employees/"+emp, e.abk, nil, nil); r.Status == 200 {
		if _, ok := r.Body["data"].(map[string]any)["salary"]; ok {
			t.Fatalf("ABK menerima blok salary")
		}
	}
}

// Buat slip: massal, ulang, periode bebas, irisan, validasi, izin, lingkup farm.
func TestGmGajiBuat(t *testing.T) {
	e := gmNewEnv(t)
	month := gmMonth()
	e.exec(`UPDATE employees SET base_salary_amount = 0 WHERE id = $1`, gmEmp(5005)) // Hendra: belum bergaji pokok

	for _, tok := range []string{e.abk, e.manager} {
		if r := e.call("POST", "/v1/payrolls", tok, map[string]any{"mode": "all_active", "month": month}, ""); r.Status != 403 {
			t.Fatalf("mau 403: %d", r.Status)
		}
	}
	f := gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{}, ""), 422, "validation_failed")
	if f["mode"] != "Pilih mode pembuatan slip." {
		t.Fatalf("mode: %v", f)
	}
	f = gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active"}, ""), 422, "validation_failed")
	if f["month"] != "Bulan wajib diisi." {
		t.Fatalf("month: %v", f)
	}
	f = gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active", "month": "2099-01"}, ""), 422, "validation_failed")
	if f["month"] != "Bulan tidak boleh di masa depan." {
		t.Fatalf("month depan: %v", f)
	}
	f = gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "note": strings.Repeat("x", 301)}, ""), 422, "validation_failed")
	if f["employee_id"] != "ABK wajib dipilih." || f["period_from"] != "Tanggal mulai dan selesai wajib diisi." || f["note"] != "Catatan terlalu panjang." {
		t.Fatalf("single kosong: %v", f)
	}
	f = gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(5001), "period_from": "2026-09-20", "period_to": "2026-09-01"}, ""), 422, "validation_failed")
	if f["period_from"] != "Tanggal mulai tidak boleh setelah tanggal selesai." {
		t.Fatalf("urutan: %v", f)
	}
	gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(5001), "period_from": "2025-01-01", "period_to": "2026-02-01"}, ""), 422, "validation_failed")
	gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(99999), "period_from": "2026-09-01", "period_to": "2026-09-10"}, ""), 422, "reference_not_found")
	e.aplFarmBSetup()
	e.exec(`INSERT INTO employees (id, farm_id, name, base_salary_amount) VALUES ($1, $2, 'ABK Farm B', 1000)`, gmEmp(95001), aplFarmB)
	f = gmErr(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(95001), "period_from": "2026-09-01", "period_to": "2026-09-10"}, ""), 422, "reference_not_found")
	if f["employee_id"] != "ABK tidak ditemukan." {
		t.Fatalf("ABK farm lain: %v", f)
	}

	// massal
	nextMonth := aplToday().AddDate(0, 1, 0).Format("2006-01") + "-01"
	wantActive := e.count(`SELECT count(*) FROM employees WHERE farm_id = $1 AND status = 'active' AND (join_date IS NULL OR join_date < $2::date) AND base_salary_amount > 0`, DevFarmID, nextMonth)
	d := gmData(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active", "month": month, "note": "Gaji bulanan"}, "gm-create-1"), 201)
	created, skipped := d["created"].([]any), d["skipped"].([]any)
	if len(created) != wantActive {
		t.Fatalf("slip dibuat %d, mau %d: %v", len(created), wantActive, d)
	}
	sawNoSalary := false
	for _, s := range skipped {
		m := s.(map[string]any)
		if m["reason"] == "no_salary" && m["employee"].(map[string]any)["name"] == "Hendra Kusuma" {
			sawNoSalary = true
		}
	}
	if !sawNoSalary {
		t.Fatalf("Hendra harus dilewati no_salary: %v", skipped)
	}
	nums := map[string]bool{}
	for _, c := range created {
		m := c.(map[string]any)
		num, _ := m["number"].(string)
		if !strings.HasPrefix(num, "GAJI-"+month+"-") || nums[num] {
			t.Fatalf("nomor slip: %v", m)
		}
		nums[num] = true
		if m["status"] != "draft" || gmNum(m["version"]) != 1 || m["note"] != "Gaji bulanan" || m["has_slip"] != false {
			t.Fatalf("slip baru: %v", m)
		}
		acts := fmt.Sprint(m["allowed_actions"])
		if !strings.Contains(acts, "approve") || !strings.Contains(acts, "edit") || !strings.Contains(acts, "cancel") {
			t.Fatalf("allowed_actions draft (finance): %v", acts)
		}
		if gmNum(m["overtime_amount"]) != 0 || gmNum(m["performance_bonus_amount"]) != 0 {
			t.Fatalf("lembur/bonus mulai 0: %v", m)
		}
	}
	var base, inc int64
	e.scan(`SELECT sum(amount) FILTER (WHERE kind = 'base_salary'), sum(amount) FILTER (WHERE kind = 'incentive') FROM payroll_lines l JOIN payrolls p ON p.id = l.payroll_id
		WHERE p.employee_id = $1 AND p.month = $2`, []any{gmEmp(5001), month}, &base, &inc)
	if base != 2400000 || inc != 300000 {
		t.Fatalf("komponen awal Dimas: %d %d", base, inc)
	}
	// skor slip = skor modul Performa untuk bulan itu
	var score *int
	e.scan(`SELECT performance_score FROM payrolls WHERE employee_id = $1 AND month = $2`, []any{gmEmp(5001), month}, &score)
	if pr := e.do("GET", "/v1/performance/"+gmEmp(5001)+"?month="+month, e.manager, nil, nil); pr.Status == 200 && score != nil {
		if ps, _ := pr.Body["data"].(map[string]any); gmNum(ps["score"]) != int64(*score) {
			t.Fatalf("skor slip %d ≠ skor performa %v", *score, ps["score"])
		}
	}
	// replay idempoten
	r2 := e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active", "month": month, "note": "Gaji bulanan"}, "gm-create-1")
	if r2.Status != 201 || len(gmData(t, r2, 201)["created"].([]any)) != wantActive {
		t.Fatalf("replay: %d %v", r2.Status, r2.Body)
	}
	// ulang bulan yang sama (kunci baru): tidak membuat ganda
	d3 := gmData(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active", "month": month}, ""), 200)
	if len(d3["created"].([]any)) != 0 {
		t.Fatalf("ulang tidak boleh membuat: %v", d3)
	}
	for _, s := range d3["skipped"].([]any) {
		if m := s.(map[string]any); m["reason"] != "already_exists" && m["reason"] != "no_salary" {
			t.Fatalf("alasan lewati: %v", m)
		}
	}
	if n := e.count(`SELECT count(*) FROM payrolls WHERE month = $1 AND status <> 'cancelled'`, month); n != wantActive {
		t.Fatalf("jumlah slip %d, mau %d", n, wantActive)
	}

	// periode bebas satu ABK
	single := map[string]any{"mode": "single", "employee_id": gmEmp(5001), "period_from": "2026-09-01", "period_to": "2026-09-15"}
	d = gmData(t, e.call("POST", "/v1/payrolls", e.finance, single, ""), 201)
	c0 := d["created"].([]any)[0].(map[string]any)
	if c0["period_from"] != "2026-09-01" || c0["period_to"] != "2026-09-15" || c0["month"] != "2026-09" || !strings.HasPrefix(c0["number"].(string), "GAJI-2026-09-") {
		t.Fatalf("slip periode bebas: %v", c0)
	}
	dup := e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(5001), "period_from": "2026-09-10", "period_to": "2026-09-30"}, "")
	gmErr(t, dup, 409, "duplicate")
	if !strings.Contains(tmErrMsg(dup), c0["number"].(string)) {
		t.Fatalf("pesan duplikat harus memuat nomor: %s", tmErrMsg(dup))
	}
	gmData(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(5001), "period_from": "2026-09-16", "period_to": "2026-09-30"}, ""), 201)
	if n := e.count(`SELECT count(*) FROM expenses WHERE source_ref LIKE 'payroll-%'`); n != 0 {
		t.Fatalf("buat slip tidak memposting biaya: %d", n)
	}
	// lingkup farm
	e.exec(`INSERT INTO payrolls (id, farm_id, employee_id, month, status) VALUES ($1, $2, $3, '2026-09', 'draft')`, gmEmp(95101), aplFarmB, gmEmp(95001))
	if r := e.do("PATCH", "/v1/payrolls/"+gmEmp(95101), e.finance, map[string]any{"version": 1, "note": "x"}, nil); r.Status != 404 {
		t.Fatalf("ubah slip farm lain mau 404: %d", r.Status)
	}
	if r := e.call("POST", "/v1/payrolls/"+gmEmp(95101)+"/cancel", e.finance, map[string]any{"version": 1, "reason": "alasan cukup"}, ""); r.Status != 404 {
		t.Fatalf("batal slip farm lain mau 404: %d", r.Status)
	}
}

// Ubah draf & batal; slip dibayar → biaya gaji terposting lalu terbalik; periode tertutup menolak.
func TestGmGajiUbahBatal(t *testing.T) {
	e := gmNewEnv(t)
	create := func(emp int, from, to string) map[string]any {
		d := gmData(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(emp), "period_from": from, "period_to": to}, ""), 201)
		return d["created"].([]any)[0].(map[string]any)
	}
	s1 := create(5002, "2026-08-01", "2026-08-31") // Eko 2.4jt + 200rb
	id1 := s1["id"].(string)
	p1 := "/v1/payrolls/" + id1

	if r := e.do("PATCH", p1, e.manager, map[string]any{"version": 1, "note": "x"}, nil); r.Status != 403 {
		t.Fatalf("PATCH tanpa payroll.manage mau 403: %d", r.Status)
	}
	if r := e.call("POST", p1+"/cancel", e.manager, map[string]any{"version": 1, "reason": "alasan cukup"}, ""); r.Status != 403 {
		t.Fatalf("cancel tanpa payroll.void mau 403: %d", r.Status)
	}
	if r := e.do("PATCH", p1, e.abk, map[string]any{"version": 1}, nil); r.Status != 403 {
		t.Fatalf("ABK mau 403: %d", r.Status)
	}

	// 2.4jt + 200rb + 900rb + 100rb − 50rb = 3.55jt
	d := gmData(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 1, "overtime_amount": 900000, "performance_bonus_amount": 100000, "deduction_amount": 50000, "note": "Lembur Agustus"}, nil), 200)
	if gmNum(d["total_amount"]) != 3550000 || gmNum(d["version"]) != 2 || d["note"] != "Lembur Agustus" {
		t.Fatalf("hasil ubah: %v", d)
	}
	f := gmErr(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 2, "overtime_amount": -5}, nil), 422, "validation_failed")
	if f["overtime_amount"] != "Nominal tidak boleh negatif." {
		t.Fatalf("negatif: %v", f)
	}
	f = gmErr(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 2, "deduction_amount": 99000000}, nil), 422, "validation_failed")
	if f["deduction_amount"] != "Total gaji tidak boleh negatif." {
		t.Fatalf("total negatif: %v", f)
	}
	gmErr(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 1, "note": "x"}, nil), 409, "stale_version")
	gmErr(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 2}, nil), 400, "bad_request")
	d = gmData(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 2, "note": nil}, nil), 200)
	if d["note"] != nil {
		t.Fatalf("catatan null: %v", d)
	}

	f = gmErr(t, e.call("POST", p1+"/cancel", e.finance, map[string]any{"version": 3, "reason": "  ab "}, ""), 422, "validation_failed")
	if f["reason"] != "Alasan wajib diisi (minimal 5 karakter)." {
		t.Fatalf("alasan: %v", f)
	}
	gmErr(t, e.call("POST", p1+"/cancel", e.finance, map[string]any{"version": 99, "reason": "salah input"}, ""), 409, "stale_version")
	d = gmData(t, e.call("POST", p1+"/cancel", e.finance, map[string]any{"version": 3, "reason": "Salah input periode"}, "gm-cancel-1"), 200)
	if d["status"] != "cancelled" || d["has_slip"] != false || d["cancel_reason"] != "Salah input periode" || d["cancelled_at"] == nil || len(d["allowed_actions"].([]any)) != 0 {
		t.Fatalf("slip dibatalkan: %v", d)
	}
	if r := e.call("POST", p1+"/cancel", e.finance, map[string]any{"version": 3, "reason": "Salah input periode"}, "gm-cancel-1"); r.Status != 200 {
		t.Fatalf("replay batal: %d %v", r.Status, r.Body)
	}
	gmErr(t, e.call("POST", p1+"/cancel", e.finance, map[string]any{"version": 4, "reason": "sekali lagi"}, ""), 409, "state_conflict")
	gmErr(t, e.do("PATCH", p1, e.finance, map[string]any{"version": 4, "note": "x"}, nil), 409, "state_conflict")
	gmErr(t, e.call("POST", p1+"/approve", e.finance, map[string]any{"version": 4}, ""), 409, "state_conflict")
	// slip pengganti untuk periode yang sama boleh dibuat lagi
	s2 := create(5002, "2026-08-01", "2026-08-31")
	if s2["id"] == id1 || s2["number"] == s1["number"] {
		t.Fatalf("pengganti: %v", s2)
	}
	id2 := s2["id"].(string)
	p2 := "/v1/payrolls/" + id2

	gmData(t, e.call("POST", p2+"/approve", e.finance, map[string]any{"version": 1}, ""), 200)
	r := e.do("PATCH", p2, e.finance, map[string]any{"version": 2, "note": "x"}, nil)
	gmErr(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "Slip gaji yang sudah disetujui tidak dapat diubah. Batalkan lebih dulu." {
		t.Fatalf("pesan: %s", tmErrMsg(r))
	}
	today := aplToday().Format("2006-01-02")
	paid := gmData(t, e.call("POST", p2+"/pay", e.finance, map[string]any{"version": 2, "payment_method": "transfer", "paid_date": today}, ""), 200)
	if paid["status"] != "paid" {
		t.Fatalf("bayar: %v", paid)
	}
	var amt int64
	var st string
	e.scan(`SELECT amount, status FROM expenses WHERE source = 'system' AND source_ref = $1`, []any{"payroll-" + id2}, &amt, &st)
	if st != "posted" || amt != 2600000 {
		t.Fatalf("biaya gaji terposting: %s %d", st, amt)
	}

	// periode tanggal bayar ditutup → batal ditolak, tak ada yang berubah
	y, m := aplToday().Year(), int(aplToday().Month())
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now())
		ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`, DevFarmID, y, m)
	f = gmErr(t, e.call("POST", p2+"/cancel", e.finance, map[string]any{"version": 3, "reason": "Salah bayar"}, ""), 422, "period_closed")
	if f["paid_date"] == "" {
		t.Fatalf("period_closed harus menunjuk paid_date: %v", f)
	}
	e.scan(`SELECT status FROM expenses WHERE source_ref = $1`, []any{"payroll-" + id2}, &st)
	if st != "posted" {
		t.Fatalf("biaya tetap posted saat ditolak: %s", st)
	}
	e.exec(`UPDATE accounting_periods SET status = 'open' WHERE farm_id = $1 AND year = $2 AND month = $3`, DevFarmID, y, m)

	d = gmData(t, e.call("POST", p2+"/cancel", e.finance, map[string]any{"version": 3, "reason": "Salah bayar"}, ""), 200)
	if d["status"] != "cancelled" || d["has_slip"] != false {
		t.Fatalf("batal slip dibayar: %v", d)
	}
	e.scan(`SELECT status FROM expenses WHERE source_ref = $1`, []any{"payroll-" + id2}, &st)
	if st != "void" {
		t.Fatalf("biaya gaji harus void: %s", st)
	}
	var changes string
	e.scan(`SELECT changes::text FROM audit_log WHERE entity_id = $1 AND action = 'payroll.cancel'`, []any{id2}, &changes)
	if !strings.Contains(changes, "Salah bayar") || strings.Contains(changes, "2600000") {
		t.Fatalf("audit batal: %s", changes)
	}
}

// Pembuatan massal paralel tidak pernah membuat slip ganda.
func TestGmGajiKonkurensi(t *testing.T) {
	e := gmNewEnv(t)
	month := gmMonth()
	var wg sync.WaitGroup
	var created atomic.Int64
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := e.do("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "all_active", "month": month},
				map[string]string{"Idempotency-Key": fmt.Sprintf("gm-par-%d", i)})
			if r.Status != 200 && r.Status != 201 {
				t.Errorf("paralel %d: %d %v", i, r.Status, r.Body)
				return
			}
			created.Add(int64(len(r.Body["data"].(map[string]any)["created"].([]any))))
		}(i)
	}
	wg.Wait()
	n := e.count(`SELECT count(*) FROM payrolls WHERE month = $1`, month)
	if int64(n) != created.Load() {
		t.Fatalf("slip di DB %d ≠ jumlah dilaporkan dibuat %d", n, created.Load())
	}
	if d := e.count(`SELECT count(*) FROM (SELECT employee_id FROM payrolls WHERE month = $1 GROUP BY employee_id HAVING count(*) > 1) x`, month); d != 0 {
		t.Fatalf("ada ABK dengan slip ganda: %d", d)
	}
	if d := e.count(`SELECT count(*) - count(DISTINCT number) FROM payrolls WHERE number IS NOT NULL`); d != 0 {
		t.Fatalf("nomor slip ganda")
	}
}

// --- Mutasi: terima & selesai --------------------------------------------------------------------

type gmTransfer struct {
	id, number string
	animals    []string // livestock id
	eartags    []string
	origBlocks []string // blok asal tiap ternak
}

// gmSent membuat mutasi lama berstatus Dikirim berisi n ternak aktif (bukan karantina) ke blok tujuan.
func (e *gmEnv) gmSent(seq, n int, dstPen, dstBlock, reason string) gmTransfer {
	e.t.Helper()
	tr := gmTransfer{id: devUUID(96000 + seq), number: fmt.Sprintf("MUTASI-GM-%04d", seq)}
	rows, err := e.d.Pool().Query(gmCtx(), `SELECT id::text, eartag, pen_id::text, block_id::text FROM livestock WHERE farm_id = $1 AND status = 'active'
		AND NOT is_quarantined AND block_id IS NOT NULL AND block_id <> $3
		AND id NOT IN (SELECT livestock_id FROM transfer_items WHERE result = 'in_transit') ORDER BY eartag LIMIT $2`, DevFarmID, n, dstBlock)
	if err != nil {
		e.t.Fatal(err)
	}
	var srcPen string
	for rows.Next() {
		var id, tag, blk string
		if err := rows.Scan(&id, &tag, &srcPen, &blk); err != nil {
			e.t.Fatal(err)
		}
		tr.animals, tr.eartags, tr.origBlocks = append(tr.animals, id), append(tr.eartags, tag), append(tr.origBlocks, blk)
	}
	rows.Close()
	if len(tr.animals) != n {
		e.t.Fatalf("butuh %d ternak aktif di data dev, ada %d", n, len(tr.animals))
	}
	var qr any
	if reason == "quarantine" {
		qr = "sick"
	}
	e.exec(`INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, dest_pen_id, dest_block_id, livestock_count, reason, quarantine_reason, pic_id, created_by)
		VALUES ($1, $2, $3, 'animal', 'sent', $4::date, $5, $6, $7, $8, $9, $10, $11, $11)`,
		tr.id, DevFarmID, tr.number, aplToday().AddDate(0, 0, -1).Format("2006-01-02"), srcPen, dstPen, dstBlock, n, reason, qr, "01930000-0000-7000-8000-0000000000a2")
	for i, a := range tr.animals {
		e.exec(`INSERT INTO transfer_items (id, transfer_id, farm_id, livestock_id, eartag, from_block_id, to_pen_id, to_block_id, result)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'in_transit')`, devUUID(96500+seq*10+i), tr.id, DevFarmID, a, tr.eartags[i], tr.origBlocks[i], dstPen, dstBlock)
	}
	return tr
}

func TestGmMutasiTerimaSelesai(t *testing.T) {
	e := gmNewEnv(t)
	pen := devUUID(101)
	dst := devUUID(97001)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'GM-Tujuan', 'K1-GMT', 2)`, dst, DevFarmID, pen)
	tr := e.gmSent(1, 3, pen, dst, "capacity")
	path := "/v1/transfers/" + tr.id
	rcv := func(tok string, body map[string]any, key string) resp {
		return e.call("POST", path+"/receive", tok, body, key)
	}

	if r := rcv(e.finance, map[string]any{"eartags": tr.eartags[:1]}, ""); r.Status != 403 { // Finance tanpa transfer.receive
		t.Fatalf("finance mau 403: %d", r.Status)
	}
	r := e.call("POST", path+"/complete", e.manager, map[string]any{}, "")
	gmErr(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "Selesaikan penerimaan seluruh ternak lebih dulu." {
		t.Fatalf("pesan: %s", tmErrMsg(r))
	}
	f := gmErr(t, rcv(e.manager, map[string]any{}, ""), 422, "validation_failed")
	if f["livestock_ids"] != "Pilih atau scan minimal satu ternak." {
		t.Fatalf("kosong: %v", f)
	}
	f = gmErr(t, rcv(e.manager, map[string]any{"eartags": []string{"TIDAK-ADA"}, "livestock_ids": []string{devUUID(1)}, "note": strings.Repeat("x", 256), "received_date": "2000-01-01"}, ""), 422, "validation_failed")
	if f["eartags.0"] != "Ternak TIDAK-ADA bukan bagian dari mutasi ini." || f["note"] != "Catatan terlalu panjang." ||
		f["received_date"] != "Tanggal terima tidak boleh sebelum tanggal mutasi." || f["livestock_ids.0"] == "" {
		t.Fatalf("galat gabungan: %v", f)
	}
	f = gmErr(t, rcv(e.manager, map[string]any{"eartags": tr.eartags[:1], "received_date": aplToday().AddDate(0, 0, 3).Format("2006-01-02")}, ""), 422, "validation_failed")
	if f["received_date"] == "" {
		t.Fatalf("tanggal depan: %v", f)
	}
	f = gmErr(t, rcv(e.manager, map[string]any{"eartags": tr.eartags}, ""), 422, "out_of_range") // 3 ternak ke blok kapasitas 2
	if !strings.Contains(f["livestock_ids"], "tidak cukup: sisa 2 ekor") {
		t.Fatalf("kapasitas: %v", f)
	}
	y, m := aplToday().Year(), int(aplToday().Month())
	e.exec(`INSERT INTO accounting_periods (farm_id, year, month, status, closed_at) VALUES ($1, $2, $3, 'closed', now()) ON CONFLICT (farm_id, year, month) DO UPDATE SET status = 'closed'`, DevFarmID, y, m)
	gmErr(t, rcv(e.manager, map[string]any{"eartags": tr.eartags[:1]}, ""), 422, "period_closed")
	e.exec(`UPDATE accounting_periods SET status = 'open' WHERE farm_id = $1 AND year = $2 AND month = $3`, DevFarmID, y, m)
	if n := e.count(`SELECT count(*) FROM transfer_items WHERE transfer_id = $1 AND result = 'in_transit'`, tr.id); n != 3 {
		t.Fatalf("penolakan tidak boleh mengubah butir: %d", n)
	}

	// terima sebagian (huruf kecil + id sama → dedupe)
	body := map[string]any{"eartags": []string{strings.ToLower(tr.eartags[0]), tr.eartags[1]}, "livestock_ids": []string{tr.animals[0]}, "note": "Tiba sore"}
	d := gmData(t, rcv(e.manager, body, "gm-rcv-1"), 200)
	if d["status"] != "sent" || gmNum(d["received_count"]) != 2 || gmNum(d["remaining_count"]) != 1 || d["received_at"] != nil {
		t.Fatalf("penerimaan sebagian: %v", d)
	}
	if fmt.Sprint(d["allowed_actions"]) != "[receive]" {
		t.Fatalf("allowed_actions: %v", d["allowed_actions"])
	}
	for i := 0; i < 2; i++ {
		var blk string
		var cnt int
		e.scan(`SELECT block_id::text FROM livestock WHERE id = $1`, []any{tr.animals[i]}, &blk)
		e.scan(`SELECT count(*) FROM livestock_movements WHERE livestock_id = $1 AND transfer_id = $2 AND type = 'transfer_in'`, []any{tr.animals[i], tr.id}, &cnt)
		if blk != dst || cnt != 1 {
			t.Fatalf("ternak %d: blok %s, pergerakan %d", i, blk, cnt)
		}
	}
	var blk string
	e.scan(`SELECT block_id::text FROM livestock WHERE id = $1`, []any{tr.animals[2]}, &blk)
	if blk != tr.origBlocks[2] {
		t.Fatalf("ternak ketiga belum boleh pindah: %s", blk)
	}
	if r := rcv(e.manager, body, "gm-rcv-1"); r.Status != 200 || e.count(`SELECT count(*) FROM livestock_movements WHERE transfer_id = $1`, tr.id) != 2 { // replay
		t.Fatalf("replay: %d", r.Status)
	}
	f = gmErr(t, rcv(e.manager, map[string]any{"eartags": tr.eartags[:1]}, ""), 422, "validation_failed")
	if f["eartags.0"] != "Ternak "+tr.eartags[0]+" sudah diterima." {
		t.Fatalf("duplikat: %v", f)
	}
	gmErr(t, rcv(e.manager, map[string]any{"eartags": tr.eartags[2:]}, ""), 422, "out_of_range") // blok tujuan penuh 2/2
	e.exec(`UPDATE blocks SET capacity = 3 WHERE id = $1`, dst)
	d = gmData(t, rcv(e.abk, map[string]any{"livestock_ids": []string{tr.animals[2]}}, ""), 200) // ABK memegang transfer.receive
	if d["status"] != "received" || gmNum(d["remaining_count"]) != 0 || gmNum(d["received_count"]) != 3 || d["received_at"] == nil {
		t.Fatalf("penerimaan terakhir: %v", d)
	}
	if fmt.Sprint(d["allowed_actions"]) != "[]" { // ABK tak punya... lihat: ABK memegang transfer.manage → complete
		if fmt.Sprint(d["allowed_actions"]) != "[complete]" {
			t.Fatalf("allowed_actions setelah diterima: %v", d["allowed_actions"])
		}
	}
	r = rcv(e.manager, map[string]any{"eartags": tr.eartags[:1]}, "")
	gmErr(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "Mutasi ini tidak menunggu penerimaan." {
		t.Fatalf("pesan: %s", tmErrMsg(r))
	}
	gmErr(t, e.call("POST", path+"/complete", e.manager, map[string]any{"note": strings.Repeat("y", 501)}, ""), 422, "validation_failed")
	d = gmData(t, e.call("POST", path+"/complete", e.manager, map[string]any{"note": "Beres"}, ""), 200)
	if d["status"] != "completed" || len(d["allowed_actions"].([]any)) != 0 {
		t.Fatalf("selesai: %v", d)
	}
	r = e.call("POST", path+"/complete", e.manager, nil, "")
	gmErr(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "Mutasi sudah selesai." {
		t.Fatalf("pesan: %s", tmErrMsg(r))
	}
	if n := e.count(`SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action IN ('transfer.receive', 'transfer.complete')`, tr.id); n != 3 {
		t.Fatalf("audit: mau 3 entri, ada %d", n)
	}

	// mutasi langsung-tercatat: terima/selesai ditolak
	e.exec(`INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, dest_pen_id, dest_block_id, livestock_count, reason, pic_id, created_by)
		VALUES ($1, $2, 'MUTASI-GM-REC', 'animal', 'recorded', '2026-11-01', $3, $3, $4, 1, 'other', $5, $5)`, devUUID(96100), DevFarmID, pen, dst, "01930000-0000-7000-8000-0000000000a2")
	r = e.call("POST", "/v1/transfers/"+devUUID(96100)+"/complete", e.manager, nil, "")
	gmErr(t, r, 409, "state_conflict")
	if tmErrMsg(r) != "Mutasi ini sudah langsung tercatat." {
		t.Fatalf("pesan: %s", tmErrMsg(r))
	}
	gmErr(t, e.call("POST", "/v1/transfers/"+devUUID(96100)+"/receive", e.manager, map[string]any{"eartags": []string{"X"}}, ""), 409, "state_conflict")
	// lingkup farm → 404
	_, bblk := e.aplFarmBSetup()
	e.exec(`INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, dest_pen_id, dest_block_id, livestock_count, reason, pic_id, created_by)
		VALUES ($1, $2, 'MUTASI-GM-B', 'animal', 'sent', '2026-11-01', $3, $3, $4, 1, 'other', $5, $5)`, devUUID(96101), aplFarmB, devUUID(90001), bblk, "01930000-0000-7000-8000-0000000000a2")
	if r := e.call("POST", "/v1/transfers/"+devUUID(96101)+"/receive", e.manager, map[string]any{"eartags": []string{"X"}}, ""); r.Status != 404 {
		t.Fatalf("mutasi farm lain mau 404: %d", r.Status)
	}
	if r := e.call("POST", "/v1/transfers/not-a-uuid/receive", e.manager, map[string]any{"eartags": []string{"X"}}, ""); r.Status != 404 {
		t.Fatalf("id bukan UUID mau 404: %d", r.Status)
	}
}

// Penerimaan ke blok karantina membuka episode; tiga penerimaan paralel atas ternak yang sama → tepat satu sukses.
func TestGmMutasiKarantinaDanKonkurensi(t *testing.T) {
	e := gmNewEnv(t)
	pen := devUUID(103)
	krt := devUUID(97002)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, is_quarantine, capacity) VALUES ($1, $2, $3, 'GM-KRT', 'K3-GMK', true, 5)`, krt, DevFarmID, pen)
	tr := e.gmSent(2, 1, pen, krt, "quarantine")
	path := "/v1/transfers/" + tr.id + "/receive"

	var wg sync.WaitGroup
	var ok, other atomic.Int64
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := e.do("POST", path, e.manager, map[string]any{"eartags": tr.eartags}, map[string]string{"Idempotency-Key": fmt.Sprintf("gm-race-%d", i)})
			switch {
			case r.Status == 200:
				ok.Add(1)
			case r.Status == 409 || r.Status == 422:
				other.Add(1)
			default:
				t.Errorf("status tak terduga %d: %v", r.Status, r.Body)
			}
		}(i)
	}
	wg.Wait()
	if ok.Load() != 1 || other.Load() != 2 {
		t.Fatalf("mau tepat satu sukses: ok=%d lain=%d", ok.Load(), other.Load())
	}
	var blk string
	var quar bool
	e.scan(`SELECT block_id::text, is_quarantined FROM livestock WHERE id = $1`, []any{tr.animals[0]}, &blk, &quar)
	if blk != krt || !quar {
		t.Fatalf("ternak harus karantina di blok karantina: %s %v", blk, quar)
	}
	if n := e.count(`SELECT count(*) FROM quarantines WHERE livestock_id = $1 AND status = 'active' AND quarantine_block_id = $2`, tr.animals[0], krt); n != 1 {
		t.Fatalf("episode karantina aktif: %d", n)
	}
	if n := e.count(`SELECT count(*) FROM livestock_movements WHERE transfer_id = $1`, tr.id); n != 1 {
		t.Fatalf("satu pergerakan: %d", n)
	}
	var eff string
	var qc int
	e.scan(`SELECT quarantine_effect, quarantine_count FROM transfers WHERE id = $1`, []any{tr.id}, &eff, &qc)
	if eff != "started" || qc != 1 {
		t.Fatalf("efek karantina dokumen: %s %d", eff, qc)
	}
}

// GET /v1/transfers/{id} harus memuat received_count/remaining_count/received_at dan aksi `complete` setelah semua
// ternak diterima (07 §6.16). Dulu hanya respons POST receive yang memuatnya, sehingga web tak bisa menampilkan sisa.
func TestGmMutasiDetailMemuatPenerimaan(t *testing.T) {
	e := gmNewEnv(t)
	pen := devUUID(101)
	dst := devUUID(97002)
	e.exec(`INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, 'GM-Detail', 'K1-GMD', 5)`, dst, DevFarmID, pen)
	tr := e.gmSent(2, 3, pen, dst, "capacity")
	path := "/v1/transfers/" + tr.id
	detail := func() map[string]any { return gmData(t, e.call("GET", path, e.manager, nil, ""), 200) }
	actions := func(d map[string]any) map[string]bool {
		out := map[string]bool{}
		for _, a := range d["allowed_actions"].([]any) {
			out[a.(string)] = true
		}
		return out
	}

	// Belum ada yang diterima: 3 sisa, aksi receive saja.
	d := detail()
	if gmNum(d["received_count"]) != 0 || gmNum(d["remaining_count"]) != 3 || d["received_at"] != nil {
		t.Fatalf("awal: received=%v remaining=%v at=%v", d["received_count"], d["remaining_count"], d["received_at"])
	}
	if a := actions(d); !a["receive"] || a["complete"] {
		t.Fatalf("aksi awal: %v", d["allowed_actions"])
	}

	// Terima sebagian: 1 diterima, 2 sisa, masih bisa receive, belum complete.
	gmData(t, e.call("POST", path+"/receive", e.manager, map[string]any{"eartags": tr.eartags[:1]}, ""), 200)
	d = detail()
	if gmNum(d["received_count"]) != 1 || gmNum(d["remaining_count"]) != 2 {
		t.Fatalf("sebagian: received=%v remaining=%v", d["received_count"], d["remaining_count"])
	}
	if a := actions(d); !a["receive"] || a["complete"] {
		t.Fatalf("aksi sebagian: %v", d["allowed_actions"])
	}

	// Terima sisanya: status received, received_at terisi, aksi berganti ke complete.
	gmData(t, e.call("POST", path+"/receive", e.manager, map[string]any{"eartags": tr.eartags[1:]}, ""), 200)
	d = detail()
	if d["status"] != "received" || gmNum(d["received_count"]) != 3 || gmNum(d["remaining_count"]) != 0 || d["received_at"] == nil {
		t.Fatalf("selesai terima: status=%v received=%v remaining=%v at=%v", d["status"], d["received_count"], d["remaining_count"], d["received_at"])
	}
	if a := actions(d); a["receive"] || !a["complete"] {
		t.Fatalf("aksi setelah semua diterima: %v", d["allowed_actions"])
	}
	// Finance tanpa transfer.view bahkan tidak boleh membuka detailnya.
	if r := e.call("GET", path, e.finance, nil, ""); r.Status != 403 {
		t.Fatalf("finance mau 403 pada detail mutasi, dapat %d", r.Status)
	}
}
