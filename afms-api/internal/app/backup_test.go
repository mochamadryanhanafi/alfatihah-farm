package app

import (
	"context"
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
