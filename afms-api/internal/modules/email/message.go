package email

import (
	"bytes"
	_ "embed"
	"encoding/base64"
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

//go:embed logo.png
var logoPNG []byte // salinan kecil logo resmi (440 × 167, tampil 220); latarnya putih, jadi hanya ditaruh di atas putih

const logoCID = "logo@afms"

// Tata letak tabel dan gaya sebaris: Outlook tidak mengenal flex/max-width, dan banyak klien membuang <style>.
// Logo disematkan (cid) supaya tampil tanpa memuat gambar dari luar. Warna mengikuti merek web.
var htmlBody = template.Must(template.New("email").Parse(`<!doctype html>
<html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"><meta name="supported-color-schemes" content="light"><title>{{.Subject}}</title></head>
<body style="margin:0;padding:0;background:#f8f1f2;font-family:Arial,Helvetica,sans-serif;color:#2b2326">
<div style="display:none;max-height:0;overflow:hidden;opacity:0">{{index .Before 0}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" bgcolor="#f8f1f2"><tr><td align="center" style="padding:32px 12px">
<table role="presentation" width="560" cellpadding="0" cellspacing="0" border="0" bgcolor="#ffffff" style="width:100%;max-width:560px;background:#ffffff;border:1px solid #ecdcdf;border-radius:16px;border-collapse:separate;overflow:hidden">
<tr><td height="6" bgcolor="#b84a62" style="height:6px;line-height:6px;font-size:0">&nbsp;</td></tr>
<tr><td align="center" style="padding:32px 24px 24px"><img src="cid:` + logoCID + `" width="220" alt="Alfatihah Farm" style="display:block;width:220px;max-width:100%;height:auto;border:0;font-size:22px;font-weight:bold;color:#b84a62"></td></tr>
<tr><td align="center" style="padding:0 32px 8px"><h1 style="margin:0;font-size:24px;line-height:32px;font-weight:bold;color:#2b2326">{{.Subject}}</h1></td></tr>
<tr><td align="center" style="padding:8px 32px {{if .After}}0{{else}}20px{{end}};font-size:16px;line-height:26px;color:#4a3f43">
<p style="margin:0 0 12px">Halo {{.ToName}},</p>
{{range .Before}}<p style="margin:0 0 12px">{{.}}</p>
{{end}}</td></tr>
{{if .Code}}<tr><td align="center" style="padding:12px 24px 20px"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr><td align="center" bgcolor="#fbeff1" style="background:#fbeff1;border:1px solid #ecc9d0;border-radius:12px;padding:18px 24px 18px 32px;font-size:34px;line-height:40px;font-weight:bold;letter-spacing:8px;color:#8f3449">{{.Code}}</td></tr></table></td></tr>
{{end}}{{if .URL}}<tr><td align="center" style="padding:12px 24px 24px"><table role="presentation" cellpadding="0" cellspacing="0" border="0"><tr><td align="center" bgcolor="#b84a62" style="background:#b84a62;border-radius:10px"><a href="{{.URL}}" style="display:inline-block;padding:15px 36px;font-size:16px;line-height:22px;font-weight:bold;color:#ffffff;text-decoration:none">{{.Button}}</a></td></tr></table></td></tr>
{{end}}{{if .After}}<tr><td align="center" style="padding:0 32px 12px;font-size:14px;line-height:22px;color:#5d5256">
{{range .After}}<p style="margin:0 0 8px">{{.}}</p>
{{end}}</td></tr>
{{end}}{{if .URL}}<tr><td align="center" style="padding:4px 32px 20px;font-size:12px;line-height:18px;color:#5d5256">Bila tombol tidak bisa ditekan, buka tautan ini:<br><a href="{{.URL}}" style="color:#9c3a51;word-break:break-all">{{.URL}}</a></td></tr>
{{end}}<tr><td align="center" bgcolor="#fdf8f9" style="background:#fdf8f9;border-top:1px solid #ecdcdf;padding:18px 32px;font-size:12px;line-height:18px;color:#5d5256">{{.Footer}}</td></tr>
</table></td></tr></table></body></html>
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

	part := func(mw *multipart.Writer, kind string, body []byte) error {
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
	if err := part(mw, "text/plain", []byte(m.text())); err != nil {
		return nil, err
	}
	var html bytes.Buffer
	if err := htmlBody.Execute(&html, struct {
		Message
		Footer string
	}{m, noReply}); err != nil {
		return nil, err
	}
	// HTML dan logonya satu kelompok; klien tanpa HTML cukup memakai bagian teks.
	var group bytes.Buffer
	rel := multipart.NewWriter(&group)
	if err := part(rel, "text/html", html.Bytes()); err != nil {
		return nil, err
	}
	img, err := rel.CreatePart(textproto.MIMEHeader{"Content-Type": {`image/png; name="logo.png"`}, "Content-Transfer-Encoding": {"base64"},
		"Content-Id": {"<" + logoCID + ">"}, "Content-Disposition": {`inline; filename="logo.png"`}})
	if err != nil {
		return nil, err
	}
	for b64 := base64.StdEncoding.EncodeToString(logoPNG); b64 != ""; {
		n := min(76, len(b64)) // batas panjang baris MIME
		if _, err := img.Write([]byte(b64[:n] + "\r\n")); err != nil {
			return nil, err
		}
		b64 = b64[n:]
	}
	if err := rel.Close(); err != nil {
		return nil, err
	}
	w, err := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {`multipart/related; type="text/html"; boundary="` + rel.Boundary() + `"`}})
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(group.Bytes()); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
