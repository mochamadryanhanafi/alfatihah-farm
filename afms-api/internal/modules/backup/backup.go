// Package backup membuat cadangan seluruh sistem (basis data + berkas unggahan) ke disk server dan Google Drive,
// terjadwal harian atau atas permintaan (docs/endpoints/07-web-admin.md §6.1.7).
//
// Backup mencakup SEMUA farm, jadi tabel backups tidak ber-farm_id dan isinya tidak pernah disajikan lewat API.
package backup

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

const (
	keepDays     = 14 // salinan basis data di server; foto disimpan sekali dan tidak dihapus
	scheduleHour = 2  // WIB
	scheduleTime = "02:00"
	listLimit    = 30

	statusQueued    = "queued"
	statusSucceeded = "succeeded"
	statusPartial   = "partial"
	statusFailed    = "failed"

	driveSent   = "sent"
	driveFailed = "failed"
	driveOff    = "off"
)

// Settings adalah konfigurasi dari lingkungan. Dir kosong = backup tidak aktif. Tujuan Drive di sini mengalahkan yang
// diisi lewat web (tabel backup_drive).
type Settings struct {
	Dir         string // AFMS_BACKUP_DIR
	UploadDir   string // AFMS_UPLOAD_DIR (sumber foto/bukti)
	DriveURL    string // AFMS_BACKUP_DRIVE_URL: web app deploy/drive-penerima.gs; kosong = tanpa Drive
	DriveSecret string // AFMS_BACKUP_DRIVE_SECRET
	SealKey     []byte // AFMS_FILE_SIGNING_KEY: penyandi kunci Drive di basis data; kosong = tidak bisa diisi lewat web
}

func (s Settings) enabled() bool { return s.Dir != "" }
func (s Settings) drive() bool   { return s.DriveURL != "" && s.DriveSecret != "" }

// PasswordCheck memastikan password pemanggil (modul umum).
type PasswordCheck func(ctx context.Context, p *auth.Principal, current string) error

// Backup adalah satu baris riwayat.
type Backup struct {
	ID, Trigger, Status        string
	RequestedByID, RequestedBy *string
	CreatedAt                  time.Time
	FinishedAt                 *time.Time
	DatabaseFile               *string
	DatabaseSize, PhotoSize    *int64
	PhotoCount, NewPhotoCount  *int
	DriveStatus, Message       *string
	LocalAvailable             bool
}

// Overview adalah isi halaman Backup.
type Overview struct {
	Enabled, DriveEnabled, IsRunning bool
	DriveSource                      *string // "server" | "app"
	LastSuccessAt                    *time.Time
	Items                            []Backup
}

// Service melayani halaman Backup; pekerjaannya sendiri dijalankan Worker.
type Service struct {
	db       *db.DB
	set      Settings
	password PasswordCheck
}

// NewService membuat layanan.
func NewService(d *db.DB, set Settings, password PasswordCheck) *Service {
	return &Service{db: d, set: set, password: password}
}

const selectBackup = `SELECT b.id::text, b.trigger, b.status, b.requested_by::text, u.display_name, b.created_at, b.finished_at,
	b.database_file, b.database_size, b.photo_size, b.photo_count, b.new_photo_count, b.drive_status, b.message
	FROM backups b LEFT JOIN users u ON u.id = b.requested_by`

// List mengembalikan status dan riwayat terakhir.
func (s *Service) List(ctx context.Context) (*Overview, error) {
	q := s.db.Q(ctx)
	o := &Overview{Enabled: s.set.enabled()}
	if o.Enabled {
		source, err := driveSource(ctx, q, s.set)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		o.DriveSource, o.DriveEnabled = source, source != nil
	}
	if err := q.QueryRow(ctx, `SELECT max(finished_at) FILTER (WHERE status = 'succeeded'), coalesce(bool_or(status IN ('queued', 'running')), false) FROM backups`).
		Scan(&o.LastSuccessAt, &o.IsRunning); err != nil {
		return nil, apperr.Internal(err)
	}
	rows, err := q.Query(ctx, selectBackup+` ORDER BY b.created_at DESC, b.id DESC LIMIT $1`, listLimit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		b, err := s.scan(rows)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		o.Items = append(o.Items, *b)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return o, nil
}

func (s *Service) scan(row interface{ Scan(...any) error }) (*Backup, error) {
	var b Backup
	if err := row.Scan(&b.ID, &b.Trigger, &b.Status, &b.RequestedByID, &b.RequestedBy, &b.CreatedAt, &b.FinishedAt,
		&b.DatabaseFile, &b.DatabaseSize, &b.PhotoSize, &b.PhotoCount, &b.NewPhotoCount, &b.DriveStatus, &b.Message); err != nil {
		return nil, err
	}
	if b.DatabaseFile != nil && s.set.enabled() {
		_, err := os.Stat(filepath.Join(s.set.Dir, dbDir, *b.DatabaseFile))
		b.LocalAvailable = err == nil
	}
	return &b, nil
}

// Create mengantrekan backup manual (dijalankan Worker beberapa detik kemudian).
func (s *Service) Create(ctx context.Context, p *auth.Principal) (*Backup, error) {
	if !s.set.enabled() {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Backup belum diaktifkan di server.") // ⚠ copy usulan
	}
	q, bid := s.db.Q(ctx), id.New()
	tag, err := q.Exec(ctx, `INSERT INTO backups (id, trigger, requested_by) VALUES ($1, 'manual', $2) ON CONFLICT DO NOTHING`, bid, p.UserID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StateConflict("Backup masih berjalan. Tunggu sampai selesai.") // ⚠ copy usulan
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "backup.create", EntityType: "backup", EntityID: bid}); err != nil {
		return nil, apperr.Internal(err)
	}
	b, err := s.scan(q.QueryRow(ctx, selectBackup+` WHERE b.id = $1`, bid))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return b, nil
}
