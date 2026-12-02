package penjualan

// Pelengkap respons BACA detail dokumen penjualan (kontrak 07 §6.13, §7): allowed_actions untuk aksi baru
// (cancel, delete, void, revise, edit_chiller), blok pembatalan (cancellation/void) dan nomor revisi invoice.
// Hanya MEMBACA; mutasinya ada di modul opspenjualan dan aturan bisnisnya tidak diubah di sini.

import (
	"context"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Izin aksi baru (kontrak 07 §6.13).
const (
	permSalesVoid     = "sales.void"
	permInvoiceVoid   = "invoice.void"
	permInvoiceManage = "invoice.manage"
	permPaymentVoid   = "payment.void"
	permShipmentVoid  = "shipment.void"
)

// cancelFacts adalah blok pembatalan yang tersimpan pada baris dokumen. At nil = tidak dibatalkan.
type cancelFacts struct {
	ByID, ByName, Reason string
	At                   *time.Time
}

func (c cancelFacts) dto() *cancellationDTO {
	if c.At == nil {
		return nil
	}
	return &cancellationDTO{By: userRef(c.ByID, c.ByName), At: stampPtr(c.At), Reason: strPtr(c.Reason)}
}

// SOExtra: fakta tambahan Sales Order untuk allowed_actions + blok cancellation.
type SOExtra struct {
	Cancel           cancelFacts
	HasPostedPayment bool
	ShipmentDeparted bool
	DerivedDocs      int
}

// SOExtras membaca fakta tambahan Sales Order.
func (s *Service) SOExtras(ctx context.Context, p *auth.Principal, soID string) (*SOExtra, error) {
	var x SOExtra
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT so.cancelled_at, coalesce(so.cancelled_by::text, ''), coalesce(u.name, ''), coalesce(so.cancel_reason, ''),
			EXISTS (SELECT 1 FROM payments py JOIN invoices i ON i.id = py.invoice_id
			        WHERE i.sales_order_id = so.id AND i.status <> 'cancelled' AND py.status = 'posted'),
			EXISTS (SELECT 1 FROM delivery_notes dn JOIN shipments sh ON sh.delivery_note_id = dn.id
			        WHERE dn.status = 'issued' AND (dn.sales_order_id = so.id OR dn.invoice_id IN (SELECT id FROM invoices WHERE sales_order_id = so.id))
			          AND sh.status NOT IN ('not_departed', 'cancelled')),
			(SELECT count(*) FROM weigh_notes WHERE sales_order_id = so.id) + (SELECT count(*) FROM invoices WHERE sales_order_id = so.id)
			  + (SELECT count(*) FROM delivery_notes WHERE sales_order_id = so.id)
			FROM sales_orders so LEFT JOIN users u ON u.id = so.cancelled_by WHERE so.farm_id = $1 AND so.id = $2`, p.FarmID, soID).
			Scan(&x.Cancel.At, &x.Cancel.ByID, &x.Cancel.ByName, &x.Cancel.Reason, &x.HasPostedPayment, &x.ShipmentDeparted, &x.DerivedDocs)
	})
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &x, nil
}

// SOExtraActions menambah aksi baru pada detail SO: cancel (sales.void; draft/proposed, atau processing tanpa pembayaran
// posted dan pengiriman belum berangkat), delete (sales.void; draft tanpa dokumen turunan), edit_chiller (sales.manage;
// draft/proposed/processing).
func SOExtraActions(p *auth.Principal, so *SalesOrder, x *SOExtra, acts []string) []string {
	if p.Can(PermSalesManage) && (so.Status == SODraft || so.Status == SOProposed || so.Status == SOProcessing) {
		acts = append(acts, "edit_chiller")
	}
	if p.Can(permSalesVoid) {
		switch so.Status {
		case SODraft, SOProposed:
			acts = append(acts, "cancel")
		case SOProcessing:
			if !x.HasPostedPayment && !x.ShipmentDeparted {
				acts = append(acts, "cancel")
			}
		}
		if so.Status == SODraft && x.DerivedDocs == 0 {
			acts = append(acts, "delete")
		}
	}
	return acts
}

// WNExtra: fakta tambahan Nota Timbang.
type WNExtra struct {
	Void         cancelFacts
	HasActiveInv bool
}

// WNExtras membaca fakta tambahan Nota Timbang.
func (s *Service) WNExtras(ctx context.Context, p *auth.Principal, wnID string) (*WNExtra, error) {
	var x WNExtra
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT n.cancelled_at, coalesce(n.cancelled_by::text, ''), coalesce(u.name, ''), coalesce(n.cancel_reason, ''),
			EXISTS (SELECT 1 FROM invoices i WHERE i.weigh_note_id = n.id AND i.status <> 'cancelled')
			FROM weigh_notes n LEFT JOIN users u ON u.id = n.cancelled_by WHERE n.farm_id = $1 AND n.id = $2`, p.FarmID, wnID).
			Scan(&x.Void.At, &x.Void.ByID, &x.Void.ByName, &x.Void.Reason, &x.HasActiveInv)
	})
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &x, nil
}

// WNExtraActions: edit_lines/complete (sales.manage, draft), delete (sales.void, draft), void (sales.void, completed tanpa invoice aktif).
func WNExtraActions(p *auth.Principal, n *WeighNote, x *WNExtra, acts []string) []string {
	switch n.Status {
	case "draft":
		if p.Can(PermSalesManage) {
			acts = append(acts, "edit_lines", "complete")
		}
		if p.Can(permSalesVoid) {
			acts = append(acts, "delete")
		}
	case "completed":
		if p.Can(permSalesVoid) && !x.HasActiveInv {
			acts = append(acts, "void")
		}
	}
	return acts
}

// InvoiceRevision membaca nomor revisi invoice.
func (s *Service) InvoiceRevision(ctx context.Context, p *auth.Principal, invID string) (int, error) {
	var rev int
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT revision FROM invoices WHERE farm_id = $1 AND id = $2`, p.FarmID, invID).Scan(&rev)
	})
	if err != nil {
		return 0, internalErr(err)
	}
	return rev, nil
}

// InvoiceExtraActions: revise (invoice.manage + finance.view seperti handler PATCH; unpaid/partially_paid/overdue),
// void (invoice.void; belum batal dan tanpa pembayaran posted).
func InvoiceExtraActions(p *auth.Principal, i *Invoice, acts []string) []string {
	if p.Can(permInvoiceManage) && p.CanSeeMoney() && (i.Status == InvUnpaid || i.Status == InvPartiallyPaid || i.Status == InvOverdue) {
		acts = append(acts, "revise")
	}
	if p.Can(permInvoiceVoid) && i.Status != InvCancelled && len(i.Payments) == 0 {
		acts = append(acts, "void")
	}
	return acts
}

// DNExtraActions: void (sales.void; issued dan pengiriman belum berangkat).
func DNExtraActions(p *auth.Principal, d *DeliveryNote, acts []string) []string {
	if p.Can(permSalesVoid) && d.Status == DNIssued && (d.ShipmentStatus == "" || d.ShipmentStatus == ShNotDeparted) {
		acts = append(acts, "void")
	}
	return acts
}

// DNVoidFacts membaca blok void surat jalan.
func (s *Service) DNVoidFacts(ctx context.Context, p *auth.Principal, dnID string) (cancelFacts, error) {
	var c cancelFacts
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT d.voided_at, coalesce(d.voided_by::text, ''), coalesce(u.name, ''), coalesce(d.void_reason, '')
			FROM delivery_notes d LEFT JOIN users u ON u.id = d.voided_by WHERE d.farm_id = $1 AND d.id = $2`, p.FarmID, dnID).
			Scan(&c.At, &c.ByID, &c.ByName, &c.Reason)
	})
	if err != nil {
		return cancelFacts{}, internalErr(err)
	}
	return c, nil
}

// ShipmentCancelFacts membaca blok pembatalan pengiriman.
func (s *Service) ShipmentCancelFacts(ctx context.Context, p *auth.Principal, shID string) (cancelFacts, error) {
	var c cancelFacts
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT sh.cancelled_at, coalesce(sh.cancelled_by::text, ''), coalesce(u.name, ''), coalesce(sh.cancel_reason, '')
			FROM shipments sh LEFT JOIN users u ON u.id = sh.cancelled_by WHERE sh.farm_id = $1 AND sh.id = $2`, p.FarmID, shID).
			Scan(&c.At, &c.ByID, &c.ByName, &c.Reason)
	})
	if err != nil {
		return cancelFacts{}, internalErr(err)
	}
	return c, nil
}

// ShipmentExtraActions: cancel (shipment.void; not_departed atau in_transit).
func ShipmentExtraActions(p *auth.Principal, sh *Shipment, acts []string) []string {
	if p.Can(permShipmentVoid) && (sh.Status == ShNotDeparted || sh.Status == ShInTransit) {
		acts = append(acts, "cancel")
	}
	return acts
}

// PaymentExtraActions: void (payment.void; status posted).
func PaymentExtraActions(p *auth.Principal, pay *Payment, acts []string) []string {
	if p.Can(permPaymentVoid) && pay.Status == PayPosted {
		acts = append(acts, "void")
	}
	return acts
}

// CustomerCanDelete = belum pernah punya transaksi apa pun (aturan sama dengan customer.Delete).
func (s *Service) CustomerCanDelete(ctx context.Context, customerID string) (bool, error) {
	var n int
	err := s.read(ctx, func(ctx context.Context) error {
		return s.st.q(ctx).QueryRow(ctx, `SELECT
			(SELECT count(*) FROM sales_orders WHERE customer_id = $1) + (SELECT count(*) FROM weigh_notes WHERE customer_id = $1)
			+ (SELECT count(*) FROM invoices WHERE customer_id = $1) + (SELECT count(*) FROM payments WHERE customer_id = $1)
			+ (SELECT count(*) FROM delivery_notes WHERE customer_id = $1) + (SELECT count(*) FROM legacy_service_notes WHERE customer_id = $1)
			+ (SELECT count(*) FROM livestock_exits WHERE customer_id = $1)`, customerID).Scan(&n)
	})
	if err != nil {
		return false, internalErr(err)
	}
	return n == 0, nil
}
