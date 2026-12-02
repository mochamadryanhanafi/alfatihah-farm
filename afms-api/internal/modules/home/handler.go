package home

import (
	"net/http"
	"strconv"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register memasang rute (metadata izin/layar/🔁 diambil dari desain lewat register = wireDeps.Handle).
func (h *Handler) Register(register func(method, path string, handler httpx.HandlerFunc)) {
	register("GET", "/v1/home", h.GetDashboard)
	register("GET", "/v1/search", h.Search)
	register("GET", "/v1/scan/resolve", h.ResolveBlock)
}

// GetDashboard — GET /v1/home.
func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.Dashboard(r.Context(), auth.From(r.Context()), r.URL.Query().Get("period"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, d)
}

// Search — GET /v1/search.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) error {
	v := r.URL.Query()
	in := SearchQuery{Q: v.Get("q")}
	if s := strings.TrimSpace(v.Get("types")); s != "" {
		for _, t := range strings.Split(s, ",") {
			in.Types = append(in.Types, strings.TrimSpace(t))
		}
	}
	if s := v.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 20 {
			return apperr.BadRequest("Parameter limit harus 1–20.")
		}
		in.Limit = n
	}
	res, err := h.svc.Search(r.Context(), auth.From(r.Context()), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, res)
}

// ResolveBlock — GET /v1/scan/resolve.
func (h *Handler) ResolveBlock(w http.ResponseWriter, r *http.Request) error {
	v := r.URL.Query()
	res, err := h.svc.ResolveBlock(r.Context(), auth.From(r.Context()), v.Get("code"), v.Get("source"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, res)
}
