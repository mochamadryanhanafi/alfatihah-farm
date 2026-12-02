package dashboard

import (
	"net/http"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan rute modul lewat handle (wireDeps.Handle: metadata rute dari desain).
func (h *Handler) Register(handle func(method, path string, fn httpx.HandlerFunc)) {
	handle("GET", "/v1/dashboard", h.Get)
	handle("GET", "/v1/dashboard/trends", h.Trends)
	handle("GET", "/v1/scan/identify", h.Identify)
	handle("GET", "/v1/traces/{type}/{id}", h.Trace)
}

func (h *Handler) filters(r *http.Request) (Filters, error) {
	q := r.URL.Query()
	per, err := ResolvePeriod(q.Get("period"), q.Get("from"), q.Get("to"), h.svc.Today())
	if err != nil {
		return Filters{}, err
	}
	f := Filters{Period: per, PenID: q.Get("pen_id"), PartnerID: q.Get("partner_id"), AnimalTypeID: q.Get("animal_type_id"),
		CustomerID: q.Get("customer_id"), LivestockStatus: q.Get("livestock_status")}
	return f, f.Validate()
}

// Get — GET /v1/dashboard
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) error {
	f, err := h.filters(r)
	if err != nil {
		return err
	}
	d, err := h.svc.Get(r.Context(), auth.From(r.Context()), f)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// Trends — GET /v1/dashboard/trends
func (h *Handler) Trends(w http.ResponseWriter, r *http.Request) error {
	f, err := h.filters(r)
	if err != nil {
		return err
	}
	months, err := ParseMonths(r.URL.Query().Get("months"))
	if err != nil {
		return err
	}
	t, err := h.svc.Trends(r.Context(), auth.From(r.Context()), f, months)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, t)
}

// Identify — GET /v1/scan/identify
func (h *Handler) Identify(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	if src := q.Get("source"); src != "" && src != "camera" && src != "manual" {
		return apperr.BadRequest("Parameter source harus camera atau manual.")
	}
	code, err := NormalizeCode(q.Get("code"))
	if err != nil {
		return err
	}
	m, err := h.svc.Identify(r.Context(), auth.From(r.Context()), code)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, m)
}

// Trace — GET /v1/traces/{type}/{id}
func (h *Handler) Trace(w http.ResponseWriter, r *http.Request) error {
	t, err := h.svc.Trace(r.Context(), auth.From(r.Context()), r.PathValue("type"), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, t)
}
