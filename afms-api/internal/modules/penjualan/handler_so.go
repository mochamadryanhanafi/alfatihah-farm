package penjualan

import (
	"net/http"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// --- DTO sales order ----------------------------------------------------------------------------------------

type lsRefDTO struct {
	ID      *string `json:"id,omitempty"`
	Eartag  string  `json:"eartag"`
	CanOpen bool    `json:"can_open"`
}

type soItemDTO struct {
	ID               string    `json:"id"`
	Type             string    `json:"type"`
	Title            string    `json:"title"`
	Subtitle         *string   `json:"subtitle"`
	Livestock        *lsRefDTO `json:"livestock"`
	StockID          *string   `json:"stock_id"`
	ProductID        *string   `json:"product_id"`
	CarcassID        *string   `json:"carcass_id"`
	ServiceID        *string   `json:"service_id"`
	Qty              string    `json:"qty"`
	Unit             string    `json:"unit"`
	WeightG          *int64    `json:"weight_g"`
	LastWeightG      *int64    `json:"last_weight_g"`
	WeightOverridden bool      `json:"is_weight_overridden"`
	PriceUnit        string    `json:"price_unit"`
	UnitPrice        *int64    `json:"unit_price,omitempty"`
	PriceSource      string    `json:"price_source"`
	Subtotal         *int64    `json:"subtotal_amount,omitempty"`
	ExpiresOn        *string   `json:"expires_on"`
}

func toSOItemDTO(p *auth.Principal, it *SOItem) soItemDTO {
	d := soItemDTO{ID: it.ID, Type: it.Type, Title: it.Title, Subtitle: strPtr(it.Subtitle), StockID: strPtr(it.StockID), ProductID: strPtr(it.ProductID),
		CarcassID: strPtr(it.CarcassID), ServiceID: strPtr(it.ServiceID), Qty: qtyStr(it.QtyMilli), Unit: it.Unit, WeightG: it.WeightG, LastWeightG: it.LastWeightG,
		WeightOverridden: it.WeightOverridden, PriceUnit: it.PriceUnit, UnitPrice: money(p, it.UnitPrice), PriceSource: it.PriceSource,
		Subtotal: money(p, it.Subtotal), ExpiresOn: datePtr(it.ExpiresOn)}
	if it.LivestockID != "" {
		can := canOpen(p, "livestock")
		l := &lsRefDTO{Eartag: it.Eartag, CanOpen: can}
		if can {
			id := it.LivestockID
			l.ID = &id
		}
		d.Livestock = l
	}
	return d
}

type soDTO struct {
	ID           string         `json:"id"`
	Number       string         `json:"number"`
	Status       string         `json:"status"`
	Customer     customerRefDTO `json:"customer"`
	OrderDate    string         `json:"order_date"`
	SaleType     string         `json:"sale_type"`
	TotalQty     string         `json:"total_qty"`
	QtyUnit      *string        `json:"qty_unit"`
	TotalWeightG int64          `json:"total_weight_g"`
	TotalAmount  *int64         `json:"total_amount,omitempty"`
	HasDocuments bool           `json:"has_documents"`
}

func toSODTO(p *auth.Principal, so *SalesOrder) soDTO {
	return soDTO{ID: so.ID, Number: so.Number, Status: so.Status, Customer: customerRef(p, so.CustomerID, so.CustomerName), OrderDate: dateStr(so.OrderDate),
		SaleType: so.SaleType, TotalQty: qtyStr(so.TotalQtyMilli), QtyUnit: strPtr(so.QtyUnit), TotalWeightG: so.TotalWeightG, TotalAmount: money(p, so.TotalAmount),
		HasDocuments: so.HasDocuments}
}

type flowWeighNote struct {
	docRefDTO
	HeadCount    int    `json:"head_count"`
	TotalWeightG *int64 `json:"total_weight_g"`
}
type flowInvoice struct {
	docRefDTO
	TotalAmount *int64 `json:"total_amount,omitempty"`
}
type flowReceipt struct {
	docRefDTO
	Amount *int64 `json:"amount,omitempty"`
}
type flowDated struct {
	docRefDTO
	Date *string `json:"date"`
}

type documentFlowDTO struct {
	WeighNote       *flowWeighNote `json:"weigh_note"`
	Invoice         *flowInvoice   `json:"invoice"`
	Receipt         *flowReceipt   `json:"receipt"`
	DeliveryNote    *flowDated     `json:"delivery_note"`
	Shipment        *flowDated     `json:"shipment"`
	CompletionState string         `json:"completion_state"`
}

func toFlowDTO(p *auth.Principal, f *DocFlow) documentFlowDTO {
	d := documentFlowDTO{CompletionState: f.CompletionState}
	if r := linkRef(p, "weigh_note", f.WeighNote); r != nil {
		d.WeighNote = &flowWeighNote{docRefDTO: *r}
		if r.CanOpen {
			d.WeighNote.HeadCount, d.WeighNote.TotalWeightG = f.WeighNote.HeadCount, f.WeighNote.WeightG
		}
	}
	if r := linkRef(p, "invoice", f.Invoice); r != nil {
		d.Invoice = &flowInvoice{docRefDTO: *r}
		if r.CanOpen {
			d.Invoice.TotalAmount = money(p, f.Invoice.Amount)
		}
	}
	if r := linkRef(p, "receipt", f.Receipt); r != nil {
		d.Receipt = &flowReceipt{docRefDTO: *r}
		if r.CanOpen {
			d.Receipt.Amount = money(p, f.Receipt.Amount)
		}
	}
	if r := linkRef(p, "delivery_note", f.DeliveryNote); r != nil {
		d.DeliveryNote = &flowDated{docRefDTO: *r}
		if r.CanOpen {
			d.DeliveryNote.Date = datePtr(f.DeliveryNote.Date)
		}
	}
	if r := linkRef(p, "shipment", f.Shipment); r != nil {
		d.Shipment = &flowDated{docRefDTO: *r}
		if r.CanOpen {
			d.Shipment.Date = datePtr(f.Shipment.Date)
		}
	}
	return d
}

type soDetailDTO struct {
	soDTO
	PriceBasis        string           `json:"price_basis"`
	BasePrice         *jsonNullMoney   `json:"base_price,omitempty"`
	CustomerPO        *string          `json:"customer_po"`
	Note              *string          `json:"note"`
	SalesBatchNumber  *string          `json:"sales_batch_number"`
	HasWeightOverride bool             `json:"has_weight_override"`
	Items             []soItemDTO      `json:"items"`
	SubtotalAmount    *int64           `json:"subtotal_amount,omitempty"`
	ExtraCosts        *[]feeDTO        `json:"extra_costs,omitempty"`
	SubmittedAt       *string          `json:"submitted_at"`
	CancelledAt       *string          `json:"cancelled_at"`
	DocumentFlow      documentFlowDTO  `json:"document_flow"`
	CreatedBy         *userRefDTO      `json:"created_by"`
	CreatedAt         string           `json:"created_at"`
	UpdatedAt         string           `json:"updated_at"`
	Version           int              `json:"version"`
	Cancellation      *cancellationDTO `json:"cancellation"`
	AllowedActions    []string         `json:"allowed_actions"`
}

type jsonNullMoney = jsonRaw

func toSODetailDTO(p *auth.Principal, d *SODetailResult) soDetailDTO {
	so := d.SO
	items := make([]soItemDTO, 0, len(so.Items))
	for i := range so.Items {
		items = append(items, toSOItemDTO(p, &so.Items[i]))
	}
	return soDetailDTO{soDTO: toSODTO(p, so), PriceBasis: so.PriceBasis, BasePrice: nullableMoney(p, so.BasePrice), CustomerPO: strPtr(so.CustomerPO),
		Note: strPtr(so.Note), SalesBatchNumber: strPtr(so.SalesBatchNumber), HasWeightOverride: so.HasWeightOverride, Items: items,
		SubtotalAmount: money(p, so.SubtotalAmount), ExtraCosts: feesDTO(p, so.Fees), SubmittedAt: stampPtr(so.SubmittedAt), CancelledAt: stampPtr(so.CancelledAt),
		DocumentFlow: toFlowDTO(p, d.Flow), CreatedBy: userRef(so.CreatedByID, so.CreatedByName), CreatedAt: stamp(so.CreatedAt), UpdatedAt: stamp(so.UpdatedAt),
		Version: so.Version, AllowedActions: d.Actions}
}

func (h *Handler) listSalesOrders(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	res, err := h.svc.ListSalesOrders(r.Context(), p, SOFilter{From: lp.lq.From, To: lp.lq.To, Status: lp.lq.Status, Q: lp.lq.Q, CustomerID: cust,
		SaleType: r.URL.Query().Get("sale_type"), Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]soDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toSODTO(p, &res.Items[i]))
	}
	sum := struct {
		OrderCount   int    `json:"order_count"`
		TotalWeightG int64  `json:"total_weight_g"`
		TotalAmount  *int64 `json:"total_amount,omitempty"`
	}{res.Summary.OrderCount, res.Summary.TotalWeightG, money(p, res.Summary.TotalAmount)}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

// --- request body sales order ----------------------------------------------------------------------------------

type itemReq struct {
	Type               string  `json:"type"`
	UnitPrice          *int64  `json:"unit_price"`
	LivestockID        string  `json:"livestock_id"`
	TransactionWeightG *int64  `json:"transaction_weight_g"`
	StockID            string  `json:"stock_id"`
	WeightG            *int64  `json:"weight_g"`
	ProductID          string  `json:"product_id"`
	Qty                qtyJSON `json:"qty"`
	CarcassID          string  `json:"carcass_id"`
	ServiceID          string  `json:"service_id"`
	Description        *string `json:"description"`
	Unit               *string `json:"unit"`
}

type extraCostsReq struct {
	ShippingAmount       *int64  `json:"shipping_amount"`
	ChillerAmount        *int64  `json:"chiller_amount"`
	DriverAmount         *int64  `json:"driver_amount"`
	DriverOvertimeAmount *int64  `json:"driver_overtime_amount"`
	OtherAmount          *int64  `json:"other_amount"`
	ShippingNote         *string `json:"shipping_note"`
	OtherNote            *string `json:"other_note"`
}

// soReq dipakai POST, preview, dan PATCH; field yang tidak berlaku di endpoint tertentu ditolak oleh service/handler.
type soReq struct {
	Intent     string         `json:"intent"`
	Version    *int           `json:"version"`
	CustomerID opt[string]    `json:"customer_id"`
	OrderDate  opt[string]    `json:"order_date"`
	CustomerPO opt[string]    `json:"customer_po"`
	PriceBasis opt[string]    `json:"price_basis"`
	BasePrice  opt[int64]     `json:"base_price"`
	Note       opt[string]    `json:"note"`
	Items      *[]itemReq     `json:"items"`
	ExtraCosts *extraCostsReq `json:"extra_costs"`
}

func (q soReq) input() SOInput {
	in := SOInput{Intent: q.Intent, CustomerID: q.CustomerID.Opt, OrderDate: q.OrderDate.Opt, CustomerPO: q.CustomerPO.Opt, PriceBasis: q.PriceBasis.Opt,
		BasePrice: q.BasePrice.Opt, Note: q.Note.Opt}
	if q.Items != nil {
		items := make([]ItemInput, 0, len(*q.Items))
		for _, it := range *q.Items {
			items = append(items, ItemInput{Type: it.Type, UnitPrice: it.UnitPrice, LivestockID: it.LivestockID, TransactionWeightG: it.TransactionWeightG,
				StockID: it.StockID, WeightG: it.WeightG, ProductID: it.ProductID, Qty: string(it.Qty), CarcassID: it.CarcassID, ServiceID: it.ServiceID,
				Description: it.Description, Unit: it.Unit})
		}
		in.Items = &items
	}
	if e := q.ExtraCosts; e != nil {
		in.ExtraCosts = &ExtraCostsInput{Shipping: e.ShippingAmount, Chiller: e.ChillerAmount, Driver: e.DriverAmount, DriverOvertime: e.DriverOvertimeAmount,
			Other: e.OtherAmount, ShippingNote: e.ShippingNote, OtherNote: e.OtherNote}
	}
	return in
}

func warnings(w []Warning) []httpx.Warning { return w }

func (h *Handler) createSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req soReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	d, warn, err := h.svc.CreateSalesOrder(r.Context(), p, req.input())
	if err != nil {
		return err
	}
	return httpx.JSONWithWarnings(w, http.StatusCreated, toSODetailDTO(p, d), warnings(warn))
}

func (h *Handler) updateSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req soReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	v, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	d, warn, err := h.svc.UpdateSalesOrder(r.Context(), p, r.PathValue("id"), v, req.input())
	if err != nil {
		return err
	}
	return httpx.JSONWithWarnings(w, http.StatusOK, toSODetailDTO(p, d), warnings(warn))
}

type previewItemDTO struct {
	Index            int     `json:"index"`
	Type             string  `json:"type"`
	Title            string  `json:"title"`
	Subtitle         *string `json:"subtitle"`
	WeightG          *int64  `json:"weight_g"`
	LastWeightG      *int64  `json:"last_weight_g"`
	WeightOverridden bool    `json:"is_weight_overridden"`
	Unit             string  `json:"unit"`
	PriceUnit        string  `json:"price_unit"`
	UnitPrice        *int64  `json:"unit_price,omitempty"`
	PriceSource      string  `json:"price_source"`
	Subtotal         *int64  `json:"subtotal_amount,omitempty"`
}

type previewDTO struct {
	SaleType       string           `json:"sale_type"`
	ItemCount      int              `json:"item_count"`
	TotalQty       string           `json:"total_qty"`
	QtyUnit        *string          `json:"qty_unit"`
	TotalWeightG   int64            `json:"total_weight_g"`
	Items          []previewItemDTO `json:"items"`
	SubtotalAmount *int64           `json:"subtotal_amount,omitempty"`
	ExtraCosts     *[]feeDTO        `json:"extra_costs,omitempty"`
	ExtraCostTotal *int64           `json:"extra_cost_total_amount,omitempty"`
	TotalAmount    *int64           `json:"total_amount,omitempty"`
}

func (h *Handler) previewSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req soReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	req.Intent = ""
	res, err := h.svc.PreviewSalesOrder(r.Context(), p, req.input(), r.URL.Query().Get("exclude_sales_order_id"))
	if err != nil {
		return err
	}
	so := res.SO
	items := make([]previewItemDTO, 0, len(so.Items))
	for i, it := range so.Items {
		items = append(items, previewItemDTO{Index: i, Type: it.Type, Title: it.Title, Subtitle: strPtr(it.Subtitle), WeightG: it.WeightG, LastWeightG: it.LastWeightG,
			WeightOverridden: it.WeightOverridden, Unit: it.Unit, PriceUnit: it.PriceUnit, UnitPrice: money(p, it.UnitPrice), PriceSource: it.PriceSource, Subtotal: money(p, it.Subtotal)})
	}
	dto := previewDTO{SaleType: so.SaleType, ItemCount: len(so.Items), TotalQty: qtyStr(so.TotalQtyMilli), QtyUnit: strPtr(so.QtyUnit), TotalWeightG: so.TotalWeightG,
		Items: items, SubtotalAmount: money(p, so.SubtotalAmount), ExtraCosts: feesDTO(p, so.Fees), ExtraCostTotal: money(p, so.ExtraCostAmount), TotalAmount: money(p, so.TotalAmount)}
	return httpx.JSONWithWarnings(w, http.StatusOK, dto, warnings(res.Warnings))
}

func (h *Handler) getSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	d, err := h.svc.GetSalesOrder(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	x, err := h.svc.SOExtras(r.Context(), p, d.SO.ID)
	if err != nil {
		return err
	}
	dto := toSODetailDTO(p, d)
	dto.AllowedActions = SOExtraActions(p, d.SO, x, dto.AllowedActions)
	dto.Cancellation = x.Cancel.dto()
	return httpx.JSON(w, http.StatusOK, dto)
}

// aksi status: body kosong `{}` (atau tanpa body).
func emptyBody(r *http.Request) error {
	if r.Body == nil || r.ContentLength == 0 {
		return nil
	}
	var v struct{}
	return decodeJSON(r, &v)
}

func (h *Handler) proposeSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	d, err := h.svc.ProposeSalesOrder(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSODetailDTO(p, d))
}

func (h *Handler) submitSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	d, err := h.svc.SubmitSalesOrder(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSODetailDTO(p, d))
}

func (h *Handler) completeSalesOrder(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	d, err := h.svc.CompleteSalesOrder(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toSODetailDTO(p, d))
}

// --- sumber item -----------------------------------------------------------------------------------------------

type livestockSourceDTO struct {
	LivestockID   string   `json:"livestock_id"`
	Eartag        string   `json:"eartag"`
	CategoryName  *string  `json:"category_name"`
	BreedName     *string  `json:"breed_name"`
	PenName       *string  `json:"pen_name"`
	LastWeightG   *int64   `json:"last_weight_g"`
	LastWeighedOn *string  `json:"last_weighed_on"`
	DefaultPrice  *jsonRaw `json:"default_price,omitempty"`
	PriceUnit     string   `json:"price_unit"`
}

func (h *Handler) listLivestockSources(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	penID, err := queryUUID(r, "pen_id")
	if err != nil {
		return err
	}
	q := r.URL.Query()
	res, err := h.svc.ListLivestockSources(r.Context(), p, lp.lq.Q, penID, q.Get("exclude_sales_order_id"), q.Get("price_basis"), lp.pg)
	if err != nil {
		return err
	}
	out := make([]livestockSourceDTO, 0, len(res.Items))
	for _, it := range res.Items {
		unit := it.DefaultPriceOf
		if unit == "" {
			unit = res.PriceUnit
		}
		out = append(out, livestockSourceDTO{LivestockID: it.ID, Eartag: it.Eartag, CategoryName: strPtr(it.CategoryName), BreedName: strPtr(it.BreedName),
			PenName: strPtr(it.PenName), LastWeightG: it.LastWeightG, LastWeighedOn: datePtr(it.LastWeighedOn), DefaultPrice: nullableMoney(p, it.DefaultPrice), PriceUnit: unit})
	}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
}

type productSourceDTO struct {
	StockID          string   `json:"stock_id"`
	ProductID        *string  `json:"product_id"`
	Name             string   `json:"name"`
	StockNumber      string   `json:"stock_number"`
	AvailableWeightG int64    `json:"available_weight_g"`
	ExpiresOn        *string  `json:"expires_on"`
	DefaultPrice     *jsonRaw `json:"default_price,omitempty"`
	PriceUnit        string   `json:"price_unit"`
}

type unitProductDTO struct {
	ProductID    string   `json:"product_id"`
	Name         string   `json:"name"`
	AvailableQty string   `json:"available_qty"`
	Unit         string   `json:"unit"`
	DefaultPrice *jsonRaw `json:"default_price,omitempty"`
	PriceUnit    string   `json:"price_unit"`
}

// productSourcesEnvelope: { data, unit_products, page } (unit_products di luar `data`, §5.2).
type productSourcesEnvelope struct {
	Data         []productSourceDTO `json:"data"`
	UnitProducts []unitProductDTO   `json:"unit_products"`
	Page         httpx.Page         `json:"page"`
}

func (h *Handler) listProductSources(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	res, err := h.svc.ListProductSources(r.Context(), p, lp.lq.Q, r.URL.Query().Get("group"), lp.pg)
	if err != nil {
		return err
	}
	env := productSourcesEnvelope{Data: make([]productSourceDTO, 0, len(res.Stocks)), UnitProducts: make([]unitProductDTO, 0, len(res.Units))}
	for _, st := range res.Stocks {
		avail := st.PhysicalWeightG - res.Reserved[st.StockID]
		if avail <= 0 {
			continue
		}
		env.Data = append(env.Data, productSourceDTO{StockID: st.StockID, ProductID: strPtr(st.ProductID), Name: st.Name, StockNumber: st.StockNumber,
			AvailableWeightG: avail, ExpiresOn: datePtr(st.ExpiresOn), DefaultPrice: nullableMoney(p, st.DefaultPrice), PriceUnit: "kg"})
	}
	for _, u := range res.Units {
		avail := u.PhysicalQty*1000 - res.UnitRes[u.ProductID]
		if avail <= 0 {
			continue
		}
		env.UnitProducts = append(env.UnitProducts, unitProductDTO{ProductID: u.ProductID, Name: u.Name, AvailableQty: qtyStr(avail), Unit: u.Unit,
			DefaultPrice: nullableMoney(p, u.DefaultPrice), PriceUnit: u.Unit})
	}
	env.Page = lp.page(res.Total, res.HasMore)
	return writeEnvelope(w, http.StatusOK, env)
}

type carcassSourceDTO struct {
	CarcassID     string   `json:"carcass_id"`
	Number        string   `json:"number"`
	Status        string   `json:"status"`
	Eartag        *string  `json:"eartag"`
	WeightG       int64    `json:"weight_g"`
	SlaughteredOn *string  `json:"slaughtered_on"`
	DefaultPrice  *jsonRaw `json:"default_price,omitempty"`
	PriceUnit     string   `json:"price_unit"`
}

func (h *Handler) listCarcassSources(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	res, err := h.svc.ListCarcassSources(r.Context(), p, lp.lq.Q, q.Get("status"), q.Get("exclude_sales_order_id"), lp.pg)
	if err != nil {
		return err
	}
	out := make([]carcassSourceDTO, 0, len(res.Items))
	for _, c := range res.Items {
		out = append(out, carcassSourceDTO{CarcassID: c.ID, Number: c.Number, Status: c.Status, Eartag: strPtr(c.Eartag), WeightG: c.WeightG,
			SlaughteredOn: datePtr(c.SlaughteredOn), DefaultPrice: nullableMoney(p, c.DefaultPrice), PriceUnit: "kg"})
	}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
}
