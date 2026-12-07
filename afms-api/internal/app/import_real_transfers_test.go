package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func TestImportRealTransfersDryRunLaluCommitLaluIdempoten(t *testing.T) {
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
	lrows := []ImportRealLivestockRow{{Row: "2", EartagRaw: "T0001", Eartag: "T0001", EntryDate: "2026-06-01",
		Sex: "male", Origin: "born_on_farm", PenTerkini: "Kandang 1", BlokTerkini: "A1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000}}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}

	rows := []ImportRealTransferRow{
		{Row: "2", EartagRaw: "T0001", Eartag: "T0001", Date: "2026-07-01", FromPen: "Kandang 1", FromBlock: "A1", ToPen: "Kandang 2", ToBlock: "B1", Reason: "Sakit"},
		{Row: "3", EartagRaw: "T0001", Eartag: "T0001", Date: "2026-08-01", FromPen: "Kandang 2", FromBlock: "B1", ToPen: "Kandang 3", ToBlock: "C1", Reason: "Sembuh"},
		{Row: "4", EartagRaw: "T9999", Eartag: "T9999", Date: "2026-07-01", FromPen: "Kandang 1", ToPen: "Kandang 2"},
		{Row: "5", EartagRaw: "T0002", Eartag: "T0002", Problems: "kandang_kosong"},
	}

	dry, err := ImportRealTransfersActive(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Inserted != 2 || len(dry.SkippedProblem) != 1 || len(dry.SkippedNoLivestock) != 1 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}

	rep, err := ImportRealTransfersActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 2 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	var n int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock_movements WHERE farm_id=$1 AND type='transfer_in'`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("livestock_movements: %d", n)
	}
	var penName, blockName string
	if err := d.Pool().QueryRow(ctx, `SELECT p.name, b.name FROM livestock l JOIN pens p ON p.id=l.pen_id LEFT JOIN blocks b ON b.id=l.block_id WHERE l.eartag='T0001'`).Scan(&penName, &blockName); err != nil {
		t.Fatal(err)
	}
	if penName != "Kandang 3" || blockName != "C1" {
		t.Fatalf("lokasi tak diperbarui ke mutasi terbaru: %s/%s", penName, blockName)
	}

	rep2, err := ImportRealTransfersActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Inserted != 0 || rep2.SkippedExisting != 2 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
}
