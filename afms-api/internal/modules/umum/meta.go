package umum

import (
	"context"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Meta adalah isi GET /v1/meta (docs/endpoints/01-inti-umum.md §4.7).
type Meta struct {
	ServerVersion    string
	ServerTime       time.Time
	MinVersion       string
	LatestVersion    string
	StoreURL         string
	MaintenanceOn    bool
	MaintenanceEnds  *time.Time
	WebURL           string
	PrivacyPolicyURL string
	AdminContact     *AdminContact // nil = dihilangkan
}

// AdminContact adalah kontak admin farm (subteks "Hubungi admin farm").
type AdminContact struct{ Name, Phone string }

// Meta membaca status server. bearer/farmID opsional: token sah + farm yang diikuti pengguna menambah
// admin_contact; token tidak sah DIABAIKAN (bukan 401).
func (s *Service) Meta(ctx context.Context, bearer, farmID string) (*Meta, error) {
	set := s.settings
	m := &Meta{
		ServerVersion: set.ServerVersion, ServerTime: s.now(), MinVersion: set.MinAppVersion, LatestVersion: set.LatestAppVersion,
		StoreURL: set.StoreURL, MaintenanceOn: set.Maintenance, WebURL: set.WebURL, PrivacyPolicyURL: set.PrivacyURL,
	}
	if m.MinVersion == "" {
		m.MinVersion = "1.0.0"
	}
	if !set.MaintenanceEnds.IsZero() {
		t := set.MaintenanceEnds
		m.MaintenanceEnds = &t
	}
	if s.auth == nil || bearer == "" || !id.Valid(farmID) {
		return m, nil
	}
	p, err := s.auth.Authenticate(ctx, bearer, farmID)
	if err != nil || p == nil || p.FarmID == "" {
		return m, nil
	}
	var c AdminContact
	err = s.db.Q(ctx).QueryRow(ctx, `SELECT name, phone FROM farm_admin_contacts WHERE farm_id = $1`, p.FarmID).Scan(&c.Name, &c.Phone)
	switch {
	case err == nil:
		m.AdminContact = &c
	case !db.IsNoRows(err):
		return nil, apperr.Internal(err)
	}
	return m, nil
}

func bearerToken(authorization string) string {
	t, _ := strings.CutPrefix(authorization, "Bearer ")
	return strings.TrimSpace(t)
}
