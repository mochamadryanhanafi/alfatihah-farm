package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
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
	// Accounts: satu akun per peran baku (opsional). Kata sandinya dibuat acak dan dikembalikan sekali.
	Accounts []RoleAccount
}

// RoleAccount meminta satu akun untuk satu peran baku (kode peran → email).
type RoleAccount struct {
	RoleCode string
	Email    string
}

// NewAccount adalah akun peran yang BARU dibuat; Password hanya tersedia di sini (tidak disimpan dalam bentuk asli).
type NewAccount struct {
	RoleCode string
	Email    string
	Password string
}

// BootstrapResult melaporkan apa yang benar-benar dibuat (perintah ini idempoten).
type BootstrapResult struct {
	FarmCreated  bool
	RoleCreated  bool
	AdminCreated bool
	NewAccounts  []NewAccount
}

// bootstrapRoleHome memetakan peran baku yang izinnya sudah didefinisikan (RBAC.md §2) ke varian beranda.
// Peran management / cold_storage / auditor SENGAJA tidak ada: izinnya masih keputusan produk terbuka.
var bootstrapRoleHome = map[string]string{"farm_manager": "manager", "abk": "staff", "finance": "finance"}

// ParseRoleAccounts membaca "farm_manager=a@x.id,abk=b@x.id,finance=c@x.id". String kosong = tanpa akun peran.
func ParseRoleAccounts(s string) ([]RoleAccount, error) {
	var out []RoleAccount
	seenRole, seenEmail := map[string]bool{}, map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		code, email, ok := strings.Cut(part, "=")
		code, email = strings.TrimSpace(code), strings.TrimSpace(email)
		if !ok || code == "" || email == "" {
			return nil, fmt.Errorf("bootstrap: format akun peran %q salah; pakai kode_peran=email", part)
		}
		if _, known := bootstrapRoleHome[code]; !known {
			return nil, fmt.Errorf("bootstrap: peran %q tidak didukung; yang tersedia: farm_manager, abk, finance (management/cold_storage/auditor: izin belum diputuskan, buat lewat web)", code)
		}
		if a, err := mail.ParseAddress(email); err != nil || a.Address != email {
			return nil, fmt.Errorf("bootstrap: email untuk peran %s tidak valid", code)
		}
		if seenRole[code] || seenEmail[strings.ToLower(email)] {
			return nil, fmt.Errorf("bootstrap: peran atau email ganda pada %q", part)
		}
		seenRole[code], seenEmail[strings.ToLower(email)] = true, true
		out = append(out, RoleAccount{RoleCode: code, Email: email})
	}
	return out, nil
}

const passwordAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789" // tanpa l, I, O, 0, 1

// randomPassword membuat kata sandi acak 20 karakter (crypto/rand, tanpa bias).
func randomPassword() (string, error) {
	b := make([]byte, 20)
	max := big.NewInt(int64(len(passwordAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = passwordAlphabet[n.Int64()]
	}
	return string(b), nil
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

		if _, err = q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)
			ON CONFLICT (farm_id, user_id) DO UPDATE SET role_id = EXCLUDED.role_id, is_active = true`, farmID, userID, roleID); err != nil {
			return err
		}

		// Akun per peran baku. Peran dibuat HANYA bila belum ada (izin yang sudah diubah admin di web tidak ditimpa);
		// akun yang emailnya sudah ada dilewati (kata sandi tidak diubah, tidak dilaporkan).
		for _, ra := range in.Accounts {
			def := devRoles[ra.RoleCode]
			var rid string
			err := q.QueryRow(ctx, `SELECT id FROM roles WHERE code = $1`, ra.RoleCode).Scan(&rid)
			switch {
			case err == nil:
			case errors.Is(err, db.ErrNoRows):
				rid = id.New()
				if _, err := q.Exec(ctx, `INSERT INTO roles (id, code, label, can_manage_on_web, is_builtin, home_variant)
					VALUES ($1, $2, $3, $4, true, $5)`, rid, ra.RoleCode, def.Label, ra.RoleCode != "abk", bootstrapRoleHome[ra.RoleCode]); err != nil {
					return err
				}
				for _, p := range def.Perms {
					if _, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) VALUES ($1, $2)`, rid, p); err != nil {
						return err
					}
				}
			default:
				return err
			}

			var uid string
			err = q.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = lower($1)`, ra.Email).Scan(&uid)
			switch {
			case err == nil:
				// akun sudah ada: pastikan keanggotaan, tanpa menyentuh kata sandi
			case errors.Is(err, db.ErrNoRows):
				pw, err := randomPassword()
				if err != nil {
					return err
				}
				ph, err := auth.HashPassword(pw)
				if err != nil {
					return err
				}
				uid = id.New()
				if _, err := q.Exec(ctx, `INSERT INTO users (id, name, display_name, email, password_hash) VALUES ($1, $2, $2, $3, $4)`,
					uid, def.Label, ra.Email, ph); err != nil {
					return err
				}
				res.NewAccounts = append(res.NewAccounts, NewAccount{RoleCode: ra.RoleCode, Email: ra.Email, Password: pw})
			default:
				return err
			}
			if _, err := q.Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id) VALUES ($1, $2, $3)
				ON CONFLICT (farm_id, user_id) DO UPDATE SET role_id = EXCLUDED.role_id, is_active = true`, farmID, uid, rid); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("bootstrap: %w", err)
	}
	return res, nil
}
