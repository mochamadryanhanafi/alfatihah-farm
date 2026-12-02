package kandang

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// ItemState adalah keadaan item setelah transaksi stok.
type ItemState struct {
	OnHand  Qty
	Status  string
	Version int
}

// lockedItem adalah baris item yang dikunci (FOR UPDATE).
type lockedItem struct {
	ID, Name, Unit, Kind, Status string
	PackageUnit                  string
	PackageSize                  Qty
	OnHand, Min                  Qty
	Avg                          int64
	Version                      int
}

// lockItem membaca dan mengunci baris item (serialisasi saldo stok). 404 bila bukan milik farm.
func (s *Service) lockItem(ctx context.Context, farmID, itemID string) (*lockedItem, error) {
	if !validID(itemID) {
		return nil, apperr.NotFound()
	}
	var it lockedItem
	var oh, mn int64
	var pkg *int64
	err := s.q(ctx).QueryRow(ctx, `SELECT i.id, i.name, i.unit, c.kind, i.status, coalesce(i.package_unit, ''), (i.package_size_qty * 1000)::bigint,
			(i.on_hand_qty * 1000)::bigint, (i.min_qty * 1000)::bigint, i.avg_price, i.version
		FROM stock_items i JOIN stock_categories c ON c.id = i.category_id
		WHERE i.farm_id = $1 AND i.id = $2 FOR UPDATE OF i`, farmID, itemID).
		Scan(&it.ID, &it.Name, &it.Unit, &it.Kind, &it.Status, &it.PackageUnit, &pkg, &oh, &mn, &it.Avg, &it.Version)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	it.OnHand, it.Min = Qty(oh), Qty(mn)
	if pkg != nil {
		it.PackageSize = Qty(*pkg)
	}
	return &it, nil
}

// lockItems mengunci banyak item urut id (hindari deadlock) dan mengembalikannya per id; id tak ada → nil di peta.
func (s *Service) lockItems(ctx context.Context, farmID string, ids []string) (map[string]*lockedItem, error) {
	sorted := append([]string(nil), ids...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	out := map[string]*lockedItem{}
	for _, x := range sorted {
		it, err := s.lockItem(ctx, farmID, x)
		if err != nil {
			if e, ok := err.(*apperr.Error); ok && e.Code == apperr.CodeNotFound {
				continue
			}
			return nil, err
		}
		out[x] = it
	}
	return out, nil
}

// setStock menulis saldo baru dan menaikkan versi. Baris harus sudah dikunci. Saldo minus ditolak
// di sini (CHECK basis data juga menjaga).
func (s *Service) setStock(ctx context.Context, itemID string, onHand Qty) (int, error) {
	if onHand < 0 {
		return 0, internal(fmt.Errorf("kandang: saldo stok minus untuk item %s", itemID))
	}
	var v int
	err := s.q(ctx).QueryRow(ctx, `UPDATE stock_items SET on_hand_qty = `+qtyArg("$2")+`, version = version + 1, updated_at = now()
		WHERE id = $1 RETURNING version`, itemID, int64(onHand)).Scan(&v)
	if err != nil {
		return 0, internal(err)
	}
	return v, nil
}

// movementInsert adalah satu baris buku besar stok.
type movementInsert struct {
	ID, FarmID, ItemID, Type, SourceType, SourceID string
	Date                                           time.Time
	Qty                                            Qty
	UnitPrice                                      *int64
	Value                                          int64
	PenID, TimeSlot                                string
	PackageQty                                     *Qty
	PackageUnit                                    string
	SupplierID, InvoiceNo                          string
	Before, After                                  *Qty
	Note, ActorID                                  string
}

func qtyPtrArg(q *Qty) any {
	if q == nil {
		return nil
	}
	return int64(*q)
}

func (s *Service) insertMovement(ctx context.Context, m movementInsert) error {
	_, err := s.q(ctx).Exec(ctx, `INSERT INTO stock_movements (id, farm_id, item_id, type, source_type, source_id, date, qty, unit_price, value_amount,
			pen_id, time_slot, package_qty, package_unit, supplier_id, invoice_no, before_qty, after_qty, note, actor_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, `+qtyArg("$8")+`, $9, $10, $11, $12, `+qtyArg("$13")+`, $14, $15, $16, `+qtyArg("$17")+`, `+qtyArg("$18")+`, $19, $20)`,
		m.ID, m.FarmID, m.ItemID, m.Type, m.SourceType, m.SourceID, m.Date, int64(m.Qty), m.UnitPrice, m.Value,
		nilStr(m.PenID), nilStr(m.TimeSlot), qtyPtrArg(m.PackageQty), nilStr(m.PackageUnit), nilStr(m.SupplierID), nilStr(m.InvoiceNo),
		qtyPtrArg(m.Before), qtyPtrArg(m.After), nilStr(m.Note), nilStr(m.ActorID))
	return internal0(err)
}

// markMovementDeleted menandai soft delete; false bila sudah terhapus (balapan).
func (s *Service) markMovementDeleted(ctx context.Context, movementID, userID, reason string) (bool, error) {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE stock_movements SET deleted_at = now(), deleted_by = $2, deleted_reason = $3 WHERE id = $1 AND deleted_at IS NULL`,
		movementID, userID, reason)
	if err != nil {
		return false, internal(err)
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Service) itemState(it *lockedItem, onHand Qty, version int) ItemState {
	return ItemState{OnHand: onHand, Status: stockStatus(onHand, it.Min), Version: version}
}

// --- Penyesuaian --------------------------------------------------------------------

// AdjustmentInput adalah isian Penyesuaian Stok. SystemQty/PhysicalQty string desimal.
type AdjustmentInput struct {
	Date, SystemQty, PhysicalQty, Reason string
}

// AdjustmentResult adalah respons POST adjustments.
type AdjustmentResult struct {
	ID                        string
	Item                      ItemRef
	Date                      time.Time
	Before, After, Difference Qty
	Reason                    string
	Actor                     UserRef
	Value                     int64
	State                     ItemState
}

// CreateAdjustment — POST /v1/stock-items/{id}/adjustments (AFMS-306).
func (s *Service) CreateAdjustment(ctx context.Context, p *auth.Principal, itemID string, in AdjustmentInput) (*AdjustmentResult, error) {
	var v apperr.Validation
	date, derr := parseDate(in.Date)
	switch {
	case in.Date == "" || derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal tidak boleh melewati hari ini.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldInvalid, "Tanggal tidak boleh melewati hari ini.")
	}
	sys, sysOK := ParseQty(in.SystemQty)
	if !sysOK {
		v.Add("system_qty", apperr.FieldRequired, "Stok sistem wajib diisi.")
	}
	phys, physOK := ParseQty(in.PhysicalQty)
	if !physOK {
		v.Add("physical_qty", apperr.FieldRequired, "Stok fisik wajib diisi.")
	}
	reason := strings.TrimSpace(in.Reason)
	switch {
	case reason == "":
		v.Add("reason", apperr.FieldRequired, "Alasan penyesuaian wajib diisi.")
	case utf8.RuneCountInString(reason) > 200:
		v.Add("reason", apperr.FieldTooLong, "Alasan penyesuaian maksimal 200 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	it, err := s.lockItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "date"); err != nil {
		return nil, err
	}
	if sys != it.OnHand {
		return nil, &apperr.Error{Status: 409, Code: apperr.CodeStaleVersion, Message: "Stok sistem sudah berubah. Muat ulang lalu hitung kembali selisihnya."}
	}
	if phys == it.OnHand {
		msg := fmt.Sprintf("Stok fisik %s sama dengan stok sistem (%s %s); tidak ada yang dikoreksi.", it.Name, it.OnHand, it.Unit)
		return nil, fieldErr(apperr.CodeValidationFailed, msg, "physical_qty", apperr.FieldInvalid, msg)
	}
	diff := phys - it.OnHand
	mid := id.New()
	val := value(diff, it.Avg)
	before, after := it.OnHand, phys
	if err := s.insertMovement(ctx, movementInsert{ID: mid, FarmID: p.FarmID, ItemID: it.ID, Type: MoveTypeAdjustment, SourceType: SrcAdjustment,
		SourceID: mid, Date: date, Qty: diff, Value: val, Before: &before, After: &after, Note: reason, ActorID: p.UserID}); err != nil {
		return nil, err
	}
	ver, err := s.setStock(ctx, it.ID, phys)
	if err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, s.q(ctx), audit.Entry{Action: "stock.adjust", EntityType: "stock_item", EntityID: it.ID,
		Changes: map[string]any{"movement_id": mid, "before": before.String(), "after": after.String(), "reason": reason}}); err != nil {
		return nil, internal(err)
	}
	return &AdjustmentResult{ID: mid, Item: ItemRef{ID: it.ID, Name: it.Name, Unit: it.Unit}, Date: date, Before: before, After: after,
		Difference: diff, Reason: reason, Actor: UserRef{ID: p.UserID, Name: p.Name}, Value: val, State: s.itemState(it, phys, ver)}, nil
}

// --- Pemakaian non-pakan --------------------------------------------------------------

// UsageInput adalah isian Catat Pemakaian.
type UsageInput struct {
	Qty, Date, PenID, OfficerID, Notes string
}

// UsageResult adalah respons POST usages.
type UsageResult struct {
	ID      string
	Item    ItemRef
	Date    time.Time
	Qty     Qty
	Pen     PenRef
	Officer UserRef
	Notes   string
	Value   int64
	State   ItemState
}

// CreateUsage — POST /v1/stock-items/{id}/usages (AFMS-307). Hanya item non-pakan.
func (s *Service) CreateUsage(ctx context.Context, p *auth.Principal, itemID string, in UsageInput) (*UsageResult, error) {
	var v apperr.Validation
	qty, qok := ParseQty(in.Qty)
	if !qok || qty <= 0 {
		v.Add("qty", apperr.FieldRequired, "Jumlah dipakai wajib diisi.")
	}
	date, derr := parseDate(in.Date)
	switch {
	case in.Date == "" || derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldInvalid, "Tanggal tidak boleh melewati hari ini.")
	}
	if in.PenID == "" {
		v.Add("pen_id", apperr.FieldRequired, "Pilih kandang untuk alokasi pemakaian.")
	}
	if in.OfficerID == "" {
		v.Add("officer_id", apperr.FieldRequired, "Petugas wajib dipilih.")
	}
	notes := strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(notes) > 200 {
		v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 200 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	it, err := s.lockItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, err
	}
	if it.Kind == KindFeed {
		return nil, fieldErr(apperr.CodeValidationFailed, "Pemakaian pakan dicatat lewat Pemberian Pakan.", "item_id", apperr.FieldNotAllowed,
			"Pemakaian pakan dicatat lewat Pemberian Pakan.")
	}
	if it.Status != ItemActive {
		return nil, apperr.StateConflict("Item sudah nonaktif.")
	}
	pen, err := s.penRef(ctx, p.FarmID, in.PenID)
	if err != nil {
		return nil, err
	}
	if pen == nil {
		return nil, refNotFound("", "pen_id", "Pilih kandang untuk alokasi pemakaian.")
	}
	officer, err := s.activeUser(ctx, p.FarmID, in.OfficerID)
	if err != nil {
		return nil, err
	}
	if officer == nil {
		return nil, refNotFound("", "officer_id", "Petugas wajib dipilih.")
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "date"); err != nil {
		return nil, err
	}
	if qty > it.OnHand {
		msg := fmt.Sprintf("Stok %s tidak cukup: tersedia %s %s.", it.Name, it.OnHand, it.Unit)
		return nil, fieldErr(apperr.CodeInsufficientStock, msg, "qty", apperr.FieldTooLarge, msg)
	}
	mid := id.New()
	val := value(qty, it.Avg)
	if err := s.insertMovement(ctx, movementInsert{ID: mid, FarmID: p.FarmID, ItemID: it.ID, Type: MoveTypeUsage, SourceType: SrcUsage, SourceID: mid,
		Date: date, Qty: -qty, Value: val, PenID: pen.ID, Note: notes, ActorID: officer.ID}); err != nil {
		return nil, err
	}
	newOnHand := it.OnHand - qty
	ver, err := s.setStock(ctx, it.ID, newOnHand)
	if err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, s.q(ctx), audit.Entry{Action: "stock.usage", EntityType: "stock_item", EntityID: it.ID,
		Changes: map[string]any{"movement_id": mid, "qty": qty.String(), "pen_id": pen.ID}}); err != nil {
		return nil, internal(err)
	}
	return &UsageResult{ID: mid, Item: ItemRef{ID: it.ID, Name: it.Name, Unit: it.Unit}, Date: date, Qty: qty, Pen: *pen, Officer: *officer,
		Notes: notes, Value: val, State: s.itemState(it, newOnHand, ver)}, nil
}

// --- Hapus transaksi ----------------------------------------------------------------

// DeleteMovement — POST /v1/stock-items/{id}/delete-movement (AFMS-302). Soft delete menurut source_type.
func (s *Service) DeleteMovement(ctx context.Context, p *auth.Principal, itemID, movementID, reason string) (*ItemState, error) {
	var v apperr.Validation
	reason = strings.TrimSpace(reason)
	if movementID == "" {
		v.Add("movement_id", apperr.FieldRequired, "Transaksi tidak ditemukan.")
	}
	switch {
	case reason == "":
		v.Add("reason", apperr.FieldRequired, "Alasan wajib diisi.")
	case utf8.RuneCountInString(reason) > 200:
		v.Add("reason", apperr.FieldTooLong, "Alasan maksimal 200 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	it, err := s.lockItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, err
	}
	notFound := refNotFound("", "movement_id", "Transaksi tidak ditemukan.")
	if !validID(movementID) {
		return nil, notFound
	}
	var srcType, srcID string
	var date time.Time
	var qty int64
	var deleted bool
	err = s.q(ctx).QueryRow(ctx, `SELECT source_type, source_id, date, (qty * 1000)::bigint, deleted_at IS NOT NULL FROM stock_movements
		WHERE id = $1 AND farm_id = $2 AND item_id = $3 FOR UPDATE`, movementID, p.FarmID, itemID).Scan(&srcType, &srcID, &date, &qty, &deleted)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, notFound
		}
		return nil, internal(err)
	}
	if deleted {
		return nil, apperr.StateConflict("Transaksi sudah dihapus.")
	}
	if srcType == SrcPurchase && !p.Can(PermMasterManage) {
		return nil, apperr.Forbidden()
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "movement_id"); err != nil {
		return nil, err
	}
	switch srcType {
	case SrcPurchase:
		if err := s.deletePurchase(ctx, p, srcID, reason, "Transaksi tidak dapat dihapus"); err != nil {
			return nil, err
		}
	case SrcFeeding:
		var fid, fiid string
		if err := s.q(ctx).QueryRow(ctx, `SELECT feeding_id, id FROM feeding_items WHERE movement_id = $1`, movementID).Scan(&fid, &fiid); err != nil {
			return nil, internal(err)
		}
		if _, err := s.removeFeedingLine(ctx, p, fid, fiid, reason); err != nil {
			return nil, err
		}
	default: // usage, adjustment: balik efek terhadap saldo
		newOnHand := it.OnHand - Qty(qty)
		if newOnHand < 0 {
			return nil, apperr.Unprocessable(apperr.CodeInsufficientStock,
				fmt.Sprintf("Transaksi tidak dapat dihapus: stok %s akan menjadi minus.", it.Name))
		}
		if ok, err := s.markMovementDeleted(ctx, movementID, p.UserID, reason); err != nil {
			return nil, err
		} else if !ok {
			return nil, apperr.StateConflict("Transaksi sudah dihapus.")
		}
		if _, err := s.setStock(ctx, it.ID, newOnHand); err != nil {
			return nil, err
		}
		if err := audit.Write(ctx, s.q(ctx), audit.Entry{Action: "stock.movement.delete", EntityType: "stock_item", EntityID: it.ID,
			Changes: map[string]any{"movement_id": movementID, "source_type": srcType, "reason": reason}}); err != nil {
			return nil, internal(err)
		}
	}
	cur, err := s.getItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, err
	}
	return &ItemState{OnHand: cur.OnHand, Status: cur.StockStatus(), Version: cur.Version}, nil
}
