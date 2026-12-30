package penjualan

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

const maxPaymentAmount = 999_999_999_999

// PaymentInput adalah isian Catat Pembayaran.
type PaymentInput struct {
	InvoiceID       string
	Amount          *int64
	PaymentDate     *string
	Method          *string
	BankAccount     *string
	ReferenceNumber *string
	ProofUploadID   *string
	Note            *string
}

// ProofInfo adalah bukti bayar terlampir.
type ProofInfo struct {
	UploadID, FileName, ContentType, URL string
	Size                                 int64
}

// PaymentResult = pembayaran + bukti + peringatan.
type PaymentResult struct {
	Payment  *Payment
	Proof    *ProofInfo
	Warnings []Warning
}

func jakarta() *time.Location { return httpx.Jakarta }

func (s *Service) CreatePayment(ctx context.Context, p *auth.Principal, in PaymentInput) (*PaymentResult, error) {
	var v apperr.Validation
	if !validUUID(strings.TrimSpace(in.InvoiceID)) {
		v.Add("invoice_id", apperr.FieldRequired, "Invoice wajib dipilih.")
	}
	var amount int64
	switch {
	case in.Amount == nil || *in.Amount <= 0:
		v.Add("amount", apperr.FieldTooSmall, "Nominal wajib diisi, lebih dari 0.")
	case *in.Amount > maxPaymentAmount:
		v.Add("amount", apperr.FieldTooLarge, "Nominal terlalu besar.")
	default:
		amount = *in.Amount
	}
	today := s.today()
	date := today
	if in.PaymentDate != nil && strings.TrimSpace(*in.PaymentDate) != "" {
		d, ok := parseDate(*in.PaymentDate)
		switch {
		case !ok:
			v.Add("payment_date", apperr.FieldInvalid, "Tanggal tidak valid.")
		case d.After(today):
			v.Add("payment_date", apperr.FieldOutOfRange, "Tanggal bayar tidak boleh melewati hari ini.")
		default:
			date = d
		}
	}
	method := "transfer"
	if in.Method != nil && strings.TrimSpace(*in.Method) != "" {
		method = strings.TrimSpace(*in.Method)
		if !payMethods[method] {
			v.Add("method", apperr.FieldInvalid, "Metode pembayaran tidak dikenal.")
		}
	}
	opt := func(sp *string, max int, field, msg string) string {
		if sp == nil {
			return ""
		}
		val, n := trimLen(*sp)
		if n > max {
			v.Add(field, apperr.FieldTooLong, msg)
			return ""
		}
		return val
	}
	bank := opt(in.BankAccount, 100, "bank_account", "Rekening tujuan terlalu panjang.")
	ref := opt(in.ReferenceNumber, 60, "reference_number", "No. referensi terlalu panjang.")
	note := opt(in.Note, 500, "note", "Catatan terlalu panjang.")
	proofID := ""
	if in.ProofUploadID != nil && strings.TrimSpace(*in.ProofUploadID) != "" {
		proofID = strings.TrimSpace(*in.ProofUploadID)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// Baris invoice dikunci: dua kasir yang membayar bersamaan berurutan; yang kedua melihat status terbaru.
	inv, err := s.st.getInvoice(ctx, p.FarmID, strings.TrimSpace(in.InvoiceID), today, true)
	if err != nil {
		return nil, internalErr(err)
	}
	if inv == nil {
		return nil, fieldErr(apperr.CodeReferenceNotFound, "invoice_id", apperr.FieldNotFound, "Invoice tidak ditemukan.")
	}
	if inv.BaseStatus == InvPaid || inv.BaseStatus == InvCancelled {
		return nil, apperr.StateConflict("Invoice sudah lunas atau dibatalkan.")
	}
	if err := s.checkPeriod(ctx, p.FarmID, date, "payment_date"); err != nil {
		return nil, err
	}
	const proofMsg = "Bukti pembayaran tidak ditemukan. Unggah ulang."
	if proofID != "" {
		if !validUUID(proofID) {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "proof_upload_id", apperr.FieldNotFound, proofMsg)
		}
		up, err := s.st.getUpload(ctx, p.FarmID, proofID)
		if err != nil {
			return nil, internalErr(err)
		}
		if up == nil || up.Purpose != "payment_proof" || up.UserID != p.UserID || up.Attached {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "proof_upload_id", apperr.FieldNotFound, proofMsg)
		}
		if ok, err := s.st.attachUpload(ctx, proofID); err != nil {
			return nil, internalErr(err)
		} else if !ok {
			return nil, fieldErr(apperr.CodeReferenceNotFound, "proof_upload_id", apperr.FieldNotFound, proofMsg)
		}
	}

	outstanding := inv.Outstanding()
	pay := &Payment{ID: id.New(), InvoiceID: inv.ID, CustomerID: inv.CustomerID, PaymentDate: date, Method: method, Amount: amount,
		BankAccount: bank, ReferenceNumber: ref, Note: note, ProofUploadID: proofID, ReceivedByID: p.UserID}
	switch {
	case amount == outstanding:
		pay.Outcome = "full"
	case amount < outstanding:
		pay.Outcome = "partial"
	default:
		pay.Outcome, pay.Overpaid = "overpaid", amount-outstanding
	}
	if err := s.st.insertPayment(ctx, pay, p.FarmID, func() (string, error) { return docseq.Next(ctx, s.d.Q(ctx), p.FarmID, "BAYAR", date) }); err != nil {
		return nil, internalErr(err)
	}
	sum, err := s.st.postedSum(ctx, inv.ID)
	if err != nil {
		return nil, internalErr(err)
	}
	paid, overpaid, status := sum, int64(0), InvPartiallyPaid
	if sum >= inv.Total {
		paid, overpaid, status = inv.Total, sum-inv.Total, InvPaid
	}
	if err := s.st.setInvoicePaid(ctx, inv.ID, paid, overpaid, status); err != nil {
		return nil, internalErr(err)
	}
	// Kwitansi = bukti uang diterima (05 §3): satu per pembayaran, nominal = pembayaran ini, tanggal = tanggal bayar.
	rc := &Receipt{ID: id.New(), InvoiceID: inv.ID, PaymentID: pay.ID, PayerName: inv.CustomerName, Date: date, Amount: amount,
		AmountInWords: Terbilang(amount), Purpose: receiptPurpose(inv.Number, pay.Outcome), Kind: "payment", ReceiverID: p.UserID}
	if err := s.st.insertReceipt(ctx, rc, p.FarmID, func() (string, error) { return docseq.Next(ctx, s.d.Q(ctx), p.FarmID, "KW", date) }); err != nil {
		return nil, internalErr(err)
	}
	if err := s.ports.Revenue.PostRevenue(ctx, RevenueEvent{FarmID: p.FarmID, Kind: "payment", InvoiceID: inv.ID, InvoiceNumber: inv.Number,
		CustomerID: inv.CustomerID, CustomerName: inv.CustomerName, PaymentID: pay.ID, Date: date, Amount: amount}); err != nil {
		return nil, internalErr(err)
	}
	if err := s.ports.Notifier.Notify(ctx, Notification{FarmID: p.FarmID, Kind: "payment.recorded", Title: "Pembayaran tercatat",
		Body: fmt.Sprintf("Pembayaran %s untuk invoice %s tercatat.", pay.Number, inv.Number), RequiredPermission: PermPaymentView, RefType: "payment", RefID: pay.ID}); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "payment.create", "payment", pay.ID, map[string]any{"invoice": inv.Number, "outcome": pay.Outcome}); err != nil {
		return nil, err
	}
	res, err := s.GetPayment(ctx, p, pay.ID)
	if err != nil {
		return nil, err
	}
	if pay.Outcome == "overpaid" {
		msg := "Kelebihan bayar. Tetap dapat disimpan dan dicatat sebagai kelebihan bayar."
		if p.CanSeeMoney() { // nominal hanya untuk yang berizin
			msg = fmt.Sprintf("Kelebihan bayar %s. Tetap dapat disimpan dan dicatat sebagai kelebihan bayar.", rupiahText(pay.Overpaid))
		}
		res.Warnings = []Warning{{Code: "overpayment", Message: msg}}
	}
	return res, nil
}

// GetPayment memuat pembayaran + bukti (URL bertanda tangan ≤ 5 menit).
func (s *Service) GetPayment(ctx context.Context, p *auth.Principal, payID string) (*PaymentResult, error) {
	if !validUUID(payID) {
		return nil, apperr.NotFound()
	}
	var pay *Payment
	var up *UploadRow
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		pay, err = s.st.getPayment(ctx, p.FarmID, payID, s.today())
		if err != nil || pay == nil || pay.ProofUploadID == "" {
			return err
		}
		up, err = s.st.getUpload(ctx, p.FarmID, pay.ProofUploadID)
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if pay == nil {
		return nil, apperr.NotFound()
	}
	res := &PaymentResult{Payment: pay}
	if up != nil {
		url, err := s.ports.Files.SignedURL(ctx, p.FarmID, up.ID, 5*time.Minute)
		if err != nil {
			return nil, internalErr(err)
		}
		res.Proof = &ProofInfo{UploadID: up.ID, FileName: path.Base(up.StorageKey), ContentType: up.ContentType, Size: up.Size, URL: url}
	}
	return res, nil
}

// PaymentAllowedActions: view_receipt_pdf; record_next_payment (payment.manage, posted, sisa invoice > 0, invoice tidak batal).
func PaymentAllowedActions(p *auth.Principal, pay *Payment) []string {
	a := []string{"view_receipt_pdf"}
	if p.Can(PermPaymentManage) && pay.Status == PayPosted && pay.InvoiceStatus != InvCancelled && pay.InvoiceTotal-pay.InvoicePaid > 0 {
		a = append(a, "record_next_payment")
	}
	return a
}

type PaymentListed struct {
	Listed[Payment]
	Summary PaymentSummary
}

func (s *Service) ListPayments(ctx context.Context, p *auth.Principal, f PaymentFilter) (*PaymentListed, error) {
	f.FarmID, f.Today = p.FarmID, s.today()
	for _, m := range f.Methods {
		if !payMethods[m] {
			return nil, apperr.BadRequest("Parameter method tidak dikenal.")
		}
	}
	for _, st := range f.Status {
		if st != PayPosted && st != PayVoid {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var out PaymentListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listPayments(ctx, f)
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

// --- lookup invoice terbuka ---------------------------------------------------------------------------------

// LookupOpenInvoices: deliverable = invoice yang barangnya belum dibuatkan surat jalan (termasuk lunas); selain itu yang masih bersisa.
func (s *Service) LookupOpenInvoices(ctx context.Context, p *auth.Principal, q, customerID string, deliverable bool, pg Page) (*Listed[OpenInvoice], error) {
	var out Listed[OpenInvoice]
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, err := s.st.lookupOpenInvoices(ctx, p.FarmID, q, customerID, deliverable, s.today(), pg)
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

func (s *Service) LookupCustomers(ctx context.Context, p *auth.Principal, q string, includeInactive bool, pg Page) (*Listed[Customer], error) {
	var out Listed[Customer]
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, err := s.st.lookupCustomers(ctx, p.FarmID, q, includeInactive, pg)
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

// receiptPurpose — keterangan "Untuk pembayaran" kwitansi per pembayaran (05 §3), dibuat server.
func receiptPurpose(invNumber, outcome string) string {
	if outcome == "partial" {
		return "Pembayaran sebagian Invoice " + invNumber
	}
	return "Pelunasan Invoice " + invNumber
}
