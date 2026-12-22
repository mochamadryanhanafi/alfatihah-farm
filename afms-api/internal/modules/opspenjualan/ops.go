// Package opspenjualan adalah ORKESTRATOR TULIS lintas domain untuk aksi pembatalan/void/hapus-draft/revisi
// penjualan dan void biaya/pendapatan manual (docs/endpoints/07-web-admin.md §6.13 dan §6.15).
//
// Aturan inti:
//   - Satu transaksi permintaan (router membuka & membatalkannya): kaskade dokumen (SO → nota timbang → invoice →
//     kwitansi → surat jalan → pengiriman), pemulihan stok/reservasi/karkas/ternak, pembalikan pendapatan, audit.
//     Galat di tengah jalan → TIDAK ada yang berubah.
//   - Dokumen yang dibalik dikunci `FOR UPDATE` lebih dulu (urutan: SO → invoice → pembayaran → nota → surat jalan →
//     pengiriman) agar dua pembatalan paralel berurutan dan yang kedua melihat status terbaru (409).
//   - Periode tertutup (`period.IsClosed`) menolak seluruh aksi (422 period_closed); koreksi lewat Adjustment.
//   - Efek domain lain memakai API publik paketnya: gudang.Inventory (Release/Return/UnshipCarcass),
//     ternak.Service.ReverseSaleExit, penjualan.Revenue (PostRevenue issued|cancelled → keuangan.PostRevenue/VoidRevenue),
//     umum.Notify. Tabel penjualan ditulis lewat SQL di paket ini (aksi ini tidak ada di service penjualan).
//   - Dokumen yang dibatalkan tidak pernah dihapus fisik (kecuali DELETE draft yang memang dikontrakkan) dan
//     nomornya tidak dipakai ulang. ABK tidak pernah menerima rupiah: respons detail dibaca lewat rute GET milik
//     paket penjualan (yang menghilangkan field 💰 menurut izin) dan notifikasi tidak memuat rupiah.
package opspenjualan

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"afms-api/internal/modules/gudang"
	"afms-api/internal/modules/penjualan"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/modules/umum"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Izin yang diperiksa handler selain izin rute.
const (
	permFinanceView = "finance.view"
)

// Deps adalah ketergantungan lintas domain. Semuanya dipakai di dalam transaksi permintaan (ctx apa adanya).
type Deps struct {
	// Revenue memosting/membatalkan Pendapatan sumber invoice: PostRevenue(Kind "issued") memperbarui baris yang
	// ada (idempoten per invoice), Kind "cancelled" = keuangan.VoidRevenue. Pemanggil memeriksa periode lebih dulu.
	Revenue penjualan.Revenue
	// Gudang: Inventory().Release/Return/UnshipCarcass. nil = efek stok dilewati (uji paket tanpa gudang).
	Gudang *gudang.Service
	// Ternak: ReverseSaleExit. nil = efek ternak dilewati.
	Ternak *ternak.Service
}

// Service memuat aturan bisnis aksi ini.
type Service struct {
	d    *db.DB
	deps Deps
	now  func() time.Time
}

// NewService merakit service.
func NewService(d *db.DB, deps Deps) *Service {
	return &Service{d: d, deps: deps, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

func (s *Service) q(ctx context.Context) db.Querier { return s.d.Q(ctx) }

func (s *Service) today() time.Time { return civil(s.now().In(httpx.Jakarta)) }

func internalErr(err error) error { return apperr.Internal(err) }

// civil mengubah t menjadi tanggal kalender (00:00 UTC) menurut Y/M/D t sendiri.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func validUUID(s string) bool { return id.Valid(s) }

// --- alasan (§5.1) ------------------------------------------------------------------------------------------------

const (
	msgReasonRequired = "Alasan wajib diisi (minimal 5 karakter)."
	msgReasonTooLong  = "Alasan maksimal 500 karakter."
)

// checkReason memvalidasi alasan 5–500 karakter (setelah di-trim) dan menambahkan galat ke v bila salah.
func checkReason(v *apperr.Validation, reason, required string) string {
	r := strings.TrimSpace(reason)
	n := len([]rune(r))
	switch {
	case n == 0:
		v.Add("reason", apperr.FieldRequired, required)
	case n < 5:
		v.Add("reason", apperr.FieldTooSmall, required)
	case n > 500:
		v.Add("reason", apperr.FieldTooLong, msgReasonTooLong)
	}
	return r
}

// checkVersion: version wajib pada dokumen berversi.
func checkVersion(v *apperr.Validation, version *int) {
	if version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
}

// --- periode ----------------------------------------------------------------------------------------------------

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// periodClosedErr membentuk galat period_closed dengan kalimat persis §5.1 / 06 §5.9.
func periodClosedErr(date time.Time) error {
	return apperr.Unprocessable(apperr.CodePeriodClosed,
		fmt.Sprintf("Periode %s %d sudah ditutup. Data tidak dapat diubah langsung — ajukan koreksi.", monthNames[date.Month()-1], date.Year()))
}

// checkPeriod menolak tanggal di periode tertutup.
func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time) error {
	if date.IsZero() {
		return nil
	}
	closed, err := period.IsClosed(ctx, s.q(ctx), farmID, civil(date))
	if err != nil {
		return internalErr(err)
	}
	if closed {
		return periodClosedErr(date)
	}
	return nil
}

// checkPeriods memeriksa banyak tanggal (yang sama hanya sekali).
func (s *Service) checkPeriods(ctx context.Context, farmID string, dates ...time.Time) error {
	seen := map[string]bool{}
	for _, d := range dates {
		if d.IsZero() {
			continue
		}
		k := fmt.Sprintf("%d-%d", d.Year(), int(d.Month()))
		if seen[k] {
			continue
		}
		seen[k] = true
		if err := s.checkPeriod(ctx, farmID, d); err != nil {
			return err
		}
	}
	return nil
}

// --- audit & notifikasi -----------------------------------------------------------------------------------------

// auditAction menulis jejak audit. `_label` = nomor dokumen, `_reason` = alasan (dibaca Audit Trail admincore).
// Tanpa nominal mentah / data pribadi.
func (s *Service) auditAction(ctx context.Context, action, entityType, entityID, label, reason string, changes map[string]any) error {
	if changes == nil {
		changes = map[string]any{}
	}
	if label != "" {
		changes["_label"] = label
	}
	if reason != "" {
		changes["_reason"] = reason
	}
	if err := audit.Write(ctx, s.q(ctx), audit.Entry{Action: action, EntityType: entityType, EntityID: entityID, Changes: changes}); err != nil {
		return internalErr(err)
	}
	return nil
}

func statusChange(from, to string) map[string]any {
	return map[string]any{"status": map[string]any{"old": from, "new": to}}
}

// notice membuat notifikasi TANPA rupiah dan tanpa data pribadi customer (outbox transaksional lewat umum.Notify).
func (s *Service) notice(ctx context.Context, farmID, typ, title, msg, perm, screen, refID string) error {
	_, _, err := umum.Notify(ctx, s.q(ctx), umum.NotificationInput{
		FarmID: farmID, Type: typ, Severity: umum.SeverityWarning, Title: title, Message: msg, RequiredPermission: perm,
		Target: &umum.Target{Screen: screen, ID: refID}, DedupKey: typ + ":" + refID,
	})
	if err != nil {
		return internalErr(err)
	}
	return nil
}

// --- dokumen yang dibaca/dikunci ----------------------------------------------------------------------------------

type soRow struct {
	ID, Number, Status, CustomerID string
	OrderDate                      time.Time
	Version                        int
	SubtotalAmount                 int64
}

// lockSO mengunci sales order farm ini (nil → 404).
func (s *Service) lockSO(ctx context.Context, farmID, soID string) (*soRow, error) {
	if !validUUID(soID) {
		return nil, apperr.NotFound()
	}
	var r soRow
	err := s.q(ctx).QueryRow(ctx, `SELECT id::text, number, status, customer_id::text, order_date, version, subtotal_amount
		FROM sales_orders WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, soID).
		Scan(&r.ID, &r.Number, &r.Status, &r.CustomerID, &r.OrderDate, &r.Version, &r.SubtotalAmount)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &r, nil
}

type invRow struct {
	ID, Number, Status, CustomerID, SalesOrderID string
	InvoiceDate, DueDate                         time.Time
	Total, Paid, Overpaid, Subtotal, Extra       int64
	Version, Revision                            int
}

const invCols = `i.id::text, i.number, i.status, i.customer_id::text, coalesce(i.sales_order_id::text, ''), i.invoice_date, i.due_date,
	i.total_amount, i.paid_amount, i.overpaid_amount, i.subtotal_amount, i.extra_cost_amount, i.version, i.revision`

func scanInv(r interface{ Scan(...any) error }) (*invRow, error) {
	var i invRow
	if err := r.Scan(&i.ID, &i.Number, &i.Status, &i.CustomerID, &i.SalesOrderID, &i.InvoiceDate, &i.DueDate, &i.Total, &i.Paid, &i.Overpaid,
		&i.Subtotal, &i.Extra, &i.Version, &i.Revision); err != nil {
		return nil, err
	}
	return &i, nil
}

// lockInvoice mengunci invoice farm ini (nil → 404).
func (s *Service) lockInvoice(ctx context.Context, farmID, invID string) (*invRow, error) {
	if !validUUID(invID) {
		return nil, apperr.NotFound()
	}
	i, err := scanInv(s.q(ctx).QueryRow(ctx, `SELECT `+invCols+` FROM invoices i WHERE i.farm_id = $1 AND i.id = $2 FOR UPDATE`, farmID, invID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return i, nil
}

// postedSum = jumlah pembayaran berstatus posted pada invoice.
func (s *Service) postedSum(ctx context.Context, invID string) (sum int64, n int, err error) {
	err = s.q(ctx).QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint, count(*) FROM payments WHERE invoice_id = $1 AND status = 'posted'`, invID).Scan(&sum, &n)
	return
}

// applyPaid menetapkan paid/overpaid/status invoice dari jumlah pembayaran posted terhadap total.
// Status dasar saja (overdue turunan).
func paidState(total, sum int64) (paid, overpaid int64, status string) {
	if sum >= total && sum > 0 {
		return total, sum - total, "paid"
	}
	if sum > 0 {
		return sum, 0, "partially_paid"
	}
	return 0, 0, "unpaid"
}

// setInvoiceMoney menulis ulang total & status invoice dalam satu UPDATE. Kwitansi per pembayaran tidak berubah
// (nominalnya = uang diterima, 05 §3); hanya kwitansi lama (tanpa payment_id) yang masih mengikuti total.
func (s *Service) setInvoiceMoney(ctx context.Context, i *invRow, subtotal, extra int64, sum int64, bumpRevision bool) error {
	total := subtotal + extra
	paid, over, status := paidState(total, sum)
	rev := 0
	if bumpRevision {
		rev = 1
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE invoices SET subtotal_amount = $2, extra_cost_amount = $3, total_amount = $4, paid_amount = $5, overpaid_amount = $6,
			status = $7, amount_in_words = $8, revision = revision + $9, version = version + 1, updated_at = now() WHERE id = $1`,
		i.ID, subtotal, extra, total, paid, over, status, penjualan.Terbilang(total), rev); err != nil {
		return internalErr(err)
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE receipts SET amount = $2 WHERE invoice_id = $1 AND NOT is_void AND payment_id IS NULL`, i.ID, total); err != nil {
		return internalErr(err)
	}
	return nil
}

// repostRevenue memperbarui baris Pendapatan sumber invoice (total + alokasi) setelah invoice berubah.
func (s *Service) repostRevenue(ctx context.Context, farmID string, i *invRow, customerName string) error {
	if s.deps.Revenue == nil {
		return nil
	}
	if err := s.deps.Revenue.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: farmID, Kind: "issued", InvoiceID: i.ID, InvoiceNumber: i.Number,
		CustomerID: i.CustomerID, CustomerName: customerName, Date: i.InvoiceDate, Amount: i.Total}); err != nil {
		if apperr.From(err).Status < 500 {
			return err // period_closed dst. tetap sebagai galat bisnis
		}
		return internalErr(err)
	}
	return nil
}

// voidRevenue membatalkan Pendapatan sumber invoice (kejadian "cancelled" → keuangan.VoidRevenue). Tak ada galat
// bila barisnya tidak ada / sudah void.
func (s *Service) voidRevenue(ctx context.Context, farmID string, i *invRow) error {
	if s.deps.Revenue == nil {
		return nil
	}
	if err := s.deps.Revenue.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: farmID, Kind: "cancelled", InvoiceID: i.ID, InvoiceNumber: i.Number,
		CustomerID: i.CustomerID, Date: i.InvoiceDate}); err != nil {
		if apperr.From(err).Status < 500 {
			return err
		}
		return internalErr(err)
	}
	return nil
}

func (s *Service) customerName(ctx context.Context, farmID, customerID string) (string, error) {
	var n string
	if err := s.q(ctx).QueryRow(ctx, `SELECT name FROM customers WHERE farm_id = $1 AND id = $2`, farmID, customerID).Scan(&n); err != nil {
		return "", internalErr(err)
	}
	return n, nil
}

// requestInfo adalah pembantu kecil untuk handler (principal + farm).
func principal(r *http.Request) *auth.Principal { return auth.From(r.Context()) }
