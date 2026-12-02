package admincore

import (
	"strings"
	"testing"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/rbac"
)

func TestCovers(t *testing.T) {
	cases := []struct {
		held []string
		perm string
		want bool
	}{
		{[]string{"*"}, "*", true},
		{[]string{"*"}, "finance.*", true},
		{[]string{"finance.*"}, "finance.*", true},
		{[]string{"finance.*"}, "finance.view", true},
		{[]string{"finance.view"}, "finance.*", false}, // izin tunggal tidak cukup memberi wildcard-nya
		{[]string{"finance.view"}, "finance.view", true},
		{[]string{"finance.view"}, "finance.manage", false},
		{[]string{"finance.*"}, "*", false},
		{nil, "dashboard.view", false},
	}
	for _, c := range cases {
		if got := covers(rbac.NewSet(c.held...), c.perm); got != c.want {
			t.Errorf("covers(%v, %q) = %v, mau %v", c.held, c.perm, got, c.want)
		}
	}
}

func TestKatalog(t *testing.T) {
	if len(catalog) != 41 {
		t.Fatalf("mau 41 modul, dapat %d", len(catalog))
	}
	for _, p := range []string{"*", "livestock.*", "livestock.view", "period.approve", "api_token.manage", "export.run", "label.print", "farm.admin"} {
		if !validPermission(p) {
			t.Errorf("%q harus sah", p)
		}
	}
	for _, p := range []string{"", "x.*", "livestock.fly", "livestock", "*.view"} {
		if validPermission(p) {
			t.Errorf("%q tidak boleh sah", p)
		}
	}
	// Semua izin pada tabel §3 doc 07 ada di katalog.
	for _, p := range strings.Fields(`settings.view settings.manage system.view api_token.manage user.view user.manage role.view role.manage audit.view
		period.view period.manage period.adjust period.approve trace.view import.manage export.run label.print sales.void invoice.manage invoice.void
		payment.void shipment.void finance.void payroll.void partner.manage settlement.view settlement.manage farm.admin
		dashboard.view scan.use report.view master.view master.manage livestock.manage transfer.manage transfer.receive sales.view sales.manage
		customer.manage employee.manage payroll.manage partner.view`) {
		if !validPermission(p) {
			t.Errorf("izin %q belum ada di katalog", p)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	d := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	simple := defaultNumbering()
	if got := FormatNumber(simple, DocInvoice, d, 1); got != "INV-2026-10-0001" {
		t.Errorf("sederhana: %s", got)
	}
	fc := "SI/AFB"
	formal := NumberingSettings{Style: StyleFormal, FormalFixedCode: &fc, Prefixes: NumberingPrefixes{Invoice: "IJ"}}
	if got := FormatNumber(formal, DocInvoice, d, 22); got != "IJ-0022/SI/AFB/X/2026" {
		t.Errorf("formal: %s", got)
	}
}

func TestApplyNumbering(t *testing.T) {
	cur := defaultNumbering()
	_, err := applyNumbering(cur, NumberingPatch{Prefixes: &PrefixesPatch{Invoice: Opt[string]{Set: true, Value: "so"}}})
	ae := err.(*apperr.Error)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "prefixes.invoice" || ae.Fields[0].Code != "duplicate" {
		t.Fatalf("awalan kembar: %+v", ae.Fields)
	}
	out, err := applyNumbering(cur, NumberingPatch{Prefixes: &PrefixesPatch{Invoice: Opt[string]{Set: true, Value: " ij "}}})
	if err != nil || out.Prefixes.Invoice != "IJ" || out.Prefixes.SalesOrder != "SO" {
		t.Fatalf("huruf besar + trim: %+v %v", out, err)
	}
	_, err = applyNumbering(cur, NumberingPatch{Prefixes: &PrefixesPatch{Receipt: Opt[string]{Set: true, Value: "ABCDEFGHIJK"}}})
	if err == nil || err.(*apperr.Error).Fields[0].Code != "invalid" {
		t.Fatalf("awalan terlalu panjang: %v", err)
	}
}

func TestSlugCodeDanMask(t *testing.T) {
	for in, want := range map[string]string{"Supervisor Gudang": "supervisor_gudang", "  A--B  ": "a_b", "Tim #1": "tim_1", "!!!": ""} {
		if got := slugCode(in); got != want {
			t.Errorf("slugCode(%q) = %q, mau %q", in, got, want)
		}
	}
	if got := maskEmail("budi@example.com"); got != "b***@example.com" {
		t.Errorf("maskEmail: %s", got)
	}
	if !phoneValid("0812-3456-7890") || phoneValid("12") || phoneValid("08123abc4567") {
		t.Error("phoneValid")
	}
}

func TestParseChanges(t *testing.T) {
	raw := []byte(`{"_label":"INV-1","_reason":"salah","total_amount":{"old":1,"new":2},"due_date":{"old":"a","new":"b"},"token":{"old":"x","new":"y"},"plain":5}`)
	ch, label, reason := parseChanges(raw, false)
	if *label != "INV-1" || *reason != "salah" || len(ch) != 4 {
		t.Fatalf("meta/jumlah: %v %v %d", label, reason, len(ch))
	}
	by := map[string]Change{}
	for _, c := range ch {
		by[c.Field] = c
	}
	if !by["total_amount"].IsRedacted || by["token"].New != "***" || by["due_date"].Old != "a" || by["plain"].New.(float64) != 5 {
		t.Fatalf("perubahan: %+v", by)
	}
	ch, _, _ = parseChanges(raw, true)
	for _, c := range ch {
		if c.Field == "total_amount" && (c.IsRedacted || c.New.(float64) != 2) {
			t.Fatalf("finance.view melihat nilai: %+v", c)
		}
	}
}

func TestModuleDanAksi(t *testing.T) {
	for in, want := range map[string]string{"expense.create": "finance", "sales_order.void": "sales", "settings.update": "settings", "role.delete": "role"} {
		if got := moduleOf(in, ""); got != want {
			t.Errorf("moduleOf(%q) = %q, mau %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"expense.create": "create", "x.y.void": "void", "settings.update": "update", "api_token.other": "other", "user.accept_invitation": "other"} {
		if got := actionOf(in); got != want {
			t.Errorf("actionOf(%q) = %q, mau %q", in, got, want)
		}
	}
	if p := prefixesOfModule("sales"); len(p) < 3 || p[0] != "customer" && p[0] != "delivery_note" && p[0] != "invoice" && p[0] != "payment" && p[0] != "receipt" && p[0] != "sales" && p[0] != "sales_order" && p[0] != "shipment" && p[0] != "weigh_note" {
		t.Errorf("prefixesOfModule: %v", p)
	}
}

func TestRateLimiter(t *testing.T) {
	now := time.Now()
	l := newRateLimiter(func() time.Time { return now })
	for i := 0; i < 3; i++ {
		if w := l.hit("k", 3); w != 0 {
			t.Fatalf("percobaan %d ditolak", i)
		}
	}
	if w := l.hit("k", 3); w <= 0 {
		t.Fatal("percobaan ke-4 harus ditolak")
	}
	if w := l.hit("lain", 3); w != 0 {
		t.Fatal("kunci lain independen")
	}
	now = now.Add(61 * time.Second)
	if w := l.hit("k", 3); w != 0 {
		t.Fatal("jendela harus bergeser")
	}
}

func TestDiffFlat(t *testing.T) {
	type a struct {
		X string `json:"x"`
		Y struct {
			Z int `json:"z"`
		} `json:"y"`
	}
	o, n := a{X: "1"}, a{X: "1"}
	n.Y.Z = 5
	d := diffFlat(o, n)
	if len(d) != 1 || d["y.z"].(map[string]any)["new"].(float64) != 5 {
		t.Fatalf("diff: %v", d)
	}
}
