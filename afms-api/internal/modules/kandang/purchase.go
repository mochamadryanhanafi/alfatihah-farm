package kandang

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/modules/expense"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// PurchaseLine adalah satu baris pembelian (qty selalu satuan dasar).
type PurchaseLine struct {
	ID                    string
	Item                  ItemRef
	Qty                   Qty
	PackageQty            *Qty
	PackageUnit           string
	UnitPrice, LineAmount int64
}

// CostRef adalah Pengeluaran (BIAYA-…) yang diposting otomatis.
type CostRef struct {
	ID, Number string
	Amount     int64
}

// PurchaseView adalah pembelian persediaan.
type PurchaseView struct {
	ID            string
	DeliveryDate  time.Time
	InvoiceNo     string
	Supplier      *SupplierRef
	Pen           *PenRef
	PaymentStatus string
	PaidDate      *time.Time
	PIC           UserRef
	Notes         string
	Items         []PurchaseLine
	Total         int64
	Cost          *CostRef
}

// PurchaseActions = allowed_actions pembelian.
func PurchaseActions(p *auth.Principal, v *PurchaseView) []string {
	a := []string{}
	if p.Can(PermMasterManage) {
		if v.PaymentStatus == PayUnpaid {
			a = append(a, "mark_paid")
		}
		a = append(a, "delete")
	}
	return a
}

// PurchaseSummary adalah ringkasan daftar (periode + saringan item/supplier/kandang; tanpa status).
type PurchaseSummary struct {
	Total                  int64
	Count, ActiveSuppliers int
	Unpaid, Paid           int64
}

const selectPurchase = `
	SELECT sp.id, sp.delivery_date, coalesce(sp.invoice_no, ''), s.id, s.name, pn.id, pn.name, pn.code,
	       sp.payment_status, sp.paid_date, pu.id, pu.display_name, coalesce(sp.notes, ''), sp.total_amount
	FROM stock_purchases sp
	LEFT JOIN suppliers s ON s.id = sp.supplier_id LEFT JOIN pens pn ON pn.id = sp.pen_id
	JOIN users pu ON pu.id = sp.pic_id`

func scanPurchase(r scanner) (*PurchaseView, error) {
	var v PurchaseView
	var sID, sName, pID, pName, pCode *string
	if err := r.Scan(&v.ID, &v.DeliveryDate, &v.InvoiceNo, &sID, &sName, &pID, &pName, &pCode, &v.PaymentStatus, &v.PaidDate,
		&v.PIC.ID, &v.PIC.Name, &v.Notes, &v.Total); err != nil {
		return nil, err
	}
	if sID != nil {
		v.Supplier = &SupplierRef{ID: *sID, Name: *sName}
	}
	if pID != nil {
		v.Pen = &PenRef{ID: *pID, Name: *pName, Code: *pCode}
	}
	return &v, nil
}

// fillPurchases memuat baris dan biaya untuk sekumpulan pembelian.
func (s *Service) fillPurchases(ctx context.Context, list []PurchaseView) error {
	if len(list) == 0 {
		return nil
	}
	idx := map[string]int{}
	ids := make([]string, len(list))
	for i := range list {
		idx[list[i].ID] = i
		ids[i] = list[i].ID
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT pi.purchase_id, pi.id, it.id, it.name, it.unit, (pi.qty * 1000)::bigint, (pi.package_qty * 1000)::bigint,
			coalesce(pi.package_unit, ''), pi.unit_price, pi.line_amount
		FROM stock_purchase_items pi JOIN stock_items it ON it.id = pi.item_id
		WHERE pi.purchase_id = ANY($1) ORDER BY pi.purchase_id, pi.position`, ids)
	if err != nil {
		return internal(err)
	}
	for rows.Next() {
		var pid string
		var l PurchaseLine
		var q int64
		var pq *int64
		if err := rows.Scan(&pid, &l.ID, &l.Item.ID, &l.Item.Name, &l.Item.Unit, &q, &pq, &l.PackageUnit, &l.UnitPrice, &l.LineAmount); err != nil {
			rows.Close()
			return internal(err)
		}
		l.Qty, l.PackageQty = Qty(q), optQty(pq)
		list[idx[pid]].Items = append(list[idx[pid]].Items, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internal(err)
	}
	crow, err := s.q(ctx).Query(ctx, `SELECT purchase_id, expense_id, number, amount FROM stock_purchase_costs WHERE purchase_id = ANY($1) AND position = 0`, ids)
	if err != nil {
		return internal(err)
	}
	defer crow.Close()
	for crow.Next() {
		var pid string
		var c CostRef
		if err := crow.Scan(&pid, &c.ID, &c.Number, &c.Amount); err != nil {
			return internal(err)
		}
		cc := c
		list[idx[pid]].Cost = &cc
	}
	return internal0(crow.Err())
}

// ListPurchases — GET /v1/stock-purchases (AFMS-304).
func (s *Service) ListPurchases(ctx context.Context, p *auth.Principal, lp ListParams) ([]PurchaseView, PurchaseSummary, httpPage, error) {
	var sum PurchaseSummary
	for _, st := range lp.Status {
		if st != PayUnpaid && st != PayPaid {
			return nil, sum, httpPage{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	switch lp.Sort {
	case "", "-delivery_date":
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var out []PurchaseView
	var total int
	var more bool
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		base := &qb{}
		base.add("sp.farm_id = ?", p.FarmID)
		base.raw("sp.deleted_at IS NULL")
		base.dateRange("sp.delivery_date", lp.From, lp.To)
		if lp.ItemID != "" {
			base.add("EXISTS (SELECT 1 FROM stock_purchase_items x WHERE x.purchase_id = sp.id AND x.item_id = ?)", lp.ItemID)
		}
		if lp.SupplierID != "" {
			base.add("sp.supplier_id = ?", lp.SupplierID)
		}
		if lp.PenID != "" {
			base.add("sp.pen_id = ?", lp.PenID)
		}
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(total_amount), 0)::bigint, count(*), count(DISTINCT supplier_id),
				coalesce(sum(total_amount) FILTER (WHERE payment_status = 'unpaid'), 0)::bigint,
				coalesce(sum(total_amount) FILTER (WHERE payment_status = 'paid'), 0)::bigint
			FROM stock_purchases sp WHERE `+base.where(), base.args...).
			Scan(&sum.Total, &sum.Count, &sum.ActiveSuppliers, &sum.Unpaid, &sum.Paid); err != nil {
			return internal(err)
		}
		b := &qb{args: append([]any{}, base.args...), conds: append([]string{}, base.conds...)}
		if len(lp.Status) > 0 {
			b.add("sp.payment_status = ANY(?)", lp.Status)
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM stock_purchases sp WHERE `+b.where(), b.args...).Scan(&total); err != nil {
			return internal(err)
		}
		args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
		rows, err := q.Query(ctx, selectPurchase+` WHERE `+b.where()+
			fmt.Sprintf(` ORDER BY sp.delivery_date DESC, sp.created_at DESC, sp.id DESC LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
		if err != nil {
			return internal(err)
		}
		for rows.Next() {
			v, err := scanPurchase(rows)
			if err != nil {
				rows.Close()
				return internal(err)
			}
			out = append(out, *v)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		if more = len(out) > lp.Limit; more {
			out = out[:lp.Limit]
		}
		return s.fillPurchases(ctx, out)
	})
	if err != nil {
		return nil, sum, httpPage{}, err
	}
	return out, sum, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

// GetPurchase membaca satu pembelian yang belum dihapus.
func (s *Service) GetPurchase(ctx context.Context, p *auth.Principal, purchaseID string) (*PurchaseView, error) {
	if !validID(purchaseID) {
		return nil, apperr.NotFound()
	}
	v, err := scanPurchase(s.q(ctx).QueryRow(ctx, selectPurchase+` WHERE sp.farm_id = $1 AND sp.id = $2 AND sp.deleted_at IS NULL`, p.FarmID, purchaseID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	list := []PurchaseView{*v}
	if err := s.fillPurchases(ctx, list); err != nil {
		return nil, err
	}
	return &list[0], nil
}

// PurchaseLineInput adalah satu baris isian pembelian.
type PurchaseLineInput struct {
	ItemID, Qty, InputUnit string
	UnitPrice              *int64
}

// PurchaseInput adalah isian Catat Pembelian.
type PurchaseInput struct {
	DeliveryDate, InvoiceNo, SupplierID, PenID string
	PaymentStatus, PaidDate, PicID, Notes      string
	Items                                      []PurchaseLineInput
}

const (
	maxPurchaseLines = 20
	maxUnitPrice     = 999_999_999
)

// CreatePurchase — POST /v1/stock-purchases (AFMS-303). Satu transaksi: stok, harga rata-rata, dan posting Biaya sistem.
func (s *Service) CreatePurchase(ctx context.Context, p *auth.Principal, in PurchaseInput) (*PurchaseView, error) {
	farm := p.FarmID
	var v apperr.Validation
	inv := strings.TrimSpace(in.InvoiceNo)
	notes := strings.TrimSpace(in.Notes)
	date, derr := parseDate(in.DeliveryDate)
	switch {
	case in.DeliveryDate == "" || derr != nil:
		v.Add("delivery_date", apperr.FieldRequired, "Tanggal kirim wajib diisi.")
	case date.After(s.today()):
		v.Add("delivery_date", apperr.FieldInvalid, "Tanggal kirim tidak boleh melewati hari ini.")
	}
	if utf8.RuneCountInString(inv) > 40 {
		v.Add("invoice_no", apperr.FieldTooLong, "No. nota maksimal 40 karakter.")
	}
	if utf8.RuneCountInString(notes) > 200 {
		v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 200 karakter.")
	}
	var paidDate time.Time
	switch in.PaymentStatus {
	case PayPaid:
		pd, perr := parseDate(in.PaidDate)
		switch {
		case in.PaidDate == "" || perr != nil:
			v.Add("paid_date", apperr.FieldRequired, "Tanggal bayar wajib diisi.")
		case pd.After(s.today()):
			v.Add("paid_date", apperr.FieldInvalid, "Tanggal bayar tidak boleh melewati hari ini.")
		default:
			paidDate = pd
		}
	case PayUnpaid:
		if in.PaidDate != "" {
			v.Add("paid_date", apperr.FieldNotAllowed, "Tanggal bayar harus kosong bila belum dibayar.")
		}
	default:
		v.Add("payment_status", apperr.FieldRequired, "Status bayar wajib dipilih.")
	}
	if in.PicID == "" {
		v.Add("pic_id", apperr.FieldRequired, "PIC wajib dipilih.")
	}
	type line struct {
		itemID string
		qty    Qty
		pkg    bool
		price  int64
	}
	lines := make([]line, len(in.Items))
	switch {
	case len(in.Items) == 0:
		v.Add("items", apperr.FieldRequired, "Isi minimal satu item pembelian.")
	case len(in.Items) > maxPurchaseLines:
		v.Add("items", apperr.FieldTooLarge, "Maksimal 20 item per pembelian.")
	}
	seen := map[string]bool{}
	for i, li := range in.Items {
		f := func(n string) string { return fmt.Sprintf("items.%d.%s", i, n) }
		if li.ItemID == "" {
			v.Add(f("item_id"), apperr.FieldRequired, "Item wajib dipilih.")
		} else if seen[li.ItemID] {
			v.Add(f("item_id"), apperr.FieldDuplicate, "Item dipilih lebih dari sekali.")
		}
		seen[li.ItemID] = true
		q, ok := ParseQty(li.Qty)
		if !ok || q <= 0 {
			v.Add(f("qty"), apperr.FieldRequired, "Jumlah wajib diisi.")
		}
		switch li.InputUnit {
		case "", InputBase:
		case InputPackage:
			lines[i].pkg = true
		default:
			v.Add(f("input_unit"), apperr.FieldInvalid, "Satuan input tidak dikenal.")
		}
		switch {
		case li.UnitPrice == nil || *li.UnitPrice <= 0:
			v.Add(f("unit_price"), apperr.FieldRequired, "Harga satuan wajib diisi.")
		case *li.UnitPrice > maxUnitPrice:
			v.Add(f("unit_price"), apperr.FieldTooLarge, "Harga satuan terlalu besar.")
		default:
			lines[i].price = *li.UnitPrice
		}
		lines[i].itemID, lines[i].qty = li.ItemID, q
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// --- rujukan ---
	var rv []apperr.Field
	pic, err := s.activeUser(ctx, farm, in.PicID)
	if err != nil {
		return nil, err
	}
	if pic == nil {
		rv = append(rv, apperr.Field{Field: "pic_id", Code: apperr.FieldNotFound, Message: "PIC wajib dipilih."})
	}
	var pen *PenRef
	if in.PenID != "" {
		if pen, err = s.penRef(ctx, farm, in.PenID); err != nil {
			return nil, err
		}
		if pen == nil {
			rv = append(rv, apperr.Field{Field: "pen_id", Code: apperr.FieldNotFound, Message: "Kandang tidak ditemukan."})
		}
	}
	if in.SupplierID != "" {
		var n int
		if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM suppliers WHERE farm_id = $1 AND id = $2 AND is_active`, farm, nilIfInvalid(in.SupplierID)).Scan(&n); err != nil {
			return nil, internal(err)
		}
		if n == 0 {
			rv = append(rv, apperr.Field{Field: "supplier_id", Code: apperr.FieldNotFound, Message: "Supplier tidak ditemukan."})
		}
	}
	if len(rv) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, "Ada isian yang belum benar.", rv...)
	}
	if err := s.checkPeriod(ctx, farm, date, "delivery_date"); err != nil {
		return nil, err
	}

	// --- item dikunci (urut id) ---
	ids := make([]string, 0, len(lines))
	for _, l := range lines {
		if validID(l.itemID) {
			ids = append(ids, l.itemID)
		}
	}
	locked, err := s.lockItems(ctx, farm, ids)
	if err != nil {
		return nil, err
	}
	var iv apperr.Validation
	var missing []apperr.Field
	for i, l := range lines {
		it := locked[l.itemID]
		if it == nil {
			missing = append(missing, apperr.Field{Field: fmt.Sprintf("items.%d.item_id", i), Code: apperr.FieldNotFound, Message: "Item tidak ditemukan."})
			continue
		}
		if l.pkg && (it.PackageUnit == "" || it.PackageSize <= 0) {
			iv.Add(fmt.Sprintf("items.%d.input_unit", i), apperr.FieldNotAllowed, "Item ini tidak punya satuan kemasan.")
		}
	}
	if len(missing) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, "Ada isian yang belum benar.", missing...)
	}
	if err := iv.Err(); err != nil {
		return nil, err
	}
	for _, l := range lines {
		if locked[l.itemID].Status != ItemActive {
			return nil, apperr.StateConflict("Item sudah nonaktif.")
		}
	}

	// --- hitung baris ---
	type calc struct {
		base       Qty
		pkgQty     *Qty
		pkgUnit    string
		lineAmount int64
	}
	calcs := make([]calc, len(lines))
	var total int64
	for i, l := range lines {
		it := locked[l.itemID]
		c := calc{base: l.qty}
		if l.pkg {
			b, ok := mulDivRound(int64(l.qty), int64(it.PackageSize), 1000)
			if !ok || Qty(b) > maxQty {
				v.Add(fmt.Sprintf("items.%d.qty", i), apperr.FieldTooLarge, "Jumlah terlalu besar.")
				continue
			}
			c.base = Qty(b)
			q := l.qty
			c.pkgQty, c.pkgUnit = &q, it.PackageUnit
		}
		la, ok := mulDivRound(int64(c.base), l.price, 1000)
		if !ok || la <= 0 {
			v.Add(fmt.Sprintf("items.%d.qty", i), apperr.FieldRequired, "Jumlah wajib diisi.")
			continue
		}
		c.lineAmount = la
		total += la
		calcs[i] = c
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// --- simpan ---
	supplierID := in.SupplierID
	if supplierID == "" {
		var def *string
		if err := s.q(ctx).QueryRow(ctx, `SELECT default_supplier_id::text FROM stock_items WHERE id = $1`, lines[0].itemID).Scan(&def); err != nil {
			return nil, internal(err)
		}
		if def != nil {
			supplierID = *def
		}
	}
	pid := id.New()
	q := s.q(ctx)
	var paid any
	if !paidDate.IsZero() {
		paid = paidDate
	}
	if _, err := q.Exec(ctx, `INSERT INTO stock_purchases (id, farm_id, delivery_date, invoice_no, supplier_id, pen_id, payment_status, paid_date, pic_id, notes, total_amount, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		pid, farm, date, nilStr(inv), nilStr(supplierID), nilStr(in.PenID), in.PaymentStatus, paid, pic.ID, nilStr(notes), total, p.UserID); err != nil {
		return nil, internal(err)
	}
	groupOrder := []string{}
	groupAmount := map[string]int64{}
	names := []string{}
	for i, l := range lines {
		it := locked[l.itemID]
		c := calcs[i]
		mid := id.New()
		price := l.price
		if err := s.insertMovement(ctx, movementInsert{ID: mid, FarmID: farm, ItemID: it.ID, Type: MoveTypePurchase, SourceType: SrcPurchase, SourceID: pid,
			Date: date, Qty: c.base, UnitPrice: &price, Value: c.lineAmount, PenID: in.PenID, PackageQty: c.pkgQty, PackageUnit: c.pkgUnit,
			SupplierID: supplierID, InvoiceNo: inv, ActorID: pic.ID}); err != nil {
			return nil, err
		}
		// Rata-rata bergerak tertimbang: (stok lama × rata-rata + masuk × harga) / (stok lama + masuk).
		newOnHand := it.OnHand + c.base
		newAvg, ok := weightedAvg(it.OnHand, it.Avg, c.base, price)
		if !ok {
			return nil, internal(fmt.Errorf("kandang: harga rata-rata luap untuk item %s", it.ID))
		}
		if _, err := q.Exec(ctx, `UPDATE stock_items SET on_hand_qty = `+qtyArg("$2")+`, avg_price = $3, last_price = $4, version = version + 1, updated_at = now() WHERE id = $1`,
			it.ID, int64(newOnHand), newAvg, price); err != nil {
			return nil, internal(err)
		}
		it.OnHand, it.Avg = newOnHand, newAvg
		inputUnit := InputBase
		if l.pkg {
			inputUnit = InputPackage
		}
		if _, err := q.Exec(ctx, `INSERT INTO stock_purchase_items (id, purchase_id, farm_id, item_id, position, qty, input_unit, package_qty, package_unit, unit_price, line_amount, movement_id)
			VALUES ($1, $2, $3, $4, $5, `+qtyArg("$6")+`, $7, `+qtyArg("$8")+`, $9, $10, $11, $12)`,
			id.New(), pid, farm, it.ID, i, int64(c.base), inputUnit, qtyPtrArg(c.pkgQty), nilStr(c.pkgUnit), price, c.lineAmount, mid); err != nil {
			return nil, internal(err)
		}
		g := groupForKind(it.Kind)
		if _, ok := groupAmount[g]; !ok {
			groupOrder = append(groupOrder, g)
		}
		groupAmount[g] += c.lineAmount
		names = append(names, it.Name)
	}
	// Posting Biaya sistem: satu dokumen per kelompok; dokumen pertama = `cost`.
	desc := "Pembelian persediaan: " + strings.Join(names, ", ")
	if r := []rune(desc); len(r) > 190 {
		desc = string(r[:190]) + "…"
	}
	for pos, g := range groupOrder {
		ref := "stock-purchase-" + pid
		if pos > 0 {
			ref += "-" + g
		}
		eid, num, err := expense.PostSystem(ctx, q, expense.SystemInput{FarmID: farm, Date: date, Group: g, Amount: groupAmount[g],
			Description: desc, SourceRef: ref, SupplierID: supplierID, PenID: in.PenID})
		if err != nil {
			return nil, internal(err)
		}
		if _, err := q.Exec(ctx, `INSERT INTO stock_purchase_costs (purchase_id, position, "group", source_ref, expense_id, number, amount) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			pid, pos, g, ref, eid, num, groupAmount[g]); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "stock_purchase.create", EntityType: "stock_purchase", EntityID: pid,
		Changes: map[string]any{"lines": len(lines), "payment_status": in.PaymentStatus}}); err != nil {
		return nil, internal(err)
	}
	return s.GetPurchase(ctx, p, pid)
}

// weightedAvg = round((oldQty × oldAvg + inQty × price) / (oldQty + inQty)), semua dalam seperseribu satuan.
func weightedAvg(oldQty Qty, oldAvg int64, inQty Qty, price int64) (int64, bool) {
	if oldQty < 0 {
		oldQty = 0
	}
	den := int64(oldQty) + int64(inQty)
	if den <= 0 {
		return price, true
	}
	a, ok1 := mulDivRound(int64(oldQty), oldAvg, 1)
	b, ok2 := mulDivRound(int64(inQty), price, 1)
	if !ok1 || !ok2 {
		return 0, false
	}
	return mulDivRound(a+b, 1, den)
}

// MarkPurchasePaid — POST /v1/stock-purchases/{id}/mark-paid. paidDate "" = hari ini.
func (s *Service) MarkPurchasePaid(ctx context.Context, p *auth.Principal, purchaseID, paidDate string) (*PurchaseView, error) {
	if !validID(purchaseID) {
		return nil, apperr.NotFound()
	}
	var status string
	err := s.q(ctx).QueryRow(ctx, `SELECT payment_status FROM stock_purchases WHERE farm_id = $1 AND id = $2 AND deleted_at IS NULL FOR UPDATE`, p.FarmID, purchaseID).Scan(&status)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	pd := s.today()
	if paidDate != "" {
		d, perr := parseDate(paidDate)
		switch {
		case perr != nil:
			return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "paid_date", apperr.FieldInvalid, "Tanggal bayar wajib diisi.")
		case d.After(s.today()):
			return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "paid_date", apperr.FieldInvalid, "Tanggal bayar tidak boleh melewati hari ini.")
		}
		pd = d
	}
	if status == PayPaid {
		return nil, apperr.StateConflict("Pembelian ini sudah ditandai dibayar.")
	}
	// TODO(keuangan): teruskan status bayar ke Pengeluaran bila modul Biaya menambah kolom status bayar (kontrak §5.5.2 butir 4).
	if _, err := s.q(ctx).Exec(ctx, `UPDATE stock_purchases SET payment_status = 'paid', paid_date = $2, updated_at = now() WHERE id = $1`, purchaseID, pd); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, s.q(ctx), audit.Entry{Action: "stock_purchase.mark_paid", EntityType: "stock_purchase", EntityID: purchaseID}); err != nil {
		return nil, internal(err)
	}
	return s.GetPurchase(ctx, p, purchaseID)
}

// DeletePurchase — POST /v1/stock-purchases/{id}/delete.
func (s *Service) DeletePurchase(ctx context.Context, p *auth.Principal, purchaseID, reason string) error {
	reason = strings.TrimSpace(reason)
	switch {
	case reason == "":
		return fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "reason", apperr.FieldRequired, "Alasan wajib diisi.")
	case utf8.RuneCountInString(reason) > 200:
		return fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "reason", apperr.FieldTooLong, "Alasan maksimal 200 karakter.")
	}
	if !validID(purchaseID) {
		return apperr.NotFound()
	}
	return s.deletePurchase(ctx, p, purchaseID, reason, "Pembelian tidak dapat dihapus")
}

// deletePurchase membatalkan pembelian: stok dikurangi, harga rata-rata dihitung ulang, Biaya sistem dibatalkan.
// msgPrefix membentuk pesan "<prefix>: stok X akan menjadi minus." bila stok sudah terpakai.
func (s *Service) deletePurchase(ctx context.Context, p *auth.Principal, purchaseID, reason, msgPrefix string) error {
	farm := p.FarmID
	q := s.q(ctx)
	var delDate time.Time
	var deleted bool
	err := q.QueryRow(ctx, `SELECT delivery_date, deleted_at IS NOT NULL FROM stock_purchases WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farm, purchaseID).Scan(&delDate, &deleted)
	if err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internal(err)
	}
	if deleted {
		return apperr.StateConflict("Pembelian sudah dihapus.")
	}
	if err := s.checkPeriod(ctx, farm, delDate, "delivery_date"); err != nil {
		return err
	}
	type pl struct {
		itemID, movementID string
		qty                Qty
	}
	rows, err := q.Query(ctx, `SELECT item_id, coalesce(movement_id::text, ''), (qty * 1000)::bigint FROM stock_purchase_items WHERE purchase_id = $1 ORDER BY position`, purchaseID)
	if err != nil {
		return internal(err)
	}
	var lines []pl
	var ids []string
	for rows.Next() {
		var l pl
		var qn int64
		if err := rows.Scan(&l.itemID, &l.movementID, &qn); err != nil {
			rows.Close()
			return internal(err)
		}
		l.qty = Qty(qn)
		lines = append(lines, l)
		ids = append(ids, l.itemID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internal(err)
	}
	locked, err := s.lockItems(ctx, farm, ids)
	if err != nil {
		return err
	}
	for _, l := range lines {
		it := locked[l.itemID]
		if it == nil {
			return apperr.NotFound()
		}
		if it.OnHand-l.qty < 0 {
			return apperr.Unprocessable(apperr.CodeInsufficientStock, fmt.Sprintf("%s: stok %s akan menjadi minus.", msgPrefix, it.Name))
		}
	}
	for _, l := range lines {
		it := locked[l.itemID]
		if l.movementID != "" {
			if _, err := s.markMovementDeleted(ctx, l.movementID, p.UserID, reason); err != nil {
				return err
			}
		}
		it.OnHand -= l.qty
		if _, err := s.setStock(ctx, it.ID, it.OnHand); err != nil {
			return err
		}
		if err := s.recomputePrices(ctx, farm, it.ID); err != nil {
			return err
		}
	}
	if _, err := q.Exec(ctx, `UPDATE stock_purchases SET deleted_at = now(), deleted_by = $2, deleted_reason = $3, updated_at = now() WHERE id = $1`, purchaseID, p.UserID, reason); err != nil {
		return internal(err)
	}
	crows, err := q.Query(ctx, `SELECT source_ref FROM stock_purchase_costs WHERE purchase_id = $1`, purchaseID)
	if err != nil {
		return internal(err)
	}
	var refs []string
	for crows.Next() {
		var r string
		if err := crows.Scan(&r); err != nil {
			crows.Close()
			return internal(err)
		}
		refs = append(refs, r)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return internal(err)
	}
	for _, r := range refs {
		if err := expense.VoidSystem(ctx, q, farm, r, reason); err != nil {
			return internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "stock_purchase.delete", EntityType: "stock_purchase", EntityID: purchaseID,
		Changes: map[string]any{"reason": reason}}); err != nil {
		return internal(err)
	}
	return nil
}

// recomputePrices menghitung ulang avg_price (rata-rata bergerak tertimbang, urut waktu pencatatan) dan
// last_price (pembelian terbaru yang tersisa; bila tak ada, isian awal item) dari pergerakan yang belum dihapus.
func (s *Service) recomputePrices(ctx context.Context, farmID, itemID string) error {
	rows, err := s.q(ctx).Query(ctx, `SELECT type, (qty * 1000)::bigint, unit_price, date FROM stock_movements
		WHERE farm_id = $1 AND item_id = $2 AND deleted_at IS NULL ORDER BY created_at, id`, farmID, itemID)
	if err != nil {
		return internal(err)
	}
	defer rows.Close()
	var oh Qty
	var avg int64
	var last *int64
	var lastDate time.Time
	for rows.Next() {
		var typ string
		var qn int64
		var price *int64
		var d time.Time
		if err := rows.Scan(&typ, &qn, &price, &d); err != nil {
			return internal(err)
		}
		// Setiap penerimaan bernilai (unit_price terisi: pembelian atau saldo awal bernilai) ikut rata-rata tertimbang.
		if price != nil && qn > 0 {
			a, ok := weightedAvg(oh, avg, Qty(qn), *price)
			if !ok {
				return internal(fmt.Errorf("kandang: harga rata-rata luap"))
			}
			avg = a
		}
		if typ == MoveTypePurchase && price != nil {
			if last == nil || !d.Before(lastDate) {
				pv := *price
				last, lastDate = &pv, d
			}
		}
		oh += Qty(qn)
	}
	if err := rows.Err(); err != nil {
		return internal(err)
	}
	rows.Close()
	_, err = s.q(ctx).Exec(ctx, `UPDATE stock_items SET avg_price = $2, last_price = coalesce($3::bigint, initial_last_price), updated_at = now() WHERE id = $1`, itemID, avg, last)
	return internal0(err)
}
