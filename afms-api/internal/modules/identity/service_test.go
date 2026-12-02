package identity

import (
	"context"
	"testing"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

func newTestService(t *testing.T) (*Service, *time.Time) {
	t.Helper()
	hash, err := auth.HashPassword("kata-sandi-uji")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewMemory()
	repo.AddUser(&User{ID: "u1", Name: "Uji", Email: "uji@afms.test", PasswordHash: hash, Active: true,
		Memberships: []Membership{{FarmID: "f1", FarmName: "Farm", RoleCode: "finance", Permissions: []string{"finance.view"}}}})
	svc := NewService(repo)
	now := time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	return svc, &now
}

func code(err error) apperr.Code {
	if e, ok := err.(*apperr.Error); ok {
		return e.Code
	}
	return ""
}

// Dua permintaan paralel dengan refresh token yang sama (Worker web) tidak boleh mengeluarkan pengguna.
func TestRefreshDalamMasaToleransiTidakMencabutSesi(t *testing.T) {
	svc, now := newTestService(t)
	ctx := context.Background()
	_, tok, err := svc.Login(ctx, "uji@afms.test", "kata-sandi-uji", "203.0.113.1")
	if err != nil {
		t.Fatal(err)
	}
	r0 := tok.RefreshToken

	first, err := svc.Refresh(ctx, r0) // permintaan A
	if err != nil {
		t.Fatalf("refresh A: %v", err)
	}
	*now = now.Add(2 * time.Second)
	second, err := svc.Refresh(ctx, r0) // permintaan B, token sama, masih dalam toleransi
	if err != nil {
		t.Fatalf("refresh B dalam toleransi harus berhasil: %v", err)
	}
	// Kedua pasangan token yang diterbitkan harus tetap berlaku.
	if _, err := svc.Authenticate(ctx, second.AccessToken, "f1"); err != nil {
		t.Fatalf("access token B: %v", err)
	}
	*now = now.Add(2 * time.Second)
	if _, err := svc.Refresh(ctx, first.RefreshToken); err != nil {
		t.Fatalf("refresh token A (baru dirotasi) masih harus diterima: %v", err)
	}
}

func TestRefreshLewatToleransiMencabutSemuaSesi(t *testing.T) {
	svc, now := newTestService(t)
	ctx := context.Background()
	_, tok, _ := svc.Login(ctx, "uji@afms.test", "kata-sandi-uji", "203.0.113.1")
	r0 := tok.RefreshToken
	cur, err := svc.Refresh(ctx, r0)
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(RefreshGrace + time.Second)
	if _, err := svc.Refresh(ctx, r0); code(err) != apperr.CodeUnauthenticated {
		t.Fatalf("pemakaian ulang di luar toleransi mau unauthenticated, dapat %v", err)
	}
	if _, err := svc.Authenticate(ctx, cur.AccessToken, "f1"); code(err) != apperr.CodeUnauthenticated {
		t.Fatalf("sesi seharusnya tercabut, dapat %v", err)
	}
}
