package opspenjualan

import (
	"context"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Pesan persis §6.15.
const (
	msgExpenseSystem  = "Biaya Sistem hanya dapat dikoreksi dari transaksi sumbernya."
	msgExpenseAlready = "Biaya sudah dibatalkan."
	msgRevenueInvoice = "Pendapatan dari invoice dikoreksi lewat invoice."
	msgRevenueSystem  = "Pendapatan koreksi (Adjustment) tidak dapat dibatalkan."
	msgRevenueAlready = "Pendapatan sudah dibatalkan."
)

// VoidExpense — POST /v1/expenses/{id}/void (expense.Void; izin rute finance.void + finance.view di handler).
// Hanya source=manual dan status=posted. status=void, void_reason, voided_at; keluar dari semua total (penjumlah
// membaca status posted); nomor tetap. Biaya sistem (source=system) dikoreksi dari transaksi sumbernya, bukan di sini
// (expense.VoidSystem dipanggil modul sumber). Koreksi pada periode closed = Adjustment.
func (s *Service) VoidExpense(ctx context.Context, p *auth.Principal, expenseID, reason string, version *int) error {
	if !p.Can(permFinanceView) {
		return apperr.Forbidden()
	}
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	checkVersion(&v, version)
	if err := v.Err(); err != nil {
		return err
	}
	if !validUUID(expenseID) {
		return apperr.NotFound()
	}
	var number, status, source string
	var date time.Time
	var ver int
	err := s.q(ctx).QueryRow(ctx, `SELECT number, status, source, date, version FROM expenses WHERE farm_id = $1 AND id = $2 FOR UPDATE`, p.FarmID, expenseID).
		Scan(&number, &status, &source, &date, &ver)
	if err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	switch {
	case source == "system":
		return apperr.StateConflict(msgExpenseSystem)
	case status == "void":
		return apperr.StateConflict(msgExpenseAlready)
	}
	if *version != ver {
		return apperr.StaleVersion()
	}
	if err := s.checkPeriod(ctx, p.FarmID, date); err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE expenses SET status = 'void', void_reason = $2, voided_at = $3, version = version + 1, updated_at = now() WHERE id = $1`,
		expenseID, rsn, s.now()); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "expense.void", "expense", expenseID, number, rsn, statusChange("posted", "void"))
}

// VoidRevenue — POST /v1/revenues/{id}/void (revenue.Void; finance.void + finance.view). Hanya source=manual (data
// lama) dan status=posted; pendapatan sumber invoice dikoreksi lewat invoice (void invoice).
func (s *Service) VoidRevenue(ctx context.Context, p *auth.Principal, revID, reason string) error {
	if !p.Can(permFinanceView) {
		return apperr.Forbidden()
	}
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	if err := v.Err(); err != nil {
		return err
	}
	if !validUUID(revID) {
		return apperr.NotFound()
	}
	var number, status, source string
	var date time.Time
	err := s.q(ctx).QueryRow(ctx, `SELECT number, status, source, date FROM revenues WHERE farm_id = $1 AND id = $2 FOR UPDATE`, p.FarmID, revID).
		Scan(&number, &status, &source, &date)
	if err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	switch {
	case source == "invoice":
		return apperr.StateConflict(msgRevenueInvoice)
	case source != "manual":
		return apperr.StateConflict(msgRevenueSystem)
	case status == "void":
		return apperr.StateConflict(msgRevenueAlready)
	}
	if err := s.checkPeriod(ctx, p.FarmID, date); err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE revenues SET status = 'void', void_reason = $2, voided_at = $3, updated_at = now() WHERE id = $1`, revID, rsn, s.now()); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "revenue.void", "revenue", revID, number, rsn, statusChange("posted", "void"))
}

// RevenueView adalah Revenue (06 §4.2) + alasan void, dibaca setelah void (GET /v1/revenues/{id} tidak ada di desain).
type RevenueView struct {
	ID, Number, Status, PartyName, CategoryName, Description string
	Date                                                     time.Time
	Total                                                    int64
	Source, InvoiceID, InvoiceNumber, VoidReason             string
}

// GetRevenue membaca satu pendapatan farm ini (nil → 404).
func (s *Service) GetRevenue(ctx context.Context, farmID, revID string) (*RevenueView, error) {
	if !validUUID(revID) {
		return nil, apperr.NotFound()
	}
	var v RevenueView
	err := s.q(ctx).QueryRow(ctx, `SELECT id::text, number, date, status, party_name, category_name, coalesce(description, ''), total_amount, source,
			coalesce(invoice_id::text, ''), coalesce(invoice_number, ''), coalesce(void_reason, '')
		FROM revenues WHERE farm_id = $1 AND id = $2`, farmID, revID).
		Scan(&v.ID, &v.Number, &v.Date, &v.Status, &v.PartyName, &v.CategoryName, &v.Description, &v.Total, &v.Source, &v.InvoiceID, &v.InvoiceNumber, &v.VoidReason)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &v, nil
}
