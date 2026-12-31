package identity

import (
	"context"
	"time"

	"afms-api/internal/platform/db"
)

// Postgres adalah Repo identity di PostgreSQL (tabel users, farms, roles, farm_members, sessions).
type Postgres struct{ d *db.DB }

func NewPostgres(d *db.DB) *Postgres { return &Postgres{d: d} }

const userCols = `u.id, u.name, u.display_name, u.email, coalesce(u.phone, ''), u.password_hash, u.is_active, u.language, u.version,
	u.must_change_password AND EXISTS (SELECT 1 FROM email_settings es WHERE es.tested_at IS NOT NULL AND es.require_first_login),
	EXISTS (SELECT 1 FROM email_settings es WHERE es.tested_at IS NOT NULL AND es.require_change_code)`

func (p *Postgres) UserByEmail(ctx context.Context, email string) (*User, error) {
	return p.loadUser(ctx, `SELECT `+userCols+` FROM users u WHERE lower(u.email) = lower($1)`, email)
}

func (p *Postgres) UserByID(ctx context.Context, id string) (*User, error) {
	return p.loadUser(ctx, `SELECT `+userCols+` FROM users u WHERE u.id = $1`, id)
}

func (p *Postgres) loadUser(ctx context.Context, sql string, arg string) (*User, error) {
	q := p.d.Q(ctx)
	var u User
	err := q.QueryRow(ctx, sql, arg).Scan(&u.ID, &u.Name, &u.DisplayName, &u.Email, &u.Phone, &u.PasswordHash, &u.Active, &u.Language, &u.Version,
		&u.MustChangePassword, &u.PasswordCodeRequired)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT f.id, f.name, f.short_name, coalesce(f.location, ''), r.code, r.label, r.can_manage_on_web,
		       coalesce(array_agg(rp.permission ORDER BY rp.permission) FILTER (WHERE rp.permission IS NOT NULL), '{}'),
		       coalesce(fm.employee_id::text, '')
		FROM farm_members fm
		JOIN farms f ON f.id = fm.farm_id AND f.is_active
		JOIN roles r ON r.id = fm.role_id
		LEFT JOIN role_permissions rp ON rp.role_id = r.id
		WHERE fm.user_id = $1 AND fm.is_active
		GROUP BY f.id, f.name, f.short_name, f.location, r.code, r.label, r.can_manage_on_web, fm.employee_id
		ORDER BY f.name`, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m Membership
		var perms []string
		var emp string
		if err := rows.Scan(&m.FarmID, &m.FarmName, &m.FarmShortName, &m.FarmLocation, &m.RoleCode, &m.RoleLabel, &m.CanManageOnWeb, &perms, &emp); err != nil {
			return nil, err
		}
		m.Permissions = perms
		if u.EmployeeID == "" {
			u.EmployeeID = emp // TODO: ABK per farm (Membership belum membawa employee)
		}
		u.Memberships = append(u.Memberships, m)
	}
	return &u, rows.Err()
}

func (p *Postgres) UpdateUser(ctx context.Context, u *User) error {
	_, err := p.d.Q(ctx).Exec(ctx, `UPDATE users SET name = $2, display_name = $3, phone = NULLIF($4, ''), language = $5, version = $6, updated_at = now() WHERE id = $1`,
		u.ID, u.Name, u.DisplayName, u.Phone, u.Language, u.Version)
	return err
}

func (p *Postgres) CreateSession(ctx context.Context, s *Session) error {
	_, err := p.d.Q(ctx).Exec(ctx, `INSERT INTO sessions (id, user_id, access_hash, access_expires_at, refresh_hash, refresh_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, s.ID, s.UserID, s.AccessHash, s.AccessExpiresAt, s.RefreshHash, s.RefreshExpiresAt)
	return err
}

const sessionCols = `id, user_id, access_hash, access_expires_at, refresh_hash, refresh_expires_at,
	coalesce(prev_access_hash, ''), prev_access_until, revoked_at`

func scanSession(row interface{ Scan(...any) error }) (*Session, error) {
	var s Session
	var until *time.Time
	if err := row.Scan(&s.ID, &s.UserID, &s.AccessHash, &s.AccessExpiresAt, &s.RefreshHash, &s.RefreshExpiresAt, &s.PrevAccessHash, &until, &s.RevokedAt); err != nil {
		return nil, err
	}
	if until != nil {
		s.PrevAccessUntil = *until
	}
	return &s, nil
}

func (p *Postgres) SessionByAccessHash(ctx context.Context, hash string) (*Session, error) {
	s, err := scanSession(p.d.Q(ctx).QueryRow(ctx, `SELECT `+sessionCols+` FROM sessions WHERE access_hash = $1 OR prev_access_hash = $1`, hash))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

// SessionByRefreshHash mencocokkan refresh token aktif (reused=false) atau yang sudah dirotasi (reused=true).
func (p *Postgres) SessionByRefreshHash(ctx context.Context, hash string) (*Session, bool, error) {
	q := p.d.Q(ctx)
	reused := false
	s, err := scanSession(q.QueryRow(ctx, `SELECT `+sessionCols+` FROM sessions WHERE refresh_hash = $1`, hash))
	if err != nil {
		if !db.IsNoRows(err) {
			return nil, false, err
		}
		s, err = scanSession(q.QueryRow(ctx, `SELECT `+sessionCols+` FROM sessions WHERE id = (SELECT session_id FROM session_refresh_history WHERE hash = $1)`, hash))
		if err != nil {
			if db.IsNoRows(err) {
				return nil, false, nil
			}
			return nil, false, err
		}
		reused = true
	}
	rows, err := q.Query(ctx, `SELECT hash, rotated_at FROM session_refresh_history WHERE session_id = $1 ORDER BY rotated_at DESC LIMIT $2`, s.ID, maxPrevRefresh)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var r RotatedHash
		if err := rows.Scan(&r.Hash, &r.At); err != nil {
			return nil, false, err
		}
		s.PrevRefresh = append([]RotatedHash{r}, s.PrevRefresh...) // lama → baru
	}
	return s, reused, rows.Err()
}

func (p *Postgres) UpdateSession(ctx context.Context, s *Session) error {
	q := p.d.Q(ctx)
	var prevAccess, until any
	if s.PrevAccessHash != "" {
		prevAccess, until = s.PrevAccessHash, s.PrevAccessUntil
	}
	if _, err := q.Exec(ctx, `UPDATE sessions SET access_hash = $2, access_expires_at = $3, refresh_hash = $4, refresh_expires_at = $5,
		prev_access_hash = $6, prev_access_until = $7, revoked_at = $8 WHERE id = $1`,
		s.ID, s.AccessHash, s.AccessExpiresAt, s.RefreshHash, s.RefreshExpiresAt, prevAccess, until, s.RevokedAt); err != nil {
		return err
	}
	for _, r := range s.PrevRefresh {
		if _, err := q.Exec(ctx, `INSERT INTO session_refresh_history (hash, session_id, rotated_at) VALUES ($1, $2, $3) ON CONFLICT (hash) DO NOTHING`,
			r.Hash, s.ID, r.At); err != nil {
			return err
		}
	}
	return nil
}

// RevokeUserSessions SENGAJA memakai pool (autocommit), bukan transaksi permintaan: pencabutan karena pemakaian
// ulang refresh token terjadi pada permintaan yang berakhir 401 → transaksinya di-rollback, dan pencabutan
// tidak boleh ikut hilang.
func (p *Postgres) RevokeUserSessions(ctx context.Context, userID string, at time.Time) error {
	_, err := p.d.Pool().Exec(ctx, `UPDATE sessions SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`, userID, at)
	return err
}
