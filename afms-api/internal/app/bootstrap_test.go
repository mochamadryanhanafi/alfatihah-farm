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
