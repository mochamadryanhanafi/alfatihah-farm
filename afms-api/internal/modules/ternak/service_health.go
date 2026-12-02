package ternak

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/id"
)

func healthActions(p *auth.Principal, h *Health, active bool) []string {
	if p.Can(PermHealthManage) && !h.IsRecovered && active && (h.Complaint != "" || h.StatusAfter == "quarantine") {
		return []string{"mark_recovered"}
	}
	return []string{}
}

// ListHealth — GET /v1/health-records.
func (s *Service) ListHealth(ctx context.Context, p *auth.Principal, f HealthFilter, pg pageParams) (*ListResult, error) {
	var items []Health
	var total int
	var sum HealthSummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listHealth(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		sum, err = s.st.healthSummary(ctx, p.FarmID, f.From, f.To)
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
	out := make([]healthItemView, 0, len(items))
	for i := range items {
		out = append(out, healthItem(&items[i], true))
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"quarantined_count": sum.Quarantined, "sick_count": sum.Sick, "treatment_count": sum.Treatments, "recovered_count": sum.Recovered}}, nil
}

// GetHealth — GET /v1/health-records/{id}.
func (s *Service) GetHealth(ctx context.Context, p *auth.Principal, hid string) (any, error) {
	if !validID(hid) {
		return nil, apperr.NotFound()
	}
	h, err := s.st.getHealth(ctx, p.FarmID, hid, false)
	if err != nil {
		return nil, internal(err)
	}
	if h == nil {
		return nil, apperr.NotFound()
	}
	if err := s.fillPlaces(ctx, p.FarmID, &h.Livestock.Loc, &h.QuarantineLoc); err != nil {
		return nil, err
	}
	return healthDetail(h, healthActions(p, h, h.Livestock.Status == StatusActive)), nil
}

// HealthInput adalah isian POST /v1/health-records.
type HealthInput struct {
	Date              string
	Eartags           []string
	TreatmentTypeID   string
	Complaint         string
	Action            string
	MedicineItemID    string
	Dose              string
	OfficerID         string
	StatusAfter       string
	QuarantinePenID   string
	QuarantineBlockID string
	ResultNotes       string
}

type healthCreateResult struct {
	CreatedCount int                 `json:"created_count"`
	Records      []healthCreatedView `json:"records"`
	Transfer     *numberRef          `json:"transfer"`
}

// blockMoves mengakumulasi perubahan isi blok untuk Places.Adjust.
type blockMoves map[string]*BlockDelta

func (b blockMoves) add(blockID string, heads int, weight int64) {
	if blockID == "" {
		return
	}
	d := b[blockID]
	if d == nil {
		d = &BlockDelta{BlockID: blockID}
		b[blockID] = d
	}
	d.Heads += heads
	d.WeightG += weight
}

func (b blockMoves) list() []BlockDelta {
	out := make([]BlockDelta, 0, len(b))
	for _, d := range b {
		out = append(out, *d)
	}
	return out
}

// CreateHealth — POST /v1/health-records (🔁). Satu catatan per ternak, atomik.
func (s *Service) CreateHealth(ctx context.Context, p *auth.Principal, in HealthInput) (any, error) {
	farm := p.FarmID
	today := s.today()
	v := &vld{}
	date, _ := parseDate(v, "date", in.Date, "Tanggal wajib diisi.", today, msgFutureDate)

	// eartag: buang duplikat diam-diam, pertahankan urutan
	var tags []string
	var idx []int
	seen := map[string]bool{}
	for i, raw := range in.Eartags {
		t := NormEartag(raw)
		if t == "" {
			v.add(fmt.Sprintf("eartags.%d", i), apperr.FieldRequired, "Ternak tidak ditemukan.")
			continue
		}
		if !seen[t] {
			seen[t] = true
			tags = append(tags, t)
			idx = append(idx, i)
		}
	}
	if len(in.Eartags) == 0 {
		v.add("eartags", apperr.FieldRequired, "Tambahkan minimal satu ternak.")
	}
	if len(tags) > 50 {
		v.add("eartags", apperr.FieldTooLarge, "Maksimal 50 ternak dalam satu catatan.")
		tags, idx = nil, nil
	}
	var found map[string]*Livestock
	var err error
	if len(tags) > 0 {
		if found, err = s.st.livestockByEartags(ctx, farm, tags); err != nil {
			return nil, internal(err)
		}
	}
	var targets []*Livestock
	for i, t := range tags {
		l := found[t]
		switch {
		case l == nil:
			v.add(fmt.Sprintf("eartags.%d", idx[i]), apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case l.Status != StatusActive:
			v.add(fmt.Sprintf("eartags.%d", idx[i]), apperr.FieldNotAllowed, "Ternak sudah keluar dari farm.")
		default:
			targets = append(targets, l)
		}
	}
	var tt *Ref
	if in.TreatmentTypeID == "" || !validID(in.TreatmentTypeID) {
		v.add("treatment_type_id", apperr.FieldRequired, "Jenis penanganan wajib dipilih.")
	} else if tt, err = s.st.getTreatmentType(ctx, farm, in.TreatmentTypeID); err != nil {
		return nil, internal(err)
	} else if tt == nil {
		v.add("treatment_type_id", apperr.FieldNotFound, "Jenis penanganan wajib dipilih.")
	}
	complaint, action, dose, notes := strings.TrimSpace(in.Complaint), strings.TrimSpace(in.Action), strings.TrimSpace(in.Dose), strings.TrimSpace(in.ResultNotes)
	maxLen(v, "complaint", complaint, 120, "Penyakit / keluhan terlalu panjang.")
	maxLen(v, "action", action, 255, "Tindakan terlalu panjang.")
	maxLen(v, "dose", dose, 60, "Dosis terlalu panjang.")
	maxLen(v, "result_notes", notes, 1000, "Catatan terlalu panjang.")
	var med Ref
	if in.MedicineItemID != "" {
		var m *Ref
		if validID(in.MedicineItemID) {
			if m, err = s.ports.Medicines.Medicine(ctx, farm, in.MedicineItemID); err != nil {
				return nil, internal(err)
			}
		}
		if m == nil {
			v.add("medicine_item_id", apperr.FieldNotFound, "Obat tidak ditemukan.")
		} else {
			med = *m
		}
	}
	officer, err := s.officerFrom(ctx, p, in.OfficerID, v)
	if err != nil {
		return nil, err
	}
	if !hStatuses[in.StatusAfter] {
		code := apperr.FieldRequired
		if in.StatusAfter != "" {
			code = apperr.FieldNotAllowed // termasuk "dead": kematian dicatat lewat AFMS-118
		}
		v.add("status_after", code, "Status sesudah penanganan wajib dipilih.")
	}
	var target Place
	if in.StatusAfter == "quarantine" {
		target = s.validateQuarantineTarget(ctx, farm, v, in, targets)
	} else if in.QuarantinePenID != "" || in.QuarantineBlockID != "" {
		v.add("quarantine_pen_id", apperr.FieldNotAllowed, "Isian karantina hanya untuk status Karantina.")
	}
	if v.failed() {
		return nil, v.err(bannerInvalid, true)
	}
	if err := s.fillPlaces(ctx, farm, &target); err != nil {
		return nil, err
	}

	now := s.now()
	recorder := Ref{ID: p.UserID, Name: p.Name}
	var records []Health
	var moves []TransferMove
	for _, l := range targets {
		h := Health{ID: id.New(), Livestock: l.LRef, Date: date, TreatmentType: *tt, Complaint: complaint, Action: action, Medicine: med, Dose: dose,
			ResultNotes: notes, Officer: officer, StatusAfter: in.StatusAfter, RecordedBy: recorder, CreatedAt: now}
		ep, err := s.st.activeQuarantineOf(ctx, l.ID, true)
		if err != nil {
			return nil, internal(err)
		}
		if in.StatusAfter == "quarantine" {
			if ep == nil {
				ep = &Quarantine{ID: id.New(), Livestock: LRef{ID: l.ID}, Source: "health_record", QuarantineLoc: target, OriginLoc: l.Loc,
					StartDate: date, Complaint: complaint, Officer: officer}
				if err := s.st.insertQuarantine(ctx, farm, ep, p.UserID); err != nil {
					return nil, internal(err)
				}
				if err := s.st.setQuarantineFlag(ctx, l.ID, ep.ID); err != nil {
					return nil, internal(err)
				}
			} else if err := s.st.touchQuarantine(ctx, ep.ID, target.PenID, target.BlockID, complaint, officer); err != nil {
				return nil, internal(err)
			}
			if l.Loc.PenID != target.PenID || l.Loc.BlockID != target.BlockID {
				moves = append(moves, TransferMove{LivestockID: l.ID, Eartag: l.Eartag, From: l.Loc, To: target})
			}
		} else if ep != nil && complaint != "" {
			if err := s.st.touchQuarantine(ctx, ep.ID, ep.QuarantineLoc.PenID, ep.QuarantineLoc.BlockID, complaint, officer); err != nil {
				return nil, internal(err)
			}
		}
		if ep != nil {
			h.QuarantineID = ep.ID
			h.QuarantineLoc = ep.QuarantineLoc
			if in.StatusAfter == "quarantine" {
				h.QuarantineLoc = target
			}
		}
		if err := s.st.insertHealth(ctx, farm, &h, l.ID, p.UserID); err != nil {
			return nil, internal(err)
		}
		if complaint != "" {
			if err := s.st.setCondition(ctx, l.ID, "sick"); err != nil {
				return nil, internal(err)
			}
			if err := s.st.ensureComplaint(ctx, farm, complaint); err != nil {
				return nil, internal(err)
			}
		}
		records = append(records, h)
	}

	var transfer *numberRef
	if len(moves) > 0 {
		if err := s.fillPlaces(ctx, farm, movePlaces(moves)...); err != nil {
			return nil, err
		}
		ref, err := s.ports.Transfers.CreateAuto(ctx, AutoTransfer{FarmID: farm, Date: date, Kind: "quarantine_in", Reason: "Karantina · Sakit", Moves: moves})
		if err != nil {
			return nil, internal(err)
		}
		transfer = &numberRef{ID: ref.ID, Number: ref.Name}
		if err := s.applyMoves(ctx, farm, date, "transfer_in", ref, moves, found); err != nil {
			return nil, err
		}
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "health.create", EntityType: "health_record", EntityID: records[0].ID,
		Changes: map[string]any{"count": len(records), "status_after": in.StatusAfter}}); err != nil {
		return nil, internal(err)
	}

	// respons: kartu ternak dengan lokasi terkini
	res := healthCreateResult{CreatedCount: len(records), Records: make([]healthCreatedView, 0, len(records)), Transfer: transfer}
	var ps []*Place
	for i := range records {
		cur, err := s.st.getLivestock(ctx, farm, records[i].Livestock.ID, false)
		if err != nil || cur == nil {
			return nil, internal(fmt.Errorf("ternak hilang: %v", err))
		}
		records[i].Livestock = cur.LRef
		ps = append(ps, &records[i].Livestock.Loc, &records[i].QuarantineLoc)
	}
	if err := s.fillPlaces(ctx, farm, ps...); err != nil {
		return nil, err
	}
	for i := range records {
		h := &records[i]
		cv := healthCreatedView{ID: h.ID, Date: dateStrV(h.Date), Livestock: lrefView(h.Livestock), TreatmentType: refVal(h.TreatmentType),
			StatusAfter: h.StatusAfter, IsRecovered: false}
		if h.QuarantineID != "" {
			cv.Quarantine = &quarantineLinkView{ID: h.QuarantineID, Location: placeView(h.QuarantineLoc)}
		}
		res.Records = append(res.Records, cv)
	}
	return res, nil
}

func movePlaces(ms []TransferMove) []*Place {
	var ps []*Place
	for i := range ms {
		ps = append(ps, &ms[i].From, &ms[i].To)
	}
	return ps
}

// validateQuarantineTarget memeriksa kandang/blok karantina tujuan dan kapasitasnya.
func (s *Service) validateQuarantineTarget(ctx context.Context, farm string, v *vld, in HealthInput, targets []*Livestock) Place {
	var pl Place
	if in.QuarantinePenID == "" || !validID(in.QuarantinePenID) {
		v.add("quarantine_pen_id", apperr.FieldRequired, "Kandang karantina wajib dipilih.")
		return pl
	}
	pen, err := s.ports.Places.Pen(ctx, farm, in.QuarantinePenID)
	if err != nil {
		v.add("quarantine_pen_id", apperr.FieldInvalid, "Kandang karantina wajib dipilih.")
		return pl
	}
	if pen == nil {
		v.add("quarantine_pen_id", apperr.FieldNotFound, "Kandang karantina wajib dipilih.")
		return pl
	}
	pl.PenID = pen.ID
	if in.QuarantineBlockID == "" || !validID(in.QuarantineBlockID) {
		v.add("quarantine_block_id", apperr.FieldRequired, "Blok karantina wajib dipilih.")
		return pl
	}
	b, err := s.ports.Places.Block(ctx, farm, in.QuarantineBlockID)
	if err != nil || b == nil || b.PenID != pen.ID {
		v.add("quarantine_block_id", apperr.FieldNotFound, "Blok karantina wajib dipilih.")
		return pl
	}
	if !b.IsQuarantine {
		v.add("quarantine_block_id", apperr.FieldNotAllowed, fmt.Sprintf("Blok %s bukan blok karantina.", b.Code))
		return pl
	}
	need := 0
	for _, l := range targets {
		if l.Loc.BlockID != b.ID {
			need++
		}
	}
	if b.Free < need {
		v.add("quarantine_block_id", apperr.FieldNotAllowed, fmt.Sprintf("Blok %s tidak cukup untuk %d ekor.", b.Code, need))
		return pl
	}
	pl.BlockID, pl.BlockCode, pl.Quarantine = b.ID, b.Code, true
	return pl
}

// applyMoves memindahkan ternak (lokasi + riwayat + isi blok) setelah dokumen Mutasi dibuat.
func (s *Service) applyMoves(ctx context.Context, farm string, date time.Time, typ string, ref Ref, moves []TransferMove, byTag map[string]*Livestock) error {
	deltas := blockMoves{}
	for _, m := range moves {
		var lastW int64
		if l := byTag[m.Eartag]; l != nil && l.LastWeightG != nil {
			lastW = *l.LastWeightG
		} else if cur, err := s.st.getLivestock(ctx, farm, m.LivestockID, false); err == nil && cur != nil && cur.LastWeightG != nil {
			lastW = *cur.LastWeightG
		}
		if err := s.st.setLocation(ctx, m.LivestockID, m.To, date); err != nil {
			return internal(err)
		}
		if err := s.st.addMovement(ctx, farm, m.LivestockID, typ, date, m.From, m.To, ref); err != nil {
			return internal(err)
		}
		deltas.add(m.From.BlockID, -1, -lastW)
		deltas.add(m.To.BlockID, 1, lastW)
	}
	if len(deltas) > 0 {
		if err := s.ports.Places.Adjust(ctx, farm, deltas.list()); err != nil {
			return internal(err)
		}
	}
	return nil
}

// MarkRecovered — POST /v1/health-records/{id}/mark-recovered (🔁).
func (s *Service) MarkRecovered(ctx context.Context, p *auth.Principal, hid string) (any, error) {
	farm := p.FarmID
	if !validID(hid) {
		return nil, apperr.NotFound()
	}
	h, err := s.st.getHealth(ctx, farm, hid, true)
	if err != nil {
		return nil, internal(err)
	}
	if h == nil {
		return nil, apperr.NotFound()
	}
	l, err := s.st.getLivestock(ctx, farm, h.Livestock.ID, true)
	if err != nil || l == nil {
		return nil, internal(fmt.Errorf("ternak hilang: %v", err))
	}
	if h.IsRecovered || l.Status != StatusActive || (h.Complaint == "" && h.StatusAfter != "quarantine") {
		return nil, apperr.StateConflict("Catatan ini sudah ditandai sembuh atau tidak dapat ditandai sembuh.")
	}
	now := s.now()
	if err := s.st.markRecovered(ctx, h.ID, now, Ref{ID: p.UserID, Name: p.Name}); err != nil {
		return nil, internal(err)
	}
	if err := s.st.setCondition(ctx, l.ID, "healthy"); err != nil {
		return nil, internal(err)
	}
	// Episode berjalan diakhiri di tempat (destination=stay): ternak tidak dipindah, tanpa mutasi (Q-09).
	if ep, err := s.st.activeQuarantineOf(ctx, l.ID, true); err != nil {
		return nil, internal(err)
	} else if ep != nil {
		yes := true
		if err := s.st.closeQuarantine(ctx, ep.ID, QuarantineCleared, s.today(), &yes, "stay", Ref{}, ""); err != nil {
			return nil, internal(err)
		}
		if err := s.st.setQuarantineFlag(ctx, l.ID, ""); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "health.mark_recovered", EntityType: "health_record", EntityID: h.ID}); err != nil {
		return nil, internal(err)
	}
	return s.GetHealth(ctx, p, h.ID)
}

// --- karantina ---------------------------------------------------------------------------------------

func (s *Service) fillQuarantines(ctx context.Context, farm string, qs []Quarantine, full bool) error {
	ids := make([]string, len(qs))
	for i := range qs {
		ids[i] = qs[i].ID
	}
	hm, err := s.st.healthByQuarantines(ctx, ids)
	if err != nil {
		return internal(err)
	}
	var ps []*Place
	for i := range qs {
		q := &qs[i]
		if hs := hm[q.ID]; len(hs) > 0 {
			h := hs[0]
			q.LastHealth = &h
			q.Officer = h.Officer
			if full {
				q.Health = hs
			}
		}
		ps = append(ps, &q.Livestock.Loc, &q.QuarantineLoc, &q.OriginLoc)
	}
	return s.fillPlaces(ctx, farm, ps...)
}

// ListQuarantines — GET /v1/quarantines.
func (s *Service) ListQuarantines(ctx context.Context, p *auth.Principal, f QuarantineFilter, pg pageParams) (*ListResult, error) {
	today := s.today()
	monthFrom := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	monthTo := monthFrom.AddDate(0, 1, -1)
	var items []Quarantine
	var total int
	var sum QuarantineSummary
	err := s.d.InReadTx(ctx, func(ctx context.Context) (err error) {
		if items, total, err = s.st.listQuarantines(ctx, p.FarmID, f, pg); err != nil {
			return err
		}
		if err = s.fillQuarantines(ctx, p.FarmID, items, false); err != nil {
			return err
		}
		sum, err = s.st.quarantineSummary(ctx, p.FarmID, monthFrom, monthTo)
		return err
	})
	if err != nil {
		return nil, asAppErr(err)
	}
	out := make([]quarantineView, 0, len(items))
	for i := range items {
		out = append(out, quarantineV(&items[i], today))
	}
	var avg any
	if sum.AvgDays != nil {
		avg = *sum.AvgDays
	}
	return &ListResult{Data: out, Page: pageOf(pg, len(items), total), Summary: map[string]any{
		"quarantined_count": sum.Quarantined, "recovered_count": sum.Recovered, "dead_count": sum.Dead, "avg_duration_days": avg}}, nil
}

// asAppErr mempertahankan *apperr.Error dari dalam closure transaksi.
func asAppErr(err error) error {
	if e, ok := err.(*apperr.Error); ok {
		return e
	}
	return internal(err)
}

func quarantineActions(p *auth.Principal, q *Quarantine) []string {
	if p.Can(PermHealthManage) && q.Status == QuarantineActive {
		return []string{"end"}
	}
	return []string{}
}

// GetQuarantine — GET /v1/quarantines/{id}.
func (s *Service) GetQuarantine(ctx context.Context, p *auth.Principal, qid string) (any, error) {
	q, err := s.loadQuarantine(ctx, p.FarmID, qid, false)
	if err != nil {
		return nil, err
	}
	return s.quarantineDetailOf(ctx, p, q)
}

func (s *Service) loadQuarantine(ctx context.Context, farm, qid string, lock bool) (*Quarantine, error) {
	if !validID(qid) {
		return nil, apperr.NotFound()
	}
	q, err := s.st.getQuarantine(ctx, farm, qid, lock)
	if err != nil {
		return nil, internal(err)
	}
	if q == nil {
		return nil, apperr.NotFound()
	}
	return q, nil
}

func (s *Service) quarantineDetailOf(ctx context.Context, p *auth.Principal, q *Quarantine) (any, error) {
	qs := []Quarantine{*q}
	if err := s.fillQuarantines(ctx, p.FarmID, qs, true); err != nil {
		return nil, err
	}
	return quarantineDetail(&qs[0], s.today(), quarantineActions(p, &qs[0])), nil
}

// EndInput adalah isian POST /v1/quarantines/{id}/end.
type EndInput struct {
	EndDate            string
	IsHealthCleared    *bool
	Destination        string
	DestinationPenID   string
	DestinationBlockID string
	Notes              string
}

// EndQuarantine — POST /v1/quarantines/{id}/end (🔁).
func (s *Service) EndQuarantine(ctx context.Context, p *auth.Principal, qid string, in EndInput) (any, error) {
	farm := p.FarmID
	// Urutan kunci sama dengan Catat Kesehatan/keluar: ternak dulu, baru episode (bebas deadlock).
	probe, err := s.loadQuarantine(ctx, farm, qid, false)
	if err != nil {
		return nil, err
	}
	l, err := s.st.getLivestock(ctx, farm, probe.Livestock.ID, true)
	if err != nil || l == nil {
		return nil, internal(fmt.Errorf("ternak hilang: %v", err))
	}
	q, err := s.loadQuarantine(ctx, farm, qid, true)
	if err != nil {
		return nil, err
	}
	if q.Status != QuarantineActive {
		return nil, apperr.StateConflict("Karantina ini sudah berakhir.")
	}
	today := s.today()
	v := &vld{}
	end := today
	if strings.TrimSpace(in.EndDate) != "" {
		if d, ok := parseDate(v, "end_date", in.EndDate, "Tanggal selesai tidak valid.", today, msgFutureDate); ok {
			end = d
		}
	}
	if dayNum(end) < dayNum(q.StartDate) {
		v.add("end_date", apperr.FieldTooSmall, "Tanggal selesai tidak boleh sebelum tanggal mulai karantina.")
	}
	if in.IsHealthCleared == nil {
		v.add("is_health_cleared", apperr.FieldRequired, "Health clearance wajib dipilih.")
	}
	var target Place
	move := false
	switch {
	case !destinations[in.Destination]:
		v.add("destination", apperr.FieldRequired, "Pilihan setelah karantina wajib dipilih.")
	case in.Destination == "origin_block":
		var b *BlockInfo
		if q.OriginLoc.BlockID != "" {
			if b, err = s.ports.Places.Block(ctx, farm, q.OriginLoc.BlockID); err != nil {
				return nil, internal(err)
			}
		}
		switch {
		case b == nil:
			v.add("destination", apperr.FieldNotAllowed, "Blok asal tidak tersedia. Pilih kandang lain.")
		case b.Free < 1:
			v.add("destination", apperr.FieldNotAllowed, "Blok asal sudah penuh. Pilih kandang lain.")
		default:
			target, move = Place{PenID: b.PenID, BlockID: b.ID, BlockCode: b.Code}, true
		}
	case in.Destination == "other_pen":
		target, move = s.validateEndTarget(ctx, farm, v, in)
	}
	if in.Destination != "other_pen" && (in.DestinationPenID != "" || in.DestinationBlockID != "") {
		v.add("destination_pen_id", apperr.FieldNotAllowed, "Kandang dan blok tujuan hanya untuk pilihan Pindah ke kandang lain.")
	}
	notes := strings.TrimSpace(in.Notes)
	maxLen(v, "notes", notes, 255, "Catatan terlalu panjang.")
	if v.failed() {
		return nil, v.err(bannerInvalid, false)
	}

	var ref Ref
	if move {
		if err := s.fillPlaces(ctx, farm, &target, &l.Loc); err != nil {
			return nil, err
		}
		mv := []TransferMove{{LivestockID: l.ID, Eartag: l.Eartag, From: l.Loc, To: target}}
		if ref, err = s.ports.Transfers.CreateAuto(ctx, AutoTransfer{FarmID: farm, Date: end, Kind: "quarantine_out", Reason: "Keluar karantina", Moves: mv}); err != nil {
			return nil, internal(err)
		}
		if err := s.applyMoves(ctx, farm, end, "transfer_out", ref, mv, map[string]*Livestock{l.Eartag: l}); err != nil {
			return nil, err
		}
	}
	cleared := *in.IsHealthCleared
	if err := s.st.closeQuarantine(ctx, q.ID, QuarantineCleared, end, &cleared, in.Destination, ref, notes); err != nil {
		return nil, internal(err)
	}
	if err := s.st.setQuarantineFlag(ctx, l.ID, ""); err != nil {
		return nil, internal(err)
	}
	if cleared {
		if err := s.st.setCondition(ctx, l.ID, "healthy"); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "quarantine.end", EntityType: "quarantine", EntityID: q.ID,
		Changes: map[string]any{"destination": in.Destination, "health_cleared": cleared}}); err != nil {
		return nil, internal(err)
	}
	nq, err := s.loadQuarantine(ctx, farm, q.ID, false)
	if err != nil {
		return nil, err
	}
	return s.quarantineDetailOf(ctx, p, nq)
}

// validateEndTarget memeriksa kandang/blok tujuan "Pindah ke kandang lain".
func (s *Service) validateEndTarget(ctx context.Context, farm string, v *vld, in EndInput) (Place, bool) {
	var pl Place
	if in.DestinationPenID == "" || !validID(in.DestinationPenID) {
		v.add("destination_pen_id", apperr.FieldRequired, "Kandang tujuan wajib dipilih.")
		return pl, false
	}
	pen, err := s.ports.Places.Pen(ctx, farm, in.DestinationPenID)
	if err != nil || pen == nil {
		v.add("destination_pen_id", apperr.FieldNotFound, "Kandang tujuan wajib dipilih.")
		return pl, false
	}
	if in.DestinationBlockID == "" || !validID(in.DestinationBlockID) {
		v.add("destination_block_id", apperr.FieldRequired, "Blok tujuan wajib dipilih.")
		return pl, false
	}
	b, err := s.ports.Places.Block(ctx, farm, in.DestinationBlockID)
	switch {
	case err != nil || b == nil || b.PenID != pen.ID:
		v.add("destination_block_id", apperr.FieldNotFound, "Blok tujuan wajib dipilih.")
	case b.IsQuarantine:
		v.add("destination_block_id", apperr.FieldNotAllowed, fmt.Sprintf("Blok %s adalah blok karantina. Pilih blok lain.", b.Code))
	case b.Free < 1:
		v.add("destination_block_id", apperr.FieldNotAllowed, fmt.Sprintf("Blok %s sudah penuh. Pilih blok lain.", b.Code))
	default:
		return Place{PenID: pen.ID, BlockID: b.ID, BlockCode: b.Code}, true
	}
	return pl, false
}
