package dashboard

import (
	"testing"
	"time"

	"afms-api/internal/platform/httpx"
)

func TestResolvePeriod(t *testing.T) {
	today := time.Date(2026, 11, 26, 15, 0, 0, 0, httpx.Jakarta) // Kamis
	cases := []struct{ key, from, to, wantKey, wantFrom, wantTo string }{
		{"", "", "", "this_month", "2026-11-01", "2026-11-30"},
		{"today", "", "", "today", "2026-11-26", "2026-11-26"},
		{"this_week", "", "", "this_week", "2026-11-23", "2026-11-29"},
		{"this_year", "", "", "this_year", "2026-01-01", "2026-12-31"},
		{"custom", "2026-02-01", "2026-02-28", "custom", "2026-02-01", "2026-02-28"},
	}
	for _, c := range cases {
		p, err := ResolvePeriod(c.key, c.from, c.to, today)
		if err != nil {
			t.Fatalf("%q: %v", c.key, err)
		}
		if p.Key != c.wantKey || httpx.FormatDate(p.From) != c.wantFrom || httpx.FormatDate(p.To) != c.wantTo {
			t.Errorf("%q: %s %s..%s", c.key, p.Key, httpx.FormatDate(p.From), httpx.FormatDate(p.To))
		}
	}
	for _, bad := range [][3]string{{"custom", "", ""}, {"custom", "2026-03-01", "2026-02-01"}, {"custom", "x", "2026-01-01"}, {"kemarin", "", ""}} {
		if _, err := ResolvePeriod(bad[0], bad[1], bad[2], today); err == nil {
			t.Errorf("%v harus galat", bad)
		}
	}
}

func TestFormatters(t *testing.T) {
	for g, want := range map[int64]string{38500: "38,5 kg", 0: "0 kg", 18000: "18 kg", 1234567: "1.234,6 kg", 949: "0,9 kg", 950: "1 kg"} {
		if got := fmtKg(g); got != want {
			t.Errorf("fmtKg(%d) = %q, mau %q", g, got, want)
		}
	}
	if got := fmtDate("2026-08-05"); got != "5 Agt 2026" {
		t.Errorf("fmtDate = %q", got)
	}
	if percent1(2, 3) != 66.7 || percent1(-1, 3) != -33.3 || percent1(1, 0) != 0 {
		t.Errorf("percent1: %v %v %v", percent1(2, 3), percent1(-1, 3), percent1(1, 0))
	}
	if got := stockCondition(100, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)); got != "near_expiry" {
		t.Errorf("stockCondition = %q", got)
	}
}
