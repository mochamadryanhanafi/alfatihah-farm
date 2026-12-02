package app

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// MinBootstrapPasswordLen adalah panjang minimum kata sandi admin pertama.
const MinBootstrapPasswordLen = 12

// BootstrapInput adalah isian untuk menyiapkan instalasi produksi yang masih kosong.
type BootstrapInput struct {
	FarmName  string // nama farm pertama
	ShortName string // nama pendek farm (bawaan: FarmName)
	AdminName string
	Email     string
	Password  string
}

// BootstrapResult melaporkan apa yang benar-benar dibuat (perintah ini idempoten).
type BootstrapResult struct {
	FarmCreated  bool
	RoleCreated  bool
	AdminCreated bool
}

// Validate memeriksa isian; galat berisi semua masalah sekaligus.
func (in BootstrapInput) Validate() error {
	var problems []string
	if strings.TrimSpace(in.FarmName) == "" {
		problems = append(problems, "nama farm kosong (AFMS_BOOTSTRAP_FARM_NAME)")
	}
	if strings.TrimSpace(in.AdminName) == "" {
		problems = append(problems, "nama admin kosong (AFMS_BOOTSTRAP_ADMIN_NAME)")
	}
	if a, err := mail.ParseAddress(strings.TrimSpace(in.Email)); err != nil || a.Address != strings.TrimSpace(in.Email) {
		problems = append(problems, "email admin tidak valid (AFMS_BOOTSTRAP_ADMIN_EMAIL)")
	}
	if utf8.RuneCountInString(in.Password) < MinBootstrapPasswordLen {
		problems = append(problems, fmt.Sprintf("kata sandi admin minimal %d karakter (AFMS_BOOTSTRAP_ADMIN_PASSWORD)", MinBootstrapPasswordLen))
	}
	if len(problems) > 0 {
		return errors.New("bootstrap: " + strings.Join(problems, "; "))
	}
	return nil
}

// Bootstrap menyiapkan instalasi produksi yang kosong: satu farm, peran Super Admin (izin `*`), dan satu akun
// admin. Tidak ada data contoh dan tidak ada kredensial bawaan. Aman dijalankan ulang:
//   - farm dengan nama yang sama tidak dibuat dua kali;
//   - akun dengan email yang sama TIDAK ditimpa (kata sandi lama tetap) — ganti kata sandi lewat aplikasi;
//   - keanggotaan admin pada farm dipastikan aktif dengan peran Super Admin.
//
// Peran lain (Farm Manager, ABK, Finance, …) dibuat admin lewat web (/v1/roles), karena izinnya keputusan produk.
func Bootstrap(ctx context.Context, d *db.DB, in BootstrapInput) (BootstrapResult, error) {
	var res BootstrapResult
	if err := in.Validate(); err != nil {
		return res, err
	}
	farmName := strings.TrimSpace(in.FarmName)
	short := strings.TrimSpace(in.ShortName)
	if short == "" {
		short = farmName
	}
	email := strings.TrimSpace(in.Email)
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return res, err
	}
	err = d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)

		var farmID string
		err := q.QueryRow(ctx, `SELECT id FROM farms WHERE lower(name) = lower($1) ORDER BY created_at LIMIT 1`, farmName).Scan(&farmID)
		switch {
		case err == nil:
		case errors.Is(err, db.ErrNoRows):
			farmID = id.New()
			if _, err := q.Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, $2, $3)`, farmID, farmName, short); err != nil {
				return err
			}
			res.FarmCreated = true
		default:
			return err
		}

		var roleID string
		err = q.QueryRow(ctx, `SELECT id FROM roles WHERE code = 'super_admin'`).Scan(&roleID)
		switch {
		case err == nil:
		case errors.Is(err, db.ErrNoRows):
			roleID = id.New()
			if _, err := q.Exec(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web, is_builtin, home_variant)
				VALUES ($1, 'super_admin', 'Super Admin', true, true, 'super_admin')`, roleID); err != nil {
				return err
			}
			res.RoleCreated = true
		default:
			return err
		}
		// Super Admin selalu memegang `*` (idempoten).
		if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, '*') ON CONFLICT DO NOTHING`, roleID); err != nil {
			return err
		}

		var userID string
		err = q.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = lower($1)`, email).Scan(&userID)
		switch {
		case err == nil:
		case errors.Is(err, db.ErrNoRows):
			userID = id.New()
			if _, err := q.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`,
				userID, strings.TrimSpace(in.AdminName), email, hash); err != nil {
				return err
			}
			res.AdminCreated = true
		default:
			return err
		}

		_, err = q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)
			ON CONFLICT (farm_id, user_id) DO UPDATE SET role_id = EXCLUDED.role_id, is_active = true`, farmID, userID, roleID)
		return err
	})
	if err != nil {
		return res, fmt.Errorf("bootstrap: %w", err)
	}
	return res, nil
}
