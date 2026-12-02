package kandang

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Handler menerjemahkan HTTP ⇄ Service (tanpa aturan bisnis). DTO terpisah dari tipe domain; field uang (💰)
// berupa pointer + omitempty dan hanya diisi bila CanSeeMoney.
type Handler struct{ svc *Service }

// NewHandler membuat Handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Register mendaftarkan seluruh rute modul lewat fungsi handle (w.Handle di internal/app). Baris-barisnya
// harus sama dengan "Indeks endpoint" di docs/endpoints/03-kandang-stok.md.
func (h *Handler) Register(handle func(method, path string, hf httpx.HandlerFunc)) {
	for _, r := range []struct {
		method, path string
		hf           httpx.HandlerFunc
	}{
		{"GET", "/v1/pens", h.ListPens},
		{"GET", "/v1/pens/{id}", h.GetPen},
		{"GET", "/v1/blocks", h.ListBlocks},
		{"GET", "/v1/blocks/{id}", h.GetBlock},
		{"GET", "/v1/transfers", h.ListTransfers},
		{"GET", "/v1/transfers/candidates", h.ListCandidates},
		{"POST", "/v1/transfers", h.CreateTransfer},
		{"GET", "/v1/transfers/{id}", h.GetTransfer},
		{"GET", "/v1/handovers", h.ListHandovers},
		{"POST", "/v1/handovers", h.CreateHandover},
		{"GET", "/v1/handovers/{id}", h.GetHandover},
		{"GET", "/v1/stock-items", h.ListItems},
		{"POST", "/v1/stock-items", h.CreateItem},
		{"GET", "/v1/stock-items/{id}", h.GetItem},
		{"PATCH", "/v1/stock-items/{id}", h.UpdateItem},
		{"GET", "/v1/stock-items/{id}/daily", h.ListDaily},
		{"GET", "/v1/stock-items/{id}/movements", h.ListMovements},
		{"POST", "/v1/stock-items/{id}/adjustments", h.CreateAdjustment},
		{"POST", "/v1/stock-items/{id}/usages", h.CreateUsage},
		{"POST", "/v1/stock-items/{id}/delete-movement", h.DeleteMovement},
		{"GET", "/v1/stock-purchases", h.ListPurchases},
		{"POST", "/v1/stock-purchases", h.CreatePurchase},
		{"POST", "/v1/stock-purchases/{id}/mark-paid", h.MarkPurchasePaid},
		{"POST", "/v1/stock-purchases/{id}/delete", h.DeletePurchase},
		{"GET", "/v1/feedings", h.ListFeedings},
		{"GET", "/v1/feedings/form", h.GetFeedingForm},
		{"POST", "/v1/feedings", h.CreateFeeding},
		{"GET", "/v1/feedings/{id}", h.GetFeeding},
		{"POST", "/v1/feedings/{id}/remove-item", h.RemoveFeedingItem},
		{"GET", "/v1/lookups/pens", h.LookupPens},
		{"GET", "/v1/lookups/blocks", h.LookupBlocks},
		{"GET", "/v1/lookups/stock-items", h.LookupStockItems},
		{"GET", "/v1/lookups/stock-categories", h.LookupStockCategories},
		{"GET", "/v1/lookups/suppliers", h.LookupSuppliers},
		{"GET", "/v1/lookups/shifts", h.LookupShifts},
	} {
		handle(r.method, r.path, r.hf)
	}
}

// --- DTO bersama --------------------------------------------------------------------------

type penRefDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type userRefDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type itemRefDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

type supplierDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func penRef(r PenRef) penRefDTO    { return penRefDTO{ID: r.ID, Name: r.Name, Code: r.Code} }
func userRef(r UserRef) userRefDTO { return userRefDTO{ID: r.ID, Name: r.Name} }
func itemRef(r ItemRef) itemRefDTO { return itemRefDTO{ID: r.ID, Name: r.Name, Unit: r.Unit} }
func penRefPtr(r *PenRef) *penRefDTO {
	if r == nil {
		return nil
	}
	d := penRef(*r)
	return &d
}

func stamp(t time.Time) string   { return t.In(httpx.Jakarta).Format(time.RFC3339) }
func dateStr(t time.Time) string { return httpx.FormatDate(t) }

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func datePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := dateStr(*t)
	return &s
}

func qtyStr(q Qty) string { return q.String() }

func qtyPtrStr(q *Qty) *string {
	if q == nil {
		return nil
	}
	s := q.String()
	return &s
}

func i64(v int64) *int64 { return &v }

// --- parameter query ----------------------------------------------------------------------

func (h *Handler) now() time.Time { return h.svc.now() }

// setDefault mengisi parameter query bila belum ada.
func setDefault(r *http.Request, name, def string) {
	q := r.URL.Query()
	if q.Get(name) == "" {
		q.Set(name, def)
		r.URL.RawQuery = q.Encode()
	}
}

func uuidParam(r *http.Request, name string) (string, error) {
	v := r.URL.Query().Get(name)
	if v != "" && !id.Valid(v) {
		return "", apperr.BadRequest("Parameter " + name + " tidak valid.")
	}
	return v, nil
}

func boolParam(r *http.Request, name string) (*bool, error) {
	switch v := r.URL.Query().Get(name); v {
	case "":
		return nil, nil
	case "true":
		t := true
		return &t, nil
	case "false":
		f := false
		return &f, nil
	default:
		return nil, apperr.BadRequest("Parameter " + name + " harus true atau false.")
	}
}

func csvParam(r *http.Request, name string) []string {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

// parseParams membaca parameter daftar baku + saringan modul ini. defPeriod "" = tanpa periode bawaan.
func (h *Handler) parseParams(r *http.Request, defPeriod string, defLimit int) (ListParams, error) {
	if defPeriod != "" {
		setDefault(r, "period", defPeriod)
	}
	if defLimit > 0 {
		setDefault(r, "limit", strconv.Itoa(defLimit))
	}
	lq, err := httpx.ParseList(r, h.now())
	if err != nil {
		return ListParams{}, err
	}
	off, err := decodeOffset(lq.Cursor)
	if err != nil {
		return ListParams{}, err
	}
	lp := ListParams{Q: lq.Q, Limit: lq.Limit, Offset: off, Sort: lq.Sort, From: lq.From, To: lq.To, Status: lq.Status,
		Type: csvParam(r, "type"), TimeSlot: csvParam(r, "time_slot"), Code: r.URL.Query().Get("code"), Kind: r.URL.Query().Get("kind")}
	for name, dst := range map[string]*string{"pen_id": &lp.PenID, "block_id": &lp.BlockID, "item_id": &lp.ItemID, "supplier_id": &lp.SupplierID,
		"category_id": &lp.CategoryID, "shift_id": &lp.ShiftID, "exclude_block_id": &lp.ExcludeBlock} {
		if *dst, err = uuidParam(r, name); err != nil {
			return lp, err
		}
	}
	if lp.IsEmpty, err = boolParam(r, "is_empty"); err != nil {
		return lp, err
	}
	if lp.IsFeed, err = boolParam(r, "is_feed"); err != nil {
		return lp, err
	}
	var b *bool
	if b, err = boolParam(r, "has_difference"); err != nil {
		return lp, err
	}
	lp.HasDiff = b != nil && *b
	if b, err = boolParam(r, "below_minimum"); err != nil {
		return lp, err
	}
	lp.BelowMin = b != nil && *b
	if b, err = boolParam(r, "with_occupancy"); err != nil {
		return lp, err
	}
	lp.WithOccupy = b != nil && *b
	return lp, nil
}

// --- body request ---------------------------------------------------------------------------

// decodeOptional membaca body JSON ketat tetapi menerima body kosong (dianggap {}).
func decodeOptional(r *http.Request, dst any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20+1))
	if err != nil {
		return apperr.BadRequest("Body permintaan tidak valid.").Wrap(err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return httpx.Decode(r, dst)
}

// optJSON menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type optJSON[T any] struct{ Opt[T] }

func (o *optJSON[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

func principal(r *http.Request) *auth.Principal { return auth.From(r.Context()) }

func listResp(w http.ResponseWriter, data any, page httpx.Page, summary any) error {
	return httpx.List(w, data, page, summary)
}
