package admintools

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ layanan. Rute didaftarkan perakit (internal/app/wire_admintools.go) lewat
// httpx.Router.Handle dengan metadata dari desain; Register menerima fungsi pendaftar.
type Handler struct {
	periods     *PeriodService
	adjustments *AdjustmentService
	exports     *ExportService
	jobs        *JobService
	signer      *Signer
	now         func() time.Time
}

// NewHandler merakit handler.
func NewHandler(periods *PeriodService, adjustments *AdjustmentService, exports *ExportService, jobs *JobService, signer *Signer) *Handler {
	return &Handler{periods: periods, adjustments: adjustments, exports: exports, jobs: jobs, signer: signer, now: time.Now}
}

// Handle adalah pendaftar rute (method, path, handler); path harus ada di indeks docs/endpoints.
type Handle func(method, path string, h httpx.HandlerFunc)

// Register mendaftarkan seluruh endpoint modul ini (13 endpoint).
func (h *Handler) Register(handle Handle) {
	handle("GET", "/v1/accounting-periods", h.ListPeriods)
	handle("GET", "/v1/accounting-periods/preview", h.PreviewClose)
	handle("POST", "/v1/accounting-periods", h.ClosePeriod)
	handle("POST", "/v1/accounting-periods/{id}/reopen", h.ReopenPeriod)
	handle("GET", "/v1/adjustments", h.ListAdjustments)
	handle("POST", "/v1/adjustments", h.CreateAdjustment)
	handle("GET", "/v1/adjustments/{id}", h.GetAdjustment)
	handle("POST", "/v1/adjustments/{id}/approve", h.ApproveAdjustment)
	handle("POST", "/v1/adjustments/{id}/reject", h.RejectAdjustment)
	handle("POST", "/v1/exports", h.CreateExport)
	handle("POST", "/v1/reports/{id}/export-jobs", h.ExportReportAsync)
	handle("GET", "/v1/jobs/{id}", h.GetJob)
}

// --- DTO bersama -----------------------------------------------------------------

type refDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func ref(r *Ref) *refDTO {
	if r == nil {
		return nil
	}
	return &refDTO{ID: r.ID, Name: r.Name}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}

// listParams membaca limit dan cursor baku (KONV §5) tanpa memakai httpx.ParseList (yang menafsirkan "period").
func listParams(r *http.Request) (limit int, cursor string, err error) {
	limit = 20
	q := r.URL.Query()
	if s := q.Get("limit"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n < 1 || n > 100 {
			return 0, "", apperr.BadRequest("Parameter limit harus 1–100.")
		}
		limit = n
	}
	return limit, q.Get("cursor"), nil
}

// --- Periode ---------------------------------------------------------------------

type periodDTO struct {
	ID             string   `json:"id"`
	Period         string   `json:"period"`
	DateFrom       string   `json:"date_from"`
	DateTo         string   `json:"date_to"`
	Status         string   `json:"status"`
	ClosedAt       *string  `json:"closed_at"`
	ClosedBy       *refDTO  `json:"closed_by"`
	Note           *string  `json:"note"`
	ReopenedAt     *string  `json:"reopened_at"`
	ReopenedBy     *refDTO  `json:"reopened_by"`
	ReopenReason   *string  `json:"reopen_reason"`
	PendingCount   int      `json:"pending_adjustment_count"`
	Version        int      `json:"version"`
	AllowedActions []string `json:"allowed_actions"`
}

func toPeriodDTO(p *auth.Principal, pd *Period, lastClosedYM int) periodDTO {
	return periodDTO{
		ID: pd.ID, Period: pd.Key(), DateFrom: httpx.FormatDate(monthStart(pd.Year, pd.Month)), DateTo: httpx.FormatDate(monthEnd(pd.Year, pd.Month)),
		Status: pd.Status, ClosedAt: stampPtr(pd.ClosedAt), ClosedBy: ref(pd.ClosedBy), Note: strPtr(pd.Note),
		ReopenedAt: stampPtr(pd.ReopenedAt), ReopenedBy: ref(pd.ReopenedBy), ReopenReason: strPtr(pd.ReopenReason),
		PendingCount: pd.Pending, Version: pd.Version, AllowedActions: PeriodAllowedActions(p, pd, lastClosedYM),
	}
}

type periodCursor struct {
	YM int `json:"ym"`
}

type periodSummaryDTO struct {
	ClosedCount        int     `json:"closed_count"`
	LastClosedPeriod   *string `json:"last_closed_period"`
	PendingAdjustments int     `json:"pending_adjustment_count"`
}

// ListPeriods — GET /v1/accounting-periods
func (h *Handler) ListPeriods(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	q := r.URL.Query()
	limit, curStr, err := listParams(r)
	if err != nil {
		return err
	}
	f := PeriodFilter{Q: strings.TrimSpace(q.Get("q")), Status: q.Get("status"), Desc: true, Limit: limit + 1, AfterYM: -1}
	if s := q.Get("year"); s != "" {
		y, e := strconv.Atoi(s)
		if e != nil || y < 2000 || y > 2999 {
			return apperr.BadRequest("Parameter year tidak valid.")
		}
		f.Year = y
	}
	switch q.Get("sort") {
	case "", "-period":
	case "period":
		f.Desc = false
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var cur periodCursor
	if err := httpx.DecodeCursor(curStr, &cur); err != nil {
		return err
	}
	if curStr != "" {
		f.AfterYM = cur.YM
	}
	items, total, sum, last, err := h.periods.List(r.Context(), p, f)
	if err != nil {
		return err
	}
	page := httpx.Page{Total: total}
	if len(items) > limit {
		items = items[:limit]
		next := httpx.EncodeCursor(periodCursor{YM: ym(items[limit-1].Year, items[limit-1].Month)})
		page.NextCursor, page.HasMore = &next, true
	}
	out := make([]periodDTO, 0, len(items))
	for i := range items {
		out = append(out, toPeriodDTO(p, &items[i], last))
	}
	return httpx.List(w, out, page, periodSummaryDTO{ClosedCount: sum.ClosedCount, LastClosedPeriod: strPtr(sum.LastClosed), PendingAdjustments: sum.PendingAdjustments})
}

type warningDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

type previewDTO struct {
	Period     string       `json:"period"`
	DateFrom   string       `json:"date_from"`
	DateTo     string       `json:"date_to"`
	CanClose   bool         `json:"can_close"`
	ReasonCode string       `json:"reason_code,omitempty"`
	Warnings   []warningDTO `json:"warnings"`
}

// PreviewClose — GET /v1/accounting-periods/preview?period=YYYY-MM
func (h *Handler) PreviewClose(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	pv, err := h.periods.Preview(r.Context(), p, r.URL.Query().Get("period"))
	if err != nil {
		return err
	}
	d := previewDTO{Period: pv.Period, DateFrom: httpx.FormatDate(pv.From), DateTo: httpx.FormatDate(pv.To), CanClose: pv.CanClose,
		ReasonCode: pv.ReasonCode, Warnings: make([]warningDTO, 0, len(pv.Warnings))}
	for _, x := range pv.Warnings {
		d.Warnings = append(d.Warnings, warningDTO(x))
	}
	return httpx.JSON(w, http.StatusOK, d)
}

type closeRequest struct {
	Period              string  `json:"period"`
	Note                *string `json:"note"`
	AcknowledgeWarnings bool    `json:"acknowledge_warnings"`
}

// ClosePeriod — POST /v1/accounting-periods (🔁)
func (h *Handler) ClosePeriod(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req closeRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := CloseInput{Period: req.Period, AcknowledgeWarnings: req.AcknowledgeWarnings}
	if req.Note != nil {
		in.Note = *req.Note
	}
	pd, created, err := h.periods.Close(r.Context(), p, in)
	if err != nil {
		return err
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	_, _, _, last, err := h.periods.List(r.Context(), p, PeriodFilter{Limit: 1, AfterYM: -1, Desc: true})
	if err != nil {
		return err
	}
	return httpx.JSON(w, status, toPeriodDTO(p, pd, last))
}

type reopenRequest struct {
	Reason  string `json:"reason"`
	Version *int   `json:"version"`
}

// ReopenPeriod — POST /v1/accounting-periods/{id}/reopen (🔁)
func (h *Handler) ReopenPeriod(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req reopenRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	pd, err := h.periods.Reopen(r.Context(), p, r.PathValue("id"), ReopenInput{Reason: req.Reason, Version: req.Version})
	if err != nil {
		return err
	}
	_, _, _, last, err := h.periods.List(r.Context(), p, PeriodFilter{Limit: 1, AfterYM: -1, Desc: true})
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toPeriodDTO(p, pd, last))
}

// --- Adjustment ------------------------------------------------------------------

type sourceDTO struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	Number string `json:"number"`
	Date   string `json:"date"`
}

type resultDTO struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	Number string `json:"number"`
}

type adjustmentDTO struct {
	ID             string     `json:"id"`
	Number         string     `json:"number"`
	Kind           string     `json:"kind"`
	Status         string     `json:"status"`
	Source         sourceDTO  `json:"source"`
	SourcePeriod   string     `json:"source_period"`
	EffectiveDate  string     `json:"effective_date"`
	AmountDelta    *int64     `json:"amount_delta,omitempty"` // 💰 hanya bila finance.view (selalu, endpoint ini menuntutnya)
	Category       *refDTO    `json:"category"`
	Description    *string    `json:"description"`
	Reason         string     `json:"reason"`
	RequestedBy    refDTO     `json:"requested_by"`
	RequestedAt    string     `json:"requested_at"`
	DecidedBy      *refDTO    `json:"decided_by"`
	DecidedAt      *string    `json:"decided_at"`
	DecisionNote   *string    `json:"decision_note"`
	Result         *resultDTO `json:"result"`
	Version        int        `json:"version"`
	AllowedActions []string   `json:"allowed_actions"`
}

func toAdjustmentDTO(p *auth.Principal, a *Adjustment) adjustmentDTO {
	d := adjustmentDTO{
		ID: a.ID, Number: a.Number, Kind: a.Kind, Status: a.Status,
		Source:       sourceDTO{Type: a.Source.Type, ID: a.Source.ID, Number: a.Source.Number, Date: httpx.FormatDate(a.Source.Date)},
		SourcePeriod: a.SourcePeriod, EffectiveDate: httpx.FormatDate(a.EffectiveDate),
		Category: ref(a.Category), Description: strPtr(a.Description), Reason: a.Reason,
		RequestedBy: refDTO{ID: a.RequestedBy.ID, Name: a.RequestedBy.Name}, RequestedAt: stamp(a.RequestedAt),
		DecidedBy: ref(a.DecidedBy), DecidedAt: stampPtr(a.DecidedAt), DecisionNote: strPtr(a.DecisionNote),
		Version: a.Version, AllowedActions: AdjustmentAllowedActions(p, a),
	}
	if p.CanSeeMoney() {
		v := a.AmountDelta
		d.AmountDelta = &v
	}
	if a.Result != nil {
		d.Result = &resultDTO{Type: a.Result.Type, ID: a.Result.ID, Number: a.Result.Number}
	}
	return d
}

type adjCursor struct {
	At string `json:"at"`
	ID string `json:"id"`
}

type adjSummaryDTO struct {
	Pending  int `json:"pending_count"`
	Approved int `json:"approved_count"`
	Rejected int `json:"rejected_count"`
}

// ListAdjustments — GET /v1/adjustments
func (h *Handler) ListAdjustments(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	q := r.URL.Query()
	limit, curStr, err := listParams(r)
	if err != nil {
		return err
	}
	f := AdjFilter{Kind: q.Get("kind"), SourcePeriod: q.Get("period"), Q: strings.TrimSpace(q.Get("q")), Limit: limit + 1}
	if s := q.Get("status"); s != "" {
		f.Statuses = strings.Split(s, ",")
	}
	switch q.Get("sort") {
	case "", "-requested_at":
	case "requested_at":
		f.Asc = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var cur adjCursor
	if err := httpx.DecodeCursor(curStr, &cur); err != nil {
		return err
	}
	if curStr != "" {
		t, e := time.Parse(time.RFC3339Nano, cur.At)
		if e != nil {
			return apperr.BadRequest("Parameter cursor tidak valid.")
		}
		f.AfterAt, f.AfterID = t, cur.ID
	}
	items, total, sum, err := h.adjustments.List(r.Context(), p, f)
	if err != nil {
		return err
	}
	page := httpx.Page{Total: total}
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		next := httpx.EncodeCursor(adjCursor{At: last.RequestedAt.UTC().Format(time.RFC3339Nano), ID: last.ID})
		page.NextCursor, page.HasMore = &next, true
	}
	out := make([]adjustmentDTO, 0, len(items))
	for i := range items {
		out = append(out, toAdjustmentDTO(p, &items[i]))
	}
	return httpx.List(w, out, page, adjSummaryDTO{Pending: sum.Pending, Approved: sum.Approved, Rejected: sum.Rejected})
}

// GetAdjustment — GET /v1/adjustments/{id}
func (h *Handler) GetAdjustment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	a, err := h.adjustments.Get(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toAdjustmentDTO(p, a))
}

type adjustmentRequest struct {
	Kind          string  `json:"kind"`
	SourceID      string  `json:"source_id"`
	EffectiveDate *string `json:"effective_date"`
	AmountDelta   *int64  `json:"amount_delta"`
	CategoryID    *string `json:"category_id"`
	Description   *string `json:"description"`
	Reason        string  `json:"reason"`
}

// CreateAdjustment — POST /v1/adjustments (🔁)
func (h *Handler) CreateAdjustment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req adjustmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	a, err := h.adjustments.Create(r.Context(), p, AdjustmentInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toAdjustmentDTO(p, a))
}

type decisionRequest struct {
	Note    string `json:"note"`
	Version *int   `json:"version"`
}

// ApproveAdjustment — POST /v1/adjustments/{id}/approve (🔁)
func (h *Handler) ApproveAdjustment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req decisionRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	a, err := h.adjustments.Approve(r.Context(), p, r.PathValue("id"), DecisionInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toAdjustmentDTO(p, a))
}

// RejectAdjustment — POST /v1/adjustments/{id}/reject (🔁)
func (h *Handler) RejectAdjustment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req decisionRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	a, err := h.adjustments.Reject(r.Context(), p, r.PathValue("id"), DecisionInput(req))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toAdjustmentDTO(p, a))
}

// --- Ekspor & Job ----------------------------------------------------------------

type fileResultDTO struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	RowCount    int    `json:"row_count"`
	ExpiresAt   string `json:"expires_at"`
}

func (h *Handler) fileResult(key, filename, contentType string, size int64, rows int) fileResultDTO {
	u, exp := h.signer.URL(key, URLTTL)
	return fileResultDTO{URL: u, Filename: filename, ContentType: contentType, Size: size, RowCount: rows, ExpiresAt: stamp(exp)}
}

type jobErrorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type jobDTO struct {
	ID              string         `json:"id"`
	Kind            string         `json:"kind"`
	Status          string         `json:"status"`
	ProgressPercent *int           `json:"progress_percent"`
	CreatedAt       string         `json:"created_at"`
	FinishedAt      *string        `json:"finished_at"`
	Result          *fileResultDTO `json:"result"`
	Error           *jobErrorDTO   `json:"error"`
}

func (h *Handler) toJobDTO(j *Job) jobDTO {
	now := h.now()
	status, res, ecode, emsg := j.Effective(now)
	d := jobDTO{ID: j.ID, Kind: j.Kind, Status: status, ProgressPercent: j.Progress, CreatedAt: stamp(j.CreatedAt), FinishedAt: stampPtr(j.FinishedAt)}
	if res != nil {
		r := h.fileResult(res.FileKey, res.Filename, res.ContentType, res.Size, res.RowCount)
		d.Result = &r
	}
	if status == JobFailed {
		d.Error = &jobErrorDTO{Code: ecode, Message: emsg}
		if d.FinishedAt == nil {
			t := j.StartedAt
			if t != nil {
				fin := stamp(t.Add(RunningLimit))
				d.FinishedAt = &fin
			}
		}
	}
	return d
}

type exportRequest struct {
	Resource     string         `json:"resource"`
	Format       string         `json:"format"`
	Dataset      string         `json:"dataset"`
	Filters      map[string]any `json:"filters"`
	SelectionIDs []string       `json:"selection_ids"`
}

// CreateExport — POST /v1/exports (🔁): 201 berkas (≤ 5.000 baris) atau 202 Job.
func (h *Handler) CreateExport(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req exportRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	out, err := h.exports.Create(r.Context(), p, ExportInput(req))
	if err != nil {
		return err
	}
	if out.Sync != nil {
		s := out.Sync
		return httpx.JSON(w, http.StatusCreated, h.fileResult(s.Key, s.Filename, s.ContentType, s.Size, s.RowCount))
	}
	w.Header().Set("Retry-After", "2")
	return httpx.JSON(w, http.StatusAccepted, h.toJobDTO(out.Job))
}

// ExportReportAsync — POST /v1/reports/{id}/export-jobs (🔁): selalu 202 + Job.
func (h *Handler) ExportReportAsync(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req ReportExportRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	j, err := h.exports.ExportReportAsync(r.Context(), p, r.PathValue("id"), req)
	if err != nil {
		return err
	}
	w.Header().Set("Retry-After", "2")
	return httpx.JSON(w, http.StatusAccepted, h.toJobDTO(j))
}

// GetJob — GET /v1/jobs/{id}
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	j, err := h.jobs.Get(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	d := h.toJobDTO(j)
	if d.Status == JobQueued || d.Status == JobRunning {
		w.Header().Set("Retry-After", "2")
	}
	return httpx.JSON(w, http.StatusOK, d)
}
