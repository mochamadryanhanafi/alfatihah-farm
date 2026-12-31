package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"afms-api/internal/modules/email"
	"afms-api/internal/testsmtp"
)

// emailHarness: aplikasi dengan server email tiruan; belum ada pengaturan tersimpan.
func emailHarness(t *testing.T) (*harness, *testsmtp.Server) {
	t.Helper()
	t.Setenv("AFMS_FILE_SIGNING_KEY", "kunci-uji")
	t.Setenv("AFMS_WEB_BASE_URL", "https://afms.uji.test")
	s := testsmtp.New(t)
	emailTransport = email.Transport{Dial: s.Dial, Roots: s.Roots}
	t.Cleanup(func() { emailTransport = email.Transport{} })
	return newHarness(t), s
}

func emailBody(over map[string]any) map[string]any {
	b := map[string]any{"host": testsmtp.Host, "port": 587, "username": testsmtp.Username, "password": testsmtp.Password,
		"sender_email": testsmtp.Username, "sender_name": "Alfatihah Farm", "current_password": testPassword}
	for k, v := range over {
		b[k] = v
	}
	return b
}

const emailPath = "/v1/settings/email"

// activateEmail menyimpan pengaturan dan mengesahkannya dengan email percobaan.
func (h *harness) activateEmail(sa string) {
	h.t.Helper()
	want(h.t, h.do("PUT", emailPath, sa, emailBody(nil), nil), 200, "")
	want(h.t, h.post(emailPath+"/test", sa, map[string]any{}), 200, "")
}

func (h *harness) policy(sa string, body map[string]any) resp {
	h.t.Helper()
	body["current_password"] = testPassword
	return h.do("PATCH", emailPath, sa, body, nil)
}

func TestEmailPengaturan(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	d := atData(h.do("GET", emailPath, sa, nil, nil))
	if d["configured"] != false || d["active"] != false || d["host"] != nil || d["link_ready"] != true {
		t.Fatalf("%v", d)
	}
	want(t, h.post(emailPath+"/test", sa, map[string]any{}), 409, "state_conflict")
	want(t, h.policy(sa, map[string]any{"require_first_login": true}), 409, "state_conflict")

	bad := h.do("PUT", emailPath, sa, map[string]any{"host": "db", "port": 25, "sender_email": "x"}, nil)
	if f := atFieldMsgs(bad); len(f) != 7 {
		t.Fatalf("%v", f)
	}
	want(t, h.do("PUT", emailPath, sa, emailBody(map[string]any{"current_password": "salah-sekali"}), nil), 422, "validation_failed")

	want(t, h.do("PUT", emailPath, sa, emailBody(map[string]any{"password": "salah"}), nil), 200, "")
	r := h.post(emailPath+"/test", sa, map[string]any{})
	want(t, r, 422, "email_failed")
	d = atData(h.do("GET", emailPath, sa, nil, nil))
	if d["active"] != false || d["last_error"] != errMsg(r) {
		t.Fatalf("sebab gagal harus tersimpan: %v", d)
	}
	h.activateEmail(sa)
	r = h.do("GET", emailPath, sa, nil, nil)
	d = atData(r)
	if d["active"] != true || d["last_error"] != nil || d["password_set"] != true || strings.Contains(fmt.Sprint(r.Body), testsmtp.Password) {
		t.Fatalf("%v", d)
	}
	if m, ok := s.Last("superadmin@afms.test"); !ok || m.Subject != "Email percobaan AFMS" {
		t.Fatalf("%+v", s.Mails())
	}
	ctx := context.Background()
	var plain, audited int
	if err := h.app.DB.Pool().QueryRow(ctx, `SELECT (SELECT count(*) FROM email_settings WHERE position($1::bytea in sealed_password) > 0),
		(SELECT count(*) FROM audit_log WHERE action = 'email.update' AND changes IS NULL)`, []byte(testsmtp.Password)).Scan(&plain, &audited); err != nil || plain != 0 || audited != 2 {
		t.Fatalf("polos %d, audit %d, %v", plain, audited, err)
	}
	want(t, h.policy(sa, map[string]any{"require_first_login": true, "require_change_code": true}), 200, "")
}

func TestEmailGantiServerPerluPasswordLagi(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	h.activateEmail(sa)
	// Nama pengirim boleh diubah tanpa mengetik ulang password; email perlu dicoba lagi.
	r := h.do("PUT", emailPath, sa, emailBody(map[string]any{"password": "", "sender_name": "Farm"}), nil)
	want(t, r, 200, "")
	if atData(r)["active"] != false {
		t.Fatal("harus dicoba ulang")
	}
	want(t, h.post(emailPath+"/test", sa, map[string]any{"to": "lain@uji.test"}), 200, "")
	if m, ok := s.Last("lain@uji.test"); !ok || !strings.Contains(m.From, "Farm") {
		t.Fatalf("%+v", m)
	}
	// Server, port, atau username lain: password lama tidak boleh ikut terkirim ke sana.
	for _, over := range []map[string]any{{"host": "smtp.jahat.test"}, {"port": 465}, {"username": "lain"}} {
		over["password"] = ""
		if f := atFieldMsgs(h.do("PUT", emailPath, sa, emailBody(over), nil)); f["password"] == "" {
			t.Errorf("%v: %v", over, f)
		}
	}
}

func TestEmailIzin(t *testing.T) {
	h, _ := emailHarness(t)
	_, viewer := h.makeUser("lihat_sistem", "system.view", "system.backup", "settings.manage")
	for _, tok := range []string{viewer, h.login("manager@afms.test"), h.login("finance@afms.test"), h.login("abk@afms.test")} {
		want(t, h.do("GET", emailPath, tok, nil, nil), 403, "forbidden")
		want(t, h.do("PUT", emailPath, tok, emailBody(nil), nil), 403, "forbidden")
		want(t, h.policy(tok, map[string]any{}), 403, "forbidden")
		want(t, h.post(emailPath+"/test", tok, map[string]any{}), 403, "forbidden")
	}
}

func TestEmailKunciServerBerganti(t *testing.T) {
	h, _ := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	h.activateEmail(sa)
	want(t, h.policy(sa, map[string]any{"require_first_login": true}), 200, "")
	t.Setenv("AFMS_FILE_SIGNING_KEY", "kunci-baru")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := StartEmailWorker(ctx, h.app.DB)
	h.waitFor(`SELECT count(*) FROM email_settings WHERE tested_at IS NULL AND last_error IS NOT NULL`)
	stop()
	if ok, err := newEmailService(h.app.DB).FirstLoginRequired(ctx); err != nil || ok {
		t.Fatalf("sakelar harus tidak berlaku supaya tidak ada yang terkunci: %v %v", ok, err)
	}
}

// waitFor menunggu kueri hitung menghasilkan 1 (pekerja latar belakang).
func (h *harness) waitFor(sql string, args ...any) {
	h.t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		var n int
		if err := h.app.DB.Pool().QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
			h.t.Fatal(err)
		}
		if n == 1 {
			return
		}
	}
	h.t.Fatalf("tidak tercapai: %s", sql)
}

func TestEmailAntreanCobaUlang(t *testing.T) {
	h, s := emailHarness(t)
	ctx := context.Background()
	svc := newEmailService(h.app.DB)
	msg := email.PasswordChangedMessage("abk@uji.test", "Budi", time.Now())
	count := func(cond string) (n int) {
		if err := h.app.DB.Pool().QueryRow(ctx, `SELECT count(*) FROM email_outbox WHERE `+cond).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}
	one := func() { // majukan jadwal lalu proses satu
		h.aexExec(`UPDATE email_outbox SET next_attempt_at = now() - interval '1 second'`)
		if _, err := svc.ProcessOne(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Enqueue(ctx, "uji", msg, time.Now().Add(time.Hour)); err != nil || count("true") != 0 {
		t.Fatalf("belum aktif: tidak boleh mengantre (%v)", err)
	}
	h.activateEmail(h.login("superadmin@afms.test"))
	// Transaksi batal → antrean ikut batal.
	_ = h.app.DB.InTx(ctx, func(ctx context.Context) error {
		if err := svc.Enqueue(ctx, "uji", msg, time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		return errors.New("batal")
	})
	if count("true") != 0 {
		t.Fatal("antrean harus ikut batal")
	}
	if err := svc.Enqueue(ctx, "uji", msg, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	s.SetDown(true)
	one()
	if count("sent_at IS NULL AND failed_at IS NULL AND attempts = 1 AND next_attempt_at > now()") != 1 {
		t.Fatal("harus dijadwalkan ulang")
	}
	s.SetDown(false)
	one()
	one() // tidak terkirim dua kali
	if _, ok := s.Last("abk@uji.test"); !ok || len(s.Mails()) != 2 || count("sent_at IS NOT NULL AND sealed_message IS NULL") != 1 {
		t.Fatalf("%d email", len(s.Mails()))
	}
	// Menyerah setelah 5 kali; kedaluwarsa tidak dikirim.
	s.SetDown(true)
	if err := svc.Enqueue(ctx, "uji", msg, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for range 6 {
		one()
	}
	if count("failed_at IS NOT NULL AND attempts = 5 AND sealed_message IS NULL") != 1 {
		t.Fatal("harus berhenti setelah 5 percobaan")
	}
	s.SetDown(false)
	if err := svc.Enqueue(ctx, "uji", msg, time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	one()
	if len(s.Mails()) != 2 || count("failed_at IS NOT NULL") != 2 {
		t.Fatal("yang kedaluwarsa tidak boleh dikirim")
	}
}
