package app

import (
	"context"
	"os"
	"strings"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func TestImportRealBirthsPratinjauCommitUlang(t *testing.T) {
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
	lv := func(tag, sex, origin string) ImportRealLivestockRow {
		return ImportRealLivestockRow{Row: tag, EartagRaw: tag, Eartag: tag, EntryDate: "2026-06-30", Sex: sex, Origin: origin,
			PenTerkini: "Kandang 2", Condition: "healthy", InitialWeightG: 10000, LastWeightG: 12000}
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, []ImportRealLivestockRow{
		lv("C001", "female", "born_on_farm"), lv("C002", "male", "born_on_farm"), lv("C003", "male", "purchase"),
		lv("C004", "female", "born_on_farm"), lv("I001", "female", "purchase"), lv("J001", "male", "purchase"),
	}, true); err != nil {
		t.Fatal(err)
	}

	rows := []ImportRealBirthRow{
		{SrcNo: "1", BirthDate: "2026-05-08", KidRaw: "C001", KidCandidates: []string{"C001"}, DamRaw: "X9/I001", DamCandidates: []string{"I001", "X9"}, Condition: "Sehat", PIC: "Nadim"},
		{SrcNo: "2", BirthDate: "2026-05-09", KidRaw: "C002", KidCandidates: []string{"C002"}, DamRaw: "LAMA", DamCandidates: []string{"LAMA", "J001"}},         // induk jantan → tidak ditaut
		{SrcNo: "3", BirthDate: "2026-05-10", KidRaw: "C003", KidCandidates: []string{"C003"}},                                                                  // asal pembelian → dilewati
		{SrcNo: "4", BirthDate: "2026-05-11", KidRaw: "OLD4", KidCandidates: []string{"OLD4", "c004"}, DamRaw: "TIDAKADA", DamCandidates: []string{"TIDAKADA"}}, // alias + induk tak ada
		{SrcNo: "5", BirthDate: "2026-05-12", KidRaw: "Z999", KidCandidates: []string{"Z999"}},                                                                  // tak ada di farm
		{SrcNo: "6", BirthDate: "2026-07-13", KidRaw: "-", Problems: "cempe_tanpa_eartag"},
	}

	dry, err := ImportRealBirths(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.Updated != 3 || dry.DamLinked != 1 || len(dry.Skipped) != 3 || len(dry.DamNotFound) != 1 || len(dry.DamConflicts) != 1 {
		t.Fatalf("pratinjau tak sesuai: %+v", dry)
	}
	var n int
	if err := d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE birth_date IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pratinjau menulis data: n=%d err=%v", n, err)
	}

	rep, err := ImportRealBirths(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Updated != 3 || rep.DamLinked != 1 || len(rep.AliasUsed) != 1 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	var birth, entry, dam, src string
	if err := d.Pool().QueryRow(ctx, `SELECT l.birth_date::text, l.entry_date::text, coalesce(d.eartag,''), coalesce(i.source_name,'')
		FROM livestock l LEFT JOIN livestock d ON d.id = l.dam_id JOIN livestock_intakes i ON i.livestock_id = l.id WHERE l.eartag = 'C001'`).
		Scan(&birth, &entry, &dam, &src); err != nil {
		t.Fatal(err)
	}
	if birth != "2026-05-08" || entry != "2026-06-30" || dam != "I001" || src != "I001" {
		t.Fatalf("C001: lahir=%s masuk=%s induk=%s sumber=%s", birth, entry, dam, src)
	}
	var c2dam *string
	if err := d.Pool().QueryRow(ctx, `SELECT dam_id::text FROM livestock WHERE eartag='C002'`).Scan(&c2dam); err != nil || c2dam != nil {
		t.Fatalf("C002 tidak boleh bertaut ke induk jantan: %v %v", c2dam, err)
	}
	var c3 *string
	if err := d.Pool().QueryRow(ctx, `SELECT birth_date::text FROM livestock WHERE eartag='C003'`).Scan(&c3); err != nil || c3 != nil {
		t.Fatalf("C003 (pembelian) tidak boleh diisi: %v %v", c3, err)
	}

	again, err := ImportRealBirths(ctx, d, farmID, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.Updated != 0 || again.Existing != 3 {
		t.Fatalf("ulang tak idempoten: %+v", again)
	}
}

// Data asli: births.csv dicocokkan ke ternak hasil impor livestock-active + sales + mortality (CSV staging).
func TestImportRealBirthsDataAsli(t *testing.T) {
	base := "../../../data-real/staging/"
	if _, err := os.Stat(base + "births.csv"); err != nil {
		t.Skip("data-real tidak tersedia")
	}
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
	lrows, err := ParseImportRealLivestockCSV(base + "livestock-active.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealLivestockActive(ctx, d, farmID, lrows, true); err != nil {
		t.Fatal(err)
	}
	hs, err := ParseImportRealSalesInvoiceCSV(base + "sales-invoices.csv")
	if err != nil {
		t.Fatal(err)
	}
	is, err := ParseImportRealSalesLivestockCSV(base + "sales-livestock.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealSalesLivestock(ctx, d, farmID, hs, is, true); err != nil {
		t.Fatal(err)
	}
	ms, err := ParseImportRealMortalityCSV(base + "mortality.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportRealMortalityActive(ctx, d, farmID, ms, true); err != nil {
		t.Fatal(err)
	}
	rows, err := ParseImportRealBirthsCSV(base + "births.csv")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := ImportRealBirths(ctx, d, farmID, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("total=%d diisi=%d induk=%d", rep.Total, rep.Updated, rep.DamLinked)
	for _, s := range rep.Skipped {
		t.Log("lewat:", s)
	}
	for _, s := range rep.DamNotFound {
		t.Log("induk tak ada:", s)
	}
	for _, s := range rep.DamConflicts {
		t.Log("konflik induk:", s)
	}
	t.Log("alias:", strings.Join(rep.AliasUsed, ", "))
	if rep.Updated+len(rep.Skipped) != rep.Total {
		t.Fatalf("jumlah tidak klop: %+v", rep)
	}
}
