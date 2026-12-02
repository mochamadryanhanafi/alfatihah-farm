// Package id membuat pengenal: UUID v7 untuk baris data dan token acak untuk sesi.
package id

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// New mengembalikan UUID v7 (terurut waktu) sebagai string kanonik.
func New() string { return newAt(time.Now()) }

func newAt(t time.Time) string {
	var b [16]byte
	ms := uint64(t.UnixMilli())
	b[0], b[1], b[2] = byte(ms>>40), byte(ms>>32), byte(ms>>24)
	b[3], b[4], b[5] = byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		panic("id: crypto/rand gagal: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x70 // versi 7
	b[8] = (b[8] & 0x3f) | 0x80 // varian RFC 4122
	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])
	return string(out[:])
}

// Valid memeriksa bentuk UUID (8-4-4-4-12 heksadesimal).
func Valid(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < 36; i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

// Token mengembalikan token opak acak 256-bit (base64url tanpa padding).
func Token() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("id: crypto/rand gagal: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// HashToken mengembalikan SHA-256 token dalam heksadesimal.
// Hanya hash yang disimpan di penyimpanan; token asli tidak pernah disimpan.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
