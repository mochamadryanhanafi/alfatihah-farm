package home

import (
	"testing"
	"time"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/rbac"
)

func TestFormatRupiahShort(t *testing.T) {
	cases := map[int64]string{
		9_800_000: "Rp 9,8 jt", 14_600_000: "Rp 14,6 jt", 10_000_000: "Rp 10 jt", 1_000_000: "Rp 1 jt", 999_999: "Rp 999.999",
		850_000: "Rp 850.000", 0: "Rp 0", 1_250_000_000: "Rp 1,3 M", 2_000_000_000: "Rp 2 M", 9_949_999: "Rp 9,9 jt", 9_950_000: "Rp 10 jt",
		-2_500_000: "-Rp 2,5 jt",
	}
	for in, want := range cases {
		if got := formatRupiahShort(in); got != want {
			t.Errorf("formatRupiahShort(%d) = %q, mau %q", in, got, want)
		}
	}
}

func TestPeriodRange(t *testing.T) {
	day := func(s string) time.Time {
		d, err := time.ParseInLocation("2006-01-02", s, httpx.Jakarta)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	cases := []struct{ period, today, from, to string }{
		{PeriodToday, "2026-11-26", "2026-11-26", "2026-11-26"},
		{PeriodThisWeek, "2026-11-26", "2026-11-23", "2026-11-29"}, // Kamis → Senin..Minggu
		{PeriodThisWeek, "2026-11-29", "2026-11-23", "2026-11-29"}, // Minggu
		{PeriodThisWeek, "2026-11-23", "2026-11-23", "2026-11-29"}, // Senin
		{PeriodThisMonth, "2026-02-10", "2026-02-01", "2026-02-28"},
		{PeriodThisMonth, "2028-02-10", "2028-02-01", "2028-02-29"},
		{PeriodThisYear, "2026-11-26", "2026-01-01", "2026-12-31"},
	}
	for _, c := range cases {
		f, to := periodRange(c.period, day(c.today))
		if ymd(f) != c.from || ymd(to) != c.to {
			t.Errorf("%s %s: %s..%s, mau %s..%s", c.period, c.today, ymd(f), ymd(to), c.from, c.to)
		}
	}
}

func TestVariantFor(t *testing.T) {
	cases := map[string]string{"super_admin": VariantSuperAdmin, "farm_manager": VariantManager, "management": VariantManager, "auditor": VariantManager,
		"finance": VariantFinance, "abk": VariantStaff, "cold_storage": VariantColdStorage, "peran_baru": VariantManager}
	for role, want := range cases {
		if got := VariantFor(&auth.Principal{RoleCode: role, Permissions: rbac.NewSet("x.view")}); got != want {
			t.Errorf("%s → %s, mau %s", role, got, want)
		}
	}
	if got := VariantFor(&auth.Principal{RoleCode: "custom", Permissions: rbac.NewSet("*")}); got != VariantSuperAdmin {
		t.Errorf("izin * → %s", got)
	}
}

func TestHelpers(t *testing.T) {
	if got := likeEscape(`a%b_c\d`); got != "a\\%b\\_c\\\\d" {
		t.Errorf("likeEscape: %q", got)
	}
	if shiftEnum("Pagi", 9) != "morning" || shiftEnum("Siang", 9) != "afternoon" || shiftEnum("Malam", 1) != "night" || shiftEnum("Shift X", 2) != "afternoon" || shiftEnum("Shift Y", 3) != "night" {
		t.Error("shiftEnum")
	}
	if pct1(16, 48) != 33.3 || pct1(18, 48) != 37.5 || pct1(1, 0) != 0 || pct1(2, 3) != 66.7 {
		t.Errorf("pct1: %v %v %v %v", pct1(16, 48), pct1(18, 48), pct1(1, 0), pct1(2, 3))
	}
	if formatDateID(time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC)) != "5 Agt 2026" || formatMonthID("2026-10") != "Oktober 2026" || formatMonthID("x") != "x" {
		t.Error("format tanggal")
	}
	if tg := target("AFMS-704", "", nil); tg.Params == nil || tg.ID != nil {
		t.Error("target: params harus {} dan id null")
	}
}
