package penjualan

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// --- surat jalan ---------------------------------------------------------------------------------------------

type DNListed struct{ Listed[DeliveryNote] }

func (s *Service) ListDeliveryNotes(ctx context.Context, p *auth.Principal, f DNFilter) (*DNListed, error) {
	f.FarmID, f.Today = p.FarmID, s.today()
	if f.Type != "" && !dnTypes[f.Type] {
		return nil, apperr.BadRequest("Parameter type tidak dikenal.")
	}
	for _, st := range f.Status {
		if st != DNIssued && st != DNVoid {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var out DNListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, err := s.st.listDeliveryNotes(ctx, f)
		if err != nil {
			return err
		}
		out.Items, out.HasMore = trimPage(rows, f.Limit)
		out.Total = total
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return &out, nil
}

func (s *Service) GetDeliveryNote(ctx context.Context, p *auth.Principal, dnID string) (*DeliveryNote, error) {
	if !validUUID(dnID) {
		return nil, apperr.NotFound()
	}
	var d *DeliveryNote
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		d, err = s.st.getDeliveryNote(ctx, p.FarmID, dnID, s.today())
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if d == nil {
		return nil, apperr.NotFound()
	}
	return d, nil
}

// dnEditable: surat jalan terbit yang pengirimannya belum selesai.
func dnEditable(d *DeliveryNote) bool {
	return d.Status == DNIssued && (d.ShipmentStatus == ShNotDeparted || d.ShipmentStatus == ShInTransit || d.ShipmentStatus == ShReceived)
}

// DNAllowedActions: view_pdf; edit (sales.manage, belum selesai); depart (shipment.manage, SJ issued, pengiriman belum berangkat).
func DNAllowedActions(p *auth.Principal, d *DeliveryNote) []string {
	a := []string{"view_pdf"}
	if p.Can(PermSalesManage) && dnEditable(d) {
		a = append(a, "edit")
	}
	if p.Can(PermShipmentManage) && d.Status == DNIssued && d.ShipmentStatus == ShNotDeparted {
		a = append(a, "depart")
	}
	return a
}

// DNPrefill adalah bahan mode "dari invoice" (AFMS-514).
type DNPrefill struct {
	InvoiceID, InvoiceNumber, InvoiceStatus string
	Type                                    string
	CustomerID, CustomerName                string
	Destination, Purpose                    string
	OriginUnit                              string
	Items                                   []DeliveryItem
}

func deliveryTypeOf(items []InvoiceItem) string {
	n := 0
	for _, it := range items {
		if it.ItemType == ItemService || it.ItemType == ItemCustom {
			continue
		}
		n++
		if it.ItemType != ItemLivestock {
			return "meat_product"
		}
	}
	if n == 0 {
		return "meat_product"
	}
	return "live_animal"
}

func purposeFor(t string) string {
	if t == "live_animal" {
		return "Pembelian Domba"
	}
	return "Pembelian Daging Domba"
}

// dnItemFromInvoice menyalin cuplikan baris invoice ke baris surat jalan.
func dnItemFromInvoice(it InvoiceItem) DeliveryItem {
	d := DeliveryItem{InvoiceItemID: it.ID, Title: it.Title, Subtitle: it.Subtitle, QtyMilli: it.QtyMilli, Unit: it.Unit,
		LivestockID: it.LivestockID, StockID: it.StockID, ProductID: it.ProductID, CarcassID: it.CarcassID}
	if it.WeightG != nil {
		d.WeightG = *it.WeightG
	}
	switch it.ItemType {
	case ItemLivestock:
		d.SourceType = "livestock"
		d.Title = joinNonEmpty(" · ", it.Eartag, it.CategoryName)
		d.Subtitle = joinNonEmpty(" · ", it.BreedName, it.PenName, it.Block)
	case ItemCarcass:
		d.SourceType = "carcass"
	default:
		d.SourceType = "product"
	}
	return d
}

func (s *Service) farmName(ctx context.Context, farmID string) string {
	var n string
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT name FROM farms WHERE id = $1`, farmID).Scan(&n); err != nil {
		return ""
	}
	return n
}

// checkInvoiceForDN: invoice batal / sudah punya surat jalan selain exceptDN → 409.
func (s *Service) checkInvoiceForDN(ctx context.Context, inv *Invoice, exceptDN string) error {
	if inv.BaseStatus == InvCancelled {
		return apperr.StateConflict("Invoice dibatalkan, surat jalan tidak dapat dibuat.")
	}
	has, err := s.st.hasIssuedDN(ctx, inv.ID, exceptDN)
	if err != nil {
		return internalErr(err)
	}
	if has {
		return apperr.StateConflict("Invoice ini sudah memiliki surat jalan.")
	}
	return nil
}

func (s *Service) PrefillDeliveryNote(ctx context.Context, p *auth.Principal, invoiceID, exceptDN string) (*DNPrefill, error) {
	if !validUUID(invoiceID) {
		return nil, apperr.NotFound()
	}
	var out *DNPrefill
	err := s.read(ctx, func(ctx context.Context) error {
		inv, err := s.st.getInvoice(ctx, p.FarmID, invoiceID, s.today(), false)
		if err != nil || inv == nil {
			return err
		}
		if err := s.checkInvoiceForDN(ctx, inv, exceptDN); err != nil {
			return err
		}
		items, err := s.st.invoiceItemsForDN(ctx, inv.ID)
		if err != nil {
			return err
		}
		pf := &DNPrefill{InvoiceID: inv.ID, InvoiceNumber: inv.Number, InvoiceStatus: inv.Status, CustomerID: inv.CustomerID, CustomerName: inv.CustomerName,
			Destination: inv.ShipAddress, Type: deliveryTypeOf(items), OriginUnit: s.farmName(ctx, p.FarmID)}
		pf.Purpose = purposeFor(pf.Type)
		for _, it := range items {
			if it.ItemType == ItemService || it.ItemType == ItemCustom {
				continue // bukan barang kirim (A-8)
			}
			pf.Items = append(pf.Items, dnItemFromInvoice(it))
		}
		out = pf
		return nil
	})
	if err != nil {
		return nil, wrapOrInternal(err)
	}
	if out == nil {
		return nil, apperr.NotFound()
	}
	return out, nil
}

// DNItemInput adalah satu baris di body POST /v1/delivery-notes.
type DNItemInput struct {
	InvoiceItemID *string
	WeightG       *int64
	Qty           string
	Note          *string
}

// DNInput adalah isian Buat Surat Jalan.
type DNInput struct {
	InvoiceID                                                  *string
	Date                                                       *string
	Type, CustomerID, Destination                              string
	Purpose, OriginUnit, DestinationUnit, Vehicle, PlateNumber *string
	DriverName, Note                                           *string
	Items                                                      []DNItemInput
}

// dnTexts: batas panjang dan pesan field teks opsional (sama untuk POST dan PATCH).
var dnTexts = map[string]struct {
	max int
	msg string
}{
	"purpose":          {120, "Keperluan terlalu panjang."},
	"origin_unit":      {80, "Nama unit terlalu panjang."},
	"destination_unit": {80, "Nama unit terlalu panjang."},
	"vehicle":          {60, "Akomodasi terlalu panjang."},
	"plate_number":     {15, "Nomor polisi terlalu panjang."},
	"driver_name":      {80, "Nama driver terlalu panjang."},
	"note":             {500, "Catatan terlalu panjang."},
}

func dnText(v *apperr.Validation, sp *string, field string) string {
	if sp == nil {
		return ""
	}
	val, n := trimLen(*sp)
	if r := dnTexts[field]; n > r.max {
		v.Add(field, apperr.FieldTooLong, r.msg)
		return ""
	}
	return val
}

func dnDestination(v *apperr.Validation, s string) string {
	dest, n := trimLen(s)
	switch {
	case n == 0:
		v.Add("destination", apperr.FieldRequired, "Tujuan / alamat kirim wajib diisi.")
	case n > 300:
		v.Add("destination", apperr.FieldTooLong, "Tujuan / alamat kirim terlalu panjang.")
	}
	return dest
}

// dnItemV adalah baris item yang sudah divalidasi; hasQ/hasW = nilainya dikirim klien.
type dnItemV struct {
	invItem    string
	qty        int64
	weight     int64
	note       string
	hasQ, hasW bool
}

func parseDNItems(v *apperr.Validation, items []DNItemInput, fromInvoice bool) []dnItemV {
	switch {
	case len(items) == 0:
		v.Add("items", apperr.FieldRequired, "Tambahkan minimal satu item barang.")
	case len(items) > 200:
		v.Add("items", apperr.FieldTooLarge, "Maksimal 200 item.")
	}
	parsed := make([]dnItemV, len(items))
	seenInv := map[string]bool{}
	for i, it := range items {
		if it.InvoiceItemID != nil && strings.TrimSpace(*it.InvoiceItemID) != "" {
			x := strings.TrimSpace(*it.InvoiceItemID)
			if !validUUID(x) || !fromInvoice || seenInv[x] {
				v.Add(itemField(i, "invoice_item_id"), apperr.FieldNotAllowed, "Item tidak ada di invoice ini.")
			} else {
				parsed[i].invItem = x
				seenInv[x] = true
			}
		}
		parsed[i].qty = 1000
		if strings.TrimSpace(it.Qty) != "" {
			q, ok := ParseQty(it.Qty)
			if !ok || q > maxQtyMilli {
				v.Add(itemField(i, "qty"), apperr.FieldTooSmall, "Jumlah harus lebih dari 0.")
			}
			parsed[i].qty, parsed[i].hasQ = q, true
		}
		if it.WeightG != nil {
			if *it.WeightG < 0 {
				v.Add(itemField(i, "weight_g"), apperr.FieldTooSmall, "Bobot tidak boleh kurang dari 0.")
			} else if *it.WeightG > maxWeightG {
				v.Add(itemField(i, "weight_g"), apperr.FieldTooLarge, "Bobot terlalu besar.")
			}
			parsed[i].weight, parsed[i].hasW = *it.WeightG, true
		}
		if it.Note != nil {
			nv, ln := trimLen(*it.Note)
			if ln > 160 {
				v.Add(itemField(i, "note"), apperr.FieldTooLong, "Keterangan terlalu panjang.")
			}
			parsed[i].note = nv
		}
	}
	return parsed
}

// buildDNItems menyalin cuplikan baris invoice; baris tanpa invoice_item_id menjadi baris manual.
func buildDNItems(parsed []dnItemV, invItems map[string]InvoiceItem) ([]DeliveryItem, error) {
	var ev apperr.Validation
	out := make([]DeliveryItem, 0, len(parsed))
	for i, it := range parsed {
		if it.invItem == "" {
			out = append(out, DeliveryItem{SourceType: "manual", Title: fmt.Sprintf("Baris %d", i+1), QtyMilli: it.qty, Unit: "pcs", WeightG: it.weight, Note: it.note})
			continue
		}
		src, ok := invItems[it.invItem]
		if !ok {
			ev.Add(itemField(i, "invoice_item_id"), apperr.FieldNotAllowed, "Item tidak ada di invoice ini.")
			continue
		}
		di := dnItemFromInvoice(src)
		di.Note = it.note
		if it.hasQ {
			di.QtyMilli = it.qty
		}
		if it.hasW {
			di.WeightG = it.weight
		}
		out = append(out, di)
	}
	return out, ev.Err()
}

func (s *Service) invoiceItemMap(ctx context.Context, invID string) (map[string]InvoiceItem, error) {
	items, err := s.st.invoiceItemsForDN(ctx, invID)
	if err != nil {
		return nil, internalErr(err)
	}
	m := make(map[string]InvoiceItem, len(items))
	for _, it := range items {
		m[it.ID] = it
	}
	return m, nil
}

func (s *Service) CreateDeliveryNote(ctx context.Context, p *auth.Principal, in DNInput) (*DeliveryNote, error) {
	var v apperr.Validation
	date := s.today()
	if in.Date != nil && strings.TrimSpace(*in.Date) != "" {
		if d, ok := parseDate(*in.Date); ok {
			date = d
		} else {
			v.Add("date", apperr.FieldInvalid, "Tanggal tidak valid.")
		}
	}
	if !dnTypes[in.Type] {
		v.Add("type", apperr.FieldRequired, "Jenis surat jalan wajib dipilih.")
	}
	if !validUUID(in.CustomerID) {
		v.Add("customer_id", apperr.FieldRequired, "Customer wajib dipilih.")
	}
	dest := dnDestination(&v, in.Destination)
	purpose := dnText(&v, in.Purpose, "purpose")
	origin := dnText(&v, in.OriginUnit, "origin_unit")
	destUnit := dnText(&v, in.DestinationUnit, "destination_unit")
	vehicle := dnText(&v, in.Vehicle, "vehicle")
	plate := dnText(&v, in.PlateNumber, "plate_number")
	driver := dnText(&v, in.DriverName, "driver_name")
	note := dnText(&v, in.Note, "note")
	invID := ""
	if in.InvoiceID != nil && strings.TrimSpace(*in.InvoiceID) != "" {
		invID = strings.TrimSpace(*in.InvoiceID)
	}
	parsed := parseDNItems(&v, in.Items, invID != "")
	if invID != "" && !validUUID(invID) {
		v.Add("invoice_id", apperr.FieldNotFound, "Invoice tidak ditemukan.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	cust, err := s.st.getCustomer(ctx, p.FarmID, in.CustomerID, false)
	if err != nil {
		return nil, internalErr(err)
	}
	if cust == nil {
		return nil, fieldErr(apperr.CodeReferenceNotFound, "customer_id", apperr.FieldNotFound, "Customer tidak ditemukan.")
	}
	d := &DeliveryNote{ID: id.New(), Type: in.Type, CustomerID: cust.ID, Date: date, Destination: dest, DestinationCity: cust.City,
		Purpose: purpose, OriginUnit: origin, DestinationUnit: destUnit, Vehicle: vehicle, PlateNumber: plate, DriverName: driver, Note: note, CreatedByID: p.UserID}

	var invItems map[string]InvoiceItem
	if invID != "" {
		inv, err := s.st.getInvoice(ctx, p.FarmID, invID, s.today(), true)
		if err != nil {
			return nil, internalErr(err)
		}
		if inv == nil {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "invoice_id", apperr.FieldNotFound, "Invoice tidak ditemukan.")
		}
		if err := s.checkInvoiceForDN(ctx, inv, ""); err != nil {
			return nil, err
		}
		if inv.CustomerID != cust.ID {
			return nil, fieldErr(apperr.CodeValidationFailed, "customer_id", apperr.FieldNotAllowed, "Customer tidak sesuai dengan invoice.")
		}
		d.InvoiceID, d.SalesOrderID = inv.ID, inv.SalesOrderID
		if invItems, err = s.invoiceItemMap(ctx, inv.ID); err != nil {
			return nil, err
		}
	}
	if d.Items, err = buildDNItems(parsed, invItems); err != nil {
		return nil, err
	}
	if err := s.st.insertDeliveryNote(ctx, d, p.FarmID, func() (string, error) { return docseq.Next(ctx, s.d.Q(ctx), p.FarmID, "SJ", date) }); err != nil {
		if db.IsUnique(err, "delivery_notes_invoice_key") {
			return nil, apperr.StateConflict("Invoice ini sudah memiliki surat jalan.")
		}
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "delivery_note.create", "delivery_note", d.ID, nil); err != nil {
		return nil, err
	}
	return s.GetDeliveryNote(ctx, p, d.ID)
}

// DNPatch adalah isian Ubah Surat Jalan (parsial).
type DNPatch struct {
	Date, Type, CustomerID, Destination                        Opt[string]
	Purpose, OriginUnit, DestinationUnit, Vehicle, PlateNumber Opt[string]
	DriverName, Note                                           Opt[string]
	Items                                                      *[]DNItemInput
}

// UpdateDeliveryNote mengubah surat jalan yang belum selesai (07 §6.13.6). Setelah berangkat hanya header pengantaran
// yang boleh diubah: ternak dan stok sudah keluar menurut item saat itu.
func (s *Service) UpdateDeliveryNote(ctx context.Context, p *auth.Principal, dnID string, version int, in DNPatch) (*DeliveryNote, error) {
	if !validUUID(dnID) {
		return nil, apperr.NotFound()
	}
	d, err := s.st.lockDeliveryNote(ctx, p.FarmID, dnID, s.today())
	if err != nil {
		return nil, internalErr(err)
	}
	if d == nil {
		return nil, apperr.NotFound()
	}
	if d.Status != DNIssued {
		return nil, apperr.StateConflict("Surat jalan sudah dibatalkan.")
	}
	if !dnEditable(d) {
		return nil, apperr.StateConflict("Pengiriman sudah selesai, surat jalan tidak dapat diubah.")
	}
	if d.ShipmentStatus != ShNotDeparted && (in.Date.Set || in.Type.Set || in.CustomerID.Set || in.Items != nil) {
		return nil, apperr.StateConflict("Pengiriman sudah berangkat. Tanggal, jenis, customer, dan item tidak dapat diubah.")
	}
	if d.Version != version {
		return nil, apperr.StaleVersion()
	}

	var v apperr.Validation
	next := *d
	if in.Date.Set {
		if t, ok := parseDate(in.Date.Value); ok {
			next.Date = t
		} else {
			v.Add("date", apperr.FieldInvalid, "Tanggal tidak valid.")
		}
	}
	if in.Type.Set {
		if next.Type = in.Type.Value; !dnTypes[next.Type] {
			v.Add("type", apperr.FieldRequired, "Jenis surat jalan wajib dipilih.")
		}
	}
	if in.CustomerID.Set {
		if next.CustomerID = in.CustomerID.Value; !validUUID(next.CustomerID) {
			v.Add("customer_id", apperr.FieldRequired, "Customer wajib dipilih.")
		}
	}
	if in.Destination.Set {
		next.Destination = dnDestination(&v, in.Destination.Value)
	}
	for _, t := range []struct {
		field string
		in    Opt[string]
		dst   *string
	}{
		{"purpose", in.Purpose, &next.Purpose}, {"origin_unit", in.OriginUnit, &next.OriginUnit}, {"destination_unit", in.DestinationUnit, &next.DestinationUnit},
		{"vehicle", in.Vehicle, &next.Vehicle}, {"plate_number", in.PlateNumber, &next.PlateNumber}, {"driver_name", in.DriverName, &next.DriverName}, {"note", in.Note, &next.Note},
	} {
		if t.in.Set {
			*t.dst = dnText(&v, &t.in.Value, t.field)
		}
	}
	var parsed []dnItemV
	if in.Items != nil {
		parsed = parseDNItems(&v, *in.Items, d.InvoiceID != "")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	if !strings.EqualFold(next.CustomerID, d.CustomerID) {
		if d.InvoiceID != "" {
			return nil, fieldErr(apperr.CodeValidationFailed, "customer_id", apperr.FieldNotAllowed, "Customer tidak sesuai dengan invoice.")
		}
		cust, err := s.st.getCustomer(ctx, p.FarmID, next.CustomerID, false)
		if err != nil {
			return nil, internalErr(err)
		}
		if cust == nil {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "customer_id", apperr.FieldNotFound, "Customer tidak ditemukan.")
		}
		next.CustomerID, next.DestinationCity = cust.ID, cust.City
	} else {
		next.CustomerID = d.CustomerID
	}
	if !next.Date.Equal(d.Date) {
		for _, t := range []time.Time{d.Date, next.Date} {
			if err := s.checkPeriod(ctx, p.FarmID, t, "date"); err != nil {
				return nil, err
			}
		}
	}
	itemsChanged := false
	if in.Items != nil {
		var invItems map[string]InvoiceItem
		if d.InvoiceID != "" {
			if invItems, err = s.invoiceItemMap(ctx, d.InvoiceID); err != nil {
				return nil, err
			}
		}
		if next.Items, err = buildDNItems(parsed, invItems); err != nil {
			return nil, err
		}
		itemsChanged = !slices.EqualFunc(d.Items, next.Items, func(a, b DeliveryItem) bool {
			return a.InvoiceItemID == b.InvoiceItemID && a.QtyMilli == b.QtyMilli && a.WeightG == b.WeightG && a.Note == b.Note
		})
	}

	changed := dnChangedFields(d, &next)
	if itemsChanged {
		changed = append(changed, "items")
	}
	if len(changed) == 0 {
		return d, nil
	}
	ok, err := s.st.updateDeliveryNote(ctx, &next, p.FarmID, version, itemsChanged)
	if err != nil {
		return nil, internalErr(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	if err := s.audit(ctx, "delivery_note.update", "delivery_note", d.ID, map[string]any{"fields": changed}); err != nil {
		return nil, err
	}
	return s.GetDeliveryNote(ctx, p, d.ID)
}

// dnChangedFields: nama field header yang berubah (untuk audit; tanpa isinya).
func dnChangedFields(a, b *DeliveryNote) []string {
	var out []string
	for _, f := range []struct {
		name string
		diff bool
	}{
		{"date", !a.Date.Equal(b.Date)}, {"type", a.Type != b.Type}, {"customer_id", a.CustomerID != b.CustomerID}, {"destination", a.Destination != b.Destination},
		{"purpose", a.Purpose != b.Purpose}, {"origin_unit", a.OriginUnit != b.OriginUnit}, {"destination_unit", a.DestinationUnit != b.DestinationUnit},
		{"vehicle", a.Vehicle != b.Vehicle}, {"plate_number", a.PlateNumber != b.PlateNumber}, {"driver_name", a.DriverName != b.DriverName}, {"note", a.Note != b.Note},
	} {
		if f.diff {
			out = append(out, f.name)
		}
	}
	return out
}

// DepartDeliveryNote = alias POST /v1/delivery-notes/{id}/depart: memberangkatkan pengiriman milik surat jalan ini.
func (s *Service) DepartDeliveryNote(ctx context.Context, p *auth.Principal, dnID string) (*DeliveryNote, error) {
	if !validUUID(dnID) {
		return nil, apperr.NotFound()
	}
	shID, err := s.st.getShipmentByDN(ctx, p.FarmID, dnID)
	if err != nil {
		return nil, internalErr(err)
	}
	if shID == "" {
		return nil, apperr.NotFound()
	}
	if _, err := s.departShipment(ctx, p, shID); err != nil {
		return nil, err
	}
	return s.GetDeliveryNote(ctx, p, dnID)
}

// --- pengiriman ---------------------------------------------------------------------------------------------

type ShipmentListed struct {
	Listed[Shipment]
	Summary ShipmentSummary
}

func (s *Service) ListShipments(ctx context.Context, p *auth.Principal, f ShipmentFilter) (*ShipmentListed, error) {
	f.FarmID, f.Today = p.FarmID, s.today()
	for _, st := range f.Status {
		switch st {
		case ShNotDeparted, ShInTransit, ShReceived, ShCompleted, ShCancelled:
		default:
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var out ShipmentListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listShipments(ctx, f)
		if err != nil {
			return err
		}
		out.Items, out.HasMore = trimPage(rows, f.Limit)
		out.Total, out.Summary = total, sum
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return &out, nil
}

func (s *Service) GetShipment(ctx context.Context, p *auth.Principal, shID string) (*Shipment, error) {
	if !validUUID(shID) {
		return nil, apperr.NotFound()
	}
	var sh *Shipment
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		sh, err = s.st.getShipment(ctx, p.FarmID, shID, s.today(), false)
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if sh == nil {
		return nil, apperr.NotFound()
	}
	return sh, nil
}

// ShipmentAllowedActions: maksimal satu aksi alur (shipment.manage) + view_pdf di detail (shipment.view).
func ShipmentAllowedActions(p *auth.Principal, sh *Shipment, detail bool) []string {
	a := []string{}
	if p.Can(PermShipmentManage) {
		switch sh.Status {
		case ShNotDeparted:
			a = append(a, "depart")
		case ShInTransit:
			a = append(a, "receive")
		case ShReceived:
			a = append(a, "complete")
		}
	}
	if detail && p.Can(PermShipmentView) {
		a = append(a, "view_pdf")
	}
	return a
}

func (s *Service) DepartShipment(ctx context.Context, p *auth.Principal, shID string) (*Shipment, error) {
	if !validUUID(shID) {
		return nil, apperr.NotFound()
	}
	if _, err := s.departShipment(ctx, p, shID); err != nil {
		return nil, err
	}
	return s.GetShipment(ctx, p, shID)
}

// departShipment: stok keluar, ternak keluar, SO → shipped, nomor KIRIM — satu transaksi.
func (s *Service) departShipment(ctx context.Context, p *auth.Principal, shID string) (*Shipment, error) {
	sh, err := s.st.getShipment(ctx, p.FarmID, shID, s.today(), true)
	if err != nil {
		return nil, internalErr(err)
	}
	if sh == nil {
		return nil, apperr.NotFound()
	}
	if sh.Status != ShNotDeparted || sh.DeliveryNoteStatus != DNIssued {
		return nil, apperr.StateConflict("Pengiriman sudah berangkat atau dibatalkan.")
	}
	today := s.today()
	if err := s.checkPeriod(ctx, p.FarmID, today, ""); err != nil {
		return nil, err
	}
	dn, err := s.st.getDeliveryNote(ctx, p.FarmID, sh.DeliveryNoteID, today)
	if err != nil || dn == nil {
		if err == nil {
			err = errors.New("surat jalan pengiriman hilang")
		}
		return nil, internalErr(err)
	}
	number, err := docseq.Next(ctx, s.d.Q(ctx), p.FarmID, "KIRIM", today)
	if err != nil {
		return nil, internalErr(err)
	}
	for _, it := range dn.Items {
		var cerr error
		name := it.Title
		switch it.SourceType {
		case "product":
			in := ConsumeInput{On: today, RefType: "delivery_note", RefID: dn.ID, RefNumber: dn.Number}
			if it.StockID != "" {
				in.StockID, in.WeightG = it.StockID, it.WeightG
			} else if it.ProductID != "" {
				in.ProductID, in.Qty = it.ProductID, it.QtyMilli/1000
			} else {
				continue
			}
			cerr = s.ports.Products.Consume(ctx, p.FarmID, in)
			if it.StockID != "" && cerr == nil {
				cerr = s.ports.Products.SetReserved(ctx, p.FarmID, it.StockID, false)
			}
		case "carcass":
			cerr = s.ports.Carcasses.MarkSold(ctx, p.FarmID, it.CarcassID, today, number)
		case "livestock":
			cerr = s.ports.Livestock.MarkSold(ctx, p.FarmID, it.LivestockID, today, number)
		}
		if cerr != nil {
			var ise *InsufficientStockError
			if errors.As(cerr, &ise) {
				if ise.Name != "" {
					name = ise.Name
				}
				return nil, apperr.Unprocessable(apperr.CodeInsufficientStock, fmt.Sprintf("Stok %s tidak cukup untuk dikirim.", name))
			}
			return nil, internalErr(cerr)
		}
	}
	if err := s.st.markDeparted(ctx, sh.ID, number, s.now()); err != nil {
		return nil, internalErr(err)
	}
	if dn.SalesOrderID != "" {
		if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE sales_orders SET status = 'shipped', version = version + 1, updated_at = now() WHERE id = $1 AND status = 'processing'`, dn.SalesOrderID); err != nil {
			return nil, internalErr(err)
		}
	}
	if err := s.ports.Notifier.Notify(ctx, Notification{FarmID: p.FarmID, Kind: "shipment.departed", Title: "Pengiriman berangkat",
		Body: fmt.Sprintf("Pengiriman %s (%s) sudah berangkat.", number, dn.Number), RequiredPermission: PermShipmentView, RefType: "shipment", RefID: sh.ID}); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "shipment.depart", "shipment", sh.ID, map[string]any{"number": number}); err != nil {
		return nil, err
	}
	return sh, nil
}

// ReceiveItemInput adalah penerimaan satu item (mode per_item).
type ReceiveItemInput struct {
	ItemID          string
	ReceivedQty     *string
	ReceivedWeightG *int64
}

// ReceiveInput adalah isian sheet Konfirmasi Diterima Customer.
type ReceiveInput struct {
	RecipientName        string
	ReceivedAt           *time.Time
	Mode                 string
	Items                *[]ReceiveItemInput
	TotalReceivedQty     *string
	TotalReceivedWeightG *int64
	Note                 *string
}

func (s *Service) ReceiveShipment(ctx context.Context, p *auth.Principal, shID string, in ReceiveInput) (*Shipment, []Warning, error) {
	if !validUUID(shID) {
		return nil, nil, apperr.NotFound()
	}
	sh, err := s.st.getShipment(ctx, p.FarmID, shID, s.today(), true)
	if err != nil {
		return nil, nil, internalErr(err)
	}
	if sh == nil {
		return nil, nil, apperr.NotFound()
	}
	if sh.Status != ShInTransit {
		return nil, nil, apperr.StateConflict("Pengiriman belum berangkat atau sudah diterima.")
	}
	now := s.now()
	var v apperr.Validation
	recipient, n := trimLen(in.RecipientName)
	if n == 0 || n > 80 {
		v.Add("recipient_name", apperr.FieldRequired, "Nama penerima wajib diisi.")
	}
	at := now
	if in.ReceivedAt != nil {
		at = *in.ReceivedAt
		switch {
		case sh.DepartedAt != nil && at.Before(*sh.DepartedAt):
			v.Add("received_at", apperr.FieldOutOfRange, "Waktu diterima tidak boleh sebelum berangkat.")
		case at.After(now.Add(5 * time.Minute)):
			v.Add("received_at", apperr.FieldOutOfRange, "Waktu diterima tidak boleh melewati saat ini.")
		}
	}
	note := ""
	if in.Note != nil {
		var ln int
		note, ln = trimLen(*in.Note)
		if ln > 500 {
			v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
		}
	}
	const modeMsg = "Field ini hanya untuk mode lain."
	var recvQty, recvW int64
	perItem := map[string][2]int64{}
	switch in.Mode {
	case "per_item":
		if in.TotalReceivedQty != nil {
			v.Add("total_received_qty", apperr.FieldNotAllowed, modeMsg)
		}
		if in.TotalReceivedWeightG != nil {
			v.Add("total_received_weight_g", apperr.FieldNotAllowed, modeMsg)
		}
		valid := map[string]bool{}
		for _, it := range sh.Items {
			valid[it.ID] = true
		}
		if in.Items == nil || len(*in.Items) != len(sh.Items) {
			v.Add("items", apperr.FieldRequired, "Isi penerimaan untuk semua item.")
		} else {
			for i, it := range *in.Items {
				if !valid[it.ItemID] || perItemSeen(perItem, it.ItemID) {
					v.Add(itemField(i, "item_id"), apperr.FieldNotAllowed, "Item tidak ada di pengiriman ini.")
					continue
				}
				q, ok := int64(0), false
				if it.ReceivedQty != nil {
					q, ok = parseQtyZero(*it.ReceivedQty)
				}
				if !ok {
					v.Add(itemField(i, "received_qty"), apperr.FieldTooSmall, "Qty diterima tidak boleh kurang dari 0.")
				}
				if it.ReceivedWeightG == nil || *it.ReceivedWeightG < 0 {
					v.Add(itemField(i, "received_weight_g"), apperr.FieldTooSmall, "Bobot diterima tidak boleh kurang dari 0.")
				} else if *it.ReceivedWeightG > maxWeightG {
					v.Add(itemField(i, "received_weight_g"), apperr.FieldTooLarge, "Bobot terlalu besar.")
				}
				if ok && it.ReceivedWeightG != nil && *it.ReceivedWeightG >= 0 {
					perItem[it.ItemID] = [2]int64{q, *it.ReceivedWeightG}
					recvQty += q
					recvW += *it.ReceivedWeightG
				}
			}
		}
	case "total_only":
		if in.Items != nil {
			v.Add("items", apperr.FieldNotAllowed, modeMsg)
		}
		if in.TotalReceivedQty == nil {
			v.Add("total_received_qty", apperr.FieldRequired, "Total qty diterima wajib diisi.")
		} else if q, ok := parseQtyZero(*in.TotalReceivedQty); !ok {
			v.Add("total_received_qty", apperr.FieldTooSmall, "Total qty diterima wajib diisi.")
		} else {
			recvQty = q
		}
		if in.TotalReceivedWeightG == nil {
			v.Add("total_received_weight_g", apperr.FieldRequired, "Total bobot diterima wajib diisi.")
		} else if *in.TotalReceivedWeightG < 0 || *in.TotalReceivedWeightG > maxWeightG {
			v.Add("total_received_weight_g", apperr.FieldTooSmall, "Total bobot diterima wajib diisi.")
		} else {
			recvW = *in.TotalReceivedWeightG
		}
	default:
		v.Add("mode", apperr.FieldInvalid, "Cara mengisi tidak dikenal.")
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}

	r := receiveInput{At: at, Recipient: recipient, Mode: in.Mode, Note: note, RecvQtyMilli: recvQty, RecvWeightG: recvW,
		QtyDiffMilli: recvQty - sh.ShippedQtyMilli, WeightDiffG: recvW - sh.ShippedWeightG, PerItem: perItem}
	r.HasVariance = r.QtyDiffMilli != 0 || r.WeightDiffG != 0
	var warnings []Warning
	if r.HasVariance {
		num, err := docseq.Next(ctx, s.d.Q(ctx), p.FarmID, "SELISIH", civil(at.In(jakarta())))
		if err != nil {
			return nil, nil, internalErr(err)
		}
		r.VarianceNumber = num
		warnings = append(warnings, Warning{Code: "shipment_variance",
			Message: fmt.Sprintf("Selisih %s qty · %s kg. Dicatat otomatis untuk ditindaklanjuti.", signedQty(r.QtyDiffMilli), signedKg(r.WeightDiffG))})
	}
	if err := s.st.markReceived(ctx, sh.ID, p.FarmID, r); err != nil {
		return nil, nil, internalErr(err)
	}
	if err := s.ports.Notifier.Notify(ctx, Notification{FarmID: p.FarmID, Kind: "shipment.received", Title: "Pengiriman diterima customer",
		Body: fmt.Sprintf("Pengiriman %s sudah diterima.", sh.Number), RequiredPermission: PermShipmentView, RefType: "shipment", RefID: sh.ID}); err != nil {
		return nil, nil, internalErr(err)
	}
	if r.HasVariance {
		if err := s.ports.Notifier.Notify(ctx, Notification{FarmID: p.FarmID, Kind: "shipment.variance", Title: "Selisih penerimaan pengiriman",
			Body: fmt.Sprintf("Pengiriman %s diterima dengan selisih (%s).", sh.Number, r.VarianceNumber), RequiredPermission: PermShipmentView, RefType: "shipment", RefID: sh.ID}); err != nil {
			return nil, nil, internalErr(err)
		}
	}
	if err := s.audit(ctx, "shipment.receive", "shipment", sh.ID, map[string]any{"variance": r.HasVariance}); err != nil {
		return nil, nil, err
	}
	out, err := s.GetShipment(ctx, p, sh.ID)
	return out, warnings, err
}

func perItemSeen(m map[string][2]int64, id string) bool { _, ok := m[id]; return ok }

// parseQtyZero seperti ParseQty tetapi nol diizinkan ("0", "0.0").
func parseQtyZero(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if q, ok := ParseQty(s); ok {
		return q, q <= maxQtyMilli
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 3 || strings.Trim(whole+frac, "0") != "" {
		return 0, false
	}
	return 0, true
}

func (s *Service) CompleteShipment(ctx context.Context, p *auth.Principal, shID string) (*Shipment, error) {
	if !validUUID(shID) {
		return nil, apperr.NotFound()
	}
	sh, err := s.st.getShipment(ctx, p.FarmID, shID, s.today(), true)
	if err != nil {
		return nil, internalErr(err)
	}
	if sh == nil {
		return nil, apperr.NotFound()
	}
	if sh.Status != ShReceived {
		return nil, apperr.StateConflict("Pengiriman belum diterima customer.")
	}
	if err := s.st.markCompleted(ctx, sh.ID, s.now()); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "shipment.complete", "shipment", sh.ID, nil); err != nil {
		return nil, err
	}
	return s.GetShipment(ctx, p, sh.ID)
}
