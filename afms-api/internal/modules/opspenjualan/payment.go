package opspenjualan

import (
	"context"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// VoidPayment — POST /v1/payments/{id}/void (payment.Void). posted → void; invoice dihitung ulang (paid_amount,
// overpaid, status dasar; overdue tetap turunan), kwitansi mengikuti invoice (status turunan), piutang customer naik.
// Pendapatan diakui saat invoice terbit (basis akrual), jadi pembayaran tidak punya baris Pendapatan sendiri yang
// perlu dibalik. Bukti bayar tetap tersimpan. Kunci: invoice DULU, baru pembayaran (urutan sama dengan CreatePayment
// agar tidak deadlock).
func (s *Service) VoidPayment(ctx context.Context, p *auth.Principal, payID, reason string) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	if err := v.Err(); err != nil {
		return err
	}
	if !validUUID(payID) {
		return apperr.NotFound()
	}
	var invID string
	if err := s.q(ctx).QueryRow(ctx, `SELECT invoice_id::text FROM payments WHERE farm_id = $1 AND id = $2`, p.FarmID, payID).Scan(&invID); err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	inv, err := s.lockInvoice(ctx, p.FarmID, invID)
	if err != nil {
		return err
	}
	var number, status string
	var date time.Time
	if err := s.q(ctx).QueryRow(ctx, `SELECT number, status, payment_date FROM payments WHERE farm_id = $1 AND id = $2 FOR UPDATE`, p.FarmID, payID).Scan(&number, &status, &date); err != nil {
		return internalErr(err)
	}
	if status == "void" {
		return apperr.StateConflict("Pembayaran sudah dibatalkan.")
	}
	if err := s.checkPeriod(ctx, p.FarmID, date); err != nil {
		return err
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `UPDATE payments SET status = 'void', void_reason = $2, voided_at = $3, voided_by = $4 WHERE id = $1`, payID, rsn, s.now(), p.UserID); err != nil {
		return internalErr(err)
	}
	// Kwitansi milik pembayaran ini ikut batal (05 §3); kwitansi pembayaran lain tidak berubah.
	if _, err := q.Exec(ctx, `UPDATE receipts SET is_void = true, void_reason = $2, voided_at = $3 WHERE farm_id = $4 AND payment_id = $1 AND NOT is_void`,
		payID, rsn, s.now(), p.FarmID); err != nil {
		return internalErr(err)
	}
	sum, _, err := s.postedSum(ctx, inv.ID)
	if err != nil {
		return internalErr(err)
	}
	paid, over, st := paidState(inv.Total, sum)
	if inv.Status != "cancelled" {
		if _, err := q.Exec(ctx, `UPDATE invoices SET paid_amount = $2, overpaid_amount = $3, status = $4, version = version + 1, updated_at = now() WHERE id = $1`,
			inv.ID, paid, over, st); err != nil {
			return internalErr(err)
		}
	}
	if err := s.auditAction(ctx, "payment.void", "payment", payID, number, rsn, statusChange("posted", "void")); err != nil {
		return err
	}
	return s.notice(ctx, p.FarmID, "payment_voided", "Pembayaran dibatalkan", "Pembayaran "+number+" untuk invoice "+inv.Number+" dibatalkan.", "payment.view", "AFMS-518", payID)
}
