package umum

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Batas validasi profil & password (docs/endpoints/01-inti-umum.md §5.6–§5.7).
const (
	maxNameLen     = 100
	minPasswordLen = 8
	maxPasswordLen = 128

	passwordMaxAttempts = 5
	passwordWindow      = time.Minute
)

// ProfileInput adalah isian PATCH /v1/me. Field yang tidak dikirim tidak berubah.
type ProfileInput struct {
	Version  *int // wajib
	Name     Opt[string]
	Phone    Opt[string] // null/kosong = hapus
	Language Opt[string] // id | en
}

// UpdateProfile mengubah profil pemanggil dengan kunci optimistik `version`. Mengembalikan galat validasi
// (semua field sekaligus), 409 stale_version, atau nil bila berhasil (respons `Me` ditulis handler).
func (s *Service) UpdateProfile(ctx context.Context, p *auth.Principal, in ProfileInput) error {
	var v apperr.Validation
	v.Check(in.Version != nil, "version", apperr.FieldRequired, "Field version wajib diisi.")

	var sets []string
	var args []any
	arg := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)+2)) // $1 = id, $2 = version
	}
	var changed []string

	if in.Name.Set {
		name := ""
		if !in.Name.Null {
			name = strings.TrimSpace(in.Name.Value)
		}
		switch {
		case name == "":
			v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
		case utf8.RuneCountInString(name) > maxNameLen:
			v.Add("name", apperr.FieldTooLong, "Nama maksimal 100 karakter.")
		default:
			arg("name", name)
			changed = append(changed, "name")
		}
	}
	if in.Phone.Set {
		phone := ""
		if !in.Phone.Null {
			phone = strings.TrimSpace(in.Phone.Value)
		}
		if phone != "" && !validPhone(phone) {
			v.Add("phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
		} else {
			var val any
			if phone != "" {
				val = phone
			}
			arg("phone", val)
			changed = append(changed, "phone")
		}
	}
	if in.Language.Set {
		if in.Language.Null || (in.Language.Value != "id" && in.Language.Value != "en") {
			v.Add("language", apperr.FieldInvalid, "Bahasa tidak didukung.")
		} else {
			arg("language", in.Language.Value)
			changed = append(changed, "language")
		}
	}
	if err := v.Err(); err != nil {
		return err
	}

	q := s.db.Q(ctx)
	if len(sets) == 0 { // tanpa perubahan: hanya periksa versi
		var cur int
		if err := q.QueryRow(ctx, `SELECT version FROM users WHERE id = $1`, p.UserID).Scan(&cur); err != nil {
			if db.IsNoRows(err) {
				return apperr.Unauthenticated()
			}
			return apperr.Internal(err)
		}
		if cur != *in.Version {
			return staleProfile()
		}
		return nil
	}
	tag, err := q.Exec(ctx, `UPDATE users SET `+strings.Join(sets, ", ")+`, version = version + 1, updated_at = now()
		WHERE id = $1 AND version = $2`, append([]any{p.UserID, *in.Version}, args...)...)
	if err != nil {
		return apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return staleProfile()
	}
	// Audit tanpa nilai (nama/telepon adalah data pribadi): hanya daftar field yang berubah.
	if err := audit.Write(ctx, q, audit.Entry{Action: "account.update_profile", EntityType: "user", EntityID: p.UserID,
		Changes: map[string]any{"fields": changed}}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func staleProfile() *apperr.Error {
	return &apperr.Error{Status: http.StatusConflict, Code: apperr.CodeStaleVersion,
		Message: "Data profil sudah diubah di tempat lain. Muat ulang, lalu coba lagi."}
}

// validPhone: hanya angka, spasi, dan '+' (hanya di awal); 8–15 digit.
func validPhone(s string) bool {
	digits := 0
	for i, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == ' ':
		case r == '+' && i == 0:
		default:
			return false
		}
	}
	return digits >= 8 && digits <= 15
}

// ChangePassword mengganti password pemanggil. Berhasil → semua sesi LAIN pengguna dicabut (sesi pemanggil
// tetap). Pembatas laju: 5 percobaan/menit per pengguna → 429. code = kode email bila sakelarnya menyala.
func (s *Service) ChangePassword(ctx context.Context, p *auth.Principal, current, next, code string) error {
	u, err := s.codeUser(ctx, p.UserID)
	if err != nil {
		return err
	}
	var v apperr.Validation
	v.Check(current != "", "current_password", apperr.FieldRequired, "Password saat ini wajib diisi.")
	checkNewPassword(&v, next)
	v.Check(!u.codeRequired || strings.TrimSpace(code) != "", "email_code", apperr.FieldRequired, msgCodeRequired)
	if err := v.Err(); err != nil {
		return err
	}

	if err := s.confirmPassword(ctx, p, current); err != nil {
		return err
	}
	q := s.db.Q(ctx)
	if next == current {
		v.Add("new_password", apperr.FieldInvalid, "Password baru harus berbeda dari password saat ini.")
		return v.Err()
	}
	if u.codeRequired {
		if err := s.useCode(ctx, u, purposeChangePassword, code); err != nil {
			return err
		}
	}
	if err := s.storePassword(ctx, p, u, next, u.codeRequired); err != nil {
		return err
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "account.change_password", EntityType: "user", EntityID: p.UserID}); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func checkNewPassword(v *apperr.Validation, next string) {
	switch n := utf8.RuneCountInString(next); {
	case n < minPasswordLen:
		v.Add("new_password", apperr.FieldTooSmall, "Password minimal 8 karakter.")
	case n > maxPasswordLen:
		v.Add("new_password", apperr.FieldTooLong, "Password maksimal 128 karakter.") // ⚠ copy usulan (kontrak hanya menyebut 8–128)
	}
}

// storePassword menyimpan password pilihan pemilik akun, mencabut sesi lain, dan memberi tahu lewat email.
func (s *Service) storePassword(ctx context.Context, p *auth.Principal, u *codeUser, next string, verified bool) error {
	q := s.db.Q(ctx)
	hash, err := auth.HashPassword(next)
	if err != nil {
		return apperr.Internal(err)
	}
	if _, err := q.Exec(ctx, `UPDATE users SET password_hash = $2, must_change_password = false,
		email_verified_at = CASE WHEN $3 THEN $4 ELSE email_verified_at END, updated_at = now() WHERE id = $1`, u.id, hash, verified, s.now()); err != nil {
		return apperr.Internal(err)
	}
	if _, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL`, u.id, p.SessionID); err != nil {
		return apperr.Internal(err)
	}
	if s.mailer != nil {
		if err := s.mailer.PasswordChanged(ctx, u.email, u.name); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

// ConfirmPassword memastikan password pemanggil sebelum tindakan sensitif di modul lain. Galat dan batas laju sama
// dengan ganti password (field current_password; 5 percobaan/menit → 429).
func ConfirmPassword(ctx context.Context, d *db.DB, p *auth.Principal, current string) error {
	return (&Service{db: d, now: time.Now}).confirmPassword(ctx, p, current)
}

func (s *Service) confirmPassword(ctx context.Context, p *auth.Principal, current string) error {
	if wait, err := s.passwordThrottle(ctx, p.UserID); err != nil {
		return err
	} else if wait > 0 {
		return apperr.RateLimited(wait)
	}
	var hash string
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, p.UserID).Scan(&hash); err != nil {
		if db.IsNoRows(err) {
			return apperr.Unauthenticated()
		}
		return apperr.Internal(err)
	}
	ok, err := auth.VerifyPassword(hash, current)
	if err != nil {
		return apperr.Internal(err)
	}
	if !ok {
		var v apperr.Validation
		v.Add("current_password", apperr.FieldInvalid, "Password saat ini salah.")
		return v.Err()
	}
	return nil
}

// passwordThrottle mengembalikan sisa detik tunggu (>0) bila percobaan sudah ≥ batas dalam jendela; selain itu
// mencatat percobaan ini. Pencatatan SENGAJA lewat pool (autocommit), bukan transaksi permintaan: permintaan yang
// berakhir 422 (password salah) di-rollback, dan percobaan itu tidak boleh ikut hilang.
func (s *Service) passwordThrottle(ctx context.Context, userID string) (int, error) {
	now := s.now()
	var n int
	var oldest *time.Time
	if err := s.db.Pool().QueryRow(ctx, `SELECT count(*), min(attempted_at) FROM password_change_attempts
		WHERE user_id = $1 AND attempted_at > $2`, userID, now.Add(-passwordWindow)).Scan(&n, &oldest); err != nil {
		return 0, apperr.Internal(err)
	}
	if n >= passwordMaxAttempts {
		wait := 1
		if oldest != nil {
			if w := int((passwordWindow - now.Sub(*oldest)).Seconds()); w > wait {
				wait = w
			}
		}
		return wait, nil
	}
	if _, err := s.db.Pool().Exec(ctx, `INSERT INTO password_change_attempts (user_id, attempted_at) VALUES ($1, $2)`, userID, now); err != nil {
		return 0, apperr.Internal(err)
	}
	// Bersihkan baris lama (>1 hari) secara oportunistik.
	_, _ = s.db.Pool().Exec(ctx, `DELETE FROM password_change_attempts WHERE user_id = $1 AND attempted_at < $2`, userID, now.Add(-24*time.Hour))
	return 0, nil
}

// --- web-links --------------------------------------------------------------------

// WebLink adalah satu kartu Kelola di Web (AFMS-906).
type WebLink struct {
	Key       string
	IsAllowed bool
	URL       string // kosong bila tidak diizinkan
}

var webLinkCatalog = []struct {
	key, perm, path string
}{
	{"master_data", "master.manage", "/master"},
	{"users_access", "user.manage", "/pengguna"},  // ⚠ izin usulan P-3
	{"audit_trail", "audit.view", "/audit-trail"}, // ⚠ izin usulan P-3
	{"import_excel", "import.manage", "/import"},  // ⚠ izin usulan P-3
	{"period_close", "period.manage", "/tutup-periode"},
	{"document_templates", "template.manage", "/template-dokumen"}, // ⚠ izin usulan P-3
	{"system_settings", "system.manage", "/pengaturan"},            // ⚠ izin usulan P-3
}

// WebLinks mengembalikan 7 kartu berurutan. 403 bila peran di farm aktif tidak boleh mengelola di web.
func (s *Service) WebLinks(ctx context.Context, p *auth.Principal) ([]WebLink, error) {
	var canManage bool
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT r.can_manage_on_web FROM farm_members fm JOIN roles r ON r.id = fm.role_id
		WHERE fm.farm_id = $1 AND fm.user_id = $2 AND fm.is_active`, p.FarmID, p.UserID).Scan(&canManage)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.FarmForbidden()
		}
		return nil, apperr.Internal(err)
	}
	if !canManage {
		return nil, apperr.Forbidden()
	}
	out := make([]WebLink, 0, len(webLinkCatalog))
	for _, c := range webLinkCatalog {
		allowed := p.Can(c.perm)
		// Kontrak §3.13: audit_trail "peran management / super-admin" — super_admin sudah tercakup `*`;
		// management belum punya daftar izin resmi (P-1/P-3), jadi kode peran dipakai sebagai cadangan.
		if c.key == "audit_trail" && p.RoleCode == "management" {
			allowed = true
		}
		l := WebLink{Key: c.key, IsAllowed: allowed}
		if allowed {
			l.URL = s.settings.WebURL + c.path
		}
		out = append(out, l)
	}
	return out, nil
}
