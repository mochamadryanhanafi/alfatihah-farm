package app

import (
	"context"
	"os"
	"time"

	"afms-api/internal/modules/admincore"
	"afms-api/internal/modules/email"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// emailTransport hanya diganti uji (server SMTP tiruan); nilai kosong = internet.
var emailTransport email.Transport

func newEmailService(d *db.DB) *email.Service {
	return email.NewService(d, email.Settings{
		SealKey: []byte(os.Getenv("AFMS_FILE_SIGNING_KEY")), WebURL: firstEnv("AFMS_WEB_BASE_URL", "AFMS_WEB_URL"), Transport: emailTransport,
	}, func(ctx context.Context, p *auth.Principal, current string) error {
		return umum.ConfirmPassword(ctx, d, p, current)
	})
}

// umumMailer dan adminCoreMailer dipasang adaptEmail sebelum modul pemakainya didaftarkan.
var umumMailer umum.AccountMailer

func adaptEmail(w wireDeps) {
	m := accountMailer{newEmailService(w.DB)}
	umumMailer, adminCoreMailer = m, m
}

// notifyTTL: pemberitahuan yang belum terkirim selama ini tidak berguna lagi.
const notifyTTL = 24 * time.Hour

// accountMailer memenuhi umum.AccountMailer dan admincore.AccountMailer.
type accountMailer struct{ svc *email.Service }

func (m accountMailer) Ready(ctx context.Context) (bool, error) {
	ok, err := m.svc.Active(ctx)
	return ok && m.svc.LinkReady(), err
}

func (m accountMailer) FirstLoginRequired(ctx context.Context) (bool, error) {
	return m.svc.FirstLoginRequired(ctx)
}

func linkMessage(i admincore.Invitation) email.Message {
	if i.Purpose == "invite" {
		return email.InviteMessage(i.ToEmail, i.ToName, i.SetupURL, i.ExpiresAt)
	}
	return email.ResetMessage(i.ToEmail, i.ToName, i.SetupURL, i.ExpiresAt)
}

func (m accountMailer) Send(ctx context.Context, i admincore.Invitation) error {
	return m.svc.Send(ctx, linkMessage(i))
}

func (m accountMailer) Queue(ctx context.Context, i admincore.Invitation) error {
	return m.svc.Enqueue(ctx, i.Purpose, linkMessage(i), i.ExpiresAt)
}

func (m accountMailer) SendCode(ctx context.Context, toEmail, toName, code string, expires time.Time) error {
	return m.svc.Send(ctx, email.CodeMessage(toEmail, toName, code, expires))
}

func (m accountMailer) PasswordChanged(ctx context.Context, toEmail, toName string) error {
	now := time.Now()
	return m.svc.Enqueue(ctx, "password_changed", email.PasswordChangedMessage(toEmail, toName, now), now.Add(notifyTTL))
}

func registerEmail(w wireDeps) {
	newEmailService(w.DB).Register(w.Handle)
}

// StartEmailWorker mengirim antrean email di latar belakang. Panggil sekali dari cmd/.
func StartEmailWorker(ctx context.Context, d *db.DB) (stop func()) {
	return newEmailService(d).Start(ctx)
}
