package penjualan

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service. Tanpa aturan bisnis.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Binding memasangkan rute desain (method + path) dengan handlernya. internal/app mendaftarkannya lewat
// wireDeps.Handle, yang mengambil metadata (izin, layar, 🔁) dari indeks endpoint.
type Binding struct {
	Method, Path string
	Fn           httpx.HandlerFunc
}

// Bindings = 44 endpoint modul ini (docs/endpoints/05-penjualan.md §2 dan PATCH surat jalan di 07 §6.13.6). Path statis didaftarkan di desain
// sebelum pola {id}; ServeMux Go memilih pola paling spesifik sehingga urutan di sini tidak berpengaruh.
func (h *Handler) Bindings() []Binding {
	return []Binding{
		{"GET", "/v1/customers", h.listCustomers},
		{"POST", "/v1/customers", h.createCustomer},
		{"GET", "/v1/customers/{id}", h.getCustomer},
		{"PATCH", "/v1/customers/{id}", h.updateCustomer},
		{"GET", "/v1/customers/{id}/invoices", h.customerHistory("invoices")},
		{"GET", "/v1/customers/{id}/sales-orders", h.customerHistory("sales-orders")},
		{"GET", "/v1/customers/{id}/payments", h.customerHistory("payments")},
		{"GET", "/v1/customers/{id}/shipments", h.customerHistory("shipments")},
		{"GET", "/v1/sales-orders", h.listSalesOrders},
		{"POST", "/v1/sales-orders", h.createSalesOrder},
		{"POST", "/v1/sales-orders/preview", h.previewSalesOrder},
		{"GET", "/v1/sales-orders/item-sources/livestock", h.listLivestockSources},
		{"GET", "/v1/sales-orders/item-sources/products", h.listProductSources},
		{"GET", "/v1/sales-orders/item-sources/carcasses", h.listCarcassSources},
		{"GET", "/v1/sales-orders/{id}", h.getSalesOrder},
		{"PATCH", "/v1/sales-orders/{id}", h.updateSalesOrder},
		{"POST", "/v1/sales-orders/{id}/propose", h.proposeSalesOrder},
		{"POST", "/v1/sales-orders/{id}/submit", h.submitSalesOrder},
		{"POST", "/v1/sales-orders/{id}/complete", h.completeSalesOrder},
		{"GET", "/v1/weigh-notes", h.listWeighNotes},
		{"GET", "/v1/weigh-notes/{id}", h.getWeighNote},
		{"GET", "/v1/invoices", h.listInvoices},
		{"GET", "/v1/invoices/{id}", h.getInvoice},
		{"GET", "/v1/receipts", h.listReceipts},
		{"GET", "/v1/receipts/{id}", h.getReceipt},
		{"GET", "/v1/delivery-notes", h.listDeliveryNotes},
		{"POST", "/v1/delivery-notes", h.createDeliveryNote},
		{"GET", "/v1/delivery-notes/prefill", h.prefillDeliveryNote},
		{"GET", "/v1/delivery-notes/{id}", h.getDeliveryNote},
		{"PATCH", "/v1/delivery-notes/{id}", h.updateDeliveryNote},
		{"POST", "/v1/delivery-notes/{id}/depart", h.departDeliveryNote},
		{"GET", "/v1/payments", h.listPayments},
		{"POST", "/v1/payments", h.createPayment},
		{"GET", "/v1/payments/{id}", h.getPayment},
		{"GET", "/v1/shipments", h.listShipments},
		{"GET", "/v1/shipments/{id}", h.getShipment},
		{"POST", "/v1/shipments/{id}/depart", h.departShipment},
		{"POST", "/v1/shipments/{id}/receive", h.receiveShipment},
		{"POST", "/v1/shipments/{id}/complete", h.completeShipment},
		{"GET", "/v1/services", h.listServices},
		{"GET", "/v1/services/catalog", h.serviceCatalog},
		{"GET", "/v1/lookups/customers", h.lookupCustomers},
		{"GET", "/v1/lookups/open-invoices", h.lookupOpenInvoices},
		{"GET", "/v1/lookups/payment-methods", h.lookupPaymentMethods},
	}
}

// --- util request -----------------------------------------------------------------------------------------

// opt menangkap tiga keadaan field JSON: tidak dikirim, null, atau bernilai.
type opt[T any] struct{ Opt[T] }

func (o *opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

// qtyJSON menerima kuantitas sebagai string desimal ("2", "12.5") atau angka JSON.
type qtyJSON string

func (q *qtyJSON) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*q = qtyJSON(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*q = qtyJSON(n.String())
	return nil
}

type offsetCursor struct {
	O int `json:"o"`
}

// listParams = parameter daftar baku + jendela halaman.
type listParams struct {
	lq httpx.ListQuery
	pg Page
}

func parseList(r *http.Request) (listParams, error) {
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return listParams{}, err
	}
	var c offsetCursor
	if err := httpx.DecodeCursor(lq.Cursor, &c); err != nil {
		return listParams{}, err
	}
	if c.O < 0 {
		return listParams{}, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return listParams{lq: lq, pg: Page{Offset: c.O, Limit: lq.Limit}}, nil
}

func (lp listParams) page(total int, hasMore bool) httpx.Page {
	pg := httpx.Page{Total: total, HasMore: hasMore}
	if hasMore {
		next := httpx.EncodeCursor(offsetCursor{O: lp.pg.Offset + lp.pg.Limit})
		pg.NextCursor = &next
	}
	return pg
}

func queryUUID(r *http.Request, name string) (string, error) {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v != "" && !validUUID(v) {
		return "", apperr.BadRequest("Parameter " + name + " tidak valid.")
	}
	return v, nil
}

func queryBool(r *http.Request, name string) (*bool, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return nil, apperr.BadRequest("Parameter " + name + " harus true atau false.")
	}
	return &b, nil
}

func queryList(r *http.Request, name string) []string {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

func decodeJSON(r *http.Request, dst any) error { return httpx.Decode(r, dst) }

func requireVersion(v *int) (int, error) {
	if v == nil {
		return 0, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
	}
	return *v, nil
}

// --- util respons -------------------------------------------------------------------------------------------

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func stampPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := stamp(*t)
	return &s
}

func datePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatDate(*t)
	return &s
}

func dateStr(t time.Time) string { return httpx.FormatDate(t) }

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// money mengembalikan nilai uang hanya untuk peminta berizin finance.view (selain itu field dihilangkan lewat omitempty).
func money(p *auth.Principal, v int64) *int64 {
	if !p.CanSeeMoney() {
		return nil
	}
	return &v
}

func moneyPtr(p *auth.Principal, v *int64) *int64 {
	if v == nil {
		return nil
	}
	return money(p, *v)
}

// nullableMoney: nilai uang | null untuk yang berizin; dihilangkan untuk yang tidak.
func nullableMoney(p *auth.Principal, v *int64) *json.RawMessage {
	if !p.CanSeeMoney() {
		return nil
	}
	var raw json.RawMessage = []byte("null")
	if v != nil {
		raw = []byte(strconv.FormatInt(*v, 10))
	}
	return &raw
}

func qtyStr(m int64) string { return FormatQty(m) }

func qtyPtr(m *int64) *string {
	if m == nil {
		return nil
	}
	s := FormatQty(*m)
	return &s
}

// --- DocRef -------------------------------------------------------------------------------------------------

type docRefDTO struct {
	ID      *string `json:"id,omitempty"`
	Number  string  `json:"number"`
	Status  *string `json:"status,omitempty"`
	CanOpen bool    `json:"can_open"`
}

// docRef membentuk DocRef menurut izin pembuka (§2.2). Tanpa izin: hanya number + can_open.
func docRef(p *auth.Principal, kind, id, number, status string) *docRefDTO {
	if id == "" && number == "" {
		return nil
	}
	d := &docRefDTO{Number: number, CanOpen: canOpen(p, kind)}
	if d.CanOpen && id != "" {
		d.ID = &id
		d.Status = strPtr(status)
	}
	return d
}

func linkRef(p *auth.Principal, kind string, l *DocLink) *docRefDTO {
	if l == nil {
		return nil
	}
	return docRef(p, kind, l.ID, l.Number, l.Status)
}

type customerRefDTO struct {
	ID      *string `json:"id,omitempty"`
	Name    string  `json:"name"`
	CanOpen bool    `json:"can_open"`
}

func customerRef(p *auth.Principal, id, name string) customerRefDTO {
	c := customerRefDTO{Name: name, CanOpen: canOpen(p, "customer")}
	if c.CanOpen {
		c.ID = &id
	}
	return c
}

type userRefDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func userRef(id, name string) *userRefDTO {
	if id == "" {
		return nil
	}
	return &userRefDTO{ID: id, Name: name}
}

type feeDTO struct {
	Kind   string  `json:"kind"`
	Amount int64   `json:"amount"`
	Note   *string `json:"note"`
}

// feesDTO: biaya tambahan 💰 — dihilangkan seluruhnya bila tak berizin.
func feesDTO(p *auth.Principal, fees []Fee) *[]feeDTO {
	if !p.CanSeeMoney() {
		return nil
	}
	out := make([]feeDTO, 0, len(fees))
	for _, f := range fees {
		out = append(out, feeDTO{Kind: f.Kind, Amount: f.Amount, Note: strPtr(f.Note)})
	}
	return &out
}

type jsonRaw = json.RawMessage

// writeEnvelope menulis objek amplop khusus (mis. daftar dengan kunci tambahan di luar `data`).
func writeEnvelope(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}
