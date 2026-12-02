package kandang

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// ShiftRef = {id, name, start_time, end_time} ("HH:MM").
type ShiftRef struct{ ID, Name, StartTime, EndTime string }

// HandoverView adalah serah terima (butir daftar maupun detail).
type HandoverView struct {
	ID, Number                                         string
	Date                                               time.Time
	HandoverTime                                       string
	FromShift, ToShift                                 ShiftRef
	Pen                                                PenRef
	Block                                              *BlockRef
	SystemCount, PhysicalCount, Difference             int
	SickCount, QuarantineCount, DeadCount              int
	FeedStatus, WaterStatus                            string
	Giver, Receiver                                    UserRef
	Issue, FollowUp, Notes, VarianceID, VarianceNumber string
	CreatedAt                                          time.Time
}

// HandoverSummary adalah ringkasan tetap (hari ini / bulan berjalan), tidak ikut saringan.
type HandoverSummary struct{ TodayCount, DifferenceCountThisMonth int }

const selectHandover = `
	SELECT h.id, h.number, h.date, h.handover_time,
	       fs.id, fs.name, to_char(fs.start_time, 'HH24:MI'), to_char(fs.end_time, 'HH24:MI'),
	       ts.id, ts.name, to_char(ts.start_time, 'HH24:MI'), to_char(ts.end_time, 'HH24:MI'),
	       p.id, p.name, p.code, b.id, b.name, b.code,
	       h.system_count, h.physical_count, h.difference, h.sick_count, h.quarantine_count, h.dead_count,
	       h.feed_status, h.water_status, g.id, g.display_name, r.id, r.display_name,
	       coalesce(h.issue, ''), coalesce(h.follow_up, ''), coalesce(h.notes, ''),
	       coalesce(h.variance_id::text, ''), coalesce(h.variance_number, ''), h.created_at
	FROM handovers h
	JOIN shifts fs ON fs.id = h.from_shift_id JOIN shifts ts ON ts.id = h.to_shift_id
	JOIN pens p ON p.id = h.pen_id LEFT JOIN blocks b ON b.id = h.block_id
	JOIN users g ON g.id = h.giver_id JOIN users r ON r.id = h.receiver_id`

func scanHandover(r scanner) (*HandoverView, error) {
	var h HandoverView
	var bID, bN, bC *string
	if err := r.Scan(&h.ID, &h.Number, &h.Date, &h.HandoverTime,
		&h.FromShift.ID, &h.FromShift.Name, &h.FromShift.StartTime, &h.FromShift.EndTime,
		&h.ToShift.ID, &h.ToShift.Name, &h.ToShift.StartTime, &h.ToShift.EndTime,
		&h.Pen.ID, &h.Pen.Name, &h.Pen.Code, &bID, &bN, &bC,
		&h.SystemCount, &h.PhysicalCount, &h.Difference, &h.SickCount, &h.QuarantineCount, &h.DeadCount,
		&h.FeedStatus, &h.WaterStatus, &h.Giver.ID, &h.Giver.Name, &h.Receiver.ID, &h.Receiver.Name,
		&h.Issue, &h.FollowUp, &h.Notes, &h.VarianceID, &h.VarianceNumber, &h.CreatedAt); err != nil {
		return nil, err
	}
	if bID != nil {
		h.Block = &BlockRef{ID: *bID, Name: *bN, Code: *bC}
	}
	return &h, nil
}

// ListHandovers — GET /v1/handovers (AFMS-207). Lingkup: seluruh farm.
func (s *Service) ListHandovers(ctx context.Context, p *auth.Principal, lp ListParams) ([]HandoverView, HandoverSummary, httpPage, error) {
	var sum HandoverSummary
	var out []HandoverView
	var total int
	var more bool
	switch lp.Sort {
	case "", "-date":
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		b := &qb{}
		b.add("h.farm_id = ?", p.FarmID)
		b.dateRange("h.date", lp.From, lp.To)
		if lp.PenID != "" {
			b.add("h.pen_id = ?", lp.PenID)
		}
		if lp.ShiftID != "" {
			b.add("h.from_shift_id = ?", lp.ShiftID)
		}
		if lp.HasDiff {
			b.raw("h.difference <> 0")
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM handovers h WHERE `+b.where(), b.args...).Scan(&total); err != nil {
			return internal(err)
		}
		args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
		rows, err := q.Query(ctx, selectHandover+` WHERE `+b.where()+
			fmt.Sprintf(` ORDER BY h.date DESC, h.handover_time DESC, h.created_at DESC, h.id DESC LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
		if err != nil {
			return internal(err)
		}
		defer rows.Close()
		for rows.Next() {
			h, err := scanHandover(rows)
			if err != nil {
				return internal(err)
			}
			out = append(out, *h)
		}
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		if more = len(out) > lp.Limit; more {
			out = out[:lp.Limit]
		}
		today := s.today()
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		return internal0(q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE date = $2), count(*) FILTER (WHERE difference <> 0 AND date >= $3 AND date <= $4)
			FROM handovers WHERE farm_id = $1`, p.FarmID, today, first, first.AddDate(0, 1, -1)).
			Scan(&sum.TodayCount, &sum.DifferenceCountThisMonth))
	})
	if err != nil {
		return nil, sum, httpPage{}, err
	}
	return out, sum, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

// GetHandover — GET /v1/handovers/{id} (AFMS-209).
func (s *Service) GetHandover(ctx context.Context, p *auth.Principal, handoverID string) (*HandoverView, error) {
	if !validID(handoverID) {
		return nil, apperr.NotFound()
	}
	h, err := scanHandover(s.q(ctx).QueryRow(ctx, selectHandover+` WHERE h.farm_id = $1 AND h.id = $2`, p.FarmID, handoverID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return h, nil
}

// HandoverInput adalah isian Buat Serah Terima. PhysicalCount nil = tidak dikirim.
type HandoverInput struct {
	Date, HandoverTime                    string
	FromShiftID, ToShiftID                string
	ReceiverID, PenID, BlockID            string
	PhysicalCount                         *int
	SickCount, QuarantineCount, DeadCount int
	FeedStatus, WaterStatus               string
	Issue, FollowUp, Notes                string
}

var hhmm = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

const maxCount = 99_999

// CreateHandover — POST /v1/handovers (AFMS-208). "Hitung buta": system_count baru dibuat saat simpan.
func (s *Service) CreateHandover(ctx context.Context, p *auth.Principal, in HandoverInput) (*HandoverView, error) {
	farm := p.FarmID
	var v apperr.Validation
	date, derr := parseDate(in.Date)
	switch {
	case in.Date == "" || derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldInvalid, "Tanggal tidak boleh melewati hari ini.")
	}
	if !hhmm.MatchString(in.HandoverTime) {
		v.Add("handover_time", apperr.FieldRequired, "Jam serah terima wajib diisi.")
	}
	if in.FromShiftID == "" {
		v.Add("from_shift_id", apperr.FieldRequired, "Shift asal wajib dipilih.")
	}
	switch {
	case in.ToShiftID == "":
		v.Add("to_shift_id", apperr.FieldRequired, "Shift berikutnya wajib dipilih.")
	case in.ToShiftID == in.FromShiftID:
		v.Add("to_shift_id", apperr.FieldInvalid, "Shift berikutnya harus berbeda dari shift asal.")
	}
	switch {
	case in.ReceiverID == "":
		v.Add("receiver_id", apperr.FieldRequired, "Petugas menerima wajib dipilih.")
	case in.ReceiverID == p.UserID:
		v.Add("receiver_id", apperr.FieldInvalid, "Petugas menerima harus berbeda dari petugas menyerahkan.")
	}
	if in.PenID == "" {
		v.Add("pen_id", apperr.FieldRequired, "Kandang wajib dipilih.")
	}
	switch {
	case in.PhysicalCount == nil:
		v.Add("physical_count", apperr.FieldRequired, "Jumlah fisik wajib diisi.")
	case *in.PhysicalCount < 0:
		v.Add("physical_count", apperr.FieldTooSmall, "Jumlah tidak boleh kurang dari 0.")
	case *in.PhysicalCount > maxCount:
		v.Add("physical_count", apperr.FieldTooLarge, "Jumlah fisik terlalu besar.")
	}
	for _, c := range []struct {
		field string
		n     int
	}{{"sick_count", in.SickCount}, {"quarantine_count", in.QuarantineCount}, {"dead_count", in.DeadCount}} {
		switch {
		case c.n < 0:
			v.Add(c.field, apperr.FieldTooSmall, "Jumlah tidak boleh kurang dari 0.")
		case c.n > maxCount:
			v.Add(c.field, apperr.FieldTooLarge, "Jumlah terlalu besar.")
		}
	}
	if !supplyStates[in.FeedStatus] {
		v.Add("feed_status", apperr.FieldRequired, "Status pakan wajib dipilih.")
	}
	if !supplyStates[in.WaterStatus] {
		v.Add("water_status", apperr.FieldRequired, "Status air wajib dipilih.")
	}
	issue, followUp, notes := strings.TrimSpace(in.Issue), strings.TrimSpace(in.FollowUp), strings.TrimSpace(in.Notes)
	for _, c := range []struct{ field, val string }{{"issue", issue}, {"follow_up", followUp}, {"notes", notes}} {
		if utf8.RuneCountInString(c.val) > 500 {
			v.Add(c.field, apperr.FieldTooLong, "Maksimal 500 karakter.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// --- rujukan ---
	fromShift, err := s.shiftByID(ctx, farm, in.FromShiftID)
	if err != nil {
		return nil, err
	}
	if fromShift == nil {
		return nil, refNotFound("", "from_shift_id", "Shift tidak ditemukan.")
	}
	toShift, err := s.shiftByID(ctx, farm, in.ToShiftID)
	if err != nil {
		return nil, err
	}
	if toShift == nil {
		return nil, refNotFound("", "to_shift_id", "Shift tidak ditemukan.")
	}
	receiver, err := s.activeUser(ctx, farm, in.ReceiverID)
	if err != nil {
		return nil, err
	}
	if receiver == nil {
		return nil, refNotFound("", "receiver_id", "Petugas tidak ditemukan.")
	}
	pen, err := s.penRef(ctx, farm, in.PenID)
	if err != nil {
		return nil, err
	}
	if pen == nil {
		return nil, refNotFound("", "pen_id", "Kandang tidak ditemukan.")
	}
	if in.BlockID != "" {
		blk, err := s.blockByID(ctx, farm, in.BlockID, false)
		if err != nil {
			return nil, err
		}
		if blk == nil || blk.Pen.ID != pen.ID {
			return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "block_id", apperr.FieldInvalid, "Blok tidak ada di kandang ini.")
		}
	}

	// --- cuplikan sistem (dibekukan) & simpan ---
	system, err := s.ls.ActiveCount(ctx, farm, pen.ID, in.BlockID)
	if err != nil {
		return nil, internal(err)
	}
	physical := *in.PhysicalCount
	diff := physical - system
	hid := id.New()
	number, err := docseq.Next(ctx, s.q(ctx), farm, "SERAH-TERIMA", date)
	if err != nil {
		return nil, internal(err)
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO handovers (id, farm_id, number, date, handover_time, from_shift_id, to_shift_id, pen_id, block_id,
			system_count, physical_count, difference, sick_count, quarantine_count, dead_count, feed_status, water_status,
			giver_id, receiver_id, issue, follow_up, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`,
		hid, farm, number, date, in.HandoverTime, fromShift.ID, toShift.ID, pen.ID, nilStr(in.BlockID),
		system, physical, diff, in.SickCount, in.QuarantineCount, in.DeadCount, in.FeedStatus, in.WaterStatus,
		p.UserID, receiver.ID, nilStr(issue), nilStr(followUp), nilStr(notes)); err != nil {
		return nil, internal(err)
	}
	if _, err := q.Exec(ctx, `INSERT INTO handover_counts (handover_id, block_id, system_count, physical_count) VALUES ($1, $2, $3, $4)`,
		hid, nilStr(in.BlockID), system, physical); err != nil {
		return nil, internal(err)
	}
	if diff != 0 {
		vid, vnum, err := s.vr.CreateFromHandover(ctx, farm, HandoverVariance{HandoverID: hid, HandoverNumber: number, Date: date,
			PenID: pen.ID, BlockID: in.BlockID, SystemCount: system, PhysicalCount: physical, Difference: diff, ActorID: p.UserID})
		if err != nil {
			return nil, internal(err)
		}
		if _, err := q.Exec(ctx, `UPDATE handovers SET variance_id = $2, variance_number = $3 WHERE id = $1`, hid, vid, vnum); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "handover.create", EntityType: "handover", EntityID: hid,
		Changes: map[string]any{"number": number, "difference": diff}}); err != nil {
		return nil, internal(err)
	}
	return s.GetHandover(ctx, p, hid)
}

// shiftByID membaca shift aktif milik farm; nil bila tidak ada.
func (s *Service) shiftByID(ctx context.Context, farmID, shiftID string) (*ShiftRef, error) {
	if !validID(shiftID) {
		return nil, nil
	}
	var sh ShiftRef
	err := s.q(ctx).QueryRow(ctx, `SELECT id, name, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI') FROM shifts
		WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, shiftID).Scan(&sh.ID, &sh.Name, &sh.StartTime, &sh.EndTime)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, internal(err)
	}
	return &sh, nil
}
