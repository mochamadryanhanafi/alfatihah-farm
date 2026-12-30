package penjualan

import (
	"net/http"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// --- pembayaran ---------------------------------------------------------------------------------------------

type paymentDTO struct {
	ID          string         `json:"id"`
	Number      string         `json:"number"`
	Status      string         `json:"status"`
	Customer    customerRefDTO `json:"customer"`
	PaymentDate string         `json:"payment_date"`
	Method      string         `json:"method"`
	Invoice     *docRefDTO     `json:"invoice"`
	Amount      *int64         `json:"amount,omitempty"`
}

func toPaymentDTO(p *auth.Principal, x *Payment) paymentDTO {
	return paymentDTO{ID: x.ID, Number: x.Number, Status: x.Status, Customer: customerRef(p, x.CustomerID, x.CustomerName), PaymentDate: dateStr(x.PaymentDate),
		Method: x.Method, Invoice: docRef(p, "invoice", x.InvoiceID, x.InvoiceNumber, x.InvoiceStatus), Amount: money(p, x.Amount)}
}

func (h *Handler) listPayments(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	res, err := h.svc.ListPayments(r.Context(), p, PaymentFilter{From: lp.lq.From, To: lp.lq.To, Methods: queryList(r, "method"), Status: lp.lq.Status,
		CustomerID: cust, Q: lp.lq.Q, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]paymentDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toPaymentDTO(p, &res.Items[i]))
	}
	sum := struct {
		TransactionCount int    `json:"transaction_count"`
		ReceivedAmount   *int64 `json:"received_amount,omitempty"`
	}{res.Summary.TransactionCount, money(p, res.Summary.ReceivedAmount)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type proofDTO struct {
	UploadID    string `json:"upload_id"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

type invoiceSummaryDTO struct {
	TotalAmount       int64 `json:"total_amount"`
	PaidAmount        int64 `json:"paid_amount"`
	OutstandingAmount int64 `json:"outstanding_amount"`
}

type voidDTO struct {
	Reason *string     `json:"reason"`
	At     *string     `json:"at"`
	By     *userRefDTO `json:"by"`
}

type paymentDetailDTO struct {
	paymentDTO
	AmountInWords   *string            `json:"amount_in_words,omitempty"`
	BankAccount     *string            `json:"bank_account"`
	ReferenceNumber *string            `json:"reference_number"`
	Note            *string            `json:"note"`
	ReceivedBy      *userRefDTO        `json:"received_by"`
	Proof           *proofDTO          `json:"proof"`
	Receipt         *docRefDTO         `json:"receipt"`
	InvoiceSummary  *invoiceSummaryDTO `json:"invoice_summary,omitempty"`
	Outcome         string             `json:"outcome"`
	OverpaidAmount  *int64             `json:"overpaid_amount,omitempty"`
	Void            *voidDTO           `json:"void"`
	AllowedActions  []string           `json:"allowed_actions"`
}

func toPaymentDetail(p *auth.Principal, res *PaymentResult) paymentDetailDTO {
	x := res.Payment
	d := paymentDetailDTO{paymentDTO: toPaymentDTO(p, x), BankAccount: strPtr(x.BankAccount), ReferenceNumber: strPtr(x.ReferenceNumber), Note: strPtr(x.Note),
		ReceivedBy: userRef(x.ReceivedByID, x.ReceivedByName), Receipt: linkRef(p, "receipt", x.Receipt), Outcome: x.Outcome, OverpaidAmount: money(p, x.Overpaid),
		AllowedActions: PaymentAllowedActions(p, x)}
	if p.CanSeeMoney() {
		w := Terbilang(x.Amount)
		d.AmountInWords = &w
		out := x.InvoiceTotal - x.InvoicePaid
		if out < 0 {
			out = 0
		}
		d.InvoiceSummary = &invoiceSummaryDTO{TotalAmount: x.InvoiceTotal, PaidAmount: x.InvoicePaid, OutstandingAmount: out}
	}
	if res.Proof != nil {
		d.Proof = &proofDTO{UploadID: res.Proof.UploadID, FileName: res.Proof.FileName, ContentType: res.Proof.ContentType, Size: res.Proof.Size, URL: res.Proof.URL}
	}
	if x.Status == PayVoid {
		d.Void = &voidDTO{Reason: strPtr(x.VoidReason), At: stampPtr(x.VoidedAt), By: userRef(x.VoidedByID, x.VoidedByName)}
	}
	return d
}

type paymentReq struct {
	InvoiceID       string  `json:"invoice_id"`
	Amount          *int64  `json:"amount"`
	PaymentDate     *string `json:"payment_date"`
	Method          *string `json:"method"`
	BankAccount     *string `json:"bank_account"`
	ReferenceNumber *string `json:"reference_number"`
	ProofUploadID   *string `json:"proof_upload_id"`
	Note            *string `json:"note"`
}

func (h *Handler) createPayment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req paymentReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	res, err := h.svc.CreatePayment(r.Context(), p, PaymentInput(req))
	if err != nil {
		return err
	}
	return httpx.JSONWithWarnings(w, http.StatusCreated, toPaymentDetail(p, res), warnings(res.Warnings))
}

func (h *Handler) getPayment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	res, err := h.svc.GetPayment(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	dto := toPaymentDetail(p, res)
	dto.AllowedActions = PaymentExtraActions(p, res.Payment, dto.AllowedActions)
	return httpx.JSON(w, http.StatusOK, dto)
}

// --- jasa -----------------------------------------------------------------------------------------------------------

type serviceLineDTO struct {
	SalesOrder   *docRefDTO `json:"sales_order"`
	CustomerName string     `json:"customer_name"`
	OrderDate    string     `json:"order_date"`
	Kind         string     `json:"kind"`
	ServiceName  string     `json:"service_name"`
	Qty          string     `json:"qty"`
	Unit         string     `json:"unit"`
	UnitPrice    *int64     `json:"unit_price,omitempty"`
	Subtotal     *int64     `json:"subtotal_amount,omitempty"`
	Invoice      *docRefDTO `json:"invoice"`
}

type unitQtyDTO struct {
	Qty  string `json:"qty"`
	Unit string `json:"unit"`
}

type serviceStatDTO struct {
	Amount     *int64       `json:"amount,omitempty"`
	OrderCount int          `json:"order_count"`
	Qty        string       `json:"qty"`
	Unit       string       `json:"unit"`
	Quantities []unitQtyDTO `json:"quantities"`
}

func (h *Handler) listServices(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	res, err := h.svc.ListServiceOrders(r.Context(), p, r.URL.Query().Get("kind"), lp.lq.Q, lp.pg)
	if err != nil {
		return err
	}
	out := make([]serviceLineDTO, 0, len(res.Items))
	for _, l := range res.Items {
		out = append(out, serviceLineDTO{SalesOrder: docRef(p, "sales_order", l.SalesOrderID, l.SalesOrderNumber, l.SalesOrderStatus), CustomerName: l.CustomerName,
			OrderDate: dateStr(l.OrderDate), Kind: l.Kind, ServiceName: l.ServiceName, Qty: qtyStr(l.QtyMilli), Unit: l.Unit, UnitPrice: money(p, l.UnitPrice),
			Subtotal: money(p, l.Subtotal), Invoice: linkRef(p, "invoice", l.Invoice)})
	}
	st := func(m ServiceStat) serviceStatDTO {
		qs := make([]unitQtyDTO, 0, len(m.ByUnit))
		for _, u := range m.ByUnit {
			qs = append(qs, unitQtyDTO{Qty: qtyStr(u.QtyMilli), Unit: u.Unit})
		}
		return serviceStatDTO{Amount: money(p, m.Amount), OrderCount: m.OrderCount, Qty: qtyStr(m.QtyMilli), Unit: m.Unit, Quantities: qs}
	}
	sum := struct {
		Aqiqah     serviceStatDTO `json:"aqiqah_this_month"`
		Fertilizer serviceStatDTO `json:"fertilizer_this_month"`
		Filtered   serviceStatDTO `json:"filtered"`
	}{Aqiqah: st(res.Summary.Aqiqah), Fertilizer: st(res.Summary.Fertilizer), Filtered: st(res.Summary.Filtered)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

func (h *Handler) serviceCatalog(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	items, err := h.svc.ListCatalog(r.Context(), p)
	if err != nil {
		return err
	}
	type dto struct {
		ServiceID    string `json:"service_id"`
		Kind         string `json:"kind"`
		Name         string `json:"name"`
		Unit         string `json:"unit"`
		DefaultPrice *int64 `json:"default_price,omitempty"`
	}
	out := make([]dto, 0, len(items))
	for _, it := range items {
		out = append(out, dto{ServiceID: it.ID, Kind: it.Kind, Name: it.Name, Unit: it.Unit, DefaultPrice: money(p, it.DefaultPrice)})
	}
	return httpx.JSON(w, http.StatusOK, out)
}

// --- lookup -----------------------------------------------------------------------------------------------------------

func (h *Handler) lookupCustomers(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	inc, err := queryBool(r, "include_inactive")
	if err != nil {
		return err
	}
	res, err := h.svc.LookupCustomers(r.Context(), p, lp.lq.Q, inc != nil && *inc, lp.pg)
	if err != nil {
		return err
	}
	type dto struct {
		ID       string  `json:"id"`
		Label    string  `json:"label"`
		Sublabel *string `json:"sublabel"`
		Disabled bool    `json:"disabled"`
		Type     string  `json:"type"`
		City     *string `json:"city"`
		Address  *string `json:"address"`
		IsActive bool    `json:"is_active"`
	}
	out := make([]dto, 0, len(res.Items))
	for _, c := range res.Items {
		out = append(out, dto{ID: c.ID, Label: c.Name, Sublabel: strPtr(c.City), Disabled: !c.IsActive, Type: c.Type, City: strPtr(c.City), Address: strPtr(c.Address), IsActive: c.IsActive})
	}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
}

func (h *Handler) lookupOpenInvoices(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	deliverable := false
	switch r.URL.Query().Get("scope") {
	case "", "outstanding":
	case "deliverable":
		deliverable = true
	default:
		return apperr.BadRequest("Parameter scope tidak dikenal.")
	}
	res, err := h.svc.LookupOpenInvoices(r.Context(), p, lp.lq.Q, cust, deliverable, lp.pg)
	if err != nil {
		return err
	}
	type dto struct {
		ID                string `json:"id"`
		Label             string `json:"label"`
		Sublabel          string `json:"sublabel"`
		Disabled          bool   `json:"disabled"`
		CustomerName      string `json:"customer_name"`
		DueDate           string `json:"due_date"`
		IsOverdue         bool   `json:"is_overdue"`
		Status            string `json:"status"`
		TotalAmount       *int64 `json:"total_amount,omitempty"`
		PaidAmount        *int64 `json:"paid_amount,omitempty"`
		OutstandingAmount *int64 `json:"outstanding_amount,omitempty"`
	}
	out := make([]dto, 0, len(res.Items))
	for _, o := range res.Items {
		out = append(out, dto{ID: o.ID, Label: o.Number, Sublabel: o.CustomerName, CustomerName: o.CustomerName, DueDate: dateStr(o.DueDate), IsOverdue: o.IsOverdue,
			Status: o.Status, TotalAmount: money(p, o.Total), PaidAmount: money(p, o.Paid), OutstandingAmount: money(p, o.Outstanding)})
	}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
}

func (h *Handler) lookupPaymentMethods(w http.ResponseWriter, r *http.Request) error {
	type dto struct {
		ID        string `json:"id"`
		Label     string `json:"label"`
		Disabled  bool   `json:"disabled"`
		IsDefault bool   `json:"is_default,omitempty"`
	}
	return httpx.JSON(w, http.StatusOK, []dto{
		{ID: "cash", Label: "Tunai"}, {ID: "transfer", Label: "Transfer Bank", IsDefault: true}, {ID: "qris", Label: "QRIS"},
		{ID: "giro", Label: "Giro/Cek"}, {ID: "other", Label: "Lainnya"},
	})
}
