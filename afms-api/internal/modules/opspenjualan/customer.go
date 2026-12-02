package opspenjualan

import (
	"context"
	"net/http"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// CodeInUse adalah error.code 409 untuk sumber daya yang sudah dipakai transaksi (§6.13.7).
const CodeInUse apperr.Code = "in_use"

const msgCustomerInUse = "Customer sudah punya transaksi. Nonaktifkan, jangan dihapus."

// DeleteCustomer — DELETE /v1/customers/{id} (customer.Delete). Customer yang PERNAH punya transaksi apa pun (SO
// termasuk draft/batal, nota timbang, invoice, kwitansi, pembayaran, surat jalan, ternak keluar, catatan jasa lama)
// → 409 in_use. Tanpa transaksi → dihapus (tidak ada rujukan lain, jadi tidak perlu hapus lunak) dan dicatat di
// Audit Trail. Nonaktifkan = PATCH is_active=false (modul penjualan).
func (s *Service) DeleteCustomer(ctx context.Context, p *auth.Principal, customerID string, version *int) error {
	if !validUUID(customerID) {
		return apperr.NotFound()
	}
	q := s.q(ctx)
	var ver int
	if err := q.QueryRow(ctx, `SELECT version FROM customers WHERE farm_id = $1 AND id = $2 FOR UPDATE`, p.FarmID, customerID).Scan(&ver); err != nil {
		if db.IsNoRows(err) {
			return apperr.NotFound()
		}
		return internalErr(err)
	}
	if version != nil && *version != ver {
		return apperr.StaleVersion()
	}
	var n int
	if err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM sales_orders WHERE customer_id = $1) + (SELECT count(*) FROM weigh_notes WHERE customer_id = $1)
		+ (SELECT count(*) FROM invoices WHERE customer_id = $1) + (SELECT count(*) FROM payments WHERE customer_id = $1)
		+ (SELECT count(*) FROM delivery_notes WHERE customer_id = $1) + (SELECT count(*) FROM legacy_service_notes WHERE customer_id = $1)
		+ (SELECT count(*) FROM livestock_exits WHERE customer_id = $1)`, customerID).Scan(&n); err != nil {
		return internalErr(err)
	}
	if n > 0 {
		return &apperr.Error{Status: http.StatusConflict, Code: CodeInUse, Message: msgCustomerInUse}
	}
	if _, err := q.Exec(ctx, `DELETE FROM customers WHERE id = $1`, customerID); err != nil {
		if pe := db.PgError(err); pe != nil && pe.Code == db.CodeForeignKeyViolation {
			return &apperr.Error{Status: http.StatusConflict, Code: CodeInUse, Message: msgCustomerInUse}
		}
		return internalErr(err)
	}
	return s.auditAction(ctx, "customer.delete", "customer", customerID, "", "", nil)
}
