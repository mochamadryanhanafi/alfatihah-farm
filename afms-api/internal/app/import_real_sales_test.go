package app

import (
	"context"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/testdb"
)

func irsHeaders() []ImportRealSalesInvoiceRow {
	return []ImportRealSalesInvoiceRow{
		{NoInvoice: "IJ-0001/SI/AFB/VII/2026", InvoiceDate: "2026-06-30", CustomerName: "Bhinneka Farm",
			HeadCount: 2, SumItemTotal: 4000000, IsPaid: true, PayDate: "2026-06-30", PayMethod: "Transfer"},
		{NoInvoice: "IJ-0099/belum-lunas", InvoiceDate: "2026-07-01", CustomerName: "Mas Bowo",
			HeadCount: 1, SumItemTotal: 1000000, IsPaid: false},
	}
}

func irsItems() []ImportRealSalesLivestockRow {
	return []ImportRealSalesLivestockRow{
		{Row: "2", EartagRaw: "S0001", Eartag: "S0001", NoInvoice: "IJ-0001/SI/AFB/VII/2026", CustomerName: "Bhinneka Farm",
			ExitDate: "2026-06-30", ExitWeightKg: 50, Sex: "female", ExitPen: "Kandang 1", PricePerKg: 40000, TotalAmount: 2000000,
			PayMethod: "Transfer", PayStatus: "Sudah", EntryDate: "2026-01-01", BreedName: "Merino", Origin: "born_on_farm",
			PenAwal: "Kandang 1", InitialWeightG: 20000, Condition: "healthy"},
		{Row: "3", EartagRaw: "S0002", Eartag: "S0002", NoInvoice: "IJ-0001/SI/AFB/VII/2026", CustomerName: "Bhinneka Farm",
			ExitDate: "2026-06-30", ExitWeightKg: 50, Sex: "male", ExitPen: "Kandang 1", PricePerKg: 40000, TotalAmount: 2000000,
			PayMethod: "Transfer", PayStatus: "Sudah", EntryDate: "2026-01-02", BreedName: "Merino", Origin: "purchase",
			SupplierName: "Bhinneka Farm", PenAwal: "Kandang 1", InitialWeightG: 20000, Condition: "healthy"},
		{Row: "4", EartagRaw: "S0003", Eartag: "S0003", NoInvoice: "IJ-0099/belum-lunas", CustomerName: "Mas Bowo",
			ExitDate: "2026-07-01", ExitWeightKg: 30, Sex: "female", ExitPen: "Kandang 1", PricePerKg: 33333, TotalAmount: 1000000,
			PayStatus: "", EntryDate: "2026-02-01", BreedName: "Cempe", Origin: "born_on_farm",
			PenAwal: "Kandang 1", InitialWeightG: 10000, Condition: "healthy"},
		{Row: "5", EartagRaw: "S0004", Eartag: "S0004", NoInvoice: "IJ-9999/dilewati", Problems: "bobot_jual_kosong"},
	}
}

func TestImportRealSalesDryRunLaluCommitLaluIdempoten(t *testing.T) {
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

	headers, items := irsHeaders(), irsItems()

	dry, err := ImportRealSalesLivestock(ctx, d, farmID, headers, items, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.InvoicesInserted != 2 || dry.ItemsInserted != 3 {
		t.Fatalf("dry-run tak sesuai: %+v", dry)
	}
	var n int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM invoices WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 0 {
		t.Fatal("dry-run menulis data")
	}

	rep, err := ImportRealSalesLivestock(ctx, d, farmID, headers, items, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Committed || rep.InvoicesInserted != 2 || rep.ItemsInserted != 3 {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}

	d.Pool().QueryRow(ctx, `SELECT count(*) FROM invoices WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("invoices: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM invoice_items WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 3 {
		t.Fatalf("invoice_items: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock WHERE farm_id=$1 AND status='sold_alive'`, farmID).Scan(&n)
	if n != 3 {
		t.Fatalf("livestock sold_alive: %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM livestock_exits WHERE farm_id=$1 AND category='sold'`, farmID).Scan(&n)
	if n != 3 {
		t.Fatalf("livestock_exits: %d", n)
	}
	// Invoice lunas: kwitansi+pembayaran dibuat & status paid; invoice belum lunas: tidak ada, status unpaid.
	var status string
	var paidAmt int64
	if err := d.Pool().QueryRow(ctx, `SELECT status, paid_amount FROM invoices WHERE farm_id=$1 AND customer_po=$2`, farmID, "IJ-0001/SI/AFB/VII/2026").Scan(&status, &paidAmt); err != nil {
		t.Fatal(err)
	}
	if status != "paid" || paidAmt != 4000000 {
		t.Fatalf("invoice lunas tak sesuai: status=%s paid=%d", status, paidAmt)
	}
	if err := d.Pool().QueryRow(ctx, `SELECT status, paid_amount FROM invoices WHERE farm_id=$1 AND customer_po=$2`, farmID, "IJ-0099/belum-lunas").Scan(&status, &paidAmt); err != nil {
		t.Fatal(err)
	}
	if status != "unpaid" || paidAmt != 0 {
		t.Fatalf("invoice belum lunas tak sesuai: status=%s paid=%d", status, paidAmt)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM receipts WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 1 {
		t.Fatalf("receipts seharusnya 1 (hanya invoice lunas): %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM receipts r JOIN payments p ON p.id = r.payment_id
		WHERE r.farm_id=$1 AND r.kind = 'payment' AND r.amount = p.amount AND r.amount_in_words <> ''`, farmID).Scan(&n)
	if n != 1 {
		t.Fatalf("kwitansi impor harus tertaut ke pembayarannya (05 §3): %d", n)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM payments WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 1 {
		t.Fatalf("payments seharusnya 1: %d", n)
	}
	var custCount int
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM customers WHERE farm_id=$1`, farmID).Scan(&custCount)
	if custCount != 2 {
		t.Fatalf("customers: %d", custCount)
	}

	// Jalan ulang: eartag sudah ada -> SELURUH invoice IJ-0001 dilewati (bukan ditulis dobel/parsial).
	rep2, err := ImportRealSalesLivestock(ctx, d, farmID, headers, items, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.InvoicesInserted != 0 || len(rep2.SkippedExistingLs) != 2 {
		t.Fatalf("run ke-2 tak idempoten: %+v", rep2)
	}
	d.Pool().QueryRow(ctx, `SELECT count(*) FROM invoices WHERE farm_id=$1`, farmID).Scan(&n)
	if n != 2 {
		t.Fatalf("run ke-2 menduplikasi invoice: %d", n)
	}
}
