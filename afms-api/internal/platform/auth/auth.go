// Package auth memuat identitas pemanggil (Principal) dan pengelolaan kata sandi.
package auth

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"afms-api/internal/platform/rbac"
)

// Principal adalah pengguna yang sudah terautentikasi untuk satu permintaan.
type Principal struct {
	UserID      string
	SessionID   string
	Name        string
	FarmID      string   // kosong pada endpoint yang tidak berlingkup farm
	RoleCode    string   // hanya untuk label & pemilihan beranda; BUKAN untuk otorisasi
	Permissions rbac.Set // izin pada FarmID
	EmployeeID  string   // terisi bila akun terhubung ke Data ABK

	MustChangePassword bool // hanya rute verifikasi login pertama yang boleh dipakai (httpx.Router)
}

// Can meneruskan ke rbac.Set.Can.
func (p *Principal) Can(perm string) bool { return p != nil && p.Permissions.Can(perm) }

// CanSeeMoney menentukan apakah field uang (💰) boleh dikirim.
func (p *Principal) CanSeeMoney() bool { return p.Can(rbac.FinanceView) }

type ctxKey struct{}

// WithPrincipal menyimpan Principal di context.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// From mengambil Principal; nil bila permintaan belum terautentikasi.
func From(ctx context.Context) *Principal {
	p, _ := ctx.Value(ctxKey{}).(*Principal)
	return p
}

// --- kata sandi: PBKDF2-HMAC-SHA256 --------------------------------------------

const (
	pbkdf2Iter    = 600_000
	pbkdf2SaltLen = 16
	pbkdf2KeyLen  = 32
)

// hashIter dipakai HashPassword. Verifikasi memakai iterasi yang tertulis di hash, jadi hash lama tetap valid.
var hashIter = pbkdf2Iter

// UseFastHashingForTests menurunkan biaya hashing (1.000 iterasi) agar uji yang login berkali-kali tidak lambat.
// HANYA dipanggil dari kode uji (testdb); jangan pernah dari kode produksi.
func UseFastHashingForTests() { hashIter = 1000 }

// HashPassword menghasilkan string "pbkdf2-sha256$<iter>$<salt>$<hash>".
func HashPassword(password string) (string, error) {
	salt := make([]byte, pbkdf2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, hashIter, pbkdf2KeyLen)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", hashIter, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// VerifyPassword membandingkan dalam waktu konstan.
func VerifyPassword(encoded, password string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false, errors.New("auth: format hash tidak dikenal")
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false, errors.New("auth: iterasi tidak valid")
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[2])
	if err != nil {
		return false, err
	}
	want, err := enc.DecodeString(parts[3])
	if err != nil {
		return false, err
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
