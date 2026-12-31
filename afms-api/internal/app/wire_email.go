package app

import (
	"context"
	"os"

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

func registerEmail(w wireDeps) {
	newEmailService(w.DB).Register(w.Handle)
}

// StartEmailWorker mengirim antrean email di latar belakang. Panggil sekali dari cmd/.
func StartEmailWorker(ctx context.Context, d *db.DB) (stop func()) {
	return newEmailService(d).Start(ctx)
}
