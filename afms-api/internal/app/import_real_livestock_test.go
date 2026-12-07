package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func irlRows() []ImportRealLivestockRow {
	return []ImportRealLivestockRow{
		{Row: "2", EartagRaw: "T0001", Eartag: "T0001", EntryDate: "2026-06-01", Sex: "male", BreedName: "Merino",
			Origin: "purchase", SupplierName: "Bhinneka Farm", PenAwal: "Kandang 1", BlokAwal: "A1",
			PenTerkini: "Kandang 1", BlokTerkini: "A1", Condition: "healthy",
			InitialWeightG: 25000, LastWeightG: 30000, LastWeighedOn: "2026-11-01"},
		{Row: "3", EartagRaw: "K100/T0002", Eartag: "T0002", EntryDate: "2026-06-01", Sex: "female", BreedName: "Cempe",
			Origin: "born_on_farm", PenAwal: "Kandang 1", BlokAwal: "A1",
			PenTerkini: "Kandang 2", BlokTerkini: "B1", Condition: "healthy",
			InitialWeightG: 5000, LastWeightG: 18000, LastWeighedOn: "2026-11-01"},
		{Row: "4", EartagRaw: "T0003", Eartag: "T0003", Problems: "bobot_awal_kosong"},
	}
}

// Dry-run tidak menulis apa pun; commit menulis livestock+intake+weighing dan membuat master data
// (ras/supplier/kandang/blok) yang belum ada; baris bermasalah dilewati; jalan ulang (idempoten) melewati
// eartag yang sudah ada tanpa error.
func TestImportRealLivestockDryRunLaluCommitLaluIdempoten(t *testing.T) {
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

	rows := irlRows()

	dry, err := ImportRealLivestockActive(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed {
		t.Fatal("dry-run tidak boleh committed")
	}
	if dry.Inserted != 2 || len(dry.SkippedProblem) != 1 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}
	var n int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1`, farmID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("dry-run menulis data — seharusnya tidak")
	}

	rep, err := ImportRealLivestockActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 2 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1`, farmID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("livestock belum tertulis: %d", n)
	}
	for _, tbl := range []string{"livestock_intakes", "weighings"} {
		var c int
		if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM `+tbl+` WHERE farm_id = $1`, farmID).Scan(&c); err != nil {
			t.Fatal(err)
		}
		if c == 0 {
			t.Fatalf("%s kosong", tbl)
		}
	}
	// T0001 ditimbang 2x (awal+terkini berbeda); T0002 juga (5kg->18kg).
	var weighCount int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM weighings w JOIN livestock l ON l.id=w.livestock_id WHERE l.eartag='T0001'`).Scan(&weighCount); err != nil {
		t.Fatal(err)
	}
	if weighCount != 2 {
		t.Fatalf("T0001 harusnya 2 catatan timbang, dapat %d", weighCount)
	}
	// T0002 pindah kandang (awal Kandang1/A1 -> terkini Kandang2/B1): located_since harus NULL (tak diketahui).
	var locatedSinceNull bool
	if err := d.Pool().QueryRow(ctx, `SELECT located_since IS NULL FROM livestock WHERE eartag='T0002'`).Scan(&locatedSinceNull); err != nil {
		t.Fatal(err)
	}
	if !locatedSinceNull {
		t.Fatal("T0002 pindah kandang: located_since seharusnya NULL, bukan ditebak")
	}
	var breedCount, supplierCount, penCount, blockCount int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM breeds WHERE farm_id=$1`, farmID).Scan(&breedCount)
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM suppliers WHERE farm_id=$1`, farmID).Scan(&supplierCount)
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM pens WHERE farm_id=$1`, farmID).Scan(&penCount)
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM blocks WHERE farm_id=$1`, farmID).Scan(&blockCount)
	if breedCount != 2 || supplierCount != 1 || penCount != 2 || blockCount != 2 {
		t.Fatalf("master data tak sesuai: ras=%d supplier=%d kandang=%d blok=%d", breedCount, supplierCount, penCount, blockCount)
	}

	// Jalan ulang (commit lagi): eartag sudah ada -> dilewati, tidak dobel, tidak error.
	rep2, err := ImportRealLivestockActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Inserted != 0 || len(rep2.SkippedExisting) != 2 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id = $1`, farmID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("run ke-2 menduplikasi livestock: %d", n)
	}
}

// farm_id yang tidak ada ditolak dengan pesan jelas, bukan menulis ke farm acak.
func TestImportRealLivestockFarmIDTakDitemukan(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	_, err := ImportRealLivestockActive(ctx, d, "01930000-0000-7000-8000-00000000ffff", irlRows(), false)
	if err == nil {
		t.Fatal("harusnya galat: farm_id tidak ada")
	}
}
