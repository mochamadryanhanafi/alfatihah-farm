package tim

import (
	"context"
	"sort"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
)

// perfRow adalah data mentah performa satu ABK pada satu bulan.
type perfRow struct {
	EmployeeID string
	Name       string
	Total      int // tugas bukan-batal tempat ABK menjadi PIC pada bulan itu
	Completed  int // completed + verified
	OnTime     int
	HasAtt     bool
	Present    int
	Scheduled  int
}

// HasData: bulan itu punya data bila ada tugas atau rekap kehadiran.
func (r perfRow) HasData() bool { return r.Total > 0 || r.HasAtt }

// Input mengubah baris mentah menjadi masukan hitung skor.
func (r perfRow) Input() PerfInput {
	return PerfInput{TaskTotal: r.Total, TaskCompleted: r.Completed, OnTime: r.OnTime,
		HasAttendance: r.HasAtt, AttendancePresent: r.Present, AttendanceScheduled: r.Scheduled}
}

// perfRows menghitung performa per ABK untuk satu bulan langsung dari tabel tugas + rekap kehadiran.
// empID kosong = semua ABK farm (hanya yang punya data bila !includeEmpty); empID terisi = satu ABK
// (satu baris walau tanpa data, atau nol baris bila ABK tidak ada di farm).
func (s *Service) perfRows(ctx context.Context, farmID, month, empID, _ string, onlyData bool) ([]perfRow, error) {
	first, next := MonthBounds(month)
	b := &qb{}
	farm, m, from, to := b.arg(farmID), b.arg(month), b.arg(first), b.arg(next)
	where := "e.farm_id = " + farm
	if empID != "" {
		if !IsUUID(empID) {
			return nil, nil
		}
		where += " AND e.id = " + b.arg(empID)
	}
	having := ""
	if onlyData && empID == "" {
		having = " HAVING count(t.id) FILTER (WHERE t.status <> 'cancelled') > 0 OR ps.employee_id IS NOT NULL"
	}
	rows, err := s.d.Q(ctx).Query(ctx, `
		SELECT e.id::text, e.name,
		       count(t.id) FILTER (WHERE t.status <> 'cancelled'),
		       count(t.id) FILTER (WHERE t.status IN ('completed', 'verified')),
		       count(t.id) FILTER (WHERE t.status IN ('completed', 'verified') AND t.is_on_time),
		       ps.employee_id IS NOT NULL, coalesce(ps.attendance_present, 0), coalesce(ps.attendance_scheduled, 0)
		FROM employees e
		LEFT JOIN performance_scores ps ON ps.farm_id = e.farm_id AND ps.employee_id = e.id AND ps.month = `+m+`
		LEFT JOIN task_assignees a ON a.employee_id = e.id AND a.role = 'primary'
		LEFT JOIN tasks t ON t.id = a.task_id AND t.farm_id = e.farm_id AND t.task_date >= `+from+`::date AND t.task_date < `+to+`::date
		WHERE `+where+`
		GROUP BY e.id, e.name, ps.employee_id, ps.attendance_present, ps.attendance_scheduled`+having, b.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []perfRow
	for rows.Next() {
		var r perfRow
		if err := rows.Scan(&r.EmployeeID, &r.Name, &r.Total, &r.Completed, &r.OnTime, &r.HasAtt, &r.Present, &r.Scheduled); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// availableMonths mengembalikan bulan yang punya data performa (terlama → terbaru). empID kosong = seluruh farm.
func (s *Service) availableMonths(ctx context.Context, farmID, empID string) ([]string, error) {
	current := MonthOf(s.now())
	b := &qb{}
	farm := b.arg(farmID)
	taskExtra, psExtra := "", ""
	if empID != "" {
		ph := b.arg(empID)
		taskExtra, psExtra = " AND a.employee_id = "+ph+"::uuid", " AND employee_id = "+ph+"::uuid"
	}
	rows, err := s.d.Q(ctx).Query(ctx, `
		SELECT DISTINCT m FROM (
			SELECT to_char(t.task_date, 'YYYY-MM') AS m FROM tasks t
			JOIN task_assignees a ON a.task_id = t.id AND a.role = 'primary'
			WHERE t.farm_id = `+farm+` AND t.status <> 'cancelled'`+taskExtra+`
			UNION ALL
			SELECT month FROM performance_scores WHERE farm_id = `+farm+psExtra+`
		) x ORDER BY m`, b.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		if m <= current { // bulan mendatang belum punya performa
			out = append(out, m)
		}
	}
	return out, rows.Err()
}

// PerfItem adalah satu baris daftar performa (PerformanceSummary).
type PerfItem struct {
	EmployeeID, EmployeeName, Month string
	Score                           int
	Tone                            string
	Completed, Total, OnTime        int
}

// PerfSummary adalah ringkasan daftar performa; agregat tim hanya terisi pada lingkup team.
type PerfSummary struct {
	Scope           string
	Month           string
	AvailableMonths []string
	TotalTasks      int
	CompletionPct   int
	OnTimePct       int
	AverageScore    int
}

// PerfCursor: posisi (offset) pada hasil terurut; daftar performa dihitung penuh lalu dipotong (jumlah ABK kecil).
type PerfCursor struct {
	Offset int `json:"o"`
}

func (s *Service) perfItem(r perfRow, month string) PerfItem {
	res := ScorePerformance(r.Input())
	return PerfItem{EmployeeID: r.EmployeeID, EmployeeName: r.Name, Month: month, Score: res.Score, Tone: res.Tone,
		Completed: r.Completed, Total: r.Total, OnTime: r.OnTime}
}

// effectiveMonth memilih bulan: parameter, atau bulan terbaru yang punya data, atau bulan berjalan.
func (s *Service) effectiveMonth(months []string, month string) string {
	if month != "" {
		return month
	}
	if len(months) > 0 {
		return months[len(months)-1]
	}
	return MonthOf(s.now())
}

// ListPerformance — performance.List.
func (s *Service) ListPerformance(ctx context.Context, p *auth.Principal, month, q, sortBy string, limit int, after *PerfCursor) (items []PerfItem, total int, sum PerfSummary, err error) {
	scope := PerformanceScope(p)
	if scope == "" {
		return nil, 0, sum, apperr.Forbidden()
	}
	if month != "" && !ValidMonth(month) {
		return nil, 0, sum, apperr.BadRequest("Parameter month harus berbentuk YYYY-MM.")
	}
	switch sortBy {
	case "", "-score", "score", "employee_name", "-employee_name":
	default:
		return nil, 0, sum, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	empID := ""
	if scope == ScopeSelf {
		empID = p.EmployeeID
	}
	err = s.d.InReadTx(ctx, func(ctx context.Context) error {
		months, err := s.availableMonths(ctx, p.FarmID, empID)
		if err != nil {
			return err
		}
		sum.Scope, sum.AvailableMonths = scope, months
		sum.Month = s.effectiveMonth(months, month)
		rows, err := s.perfRows(ctx, p.FarmID, sum.Month, empID, "", true)
		if err != nil {
			return err
		}
		var sc, tt, cc, oo int
		var all []PerfItem
		for _, r := range rows {
			if !r.HasData() {
				continue
			}
			it := s.perfItem(r, sum.Month)
			all = append(all, it)
			sc += it.Score
			tt += r.Total
			cc += r.Completed
			oo += r.OnTime
		}
		if scope == ScopeTeam && len(all) > 0 {
			sum.TotalTasks = tt
			sum.CompletionPct = pct(cc, tt)
			sum.OnTimePct = pct(oo, cc)
			sum.AverageScore = int(float64(sc)/float64(len(all)) + 0.5)
		}
		if qq := strings.ToLower(strings.TrimSpace(q)); qq != "" && scope == ScopeTeam {
			f := all[:0:0]
			for _, it := range all {
				if strings.Contains(strings.ToLower(it.EmployeeName), qq) {
					f = append(f, it)
				}
			}
			all = f
		}
		sort.SliceStable(all, func(i, j int) bool {
			a, b := all[i], all[j]
			switch sortBy {
			case "score":
				if a.Score != b.Score {
					return a.Score < b.Score
				}
			case "employee_name":
				return strings.ToLower(a.EmployeeName) < strings.ToLower(b.EmployeeName)
			case "-employee_name":
				return strings.ToLower(a.EmployeeName) > strings.ToLower(b.EmployeeName)
			default: // -score
				if a.Score != b.Score {
					return a.Score > b.Score
				}
			}
			return strings.ToLower(a.EmployeeName) < strings.ToLower(b.EmployeeName)
		})
		total = len(all)
		off := 0
		if after != nil && after.Offset > 0 {
			off = min(after.Offset, len(all))
		}
		end := min(off+limit, len(all))
		items = all[off:end]
		return nil
	})
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	return items, total, sum, nil
}

// PerfNote adalah catatan manajer.
type PerfNote struct {
	ID         string
	Note       string
	BonusScore *int
	AuthorName string
	CreatedAt  time.Time
}

// PerfDetail adalah PerformanceDetail.
type PerfDetail struct {
	PerfItem
	AttendancePercent *float64
	KPIs              []KPI
	Notes             []PerfNote
	ShowNotes         bool
	Actions           []string
}

// GetPerformance — performance.Get. {id} = employee_id.
func (s *Service) GetPerformance(ctx context.Context, p *auth.Principal, empID, month string) (*PerfDetail, error) {
	scope := PerformanceScope(p)
	if scope == "" {
		return nil, apperr.Forbidden()
	}
	if month != "" && !ValidMonth(month) {
		return nil, apperr.BadRequest("Parameter month harus berbentuk YYYY-MM.")
	}
	if scope == ScopeSelf && empID != p.EmployeeID {
		return nil, apperr.NotFound() // tidak membocorkan keberadaan ABK lain
	}
	var out *PerfDetail
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		scopeEmp := ""
		if scope == ScopeSelf {
			scopeEmp = p.EmployeeID
		}
		months, err := s.availableMonths(ctx, p.FarmID, scopeEmp)
		if err != nil {
			return err
		}
		m := s.effectiveMonth(months, month)
		d, err := s.perfDetail(ctx, p, empID, m)
		if err != nil {
			return err
		}
		out = d
		return nil
	})
	if err != nil {
		if ae, ok := err.(*apperr.Error); ok {
			return nil, ae
		}
		return nil, internal(err)
	}
	return out, nil
}

// perfDetail membangun PerformanceDetail; apperr.NotFound bila ABK/bulan tidak punya data.
func (s *Service) perfDetail(ctx context.Context, p *auth.Principal, empID, month string) (*PerfDetail, error) {
	rows, err := s.perfRows(ctx, p.FarmID, month, empID, "", false)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 || !rows[0].HasData() {
		return nil, apperr.NotFound()
	}
	r := rows[0]
	res := ScorePerformance(r.Input())
	d := &PerfDetail{PerfItem: s.perfItem(r, month), AttendancePercent: res.AttendancePercent, KPIs: res.KPIs, Actions: []string{}}
	if p.Can(PermPerformManage) {
		d.ShowNotes = true
		d.Actions = append(d.Actions, "add_note")
		nrows, err := s.d.Q(ctx).Query(ctx, `SELECT id::text, coalesce(note, ''), bonus_score, author_name, created_at FROM performance_notes
			WHERE farm_id = $1 AND employee_id = $2 AND month = $3 ORDER BY created_at DESC, id::text DESC`, p.FarmID, empID, month)
		if err != nil {
			return nil, err
		}
		defer nrows.Close()
		d.Notes = []PerfNote{}
		for nrows.Next() {
			var n PerfNote
			if err := nrows.Scan(&n.ID, &n.Note, &n.BonusScore, &n.AuthorName, &n.CreatedAt); err != nil {
				return nil, err
			}
			d.Notes = append(d.Notes, n)
		}
		if err := nrows.Err(); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// NoteInput adalah isian catatan manajer.
type NoteInput struct {
	Month      string
	Note       Opt[string]
	BonusScore *int
}

// CreatePerformanceNote — performance.CreateNote. Dipanggil di dalam transaksi permintaan.
func (s *Service) CreatePerformanceNote(ctx context.Context, p *auth.Principal, empID string, in NoteInput) (*PerfDetail, error) {
	if !IsUUID(empID) {
		return nil, apperr.NotFound()
	}
	var exists bool
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM employees WHERE id = $1 AND farm_id = $2)`, empID, p.FarmID).Scan(&exists); err != nil {
		return nil, internal(err)
	}
	if !exists {
		return nil, apperr.NotFound()
	}
	var v apperr.Validation
	note := trimmed(in.Note.Value)
	hasNote := in.Note.Set && !in.Note.Null && note != ""
	if hasNote && runeLen(note) > maxPerfNote {
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 1000 karakter.")
	}
	if in.BonusScore != nil && (*in.BonusScore < 0 || *in.BonusScore > 100) {
		v.Add("bonus_score", apperr.FieldOutOfRange, "Nilai harus antara 0 dan 100.")
	}
	if !hasNote && in.BonusScore == nil {
		v.Add("note", apperr.FieldRequired, "Isi catatan atau nilai tambahan.")
	}
	if !ValidMonth(in.Month) {
		v.Add("month", apperr.FieldInvalid, "Periode tidak valid.")
	} else {
		rows, err := s.perfRows(ctx, p.FarmID, in.Month, empID, "", false)
		if err != nil {
			return nil, internal(err)
		}
		if len(rows) != 1 || !rows[0].HasData() {
			v.Add("month", apperr.FieldInvalid, "Periode tidak valid.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	q := s.d.Q(ctx)
	nid := newID()
	if _, err := q.Exec(ctx, `INSERT INTO performance_notes (id, farm_id, employee_id, month, note, bonus_score, author_user_id, author_name, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		nid, p.FarmID, empID, in.Month, nz(note), in.BonusScore, p.UserID, p.Name, s.now()); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "performance_note.create", EntityType: "performance_note", EntityID: nid,
		Changes: map[string]any{"employee_id": empID, "month": in.Month}}); err != nil {
		return nil, internal(err)
	}
	d, err := s.perfDetail(ctx, p, empID, in.Month)
	if err != nil {
		if ae, ok := err.(*apperr.Error); ok {
			return nil, ae
		}
		return nil, internal(err)
	}
	return d, nil
}
