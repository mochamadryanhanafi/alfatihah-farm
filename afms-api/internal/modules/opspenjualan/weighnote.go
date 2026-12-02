package opspenjualan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// Batas bobot wajar nota timbang (§6.13.2: 0–250 kg).
const maxWeighLineG = 250_000

type wnRow struct {
	ID, Number, Status string
	Date               time.Time
}

func (s *Service) lockWeighNote(ctx context.Context, farmID, wnID string) (*wnRow, error) {
	if !validUUID(wnID) {
		return nil, apperr.NotFound()
	}
	var w wnRow
	err := s.q(ctx).QueryRow(ctx, `SELECT id::text, number, status, date FROM weigh_notes WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, wnID).
		Scan(&w.ID, &w.Number, &w.Status, &w.Date)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internalErr(err)
	}
	return &w, nil
}

// WeighLineInput adalah satu baris PUT /weigh-notes/{id}/lines.
type WeighLineInput struct {
	Seq     *int
	Eartag  string
	WeightG *int64
}

func kgText(g int64) string {
	tenths := (g + 50) / 100
	return fmt.Sprintf("%d,%d", tenths/10, tenths%10)
}

// SaveWeighNoteLines — PUT /v1/weigh-notes/{id}/lines (weighnote.SaveLines): mengganti seluruh baris nota draft.
func (s *Service) SaveWeighNoteLines(ctx context.Context, p *auth.Principal, wnID string, lines []WeighLineInput) error {
	w, err := s.lockWeighNote(ctx, p.FarmID, wnID)
	if err != nil {
		return err
	}
	if w.Status != "draft" {
		return apperr.StateConflict("Hanya nota timbang draft yang dapat diubah.")
	}
	var v apperr.Validation
	if len(lines) == 0 {
		v.Add("lines", apperr.FieldRequired, "Tambahkan minimal satu baris.")
	}
	if len(lines) > 200 {
		v.Add("lines", apperr.FieldTooLarge, "Maksimal 200 baris per nota.")
	}
	type line struct {
		eartag string
		weight int64
	}
	norm := make([]line, 0, len(lines))
	seen := map[string]bool{}
	for i, l := range lines {
		f := func(n string) string { return fmt.Sprintf("lines.%d.%s", i, n) }
		tag := strings.TrimSpace(l.Eartag)
		switch n := len([]rune(tag)); {
		case n == 0:
			v.Add(f("eartag"), apperr.FieldRequired, "Eartag wajib diisi.")
		case n > 30:
			v.Add(f("eartag"), apperr.FieldTooLong, "Eartag terlalu panjang (maksimal 30 karakter).")
		default:
			key := strings.ToLower(tag)
			if seen[key] {
				v.Add(f("eartag"), apperr.FieldDuplicate, "Eartag sudah ada di nota ini.")
			}
			seen[key] = true
		}
		switch {
		case l.WeightG == nil || *l.WeightG <= 0:
			v.Add(f("weight_g"), apperr.FieldRequired, "Bobot wajib diisi dan harus lebih dari 0.")
		case *l.WeightG > maxWeighLineG:
			v.Add(f("weight_g"), apperr.FieldOutOfRange, fmt.Sprintf("Bobot %s kg untuk %s tidak wajar (batas: 0–250 kg). Periksa kembali input.", kgText(*l.WeightG), tag))
		default:
			norm = append(norm, line{tag, *l.WeightG})
		}
	}
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.checkPeriod(ctx, p.FarmID, w.Date); err != nil {
		return err
	}
	// Eartag terdaftar di farm ini → tautkan (baris tak terdaftar tetap boleh: is_registered=false).
	tags := make([]string, len(norm))
	for i, l := range norm {
		tags[i] = l.eartag
	}
	reg := map[string]string{}
	rows, err := s.q(ctx).Query(ctx, `SELECT lower(eartag), id::text FROM livestock WHERE farm_id = $1 AND lower(eartag) = ANY($2)`, p.FarmID, lowerAll(tags))
	if err != nil {
		return internalErr(err)
	}
	for rows.Next() {
		var tag, lid string
		if err := rows.Scan(&tag, &lid); err != nil {
			rows.Close()
			return internalErr(err)
		}
		reg[tag] = lid
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return internalErr(err)
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM weigh_note_items WHERE weigh_note_id = $1`, w.ID); err != nil {
		return internalErr(err)
	}
	var total int64
	for i, l := range norm {
		var lid any
		registered := false
		if x, ok := reg[strings.ToLower(l.eartag)]; ok {
			lid, registered = x, true
		}
		if _, err := q.Exec(ctx, `INSERT INTO weigh_note_items (id, farm_id, weigh_note_id, seq, eartag, livestock_id, is_registered, weight_g)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, id.New(), p.FarmID, w.ID, i+1, l.eartag, lid, registered, l.weight); err != nil {
			return internalErr(err)
		}
		total += l.weight
	}
	if _, err := q.Exec(ctx, `UPDATE weigh_notes SET head_count = $2, total_weight_g = $3 WHERE id = $1`, w.ID, len(norm), total); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "weigh_note.update", "weigh_note", w.ID, w.Number, "", map[string]any{"lines": map[string]any{"old": nil, "new": len(norm)}})
}

func lowerAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.ToLower(s)
	}
	return out
}

// CompleteWeighNote — POST /v1/weigh-notes/{id}/complete (weighnote.Complete): draft → completed. Tidak membuat invoice.
func (s *Service) CompleteWeighNote(ctx context.Context, p *auth.Principal, wnID string) error {
	w, err := s.lockWeighNote(ctx, p.FarmID, wnID)
	if err != nil {
		return err
	}
	if w.Status != "draft" {
		return apperr.StateConflict("Hanya nota timbang draft yang dapat diselesaikan.")
	}
	var n int
	var total int64
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*), coalesce(sum(weight_g), 0)::bigint FROM weigh_note_items WHERE weigh_note_id = $1`, w.ID).Scan(&n, &total); err != nil {
		return internalErr(err)
	}
	if n == 0 {
		return apperr.Unprocessable(apperr.CodeValidationFailed, "Semua baris harus punya bobot.",
			apperr.Field{Field: "lines", Code: apperr.FieldRequired, Message: "Semua baris harus punya bobot."})
	}
	if err := s.checkPeriod(ctx, p.FarmID, w.Date); err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE weigh_notes SET status = 'completed', head_count = $2, total_weight_g = $3 WHERE id = $1`, w.ID, n, total); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "weigh_note.complete", "weigh_note", w.ID, w.Number, "", statusChange("draft", "completed"))
}

// VoidWeighNote — POST /v1/weigh-notes/{id}/void (weighnote.Void): completed → cancelled.
func (s *Service) VoidWeighNote(ctx context.Context, p *auth.Principal, wnID, reason string) error {
	var v apperr.Validation
	rsn := checkReason(&v, reason, msgReasonRequired)
	if err := v.Err(); err != nil {
		return err
	}
	w, err := s.lockWeighNote(ctx, p.FarmID, wnID)
	if err != nil {
		return err
	}
	switch w.Status {
	case "cancelled":
		return apperr.StateConflict("Nota timbang sudah dibatalkan.")
	case "draft":
		return apperr.StateConflict("Nota timbang draft tidak dapat dibatalkan. Hapus nota draft.")
	}
	var active int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM invoices WHERE farm_id = $1 AND weigh_note_id = $2 AND status <> 'cancelled'`, p.FarmID, w.ID).Scan(&active); err != nil {
		return internalErr(err)
	}
	if active > 0 {
		return apperr.StateConflict("Nota yang dipakai invoice aktif tidak dapat dibatalkan.")
	}
	if err := s.checkPeriod(ctx, p.FarmID, w.Date); err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, `UPDATE weigh_notes SET status = 'cancelled', cancelled_at = $2, cancelled_by = $3, cancel_reason = $4 WHERE id = $1`,
		w.ID, s.now(), p.UserID, rsn); err != nil {
		return internalErr(err)
	}
	return s.auditAction(ctx, "weigh_note.void", "weigh_note", w.ID, w.Number, rsn, statusChange("completed", "cancelled"))
}

// DeleteDraftWeighNote — DELETE /v1/weigh-notes/{id} (weighnote.DeleteDraft): hanya draft; baris dihapus.
func (s *Service) DeleteDraftWeighNote(ctx context.Context, p *auth.Principal, wnID string) error {
	w, err := s.lockWeighNote(ctx, p.FarmID, wnID)
	if err != nil {
		return err
	}
	if w.Status != "draft" {
		return apperr.StateConflict("Hanya nota timbang draft yang dapat dihapus.")
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM weigh_note_items WHERE weigh_note_id = $1`, w.ID); err != nil {
		return internalErr(err)
	}
	if _, err := q.Exec(ctx, `DELETE FROM weigh_notes WHERE id = $1`, w.ID); err != nil {
		if db.PgError(err) != nil && db.PgError(err).Code == db.CodeForeignKeyViolation {
			return apperr.StateConflict("Hanya nota timbang draft yang dapat dihapus.")
		}
		return internalErr(err)
	}
	return s.auditAction(ctx, "weigh_note.delete", "weigh_note", w.ID, w.Number, "", statusChange("draft", "deleted"))
}
