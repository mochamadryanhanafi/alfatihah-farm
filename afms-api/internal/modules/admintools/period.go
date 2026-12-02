package admintools

import (
	"context"
	"fmt"
	"sort"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Status periode (period_status).
const (
	PeriodClosed = "closed"
	PeriodOpen   = "open" // dibuka kembali (atau belum pernah ditutup)
)

// Period adalah satu bulan kalender akuntansi.
type Period struct {
	ID           string
	FarmID       string
	Year, Month  int
	Status       string
	ClosedAt     *time.Time
	ClosedBy     *Ref
	Note         string
	ReopenedAt   *time.Time
	ReopenedBy   *Ref
	ReopenReason string
	Pending      int // Adjustment pending yang menyasar dokumen di periode ini
	Version      int
}

// Key = "YYYY-MM".
func (p *Period) Key() string { return FormatPeriod(p.Year, p.Month) }

// PeriodFilter adalah saringan daftar periode.
type PeriodFilter struct {
	FarmID  string
	Q       string
	Status  string
	Year    int
	Desc    bool
	Limit   int
	AfterYM int // kursor: ym() periode terakhir halaman sebelumnya; -1 = awal
}

// PeriodSummary adalah angka ringkasan (seluruh farm, tak ikut saringan).
type PeriodSummary struct {
	ClosedCount        int
	LastClosed         string // "YYYY-MM" atau ""
	PendingAdjustments int
}

// PeriodRepo adalah port penyimpanan periode.
type PeriodRepo interface {
	// List mengembalikan satu halaman periode yang pernah ditutup, total (ikut saringan), ringkasan, dan
	// ym() periode `closed` terakhir di farm (-1 bila tak ada) untuk menghitung allowed_actions.
	List(ctx context.Context, f PeriodFilter) (items []Period, total int, sum PeriodSummary, lastClosedYM int, err error)
	Get(ctx context.Context, farmID, id string) (*Period, error)
	// GetMonth membaca baris bulan itu tanpa mengunci; nil, nil bila belum ada.
	GetMonth(ctx context.Context, farmID string, year, month int) (*Period, error)
	// LockMonth memastikan baris (terbuka) ada lalu menguncinya FOR UPDATE: transaksi yang sedang memposting
	// (period.IsClosed → FOR SHARE) menahan penutupan, dan posting sesudahnya melihat status baru.
	LockMonth(ctx context.Context, farmID string, year, month int) (*Period, error)
	// LockID mengunci periode menurut id; nil, nil bila tidak ada di farm.
	LockID(ctx context.Context, farmID, id string) (*Period, error)
	MarkClosed(ctx context.Context, p *Period, by, note string) error
	MarkReopened(ctx context.Context, p *Period, by, reason string) error
	HasClosedAfter(ctx context.Context, farmID string, year, month int) (bool, error)
	CountPendingAdjustments(ctx context.Context, farmID, period string) (int, error)
	// EnsureOpenRow menyiapkan baris terbuka bulan itu agar penguncian efektif (INSERT … ON CONFLICT DO NOTHING).
	EnsureOpenRow(ctx context.Context, farmID string, year, month int) error
}

// PeriodService memuat aturan periode.
type PeriodService struct {
	d        *db.DB
	repo     PeriodRepo
	warnings []WarningSource
	now      func() time.Time
}

// NewPeriodService membuat layanan; warnings boleh kosong (hanya peringatan Adjustment pending).
func NewPeriodService(d *db.DB, repo PeriodRepo, warnings []WarningSource) *PeriodService {
	return &PeriodService{d: d, repo: repo, warnings: warnings, now: time.Now}
}

// SetClock mengganti jam (uji).
func (s *PeriodService) SetClock(now func() time.Time) { s.now = now }

// Warning adalah satu peringatan nasihat.
type Warning struct {
	Code    string
	Message string
	Count   int
}

// Preview adalah isi modal Tutup Periode.
type Preview struct {
	Period     string
	From, To   time.Time
	CanClose   bool
	ReasonCode string // not_ended | already_closed bila !CanClose
	Warnings   []Warning
}

var warningOrder = map[string]int{"draft_sales_orders": 0, "draft_weigh_notes": 1, "draft_payrolls": 2, "unapproved_mortalities": 3, "pending_adjustments": 4}

func warningMessage(code string, n int) string {
	switch code {
	case "draft_sales_orders":
		return fmt.Sprintf("%d sales order masih draft pada periode ini.", n)
	case "draft_weigh_notes":
		return fmt.Sprintf("%d nota timbang masih draft pada periode ini.", n)
	case "draft_payrolls":
		return fmt.Sprintf("%d slip gaji masih draft pada periode ini.", n)
	case "unapproved_mortalities":
		return fmt.Sprintf("%d kematian ternak belum disetujui pada periode ini.", n)
	case "pending_adjustments":
		return fmt.Sprintf("%d adjustment menunggu persetujuan pada periode ini.", n)
	}
	return fmt.Sprintf("%d butir belum selesai pada periode ini.", n)
}

func (s *PeriodService) collectWarnings(ctx context.Context, farmID string, year, month int) ([]Warning, error) {
	var out []Warning
	for _, src := range s.warnings {
		ws, err := src.Warnings(ctx, farmID, monthStart(year, month), monthEnd(year, month))
		if err != nil {
			return nil, err
		}
		for _, w := range ws {
			if w.Count > 0 {
				out = append(out, Warning{Code: w.Code, Count: w.Count, Message: warningMessage(w.Code, w.Count)})
			}
		}
	}
	n, err := s.repo.CountPendingAdjustments(ctx, farmID, FormatPeriod(year, month))
	if err != nil {
		return nil, err
	}
	if n > 0 {
		out = append(out, Warning{Code: "pending_adjustments", Count: n, Message: warningMessage("pending_adjustments", n)})
	}
	sort.SliceStable(out, func(i, j int) bool { return warningOrder[out[i].Code] < warningOrder[out[j].Code] })
	return out, nil
}

func (s *PeriodService) ended(year, month int) bool {
	t := today(s.now())
	return ym(year, month) < ym(t.Year(), int(t.Month()))
}

// List — GET /v1/accounting-periods.
func (s *PeriodService) List(ctx context.Context, p *auth.Principal, f PeriodFilter) ([]Period, int, PeriodSummary, int, error) {
	f.FarmID = p.FarmID
	if f.Status != "" && f.Status != PeriodClosed && f.Status != PeriodOpen {
		return nil, 0, PeriodSummary{}, 0, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	items, total, sum, last, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, 0, PeriodSummary{}, 0, apperr.Internal(err)
	}
	return items, total, sum, last, nil
}

// Preview — GET /v1/accounting-periods/preview?period=YYYY-MM. Tanpa efek tulis pada data bisnis; hanya
// menyiapkan baris terbuka bulan itu (agar penutupan selanjutnya aman terhadap transaksi yang sedang memposting).
func (s *PeriodService) Preview(ctx context.Context, p *auth.Principal, period string) (*Preview, error) {
	year, month, ok := ParsePeriod(period)
	if !ok {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Periode tidak valid.",
			apperr.Field{Field: "period", Code: apperr.FieldInvalid, Message: "Periode tidak valid."})
	}
	pv := &Preview{Period: FormatPeriod(year, month), From: monthStart(year, month), To: monthEnd(year, month), Warnings: []Warning{}}
	if err := s.repo.EnsureOpenRow(ctx, p.FarmID, year, month); err != nil {
		return nil, apperr.Internal(err)
	}
	cur, err := s.repo.GetMonth(ctx, p.FarmID, year, month)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	switch {
	case cur != nil && cur.Status == PeriodClosed:
		pv.ReasonCode = "already_closed"
	case !s.ended(year, month):
		pv.ReasonCode = "not_ended"
	default:
		pv.CanClose = true
	}
	ws, err := s.collectWarnings(ctx, p.FarmID, year, month)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if ws != nil {
		pv.Warnings = ws
	}
	return pv, nil
}

// CloseInput adalah isian Tutup Periode.
type CloseInput struct {
	Period              string
	Note                string
	AcknowledgeWarnings bool
}

const maxPeriodNote = 500

// Close — POST /v1/accounting-periods. created=true → 201, selain itu 200 (periode dibuka kembali lalu ditutup lagi).
func (s *PeriodService) Close(ctx context.Context, p *auth.Principal, in CloseInput) (*Period, bool, error) {
	var v apperr.Validation
	year, month, ok := ParsePeriod(in.Period)
	switch {
	case !ok:
		v.Add("period", apperr.FieldInvalid, "Periode tidak valid.")
	case !s.ended(year, month):
		v.Add("period", apperr.FieldOutOfRange, "Periode yang belum berakhir tidak dapat ditutup.")
	}
	note := trimRunes(in.Note)
	if runeLen(note) > maxPeriodNote {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, false, err
	}

	// Kunci baris periode SEBELUM memeriksa apa pun: posting yang sedang berjalan (FOR SHARE) selesai dulu,
	// posting berikutnya menunggu lalu melihat status closed.
	cur, err := s.repo.LockMonth(ctx, p.FarmID, year, month)
	if err != nil {
		return nil, false, apperr.Internal(err)
	}
	if cur.Status == PeriodClosed {
		return nil, false, apperr.StateConflict("Periode sudah ditutup.")
	}
	ws, err := s.collectWarnings(ctx, p.FarmID, year, month)
	if err != nil {
		return nil, false, apperr.Internal(err)
	}
	if len(ws) > 0 && !in.AcknowledgeWarnings {
		return nil, false, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "acknowledge_warnings", Code: apperr.FieldRequired,
				Message: fmt.Sprintf("Ada %d peringatan. Centang konfirmasi untuk melanjutkan.", len(ws))})
	}
	created := cur.ClosedAt == nil
	if err := s.repo.MarkClosed(ctx, cur, p.UserID, note); err != nil {
		return nil, false, apperr.Internal(err)
	}
	ch := map[string]any{"status": map[string]any{"old": PeriodOpen, "new": PeriodClosed}, "period": cur.Key()}
	if note != "" {
		ch["note"] = note
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "period.close", EntityType: "accounting_period", EntityID: cur.ID, Changes: ch}); err != nil {
		return nil, false, apperr.Internal(err)
	}
	out, err := s.repo.Get(ctx, p.FarmID, cur.ID)
	if err != nil || out == nil {
		return nil, false, apperr.Internal(fmt.Errorf("periode hilang setelah ditutup: %v", err))
	}
	return out, created, nil
}

// ReopenInput adalah isian Buka Kembali.
type ReopenInput struct {
	Reason  string
	Version *int
}

// Reopen — POST /v1/accounting-periods/{id}/reopen.
func (s *PeriodService) Reopen(ctx context.Context, p *auth.Principal, periodID string, in ReopenInput) (*Period, error) {
	var v apperr.Validation
	reason := trimRunes(in.Reason)
	validateReason(&v, "reason", reason, 5, 500, "Alasan wajib diisi (minimal 5 karakter).", "Alasan maksimal 500 karakter.")
	if in.Version == nil {
		v.Add("version", apperr.FieldRequired, "Field version wajib diisi.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	cur, err := s.repo.LockID(ctx, p.FarmID, periodID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if cur == nil {
		return nil, apperr.NotFound()
	}
	if cur.Status != PeriodClosed {
		return nil, apperr.StateConflict("Periode ini sudah terbuka.")
	}
	later, err := s.repo.HasClosedAfter(ctx, p.FarmID, cur.Year, cur.Month)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if later {
		return nil, apperr.StateConflict("Buka kembali periode setelahnya terlebih dahulu.")
	}
	if cur.Version != *in.Version {
		return nil, apperr.StaleVersion()
	}
	if err := s.repo.MarkReopened(ctx, cur, p.UserID, reason); err != nil {
		return nil, apperr.Internal(err)
	}
	ch := map[string]any{"status": map[string]any{"old": PeriodClosed, "new": PeriodOpen}, "period": cur.Key(), "reason": reason}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "period.reopen", EntityType: "accounting_period", EntityID: cur.ID, Changes: ch}); err != nil {
		return nil, apperr.Internal(err)
	}
	out, err := s.repo.Get(ctx, p.FarmID, cur.ID)
	if err != nil || out == nil {
		return nil, apperr.Internal(fmt.Errorf("periode hilang setelah dibuka: %v", err))
	}
	return out, nil
}

// validateReason memeriksa teks wajib berpanjang min–max (§5.1).
func validateReason(v *apperr.Validation, field, s string, min, max int, required, tooLong string) {
	switch n := runeLen(s); {
	case n == 0:
		v.Add(field, apperr.FieldRequired, required)
	case n < min:
		v.Add(field, apperr.FieldTooSmall, required)
	case n > max:
		v.Add(field, apperr.FieldTooLong, tooLong)
	}
}

// PeriodAllowedActions: reopen hanya bila closed, izin period.manage, dan tak ada periode sesudahnya yang closed.
func PeriodAllowedActions(p *auth.Principal, pd *Period, lastClosedYM int) []string {
	acts := []string{}
	if pd.Status == PeriodClosed && p.Can(PermPeriodManage) && ym(pd.Year, pd.Month) >= lastClosedYM {
		acts = append(acts, "reopen")
	}
	return acts
}
