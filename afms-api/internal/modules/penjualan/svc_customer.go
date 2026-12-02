package penjualan

import (
	"context"
	"net/mail"
	"strings"
	"unicode"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
)

// Listed adalah satu halaman hasil daftar.
type Listed[T any] struct {
	Items   []T
	Total   int
	HasMore bool
}

// trimPage memotong sisa baris pengintip (limit+1) dan menentukan HasMore.
func trimPage[T any](rows []T, limit int) ([]T, bool) {
	if len(rows) > limit {
		return rows[:limit], true
	}
	return rows, false
}

// CustomerInput adalah isian Tambah/Ubah Customer.
type CustomerInput struct {
	Name, Type, Company, Phone, WhatsApp, Email, TaxID, Address, Note Opt[string]
	IsActiveBool                                                      Opt[bool]
}

// customerLists
type CustomerListed struct {
	Listed[Customer]
	Summary CustomerSummary
}

func (s *Service) ListCustomers(ctx context.Context, p *auth.Principal, f CustomerFilter) (*CustomerListed, error) {
	f.FarmID = p.FarmID
	if f.SortRec && !p.CanSeeMoney() {
		return nil, apperr.Forbidden() // urutan tidak boleh membocorkan nilai piutang
	}
	for _, t := range f.Types {
		if !customerTypes[t] {
			return nil, apperr.BadRequest("Parameter type tidak dikenal.")
		}
	}
	var out CustomerListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listCustomers(ctx, f)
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

// CustomerDetailResult = customer + statistik + aksi.
type CustomerDetailResult struct {
	Customer Customer
	Stats    CustomerStats
}

func (s *Service) GetCustomer(ctx context.Context, p *auth.Principal, customerID string) (*CustomerDetailResult, error) {
	if !validUUID(customerID) {
		return nil, apperr.NotFound()
	}
	var out CustomerDetailResult
	var found bool
	err := s.read(ctx, func(ctx context.Context) error {
		c, err := s.st.getCustomer(ctx, p.FarmID, customerID, false)
		if err != nil || c == nil {
			return err
		}
		found = true
		out.Customer = *c
		out.Stats, err = s.st.customerStats(ctx, p.FarmID, customerID, s.today())
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if !found {
		return nil, apperr.NotFound()
	}
	return &out, nil
}

// CustomerAllowedActions: edit (customer.manage), create_sales_order (sales.manage dan customer aktif).
func CustomerAllowedActions(p *auth.Principal, c *Customer) []string {
	a := []string{}
	if p.Can(PermCustomerManage) {
		a = append(a, "edit")
	}
	if p.Can(PermSalesManage) && c.IsActive {
		a = append(a, "create_sales_order")
	}
	return a
}

var phoneOK = func(s string) bool {
	for _, r := range s {
		if !(unicode.IsDigit(r) || r == '+' || r == '-' || r == ' ') {
			return false
		}
	}
	return true
}

// applyCustomer memvalidasi field yang dikirim (semua galat sekaligus) lalu menerapkannya ke c.
func applyCustomer(c *Customer, in CustomerInput, create bool) error {
	var v apperr.Validation
	str := func(o Opt[string], max int, dst *string, field, tooLong string, required string) {
		if !o.Set {
			if create && required != "" {
				v.Add(field, apperr.FieldRequired, required)
			}
			return
		}
		val := ""
		if !o.Null {
			val, _ = trimLen(o.Value)
		}
		if val == "" && required != "" {
			v.Add(field, apperr.FieldRequired, required)
			return
		}
		if len([]rune(val)) > max {
			v.Add(field, apperr.FieldTooLong, tooLong)
			return
		}
		*dst = val
	}
	str(in.Name, 120, &c.Name, "name", "Nama customer terlalu panjang.", "Nama customer wajib diisi.")
	if in.Type.Set {
		t := strings.TrimSpace(in.Type.Value)
		switch {
		case in.Type.Null || t == "":
			if create {
				c.Type = "retail"
			} else {
				v.Add("type", apperr.FieldInvalid, "Jenis customer tidak dikenal.")
			}
		case !customerTypes[t]:
			v.Add("type", apperr.FieldInvalid, "Jenis customer tidak dikenal.")
		default:
			c.Type = t
		}
	} else if create {
		c.Type = "retail"
	}
	str(in.Company, 120, &c.Company, "company", "Nama perusahaan terlalu panjang.", "")
	phone := func(o Opt[string], dst *string, field, msg string) {
		str(o, 20, dst, field, msg, "")
		if o.Set && !o.Null && !phoneOK(strings.TrimSpace(o.Value)) {
			v.Add(field, apperr.FieldInvalid, msg)
		}
	}
	phone(in.Phone, &c.Phone, "phone", "Nomor HP tidak valid.")
	phone(in.WhatsApp, &c.WhatsApp, "whatsapp", "Nomor WhatsApp tidak valid.")
	if in.Email.Set {
		e := ""
		if !in.Email.Null {
			e = strings.TrimSpace(in.Email.Value)
		}
		if e != "" {
			a, err := mail.ParseAddress(e)
			if err != nil || a.Address != e || !strings.Contains(e[strings.LastIndex(e, "@"):], ".") || len(e) > 160 {
				v.Add("email", apperr.FieldInvalid, "Format email tidak valid.")
			}
		}
		c.Email = e
	}
	str(in.TaxID, 30, &c.TaxID, "tax_id", "NPWP terlalu panjang.", "")
	str(in.Address, 300, &c.Address, "address", "Alamat terlalu panjang.", "")
	str(in.Note, 500, &c.Note, "note", "Catatan terlalu panjang.", "")
	if in.IsActiveBool.Set && !in.IsActiveBool.Null {
		c.IsActive = in.IsActiveBool.Value
	}
	return v.Err()
}

func (s *Service) CreateCustomer(ctx context.Context, p *auth.Principal, in CustomerInput) (*CustomerDetailResult, error) {
	c := &Customer{ID: id.New(), FarmID: p.FarmID, IsActive: true, TermDays: 14}
	if err := applyCustomer(c, in, true); err != nil {
		return nil, err
	}
	if err := s.st.insertCustomer(ctx, c, p.UserID); err != nil {
		return nil, internalErr(err)
	}
	if err := s.audit(ctx, "customer.create", "customer", c.ID, nil); err != nil {
		return nil, err
	}
	return &CustomerDetailResult{Customer: *c}, nil
}

func (s *Service) UpdateCustomer(ctx context.Context, p *auth.Principal, customerID string, version int, in CustomerInput) (*CustomerDetailResult, error) {
	if !validUUID(customerID) {
		return nil, apperr.NotFound()
	}
	c, err := s.st.getCustomer(ctx, p.FarmID, customerID, true)
	if err != nil {
		return nil, internalErr(err)
	}
	if c == nil {
		return nil, apperr.NotFound()
	}
	if c.Version != version {
		return nil, apperr.StaleVersion()
	}
	if err := applyCustomer(c, in, false); err != nil {
		return nil, err
	}
	ok, err := s.st.updateCustomer(ctx, c, version)
	if err != nil {
		return nil, internalErr(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	if err := s.audit(ctx, "customer.update", "customer", c.ID, nil); err != nil {
		return nil, err
	}
	stats, err := s.st.customerStats(ctx, p.FarmID, c.ID, s.today())
	if err != nil {
		return nil, internalErr(err)
	}
	return &CustomerDetailResult{Customer: *c, Stats: stats}, nil
}

// CustomerHistory memuat satu tab riwayat (kind: invoices | sales-orders | payments | shipments).
func (s *Service) CustomerHistory(ctx context.Context, p *auth.Principal, customerID, kind string, pg Page) (*Listed[HistoryRow], error) {
	if !validUUID(customerID) {
		return nil, apperr.NotFound()
	}
	var out Listed[HistoryRow]
	var found bool
	err := s.read(ctx, func(ctx context.Context) error {
		c, err := s.st.getCustomer(ctx, p.FarmID, customerID, false)
		if err != nil || c == nil {
			return err
		}
		found = true
		var rows []HistoryRow
		switch kind {
		case "invoices":
			rows, out.Total, err = s.st.historyInvoices(ctx, p.FarmID, customerID, s.today(), pg)
		case "sales-orders":
			rows, out.Total, err = s.st.historySalesOrders(ctx, p.FarmID, customerID, pg)
		case "payments":
			rows, out.Total, err = s.st.historyPayments(ctx, p.FarmID, customerID, pg)
		default:
			rows, out.Total, err = s.st.historyShipments(ctx, p.FarmID, customerID, pg)
		}
		out.Items, out.HasMore = trimPage(rows, pg.Limit)
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	if !found {
		return nil, apperr.NotFound()
	}
	return &out, nil
}
