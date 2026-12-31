package admincore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// handler menerjemahkan HTTP ⇄ Service. DTO terpisah dari tipe domain.
type handler struct {
	svc      *Service
	clientIP func(*http.Request) string
}

func (h *handler) ip(r *http.Request) string {
	if h.clientIP != nil {
		return h.clientIP(r)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *handler) register(handle func(method, path string, h httpx.HandlerFunc)) {
	routes := []struct {
		method, path string
		fn           httpx.HandlerFunc
	}{
		{"GET", "/v1/settings/general", h.getGeneral},
		{"PATCH", "/v1/settings/general", h.updateGeneral},
		{"GET", "/v1/settings/numbering", h.getNumbering},
		{"PATCH", "/v1/settings/numbering", h.updateNumbering},
		{"POST", "/v1/settings/numbering/preview", h.previewNumbering},
		{"GET", "/v1/settings/document-templates", h.getTemplates},
		{"PATCH", "/v1/settings/document-templates", h.updateTemplates},
		{"GET", "/v1/settings/language", h.getLanguage},
		{"PATCH", "/v1/settings/language", h.updateLanguage},
		{"GET", "/v1/settings/system", h.getSystem},
		{"GET", "/v1/api-tokens", h.listTokens},
		{"POST", "/v1/api-tokens", h.createToken},
		{"DELETE", "/v1/api-tokens/{id}", h.revokeToken},
		{"GET", "/v1/users", h.listUsers},
		{"POST", "/v1/users", h.createUser},
		{"GET", "/v1/users/{id}", h.getUser},
		{"PATCH", "/v1/users/{id}", h.updateUser},
		{"POST", "/v1/users/{id}/reset-password", h.resetPassword},
		{"POST", "/v1/users/{id}/invitation", h.resendInvitation},
		{"POST", "/v1/employees/{id}/invitation", h.inviteEmployee},
		{"POST", "/v1/auth/forgot-password", h.forgotPassword},
		{"POST", "/v1/auth/validate-invitation", h.validateInvitation},
		{"POST", "/v1/auth/accept-invitation", h.acceptInvitation},
		{"GET", "/v1/roles", h.listRoles},
		{"POST", "/v1/roles", h.createRole},
		{"GET", "/v1/roles/{id}", h.getRole},
		{"PATCH", "/v1/roles/{id}", h.updateRole},
		{"DELETE", "/v1/roles/{id}", h.deleteRole},
		{"GET", "/v1/permissions", h.listPermissions},
		{"GET", "/v1/audit-logs", h.listAudit},
		{"GET", "/v1/audit-logs/{id}", h.getAudit},
	}
	for _, rt := range routes {
		handle(rt.method, rt.path, rt.fn)
	}
}

// --- pembantu --------------------------------------------------------------------------------

func writeEnvelope(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

func updatedAt(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := stamp(t)
	return &s
}

type offsetCursor struct {
	O int `json:"o"`
}

// pageParams membaca limit & kursor offset (daftar kecil: user, token).
func pageParams(r *http.Request) (httpx.ListQuery, int, error) {
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return lq, 0, err
	}
	var c offsetCursor
	if err := httpx.DecodeCursor(lq.Cursor, &c); err != nil {
		return lq, 0, err
	}
	if c.O < 0 {
		return lq, 0, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return lq, c.O, nil
}

func offsetPage(total, offset, n, limit int) httpx.Page {
	pg := httpx.Page{Total: total}
	if offset+n < total && n == limit {
		next := httpx.EncodeCursor(offsetCursor{O: offset + n})
		pg.NextCursor, pg.HasMore = &next, true
	}
	return pg
}

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type fileDTO struct {
	URL         *string `json:"url"`
	ContentType string  `json:"content_type,omitempty"`
	Size        int64   `json:"size,omitempty"`
}

func file(f *FileView) *fileDTO {
	if f == nil {
		return nil
	}
	return &fileDTO{URL: f.URL, ContentType: f.ContentType, Size: f.Size}
}

// --- pengaturan umum -------------------------------------------------------------------------

type companyDTO struct {
	CompanySettings
	Logo *fileDTO `json:"logo"`
}

// nullInt menulis angka atau null; dipakai field 💰 yang "null bila belum diisi (pakai bawaan), hilang
// (bukan null) bila peminta tak berizin finance.view/settings.manage" — beda dengan "belum diisi" (sama
// pola dengan internal/modules/ternak/views.go).
type nullInt struct{ v *int64 }

func (n nullInt) MarshalJSON() ([]byte, error) {
	if n.v == nil {
		return []byte("null"), nil
	}
	return fmt.Appendf(nil, "%d", *n.v), nil
}

// operationsDTO menimpa field 💰 OperationsSettings dengan versi `*nullInt` + `omitempty`: field itu sendiri
// dihilangkan tanpa izin (pointer luar nil); dengan izin, tampil sebagai angka atau `null` (belum diisi).
type operationsDTO struct {
	OperationsSettings
	MortalityDefaultPricePerKgAmount *nullInt `json:"mortality_default_price_per_kg_amount,omitempty"`
}

func toGeneral(g GeneralSettings, m SettingMeta, logo *FileView, showMoney bool) generalDTO {
	op := operationsDTO{OperationsSettings: g.Operations}
	if showMoney {
		op.MortalityDefaultPricePerKgAmount = &nullInt{g.Operations.MortalityDefaultPricePerKgAmount}
	}
	return generalDTO{Version: m.Version, Company: companyDTO{CompanySettings: g.Company, Logo: file(logo)}, Operations: op, UpdatedAt: updatedAt(m.UpdatedAt)}
}

type generalDTO struct {
	Version    int           `json:"version"`
	Company    companyDTO    `json:"company"`
	Operations operationsDTO `json:"operations"`
	UpdatedAt  *string       `json:"updated_at"`
}

func (h *handler) getGeneral(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	g, m, logo, err := h.svc.GetGeneral(r.Context(), p)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toGeneral(g, m, logo, h.svc.CanSeeGeneralMoney(p)))
}

func (h *handler) updateGeneral(w http.ResponseWriter, r *http.Request) error {
	var in GeneralPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	p := auth.From(r.Context())
	g, m, logo, err := h.svc.UpdateGeneral(r.Context(), p, in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toGeneral(g, m, logo, h.svc.CanSeeGeneralMoney(p)))
}

// --- nomor dokumen ---------------------------------------------------------------------------

type numberingDTO struct {
	Version         int               `json:"version"`
	Style           string            `json:"style"`
	FormalFixedCode *string           `json:"formal_fixed_code"`
	Prefixes        NumberingPrefixes `json:"prefixes"`
	Examples        map[string]string `json:"examples"`
	UpdatedAt       *string           `json:"updated_at"`
}

func toNumbering(n NumberingSettings, m SettingMeta, ex map[string]string) numberingDTO {
	return numberingDTO{Version: m.Version, Style: n.Style, FormalFixedCode: n.FormalFixedCode, Prefixes: n.Prefixes, Examples: ex, UpdatedAt: updatedAt(m.UpdatedAt)}
}

func (h *handler) getNumbering(w http.ResponseWriter, r *http.Request) error {
	n, m, ex, err := h.svc.GetNumbering(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toNumbering(n, m, ex))
}

func (h *handler) updateNumbering(w http.ResponseWriter, r *http.Request) error {
	var in NumberingPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	n, m, ex, err := h.svc.UpdateNumbering(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toNumbering(n, m, ex))
}

func (h *handler) previewNumbering(w http.ResponseWriter, r *http.Request) error {
	var in NumberingPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	ex, err := h.svc.PreviewNumbering(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"examples": ex})
}

// --- template dokumen ------------------------------------------------------------------------

type signatureDTO struct {
	URL *string `json:"url"`
}

type signerDTO struct {
	Name              *string       `json:"name"`
	Title             *string       `json:"title"`
	SignatureUploadID *string       `json:"signature_upload_id"`
	Signature         *signatureDTO `json:"signature"`
}

type receiptDTO struct {
	Instagram  *string   `json:"instagram"`
	AdminPhone *string   `json:"admin_phone"`
	Note       *string   `json:"note"`
	Receiver   signerDTO `json:"receiver"`
	Approver   signerDTO `json:"approver"`
}

type chillerDTO struct {
	RatePerKmAmount                 *int64 `json:"rate_per_km_amount,omitempty"`
	DriverOvertimeRatePerHourAmount *int64 `json:"driver_overtime_rate_per_hour_amount,omitempty"`
	WorkStartTime                   string `json:"work_start_time"`
	WorkEndTime                     string `json:"work_end_time"`
}

type templatesDTO struct {
	Version           int         `json:"version"`
	Bank              BankInfo    `json:"bank"`
	Signatory         PersonTitle `json:"signatory"`
	DefaultTaxPercent float64     `json:"default_tax_percent"`
	InvoiceFooter     *string     `json:"invoice_footer"`
	Receipt           receiptDTO  `json:"receipt"`
	Chiller           chillerDTO  `json:"chiller"`
	UpdatedAt         *string     `json:"updated_at"`
}

func toTemplates(tv *TemplatesView, m SettingMeta) templatesDTO {
	sig := func(s SignerInfo, f *FileView) signerDTO {
		d := signerDTO{Name: s.Name, Title: s.Title, SignatureUploadID: s.SignatureUploadID}
		if f != nil {
			d.Signature = &signatureDTO{URL: f.URL}
		}
		return d
	}
	t := tv.DocumentTemplates
	d := templatesDTO{
		Version: m.Version, Bank: t.Bank, Signatory: t.Signatory, DefaultTaxPercent: t.DefaultTaxPercent, InvoiceFooter: t.InvoiceFooter,
		Receipt: receiptDTO{Instagram: t.Receipt.Instagram, AdminPhone: t.Receipt.AdminPhone, Note: t.Receipt.Note,
			Receiver: sig(t.Receipt.Receiver, tv.ReceiverSignature), Approver: sig(t.Receipt.Approver, tv.ApproverSignature)},
		Chiller:   chillerDTO{WorkStartTime: t.Chiller.WorkStartTime, WorkEndTime: t.Chiller.WorkEndTime},
		UpdatedAt: updatedAt(m.UpdatedAt),
	}
	if tv.ShowMoney { // 💰 dihilangkan (bukan null) tanpa izin
		a, b := t.Chiller.RatePerKmAmount, t.Chiller.DriverOvertimeRatePerHourAmount
		d.Chiller.RatePerKmAmount, d.Chiller.DriverOvertimeRatePerHourAmount = &a, &b
	}
	return d
}

func (h *handler) getTemplates(w http.ResponseWriter, r *http.Request) error {
	tv, m, err := h.svc.GetTemplates(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTemplates(tv, m))
}

func (h *handler) updateTemplates(w http.ResponseWriter, r *http.Request) error {
	var in TemplatesPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	tv, m, err := h.svc.UpdateTemplates(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTemplates(tv, m))
}

// --- bahasa ----------------------------------------------------------------------------------

type languageDTO struct {
	DefaultLanguage string   `json:"default_language"`
	Supported       []string `json:"supported"`
	Version         int      `json:"version"`
}

func (h *handler) getLanguage(w http.ResponseWriter, r *http.Request) error {
	l, m, err := h.svc.GetLanguage(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, languageDTO{l.DefaultLanguage, SupportedLanguages, m.Version})
}

func (h *handler) updateLanguage(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Version         *int        `json:"version"`
		DefaultLanguage Opt[string] `json:"default_language"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	l, m, err := h.svc.UpdateLanguage(r.Context(), auth.From(r.Context()), in.Version, in.DefaultLanguage)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, languageDTO{l.DefaultLanguage, SupportedLanguages, m.Version})
}

// --- sistem ----------------------------------------------------------------------------------

func (h *handler) getSystem(w http.ResponseWriter, r *http.Request) error {
	si, err := h.svc.GetSystem(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	type countDTO struct {
		Key   string `json:"key"`
		Label string `json:"label"`
		Count int64  `json:"count"`
	}
	counts := make([]countDTO, len(si.Counts))
	for i, c := range si.Counts {
		counts[i] = countDTO{c.Key, c.Label, c.Count}
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{
		"app":               map[string]any{"api_version": si.APIVersion, "build": si.Build, "web_version": nil},
		"runtime":           map[string]any{"environment": si.Environment, "time_zone": "Asia/Jakarta", "server_time": stamp(si.ServerTime)},
		"database":          map[string]any{"engine": "PostgreSQL", "version": si.DBVersion, "status": si.DBStatus},
		"data":              map[string]any{"counts": counts, "last_alert_at": stampPtr(si.LastAlertAt)},
		"maintenance_notes": si.MaintenanceNotes,
	})
}

// --- token API -------------------------------------------------------------------------------

type apiTokenDTO struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Prefix     string  `json:"prefix"`
	User       refDTO  `json:"user"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
	ExpiresOn  *string `json:"expires_on"`
	Farm       refDTO  `json:"farm"`
}

func toTokenDTO(t APIToken) apiTokenDTO {
	d := apiTokenDTO{ID: t.ID, Name: t.Name, Prefix: t.Prefix, User: refDTO{t.UserID, t.UserName}, CreatedAt: stamp(t.CreatedAt),
		LastUsedAt: stampPtr(t.LastUsedAt), Farm: refDTO{t.FarmID, t.FarmName}}
	if t.ExpiresOn != nil {
		s := httpx.FormatDate(*t.ExpiresOn)
		d.ExpiresOn = &s
	}
	return d
}

func (h *handler) listTokens(w http.ResponseWriter, r *http.Request) error {
	lq, off, err := pageParams(r)
	if err != nil {
		return err
	}
	items, total, err := h.svc.ListAPITokens(r.Context(), auth.From(r.Context()), lq.Q, lq.Sort, lq.Limit, off)
	if err != nil {
		return err
	}
	out := make([]apiTokenDTO, len(items))
	for i, t := range items {
		out[i] = toTokenDTO(t)
	}
	return httpx.List(w, out, offsetPage(total, off, len(items), lq.Limit), nil)
}

func (h *handler) createToken(w http.ResponseWriter, r *http.Request) error {
	var in APITokenInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	t, secret, err := h.svc.CreateAPIToken(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	// Rahasia hanya ada di respons ini; salinan untuk pemutaran ulang idempotensi dibersihkan oleh trigger
	// admincore_strip_api_token_secret (migrasi 0700) dan diberi peringatan secret_already_shown.
	return httpx.JSON(w, http.StatusCreated, struct {
		apiTokenDTO
		Secret string `json:"secret"`
	}{toTokenDTO(*t), secret})
}

func (h *handler) revokeToken(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.RevokeAPIToken(r.Context(), auth.From(r.Context()), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// --- user ------------------------------------------------------------------------------------

type userDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	Phone       *string `json:"phone"`
	Language    string  `json:"language"`
	Status      string  `json:"status"`
	IsActive    bool    `json:"is_active"`
	LastLoginAt *string `json:"last_login_at"`
	Memberships []struct {
		Farm refDTO `json:"farm"`
		Role struct {
			ID   string `json:"id"`
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"role"`
	} `json:"memberships"`
	Employee   *refDTO `json:"employee"`
	Invitation *struct {
		SentAt    string `json:"sent_at"`
		ExpiresAt string `json:"expires_at"`
	} `json:"invitation"`
	EmailVerifiedAt    *string  `json:"email_verified_at"`
	MustChangePassword bool     `json:"must_change_password"`
	Version            *int     `json:"version,omitempty"` // hanya detail
	AllowedActions     []string `json:"allowed_actions"`
}

func toUserDTO(u UserView, detail bool) userDTO {
	d := userDTO{ID: u.ID, Name: u.Name, Email: u.Email, Phone: u.Phone, Language: u.Language, Status: u.Status, IsActive: u.IsActive,
		LastLoginAt: stampPtr(u.LastLoginAt), EmailVerifiedAt: stampPtr(u.EmailVerifiedAt), MustChangePassword: u.MustChange, AllowedActions: u.AllowedActions}
	d.Memberships = make([]struct {
		Farm refDTO `json:"farm"`
		Role struct {
			ID   string `json:"id"`
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"role"`
	}, len(u.Memberships))
	for i, m := range u.Memberships {
		d.Memberships[i].Farm = refDTO{m.Farm.ID, m.Farm.Name}
		d.Memberships[i].Role.ID, d.Memberships[i].Role.Code, d.Memberships[i].Role.Name = m.Role.ID, m.Role.Code, m.Role.Name
	}
	if u.Employee != nil {
		d.Employee = &refDTO{u.Employee.ID, u.Employee.Name}
	}
	if u.Invitation != nil {
		d.Invitation = &struct {
			SentAt    string `json:"sent_at"`
			ExpiresAt string `json:"expires_at"`
		}{stamp(u.Invitation.SentAt), stamp(u.Invitation.ExpiresAt)}
	}
	if detail {
		v := u.Version
		d.Version = &v
	}
	return d
}

type invitationDTO struct {
	ExpiresAt string `json:"expires_at"`
	Delivery  string `json:"delivery"`
	SetupURL  string `json:"setup_url,omitempty"`
	Failed    bool   `json:"delivery_failed"`
}

func toInvitation(i *InvitationResult) *invitationDTO {
	if i == nil {
		return nil
	}
	return &invitationDTO{ExpiresAt: stamp(i.ExpiresAt), Delivery: i.Delivery, SetupURL: i.SetupURL, Failed: i.Failed}
}

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) error {
	lq, off, err := pageParams(r)
	if err != nil {
		return err
	}
	f := UserFilter{Q: lq.Q, RoleID: r.URL.Query().Get("role_id"), Status: lq.Status, Sort: lq.Sort, Limit: lq.Limit, Offset: off}
	items, total, sum, err := h.svc.ListUsers(r.Context(), auth.From(r.Context()), f)
	if err != nil {
		return err
	}
	out := make([]userDTO, len(items))
	for i, u := range items {
		out[i] = toUserDTO(u, false)
	}
	return httpx.List(w, out, offsetPage(total, off, len(items), lq.Limit),
		map[string]int{"active_count": sum.Active, "invited_count": sum.Invited, "inactive_count": sum.Inactive})
}

func (h *handler) createUser(w http.ResponseWriter, r *http.Request) error {
	var in UserCreate
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u, inv, err := h.svc.CreateUser(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return writeEnvelope(w, http.StatusCreated, map[string]any{"data": toUserDTO(*u, true), "invitation": toInvitation(inv)})
}

func (h *handler) getUser(w http.ResponseWriter, r *http.Request) error {
	u, err := h.svc.GetUser(r.Context(), auth.From(r.Context()), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toUserDTO(*u, true))
}

func (h *handler) updateUser(w http.ResponseWriter, r *http.Request) error {
	var in UserPatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u, err := h.svc.UpdateUser(r.Context(), auth.From(r.Context()), r.PathValue("id"), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toUserDTO(*u, true))
}

func (h *handler) resetPassword(w http.ResponseWriter, r *http.Request) error {
	var in ResetPasswordInput
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	inv, err := h.svc.ResetPassword(r.Context(), auth.From(r.Context()), r.PathValue("id"), in)
	if err != nil {
		return err
	}
	if inv == nil {
		return httpx.NoContent(w)
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"invitation": toInvitation(inv)})
}

func (h *handler) resendInvitation(w http.ResponseWriter, r *http.Request) error {
	if err := decodeEmpty(r); err != nil {
		return err
	}
	inv, err := h.svc.ResendInvitation(r.Context(), auth.From(r.Context()), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"invitation": toInvitation(inv)})
}

// decodeEmpty menerima body kosong atau objek kosong ({}); selain itu ditolak.
func decodeEmpty(r *http.Request) error {
	var m map[string]any
	if err := httpx.Decode(r, &m); err != nil {
		if ae, ok := err.(*apperr.Error); ok && ae.Message == "Body permintaan kosong." {
			return nil
		}
		return err
	}
	if len(m) > 0 {
		return apperr.BadRequest("Body permintaan tidak valid.")
	}
	return nil
}

func (h *handler) inviteEmployee(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email  string      `json:"email"`
		RoleID Opt[string] `json:"role_id"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	u, inv, err := h.svc.InviteEmployee(r.Context(), auth.From(r.Context()), r.PathValue("id"), in.Email, in.RoleID)
	if err != nil {
		return err
	}
	return writeEnvelope(w, http.StatusCreated, map[string]any{"data": toUserDTO(*u, true), "invitation": toInvitation(inv)})
}

// forgotMinTime menyamakan lama jawaban, supaya selisih waktu tidak membocorkan email mana yang terdaftar.
const forgotMinTime = 300 * time.Millisecond

func (h *handler) forgotPassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Email string `json:"email"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	start := time.Now()
	if err := h.svc.ForgotPassword(r.Context(), h.ip(r), in.Email); err != nil {
		return err
	}
	time.Sleep(time.Until(start.Add(forgotMinTime)))
	return httpx.NoContent(w)
}

func (h *handler) validateInvitation(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token string `json:"token"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	pv, err := h.svc.ValidateInvitation(r.Context(), h.ip(r), in.Token)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"name": pv.Name, "email_masked": pv.EmailMasked, "expires_at": stamp(pv.ExpiresAt)})
}

func (h *handler) acceptInvitation(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if err := h.svc.AcceptInvitation(r.Context(), h.ip(r), in.Token, in.NewPassword); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// --- role & izin -----------------------------------------------------------------------------

type roleDTO struct {
	ID              string   `json:"id"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     *string  `json:"description"`
	IsSystem        bool     `json:"is_system"`
	HomeVariant     string   `json:"home_variant"`
	CanManageOnWeb  bool     `json:"can_manage_on_web"`
	UserCount       int      `json:"user_count"`
	PermissionCount int      `json:"permission_count"`
	AllowedActions  []string `json:"allowed_actions"`
}

type roleDetailDTO struct {
	roleDTO
	Permissions []string `json:"permissions"`
	Version     int      `json:"version"`
}

func toRoleDTO(p *auth.Principal, r Role) roleDTO {
	return roleDTO{ID: r.ID, Code: r.Code, Name: r.Name, Description: r.Description, IsSystem: r.IsSystem, HomeVariant: r.HomeVariant,
		CanManageOnWeb: r.CanManageOnWeb, UserCount: r.UserCount, PermissionCount: r.PermissionCount, AllowedActions: RoleAllowedActions(p, &r)}
}

func toRoleDetail(p *auth.Principal, r *Role) roleDetailDTO {
	perms := r.Permissions
	if perms == nil {
		perms = []string{}
	}
	return roleDetailDTO{roleDTO: toRoleDTO(p, *r), Permissions: perms, Version: r.Version}
}

func (h *handler) listRoles(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	roles, err := h.svc.ListRoles(r.Context(), p, r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	out := make([]roleDTO, len(roles))
	for i, x := range roles {
		out[i] = toRoleDTO(p, x)
	}
	return httpx.JSON(w, http.StatusOK, out)
}

func (h *handler) createRole(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var in RolePatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	if in.Version != nil {
		return apperr.BadRequest("Field version tidak dipakai pada pembuatan role.")
	}
	role, err := h.svc.CreateRole(r.Context(), p, in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toRoleDetail(p, role))
}

func (h *handler) getRole(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	role, err := h.svc.GetRole(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toRoleDetail(p, role))
}

func (h *handler) updateRole(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var in RolePatch
	if err := httpx.Decode(r, &in); err != nil {
		return err
	}
	role, err := h.svc.UpdateRole(r.Context(), p, r.PathValue("id"), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toRoleDetail(p, role))
}

func (h *handler) deleteRole(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteRole(r.Context(), auth.From(r.Context()), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (h *handler) listPermissions(w http.ResponseWriter, r *http.Request) error {
	mods, n := h.svc.Catalog(auth.From(r.Context()))
	type actionDTO struct {
		Key        string `json:"key"`
		Permission string `json:"permission"`
		Label      string `json:"label"`
		Grantable  bool   `json:"grantable"`
	}
	type moduleDTO struct {
		Module   string      `json:"module"`
		Label    string      `json:"label"`
		Wildcard string      `json:"wildcard"`
		Actions  []actionDTO `json:"actions"`
	}
	data := make([]moduleDTO, len(mods))
	for i, m := range mods {
		md := moduleDTO{Module: m.Module, Label: m.Label, Wildcard: m.Wildcard, Actions: make([]actionDTO, len(m.Actions))}
		for j, a := range m.Actions {
			md.Actions[j] = actionDTO(a)
		}
		data[i] = md
	}
	body, err := json.Marshal(map[string]any{"data": data, "summary": map[string]int{"module_count": len(mods), "permission_count": n}})
	if err != nil {
		return apperr.Internal(err)
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, etag) {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(append(body, '\n'))
	return nil
}

// --- audit -----------------------------------------------------------------------------------

type auditDTO struct {
	ID             string   `json:"id"`
	OccurredAt     string   `json:"occurred_at"`
	Actor          *refDTO  `json:"actor"`
	Action         string   `json:"action"`
	Module         string   `json:"module"`
	RecordType     string   `json:"record_type"`
	RecordID       *string  `json:"record_id"`
	RecordLabel    *string  `json:"record_label"`
	ChangesPreview []Change `json:"changes_preview,omitempty"`
	Changes        []Change `json:"changes,omitempty"`
	Reason         *string  `json:"reason"`
	IP             *string  `json:"ip"`
	UserAgent      *string  `json:"user_agent,omitempty"`
	RequestID      string   `json:"request_id"`
}

func toAuditDTO(e AuditEntry, detail bool) auditDTO {
	d := auditDTO{ID: e.ID, OccurredAt: stamp(e.OccurredAt), Action: e.Action, Module: e.Module, RecordType: e.RecordType,
		RecordID: e.RecordID, RecordLabel: e.RecordLabel, Reason: e.Reason, IP: e.IP, RequestID: e.RequestID}
	if e.ActorID != "" {
		d.Actor = &refDTO{e.ActorID, e.ActorName}
	}
	if detail {
		d.Changes, d.UserAgent = e.Changes, e.UserAgent
		if d.Changes == nil {
			d.Changes = []Change{}
		}
	} else {
		d.ChangesPreview = e.Changes
		if d.ChangesPreview == nil {
			d.ChangesPreview = []Change{}
		}
	}
	return d
}

func (h *handler) listAudit(w http.ResponseWriter, r *http.Request) error {
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	q := r.URL.Query()
	f := AuditFilter{Q: lq.Q, Module: q.Get("module"), RecordType: q.Get("record_type"), Limit: lq.Limit}
	if f.Cursor, err = ParseAuditCursor(lq.Cursor); err != nil {
		return err
	}
	for _, kv := range []struct {
		name string
		dst  *time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if s := q.Get(kv.name); s != "" {
			d, err := httpx.ParseDate(s)
			if err != nil {
				return apperr.BadRequest("Parameter " + kv.name + " wajib berformat YYYY-MM-DD.")
			}
			*kv.dst = d
		}
	}
	if f.ActorID = q.Get("actor_id"); f.ActorID != "" && !id.Valid(f.ActorID) {
		return apperr.BadRequest("Parameter actor_id tidak valid.")
	}
	if f.RecordID = q.Get("record_id"); f.RecordID != "" && !id.Valid(f.RecordID) {
		return apperr.BadRequest("Parameter record_id tidak valid.")
	}
	if s := q.Get("action"); s != "" {
		f.Actions = strings.Split(s, ",")
	}
	items, total, more, err := h.svc.ListAudit(r.Context(), auth.From(r.Context()), f)
	if err != nil {
		return err
	}
	out := make([]auditDTO, len(items))
	for i, e := range items {
		out[i] = toAuditDTO(e, false)
	}
	pg := httpx.Page{Total: total}
	if more && len(items) > 0 {
		next := EncodeAuditCursor(items[len(items)-1])
		pg.NextCursor, pg.HasMore = &next, true
	}
	return httpx.List(w, out, pg, nil)
}

func (h *handler) getAudit(w http.ResponseWriter, r *http.Request) error {
	e, err := h.svc.GetAudit(r.Context(), auth.From(r.Context()), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toAuditDTO(*e, true))
}
