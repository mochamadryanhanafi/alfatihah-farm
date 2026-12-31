// Package identity menangani login, sesi, dan profil pengguna (docs/endpoints/01-inti-umum.md).
//
// Susunan paket (dipakai juga modul lain):
//
//	identity.go  — tipe domain + antarmuka Repo (port)
//	service.go   — aturan bisnis; tidak tahu HTTP maupun SQL
//	handler.go   — terjemahan HTTP ⇄ service + pendaftaran rute
//	memory.go    — adaptor Repo di memori (pengembangan & uji); adaptor PostgreSQL menyusul
package identity

import (
	"context"
	"time"
)

// Membership adalah keanggotaan pengguna pada satu farm beserta peran dan izinnya.
type Membership struct {
	FarmID         string
	FarmName       string
	FarmShortName  string // teks chip farm
	FarmLocation   string
	RoleCode       string // super_admin, farm_manager, abk, finance, management, cold_storage, auditor
	RoleLabel      string
	Permissions    []string
	CanManageOnWeb bool
}

// User adalah akun login.
type User struct {
	ID           string
	Name         string
	DisplayName  string // nama sapaan di kepala beranda
	Email        string
	Phone        string
	PasswordHash string
	Active       bool
	Language     string // "id" | "en"
	EmployeeID   string // terisi bila terhubung ke Data ABK
	Version      int
	Memberships  []Membership

	MustChangePassword   bool // password sementara belum diganti DAN sakelar login pertama berlaku
	PasswordCodeRequired bool // ubah password memerlukan kode email
}

// Membership mencari keanggotaan pada farm tertentu.
func (u *User) Membership(farmID string) (Membership, bool) {
	for _, m := range u.Memberships {
		if m.FarmID == farmID {
			return m, true
		}
	}
	return Membership{}, false
}

// RotatedHash mencatat hash refresh token lama dan waktu ia digantikan.
type RotatedHash struct {
	Hash string
	At   time.Time
}

// Session adalah satu sesi login. Hanya hash token yang disimpan.
type Session struct {
	ID               string
	UserID           string
	AccessHash       string
	AccessExpiresAt  time.Time
	RefreshHash      string
	RefreshExpiresAt time.Time
	// PrevRefresh: refresh token yang sudah dirotasi (terbaru di akhir, maks. maxPrevRefresh). Dipakai
	// mendeteksi pemakaian ulang; dalam masa toleransi (RefreshGrace) pemakaian ulang diizinkan.
	PrevRefresh []RotatedHash
	// PrevAccessHash tetap berlaku sampai PrevAccessUntil (≤ RefreshGrace setelah rotasi) agar permintaan
	// yang sedang berjalan dengan access token lama tidak gagal.
	PrevAccessHash  string
	PrevAccessUntil time.Time
	RevokedAt       *time.Time
}

// Repo adalah port penyimpanan modul identity.
type Repo interface {
	UserByEmail(ctx context.Context, email string) (*User, error) // nil, nil bila tidak ada
	UserByID(ctx context.Context, id string) (*User, error)
	UpdateUser(ctx context.Context, u *User) error

	CreateSession(ctx context.Context, s *Session) error
	SessionByAccessHash(ctx context.Context, hash string) (*Session, error)
	// SessionByRefreshHash juga mencocokkan PrevRefresh (reused = true).
	SessionByRefreshHash(ctx context.Context, hash string) (s *Session, reused bool, err error)
	UpdateSession(ctx context.Context, s *Session) error
	RevokeUserSessions(ctx context.Context, userID string, at time.Time) error
}
