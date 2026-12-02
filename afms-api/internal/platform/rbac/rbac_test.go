package rbac

import "testing"

func TestCan(t *testing.T) {
	abk := NewSet("livestock.view", "weighing.*", "task.view", "task.manage")
	cases := []struct {
		set  Set
		perm string
		want bool
	}{
		{abk, "livestock.view", true},
		{abk, "livestock.manage", false},
		{abk, "weighing.manage", true}, // wildcard domain
		{abk, "weighing.view", true},
		{abk, "finance.view", false}, // ABK tidak pernah melihat rupiah
		{abk, "weighingx.view", false},
		{NewSet("*"), "payroll.manage", true},
		{NewSet(), "livestock.view", false},
		{NewSet("sales.*"), "sales", false},
	}
	for _, c := range cases {
		if got := c.set.Can(c.perm); got != c.want {
			t.Errorf("Can(%q) = %v, mau %v", c.perm, got, c.want)
		}
	}
}

func TestCanAny(t *testing.T) {
	s := NewSet("payroll.view")
	if !s.CanAny("finance.view", "payroll.view") {
		t.Fatal("CanAny seharusnya true")
	}
	if s.CanAny("finance.view", "payroll.manage") {
		t.Fatal("CanAny seharusnya false")
	}
}
