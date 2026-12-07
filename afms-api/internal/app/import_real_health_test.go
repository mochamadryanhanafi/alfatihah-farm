package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func TestImportRealHealthDryRunLaluCommitLaluIdempoten(t *testing.T) {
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
	lrows := []ImportRealLivestockRow{{Row: "2", EartagRaw: "H0001", Eartag: "H0001", EntryDate: "2026-06-01",
		Sex: "male", Origin: "born_on_farm", PenTerkini: "Kandang 1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000}}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}

	rows := []ImportRealHealthRow{
		{Row: "2", EartagRaw: "H0001", Eartag: "H0001", SickDate: "2026-07-01", Complaint: "Demam", Action: "Ketosol",
			BlokAwal: "A1", BlokKarantina: "F1", Recovered: true, RecoveredDate: "2026-07-05", Officer: "Wildan", TreatmentType: "Suntik"},
		{Row: "3", EartagRaw: "H9999", Eartag: "H9999", SickDate: "2026-07-01", Problems: "blok_karantina_tak_valid"},
	}

	dry, err := ImportRealHealthActive(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Inserted != 1 || len(dry.SkippedProblem) != 1 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}

	rep, err := ImportRealHealthActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 1 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	var n int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM quarantines WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 1 {
		t.Fatalf("quarantines: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM health_records WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 1 {
		t.Fatalf("health_records: %d", n)
	}
	var status string
	var isQ bool
	if err := d.Pool().QueryRow(ctx, `SELECT status FROM quarantines WHERE farm_id=$1`, farmID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := d.Pool().QueryRow(ctx, `SELECT is_quarantined FROM livestock WHERE eartag='H0001'`).Scan(&isQ); err != nil {
		t.Fatal(err)
	}
	if status != "cleared" || isQ {
		t.Fatalf("status/is_quarantined tak sesuai (sudah sembuh): status=%s is_quarantined=%v", status, isQ)
	}

	rep2, err := ImportRealHealthActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Inserted != 0 || rep2.SkippedExisting != 1 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
}

func TestImportRealHealthKonflikKarantinaAktif(t *testing.T) {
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
	lrows := []ImportRealLivestockRow{{Row: "2", EartagRaw: "H0002", Eartag: "H0002", EntryDate: "2026-06-01",
		Sex: "male", Origin: "born_on_farm", PenTerkini: "Kandang 1", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 10000}}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}
	rows := []ImportRealHealthRow{
		{Row: "2", EartagRaw: "H0002", Eartag: "H0002", SickDate: "2026-07-01", Complaint: "Demam", Action: "Ketosol",
			BlokKarantina: "F1", Recovered: false, TreatmentType: "Suntik"},
		{Row: "3", EartagRaw: "H0002", Eartag: "H0002", SickDate: "2026-08-01", Complaint: "Demam lagi", Action: "Ketosol",
			BlokKarantina: "F2", Recovered: false, TreatmentType: "Suntik"},
	}
	rep, err := ImportRealHealthActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Inserted != 1 || len(rep.SkippedActiveConflict) != 1 {
		t.Fatalf("episode kedua (masih aktif) seharusnya dilewati: %+v", rep)
	}
}
