package impor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/masterdata"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Deps adalah ketergantungan Service.
type Deps struct {
	DB      *db.DB
	Ternak  *ternak.Service
	Master  *masterdata.Service
	Kandang *kandang.Service
	Files   Files
	Now     func() time.Time // nil = time.Now
}

// Service memuat seluruh aturan impor & aksi massal.
type Service struct {
	d       *db.DB
	ternak  *ternak.Service
	master  *masterdata.Service
	kandang *kandang.Service
	files   Files
	clock   func() time.Time
}

// NewService merakit Service.
func NewService(deps Deps) *Service {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return &Service{d: deps.DB, ternak: deps.Ternak, master: deps.Master, kandang: deps.Kandang, files: deps.Files, clock: now}
}

func (s *Service) now() time.Time { return s.clock().In(httpx.Jakarta) }

func httpDate(t time.Time) string { return httpx.FormatDate(t) }

func parseISO(s string) (time.Time, error) { return httpx.ParseDate(s) }

func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

var codeImportHasErrors = apperr.Code("import_has_errors")

// ---- model ----------------------------------------------------------------------------------

// Import adalah satu baris riwayat impor.
type Import struct {
	ID, Resource, Dataset, Status, FileName string
	WithMoney                               bool
	RowCount, ValidCount, WarningCount      *int
	ErrorCount, SkippedCount, CreatedCount  *int
	ErrCode, ErrMessage                     string
	CreatedByID, CreatedByName              string
	CreatedAt                               time.Time
	CommittedAt, ExpiresAt                  *time.Time
}

// RowOut adalah satu baris pratinjau.
type RowOut struct {
	Num      int
	Status   string
	Data     map[string]any
	Errors   []fieldErr
	Warnings []warn
}

const importSelect = `SELECT i.id::text, i.resource, coalesce(i.dataset, ''),
	CASE WHEN i.status = 'validated' AND i.expires_at IS NOT NULL AND i.expires_at < now() THEN 'expired' ELSE i.status END,
	i.file_name, i.with_money, i.row_count, i.valid_count, i.warning_count, i.error_count, i.skipped_count, i.created_count,
	coalesce(i.error_code, ''), coalesce(i.error_message, ''), i.created_by::text, coalesce(nullif(u.display_name, ''), u.name),
	i.created_at, i.committed_at, i.expires_at
	FROM imports i JOIN users u ON u.id = i.created_by`

func scanImport(r interface{ Scan(...any) error }) (*Import, error) {
	var m Import
	err := r.Scan(&m.ID, &m.Resource, &m.Dataset, &m.Status, &m.FileName, &m.WithMoney, &m.RowCount, &m.ValidCount, &m.WarningCount,
		&m.ErrorCount, &m.SkippedCount, &m.CreatedCount, &m.ErrCode, &m.ErrMessage, &m.CreatedByID, &m.CreatedByName,
		&m.CreatedAt, &m.CommittedAt, &m.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func writePerm(resource string) string {
	switch resource {
	case ResIntakes:
		return PermLivestock
	case ResWeighings:
		return PermWeighing
	case ResMaster:
		return PermMaster
	}
	return ""
}

func canWrite(p *auth.Principal, resource string) bool {
	perm := writePerm(resource)
	return perm != "" && p.Can(perm)
}

// load membaca impor milik farm; lock=true memakai FOR UPDATE (serialisasi commit/cancel).
func (s *Service) load(ctx context.Context, farmID, importID string, lock bool) (*Import, error) {
	if !id.Valid(importID) {
		return nil, apperr.NotFound()
	}
	q := importSelect + ` WHERE i.farm_id = $1 AND i.id = $2`
	if lock {
		q += ` FOR UPDATE OF i`
	}
	m, err := scanImport(s.d.Q(ctx).QueryRow(ctx, q, farmID, importID))
	if err != nil {
		if isNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	return m, nil
}

// ---- savepoint ------------------------------------------------------------------------------

func (s *Service) sp(ctx context.Context, verb, name string) error {
	if _, err := s.d.Q(ctx).Exec(ctx, verb+" SAVEPOINT "+name); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (s *Service) rollbackTo(ctx context.Context, name string) error {
	if _, err := s.d.Q(ctx).Exec(ctx, "ROLLBACK TO SAVEPOINT "+name); err != nil {
		return apperr.Internal(err)
	}
	if _, err := s.d.Q(ctx).Exec(ctx, "RELEASE SAVEPOINT "+name); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// ---- template -------------------------------------------------------------------------------

// ListTemplates — GET /v1/import-templates.
func (s *Service) ListTemplates(ctx context.Context, p *auth.Principal) ([]Template, error) {
	return s.templates(ctx, p)
}

// Download adalah hasil unduh template.
type Download struct {
	URL         string
	Filename    string
	ContentType string
	Size        int
	ExpiresAt   time.Time
}

const (
	ctXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	ctCSV  = "text/csv; charset=utf-8"
)

// GetTemplate — GET /v1/import-templates/{resource}: membuat berkas (judul + 2 contoh + lembar Petunjuk) dan URL unduhnya.
func (s *Service) GetTemplate(ctx context.Context, p *auth.Principal, key, format string) (*Download, error) {
	if format != "" && format != "xlsx" && format != "csv" {
		return nil, apperr.BadRequest("Parameter format tidak dikenal.")
	}
	t, err := s.template(ctx, p, key)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, apperr.NotFound()
	}
	header := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		header[i] = c.Label
		if c.Required {
			header[i] += "!"
		}
	}
	rows := append([][]string{header}, t.Examples...)
	var data []byte
	var ct, ext string
	if format == "csv" {
		data, ct, ext = writeCSV(rows), ctCSV, ".csv"
	} else {
		guide := [][]string{{"Petunjuk impor " + t.Label}, {}, {"Kolom", "Kunci", "Wajib", "Tipe", "Keterangan"}}
		for _, c := range t.Columns {
			req := "tidak"
			if c.Required {
				req = "ya"
			}
			guide = append(guide, []string{c.Label, c.Key, req, c.Type, c.Notes})
		}
		guide = append(guide, []string{}, []string{"Catatan: hapus dua baris contoh sebelum mengunggah. Maksimal 5.000 baris dan 5 MB. Impor hanya MEMBUAT data baru (tidak memperbarui yang ada)."})
		data, err = writeXLSX([]xlsxSheet{{Name: "Data", Rows: rows}, {Name: "Petunjuk", Rows: guide}})
		if err != nil {
			return nil, apperr.Internal(err)
		}
		ct, ext = ctXLSX, ".xlsx"
	}
	name := t.Filename + ext
	url, exp, err := s.files.StoreDownload(ctx, p.FarmID, p.UserID, name, ct, data)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &Download{URL: url, Filename: name, ContentType: ct, Size: len(data), ExpiresAt: exp}, nil
}

// ---- membuat impor + validasi ---------------------------------------------------------------

// CreateInput adalah isi POST /v1/imports.
type CreateInput struct {
	Resource, Dataset, UploadID string
}

type parsedRow struct {
	Num int
	Raw map[string]string
}

type fileFailure struct{ Code, Message string }

func blank(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// parseFile membaca berkas menjadi baris data; galat tingkat berkas dikembalikan sebagai *fileFailure.
func parseFile(data []byte, cols []Column) ([]parsedRow, *fileFailure) {
	sheet, err := readSheet(data)
	if err != nil {
		return nil, &fileFailure{CodeFileUnreadable, "Berkas tidak dapat dibaca."}
	}
	hi := -1
	for i, r := range sheet {
		if !blank(r.Cells) {
			hi = i
			break
		}
	}
	if hi < 0 {
		return nil, &fileFailure{CodeFileEmpty, "Berkas kosong."}
	}
	idx, missing := mapHeader(sheet[hi].Cells, cols)
	if len(missing) > 0 {
		labels := make([]string, len(missing))
		for i, c := range missing {
			labels[i] = c.Label
		}
		return nil, &fileFailure{CodeColumnsMissing, "Kolom wajib tidak ditemukan: " + strings.Join(labels, ", ") + "."}
	}
	var rows []parsedRow
	for _, r := range sheet[hi+1:] {
		if blank(r.Cells) {
			continue
		}
		raw := map[string]string{}
		for ci, c := range idx {
			if ci < len(r.Cells) {
				if v := strings.TrimSpace(r.Cells[ci]); v != "" {
					raw[c.Key] = v
				}
			}
		}
		rows = append(rows, parsedRow{Num: r.Num, Raw: raw})
		if len(rows) > MaxRows {
			return nil, &fileFailure{CodeTooManyRows, "Maksimal 5.000 baris per berkas."}
		}
	}
	if len(rows) == 0 {
		return nil, &fileFailure{CodeFileEmpty, "Berkas kosong."}
	}
	return rows, nil
}

type rowOutcome struct {
	Num    int
	Raw    map[string]string
	Status string
	Data   map[string]any
	Errs   []fieldErr
	Warns  []warn
}

func statusOf(errs []fieldErr, warns []warn) string {
	switch {
	case len(errs) > 0:
		return RowError
	case len(warns) > 0:
		return RowWarning
	}
	return RowValid
}

// runValidate menjalankan semua baris (efek kumulatif) lalu membatalkan SEMUANYA — tidak ada yang tertulis.
func (s *Service) runValidate(ctx context.Context, p *auth.Principal, tpl *Template, rows []parsedRow) ([]rowOutcome, error) {
	if err := s.sp(ctx, "", "imp_validate"); err != nil {
		return nil, err
	}
	rc := newRunCtx(s, p, tpl)
	out := make([]rowOutcome, 0, len(rows))
	for _, r := range rows {
		pl, err := rc.plan(ctx, r.Num, r.Raw)
		if err != nil {
			return nil, err
		}
		o := rowOutcome{Num: r.Num, Raw: r.Raw, Data: pl.data, Errs: pl.errs, Warns: pl.warns}
		if len(pl.errs) > 0 && pl.exec != nil {
			// Baris sudah salah: jalankan service tetap (lalu batalkan) agar galat lain yang tak terkait rujukan
			// yang gagal diurai ikut dilaporkan sekaligus — satu putaran perbaikan berkas, bukan banyak.
			if err := s.sp(ctx, "", "imp_row"); err != nil {
				return nil, err
			}
			_, err := pl.exec(ctx)
			if rerr := s.rollbackTo(ctx, "imp_row"); rerr != nil {
				return nil, rerr
			}
			if err != nil {
				extra, hard := rowErrs(err)
				if hard != nil {
					return nil, hard
				}
				have := map[string]bool{}
				for _, e := range o.Errs {
					have[e.Field] = true
				}
				for _, e := range extra {
					if e.Field == "" || !have[e.Field] {
						o.Errs = append(o.Errs, e)
						have[e.Field] = true
					}
				}
			}
		} else if pl.exec != nil {
			if err := s.sp(ctx, "", "imp_row"); err != nil {
				return nil, err
			}
			ws, err := pl.exec(ctx)
			if err != nil {
				if rerr := s.rollbackTo(ctx, "imp_row"); rerr != nil {
					return nil, rerr
				}
				errs, hard := rowErrs(err)
				if hard != nil {
					return nil, hard
				}
				o.Errs = errs
			} else {
				if err := s.sp(ctx, "RELEASE", "imp_row"); err != nil {
					return nil, err
				}
				o.Warns = append(o.Warns, ws...)
			}
		}
		o.Status = statusOf(o.Errs, o.Warns)
		out = append(out, o)
	}
	if err := s.rollbackTo(ctx, "imp_validate"); err != nil {
		return nil, err
	}
	return out, nil
}

func jsonb(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// insertRows menyimpan baris pratinjau (satu pernyataan per 500 baris).
func (s *Service) insertRows(ctx context.Context, importID string, rows []rowOutcome) error {
	const chunk = 500
	for start := 0; start < len(rows); start += chunk {
		end := start + chunk
		if end > len(rows) {
			end = len(rows)
		}
		batch := make([]map[string]any, 0, end-start)
		for _, r := range rows[start:end] {
			errs, warns := r.Errs, r.Warns
			if errs == nil {
				errs = []fieldErr{}
			}
			if warns == nil {
				warns = []warn{}
			}
			data := r.Data
			if data == nil {
				data = map[string]any{}
			}
			batch = append(batch, map[string]any{"n": r.Num, "s": r.Status, "raw": r.Raw, "data": data, "errors": errs, "warnings": warns})
		}
		if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO import_rows (import_id, row_number, status, raw, data, errors, warnings)
			SELECT $1::uuid, (r->>'n')::int, r->>'s', r->'raw', r->'data', r->'errors', r->'warnings' FROM jsonb_array_elements($2::jsonb) r`,
			importID, jsonb(batch)); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

// Create — POST /v1/imports (🔁). Validasi sinkron; respons 202 dengan status validated | failed.
func (s *Service) Create(ctx context.Context, p *auth.Principal, in CreateInput) (*Import, error) {
	var v apperr.Validation
	tpl, err := s.templateFor(ctx, p, in.Resource, in.Dataset, &v)
	if err != nil {
		return nil, err
	}
	if !id.Valid(in.UploadID) {
		v.Add("upload_id", apperr.FieldNotFound, "Berkas tidak ditemukan. Unggah ulang.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	data, err := s.files.TakeUpload(ctx, p.FarmID, p.UserID, in.UploadID)
	switch {
	case errors.Is(err, ErrUploadNotFound):
		v.Add("upload_id", apperr.FieldNotFound, "Berkas tidak ditemukan. Unggah ulang.")
		return nil, v.Err()
	case errors.Is(err, ErrUploadTooLarge) || len(data) > MaxFileBytes:
		v.Add("upload_id", apperr.FieldTooLarge, "Ukuran berkas terlalu besar. Maksimal 5 MB.")
		return nil, v.Err()
	case err != nil:
		return nil, apperr.Internal(err)
	}

	ext := ".csv"
	if isXLSX(data) {
		ext = ".xlsx"
	}
	importID := id.New()
	withMoney := p.Can(PermFinanceView) && in.Resource == ResIntakes
	if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO imports (id, farm_id, resource, dataset, status, file_name, upload_id, with_money, created_by)
		VALUES ($1, $2, $3, NULLIF($4, ''), 'validating', $5, $6, $7, $8)`,
		importID, p.FarmID, in.Resource, in.Dataset, "impor-"+strings.TrimPrefix(tpl.Filename, "template-")+ext, in.UploadID, withMoney, p.UserID); err != nil {
		return nil, apperr.Internal(err)
	}

	rows, ff := parseFile(data, tpl.Columns)
	var outcomes []rowOutcome
	if ff == nil {
		if outcomes, err = s.runValidate(ctx, p, tpl, rows); err != nil {
			return nil, err
		}
	}
	// Berkas sudah diurai dan barisnya tersimpan: lepas ke penyapu unggahan (kontrak: berkas unggahan dihapus).
	if err := s.files.ReleaseUpload(ctx, p.FarmID, in.UploadID); err != nil {
		return nil, apperr.Internal(err)
	}
	if ff != nil {
		if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE imports SET status = 'failed', error_code = $2, error_message = $3 WHERE id = $1`,
			importID, ff.Code, ff.Message); err != nil {
			return nil, apperr.Internal(err)
		}
		return s.load(ctx, p.FarmID, importID, false)
	}
	if err := s.insertRows(ctx, importID, outcomes); err != nil {
		return nil, err
	}
	var nValid, nWarn, nErr int
	for _, o := range outcomes {
		switch o.Status {
		case RowValid:
			nValid++
		case RowWarning:
			nWarn++
		default:
			nErr++
		}
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE imports SET status = 'validated', row_count = $2, valid_count = $3, warning_count = $4, error_count = $5,
		expires_at = now() + make_interval(secs => $6) WHERE id = $1`,
		importID, len(outcomes), nValid, nWarn, nErr, ValidatedTTL.Seconds()); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.load(ctx, p.FarmID, importID, false)
}

// ---- baca -----------------------------------------------------------------------------------

// Get — GET /v1/imports/{id}.
func (s *Service) Get(ctx context.Context, p *auth.Principal, importID string) (*Import, error) {
	m, err := s.load(ctx, p.FarmID, importID, false)
	if err != nil {
		return nil, err
	}
	if !canWrite(p, m.Resource) {
		return nil, apperr.NotFound()
	}
	return m, nil
}

// ListQuery adalah parameter GET /v1/imports.
type ListQuery struct {
	Resource string
	Statuses []string
	Asc      bool
	Limit    int
	Cursor   string
}

type importCursor struct {
	T  string `json:"t"`
	ID string `json:"id"`
}

const effStatus = `CASE WHEN i.status = 'validated' AND i.expires_at IS NOT NULL AND i.expires_at < now() THEN 'expired' ELSE i.status END`

// List — GET /v1/imports (hanya jenis yang boleh ditulis pemanggil).
func (s *Service) List(ctx context.Context, p *auth.Principal, lq ListQuery) ([]*Import, httpx.Page, error) {
	var resources []string
	for _, r := range []string{ResIntakes, ResWeighings, ResMaster} {
		if canWrite(p, r) && (lq.Resource == "" || lq.Resource == r) {
			resources = append(resources, r)
		}
	}
	if len(resources) == 0 {
		return []*Import{}, httpx.Page{}, nil
	}
	args := []any{p.FarmID, resources}
	where := `i.farm_id = $1 AND i.resource = ANY($2)`
	if len(lq.Statuses) > 0 {
		args = append(args, lq.Statuses)
		where += fmt.Sprintf(` AND (%s) = ANY($%d)`, effStatus, len(args))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM imports i WHERE `+where, args...).Scan(&total); err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	var cur importCursor
	if err := httpx.DecodeCursor(lq.Cursor, &cur); err != nil {
		return nil, httpx.Page{}, err
	}
	cmp, order := "<", "DESC"
	if lq.Asc {
		cmp, order = ">", "ASC"
	}
	if cur.ID != "" {
		t, err := time.Parse(time.RFC3339Nano, cur.T)
		if err != nil || !id.Valid(cur.ID) {
			return nil, httpx.Page{}, apperr.BadRequest("Parameter cursor tidak valid.")
		}
		args = append(args, t, cur.ID)
		where += fmt.Sprintf(` AND (i.created_at, i.id) %s ($%d, $%d::uuid)`, cmp, len(args)-1, len(args))
	}
	limit := lq.Limit
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.d.Q(ctx).Query(ctx, importSelect+` WHERE `+where+fmt.Sprintf(` ORDER BY i.created_at %s, i.id %s LIMIT %d`, order, order, limit+1), args...)
	if err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	defer rows.Close()
	var out []*Import
	for rows.Next() {
		m, err := scanImport(rows)
		if err != nil {
			return nil, httpx.Page{}, apperr.Internal(err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, httpx.Page{}, apperr.Internal(err)
	}
	pg := httpx.Page{Total: total}
	if len(out) > limit {
		out = out[:limit]
		pg.HasMore = true
		last := out[len(out)-1]
		c := httpx.EncodeCursor(importCursor{T: last.CreatedAt.Format(time.RFC3339Nano), ID: last.ID})
		pg.NextCursor = &c
	}
	return out, pg, nil
}

// RowsQuery adalah parameter GET /v1/imports/{id}/rows.
type RowsQuery struct {
	Statuses []string
	Limit    int
	After    int // nomor baris terakhir (kursor)
}

// ListRows — GET /v1/imports/{id}/rows.
func (s *Service) ListRows(ctx context.Context, p *auth.Principal, importID string, rq RowsQuery) ([]RowOut, httpx.Page, int, error) {
	m, err := s.Get(ctx, p, importID)
	if err != nil {
		return nil, httpx.Page{}, 0, err
	}
	args := []any{m.ID}
	where := `import_id = $1`
	if len(rq.Statuses) > 0 {
		args = append(args, rq.Statuses)
		where += fmt.Sprintf(` AND status = ANY($%d)`, len(args))
	}
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM import_rows WHERE `+where, args...).Scan(&total); err != nil {
		return nil, httpx.Page{}, 0, apperr.Internal(err)
	}
	args = append(args, rq.After)
	limit := rq.Limit
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT row_number, status, data, errors, warnings FROM import_rows WHERE `+where+
		fmt.Sprintf(` AND row_number > $%d ORDER BY row_number LIMIT %d`, len(args), limit+1), args...)
	if err != nil {
		return nil, httpx.Page{}, 0, apperr.Internal(err)
	}
	defer rows.Close()
	var out []RowOut
	for rows.Next() {
		var r RowOut
		var data, errs, warns []byte
		if err := rows.Scan(&r.Num, &r.Status, &data, &errs, &warns); err != nil {
			return nil, httpx.Page{}, 0, apperr.Internal(err)
		}
		_ = json.Unmarshal(data, &r.Data)
		_ = json.Unmarshal(errs, &r.Errors)
		_ = json.Unmarshal(warns, &r.Warnings)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, httpx.Page{}, 0, apperr.Internal(err)
	}
	pg := httpx.Page{Total: total}
	if len(out) > limit {
		out = out[:limit]
		pg.HasMore = true
		c := httpx.EncodeCursor(map[string]int{"n": out[len(out)-1].Num})
		pg.NextCursor = &c
	}
	return out, pg, total, nil
}

// ---- cancel ---------------------------------------------------------------------------------

func stateConflict(m *Import) error {
	switch m.Status {
	case StValidating, StCommitting:
		return apperr.StateConflict("Impor belum selesai divalidasi.")
	case StExpired:
		return apperr.StateConflict("Impor sudah kedaluwarsa. Unggah ulang berkas.")
	}
	return apperr.StateConflict("Impor sudah diproses.")
}

// Cancel — POST /v1/imports/{id}/cancel (🔁).
func (s *Service) Cancel(ctx context.Context, p *auth.Principal, importID string) (*Import, error) {
	m, err := s.load(ctx, p.FarmID, importID, true)
	if err != nil {
		return nil, err
	}
	if !canWrite(p, m.Resource) {
		return nil, apperr.Forbidden()
	}
	if m.Status != StValidating && m.Status != StValidated {
		return nil, stateConflict(m)
	}
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE imports SET status = 'cancelled', expires_at = NULL WHERE id = $1`, m.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	if _, err := q.Exec(ctx, `DELETE FROM import_rows WHERE import_id = $1`, m.ID); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "import.cancel", EntityType: "import", EntityID: m.ID,
		Changes: map[string]any{"resource": m.Resource, "dataset": m.Dataset}}); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.load(ctx, p.FarmID, m.ID, false)
}

// ---- commit ---------------------------------------------------------------------------------

type commitFailure struct {
	Row int
	Err fieldErr
}

// runCommit menulis baris valid/warning (semua atau tak ada). Baris error dilewati (skip). Gagal → rollback penuh.
func (s *Service) runCommit(ctx context.Context, p *auth.Principal, tpl *Template, rows []rowOutcome) (created, skipped int, fail *commitFailure, err error) {
	if err := s.sp(ctx, "", "imp_commit"); err != nil {
		return 0, 0, nil, err
	}
	rc := newRunCtx(s, p, tpl)
	abort := func(f *commitFailure) (int, int, *commitFailure, error) {
		if err := s.rollbackTo(ctx, "imp_commit"); err != nil {
			return 0, 0, nil, err
		}
		return 0, 0, f, nil
	}
	for _, r := range rows {
		pl, perr := rc.plan(ctx, r.Num, r.Raw)
		if perr != nil {
			return 0, 0, nil, perr
		}
		if r.Status == RowError {
			skipped++
			continue
		}
		if len(pl.errs) > 0 {
			return abort(&commitFailure{Row: r.Num, Err: pl.errs[0]})
		}
		if pl.exec == nil {
			continue
		}
		if err := s.sp(ctx, "", "imp_row"); err != nil {
			return 0, 0, nil, err
		}
		if _, eerr := pl.exec(ctx); eerr != nil {
			errs, hard := rowErrs(eerr)
			if hard != nil {
				return 0, 0, nil, hard
			}
			return abort(&commitFailure{Row: r.Num, Err: errs[0]})
		}
		if err := s.sp(ctx, "RELEASE", "imp_row"); err != nil {
			return 0, 0, nil, err
		}
		created++
	}
	if err := s.sp(ctx, "RELEASE", "imp_commit"); err != nil {
		return 0, 0, nil, err
	}
	return created, skipped, nil, nil
}

func (s *Service) loadRowsForCommit(ctx context.Context, importID string) ([]rowOutcome, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT row_number, status, raw FROM import_rows WHERE import_id = $1 ORDER BY row_number`, importID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []rowOutcome
	for rows.Next() {
		var r rowOutcome
		var raw []byte
		if err := rows.Scan(&r.Num, &r.Status, &raw); err != nil {
			return nil, apperr.Internal(err)
		}
		if err := json.Unmarshal(raw, &r.Raw); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

// Commit — POST /v1/imports/{id}/commit (🔁). Respons 202: committed (atau failed bila konflik baru saat commit).
func (s *Service) Commit(ctx context.Context, p *auth.Principal, importID string, skipInvalid bool) (*Import, error) {
	m, err := s.load(ctx, p.FarmID, importID, true)
	if err != nil {
		return nil, err
	}
	if !canWrite(p, m.Resource) {
		return nil, apperr.Forbidden()
	}
	if m.Status != StValidated {
		return nil, stateConflict(m)
	}
	nValid, nWarn, nErr := deref(m.ValidCount), deref(m.WarningCount), deref(m.ErrorCount)
	if nErr > 0 && !skipInvalid {
		return nil, apperr.Unprocessable(codeImportHasErrors, fmt.Sprintf("Masih ada %d baris yang salah. Perbaiki berkas, atau pilih lewati baris yang salah.", nErr))
	}
	if nValid+nWarn == 0 {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Tidak ada baris yang dapat diproses.")
	}
	var v apperr.Validation
	tpl, err := s.templateFor(ctx, p, m.Resource, m.Dataset, &v)
	if err != nil {
		return nil, err
	}
	if tpl == nil {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Dataset tidak dapat diimpor.")
	}
	rows, err := s.loadRowsForCommit(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	created, skipped, fail, err := s.runCommit(ctx, p, tpl, rows)
	if err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	if fail != nil {
		msg := fmt.Sprintf("Baris %d: %s", fail.Row, fail.Err.Message)
		if _, err := q.Exec(ctx, `UPDATE imports SET status = 'failed', error_code = $2, error_message = $3, expires_at = NULL WHERE id = $1`,
			m.ID, CodeCommitConflict, msg); err != nil {
			return nil, apperr.Internal(err)
		}
		return s.load(ctx, p.FarmID, m.ID, false)
	}
	if _, err := q.Exec(ctx, `UPDATE imports SET status = 'committed', committed_at = now(), created_count = $2, skipped_count = $3, expires_at = NULL WHERE id = $1`,
		m.ID, created, skipped); err != nil {
		return nil, apperr.Internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "import.import", EntityType: "import", EntityID: m.ID,
		Changes: map[string]any{"resource": m.Resource, "dataset": m.Dataset, "created_count": created, "skipped_count": skipped}}); err != nil {
		return nil, apperr.Internal(err)
	}
	return s.load(ctx, p.FarmID, m.ID, false)
}

func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// PurgeExpired membuang baris pratinjau yang masa simpannya lewat (validated kedaluwarsa 72 jam, dibatalkan,
// committed/failed 30 hari) dan menandai impor validated yang lewat sebagai expired. Dipanggil penjadwal latar
// koordinator; idempoten. Mengembalikan jumlah impor yang barisnya dibuang.
func (s *Service) PurgeExpired(ctx context.Context) (int, error) {
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE imports SET status = 'expired' WHERE status = 'validated' AND expires_at < now()`); err != nil {
		return 0, err
	}
	tag, err := q.Exec(ctx, `DELETE FROM import_rows WHERE import_id IN (
		SELECT id FROM imports WHERE status IN ('expired', 'cancelled')
		   OR (status IN ('committed', 'failed') AND coalesce(committed_at, created_at) < now() - make_interval(secs => $1)))`,
		CommittedRowRetention.Seconds())
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
