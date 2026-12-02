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
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/httpx"
)

// Assignee adalah petugas tugas.
type Assignee struct {
	EmployeeID string
	Name       string
	Shift      string // shift penempatan saat ini; kosong bila belum ditempatkan
	Role       string
}

// TaskAction adalah jejak verifikasi / penolakan / pembatalan.
type TaskAction struct {
	ByName string
	At     time.Time
	Note   string
}

// TaskEvent adalah satu butir riwayat status.
type TaskEvent struct {
	Event     string
	At        time.Time
	ActorName string
	Note      string
}

// Task adalah tugas (kontrak §4.6). Status = status turunan yang ditampilkan.
type Task struct {
	ID, Number, Title, Description string
	Status                         string
	StoredStatus                   string
	Category                       *Ref
	Date                           string
	PenID, BlockID                 string
	PenName, BlockName             string
	PIC                            Ref
	StartedAt, CompletedAt         *time.Time
	IsOnTime                       *bool
	Source                         string
	Template                       *Ref
	CreatedBy                      *Ref
	CompletionNote                 string
	ProofURL                       string
	proofUpload, proofKey          string
	Version                        int
	Actions                        []string
	IsMine                         bool

	// detail
	Assignees    []Assignee
	Verification *TaskAction
	Rejection    *TaskAction
	Cancellation *TaskAction
	History      []TaskEvent
}

// TaskFilter adalah saringan daftar tugas (sudah divalidasi service).
type TaskFilter struct {
	Scope       string // mine | all (kosong = bawaan menurut lingkup)
	StatusGroup string // open | overdue | done | all
	Statuses    []string
	From, To    string
	CategoryID  string
	PenID       string
	EmployeeID  string
	Desc        bool // urut tanggal menurun
	SortSet     bool
	Limit       int
	After       *TaskCursor
}

// TaskCursor: posisi terakhir (tanggal, id).
type TaskCursor struct {
	D  string `json:"d"`
	ID string `json:"id"`
}

// TaskSummary: bulan kalender berjalan, seluruh tim; tidak mengikuti parameter.
type TaskSummary struct{ Total, Done, Overdue, NotDone, MineOpen int }

func derivedSQL(todayPH string) string {
	return `(CASE WHEN t.status IN ('not_started', 'in_progress') AND t.task_date < ` + todayPH + `::date THEN 'overdue' ELSE t.status END)`
}

func taskSelect(todayPH, mePH string) string {
	return `
	SELECT t.id::text, t.number, t.title, coalesce(t.description, ''), t.status, ` + derivedSQL(todayPH) + `, t.source,
	       coalesce(c.id::text, ''), coalesce(c.name, ''), t.task_date::text,
	       coalesce(t.pen_id::text, ''), coalesce(t.block_id::text, ''),
	       pic.id::text, coalesce(nullif(pic.nickname, ''), split_part(pic.name, ' ', 1)),
	       t.started_at, t.completed_at, t.is_on_time,
	       coalesce(t.template_id::text, ''), coalesce(tp.name, ''),
	       coalesce(t.created_by::text, ''), coalesce(cu.name, ''),
	       coalesce(t.completion_note, ''), coalesce(t.proof_upload_id::text, ''), coalesce(up.storage_key, ''),
	       t.version,
	       EXISTS (SELECT 1 FROM task_assignees x WHERE x.task_id = t.id AND x.employee_id = ` + mePH + `::uuid)
	FROM tasks t
	LEFT JOIN task_categories c ON c.id = t.category_id
	JOIN task_assignees pa ON pa.task_id = t.id AND pa.role = 'primary'
	JOIN employees pic ON pic.id = pa.employee_id
	LEFT JOIN task_templates tp ON tp.id = t.template_id
	LEFT JOIN users cu ON cu.id = t.created_by
	LEFT JOIN uploads up ON up.id = t.proof_upload_id`
}

func scanTask(r scanner) (*Task, error) {
	var (
		t                Task
		catID, catName   string
		tmplID, tmplName string
		cbID, cbName     string
	)
	if err := r.Scan(&t.ID, &t.Number, &t.Title, &t.Description, &t.StoredStatus, &t.Status, &t.Source,
		&catID, &catName, &t.Date, &t.PenID, &t.BlockID, &t.PIC.ID, &t.PIC.Name,
		&t.StartedAt, &t.CompletedAt, &t.IsOnTime, &tmplID, &tmplName, &cbID, &cbName,
		&t.CompletionNote, &t.proofUpload, &t.proofKey, &t.Version, &t.IsMine); err != nil {
		return nil, err
	}
	if catID != "" {
		t.Category = &Ref{ID: catID, Name: catName}
	}
	if tmplID != "" {
		t.Template = &Ref{ID: tmplID, Name: tmplName}
	}
	if cbID != "" {
		t.CreatedBy = &Ref{ID: cbID, Name: cbName}
	}
	return &t, nil
}

// TaskActions menggabungkan izin × syarat pelaku × status (kontrak §5.6). Urutan baku daftar aksi.
func TaskActions(p *auth.Principal, stored, derived string, mine bool) []string {
	acts := []string{}
	if !p.Can(PermTaskManage) {
		return acts
	}
	mgr := IsTeamManager(p)
	working := derived == TaskNotStarted || derived == TaskInProgress || derived == TaskOverdue || derived == TaskRejected
	if mgr && working {
		acts = append(acts, "edit")
	}
	if (mine || mgr) && (stored == TaskNotStarted || stored == TaskRejected) {
		acts = append(acts, "start")
	}
	if (mine || mgr) && working {
		acts = append(acts, "complete")
	}
	if mgr && stored == TaskCompleted {
		acts = append(acts, "verify", "reject")
	}
	if mgr && stored != TaskVerified && stored != TaskCancelled {
		acts = append(acts, "cancel")
	}
	if mgr && (stored == TaskCompleted || stored == TaskVerified || stored == TaskCancelled) {
		acts = append(acts, "reopen")
	}
	return acts
}

func (s *Service) fillTasks(ctx context.Context, p *auth.Principal, tasks ...*Task) error {
	var pls []*Place
	for _, t := range tasks {
		t.Actions = TaskActions(p, t.StoredStatus, t.Status, t.IsMine)
		pls = append(pls, &Place{PenID: t.PenID, BlockID: t.BlockID})
	}
	if err := s.fillPlaces(ctx, p.FarmID, pls...); err != nil {
		return err
	}
	for i, t := range tasks {
		t.PenName, t.BlockName = pls[i].PenName, pls[i].BlockName
		if t.proofUpload != "" {
			u, err := s.files.SignedURL(ctx, t.proofUpload, t.proofKey, 5*time.Minute)
			if err != nil {
				return err
			}
			t.ProofURL = u
		}
	}
	return nil
}

// ListTasks — task.List.
func (s *Service) ListTasks(ctx context.Context, p *auth.Principal, f TaskFilter) (items []Task, total int, sum TaskSummary, err error) {
	for _, id := range []string{f.CategoryID, f.PenID, f.EmployeeID} {
		if id != "" && !IsUUID(id) {
			return nil, 0, sum, apperr.BadRequest("Parameter berisi ID yang tidak valid.")
		}
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.d.Q(ctx)
		today := s.today()
		scope := f.Scope
		if scope == "" {
			scope = "all"
			if p.EmployeeID != "" && !IsTeamManager(p) {
				scope = "mine"
			}
		}
		me := nz(p.EmployeeID)
		conds := func(b *qb, todayPH string) string {
			c := []string{"t.farm_id = " + b.arg(p.FarmID)}
			d := derivedSQL(todayPH)
			switch {
			case len(f.Statuses) > 0:
				c = append(c, d+" = ANY("+b.arg(f.Statuses)+"::text[])")
			case f.StatusGroup == "open":
				c = append(c, d+" IN ('overdue', 'rejected', 'in_progress', 'not_started')")
			case f.StatusGroup == "overdue":
				c = append(c, d+" = 'overdue'")
			case f.StatusGroup == "done":
				c = append(c, "t.status IN ('completed', 'verified')")
			}
			if f.From != "" {
				c = append(c, "t.task_date >= "+b.arg(f.From)+"::date")
			}
			if f.To != "" {
				c = append(c, "t.task_date <= "+b.arg(f.To)+"::date")
			}
			if f.CategoryID != "" {
				c = append(c, "t.category_id = "+b.arg(f.CategoryID))
			}
			if f.PenID != "" {
				c = append(c, "t.pen_id = "+b.arg(f.PenID))
			}
			if f.EmployeeID != "" {
				c = append(c, "EXISTS (SELECT 1 FROM task_assignees ea WHERE ea.task_id = t.id AND ea.employee_id = "+b.arg(f.EmployeeID)+"::uuid)")
			} else if scope == "mine" {
				if p.EmployeeID == "" {
					c = append(c, "false") // tidak terhubung ke Data ABK: Tugas Saya selalu kosong
				} else {
					c = append(c, "EXISTS (SELECT 1 FROM task_assignees ma WHERE ma.task_id = t.id AND ma.employee_id = "+b.arg(p.EmployeeID)+"::uuid)")
				}
			}
			return strings.Join(c, " AND ")
		}
		cb := &qb{}
		ctodayPH := cb.arg(today)
		if err := q.QueryRow(ctx, `SELECT count(*) FROM tasks t WHERE `+ctodayPH+`::date IS NOT NULL AND `+conds(cb, ctodayPH), cb.args...).Scan(&total); err != nil {
			return err
		}
		lb := &qb{}
		todayPH := lb.arg(today)
		mePH := lb.arg(me)
		where := conds(lb, todayPH)
		dir, cmp := "ASC", ">"
		if f.Desc {
			dir, cmp = "DESC", "<"
		}
		if f.After != nil {
			where += fmt.Sprintf(" AND (t.task_date, t.id::text) %s (%s::date, %s::text)", cmp, lb.arg(f.After.D), lb.arg(f.After.ID))
		}
		rows, err := q.Query(ctx, taskSelect(todayPH, mePH)+` WHERE `+where+
			` ORDER BY t.task_date `+dir+`, t.id::text `+dir+` LIMIT `+lb.arg(f.Limit+1), lb.args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			t, err := scanTask(rows)
			if err != nil {
				return err
			}
			items = append(items, *t)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Ringkasan bulan berjalan, seluruh tim (tidak mengikuti parameter).
		first, next := MonthBounds(MonthOf(s.now()))
		sb := &qb{}
		sToday := sb.arg(today)
		sFarm, sFrom, sTo := sb.arg(p.FarmID), sb.arg(first), sb.arg(next)
		d := derivedSQL(sToday)
		if err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE t.status <> 'cancelled'),
				count(*) FILTER (WHERE t.status IN ('completed', 'verified')),
				count(*) FILTER (WHERE `+d+` = 'overdue'),
				count(*) FILTER (WHERE `+d+` IN ('not_started', 'in_progress', 'rejected'))
			FROM tasks t WHERE t.farm_id = `+sFarm+` AND t.task_date >= `+sFrom+`::date AND t.task_date < `+sTo+`::date`, sb.args...).
			Scan(&sum.Total, &sum.Done, &sum.Overdue, &sum.NotDone); err != nil {
			return err
		}
		if p.EmployeeID != "" {
			mb := &qb{}
			mt := mb.arg(today)
			err := q.QueryRow(ctx, `SELECT count(*) FROM tasks t JOIN task_assignees ma ON ma.task_id = t.id AND ma.employee_id = `+mb.arg(p.EmployeeID)+`::uuid
				WHERE t.farm_id = `+mb.arg(p.FarmID)+` AND `+derivedSQL(mt)+` IN ('overdue', 'rejected', 'in_progress', 'not_started')`, mb.args...).Scan(&sum.MineOpen)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return items, total, sum, nil
}

// FillTaskList melengkapi nama kandang/blok dan aksi untuk butir daftar.
func (s *Service) FillTaskList(ctx context.Context, p *auth.Principal, items []Task) error {
	ptrs := make([]*Task, len(items))
	for i := range items {
		ptrs[i] = &items[i]
	}
	return s.fillTasks(ctx, p, ptrs...)
}

func (s *Service) getTask(ctx context.Context, p *auth.Principal, taskID string) (*Task, error) {
	if !IsUUID(taskID) {
		return nil, nil
	}
	b := &qb{}
	todayPH, mePH := b.arg(s.today()), b.arg(nz(p.EmployeeID))
	t, err := scanTask(s.d.Q(ctx).QueryRow(ctx, taskSelect(todayPH, mePH)+` WHERE t.farm_id = `+b.arg(p.FarmID)+` AND t.id = `+b.arg(taskID), b.args...))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return t, nil
}

// GetTask — task.Get (detail lengkap).
func (s *Service) GetTask(ctx context.Context, p *auth.Principal, taskID string) (*Task, error) {
	return s.detailOrNil(ctx, p, taskID)
}

func (s *Service) detailOrNil(ctx context.Context, p *auth.Principal, taskID string) (*Task, error) {
	var out *Task
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		t, err := s.getTask(ctx, p, taskID)
		if err != nil {
			return err
		}
		if t == nil {
			return nil
		}
		if err := s.loadTaskDetail(ctx, p, t); err != nil {
			return err
		}
		out = t
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	if out == nil {
		return nil, apperr.NotFound()
	}
	return out, nil
}

func (s *Service) loadTaskDetail(ctx context.Context, p *auth.Principal, t *Task) error {
	q := s.d.Q(ctx)
	rows, err := q.Query(ctx, `
		SELECT a.employee_id::text, e.name, coalesce(pl.shift, ''), a.role
		FROM task_assignees a JOIN employees e ON e.id = a.employee_id
		LEFT JOIN LATERAL (SELECT shift FROM employee_placements ep WHERE ep.employee_id = e.id AND ep.effective_date <= $2::date
			ORDER BY ep.effective_date DESC, ep.created_at DESC, ep.id DESC LIMIT 1) pl ON true
		WHERE a.task_id = $1 ORDER BY (a.role = 'primary') DESC, lower(e.name), e.id::text`, t.ID, s.today())
	if err != nil {
		return err
	}
	t.Assignees = []Assignee{}
	for rows.Next() {
		var a Assignee
		if err := rows.Scan(&a.EmployeeID, &a.Name, &a.Shift, &a.Role); err != nil {
			rows.Close()
			return err
		}
		t.Assignees = append(t.Assignees, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	erows, err := q.Query(ctx, `SELECT event, at, actor_name, coalesce(note, '') FROM task_events WHERE task_id = $1 ORDER BY at, id::text`, t.ID)
	if err != nil {
		return err
	}
	defer erows.Close()
	t.History = []TaskEvent{}
	for erows.Next() {
		var e TaskEvent
		if err := erows.Scan(&e.Event, &e.At, &e.ActorName, &e.Note); err != nil {
			return err
		}
		t.History = append(t.History, e)
	}
	if err := erows.Err(); err != nil {
		return err
	}
	last := func(event string) *TaskAction {
		for i := len(t.History) - 1; i >= 0; i-- {
			if t.History[i].Event == event {
				h := t.History[i]
				return &TaskAction{ByName: h.ActorName, At: h.At, Note: h.Note}
			}
		}
		return nil
	}
	switch t.StoredStatus {
	case TaskVerified:
		t.Verification = last(EventVerified)
	case TaskRejected:
		t.Rejection = last(EventRejected)
	case TaskCancelled:
		t.Cancellation = last(EventCancelled)
	}
	return s.fillTasks(ctx, p, t)
}

// --- buat / ubah ----------------------------------------------------------------------------

// TaskInput adalah isian Buat/Ubah Tugas.
type TaskInput struct {
	Source, TemplateID, Title, CategoryID, Date, PICEmployeeID, PenID, BlockID, Notes Opt[string]
	AssistantIDs                                                                      Opt[[]string]
}

type taskState struct {
	Source, TemplateID, Title, CategoryID, Date, PIC string
	Assistants                                       []string
	PenID, BlockID, Notes                            string
}

func (s *Service) activeEmployee(ctx context.Context, farmID, empID string) (bool, error) {
	if !IsUUID(empID) {
		return false, nil
	}
	var ok bool
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM employees WHERE id = $1 AND farm_id = $2 AND status = 'active')`, empID, farmID).Scan(&ok)
	return ok, err
}

// resolveTask menggabungkan isian ke state (cur) dan memvalidasi semuanya sekaligus (kontrak §5.6).
func (s *Service) resolveTask(ctx context.Context, p *auth.Principal, cur taskState, in TaskInput, create bool) (taskState, error) {
	var v apperr.Validation
	st := cur
	oldSource, oldTemplate := cur.Source, cur.TemplateID

	// Sumber.
	if create || in.Source.Set {
		if in.Source.Null || (in.Source.Value != SourceTemplate && in.Source.Value != SourceCustom) {
			v.Add("source", apperr.FieldInvalid, "Sumber pekerjaan tidak valid.")
			st.Source = ""
		} else {
			st.Source = in.Source.Value
		}
	}
	// Pasangan template_id ↔ title.
	titleIn := trimmed(in.Title.Value)
	switch st.Source {
	case SourceTemplate:
		if in.TemplateID.Set {
			st.TemplateID = ""
			if !in.TemplateID.Null {
				st.TemplateID = in.TemplateID.Value
			}
		} else if oldSource != SourceTemplate {
			st.TemplateID = ""
		}
		if in.Title.Set && !in.Title.Null && titleIn != "" {
			v.Add("title", apperr.FieldInvalid, "Nama tugas hanya diisi untuk tugas tulis sendiri.")
		}
		if st.TemplateID == "" {
			v.Add("template_id", apperr.FieldRequired, "Jobdesk wajib dipilih.")
		} else if st.TemplateID != oldTemplate || oldSource != SourceTemplate || create {
			var name, cat string
			ok := IsUUID(st.TemplateID)
			if ok {
				err := s.d.Q(ctx).QueryRow(ctx, `SELECT name, coalesce(category_id::text, '') FROM task_templates WHERE id = $1 AND farm_id = $2 AND is_active`,
					st.TemplateID, p.FarmID).Scan(&name, &cat)
				if err != nil {
					if !db.IsNoRows(err) {
						return st, internal(err)
					}
					ok = false
				}
			}
			if !ok {
				v.Add("template_id", apperr.FieldNotFound, "Jobdesk wajib dipilih.")
			} else {
				st.Title = name // disalin dari master saat dibuat/diganti
				if !in.CategoryID.Set {
					st.CategoryID = cat
				}
			}
		}
	case SourceCustom:
		if in.TemplateID.Set && !in.TemplateID.Null && in.TemplateID.Value != "" {
			v.Add("template_id", apperr.FieldInvalid, "Master tugas hanya untuk sumber Dari Master Tugas.")
		}
		st.TemplateID = ""
		if in.Title.Set || oldSource != SourceCustom {
			if in.Title.Null {
				titleIn = ""
			}
			st.Title = titleIn
		}
		switch {
		case st.Title == "":
			v.Add("title", apperr.FieldRequired, "Nama tugas wajib diisi.")
		case runeLen(st.Title) > maxTaskTitle:
			v.Add("title", apperr.FieldTooLong, "Nama tugas maksimal 80 karakter.")
		}
	}
	// Kategori.
	if in.CategoryID.Set {
		if in.CategoryID.Null || in.CategoryID.Value == "" {
			st.CategoryID = ""
		} else {
			ok := IsUUID(in.CategoryID.Value)
			if ok {
				if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM task_categories WHERE id = $1 AND farm_id = $2)`, in.CategoryID.Value, p.FarmID).Scan(&ok); err != nil {
					return st, internal(err)
				}
			}
			if !ok {
				v.Add("category_id", apperr.FieldNotFound, "Kategori tidak ditemukan.")
			} else {
				st.CategoryID = in.CategoryID.Value
			}
		}
	}
	// Tanggal.
	if create || in.Date.Set {
		if d, err := httpx.ParseDate(in.Date.Value); in.Date.Null || in.Date.Value == "" || err != nil {
			v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
		} else {
			st.Date = httpx.FormatDate(d)
		}
	}
	// PIC.
	if create || in.PICEmployeeID.Set {
		if in.PICEmployeeID.Null || in.PICEmployeeID.Value == "" {
			v.Add("pic_employee_id", apperr.FieldRequired, "PIC wajib dipilih.")
		} else if ok, err := s.activeEmployee(ctx, p.FarmID, in.PICEmployeeID.Value); err != nil {
			return st, internal(err)
		} else if !ok {
			v.Add("pic_employee_id", apperr.FieldNotFound, "PIC wajib dipilih.")
		} else {
			st.PIC = in.PICEmployeeID.Value
		}
	}
	// Petugas tambahan.
	if in.AssistantIDs.Set {
		st.Assistants = nil
		if !in.AssistantIDs.Null {
			st.Assistants = in.AssistantIDs.Value
		}
		if len(st.Assistants) > maxAssistants {
			v.Add("assistant_employee_ids", apperr.FieldInvalid, "Petugas tambahan tidak valid.")
		} else {
			seen := map[string]bool{}
			bad := false
			for _, a := range st.Assistants {
				if seen[a] || a == st.PIC {
					bad = true
					break
				}
				seen[a] = true
				ok, err := s.activeEmployee(ctx, p.FarmID, a)
				if err != nil {
					return st, internal(err)
				}
				if !ok {
					bad = true
					break
				}
			}
			if bad {
				v.Add("assistant_employee_ids", apperr.FieldInvalid, "Petugas tambahan tidak valid.")
			}
		}
	} else {
		for _, a := range st.Assistants {
			if a == st.PIC && in.PICEmployeeID.Set {
				v.Add("assistant_employee_ids", apperr.FieldInvalid, "Petugas tambahan tidak valid.")
				break
			}
		}
	}
	// Kandang & blok.
	penChanged, blockChanged, penErr := false, false, false
	if in.PenID.Set {
		penChanged = true
		if in.PenID.Null || in.PenID.Value == "" {
			st.PenID = ""
		} else if pen, err := s.lookupPen(ctx, p.FarmID, in.PenID.Value); err != nil {
			return st, internal(err)
		} else if pen == nil {
			v.Add("pen_id", apperr.FieldNotFound, "Kandang tidak ditemukan.")
			penErr = true
		} else {
			st.PenID = in.PenID.Value
		}
	}
	if in.BlockID.Set {
		blockChanged = true
		if in.BlockID.Null || in.BlockID.Value == "" {
			st.BlockID = ""
		} else {
			st.BlockID = in.BlockID.Value
		}
	}
	if st.BlockID != "" && (penChanged || blockChanged) && !penErr {
		if st.PenID == "" {
			v.Add("block_id", apperr.FieldInvalid, "Pilih kandang dahulu.")
		} else if blk, err := s.lookupBlock(ctx, p.FarmID, st.PenID, st.BlockID); err != nil {
			return st, internal(err)
		} else if blk == nil {
			v.Add("block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
		}
	}
	// Catatan.
	if in.Notes.Set {
		n := trimmed(in.Notes.Value)
		switch {
		case in.Notes.Null || n == "":
			st.Notes = ""
		case runeLen(n) > maxTaskNote:
			v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
		default:
			st.Notes = n
		}
	}
	return st, v.Err()
}

// CreateTask — task.Create. Syarat: task.manage (router) + pengelola tim. Dipanggil di dalam transaksi.
func (s *Service) CreateTask(ctx context.Context, p *auth.Principal, in TaskInput) (*Task, error) {
	if !IsTeamManager(p) {
		return nil, apperr.Forbidden()
	}
	st, err := s.resolveTask(ctx, p, taskState{}, in, true)
	if err != nil {
		return nil, err
	}
	d, _ := httpx.ParseDate(st.Date)
	q := s.d.Q(ctx)
	number, err := docseq.Next(ctx, q, p.FarmID, "TUGAS", d)
	if err != nil {
		return nil, internal(err)
	}
	now := s.now()
	tid := newID()
	if _, err := q.Exec(ctx, `INSERT INTO tasks (id, farm_id, number, title, description, source, template_id, category_id, task_date, pen_id, block_id,
			status, version, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::date, $10, $11, 'not_started', 1, $12, $13, $13)`,
		tid, p.FarmID, number, st.Title, nz(st.Notes), st.Source, nz(st.TemplateID), nz(st.CategoryID), st.Date, nz(st.PenID), nz(st.BlockID), p.UserID, now); err != nil {
		return nil, internal(err)
	}
	if err := s.writeAssignees(ctx, tid, st); err != nil {
		return nil, internal(err)
	}
	if err := s.addEvent(ctx, p, tid, EventCreated, "", now); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "task.create", EntityType: "task", EntityID: tid}); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, tid)
}

func (s *Service) writeAssignees(ctx context.Context, taskID string, st taskState) error {
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `DELETE FROM task_assignees WHERE task_id = $1`, taskID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO task_assignees (task_id, employee_id, role) VALUES ($1, $2, 'primary')`, taskID, st.PIC); err != nil {
		return err
	}
	for _, a := range st.Assistants {
		if _, err := q.Exec(ctx, `INSERT INTO task_assignees (task_id, employee_id, role) VALUES ($1, $2, 'assistant')`, taskID, a); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) addEvent(ctx context.Context, p *auth.Principal, taskID, event, note string, at time.Time) error {
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO task_events (id, farm_id, task_id, event, at, actor_user_id, actor_name, note) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		newID(), p.FarmID, taskID, event, at, p.UserID, p.Name, nz(note))
	return err
}

// lockTask mengunci baris tugas dan mengembalikan status tersimpan, tanggal, versi, dan keanggotaan petugas.
type lockedTask struct {
	ID, Stored, Date string
	Version          int
	Mine             bool
	Photo            string
}

func (s *Service) lockTask(ctx context.Context, p *auth.Principal, taskID string) (*lockedTask, error) {
	if !IsUUID(taskID) {
		return nil, apperr.NotFound()
	}
	var lt lockedTask
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT t.id::text, t.status, t.task_date::text, t.version, coalesce(t.proof_upload_id::text, ''),
			EXISTS (SELECT 1 FROM task_assignees a WHERE a.task_id = t.id AND a.employee_id = $3::uuid)
		FROM tasks t WHERE t.id = $1 AND t.farm_id = $2 FOR UPDATE OF t`, taskID, p.FarmID, nz(p.EmployeeID)).
		Scan(&lt.ID, &lt.Stored, &lt.Date, &lt.Version, &lt.Photo, &lt.Mine)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return &lt, nil
}

func inStatuses(s string, set ...string) bool {
	for _, x := range set {
		if s == x {
			return true
		}
	}
	return false
}

// UpdateTask — task.Update. Syarat: task.manage + pengelola tim.
func (s *Service) UpdateTask(ctx context.Context, p *auth.Principal, taskID string, version int, in TaskInput) (*Task, error) {
	if !IsTeamManager(p) {
		return nil, apperr.Forbidden()
	}
	lt, err := s.lockTask(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if !inStatuses(lt.Stored, TaskNotStarted, TaskInProgress, TaskRejected) {
		return nil, apperr.StateConflict("Tugas dengan status ini tidak dapat diubah.")
	}
	if lt.Version != version {
		return nil, apperr.StaleVersion()
	}
	cur, err := s.currentTaskState(ctx, lt.ID)
	if err != nil {
		return nil, internal(err)
	}
	st, err := s.resolveTask(ctx, p, cur, in, false)
	if err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	tag, err := q.Exec(ctx, `UPDATE tasks SET title = $4, description = $5, source = $6, template_id = $7, category_id = $8, task_date = $9::date,
			pen_id = $10, block_id = $11, version = version + 1, updated_at = $12
		WHERE id = $1 AND farm_id = $2 AND version = $3`,
		lt.ID, p.FarmID, version, st.Title, nz(st.Notes), st.Source, nz(st.TemplateID), nz(st.CategoryID), st.Date, nz(st.PenID), nz(st.BlockID), s.now())
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := s.writeAssignees(ctx, lt.ID, st); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "task.update", EntityType: "task", EntityID: lt.ID}); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

func (s *Service) currentTaskState(ctx context.Context, taskID string) (taskState, error) {
	var st taskState
	q := s.d.Q(ctx)
	err := q.QueryRow(ctx, `SELECT source, coalesce(template_id::text, ''), title, coalesce(category_id::text, ''), task_date::text,
			coalesce(pen_id::text, ''), coalesce(block_id::text, ''), coalesce(description, '')
		FROM tasks WHERE id = $1`, taskID).Scan(&st.Source, &st.TemplateID, &st.Title, &st.CategoryID, &st.Date, &st.PenID, &st.BlockID, &st.Notes)
	if err != nil {
		return st, err
	}
	rows, err := q.Query(ctx, `SELECT employee_id::text, role FROM task_assignees WHERE task_id = $1 ORDER BY employee_id::text`, taskID)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, role string
		if err := rows.Scan(&id, &role); err != nil {
			return st, err
		}
		if role == RolePrimary {
			st.PIC = id
		} else {
			st.Assistants = append(st.Assistants, id)
		}
	}
	return st, rows.Err()
}

// --- aksi status -----------------------------------------------------------------------------

// transition menerapkan perubahan status + riwayat + audit dalam transaksi permintaan.
func (s *Service) transition(ctx context.Context, p *auth.Principal, lt *lockedTask, event, status, note string, set string, args ...any) error {
	now := s.now()
	q := s.d.Q(ctx)
	// $1 id, $2 status, $3 now; argumen tambahan mulai $4.
	all := append([]any{lt.ID, status, now}, args...)
	if _, err := q.Exec(ctx, `UPDATE tasks SET status = $2, updated_at = $3, version = version + 1`+set+` WHERE id = $1`, all...); err != nil {
		return err
	}
	if err := s.addEvent(ctx, p, lt.ID, event, note, now); err != nil {
		return err
	}
	return audit.Write(ctx, q, audit.Entry{Action: "task." + event, EntityType: "task", EntityID: lt.ID})
}

// StartTask — task.Start.
func (s *Service) StartTask(ctx context.Context, p *auth.Principal, taskID string) (*Task, error) {
	lt, err := s.lockTask(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if !lt.Mine && !IsTeamManager(p) {
		return nil, apperr.Forbidden()
	}
	if !inStatuses(lt.Stored, TaskNotStarted, TaskRejected) {
		return nil, stateConflictTask()
	}
	if err := s.transition(ctx, p, lt, EventStarted, TaskInProgress, "", `, started_at = $3`); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

// CompleteInput adalah isian Tandai Selesai.
type CompleteInput struct {
	PhotoUploadID Opt[string]
	Note          Opt[string]
}

// CompleteTask — task.Complete.
func (s *Service) CompleteTask(ctx context.Context, p *auth.Principal, taskID string, in CompleteInput) (*Task, error) {
	lt, err := s.lockTask(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if !lt.Mine && !IsTeamManager(p) {
		return nil, apperr.Forbidden()
	}
	if !inStatuses(lt.Stored, TaskNotStarted, TaskInProgress, TaskRejected) {
		return nil, stateConflictTask()
	}
	var v apperr.Validation
	note := ""
	if in.Note.Set && !in.Note.Null {
		note = trimmed(in.Note.Value)
		if runeLen(note) > maxTaskNote {
			v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
		}
	}
	photo := ""
	if in.PhotoUploadID.Set && !in.PhotoUploadID.Null {
		photo = in.PhotoUploadID.Value
	}
	switch {
	case photo != "":
		ok, err := s.claimUpload(ctx, p, photo, "task_proof")
		if err != nil {
			return nil, internal(err)
		}
		if !ok {
			v.Add("photo_upload_id", apperr.FieldNotFound, "Foto tidak ditemukan. Ambil ulang foto.")
		}
	case s.cfg.RequireProofPhoto:
		v.Add("photo_upload_id", apperr.FieldRequired, "Foto bukti wajib diisi sebelum tugas dapat diselesaikan.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	now := s.now()
	onTime := Today(now) <= lt.Date
	// $4 is_on_time, $5 catatan, $6 foto (NULL = tidak berubah).
	if err := s.transition(ctx, p, lt, EventCompleted, TaskCompleted, note,
		`, completed_at = $3, started_at = coalesce(started_at, $3), is_on_time = $4, completion_note = $5, proof_upload_id = coalesce($6::uuid, proof_upload_id)`,
		onTime, nz(note), nz(photo)); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

func (s *Service) managerOnly(ctx context.Context, p *auth.Principal, taskID string) (*lockedTask, error) {
	lt, err := s.lockTask(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if !IsTeamManager(p) {
		return nil, apperr.Forbidden()
	}
	return lt, nil
}

// VerifyTask — task.Verify.
func (s *Service) VerifyTask(ctx context.Context, p *auth.Principal, taskID string, note Opt[string]) (*Task, error) {
	lt, err := s.managerOnly(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if lt.Stored != TaskCompleted {
		return nil, stateConflictTask()
	}
	n := ""
	if note.Set && !note.Null {
		n = trimmed(note.Value)
	}
	if runeLen(n) > maxTaskNote {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "note", Code: apperr.FieldTooLong, Message: "Catatan maksimal 500 karakter."})
	}
	if err := s.transition(ctx, p, lt, EventVerified, TaskVerified, n, ``); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

// RejectTask — task.Reject.
func (s *Service) RejectTask(ctx context.Context, p *auth.Principal, taskID, note string) (*Task, error) {
	lt, err := s.managerOnly(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if lt.Stored != TaskCompleted {
		return nil, stateConflictTask()
	}
	n := trimmed(note)
	if n == "" || runeLen(n) > maxReason {
		msg := "Catatan perbaikan wajib diisi."
		code := apperr.FieldRequired
		if n != "" {
			msg, code = "Catatan perbaikan maksimal 500 karakter.", apperr.FieldTooLong
		}
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.", apperr.Field{Field: "note", Code: code, Message: msg})
	}
	if err := s.transition(ctx, p, lt, EventRejected, TaskRejected, n, `, completed_at = NULL, is_on_time = NULL`); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

// CancelTask — task.Cancel.
func (s *Service) CancelTask(ctx context.Context, p *auth.Principal, taskID, reason string) (*Task, error) {
	lt, err := s.managerOnly(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if lt.Stored == TaskVerified || lt.Stored == TaskCancelled {
		return nil, stateConflictTask()
	}
	n := trimmed(reason)
	if n == "" || runeLen(n) > maxReason {
		msg := "Alasan wajib diisi."
		code := apperr.FieldRequired
		if n != "" {
			msg, code = "Alasan maksimal 500 karakter.", apperr.FieldTooLong
		}
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.", apperr.Field{Field: "reason", Code: code, Message: msg})
	}
	if err := s.transition(ctx, p, lt, EventCancelled, TaskCancelled, n, ``); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}

// ReopenTask — task.Reopen.
func (s *Service) ReopenTask(ctx context.Context, p *auth.Principal, taskID string) (*Task, error) {
	lt, err := s.managerOnly(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	if !inStatuses(lt.Stored, TaskCompleted, TaskVerified, TaskCancelled) {
		return nil, stateConflictTask()
	}
	if err := s.transition(ctx, p, lt, EventReopened, TaskNotStarted, "", `, started_at = NULL, completed_at = NULL, is_on_time = NULL`); err != nil {
		return nil, internal(err)
	}
	return s.detailOrNil(ctx, p, lt.ID)
}
