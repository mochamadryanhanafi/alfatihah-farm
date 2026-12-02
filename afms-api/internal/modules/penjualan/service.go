package penjualan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai (PATCH parsial).
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// Service memuat aturan bisnis Penjualan.
type Service struct {
	d     *db.DB
	st    *store
	ports Ports
	now   func() time.Time
}

// NewService merakit service. Port yang nil diganti implementasi "dunia kosong" (NoopPorts).
func NewService(d *db.DB, ports Ports) *Service {
	n := NoopPorts()
	if ports.Livestock == nil {
		ports.Livestock = n.Livestock
	}
	if ports.Products == nil {
		ports.Products = n.Products
	}
	if ports.Carcasses == nil {
		ports.Carcasses = n.Carcasses
	}
	if ports.Revenue == nil {
		ports.Revenue = n.Revenue
	}
	if ports.Notifier == nil {
		ports.Notifier = n.Notifier
	}
	if ports.Files == nil {
		ports.Files = n.Files
	}
	return &Service{d: d, st: &store{d: d}, ports: ports, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// today = tanggal kalender farm hari ini (00:00 UTC bertanggal Asia/Jakarta).
func (s *Service) today() time.Time { return civil(s.now().In(httpx.Jakarta)) }

// read menjalankan fn dalam snapshot baca konsisten (bergabung bila sudah dalam transaksi).
func (s *Service) read(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.d.InReadTx(ctx, fn)
}

func internalErr(err error) error { return apperr.Internal(err) }

// parseDate membaca YYYY-MM-DD menjadi tanggal kalender (civil).
func parseDate(s string) (time.Time, bool) {
	t, err := httpx.ParseDate(strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, false
	}
	return civil(t), true
}

func trimLen(s string) (string, int) {
	s = strings.TrimSpace(s)
	return s, len([]rune(s))
}

// checkPeriod menolak tanggal di periode tertutup.
func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, date)
	if err != nil {
		return internalErr(err)
	}
	if !closed {
		return nil
	}
	const msg = "Tanggal berada di periode yang sudah ditutup."
	if field == "" {
		return apperr.Unprocessable(apperr.CodePeriodClosed, msg)
	}
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg, apperr.Field{Field: field, Code: apperr.FieldNotAllowed, Message: msg})
}

func (s *Service) audit(ctx context.Context, action, entityType, entityID string, changes map[string]any) error {
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: action, EntityType: entityType, EntityID: entityID, Changes: changes}); err != nil {
		return internalErr(err)
	}
	return nil
}

func validUUID(s string) bool { return id.Valid(s) }

func fieldErr(code apperr.Code, field, fcode, msg string) error {
	return apperr.Unprocessable(code, msg, apperr.Field{Field: field, Code: fcode, Message: msg})
}

func itemField(i int, name string) string { return fmt.Sprintf("items.%d.%s", i, name) }

// Warning adalah peringatan non-fatal.
type Warning = httpx.Warning

// --- DocRef & izin pembuka --------------------------------------------------------------------------------

// canOpen: izin pembuka tiap jenis dokumen (§2.2).
func canOpen(p *auth.Principal, kind string) bool {
	switch kind {
	case "customer":
		return p.Can(PermCustomerView)
	case "sales_order", "weigh_note", "delivery_note":
		return p.Can(PermSalesView)
	case "invoice":
		return p.Can(PermInvoiceView)
	case "receipt", "payment":
		return p.Can(PermPaymentView)
	case "shipment":
		return p.Can(PermShipmentView)
	case "livestock":
		return p.Can(PermLivestockView)
	}
	return false
}

// Can/CanOpen dipakai handler untuk membentuk DocRef.
func CanOpen(p *auth.Principal, kind string) bool { return canOpen(p, kind) }
