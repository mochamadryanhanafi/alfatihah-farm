package ternak

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
)

// Store adalah akses SQL ke tabel milik modul Ternak. Selalu memakai d.Q(ctx): di dalam transaksi permintaan
// ia menjadi transaksi itu. Semua query berlingkup farm_id.
type Store struct{ d *db.DB }

// NewStore membuat Store.
func NewStore(d *db.DB) *Store { return &Store{d: d} }

type scanner interface{ Scan(...any) error }

// refDest memberi tujuan Scan untuk kolom kartu ternak (refCols).
func refDest(l *LRef) []any {
	return []any{&l.Eartag, &l.Sex, &l.Breed, &l.Status, &l.Loc.PenID, &l.Loc.BlockID}
}

// refCols = kolom kartu ternak dari alias ternak l dan ras b.
const refCols = `l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, '')`

// --- ternak ------------------------------------------------------------------------------

const livestockSelect = `
	SELECT l.id::text, l.eartag, l.sex, coalesce(b.name, ''), l.status, l.pen_id::text, coalesce(l.block_id::text, ''),
	       l.farm_id::text, l.condition, l.is_quarantined, l.last_weight_g, l.last_weighed_on, coalesce(l.breed_id::text, ''), l.birth_date,
	       coalesce(l.eartag_color, ''), l.origin, coalesce(l.supplier_id::text, ''), coalesce(l.partner_id::text, ''),
	       coalesce(l.dam_id::text, ''), coalesce(dam.eartag, ''), coalesce(l.photo_upload_id::text, ''), l.entry_date,
	       l.initial_weight_g, l.located_since, coalesce(l.active_quarantine_id::text, ''), l.purchase_price_amount,
	       coalesce(l.notes, ''), l.version,
	       coalesce(x.id::text, ''), coalesce(x.category, ''), x.date, x.exit_weight_g, coalesce(x.cause, '')
	FROM livestock l
	LEFT JOIN breeds b ON b.id = l.breed_id
	LEFT JOIN livestock dam ON dam.id = l.dam_id
	LEFT JOIN livestock_exits x ON x.livestock_id = l.id`

func scanLivestock(r scanner) (*Livestock, error) {
	var l Livestock
	err := r.Scan(&l.ID, &l.Eartag, &l.Sex, &l.Breed, &l.Status, &l.Loc.PenID, &l.Loc.BlockID,
		&l.FarmID, &l.Condition, &l.IsQuarantined, &l.LastWeightG, &l.LastWeighedOn, &l.BreedID, &l.BirthDate,
		&l.EartagColor, &l.Origin, &l.SupplierID, &l.PartnerID,
		&l.DamID, &l.DamEartag, &l.PhotoUploadID, &l.EntryDate,
		&l.InitialWeightG, &l.LocatedSince, &l.ActiveQuarantineID, &l.PurchasePrice,
		&l.Notes, &l.Version,
		&l.ExitID, &l.ExitCategory, &l.ExitDate, &l.ExitWeightG, &l.ExitCause)
	return &l, err
}

// getLivestock mengambil satu ternak farm; nil, nil bila tidak ada. lock = FOR UPDATE pada baris ternak.
func (s *Store) getLivestock(ctx context.Context, farmID, id string, lock bool) (*Livestock, error) {
	q := livestockSelect + ` WHERE l.farm_id = $1 AND l.id = $2`
	if lock {
		q += ` FOR UPDATE OF l`
	}
	l, err := scanLivestock(s.d.Q(ctx).QueryRow(ctx, q, farmID, id))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return l, err
}

func (s *Store) getLivestockByEartag(ctx context.Context, farmID, eartag string, lock bool) (*Livestock, error) {
	q := livestockSelect + ` WHERE l.farm_id = $1 AND l.eartag = $2`
	if lock {
		q += ` FOR UPDATE OF l`
	}
	l, err := scanLivestock(s.d.Q(ctx).QueryRow(ctx, q, farmID, eartag))
	if db.IsNoRows(err) {
		return nil, nil
	}
	return l, err
}

// livestockByEartags memuat banyak ternak sekaligus; dikunci urut id agar aman dari deadlock.
func (s *Store) livestockByEartags(ctx context.Context, farmID string, tags []string) (map[string]*Livestock, error) {
	rows, err := s.d.Q(ctx).Query(ctx, livestockSelect+` WHERE l.farm_id = $1 AND l.eartag = ANY($2) ORDER BY l.id FOR UPDATE OF l`, farmID, tags)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*Livestock{}
	for rows.Next() {
		l, err := scanLivestock(rows)
		if err != nil {
			return nil, err
		}
		out[l.Eartag] = l
	}
	return out, rows.Err()
}

func (s *Store) eartagTaken(ctx context.Context, farmID, eartag, exceptID string) (bool, error) {
	var n int
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND eartag = $2 AND ($3 = '' OR id::text <> $3)`, farmID, eartag, exceptID).Scan(&n)
	return n > 0, err
}

// LivestockFilter adalah saringan daftar Master Data.
type LivestockFilter struct {
	Status        []string
	Q             string
	PenID         string
	BlockID       string
	Sex           string
	BreedID       string
	SupplierID    string
	Conditions    []string
	IsQuarantined *bool
	Sort          string
}

func (s *Store) listLivestock(ctx context.Context, farmID string, f LivestockFilter, p pageParams) ([]Livestock, int, error) {
	b := &qb{}
	b.add(`l.farm_id = $#`, farmID)
	if len(f.Status) > 0 {
		b.add(`l.status = ANY($#)`, f.Status)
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
	if f.Sex != "" {
		b.add(`l.sex = $#`, f.Sex)
	}
	if f.BreedID != "" {
		b.add(`l.breed_id = $#`, f.BreedID)
	}
	if f.SupplierID != "" {
		b.add(`l.supplier_id = $#`, f.SupplierID)
	}
	if len(f.Conditions) > 0 {
		b.add(`l.condition = ANY($#)`, f.Conditions)
	}
	if f.IsQuarantined != nil {
		b.add(`l.is_quarantined = $#`, *f.IsQuarantined)
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := `l.eartag, l.id`
	switch f.Sort {
	case "-last_weight_g":
		order = `l.last_weight_g DESC NULLS LAST, l.eartag, l.id`
	case "-entry_date":
		order = `l.entry_date DESC, l.eartag, l.id`
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, livestockSelect+b.where()+` ORDER BY `+order+` LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Livestock
	for rows.Next() {
		l, err := scanLivestock(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *l)
	}
	return out, total, rows.Err()
}

// LivestockSummary adalah strip Master Data (populasi aktif farm).
type LivestockSummary struct {
	SickCount, QuarantinedCount int
	TotalWeightG                int64
}

func (s *Store) livestockSummary(ctx context.Context, farmID string) (LivestockSummary, error) {
	var sm LivestockSummary
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FILTER (WHERE condition = 'sick'), count(*) FILTER (WHERE is_quarantined),
			coalesce(sum(last_weight_g), 0) FROM livestock WHERE farm_id = $1 AND status = 'active'`, farmID).
		Scan(&sm.SickCount, &sm.QuarantinedCount, &sm.TotalWeightG)
	return sm, err
}

// insertLivestock menyimpan ternak baru (version 1).
func (s *Store) insertLivestock(ctx context.Context, l *Livestock, createdBy string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO livestock (id, farm_id, eartag, sex, breed_id, status, condition, birth_date, eartag_color, origin,
			supplier_id, partner_id, dam_id, photo_upload_id, entry_date, initial_weight_g, last_weight_g, last_weighed_on,
			pen_id, block_id, located_since, is_quarantined, purchase_price_amount, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, 'active', $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $15, $14, $16, $17, $14, $18, $19, $20, $21)`,
		l.ID, l.FarmID, l.Eartag, l.Sex, nilIfEmpty(l.BreedID), l.Condition, l.BirthDate, nilIfEmpty(l.EartagColor), l.Origin,
		nilIfEmpty(l.SupplierID), nilIfEmpty(l.PartnerID), nilIfEmpty(l.DamID), nilIfEmpty(l.PhotoUploadID), l.EntryDate, l.InitialWeightG,
		l.Loc.PenID, nilIfEmpty(l.Loc.BlockID), l.IsQuarantined, l.PurchasePrice, nilIfEmpty(l.Notes), nilIfEmpty(createdBy))
	return err
}

// updateLivestock menyimpan field yang bisa di-PATCH bila version cocok (version naik). ok=false → versi basi.
func (s *Store) updateLivestock(ctx context.Context, l *Livestock, expect int) (bool, error) {
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock SET eartag = $3, sex = $4, breed_id = $5, birth_date = $6, eartag_color = $7, origin = $8,
			supplier_id = $9, partner_id = $10, dam_id = $11, photo_upload_id = $12, entry_date = $13, purchase_price_amount = $14, notes = $15,
			version = version + 1, updated_at = now()
		WHERE farm_id = $1 AND id = $2 AND version = $16`,
		l.FarmID, l.ID, l.Eartag, l.Sex, nilIfEmpty(l.BreedID), l.BirthDate, nilIfEmpty(l.EartagColor), l.Origin,
		nilIfEmpty(l.SupplierID), nilIfEmpty(l.PartnerID), nilIfEmpty(l.DamID), nilIfEmpty(l.PhotoUploadID), l.EntryDate, l.PurchasePrice,
		nilIfEmpty(l.Notes), expect)
	return tag.RowsAffected() == 1, err
}

// setStatus mengubah status ternak (keluar/mati); ternak keluar tidak lagi dikarantina.
func (s *Store) setStatus(ctx context.Context, id, status string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock SET status = $2, is_quarantined = false, active_quarantine_id = NULL, updated_at = now() WHERE id = $1`, id, status)
	return err
}

func (s *Store) setCondition(ctx context.Context, id, condition string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock SET condition = $2, updated_at = now() WHERE id = $1`, id, condition)
	return err
}

// setLocation memindahkan ternak (lokasi sekarang + "sejak").
func (s *Store) setLocation(ctx context.Context, id string, to Place, since time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock SET pen_id = $2, block_id = $3, located_since = $4, updated_at = now() WHERE id = $1`,
		id, to.PenID, nilIfEmpty(to.BlockID), since)
	return err
}

func (s *Store) setQuarantineFlag(ctx context.Context, id, quarantineID string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE livestock SET is_quarantined = $2, active_quarantine_id = $3, updated_at = now() WHERE id = $1`,
		id, quarantineID != "", nilIfEmpty(quarantineID))
	return err
}

// refreshWeights menghitung ulang bobot terakhir, tanggal timbang terakhir, dan bobot awal dari catatan berlaku.
func (s *Store) refreshWeights(ctx context.Context, livestockID string) error {
	q := s.d.Q(ctx)
	var lastW int64
	var lastD time.Time
	err := q.QueryRow(ctx, `SELECT weight_g, date FROM weighings WHERE livestock_id = $1 AND correction_state <> 'superseded'
		ORDER BY date DESC, seq_at DESC, created_at DESC LIMIT 1`, livestockID).Scan(&lastW, &lastD)
	if err != nil {
		return err
	}
	var initW int64
	if err := q.QueryRow(ctx, `SELECT weight_g FROM weighings WHERE livestock_id = $1 AND type = 'initial' AND correction_state <> 'superseded'`, livestockID).Scan(&initW); err != nil {
		return err
	}
	_, err = q.Exec(ctx, `UPDATE livestock SET last_weight_g = $2, last_weighed_on = $3, initial_weight_g = $4, updated_at = now() WHERE id = $1`, livestockID, lastW, lastD, initW)
	return err
}

// firstRoutineDate = tanggal timbang rutin berlaku paling awal (batas ubah tanggal masuk).
func (s *Store) firstRoutineDate(ctx context.Context, livestockID string) (*time.Time, error) {
	var t *time.Time
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT min(date) FROM weighings WHERE livestock_id = $1 AND type = 'routine' AND correction_state <> 'superseded'`, livestockID).Scan(&t)
	return t, err
}

func (s *Store) setInitialWeighingDate(ctx context.Context, livestockID string, d time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE weighings SET date = $2 WHERE livestock_id = $1 AND type = 'initial' AND correction_state <> 'superseded'`, livestockID, d)
	return err
}

func (s *Store) intakeIDOf(ctx context.Context, livestockID string) (string, error) {
	var id string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id::text FROM livestock_intakes WHERE livestock_id = $1`, livestockID).Scan(&id)
	if db.IsNoRows(err) {
		return "", nil
	}
	return id, err
}

// --- ras, lookup, unggahan ----------------------------------------------------------------------

type breed struct{ ID, Name string }

func (s *Store) getBreed(ctx context.Context, farmID, id string) (*breed, error) {
	var b breed
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id::text, name FROM breeds WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, id).Scan(&b.ID, &b.Name)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &b, err
}

// lookupSimple melayani lookup bertabel (id, name) dengan q awalan/isi, urut nama. table/extra dari kode, bukan input.
func (s *Store) lookupSimple(ctx context.Context, table, farmID, q string, p pageParams) ([]LookupItem, int, error) {
	b := &qb{}
	b.add(`farm_id = $#`, farmID)
	b.add(`is_active`) // semua tabel lookup kini punya is_active (0820, 0910): master nonaktif hilang dari pilihan
	if q != "" {
		b.add(`name ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(q))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM `+table+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := `name, id`
	if table == "treatment_types" {
		order = `sort_order, name, id`
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT id::text, name FROM `+table+b.where()+` ORDER BY `+order+` LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []LookupItem
	for rows.Next() {
		var it LookupItem
		if err := rows.Scan(&it.ID, &it.Label); err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	return out, total, rows.Err()
}

// LivestockLookupFilter adalah saringan lookup ternak (P-02).
type LivestockLookupFilter struct {
	Status        string
	Sex           string
	PenID         string
	ExcludeID     string
	IsQuarantined *bool
	Q             string
}

func (s *Store) lookupLivestock(ctx context.Context, farmID string, f LivestockLookupFilter, p pageParams) ([]Livestock, int, error) {
	b := &qb{}
	b.add(`l.farm_id = $#`, farmID)
	b.add(`l.status = $#`, f.Status)
	if f.Sex != "" {
		b.add(`l.sex = $#`, f.Sex)
	}
	if f.PenID != "" {
		b.add(`l.pen_id = $#`, f.PenID)
	}
	if f.ExcludeID != "" {
		b.add(`l.id <> $#`, f.ExcludeID)
	}
	if f.IsQuarantined != nil {
		b.add(`l.is_quarantined = $#`, *f.IsQuarantined)
	}
	if f.Q != "" {
		b.add(`l.eartag ILIKE '%' || $# || '%' ESCAPE '\'`, likeEscape(f.Q))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l`+b.where(), b.args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	lim, off := b.next(p.Limit), b.next(p.Offset)
	rows, err := s.d.Q(ctx).Query(ctx, livestockSelect+b.where()+` ORDER BY l.eartag, l.id LIMIT `+lim+` OFFSET `+off, b.args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Livestock
	for rows.Next() {
		l, err := scanLivestock(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *l)
	}
	return out, total, rows.Err()
}

func (s *Store) ensureComplaint(ctx context.Context, farmID, name string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO health_complaints (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, newID(), farmID, name)
	return err
}

func (s *Store) getTreatmentType(ctx context.Context, farmID, id string) (*Ref, error) {
	var r Ref
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id::text, name FROM treatment_types WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, id).Scan(&r.ID, &r.Name)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &r, err
}

// uploadInfo membaca unggahan milik farm yang belum dipakai/dipakai (gambar). nil bila tidak ada.
type uploadInfo struct {
	ContentType string
	Size        int64
	StorageKey  string
}

func (s *Store) getUpload(ctx context.Context, farmID, id string) (*uploadInfo, error) {
	var u uploadInfo
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT content_type, size, storage_key FROM uploads WHERE farm_id = $1 AND id = $2`, farmID, id).Scan(&u.ContentType, &u.Size, &u.StorageKey)
	if db.IsNoRows(err) {
		return nil, nil
	}
	return &u, err
}

func (s *Store) attachUpload(ctx context.Context, id string) error {
	_, err := s.d.Q(ctx).Exec(ctx, `UPDATE uploads SET attached_at = coalesce(attached_at, now()) WHERE id = $1`, id)
	return err
}

func (s *Store) uploadKey(ctx context.Context, id string) (string, error) {
	var k string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT storage_key FROM uploads WHERE id = $1`, id).Scan(&k)
	if db.IsNoRows(err) {
		return "", nil
	}
	return k, err
}

// --- tab ternak ---------------------------------------------------------------------------------

func (s *Store) listMovements(ctx context.Context, farmID, livestockID string, p pageParams) ([]Movement, int, error) {
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock_movements WHERE farm_id = $1 AND livestock_id = $2`, farmID, livestockID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT id::text, type, date, coalesce(from_pen_id::text, ''), coalesce(from_block_id::text, ''),
			to_pen_id::text, coalesce(to_block_id::text, ''), coalesce(transfer_id::text, ''), coalesce(transfer_number, '')
		FROM livestock_movements WHERE farm_id = $1 AND livestock_id = $2 ORDER BY date DESC, created_at DESC, id DESC LIMIT $3 OFFSET $4`,
		farmID, livestockID, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Movement
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.Type, &m.Date, &m.From.PenID, &m.From.BlockID, &m.To.PenID, &m.To.BlockID, &m.TransferID, &m.TransferNumber); err != nil {
			return nil, 0, err
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

func (s *Store) addMovement(ctx context.Context, farmID, livestockID, typ string, date time.Time, from, to Place, transfer Ref) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO livestock_movements (id, farm_id, livestock_id, type, date, from_pen_id, from_block_id, to_pen_id, to_block_id, transfer_id, transfer_number)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		newID(), farmID, livestockID, typ, date, nilIfEmpty(from.PenID), nilIfEmpty(from.BlockID), to.PenID, nilIfEmpty(to.BlockID),
		nilIfEmpty(transfer.ID), nilIfEmpty(transfer.Name))
	return err
}

func (s *Store) listDocuments(ctx context.Context, farmID, livestockID string, p pageParams) ([]Document, int, error) {
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock_documents WHERE farm_id = $1 AND livestock_id = $2`, farmID, livestockID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT d.id::text, d.name, d.content_type, d.size, d.storage_key, d.uploaded_at, coalesce(d.uploaded_by::text, ''), coalesce(u.name, '')
		FROM livestock_documents d LEFT JOIN users u ON u.id = d.uploaded_by
		WHERE d.farm_id = $1 AND d.livestock_id = $2 ORDER BY d.uploaded_at DESC, d.id DESC LIMIT $3 OFFSET $4`, farmID, livestockID, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Document
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.Name, &d.ContentType, &d.Size, &d.StorageKey, &d.UploadedAt, &d.UploadedBy.ID, &d.UploadedBy.Name); err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

// --- util SQL ---------------------------------------------------------------------------------------

// placeKeysOf mengumpulkan kunci posisi unik dari banyak Place.
func placeKeysOf(ps []*Place) []PlaceKey {
	seen := map[PlaceKey]bool{}
	var out []PlaceKey
	for _, p := range ps {
		if p == nil || p.PenID == "" {
			continue
		}
		k := PlaceKey{PenID: p.PenID, BlockID: p.BlockID}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

var _ = fmt.Sprintf
var _ = strings.TrimSpace
