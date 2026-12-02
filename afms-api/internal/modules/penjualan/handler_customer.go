package penjualan

import (
	"encoding/json"
	"net/http"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

type customerDTO struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	Company          *string `json:"company"`
	Phone            *string `json:"phone"`
	WhatsApp         *string `json:"whatsapp"`
	IsActive         bool    `json:"is_active"`
	ReceivableAmount *int64  `json:"receivable_amount,omitempty"`
}

func toCustomerDTO(p *auth.Principal, c *Customer) customerDTO {
	return customerDTO{ID: c.ID, Name: c.Name, Type: c.Type, Company: strPtr(c.Company), Phone: strPtr(c.Phone), WhatsApp: strPtr(c.WhatsApp),
		IsActive: c.IsActive, ReceivableAmount: money(p, c.ReceivableAmount)}
}

type customerDetailDTO struct {
	customerDTO
	Email               *string          `json:"email"`
	TaxID               *string          `json:"tax_id"`
	Address             *string          `json:"address"`
	Note                *string          `json:"note"`
	TotalPurchaseAmount *int64           `json:"total_purchase_amount,omitempty"`
	IssuedInvoiceCount  int              `json:"issued_invoice_count"`
	TotalPaidAmount     *int64           `json:"total_paid_amount,omitempty"`
	OverdueAmount       *int64           `json:"overdue_amount,omitempty"`
	AverageOrderAmount  *json.RawMessage `json:"average_order_amount,omitempty"`
	LastPurchaseDate    *string          `json:"last_purchase_date"`
	Version             int              `json:"version"`
	AllowedActions      []string         `json:"allowed_actions"`
}

func toCustomerDetail(p *auth.Principal, d *CustomerDetailResult) customerDetailDTO {
	c := d.Customer
	c.ReceivableAmount = d.Stats.ReceivableAmount
	return customerDetailDTO{
		customerDTO: toCustomerDTO(p, &c), Email: strPtr(c.Email), TaxID: strPtr(c.TaxID), Address: strPtr(c.Address), Note: strPtr(c.Note),
		TotalPurchaseAmount: money(p, d.Stats.TotalPurchaseAmount), IssuedInvoiceCount: d.Stats.IssuedInvoiceCount,
		TotalPaidAmount: money(p, d.Stats.TotalPaidAmount), OverdueAmount: money(p, d.Stats.OverdueAmount),
		AverageOrderAmount: nullableMoney(p, d.Stats.AverageOrderAmount), LastPurchaseDate: datePtr(d.Stats.LastPurchaseDate),
		Version: c.Version, AllowedActions: CustomerAllowedActions(p, &c),
	}
}

func (h *Handler) listCustomers(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	active, err := queryBool(r, "is_active")
	if err != nil {
		return err
	}
	f := CustomerFilter{Q: lp.lq.Q, Types: queryList(r, "type"), IsActive: active, Page: lp.pg}
	switch lp.lq.Sort {
	case "", "name":
	case "-receivable_amount":
		f.SortRec = true
	default:
		return apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	res, err := h.svc.ListCustomers(r.Context(), p, f)
	if err != nil {
		return err
	}
	out := make([]customerDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toCustomerDTO(p, &res.Items[i]))
	}
	sum := struct {
		CustomerCount    int    `json:"customer_count"`
		ReceivableAmount *int64 `json:"receivable_amount,omitempty"`
	}{res.Summary.CustomerCount, money(p, res.Summary.ReceivableAmount)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type customerReq struct {
	Version  *int        `json:"version"`
	Name     opt[string] `json:"name"`
	Type     opt[string] `json:"type"`
	Company  opt[string] `json:"company"`
	Phone    opt[string] `json:"phone"`
	WhatsApp opt[string] `json:"whatsapp"`
	Email    opt[string] `json:"email"`
	TaxID    opt[string] `json:"tax_id"`
	IsActive opt[bool]   `json:"is_active"`
	Address  opt[string] `json:"address"`
	Note     opt[string] `json:"note"`
}

func (q customerReq) input() CustomerInput {
	return CustomerInput{Name: q.Name.Opt, Type: q.Type.Opt, Company: q.Company.Opt, Phone: q.Phone.Opt, WhatsApp: q.WhatsApp.Opt,
		Email: q.Email.Opt, TaxID: q.TaxID.Opt, Address: q.Address.Opt, Note: q.Note.Opt, IsActiveBool: q.IsActive.Opt}
}

func (h *Handler) createCustomer(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req customerReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	d, err := h.svc.CreateCustomer(r.Context(), p, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toCustomerDetail(p, d))
}

func (h *Handler) getCustomer(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	d, err := h.svc.GetCustomer(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	dto := toCustomerDetail(p, d)
	if p.Can(PermCustomerManage) {
		if ok, err := h.svc.CustomerCanDelete(r.Context(), d.Customer.ID); err != nil {
			return err
		} else if ok {
			dto.AllowedActions = append(dto.AllowedActions, "delete")
		}
	}
	return httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) updateCustomer(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req customerReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	v, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	d, err := h.svc.UpdateCustomer(r.Context(), p, r.PathValue("id"), v, req.input())
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toCustomerDetail(p, d))
}

// historyRowDTO: bentuk baris tiap tab riwayat (field tidak relevan dihilangkan lewat omitempty/pointer).
type historyInvoiceDTO struct {
	ID                *string `json:"id,omitempty"`
	Number            string  `json:"number"`
	Status            string  `json:"status"`
	InvoiceDate       string  `json:"invoice_date"`
	DueDate           string  `json:"due_date"`
	TotalAmount       *int64  `json:"total_amount,omitempty"`
	OutstandingAmount *int64  `json:"outstanding_amount,omitempty"`
	CanOpen           bool    `json:"can_open"`
}

type historySODTO struct {
	ID           *string `json:"id,omitempty"`
	Number       string  `json:"number"`
	Status       string  `json:"status"`
	OrderDate    string  `json:"order_date"`
	TotalQty     string  `json:"total_qty"`
	QtyUnit      *string `json:"qty_unit"`
	TotalWeightG int64   `json:"total_weight_g"`
	TotalAmount  *int64  `json:"total_amount,omitempty"`
	CanOpen      bool    `json:"can_open"`
}

type historyPaymentDTO struct {
	ID            *string `json:"id,omitempty"`
	Number        string  `json:"number"`
	PaymentDate   string  `json:"payment_date"`
	Method        string  `json:"method"`
	InvoiceNumber string  `json:"invoice_number"`
	ReceiptNumber *string `json:"receipt_number"`
	Amount        *int64  `json:"amount,omitempty"`
	CanOpen       bool    `json:"can_open"`
}

type historyShipmentDTO struct {
	ID                 *string `json:"id,omitempty"`
	Number             *string `json:"number"`
	DeliveryNoteNumber string  `json:"delivery_note_number"`
	Status             string  `json:"status"`
	Date               string  `json:"date"`
	DestinationCity    *string `json:"destination_city"`
	ShippedQty         string  `json:"shipped_qty"`
	ShippedWeightG     int64   `json:"shipped_weight_g"`
	WeightDiffG        *int64  `json:"weight_diff_g"`
	CanOpen            bool    `json:"can_open"`
}

func (h *Handler) customerHistory(kind string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		p := auth.From(r.Context())
		lp, err := parseList(r)
		if err != nil {
			return err
		}
		res, err := h.svc.CustomerHistory(r.Context(), p, r.PathValue("id"), kind, lp.pg)
		if err != nil {
			return err
		}
		openID := func(can bool, id string) *string {
			if can {
				return &id
			}
			return nil
		}
		var out any
		switch kind {
		case "invoices":
			can := canOpen(p, "invoice")
			rows := make([]historyInvoiceDTO, 0, len(res.Items))
			for _, x := range res.Items {
				rows = append(rows, historyInvoiceDTO{ID: openID(can, x.ID), Number: x.Number, Status: x.Status, InvoiceDate: dateStr(x.Date), DueDate: dateStr(*x.DueDate),
					TotalAmount: money(p, x.TotalAmount), OutstandingAmount: money(p, x.OutstandingAmount), CanOpen: can})
			}
			out = rows
		case "sales-orders":
			can := canOpen(p, "sales_order")
			rows := make([]historySODTO, 0, len(res.Items))
			for _, x := range res.Items {
				rows = append(rows, historySODTO{ID: openID(can, x.ID), Number: x.Number, Status: x.Status, OrderDate: dateStr(x.Date), TotalQty: qtyStr(x.TotalQtyMilli),
					QtyUnit: strPtr(x.QtyUnit), TotalWeightG: x.TotalWeightG, TotalAmount: money(p, x.TotalAmount), CanOpen: can})
			}
			out = rows
		case "payments":
			can := canOpen(p, "payment")
			rows := make([]historyPaymentDTO, 0, len(res.Items))
			for _, x := range res.Items {
				rows = append(rows, historyPaymentDTO{ID: openID(can, x.ID), Number: x.Number, PaymentDate: dateStr(x.Date), Method: x.Method, InvoiceNumber: x.InvoiceNumber,
					ReceiptNumber: strPtr(x.ReceiptNumber), Amount: money(p, x.Amount), CanOpen: can})
			}
			out = rows
		default:
			can := canOpen(p, "shipment")
			rows := make([]historyShipmentDTO, 0, len(res.Items))
			for _, x := range res.Items {
				rows = append(rows, historyShipmentDTO{ID: openID(can, x.ID), Number: strPtr(x.Number), DeliveryNoteNumber: x.DeliveryNoteNumber, Status: x.Status, Date: dateStr(x.Date),
					DestinationCity: strPtr(x.DestinationCity), ShippedQty: qtyStr(x.ShippedQtyMilli), ShippedWeightG: x.ShippedWeightG, WeightDiffG: x.WeightDiffG, CanOpen: can})
			}
			out = rows
		}
		return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
	}
}

var _ = strings.TrimSpace
