package dokumen

import (
	"net/http"
	"strconv"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan rute lewat handle (wireDeps.Handle: metadata rute diambil dari desain).
func (h *Handler) Register(handle func(method, path string, fn httpx.HandlerFunc)) {
	handle("GET", "/v1/documents/{type}/{id}", h.GetDocument)
	handle("POST", "/v1/labels", h.CreateLabels)
	handle("GET", "/v1/labels", h.ListLabels)
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

type documentDTO struct {
	Type         string  `json:"type"`
	ID           string  `json:"id"`
	Status       string  `json:"status"`
	Number       *string `json:"number"`
	EmployeeName string  `json:"employee_name,omitempty"`
	Period       string  `json:"period,omitempty"`
	FileName     string  `json:"file_name"`
	PageCount    int     `json:"page_count"`
	ContentType  string  `json:"content_type"`
	Size         int     `json:"size"`
	URL          string  `json:"url"`
	URLExpiresAt string  `json:"url_expires_at"`
}

// GetDocument — GET /v1/documents/{type}/{id}. PDF dibuat sinkron, jadi respons selalu 200 `ready`
// (kontrak mengizinkan 202 `processing`; tidak dipakai).
func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.Get(r.Context(), auth.From(r.Context()), r.PathValue("type"), r.PathValue("id"))
	if err != nil {
		return err
	}
	dto := documentDTO{Type: d.Type, ID: d.ID, Status: "ready", EmployeeName: d.EmployeeName, Period: d.Period,
		FileName: d.FileName, PageCount: d.PageCount, ContentType: "application/pdf", Size: d.Size, URL: d.URL, URLExpiresAt: stamp(d.URLExpiresAt)}
	if d.Number != "" {
		dto.Number = &d.Number
	}
	w.Header().Set("Cache-Control", "private, no-store") // URL bertanda tangan jangan di-cache
	return httpx.JSON(w, http.StatusOK, dto)
}

type labelDocDTO struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	PageCount   int    `json:"page_count"`
	ExpiresAt   string `json:"expires_at"`
}

type labelCreateDTO struct {
	PrintID    string      `json:"print_id"`
	LabelCount int         `json:"label_count"`
	Document   labelDocDTO `json:"document"`
}

// CreateLabels — POST /v1/labels (🔁).
func (h *Handler) CreateLabels(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Kind   string   `json:"kind"`
		IDs    []string `json:"ids"`
		Copies *int     `json:"copies"`
		Reason string   `json:"reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.CreateLabels(r.Context(), auth.From(r.Context()), LabelInput{Kind: req.Kind, IDs: req.IDs, Copies: req.Copies, Reason: req.Reason})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, labelCreateDTO{PrintID: res.PrintID, LabelCount: res.LabelCount,
		Document: labelDocDTO{URL: res.URL, Filename: res.FileName, ContentType: "application/pdf", Size: res.Size, PageCount: res.PageCount, ExpiresAt: stamp(res.ExpiresAt)}})
}

// ListLabels — GET /v1/labels. Query: kind, target_id, from, to, limit, cursor.
func (h *Handler) ListLabels(w http.ResponseWriter, r *http.Request) error {
	qv := r.URL.Query()
	f := LabelHistoryQuery{Kind: qv.Get("kind"), TargetID: qv.Get("target_id"), Limit: 20, Cursor: qv.Get("cursor")}
	if _, ok := labelKinds[f.Kind]; f.Kind != "" && !ok {
		return apperr.BadRequest("Parameter kind tidak dikenal.")
	}
	if s := qv.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return apperr.BadRequest("Parameter limit harus 1–100.")
		}
		f.Limit = n
	}
	for _, p := range []struct {
		name string
		dst  *time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if s := qv.Get(p.name); s != "" {
			t, err := httpx.ParseDate(s)
			if err != nil {
				return apperr.BadRequest("Parameter " + p.name + " harus berformat YYYY-MM-DD.")
			}
			*p.dst = t
		}
	}
	if !f.From.IsZero() && !f.To.IsZero() && f.To.Before(f.From) {
		return apperr.BadRequest("Parameter from tidak boleh setelah to.")
	}
	items, page, err := h.svc.ListLabels(r.Context(), auth.From(r.Context()), f)
	if err != nil {
		return err
	}
	return httpx.List(w, items, page, nil)
}
