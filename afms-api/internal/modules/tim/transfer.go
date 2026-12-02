package tim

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
)

// Transfer adalah satu baris riwayat perpindahan (StaffTransfer, kontrak §4.7).
type Transfer struct {
	ID            string
	Employee      Ref
	EffectiveDate string
	Type          string
	From          *Place
	To            Place
	Reason        string
	CreatedBy     *Ref
	CreatedAt     time.Time
}

type transferRow struct {
	ID            string
	EmployeeID    string
	EffectiveDate string
	Type          string
	From          *Place
	To            Place
	Reason        string
	At            time.Time
}

// TransferFilter adalah saringan daftar perpindahan.
type TransferFilter struct {
	Q          string
	EmployeeID string
	From, To   string // rentang effective_date (YYYY-MM-DD); kosong = tanpa batas
	Limit      int
	After      *TransferCursor
}

// TransferCursor: urut effective_date menurun, lalu id menurun.
type TransferCursor struct {
	D  string `json:"d"`
	ID string `json:"id"`
}

// TransferSummary: bulan kalender berjalan, tidak mengikuti parameter; tipe entry tidak dihitung.
type TransferSummary struct{ MonthTransfers, MonthEmployees int }

// TransferInput adalah isian Catat Perpindahan.
type TransferInput struct {
	EmployeeID, PenID, BlockID, Shift, EffectiveDate, Reason string
}

func (s *Service) insertTransfer(ctx context.Context, p *auth.Principal, t transferRow) error {
	var fp, fb, fs any
	if t.From != nil {
		fp, fb, fs = t.From.PenID, t.From.BlockID, t.From.Shift
	}
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO employee_transfers (id, farm_id, employee_id, effective_date, type,
			from_pen_id, from_block_id, from_shift, to_pen_id, to_block_id, to_shift, reason, created_by, created_at)
		VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		t.ID, p.FarmID, t.EmployeeID, t.EffectiveDate, t.Type, fp, fb, fs, t.To.PenID, t.To.BlockID, t.To.Shift, t.Reason, p.UserID, t.At)
	return err
}

const transferSelect = `
	SELECT t.id::text, t.employee_id::text, e.name, t.effective_date::text, t.type,
	       t.from_pen_id::text, t.from_block_id::text, t.from_shift, t.to_pen_id::text, t.to_block_id::text, t.to_shift,
	       t.reason, coalesce(t.created_by::text, ''), coalesce(u.name, ''), t.created_at
	FROM employee_transfers t
	JOIN employees e ON e.id = t.employee_id
	LEFT JOIN users u ON u.id = t.created_by`

func scanTransfer(r scanner) (*Transfer, error) {
	var (
		t            Transfer
		fp, fb, fs   *string
		cbID, cbName string
	)
	if err := r.Scan(&t.ID, &t.Employee.ID, &t.Employee.Name, &t.EffectiveDate, &t.Type, &fp, &fb, &fs,
		&t.To.PenID, &t.To.BlockID, &t.To.Shift, &t.Reason, &cbID, &cbName, &t.CreatedAt); err != nil {
		return nil, err
	}
	if fp != nil && fb != nil && fs != nil {
		t.From = &Place{PenID: *fp, BlockID: *fb, Shift: *fs}
	}
	if cbID != "" {
		t.CreatedBy = &Ref{ID: cbID, Name: cbName}
	}
	return &t, nil
}

func (s *Service) fillTransfers(ctx context.Context, farmID string, items []Transfer) error {
	var pls []*Place
	for i := range items {
		pls = append(pls, &items[i].To)
		if items[i].From != nil {
			pls = append(pls, items[i].From)
		}
	}
	return s.fillPlaces(ctx, farmID, pls...)
}

// ListTransfers — stafftransfer.List.
func (s *Service) ListTransfers(ctx context.Context, p *auth.Principal, f TransferFilter) (items []Transfer, total int, sum TransferSummary, err error) {
	if f.EmployeeID != "" && !IsUUID(f.EmployeeID) {
		return nil, 0, sum, apperr.BadRequest("Parameter employee_id tidak valid.")
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		var placeIDs []string
		if f.Q != "" {
			ids, err := s.places.Search(ctx, p.FarmID, f.Q)
			if err != nil {
				return err
			}
			placeIDs = ids
		}
		conds := func(b *qb) string {
			c := []string{"t.farm_id = " + b.arg(p.FarmID)}
			if f.EmployeeID != "" {
				c = append(c, "t.employee_id = "+b.arg(f.EmployeeID))
			} else {
				c = append(c, "t.type <> 'entry'") // AFMS-707 tidak menampilkan entry
			}
			if f.From != "" {
				c = append(c, "t.effective_date >= "+b.arg(f.From)+"::date")
			}
			if f.To != "" {
				c = append(c, "t.effective_date <= "+b.arg(f.To)+"::date")
			}
			if f.Q != "" {
				name := b.arg("%" + escapeLike(f.Q) + "%")
				cond := "e.name ILIKE " + name
				if len(placeIDs) > 0 {
					ph := b.arg(placeIDs)
					cond += " OR t.from_pen_id = ANY(" + ph + "::uuid[]) OR t.to_pen_id = ANY(" + ph + "::uuid[])" +
						" OR t.from_block_id = ANY(" + ph + "::uuid[]) OR t.to_block_id = ANY(" + ph + "::uuid[])"
				}
				c = append(c, "("+cond+")")
			}
			return strings.Join(c, " AND ")
		}
		cb := &qb{}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM employee_transfers t JOIN employees e ON e.id = t.employee_id WHERE `+conds(cb), cb.args...).Scan(&total); err != nil {
			return err
		}
		lb := &qb{}
		where := conds(lb)
		if f.After != nil {
			where += fmt.Sprintf(" AND (t.effective_date, t.id::text) < (%s::date, %s::text)", lb.arg(f.After.D), lb.arg(f.After.ID))
		}
		rows, err := q.Query(ctx, transferSelect+` WHERE `+where+` ORDER BY t.effective_date DESC, t.id::text DESC LIMIT `+lb.arg(f.Limit+1), lb.args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			t, err := scanTransfer(rows)
			if err != nil {
				return err
			}
			items = append(items, *t)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		first, next := MonthBounds(MonthOf(s.now()))
		return q.QueryRow(ctx, `SELECT count(*), count(DISTINCT employee_id) FROM employee_transfers
			WHERE farm_id = $1 AND type <> 'entry' AND effective_date >= $2::date AND effective_date < $3::date`,
			p.FarmID, first, next).Scan(&sum.MonthTransfers, &sum.MonthEmployees)
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return items, total, sum, nil
}

// FillTransfers melengkapi nama kandang/blok untuk butir daftar.
func (s *Service) FillTransfers(ctx context.Context, farmID string, items []Transfer) error {
	return s.fillTransfers(ctx, farmID, items)
}

const msgSameDestination = "Tujuan sama dengan penempatan saat ini. Ubah kandang, blok, atau shift."

// CreateTransfer — stafftransfer.Create. Dipanggil di dalam transaksi permintaan.
func (s *Service) CreateTransfer(ctx context.Context, p *auth.Principal, in TransferInput) (*Transfer, error) {
	var v apperr.Validation
	emp, err := s.getEmployee(ctx, p.FarmID, in.EmployeeID, true) // mengunci baris ABK: perpindahan satu ABK berurutan
	if err != nil {
		return nil, internal(err)
	}
	if emp == nil {
		v.Add("employee_id", apperr.FieldRequired, "ABK wajib dipilih.")
	}
	to := Place{PenID: in.PenID, BlockID: in.BlockID, Shift: in.Shift}
	if in.PenID == "" {
		v.Add("pen_id", apperr.FieldRequired, "Kandang tujuan wajib dipilih.")
	} else if pen, err := s.lookupPen(ctx, p.FarmID, in.PenID); err != nil {
		return nil, internal(err)
	} else if pen == nil {
		v.Add("pen_id", apperr.FieldNotFound, "Kandang tujuan wajib dipilih.")
	} else if in.BlockID != "" {
		blk, err := s.lookupBlock(ctx, p.FarmID, in.PenID, in.BlockID)
		if err != nil {
			return nil, internal(err)
		}
		if blk == nil {
			v.Add("block_id", apperr.FieldNotFound, "Blok tujuan wajib dipilih.")
		}
	}
	if in.BlockID == "" {
		v.Add("block_id", apperr.FieldRequired, "Blok tujuan wajib dipilih.")
	}
	switch {
	case in.Shift == "":
		v.Add("shift", apperr.FieldRequired, "Shift tujuan wajib dipilih.")
	case !ValidShift(in.Shift):
		v.Add("shift", apperr.FieldInvalid, "Shift tujuan wajib dipilih.")
	}
	eff := ""
	if d, err := httpx.ParseDate(in.EffectiveDate); in.EffectiveDate == "" || err != nil {
		v.Add("effective_date", apperr.FieldRequired, "Tanggal efektif wajib diisi.")
	} else {
		eff = httpx.FormatDate(d)
	}
	reason := trimmed(in.Reason)
	switch {
	case reason == "":
		v.Add("reason", apperr.FieldRequired, "Alasan wajib diisi.")
	case runeLen(reason) > maxReason:
		v.Add("reason", apperr.FieldTooLong, "Alasan maksimal 500 karakter.")
	}
	var last string
	if emp != nil && eff != "" {
		if err := s.d.Q(ctx).QueryRow(ctx, `SELECT coalesce(max(effective_date)::text, '') FROM employee_transfers WHERE employee_id = $1`, emp.ID).Scan(&last); err != nil {
			return nil, internal(err)
		}
		if last != "" && eff < last {
			v.Add("effective_date", apperr.FieldOutOfRange, "Tanggal efektif tidak boleh sebelum perpindahan terakhir.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if emp.Status != EmployeeActive {
		return nil, apperr.StateConflict("ABK nonaktif tidak dapat dipindahkan.")
	}
	// Penempatan asal = penempatan terbaru (yang akan berlaku pada tanggal efektif, karena tanggal tidak boleh mundur).
	from, err := s.latestPlacement(ctx, emp.ID)
	if err != nil {
		return nil, internal(err)
	}
	if SamePlacement(from, to) {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, msgSameDestination)
	}
	now := s.now()
	row := transferRow{ID: newID(), EmployeeID: emp.ID, EffectiveDate: eff, Type: TransferType(from, to), From: from, To: to, Reason: reason, At: now}
	if err := s.insertTransfer(ctx, p, row); err != nil {
		return nil, internal(err)
	}
	if err := s.insertPlacement(ctx, p.FarmID, emp.ID, in.PenID, in.BlockID, in.Shift, eff, now); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "employee_transfer.create", EntityType: "employee_transfer", EntityID: row.ID,
		Changes: map[string]any{"type": row.Type, "employee_id": emp.ID}}); err != nil {
		return nil, internal(err)
	}
	t, err := scanTransfer(s.d.Q(ctx).QueryRow(ctx, transferSelect+` WHERE t.id = $1`, row.ID))
	if err != nil {
		return nil, internal(err)
	}
	out := []Transfer{*t}
	if err := s.fillTransfers(ctx, p.FarmID, out); err != nil {
		return nil, internal(err)
	}
	return &out[0], nil
}

// latestPlacement mengembalikan penempatan terbaru ABK (apa pun tanggalnya); nil bila belum pernah ditempatkan.
func (s *Service) latestPlacement(ctx context.Context, empID string) (*Place, error) {
	var pl Place
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT pen_id::text, block_id::text, shift, effective_date::text FROM employee_placements
		WHERE employee_id = $1 ORDER BY effective_date DESC, created_at DESC, id DESC LIMIT 1`, empID).Scan(&pl.PenID, &pl.BlockID, &pl.Shift, &pl.Since)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &pl, nil
}
