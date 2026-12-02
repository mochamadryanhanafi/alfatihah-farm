// Package dashboard adalah modul AGREGAT BACA-SALDO: Dashboard web (GET /v1/dashboard, /v1/dashboard/trends),
// Scan & Trace (GET /v1/scan/identify, /v1/traces/{type}/{id}); kontrak docs/endpoints/07-web-admin.md §6.7–§6.8.
//
// Modul ini hanya MEMBACA tabel domain lain (skema final) dan tidak pernah menulis; perhitungan seluruhnya di server,
// setiap query berlingkup farm_id. Aturan uang: tanpa finance.view tidak ada satu pun rupiah yang keluar dari modul ini
// (blok finance, overdue_invoices, tren finance_monthly dihilangkan; notifikasi memakai message_plain; scan/trace
// memang tanpa field uang).
package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Kunci periode (kartu periode Dashboard).
const (
	PeriodToday     = "today"
	PeriodThisWeek  = "this_week"
	PeriodThisMonth = "this_month"
	PeriodThisYear  = "this_year"
	PeriodCustom    = "custom"
)

// Period adalah rentang tanggal kalender farm (Asia/Jakarta), kedua ujung inklusif.
type Period struct {
	Key      string
	From, To time.Time
}

// Filters adalah saringan panel Dashboard (farm = header X-Farm-Id, bukan query).
type Filters struct {
	Period Period
	// PenID, PartnerID, AnimalTypeID, CustomerID dan LivestockStatus kosong = tidak dipakai.
	PenID, PartnerID, AnimalTypeID, CustomerID, LivestockStatus string
}

var livestockStatuses = []string{"active", "dead", "sold_alive", "slaughtered", "exited"}
var livestockConditions = []string{"healthy", "sick", "weak", "nursing", "weaned", "adapting"}

// dayStart memotong waktu ke tanggal kalender farm (00:00 Asia/Jakarta).
func dayStart(t time.Time) time.Time {
	y, m, d := t.In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

func monthStart(t time.Time) time.Time {
	y, m, _ := t.In(httpx.Jakarta).Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, httpx.Jakarta)
}

func weekStart(today time.Time) time.Time {
	return today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7)) // Senin
}

// ResolvePeriod menerjemahkan query period/from/to; key kosong = this_month. today = tanggal farm hari ini.
func ResolvePeriod(key, fromS, toS string, today time.Time) (Period, error) {
	today = dayStart(today)
	switch key {
	case "", PeriodThisMonth:
		f := monthStart(today)
		return Period{PeriodThisMonth, f, f.AddDate(0, 1, -1)}, nil
	case PeriodToday:
		return Period{PeriodToday, today, today}, nil
	case PeriodThisWeek:
		f := weekStart(today)
		return Period{PeriodThisWeek, f, f.AddDate(0, 0, 6)}, nil
	case PeriodThisYear:
		f := time.Date(today.Year(), 1, 1, 0, 0, 0, 0, httpx.Jakarta)
		return Period{PeriodThisYear, f, time.Date(today.Year(), 12, 31, 0, 0, 0, 0, httpx.Jakarta)}, nil
	case PeriodCustom:
		from, err1 := httpx.ParseDate(fromS)
		to, err2 := httpx.ParseDate(toS)
		if err1 != nil || err2 != nil || to.Before(from) {
			return Period{}, apperr.BadRequest("Parameter from dan to wajib berformat YYYY-MM-DD dan from tidak boleh setelah to.")
		}
		return Period{PeriodCustom, from, to}, nil
	}
	return Period{}, apperr.BadRequest("Parameter period tidak dikenal.")
}

// Validate memeriksa bentuk saringan (UUID, enum).
func (f Filters) Validate() error {
	for _, c := range []struct{ name, v string }{{"pen_id", f.PenID}, {"partner_id", f.PartnerID}, {"animal_type_id", f.AnimalTypeID}, {"customer_id", f.CustomerID}} {
		if c.v != "" && !id.Valid(c.v) {
			return apperr.BadRequest(fmt.Sprintf("Parameter %s tidak valid.", c.name))
		}
	}
	if f.LivestockStatus != "" {
		ok := false
		for _, s := range livestockStatuses {
			ok = ok || s == f.LivestockStatus
		}
		if !ok {
			return apperr.BadRequest("Parameter livestock_status tidak dikenal.")
		}
	}
	return nil
}

// supplied melaporkan saringan yang diisi pengguna.
func (f Filters) supplied() map[string]bool {
	return map[string]bool{"pen_id": f.PenID != "", "partner_id": f.PartnerID != "", "animal_type_id": f.AnimalTypeID != "",
		"livestock_status": f.LivestockStatus != "", "customer_id": f.CustomerID != ""}
}

// qb merangkai argumen SQL berurutan.
type qb struct{ args []any }

func (b *qb) add(v any) string {
	b.args = append(b.args, v)
	return fmt.Sprintf("$%d", len(b.args))
}

// livestock menambahkan syarat saringan ternak pada alias tabel livestock. Bila skipStatus, status tak dipakai.
// animal_type_id dipetakan ke breed_id: skema belum punya "jenis ternak" selain ras (lihat laporan).
func (f Filters) livestock(b *qb, a string, skipStatus bool) string {
	var sb strings.Builder
	if f.PenID != "" {
		sb.WriteString(" AND " + a + ".pen_id = " + b.add(f.PenID) + "::uuid")
	}
	if f.PartnerID != "" {
		sb.WriteString(" AND " + a + ".partner_id = " + b.add(f.PartnerID) + "::uuid")
	}
	if f.AnimalTypeID != "" {
		sb.WriteString(" AND " + a + ".breed_id = " + b.add(f.AnimalTypeID) + "::uuid")
	}
	if f.LivestockStatus != "" && !skipStatus {
		sb.WriteString(" AND " + a + ".status = " + b.add(f.LivestockStatus))
	}
	return sb.String()
}

// percent1 menghitung persen dibulatkan 1 desimal; pembagi <= 0 → 0.
func percent1(num, den int64) float64 {
	if den <= 0 {
		return 0
	}
	return math.Round(float64(num)*1000/float64(den)) / 10
}

// ---------------------------------------------------------------------------------------------
// Bentuk respons Dashboard (§6.7)
// ---------------------------------------------------------------------------------------------

// Dashboard adalah isi `data` GET /v1/dashboard; blok tanpa izin bernilai nil (dihilangkan dari JSON).
// Operations dan SlaughterStore berupa map karena tiap field-nya punya izin sendiri.
type Dashboard struct {
	Meta            Meta             `json:"meta"`
	Population      *Population      `json:"population,omitempty"`
	Intakes         *Intakes         `json:"intakes,omitempty"`
	Conditions      *Conditions      `json:"conditions,omitempty"`
	Operations      map[string]any   `json:"operations,omitempty"`
	Finance         *FinanceBlock    `json:"finance,omitempty"`
	SlaughterStore  map[string]any   `json:"slaughter_storage,omitempty"`
	LatestAlerts    []Alert          `json:"latest_alerts"`
	OverdueInvoices *OverdueInvoices `json:"overdue_invoices,omitempty"`
}

// Meta memuat periode terpakai dan saringan yang dihormati tiap blok.
type Meta struct {
	Period         MetaPeriod          `json:"period"`
	FiltersHonored map[string][]string `json:"filters_honored"`
}

// MetaPeriod adalah periode terpakai.
type MetaPeriod struct {
	Key  string `json:"key"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Population: posisi saat ini + hitungan dalam periode (sold/slaughtered/exited/dead).
type Population struct {
	InStockCount          int  `json:"in_stock_count"`
	MaleCount             int  `json:"male_count"`
	FemaleCount           int  `json:"female_count"`
	ActiveCount           int  `json:"active_count"`
	ReadyToSlaughterCount *int `json:"ready_to_slaughter_count"`
	SickCount             int  `json:"sick_count"`
	QuarantinedCount      int  `json:"quarantined_count"`
	SoldCount             int  `json:"sold_count"`
	SlaughteredCount      int  `json:"slaughtered_count"`
	ExitedCount           int  `json:"exited_count"`
	DeadCount             int  `json:"dead_count"`
}

// IntakeWindow adalah ternak masuk pada satu jendela waktu.
type IntakeWindow struct {
	HeadCount     int   `json:"head_count"`
	InitialWeight int64 `json:"initial_weight_g"`
}

// TopSupplier adalah pemasok terbanyak bulan ini.
type TopSupplier struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	HeadCount int    `json:"head_count"`
}

// Intakes adalah blok ternak masuk.
type Intakes struct {
	Today       IntakeWindow `json:"today"`
	ThisWeek    IntakeWindow `json:"this_week"`
	ThisMonth   IntakeWindow `json:"this_month"`
	TopSupplier *TopSupplier `json:"top_supplier"`
}

// ConditionCount satu baris kondisi.
type ConditionCount struct {
	Condition string `json:"condition"`
	Count     int    `json:"count"`
}

// Conditions adalah blok kondisi ternak.
type Conditions struct {
	Items            []ConditionCount `json:"items"`
	QuarantinedCount int              `json:"quarantined_count"`
}

// FinanceBlock 💰 — hanya dikirim bila finance.view.
type FinanceBlock struct {
	RevenueAmount    int64    `json:"revenue_amount"`
	ExpenseAmount    int64    `json:"expense_amount"`
	ProfitAmount     int64    `json:"profit_amount"`
	MarginPercent    *float64 `json:"margin_percent"`
	ReceivableAmount int64    `json:"receivable_amount"`
}

// OverdueItem satu invoice lewat jatuh tempo 💰.
type OverdueItem struct {
	ID                string `json:"id"`
	Number            string `json:"number"`
	CustomerName      string `json:"customer_name"`
	DueDate           string `json:"due_date"`
	DaysOverdue       int    `json:"days_overdue"`
	OutstandingAmount int64  `json:"outstanding_amount"`
}

// OverdueInvoices 💰 — hanya bila invoice.view DAN finance.view.
type OverdueInvoices struct {
	Count             int           `json:"count"`
	OutstandingAmount int64         `json:"outstanding_amount"`
	Items             []OverdueItem `json:"items"`
}

// AlertTarget tujuan notifikasi.
type AlertTarget struct {
	Screen string         `json:"screen"`
	ID     *string        `json:"id"`
	Params map[string]any `json:"params"`
}

// Alert adalah Notification (01 §4.12).
type Alert struct {
	ID        string       `json:"id"`
	Type      string       `json:"type"`
	Severity  string       `json:"severity"`
	Title     string       `json:"title"`
	Message   string       `json:"message"`
	IsRead    bool         `json:"is_read"`
	CreatedAt string       `json:"created_at"`
	Target    *AlertTarget `json:"target,omitempty"`
}

// ---------------------------------------------------------------------------------------------
// Bentuk respons Tren (map: seri tanpa izin dihilangkan, seri berizin kosong tetap `[]`)
// ---------------------------------------------------------------------------------------------

// FinanceMonth 💰 satu bulan.
type FinanceMonth struct {
	Month         string `json:"month"`
	RevenueAmount int64  `json:"revenue_amount"`
	ExpenseAmount int64  `json:"expense_amount"`
	ProfitAmount  int64  `json:"profit_amount"`
}

// Ref adalah rujukan ringkas.
type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PenLoad adalah populasi vs kapasitas satu kandang.
type PenLoad struct {
	Pen        Ref `json:"pen"`
	Population int `json:"population"`
	Capacity   int `json:"capacity"`
}

// StatusCount adalah komposisi status.
type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// IntakePoint satu bucket ternak masuk/keluar.
type IntakePoint struct {
	Bucket      string `json:"bucket"`
	IntakeCount int    `json:"intake_count"`
	ExitCount   int    `json:"exit_count"`
}

// IntakeExit adalah seri Ternak Masuk & Keluar.
type IntakeExit struct {
	Granularity string        `json:"granularity"`
	Points      []IntakePoint `json:"points"`
}
