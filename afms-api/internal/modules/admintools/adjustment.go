package admintools

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Enum Adjustment.
const (
	KindExpenseCorrection = "expense_correction"
	KindRevenueCorrection = "revenue_correction"
	AdjPending            = "pending"
	AdjApproved           = "approved"
	AdjRejected           = "rejected"

	maxAdjustmentAmount = 100_000_000_000
)

// Adjustment adalah pengajuan koreksi entri di periode tertutup (WA-15).
type Adjustment struct {
	ID, FarmID, Number string
	Kind, Status       string
	Source             SourceDoc
	SourcePeriod       string
	EffectiveDate      time.Time
	AmountDelta        int64
	Category           *Ref
	Description        string
	Reason             string
	RequestedBy        Ref
	RequestedAt        time.Time
	DecidedBy          *Ref
	DecidedAt          *time.Time
	DecisionNote       string
	Result             *ResultRef
	Version            int
}

// ResultRef adalah entri koreksi yang dibuat saat disetujui.
type ResultRef struct {
	Type, ID, Number string
}

// AdjFilter adalah saringan daftar Adjustment.
type AdjFilter struct {
	FarmID       string
	Statuses     []string
	Kind         string
	SourcePeriod string
	Q            string
	Asc          bool
	Limit        int
	AfterAt      time.Time // kursor (requested_at, id)
	AfterID      string
}

// AdjSummary adalah ringkasan daftar (seluruh farm).
type AdjSummary struct{ Pending, Approved, Rejected int }

// ExpenseCorrection adalah entri biaya koreksi (source = system, nominal bertanda).
type ExpenseCorrection struct {
	FarmID      string
	Date        time.Time
	CategoryID  string
	AmountDelta int64
	Description string
	SourceRef   string
}

// AdjustmentRepo adalah port penyimpanan Adjustment dan sumber Biaya.
type AdjustmentRepo interface {
	List(ctx context.Context, f AdjFilter) ([]Adjustment, int, AdjSummary, error)
	Get(ctx context.Context, farmID, id string) (*Adjustment, error)
	// GetForUpdate mengunci baris (FOR UPDATE) agar persetujuan ganda serial.
	GetForUpdate(ctx context.Context, farmID, id string) (*Adjustment, error)
	Insert(ctx context.Context, a *Adjustment) error
	// Decide menyimpan keputusan bila versi cocok; ok=false = versi basi.
	Decide(ctx context.Context, a *Adjustment, expectVersion int) (bool, error)
	NextNumber(ctx context.Context, farmID string, date time.Time) (string, error)
	ExpenseSource(ctx context.Context, farmID, expenseID string) (*SourceDoc, error)
	ExpenseCategory(ctx context.Context, farmID, categoryID string) (*Ref, error)
	// PostExpense menulis baris Biaya koreksi (source = system, boleh negatif) di transaksi pemanggil.
	PostExpense(ctx context.Context, in ExpenseCorrection) (Ref, error)
}

// AdjustmentService memuat aturan Adjustment.
type AdjustmentService struct {
	d       *db.DB
	repo    AdjustmentRepo
	revenue RevenueCorrection // boleh nil: revenue_correction → 501
	now     func() time.Time
}

// NewAdjustmentService membuat layanan.
func NewAdjustmentService(d *db.DB, repo AdjustmentRepo, revenue RevenueCorrection) *AdjustmentService {
	return &AdjustmentService{d: d, repo: repo, revenue: revenue, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *AdjustmentService) SetClock(now func() time.Time) { s.now = now }

func requireFinance(p *auth.Principal) error {
	if !p.Can(PermFinanceView) {
		return apperr.Forbidden()
	}
	return nil
}

// List — GET /v1/adjustments.
func (s *AdjustmentService) List(ctx context.Context, p *auth.Principal, f AdjFilter) ([]Adjustment, int, AdjSummary, error) {
	if err := requireFinance(p); err != nil {
		return nil, 0, AdjSummary{}, err
	}
	f.FarmID = p.FarmID
	for _, st := range f.Statuses {
		if st != AdjPending && st != AdjApproved && st != AdjRejected {
			return nil, 0, AdjSummary{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	if f.Kind != "" && f.Kind != KindExpenseCorrection && f.Kind != KindRevenueCorrection {
		return nil, 0, AdjSummary{}, apperr.BadRequest("Parameter kind tidak dikenal.")
	}
	if f.SourcePeriod != "" {
		if _, _, ok := ParsePeriod(f.SourcePeriod); !ok {
			return nil, 0, AdjSummary{}, apperr.BadRequest("Parameter period harus berformat YYYY-MM.")
		}
	}
	items, total, sum, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, 0, AdjSummary{}, apperr.Internal(err)
	}
	return items, total, sum, nil
}

// Get — GET /v1/adjustments/{id}.
func (s *AdjustmentService) Get(ctx context.Context, p *auth.Principal, adjID string) (*Adjustment, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	if !id.Valid(adjID) {
		return nil, apperr.NotFound()
	}
	a, err := s.repo.Get(ctx, p.FarmID, adjID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if a == nil {
		return nil, apperr.NotFound()
	}
	return a, nil
}

// AdjustmentInput adalah isian Ajukan Adjustment.
type AdjustmentInput struct {
	Kind          string
	SourceID      string
	EffectiveDate *string
	AmountDelta   *int64
	CategoryID    *string
	Description   *string
	Reason        string
}

// Create — POST /v1/adjustments. Tidak mengubah angka apa pun.
func (s *AdjustmentService) Create(ctx context.Context, p *auth.Principal, in AdjustmentInput) (*Adjustment, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	now := s.now()
	var v apperr.Validation

	switch in.Kind {
	case KindExpenseCorrection, KindRevenueCorrection:
	default:
		v.Add("kind", apperr.FieldRequired, "Jenis adjustment wajib dipilih.")
	}
	if !id.Valid(in.SourceID) {
		v.Add("source_id", apperr.FieldRequired, "Dokumen sumber wajib dipilih.")
	}
	eff := today(now)
	if in.EffectiveDate != nil && *in.EffectiveDate != "" {
		d, err := httpx.ParseDate(*in.EffectiveDate)
		switch {
		case err != nil:
			v.Add("effective_date", apperr.FieldInvalid, "Tanggal efektif tidak valid.")
		case d.After(today(now)):
			v.Add("effective_date", apperr.FieldOutOfRange, "Tanggal efektif tidak boleh di masa depan.")
		default:
			eff = d
		}
	}
	switch {
	case in.AmountDelta == nil:
		v.Add("amount_delta", apperr.FieldRequired, "Nominal koreksi wajib diisi.")
	case *in.AmountDelta == 0:
		v.Add("amount_delta", apperr.FieldInvalid, "Nominal koreksi tidak boleh 0.")
	case *in.AmountDelta > maxAdjustmentAmount || *in.AmountDelta < -maxAdjustmentAmount:
		v.Add("amount_delta", apperr.FieldTooLarge, "Nominal koreksi terlalu besar.")
	}
	desc := ""
	if in.Description != nil {
		desc = trimRunes(*in.Description)
		if runeLen(desc) > 200 {
			v.Add("description", apperr.FieldTooLong, "Keterangan maksimal 200 karakter.")
		}
	}
	reason := trimRunes(in.Reason)
	validateReason(&v, "reason", reason, 5, 500, "Alasan wajib diisi (minimal 5 karakter).", "Alasan maksimal 500 karakter.")
	catID := ""
	if in.CategoryID != nil && *in.CategoryID != "" {
		if !id.Valid(*in.CategoryID) {
			v.Add("category_id", apperr.FieldNotFound, "Kategori tidak ditemukan.")
		} else {
			catID = *in.CategoryID
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// Sumber dokumen (harus ada di farm → 404, dan berada di periode closed).
	var src *SourceDoc
	var err error
	if in.Kind == KindExpenseCorrection {
		src, err = s.repo.ExpenseSource(ctx, p.FarmID, in.SourceID)
	} else {
		if s.revenue == nil {
			return nil, apperr.NotImplemented()
		}
		src, err = s.revenue.Source(ctx, p.FarmID, in.SourceID)
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if src == nil {
		return nil, apperr.NotFound()
	}
	src.Type = map[string]string{KindExpenseCorrection: "expense", KindRevenueCorrection: "revenue"}[in.Kind]

	if src.Void {
		v.Add("source_id", apperr.FieldNotAllowed, "Dokumen sumber sudah dibatalkan dan tidak dapat dikoreksi.")
	} else {
		closed, err := period.IsClosed(ctx, s.d.Q(ctx), p.FarmID, src.Date)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if !closed {
			v.Add("source_id", apperr.FieldNotAllowed, "Dokumen sumber tidak berada di periode yang ditutup. Ubah langsung.")
		}
	}
	// Kategori: bawaan = kategori dokumen sumber.
	cat := &Ref{ID: src.CategoryID, Name: src.CategoryName}
	if src.CategoryID == "" {
		cat = nil
	}
	if catID != "" {
		var c *Ref
		if in.Kind == KindExpenseCorrection {
			c, err = s.repo.ExpenseCategory(ctx, p.FarmID, catID)
		} else {
			c, err = s.revenue.Category(ctx, p.FarmID, catID)
		}
		if err != nil {
			return nil, apperr.Internal(err)
		}
		if c == nil {
			v.Add("category_id", apperr.FieldNotFound, "Kategori tidak ditemukan.")
		} else {
			cat = c
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.checkEffectiveOpen(ctx, p.FarmID, eff); err != nil {
		return nil, err
	}

	number, err := s.repo.NextNumber(ctx, p.FarmID, eff)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	a := &Adjustment{
		ID: id.New(), FarmID: p.FarmID, Number: number, Kind: in.Kind, Status: AdjPending, Source: *src,
		SourcePeriod: FormatPeriod(src.Date.Year(), int(src.Date.Month())), EffectiveDate: eff,
		AmountDelta: *in.AmountDelta, Category: cat, Description: desc, Reason: reason,
		RequestedBy: Ref{ID: p.UserID, Name: p.Name}, RequestedAt: now, Version: 1,
	}
	if err := s.repo.Insert(ctx, a); err != nil {
		return nil, apperr.Internal(err)
	}
	// Audit tanpa nominal mentah.
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "adjustment.create", EntityType: "adjustment", EntityID: a.ID, Changes: map[string]any{
		"number": a.Number, "kind": a.Kind, "source": src.Number, "source_period": a.SourcePeriod, "reason": reason,
	}}); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.reload(ctx, p, a.ID)
}

func (s *AdjustmentService) reload(ctx context.Context, p *auth.Principal, adjID string) (*Adjustment, error) {
	out, err := s.repo.Get(ctx, p.FarmID, adjID)
	if err != nil || out == nil {
		return nil, apperr.Internal(fmt.Errorf("adjustment hilang setelah disimpan: %v", err))
	}
	return out, nil
}

// checkEffectiveOpen menolak tanggal efektif di periode closed (juga mengunci baris periode FOR SHARE).
func (s *AdjustmentService) checkEffectiveOpen(ctx context.Context, farmID string, eff time.Time) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, eff)
	if err != nil {
		return apperr.Internal(err)
	}
	if closed {
		return apperr.Unprocessable(apperr.CodePeriodClosed, "Tanggal efektif harus di periode yang masih terbuka.",
			apperr.Field{Field: "effective_date", Code: string(apperr.CodePeriodClosed), Message: "Tanggal efektif harus di periode yang masih terbuka."})
	}
	return nil
}

// DecisionInput adalah isian Setujui/Tolak.
type DecisionInput struct {
	Note    string
	Version *int
}

// load mengunci Adjustment, memeriksa pengaju ≠ pemutus dan status pending, lalu versi (§6.6, urutan tabel galat).
func (s *AdjustmentService) loadForDecision(ctx context.Context, p *auth.Principal, adjID string, version int) (*Adjustment, error) {
	if !id.Valid(adjID) {
		return nil, apperr.NotFound()
	}
	a, err := s.repo.GetForUpdate(ctx, p.FarmID, adjID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if a == nil {
		return nil, apperr.NotFound()
	}
	if a.RequestedBy.ID == p.UserID {
		e := apperr.Forbidden()
		e.Message = "Pengaju tidak dapat menyetujui atau menolak adjustment sendiri."
		return nil, e
	}
	if a.Status != AdjPending {
		return nil, apperr.StateConflict("Adjustment sudah diputuskan.")
	}
	if a.Version != version {
		return nil, apperr.StaleVersion()
	}
	return a, nil
}

func versionRequired(v *apperr.Validation, version *int) {
	if version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
}

// Approve — POST /v1/adjustments/{id}/approve. Satu transaksi: status, entri koreksi, audit.
func (s *AdjustmentService) Approve(ctx context.Context, p *auth.Principal, adjID string, in DecisionInput) (*Adjustment, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	var v apperr.Validation
	note := trimRunes(in.Note)
	if runeLen(note) > 300 {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 300 karakter.")
	}
	versionRequired(&v, in.Version)
	if err := v.Err(); err != nil {
		return nil, err
	}
	a, err := s.loadForDecision(ctx, p, adjID, *in.Version)
	if err != nil {
		return nil, err
	}
	if err := s.checkEffectiveOpen(ctx, p.FarmID, a.EffectiveDate); err != nil {
		return nil, err
	}

	ref := "adjustment-" + a.Number
	desc := a.Description
	if desc == "" {
		desc = fmt.Sprintf("Koreksi %s (%s)", a.Source.Number, a.Number)
	}
	catID := ""
	if a.Category != nil {
		catID = a.Category.ID
	}
	var res Ref
	switch a.Kind {
	case KindExpenseCorrection:
		res, err = s.repo.PostExpense(ctx, ExpenseCorrection{FarmID: p.FarmID, Date: a.EffectiveDate, CategoryID: catID,
			AmountDelta: a.AmountDelta, Description: desc, SourceRef: ref})
	default:
		if s.revenue == nil {
			return nil, apperr.NotImplemented()
		}
		res, err = s.revenue.Post(ctx, RevenueCorrectionInput{FarmID: p.FarmID, Date: a.EffectiveDate, CategoryID: catID,
			AmountDelta: a.AmountDelta, Description: desc, SourceRef: ref})
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	now := s.now()
	a.Status, a.DecidedBy, a.DecidedAt, a.DecisionNote = AdjApproved, &Ref{ID: p.UserID, Name: p.Name}, &now, note
	a.Result = &ResultRef{Type: a.Source.Type, ID: res.ID, Number: res.Name}
	ok, err := s.repo.Decide(ctx, a, *in.Version)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	ch := map[string]any{"status": map[string]any{"old": AdjPending, "new": AdjApproved}, "number": a.Number, "result": res.Name}
	if note != "" {
		ch["note"] = note
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "adjustment.approve", EntityType: "adjustment", EntityID: a.ID, Changes: ch}); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.reload(ctx, p, a.ID)
}

// Reject — POST /v1/adjustments/{id}/reject. Tidak ada entri.
func (s *AdjustmentService) Reject(ctx context.Context, p *auth.Principal, adjID string, in DecisionInput) (*Adjustment, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	var v apperr.Validation
	note := trimRunes(in.Note)
	validateReason(&v, "note", note, 5, 500, "Alasan wajib diisi (minimal 5 karakter).", "Alasan maksimal 500 karakter.")
	versionRequired(&v, in.Version)
	if err := v.Err(); err != nil {
		return nil, err
	}
	a, err := s.loadForDecision(ctx, p, adjID, *in.Version)
	if err != nil {
		return nil, err
	}
	now := s.now()
	a.Status, a.DecidedBy, a.DecidedAt, a.DecisionNote = AdjRejected, &Ref{ID: p.UserID, Name: p.Name}, &now, note
	ok, err := s.repo.Decide(ctx, a, *in.Version)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if !ok {
		return nil, apperr.StaleVersion()
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "adjustment.reject", EntityType: "adjustment", EntityID: a.ID,
		Changes: map[string]any{"status": map[string]any{"old": AdjPending, "new": AdjRejected}, "number": a.Number, "note": note}}); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.reload(ctx, p, a.ID)
}

// AdjustmentAllowedActions: approve/reject hanya pending + period.approve + pemanggil bukan pengaju.
func AdjustmentAllowedActions(p *auth.Principal, a *Adjustment) []string {
	acts := []string{}
	if a.Status == AdjPending && p.Can(PermPeriodApprove) && a.RequestedBy.ID != p.UserID {
		acts = append(acts, "approve", "reject")
	}
	return acts
}
