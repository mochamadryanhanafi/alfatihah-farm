// Package tim adalah modul Tim Kandang: Data ABK, Tugas, Perpindahan ABK, Performa ABK, dan Gaji
// (AFMS-701 s.d. AFMS-712). Kontrak: docs/endpoints/06-keuangan-tim-laporan.md §4.5–4.9 dan §5.5–5.9 (+ §5.11 lookup).
//
// Susunan: tim.go (tipe & aturan murni) · ports.go (port ke domain lain) · store_*.go (SQL) ·
// service_*.go (aturan bisnis) · handler_*.go (HTTP + DTO).
//
// Tanggal kalender farm disimpan/dibawa sebagai string "YYYY-MM-DD" (Asia/Jakarta); waktu kejadian sebagai time.Time.
package tim

import (
	"regexp"
	"strings"
	"time"

	"afms-api/internal/platform/httpx"
)

// Izin yang dipakai modul ini.
const (
	PermEmployeeView   = "employee.view"
	PermEmployeeManage = "employee.manage"
	PermTaskView       = "task.view"
	PermTaskManage     = "task.manage"
	PermPerformView    = "performance.view"
	PermPerformManage  = "performance.manage"
	PermPayrollView    = "payroll.view"
	PermPayrollManage  = "payroll.manage"
)

// Enum employee_status.
const (
	EmployeeActive   = "active"
	EmployeeInactive = "inactive"
)

// Enum shift.
const (
	ShiftMorning   = "morning"
	ShiftAfternoon = "afternoon"
	ShiftNight     = "night"
)

var shiftLabel = map[string]string{ShiftMorning: "Pagi", ShiftAfternoon: "Siang", ShiftNight: "Malam"}

// ValidShift melaporkan apakah s nilai enum shift.
func ValidShift(s string) bool { _, ok := shiftLabel[s]; return ok }

// Enum task_status (Overdue adalah status turunan, tidak disimpan).
const (
	TaskNotStarted = "not_started"
	TaskInProgress = "in_progress"
	TaskOverdue    = "overdue"
	TaskRejected   = "rejected"
	TaskCompleted  = "completed"
	TaskVerified   = "verified"
	TaskCancelled  = "cancelled"
)

var taskStatuses = map[string]bool{
	TaskNotStarted: true, TaskInProgress: true, TaskOverdue: true, TaskRejected: true,
	TaskCompleted: true, TaskVerified: true, TaskCancelled: true,
}

// Enum task_source, task_assignee_role, task_event.
const (
	SourceTemplate = "template"
	SourceCustom   = "custom"

	RolePrimary   = "primary"
	RoleAssistant = "assistant"

	EventCreated   = "created"
	EventStarted   = "started"
	EventCompleted = "completed"
	EventVerified  = "verified"
	EventRejected  = "rejected"
	EventCancelled = "cancelled"
	EventReopened  = "reopened"
)

// Enum staff_transfer_type.
const (
	TransferPen         = "pen"
	TransferBlock       = "block"
	TransferShift       = "shift"
	TransferCombination = "combination"
	TransferEntry       = "entry"
)

// Enum payroll_status & payroll_payment_method.
const (
	PayrollDraft    = "draft"
	PayrollApproved = "approved"
	PayrollPaid     = "paid"

	PayTransfer = "transfer"
	PayCash     = "cash"
)

// Batas isian (asumsi ⚠ kontrak §6 no. 22).
const (
	maxName         = 100
	maxEmployeeNote = 500
	maxTaskTitle    = 80
	maxTaskNote     = 500
	maxAssistants   = 10
	maxReason       = 500
	maxPerfNote     = 1000
)

// Ref adalah rujukan ringkas {id, name}.
type Ref struct {
	ID   string
	Name string
}

// Place adalah penempatan/lokasi: kandang + blok (+ shift). Nama diisi service lewat port Places.
type Place struct {
	PenID     string
	PenName   string
	BlockID   string
	BlockName string
	Shift     string
	Since     string // tanggal efektif; hanya untuk penempatan saat ini
}

// Employee adalah satu ABK.
type Employee struct {
	ID          string
	Name        string
	Nickname    string
	PhotoURL    string
	PhotoUpload string // id unggahan foto; kosong = tanpa foto
	photoKey    string // storage_key unggahan (untuk URL bertanda tangan)
	Status      string
	Position    *Ref
	Placement   *Place
	HasLogin    bool
	Phone       string
	JoinDate    string
	Notes       string
	Base        int64
	Incentive   int64
	Deduction   int64
	Version     int
}

// DisplayName = nama panggilan, bila kosong kata pertama nama.
func (e *Employee) DisplayName() string { return displayName(e.Name, e.Nickname) }

func displayName(name, nick string) string {
	if nick != "" {
		return nick
	}
	if i := strings.IndexByte(name, ' '); i > 0 {
		return name[:i]
	}
	return name
}

var phoneRe = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

// NormalizePhone membuang pemisah "-" dan spasi; ok=false bila bukan 8–15 digit.
func NormalizePhone(s string) (string, bool) {
	r := strings.NewReplacer("-", "", " ", "")
	n := r.Replace(strings.TrimSpace(s))
	return n, phoneRe.MatchString(n)
}

var monthRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// ValidMonth melaporkan apakah s berbentuk YYYY-MM sah.
func ValidMonth(s string) bool { return monthRe.MatchString(s) }

// MonthBounds mengembalikan tanggal pertama bulan dan tanggal pertama bulan berikutnya (string).
func MonthBounds(month string) (first, next string) {
	t, _ := time.Parse("2006-01", month)
	return t.Format("2006-01-02"), t.AddDate(0, 1, 0).Format("2006-01-02")
}

// Today mengembalikan tanggal kalender farm (Asia/Jakarta) dari waktu t.
func Today(t time.Time) string { return t.In(httpx.Jakarta).Format("2006-01-02") }

// MonthOf mengembalikan YYYY-MM tanggal kalender farm dari waktu t.
func MonthOf(t time.Time) string { return t.In(httpx.Jakarta).Format("2006-01") }

// DeriveStatus menurunkan status yang ditampilkan: tugas not_started/in_progress yang tanggalnya
// sudah lewat (kalender farm) menjadi overdue; rejected tetap rejected.
func DeriveStatus(stored, taskDate, today string) string {
	if (stored == TaskNotStarted || stored == TaskInProgress) && taskDate < today {
		return TaskOverdue
	}
	return stored
}

// TransferType menentukan jenis perpindahan dari selisih asal–tujuan (kontrak §5.7). from == nil → entry.
func TransferType(from *Place, to Place) string {
	if from == nil {
		return TransferEntry
	}
	penChanged := from.PenID != to.PenID
	blockChanged := from.BlockID != to.BlockID
	shiftChanged := from.Shift != to.Shift
	switch {
	case (penChanged || blockChanged) && shiftChanged:
		return TransferCombination
	case penChanged:
		return TransferPen
	case blockChanged:
		return TransferBlock
	default:
		return TransferShift
	}
}

// SamePlacement melaporkan apakah kandang, blok, dan shift tujuan sama persis dengan asal.
func SamePlacement(from *Place, to Place) bool {
	return from != nil && from.PenID == to.PenID && from.BlockID == to.BlockID && from.Shift == to.Shift
}

// Bobot KPI performa (jumlah 100). Bobot contoh artboard (40/25/25) tidak berjumlah 100; dipakai 40/30/30
// (sama dengan dummy-data). Lihat laporan: keputusan produk.
const (
	weightTaskCompletion = 40
	weightPunctuality    = 30
	weightAttendance     = 30
)

// KPI adalah satu baris RINCIAN SKOR.
type KPI struct {
	Key         string
	Weight      int
	Value       int // persen 0–100
	Points      int
	Numerator   int
	Denominator int
}

// PerfInput adalah masukan hitung skor satu ABK pada satu bulan.
type PerfInput struct {
	TaskTotal, TaskCompleted, OnTime int
	HasAttendance                    bool
	AttendancePresent                int
	AttendanceScheduled              int
}

// PerfResult adalah hasil hitung skor.
type PerfResult struct {
	Score             int
	Tone              string
	KPIs              []KPI
	AttendancePercent *float64
}

func pct(n, d int) int {
	if d <= 0 {
		return 0
	}
	return int(float64(n)*100/float64(d) + 0.5)
}

// ScorePerformance menghitung skor 0–100 dari tugas dan kehadiran. Poin tiap KPI dibulatkan, skor = jumlah
// poin diskalakan ke 100 atas bobot KPI yang berlaku. KPI yang tidak berlaku dihilangkan dan bobot sisanya
// diskalakan: Penyelesaian tugas bila tidak ada tugas, Ketepatan waktu bila belum ada tugas selesai,
// Kehadiran shift bila belum ada rekap. bonus_score catatan manajer TIDAK memengaruhi skor (rumus belum
// diputuskan produk; kontrak §6 no. 6).
func ScorePerformance(in PerfInput) PerfResult {
	var res PerfResult
	sumPoints, totalWeight := 0, 0
	add := func(key string, weight, num, den int) {
		k := KPI{Key: key, Weight: weight, Value: pct(num, den), Numerator: num, Denominator: den,
			Points: int(float64(weight)*float64(num)/float64(den) + 0.5)}
		sumPoints += k.Points
		totalWeight += weight
		res.KPIs = append(res.KPIs, k)
	}
	if in.TaskTotal > 0 {
		add("task_completion", weightTaskCompletion, in.TaskCompleted, in.TaskTotal)
	}
	if in.TaskCompleted > 0 {
		add("punctuality", weightPunctuality, in.OnTime, in.TaskCompleted)
	}
	if in.HasAttendance && in.AttendanceScheduled > 0 {
		add("shift_attendance", weightAttendance, in.AttendancePresent, in.AttendanceScheduled)
		p := float64(int(float64(in.AttendancePresent)*100/float64(in.AttendanceScheduled) + 0.5))
		res.AttendancePercent = &p
	}
	if totalWeight > 0 {
		res.Score = min(max((sumPoints*100+totalWeight/2)/totalWeight, 0), 100)
	}
	res.Tone = ScoreTone(res.Score)
	return res
}

// ScoreTone memetakan skor ke nada warna (ambang di server; klien tidak menetapkan).
func ScoreTone(score int) string {
	switch {
	case score >= 85:
		return "success"
	case score >= 70:
		return "warning"
	default:
		return "danger"
	}
}
