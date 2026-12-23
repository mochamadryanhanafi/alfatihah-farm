package opspenjualan

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/salesfee"
)

// Pesan persis §6.13.3.
const (
	msgInvNotEditable   = "Invoice yang sudah lunas atau dibatalkan tidak dapat diubah."
	msgInvAlreadyVoid   = "Invoice sudah dibatalkan."
	msgInvTotalBelowPay = "Total baru lebih kecil dari pembayaran yang sudah masuk."
)

// OptString membedakan "tidak dikirim", null, dan nilai (PATCH parsial).
type OptString struct {
	Set, Null bool
	Value     string
}

// ReviseItem adalah perubahan harga satu baris invoice.
type ReviseItem struct {
	ID        string
	UnitPrice *int64
}

// FeeInput adalah satu biaya tambahan pengganti.
type FeeInput struct {
	Kind   string
	Amount *int64
	Note   string
}

// ReviseInput adalah body PATCH /v1/invoices/{id} (revisi terbatas).
type ReviseInput struct {
	Version     *int
	Reason      string
	DueDate     OptString
	CustomerPO  OptString
	ShipDate    OptString
	ShipAddress OptString
	Items       *[]ReviseItem
	ExtraCosts  *[]FeeInput
}

type invItemRow struct {
	ID, PriceUnit string
	QtyMilli      int64
	WeightG       *int64
	UnitPrice     int64
	Subtotal      int64
}

func parseMilli(s string) int64 {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	for len(frac) < 3 {
		frac += "0"
	}
	w, _ := strconv.ParseInt(whole, 10, 64)
	f, _ := strconv.ParseInt(frac[:3], 10, 64)
	v := w*1000 + f
	if neg {
		return -v
	}
	return v
}

func roundDiv(a, b int64) int64 { return (a + b/2) / b }

// itemSubtotal: bobot × harga/kg ÷ 1000 untuk harga per kg, selain itu kuantitas × harga ÷ 1000 — dibulatkan
// setengah ke atas per baris (05 A-22). Sama dengan aturan penjualan saat invoice terbit.
func itemSubtotal(it invItemRow, price int64) int64 {
	if it.PriceUnit == "kg" && it.WeightG != nil {
		return roundDiv(*it.WeightG*price, 1000)
	}
	return roundDiv(it.QtyMilli*price, 1000)
}

func (s *Service) invoiceItems(ctx context.Context, invID string) ([]invItemRow, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT id::text, price_unit, qty::text, weight_g, unit_price, subtotal_amount FROM invoice_items WHERE invoice_id = $1 ORDER BY seq`, invID)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	var out []invItemRow
	for rows.Next() {
		var it invItemRow
		var qty string
		if err := rows.Scan(&it.ID, &it.PriceUnit, &qty, &it.WeightG, &it.UnitPrice, &it.Subtotal); err != nil {
			return nil, internalErr(err)
		}
		it.QtyMilli = parseMilli(qty)
		out = append(out, it)
	}
	return out, rows.Err()
}

type feeRow struct {
	Kind   string
	Amount int64
	Note   string
}

func (s *Service) invoiceFees(ctx context.Context, invID string) ([]feeRow, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT kind, amount, coalesce(note, '') FROM invoice_fees WHERE invoice_id = $1 ORDER BY kind`, invID)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	var out []feeRow
	for rows.Next() {
		var f feeRow
		if err := rows.Scan(&f.Kind, &f.Amount, &f.Note); err != nil {
			return nil, internalErr(err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// feeWarnings: peringatan biaya di bawah Rp 1.000 pada revisi yang sudah tersimpan (05 §5.2).
func (s *Service) feeWarnings(in ReviseInput) []httpx.Warning {
	if in.ExtraCosts == nil {
		return nil
	}
	var out []httpx.Warning
	for _, f := range *in.ExtraCosts {
		if f.Amount == nil {
			continue
		}
		if w, low := salesfee.LowWarning(f.Kind, *f.Amount, salesfee.HintTyped); low {
			out = append(out, w)
		}
	}
	return out
}

// ReviseInvoice — PATCH /v1/invoices/{id} (invoice.Revise). Revisi TERBATAS: jatuh tempo, PO, tanggal/alamat kirim,
// harga satuan baris, dan biaya tambahan. Tidak menyentuh stok/ternak. Server menghitung ulang subtotal baris,
// total, terbilang, status; baris Pendapatan sumber invoice menyesuaikan (kwitansi per pembayaran tidak berubah); revision +1.
// Mengembalikan nomor revisi baru.
func (s *Service) ReviseInvoice(ctx context.Context, p *auth.Principal, invID string, in ReviseInput) (revision, version int, err error) {
	inv, err := s.lockInvoice(ctx, p.FarmID, invID)
	if err != nil {
		return 0, 0, err
	}
	if inv.Status == "paid" || inv.Status == "cancelled" {
		return 0, 0, apperr.StateConflict(msgInvNotEditable)
	}

	var v apperr.Validation
	rsn := checkReason(&v, in.Reason, msgReasonRequired)
	// version opsional untuk invoice: InvoiceDetail (05 §4.6) tidak memuat `version`, jadi klien tak dapat mengetahuinya; bila dikirim tetap dicek (409 stale_version).
	if in.DueDate.Null {
		v.Add("due_date", apperr.FieldInvalid, "Jatuh tempo tidak valid.")
	}
	var due time.Time
	dueSet := false
	if in.DueDate.Set && !in.DueDate.Null {
		d, err := httpx.ParseDate(strings.TrimSpace(in.DueDate.Value))
		switch {
		case err != nil:
			v.Add("due_date", apperr.FieldInvalid, "Jatuh tempo tidak valid.")
		case civil(d).Before(civil(inv.InvoiceDate)):
			v.Add("due_date", apperr.FieldOutOfRange, "Jatuh tempo tidak boleh sebelum tanggal invoice.")
		default:
			due, dueSet = civil(d), true
		}
	}
	if in.CustomerPO.Set && !in.CustomerPO.Null && len([]rune(strings.TrimSpace(in.CustomerPO.Value))) > 60 {
		v.Add("customer_po", apperr.FieldTooLong, "Nomor PO terlalu panjang.")
	}
	var ship time.Time
	shipSet := false
	if in.ShipDate.Set && !in.ShipDate.Null {
		d, err := httpx.ParseDate(strings.TrimSpace(in.ShipDate.Value))
		if err != nil {
			v.Add("ship_date", apperr.FieldInvalid, "Tanggal kirim tidak valid.")
		} else {
			ship, shipSet = civil(d), true
		}
	}
	if in.ShipAddress.Set && !in.ShipAddress.Null && len([]rune(strings.TrimSpace(in.ShipAddress.Value))) > 300 {
		v.Add("ship_address", apperr.FieldTooLong, "Alamat kirim terlalu panjang.")
	}

	items, err := s.invoiceItems(ctx, inv.ID)
	if err != nil {
		return 0, 0, err
	}
	newPrice := map[string]int64{}
	if in.Items != nil {
		byID := map[string]bool{}
		for _, it := range items {
			byID[it.ID] = true
		}
		for i, ri := range *in.Items {
			f := fmt.Sprintf("items.%d.", i)
			if !validUUID(ri.ID) || !byID[ri.ID] {
				v.Add(f+"id", apperr.FieldNotFound, "Baris invoice tidak ditemukan.")
				continue
			}
			if ri.UnitPrice == nil || *ri.UnitPrice < 0 {
				v.Add(f+"unit_price", apperr.FieldTooSmall, "Harga satuan tidak boleh negatif.")
				continue
			}
			if *ri.UnitPrice > 1_000_000_000 {
				v.Add(f+"unit_price", apperr.FieldTooLarge, "Harga satuan terlalu besar.")
				continue
			}
			newPrice[ri.ID] = *ri.UnitPrice
		}
	}
	var newFees []feeRow
	if in.ExtraCosts != nil {
		seen := map[string]bool{}
		for i, f := range *in.ExtraCosts {
			fld := fmt.Sprintf("extra_costs.%d", i)
			if !salesfee.Valid(f.Kind) || f.Amount == nil || *f.Amount < 0 || *f.Amount > 1_000_000_000_000 || seen[f.Kind] || len([]rune(strings.TrimSpace(f.Note))) > 120 {
				v.Add(fld, apperr.FieldInvalid, "Biaya tambahan tidak valid.")
				continue
			}
			seen[f.Kind] = true
			if *f.Amount > 0 {
				newFees = append(newFees, feeRow{f.Kind, *f.Amount, strings.TrimSpace(f.Note)})
			}
		}
	}
	if !in.DueDate.Set && !in.CustomerPO.Set && !in.ShipDate.Set && !in.ShipAddress.Set && in.Items == nil && in.ExtraCosts == nil {
		return 0, 0, apperr.BadRequest("Tidak ada perubahan yang dikirim.")
	}
	if err := v.Err(); err != nil {
		return 0, 0, err
	}
	if in.Version != nil && *in.Version != inv.Version {
		return 0, 0, apperr.StaleVersion()
	}
	if err := s.checkPeriod(ctx, p.FarmID, inv.InvoiceDate); err != nil {
		return 0, 0, err
	}

	// Hitung ulang.
	var subtotal int64
	for i := range items {
		if pr, ok := newPrice[items[i].ID]; ok {
			items[i].UnitPrice = pr
			items[i].Subtotal = itemSubtotal(items[i], pr)
		}
		subtotal += items[i].Subtotal
	}
	extra := inv.Extra
	if in.ExtraCosts != nil {
		extra = 0
		for _, f := range newFees {
			extra += f.Amount
		}
	}
	sum, _, err := s.postedSum(ctx, inv.ID)
	if err != nil {
		return 0, 0, internalErr(err)
	}
	if subtotal+extra < sum {
		return 0, 0, apperr.Unprocessable(apperr.CodeValidationFailed, msgInvTotalBelowPay,
			apperr.Field{Field: "items", Code: apperr.FieldOutOfRange, Message: msgInvTotalBelowPay})
	}

	q := s.q(ctx)
	for _, it := range items {
		if _, ok := newPrice[it.ID]; !ok {
			continue
		}
		if _, err := q.Exec(ctx, `UPDATE invoice_items SET unit_price = $2, subtotal_amount = $3 WHERE id = $1`, it.ID, it.UnitPrice, it.Subtotal); err != nil {
			return 0, 0, internalErr(err)
		}
	}
	if in.ExtraCosts != nil {
		if _, err := q.Exec(ctx, `DELETE FROM invoice_fees WHERE invoice_id = $1`, inv.ID); err != nil {
			return 0, 0, internalErr(err)
		}
		for _, f := range newFees {
			if _, err := q.Exec(ctx, `INSERT INTO invoice_fees (id, farm_id, invoice_id, kind, amount, note) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))`,
				id.New(), p.FarmID, inv.ID, f.Kind, f.Amount, f.Note); err != nil {
				return 0, 0, internalErr(err)
			}
		}
	}
	changed := map[string]any{}
	if dueSet {
		days := int(due.Sub(civil(inv.InvoiceDate)).Hours() / 24)
		if _, err := q.Exec(ctx, `UPDATE invoices SET due_date = $2, term_days = $3 WHERE id = $1`, inv.ID, due, days); err != nil {
			return 0, 0, internalErr(err)
		}
		changed["due_date"] = map[string]any{"old": httpx.FormatDate(inv.DueDate), "new": httpx.FormatDate(due)}
	}
	if in.CustomerPO.Set {
		if _, err := q.Exec(ctx, `UPDATE invoices SET customer_po = NULLIF($2, '') WHERE id = $1`, inv.ID, strings.TrimSpace(in.CustomerPO.Value)); err != nil {
			return 0, 0, internalErr(err)
		}
		changed["customer_po"] = map[string]any{"changed": true}
	}
	if in.ShipDate.Set {
		var sd any
		if shipSet {
			sd = ship
		}
		if _, err := q.Exec(ctx, `UPDATE invoices SET ship_date = $2 WHERE id = $1`, inv.ID, sd); err != nil {
			return 0, 0, internalErr(err)
		}
		changed["ship_date"] = map[string]any{"changed": true}
	}
	if in.ShipAddress.Set {
		if _, err := q.Exec(ctx, `UPDATE invoices SET ship_address = NULLIF($2, '') WHERE id = $1`, inv.ID, strings.TrimSpace(in.ShipAddress.Value)); err != nil {
			return 0, 0, internalErr(err)
		}
		changed["ship_address"] = map[string]any{"changed": true}
	}
	if in.Items != nil || in.ExtraCosts != nil {
		changed["total_amount"] = map[string]any{"old": inv.Total, "new": subtotal + extra}
	}
	if err := s.setInvoiceMoney(ctx, inv, subtotal, extra, sum, true); err != nil {
		return 0, 0, err
	}
	inv.Total = subtotal + extra
	name, err := s.customerName(ctx, p.FarmID, inv.CustomerID)
	if err != nil {
		return 0, 0, err
	}
	if err := s.repostRevenue(ctx, p.FarmID, inv, name); err != nil {
		return 0, 0, err
	}
	if err := s.auditAction(ctx, "invoice.update", "invoice", inv.ID, inv.Number, rsn, changed); err != nil {
		return 0, 0, err
	}
	return inv.Revision + 1, inv.Version + 1, nil
}

// VoidInvoice — POST /v1/invoices/{id}/void (invoice.Void). Invoice → cancelled + blok pembatalan; kwitansi → batal;
// Pendapatan sumber invoice → void; piutang customer dihitung ulang (turunan); completion_state SO → no_invoice.
// TIDAK membatalkan SO, nota timbang, surat jalan, atau pengiriman (WA-18).
func (s *Service) VoidInvoice(ctx context.Context, p *auth.Principal, invID, reason string, version *int) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	// version opsional (lihat ReviseInvoice).
	if err := v.Err(); err != nil {
		return err
	}
	inv, err := s.lockInvoice(ctx, p.FarmID, invID)
	if err != nil {
		return err
	}
	if inv.Status == "cancelled" {
		return apperr.StateConflict(msgInvAlreadyVoid)
	}
	if _, n, err := s.postedSum(ctx, inv.ID); err != nil {
		return internalErr(err)
	} else if n > 0 {
		return apperr.StateConflict(msgSOPaid)
	}
	if version != nil && *version != inv.Version {
		return apperr.StaleVersion()
	}
	if err := s.checkPeriod(ctx, p.FarmID, inv.InvoiceDate); err != nil {
		return err
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `UPDATE invoices SET status = 'cancelled', cancelled_by = $2, cancelled_at = $3, cancel_reason = $4, version = version + 1, updated_at = now() WHERE id = $1`,
		inv.ID, p.UserID, s.now(), rsn); err != nil {
		return internalErr(err)
	}
	if _, err := q.Exec(ctx, `UPDATE receipts SET is_void = true, void_reason = $2, voided_at = now() WHERE invoice_id = $1 AND NOT is_void`, inv.ID, rsn); err != nil {
		return internalErr(err)
	}
	if err := s.voidRevenue(ctx, p.FarmID, inv); err != nil {
		return err
	}
	if err := s.auditAction(ctx, "invoice.void", "invoice", inv.ID, inv.Number, rsn, statusChange(inv.Status, "cancelled")); err != nil {
		return err
	}
	return s.notice(ctx, p.FarmID, "invoice_voided", "Invoice dibatalkan", "Invoice "+inv.Number+" dibatalkan.", "invoice.view", "AFMS-510", inv.ID)
}

// IsNoRows dipakai paket lain di berkas ini; menjaga impor db tetap dipakai.
var _ = db.IsNoRows
