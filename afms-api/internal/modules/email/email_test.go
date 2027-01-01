package email

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"afms-api/internal/testsmtp"
)

func testAccount() *account {
	return &account{host: testsmtp.Host, port: 587, username: testsmtp.Username, password: testsmtp.Password,
		senderEmail: "sistem@uji.test", senderName: "Alfatihah Farm"}
}

func kindOf(err error) string {
	var se *SendError
	if errors.As(err, &se) {
		return se.Kind
	}
	return ""
}

func TestKirimLewatTLS(t *testing.T) {
	s := testsmtp.New(t)
	tr := Transport{Dial: s.Dial, Roots: s.Roots}
	for _, port := range []int{465, 587, 2525} {
		a := testAccount()
		a.port = port
		if err := tr.send(context.Background(), a, InviteMessage("abk@uji.test", "Budi", "https://afms.uji.test/atur-kata-sandi?token=abc", time.Now()), time.Now()); err != nil {
			t.Fatalf("port %d: %v", port, err)
		}
	}
	m, ok := s.Last("abk@uji.test")
	if !ok || len(s.Mails()) != 3 || m.Subject != "Undangan akun AFMS" || !strings.Contains(m.From, "Alfatihah Farm") ||
		!strings.Contains(m.Text, "https://afms.uji.test/atur-kata-sandi?token=abc") || !strings.Contains(m.HTML, "Halo Budi") {
		t.Fatalf("%+v", m)
	}
	if len(m.Images) != 1 || m.Images[0] != "<"+logoCID+">" || !strings.Contains(m.HTML, `src="cid:`+logoCID+`"`) {
		t.Fatalf("logo harus tersemat satu kali dan dirujuk HTML: %v", m.Images)
	}
	for _, l := range strings.Split(m.Raw, "\r\n") {
		if len(l) > 998 {
			t.Fatalf("baris %d karakter melewati batas SMTP", len(l))
		}
	}
}

func TestKirimGagal(t *testing.T) {
	s := testsmtp.New(t)
	tr := Transport{Dial: s.Dial, Roots: s.Roots}
	msg := testMessage("abk@uji.test", "Budi")
	send := func(tr Transport, a *account) string {
		return kindOf(tr.send(context.Background(), a, msg, time.Now()))
	}

	a := testAccount()
	a.password = "salah"
	if k := send(tr, a); k != kindAuth {
		t.Errorf("password salah: %q", k)
	}
	// Sertifikat tidak dipercaya, atau milik server lain.
	if k := send(Transport{Dial: s.Dial}, testAccount()); k != kindTLS {
		t.Errorf("sertifikat asing: %q", k)
	}
	a = testAccount()
	a.host, a.port = "smtp.lain.test", 465
	if k := send(tr, a); k != kindTLS {
		t.Errorf("nama server lain: %q", k)
	}
	// Tanpa STARTTLS password tidak boleh terkirim.
	s.SetNoTLS(true)
	if k := send(tr, testAccount()); k != kindTLS {
		t.Errorf("tanpa TLS: %q", k)
	}
	s.SetNoTLS(false)
	s.SetRcpt("550 tidak ada")
	err := tr.send(context.Background(), testAccount(), msg, time.Now())
	var se *SendError
	if !errors.As(err, &se) || !se.Permanent {
		t.Errorf("penerima ditolak: %v", err)
	}
	s.SetRcpt("451 coba lagi")
	if err := tr.send(context.Background(), testAccount(), msg, time.Now()); !errors.As(err, &se) || se.Permanent {
		t.Errorf("penolakan sementara: %v", err)
	}
	s.SetDown(true)
	if k := send(tr, testAccount()); k != kindConnect {
		t.Errorf("server mati: %q", k)
	}
	if len(s.Mails()) != 0 {
		t.Fatal("tidak boleh ada email terkirim")
	}
}

func TestAlamatInternalDitolak(t *testing.T) {
	for _, a := range []string{"127.0.0.1:587", "10.0.0.5:587", "172.18.0.2:465", "192.168.1.1:465", "169.254.169.254:587", "100.100.1.1:587",
		"0.0.0.0:587", "[::1]:587", "[::ffff:127.0.0.1]:587", "[fd00::1]:587", "[fe80::1]:587", "[64:ff9b::7f00:1]:587", "bukan-ip"} {
		if refuseInternal("tcp", a, nil) == nil {
			t.Errorf("%s harus ditolak", a)
		}
	}
	for _, a := range []string{"142.250.4.108:587", "[2404:6800:4003:c00::6c]:465"} {
		if err := refuseInternal("tcp", a, nil); err != nil {
			t.Errorf("%s: %v", a, err)
		}
	}
	for _, h := range []string{"db", "localhost", "127.0.0.1", "smtp.gmail.com:25", "a b.com", "-x.com", ""} {
		if hostFormat.MatchString(h) {
			t.Errorf("host %q harus ditolak", h)
		}
	}
	if !hostFormat.MatchString("smtp.gmail.com") {
		t.Error("smtp.gmail.com harus diterima")
	}
}

func TestIsiEmailTahanSisipan(t *testing.T) {
	m := CodeMessage("abk@uji.test", "Budi\r\nBcc: jahat@x.test <b>", "123456", time.Now())
	raw, err := m.render("sistem@uji.test", "Farm\r\nX-Jahat: 1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	head, _, _ := strings.Cut(string(raw), "\r\n\r\n")
	for _, l := range strings.Split(head, "\r\n") {
		if strings.HasPrefix(l, "Bcc:") || strings.HasPrefix(l, "X-Jahat:") {
			t.Fatalf("header tersisip: %q", l)
		}
	}
	_, html, _ := strings.Cut(string(raw), "text/html")
	if !strings.Contains(html, "&lt;b&gt;") || strings.Contains(html, "<b>") {
		t.Error("nama harus di-escape di HTML")
	}
	for _, bad := range []string{"a@b.test\r\nRCPT TO:<x@y.test>", "Nama <a@b.test>", "a@lokal", "bukan-email", ""} {
		m.ToEmail = bad
		if _, err := m.render("sistem@uji.test", "Farm", time.Now()); err == nil {
			t.Errorf("alamat %q harus ditolak", bad)
		}
	}
}
