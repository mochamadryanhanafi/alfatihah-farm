package kandang

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Deps adalah ketergantungan Service.
type Deps struct {
	DB         *db.DB
	Livestock  Livestock
	Variance   Variance
	Placements Placements
	Now        func() time.Time // nil = time.Now
}

// Service memuat seluruh aturan modul. SQL ada di berkas per sub-domain (pen.go, stock.go, …), memakai
// d.Q(ctx) sehingga ikut transaksi permintaan; handler tidak berisi aturan bisnis.
type Service struct {
	d   *db.DB
	ls  Livestock
	vr  Variance
	pl  Placements
	now func() time.Time
}

// NewService merakit Service.
func NewService(deps Deps) *Service {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return &Service{d: deps.DB, ls: deps.Livestock, vr: deps.Variance, pl: deps.Placements, now: now}
}

func (s *Service) q(ctx context.Context) db.Querier { return s.d.Q(ctx) }

// today adalah tanggal kalender farm (Asia/Jakarta) saat ini.
func (s *Service) today() time.Time { return dateOnly(s.now().In(httpx.Jakarta)) }

func internal(err error) error { return apperr.Internal(err) }

// notFoundIf404 mengubah id yang bukan UUID menjadi 404 (bukan galat SQL).
func validID(x string) bool { return id.Valid(x) }

// refNotFound membuat 422 reference_not_found dengan satu galat field.
func refNotFound(message, field, fieldMsg string) *apperr.Error {
	if message == "" {
		message = "Ada isian yang belum benar."
	}
	return apperr.Unprocessable(apperr.CodeReferenceNotFound, message,
		apperr.Field{Field: field, Code: apperr.FieldNotFound, Message: fieldMsg})
}

// fieldErr membuat 422 dengan kode bisnis tertentu dan satu galat field.
func fieldErr(code apperr.Code, message, field, fieldCode, fieldMsg string) *apperr.Error {
	return apperr.Unprocessable(code, message, apperr.Field{Field: field, Code: fieldCode, Message: fieldMsg})
}

// checkPeriod menolak tanggal di periode akuntansi tertutup (422 period_closed), pesan baku seperti modul Biaya.
func (s *Service) checkPeriod(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.q(ctx), farmID, date)
	if err != nil {
		return internal(err)
	}
	if !closed {
		return nil
	}
	msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulan[date.Month()-1], date.Year())
	return fieldErr(apperr.CodePeriodClosed, msg, field, apperr.FieldNotAllowed, "Harus berada di periode yang masih terbuka.")
}

// periodOpen melaporkan apakah tanggal berada di periode terbuka (untuk allowed_actions; tanpa galat bila gagal baca).
func (s *Service) periodOpen(ctx context.Context, farmID string, date time.Time) bool {
	closed, err := period.IsClosed(ctx, s.q(ctx), farmID, date)
	return err == nil && !closed
}

// --- rujukan dasar -----------------------------------------------------------------

// activeUser mengembalikan anggota farm aktif; nil bila bukan anggota/nonaktif.
func (s *Service) activeUser(ctx context.Context, farmID, userID string) (*UserRef, error) {
	if !validID(userID) {
		return nil, nil
	}
	var u UserRef
	err := s.q(ctx).QueryRow(ctx, `SELECT u.id, u.display_name FROM users u
		JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
		WHERE u.id = $2 AND u.is_active`, farmID, userID).Scan(&u.ID, &u.Name)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, internal(err)
	}
	return &u, nil
}

// penRef mengembalikan kandang aktif milik farm; nil bila tidak ada.
func (s *Service) penRef(ctx context.Context, farmID, penID string) (*PenRef, error) {
	if !validID(penID) {
		return nil, nil
	}
	var p PenRef
	err := s.q(ctx).QueryRow(ctx, `SELECT id, name, code FROM pens WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, penID).
		Scan(&p.ID, &p.Name, &p.Code)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, internal(err)
	}
	return &p, nil
}

// blockRow adalah baris blok master.
type blockRow struct {
	ID, Name, Code string // blok
	Pen            PenRef
	IsQuarantine   bool
	Capacity       int
}

// blockByID membaca blok aktif milik farm; lock=true memakai FOR UPDATE (serialisasi cek kapasitas).
func (s *Service) blockByID(ctx context.Context, farmID, blockID string, lock bool) (*blockRow, error) {
	if !validID(blockID) {
		return nil, nil
	}
	sql := `SELECT b.id, b.name, b.code, p.id, p.name, p.code, b.is_quarantine, b.capacity
		FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE b.farm_id = $1 AND b.id = $2 AND b.is_active`
	if lock {
		sql += ` FOR UPDATE OF b`
	}
	var b blockRow
	err := s.q(ctx).QueryRow(ctx, sql, farmID, blockID).
		Scan(&b.ID, &b.Name, &b.Code, &b.Pen.ID, &b.Pen.Name, &b.Pen.Code, &b.IsQuarantine, &b.Capacity)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, internal(err)
	}
	return &b, nil
}

// blockRefs memuat nama/kode blok untuk daftar id (nil/"" diabaikan).
func (s *Service) blockRefs(ctx context.Context, farmID string, ids ...string) (map[string]BlockRef, error) {
	out := map[string]BlockRef{}
	var want []string
	for _, i := range ids {
		if i != "" {
			want = append(want, i)
		}
	}
	if len(want) == 0 {
		return out, nil
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT id, name, code FROM blocks WHERE farm_id = $1 AND id = ANY($2)`, farmID, want)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var b BlockRef
		if err := rows.Scan(&b.ID, &b.Name, &b.Code); err != nil {
			return nil, internal(err)
		}
		out[b.ID] = b
	}
	return out, internal0(rows.Err())
}

// penRefs memuat nama/kode kandang (termasuk nonaktif) untuk daftar id.
func (s *Service) penRefs(ctx context.Context, farmID string, ids ...string) (map[string]PenRef, error) {
	out := map[string]PenRef{}
	var want []string
	for _, i := range ids {
		if i != "" {
			want = append(want, i)
		}
	}
	if len(want) == 0 {
		return out, nil
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT id, name, code FROM pens WHERE farm_id = $1 AND id = ANY($2)`, farmID, want)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p PenRef
		if err := rows.Scan(&p.ID, &p.Name, &p.Code); err != nil {
			return nil, internal(err)
		}
		out[p.ID] = p
	}
	return out, internal0(rows.Err())
}

// userNames memuat nama tampilan pengguna.
func (s *Service) userNames(ctx context.Context, ids ...string) (map[string]string, error) {
	out := map[string]string{}
	var want []string
	for _, i := range ids {
		if i != "" {
			want = append(want, i)
		}
	}
	if len(want) == 0 {
		return out, nil
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT id, display_name FROM users WHERE id = ANY($1)`, want)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var i, n string
		if err := rows.Scan(&i, &n); err != nil {
			return nil, internal(err)
		}
		out[i] = n
	}
	return out, internal0(rows.Err())
}

// internal0 membungkus err non-nil menjadi 500; nil tetap nil.
func internal0(err error) error {
	if err == nil {
		return nil
	}
	return internal(err)
}

// --- paging offset ------------------------------------------------------------------

// OffsetCursor adalah kursor opak daftar: posisi awal halaman berikutnya (urutan daftar stabil).
type OffsetCursor struct {
	Offset int `json:"o"`
}

// Paged membungkus satu halaman: total seluruh butir dan penanda halaman berikutnya.
type Paged struct {
	Total      int
	NextOffset int // 0 = tidak ada halaman berikutnya
}

func decodeOffset(cursor string) (int, error) {
	var c OffsetCursor
	if err := httpx.DecodeCursor(cursor, &c); err != nil {
		return 0, err
	}
	if c.Offset < 0 {
		return 0, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return c.Offset, nil
}

// pageInfo menyusun httpx.Page dari offset/limit/jumlah butir yang kembali (n ≤ limit) dan penanda lebih.
func pageInfo(total, offset, limit int, hasMore bool) httpx.Page {
	p := httpx.Page{Total: total, HasMore: hasMore}
	if hasMore {
		next := httpx.EncodeCursor(OffsetCursor{Offset: offset + limit})
		p.NextCursor = &next
	}
	return p
}

// like membuat pola ILIKE aman.
func like(q string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%"
}

// ListParams adalah parameter daftar yang sudah dibaca handler.
type ListParams struct {
	Q            string
	Limit        int
	Offset       int
	Sort         string
	From, To     time.Time
	Status       []string
	PenID        string
	BlockID      string
	ItemID       string
	SupplierID   string
	CategoryID   string
	Type         []string
	TimeSlot     []string
	ShiftID      string
	HasDiff      bool
	BelowMin     bool
	IsEmpty      *bool
	Code         string
	IsFeed       *bool
	Kind         string
	WithOccupy   bool
	ExcludeBlock string
}

type httpPage = httpx.Page

// slicePage memotong daftar yang sudah di memori sesuai offset/limit.
func slicePage[T any](items []T, lp ListParams) (httpx.Page, []T) {
	total := len(items)
	off := lp.Offset
	if off > total {
		off = total
	}
	limit := lp.Limit
	if limit <= 0 {
		limit = 20
	}
	end := off + limit
	has := end < total
	if end > total {
		end = total
	}
	return pageInfo(total, off, limit, has), items[off:end]
}

func parseDate(s string) (time.Time, error) { return httpx.ParseDate(s) }

func jakarta() *time.Location { return httpx.Jakarta }
