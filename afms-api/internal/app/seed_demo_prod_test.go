package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

// Pengenal tingkat-paket berawalan `sdp`.

// Data contoh dimuat ke produksi yang sudah berisi: farm asli tidak tersentuh, izin peran yang ada tidak ditimpa,
// akun contoh tidak bisa login, pengguna nyata mendapat akses ke Farm Contoh, dan idempoten.
func TestSdpContohKeProduksiBerisi(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	a, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Bootstrap(ctx, d, bootInput()); err != nil {
		t.Fatal(err)
	}
	// Admin menyesuaikan izin peran farm_manager sendiri (peran dibuat lebih dulu lewat bootstrap peran).
	in := bootInput()
	in.Accounts = []RoleAccount{{RoleCode: "farm_manager", Email: "mgr@example.org"}}
	if _, err := Bootstrap(ctx, d, in); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Pool().Exec(ctx, `DELETE FROM role_permissions WHERE role_id = (SELECT id FROM roles WHERE code='farm_manager') AND permission = 'payroll.view'`); err != nil {
		t.Fatal(err)
	}
	var realFarm string
	if err := d.Pool().QueryRow(ctx, `SELECT id FROM farms WHERE id <> $1`, DevFarmID).Scan(&realFarm); err != nil {
		t.Fatal(err)
	}
	count := func(sql string, args ...any) int {
		var n int
		if err := d.Pool().QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count(`SELECT count(*) FROM livestock WHERE farm_id = $1`, realFarm)

	res, err := SeedDemoIntoExisting(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if !res.FarmCreated || res.RealUsersSeen != 2 || res.GrantedUsers != 2 {
		t.Fatalf("hasil tak terduga: %+v", res)
	}
	if n := count(`SELECT count(*) FROM livestock WHERE farm_id = $1`, DevFarmID); n == 0 {
		t.Fatal("data contoh ternak kosong")
	}
	if count(`SELECT count(*) FROM livestock WHERE farm_id = $1`, realFarm) != before {
		t.Fatal("farm asli tidak boleh tersentuh")
	}
	if count(`SELECT count(*) FROM farms`) != 2 {
		t.Fatal("harus tepat 2 farm: asli + Farm Contoh")
	}
	// Izin yang sudah disesuaikan admin tidak ditimpa SeedDemo.
	if count(`SELECT count(*) FROM role_permissions WHERE role_id = (SELECT id FROM roles WHERE code='farm_manager') AND permission = 'payroll.view'`) != 0 {
		t.Fatal("izin peran yang ada tidak boleh ditimpa")
	}
	// Pemilik data contoh nonaktif: tidak bisa login dengan kata sandi apa pun.
	if count(`SELECT count(*) FROM users WHERE lower(email) LIKE '%@afms.test' AND is_active`) != 0 {
		t.Fatal("akun contoh tidak boleh aktif di produksi")
	}
	h := &harness{t: t, app: a}
	if r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": "superadmin@afms.test", "password": "kata-sandi-panjang-1"}, nil); r.Status == 200 {
		t.Fatal("akun contoh tidak boleh bisa login")
	}
	// Admin nyata melihat Farm Contoh di /v1/me dan datanya terisi.
	lg := h.do("POST", "/v1/auth/login", "", map[string]any{"email": "admin@example.org", "password": "kata-sandi-panjang-1"}, nil)
	if lg.Status != 200 {
		t.Fatalf("login admin nyata gagal: %d %v", lg.Status, lg.Body)
	}
	tok := lg.Body["data"].(map[string]any)["access_token"].(string)
	r := h.do("GET", "/v1/me", tok, nil, nil)
	farms, _ := r.Body["data"].(map[string]any)["farms"].([]any)
	if r.Status != 200 || len(farms) != 2 {
		t.Fatalf("admin harus punya 2 farm: %d %v", r.Status, r.Body)
	}
	lr := h.do("GET", "/v1/livestock?limit=5", tok, nil, map[string]string{"X-Farm-Id": DevFarmID})
	if list, _ := lr.Body["data"].([]any); lr.Status != 200 || len(list) == 0 {
		t.Fatalf("data Farm Contoh kosong: %d %v", lr.Status, lr.Body)
	}

	// Idempoten.
	res2, err := SeedDemoIntoExisting(ctx, d)
	if err != nil || res2.FarmCreated || res2.GrantedUsers != 0 {
		t.Fatalf("ulang harus tanpa perubahan: %v %+v", err, res2)
	}
}
