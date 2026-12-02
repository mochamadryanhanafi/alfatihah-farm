package docseq_test

import (
	"context"
	"testing"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/testdb"
)

func TestNextBawaanDanHook(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	farm := "01930000-0000-7000-8000-000000000001"
	if _, err := d.Pool().Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Uji', 'U') ON CONFLICT DO NOTHING`, farm); err != nil {
		t.Skipf("tabel farms tak cocok untuk uji mandiri: %v", err)
	}
	day := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	t.Cleanup(func() { docseq.SetFormatter(nil) })

	n, err := docseq.Next(ctx, d.Pool(), farm, "ZZ", day)
	if err != nil || n != "ZZ-2026-11-0001" {
		t.Fatalf("bawaan: %q %v", n, err)
	}
	calls := 0
	docseq.SetFormatter(func(ctx context.Context, q db.Querier, farmID, prefix string, date time.Time) (string, bool, error) {
		calls++
		if prefix != "HOOK" {
			return "", false, nil // tidak ditangani → bawaan
		}
		// mendelegasikan kembali tanpa rekursi
		n, err := docseq.Next(docseq.WithoutFormatter(ctx), q, farmID, "DLG", date)
		return "X/" + n, true, err
	})
	if n, _ := docseq.Next(ctx, d.Pool(), farm, "ZZ", day); n != "ZZ-2026-11-0002" || calls != 1 {
		t.Fatalf("tak ditangani: %q calls=%d", n, calls)
	}
	if n, err := docseq.Next(ctx, d.Pool(), farm, "HOOK", day); err != nil || n != "X/DLG-2026-11-0001" {
		t.Fatalf("ditangani: %q %v", n, err)
	}
	docseq.SetFormatter(nil)
	if n, _ := docseq.Next(ctx, d.Pool(), farm, "ZZ", day); n != "ZZ-2026-11-0003" {
		t.Fatalf("dicabut: %q", n)
	}
}
