package admincore

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// Izin user.
const (
	PermUserView     = "user.view"
	PermUserManage   = "user.manage"
	PermEmployeeMng  = "employee.manage"
	invitationTTL    = 7 * 24 * time.Hour
	resetTTL         = 30 * time.Minute // tautan yang diminta sendiri lewat Lupa Password
	resetPerHour     = 3
	forgotRateMax    = 5
	pendingHash      = "!pending" // password_hash akun "Diundang": bukan format hash → login selalu gagal
	setupPath        = "/atur-kata-sandi"
	minPassword      = 8
	maxPassword      = 128
	validateRateMax  = 10
	acceptRateMax    = 5
	invitationInvMsg = "Undangan tidak valid atau sudah kedaluwarsa. Hubungi admin farm."
)

// Kode galat tambahan (docs/endpoints/07 §4) yang belum ada di apperr.
const (
	codeSystemProtected   apperr.Code = "system_protected"
	codeInUse             apperr.Code = "in_use"
	codeInvitationInvalid apperr.Code = "invitation_invalid"
)

func newErr(status int, code apperr.Code, msg string) *apperr.Error {
	return &apperr.Error{Status: status, Code: code, Message: msg}
}

// Status user (enum user_status).
const (
	StatusActive   = "active"
	StatusInvited  = "invited"
	StatusInactive = "inactive"
)

// Ref adalah rujukan {id, name}.
type Ref struct {
	ID   string
	Name string
}

// RoleRef adalah {id, code, name} sebuah role.
type RoleRef struct {
	ID   string
	Code string
	Name string
}

// MembershipView adalah keanggotaan farm pada User.
type MembershipView struct {
	Farm Ref
	Role RoleRef
}

// InvitationInfo adalah undangan aktif akun berstatus Diundang.
type InvitationInfo struct {
	SentAt    time.Time
	ExpiresAt time.Time
}

// UserView adalah User (§5.5).
type UserView struct {
	ID              string
	Name            string
	Email           string
	Phone           *string
	Language        string
	Status          string
	IsActive        bool
	LastLoginAt     *time.Time
	EmailVerifiedAt *time.Time
	MustChange      bool
	Memberships     []MembershipView
	Employee        *Ref
	Invitation      *InvitationInfo
	Version         int
	AllowedActions  []string
}

// InvitationResult adalah hasil penerbitan undangan; SetupURL hanya untuk delivery=manual dan hanya sekali.
type InvitationResult struct {
	ExpiresAt time.Time
	Delivery  string
	SetupURL  string
	Failed    bool // email aktif, tetapi pengirimannya gagal
}

// UserFilter adalah saringan daftar user.
type UserFilter struct {
	Q      string
	RoleID string
	Status []string
	Sort   string
	Limit  int
	Offset int
}

// UserSummary adalah ringkasan daftar (seluruh farm, tak ikut saringan).
type UserSummary struct{ Active, Invited, Inactive int }

// MembershipInput adalah satu {farm_id, role_id} pada body.
type MembershipInput struct {
	FarmID string `json:"farm_id"`
	RoleID string `json:"role_id"`
}

// UserCreate adalah isian POST /v1/users.
type UserCreate struct {
	Name           Opt[string]            `json:"name"`
	Email          Opt[string]            `json:"email"`
	Phone          Opt[string]            `json:"phone"`
	Language       Opt[string]            `json:"language"`
	Memberships    Opt[[]MembershipInput] `json:"memberships"`
	EmployeeID     Opt[string]            `json:"employee_id"`
	IsActive       Opt[bool]              `json:"is_active"`
	Password       Opt[string]            `json:"password"`
	SendInvitation Opt[bool]              `json:"send_invitation"`
}

// UserPatch adalah isian PATCH /v1/users/{id}.
type UserPatch struct {
	Version     *int                   `json:"version"`
	Name        Opt[string]            `json:"name"`
	Email       Opt[string]            `json:"email"`
	Phone       Opt[string]            `json:"phone"`
	Language    Opt[string]            `json:"language"`
	IsActive    Opt[bool]              `json:"is_active"`
	Memberships Opt[[]MembershipInput] `json:"memberships"`
	EmployeeID  Opt[string]            `json:"employee_id"`
}

// farmPerms memuat izin pemanggil di tiap farm tempat ia menjadi anggota aktif.
func (s *Service) farmPerms(ctx context.Context, p *auth.Principal) (map[string]rbac.Set, error) {
	m, err := s.st.memberPerms(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	if p.FarmID != "" {
		m[p.FarmID] = p.Permissions
	}
	return m, nil
}

func farmsWith(m map[string]rbac.Set, perm string) []string {
	var out []string
	for f, set := range m {
		if set.Can(perm) {
			out = append(out, f)
		}
	}
	return out
}

func userAllowedActions(p *auth.Principal, u *UserView, firstLogin bool) []string {
	acts := []string{}
	if !p.Can(PermUserManage) {
		return acts
	}
	acts = append(acts, "edit")
	if u.Status != StatusInactive {
		acts = append(acts, "reset_password")
	}
	if u.Status == StatusInvited {
		acts = append(acts, "resend_invitation")
	}
	if firstLogin && u.Status == StatusActive && !u.MustChange && u.ID != p.UserID {
		acts = append(acts, "require_password_change")
	}
	return acts
}

func (s *Service) decorateUsers(ctx context.Context, p *auth.Principal, rows []userRow) ([]UserView, error) {
	perms, err := s.farmPerms(ctx, p)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	ms, err := s.st.memberships(ctx, ids, farmsWith(perms, PermUserView))
	if err != nil {
		return nil, err
	}
	var empIDs []string
	for _, r := range rows {
		if r.EmployeeID != "" {
			empIDs = append(empIDs, r.EmployeeID)
		}
	}
	names := map[string]string{}
	if len(empIDs) > 0 {
		if names, err = s.employees.Names(ctx, p.FarmID, empIDs); err != nil {
			return nil, err
		}
	}
	firstLogin, err := s.firstLoginRequired(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UserView, len(rows))
	for i, r := range rows {
		u := UserView{
			ID: r.ID, Name: r.Name, Email: r.Email, Phone: strOrNil(r.Phone), Language: r.Language,
			Status: r.Status, IsActive: r.IsActive, LastLoginAt: r.LastLogin, Version: r.Version,
			EmailVerifiedAt: r.EmailVerifiedAt, MustChange: r.MustChange,
			Memberships: ms[r.ID],
		}
		if u.Memberships == nil {
			u.Memberships = []MembershipView{}
		}
		if r.EmployeeID != "" {
			u.Employee = &Ref{ID: r.EmployeeID, Name: names[r.EmployeeID]}
		}
		if r.Status == StatusInvited && r.InvSentAt != nil {
			u.Invitation = &InvitationInfo{SentAt: *r.InvSentAt, ExpiresAt: *r.InvExpiresAt}
		}
		u.AllowedActions = userAllowedActions(p, &u, firstLogin)
		out[i] = u
	}
	return out, nil
}

// ListUsers — GET /v1/users.
func (s *Service) ListUsers(ctx context.Context, p *auth.Principal, f UserFilter) ([]UserView, int, UserSummary, error) {
	for _, st := range f.Status {
		if st != StatusActive && st != StatusInvited && st != StatusInactive {
			return nil, 0, UserSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	if f.RoleID != "" && !id.Valid(f.RoleID) {
		return nil, 0, UserSummary{}, apperr.BadRequest("Parameter role_id tidak valid.")
	}
	switch f.Sort {
	case "", "name", "-last_login_at":
	default:
		return nil, 0, UserSummary{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var (
		rows  []userRow
		total int
		sum   UserSummary
	)
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		var err error
		rows, total, sum, err = s.st.listUsers(ctx, p.FarmID, f)
		return err
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	views, err := s.decorateUsers(ctx, p, rows)
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return views, total, sum, nil
}

func (s *Service) userDetail(ctx context.Context, p *auth.Principal, userID string) (*UserView, error) {
	row, err := s.st.userRow(ctx, p.FarmID, userID)
	if err != nil {
		return nil, internal(err)
	}
	if row == nil {
		return nil, apperr.NotFound()
	}
	vs, err := s.decorateUsers(ctx, p, []userRow{*row})
	if err != nil {
		return nil, internal(err)
	}
	return &vs[0], nil
}

// GetUser — GET /v1/users/{id}.
func (s *Service) GetUser(ctx context.Context, p *auth.Principal, userID string) (*UserView, error) {
	if !id.Valid(userID) {
		return nil, apperr.NotFound()
	}
	return s.userDetail(ctx, p, userID)
}

// --- validasi bersama ------------------------------------------------------------------------

func phoneValid(s string) bool {
	if !phoneRe.MatchString(s) {
		return false
	}
	n := len(digitsRe.FindAllString(s, -1))
	return n >= 8 && n <= 15
}

func passwordCheck(v *apperr.Validation, field, pw string) {
	switch {
	case len(pw) < minPassword:
		v.Add(field, apperr.FieldTooSmall, "Password minimal 8 karakter.")
	case runes(pw) > maxPassword:
		v.Add(field, apperr.FieldTooLong, "Password maksimal 128 karakter.")
	}
}

func maskEmail(e string) string {
	at := strings.LastIndexByte(e, '@')
	if at <= 0 {
		return "***"
	}
	return e[:1] + "***" + e[at:]
}

// checkMemberships memvalidasi daftar keanggotaan: farm boleh dikelola pemanggil, role ada, tak ada farm ganda,
// dan batas eskalasi (role baru/berubah tidak boleh memiliki izin di atas izin pemanggil di farm itu).
// existing = role saat ini per farm pada target (kosong untuk user baru).
func (s *Service) checkMemberships(ctx context.Context, v *apperr.Validation, perms map[string]rbac.Set, in []MembershipInput, existing map[string]string) (map[string]string, error) {
	out := map[string]string{}
	manage := map[string]bool{}
	for _, f := range farmsWith(perms, PermUserManage) {
		manage[f] = true
	}
	roleCache := map[string]*Role{}
	for i, m := range in {
		ff, rf := fmt.Sprintf("memberships.%d.farm_id", i), fmt.Sprintf("memberships.%d.role_id", i)
		farmOK := true
		if !id.Valid(m.FarmID) || !manage[m.FarmID] {
			v.Add(ff, apperr.FieldNotAllowed, "Anda tidak dapat mengelola farm ini.")
			farmOK = false
		} else if _, dup := out[m.FarmID]; dup {
			v.Add(ff, apperr.FieldDuplicate, "Farm tidak boleh dipilih dua kali.")
			farmOK = false
		}
		var role *Role
		if id.Valid(m.RoleID) {
			if r, ok := roleCache[m.RoleID]; ok {
				role = r
			} else {
				r, err := s.st.role(ctx, m.RoleID, false)
				if err != nil {
					return nil, err
				}
				roleCache[m.RoleID], role = r, r
			}
		}
		if role == nil {
			v.Add(rf, apperr.FieldNotFound, "Role tidak ditemukan.")
			continue
		}
		if farmOK {
			if existing[m.FarmID] != m.RoleID && !s.roleWithin(ctx, perms[m.FarmID], role) {
				v.Add(rf, apperr.FieldNotAllowed, "Anda tidak dapat memberi role dengan hak akses di atas hak akses Anda.")
			}
			out[m.FarmID] = m.RoleID
		}
	}
	return out, nil
}

// roleWithin: semua izin role tercakup izin pemegang (batas eskalasi).
func (s *Service) roleWithin(ctx context.Context, held rbac.Set, role *Role) bool {
	if held == nil {
		return false
	}
	if _, full := held["*"]; full {
		return true
	}
	// role.Permissions hanya ada pada detail; role() mengisinya selalu.
	for _, perm := range role.Permissions {
		if !covers(held, perm) {
			return false
		}
	}
	return true
}

// ensureManageable menolak pengelolaan user yang izinnya di farm aktif melebihi izin pemanggil
// (mencegah user.manage non-super-admin mengambil alih akun bertingkat lebih tinggi).
func (s *Service) ensureManageable(ctx context.Context, p *auth.Principal, userID string) error {
	if userID == p.UserID {
		return nil
	}
	perms, err := s.st.userFarmPermissions(ctx, userID, p.FarmID)
	if err != nil {
		return internal(err)
	}
	for _, perm := range perms {
		if !covers(p.Permissions, perm) {
			return newErr(http.StatusForbidden, apperr.CodeForbidden, "Anda tidak dapat mengelola user dengan hak akses di atas hak akses Anda.")
		}
	}
	return nil
}

// --- buat ------------------------------------------------------------------------------------

// CreateUser — POST /v1/users.
func (s *Service) CreateUser(ctx context.Context, p *auth.Principal, in UserCreate) (*UserView, *InvitationResult, error) {
	var v apperr.Validation
	name := strings.TrimSpace(in.Name.Value)
	switch {
	case in.Name.Null || name == "":
		v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
	case runes(name) > 100:
		v.Add("name", apperr.FieldTooLong, "Nama maksimal 100 karakter.")
	}
	email := strings.ToLower(strings.TrimSpace(in.Email.Value))
	switch {
	case in.Email.Null || email == "":
		v.Add("email", apperr.FieldRequired, "Email wajib diisi.")
	case !validEmail(email):
		v.Add("email", apperr.FieldInvalid, "Format email tidak valid.")
	}
	phone := ""
	if in.Phone.Set && !in.Phone.Null {
		if phone = strings.TrimSpace(in.Phone.Value); phone != "" && !phoneValid(phone) {
			v.Add("phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
		}
	}
	lang := ""
	if in.Language.Set && !in.Language.Null {
		if lang = in.Language.Value; lang != "id" && lang != "en" {
			v.Add("language", apperr.FieldInvalid, "Bahasa tidak didukung.")
		}
	}
	perms, err := s.farmPerms(ctx, p)
	if err != nil {
		return nil, nil, internal(err)
	}
	var members map[string]string
	if !in.Memberships.Set || in.Memberships.Null || len(in.Memberships.Value) == 0 {
		v.Add("memberships", apperr.FieldRequired, "Pilih minimal satu farm dan role.")
	} else if members, err = s.checkMemberships(ctx, &v, perms, in.Memberships.Value, nil); err != nil {
		return nil, nil, internal(err)
	}
	password := in.Password.Value
	hasPassword := in.Password.Set && !in.Password.Null && password != ""
	invite := !hasPassword // bawaan true bila password kosong
	if in.SendInvitation.Set && !in.SendInvitation.Null {
		invite = in.SendInvitation.Value
	}
	switch {
	case hasPassword && invite && in.SendInvitation.Set:
		v.Add("send_invitation", apperr.FieldNotAllowed, "Isi password atau kirim undangan, tidak keduanya.")
	case hasPassword:
		invite = false
		passwordCheck(&v, "password", password)
	case !invite:
		v.Add("password", apperr.FieldRequired, "Isi password atau kirim undangan.")
	}
	employeeID := ""
	if in.EmployeeID.Set && !in.EmployeeID.Null {
		employeeID = strings.TrimSpace(in.EmployeeID.Value)
	}
	if employeeID != "" && members != nil {
		if _, ok := members[p.FarmID]; !ok {
			v.Add("employee_id", apperr.FieldInvalid, "Tambahkan keanggotaan di farm aktif untuk menautkan ABK.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	if lang == "" {
		if lang, err = s.defaultLanguage(ctx, p.FarmID); err != nil {
			return nil, nil, internal(err)
		}
	}
	if employeeID != "" {
		if err := s.checkEmployeeFree(ctx, p.FarmID, employeeID, ""); err != nil {
			return nil, nil, err
		}
	}
	u := &newUser{
		ID: id.New(), Name: name, Email: email, Phone: phone, Language: lang,
		IsActive: !(in.IsActive.Set && !in.IsActive.Null && !in.IsActive.Value), Pending: invite,
		MustChange: !invite, // password dari admin hanya sementara
	}
	if invite {
		u.PasswordHash = pendingHash
	} else if u.PasswordHash, err = auth.HashPassword(password); err != nil {
		return nil, nil, internal(err)
	}
	if err := s.insertUserChecked(ctx, u); err != nil {
		return nil, nil, err
	}
	for farm, role := range members {
		emp := ""
		if farm == p.FarmID {
			emp = employeeID
		}
		if err := s.st.upsertMembership(ctx, farm, u.ID, role, emp); err != nil {
			return nil, nil, internal(err)
		}
	}
	if employeeID != "" {
		if err := s.employees.Link(ctx, p.FarmID, employeeID, u.ID); err != nil {
			return nil, nil, internalKeep(err)
		}
	}
	var inv *InvitationResult
	if invite {
		if inv, err = s.issueInvitation(ctx, p, u.ID, u.Name, u.Email, "invite"); err != nil {
			return nil, nil, err
		}
	}
	changes, err := s.membershipChanges(ctx, nil, members)
	if err != nil {
		return nil, nil, internal(err)
	}
	changes["name"] = map[string]any{"old": nil, "new": name}
	changes["email"] = map[string]any{"old": nil, "new": maskEmail(email)}
	changes["is_active"] = map[string]any{"old": nil, "new": u.IsActive}
	if err := s.writeAudit(ctx, "user.create", "user", u.ID, name, "", changes); err != nil {
		return nil, nil, internal(err)
	}
	view, err := s.userDetail(ctx, p, u.ID)
	if err != nil {
		// pembuat tak punya keanggotaan di farm aktif untuk user ini: kembalikan ringkasan dari data masukan
		if ae, ok := err.(*apperr.Error); ok && ae.Status == http.StatusNotFound {
			return s.userDetailLoose(ctx, p, u.ID, inv)
		}
		return nil, nil, err
	}
	return view, inv, nil
}

// userDetailLoose memuat user tanpa mensyaratkan keanggotaan di farm aktif (hasil POST/PATCH yang tidak menyertakan
// farm aktif).
func (s *Service) userDetailLoose(ctx context.Context, p *auth.Principal, userID string, inv *InvitationResult) (*UserView, *InvitationResult, error) {
	row, err := s.st.userRowAnywhere(ctx, p.FarmID, userID)
	if err != nil || row == nil {
		return nil, nil, internal(err)
	}
	vs, err := s.decorateUsers(ctx, p, []userRow{*row})
	if err != nil {
		return nil, nil, internal(err)
	}
	return &vs[0], inv, nil
}

func internalKeep(err error) error {
	if err == nil {
		return nil
	}
	if ae, ok := err.(*apperr.Error); ok {
		return ae
	}
	return apperr.Internal(err)
}

func (s *Service) insertUserChecked(ctx context.Context, u *newUser) error {
	dup, err := s.st.emailTaken(ctx, u.Email, "")
	if err != nil {
		return internal(err)
	}
	if dup {
		return apperr.Duplicate("Email sudah terdaftar.")
	}
	if err := s.st.insertUser(ctx, u); err != nil {
		if isEmailUnique(err) {
			return apperr.Duplicate("Email sudah terdaftar.")
		}
		return internal(err)
	}
	return nil
}

func (s *Service) checkEmployeeFree(ctx context.Context, farmID, employeeID, userID string) error {
	e, err := s.employees.Find(ctx, farmID, employeeID)
	if err != nil {
		return internalKeep(err)
	}
	if e == nil {
		var v apperr.Validation
		v.Add("employee_id", apperr.FieldNotFound, "ABK tidak ditemukan.")
		return v.Err()
	}
	if e.LinkedUserID != "" && e.LinkedUserID != userID {
		return apperr.Duplicate("ABK sudah terhubung ke akun lain.")
	}
	return nil
}

// membershipChanges merangkum keanggotaan (kode role per farm) untuk audit.
func (s *Service) membershipChanges(ctx context.Context, oldM, newM map[string]string) (map[string]any, error) {
	label := func(m map[string]string) ([]string, error) {
		var out []string
		for farm, role := range m {
			fn, err := s.st.farmShortName(ctx, farm)
			if err != nil {
				return nil, err
			}
			r, err := s.st.role(ctx, role, false)
			if err != nil {
				return nil, err
			}
			code := ""
			if r != nil {
				code = r.Code
			}
			out = append(out, fn+":"+code)
		}
		sortStrings(out)
		return out, nil
	}
	o, err := label(oldM)
	if err != nil {
		return nil, err
	}
	n, err := label(newM)
	if err != nil {
		return nil, err
	}
	changes := map[string]any{}
	if oldM == nil || fmt.Sprint(o) != fmt.Sprint(n) {
		changes["memberships"] = map[string]any{"old": o, "new": n}
	}
	return changes, nil
}

// --- ubah ------------------------------------------------------------------------------------

// UpdateUser — PATCH /v1/users/{id}.
func (s *Service) UpdateUser(ctx context.Context, p *auth.Principal, userID string, in UserPatch) (*UserView, error) {
	if err := requireVersion(in.Version); err != nil {
		return nil, err
	}
	if !id.Valid(userID) {
		return nil, apperr.NotFound()
	}
	row, err := s.st.userRow(ctx, p.FarmID, userID)
	if err != nil {
		return nil, internal(err)
	}
	if row == nil {
		return nil, apperr.NotFound()
	}
	if err := s.ensureManageable(ctx, p, userID); err != nil {
		return nil, err
	}
	if row.Version != *in.Version {
		return nil, apperr.StaleVersion()
	}
	var v apperr.Validation
	name, email, phone, lang, active := row.Name, row.Email, row.Phone, row.Language, row.IsActive
	if in.Name.Set {
		n := strings.TrimSpace(in.Name.Value)
		switch {
		case in.Name.Null || n == "":
			v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
		case runes(n) > 100:
			v.Add("name", apperr.FieldTooLong, "Nama maksimal 100 karakter.")
		default:
			name = n
		}
	}
	if in.Email.Set {
		e := strings.ToLower(strings.TrimSpace(in.Email.Value))
		switch {
		case in.Email.Null || e == "":
			v.Add("email", apperr.FieldRequired, "Email wajib diisi.")
		case !validEmail(e):
			v.Add("email", apperr.FieldInvalid, "Format email tidak valid.")
		default:
			email = e
		}
	}
	if in.Phone.Set {
		ph := strings.TrimSpace(in.Phone.Value)
		switch {
		case in.Phone.Null || ph == "":
			phone = ""
		case !phoneValid(ph):
			v.Add("phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
		default:
			phone = ph
		}
	}
	if in.Language.Set {
		if in.Language.Null || (in.Language.Value != "id" && in.Language.Value != "en") {
			v.Add("language", apperr.FieldInvalid, "Bahasa tidak didukung.")
		} else {
			lang = in.Language.Value
		}
	}
	if in.IsActive.Set && !in.IsActive.Null {
		active = in.IsActive.Value
	}
	perms, err := s.farmPerms(ctx, p)
	if err != nil {
		return nil, internal(err)
	}
	current, err := s.st.membershipRoles(ctx, userID) // semua farm: farm → role_id
	if err != nil {
		return nil, internal(err)
	}
	manage := map[string]bool{}
	for _, f := range farmsWith(perms, PermUserManage) {
		manage[f] = true
	}
	finalRoles := map[string]string{} // keanggotaan setelah perubahan (semua farm)
	for f, r := range current {
		finalRoles[f] = r
	}
	if in.Memberships.Set {
		if in.Memberships.Null || len(in.Memberships.Value) == 0 {
			v.Add("memberships", apperr.FieldRequired, "Pilih minimal satu farm dan role.")
		} else {
			existing := map[string]string{}
			for f, r := range current {
				existing[f] = r
			}
			wanted, err := s.checkMemberships(ctx, &v, perms, in.Memberships.Value, existing)
			if err != nil {
				return nil, internal(err)
			}
			for f := range current {
				if manage[f] {
					if _, keep := wanted[f]; !keep {
						delete(finalRoles, f)
					}
				}
			}
			for f, r := range wanted {
				finalRoles[f] = r
			}
		}
	}
	// ABK: butuh keanggotaan di farm aktif setelah perubahan.
	empChange, newEmp := false, ""
	if in.EmployeeID.Set {
		empChange = true
		if !in.EmployeeID.Null {
			newEmp = strings.TrimSpace(in.EmployeeID.Value)
		}
		if newEmp != "" {
			if _, ok := finalRoles[p.FarmID]; !ok {
				v.Add("employee_id", apperr.FieldInvalid, "Tambahkan keanggotaan di farm aktif untuk menautkan ABK.")
			}
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	// Penjagaan.
	if err := s.guardUserChange(ctx, p, userID, row, active, current, finalRoles); err != nil {
		return nil, err
	}
	if empChange && newEmp != "" && newEmp != row.EmployeeID {
		if err := s.checkEmployeeFree(ctx, p.FarmID, newEmp, userID); err != nil {
			return nil, err
		}
	}
	if email != row.Email {
		dup, err := s.st.emailTaken(ctx, email, userID)
		if err != nil {
			return nil, internal(err)
		}
		if dup {
			return nil, apperr.Duplicate("Email sudah terdaftar.")
		}
	}
	ok, err := s.st.updateUser(ctx, userID, name, email, phone, lang, active, *in.Version)
	if err != nil {
		if isEmailUnique(err) {
			return nil, apperr.Duplicate("Email sudah terdaftar.")
		}
		return nil, internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	if !strings.EqualFold(email, row.Email) {
		if err := s.st.revokeEmailedLinks(ctx, userID, s.now()); err != nil {
			return nil, internal(err)
		}
	}
	// Terapkan keanggotaan (hanya farm yang boleh dikelola pemanggil).
	for f := range current {
		if manage[f] {
			if _, keep := finalRoles[f]; !keep {
				if f == p.FarmID && row.EmployeeID != "" {
					if err := s.employees.Unlink(ctx, p.FarmID, row.EmployeeID); err != nil {
						return nil, internalKeep(err)
					}
				}
				if err := s.st.deleteMembership(ctx, f, userID); err != nil {
					return nil, internal(err)
				}
				if err := s.st.revokeTokens(ctx, userID, f); err != nil {
					return nil, internal(err)
				}
			}
		}
	}
	for f, r := range finalRoles {
		if current[f] != r {
			if err := s.st.upsertMembership(ctx, f, userID, r, ""); err != nil {
				return nil, internal(err)
			}
		}
	}
	if empChange {
		if err := s.applyEmployeeLink(ctx, p.FarmID, userID, row.EmployeeID, newEmp, finalRoles); err != nil {
			return nil, err
		}
	}
	if row.IsActive && !active {
		if err := s.st.revokeSessions(ctx, userID, ""); err != nil {
			return nil, internal(err)
		}
		if err := s.st.revokeTokens(ctx, userID, ""); err != nil {
			return nil, internal(err)
		}
	}
	// Audit (tanpa data pribadi mentah: email/telepon disamarkan).
	changes, err := s.membershipChanges(ctx, current, finalRoles)
	if err != nil {
		return nil, internal(err)
	}
	if name != row.Name {
		changes["name"] = map[string]any{"old": row.Name, "new": name}
	}
	if email != row.Email {
		changes["email"] = map[string]any{"old": maskEmail(row.Email), "new": maskEmail(email)}
	}
	if phone != row.Phone {
		changes["phone"] = map[string]any{"old": "***", "new": "***"}
	}
	if lang != row.Language {
		changes["language"] = map[string]any{"old": row.Language, "new": lang}
	}
	if active != row.IsActive {
		changes["is_active"] = map[string]any{"old": row.IsActive, "new": active}
	}
	if empChange && newEmp != row.EmployeeID {
		changes["employee_id"] = map[string]any{"old": strOrNil(row.EmployeeID), "new": strOrNil(newEmp)}
	}
	if err := s.writeAudit(ctx, "user.update", "user", userID, name, "", changes); err != nil {
		return nil, internal(err)
	}
	view, _, err := s.userDetailLoose(ctx, p, userID, nil)
	return view, err
}

func (s *Service) applyEmployeeLink(ctx context.Context, farmID, userID, oldEmp, newEmp string, finalRoles map[string]string) error {
	if oldEmp == newEmp {
		return nil
	}
	if oldEmp != "" {
		if _, still := finalRoles[farmID]; still { // bila keanggotaan dihapus, Unlink sudah dilakukan
			if err := s.employees.Unlink(ctx, farmID, oldEmp); err != nil {
				return internalKeep(err)
			}
		}
	}
	if newEmp != "" {
		if err := s.employees.Link(ctx, farmID, newEmp, userID); err != nil {
			return internalKeep(err)
		}
	}
	return internal(s.st.setMembershipEmployee(ctx, farmID, userID, newEmp))
}

// guardUserChange menegakkan penjagaan: super admin terakhir, dan hak user.manage diri sendiri.
func (s *Service) guardUserChange(ctx context.Context, p *auth.Principal, userID string, row *userRow, active bool, current, final map[string]string) error {
	// 1) Super admin terakhir per farm.
	if row.IsActive {
		for farm, roleID := range current {
			isSuper, err := s.st.roleIsSuperAdmin(ctx, roleID)
			if err != nil {
				return internal(err)
			}
			if !isSuper {
				continue
			}
			stillSuper := false
			if nr, kept := final[farm]; kept && active {
				stillSuper, err = s.st.roleIsSuperAdmin(ctx, nr)
				if err != nil {
					return internal(err)
				}
			}
			if stillSuper {
				continue
			}
			others, err := s.st.otherActiveSuperAdmins(ctx, farm, userID) // mengunci baris super admin farm
			if err != nil {
				return internal(err)
			}
			if others == 0 {
				return apperr.StateConflict("Tidak dapat menonaktifkan super admin terakhir.")
			}
		}
	}
	// 2) Tidak boleh mencabut user.manage dari diri sendiri.
	if userID == p.UserID {
		keep := active
		if keep {
			roleID, ok := final[p.FarmID]
			keep = ok
			if ok {
				perms, err := s.st.rolePermissions(ctx, roleID)
				if err != nil {
					return internal(err)
				}
				keep = rbac.NewSet(perms...).Can(PermUserManage)
			}
		}
		if !keep {
			return apperr.StateConflict("Anda tidak dapat mencabut hak akses kelola user dari diri sendiri.")
		}
	}
	return nil
}

// --- undangan & atur ulang kata sandi --------------------------------------------------------

// issueInvitation mencabut undangan lama user itu, membuat token baru, lalu mengirimnya (bila ada saluran).
func (s *Service) issueInvitation(ctx context.Context, p *auth.Principal, userID, name, email, purpose string) (*InvitationResult, error) {
	now := s.now()
	if err := s.st.revokeInvitations(ctx, userID, now); err != nil {
		return nil, internal(err)
	}
	token := id.Token()
	expires := now.Add(invitationTTL)
	url := s.setupURL(token)
	delivery, failed := "manual", false
	ready, err := s.mailReady(ctx)
	if err != nil {
		return nil, internal(err)
	}
	if ready { // gagal terkirim → tautan manual, sehingga admin tetap bisa menyampaikannya
		if err := s.mailer.Send(ctx, Invitation{ToEmail: email, ToName: name, SetupURL: url, Purpose: purpose, ExpiresAt: expires}); err == nil {
			delivery = "email"
		} else {
			failed = true
		}
	}
	inv := invitationRow{ID: id.New(), UserID: userID, FarmID: p.FarmID, Purpose: purpose, TokenHash: id.HashToken(token), Delivery: delivery, CreatedBy: p.UserID, CreatedAt: now, ExpiresAt: expires}
	if err := s.st.insertInvitation(ctx, inv); err != nil {
		return nil, internal(err)
	}
	res := &InvitationResult{ExpiresAt: expires, Delivery: delivery, Failed: failed}
	if delivery == "manual" {
		res.SetupURL = url
	}
	return res, nil
}

func (s *Service) setupURL(token string) string {
	return strings.TrimRight(s.opts.SetupBaseURL, "/") + setupPath + "?token=" + token
}

func (s *Service) mailReady(ctx context.Context) (bool, error) {
	if s.mailer == nil {
		return false, nil
	}
	return s.mailer.Ready(ctx)
}

func (s *Service) firstLoginRequired(ctx context.Context) (bool, error) {
	if s.mailer == nil {
		return false, nil
	}
	return s.mailer.FirstLoginRequired(ctx)
}

// notifyPasswordChanged memberi tahu pemilik akun lewat antrean email (tidak melakukan apa pun bila email belum aktif).
func (s *Service) notifyPasswordChanged(ctx context.Context, email, name string) error {
	if s.mailer == nil {
		return nil
	}
	return internal(s.mailer.PasswordChanged(ctx, email, name))
}

// ForgotPassword — POST /v1/auth/forgot-password (publik; 5 permintaan/menit per IP). Hasilnya tidak membedakan email
// terdaftar atau tidak.
func (s *Service) ForgotPassword(ctx context.Context, ip, email string) error {
	if err := s.checkRate("forgot", ip, forgotRateMax); err != nil {
		return err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	var v apperr.Validation
	v.Check(email != "", "email", apperr.FieldRequired, "Email wajib diisi.")
	if err := v.Err(); err != nil {
		return err
	}
	ready, err := s.mailReady(ctx)
	if err != nil {
		return internal(err)
	}
	if !ready {
		return apperr.StateConflict("Lupa password lewat email belum aktif. Hubungi admin farm.") // ⚠ copy usulan
	}
	now := s.now()
	t, err := s.st.resetTarget(ctx, email, now.Add(-time.Hour))
	if err != nil {
		return internal(err)
	}
	if t == nil || t.Recent >= resetPerHour {
		return nil
	}
	token, expires := id.Token(), now.Add(resetTTL)
	// CreatedBy kosong = diminta sendiri. Undangan lain tidak dicabut: siapa pun bisa mengirim permintaan ini.
	if err := s.st.insertInvitation(ctx, invitationRow{ID: id.New(), UserID: t.ID, FarmID: t.FarmID, Purpose: "reset", TokenHash: id.HashToken(token),
		Delivery: "email", CreatedAt: now, ExpiresAt: expires}); err != nil {
		return internal(err)
	}
	return internal(s.mailer.Queue(ctx, Invitation{ToEmail: t.Email, ToName: t.Name, SetupURL: s.setupURL(token), Purpose: "reset", ExpiresAt: expires}))
}

// ResendInvitation — POST /v1/users/{id}/invitation.
func (s *Service) ResendInvitation(ctx context.Context, p *auth.Principal, userID string) (*InvitationResult, error) {
	if !id.Valid(userID) {
		return nil, apperr.NotFound()
	}
	row, err := s.st.userRow(ctx, p.FarmID, userID)
	if err != nil {
		return nil, internal(err)
	}
	if row == nil {
		return nil, apperr.NotFound()
	}
	if err := s.ensureManageable(ctx, p, userID); err != nil {
		return nil, err
	}
	if row.Status != StatusInvited {
		return nil, apperr.StateConflict("Undangan hanya untuk akun berstatus Diundang.")
	}
	inv, err := s.issueInvitation(ctx, p, userID, row.Name, row.Email, "invite")
	if err != nil {
		return nil, err
	}
	return inv, internal(s.writeAudit(ctx, "user.other", "user", userID, row.Name, "", map[string]any{"invitation": map[string]any{"old": nil, "new": "resent"}}))
}

// ResetPasswordInput adalah isian POST /v1/users/{id}/reset-password.
type ResetPasswordInput struct {
	Mode     Opt[string] `json:"mode"`
	Password Opt[string] `json:"password"`
}

// ResetPassword — POST /v1/users/{id}/reset-password. Mengembalikan undangan bila delivery=manual (selain itu nil → 204).
func (s *Service) ResetPassword(ctx context.Context, p *auth.Principal, userID string, in ResetPasswordInput) (*InvitationResult, error) {
	if !id.Valid(userID) {
		return nil, apperr.NotFound()
	}
	var v apperr.Validation
	mode := in.Mode.Value
	if in.Mode.Null || (mode != "send_invitation" && mode != "set_password" && mode != "require_change") {
		v.Add("mode", apperr.FieldRequired, "Pilih cara atur ulang kata sandi.")
	} else if mode == "set_password" {
		passwordCheck(&v, "password", in.Password.Value)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	row, err := s.st.userRow(ctx, p.FarmID, userID)
	if err != nil {
		return nil, internal(err)
	}
	if row == nil {
		return nil, apperr.NotFound()
	}
	if err := s.ensureManageable(ctx, p, userID); err != nil {
		return nil, err
	}
	if !row.IsActive {
		return nil, apperr.StateConflict("Akun nonaktif tidak dapat diatur ulang kata sandinya.")
	}
	keep := ""
	if userID == p.UserID {
		keep = p.SessionID
	}
	if mode == "require_change" {
		return nil, s.requireChange(ctx, p, row)
	}
	var res *InvitationResult
	if mode == "set_password" {
		hash, err := auth.HashPassword(in.Password.Value)
		if err != nil {
			return nil, internal(err)
		}
		if err := s.st.setPassword(ctx, userID, hash, userID != p.UserID); err != nil {
			return nil, internal(err)
		}
		if err := s.notifyPasswordChanged(ctx, row.Email, row.Name); err != nil {
			return nil, err
		}
		if err := s.st.revokeInvitations(ctx, userID, s.now()); err != nil {
			return nil, internal(err)
		}
	} else {
		purpose := "reset"
		if row.Status == StatusInvited {
			purpose = "invite"
		}
		if res, err = s.issueInvitation(ctx, p, userID, row.Name, row.Email, purpose); err != nil {
			return nil, err
		}
	}
	if err := s.st.revokeSessions(ctx, userID, keep); err != nil {
		return nil, internal(err)
	}
	if err := s.writeAudit(ctx, "user.update", "user", userID, row.Name, "", map[string]any{
		"password": map[string]any{"old": "***", "new": "***"},
	}); err != nil {
		return nil, internal(err)
	}
	if res != nil && res.Delivery != "manual" {
		return nil, nil
	}
	return res, nil
}

// requireChange menandai password akun lain sebagai sementara tanpa menggantinya.
func (s *Service) requireChange(ctx context.Context, p *auth.Principal, row *userRow) error {
	on, err := s.firstLoginRequired(ctx)
	if err != nil {
		return internal(err)
	}
	switch { // ⚠ copy usulan
	case !on:
		return apperr.StateConflict("Nyalakan dulu verifikasi login pertama di Pengaturan → Email.")
	case row.ID == p.UserID:
		return apperr.StateConflict("Ganti password Anda sendiri lewat Profil & Password.")
	case row.Status != StatusActive:
		return apperr.StateConflict("Akun ini belum mengatur kata sandinya.")
	}
	if err := s.st.requirePasswordChange(ctx, row.ID); err != nil {
		return internal(err)
	}
	if err := s.st.revokeSessions(ctx, row.ID, ""); err != nil {
		return internal(err)
	}
	return internal(s.writeAudit(ctx, "user.update", "user", row.ID, row.Name, "", map[string]any{"must_change_password": map[string]any{"old": row.MustChange, "new": true}}))
}

// InviteEmployee — POST /v1/employees/{id}/invitation: membuat akun login untuk Data ABK dan mengundangnya.
func (s *Service) InviteEmployee(ctx context.Context, p *auth.Principal, employeeID string, email string, roleID Opt[string]) (*UserView, *InvitationResult, error) {
	if !p.Can(PermEmployeeMng) {
		return nil, nil, apperr.Forbidden()
	}
	var v apperr.Validation
	email = strings.ToLower(strings.TrimSpace(email))
	switch {
	case email == "":
		v.Add("email", apperr.FieldRequired, "Email wajib diisi.")
	case !validEmail(email):
		v.Add("email", apperr.FieldInvalid, "Format email tidak valid.")
	}
	var role *Role
	var err error
	if roleID.Set && !roleID.Null && strings.TrimSpace(roleID.Value) != "" {
		if rid := strings.TrimSpace(roleID.Value); id.Valid(rid) {
			role, err = s.st.role(ctx, rid, false)
		}
	} else {
		role, err = s.st.roleByCode(ctx, "abk")
	}
	if err != nil {
		return nil, nil, internal(err)
	}
	if role == nil {
		v.Add("role_id", apperr.FieldNotFound, "Role tidak ditemukan.")
	} else if !s.roleWithin(ctx, p.Permissions, role) {
		v.Add("role_id", apperr.FieldNotAllowed, "Anda tidak dapat memberi role dengan hak akses di atas hak akses Anda.")
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	if !id.Valid(employeeID) {
		return nil, nil, apperr.NotFound()
	}
	emp, err := s.employees.Find(ctx, p.FarmID, employeeID)
	if err != nil {
		return nil, nil, internalKeep(err)
	}
	if emp == nil {
		return nil, nil, apperr.NotFound()
	}
	if emp.LinkedUserID != "" {
		return nil, nil, apperr.StateConflict("ABK sudah punya akun login.")
	}
	if !emp.Active {
		return nil, nil, apperr.StateConflict("ABK nonaktif tidak dapat diberi akun.")
	}
	lang, err := s.defaultLanguage(ctx, p.FarmID)
	if err != nil {
		return nil, nil, internal(err)
	}
	u := &newUser{ID: id.New(), Name: emp.Name, Email: email, Language: lang, IsActive: true, Pending: true, PasswordHash: pendingHash}
	if err := s.insertUserChecked(ctx, u); err != nil {
		return nil, nil, err
	}
	if err := s.st.upsertMembership(ctx, p.FarmID, u.ID, role.ID, employeeID); err != nil {
		return nil, nil, internal(err)
	}
	if err := s.employees.Link(ctx, p.FarmID, employeeID, u.ID); err != nil {
		return nil, nil, internalKeep(err)
	}
	inv, err := s.issueInvitation(ctx, p, u.ID, u.Name, u.Email, "invite")
	if err != nil {
		return nil, nil, err
	}
	if err := s.writeAudit(ctx, "user.create", "user", u.ID, u.Name, "", map[string]any{
		"name": map[string]any{"old": nil, "new": u.Name}, "email": map[string]any{"old": nil, "new": maskEmail(email)},
		"employee_id": map[string]any{"old": nil, "new": employeeID}, "role": map[string]any{"old": nil, "new": role.Code},
	}); err != nil {
		return nil, nil, internal(err)
	}
	view, err := s.userDetail(ctx, p, u.ID)
	return view, inv, err
}

// --- undangan publik -------------------------------------------------------------------------

// InvitationPreview adalah isi validate-invitation (tanpa peran/farm/izin).
type InvitationPreview struct {
	Name        string
	EmailMasked string
	ExpiresAt   time.Time
}

func (s *Service) checkRate(bucket, ip string, max int) error {
	if s.opts.disableRateLimits {
		return nil
	}
	if wait := s.limiter.Hit(bucket+"|"+ip, max); wait > 0 {
		return apperr.RateLimited(wait)
	}
	return nil
}

func invalidInvitation() *apperr.Error {
	return newErr(http.StatusUnprocessableEntity, codeInvitationInvalid, invitationInvMsg)
}

// ValidateInvitation — POST /v1/auth/validate-invitation (publik; 10 percobaan/menit per IP).
func (s *Service) ValidateInvitation(ctx context.Context, ip, token string) (*InvitationPreview, error) {
	if err := s.checkRate("validate", ip, validateRateMax); err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, invalidInvitation()
	}
	inv, err := s.st.invitationByHash(ctx, id.HashToken(token), false)
	if err != nil {
		return nil, internal(err)
	}
	if inv == nil || !inv.usable(s.now()) {
		return nil, invalidInvitation()
	}
	return &InvitationPreview{Name: inv.UserName, EmailMasked: maskEmail(inv.UserEmail), ExpiresAt: inv.ExpiresAt}, nil
}

// AcceptInvitation — POST /v1/auth/accept-invitation (publik; 5 percobaan/menit per IP). Tidak membuat sesi.
func (s *Service) AcceptInvitation(ctx context.Context, ip, token, newPassword string) error {
	if err := s.checkRate("accept", ip, acceptRateMax); err != nil {
		return err
	}
	var v apperr.Validation
	passwordCheck(&v, "new_password", newPassword)
	if err := v.Err(); err != nil {
		return err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return invalidInvitation()
	}
	inv, err := s.st.invitationByHash(ctx, id.HashToken(token), true) // FOR UPDATE: token sekali pakai
	if err != nil {
		return internal(err)
	}
	now := s.now()
	if inv == nil || !inv.usable(now) {
		return invalidInvitation()
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return internal(err)
	}
	if err := s.st.setPassword(ctx, inv.UserID, hash, false); err != nil {
		return internal(err)
	}
	if inv.Delivery == "email" { // tautannya hanya ada di kotak masuk alamat ini
		if err := s.st.markEmailVerified(ctx, inv.UserID, now); err != nil {
			return internal(err)
		}
	}
	if !inv.Pending {
		if err := s.notifyPasswordChanged(ctx, inv.UserEmail, inv.UserName); err != nil {
			return err
		}
	}
	if err := s.st.consumeInvitation(ctx, inv.ID, now); err != nil {
		return internal(err)
	}
	if err := s.st.revokeInvitations(ctx, inv.UserID, now); err != nil {
		return internal(err)
	}
	if err := s.st.revokeSessions(ctx, inv.UserID, ""); err != nil {
		return internal(err)
	}
	// Audit atas nama pemilik akun pada farm tempat undangan dibuat (permintaan ini publik, tanpa Principal).
	actx := auth.WithPrincipal(ctx, &auth.Principal{UserID: inv.UserID, FarmID: inv.FarmID, Name: inv.UserName, Permissions: rbac.NewSet()})
	return internal(audit.Write(actx, s.d.Q(ctx), audit.Entry{
		Action: "user.accept_invitation", EntityType: "user", EntityID: inv.UserID,
		Changes: map[string]any{"_label": inv.UserName, "password": map[string]any{"old": "***", "new": "***"}, "status": map[string]any{"old": inv.statusLabel(), "new": StatusActive}},
	}))
}
