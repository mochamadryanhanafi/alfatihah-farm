package laporan

import (
	"net/http"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service.
type Handler struct{ svc *Service }

// NewHandler membuat handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type catalogDTO struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
	CanExport   bool   `json:"can_export"`
}

type groupDTO struct {
	Group string `json:"group"`
	Count int    `json:"count"`
}

type listSummaryDTO struct {
	TotalCount int        `json:"total_count"`
	Groups     []groupDTO `json:"groups"`
}

// List — GET /v1/reports (report.List). Tanpa parameter, tanpa paging.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	items, groups := h.svc.List(p)
	out := make([]catalogDTO, 0, len(items))
	for _, it := range items {
		out = append(out, catalogDTO(it))
	}
	sum := listSummaryDTO{TotalCount: len(items), Groups: make([]groupDTO, 0, len(groups))}
	for _, g := range groups {
		sum.Groups = append(sum.Groups, groupDTO(g))
	}
	return httpx.List(w, out, httpx.Page{Total: len(items)}, sum)
}

type kpiDTO struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Type  string  `json:"type"`
	Value any     `json:"value"`
	Sub   *string `json:"sub"`
	Tone  *string `json:"tone"`
}

type optionDTO struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Tone  string `json:"tone,omitempty"`
}

type columnDTO struct {
	Key     string      `json:"key"`
	Label   string      `json:"label"`
	Type    string      `json:"type"`
	Width   int         `json:"width"`
	Options []optionDTO `json:"options,omitempty"`
}

type rowDTO struct {
	Cells []any             `json:"cells"`
	Tones map[string]string `json:"tones"`
}

type filterOptDTO struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type filterDTO struct {
	Key       string         `json:"key"`
	Label     string         `json:"label"`
	Type      string         `json:"type"`
	Lookup    *string        `json:"lookup"`
	Options   []filterOptDTO `json:"options"`
	Default   *string        `json:"default"`
	DependsOn *string        `json:"depends_on"`
	Help      *string        `json:"help"`
}

type activeFilterDTO struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Value      string `json:"value"`
	ValueLabel string `json:"value_label"`
}

type formatDTO struct {
	Format  string `json:"format"`
	MaxRows *int   `json:"max_rows"`
}

type exportInfoDTO struct {
	Formats []formatDTO `json:"formats"`
}

type resultDTO struct {
	ID            string            `json:"id"`
	Title         string            `json:"title"`
	Group         string            `json:"group"`
	PeriodFrom    *string           `json:"period_from"`
	PeriodTo      *string           `json:"period_to"`
	KPIs          []kpiDTO          `json:"kpis"`
	Columns       []columnDTO       `json:"columns"`
	Rows          []rowDTO          `json:"rows"`
	Totals        []any             `json:"totals"`
	RowCount      int               `json:"row_count"`
	TotalRowCount int               `json:"total_row_count"`
	IsTruncated   bool              `json:"is_truncated"`
	Filters       []filterDTO       `json:"filters"`
	ActiveFilters []activeFilterDTO `json:"active_filters"`
	Export        *exportInfoDTO    `json:"export"`
}

func toResultDTO(res *Result) resultDTO {
	d := resultDTO{ID: res.ID, Title: res.Title, Group: res.Group, PeriodFrom: res.PeriodFrom, PeriodTo: res.PeriodTo,
		Totals: res.Totals, RowCount: res.RowCount, TotalRowCount: res.TotalRowCount, IsTruncated: res.IsTruncated,
		KPIs: []kpiDTO{}, Columns: []columnDTO{}, Rows: []rowDTO{}, Filters: []filterDTO{}, ActiveFilters: []activeFilterDTO{}}
	for _, k := range res.KPIs {
		d.KPIs = append(d.KPIs, kpiDTO{Key: k.Key, Label: k.Label, Type: k.Type, Value: k.Value, Sub: k.Sub, Tone: k.Tone})
	}
	for _, c := range res.Columns {
		cd := columnDTO{Key: c.Key, Label: c.Label, Type: c.Type, Width: c.Width}
		for _, o := range c.Options {
			cd.Options = append(cd.Options, optionDTO(o))
		}
		d.Columns = append(d.Columns, cd)
	}
	for _, r := range res.Rows {
		t := r.Tones
		if t == nil {
			t = map[string]string{}
		}
		d.Rows = append(d.Rows, rowDTO{Cells: r.Cells, Tones: t})
	}
	for _, f := range res.Filters {
		fd := filterDTO{Key: f.Key, Label: f.Label, Type: f.Type, Lookup: f.Lookup, Default: f.Default, DependsOn: f.DependsOn, Help: f.Help, Options: []filterOptDTO{}}
		for _, o := range f.Options {
			fd.Options = append(fd.Options, filterOptDTO(o))
		}
		d.Filters = append(d.Filters, fd)
	}
	for _, a := range res.ActiveFilters {
		d.ActiveFilters = append(d.ActiveFilters, activeFilterDTO(a))
	}
	if res.Export != nil {
		e := &exportInfoDTO{}
		for _, f := range res.Export {
			e.Formats = append(e.Formats, formatDTO(f))
		}
		d.Export = e
	}
	return d
}

// Run — GET /v1/reports/{id} (report.Run). Parameter: period, from, to, + satu parameter per key saringan.
func (h *Handler) Run(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	q := r.URL.Query()
	rp := RunParams{Period: q.Get("period"), From: q.Get("from"), To: q.Get("to"), Filters: map[string]string{}}
	for k, vs := range q {
		switch k {
		case "period", "from", "to":
			continue
		}
		if len(vs) > 0 {
			rp.Filters[k] = vs[len(vs)-1]
		}
	}
	res, err := h.svc.Run(r.Context(), p, r.PathValue("id"), rp)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toResultDTO(res))
}

type exportResultDTO struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size"`
	RowCount    int    `json:"row_count"`
	ExpiresAt   string `json:"expires_at"`
}

// Export — POST /v1/reports/{id}/exports (report.Export, 🔁).
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req ExportRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	res, err := h.svc.Export(r.Context(), p, r.PathValue("id"), req)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, exportResultDTO{URL: res.URL, Filename: res.Filename, ContentType: res.ContentType,
		Size: res.Size, RowCount: res.RowCount, ExpiresAt: res.ExpiresAt.In(httpx.Jakarta).Format(time.RFC3339)})
}

var _ = apperr.NotFound
