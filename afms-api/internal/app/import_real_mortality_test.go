package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func irmRows() []ImportRealMortalityRow {
	return []ImportRealMortalityRow{
		{Row: "2", EartagRaw: "M0001", Eartag: "M0001", DeathDate: "2026-07-01", DeathDateSource: "hewan_mati",
			Sex: "male", BreedName: "Merino", Origin: "born_on_farm", PenAwal: "Kandang 1", PenTerkini: "Kandang 1",
			EntryDate: "2026-06-01", InitialWeightG: 20000, DeathWeightG: 25000, DeathWeightSrc: "bobot_terkini",
			Cause: "PMK", Action: "Dikubur"},
		{Row: "3", EartagRaw: "M0002", Eartag: "M0002", DeathDate: "2026-06-01", DeathDateSource: "tanggal_masuk_fallback",
			Sex: "female", BreedName: "Cempe", Origin: "born_on_farm", PenAwal: "Kandang 1", PenTerkini: "Kandang 1",
			EntryDate: "2026-06-01", InitialWeightG: 5000, DeathWeightG: 5000, DeathWeightSrc: "bobot_masuk_fallback",
			Cause: "Penyebab tidak tercatat (data historis)."},
		{Row: "4", EartagRaw: "M0003", Eartag: "M0003", Problems: "bobot_mati_kosong"},
	}
}

func TestImportRealMortalityDryRunLaluCommitLaluIdempoten(t *testing.T) {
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

	rows := irmRows()

	dry, err := ImportRealMortalityActive(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Inserted != 2 || len(dry.SkippedProblem) != 1 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}
	if dry.PricePerKgUsed != 90_000 {
		t.Fatalf("harga bawaan mau 90000 (belum diset pengaturan), dapat %d", dry.PricePerKgUsed)
	}
	var n int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM mortalities WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 0 {
		t.Fatal("dry-run menulis data")
	}

	// Set harga pengaturan farm -> importer harus memakainya, bukan bawaan 90000. Nilai JSON parsial: loadSetting
	// mengisi struct dari bawaan dulu baru menimpakan JSON ini (field lain tetap bawaan).
	if _, err := d.Pool().Exec(ctx, `INSERT INTO farm_settings (farm_id, key, value, version) VALUES ($1, 'general', '{"operations":{"mortality_default_price_per_kg_amount":95000}}', 2)
		ON CONFLICT (farm_id, key) DO UPDATE SET value = EXCLUDED.value, version = farm_settings.version + 1`, farmID); err != nil {
		t.Fatal(err)
	}

	rep, err := ImportRealMortalityActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Inserted != 2 || rep.PricePerKgUsed != 95_000 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}

	d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id=$1 AND status='dead'`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("livestock dead: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock_exits WHERE farm_id=$1 AND category='dead'`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("livestock_exits: %d", n)
	}
	var status string
	var loss int64
	if err := d.Pool().QueryRow(ctx, `SELECT status, loss_amount FROM mortalities WHERE farm_id=$1 AND livestock_id = (SELECT id FROM livestock WHERE eartag='M0001')`, farmID).Scan(&status, &loss); err != nil {
		t.Fatal(err)
	}
	// M0001: 25000 g x 95000/kg -> round(25*95000) = 2_375_000.
	if status != "reported" || loss != 2_375_000 {
		t.Fatalf("mortality M0001 tak sesuai: status=%s loss=%d", status, loss)
	}

	rep2, err := ImportRealMortalityActive(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.Inserted != 0 || len(rep2.SkippedExisting) != 2 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
}
