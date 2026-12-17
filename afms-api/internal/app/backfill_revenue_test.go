package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

// Invoice hasil import-real-sales tidak punya Pendapatan; backfill-revenue mengisinya sekali saja.
func TestBackfillRevenueMengisiPendapatanInvoiceImpor(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Bootstrap(ctx, d, bootInput()); err != nil {
		t.Fatal(err)
	}
	var farmID string
	if err := d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&farmID); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealSalesLivestock(ctx, d, farmID, irsHeaders(), irsItems(), true); err != nil {
		t.Fatal(err)
	}
	revenue := func() (n int, sum int64) {
		t.Helper()
		if err := d.Pool().QueryRow(ctx, `SELECT count(*), coalesce(sum(total_amount),0)::bigint FROM revenues WHERE farm_id=$1 AND status='posted'`, farmID).Scan(&n, &sum); err != nil {
			t.Fatal(err)
		}
		return
	}
	if n, _ := revenue(); n != 0 {
		t.Fatalf("prasyarat: impor tidak memposting pendapatan, tetapi ada %d", n)
	}

	dry, err := BackfillRevenue(ctx, d, farmID, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Missing != 2 || dry.MonthTotals["2026-06"] != 4000000 || dry.MonthTotals["2026-07"] != 1000000 {
		t.Fatalf("pratinjau tak sesuai: %+v", dry)
	}
	if n, _ := revenue(); n != 0 {
		t.Fatal("pratinjau menulis data")
	}

	rep, err := BackfillRevenue(ctx, d, farmID, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Posted != 2 || len(rep.Skipped) != 0 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	n, sum := revenue()
	if n != 2 || sum != 5000000 {
		t.Fatalf("pendapatan = %d baris Rp %d, mau 2 baris Rp 5000000", n, sum)
	}
	var lines int64
	d.Pool().QueryRow(ctx, `SELECT coalesce(sum(amount),0)::bigint FROM revenue_lines WHERE farm_id=$1`, farmID).Scan(&lines)
	if lines != 5000000 {
		t.Fatalf("alokasi = Rp %d, mau Rp 5000000", lines)
	}

	again, err := BackfillRevenue(ctx, d, farmID, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.Missing != 0 || again.Posted != 0 {
		t.Fatalf("ulang seharusnya tanpa efek: %+v", again)
	}
	if n2, sum2 := revenue(); n2 != 2 || sum2 != 5000000 {
		t.Fatal("ulang menggandakan pendapatan")
	}
}
