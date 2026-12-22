package opspenjualan

import (
	"context"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// Pesan persis §6.13.1.
const (
	msgSOShippedOrDone   = "Sales order yang sudah dikirim atau selesai tidak dapat dibatalkan."
	msgSOAlreadyCanceled = "Sales order sudah dibatalkan."
	msgSOPaid            = "Invoice sudah menerima pembayaran. Batalkan pembayaran terlebih dahulu."
	msgShipmentDeparted  = "Pengiriman sudah berangkat. Batalkan pengiriman terlebih dahulu."
	msgSODeleteOnlyDraft = "Hanya sales order draft yang dapat dihapus. Batalkan sales order yang sudah diajukan."
)

// releaseSOReservations melepas semua reservasi stok produk milik SO (reservasi dibuat saat submit; bila SO diproses
// lalu dibatalkan, tanpa ini stok tetap tampil "Dipesan" di Gudang). Tak ada galat bila tak ada.
func (s *Service) releaseSOReservations(ctx context.Context, farmID, soID string) error {
	if s.deps.Gudang == nil {
		return nil
	}
	return s.deps.Gudang.Inventory().Release(ctx, farmID, gudang.StockRef{Type: "sales_order", ID: soID}, "")
}

type derivedDoc struct {
	ID, Number string
	Date       time.Time
	Status     string // status pengiriman (surat jalan)
}

// CancelSalesOrder — POST /v1/sales-orders/{id}/cancel (salesorder.Cancel).
//
//	draft/proposed → cancelled (kunci ternak/karkas lepas lewat trigger; reservasi dilepas).
//	processing     → kaskade: invoice → cancelled, kwitansi → batal, Pendapatan sumber invoice → void, nota timbang →
//	                 cancelled, surat jalan → void + pengiriman → cancelled; reservasi stok dilepas.
//	shipped/completed/cancelled → 409.
func (s *Service) CancelSalesOrder(ctx context.Context, p *auth.Principal, soID, reason string, version *int) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	checkVersion(&v, version)
	if err := v.Err(); err != nil {
		return err
	}
	so, err := s.lockSO(ctx, p.FarmID, soID)
	if err != nil {
		return err
	}
	switch so.Status {
	case "cancelled":
		return apperr.StateConflict(msgSOAlreadyCanceled)
	case "shipped", "completed":
		return apperr.StateConflict(msgSOShippedOrDone)
	}
	if *version != so.Version {
		return apperr.StaleVersion()
	}

	if so.Status == "processing" {
		if err := s.cascadeCancel(ctx, p, so, rsn); err != nil {
			return err
		}
	}
	if err := s.releaseSOReservations(ctx, p.FarmID, so.ID); err != nil {
		return err
	}
	now := s.now()
	if _, err := s.q(ctx).Exec(ctx, `UPDATE sales_orders SET status = 'cancelled', cancelled_at = $2, cancelled_by = $3, cancel_reason = $4,
			version = version + 1, updated_at = now() WHERE id = $1`, so.ID, now, p.UserID, rsn); err != nil {
		return internalErr(err)
	}
	if err := s.auditAction(ctx, "sales_order.cancel", "sales_order", so.ID, so.Number, rsn, statusChange(so.Status, "cancelled")); err != nil {
		return err
	}
	return s.notice(ctx, p.FarmID, "sales_order_cancelled", "Sales order dibatalkan", "Sales order "+so.Number+" dibatalkan.", "sales.view", "AFMS-506", so.ID)
}

// cascadeCancel membatalkan dokumen turunan SO berstatus processing. Seluruh syarat & periode diperiksa dulu agar
// 409/422 terjadi sebelum ada yang berubah (transaksi juga dibatalkan router bila galat).
func (s *Service) cascadeCancel(ctx context.Context, p *auth.Principal, so *soRow, rsn string) error {
	q := s.q(ctx)
	// --- baca & kunci ---
	rows, err := q.Query(ctx, `SELECT `+invCols+` FROM invoices i WHERE i.farm_id = $1 AND i.sales_order_id = $2 AND i.status <> 'cancelled' ORDER BY i.id FOR UPDATE`, p.FarmID, so.ID)
	if err != nil {
		return internalErr(err)
	}
	var invs []*invRow
	for rows.Next() {
		i, err := scanInv(rows)
		if err != nil {
			rows.Close()
			return internalErr(err)
		}
		invs = append(invs, i)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	for _, i := range invs {
		_, n, err := s.postedSum(ctx, i.ID)
		if err != nil {
			return internalErr(err)
		}
		if n > 0 {
			return apperr.StateConflict(msgSOPaid)
		}
	}
	rows, err = q.Query(ctx, `SELECT dn.id::text, dn.number, dn.date, coalesce(sh.status, '')
		FROM delivery_notes dn LEFT JOIN shipments sh ON sh.delivery_note_id = dn.id
		WHERE dn.farm_id = $1 AND dn.status = 'issued' AND (dn.sales_order_id = $2 OR dn.invoice_id IN (SELECT id FROM invoices WHERE sales_order_id = $2))
		ORDER BY dn.id FOR UPDATE OF dn`, p.FarmID, so.ID)
	if err != nil {
		return internalErr(err)
	}
	var dns []derivedDoc
	for rows.Next() {
		var d derivedDoc
		if err := rows.Scan(&d.ID, &d.Number, &d.Date, &d.Status); err != nil {
			rows.Close()
			return internalErr(err)
		}
		dns = append(dns, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	for _, d := range dns {
		if d.Status != "" && d.Status != "not_departed" && d.Status != "cancelled" {
			return apperr.StateConflict(msgShipmentDeparted)
		}
	}
	rows, err = q.Query(ctx, `SELECT id::text, number, date, '' FROM weigh_notes WHERE farm_id = $1 AND sales_order_id = $2 AND status <> 'cancelled' ORDER BY id FOR UPDATE`, p.FarmID, so.ID)
	if err != nil {
		return internalErr(err)
	}
	var wns []derivedDoc
	for rows.Next() {
		var d derivedDoc
		if err := rows.Scan(&d.ID, &d.Number, &d.Date, &d.Status); err != nil {
			rows.Close()
			return internalErr(err)
		}
		wns = append(wns, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	var dates []time.Time
	for _, i := range invs {
		dates = append(dates, i.InvoiceDate)
	}
	for _, d := range dns {
		dates = append(dates, d.Date)
	}
	for _, d := range wns {
		dates = append(dates, d.Date)
	}
	if err := s.checkPeriods(ctx, p.FarmID, dates...); err != nil {
		return err
	}

	// --- terapkan (urutan: invoice dulu karena trigger nota timbang melarang membatalkan nota berinvoice aktif) ---
	now := s.now()
	for _, i := range invs {
		if _, err := q.Exec(ctx, `UPDATE invoices SET status = 'cancelled', cancelled_by = $2, cancelled_at = $3, cancel_reason = $4, version = version + 1, updated_at = now() WHERE id = $1`,
			i.ID, p.UserID, now, rsn); err != nil {
			return internalErr(err)
		}
		if _, err := q.Exec(ctx, `UPDATE receipts SET is_void = true, void_reason = $2, voided_at = now() WHERE invoice_id = $1 AND NOT is_void`, i.ID, rsn); err != nil {
			return internalErr(err)
		}
		if err := s.voidRevenue(ctx, p.FarmID, i); err != nil {
			return err
		}
		if err := s.auditAction(ctx, "invoice.cancel", "invoice", i.ID, i.Number, rsn, statusChange(i.Status, "cancelled")); err != nil {
			return err
		}
	}
	for _, d := range wns {
		if _, err := q.Exec(ctx, `UPDATE weigh_notes SET status = 'cancelled', cancelled_at = $2, cancelled_by = $3, cancel_reason = $4 WHERE id = $1`, d.ID, now, p.UserID, rsn); err != nil {
			return internalErr(err)
		}
		if err := s.auditAction(ctx, "weigh_note.cancel", "weigh_note", d.ID, d.Number, rsn, statusChange("completed", "cancelled")); err != nil {
			return err
		}
	}
	for _, d := range dns {
		if err := s.voidDeliveryNoteRows(ctx, p, d.ID, d.Number, rsn, now); err != nil {
			return err
		}
	}
	return nil
}

// voidDeliveryNoteRows: surat jalan → void dan pengiriman → cancelled (pengiriman belum berangkat).
func (s *Service) voidDeliveryNoteRows(ctx context.Context, p *auth.Principal, dnID, dnNumber, rsn string, now time.Time) error {
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `UPDATE delivery_notes SET status = 'void', void_reason = $2, voided_at = $3, voided_by = $4 WHERE id = $1`, dnID, rsn, now, p.UserID); err != nil {
		return internalErr(err)
	}
	if _, err := q.Exec(ctx, `UPDATE shipments SET status = 'cancelled', cancelled_at = $2, cancelled_by = $3, cancel_reason = $4 WHERE delivery_note_id = $1 AND status <> 'cancelled'`,
		dnID, now, p.UserID, rsn); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "delivery_note.void", "delivery_note", dnID, dnNumber, rsn, statusChange("issued", "void"))
}

// DeleteDraftSalesOrder — DELETE /v1/sales-orders/{id} (salesorder.DeleteDraft). Hanya status draft tanpa dokumen
// turunan. Baris SO, biaya, dan lampiran chiller dihapus (bukan "hapus lunak": tidak ada rujukan lain pada draft);
// nomor tidak dipakai ulang (urutan docseq tidak mundur) dan jejaknya tinggal di Audit Trail. Kunci ternak lepas
// karena barisnya hilang.
func (s *Service) DeleteDraftSalesOrder(ctx context.Context, p *auth.Principal, soID string, version *int) error {
	so, err := s.lockSO(ctx, p.FarmID, soID)
	if err != nil {
		return err
	}
	if so.Status != "draft" {
		return apperr.StateConflict(msgSODeleteOnlyDraft)
	}
	if version != nil && *version != so.Version {
		return apperr.StaleVersion()
	}
	q := s.q(ctx)
	var n int
	if err := q.QueryRow(ctx, `SELECT (SELECT count(*) FROM weigh_notes WHERE sales_order_id = $1) + (SELECT count(*) FROM invoices WHERE sales_order_id = $1)
		+ (SELECT count(*) FROM delivery_notes WHERE sales_order_id = $1)`, so.ID).Scan(&n); err != nil {
		return internalErr(err)
	}
	if n > 0 {
		return apperr.StateConflict(msgSODeleteOnlyDraft)
	}
	if err := s.releaseSOReservations(ctx, p.FarmID, so.ID); err != nil {
		return err
	}
	for _, sql := range []string{
		`DELETE FROM sales_order_chiller_details WHERE sales_order_id = $1`,
		`DELETE FROM sales_order_fees WHERE sales_order_id = $1`,
		`DELETE FROM sales_order_items WHERE sales_order_id = $1`,
		`DELETE FROM sales_orders WHERE id = $1`,
	} {
		if _, err := q.Exec(ctx, sql, so.ID); err != nil {
			return internalErr(err)
		}
	}
	return s.auditAction(ctx, "sales_order.delete", "sales_order", so.ID, so.Number, "", statusChange("draft", "deleted"))
}
