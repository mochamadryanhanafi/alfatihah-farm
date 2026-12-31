package email

import (
	"bytes"
	"fmt"
	"html/template"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
	"time"

	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Message adalah satu email. Isinya disandikan saat menunggu di antrean karena memuat alamat dan tautan.
type Message struct {
	ToEmail, ToName string
	Subject         string
	Before, After   []string // paragraf sebelum dan sesudah tombol/kode
	Button, URL     string
	Code            string
}

const noReply = "Email ini dikirim otomatis oleh AFMS. Jangan teruskan email ini ke orang lain."

// ⚠ semua copy usulan
func testMessage(to, name string) Message {
	return Message{ToEmail: to, ToName: name, Subject: "Email percobaan AFMS",
		Before: []string{"Pengaturan email AFMS sudah benar. Undangan dan kode verifikasi akan dikirim dari alamat ini."}}
}

// InviteMessage: undangan mengatur kata sandi untuk akun baru.
func InviteMessage(to, name, url string, expires time.Time) Message {
	return Message{ToEmail: to, ToName: name, Subject: "Undangan akun AFMS",
		Before: []string{"Akun AFMS Anda sudah dibuat. Buat kata sandi Anda untuk mulai memakainya."},
		Button: "Buat Kata Sandi", URL: url,
		After: []string{"Tautan ini berlaku sampai " + clock(expires) + " dan hanya bisa dipakai sekali.", "Masuk nanti memakai email ini."}}
}

// ResetMessage: tautan mengatur ulang kata sandi.
func ResetMessage(to, name, url string, expires time.Time) Message {
	return Message{ToEmail: to, ToName: name, Subject: "Atur ulang kata sandi AFMS",
		Before: []string{"Kami menerima permintaan untuk mengatur ulang kata sandi akun AFMS Anda."},
		Button: "Atur Ulang Kata Sandi", URL: url,
		After: []string{"Tautan ini berlaku sampai " + clock(expires) + " dan hanya bisa dipakai sekali.",
			"Bila Anda tidak memintanya, abaikan email ini. Kata sandi Anda tidak berubah."}}
}

// CodeMessage: kode 6 digit.
func CodeMessage(to, name, code string, expires time.Time) Message {
	return Message{ToEmail: to, ToName: name, Subject: "Kode verifikasi AFMS",
		Before: []string{"Masukkan kode ini di AFMS untuk melanjutkan mengganti password."}, Code: code,
		After: []string{"Kode berlaku sampai " + clock(expires) + ".",
			"Jangan berikan kode ini kepada siapa pun, termasuk yang mengaku admin. Bila Anda tidak memintanya, hubungi admin farm."}}
}

// PasswordChangedMessage: pemberitahuan setelah password berubah.
func PasswordChangedMessage(to, name string, at time.Time) Message {
	return Message{ToEmail: to, ToName: name, Subject: "Password akun AFMS diubah",
		Before: []string{"Password akun AFMS Anda diubah pada " + clock(at) + ".", "Bila bukan Anda yang mengubahnya, segera hubungi admin farm."}}
}

var months = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}

func clock(t time.Time) string {
	t = t.In(httpx.Jakarta)
	return fmt.Sprintf("%d %s %d %02d.%02d WIB", t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

func (m Message) text() string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\r\n\r\n") }
	line("Halo " + oneLine(m.ToName) + ",")
	for _, p := range m.Before {
		line(p)
	}
	if m.Code != "" {
		line(m.Code)
	}
	if m.URL != "" {
		line(m.Button + ":\r\n" + m.URL)
	}
	for _, p := range m.After {
		line(p)
	}
	b.WriteString(noReply + "\r\n")
	return b.String()
}

// Gaya sebaris karena klien email membuang <style>. Warna mengikuti merek web.
var htmlBody = template.Must(template.New("email").Parse(`<!doctype html>
<html lang="id"><body style="margin:0;padding:24px;background:#f6f4f2;font-family:Arial,Helvetica,sans-serif;color:#2b2326">
<div style="max-width:520px;margin:0 auto;background:#ffffff;border:1px solid #e4dedb;border-radius:12px;padding:28px">
<p style="margin:0 0 16px;font-size:16px;line-height:24px">Halo {{.ToName}},</p>
{{range .Before}}<p style="margin:0 0 16px;font-size:16px;line-height:24px">{{.}}</p>
{{end}}{{if .Code}}<p style="margin:0 0 16px;font-size:32px;line-height:40px;font-weight:bold;letter-spacing:6px">{{.Code}}</p>
{{end}}{{if .URL}}<p style="margin:0 0 16px"><a href="{{.URL}}" style="display:inline-block;background:#b84a62;color:#ffffff;text-decoration:none;font-size:16px;line-height:24px;padding:12px 20px;border-radius:8px">{{.Button}}</a></p>
<p style="margin:0 0 16px;font-size:13px;line-height:20px;color:#5d5256;word-break:break-all">Bila tombol tidak bisa ditekan, buka tautan ini: {{.URL}}</p>
{{end}}{{range .After}}<p style="margin:0 0 16px;font-size:14px;line-height:22px">{{.}}</p>
{{end}}<p style="margin:0;font-size:13px;line-height:20px;color:#5d5256">{{.Footer}}</p>
</div></body></html>
`))

// oneLine membuang karakter kendali: nama berasal dari isian pengguna.
func oneLine(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, s))
}

// render menyusun pesan RFC 5322 (teks + HTML).
func (m Message) render(fromEmail, fromName string, now time.Time) ([]byte, error) {
	if !validAddress(m.ToEmail) || !validAddress(fromEmail) {
		return nil, &SendError{Kind: kindRejected, Message: "Alamat email tidak valid.", Permanent: true}
	}
	var out bytes.Buffer
	mw := multipart.NewWriter(&out)
	header := func(k, v string) { out.WriteString(k + ": " + v + "\r\n") }
	header("From", (&mail.Address{Name: oneLine(fromName), Address: fromEmail}).String())
	header("To", (&mail.Address{Name: oneLine(m.ToName), Address: m.ToEmail}).String())
	header("Subject", mime.QEncoding.Encode("utf-8", oneLine(m.Subject)))
	header("Date", now.In(httpx.Jakarta).Format(time.RFC1123Z))
	header("Message-ID", "<"+id.New()+"@"+fromEmail[strings.LastIndexByte(fromEmail, '@')+1:]+">")
	header("Auto-Submitted", "auto-generated")
	header("MIME-Version", "1.0")
	header("Content-Type", `multipart/alternative; boundary="`+mw.Boundary()+`"`)
	out.WriteString("\r\n")

	part := func(kind string, body []byte) error {
		w, err := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return err
		}
		qp := quotedprintable.NewWriter(w)
		if _, err := qp.Write(body); err != nil {
			return err
		}
		return qp.Close()
	}
	if err := part("text/plain", []byte(m.text())); err != nil {
		return nil, err
	}
	var html bytes.Buffer
	if err := htmlBody.Execute(&html, struct {
		Message
		Footer string
	}{m, noReply}); err != nil {
		return nil, err
	}
	if err := part("text/html", html.Bytes()); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
