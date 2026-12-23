package opspenjualan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// Handler menerjemahkan HTTP ⇄ Service. Respons detail dokumen dibaca lewat rute GET milik paket penjualan/keuangan
// (Router) di dalam transaksi permintaan yang sama, sehingga bentuk JSON & penghilangan field 💰 menurut izin tetap
// satu-satunya sumber kebenaran (ABK tak pernah menerima rupiah).
type Handler struct {
	svc    *Service
	router http.Handler
}

// NewHandler merakit handler. router = router aplikasi (untuk membaca detail terbaru lewat GET internal).
func NewHandler(svc *Service, router http.Handler) *Handler {
	return &Handler{svc: svc, router: router}
}

// Binding memasangkan rute desain dengan handlernya (didaftarkan app lewat wireDeps.Handle).
type Binding struct {
	Method, Path string
	Fn           httpx.HandlerFunc
}

// Bindings = 17 endpoint modul ini.
func (h *Handler) Bindings() []Binding {
	return []Binding{
		{"POST", "/v1/sales-orders/{id}/cancel", h.cancelSO},
		{"DELETE", "/v1/sales-orders/{id}", h.deleteSO},
		{"PUT", "/v1/weigh-notes/{id}/lines", h.putWeighLines},
		{"POST", "/v1/weigh-notes/{id}/complete", h.completeWN},
		{"POST", "/v1/weigh-notes/{id}/void", h.voidWN},
		{"DELETE", "/v1/weigh-notes/{id}", h.deleteWN},
		{"PATCH", "/v1/invoices/{id}", h.reviseInvoice},
		{"POST", "/v1/invoices/{id}/void", h.voidInvoice},
		{"GET", "/v1/sales-orders/{id}/chiller-details", h.getChiller},
		{"PUT", "/v1/sales-orders/{id}/chiller-details", h.putChiller},
		{"POST", "/v1/payments/{id}/void", h.voidPayment},
		{"POST", "/v1/delivery-notes/{id}/void", h.voidDN},
		{"POST", "/v1/shipments/{id}/cancel", h.cancelShipment},
		{"DELETE", "/v1/customers/{id}", h.deleteCustomer},
		{"GET", "/v1/legacy-service-notes", h.listLegacy},
		{"POST", "/v1/expenses/{id}/void", h.voidExpense},
		{"POST", "/v1/revenues/{id}/void", h.voidRevenue},
	}
}

// --- util -------------------------------------------------------------------------------------------------------

// actionBody adalah body aksi pembatalan §5.1.
type actionBody struct {
	Reason  string `json:"reason"`
	Version *int   `json:"version"`
}

func decodeBody(r *http.Request, dst any) error { return httpx.Decode(r, dst) }

// queryVersion membaca ?version= (opsional) pada DELETE.
func queryVersion(r *http.Request) (*int, error) {
	s := strings.TrimSpace(r.URL.Query().Get("version"))
	if s == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return nil, apperr.BadRequest("Parameter version tidak valid.")
	}
	return &n, nil
}

type recorder struct {
	h      http.Header
	status int
	body   bytes.Buffer
}

func (r *recorder) Header() http.Header         { return r.h }
func (r *recorder) WriteHeader(code int)        { r.status = code }
func (r *recorder) Write(b []byte) (int, error) { return r.body.Write(b) }

// readDetail memanggil GET path lewat router aplikasi dengan identitas & konteks (transaksi) yang sama.
// Mengembalikan isi "data" (peta) atau nil bila peminta tak berhak membuka detail (403/404).
func (h *Handler) readDetail(r *http.Request, path string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, path, nil)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	for _, k := range []string{"Authorization", "X-Farm-Id", "X-App-Platform", "X-App-Version", "Accept-Language", "X-Request-Id"} {
		if v := r.Header.Get(k); v != "" {
			req.Header.Set(k, v)
		}
	}
	rec := &recorder{h: http.Header{}, status: http.StatusOK}
	h.router.ServeHTTP(rec, req)
	if rec.status == http.StatusForbidden || rec.status == http.StatusNotFound {
		return nil, nil
	}
	if rec.status != http.StatusOK {
		return nil, apperr.Internal(fmt.Errorf("opspenjualan: detail %s: status %d", path, rec.status))
	}
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.body.Bytes(), &env); err != nil {
		return nil, apperr.Internal(err)
	}
	return env.Data, nil
}

// respondDetail menulis 200 + detail terbaru dokumen (setelah aksi). patch boleh menambah/mengubah field.
func (h *Handler) respondDetail(w http.ResponseWriter, r *http.Request, path, id string, patch func(d map[string]any)) error {
	return h.respondDetailWarn(w, r, path, id, nil, patch)
}

// respondDetailWarn seperti respondDetail, ditambah `warnings[]` (dihilangkan bila kosong).
func (h *Handler) respondDetailWarn(w http.ResponseWriter, r *http.Request, path, id string, warns []httpx.Warning, patch func(d map[string]any)) error {
	d, err := h.readDetail(r, path)
	if err != nil {
		return err
	}
	if d == nil { // peminta berhak mengubah tetapi tak berhak membuka detail: balas minimal
		d = map[string]any{"id": id}
	}
	if patch != nil {
		patch(d)
	}
	return httpx.JSONWithWarnings(w, http.StatusOK, d, warns)
}

func actions(d map[string]any) []string {
	var out []string
	if a, ok := d["allowed_actions"].([]any); ok {
		for _, x := range a {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

func setActions(d map[string]any, add ...string) {
	have := actions(d)
	seen := map[string]bool{}
	out := make([]string, 0, len(have)+len(add))
	for _, a := range append(have, add...) {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	d["allowed_actions"] = out
}

func str(d map[string]any, k string) string { s, _ := d[k].(string); return s }

func cancellation(p *auth.Principal, d map[string]any, at, reason string) map[string]any {
	return map[string]any{"by": map[string]any{"id": p.UserID, "name": p.Name}, "at": at, "reason": reason}
}

// --- Sales Order ------------------------------------------------------------------------------------------------

func (h *Handler) cancelSO(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.CancelSalesOrder(r.Context(), p, id, b.Reason, b.Version); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/sales-orders/"+id, id, func(d map[string]any) {
		d["cancellation"] = cancellation(p, d, str(d, "cancelled_at"), strings.TrimSpace(b.Reason))
		d["allowed_actions"] = []string{}
	})
}

func (h *Handler) deleteSO(w http.ResponseWriter, r *http.Request) error {
	v, err := queryVersion(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteDraftSalesOrder(r.Context(), principal(r), r.PathValue("id"), v); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// --- Nota timbang -------------------------------------------------------------------------------------------------

func (h *Handler) putWeighLines(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b struct {
		Lines []struct {
			Seq     *int   `json:"seq"`
			Eartag  string `json:"eartag"`
			WeightG *int64 `json:"weight_g"`
		} `json:"lines"`
	}
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	lines := make([]WeighLineInput, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = WeighLineInput{Seq: l.Seq, Eartag: l.Eartag, WeightG: l.WeightG}
	}
	id := r.PathValue("id")
	if err := h.svc.SaveWeighNoteLines(r.Context(), p, id, lines); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/weigh-notes/"+id, id, func(d map[string]any) {
		var add []string
		if p.Can("sales.manage") {
			add = append(add, "edit_lines", "complete")
		}
		if p.Can("sales.void") {
			add = append(add, "delete")
		}
		setActions(d, add...)
	})
}

func (h *Handler) completeWN(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	if err := h.svc.CompleteWeighNote(r.Context(), p, r.PathValue("id")); err != nil {
		return err
	}
	id := r.PathValue("id")
	return h.respondDetail(w, r, "/v1/weigh-notes/"+id, id, func(d map[string]any) {
		if p.Can("sales.void") && d["invoice"] == nil {
			setActions(d, "void")
		}
	})
}

func (h *Handler) voidWN(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidWeighNote(r.Context(), p, id, b.Reason); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/weigh-notes/"+id, id, func(d map[string]any) {
		d["void"] = cancellation(p, d, time.Now().In(httpx.Jakarta).Format(time.RFC3339), strings.TrimSpace(b.Reason))
	})
}

func (h *Handler) deleteWN(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteDraftWeighNote(r.Context(), principal(r), r.PathValue("id")); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// --- Invoice ------------------------------------------------------------------------------------------------------

type optStr struct{ OptString }

func (o *optStr) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

func (h *Handler) reviseInvoice(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	if !p.Can(permFinanceView) {
		return apperr.Forbidden() // izin rute invoice.manage + finance.view di handler (§6.13.3)
	}
	var b struct {
		Version     *int   `json:"version"`
		Reason      string `json:"reason"`
		DueDate     optStr `json:"due_date"`
		CustomerPO  optStr `json:"customer_po"`
		ShipDate    optStr `json:"ship_date"`
		ShipAddress optStr `json:"ship_address"`
		Items       *[]struct {
			ID        string `json:"id"`
			UnitPrice *int64 `json:"unit_price"`
		} `json:"items"`
		ExtraCosts *[]struct {
			Kind   string `json:"kind"`
			Amount *int64 `json:"amount"`
			Note   string `json:"note"`
		} `json:"extra_costs"`
	}
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	in := ReviseInput{Version: b.Version, Reason: b.Reason, DueDate: b.DueDate.OptString, CustomerPO: b.CustomerPO.OptString,
		ShipDate: b.ShipDate.OptString, ShipAddress: b.ShipAddress.OptString}
	if b.Items != nil {
		items := make([]ReviseItem, len(*b.Items))
		for i, x := range *b.Items {
			items[i] = ReviseItem{ID: x.ID, UnitPrice: x.UnitPrice}
		}
		in.Items = &items
	}
	if b.ExtraCosts != nil {
		fees := make([]FeeInput, len(*b.ExtraCosts))
		for i, x := range *b.ExtraCosts {
			fees[i] = FeeInput{Kind: x.Kind, Amount: x.Amount, Note: x.Note}
		}
		in.ExtraCosts = &fees
	}
	id := r.PathValue("id")
	rev, ver, err := h.svc.ReviseInvoice(r.Context(), p, id, in)
	if err != nil {
		return err
	}
	return h.respondDetailWarn(w, r, "/v1/invoices/"+id, id, h.svc.feeWarnings(in), func(d map[string]any) {
		d["revision"] = rev
		d["version"] = ver
		var add []string
		if p.Can("invoice.manage") && str(d, "status") != "paid" && str(d, "status") != "cancelled" {
			add = append(add, "revise")
		}
		if pays, _ := d["payments"].([]any); p.Can("invoice.void") && len(pays) == 0 {
			add = append(add, "void")
		}
		setActions(d, add...)
	})
}

func (h *Handler) voidInvoice(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidInvoice(r.Context(), p, id, b.Reason, b.Version); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/invoices/"+id, id, nil)
}

// --- Chiller ------------------------------------------------------------------------------------------------------

type chillerDTO struct {
	Route          string `json:"route"`
	DistanceKm     string `json:"distance_km"`
	DepartAt       string `json:"depart_at"`
	ReturnAt       string `json:"return_at"`
	OvertimeHours  string `json:"overtime_hours"`
	ChillerAmount  *int64 `json:"chiller_amount,omitempty"`
	OvertimeAmount *int64 `json:"overtime_amount,omitempty"`
	RatePerKm      *int64 `json:"rate_per_km_amount,omitempty"`
	OvertimeRate   *int64 `json:"driver_overtime_rate_per_hour_amount,omitempty"`
	WorkStartTime  string `json:"work_start_time"`
	WorkEndTime    string `json:"work_end_time"`
	UpdatedAt      string `json:"updated_at"`
}

func moneyPtr(p *auth.Principal, v int64) *int64 {
	if !p.CanSeeMoney() {
		return nil
	}
	return &v
}

func toChillerDTO(p *auth.Principal, c *Chiller) *chillerDTO {
	if c == nil {
		return nil
	}
	return &chillerDTO{Route: c.Route, DistanceKm: Hundredths(c.DistanceHundred), DepartAt: c.DepartAt.In(httpx.Jakarta).Format(time.RFC3339),
		ReturnAt: c.ReturnAt.In(httpx.Jakarta).Format(time.RFC3339), OvertimeHours: Hundredths(c.OvertimeHundred),
		ChillerAmount: moneyPtr(p, c.ChillerAmount), OvertimeAmount: moneyPtr(p, c.OvertimeAmount), RatePerKm: moneyPtr(p, c.RatePerKm),
		OvertimeRate: moneyPtr(p, c.OvertimeRate), WorkStartTime: c.WorkStart, WorkEndTime: c.WorkEnd, UpdatedAt: c.UpdatedAt.In(httpx.Jakarta).Format(time.RFC3339)}
}

func (h *Handler) getChiller(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	c, status, err := h.svc.GetChiller(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	acts := []string{}
	if p.Can("sales.manage") && (status == "draft" || status == "proposed" || status == "processing") {
		acts = append(acts, "edit_chiller")
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(map[string]any{"data": toChillerDTO(p, c), "allowed_actions": acts})
}

// decimalJSON menerima desimal sebagai string ("12.5") atau angka JSON.
type decimalJSON string

func (d *decimalJSON) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*d = decimalJSON(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*d = decimalJSON(n.String())
	return nil
}

func (h *Handler) putChiller(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b struct {
		Route      string       `json:"route"`
		DistanceKm *decimalJSON `json:"distance_km"`
		DepartAt   *time.Time   `json:"depart_at"`
		ReturnAt   *time.Time   `json:"return_at"`
		Version    *int         `json:"version"`
		Reason     string       `json:"reason"`
		Clear      bool         `json:"clear"`
	}
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	in := ChillerInput{Route: b.Route, DepartAt: b.DepartAt, ReturnAt: b.ReturnAt, Version: b.Version, Reason: b.Reason, Clear: b.Clear}
	if b.DistanceKm != nil {
		s := string(*b.DistanceKm)
		in.Distance = &s
	}
	c, warns, err := h.svc.SaveChiller(r.Context(), p, r.PathValue("id"), in)
	if err != nil {
		return err
	}
	if warns == nil {
		warns = []httpx.Warning{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(map[string]any{"data": toChillerDTO(p, c), "warnings": warns})
}

// --- Pembayaran, surat jalan, pengiriman -------------------------------------------------------------------------

func (h *Handler) voidPayment(w http.ResponseWriter, r *http.Request) error {
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidPayment(r.Context(), principal(r), id, b.Reason); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/payments/"+id, id, nil)
}

func (h *Handler) voidDN(w http.ResponseWriter, r *http.Request) error {
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidDeliveryNote(r.Context(), principal(r), id, b.Reason); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/delivery-notes/"+id, id, nil)
}

func (h *Handler) cancelShipment(w http.ResponseWriter, r *http.Request) error {
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.CancelShipment(r.Context(), principal(r), id, b.Reason); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/shipments/"+id, id, nil)
}

func (h *Handler) deleteCustomer(w http.ResponseWriter, r *http.Request) error {
	v, err := queryVersion(r)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteCustomer(r.Context(), principal(r), r.PathValue("id"), v); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// --- Catatan jasa lama ------------------------------------------------------------------------------------------------

type legacyItemDTO struct {
	Name           string `json:"name"`
	Qty            string `json:"qty"`
	Unit           string `json:"unit"`
	UnitPrice      *int64 `json:"unit_price,omitempty"`
	SubtotalAmount *int64 `json:"subtotal_amount,omitempty"`
}

type legacyDTO struct {
	ID       string `json:"id"`
	Number   string `json:"number"`
	Date     string `json:"date"`
	Customer struct {
		ID   *string `json:"id"`
		Name string  `json:"name"`
	} `json:"customer"`
	Kind           string          `json:"kind"`
	Items          []legacyItemDTO `json:"items"`
	TotalAmount    *int64          `json:"total_amount,omitempty"`
	Note           *string         `json:"note"`
	AllowedActions []string        `json:"allowed_actions"`
}

func formatQty(m int64) string {
	w, f := m/1000, m%1000
	if f == 0 {
		return strconv.FormatInt(w, 10)
	}
	return strconv.FormatInt(w, 10) + "." + strings.TrimRight(fmt.Sprintf("%03d", f), "0")
}

func (h *Handler) listLegacy(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	lq, err := httpx.ParseList(r, time.Now())
	if err != nil {
		return err
	}
	var cur struct {
		O int `json:"o"`
	}
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return err
	}
	if cur.O < 0 {
		return apperr.BadRequest("Parameter cursor tidak valid.")
	}
	if lq.Sort != "" && lq.Sort != "-date" && lq.Sort != "date" {
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	qp := r.URL.Query()
	f := LegacyFilter{Kind: qp.Get("kind"), CustomerID: qp.Get("customer_id"), Q: lq.Q, From: lq.From, To: lq.To, Ascending: lq.Sort == "date", Offset: cur.O, Limit: lq.Limit}
	res, err := h.svc.ListLegacyNotes(r.Context(), p, f)
	if err != nil {
		return err
	}
	out := make([]legacyDTO, 0, len(res.Items))
	for _, n := range res.Items {
		d := legacyDTO{ID: n.ID, Number: n.Number, Date: httpx.FormatDate(n.Date), Kind: n.Kind, TotalAmount: moneyPtr(p, n.Total), AllowedActions: []string{"view_pdf"}, Items: []legacyItemDTO{}}
		if n.CustomerID != "" {
			cid := n.CustomerID
			d.Customer.ID = &cid
		}
		d.Customer.Name = n.CustomerName
		if n.Note != "" {
			note := n.Note
			d.Note = &note
		}
		for _, it := range n.Items {
			d.Items = append(d.Items, legacyItemDTO{Name: it.Name, Qty: formatQty(it.QtyMilli), Unit: it.Unit, UnitPrice: moneyPtr(p, it.UnitPrice), SubtotalAmount: moneyPtr(p, it.Subtotal)})
		}
		out = append(out, d)
	}
	pg := httpx.Page{Total: res.Total, HasMore: res.HasMore}
	if res.HasMore {
		next := httpx.EncodeCursor(struct {
			O int `json:"o"`
		}{cur.O + lq.Limit})
		pg.NextCursor = &next
	}
	sum := struct {
		Count       int    `json:"count"`
		TotalAmount *int64 `json:"total_amount,omitempty"`
	}{res.Total, moneyPtr(p, res.Sum)}
	return httpx.List(w, out, pg, sum)
}

// --- Keuangan -------------------------------------------------------------------------------------------------------

func (h *Handler) voidExpense(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidExpense(r.Context(), p, id, b.Reason, b.Version); err != nil {
		return err
	}
	return h.respondDetail(w, r, "/v1/expenses/"+id, id, func(d map[string]any) { d["allowed_actions"] = []string{} })
}

func (h *Handler) voidRevenue(w http.ResponseWriter, r *http.Request) error {
	p := principal(r)
	var b actionBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := h.svc.VoidRevenue(r.Context(), p, id, b.Reason); err != nil {
		return err
	}
	v, err := h.svc.GetRevenue(r.Context(), p.FarmID, id)
	if err != nil {
		return err
	}
	d := map[string]any{"id": v.ID, "number": v.Number, "date": httpx.FormatDate(v.Date), "status": v.Status, "party_name": v.PartyName, "category_name": v.CategoryName,
		"description": nil, "total_amount": v.Total, "source": v.Source, "invoice": nil, "void_reason": v.VoidReason, "allowed_actions": []string{}}
	if v.Description != "" {
		d["description"] = v.Description
	}
	if v.InvoiceID != "" {
		d["invoice"] = map[string]any{"id": v.InvoiceID, "number": v.InvoiceNumber}
	}
	return httpx.JSON(w, http.StatusOK, d)
}
