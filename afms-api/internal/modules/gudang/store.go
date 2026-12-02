package gudang

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// Store adalah adaptor PostgreSQL modul ini. Semua metode memakai d.Q(ctx) (transaksi permintaan bila ada)
// dan berlingkup farm_id.
type Store struct{ d *db.DB }

// NewStore membuat Store.
func NewStore(d *db.DB) *Store { return &Store{d: d} }

type rowScanner interface{ Scan(...any) error }

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// fmtQty merapikan teks numeric ("6.00" → "6", "1.50" → "1.5").
func fmtQty(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

func locRef(id, code, whID, whName *string) *LocationRef {
	if id == nil {
		return nil
	}
	l := &LocationRef{ID: *id, Code: deref(code)}
	l.WarehouseID, l.WarehouseName = deref(whID), deref(whName)
	return l
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nilStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---------------------------------------------------------------------------------------------
// Batch potong
// ---------------------------------------------------------------------------------------------

const batchSelect = `
	SELECT b.id, b.farm_id, b.number, b.status, b.slaughter_date, b.reason, coalesce(b.note, ''),
	       b.created_by, coalesce(u.name, ''), b.created_at, b.completed_at, coalesce(b.completion_note, ''),
	       b.service_fee_per_head_amount, b.service_fee_total_amount, b.expense_id, b.expense_number, b.version,
	       (SELECT count(*) FROM slaughter_batch_items i WHERE i.batch_id = b.id),
	       (SELECT count(*) FROM slaughter_batch_items i WHERE i.batch_id = b.id AND i.status = 'slaughtered'),
	       coalesce((SELECT sum(i.live_weight_g) FROM slaughter_batch_items i WHERE i.batch_id = b.id AND i.status = 'slaughtered'), 0),
	       coalesce((SELECT sum(i.carcass_weight_g) FROM slaughter_batch_items i WHERE i.batch_id = b.id AND i.status = 'slaughtered'), 0),
	       (SELECT count(*) FROM carcasses c WHERE c.slaughter_batch_id = b.id AND c.status = 'fresh')
	FROM slaughter_batches b
	LEFT JOIN users u ON u.id = b.created_by`

func scanBatch(r rowScanner) (*Batch, error) {
	var (
		b          Batch
		expID, num *string
	)
	if err := r.Scan(&b.ID, &b.FarmID, &b.Number, &b.Status, &b.SlaughterDate, &b.Reason, &b.Note,
		&b.CreatedBy.ID, &b.CreatedBy.Name, &b.CreatedAt, &b.CompletedAt, &b.CompletionNote,
		&b.FeePerHead, &b.FeeTotal, &expID, &num, &b.Version,
		&b.HeadCount, &b.SlaughteredCount, &b.TotalLiveG, &b.TotalCarcassG, &b.ReceivableCount); err != nil {
		return nil, err
	}
	if expID != nil {
		b.Cost = &NumRef{ID: *expID, Number: deref(num)}
	}
	return &b, nil
}

// BatchFilter adalah saringan daftar batch.
type BatchFilter struct {
	FarmID   string
	Status   []string
	From, To time.Time
	Asc      bool
	Limit    int
	Offset   int
}

// ListBatches mengembalikan satu halaman batch dan total yang cocok.
func (s *Store) ListBatches(ctx context.Context, f BatchFilter) ([]Batch, int, error) {
	q := s.d.Q(ctx)
	args := []any{f.FarmID}
	where := "b.farm_id = $1"
	if len(f.Status) > 0 {
		args = append(args, f.Status)
		where += fmt.Sprintf(" AND b.status = ANY($%d)", len(args))
	}
	if !f.From.IsZero() {
		args = append(args, f.From, f.To)
		where += fmt.Sprintf(" AND b.slaughter_date BETWEEN $%d AND $%d", len(args)-1, len(args))
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM slaughter_batches b WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	dir := "DESC"
	if f.Asc {
		dir = "ASC"
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := q.Query(ctx, batchSelect+" WHERE "+where+fmt.Sprintf(" ORDER BY b.slaughter_date %s, b.number %s LIMIT $%d OFFSET $%d", dir, dir, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Batch
	for rows.Next() {
		b, err := scanBatch(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *b)
	}
	return out, total, rows.Err()
}

// BatchSummary adalah angka strip AFMS-401 (selalu keadaan farm saat ini).
type BatchSummary struct{ Active, ScheduledToday, SlaughteredThisMonth int }

func (s *Store) BatchSummary(ctx context.Context, farmID string, today time.Time) (BatchSummary, error) {
	var sm BatchSummary
	q := s.d.Q(ctx)
	if err := q.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE slaughter_date = $2)
		FROM slaughter_batches WHERE farm_id = $1 AND status IN ('scheduled', 'slaughtering', 'carcass_recorded')`, farmID, today).
		Scan(&sm.Active, &sm.ScheduledToday); err != nil {
		return sm, err
	}
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	err := q.QueryRow(ctx, `SELECT count(*) FROM slaughter_batch_items i JOIN slaughter_batches b ON b.id = i.batch_id
		WHERE b.farm_id = $1 AND i.status = 'slaughtered' AND b.slaughter_date >= $2 AND b.slaughter_date < $3`,
		farmID, first, first.AddDate(0, 1, 0)).Scan(&sm.SlaughteredThisMonth)
	return sm, err
}

// GetBatch memuat batch + butir. lock = SELECT … FOR UPDATE pada baris batch. nil, nil bila tidak ada di farm.
func (s *Store) GetBatch(ctx context.Context, farmID, batchID string, lock bool) (*Batch, error) {
	if !id.Valid(batchID) {
		return nil, nil
	}
	q := s.d.Q(ctx)
	sql := batchSelect + ` WHERE b.farm_id = $1 AND b.id = $2`
	if lock {
		sql += ` FOR UPDATE OF b`
	}
	b, err := scanBatch(q.QueryRow(ctx, sql, farmID, batchID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	b.Items, err = s.batchItems(ctx, batchID)
	return b, err
}

func (s *Store) batchItems(ctx context.Context, batchID string) ([]Item, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `
		SELECT i.id, i.livestock_id, i.eartag, i.status, i.pen_name, i.block_name, i.last_weight_g, i.live_weight_g,
		       i.carcass_weight_g, i.carcass_id, c.number, i.version
		FROM slaughter_batch_items i LEFT JOIN carcasses c ON c.id = i.carcass_id
		WHERE i.batch_id = $1 ORDER BY (i.status = 'slaughtered'), i.eartag`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
	}
	return out, rows.Err()
}

func scanItem(r rowScanner) (*Item, error) {
	var (
		it       Item
		cid, num *string
	)
	if err := r.Scan(&it.ID, &it.LivestockID, &it.Eartag, &it.Status, &it.PenName, &it.BlockName, &it.LastWeightG,
		&it.LiveWeightG, &it.CarcassWeightG, &cid, &num, &it.Version); err != nil {
		return nil, err
	}
	if cid != nil {
		it.Carcass = &NumRef{ID: *cid, Number: deref(num)}
	}
	return &it, nil
}

// GetItem memuat satu butir milik batch (dikunci FOR UPDATE bila lock). nil, nil bila bukan milik batch.
func (s *Store) GetItem(ctx context.Context, batchID, itemID string, lock bool) (*Item, error) {
	if !id.Valid(itemID) {
		return nil, nil
	}
	sql := `SELECT i.id, i.livestock_id, i.eartag, i.status, i.pen_name, i.block_name, i.last_weight_g, i.live_weight_g,
		       i.carcass_weight_g, i.carcass_id, c.number, i.version
		FROM slaughter_batch_items i LEFT JOIN carcasses c ON c.id = i.carcass_id
		WHERE i.batch_id = $1 AND i.id = $2`
	if lock {
		sql += ` FOR UPDATE OF i`
	}
	it, err := scanItem(s.d.Q(ctx).QueryRow(ctx, sql, batchID, itemID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return it, nil
}

// NextItemID = butir scheduled berikutnya menurut urutan daftar (eartag); "" bila tidak ada.
func (s *Store) NextItemID(ctx context.Context, batchID string) (string, error) {
	var nid string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id FROM slaughter_batch_items WHERE batch_id = $1 AND status = 'scheduled' ORDER BY eartag LIMIT 1`, batchID).Scan(&nid)
	if err != nil {
		if db.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return nid, nil
}

// LockedLivestock mengembalikan ID ternak yang terkunci di batch potong aktif (opsional: kecuali batch tertentu).
func (s *Store) LockedLivestock(ctx context.Context, farmID string, only []string) (map[string]string, error) {
	// hasil: livestock_id → nomor batch aktif yang mengunci
	var (
		rows pgx.Rows
		err  error
	)
	q := s.d.Q(ctx)
	if only == nil {
		rows, err = q.Query(ctx, `SELECT i.livestock_id::text, b.number FROM slaughter_batch_items i JOIN slaughter_batches b ON b.id = i.batch_id
			WHERE i.farm_id = $1 AND i.active`, farmID)
	} else {
		rows, err = q.Query(ctx, `SELECT i.livestock_id::text, b.number FROM slaughter_batch_items i JOIN slaughter_batches b ON b.id = i.batch_id
			WHERE i.farm_id = $1 AND i.active AND i.livestock_id::text = ANY($2)`, farmID, only)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var lid, num string
		if err := rows.Scan(&lid, &num); err != nil {
			return nil, err
		}
		out[lid] = num
	}
	return out, rows.Err()
}

// InsertBatch membuat batch scheduled beserta butirnya; nomor dari docseq.
func (s *Store) InsertBatch(ctx context.Context, b *Batch, items []Item) error {
	q := s.d.Q(ctx)
	num, err := docseq.Next(ctx, q, b.FarmID, "POTONG", b.SlaughterDate)
	if err != nil {
		return err
	}
	b.Number = num
	if _, err := q.Exec(ctx, `INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, note, created_by, created_at, version)
		VALUES ($1, $2, $3, 'scheduled', $4, $5, $6, $7, $8, 1)`,
		b.ID, b.FarmID, num, b.SlaughterDate, b.Reason, nilStr(b.Note), b.CreatedBy.ID, b.CreatedAt); err != nil {
		return err
	}
	for _, it := range items {
		if _, err := q.Exec(ctx, `INSERT INTO slaughter_batch_items (id, farm_id, batch_id, livestock_id, eartag, pen_name, block_name, last_weight_g)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			it.ID, b.FarmID, b.ID, it.LivestockID, it.Eartag, it.PenName, it.BlockName, it.LastWeightG); err != nil {
			return err
		}
	}
	return nil
}

// RecordItem menyimpan bobot butir (Isi) dan membuat karkas; mengembalikan karkas.
func (s *Store) InsertCarcass(ctx context.Context, farmID string, b *Batch, it *Item, liveG, carcassG int64) (NumRef, error) {
	q := s.d.Q(ctx)
	num, err := docseq.Next(ctx, q, farmID, "KARKAS", b.SlaughterDate)
	if err != nil {
		return NumRef{}, err
	}
	cid := id.New()
	if _, err := q.Exec(ctx, `INSERT INTO carcasses (id, farm_id, number, status, slaughter_batch_id, slaughter_item_id, livestock_id, eartag,
			slaughter_date, live_weight_g, carcass_weight_g) VALUES ($1, $2, $3, 'fresh', $4, $5, $6, $7, $8, $9, $10)`,
		cid, farmID, num, b.ID, it.ID, it.LivestockID, it.Eartag, b.SlaughterDate, liveG, carcassG); err != nil {
		return NumRef{}, err
	}
	return NumRef{ID: cid, Number: num}, nil
}

func (s *Store) MarkItemSlaughtered(ctx context.Context, itemID, carcassID string, liveG, carcassG int64) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE slaughter_batch_items SET status = 'slaughtered', live_weight_g = $2, carcass_weight_g = $3,
		carcass_id = $4, version = version + 1 WHERE id = $1`, itemID, liveG, carcassG, carcassID)
	return err
}

func (s *Store) UpdateItemWeights(ctx context.Context, itemID string, liveG, carcassG int64) error {
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE slaughter_batch_items SET live_weight_g = $2, carcass_weight_g = $3, version = version + 1 WHERE id = $1`, itemID, liveG, carcassG); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `UPDATE carcasses SET live_weight_g = $2, carcass_weight_g = $3, updated_at = now() WHERE slaughter_item_id = $1`, itemID, liveG, carcassG)
	return err
}

// CarcassStatusOfItem mengembalikan status karkas butir ("" bila belum ada), dikunci FOR UPDATE.
func (s *Store) CarcassStatusOfItem(ctx context.Context, itemID string) (string, error) {
	var st string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT status FROM carcasses WHERE slaughter_item_id = $1 FOR UPDATE`, itemID).Scan(&st)
	if err != nil {
		if db.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return st, nil
}

// SetBatchStatus memperbarui status batch (+ versi).
func (s *Store) SetBatchStatus(ctx context.Context, batchID, status string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE slaughter_batches SET status = $2, version = version + 1, updated_at = now() WHERE id = $1`, batchID, status)
	return err
}

// ReleasePendingItems menghapus butir scheduled dari batch (ternak kembali tersedia).
func (s *Store) ReleasePendingItems(ctx context.Context, batchID string) (int64, error) {
	tag, err := s.d.Q(ctx).Exec(ctx, `DELETE FROM slaughter_batch_items WHERE batch_id = $1 AND status = 'scheduled'`, batchID)
	return tag.RowsAffected(), err
}

// DeactivateItems melepas kunci ternak batch (batch selesai/dibatalkan).
func (s *Store) DeactivateItems(ctx context.Context, batchID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE slaughter_batch_items SET active = false WHERE batch_id = $1`, batchID)
	return err
}

// CompleteBatch menetapkan batch selesai.
func (s *Store) CompleteBatch(ctx context.Context, b *Batch, at time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE slaughter_batches SET status = 'completed', completed_at = $2, completion_note = $3,
		service_fee_per_head_amount = $4, service_fee_total_amount = $5, expense_id = $6, expense_number = $7,
		version = version + 1, updated_at = now() WHERE id = $1`,
		b.ID, at, nilStr(b.CompletionNote), b.FeePerHead, b.FeeTotal, costID(b.Cost), costNum(b.Cost))
	return err
}

func costID(c *NumRef) any {
	if c == nil {
		return nil
	}
	return c.ID
}

func costNum(c *NumRef) any {
	if c == nil {
		return nil
	}
	return c.Number
}

func (s *Store) CancelBatch(ctx context.Context, batchID, reason string, at time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE slaughter_batches SET status = 'cancelled', cancelled_at = $2, cancel_reason = $3,
		version = version + 1, updated_at = now() WHERE id = $1`, batchID, at, nilStr(reason))
	return err
}
