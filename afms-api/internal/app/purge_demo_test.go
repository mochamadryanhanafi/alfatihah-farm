package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

// Farm Contoh (seed-demo) dihapus beserta seluruh datanya; farm asli, data impor, dan admin nyata utuh.
func TestPurgeDemoFarmHapusContohSajaFarmAsliUtuh(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Bootstrap(ctx, d, bootInput()); err != nil {
		t.Fatal(err)
	}
	var realFarm string
	if err := d.Pool().QueryRow(ctx, `SELECT id FROM farms LIMIT 1`).Scan(&realFarm); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealSalesLivestock(ctx, d, realFarm, irsHeaders(), irsItems(), true); err != nil {
		t.Fatal(err)
	}
	if _, err := SeedDemoIntoExisting(ctx, d); err != nil {
		t.Fatal(err)
	}

	tables, err := farmScopedTables(ctx, d.Pool())
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func(farm string) map[string]int64 {
		out := map[string]int64{}
		for _, tb := range tables {
			var n int64
			if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM "`+tb+`" WHERE farm_id = $1`, farm).Scan(&n); err != nil {
				t.Fatal(err)
			}
			out[tb] = n
		}
		return out
	}
	realBefore := snapshot(realFarm)

	dry, err := PurgeDemoFarm(ctx, d, false)
	if err != nil {
		t.Fatal(err)
	}
	if !dry.FarmFound || dry.Committed || dry.TotalRows == 0 || dry.Rows["livestock"] == 0 || dry.DemoUsers != 4 {
		t.Fatalf("dry-run tak sesuai: found=%v committed=%v total=%d livestock=%d demoUsers=%d", dry.FarmFound, dry.Committed, dry.TotalRows, dry.Rows["livestock"], dry.DemoUsers)
	}
	var n int64
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM farms WHERE id = $1`, DevFarmID).Scan(&n)
	if n != 1 {
		t.Fatal("dry-run tidak boleh menghapus")
	}

	rep, err := PurgeDemoFarm(ctx, d, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.FarmsDeleted != 1 || rep.DemoUsers != 4 || len(rep.KeptUsers) != 0 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	for tb, c := range snapshot(DevFarmID) {
		if c != 0 {
			t.Errorf("%s masih punya %d baris Farm Contoh", tb, c)
		}
	}
	for tb, c := range snapshot(realFarm) {
		if c != realBefore[tb] {
			t.Errorf("farm asli berubah di %s: %d → %d", tb, realBefore[tb], c)
		}
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM users WHERE lower(email) LIKE '%@afms.test'`).Scan(&n)
	if n != 0 {
		t.Fatalf("akun contoh tersisa: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM users WHERE email = 'admin@example.org' AND is_active`).Scan(&n)
	if n != 1 {
		t.Fatal("admin nyata harus tetap ada")
	}

	// Jalan ulang: tidak ada Farm Contoh → tidak melakukan apa pun.
	again, err := PurgeDemoFarm(ctx, d, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.FarmFound || again.TotalRows != 0 {
		t.Fatalf("jalan ulang harus kosong: %+v", again)
	}
}

// Pengaman: id Farm Contoh dipakai farm bernama lain → ditolak.
func TestPurgeDemoFarmTolakNamaBeda(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	if _, err := NewWithDB(ctx, config.Config{Env: "prod", AutoMigrate: true}, d, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Pool().Exec(ctx, `INSERT INTO farms (id, name, short_name) VALUES ($1, 'Farm Asli', 'Asli')`, DevFarmID); err != nil {
		t.Fatal(err)
	}
	if _, err := PurgeDemoFarm(ctx, d, true); err == nil {
		t.Fatal("harus menolak farm yang bukan Farm Contoh")
	}
}
