package app

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestBackupMenu(t *testing.T) {
	t.Setenv("AFMS_BACKUP_DIR", t.TempDir())
	h := newHarness(t)
	sa := h.login("superadmin@afms.test")
	r := h.do("GET", "/v1/settings/backups", sa, nil, nil)
	want(t, r, 200, "")
	if d := atData(r); d["enabled"] != true || d["drive_enabled"] != false || d["schedule_time"] != "02:00" || d["last_success_at"] != nil || len(d["items"].([]any)) != 0 {
		t.Fatalf("%v", d)
	}
	r = h.post("/v1/settings/backups", sa, nil)
	want(t, r, 202, "")
	if d := atData(r); d["status"] != "queued" || d["trigger"] != "manual" || d["requested_by"].(map[string]any)["name"] == nil {
		t.Fatalf("%v", d)
	}
	want(t, h.post("/v1/settings/backups", sa, nil), 409, "state_conflict")
	if d := atData(h.do("GET", "/v1/settings/backups", sa, nil, nil)); d["is_running"] != true || len(d["items"].([]any)) != 1 {
		t.Fatalf("%v", d)
	}
	var n int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'backup.create'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit: %d %v", n, err)
	}
	// Peran tanpa system.backup, termasuk pemegang system.view, ditolak.
	_, viewer := h.makeUser("lihat_sistem", "system.view")
	for _, tok := range []string{viewer, h.login("manager@afms.test"), h.login("finance@afms.test"), h.login("abk@afms.test")} {
		want(t, h.do("GET", "/v1/settings/backups", tok, nil, nil), 403, "forbidden")
		want(t, h.post("/v1/settings/backups", tok, nil), 403, "forbidden")
	}
}

func TestBackupBelumDiaktifkan(t *testing.T) {
	t.Setenv("AFMS_BACKUP_DIR", "")
	h := newHarness(t)
	sa := h.login("superadmin@afms.test")
	if d := atData(h.do("GET", "/v1/settings/backups", sa, nil, nil)); d["enabled"] != false {
		t.Fatalf("%v", d)
	}
	r := h.post("/v1/settings/backups", sa, nil)
	want(t, r, 422, "out_of_range")
	if !strings.Contains(errMsg(r), "belum diaktifkan") {
		t.Fatal(errMsg(r))
	}
}

func TestBackupPasangDriveLewatWeb(t *testing.T) {
	t.Setenv("AFMS_BACKUP_DIR", t.TempDir())
	t.Setenv("AFMS_FILE_SIGNING_KEY", "kunci-uji")
	h := newHarness(t)
	sa := h.login("superadmin@afms.test")
	const path, url = "/v1/settings/backups/drive", "https://script.google.com/macros/s/AKfy_cb-1/exec"
	secret := strings.Repeat("a1", 32)
	put := func(tok, url, secret, pw string) resp {
		return h.do("PUT", path, tok, map[string]any{"url": url, "secret": secret, "current_password": pw}, nil)
	}
	for _, bad := range []string{"", "http://script.google.com/macros/s/x/exec", "https://script.google.com.jahat.id/macros/s/x/exec",
		"https://jahat.id/?https://script.google.com/macros/s/x/exec", "http://db:5432/exec", "https://script.google.com/macros/s/x/dev"} {
		if f := atFieldMsgs(put(sa, bad, "pendek", "")); len(f) != 3 {
			t.Errorf("%q: %v", bad, f)
		}
	}
	r := put(sa, url, secret, "salah-sekali")
	want(t, r, 422, "validation_failed")
	if atFieldMsgs(r)["current_password"] != "Password saat ini salah." {
		t.Fatalf("%v", r.Body)
	}
	if d := atData(h.do("GET", "/v1/settings/backups", sa, nil, nil)); d["drive_enabled"] != false || d["drive_source"] != nil {
		t.Fatalf("password salah tidak boleh menyimpan: %v", d)
	}
	_, viewer := h.makeUser("lihat_sistem", "system.view")
	want(t, put(viewer, url, secret, testPassword), 403, "forbidden")

	r = put(sa, url, secret, testPassword)
	want(t, r, 200, "")
	if d := atData(r); d["drive_enabled"] != true || d["drive_source"] != "app" || strings.Contains(fmt.Sprint(d), secret) || strings.Contains(fmt.Sprint(d), "AKfy") {
		t.Fatalf("%v", d)
	}
	var plain, audited int
	if err := h.app.DB.Pool().QueryRow(context.Background(), `SELECT (SELECT count(*) FROM backup_drive WHERE position($1::bytea in sealed_secret) > 0),
		(SELECT count(*) FROM audit_log WHERE action = 'backup.set_drive' AND changes IS NULL)`, []byte(secret)).Scan(&plain, &audited); err != nil || plain != 0 || audited != 1 {
		t.Fatalf("tersimpan polos %d, audit %d, %v", plain, audited, err)
	}
	// Tebak password dibatasi 5/menit.
	last := 0
	for range 5 {
		last = put(sa, url, secret, "salah-sekali").Status
	}
	if last != 429 {
		t.Errorf("batas percobaan: %d", last)
	}
}

func TestBackupDriveDariServerMengunci(t *testing.T) {
	t.Setenv("AFMS_BACKUP_DIR", t.TempDir())
	t.Setenv("AFMS_BACKUP_DRIVE_URL", "https://script.google.com/macros/s/x/exec")
	t.Setenv("AFMS_BACKUP_DRIVE_SECRET", "x")
	h := newHarness(t)
	sa := h.login("superadmin@afms.test")
	if d := atData(h.do("GET", "/v1/settings/backups", sa, nil, nil)); d["drive_source"] != "server" {
		t.Fatalf("%v", d)
	}
	want(t, h.do("PUT", "/v1/settings/backups/drive", sa, map[string]any{"url": "", "secret": "", "current_password": ""}, nil), 409, "state_conflict")
}
