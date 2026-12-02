// Package laporan menjalankan Laporan (docs/endpoints/06-keuangan-tim-laporan.md §5.10): katalog 44 laporan, eksekusi
// laporan generik (kolom + baris + total + KPI) dan ekspor PDF/Excel/CSV.
//
// Modul ini adalah AGREGAT BACA-SALDO: ia hanya SELECT lintas tabel domain lain (skema final) dan tidak pernah menulis
// ke tabel domain lain. Kolom/KPI/total bertipe uang (💰) DIHILANGKAN dari kolom, sel, total, KPI, dan berkas ekspor
// bila peminta tak punya izin uang (finance.view; laporan gaji: payroll.view).
package laporan

import (
	"time"
)

// Izin.
const (
	PermView    = "report.view"
	PermMoney   = "finance.view"
	PermPayroll = "payroll.view"
	PermAudit   = "audit.view"
)

// Batas.
const (
	MaxDisplayRows = 500     // baris pertama yang dikirim GET /v1/reports/{id}
	MaxQueryRows   = 200_000 // di atas ini → 422 out_of_range (semua jalur)
	DefaultMaxPDF  = 3_000
)

// Enum report_group (urut tampil).
var Groups = []string{"livestock", "operations", "slaughter_warehouse", "sales_finance", "partner", "control"}

// Tipe kolom (report_column_type).
const (
	TText     = "text"
	TDate     = "date"
	TDateTime = "datetime"
	TInteger  = "integer"
	TNumber   = "number"
	TPercent  = "percent"
	TMoney    = "money"
	TWeight   = "weight"
	TBoolean  = "boolean"
	TStatus   = "status"
)

// Option adalah pilihan status kolom (label + nada).
type Option struct {
	Value string
	Label string
	Tone  string
}

// Column mendefinisikan satu kolom. Money = 💰 (dihilangkan bagi yang tak berizin).
type Column struct {
	Key     string
	Label   string
	Type    string
	Width   int
	Money   bool
	Options []Option // hanya untuk TStatus
}

// FilterOption adalah pilihan saringan bertipe select.
type FilterOption struct{ Value, Label string }

// FilterDef mendefinisikan satu saringan (report_filter_type: select | lookup | boolean).
type FilterDef struct {
	Key       string
	Label     string
	Type      string
	Lookup    string
	Options   []FilterOption
	Default   string
	DependsOn string
	Help      string
}

// KPI adalah satu kartu ringkasan.
type KPI struct {
	Key   string
	Label string
	Type  string
	Value any
	Sub   *string
	Tone  *string
	Money bool
}

// KPIDef menghitung KPI dari SELURUH baris (bukan hanya 500 pertama).
type KPIDef struct {
	Key   string
	Label string
	Type  string
	Money bool
	Calc  func(rows []Row) (value any, sub *string, tone *string)
}

// Def adalah definisi satu laporan (master di server).
type Def struct {
	ID          string
	Title       string
	Description string
	Group       string
	// Perms = izin TAMBAHAN di luar report.view (semua wajib). Laporan tak berizin tidak muncul di katalog.
	Perms []string
	// MoneyOnly = seluruh isi laporan rupiah: tidak muncul bagi yang tak punya MoneyPerm.
	MoneyOnly bool
	// MoneyPerm = izin pembuka kolom 💰 (bawaan finance.view; laporan gaji payroll.view).
	MoneyPerm string
	// Snapshot = laporan posisi (stok, piutang, …): periode tidak menyaring baris.
	Snapshot bool
	NoExport bool // true → can_export=false
	MaxPDF   int  // batas baris PDF (bawaan 3.000)

	Columns []Column
	Filters []FilterDef
	Totals  []string // key kolom yang dijumlahkan di baris Total
	KPIs    []KPIDef

	// SQL: $1 farm_id, $2 from (date|NULL), $3 to (date|NULL), $4 hari ini (date), $5… nilai saringan (text|NULL) urut Filters.
	// Kolom hasil harus berurutan sama dengan Columns.
	SQL string
	// Tone memberi nada sel per baris (kunci = key kolom).
	Tone func(r Row) map[string]string
}

func (d *Def) moneyPerm() string {
	if d.MoneyPerm != "" {
		return d.MoneyPerm
	}
	return PermMoney
}

func (d *Def) maxPDF() int {
	if d.MaxPDF > 0 {
		return d.MaxPDF
	}
	return DefaultMaxPDF
}

// Row membungkus satu baris hasil (sel sudah dikoersi menurut tipe kolom) agar Tone/KPI bisa membaca per key.
type Row struct {
	V     []any
	today string
	idx   map[string]int
}

func (r Row) at(k string) any {
	i, ok := r.idx[k]
	if !ok || i >= len(r.V) {
		return nil
	}
	return r.V[i]
}

// Int mengembalikan sel integer (0 bila null).
func (r Row) Int(k string) int64 {
	switch v := r.at(k).(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	}
	return 0
}

// Float mengembalikan sel numerik sebagai float64 (0 bila null).
func (r Row) Float(k string) float64 {
	switch v := r.at(k).(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

// Str mengembalikan sel teks ("" bila null).
func (r Row) Str(k string) string {
	if s, ok := r.at(k).(string); ok {
		return s
	}
	return ""
}

// Bool mengembalikan sel boolean (false bila null).
func (r Row) Bool(k string) bool {
	b, _ := r.at(k).(bool)
	return b
}

// Nil melaporkan sel null.
func (r Row) Nil(k string) bool { return r.at(k) == nil }

// Clock memberi waktu sekarang (injeksi untuk uji).
type Clock func() time.Time

// Range adalah rentang periode efektif; Valid=false untuk periode "all".
type Range struct {
	From, To time.Time
	Valid    bool
}

// RunParams adalah parameter eksekusi.
type RunParams struct {
	Period  string
	From    string
	To      string
	Filters map[string]string
}

// DaysUntil menghitung selisih hari dari hari ini ke tanggal pada sel k (negatif = sudah lewat).
func (r Row) DaysUntil(k string) (int, bool) {
	s, ok := r.at(k).(string)
	if !ok || len(s) < 10 || r.today == "" {
		return 0, false
	}
	t, err1 := time.Parse("2006-01-02", s[:10])
	n, err2 := time.Parse("2006-01-02", r.today)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return int(t.Sub(n).Hours() / 24), true
}
