package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"afms-api/internal/platform/id"
)

func TestImportRealMastersPratinjauCommitUlang(t *testing.T) {
	d, farmID := feedTestFarm(t)
	ctx := context.Background()
	const actor = "admin@example.org"
	meds, err := ParseImportRealMedicinesCSV("../../../data-real/staging/medicines.csv")
	if err != nil {
		t.Fatal(err)
	}
	animals, err := ParseImportRealAnimalTypesCSV("../../../data-real/staging/animal-types.csv")
	if err != nil {
		t.Fatal(err)
	}
	if len(meds) != 15 || len(animals) != 3 {
		t.Fatalf("CSV: %d obat, %d jenis", len(meds), len(animals))
	}
	count := func(sql string) int {
		t.Helper()
		var n int
		if err := d.Pool().QueryRow(ctx, sql, farmID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Pool().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Sudah ada di farm: Dexametson (ejaan lain, kategori Obat), Vitol di kategori Vitamin, dan harga Betina isian pengguna.
	cat, vit := id.New(), id.New()
	exec(`INSERT INTO stock_categories (id, farm_id, name, kind) VALUES ($1, $3, 'Obat', 'medicine'), ($2, $3, 'Vitamin', 'vitamin')`, cat, vit, farmID)
	exec(`INSERT INTO stock_items (id, farm_id, code, name, category_id, unit) VALUES ($1, $5, 'PKN-001', 'dexametson', $3, 'ml'), ($2, $5, 'PKN-002', 'Vitol', $4, 'ml')`,
		id.New(), id.New(), cat, vit, farmID)
	exec(`INSERT INTO animal_types (id, farm_id, code, name, default_price_basis, default_price_amount) VALUES ($1, $2, 'JNS-001', 'betina', 'per_kg', 41000)`, id.New(), farmID)

	dry, err := ImportRealMasters(ctx, d, farmID, actor, meds, animals, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || len(dry.ItemsCreated) != 13 || len(dry.ItemsExisting) != 2 || len(dry.MedicinesCreated) != 15 || len(dry.PricesCreated) != 2 ||
		len(dry.PricesExist) != 1 || len(dry.Warnings) != 1 || dry.CategoryCreated != "" {
		t.Fatalf("pratinjau: %+v", dry)
	}
	if n := count(`SELECT (SELECT count(*) FROM medicines WHERE farm_id = $1) + (SELECT count(*) FROM stock_items WHERE farm_id = $1)`); n != 2 {
		t.Fatalf("pratinjau menulis data: %d", n)
	}

	rep, err := ImportRealMasters(ctx, d, farmID, actor, meds, animals, true)
	if err != nil || !rep.Committed {
		t.Fatalf("commit: %+v %v", rep, err)
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM stock_items WHERE farm_id = $1`:                                                                                               15,
		`SELECT count(*) FROM stock_items WHERE farm_id = $1 AND on_hand_qty <> 0`:                                                                          0,
		`SELECT count(*) FROM medicines m JOIN stock_items i ON i.id = m.stock_item_id AND i.farm_id = m.farm_id WHERE m.farm_id = $1`:                      15,
		`SELECT count(*) FROM medicines m JOIN stock_items i ON i.id = m.stock_item_id WHERE m.farm_id = $1 AND m.name = 'Dexamethasone' AND i.unit = 'ml'`: 1,
		`SELECT default_price_amount FROM animal_types WHERE farm_id = $1 AND name = 'betina'`:                                                              41000,
		`SELECT default_price_amount FROM animal_types WHERE farm_id = $1 AND name = 'Jantan Tanduk'`:                                                       65000,
		`SELECT count(*) FROM audit_log WHERE farm_id = $1 AND action = 'stock_item.create'`:                                                                13,
	} {
		if n := count(sql); n != want {
			t.Errorf("%s = %d, want %d", sql, n, want)
		}
	}

	// Tujuan utamanya: obat diterima oleh form Kesehatan.
	var ketosol string
	if err := d.Pool().QueryRow(ctx, `SELECT id::text FROM stock_items WHERE farm_id = $1 AND name = 'Ketosol'`, farmID).Scan(&ketosol); err != nil {
		t.Fatal(err)
	}
	if ref, err := (aplTernakMedicines{d}).Medicine(ctx, farmID, ketosol); err != nil || ref == nil || ref.Name != "Ketosol" {
		t.Errorf("Ketosol harus bisa dipakai di Kesehatan: %+v %v", ref, err)
	}

	again, err := ImportRealMasters(ctx, d, farmID, actor, meds, animals, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.ItemsCreated)+len(again.MedicinesCreated)+len(again.PricesCreated) != 0 {
		t.Errorf("ulang menambah data: %+v", again)
	}
	if _, err := ImportRealMasters(ctx, d, farmID, "tidak-ada@example.org", meds, animals, false); err == nil {
		t.Error("akun tak dikenal harus ditolak")
	}
}

// Farm yang belum punya kategori Obat: kategorinya ikut dibuat.
func TestImportRealMastersTanpaKategori(t *testing.T) {
	d, farmID := feedTestFarm(t)
	rep, err := ImportRealMasters(context.Background(), d, farmID, "admin@example.org", []ImportRealMedicineRow{{Name: "Ketosol", Unit: "pcs"}}, nil, true)
	if err != nil || rep.CategoryCreated != "Obat" || len(rep.ItemsCreated) != 1 || len(rep.MedicinesCreated) != 1 {
		t.Fatalf("%+v %v", rep, err)
	}
}

func TestParseImportRealMastersCSVDitolak(t *testing.T) {
	write := func(s string) string {
		p := filepath.Join(t.TempDir(), "x.csv")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for _, s := range []string{"nama,satuan\n", "name,unit,aliases,notes\nA,,,\n", "name,unit,aliases,notes\nA,ml,b,\nB,ml,,\n"} {
		if _, err := ParseImportRealMedicinesCSV(write(s)); err == nil {
			t.Errorf("harus ditolak: %q", s)
		}
	}
	for _, s := range []string{"name,price_basis,price\nA,per_kg,0\n", "name,price_basis,price\nA,kg,1000\n", "name,price_basis,price\nA,per_kg,65.000\n"} {
		if _, err := ParseImportRealAnimalTypesCSV(write(s)); err == nil {
			t.Errorf("harus ditolak: %q", s)
		}
	}
}
