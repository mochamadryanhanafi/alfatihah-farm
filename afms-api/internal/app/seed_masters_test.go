package app

import (
	"context"
	"strings"
	"testing"

	"afms-api/internal/platform/id"
)

func TestSeedMastersPratinjauCommitUlang(t *testing.T) {
	d, farmID := feedTestFarm(t)
	ctx := context.Background()
	count := func(sql string) int {
		t.Helper()
		var n int
		if err := d.Pool().QueryRow(ctx, sql, farmID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Data farm sendiri: satu jenis kegiatan & dua penyebab kematian (beda huruf besar → satu butir).
	if _, err := d.Pool().Exec(ctx, `INSERT INTO treatment_types (id, farm_id, name, sort_order) VALUES ($1, $2, 'pengobatan', 1)`, id.New(), farmID); err != nil {
		t.Fatal(err)
	}
	tx, err := d.Pool().Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil { // lewati FK ternak/exit khusus uji ini
		t.Skip("butuh hak superuser untuk menyisipkan kematian tanpa FK:", err)
	}
	for i, c := range []string{"Kembung ", "kembung", "Diare"} {
		if _, err := tx.Exec(ctx, `INSERT INTO mortalities (id, farm_id, number, livestock_id, exit_id, date, death_weight_g, cause, officer_name,
			price_per_kg_amount, loss_amount, reported_by_name) VALUES ($1, $2, $3, $4, $5, '2026-12-01', 1000, $6, 'Uji', 0, 0, 'Uji')`,
			id.New(), farmID, "MT-"+string(rune('1'+i)), id.New(), id.New(), c); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	actor := "admin@example.org"

	dry, err := SeedMasters(ctx, d, farmID, actor, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed {
		t.Fatal("pratinjau tidak boleh committed")
	}
	if n := count(`SELECT count(*) FROM revenue_categories WHERE farm_id = $1`); n != 0 {
		t.Fatalf("pratinjau menulis %d kategori pendapatan", n)
	}
	sec := map[string]SeedMastersSection{}
	for _, s := range dry.Sections {
		sec[s.Label] = s
	}
	if s := sec["Jenis Kegiatan Kesehatan"]; s.Existing != 1 || len(s.Added) != 6 || strings.Contains(strings.Join(s.Added, ","), "Pengobatan") {
		t.Errorf("jenis kegiatan: %+v (Pengobatan sudah ada, tanpa peka huruf)", s)
	}
	if s := sec["Penyebab Kematian"]; strings.Join(s.Added, ",") != "Diare,Kembung" {
		t.Errorf("penyebab kematian: %+v", s)
	}
	if s := sec["Shift Kerja"]; len(s.Added) != 3 {
		t.Errorf("shift: %+v", s)
	}
	if len(dry.NotSeeded) != 4 {
		t.Errorf("tidak diisi: %+v", dry.NotSeeded)
	}

	rep, err := SeedMasters(ctx, d, farmID, actor, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed {
		t.Fatal("commit tidak tercatat")
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM treatment_types WHERE farm_id = $1 AND code LIKE 'KKS-%'`:                                     6, // + 'pengobatan' uji (disisipkan setelah migrasi, tanpa kode)
		`SELECT count(*) FROM health_complaints WHERE farm_id = $1 AND is_active`:                                           7,
		`SELECT count(*) FROM mortality_causes WHERE farm_id = $1 AND code LIKE 'PKM-%'`:                                    2,
		`SELECT count(*) FROM stock_categories WHERE farm_id = $1`:                                                          5,
		`SELECT count(*) FROM shifts WHERE farm_id = $1 AND shift_key IS NOT NULL AND code LIKE 'SHF-%'`:                    3,
		`SELECT count(*) FROM expense_categories WHERE farm_id = $1`:                                                        11,
		`SELECT count(*) FROM revenue_categories WHERE farm_id = $1`:                                                        4,
		`SELECT count(*) FROM product_types WHERE farm_id = $1 AND NOT is_active AND unit = 'pcs'`:                          6,
		`SELECT count(*) FROM product_types WHERE farm_id = $1 AND is_default_carcass_product AND category_name = 'Karkas'`: 1,
		`SELECT count(*) FROM animal_types WHERE farm_id = $1`:                                                              0,
		`SELECT count(*) FROM warehouses WHERE farm_id = $1`:                                                                0,
		`SELECT count(*) FROM medicines WHERE farm_id = $1`:                                                                 0,
		`SELECT count(*) FROM vaccines WHERE farm_id = $1`:                                                                  0,
		`SELECT count(*) FROM audit_log WHERE farm_id = $1 AND entity_type LIKE '%revenue%'`:                                4,
	} {
		if n := count(sql); n != want {
			t.Errorf("%s = %d, want %d", sql, n, want)
		}
	}

	// Diulang: tidak menambah apa pun.
	again, err := SeedMasters(ctx, d, farmID, actor, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range again.Sections {
		if len(s.Added) != 0 {
			t.Errorf("ulang menambah %s: %v", s.Label, s.Added)
		}
	}

	if _, err := SeedMasters(ctx, d, farmID, "tidak-ada@example.org", false); err == nil {
		t.Error("akun tak dikenal harus ditolak")
	}
}
