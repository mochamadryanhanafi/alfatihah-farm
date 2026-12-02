package admincore

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// Izin role.
const (
	PermRoleView   = "role.view"
	PermRoleManage = "role.manage"
)

// builtinRoleCodes adalah role bawaan: tidak boleh dihapus/diganti kodenya; super_admin tidak boleh diubah sama sekali.
var builtinRoleCodes = []string{"super_admin", "farm_manager", "abk", "finance", "management", "cold_storage", "auditor"}

const superAdminCode = "super_admin"

var homeVariants = map[string]bool{"super_admin": true, "manager": true, "finance": true, "staff": true, "cold_storage": true}

var roleCodeRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,29}$`)

// Role adalah satu peran (berlingkup organisasi, WA-3).
type Role struct {
	ID              string
	Code            string
	Name            string
	Description     *string
	IsSystem        bool
	HomeVariant     string
	CanManageOnWeb  bool
	UserCount       int
	PermissionCount int
	Permissions     []string // hanya detail
	Version         int
}

// RolePatch adalah isian POST dan PATCH /v1/roles (Version dipakai PATCH).
type RolePatch struct {
	Version        *int          `json:"version"`
	Name           Opt[string]   `json:"name"`
	Code           Opt[string]   `json:"code"`
	Description    Opt[string]   `json:"description"`
	Permissions    Opt[[]string] `json:"permissions"`
	HomeVariant    Opt[string]   `json:"home_variant"`
	CanManageOnWeb Opt[bool]     `json:"can_manage_on_web"`
}

// RoleAllowedActions = izin pemanggil × status role.
func RoleAllowedActions(p *auth.Principal, r *Role) []string {
	acts := []string{}
	if !p.Can(PermRoleManage) {
		return acts
	}
	if r.Code != superAdminCode {
		acts = append(acts, "edit")
	}
	if !r.IsSystem && r.UserCount == 0 {
		acts = append(acts, "delete")
	}
	return acts
}

// ListRoles — GET /v1/roles.
func (s *Service) ListRoles(ctx context.Context, p *auth.Principal, q string) ([]Role, error) {
	roles, err := s.st.listRoles(ctx, strings.TrimSpace(q))
	return roles, internal(err)
}

// GetRole — GET /v1/roles/{id}.
func (s *Service) GetRole(ctx context.Context, p *auth.Principal, roleID string) (*Role, error) {
	if !id.Valid(roleID) {
		return nil, apperr.NotFound()
	}
	r, err := s.st.role(ctx, roleID, false)
	if err != nil {
		return nil, internal(err)
	}
	if r == nil {
		return nil, apperr.NotFound()
	}
	return r, nil
}

func slugCode(name string) string {
	var b strings.Builder
	prevUnderscore := true
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			prevUnderscore = false
		case !prevUnderscore:
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	return strings.Trim(b.String(), "_")
}

// validatePermissions memeriksa daftar izin; hanya yang ada di `check` yang diuji batas eskalasinya
// (nil = semua).
func validatePermissions(v *apperr.Validation, p *auth.Principal, roleCode string, perms []string, check map[string]bool) {
	for i, perm := range perms {
		field := fmt.Sprintf("permissions.%d", i)
		perm = strings.TrimSpace(perm)
		switch {
		case !validPermission(perm):
			v.Add(field, apperr.FieldNotFound, fmt.Sprintf("Izin %q tidak dikenal.", perm))
		case perm == "*" && roleCode != superAdminCode:
			v.Add(field, apperr.FieldNotAllowed, `Izin "*" hanya boleh untuk role super_admin.`)
		case (check == nil || check[perm]) && !covers(p.Permissions, perm):
			v.Add(field, apperr.FieldNotAllowed, fmt.Sprintf("Anda tidak dapat memberi izin yang tidak Anda miliki: %s.", perm))
		}
	}
}

// CreateRole — POST /v1/roles.
func (s *Service) CreateRole(ctx context.Context, p *auth.Principal, in RolePatch) (*Role, error) {
	var v apperr.Validation
	name := strings.TrimSpace(in.Name.Value)
	switch {
	case in.Name.Null || name == "":
		v.Add("name", apperr.FieldRequired, "Nama role wajib diisi.")
	case runes(name) > 60:
		v.Add("name", apperr.FieldTooLong, "Nama role maksimal 60 karakter.")
	}
	code := strings.TrimSpace(in.Code.Value)
	if !in.Code.Set || in.Code.Null || code == "" {
		code = slugCode(name)
	}
	if name != "" && !roleCodeRe.MatchString(code) {
		v.Add("code", apperr.FieldInvalid, "Kode role tidak valid.")
	}
	desc := (*string)(nil)
	if in.Description.Set && !in.Description.Null {
		d := strings.TrimSpace(in.Description.Value)
		if runes(d) > 200 {
			v.Add("description", apperr.FieldTooLong, "Deskripsi terlalu panjang.")
		}
		desc = nilIfEmpty(d)
	}
	var perms []string
	if !in.Permissions.Set || in.Permissions.Null {
		v.Add("permissions", apperr.FieldRequired, "Hak akses wajib diisi.")
	} else {
		validatePermissions(&v, p, code, in.Permissions.Value, nil)
		perms = normalizePermissions(in.Permissions.Value)
	}
	if !in.HomeVariant.Set || in.HomeVariant.Null || !homeVariants[in.HomeVariant.Value] {
		v.Add("home_variant", apperr.FieldRequired, "Pilih tampilan beranda.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	canWeb := in.CanManageOnWeb.Set && !in.CanManageOnWeb.Null && in.CanManageOnWeb.Value
	r := &Role{ID: id.New(), Code: code, Name: name, Description: desc, HomeVariant: in.HomeVariant.Value, CanManageOnWeb: canWeb, Version: 1, Permissions: perms}
	if dup, err := s.st.roleNameTaken(ctx, name, ""); err != nil {
		return nil, internal(err)
	} else if dup {
		return nil, apperr.Duplicate("Nama role sudah dipakai.")
	}
	if dup, err := s.st.roleCodeTaken(ctx, code); err != nil {
		return nil, internal(err)
	} else if dup {
		return nil, apperr.Duplicate("Kode role sudah dipakai.")
	}
	if err := s.st.insertRole(ctx, r); err != nil {
		return nil, internal(err)
	}
	r.PermissionCount = len(perms)
	if err := s.writeAudit(ctx, "role.create", "role", r.ID, name, "", map[string]any{
		"name": map[string]any{"old": nil, "new": name}, "code": map[string]any{"old": nil, "new": code},
		"permissions.added": map[string]any{"old": nil, "new": perms},
	}); err != nil {
		return nil, internal(err)
	}
	return r, nil
}

// UpdateRole — PATCH /v1/roles/{id}.
func (s *Service) UpdateRole(ctx context.Context, p *auth.Principal, roleID string, in RolePatch) (*Role, error) {
	if err := requireVersion(in.Version); err != nil {
		return nil, err
	}
	if !id.Valid(roleID) {
		return nil, apperr.NotFound()
	}
	r, err := s.st.role(ctx, roleID, true)
	if err != nil {
		return nil, internal(err)
	}
	if r == nil {
		return nil, apperr.NotFound()
	}
	if r.Code == superAdminCode {
		return nil, newErr(409, codeSystemProtected, "Role bawaan Super Admin tidak dapat diubah.")
	}
	if r.Version != *in.Version {
		return nil, apperr.StaleVersion()
	}
	old := *r
	cur := *r
	var v apperr.Validation
	if in.Name.Set {
		n := strings.TrimSpace(in.Name.Value)
		switch {
		case in.Name.Null || n == "":
			v.Add("name", apperr.FieldRequired, "Nama role wajib diisi.")
		case runes(n) > 60:
			v.Add("name", apperr.FieldTooLong, "Nama role maksimal 60 karakter.")
		default:
			cur.Name = n
		}
	}
	if in.Code.Set && (in.Code.Null || strings.TrimSpace(in.Code.Value) != r.Code) {
		if r.IsSystem {
			return nil, newErr(409, codeSystemProtected, "Kode role bawaan tidak dapat diganti.")
		}
		v.Add("code", apperr.FieldNotAllowed, "Kode role tidak dapat diubah.")
	}
	if in.Description.Set {
		if in.Description.Null {
			cur.Description = nil
		} else {
			d := strings.TrimSpace(in.Description.Value)
			if runes(d) > 200 {
				v.Add("description", apperr.FieldTooLong, "Deskripsi terlalu panjang.")
			} else {
				cur.Description = nilIfEmpty(d)
			}
		}
	}
	if in.HomeVariant.Set {
		if in.HomeVariant.Null || !homeVariants[in.HomeVariant.Value] {
			v.Add("home_variant", apperr.FieldRequired, "Pilih tampilan beranda.")
		} else {
			cur.HomeVariant = in.HomeVariant.Value
		}
	}
	if in.CanManageOnWeb.Set && !in.CanManageOnWeb.Null {
		cur.CanManageOnWeb = in.CanManageOnWeb.Value
	}
	var added, removed []string
	if in.Permissions.Set {
		if in.Permissions.Null {
			v.Add("permissions", apperr.FieldRequired, "Hak akses wajib diisi.")
		} else {
			had := map[string]bool{}
			for _, x := range r.Permissions {
				had[x] = true
			}
			// Batas eskalasi hanya berlaku untuk izin yang DITAMBAHKAN; mempertahankan izin lama tidak "memberi".
			check := map[string]bool{}
			for _, x := range in.Permissions.Value {
				if x = strings.TrimSpace(x); !had[x] {
					check[x] = true
				}
			}
			validatePermissions(&v, p, r.Code, in.Permissions.Value, check)
			cur.Permissions = normalizePermissions(in.Permissions.Value)
			now := map[string]bool{}
			for _, x := range cur.Permissions {
				now[x] = true
				if !had[x] {
					added = append(added, x)
				}
			}
			for _, x := range r.Permissions {
				if !now[x] {
					removed = append(removed, x)
				}
			}
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if cur.Name != r.Name {
		if dup, err := s.st.roleNameTaken(ctx, cur.Name, r.ID); err != nil {
			return nil, internal(err)
		} else if dup {
			return nil, apperr.Duplicate("Nama role sudah dipakai.")
		}
	}
	ok, err := s.st.updateRole(ctx, &cur, in.Permissions.Set && !in.Permissions.Null, *in.Version)
	if err != nil {
		return nil, internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	cur.Version = *in.Version + 1
	cur.PermissionCount = len(cur.Permissions)
	changes := diffFlat(map[string]any{"name": old.Name, "description": deref(old.Description), "home_variant": old.HomeVariant, "can_manage_on_web": old.CanManageOnWeb},
		map[string]any{"name": cur.Name, "description": deref(cur.Description), "home_variant": cur.HomeVariant, "can_manage_on_web": cur.CanManageOnWeb})
	if len(added) > 0 {
		changes["permissions.added"] = map[string]any{"old": nil, "new": added}
	}
	if len(removed) > 0 {
		changes["permissions.removed"] = map[string]any{"old": removed, "new": nil}
	}
	if err := s.writeAudit(ctx, "role.update", "role", r.ID, cur.Name, "", changes); err != nil {
		return nil, internal(err)
	}
	return &cur, nil
}

// DeleteRole — DELETE /v1/roles/{id}.
func (s *Service) DeleteRole(ctx context.Context, p *auth.Principal, roleID string) error {
	if !id.Valid(roleID) {
		return apperr.NotFound()
	}
	r, err := s.st.role(ctx, roleID, true) // FOR UPDATE: menunggu/ditunggu penugasan role bersamaan
	if err != nil {
		return internal(err)
	}
	if r == nil {
		return apperr.NotFound()
	}
	if r.IsSystem {
		return newErr(409, codeSystemProtected, "Role bawaan sistem tidak dapat dihapus.")
	}
	if r.UserCount > 0 {
		return newErr(409, codeInUse, fmt.Sprintf("Role masih dipakai %d user. Pindahkan user lebih dulu.", r.UserCount))
	}
	if err := s.st.deleteRole(ctx, r.ID); err != nil {
		return internal(err)
	}
	return internal(s.writeAudit(ctx, "role.delete", "role", r.ID, r.Name, "", map[string]any{
		"name": map[string]any{"old": r.Name, "new": nil},
	}))
}

// --- katalog izin ----------------------------------------------------------------------------

// CatalogAction adalah satu sel matriks.
type CatalogAction struct {
	Key        string
	Permission string
	Label      string
	Grantable  bool
}

// CatalogModule adalah satu baris matriks.
type CatalogModule struct {
	Module   string
	Label    string
	Wildcard string
	Actions  []CatalogAction
}

// Catalog — GET /v1/permissions: grantable = pemanggil memegang izin itu (batas eskalasi).
func (s *Service) Catalog(p *auth.Principal) ([]CatalogModule, int) {
	return catalogFor(p.Permissions)
}

func catalogFor(held rbac.Set) ([]CatalogModule, int) {
	out := make([]CatalogModule, 0, len(catalog))
	n := 0
	for _, m := range catalog {
		cm := CatalogModule{Module: m.Module, Label: m.Label, Wildcard: m.Module + ".*"}
		for _, a := range m.Actions {
			perm := m.Module + "." + a.Key
			cm.Actions = append(cm.Actions, CatalogAction{Key: a.Key, Permission: perm, Label: a.Label, Grantable: held.Can(perm)})
			n++
		}
		out = append(out, cm)
	}
	return out, n
}
