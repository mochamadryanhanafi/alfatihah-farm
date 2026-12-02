package expense

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

const (
	PermView   = "finance.view"
	PermManage = "finance.manage"

	maxAmount      = 999_999_999_999
	maxDescription = 200
)

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai.
// Dipakai PATCH parsial: field yang tidak dikirim tidak berubah; null mengosongkan field opsional.
type Opt[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// Input adalah isian Catat/Ubah Biaya.
type Input struct {
	Date        Opt[string] // YYYY-MM-DD
	CategoryID  Opt[string]
	Amount      Opt[int64]
	SupplierID  Opt[string]
	Description Opt[string]
	PenID       Opt[string]
	Eartag      Opt[string]
	PartnerID   Opt[string]
	ProductID   Opt[string]
}

// Deps adalah ketergantungan Service.
type Deps struct {
	Repo    Repo
	Periods Periods
	Refs    Refs
}

// Service memuat aturan bisnis biaya.
type Service struct {
	repo    Repo
	periods Periods
	refs    Refs
	now     func() time.Time
}

func NewService(deps Deps) *Service {
	return &Service{repo: deps.Repo, periods: deps.Periods, refs: deps.Refs, now: time.Now}
}

func (s *Service) List(ctx context.Context, p *auth.Principal, f Filter) ([]Expense, int, Summary, error) {
	f.FarmID = p.FarmID
	if f.Group != "" && !Groups[f.Group] {
		return nil, 0, Summary{}, apperr.BadRequest("Parameter group tidak dikenal.")
	}
	for _, st := range f.Status {
		if st != StatusPosted && st != StatusVoid {
			return nil, 0, Summary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	items, total, sum, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, 0, Summary{}, apperr.Internal(err)
	}
	return items, total, sum, nil
}

func (s *Service) Get(ctx context.Context, p *auth.Principal, expenseID string) (*Expense, error) {
	if !id.Valid(expenseID) { // bukan UUID → tak mungkin ada; tanpa ini PostgreSQL menolak konversi tipe dan jadi 500
		return nil, apperr.NotFound()
	}
	e, err := s.repo.Get(ctx, p.FarmID, expenseID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if e == nil {
		return nil, apperr.NotFound() // termasuk milik farm lain
	}
	return e, nil
}

// Create mencatat biaya manual berstatus posted (tombol "Posting Biaya").
func (s *Service) Create(ctx context.Context, p *auth.Principal, in Input) (*Expense, error) {
	now := s.now()
	e := &Expense{
		ID: id.New(), FarmID: p.FarmID, Source: SourceManual, Status: StatusPosted,
		CreatedBy: &Ref{ID: p.UserID, Name: p.Name}, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	// Pada POST, field wajib yang tidak dikirim diperlakukan sebagai kosong.
	in.Date.Set, in.CategoryID.Set, in.Amount.Set = true, true, true
	if err := s.apply(ctx, e, in); err != nil {
		return nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, e.Date); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, apperr.Internal(err)
	}
	return e, nil
}

// Update mengubah biaya manual berstatus posted; tanggal lama dan baru harus di periode terbuka.
func (s *Service) Update(ctx context.Context, p *auth.Principal, expenseID string, version int, in Input) (*Expense, error) {
	e, err := s.Get(ctx, p, expenseID)
	if err != nil {
		return nil, err
	}
	if e.Source != SourceManual {
		return nil, apperr.StateConflict(fmt.Sprintf("Biaya ini dibuat otomatis oleh sistem (%s) dan tidak dapat diubah di sini. Koreksi dari transaksi sumbernya.", e.SourceRef))
	}
	if e.Status != StatusPosted {
		return nil, apperr.StateConflict("Biaya yang sudah di-void tidak dapat diubah.")
	}
	if e.Version != version {
		return nil, apperr.StaleVersion()
	}
	oldDate := e.Date
	if err := s.apply(ctx, e, in); err != nil {
		return nil, err
	}
	if err := s.checkPeriod(ctx, p.FarmID, oldDate); err != nil {
		return nil, err
	}
	if !e.Date.Equal(oldDate) {
		if err := s.checkPeriod(ctx, p.FarmID, e.Date); err != nil {
			return nil, err
		}
	}
	e.UpdatedAt = s.now()
	ok, err := s.repo.Update(ctx, e, version)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion() // kalah balapan dengan pembaruan lain
	}
	e.Version = version + 1
	return e, nil
}

// apply memvalidasi field yang dikirim dan menerapkannya ke e.
// Urutan (docs §5.1): validasi field (semua galat sekaligus) → reference_not_found.
func (s *Service) apply(ctx context.Context, e *Expense, in Input) error {
	var v apperr.Validation
	farm := e.FarmID

	if in.Date.Set {
		d, err := httpx.ParseDate(in.Date.Value)
		if in.Date.Null || in.Date.Value == "" || err != nil {
			v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
		} else {
			e.Date = d
		}
	}
	if in.CategoryID.Set {
		switch {
		case in.CategoryID.Null || in.CategoryID.Value == "":
			v.Add("category_id", apperr.FieldRequired, "Kategori biaya wajib dipilih.")
		default:
			c, err := s.refs.Category(ctx, farm, in.CategoryID.Value)
			if err != nil {
				return apperr.Internal(err)
			}
			if c == nil {
				v.Add("category_id", apperr.FieldNotFound, "Kategori biaya wajib dipilih.")
			} else {
				e.Category = *c
			}
		}
	}
	if in.Amount.Set {
		switch {
		case in.Amount.Null || in.Amount.Value <= 0:
			v.Add("amount", apperr.FieldRequired, "Nominal wajib diisi dan lebih dari 0.")
		case in.Amount.Value > maxAmount:
			v.Add("amount", apperr.FieldTooLarge, "Nominal terlalu besar.")
		default:
			e.Amount = in.Amount.Value
		}
	}
	if in.Description.Set {
		d := strings.TrimSpace(in.Description.Value)
		if len([]rune(d)) > maxDescription {
			v.Add("description", apperr.FieldTooLong, "Keterangan maksimal 200 karakter.")
		} else {
			e.Description = d
		}
	}
	// Rujukan opsional ber-ID: null/kosong mengosongkan, selain itu harus ada di farm.
	optRef := func(o Opt[string], field, msg string, lookup func(context.Context, string, string) (*Ref, error), dst **Ref) error {
		if !o.Set {
			return nil
		}
		if o.Null || o.Value == "" {
			*dst = nil
			return nil
		}
		r, err := lookup(ctx, farm, o.Value)
		if err != nil {
			return apperr.Internal(err)
		}
		if r == nil {
			v.Add(field, apperr.FieldNotFound, msg)
			return nil
		}
		*dst = r
		return nil
	}
	if err := optRef(in.SupplierID, "supplier_id", "Supplier tidak ditemukan.", s.refs.Supplier, &e.Supplier); err != nil {
		return err
	}
	if err := optRef(in.PenID, "pen_id", "Kandang tidak ditemukan.", s.refs.Pen, &e.Allocation.Pen); err != nil {
		return err
	}
	if err := optRef(in.PartnerID, "partner_id", "Mitra tidak ditemukan.", s.refs.Partner, &e.Allocation.Partner); err != nil {
		return err
	}
	if err := optRef(in.ProductID, "product_id", "Produk tidak ditemukan.", s.refs.Product, &e.Allocation.Product); err != nil {
		return err
	}
	if err := v.Err(); err != nil {
		return err
	}

	if in.Eartag.Set {
		tag := strings.ToUpper(strings.TrimSpace(in.Eartag.Value))
		if in.Eartag.Null || tag == "" {
			e.Allocation.Livestock = nil
			return nil
		}
		ls, err := s.refs.LivestockByEartag(ctx, farm, tag)
		if err != nil {
			return apperr.Internal(err)
		}
		if ls == nil {
			return apperr.Unprocessable(apperr.CodeReferenceNotFound,
				fmt.Sprintf("Ternak dengan eartag %q tidak ditemukan.", tag),
				apperr.Field{Field: "eartag", Code: apperr.FieldNotFound, Message: "Ternak dengan eartag ini tidak ditemukan."})
		}
		e.Allocation.Livestock = ls
		// Kandang dan mitra terisi otomatis dari ternak bila dikosongkan; nilai kiriman klien tidak ditimpa.
		if e.Allocation.Pen == nil {
			e.Allocation.Pen = ls.Pen
		}
		if e.Allocation.Partner == nil {
			e.Allocation.Partner = ls.Partner
		}
	}
	return nil
}

func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time) error {
	closed, err := s.periods.IsClosed(ctx, farmID, date)
	if err != nil {
		return apperr.Internal(err)
	}
	if !closed {
		return nil
	}
	// Kalimat banner dari layar AFMS-602 (Form-Biaya-Tutup); pesan field = teks bantu field Tanggal.
	msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulan[date.Month()-1], date.Year())
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg,
		apperr.Field{Field: "date", Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
}

var bulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// AllowedActions = izin pengguna × sumber × status, periode dianggap terbuka (respons tulis: tulis berhasil berarti periode terbuka).
func AllowedActions(p *auth.Principal, e *Expense) []string { return AllowedActionsIn(p, e, false) }

// AllowedActionsIn menambahkan keadaan periode (kontrak 07 §6.15): di periode TERTUTUP hanya "adjust" (period.adjust +
// finance.view, biaya posted); di periode terbuka: "edit" (expense.manage, manual, posted) dan "void" (finance.void +
// finance.view, manual, posted).
func AllowedActionsIn(p *auth.Principal, e *Expense, periodClosed bool) []string {
	actions := []string{}
	if e.Status != StatusPosted {
		return actions
	}
	if periodClosed {
		if p.Can("period.adjust") && p.CanSeeMoney() {
			actions = append(actions, "adjust")
		}
		return actions
	}
	if e.Source == SourceManual {
		if p.Can(PermManage) {
			actions = append(actions, "edit")
		}
		if p.Can("finance.void") && p.CanSeeMoney() {
			actions = append(actions, "void")
		}
	}
	return actions
}

// PeriodClosed melaporkan apakah tanggal berada di periode tertutup (untuk allowed_actions pada GET).
func (s *Service) PeriodClosed(ctx context.Context, farmID string, date time.Time) (bool, error) {
	closed, err := s.periods.IsClosed(ctx, farmID, date)
	if err != nil {
		return false, apperr.Internal(err)
	}
	return closed, nil
}
