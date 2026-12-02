package httpx

import "testing"

func TestFarmScopedBatasSegmen(t *testing.T) {
	cases := []struct {
		path string
		perm string
		want bool
	}{
		// Tanpa lingkup farm
		{"/v1/auth/login", "login", false},
		{"/v1/auth/refresh", "refresh", false},
		{"/v1/me", "—", false},
		{"/v1/me/password", "—", false},
		{"/v1/farms", "—", false},
		{"/v1/meta", "publik", false},
		{"/v1/health", "publik", false},
		// Berlingkup farm walau awalan teksnya mirip (regresi: dulu salah dianggap tanpa farm → 403 semua peran)
		{"/v1/health-records", "health.view", true},
		{"/v1/health-records/{id}", "health.view", true},
		{"/v1/menu", "—", true},
		{"/v1/metadata-x", "x.view", true},
		{"/v1/farms-extra", "x.view", true},
		{"/v1/expenses", "finance.view", true},
	}
	for _, c := range cases {
		rt := Route{Method: "GET", Path: c.path, Permission: c.perm}
		if c.perm == "publik" {
			rt.Permission = PermPublic
		}
		if c.perm == "—" {
			rt.Permission = PermAuthOnly
		}
		if got := rt.FarmScoped(); got != c.want {
			t.Errorf("%s: FarmScoped = %v, mau %v", c.path, got, c.want)
		}
	}
}
