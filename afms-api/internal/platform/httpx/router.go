package httpx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/idem"
)

// Nilai khusus kolom Izin pada indeks endpoint.
const (
	PermPublic   = "publik" // tanpa token
	PermAuthOnly = "—"      // cukup login, tanpa izin tertentu
)

// Route menggambarkan satu endpoint; isinya sama dengan satu baris tabel
// "Indeks endpoint" di docs/endpoints/*.md.
type Route struct {
	Method     string
	Path       string // diawali /v1/, parameter {nama}
	Permission string // string izin, PermPublic, atau PermAuthOnly
	Screen     string // ID layar yang dilayani (AFMS-NNN / P-NN)
	Handler    string // "modul.Fungsi"
	Idempotent bool   // wajib Idempotency-Key
}

// Key mengembalikan pola http.ServeMux, mis. "GET /v1/expenses/{id}".
func (rt Route) Key() string { return rt.Method + " " + rt.Path }

// FarmScoped: endpoint berlingkup farm wajib X-Farm-Id (docs/API-CONVENTIONS.md §3).
func (rt Route) FarmScoped() bool {
	if rt.Permission == PermPublic {
		return false
	}
	// Cocokkan per SEGMEN path (persis atau diikuti "/"), bukan awalan teks: "/v1/health-records" dan "/v1/menu"
	// BERLINGKUP farm walau diawali "/v1/health" / "/v1/me" (bug lama: izin tak dimuat → 403 untuk semua peran).
	for _, p := range []string{"/v1/auth", "/v1/me", "/v1/farms", "/v1/meta", "/v1/health"} {
		if rt.Path == p || strings.HasPrefix(rt.Path, p+"/") {
			return false
		}
	}
	return true
}

// firstLoginRoutes: satu-satunya rute yang terbuka selama password sementara belum diganti (01 §5.24).
var firstLoginRoutes = map[string]bool{
	"GET /v1/me": true, "POST /v1/auth/logout": true, "POST /v1/me/email-code": true, "POST /v1/me/first-login": true,
}

// Authenticator memvalidasi token akses dan memuat izin pengguna pada farm tertentu.
// farmID kosong berarti endpoint tidak berlingkup farm.
type Authenticator interface {
	Authenticate(ctx context.Context, accessToken, farmID string) (*auth.Principal, error)
}

// Options adalah ketergantungan router.
type Options struct {
	Auth          Authenticator
	Idem          idem.Store
	MinAppVersion string        // "" = tidak diperiksa
	Maintenance   func() bool   // true = balas 503 (kecuali /v1/health dan /v1/meta)
	IdemTTL       time.Duration // bawaan 24 jam
	// Tx menjalankan fn dalam satu transaksi basis data (db.DB.InTx). nil = tanpa transaksi (uji unit).
	// Dipakai untuk setiap permintaan POST/PATCH/PUT/DELETE; fn mengembalikan error → rollback.
	Tx func(ctx context.Context, fn func(ctx context.Context) error) error
}

// Router membungkus http.ServeMux dan menyimpan registri rute.
type Router struct {
	mux    *http.ServeMux
	opts   Options
	routes map[string]Route
	impl   map[string]bool // true = punya handler nyata (bukan stub 501)
}

func NewRouter(opts Options) *Router {
	if opts.IdemTTL == 0 {
		opts.IdemTTL = 24 * time.Hour
	}
	return &Router{mux: http.NewServeMux(), opts: opts, routes: map[string]Route{}, impl: map[string]bool{}}
}

// Handle mendaftarkan endpoint dengan handler nyata.
func (rt *Router) Handle(route Route, h HandlerFunc) { rt.register(route, h, true) }

// Stub mendaftarkan endpoint yang sudah didesain tetapi belum diimplementasikan (501).
// Bila rute yang sama sudah punya handler nyata, pendaftaran ini diabaikan.
func (rt *Router) Stub(route Route) {
	if _, ok := rt.routes[route.Key()]; ok {
		return
	}
	rt.register(route, func(http.ResponseWriter, *http.Request) error { return apperr.NotImplemented() }, false)
}

func (rt *Router) register(route Route, h HandlerFunc, implemented bool) {
	key := route.Key()
	if _, dup := rt.routes[key]; dup {
		panic("httpx: rute terdaftar dua kali: " + key)
	}
	rt.routes[key] = route
	rt.impl[key] = implemented
	rt.mux.Handle(key, rt.wrap(route, h))
}

// Routes mengembalikan registri terurut (untuk uji dan dokumentasi).
func (rt *Router) Routes() []Route {
	out := make([]Route, 0, len(rt.routes))
	for _, r := range rt.routes {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Method < out[j].Method
	})
	return out
}

// Implemented melaporkan apakah rute punya handler nyata.
func (rt *Router) Implemented(route Route) bool { return rt.impl[route.Key()] }

// ServeHTTP menjalankan middleware global lalu mux.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rid := r.Header.Get("X-Request-Id")
	if rid == "" || len(rid) > 64 {
		rid = id.New()
	}
	w.Header().Set("X-Request-Id", rid)
	r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, rid))

	start := time.Now()
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	defer func() {
		if p := recover(); p != nil {
			slog.ErrorContext(r.Context(), "panic", "request_id", rid, "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
			if !rec.wrote {
				WriteError(rec, r, apperr.Internal(fmt.Errorf("panic: %v", p)))
			}
		}
		// Log akses: tanpa query string dan tanpa body (bisa memuat data pribadi/nominal).
		slog.InfoContext(r.Context(), "http", "request_id", rid, "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "dur_ms", time.Since(start).Milliseconds())
	}()

	if _, pattern := rt.mux.Handler(r); pattern == "" {
		WriteError(rec, r, apperr.NotFound())
		return
	}
	rt.mux.ServeHTTP(rec, r)
}

// wrap menyusun rantai per rute: pemeliharaan → versi → autentikasi → farm → izin → idempotensi → handler.
func (rt *Router) wrap(route Route, h HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := rt.serve(route, h, w, r); err != nil {
			WriteError(w, r, err)
		}
	})
}

func (rt *Router) serve(route Route, h HandlerFunc, w http.ResponseWriter, r *http.Request) error {
	open := route.Path == "/v1/health" || route.Path == "/v1/meta"
	if !open && rt.opts.Maintenance != nil && rt.opts.Maintenance() {
		return apperr.Maintenance(300)
	}
	if !open && rt.opts.MinAppVersion != "" && r.Header.Get("X-App-Platform") == "android" {
		if v := r.Header.Get("X-App-Version"); v != "" && compareVersion(v, rt.opts.MinAppVersion) < 0 {
			return apperr.UpgradeRequired()
		}
	}

	if route.Permission != PermPublic {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			return apperr.Unauthenticated()
		}
		farmID := ""
		if route.FarmScoped() {
			farmID = r.Header.Get("X-Farm-Id")
			if !id.Valid(farmID) {
				return apperr.BadRequest("Header X-Farm-Id wajib diisi.")
			}
		}
		p, err := rt.opts.Auth.Authenticate(r.Context(), token, farmID)
		if err != nil {
			return err
		}
		if p.MustChangePassword && !firstLoginRoutes[route.Key()] {
			return apperr.PasswordChangeRequired()
		}
		if route.Permission != PermAuthOnly && !p.Can(route.Permission) {
			return apperr.Forbidden()
		}
		r = r.WithContext(auth.WithPrincipal(r.Context(), p))
	}

	if route.Idempotent {
		return rt.idempotent(route, h, w, r)
	}
	if rt.opts.Tx != nil && isMutating(r.Method) {
		// Satu transaksi per permintaan bermutasi; respons ditulis setelah commit.
		buf := &bufferWriter{header: http.Header{}, status: http.StatusOK}
		if err := rt.opts.Tx(r.Context(), func(ctx context.Context) error { return h(buf, r.WithContext(ctx)) }); err != nil {
			return err
		}
		buf.flushTo(w)
		return nil
	}
	return h(w, r)
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		return true
	}
	return false
}

// idempotent menjalankan handler tepat sekali per Idempotency-Key dan memutar ulang responsnya.
func (rt *Router) idempotent(route Route, h HandlerFunc, w http.ResponseWriter, r *http.Request) error {
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 128 {
		return apperr.BadRequest("Header Idempotency-Key wajib diisi.")
	}
	// Body JSON dibatasi 1 MiB; unggahan berkas (multipart/form-data) boleh sampai maxMultipartBody — kontrak §3.12
	// mengizinkan gambar 5 MB dan PDF 10 MB. Handler unggahan sendiri yang menjatuhkan 422 untuk berkas terlalu besar.
	limit := int64(maxBody)
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		limit = maxMultipartBody
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return apperr.BadRequest("Body permintaan tidak valid.").Wrap(err)
	}
	if int64(len(body)) > limit {
		return apperr.BadRequest("Body permintaan terlalu besar.")
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	owner := "publik"
	if p := auth.From(r.Context()); p != nil {
		owner = p.UserID
	}
	sum := sha256.Sum256(body)
	bodyHash := hex.EncodeToString(sum[:])
	storeKey := strings.Join([]string{owner, route.Method, r.URL.Path, key}, "|")

	rec, existed, err := rt.opts.Idem.Begin(r.Context(), storeKey, bodyHash, rt.opts.IdemTTL)
	if err != nil {
		return apperr.Internal(err)
	}
	if existed {
		switch {
		case rec.BodyHash != bodyHash:
			return apperr.Unprocessable(apperr.CodeValidationFailed, "Idempotency-Key sudah dipakai untuk permintaan lain.",
				apperr.Field{Field: "Idempotency-Key", Code: apperr.FieldIdempotencyKeyReused, Message: "Idempotency-Key sudah dipakai untuk permintaan lain."})
		case !rec.Done:
			e := &apperr.Error{Status: http.StatusConflict, Code: apperr.CodeIdempotencyBusy, Message: "Permintaan yang sama masih diproses.", RetryAfter: 2}
			return e
		default:
			w.Header().Set("Idempotent-Replayed", "true")
			if rec.ContentType != "" {
				w.Header().Set("Content-Type", rec.ContentType)
			}
			w.WriteHeader(rec.Status)
			_, _ = w.Write(rec.Body)
			return nil
		}
	}

	buf := &bufferWriter{header: http.Header{}, status: http.StatusOK}
	if rt.opts.Tx != nil {
		// Handler + pencatatan kunci idempotensi dalam SATU transaksi: sukses → keduanya commit;
		// galat apa pun → efek handler dibatalkan, lalu responsnya (4xx) dicatat di luar transaksi.
		herr := rt.opts.Tx(r.Context(), func(ctx context.Context) error {
			buf = &bufferWriter{header: http.Header{}, status: http.StatusOK}
			if err := h(buf, r.WithContext(ctx)); err != nil {
				return err
			}
			return rt.opts.Idem.Finish(ctx, storeKey, buf.status, buf.header.Get("Content-Type"), buf.body.Bytes())
		})
		if herr != nil {
			buf = &bufferWriter{header: http.Header{}, status: http.StatusOK}
			WriteError(buf, r, herr)
			if buf.status >= 500 {
				_ = rt.opts.Idem.Abort(r.Context(), storeKey)
			} else if ferr := rt.opts.Idem.Finish(r.Context(), storeKey, buf.status, buf.header.Get("Content-Type"), buf.body.Bytes()); ferr != nil {
				slog.ErrorContext(r.Context(), "gagal menyimpan kunci idempotensi", "request_id", RequestID(r.Context()), "err", ferr)
			}
		}
		buf.flushTo(w)
		return nil
	}

	if herr := h(buf, r); herr != nil {
		// Galat ditulis ke buffer agar ikut tersimpan (4xx diputar ulang; 5xx tidak).
		WriteError(buf, r, herr)
	}
	if buf.status >= 500 {
		_ = rt.opts.Idem.Abort(r.Context(), storeKey)
	} else if ferr := rt.opts.Idem.Finish(r.Context(), storeKey, buf.status, buf.header.Get("Content-Type"), buf.body.Bytes()); ferr != nil {
		slog.ErrorContext(r.Context(), "gagal menyimpan kunci idempotensi", "request_id", RequestID(r.Context()), "err", ferr)
	}
	buf.flushTo(w)
	return nil
}

func (b *bufferWriter) flushTo(w http.ResponseWriter) {
	for k, v := range b.header {
		w.Header()[k] = v
	}
	w.WriteHeader(b.status)
	_, _ = w.Write(b.body.Bytes())
}

type bufferWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferWriter) Header() http.Header         { return b.header }
func (b *bufferWriter) WriteHeader(status int)      { b.status = status }
func (b *bufferWriter) Write(p []byte) (int, error) { return b.body.Write(p) }

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status, s.wrote = code, true
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(p []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(p)
}

// compareVersion membandingkan "1.2.3" secara numerik per segmen: -1, 0, atau 1.
func compareVersion(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			fmt.Sscanf(as[i], "%d", &x)
		}
		if i < len(bs) {
			fmt.Sscanf(bs[i], "%d", &y)
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}
