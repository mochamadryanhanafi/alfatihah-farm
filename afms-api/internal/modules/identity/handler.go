package identity

import (
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct {
	svc      *Service
	clientIP func(*http.Request) string
}

// NewHandler membuat Handler. clientIP menentukan alamat klien untuk pembatas login (lihat
// platform/clientip); nil = alamat koneksi langsung.
func NewHandler(svc *Service, clientIP func(*http.Request) string) *Handler {
	if clientIP == nil {
		clientIP = remoteHost
	}
	return &Handler{svc: svc, clientIP: clientIP}
}

// Register mendaftarkan rute yang sudah diimplementasikan. Baris-barisnya harus sama
// dengan tabel "Indeks endpoint" di docs/endpoints/01-inti-umum.md.
func (h *Handler) Register(r *httpx.Router) {
	r.Handle(httpx.Route{Method: "POST", Path: "/v1/auth/login", Permission: httpx.PermPublic, Screen: "AFMS-002", Handler: "identity.Login"}, h.Login)
	r.Handle(httpx.Route{Method: "POST", Path: "/v1/auth/refresh", Permission: httpx.PermPublic, Screen: "AFMS-001, AFMS-014", Handler: "identity.Refresh"}, h.Refresh)
	r.Handle(httpx.Route{Method: "POST", Path: "/v1/auth/logout", Permission: httpx.PermAuthOnly, Screen: "AFMS-901", Handler: "identity.Logout"}, h.Logout)
	r.Handle(httpx.Route{Method: "GET", Path: "/v1/me", Permission: httpx.PermAuthOnly, Screen: "AFMS-001, AFMS-002, AFMS-901", Handler: "identity.GetMe"}, h.GetMe)
	r.Handle(httpx.Route{Method: "GET", Path: "/v1/farms", Permission: httpx.PermAuthOnly, Screen: "AFMS-013", Handler: "identity.ListFarms"}, h.ListFarms)
}

// --- DTO (docs/endpoints/01-inti-umum.md §4.3–§4.6) ----------------------------

type tokenPairDTO struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresAt string `json:"refresh_expires_at"`
}

type linkedEmployeeDTO struct {
	ID string `json:"id"`
}

type farmAccessDTO struct {
	ID             string             `json:"id"`
	Name           string             `json:"name"`
	ShortName      string             `json:"short_name"`
	Location       *string            `json:"location"`
	RoleCode       string             `json:"role_code"`
	RoleLabel      string             `json:"role_label"`
	Permissions    []string           `json:"permissions"`
	CanManageOnWeb bool               `json:"can_manage_on_web"`
	Employee       *linkedEmployeeDTO `json:"employee"`
}

type meDTO struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	DisplayName          string          `json:"display_name"`
	Email                string          `json:"email"`
	Phone                *string         `json:"phone"`
	Language             string          `json:"language"`
	Version              int             `json:"version"`
	MustChangePassword   bool            `json:"must_change_password"`
	PasswordCodeRequired bool            `json:"password_code_required"`
	Farms                []farmAccessDTO `json:"farms"`
}

type loginResponse struct {
	tokenPairDTO
	User meDTO `json:"user"`
}

type farmDTO struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ShortName string  `json:"short_name"`
	Location  *string `json:"location"`
	RoleLabel string  `json:"role_label"`
}

func toTokens(t Tokens) tokenPairDTO {
	return tokenPairDTO{
		AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: "Bearer", ExpiresIn: t.ExpiresIn,
		RefreshExpiresAt: t.RefreshExpiresAt.In(httpx.Jakarta).Format(time.RFC3339),
	}
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func sortedMemberships(u *User) []Membership {
	ms := append([]Membership(nil), u.Memberships...)
	sort.Slice(ms, func(i, j int) bool { return ms[i].FarmName < ms[j].FarmName })
	return ms
}

func toMe(u *User) meDTO {
	d := meDTO{
		ID: u.ID, Name: u.Name, DisplayName: u.DisplayName, Email: u.Email, Phone: nullable(u.Phone),
		Language: u.Language, Version: u.Version, Farms: []farmAccessDTO{},
		MustChangePassword: u.MustChangePassword, PasswordCodeRequired: u.PasswordCodeRequired,
	}
	if d.DisplayName == "" {
		d.DisplayName = u.Name
	}
	for _, m := range sortedMemberships(u) {
		perms := m.Permissions
		if perms == nil {
			perms = []string{}
		}
		f := farmAccessDTO{
			ID: m.FarmID, Name: m.FarmName, ShortName: m.FarmShortName, Location: nullable(m.FarmLocation),
			RoleCode: m.RoleCode, RoleLabel: m.RoleLabel, Permissions: perms, CanManageOnWeb: m.CanManageOnWeb,
		}
		// Penempatan (pen/block/shift) diisi modul employee setelah diimplementasikan.
		if u.EmployeeID != "" {
			f.Employee = &linkedEmployeeDTO{ID: u.EmployeeID}
		}
		d.Farms = append(d.Farms, f)
	}
	return d
}

// Login — POST /v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	u, tok, err := h.svc.Login(r.Context(), req.Email, req.Password, h.clientIP(r))
	if err != nil {
		return err
	}
	// Halaman verifikasi hanya ada di web. Galat ini membatalkan transaksi permintaan, termasuk sesi yang baru dibuat.
	if u.MustChangePassword && r.Header.Get("X-App-Platform") == "android" {
		return apperr.PasswordChangeRequired()
	}
	return httpx.JSON(w, http.StatusOK, loginResponse{tokenPairDTO: toTokens(tok), User: toMe(u)})
}

// Refresh — POST /v1/auth/refresh
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	tok, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toTokens(tok))
}

// Logout — POST /v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := h.svc.Logout(r.Context(), token); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// GetMe — GET /v1/me
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) error {
	u, err := h.svc.Me(r.Context(), auth.From(r.Context()).UserID)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toMe(u))
}

// ListFarms — GET /v1/farms (sheet Pilih Farm; tanpa paging)
func (h *Handler) ListFarms(w http.ResponseWriter, r *http.Request) error {
	u, err := h.svc.Me(r.Context(), auth.From(r.Context()).UserID)
	if err != nil {
		return err
	}
	out := []farmDTO{}
	for _, m := range sortedMemberships(u) {
		out = append(out, farmDTO{ID: m.FarmID, Name: m.FarmName, ShortName: m.FarmShortName, Location: nullable(m.FarmLocation), RoleLabel: m.RoleLabel})
	}
	return httpx.JSON(w, http.StatusOK, out)
}

// remoteHost mengambil alamat dari koneksi langsung (bawaan bila tanpa proxy tepercaya).
func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
