package app

import (
	"context"
	"os"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/testdb"
)

func blocksTestFarm(t *testing.T) (context.Context, *db.DB, string) {
	t.Helper()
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
	return ctx, d, farmID
}

func TestImportRealBlocksPratinjauCommitUlang(t *testing.T) {
	ctx, d, farmID := blocksTestFarm(t)
	// Blok hasil impor ternak lama berkapasitas sementara 1: A1 berisi 2 ekor, A3 berisi 3 ekor.
	lv := func(tag, block string) ImportRealLivestockRow {
		return ImportRealLivestockRow{Row: tag, EartagRaw: tag, Eartag: tag, EntryDate: "2026-06-30", Sex: "female", Origin: "purchase",
			PenAwal: "Kandang 2", BlokAwal: block, PenTerkini: "Kandang 2", BlokTerkini: block, Condition: "healthy",
			InitialWeightG: 10000, LastWeightG: 12000}
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, []ImportRealLivestockRow{
		lv("T1", "A1"), lv("T2", "A1"), lv("T3", "A3"), lv("T4", "A3"), lv("T5", "A3"),
	}, true); err != nil {
		t.Fatal(err)
	}
	rows := []ImportRealBlockRow{
		{Pen: "Kandang 2", Block: "A1", Capacity: 25}, // 1 → 25
		{Pen: "Kandang 2", Block: "A3", Capacity: 2},  // < 3 ekor aktif → konflik
		{Pen: "Kandang 2", Block: "F7", Capacity: 10}, // blok baru di kandang lama
		{Pen: "Kandang Portable", Block: "P1", Capacity: 25},
		{Pen: "Kandang Portable", Block: "P2", Capacity: 25},
	}
	count := func(sql string, args ...any) int {
		var n int
		if err := d.Pool().QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	rep, err := ImportRealBlocks(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Committed || len(rep.PensCreated) != 1 || len(rep.BlocksCreated) != 3 || len(rep.Updated) != 1 || len(rep.Conflicts) != 1 {
		t.Fatalf("pratinjau: %+v", rep)
	}
	if n := count(`SELECT count(*) FROM pens WHERE farm_id = $1 AND name = 'Kandang Portable'`, farmID); n != 0 {
		t.Fatalf("pratinjau menulis kandang: %d", n)
	}

	rep, err = ImportRealBlocks(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.PenCapacity["Kandang Portable"] != 50 {
		t.Fatalf("commit: %+v", rep)
	}
	if n := count(`SELECT capacity FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE p.farm_id = $1 AND p.name = 'Kandang 2' AND b.name = 'A1'`, farmID); n != 25 {
		t.Fatalf("kapasitas A1 = %d", n)
	}
	if n := count(`SELECT capacity FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE p.farm_id = $1 AND p.name = 'Kandang 2' AND b.name = 'A3'`, farmID); n != 1 {
		t.Fatalf("A3 konflik seharusnya tetap 1, dapat %d", n)
	}
	var code string
	var line, row int
	if err := d.Pool().QueryRow(ctx, `SELECT b.code, b.line_no, b.row_no FROM blocks b JOIN pens p ON p.id = b.pen_id
		WHERE p.farm_id = $1 AND p.name = 'Kandang Portable' AND b.name = 'P2'`, farmID).Scan(&code, &line, &row); err != nil {
		t.Fatal(err)
	}
	if code != "KP-P2" || line != 1 || row != 2 {
		t.Fatalf("P2: %s %d/%d", code, line, row)
	}
	if err := d.Pool().QueryRow(ctx, `SELECT b.code, b.line_no, b.row_no FROM blocks b JOIN pens p ON p.id = b.pen_id
		WHERE p.farm_id = $1 AND p.name = 'Kandang 2' AND b.name = 'F7'`, farmID).Scan(&code, &line, &row); err != nil {
		t.Fatal(err)
	}
	if code != "K2-F7" || line != 6 || row != 7 {
		t.Fatalf("F7: %s %d/%d", code, line, row)
	}

	rep, err = ImportRealBlocks(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.PensCreated) != 0 || len(rep.BlocksCreated) != 0 || len(rep.Updated) != 0 || rep.Unchanged != 4 || len(rep.Conflicts) != 1 {
		t.Fatalf("ulang: %+v", rep)
	}
}

func TestImportRealBlocksDataNyata(t *testing.T) {
	path := "../../../data-real/staging/blocks.csv"
	if _, err := os.Stat(path); err != nil {
		t.Skip("blocks.csv tidak ada")
	}
	rows, err := ParseImportRealBlocksCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, d, farmID := blocksTestFarm(t)
	rep, err := ImportRealBlocks(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"Kandang 1": 410, "Kandang 2": 1095, "Kandang Portable": 525}
	for p, c := range want {
		if rep.PenCapacity[p] != c {
			t.Fatalf("%s kapasitas %d, mau %d", p, rep.PenCapacity[p], c)
		}
	}
	if rep.Total != 83 || len(rep.BlocksCreated) != 83 || len(rep.PensCreated) != 3 {
		t.Fatalf("data nyata: total %d, blok %d, kandang %v", rep.Total, len(rep.BlocksCreated), rep.PensCreated)
	}
}

// Kandang Bondowoso sudah ada (dari impor ternak, tanpa blok): blok A–J dibuat di kandang itu, tiap huruf satu baris denah,
// dan ternaknya tidak dipindahkan.
func TestImportRealBlocksBondowoso(t *testing.T) {
	path := "../../../data-real/staging/blocks-bondowoso.csv"
	if _, err := os.Stat(path); err != nil {
		t.Skip("blocks-bondowoso.csv tidak ada")
	}
	rows, err := ParseImportRealBlocksCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, d, farmID := blocksTestFarm(t)
	if _, err := ImportRealLivestockActive(ctx, d, farmID, []ImportRealLivestockRow{{Row: "1", EartagRaw: "T1", Eartag: "T1", EntryDate: "2026-06-30",
		Sex: "female", Origin: "purchase", PenAwal: "Kandang Bondowoso", PenTerkini: "Kandang Bondowoso", Condition: "healthy",
		InitialWeightG: 10000, LastWeightG: 12000}}, true); err != nil {
		t.Fatal(err)
	}
	rep, err := ImportRealBlocks(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.PensCreated) != 0 || len(rep.BlocksCreated) != 10 || len(rep.Conflicts) != 0 || rep.PenCapacity["Kandang Bondowoso"] != 300 {
		t.Fatalf("laporan: %+v", rep)
	}
	// Farm yang sudah memakai kapasitas lama (17, 10, …) dikoreksi, bukan dibuat ganda.
	if _, err := d.Pool().Exec(ctx, `UPDATE blocks SET capacity = 17 WHERE farm_id = $1 AND name = 'A'`, farmID); err != nil {
		t.Fatal(err)
	}
	if again, err := ImportRealBlocks(ctx, d, farmID, rows, true); err != nil || len(again.BlocksCreated) != 0 || len(again.Updated) != 1 || again.Unchanged != 9 {
		t.Fatalf("ulang: %+v %v", again, err)
	}
	var lines, unplaced int
	if err := d.Pool().QueryRow(ctx, `SELECT count(DISTINCT (b.line_no, b.row_no)), (SELECT count(*) FROM livestock WHERE farm_id = $1 AND block_id IS NULL)
		FROM blocks b JOIN pens p ON p.id = b.pen_id WHERE p.farm_id = $1 AND p.name = 'Kandang Bondowoso'`, farmID).Scan(&lines, &unplaced); err != nil {
		t.Fatal(err)
	}
	if lines != 10 || unplaced != 1 {
		t.Fatalf("posisi denah berbeda %d (mau 10), ternak tanpa blok %d (mau 1)", lines, unplaced)
	}
}
