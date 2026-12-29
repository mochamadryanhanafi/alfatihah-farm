package ternak

import (
	"context"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

func newID() string { return id.New() }

// --- penimbangan ----------------------------------------------------------------------------------

const weighingSelect = `
	SELECT w.id::text, w.livestock_id::text, w.date, w.type, w.weight_g,
	       CASE WHEN w.type = 'initial' THEN NULL ELSE prev.weight_g END, w.is_unusual, w.correction_state,
	       coalesce(w.corrects_id::text, ''), old.weight_g, coalesce(w.correction_reason, ''),
	       coalesce(w.corrected_by::text, ''), coalesce(w.corrected_by_name, ''),
	       coalesce(w.officer_id::text, ''), w.officer_name, coalesce(w.notes, ''), w.created_at,
	       l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM weighings w
	JOIN livestock l ON l.id = w.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN weighings old ON old.id = w.corrects_id
	LEFT JOIN LATERAL (
		SELECT p.weight_g FROM weighings p
		WHERE p.livestock_id = w.livestock_id AND p.correction_state <> 'superseded' AND p.id <> w.id
		  AND (p.date, p.seq_at) < (w.date, w.seq_at)
		ORDER BY p.date DESC, p.seq_at DESC LIMIT 1) prev ON true`

func scanWeighing(r scanner) (*Weighing, error) {
	var w Weighing
	var lr LRef
	err := r.Scan(&w.ID, &w.LivestockID, &w.Date, &w.Type, &w.WeightG, &w.PreviousG, &w.IsUnusual, &w.State,
		&w.CorrectsID, &w.CorrectsWeightG, &w.Reason, &w.CorrectedBy.ID, &w.CorrectedBy.Name,
		&w.OfficerID, &w.OfficerName, &w.Notes, &w.CreatedAt,
		&lr.Eartag, &lr.Sex, &lr.Breed, &lr.Status, &lr.Loc.PenID, &lr.Loc.BlockID)
	lr.ID = w.LivestockID
	w.Livestock = &lr
	return &w, err
}

func (s *Store) getWeighing(ctx context.Context, farmID, id string, lock bool) (*Weighing, error) {
	q := weighingSelect + ` WHERE w.farm_id = $1 AND w.id = $2`
	if lock {
		q += ` FOR UPDATE OF w`
	}
	w, err := scanWeighing(s.d.Q(ctx).QueryRow(ctx, q, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return w, err
}

func (s *Store) collectWeighings(ctx context.Context, sql string, args ...any) ([]Weighing, error) {
	rows, err := s.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Weighing
	for rows.Next() {
		w, err := scanWeighing(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

func (s *Store) listWeighingsOf(ctx context.Context, farmID, livestockID string, includeSuperseded bool, p pageParams) ([]Weighing, int, error) {
	cond := ` WHERE w.farm_id = $1 AND w.livestock_id = $2`
	if !includeSuperseded {
		cond += ` AND w.correction_state <> 'superseded'`
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM weighings w`+cond, farmID, livestockID).Scan(&total); err != nil {
		return nil, 0, err
	}
	out, err := s.collectWeighings(ctx, weighingSelect+cond+` ORDER BY w.date DESC, w.created_at DESC, w.id DESC LIMIT $3 OFFSET $4`, farmID, livestockID, p.Limit, p.Offset)
	return out, total, err
}

// WeighingFilter adalah saringan daftar Hasil Timbang.
type WeighingFilter struct {
	Date              time.Time
	Q                 string
	PenID, BlockID    string
	OfficerID         string
	IsUnusual         *bool
	IncludeSuperseded bool
}

func (s *Store) listWeighingsOn(ctx context.Context, farmID string, f WeighingFilter, p pageParams) ([]Weighing, int, error) {
	b := &qb{}
	b.add(`w.farm_id = $#`, farmID)
	b.add(`w.date = $#`, f.Date)
	b.add(`w.type = 'routine'`)
	if !f.IncludeSuperseded {
		b.add(`w.correction_state <> 'superseded'`)
	}
	if f.Q != "" {
		b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
	}
	if f.PenID != "" {
		b.add(`l.pen_id = $#`, f.PenID)
	}
	if f.BlockID != "" {
		b.add(`l.block_id = $#`, f.BlockID)
	}
	if f.OfficerID != "" {
		b.add(`w.officer_id = $#`, f.OfficerID)
	}
	if f.IsUnusual != nil {
		b.add(`w.is_unusual = $#`, *f.IsUnusual)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM weighings w JOIN livestock l ON l.id = w.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	out, err := s.collectWeighings(ctx, weighingSelect+b.where()+` ORDER BY w.created_at DESC, w.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	return out, total, err
}

// WeighingSummary adalah strip Hasil Timbang.
type WeighingSummary struct {
	Weighed, AvgG, Never, Overdue int
}

func (s *Store) weighingSummary(ctx context.Context, farmID string, date, overdueBefore time.Time) (WeighingSummary, error) {
	var sm WeighingSummary
	q := s.d.Q(ctx)
	if err := q.QueryRow(ctx, `SELECT count(DISTINCT livestock_id), coalesce(round(avg(weight_g)), 0)::bigint FROM weighings
		WHERE farm_id = $1 AND date = $2 AND type = 'routine' AND correction_state <> 'superseded'`, farmID, date).Scan(&sm.Weighed, &sm.AvgG); err != nil {
		return sm, err
	}
	if err := q.QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE l.farm_id = $1 AND l.status = 'active' AND NOT EXISTS
		(SELECT 1 FROM weighings w WHERE w.livestock_id = l.id AND w.type = 'routine' AND w.correction_state <> 'superseded')`, farmID).Scan(&sm.Never); err != nil {
		return sm, err
	}
	n, err := s.overdueCount(ctx, farmID, overdueBefore, nil)
	sm.Overdue = n
	return sm, err
}

const overdueFrom = `
	FROM livestock l
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN LATERAL (SELECT max(w.date) AS d FROM weighings w WHERE w.livestock_id = l.id AND w.type = 'routine' AND w.correction_state <> 'superseded') lw ON true`

func overdueWhere(farmID string, cutoff time.Time, f *OverdueFilter) *qb {
	b := &qb{}
	b.add(`l.farm_id = $#`, farmID)
	b.add(`l.status = 'active'`)
	b.add(`(lw.d IS NULL OR lw.d < $#)`, cutoff)
	if f != nil {
		if f.Q != "" {
			b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
		}
		if f.PenID != "" {
			b.add(`l.pen_id = $#`, f.PenID)
		}
		if f.BlockID != "" {
			b.add(`l.block_id = $#`, f.BlockID)
		}
		switch f.Group {
		case "never":
			b.add(`lw.d IS NULL`)
		case "late":
			b.add(`lw.d IS NOT NULL`)
		}
	}
	return b
}

// OverdueFilter adalah saringan tab Belum Ditimbang. Group: "never" (belum pernah), "late" (pernah, lewat jadwal), "" (keduanya).
type OverdueFilter struct{ Q, PenID, BlockID, Group string }

func (s *Store) overdueCount(ctx context.Context, farmID string, cutoff time.Time, f *OverdueFilter) (int, error) {
	b := overdueWhere(farmID, cutoff, f)
	var n int
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) `+overdueFrom+b.where(), b.args...).Scan(&n)
	return n, err
}

// OverdueRow adalah satu ternak belum ditimbang.
type OverdueRow struct {
	Livestock LRef
	LastG     *int64
	LastOn    *time.Time
}

func (s *Store) listOverdue(ctx context.Context, farmID string, cutoff time.Time, f OverdueFilter, p pageParams) ([]OverdueRow, int, error) {
	total, err := s.overdueCount(ctx, farmID, cutoff, &f)
	if err != nil {
		return nil, 0, err
	}
	b := overdueWhere(farmID, cutoff, &f)
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id::text, `+refCols+`, l.last_weight_g, lw.d `+overdueFrom+b.where()+
		` ORDER BY (lw.d IS NULL) DESC, lw.d ASC, l.eartag, l.id LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []OverdueRow
	for rows.Next() {
		var o OverdueRow
		if err := rows.Scan(append(append([]any{&o.Livestock.ID}, refDest(&o.Livestock)...), &o.LastG, &o.LastOn)...); err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

// prevWeight = bobot berlaku sebelum posisi kronologis (date, seq); exceptID dikecualikan.
func (s *Store) prevWeight(ctx context.Context, livestockID string, date, seq time.Time, exceptID string) (*int64, error) {
	var w int64
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT weight_g FROM weighings WHERE livestock_id = $1 AND correction_state <> 'superseded'
		AND ($4 = '' OR id::text <> $4) AND (date, seq_at) < ($2::date, $3::timestamptz) ORDER BY date DESC, seq_at DESC LIMIT 1`,
		livestockID, date, seq, exceptID).Scan(&w)
	if db.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Store) insertWeighing(ctx context.Context, farmID string, w *Weighing, seq time.Time, createdBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO weighings (id, farm_id, livestock_id, date, type, weight_g, notes, officer_id, officer_name, is_unusual,
			correction_state, corrects_id, correction_reason, corrected_by, corrected_by_name, seq_at, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
		w.ID, farmID, w.LivestockID, w.Date, w.Type, w.WeightG, nilIfEmpty(w.Notes), nilIfEmpty(w.OfficerID), w.OfficerName, w.IsUnusual,
		w.State, nilIfEmpty(w.CorrectsID), nilIfEmpty(w.Reason), nilIfEmpty(w.CorrectedBy.ID), nilIfEmpty(w.CorrectedBy.Name), seq, nilIfEmpty(createdBy), w.CreatedAt)
	return err
}

func (s *Store) supersede(ctx context.Context, id string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE weighings SET correction_state = 'superseded' WHERE id = $1`, id)
	return err
}

// seqOf mengambil seq_at catatan (kunci urut kronologis).
func (s *Store) seqOf(ctx context.Context, weighingID string) (time.Time, error) {
	var t time.Time
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT seq_at FROM weighings WHERE id = $1`, weighingID).Scan(&t)
	return t, err
}

// --- kesehatan ---------------------------------------------------------------------------------------

const healthSelect = `
	SELECT h.id::text, h.date, tt.id::text, tt.name, coalesce(h.complaint, ''), coalesce(h.action, ''),
	       coalesce(h.medicine_item_id::text, ''), coalesce(h.medicine_name, ''), coalesce(h.dose, ''), coalesce(h.result_notes, ''),
	       coalesce(h.officer_id::text, ''), h.officer_name, h.status_after, coalesce(h.quarantine_id::text, ''),
	       coalesce(q.quarantine_pen_id::text, ''), coalesce(q.quarantine_block_id::text, ''),
	       h.is_recovered, h.recovered_at, coalesce(h.recovered_by::text, ''), coalesce(h.recovered_by_name, ''),
	       coalesce(h.recorded_by::text, ''), h.recorded_by_name, h.created_at,
	       l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM health_records h
	JOIN treatment_types tt ON tt.id = h.treatment_type_id
	JOIN livestock l ON l.id = h.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN quarantines q ON q.id = h.quarantine_id`

func scanHealth(r scanner) (*Health, error) {
	var h Health
	err := r.Scan(&h.ID, &h.Date, &h.TreatmentType.ID, &h.TreatmentType.Name, &h.Complaint, &h.Action,
		&h.Medicine.ID, &h.Medicine.Name, &h.Dose, &h.ResultNotes,
		&h.Officer.ID, &h.Officer.Name, &h.StatusAfter, &h.QuarantineID,
		&h.QuarantineLoc.PenID, &h.QuarantineLoc.BlockID,
		&h.IsRecovered, &h.RecoveredAt, &h.RecoveredBy.ID, &h.RecoveredBy.Name,
		&h.RecordedBy.ID, &h.RecordedBy.Name, &h.CreatedAt,
		&h.Livestock.ID, &h.Livestock.Eartag, &h.Livestock.Sex, &h.Livestock.Breed, &h.Livestock.Status, &h.Livestock.Loc.PenID, &h.Livestock.Loc.BlockID)
	return &h, err
}

func (s *Store) collectHealth(ctx context.Context, sql string, args ...any) ([]Health, error) {
	rows, err := s.d.Q(ctx).Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Health
	for rows.Next() {
		h, err := scanHealth(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
	}
	return out, rows.Err()
}

func (s *Store) getHealth(ctx context.Context, farmID, id string, lock bool) (*Health, error) {
	q := healthSelect + ` WHERE h.farm_id = $1 AND h.id = $2`
	if lock {
		q += ` FOR UPDATE OF h`
	}
	h, err := scanHealth(s.d.Q(ctx).QueryRow(ctx, q, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return h, err
}

func (s *Store) listHealthOf(ctx context.Context, farmID, livestockID string, p pageParams) ([]Health, int, int, error) {
	var total, episodes int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM health_records WHERE farm_id = $1 AND livestock_id = $2`, farmID, livestockID).Scan(&total); err != nil {
		return nil, 0, 0, err
	}
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM quarantines WHERE farm_id = $1 AND livestock_id = $2`, farmID, livestockID).Scan(&episodes); err != nil {
		return nil, 0, 0, err
	}
	out, err := s.collectHealth(ctx, healthSelect+` WHERE h.farm_id = $1 AND h.livestock_id = $2 ORDER BY h.date DESC, h.created_at DESC, h.id DESC LIMIT $3 OFFSET $4`,
		farmID, livestockID, p.Limit, p.Offset)
	return out, total, episodes, err
}

// HealthFilter adalah saringan daftar Kesehatan.
type HealthFilter struct {
	From, To        time.Time
	Q               string
	LivestockID     string
	TreatmentTypeID string
	StatusAfter     string
	PenID           string
	OfficerID       string
}

func (s *Store) listHealth(ctx context.Context, farmID string, f HealthFilter, p pageParams) ([]Health, int, error) {
	b := &qb{}
	b.add(`h.farm_id = $#`, farmID)
	if !f.From.IsZero() {
		b.add(`h.date BETWEEN $# AND $#`, f.From, f.To)
	}
	if f.Q != "" {
		b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
	}
	if f.LivestockID != "" {
		b.add(`h.livestock_id = $#`, f.LivestockID)
	}
	if f.TreatmentTypeID != "" {
		b.add(`h.treatment_type_id = $#`, f.TreatmentTypeID)
	}
	if f.StatusAfter != "" {
		b.add(`h.status_after = $#`, f.StatusAfter)
	}
	if f.PenID != "" {
		b.add(`l.pen_id = $#`, f.PenID)
	}
	if f.OfficerID != "" {
		b.add(`h.officer_id = $#`, f.OfficerID)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM health_records h JOIN livestock l ON l.id = h.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	out, err := s.collectHealth(ctx, healthSelect+b.where()+` ORDER BY h.date DESC, h.created_at DESC, h.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	return out, total, err
}

// HealthSummary adalah strip daftar Kesehatan.
type HealthSummary struct{ Quarantined, Sick, Treatments, Recovered int }

func (s *Store) healthSummary(ctx context.Context, farmID string, from, to time.Time) (HealthSummary, error) {
	var sm HealthSummary
	q := s.d.Q(ctx)
	if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE is_quarantined), count(*) FILTER (WHERE condition = 'sick') FROM livestock WHERE farm_id = $1 AND status = 'active'`, farmID).
		Scan(&sm.Quarantined, &sm.Sick); err != nil {
		return sm, err
	}
	ranged, rangedRec := ``, ``
	args := []any{farmID}
	if !from.IsZero() {
		ranged = ` AND date BETWEEN $2 AND $3`
		rangedRec = ` AND (recovered_at AT TIME ZONE 'Asia/Jakarta')::date BETWEEN $2 AND $3`
		args = append(args, from, to)
	}
	if err := q.QueryRow(ctx, `SELECT count(*) FROM health_records WHERE farm_id = $1`+ranged, args...).Scan(&sm.Treatments); err != nil {
		return sm, err
	}
	err := q.QueryRow(ctx, `SELECT count(*) FROM health_records WHERE farm_id = $1 AND is_recovered`+rangedRec, args...).Scan(&sm.Recovered)
	return sm, err
}

func (s *Store) insertHealth(ctx context.Context, farmID string, h *Health, livestockID, recordedByID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO health_records (id, farm_id, livestock_id, date, treatment_type_id, complaint, action, medicine_item_id, medicine_name,
			dose, result_notes, officer_id, officer_name, status_after, quarantine_id, recorded_by, recorded_by_name, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
		h.ID, farmID, livestockID, h.Date, h.TreatmentType.ID, nilIfEmpty(h.Complaint), nilIfEmpty(h.Action), nilIfEmpty(h.Medicine.ID), nilIfEmpty(h.Medicine.Name),
		nilIfEmpty(h.Dose), nilIfEmpty(h.ResultNotes), nilIfEmpty(h.Officer.ID), h.Officer.Name, h.StatusAfter, nilIfEmpty(h.QuarantineID),
		nilIfEmpty(recordedByID), h.RecordedBy.Name, h.CreatedAt)
	return err
}

func (s *Store) linkHealthQuarantine(ctx context.Context, healthID, quarantineID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE health_records SET quarantine_id = $2 WHERE id = $1`, healthID, quarantineID)
	return err
}

func (s *Store) markRecovered(ctx context.Context, id string, at time.Time, by Ref) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE health_records SET is_recovered = true, recovered_at = $2, recovered_by = $3, recovered_by_name = $4 WHERE id = $1`,
		id, at, nilIfEmpty(by.ID), by.Name)
	return err
}

// healthByQuarantines mengelompokkan catatan kesehatan per episode (terbaru di atas).
func (s *Store) healthByQuarantines(ctx context.Context, ids []string) (map[string][]Health, error) {
	out := map[string][]Health{}
	if len(ids) == 0 {
		return out, nil
	}
	hs, err := s.collectHealth(ctx, healthSelect+` WHERE h.quarantine_id = ANY($1) ORDER BY h.date DESC, h.created_at DESC, h.id DESC`, ids)
	if err != nil {
		return nil, err
	}
	for _, h := range hs {
		out[h.QuarantineID] = append(out[h.QuarantineID], h)
	}
	return out, nil
}

// --- karantina -----------------------------------------------------------------------------------------

const quarantineSelect = `
	SELECT q.id::text, q.status, q.source, q.quarantine_pen_id::text, coalesce(q.quarantine_block_id::text, ''),
	       coalesce(q.origin_pen_id::text, ''), coalesce(q.origin_block_id::text, ''), q.start_date, q.end_date, coalesce(q.complaint, ''),
	       coalesce(q.officer_id::text, ''), coalesce(q.officer_name, ''), q.is_health_cleared, coalesce(q.destination, ''),
	       coalesce(q.end_transfer_id::text, ''), coalesce(q.end_transfer_number, ''), coalesce(q.end_notes, ''),
	       l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM quarantines q
	JOIN livestock l ON l.id = q.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id`

func scanQuarantine(r scanner) (*Quarantine, error) {
	var q Quarantine
	err := r.Scan(&q.ID, &q.Status, &q.Source, &q.QuarantineLoc.PenID, &q.QuarantineLoc.BlockID,
		&q.OriginLoc.PenID, &q.OriginLoc.BlockID, &q.StartDate, &q.EndDate, &q.Complaint,
		&q.Officer.ID, &q.Officer.Name, &q.IsHealthCleared, &q.Destination,
		&q.EndTransfer.ID, &q.EndTransfer.Name, &q.EndNotes,
		&q.Livestock.ID, &q.Livestock.Eartag, &q.Livestock.Sex, &q.Livestock.Breed, &q.Livestock.Status, &q.Livestock.Loc.PenID, &q.Livestock.Loc.BlockID)
	return &q, err
}

func (s *Store) getQuarantine(ctx context.Context, farmID, id string, lock bool) (*Quarantine, error) {
	sql := quarantineSelect + ` WHERE q.farm_id = $1 AND q.id = $2`
	if lock {
		sql += ` FOR UPDATE OF q`
	}
	q, err := scanQuarantine(s.d.Q(ctx).QueryRow(ctx, sql, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return q, err
}

// activeQuarantineOf mengambil episode aktif ternak (dikunci bila lock).
func (s *Store) activeQuarantineOf(ctx context.Context, livestockID string, lock bool) (*Quarantine, error) {
	sql := quarantineSelect + ` WHERE q.livestock_id = $1 AND q.status = 'active'`
	if lock {
		sql += ` FOR UPDATE OF q`
	}
	q, err := scanQuarantine(s.d.Q(ctx).QueryRow(ctx, sql, livestockID))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return q, err
}

// QuarantineFilter adalah saringan daftar karantina.
type QuarantineFilter struct {
	Status         []string
	LivestockID    string
	Q              string
	PenID, BlockID string
}

func (s *Store) listQuarantines(ctx context.Context, farmID string, f QuarantineFilter, p pageParams) ([]Quarantine, int, error) {
	b := &qb{}
	b.add(`q.farm_id = $#`, farmID)
	if len(f.Status) > 0 {
		b.add(`q.status = ANY($#)`, f.Status)
	}
	if f.LivestockID != "" {
		b.add(`q.livestock_id = $#`, f.LivestockID)
	}
	if f.Q != "" {
		b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
	}
	if f.PenID != "" {
		b.add(`q.quarantine_pen_id = $#`, f.PenID)
	}
	if f.BlockID != "" {
		b.add(`q.quarantine_block_id = $#`, f.BlockID)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM quarantines q JOIN livestock l ON l.id = q.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, quarantineSelect+b.where()+` ORDER BY q.start_date DESC, q.created_at DESC, q.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Quarantine
	for rows.Next() {
		q, err := scanQuarantine(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *q)
	}
	return out, total, rows.Err()
}

// QuarantineSummary adalah strip daftar karantina.
type QuarantineSummary struct {
	Quarantined, Recovered, Dead int
	AvgDays                      *float64
}

func (s *Store) quarantineSummary(ctx context.Context, farmID string, monthFrom, monthTo time.Time) (QuarantineSummary, error) {
	var sm QuarantineSummary
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'active'),
			count(*) FILTER (WHERE status = 'cleared' AND end_date BETWEEN $2 AND $3),
			count(*) FILTER (WHERE status = 'dead' AND end_date BETWEEN $2 AND $3),
			round(avg((end_date - start_date)::numeric) FILTER (WHERE status <> 'active'), 1)::float8
		FROM quarantines WHERE farm_id = $1`, farmID, monthFrom, monthTo).Scan(&sm.Quarantined, &sm.Recovered, &sm.Dead, &sm.AvgDays)
	return sm, err
}

func (s *Store) insertQuarantine(ctx context.Context, farmID string, q *Quarantine, createdBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO quarantines (id, farm_id, livestock_id, status, source, quarantine_pen_id, quarantine_block_id, origin_pen_id, origin_block_id,
			start_date, complaint, officer_id, officer_name, created_by)
		VALUES ($1, $2, $3, 'active', $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		q.ID, farmID, q.Livestock.ID, q.Source, q.QuarantineLoc.PenID, nilIfEmpty(q.QuarantineLoc.BlockID), nilIfEmpty(q.OriginLoc.PenID), nilIfEmpty(q.OriginLoc.BlockID),
		q.StartDate, nilIfEmpty(q.Complaint), nilIfEmpty(q.Officer.ID), nilIfEmpty(q.Officer.Name), nilIfEmpty(createdBy))
	return err
}

func (s *Store) touchQuarantine(ctx context.Context, id string, pen, block, complaint string, officer Ref) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE quarantines SET quarantine_pen_id = $2, quarantine_block_id = $3, complaint = coalesce($4, complaint),
			officer_id = coalesce($5::uuid, officer_id), officer_name = coalesce($6, officer_name), updated_at = now() WHERE id = $1`,
		id, pen, nilIfEmpty(block), nilIfEmpty(complaint), nilIfEmpty(officer.ID), nilIfEmpty(officer.Name))
	return err
}

// closeQuarantine mengakhiri episode (cleared/dead).
func (s *Store) closeQuarantine(ctx context.Context, id, status string, end time.Time, cleared *bool, destination string, transfer Ref, notes string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE quarantines SET status = $2, end_date = $3, is_health_cleared = $4, destination = $5, end_transfer_id = $6, end_transfer_number = $7,
			end_notes = $8, updated_at = now() WHERE id = $1`,
		id, status, end, cleared, nilIfEmpty(destination), nilIfEmpty(transfer.ID), nilIfEmpty(transfer.Name), nilIfEmpty(notes))
	return err
}

// --- keluar --------------------------------------------------------------------------------------------

const exitSelect = `
	SELECT x.id::text, x.number, x.category, x.date, coalesce(x.origin_pen_id::text, ''), coalesce(x.origin_block_id::text, ''), x.exit_weight_g, x.last_weight_g,
	       x.source_type, coalesce(x.source_id::text, ''), coalesce(x.source_number, ''), coalesce(x.customer_id::text, ''), coalesce(x.customer_name, ''),
	       coalesce(x.pic_id::text, ''), coalesce(x.pic_name, ''), coalesce(x.cause, ''), coalesce(x.destination, ''), coalesce(x.notes, ''), x.recorded_at,
	       l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM livestock_exits x
	JOIN livestock l ON l.id = x.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id`

func scanExit(r scanner) (*Exit, error) {
	var e Exit
	err := r.Scan(&e.ID, &e.Number, &e.Category, &e.Date, &e.OriginLoc.PenID, &e.OriginLoc.BlockID, &e.ExitWeightG, &e.LastWeightG,
		&e.SourceType, &e.SourceID, &e.SourceNumber, &e.CustomerID, &e.CustomerName,
		&e.PIC.ID, &e.PIC.Name, &e.Cause, &e.Destination, &e.Notes, &e.RecordedAt,
		&e.Livestock.ID, &e.Livestock.Eartag, &e.Livestock.Sex, &e.Livestock.Breed, &e.Livestock.Status, &e.Livestock.Loc.PenID, &e.Livestock.Loc.BlockID)
	return &e, err
}

func (s *Store) getExit(ctx context.Context, farmID, id string) (*Exit, error) {
	e, err := scanExit(s.d.Q(ctx).QueryRow(ctx, exitSelect+` WHERE x.farm_id = $1 AND x.id = $2`, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return e, err
}

// ExitFilter adalah saringan daftar Ternak Keluar.
type ExitFilter struct {
	From, To   time.Time
	Q          string
	Categories []string
	PenID      string
}

func (s *Store) listExits(ctx context.Context, farmID string, f ExitFilter, p pageParams) ([]Exit, int, error) {
	b := &qb{}
	b.add(`x.farm_id = $#`, farmID)
	if !f.From.IsZero() {
		b.add(`x.date BETWEEN $# AND $#`, f.From, f.To)
	}
	if f.Q != "" {
		e := likeEscape(f.Q)
		b.add(`(l.eartag ILIKE '%' || $# || '%' ESCAPE '\' OR x.number ILIKE '%' || $# || '%' ESCAPE '\')`, e, e)
	}
	if len(f.Categories) > 0 {
		b.add(`x.category = ANY($#)`, f.Categories)
	}
	if f.PenID != "" {
		b.add(`x.origin_pen_id = $#`, f.PenID)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock_exits x JOIN livestock l ON l.id = x.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, exitSelect+b.where()+` ORDER BY x.date DESC, x.created_at DESC, x.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Exit
	for rows.Next() {
		e, err := scanExit(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *e)
	}
	return out, total, rows.Err()
}

// ExitSummary adalah strip daftar Ternak Keluar.
type ExitSummary struct{ Sold, Dead, Slaughtered, Total int }

func (s *Store) exitSummary(ctx context.Context, farmID string, from, to time.Time) (ExitSummary, error) {
	var sm ExitSummary
	rng, args := ``, []any{farmID}
	if !from.IsZero() {
		rng = ` AND date BETWEEN $2 AND $3`
		args = append(args, from, to)
	}
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FILTER (WHERE category = 'sold'), count(*) FILTER (WHERE category = 'dead'),
			count(*) FILTER (WHERE category = 'slaughtered'), count(*) FROM livestock_exits WHERE farm_id = $1`+rng, args...).Scan(&sm.Sold, &sm.Dead, &sm.Slaughtered, &sm.Total)
	return sm, err
}

func (s *Store) insertExit(ctx context.Context, farmID string, e *Exit, recordedBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO livestock_exits (id, farm_id, number, livestock_id, category, source_type, source_id, source_number, customer_id, customer_name,
			date, origin_pen_id, origin_block_id, exit_weight_g, last_weight_g, pic_id, pic_name, cause, destination, notes, recorded_by, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`,
		e.ID, farmID, e.Number, e.Livestock.ID, e.Category, e.SourceType, nilIfEmpty(e.SourceID), nilIfEmpty(e.SourceNumber), nilIfEmpty(e.CustomerID), nilIfEmpty(e.CustomerName),
		e.Date, nilIfEmpty(e.OriginLoc.PenID), nilIfEmpty(e.OriginLoc.BlockID), e.ExitWeightG, e.LastWeightG, nilIfEmpty(e.PIC.ID), nilIfEmpty(e.PIC.Name),
		nilIfEmpty(e.Cause), nilIfEmpty(e.Destination), nilIfEmpty(e.Notes), nilIfEmpty(recordedBy), e.RecordedAt)
	return err
}

// --- kematian --------------------------------------------------------------------------------------------

const mortalitySelect = `
	SELECT m.id::text, m.number, m.exit_id::text, m.date, m.death_weight_g, m.cause, coalesce(m.officer_id::text, ''), m.officer_name,
	       m.price_per_kg_amount, m.loss_amount, coalesce(m.notes, ''), coalesce(u.storage_key, ''), m.status,
	       coalesce(m.reported_by::text, ''), m.reported_by_name, m.created_at, coalesce(m.approved_by::text, ''), coalesce(m.approved_by_name, ''), m.approved_at,
	       l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM mortalities m
	JOIN livestock l ON l.id = m.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN uploads u ON u.id = m.photo_upload_id`

func scanMortality(r scanner) (*Mortality, error) {
	var m Mortality
	err := r.Scan(&m.ID, &m.Number, &m.ExitID, &m.Date, &m.DeathWeightG, &m.Cause, &m.Officer.ID, &m.Officer.Name,
		&m.PricePerKg, &m.LossAmount, &m.Notes, &m.PhotoUpload, &m.Status,
		&m.ReportedBy.ID, &m.ReportedBy.Name, &m.CreatedAt, &m.ApprovedBy.ID, &m.ApprovedBy.Name, &m.ApprovedAt,
		&m.Livestock.ID, &m.Livestock.Eartag, &m.Livestock.Sex, &m.Livestock.Breed, &m.Livestock.Status, &m.Livestock.Loc.PenID, &m.Livestock.Loc.BlockID)
	return &m, err
}

func (s *Store) getMortality(ctx context.Context, farmID, id string, lock bool) (*Mortality, error) {
	q := mortalitySelect + ` WHERE m.farm_id = $1 AND m.id = $2`
	if lock {
		q += ` FOR UPDATE OF m`
	}
	m, err := scanMortality(s.d.Q(ctx).QueryRow(ctx, q, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return m, err
}

// MortalityFilter adalah saringan daftar Kematian.
type MortalityFilter struct {
	From, To time.Time
	Status   []string
	Q        string
	PenID    string
}

func (s *Store) listMortalities(ctx context.Context, farmID string, f MortalityFilter, p pageParams) ([]Mortality, int, error) {
	b := &qb{}
	b.add(`m.farm_id = $#`, farmID)
	if !f.From.IsZero() {
		b.add(`m.date BETWEEN $# AND $#`, f.From, f.To)
	}
	if len(f.Status) > 0 {
		b.add(`m.status = ANY($#)`, f.Status)
	}
	if f.Q != "" {
		e := likeEscape(f.Q)
		b.add(`(l.eartag ILIKE '%' || $# || '%' ESCAPE '\' OR m.number ILIKE '%' || $# || '%' ESCAPE '\')`, e, e)
	}
	if f.PenID != "" {
		b.add(`l.pen_id = $#`, f.PenID)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM mortalities m JOIN livestock l ON l.id = m.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, mortalitySelect+b.where()+` ORDER BY m.date DESC, m.created_at DESC, m.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Mortality
	for rows.Next() {
		m, err := scanMortality(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *m)
	}
	return out, total, rows.Err()
}

// MortalitySummary adalah strip daftar Kematian.
type MortalitySummary struct {
	Dead, Pending int
	Loss          int64
}

func (s *Store) mortalitySummary(ctx context.Context, farmID string, from, to time.Time) (MortalitySummary, error) {
	var sm MortalitySummary
	rng, args := ``, []any{farmID}
	if !from.IsZero() {
		rng = ` AND date BETWEEN $2 AND $3`
		args = append(args, from, to)
	}
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE status = 'reported'), coalesce(sum(loss_amount), 0)::bigint
		FROM mortalities WHERE farm_id = $1`+rng, args...).Scan(&sm.Dead, &sm.Pending, &sm.Loss)
	return sm, err
}

func (s *Store) insertMortality(ctx context.Context, farmID string, m *Mortality, photoUploadID, reportedBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO mortalities (id, farm_id, number, livestock_id, exit_id, date, death_weight_g, cause, officer_id, officer_name,
			price_per_kg_amount, loss_amount, notes, photo_upload_id, status, reported_by, reported_by_name, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 'reported', $15, $16, $17)`,
		m.ID, farmID, m.Number, m.Livestock.ID, m.ExitID, m.Date, m.DeathWeightG, m.Cause, nilIfEmpty(m.Officer.ID), m.Officer.Name,
		m.PricePerKg, m.LossAmount, nilIfEmpty(m.Notes), nilIfEmpty(photoUploadID), nilIfEmpty(reportedBy), m.ReportedBy.Name, m.CreatedAt)
	return err
}

func (s *Store) approveMortality(ctx context.Context, id string, by Ref, at time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE mortalities SET status = 'approved', approved_by = $2, approved_by_name = $3, approved_at = $4 WHERE id = $1`, id, nilIfEmpty(by.ID), by.Name, at)
	return err
}

// --- masuk ----------------------------------------------------------------------------------------------

const intakeSelect = `
	SELECT i.id::text, i.entry_date, i.initial_weight_g, i.origin, coalesce(i.source_name, ''), i.placement_pen_id::text, coalesce(i.placement_block_id::text, ''),
	       coalesce(i.quarantine_id::text, ''), coalesce(i.supplier_id::text, ''),
	       l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')
	FROM livestock_intakes i
	JOIN livestock l ON l.id = i.livestock_id
	LEFT JOIN breeds b ON b.id = l.breed_id`

func scanIntake(r scanner) (*Intake, error) {
	var i Intake
	err := r.Scan(&i.ID, &i.EntryDate, &i.InitialG, &i.Origin, &i.SourceName, &i.Placement.PenID, &i.Placement.BlockID, &i.QuarantineID, &i.SupplierID,
		&i.Livestock.ID, &i.Livestock.Eartag, &i.Livestock.Sex, &i.Livestock.Breed, &i.Livestock.Status, &i.Livestock.Loc.PenID, &i.Livestock.Loc.BlockID)
	return &i, err
}

// IntakeFilter adalah saringan daftar Ternak Masuk.
type IntakeFilter struct {
	From, To   time.Time
	Q          string
	SupplierID string
	PenID      string
	Origin     string
}

func (f IntakeFilter) where(farmID string, withQ bool) *qb {
	b := &qb{}
	b.add(`i.farm_id = $#`, farmID)
	if !f.From.IsZero() {
		b.add(`i.entry_date BETWEEN $# AND $#`, f.From, f.To)
	}
	if withQ && f.Q != "" {
		b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
	}
	if f.SupplierID != "" {
		b.add(`i.supplier_id = $#`, f.SupplierID)
	}
	if f.PenID != "" {
		b.add(`i.placement_pen_id = $#`, f.PenID)
	}
	if f.Origin != "" {
		b.add(`i.origin = $#`, f.Origin)
	}
	return b
}

func (s *Store) listIntakes(ctx context.Context, farmID string, f IntakeFilter, p pageParams) ([]Intake, int, error) {
	b := f.where(farmID, true)
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock_intakes i JOIN livestock l ON l.id = i.livestock_id`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, intakeSelect+b.where()+` ORDER BY i.entry_date DESC, i.created_at DESC, i.id DESC LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Intake
	for rows.Next() {
		i, err := scanIntake(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *i)
	}
	return out, total, rows.Err()
}

// IntakeSummary adalah strip daftar Ternak Masuk (mengikuti periode + Filter, tidak mengikuti q).
type IntakeSummary struct {
	Count        int
	TotalG, AvgG int64
	TopSupplier  *TopSupplier
	ByDate       []DateCount
}

// TopSupplier adalah supplier dengan ternak masuk terbanyak.
type TopSupplier struct {
	ID, Name string
	Count    int
}

// DateCount adalah jumlah per tanggal.
type DateCount struct {
	Date  time.Time
	Count int
}

func (s *Store) intakeSummary(ctx context.Context, farmID string, f IntakeFilter) (IntakeSummary, error) {
	var sm IntakeSummary
	b := f.where(farmID, false)
	from := ` FROM livestock_intakes i JOIN livestock l ON l.id = i.livestock_id`
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*), coalesce(sum(i.initial_weight_g), 0)::bigint, coalesce(round(avg(i.initial_weight_g)), 0)::bigint`+from+b.where(), b.args...).
		Scan(&sm.Count, &sm.TotalG, &sm.AvgG); err != nil {
		return sm, err
	}
	var top TopSupplier
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT i.supplier_id::text, coalesce(max(i.source_name), ''), count(*)`+from+
		b.where()+` AND i.supplier_id IS NOT NULL GROUP BY i.supplier_id ORDER BY count(*) DESC, max(i.source_name), i.supplier_id LIMIT 1`, b.args...).Scan(&top.ID, &top.Name, &top.Count)
	if err == nil {
		sm.TopSupplier = &top
	} else if !db.IsNoRows(err) {
		return sm, err
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT i.entry_date, count(*)`+from+b.where()+` GROUP BY i.entry_date ORDER BY i.entry_date DESC`, b.args...)
	if err != nil {
		return sm, err
	}
	defer rows.Close()
	for rows.Next() {
		var dc DateCount
		if err := rows.Scan(&dc.Date, &dc.Count); err != nil {
			return sm, err
		}
		sm.ByDate = append(sm.ByDate, dc)
	}
	return sm, rows.Err()
}

func (s *Store) insertIntake(ctx context.Context, farmID, id, livestockID string, in *Intake, createdBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO livestock_intakes (id, farm_id, livestock_id, entry_date, initial_weight_g, origin, supplier_id, source_name,
			placement_pen_id, placement_block_id, quarantine_id, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		id, farmID, livestockID, in.EntryDate, in.InitialG, in.Origin, nilIfEmpty(in.SupplierID), nilIfEmpty(in.SourceName),
		in.Placement.PenID, nilIfEmpty(in.Placement.BlockID), nilIfEmpty(in.QuarantineID), nilIfEmpty(createdBy))
	return err
}

func (s *Store) updateIntakeSource(ctx context.Context, livestockID string, supplierID, sourceName string, origin string, entry time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock_intakes SET supplier_id = $2, source_name = $3, origin = $4, entry_date = $5 WHERE livestock_id = $1`,
		livestockID, nilIfEmpty(supplierID), nilIfEmpty(sourceName), origin, entry)
	return err
}
