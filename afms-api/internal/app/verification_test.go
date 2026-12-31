package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"afms-api/internal/testsmtp"
)

const newPassword = "kata-sandi-baru-1"

var (
	codeFormat = regexp.MustCompile(`(?m)^(\d{6})\r?$`)
	linkFormat = regexp.MustCompile(`https://afms\.uji\.test/atur-kata-sandi\?token=(\S+)`)
)

func (h *harness) tryLogin(email, password, platform string) resp {
	return h.do("POST", "/v1/auth/login", "", map[string]string{"email": email, "password": password}, map[string]string{"X-App-Platform": platform})
}

func token(r resp) string { s, _ := atData(r)["access_token"].(string); return s }

func (h *harness) abkRole() string {
	return h.aexScalar(`SELECT id::text FROM roles WHERE code = 'abk'`)
}

// createUser membuat akun lewat API admin; password kosong = undangan.
func (h *harness) createUser(sa, email, password string) resp {
	h.t.Helper()
	b := map[string]any{"name": "Budi Uji", "email": email, "memberships": []map[string]string{{"farm_id": DevFarmID, "role_id": h.abkRole()}}}
	if password == "" {
		b["send_invitation"] = true
	} else {
		b["password"] = password
	}
	r := h.post("/v1/users", sa, b)
	want(h.t, r, 201, "")
	return r
}

func mailCode(t *testing.T, s *testsmtp.Server, to string) string {
	t.Helper()
	m, ok := s.Last(to)
	c := codeFormat.FindStringSubmatch(m.Text)
	if !ok || c == nil || !strings.Contains(m.HTML, c[1]) {
		t.Fatalf("tidak ada kode untuk %s: %+v", to, m)
	}
	return c[1]
}

func wrongCode(c string) string {
	if c == "000000" {
		return "111111"
	}
	return "000000"
}

// doFrom mengirim POST publik dari alamat tertentu.
func (h *harness) doFrom(addr, path string, body any) resp {
	h.t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.RemoteAddr = addr
	rec := httptest.NewRecorder()
	h.app.Router.ServeHTTP(rec, req)
	out := resp{Status: rec.Code, Header: rec.Header()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out.Body); err != nil {
			h.t.Fatal(err)
		}
	}
	return out
}

// forgetCooldown memajukan waktu kode supaya jeda 60 detik lewat.
func (h *harness) forgetCooldown() {
	h.aexExec(`UPDATE email_codes SET created_at = created_at - interval '61 seconds'`)
}

func TestUndanganLewatEmail(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	const mail = "undangan@uji.test"

	// Email belum aktif: perilaku lama, tautan manual tanpa menandai email terverifikasi.
	r := h.createUser(sa, "manual@uji.test", "")
	inv := r.Body["invitation"].(map[string]any)
	if inv["delivery"] != "manual" || inv["delivery_failed"] != false {
		t.Fatalf("%v", inv)
	}
	tok := linkFormat.FindStringSubmatch(inv["setup_url"].(string))[1]
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": tok, "new_password": newPassword}, nil), 204, "")
	if u := atData(h.do("GET", "/v1/users/"+atData(r)["id"].(string), sa, nil, nil)); u["email_verified_at"] != nil || u["must_change_password"] != false {
		t.Fatalf("%v", u)
	}

	h.activateEmail(sa)
	r = h.createUser(sa, mail, "")
	inv, uid := r.Body["invitation"].(map[string]any), atData(r)["id"].(string)
	if inv["delivery"] != "email" || inv["setup_url"] != nil {
		t.Fatalf("tautan tidak boleh tampil bila email terkirim: %v", inv)
	}
	m, _ := s.Last(mail)
	first := linkFormat.FindStringSubmatch(m.Text)[1]

	// Email salah diperbaiki admin → tautan ke alamat lama mati.
	u := atData(h.do("GET", "/v1/users/"+uid, sa, nil, nil))
	want(t, h.do("PATCH", "/v1/users/"+uid, sa, map[string]any{"version": u["version"], "email": "benar@uji.test"}, nil), 200, "")
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": first, "new_password": newPassword}, nil), 422, "invitation_invalid")

	// Gagal kirim → admin tetap mendapat tautan.
	s.SetDown(true)
	r = h.post("/v1/users/"+uid+"/invitation", sa, nil)
	want(t, r, 200, "")
	if inv = atData(r)["invitation"].(map[string]any); inv["delivery"] != "manual" || inv["delivery_failed"] != true || inv["setup_url"] == nil {
		t.Fatalf("%v", inv)
	}
	s.SetDown(false)
	want(t, h.post("/v1/users/"+uid+"/invitation", sa, nil), 200, "")
	m, _ = s.Last("benar@uji.test")
	tok = linkFormat.FindStringSubmatch(m.Text)[1]
	accept := map[string]string{"token": tok, "new_password": newPassword}
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", accept, nil), 204, "")
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", accept, nil), 422, "invitation_invalid")
	u = atData(h.do("GET", "/v1/users/"+uid, sa, nil, nil))
	if u["email_verified_at"] == nil || u["status"] != "active" || u["must_change_password"] != false {
		t.Fatalf("%v", u)
	}
	// Mengubah email mengosongkan status terverifikasi.
	r = h.do("PATCH", "/v1/users/"+uid, sa, map[string]any{"version": u["version"], "email": "lain@uji.test"}, nil)
	want(t, r, 200, "")
	if atData(r)["email_verified_at"] != nil {
		t.Fatal("email baru belum terverifikasi")
	}
}

func TestLoginPertama(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	const mail, temp = "baru@uji.test", "sementara-123"
	uid := atData(h.createUser(sa, mail, temp))["id"].(string)

	// Sakelar mati: masuk seperti biasa, dan endpoint login pertama tidak berlaku.
	r := h.tryLogin(mail, temp, "android")
	want(t, r, 200, "")
	if atData(r)["user"].(map[string]any)["must_change_password"] != false {
		t.Fatal("sakelar mati tidak boleh memaksa")
	}
	old := token(r)
	want(t, h.post("/v1/me/email-code", old, map[string]any{"purpose": "first_login"}), 409, "state_conflict")
	want(t, h.post("/v1/me/first-login", old, map[string]any{"email_code": "123456", "new_password": newPassword}), 409, "state_conflict")

	h.activateEmail(sa)
	r = h.policy(sa, map[string]any{"require_first_login": true})
	want(t, r, 200, "")
	if atData(r)["first_login_pending"] != float64(1) {
		t.Fatalf("%v", atData(r))
	}

	// Sesi yang sudah berjalan ikut tertahan, di semua jenis rute.
	for _, c := range [][2]string{{"GET", "/v1/pens"}, {"GET", "/v1/farms"}, {"GET", "/v1/notifications"}, {"PATCH", "/v1/me"}, {"POST", "/v1/me/password"}, {"POST", "/v1/uploads"}} {
		want(t, h.do(c[0], c[1], old, nil, map[string]string{"Idempotency-Key": "x" + c[1]}), 403, "password_change_required")
	}
	// Android ditolak tanpa sesi; password salah tetap 401 supaya status akun tidak bocor.
	before := h.aexScalar(`SELECT count(*)::text FROM sessions`)
	want(t, h.tryLogin(mail, temp, "android"), 403, "password_change_required")
	want(t, h.tryLogin(mail, "salah-salah", "android"), 401, "invalid_credentials")
	if after := h.aexScalar(`SELECT count(*)::text FROM sessions`); after != before {
		t.Fatalf("sesi Android tidak boleh dibuat: %s → %s", before, after)
	}
	r = h.tryLogin(mail, temp, "web")
	want(t, r, 200, "")
	tok := token(r)
	if atData(h.do("GET", "/v1/me", tok, nil, nil))["must_change_password"] != true {
		t.Fatal("web perlu tahu harus ke halaman verifikasi")
	}

	want(t, h.post("/v1/me/email-code", tok, map[string]any{"purpose": "change_password"}), 409, "state_conflict")
	r = h.post("/v1/me/email-code", tok, map[string]any{"purpose": "first_login"})
	want(t, r, 200, "")
	if d := atData(r); d["email_masked"] != "b***@uji.test" || strings.Contains(fmt.Sprint(r.Body), mailCode(t, s, mail)) {
		t.Fatalf("%v", d)
	}
	r = h.post("/v1/me/email-code", tok, map[string]any{"purpose": "first_login"})
	if want(t, r, 429, "rate_limited"); r.Header.Get("Retry-After") == "" {
		t.Fatal("Retry-After")
	}
	code := mailCode(t, s, mail)
	finish := func(code, pw string) resp {
		return h.post("/v1/me/first-login", tok, map[string]any{"email_code": code, "new_password": pw})
	}
	if f := atFieldMsgs(finish("", "pendek")); f["email_code"] == "" || f["new_password"] == "" {
		t.Fatalf("%v", f)
	}
	if f := atFieldMsgs(finish(wrongCode(code), newPassword)); !strings.Contains(f["email_code"], "Kode salah") {
		t.Fatalf("%v", f)
	}
	// Password sementara tidak boleh dipakai lagi; kodenya tidak hangus karenanya.
	if f := atFieldMsgs(finish(code, temp)); !strings.Contains(f["new_password"], "berbeda") {
		t.Fatalf("%v", f)
	}
	want(t, finish(code, newPassword), 204, "")
	want(t, h.do("GET", "/v1/farms", tok, nil, nil), 200, "")
	want(t, h.do("GET", "/v1/me", old, nil, nil), 401, "unauthenticated") // sesi lain dicabut
	want(t, h.tryLogin(mail, temp, "web"), 401, "invalid_credentials")
	want(t, h.tryLogin(mail, newPassword, "android"), 200, "")
	u := atData(h.do("GET", "/v1/users/"+uid, sa, nil, nil))
	if u["email_verified_at"] == nil || u["must_change_password"] != false {
		t.Fatalf("%v", u)
	}
	want(t, finish(code, "lagi-lagi-123"), 409, "state_conflict")
	if h.aexScalar(`SELECT count(*)::text FROM email_codes WHERE code_hash LIKE '%' || $1 || '%'`, code) != "0" ||
		h.aexScalar(`SELECT count(*)::text FROM audit_log WHERE action = 'account.first_login'`) != "1" {
		t.Fatal("kode tersimpan polos atau audit hilang")
	}

	// Reset oleh admin → sementara lagi. Tombol wajibkan → tanpa mengganti password.
	want(t, h.post("/v1/users/"+uid+"/reset-password", sa, map[string]any{"mode": "set_password", "password": "reset-admin-1"}), 204, "")
	want(t, h.tryLogin(mail, "reset-admin-1", "android"), 403, "password_change_required")
	fin := "01930000-0000-7000-8000-0000000000a4"
	if acts := fmt.Sprint(atData(h.do("GET", "/v1/users/"+fin, sa, nil, nil))["allowed_actions"]); !strings.Contains(acts, "require_password_change") {
		t.Fatal(acts)
	}
	want(t, h.post("/v1/users/"+fin+"/reset-password", sa, map[string]any{"mode": "require_change"}), 204, "")
	want(t, h.tryLogin("finance@afms.test", testPassword, "android"), 403, "password_change_required")
	self := "01930000-0000-7000-8000-0000000000a1"
	want(t, h.post("/v1/users/"+self+"/reset-password", sa, map[string]any{"mode": "require_change"}), 409, "state_conflict")
	// Super admin mematikan sakelar → semua orang bisa masuk lagi.
	want(t, h.policy(sa, map[string]any{"require_first_login": false}), 200, "")
	want(t, h.tryLogin("finance@afms.test", testPassword, "android"), 200, "")
}

func TestUbahPasswordDenganKode(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	h.activateEmail(sa)
	fin, abk := h.login("finance@afms.test"), h.login("abk@afms.test")
	change := func(tok, code string) resp {
		h.aexExec(`DELETE FROM password_change_attempts`)
		b := map[string]any{"current_password": testPassword, "new_password": newPassword}
		if code != "" {
			b["email_code"] = code
		}
		return h.post("/v1/me/password", tok, b)
	}
	// Sakelar mati: aplikasi lama (tanpa email_code) tetap bisa.
	want(t, change(abk, ""), 204, "")

	want(t, h.policy(sa, map[string]any{"require_change_code": true}), 200, "")
	if atData(h.do("GET", "/v1/me", fin, nil, nil))["password_code_required"] != true {
		t.Fatal("password_code_required")
	}
	if f := atFieldMsgs(change(fin, "")); f["email_code"] != "Masukkan kode yang dikirim ke email Anda." {
		t.Fatalf("%v", f)
	}
	send := func() string {
		t.Helper()
		h.forgetCooldown()
		want(t, h.post("/v1/me/email-code", fin, map[string]any{"purpose": "change_password"}), 200, "")
		return mailCode(t, s, "finance@afms.test")
	}
	expired := func(r resp) {
		t.Helper()
		if f := atFieldMsgs(r); !strings.Contains(f["email_code"], "tidak berlaku") {
			t.Fatalf("%d %v", r.Status, r.Body)
		}
	}
	// Password saat ini salah → kode tidak diperiksa sama sekali.
	code := send()
	r := h.post("/v1/me/password", fin, map[string]any{"current_password": "salah-salah", "new_password": newPassword, "email_code": wrongCode(code)})
	if f := atFieldMsgs(r); f["current_password"] == "" || f["email_code"] != "" {
		t.Fatalf("%v", f)
	}
	// Lima kali salah → kode mati, juga untuk kode yang benar.
	for range 5 {
		want(t, change(fin, wrongCode(code)), 422, "validation_failed")
	}
	expired(change(fin, code))
	// Kedaluwarsa.
	code = send()
	h.aexExec(`UPDATE email_codes SET expires_at = now() - interval '1 second'`)
	expired(change(fin, code))
	// Kode lama mati begitu kode baru dikirim; kode akun lain tidak berlaku.
	older := send()
	code = send()
	if older != code {
		if f := atFieldMsgs(change(fin, older)); f["email_code"] == "" {
			t.Fatal("kode lama harus ditolak")
		}
	}
	expired(change(sa, code))
	// Email akun berubah setelah kode dikirim → kode tidak berlaku.
	h.aexExec(`UPDATE users SET email = 'pindah@uji.test' WHERE email = 'finance@afms.test'`)
	expired(change(fin, code))
	h.aexExec(`UPDATE users SET email = 'finance@afms.test' WHERE email = 'pindah@uji.test'`)

	// Dua permintaan bersamaan dengan kode yang sama: hanya satu yang berhasil.
	h.aexExec(`DELETE FROM password_change_attempts`)
	var wg sync.WaitGroup
	got := make([]int, 2)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = h.do("POST", "/v1/me/password", fin, map[string]any{"current_password": testPassword, "new_password": newPassword, "email_code": code},
				map[string]string{"Idempotency-Key": fmt.Sprintf("balap-%d", i)}).Status
		}()
	}
	wg.Wait()
	if got[0]+got[1] != 204+422 {
		t.Fatalf("mau satu berhasil: %v", got)
	}
	// Pemberitahuan dikirim lewat antrean (abk dan finance).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := StartEmailWorker(ctx, h.app.DB)
	h.waitFor(`SELECT (count(*) = 2)::int FROM email_outbox WHERE kind = 'password_changed' AND sent_at IS NOT NULL`)
	stop()
	if m, _ := s.Last("finance@afms.test"); m.Subject != "Password akun AFMS diubah" {
		t.Fatalf("%+v", m)
	}
}

func TestKodeEmailGagalKirimDanBatas(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	h.activateEmail(sa)
	want(t, h.policy(sa, map[string]any{"require_change_code": true}), 200, "")
	send := func() resp { return h.post("/v1/me/email-code", sa, map[string]any{"purpose": "change_password"}) }
	s.SetDown(true)
	want(t, send(), 422, "email_failed")
	want(t, send(), 429, "rate_limited") // jeda tetap berlaku walau gagal
	s.SetDown(false)
	for range 4 {
		h.forgetCooldown()
		want(t, send(), 200, "")
	}
	h.forgetCooldown()
	r := send()
	want(t, r, 429, "rate_limited")
	if !strings.Contains(errMsg(r), "Terlalu banyak permintaan kode") {
		t.Fatal(errMsg(r))
	}
	want(t, h.post("/v1/me/email-code", sa, map[string]any{"purpose": "lain"}), 422, "validation_failed")
}

func TestLupaPassword(t *testing.T) {
	h, s := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	ip := 0
	forgot := func(email string) resp {
		ip++ // pembatas per IP diuji terpisah di bawah
		req := map[string]string{"email": email}
		return h.doFrom(fmt.Sprintf("198.51.100.%d:1", ip), "/v1/auth/forgot-password", req)
	}
	want(t, forgot("finance@afms.test"), 409, "state_conflict")
	h.activateEmail(sa)
	h.createUser(sa, "diundang@uji.test", "")
	sent := len(s.Mails())
	h.aexExec(`UPDATE users SET is_active = false WHERE email = 'manager@afms.test'`)

	// Terdaftar, tidak terdaftar, nonaktif, dan masih diundang: jawaban sama persis.
	for _, e := range []string{"finance@afms.test", "tidak-ada@uji.test", "manager@afms.test", "diundang@uji.test"} {
		start := time.Now()
		r := forgot(e)
		if want(t, r, 204, ""); r.Body != nil || time.Since(start) < 290*time.Millisecond {
			t.Errorf("%s: %v %v", e, r.Body, time.Since(start))
		}
	}
	if h.aexScalar(`SELECT count(*)::text FROM email_outbox`) != "1" ||
		h.aexScalar(`SELECT count(*)::text FROM email_outbox WHERE position('finance@afms.test'::bytea in sealed_message) > 0`) != "0" {
		t.Fatal("hanya satu email, dan isinya tersandi")
	}
	fin := h.login("finance@afms.test") // password lama tetap berlaku sebelum tautan dipakai
	svc := newEmailService(h.app.DB)
	if _, err := svc.ProcessOne(context.Background()); err != nil {
		t.Fatal(err)
	}
	m, ok := s.Last("finance@afms.test")
	if !ok || len(s.Mails()) != sent+1 {
		t.Fatalf("%d", len(s.Mails()))
	}
	tok := linkFormat.FindStringSubmatch(m.Text)[1]
	if h.aexScalar(`SELECT (expires_at BETWEEN now() + interval '28 minutes' AND now() + interval '30 minutes')::text FROM user_invitations WHERE created_by IS NULL`) != "true" {
		t.Fatal("tautan harus 30 menit")
	}
	accept := map[string]string{"token": tok, "new_password": newPassword}
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", accept, nil), 204, "")
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", accept, nil), 422, "invitation_invalid")
	want(t, h.do("GET", "/v1/me", fin, nil, nil), 401, "unauthenticated")
	want(t, h.tryLogin("finance@afms.test", newPassword, "web"), 200, "")

	// Kedaluwarsa, dan paling banyak 3 tautan per jam per akun.
	for range 4 {
		want(t, forgot("abk@afms.test"), 204, "")
	}
	if n := h.aexScalar(`SELECT count(*)::text FROM user_invitations i JOIN users u ON u.id = i.user_id WHERE u.email = 'abk@afms.test'`); n != "3" {
		t.Fatalf("%s tautan", n)
	}
	for more := true; more; {
		var err error
		if more, err = svc.ProcessOne(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	m, _ = s.Last("abk@afms.test")
	h.aexExec(`UPDATE user_invitations SET expires_at = now() - interval '1 second' WHERE consumed_at IS NULL`)
	want(t, h.do("POST", "/v1/auth/accept-invitation", "", map[string]string{"token": linkFormat.FindStringSubmatch(m.Text)[1], "new_password": newPassword}, nil), 422, "invitation_invalid")

	last := 0
	for range 6 {
		last = h.doFrom("203.0.113.9:1", "/v1/auth/forgot-password", map[string]string{"email": "x@uji.test"}).Status
	}
	if last != 429 {
		t.Fatalf("batas per IP: %d", last)
	}
}

func TestTokenAPITidakMenyentuhEmail(t *testing.T) {
	h, _ := emailHarness(t)
	sa := h.login("superadmin@afms.test")
	h.activateEmail(sa)
	want(t, h.policy(sa, map[string]any{"require_change_code": true}), 200, "")
	r := h.post("/v1/api-tokens", sa, map[string]any{"name": "Uji"})
	want(t, r, 201, "")
	pat := ""
	for _, s := range regexp.MustCompile(`afms_pat_[A-Za-z0-9_-]+`).FindAllString(fmt.Sprint(r.Body), -1) {
		if len(s) > len(pat) { // yang pendek hanya awalan untuk ditampilkan
			pat = s
		}
	}
	if pat == "" {
		t.Fatalf("%v", r.Body)
	}
	want(t, h.do("GET", emailPath, pat, nil, nil), 403, "forbidden")
	want(t, h.post(emailPath+"/test", pat, map[string]any{}), 403, "forbidden")
	want(t, h.post("/v1/me/email-code", pat, map[string]any{"purpose": "change_password"}), 403, "forbidden")
}
