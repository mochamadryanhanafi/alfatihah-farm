package masterdata

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Handlers memetakan "METODE path" desain → handler (didaftarkan oleh wire_masterdata.go lewat w.Handle).
func (h *Handler) Handlers() map[string]httpx.HandlerFunc {
	return map[string]httpx.HandlerFunc{
		"GET /v1/master-data":                   h.ListDatasets,
		"GET /v1/master-data/{dataset}":         h.List,
		"POST /v1/master-data/{dataset}":        h.Create,
		"GET /v1/master-data/{dataset}/{id}":    h.Get,
		"PATCH /v1/master-data/{dataset}/{id}":  h.Update,
		"DELETE /v1/master-data/{dataset}/{id}": h.Delete,
	}
}

// ---- DTO katalog ------------------------------------------------------------------------------

type fieldDTO struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Type      string   `json:"type"`
	Required  bool     `json:"required"`
	ReadOnly  bool     `json:"read_only"`
	Ref       *string  `json:"ref"`
	MaxLength *int     `json:"max_length"`
	Min       *int64   `json:"min"`
	Max       *int64   `json:"max"`
	Enum      []string `json:"enum"`
	IsMoney   bool     `json:"is_money"`
}

type datasetDTO struct {
	Key             string     `json:"key"`
	Group           string     `json:"group"`
	Label           string     `json:"label"`
	Count           int        `json:"count"`
	Scope           string     `json:"scope"`
	CanCreate       bool       `json:"can_create"`
	CanDelete       bool       `json:"can_delete"`
	WritePermission string     `json:"write_permission"`
	Fields          []fieldDTO `json:"fields"`
	Filters         []string   `json:"filters"`
}

func toDatasetDTO(di DatasetInfo) datasetDTO {
	ds := di.DS
	out := datasetDTO{Key: ds.Key, Group: ds.Group, Label: ds.Label, Count: di.Count, Scope: ds.Scope,
		CanCreate: ds.CanCreate, CanDelete: ds.CanDelete, WritePermission: ds.WritePerm,
		Fields: make([]fieldDTO, 0, len(ds.Fields)), Filters: make([]string, 0, len(ds.Filters))}
	for _, f := range ds.Fields {
		d := fieldDTO{Key: f.Key, Label: f.Label, Type: string(f.Type), Required: f.Required, ReadOnly: f.ReadOnly,
			MaxLength: f.MaxLen, Min: f.Min, Max: f.Max, Enum: f.Enum, IsMoney: f.isMoney()}
		if f.Type == TRef {
			r := f.Ref
			d.Ref = &r
		}
		out.Fields = append(out.Fields, d)
	}
	for _, f := range ds.Filters {
		out.Filters = append(out.Filters, f.Key)
	}
	return out
}

// ListDatasets — GET /v1/master-data (ETag/304).
func (h *Handler) ListDatasets(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	infos, err := h.svc.ListDatasets(r.Context(), p)
	if err != nil {
		return err
	}
	out := make([]datasetDTO, 0, len(infos))
	for _, di := range infos {
		out = append(out, toDatasetDTO(di))
	}
	body, err := json.Marshal(map[string]any{"data": out})
	if err != nil {
		return apperr.Internal(err)
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, etag) {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	return httpx.JSON(w, http.StatusOK, out)
}

// ---- bentuk respons --------------------------------------------------------------------------

// shape menyiapkan Record untuk respons: membuang kolom internal, merapikan waktu, menyamarkan uang 💰,
// menghitung allowed_actions. detail=false (daftar) tanpa `version`.
func shape(p *auth.Principal, ds *Dataset, r Record, detail bool) Record {
	sys, _ := r["_system"].(bool)
	delete(r, "_system")
	r["created_at"], r["updated_at"] = stamp(r["created_at"]), stamp(r["updated_at"])
	if !detail {
		delete(r, "version")
	}
	if !MoneyVisible(p) {
		for _, f := range ds.Fields {
			if f.isMoney() {
				delete(r, f.Key) // dihilangkan, bukan null/0
			}
		}
	}
	actions := []string{}
	if canWrite(p, ds) {
		actions = append(actions, "edit")
		if n, _ := jsonVal(r["usage_count"]).(int64); ds.CanDelete && !sys && n == 0 {
			actions = append(actions, "delete")
		}
	}
	r["allowed_actions"] = actions
	return r
}

type cursor struct {
	Offset int `json:"o"`
}

// List — GET /v1/master-data/{dataset}.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	key := r.PathValue("dataset")
	ds := find(key)
	if ds == nil {
		return apperr.NotFound()
	}
	lq0, err := httpx.ParseList(r, timeNow())
	if err != nil {
		return err
	}
	var cur cursor
	if err := httpx.DecodeCursor(lq0.Cursor, &cur); err != nil {
		return err
	}
	if cur.Offset < 0 {
		return apperr.BadRequest("Parameter cursor tidak valid.")
	}
	q := r.URL.Query()
	lq := ListQuery{Q: lq0.Q, Limit: lq0.Limit, Offset: cur.Offset, Sort: "name", Filters: map[string]string{}}
	if s := q.Get("sort"); s != "" {
		switch s {
		case "name", "code", "-updated_at":
			lq.Sort = s
		default:
			return apperr.BadRequest("Parameter sort tidak dikenal.")
		}
	}
	if s := q.Get("is_active"); s != "" {
		b, err := strconv.ParseBool(s)
		if err != nil {
			return apperr.BadRequest("Parameter is_active harus true atau false.")
		}
		lq.ActiveSet, lq.Active = true, b
	}
	for _, f := range ds.Filters {
		v := q.Get(f.Key)
		if v == "" {
			continue
		}
		if f.Enum != nil {
			ok := false
			for _, e := range f.Enum {
				ok = ok || e == v
			}
			if !ok {
				return apperr.BadRequest("Parameter " + f.Key + " tidak valid.")
			}
		} else if !id.Valid(v) {
			return apperr.BadRequest("Parameter " + f.Key + " tidak valid.")
		}
		lq.Filters[f.Key] = v
	}
	rows, hasMore, total, sum, _, err := h.svc.List(r.Context(), p, key, lq)
	if err != nil {
		return err
	}
	out := make([]Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, shape(p, ds, row, false))
	}
	page := httpx.Page{Total: total}
	if hasMore {
		next := httpx.EncodeCursor(cursor{Offset: lq.Offset + lq.Limit})
		page.NextCursor, page.HasMore = &next, true
	}
	return httpx.List(w, out, page, sum)
}

// Get — GET /v1/master-data/{dataset}/{id}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	rec, ds, err := h.svc.Get(r.Context(), p, r.PathValue("dataset"), r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, shape(p, ds, rec, true))
}

// readBody membaca body JSON objek; nilai field ditunda (json.RawMessage) agar tipe diperiksa per katalog.
func readBody(r *http.Request) (map[string]json.RawMessage, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return nil, apperr.BadRequest("Body permintaan tidak valid.").Wrap(err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, apperr.BadRequest("Body permintaan kosong.")
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, apperr.BadRequest("Body permintaan tidak valid.")
	}
	return m, nil
}

// Create — POST /v1/master-data/{dataset} (🔁).
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if ds := find(r.PathValue("dataset")); ds == nil {
		return apperr.NotFound()
	}
	body, err := readBody(r)
	if err != nil {
		return err
	}
	rec, ds, err := h.svc.Create(r.Context(), p, r.PathValue("dataset"), body)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, shape(p, ds, rec, true))
}

// Update — PATCH /v1/master-data/{dataset}/{id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if find(r.PathValue("dataset")) == nil {
		return apperr.NotFound()
	}
	body, err := readBody(r)
	if err != nil {
		return err
	}
	raw, ok := body["version"]
	var version int
	if !ok || isNull(raw) {
		return apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	if err := json.Unmarshal(raw, &version); err != nil {
		return apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldInvalid, Message: "Field version tidak valid."})
	}
	delete(body, "version")
	rec, ds, warns, err := h.svc.Update(r.Context(), p, r.PathValue("dataset"), r.PathValue("id"), version, body)
	if err != nil {
		return err
	}
	return httpx.JSONWithWarnings(w, http.StatusOK, shape(p, ds, rec, true), warns)
}

// Delete — DELETE /v1/master-data/{dataset}/{id}; ?version= opsional.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var version *int
	if s := r.URL.Query().Get("version"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			return apperr.BadRequest("Parameter version tidak valid.")
		}
		version = &n
	}
	if find(r.PathValue("dataset")) == nil {
		return apperr.NotFound()
	}
	if err := h.svc.Delete(r.Context(), p, r.PathValue("dataset"), r.PathValue("id"), version); err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return err
		}
		return apperr.Internal(err)
	}
	return httpx.NoContent(w)
}
