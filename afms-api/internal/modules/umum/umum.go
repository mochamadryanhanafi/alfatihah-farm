// Package umum memuat endpoint lintas-modul "Inti & Umum" (docs/endpoints/01-inti-umum.md) yang tidak
// bergantung pada data domain lain: profil & password (account), web-links, meta, katalog menu,
// notifikasi, unggah berkas, dan kerangka lookup.
//
// Susunan berkas:
//
//	umum.go          — Settings, Service, tipe bersama
//	account.go       — PATCH /v1/me, POST /v1/me/password, GET /v1/web-links
//	meta.go          — GET /v1/meta
//	menu.go          — GET /v1/menu (katalog + izin)
//	notification.go  — notifikasi + fungsi paket Notify untuk domain lain
//	upload.go        — POST /v1/uploads, ClaimUpload/OpenUpload untuk domain lain
//	storage.go       — antarmuka Storage + penyimpanan disk lokal
//	sanitize.go      — pembuangan metadata (EXIF dsb.) dari JPEG/PNG/WebP
//	lookup.go        — registri penyedia lookup (RegisterLookup)
//	handler.go       — HTTP ⇄ service + pendaftaran rute
//
// Paket ini tidak mengimpor modul domain lain; rujukan ke luar lewat port kecil (MeRenderer, Authenticator).
package umum

import (
	"net/http"
	"os"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// ServerVersion adalah versi server pada /v1/meta (dapat ditimpa saat build: -ldflags "-X .../umum.ServerVersion=…").
var ServerVersion = "1.0.0"

// Settings adalah konfigurasi modul umum; dibaca dari variabel lingkungan AFMS_* (SettingsFromEnv).
type Settings struct {
	ServerVersion    string    // AFMS_SERVER_VERSION (bawaan ServerVersion)
	MinAppVersion    string    // AFMS_MIN_APP_VERSION (sama dengan yang dipakai router untuk 426)
	LatestAppVersion string    // AFMS_LATEST_APP_VERSION (bawaan = MinAppVersion, atau 1.0.0)
	StoreURL         string    // AFMS_ANDROID_STORE_URL
	WebURL           string    // AFMS_WEB_URL — alamat dasar website AFMS (tanpa garis miring akhir)
	PrivacyURL       string    // AFMS_PRIVACY_URL (bawaan WebURL + /kebijakan-privasi)
	Maintenance      bool      // AFMS_MAINTENANCE=true
	MaintenanceEnds  time.Time // AFMS_MAINTENANCE_ENDS_AT (RFC 3339); zero = tidak diketahui
	UploadDir        string    // AFMS_UPLOAD_DIR (bawaan: <tmp>/afms-uploads; hanya dev — produksi memakai Storage lain)
}

// SettingsFromEnv membaca konfigurasi dari lingkungan proses.
func SettingsFromEnv() Settings {
	get := func(k, def string) string {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
		return def
	}
	s := Settings{
		ServerVersion: get("AFMS_SERVER_VERSION", ServerVersion),
		MinAppVersion: get("AFMS_MIN_APP_VERSION", ""),
		StoreURL:      get("AFMS_ANDROID_STORE_URL", ""),
		WebURL:        strings.TrimRight(get("AFMS_WEB_URL", "http://localhost:3000"), "/"),
		Maintenance:   strings.EqualFold(os.Getenv("AFMS_MAINTENANCE"), "true"),
		UploadDir:     get("AFMS_UPLOAD_DIR", ""),
	}
	s.LatestAppVersion = get("AFMS_LATEST_APP_VERSION", firstNonEmpty(s.MinAppVersion, "1.0.0"))
	s.PrivacyURL = get("AFMS_PRIVACY_URL", s.WebURL+"/kebijakan-privasi")
	if t, err := time.Parse(time.RFC3339, os.Getenv("AFMS_MAINTENANCE_ENDS_AT")); err == nil {
		s.MaintenanceEnds = t
	}
	return s
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// MeRenderer menulis respons `Me` (200) untuk pemanggil. Dipasang oleh wiring (identity.Handler.GetMe) agar
// PATCH /v1/me mengembalikan bentuk yang sama dengan GET /v1/me tanpa paket ini mengimpor identity.
// Dipanggil di dalam transaksi permintaan, jadi memuat nilai yang baru saja diubah.
type MeRenderer func(w http.ResponseWriter, r *http.Request) error

// Service memuat aturan bisnis modul umum.
type Service struct {
	db       *db.DB
	now      func() time.Time
	settings Settings
	storage  Storage
	auth     httpx.Authenticator // opsional; hanya untuk admin_contact pada /v1/meta
	mailer   AccountMailer
	codeKey  []byte
}

// Deps adalah ketergantungan Service.
type Deps struct {
	DB       *db.DB
	Settings Settings
	Storage  Storage             // nil = LocalStorage di Settings.UploadDir
	Auth     httpx.Authenticator // nil = /v1/meta tidak pernah menyertakan admin_contact
	Now      func() time.Time    // nil = time.Now
	Mailer   AccountMailer       // nil = tanpa kode email
	CodeKey  []byte              // kunci sidik kode email (AFMS_FILE_SIGNING_KEY)
}

// NewService membuat Service. Gagal bila direktori unggahan tidak dapat disiapkan.
func NewService(deps Deps) (*Service, error) {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	st := deps.Storage
	if st == nil {
		dir := deps.Settings.UploadDir
		if dir == "" {
			dir = defaultUploadDir()
		}
		ls, err := NewLocalStorage(dir)
		if err != nil {
			return nil, err
		}
		st = ls
	}
	return &Service{db: deps.DB, now: now, settings: deps.Settings, storage: st, auth: deps.Auth, mailer: deps.Mailer, codeKey: deps.CodeKey}, nil
}

// Target adalah tujuan navigasi notifikasi (docs/endpoints/01-inti-umum.md §4.2).
type Target struct {
	Screen string         `json:"screen"`           // ID layar AFMS-NNN
	ID     string         `json:"id,omitempty"`     // ID sumber daya untuk layar detail; kosong → null
	Params map[string]any `json:"params,omitempty"` // saringan/tab awal; kosong → {}
}

// Opt membedakan "tidak dikirim", null, dan bernilai pada PATCH parsial.
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}
