package dokumen

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/id"
)

// URLTTL adalah umur URL unduhan (kontrak: ≤ 5 menit).
const URLTTL = 5 * time.Minute

// FilesPrefix adalah awalan path berkas yang dilayani FileHandler (BUKAN rute /v1; pasang di mux server).
const FilesPrefix = "/dokumen-files/"

// Signer menandatangani URL unduhan PDF: HMAC-SHA256 atas (jenis, farm, id, kedaluwarsa). Tanda tangan sendiri
// menjadi izin unduh; hak akses diperiksa saat URL DITERBITKAN (document.Get / label.Create).
type Signer struct {
	secret  []byte
	baseURL string
	now     func() time.Time
}

// NewSigner membuat Signer. baseURL = alamat publik API tanpa garis miring akhir (boleh kosong → URL relatif).
func NewSigner(secret []byte, baseURL string, now func() time.Time) *Signer {
	if now == nil {
		now = time.Now
	}
	return &Signer{secret: secret, baseURL: strings.TrimRight(baseURL, "/"), now: now}
}

func (s *Signer) mac(kind, farmID, docID string, exp int64) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(kind + "|" + farmID + "|" + docID + "|" + strconv.FormatInt(exp, 10)))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// URL menerbitkan URL bertanda tangan dan waktu kedaluwarsanya.
func (s *Signer) URL(kind, farmID, docID string) (string, time.Time) {
	exp := s.now().Add(URLTTL)
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp.Unix(), 10))
	q.Set("sig", s.mac(kind, farmID, docID, exp.Unix()))
	return s.baseURL + FilesPrefix + kind + "/" + farmID + "/" + docID + "?" + q.Encode(), exp
}

func (s *Signer) verify(kind, farmID, docID string, exp int64, sig string) bool {
	if s.now().Unix() > exp {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(sig), []byte(s.mac(kind, farmID, docID, exp))) == 1
}

// FileHandler melayani GET FilesPrefix{jenis}/{farm}/{id}?exp=…&sig=… : memverifikasi tanda tangan lalu membuat
// PDF dari data saat ini. Tidak memerlukan Bearer (URL dibuka oleh pengunduh/penampil PDF). Tidak pernah mencatat URL.
func (s *Service) FileHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, FilesPrefix)
		parts := strings.Split(rest, "/")
		if len(parts) != 3 || !id.Valid(parts[1]) || !id.Valid(parts[2]) {
			http.NotFound(w, r)
			return
		}
		kind, farmID, docID := parts[0], parts[1], parts[2]
		exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
		if err != nil || !s.signer.verify(kind, farmID, docID, exp, r.URL.Query().Get("sig")) {
			http.Error(w, "URL tidak valid atau sudah kedaluwarsa", http.StatusForbidden)
			return
		}
		var (
			pdf  []byte
			name string
		)
		if kind == "label" {
			lp, e := s.renderLabelPrint(r.Context(), farmID, docID)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			pdf, name = lp.pdf, lp.fileName
		} else {
			spec, ok := docSpecs[kind]
			if !ok {
				http.NotFound(w, r)
				return
			}
			d, e := s.render(r.Context(), spec, farmID, docID)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			pdf, name = d.pdf, d.fileName
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `inline; filename="`+fileSafe(strings.TrimSuffix(name, ".pdf"))+`.pdf"`)
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
		if r.Method == http.MethodGet {
			_, _ = w.Write(pdf)
		}
	})
}
