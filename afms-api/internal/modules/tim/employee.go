package tim

import (
	"context"
	"fmt"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// qb mengumpulkan argumen query dan mengembalikan placeholder bernomor.
type qb struct{ args []any }

func (b *qb) arg(v any) string {
	b.args = append(b.args, v)
	return fmt.Sprintf("$%d", len(b.args))
}

// nz mengubah string kosong menjadi NULL untuk kolom opsional.
func nz(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// EmployeeFilter adalah saringan daftar ABK.
type EmployeeFilter struct {
	Q       string
	Status  string
	Limit   int
	After   *EmployeeCursor
	Exclude []string
	// OnlyActive menyaring ABK aktif (lookup tanpa include_inactive).
	OnlyActive bool
}

// EmployeeCursor adalah posisi terakhir halaman sebelumnya (urut: aktif dulu, nama, id).
type EmployeeCursor struct {
	R  int    `json:"r"`
	N  string `json:"n"`
	ID string `json:"id"`
}

// EmployeeSummary adalah ringkasan daftar (tidak mengikuti q/status).
type EmployeeSummary struct{ Active, Linked, Inactive int }

// EmployeeDetail = Employee + isian khusus detail (visibilitas sudah diterapkan service).
type EmployeeDetail struct {
	Employee
	Month        string
	TaskCount    int
	CompletedCnt int
	OnTimeCount  int
	Score        *int // nil: tanpa hak lihat atau belum ada data
	ShowPhone    bool
	ShowNotes    bool
	ShowSalary   bool
	Actions      []string
}

// EmployeeInput adalah isian Tambah/Ubah ABK. Placement hanya dipakai pada Create.
type EmployeeInput struct {
	Name, Phone, PositionID, JoinDate, Status, PhotoUploadID, Notes Opt[string]
	Placement                                                       *PlacementInput
}

// PlacementInput adalah penempatan awal saat ABK didaftarkan.
type PlacementInput struct {
	PenID, BlockID, Shift string
}

func employeeSelect(todayPH string) string {
	return `
	SELECT e.id::text, e.name, coalesce(e.nickname, ''), coalesce(e.photo_upload_id::text, ''), coalesce(u.storage_key, ''),
	       e.status, coalesce(pos.id::text, ''), coalesce(pos.name, ''),
	       pl.pen_id, pl.block_id, pl.shift, pl.since,
	       EXISTS (SELECT 1 FROM farm_members fm WHERE fm.farm_id = e.farm_id AND fm.employee_id = e.id AND fm.is_active),
	       coalesce(e.phone, ''), coalesce(e.join_date::text, ''), coalesce(e.notes, ''),
	       e.base_salary_amount, e.incentive_amount, e.deduction_amount, e.version
	FROM employees e
	LEFT JOIN positions pos ON pos.id = e.position_id
	LEFT JOIN uploads u ON u.id = e.photo_upload_id
	LEFT JOIN LATERAL (
		SELECT p.pen_id::text AS pen_id, p.block_id::text AS block_id, p.shift, p.effective_date::text AS since
		FROM employee_placements p
		WHERE p.employee_id = e.id AND p.effective_date <= ` + todayPH + `::date
		ORDER BY p.effective_date DESC, p.created_at DESC, p.id DESC LIMIT 1) pl ON true`
}

type scanner interface{ Scan(...any) error }

func scanEmployee(r scanner) (*Employee, error) {
	var (
		e                            Employee
		posID, posName               string
		penID, blockID, shift, since *string
	)
	if err := r.Scan(&e.ID, &e.Name, &e.Nickname, &e.PhotoUpload, &e.photoKey, &e.Status, &posID, &posName,
		&penID, &blockID, &shift, &since, &e.HasLogin, &e.Phone, &e.JoinDate, &e.Notes,
		&e.Base, &e.Incentive, &e.Deduction, &e.Version); err != nil {
		return nil, err
	}
	if posID != "" {
		e.Position = &Ref{ID: posID, Name: posName}
	}
	if penID != nil && blockID != nil && shift != nil && since != nil {
		e.Placement = &Place{PenID: *penID, BlockID: *blockID, Shift: *shift, Since: *since}
	}
	return &e, nil
}

func (s *Service) getEmployee(ctx context.Context, farmID, empID string, forUpdate bool) (*Employee, error) {
	if !IsUUID(empID) {
		return nil, nil
	}
	b := &qb{}
	todayPH := b.arg(s.today())
	sql := employeeSelect(todayPH) + ` WHERE e.farm_id = ` + b.arg(farmID) + ` AND e.id = ` + b.arg(empID)
	if forUpdate {
		sql += ` FOR UPDATE OF e`
	}
	e, err := scanEmployee(s.d.Q(ctx).QueryRow(ctx, sql, b.args...))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return e, nil
}

// ListEmployees — employee.List dan lookup employees.
func (s *Service) ListEmployees(ctx context.Context, p *auth.Principal, f EmployeeFilter) (items []Employee, total int, sum EmployeeSummary, err error) {
	if f.Status != "" && f.Status != EmployeeActive && f.Status != EmployeeInactive {
		return nil, 0, sum, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		conds := func(b *qb) string {
			c := []string{"e.farm_id = " + b.arg(p.FarmID)}
			if f.Status != "" {
				c = append(c, "e.status = "+b.arg(f.Status))
			}
			if f.OnlyActive {
				c = append(c, "e.status = 'active'")
			}
			if f.Q != "" {
				ph := b.arg("%" + escapeLike(f.Q) + "%")
				c = append(c, "(e.name ILIKE "+ph+" OR pos.name ILIKE "+ph+")")
			}
			if len(f.Exclude) > 0 {
				c = append(c, "e.id <> ALL("+b.arg(f.Exclude)+"::uuid[])")
			}
			return strings.Join(c, " AND ")
		}
		cb := &qb{}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM employees e LEFT JOIN positions pos ON pos.id = e.position_id WHERE `+conds(cb), cb.args...).Scan(&total); err != nil {
			return err
		}
		lb := &qb{}
		todayPH := lb.arg(s.today())
		where := conds(lb)
		if f.After != nil {
			where += fmt.Sprintf(" AND (CASE WHEN e.status = 'active' THEN 0 ELSE 1 END, lower(e.name), e.id::text) > (%s::int, %s::text, %s::text)",
				lb.arg(f.After.R), lb.arg(f.After.N), lb.arg(f.After.ID))
		}
		sql := employeeSelect(todayPH) + ` WHERE ` + where +
			` ORDER BY CASE WHEN e.status = 'active' THEN 0 ELSE 1 END, lower(e.name), e.id::text LIMIT ` + lb.arg(f.Limit+1)
		rows, err := q.Query(ctx, sql, lb.args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			e, err := scanEmployee(rows)
			if err != nil {
				return err
			}
			items = append(items, *e)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'active'),
				count(*) FILTER (WHERE `+hasLoginSQL("employees")+`),
				count(*) FILTER (WHERE status = 'inactive')
			FROM employees WHERE farm_id = $1`, p.FarmID).Scan(&sum.Active, &sum.Linked, &sum.Inactive)
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return items, total, sum, nil
}

func hasLoginSQL(table string) string {
	return fmt.Sprintf(`EXISTS (SELECT 1 FROM farm_members fm WHERE fm.farm_id = %[1]s.farm_id AND fm.employee_id = %[1]s.id AND fm.is_active)`, table)
}

// FillEmployeeList melengkapi nama penempatan dan URL foto untuk butir daftar.
func (s *Service) FillEmployeeList(ctx context.Context, farmID string, items []Employee) error {
	ptrs := make([]*Employee, len(items))
	for i := range items {
		ptrs[i] = &items[i]
	}
	return s.fillEmployees(ctx, farmID, ptrs...)
}

// GetEmployee — employee.Get.
func (s *Service) GetEmployee(ctx context.Context, p *auth.Principal, empID string) (*EmployeeDetail, error) {
	e, err := s.getEmployee(ctx, p.FarmID, empID, false)
	if err != nil {
		return nil, internal(err)
	}
	if e == nil {
		return nil, apperr.NotFound()
	}
	return s.employeeDetail(ctx, p, e)
}

func (s *Service) employeeDetail(ctx context.Context, p *auth.Principal, e *Employee) (*EmployeeDetail, error) {
	if err := s.fillEmployees(ctx, p.FarmID, e); err != nil {
		return nil, internal(err)
	}
	month := MonthOf(s.now())
	d := &EmployeeDetail{Employee: *e, Month: month}
	rows, err := s.perfRows(ctx, p.FarmID, month, e.ID, "", false)
	if err != nil {
		return nil, internal(err)
	}
	if len(rows) == 1 {
		r := rows[0]
		d.TaskCount, d.CompletedCnt, d.OnTimeCount = r.Total, r.Completed, r.OnTime
		scope := PerformanceScope(p)
		if r.HasData() && (scope == ScopeTeam || (scope == ScopeSelf && p.EmployeeID == e.ID)) {
			sc := ScorePerformance(r.Input()).Score
			d.Score = &sc
		}
	}
	d.ShowPhone = p.Can(PermEmployeeManage) || (p.EmployeeID != "" && p.EmployeeID == e.ID)
	d.ShowNotes = p.Can(PermEmployeeManage)
	d.ShowSalary = p.Can(PermPayrollView)
	d.Actions = []string{}
	if p.Can(PermEmployeeManage) {
		d.Actions = append(d.Actions, "edit")
		if e.Status == EmployeeActive {
			d.Actions = append(d.Actions, "record_transfer")
		}
		// employee.Invite menuntut user.manage DAN employee.manage; ABK nonaktif tidak dapat diberi akun (kontrak 07 §6.3.2).
		if !e.HasLogin && e.Status == EmployeeActive && p.Can("user.manage") {
			d.Actions = append(d.Actions, "invite")
		}
	}
	if p.Can(PermPayrollManage) {
		d.Actions = append(d.Actions, "edit_salary")
	}
	return d, nil
}

// applyEmployee memvalidasi isian (semua galat sekaligus) dan menerapkannya ke e. create=true: Name wajib.
// changed menampung nama field yang berubah (untuk audit; tanpa nilai pribadi).
func (s *Service) applyEmployee(ctx context.Context, p *auth.Principal, e *Employee, in EmployeeInput, create bool) (changed []string, err error) {
	var v apperr.Validation
	if create || in.Name.Set {
		n := trimmed(in.Name.Value)
		switch {
		case in.Name.Null || n == "":
			v.Add("name", apperr.FieldRequired, "Nama wajib diisi.")
		case runeLen(n) > maxName:
			v.Add("name", apperr.FieldTooLong, "Nama maksimal 100 karakter.")
		default:
			e.Name = n
			changed = append(changed, "name")
		}
	}
	if in.Phone.Set {
		raw := trimmed(in.Phone.Value)
		switch {
		case in.Phone.Null || raw == "":
			e.Phone = ""
			changed = append(changed, "phone")
		default:
			n, ok := NormalizePhone(raw)
			if !ok {
				v.Add("phone", apperr.FieldInvalid, "Nomor telepon tidak valid.")
			} else {
				e.Phone = n
				changed = append(changed, "phone")
			}
		}
	}
	if in.JoinDate.Set {
		raw := trimmed(in.JoinDate.Value)
		if in.JoinDate.Null || raw == "" {
			e.JoinDate = ""
			changed = append(changed, "join_date")
		} else if d, err := httpx.ParseDate(raw); err != nil {
			v.Add("join_date", apperr.FieldInvalid, "Tanggal masuk tidak valid.")
		} else {
			e.JoinDate = httpx.FormatDate(d)
			changed = append(changed, "join_date")
		}
	}
	if in.Status.Set {
		if in.Status.Null || (in.Status.Value != EmployeeActive && in.Status.Value != EmployeeInactive) {
			v.Add("status", apperr.FieldInvalid, "Status tidak valid.")
		} else {
			e.Status = in.Status.Value
			changed = append(changed, "status")
		}
	}
	if in.Notes.Set {
		n := trimmed(in.Notes.Value)
		switch {
		case in.Notes.Null || n == "":
			e.Notes = ""
			changed = append(changed, "notes")
		case runeLen(n) > maxEmployeeNote:
			v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
		default:
			e.Notes = n
			changed = append(changed, "notes")
		}
	}
	if in.PositionID.Set {
		if in.PositionID.Null || in.PositionID.Value == "" {
			e.Position = nil
			changed = append(changed, "position_id")
		} else {
			var name string
			ok := IsUUID(in.PositionID.Value)
			if ok {
				err := s.d.Q(ctx).QueryRow(ctx, `SELECT name FROM positions WHERE id = $1 AND farm_id = $2`, in.PositionID.Value, p.FarmID).Scan(&name)
				if err != nil {
					if !db.IsNoRows(err) {
						return nil, internal(err)
					}
					ok = false
				}
			}
			if !ok {
				v.Add("position_id", apperr.FieldNotFound, "Jabatan tidak ditemukan.")
			} else {
				e.Position = &Ref{ID: in.PositionID.Value, Name: name}
				changed = append(changed, "position_id")
			}
		}
	}
	if in.PhotoUploadID.Set {
		if in.PhotoUploadID.Null || in.PhotoUploadID.Value == "" {
			e.PhotoUpload = ""
			changed = append(changed, "photo_upload_id")
		} else if in.PhotoUploadID.Value != e.PhotoUpload {
			ok, err := s.claimUpload(ctx, p, in.PhotoUploadID.Value, "employee_photo")
			if err != nil {
				return nil, internal(err)
			}
			if !ok {
				v.Add("photo_upload_id", apperr.FieldNotFound, "Foto tidak ditemukan. Unggah ulang foto.")
			} else {
				e.PhotoUpload = in.PhotoUploadID.Value
				changed = append(changed, "photo_upload_id")
			}
		}
	}
	if create {
		if pl := in.Placement; pl != nil {
			if err := s.validatePlacement(ctx, p.FarmID, pl, &v); err != nil {
				return nil, err
			}
		}
	}
	return changed, v.Err()
}

// validatePlacement memeriksa penempatan awal: lengkap, kandang & blok milik farm, blok milik kandang.
func (s *Service) validatePlacement(ctx context.Context, farmID string, pl *PlacementInput, v *apperr.Validation) error {
	if pl.PenID == "" && pl.BlockID == "" && pl.Shift == "" {
		return nil
	}
	if pl.PenID == "" || pl.BlockID == "" || pl.Shift == "" {
		v.Add("placement", apperr.FieldRequired, "Lengkapi kandang, blok, dan shift.")
		return nil
	}
	if !ValidShift(pl.Shift) {
		v.Add("placement.shift", apperr.FieldInvalid, "Shift tidak valid.")
	}
	pen, err := s.lookupPen(ctx, farmID, pl.PenID)
	if err != nil {
		return internal(err)
	}
	if pen == nil {
		v.Add("placement.pen_id", apperr.FieldNotFound, "Kandang tidak ditemukan.")
		return nil
	}
	blk, err := s.lookupBlock(ctx, farmID, pl.PenID, pl.BlockID)
	if err != nil {
		return internal(err)
	}
	if blk == nil {
		v.Add("placement.block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
	}
	return nil
}

func (s *Service) lookupPen(ctx context.Context, farmID, penID string) (*Ref, error) {
	if !IsUUID(penID) {
		return nil, nil
	}
	return s.places.Pen(ctx, farmID, penID)
}

func (s *Service) lookupBlock(ctx context.Context, farmID, penID, blockID string) (*Ref, error) {
	if !IsUUID(penID) || !IsUUID(blockID) {
		return nil, nil
	}
	return s.places.Block(ctx, farmID, penID, blockID)
}

// CreateEmployee — employee.Create. Dipanggil di dalam transaksi permintaan.
func (s *Service) CreateEmployee(ctx context.Context, p *auth.Principal, in EmployeeInput) (*EmployeeDetail, error) {
	e := &Employee{ID: newID(), Status: EmployeeActive, Version: 1}
	if _, err := s.applyEmployee(ctx, p, e, in, true); err != nil {
		return nil, err
	}
	now := s.now()
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO employees (id, farm_id, name, photo_upload_id, status, position_id, phone, join_date, notes, version, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::date, $9, 1, $10, $11, $11)`,
		e.ID, p.FarmID, e.Name, nz(e.PhotoUpload), e.Status, posID(e.Position), nz(e.Phone), nz(e.JoinDate), nz(e.Notes), p.UserID, now); err != nil {
		return nil, internal(err)
	}
	if pl := in.Placement; pl != nil && pl.PenID != "" {
		eff := e.JoinDate
		if eff == "" {
			eff = s.today()
		}
		if err := s.insertPlacement(ctx, p.FarmID, e.ID, pl.PenID, pl.BlockID, pl.Shift, eff, now); err != nil {
			return nil, internal(err)
		}
		if err := s.insertTransfer(ctx, p, transferRow{
			ID: newID(), EmployeeID: e.ID, EffectiveDate: eff, Type: TransferEntry,
			To:     Place{PenID: pl.PenID, BlockID: pl.BlockID, Shift: pl.Shift},
			Reason: "Penempatan awal saat ABK didaftarkan", At: now,
		}); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "employee.create", EntityType: "employee", EntityID: e.ID}); err != nil {
		return nil, internal(err)
	}
	cur, err := s.getEmployee(ctx, p.FarmID, e.ID, false)
	if err != nil || cur == nil {
		return nil, internal(fmt.Errorf("employee: baca ulang gagal: %v", err))
	}
	return s.employeeDetail(ctx, p, cur)
}

func posID(r *Ref) any {
	if r == nil {
		return nil
	}
	return r.ID
}

func (s *Service) insertPlacement(ctx context.Context, farmID, empID, penID, blockID, shift, eff string, at interface{}) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO employee_placements (id, farm_id, employee_id, pen_id, block_id, shift, effective_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8)`, newID(), farmID, empID, penID, blockID, shift, eff, at)
	return err
}

// UpdateEmployee — employee.Update.
func (s *Service) UpdateEmployee(ctx context.Context, p *auth.Principal, empID string, version int, in EmployeeInput) (*EmployeeDetail, error) {
	e, err := s.getEmployee(ctx, p.FarmID, empID, true)
	if err != nil {
		return nil, internal(err)
	}
	if e == nil {
		return nil, apperr.NotFound()
	}
	if e.Version != version {
		return nil, apperr.StaleVersion()
	}
	changed, err := s.applyEmployee(ctx, p, e, in, false)
	if err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	tag, err := q.Exec(ctx, `UPDATE employees SET name = $4, photo_upload_id = $5, status = $6, position_id = $7, phone = $8,
			join_date = $9::date, notes = $10, version = version + 1, updated_at = $11
		WHERE id = $1 AND farm_id = $2 AND version = $3`,
		e.ID, p.FarmID, version, e.Name, nz(e.PhotoUpload), e.Status, posID(e.Position), nz(e.Phone), nz(e.JoinDate), nz(e.Notes), s.now())
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "employee.update", EntityType: "employee", EntityID: e.ID,
		Changes: map[string]any{"fields": changed}}); err != nil {
		return nil, internal(err)
	}
	cur, err := s.getEmployee(ctx, p.FarmID, e.ID, false)
	if err != nil || cur == nil {
		return nil, internal(fmt.Errorf("employee: baca ulang gagal: %v", err))
	}
	return s.employeeDetail(ctx, p, cur)
}
