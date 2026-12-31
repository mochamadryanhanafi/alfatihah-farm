package app

import (
	"context"
	"os"

	"afms-api/internal/modules/backup"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

func backupSettings() backup.Settings {
	return backup.Settings{Dir: os.Getenv("AFMS_BACKUP_DIR"), UploadDir: os.Getenv("AFMS_UPLOAD_DIR"),
		SealKey:  []byte(os.Getenv("AFMS_FILE_SIGNING_KEY")),
		DriveURL: os.Getenv("AFMS_BACKUP_DRIVE_URL"), DriveSecret: os.Getenv("AFMS_BACKUP_DRIVE_SECRET")}
}

func registerBackup(w wireDeps) {
	backup.NewService(w.DB, backupSettings(), func(ctx context.Context, p *auth.Principal, current string) error {
		return umum.ConfirmPassword(ctx, w.DB, p, current)
	}).Register(w.Handle)
}

// StartBackupWorker menjalankan backup harian & manual. Panggil sekali dari cmd/; tidak aktif tanpa AFMS_BACKUP_DIR.
func StartBackupWorker(ctx context.Context, d *db.DB) (stop func()) {
	return backup.NewWorker(d, backupSettings()).Start(ctx)
}
