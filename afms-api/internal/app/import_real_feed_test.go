package app

import (
	"context"
	"os"
	"strings"
	"testing"

	"afms-api/internal/platform/config"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/testdb"
)

func feedTestFarm(t *testing.T) (*db.DB, string) {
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
	if _, err := d.Pool().Exec(ctx, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, 'Kandang 2', 'K2')`, id.New(), farmID); err != nil {
		t.Fatal(err)
	}
	return d, farmID
}

func TestImportRealFeedPratinjauCommitUlang(t *testing.T) {
	d, farmID := feedTestFarm(t)
	ctx := context.Background()
	purchases := []ImportRealFeedPurchaseRow{
		{SrcNo: "1", Date: "2026-06-03", Item: "CF", Qty: 100, UnitPrice: 5000, Total: 500000, Supplier: "Bhinneka Farm", Pen: "Kandang 2", PayStatus: "paid", PaidOn: "2026-06-05"},
		{SrcNo: "2", Date: "2026-06-04", Item: "CF", Qty: 50, UnitPrice: 5000, Total: 250000, Supplier: "Bhinneka Farm", Pen: "Kandang Bondowoso", PayStatus: "unpaid"},
	}
	usage := []ImportRealFeedUsageRow{
		{SrcNo: "1", Date: "2026-06-01", Pen: "Kandang 2", TimeSlot: "morning", Qty: [6]float64{10, 0, 0, 0, 0, 0}}, // sebelum pembelian → saldo awal CF 10
		{SrcNo: "2", Date: "2026-06-03", Pen: "Kandang 2", TimeSlot: "night", Qty: [6]float64{20, 0, 0, 1.5, 0, 0}}, // Kangkung tanpa pembelian
		{SrcNo: "3", Date: "2026-06-03", Pen: "", TimeSlot: "midday", Qty: [6]float64{2, 0, 0, 0, 0, 0}, Problems: "kandang_kosong"},
	}
	count := func(sql string) int {
		var n int
		if err := d.Pool().QueryRow(ctx, sql, farmID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	dry, err := ImportRealFeed(ctx, d, farmID, "admin@example.org", purchases, usage, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Committed || dry.PurchasesWritten != 2 || dry.FeedingsWritten != 2 || dry.PurchaseAmount != 750000 || len(dry.Openings) != 2 {
		t.Fatalf("pratinjau tak sesuai: %+v", dry)
	}
	if count(`SELECT count(*) FROM stock_purchases WHERE farm_id=$1`)+count(`SELECT count(*) FROM feedings WHERE farm_id=$1`)+count(`SELECT count(*) FROM stock_items WHERE farm_id=$1`) != 0 {
		t.Fatal("pratinjau menyimpan data")
	}

	rep, err := ImportRealFeed(ctx, d, farmID, "admin@example.org", purchases, usage, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.PurchasesWritten != 2 || rep.FeedingsWritten != 2 || len(rep.TopUps) != 0 || len(rep.PenMissing) != 1 || rep.PenMissing[0] != "Kandang Bondowoso" {
		t.Fatalf("commit tak sesuai: %+v", rep)
	}
	if len(rep.Skipped) != 1 || !strings.Contains(rep.Skipped[0], "kandang_kosong") {
		t.Fatalf("hanya baris tanpa kandang yang dilewati: %v", rep.Skipped)
	}
	var exp int64
	if err := d.Pool().QueryRow(ctx, `SELECT coalesce(sum(amount),0)::bigint FROM expenses WHERE farm_id=$1 AND status='posted'`, farmID).Scan(&exp); err != nil {
		t.Fatal(err)
	}
	if exp != 750000 {
		t.Fatalf("Biaya sistem pembelian pakan = Rp %d, mau Rp 750000", exp)
	}
	var cf, kk string
	d.Pool().QueryRow(ctx, `SELECT on_hand_qty::text FROM stock_items WHERE farm_id=$1 AND name='CF'`, farmID).Scan(&cf)
	d.Pool().QueryRow(ctx, `SELECT on_hand_qty::text FROM stock_items WHERE farm_id=$1 AND name='Kangkung'`, farmID).Scan(&kk)
	if cf != "130.000" || kk != "0.000" { // 10 saldo awal + 150 beli − 30 pakai; kangkung 1,5 saldo awal − 1,5
		t.Fatalf("stok akhir CF %s, Kangkung %s", cf, kk)
	}

	again, err := ImportRealFeed(ctx, d, farmID, "admin@example.org", purchases, usage, true)
	if err != nil {
		t.Fatal(err)
	}
	if again.PurchasesWritten != 0 || again.FeedingsWritten != 0 || again.PurchasesExisting != 2 || again.FeedingsExisting != 2 || len(again.Openings) != 0 {
		t.Fatalf("ulang seharusnya tanpa efek: %+v", again)
	}
	if count(`SELECT count(*) FROM stock_purchases WHERE farm_id=$1`) != 2 {
		t.Fatal("ulang menggandakan pembelian")
	}

	if _, err := ImportRealFeed(ctx, d, farmID, "tidak-ada@example.org", purchases, usage, false); err == nil {
		t.Fatal("akun yang bukan anggota farm harus ditolak")
	}
}

// Seluruh data Excel asli (bila berkas staging ada) harus masuk tanpa satu pun baris ditolak aturan aplikasi.
func TestImportRealFeedDataAsli(t *testing.T) {
	pc, uc := "../../../data-real/staging/feed-purchases.csv", "../../../data-real/staging/feed-usage.csv"
	if _, err := os.Stat(pc); err != nil {
		t.Skip("data-real tidak tersedia")
	}
	purchases, err := ParseImportRealFeedPurchasesCSV(pc)
	if err != nil {
		t.Fatal(err)
	}
	usage, err := ParseImportRealFeedUsageCSV(uc)
	if err != nil {
		t.Fatal(err)
	}
	d, farmID := feedTestFarm(t)
	rep, err := ImportRealFeed(context.Background(), d, farmID, "admin@example.org", purchases, usage, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range rep.Skipped {
		if !strings.Contains(s, "data Excel bermasalah") {
			t.Errorf("baris ditolak aplikasi: %s", s)
		}
	}
	var sum int64
	for _, p := range purchases {
		sum += p.Total
	}
	if rep.PurchasesWritten != len(purchases) || rep.PurchaseAmount != sum {
		t.Errorf("pembelian ditulis %d/%d, Rp %d ≠ Rp %d", rep.PurchasesWritten, len(purchases), rep.PurchaseAmount, sum)
	}
	t.Logf("pembelian %d (Rp %d) · pemakaian %d · saldo awal %v · koreksi %d · dilewati %d · kandang hilang %v",
		rep.PurchasesWritten, rep.PurchaseAmount, rep.FeedingsWritten, rep.Openings, len(rep.TopUps), len(rep.Skipped), rep.PenMissing)
}
