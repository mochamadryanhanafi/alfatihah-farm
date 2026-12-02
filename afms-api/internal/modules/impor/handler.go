package impor

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service (tanpa aturan bisnis).
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan 9 endpoint (path harus ada di indeks docs/endpoints/07).
func (h *Handler) Register(handle func(method, path string, fn httpx.HandlerFunc)) {
	handle("GET", "/v1/import-templates", h.ListTemplates)
	handle("GET", "/v1/import-templates/{resource}", h.GetTemplate)
	handle("GET", "/v1/imports", h.List)
	handle("POST", "/v1/imports", h.Create)
	handle("GET", "/v1/imports/{id}", h.Get)
	handle("POST", "/v1/imports/{id}/cancel", h.Cancel)
	handle("POST", "/v1/imports/{id}/commit", h.Commit)
	handle("GET", "/v1/imports/{id}/rows", h.ListRows)
	handle("POST", "/v1/livestock/bulk-actions", h.BulkAction)
}

func principal(r *http.Request) *auth.Principal { return auth.From(r.Context()) }

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ---- template -------------------------------------------------------------------------------

type columnDTO struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Type     string  `json:"type"`
	Required bool    `json:"required"`
	Example  *string `json:"example"`
	Notes    *string `json:"notes"`
}

type templateDTO struct {
	Key             string      `json:"key"`
	Resource        string      `json:"resource"`
	Dataset         *string     `json:"dataset"`
	Label           string      `json:"label"`
	WritePermission string      `json:"write_permission"`
	MaxRows         int         `json:"max_rows"`
	Columns         []columnDTO `json:"columns"`
}

func toTemplateDTO(t Template) templateDTO {
	cols := make([]columnDTO, len(t.Columns))
	for i, c := range t.Columns {
		cols[i] = columnDTO{Key: c.Key, Label: c.Label, Type: c.Type, Required: c.Required, Example: strPtr(c.Example), Notes: strPtr(c.Notes)}
	}
	return templateDTO{Key: t.Key, Resource: t.Resource, Dataset: strPtr(t.Dataset), Label: t.Label, WritePermission: t.WritePerm, MaxRows: t.MaxRows, Columns: cols}
}

// ListTemplates — GET /v1/import-templates.
func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) error {
	ts, err := h.svc.ListTemplates(r.Context(), principal(r))
	if err != nil {
		return err
	}
	out := make([]templateDTO, len(ts))
	for i, t := range ts {
		out[i] = toTemplateDTO(t)
	}
	return httpx.JSON(w, http.StatusOK, out)
}

type downloadDTO struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	ExpiresAt   string `json:"expires_at"`
}

// GetTemplate — GET /v1/import-templates/{resource}.
func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.GetTemplate(r.Context(), principal(r), r.PathValue("resource"), r.URL.Query().Get("format"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, downloadDTO{URL: d.URL, Filename: d.Filename, ContentType: d.ContentType, Size: d.Size, ExpiresAt: stamp(d.ExpiresAt)})
}

// ---- impor ----------------------------------------------------------------------------------

type personDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type summaryDTO struct {
	CreatedCount int `json:"created_count"`
	SkippedCount int `json:"skipped_count"`
}

type errDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type importDTO struct {
	ID             string      `json:"id"`
	Resource       string      `json:"resource"`
	Dataset        *string     `json:"dataset"`
	Status         string      `json:"status"`
	FileName       string      `json:"file_name"`
	RowCount       *int        `json:"row_count"`
	ValidCount     *int        `json:"valid_count"`
	WarningCount   *int        `json:"warning_count"`
	ErrorCount     *int        `json:"error_count"`
	SkippedCount   *int        `json:"skipped_count"`
	CommitSummary  *summaryDTO `json:"commit_summary"`
	Error          *errDTO     `json:"error"`
	CreatedBy      personDTO   `json:"created_by"`
	CreatedAt      string      `json:"created_at"`
	CommittedAt    *string     `json:"committed_at"`
	ExpiresAt      *string     `json:"expires_at"`
	AllowedActions []string    `json:"allowed_actions"`
}

func toImportDTO(m *Import) importDTO {
	d := importDTO{ID: m.ID, Resource: m.Resource, Dataset: strPtr(m.Dataset), Status: m.Status, FileName: m.FileName,
		RowCount: m.RowCount, ValidCount: m.ValidCount, WarningCount: m.WarningCount, ErrorCount: m.ErrorCount, SkippedCount: m.SkippedCount,
		CreatedBy: personDTO{ID: m.CreatedByID, Name: m.CreatedByName}, CreatedAt: stamp(m.CreatedAt),
		CommittedAt: stampPtr(m.CommittedAt), AllowedActions: []string{}}
	if m.Status == StValidated || m.Status == StExpired {
		d.ExpiresAt = stampPtr(m.ExpiresAt)
	}
	if m.Status == StCommitted && m.CreatedCount != nil {
		d.CommitSummary = &summaryDTO{CreatedCount: *m.CreatedCount, SkippedCount: deref(m.SkippedCount)}
	}
	if m.Status == StFailed {
		d.Error = &errDTO{Code: m.ErrCode, Message: m.ErrMessage}
	}
	switch m.Status {
	case StValidating:
		d.AllowedActions = []string{"cancel"}
	case StValidated:
		if deref(m.ValidCount)+deref(m.WarningCount) > 0 {
			d.AllowedActions = []string{"commit", "cancel"}
		} else {
			d.AllowedActions = []string{"cancel"}
		}
	}
	return d
}

type createReq struct {
	Resource string `json:"resource"`
	Dataset  string `json:"dataset"`
	UploadID string `json:"upload_id"`
}

// Create — POST /v1/imports.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	var req createReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	m, err := h.svc.Create(r.Context(), principal(r), CreateInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusAccepted, toImportDTO(m))
}

// Get — GET /v1/imports/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) error {
	m, err := h.svc.Get(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toImportDTO(m))
}

func limitParam(r *http.Request, def, max int) (int, error) {
	s := r.URL.Query().Get("limit")
	if s == "" {
		return def, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > max {
		return 0, apperr.BadRequest("Parameter limit harus 1–" + strconv.Itoa(max) + ".")
	}
	return n, nil
}

func csvParam(r *http.Request, key string, allowed ...string) ([]string, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return nil, nil
	}
	ok := map[string]bool{}
	for _, a := range allowed {
		ok[a] = true
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if !ok[p] {
			return nil, apperr.BadRequest("Parameter " + key + " tidak dikenal.")
		}
		out = append(out, p)
	}
	return out, nil
}

// List — GET /v1/imports.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	var lq ListQuery
	if res := q.Get("resource"); res != "" {
		if res != ResIntakes && res != ResWeighings && res != ResMaster {
			return apperr.BadRequest("Parameter resource tidak dikenal.")
		}
		lq.Resource = res
	}
	var err error
	if lq.Statuses, err = csvParam(r, "status", StValidating, StValidated, StFailed, StCommitting, StCommitted, StCancelled, StExpired); err != nil {
		return err
	}
	switch q.Get("sort") {
	case "", "-created_at":
	case "created_at":
		lq.Asc = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	if lq.Limit, err = limitParam(r, 20, 100); err != nil {
		return err
	}
	lq.Cursor = q.Get("cursor")
	items, pg, err := h.svc.List(r.Context(), principal(r), lq)
	if err != nil {
		return err
	}
	out := make([]importDTO, len(items))
	for i, m := range items {
		out[i] = toImportDTO(m)
	}
	return httpx.List(w, out, pg, nil)
}

type rowDTO struct {
	RowNumber int            `json:"row_number"`
	Status    string         `json:"status"`
	Data      map[string]any `json:"data"`
	Errors    []fieldErr     `json:"errors"`
	Warnings  []warn         `json:"warnings"`
}

// ListRows — GET /v1/imports/{id}/rows. 💰 (harga beli) dihilangkan tanpa finance.view.
func (h *Handler) ListRows(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var rq RowsQuery
	var err error
	if rq.Statuses, err = csvParam(r, "status", RowValid, RowWarning, RowError); err != nil {
		return err
	}
	if rq.Limit, err = limitParam(r, 100, 100); err != nil {
		return err
	}
	var cur struct {
		N int `json:"n"`
	}
	if err := httpx.DecodeCursor(r.URL.Query().Get("cursor"), &cur); err != nil {
		return err
	}
	rq.After = cur.N
	rows, pg, _, err := h.svc.ListRows(r.Context(), p, r.PathValue("id"), rq)
	if err != nil {
		return err
	}
	out := make([]rowDTO, len(rows))
	for i, rw := range rows {
		data := rw.Data
		if data == nil {
			data = map[string]any{}
		}
		if !p.Can(PermFinanceView) {
			delete(data, "purchase_price_amount")
		}
		errs, warns := rw.Errors, rw.Warnings
		if errs == nil {
			errs = []fieldErr{}
		}
		if warns == nil {
			warns = []warn{}
		}
		out[i] = rowDTO{RowNumber: rw.Num, Status: rw.Status, Data: data, Errors: errs, Warnings: warns}
	}
	return httpx.List(w, out, pg, nil)
}

type commitReq struct {
	SkipInvalidRows bool `json:"skip_invalid_rows"`
}

// Commit — POST /v1/imports/{id}/commit.
func (h *Handler) Commit(w http.ResponseWriter, r *http.Request) error {
	var req commitReq
	if err := httpx.Decode(r, &req); err != nil {
		if e, ok := err.(*apperr.Error); !ok || e.Message != "Body permintaan kosong." {
			return err
		}
	}
	m, err := h.svc.Commit(r.Context(), principal(r), r.PathValue("id"), req.SkipInvalidRows)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusAccepted, toImportDTO(m))
}

// Cancel — POST /v1/imports/{id}/cancel.
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) error {
	m, err := h.svc.Cancel(r.Context(), principal(r), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toImportDTO(m))
}
