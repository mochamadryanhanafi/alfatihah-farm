// Package admintools adalah modul Alat Admin web: Tutup Periode / Buka Kembali / Adjustment (07-web-admin §6.6)
// dan kerangka Ekspor & pekerjaan latar belakang (§6.9). Cetak label (§6.12) ditunda (butuh tabel domain lain).
//
// Kebutuhan data/efek domain lain dibuat sebagai port (ports.go); adaptornya dirakit di internal/app.
package admintools

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"afms-api/internal/platform/httpx"
)

// Izin yang dipakai modul ini (docs/endpoints/07-web-admin.md §3).
const (
	PermPeriodView    = "period.view"
	PermPeriodManage  = "period.manage"
	PermPeriodAdjust  = "period.adjust"
	PermPeriodApprove = "period.approve"
	PermFinanceView   = "finance.view"
	PermExportRun     = "export.run"
)

// Ref adalah rujukan ringkas {id, name}.
type Ref struct {
	ID   string
	Name string
}

var periodRe = regexp.MustCompile(`^(\d{4})-(0[1-9]|1[0-2])$`)

// ParsePeriod membaca "YYYY-MM" (tahun 2000–2999).
func ParsePeriod(s string) (year, month int, ok bool) {
	m := periodRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	fmt.Sscanf(m[1], "%d", &year)
	fmt.Sscanf(m[2], "%d", &month)
	if year < 2000 {
		return 0, 0, false
	}
	return year, month, true
}

// FormatPeriod menulis "YYYY-MM".
func FormatPeriod(year, month int) string { return fmt.Sprintf("%04d-%02d", year, month) }

// monthStart = tanggal 1 bulan itu (zona kalender farm); monthEnd = hari terakhir bulan.
func monthStart(year, month int) time.Time {
	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, httpx.Jakarta)
}
func monthEnd(year, month int) time.Time { return monthStart(year, month).AddDate(0, 1, -1) }

// ym memberi bilangan terurut untuk membandingkan bulan.
func ym(year, month int) int { return year*12 + month - 1 }

// today = tanggal kalender farm hari ini dari jam yang diinjeksi.
func today(now time.Time) time.Time {
	y, m, d := now.In(httpx.Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
}

func stamp(t time.Time) string { return t.In(httpx.Jakarta).Format(time.RFC3339) }

func trimRunes(s string) string { return strings.TrimSpace(s) }

func runeLen(s string) int { return len([]rune(s)) }

var bulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// BulanTahun menulis "Oktober 2026".
func BulanTahun(year, month int) string { return fmt.Sprintf("%s %d", bulan[month-1], year) }
