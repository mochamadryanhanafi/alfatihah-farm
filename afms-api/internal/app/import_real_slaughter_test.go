package app

import (
	"context"
	"os"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/testdb"
)

func slaughterTestApp(t *testing.T) (context.Context, *db.DB, string) {
	t.Helper()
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
	return ctx, d, farmID
}

func TestImportRealSlaughterPratinjauCommitUlang(t *testing.T) {
	ctx, d, farmID := slaughterTestApp(t)
	// Kandang & ternak yang sudah ada (konflik): impor ternak aktif lebih dulu.
	if _, err := ImportRealLivestockActive(ctx, d, farmID, []ImportRealLivestockRow{{Row: "2", EartagRaw: "ADA1", Eartag: "ADA1",
		EntryDate: "2026-06-01", Sex: "male", Origin: "purchase", PenTerkini: "Kandang 2", Condition: "healthy",
		InitialWeightG: 20000, LastWeightG: 25000}}, true); err != nil {
		t.Fatal(err)
	}
	row := func(no, tag, date string, live, carc int64) ImportRealSlaughterRow {
		return ImportRealSlaughterRow{SrcNo: no, Date: date, EartagRaw: tag, Eartag: tag, LiveG: live, CarcassG: carc, BlokAsal: "C3",
			EntryDate: "2026-06-30", Sex: "male", BreedName: "Jantan Dugul", Origin: "purchase", SupplierName: "Bhinneka Farm",
			Pen: "Kandang 2", InitialWeightG: 20000, InitialWeightSource: "bobot_masuk"}
	}
	rows := []ImportRealSlaughterRow{
		row("1", "P001", "2026-09-23", 30000, 13000),
		row("2", "P002", "2026-09-23", 32000, 12000),
		row("3", "P003", "2026-10-13", 28000, 11000),
		row("4", "ADA1", "2026-10-13", 28000, 11000), // sudah ada di aplikasi → konflik
		{SrcNo: "5", Date: "2026-10-13", EartagRaw: "X", Eartag: "X", Problems: "dipotong_ganda"},
	}
	meat := []ImportRealMeatSaleRow{
		{SrcNo: "1", Date: "2026-09-30", Customer: "Yayasan Alfatihah", Destination: "Gunungkidul", InvoiceNo: "IJ-0022/SI/AFB/IX/2026",
			PaidDate: "2026-10-05", WeightG: 105000, PricePerKg: 120000, TotalSale: 12600000, Chiller: 630000, Driver: 60000, TotalBill: 13290000},
	}

	dry, err := ImportRealSlaughter(ctx, d, farmID, "admin@example.org", rows, meat, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || len(dry.BatchesCreated) != 2 || dry.Slaughtered != 3 || dry.LivestockCreated != 3 || len(dry.Conflicts) != 1 ||
		len(dry.Skipped) != 1 || len(dry.MeatInvoices) != 1 || dry.MeatTotal != 13290000 {
		t.Fatalf("pratinjau tak sesuai: %+v", dry)
	}
	var n int
	if err := d.Pool().QueryRow(ctx, `SELECT (SELECT count(*) FROM slaughter_batches) + (SELECT count(*) FROM invoices WHERE sale_type='meat_cut')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pratinjau menulis data: %d %v", n, err)
	}

	rep, err := ImportRealSlaughter(ctx, d, farmID, "admin@example.org", rows, meat, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.Slaughtered != 3 || rep.TotalLiveG != 90000 || rep.TotalCarcassG != 36000 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	var slaughtered, processed, completed int
	if err := d.Pool().QueryRow(ctx, `SELECT
		(SELECT count(*) FROM livestock WHERE status = 'slaughtered'),
		(SELECT count(*) FROM carcasses WHERE status = 'processed'),
		(SELECT count(*) FROM slaughter_batches WHERE status = 'completed' AND service_fee_total_amount IS NULL)`).Scan(&slaughtered, &processed, &completed); err != nil {
		t.Fatal(err)
	}
	if slaughtered != 3 || processed != 3 || completed != 2 {
		t.Fatalf("status: dipotong=%d processed=%d batch selesai=%d", slaughtered, processed, completed)
	}
	var total, paid, fees, revenue int64
	var status string
	if err := d.Pool().QueryRow(ctx, `SELECT i.total_amount, i.paid_amount, i.status,
		(SELECT sum(amount) FROM invoice_fees f WHERE f.invoice_id = i.id),
		(SELECT sum(total_amount) FROM revenues r WHERE r.source_ref = 'invoice-' || i.id::text AND r.status = 'posted')
		FROM invoices i WHERE i.customer_po = 'IJ-0022/SI/AFB/IX/2026'`).Scan(&total, &paid, &status, &fees, &revenue); err != nil {
		t.Fatal(err)
	}
	if total != 13290000 || paid != total || status != "paid" || fees != 690000 || revenue != total {
		t.Fatalf("invoice daging: total=%d paid=%d status=%s fees=%d revenue=%d", total, paid, status, fees, revenue)
	}
	var adaStatus string
	if err := d.Pool().QueryRow(ctx, `SELECT status FROM livestock WHERE eartag = 'ADA1'`).Scan(&adaStatus); err != nil || adaStatus != "active" {
		t.Fatalf("ternak konflik tidak boleh diubah: %s %v", adaStatus, err)
	}

	again, err := ImportRealSlaughter(ctx, d, farmID, "admin@example.org", rows, meat, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.BatchesCreated) != 0 || len(again.BatchesExisting) != 2 || again.MeatExisting != 1 || len(again.MeatInvoices) != 0 {
		t.Fatalf("ulang tak idempoten: %+v", again)
	}
}

func TestImportRealSlaughterDataAsli(t *testing.T) {
	base := "../../../data-real/staging/"
	if _, err := os.Stat(base + "slaughter.csv"); err != nil {
		t.Skip("data-real tidak tersedia")
	}
	ctx, d, farmID := slaughterTestApp(t)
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
	rows, err := ParseImportRealSlaughterCSV(base + "slaughter.csv")
	if err != nil {
		t.Fatal(err)
	}
	meat, err := ParseImportRealMeatSalesCSV(base + "meat-sales.csv")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := ImportRealSlaughter(ctx, d, farmID, "admin@example.org", rows, meat, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("batch=%v dipotong=%d dibuat=%d hidup=%dg karkas=%dg", rep.BatchesCreated, rep.Slaughtered, rep.LivestockCreated, rep.TotalLiveG, rep.TotalCarcassG)
	for _, s := range rep.Conflicts {
		t.Log("konflik:", s)
	}
	for _, s := range rep.Skipped {
		t.Log("lewat:", s)
	}
	t.Logf("daging: %v total=%d lewat=%v", rep.MeatInvoices, rep.MeatTotal, rep.MeatSkipped)
	if rep.Slaughtered+len(rep.Conflicts)+len(rep.Skipped) != rep.SlaughterRows || rep.MeatTotal != 112563000 {
		t.Fatalf("jumlah tidak klop: %+v", rep)
	}
}
