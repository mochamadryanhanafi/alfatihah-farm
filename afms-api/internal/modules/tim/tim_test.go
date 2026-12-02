package tim

import (
	"context"
	"testing"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/rbac"
	"afms-api/internal/testdb"
)

func TestScorePerformance(t *testing.T) {
	cases := []struct {
		name  string
		in    PerfInput
		score int
		tone  string
		kpis  int
	}{
		{"semua KPI", PerfInput{TaskTotal: 5, TaskCompleted: 4, OnTime: 3, HasAttendance: true, AttendancePresent: 26, AttendanceScheduled: 27}, 84, "warning", 3},
		{"sempurna", PerfInput{TaskTotal: 1, TaskCompleted: 1, OnTime: 1, HasAttendance: true, AttendancePresent: 27, AttendanceScheduled: 27}, 100, "success", 3},
		{"tanpa tugas: hanya kehadiran", PerfInput{HasAttendance: true, AttendancePresent: 27, AttendanceScheduled: 27}, 100, "success", 1},
		{"tanpa kehadiran", PerfInput{TaskTotal: 4, TaskCompleted: 4, OnTime: 2}, 79, "warning", 2},
		{"tidak ada yang selesai", PerfInput{TaskTotal: 4, HasAttendance: true, AttendancePresent: 10, AttendanceScheduled: 10}, 43, "danger", 2},
		{"kosong", PerfInput{}, 0, "danger", 0},
	}
	for _, c := range cases {
		got := ScorePerformance(c.in)
		if got.Score != c.score || got.Tone != c.tone || len(got.KPIs) != c.kpis {
			t.Errorf("%s: dapat skor %d %s %d KPI, mau %d %s %d", c.name, got.Score, got.Tone, len(got.KPIs), c.score, c.tone, c.kpis)
		}
	}
	// Bobot KPI penuh berjumlah 100.
	if weightTaskCompletion+weightPunctuality+weightAttendance != 100 {
		t.Fatal("bobot KPI harus berjumlah 100")
	}
}

func TestTurunanDanJenis(t *testing.T) {
	for _, c := range []struct{ stored, date, today, want string }{
		{TaskNotStarted, "2026-11-12", "2026-11-13", TaskOverdue},
		{TaskInProgress, "2026-11-12", "2026-11-13", TaskOverdue},
		{TaskNotStarted, "2026-11-13", "2026-11-13", TaskNotStarted},
		{TaskRejected, "2026-11-01", "2026-11-13", TaskRejected}, // rejected tidak menjadi overdue
		{TaskCompleted, "2026-11-01", "2026-11-13", TaskCompleted},
	} {
		if got := DeriveStatus(c.stored, c.date, c.today); got != c.want {
			t.Errorf("DeriveStatus(%s,%s,%s)=%s mau %s", c.stored, c.date, c.today, got, c.want)
		}
	}
	a := &Place{PenID: "p1", BlockID: "b1", Shift: ShiftMorning}
	for _, c := range []struct {
		to   Place
		want string
	}{
		{Place{"p2", "", "b9", "", ShiftMorning, ""}, TransferPen},
		{Place{"p1", "", "b2", "", ShiftMorning, ""}, TransferBlock},
		{Place{"p1", "", "b1", "", ShiftNight, ""}, TransferShift},
		{Place{"p2", "", "b2", "", ShiftNight, ""}, TransferCombination},
		{Place{"p1", "", "b2", "", ShiftNight, ""}, TransferCombination},
	} {
		if got := TransferType(a, c.to); got != c.want {
			t.Errorf("TransferType(%+v)=%s mau %s", c.to, got, c.want)
		}
	}
	if TransferType(nil, Place{}) != TransferEntry {
		t.Error("tanpa asal = entry")
	}
	if !SamePlacement(a, *a) || SamePlacement(a, Place{PenID: "p1", BlockID: "b1", Shift: ShiftNight}) {
		t.Error("SamePlacement")
	}
}

func TestPhoneDanBulan(t *testing.T) {
	for in, want := range map[string]string{"0812-3456 7890": "081234567890", "+62 812 3456 789": "+628123456789"} {
		if got, ok := NormalizePhone(in); !ok || got != want {
			t.Errorf("NormalizePhone(%q)=%q,%v", in, got, ok)
		}
	}
	for _, bad := range []string{"123", "abc12345678", "1234567890123456", ""} {
		if _, ok := NormalizePhone(bad); ok {
			t.Errorf("NormalizePhone(%q) harus ditolak", bad)
		}
	}
	if !ValidMonth("2026-10") || ValidMonth("2026-13") || ValidMonth("2026-1") || ValidMonth("x") {
		t.Error("ValidMonth")
	}
	if f, n := MonthBounds("2026-12"); f != "2026-12-01" || n != "2027-01-01" {
		t.Errorf("MonthBounds %s %s", f, n)
	}
	// Tanggal kalender farm = Asia/Jakarta (UTC 18:00 sudah hari berikutnya di WIB).
	if got := Today(time.Date(2026, 11, 12, 18, 0, 0, 0, time.UTC)); got != "2026-11-13" {
		t.Errorf("Today=%s", got)
	}
}

func principalWith(perms ...string) *auth.Principal {
	return &auth.Principal{Permissions: rbac.NewSet(perms...)}
}

func TestTaskActionsMatrix(t *testing.T) {
	mgr := principalWith("task.*", "employee.*")
	abk := principalWith("task.manage", "task.view", "employee.view")
	viewer := principalWith("task.view")
	cases := []struct {
		name            string
		p               *auth.Principal
		stored, derived string
		mine            bool
		want            string
	}{
		{"mgr belum mulai", mgr, TaskNotStarted, TaskNotStarted, false, "edit,start,complete,cancel"},
		{"mgr overdue proses", mgr, TaskInProgress, TaskOverdue, false, "edit,complete,cancel"},
		{"mgr selesai", mgr, TaskCompleted, TaskCompleted, false, "verify,reject,cancel,reopen"},
		{"mgr diverifikasi", mgr, TaskVerified, TaskVerified, false, "reopen"},
		{"mgr dibatalkan", mgr, TaskCancelled, TaskCancelled, false, "reopen"},
		{"mgr ditolak", mgr, TaskRejected, TaskRejected, false, "edit,start,complete,cancel"},
		{"abk petugas", abk, TaskNotStarted, TaskOverdue, true, "start,complete"},
		{"abk bukan petugas", abk, TaskNotStarted, TaskNotStarted, false, ""},
		{"abk petugas selesai", abk, TaskCompleted, TaskCompleted, true, ""},
		{"tanpa task.manage", viewer, TaskNotStarted, TaskNotStarted, true, ""},
	}
	for _, c := range cases {
		got := ""
		for i, a := range TaskActions(c.p, c.stored, c.derived, c.mine) {
			if i > 0 {
				got += ","
			}
			got += a
		}
		if got != c.want {
			t.Errorf("%s: dapat %q mau %q", c.name, got, c.want)
		}
	}
}

func TestPerformanceScope(t *testing.T) {
	for _, c := range []struct {
		name string
		p    *auth.Principal
		want string
	}{
		{"manajer", principalWith("performance.*"), ScopeTeam},
		{"finance tak terhubung", principalWith("performance.view"), ScopeTeam},
		{"abk terhubung", func() *auth.Principal { p := principalWith("performance.view"); p.EmployeeID = "e1"; return p }(), ScopeSelf},
		{"tanpa izin", principalWith("task.view"), ""},
	} {
		if got := PerformanceScope(c.p); got != c.want {
			t.Errorf("%s: %q mau %q", c.name, got, c.want)
		}
	}
}

// --- layanan di atas PostgreSQL dengan port palsu ----------------------------------------------

type fakePlaces struct{ pens, blocks map[string]string } // id → nama; blok: id → "<pen>|nama"

func (f fakePlaces) Pen(_ context.Context, _, id string) (*Ref, error) {
	if n, ok := f.pens[id]; ok {
		return &Ref{ID: id, Name: n}, nil
	}
	return nil, nil
}

func (f fakePlaces) Block(_ context.Context, _, penID, id string) (*Ref, error) {
	if v, ok := f.blocks[id]; ok && len(v) > len(penID) && v[:len(penID)] == penID {
		return &Ref{ID: id, Name: v[len(penID)+1:]}, nil
	}
	return nil, nil
}

func (f fakePlaces) Names(_ context.Context, _ string, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if n, ok := f.pens[id]; ok {
			out[id] = n
		} else if v, ok := f.blocks[id]; ok {
			out[id] = v[37:]
		}
	}
	return out, nil
}

func (f fakePlaces) Search(context.Context, string, string) ([]string, error) { return nil, nil }

type fakeFiles struct{}

func (fakeFiles) SignedURL(_ context.Context, id, key string, ttl time.Duration) (string, error) {
	return "https://files.test/" + key + "?id=" + id + "&ttl=" + ttl.String(), nil
}

const (
	tFarm  = "01930000-0000-7000-8000-0000000f0001"
	tUser  = "01930000-0000-7000-8000-0000000f0002"
	tPen   = "01930000-0000-7000-8000-0000000f0101"
	tBlock = "01930000-0000-7000-8000-0000000f0201"
)

func newTestService(t *testing.T) (*Service, *db.DB, *auth.Principal) {
	t.Helper()
	d := testdb.New(t)
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO farms (id, name, short_name) VALUES ('` + tFarm + `', 'Farm Uji', 'Uji')`,
		`INSERT INTO users (id, name, display_name, email, password_hash) VALUES ('` + tUser + `', 'Manajer Uji', 'Manajer', 'm@uji.test', 'x')`,
	} {
		if _, err := d.Pool().Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	pl := fakePlaces{pens: map[string]string{tPen: "Kandang Uji"}, blocks: map[string]string{tBlock: tPen + "|Blok Uji"}}
	svc := NewService(d, pl, fakeFiles{}).WithClock(func() time.Time { return time.Date(2026, 11, 13, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600)) })
	p := &auth.Principal{UserID: tUser, Name: "Manajer Uji", FarmID: tFarm, Permissions: rbac.NewSet("*")}
	return svc, d, p
}

func inTx(t *testing.T, d *db.DB, fn func(ctx context.Context) error) error {
	t.Helper()
	return d.InTx(context.Background(), fn)
}

func TestServiceFotoBuktiWajibDanURL(t *testing.T) {
	svc, d, p := newTestService(t)
	svc.WithConfig(Config{RequireProofPhoto: true})
	ctx := context.Background()
	var empID, taskID string
	if err := inTx(t, d, func(ctx context.Context) error {
		e, err := svc.CreateEmployee(ctx, p, EmployeeInput{Name: Opt[string]{Set: true, Value: "Uji Satu"},
			Placement: &PlacementInput{PenID: tPen, BlockID: tBlock, Shift: ShiftMorning}})
		if err != nil {
			return err
		}
		empID = e.ID
		if e.Placement == nil || e.Placement.PenName != "Kandang Uji" || e.Placement.BlockName != "Blok Uji" {
			t.Errorf("nama penempatan lewat port: %+v", e.Placement)
		}
		tk, err := svc.CreateTask(ctx, p, TaskInput{Source: Opt[string]{Set: true, Value: SourceCustom}, Title: Opt[string]{Set: true, Value: "Tugas Uji"},
			Date: Opt[string]{Set: true, Value: "2026-11-13"}, PICEmployeeID: Opt[string]{Set: true, Value: empID}})
		if err != nil {
			return err
		}
		taskID = tk.ID
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// Tanpa foto saat farm mewajibkan → galat validasi dengan kalimat kontrak; transaksi dibatalkan.
	err := inTx(t, d, func(ctx context.Context) error {
		_, err := svc.CompleteTask(ctx, p, taskID, CompleteInput{})
		return err
	})
	ae, ok := err.(*apperr.Error)
	if !ok || ae.Code != apperr.CodeValidationFailed || len(ae.Fields) != 1 || ae.Fields[0].Message != "Foto bukti wajib diisi sebelum tugas dapat diselesaikan." {
		t.Fatalf("foto wajib: %v", err)
	}
	// Dengan foto: URL bertanda tangan dari port.
	if _, err := d.Pool().Exec(ctx, `INSERT INTO uploads (id, farm_id, user_id, purpose, content_type, size, storage_key) VALUES ('01930000-0000-7000-8000-0000000f0301', $1, $2, 'task_proof', 'image/jpeg', 1, 'bukti/1.jpg')`, tFarm, tUser); err != nil {
		t.Fatal(err)
	}
	var tk *Task
	if err := inTx(t, d, func(ctx context.Context) error {
		var err error
		tk, err = svc.CompleteTask(ctx, p, taskID, CompleteInput{PhotoUploadID: Opt[string]{Set: true, Value: "01930000-0000-7000-8000-0000000f0301"}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if tk.Status != TaskCompleted || tk.IsOnTime == nil || !*tk.IsOnTime || tk.ProofURL != "https://files.test/bukti/1.jpg?id=01930000-0000-7000-8000-0000000f0301&ttl=5m0s" {
		t.Fatalf("hasil: %+v", tk)
	}
	// started_at terisi = completed_at bila belum pernah dimulai.
	if tk.StartedAt == nil || tk.CompletedAt == nil || !tk.StartedAt.Equal(*tk.CompletedAt) {
		t.Fatalf("started_at = completed_at: %v %v", tk.StartedAt, tk.CompletedAt)
	}
}

func TestServiceTugasTerlambatDanKetepatan(t *testing.T) {
	svc, d, p := newTestService(t)
	var empID string
	if err := inTx(t, d, func(ctx context.Context) error {
		e, err := svc.CreateEmployee(ctx, p, EmployeeInput{Name: Opt[string]{Set: true, Value: "Uji Dua"}})
		empID = e.ID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var late *Task
	if err := inTx(t, d, func(ctx context.Context) error {
		var err error
		// Tanggal lampau diterima dan langsung berstatus overdue.
		late, err = svc.CreateTask(ctx, p, TaskInput{Source: Opt[string]{Set: true, Value: SourceCustom}, Title: Opt[string]{Set: true, Value: "Kemarin"},
			Date: Opt[string]{Set: true, Value: "2026-11-12"}, PICEmployeeID: Opt[string]{Set: true, Value: empID}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if late.Status != TaskOverdue || late.Number != "TUGAS-2026-11-0001" {
		t.Fatalf("overdue: %+v", late)
	}
	var done *Task
	if err := inTx(t, d, func(ctx context.Context) error {
		var err error
		done, err = svc.CompleteTask(ctx, p, late.ID, CompleteInput{})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if done.IsOnTime == nil || *done.IsOnTime {
		t.Fatalf("selesai setelah tanggal → tidak tepat waktu: %+v", done.IsOnTime)
	}
}

func TestServiceTransaksiBatalBilaGalat(t *testing.T) {
	svc, d, p := newTestService(t)
	err := inTx(t, d, func(ctx context.Context) error {
		if _, err := svc.CreateEmployee(ctx, p, EmployeeInput{Name: Opt[string]{Set: true, Value: "Sementara"}}); err != nil {
			return err
		}
		_, err := svc.CreateEmployee(ctx, p, EmployeeInput{}) // nama wajib → galat → seluruh transaksi batal
		return err
	})
	if err == nil {
		t.Fatal("harus galat")
	}
	var n int
	if err := d.Pool().QueryRow(context.Background(), `SELECT count(*) FROM employees`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("tidak boleh ada ABK tersimpan: %d %v", n, err)
	}
}
