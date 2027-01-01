// Package testsmtp adalah server SMTP tiruan ber-TLS untuk uji. Tidak dipakai kode produksi.
package testsmtp

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	Host     = "smtp.uji.test"
	Username = "sistem@uji.test"
	Password = "rahasia-email-uji"
)

// Mail adalah satu email yang diterima.
type Mail struct {
	To, Subject, From, Text, HTML, Raw string
	Images                             []string // Content-ID gambar tersemat
}

type Server struct {
	Roots *x509.CertPool

	mu       sync.Mutex
	mails    []Mail
	ln       net.Listener
	cert     tls.Certificate
	RcptCode string // bila terisi, jawaban RCPT (mis. "550 tidak ada")
	NoTLS    bool   // tidak menawarkan STARTTLS
	down     bool
	dials    int
}

// New menjalankan server; Dial mengarahkan sambungan apa pun ke sini.
func New(t testing.TB) *Server {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: Host}, DNSNames: []string{Host},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	s := &Server{Roots: x509.NewCertPool(), cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}}
	s.Roots.AddCert(leaf)
	if s.ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.ln.Close() })
	go func() {
		for {
			c, err := s.ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

// Dial dipasang sebagai email.Transport.Dial.
func (s *Server) Dial(ctx context.Context, _, addr string) (net.Conn, error) {
	s.mu.Lock()
	down := s.down
	s.dials++
	s.mu.Unlock()
	if down {
		return nil, &net.OpError{Op: "dial", Err: context.DeadlineExceeded}
	}
	c, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.ln.Addr().String())
	if err != nil {
		return nil, err
	}
	// Satu bait penanda memberi tahu server apakah ini port TLS langsung.
	mark := []byte{0}
	if strings.HasSuffix(addr, ":465") {
		mark[0] = 1
	}
	_, err = c.Write(mark)
	return c, err
}

// SetDown membuat server tidak terjangkau; SetRcpt mengatur jawaban RCPT.
func (s *Server) SetDown(v bool)   { s.mu.Lock(); s.down = v; s.mu.Unlock() }
func (s *Server) SetRcpt(v string) { s.mu.Lock(); s.RcptCode = v; s.mu.Unlock() }
func (s *Server) SetNoTLS(v bool)  { s.mu.Lock(); s.NoTLS = v; s.mu.Unlock() }
func (s *Server) Dials() int       { s.mu.Lock(); defer s.mu.Unlock(); return s.dials }
func (s *Server) Mails() []Mail {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Mail(nil), s.mails...)
}
func (s *Server) config() *tls.Config { return &tls.Config{Certificates: []tls.Certificate{s.cert}} }

// Last mengembalikan email terakhir untuk alamat itu.
func (s *Server) Last(to string) (Mail, bool) {
	ms := s.Mails()
	for i := len(ms) - 1; i >= 0; i-- {
		if ms[i].To == to {
			return ms[i], true
		}
	}
	return Mail{}, false
}

func (s *Server) serve(c net.Conn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(20 * time.Second))
	mark := make([]byte, 1)
	if _, err := io.ReadFull(c, mark); err != nil {
		return
	}
	secure := mark[0] == 1
	if secure {
		c = tls.Server(c, s.config())
	}
	r := bufio.NewReader(c)
	say := func(l string) { _, _ = io.WriteString(c, l+"\r\n") }
	say("220 uji ESMTP")
	authed, to := false, ""
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		s.mu.Lock()
		rcpt, noTLS := s.RcptCode, s.NoTLS
		s.mu.Unlock()
		switch up := strings.ToUpper(line); {
		case strings.HasPrefix(up, "EHLO"):
			switch {
			case secure:
				say("250-uji\r\n250 AUTH PLAIN LOGIN")
			case noTLS:
				say("250-uji\r\n250 AUTH PLAIN")
			default:
				say("250-uji\r\n250 STARTTLS")
			}
		case up == "STARTTLS":
			say("220 ok")
			c = tls.Server(c, s.config())
			r, secure = bufio.NewReader(c), true
		case strings.HasPrefix(up, "AUTH PLAIN "):
			b, _ := base64.StdEncoding.DecodeString(line[len("AUTH PLAIN "):])
			if string(b) != "\x00"+Username+"\x00"+Password {
				say("535 5.7.8 Username and Password not accepted")
				continue
			}
			authed = true
			say("235 ok")
		case strings.HasPrefix(up, "MAIL FROM:"):
			if !authed {
				say("530 belum login")
				continue
			}
			say("250 ok")
		case strings.HasPrefix(up, "RCPT TO:"):
			if rcpt != "" {
				say(rcpt)
				continue
			}
			to = strings.Trim(line[len("RCPT TO:"):], "<> ")
			say("250 ok")
		case up == "DATA":
			say("354 kirim")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(strings.TrimPrefix(l, "."))
			}
			s.mu.Lock()
			s.mails = append(s.mails, parse(to, b.String()))
			s.mu.Unlock()
			say("250 diterima")
		case up == "QUIT":
			say("221 sampai jumpa")
			return
		default:
			say("250 ok")
		}
	}
}

func parse(to, raw string) Mail {
	m := Mail{To: to, Raw: raw}
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		return m
	}
	m.Subject, _ = new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	m.From, _ = new(mime.WordDecoder).DecodeHeader(msg.Header.Get("From"))
	m.read(msg.Body, msg.Header.Get("Content-Type"))
	return m
}

func (m *Mail) read(body io.Reader, contentType string) {
	_, params, _ := mime.ParseMediaType(contentType)
	mr := multipart.NewReader(body, params["boundary"])
	for {
		p, err := mr.NextRawPart()
		if err != nil {
			return
		}
		switch ct := p.Header.Get("Content-Type"); {
		case strings.HasPrefix(ct, "multipart/"):
			m.read(p, ct)
		case strings.HasPrefix(ct, "text/html"):
			b, _ := io.ReadAll(quotedprintable.NewReader(p))
			m.HTML = string(b)
		case strings.HasPrefix(ct, "text/plain"):
			b, _ := io.ReadAll(quotedprintable.NewReader(p))
			m.Text = string(b)
		case strings.HasPrefix(ct, "image/"):
			m.Images = append(m.Images, p.Header.Get("Content-Id"))
		}
	}
}
