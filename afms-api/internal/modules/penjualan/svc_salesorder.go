package penjualan

import (
	"context"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/salesfee"
)

// Maksud simpan (intent) pada POST /v1/sales-orders.
const (
	IntentSaveDraft = "save_draft"
	IntentPropose   = "propose"
	IntentSubmit    = "submit"
)

// SOInput adalah body sales order (POST, preview, PATCH).
type SOInput struct {
	Intent                                              string
	CustomerID, OrderDate, CustomerPO, PriceBasis, Note Opt[string]
	BasePrice                                           Opt[int64]
	Items                                               *[]ItemInput // nil = tidak dikirim
	ExtraCosts                                          *ExtraCostsInput
}

// SODetailResult adalah SO + rantai dokumen + aksi.
type SODetailResult struct {
	SO      *SalesOrder
	Flow    *DocFlow
	Actions []string
}

// SOPreview adalah hasil POST …/preview (tanpa menyimpan).
type SOPreview struct {
	SO       *SalesOrder
	Warnings []Warning
}

type composeOpts struct {
	create, preview bool
	intent          string
	excludeSO       string
}

func hasSet(o Opt[string]) bool { return o.Set && !o.Null && strings.TrimSpace(o.Value) != "" }

// compose menerapkan input ke so: validasi bentuk (semua galat sekaligus) → rujukan & stok → total.
func (s *Service) compose(ctx context.Context, p *auth.Principal, so *SalesOrder, in SOInput, o composeOpts) ([]Warning, error) {
	var v apperr.Validation
	custID := so.CustomerID

	if in.CustomerID.Set {
		if in.CustomerID.Null || strings.TrimSpace(in.CustomerID.Value) == "" {
			custID = ""
		} else {
			custID = strings.TrimSpace(in.CustomerID.Value)
		}
	}
	if !o.preview && custID == "" {
		v.Add("customer_id", apperr.FieldRequired, "Customer wajib dipilih.")
	}
	if in.OrderDate.Set {
		if in.OrderDate.Null || strings.TrimSpace(in.OrderDate.Value) == "" {
			so.OrderDate = s.today()
		} else if d, ok := parseDate(in.OrderDate.Value); ok {
			so.OrderDate = d
		} else {
			v.Add("order_date", apperr.FieldInvalid, "Tanggal tidak valid.")
		}
	}
	if in.CustomerPO.Set {
		po := ""
		if !in.CustomerPO.Null {
			po = strings.TrimSpace(in.CustomerPO.Value)
		}
		if len([]rune(po)) > 60 {
			v.Add("customer_po", apperr.FieldTooLong, "PO customer terlalu panjang.")
		} else {
			so.CustomerPO = po
		}
	}
	if in.PriceBasis.Set {
		pb := strings.TrimSpace(in.PriceBasis.Value)
		switch {
		case in.PriceBasis.Null || pb == "":
			so.PriceBasis = "per_kg"
		case !priceBases[pb]:
			v.Add("price_basis", apperr.FieldInvalid, "Dasar harga tidak dikenal.")
		default:
			so.PriceBasis = pb
		}
	}
	if in.BasePrice.Set {
		switch {
		case in.BasePrice.Null:
			so.BasePrice = nil
		case in.BasePrice.Value <= 0:
			v.Add("base_price", apperr.FieldTooSmall, "Harga harus lebih dari 0.")
		case in.BasePrice.Value > maxUnitPrice:
			v.Add("base_price", apperr.FieldTooLarge, "Harga terlalu besar.")
		default:
			b := in.BasePrice.Value
			so.BasePrice = &b
		}
	}
	if in.Note.Set {
		n := ""
		if !in.Note.Null {
			n = strings.TrimSpace(in.Note.Value)
		}
		if len([]rune(n)) > 500 {
			v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
		} else {
			so.Note = n
		}
	}
	if (o.create || in.Items != nil) && in.Items == nil {
		in.Items = &[]ItemInput{}
	}
	if in.Items != nil && len(*in.Items) == 0 && (o.intent == IntentPropose || o.intent == IntentSubmit) {
		v.Add("items", apperr.FieldRequired, "Tambahkan minimal satu item.")
	}
	var fees []Fee
	feesSent := in.ExtraCosts != nil
	if feesSent {
		fees = buildFees(in.ExtraCosts, &v)
	}
	if err := v.Err(); err != nil {
		// galat bentuk header/biaya digabung dengan galat bentuk baris agar semuanya tampil sekaligus
		if in.Items != nil {
			var iv apperr.Validation
			for i, it := range *in.Items {
				validateItemShape(i, it, &iv)
			}
			if ie, ok := iv.Err().(*apperr.Error); ok && ie != nil {
				if he, ok := err.(*apperr.Error); ok {
					he.Fields = append(he.Fields, ie.Fields...)
				}
			}
		}
		return nil, err
	}

	// Customer.
	if custID != "" {
		if !validUUID(custID) {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "customer_id", apperr.FieldNotFound, "Customer tidak ditemukan.")
		}
		c, err := s.st.getCustomer(ctx, so.FarmID, custID, false)
		if err != nil {
			return nil, internalErr(err)
		}
		if c == nil {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "customer_id", apperr.FieldNotFound, "Customer tidak ditemukan.")
		}
		if !c.IsActive && (o.intent == IntentPropose || o.intent == IntentSubmit) {
			return nil, fieldErr(apperr.CodeValidationFailed, "customer_id", apperr.FieldNotAllowed, "Customer nonaktif tidak dapat dipakai untuk sales order baru.")
		}
		so.CustomerID, so.CustomerName, so.CustomerActive = c.ID, c.Name, c.IsActive
	}

	var warnings []Warning
	if in.Items != nil {
		rc := &resolveCtx{farmID: so.FarmID, excludeSO: o.excludeSO, priceBasis: so.PriceBasis, basePrice: so.BasePrice, today: s.today()}
		items, w, err := s.resolveItems(ctx, rc, *in.Items)
		if err != nil {
			return nil, err
		}
		so.Items, warnings = items, w
	}
	if feesSent {
		so.Fees = fees
		// Hanya biaya yang dikirim pemanggil: tidak pernah membocorkan biaya tersimpan ke peran tanpa finance.view.
		for _, f := range fees {
			if w, low := salesfee.LowWarning(f.Kind, f.Amount, salesfee.HintTyped); low {
				warnings = append(warnings, w)
			}
		}
	}
	finalizeSO(so, in.Items != nil)
	return warnings, nil
}

// newSO membuat order kosong untuk pembuatan / pratinjau.
func (s *Service) newSO(p *auth.Principal) *SalesOrder {
	return &SalesOrder{ID: id.New(), FarmID: p.FarmID, Status: SODraft, PriceBasis: "per_kg", OrderDate: s.today(), SaleType: "mixed",
		CreatedByID: p.UserID, CreatedByName: p.Name}
}

// PreviewSalesOrder menghitung tanpa menyimpan. excludeSO = draft yang sedang diubah ("" = order baru): barang miliknya
// sendiri tidak dianggap terpakai order lain.
func (s *Service) PreviewSalesOrder(ctx context.Context, p *auth.Principal, in SOInput, excludeSO string) (*SOPreview, error) {
	if excludeSO != "" && !validUUID(excludeSO) {
		return nil, apperr.BadRequest("Parameter exclude_sales_order_id tidak valid.")
	}
	so := s.newSO(p)
	var w []Warning
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		w, err = s.compose(ctx, p, so, in, composeOpts{preview: true, excludeSO: excludeSO})
		return err
	})
	if err != nil {
		return nil, wrapOrInternal(err)
	}
	return &SOPreview{SO: so, Warnings: w}, nil
}

func wrapOrInternal(err error) error {
	if _, ok := err.(*apperr.Error); ok {
		return err
	}
	return internalErr(err)
}

// CreateSalesOrder membuat order dari tiga tombol langkah 4 (intent).
func (s *Service) CreateSalesOrder(ctx context.Context, p *auth.Principal, in SOInput) (*SODetailResult, []Warning, error) {
	switch in.Intent {
	case IntentSaveDraft, IntentPropose, IntentSubmit:
	default:
		return nil, nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "intent", Code: apperr.FieldInvalid, Message: "Aksi simpan tidak dikenal."})
	}
	so := s.newSO(p)
	warnings, err := s.compose(ctx, p, so, in, composeOpts{create: true, intent: in.Intent})
	if err != nil {
		return nil, nil, err
	}
	if in.Intent == IntentPropose {
		so.Status = SOProposed
	}
	if err := s.st.insertSO(ctx, so, func() (string, error) { return docseq.Next(ctx, s.d.Q(ctx), so.FarmID, "SO", so.OrderDate) }); err != nil {
		if db.IsUnique(err, "sales_order_items_livestock_active_key") {
			return nil, nil, fieldErr(apperr.CodeValidationFailed, "items", apperr.FieldDuplicate, msgLivestockLocked)
		}
		if db.IsUnique(err, "sales_order_items_carcass_active_key") {
			return nil, nil, fieldErr(apperr.CodeValidationFailed, "items", apperr.FieldDuplicate, msgCarcassLocked)
		}
		return nil, nil, internalErr(err)
	}
	if err := s.audit(ctx, "sales_order.create", "sales_order", so.ID, map[string]any{"intent": in.Intent}); err != nil {
		return nil, nil, err
	}
	if in.Intent == IntentSubmit {
		if err := s.submitLocked(ctx, p, so.ID); err != nil {
			return nil, nil, err
		}
	}
	d, err := s.loadSODetail(ctx, p, so.ID)
	return d, warnings, err
}

// UpdateSalesOrder = tombol Ubah (hanya draft). Items/extra_costs bila dikirim menggantikan seluruh isi.
func (s *Service) UpdateSalesOrder(ctx context.Context, p *auth.Principal, soID string, version int, in SOInput) (*SODetailResult, []Warning, error) {
	if !validUUID(soID) {
		return nil, nil, apperr.NotFound()
	}
	so, err := s.st.getSO(ctx, p.FarmID, soID, true)
	if err != nil {
		return nil, nil, internalErr(err)
	}
	if so == nil {
		return nil, nil, apperr.NotFound()
	}
	if so.Status != SODraft {
		return nil, nil, apperr.StateConflict("Sales order yang sudah diajukan tidak dapat diubah.")
	}
	if so.Version != version {
		return nil, nil, apperr.StaleVersion()
	}
	warnings, err := s.compose(ctx, p, so, in, composeOpts{excludeSO: so.ID})
	if err != nil {
		return nil, nil, err
	}
	ok, err := s.st.saveSO(ctx, so, version)
	if err != nil {
		if db.IsUnique(err, "sales_order_items_livestock_active_key") {
			return nil, nil, fieldErr(apperr.CodeValidationFailed, "items", apperr.FieldDuplicate, msgLivestockLocked)
		}
		if db.IsUnique(err, "sales_order_items_carcass_active_key") {
			return nil, nil, fieldErr(apperr.CodeValidationFailed, "items", apperr.FieldDuplicate, msgCarcassLocked)
		}
		return nil, nil, internalErr(err)
	}
	if !ok {
		return nil, nil, apperr.StaleVersion()
	}
	if err := s.audit(ctx, "sales_order.update", "sales_order", so.ID, nil); err != nil {
		return nil, nil, err
	}
	d, err := s.loadSODetail(ctx, p, so.ID)
	return d, warnings, err
}

// ProposeSalesOrder: draft → proposed (tombol Ajukan). Belum membuat dokumen.
func (s *Service) ProposeSalesOrder(ctx context.Context, p *auth.Principal, soID string) (*SODetailResult, error) {
	if !validUUID(soID) {
		return nil, apperr.NotFound()
	}
	so, err := s.st.getSO(ctx, p.FarmID, soID, true)
	if err != nil {
		return nil, internalErr(err)
	}
	if so == nil {
		return nil, apperr.NotFound()
	}
	if so.Status != SODraft {
		if so.Status == SOCancelled {
			return nil, apperr.StateConflict("Sales order dibatalkan.")
		}
		return nil, apperr.StateConflict("Sales order sudah diajukan.")
	}
	var v apperr.Validation
	if so.CustomerID == "" {
		v.Add("customer_id", apperr.FieldRequired, "Customer wajib dipilih.")
	}
	if len(so.Items) == 0 {
		v.Add("items", apperr.FieldRequired, "Tambahkan minimal satu item.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if !so.CustomerActive {
		return nil, fieldErr(apperr.CodeValidationFailed, "customer_id", apperr.FieldNotAllowed, "Customer nonaktif tidak dapat dipakai untuk sales order baru.")
	}
	// Setelah diajukan barisnya tidak dapat diganti, jadi jasa nonaktif harus ditolak di sini (submit menerimanya untuk SO diajukan).
	for i, it := range so.Items {
		if it.Type != ItemService {
			continue
		}
		sc, err := s.st.findService(ctx, so.FarmID, it.ServiceID, false)
		if err != nil {
			return nil, internalErr(err)
		}
		if sc == nil {
			return nil, fieldErr(apperr.CodeReferenceNotFound, itemField(i, "service_id"), apperr.FieldNotFound, "Jasa tidak ditemukan.")
		}
	}
	if err := s.st.setSOStatus(ctx, so.ID, SOProposed, nil); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "sales_order.propose", "sales_order", so.ID, nil); err != nil {
		return nil, err
	}
	return s.loadSODetail(ctx, p, so.ID)
}

// SubmitSalesOrder: draft/proposed → processing + Nota Timbang + Invoice dalam satu transaksi (kwitansi terbit per pembayaran).
func (s *Service) SubmitSalesOrder(ctx context.Context, p *auth.Principal, soID string) (*SODetailResult, error) {
	if !validUUID(soID) {
		return nil, apperr.NotFound()
	}
	if err := s.submitLocked(ctx, p, soID); err != nil {
		return nil, err
	}
	return s.loadSODetail(ctx, p, soID)
}

// submitLocked menjalankan seluruh efek submit dalam transaksi pemanggil (router membuka satu transaksi per POST).
// Idempoten di basis data: indeks unik parsial weigh_notes_so_key / invoices_so_key menjamin
// satu SO tak pernah punya dokumen ganda walau dua permintaan berkunci berbeda berlomba (yang kedua menunggu kunci
// baris SO lalu melihat status processing → 409).
func (s *Service) submitLocked(ctx context.Context, p *auth.Principal, soID string) error {
	so, err := s.st.getSO(ctx, p.FarmID, soID, true)
	if err != nil {
		return internalErr(err)
	}
	if so == nil {
		return apperr.NotFound()
	}
	switch so.Status {
	case SODraft, SOProposed:
	case SOCancelled:
		return apperr.StateConflict("Sales order dibatalkan.")
	default:
		return apperr.StateConflict("Sales order sudah di-submit.")
	}

	// 1) Validasi ulang terhadap keadaan terkini.
	var v apperr.Validation
	if len(so.Items) == 0 {
		v.Add("items", apperr.FieldRequired, "Tambahkan minimal satu item.")
	}
	if err := v.Err(); err != nil {
		return err
	}
	cust, err := s.st.getCustomer(ctx, p.FarmID, so.CustomerID, true)
	if err != nil {
		return internalErr(err)
	}
	if cust == nil || !cust.IsActive {
		return fieldErr(apperr.CodeValidationFailed, "customer_id", apperr.FieldNotAllowed, "Customer nonaktif tidak dapat dipakai untuk sales order baru.")
	}
	if err := s.checkPeriod(ctx, p.FarmID, so.OrderDate, "order_date"); err != nil {
		return err
	}
	if err := s.st.serviceKinds(ctx, so); err != nil {
		return internalErr(err)
	}
	rc := &resolveCtx{farmID: so.FarmID, excludeSO: so.ID, priceBasis: so.PriceBasis, basePrice: so.BasePrice, lock: true, strict: true, today: s.today(), inactiveService: so.Status == SOProposed}
	fresh, _, err := s.resolveItems(ctx, rc, itemsToInputs(so.Items))
	if err != nil {
		return err
	}
	for i := range fresh { // harga yang disimpan di draft tetap berlaku; sumber harga dipertahankan
		fresh[i].PriceSource = so.Items[i].PriceSource
		fresh[i].ID = so.Items[i].ID
		if old := so.Items[i]; old.Type == ItemService {
			// Jumlah, satuan, dan harga draft satu paket: satuan master yang diganti sesudahnya tidak boleh mengubah arti "100 karung".
			fresh[i].Title, fresh[i].Unit, fresh[i].PriceUnit = old.Title, old.Unit, old.PriceUnit
		}
	}
	so.Items = fresh

	// 2) SO → processing.
	now := s.now()
	if err := s.st.setSOStatus(ctx, so.ID, SOProcessing, &now); err != nil {
		return internalErr(err)
	}
	// item mungkin berubah (bobot terakhir, flag override): simpan ulang baris tanpa mengubah total.
	if err := s.refreshItems(ctx, so); err != nil {
		return err
	}

	// 3) Nota Timbang: satu baris per ternak (A-6: order tanpa ternak tetap mendapat nota 0 ekor).
	wn := &WeighNote{ID: id.New(), Status: WNCompleted, CustomerID: so.CustomerID, SalesOrderID: so.ID, CustomerPO: so.CustomerPO,
		CheckerName: p.Name, CreatedByID: p.UserID}
	var wsum int64
	for _, it := range so.Items {
		if it.Type != ItemLivestock || it.WeightG == nil {
			continue
		}
		wn.Lines = append(wn.Lines, WeighLine{Seq: len(wn.Lines) + 1, Eartag: it.Eartag, LivestockID: it.LivestockID, IsRegistered: true, CategoryName: it.CategoryName, WeightG: *it.WeightG})
		wsum += *it.WeightG
	}
	wn.HeadCount, wn.TotalWeightG = len(wn.Lines), &wsum
	if err := s.st.insertWeighNote(ctx, wn, so.FarmID, so.OrderDate, func() (string, error) {
		return docseq.Next(ctx, s.d.Q(ctx), so.FarmID, "NT", so.OrderDate)
	}); err != nil {
		return s.mapDocErr(err)
	}

	// 4) Timbang Jual untuk ternak yang bobotnya berbeda dari bobot terakhir.
	for _, it := range so.Items {
		if it.Type == ItemLivestock && it.WeightOverridden && it.WeightG != nil {
			if err := s.ports.Livestock.RecordSaleWeighing(ctx, so.FarmID, it.LivestockID, *it.WeightG, so.OrderDate, so.Number); err != nil {
				return internalErr(err)
			}
		}
	}

	// 5) Invoice.
	inv := &Invoice{ID: id.New(), BaseStatus: InvUnpaid, CustomerID: so.CustomerID, SalesOrderID: so.ID, WeighNoteID: wn.ID,
		InvoiceDate: so.OrderDate, TermDays: cust.TermDays, CustomerPO: so.CustomerPO,
		Subtotal: so.SubtotalAmount, ExtraCost: so.ExtraCostAmount, Total: so.TotalAmount,
		AmountInWords: Terbilang(so.TotalAmount), ShipAddress: cust.Address, SaleType: so.SaleType, IssuedAt: now, CreatedByID: p.UserID, Fees: so.Fees}
	inv.DueDate = so.OrderDate.AddDate(0, 0, cust.TermDays)
	for _, it := range so.Items {
		w := it.WeightG
		ii := InvoiceItem{SalesOrderItemID: it.ID, ItemType: it.Type, Title: it.Title, Subtitle: it.Subtitle,
			LivestockID: it.LivestockID, Eartag: it.Eartag, CategoryName: it.CategoryName, BreedName: it.BreedName, PenName: it.PenName, Block: it.Block,
			StockID: it.StockID, ProductID: it.ProductID, CarcassID: it.CarcassID, QtyMilli: it.QtyMilli, Unit: it.Unit, WeightG: w,
			PriceUnit: it.PriceUnit, UnitPrice: it.UnitPrice, Subtotal: it.Subtotal}
		if it.Type == ItemLivestock {
			ii.Title, ii.Subtitle = joinNonEmpty(" · ", it.CategoryName, it.Eartag), ""
		}
		inv.Items = append(inv.Items, ii)
	}
	if err := s.st.insertInvoice(ctx, inv, so.FarmID, func() (string, error) {
		return docseq.Next(ctx, s.d.Q(ctx), so.FarmID, "INV", so.OrderDate)
	}); err != nil {
		return s.mapDocErr(err)
	}

	// 6) Kwitansi TIDAK dibuat di sini: terbit per pembayaran (05 §3 "Aturan kwitansi", CreatePayment).

	// 7) Pendapatan tercatat (domain Keuangan) pada tanggal invoice.
	if err := s.ports.Revenue.PostRevenue(ctx, RevenueEvent{FarmID: so.FarmID, Kind: "issued", InvoiceID: inv.ID, InvoiceNumber: inv.Number,
		CustomerID: cust.ID, CustomerName: cust.Name, Date: so.OrderDate, Amount: inv.Total}); err != nil {
		return internalErr(err)
	}

	// 8) Stok produk berbobot ditandai Dipesan (stok fisik baru keluar saat berangkat).
	for _, it := range so.Items {
		if it.Type == ItemProductWeight && it.StockID != "" {
			if err := s.ports.Products.SetReserved(ctx, so.FarmID, it.StockID, true); err != nil {
				return internalErr(err)
			}
		}
	}
	return s.audit(ctx, "sales_order.submit", "sales_order", so.ID, map[string]any{"invoice": inv.Number, "weigh_note": wn.Number})
}

// mapDocErr memetakan pelanggaran indeks unik dokumen (submit ganda) menjadi 409.
func (s *Service) mapDocErr(err error) error {
	if db.IsUnique(err, "weigh_notes_so_key") || db.IsUnique(err, "invoices_so_key") {
		return apperr.StateConflict("Sales order sudah di-submit.")
	}
	return internalErr(err)
}

// refreshItems menyimpan ulang kolom baris yang bisa berubah saat validasi ulang (cuplikan dan flag bobot).
func (s *Service) refreshItems(ctx context.Context, so *SalesOrder) error {
	var override bool
	for _, it := range so.Items {
		if it.WeightOverridden {
			override = true
		}
		if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE sales_order_items SET weight_g = $2, last_weight_g = $3, is_weight_overridden = $4, expires_on = $5 WHERE id = $1`,
			it.ID, it.WeightG, it.LastWeightG, it.WeightOverridden, it.ExpiresOn); err != nil {
			return internalErr(err)
		}
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE sales_orders SET has_weight_override = $2, total_weight_g = $3 WHERE id = $1`, so.ID, override, sumWeight(so.Items)); err != nil {
		return internalErr(err)
	}
	return nil
}

func sumWeight(items []SOItem) int64 {
	var n int64
	for _, it := range items {
		if it.WeightG != nil {
			n += *it.WeightG
		}
	}
	return n
}

// itemsToInputs mengubah baris tersimpan menjadi input dengan harga dipaku (validasi ulang saat submit).
func itemsToInputs(items []SOItem) []ItemInput {
	out := make([]ItemInput, 0, len(items))
	for _, it := range items {
		price := it.UnitPrice
		in := ItemInput{Type: it.Type, UnitPrice: &price}
		switch it.Type {
		case ItemLivestock:
			in.LivestockID = it.LivestockID
			in.TransactionWeightG = it.WeightG
		case ItemProductWeight:
			in.StockID = it.StockID
			in.WeightG = it.WeightG
		case ItemProductUnit:
			in.ProductID = it.ProductID
			in.Qty = FormatQty(it.QtyMilli)
		case ItemCarcass:
			in.CarcassID = it.CarcassID
		case ItemService:
			in.ServiceID = it.ServiceID
			in.Qty = FormatQty(it.QtyMilli)
		case ItemCustom:
			d, u := it.Description, it.Unit
			in.Description, in.Unit = &d, &u
			in.Qty = FormatQty(it.QtyMilli)
		}
		out = append(out, in)
	}
	return out
}

// CompleteSalesOrder: ready → completed (tombol Selesaikan Sales Order).
func (s *Service) CompleteSalesOrder(ctx context.Context, p *auth.Principal, soID string) (*SODetailResult, error) {
	if !validUUID(soID) {
		return nil, apperr.NotFound()
	}
	so, err := s.st.getSO(ctx, p.FarmID, soID, true)
	if err != nil {
		return nil, internalErr(err)
	}
	if so == nil {
		return nil, apperr.NotFound()
	}
	in, err := s.st.completionInputs(ctx, p.FarmID, soID)
	if err != nil {
		return nil, internalErr(err)
	}
	switch st := completionState(so, in); st {
	case "ready":
	case "cancelled":
		return nil, apperr.StateConflict("Sales order dibatalkan.")
	case "completed":
		return nil, apperr.StateConflict("Sales order sudah selesai.")
	case "no_invoice":
		return nil, apperr.StateConflict("Sales order belum memiliki invoice terbit.")
	case "invoice_unpaid":
		return nil, apperr.StateConflict("Masih ada invoice yang belum lunas.")
	default:
		return nil, apperr.StateConflict("Barang belum diterima customer.")
	}
	if err := s.st.setSOStatus(ctx, so.ID, SOCompleted, nil); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "sales_order.complete", "sales_order", so.ID, nil); err != nil {
		return nil, err
	}
	return s.loadSODetail(ctx, p, so.ID)
}

// requiresDelivery: SO berisi barang fisik (bukan hanya jasa / baris custom).
func requiresDelivery(so *SalesOrder) bool {
	for _, it := range so.Items {
		switch it.Type {
		case ItemLivestock, ItemProductWeight, ItemProductUnit, ItemCarcass:
			return true
		}
	}
	return false
}

// completionState (langkah 6 Alur Dokumen).
func completionState(so *SalesOrder, in completionInputs) string {
	switch {
	case so.Status == SOCancelled:
		return "cancelled"
	case so.Status == SOCompleted:
		return "completed"
	case in.Invoices == 0:
		return "no_invoice"
	case in.Unpaid > 0:
		return "invoice_unpaid"
	case requiresDelivery(so) && in.Delivered == 0:
		return "not_delivered"
	}
	return "ready"
}

// SOAllowedActions = izin × status × aturan bisnis (semua butuh sales.manage).
func SOAllowedActions(p *auth.Principal, so *SalesOrder, state string, in completionInputs) []string {
	a := []string{}
	if !p.Can(PermSalesManage) {
		return a
	}
	if so.Status == SODraft {
		a = append(a, "edit", "propose")
	}
	if so.Status == SODraft || so.Status == SOProposed {
		a = append(a, "submit")
	}
	if so.Status == SOProcessing && in.Invoices > 0 && !in.HasIssuedDeliveryNote {
		a = append(a, "create_delivery_note")
	}
	if state == "ready" {
		a = append(a, "complete")
	}
	return a
}

func (s *Service) loadSODetail(ctx context.Context, p *auth.Principal, soID string) (*SODetailResult, error) {
	var out SODetailResult
	var found bool
	err := s.read(ctx, func(ctx context.Context) error {
		so, err := s.st.getSO(ctx, p.FarmID, soID, false)
		if err != nil || so == nil {
			return err
		}
		found = true
		flow, err := s.st.docFlow(ctx, p.FarmID, soID, s.today())
		if err != nil {
			return err
		}
		in, err := s.st.completionInputs(ctx, p.FarmID, soID)
		if err != nil {
			return err
		}
		flow.CompletionState = completionState(so, in)
		out = SODetailResult{SO: so, Flow: flow, Actions: SOAllowedActions(p, so, flow.CompletionState, in)}
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if !found {
		return nil, apperr.NotFound()
	}
	return &out, nil
}

func (s *Service) GetSalesOrder(ctx context.Context, p *auth.Principal, soID string) (*SODetailResult, error) {
	if !validUUID(soID) {
		return nil, apperr.NotFound()
	}
	return s.loadSODetail(ctx, p, soID)
}

// SOListed adalah hasil daftar sales order.
type SOListed struct {
	Listed[SalesOrder]
	Summary SOSummary
}

func (s *Service) ListSalesOrders(ctx context.Context, p *auth.Principal, f SOFilter) (*SOListed, error) {
	f.FarmID = p.FarmID
	for _, st := range f.Status {
		if !soStatuses[st] {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	if f.SaleType != "" && !saleTypes[f.SaleType] {
		return nil, apperr.BadRequest("Parameter sale_type tidak dikenal.")
	}
	var out SOListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listSO(ctx, f)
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

var saleTypes = map[string]bool{"live_animal": true, "meat_cut": true, "carcass": true, "aqiqah_service": true, "fertilizer": true, "mixed": true}

// --- sumber item (sheet "Tambah Item dari") -------------------------------------------------------------------

// LivestockSource / ProductSources / CarcassSource adalah butir sheet.
type LivestockSources struct {
	Items     []LivestockInfo
	Total     int
	HasMore   bool
	PriceUnit string
}

func (s *Service) ListLivestockSources(ctx context.Context, p *auth.Principal, q, penID, excludeSO, priceBasis string, pg Page) (*LivestockSources, error) {
	if priceBasis == "" {
		priceBasis = "per_kg"
	}
	if !priceBases[priceBasis] {
		return nil, apperr.BadRequest("Parameter price_basis tidak dikenal.")
	}
	if excludeSO != "" && !validUUID(excludeSO) {
		return nil, apperr.BadRequest("Parameter exclude_sales_order_id tidak valid.")
	}
	if penID != "" && !validUUID(penID) {
		return nil, apperr.BadRequest("Parameter pen_id tidak valid.")
	}
	var out LivestockSources
	err := s.read(ctx, func(ctx context.Context) error {
		locked, err := s.st.lockedIDs(ctx, p.FarmID, "livestock_id", excludeSO)
		if err != nil {
			return err
		}
		rows, total, err := s.ports.Livestock.ListAvailable(ctx, p.FarmID, LivestockFilter{Q: q, PenID: penID, ExcludeIDs: locked, PriceBasis: priceBasis, Limit: pg.Limit + 1, Offset: pg.Offset})
		if err != nil {
			return err
		}
		out.Items, out.HasMore = trimPage(rows, pg.Limit)
		out.Total = total
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	out.PriceUnit = livestockPriceUnit(priceBasis)
	return &out, nil
}

// ProductSources: stok berbobot (FEFO) + ringkasan stok satuan; tersedia = fisik − dipesan SO lain.
type ProductSources struct {
	Stocks   []WeightStock
	Reserved map[string]int64 // stock_id → gram dipesan
	Units    []UnitProduct
	UnitRes  map[string]int64 // product_id → milli dipesan
	Total    int
	HasMore  bool
}

func (s *Service) ListProductSources(ctx context.Context, p *auth.Principal, q, group string, pg Page) (*ProductSources, error) {
	if group != "" && group != "meat" && group != "other" {
		return nil, apperr.BadRequest("Parameter group tidak dikenal.")
	}
	out := &ProductSources{Reserved: map[string]int64{}, UnitRes: map[string]int64{}}
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, err := s.ports.Products.ListWeightStocks(ctx, p.FarmID, StockFilter{Q: q, Group: group, Limit: pg.Limit + 1, Offset: pg.Offset})
		if err != nil {
			return err
		}
		out.Stocks, out.HasMore = trimPage(rows, pg.Limit)
		out.Total = total
		for _, st := range out.Stocks {
			r, err := s.st.reservedWeightG(ctx, p.FarmID, st.StockID, "")
			if err != nil {
				return err
			}
			out.Reserved[st.StockID] = r
		}
		if pg.Offset == 0 {
			units, err := s.ports.Products.ListUnitProducts(ctx, p.FarmID, q)
			if err != nil {
				return err
			}
			if group == "meat" {
				units = nil
			}
			out.Units = units
			for _, u := range units {
				r, err := s.st.reservedQtyMilli(ctx, p.FarmID, u.ProductID, "")
				if err != nil {
					return err
				}
				out.UnitRes[u.ProductID] = r
			}
		}
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return out, nil
}

// CarcassSources: karkas yang belum terjual dan belum ada di SO lain.
type CarcassSources struct {
	Items   []CarcassInfo
	Total   int
	HasMore bool
}

func (s *Service) ListCarcassSources(ctx context.Context, p *auth.Principal, q, status, excludeSO string, pg Page) (*CarcassSources, error) {
	if status != "" && status != "fresh" && status != "stored" {
		return nil, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	if excludeSO != "" && !validUUID(excludeSO) {
		return nil, apperr.BadRequest("Parameter exclude_sales_order_id tidak valid.")
	}
	var out CarcassSources
	err := s.read(ctx, func(ctx context.Context) error {
		locked, err := s.st.lockedIDs(ctx, p.FarmID, "carcass_id", excludeSO)
		if err != nil {
			return err
		}
		rows, total, err := s.ports.Carcasses.ListAvailable(ctx, p.FarmID, CarcassFilter{Q: q, Status: status, ExcludeIDs: locked, Limit: pg.Limit + 1, Offset: pg.Offset})
		if err != nil {
			return err
		}
		out.Items, out.HasMore = trimPage(rows, pg.Limit)
		out.Total = total
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return &out, nil
}

var _ = time.Second
