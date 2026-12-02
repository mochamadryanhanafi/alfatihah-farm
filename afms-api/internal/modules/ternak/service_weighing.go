package ternak

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

const msgWeightUnusual = "Bobot tersimpan, namun perubahan dari bobot sebelumnya tidak wajar. Mohon verifikasi."

func weighingActions(p *auth.Principal, active bool, state string) []string {
	if p.Can(PermWeighingManage) && active && state != "superseded" {
		return []string{"correct"}
	}
	return []string{}
}

// ListWeighings — GET /v1/weighings (tab Hasil Timbang).
func (s *Service) ListWeighings(ctx context.Context, p *auth.Principal, f WeighingFilter, pg pageParams) (*ListResult, error) {
	cfg, err := s.cfg(ctx, p.FarmID)
	if err != nil {
		return nil, err
	}
	cutoff := s.today().AddDate(0, 0, -cfg.OverdueDays)
	var items []Weighing
	var total int
	var sum WeighingSummary
	err = s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listWeighingsOn(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.weighingSummary(ctx, p.FarmID, f.Date, cutoff)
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
	out := make([]weighingView, 0, len(items))
	for i := range items {
		w := &items[i]
		out = append(out, weighingV(w, weighingActions(p, w.Livestock.Status == StatusActive, w.State)))
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"weighed_count": sum.Weighed, "avg_weight_g": sum.AvgG, "never_weighed_count": sum.Never, "overdue_count": sum.Overdue}}, nil
}

// ListOverdue — GET /v1/weighings/overdue (tab Belum Ditimbang).
func (s *Service) ListOverdue(ctx context.Context, p *auth.Principal, f OverdueFilter, pg pageParams) (*ListResult, error) {
	cfg, err := s.cfg(ctx, p.FarmID)
	if err != nil {
		return nil, err
	}
	today := s.today()
	rows, total, err := s.st.listOverdue(ctx, p.FarmID, today.AddDate(0, 0, -cfg.OverdueDays), f, pg)
	if err != nil {
		return nil, internal(err)
	}
	ps := make([]*Place, len(rows))
	for i := range rows {
		ps[i] = &rows[i].Livestock.Loc
	}
	if err := s.fillPlaces(ctx, p.FarmID, ps...); err != nil {
		return nil, err
	}
	out := make([]overdueView, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		ov := overdueView{Livestock: lrefView(r.Livestock), LastWeightG: r.LastG, LastWeighedOn: dateStr(r.LastOn)}
		if r.LastOn != nil {
			d := ageDays(*r.LastOn, today)
			ov.DaysSinceLast = &d
		}
		out = append(out, ov)
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(rows), total)}, nil
}

// WeighingInput adalah isian POST /v1/weighings.
type WeighingInput struct {
	Eartag    string
	WeightG   *int64
	Date      string
	OfficerID string
	Notes     string
}

// WriteResult adalah hasil tulis dengan peringatan opsional.
type WriteResult struct {
	Data     any
	Warnings []httpx.Warning
}

// unusualOf menghitung status tidak wajar terhadap bobot sebelumnya.
func unusualOf(weight int64, prev *int64, threshold float64) bool {
	if prev == nil || *prev <= 0 {
		return false
	}
	return math.Abs(float64(weight-*prev)*100/float64(*prev)) > threshold
}

// CreateWeighing — POST /v1/weighings (🔁).
func (s *Service) CreateWeighing(ctx context.Context, p *auth.Principal, in WeighingInput) (*WriteResult, error) {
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
		v.add("eartag", apperr.FieldRequired, "Ternak tidak ditemukan.")
	} else {
		if l, err = s.st.getLivestockByEartag(ctx, farm, tag, true); err != nil {
			return nil, internal(err)
		}
		switch {
		case l == nil:
			v.add("eartag", apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case l.Status != StatusActive:
			v.add("eartag", apperr.FieldNotAllowed, "Ternak sudah keluar dari farm.")
		}
	}
	switch {
	case in.WeightG == nil || *in.WeightG <= 0:
		v.add("weight_g", apperr.FieldRequired, "Bobot wajib diisi dan harus lebih dari 0.")
	case *in.WeightG > cfg.MaxWeightG:
		v.add("weight_g", apperr.FieldOutOfRange, outOfRangeMsg(*in.WeightG, tag, cfg.MaxWeightG))
	}
	date := today
	if strings.TrimSpace(in.Date) != "" {
		d, ok := parseDate(v, "date", in.Date, "Tanggal timbang tidak valid.", today, msgFutureDate)
		if ok {
			date = d
		}
	}
	if l != nil && dayNum(date) < dayNum(l.EntryDate) {
		v.add("date", apperr.FieldTooSmall, "Tanggal timbang tidak boleh sebelum tanggal masuk ternak.")
	}
	officer, err := s.officerFrom(ctx, p, in.OfficerID, v)
	if err != nil {
		return nil, err
	}
	notes := strings.TrimSpace(in.Notes)
	maxLen(v, "notes", notes, 255, "Catatan terlalu panjang.")
	if v.failed() {
		return nil, v.err(bannerInvalid, true)
	}

	now := s.now()
	prev, err := s.st.prevWeight(ctx, l.ID, date, now, "")
	if err != nil {
		return nil, internal(err)
	}
	w := &Weighing{ID: id.New(), LivestockID: l.ID, Date: date, Type: "routine", WeightG: *in.WeightG, PreviousG: prev,
		IsUnusual: unusualOf(*in.WeightG, prev, cfg.UnusualPercent), State: "none", OfficerID: officer.ID, OfficerName: officer.Name,
		Notes: notes, CreatedAt: now}
	oldLast := int64(0)
	if l.LastWeightG != nil {
		oldLast = *l.LastWeightG
	}
	if err := s.st.insertWeighing(ctx, farm, w, now, p.UserID); err != nil {
		return nil, internal(err)
	}
	if err := s.afterWeightChange(ctx, farm, l, oldLast); err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "weighing.create", EntityType: "weighing", EntityID: w.ID,
		Changes: map[string]any{"livestock_id": l.ID, "unusual": w.IsUnusual}}); err != nil {
		return nil, internal(err)
	}
	res := &WriteResult{}
	if w.IsUnusual {
		res.Warnings = []httpx.Warning{{Code: "weight_unusual", Message: msgWeightUnusual}}
		s.notifyUnusual(ctx, farm, l, w)
	}
	lr, err := s.livestockRef(ctx, farm, l.ID)
	if err != nil {
		return nil, err
	}
	w.Livestock = lr
	res.Data = weighingV(w, weighingActions(p, true, "none"))
	return res, nil
}

// afterWeightChange menghitung ulang turunan ternak dan memberi tahu Kandang tentang selisih bobot blok.
func (s *Service) afterWeightChange(ctx context.Context, farm string, l *Livestock, oldLast int64) error {
	if err := s.st.refreshWeights(ctx, l.ID); err != nil {
		return internal(err)
	}
	nl, err := s.st.getLivestock(ctx, farm, l.ID, false)
	if err != nil || nl == nil {
		return internal(fmt.Errorf("ternak hilang: %v", err))
	}
	if nl.LastWeightG != nil && l.Loc.BlockID != "" && l.Status == StatusActive {
		if delta := *nl.LastWeightG - oldLast; delta != 0 {
			if err := s.ports.Places.Adjust(ctx, farm, []BlockDelta{{BlockID: l.Loc.BlockID, WeightG: delta}}); err != nil {
				return internal(err)
			}
		}
	}
	return nil
}

func (s *Service) notifyUnusual(ctx context.Context, farm string, l *Livestock, w *Weighing) {
	// Notifikasi bersifat pendukung: kegagalan mengirim tidak membatalkan pencatatan bobot.
	_ = s.ports.Notifier.Notify(ctx, Notice{FarmID: farm, Kind: "weight_unusual", Level: "warning", RequiredPermission: PermWeighingManage,
		Title: "Bobot tidak wajar", Body: fmt.Sprintf("Bobot %s berubah tidak wajar dari catatan sebelumnya. Mohon verifikasi.", l.Eartag),
		EntityType: "weighing", EntityID: w.ID})
}

// livestockRef memuat kartu ternak terkini dengan nama posisi.
func (s *Service) livestockRef(ctx context.Context, farm, id string) (*LRef, error) {
	l, err := s.st.getLivestock(ctx, farm, id, false)
	if err != nil || l == nil {
		return nil, internal(fmt.Errorf("ternak tidak terbaca: %v", err))
	}
	if err := s.fillPlaces(ctx, farm, &l.Loc); err != nil {
		return nil, err
	}
	return &l.LRef, nil
}

// CorrectWeighing — POST /v1/weighings/{id}/correct (🔁). Catatan lama ditandai superseded, bukan dihapus.
func (s *Service) CorrectWeighing(ctx context.Context, p *auth.Principal, weighingID string, newWeight *int64, reason string) (*WriteResult, error) {
	farm := p.FarmID
	if !validID(weighingID) {
		return nil, apperr.NotFound()
	}
	cfg, err := s.cfg(ctx, farm)
	if err != nil {
		return nil, err
	}
	old, err := s.st.getWeighing(ctx, farm, weighingID, true) // mengunci catatan: koreksi serentak berurutan
	if err != nil {
		return nil, internal(err)
	}
	if old == nil {
		return nil, apperr.NotFound()
	}
	l, err := s.st.getLivestock(ctx, farm, old.LivestockID, true)
	if err != nil || l == nil {
		return nil, internal(fmt.Errorf("ternak koreksi: %v", err))
	}
	if old.State == "superseded" || l.Status != StatusActive {
		return nil, apperr.StateConflict("Catatan ini sudah dikoreksi. Muat ulang untuk melihat bobot terbaru.")
	}
	v := &vld{}
	switch {
	case newWeight == nil || *newWeight <= 0:
		v.add("new_weight_g", apperr.FieldRequired, "Bobot baru wajib diisi dan harus lebih dari 0.")
	case *newWeight > cfg.MaxWeightG:
		v.add("new_weight_g", apperr.FieldOutOfRange, outOfRangeMsg(*newWeight, l.Eartag, cfg.MaxWeightG))
	case *newWeight == old.WeightG:
		v.add("new_weight_g", apperr.FieldInvalid, "Bobot baru sama dengan bobot tercatat.")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		v.add("reason", apperr.FieldRequired, "Alasan koreksi wajib diisi.")
	}
	maxLen(v, "reason", reason, 255, "Alasan koreksi terlalu panjang.")
	if v.failed() {
		return nil, v.err(bannerInvalid, false)
	}

	seq, err := s.st.seqOf(ctx, old.ID)
	if err != nil {
		return nil, internal(err)
	}
	prev, err := s.st.prevWeight(ctx, l.ID, old.Date, seq, old.ID)
	if err != nil {
		return nil, internal(err)
	}
	now := s.now()
	oldW := old.WeightG
	nw := &Weighing{ID: id.New(), LivestockID: l.ID, Date: old.Date, Type: old.Type, WeightG: *newWeight, PreviousG: prev,
		IsUnusual: old.Type != "initial" && unusualOf(*newWeight, prev, cfg.UnusualPercent), State: "corrected", CorrectsID: old.ID, CorrectsWeightG: &oldW,
		Reason: reason, CorrectedBy: Ref{ID: p.UserID, Name: p.Name}, OfficerID: old.OfficerID, OfficerName: old.OfficerName, Notes: old.Notes, CreatedAt: now}
	oldLast := int64(0)
	if l.LastWeightG != nil {
		oldLast = *l.LastWeightG
	}
	if err := s.st.supersede(ctx, old.ID); err != nil {
		return nil, internal(err)
	}
	if err := s.st.insertWeighing(ctx, farm, nw, seq, p.UserID); err != nil {
		return nil, internal(err)
	}
	if err := s.afterWeightChange(ctx, farm, l, oldLast); err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "weighing.correct", EntityType: "weighing", EntityID: nw.ID,
		Changes: map[string]any{"replaces": old.ID, "reason": reason}}); err != nil {
		return nil, internal(err)
	}
	res := &WriteResult{}
	if nw.IsUnusual {
		res.Warnings = []httpx.Warning{{Code: "weight_unusual", Message: msgWeightUnusual}}
		s.notifyUnusual(ctx, farm, l, nw)
	}
	res.Data = weighingV(nw, weighingActions(p, true, "corrected"))
	return res, nil
}

var _ = time.Now
