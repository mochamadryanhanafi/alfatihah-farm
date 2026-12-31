// Package admincore adalah modul administrasi inti web: Pengaturan (§6.1), User & akun (§6.3),
// Role & Hak Akses (§6.4), dan Audit Trail (§6.5) — kontrak: docs/endpoints/07-web-admin.md.
//
// Susunan berkas:
//
//	admincore.go   — Options/Module/Service, port ke modul lain, tipe bantu (Opt), galat umum
//	permissions.go — katalog izin (GET /v1/permissions), aturan "covers" untuk batas eskalasi
//	settings*.go   — umum, nomor dokumen (+ NextNumber untuk adaptor docseq), template, bahasa, sistem
//	apitoken.go    — token API (hanya hash disimpan; rahasia tampil sekali)
//	roles.go       — role & matriks izin
//	users.go       — user, undangan, reset password (+ validasi/penerimaan undangan publik)
//	auditlog.go    — pembacaan audit_log inti
//	store.go       — seluruh SQL (PostgreSQL)
//	handler.go     — HTTP ⇄ service + DTO + pendaftaran rute
package admincore

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/ratelimit"
)

// APIVersion dan Build dilaporkan GET /v1/settings/system. Build dapat diisi lewat -ldflags.
var (
	APIVersion = "1.0.0"
	Build      = "dev"
)

// --- Port ke modul domain lain (dirakit koordinator di internal/app) --------------------------

// EmployeeInfo adalah Data ABK ringkas milik modul Tim Kandang.
type EmployeeInfo struct {
	ID           string
	Name         string
	Active       bool
	LinkedUserID string // kosong bila belum punya akun login
}

// EmployeeDirectory adalah port ke Data ABK (employees.user_id dimiliki modul Tim Kandang).
// Semua metode berjalan di transaksi permintaan (ctx dibawa apa adanya). Farm = farm aktif permintaan.
type EmployeeDirectory interface {
	// Find mengembalikan ABK di farm itu; nil, nil bila tidak ada / milik farm lain.
	Find(ctx context.Context, farmID, employeeID string) (*EmployeeInfo, error)
	// Names memetakan ID ABK → nama (untuk Ref pada User). ID yang tak ditemukan dilewati.
	Names(ctx context.Context, farmID string, ids []string) (map[string]string, error)
	// Link mengisi employees.user_id (has_login_account=true). Dipanggil setelah Find memastikan belum terhubung.
	Link(ctx context.Context, farmID, employeeID, userID string) error
	// Unlink mengosongkan employees.user_id.
	Unlink(ctx context.Context, farmID, employeeID string) error
}

// CountItem adalah satu baris "jumlah data" pada Informasi Sistem.
type CountItem struct {
	Key   string
	Label string
	Count int64
}

// DomainStats adalah port ke jumlah baris data domain lain (Informasi Sistem). Tabel inti
// (users, expenses, audit_logs) dihitung sendiri oleh modul ini.
type DomainStats interface {
	// Counts mengembalikan jumlah pada farm itu untuk: livestock, employees, customers, sales_orders, invoices
	// (kunci yang tidak dikenal/ tak tersedia boleh dilewati).
	Counts(ctx context.Context, farmID string) ([]CountItem, error)
	// LastAlertAt mengembalikan waktu notifikasi terakhir dibuat; nil bila belum ada.
	LastAlertAt(ctx context.Context, farmID string) (*time.Time, error)
}

// NumberRegistry adalah port untuk memeriksa apakah sebuah nomor dokumen sudah pernah terbit di tabel dokumennya
// (sales_orders, weigh_notes, invoices, receipts, delivery_notes). nil = pemeriksaan dilewati.
type NumberRegistry interface {
	Exists(ctx context.Context, farmID, doc, number string) (bool, error)
}

// URLSigner menandatangani URL berkas unggahan berumur pendek (≤ 5 menit). nil = URL tidak dikirim (null).
type URLSigner interface {
	Sign(ctx context.Context, storageKey string, ttl time.Duration) (string, error)
}

// Invitation adalah isi pesan undangan / atur ulang kata sandi untuk saluran email.
type Invitation struct {
	ToEmail   string
	ToName    string
	SetupURL  string
	Purpose   string // "invite" | "reset"
	ExpiresAt time.Time
}

// AccountMailer mengirim email akun. nil atau Ready=false → `delivery=manual` dan `setup_url` ditampilkan sekali (WA-10).
type AccountMailer interface {
	Ready(ctx context.Context) (bool, error)
	Send(ctx context.Context, inv Invitation) error  // sekarang juga; galat = tidak terkirim
	Queue(ctx context.Context, inv Invitation) error // lewat antrean, dalam transaksi pemanggil
	PasswordChanged(ctx context.Context, toEmail, toName string) error
	FirstLoginRequired(ctx context.Context) (bool, error) // sakelar verifikasi login pertama berlaku
}

// UnavailableEmployees dipakai selama adaptor Data ABK belum dirakit: operasi yang butuh ABK membalas 501.
type UnavailableEmployees struct{}

func (UnavailableEmployees) Find(context.Context, string, string) (*EmployeeInfo, error) {
	return nil, apperr.NotImplemented()
}
func (UnavailableEmployees) Names(context.Context, string, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (UnavailableEmployees) Link(context.Context, string, string, string) error {
	return apperr.NotImplemented()
}
func (UnavailableEmployees) Unlink(context.Context, string, string) error {
	return apperr.NotImplemented()
}

// --- Modul -----------------------------------------------------------------------------------

// Options adalah ketergantungan modul.
type Options struct {
	DB                *db.DB
	Employees         EmployeeDirectory // nil → UnavailableEmployees
	Stats             DomainStats       // nil → hanya tabel inti
	Registry          NumberRegistry    // nil → tanpa pemeriksaan tabrakan nomor
	Signer            URLSigner         // nil → url berkas = null
	Mailer            AccountMailer     // nil → undangan manual
	Now               func() time.Time  // nil → time.Now
	ClientIP          func(*http.Request) string
	SetupBaseURL      string // mis. "https://web.example.id"; kosong → setup_url relatif
	Environment       string // "dev" | "staging" | "prod"
	MaintenanceNotes  []string
	disableRateLimits bool
}

// Module menyatukan service dan handler.
type Module struct {
	svc *Service
	h   *handler
}

// New merakit modul.
func New(o Options) *Module {
	svc := newService(o)
	return &Module{svc: svc, h: &handler{svc: svc, clientIP: o.ClientIP}}
}

// Service mengembalikan service (dipakai uji dan adaptor).
func (m *Module) Service() *Service { return m.svc }

// Register mendaftarkan seluruh rute modul lewat fungsi pendaftar (wireDeps.Handle).
func (m *Module) Register(handle func(method, path string, h httpx.HandlerFunc)) {
	m.h.register(handle)
}

// Service memuat aturan bisnis seluruh modul; tidak tahu HTTP.
type Service struct {
	st        *store
	d         *db.DB
	now       func() time.Time
	employees EmployeeDirectory
	stats     DomainStats
	registry  NumberRegistry
	signer    URLSigner
	mailer    AccountMailer
	opts      Options
	limiter   *ratelimit.Limiter
}

func newService(o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Employees == nil {
		o.Employees = UnavailableEmployees{}
	}
	if o.Environment == "" {
		o.Environment = "dev"
	}
	return &Service{
		st: &store{d: o.DB}, d: o.DB, now: o.Now, employees: o.Employees, stats: o.Stats, registry: o.Registry,
		signer: o.Signer, mailer: o.Mailer, opts: o, limiter: ratelimit.New(o.Now),
	}
}

// --- Tipe bantu ------------------------------------------------------------------------------

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai — untuk PATCH parsial.
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// UnmarshalJSON memenuhi json.Unmarshaler.
func (o *Opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

func runes(s string) int { return utf8.RuneCountInString(s) }

func nilIfEmpty(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var (
	emailRe  = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}$`)
	phoneRe  = regexp.MustCompile(`^[0-9+\- ]+$`)
	digitsRe = regexp.MustCompile(`[0-9]`)
)

func validEmail(s string) bool { return len(s) <= 254 && emailRe.MatchString(s) }

func jakartaDate(t time.Time) time.Time {
	y, m, d := t.In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

func requireVersion(v *int) error {
	if v == nil {
		return apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	return nil
}

func internal(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*apperr.Error); ok {
		return err
	}
	return apperr.Internal(err)
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}
