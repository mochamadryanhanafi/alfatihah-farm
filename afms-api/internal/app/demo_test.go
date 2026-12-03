package app

import "testing"

// Pengenal tingkat-paket berawalan `demo`.

// Mode demo (docker-compose.demo.yml = AFMS_ENV=dev + AFMS_DEV_PASSWORD): keempat akun contoh bisa login dan
// daftar utama berisi data contoh. Ini yang dijanjikan panduan demo.
func TestDemoAkunContohDanDataTerisi(t *testing.T) {
	h := newHarness(t)
	for _, email := range []string{"superadmin@afms.test", "manager@afms.test", "abk@afms.test", "finance@afms.test"} {
		r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": email, "password": testPassword}, nil)
		if r.Status != 200 {
			t.Errorf("login %s: %d %v", email, r.Status, r.Body)
		}
	}

	tok := h.login("superadmin@afms.test")
	for _, path := range []string{"/v1/livestock?limit=5", "/v1/customers?limit=5", "/v1/pens?limit=5", "/v1/sales-orders?limit=5", "/v1/employees?limit=5"} {
		r := h.do("GET", path, tok, nil, nil)
		if r.Status != 200 {
			t.Errorf("GET %s: %d %v", path, r.Status, r.Body)
			continue
		}
		list, _ := r.Body["data"].([]any)
		if len(list) == 0 {
			t.Errorf("GET %s: data contoh kosong", path)
		}
	}
}
