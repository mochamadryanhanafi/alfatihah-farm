// Package email mengirim email sistem (undangan, tautan kata sandi, kode verifikasi, pemberitahuan) lewat satu akun SMTP
// yang diatur di web (docs/endpoints/07-web-admin.md §6.1.8).
//
//	email.go    — pengaturan pengirim dan sakelar
//	smtp.go     — sambungan ke server email
//	message.go  — isi email
//	outbox.go   — antrean latar belakang dengan coba ulang
//	handler.go  — HTTP
package email

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/ratelimit"
	"afms-api/internal/platform/secret"
)

const (
	passwordLabel = "afms-email-password-v1"
	testRateMax   = 5
)

var (
	// Nama domain penuh saja: alamat IP dan nama pendek (nama container di jaringan internal) tidak lolos.
	hostFormat = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

	// ErrInactive: pengirim belum diatur atau belum terbukti dengan email percobaan.
	ErrInactive = errors.New("email: pengiriman belum aktif")
)

// PasswordCheck memastikan password pemanggil (port; dirakit di internal/app).
type PasswordCheck func(ctx context.Context, p *auth.Principal, current string) error

// Settings adalah konfigurasi server; isinya tidak bisa diubah lewat web.
type Settings struct {
	SealKey   []byte // AFMS_FILE_SIGNING_KEY
	WebURL    string // alamat web untuk tautan; kosong = tautan tidak dikirim lewat email
	Transport Transport
}

// LinkReady: alamat web diketahui, jadi tautan di email bisa dibuka.
func (s Settings) LinkReady() bool {
	return strings.HasPrefix(s.WebURL, "https://") || strings.HasPrefix(s.WebURL, "http://")
}

type Service struct {
	db       *db.DB
	set      Settings
	password PasswordCheck
	limiter  *ratelimit.Limiter
	now      func() time.Time
}

func NewService(d *db.DB, set Settings, password PasswordCheck) *Service {
	return &Service{db: d, set: set, password: password, limiter: ratelimit.New(nil), now: time.Now}
}

func (s *Service) LinkReady() bool { return s.set.LinkReady() }

// Overview adalah pengaturan tanpa password.
type Overview struct {
	Configured, Active, LinkReady        bool
	Host, Username                       string
	Port                                 int
	SenderEmail, SenderName              string
	TestedAt, LastSentAt, LastErrorAt    *time.Time
	LastError                            *string
	RequireFirstLogin, RequireChangeCode bool
	FirstLoginPending                    int
}

func (s *Service) Get(ctx context.Context) (*Overview, error) {
	o := &Overview{LinkReady: s.set.LinkReady()}
	q := s.db.Q(ctx)
	err := q.QueryRow(ctx, `SELECT host, port, username, sender_email, sender_name, tested_at, last_sent_at, last_error, last_error_at,
		require_first_login, require_change_code FROM email_settings`).Scan(&o.Host, &o.Port, &o.Username, &o.SenderEmail, &o.SenderName,
		&o.TestedAt, &o.LastSentAt, &o.LastError, &o.LastErrorAt, &o.RequireFirstLogin, &o.RequireChangeCode)
	if err != nil && !db.IsNoRows(err) {
		return nil, apperr.Internal(err)
	}
	o.Configured, o.Active = err == nil, o.TestedAt != nil
	if err := q.QueryRow(ctx, `SELECT count(*) FROM users WHERE is_active AND NOT password_pending AND must_change_password`).Scan(&o.FirstLoginPending); err != nil {
		return nil, apperr.Internal(err)
	}
	return o, nil
}

// Active melaporkan apakah email sudah terbukti bisa dikirim.
func (s *Service) Active(ctx context.Context) (bool, error) {
	var ok bool
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM email_settings WHERE tested_at IS NOT NULL)`).Scan(&ok)
	return ok, err
}

// FirstLoginRequired: sakelar login pertama menyala dan berlaku.
func (s *Service) FirstLoginRequired(ctx context.Context) (bool, error) {
	var ok bool
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM email_settings WHERE tested_at IS NOT NULL AND require_first_login)`).Scan(&ok)
	return ok, err
}

// UpdateInput adalah isian PUT /v1/settings/email.
type UpdateInput struct {
	Host            string `json:"host"`
	Port            int    `json:"port"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	SenderEmail     string `json:"sender_email"`
	SenderName      string `json:"sender_name"`
	CurrentPassword string `json:"current_password"`
}

// Update mengganti akun pengirim. Email dianggap belum aktif sampai percobaan berikutnya berhasil.
func (s *Service) Update(ctx context.Context, p *auth.Principal, in UpdateInput) error {
	in.Host = strings.ToLower(strings.TrimSpace(in.Host))
	in.Username, in.SenderName = strings.TrimSpace(in.Username), strings.TrimSpace(in.SenderName)
	in.SenderEmail = strings.ToLower(strings.TrimSpace(in.SenderEmail))
	if in.Host == "smtp.gmail.com" { // Google menampilkan App Password berkelompok dengan spasi
		in.Password = strings.ReplaceAll(in.Password, " ", "")
	}
	q := s.db.Q(ctx)
	var host, username string
	var port int
	var sealed []byte
	err := q.QueryRow(ctx, `SELECT host, port, username, sealed_password FROM email_settings`).Scan(&host, &port, &username, &sealed)
	if err != nil && !db.IsNoRows(err) {
		return apperr.Internal(err)
	}
	// Password lama tidak boleh ikut terkirim ke server lain: pemanggil bisa mengarahkannya ke server miliknya.
	keepPassword := err == nil && in.Password == "" && in.Host == host && in.Port == port && in.Username == username
	if keepPassword {
		_, oerr := secret.Open(s.set.SealKey, passwordLabel, sealed)
		keepPassword = oerr == nil
	}

	var v apperr.Validation // ⚠ semua copy usulan
	v.Check(len(in.Host) <= 253 && hostFormat.MatchString(in.Host), "host", apperr.FieldInvalid, "Nama server email tidak valid.")
	v.Check(in.Port == 465 || in.Port == 587 || in.Port == 2525, "port", apperr.FieldInvalid, "Port harus 465, 587, atau 2525.")
	v.Check(in.Username != "" && len(in.Username) <= 254, "username", apperr.FieldRequired, "Username wajib diisi.")
	v.Check((keepPassword || in.Password != "") && len(in.Password) <= 256, "password", apperr.FieldRequired, "Password email wajib diisi.")
	v.Check(validAddress(in.SenderEmail), "sender_email", apperr.FieldInvalid, "Format email tidak valid.")
	v.Check(in.SenderName != "" && utf8.RuneCountInString(in.SenderName) <= 100 && strings.IndexFunc(in.SenderName, unicode.IsControl) < 0,
		"sender_name", apperr.FieldRequired, "Nama pengirim wajib diisi.")
	v.Check(in.CurrentPassword != "", "current_password", apperr.FieldRequired, "Password saat ini wajib diisi.")
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.password(ctx, p, in.CurrentPassword); err != nil {
		return err
	}
	if !keepPassword {
		sealed, err = secret.Seal(s.set.SealKey, passwordLabel, []byte(in.Password))
		if errors.Is(err, secret.ErrNoKey) {
			return apperr.Unprocessable(apperr.CodeOutOfRange, "Kunci penyimpanan belum diatur di server.") // ⚠ copy usulan
		}
		if err != nil {
			return apperr.Internal(err)
		}
	}
	if _, err := q.Exec(ctx, `INSERT INTO email_settings (host, port, username, sealed_password, sender_email, sender_name, revision, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (only_row) DO UPDATE SET host = EXCLUDED.host, port = EXCLUDED.port, username = EXCLUDED.username,
			sealed_password = EXCLUDED.sealed_password, sender_email = EXCLUDED.sender_email, sender_name = EXCLUDED.sender_name,
			revision = EXCLUDED.revision, tested_at = NULL, last_error = NULL, last_error_at = NULL,
			updated_by = EXCLUDED.updated_by, updated_at = now()`,
		in.Host, in.Port, in.Username, sealed, in.SenderEmail, in.SenderName, id.New(), p.UserID); err != nil {
		return apperr.Internal(err)
	}
	return s.audit(ctx, "email.update", nil)
}

// UpdatePolicy menyalakan atau mematikan sakelar keamanan akun.
func (s *Service) UpdatePolicy(ctx context.Context, p *auth.Principal, firstLogin, changeCode *bool, currentPassword string) error {
	var v apperr.Validation
	v.Check(currentPassword != "", "current_password", apperr.FieldRequired, "Password saat ini wajib diisi.")
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.password(ctx, p, currentPassword); err != nil {
		return err
	}
	q := s.db.Q(ctx)
	var active, oldFirst, oldCode bool
	err := q.QueryRow(ctx, `SELECT tested_at IS NOT NULL, require_first_login, require_change_code FROM email_settings FOR UPDATE`).Scan(&active, &oldFirst, &oldCode)
	if err != nil && !db.IsNoRows(err) {
		return apperr.Internal(err)
	}
	newFirst, newCode := oldFirst, oldCode
	if firstLogin != nil {
		newFirst = *firstLogin
	}
	if changeCode != nil {
		newCode = *changeCode
	}
	if !active && ((newFirst && !oldFirst) || (newCode && !oldCode)) {
		return apperr.StateConflict("Kirim email percobaan sampai berhasil sebelum menyalakan ini.") // ⚠ copy usulan
	}
	changes := map[string]any{}
	if newFirst != oldFirst {
		changes["require_first_login"] = map[string]any{"old": oldFirst, "new": newFirst}
	}
	if newCode != oldCode {
		changes["require_change_code"] = map[string]any{"old": oldCode, "new": newCode}
	}
	if len(changes) == 0 {
		return nil
	}
	if _, err := q.Exec(ctx, `UPDATE email_settings SET require_first_login = $1, require_change_code = $2, updated_by = $3, updated_at = now()`,
		newFirst, newCode, p.UserID); err != nil {
		return apperr.Internal(err)
	}
	return s.audit(ctx, "email.update_policy", changes)
}

func (s *Service) audit(ctx context.Context, action string, changes map[string]any) error {
	if err := audit.Write(ctx, s.db.Q(ctx), audit.Entry{Action: action, EntityType: "email", Changes: changes}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// SendTest mengirim email percobaan; keberhasilannya mengaktifkan email.
func (s *Service) SendTest(ctx context.Context, p *auth.Principal, to string) error {
	if wait := s.limiter.Hit(p.UserID, testRateMax); wait > 0 {
		return apperr.RateLimited(wait)
	}
	to = strings.ToLower(strings.TrimSpace(to))
	if to == "" {
		if err := s.db.Q(ctx).QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, p.UserID).Scan(&to); err != nil {
			return apperr.Internal(err)
		}
	}
	var v apperr.Validation
	v.Check(validAddress(to), "to", apperr.FieldInvalid, "Format email tidak valid.")
	if err := v.Err(); err != nil {
		return err
	}
	acc, err := s.account(ctx)
	if errors.Is(err, ErrInactive) {
		return apperr.StateConflict("Simpan pengaturan email dulu.") // ⚠ copy usulan
	}
	if err == nil {
		err = s.deliver(ctx, acc, testMessage(to, p.Name))
	}
	if err != nil {
		return failure(err)
	}
	// Hanya mengesahkan pengaturan yang benar-benar dicoba (revision), bukan yang disimpan orang lain di sela pengiriman.
	tag, err := s.db.Pool().Exec(ctx, `UPDATE email_settings SET tested_at = $2 WHERE revision = $1`, acc.revision, s.now())
	if err != nil {
		return apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.StaleVersion()
	}
	return nil
}

// Failure memetakan galat kirim ke 422 email_failed dengan sebab yang aman ditampilkan.
func failure(err error) error {
	var se *SendError
	if errors.As(err, &se) {
		return apperr.EmailFailed(se.Message)
	}
	return apperr.Internal(err)
}

// account adalah akun pengirim siap pakai.
type account struct {
	host, username, password string
	port                     int
	senderEmail, senderName  string
	revision                 string
	tested                   bool
}

// account memuat akun pengirim; ErrInactive bila belum disimpan. Dibaca lewat pool karena hasil kirim juga dicatat di luar
// transaksi permintaan.
func (s *Service) account(ctx context.Context) (*account, error) {
	var a account
	var sealed []byte
	err := s.db.Pool().QueryRow(ctx, `SELECT host, port, username, sealed_password, sender_email, sender_name, revision::text, tested_at IS NOT NULL FROM email_settings`).
		Scan(&a.host, &a.port, &a.username, &sealed, &a.senderEmail, &a.senderName, &a.revision, &a.tested)
	if db.IsNoRows(err) {
		return nil, ErrInactive
	}
	if err != nil {
		return nil, err
	}
	plain, err := secret.Open(s.set.SealKey, passwordLabel, sealed)
	if err != nil {
		// Kunci server berganti. Email dimatikan sekaligus, supaya sakelar verifikasi tidak mengunci semua orang.
		se := &SendError{Kind: kindSettings, Message: "Kunci server sudah berubah. Isi ulang password email."} // ⚠ copy usulan
		s.record(ctx, a.revision, se)
		if _, err := s.db.Pool().Exec(ctx, `UPDATE email_settings SET tested_at = NULL WHERE revision = $1`, a.revision); err != nil {
			return nil, err
		}
		return nil, se
	}
	a.password = string(plain)
	return &a, nil
}

// Send mengirim sekarang juga. ErrInactive bila email belum aktif; *SendError bila server email menolak.
func (s *Service) Send(ctx context.Context, m Message) error {
	a, err := s.account(ctx)
	if err != nil {
		return err
	}
	if !a.tested {
		return ErrInactive
	}
	return s.deliver(ctx, a, m)
}

func (s *Service) deliver(ctx context.Context, a *account, m Message) error {
	err := s.set.Transport.send(ctx, a, m, s.now())
	s.record(ctx, a.revision, err)
	return err
}

// record mencatat hasil kirim terakhir untuk halaman Email. Sengaja lewat pool: permintaan yang gagal di-rollback, tetapi
// sebab gagalnya harus tetap terbaca. Log hanya memuat jenis galat, tanpa alamat.
func (s *Service) record(ctx context.Context, revision string, sendErr error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var err error
	var se *SendError
	switch {
	case sendErr == nil:
		_, err = s.db.Pool().Exec(ctx, `UPDATE email_settings SET last_sent_at = $2, last_error = NULL, last_error_at = NULL WHERE revision = $1`, revision, s.now())
	case errors.As(sendErr, &se):
		slog.WarnContext(ctx, "email: gagal terkirim", "jenis", se.Kind)
		_, err = s.db.Pool().Exec(ctx, `UPDATE email_settings SET last_error = $2, last_error_at = $3 WHERE revision = $1`, revision, se.Message, s.now())
	}
	if err != nil {
		slog.ErrorContext(ctx, "email: mencatat hasil kirim gagal", "err", err)
	}
}

func validAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 {
		return false
	}
	for _, r := range s {
		if r <= ' ' || r > '~' {
			return false
		}
	}
	return strings.Contains(s[strings.LastIndexByte(s, '@')+1:], ".")
}
