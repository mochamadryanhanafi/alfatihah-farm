package umum

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/secret"
)

// Kode email dan login pertama (docs/endpoints/01-inti-umum.md §5.23–§5.24).
const (
	purposeFirstLogin     = "first_login"
	purposeChangePassword = "change_password"

	codeTTL         = 10 * time.Minute
	codeCooldown    = time.Minute
	codesPerHour    = 5
	codeMaxAttempts = 5
	codeLabel       = "afms-email-code-v1"

	// ⚠ copy usulan
	msgCodeRequired = "Masukkan kode yang dikirim ke email Anda."
	msgCodeWrong    = "Kode salah. Periksa lagi email Anda."
	msgCodeExpired  = "Kode sudah tidak berlaku. Minta kode baru."
)

// AccountMailer mengirim email akun (port; dirakit di internal/app).
type AccountMailer interface {
	SendCode(ctx context.Context, toEmail, toName, code string, expires time.Time) error
	PasswordChanged(ctx context.Context, toEmail, toName string) error // lewat antrean, dalam transaksi pemanggil
}

// codeUser adalah pemanggil beserta kewajiban verifikasinya saat ini.
type codeUser struct {
	id, name, email, hash    string
	mustChange, codeRequired bool
}

func (s *Service) codeUser(ctx context.Context, userID string) (*codeUser, error) {
	var u codeUser
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT u.id::text, u.name, u.email, u.password_hash,
			u.must_change_password AND coalesce(es.tested_at IS NOT NULL AND es.require_first_login, false),
			coalesce(es.tested_at IS NOT NULL AND es.require_change_code, false)
		FROM users u LEFT JOIN email_settings es ON true WHERE u.id = $1`, userID).
		Scan(&u.id, &u.name, &u.email, &u.hash, &u.mustChange, &u.codeRequired)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.Unauthenticated()
		}
		return nil, apperr.Internal(err)
	}
	return &u, nil
}

// SentCode adalah hasil pengiriman kode (tanpa kodenya).
type SentCode struct {
	EmailMasked string
	ExpiresAt   time.Time
}

// SendEmailCode mengirim kode 6 digit ke email pemanggil.
func (s *Service) SendEmailCode(ctx context.Context, p *auth.Principal, purpose string) (*SentCode, error) {
	if p.SessionID == "" { // token API
		return nil, apperr.Forbidden()
	}
	if purpose != purposeFirstLogin && purpose != purposeChangePassword {
		var v apperr.Validation
		v.Add("purpose", apperr.FieldInvalid, "Tujuan kode tidak valid.") // ⚠ copy usulan
		return nil, v.Err()
	}
	// Permintaan bersamaan dari akun yang sama antre di sini, supaya batas kirim tidak bisa dilewati.
	if _, err := s.db.Q(ctx).Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('email_code:' || $1, 0))`, p.UserID); err != nil {
		return nil, apperr.Internal(err)
	}
	u, err := s.codeUser(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if s.mailer == nil || (purpose == purposeFirstLogin && !u.mustChange) || (purpose == purposeChangePassword && !u.codeRequired) {
		return nil, apperr.StateConflict("Kode email tidak diperlukan untuk akun ini.") // ⚠ copy usulan
	}

	// Kode dicatat lewat pool (autocommit) sebelum dikirim: bila email gagal, permintaan ini di-rollback, tetapi jeda
	// kirimnya tetap berlaku sehingga server email tidak dibanjiri.
	now, pool := s.now(), s.db.Pool()
	var recent int
	var last, oldest *time.Time
	if err := pool.QueryRow(ctx, `SELECT count(*), max(created_at), min(created_at) FROM email_codes WHERE user_id = $1 AND created_at > $2`,
		u.id, now.Add(-time.Hour)).Scan(&recent, &last, &oldest); err != nil {
		return nil, apperr.Internal(err)
	}
	if last != nil && now.Sub(*last) < codeCooldown {
		return nil, codeLimited(last.Add(codeCooldown).Sub(now), "Kode baru saja dikirim. Tunggu sebentar sebelum meminta lagi.")
	}
	if recent >= codesPerHour {
		return nil, codeLimited(oldest.Add(time.Hour).Sub(now), "Terlalu banyak permintaan kode. Coba lagi nanti.")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	cid, code, expires := id.New(), fmt.Sprintf("%06d", n), now.Add(codeTTL)
	hash, err := secret.Fingerprint(s.codeKey, codeLabel, cid+":"+code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO email_codes (id, user_id, purpose, email, code_hash, created_at, expires_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		cid, u.id, purpose, u.email, hash, now, expires); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.mailer.SendCode(ctx, u.email, u.name, code, expires); err != nil {
		return nil, apperr.EmailFailed("Email gagal dikirim. Coba lagi beberapa saat lagi, atau hubungi admin farm.").Wrap(err) // ⚠ copy usulan
	}
	return &SentCode{EmailMasked: maskEmail(u.email), ExpiresAt: expires}, nil
}

func codeLimited(wait time.Duration, msg string) error {
	e := apperr.RateLimited(max(1, int(wait.Seconds())+1))
	e.Message = msg
	return e
}

// useCode memeriksa dan menghabiskan kode terbaru. Percobaan dihitung lewat pool agar tetap tercatat walau permintaannya
// ditolak; penghabisan ikut transaksi permintaan, dan hanya satu permintaan yang bisa berhasil.
func (s *Service) useCode(ctx context.Context, u *codeUser, purpose, code string) error {
	fail := func(msg string) error {
		var v apperr.Validation
		v.Add("email_code", apperr.FieldInvalid, msg)
		return v.Err()
	}
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return fail(msgCodeWrong)
	}
	now := s.now()
	var cid, hash string
	var attempts int
	err := s.db.Pool().QueryRow(ctx, `UPDATE email_codes SET attempts = attempts + 1
		WHERE id = (SELECT id FROM email_codes WHERE user_id = $1 AND purpose = $2 ORDER BY created_at DESC LIMIT 1)
			AND consumed_at IS NULL AND expires_at > $3 AND attempts < $4 AND lower(email) = lower($5)
		RETURNING id::text, code_hash, attempts`, u.id, purpose, now, codeMaxAttempts, u.email).Scan(&cid, &hash, &attempts)
	if db.IsNoRows(err) {
		return fail(msgCodeExpired)
	}
	if err != nil {
		return apperr.Internal(err)
	}
	got, err := secret.Fingerprint(s.codeKey, codeLabel, cid+":"+code)
	if err != nil {
		return apperr.Internal(err)
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(hash)) != 1 {
		if attempts >= codeMaxAttempts {
			return fail(msgCodeExpired)
		}
		return fail(msgCodeWrong)
	}
	tag, err := s.db.Q(ctx).Exec(ctx, `UPDATE email_codes SET consumed_at = $2 WHERE id = $1 AND consumed_at IS NULL`, cid, now)
	if err != nil {
		return apperr.Internal(err)
	}
	if tag.RowsAffected() != 1 {
		return fail(msgCodeExpired)
	}
	return nil
}

// CompleteFirstLogin mengganti password sementara setelah email terbukti milik pemanggil.
func (s *Service) CompleteFirstLogin(ctx context.Context, p *auth.Principal, code, next string) error {
	if p.SessionID == "" {
		return apperr.Forbidden()
	}
	u, err := s.codeUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !u.mustChange {
		return apperr.StateConflict("Akun ini tidak perlu verifikasi login pertama.") // ⚠ copy usulan
	}
	var v apperr.Validation
	v.Check(strings.TrimSpace(code) != "", "email_code", apperr.FieldRequired, msgCodeRequired)
	checkNewPassword(&v, next)
	if err := v.Err(); err != nil {
		return err
	}
	// Kode diperiksa lebih dulu, supaya endpoint ini tidak bisa dipakai menebak password sementara.
	if err := s.useCode(ctx, u, purposeFirstLogin, code); err != nil {
		return err
	}
	if same, err := auth.VerifyPassword(u.hash, next); err != nil {
		return apperr.Internal(err)
	} else if same { // penghabisan kode ikut batal, jadi kode yang sama masih bisa dipakai
		v.Add("new_password", apperr.FieldInvalid, "Password baru harus berbeda dari password saat ini.")
		return v.Err()
	}
	if err := s.storePassword(ctx, p, u, next, true); err != nil {
		return err
	}
	if _, err := s.db.Q(ctx).Exec(ctx, `UPDATE user_invitations SET revoked_at = $2 WHERE user_id = $1 AND consumed_at IS NULL AND revoked_at IS NULL`, u.id, s.now()); err != nil {
		return apperr.Internal(err)
	}
	if err := audit.Write(ctx, s.db.Q(ctx), audit.Entry{Action: "account.first_login", EntityType: "user", EntityID: u.id}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func maskEmail(e string) string {
	at := strings.LastIndexByte(e, '@')
	if at <= 0 {
		return "***"
	}
	return e[:1] + "***" + e[at:]
}
