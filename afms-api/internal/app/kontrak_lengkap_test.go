package app

import (
	"testing"
)

// Uji agen "kontrak-lengkap": melengkapi respons BACA (field + allowed_actions) sesuai kontrak 05/06/07.

func klHas(v any, want string) bool {
	arr, _ := v.([]any)
	for _, x := range arr {
		if x == want {
			return true
		}
	}
	return false
}

// Gaji: field kontrak 07 §7, filter status=cancelled, allowed_actions edit/cancel.
func TestKlGajiBacaLengkap(t *testing.T) {
	e := gmNewEnv(t)
	d := gmData(t, e.call("POST", "/v1/payrolls", e.finance, map[string]any{"mode": "single", "employee_id": gmEmp(5002),
		"period_from": "2026-08-01", "period_to": "2026-08-31", "note": "Slip uji"}, ""), 201)
	pid := d["created"].([]any)[0].(map[string]any)["id"].(string)

	// detail (finance = payroll.* ⇒ manage + void)
	det := gmData(t, e.do("GET", "/v1/payrolls/"+pid, e.finance, nil, nil), 200)
	if det["number"] == nil || det["period_from"] != "2026-08-01" || det["period_to"] != "2026-08-31" || det["note"] != "Slip uji" ||
		det["cancelled_at"] != nil || det["cancel_reason"] != nil {
		t.Fatalf("detail draft: %v", det)
	}
	if !klHas(det["allowed_actions"], "edit") || !klHas(det["allowed_actions"], "cancel") || !klHas(det["allowed_actions"], "approve") {
		t.Fatalf("aksi draft finance: %v", det["allowed_actions"])
	}
	// manager = payroll.view saja: tanpa edit/cancel/approve
	det = gmData(t, e.do("GET", "/v1/payrolls/"+pid, e.manager, nil, nil), 200)
	for _, a := range []string{"edit", "cancel", "approve", "pay"} {
		if klHas(det["allowed_actions"], a) {
			t.Fatalf("manager tidak boleh punya aksi %s: %v", a, det["allowed_actions"])
		}
	}
	// ABK tidak boleh melihat gaji sama sekali
	if r := e.do("GET", "/v1/payrolls/"+pid, e.abk, nil, nil); r.Status != 403 {
		t.Fatalf("ABK mau 403: %d", r.Status)
	}

	// daftar memuat field yang sama + approved/paid punya cancel tanpa edit
	gmData(t, e.call("POST", "/v1/payrolls/"+pid+"/approve", e.finance, map[string]any{"version": 1}, ""), 200)
	det = gmData(t, e.do("GET", "/v1/payrolls/"+pid, e.finance, nil, nil), 200)
	if klHas(det["allowed_actions"], "edit") || !klHas(det["allowed_actions"], "cancel") || !klHas(det["allowed_actions"], "pay") {
		t.Fatalf("aksi approved: %v", det["allowed_actions"])
	}
	r := e.do("GET", "/v1/payrolls?employee_id="+gmEmp(5002), e.finance, nil, nil)
	if r.Status != 200 {
		t.Fatalf("daftar: %d %v", r.Status, r.Body)
	}
	found := false
	for _, x := range r.Body["data"].([]any) {
		m := x.(map[string]any)
		if m["id"] == pid {
			found = true
			if m["number"] != det["number"] || m["period_from"] != "2026-08-01" || m["period_to"] != "2026-08-31" || m["note"] != "Slip uji" || !klHas(m["allowed_actions"], "cancel") {
				t.Fatalf("butir daftar: %v", m)
			}
		}
	}
	if !found {
		t.Fatal("slip tidak ada di daftar")
	}

	// batal → filter status=cancelled
	gmData(t, e.call("POST", "/v1/payrolls/"+pid+"/cancel", e.finance, map[string]any{"version": 2, "reason": "Salah periode"}, ""), 200)
	r = e.do("GET", "/v1/payrolls?employee_id="+gmEmp(5002)+"&status=cancelled", e.finance, nil, nil)
	if r.Status != 200 {
		t.Fatalf("status=cancelled: %d %v", r.Status, r.Body)
	}
	items := r.Body["data"].([]any)
	if len(items) != 1 {
		t.Fatalf("mau 1 slip batal: %v", items)
	}
	m := items[0].(map[string]any)
	if m["status"] != "cancelled" || m["cancelled_at"] == nil || m["cancel_reason"] != "Salah periode" || len(m["allowed_actions"].([]any)) != 0 {
		t.Fatalf("butir batal: %v", m)
	}
	if r := e.do("GET", "/v1/payrolls?status=aneh", e.finance, nil, nil); r.Status != 400 {
		t.Fatalf("status aneh mau 400: %d", r.Status)
	}
}

// Detail ABK: invite (belum punya akun) + edit_salary (payroll.manage).
func TestKlAbkAksi(t *testing.T) {
	e := gmNewEnv(t)
	// 5002 (Eko) belum punya akun login di seed uji? Dipastikan lewat HasLogin pada respons.
	get := func(tok string) map[string]any {
		return gmData(t, e.do("GET", "/v1/employees/"+gmEmp(5002), tok, nil, nil), 200)
	}
	d := get(e.admin)
	hasLogin, _ := d["has_login_account"].(bool)
	if hasLogin == klHas(d["allowed_actions"], "invite") {
		t.Fatalf("invite harus ⇔ !has_login_account: %v %v", d["has_login_account"], d["allowed_actions"])
	}
	if !klHas(d["allowed_actions"], "edit_salary") {
		t.Fatalf("superadmin harus punya edit_salary: %v", d["allowed_actions"])
	}
	// finance: payroll.manage tapi tanpa employee.manage/user.manage
	d = get(e.finance)
	if klHas(d["allowed_actions"], "invite") || !klHas(d["allowed_actions"], "edit_salary") {
		t.Fatalf("finance: %v", d["allowed_actions"])
	}
	// manager: employee.manage tanpa user.manage / payroll.manage
	d = get(e.manager)
	if klHas(d["allowed_actions"], "invite") || klHas(d["allowed_actions"], "edit_salary") {
		t.Fatalf("manager: %v", d["allowed_actions"])
	}
	// setelah diundang, invite hilang
	if !hasLogin {
		gmData(t, e.call("POST", "/v1/employees/"+gmEmp(5002)+"/invitation", e.admin, map[string]any{"email": "kl.eko@afms.test"}, ""), 201)
		if d := get(e.admin); klHas(d["allowed_actions"], "invite") {
			t.Fatalf("invite harus hilang setelah punya akun: %v", d["allowed_actions"])
		}
	}
}
