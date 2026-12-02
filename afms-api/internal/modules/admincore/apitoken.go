package admincore

import (
	"context"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// PermAPITokenManage adalah izin kelola token API.
const (
	PermAPITokenManage = "api_token.manage"

	tokenPrefixLen  = 13 // "afms_pat_ab12"
	maxActiveTokens = 20
	secretPrefix    = "afms_pat_"
)

// APIToken adalah satu token aktif (tanpa rahasia).
type APIToken struct {
	ID         string
	Name       string
	Prefix     string
	UserID     string
	UserName   string
	CreatedAt  time.Time
	LastUsedAt *time.Time
	ExpiresOn  *time.Time // tanggal kalender farm
	FarmID     string
	FarmName   string
}

// APITokenInput adalah isian POST /v1/api-tokens.
type APITokenInput struct {
	Name      Opt[string] `json:"name"`
	ExpiresOn Opt[string] `json:"expires_on"`
}

// ListAPITokens — GET /v1/api-tokens (token aktif semua pemilik di farm aktif).
func (s *Service) ListAPITokens(ctx context.Context, p *auth.Principal, q, sort string, limit, offset int) ([]APIToken, int, error) {
	switch sort {
	case "", "-created_at", "created_at", "name", "-name", "-last_used_at":
	default:
		return nil, 0, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	items, total, err := s.st.listAPITokens(ctx, p.FarmID, jakartaDate(s.now()), q, sort, limit, offset)
	return items, total, internal(err)
}

// CreateAPIToken — POST /v1/api-tokens. Mengembalikan token dan RAHASIA penuhnya (hanya ini satu-satunya kesempatan).
func (s *Service) CreateAPIToken(ctx context.Context, p *auth.Principal, in APITokenInput) (*APIToken, string, error) {
	var v apperr.Validation
	name := strings.TrimSpace(in.Name.Value)
	switch {
	case in.Name.Null || runes(name) < 3:
		v.Add("name", apperr.FieldRequired, "Nama token wajib diisi (minimal 3 karakter).")
	case runes(name) > 60:
		v.Add("name", apperr.FieldTooLong, "Nama token maksimal 60 karakter.")
	}
	today := jakartaDate(s.now())
	var expires *time.Time
	if in.ExpiresOn.Set && !in.ExpiresOn.Null && strings.TrimSpace(in.ExpiresOn.Value) != "" {
		d, err := httpx.ParseDate(strings.TrimSpace(in.ExpiresOn.Value))
		if err != nil || !d.After(today) || d.After(today.AddDate(0, 0, 365)) {
			v.Add("expires_on", apperr.FieldOutOfRange, "Tanggal kedaluwarsa harus antara besok dan 365 hari ke depan.")
		} else {
			expires = &d
		}
	}
	if err := v.Err(); err != nil {
		return nil, "", err
	}
	// Kunci baris pemilik agar dua pembuatan paralel tidak melewati batas 20 token.
	if err := s.st.lockUser(ctx, p.UserID); err != nil {
		return nil, "", internal(err)
	}
	n, err := s.st.countActiveTokens(ctx, p.UserID, today)
	if err != nil {
		return nil, "", internal(err)
	}
	if n >= maxActiveTokens {
		return nil, "", apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "name", Code: apperr.FieldNotAllowed, Message: "Batas 20 token aktif tercapai."})
	}
	secret := secretPrefix + id.Token()
	t := &APIToken{
		ID: id.New(), Name: name, Prefix: secret[:tokenPrefixLen], UserID: p.UserID, UserName: p.Name,
		CreatedAt: s.now(), ExpiresOn: expires, FarmID: p.FarmID,
	}
	if err := s.st.insertAPIToken(ctx, t, id.HashToken(secret)); err != nil {
		return nil, "", internal(err)
	}
	fn, err := s.st.farmName(ctx, p.FarmID)
	if err != nil {
		return nil, "", internal(err)
	}
	t.FarmName = fn
	if err := s.writeAudit(ctx, "api_token.create", "api_token", t.ID, name, "", map[string]any{
		"name": map[string]any{"old": nil, "new": name}, "prefix": map[string]any{"old": nil, "new": t.Prefix},
	}); err != nil {
		return nil, "", internal(err)
	}
	return t, secret, nil
}

// RevokeAPIToken — DELETE /v1/api-tokens/{id} (token siapa pun di farm aktif).
func (s *Service) RevokeAPIToken(ctx context.Context, p *auth.Principal, tokenID string) error {
	if !id.Valid(tokenID) {
		return apperr.NotFound()
	}
	name, ok, err := s.st.revokeAPIToken(ctx, p.FarmID, tokenID, p.UserID)
	if err != nil {
		return internal(err)
	}
	if !ok {
		return apperr.NotFound()
	}
	return internal(s.writeAudit(ctx, "api_token.delete", "api_token", tokenID, name, "", map[string]any{
		"revoked": map[string]any{"old": false, "new": true},
	}))
}

// TokenOwner adalah pemilik token API yang valid (hasil ResolveToken).
type TokenOwner struct {
	TokenID string
	UserID  string
	FarmID  string
}

// ResolveToken memvalidasi token API "afms_pat_…" untuk adaptor autentikasi (dirakit koordinator; modul identity
// belum memanggilnya). nil, nil bila token tak dikenal, dicabut, kedaluwarsa, pemilik nonaktif, atau pemilik tak lagi
// anggota farm tokennya. Memperbarui last_used_at; pemakaian pertama dicatat di audit (tanpa rahasia).
func (s *Service) ResolveToken(ctx context.Context, token string) (*TokenOwner, error) {
	if !strings.HasPrefix(token, secretPrefix) {
		return nil, nil
	}
	o, first, err := s.st.resolveToken(ctx, id.HashToken(token), jakartaDate(s.now()))
	if err != nil || o == nil {
		return nil, err
	}
	if first {
		actx := auth.WithPrincipal(ctx, &auth.Principal{UserID: o.UserID, FarmID: o.FarmID, Permissions: rbac.NewSet()})
		if err := s.writeAudit(actx, "api_token.other", "api_token", o.TokenID, "", "", map[string]any{"first_use": map[string]any{"old": false, "new": true}}); err != nil {
			return nil, err
		}
	}
	return o, nil
}
