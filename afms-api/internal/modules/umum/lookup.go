package umum

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Kerangka lookup (P-02): GET /v1/lookups/{name}. Domain pemilik mendaftarkan penyedia lewat RegisterLookup;
// handler umum (LookupHandler) menangani izin, validasi parameter baku, dan bentuk respons.

// LookupItem adalah satu pilihan (docs/endpoints/01-inti-umum.md §4.15). label/sublabel/extra TIDAK boleh
// memuat rupiah kecuali dokumen pemilik menandainya 💰 dan penyedia sendiri memeriksa izinnya.
type LookupItem struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Sublabel *string        `json:"sublabel"`
	Disabled bool           `json:"disabled"`
	Extra    map[string]any `json:"extra,omitempty"`
}

// LookupQuery adalah parameter baku yang sudah divalidasi + saringan khusus lookup.
type LookupQuery struct {
	FarmID     string
	Principal  *auth.Principal
	Q          string   // 0–64 karakter, sudah di-trim; kosong = semua
	Limit      int      // 1–100, bawaan 20
	Cursor     string   // opak; kosong = halaman pertama
	IDs        []string // bila terisi: ambil butir ini saja (abaikan Q)
	ExcludeIDs []string
	Filters    map[string]string // hanya kunci yang dideklarasikan penyedia (Filters())
}

// LookupPage adalah hasil satu halaman.
type LookupPage struct {
	Items      []LookupItem
	NextCursor string // kosong = tidak ada halaman berikut
	Total      int
	Meta       any // opsional; informasi satu-kali (bukan per butir)
}

// LookupProvider adalah penyedia satu lookup, didaftarkan domain pemilik.
type LookupProvider interface {
	// Permissions: izin minimum (cukup SALAH SATU: izin baca entitas ATAU izin kelola form pemakai). Kosong = cukup login.
	Permissions() []string
	// Filters: nama parameter saringan khusus yang diterima (mis. "pen_id"); parameter lain → 400 bad_request.
	Filters() []string
	// List mengembalikan satu halaman butir aktif di farm LookupQuery.FarmID. Tidak boleh memuat rupiah tanpa izin.
	// Galat dikembalikan sebagai *apperr.Error (mis. 400 untuk nilai saringan buruk).
	List(ctx context.Context, q LookupQuery) (LookupPage, error)
}

// LookupFunc membungkus fungsi menjadi LookupProvider.
type LookupFunc struct {
	AnyPermission []string
	FilterNames   []string
	Fn            func(ctx context.Context, q LookupQuery) (LookupPage, error)
}

func (f LookupFunc) Permissions() []string { return f.AnyPermission }
func (f LookupFunc) Filters() []string     { return f.FilterNames }
func (f LookupFunc) List(ctx context.Context, q LookupQuery) (LookupPage, error) {
	return f.Fn(ctx, q)
}

var lookupName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// LookupRegistry adalah registri penyedia lookup. Aman dipakai paralel.
type LookupRegistry struct {
	mu        sync.RWMutex
	providers map[string]LookupProvider
}

// NewLookupRegistry membuat registri kosong.
func NewLookupRegistry() *LookupRegistry {
	return &LookupRegistry{providers: map[string]LookupProvider{}}
}

// DefaultLookups adalah registri bawaan proses; RegisterLookup menulis ke sini.
var DefaultLookups = NewLookupRegistry()

// RegisterLookup mendaftarkan penyedia pada registri bawaan. name = kebab-case jamak bahasa Inggris
// ("pens", "stock-items"). Panic bila nama tidak valid atau sudah terdaftar (kesalahan wiring saat start).
func RegisterLookup(name string, provider LookupProvider) { DefaultLookups.Register(name, provider) }

// Register mendaftarkan penyedia (lihat RegisterLookup).
func (r *LookupRegistry) Register(name string, provider LookupProvider) {
	if !lookupName.MatchString(name) || provider == nil {
		panic(fmt.Sprintf("umum: nama lookup %q tidak valid", name))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.providers[name]; dup {
		panic(fmt.Sprintf("umum: lookup %q terdaftar dua kali", name))
	}
	r.providers[name] = provider
}

// Names mengembalikan nama lookup terdaftar (untuk uji/diagnostik).
func (r *LookupRegistry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.providers))
	for n := range r.providers {
		out = append(out, n)
	}
	return out
}

// Handler mengembalikan handler GET /v1/lookups/{name}. Belum dipasang di wire_umum (rute tetap stub 501
// sampai koordinator memutuskan; rute lookup spesifik milik domain tetap didahulukan oleh ServeMux).
func (r *LookupRegistry) Handler() httpx.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) error {
		p := auth.From(req.Context())
		r.mu.RLock()
		prov, ok := r.providers[req.PathValue("name")]
		r.mu.RUnlock()
		if !ok {
			return apperr.NotFound()
		}
		if perms := prov.Permissions(); len(perms) > 0 && !p.Permissions.CanAny(perms...) {
			return apperr.Forbidden()
		}
		q, err := parseLookupQuery(req.URL.Query(), prov.Filters())
		if err != nil {
			return err
		}
		q.FarmID, q.Principal = p.FarmID, p
		page, err := prov.List(req.Context(), q)
		if err != nil {
			return err
		}
		items := page.Items
		if items == nil {
			items = []LookupItem{}
		}
		body := map[string]any{"data": items, "page": httpx.Page{NextCursor: ptrIfSet(page.NextCursor), HasMore: page.NextCursor != "", Total: page.Total}}
		if page.Meta != nil {
			body["meta"] = page.Meta
		}
		return writeJSON(w, http.StatusOK, body)
	}
}

func ptrIfSet(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parseLookupQuery(v url.Values, filters []string) (LookupQuery, error) {
	q := LookupQuery{Limit: 20, Filters: map[string]string{}}
	allowed := map[string]bool{"q": true, "limit": true, "cursor": true, "ids": true, "exclude_ids": true}
	for _, f := range filters {
		allowed[f] = true
	}
	for k := range v {
		if !allowed[k] {
			return q, apperr.BadRequest("Parameter saringan tidak dikenal untuk daftar ini.") // ⚠ copy usulan
		}
	}
	q.Q = strings.TrimSpace(v.Get("q"))
	if utf8.RuneCountInString(q.Q) > 64 {
		return q, apperr.BadRequest("Parameter q maksimal 64 karakter.")
	}
	if s := v.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return q, apperr.BadRequest("Parameter limit harus 1–100.")
		}
		q.Limit = n
	}
	q.Cursor = v.Get("cursor")
	var err error
	if q.IDs, err = parseIDList(v.Get("ids"), "ids"); err != nil {
		return q, err
	}
	if q.ExcludeIDs, err = parseIDList(v.Get("exclude_ids"), "exclude_ids"); err != nil {
		return q, err
	}
	for _, f := range filters {
		if s := v.Get(f); s != "" {
			q.Filters[f] = s
		}
	}
	return q, nil
}

func parseIDList(s, name string) ([]string, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	if len(parts) > 50 {
		return nil, apperr.BadRequest("Parameter " + name + " maksimal 50 butir.")
	}
	for i, p := range parts {
		parts[i] = strings.TrimSpace(p)
		if !id.Valid(parts[i]) {
			return nil, apperr.BadRequest("Parameter " + name + " harus berupa daftar UUID.")
		}
	}
	return parts, nil
}
