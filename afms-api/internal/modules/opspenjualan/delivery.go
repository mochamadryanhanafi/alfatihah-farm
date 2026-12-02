package opspenjualan

import (
	"context"
	"errors"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

const (
	msgDNAlreadyVoid     = "Surat jalan sudah dibatalkan."
	msgShipAlreadyCancel = "Pengiriman sudah dibatalkan."
	msgShipReceived      = "Pengiriman yang sudah diterima tidak dapat dibatalkan."
)

type dnRow struct {
	ID, Number, Status, SalesOrderID string
	Date                             time.Time
}

func (s *Service) lockDeliveryNote(ctx context.Context, farmID, dnID string) (*dnRow, error) {
	if !validUUID(dnID) {
		return nil, apperr.NotFound()
	}
	var d dnRow
	err := s.q(ctx).QueryRow(ctx, `SELECT id::text, number, status, coalesce(sales_order_id::text, ''), date FROM delivery_notes WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, dnID).
		Scan(&d.ID, &d.Number, &d.Status, &d.SalesOrderID, &d.Date)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &d, nil
}

// VoidDeliveryNote — POST /v1/delivery-notes/{id}/void (deliverynote.Void). issued → void; pengiriman harus belum
// berangkat; pengiriman → cancelled; barang dilepas (dapat dimasukkan ke surat jalan baru); completion_state SO →
// not_delivered (turunan).
func (s *Service) VoidDeliveryNote(ctx context.Context, p *auth.Principal, dnID, reason string) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	if err := v.Err(); err != nil {
		return err
	}
	d, err := s.lockDeliveryNote(ctx, p.FarmID, dnID)
	if err != nil {
		return err
	}
	if d.Status == "void" {
		return apperr.StateConflict(msgDNAlreadyVoid)
	}
	var shStatus string
	if err := s.q(ctx).QueryRow(ctx, `SELECT status FROM shipments WHERE delivery_note_id = $1 FOR UPDATE`, d.ID).Scan(&shStatus); err != nil && !db.IsNoRows(err) {
		return internalErr(err)
	}
	if shStatus != "" && shStatus != "not_departed" {
		return apperr.StateConflict(msgShipmentDeparted)
	}
	if err := s.checkPeriod(ctx, p.FarmID, d.Date); err != nil {
		return err
	}
	if err := s.voidDeliveryNoteRows(ctx, p, d.ID, d.Number, rsn, s.now()); err != nil {
		return err
	}
	return s.notice(ctx, p.FarmID, "delivery_note_voided", "Surat jalan dibatalkan", "Surat jalan "+d.Number+" dibatalkan.", "sales.view", "AFMS-515", d.ID)
}

// CancelShipment — POST /v1/shipments/{id}/cancel (shipment.Cancel). not_departed atau in_transit → cancelled;
// received/completed/cancelled → 409. Surat jalan → void. Bila in_transit (barang dianggap sudah keluar saat
// berangkat): ternak dikembalikan `active` di lokasi terakhirnya (catatan KELUAR dihapus), karkas dikembalikan ke
// cold storage, bobot stok produk dikembalikan (kartu stok mencatat pembatalan), reservasi SO dipulihkan, SO shipped →
// processing (completion_state not_delivered).
func (s *Service) CancelShipment(ctx context.Context, p *auth.Principal, shID, reason string) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	if err := v.Err(); err != nil {
		return err
	}
	if !validUUID(shID) {
		return apperr.NotFound()
	}
	q := s.q(ctx)
	var dnID string
	if err := q.QueryRow(ctx, `SELECT delivery_note_id::text FROM shipments WHERE farm_id = $1 AND id = $2`, p.FarmID, shID).Scan(&dnID); err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	dn, err := s.lockDeliveryNote(ctx, p.FarmID, dnID)
	if err != nil {
		return err
	}
	var status, number string
	var departed *time.Time
	if err := q.QueryRow(ctx, `SELECT status, coalesce(number, ''), departed_at FROM shipments WHERE id = $1 FOR UPDATE`, shID).Scan(&status, &number, &departed); err != nil {
		return internalErr(err)
	}
	switch status {
	case "cancelled":
		return apperr.StateConflict(msgShipAlreadyCancel)
	case "received", "completed":
		return apperr.StateConflict(msgShipReceived)
	}
	at := dn.Date
	if departed != nil {
		at = civil(departed.In(httpx.Jakarta))
	}
	if err := s.checkPeriod(ctx, p.FarmID, at); err != nil {
		return err
	}
	now := s.now()
	if status == "in_transit" {
		if err := s.reverseDeparture(ctx, p, dn, number, now); err != nil {
			return err
		}
	}
	if err := s.voidDeliveryNoteRows(ctx, p, dn.ID, dn.Number, rsn, now); err != nil {
		return err
	}
	if err := s.auditAction(ctx, "shipment.cancel", "shipment", shID, firstNonEmpty(number, dn.Number), rsn, statusChange(status, "cancelled")); err != nil {
		return err
	}
	return s.notice(ctx, p.FarmID, "shipment_cancelled", "Pengiriman dibatalkan", "Pengiriman "+firstNonEmpty(number, dn.Number)+" dibatalkan.", "shipment.view", "AFMS-520", shID)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type dnItemRow struct {
	SourceType, LivestockID, StockID, CarcassID string
}

// reverseDeparture membalik efek "berangkat": ternak, karkas, stok produk, reservasi, status SO.
func (s *Service) reverseDeparture(ctx context.Context, p *auth.Principal, dn *dnRow, shNumber string, now time.Time) error {
	q := s.q(ctx)
	rows, err := q.Query(ctx, `SELECT source_type, coalesce(livestock_id::text, ''), coalesce(stock_id::text, ''), coalesce(carcass_id::text, '')
		FROM delivery_note_items WHERE delivery_note_id = $1 ORDER BY seq`, dn.ID)
	if err != nil {
		return internalErr(err)
	}
	var items []dnItemRow
	for rows.Next() {
		var it dnItemRow
		if err := rows.Scan(&it.SourceType, &it.LivestockID, &it.StockID, &it.CarcassID); err != nil {
			rows.Close()
			return internalErr(err)
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	soNumber := ""
	if dn.SalesOrderID != "" {
		if err := q.QueryRow(ctx, `SELECT number FROM sales_orders WHERE id = $1`, dn.SalesOrderID).Scan(&soNumber); err != nil && !db.IsNoRows(err) {
			return internalErr(err)
		}
	}
	ref := gudang.StockRef{Type: "delivery_note", ID: dn.ID, Number: dn.Number}
	if dn.SalesOrderID != "" {
		ref = gudang.StockRef{Type: "sales_order", ID: dn.SalesOrderID, Number: soNumber}
	}
	for _, it := range items {
		switch it.SourceType {
		case "livestock":
			if s.deps.Ternak == nil || it.LivestockID == "" {
				continue
			}
			if _, err := s.deps.Ternak.ReverseSaleExit(ctx, p.FarmID, it.LivestockID, "Pengiriman "+shNumber); err != nil {
				return err
			}
		case "product":
			if it.StockID == "" {
				continue
			}
			if err := s.returnStock(ctx, p, it.StockID, "Pengiriman "+dn.Number, "Pembatalan pengiriman "+dn.Number, ref, now); err != nil {
				return err
			}
		case "carcass":
			if it.CarcassID == "" || s.deps.Gudang == nil {
				continue
			}
			if err := s.returnCarcass(ctx, p, it.CarcassID, shNumber, now); err != nil {
				return err
			}
		}
	}
	if dn.SalesOrderID != "" {
		if _, err := q.Exec(ctx, `UPDATE sales_orders SET status = 'processing', version = version + 1, updated_at = now() WHERE id = $1 AND status = 'shipped'`, dn.SalesOrderID); err != nil {
			return internalErr(err)
		}
		if err := s.rereserve(ctx, p.FarmID, dn.SalesOrderID, soNumber); err != nil {
			return err
		}
	}
	return nil
}

// returnStock mengembalikan bobot (dan jumlah) yang dikeluarkan oleh pengiriman (kartu stok bercatatan consumeNote).
// Idempoten: bila kartu stok sudah memuat returnNote, tidak melakukan apa-apa.
func (s *Service) returnStock(ctx context.Context, p *auth.Principal, stockID, consumeNote, returnNote string, ref gudang.StockRef, now time.Time) error {
	if s.deps.Gudang == nil {
		return nil
	}
	q := s.q(ctx)
	var done int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM product_movements WHERE farm_id = $1 AND product_stock_id = $2 AND type = 'shipment' AND weight_delta_g > 0 AND note = $3`,
		p.FarmID, stockID, returnNote).Scan(&done); err != nil {
		return internalErr(err)
	}
	if done > 0 {
		return nil
	}
	var weight int64
	var qty string
	if err := q.QueryRow(ctx, `SELECT coalesce(sum(-weight_delta_g), 0)::bigint, coalesce(sum(-qty_delta), 0)::text FROM product_movements
		WHERE farm_id = $1 AND product_stock_id = $2 AND type = 'shipment' AND weight_delta_g < 0 AND note = $3`, p.FarmID, stockID, consumeNote).Scan(&weight, &qty); err != nil {
		return internalErr(err)
	}
	if weight <= 0 {
		return nil
	}
	in := gudang.ReturnInput{FarmID: p.FarmID, StockID: stockID, Ref: ref, Qty: qty, WeightG: weight, At: now, ActorID: p.UserID, ActorName: p.Name, Note: returnNote}
	if _, err := s.deps.Gudang.Inventory().Return(ctx, in); err != nil {
		return err
	}
	return nil
}

// returnCarcass mengembalikan karkas utuh yang dikirim: bobot ke stok produk asalnya (bila ada) + status karkas.
func (s *Service) returnCarcass(ctx context.Context, p *auth.Principal, carcassID, shNumber string, now time.Time) error {
	q := s.q(ctx)
	var number string
	var stockID *string
	if err := q.QueryRow(ctx, `SELECT number, product_stock_id::text FROM carcasses WHERE farm_id = $1 AND id = $2`, p.FarmID, carcassID).Scan(&number, &stockID); err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	if stockID != nil {
		consume := "Pengiriman karkas " + number + " (" + shNumber + ")"
		ref := gudang.StockRef{Type: "carcass_sale", ID: carcassID, Number: shNumber}
		if err := s.returnStock(ctx, p, *stockID, consume, "Pembatalan pengiriman karkas "+number+" ("+shNumber+")", ref, now); err != nil {
			return err
		}
	}
	if _, err := s.deps.Gudang.Inventory().UnshipCarcass(ctx, p.FarmID, carcassID); err != nil {
		return err
	}
	return nil
}

// rereserve memesan lagi stok produk berbobot milik SO (SO kembali processing setelah pengiriman dibatalkan).
// Kekurangan stok tidak menggagalkan pembatalan (stok sudah dikembalikan; reservasi bisa dipulihkan saat surat
// jalan baru dibuat).
func (s *Service) rereserve(ctx context.Context, farmID, soID, soNumber string) error {
	if s.deps.Gudang == nil {
		return nil
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT stock_id::text, coalesce(sum(weight_g), 0)::bigint FROM sales_order_items
		WHERE farm_id = $1 AND sales_order_id = $2 AND is_active AND item_type = 'product_weight' AND stock_id IS NOT NULL GROUP BY stock_id ORDER BY stock_id`, farmID, soID)
	if err != nil {
		return internalErr(err)
	}
	type res struct {
		stock  string
		weight int64
	}
	var list []res
	for rows.Next() {
		var r res
		if err := rows.Scan(&r.stock, &r.weight); err != nil {
			rows.Close()
			return internalErr(err)
		}
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	for _, r := range list {
		err := s.deps.Gudang.Inventory().Reserve(ctx, farmID, r.stock, gudang.StockRef{Type: "sales_order", ID: soID, Number: soNumber}, "0", r.weight)
		if err != nil {
			var ae *apperr.Error
			if errors.As(err, &ae) && (ae.Code == apperr.CodeInsufficientStock || ae.Code == apperr.CodeStateConflict) {
				continue
			}
			return err
		}
	}
	return nil
}
