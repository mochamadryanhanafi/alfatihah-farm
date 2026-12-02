package tim

import (
	"context"
	"regexp"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai.
// Dipakai PATCH parsial: field yang tidak dikirim tidak berubah; null mengosongkan field opsional.
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// Config adalah pengaturan farm yang dibaca server (kontrak §5.6: kewajiban foto bukti adalah pengaturan farm).
type Config struct {
	// RequireProofPhoto mewajibkan photo_upload_id saat menandai tugas selesai. Bawaan: opsional.
	RequireProofPhoto bool
}

// Service memuat aturan bisnis Tim Kandang.
type Service struct {
	d      *db.DB
	places Places
	files  FileURLs
	now    func() time.Time
	cfg    Config
}

// NewService merakit Service. places/files nil → adaptor bawaan (CachePlaces, tanpa URL berkas).
func NewService(d *db.DB, places Places, files FileURLs) *Service {
	if places == nil {
		places = NewCachePlaces(d)
	}
	if files == nil {
		files = NoFileURLs()
	}
	return &Service{d: d, places: places, files: files, now: time.Now}
}

// WithConfig mengatur pengaturan farm.
func (s *Service) WithConfig(c Config) *Service { s.cfg = c; return s }

// WithClock mengganti jam (uji).
func (s *Service) WithClock(now func() time.Time) *Service { s.now = now; return s }

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID melaporkan apakah s berbentuk UUID (mencegah galat cast di PostgreSQL → 500).
func IsUUID(s string) bool { return uuidRe.MatchString(s) }

func (s *Service) today() string { return Today(s.now()) }

// IsTeamManager = pengelola tim (employee.manage); syarat tambahan banyak aksi tugas (kontrak §5.6).
func IsTeamManager(p *auth.Principal) bool { return p.Can(PermEmployeeManage) }

// Lingkup performa (kontrak §5.8).
const (
	ScopeTeam = "team"
	ScopeSelf = "self"
)

// PerformanceScope menentukan lingkup performa pemanggil; "" bila tanpa performance.view.
func PerformanceScope(p *auth.Principal) string {
	switch {
	case !p.Can(PermPerformView):
		return ""
	case p.Can(PermPerformManage), p.EmployeeID == "":
		return ScopeTeam
	default:
		return ScopeSelf
	}
}

// --- penempatan: nama lewat port -----------------------------------------------------------

func (s *Service) fillPlaces(ctx context.Context, farmID string, places ...*Place) error {
	var ids []string
	seen := map[string]bool{}
	for _, pl := range places {
		if pl == nil {
			continue
		}
		for _, x := range []string{pl.PenID, pl.BlockID} {
			if x != "" && !seen[x] {
				seen[x] = true
				ids = append(ids, x)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := s.places.Names(ctx, farmID, ids)
	if err != nil {
		return err
	}
	for _, pl := range places {
		if pl != nil {
			pl.PenName, pl.BlockName = names[pl.PenID], names[pl.BlockID]
		}
	}
	return nil
}

func (s *Service) fillEmployees(ctx context.Context, farmID string, emps ...*Employee) error {
	var pls []*Place
	for _, e := range emps {
		if e.Placement != nil {
			pls = append(pls, e.Placement)
		}
	}
	if err := s.fillPlaces(ctx, farmID, pls...); err != nil {
		return err
	}
	for _, e := range emps {
		if e.PhotoUpload != "" {
			u, err := s.files.SignedURL(ctx, e.PhotoUpload, e.photoKey, 5*time.Minute)
			if err != nil {
				return err
			}
			e.PhotoURL = u
		}
	}
	return nil
}

// --- unggahan ---------------------------------------------------------------------------------

// claimUpload menandai unggahan milik pengguna (purpose cocok, belum dirujuk) sebagai dirujuk.
// Atomik; bila transaksi permintaan dibatalkan, penandaan ikut batal. ok=false → tidak ditemukan.
func (s *Service) claimUpload(ctx context.Context, p *auth.Principal, uploadID, purpose string) (bool, error) {
	if !IsUUID(uploadID) {
		return false, nil
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE uploads SET attached_at = $4
		WHERE id = $1 AND farm_id = $2 AND user_id = $3 AND purpose = $5 AND attached_at IS NULL`,
		uploadID, p.FarmID, p.UserID, s.now(), purpose)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// --- util ----------------------------------------------------------------------------------------

func trimmed(s string) string { return strings.TrimSpace(s) }

func runeLen(s string) int { return len([]rune(s)) }

func newID() string { return id.New() }

func internal(err error) error { return apperr.Internal(err) }

func stateConflictTask() error {
	return apperr.StateConflict("Status tugas sudah berubah. Muat ulang untuk melihat keadaan terbaru.")
}
