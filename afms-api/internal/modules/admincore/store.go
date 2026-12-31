package admincore

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// store memuat seluruh SQL modul (PostgreSQL). Selalu memakai d.Q(ctx): di dalam transaksi permintaan ia
// menjadi transaksi itu. Hanya menyentuh tabel inti (0001) dan tabel 0700.
type store struct{ d *db.DB }

func sortStrings(s []string) { sort.Strings(s) }

func isEmailUnique(err error) bool { return db.IsUnique(err, "users_email_key") }

func likeArg(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

// --- umum ------------------------------------------------------------------------------------

func (st *store) farmName(ctx context.Context, farmID string) (string, error) {
	var n string
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT name FROM farms WHERE id = $1`, farmID).Scan(&n)
	return n, err
}

func (st *store) farmShortName(ctx context.Context, farmID string) (string, error) {
	var n string
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT short_name FROM farms WHERE id = $1`, farmID).Scan(&n)
	if db.IsNoRows(err) {
		return farmID, nil
	}
	return n, err
}

type uploadInfo struct {
	Purpose     string
	ContentType string
	Size        int64
	StorageKey  string
}

func (st *store) upload(ctx context.Context, farmID, uploadID string) (*uploadInfo, error) {
	if !id.Valid(uploadID) {
		return nil, nil
	}
	var u uploadInfo
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT purpose, content_type, size, storage_key FROM uploads WHERE id = $1 AND farm_id = $2`, uploadID, farmID).
		Scan(&u.Purpose, &u.ContentType, &u.Size, &u.StorageKey)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (st *store) attachUpload(ctx context.Context, farmID, uploadID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE uploads SET attached_at = coalesce(attached_at, now()) WHERE id = $1 AND farm_id = $2`, uploadID, farmID)
	return err
}

func (st *store) dbVersion(ctx context.Context) (string, error) {
	var v string
	if err := st.d.Q(ctx).QueryRow(ctx, `SHOW server_version`).Scan(&v); err != nil {
		return "", err
	}
	if i := strings.IndexByte(v, ' '); i > 0 {
		v = v[:i]
	}
	return v, nil
}

func (st *store) coreCounts(ctx context.Context, farmID string) ([]CountItem, error) {
	q := st.d.Q(ctx)
	var users, expenses, logs int64
	if err := q.QueryRow(ctx, `SELECT
		(SELECT count(DISTINCT user_id) FROM farm_members WHERE farm_id = $1),
		(SELECT count(*) FROM expenses WHERE farm_id = $1),
		(SELECT count(*) FROM audit_log WHERE farm_id = $1)`, farmID).Scan(&users, &expenses, &logs); err != nil {
		return nil, err
	}
	return []CountItem{{"users", "User", users}, {"expenses", "Biaya", expenses}, {"audit_logs", "Audit Trail", logs}}, nil
}

// --- token API -------------------------------------------------------------------------------

func (st *store) lockUser(ctx context.Context, userID string) error {
	var x string
	return st.d.Q(ctx).QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&x)
}

func (st *store) countActiveTokens(ctx context.Context, userID string, today time.Time) (int, error) {
	var n int
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM api_tokens WHERE user_id = $1 AND revoked_at IS NULL
		AND (expires_on IS NULL OR expires_on >= $2)`, userID, today).Scan(&n)
	return n, err
}

func (st *store) insertAPIToken(ctx context.Context, t *APIToken, hash string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `INSERT INTO api_tokens (id, farm_id, user_id, name, prefix, token_hash, created_at, expires_on)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, t.ID, t.FarmID, t.UserID, t.Name, t.Prefix, hash, t.CreatedAt, t.ExpiresOn)
	return err
}

func (st *store) listAPITokens(ctx context.Context, farmID string, today time.Time, q, sort string, limit, offset int) ([]APIToken, int, error) {
	args := []any{farmID, today}
	where := `t.farm_id = $1 AND t.revoked_at IS NULL AND (t.expires_on IS NULL OR t.expires_on >= $2)`
	if q != "" {
		args = append(args, likeArg(q))
		where += fmt.Sprintf(` AND t.name ILIKE $%d`, len(args))
	}
	order := `t.created_at DESC, t.id DESC`
	switch sort {
	case "created_at":
		order = `t.created_at ASC, t.id ASC`
	case "name":
		order = `lower(t.name) ASC, t.id`
	case "-name":
		order = `lower(t.name) DESC, t.id`
	case "-last_used_at":
		order = `t.last_used_at DESC NULLS LAST, t.id DESC`
	}
	var total int
	if err := st.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM api_tokens t WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, offset)
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT t.id, t.name, t.prefix, t.user_id, u.name, t.created_at, t.last_used_at, t.expires_on, f.id, f.name
		FROM api_tokens t JOIN users u ON u.id = t.user_id JOIN farms f ON f.id = t.farm_id
		WHERE `+where+` ORDER BY `+order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []APIToken
	for rows.Next() {
		var t APIToken
		if err := rows.Scan(&t.ID, &t.Name, &t.Prefix, &t.UserID, &t.UserName, &t.CreatedAt, &t.LastUsedAt, &t.ExpiresOn, &t.FarmID, &t.FarmName); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

func (st *store) revokeAPIToken(ctx context.Context, farmID, tokenID, by string) (string, bool, error) {
	var name string
	err := st.d.Q(ctx).QueryRow(ctx, `UPDATE api_tokens SET revoked_at = now(), revoked_by = $3
		WHERE id = $1 AND farm_id = $2 AND revoked_at IS NULL RETURNING name`, tokenID, farmID, by).Scan(&name)
	if err != nil {
		if db.IsNoRows(err) {
			return "", false, nil
		}
		return "", false, err
	}
	return name, true, nil
}

// revokeTokens mencabut token aktif milik user (farmID kosong = semua farm).
func (st *store) revokeTokens(ctx context.Context, userID, farmID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE api_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL AND ($2 = '' OR farm_id::text = $2)`, userID, farmID)
	return err
}

func (st *store) resolveToken(ctx context.Context, hash string, today time.Time) (*TokenOwner, bool, error) {
	var (
		o        TokenOwner
		lastUsed *time.Time
	)
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT t.id, t.user_id, t.farm_id, t.last_used_at FROM api_tokens t
		JOIN users u ON u.id = t.user_id AND u.is_active
		JOIN farm_members fm ON fm.user_id = t.user_id AND fm.farm_id = t.farm_id AND fm.is_active
		WHERE t.token_hash = $1 AND t.revoked_at IS NULL AND (t.expires_on IS NULL OR t.expires_on >= $2)`, hash, today).
		Scan(&o.TokenID, &o.UserID, &o.FarmID, &lastUsed)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if lastUsed == nil || time.Since(*lastUsed) > time.Minute {
		if _, err := st.d.Q(ctx).Exec(ctx, `UPDATE api_tokens SET last_used_at = now() WHERE id = $1`, o.TokenID); err != nil {
			return nil, false, err
		}
	}
	return &o, lastUsed == nil, nil
}

// --- role ------------------------------------------------------------------------------------

const roleSelect = `SELECT r.id, r.code, r.label, r.description, (r.is_builtin OR r.code = ANY($1)), r.home_variant, r.can_manage_on_web, r.version,
	(SELECT count(DISTINCT fm.user_id) FROM farm_members fm WHERE fm.role_id = r.id),
	(SELECT count(*) FROM role_permissions rp WHERE rp.role_id = r.id)
	FROM roles r`

type scanner interface{ Scan(...any) error }

func scanRole(r scanner) (*Role, error) {
	var x Role
	if err := r.Scan(&x.ID, &x.Code, &x.Name, &x.Description, &x.IsSystem, &x.HomeVariant, &x.CanManageOnWeb, &x.Version, &x.UserCount, &x.PermissionCount); err != nil {
		return nil, err
	}
	return &x, nil
}

func (st *store) listRoles(ctx context.Context, q string) ([]Role, error) {
	args := []any{builtinRoleCodes}
	where := ""
	if q != "" {
		args = append(args, likeArg(q))
		where = ` WHERE r.label ILIKE $2`
	}
	rows, err := st.d.Q(ctx).Query(ctx, roleSelect+where+` ORDER BY (r.is_builtin OR r.code = ANY($1)) DESC, lower(r.label)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Role{}
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// role memuat satu role beserta izinnya; forUpdate mengunci barisnya.
func (st *store) role(ctx context.Context, roleID string, forUpdate bool) (*Role, error) {
	sql := roleSelect + ` WHERE r.id = $2`
	if forUpdate {
		sql += ` FOR UPDATE OF r`
	}
	r, err := scanRole(st.d.Q(ctx).QueryRow(ctx, sql, builtinRoleCodes, roleID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if r.Permissions, err = st.rolePermissions(ctx, roleID); err != nil {
		return nil, err
	}
	return r, nil
}

func (st *store) roleByCode(ctx context.Context, code string) (*Role, error) {
	var rid string
	if err := st.d.Q(ctx).QueryRow(ctx, `SELECT id FROM roles WHERE code = $1`, code).Scan(&rid); err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return st.role(ctx, rid, false)
}

func (st *store) rolePermissions(ctx context.Context, roleID string) ([]string, error) {
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT permission FROM role_permissions WHERE role_id = $1 ORDER BY permission`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (st *store) roleIsSuperAdmin(ctx context.Context, roleID string) (bool, error) {
	var ok bool
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT code = 'super_admin' FROM roles WHERE id = $1`, roleID).Scan(&ok)
	if db.IsNoRows(err) {
		return false, nil
	}
	return ok, err
}

func (st *store) roleNameTaken(ctx context.Context, name, exceptID string) (bool, error) {
	var ok bool
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE lower(label) = lower($1) AND id::text <> $2)`, name, exceptID).Scan(&ok)
	return ok, err
}

func (st *store) roleCodeTaken(ctx context.Context, code string) (bool, error) {
	var ok bool
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE code = $1)`, code).Scan(&ok)
	return ok, err
}

func (st *store) setRolePermissions(ctx context.Context, roleID string, perms []string) error {
	q := st.d.Q(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return err
	}
	if len(perms) == 0 {
		return nil
	}
	_, err := q.Exec(ctx, `INSERT INTO role_permissions (role_id, permission) SELECT $1, unnest($2::text[])`, roleID, perms)
	return err
}

func (st *store) insertRole(ctx context.Context, r *Role) error {
	if _, err := st.d.Q(ctx).Exec(ctx, `INSERT INTO roles (id, code, label, description, home_variant, can_manage_on_web, version)
		VALUES ($1, $2, $3, $4, $5, $6, 1)`, r.ID, r.Code, r.Name, r.Description, r.HomeVariant, r.CanManageOnWeb); err != nil {
		return err
	}
	return st.setRolePermissions(ctx, r.ID, r.Permissions)
}

func (st *store) updateRole(ctx context.Context, r *Role, replacePerms bool, expect int) (bool, error) {
	tag, err := st.d.Q(ctx).Exec(ctx, `UPDATE roles SET label = $2, description = $3, home_variant = $4, can_manage_on_web = $5,
		version = version + 1, updated_at = now() WHERE id = $1 AND version = $6`,
		r.ID, r.Name, r.Description, r.HomeVariant, r.CanManageOnWeb, expect)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if replacePerms {
		if err := st.setRolePermissions(ctx, r.ID, r.Permissions); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (st *store) deleteRole(ctx context.Context, roleID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `DELETE FROM roles WHERE id = $1`, roleID)
	return err
}

// --- user ------------------------------------------------------------------------------------

type userRow struct {
	ID, Name, Email, Phone, Language string
	IsActive                         bool
	Status                           string
	LastLogin                        *time.Time
	Version                          int
	EmployeeID                       string
	InvSentAt, InvExpiresAt          *time.Time
	EmailVerifiedAt                  *time.Time
	MustChange                       bool
}

type newUser struct {
	ID, Name, Email, Phone, Language, PasswordHash string
	IsActive, Pending, MustChange                  bool
}

const statusExpr = `CASE WHEN NOT u.is_active THEN 'inactive' WHEN u.password_pending THEN 'invited' ELSE 'active' END`

const userSelect = `SELECT u.id, u.name, u.email, coalesce(u.phone, ''), u.language, u.is_active, ` + statusExpr + `,
	(SELECT max(s.created_at) FROM sessions s WHERE s.user_id = u.id), u.version, coalesce(fm.employee_id::text, ''), inv.created_at, inv.expires_at,
	u.email_verified_at, u.must_change_password
	FROM users u`

const invLateral = ` LEFT JOIN LATERAL (SELECT i.created_at, i.expires_at FROM user_invitations i
	WHERE i.user_id = u.id AND i.consumed_at IS NULL AND i.revoked_at IS NULL ORDER BY i.created_at DESC LIMIT 1) inv ON true`

func scanUserRow(r scanner) (*userRow, error) {
	var x userRow
	if err := r.Scan(&x.ID, &x.Name, &x.Email, &x.Phone, &x.Language, &x.IsActive, &x.Status, &x.LastLogin, &x.Version, &x.EmployeeID, &x.InvSentAt, &x.InvExpiresAt,
		&x.EmailVerifiedAt, &x.MustChange); err != nil {
		return nil, err
	}
	return &x, nil
}

// userRow memuat user yang punya keanggotaan di farm itu; nil bila tidak.
func (st *store) userRow(ctx context.Context, farmID, userID string) (*userRow, error) {
	r, err := scanUserRow(st.d.Q(ctx).QueryRow(ctx, userSelect+` JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1`+invLateral+` WHERE u.id = $2`, farmID, userID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return r, nil
}

// userRowAnywhere memuat user tanpa mensyaratkan keanggotaan di farm itu (ABK dari farm tersebut bila ada).
func (st *store) userRowAnywhere(ctx context.Context, farmID, userID string) (*userRow, error) {
	r, err := scanUserRow(st.d.Q(ctx).QueryRow(ctx, userSelect+` LEFT JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1`+invLateral+` WHERE u.id = $2`, farmID, userID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return r, nil
}

func (st *store) listUsers(ctx context.Context, farmID string, f UserFilter) ([]userRow, int, UserSummary, error) {
	q := st.d.Q(ctx)
	var sum UserSummary
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE `+statusExpr+` = 'active'), count(*) FILTER (WHERE `+statusExpr+` = 'invited'),
		count(*) FILTER (WHERE `+statusExpr+` = 'inactive') FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1`, farmID).
		Scan(&sum.Active, &sum.Invited, &sum.Inactive); err != nil {
		return nil, 0, sum, err
	}
	args := []any{farmID}
	where := ` WHERE true`
	if f.Q != "" {
		args = append(args, likeArg(f.Q))
		where += fmt.Sprintf(` AND (u.name ILIKE $%d OR u.email ILIKE $%[1]d)`, len(args))
	}
	if f.RoleID != "" {
		args = append(args, f.RoleID)
		where += fmt.Sprintf(` AND fm.role_id = $%d`, len(args))
	}
	if len(f.Status) > 0 {
		args = append(args, f.Status)
		where += fmt.Sprintf(` AND `+statusExpr+` = ANY($%d::text[])`, len(args))
	}
	join := ` JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1`
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM users u`+join+where, args...).Scan(&total); err != nil {
		return nil, 0, sum, err
	}
	order := `lower(u.name), u.id`
	if f.Sort == "-last_login_at" {
		order = `(SELECT max(s.created_at) FROM sessions s WHERE s.user_id = u.id) DESC NULLS LAST, u.id`
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := q.Query(ctx, userSelect+join+invLateral+where+` ORDER BY `+order+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rows.Close()
	var out []userRow
	for rows.Next() {
		r, err := scanUserRow(rows)
		if err != nil {
			return nil, 0, sum, err
		}
		out = append(out, *r)
	}
	return out, total, sum, rows.Err()
}

func (st *store) memberships(ctx context.Context, userIDs, farmIDs []string) (map[string][]MembershipView, error) {
	out := map[string][]MembershipView{}
	if len(userIDs) == 0 || len(farmIDs) == 0 {
		return out, nil
	}
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT fm.user_id::text, f.id::text, f.name, r.id::text, r.code, r.label
		FROM farm_members fm JOIN farms f ON f.id = fm.farm_id JOIN roles r ON r.id = fm.role_id
		WHERE fm.user_id = ANY($1::uuid[]) AND fm.farm_id = ANY($2::uuid[]) ORDER BY f.name, f.id`, userIDs, farmIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var uid string
		var m MembershipView
		if err := rows.Scan(&uid, &m.Farm.ID, &m.Farm.Name, &m.Role.ID, &m.Role.Code, &m.Role.Name); err != nil {
			return nil, err
		}
		out[uid] = append(out[uid], m)
	}
	return out, rows.Err()
}

// memberPerms: izin tiap farm tempat user menjadi anggota aktif (farm aktif).
func (st *store) memberPerms(ctx context.Context, userID string) (map[string]rbac.Set, error) {
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT fm.farm_id::text, coalesce(array_agg(rp.permission) FILTER (WHERE rp.permission IS NOT NULL), '{}')
		FROM farm_members fm JOIN farms f ON f.id = fm.farm_id AND f.is_active
		LEFT JOIN role_permissions rp ON rp.role_id = fm.role_id
		WHERE fm.user_id = $1 AND fm.is_active GROUP BY fm.farm_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]rbac.Set{}
	for rows.Next() {
		var farm string
		var perms []string
		if err := rows.Scan(&farm, &perms); err != nil {
			return nil, err
		}
		out[farm] = rbac.NewSet(perms...)
	}
	return out, rows.Err()
}

func (st *store) userFarmPermissions(ctx context.Context, userID, farmID string) ([]string, error) {
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT rp.permission FROM farm_members fm JOIN role_permissions rp ON rp.role_id = fm.role_id
		WHERE fm.user_id = $1 AND fm.farm_id = $2`, userID, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// membershipRoles: farm → role_id seluruh keanggotaan user (semua farm).
func (st *store) membershipRoles(ctx context.Context, userID string) (map[string]string, error) {
	rows, err := st.d.Q(ctx).Query(ctx, `SELECT farm_id::text, role_id::text FROM farm_members WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var f, r string
		if err := rows.Scan(&f, &r); err != nil {
			return nil, err
		}
		out[f] = r
	}
	return out, rows.Err()
}

func (st *store) upsertMembership(ctx context.Context, farmID, userID, roleID, employeeID string) error {
	var emp any
	if employeeID != "" {
		emp = employeeID
	}
	_, err := st.d.Q(ctx).Exec(ctx, `INSERT INTO farm_members (farm_id, user_id, role_id, employee_id) VALUES ($1, $2, $3, $4)
		ON CONFLICT (farm_id, user_id) DO UPDATE SET role_id = EXCLUDED.role_id, is_active = true,
		employee_id = coalesce(EXCLUDED.employee_id, farm_members.employee_id)`, farmID, userID, roleID, emp)
	return err
}

func (st *store) setMembershipEmployee(ctx context.Context, farmID, userID, employeeID string) error {
	var emp any
	if employeeID != "" {
		emp = employeeID
	}
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE farm_members SET employee_id = $3 WHERE farm_id = $1 AND user_id = $2`, farmID, userID, emp)
	return err
}

func (st *store) deleteMembership(ctx context.Context, farmID, userID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `DELETE FROM farm_members WHERE farm_id = $1 AND user_id = $2`, farmID, userID)
	return err
}

func (st *store) insertUser(ctx context.Context, u *newUser) error {
	_, err := st.d.Q(ctx).Exec(ctx, `INSERT INTO users (id, name, display_name, email, phone, password_hash, language, is_active, password_pending, must_change_password)
		VALUES ($1, $2, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9)`, u.ID, u.Name, u.Email, u.Phone, u.PasswordHash, u.Language, u.IsActive, u.Pending, u.MustChange)
	return err
}

func (st *store) emailTaken(ctx context.Context, email, exceptID string) (bool, error) {
	var ok bool
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower($1) AND id::text <> $2)`, email, exceptID).Scan(&ok)
	return ok, err
}

func (st *store) updateUser(ctx context.Context, userID, name, email, phone, lang string, active bool, expect int) (bool, error) {
	tag, err := st.d.Q(ctx).Exec(ctx, `UPDATE users SET name = $2, email = $3, phone = NULLIF($4, ''), language = $5, is_active = $6,
		email_verified_at = CASE WHEN lower(email) = lower($3) THEN email_verified_at END,
		version = version + 1, updated_at = now() WHERE id = $1 AND version = $7`, userID, name, email, phone, lang, active, expect)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// setPassword menetapkan password; temporary = dibuatkan orang lain dan perlu diganti pemiliknya.
func (st *store) setPassword(ctx context.Context, userID, hash string, temporary bool) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE users SET password_hash = $2, password_pending = false, must_change_password = $3, updated_at = now() WHERE id = $1`, userID, hash, temporary)
	return err
}

func (st *store) requirePasswordChange(ctx context.Context, userID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE users SET must_change_password = true, updated_at = now() WHERE id = $1`, userID)
	return err
}

func (st *store) markEmailVerified(ctx context.Context, userID string, at time.Time) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE users SET email_verified_at = $2 WHERE id = $1`, userID, at)
	return err
}

// resetTarget adalah akun aktif untuk lupa password.
type resetTarget struct {
	ID, Name, Email, FarmID string
	Recent                  int // tautan yang diminta sendiri sejak `since`
}

func (st *store) resetTarget(ctx context.Context, email string, since time.Time) (*resetTarget, error) {
	var t resetTarget
	err := st.d.Q(ctx).QueryRow(ctx, `SELECT u.id, u.name, u.email, fm.farm_id,
			(SELECT count(*) FROM user_invitations i WHERE i.user_id = u.id AND i.created_by IS NULL AND i.created_at > $2)
		FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.is_active JOIN farms f ON f.id = fm.farm_id AND f.is_active
		WHERE lower(u.email) = lower($1) AND u.is_active AND NOT u.password_pending ORDER BY fm.farm_id LIMIT 1`, email, since).
		Scan(&t.ID, &t.Name, &t.Email, &t.FarmID, &t.Recent)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &t, err
}

func (st *store) revokeSessions(ctx context.Context, userID, exceptSessionID string) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL AND ($2 = '' OR id::text <> $2)`, userID, exceptSessionID)
	return err
}

// otherActiveSuperAdmins mengunci SEMUA keanggotaan super_admin farm itu (termasuk milik `exceptUser`) lalu menghitung
// super admin aktif lainnya — penguncian membuat dua admin yang saling menonaktifkan tidak lolos bersamaan.
func (st *store) otherActiveSuperAdmins(ctx context.Context, farmID, exceptUser string) (int, error) {
	q := st.d.Q(ctx)
	rows, err := q.Query(ctx, `SELECT fm.user_id FROM farm_members fm JOIN roles r ON r.id = fm.role_id
		WHERE fm.farm_id = $1 AND r.code = 'super_admin' ORDER BY fm.user_id FOR UPDATE OF fm`, farmID)
	if err != nil {
		return 0, err
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var n int
	err = q.QueryRow(ctx, `SELECT count(*) FROM farm_members fm JOIN roles r ON r.id = fm.role_id JOIN users u ON u.id = fm.user_id
		WHERE fm.farm_id = $1 AND r.code = 'super_admin' AND fm.is_active AND u.is_active AND fm.user_id <> $2`, farmID, exceptUser).Scan(&n)
	return n, err
}

// --- undangan --------------------------------------------------------------------------------

type invitationRow struct {
	ID, UserID, FarmID, Purpose, TokenHash, Delivery, CreatedBy string
	CreatedAt, ExpiresAt                                        time.Time
}

type invitationLookup struct {
	ID, UserID, FarmID, Purpose string
	ExpiresAt                   time.Time
	ConsumedAt, RevokedAt       *time.Time
	UserName, UserEmail         string
	UserActive, Pending         bool
	Delivery                    string
}

func (i *invitationLookup) usable(now time.Time) bool {
	return i.ConsumedAt == nil && i.RevokedAt == nil && i.ExpiresAt.After(now) && i.UserActive
}

func (i *invitationLookup) statusLabel() string {
	if i.Pending {
		return StatusInvited
	}
	return StatusActive
}

func (st *store) revokeInvitations(ctx context.Context, userID string, at time.Time) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE user_invitations SET revoked_at = $2 WHERE user_id = $1 AND consumed_at IS NULL AND revoked_at IS NULL`, userID, at)
	return err
}

// revokeEmailedLinks mencabut tautan yang sudah terkirim ke alamat email lama.
func (st *store) revokeEmailedLinks(ctx context.Context, userID string, at time.Time) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE user_invitations SET revoked_at = $2 WHERE user_id = $1 AND delivery = 'email' AND consumed_at IS NULL AND revoked_at IS NULL`, userID, at)
	return err
}

func (st *store) insertInvitation(ctx context.Context, i invitationRow) error {
	_, err := st.d.Q(ctx).Exec(ctx, `INSERT INTO user_invitations (id, user_id, farm_id, purpose, token_hash, delivery, created_by, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::uuid, $8, $9)`, i.ID, i.UserID, i.FarmID, i.Purpose, i.TokenHash, i.Delivery, i.CreatedBy, i.CreatedAt, i.ExpiresAt)
	return err
}

func (st *store) invitationByHash(ctx context.Context, hash string, forUpdate bool) (*invitationLookup, error) {
	sql := `SELECT i.id, i.user_id, i.farm_id, i.purpose, i.expires_at, i.consumed_at, i.revoked_at, u.name, u.email, u.is_active, u.password_pending, i.delivery
		FROM user_invitations i JOIN users u ON u.id = i.user_id WHERE i.token_hash = $1`
	if forUpdate {
		sql += ` FOR UPDATE OF i`
	}
	var x invitationLookup
	err := st.d.Q(ctx).QueryRow(ctx, sql, hash).Scan(&x.ID, &x.UserID, &x.FarmID, &x.Purpose, &x.ExpiresAt, &x.ConsumedAt, &x.RevokedAt, &x.UserName, &x.UserEmail, &x.UserActive, &x.Pending, &x.Delivery)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &x, nil
}

func (st *store) consumeInvitation(ctx context.Context, invID string, at time.Time) error {
	_, err := st.d.Q(ctx).Exec(ctx, `UPDATE user_invitations SET consumed_at = $2 WHERE id = $1`, invID, at)
	return err
}

// --- audit -----------------------------------------------------------------------------------

type auditRow struct {
	ID, UserID, UserName, Action, EntityType string
	EntityID                                 *string
	At                                       time.Time
	Changes                                  []byte
	RequestID                                string
}

const auditSelect = `SELECT a.id, a.created_at, coalesce(a.user_id::text, ''), coalesce(u.name, ''), a.action, a.entity_type, a.entity_id::text, a.changes, coalesce(a.request_id, '')
	FROM audit_log a LEFT JOIN users u ON u.id = a.user_id`

const verbExpr = `regexp_replace(a.action, '^.*\.', '')`

func scanAudit(r scanner) (*auditRow, error) {
	var x auditRow
	if err := r.Scan(&x.ID, &x.At, &x.UserID, &x.UserName, &x.Action, &x.EntityType, &x.EntityID, &x.Changes, &x.RequestID); err != nil {
		return nil, err
	}
	return &x, nil
}

func (st *store) listAudit(ctx context.Context, farmID string, f AuditFilter) ([]auditRow, int, error) {
	args := []any{farmID}
	where := ` WHERE a.farm_id = $1`
	add := func(cond string, v any) {
		args = append(args, v)
		where += strings.ReplaceAll(cond, "$$", fmt.Sprintf("$%d", len(args)))
	}
	if !f.From.IsZero() {
		add(` AND a.created_at >= $$`, f.From)
	}
	if !f.To.IsZero() {
		add(` AND a.created_at < $$`, f.To.AddDate(0, 0, 1))
	}
	if f.ActorID != "" {
		add(` AND a.user_id::text = $$`, f.ActorID)
	}
	if f.Module != "" {
		add(` AND split_part(a.action, '.', 1) = ANY($$::text[])`, f.moduleFilter)
	}
	if len(f.Actions) > 0 {
		args = append(args, auditActions)
		known := len(args)
		add(` AND (CASE WHEN `+verbExpr+fmt.Sprintf(` = ANY($%d::text[]) THEN `, known)+verbExpr+` ELSE 'other' END) = ANY($$::text[])`, f.Actions)
	}
	if f.RecordType != "" {
		add(` AND a.entity_type = $$`, f.RecordType)
	}
	if f.RecordID != "" {
		add(` AND a.entity_id::text = $$`, f.RecordID)
	}
	if f.Q != "" {
		add(` AND (a.changes->>'_label' ILIKE $$ OR u.name ILIKE $$ OR a.changes->>'_reason' ILIKE $$ OR a.action ILIKE $$)`, likeArg(f.Q))
	}
	var total int
	if err := st.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM audit_log a LEFT JOIN users u ON u.id = a.user_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if f.Cursor.ID != "" {
		args = append(args, f.Cursor.T, f.Cursor.ID)
		where += fmt.Sprintf(` AND (a.created_at, a.id) < ($%d, $%d::uuid)`, len(args)-1, len(args))
	}
	args = append(args, f.Limit+1)
	rows, err := st.d.Q(ctx).Query(ctx, auditSelect+where+fmt.Sprintf(` ORDER BY a.created_at DESC, a.id DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []auditRow
	for rows.Next() {
		r, err := scanAudit(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *r)
	}
	return out, total, rows.Err()
}

func (st *store) auditRow(ctx context.Context, farmID, auditID string) (*auditRow, error) {
	r, err := scanAudit(st.d.Q(ctx).QueryRow(ctx, auditSelect+` WHERE a.id = $1 AND a.farm_id = $2`, auditID, farmID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return r, nil
}
