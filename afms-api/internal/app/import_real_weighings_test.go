package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func TestImportRealWeighingsDryRunLaluCommitLaluIdempoten(t *testing.T) {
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
	// Siapkan satu ternak via importer livestock dulu (W0001 aktif) agar ada yang bisa ditimbang.
	lrows := []ImportRealLivestockRow{{Row: "2", EartagRaw: "W0001", Eartag: "W0001", EntryDate: "2026-06-01",
		Sex: "male", Origin: "born_on_farm", PenTerkini: "Kandang 1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000}}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}

	rows := []ImportRealWeighingRow{
		{Row: "2", EartagRaw: "W0001", Eartag: "W0001", Date: "2026-07-01", WeightG: 15000, Pen: "Kandang 1"},
		{Row: "3", EartagRaw: "W0001", Eartag: "W0001", Date: "2026-08-01", WeightG: 20000, Pen: "Kandang 1"},
		{Row: "4", EartagRaw: "W9999", Eartag: "W9999", Date: "2026-07-01", WeightG: 10000}, // belum ada di farm
		{Row: "5", EartagRaw: "W0002", Eartag: "W0002", Problems: "bobot_kosong"},
	}

	dry, err := ImportRealWeighingsActive(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Inserted != 2 || len(dry.SkippedProblem) != 1 || len(dry.SkippedNoLivestock) != 1 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}

	rep, err := ImportRealWeighingsActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 2 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	var n int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM weighings WHERE farm_id=$1 AND type='routine'`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("weighings routine: %d", n)
	}
	var lastW int64
	var lastOn string
	if err := d.Pool().QueryRow(ctx, `SELECT last_weight_g, last_weighed_on::text FROM livestock WHERE eartag='W0001'`).Scan(&lastW, &lastOn); err != nil {
		t.Fatal(err)
	}
	if lastW != 20000 || lastOn != "2026-08-01" {
		t.Fatalf("last_weight_g/last_weighed_on tak diperbarui ke yang terbaru: %d %s", lastW, lastOn)
	}

	// Jalan ulang: idempoten (dedup persis sama).
	rep2, err := ImportRealWeighingsActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Inserted != 0 || rep2.SkippedExisting != 2 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM weighings WHERE farm_id=$1 AND type='routine'`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("run ke-2 menduplikasi: %d", n)
	}
}
