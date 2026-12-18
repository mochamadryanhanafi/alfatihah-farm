package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func TestImportRealRelocatePecahKeBlokTerdekat(t *testing.T) {
	d := testdb.NewIntegration(t)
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
	lv := func(tag, sex, block string) ImportRealLivestockRow {
		return ImportRealLivestockRow{Row: tag, EartagRaw: tag, Eartag: tag, EntryDate: "2026-06-30", Sex: sex, Origin: "purchase",
			PenAwal: "Kandang 3", BlokAwal: block, PenTerkini: "Kandang 3", BlokTerkini: block, Condition: "healthy",
			InitialWeightG: 10000, LastWeightG: 12000}
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, []ImportRealLivestockRow{
		lv("A1", "male", "1-2"), lv("A2", "female", "1-2"), lv("A3", "male", "1-2"), lv("A4", "female", "1-2"), lv("A5", "male", "1-2"),
		lv("B1", "male", "3"), lv("B2", "male", "3"), lv("C1", "female", "4"), lv("C2", "female", "4"),
		lv("X1", "male", ""), lv("Y1", "male", "99"),
	}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealBlocks(ctx, d, farmID, []ImportRealBlockRow{
		{Pen: "Kandang Portable", Block: "P1", Capacity: 3}, {Pen: "Kandang Portable", Block: "P2", Capacity: 3},
		{Pen: "Kandang Portable", Block: "P3", Capacity: 3},
	}, true); err != nil {
		t.Fatal(err)
	}
	// B2: blok Kandang 3 tetapi kandang tercatat lain (data tak konsisten) → ditahan, tidak menggagalkan semuanya.
	if _, err := d.Pool().Exec(ctx, `UPDATE livestock SET pen_id = (SELECT id FROM pens WHERE farm_id = $1 AND name = 'Kandang Portable')
		WHERE farm_id = $1 AND eartag = 'B2'`, farmID); err != nil {
		t.Fatal(err)
	}
	rows := []ImportRealRelocateRow{
		{"Kandang 3", "1-2", "Kandang Portable", "P1"}, // 5 ekor → P1 penuh 3, sisa 2 → P2 (terdekat yang masih kosong)
		{"Kandang 3", "3", "Kandang Portable", "P2"},
		{"Kandang 3", "4", "Kandang Portable", "P3"},
		{"Kandang 3", "77", "Kandang Portable", "P3"}, // blok asal tidak ada
	}
	inBlock := func(block string) int {
		var n int
		if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock l JOIN blocks b ON b.id = l.block_id JOIN pens p ON p.id = b.pen_id
			WHERE l.farm_id = $1 AND l.status = 'active' AND p.name = 'Kandang Portable' AND b.name = $2`, farmID, block).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	dry, err := ImportRealRelocate(ctx, d, farmID, "admin@example.org", rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Moved != 8 || len(dry.Transfers) != 4 || len(dry.Overflow) != 1 || len(dry.NotMoved) != 1 || len(dry.LeftInPen) != 2 || len(dry.Held) != 1 {
		t.Fatalf("pratinjau: %+v", dry)
	}
	if inBlock("P1") != 0 {
		t.Fatal("pratinjau memindahkan ternak")
	}

	rep, err := ImportRealRelocate(ctx, d, farmID, "admin@example.org", rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Moved != 8 {
		t.Fatalf("commit: %+v", rep)
	}
	if p1, p2, p3 := inBlock("P1"), inBlock("P2"), inBlock("P3"); p1 != 3 || p2 != 3 || p3 != 2 {
		t.Fatalf("isi P1/P2/P3 = %d/%d/%d, mau 3/3/2", p1, p2, p3)
	}
	var docs, items int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*), coalesce(sum(livestock_count), 0) FROM transfers
		WHERE farm_id = $1 AND notes LIKE '[XLS-PINDAH]%' AND type = 'pen' AND reason = 'other'`, farmID).Scan(&docs, &items); err != nil {
		t.Fatal(err)
	}
	if docs != 4 || items != 8 {
		t.Fatalf("dokumen mutasi %d (%d ekor), mau 4 (8)", docs, items)
	}

	again, err := ImportRealRelocate(ctx, d, farmID, "admin@example.org", rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.Moved != 0 || len(again.Transfers) != 0 {
		t.Fatalf("ulang harus tidak memindahkan apa pun: %+v", again)
	}
}

func TestImportRealRelocateDataNyata(t *testing.T) {
	base := "../../../data-real/staging/"
	lvRows, err := ParseImportRealLivestockCSV(base + "livestock-active.csv")
	if err != nil {
		t.Skip("livestock-active.csv tidak ada")
	}
	blocks, err := ParseImportRealBlocksCSV(base + "blocks.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseImportRealRelocateCSV(base + "relocate.csv")
	if err != nil {
		t.Fatal(err)
	}
	d := testdb.NewIntegration(t)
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
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lvRows, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealBlocks(ctx, d, farmID, blocks, true); err != nil {
		t.Fatal(err)
	}
	rep, err := ImportRealRelocate(ctx, d, farmID, "admin@example.org", rows, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("dipindah %d dalam %d mutasi; pecahan %d; tidak dipindah %d; tersisa %d", rep.Moved, len(rep.Transfers), len(rep.Overflow), len(rep.NotMoved), len(rep.LeftInPen))
	for _, x := range rep.Overflow {
		t.Log("  pecah:", x)
	}
	for _, x := range rep.NotMoved {
		t.Log("  tidak:", x)
	}
	if rep.Moved == 0 || len(rep.NotMoved) != 0 || len(rep.LeftInPen) != 0 {
		t.Fatalf("data nyata: semua ternak Kandang 3 harus pindah: %+v", rep)
	}
}
