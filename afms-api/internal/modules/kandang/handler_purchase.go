package kandang

import (
	"net/http"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
)

func badRequestLastPrice() error {
	return apperr.BadRequest("Harga terakhir mengikuti pembelian terbaru.")
}

func versionRequired() error {
	return apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
		apperr.Field{Field: "version", Code: apperr.FieldRequired, Message: "Field version wajib diisi."})
}

type purchaseLineDTO struct {
	ID          string     `json:"id"`
	Item        itemRefDTO `json:"item"`
	Qty         string     `json:"qty"`
	Unit        string     `json:"unit"`
	PackageQty  *string    `json:"package_qty"`
	PackageUnit *string    `json:"package_unit"`
	UnitPrice   int64      `json:"unit_price"`
	LineAmount  int64      `json:"line_amount"`
}

type costDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Amount int64  `json:"amount"`
}

// Seluruh sumber daya pembelian hanya untuk pemegang master.view (izin rute), jadi field uang selalu dikirim.
type purchaseDTO struct {
	ID             string            `json:"id"`
	DeliveryDate   string            `json:"delivery_date"`
	InvoiceNo      *string           `json:"invoice_no"`
	Supplier       *supplierDTO      `json:"supplier"`
	Pen            *penRefDTO        `json:"pen"`
	PaymentStatus  string            `json:"payment_status"`
	PaidDate       *string           `json:"paid_date"`
	PIC            userRefDTO        `json:"pic"`
	Notes          *string           `json:"notes"`
	Items          []purchaseLineDTO `json:"items"`
	TotalAmount    int64             `json:"total_amount"`
	Cost           *costDTO          `json:"cost"`
	AllowedActions []string          `json:"allowed_actions"`
}

func (h *Handler) toPurchaseDTO(r *http.Request, v PurchaseView) purchaseDTO {
	d := purchaseDTO{ID: v.ID, DeliveryDate: dateStr(v.DeliveryDate), InvoiceNo: strPtr(v.InvoiceNo), Pen: penRefPtr(v.Pen),
		PaymentStatus: v.PaymentStatus, PaidDate: datePtr(v.PaidDate), PIC: userRef(v.PIC), Notes: strPtr(v.Notes), TotalAmount: v.Total,
		Items: make([]purchaseLineDTO, 0, len(v.Items)), AllowedActions: PurchaseActions(principal(r), &v)}
	if v.Supplier != nil {
		d.Supplier = &supplierDTO{ID: v.Supplier.ID, Name: v.Supplier.Name}
	}
	if v.Cost != nil {
		d.Cost = &costDTO{ID: v.Cost.ID, Number: v.Cost.Number, Amount: v.Cost.Amount}
	}
	for _, l := range v.Items {
		d.Items = append(d.Items, purchaseLineDTO{ID: l.ID, Item: itemRef(l.Item), Qty: qtyStr(l.Qty), Unit: l.Item.Unit,
			PackageQty: qtyPtrStr(l.PackageQty), PackageUnit: strPtr(l.PackageUnit), UnitPrice: l.UnitPrice, LineAmount: l.LineAmount})
	}
	return d
}

// ListPurchases — GET /v1/stock-purchases
func (h *Handler) ListPurchases(w http.ResponseWriter, r *http.Request) error {
	lp, err := h.parseParams(r, "this_month", 0)
	if err != nil {
		return err
	}
	items, sum, page, err := h.svc.ListPurchases(r.Context(), principal(r), lp)
	if err != nil {
		return err
	}
	out := make([]purchaseDTO, 0, len(items))
	for _, v := range items {
		out = append(out, h.toPurchaseDTO(r, v))
	}
	return listResp(w, out, page, map[string]any{"total_amount": sum.Total, "purchase_count": sum.Count,
		"active_supplier_count": sum.ActiveSuppliers, "unpaid_amount": sum.Unpaid, "paid_amount": sum.Paid})
}

type purchaseLineRequest struct {
	ItemID    string `json:"item_id"`
	Qty       string `json:"qty"`
	InputUnit string `json:"input_unit"`
	UnitPrice *int64 `json:"unit_price"`
}

type purchaseRequest struct {
	DeliveryDate  string                `json:"delivery_date"`
	InvoiceNo     string                `json:"invoice_no"`
	SupplierID    string                `json:"supplier_id"`
	PenID         string                `json:"pen_id"`
	PaymentStatus string                `json:"payment_status"`
	PaidDate      string                `json:"paid_date"`
	PicID         string                `json:"pic_id"`
	Notes         string                `json:"notes"`
	Items         []purchaseLineRequest `json:"items"`
}

// CreatePurchase — POST /v1/stock-purchases (🔁)
func (h *Handler) CreatePurchase(w http.ResponseWriter, r *http.Request) error {
	var req purchaseRequest
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := PurchaseInput{DeliveryDate: req.DeliveryDate, InvoiceNo: req.InvoiceNo, SupplierID: req.SupplierID, PenID: req.PenID,
		PaymentStatus: req.PaymentStatus, PaidDate: req.PaidDate, PicID: req.PicID, Notes: req.Notes}
	for _, l := range req.Items {
		in.Items = append(in.Items, PurchaseLineInput(l))
	}
	v, err := h.svc.CreatePurchase(r.Context(), principal(r), in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, h.toPurchaseDTO(r, *v))
}

// MarkPurchasePaid — POST /v1/stock-purchases/{id}/mark-paid (🔁). Body boleh kosong atau {"paid_date": …}.
func (h *Handler) MarkPurchasePaid(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		PaidDate string `json:"paid_date"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	v, err := h.svc.MarkPurchasePaid(r.Context(), principal(r), r.PathValue("id"), req.PaidDate)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, h.toPurchaseDTO(r, *v))
}

// DeletePurchase — POST /v1/stock-purchases/{id}/delete (🔁) → 204.
func (h *Handler) DeletePurchase(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeOptional(r, &req); err != nil {
		return err
	}
	if err := h.svc.DeletePurchase(r.Context(), principal(r), r.PathValue("id"), req.Reason); err != nil {
		return err
	}
	return httpx.NoContent(w)
}
