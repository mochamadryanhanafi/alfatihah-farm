package backup

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"regexp"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Tujuan backup menerima seluruh basis data semua farm. Alamat yang boleh diisi lewat web karena itu dibatasi ke Apps
// Script (juga mencegah server dipakai memanggil alamat internal), dan menggantinya memerlukan password pemanggil.
var (
	appsScriptURL = regexp.MustCompile(`^https://script\.google\.com/(a/macros/[a-z0-9.-]+|macros)/s/[A-Za-z0-9_-]+/exec$`)
	secretFormat  = regexp.MustCompile(`^[A-Za-z0-9]{32,128}$`)
)

// SetDrive menyimpan tujuan Google Drive.
func (s *Service) SetDrive(ctx context.Context, p *auth.Principal, url, secret, currentPassword string) error {
	if !s.set.enabled() {
		return apperr.Unprocessable(apperr.CodeOutOfRange, "Backup belum diaktifkan di server.")
	}
	if s.set.drive() {
		return apperr.StateConflict("Google Drive sudah diatur di server.") // ⚠ copy usulan
	}
	url, secret = strings.TrimSpace(url), strings.TrimSpace(secret)
	var v apperr.Validation
	v.Check(appsScriptURL.MatchString(url), "url", apperr.FieldInvalid, "Alamat harus dari Google Apps Script dan berakhiran /exec.") // ⚠ copy usulan
	v.Check(secretFormat.MatchString(secret), "secret", apperr.FieldInvalid, "Kunci harus 32–128 huruf atau angka.")                  // ⚠ copy usulan
	v.Check(currentPassword != "", "current_password", apperr.FieldRequired, "Password saat ini wajib diisi.")
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.password(ctx, p, currentPassword); err != nil {
		return err
	}
	sealed, err := seal(s.set.SealKey, secret)
	if err != nil {
		return apperr.Internal(err)
	}
	q := s.db.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO backup_drive (url, sealed_secret, updated_by) VALUES ($1, $2, $3)
		ON CONFLICT (only_row) DO UPDATE SET url = EXCLUDED.url, sealed_secret = EXCLUDED.sealed_secret, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		url, sealed, p.UserID); err != nil {
		return apperr.Internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "backup.set_drive", EntityType: "backup"}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// driveSource: dari mana tujuan Drive berasal; nil = belum dipasang.
func driveSource(ctx context.Context, q db.Querier, set Settings) (*string, error) {
	server, app := "server", "app"
	if set.drive() {
		return &server, nil
	}
	var ok bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM backup_drive)`).Scan(&ok); err != nil || !ok {
		return nil, err
	}
	return &app, nil
}

// loadDrive mengembalikan tujuan yang berlaku; url kosong = belum dipasang.
func loadDrive(ctx context.Context, q db.Querier, set Settings) (url, secret string, err error) {
	if set.drive() {
		return set.DriveURL, set.DriveSecret, nil
	}
	var sealed []byte
	err = q.QueryRow(ctx, `SELECT url, sealed_secret FROM backup_drive`).Scan(&url, &sealed)
	if db.IsNoRows(err) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	if secret, err = unseal(set.SealKey, sealed); err != nil {
		// AFMS_FILE_SIGNING_KEY berganti (mis. pulih di server baru).
		return "", "", errors.Join(&userError{"Kunci Drive tidak bisa dibaca. Isi ulang di halaman Backup."}, err) // ⚠ copy usulan
	}
	return url, secret, nil
}

func sealer(key []byte) (cipher.AEAD, error) {
	if len(key) == 0 {
		return nil, errors.New("backup: AFMS_FILE_SIGNING_KEY kosong")
	}
	// Turunan tersendiri, agar kunci penanda tangan URL tidak dipakai langsung untuk dua tujuan.
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("afms-backup-drive-v1"))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func seal(key []byte, plain string) ([]byte, error) {
	g, err := sealer(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, []byte(plain), nil), nil
}

func unseal(key, sealed []byte) (string, error) {
	g, err := sealer(key)
	if err != nil {
		return "", err
	}
	if len(sealed) < g.NonceSize() {
		return "", errors.New("backup: kunci tersimpan rusak")
	}
	plain, err := g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], nil)
	return string(plain), err
}
