package admintools

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// Masa berlaku.
const (
	URLTTL  = 5 * time.Minute // URL bertanda tangan (KONV §8)
	FileTTL = 24 * time.Hour  // masa simpan berkas hasil
)

// StoredFile adalah berkas hasil ekspor.
type StoredFile struct {
	Key         string
	FarmID      string
	UserID      string
	Filename    string
	ContentType string
	Data        []byte
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// FileStore adalah penyimpanan berkas hasil. Implementasi bawaan: tabel job_files (FileDB); dapat diganti
// penyimpanan objek tanpa mengubah layanan.
type FileStore interface {
	Put(ctx context.Context, f *StoredFile) error
	Get(ctx context.Context, key string) (*StoredFile, error) // nil, nil bila tak ada / kedaluwarsa
	Delete(ctx context.Context, key string) error
	// Purge menghapus berkas yang masa simpannya lewat; mengembalikan jumlahnya.
	Purge(ctx context.Context, now time.Time) (int, error)
}

// FileDB menyimpan berkas di PostgreSQL.
type FileDB struct{ d *db.DB }

// NewFileDB membuat FileStore PostgreSQL.
func NewFileDB(d *db.DB) *FileDB { return &FileDB{d: d} }

func (f *FileDB) Put(ctx context.Context, sf *StoredFile) error {
	_, err := f.d.Q(ctx).Exec(ctx, `INSERT INTO job_files (key, farm_id, user_id, filename, content_type, size, data, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		sf.Key, sf.FarmID, sf.UserID, sf.Filename, sf.ContentType, len(sf.Data), sf.Data, sf.CreatedAt, sf.ExpiresAt)
	return err
}

func (f *FileDB) Get(ctx context.Context, key string) (*StoredFile, error) {
	var sf StoredFile
	err := f.d.Q(ctx).QueryRow(ctx, `SELECT key, farm_id, user_id, filename, content_type, data, created_at, expires_at
		FROM job_files WHERE key = $1 AND expires_at > now()`, key).
		Scan(&sf.Key, &sf.FarmID, &sf.UserID, &sf.Filename, &sf.ContentType, &sf.Data, &sf.CreatedAt, &sf.ExpiresAt)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &sf, nil
}

func (f *FileDB) Delete(ctx context.Context, key string) error {
	_, err := f.d.Q(ctx).Exec(ctx, `DELETE FROM job_files WHERE key = $1`, key)
	return err
}

func (f *FileDB) Purge(ctx context.Context, now time.Time) (int, error) {
	tag, err := f.d.Q(ctx).Exec(ctx, `DELETE FROM job_files WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// Signer menandatangani URL unduhan: HMAC-SHA256 atas "key|exp". Kunci rahasia diberikan perakit (env), bukan di repo.
type Signer struct {
	secret []byte
	base   string
	now    func() time.Time
}

// NewSigner membuat penanda tangan. base = awalan URL publik berkas (mis. "https://api.example.com"); kosong = relatif.
func NewSigner(secret []byte, baseURL string) *Signer {
	return &Signer{secret: secret, base: strings.TrimRight(baseURL, "/"), now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *Signer) SetClock(now func() time.Time) { s.now = now }

func (s *Signer) mac(key string, exp int64) string {
	m := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(m, "%s|%d", key, exp)
	return hex.EncodeToString(m.Sum(nil))
}

// URL membuat URL unduhan berlaku ttl; mengembalikan URL dan waktu kedaluwarsanya.
func (s *Signer) URL(key string, ttl time.Duration) (string, time.Time) {
	exp := s.now().Add(ttl)
	q := url.Values{"exp": {strconv.FormatInt(exp.Unix(), 10)}, "sig": {s.mac(key, exp.Unix())}}
	return s.base + "/files/" + url.PathEscape(key) + "?" + q.Encode(), exp
}

// Verify memeriksa tanda tangan dan masa berlaku (waktu konstan).
func (s *Signer) Verify(key string, exp int64, sig string) bool {
	if s.now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(sig), []byte(s.mac(key, exp)))
}

// FileHandler melayani GET <base>/files/{key}?exp=…&sig=… . BUKAN rute API (tidak ada di docs/endpoints):
// perakit memasangnya di luar /v1 pada mux server (lihat laporan). Berkas dikirim sebagai unduhan.
func FileHandler(store FileStore, s *Signer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		key := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
		if err != nil || key == "" || !s.Verify(key, exp, r.URL.Query().Get("sig")) {
			http.Error(w, "tautan tidak valid atau sudah kedaluwarsa", http.StatusForbidden)
			return
		}
		f, err := store.Get(r.Context(), key)
		if err != nil {
			http.Error(w, "gagal membaca berkas", http.StatusInternalServerError)
			return
		}
		if f == nil {
			http.Error(w, "berkas tidak ditemukan", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", f.ContentType)
		// PDF boleh dibuka di penampil browser (?inline=1, tombol "Cetak Laporan" di web); selain itu selalu unduhan.
		disp := "attachment"
		if f.ContentType == "application/pdf" && r.URL.Query().Get("inline") == "1" {
			disp = "inline"
		}
		w.Header().Set("Content-Disposition", disp+`; filename="`+safeFilename(f.Filename)+`"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Length", strconv.Itoa(len(f.Data)))
		if r.Method == http.MethodGet {
			_, _ = w.Write(f.Data)
		}
	})
}

func safeFilename(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == '"' || r == '\\' || r == '/' || r == 0x7f {
			return '_'
		}
		return r
	}, s)
}
