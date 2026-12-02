package httpx

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
)

// ListQuery adalah parameter daftar baku (docs/API-CONVENTIONS.md §5).
type ListQuery struct {
	Limit  int
	Cursor string
	Q      string
	Status []string
	Sort   string
	From   time.Time // inklusif; zero = tanpa batas
	To     time.Time // inklusif; zero = tanpa batas
	Period string
}

// Jakarta adalah zona waktu kalender farm.
var Jakarta = mustLoc("Asia/Jakarta")

func mustLoc(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("WIB", 7*3600) // cadangan bila tzdata tidak tersedia
	}
	return loc
}

// ParseList membaca dan memvalidasi parameter daftar. now dipakai menghitung periode.
func ParseList(r *http.Request, now time.Time) (ListQuery, error) {
	q := r.URL.Query()
	out := ListQuery{Limit: 20, Cursor: q.Get("cursor"), Q: strings.TrimSpace(q.Get("q")), Sort: q.Get("sort"), Period: q.Get("period")}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return out, apperr.BadRequest("Parameter limit harus 1–100.")
		}
		out.Limit = n
	}
	if s := q.Get("status"); s != "" {
		out.Status = strings.Split(s, ",")
	}
	today := dateOnly(now.In(Jakarta))
	switch out.Period {
	case "", "all":
	case "today":
		out.From, out.To = today, today
	case "this_week":
		wd := (int(today.Weekday()) + 6) % 7 // Senin = 0
		out.From = today.AddDate(0, 0, -wd)
		out.To = out.From.AddDate(0, 0, 6)
	case "this_month":
		out.From = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, Jakarta)
		out.To = out.From.AddDate(0, 1, -1)
	case "last_month":
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, Jakarta)
		out.From = first.AddDate(0, -1, 0)
		out.To = first.AddDate(0, 0, -1)
	case "this_year":
		out.From = time.Date(today.Year(), 1, 1, 0, 0, 0, 0, Jakarta)
		out.To = time.Date(today.Year(), 12, 31, 0, 0, 0, 0, Jakarta)
	case "custom":
		from, err1 := ParseDate(q.Get("from"))
		to, err2 := ParseDate(q.Get("to"))
		if err1 != nil || err2 != nil || to.Before(from) {
			return out, apperr.BadRequest("Parameter from dan to wajib berformat YYYY-MM-DD dan from tidak boleh setelah to.")
		}
		out.From, out.To = from, to
	default:
		return out, apperr.BadRequest("Parameter period tidak dikenal.")
	}
	return out, nil
}

// ParseDate membaca tanggal kalender farm "YYYY-MM-DD".
func ParseDate(s string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02", s, Jakarta)
}

// FormatDate menulis tanggal kalender farm.
func FormatDate(t time.Time) string { return t.In(Jakarta).Format("2006-01-02") }

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// EncodeCursor / DecodeCursor: kursor opak berisi posisi terakhir (JSON → base64url).
func EncodeCursor(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func DecodeCursor(s string, dst any) error {
	if s == "" {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return apperr.BadRequest("Parameter cursor tidak valid.")
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return apperr.BadRequest("Parameter cursor tidak valid.")
	}
	return nil
}
