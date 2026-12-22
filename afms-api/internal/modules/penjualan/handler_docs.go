package penjualan

import (
	"net/http"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// --- nota timbang -------------------------------------------------------------------------------------------

type weighNoteDTO struct {
	ID             string         `json:"id"`
	Number         string         `json:"number"`
	Status         string         `json:"status"`
	Customer       customerRefDTO `json:"customer"`
	Date           string         `json:"date"`
	SalesOrder     *docRefDTO     `json:"sales_order"`
	HeadCount      int            `json:"head_count"`
	TotalWeightG   *int64         `json:"total_weight_g"`
	AverageWeightG *int64         `json:"average_weight_g"`
}

func avgWeight(total *int64, head int) *int64 {
	if total == nil || head <= 0 {
		return nil
	}
	a := roundDiv(*total, int64(head))
	return &a
}

func toWeighNoteDTO(p *auth.Principal, n *WeighNote) weighNoteDTO {
	return weighNoteDTO{ID: n.ID, Number: n.Number, Status: n.Status, Customer: customerRef(p, n.CustomerID, n.CustomerName), Date: dateStr(n.Date),
		SalesOrder: docRef(p, "sales_order", n.SalesOrderID, n.SalesOrderNumber, n.SalesOrderStatus), HeadCount: n.HeadCount, TotalWeightG: n.TotalWeightG,
		AverageWeightG: avgWeight(n.TotalWeightG, n.HeadCount)}
}

func (h *Handler) listWeighNotes(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	res, err := h.svc.ListWeighNotes(r.Context(), p, WeighNoteFilter{From: lp.lq.From, To: lp.lq.To, Status: lp.lq.Status, Q: lp.lq.Q, CustomerID: cust, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]weighNoteDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toWeighNoteDTO(p, &res.Items[i]))
	}
	sum := struct {
		NoteCount      int   `json:"note_count"`
		HeadCount      int   `json:"head_count"`
		TotalWeightG   int64 `json:"total_weight_g"`
		AverageWeightG int64 `json:"average_weight_g"`
	}{res.Summary.NoteCount, res.Summary.HeadCount, res.Summary.TotalWeightG, res.Summary.AverageWeightG}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type weighLineDTO struct {
	Seq          int       `json:"seq"`
	Eartag       string    `json:"eartag"`
	Livestock    *lsRefDTO `json:"livestock"`
	IsRegistered bool      `json:"is_registered"`
	CategoryName *string   `json:"category_name"`
	WeightG      int64     `json:"weight_g"`
}

type weighNoteDetailDTO struct {
	weighNoteDTO
	Lines           []weighLineDTO `json:"lines"`
	CustomerAddress *string        `json:"customer_address"`
	CustomerPO      *string        `json:"customer_po"`
	CheckerName     *string        `json:"checker_name"`
	CreatedBy       *userRefDTO    `json:"created_by"`
	Note            *string        `json:"note"`
	Void            *voidDTO       `json:"void"`
	Invoice         *docRefDTO     `json:"invoice"`
	Receipt         *docRefDTO     `json:"receipt"`
	AllowedActions  []string       `json:"allowed_actions"`
}

func (h *Handler) getWeighNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	n, err := h.svc.GetWeighNote(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	lines := make([]weighLineDTO, 0, len(n.Lines))
	for _, l := range n.Lines {
		d := weighLineDTO{Seq: l.Seq, Eartag: l.Eartag, IsRegistered: l.IsRegistered, CategoryName: strPtr(l.CategoryName), WeightG: l.WeightG}
		if l.LivestockID != "" {
			can := canOpen(p, "livestock")
			ref := &lsRefDTO{Eartag: l.Eartag, CanOpen: can}
			if can {
				id := l.LivestockID
				ref.ID = &id
			}
			d.Livestock = ref
		}
		lines = append(lines, d)
	}
	x, err := h.svc.WNExtras(r.Context(), p, n.ID)
	if err != nil {
		return err
	}
	dto := weighNoteDetailDTO{weighNoteDTO: toWeighNoteDTO(p, n), Lines: lines, CustomerAddress: strPtr(n.CustomerAddress),
		CustomerPO: strPtr(n.CustomerPO), CheckerName: strPtr(n.CheckerName), CreatedBy: userRef(n.CreatedByID, n.CreatedByName), Note: strPtr(n.Note),
		Invoice: linkRef(p, "invoice", n.Invoice), Receipt: linkRef(p, "receipt", n.Receipt), AllowedActions: []string{"view_pdf"}}
	dto.AllowedActions = WNExtraActions(p, n, x, dto.AllowedActions)
	if c := x.Void; c.At != nil {
		dto.Void = &voidDTO{Reason: strPtr(c.Reason), At: stampPtr(c.At), By: userRef(c.ByID, c.ByName)}
	}
	return httpx.JSON(w, http.StatusOK, dto)
}

// --- invoice ----------------------------------------------------------------------------------------------------

type invoiceDTO struct {
	ID                string         `json:"id"`
	Number            string         `json:"number"`
	Status            string         `json:"status"`
	Customer          customerRefDTO `json:"customer"`
	InvoiceDate       string         `json:"invoice_date"`
	DueDate           string         `json:"due_date"`
	IsOverdue         bool           `json:"is_overdue"`
	CustomerPO        *string        `json:"customer_po"`
	TotalAmount       *int64         `json:"total_amount,omitempty"`
	PaidAmount        *int64         `json:"paid_amount,omitempty"`
	OutstandingAmount *int64         `json:"outstanding_amount,omitempty"`
}

func toInvoiceDTO(p *auth.Principal, i *Invoice) invoiceDTO {
	return invoiceDTO{ID: i.ID, Number: i.Number, Status: i.Status, Customer: customerRef(p, i.CustomerID, i.CustomerName), InvoiceDate: dateStr(i.InvoiceDate),
		DueDate: dateStr(i.DueDate), IsOverdue: i.IsOverdue(), CustomerPO: strPtr(i.CustomerPO), TotalAmount: money(p, i.Total), PaidAmount: money(p, i.Paid),
		OutstandingAmount: money(p, i.Outstanding())}
}

func (h *Handler) listInvoices(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	has, err := queryBool(r, "has_outstanding")
	if err != nil {
		return err
	}
	res, err := h.svc.ListInvoices(r.Context(), p, InvoiceFilter{From: lp.lq.From, To: lp.lq.To, Status: lp.lq.Status, Q: lp.lq.Q, CustomerID: cust,
		HasOutstanding: has != nil && *has, Sort: lp.lq.Sort, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]invoiceDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toInvoiceDTO(p, &res.Items[i]))
	}
	sum := struct {
		InvoiceCount      int    `json:"invoice_count"`
		TotalAmount       *int64 `json:"total_amount,omitempty"`
		PaidAmount        *int64 `json:"paid_amount,omitempty"`
		OutstandingAmount *int64 `json:"outstanding_amount,omitempty"`
	}{res.Summary.InvoiceCount, money(p, res.Summary.TotalAmount), money(p, res.Summary.PaidAmount), money(p, res.Summary.Outstanding)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type invoiceItemDTO struct {
	ID        string  `json:"id"`
	Seq       int     `json:"seq"`
	Title     string  `json:"title"`
	Subtitle  *string `json:"subtitle"`
	Qty       string  `json:"qty"`
	Unit      string  `json:"unit"`
	WeightG   *int64  `json:"weight_g"`
	PriceUnit string  `json:"price_unit"`
	UnitPrice *int64  `json:"unit_price,omitempty"`
	Subtotal  *int64  `json:"subtotal_amount,omitempty"`
}

type invoicePaymentDTO struct {
	ID              *string    `json:"id,omitempty"`
	Number          string     `json:"number"`
	PaymentDate     string     `json:"payment_date"`
	Method          string     `json:"method"`
	ReferenceNumber *string    `json:"reference_number"`
	Amount          *int64     `json:"amount,omitempty"`
	Receipt         *docRefDTO `json:"receipt,omitempty"`
	CanOpen         bool       `json:"can_open"`
}

func paymentLines(p *auth.Principal, ps []PaymentLine) []invoicePaymentDTO {
	out := make([]invoicePaymentDTO, 0, len(ps))
	for _, x := range ps {
		can := canOpen(p, "payment")
		d := invoicePaymentDTO{Number: x.Number, PaymentDate: dateStr(x.PaymentDate), Method: x.Method, ReferenceNumber: strPtr(x.ReferenceNumber),
			Amount: money(p, x.Amount), Receipt: docRef(p, "receipt", x.ReceiptID, x.ReceiptNumber, x.ReceiptStatus), CanOpen: can}
		if can {
			id := x.ID
			d.ID = &id
		}
		out = append(out, d)
	}
	return out
}

type cancellationDTO struct {
	By     *userRefDTO `json:"by"`
	At     *string     `json:"at"`
	Reason *string     `json:"reason"`
}

type invoiceDetailDTO struct {
	invoiceDTO
	OverpaidAmount *int64              `json:"overpaid_amount,omitempty"`
	TermDays       int                 `json:"term_days"`
	OverdueDays    int                 `json:"overdue_days"`
	Items          []invoiceItemDTO    `json:"items"`
	SubtotalAmount *int64              `json:"subtotal_amount,omitempty"`
	ExtraCosts     *[]feeDTO           `json:"extra_costs,omitempty"`
	AmountInWords  *string             `json:"amount_in_words,omitempty"`
	Payments       []invoicePaymentDTO `json:"payments"`
	ShipDate       *string             `json:"ship_date"`
	ShipAddress    *string             `json:"ship_address"`
	SaleType       string              `json:"sale_type"`
	SalesOrder     *docRefDTO          `json:"sales_order"`
	WeighNote      *docRefDTO          `json:"weigh_note"`
	Receipt        *docRefDTO          `json:"receipt"`
	DeliveryNote   *docRefDTO          `json:"delivery_note"`
	Shipment       *docRefDTO          `json:"shipment"`
	IssuedAt       string              `json:"issued_at"`
	CreatedBy      *userRefDTO         `json:"created_by"`
	Cancellation   *cancellationDTO    `json:"cancellation"`
	Revision       int                 `json:"revision"`
	Version        int                 `json:"version"`
	AllowedActions []string            `json:"allowed_actions"`
}

func (h *Handler) getInvoice(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	i, err := h.svc.GetInvoice(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	items := make([]invoiceItemDTO, 0, len(i.Items))
	for _, it := range i.Items {
		items = append(items, invoiceItemDTO{ID: it.ID, Seq: it.Seq, Title: it.Title, Subtitle: strPtr(it.Subtitle), Qty: qtyStr(it.QtyMilli), Unit: it.Unit, WeightG: it.WeightG,
			PriceUnit: it.PriceUnit, UnitPrice: money(p, it.UnitPrice), Subtotal: money(p, it.Subtotal)})
	}
	var words *string
	if p.CanSeeMoney() {
		x := i.AmountInWords
		words = &x
	}
	d := invoiceDetailDTO{invoiceDTO: toInvoiceDTO(p, i), OverpaidAmount: money(p, i.Overpaid), TermDays: i.TermDays, Items: items,
		SubtotalAmount: money(p, i.Subtotal), ExtraCosts: feesDTO(p, i.Fees), AmountInWords: words, Payments: paymentLines(p, i.Payments),
		ShipDate: datePtr(i.ShipDate), ShipAddress: strPtr(i.ShipAddress), SaleType: i.SaleType,
		SalesOrder: linkRef(p, "sales_order", i.SalesOrder), WeighNote: linkRef(p, "weigh_note", i.WeighNote), Receipt: linkRef(p, "receipt", i.Receipt),
		DeliveryNote: linkRef(p, "delivery_note", i.DeliveryNote), Shipment: linkRef(p, "shipment", i.Shipment),
		IssuedAt: stamp(i.IssuedAt), CreatedBy: userRef(i.CreatedByID, i.CreatedByName), AllowedActions: InvoiceAllowedActions(p, i)}
	if i.IsOverdue() {
		d.OverdueDays = overdueDays(i.DueDate, h.svc.today())
	}
	if i.CancelledAt != nil {
		d.Cancellation = &cancellationDTO{By: userRef(i.CancelledByID, i.CancelledByName), At: stampPtr(i.CancelledAt), Reason: strPtr(i.CancelReason)}
	}
	rev, err := h.svc.InvoiceRevision(r.Context(), p, i.ID)
	if err != nil {
		return err
	}
	d.Revision, d.Version = rev, i.Version
	d.AllowedActions = InvoiceExtraActions(p, i, d.AllowedActions)
	return httpx.JSON(w, http.StatusOK, d)
}

// --- kwitansi ---------------------------------------------------------------------------------------------------

type receiptDTO struct {
	ID         string     `json:"id"`
	Number     string     `json:"number"`
	Status     string     `json:"status"`
	PayerName  string     `json:"payer_name"`
	Date       string     `json:"date"`
	Invoice    *docRefDTO `json:"invoice"`
	Amount     *int64     `json:"amount,omitempty"`
	PrintCount int        `json:"print_count"`
}

func toReceiptDTO(p *auth.Principal, r *Receipt) receiptDTO {
	return receiptDTO{ID: r.ID, Number: r.Number, Status: r.Status, PayerName: r.PayerName, Date: dateStr(r.Date),
		Invoice: docRef(p, "invoice", r.InvoiceID, r.InvoiceNumber, r.InvoiceStatus), Amount: money(p, r.Amount), PrintCount: r.PrintCount}
}

func (h *Handler) listReceipts(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	res, err := h.svc.ListReceipts(r.Context(), p, ReceiptFilter{From: lp.lq.From, To: lp.lq.To, Status: lp.lq.Status, Q: lp.lq.Q, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]receiptDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toReceiptDTO(p, &res.Items[i]))
	}
	sum := struct {
		ReceiptCount int    `json:"receipt_count"`
		TotalAmount  *int64 `json:"total_amount,omitempty"`
		PaidAmount   *int64 `json:"paid_amount,omitempty"`
	}{res.Summary.ReceiptCount, money(p, res.Summary.TotalAmount), money(p, res.Summary.PaidAmount)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type receiptDetailDTO struct {
	receiptDTO
	AmountInWords         *string             `json:"amount_in_words,omitempty"`
	Purpose               string              `json:"purpose"`
	Payment               *docRefDTO          `json:"payment"`
	PaidAmount            *int64              `json:"paid_amount,omitempty"`
	OutstandingAmount     *int64              `json:"outstanding_amount,omitempty"`
	Payments              []invoicePaymentDTO `json:"payments"`
	SalesOrder            *docRefDTO          `json:"sales_order"`
	InvoiceTotalAmount    *int64              `json:"invoice_total_amount,omitempty"`
	InvoiceShippingAmount *int64              `json:"invoice_shipping_amount,omitempty"`
	DueDate               string              `json:"due_date"`
	Kind                  string              `json:"kind"`
	Receiver              *userRefDTO         `json:"receiver"`
	AllowedActions        []string            `json:"allowed_actions"`
}

func (h *Handler) getReceipt(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	rc, err := h.svc.GetReceipt(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	var words *string
	if p.CanSeeMoney() {
		x := Terbilang(rc.Amount)
		words = &x
	}
	outstanding := rc.InvoiceTotal - rc.InvoicePaid
	if outstanding < 0 {
		outstanding = 0
	}
	return httpx.JSON(w, http.StatusOK, receiptDetailDTO{receiptDTO: toReceiptDTO(p, rc), AmountInWords: words, Purpose: rc.Purpose,
		Payment:    docRef(p, "payment", rc.PaymentID, rc.PaymentNumber, rc.PaymentStatus),
		PaidAmount: money(p, rc.InvoicePaid), OutstandingAmount: money(p, outstanding), Payments: paymentLines(p, rc.Payments),
		SalesOrder:         docRef(p, "sales_order", rc.SalesOrderID, rc.SalesOrderNumber, rc.SalesOrderStatus),
		InvoiceTotalAmount: money(p, rc.InvoiceTotal), InvoiceShippingAmount: money(p, rc.InvoiceExtraShipping), DueDate: dateStr(rc.DueDate), Kind: rc.Kind,
		Receiver: userRef(rc.ReceiverID, rc.ReceiverName), AllowedActions: ReceiptAllowedActions(p, rc)})
}
