package penjualan

import (
	"context"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// --- nota timbang ------------------------------------------------------------------------------------------

type WeighNoteListed struct {
	Listed[WeighNote]
	Summary WeighNoteSummary
}

func (s *Service) ListWeighNotes(ctx context.Context, p *auth.Principal, f WeighNoteFilter) (*WeighNoteListed, error) {
	f.FarmID = p.FarmID
	for _, st := range f.Status {
		if st != WNDraft && st != WNCompleted && st != WNCancelled {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var out WeighNoteListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listWeighNotes(ctx, f)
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

func (s *Service) GetWeighNote(ctx context.Context, p *auth.Principal, noteID string) (*WeighNote, error) {
	if !validUUID(noteID) {
		return nil, apperr.NotFound()
	}
	var n *WeighNote
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		n, err = s.st.getWeighNote(ctx, p.FarmID, noteID, s.today())
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if n == nil {
		return nil, apperr.NotFound()
	}
	return n, nil
}

// --- invoice -----------------------------------------------------------------------------------------------

type InvoiceListed struct {
	Listed[Invoice]
	Summary InvoiceSummary
}

func (s *Service) ListInvoices(ctx context.Context, p *auth.Principal, f InvoiceFilter) (*InvoiceListed, error) {
	f.FarmID, f.Today = p.FarmID, s.today()
	for _, st := range f.Status {
		if !invStatuses[st] {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	switch f.Sort {
	case "", "-invoice_date", "invoice_date", "due_date", "-due_date":
		if f.Sort == "-invoice_date" {
			f.Sort = ""
		}
	default:
		return nil, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var out InvoiceListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listInvoices(ctx, f)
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

func (s *Service) GetInvoice(ctx context.Context, p *auth.Principal, invID string) (*Invoice, error) {
	if !validUUID(invID) {
		return nil, apperr.NotFound()
	}
	var inv *Invoice
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		inv, err = s.st.getInvoice(ctx, p.FarmID, invID, s.today(), false)
		if err != nil || inv == nil {
			return err
		}
		return s.st.loadInvoiceDetail(ctx, inv, p.FarmID, s.today())
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if inv == nil {
		return nil, apperr.NotFound()
	}
	return inv, nil
}

// InvoiceAllowedActions: view_pdf (selalu), record_payment (payment.manage dan status belum lunas/batal).
func InvoiceAllowedActions(p *auth.Principal, inv *Invoice) []string {
	a := []string{"view_pdf"}
	if p.Can(PermPaymentManage) && (inv.Status == InvUnpaid || inv.Status == InvPartiallyPaid || inv.Status == InvOverdue) {
		a = append(a, "record_payment")
	}
	return a
}

// --- kwitansi ----------------------------------------------------------------------------------------------

type ReceiptListed struct {
	Listed[Receipt]
	Summary ReceiptSummary
}

func (s *Service) ListReceipts(ctx context.Context, p *auth.Principal, f ReceiptFilter) (*ReceiptListed, error) {
	f.FarmID, f.Today = p.FarmID, s.today()
	for _, st := range f.Status {
		if st != RcUnpaid && st != RcDownPayment && st != RcPaid && st != RcCancelled {
			return nil, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var out ReceiptListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listReceipts(ctx, f)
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

func (s *Service) GetReceipt(ctx context.Context, p *auth.Principal, rcID string) (*Receipt, error) {
	if !validUUID(rcID) {
		return nil, apperr.NotFound()
	}
	var r *Receipt
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		r, err = s.st.getReceipt(ctx, p.FarmID, rcID, s.today())
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if r == nil {
		return nil, apperr.NotFound()
	}
	return r, nil
}

// ReceiptAllowedActions: view_pdf; record_payment (payment.manage, sisa > 0, tidak batal).
func ReceiptAllowedActions(p *auth.Principal, r *Receipt) []string {
	a := []string{"view_pdf"}
	if p.Can(PermPaymentManage) && r.Status != RcCancelled && r.InvoiceTotal-r.InvoicePaid > 0 {
		a = append(a, "record_payment")
	}
	return a
}
