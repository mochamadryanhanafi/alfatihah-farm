// Package home adalah agregat BACA-SALDO lintas domain: beranda (GET /v1/home), pencarian global
// (GET /v1/search) dan resolusi QR blok (GET /v1/scan/resolve).
//
// Aturan paket (BACKEND-BRIEF-2 §4): hanya SELECT lintas tabel domain lain (skema final), tidak pernah menulis ke
// tabel domain lain dan tidak mengimpor paket domain lain. Semua query berlingkup farm_id. Field uang (💰) hanya
// dikirim bila peminta punya finance.view DAN varian berandanya bukan staff/cold_storage (ABK tidak pernah
// menerima rupiah).
package home

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Varian beranda (docs/endpoints/01-inti-umum.md §3.2).
const (
	VariantSuperAdmin  = "super_admin"
	VariantManager     = "manager"
	VariantFinance     = "finance"
	VariantStaff       = "staff"
	VariantColdStorage = "cold_storage"
)

// Selang jadwal timbang (hari). Sama dengan ternak.DefaultConfig.OverdueDays (Q-06); modul ini tidak boleh
// mengimpor ternak, jadi nilainya diulang di sini.
const weighIntervalDays = 14

// Batas utilisasi kandang bawaan (%) bila farm_settings belum menyimpan nilai (admincore: 90).
const defaultPenWarnPercent = 90

// Deps adalah dependensi Service.
type Deps struct {
	DB *db.DB
	// Now menyuntikkan waktu (uji). Bawaan time.Now.
	Now func() time.Time
	// UnreadCount menghitung notifikasi belum dibaca yang terlihat oleh p (dirakit di wire dari paket umum agar
	// paket ini tidak mengimpornya). Nil → 0.
	UnreadCount func(ctx context.Context, p *auth.Principal) (int, error)
}

// Service membaca saldo/ringkasan lintas tabel.
type Service struct {
	d      *db.DB
	now    func() time.Time
	unread func(ctx context.Context, p *auth.Principal) (int, error)
}

// NewService membuat Service.
func NewService(dep Deps) *Service {
	s := &Service{d: dep.DB, now: dep.Now, unread: dep.UnreadCount}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

func internal(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*apperr.Error); ok {
		return err
	}
	return apperr.Internal(err)
}

// today = tanggal kalender farm (Asia/Jakarta) hari ini, "YYYY-MM-DD".
func (s *Service) today() time.Time {
	n := s.now().In(httpx.Jakarta)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, httpx.Jakarta)
}

func ymd(t time.Time) string { return t.Format("2006-01-02") }

// VariantFor memilih varian beranda dari konfigurasi peran (hanya tampilan; otorisasi tetap lewat izin).
func VariantFor(p *auth.Principal) string {
	switch p.RoleCode {
	case "super_admin":
		return VariantSuperAdmin
	case "farm_manager", "management", "auditor":
		return VariantManager
	case "finance":
		return VariantFinance
	case "abk":
		return VariantStaff
	case "cold_storage":
		return VariantColdStorage
	}
	if _, all := p.Permissions["*"]; all {
		return VariantSuperAdmin
	}
	return VariantManager // peran khusus: tata letak umum, blok disaring izin
}

// Periode finance_summary.
const (
	PeriodToday     = "today"
	PeriodThisWeek  = "this_week"
	PeriodThisMonth = "this_month"
	PeriodThisYear  = "this_year"
)

// periodRange mengembalikan rentang tanggal inklusif periode yang mencakup today.
func periodRange(period string, today time.Time) (from, to time.Time) {
	switch period {
	case PeriodToday:
		return today, today
	case PeriodThisWeek:
		off := (int(today.Weekday()) + 6) % 7 // Senin = 0
		from = today.AddDate(0, 0, -off)
		return from, from.AddDate(0, 0, 6)
	case PeriodThisYear:
		return time.Date(today.Year(), 1, 1, 0, 0, 0, 0, today.Location()), time.Date(today.Year(), 12, 31, 0, 0, 0, 0, today.Location())
	default:
		from = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		return from, from.AddDate(0, 1, -1)
	}
}

var monthShort = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}
var monthLong = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// formatDateID: "24 Nov 2026" (Agustus = Agt).
func formatDateID(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), monthShort[t.Month()-1], t.Year())
}

// formatMonthID: "2026-10" → "Oktober 2026"; masukan tak valid dikembalikan apa adanya.
func formatMonthID(ym string) string {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return ym
	}
	return fmt.Sprintf("%s %d", monthLong[t.Month()-1], t.Year())
}

// formatRupiahShort: ringkas untuk teks siap tampil (Rp 9,8 jt · Rp 1,2 M · Rp 850.000).
func formatRupiahShort(n int64) string {
	neg := ""
	if n < 0 {
		neg, n = "-", -n
	}
	switch {
	case n >= 1_000_000_000:
		return neg + "Rp " + decimal1((n+50_000_000)/100_000_000) + " M"
	case n >= 1_000_000:
		return neg + "Rp " + decimal1((n+50_000)/100_000) + " jt"
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return neg + "Rp " + b.String()
}

// decimal1 memformat sepersepuluh ("98" → "9,8"; "100" → "10").
func decimal1(tenths int64) string {
	if tenths%10 == 0 {
		return strconv.FormatInt(tenths/10, 10)
	}
	return fmt.Sprintf("%d,%d", tenths/10, tenths%10)
}

// pct1 = persen dengan 1 desimal (pembulatan setengah naik), 0 bila total <= 0.
func pct1(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64((part*1000+total/2)/total) / 10
}

// shiftEnum memetakan nama shift master (Pagi/Siang/Malam) ke enum Tim Kandang; selain itu menurut urutan.
func shiftEnum(name string, order int) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "pagi", "morning":
		return "morning"
	case "siang", "sore", "afternoon":
		return "afternoon"
	case "malam", "night":
		return "night"
	}
	switch order {
	case 1:
		return "morning"
	case 2:
		return "afternoon"
	}
	return "night"
}

// likeEscape menyiapkan pola ILIKE substring dengan karakter khusus di-escape (ESCAPE '\').
func likeEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// Target adalah tujuan navigasi (docs/endpoints/01-inti-umum.md §4.2).
type Target struct {
	Screen string            `json:"screen"`
	ID     *string           `json:"id"`
	Params map[string]string `json:"params"`
}

func target(screen string, id string, params map[string]string) *Target {
	t := &Target{Screen: screen, Params: params}
	if t.Params == nil {
		t.Params = map[string]string{}
	}
	if id != "" {
		t.ID = &id
	}
	return t
}
