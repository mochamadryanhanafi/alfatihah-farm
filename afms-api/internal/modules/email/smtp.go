package email

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	dialLimit = 6 * time.Second
	sendLimit = 12 * time.Second // di bawah batas tunggu web (20 detik) supaya sebab gagalnya sempat tampil
)

// Transport hanya diisi uji; nilai kosong = internet dengan sertifikat sistem.
type Transport struct {
	Dial  func(ctx context.Context, network, addr string) (net.Conn, error)
	Roots *x509.CertPool
}

// Jenis kegagalan (untuk log, tanpa data pribadi).
const (
	kindSettings = "pengaturan"
	kindConnect  = "sambungan"
	kindTLS      = "tls"
	kindAuth     = "login"
	kindRejected = "ditolak"
	kindOther    = "lain"
)

// SendError adalah kegagalan kirim dengan pesan yang aman ditampilkan.
type SendError struct {
	Kind      string
	Message   string // ⚠ semua copy usulan
	Permanent bool   // mengulang tidak akan membantu
}

func (e *SendError) Error() string { return "email: " + e.Kind + ": " + e.Message }

var errInternalAddress = errors.New("email: alamat internal ditolak")

// Rentang yang tidak tercakup netip.Addr.IsPrivate dkk.
var blockedRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("64:ff9b::/96"),
}

// refuseInternal dipanggil dengan alamat IP hasil DNS tepat sebelum tersambung, sehingga nama domain yang mengarah ke jaringan
// internal (basis data, metadata server) tetap ditolak.
func refuseInternal(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return errInternalAddress
	}
	ip := ap.Addr().Unmap().WithZone("")
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return errInternalAddress
	}
	for _, r := range blockedRanges {
		if r.Contains(ip) {
			return errInternalAddress
		}
	}
	return nil
}

func (t Transport) send(ctx context.Context, a *account, m Message, now time.Time) error {
	raw, err := m.render(a.senderEmail, a.senderName, now)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendLimit)
	defer cancel()
	dial := t.Dial
	if dial == nil {
		dial = (&net.Dialer{Timeout: dialLimit, Control: refuseInternal}).DialContext
	}
	conn, err := dial(ctx, "tcp", net.JoinHostPort(a.host, strconv.Itoa(a.port)))
	if err != nil {
		var dns *net.DNSError
		switch {
		case errors.Is(err, errInternalAddress):
			return &SendError{Kind: kindConnect, Message: "Alamat server email tidak diizinkan.", Permanent: true}
		case errors.As(err, &dns):
			return &SendError{Kind: kindConnect, Message: "Server email tidak ditemukan. Periksa nama servernya."}
		}
		return &SendError{Kind: kindConnect, Message: "Server email tidak dapat dihubungi. Periksa port, atau coba port lain bila penyedia server memblokirnya."}
	}
	defer conn.Close()
	if d, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(d)
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	cfg := &tls.Config{ServerName: a.host, RootCAs: t.Roots, MinVersion: tls.VersionTLS12}
	if a.port == 465 {
		tc := tls.Client(conn, cfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			return tlsFailure()
		}
		conn = tc
	}
	c, err := smtp.NewClient(conn, a.host)
	if err != nil {
		return &SendError{Kind: kindConnect, Message: "Server email tidak menjawab dengan benar. Periksa nama server dan port."}
	}
	defer c.Close()
	if a.port != 465 {
		// STARTTLS wajib: tanpa itu password dan isi email terbaca di jaringan.
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return tlsFailure()
		}
		if err := c.StartTLS(cfg); err != nil {
			return tlsFailure()
		}
	}
	if err := c.Auth(smtp.PlainAuth("", a.username, a.password, a.host)); err != nil {
		if code(err) >= 500 {
			return &SendError{Kind: kindAuth, Message: "Username atau password email ditolak. Untuk Gmail, pakai App Password."}
		}
		return other()
	}
	if err := c.Mail(a.senderEmail); err != nil {
		return rejected(err, "Server email menolak alamat pengirim.")
	}
	if err := c.Rcpt(m.ToEmail); err != nil {
		return rejected(err, "Server email menolak alamat penerima.")
	}
	w, err := c.Data()
	if err != nil {
		return rejected(err, "Server email menolak pesan.")
	}
	if _, err := w.Write(raw); err != nil {
		return other()
	}
	if err := w.Close(); err != nil {
		return rejected(err, "Server email menolak pesan.")
	}
	_ = c.Quit() // pesan sudah diterima; kegagalan menutup sambungan tidak boleh memicu kirim ulang
	return nil
}

func tlsFailure() error {
	return &SendError{Kind: kindTLS, Message: "Sambungan aman (TLS) ke server email gagal. Periksa nama server dan port."}
}

func other() error {
	return &SendError{Kind: kindOther, Message: "Server email sedang bermasalah. Coba lagi beberapa saat lagi."}
}

// rejected membedakan penolakan tetap (5xx) dari sementara (4xx, sambungan putus).
func rejected(err error, msg string) error {
	if code(err) >= 500 {
		return &SendError{Kind: kindRejected, Message: msg, Permanent: true}
	}
	return other()
}

func code(err error) int {
	var te *textproto.Error
	if errors.As(err, &te) {
		return te.Code
	}
	if strings.Contains(err.Error(), "smtp: server doesn't support AUTH") {
		return 500
	}
	return 0
}
