package ternak

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// --- ternak keluar ------------------------------------------------------------------------------------

// ListExits — GET /v1/livestock-exits.
func (s *Service) ListExits(ctx context.Context, p *auth.Principal, f ExitFilter, pg pageParams) (*ListResult, error) {
	var items []Exit
	var total int
	var sum ExitSummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listExits(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.exitSummary(ctx, p.FarmID, f.From, f.To)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	var ps []*Place
	for i := range items {
		ps = append(ps, &items[i].Livestock.Loc, &items[i].OriginLoc)
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]exitItemView, 0, len(items))
	for i := range items {
		out = append(out, exitItem(p, &items[i]))
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"sold_count": sum.Sold, "dead_count": sum.Dead, "slaughtered_count": sum.Slaughtered, "total_count": sum.Total}}, nil
}

// GetExit — GET /v1/livestock-exits/{id}.
func (s *Service) GetExit(ctx context.Context, p *auth.Principal, eid string) (any, error) {
	e, err := s.loadExit(ctx, p.FarmID, eid)
	if err != nil {
		return nil, err
	}
	return exitDetail(p, e), nil
}

func (s *Service) loadExit(ctx context.Context, farm, eid string) (*Exit, error) {
	if !validID(eid) {
		return nil, apperr.NotFound()
	}
	e, err := s.st.getExit(ctx, farm, eid)
	if err != nil {
		return nil, internal(err)
	}
	if e == nil {
		return nil, apperr.NotFound()
	}
	if err := s.fillPlaces(ctx, farm, &e.Livestock.Loc, &e.OriginLoc); err != nil {
		return nil, err
	}
	return e, nil
}

// ExitInput adalah isian POST /v1/livestock-exits.
type ExitInput struct {
	LivestockID string
	Category    string
	ExitDate    string
	ExitWeightG *int64
	Destination string
	Notes       string
}

const (
	msgExitPick     = "Pilih ternak yang akan dicatat keluar."
	bannerExitForm  = "Ada isian wajib yang belum lengkap. Periksa ternak yang dipilih."
	msgInQuarantine = "Ternak sedang dikarantina. Akhiri karantina terlebih dahulu."
)

// CreateExit — POST /v1/livestock-exits (🔁): ternak keluar manual (hibah / pindah farm / lainnya).
func (s *Service) CreateExit(ctx context.Context, p *auth.Principal, in ExitInput) (any, error) {
	farm := p.FarmID
	today := s.today()
	cfg, err := s.cfg(ctx, farm)
	if err != nil {
		return nil, err
	}
	v := &vld{}
	var l *Livestock
	if in.LivestockID == "" || !validID(in.LivestockID) {
		v.add("livestock_id", apperr.FieldRequired, msgExitPick)
	} else if l, err = s.st.getLivestock(ctx, farm, in.LivestockID, true); err != nil {
		return nil, internal(err)
	} else if l == nil {
		v.add("livestock_id", apperr.FieldNotFound, msgExitPick)
	} else if l.Status != StatusActive {
		v.add("livestock_id", apperr.FieldNotAllowed, msgExitPick)
		l = nil
	}
	switch in.Category {
	case ExitGrant, ExitFarmTransfer, ExitOther:
	case "":
		v.add("category", apperr.FieldRequired, "Jenis keluar wajib dipilih.")
	default:
		v.add("category", apperr.FieldNotAllowed, "Jenis keluar wajib dipilih.")
	}
	date := today
	if strings.TrimSpace(in.ExitDate) != "" {
		if d, ok := parseDate(v, "exit_date", in.ExitDate, "Tanggal keluar tidak valid.", today, msgFutureDate); ok {
			date = d
		}
	}
	if l != nil && dayNum(date) < dayNum(l.EntryDate) {
		v.add("exit_date", apperr.FieldTooSmall, "Tanggal keluar tidak boleh sebelum tanggal masuk ternak.")
	}
	if in.ExitWeightG != nil {
		eartag := ""
		if l != nil {
			eartag = l.Eartag
		}
		switch {
		case *in.ExitWeightG <= 0:
			v.add("exit_weight_g", apperr.FieldTooSmall, "Bobot saat keluar harus lebih dari 0.")
		case *in.ExitWeightG > cfg.MaxWeightG:
			v.add("exit_weight_g", apperr.FieldOutOfRange, outOfRangeMsg(*in.ExitWeightG, eartag, cfg.MaxWeightG))
		}
	}
	dest, notes := strings.TrimSpace(in.Destination), strings.TrimSpace(in.Notes)
	maxLen(v, "destination", dest, 120, "Tujuan terlalu panjang.")
	maxLen(v, "notes", notes, 1000, "Catatan terlalu panjang.")
	if v.failed() {
		return nil, v.err(bannerExitForm, false)
	}
	if l.IsQuarantined {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, msgInQuarantine,
			apperr.Field{Field: "livestock_id", Code: apperr.FieldNotAllowed, Message: msgInQuarantine})
	}
	busy, err := s.ports.Commitments.InUse(ctx, farm, l.ID)
	if err != nil {
		return nil, internal(err)
	}
	if busy {
		return nil, apperr.StateConflict("Ternak sedang dipakai transaksi lain dan belum bisa dicatat keluar.")
	}
	e, err := s.recordExit(ctx, ExitRequest{FarmID: farm, LivestockID: l.ID, Category: in.Category, Date: date, ExitWeightG: in.ExitWeightG,
		Source: ExitSource{Type: SourceManual}, PIC: Ref{ID: p.UserID, Name: p.Name}, Destination: dest, Notes: notes, RecordedBy: p.UserID})
	if err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "livestock.exit", EntityType: "livestock_exit", EntityID: e.ID,
		Changes: map[string]any{"category": in.Category}}); err != nil {
		return nil, internal(err)
	}
	return s.GetExit(ctx, p, e.ID)
}

// ExitSource adalah rujukan transaksi sumber catatan keluar.
type ExitSource struct {
	Type   string // invoice | slaughter | mortality | manual
	ID     string
	Number string
}

// ExitRequest adalah permintaan mencatat ternak keluar (dipakai endpoint manual, kematian, dan modul lain lewat RecordExit).
type ExitRequest struct {
	FarmID       string
	LivestockID  string
	Category     string // exit_category
	Date         time.Time
	ExitWeightG  *int64
	Source       ExitSource
	CustomerID   string
	CustomerName string
	PIC          Ref
	Cause        string
	Destination  string
	Notes        string
	RecordedBy   string // user id (kosong untuk sistem)
}

var categoryStatus = map[string]string{ExitSold: StatusSoldAlive, ExitSlaughtered: StatusSlaughtered, ExitDead: StatusDead,
	ExitGrant: StatusExited, ExitFarmTransfer: StatusExited, ExitOther: StatusExited}

// recordExit memperbarui status ternak, menutup karantina, mengeluarkannya dari isi blok, dan membuat catatan KELUAR-….
// Wajib dalam transaksi pemanggil; mengunci baris ternak.
func (s *Service) recordExit(ctx context.Context, r ExitRequest) (*Exit, error) {
	status, ok := categoryStatus[r.Category]
	if !ok {
		return nil, internal(fmt.Errorf("ternak: kategori keluar tidak dikenal %q", r.Category))
	}
	l, err := s.st.getLivestock(ctx, r.FarmID, r.LivestockID, true)
	if err != nil {
		return nil, internal(err)
	}
	if l == nil {
		return nil, apperr.NotFound()
	}
	if l.Status != StatusActive {
		return nil, apperr.StateConflict("Ternak sudah keluar dari farm.")
	}
	number, err := docseq.Next(ctx, s.d.Q(ctx), r.FarmID, "KELUAR", r.Date)
	if err != nil {
		return nil, internal(err)
	}
	e := &Exit{ID: id.New(), Number: number, Livestock: l.LRef, Category: r.Category, Date: r.Date, OriginLoc: l.Loc, ExitWeightG: r.ExitWeightG,
		LastWeightG: l.LastWeightG, SourceType: r.Source.Type, SourceID: r.Source.ID, SourceNumber: r.Source.Number, CustomerID: r.CustomerID,
		CustomerName: r.CustomerName, PIC: r.PIC, Cause: r.Cause, Destination: r.Destination, Notes: r.Notes, RecordedAt: s.now()}
	if err := s.st.insertExit(ctx, r.FarmID, e, r.RecordedBy); err != nil {
		return nil, internal(err)
	}
	if ep, err := s.st.activeQuarantineOf(ctx, l.ID, true); err != nil {
		return nil, internal(err)
	} else if ep != nil {
		qs := QuarantineCleared
		if r.Category == ExitDead {
			qs = QuarantineDead
		}
		end := r.Date
		if dayNum(end) < dayNum(ep.StartDate) {
			end = ep.StartDate
		}
		if err := s.st.closeQuarantine(ctx, ep.ID, qs, end, nil, "", Ref{}, ""); err != nil {
			return nil, internal(err)
		}
	}
	if err := s.st.setStatus(ctx, l.ID, status); err != nil {
		return nil, internal(err)
	}
	if l.Loc.BlockID != "" {
		var w int64
		if l.LastWeightG != nil {
			w = *l.LastWeightG
		}
		if err := s.ports.Places.Adjust(ctx, r.FarmID, []BlockDelta{{BlockID: l.Loc.BlockID, Heads: -1, WeightG: -w}}); err != nil {
			return nil, internal(err)
		}
	}
	return e, nil
}

// --- kematian --------------------------------------------------------------------------------------------

// ListMortalities — GET /v1/mortalities.
func (s *Service) ListMortalities(ctx context.Context, p *auth.Principal, f MortalityFilter, pg pageParams) (*ListResult, error) {
	var items []Mortality
	var total int
	var sum MortalitySummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listMortalities(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.mortalitySummary(ctx, p.FarmID, f.From, f.To)
		return err
	})
	if err != nil {
		return nil, internal(err)
	}
	ps := make([]*Place, len(items))
	for i := range items {
		ps[i] = &items[i].Livestock.Loc
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]mortalityItemView, 0, len(items))
	for i := range items {
		out = append(out, mortalityItem(p, &items[i]))
	}
	summary := map[string]any{"dead_count": sum.Dead, "pending_approval_count": sum.Pending}
	if canSeeLoss(p) {
		summary["loss_amount"] = sum.Loss
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: summary}, nil
}

func (s *Service) loadMortality(ctx context.Context, farm, mid string, lock bool) (*Mortality, error) {
	if !validID(mid) {
		return nil, apperr.NotFound()
	}
	m, err := s.st.getMortality(ctx, farm, mid, lock)
	if err != nil {
		return nil, internal(err)
	}
	if m == nil {
		return nil, apperr.NotFound()
	}
	return m, nil
}

// GetMortality — GET /v1/mortalities/{id}.
func (s *Service) GetMortality(ctx context.Context, p *auth.Principal, mid string) (any, error) {
	m, err := s.loadMortality(ctx, p.FarmID, mid, false)
	if err != nil {
		return nil, err
	}
	return s.mortalityDetailOf(ctx, p, m)
}

func (s *Service) mortalityDetailOf(ctx context.Context, p *auth.Principal, m *Mortality) (any, error) {
	if err := s.fillPlaces(ctx, p.FarmID, &m.Livestock.Loc); err != nil {
		return nil, err
	}
	if m.PhotoUpload != "" {
		u, err := s.signed(ctx, m.PhotoUpload)
		if err != nil {
			return nil, err
		}
		m.PhotoURL = u
	}
	return mortalityDetail(p, m), nil
}

// MortalityDefaults — GET /v1/mortalities/defaults. 💰 hanya untuk finance.view / mortality.approve.
func (s *Service) MortalityDefaults(ctx context.Context, p *auth.Principal) (any, error) {
	cfg, err := s.cfg(ctx, p.FarmID)
	if err != nil {
		return nil, err
	}
	if !canSeeLoss(p) {
		return map[string]any{}, nil
	}
	return map[string]any{"price_per_kg_amount": cfg.MortalityPricePerKg}, nil
}

// MortalityInput adalah isian POST /v1/mortalities.
type MortalityInput struct {
	Date          string
	Eartag        string
	DeathWeightG  *int64
	PricePerKg    *int64
	Cause         string
	OfficerID     string
	PhotoUploadID string
	Notes         string
}

const msgMortalityEartag = "Eartag wajib diisi dengan ternak yang masih ada di farm."

// CreateMortality — POST /v1/mortalities (🔁). Ternak langsung active → dead; persetujuan menyusul.
func (s *Service) CreateMortality(ctx context.Context, p *auth.Principal, in MortalityInput) (any, error) {
	farm := p.FarmID
	today := s.today()
	cfg, err := s.cfg(ctx, farm)
	if err != nil {
		return nil, err
	}
	v := &vld{}
	tag := NormEartag(in.Eartag)
	var l *Livestock
	if tag == "" {
		v.add("eartag", apperr.FieldRequired, msgMortalityEartag)
	} else if l, err = s.st.getLivestockByEartag(ctx, farm, tag, true); err != nil {
		return nil, internal(err)
	} else if l == nil {
		v.add("eartag", apperr.FieldNotFound, msgMortalityEartag)
	} else if l.Status != StatusActive {
		v.add("eartag", apperr.FieldNotAllowed, msgMortalityEartag)
		l = nil
	}
	date, dateOK := parseDate(v, "date", in.Date, "Tanggal wajib diisi.", today, msgFutureDate)
	if dateOK && l != nil && dayNum(date) < dayNum(l.EntryDate) {
		v.add("date", apperr.FieldTooSmall, "Tanggal kematian tidak boleh sebelum tanggal masuk ternak.")
	}
	switch {
	case in.DeathWeightG == nil || *in.DeathWeightG <= 0:
		v.add("death_weight_g", apperr.FieldRequired, "Bobot saat mati wajib diisi.")
	case *in.DeathWeightG > cfg.MaxWeightG:
		v.add("death_weight_g", apperr.FieldOutOfRange, outOfRangeMsg(*in.DeathWeightG, tag, cfg.MaxWeightG))
	}
	price := cfg.MortalityPricePerKg
	if in.PricePerKg != nil {
		switch {
		case !canSeeLoss(p):
			v.add("price_per_kg_amount", apperr.FieldNotAllowed, "Harga per kg tidak dapat diisi oleh akun ini.")
		case *in.PricePerKg < 0:
			v.add("price_per_kg_amount", apperr.FieldTooSmall, "Harga per kg tidak valid.")
		default:
			price = *in.PricePerKg
		}
	}
	cause := strings.TrimSpace(in.Cause)
	if cause == "" {
		v.add("cause", apperr.FieldRequired, "Penyebab wajib diisi.")
	}
	maxLen(v, "cause", cause, 120, "Penyebab terlalu panjang.")
	var officer Ref
	if in.OfficerID == "" {
		v.add("officer_id", apperr.FieldRequired, "Petugas wajib dipilih.")
	} else if officer, err = s.officerFrom(ctx, p, in.OfficerID, v); err != nil {
		return nil, err
	}
	if in.PhotoUploadID != "" {
		if !validID(in.PhotoUploadID) {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto bukti tidak dapat dipakai. Unggah ulang.")
		} else if _, ok, err := s.validImage(ctx, farm, in.PhotoUploadID); err != nil {
			return nil, err
		} else if !ok {
			v.add("photo_upload_id", apperr.FieldInvalid, "Foto bukti tidak dapat dipakai. Unggah ulang.")
		}
	}
	notes := strings.TrimSpace(in.Notes)
	maxLen(v, "notes", notes, 1000, "Catatan terlalu panjang.")
	if v.failed() {
		return nil, v.err(bannerInvalid, true)
	}
	busy, err := s.ports.Commitments.InUse(ctx, farm, l.ID)
	if err != nil {
		return nil, internal(err)
	}
	if busy {
		return nil, apperr.StateConflict("Ternak sedang dipakai transaksi lain. Hubungi manajer farm.")
	}

	number, err := docseq.Next(ctx, s.d.Q(ctx), farm, "MATI", date)
	if err != nil {
		return nil, internal(err)
	}
	mid := id.New()
	w := *in.DeathWeightG
	exit, err := s.recordExit(ctx, ExitRequest{FarmID: farm, LivestockID: l.ID, Category: ExitDead, Date: date, ExitWeightG: &w,
		Source: ExitSource{Type: SourceMortality, ID: mid, Number: number}, PIC: officer, Cause: cause, RecordedBy: p.UserID})
	if err != nil {
		return nil, err
	}
	m := &Mortality{ID: mid, Number: number, Livestock: l.LRef, ExitID: exit.ID, Date: date, DeathWeightG: w, Cause: cause, Officer: officer,
		PricePerKg: price, LossAmount: (w*price + 500) / 1000, Notes: notes, Status: "reported",
		ReportedBy: Ref{ID: p.UserID, Name: p.Name}, CreatedAt: s.now()}
	if err := s.st.insertMortality(ctx, farm, m, in.PhotoUploadID, p.UserID); err != nil {
		return nil, internal(err)
	}
	if in.PhotoUploadID != "" {
		if err := s.st.attachUpload(ctx, in.PhotoUploadID); err != nil {
			return nil, internal(err)
		}
	}
	// Notifikasi tanpa rupiah; kegagalan kirim tidak membatalkan laporan.
	_ = s.ports.Notifier.Notify(ctx, Notice{FarmID: farm, Kind: "mortality_reported", Level: "warning", RequiredPermission: PermMortalityAppr,
		Title: "Laporan kematian ternak", Body: fmt.Sprintf("Ternak %s dilaporkan mati. Menunggu persetujuan.", l.Eartag), EntityType: "mortality", EntityID: m.ID})
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "mortality.create", EntityType: "mortality", EntityID: m.ID}); err != nil {
		return nil, internal(err)
	}
	nm, err := s.loadMortality(ctx, farm, m.ID, false)
	if err != nil {
		return nil, err
	}
	return s.mortalityDetailOf(ctx, p, nm)
}

// ApproveMortality — POST /v1/mortalities/{id}/approve (🔁). Transisi tunggal reported → approved.
func (s *Service) ApproveMortality(ctx context.Context, p *auth.Principal, mid string) (any, error) {
	m, err := s.loadMortality(ctx, p.FarmID, mid, true)
	if err != nil {
		return nil, err
	}
	if m.Status != "reported" {
		return nil, apperr.StateConflict("Laporan kematian ini sudah disetujui.")
	}
	// Kerugian tidak diposting ke Keuangan oleh modul ini (Q-04) sehingga tidak ada pemeriksaan periode tertutup.
	if err := s.st.approveMortality(ctx, m.ID, Ref{ID: p.UserID, Name: p.Name}, s.now()); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "mortality.approve", EntityType: "mortality", EntityID: m.ID}); err != nil {
		return nil, internal(err)
	}
	nm, err := s.loadMortality(ctx, p.FarmID, m.ID, false)
	if err != nil {
		return nil, err
	}
	return s.mortalityDetailOf(ctx, p, nm)
}
