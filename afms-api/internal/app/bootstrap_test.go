package app

import (
	"context"
	"strings"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

// Pengenal tingkat-paket berawalan `boot`.

func bootInput() BootstrapInput {
	return BootstrapInput{FarmName: "Alfatihah Farm Boyolali", AdminName: "Admin Utama", Email: "admin@example.org", Password: "kata-sandi-panjang-1"}
}

func TestBootValidasi(t *testing.T) {
	in := BootstrapInput{Email: "bukan-email", Password: "pendek"}
	err := in.Validate()
	if err == nil {
		t.Fatal("isian kosong/tidak valid harus ditolak")
	}
	for _, want := range []string{"nama farm", "nama admin", "email", "minimal 12"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("galat harus menyebut %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "pendek") {
		t.Errorf("kata sandi tidak boleh muncul di pesan galat: %v", err)
	}
	if err := bootInput().Validate(); err != nil {
		t.Errorf("isian sah ditolak: %v", err)
	}
}

func TestBootParseAkunPeran(t *testing.T) {
	got, err := ParseRoleAccounts(" farm_manager=m@x.id , abk=a@x.id,finance=f@x.id ")
	if err != nil || len(got) != 3 || got[1].RoleCode != "abk" || got[1].Email != "a@x.id" {
		t.Fatalf("parse sah gagal: %v %+v", err, got)
	}
	if got, err := ParseRoleAccounts(""); err != nil || len(got) != 0 {
		t.Fatalf("kosong harus sah tanpa akun: %v %+v", err, got)
	}
	for _, bad := range []string{"manager", "farm_manager=", "=a@x.id", "auditor=a@x.id", "super_admin=a@x.id", "abk=bukan-email", "abk=a@x.id,finance=a@x.id", "abk=a@x.id,abk=b@x.id"} {
		if _, err := ParseRoleAccounts(bad); err == nil {
			t.Errorf("%q harus ditolak", bad)
		}
	}
	pw, err := randomPassword()
	if err != nil || len(pw) != 20 {
		t.Fatalf("kata sandi acak: %q %v", pw, err)
	}
	if pw2, _ := randomPassword(); pw2 == pw {
		t.Error("dua kata sandi acak tidak boleh sama")
	}
}

func TestBootAkunPerPeran(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	a, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, "")
	if err != nil {
		t.Fatal(err)
	}
	in := bootInput()
	in.Accounts, _ = ParseRoleAccounts("farm_manager=manager@example.org,abk=abk@example.org,finance=finance@example.org")
	res, err := Bootstrap(ctx, d, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NewAccounts) != 3 {
		t.Fatalf("mau 3 akun baru, dapat %+v", res.NewAccounts)
	}

	h := &harness{t: t, app: a}
	var farmID string
	_ = d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&farmID)
	for _, na := range res.NewAccounts {
		if len(na.Password) != 20 {
			t.Errorf("%s: kata sandi acak tidak terbentuk", na.RoleCode)
		}
		r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": na.Email, "password": na.Password}, nil)
		if r.Status != 200 {
			t.Errorf("login %s gagal: %d %v", na.Email, r.Status, r.Body)
			continue
		}
		user, _ := r.Body["data"].(map[string]any)["user"].(map[string]any)
		farms, _ := user["farms"].([]any)
		if len(farms) != 1 {
			t.Errorf("%s: mau tepat 1 farm, dapat %d", na.Email, len(farms))
			continue
		}
		f, _ := farms[0].(map[string]any)
		if f["role_code"] != na.RoleCode {
			t.Errorf("%s: role_code %v, mau %s", na.Email, f["role_code"], na.RoleCode)
		}
		perms, _ := f["permissions"].([]any)
		if len(perms) == 0 {
			t.Errorf("%s: izin kosong", na.Email)
		}
		// ABK tidak boleh memegang izin keuangan.
		if na.RoleCode == "abk" {
			for _, p := range perms {
				if s, _ := p.(string); strings.HasPrefix(s, "finance") || strings.HasPrefix(s, "payroll") || s == "*" {
					t.Errorf("ABK tidak boleh punya izin %q", s)
				}
			}
		}
	}

	// Admin mengubah izin peran lewat web; bootstrap ulang TIDAK boleh menimpanya, dan tidak membuat akun/kata sandi baru.
	if _, err := d.Pool().Exec(ctx, `DELETE FROM role_permissions WHERE role_id = (SELECT id FROM roles WHERE code = 'finance')`); err != nil {
		t.Fatal(err)
	}
	res2, err := Bootstrap(ctx, d, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.NewAccounts) != 0 || res2.RoleCreated {
		t.Fatalf("bootstrap ulang tidak boleh membuat apa pun: %+v", res2)
	}
	var n int
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM role_permissions WHERE role_id = (SELECT id FROM roles WHERE code = 'finance')`).Scan(&n)
	if n != 0 {
		t.Errorf("izin peran yang diubah admin ditimpa bootstrap ulang (%d izin)", n)
	}
	var users, members int
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users)
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM farm_members`).Scan(&members)
	if users != 4 || members != 4 {
		t.Errorf("pengguna=%d anggota=%d, mau 4 dan 4", users, members)
	}
	// Kata sandi akun peran tetap yang pertama.
	first := res.NewAccounts[0]
	if r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": first.Email, "password": first.Password}, nil); r.Status != 200 {
		t.Errorf("kata sandi pertama harus tetap berlaku setelah bootstrap ulang: %d", r.Status)
	}
}

func TestBootInstalasiKosongLaluLogin(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	// Env produksi: tanpa seed contoh; migrasi diterapkan.
	a, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, "")
	if err != nil {
		t.Fatal(err)
	}
	var users int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users); err != nil || users != 0 {
		t.Fatalf("produksi kosong tidak boleh punya akun contoh: %d %v", users, err)
	}

	res, err := Bootstrap(ctx, d, bootInput())
	if err != nil {
		t.Fatal(err)
	}
	if !res.FarmCreated || !res.RoleCreated || !res.AdminCreated {
		t.Fatalf("bootstrap pertama harus membuat semuanya: %+v", res)
	}

	// Idempoten: kedua kali tidak membuat apa pun dan tidak menimpa kata sandi.
	in2 := bootInput()
	in2.Password = "kata-sandi-lain-123"
	res2, err := Bootstrap(ctx, d, in2)
	if err != nil {
		t.Fatal(err)
	}
	if res2.FarmCreated || res2.RoleCreated || res2.AdminCreated {
		t.Fatalf("bootstrap ulang tidak boleh membuat ulang: %+v", res2)
	}
	var farms, members int
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM farms`).Scan(&farms)
	_ = d.Pool().QueryRow(ctx, `SELECT count(*) FROM farm_members`).Scan(&members)
	if farms != 1 || members != 1 {
		t.Fatalf("farm=%d anggota=%d, mau 1 dan 1", farms, members)
	}

	// Login lewat HTTP dengan kata sandi PERTAMA; kata sandi kedua tidak berlaku.
	h := &harness{t: t, app: a}
	if r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": "admin@example.org", "password": "kata-sandi-lain-123"}, nil); r.Status == 200 {
		t.Fatal("kata sandi kedua tidak boleh menimpa yang pertama")
	}
	r := h.do("POST", "/v1/auth/login", "", map[string]any{"email": "admin@example.org", "password": "kata-sandi-panjang-1"}, nil)
	if r.Status != 200 {
		t.Fatalf("login admin pertama gagal: %d %v", r.Status, r.Body)
	}
	data, _ := r.Body["data"].(map[string]any)
	token, _ := data["access_token"].(string)
	if token == "" {
		t.Fatalf("tidak ada access_token: %v", r.Body)
	}
	var farmID string
	_ = d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&farmID)
	me := h.do("GET", "/v1/farms", token, nil, nil)
	if me.Status != 200 {
		t.Fatalf("GET /v1/farms: %d %v", me.Status, me.Body)
	}
	if farmID == "" {
		t.Fatal("farm tidak terbuat")
	}
}
