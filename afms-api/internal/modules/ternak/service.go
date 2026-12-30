package ternak

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/period"
)

// Service memuat aturan bisnis modul Ternak. Handler tanpa aturan; service tanpa net/http.
type Service struct {
	d     *db.DB
	st    *Store
	ports Ports
	now   func() time.Time
}

// NewService merakit service. Port yang nil diganti stub aman (tanpa efek) agar modul tetap dapat dites.
func NewService(d *db.DB, ports Ports) *Service {
	if ports.Settings == nil {
		ports.Settings = defaultSettings{}
	}
	if ports.Notifier == nil {
		ports.Notifier = noopNotifier{}
	}
	if ports.Commitments == nil {
		ports.Commitments = noCommitments{}
	}
	if ports.Activities == nil {
		ports.Activities = noActivities{}
	}
	if ports.Costs == nil {
		ports.Costs = zeroCosts{}
	}
	if ports.Files == nil {
		ports.Files = fakeFiles{}
	}
	if ports.Medicines == nil {
		ports.Medicines = noMedicines{}
	}
	return &Service{d: d, st: NewStore(d), ports: ports, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *Service) SetClock(f func() time.Time) { s.now = f }

// Now mengembalikan waktu sekarang (injeksi untuk handler).
func (s *Service) Now() time.Time { return s.now() }

func (s *Service) today() time.Time { return dateOnly(s.now().In(httpx.Jakarta)) }

// ListResult adalah hasil daftar: data (sudah berbentuk view), page, summary.
type ListResult struct {
	Data    any
	Page    httpx.Page
	Summary any
}

func internal(err error) error { return apperr.Internal(err) }

func (s *Service) cfg(ctx context.Context, farmID string) (Config, error) {
	c, err := s.ports.Settings.Config(ctx, farmID)
	if err != nil {
		return c, internal(err)
	}
	if c.MaxWeightG <= 0 {
		c.MaxWeightG = DefaultConfig.MaxWeightG
	}
	if c.UnusualPercent <= 0 {
		c.UnusualPercent = DefaultConfig.UnusualPercent
	}
	if c.OverdueDays <= 0 {
		c.OverdueDays = DefaultConfig.OverdueDays
	}
	return c, nil
}

// fillPlaces melengkapi nama kandang/blok/penanda karantina untuk semua Place sekaligus.
func (s *Service) fillPlaces(ctx context.Context, farmID string, ps ...*Place) error {
	keys := placeKeysOf(ps)
	if len(keys) == 0 {
		return nil
	}
	m, err := s.ports.Places.Resolve(ctx, farmID, keys)
	if err != nil {
		return internal(err)
	}
	for _, p := range ps {
		if p == nil || p.PenID == "" {
			continue
		}
		if r, ok := m[PlaceKey{PenID: p.PenID, BlockID: p.BlockID}]; ok {
			p.PenName, p.BlockCode, p.Quarantine = r.PenName, r.BlockCode, r.Quarantine
		}
	}
	return nil
}

// checkPeriod menolak tanggal di periode akuntansi yang sudah ditutup.
func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, date)
	if err != nil {
		return internal(err)
	}
	if !closed {
		return nil
	}
	msg := fmt.Sprintf("Periode %s %d sudah ditutup. Data tidak dapat diubah langsung — ajukan koreksi.", bulanID[date.Month()-1], date.Year())
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg,
		apperr.Field{Field: field, Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
}

var bulanID = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// defaultOfficer = pegawai milik pengguna; bila akun tak punya data pegawai, pengguna itu sendiri (Q-14).
func (s *Service) defaultOfficer(ctx context.Context, p *auth.Principal) (Ref, error) {
	if p.EmployeeID != "" {
		e, err := s.ports.Parties.Employee(ctx, p.FarmID, p.EmployeeID)
		if err != nil {
			return Ref{}, internal(err)
		}
		if e != nil {
			return *e, nil
		}
	}
	return Ref{ID: p.UserID, Name: p.Name}, nil
}

// officerFrom memakai officer_id bila dikirim (harus pegawai aktif), selain itu petugas bawaan.
func (s *Service) officerFrom(ctx context.Context, p *auth.Principal, officerID string, v *vld) (Ref, error) {
	if officerID == "" {
		return s.defaultOfficer(ctx, p)
	}
	e, err := s.ports.Parties.Employee(ctx, p.FarmID, officerID)
	if err != nil {
		return Ref{}, internal(err)
	}
	if e == nil {
		v.add("officer_id", apperr.FieldNotFound, "Petugas tidak ditemukan.")
		return Ref{}, nil
	}
	return *e, nil
}

// parseDate memvalidasi tanggal wajib; mengembalikan ok=false dan menambah galat bila salah.
func parseDate(v *vld, field, raw, requiredMsg string, today time.Time, tooBigMsg string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		v.add(field, apperr.FieldRequired, requiredMsg)
		return time.Time{}, false
	}
	d, err := httpx.ParseDate(raw)
	if err != nil {
		v.add(field, apperr.FieldInvalid, requiredMsg)
		return time.Time{}, false
	}
	if tooBigMsg != "" && d.After(today) {
		v.add(field, apperr.FieldTooLarge, tooBigMsg)
		return d, false
	}
	return d, true
}

const msgFutureDate = "Tanggal tidak boleh melewati hari ini."

// maxLen menambah galat too_long bila s melebihi n karakter.
func maxLen(v *vld, field, s string, n int, msg string) {
	if utf8.RuneCountInString(s) > n {
		v.add(field, apperr.FieldTooLong, msg)
	}
}

// validImage memeriksa unggahan gambar ≤ 5 MB milik farm. key = storage_key bila valid.
func (s *Service) validImage(ctx context.Context, farmID, uploadID string) (string, bool, error) {
	u, err := s.st.getUpload(ctx, farmID, uploadID)
	if err != nil {
		return "", false, internal(err)
	}
	if u == nil || u.Size > 5*1024*1024 {
		return "", false, nil
	}
	switch u.ContentType {
	case "image/jpeg", "image/png", "image/webp":
		return u.StorageKey, true, nil
	}
	return "", false, nil
}

func (s *Service) signed(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	u, err := s.ports.Files.SignedURL(ctx, key)
	if err != nil {
		return "", internal(err)
	}
	return u, nil
}

// notFoundMsg membuat 404 dengan pesan khusus.
func notFoundMsg(msg string) error {
	e := apperr.NotFound()
	e.Message = msg
	return e
}

// loadLivestock memuat ternak farm atau 404.
func (s *Service) loadLivestock(ctx context.Context, farmID, id string, lock bool) (*Livestock, error) {
	if !validID(id) {
		return nil, apperr.NotFound()
	}
	l, err := s.st.getLivestock(ctx, farmID, id, lock)
	if err != nil {
		return nil, internal(err)
	}
	if l == nil {
		return nil, apperr.NotFound()
	}
	return l, nil
}

func eqPtr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
