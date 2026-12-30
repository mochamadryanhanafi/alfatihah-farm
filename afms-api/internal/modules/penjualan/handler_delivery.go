package penjualan

import (
	"encoding/json"
	"net/http"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
)

// --- surat jalan ----------------------------------------------------------------------------------------------

type dnDTO struct {
	ID              string         `json:"id"`
	Number          string         `json:"number"`
	Status          string         `json:"status"`
	Type            string         `json:"type"`
	Customer        customerRefDTO `json:"customer"`
	Date            string         `json:"date"`
	Destination     string         `json:"destination"`
	DestinationCity *string        `json:"destination_city"`
	DriverName      *string        `json:"driver_name"`
	Vehicle         *string        `json:"vehicle"`
	PlateNumber     *string        `json:"plate_number"`
	ShipmentStatus  *string        `json:"shipment_status"`
	LineCount       int            `json:"line_count"`
	TotalQty        string         `json:"total_qty"`
	TotalWeightG    int64          `json:"total_weight_g"`
}

func toDNDTO(p *auth.Principal, d *DeliveryNote) dnDTO {
	out := dnDTO{ID: d.ID, Number: d.Number, Status: d.Status, Type: d.Type, Customer: customerRef(p, d.CustomerID, d.CustomerName), Date: dateStr(d.Date),
		Destination: d.Destination, DestinationCity: strPtr(d.DestinationCity), DriverName: strPtr(d.DriverName), Vehicle: strPtr(d.Vehicle), PlateNumber: strPtr(d.PlateNumber),
		LineCount: d.LineCount, TotalQty: qtyStr(d.TotalQtyMilli), TotalWeightG: d.TotalWeightG}
	if d.Status != DNVoid {
		out.ShipmentStatus = strPtr(d.ShipmentStatus)
	}
	return out
}

func (h *Handler) listDeliveryNotes(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	res, err := h.svc.ListDeliveryNotes(r.Context(), p, DNFilter{From: lp.lq.From, To: lp.lq.To, Type: r.URL.Query().Get("type"), Status: lp.lq.Status, Q: lp.lq.Q,
		CustomerID: cust, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]dnDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toDNDTO(p, &res.Items[i]))
	}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), nil)
}

type dnItemDTO struct {
	ID            string  `json:"id"`
	Seq           int     `json:"seq"`
	SourceType    string  `json:"source_type"`
	Title         string  `json:"title"`
	Subtitle      *string `json:"subtitle"`
	Qty           string  `json:"qty"`
	Unit          string  `json:"unit"`
	WeightG       int64   `json:"weight_g"`
	Note          *string `json:"note"`
	InvoiceItemID *string `json:"invoice_item_id"`
}

type dnShipmentDTO struct {
	docRefDTO
	DepartedAt *string `json:"departed_at"`
	ReceivedAt *string `json:"received_at"`
}

type dnDetailDTO struct {
	dnDTO
	Shipment        *dnShipmentDTO `json:"shipment"`
	Items           []dnItemDTO    `json:"items"`
	Purpose         *string        `json:"purpose"`
	OriginUnit      *string        `json:"origin_unit"`
	DestinationUnit *string        `json:"destination_unit"`
	Invoice         *docRefDTO     `json:"invoice"`
	SalesOrder      *docRefDTO     `json:"sales_order"`
	CreatedBy       *userRefDTO    `json:"created_by"`
	Note            *string        `json:"note"`
	VoidReason      *string        `json:"void_reason"`
	Void            *voidDTO       `json:"void"`
	Version         int            `json:"version"`
	AllowedActions  []string       `json:"allowed_actions"`
}

func toDNDetail(p *auth.Principal, d *DeliveryNote) dnDetailDTO {
	items := make([]dnItemDTO, 0, len(d.Items))
	for _, it := range d.Items {
		items = append(items, dnItemDTO{ID: it.ID, Seq: it.Seq, SourceType: it.SourceType, Title: it.Title, Subtitle: strPtr(it.Subtitle), Qty: qtyStr(it.QtyMilli),
			Unit: it.Unit, WeightG: it.WeightG, Note: strPtr(it.Note), InvoiceItemID: strPtr(it.InvoiceItemID)})
	}
	out := dnDetailDTO{dnDTO: toDNDTO(p, d), Items: items, Purpose: strPtr(d.Purpose), OriginUnit: strPtr(d.OriginUnit), DestinationUnit: strPtr(d.DestinationUnit),
		Invoice: docRef(p, "invoice", d.InvoiceID, d.InvoiceNumber, d.InvoiceStatus), SalesOrder: docRef(p, "sales_order", d.SalesOrderID, d.SalesOrderNumber, d.SalesOrderStatus),
		CreatedBy: userRef(d.CreatedByID, d.CreatedByName), Note: strPtr(d.Note), VoidReason: strPtr(d.VoidReason), Version: d.Version, AllowedActions: DNAllowedActions(p, d)}
	if d.Status != DNVoid && d.ShipmentID != "" {
		num := d.ShipmentNumber
		ref := docRef(p, "shipment", d.ShipmentID, num, d.ShipmentStatus)
		out.Shipment = &dnShipmentDTO{docRefDTO: *ref, DepartedAt: stampPtr(d.DepartedAt), ReceivedAt: stampPtr(d.ReceivedAt)}
	}
	return out
}

// dnShipmentJSON: number pengiriman boleh null sebelum berangkat.
func (d dnShipmentDTO) MarshalJSON() ([]byte, error) {
	type alias struct {
		ID         *string `json:"id,omitempty"`
		Number     *string `json:"number"`
		Status     *string `json:"status,omitempty"`
		CanOpen    bool    `json:"can_open"`
		DepartedAt *string `json:"departed_at"`
		ReceivedAt *string `json:"received_at"`
	}
	return json.Marshal(alias{ID: d.ID, Number: strPtr(d.Number), Status: d.Status, CanOpen: d.CanOpen, DepartedAt: d.DepartedAt, ReceivedAt: d.ReceivedAt})
}

func (h *Handler) getDeliveryNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	d, err := h.svc.GetDeliveryNote(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	dto := toDNDetail(p, d)
	dto.AllowedActions = DNExtraActions(p, d, dto.AllowedActions)
	if d.Status == DNVoid {
		c, err := h.svc.DNVoidFacts(r.Context(), p, d.ID)
		if err != nil {
			return err
		}
		if c.At != nil {
			dto.Void = &voidDTO{Reason: strPtr(c.Reason), At: stampPtr(c.At), By: userRef(c.ByID, c.ByName)}
		}
	}
	return httpx.JSON(w, http.StatusOK, dto)
}

type prefillItemDTO struct {
	InvoiceItemID string  `json:"invoice_item_id"`
	SourceType    string  `json:"source_type"`
	Title         string  `json:"title"`
	Subtitle      *string `json:"subtitle"`
	Qty           string  `json:"qty"`
	Unit          string  `json:"unit"`
	WeightG       int64   `json:"weight_g"`
}

func (h *Handler) prefillDeliveryNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	invID, err := queryUUID(r, "invoice_id")
	if err != nil {
		return err
	}
	dnID, err := queryUUID(r, "delivery_note_id")
	if err != nil {
		return err
	}
	pf, err := h.svc.PrefillDeliveryNote(r.Context(), p, invID, dnID)
	if err != nil {
		return err
	}
	items := make([]prefillItemDTO, 0, len(pf.Items))
	for _, it := range pf.Items {
		items = append(items, prefillItemDTO{InvoiceItemID: it.InvoiceItemID, SourceType: it.SourceType, Title: it.Title, Subtitle: strPtr(it.Subtitle),
			Qty: qtyStr(it.QtyMilli), Unit: it.Unit, WeightG: it.WeightG})
	}
	return httpx.JSON(w, http.StatusOK, struct {
		Invoice         *docRefDTO       `json:"invoice"`
		Type            string           `json:"type"`
		Customer        customerRefDTO   `json:"customer"`
		Destination     *string          `json:"destination"`
		Purpose         string           `json:"purpose"`
		OriginUnit      *string          `json:"origin_unit"`
		DestinationUnit *string          `json:"destination_unit"`
		Items           []prefillItemDTO `json:"items"`
	}{docRef(p, "invoice", pf.InvoiceID, pf.InvoiceNumber, pf.InvoiceStatus), pf.Type, customerRef(p, pf.CustomerID, pf.CustomerName), strPtr(pf.Destination),
		pf.Purpose, strPtr(pf.OriginUnit), nil, items})
}

type dnItemReq struct {
	InvoiceItemID *string `json:"invoice_item_id"`
	WeightG       *int64  `json:"weight_g"`
	Qty           qtyJSON `json:"qty"`
	Note          *string `json:"note"`
}

type dnReq struct {
	InvoiceID       *string     `json:"invoice_id"`
	Date            *string     `json:"date"`
	Type            string      `json:"type"`
	CustomerID      string      `json:"customer_id"`
	Destination     string      `json:"destination"`
	Purpose         *string     `json:"purpose"`
	OriginUnit      *string     `json:"origin_unit"`
	DestinationUnit *string     `json:"destination_unit"`
	Vehicle         *string     `json:"vehicle"`
	PlateNumber     *string     `json:"plate_number"`
	DriverName      *string     `json:"driver_name"`
	Note            *string     `json:"note"`
	Items           []dnItemReq `json:"items"`
}

func (h *Handler) createDeliveryNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req dnReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	in := DNInput{InvoiceID: req.InvoiceID, Date: req.Date, Type: req.Type, CustomerID: req.CustomerID, Destination: req.Destination, Purpose: req.Purpose,
		OriginUnit: req.OriginUnit, DestinationUnit: req.DestinationUnit, Vehicle: req.Vehicle, PlateNumber: req.PlateNumber, DriverName: req.DriverName, Note: req.Note}
	in.Items = dnItemInputs(req.Items)
	d, err := h.svc.CreateDeliveryNote(r.Context(), p, in)
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusCreated, toDNDetail(p, d))
}

func dnItemInputs(req []dnItemReq) []DNItemInput {
	out := make([]DNItemInput, 0, len(req))
	for _, it := range req {
		out = append(out, DNItemInput{InvoiceItemID: it.InvoiceItemID, WeightG: it.WeightG, Qty: string(it.Qty), Note: it.Note})
	}
	return out
}

type dnPatchReq struct {
	Version         *int         `json:"version"`
	Date            opt[string]  `json:"date"`
	Type            opt[string]  `json:"type"`
	CustomerID      opt[string]  `json:"customer_id"`
	Destination     opt[string]  `json:"destination"`
	Purpose         opt[string]  `json:"purpose"`
	OriginUnit      opt[string]  `json:"origin_unit"`
	DestinationUnit opt[string]  `json:"destination_unit"`
	Vehicle         opt[string]  `json:"vehicle"`
	PlateNumber     opt[string]  `json:"plate_number"`
	DriverName      opt[string]  `json:"driver_name"`
	Note            opt[string]  `json:"note"`
	Items           *[]dnItemReq `json:"items"`
}

func (h *Handler) updateDeliveryNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req dnPatchReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	v, err := requireVersion(req.Version)
	if err != nil {
		return err
	}
	in := DNPatch{Date: req.Date.Opt, Type: req.Type.Opt, CustomerID: req.CustomerID.Opt, Destination: req.Destination.Opt, Purpose: req.Purpose.Opt,
		OriginUnit: req.OriginUnit.Opt, DestinationUnit: req.DestinationUnit.Opt, Vehicle: req.Vehicle.Opt, PlateNumber: req.PlateNumber.Opt,
		DriverName: req.DriverName.Opt, Note: req.Note.Opt}
	if req.Items != nil {
		items := dnItemInputs(*req.Items)
		in.Items = &items
	}
	d, err := h.svc.UpdateDeliveryNote(r.Context(), p, r.PathValue("id"), v, in)
	if err != nil {
		return err
	}
	dto := toDNDetail(p, d)
	dto.AllowedActions = DNExtraActions(p, d, dto.AllowedActions)
	return httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) departDeliveryNote(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	d, err := h.svc.DepartDeliveryNote(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toDNDetail(p, d))
}

// --- pengiriman (tanpa field uang) ---------------------------------------------------------------------------------

type shipmentDTO struct {
	ID              string     `json:"id"`
	Number          *string    `json:"number"`
	Status          string     `json:"status"`
	DeliveryNote    *docRefDTO `json:"delivery_note"`
	Type            string     `json:"type"`
	CustomerName    string     `json:"customer_name"`
	Date            string     `json:"date"`
	Destination     string     `json:"destination"`
	DestinationCity *string    `json:"destination_city"`
	DriverName      *string    `json:"driver_name"`
	Vehicle         *string    `json:"vehicle"`
	PlateNumber     *string    `json:"plate_number"`
	ShippedQty      string     `json:"shipped_qty"`
	ShippedWeightG  int64      `json:"shipped_weight_g"`
	ReceivedQty     *string    `json:"received_qty"`
	ReceivedWeightG *int64     `json:"received_weight_g"`
	QtyDiff         *string    `json:"qty_diff"`
	WeightDiffG     *int64     `json:"weight_diff_g"`
	HasVariance     bool       `json:"has_variance"`
	AllowedActions  []string   `json:"allowed_actions"`
}

func toShipmentDTO(p *auth.Principal, sh *Shipment, detail bool) shipmentDTO {
	return shipmentDTO{ID: sh.ID, Number: strPtr(sh.Number), Status: sh.Status, DeliveryNote: docRef(p, "delivery_note", sh.DeliveryNoteID, sh.DeliveryNoteNumber, sh.DeliveryNoteStatus),
		Type: sh.Type, CustomerName: sh.CustomerName, Date: dateStr(sh.Date), Destination: sh.Destination, DestinationCity: strPtr(sh.DestinationCity),
		DriverName: strPtr(sh.DriverName), Vehicle: strPtr(sh.Vehicle), PlateNumber: strPtr(sh.PlateNumber), ShippedQty: qtyStr(sh.ShippedQtyMilli), ShippedWeightG: sh.ShippedWeightG,
		ReceivedQty: qtyPtr(sh.ReceivedQtyMilli), ReceivedWeightG: sh.ReceivedWeightG, QtyDiff: qtyPtr(sh.QtyDiffMilli), WeightDiffG: sh.WeightDiffG,
		HasVariance: sh.HasVariance, AllowedActions: ShipmentAllowedActions(p, sh, detail)}
}

func (h *Handler) listShipments(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	lp, err := parseList(r)
	if err != nil {
		return err
	}
	cust, err := queryUUID(r, "customer_id")
	if err != nil {
		return err
	}
	res, err := h.svc.ListShipments(r.Context(), p, ShipmentFilter{From: lp.lq.From, To: lp.lq.To, Status: lp.lq.Status, Q: lp.lq.Q, CustomerID: cust, Page: lp.pg})
	if err != nil {
		return err
	}
	out := make([]shipmentDTO, 0, len(res.Items))
	for i := range res.Items {
		out = append(out, toShipmentDTO(p, &res.Items[i], false))
	}
	sum := struct {
		NotDeparted int `json:"not_departed_count"`
		InTransit   int `json:"in_transit_count"`
		Received    int `json:"received_count"`
	}{res.Summary.NotDeparted, res.Summary.InTransit, res.Summary.Received}
	return httpx.List(w, out, lp.page(res.Total, res.HasMore), sum)
}

type shipmentItemDTO struct {
	ID              string  `json:"id"`
	Seq             int     `json:"seq"`
	Title           string  `json:"title"`
	Subtitle        *string `json:"subtitle"`
	Unit            string  `json:"unit"`
	ShippedQty      string  `json:"shipped_qty"`
	ShippedWeightG  int64   `json:"shipped_weight_g"`
	ReceivedQty     *string `json:"received_qty"`
	ReceivedWeightG *int64  `json:"received_weight_g"`
	IsDifferent     bool    `json:"is_different"`
}

type varianceDTO struct {
	Number      string `json:"number"`
	QtyDiff     string `json:"qty_diff"`
	WeightDiffG int64  `json:"weight_diff_g"`
}

type shipmentDetailDTO struct {
	shipmentDTO
	Variance      *varianceDTO      `json:"variance"`
	Items         []shipmentItemDTO `json:"items"`
	Invoice       *docRefDTO        `json:"invoice"`
	SalesOrder    *docRefDTO        `json:"sales_order"`
	DepartedAt    *string           `json:"departed_at"`
	ReceivedAt    *string           `json:"received_at"`
	RecipientName *string           `json:"recipient_name"`
	Cancellation  *cancellationDTO  `json:"cancellation"`
	ReceiveNote   *string           `json:"receive_note"`
	CreatedBy     *userRefDTO       `json:"created_by"`
	Note          *string           `json:"note"`
}

func toShipmentDetail(p *auth.Principal, sh *Shipment) shipmentDetailDTO {
	items := make([]shipmentItemDTO, 0, len(sh.Items))
	for _, it := range sh.Items {
		diff := it.ReceivedQtyMilli != nil && it.ReceivedWeightG != nil && (*it.ReceivedQtyMilli != it.ShippedQtyMilli || *it.ReceivedWeightG != it.ShippedWeightG)
		items = append(items, shipmentItemDTO{ID: it.ID, Seq: it.Seq, Title: it.Title, Subtitle: strPtr(it.Subtitle), Unit: it.Unit, ShippedQty: qtyStr(it.ShippedQtyMilli),
			ShippedWeightG: it.ShippedWeightG, ReceivedQty: qtyPtr(it.ReceivedQtyMilli), ReceivedWeightG: it.ReceivedWeightG, IsDifferent: diff && sh.ReceiveMode == "per_item"})
	}
	d := shipmentDetailDTO{shipmentDTO: toShipmentDTO(p, sh, true), Items: items, Invoice: docRef(p, "invoice", sh.InvoiceID, sh.InvoiceNumber, sh.InvoiceStatus),
		SalesOrder: docRef(p, "sales_order", sh.SalesOrderID, sh.SalesOrderNumber, sh.SalesOrderStatus), DepartedAt: stampPtr(sh.DepartedAt), ReceivedAt: stampPtr(sh.ReceivedAt),
		RecipientName: strPtr(sh.RecipientName), ReceiveNote: strPtr(sh.ReceiveNote), CreatedBy: userRef(sh.CreatedByID, sh.CreatedByName), Note: strPtr(sh.Note)}
	if sh.HasVariance && sh.QtyDiffMilli != nil && sh.WeightDiffG != nil {
		d.Variance = &varianceDTO{Number: sh.VarianceNumber, QtyDiff: qtyStr(*sh.QtyDiffMilli), WeightDiffG: *sh.WeightDiffG}
	}
	return d
}

func (h *Handler) getShipment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	sh, err := h.svc.GetShipment(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	dto := toShipmentDetail(p, sh)
	dto.AllowedActions = ShipmentExtraActions(p, sh, dto.AllowedActions)
	if sh.Status == ShCancelled {
		c, err := h.svc.ShipmentCancelFacts(r.Context(), p, sh.ID)
		if err != nil {
			return err
		}
		dto.Cancellation = c.dto()
	}
	return httpx.JSON(w, http.StatusOK, dto)
}

func (h *Handler) departShipment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	sh, err := h.svc.DepartShipment(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toShipmentDetail(p, sh))
}

func (h *Handler) completeShipment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	if err := emptyBody(r); err != nil {
		return err
	}
	sh, err := h.svc.CompleteShipment(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return err
	}
	return httpx.JSON(w, http.StatusOK, toShipmentDetail(p, sh))
}

type receiveItemReq struct {
	ItemID          string  `json:"item_id"`
	ReceivedQty     qtyPtrJ `json:"received_qty"`
	ReceivedWeightG *int64  `json:"received_weight_g"`
}

// qtyPtrJ = kuantitas opsional (string atau angka) yang membedakan "tidak dikirim".
type qtyPtrJ struct {
	Set bool
	Val string
}

func (q *qtyPtrJ) UnmarshalJSON(b []byte) error {
	var v qtyJSON
	if err := v.UnmarshalJSON(b); err != nil {
		return err
	}
	if string(v) != "" {
		q.Set, q.Val = true, string(v)
	}
	return nil
}

func (q qtyPtrJ) ptr() *string {
	if !q.Set {
		return nil
	}
	v := q.Val
	return &v
}

type receiveReq struct {
	RecipientName        string            `json:"recipient_name"`
	ReceivedAt           *time.Time        `json:"received_at"`
	Mode                 string            `json:"mode"`
	Items                *[]receiveItemReq `json:"items"`
	TotalReceivedQty     qtyPtrJ           `json:"total_received_qty"`
	TotalReceivedWeightG *int64            `json:"total_received_weight_g"`
	Note                 *string           `json:"note"`
}

func (h *Handler) receiveShipment(w http.ResponseWriter, r *http.Request) error {
	p := auth.From(r.Context())
	var req receiveReq
	if err := decodeJSON(r, &req); err != nil {
		return err
	}
	in := ReceiveInput{RecipientName: req.RecipientName, ReceivedAt: req.ReceivedAt, Mode: req.Mode, TotalReceivedQty: req.TotalReceivedQty.ptr(),
		TotalReceivedWeightG: req.TotalReceivedWeightG, Note: req.Note}
	if req.Items != nil {
		items := make([]ReceiveItemInput, 0, len(*req.Items))
		for _, it := range *req.Items {
			items = append(items, ReceiveItemInput{ItemID: it.ItemID, ReceivedQty: it.ReceivedQty.ptr(), ReceivedWeightG: it.ReceivedWeightG})
		}
		in.Items = &items
	}
	sh, warn, err := h.svc.ReceiveShipment(r.Context(), p, r.PathValue("id"), in)
	if err != nil {
		return err
	}
	return httpx.JSONWithWarnings(w, http.StatusOK, toShipmentDetail(p, sh), warnings(warn))
}
