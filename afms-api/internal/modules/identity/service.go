package identity

import (
	"context"
	"strings"
	"sync"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

const (
	AccessTTL     = 15 * time.Minute
	RefreshTTL    = 30 * 24 * time.Hour
	loginMaxTries = 5
	loginWindow   = time.Minute

	// RefreshGrace: refresh token yang baru saja dirotasi masih diterima selama masa ini tanpa
	// mencabut sesi. Perlu karena klien tanpa memori bersama (Worker web) bisa mengirim dua refresh
	// paralel dengan token yang sama. Lewat dari masa ini, pemakaian ulang dianggap pencurian.
	RefreshGrace   = 30 * time.Second
	maxPrevRefresh = 16
)

// Tokens adalah pasangan token yang dikembalikan ke klien.
type Tokens struct {
	AccessToken      string
	RefreshToken     string
	ExpiresIn        int // detik sampai access token kedaluwarsa
	RefreshExpiresAt time.Time
}

// Service memuat aturan bisnis identity.
type Service struct {
	repo Repo
	now  func() time.Time

	mu       sync.Mutex
	attempts map[string][]time.Time // kunci: email|ip → waktu percobaan gagal
}

func NewService(repo Repo) *Service {
	return &Service{repo: repo, now: time.Now, attempts: map[string][]time.Time{}}
}

// Login memeriksa kredensial dan membuat sesi.
// Urutan galat mengikuti layar AFMS-002: 429 → 401 → 403.
func (s *Service) Login(ctx context.Context, email, password, ip string) (*User, Tokens, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var v apperr.Validation
	v.Check(email != "", "email", apperr.FieldRequired, "Email wajib diisi.")
	v.Check(password != "", "password", apperr.FieldRequired, "Password wajib diisi.")
	if err := v.Err(); err != nil {
		return nil, Tokens{}, err
	}

	key := email + "|" + ip
	if wait := s.throttled(key); wait > 0 {
		return nil, Tokens{}, apperr.RateLimited(wait)
	}

	u, err := s.repo.UserByEmail(ctx, email)
	if err != nil {
		return nil, Tokens{}, apperr.Internal(err)
	}
	// Verifikasi tetap dijalankan walau pengguna tidak ada agar waktu respons tidak membocorkan keberadaan akun.
	hash := dummyHash
	if u != nil {
		hash = u.PasswordHash
	}
	ok, verr := auth.VerifyPassword(hash, password)
	if verr != nil || !ok || u == nil {
		s.recordFailure(key)
		return nil, Tokens{}, apperr.InvalidCredentials()
	}
	// Dijawab hanya setelah password terverifikasi agar tidak membocorkan keberadaan akun.
	if !u.Active || len(u.Memberships) == 0 {
		return nil, Tokens{}, apperr.AccountInactive()
	}
	s.clearFailures(key)

	tok, err := s.newSession(ctx, u.ID)
	if err != nil {
		return nil, Tokens{}, err
	}
	return u, tok, nil
}

func (s *Service) newSession(ctx context.Context, userID string) (Tokens, error) {
	now := s.now()
	access, refresh := id.Token(), id.Token()
	sess := &Session{
		ID: id.New(), UserID: userID,
		AccessHash: id.HashToken(access), AccessExpiresAt: now.Add(AccessTTL),
		RefreshHash: id.HashToken(refresh), RefreshExpiresAt: now.Add(RefreshTTL),
	}
	if err := s.repo.CreateSession(ctx, sess); err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	return Tokens{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(AccessTTL.Seconds()), RefreshExpiresAt: sess.RefreshExpiresAt}, nil
}

// Refresh merotasi token. Pemakaian ulang refresh token lama di luar RefreshGrace mencabut semua
// sesi pengguna; di dalam RefreshGrace token baru diterbitkan tanpa mencabut apa pun.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	if refreshToken == "" {
		return Tokens{}, apperr.Unauthenticated()
	}
	sess, reused, err := s.repo.SessionByRefreshHash(ctx, id.HashToken(refreshToken))
	if err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	now := s.now()
	if sess == nil || sess.RevokedAt != nil {
		return Tokens{}, apperr.Unauthenticated()
	}
	if reused && !withinGrace(sess, id.HashToken(refreshToken), now) {
		if err := s.repo.RevokeUserSessions(ctx, sess.UserID, now); err != nil {
			return Tokens{}, apperr.Internal(err)
		}
		return Tokens{}, apperr.Unauthenticated()
	}
	if !sess.RefreshExpiresAt.After(now) {
		return Tokens{}, apperr.Unauthenticated()
	}
	u, err := s.repo.UserByID(ctx, sess.UserID)
	if err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	if u == nil {
		return Tokens{}, apperr.Unauthenticated()
	}
	if !u.Active {
		return Tokens{}, apperr.AccountInactive()
	}
	access, refresh := id.Token(), id.Token()
	sess.PrevAccessHash = sess.AccessHash
	sess.PrevAccessUntil = now.Add(RefreshGrace)
	if sess.AccessExpiresAt.Before(sess.PrevAccessUntil) {
		sess.PrevAccessUntil = sess.AccessExpiresAt
	}
	sess.PrevRefresh = append(sess.PrevRefresh, RotatedHash{Hash: sess.RefreshHash, At: now})
	if n := len(sess.PrevRefresh); n > maxPrevRefresh {
		sess.PrevRefresh = sess.PrevRefresh[n-maxPrevRefresh:]
	}
	sess.AccessHash, sess.AccessExpiresAt = id.HashToken(access), now.Add(AccessTTL)
	sess.RefreshHash, sess.RefreshExpiresAt = id.HashToken(refresh), now.Add(RefreshTTL)
	if err := s.repo.UpdateSession(ctx, sess); err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	return Tokens{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(AccessTTL.Seconds()), RefreshExpiresAt: sess.RefreshExpiresAt}, nil
}

// Logout mencabut sesi pemanggil.
func (s *Service) Logout(ctx context.Context, accessToken string) error {
	sess, err := s.repo.SessionByAccessHash(ctx, id.HashToken(accessToken))
	if err != nil {
		return apperr.Internal(err)
	}
	if sess == nil || sess.RevokedAt != nil {
		return nil
	}
	now := s.now()
	sess.RevokedAt = &now
	if err := s.repo.UpdateSession(ctx, sess); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// Authenticate memenuhi httpx.Authenticator.
func (s *Service) Authenticate(ctx context.Context, accessToken, farmID string) (*auth.Principal, error) {
	sess, err := s.repo.SessionByAccessHash(ctx, id.HashToken(accessToken))
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if sess == nil || sess.RevokedAt != nil || !accessValid(sess, id.HashToken(accessToken), s.now()) {
		return nil, apperr.Unauthenticated()
	}
	u, err := s.repo.UserByID(ctx, sess.UserID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if u == nil || !u.Active {
		return nil, apperr.Unauthenticated()
	}
	p := &auth.Principal{UserID: u.ID, SessionID: sess.ID, Name: u.Name, EmployeeID: u.EmployeeID, Permissions: rbac.NewSet(),
		MustChangePassword: u.MustChangePassword}
	if farmID != "" {
		m, ok := u.Membership(farmID)
		if !ok {
			return nil, apperr.FarmForbidden()
		}
		p.FarmID, p.RoleCode, p.Permissions = m.FarmID, m.RoleCode, rbac.NewSet(m.Permissions...)
	}
	return p, nil
}

// Me memuat pengguna pemanggil.
func (s *Service) Me(ctx context.Context, userID string) (*User, error) {
	u, err := s.repo.UserByID(ctx, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if u == nil {
		return nil, apperr.Unauthenticated()
	}
	if len(u.Memberships) == 0 { // akses dicabut saat sesi hidup
		return nil, apperr.AccountInactive()
	}
	return u, nil
}

// --- pembatas percobaan login (per proses; produksi: Redis/tabel) ----------------

func (s *Service) throttled(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	kept := s.attempts[key][:0]
	for _, t := range s.attempts[key] {
		if now.Sub(t) < loginWindow {
			kept = append(kept, t)
		}
	}
	s.attempts[key] = kept
	if len(kept) < loginMaxTries {
		return 0
	}
	wait := int(loginWindow.Seconds() - now.Sub(kept[0]).Seconds())
	if wait < 1 {
		wait = 1
	}
	return wait
}

func (s *Service) recordFailure(key string) {
	s.mu.Lock()
	s.attempts[key] = append(s.attempts[key], s.now())
	s.mu.Unlock()
}

func (s *Service) clearFailures(key string) {
	s.mu.Lock()
	delete(s.attempts, key)
	s.mu.Unlock()
}

// dummyHash dipakai saat email tidak terdaftar (lihat Login).
var dummyHash = func() string {
	h, err := auth.HashPassword(id.Token())
	if err != nil {
		panic(err)
	}
	return h
}()

// withinGrace melaporkan apakah refresh token lama (hash) baru saja dirotasi, masih dalam RefreshGrace.
func withinGrace(sess *Session, hash string, now time.Time) bool {
	for _, p := range sess.PrevRefresh {
		if p.Hash == hash {
			return now.Sub(p.At) <= RefreshGrace
		}
	}
	return false
}

// accessValid memeriksa access token: yang berlaku sekarang, atau yang baru digantikan dan masih dalam toleransi.
func accessValid(sess *Session, hash string, now time.Time) bool {
	if hash == sess.AccessHash {
		return sess.AccessExpiresAt.After(now)
	}
	return sess.PrevAccessHash != "" && hash == sess.PrevAccessHash && sess.PrevAccessUntil.After(now)
}
