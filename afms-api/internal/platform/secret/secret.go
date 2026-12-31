// Package secret menyandikan rahasia yang harus disimpan di basis data (kunci Drive, password email) dan membuat sidik
// berkunci. Kunci induknya AFMS_FILE_SIGNING_KEY; tiap pemakaian memakai turunan sendiri menurut label.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

var ErrNoKey = errors.New("secret: AFMS_FILE_SIGNING_KEY kosong")

func derive(key []byte, label string) ([]byte, error) {
	if len(key) == 0 {
		return nil, ErrNoKey
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(label))
	return mac.Sum(nil), nil
}

func aead(key []byte, label string) (cipher.AEAD, error) {
	k, err := derive(key, label)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Seal menyandikan plain (AES-256-GCM, nonce acak di depan).
func Seal(key []byte, label string, plain []byte) ([]byte, error) {
	g, err := aead(key, label)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, plain, nil), nil
}

// Open membuka hasil Seal; gagal bila kunci induk sudah berganti.
func Open(key []byte, label string, sealed []byte) ([]byte, error) {
	g, err := aead(key, label)
	if err != nil {
		return nil, err
	}
	if len(sealed) < g.NonceSize() {
		return nil, errors.New("secret: data tersimpan rusak")
	}
	return g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], nil)
}

// Fingerprint = HMAC-SHA256 heksadesimal, untuk nilai berentropi rendah seperti kode 6 digit.
func Fingerprint(key []byte, label, value string) (string, error) {
	k, err := derive(key, label)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil)), nil
}
