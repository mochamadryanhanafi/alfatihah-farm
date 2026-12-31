package umum

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct {
	svc *Service
	me  MeRenderer
}

// NewHandler membuat Handler. me menulis respons `Me` setelah PATCH /v1/me (lihat MeRenderer).
func NewHandler(svc *Service, me MeRenderer) *Handler { return &Handler{svc: svc, me: me} }

// Register mendaftarkan semua rute modul ini lewat handle (wireDeps.Handle: metadata rute diambil dari desain).
// Rute yang SENGAJA tidak didaftarkan (tetap stub 501, butuh data semua domain): GET /v1/home, /v1/search,
// /v1/scan/resolve, /v1/documents/{type}/{id}, /v1/lookups/{name}.
func (h *Handler) Register(handle func(method, path string, fn httpx.HandlerFunc)) {
	handle("PATCH", "/v1/me", h.UpdateProfile)
	handle("POST", "/v1/me/password", h.ChangePassword)
	handle("POST", "/v1/me/email-code", h.SendEmailCode)
	handle("POST", "/v1/me/first-login", h.CompleteFirstLogin)
	handle("GET", "/v1/web-links", h.WebLinks)
	handle("GET", "/v1/meta", h.Meta)
	handle("GET", "/v1/menu", h.Menu)
	handle("GET", "/v1/notifications", h.ListNotifications)
	handle("GET", "/v1/notifications/unread-count", h.UnreadCount)
	handle("POST", "/v1/notifications/{id}/read", h.MarkRead)
	handle("POST", "/v1/notifications/read-all", h.MarkAllRead)
	handle("POST", "/v1/uploads", h.CreateUpload)
}

// --- util ------------------------------------------------------------------------------

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

// optField menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type optField[T any] struct{ Opt[T] }

func (o *optField[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

// --- profil & password -----------------------------------------------------------------

// UpdateProfile — PATCH /v1/me
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Version  *int             `json:"version"`
		Name     optField[string] `json:"name"`
		Phone    optField[string] `json:"phone"`
		Language optField[string] `json:"language"`
	}
	if err := httpx.Decode(r, &req); err != nil { // field tak dikenal (mis. email) → 400
		return err
	}
	in := ProfileInput{Version: req.Version, Name: req.Name.Opt, Phone: req.Phone.Opt, Language: req.Language.Opt}
	if err := h.svc.UpdateProfile(r.Context(), auth.From(r.Context()), in); err != nil {
		return err
	}
	return h.me(w, r)
}

// ChangePassword — POST /v1/me/password (🔁). Isi body tidak pernah dicatat.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
		EmailCode       string `json:"email_code"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.svc.ChangePassword(r.Context(), auth.From(r.Context()), req.CurrentPassword, req.NewPassword, req.EmailCode); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// SendEmailCode — POST /v1/me/email-code (🔁)
func (h *Handler) SendEmailCode(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Purpose string `json:"purpose"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	c, err := h.svc.SendEmailCode(r.Context(), auth.From(r.Context()), req.Purpose)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]any{"email_masked": c.EmailMasked, "expires_at": stamp(c.ExpiresAt), "resend_after": int(codeCooldown.Seconds())})
}

// CompleteFirstLogin — POST /v1/me/first-login (🔁). Isi body tidak pernah dicatat.
func (h *Handler) CompleteFirstLogin(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		EmailCode   string `json:"email_code"`
		NewPassword string `json:"new_password"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	if err := h.svc.CompleteFirstLogin(r.Context(), auth.From(r.Context()), req.EmailCode, req.NewPassword); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

type webLinkDTO struct {
	Key       string `json:"key"`
	IsAllowed bool   `json:"is_allowed"`
	URL       string `json:"url,omitempty"` // dihilangkan bila tidak diizinkan
}

// WebLinks — GET /v1/web-links
func (h *Handler) WebLinks(w http.ResponseWriter, r *http.Request) error {
	links, err := h.svc.WebLinks(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	out := make([]webLinkDTO, 0, len(links))
	for _, l := range links {
		out = append(out, webLinkDTO(l))
	}
	return httpx.JSON(w, http.StatusOK, out)
}

// --- meta ------------------------------------------------------------------------------

type metaDTO struct {
	ServerVersion string `json:"server_version"`
	ServerTime    string `json:"server_time"`
	App           struct {
		Android struct {
			MinVersion    string `json:"min_version"`
			LatestVersion string `json:"latest_version"`
			StoreURL      string `json:"store_url"`
		} `json:"android"`
	} `json:"app"`
	Maintenance struct {
		IsActive bool    `json:"is_active"`
		EndsAt   *string `json:"ends_at"`
	} `json:"maintenance"`
	WebURL           string        `json:"web_url"`
	PrivacyPolicyURL string        `json:"privacy_policy_url"`
	AdminContact     *adminContact `json:"admin_contact,omitempty"`
}

type adminContact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// Meta — GET /v1/meta (publik; token + X-Farm-Id opsional menambah admin_contact)
func (h *Handler) Meta(w http.ResponseWriter, r *http.Request) error {
	m, err := h.svc.Meta(r.Context(), bearerToken(r.Header.Get("Authorization")), r.Header.Get("X-Farm-Id"))
	if err != nil {
		return err
	}
	var d metaDTO
	d.ServerVersion, d.ServerTime = m.ServerVersion, stamp(m.ServerTime)
	d.App.Android.MinVersion, d.App.Android.LatestVersion, d.App.Android.StoreURL = m.MinVersion, m.LatestVersion, m.StoreURL
	d.Maintenance.IsActive = m.MaintenanceOn
	if m.MaintenanceEnds != nil {
		s := stamp(*m.MaintenanceEnds)
		d.Maintenance.EndsAt = &s
	}
	d.WebURL, d.PrivacyPolicyURL = m.WebURL, m.PrivacyPolicyURL
	if m.AdminContact != nil {
		d.AdminContact = &adminContact{Name: m.AdminContact.Name, Phone: m.AdminContact.Phone}
		w.Header().Set("Cache-Control", "private, max-age=60")
	} else {
		w.Header().Set("Cache-Control", "max-age=60")
	}
	w.Header().Add("Vary", "Authorization")
	w.Header().Add("Vary", "X-Farm-Id")
	return httpx.JSON(w, http.StatusOK, d)
}

// --- menu ------------------------------------------------------------------------------

type menuDTO struct {
	Groups       []menuGroupDTO `json:"groups"`
	Frequent     []string       `json:"frequent"`
	QuickActions struct {
		HasScan bool     `json:"has_scan"`
		Actions []string `json:"actions"`
	} `json:"quick_actions"`
	BottomNav struct {
		Center string `json:"center"`
		Slot4  string `json:"slot4"`
	} `json:"bottom_nav"`
}

type menuGroupDTO struct {
	Key   string   `json:"key"`
	Items []string `json:"items"`
}

// Menu — GET /v1/menu (ETag; 304 bila izin tidak berubah)
func (h *Handler) Menu(w http.ResponseWriter, r *http.Request) error {
	m := BuildMenu(auth.From(r.Context()))
	d := menuDTO{Groups: make([]menuGroupDTO, 0, len(m.Groups)), Frequent: m.Frequent}
	for _, g := range m.Groups {
		d.Groups = append(d.Groups, menuGroupDTO(g))
	}
	d.QuickActions.HasScan, d.QuickActions.Actions = m.HasScan, m.Actions
	d.BottomNav.Center, d.BottomNav.Slot4 = m.BottomNav.Center, m.BottomNav.Slot4

	raw, err := json.Marshal(d)
	if err != nil {
		return apperr.Internal(err)
	}
	sum := sha256.Sum256(raw)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if inm := r.Header.Get("If-None-Match"); inm != "" && etagMatches(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	return httpx.JSON(w, http.StatusOK, d)
}

func etagMatches(header, etag string) bool {
	for _, p := range strings.Split(header, ",") {
		p = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p), "W/"))
		if p == etag || p == "*" {
			return true
		}
	}
	return false
}

// --- notifikasi ------------------------------------------------------------------------

type targetDTO struct {
	Screen string         `json:"screen"`
	ID     *string        `json:"id"`
	Params map[string]any `json:"params"`
}

type notificationDTO struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	Severity  string     `json:"severity"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	IsRead    bool       `json:"is_read"`
	CreatedAt string     `json:"created_at"`
	Target    *targetDTO `json:"target,omitempty"` // dihilangkan bila tujuan tidak boleh dibuka
}

// ListNotifications — GET /v1/notifications
func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	q := r.URL.Query()
	filter := q.Get("filter")
	if filter == "" {
		filter = "all"
	}
	limit := 20
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return apperr.BadRequest("Parameter limit harus 1–100.")
		}
		limit = n
	}
	var cur *NotificationCursor
	if c := q.Get("cursor"); c != "" {
		cur = &NotificationCursor{}
		if err := httpx.DecodeCursor(c, cur); err != nil {
			return err
		}
		if cur.ID == "" || cur.T.IsZero() {
			return apperr.BadRequest("Parameter cursor tidak valid.")
		}
	}
	res, err := h.svc.ListNotifications(r.Context(), p, filter, limit, cur)
	if err != nil {
		return err
	}
	out := make([]notificationDTO, 0, len(res.Items))
	for _, n := range res.Items {
		d := notificationDTO{ID: n.ID, Type: n.Type, Severity: n.Severity, Title: n.Title, Message: n.Message, IsRead: n.IsRead, CreatedAt: stamp(n.CreatedAt)}
		if t := n.Target; t != nil {
			td := &targetDTO{Screen: t.Screen, Params: t.Params}
			if td.Params == nil {
				td.Params = map[string]any{}
			}
			if t.ID != "" {
				id := t.ID
				td.ID = &id
			}
			d.Target = td
		}
		out = append(out, d)
	}
	page := httpx.Page{Total: res.Total}
	if res.Next != nil {
		next := httpx.EncodeCursor(res.Next)
		page.NextCursor, page.HasMore = &next, true
	}
	return httpx.List(w, out, page, map[string]int{"unread_count": res.UnreadCount})
}

// UnreadCount — GET /v1/notifications/unread-count
func (h *Handler) UnreadCount(w http.ResponseWriter, r *http.Request) error {
	n, err := h.svc.UnreadCount(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]int{"unread_count": n})
}

// MarkRead — POST /v1/notifications/{id}/read
func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.MarkRead(r.Context(), auth.From(r.Context()), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// MarkAllRead — POST /v1/notifications/read-all
func (h *Handler) MarkAllRead(w http.ResponseWriter, r *http.Request) error {
	marked, unread, err := h.svc.MarkAllRead(r.Context(), auth.From(r.Context()))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, map[string]int{"marked_count": marked, "unread_count": unread})
}

// --- unggah ----------------------------------------------------------------------------

// maxUploadRequest membatasi total badan multipart (PDF terbesar + ruang untuk bagian lain).
const maxUploadRequest = MaxPDFBytes + 1<<20

// CreateUpload — POST /v1/uploads (🔁). Catatan: router membaca seluruh badan ke memori untuk hash idempotensi
// dan membatasinya ke 1 MiB (platform/httpx maxBody) — batas itu harus dinaikkan koordinator untuk rute ini.
func (h *Handler) CreateUpload(w http.ResponseWriter, r *http.Request) error {
	mt, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" || params["boundary"] == "" {
		return apperr.BadRequest("Permintaan harus berupa multipart/form-data.")
	}
	body := http.MaxBytesReader(w, r.Body, maxUploadRequest)
	mr := multipart.NewReader(body, params["boundary"])
	var in UploadInput
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				in.Truncated = true
				break
			}
			return apperr.BadRequest("Badan multipart tidak valid.").Wrap(err)
		}
		switch part.FormName() {
		case "file":
			in.FileParts++
			if in.FileParts > 1 {
				continue
			}
			data, err := io.ReadAll(io.LimitReader(part, MaxPDFBytes+1))
			if err != nil {
				var tooBig *http.MaxBytesError
				if errors.As(err, &tooBig) {
					in.Truncated = true
					in.File = data
					continue
				}
				return apperr.BadRequest("Badan multipart tidak valid.").Wrap(err)
			}
			in.File = data
		case "purpose":
			b, err := io.ReadAll(io.LimitReader(part, 65))
			if err != nil {
				return apperr.BadRequest("Badan multipart tidak valid.").Wrap(err)
			}
			in.Purpose = strings.TrimSpace(string(b))
		}
	}
	up, err := h.svc.CreateUpload(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, map[string]any{"id": up.ID, "content_type": up.ContentType, "size": up.Size})
}
